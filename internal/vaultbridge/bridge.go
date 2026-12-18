package vaultbridge

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"os"
	"os/exec"
	"runtime"
	"sort"
	"strings"
	"sync"
	"time"
)

const (

	SchemaVersion = "darkmatter.vaultbridge.v1"

	AuthorityBoundary = "Darkmatter VaultBridge reads ambient local SSO session metadata strictly in process memory with zero writes to .decapod/ and zero secret exposure."

	defaultProbeTimeout = 4 * time.Second
	defaultCacheTTL     = 60 * time.Second
	maxCLIOutputBytes   = 256 * 1024
)

type AuthStatus string

const (
	AuthStatusAuthenticatedSSO AuthStatus = "authenticated_sso"
	AuthStatusAuthExpired      AuthStatus = "auth_expired"
	AuthStatusUnconfigured     AuthStatus = "unconfigured"
	AuthStatusCLIMissing       AuthStatus = "cli_missing"
	AuthStatusPermissionDenied AuthStatus = "permission_denied"
)

func IsValidAuthStatus(s AuthStatus) bool {
	switch s {
	case AuthStatusAuthenticatedSSO,
		AuthStatusAuthExpired,
		AuthStatusUnconfigured,
		AuthStatusCLIMissing,
		AuthStatusPermissionDenied:
		return true
	default:
		return false
	}
}

type CommandRunner func(ctx context.Context, name string, args ...string) (stdout []byte, stderr []byte, err error)

type LookPathFunc func(file string) (string, error)

type EnvLookupFunc func(key string) (string, bool)

type Config struct {
	Enabled          bool
	AllowedProviders []string
	CacheTTL         time.Duration
	ProbeTimeout     time.Duration
	RunCommand       CommandRunner
	LookPath         LookPathFunc
	LookupEnv        EnvLookupFunc
	Now              func() time.Time
}

type ProviderMetadata struct {
	Provider      string            `json:"provider"`
	DisplayName   string            `json:"display_name"`
	AuthStatus    AuthStatus        `json:"auth_status"`
	Principal     string            `json:"principal,omitempty"`
	AccountID     string            `json:"account_id,omitempty"`
	ProjectOrOrg  string            `json:"project_or_org,omitempty"`
	Context       string            `json:"context,omitempty"`
	SessionMode   string            `json:"session_mode,omitempty"`
	Detail        string            `json:"detail,omitempty"`
	Metadata      map[string]string `json:"metadata,omitempty"`
	CheckedAt     string            `json:"checked_at"`
	InMemoryOnly  bool              `json:"in_memory_only"`
	SecretsHidden bool              `json:"secrets_hidden"`
}

type StatusResponse struct {
	SchemaVersion     string             `json:"schema_version"`
	Enabled           bool               `json:"enabled"`
	ReadOnly          bool               `json:"read_only"`
	InMemoryOnly      bool               `json:"in_memory_only"`
	ZeroDiskWrites    bool               `json:"zero_disk_writes"`
	AuthorityBoundary string             `json:"authority_boundary"`
	ObservedAt        string             `json:"observed_at"`
	Providers         []ProviderMetadata `json:"providers"`
}

type Bridge struct {
	cfg       Config
	runCmd    CommandRunner
	lookPath  LookPathFunc
	lookupEnv EnvLookupFunc
	nowFn     func() time.Time

	mu        sync.RWMutex
	cachedAt  time.Time
	cachedRes *StatusResponse
}

var AllProviderIDs = []string{
	"aws_sso",
	"azure",
	"gcloud",
	"github",
	"heroku",
	"kubectl",
	"openbao",
	"os_keychain",
	"supabase",
	"vault",
	"vercel",
}

func New(cfg Config) *Bridge {
	if cfg.CacheTTL <= 0 {
		cfg.CacheTTL = defaultCacheTTL
	}
	if cfg.ProbeTimeout <= 0 {
		cfg.ProbeTimeout = defaultProbeTimeout
	}
	nowFn := cfg.Now
	if nowFn == nil {
		nowFn = time.Now
	}
	lookPath := cfg.LookPath
	if lookPath == nil {
		lookPath = exec.LookPath
	}
	lookupEnv := cfg.LookupEnv
	if lookupEnv == nil {
		lookupEnv = os.LookupEnv
	}
	runCmd := cfg.RunCommand
	if runCmd == nil {
		runCmd = defaultRunCommand(cfg.ProbeTimeout)
	}
	return &Bridge{
		cfg:       cfg,
		runCmd:    runCmd,
		lookPath:  lookPath,
		lookupEnv: lookupEnv,
		nowFn:     nowFn,
	}
}

