package delivery

import (
	"fmt"
	"net/http"
	"regexp"
	"sort"
	"strings"
	"time"

	"github.com/DecapodLabs/darkmatter/internal/sdlc"
	"github.com/DecapodLabs/darkmatter/internal/sdlc/connectors"
)

const (

	PolicySchemaVersion = "decapod.delivery.policy.v1"

	ExecutorSchemaVersion = "decapod.delivery.executor.v1"

	HookEnvelopeSchemaVersion = "decapod.delivery-hook.v1"

	ReceiptSchemaVersion = "decapod.delivery.receipt.v1"

	AuthorityBoundary = "Darkmatter delivery plane enforces Decapod tri-mode policy and commit-anchored validation proofs; delivery actions never grant or fabricate validation readiness (grants_readiness=false)."

	DefaultMaxProofAge = 24 * time.Hour

	maxProofFutureSkew = 2 * time.Minute
)

const (
	ErrCodeDeliveryExecutionDisabled     = "DELIVERY_EXECUTION_DISABLED"
	ErrCodeKillSwitchActive              = "KILL_SWITCH_ACTIVE"
	ErrCodeHooksPaused                   = "HOOKS_PAUSED"
	ErrCodeValidationProofMissing        = "VALIDATION_PROOF_MISSING"
	ErrCodeValidationProofNotReady       = "VALIDATION_PROOF_NOT_READY"
	ErrCodeValidationProofCommitMismatch = "VALIDATION_PROOF_COMMIT_MISMATCH"
	ErrCodeValidationProofExpired        = "VALIDATION_PROOF_EXPIRED"
	ErrCodeValidationProofInvalid        = "VALIDATION_PROOF_INVALID"
	ErrCodeAdapterNotFound               = "ADAPTER_NOT_FOUND"
	ErrCodeAdapterNotAllowed             = "ADAPTER_NOT_ALLOWED"
	ErrCodeOperatorUnauthorized          = "OPERATOR_UNAUTHORIZED"
	ErrCodeHookTriggerNotAllowed         = "HOOK_TRIGGER_NOT_ALLOWED"
	ErrCodeExecutionModeMismatch         = "EXECUTION_MODE_MISMATCH"
	ErrCodeInvalidRequest                = "INVALID_DELIVERY_REQUEST"
)

type DeliveryMode string

const (
	ModeObserveOnly             DeliveryMode = "observe_only"
	ModeOperatorGovernedExecute DeliveryMode = "operator_governed_execute"
	ModeAutonomousHookDelivery  DeliveryMode = "autonomous_hook_delivery"
)

func IsValidDeliveryMode(m DeliveryMode) bool {
	switch m {
	case ModeObserveOnly, ModeOperatorGovernedExecute, ModeAutonomousHookDelivery:
		return true
	default:
		return false
	}
}

type Action string

const (
	ActionObserve    Action = "observe"
	ActionPlan       Action = "plan"
	ActionExecute    Action = "execute"
	ActionRollback   Action = "abort_or_rollback"
	ActionReadback   Action = "readback"
	ActionKillSwitch Action = "kill_switch"
)

type HookTrigger string

const (
	TriggerOnVerifiedMerge            HookTrigger = "on_verified_merge"
	TriggerOnReleaseTag               HookTrigger = "on_release_tag"
	TriggerOnStageSLOGreen            HookTrigger = "on_stage_slo_green"
	TriggerOnCanaryRegressionRollback HookTrigger = "on_canary_regression_rollback"
)

func IsValidHookTrigger(t HookTrigger) bool {
	switch t {
	case TriggerOnVerifiedMerge,
		TriggerOnReleaseTag,
		TriggerOnStageSLOGreen,
		TriggerOnCanaryRegressionRollback:
		return true
	default:
		return false
	}
}

var (
	safeIdentRe = regexp.MustCompile(`^[a-zA-Z0-9._:/@-]{1,128}$`)
)

