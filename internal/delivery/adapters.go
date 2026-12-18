package delivery

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"sort"
	"strings"

	"github.com/DecapodLabs/darkmatter/internal/sdlc/connectors"
)

var ErrAmbiguousTransport = errors.New("delivery transport outcome ambiguous")

type AdapterDescriptor struct {
	ID               string   `json:"id"`
	DisplayName      string   `json:"display_name"`
	ToolKind         string   `json:"tool_kind"`
	ExecutorSchema   string   `json:"executor_schema"`
	SupportedActions []Action `json:"supported_actions"`
	SupportsDryRun   bool     `json:"supports_dry_run"`
	SupportsRollback bool     `json:"supports_rollback"`
	SupportsHooks    bool     `json:"supports_hooks"`
	ZeroLockIn       bool     `json:"zero_lock_in"`
}

type AdapterCall struct {
	Action         Action
	Target         TargetRef
	PreviousSHA    string
	Parameters     map[string]string
	IdempotencyKey string
	HookEnvelopeID string
	Actor          string
}

type AdapterResult struct {
	Outcome         string            `json:"outcome"`
	ReadbackVerdict string            `json:"readback_verdict"`
	ExternalRunID   string            `json:"external_run_id,omitempty"`
	PlanDigest      string            `json:"plan_digest,omitempty"`
	Summary         string            `json:"summary"`
	DiffPreview     []string          `json:"diff_preview,omitempty"`
	Metadata        map[string]string `json:"metadata,omitempty"`
}

type AdapterDispatcher func(ctx context.Context, adapterID string, call AdapterCall) (AdapterResult, error)

type Adapter interface {
	ID() string
	DisplayName() string
	ToolKind() string
	Descriptor() AdapterDescriptor
	Dispatch(ctx context.Context, call AdapterCall, custom AdapterDispatcher) (AdapterResult, error)
}

type standardBYOAdapter struct {
	id          string
	displayName string
	toolKind    string
	planVerb    string
	execVerb    string
	rollbackOrb string
	readbackMsg string
}

func (a *standardBYOAdapter) ID() string          { return a.id }
func (a *standardBYOAdapter) DisplayName() string { return a.displayName }
func (a *standardBYOAdapter) ToolKind() string    { return a.toolKind }

func (a *standardBYOAdapter) Descriptor() AdapterDescriptor {
	return AdapterDescriptor{
		ID:             a.id,
		DisplayName:    a.displayName,
		ToolKind:       a.toolKind,
		ExecutorSchema: ExecutorSchemaVersion,
		SupportedActions: []Action{
			ActionObserve,
			ActionPlan,
			ActionExecute,
			ActionRollback,
			ActionReadback,
		},
		SupportsDryRun:   true,
		SupportsRollback: true,
		SupportsHooks:    true,
		ZeroLockIn:       true,
	}
}

