package delivery

import (
	"context"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/DecapodLabs/darkmatter/internal/sdlc"
	"github.com/DecapodLabs/darkmatter/internal/sdlc/connectors"
)

const (
	defaultMaxReceipts = 1024
	defaultMaxHooks    = 512
)

type DeliveryRequest struct {
	Target      TargetRef               `json:"target"`
	AdapterID   string                  `json:"adapter_id"`
	PreviousSHA string                  `json:"previous_sha,omitempty"`
	Parameters  map[string]string       `json:"parameters,omitempty"`
	Proof       *ValidationProofReceipt `json:"validation_proof,omitempty"`
	Operator    OperatorAuth            `json:"operator,omitempty"`
}

type HookRequest struct {
	Target      TargetRef               `json:"target"`
	AdapterID   string                  `json:"adapter_id"`
	Trigger     HookTrigger             `json:"trigger"`
	Action      Action                  `json:"action,omitempty"`
	PreviousSHA string                  `json:"previous_sha,omitempty"`
	Parameters  map[string]string       `json:"parameters,omitempty"`
	Proof       *ValidationProofReceipt `json:"validation_proof,omitempty"`
	Actor       string                  `json:"actor,omitempty"`
}

type HookEnvelope struct {
	SchemaVersion     string            `json:"schema_version"`
	EnvelopeID        string            `json:"envelope_id"`
	IdempotencyKey    string            `json:"idempotency_key"`
	Trigger           HookTrigger       `json:"trigger"`
	AdapterID         string            `json:"adapter_id"`
	Action            Action            `json:"action"`
	Target            TargetRef         `json:"target"`
	PreviousSHA       string            `json:"previous_sha,omitempty"`
	ProofReceiptID    string            `json:"proof_receipt_id"`
	ProofCommitSHA    string            `json:"proof_commit_sha"`
	Parameters        map[string]string `json:"parameters,omitempty"`
	EmittedAt         string            `json:"emitted_at"`
	GrantsReadiness   bool              `json:"grants_readiness"`
	PayloadSHA256     string            `json:"payload_sha256"`
	SignatureAlg      string            `json:"signature_alg"`
	KeyID             string            `json:"key_id"`
	SignatureHex      string            `json:"signature_hex"`
	AuthorityBoundary string            `json:"authority_boundary"`
}

type HookDispatchResult struct {
	SchemaVersion string                `json:"schema_version"`
	Deduplicated  bool                  `json:"deduplicated"`
	Envelope      HookEnvelope          `json:"envelope"`
	Receipt       DeliveryActionReceipt `json:"receipt"`
}

type DeliveryActionReceipt struct {
	SchemaVersion     string            `json:"schema_version"`
	ExecutorSchema    string            `json:"executor_schema"`
	ReceiptID         string            `json:"receipt_id"`
	Sequence          uint64            `json:"sequence"`
	PrevReceiptSHA256 string            `json:"prev_receipt_sha256"`
	ReceiptSHA256     string            `json:"receipt_sha256"`
	RepoID            string            `json:"repo_id"`
	Environment       string            `json:"environment"`
	CommitSHA         string            `json:"commit_sha,omitempty"`
	HashAlg           string            `json:"hash_alg,omitempty"`
	Branch            string            `json:"branch,omitempty"`
	Tag               string            `json:"tag,omitempty"`
	AdapterID         string            `json:"adapter_id,omitempty"`
	Action            Action            `json:"action"`
	EffectiveMode     DeliveryMode      `json:"effective_mode"`
	Decision          string            `json:"decision"`
	Outcome           string            `json:"outcome"`
	ErrorCode         string            `json:"error_code,omitempty"`
	ReadbackVerdict   string            `json:"readback_verdict"`
	ExternalRunID     string            `json:"external_run_id,omitempty"`
	PlanDigest        string            `json:"plan_digest,omitempty"`
	ProofReceiptID    string            `json:"proof_receipt_id,omitempty"`
	ProofCommitSHA    string            `json:"proof_commit_sha,omitempty"`
	HookEnvelopeID    string            `json:"hook_envelope_id,omitempty"`
	Actor             string            `json:"actor,omitempty"`
	Summary           string            `json:"summary"`
	DiffPreview       []string          `json:"diff_preview,omitempty"`
	Metadata          map[string]string `json:"metadata,omitempty"`
	GrantsReadiness   bool              `json:"grants_readiness"`
	AuthorityBoundary string            `json:"authority_boundary"`
	RecordedAt        string            `json:"recorded_at"`
}

type PolicyResponse struct {
	SchemaVersion     string            `json:"schema_version"`
	EffectiveMode     DeliveryMode      `json:"effective_mode"`
	MutationsAllowed  bool              `json:"mutations_allowed"`
	HooksAllowed      bool              `json:"hooks_allowed"`
	GrantsReadiness   bool              `json:"grants_readiness"`
	AuthorityBoundary string            `json:"authority_boundary"`
	Policy            EnvironmentPolicy `json:"policy"`
}

