// Package cloudaccount implements local Darkmatter sign-in with GitHub through
// the Darkmatter Pro authentication service.
//
// Flow: the loopback server starts an OAuth PKCE authorization against
// https://api.decapodlabs.ai/auth/v1/authorize with redirect_to pointing at the
// hosted Darkmatter page, which forwards only the single-use authorization code
// and the opaque state back to http://127.0.0.1:<port>/api/v1/cloud/auth/callback.
// The verifier never leaves this process, so a forwarded code is useless to any
// other party. Exchanging the code creates (or signs in) the hosted account
// session; afterwards the client synchronizes the GitHub profile, the account's
// repositories and the repositories imported into this Darkmatter estate with
// the darkmatter-profile-sync edge action, and can query authoritative
// Darkmatter Pro entitlement and billing status. Credentials are stored only in
// a mode-0600 file under the user's configuration directory.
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
	DefaultAPIOrigin           = "https://api.decapodlabs.ai"
	FallbackControlPlaneOrigin = "https://goyxpcmxetztjlrrcwew.supabase.co"
	DefaultHandoffURL          = "https://decapodlabs.ai/darkmatter/"
	DefaultCloudWebURL         = "https://decapodlabs.ai/darkmatter/"
	onboardingPrefix           = "/functions/v1/decapod-onboarding"
	SurfaceLocal               = "local_desktop"
	maxResponseBytes           = 1 << 20
	maxImportedRepos           = 500
	pendingLoginTTL            = 10 * time.Minute
	maxPendingLogins           = 8
	syncInterval               = 24 * time.Hour
	syncRetryInterval          = 10 * time.Minute
)

var (
	ErrNotSignedIn        = errors.New("not_signed_in")
	ErrInvalidState       = errors.New("invalid_or_expired_state")
	ErrInvalidCode        = errors.New("invalid_authorization_code")
	ErrServiceConfig      = errors.New("cloud_auth_configuration_unavailable")
	ErrStepUpRequired     = errors.New("step_up_verification_required")
	ErrBillingUnavailable = errors.New("billing_portal_unavailable")

	stateRe         = regexp.MustCompile(`^[A-Za-z0-9_-]{32,128}$`)
	codeRe          = regexp.MustCompile(`^[A-Za-z0-9_-]{8,256}$`)
	publishableRe   = regexp.MustCompile(`^sb_publishable_[A-Za-z0-9_-]{8,200}$`)
	repoSlugRe      = regexp.MustCompile(`^[A-Za-z0-9_.-]{1,100}/[A-Za-z0-9_.-]{1,100}$`)
	clientVersionRe = regexp.MustCompile(`^[0-9A-Za-z.+-]{1,32}$`)
)

// Config wires a Manager. Zero values select production defaults.
type Config struct {
	APIOrigin      string
	FallbackOrigin string
	HandoffURL     string
	SessionPath    string
	ClientVersion  string
	HTTPClient     *http.Client
	Now            func() time.Time
	// ImportedRepositories returns GitHub owner/repo slugs of repositories
	// imported into this Darkmatter estate.
	ImportedRepositories func() []string
	// DisableBackgroundSync makes Status never start an automatic sync (tests).
	DisableBackgroundSync bool
}

