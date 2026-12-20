// Package cloudaccount implements local Darkmatter sign-in with GitHub through
// the Decapod Cloud (Propodus) Supabase Auth service.
//
// Flow: the loopback server starts an OAuth PKCE authorization against
// https://api.decapodlabs.ai/auth/v1/authorize with redirect_to pointing at the
// hosted Darkmatter page, which forwards only the single-use authorization code
// and the opaque state back to http://127.0.0.1:<port>/api/v1/cloud/auth/callback.
// The verifier never leaves this process, so a forwarded code is useless to any
// other party. Exchanging the code creates (or signs in) the Supabase Auth user;
// afterwards the client synchronizes the GitHub profile, the account's
// repositories and the repositories imported into this Darkmatter estate with
// the darkmatter-profile-sync edge action. Credentials are stored only in a
// mode-0600 file under the user's configuration directory.
package cloudaccount

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
)

const (
	DefaultAPIOrigin   = "https://api.decapodlabs.ai"
	DefaultHandoffURL  = "https://decapodlabs.ai/darkmatter/"
	DefaultCloudWebURL = "https://decapodlabs.ai/darkmatter/"
	onboardingPrefix   = "/functions/v1/decapod-onboarding"
	SurfaceLocal       = "local_desktop"
	maxResponseBytes   = 1 << 20
	maxImportedRepos   = 500
	pendingLoginTTL    = 10 * time.Minute
	maxPendingLogins   = 8
	syncInterval       = 24 * time.Hour
	syncRetryInterval  = 10 * time.Minute
)

var (
	ErrNotSignedIn   = errors.New("not_signed_in")
	ErrInvalidState  = errors.New("invalid_or_expired_state")
	ErrInvalidCode   = errors.New("invalid_authorization_code")
	ErrServiceConfig = errors.New("cloud_auth_configuration_unavailable")

	stateRe         = regexp.MustCompile(`^[A-Za-z0-9_-]{32,128}$`)
	codeRe          = regexp.MustCompile(`^[A-Za-z0-9_-]{8,256}$`)
	publishableRe   = regexp.MustCompile(`^sb_publishable_[A-Za-z0-9_-]{8,200}$`)
	repoSlugRe      = regexp.MustCompile(`^[A-Za-z0-9_.-]{1,100}/[A-Za-z0-9_.-]{1,100}$`)
	clientVersionRe = regexp.MustCompile(`^[0-9A-Za-z.+-]{1,32}$`)
)

// Config wires a Manager. Zero values select production defaults.
type Config struct {
	APIOrigin     string
	HandoffURL    string
	SessionPath   string
	ClientVersion string
	HTTPClient    *http.Client
	Now           func() time.Time
	// ImportedRepositories returns GitHub owner/repo slugs of repositories
	// imported into this Darkmatter estate.
	ImportedRepositories func() []string
	// DisableBackgroundSync makes Status never start an automatic sync (tests).
	DisableBackgroundSync bool
}

// Profile is the non-secret account summary shown in the UI.
type Profile struct {
	UserID      string `json:"user_id"`
	GitHubLogin string `json:"github_login"`
	GitHubID    string `json:"github_id,omitempty"`
	Name        string `json:"name,omitempty"`
	AvatarURL   string `json:"avatar_url,omitempty"`
	Email       string `json:"email,omitempty"`
}

// SyncState records the last profile synchronization attempt.
type SyncState struct {
	Status                       string `json:"status"` // never | syncing | synced | pending_service | failed
	AttemptedAt                  string `json:"attempted_at,omitempty"`
	SyncedAt                     string `json:"synced_at,omitempty"`
	AccountRepositoryCount       int    `json:"account_repository_count"`
	ImportedRepositoryCount      int    `json:"imported_repository_count"`
	AccountRepositoriesRefreshed bool   `json:"account_repositories_refreshed"`
	Error                        string `json:"error,omitempty"`
}