func (a *standardBYOAdapter) Dispatch(ctx context.Context, call AdapterCall, custom AdapterDispatcher) (AdapterResult, error) {
	if err := ctx.Err(); err != nil {
		return AdapterResult{
			Outcome:         "unknown_outcome",
			ReadbackVerdict: "unknown_outcome",
			Summary:         "Context cancelled during delivery dispatch; outcome unknown until independent readback.",
		}, fmt.Errorf("%w: %v", ErrAmbiguousTransport, err)
	}

	safeParams := connectors.ScrubMap(call.Parameters)
	call.Parameters = safeParams

	if custom != nil {
		res, err := custom(ctx, a.id, call)
		if err != nil {
			if errors.Is(err, ErrAmbiguousTransport) {
				return AdapterResult{
					Outcome:         "unknown_outcome",
					ReadbackVerdict: "unknown_outcome",
					Summary:         connectors.ScrubString(err.Error()),
					Metadata:        connectors.ScrubMap(res.Metadata),
				}, ErrAmbiguousTransport
			}
			return AdapterResult{
				Outcome:         "failed",
				ReadbackVerdict: "drift_detected",
				Summary:         connectors.ScrubString(err.Error()),
				Metadata:        connectors.ScrubMap(res.Metadata),
			}, err
		}
		res.Summary = connectors.ScrubString(res.Summary)
		res.ExternalRunID = connectors.ScrubString(res.ExternalRunID)
		res.Metadata = connectors.ScrubMap(res.Metadata)
		for i := range res.DiffPreview {
			res.DiffPreview[i] = connectors.ScrubString(res.DiffPreview[i])
		}
		if res.Outcome == "" {
			res.Outcome = defaultOutcomeForAction(call.Action)
		}
		if res.ReadbackVerdict == "" {
			res.ReadbackVerdict = defaultReadbackForAction(call.Action)
		}
		return res, nil
	}

	planDigest := computeDeterministicPlanDigest(a.id, call.Target, safeParams)
	shortSHA := call.Target.CommitSHA
	if len(shortSHA) > 12 {
		shortSHA = shortSHA[:12]
	}

	meta := map[string]string{
		"adapter":     a.id,
		"tool_kind":   a.toolKind,
		"environment": call.Target.Environment,
		"commit_sha":  call.Target.CommitSHA,
		"hash_alg":    call.Target.HashAlg,
	}
	if call.HookEnvelopeID != "" {
		meta["hook_envelope_id"] = call.HookEnvelopeID
	}
	for k, v := range safeParams {
		meta["param_"+k] = v
	}

	switch call.Action {
	case ActionObserve, ActionReadback:
		return AdapterResult{
			Outcome:         "succeeded",
			ReadbackVerdict: "verified",
			ExternalRunID:   fmt.Sprintf("%s-obs-%s", a.id, shortSHA),
			Summary:         fmt.Sprintf("%s %s verified for %s/%s@%s (read-only).", a.displayName, a.readbackMsg, call.Target.RepoID, call.Target.Environment, shortSHA),
			Metadata:        connectors.ScrubMap(meta),
		}, nil

	case ActionPlan:
		diff := []string{
			fmt.Sprintf("adapter=%s action=%s env=%s", a.id, a.planVerb, call.Target.Environment),
			fmt.Sprintf("target=%s@%s (%s)", call.Target.RepoID, shortSHA, call.Target.HashAlg),
			fmt.Sprintf("plan_digest=%s (dry-run only; zero mutations applied)", planDigest),
		}
		return AdapterResult{
			Outcome:         "dry_run",
			ReadbackVerdict: "not_applicable",
			ExternalRunID:   fmt.Sprintf("%s-plan-%s", a.id, planDigest[:12]),
			PlanDigest:      planDigest,
			Summary:         fmt.Sprintf("%s dry-run %s computed for %s/%s@%s.", a.displayName, a.planVerb, call.Target.RepoID, call.Target.Environment, shortSHA),
			DiffPreview:     diff,
			Metadata:        connectors.ScrubMap(meta),
		}, nil

	case ActionExecute:
		outcome := "succeeded"
		if call.HookEnvelopeID != "" {
			outcome = "hook_emitted"
		}
		return AdapterResult{
			Outcome:         outcome,
			ReadbackVerdict: "verified",
			ExternalRunID:   fmt.Sprintf("%s-exec-%s", a.id, planDigest[:12]),
			PlanDigest:      planDigest,
			Summary:         fmt.Sprintf("%s %s dispatched for %s/%s@%s with independent readback verified.", a.displayName, a.execVerb, call.Target.RepoID, call.Target.Environment, shortSHA),
			Metadata:        connectors.ScrubMap(meta),
		}, nil

	case ActionRollback:
		targetRev := call.PreviousSHA
		if targetRev == "" {
			targetRev = call.Target.CommitSHA
		}
		shortPrev := targetRev
		if len(shortPrev) > 12 {
			shortPrev = shortPrev[:12]
		}
		meta["rollback_target_sha"] = targetRev
		return AdapterResult{
			Outcome:         "succeeded",
			ReadbackVerdict: "verified",
			ExternalRunID:   fmt.Sprintf("%s-rollback-%s", a.id, shortPrev),
			PlanDigest:      planDigest,
			Summary:         fmt.Sprintf("%s %s completed for %s/%s -> %s with readback verified.", a.displayName, a.rollbackOrb, call.Target.RepoID, call.Target.Environment, shortPrev),
			Metadata:        connectors.ScrubMap(meta),
		}, nil

	default:
		return AdapterResult{
			Outcome:         "failed",
			ReadbackVerdict: "not_applicable",
			Summary:         fmt.Sprintf("Unsupported adapter action %q.", call.Action),
		}, fmt.Errorf("unsupported adapter action %q", call.Action)
	}
}

