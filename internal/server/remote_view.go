package server

import (
	"bytes"
	"context"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/DecapodLabs/darkmatter/internal/manifold"
	"github.com/DecapodLabs/darkmatter/internal/snapshot"
	"github.com/DecapodLabs/darkmatter/internal/sqliteadapter"
)

const (

	RemoteViewSchemaVersion = "darkmatter.remote_view.v1"

	RemoteViewAuditSchemaVersion = "darkmatter.remote_view_audit.v1"

	RemoteViewAuditEventType = "remote_view_audit"

	maxRemoteViewConfigBytes   = 1024 * 1024
	defaultMaxAuditEntries     = 4096
	minRemoteViewTokenRawBytes = 16
	maxRemoteViewTokenRawBytes = 512
)

var (
	safeOrgIDPattern     = regexp.MustCompile(`^[a-zA-Z0-9._:-]{1,128}$`)
	safePrincipalPattern = regexp.MustCompile(`^[a-zA-Z0-9._@:/+-]{1,160}$`)
	safeTokenIDPattern   = regexp.MustCompile(`^[a-zA-Z0-9._:-]{1,128}$`)
	sha256HexPattern     = regexp.MustCompile(`^[0-9a-fA-F]{64}$`)
	bearerSecretRe       = regexp.MustCompile(`(?i)\bbearer\s+\S+`)
	queryTokenSecretRe   = regexp.MustCompile(`(?i)\b(?:access_token|token|secret|authorization)=[^&\s]+`)
)

type RemoteViewConfig struct {
	SchemaVersion        string                `json:"schema_version,omitempty"`
	Enabled              bool                  `json:"enabled"`
	OrgID                string                `json:"org_id,omitempty"`
	AllowedHosts         []string              `json:"allowed_hosts,omitempty"`
	AllowNonLoopbackBind bool                  `json:"allow_non_loopback_bind,omitempty"`
	Tokens               []RemoteViewTokenSpec `json:"tokens"`
	AuditLogPath         string                `json:"audit_log_path,omitempty"`
	MaxAuditEntries      int                   `json:"max_audit_entries,omitempty"`
	Now                  func() time.Time      `json:"-"`
}

type RemoteViewTokenSpec struct {
	TokenID      string    `json:"token_id"`
	Token        string    `json:"token,omitempty"`
	TokenSHA256  string    `json:"token_sha256,omitempty"`
	Principal    string    `json:"principal"`
	OrgID        string    `json:"org_id"`
	AllowedRepos []string  `json:"allowed_repos"`
	ExpiresAt    time.Time `json:"expires_at"`
	Revoked      bool      `json:"revoked,omitempty"`
}

type RemoteViewPrincipal struct {
	TokenID      string    `json:"token_id"`
	Principal    string    `json:"principal"`
	OrgID        string    `json:"org_id"`
	AllowedRepos []string  `json:"allowed_repos"`
	ExpiresAt    time.Time `json:"expires_at"`

	allowedSet map[string]struct{}
}

func (p RemoteViewPrincipal) AllowsRepo(repoID string) bool {
	key := strings.TrimSpace(repoID)
	if key == "" {
		return false
	}
	if p.allowedSet != nil {
		_, ok := p.allowedSet[key]
		return ok
	}
	for _, allowed := range p.AllowedRepos {
		if allowed == key {
			return true
		}
	}
	return false
}

type RemoteViewAuditEntry struct {
	SchemaVersion string `json:"schema_version"`
	EventType     string `json:"event_type"`
	Timestamp     string `json:"timestamp"`
	Principal     string `json:"principal"`
	TokenID       string `json:"token_id,omitempty"`
	OrgID         string `json:"org_id"`
	Repo          string `json:"repo"`
	Path          string `json:"path"`
	Method        string `json:"method"`
	StatusCode    int    `json:"status_code"`
	Decision      string `json:"decision"`
	Reason        string `json:"reason"`
}

type remoteViewTokenRecord struct {
	tokenID      string
	digest       [32]byte
	principal    string
	orgID        string
	allowedRepos []string
	allowedSet   map[string]struct{}
	expiresAt    time.Time
	revoked      bool
}

type RemoteViewAuthorizer struct {
	enabled              bool
	orgID                string
	allowedHosts         map[string]struct{}
	allowNonLoopbackBind bool
	auditLogPath         string
	maxAuditEntries      int
	nowFn                func() time.Time

	mu             sync.RWMutex
	tokens         []remoteViewTokenRecord
	revokedIDs     map[string]struct{}
	revokedDigests map[[32]byte]struct{}

	auditMu      sync.Mutex
	auditEntries []RemoteViewAuditEntry
}

func HashRemoteViewToken(rawToken string) string {
	sum := sha256.Sum256([]byte(rawToken))
	return hex.EncodeToString(sum[:])
}

