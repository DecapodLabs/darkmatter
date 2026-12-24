package controlplane

import (
	"bufio"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/DecapodLabs/darkmatter/internal/constellation"
	"github.com/DecapodLabs/darkmatter/internal/delivery"
	"github.com/DecapodLabs/darkmatter/internal/diligence"
	"github.com/DecapodLabs/darkmatter/internal/identity"
	"github.com/DecapodLabs/darkmatter/internal/marketplace"
	"github.com/DecapodLabs/darkmatter/internal/sdlc"
	"github.com/DecapodLabs/darkmatter/internal/sdlc/connectors"
	"github.com/DecapodLabs/darkmatter/internal/snapshot"
	"github.com/DecapodLabs/darkmatter/internal/vaultbridge"
	"github.com/DecapodLabs/darkmatter/internal/warroom"
)

const (

	ManifestSchemaVersion = "darkmatter.control_plane_manifest.v1"

	DomainSchemaVersion = "darkmatter.control_plane_domain.v1"

	MutationResultSchemaVersion = "darkmatter.control_plane_mutation.v1"

	ReceiptSchemaVersion = "darkmatter.control_plane_receipt.v1"

	AgentEffectiveConfigSchemaVersion = "decapod.effective-config.v1"

	PrincipalSchemaVersion = "decapod.principal.v1"

	AuthorityBoundary = "Darkmatter Control Plane surfaces role-scoped configuration and operational access behind ZeroSecretGate (INV-ZERO-PLAINTEXT-SECRETS), enforces AAL2 step-up on org_admin mutations, strictly isolates contributor and overseer roles, honestly discloses local_mode vs hosted_only_unavailable domains, never mutates .decapod/ directly, and emits SHA-256 hash-chained audit receipts (grants_readiness=false, bypasses_decapod_validate=false)."

	defaultMaxReceipts       = 1024
	maxDecapodConfigTOMLSize = 512 * 1024
)

const (
	ErrCodeControlPlaneReadOnly     = "CONTROL_PLANE_READ_ONLY"
	ErrCodeOrgAdminRequired         = "ORG_ADMIN_REQUIRED"
	ErrCodeAAL2StepUpRequired       = "AAL2_STEP_UP_REQUIRED"
	ErrCodePlaintextSecretForbidden = "PLAINTEXT_SECRET_FORBIDDEN"
	ErrCodeUnknownDomain            = "UNKNOWN_CONTROL_PLANE_DOMAIN"
	ErrCodeUnknownAction            = "UNKNOWN_CONTROL_PLANE_ACTION"
	ErrCodeInvalidRequest           = "INVALID_CONTROL_PLANE_REQUEST"
	ErrCodeHostedDelegationFailed   = "HOSTED_DELEGATION_FAILED"
)

type Role string

const (
	RoleOrgAdmin    Role = "org_admin"
	RoleContributor Role = "contributor"
	RoleOverseer    Role = "overseer"
)

func ParseRole(raw string) (Role, bool) {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "org_admin":
		return RoleOrgAdmin, true
	case "contributor":
		return RoleContributor, true
	case "overseer", "observer":
		return RoleOverseer, true
	default:
		return "", false
	}
}

func (r Role) CLIRole() string {
	switch r {
	case RoleOrgAdmin:
		return "admin"
	case RoleContributor:
		return "contributor"
	default:
		return "observer"
	}
}

func (r Role) DisplayLabel() string {
	switch r {
	case RoleOrgAdmin:
		return "Org Admin"
	case RoleContributor:
		return "Contributor"
	default:
		return "Observer"
	}
}

type AALLevel string

const (
	AAL1 AALLevel = "aal1"
	AAL2 AALLevel = "aal2"
	AAL3 AALLevel = "aal3"
)

func ParseAAL(raw string) (AALLevel, bool) {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "aal1":
		return AAL1, true
	case "aal2":
		return AAL2, true
	case "aal3":
		return AAL3, true
	default:
		return "", false
	}
}

func (a AALLevel) SatisfiesAAL2() bool {
	return a == AAL2 || a == AAL3
}

type DomainID string

const (
	DomainOrgSeats            DomainID = "org_seats"
	DomainReposEnrollment     DomainID = "repos_enrollment"
	DomainSDLCConnectors      DomainID = "sdlc_connectors"
	DomainCloudKMSPQ          DomainID = "cloud_kms_pq"
	DomainRepoGroups          DomainID = "repo_groups"
	DomainDeliveryPolicy      DomainID = "delivery_policy"
	DomainNotificationsBridge DomainID = "notifications_bridge"
	DomainFinOpsCompliance    DomainID = "finops_compliance"
	DomainInboundIAM          DomainID = "inbound_iam"
	DomainOutboundBroker      DomainID = "outbound_broker"
	DomainWarRoomMarketplace  DomainID = "warroom_marketplace"
	DomainTopologiesResidency DomainID = "topologies_residency"
)

var AllDomainIDs = []DomainID{
	DomainOrgSeats,
	DomainReposEnrollment,
	DomainSDLCConnectors,
	DomainCloudKMSPQ,
	DomainRepoGroups,
	DomainDeliveryPolicy,
	DomainNotificationsBridge,
	DomainFinOpsCompliance,
	DomainInboundIAM,
	DomainOutboundBroker,
	DomainWarRoomMarketplace,
	DomainTopologiesResidency,
}

func ParseDomainID(raw string) (DomainID, bool) {
	id := DomainID(strings.ToLower(strings.TrimSpace(raw)))
	for _, candidate := range AllDomainIDs {
		if id == candidate {
			return id, true
		}
	}
	return "", false
}

const (
	AvailabilityAvailable             = "available"
	AvailabilityLocalEffective        = "local_effective"
	AvailabilityHostedOnlyUnavailable = "hosted_only_unavailable"
)

var (
	plaintextSecretPatterns = []*regexp.Regexp{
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
		regexp.MustCompile(`(?i)\barn:aws[a-z0-9-]*:kms:[^\s"']+`),
		regexp.MustCompile(`DARKMATTER_SECRET_CANARY_[A-Za-z0-9_-]+`),
	}

	forbiddenSecretFieldNames = map[string]struct{}{
		"secret":                {},
		"secret_value":          {},
		"plaintext":             {},
		"plaintext_secret":      {},
		"private_key":           {},
		"kms_key_ref":           {},
		"kms_arn":               {},
		"access_token":          {},
		"refresh_token":         {},
		"id_token":              {},
		"api_key":               {},
		"apikey":                {},
		"password":              {},
		"passwd":                {},
		"dsn":                   {},
		"connection_string":     {},
		"client_secret":         {},
		"aws_secret_access_key": {},
		"aws_session_token":     {},
		"bearer_token":          {},
		"authorization":         {},
		"cookie":                {},
		"credentials":           {},
		"raw_token":             {},
		"vault_token":           {},
		"bao_token":             {},
		"webhook_secret":        {},
		"signing_secret":        {},
		"scim_token":            {},
	}

	safeIdentifierRe = regexp.MustCompile(`^[a-zA-Z0-9._:@/+-]{1,160}$`)
)

func ContainsPlaintextSecret(s string) (bool, string) {
	if s == "" {
		return false, ""
	}
	for _, re := range plaintextSecretPatterns {
		if re.MatchString(s) {
			return true, "secret_pattern_match"
		}
	}
	return false, ""
}

func DetectPlaintextSecretInAny(v any) (bool, string) {
	switch cur := v.(type) {
	case string:
		if found, reason := ContainsPlaintextSecret(cur); found {
			return true, reason
		}
	case map[string]any:
		for k, val := range cur {
			low := strings.ToLower(strings.TrimSpace(k))
			if _, forbidden := forbiddenSecretFieldNames[low]; forbidden {
				switch s := val.(type) {
				case string:
					if strings.TrimSpace(s) != "" {
						return true, "forbidden_secret_field:" + low
					}
				case map[string]any:
					if len(s) > 0 {
						return true, "forbidden_secret_field:" + low
					}
				case []any:
					if len(s) > 0 {
						return true, "forbidden_secret_field:" + low
					}
				default:
					if val != nil {
						return true, "forbidden_secret_field:" + low
					}
				}
			}
			if found, reason := ContainsPlaintextSecret(k); found {
				return true, reason
			}
			if found, reason := DetectPlaintextSecretInAny(val); found {
				return true, reason
			}
		}
	case map[string]string:
		for k, val := range cur {
			low := strings.ToLower(strings.TrimSpace(k))
			if _, forbidden := forbiddenSecretFieldNames[low]; forbidden && strings.TrimSpace(val) != "" {
				return true, "forbidden_secret_field:" + low
			}
			if found, reason := ContainsPlaintextSecret(k); found {
				return true, reason
			}
			if found, reason := ContainsPlaintextSecret(val); found {
				return true, reason
			}
		}
	case []any:
		for _, it := range cur {
			if found, reason := DetectPlaintextSecretInAny(it); found {
				return true, reason
			}
		}
	case []string:
		for _, it := range cur {
			if found, reason := ContainsPlaintextSecret(it); found {
				return true, reason
			}
		}
	}
	return false, ""
}

type PolicyError struct {
	HTTPStatus      int           `json:"-"`
	Code            string        `json:"error"`
	Message         string        `json:"message"`
	StepUpRequired  bool          `json:"step_up_required,omitempty"`
	StepUpCommand   string        `json:"step_up_command,omitempty"`
	GrantsReadiness bool          `json:"grants_readiness"`
	Receipt         *AuditReceipt `json:"receipt,omitempty"`
}

func (e *PolicyError) Error() string {
	if e == nil {
		return ""
	}
	return fmt.Sprintf("%s: %s", e.Code, e.Message)
}

type CallerContext struct {
	Principal          string   `json:"principal"`
	PrincipalKind      string   `json:"principal_kind"`
	Role               Role     `json:"role"`
	AAL                AALLevel `json:"aal"`
	OrgID              string   `json:"org_id"`
	RepoID             string   `json:"repo_id"`
	RepositoryKey      string   `json:"repository_key,omitempty"`
	Environment        string   `json:"environment"`
	AllowedRepos       []string `json:"allowed_repos"`
	RemoteViewReadOnly bool     `json:"remote_view_read_only"`
	HostedConnected    bool     `json:"hosted_connected"`
	Fixture            bool     `json:"fixture"`
}

type PrincipalEnvelope struct {
	SchemaVersion   string   `json:"schema_version"`
	Kind            string   `json:"kind"`
	SubjectID       string   `json:"subject_id"`
	Role            Role     `json:"role"`
	RoleLabel       string   `json:"role_label"`
	CLIRole         string   `json:"cli_role"`
	AAL             AALLevel `json:"aal"`
	AAL2Satisfied   bool     `json:"aal2_satisfied"`
	OrgID           string   `json:"org_id"`
	RepoScopes      []string `json:"repo_scopes"`
	RevocationEpoch uint64   `json:"revocation_epoch"`
	ZeroStaticKeys  bool     `json:"zero_static_keys"`
	ReadOnlyLocked  bool     `json:"read_only_locked"`
}

type ActionDescriptor struct {
	ActionID           string   `json:"action_id"`
	Label              string   `json:"label"`
	Description        string   `json:"description"`
	AllowedRoles       []Role   `json:"allowed_roles"`
	RequiresAAL2       bool     `json:"requires_aal2"`
	ContributorAllowed bool     `json:"contributor_allowed"`
	HostedOnly         bool     `json:"hosted_only"`
	MutatesDecapodDir  bool     `json:"mutates_decapod_dir"`
	ParameterSchema    []string `json:"parameter_schema,omitempty"`
}

type DomainAuditStatus struct {
	ReceiptCount      int    `json:"receipt_count"`
	ChainValid        bool   `json:"chain_valid"`
	LastReceiptID     string `json:"last_receipt_id,omitempty"`
	LastReceiptSHA256 string `json:"last_receipt_sha256,omitempty"`
	LastAction        string `json:"last_action,omitempty"`
	LastActor         string `json:"last_actor,omitempty"`
	LastDecision      string `json:"last_decision,omitempty"`
	LastRecordedAt    string `json:"last_recorded_at,omitempty"`
}