// AccountStatusSnapshot is the authoritative server-verified entitlement and
// billing summary for the signed-in Darkmatter Pro account.
type AccountStatusSnapshot struct {
	Status                 string
	AccountID              string
	BackendAuthorized      bool
	BackendAuthorizedKnown bool
	DarkmatterAuthorized   bool
	ProjectID              string
	Repository             string
	OrganizationID         string
	CloudOrgID             string
	OrganizationSlug       string
	Admin                  bool
	Role                   string
	RoleVerified           bool
	MarketingEligibility   string
	Organizations          []map[string]any
	Projects               []any
	ProjectDetails         []any
	EnrolledRepos          []string
	Reservations           []map[string]any
	SettlementVerified     bool
	PaymentStatus          string
	BillingPortalAvailable *bool
	PriorPurchaser         bool
	PromotionalSuppressed  bool
	ActivationStage        string
	ResumeActivationURL    string
	SetupURL               string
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

// Manager owns local Darkmatter Pro account custody.
type Manager struct {
	cfg Config

	mu       sync.Mutex
	pending  map[string]pendingLogin
	pubKeys  map[string]string
	syncing  bool
	syncDone chan struct{}
}

func New(cfg Config) *Manager {
	if strings.TrimSpace(cfg.APIOrigin) == "" {
		cfg.APIOrigin = DefaultAPIOrigin
	}
	cfg.APIOrigin = strings.TrimRight(cfg.APIOrigin, "/")
	if strings.TrimSpace(cfg.FallbackOrigin) == "" && cfg.APIOrigin == DefaultAPIOrigin {
		cfg.FallbackOrigin = FallbackControlPlaneOrigin
	}
	cfg.FallbackOrigin = strings.TrimRight(strings.TrimSpace(cfg.FallbackOrigin), "/")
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
	return &Manager{cfg: cfg, pending: map[string]pendingLogin{}, pubKeys: map[string]string{}}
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
		state.Error = "Repository sync is not yet available from Darkmatter Pro; it will retry automatically."
	case errors.As(err, &he) && he.status == http.StatusUnauthorized:
		state.Status = "failed"
		state.Error = "Darkmatter Pro session expired. Sign in again."
	case errors.As(err, &he):
		state.Status = "failed"
		state.Error = "Darkmatter Pro rejected the sync (" + he.codeOrStatus() + ")."
	default:
		state.Status = "failed"
		state.Error = "Darkmatter Pro is unreachable; sync will retry automatically."
	}
	if err == nil && res.Status != "synced" {
		state.Status = "failed"
		state.Error = "Unexpected sync response from Darkmatter Pro."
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

// FetchAccountStatus queries the authoritative Darkmatter Pro onboarding
// service for the signed-in account's organizations, projects, reservations,
// billing posture, and optional per-repository entitlement.
func (m *Manager) FetchAccountStatus(ctx context.Context, projectID string) (*AccountStatusSnapshot, error) {
	sess, err := m.load()
	if err != nil || sess == nil {
		return nil, ErrNotSignedIn
	}
	if err := m.ensureFresh(ctx, sess); err != nil {
		return nil, err
	}

	var dir map[string]any
	if err := m.postOnboarding(ctx, "/account-status", map[string]any{"version": 1}, sess.AccessToken, &dir); err != nil {
		return nil, err
	}
	snap := &AccountStatusSnapshot{
		EnrolledRepos: []string{},
		Projects:      []any{},
	}
	mergeAccountDirPayload(snap, dir)

	cleanProject := strings.TrimSpace(projectID)
	if validSlug(cleanProject) {
		var projRes map[string]any
		if pErr := m.postOnboarding(ctx, "/account-status", map[string]any{
			"version":    1,
			"project_id": cleanProject,
		}, sess.AccessToken, &projRes); pErr == nil && projRes != nil {
			applyProjectAccessPayload(snap, cleanProject, projRes)
		}
	}

	orgID := pickAuthoritativeOrgID(snap)
	if orgID != "" {
		var billingRes map[string]any
		if bErr := m.postOnboarding(ctx, "/billing-manage", map[string]any{
			"version":         1,
			"action":          "status",
			"organization_id": orgID,
		}, sess.AccessToken, &billingRes); bErr == nil && billingRes != nil {
			applyBillingStatusPayload(snap, billingRes)
		}
	}

	finalizeAccountStatusFlags(snap)
	return snap, nil
}

// VerifyRepositoryEntitlement verifies server-side whether the signed-in
// account holds an active Darkmatter Pro backend entitlement for targetRepo.
// Always fails closed on missing, revoked, denied, or mismatched responses.
func (m *Manager) VerifyRepositoryEntitlement(ctx context.Context, targetRepo string) (bool, error) {
	cleanTarget := strings.TrimSpace(targetRepo)
	if !validSlug(cleanTarget) {
		return false, nil
	}
	sess, err := m.load()
	if err != nil || sess == nil {
		return false, ErrNotSignedIn
	}
	if err := m.ensureFresh(ctx, sess); err != nil {
		return false, err
	}
	var res map[string]any
	if err := m.postOnboarding(ctx, "/account-status", map[string]any{
		"version":    1,
		"project_id": cleanTarget,
	}, sess.AccessToken, &res); err != nil {
		return false, err
	}
	return isAuthoritativeRepoEntitled(res, cleanTarget), nil
}

// BillingPortalURL creates a Stripe Billing Portal session for the signed-in
// account's organization using the verified Darkmatter Pro session.
func (m *Manager) BillingPortalURL(ctx context.Context, organizationID, projectID string) (string, error) {
	sess, err := m.load()
	if err != nil || sess == nil {
		return "", ErrNotSignedIn
	}
	if err := m.ensureFresh(ctx, sess); err != nil {
		return "", err
	}
	orgID := strings.TrimSpace(organizationID)
	if orgID == "" {
		snap, err := m.FetchAccountStatus(ctx, projectID)
		if err != nil {
			return "", err
		}
		orgID = pickAuthoritativeOrgID(snap)
	}
	if orgID == "" {
		return "", ErrBillingUnavailable
	}
	var res map[string]any
	if err := m.postOnboarding(ctx, "/billing-portal", map[string]any{
		"version":         1,
		"organization_id": orgID,
	}, sess.AccessToken, &res); err != nil {
		var he *httpError
		if errors.As(err, &he) && (he.status == http.StatusForbidden || strings.EqualFold(he.code, "AAL2_STEP_UP_REQUIRED") || strings.EqualFold(he.code, "mfa_step_up_required")) {
			return "", ErrStepUpRequired
		}
		return "", err
	}
	for _, key := range []string{"portal_url", "url"} {
		if raw, ok := res[key].(string); ok && strings.TrimSpace(raw) != "" {
			return strings.TrimSpace(raw), nil
		}
	}
	return "", ErrBillingUnavailable
}

func isDeniedEntitlementStatus(raw string) bool {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "revoked", "suspended", "inactive", "canceled", "cancelled", "unpaid", "expired", "denied", "unverified", "pending", "entitlement_required", "admin_approval_required":
		return true
	default:
		return false
	}
}

func isProjectMapEntitled(m map[string]any) bool {
	if m == nil {
		return false
	}
	for _, boolKey := range []string{"backend_authorized", "entitled", "pro_active", "active", "authorized", "verified_entitlement"} {
		if b, ok := m[boolKey].(bool); ok && !b {
			return false
		}
	}
	for _, stKey := range []string{"status", "entitlement_status", "subscription_status"} {
		if s, ok := m[stKey].(string); ok && isDeniedEntitlementStatus(s) {
			return false
		}
	}
	return true
}

func hasPositiveProjectEntitlement(m map[string]any) bool {
	if !isProjectMapEntitled(m) {
		return false
	}
	for _, boolKey := range []string{"backend_authorized", "entitled", "pro_active", "verified_entitlement"} {
		if b, ok := m[boolKey].(bool); ok && b {
			return true
		}
	}
	for _, stKey := range []string{"status", "entitlement_status", "subscription_status"} {
		if s, ok := m[stKey].(string); ok && strings.EqualFold(strings.TrimSpace(s), "active") {
			return true
		}
	}
	return false
}

func extractRepoSlugFromMap(m map[string]any) string {
	for _, k := range []string{"repository", "repo", "github_repo", "repo_slug", "project_id", "full_name", "slug", "name"} {
		if s, ok := m[k].(string); ok {
			trimmed := strings.TrimSuffix(strings.TrimSpace(s), ".git")
			if validSlug(trimmed) {
				return trimmed
			}
		}
	}
	return ""
}

func isAuthoritativeRepoEntitled(res map[string]any, targetRepo string) bool {
	if res == nil || !validSlug(targetRepo) {
		return false
	}
	if status, ok := res["status"].(string); ok && isDeniedEntitlementStatus(status) {
		return false
	}
	if auth, hasAuth := res["backend_authorized"].(bool); hasAuth {
		if !auth {
			return false
		}
		for _, k := range []string{"project_id", "repository", "repo"} {
			if s, ok := res[k].(string); ok && strings.TrimSpace(s) != "" {
				trimmed := strings.TrimSuffix(strings.TrimSpace(s), ".git")
				if !strings.EqualFold(trimmed, targetRepo) {
					return false
				}
			}
		}
		return true
	}
	for _, listKey := range []string{"project_details", "projects", "repositories"} {
		items, ok := res[listKey].([]any)
		if !ok {
			continue
		}
		for _, item := range items {
			m, ok := item.(map[string]any)
			if !ok {
				continue
			}
			slug := extractRepoSlugFromMap(m)
			if slug != "" && strings.EqualFold(slug, targetRepo) && hasPositiveProjectEntitlement(m) {
				return true
			}
		}
	}
	return false
}

func appendUniqueRepo(repos []string, slug string) []string {
	clean := strings.TrimSuffix(strings.TrimSpace(slug), ".git")
	if !validSlug(clean) {
		return repos
	}
	for _, existing := range repos {
		if strings.EqualFold(existing, clean) {
			return repos
		}
	}
	return append(repos, clean)
}

func removeRepoCaseInsensitive(repos []string, slug string) []string {
	if len(repos) == 0 {
		return repos
	}
	out := make([]string, 0, len(repos))
	for _, existing := range repos {
		if !strings.EqualFold(existing, slug) {
			out = append(out, existing)
		}
	}
	return out
}

func mergeAccountDirPayload(snap *AccountStatusSnapshot, dir map[string]any) {
	if snap == nil || dir == nil {
		return
	}
	if s, ok := dir["status"].(string); ok {
		snap.Status = strings.TrimSpace(s)
	}
	if s, ok := dir["account_id"].(string); ok {
		snap.AccountID = strings.TrimSpace(s)
	}
	if b, ok := dir["backend_authorized"].(bool); ok {
		snap.BackendAuthorized = b
	}
	if b, ok := dir["darkmatter_authorized"].(bool); ok {
		snap.DarkmatterAuthorized = b
	}
	if s, ok := dir["marketing_eligibility"].(string); ok {
		snap.MarketingEligibility = strings.ToLower(strings.TrimSpace(s))
	}
	if s, ok := dir["organization_id"].(string); ok && strings.TrimSpace(s) != "" {
		snap.OrganizationID = strings.TrimSpace(s)
	}
	if s, ok := dir["cloud_org_id"].(string); ok && strings.TrimSpace(s) != "" {
		snap.CloudOrgID = strings.TrimSpace(s)
	}
	if b, ok := dir["admin"].(bool); ok {
		snap.Admin = b
	}
	if b, ok := dir["settlement_verified"].(bool); ok && b {
		snap.SettlementVerified = true
	}
	if s, ok := dir["payment_status"].(string); ok && strings.TrimSpace(s) != "" {
		snap.PaymentStatus = strings.ToLower(strings.TrimSpace(s))
	}
	if b, ok := dir["prior_purchaser"].(bool); ok && b {
		snap.PriorPurchaser = true
	}
	if b, ok := dir["promotional_suppressed"].(bool); ok && b {
		snap.PromotionalSuppressed = true
	}
	if s, ok := dir["activation_stage"].(string); ok && strings.TrimSpace(s) != "" {
		snap.ActivationStage = strings.TrimSpace(s)
	}
	if s, ok := dir["resume_activation_url"].(string); ok && strings.TrimSpace(s) != "" {
		snap.ResumeActivationURL = strings.TrimSpace(s)
	}
	if s, ok := dir["setup_url"].(string); ok && strings.TrimSpace(s) != "" {
		snap.SetupURL = strings.TrimSpace(s)
	}
	if orgs, ok := dir["organizations"].([]any); ok {
		for _, raw := range orgs {
			if m, ok := raw.(map[string]any); ok {
				snap.Organizations = append(snap.Organizations, m)
			}
		}
	}
	if resList, ok := dir["reservations"].([]any); ok {
		for _, raw := range resList {
			if m, ok := raw.(map[string]any); ok {
				snap.Reservations = append(snap.Reservations, m)
			}
		}
	}
	for _, listKey := range []string{"projects", "project_details"} {
		items, ok := dir[listKey].([]any)
		if !ok {
			continue
		}
		if listKey == "projects" {
			snap.Projects = append(snap.Projects, items...)
		} else {
			snap.ProjectDetails = append(snap.ProjectDetails, items...)
		}
		for _, item := range items {
			switch v := item.(type) {
			case string:
				snap.EnrolledRepos = appendUniqueRepo(snap.EnrolledRepos, v)
			case map[string]any:
				if !isProjectMapEntitled(v) {
					continue
				}
				if slug := extractRepoSlugFromMap(v); slug != "" {
					snap.EnrolledRepos = appendUniqueRepo(snap.EnrolledRepos, slug)
				}
			}
		}
	}
}

func applyProjectAccessPayload(snap *AccountStatusSnapshot, projectID string, projRes map[string]any) {
	if snap == nil || projRes == nil {
		return
	}
	snap.ProjectID = projectID
	if s, ok := projRes["status"].(string); ok && strings.TrimSpace(s) != "" {
		snap.Status = strings.TrimSpace(s)
	}
	if s, ok := projRes["organization_id"].(string); ok && strings.TrimSpace(s) != "" {
		snap.OrganizationID = strings.TrimSpace(s)
	}
	if s, ok := projRes["cloud_org_id"].(string); ok && strings.TrimSpace(s) != "" {
		snap.CloudOrgID = strings.TrimSpace(s)
	}
	if b, ok := projRes["admin"].(bool); ok {
		snap.Admin = b
	}
	if b, ok := projRes["darkmatter_authorized"].(bool); ok {
		snap.DarkmatterAuthorized = b
	}
	for _, roleKey := range []string{"verified_role", "seat_role", "role"} {
		if r, ok := projRes[roleKey].(string); ok && strings.TrimSpace(r) != "" {
			norm := strings.ToLower(strings.TrimSpace(r))
			if norm == "overseer" {
				norm = "observer"
			}
			snap.Role = norm
			snap.RoleVerified = true
			break
		}
	}
	if b, ok := projRes["backend_authorized"].(bool); ok {
		snap.BackendAuthorizedKnown = true
		snap.BackendAuthorized = b
	}
	if isAuthoritativeRepoEntitled(projRes, projectID) {
		snap.EnrolledRepos = appendUniqueRepo(snap.EnrolledRepos, projectID)
	} else if snap.BackendAuthorizedKnown && !snap.BackendAuthorized {
		snap.EnrolledRepos = removeRepoCaseInsensitive(snap.EnrolledRepos, projectID)
	}
}

func applyBillingStatusPayload(snap *AccountStatusSnapshot, billingRes map[string]any) {
	if snap == nil || billingRes == nil {
		return
	}
	if b, ok := billingRes["billing_portal_available"].(bool); ok {
		v := b
		snap.BillingPortalAvailable = &v
	}
	if resList, ok := billingRes["reservations"].([]any); ok && len(resList) > 0 {
		snap.Reservations = make([]map[string]any, 0, len(resList))
		for _, raw := range resList {
			if m, ok := raw.(map[string]any); ok {
				snap.Reservations = append(snap.Reservations, m)
			}
		}
	}
	if b, ok := billingRes["settlement_verified"].(bool); ok && b {
		snap.SettlementVerified = true
	}
	if s, ok := billingRes["payment_status"].(string); ok && strings.TrimSpace(s) != "" {
		snap.PaymentStatus = strings.ToLower(strings.TrimSpace(s))
	}
	if s, ok := billingRes["activation_stage"].(string); ok && strings.TrimSpace(s) != "" {
		snap.ActivationStage = strings.TrimSpace(s)
	}
	if s, ok := billingRes["resume_activation_url"].(string); ok && strings.TrimSpace(s) != "" {
		snap.ResumeActivationURL = strings.TrimSpace(s)
	}
	qty := jsonIntField(billingRes, "quantity")
	obsQty := jsonIntField(billingRes, "overseer_quantity")
	status, _ := billingRes["status"].(string)
	if strings.EqualFold(strings.TrimSpace(status), "active") && (qty > 0 || obsQty > 0 || len(snap.Reservations) > 0) {
		snap.SettlementVerified = true
		if snap.PaymentStatus == "" {
			snap.PaymentStatus = "paid"
		}
	}
}

func jsonIntField(m map[string]any, key string) int {
	switch v := m[key].(type) {
	case float64:
		return int(v)
	case int:
		return v
	default:
		return 0
	}
}

func pickAuthoritativeOrgID(snap *AccountStatusSnapshot) string {
	if snap == nil {
		return ""
	}
	if snap.OrganizationID != "" {
		return snap.OrganizationID
	}
	if snap.CloudOrgID != "" {
		return snap.CloudOrgID
	}
	for _, org := range snap.Organizations {
		if admin, ok := org["admin"].(bool); ok && admin {
			if id := orgIDFromMap(org); id != "" {
				return id
			}
		}
	}
	for _, org := range snap.Organizations {
		if id := orgIDFromMap(org); id != "" {
			return id
		}
	}
	return ""
}

func orgIDFromMap(org map[string]any) string {
	for _, k := range []string{"id", "organization_id", "cloud_org_id"} {
		if s, ok := org[k].(string); ok && strings.TrimSpace(s) != "" {
			return strings.TrimSpace(s)
		}
	}
	return ""
}

func finalizeAccountStatusFlags(snap *AccountStatusSnapshot) {
	if snap == nil {
		return
	}
	for _, org := range snap.Organizations {
		for _, k := range []string{"scm_owner_slug", "slug", "name"} {
			if s, ok := org[k].(string); ok && strings.TrimSpace(s) != "" {
				if snap.OrganizationSlug == "" {
					snap.OrganizationSlug = strings.TrimSpace(s)
				}
				break
			}
		}
	}
	if snap.PaymentStatus == "paid" || snap.PaymentStatus == "settled" || snap.BackendAuthorized || len(snap.EnrolledRepos) > 0 || len(snap.Reservations) > 0 {
		snap.SettlementVerified = true
	}
	if snap.SettlementVerified || snap.MarketingEligibility == "paid" {
		snap.PriorPurchaser = true
	}
	if snap.PriorPurchaser || snap.MarketingEligibility == "paid" || snap.MarketingEligibility == "suppressed" || snap.MarketingEligibility == "ineligible" {
		snap.PromotionalSuppressed = true
	}
}

func (m *Manager) apiOrigins() []string {
	origins := []string{m.cfg.APIOrigin}
	if m.cfg.FallbackOrigin != "" && m.cfg.FallbackOrigin != m.cfg.APIOrigin {
		origins = append(origins, m.cfg.FallbackOrigin)
	}
	return origins
}

func shouldFallbackOnErr(err error) bool {
	if err == nil {
		return false
	}
	var he *httpError
	if errors.As(err, &he) {
		return he.status == http.StatusBadGateway || he.status == http.StatusServiceUnavailable || he.status == http.StatusGatewayTimeout
	}
	return true
}

func (m *Manager) postOnboarding(ctx context.Context, subPath string, body any, bearer string, out any) error {
	var lastErr error
	for idx, origin := range m.apiOrigins() {
		err := m.authPostOrigin(ctx, origin, onboardingPrefix+subPath, body, bearer, out)
		if err == nil {
			return nil
		}
		lastErr = err
		if idx == 0 && shouldFallbackOnErr(err) {
			continue
		}
		return err
	}
	return lastErr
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
	return m.publishableKeyForOrigin(ctx, m.cfg.APIOrigin)
}

func (m *Manager) publishableKeyForOrigin(ctx context.Context, origin string) (string, error) {
	origin = strings.TrimRight(strings.TrimSpace(origin), "/")
	m.mu.Lock()
	key := m.pubKeys[origin]
	m.mu.Unlock()
	if key != "" {
		return key, nil
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, origin+onboardingPrefix+"/config", nil)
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
	if strings.TrimRight(cfg.ProjectOrigin, "/") != origin || !publishableRe.MatchString(cfg.PublishableKey) {
		return "", ErrServiceConfig
	}
	m.mu.Lock()
	m.pubKeys[origin] = cfg.PublishableKey
	m.mu.Unlock()
	return cfg.PublishableKey, nil
}

func (m *Manager) authPost(ctx context.Context, path string, body any, bearer string, out any) error {
	return m.authPostOrigin(ctx, m.cfg.APIOrigin, path, body, bearer, out)
}

func (m *Manager) authPostOrigin(ctx context.Context, origin, path string, body any, bearer string, out any) error {
	key, err := m.publishableKeyForOrigin(ctx, origin)
	if err != nil {
		return err
	}
	raw, err := json.Marshal(body)
	if err != nil {
		return err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, origin+path, bytes.NewReader(raw))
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