func LoadRemoteViewConfigFile(path string) (RemoteViewConfig, error) {
	cleaned := strings.TrimSpace(path)
	if cleaned == "" {
		return RemoteViewConfig{}, errors.New("remote view config path is required")
	}
	info, err := os.Stat(cleaned)
	if err != nil {
		return RemoteViewConfig{}, fmt.Errorf("stat remote view config: %w", err)
	}
	if !info.Mode().IsRegular() {
		return RemoteViewConfig{}, errors.New("remote view config must be a regular file")
	}
	if info.Size() > maxRemoteViewConfigBytes {
		return RemoteViewConfig{}, fmt.Errorf("remote view config exceeds %d bytes", maxRemoteViewConfigBytes)
	}
	f, err := os.Open(cleaned)
	if err != nil {
		return RemoteViewConfig{}, fmt.Errorf("open remote view config: %w", err)
	}
	defer f.Close()

	raw, err := io.ReadAll(io.LimitReader(f, maxRemoteViewConfigBytes+1))
	if err != nil {
		return RemoteViewConfig{}, fmt.Errorf("read remote view config: %w", err)
	}
	if len(raw) == 0 || len(raw) > maxRemoteViewConfigBytes {
		return RemoteViewConfig{}, errors.New("remote view config must be non-empty and <= 1 MiB")
	}

	var cfg RemoteViewConfig
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&cfg); err != nil {
		return RemoteViewConfig{}, fmt.Errorf("parse remote view config: %w", err)
	}
	if err := dec.Decode(&struct{}{}); err != io.EOF {
		return RemoteViewConfig{}, errors.New("remote view config contains trailing JSON tokens")
	}
	if cfg.SchemaVersion == "" {
		return RemoteViewConfig{}, fmt.Errorf("remote view config requires schema_version %q", RemoteViewSchemaVersion)
	}
	if cfg.SchemaVersion != RemoteViewSchemaVersion {
		return RemoteViewConfig{}, fmt.Errorf("unsupported remote view schema_version %q (expected %q)", cfg.SchemaVersion, RemoteViewSchemaVersion)
	}
	return cfg, nil
}

func NewRemoteViewAuthorizer(cfg RemoteViewConfig) (*RemoteViewAuthorizer, error) {
	if cfg.SchemaVersion != "" && cfg.SchemaVersion != RemoteViewSchemaVersion {
		return nil, fmt.Errorf("unsupported remote view schema_version %q", cfg.SchemaVersion)
	}
	nowFn := cfg.Now
	if nowFn == nil {
		nowFn = time.Now
	}
	maxEntries := cfg.MaxAuditEntries
	if maxEntries <= 0 {
		maxEntries = defaultMaxAuditEntries
	}

	auth := &RemoteViewAuthorizer{
		enabled:              cfg.Enabled,
		orgID:                strings.TrimSpace(cfg.OrgID),
		allowedHosts:         make(map[string]struct{}),
		allowNonLoopbackBind: cfg.AllowNonLoopbackBind,
		auditLogPath:         strings.TrimSpace(cfg.AuditLogPath),
		maxAuditEntries:      maxEntries,
		nowFn:                nowFn,
		revokedIDs:           make(map[string]struct{}),
		revokedDigests:       make(map[[32]byte]struct{}),
	}

	if !cfg.Enabled {
		return auth, nil
	}

	if auth.orgID != "" && !safeOrgIDPattern.MatchString(auth.orgID) {
		return nil, errors.New("invalid remote view org_id")
	}

	for _, rawHost := range cfg.AllowedHosts {
		norm := normalizeHostHeader(rawHost)
		if norm == "" {
			return nil, fmt.Errorf("invalid allowed_hosts entry %q", rawHost)
		}
		auth.allowedHosts[norm] = struct{}{}
	}

	if len(cfg.Tokens) == 0 {
		return nil, errors.New("remote view enabled with zero configured tokens (fail-closed)")
	}

	if auth.auditLogPath != "" {
		if info, err := os.Stat(auth.auditLogPath); err == nil && info.IsDir() {
			return nil, errors.New("remote view audit_log_path must not be a directory")
		}
	}

	seenIDs := make(map[string]struct{}, len(cfg.Tokens))
	seenDigests := make(map[[32]byte]struct{}, len(cfg.Tokens))
	records := make([]remoteViewTokenRecord, 0, len(cfg.Tokens))

	for i, spec := range cfg.Tokens {
		tokenID := strings.TrimSpace(spec.TokenID)
		if !safeTokenIDPattern.MatchString(tokenID) {
			return nil, fmt.Errorf("token[%d]: invalid token_id", i)
		}
		if _, dup := seenIDs[tokenID]; dup {
			return nil, fmt.Errorf("token[%d]: duplicate token_id %q", i, tokenID)
		}
		seenIDs[tokenID] = struct{}{}

		principal := strings.TrimSpace(spec.Principal)
		if !safePrincipalPattern.MatchString(principal) {
			return nil, fmt.Errorf("token %q: invalid principal", tokenID)
		}

		orgID := strings.TrimSpace(spec.OrgID)
		if !safeOrgIDPattern.MatchString(orgID) {
			return nil, fmt.Errorf("token %q: invalid org_id", tokenID)
		}
		if auth.orgID != "" && orgID != auth.orgID {
			return nil, fmt.Errorf("token %q: org_id %q does not match configured server org_id %q", tokenID, orgID, auth.orgID)
		}

		if spec.ExpiresAt.IsZero() {
			return nil, fmt.Errorf("token %q: expires_at is required (fail-closed)", tokenID)
		}

		if len(spec.AllowedRepos) == 0 {
			return nil, fmt.Errorf("token %q: allowed_repos must be non-empty (fail-closed)", tokenID)
		}
		allowedSet := make(map[string]struct{}, len(spec.AllowedRepos))
		allowedList := make([]string, 0, len(spec.AllowedRepos))
		for _, rawRepo := range spec.AllowedRepos {
			repo := strings.TrimSpace(rawRepo)
			if repo == "*" || !safeRepoIDPattern.MatchString(repo) {
				return nil, fmt.Errorf("token %q: invalid allowed_repos entry %q", tokenID, rawRepo)
			}
			if _, exists := allowedSet[repo]; !exists {
				allowedSet[repo] = struct{}{}
				allowedList = append(allowedList, repo)
			}
		}
		sort.Strings(allowedList)

		digest, err := resolveTokenDigest(tokenID, spec.Token, spec.TokenSHA256)
		if err != nil {
			return nil, err
		}
		if _, dup := seenDigests[digest]; dup {
			return nil, fmt.Errorf("token %q: duplicate token digest", tokenID)
		}
		seenDigests[digest] = struct{}{}

		rec := remoteViewTokenRecord{
			tokenID:      tokenID,
			digest:       digest,
			principal:    principal,
			orgID:        orgID,
			allowedRepos: allowedList,
			allowedSet:   allowedSet,
			expiresAt:    spec.ExpiresAt.UTC(),
			revoked:      spec.Revoked,
		}
		if spec.Revoked {
			auth.revokedIDs[tokenID] = struct{}{}
			auth.revokedDigests[digest] = struct{}{}
		}
		records = append(records, rec)
	}

	auth.tokens = records
	return auth, nil
}