type DomainProjection struct {
	DomainID              DomainID           `json:"domain_id"`
	Title                 string             `json:"title"`
	Category              string             `json:"category"`
	Description           string             `json:"description"`
	Availability          string             `json:"availability"`
	HostedOnlyUnavailable bool               `json:"hosted_only_unavailable"`
	HostedSurfaces        []string           `json:"hosted_surfaces,omitempty"`
	AccessLevel           string             `json:"access_level"`
	ReadOnly              bool               `json:"read_only"`
	AdminFieldsRedacted   bool               `json:"admin_fields_redacted"`
	SourceFree            bool               `json:"source_free"`
	EffectiveConfig       map[string]any     `json:"effective_config"`
	Actions               []ActionDescriptor `json:"actions"`
	AuditStatus           DomainAuditStatus  `json:"audit_status"`
}

type CapabilityMatrixEntry struct {
	DomainID              DomainID `json:"domain_id"`
	Title                 string   `json:"title"`
	Availability          string   `json:"availability"`
	HostedOnlyUnavailable bool     `json:"hosted_only_unavailable"`
	CanRead               bool     `json:"can_read"`
	CanMutate             bool     `json:"can_mutate"`
	RequiresAAL2          bool     `json:"requires_aal2"`
	ActionCount           int      `json:"action_count"`
	AdminFieldsRedacted   bool     `json:"admin_fields_redacted"`
}

type AuditReceipt struct {
	SchemaVersion           string   `json:"schema_version"`
	ReceiptID               string   `json:"receipt_id"`
	Sequence                uint64   `json:"sequence"`
	PrevReceiptSHA256       string   `json:"prev_receipt_sha256"`
	ReceiptSHA256           string   `json:"receipt_sha256"`
	DomainID                DomainID `json:"domain_id"`
	ActionID                string   `json:"action_id"`
	ActorPrincipal          string   `json:"actor_principal"`
	ActorRole               Role     `json:"actor_role"`
	ActorAAL                AALLevel `json:"actor_aal"`
	OrgID                   string   `json:"org_id"`
	RepoID                  string   `json:"repo_id"`
	Environment             string   `json:"environment,omitempty"`
	Decision                string   `json:"decision"`
	ErrorCode               string   `json:"error_code,omitempty"`
	DelegationMode          string   `json:"delegation_mode"`
	HostedSyncStatus        string   `json:"hosted_sync_status"`
	Summary                 string   `json:"summary"`
	ParametersDigestSHA256  string   `json:"parameters_digest_sha256"`
	GrantsReadiness         bool     `json:"grants_readiness"`
	BypassesDecapodValidate bool     `json:"bypasses_decapod_validate"`
	ZeroRepoWrites          bool     `json:"zero_repo_writes"`
	MutatesDecapodDir       bool     `json:"mutates_decapod_dir"`
	RecordedAt              string   `json:"recorded_at"`
}

type ManifestResponse struct {
	SchemaVersion           string                  `json:"schema_version"`
	GeneratedAt             string                  `json:"generated_at"`
	RuntimeMode             string                  `json:"runtime_mode"`
	ReadOnly                bool                    `json:"read_only"`
	RemoteViewReadOnly      bool                    `json:"remote_view_read_only"`
	SourceFree              bool                    `json:"source_free"`
	ZeroPlaintextSecrets    bool                    `json:"zero_plaintext_secrets"`
	ZeroStaticKeys          bool                    `json:"zero_static_keys"`
	GrantsReadiness         bool                    `json:"grants_readiness"`
	BypassesDecapodValidate bool                    `json:"bypasses_decapod_validate"`
	ZeroRepoWrites          bool                    `json:"zero_repo_writes"`
	AuthorityBoundary       string                  `json:"authority_boundary"`
	Principal               PrincipalEnvelope       `json:"principal"`
	AAL2StepUpRequired      bool                    `json:"aal2_step_up_required"`
	AAL2StepUpCommand       string                  `json:"aal2_step_up_command"`
	DomainCount             int                     `json:"domain_count"`
	HostedOnlyCount         int                     `json:"hosted_only_count"`
	LocalEffectiveCount     int                     `json:"local_effective_count"`
	ReceiptChainValid       bool                    `json:"receipt_chain_valid"`
	RecentReceipts          []AuditReceipt          `json:"recent_receipts"`
	CapabilityMatrix        []CapabilityMatrixEntry `json:"capability_matrix"`
	Domains                 []DomainProjection      `json:"domains"`
}

type DomainDetailResponse struct {
	SchemaVersion           string            `json:"schema_version"`
	GeneratedAt             string            `json:"generated_at"`
	RuntimeMode             string            `json:"runtime_mode"`
	ReadOnly                bool              `json:"read_only"`
	RemoteViewReadOnly      bool              `json:"remote_view_read_only"`
	SourceFree              bool              `json:"source_free"`
	ZeroPlaintextSecrets    bool              `json:"zero_plaintext_secrets"`
	GrantsReadiness         bool              `json:"grants_readiness"`
	BypassesDecapodValidate bool              `json:"bypasses_decapod_validate"`
	ZeroRepoWrites          bool              `json:"zero_repo_writes"`
	AuthorityBoundary       string            `json:"authority_boundary"`
	Principal               PrincipalEnvelope `json:"principal"`
	Domain                  DomainProjection  `json:"domain"`
	RecentReceipts          []AuditReceipt    `json:"recent_receipts"`
}

type MutationRequest struct {
	Action      string         `json:"action"`
	RepoID      string         `json:"repo_id,omitempty"`
	Environment string         `json:"environment,omitempty"`
	Reason      string         `json:"reason,omitempty"`
	Parameters  map[string]any `json:"parameters,omitempty"`
}

type MutationResponse struct {
	SchemaVersion           string           `json:"schema_version"`
	Status                  string           `json:"status"`
	DomainID                DomainID         `json:"domain_id"`
	ActionID                string           `json:"action_id"`
	DelegationMode          string           `json:"delegation_mode"`
	HostedOnlyUnavailable   bool             `json:"hosted_only_unavailable"`
	HostedSyncStatus        string           `json:"hosted_sync_status"`
	GrantsReadiness         bool             `json:"grants_readiness"`
	BypassesDecapodValidate bool             `json:"bypasses_decapod_validate"`
	ZeroRepoWrites          bool             `json:"zero_repo_writes"`
	MutatesDecapodDir       bool             `json:"mutates_decapod_dir"`
	AuthorityBoundary       string           `json:"authority_boundary"`
	Receipt                 AuditReceipt     `json:"receipt"`
	UpdatedDomain           DomainProjection `json:"updated_domain"`
}

type AgentEffectiveConfigResponse struct {
	SchemaVersion           string            `json:"schema_version"`
	GeneratedAt             string            `json:"generated_at"`
	ReadOnly                bool              `json:"read_only"`
	RemoteViewReadOnly      bool              `json:"remote_view_read_only"`
	SourceFree              bool              `json:"source_free"`
	GrantsReadiness         bool              `json:"grants_readiness"`
	BypassesDecapodValidate bool              `json:"bypasses_decapod_validate"`
	ZeroStaticKeys          bool              `json:"zero_static_keys"`
	ZeroPlaintextSecrets    bool              `json:"zero_plaintext_secrets"`
	BackendMode             string            `json:"backend_mode"`
	RuntimeMode             string            `json:"runtime_mode"`
	AuthorityBoundary       string            `json:"authority_boundary"`
	Principal               PrincipalEnvelope `json:"principal"`
	Repository              map[string]any    `json:"repository"`
	DeliveryPolicy          map[string]any    `json:"delivery_policy"`
	DataGovernance          map[string]any    `json:"data_governance"`
	Capabilities            map[string]any    `json:"capabilities"`
	CLISnippets             map[string]string `json:"cli_snippets"`
}

type LocalDecapodConfigSummary struct {
	Present                       bool     `json:"present"`
	SchemaVersion                 string   `json:"schema_version,omitempty"`
	ProductName                   string   `json:"product_name,omitempty"`
	Backend                       string   `json:"backend,omitempty"`
	BaseBranch                    string   `json:"base_branch,omitempty"`
	Isolation                     string   `json:"isolation,omitempty"`
	ContainerWorkspaces           bool     `json:"container_workspaces"`
	RequiredProfileID             string   `json:"required_profile_id,omitempty"`
	ProofCommands                 []string `json:"proof_commands"`
	BuildkitePreflightsEnabled    bool     `json:"buildkite_preflights_enabled"`
	ObservationPublicationEnabled bool     `json:"observation_publication_enabled"`
}

type BuildInput struct {
	Caller            CallerContext
	RepoRoot          string
	Repositories      []snapshot.RepositorySummary
	SDLCHost          *sdlc.Host
	ConnectorRegistry *connectors.Registry
	DeliveryPlane     *delivery.Plane
	VaultBridge       *vaultbridge.Bridge
	WarRoomStore      *warroom.Store
	GroupManifestPath string
	AirGapMode        bool
	SovereignRegion   string
	PartnerGrants     []diligence.PartnerGrant
	AmnionEnabled     bool
}

type HostedDelegator func(ctx context.Context, domain DomainID, caller CallerContext, req MutationRequest) (summary string, err error)

type StoreOptions struct {
	MaxReceipts     int
	HostedDelegator HostedDelegator
	Now             func() time.Time
}

type Store struct {
	mu              sync.RWMutex
	nowFn           func() time.Time
	maxReceipts     int
	hostedDelegator HostedDelegator

	receiptSeq      uint64
	lastReceiptHash string
	receipts        []AuditReceipt

	revocationEpoch      uint64
	domainOverrides      map[DomainID]map[string]any
	jitRequests          []map[string]any
	intentDrafts         []map[string]any
	personalNHILeases    []map[string]any
	revokedSessions      map[string]string
	goldenKeys           map[string]*GoldenKeyStatus
	goldenKeyIdempotency map[string]goldenKeyIdempotencyEntry
}

func NewStore(opts StoreOptions) *Store {
	nowFn := opts.Now
	if nowFn == nil {
		nowFn = time.Now
	}
	maxReceipts := opts.MaxReceipts
	if maxReceipts <= 0 {
		maxReceipts = defaultMaxReceipts
	}
	return &Store{
		nowFn:                nowFn,
		maxReceipts:          maxReceipts,
		hostedDelegator:      opts.HostedDelegator,
		lastReceiptHash:      "genesis",
		revocationEpoch:      1,
		domainOverrides:      make(map[DomainID]map[string]any),
		revokedSessions:      make(map[string]string),
		jitRequests:          []map[string]any{},
		intentDrafts:         []map[string]any{},
		personalNHILeases:    []map[string]any{},
		goldenKeys:           make(map[string]*GoldenKeyStatus),
		goldenKeyIdempotency: make(map[string]goldenKeyIdempotencyEntry),
	}
}

type domainMeta struct {
	ID              DomainID
	Title           string
	Category        string
	Description     string
	HostedOnlyLocal bool
	HostedSurfaces  []string
	Actions         []ActionDescriptor
}