type TargetRef struct {
	RepoID      string `json:"repo_id"`
	Environment string `json:"environment"`
	CommitSHA   string `json:"commit_sha"`
	HashAlg     string `json:"hash_alg"`
	Branch      string `json:"branch,omitempty"`
	Tag         string `json:"tag,omitempty"`
	ComponentID string `json:"component_id,omitempty"`
}

func (t *TargetRef) Normalize() {
	if t == nil {
		return
	}
	t.RepoID = strings.TrimSpace(t.RepoID)
	t.Environment = strings.ToLower(strings.TrimSpace(t.Environment))
	if t.Environment == "" {
		t.Environment = "default"
	}
	t.CommitSHA = strings.ToLower(strings.TrimSpace(t.CommitSHA))
	t.HashAlg = strings.ToLower(strings.TrimSpace(t.HashAlg))
	if t.CommitSHA != "" && t.HashAlg == "" {
		t.HashAlg = sdlc.DetectHashAlg(t.CommitSHA)
	}
	t.Branch = strings.TrimSpace(t.Branch)
	t.Tag = strings.TrimSpace(t.Tag)
	t.ComponentID = strings.TrimSpace(t.ComponentID)
}

type ValidationProofReceipt struct {
	ReceiptID        string `json:"receipt_id"`
	RepoID           string `json:"repo_id"`
	CommitSHA        string `json:"commit_sha"`
	HashAlg          string `json:"hash_alg"`
	PublicationReady bool   `json:"publication_ready"`
	FailCount        int    `json:"fail_count"`
	ValidatedAt      string `json:"validated_at"`
	ExpiresAt        string `json:"expires_at,omitempty"`
	ProofDigest      string `json:"proof_digest,omitempty"`
	Source           string `json:"source,omitempty"`
}

type OperatorAuth struct {
	Principal    string `json:"principal"`
	Role         string `json:"role,omitempty"`
	Reason       string `json:"reason,omitempty"`
	DryRunDigest string `json:"dry_run_digest,omitempty"`
}

type EnvironmentPolicy struct {
	RepoID              string        `json:"repo_id"`
	Environment         string        `json:"environment"`
	Mode                DeliveryMode  `json:"mode"`
	AllowedAdapters     []string      `json:"allowed_adapters,omitempty"`
	AllowedOperators    []string      `json:"allowed_operators,omitempty"`
	AllowedRoles        []string      `json:"allowed_roles,omitempty"`
	AllowedHookTriggers []HookTrigger `json:"allowed_hook_triggers,omitempty"`
	MaxProofAgeSeconds  int           `json:"max_proof_age_seconds,omitempty"`
	RequireDryRunDigest bool          `json:"require_dry_run_digest,omitempty"`
	KillSwitchActive    bool          `json:"kill_switch_active"`
	KillSwitchReason    string        `json:"kill_switch_reason,omitempty"`
	KillSwitchActor     string        `json:"kill_switch_actor,omitempty"`
	KillSwitchAt        string        `json:"kill_switch_at,omitempty"`
	HooksPaused         bool          `json:"hooks_paused"`
	UpdatedAt           string        `json:"updated_at,omitempty"`
}

func DefaultEnvironmentPolicy(repoID, env string) EnvironmentPolicy {
	e := strings.ToLower(strings.TrimSpace(env))
	if e == "" {
		e = "default"
	}
	return EnvironmentPolicy{
		RepoID:             strings.TrimSpace(repoID),
		Environment:        e,
		Mode:               ModeObserveOnly,
		MaxProofAgeSeconds: int(DefaultMaxProofAge / time.Second),
	}
}

func (p EnvironmentPolicy) EffectiveMode() DeliveryMode {
	if p.KillSwitchActive || !IsValidDeliveryMode(p.Mode) {
		return ModeObserveOnly
	}
	return p.Mode
}

func (p EnvironmentPolicy) MaxProofAge() time.Duration {
	if p.MaxProofAgeSeconds <= 0 {
		return DefaultMaxProofAge
	}
	return time.Duration(p.MaxProofAgeSeconds) * time.Second
}

func (p EnvironmentPolicy) AllowsAdapter(adapterID string) bool {
	target := strings.ToLower(strings.TrimSpace(adapterID))
	if target == "" {
		return false
	}
	for _, a := range p.AllowedAdapters {
		if strings.ToLower(strings.TrimSpace(a)) == target {
			return true
		}
	}
	return false
}