func resolveTokenDigest(tokenID, rawToken, hexDigest string) ([32]byte, error) {
	var out [32]byte
	raw := rawToken
	hexStr := strings.TrimSpace(strings.ToLower(hexDigest))

	if raw == "" && hexStr == "" {
		return out, fmt.Errorf("token %q: either token or token_sha256 is required", tokenID)
	}
	if raw != "" {
		if len(raw) < minRemoteViewTokenRawBytes || len(raw) > maxRemoteViewTokenRawBytes {
			return out, fmt.Errorf("token %q: raw token length must be between %d and %d bytes", tokenID, minRemoteViewTokenRawBytes, maxRemoteViewTokenRawBytes)
		}
		if strings.ContainsAny(raw, " \t\r\n") {
			return out, fmt.Errorf("token %q: raw token must not contain whitespace", tokenID)
		}
		sum := sha256.Sum256([]byte(raw))
		if hexStr != "" {
			if !sha256HexPattern.MatchString(hexStr) {
				return out, fmt.Errorf("token %q: invalid token_sha256 hex digest", tokenID)
			}
			if hex.EncodeToString(sum[:]) != hexStr {
				return out, fmt.Errorf("token %q: token does not match token_sha256", tokenID)
			}
		}
		return sum, nil
	}
	if !sha256HexPattern.MatchString(hexStr) {
		return out, fmt.Errorf("token %q: token_sha256 must be 64 hex characters", tokenID)
	}
	decoded, err := hex.DecodeString(hexStr)
	if err != nil || len(decoded) != 32 {
		return out, fmt.Errorf("token %q: invalid token_sha256", tokenID)
	}
	copy(out[:], decoded)
	return out, nil
}

func (a *RemoteViewAuthorizer) Enabled() bool {
	return a != nil && a.enabled
}

func (a *RemoteViewAuthorizer) AllowNonLoopbackBind() bool {
	return a != nil && a.enabled && a.allowNonLoopbackBind
}

func (a *RemoteViewAuthorizer) OrgID() string {
	if a == nil {
		return ""
	}
	return a.orgID
}

func (a *RemoteViewAuthorizer) RevokeToken(tokenID string) bool {
	if a == nil {
		return false
	}
	id := strings.TrimSpace(tokenID)
	if id == "" {
		return false
	}
	a.mu.Lock()
	a.revokedIDs[id] = struct{}{}
	matched := false
	principal := ""
	orgID := a.orgID
	for i := range a.tokens {
		if a.tokens[i].tokenID == id {
			a.tokens[i].revoked = true
			a.revokedDigests[a.tokens[i].digest] = struct{}{}
			principal = a.tokens[i].principal
			orgID = a.tokens[i].orgID
			matched = true
		}
	}
	a.mu.Unlock()

	a.RecordAudit(RemoteViewAuditEntry{
		Principal:  nonEmptyOr(principal, "system"),
		TokenID:    sanitizeTokenID(id),
		OrgID:      orgID,
		Path:       "/internal/remote-view/revoke",
		Method:     "REVOKE",
		StatusCode: http.StatusUnauthorized,
		Decision:   "deny",
		Reason:     "token_revoked_live",
	})
	return matched
}

func (a *RemoteViewAuthorizer) RevokeRawToken(rawToken string) bool {
	if a == nil || rawToken == "" {
		return false
	}
	sum := sha256.Sum256([]byte(rawToken))
	return a.revokeDigest(sum)
}

func (a *RemoteViewAuthorizer) RevokeTokenDigest(hexDigest string) error {
	if a == nil {
		return errors.New("remote view authorizer is nil")
	}
	norm := strings.TrimSpace(strings.ToLower(hexDigest))
	if !sha256HexPattern.MatchString(norm) {
		return errors.New("token digest must be 64 hex characters")
	}
	decoded, err := hex.DecodeString(norm)
	if err != nil || len(decoded) != 32 {
		return errors.New("invalid token digest")
	}
	var sum [32]byte
	copy(sum[:], decoded)
	a.revokeDigest(sum)
	return nil
}

func (a *RemoteViewAuthorizer) revokeDigest(sum [32]byte) bool {
	a.mu.Lock()
	a.revokedDigests[sum] = struct{}{}
	matched := false
	tokenID := ""
	principal := ""
	orgID := a.orgID
	for i := range a.tokens {
		if subtle.ConstantTimeCompare(a.tokens[i].digest[:], sum[:]) == 1 {
			a.tokens[i].revoked = true
			a.revokedIDs[a.tokens[i].tokenID] = struct{}{}
			tokenID = a.tokens[i].tokenID
			principal = a.tokens[i].principal
			orgID = a.tokens[i].orgID
			matched = true
		}
	}
	a.mu.Unlock()

	a.RecordAudit(RemoteViewAuditEntry{
		Principal:  nonEmptyOr(principal, "system"),
		TokenID:    tokenID,
		OrgID:      orgID,
		Path:       "/internal/remote-view/revoke",
		Method:     "REVOKE",
		StatusCode: http.StatusUnauthorized,
		Decision:   "deny",
		Reason:     "token_revoked_live",
	})
	return matched
}