var domainCatalog = map[DomainID]domainMeta{
	DomainOrgSeats: {
		ID:              DomainOrgSeats,
		Title:           "Org, Seats, Billing and Renewals",
		Category:        "Organization",
		Description:     "Organization identity, seat allocation, tier plan, renewals, and billing portal handoff.",
		HostedOnlyLocal: true,
		HostedSurfaces:  []string{"org_profile", "seat_allocation", "billing_portal", "subscription_renewals"},
		Actions: []ActionDescriptor{
			{
				ActionID:        "update_org_profile",
				Label:           "Update Organization Profile",
				Description:     "Update organization display metadata and security contact.",
				AllowedRoles:    []Role{RoleOrgAdmin},
				RequiresAAL2:    true,
				HostedOnly:      true,
				ParameterSchema: []string{"display_name", "security_contact"},
			},
			{
				ActionID:        "manage_seat_allocation",
				Label:           "Manage Seat Allocation",
				Description:     "Adjust Org Admin, Contributor, and Observer seat assignments.",
				AllowedRoles:    []Role{RoleOrgAdmin},
				RequiresAAL2:    true,
				HostedOnly:      true,
				ParameterSchema: []string{"principal", "target_role", "seat_action"},
			},
			{
				ActionID:        "open_billing_handoff",
				Label:           "Generate Billing Portal Handoff",
				Description:     "Request a short-lived hosted billing session handoff.",
				AllowedRoles:    []Role{RoleOrgAdmin},
				RequiresAAL2:    true,
				HostedOnly:      true,
				ParameterSchema: []string{"return_surface"},
			},
		},
	},
	DomainReposEnrollment: {
		ID:              DomainReposEnrollment,
		Title:           "Repo Enrollment and GitHub Verification",
		Category:        "Repositories",
		Description:     "Repository enrollment, proof contract verification, and GitHub App installation checks.",
		HostedOnlyLocal: false,
		HostedSurfaces:  []string{"github_app_installation_sync", "org_repo_enrollment_registry"},
		Actions: []ActionDescriptor{
			{
				ActionID:        "enroll_repository",
				Label:           "Enroll Repository",
				Description:     "Enroll or update repository governance binding in the organization.",
				AllowedRoles:    []Role{RoleOrgAdmin},
				RequiresAAL2:    true,
				HostedOnly:      true,
				ParameterSchema: []string{"repo_locator", "default_branch", "verification_mode"},
			},
			{
				ActionID:        "configure_repo_verification",
				Label:           "Configure Repo Verification Policy",
				Description:     "Bind required proof profile and protected branch verification posture.",
				AllowedRoles:    []Role{RoleOrgAdmin},
				RequiresAAL2:    true,
				HostedOnly:      false,
				ParameterSchema: []string{"required_profile_id", "require_signed_commits"},
			},
		},
	},
	DomainSDLCConnectors: {
		ID:              DomainSDLCConnectors,
		Title:           "SDLC Extensions, Connectors, sdlc_relay and Webhooks",
		Category:        "Integrations",
		Description:     "Zero-egress scanners, read-only SDLC connectors, sdlc_relay transport policies, and webhook slot bindings.",
		HostedOnlyLocal: false,
		HostedSurfaces:  []string{"sdlc_relay_ingress", "org_signed_webhook_slots"},
		Actions: []ActionDescriptor{
			{
				ActionID:        "configure_sdlc_connector",
				Label:           "Configure SDLC Connector",
				Description:     "Enable or adjust non-secret SDLC connector policy using decapod.secret.ref.v1 slots only.",
				AllowedRoles:    []Role{RoleOrgAdmin},
				RequiresAAL2:    true,
				HostedOnly:      false,
				ParameterSchema: []string{"connector_id", "enabled", "secret_ref_slot"},
			},
			{
				ActionID:        "configure_sdlc_relay",
				Label:           "Configure sdlc_relay Policy",
				Description:     "Configure hosted sdlc_relay allowlist, burst budget, and mTLS/OIDC attestation mode.",
				AllowedRoles:    []Role{RoleOrgAdmin},
				RequiresAAL2:    true,
				HostedOnly:      true,
				ParameterSchema: []string{"relay_mode", "max_events_per_minute", "allowed_sources"},
			},
			{
				ActionID:        "manage_webhook_slot",
				Label:           "Manage Signed Webhook Slot",
				Description:     "Bind a non-secret webhook signing reference slot (never accepts raw secrets).",
				AllowedRoles:    []Role{RoleOrgAdmin},
				RequiresAAL2:    true,
				HostedOnly:      true,
				ParameterSchema: []string{"webhook_id", "event_types", "secret_ref_slot"},
			},
		},
	},
	DomainCloudKMSPQ: {
		ID:              DomainCloudKMSPQ,
		Title:           "Cloud OIDC/WIF, Golden Keys and PQ Crypto",
		Category:        "Security",
		Description:     "Cloud Workload Identity Federation (AWS/GCP/Azure), repository golden-key lifecycle management, BYOK key-slot references, and FIPS 203/204/205 PQ policy.",
		HostedOnlyLocal: false,
		HostedSurfaces:  []string{"hosted_kms_byok_rotation", "org_cloud_wif_trust_policies", "repository_golden_key_lifecycle"},
		Actions: []ActionDescriptor{
			{
				ActionID:        ActionIssueGoldenKey,
				Label:           "Issue Golden Key",
				Description:     "Issue initial repository golden-key epoch (expected_epoch=0, transitions to pending_target_verification).",
				AllowedRoles:    []Role{RoleOrgAdmin},
				RequiresAAL2:    true,
				HostedOnly:      true,
				ParameterSchema: []string{"repository_key", "expected_epoch", "idempotency_key", "sig_alg"},
			},
			{
				ActionID:        ActionVerifyGoldenKeyTarget,
				Label:           "Verify Golden Key Target",
				Description:     "Transition pending_target_verification to protected after observed negative-control rejection of unauthorized candidates.",
				AllowedRoles:    []Role{RoleOrgAdmin},
				RequiresAAL2:    true,
				HostedOnly:      true,
				ParameterSchema: []string{"repository_key", "expected_epoch", "idempotency_key", "unauthorized_candidates_rejected", "probe_ref", "target_ref"},
			},
			{
				ActionID:        ActionRotateGoldenKey,
				Label:           "Rotate Key",
				Description:     "Rotate active non-revoked golden key to the next epoch while immutably preserving superseded epoch history.",
				AllowedRoles:    []Role{RoleOrgAdmin},
				RequiresAAL2:    true,
				HostedOnly:      true,
				ParameterSchema: []string{"repository_key", "expected_epoch", "idempotency_key", "sig_alg"},
			},
			{
				ActionID:        ActionRevokeGoldenKey,
				Label:           "Revoke Key",
				Description:     "Revoke active golden key epoch with a required audit reason (blocks subsequent rotation).",
				AllowedRoles:    []Role{RoleOrgAdmin},
				RequiresAAL2:    true,
				HostedOnly:      true,
				ParameterSchema: []string{"repository_key", "expected_epoch", "idempotency_key", "reason"},
			},
			{
				ActionID:        "configure_cloud_wif",
				Label:           "Configure Cloud OIDC/WIF Trust",
				Description:     "Bind short-lived AWS/GCP/Azure workload identity federation audience and issuer.",
				AllowedRoles:    []Role{RoleOrgAdmin},
				RequiresAAL2:    true,
				HostedOnly:      true,
				ParameterSchema: []string{"provider", "audience", "role_ref"},
			},
			{
				ActionID:        "configure_kms_byok_slot",
				Label:           "Configure BYOK Slot Reference",
				Description:     "Reference a customer-managed key slot via non-secret pointer.",
				AllowedRoles:    []Role{RoleOrgAdmin},
				RequiresAAL2:    true,
				HostedOnly:      true,
				ParameterSchema: []string{"key_slot_ref", "rotation_days"},
			},
			{
				ActionID:        "update_pq_policy",
				Label:           "Update PQ Crypto Policy",
				Description:     "Set FIPS 203/204/205 hybrid KEM and 30-year SLH-DSA archival custody policy.",
				AllowedRoles:    []Role{RoleOrgAdmin},
				RequiresAAL2:    true,
				HostedOnly:      false,
				ParameterSchema: []string{"kem_policy", "archival_horizon_years"},
			},
		},
	},
	DomainRepoGroups: {
		ID:              DomainRepoGroups,
		Title:           "Repo Groups and Assurance Indexes",
		Category:        "Repositories",
		Description:     "Multi-repository group topology, release train boundaries, and assurance ceiling indexes.",
		HostedOnlyLocal: false,
		HostedSurfaces:  []string{"hosted_repo_group_registry"},
		Actions: []ActionDescriptor{
			{
				ActionID:        "manage_repo_group",
				Label:           "Manage Repository Group",
				Description:     "Create or update a logical repository group and release train membership.",
				AllowedRoles:    []Role{RoleOrgAdmin},
				RequiresAAL2:    true,
				HostedOnly:      false,
				ParameterSchema: []string{"group_id", "group_name", "members"},
			},
			{
				ActionID:        "update_assurance_index",
				Label:           "Update Assurance Index Policy",
				Description:     "Configure minimum assurance ceiling thresholds across grouped repositories.",
				AllowedRoles:    []Role{RoleOrgAdmin},
				RequiresAAL2:    true,
				HostedOnly:      false,
				ParameterSchema: []string{"group_id", "min_tier"},
			},
		},
	},
	DomainDeliveryPolicy: {
		ID:              DomainDeliveryPolicy,
		Title:           "Tri-Mode Delivery Policy and Kill-Switch",
		Category:        "Delivery",
		Description:     "Per-environment delivery mode (observe_only, operator_governed_execute, autonomous_hook_delivery), allowed BYO adapters, and emergency kill-switch.",
		HostedOnlyLocal: false,
		HostedSurfaces:  []string{"org_delivery_policy_propagation"},
		Actions: []ActionDescriptor{
			{
				ActionID:        "update_delivery_policy",
				Label:           "Update Tri-Mode Delivery Policy",
				Description:     "Set effective delivery mode, allowed BYO adapters, and autonomous hook pause state.",
				AllowedRoles:    []Role{RoleOrgAdmin},
				RequiresAAL2:    true,
				HostedOnly:      false,
				ParameterSchema: []string{"mode", "environment", "allowed_adapters", "hooks_paused"},
			},
			{
				ActionID:        "toggle_kill_switch",
				Label:           "Toggle Emergency Delivery Kill-Switch",
				Description:     "Immediately freeze non-observe delivery execution back to observe_only.",
				AllowedRoles:    []Role{RoleOrgAdmin},
				RequiresAAL2:    true,
				HostedOnly:      false,
				ParameterSchema: []string{"kill_switch_active", "environment"},
			},
		},
	},
	DomainNotificationsBridge: {
		ID:              DomainNotificationsBridge,
		Title:           "Notifications, ChatOps and Ticket Intent Bridge",
		Category:        "Integrations",
		Description:     "Notification routing (Slack, Teams, PagerDuty), ticket intake bridges (Jira, Linear, GitHub Issues), and Amnion intent drafts.",
		HostedOnlyLocal: false,
		HostedSurfaces:  []string{"hosted_chatops_routes", "hosted_ticket_webhook_bridge"},
		Actions: []ActionDescriptor{
			{
				ActionID:        "configure_notification_route",
				Label:           "Configure Notification Route",
				Description:     "Configure non-secret notification channel target and alert severity threshold.",
				AllowedRoles:    []Role{RoleOrgAdmin},
				RequiresAAL2:    true,
				HostedOnly:      true,
				ParameterSchema: []string{"channel_kind", "target_ref", "severity_min"},
			},
			{
				ActionID:        "configure_ticket_bridge",
				Label:           "Configure Ticket Intent Bridge",
				Description:     "Bind read-only Jira, Linear, or GitHub Issues intake project mapping.",
				AllowedRoles:    []Role{RoleOrgAdmin},
				RequiresAAL2:    true,
				HostedOnly:      true,
				ParameterSchema: []string{"provider", "project_key", "sync_mode"},
			},
			{
				ActionID:           "create_amnion_intent_draft",
				Label:              "Create Amnion / Ticket Intent Draft",
				Description:        "Draft a non-authoritative Amnion or ticket intent candidate scoped to the current repository.",
				AllowedRoles:       []Role{RoleOrgAdmin, RoleContributor},
				RequiresAAL2:       false,
				ContributorAllowed: true,
				HostedOnly:         false,
				ParameterSchema:    []string{"title", "scope", "ticket_ref"},
			},
		},
	},
	DomainFinOpsCompliance: {
		ID:              DomainFinOpsCompliance,
		Title:           "FinOps Ledger and Compliance Auditor Vault",
		Category:        "Compliance",
		Description:     "Cost/quota guardrails, evidence retention schedules, and SOC2/ISO-27001/HIPAA/DORA/EU-AI-Act auditor vault exports.",
		HostedOnlyLocal: true,
		HostedSurfaces:  []string{"finops_spend_ledger", "compliance_auditor_vault", "evidence_retention_policy"},
		Actions: []ActionDescriptor{
			{
				ActionID:        "update_finops_budget",
				Label:           "Update FinOps Budget Guardrail",
				Description:     "Set soft alert threshold and metering budget cap for hosted organization operations.",
				AllowedRoles:    []Role{RoleOrgAdmin},
				RequiresAAL2:    true,
				HostedOnly:      true,
				ParameterSchema: []string{"monthly_budget_units", "alert_threshold_pct"},
			},
			{
				ActionID:        "configure_auditor_vault",
				Label:           "Configure Compliance Auditor Vault",
				Description:     "Configure framework scopes and immutable auditor export retention windows.",
				AllowedRoles:    []Role{RoleOrgAdmin},
				RequiresAAL2:    true,
				HostedOnly:      true,
				ParameterSchema: []string{"frameworks", "retention_days"},
			},
		},
	},
	DomainInboundIAM: {
		ID:              DomainInboundIAM,
		Title:           "Inbound SAML/OIDC/SCIM, Directory OUs, RBAC/ABAC/ReBAC and Peer-Approved JIT",
		Category:        "Identity",
		Description:     "Workforce identity federation, organizational units, compositional access policies, and time-bounded JIT elevations.",
		HostedOnlyLocal: true,
		HostedSurfaces:  []string{"inbound_saml_oidc_idp", "scim_directory_sync", "org_ou_hierarchy", "rbac_abac_rebac_policies", "jit_peer_approval_queue"},
		Actions: []ActionDescriptor{
			{
				ActionID:        "configure_inbound_idp",
				Label:           "Configure Inbound Workforce IdP",
				Description:     "Configure SAML 2.0 / OIDC issuer metadata and SCIM instant-revocation bindings (zero raw secrets).",
				AllowedRoles:    []Role{RoleOrgAdmin},
				RequiresAAL2:    true,
				HostedOnly:      true,
				ParameterSchema: []string{"provider", "protocol", "issuer_uri", "scim_enabled"},
			},
			{
				ActionID:        "manage_directory_ou",
				Label:           "Manage Directory OU and RBAC/ReBAC Policy",
				Description:     "Update OU paths, group mappings, and least-privilege RBAC/ABAC/ReBAC bindings.",
				AllowedRoles:    []Role{RoleOrgAdmin},
				RequiresAAL2:    true,
				HostedOnly:      true,
				ParameterSchema: []string{"ou_path", "policy_model", "binding_rule"},
			},
			{
				ActionID:        "decide_jit_request",
				Label:           "Approve or Revoke JIT Elevation",
				Description:     "Record peer-approved decision or immediate revocation on a time-boxed JIT request.",
				AllowedRoles:    []Role{RoleOrgAdmin},
				RequiresAAL2:    true,
				HostedOnly:      true,
				ParameterSchema: []string{"request_id", "decision"},
			},
			{
				ActionID:           "request_jit_elevation",
				Label:              "Request Time-Bounded JIT Elevation",
				Description:        "Submit a personal, time-boxed JIT elevation request for peer/admin review.",
				AllowedRoles:       []Role{RoleOrgAdmin, RoleContributor},
				RequiresAAL2:       false,
				ContributorAllowed: true,
				HostedOnly:         false,
				ParameterSchema:    []string{"target_environment", "requested_role", "ttl_minutes"},
			},
		},
	},
	DomainOutboundBroker: {
		ID:              DomainOutboundBroker,
		Title:           "Outbound Identity Broker and Non-Human Agent Identities",
		Category:        "Identity",
		Description:     "Authentik-grade short-lived OIDC/SPIFFE/X.509 identity brokering, DPoP device sessions, and delegated non-human agent leases.",
		HostedOnlyLocal: true,
		HostedSurfaces:  []string{"outbound_oidc_spiffe_broker", "org_nhi_ttl_ceilings", "org_revocation_epoch"},
		Actions: []ActionDescriptor{
			{
				ActionID:        "configure_outbound_broker",
				Label:           "Configure Outbound Identity Broker",
				Description:     "Set OIDC/SPIFFE/X.509 issuer policy, maximum NHI lease TTL, and zero-static-key enforcement.",
				AllowedRoles:    []Role{RoleOrgAdmin},
				RequiresAAL2:    true,
				HostedOnly:      true,
				ParameterSchema: []string{"protocol", "max_ttl_seconds", "zero_static_keys"},
			},
			{
				ActionID:        "revoke_agent_lease_org",
				Label:           "Revoke Organization Agent Lease",
				Description:     "Advance revocation epoch and revoke an active non-human agent lease immediately.",
				AllowedRoles:    []Role{RoleOrgAdmin},
				RequiresAAL2:    true,
				HostedOnly:      true,
				ParameterSchema: []string{"lease_id"},
			},
			{
				ActionID:           "revoke_own_session",
				Label:              "Revoke Own DPoP / Device Session",
				Description:        "Revoke one of your own active DPoP device sessions immediately.",
				AllowedRoles:       []Role{RoleOrgAdmin, RoleContributor},
				RequiresAAL2:       false,
				ContributorAllowed: true,
				HostedOnly:         false,
				ParameterSchema:    []string{"session_id"},
			},
			{
				ActionID:           "request_personal_agent_lease",
				Label:              "Request Personal Delegated Agent Lease",
				Description:        "Request a short-lived, zero-static-key non-human agent lease bound to your delegating identity.",
				AllowedRoles:       []Role{RoleOrgAdmin, RoleContributor},
				RequiresAAL2:       false,
				ContributorAllowed: true,
				HostedOnly:         false,
				ParameterSchema:    []string{"agent_label", "ttl_seconds", "scope_repo"},
			},
		},
	},
	DomainWarRoomMarketplace: {
		ID:              DomainWarRoomMarketplace,
		Title:           "War-Room, Scorecards and Marketplace Entitlements",
		Category:        "Operations",
		Description:     "Multiplayer War-Room custody settings, Maturity Scorecard thresholds, and Curated Marketplace zero-static-secret wizards.",
		HostedOnlyLocal: false,
		HostedSurfaces:  []string{"org_marketplace_entitlements", "org_scorecard_policy"},
		Actions: []ActionDescriptor{
			{
				ActionID:        "update_marketplace_entitlements",
				Label:           "Update Marketplace Entitlement Policy",
				Description:     "Restrict allowed marketplace extensions by trust badge and zero-static-secret posture.",
				AllowedRoles:    []Role{RoleOrgAdmin},
				RequiresAAL2:    true,
				HostedOnly:      true,
				ParameterSchema: []string{"require_verified_digest", "require_zero_static_secret", "allowed_extensions"},
			},
			{
				ActionID:        "update_scorecard_thresholds",
				Label:           "Update Scorecard Tier Thresholds",
				Description:     "Configure organization minimum maturity tier and executive briefing defaults.",
				AllowedRoles:    []Role{RoleOrgAdmin},
				RequiresAAL2:    true,
				HostedOnly:      true,
				ParameterSchema: []string{"min_tier", "briefing_audience"},
			},
			{
				ActionID:           "generate_marketplace_wizard_ref",
				Label:              "Generate Zero-Static-Secret Wizard Config",
				Description:        "Generate a non-secret decapod.secret.ref.v1 / OIDC marketplace extension setup reference.",
				AllowedRoles:       []Role{RoleOrgAdmin, RoleContributor},
				RequiresAAL2:       false,
				ContributorAllowed: true,
				HostedOnly:         false,
				ParameterSchema:    []string{"extension_id", "environment"},
			},
		},
	},
	DomainTopologiesResidency: {
		ID:              DomainTopologiesResidency,
		Title:           "Topologies, Residency, SLAs, Maintenance, M&A/Partner and Formal/PQ",
		Category:        "Governance",
		Description:     "Deployment topology (SaaS, Hybrid, Sovereign Air-Gap), data residency pinning, SLA/maintenance windows, M&A Partner Views, and Formal/PQ governance.",
		HostedOnlyLocal: false,
		HostedSurfaces:  []string{"hosted_topology_placement", "data_residency_pinning", "sla_maintenance_windows"},
		Actions: []ActionDescriptor{
			{
				ActionID:        "update_topology_residency",
				Label:           "Update Topology and Data Residency",
				Description:     "Configure SaaS/Hybrid/Sovereign topology, data residency region, and maintenance window.",
				AllowedRoles:    []Role{RoleOrgAdmin},
				RequiresAAL2:    true,
				HostedOnly:      true,
				ParameterSchema: []string{"topology_mode", "residency_region", "maintenance_window"},
			},
			{
				ActionID:        "manage_partner_grant",
				Label:           "Manage Scoped M&A / Partner Grant",
				Description:     "Create or revoke a time-boxed, source-free partner diligence view grant.",
				AllowedRoles:    []Role{RoleOrgAdmin},
				RequiresAAL2:    true,
				HostedOnly:      true,
				ParameterSchema: []string{"partner_org_id", "allowed_slices", "ttl_hours"},
			},
			{
				ActionID:        "update_formal_pq_policy",
				Label:           "Update Formal Verification and PQ Governance",
				Description:     "Configure strict 5-way formal verdict policy and PQ weak-link gating rules.",
				AllowedRoles:    []Role{RoleOrgAdmin},
				RequiresAAL2:    true,
				HostedOnly:      false,
				ParameterSchema: []string{"require_digest_binding", "block_classical_weak_links"},
			},
		},
	},
}