type storedSession struct {
	Version       int       `json:"version"`
	APIOrigin     string    `json:"api_origin"`
	AccessToken   string    `json:"access_token"`
	RefreshToken  string    `json:"refresh_token"`
	ExpiresAt     int64     `json:"expires_at"`
	ProviderToken string    `json:"provider_token,omitempty"`
	Profile       Profile   `json:"profile"`
	SignedInAt    string    `json:"signed_in_at"`
	Sync          SyncState `json:"sync"`
}

type pendingLogin struct {
	verifier string
	created  time.Time
}

// Status is the JSON-safe account status (never contains tokens).
type Status struct {
	SignedIn bool      `json:"signed_in"`
	Profile  *Profile  `json:"profile,omitempty"`
	Sync     SyncState `json:"sync"`
}

// Manager owns local cloud-account custody.
type Manager struct {
	cfg Config

	mu       sync.Mutex
	pending  map[string]pendingLogin
	pubKey   string
	syncing  bool
	syncDone chan struct{}
}

func New(cfg Config) *Manager {
	if strings.TrimSpace(cfg.APIOrigin) == "" {
		cfg.APIOrigin = DefaultAPIOrigin
	}
	cfg.APIOrigin = strings.TrimRight(cfg.APIOrigin, "/")
	if strings.TrimSpace(cfg.HandoffURL) == "" {
		cfg.HandoffURL = DefaultHandoffURL
	}
	if cfg.HTTPClient == nil {
		cfg.HTTPClient = &http.Client{Timeout: 20 * time.Second}
	}
	if cfg.Now == nil {
		cfg.Now = time.Now
	}
	if !clientVersionRe.MatchString(cfg.ClientVersion) {
		cfg.ClientVersion = ""
	}
	return &Manager{cfg: cfg, pending: map[string]pendingLogin{}}
}

// DefaultSessionPath returns the per-user custody file location.
func DefaultSessionPath() string {
	dir, err := os.UserConfigDir()
	if err != nil || dir == "" {
		home, _ := os.UserHomeDir()
		dir = filepath.Join(home, ".config")
	}
	return filepath.Join(dir, "Darkmatter", "cloud-account.json")
}

func randomToken(n int) (string, error) {
	b := make([]byte, n)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(b), nil
}

// StartLogin prepares a PKCE authorization for the loopback listener port and
// returns the URL the user must open in a browser.
func (m *Manager) StartLogin(ctx context.Context, port int) (string, error) {
	if port < 1024 || port > 65535 {
		return "", fmt.Errorf("unsupported loopback port %d", port)
	}
	if _, err := m.publishableKey(ctx); err != nil {
		return "", err
	}
	verifier, err := randomToken(48)
	if err != nil {
		return "", err
	}
	state, err := randomToken(32)
	if err != nil {
		return "", err
	}
	sum := sha256.Sum256([]byte(verifier))
	challenge := base64.RawURLEncoding.EncodeToString(sum[:])

	m.mu.Lock()
	now := m.cfg.Now()
	for k, p := range m.pending {
		if now.Sub(p.created) > pendingLoginTTL {
			delete(m.pending, k)
		}
	}
	if len(m.pending) >= maxPendingLogins {
		oldestKey, oldest := "", now
		for k, p := range m.pending {
			if p.created.Before(oldest) || oldestKey == "" {
				oldestKey, oldest = k, p.created
			}
		}
		delete(m.pending, oldestKey)
	}
	m.pending[state] = pendingLogin{verifier: verifier, created: now}
	m.mu.Unlock()

	handoff, err := url.Parse(m.cfg.HandoffURL)
	if err != nil {
		return "", ErrServiceConfig
	}
	hq := url.Values{}
	hq.Set("dm_local", strconv.Itoa(port)+"."+state)
	handoff.RawQuery = hq.Encode()

	authz, err := url.Parse(m.cfg.APIOrigin + "/auth/v1/authorize")
	if err != nil {
		return "", ErrServiceConfig
	}
	q := url.Values{}
	q.Set("provider", "github")
	q.Set("scopes", "repo")
	q.Set("code_challenge", challenge)
	q.Set("code_challenge_method", "s256")
	q.Set("redirect_to", handoff.String())
	authz.RawQuery = q.Encode()
	return authz.String(), nil
}