func (a *RemoteViewAuthorizer) RevokePrincipal(orgID, principal string) int {
	if a == nil {
		return 0
	}
	org := strings.TrimSpace(orgID)
	prin := strings.TrimSpace(principal)
	if org == "" || prin == "" {
		return 0
	}
	a.mu.Lock()
	revokedCount := 0
	for i := range a.tokens {
		if a.tokens[i].orgID == org && a.tokens[i].principal == prin {
			a.tokens[i].revoked = true
			a.revokedIDs[a.tokens[i].tokenID] = struct{}{}
			a.revokedDigests[a.tokens[i].digest] = struct{}{}
			revokedCount++
		}
	}
	a.mu.Unlock()

	if revokedCount > 0 {
		a.RecordAudit(RemoteViewAuditEntry{
			Principal:  prin,
			OrgID:      org,
			Path:       "/internal/remote-view/revoke-principal",
			Method:     "REVOKE",
			StatusCode: http.StatusUnauthorized,
			Decision:   "deny",
			Reason:     "principal_revoked_live",
		})
	}
	return revokedCount
}

func (a *RemoteViewAuthorizer) RevokedCount() int {
	if a == nil {
		return 0
	}
	a.mu.RLock()
	defer a.mu.RUnlock()
	return len(a.revokedIDs)
}

func (a *RemoteViewAuthorizer) IsRevoked(tokenID string) bool {
	if a == nil {
		return true
	}
	id := strings.TrimSpace(tokenID)
	a.mu.RLock()
	defer a.mu.RUnlock()
	if _, ok := a.revokedIDs[id]; ok {
		return true
	}
	for i := range a.tokens {
		if a.tokens[i].tokenID == id {
			if a.tokens[i].revoked {
				return true
			}
			_, digestRevoked := a.revokedDigests[a.tokens[i].digest]
			return digestRevoked
		}
	}
	return false
}

func (a *RemoteViewAuthorizer) IsPrincipalActive(tokenID string) bool {
	if a == nil || !a.enabled {
		return false
	}
	id := strings.TrimSpace(tokenID)
	now := a.nowFn().UTC()
	a.mu.RLock()
	defer a.mu.RUnlock()
	if _, ok := a.revokedIDs[id]; ok {
		return false
	}
	for i := range a.tokens {
		if a.tokens[i].tokenID == id {
			if a.tokens[i].revoked {
				return false
			}
			if _, ok := a.revokedDigests[a.tokens[i].digest]; ok {
				return false
			}
			return now.Before(a.tokens[i].expiresAt)
		}
	}
	return false
}

func (a *RemoteViewAuthorizer) HostAllowed(r *http.Request) bool {
	if a == nil || !a.enabled {
		return true
	}
	if len(a.allowedHosts) == 0 {
		return strings.TrimSpace(r.Host) != ""
	}
	norm := normalizeHostHeader(r.Host)
	if norm == "" {
		return false
	}
	if _, ok := a.allowedHosts[norm]; ok {
		return true
	}

	if hostOnly, _, err := net.SplitHostPort(norm); err == nil {
		_, ok := a.allowedHosts[strings.ToLower(hostOnly)]
		return ok
	}
	return false
}

func normalizeHostHeader(raw string) string {
	h := strings.TrimSpace(strings.ToLower(raw))
	if h == "" || strings.ContainsAny(h, "/\\ \t\r\n") {
		return ""
	}
	return h
}

func (a *RemoteViewAuthorizer) AuthenticateRequest(r *http.Request) (principal RemoteViewPrincipal, status int, errCode, reason string) {
	if a == nil || !a.enabled {
		return RemoteViewPrincipal{}, http.StatusUnauthorized, "remote_view_disabled", "remote_view_disabled"
	}

	rawToken, tokenErrCode := extractBearerToken(r)
	if tokenErrCode != "" {
		return RemoteViewPrincipal{}, http.StatusUnauthorized, tokenErrCode, tokenErrCode
	}

	candidateDigest := sha256.Sum256([]byte(rawToken))
	now := a.nowFn().UTC()

	a.mu.RLock()
	matchedIdx := -1

	for i := range a.tokens {
		if subtle.ConstantTimeCompare(a.tokens[i].digest[:], candidateDigest[:]) == 1 {
			matchedIdx = i
		}
	}
	_, digestRevoked := a.revokedDigests[candidateDigest]
	var rec remoteViewTokenRecord
	var idRevoked bool
	if matchedIdx >= 0 {
		rec = a.tokens[matchedIdx]
		_, idRevoked = a.revokedIDs[rec.tokenID]
	}
	a.mu.RUnlock()

	if matchedIdx < 0 {
		if digestRevoked {
			return RemoteViewPrincipal{}, http.StatusUnauthorized, "token_revoked", "token_revoked"
		}
		return RemoteViewPrincipal{}, http.StatusUnauthorized, "invalid_token", "invalid_token"
	}

	p := RemoteViewPrincipal{
		TokenID:      rec.tokenID,
		Principal:    rec.principal,
		OrgID:        rec.orgID,
		AllowedRepos: append([]string(nil), rec.allowedRepos...),
		ExpiresAt:    rec.expiresAt,
		allowedSet:   rec.allowedSet,
	}

	if rec.revoked || idRevoked || digestRevoked {
		return p, http.StatusUnauthorized, "token_revoked", "token_revoked"
	}
	if !now.Before(rec.expiresAt) {
		return p, http.StatusUnauthorized, "token_expired", "token_expired"
	}
	if a.orgID != "" && rec.orgID != a.orgID {
		return p, http.StatusForbidden, "tenant_forbidden", "tenant_mismatch"
	}

	headerOrg := strings.TrimSpace(r.Header.Get("X-Darkmatter-Org"))
	queryOrg := strings.TrimSpace(r.URL.Query().Get("org"))
	if headerOrg != "" && headerOrg != rec.orgID {
		return p, http.StatusForbidden, "tenant_forbidden", "tenant_mismatch"
	}
	if queryOrg != "" && queryOrg != rec.orgID {
		return p, http.StatusForbidden, "tenant_forbidden", "tenant_mismatch"
	}

	return p, http.StatusOK, "", "authorized"
}