func (b *Bridge) Enabled() bool {
	return b != nil && b.cfg.Enabled
}

func (b *Bridge) Clear() {
	if b == nil {
		return
	}
	b.mu.Lock()
	b.cachedAt = time.Time{}
	b.cachedRes = nil
	b.mu.Unlock()
}

func (b *Bridge) Status(ctx context.Context, forceRefresh bool) StatusResponse {
	now := b.nowFn().UTC()
	nowStr := now.Format(time.RFC3339)

	if b == nil || !b.cfg.Enabled {
		return StatusResponse{
			SchemaVersion:     SchemaVersion,
			Enabled:           false,
			ReadOnly:          true,
			InMemoryOnly:      true,
			ZeroDiskWrites:    true,
			AuthorityBoundary: AuthorityBoundary,
			ObservedAt:        nowStr,
			Providers:         []ProviderMetadata{},
		}
	}

	if !forceRefresh {
		b.mu.RLock()
		if b.cachedRes != nil && now.Sub(b.cachedAt) < b.cfg.CacheTTL {
			cp := cloneStatusResponse(*b.cachedRes)
			b.mu.RUnlock()
			return cp
		}
		b.mu.RUnlock()
	}

	providersToCheck := b.selectedProviders()
	results := make([]ProviderMetadata, len(providersToCheck))

	var wg sync.WaitGroup
	for i, pid := range providersToCheck {
		wg.Add(1)
		go func(idx int, providerID string) {
			defer wg.Done()
			results[idx] = b.probeProvider(ctx, providerID, nowStr)
		}(i, pid)
	}
	wg.Wait()

	sort.Slice(results, func(i, j int) bool { return results[i].Provider < results[j].Provider })

	res := StatusResponse{
		SchemaVersion:     SchemaVersion,
		Enabled:           true,
		ReadOnly:          true,
		InMemoryOnly:      true,
		ZeroDiskWrites:    true,
		AuthorityBoundary: AuthorityBoundary,
		ObservedAt:        nowStr,
		Providers:         results,
	}

	b.mu.Lock()
	b.cachedAt = now
	cp := cloneStatusResponse(res)
	b.cachedRes = &cp
	b.mu.Unlock()

	return res
}

func (b *Bridge) selectedProviders() []string {
	if len(b.cfg.AllowedProviders) == 0 {
		out := make([]string, len(AllProviderIDs))
		copy(out, AllProviderIDs)
		return out
	}
	allowed := map[string]bool{}
	for _, p := range AllProviderIDs {
		allowed[p] = true
	}
	var out []string
	seen := map[string]bool{}
	for _, raw := range b.cfg.AllowedProviders {
		p := strings.ToLower(strings.TrimSpace(raw))
		if allowed[p] && !seen[p] {
			seen[p] = true
			out = append(out, p)
		}
	}
	sort.Strings(out)
	return out
}