func ReadLocalDecapodConfig(repoRoot string) LocalDecapodConfigSummary {
	out := LocalDecapodConfigSummary{
		ProofCommands: []string{},
	}
	root := strings.TrimSpace(repoRoot)
	if root == "" {
		return out
	}
	cfgPath := filepath.Join(root, ".decapod", "config.toml")
	info, err := os.Lstat(cfgPath)
	if err != nil || !info.Mode().IsRegular() || info.Size() <= 0 || info.Size() > maxDecapodConfigTOMLSize {
		return out
	}
	f, err := os.Open(cfgPath)
	if err != nil {
		return out
	}
	defer f.Close()

	raw, err := io.ReadAll(io.LimitReader(f, maxDecapodConfigTOMLSize+1))
	if err != nil || len(raw) > maxDecapodConfigTOMLSize {
		return out
	}
	out.Present = true

	section := ""
	seenCmds := map[string]bool{}
	sc := bufio.NewScanner(strings.NewReader(string(raw)))
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		if strings.HasPrefix(line, "[[") && strings.HasSuffix(line, "]]") {
			section = strings.ToLower(strings.TrimSpace(line[2 : len(line)-2]))
			continue
		}
		if strings.HasPrefix(line, "[") && strings.HasSuffix(line, "]") {
			section = strings.ToLower(strings.TrimSpace(line[1 : len(line)-1]))
			continue
		}
		eq := strings.IndexByte(line, '=')
		if eq <= 0 {
			continue
		}
		k := strings.ToLower(strings.TrimSpace(line[:eq]))
		v := strings.TrimSpace(line[eq+1:])
		if hashIdx := strings.IndexByte(v, '#'); hashIdx >= 0 && !strings.HasPrefix(v, "\"") {
			v = strings.TrimSpace(v[:hashIdx])
		}
		unquoted := unquoteTOMLString(v)
		switch {
		case section == "" && k == "schema_version":
			out.SchemaVersion = unquoted
		case section == "custody" && k == "isolation":
			out.Isolation = unquoted
		case section == "repo" && k == "product_name":
			out.ProductName = unquoted
		case section == "repo" && k == "backend":
			out.Backend = unquoted
		case section == "repo" && k == "base_branch":
			out.BaseBranch = unquoted
		case section == "repo" && k == "container_workspaces":
			out.ContainerWorkspaces = strings.EqualFold(unquoted, "true")
		case section == "repo.observation_publication" && k == "enabled":
			out.ObservationPublicationEnabled = strings.EqualFold(unquoted, "true")
		case section == "proof" && k == "validation_buildkite_preflights":
			out.BuildkitePreflightsEnabled = strings.EqualFold(unquoted, "true")
		case section == "proof.required_profile" && k == "id":
			out.RequiredProfileID = unquoted
		case section == "proof.commands" && k == "name":
			if unquoted != "" && !seenCmds[unquoted] {
				seenCmds[unquoted] = true
				out.ProofCommands = append(out.ProofCommands, unquoted)
			}
		}
	}
	sort.Strings(out.ProofCommands)
	return out
}

// IsHostedRepoBackend reports whether the configured [repo].backend elects the hosted Decapod backend.
func IsHostedRepoBackend(raw string) bool {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "darkmatter", "cloud", "dactyl":
		return true
	default:
		return false
	}
}

func normalizeRepoBackend(raw string) string {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "darkmatter":
		return "darkmatter"
	case "cloud", "dactyl":
		return "cloud"
	default:
		return "local"
	}
}

func unquoteTOMLString(raw string) string {
	s := strings.TrimSpace(raw)
	if len(s) >= 2 && s[0] == '"' && s[len(s)-1] == '"' {
		if u, err := strconv.Unquote(s); err == nil {
			return u
		}
		return s[1 : len(s)-1]
	}
	if len(s) >= 2 && s[0] == '\'' && s[len(s)-1] == '\'' {
		return s[1 : len(s)-1]
	}
	return s
}

