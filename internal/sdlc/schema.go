package sdlc

import (
	"errors"
	"fmt"
	"regexp"
	"strings"
	"time"

	"github.com/DecapodLabs/darkmatter/internal/manifold"
)

const (

	ObservationSchemaVersion = "darkmatter.sdlc_observation.v1"

	StatusSchemaVersion = "darkmatter.sdlc_status.v1"

	ExtensionRPCProtocol = "darkmatter.sdlc_rpc.v1"

	AuthorityBoundary = "Darkmatter SDLC observations are strictly read-only metadata projections (grants_readiness=false); Decapod alone adjudicates governance readiness."

	MaxEntitiesPerObservation = 2048

	MaxStdoutBytes = 4 * 1024 * 1024

	DefaultExtensionTimeout = 15 * time.Second

	MaxExtensionTimeout = 60 * time.Second

	DefaultCacheTTL = 5 * time.Minute

	MaxCacheEntries = 256

	MaxCacheFileBytes = 4 * 1024 * 1024
)

type HealthState string

const (
	HealthActiveFresh       HealthState = "active_fresh"
	HealthConfigured        HealthState = "configured"
	HealthUnconfigured      HealthState = "unconfigured"
	HealthStale             HealthState = "stale"
	HealthDegraded          HealthState = "degraded"
	HealthRateLimited       HealthState = "rate_limited"
	HealthAuthExpired       HealthState = "auth_expired"
	HealthDisabled          HealthState = "disabled"
	HealthUnsupportedInMode HealthState = "unsupported_in_mode"
)

func IsValidHealthState(s HealthState) bool {
	switch s {
	case HealthActiveFresh,
		HealthConfigured,
		HealthUnconfigured,
		HealthStale,
		HealthDegraded,
		HealthRateLimited,
		HealthAuthExpired,
		HealthDisabled,
		HealthUnsupportedInMode:
		return true
	default:
		return false
	}
}

type RuntimeKind string

const (
	RuntimeBuiltinLocal RuntimeKind = "builtin_local"
	RuntimeStdioJSONRPC RuntimeKind = "stdio_jsonrpc"
	RuntimeWASMJSONRPC  RuntimeKind = "wasm_jsonrpc"
)

var (
	ErrInvalidObservation       = errors.New("invalid sdlc observation")
	ErrReadinessGrantForbidden  = errors.New("extension attempted grants_readiness=true (fail-closed)")
	ErrWriteCapabilityForbidden = errors.New("extension must declare read_only=true (fail-closed)")
	ErrEntityCapExceeded        = errors.New("extension observation exceeds entity cap")
	ErrDigestMismatch           = errors.New("extension binary sha256 digest mismatch")
	ErrInsecureConfigPerms      = errors.New("extensions config permissions must be owner-only (0600)")
	ErrSecretInRepoHints        = errors.New("repository hints must not contain secret or credential keys")
	ErrExtensionNotFound        = errors.New("extension not found")
	ErrUnsupportedInMode        = errors.New("extension runtime unsupported in current build mode")
)

var (
	sha1HexRe      = regexp.MustCompile(`^[0-9a-fA-F]{40}$`)
	sha256HexRe    = regexp.MustCompile(`^[0-9a-fA-F]{64}$`)
	safeExtIDRe    = regexp.MustCompile(`^[a-zA-Z0-9._-]{1,96}$`)
	secretKeyHints = []string{
		"secret", "token", "password", "passwd", "api_key", "apikey",
		"private_key", "access_key", "credential", "dsn", "connection_string",
		"client_secret", "bearer", "cookie", "auth_header",
	}
)

func DetectHashAlg(sha string) string {
	s := strings.TrimSpace(sha)
	switch len(s) {
	case 64:
		if sha256HexRe.MatchString(s) {
			return "sha256"
		}
	case 40:
		if sha1HexRe.MatchString(s) {
			return "sha1"
		}
	}
	return ""
}

type Anchor struct {
	RepoID      string `json:"repo_id"`
	CommitSHA   string `json:"commit_sha,omitempty"`
	HashAlg     string `json:"hash_alg,omitempty"`
	Branch      string `json:"branch,omitempty"`
	Tag         string `json:"tag,omitempty"`
	ComponentID string `json:"component_id,omitempty"`
}