// Complete exchanges an authorization code for a session. state must match a
// pending login started by this process; it is consumed exactly once.
func (m *Manager) Complete(ctx context.Context, code, state string) (Profile, error) {
	if !stateRe.MatchString(state) {
		return Profile{}, ErrInvalidState
	}
	m.mu.Lock()
	p, ok := m.pending[state]
	if ok {
		delete(m.pending, state)
	}
	m.mu.Unlock()
	if !ok || m.cfg.Now().Sub(p.created) > pendingLoginTTL {
		return Profile{}, ErrInvalidState
	}
	if !codeRe.MatchString(code) {
		return Profile{}, ErrInvalidCode
	}
	var tok tokenResponse
	if err := m.authPost(ctx, "/auth/v1/token?grant_type=pkce", map[string]string{
		"auth_code":     code,
		"code_verifier": p.verifier,
	}, "", &tok); err != nil {
		return Profile{}, err
	}
	if tok.AccessToken == "" || tok.RefreshToken == "" {
		return Profile{}, errors.New("token_exchange_incomplete")
	}
	sess := storedSession{
		Version:       1,
		APIOrigin:     m.cfg.APIOrigin,
		AccessToken:   tok.AccessToken,
		RefreshToken:  tok.RefreshToken,
		ExpiresAt:     tok.expiresAt(m.cfg.Now()),
		ProviderToken: tok.ProviderToken,
		Profile:       profileFromUser(tok.User),
		SignedInAt:    m.cfg.Now().UTC().Format(time.RFC3339),
		Sync:          SyncState{Status: "never"},
	}
	if sess.Profile.GitHubLogin == "" {
		return Profile{}, errors.New("github_identity_missing")
	}
	if err := m.save(&sess); err != nil {
		return Profile{}, err
	}
	return sess.Profile, nil
}

// Status reports the signed-in profile and starts a background sync when due.
func (m *Manager) Status(ctx context.Context) Status {
	sess, err := m.load()
	if err != nil || sess == nil {
		return Status{Sync: SyncState{Status: "never"}}
	}
	prof := sess.Profile
	st := Status{SignedIn: true, Profile: &prof, Sync: sess.Sync}
	m.mu.Lock()
	if m.syncing {
		st.Sync.Status = "syncing"
	}
	m.mu.Unlock()
	if !m.cfg.DisableBackgroundSync && m.syncDue(sess) {
		m.StartSync()
		st.Sync.Status = "syncing"
	}
	return st
}

func (m *Manager) syncDue(sess *storedSession) bool {
	now := m.cfg.Now()
	parse := func(s string) time.Time {
		t, _ := time.Parse(time.RFC3339, s)
		return t
	}
	switch sess.Sync.Status {
	case "synced":
		return now.Sub(parse(sess.Sync.SyncedAt)) > syncInterval
	case "", "never":
		return true
	default:
		return now.Sub(parse(sess.Sync.AttemptedAt)) > syncRetryInterval
	}
}

// StartSync launches a single asynchronous profile synchronization.
func (m *Manager) StartSync() {
	m.mu.Lock()
	if m.syncing {
		m.mu.Unlock()
		return
	}
	m.syncing = true
	done := make(chan struct{})
	m.syncDone = done
	m.mu.Unlock()
	go func() {
		defer func() {
			m.mu.Lock()
			m.syncing = false
			m.mu.Unlock()
			close(done)
		}()
		ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
		defer cancel()
		_, _ = m.Sync(ctx)
	}()
}

// WaitForSync blocks until any in-flight background sync completes (tests).
func (m *Manager) WaitForSync() {
	m.mu.Lock()
	done := m.syncDone
	m.mu.Unlock()
	if done != nil {
		<-done
	}
}