type AdapterListResponse struct {
	SchemaVersion     string              `json:"schema_version"`
	ExecutorSchema    string              `json:"executor_schema"`
	GrantsReadiness   bool                `json:"grants_readiness"`
	AuthorityBoundary string              `json:"authority_boundary"`
	Total             int                 `json:"total"`
	Adapters          []AdapterDescriptor `json:"adapters"`
}

type HookListResponse struct {
	SchemaVersion     string         `json:"schema_version"`
	GrantsReadiness   bool           `json:"grants_readiness"`
	AuthorityBoundary string         `json:"authority_boundary"`
	Total             int            `json:"total"`
	Hooks             []HookEnvelope `json:"hooks"`
}

type ReceiptListResponse struct {
	SchemaVersion     string                  `json:"schema_version"`
	GrantsReadiness   bool                    `json:"grants_readiness"`
	AuthorityBoundary string                  `json:"authority_boundary"`
	ChainValid        bool                    `json:"chain_valid"`
	Total             int                     `json:"total"`
	Receipts          []DeliveryActionReceipt `json:"receipts"`
}

type PlaneOptions struct {
	Policies    []EnvironmentPolicy
	Dispatcher  AdapterDispatcher
	SigningKey  []byte
	KeyID       string
	MaxReceipts int
	MaxHooks    int
	Now         func() time.Time
}

type policyKey struct {
	repoID string
	env    string
}

type Plane struct {
	mu          sync.RWMutex
	policies    map[policyKey]EnvironmentPolicy
	adapters    map[string]Adapter
	dispatcher  AdapterDispatcher
	signingKey  []byte
	keyID       string
	maxReceipts int
	maxHooks    int
	nowFn       func() time.Time

	receiptSeq uint64
	lastHash   string
	receipts   []DeliveryActionReceipt

	hooksByKey map[string]HookDispatchResult
	hooksOrder []string
}

func NewPlane(opts PlaneOptions) *Plane {
	nowFn := opts.Now
	if nowFn == nil {
		nowFn = time.Now
	}
	maxReceipts := opts.MaxReceipts
	if maxReceipts <= 0 {
		maxReceipts = defaultMaxReceipts
	}
	maxHooks := opts.MaxHooks
	if maxHooks <= 0 {
		maxHooks = defaultMaxHooks
	}
	key := append([]byte(nil), opts.SigningKey...)
	if len(key) < 16 {
		key = make([]byte, 32)
		_, _ = rand.Read(key)
	}
	keyID := strings.TrimSpace(opts.KeyID)
	if keyID == "" {
		sum := sha256.Sum256(key)
		keyID = "dm-hook-key-" + hex.EncodeToString(sum[:6])
	}

	adapters := make(map[string]Adapter, 8)
	for _, a := range DefaultBYOAdapters() {
		adapters[a.ID()] = a
	}

	p := &Plane{
		policies:    make(map[policyKey]EnvironmentPolicy),
		adapters:    adapters,
		dispatcher:  opts.Dispatcher,
		signingKey:  key,
		keyID:       keyID,
		maxReceipts: maxReceipts,
		maxHooks:    maxHooks,
		nowFn:       nowFn,
		lastHash:    "genesis",
		hooksByKey:  make(map[string]HookDispatchResult),
	}

	for _, pol := range opts.Policies {
		pol.Normalize()
		if pol.RepoID != "" {
			p.policies[policyKey{repoID: pol.RepoID, env: pol.Environment}] = pol
		}
	}
	return p
}

func (p *Plane) policyForLocked(repoID, env string) EnvironmentPolicy {
	r := strings.TrimSpace(repoID)
	e := strings.ToLower(strings.TrimSpace(env))
	if e == "" {
		e = "default"
	}
	if pol, ok := p.policies[policyKey{repoID: r, env: e}]; ok {
		return pol
	}
	if e != "default" {
		if pol, ok := p.policies[policyKey{repoID: r, env: "default"}]; ok {
			pol.Environment = e
			return pol
		}
	}
	return DefaultEnvironmentPolicy(r, e)
}

func buildPolicyResponse(pol EnvironmentPolicy) PolicyResponse {
	eff := pol.EffectiveMode()
	return PolicyResponse{
		SchemaVersion:     PolicySchemaVersion,
		EffectiveMode:     eff,
		MutationsAllowed:  eff == ModeOperatorGovernedExecute,
		HooksAllowed:      eff == ModeAutonomousHookDelivery && !pol.HooksPaused,
		GrantsReadiness:   false,
		AuthorityBoundary: AuthorityBoundary,
		Policy:            pol,
	}
}

func (p *Plane) GetPolicy(repoID, env string) PolicyResponse {
	p.mu.RLock()
	pol := p.policyForLocked(repoID, env)
	p.mu.RUnlock()
	return buildPolicyResponse(pol)
}