func (a *Anchor) Normalize(fallbackPath string) {
	if a == nil {
		return
	}
	a.RepoID = strings.TrimSpace(a.RepoID)
	a.CommitSHA = strings.ToLower(strings.TrimSpace(a.CommitSHA))
	a.Branch = strings.TrimSpace(a.Branch)
	a.Tag = strings.TrimSpace(a.Tag)
	if a.CommitSHA != "" && a.HashAlg == "" {
		a.HashAlg = DetectHashAlg(a.CommitSHA)
	}
	a.HashAlg = strings.ToLower(strings.TrimSpace(a.HashAlg))
	a.ComponentID = strings.TrimSpace(a.ComponentID)
	if a.ComponentID == "" && strings.TrimSpace(fallbackPath) != "" {
		a.ComponentID = manifold.ComponentIDForPath(fallbackPath)
	}
}

type IaCLocation struct {
	ID               string            `json:"id"`
	Kind             string            `json:"kind"`
	Path             string            `json:"path"`
	ComponentID      string            `json:"component_id"`
	ResourceType     string            `json:"resource_type,omitempty"`
	ResourceName     string            `json:"resource_name,omitempty"`
	Provider         string            `json:"provider,omitempty"`
	Environment      string            `json:"environment,omitempty"`
	TargetComponents []string          `json:"target_components,omitempty"`
	RelationKind     string            `json:"relation_kind,omitempty"`
	Line             int               `json:"line,omitempty"`
	Metadata         map[string]string `json:"metadata,omitempty"`
	Anchor           Anchor            `json:"anchor"`
}

type CIRunObservation struct {
	ID              string `json:"id"`
	Provider        string `json:"provider"`
	Pipeline        string `json:"pipeline"`
	Job             string `json:"job,omitempty"`
	RunID           string `json:"run_id,omitempty"`
	Status          string `json:"status"`
	RecordedStatus  string `json:"recorded_status,omitempty"`
	BindingStatus   string `json:"binding_status"`
	CandidateSHA    string `json:"candidate_sha,omitempty"`
	ObservedHeadSHA string `json:"observed_head_sha,omitempty"`
	ComponentID     string `json:"component_id,omitempty"`
	URL             string `json:"url,omitempty"`
	StartedAt       string `json:"started_at,omitempty"`
	CompletedAt     string `json:"completed_at,omitempty"`
	DurationMs      int64  `json:"duration_ms,omitempty"`
	Summary         string `json:"summary,omitempty"`
	Required        bool   `json:"required,omitempty"`
	Anchor          Anchor `json:"anchor"`
}

type RuntimeDeployment struct {
	ID          string            `json:"id"`
	Runtime     string            `json:"runtime"`
	Name        string            `json:"name"`
	Namespace   string            `json:"namespace,omitempty"`
	Context     string            `json:"context,omitempty"`
	Image       string            `json:"image,omitempty"`
	ImageDigest string            `json:"image_digest,omitempty"`
	State       string            `json:"state"`
	ComponentID string            `json:"component_id,omitempty"`
	CommitSHA   string            `json:"commit_sha,omitempty"`
	Ports       []string          `json:"ports,omitempty"`
	Labels      map[string]string `json:"labels,omitempty"`
	ObservedAt  string            `json:"observed_at,omitempty"`
	Anchor      Anchor            `json:"anchor"`
}

type TelemetrySignal struct {
	ID          string            `json:"id"`
	Kind        string            `json:"kind"`
	Category    string            `json:"category,omitempty"`
	Severity    string            `json:"severity"`
	Algorithm   string            `json:"algorithm,omitempty"`
	KeySize     int               `json:"key_size,omitempty"`
	QuantumSafe *bool             `json:"quantum_safe,omitempty"`
	TLSVersion  string            `json:"tls_version,omitempty"`
	Path        string            `json:"path,omitempty"`
	Line        int               `json:"line,omitempty"`
	ComponentID string            `json:"component_id,omitempty"`
	Title       string            `json:"title"`
	Summary     string            `json:"summary,omitempty"`
	Attributes  map[string]string `json:"attributes,omitempty"`
	ObservedAt  string            `json:"observed_at,omitempty"`
	Anchor      Anchor            `json:"anchor"`
}