// Sync synchronizes the GitHub profile, account repositories and imported
// repositories with Decapod Cloud.
func (m *Manager) Sync(ctx context.Context) (SyncState, error) {
	sess, err := m.load()
	if err != nil || sess == nil {
		return SyncState{Status: "never"}, ErrNotSignedIn
	}
	now := m.cfg.Now().UTC()
	state := sess.Sync
	state.AttemptedAt = now.Format(time.RFC3339)
	state.Error = ""

	if err := m.ensureFresh(ctx, sess); err != nil {
		state.Status = "failed"
		state.Error = "session_refresh_failed"
		sess.Sync = state
		_ = m.save(sess)
		return state, err
	}
	imported := m.importedRepositories()
	body := map[string]any{
		"version":               1,
		"surface":               SurfaceLocal,
		"imported_repositories": imported,
	}
	if m.cfg.ClientVersion != "" {
		body["client_version"] = m.cfg.ClientVersion
	}
	if sess.ProviderToken != "" {
		body["github_token"] = sess.ProviderToken
	}
	var res struct {
		Status                       string `json:"status"`
		GitHubLogin                  string `json:"github_login"`
		AccountRepositoryCount       int    `json:"account_repository_count"`
		ImportedRepositoryCount      int    `json:"imported_repository_count"`
		AccountRepositoriesRefreshed bool   `json:"account_repositories_refreshed"`
		SyncedAt                     string `json:"synced_at"`
	}
	err = m.authPost(ctx, onboardingPrefix+"/darkmatter-profile-sync", body, sess.AccessToken, &res)
	var he *httpError
	switch {
	case err == nil && res.Status == "synced":
		state.Status = "synced"
		state.SyncedAt = now.Format(time.RFC3339)
		if t, perr := time.Parse(time.RFC3339, res.SyncedAt); perr == nil {
			state.SyncedAt = t.UTC().Format(time.RFC3339)
		}
		state.AccountRepositoryCount = res.AccountRepositoryCount
		state.ImportedRepositoryCount = res.ImportedRepositoryCount
		state.AccountRepositoriesRefreshed = res.AccountRepositoriesRefreshed
		if !res.AccountRepositoriesRefreshed && sess.ProviderToken != "" {
			// GitHub rejected the stored token (expired or revoked).
			sess.ProviderToken = ""
		}
	case errors.As(err, &he) && (he.status == http.StatusNotFound || he.status == http.StatusMethodNotAllowed || he.code == "unsupported_operation" || he.code == "method_not_allowed"):
		state.Status = "pending_service"
		state.Error = "Repository sync is not yet available from Decapod Cloud; it will retry automatically."
	case errors.As(err, &he) && he.status == http.StatusUnauthorized:
		state.Status = "failed"
		state.Error = "Decapod Cloud session expired. Sign in again."
	case errors.As(err, &he):
		state.Status = "failed"
		state.Error = "Decapod Cloud rejected the sync (" + he.codeOrStatus() + ")."
	default:
		state.Status = "failed"
		state.Error = "Decapod Cloud is unreachable; sync will retry automatically."
	}
	if err == nil && res.Status != "synced" {
		state.Status = "failed"
		state.Error = "Unexpected sync response from Decapod Cloud."
	}
	if state.ImportedRepositoryCount == 0 && state.Status != "synced" {
		state.ImportedRepositoryCount = len(imported)
	}
	sess.Sync = state
	if serr := m.save(sess); serr != nil {
		return state, serr
	}
	if state.Status != "synced" {
		if err == nil {
			err = errors.New(state.Status)
		}
		return state, err
	}
	return state, nil
}

// Logout revokes the remote session best-effort and deletes local custody.
func (m *Manager) Logout(ctx context.Context) error {
	sess, _ := m.load()
	if sess != nil && sess.AccessToken != "" {
		_ = m.authPost(ctx, "/auth/v1/logout?scope=local", map[string]string{}, sess.AccessToken, nil)
	}
	err := os.Remove(m.sessionPath())
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	return nil
}

func (m *Manager) importedRepositories() []string {
	if m.cfg.ImportedRepositories == nil {
		return []string{}
	}
	seen := map[string]bool{}
	out := []string{}
	for _, raw := range m.cfg.ImportedRepositories() {
		s := strings.TrimSpace(raw)
		if !validSlug(s) || seen[strings.ToLower(s)] {
			continue
		}
		seen[strings.ToLower(s)] = true
		out = append(out, s)
		if len(out) >= maxImportedRepos {
			break
		}
	}
	sort.Strings(out)
	return out
}

