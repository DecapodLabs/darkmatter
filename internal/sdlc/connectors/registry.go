package connectors

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"regexp"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/DecapodLabs/darkmatter/internal/manifold"
	"github.com/DecapodLabs/darkmatter/internal/sdlc"
	"github.com/DecapodLabs/darkmatter/internal/vaultbridge"
)

const (

	ConnectorListSchemaVersion = "darkmatter.sdlc_connector_list.v1"

	ConnectorHealthSchemaVersion = "darkmatter.sdlc_connector_health.v1"

	DefaultMaxPages = 5

	MaxAllowedPages = 20
)

var ErrConnectorNotFound = errors.New("connector not found")

type Category string

const (
	CategoryCloudInfra     Category = "cloud_infra"
	CategoryCIPipeline     Category = "ci_pipeline"
	CategorySecretMetadata Category = "secret_metadata"
	CategoryObservability  Category = "observability"
)

type ConnectorConfig struct {
	ID              string                               `json:"id"`
	Enabled         bool                                 `json:"enabled"`
	Endpoint        string                               `json:"endpoint,omitempty"`
	AllowedHosts    []string                             `json:"allowed_hosts,omitempty"`
	CredentialSlots map[string]sdlc.CredentialSlotConfig `json:"credential_slots,omitempty"`
	MaxPages        int                                  `json:"max_pages,omitempty"`
	MaxEntities     int                                  `json:"max_entities,omitempty"`
	Timeout         time.Duration                        `json:"timeout,omitempty"`
	Params          map[string]string                    `json:"params,omitempty"`
}

func (c ConnectorConfig) EffectiveMaxPages() int {
	if c.MaxPages <= 0 {
		return DefaultMaxPages
	}
	if c.MaxPages > MaxAllowedPages {
		return MaxAllowedPages
	}
	return c.MaxPages
}

func (c ConnectorConfig) EffectiveMaxEntities() int {
	if c.MaxEntities <= 0 || c.MaxEntities > sdlc.MaxEntitiesPerObservation {
		return sdlc.MaxEntitiesPerObservation
	}
	return c.MaxEntities
}

type ConnectorDescriptor struct {
	ID                  string                 `json:"id"`
	DisplayName         string                 `json:"display_name"`
	Category            Category               `json:"category"`
	Capabilities        []string               `json:"capabilities"`
	DefaultAllowedHosts []string               `json:"default_allowed_hosts"`
	AllowedHosts        []string               `json:"allowed_hosts"`
	CredentialSlots     []string               `json:"credential_slots"`
	Enabled             bool                   `json:"enabled"`
	Configured          bool                   `json:"configured"`
	ReadOnly            bool                   `json:"read_only"`
	GrantsReadiness     bool                   `json:"grants_readiness"`
	ZeroSecretValues    bool                   `json:"zero_secret_values"`
	Health              sdlc.HealthState       `json:"health"`
	AuthStatus          vaultbridge.AuthStatus `json:"auth_status"`
	Reason              string                 `json:"reason,omitempty"`
}

type ConnectorHealth struct {
	SchemaVersion     string                 `json:"schema_version"`
	ConnectorID       string                 `json:"connector_id"`
	DisplayName       string                 `json:"display_name"`
	Category          Category               `json:"category"`
	Enabled           bool                   `json:"enabled"`
	Configured        bool                   `json:"configured"`
	ReadOnly          bool                   `json:"read_only"`
	GrantsReadiness   bool                   `json:"grants_readiness"`
	ZeroSecretValues  bool                   `json:"zero_secret_values"`
	AuthorityBoundary string                 `json:"authority_boundary"`
	Health            sdlc.HealthState       `json:"health"`
	AuthStatus        vaultbridge.AuthStatus `json:"auth_status"`
	Reason            string                 `json:"reason,omitempty"`
	AllowedHosts      []string               `json:"allowed_hosts"`
	CredentialSlots   []string               `json:"credential_slots"`
	Anchor            *sdlc.Anchor           `json:"anchor,omitempty"`
	CheckedAt         string                 `json:"checked_at"`
}

type ConnectorListResponse struct {
	SchemaVersion     string                `json:"schema_version"`
	ReadOnly          bool                  `json:"read_only"`
	GrantsReadiness   bool                  `json:"grants_readiness"`
	ZeroSecretValues  bool                  `json:"zero_secret_values"`
	AuthorityBoundary string                `json:"authority_boundary"`
	ObservedAt        string                `json:"observed_at"`
	Anchor            *sdlc.Anchor          `json:"anchor,omitempty"`
	Total             int                   `json:"total"`
	Connectors        []ConnectorDescriptor `json:"connectors"`
}

type ObserveRequest struct {
	Anchor          sdlc.Anchor
	Hints           *sdlc.RepoHints
	ComponentFilter string
	Config          ConnectorConfig
	RawPayload      []byte
}