func normalizeCaller(in CallerContext) CallerContext {
	c := in
	if c.RemoteViewReadOnly {

		c.Role = RoleOverseer
		c.AAL = AAL1
	} else {
		if r, ok := ParseRole(string(c.Role)); ok {
			c.Role = r
		} else {
			c.Role = RoleOrgAdmin
		}
		if a, ok := ParseAAL(string(c.AAL)); ok {
			c.AAL = a
		} else {
			c.AAL = AAL1
		}
	}
	c.Principal = strings.TrimSpace(c.Principal)
	if c.Principal == "" {
		switch c.Role {
		case RoleOrgAdmin:
			c.Principal = "local-org-admin"
		case RoleContributor:
			c.Principal = "local-contributor"
		default:
			c.Principal = "local-observer"
		}
	}
	c.PrincipalKind = strings.TrimSpace(c.PrincipalKind)
	if c.PrincipalKind == "" {
		c.PrincipalKind = "Human"
	}
	c.OrgID = strings.TrimSpace(c.OrgID)
	if c.OrgID == "" {
		c.OrgID = "local-workspace"
	}
	c.RepoID = strings.TrimSpace(c.RepoID)
	if c.RepoID == "" {
		c.RepoID = "default"
	}
	c.Environment = strings.ToLower(strings.TrimSpace(c.Environment))
	if c.Environment == "" {
		c.Environment = "default"
	}
	if len(c.AllowedRepos) == 0 {
		c.AllowedRepos = []string{c.RepoID}
	}
	return c
}

func runtimeModeFor(c CallerContext) string {
	if c.RemoteViewReadOnly {
		return "remote_read_only"
	}
	if c.Fixture {
		return "fixture_preview"
	}
	if c.HostedConnected {
		return "hosted_cloud"
	}
	return "local_mode"
}

func (s *Store) buildPrincipalEnvelope(c CallerContext) PrincipalEnvelope {
	s.mu.RLock()
	epoch := s.revocationEpoch
	s.mu.RUnlock()
	scopes := append([]string(nil), c.AllowedRepos...)
	sort.Strings(scopes)
	return PrincipalEnvelope{
		SchemaVersion:   PrincipalSchemaVersion,
		Kind:            c.PrincipalKind,
		SubjectID:       c.Principal,
		Role:            c.Role,
		RoleLabel:       c.Role.DisplayLabel(),
		CLIRole:         c.Role.CLIRole(),
		AAL:             c.AAL,
		AAL2Satisfied:   c.AAL.SatisfiesAAL2(),
		OrgID:           c.OrgID,
		RepoScopes:      scopes,
		RevocationEpoch: epoch,
		ZeroStaticKeys:  true,
		ReadOnlyLocked:  c.RemoteViewReadOnly || c.Role == RoleOverseer,
	}
}

func (s *Store) BuildManifest(ctx context.Context, in BuildInput) ManifestResponse {
	caller := normalizeCaller(in.Caller)
	in.Caller = caller
	nowISO := s.nowFn().UTC().Format(time.RFC3339)
	rtMode := runtimeModeFor(caller)
	principal := s.buildPrincipalEnvelope(caller)

	domains := make([]DomainProjection, 0, len(AllDomainIDs))
	matrix := make([]CapabilityMatrixEntry, 0, len(AllDomainIDs))
	hostedOnlyCount := 0
	localEffectiveCount := 0

	for _, id := range AllDomainIDs {
		proj := s.buildDomainProjection(ctx, id, in)
		if proj.HostedOnlyUnavailable {
			hostedOnlyCount++
		} else {
			localEffectiveCount++
		}
		domains = append(domains, proj)
		requiresAAL2 := false
		for _, act := range proj.Actions {
			if act.RequiresAAL2 {
				requiresAAL2 = true
				break
			}
		}
		matrix = append(matrix, CapabilityMatrixEntry{
			DomainID:              proj.DomainID,
			Title:                 proj.Title,
			Availability:          proj.Availability,
			HostedOnlyUnavailable: proj.HostedOnlyUnavailable,
			CanRead:               true,
			CanMutate:             !proj.ReadOnly && len(proj.Actions) > 0,
			RequiresAAL2:          requiresAAL2,
			ActionCount:           len(proj.Actions),
			AdminFieldsRedacted:   proj.AdminFieldsRedacted,
		})
	}

	recent := s.recentReceiptsLockedCopy("", 25)
	readOnly := caller.RemoteViewReadOnly || caller.Role == RoleOverseer

	return ManifestResponse{
		SchemaVersion:           ManifestSchemaVersion,
		GeneratedAt:             nowISO,
		RuntimeMode:             rtMode,
		ReadOnly:                readOnly,
		RemoteViewReadOnly:      caller.RemoteViewReadOnly,
		SourceFree:              caller.RemoteViewReadOnly,
		ZeroPlaintextSecrets:    true,
		ZeroStaticKeys:          true,
		GrantsReadiness:         false,
		BypassesDecapodValidate: false,
		ZeroRepoWrites:          true,
		AuthorityBoundary:       AuthorityBoundary,
		Principal:               principal,
		AAL2StepUpRequired:      caller.Role == RoleOrgAdmin && !caller.AAL.SatisfiesAAL2(),
		AAL2StepUpCommand:       "decapod auth step-up",
		DomainCount:             len(domains),
		HostedOnlyCount:         hostedOnlyCount,
		LocalEffectiveCount:     localEffectiveCount,
		ReceiptChainValid:       s.VerifyReceiptChain(),
		RecentReceipts:          recent,
		CapabilityMatrix:        matrix,
		Domains:                 domains,
	}
}

func (s *Store) BuildDomainDetail(ctx context.Context, domainID DomainID, in BuildInput) (DomainDetailResponse, *PolicyError) {
	if _, ok := domainCatalog[domainID]; !ok {
		return DomainDetailResponse{}, &PolicyError{
			HTTPStatus:      http.StatusNotFound,
			Code:            ErrCodeUnknownDomain,
			Message:         fmt.Sprintf("Unknown control-plane domain %q.", domainID),
			GrantsReadiness: false,
		}
	}
	caller := normalizeCaller(in.Caller)
	in.Caller = caller
	nowISO := s.nowFn().UTC().Format(time.RFC3339)
	proj := s.buildDomainProjection(ctx, domainID, in)

	return DomainDetailResponse{
		SchemaVersion:           DomainSchemaVersion,
		GeneratedAt:             nowISO,
		RuntimeMode:             runtimeModeFor(caller),
		ReadOnly:                proj.ReadOnly,
		RemoteViewReadOnly:      caller.RemoteViewReadOnly,
		SourceFree:              caller.RemoteViewReadOnly,
		ZeroPlaintextSecrets:    true,
		GrantsReadiness:         false,
		BypassesDecapodValidate: false,
		ZeroRepoWrites:          true,
		AuthorityBoundary:       AuthorityBoundary,
		Principal:               s.buildPrincipalEnvelope(caller),
		Domain:                  proj,
		RecentReceipts:          s.recentReceiptsLockedCopy(domainID, 16),
	}, nil
}

func (s *Store) BuildAgentEffectiveConfig(ctx context.Context, in BuildInput) AgentEffectiveConfigResponse {
	caller := normalizeCaller(in.Caller)
	in.Caller = caller
	nowISO := s.nowFn().UTC().Format(time.RFC3339)
	cfgSummary := ReadLocalDecapodConfig(in.RepoRoot)

	var delMode delivery.DeliveryMode = delivery.ModeObserveOnly
	killSwitch := false
	hooksPaused := false
	allowedAdapters := []string{}
	if in.DeliveryPlane != nil {
		pol := in.DeliveryPlane.GetPolicy(caller.RepoID, caller.Environment)
		delMode = pol.EffectiveMode
		killSwitch = pol.Policy.KillSwitchActive
		hooksPaused = pol.Policy.HooksPaused
		if len(pol.Policy.AllowedAdapters) > 0 {
			allowedAdapters = append([]string(nil), pol.Policy.AllowedAdapters...)
		}
	}

	secretSlots := collectNonSecretSlotRefs(ctx, in)
	backendMode := "local"
	hostedCap := "unavailable"
	if caller.HostedConnected {
		backendMode = "remote"
		hostedCap = "connected"
	} else if caller.RemoteViewReadOnly {
		backendMode = "remote"
		hostedCap = "read_only_observer"
	}

	region := strings.TrimSpace(in.SovereignRegion)
	if region == "" {
		if in.AirGapMode {
			region = "sovereign-airgap"
		} else {
			region = "local"
		}
	}

	repoBackend := normalizeRepoBackend(cfgSummary.Backend)
	repoInfo := map[string]any{
		"repo_id":                         caller.RepoID,
		"product_name":                    nonEmpty(cfgSummary.ProductName, caller.RepoID),
		"base_branch":                     nonEmpty(cfgSummary.BaseBranch, "main"),
		"repo_backend":                    repoBackend,
		"is_hosted_backend":               IsHostedRepoBackend(cfgSummary.Backend),
		"config_toml_present":             cfgSummary.Present,
		"required_profile_id":             nonEmpty(cfgSummary.RequiredProfileID, "unobserved"),
		"proof_commands":                  cfgSummary.ProofCommands,
		"observation_publication_enabled": cfgSummary.ObservationPublicationEnabled,
		"source_free":                     caller.RemoteViewReadOnly,
	}

	return AgentEffectiveConfigResponse{
		SchemaVersion:           AgentEffectiveConfigSchemaVersion,
		GeneratedAt:             nowISO,
		ReadOnly:                true,
		RemoteViewReadOnly:      caller.RemoteViewReadOnly,
		SourceFree:              caller.RemoteViewReadOnly,
		GrantsReadiness:         false,
		BypassesDecapodValidate: false,
		ZeroStaticKeys:          true,
		ZeroPlaintextSecrets:    true,
		BackendMode:             backendMode,
		RuntimeMode:             runtimeModeFor(caller),
		AuthorityBoundary:       AuthorityBoundary,
		Principal:               s.buildPrincipalEnvelope(caller),
		Repository:              repoInfo,
		DeliveryPolicy: map[string]any{
			"effective_mode":     string(delMode),
			"environment":        caller.Environment,
			"kill_switch_active": killSwitch,
			"hooks_paused":       hooksPaused,
			"allowed_adapters":   allowedAdapters,
		},
		DataGovernance: map[string]any{
			"egress_policy":     "default_deny",
			"pii_guard":         "enforced",
			"zero_secret_gate":  "enforced",
			"air_gap_enforced":  in.AirGapMode,
			"sovereign_region":  region,
			"secret_slot_refs":  secretSlots,
			"zero_static_keys":  true,
			"mutates_repo_disk": false,
		},
		Capabilities: map[string]any{
			"observation_read":     true,
			"intake_draft":         !caller.RemoteViewReadOnly && caller.Role != RoleOverseer,
			"hosted_control_plane": hostedCap,
			"admin_mutations_cli":  false,
		},
		CLISnippets: map[string]string{
			"auth_status":      "decapod auth status --format json",
			"auth_whoami":      "decapod auth whoami --format json",
			"auth_step_up":     "decapod auth step-up",
			"config_effective": "decapod config effective --format json",
		},
	}
}