func extractBearerToken(r *http.Request) (string, string) {
	if r == nil {
		return "", "missing_token"
	}
	headers := r.Header.Values("Authorization")
	if len(headers) == 0 {
		return "", "missing_token"
	}
	if len(headers) > 1 {
		return "", "invalid_token"
	}
	val := strings.TrimSpace(headers[0])
	if val == "" {
		return "", "missing_token"
	}
	parts := strings.Fields(val)
	if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") {
		return "", "invalid_token"
	}
	tok := parts[1]
	if len(tok) < minRemoteViewTokenRawBytes || len(tok) > maxRemoteViewTokenRawBytes {
		return "", "invalid_token"
	}
	return tok, ""
}

func (a *RemoteViewAuthorizer) RecordAudit(entry RemoteViewAuditEntry) {
	if a == nil {
		return
	}
	entry.SchemaVersion = RemoteViewAuditSchemaVersion
	entry.EventType = RemoteViewAuditEventType
	if entry.Timestamp == "" {
		entry.Timestamp = a.nowFn().UTC().Format(time.RFC3339Nano)
	}
	entry.Principal = redactAuditString(nonEmptyOr(entry.Principal, "anonymous"))
	entry.TokenID = sanitizeTokenID(entry.TokenID)
	entry.OrgID = redactAuditString(entry.OrgID)
	entry.Repo = redactAuditString(entry.Repo)
	entry.Path = sanitizeAuditPath(entry.Path)
	entry.Method = redactAuditString(entry.Method)
	entry.Reason = redactAuditString(entry.Reason)
	if entry.Decision != "allow" {
		entry.Decision = "deny"
	}

	a.auditMu.Lock()
	defer a.auditMu.Unlock()

	if len(a.auditEntries) >= a.maxAuditEntries {

		copy(a.auditEntries, a.auditEntries[1:])
		a.auditEntries[len(a.auditEntries)-1] = entry
	} else {
		a.auditEntries = append(a.auditEntries, entry)
	}

	if a.auditLogPath != "" {
		_ = appendAuditJSONLLine(a.auditLogPath, entry)
	}
}

func appendAuditJSONLLine(path string, entry RemoteViewAuditEntry) error {
	line, err := json.Marshal(entry)
	if err != nil {
		return err
	}
	line = append(line, '\n')
	if dir := filepath.Dir(path); dir != "" && dir != "." {
		if mkErr := os.MkdirAll(dir, 0o700); mkErr != nil {
			return mkErr
		}
	}
	f, err := os.OpenFile(path, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o600)
	if err != nil {
		return err
	}
	defer f.Close()
	_, err = f.Write(line)
	return err
}

func (a *RemoteViewAuthorizer) AuditEntries() []RemoteViewAuditEntry {
	if a == nil {
		return nil
	}
	a.auditMu.Lock()
	defer a.auditMu.Unlock()
	out := make([]RemoteViewAuditEntry, len(a.auditEntries))
	copy(out, a.auditEntries)
	return out
}

func sanitizeAuditPath(p string) string {

	if idx := strings.IndexAny(p, "?#"); idx >= 0 {
		p = p[:idx]
	}
	p = redactAuditString(p)
	if len(p) > 256 {
		p = p[:256]
	}
	return p
}

func sanitizeTokenID(id string) string {
	id = strings.TrimSpace(id)
	if id == "" || !safeTokenIDPattern.MatchString(id) {
		return ""
	}
	return id
}

func redactAuditString(s string) string {
	s = strings.TrimSpace(s)
	if s == "" {
		return ""
	}
	return RedactSecretText(s)
}

func nonEmptyOr(v, fallback string) string {
	if strings.TrimSpace(v) != "" {
		return strings.TrimSpace(v)
	}
	return fallback
}

func setRemoteViewResponseHeaders(w http.ResponseWriter) {
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("Vary", "Authorization")
}

// isRemoteViewWorkstationOrTerminalRoute identifies privileged local execution,
// PTY, and local service enumeration routes that MUST fail closed with 403 Forbidden
// across ALL HTTP methods (GET, POST, PUT, DELETE, WS) for hosted/remote clients (#121).
func isRemoteViewWorkstationOrTerminalRoute(path string) (code, message string, blocked bool) {
	if path == "/api/v1/terminal" || strings.HasPrefix(path, "/api/v1/terminal/") {
		return "remote_terminal_forbidden", "Local terminal and PTY surfaces are strictly forbidden in hosted/remote read-only view.", true
	}
	if path == "/api/v1/workstation" || strings.HasPrefix(path, "/api/v1/workstation/") {
		return "remote_workstation_forbidden", "Local workstation control, telemetry, and service-enumeration surfaces are strictly forbidden in hosted/remote read-only view.", true
	}
	return "", "", false
}