type CorrelationLink struct {
	FromComponent string   `json:"from_component"`
	ToComponent   string   `json:"to_component"`
	Kind          string   `json:"kind"`
	Evidence      []string `json:"evidence,omitempty"`
}

type Observation struct {
	SchemaVersion      string              `json:"schema_version"`
	ExtensionID        string              `json:"extension_id"`
	ExtensionKind      RuntimeKind         `json:"extension_kind"`
	ReadOnly           bool                `json:"read_only"`
	GrantsReadiness    bool                `json:"grants_readiness"`
	AuthorityBoundary  string              `json:"authority_boundary"`
	ObservedAt         string              `json:"observed_at"`
	Anchor             Anchor              `json:"anchor"`
	Health             HealthState         `json:"health"`
	HealthReason       string              `json:"health_reason,omitempty"`
	IaCLocations       []IaCLocation       `json:"iac_locations"`
	CIRuns             []CIRunObservation  `json:"ci_runs"`
	RuntimeDeployments []RuntimeDeployment `json:"runtime_deployments"`
	TelemetrySignals   []TelemetrySignal   `json:"telemetry_signals"`
	Correlations       []CorrelationLink   `json:"correlations,omitempty"`
	Truncated          bool                `json:"truncated,omitempty"`
	CacheHit           bool                `json:"cache_hit,omitempty"`
}

func (o *Observation) EntityCount() int {
	if o == nil {
		return 0
	}
	return len(o.IaCLocations) + len(o.CIRuns) + len(o.RuntimeDeployments) + len(o.TelemetrySignals)
}

func (o *Observation) EnsureNonNilSlices() {
	if o == nil {
		return
	}
	if o.IaCLocations == nil {
		o.IaCLocations = []IaCLocation{}
	}
	if o.CIRuns == nil {
		o.CIRuns = []CIRunObservation{}
	}
	if o.RuntimeDeployments == nil {
		o.RuntimeDeployments = []RuntimeDeployment{}
	}
	if o.TelemetrySignals == nil {
		o.TelemetrySignals = []TelemetrySignal{}
	}
	if o.Correlations == nil {
		o.Correlations = []CorrelationLink{}
	}
}