func (s *Store) ExecuteMutation(ctx context.Context, domainID DomainID, in BuildInput, req MutationRequest) (MutationResponse, *PolicyError) {
	caller := normalizeCaller(in.Caller)
	in.Caller = caller

	if caller.RemoteViewReadOnly || caller.Role == RoleOverseer {
		return MutationResponse{}, &PolicyError{
			HTTPStatus:      http.StatusForbidden,
			Code:            ErrCodeControlPlaneReadOnly,
			Message:         "Control-plane mutations are strictly forbidden for Observer (overseer) principals and remote read-only views.",
			GrantsReadiness: false,
		}
	}

	meta, ok := domainCatalog[domainID]
	if !ok {
		return MutationResponse{}, &PolicyError{
			HTTPStatus:      http.StatusNotFound,
			Code:            ErrCodeUnknownDomain,
			Message:         fmt.Sprintf("Unknown control-plane domain %q.", domainID),
			GrantsReadiness: false,
		}
	}

	if found, reason := DetectPlaintextSecretInAny(map[string]any{
		"action":      req.Action,
		"repo_id":     req.RepoID,
		"environment": req.Environment,
		"reason":      req.Reason,
		"parameters":  req.Parameters,
	}); found {
		return MutationResponse{}, &PolicyError{
			HTTPStatus:      http.StatusBadRequest,
			Code:            ErrCodePlaintextSecretForbidden,
			Message:         fmt.Sprintf("Plaintext secrets, tokens, PEM keys, or credential DSNs are strictly forbidden (%s); use decapod.secret.ref.v1 references instead.", reason),
			GrantsReadiness: false,
		}
	}

	actionID := strings.TrimSpace(req.Action)
	if actionID == "" || !safeIdentifierRe.MatchString(actionID) {
		return MutationResponse{}, &PolicyError{
			HTTPStatus:      http.StatusBadRequest,
			Code:            ErrCodeUnknownAction,
			Message:         "A valid control-plane action identifier is required.",
			GrantsReadiness: false,
		}
	}

	var actionDesc *ActionDescriptor
	for i := range meta.Actions {
		if meta.Actions[i].ActionID == actionID {
			cp := meta.Actions[i]
			actionDesc = &cp
			break
		}
	}
	if actionDesc == nil {
		return MutationResponse{}, &PolicyError{
			HTTPStatus:      http.StatusBadRequest,
			Code:            ErrCodeUnknownAction,
			Message:         fmt.Sprintf("Action %q is not defined for domain %q.", actionID, domainID),
			GrantsReadiness: false,
		}
	}

	if strings.TrimSpace(req.RepoID) != "" {
		caller.RepoID = strings.TrimSpace(req.RepoID)
		in.Caller.RepoID = caller.RepoID
	}
	if strings.TrimSpace(req.Environment) != "" {
		caller.Environment = strings.ToLower(strings.TrimSpace(req.Environment))
		in.Caller.Environment = caller.Environment
	}
	paramDigest := digestParameters(req.Parameters)

	if caller.Role == RoleContributor && !actionDesc.ContributorAllowed {
		rcpt := s.appendReceipt(AuditReceipt{
			DomainID:               domainID,
			ActionID:               actionID,
			ActorPrincipal:         caller.Principal,
			ActorRole:              caller.Role,
			ActorAAL:               caller.AAL,
			OrgID:                  caller.OrgID,
			RepoID:                 caller.RepoID,
			Environment:            caller.Environment,
			Decision:               "denied",
			ErrorCode:              ErrCodeOrgAdminRequired,
			DelegationMode:         "denied",
			HostedSyncStatus:       "not_applicable",
			Summary:                fmt.Sprintf("Refused contributor attempt to invoke org_admin action %s/%s.", domainID, actionID),
			ParametersDigestSHA256: paramDigest,
		})
		return MutationResponse{}, &PolicyError{
			HTTPStatus:      http.StatusForbidden,
			Code:            ErrCodeOrgAdminRequired,
			Message:         fmt.Sprintf("Action %q in domain %q requires org_admin role.", actionID, domainID),
			GrantsReadiness: false,
			Receipt:         &rcpt,
		}
	}

	if caller.Role == RoleOrgAdmin && !caller.AAL.SatisfiesAAL2() {
		rcpt := s.appendReceipt(AuditReceipt{
			DomainID:               domainID,
			ActionID:               actionID,
			ActorPrincipal:         caller.Principal,
			ActorRole:              caller.Role,
			ActorAAL:               caller.AAL,
			OrgID:                  caller.OrgID,
			RepoID:                 caller.RepoID,
			Environment:            caller.Environment,
			Decision:               "denied",
			ErrorCode:              ErrCodeAAL2StepUpRequired,
			DelegationMode:         "denied",
			HostedSyncStatus:       "not_applicable",
			Summary:                fmt.Sprintf("Refused org_admin action %s/%s at %s (AAL2 step-up required).", domainID, actionID, caller.AAL),
			ParametersDigestSHA256: paramDigest,
		})
		return MutationResponse{}, &PolicyError{
			HTTPStatus:      http.StatusForbidden,
			Code:            ErrCodeAAL2StepUpRequired,
			Message:         "Org Admin control-plane mutations require AAL2 step-up authentication (run `decapod auth step-up`).",
			StepUpRequired:  true,
			StepUpCommand:   "decapod auth step-up",
			GrantsReadiness: false,
			Receipt:         &rcpt,
		}
	}

	if in.AirGapMode && (actionDesc.HostedOnly || IsGoldenKeyAction(actionID)) {
		rcpt := s.appendReceipt(AuditReceipt{
			DomainID:               domainID,
			ActionID:               actionID,
			ActorPrincipal:         caller.Principal,
			ActorRole:              caller.Role,
			ActorAAL:               caller.AAL,
			OrgID:                  caller.OrgID,
			RepoID:                 caller.RepoID,
			Environment:            caller.Environment,
			Decision:               "denied",
			ErrorCode:              ErrCodeUnsupportedInAirGap,
			DelegationMode:         "air_gap_blocked",
			HostedSyncStatus:       ErrCodeUnsupportedInAirGap,
			Summary:                fmt.Sprintf("Blocked remote mutation %s/%s fail-closed in Sovereign Air-Gap mode.", domainID, actionID),
			ParametersDigestSHA256: paramDigest,
		})
		return MutationResponse{}, &PolicyError{
			HTTPStatus:      http.StatusForbidden,
			Code:            ErrCodeUnsupportedInAirGap,
			Message:         "Remote control-plane mutations are blocked fail-closed in Sovereign Air-Gap mode (zero external network egress).",
			GrantsReadiness: false,
			Receipt:         &rcpt,
		}
	}

	if domainID == DomainCloudKMSPQ && IsGoldenKeyAction(actionID) {
		return s.executeGoldenKeyMutation(ctx, in, req, actionDesc, paramDigest)
	}

	delegationMode := "local_memory_only"
	hostedSyncStatus := "local_only"
	hostedUnavailable := false
	summary := fmt.Sprintf("Applied %s on %s for %s.", actionID, domainID, caller.RepoID)

	if s.hostedDelegator != nil && caller.HostedConnected {
		delSummary, err := s.hostedDelegator(ctx, domainID, caller, req)
		if err != nil {
			rcpt := s.appendReceipt(AuditReceipt{
				DomainID:               domainID,
				ActionID:               actionID,
				ActorPrincipal:         caller.Principal,
				ActorRole:              caller.Role,
				ActorAAL:               caller.AAL,
				OrgID:                  caller.OrgID,
				RepoID:                 caller.RepoID,
				Environment:            caller.Environment,
				Decision:               "denied",
				ErrorCode:              ErrCodeHostedDelegationFailed,
				DelegationMode:         "hosted_propodus_aal2",
				HostedSyncStatus:       "failed",
				Summary:                "Hosted AAL2 delegation failed.",
				ParametersDigestSHA256: paramDigest,
			})
			return MutationResponse{}, &PolicyError{
				HTTPStatus:      http.StatusBadGateway,
				Code:            ErrCodeHostedDelegationFailed,
				Message:         "Hosted control-plane AAL2 delegation failed.",
				GrantsReadiness: false,
				Receipt:         &rcpt,
			}
		}
		delegationMode = "hosted_propodus_aal2"
		hostedSyncStatus = "delegated"
		if strings.TrimSpace(delSummary) != "" {
			summary = strings.TrimSpace(delSummary)
		}
	} else {
		if actionDesc.HostedOnly || (meta.HostedOnlyLocal && !actionDesc.ContributorAllowed) {
			delegationMode = "hosted_delegation_pending"
			hostedSyncStatus = AvailabilityHostedOnlyUnavailable
			hostedUnavailable = true
			summary = fmt.Sprintf("Recorded audited local handoff for hosted-only action %s/%s (hosted sync unavailable in local_mode; .decapod/ untouched).", domainID, actionID)
		}
		if err := s.applyLocalSafeMutation(domainID, actionID, caller, in, req); err != nil {
			return MutationResponse{}, err
		}
	}

	rcpt := s.appendReceipt(AuditReceipt{
		DomainID:               domainID,
		ActionID:               actionID,
		ActorPrincipal:         caller.Principal,
		ActorRole:              caller.Role,
		ActorAAL:               caller.AAL,
		OrgID:                  caller.OrgID,
		RepoID:                 caller.RepoID,
		Environment:            caller.Environment,
		Decision:               "allowed",
		DelegationMode:         delegationMode,
		HostedSyncStatus:       hostedSyncStatus,
		Summary:                summary,
		ParametersDigestSHA256: paramDigest,
	})

	updatedProj := s.buildDomainProjection(ctx, domainID, in)
	return MutationResponse{
		SchemaVersion:           MutationResultSchemaVersion,
		Status:                  "ok",
		DomainID:                domainID,
		ActionID:                actionID,
		DelegationMode:          delegationMode,
		HostedOnlyUnavailable:   hostedUnavailable,
		HostedSyncStatus:        hostedSyncStatus,
		GrantsReadiness:         false,
		BypassesDecapodValidate: false,
		ZeroRepoWrites:          true,
		MutatesDecapodDir:       false,
		AuthorityBoundary:       AuthorityBoundary,
		Receipt:                 rcpt,
		UpdatedDomain:           updatedProj,
	}, nil
}

func (s *Store) applyLocalSafeMutation(domainID DomainID, actionID string, caller CallerContext, in BuildInput, req MutationRequest) *PolicyError {
	params := req.Parameters
	if params == nil {
		params = map[string]any{}
	}

	if domainID == DomainDeliveryPolicy && in.DeliveryPlane != nil {
		env := caller.Environment
		if rawEnv, ok := params["environment"].(string); ok && strings.TrimSpace(rawEnv) != "" {
			env = strings.ToLower(strings.TrimSpace(rawEnv))
		}
		cur := in.DeliveryPlane.GetPolicy(caller.RepoID, env).Policy
		cur.RepoID = caller.RepoID
		cur.Environment = env
		switch actionID {
		case "update_delivery_policy":
			if rawMode, ok := params["mode"].(string); ok && strings.TrimSpace(rawMode) != "" {
				dm := delivery.DeliveryMode(strings.ToLower(strings.TrimSpace(rawMode)))
				if !delivery.IsValidDeliveryMode(dm) {
					return &PolicyError{
						HTTPStatus:      http.StatusBadRequest,
						Code:            ErrCodeInvalidRequest,
						Message:         fmt.Sprintf("Invalid delivery mode %q.", rawMode),
						GrantsReadiness: false,
					}
				}
				cur.Mode = dm
			}
			if paused, ok := params["hooks_paused"].(bool); ok {
				cur.HooksPaused = paused
			}
			if rawAdapters, ok := params["allowed_adapters"].([]any); ok {
				next := make([]string, 0, len(rawAdapters))
				for _, item := range rawAdapters {
					if str, ok := item.(string); ok && strings.TrimSpace(str) != "" {
						next = append(next, strings.TrimSpace(str))
					}
				}
				cur.AllowedAdapters = next
			}
		case "toggle_kill_switch":
			active := !cur.KillSwitchActive
			if explicit, ok := params["kill_switch_active"].(bool); ok {
				active = explicit
			}
			cur.KillSwitchActive = active
			cur.KillSwitchActor = caller.Principal
			cur.KillSwitchReason = nonEmpty(req.Reason, "org_admin_control_plane_toggle")
		}
		_, _, _ = in.DeliveryPlane.SetPolicy(cur, caller.Principal)
	}

	s.mu.Lock()
	defer s.mu.Unlock()
	nowISO := s.nowFn().UTC().Format(time.RFC3339)

	switch actionID {
	case "request_jit_elevation":
		targetEnv := nonEmpty(stringParam(params, "target_environment"), caller.Environment)
		reqRole := nonEmpty(stringParam(params, "requested_role"), "operator_execute")
		ttlMin := intParam(params, "ttl_minutes", 30)
		if ttlMin < 5 {
			ttlMin = 5
		}
		if ttlMin > 240 {
			ttlMin = 240
		}
		s.jitRequests = append(s.jitRequests, map[string]any{
			"request_id":         fmt.Sprintf("jit-%d", len(s.jitRequests)+1),
			"requester":          caller.Principal,
			"target_repo":        caller.RepoID,
			"target_environment": targetEnv,
			"requested_role":     reqRole,
			"ttl_minutes":        ttlMin,
			"status":             "pending_peer_approval",
			"created_at":         nowISO,
		})
	case "create_amnion_intent_draft":
		title := nonEmpty(stringParam(params, "title"), "Control-plane intent draft")
		scope := nonEmpty(stringParam(params, "scope"), caller.RepoID)
		ticketRef := stringParam(params, "ticket_ref")
		s.intentDrafts = append(s.intentDrafts, map[string]any{
			"draft_id":        fmt.Sprintf("intent-draft-%d", len(s.intentDrafts)+1),
			"author":          caller.Principal,
			"title":           title,
			"scope":           scope,
			"ticket_ref":      ticketRef,
			"status":          "draft",
			"grants_readiness": false,
			"created_at":      nowISO,
		})
	case "revoke_own_session":
		sid := nonEmpty(stringParam(params, "session_id"), "dpop-session-current")
		s.revokedSessions[sid] = nowISO
		s.revocationEpoch++
	case "request_personal_agent_lease":
		label := nonEmpty(stringParam(params, "agent_label"), "repo-agent")
		ttlSec := intParam(params, "ttl_seconds", 900)
		if ttlSec < 60 {
			ttlSec = 60
		}
		if ttlSec > 3600 {
			ttlSec = 3600
		}
		s.personalNHILeases = append(s.personalNHILeases, map[string]any{
			"lease_id":           fmt.Sprintf("nhi-lease-%d", len(s.personalNHILeases)+1),
			"agent_label":        label,
			"delegating_human":   caller.Principal,
			"scope_repo":         nonEmpty(stringParam(params, "scope_repo"), caller.RepoID),
			"ttl_seconds":        ttlSec,
			"zero_static_keys":   true,
			"status":             "requested_short_lived",
			"created_at":         nowISO,
		})
	case "revoke_agent_lease_org":
		s.revocationEpoch++
	default:
		if s.domainOverrides[domainID] == nil {
			s.domainOverrides[domainID] = map[string]any{}
		}
		for k, v := range params {
			s.domainOverrides[domainID][k] = v
		}
		s.domainOverrides[domainID]["last_updated_at"] = nowISO
		s.domainOverrides[domainID]["last_updated_by"] = caller.Principal
		s.domainOverrides[domainID]["last_action"] = actionID
	}
	return nil
}