func isRemoteViewForbiddenRoute(path string) (code, message string, blocked bool) {
	if code, msg, ok := isRemoteViewWorkstationOrTerminalRoute(path); ok {
		return code, msg, true
	}
	if path != "/api/amnion/v1/spatial-query" && (path == "/api/amnion/v1" || strings.HasPrefix(path, "/api/amnion/v1/")) {
		return "remote_action_forbidden", "Local Amnion action routes are disabled in remote read-only view mode.", true
	}
	if path == "/api/v1/cloud" || strings.HasPrefix(path, "/api/v1/cloud/") {
		return "remote_cloud_bridge_forbidden", "Local Decapod Cloud connector routes are disabled in remote read-only view mode.", true
	}
	if path == "/api/investigations/v1" || strings.HasPrefix(path, "/api/investigations/v1/") {
		return "remote_investigations_forbidden", "Machine-local investigation routes are disabled in remote read-only view mode.", true
	}
	if path == "/api/programs/v1" || strings.HasPrefix(path, "/api/programs/v1/") {
		return "remote_programs_forbidden", "Machine-local program routes are disabled in remote read-only view mode.", true
	}
	if path == "/api/codebase/v1/reason" {
		return "remote_reasoning_forbidden", "Use GET read-only observation routes in remote view mode.", true
	}
	if path == "/api/sdlc/v1/refresh" || path == "/api/sdlc/v1/test" {
		return "remote_sdlc_control_forbidden", "Local SDLC extension control routes are disabled in remote read-only view mode.", true
	}
	if path == "/api/v1/secrets" || strings.HasPrefix(path, "/api/v1/secrets/") {
		return "remote_secrets_forbidden", "Local host SSO metadata routes are disabled in remote read-only view mode.", true
	}
	if path == "/api/delivery/v1/preview" || path == "/api/delivery/v1/execute" || path == "/api/delivery/v1/rollback" {
		return "remote_delivery_forbidden", "Delivery execution and control routes are strictly forbidden in remote read-only view mode.", true
	}
	if strings.HasPrefix(path, "/api/v1/warroom/sessions/") && strings.HasSuffix(path, "/events") {
		return "remote_warroom_mutation_forbidden", "War-Room mutation routes are strictly forbidden in remote read-only view mode.", true
	}
	if path == "/api/v1/sandbox/simulate" {
		return "remote_sandbox_simulate_forbidden", "Interactive counterfactual simulation POST routes are disabled in remote read-only view mode; use GET /api/v1/sandbox/overview.", true
	}
	return "", "", false
}

func validateRemoteViewRepoScope(r *http.Request, principal RemoteViewPrincipal, provider SnapshotProvider) (auditRepo string, status int, errCode, errMsg, auditReason string) {
	q := r.URL.Query()

	if selection, explicit := q["repos"]; explicit {
		if len(selection) != 1 {
			return "", http.StatusBadRequest, "invalid_repository_selection", "Choose repositories in one Assembly selection.", "invalid_repository_selection"
		}
		var requested []string
		for part := range strings.SplitSeq(selection[0], ",") {
			id := strings.TrimSpace(part)
			if id == "" {
				continue
			}
			if !safeRepoIDPattern.MatchString(id) {
				return "", http.StatusBadRequest, "invalid_repository_id", "Invalid repository identifier in repos parameter.", "invalid_repository_id"
			}
			if !principal.AllowsRepo(id) {
				return id, http.StatusForbidden, "repository_forbidden", "Requested repository is outside this token's authorized scope.", "repository_out_of_scope"
			}
			requested = append(requested, id)
		}
		if len(requested) > 0 {
			auditRepo = strings.Join(requested, ",")
		}
	}

	if rawRepo := strings.TrimSpace(q.Get("repo")); rawRepo != "" {
		if !safeRepoIDPattern.MatchString(rawRepo) {
			return "", http.StatusBadRequest, "invalid_repository_id", "Invalid repository identifier.", "invalid_repository_id"
		}
		if isDefaultRepository(rawRepo) {
			resolved, allowed := resolveAllowedDefaultRepo(provider, principal)
			if !allowed {
				return rawRepo, http.StatusForbidden, "repository_forbidden", "Default repository is outside this token's authorized scope.", "repository_out_of_scope"
			}
			return resolved, http.StatusOK, "", "", "authorized"
		}
		if !principal.AllowsRepo(rawRepo) {
			return rawRepo, http.StatusForbidden, "repository_forbidden", "Requested repository is outside this token's authorized scope.", "repository_out_of_scope"
		}
		return rawRepo, http.StatusOK, "", "", "authorized"
	}

	if isSingleRepoObservationRoute(r.URL.Path) {
		resolved, allowed := resolveAllowedDefaultRepo(provider, principal)
		if !allowed {
			return "", http.StatusForbidden, "repository_forbidden", "No authorized default repository matches this token's scope; specify an authorized repo.", "repository_out_of_scope"
		}
		return resolved, http.StatusOK, "", "", "authorized"
	}

	if auditRepo == "" && len(principal.AllowedRepos) == 1 {
		auditRepo = principal.AllowedRepos[0]
	}
	return auditRepo, http.StatusOK, "", "", "authorized"
}