func (p EnvironmentPolicy) AllowsOperator(op OperatorAuth) bool {
	principal := strings.TrimSpace(op.Principal)
	if principal == "" || !safeIdentRe.MatchString(principal) {
		return false
	}
	if len(p.AllowedOperators) > 0 {
		matched := false
		for _, allowed := range p.AllowedOperators {
			if strings.TrimSpace(allowed) == principal {
				matched = true
				break
			}
		}
		if !matched {
			return false
		}
	}
	if len(p.AllowedRoles) > 0 {
		role := strings.ToLower(strings.TrimSpace(op.Role))
		matched := false
		for _, allowed := range p.AllowedRoles {
			if strings.ToLower(strings.TrimSpace(allowed)) == role {
				matched = true
				break
			}
		}
		if !matched {
			return false
		}
	}
	return true
}

func (p EnvironmentPolicy) AllowsHookTrigger(trigger HookTrigger) bool {
	if !IsValidHookTrigger(trigger) {
		return false
	}
	if len(p.AllowedHookTriggers) == 0 {
		return true
	}
	for _, allowed := range p.AllowedHookTriggers {
		if allowed == trigger {
			return true
		}
	}
	return false
}

func (p *EnvironmentPolicy) Normalize() {
	if p == nil {
		return
	}
	p.RepoID = strings.TrimSpace(p.RepoID)
	p.Environment = strings.ToLower(strings.TrimSpace(p.Environment))
	if p.Environment == "" {
		p.Environment = "default"
	}
	if !IsValidDeliveryMode(p.Mode) {
		p.Mode = ModeObserveOnly
	}
	if p.MaxProofAgeSeconds <= 0 {
		p.MaxProofAgeSeconds = int(DefaultMaxProofAge / time.Second)
	}
	p.AllowedAdapters = normalizeLowerUnique(p.AllowedAdapters)
	p.AllowedOperators = normalizeUnique(p.AllowedOperators)
	p.AllowedRoles = normalizeLowerUnique(p.AllowedRoles)
	p.KillSwitchReason = connectors.ScrubString(p.KillSwitchReason)
	p.KillSwitchActor = connectors.ScrubString(p.KillSwitchActor)
}

type PolicyError struct {
	HTTPStatus int                    `json:"http_status"`
	Code       string                 `json:"code"`
	Message    string                 `json:"message"`
	Receipt    *DeliveryActionReceipt `json:"receipt,omitempty"`
}

func (e *PolicyError) Error() string {
	if e == nil {
		return ""
	}
	return fmt.Sprintf("%s: %s", e.Code, e.Message)
}