func (p *Plane) SetPolicy(pol EnvironmentPolicy, actor string) (PolicyResponse, DeliveryActionReceipt, error) {
	if strings.TrimSpace(pol.RepoID) == "" {
		return PolicyResponse{}, DeliveryActionReceipt{}, errors.New("policy repo_id is required")
	}
	if !IsValidDeliveryMode(pol.Mode) {
		return PolicyResponse{}, DeliveryActionReceipt{}, fmt.Errorf("invalid delivery mode %q", pol.Mode)
	}
	pol.Normalize()
	pol.UpdatedAt = p.nowFn().UTC().Format(time.RFC3339)

	p.mu.Lock()
	defer p.mu.Unlock()
	p.policies[policyKey{repoID: pol.RepoID, env: pol.Environment}] = pol
	rec := p.appendReceiptLocked(DeliveryActionReceipt{
		RepoID:          pol.RepoID,
		Environment:     pol.Environment,
		Action:          ActionKillSwitch,
		EffectiveMode:   pol.EffectiveMode(),
		Decision:        "allowed",
		Outcome:         "succeeded",
		ReadbackVerdict: "verified",
		Actor:           connectors.ScrubString(actor),
		Summary:         fmt.Sprintf("Delivery policy updated for %s/%s: mode=%s kill_switch=%t hooks_paused=%t.", pol.RepoID, pol.Environment, pol.EffectiveMode(), pol.KillSwitchActive, pol.HooksPaused),
	})
	return buildPolicyResponse(pol), rec, nil
}

func (p *Plane) EngageKillSwitch(repoID, env, actor, reason string) (PolicyResponse, DeliveryActionReceipt) {
	nowStr := p.nowFn().UTC().Format(time.RFC3339)
	p.mu.Lock()
	defer p.mu.Unlock()
	pol := p.policyForLocked(repoID, env)
	pol.KillSwitchActive = true
	pol.HooksPaused = true
	pol.KillSwitchActor = connectors.ScrubString(actor)
	pol.KillSwitchReason = connectors.ScrubString(reason)
	pol.KillSwitchAt = nowStr
	pol.UpdatedAt = nowStr
	p.policies[policyKey{repoID: pol.RepoID, env: pol.Environment}] = pol

	rec := p.appendReceiptLocked(DeliveryActionReceipt{
		RepoID:          pol.RepoID,
		Environment:     pol.Environment,
		Action:          ActionKillSwitch,
		EffectiveMode:   ModeObserveOnly,
		Decision:        "allowed",
		Outcome:         "succeeded",
		ReadbackVerdict: "verified",
		Actor:           pol.KillSwitchActor,
		Summary:         fmt.Sprintf("Emergency kill-switch engaged for %s/%s (frozen to observe_only): %s", pol.RepoID, pol.Environment, pol.KillSwitchReason),
	})
	return buildPolicyResponse(pol), rec
}

func (p *Plane) PauseHooks(repoID, env, actor, reason string, paused bool) (PolicyResponse, DeliveryActionReceipt) {
	nowStr := p.nowFn().UTC().Format(time.RFC3339)
	p.mu.Lock()
	defer p.mu.Unlock()
	pol := p.policyForLocked(repoID, env)
	pol.HooksPaused = paused
	pol.UpdatedAt = nowStr
	p.policies[policyKey{repoID: pol.RepoID, env: pol.Environment}] = pol

	rec := p.appendReceiptLocked(DeliveryActionReceipt{
		RepoID:          pol.RepoID,
		Environment:     pol.Environment,
		Action:          ActionKillSwitch,
		EffectiveMode:   pol.EffectiveMode(),
		Decision:        "allowed",
		Outcome:         "succeeded",
		ReadbackVerdict: "verified",
		Actor:           connectors.ScrubString(actor),
		Summary:         fmt.Sprintf("Autonomous hooks paused=%t for %s/%s: %s", paused, pol.RepoID, pol.Environment, connectors.ScrubString(reason)),
	})
	return buildPolicyResponse(pol), rec
}