func isSingleRepoObservationRoute(path string) bool {
	switch path {
	case "/api/v1/snapshot",
		"/api/v1/events",
		"/api/v1/activity",
		"/api/v1/explorer",
		"/api/v1/cockpit",
		"/api/v1/evolution-map",
		"/api/v1/intent-coverage",
		"/api/v1/adapter/evidence",
		"/api/v1/sessions/cross-harness",
		"/api/v1/evolution-capsules",
		"/api/v1/atlas",
		"/api/manifold", "/api/v1/manifold",
		"/api/manifold/lineage", "/api/v1/manifold/lineage",
		"/api/manifold/source-history", "/api/v1/manifold/source-history",
		"/api/manifold/source-revision", "/api/v1/manifold/source-revision",
		"/api/manifold/projection", "/api/v1/manifold/projection",
		"/api/scene/v1",
		"/api/scene/v1/activity",
		"/api/scene/v1/explorer",
		"/api/scene/v1/cockpit",
		"/api/scene/v1/evolution-map",
		"/api/scene/v1/intent-coverage",
		"/api/scene/v1/constellation",
		"/api/scene/v1/atlas",
		"/api/scene/v1/reentry-delta", "/api/scene/v1/supervisory",
		"/api/scene/v1/return-to-work-briefing",
		"/api/scene/v1/intervention-preview",
		"/api/codebase/v1/history",
		"/api/codebase/v1/mesh",
		"/api/codebase/v1/component-history",
		"/api/codebase/v1/component-detail",
		"/api/codebase/v1/overlay",
		"/api/codebase/v1/trajectory",
		"/api/codebase/v1/metrics",
		"/api/codebase/v1/epochs",
		"/api/codebase/v1/epoch",
		"/api/codebase/v1/source",
		"/api/codebase/v1/diff",
		"/api/codebase/v1/git/refs",
		"/api/codebase/v1/git/commits",
		"/api/codebase/v1/git/commit",
		"/api/codebase/v1/git/tree",
		"/api/codebase/v1/tracked-context",
		"/api/codebase/v1/symbols",
		"/api/codebase/v1/surgical",
		"/api/amnion/v1/spatial-query",
		"/api/governance/v1/trajectory",
		"/api/sdlc/v1/status",
		"/api/sdlc/v1/observation",
		"/api/sdlc/v1/component",
		"/api/sdlc/v1/connectors",
		"/api/delivery/v1/policy",
		"/api/delivery/v1/hooks",
		"/api/delivery/v1/receipts",
		"/api/v1/infra/summary",
		"/api/v1/infra/cbom",
		"/api/v1/discovery/illuminate",
		"/api/v1/workbench/pr",
		"/api/v1/lenses/security",
		"/api/v1/lenses/inquisition",
		"/api/v1/steering/overview",
		"/api/v1/identity/cockpit",
		"/api/v1/diligence/room",
		"/api/v1/diligence/partner",
		"/api/v1/sandbox/overview",
		"/api/v1/formal/strata",
		"/api/v1/formal/pq-graph",
		"/api/v1/formal/outcomes",
		"/api/v1/control-plane/manifest",
		"/api/v1/control-plane/agent-config":
		return true
	default:
		return strings.HasPrefix(path, "/api/sdlc/v1/connectors/") ||
			strings.HasPrefix(path, "/api/v1/control-plane/domain/")
	}
}

func resolveAllowedDefaultRepo(provider SnapshotProvider, principal RemoteViewPrincipal) (string, bool) {
	if provider == nil {
		return "", false
	}
	if mp, ok := provider.(*MultiSQLiteProvider); ok {
		repos := mp.currentRepos()
		if def := strings.TrimSpace(mp.DefaultRepo); def != "" && principal.AllowsRepo(def) {
			for _, r := range repos {
				if r.ID == def {
					return def, true
				}
			}
		}
		var allowedPresent []string
		for _, r := range repos {
			if principal.AllowsRepo(r.ID) {
				allowedPresent = append(allowedPresent, r.ID)
			}
		}
		if len(allowedPresent) == 1 {
			return allowedPresent[0], true
		}
		if len(allowedPresent) > 1 {
			return allowedPresent[0], true
		}
		if len(principal.AllowedRepos) == 1 {
			return principal.AllowedRepos[0], true
		}
		return "", false
	}
	if _, ok := provider.(MultiRepoProvider); ok {
		if len(principal.AllowedRepos) >= 1 {
			return principal.AllowedRepos[0], true
		}
		return "", false
	}

	if principal.AllowsRepo("default") {
		return "default", true
	}
	return "", false
}

type statusCapturingResponseWriter struct {
	http.ResponseWriter
	statusCode  int
	wroteHeader bool
}

func (w *statusCapturingResponseWriter) WriteHeader(code int) {
	if !w.wroteHeader {
		w.statusCode = code
		w.wroteHeader = true
	}
	w.ResponseWriter.WriteHeader(code)
}

func (w *statusCapturingResponseWriter) Write(p []byte) (int, error) {
	if !w.wroteHeader {
		w.statusCode = http.StatusOK
		w.wroteHeader = true
	}
	return w.ResponseWriter.Write(p)
}

func (w *statusCapturingResponseWriter) Flush() {
	if f, ok := w.ResponseWriter.(http.Flusher); ok {
		f.Flush()
	}
}

func wrapScopedProvider(provider SnapshotProvider, principal RemoteViewPrincipal) SnapshotProvider {
	if provider == nil {
		return nil
	}
	mp, isMulti := provider.(MultiRepoProvider)
	mr, isManifold := provider.(ManifoldRepoResolver)
	base := scopedBaseProvider{inner: provider, principal: principal}
	switch {
	case isMulti && isManifold:
		return &scopedFullProvider{
			scopedBaseProvider: base,
			multi:              mp,
			manifold:           mr,
		}
	case isMulti:
		return &scopedMultiRepoProvider{
			scopedBaseProvider: base,
			multi:              mp,
		}
	case isManifold:
		return &scopedManifoldProvider{
			scopedBaseProvider: base,
			manifold:           mr,
		}
	default:
		return &base
	}
}

type scopedBaseProvider struct {
	inner     SnapshotProvider
	principal RemoteViewPrincipal
}

func (p *scopedBaseProvider) Mode() string { return p.inner.Mode() }

func (p *scopedBaseProvider) Watermark(ctx context.Context) string {
	if !p.principal.AllowsRepo("default") {
		return "forbidden"
	}
	return p.inner.Watermark(ctx)
}

func (p *scopedBaseProvider) ReadSnapshot(ctx context.Context) (snapshot.Snapshot, error) {
	if !p.principal.AllowsRepo("default") {
		return snapshot.DisconnectedSnapshot("forbidden", "Requested repository is outside authorized scope."), errors.New("repository_forbidden")
	}
	return p.inner.ReadSnapshot(ctx)
}

type scopedManifoldProvider struct {
	scopedBaseProvider
	manifold ManifoldRepoResolver
}