func validSlug(s string) bool {
	if !repoSlugRe.MatchString(s) {
		return false
	}
	for _, p := range strings.Split(s, "/") {
		if p == "." || p == ".." || strings.Contains(p, "..") || strings.HasPrefix(p, "-") {
			return false
		}
	}
	return true
}

func (m *Manager) ensureFresh(ctx context.Context, sess *storedSession) error {
	if sess.ExpiresAt > m.cfg.Now().Add(60*time.Second).Unix() {
		return nil
	}
	var tok tokenResponse
	if err := m.authPost(ctx, "/auth/v1/token?grant_type=refresh_token", map[string]string{
		"refresh_token": sess.RefreshToken,
	}, "", &tok); err != nil {
		return err
	}
	if tok.AccessToken == "" || tok.RefreshToken == "" {
		return errors.New("refresh_incomplete")
	}
	sess.AccessToken = tok.AccessToken
	sess.RefreshToken = tok.RefreshToken
	sess.ExpiresAt = tok.expiresAt(m.cfg.Now())
	if tok.ProviderToken != "" {
		sess.ProviderToken = tok.ProviderToken
	}
	if p := profileFromUser(tok.User); p.GitHubLogin != "" {
		sess.Profile = p
	}
	return m.save(sess)
}

// ---------------------------------------------------------------- transport

type tokenResponse struct {
	AccessToken   string          `json:"access_token"`
	RefreshToken  string          `json:"refresh_token"`
	ExpiresIn     int64           `json:"expires_in"`
	ExpiresAt     int64           `json:"expires_at"`
	ProviderToken string          `json:"provider_token"`
	User          json.RawMessage `json:"user"`
}

func (t tokenResponse) expiresAt(now time.Time) int64 {
	if t.ExpiresAt > 0 {
		return t.ExpiresAt
	}
	if t.ExpiresIn > 0 {
		return now.Add(time.Duration(t.ExpiresIn) * time.Second).Unix()
	}
	return now.Add(time.Hour).Unix()
}

type httpError struct {
	status int
	code   string
}

func (e *httpError) Error() string { return "cloud_http_" + e.codeOrStatus() }
func (e *httpError) codeOrStatus() string {
	if e.code != "" {
		return e.code
	}
	return strconv.Itoa(e.status)
}

func (m *Manager) publishableKey(ctx context.Context) (string, error) {
	m.mu.Lock()
	key := m.pubKey
	m.mu.Unlock()
	if key != "" {
		return key, nil
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, m.cfg.APIOrigin+onboardingPrefix+"/config", nil)
	if err != nil {
		return "", ErrServiceConfig
	}
	req.Header.Set("Accept", "application/json")
	resp, err := m.cfg.HTTPClient.Do(req)
	if err != nil {
		return "", ErrServiceConfig
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return "", ErrServiceConfig
	}
	var cfg struct {
		ProjectOrigin  string `json:"project_origin"`
		PublishableKey string `json:"publishable_key"`
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, 64*1024)).Decode(&cfg); err != nil {
		return "", ErrServiceConfig
	}
	if strings.TrimRight(cfg.ProjectOrigin, "/") != m.cfg.APIOrigin || !publishableRe.MatchString(cfg.PublishableKey) {
		return "", ErrServiceConfig
	}
	m.mu.Lock()
	m.pubKey = cfg.PublishableKey
	m.mu.Unlock()
	return cfg.PublishableKey, nil
}