func (p *Plane) ListAdapters() AdapterListResponse {
	p.mu.RLock()
	ids := make([]string, 0, len(p.adapters))
	for id := range p.adapters {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	out := make([]AdapterDescriptor, 0, len(ids))
	for _, id := range ids {
		out = append(out, p.adapters[id].Descriptor())
	}
	p.mu.RUnlock()

	return AdapterListResponse{
		SchemaVersion:     PolicySchemaVersion,
		ExecutorSchema:    ExecutorSchemaVersion,
		GrantsReadiness:   false,
		AuthorityBoundary: AuthorityBoundary,
		Total:             len(out),
		Adapters:          out,
	}
}

func (p *Plane) Preview(ctx context.Context, req DeliveryRequest) (DeliveryActionReceipt, *PolicyError) {
	req.Target.Normalize()
	if req.Target.RepoID == "" {
		return DeliveryActionReceipt{}, &PolicyError{HTTPStatus: http.StatusBadRequest, Code: ErrCodeInvalidRequest, Message: "target.repo_id is required."}
	}
	if sdlc.DetectHashAlg(req.Target.CommitSHA) == "" {
		return DeliveryActionReceipt{}, &PolicyError{HTTPStatus: http.StatusBadRequest, Code: ErrCodeInvalidRequest, Message: "target.commit_sha must be a valid 40-hex sha1 or 64-hex sha256 commit SHA."}
	}
	adapterID := strings.ToLower(strings.TrimSpace(req.AdapterID))
	p.mu.RLock()
	adapter, ok := p.adapters[adapterID]
	pol := p.policyForLocked(req.Target.RepoID, req.Target.Environment)
	disp := p.dispatcher
	p.mu.RUnlock()
	if !ok {
		return DeliveryActionReceipt{}, &PolicyError{HTTPStatus: http.StatusNotFound, Code: ErrCodeAdapterNotFound, Message: fmt.Sprintf("Delivery adapter %q is not registered.", adapterID)}
	}

	res, err := adapter.Dispatch(ctx, AdapterCall{
		Action:     ActionPlan,
		Target:     req.Target,
		Parameters: req.Parameters,
		Actor:      req.Operator.Principal,
	}, disp)
	decision := "allowed"
	if errors.Is(err, ErrAmbiguousTransport) {
		decision = "unknown_outcome"
	}

	p.mu.Lock()
	rec := p.appendReceiptLocked(DeliveryActionReceipt{
		RepoID:          req.Target.RepoID,
		Environment:     req.Target.Environment,
		CommitSHA:       req.Target.CommitSHA,
		HashAlg:         req.Target.HashAlg,
		Branch:          req.Target.Branch,
		Tag:             req.Target.Tag,
		AdapterID:       adapter.ID(),
		Action:          ActionPlan,
		EffectiveMode:   pol.EffectiveMode(),
		Decision:        decision,
		Outcome:         res.Outcome,
		ReadbackVerdict: res.ReadbackVerdict,
		ExternalRunID:   res.ExternalRunID,
		PlanDigest:      res.PlanDigest,
		Actor:           connectors.ScrubString(req.Operator.Principal),
		Summary:         res.Summary,
		DiffPreview:     res.DiffPreview,
		Metadata:        res.Metadata,
	})
	p.mu.Unlock()
	return rec, nil
}

func (p *Plane) Execute(ctx context.Context, req DeliveryRequest) (DeliveryActionReceipt, *PolicyError) {
	return p.runMutatingOperatorAction(ctx, ActionExecute, req)
}

func (p *Plane) Rollback(ctx context.Context, req DeliveryRequest) (DeliveryActionReceipt, *PolicyError) {
	return p.runMutatingOperatorAction(ctx, ActionRollback, req)
}

func (p *Plane) runMutatingOperatorAction(ctx context.Context, action Action, req DeliveryRequest) (DeliveryActionReceipt, *PolicyError) {
	req.Target.Normalize()
	adapterID := strings.ToLower(strings.TrimSpace(req.AdapterID))
	p.mu.RLock()
	pol := p.policyForLocked(req.Target.RepoID, req.Target.Environment)
	adapter, adapterExists := p.adapters[adapterID]
	disp := p.dispatcher
	p.mu.RUnlock()

	effMode := pol.EffectiveMode()

	deny := func(code, msg string) (DeliveryActionReceipt, *PolicyError) {
		p.mu.Lock()
		rec := p.appendReceiptLocked(DeliveryActionReceipt{
			RepoID:          req.Target.RepoID,
			Environment:     req.Target.Environment,
			CommitSHA:       req.Target.CommitSHA,
			HashAlg:         req.Target.HashAlg,
			Branch:          req.Target.Branch,
			Tag:             req.Target.Tag,
			AdapterID:       adapterID,
			Action:          action,
			EffectiveMode:   effMode,
			Decision:        "denied",
			Outcome:         "denied",
			ErrorCode:       code,
			ReadbackVerdict: "not_applicable",
			Actor:           connectors.ScrubString(req.Operator.Principal),
			Summary:         msg,
			Metadata: map[string]string{
				"kill_switch_active": fmt.Sprintf("%t", pol.KillSwitchActive),
			},
		})
		p.mu.Unlock()
		return rec, &PolicyError{
			HTTPStatus: policyErrorStatus(code),
			Code:       code,
			Message:    msg,
			Receipt:    &rec,
		}
	}

	if effMode == ModeObserveOnly {
		msg := fmt.Sprintf("Mutating delivery action %q is disabled for %s/%s (effective mode: observe_only).", action, req.Target.RepoID, req.Target.Environment)
		if pol.KillSwitchActive {
			msg = fmt.Sprintf("Mutating delivery action %q blocked by emergency kill-switch for %s/%s (frozen to observe_only).", action, req.Target.RepoID, req.Target.Environment)
		}
		return deny(ErrCodeDeliveryExecutionDisabled, msg)
	}
	if effMode != ModeOperatorGovernedExecute {
		return deny(ErrCodeExecutionModeMismatch, fmt.Sprintf("Direct %q requires operator_governed_execute mode (current mode: %s; use /api/delivery/v1/hooks for autonomous_hook_delivery).", action, effMode))
	}

	if !adapterExists {
		return deny(ErrCodeAdapterNotFound, fmt.Sprintf("Delivery adapter %q is not registered.", adapterID))
	}
	if !pol.AllowsAdapter(adapter.ID()) {
		return deny(ErrCodeAdapterNotAllowed, fmt.Sprintf("Delivery adapter %q is not allowlisted for %s/%s.", adapter.ID(), req.Target.RepoID, req.Target.Environment))
	}

	if !pol.AllowsOperator(req.Operator) {
		return deny(ErrCodeOperatorUnauthorized, fmt.Sprintf("Operator %q (role=%q) is not authorized by delivery policy for %s/%s.", connectors.ScrubString(req.Operator.Principal), connectors.ScrubString(req.Operator.Role), req.Target.RepoID, req.Target.Environment))
	}

	if proofCode, proofMsg := VerifyValidationProof(req.Proof, req.Target, pol.MaxProofAge(), p.nowFn()); proofCode != "" {
		return deny(proofCode, proofMsg)
	}

	if pol.RequireDryRunDigest && action == ActionExecute {
		expectedDigest := computeDeterministicPlanDigest(adapter.ID(), req.Target, connectors.ScrubMap(req.Parameters))
		if strings.TrimSpace(req.Operator.DryRunDigest) != expectedDigest {
			return deny(ErrCodeInvalidRequest, "Policy requires a matching dry_run_digest from /api/delivery/v1/preview before execute.")
		}
	}

	res, err := adapter.Dispatch(ctx, AdapterCall{
		Action:      action,
		Target:      req.Target,
		PreviousSHA: strings.ToLower(strings.TrimSpace(req.PreviousSHA)),
		Parameters:  req.Parameters,
		Actor:       req.Operator.Principal,
	}, disp)

	decision := "allowed"
	if errors.Is(err, ErrAmbiguousTransport) {
		decision = "unknown_outcome"
	}

	p.mu.Lock()
	rec := p.appendReceiptLocked(DeliveryActionReceipt{
		RepoID:          req.Target.RepoID,
		Environment:     req.Target.Environment,
		CommitSHA:       req.Target.CommitSHA,
		HashAlg:         req.Target.HashAlg,
		Branch:          req.Target.Branch,
		Tag:             req.Target.Tag,
		AdapterID:       adapter.ID(),
		Action:          action,
		EffectiveMode:   effMode,
		Decision:        decision,
		Outcome:         res.Outcome,
		ReadbackVerdict: res.ReadbackVerdict,
		ExternalRunID:   res.ExternalRunID,
		PlanDigest:      res.PlanDigest,
		ProofReceiptID:  connectors.ScrubString(req.Proof.ReceiptID),
		ProofCommitSHA:  strings.ToLower(strings.TrimSpace(req.Proof.CommitSHA)),
		Actor:           connectors.ScrubString(req.Operator.Principal),
		Summary:         res.Summary,
		DiffPreview:     res.DiffPreview,
		Metadata:        res.Metadata,
	})
	p.mu.Unlock()
	return rec, nil
}

func (p *Plane) EmitHook(ctx context.Context, req HookRequest) (HookDispatchResult, *PolicyError) {
	req.Target.Normalize()
	adapterID := strings.ToLower(strings.TrimSpace(req.AdapterID))
	action := req.Action
	if action == "" {
		if req.Trigger == TriggerOnCanaryRegressionRollback {
			action = ActionRollback
		} else {
			action = ActionExecute
		}
	}
	if action != ActionExecute && action != ActionRollback {
		return HookDispatchResult{}, &PolicyError{HTTPStatus: http.StatusBadRequest, Code: ErrCodeInvalidRequest, Message: "Hook action must be execute or abort_or_rollback."}
	}

	p.mu.RLock()
	pol := p.policyForLocked(req.Target.RepoID, req.Target.Environment)
	adapter, adapterExists := p.adapters[adapterID]
	disp := p.dispatcher
	p.mu.RUnlock()

	effMode := pol.EffectiveMode()
	actor := nonEmptyStr(req.Actor, "decapod-lifecycle-hook")

	deny := func(code, msg string) (HookDispatchResult, *PolicyError) {
		p.mu.Lock()
		rec := p.appendReceiptLocked(DeliveryActionReceipt{
			RepoID:          req.Target.RepoID,
			Environment:     req.Target.Environment,
			CommitSHA:       req.Target.CommitSHA,
			HashAlg:         req.Target.HashAlg,
			Branch:          req.Target.Branch,
			Tag:             req.Target.Tag,
			AdapterID:       adapterID,
			Action:          action,
			EffectiveMode:   effMode,
			Decision:        "denied",
			Outcome:         "denied",
			ErrorCode:       code,
			ReadbackVerdict: "not_applicable",
			Actor:           connectors.ScrubString(actor),
			Summary:         msg,
		})
		p.mu.Unlock()
		return HookDispatchResult{}, &PolicyError{
			HTTPStatus: policyErrorStatus(code),
			Code:       code,
			Message:    msg,
			Receipt:    &rec,
		}
	}

	if effMode == ModeObserveOnly {
		return deny(ErrCodeDeliveryExecutionDisabled, fmt.Sprintf("Autonomous delivery hooks are disabled for %s/%s (effective mode: observe_only).", req.Target.RepoID, req.Target.Environment))
	}
	if effMode != ModeAutonomousHookDelivery {
		return deny(ErrCodeExecutionModeMismatch, fmt.Sprintf("Hook dispatch requires autonomous_hook_delivery mode (current mode: %s).", effMode))
	}
	if pol.HooksPaused {
		return deny(ErrCodeHooksPaused, fmt.Sprintf("Autonomous delivery hooks are paused for %s/%s.", req.Target.RepoID, req.Target.Environment))
	}
	if !pol.AllowsHookTrigger(req.Trigger) {
		return deny(ErrCodeHookTriggerNotAllowed, fmt.Sprintf("Hook trigger %q is not permitted for %s/%s.", req.Trigger, req.Target.RepoID, req.Target.Environment))
	}
	if !adapterExists {
		return deny(ErrCodeAdapterNotFound, fmt.Sprintf("Delivery adapter %q is not registered.", adapterID))
	}
	if !pol.AllowsAdapter(adapter.ID()) {
		return deny(ErrCodeAdapterNotAllowed, fmt.Sprintf("Delivery adapter %q is not allowlisted for %s/%s.", adapter.ID(), req.Target.RepoID, req.Target.Environment))
	}
	if proofCode, proofMsg := VerifyValidationProof(req.Proof, req.Target, pol.MaxProofAge(), p.nowFn()); proofCode != "" {
		return deny(proofCode, proofMsg)
	}

	idempKey := computeHookIdempotencyKey(req.Target, adapter.ID(), req.Trigger, action, req.PreviousSHA)

	p.mu.RLock()
	if existing, found := p.hooksByKey[idempKey]; found {
		p.mu.RUnlock()
		existing.Deduplicated = true
		existing.Receipt.Decision = "deduplicated"
		return existing, nil
	}
	p.mu.RUnlock()

	env := HookEnvelope{
		SchemaVersion:     HookEnvelopeSchemaVersion,
		EnvelopeID:        "hook_" + idempKey[:20],
		IdempotencyKey:    idempKey,
		Trigger:           req.Trigger,
		AdapterID:         adapter.ID(),
		Action:            action,
		Target:            req.Target,
		PreviousSHA:       strings.ToLower(strings.TrimSpace(req.PreviousSHA)),
		ProofReceiptID:    connectors.ScrubString(req.Proof.ReceiptID),
		ProofCommitSHA:    strings.ToLower(strings.TrimSpace(req.Proof.CommitSHA)),
		Parameters:        connectors.ScrubMap(req.Parameters),
		EmittedAt:         p.nowFn().UTC().Format(time.RFC3339),
		GrantsReadiness:   false,
		SignatureAlg:      "HMAC-SHA256",
		KeyID:             p.keyID,
		AuthorityBoundary: AuthorityBoundary,
	}
	p.signHookEnvelope(&env)

	res, err := adapter.Dispatch(ctx, AdapterCall{
		Action:         action,
		Target:         req.Target,
		PreviousSHA:    env.PreviousSHA,
		Parameters:     env.Parameters,
		IdempotencyKey: idempKey,
		HookEnvelopeID: env.EnvelopeID,
		Actor:          actor,
	}, disp)

	decision := "allowed"
	if errors.Is(err, ErrAmbiguousTransport) {
		decision = "unknown_outcome"
	}

	p.mu.Lock()

	if existing, found := p.hooksByKey[idempKey]; found {
		p.mu.Unlock()
		existing.Deduplicated = true
		existing.Receipt.Decision = "deduplicated"
		return existing, nil
	}

	rec := p.appendReceiptLocked(DeliveryActionReceipt{
		RepoID:          req.Target.RepoID,
		Environment:     req.Target.Environment,
		CommitSHA:       req.Target.CommitSHA,
		HashAlg:         req.Target.HashAlg,
		Branch:          req.Target.Branch,
		Tag:             req.Target.Tag,
		AdapterID:       adapter.ID(),
		Action:          action,
		EffectiveMode:   effMode,
		Decision:        decision,
		Outcome:         res.Outcome,
		ReadbackVerdict: res.ReadbackVerdict,
		ExternalRunID:   res.ExternalRunID,
		PlanDigest:      res.PlanDigest,
		ProofReceiptID:  env.ProofReceiptID,
		ProofCommitSHA:  env.ProofCommitSHA,
		HookEnvelopeID:  env.EnvelopeID,
		Actor:           connectors.ScrubString(actor),
		Summary:         res.Summary,
		Metadata:        res.Metadata,
	})
	out := HookDispatchResult{
		SchemaVersion: HookEnvelopeSchemaVersion,
		Deduplicated:  false,
		Envelope:      env,
		Receipt:       rec,
	}
	if len(p.hooksOrder) >= p.maxHooks {
		evict := p.hooksOrder[0]
		p.hooksOrder = p.hooksOrder[1:]
		delete(p.hooksByKey, evict)
	}
	p.hooksOrder = append(p.hooksOrder, idempKey)
	p.hooksByKey[idempKey] = out
	p.mu.Unlock()

	return out, nil
}

func (p *Plane) VerifyHookSignature(env HookEnvelope) bool {
	if p == nil || env.SchemaVersion != HookEnvelopeSchemaVersion || env.SignatureAlg != "HMAC-SHA256" {
		return false
	}
	payloadHash, expectedSig := p.computeHookDigestAndSig(env)
	if payloadHash != env.PayloadSHA256 {
		return false
	}
	got, err := hex.DecodeString(env.SignatureHex)
	if err != nil {
		return false
	}
	want, err := hex.DecodeString(expectedSig)
	if err != nil {
		return false
	}
	return hmac.Equal(got, want)
}

func (p *Plane) signHookEnvelope(env *HookEnvelope) {
	payloadHash, sigHex := p.computeHookDigestAndSig(*env)
	env.PayloadSHA256 = payloadHash
	env.SignatureHex = sigHex
}

func (p *Plane) computeHookDigestAndSig(env HookEnvelope) (payloadSHA256 string, sigHex string) {
	canonical := struct {
		SchemaVersion  string            `json:"schema_version"`
		EnvelopeID     string            `json:"envelope_id"`
		IdempotencyKey string            `json:"idempotency_key"`
		Trigger        HookTrigger       `json:"trigger"`
		AdapterID      string            `json:"adapter_id"`
		Action         Action            `json:"action"`
		Target         TargetRef         `json:"target"`
		PreviousSHA    string            `json:"previous_sha,omitempty"`
		ProofReceiptID string            `json:"proof_receipt_id"`
		ProofCommitSHA string            `json:"proof_commit_sha"`
		Parameters     map[string]string `json:"parameters,omitempty"`
		EmittedAt      string            `json:"emitted_at"`
		KeyID          string            `json:"key_id"`
	}{
		SchemaVersion:  env.SchemaVersion,
		EnvelopeID:     env.EnvelopeID,
		IdempotencyKey: env.IdempotencyKey,
		Trigger:        env.Trigger,
		AdapterID:      env.AdapterID,
		Action:         env.Action,
		Target:         env.Target,
		PreviousSHA:    env.PreviousSHA,
		ProofReceiptID: env.ProofReceiptID,
		ProofCommitSHA: env.ProofCommitSHA,
		Parameters:     env.Parameters,
		EmittedAt:      env.EmittedAt,
		KeyID:          env.KeyID,
	}
	raw, _ := json.Marshal(canonical)
	sum := sha256.Sum256(raw)
	payloadSHA256 = "sha256:" + hex.EncodeToString(sum[:])

	mac := hmac.New(sha256.New, p.signingKey)
	_, _ = mac.Write(raw)
	sigHex = hex.EncodeToString(mac.Sum(nil))
	return payloadSHA256, sigHex
}

func computeHookIdempotencyKey(target TargetRef, adapterID string, trigger HookTrigger, action Action, previousSHA string) string {
	raw := fmt.Sprintf("%s|%s|%s|%s|%s|%s|%s|%s",
		HookEnvelopeSchemaVersion,
		target.RepoID,
		target.Environment,
		adapterID,
		trigger,
		action,
		target.CommitSHA,
		strings.ToLower(strings.TrimSpace(previousSHA)),
	)
	sum := sha256.Sum256([]byte(raw))
	return hex.EncodeToString(sum[:])
}

func (p *Plane) ListHooks(repoID string) HookListResponse {
	filter := strings.TrimSpace(repoID)
	p.mu.RLock()
	out := make([]HookEnvelope, 0, len(p.hooksOrder))
	for _, key := range p.hooksOrder {
		if item, ok := p.hooksByKey[key]; ok {
			if filter == "" || item.Envelope.Target.RepoID == filter {
				out = append(out, item.Envelope)
			}
		}
	}
	p.mu.RUnlock()

	return HookListResponse{
		SchemaVersion:     HookEnvelopeSchemaVersion,
		GrantsReadiness:   false,
		AuthorityBoundary: AuthorityBoundary,
		Total:             len(out),
		Hooks:             out,
	}
}

func (p *Plane) ListReceipts(repoID string) ReceiptListResponse {
	filter := strings.TrimSpace(repoID)
	p.mu.RLock()
	chainValid := verifyChainLocked(p.receipts)
	out := make([]DeliveryActionReceipt, 0, len(p.receipts))
	for _, r := range p.receipts {
		if filter == "" || r.RepoID == filter {
			out = append(out, r)
		}
	}
	p.mu.RUnlock()

	return ReceiptListResponse{
		SchemaVersion:     ReceiptSchemaVersion,
		GrantsReadiness:   false,
		AuthorityBoundary: AuthorityBoundary,
		ChainValid:        chainValid,
		Total:             len(out),
		Receipts:          out,
	}
}

func (p *Plane) VerifyReceiptChain() bool {
	p.mu.RLock()
	defer p.mu.RUnlock()
	return verifyChainLocked(p.receipts)
}

func (p *Plane) appendReceiptLocked(rec DeliveryActionReceipt) DeliveryActionReceipt {
	p.receiptSeq++
	rec.SchemaVersion = ReceiptSchemaVersion
	rec.ExecutorSchema = ExecutorSchemaVersion
	rec.Sequence = p.receiptSeq
	rec.PrevReceiptSHA256 = p.lastHash
	rec.GrantsReadiness = false
	rec.AuthorityBoundary = AuthorityBoundary
	rec.RecordedAt = p.nowFn().UTC().Format(time.RFC3339)
	rec.Summary = connectors.ScrubString(rec.Summary)
	rec.Metadata = connectors.ScrubMap(rec.Metadata)
	rec.ReceiptSHA256 = computeReceiptHash(rec)
	rec.ReceiptID = fmt.Sprintf("dlv_%06d_%s", rec.Sequence, rec.ReceiptSHA256[:12])
	p.lastHash = rec.ReceiptSHA256

	if len(p.receipts) >= p.maxReceipts {
		copy(p.receipts, p.receipts[1:])
		p.receipts[len(p.receipts)-1] = rec
	} else {
		p.receipts = append(p.receipts, rec)
	}
	return rec
}

func computeReceiptHash(rec DeliveryActionReceipt) string {
	canonical := struct {
		Sequence          uint64            `json:"sequence"`
		PrevReceiptSHA256 string            `json:"prev_receipt_sha256"`
		RepoID            string            `json:"repo_id"`
		Environment       string            `json:"environment"`
		CommitSHA         string            `json:"commit_sha,omitempty"`
		HashAlg           string            `json:"hash_alg,omitempty"`
		AdapterID         string            `json:"adapter_id,omitempty"`
		Action            Action            `json:"action"`
		EffectiveMode     DeliveryMode      `json:"effective_mode"`
		Decision          string            `json:"decision"`
		Outcome           string            `json:"outcome"`
		ErrorCode         string            `json:"error_code,omitempty"`
		ReadbackVerdict   string            `json:"readback_verdict"`
		ProofReceiptID    string            `json:"proof_receipt_id,omitempty"`
		HookEnvelopeID    string            `json:"hook_envelope_id,omitempty"`
		Actor             string            `json:"actor,omitempty"`
		Summary           string            `json:"summary"`
		RecordedAt        string            `json:"recorded_at"`
	}{
		Sequence:          rec.Sequence,
		PrevReceiptSHA256: rec.PrevReceiptSHA256,
		RepoID:            rec.RepoID,
		Environment:       rec.Environment,
		CommitSHA:         rec.CommitSHA,
		HashAlg:           rec.HashAlg,
		AdapterID:         rec.AdapterID,
		Action:            rec.Action,
		EffectiveMode:     rec.EffectiveMode,
		Decision:          rec.Decision,
		Outcome:           rec.Outcome,
		ErrorCode:         rec.ErrorCode,
		ReadbackVerdict:   rec.ReadbackVerdict,
		ProofReceiptID:    rec.ProofReceiptID,
		HookEnvelopeID:    rec.HookEnvelopeID,
		Actor:             rec.Actor,
		Summary:           rec.Summary,
		RecordedAt:        rec.RecordedAt,
	}
	raw, _ := json.Marshal(canonical)
	sum := sha256.Sum256(raw)
	return hex.EncodeToString(sum[:])
}

func verifyChainLocked(receipts []DeliveryActionReceipt) bool {
	for i, r := range receipts {
		if r.GrantsReadiness {
			return false
		}
		if computeReceiptHash(r) != r.ReceiptSHA256 {
			return false
		}
		if i > 0 && r.PrevReceiptSHA256 != receipts[i-1].ReceiptSHA256 {
			return false
		}
	}
	return true
}

func nonEmptyStr(a, b string) string {
	if t := strings.TrimSpace(a); t != "" {
		return t
	}
	return strings.TrimSpace(b)
}