func (b *Bridge) probeProvider(ctx context.Context, id, checkedAt string) ProviderMetadata {
	base := ProviderMetadata{
		Provider:      id,
		DisplayName:   providerDisplayName(id),
		AuthStatus:    AuthStatusUnconfigured,
		CheckedAt:     checkedAt,
		InMemoryOnly:  true,
		SecretsHidden: true,
	}

	switch id {
	case "aws_sso":
		if _, err := b.lookPath("aws"); err != nil {
			base.AuthStatus = AuthStatusCLIMissing
			base.Detail = "aws CLI not found on PATH."
			return base
		}
		stdout, stderr, err := b.runCmd(ctx, "aws", "sts", "get-caller-identity", "--output", "json")
		if err != nil {
			base.AuthStatus = classifyCLIAuthError(string(stderr) + " " + string(stdout))
			base.Detail = "AWS ambient session not active."
			return base
		}
		var doc struct {
			Account string `json:"Account"`
			Arn     string `json:"Arn"`
		}
		if json.Unmarshal(stdout, &doc) == nil && doc.Account != "" {
			base.AuthStatus = AuthStatusAuthenticatedSSO
			base.AccountID = doc.Account
			base.Principal = doc.Arn
			base.SessionMode = "ambient_sso_or_sts"
			base.Detail = "Verified AWS caller identity metadata in memory."
			return base
		}
		base.AuthStatus = AuthStatusUnconfigured
		return base

	case "gcloud":
		if _, err := b.lookPath("gcloud"); err != nil {
			base.AuthStatus = AuthStatusCLIMissing
			base.Detail = "gcloud CLI not found on PATH."
			return base
		}
		stdout, stderr, err := b.runCmd(ctx, "gcloud", "auth", "list", "--filter=status:ACTIVE", "--format=json")
		if err != nil {
			base.AuthStatus = classifyCLIAuthError(string(stderr) + " " + string(stdout))
			base.Detail = "gcloud ambient auth unavailable."
			return base
		}
		var accounts []struct {
			Account string `json:"account"`
			Status  string `json:"status"`
		}
		if json.Unmarshal(stdout, &accounts) == nil && len(accounts) > 0 && accounts[0].Account != "" {
			base.AuthStatus = AuthStatusAuthenticatedSSO
			base.Principal = accounts[0].Account
			base.SessionMode = "gcloud_active_account"
			base.Detail = "Active gcloud account metadata verified."
			return base
		}
		base.AuthStatus = AuthStatusUnconfigured
		base.Detail = "No active gcloud account."
		return base

	case "azure":
		if _, err := b.lookPath("az"); err != nil {
			base.AuthStatus = AuthStatusCLIMissing
			base.Detail = "az CLI not found on PATH."
			return base
		}
		stdout, stderr, err := b.runCmd(ctx, "az", "account", "show", "--output", "json")
		if err != nil {
			base.AuthStatus = classifyCLIAuthError(string(stderr) + " " + string(stdout))
			base.Detail = "Azure ambient session unavailable."
			return base
		}
		var acct struct {
			ID       string `json:"id"`
			Name     string `json:"name"`
			TenantID string `json:"tenantId"`
			User     struct {
				Name string `json:"name"`
			} `json:"user"`
		}
		if json.Unmarshal(stdout, &acct) == nil && acct.ID != "" {
			base.AuthStatus = AuthStatusAuthenticatedSSO
			base.AccountID = acct.ID
			base.ProjectOrOrg = acct.Name
			base.Principal = acct.User.Name
			base.SessionMode = "azure_cli_sso"
			base.Detail = "Azure CLI subscription metadata verified."
			return base
		}
		base.AuthStatus = AuthStatusUnconfigured
		return base

	case "github":
		if _, err := b.lookPath("gh"); err != nil {
			base.AuthStatus = AuthStatusCLIMissing
			base.Detail = "gh CLI not found on PATH."
			return base
		}

		stdout, stderr, err := b.runCmd(ctx, "gh", "auth", "status")
		combined := string(stdout) + "\n" + string(stderr)
		if err != nil {
			base.AuthStatus = classifyCLIAuthError(combined)
			base.Detail = "GitHub CLI session inactive."
			return base
		}
		base.AuthStatus = AuthStatusAuthenticatedSSO
		base.Principal = extractGHLogin(combined)
		base.SessionMode = "gh_cli_keyring"
		base.Detail = "GitHub CLI authenticated session metadata verified."
		return base

	case "vercel":
		return b.probeSimpleWhoami(ctx, base, "vercel", []string{"whoami"}, "vercel_cli_sso")

	case "heroku":
		return b.probeSimpleWhoami(ctx, base, "heroku", []string{"auth:whoami"}, "heroku_cli_session")

	case "supabase":
		if _, err := b.lookPath("supabase"); err != nil {
			base.AuthStatus = AuthStatusCLIMissing
			base.Detail = "supabase CLI not found on PATH."
			return base
		}
		stdout, stderr, err := b.runCmd(ctx, "supabase", "projects", "list", "--output", "json")
		if err != nil {
			base.AuthStatus = classifyCLIAuthError(string(stderr) + " " + string(stdout))
			base.Detail = "Supabase CLI session unavailable."
			return base
		}
		var projects []struct {
			ID   string `json:"id"`
			Name string `json:"name"`
		}
		if json.Unmarshal(stdout, &projects) == nil {
			base.AuthStatus = AuthStatusAuthenticatedSSO
			base.SessionMode = "supabase_cli_session"
			base.Detail = "Supabase CLI session verified."
			if len(projects) > 0 {
				base.ProjectOrOrg = projects[0].Name
			}
			return base
		}
		base.AuthStatus = AuthStatusUnconfigured
		return base

	case "kubectl":
		if _, err := b.lookPath("kubectl"); err != nil {
			base.AuthStatus = AuthStatusCLIMissing
			base.Detail = "kubectl CLI not found on PATH."
			return base
		}

		stdout, stderr, err := b.runCmd(ctx, "kubectl", "config", "current-context")
		if err != nil {
			base.AuthStatus = classifyCLIAuthError(string(stderr) + " " + string(stdout))
			base.Detail = "No active kubeconfig context."
			return base
		}
		ctxName := strings.TrimSpace(string(stdout))
		if ctxName == "" {
			base.AuthStatus = AuthStatusUnconfigured
			return base
		}
		base.AuthStatus = AuthStatusAuthenticatedSSO
		base.Context = ctxName
		base.SessionMode = "kubeconfig_context"
		base.Detail = "Active kubeconfig context metadata verified."
		return base

	case "openbao":
		return b.probeVaultLike(ctx, base, "bao", "BAO_ADDR")

	case "vault":
		return b.probeVaultLike(ctx, base, "vault", "VAULT_ADDR")

	case "os_keychain":
		switch runtime.GOOS {
		case "darwin":
			if _, err := b.lookPath("security"); err != nil {
				base.AuthStatus = AuthStatusCLIMissing
				base.Detail = "macOS security CLI unavailable."
				return base
			}
			base.AuthStatus = AuthStatusAuthenticatedSSO
			base.SessionMode = "macos_keychain"
			base.Detail = "macOS Keychain host service available (items never exported to browser)."
			return base
		case "linux":
			if _, err := b.lookPath("secret-tool"); err != nil {
				base.AuthStatus = AuthStatusUnconfigured
				base.Detail = "Linux Secret Service CLI not configured."
				return base
			}
			base.AuthStatus = AuthStatusAuthenticatedSSO
			base.SessionMode = "linux_secret_service"
			base.Detail = "Linux Secret Service available (items never exported to browser)."
			return base
		default:
			base.AuthStatus = AuthStatusUnconfigured
			base.Detail = "OS Keychain metadata probe not configured for platform."
			return base
		}
	}

	return base
}