func ValidateObservation(obs *Observation) error {
	if obs == nil {
		return fmt.Errorf("%w: nil observation", ErrInvalidObservation)
	}
	if obs.SchemaVersion != ObservationSchemaVersion {
		return fmt.Errorf("%w: unsupported schema_version %q (want %q)", ErrInvalidObservation, obs.SchemaVersion, ObservationSchemaVersion)
	}
	if !obs.ReadOnly {
		return ErrWriteCapabilityForbidden
	}
	if obs.GrantsReadiness {
		return ErrReadinessGrantForbidden
	}
	obs.ExtensionID = strings.TrimSpace(obs.ExtensionID)
	if obs.ExtensionID == "" || !safeExtIDRe.MatchString(obs.ExtensionID) {
		return fmt.Errorf("%w: invalid extension_id %q", ErrInvalidObservation, obs.ExtensionID)
	}
	if !IsValidHealthState(obs.Health) {
		return fmt.Errorf("%w: invalid health state %q", ErrInvalidObservation, obs.Health)
	}
	if obs.EntityCount() > MaxEntitiesPerObservation {
		return fmt.Errorf("%w: %d > %d", ErrEntityCapExceeded, obs.EntityCount(), MaxEntitiesPerObservation)
	}
	if err := validateAnchor(&obs.Anchor, ""); err != nil {
		return err
	}
	if obs.AuthorityBoundary == "" {
		obs.AuthorityBoundary = AuthorityBoundary
	}
	if obs.ObservedAt == "" {
		obs.ObservedAt = time.Now().UTC().Format(time.RFC3339)
	}
	obs.EnsureNonNilSlices()

	for i := range obs.IaCLocations {
		loc := &obs.IaCLocations[i]
		if loc.ComponentID == "" && loc.Path != "" {
			loc.ComponentID = manifold.ComponentIDForPath(loc.Path)
		}
		inheritAnchor(&loc.Anchor, obs.Anchor, loc.Path, loc.ComponentID)
		if err := validateAnchor(&loc.Anchor, loc.Path); err != nil {
			return fmt.Errorf("%w: iac_locations[%d]: %v", ErrInvalidObservation, i, err)
		}
		loc.Metadata = sanitizeMetadataMap(loc.Metadata)
	}
	for i := range obs.CIRuns {
		run := &obs.CIRuns[i]
		inheritAnchor(&run.Anchor, obs.Anchor, "", run.ComponentID)
		if err := validateAnchor(&run.Anchor, ""); err != nil {
			return fmt.Errorf("%w: ci_runs[%d]: %v", ErrInvalidObservation, i, err)
		}
	}
	for i := range obs.RuntimeDeployments {
		dep := &obs.RuntimeDeployments[i]
		inheritAnchor(&dep.Anchor, obs.Anchor, "", dep.ComponentID)
		if err := validateAnchor(&dep.Anchor, ""); err != nil {
			return fmt.Errorf("%w: runtime_deployments[%d]: %v", ErrInvalidObservation, i, err)
		}
		dep.Labels = sanitizeMetadataMap(dep.Labels)
	}
	for i := range obs.TelemetrySignals {
		sig := &obs.TelemetrySignals[i]
		if sig.ComponentID == "" && sig.Path != "" {
			sig.ComponentID = manifold.ComponentIDForPath(sig.Path)
		}
		inheritAnchor(&sig.Anchor, obs.Anchor, sig.Path, sig.ComponentID)
		if err := validateAnchor(&sig.Anchor, sig.Path); err != nil {
			return fmt.Errorf("%w: telemetry_signals[%d]: %v", ErrInvalidObservation, i, err)
		}
		sig.Attributes = sanitizeMetadataMap(sig.Attributes)
	}
	return nil
}

func inheritAnchor(dst *Anchor, parent Anchor, fallbackPath, compID string) {
	if dst.RepoID == "" {
		dst.RepoID = parent.RepoID
	}
	if dst.CommitSHA == "" {
		dst.CommitSHA = parent.CommitSHA
	}
	if dst.HashAlg == "" {
		dst.HashAlg = parent.HashAlg
	}
	if dst.Branch == "" {
		dst.Branch = parent.Branch
	}
	if dst.Tag == "" {
		dst.Tag = parent.Tag
	}
	if dst.ComponentID == "" {
		dst.ComponentID = compID
	}
	dst.Normalize(fallbackPath)
}

func validateAnchor(a *Anchor, fallbackPath string) error {
	a.Normalize(fallbackPath)
	if a.CommitSHA != "" {
		detected := DetectHashAlg(a.CommitSHA)
		if detected == "" {
			return fmt.Errorf("%w: invalid commit_sha %q", ErrInvalidObservation, a.CommitSHA)
		}
		if a.HashAlg != "" && a.HashAlg != detected {
			return fmt.Errorf("%w: hash_alg %q mismatches commit_sha length (%s)", ErrInvalidObservation, a.HashAlg, detected)
		}
		a.HashAlg = detected
	} else if a.HashAlg != "" && a.HashAlg != "sha1" && a.HashAlg != "sha256" {
		return fmt.Errorf("%w: invalid hash_alg %q", ErrInvalidObservation, a.HashAlg)
	}
	return nil
}

func IsSecretLikeKey(key string) bool {
	return isSecretLikeKey(key)
}

func SanitizeMetadataMap(in map[string]string) map[string]string {
	return sanitizeMetadataMap(in)
}

func isSecretLikeKey(key string) bool {
	low := strings.ToLower(strings.TrimSpace(key))
	if low == "" {
		return false
	}

	switch low {
	case "auth_status", "has_api_key", "secret_count", "token_count", "quantum_safe":
		return false
	}
	for _, hint := range secretKeyHints {
		if strings.Contains(low, hint) {
			return true
		}
	}
	return false
}