func VerifyValidationProof(proof *ValidationProofReceipt, target TargetRef, maxAge time.Duration, now time.Time) (errCode, reason string) {
	target.Normalize()
	if target.RepoID == "" {
		return ErrCodeInvalidRequest, "target repo_id is required."
	}
	targetAlg := sdlc.DetectHashAlg(target.CommitSHA)
	if targetAlg == "" {
		return ErrCodeValidationProofInvalid, "target commit_sha must be a valid 40-hex sha1 or 64-hex sha256 digest."
	}
	if target.HashAlg != "" && target.HashAlg != targetAlg {
		return ErrCodeValidationProofInvalid, fmt.Sprintf("target hash_alg %q mismatches commit_sha length (%s).", target.HashAlg, targetAlg)
	}

	if proof == nil || strings.TrimSpace(proof.ReceiptID) == "" {
		return ErrCodeValidationProofMissing, "A commit-anchored decapod validate proof receipt is required before mutating delivery."
	}
	if !proof.PublicationReady || proof.FailCount != 0 {
		return ErrCodeValidationProofNotReady, fmt.Sprintf("Validation proof receipt %q is not publication_ready (publication_ready=%t, fail_count=%d).", connectors.ScrubString(proof.ReceiptID), proof.PublicationReady, proof.FailCount)
	}

	proofRepo := strings.TrimSpace(proof.RepoID)
	proofSHA := strings.ToLower(strings.TrimSpace(proof.CommitSHA))
	proofAlg := strings.ToLower(strings.TrimSpace(proof.HashAlg))
	detectedProofAlg := sdlc.DetectHashAlg(proofSHA)
	if detectedProofAlg == "" {
		return ErrCodeValidationProofInvalid, "Validation proof commit_sha is missing or malformed."
	}
	if proofAlg == "" {
		return ErrCodeValidationProofInvalid, "Validation proof hash_alg is required."
	}
	if proofAlg != detectedProofAlg {
		return ErrCodeValidationProofInvalid, fmt.Sprintf("Validation proof hash_alg %q mismatches proof commit_sha (%s).", proofAlg, detectedProofAlg)
	}
	if proofRepo != target.RepoID || proofSHA != target.CommitSHA || proofAlg != targetAlg {
		return ErrCodeValidationProofCommitMismatch, fmt.Sprintf("Validation proof (%s@%s/%s) does not match target (%s@%s/%s).",
			connectors.ScrubString(proofRepo), proofSHA, proofAlg, connectors.ScrubString(target.RepoID), target.CommitSHA, targetAlg)
	}

	valAt, err := time.Parse(time.RFC3339, strings.TrimSpace(proof.ValidatedAt))
	if err != nil {
		return ErrCodeValidationProofInvalid, "Validation proof validated_at must be a valid RFC3339 timestamp."
	}
	nowUTC := now.UTC()
	if valAt.After(nowUTC.Add(maxProofFutureSkew)) {
		return ErrCodeValidationProofInvalid, "Validation proof validated_at is in the future."
	}
	if maxAge <= 0 {
		maxAge = DefaultMaxProofAge
	}
	if nowUTC.Sub(valAt) > maxAge {
		return ErrCodeValidationProofExpired, fmt.Sprintf("Validation proof receipt %q exceeded max proof age (%s).", connectors.ScrubString(proof.ReceiptID), maxAge)
	}
	if expStr := strings.TrimSpace(proof.ExpiresAt); expStr != "" {
		expAt, expErr := time.Parse(time.RFC3339, expStr)
		if expErr != nil {
			return ErrCodeValidationProofInvalid, "Validation proof expires_at must be a valid RFC3339 timestamp."
		}
		if !nowUTC.Before(expAt) {
			return ErrCodeValidationProofExpired, fmt.Sprintf("Validation proof receipt %q expired at %s.", connectors.ScrubString(proof.ReceiptID), expAt.UTC().Format(time.RFC3339))
		}
	}
	return "", ""
}

func policyErrorStatus(code string) int {
	switch code {
	case ErrCodeDeliveryExecutionDisabled, ErrCodeKillSwitchActive, ErrCodeHooksPaused,
		ErrCodeAdapterNotAllowed, ErrCodeOperatorUnauthorized, ErrCodeHookTriggerNotAllowed,
		ErrCodeExecutionModeMismatch:
		return http.StatusForbidden
	case ErrCodeAdapterNotFound:
		return http.StatusNotFound
	case ErrCodeValidationProofMissing, ErrCodeValidationProofNotReady,
		ErrCodeValidationProofCommitMismatch, ErrCodeValidationProofExpired,
		ErrCodeValidationProofInvalid:
		return http.StatusPreconditionFailed
	default:
		return http.StatusBadRequest
	}
}

func normalizeLowerUnique(in []string) []string {
	seen := map[string]bool{}
	var out []string
	for _, s := range in {
		clean := strings.ToLower(strings.TrimSpace(s))
		if clean != "" && !seen[clean] {
			seen[clean] = true
			out = append(out, clean)
		}
	}
	sort.Strings(out)
	return out
}

func normalizeUnique(in []string) []string {
	seen := map[string]bool{}
	var out []string
	for _, s := range in {
		clean := strings.TrimSpace(s)
		if clean != "" && !seen[clean] {
			seen[clean] = true
			out = append(out, clean)
		}
	}
	sort.Strings(out)
	return out
}