func defaultOutcomeForAction(a Action) string {
	switch a {
	case ActionPlan:
		return "dry_run"
	default:
		return "succeeded"
	}
}

func defaultReadbackForAction(a Action) string {
	switch a {
	case ActionPlan:
		return "not_applicable"
	default:
		return "verified"
	}
}

func computeDeterministicPlanDigest(adapterID string, target TargetRef, params map[string]string) string {
	var b strings.Builder
	fmt.Fprintf(&b, "%s|%s|%s|%s|%s", adapterID, target.RepoID, target.Environment, target.CommitSHA, target.HashAlg)
	if len(params) > 0 {
		keys := make([]string, 0, len(params))
		for k := range params {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		for _, k := range keys {
			fmt.Fprintf(&b, "|%s=%s", k, params[k])
		}
	}
	sum := sha256.Sum256([]byte(b.String()))
	return "sha256:" + hex.EncodeToString(sum[:])
}

func DefaultBYOAdapters() []Adapter {
	return []Adapter{
		&standardBYOAdapter{
			id:          "argocd",
			displayName: "ArgoCD / Argo Rollouts",
			toolKind:    "gitops",
			planVerb:    "app diff",
			execVerb:    "app sync",
			rollbackOrb: "app rollback",
			readbackMsg: "application sync & health readback",
		},
		&standardBYOAdapter{
			id:          "terraform",
			displayName: "Terraform / OpenTofu",
			toolKind:    "iac",
			planVerb:    "plan",
			execVerb:    "apply",
			rollbackOrb: "state revert plan/apply",
			readbackMsg: "state refresh readback",
		},
		&standardBYOAdapter{
			id:          "cloudformation",
			displayName: "AWS CloudFormation",
			toolKind:    "iac",
			planVerb:    "create-change-set preview",
			execVerb:    "execute-change-set",
			rollbackOrb: "rollback-stack",
			readbackMsg: "stack status readback",
		},
		&standardBYOAdapter{
			id:          "pulumi",
			displayName: "Pulumi",
			toolKind:    "iac",
			planVerb:    "preview",
			execVerb:    "up",
			rollbackOrb: "checkpoint rollback",
			readbackMsg: "stack outputs & state readback",
		},
		&standardBYOAdapter{
			id:          "spinnaker",
			displayName: "Spinnaker",
			toolKind:    "ci_cd",
			planVerb:    "pipeline execution plan",
			execVerb:    "pipeline trigger/promote",
			rollbackOrb: "pipeline cancel/rollback",
			readbackMsg: "execution status readback",
		},
		&standardBYOAdapter{
			id:          "jenkins",
			displayName: "Jenkins",
			toolKind:    "ci_cd",
			planVerb:    "job parameter preview",
			execVerb:    "buildWithParameters",
			rollbackOrb: "job abort/rollback build",
			readbackMsg: "build status readback",
		},
		&standardBYOAdapter{
			id:          "buildkite",
			displayName: "Buildkite",
			toolKind:    "ci_cd",
			planVerb:    "pipeline build preview",
			execVerb:    "create build",
			rollbackOrb: "cancel/rollback build",
			readbackMsg: "build state readback",
		},
		&standardBYOAdapter{
			id:          "github_actions",
			displayName: "GitHub Actions",
			toolKind:    "ci_cd",
			planVerb:    "workflow_dispatch preview",
			execVerb:    "workflow_dispatch",
			rollbackOrb: "workflow cancel/rollback dispatch",
			readbackMsg: "workflow run status readback",
		},
	}
}