func (b *Bridge) probeSimpleWhoami(ctx context.Context, base ProviderMetadata, bin string, args []string, mode string) ProviderMetadata {
	if _, err := b.lookPath(bin); err != nil {
		base.AuthStatus = AuthStatusCLIMissing
		base.Detail = bin + " CLI not found on PATH."
		return base
	}
	stdout, stderr, err := b.runCmd(ctx, bin, args...)
	if err != nil {
		base.AuthStatus = classifyCLIAuthError(string(stderr) + " " + string(stdout))
		base.Detail = bin + " session inactive."
		return base
	}
	who := firstSafeLine(string(stdout))
	if who == "" {
		base.AuthStatus = AuthStatusUnconfigured
		return base
	}
	base.AuthStatus = AuthStatusAuthenticatedSSO
	base.Principal = who
	base.SessionMode = mode
	base.Detail = bin + " ambient session metadata verified."
	return base
}

func (b *Bridge) probeVaultLike(ctx context.Context, base ProviderMetadata, bin, addrEnv string) ProviderMetadata {
	if _, err := b.lookPath(bin); err != nil {
		base.AuthStatus = AuthStatusCLIMissing
		base.Detail = bin + " CLI not found on PATH."
		return base
	}
	addr, ok := b.lookupEnv(addrEnv)
	if !ok || strings.TrimSpace(addr) == "" {
		base.AuthStatus = AuthStatusUnconfigured
		base.Detail = addrEnv + " is not set."
		return base
	}
	stdout, stderr, err := b.runCmd(ctx, bin, "token", "lookup", "-format=json")
	if err != nil {
		base.AuthStatus = classifyCLIAuthError(string(stderr) + " " + string(stdout))
		base.Detail = bin + " token lookup failed."
		return base
	}

	var doc struct {
		Data struct {
			DisplayName string   `json:"display_name"`
			Policies    []string `json:"policies"`
			Renewable   bool     `json:"renewable"`
		} `json:"data"`
	}
	if json.Unmarshal(stdout, &doc) == nil && (doc.Data.DisplayName != "" || len(doc.Data.Policies) > 0) {
		base.AuthStatus = AuthStatusAuthenticatedSSO
		base.Principal = doc.Data.DisplayName
		base.SessionMode = bin + "_token_metadata"
		base.Detail = "Verified non-secret token metadata in memory (token ID/accessor stripped)."
		if len(doc.Data.Policies) > 0 {
			base.Metadata = map[string]string{"policies": strings.Join(doc.Data.Policies, ",")}
		}
		return base
	}
	base.AuthStatus = AuthStatusUnconfigured
	return base
}