type Connector interface {
	ID() string
	DisplayName() string
	Category() Category
	Capabilities() []string
	DefaultAllowedHosts() []string
	CredentialSlots() []string
	ParsePayload(raw []byte, anchor sdlc.Anchor, params map[string]string) (sdlc.Observation, error)
	Health(ctx context.Context, cfg ConnectorConfig, client *sdlc.EgressClient) ConnectorHealth
	Observe(ctx context.Context, req ObserveRequest, client *sdlc.EgressClient) (sdlc.Observation, error)
}

type RegistryOptions struct {
	Configs              map[string]ConnectorConfig
	ResolveSecret        sdlc.SecretResolver
	UpstreamTransport    http.RoundTripper
	AllowLoopbackForTest bool
	EgressProxy          *sdlc.EgressProxy
	Now                  func() time.Time
}

type Registry struct {
	mu                   sync.RWMutex
	connectors           map[string]Connector
	configs              map[string]ConnectorConfig
	resolveSecret        sdlc.SecretResolver
	upstreamTransport    http.RoundTripper
	allowLoopbackForTest bool
	egressProxy          *sdlc.EgressProxy
	nowFn                func() time.Time
}

func NewRegistry(opts RegistryOptions) *Registry {
	nowFn := opts.Now
	if nowFn == nil {
		nowFn = time.Now
	}
	r := &Registry{
		connectors:           make(map[string]Connector, 20),
		configs:              make(map[string]ConnectorConfig),
		resolveSecret:        opts.ResolveSecret,
		upstreamTransport:    opts.UpstreamTransport,
		allowLoopbackForTest: opts.AllowLoopbackForTest,
		egressProxy:          opts.EgressProxy,
		nowFn:                nowFn,
	}

	_ = r.Register(&awsConnector{})
	_ = r.Register(&gcpConnector{})
	_ = r.Register(&azureConnector{})
	_ = r.Register(&vercelConnector{})
	_ = r.Register(&supabaseConnector{})
	_ = r.Register(&herokuConnector{})
	_ = r.Register(&cloudflareConnector{})
	_ = r.Register(&kubernetesConnector{})

	_ = r.Register(&githubActionsConnector{})
	_ = r.Register(&buildkiteConnector{})
	_ = r.Register(&jenkinsConnector{})
	_ = r.Register(&spinnakerConnector{})

	_ = r.Register(&vaultConnector{})
	_ = r.Register(&awsSecretsManagerConnector{})
	_ = r.Register(&gcpSecretManagerConnector{})
	_ = r.Register(&azureKeyVaultConnector{})

	_ = r.Register(&awsCloudWatchConnector{})
	_ = r.Register(&datadogConnector{})
	_ = r.Register(&prometheusConnector{})

	for id, cfg := range opts.Configs {
		if cfg.ID == "" {
			cfg.ID = id
		}
		_ = r.Configure(cfg)
	}
	return r
}

func (r *Registry) Register(c Connector) error {
	if c == nil || strings.TrimSpace(c.ID()) == "" {
		return errors.New("connector and non-empty ID are required")
	}
	id := strings.ToLower(strings.TrimSpace(c.ID()))
	r.mu.Lock()
	defer r.mu.Unlock()
	r.connectors[id] = c
	return nil
}