func (s *Store) appendReceipt(r AuditReceipt) AuditReceipt {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.appendReceiptLocked(r)
}

func (s *Store) appendReceiptLocked(r AuditReceipt) AuditReceipt {
	s.receiptSeq++
	r.SchemaVersion = ReceiptSchemaVersion
	r.Sequence = s.receiptSeq
	r.ReceiptID = fmt.Sprintf("cp-rcpt-%06d", r.Sequence)
	r.PrevReceiptSHA256 = s.lastReceiptHash
	r.RecordedAt = s.nowFn().UTC().Format(time.RFC3339Nano)
	r.GrantsReadiness = false
	r.BypassesDecapodValidate = false
	r.ZeroRepoWrites = true
	r.MutatesDecapodDir = false
	r.ReceiptSHA256 = computeReceiptSHA256(r)
	s.lastReceiptHash = r.ReceiptSHA256
	if len(s.receipts) >= s.maxReceipts {
		copy(s.receipts, s.receipts[1:])
		s.receipts[len(s.receipts)-1] = r
	} else {
		s.receipts = append(s.receipts, r)
	}
	return r
}

func computeReceiptSHA256(r AuditReceipt) string {
	r.ReceiptSHA256 = ""
	raw, _ := json.Marshal(r)
	sum := sha256.Sum256(raw)
	return hex.EncodeToString(sum[:])
}

func (s *Store) VerifyReceiptChain() bool {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if len(s.receipts) == 0 {
		return true
	}
	expectedPrev := "genesis"
	if s.receipts[0].Sequence > 1 {
		expectedPrev = s.receipts[0].PrevReceiptSHA256
	}
	for _, r := range s.receipts {
		if r.PrevReceiptSHA256 != expectedPrev {
			return false
		}
		if computeReceiptSHA256(r) != r.ReceiptSHA256 {
			return false
		}
		if r.GrantsReadiness || r.BypassesDecapodValidate || !r.ZeroRepoWrites || r.MutatesDecapodDir {
			return false
		}
		expectedPrev = r.ReceiptSHA256
	}
	return true
}

func (s *Store) ListReceipts() []AuditReceipt {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]AuditReceipt, len(s.receipts))
	copy(out, s.receipts)
	return out
}

func (s *Store) recentReceiptsLockedCopy(domainID DomainID, limit int) []AuditReceipt {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]AuditReceipt, 0)
	for i := len(s.receipts) - 1; i >= 0 && len(out) < limit; i-- {
		if domainID == "" || s.receipts[i].DomainID == domainID {
			out = append(out, s.receipts[i])
		}
	}
	return out
}

func (s *Store) auditStatusForDomain(domainID DomainID) DomainAuditStatus {
	s.mu.RLock()
	count := 0
	var last *AuditReceipt
	for i := range s.receipts {
		if s.receipts[i].DomainID == domainID {
			count++
			cp := s.receipts[i]
			last = &cp
		}
	}
	s.mu.RUnlock()
	st := DomainAuditStatus{
		ReceiptCount: count,
		ChainValid:   s.VerifyReceiptChain(),
	}
	if last != nil {
		st.LastReceiptID = last.ReceiptID
		st.LastReceiptSHA256 = last.ReceiptSHA256
		st.LastAction = last.ActionID
		st.LastActor = last.ActorPrincipal
		st.LastDecision = last.Decision
		st.LastRecordedAt = last.RecordedAt
	}
	return st
}

func (s *Store) buildDomainProjection(ctx context.Context, id DomainID, in BuildInput) DomainProjection {
	meta := domainCatalog[id]
	caller := in.Caller

	availability := AvailabilityLocalEffective
	hostedUnavailable := false
	if caller.HostedConnected || caller.Fixture {
		availability = AvailabilityAvailable
	} else if meta.HostedOnlyLocal {
		availability = AvailabilityHostedOnlyUnavailable
		hostedUnavailable = true
	}

	actions := make([]ActionDescriptor, 0, len(meta.Actions))
	if !caller.RemoteViewReadOnly && caller.Role != RoleOverseer {
		for _, a := range meta.Actions {
			if caller.Role == RoleOrgAdmin {
				actions = append(actions, a)
			} else if caller.Role == RoleContributor && a.ContributorAllowed {
				actions = append(actions, a)
			}
		}
	}

	accessLevel := "read_only"
	if !caller.RemoteViewReadOnly {
		switch caller.Role {
		case RoleOrgAdmin:
			accessLevel = "full_aal2"
		case RoleContributor:
			if len(actions) > 0 {
				accessLevel = "contributor_scoped"
			}
		}
	}

	cfg, adminRedacted := s.buildRoleFilteredDomainConfig(ctx, id, in, hostedUnavailable)

	return DomainProjection{
		DomainID:              meta.ID,
		Title:                 meta.Title,
		Category:              meta.Category,
		Description:           meta.Description,
		Availability:          availability,
		HostedOnlyUnavailable: hostedUnavailable,
		HostedSurfaces:        append([]string(nil), meta.HostedSurfaces...),
		AccessLevel:           accessLevel,
		ReadOnly:              caller.RemoteViewReadOnly || caller.Role == RoleOverseer || len(actions) == 0,
		AdminFieldsRedacted:   adminRedacted,
		SourceFree:            caller.RemoteViewReadOnly,
		EffectiveConfig:       cfg,
		Actions:               actions,
		AuditStatus:           s.auditStatusForDomain(id),
	}
}