func (m *Manager) authPost(ctx context.Context, path string, body any, bearer string, out any) error {
	key, err := m.publishableKey(ctx)
	if err != nil {
		return err
	}
	raw, err := json.Marshal(body)
	if err != nil {
		return err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, m.cfg.APIOrigin+path, bytes.NewReader(raw))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")
	req.Header.Set("apikey", key)
	if bearer != "" {
		req.Header.Set("Authorization", "Bearer "+bearer)
	}
	resp, err := m.cfg.HTTPClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	data, _ := io.ReadAll(io.LimitReader(resp.Body, maxResponseBytes))
	if resp.StatusCode < 200 || resp.StatusCode > 299 {
		he := &httpError{status: resp.StatusCode}
		var envelope struct {
			Error     json.RawMessage `json:"error"`
			ErrorCode string          `json:"error_code"`
			Code      string          `json:"code"`
		}
		if json.Unmarshal(data, &envelope) == nil {
			var nested struct {
				Code string `json:"code"`
			}
			var flat string
			switch {
			case json.Unmarshal(envelope.Error, &nested) == nil && nested.Code != "":
				he.code = nested.Code
			case json.Unmarshal(envelope.Error, &flat) == nil && flat != "":
				he.code = flat
			case envelope.ErrorCode != "":
				he.code = envelope.ErrorCode
			case envelope.Code != "":
				he.code = envelope.Code
			}
		}
		if len(he.code) > 64 {
			he.code = he.code[:64]
		}
		return he
	}
	if out == nil || len(bytes.TrimSpace(data)) == 0 {
		return nil
	}
	return json.Unmarshal(data, out)
}

func profileFromUser(raw json.RawMessage) Profile {
	var u struct {
		ID           string         `json:"id"`
		Email        string         `json:"email"`
		UserMetadata map[string]any `json:"user_metadata"`
		Identities   []struct {
			Provider     string         `json:"provider"`
			IdentityData map[string]any `json:"identity_data"`
		} `json:"identities"`
	}
	if len(raw) == 0 || json.Unmarshal(raw, &u) != nil {
		return Profile{}
	}
	str := func(m map[string]any, keys ...string) string {
		for _, k := range keys {
			if v, ok := m[k].(string); ok && strings.TrimSpace(v) != "" {
				return strings.TrimSpace(v)
			}
		}
		return ""
	}
	meta := u.UserMetadata
	for _, id := range u.Identities {
		if id.Provider == "github" && id.IdentityData != nil {
			if str(meta, "user_name", "preferred_username") == "" {
				meta = id.IdentityData
			}
		}
	}
	p := Profile{
		UserID:      u.ID,
		Email:       strings.TrimSpace(u.Email),
		GitHubLogin: str(meta, "user_name", "preferred_username"),
		GitHubID:    str(meta, "provider_id", "sub"),
		Name:        str(meta, "full_name", "name"),
		AvatarURL:   str(meta, "avatar_url", "picture"),
	}
	if a, err := url.Parse(p.AvatarURL); err != nil || a.Scheme != "https" || a.User != nil {
		p.AvatarURL = ""
	}
	if len(p.GitHubLogin) > 39 || strings.ContainsAny(p.GitHubLogin, " /\\<>\"'") {
		p.GitHubLogin = ""
	}
	return p
}

// ---------------------------------------------------------------- custody

func (m *Manager) sessionPath() string {
	if strings.TrimSpace(m.cfg.SessionPath) != "" {
		return m.cfg.SessionPath
	}
	return DefaultSessionPath()
}

func (m *Manager) load() (*storedSession, error) {
	raw, err := os.ReadFile(m.sessionPath())
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil, nil
		}
		return nil, err
	}
	var sess storedSession
	if err := json.Unmarshal(raw, &sess); err != nil {
		return nil, err
	}
	if sess.Version != 1 || sess.AccessToken == "" || sess.RefreshToken == "" || sess.APIOrigin != m.cfg.APIOrigin {
		return nil, nil
	}
	return &sess, nil
}

func (m *Manager) save(sess *storedSession) error {
	path := m.sessionPath()
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return err
	}
	raw, err := json.MarshalIndent(sess, "", "  ")
	if err != nil {
		return err
	}
	tmp, err := os.CreateTemp(filepath.Dir(path), ".cloud-account-*.json")
	if err != nil {
		return err
	}
	tmpName := tmp.Name()
	defer os.Remove(tmpName)
	if err := tmp.Chmod(0o600); err != nil {
		tmp.Close()
		return err
	}
	if _, err := tmp.Write(raw); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	return os.Rename(tmpName, path)
}