func sanitizeMetadataMap(in map[string]string) map[string]string {
	if len(in) == 0 {
		return nil
	}
	out := make(map[string]string, len(in))
	for k, v := range in {
		if isSecretLikeKey(k) {
			continue
		}
		cleanV := strings.TrimSpace(v)
		if len(cleanV) > 256 {
			cleanV = cleanV[:256]
		}
		out[strings.TrimSpace(k)] = cleanV
	}
	if len(out) == 0 {
		return nil
	}
	return out
}

type ExtensionStatus struct {
	ID               string      `json:"id"`
	Name             string      `json:"name"`
	Runtime          RuntimeKind `json:"runtime"`
	Enabled          bool        `json:"enabled"`
	ReadOnly         bool        `json:"read_only"`
	GrantsReadiness  bool        `json:"grants_readiness"`
	Health           HealthState `json:"health"`
	Reason           string      `json:"reason,omitempty"`
	DigestPinned     bool        `json:"digest_pinned,omitempty"`
	AllowedHosts     []string    `json:"allowed_hosts,omitempty"`
	Capabilities     []string    `json:"capabilities,omitempty"`
	LastObservedAt   string      `json:"last_observed_at,omitempty"`
	CacheHit         bool        `json:"cache_hit,omitempty"`
	CircuitState     string      `json:"circuit_state,omitempty"`
	RateLimitPerMin  int         `json:"rate_limit_per_min,omitempty"`
	ZeroEgress       bool        `json:"zero_egress"`
	CredentialSlots  []string    `json:"credential_slots,omitempty"`
	SupportsRefresh  bool        `json:"supports_refresh"`
	SupportsSelfTest bool        `json:"supports_self_test"`
}

type HostStatusResponse struct {
	SchemaVersion      string            `json:"schema_version"`
	ReadOnly           bool              `json:"read_only"`
	GrantsReadiness    bool              `json:"grants_readiness"`
	AuthorityBoundary  string            `json:"authority_boundary"`
	ZeroSecretGate     bool              `json:"zero_secret_gate"`
	ObservedAt         string            `json:"observed_at"`
	Repository         string            `json:"repository,omitempty"`
	Anchor             *Anchor           `json:"anchor,omitempty"`
	LocalRuntimeOptIn  bool              `json:"local_runtime_opt_in"`
	ConfigLoaded       bool              `json:"config_loaded"`
	ConfigError        string            `json:"config_error,omitempty"`
	Extensions         []ExtensionStatus `json:"extensions"`
}

type AggregatedObservation struct {
	SchemaVersion      string              `json:"schema_version"`
	ReadOnly           bool                `json:"read_only"`
	GrantsReadiness    bool                `json:"grants_readiness"`
	AuthorityBoundary  string              `json:"authority_boundary"`
	ObservedAt         string              `json:"observed_at"`
	Anchor             Anchor              `json:"anchor"`
	ComponentFilter    string              `json:"component_filter,omitempty"`
	Health             HealthState         `json:"health"`
	Extensions         []ExtensionStatus   `json:"extensions"`
	IaCLocations       []IaCLocation       `json:"iac_locations"`
	CIRuns             []CIRunObservation  `json:"ci_runs"`
	RuntimeDeployments []RuntimeDeployment `json:"runtime_deployments"`
	TelemetrySignals   []TelemetrySignal   `json:"telemetry_signals"`
	Correlations       []CorrelationLink   `json:"correlations"`
	Summary            ObservationSummary  `json:"summary"`
	RepoHints          *RepoHints          `json:"repo_hints,omitempty"`
}

type ObservationSummary struct {
	IaCCount              int            `json:"iac_count"`
	CIRunCount            int            `json:"ci_run_count"`
	RuntimeCount          int            `json:"runtime_count"`
	TelemetryCount        int            `json:"telemetry_count"`
	CorrelationCount      int            `json:"correlation_count"`
	IaCByKind             map[string]int `json:"iac_by_kind,omitempty"`
	CBOMAlgorithms        []string       `json:"cbom_algorithms,omitempty"`
	WeakCryptoFindings    int            `json:"weak_crypto_findings"`
	QuantumSafeFindings   int            `json:"quantum_safe_findings"`
	ExactHeadReceipts     int            `json:"exact_head_receipts"`
	StaleBehindHeadCount  int            `json:"stale_behind_head_count"`
}