func (s *Store) buildRoleFilteredDomainConfig(ctx context.Context, id DomainID, in BuildInput, hostedUnavailable bool) (map[string]any, bool) {
	caller := in.Caller
	isAdmin := !caller.RemoteViewReadOnly && caller.Role == RoleOrgAdmin
	isContributor := !caller.RemoteViewReadOnly && caller.Role == RoleContributor
	cfgSummary := ReadLocalDecapodConfig(in.RepoRoot)

	s.mu.RLock()
	override := cloneMap(s.domainOverrides[id])
	jitCopy := cloneSliceOfMaps(s.jitRequests)
	draftCopy := cloneSliceOfMaps(s.intentDrafts)
	nhiCopy := cloneSliceOfMaps(s.personalNHILeases)
	revokedCount := len(s.revokedSessions)
	revEpoch := s.revocationEpoch
	s.mu.RUnlock()

	switch id {
	case DomainOrgSeats:
		if isAdmin {
			cfg := map[string]any{
				"org_id":                 caller.OrgID,
				"availability":           availabilityTag(hostedUnavailable, caller.HostedConnected),
				"seat_allocation_status": availabilityTag(hostedUnavailable, caller.HostedConnected),
				"billing_portal_handoff": availabilityTag(hostedUnavailable, caller.HostedConnected),
				"renewal_window":         availabilityTag(hostedUnavailable, caller.HostedConnected),
				"caller_seat_role":       string(caller.Role),
				"aal2_required":          true,
			}
			mergeNonSecretOverrides(cfg, override)
			return cfg, false
		}

		return map[string]any{
			"org_id":           caller.OrgID,
			"caller_seat_role": string(caller.Role),
			"seat_state":       availabilityTag(hostedUnavailable, caller.HostedConnected),
			"scope_note":       "Billing, renewals, and organization seat management are restricted to Org Admin.",
		}, true

	case DomainReposEnrollment:
		repoIDs := make([]string, 0, len(in.Repositories))
		for _, r := range in.Repositories {
			if r.ID != "" {
				repoIDs = append(repoIDs, r.ID)
			}
		}
		if len(repoIDs) == 0 {
			repoIDs = append([]string(nil), caller.AllowedRepos...)
		}
		sort.Strings(repoIDs)
		cfg := map[string]any{
			"enrolled_repositories":       repoIDs,
			"enrolled_count":              len(repoIDs),
			"active_repo_id":              caller.RepoID,
			"local_config_toml_present":   cfgSummary.Present,
			"product_name":                nonEmpty(cfgSummary.ProductName, caller.RepoID),
			"base_branch":                 nonEmpty(cfgSummary.BaseBranch, "main"),
			"required_profile_id":         nonEmpty(cfgSummary.RequiredProfileID, "unobserved"),
			"proof_commands":              cfgSummary.ProofCommands,
			"github_app_verification":     availabilityTag(!caller.HostedConnected, caller.HostedConnected),
			"observation_publication":     cfgSummary.ObservationPublicationEnabled,
			"zero_direct_decapod_writes":  true,
		}
		if isAdmin {
			cfg["enrollment_management"] = availabilityTag(!caller.HostedConnected, caller.HostedConnected)
			mergeNonSecretOverrides(cfg, override)
			return cfg, false
		}
		return cfg, false

	case DomainSDLCConnectors:
		extSummary := []map[string]any{}
		configLoaded := false
		if in.SDLCHost != nil {
			st := in.SDLCHost.Status(ctx, sdlc.RepoTarget{RepoID: caller.RepoID, RepoRoot: in.RepoRoot})
			configLoaded = st.ConfigLoaded
			for _, ext := range st.Extensions {
				extSummary = append(extSummary, map[string]any{
					"id":      ext.ID,
					"runtime": string(ext.Runtime),
					"health":  string(ext.Health),
				})
			}
		}
		connectorCount := 0
		if in.ConnectorRegistry != nil {
			list := in.ConnectorRegistry.List(ctx, nil)
			connectorCount = len(list.Connectors)
		}
		cfg := map[string]any{
			"extensions_toml_loaded": configLoaded,
			"extensions":             extSummary,
			"connector_count":        connectorCount,
			"zero_secret_gate":       "enforced",
			"sdlc_relay_status":      availabilityTag(!caller.HostedConnected, caller.HostedConnected),
		}
		if isAdmin {
			cfg["webhook_slot_bindings"] = availabilityTag(!caller.HostedConnected, caller.HostedConnected)
			cfg["secret_slot_policy"] = "decapod.secret.ref.v1_only"
			mergeNonSecretOverrides(cfg, override)
			return cfg, false
		}

		return cfg, true

	case DomainCloudKMSPQ:
		providers := []map[string]any{}
		vbEnabled := false
		if !caller.RemoteViewReadOnly && in.VaultBridge != nil {
			st := in.VaultBridge.Status(ctx, false)
			vbEnabled = st.Enabled
			for _, p := range st.Providers {
				providers = append(providers, map[string]any{
					"provider":       p.Provider,
					"auth_status":    string(p.AuthStatus),
					"secrets_hidden": true,
				})
			}
		}
		gkStatus := s.GetGoldenKeyStatus(caller.OrgID, effectiveGoldenKeyRepoKey(caller))
		cfg := map[string]any{
			"vaultbridge_enabled":     vbEnabled,
			"vaultbridge_providers":   providers,
			"secret_slot_refs":        collectNonSecretSlotRefs(ctx, in),
			"zero_static_credentials": true,
			"air_gap_enforced":        in.AirGapMode,
			"pq_standards":            []string{"FIPS-203", "FIPS-204", "FIPS-205"},
			"archival_horizon_years":  30,
			"golden_key":              gkStatus,
		}
		if isAdmin {
			cfg["cloud_oidc_wif_policies"] = availabilityTag(!caller.HostedConnected, caller.HostedConnected)
			cfg["kms_byok_rotation"] = availabilityTag(!caller.HostedConnected, caller.HostedConnected)
			mergeNonSecretOverrides(cfg, override)
			return cfg, false
		}
		return cfg, true

	case DomainRepoGroups:
		groups := []map[string]any{}
		var manifest *constellation.GroupManifest
		if strings.TrimSpace(in.GroupManifestPath) != "" {
			if m, err := constellation.LoadGroupManifestFile(in.GroupManifestPath); err == nil {
				manifest = &m
			}
		} else if strings.TrimSpace(in.RepoRoot) != "" {
			if m, found, err := constellation.DiscoverRepoGroupManifest(in.RepoRoot); err == nil && found {
				manifest = &m
			}
		}
		if manifest != nil {
			for _, g := range manifest.Groups {
				groups = append(groups, map[string]any{
					"group_id":     g.ID,
					"name":         g.Name,
					"kind":         g.Kind,
					"member_count": len(g.Members),
				})
			}
		}
		cfg := map[string]any{
			"groups":                      groups,
			"group_count":                 len(groups),
			"assurance_index_mode":        "min_tier_ceiling",
			"hosted_group_sync":           availabilityTag(!caller.HostedConnected, caller.HostedConnected),
			"cross_repo_atomic_snapshots": false,
		}
		if isAdmin {
			mergeNonSecretOverrides(cfg, override)
			return cfg, false
		}
		return cfg, false

	case DomainDeliveryPolicy:
		polMode := string(delivery.ModeObserveOnly)
		killSwitch := false
		hooksPaused := false
		allowedAdapters := []string{}
		receiptCount := 0
		if in.DeliveryPlane != nil {
			pr := in.DeliveryPlane.GetPolicy(caller.RepoID, caller.Environment)
			polMode = string(pr.EffectiveMode)
			killSwitch = pr.Policy.KillSwitchActive
			hooksPaused = pr.Policy.HooksPaused
			allowedAdapters = append([]string(nil), pr.Policy.AllowedAdapters...)
			receiptCount = in.DeliveryPlane.ListReceipts(caller.RepoID).Total
		}
		cfg := map[string]any{
			"repo_id":                 caller.RepoID,
			"environment":             caller.Environment,
			"effective_mode":          polMode,
			"kill_switch_active":      killSwitch,
			"hooks_paused":            hooksPaused,
			"allowed_adapters":        allowedAdapters,
			"delivery_receipts_count": receiptCount,
			"default_fail_closed":     "observe_only",
			"grants_readiness":        false,
		}
		if isAdmin {
			cfg["can_toggle_kill_switch"] = true
			mergeNonSecretOverrides(cfg, override)
			return cfg, false
		}
		return cfg, false

	case DomainNotificationsBridge:
		cfg := map[string]any{
			"amnion_enabled":       !caller.RemoteViewReadOnly && in.AmnionEnabled,
			"ticket_bridge_status": availabilityTag(!caller.HostedConnected, caller.HostedConnected),
			"supported_bridges":    []string{"github_issues", "jira", "linear", "slack", "pagerduty"},
			"intent_drafts_count":  len(draftCopy),
		}
		if isContributor || isAdmin {
			cfg["recent_intent_drafts"] = draftCopy
		}
		if isAdmin {
			cfg["notification_webhook_routes"] = availabilityTag(!caller.HostedConnected, caller.HostedConnected)
			mergeNonSecretOverrides(cfg, override)
			return cfg, false
		}
		return cfg, true

	case DomainFinOpsCompliance:
		cfg := map[string]any{
			"supported_frameworks": []string{"SOC2", "ISO-27001", "HIPAA", "DORA", "EU-AI-Act"},
			"local_config_present": cfgSummary.Present,
			"evidence_custody":     "hash_chained_receipts",
		}
		if isAdmin {
			cfg["finops_budget_ledger"] = availabilityTag(hostedUnavailable, caller.HostedConnected)
			cfg["auditor_vault_export"] = availabilityTag(hostedUnavailable, caller.HostedConnected)
			mergeNonSecretOverrides(cfg, override)
			return cfg, false
		}

		cfg["quota_posture"] = availabilityTag(hostedUnavailable, caller.HostedConnected)
		return cfg, true

	case DomainInboundIAM:
		var localTopologyLoaded bool
		if !caller.RemoteViewReadOnly && strings.TrimSpace(in.RepoRoot) != "" {
			if _, err := identity.LoadIdentityManifest(filepath.Join(in.RepoRoot, ".decapod", "identity.topology.json")); err == nil {
				localTopologyLoaded = true
			}
		}
		cfg := map[string]any{
			"caller_principal":        caller.Principal,
			"caller_role":             string(caller.Role),
			"caller_aal":              string(caller.AAL),
			"local_topology_manifest": localTopologyLoaded,
		}
		if isAdmin {
			cfg["inbound_idps"] = availabilityTag(hostedUnavailable, caller.HostedConnected)
			cfg["scim_directory_sync"] = availabilityTag(hostedUnavailable, caller.HostedConnected)
			cfg["directory_ou_hierarchy"] = availabilityTag(hostedUnavailable, caller.HostedConnected)
			cfg["access_policy_models"] = []string{"RBAC", "ABAC", "ReBAC"}
			cfg["jit_requests"] = jitCopy
			mergeNonSecretOverrides(cfg, override)
			return cfg, false
		}
		if isContributor {
			ownJIT := make([]map[string]any, 0)
			for _, req := range jitCopy {
				if req["requester"] == caller.Principal {
					ownJIT = append(ownJIT, req)
				}
			}
			cfg["own_jit_requests"] = ownJIT
			return cfg, true
		}
		cfg["jit_requests_count"] = len(jitCopy)
		return cfg, true

	case DomainOutboundBroker:
		cfg := map[string]any{
			"zero_static_keys": true,
			"protocols":        []string{"OIDC", "SPIFFE/SVID", "X.509", "DPoP"},
			"revocation_epoch": revEpoch,
		}
		if isAdmin {
			cfg["outbound_broker_status"] = availabilityTag(hostedUnavailable, caller.HostedConnected)
			cfg["revoked_sessions_count"] = revokedCount
			cfg["delegated_nhi_leases"] = nhiCopy
			mergeNonSecretOverrides(cfg, override)
			return cfg, false
		}
		if isContributor {
			ownLeases := make([]map[string]any, 0)
			for _, l := range nhiCopy {
				if l["delegating_human"] == caller.Principal {
					ownLeases = append(ownLeases, l)
				}
			}
			cfg["own_dpop_sessions_revoked"] = revokedCount
			cfg["own_delegated_nhi_leases"] = ownLeases
			return cfg, true
		}
		cfg["delegated_nhi_count"] = len(nhiCopy)
		return cfg, true

	case DomainWarRoomMarketplace:
		wrCount := 0
		if in.WarRoomStore != nil {
			wrCount = len(in.WarRoomStore.ListSessions(warroom.ScopeFilter{
				RemoteViewReadOnly: caller.RemoteViewReadOnly,
				ViewerOrgID:        caller.OrgID,
				AllowedRepos:       caller.AllowedRepos,
			}).Sessions)
		}
		cat := marketplace.BuildCatalog(marketplace.CatalogFilter{RemoteViewReadOnly: caller.RemoteViewReadOnly})
		cfg := map[string]any{
			"warroom_active_sessions":      wrCount,
			"marketplace_catalog_count":    cat.TotalCatalogCount,
			"zero_static_secret_wizards":   true,
			"scorecards_min_tier_ceiling":  true,
			"org_entitlement_policy_state": availabilityTag(!caller.HostedConnected, caller.HostedConnected),
		}
		if isAdmin {
			mergeNonSecretOverrides(cfg, override)
			return cfg, false
		}
		return cfg, false

	case DomainTopologiesResidency:
		topoMode := "local_loopback"
		if in.AirGapMode {
			topoMode = "sovereign_air_gap"
		} else if caller.HostedConnected {
			topoMode = "hosted_saas"
		}
		region := nonEmpty(in.SovereignRegion, "local")
		cfg := map[string]any{
			"topology_mode":              topoMode,
			"air_gap_enforced":           in.AirGapMode,
			"sovereign_region":           region,
			"partner_grants_count":       len(in.PartnerGrants),
			"formal_verdict_honesty":     "strict_5_way_verdicts",
			"pq_archival_horizon_years":  30,
			"sla_maintenance_window":     availabilityTag(!caller.HostedConnected, caller.HostedConnected),
			"data_residency_enforcement": availabilityTag(!caller.HostedConnected, caller.HostedConnected),
		}
		if isAdmin {
			mergeNonSecretOverrides(cfg, override)
			return cfg, false
		}
		return cfg, false
	}

	return map[string]any{}, false
}

func collectNonSecretSlotRefs(ctx context.Context, in BuildInput) []string {
	seen := map[string]bool{}
	var out []string
	add := func(ref string) {
		r := strings.TrimSpace(ref)
		if r == "" || seen[r] {
			return
		}
		if bad, _ := ContainsPlaintextSecret(r); bad {
			return
		}
		seen[r] = true
		out = append(out, r)
	}
	if in.ConnectorRegistry != nil {
		list := in.ConnectorRegistry.List(ctx, nil)
		for _, c := range list.Connectors {
			if strings.TrimSpace(c.ID) != "" {
				add("decapod.secret.ref.v1:connector/" + c.ID)
			}
		}
	}
	if in.SDLCHost != nil {
		st := in.SDLCHost.Status(ctx, sdlc.RepoTarget{RepoID: in.Caller.RepoID, RepoRoot: in.RepoRoot})
		for _, ext := range st.Extensions {
			if strings.TrimSpace(ext.ID) != "" {
				add("decapod.secret.ref.v1:extension/" + ext.ID)
			}
		}
	}
	if len(out) == 0 {
		add("decapod.secret.ref.v1:local/zero-static-keys")
	}
	sort.Strings(out)
	return out
}

func availabilityTag(hostedUnavailable, hostedConnected bool) string {
	if hostedConnected {
		return AvailabilityAvailable
	}
	if hostedUnavailable {
		return AvailabilityHostedOnlyUnavailable
	}
	return AvailabilityLocalEffective
}

func digestParameters(params map[string]any) string {
	if len(params) == 0 {
		sum := sha256.Sum256([]byte("{}"))
		return hex.EncodeToString(sum[:])
	}
	raw, _ := json.Marshal(params)
	sum := sha256.Sum256(raw)
	return hex.EncodeToString(sum[:])
}

func cloneMap(src map[string]any) map[string]any {
	if len(src) == 0 {
		return nil
	}
	dst := make(map[string]any, len(src))
	for k, v := range src {
		dst[k] = v
	}
	return dst
}

func cloneSliceOfMaps(src []map[string]any) []map[string]any {
	out := make([]map[string]any, 0, len(src))
	for _, m := range src {
		out = append(out, cloneMap(m))
	}
	return out
}

func mergeNonSecretOverrides(dst, src map[string]any) {
	for k, v := range src {
		if _, forbidden := forbiddenSecretFieldNames[strings.ToLower(strings.TrimSpace(k))]; forbidden {
			continue
		}
		dst[k] = v
	}
}

func stringParam(m map[string]any, key string) string {
	if m == nil {
		return ""
	}
	if s, ok := m[key].(string); ok {
		return strings.TrimSpace(s)
	}
	return ""
}

func intParam(m map[string]any, key string, fallback int) int {
	if m == nil {
		return fallback
	}
	switch v := m[key].(type) {
	case float64:
		return int(v)
	case int:
		return v
	case int64:
		return int(v)
	default:
		return fallback
	}
}

func nonEmpty(a, b string) string {
	if strings.TrimSpace(a) != "" {
		return strings.TrimSpace(a)
	}
	return strings.TrimSpace(b)
}