func classifyCLIAuthError(msg string) AuthStatus {
	low := strings.ToLower(msg)
	switch {
	case strings.Contains(low, "expired") ||
		strings.Contains(low, "re-authenticate") ||
		strings.Contains(low, "sso session") && strings.Contains(low, "invalid") ||
		strings.Contains(low, "token has expired") ||
		strings.Contains(low, "refresh token") ||
		strings.Contains(low, "401") ||
		strings.Contains(low, "unauthorized"):
		return AuthStatusAuthExpired
	case strings.Contains(low, "accessdenied") ||
		strings.Contains(low, "access denied") ||
		strings.Contains(low, "permission denied") ||
		strings.Contains(low, "forbidden") ||
		strings.Contains(low, "403"):
		return AuthStatusPermissionDenied
	default:
		return AuthStatusUnconfigured
	}
}

func extractGHLogin(text string) string {
	for _, ln := range strings.Split(text, "\n") {
		low := strings.ToLower(ln)
		if idx := strings.Index(low, "account "); idx >= 0 {
			rest := strings.TrimSpace(ln[idx+len("account "):])
			fields := strings.Fields(rest)
			if len(fields) > 0 {
				return strings.Trim(fields[0], "(),:")
			}
		}
	}
	return ""
}

func firstSafeLine(s string) string {
	for _, ln := range strings.Split(s, "\n") {
		t := strings.TrimSpace(ln)
		if t != "" {
			if len(t) > 128 {
				t = t[:128]
			}
			return t
		}
	}
	return ""
}

func providerDisplayName(id string) string {
	switch id {
	case "aws_sso":
		return "AWS SSO / STS"
	case "gcloud":
		return "Google Cloud CLI"
	case "azure":
		return "Azure CLI"
	case "vercel":
		return "Vercel CLI"
	case "heroku":
		return "Heroku CLI"
	case "supabase":
		return "Supabase CLI"
	case "github":
		return "GitHub CLI"
	case "kubectl":
		return "Kubernetes Context"
	case "openbao":
		return "OpenBao"
	case "vault":
		return "HashiCorp Vault"
	case "os_keychain":
		return "OS Keychain"
	default:
		return id
	}
}

func defaultRunCommand(timeout time.Duration) CommandRunner {
	return func(ctx context.Context, name string, args ...string) ([]byte, []byte, error) {
		runCtx, cancel := context.WithTimeout(ctx, timeout)
		defer cancel()
		cmd := exec.CommandContext(runCtx, name, args...)
		var stdout, stderr cappedBuf
		stdout.max = maxCLIOutputBytes
		stderr.max = 16 * 1024
		cmd.Stdout = &stdout
		cmd.Stderr = &stderr
		err := cmd.Run()
		if err != nil {
			var exitErr *exec.ExitError
			if errors.As(err, &exitErr) {
				return stdout.buf.Bytes(), stderr.buf.Bytes(), err
			}
			return stdout.buf.Bytes(), stderr.buf.Bytes(), err
		}
		return stdout.buf.Bytes(), stderr.buf.Bytes(), nil
	}
}

type cappedBuf struct {
	buf bytes.Buffer
	max int
}

func (c *cappedBuf) Write(p []byte) (int, error) {
	rem := c.max - c.buf.Len()
	if rem > 0 {
		if len(p) > rem {
			_, _ = c.buf.Write(p[:rem])
		} else {
			_, _ = c.buf.Write(p)
		}
	}
	return len(p), nil
}

func cloneStatusResponse(in StatusResponse) StatusResponse {
	out := in
	if len(in.Providers) > 0 {
		out.Providers = make([]ProviderMetadata, len(in.Providers))
		for i, p := range in.Providers {
			cp := p
			if len(p.Metadata) > 0 {
				cp.Metadata = make(map[string]string, len(p.Metadata))
				for k, v := range p.Metadata {
					cp.Metadata[k] = v
				}
			}
			out.Providers[i] = cp
		}
	}
	return out
}