func (r *Registry) Configure(cfg ConnectorConfig) error {
	id := strings.ToLower(strings.TrimSpace(cfg.ID))
	if id == "" {
		return errors.New("connector id is required")
	}
	for k := range cfg.Params {
		if sdlc.IsSecretLikeKey(k) {
			return fmt.Errorf("%w: forbidden secret-like param key %q on connector %q", sdlc.ErrSecretInRepoHints, k, id)
		}
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, ok := r.connectors[id]; !ok {
		return fmt.Errorf("%w: %s", ErrConnectorNotFound, id)
	}
	cfg.ID = id
	r.configs[id] = cloneConnectorConfig(cfg)
	return nil
}

func (r *Registry) Get(id string) (Connector, bool) {
	key := strings.ToLower(strings.TrimSpace(id))
	r.mu.RLock()
	defer r.mu.RUnlock()
	c, ok := r.connectors[key]
	return c, ok
}

func (r *Registry) IDs() []string {
	r.mu.RLock()
	defer r.mu.RUnlock()
	ids := make([]string, 0, len(r.connectors))
	for id := range r.connectors {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	return ids
}

func (r *Registry) effectiveConfigLocked(c Connector) ConnectorConfig {
	cfg, ok := r.configs[c.ID()]
	if !ok {
		cfg = ConnectorConfig{
			ID:           c.ID(),
			Enabled:      false,
			AllowedHosts: append([]string(nil), c.DefaultAllowedHosts()...),
		}
	} else {
		cfg = cloneConnectorConfig(cfg)
		if len(cfg.AllowedHosts) == 0 {
			cfg.AllowedHosts = append([]string(nil), c.DefaultAllowedHosts()...)
		}
	}
	return cfg
}

func (r *Registry) newClientForConfig(cfg ConnectorConfig) *sdlc.EgressClient {
	if r.egressProxy != nil {
		return sdlc.NewEgressClientThroughProxy(r.egressProxy, cfg.Timeout)
	}
	return sdlc.NewEgressClient(sdlc.EgressProxyOptions{
		AllowedHosts:         cfg.AllowedHosts,
		CredentialSlots:      cfg.CredentialSlots,
		ResolveSecret:        r.resolveSecret,
		Timeout:              cfg.Timeout,
		UpstreamTransport:    r.upstreamTransport,
		AllowLoopbackForTest: r.allowLoopbackForTest,
	})
}

func (r *Registry) List(_ context.Context, anchor *sdlc.Anchor) ConnectorListResponse {
	r.mu.RLock()
	ids := make([]string, 0, len(r.connectors))
	for id := range r.connectors {
		ids = append(ids, id)
	}
	sort.Strings(ids)

	descs := make([]ConnectorDescriptor, 0, len(ids))
	for _, id := range ids {
		c := r.connectors[id]
		cfg := r.effectiveConfigLocked(c)
		client := r.newClientForConfig(cfg)
		configured := isConnectorConfigured(c, cfg, client)
		health, authStatus, reason := staticConnectorState(c, cfg, configured)
		descs = append(descs, ConnectorDescriptor{
			ID:                  c.ID(),
			DisplayName:         c.DisplayName(),
			Category:            c.Category(),
			Capabilities:        append([]string(nil), c.Capabilities()...),
			DefaultAllowedHosts: append([]string(nil), c.DefaultAllowedHosts()...),
			AllowedHosts:        append([]string(nil), cfg.AllowedHosts...),
			CredentialSlots:     append([]string(nil), c.CredentialSlots()...),
			Enabled:             cfg.Enabled,
			Configured:          configured,
			ReadOnly:            true,
			GrantsReadiness:     false,
			ZeroSecretValues:    true,
			Health:              health,
			AuthStatus:          authStatus,
			Reason:              reason,
		})
	}
	r.mu.RUnlock()

	return ConnectorListResponse{
		SchemaVersion:     ConnectorListSchemaVersion,
		ReadOnly:          true,
		GrantsReadiness:   false,
		ZeroSecretValues:  true,
		AuthorityBoundary: sdlc.AuthorityBoundary,
		ObservedAt:        r.nowFn().UTC().Format(time.RFC3339),
		Anchor:            anchor,
		Total:             len(descs),
		Connectors:        descs,
	}
}

func (r *Registry) Health(ctx context.Context, id string, anchor *sdlc.Anchor) (ConnectorHealth, error) {
	key := strings.ToLower(strings.TrimSpace(id))
	r.mu.RLock()
	c, ok := r.connectors[key]
	if !ok {
		r.mu.RUnlock()
		return ConnectorHealth{}, fmt.Errorf("%w: %s", ErrConnectorNotFound, id)
	}
	cfg := r.effectiveConfigLocked(c)
	client := r.newClientForConfig(cfg)
	r.mu.RUnlock()

	h := c.Health(ctx, cfg, client)
	h.SchemaVersion = ConnectorHealthSchemaVersion
	h.ConnectorID = c.ID()
	h.DisplayName = c.DisplayName()
	h.Category = c.Category()
	h.Enabled = cfg.Enabled
	h.ReadOnly = true
	h.GrantsReadiness = false
	h.ZeroSecretValues = true
	h.AuthorityBoundary = sdlc.AuthorityBoundary
	h.AllowedHosts = append([]string(nil), cfg.AllowedHosts...)
	h.CredentialSlots = append([]string(nil), c.CredentialSlots()...)
	h.Anchor = anchor
	if h.CheckedAt == "" {
		h.CheckedAt = r.nowFn().UTC().Format(time.RFC3339)
	}
	if !sdlc.IsValidHealthState(h.Health) {
		h.Health = sdlc.HealthDegraded
	}
	if !vaultbridge.IsValidAuthStatus(h.AuthStatus) {
		h.AuthStatus = vaultbridge.AuthStatusUnconfigured
	}
	h.Reason = ScrubString(h.Reason)
	return h, nil
}

func (r *Registry) Observe(ctx context.Context, id string, anchor sdlc.Anchor, hints *sdlc.RepoHints, componentFilter string) (sdlc.Observation, error) {
	key := strings.ToLower(strings.TrimSpace(id))
	r.mu.RLock()
	c, ok := r.connectors[key]
	if !ok {
		r.mu.RUnlock()
		return sdlc.Observation{}, fmt.Errorf("%w: %s", ErrConnectorNotFound, id)
	}
	cfg := r.effectiveConfigLocked(c)
	client := r.newClientForConfig(cfg)
	r.mu.RUnlock()

	anchor.Normalize("")
	obs, err := c.Observe(ctx, ObserveRequest{
		Anchor:          anchor,
		Hints:           hints,
		ComponentFilter: strings.TrimSpace(componentFilter),
		Config:          cfg,
	}, client)
	if err != nil {
		return sdlc.Observation{}, err
	}
	return finalizeObservation(obs, c.ID(), anchor, cfg.EffectiveMaxEntities(), componentFilter)
}

func (r *Registry) ObserveWithPayload(id string, raw []byte, anchor sdlc.Anchor, params map[string]string) (sdlc.Observation, error) {
	c, ok := r.Get(id)
	if !ok {
		return sdlc.Observation{}, fmt.Errorf("%w: %s", ErrConnectorNotFound, id)
	}
	anchor.Normalize("")
	obs, err := c.ParsePayload(raw, anchor, params)
	if err != nil {
		return sdlc.Observation{}, err
	}
	return finalizeObservation(obs, c.ID(), anchor, sdlc.MaxEntitiesPerObservation, "")
}

func finalizeObservation(obs sdlc.Observation, connectorID string, anchor sdlc.Anchor, maxEntities int, componentFilter string) (sdlc.Observation, error) {
	obs.SchemaVersion = sdlc.ObservationSchemaVersion
	if obs.ExtensionID == "" {
		obs.ExtensionID = "connector." + connectorID
	}
	if obs.ExtensionKind == "" {
		obs.ExtensionKind = sdlc.RuntimeBuiltinLocal
	}
	obs.ReadOnly = true
	obs.GrantsReadiness = false
	obs.AuthorityBoundary = sdlc.AuthorityBoundary
	if obs.Anchor.RepoID == "" {
		obs.Anchor.RepoID = anchor.RepoID
	}
	if obs.Anchor.CommitSHA == "" {
		obs.Anchor.CommitSHA = anchor.CommitSHA
	}
	if obs.Anchor.HashAlg == "" {
		obs.Anchor.HashAlg = anchor.HashAlg
	}
	if obs.Anchor.Branch == "" {
		obs.Anchor.Branch = anchor.Branch
	}
	if obs.Anchor.Tag == "" {
		obs.Anchor.Tag = anchor.Tag
	}
	obs.HealthReason = ScrubString(obs.HealthReason)
	if comp := strings.TrimSpace(componentFilter); comp != "" {
		filterObservationComponent(&obs, comp)
	}
	EnforceBounds(&obs, maxEntities)
	if err := sdlc.ValidateObservation(&obs); err != nil {
		return sdlc.Observation{}, err
	}
	return obs, nil
}

func filterObservationComponent(obs *sdlc.Observation, comp string) {
	if obs == nil || comp == "" {
		return
	}
	var iac []sdlc.IaCLocation
	for _, x := range obs.IaCLocations {
		if x.ComponentID == comp {
			iac = append(iac, x)
		}
	}
	obs.IaCLocations = iac

	var runs []sdlc.CIRunObservation
	for _, x := range obs.CIRuns {
		if x.ComponentID == comp || x.ComponentID == "" {
			runs = append(runs, x)
		}
	}
	obs.CIRuns = runs

	var deps []sdlc.RuntimeDeployment
	for _, x := range obs.RuntimeDeployments {
		if x.ComponentID == comp {
			deps = append(deps, x)
		}
	}
	obs.RuntimeDeployments = deps

	var sigs []sdlc.TelemetrySignal
	for _, x := range obs.TelemetrySignals {
		if x.ComponentID == comp {
			sigs = append(sigs, x)
		}
	}
	obs.TelemetrySignals = sigs

	var links []sdlc.CorrelationLink
	for _, x := range obs.Correlations {
		if x.FromComponent == comp || x.ToComponent == comp {
			links = append(links, x)
		}
	}
	obs.Correlations = links
	obs.EnsureNonNilSlices()
}

func NewBaseObservation(connectorID string, anchor sdlc.Anchor) sdlc.Observation {
	anchor.Normalize("")
	obs := sdlc.Observation{
		SchemaVersion:     sdlc.ObservationSchemaVersion,
		ExtensionID:       "connector." + connectorID,
		ExtensionKind:     sdlc.RuntimeBuiltinLocal,
		ReadOnly:          true,
		GrantsReadiness:   false,
		AuthorityBoundary: sdlc.AuthorityBoundary,
		ObservedAt:        time.Now().UTC().Format(time.RFC3339),
		Anchor:            anchor,
		Health:            sdlc.HealthActiveFresh,
	}
	obs.EnsureNonNilSlices()
	return obs
}

func EnforceBounds(obs *sdlc.Observation, maxEntities int) {
	if obs == nil {
		return
	}
	if maxEntities <= 0 || maxEntities > sdlc.MaxEntitiesPerObservation {
		maxEntities = sdlc.MaxEntitiesPerObservation
	}
	rem := maxEntities
	if len(obs.IaCLocations) > rem {
		obs.IaCLocations = obs.IaCLocations[:rem]
		obs.Truncated = true
	}
	rem -= len(obs.IaCLocations)
	if len(obs.CIRuns) > rem {
		obs.CIRuns = obs.CIRuns[:rem]
		obs.Truncated = true
	}
	rem -= len(obs.CIRuns)
	if len(obs.RuntimeDeployments) > rem {
		obs.RuntimeDeployments = obs.RuntimeDeployments[:rem]
		obs.Truncated = true
	}
	rem -= len(obs.RuntimeDeployments)
	if len(obs.TelemetrySignals) > rem {
		obs.TelemetrySignals = obs.TelemetrySignals[:rem]
		obs.Truncated = true
	}
	obs.EnsureNonNilSlices()
}

var connectorSecretPatterns = []*regexp.Regexp{
	regexp.MustCompile(`-----BEGIN [A-Z0-9 ]*PRIVATE KEY-----`),
	regexp.MustCompile(`\b(?:ghp|gho|ghu|ghs|ghr)_[A-Za-z0-9]{20,}\b`),
	regexp.MustCompile(`\bgithub_pat_[A-Za-z0-9_]{20,}\b`),
	regexp.MustCompile(`\b(?:AKIA|ASIA|AIDA|AROA)[0-9A-Z]{16}\b`),
	regexp.MustCompile(`\bsk-ant-[A-Za-z0-9_-]{20,}\b`),
	regexp.MustCompile(`\bsk-(?:proj-|live-|test-)?[A-Za-z0-9_-]{24,}\b`),
	regexp.MustCompile(`\b(?:sk|rk)_live_[A-Za-z0-9]{16,}\b`),
	regexp.MustCompile(`\bxox[baprs]-[A-Za-z0-9-]{10,}\b`),
	regexp.MustCompile(`\bAIza[0-9A-Za-z_-]{35}\b`),
	regexp.MustCompile(`\bhvs\.[A-Za-z0-9_-]{20,}\b`),
	regexp.MustCompile(`\beyJ[A-Za-z0-9_-]{10,}\.eyJ[A-Za-z0-9_-]{10,}\.[A-Za-z0-9_-]{10,}\b`),
	regexp.MustCompile(`(?i)\bBearer\s+[A-Za-z0-9._~+/=-]{16,}`),
	regexp.MustCompile(`(?i)\b(?:postgres(?:ql)?|mysql|mongodb(?:\+srv)?|redis|rediss|amqp|amqps|mssql|sqlserver)://[^/\s:@]+:[^@\s]+@`),
	regexp.MustCompile(`DARKMATTER_SECRET_CANARY_[A-Za-z0-9_-]+`),
}

func ContainsSecretPattern(s string) bool {
	if strings.TrimSpace(s) == "" {
		return false
	}
	for _, re := range connectorSecretPatterns {
		if re.MatchString(s) {
			return true
		}
	}
	return false
}

func ScrubString(s string) string {
	clean := strings.TrimSpace(s)
	if clean == "" {
		return ""
	}
	for _, re := range connectorSecretPatterns {
		clean = re.ReplaceAllString(clean, "[REDACTED]")
	}
	if len(clean) > 256 {
		clean = clean[:256]
	}
	return clean
}

func ScrubMap(in map[string]string) map[string]string {
	if len(in) == 0 {
		return nil
	}
	sanitized := sdlc.SanitizeMetadataMap(in)
	if len(sanitized) == 0 {
		return nil
	}
	out := make(map[string]string, len(sanitized))
	for k, v := range sanitized {
		if ContainsSecretPattern(k) {
			continue
		}
		out[k] = ScrubString(v)
	}
	if len(out) == 0 {
		return nil
	}
	return out
}

func SafeKeyNames(m map[string]any) []string {
	if len(m) == 0 {
		return nil
	}
	names := make([]string, 0, len(m))
	for k := range m {
		clean := strings.TrimSpace(k)
		if clean == "" || ContainsSecretPattern(clean) {
			continue
		}
		names = append(names, clean)
	}
	sort.Strings(names)
	if len(names) > 64 {
		names = names[:64]
	}
	return names
}

func ClassifyUpstreamError(statusCode int, err error) (sdlc.HealthState, vaultbridge.AuthStatus, string) {
	if err != nil {
		switch {
		case errors.Is(err, sdlc.ErrCredentialMissing):
			return sdlc.HealthUnconfigured, vaultbridge.AuthStatusUnconfigured, "Credential slot is not configured in host environment."
		case errors.Is(err, sdlc.ErrCredentialForbidden):
			return sdlc.HealthDegraded, vaultbridge.AuthStatusPermissionDenied, "Credential slot is not authorized for target host."
		case errors.Is(err, sdlc.ErrSSRFBlocked):
			return sdlc.HealthDegraded, vaultbridge.AuthStatusPermissionDenied, "Upstream request blocked by SSRF egress policy."
		case errors.Is(err, sdlc.ErrRedirectBlocked):
			return sdlc.HealthDegraded, vaultbridge.AuthStatusPermissionDenied, "Upstream HTTP redirect blocked by read-only egress policy."
		case errors.Is(err, sdlc.ErrEgressDenied):
			return sdlc.HealthDegraded, vaultbridge.AuthStatusPermissionDenied, "Upstream host denied by connector allowlist."
		case errors.Is(err, sdlc.ErrMethodNotAllowed):
			return sdlc.HealthDegraded, vaultbridge.AuthStatusPermissionDenied, "Read-only connector rejected non-GET/HEAD method."
		case errors.Is(err, context.DeadlineExceeded):
			return sdlc.HealthDegraded, vaultbridge.AuthStatusAuthenticatedSSO, "Upstream read timed out (unavailable)."
		}
	}
	switch statusCode {
	case http.StatusUnauthorized:
		return sdlc.HealthAuthExpired, vaultbridge.AuthStatusAuthExpired, "Upstream returned HTTP 401 Unauthorized (token expired or invalid)."
	case http.StatusForbidden:
		return sdlc.HealthDegraded, vaultbridge.AuthStatusPermissionDenied, "Upstream returned HTTP 403 Forbidden (insufficient read-only scope)."
	case http.StatusNotFound:
		return sdlc.HealthDegraded, vaultbridge.AuthStatusAuthenticatedSSO, "Upstream resource not found (HTTP 404). Verify repository or workflow path."
	case http.StatusUnprocessableEntity:
		return sdlc.HealthDegraded, vaultbridge.AuthStatusAuthenticatedSSO, "Upstream rejected request parameters (HTTP 422 invalid input)."
	case http.StatusBadRequest:
		return sdlc.HealthDegraded, vaultbridge.AuthStatusAuthenticatedSSO, "Upstream rejected request parameters (HTTP 400 invalid input)."
	case http.StatusTooManyRequests:
		return sdlc.HealthRateLimited, vaultbridge.AuthStatusAuthenticatedSSO, "Upstream returned HTTP 429 Too Many Requests (rate limited)."
	}
	if statusCode >= 500 {
		return sdlc.HealthDegraded, vaultbridge.AuthStatusAuthenticatedSSO, fmt.Sprintf("Upstream service error (HTTP %d).", statusCode)
	}
	if statusCode >= 400 {
		return sdlc.HealthDegraded, vaultbridge.AuthStatusAuthenticatedSSO, fmt.Sprintf("Upstream rejected read request (HTTP %d).", statusCode)
	}
	if err != nil {
		return sdlc.HealthDegraded, vaultbridge.AuthStatusAuthenticatedSSO, ScrubString(err.Error())
	}
	return sdlc.HealthActiveFresh, vaultbridge.AuthStatusAuthenticatedSSO, "Read-only upstream probe succeeded."
}

func isConnectorConfigured(c Connector, cfg ConnectorConfig, client *sdlc.EgressClient) bool {
	if !cfg.Enabled {
		return false
	}
	if strings.TrimSpace(cfg.Endpoint) == "" {
		return false
	}
	slots := c.CredentialSlots()
	if len(slots) == 0 || client == nil {
		return true
	}
	for _, slot := range slots {
		if !client.HasCredential(slot) {
			return false
		}
	}
	return true
}

func staticConnectorState(c Connector, cfg ConnectorConfig, configured bool) (sdlc.HealthState, vaultbridge.AuthStatus, string) {
	if !cfg.Enabled {
		return sdlc.HealthDisabled, vaultbridge.AuthStatusUnconfigured, "Connector disabled by default (opt-in required in host configuration)."
	}
	if strings.TrimSpace(cfg.Endpoint) == "" {
		return sdlc.HealthUnconfigured, vaultbridge.AuthStatusUnconfigured, "Connector endpoint URL is not configured."
	}
	if !configured {
		return sdlc.HealthUnconfigured, vaultbridge.AuthStatusUnconfigured, "Required host credential slots are not set in process environment."
	}
	return sdlc.HealthConfigured, vaultbridge.AuthStatusAuthenticatedSSO, "Connector configured for read-only observation."
}

func standardHealthProbe(ctx context.Context, c Connector, cfg ConnectorConfig, client *sdlc.EgressClient, healthPath string, extraHeaders map[string]string) ConnectorHealth {
	nowStr := time.Now().UTC().Format(time.RFC3339)
	h := ConnectorHealth{
		SchemaVersion:     ConnectorHealthSchemaVersion,
		ConnectorID:       c.ID(),
		DisplayName:       c.DisplayName(),
		Category:          c.Category(),
		Enabled:           cfg.Enabled,
		ReadOnly:          true,
		GrantsReadiness:   false,
		ZeroSecretValues:  true,
		AuthorityBoundary: sdlc.AuthorityBoundary,
		AllowedHosts:      append([]string(nil), cfg.AllowedHosts...),
		CredentialSlots:   append([]string(nil), c.CredentialSlots()...),
		CheckedAt:         nowStr,
	}
	if !cfg.Enabled {
		h.Health = sdlc.HealthDisabled
		h.AuthStatus = vaultbridge.AuthStatusUnconfigured
		h.Reason = "Connector disabled by default."
		return h
	}
	endpoint := strings.TrimSpace(cfg.Endpoint)
	if endpoint == "" {
		h.Health = sdlc.HealthUnconfigured
		h.AuthStatus = vaultbridge.AuthStatusUnconfigured
		h.Reason = "Connector endpoint is not configured."
		return h
	}
	if client == nil {
		h.Health = sdlc.HealthUnconfigured
		h.AuthStatus = vaultbridge.AuthStatusUnconfigured
		h.Reason = "Egress client unavailable."
		return h
	}
	for _, slot := range c.CredentialSlots() {
		if !client.HasCredential(slot) {
			h.Health = sdlc.HealthUnconfigured
			h.AuthStatus = vaultbridge.AuthStatusUnconfigured
			h.Reason = fmt.Sprintf("Credential slot %q not configured in host environment.", slot)
			return h
		}
	}
	h.Configured = true
	targetURL := joinEndpointPath(endpoint, healthPath)
	resp, err := client.DoReadOnlyWithSlots(ctx, http.MethodGet, targetURL, c.CredentialSlots(), extraHeaders)
	if err != nil || resp.StatusCode < 200 || resp.StatusCode >= 300 {
		hs, as, reason := ClassifyUpstreamError(resp.StatusCode, err)
		h.Health = hs
		h.AuthStatus = as
		h.Reason = reason
		return h
	}
	h.Health = sdlc.HealthActiveFresh
	h.AuthStatus = vaultbridge.AuthStatusAuthenticatedSSO
	h.Reason = "Read-only upstream health check succeeded."
	return h
}

func standardObserve(ctx context.Context, c Connector, req ObserveRequest, client *sdlc.EgressClient, observePath string, extraHeaders map[string]string) (sdlc.Observation, error) {
	if len(req.RawPayload) > 0 {
		return c.ParsePayload(req.RawPayload, req.Anchor, req.Config.Params)
	}
	obs := NewBaseObservation(c.ID(), req.Anchor)
	if !req.Config.Enabled {
		obs.Health = sdlc.HealthDisabled
		obs.HealthReason = "Connector disabled by default."
		return obs, nil
	}
	endpoint := strings.TrimSpace(req.Config.Endpoint)
	if endpoint == "" {
		obs.Health = sdlc.HealthUnconfigured
		obs.HealthReason = "Connector endpoint is not configured."
		return obs, nil
	}
	if client == nil {
		obs.Health = sdlc.HealthUnconfigured
		obs.HealthReason = "Egress client unavailable."
		return obs, nil
	}
	for _, slot := range c.CredentialSlots() {
		if !client.HasCredential(slot) {
			obs.Health = sdlc.HealthUnconfigured
			obs.HealthReason = fmt.Sprintf("Credential slot %q not configured in host environment.", slot)
			return obs, nil
		}
	}

	maxPages := req.Config.EffectiveMaxPages()
	curURL := joinEndpointPath(endpoint, observePath)
	var merged sdlc.Observation
	initialized := false
	truncated := false

	for page := 0; page < maxPages && curURL != ""; page++ {
		resp, err := client.DoReadOnlyWithSlots(ctx, http.MethodGet, curURL, c.CredentialSlots(), extraHeaders)
		if err != nil || resp.StatusCode < 200 || resp.StatusCode >= 300 {
			hs, _, reason := ClassifyUpstreamError(resp.StatusCode, err)
			if !initialized {
				obs.Health = hs
				obs.HealthReason = reason
				return obs, nil
			}
			merged.Health = sdlc.HealthDegraded
			merged.HealthReason = fmt.Sprintf("Partial observation (%d pages) before upstream error: %s", page, reason)
			return merged, nil
		}
		if resp.Truncated {
			truncated = true
		}
		pageObs, pErr := c.ParsePayload(resp.Body, req.Anchor, req.Config.Params)
		if pErr != nil {
			if !initialized {
				obs.Health = sdlc.HealthDegraded
				obs.HealthReason = "Malformed upstream payload: " + ScrubString(pErr.Error())
				return obs, nil
			}
			merged.Health = sdlc.HealthDegraded
			merged.HealthReason = "Malformed paginated payload: " + ScrubString(pErr.Error())
			return merged, nil
		}
		if !initialized {
			merged = pageObs
			initialized = true
		} else {
			mergeObservations(&merged, pageObs)
		}
		if merged.EntityCount() >= req.Config.EffectiveMaxEntities() {
			truncated = true
			break
		}
		nextURL := extractNextPageURL(resp.Headers, resp.Body, curURL)
		if nextURL == "" || nextURL == curURL {
			break
		}
		if page+1 >= maxPages {
			truncated = true
			break
		}
		curURL = nextURL
	}

	if !initialized {
		return obs, nil
	}
	if truncated {
		merged.Truncated = true
	}
	return merged, nil
}

func mergeObservations(dst *sdlc.Observation, src sdlc.Observation) {
	dst.IaCLocations = append(dst.IaCLocations, src.IaCLocations...)
	dst.CIRuns = append(dst.CIRuns, src.CIRuns...)
	dst.RuntimeDeployments = append(dst.RuntimeDeployments, src.RuntimeDeployments...)
	dst.TelemetrySignals = append(dst.TelemetrySignals, src.TelemetrySignals...)
	dst.Correlations = append(dst.Correlations, src.Correlations...)
	if src.Truncated {
		dst.Truncated = true
	}
}

func joinEndpointPath(endpoint, relPath string) string {
	base := strings.TrimRight(strings.TrimSpace(endpoint), "/")
	if relPath == "" {
		return base
	}

	if u, err := url.Parse(base); err == nil && u.Path != "" && u.Path != "/" {
		return base
	}
	if !strings.HasPrefix(relPath, "/") {
		relPath = "/" + relPath
	}
	return base + relPath
}

func extractNextPageURL(hdr http.Header, body []byte, currentURL string) string {

	if link := hdr.Get("Link"); link != "" {
		for _, part := range strings.Split(link, ",") {
			if strings.Contains(strings.ToLower(part), `rel="next"`) {
				start := strings.IndexByte(part, '<')
				end := strings.IndexByte(part, '>')
				if start >= 0 && end > start+1 {
					return strings.TrimSpace(part[start+1 : end])
				}
			}
		}
	}

	var pag struct {
		NextURL     string `json:"next_url"`
		NextLink    string `json:"nextLink"`
		NextPageURL string `json:"next_page_url"`
	}
	if json.Unmarshal(body, &pag) == nil {
		for _, cand := range []string{pag.NextURL, pag.NextLink, pag.NextPageURL} {
			cand = strings.TrimSpace(cand)
			if cand != "" {
				if strings.HasPrefix(cand, "/") {
					if u, err := url.Parse(currentURL); err == nil {
						return u.Scheme + "://" + u.Host + cand
					}
				}
				return cand
			}
		}
	}
	return ""
}

func resolveComponent(pathHint, serviceHint, fallback string) string {
	if p := strings.TrimSpace(pathHint); p != "" {
		return manifold.ComponentIDForPath(p)
	}
	if s := strings.TrimSpace(serviceHint); s != "" {
		if strings.Contains(s, "/") {
			return manifold.ComponentIDForPath(s)
		}
		return manifold.ComponentIDForPath("services/" + s + "/main")
	}
	return fallback
}

func extractCommitSHA(candidates ...string) string {
	for _, raw := range candidates {
		s := strings.ToLower(strings.TrimSpace(raw))
		if sdlc.DetectHashAlg(s) != "" {
			return s
		}

		if idx := strings.LastIndexByte(s, ':'); idx >= 0 && idx+1 < len(s) {
			tail := strings.TrimSpace(s[idx+1:])
			if sdlc.DetectHashAlg(tail) != "" {
				return tail
			}
		}
	}
	return ""
}

func cloneConnectorConfig(in ConnectorConfig) ConnectorConfig {
	out := in
	if len(in.AllowedHosts) > 0 {
		out.AllowedHosts = append([]string(nil), in.AllowedHosts...)
	}
	if len(in.CredentialSlots) > 0 {
		out.CredentialSlots = make(map[string]sdlc.CredentialSlotConfig, len(in.CredentialSlots))
		for k, v := range in.CredentialSlots {
			cp := v
			if len(v.Hosts) > 0 {
				cp.Hosts = append([]string(nil), v.Hosts...)
			}
			out.CredentialSlots[k] = cp
		}
	}
	if len(in.Params) > 0 {
		out.Params = make(map[string]string, len(in.Params))
		for k, v := range in.Params {
			out.Params[k] = v
		}
	}
	return out
}

func nonEmptyStr(a, b string) string {
	if t := strings.TrimSpace(a); t != "" {
		return t
	}
	return strings.TrimSpace(b)
}