func (p *scopedManifoldProvider) ResolveRepoRoot(repoID string) (string, bool) {
	target := strings.TrimSpace(repoID)
	if isDefaultRepository(target) {
		if !p.principal.AllowsRepo("default") {
			return "", false
		}
		return p.manifold.ResolveRepoRoot("default")
	}
	if !p.principal.AllowsRepo(target) {
		return "", false
	}
	return p.manifold.ResolveRepoRoot(target)
}

func (p *scopedManifoldProvider) ListRepoRoots() []manifold.AssemblyRepoTarget {
	src := p.manifold.ListRepoRoots()
	out := make([]manifold.AssemblyRepoTarget, 0, len(src))
	for _, t := range src {
		if p.principal.AllowsRepo(t.ID) {
			out = append(out, t)
		}
	}
	return out
}

type scopedMultiRepoProvider struct {
	scopedBaseProvider
	multi MultiRepoProvider
}

func (p *scopedMultiRepoProvider) resolveTargetRepo(repoID string) (string, bool) {
	target := strings.TrimSpace(repoID)
	if isDefaultRepository(target) {
		return resolveAllowedDefaultRepo(p.inner, p.principal)
	}
	if !p.principal.AllowsRepo(target) {
		return "", false
	}
	return target, true
}

func (p *scopedMultiRepoProvider) Watermark(ctx context.Context) string {
	wm, ok := p.RepositoryWatermark(ctx, "")
	if !ok {
		return "disconnected"
	}
	return wm
}

func (p *scopedMultiRepoProvider) ReadSnapshot(ctx context.Context) (snapshot.Snapshot, error) {
	snap, found, err := p.ReadRepositorySnapshot(ctx, "")
	if !found {
		return snapshot.DisconnectedSnapshot("scoped-remote", "No authorized repository available."), err
	}
	return snap, err
}

func (p *scopedMultiRepoProvider) ListRepositories(ctx context.Context) ([]snapshot.RepositorySummary, error) {
	all, err := p.multi.ListRepositories(ctx)
	var scanErr *sqliteadapter.ScanError
	if err != nil && !errors.As(err, &scanErr) {
		return nil, err
	}
	filtered := make([]snapshot.RepositorySummary, 0, len(all))
	for _, repo := range all {
		if p.principal.AllowsRepo(repo.ID) {
			filtered = append(filtered, repo)
		}
	}
	return filtered, nil
}

func (p *scopedMultiRepoProvider) ReadRepositorySnapshot(ctx context.Context, repoID string) (snapshot.Snapshot, bool, error) {
	target, ok := p.resolveTargetRepo(repoID)
	if !ok {
		return snapshot.Snapshot{}, false, nil
	}
	snap, found, err := p.multi.ReadRepositorySnapshot(ctx, target)
	snap.Source.Discovery = nil
	return snap, found, err
}

func (p *scopedMultiRepoProvider) RepositoryWatermark(ctx context.Context, repoID string) (string, bool) {
	target, ok := p.resolveTargetRepo(repoID)
	if !ok {
		return "", false
	}
	return p.multi.RepositoryWatermark(ctx, target)
}

type scopedFullProvider struct {
	scopedBaseProvider
	multi    MultiRepoProvider
	manifold ManifoldRepoResolver
}

func (p *scopedFullProvider) resolveTargetRepo(repoID string) (string, bool) {
	target := strings.TrimSpace(repoID)
	if isDefaultRepository(target) {
		return resolveAllowedDefaultRepo(p.inner, p.principal)
	}
	if !p.principal.AllowsRepo(target) {
		return "", false
	}
	return target, true
}

func (p *scopedFullProvider) Watermark(ctx context.Context) string {
	wm, ok := p.RepositoryWatermark(ctx, "")
	if !ok {
		return "disconnected"
	}
	return wm
}

func (p *scopedFullProvider) ReadSnapshot(ctx context.Context) (snapshot.Snapshot, error) {
	snap, found, err := p.ReadRepositorySnapshot(ctx, "")
	if !found {
		return snapshot.DisconnectedSnapshot("scoped-remote", "No authorized repository available."), err
	}
	return snap, err
}

func (p *scopedFullProvider) ListRepositories(ctx context.Context) ([]snapshot.RepositorySummary, error) {
	all, err := p.multi.ListRepositories(ctx)
	var scanErr *sqliteadapter.ScanError
	if err != nil && !errors.As(err, &scanErr) {
		return nil, err
	}
	filtered := make([]snapshot.RepositorySummary, 0, len(all))
	for _, repo := range all {
		if p.principal.AllowsRepo(repo.ID) {
			filtered = append(filtered, repo)
		}
	}
	return filtered, nil
}

func (p *scopedFullProvider) ReadRepositorySnapshot(ctx context.Context, repoID string) (snapshot.Snapshot, bool, error) {
	target, ok := p.resolveTargetRepo(repoID)
	if !ok {
		return snapshot.Snapshot{}, false, nil
	}
	snap, found, err := p.multi.ReadRepositorySnapshot(ctx, target)
	snap.Source.Discovery = nil
	return snap, found, err
}

func (p *scopedFullProvider) RepositoryWatermark(ctx context.Context, repoID string) (string, bool) {
	target, ok := p.resolveTargetRepo(repoID)
	if !ok {
		return "", false
	}
	return p.multi.RepositoryWatermark(ctx, target)
}

func (p *scopedFullProvider) ResolveRepoRoot(repoID string) (string, bool) {
	target, ok := p.resolveTargetRepo(repoID)
	if !ok {
		return "", false
	}
	return p.manifold.ResolveRepoRoot(target)
}

func (p *scopedFullProvider) ListRepoRoots() []manifold.AssemblyRepoTarget {
	src := p.manifold.ListRepoRoots()
	out := make([]manifold.AssemblyRepoTarget, 0, len(src))
	for _, t := range src {
		if p.principal.AllowsRepo(t.ID) {
			out = append(out, t)
		}
	}
	return out
}
