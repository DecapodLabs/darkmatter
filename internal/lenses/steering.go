package lenses

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/DecapodLabs/darkmatter/internal/delivery"
	"github.com/DecapodLabs/darkmatter/internal/sdlc"
	"github.com/DecapodLabs/darkmatter/internal/snapshot"
)

const (

	SteeringOverviewSchemaVersion = "darkmatter.delivery_steering.v1"

	FleetInitiativeSchemaVersion = "darkmatter.fleet_initiative_draft.v1"

	CompliancePackSchemaVersion = "decapod.compliance_pack.v1"

	SteeringAuthorityBoundary = "Darkmatter delivery steering is strictly read-only (SelectionIsContextOnly=true, MutatingActionExecuted=false, grants_readiness=false, bypasses_decapod_validate=false). Every remediation routes through fresh governed intent -> Amnion/Pincher -> Decapod action.admit -> execute_confined -> reconcile."
)

type ComplianceVerdict string

const (
	VerdictSatisfied     ComplianceVerdict = "Satisfied"
	VerdictPartial       ComplianceVerdict = "Partial"
	VerdictUnsatisfied   ComplianceVerdict = "Unsatisfied"
	VerdictUnobserved    ComplianceVerdict = "Unobserved"
	VerdictNotApplicable ComplianceVerdict = "NotApplicable"
)

func IsValidComplianceVerdict(v ComplianceVerdict) bool {
	switch v {
	case VerdictSatisfied, VerdictPartial, VerdictUnsatisfied, VerdictUnobserved, VerdictNotApplicable:
		return true
	default:
		return false
	}
}

type SteeringInput struct {
	RepoID             string
	RepoRoot           string
	Environment        string
	FrameworkFilter    string
	Anchor             sdlc.Anchor
	Snapshot           *snapshot.Snapshot
	SDLCObs            *sdlc.AggregatedObservation
	SecurityLens       *SecurityLensResponse
	DeliveryPlane      *delivery.Plane
	AuthorizedRepos    []string
	AmnionEnabled      bool
	RemoteViewReadOnly bool
	Fixture            bool
	Now                func() time.Time
}

type InterventionCandidate struct {
	InterventionID          string                `json:"intervention_id"`
	Kind                    string                `json:"kind"`
	Title                   string                `json:"title"`
	Environment             string                `json:"environment"`
	DeliveryPolicyMode      delivery.DeliveryMode `json:"delivery_policy_mode"`
	KillSwitchActive        bool                  `json:"kill_switch_active"`
	HooksPaused             bool                  `json:"hooks_paused"`
	CandidateSHA            string                `json:"candidate_sha,omitempty"`
	LastVerifiedSHA         string                `json:"last_verified_sha,omitempty"`
	AffectedRepos           []string              `json:"affected_repos"`
	AffectedComponents      []string              `json:"affected_components"`
	CounterfactualSummary   string                `json:"counterfactual_summary"`
	ContinueObservingOption string                `json:"continue_observing_option"`
	RoutedVia               string                `json:"routed_via"`
	GrantsReadiness         bool                  `json:"grants_readiness"`
	BypassesDecapodValidate bool                  `json:"bypasses_decapod_validate"`
	SelectionIsContextOnly  bool                  `json:"selection_is_context_only"`
	MutatingActionExecuted  bool                  `json:"mutating_action_executed"`
}

type InterventionPreviewPanel struct {
	EffectiveMode           delivery.DeliveryMode   `json:"effective_mode"`
	MutationsAllowed        bool                    `json:"mutations_allowed"`
	HooksAllowed            bool                    `json:"hooks_allowed"`
	KillSwitchActive        bool                    `json:"kill_switch_active"`
	HooksPaused             bool                    `json:"hooks_paused"`
	AdapterCount            int                     `json:"adapter_count"`
	ReceiptChainValid       bool                    `json:"receipt_chain_valid"`
	ReceiptsTotal           int                     `json:"receipts_total"`
	GrantsReadiness         bool                    `json:"grants_readiness"`
	BypassesDecapodValidate bool                    `json:"bypasses_decapod_validate"`
	SelectionIsContextOnly  bool                    `json:"selection_is_context_only"`
	MutatingActionExecuted  bool                    `json:"mutating_action_executed"`
	Candidates              []InterventionCandidate `json:"candidates"`
}

type EvidenceAnchoredTodoDraft struct {
	DraftID         string   `json:"draft_id"`
	FindingKind     string   `json:"finding_kind"`
	Title           string   `json:"title"`
	Priority        string   `json:"priority"`
	Scope           string   `json:"scope"`
	Ref             string   `json:"ref"`
	Tags            []string `json:"tags"`
	RepoID          string   `json:"repo_id"`
	CommitSHA       string   `json:"commit_sha,omitempty"`
	HandoffPrompt   string   `json:"handoff_prompt"`
	ZeroTranscript  bool     `json:"zero_transcript"`
	CanQueueLocal   bool     `json:"can_queue_local"`
}

type FleetInitiativeDraft struct {
	SchemaVersion          string                      `json:"schema_version"`
	InitiativeID           string                      `json:"initiative_id"`
	Title                  string                      `json:"title"`
	TargetRepos            []string                    `json:"target_repos"`
	TodoDrafts             []EvidenceAnchoredTodoDraft `json:"todo_drafts"`
	ZeroTranscript         bool                        `json:"zero_transcript"`
	CanDispatchLocal       bool                        `json:"can_dispatch_local"`
	OverseerReadOnlyNotice string                      `json:"overseer_read_only_notice"`
	MutatingActionExecuted bool                        `json:"mutating_action_executed"`
}

type MerkleProofStep struct {
	Position    string `json:"position"`
	SiblingHash string `json:"sibling_hash"`
}

type ComplianceControlRow struct {
	ControlID       string            `json:"control_id"`
	Framework       string            `json:"framework"`
	Title           string            `json:"title"`
	Verdict         ComplianceVerdict `json:"verdict"`
	EvidenceRefs    []string          `json:"evidence_refs"`
	GapSummary      string            `json:"gap_summary,omitempty"`
	GapTodoRef      string            `json:"gap_todo_ref,omitempty"`
	MerkleLeafHash  string            `json:"merkle_leaf_sha256"`
	MerkleProofPath []MerkleProofStep `json:"merkle_proof_path"`
}

type ComplianceVerdictCounts struct {
	Satisfied     int `json:"satisfied"`
	Partial       int `json:"partial"`
	Unsatisfied   int `json:"unsatisfied"`
	Unobserved    int `json:"unobserved"`
	NotApplicable int `json:"not_applicable"`
	Total         int `json:"total"`
}

type ComplianceAuditorRoom struct {
	PackSchema         string                  `json:"pack_schema"`
	MerkleRootSHA256   string                  `json:"merkle_root_sha256"`
	PackDigestSHA256   string                  `json:"pack_digest_sha256"`
	OfflineVerifiable  bool                    `json:"offline_verifiable"`
	LeafCount          int                     `json:"leaf_count"`
	Frameworks         []string                `json:"frameworks"`
	VerdictCounts      ComplianceVerdictCounts `json:"verdict_counts"`
	Controls           []ComplianceControlRow  `json:"controls"`
	Anchor             sdlc.Anchor             `json:"anchor"`
	GrantsReadiness    bool                    `json:"grants_readiness"`
}

type ExecutivePerspective struct {
	ZeroSourceCodeClutter     bool        `json:"zero_source_code_clutter"`
	ZeroEmployeeSurveillance  bool        `json:"zero_employee_surveillance"`
	GrantsReadiness           bool        `json:"grants_readiness"`
	VerifiedOutcomes          *int        `json:"verified_outcomes"`
	TotalTrackedOutcomes      *int        `json:"total_tracked_outcomes"`
	ActiveProdRiskCount       int         `json:"active_prod_risk_count"`
	DriftCount                int         `json:"drift_count"`
	BlindSpotCount            int         `json:"blind_spot_count"`
	ComplianceSatisfiedCount  int         `json:"compliance_satisfied_count"`
	ComplianceTotalCount      int         `json:"compliance_total_count"`
	PQCBOMReadyCount          *int        `json:"pq_cbom_ready_count"`
	PQCBOMTotalCount          *int        `json:"pq_cbom_total_count"`
	UnitEconomicsStatus       string      `json:"unit_economics_status"`
	Headline                  string      `json:"headline"`
	Anchor                    sdlc.Anchor `json:"anchor"`
}

type SteeringOverviewResponse struct {
	SchemaVersion           string                   `json:"schema_version"`
	GeneratedAt             string                   `json:"generated_at"`
	ReadOnly                bool                     `json:"read_only"`
	SelectionIsContextOnly  bool                     `json:"selection_is_context_only"`
	MutatingActionExecuted  bool                     `json:"mutating_action_executed"`
	GrantsReadiness         bool                     `json:"grants_readiness"`
	BypassesDecapodValidate bool                     `json:"bypasses_decapod_validate"`
	RemoteViewReadOnly      bool                     `json:"remote_view_read_only"`
	AuthorityBoundary       string                   `json:"authority_boundary"`
	Repository              string                   `json:"repository"`
	Anchor                  sdlc.Anchor              `json:"anchor"`
	InterventionPreview     InterventionPreviewPanel `json:"intervention_preview"`
	AmnionLoop              FleetInitiativeDraft     `json:"amnion_loop"`
	ComplianceRoom          ComplianceAuditorRoom    `json:"compliance_room"`
	ExecutivePerspective    ExecutivePerspective     `json:"executive_perspective"`
	ComputeMs               float64                  `json:"compute_ms"`
}

func BuildSteeringOverview(ctx context.Context, in SteeringInput) SteeringOverviewResponse {
	started := time.Now()
	nowFn := in.Now
	if nowFn == nil {
		nowFn = time.Now
	}
	nowISO := nowFn().UTC().Format(time.RFC3339)
	anchor := normalizeAnchor(in.Anchor, in.RepoID)
	env := strings.ToLower(strings.TrimSpace(in.Environment))
	if env == "" {
		env = "prod"
	}

	if in.Fixture {
		return buildFixtureSteeringOverview(in, env, nowISO, started)
	}

	_ = ctx

	effMode := delivery.ModeObserveOnly
	mutAllowed, hooksAllowed, killSwitch, hooksPaused := false, false, false, false
	adapterCount, receiptsTotal := 0, 0
	chainValid := true
	if in.DeliveryPlane != nil {
		pol := in.DeliveryPlane.GetPolicy(anchor.RepoID, env)
		effMode = pol.EffectiveMode
		mutAllowed = !in.RemoteViewReadOnly && pol.MutationsAllowed
		hooksAllowed = !in.RemoteViewReadOnly && pol.HooksAllowed
		killSwitch = pol.Policy.KillSwitchActive
		hooksPaused = pol.Policy.HooksPaused
		adapterCount = in.DeliveryPlane.ListAdapters().Total
		rcpts := in.DeliveryPlane.ListReceipts(anchor.RepoID)
		chainValid = rcpts.ChainValid
		receiptsTotal = rcpts.Total
	}

	lastVerifiedSHA := findLastVerifiedSHA(in.Snapshot, in.SDLCObs)
	candidates := buildInterventionCandidates(anchor, env, effMode, killSwitch, hooksPaused, lastVerifiedSHA, in.SDLCObs, in.SecurityLens)
	previewPanel := InterventionPreviewPanel{
		EffectiveMode:           effMode,
		MutationsAllowed:        mutAllowed,
		HooksAllowed:            hooksAllowed,
		KillSwitchActive:        killSwitch,
		HooksPaused:             hooksPaused,
		AdapterCount:            adapterCount,
		ReceiptChainValid:       chainValid,
		ReceiptsTotal:           receiptsTotal,
		GrantsReadiness:         false,
		BypassesDecapodValidate: false,
		SelectionIsContextOnly:  true,
		MutatingActionExecuted:  false,
		Candidates:              candidates,
	}

	complianceRoom := buildComplianceAuditorRoom(anchor, in.Snapshot, in.SDLCObs, in.SecurityLens, chainValid, strings.TrimSpace(in.FrameworkFilter))

	canLocalQueue := !in.RemoteViewReadOnly && in.AmnionEnabled
	targetRepos := sortedUnique(in.AuthorizedRepos)
	if len(targetRepos) == 0 && anchor.RepoID != "" {
		targetRepos = []string{anchor.RepoID}
	}
	drafts := buildEvidenceAnchoredTodoDrafts(anchor, in.SDLCObs, in.SecurityLens, complianceRoom, canLocalQueue)
	amnionLoop := FleetInitiativeDraft{
		SchemaVersion:          FleetInitiativeSchemaVersion,
		InitiativeID:           "init_" + sha256Hex(anchor.RepoID, anchor.CommitSHA, fmt.Sprintf("%d", len(drafts)))[:16],
		Title:                  fmt.Sprintf("Governed Remediation Loop (%s @ %s)", nonEmpty(anchor.RepoID, "repo"), shortSHA(anchor.CommitSHA)),
		TargetRepos:            targetRepos,
		TodoDrafts:             drafts,
		ZeroTranscript:         true,
		CanDispatchLocal:       canLocalQueue,
		OverseerReadOnlyNotice: "Strictly read-only preview for remote viewers and Overseers; local queueing routes exclusively via loopback Amnion -> Decapod todo.",
		MutatingActionExecuted: false,
	}

	execView := buildExecutivePerspective(anchor, in.Snapshot, in.SDLCObs, in.SecurityLens, complianceRoom)

	return SteeringOverviewResponse{
		SchemaVersion:           SteeringOverviewSchemaVersion,
		GeneratedAt:             nowISO,
		ReadOnly:                true,
		SelectionIsContextOnly:  true,
		MutatingActionExecuted:  false,
		GrantsReadiness:         false,
		BypassesDecapodValidate: false,
		RemoteViewReadOnly:      in.RemoteViewReadOnly,
		AuthorityBoundary:       SteeringAuthorityBoundary,
		Repository:              nonEmpty(anchor.RepoID, in.RepoID),
		Anchor:                  anchor,
		InterventionPreview:     previewPanel,
		AmnionLoop:              amnionLoop,
		ComplianceRoom:          complianceRoom,
		ExecutivePerspective:    execView,
		ComputeMs:               float64(time.Since(started).Microseconds()) / 1000.0,
	}
}

func findLastVerifiedSHA(snap *snapshot.Snapshot, obs *sdlc.AggregatedObservation) string {
	if snap != nil {
		for _, p := range snap.Proofs {
			if p.IsCurrentVerified() && p.CandidateSHA != "" {
				return p.CandidateSHA
			}
		}
	}
	if obs != nil {
		for _, r := range obs.CIRuns {
			if r.Status == "passed" && r.CandidateSHA != "" {
				return r.CandidateSHA
			}
		}
	}
	return ""
}

func buildInterventionCandidates(
	anchor sdlc.Anchor,
	env string,
	effMode delivery.DeliveryMode,
	killSwitch, hooksPaused bool,
	lastVerifiedSHA string,
	obs *sdlc.AggregatedObservation,
	sec *SecurityLensResponse,
) []InterventionCandidate {
	const routeChain = "fresh_governed_intent -> amnion/pincher -> decapod action.admit -> execute_confined -> reconcile"
	out := make([]InterventionCandidate, 0, 4)

	if obs != nil {
		for _, rt := range obs.RuntimeDeployments {
			if rt.State == "degraded" || (rt.CommitSHA != "" && anchor.CommitSHA != "" && !strings.EqualFold(rt.CommitSHA, anchor.CommitSHA)) {
				out = append(out, InterventionCandidate{
					InterventionID:          "intv:runtime:" + rt.ID,
					Kind:                    "rollback_canary",
					Title:                   fmt.Sprintf("Inspect or roll back %s (%s)", rt.Name, nonEmpty(rt.Namespace, env)),
					Environment:             nonEmpty(rt.Namespace, env),
					DeliveryPolicyMode:      effMode,
					KillSwitchActive:        killSwitch,
					HooksPaused:             hooksPaused,
					CandidateSHA:            nonEmpty(rt.CommitSHA, anchor.CommitSHA),
					LastVerifiedSHA:         lastVerifiedSHA,
					AffectedRepos:           []string{anchor.RepoID},
					AffectedComponents:      sortedUnique([]string{rt.ComponentID}),
					CounterfactualSummary:   fmt.Sprintf("Deployment %s is %s (running %s vs HEAD %s); rollback preview targets last verified commit %s.", rt.Name, rt.State, shortSHA(rt.CommitSHA), shortSHA(anchor.CommitSHA), shortSHA(lastVerifiedSHA)),
					ContinueObservingOption: "Continue Observing: keep policy in " + string(effMode) + " and gather additional telemetry with zero mutation.",
					RoutedVia:               routeChain,
					GrantsReadiness:         false,
					BypassesDecapodValidate: false,
					SelectionIsContextOnly:  true,
					MutatingActionExecuted:  false,
				})
			}
		}
	}

	if sec != nil {
		for _, b := range sec.SecretTopology.Bindings {
			if b.ScopePosture == "over_scoped" || b.ScopePosture == "missing_in_target" || b.RotationState == "overdue" || b.RotationState == "expiring_soon" {
				out = append(out, InterventionCandidate{
					InterventionID:          "intv:secret:" + b.BindingID,
					Kind:                    "rotate_secret_slot",
					Title:                   fmt.Sprintf("Governed remediation for secret slot %s (%s)", b.SlotName, b.ScopePosture),
					Environment:             env,
					DeliveryPolicyMode:      effMode,
					KillSwitchActive:        killSwitch,
					HooksPaused:             hooksPaused,
					CandidateSHA:            anchor.CommitSHA,
					LastVerifiedSHA:         lastVerifiedSHA,
					AffectedRepos:           []string{anchor.RepoID},
					AffectedComponents:      sortedUnique([]string{b.ComponentID}),
					CounterfactualSummary:   fmt.Sprintf("Secret slot %s impacts %d principal/workload bindings (metadata only; zero secret values read).", b.SlotName, b.BlastRadiusCount),
					ContinueObservingOption: "Continue Observing: monitor slot rotation metadata without altering vault state.",
					RoutedVia:               routeChain,
					GrantsReadiness:         false,
					BypassesDecapodValidate: false,
					SelectionIsContextOnly:  true,
					MutatingActionExecuted:  false,
				})
			}
		}
	}

	out = append(out, InterventionCandidate{
		InterventionID:          "intv:continue_observing",
		Kind:                    "continue_observing",
		Title:                   "Continue Observing (Zero Mutation)",
		Environment:             env,
		DeliveryPolicyMode:      effMode,
		KillSwitchActive:        killSwitch,
		HooksPaused:             hooksPaused,
		CandidateSHA:            anchor.CommitSHA,
		LastVerifiedSHA:         lastVerifiedSHA,
		AffectedRepos:           []string{anchor.RepoID},
		AffectedComponents:      []string{},
		CounterfactualSummary:   "No mutation executed; maintain strictly read-only observation while awaiting fresh governed intent and exact-head Decapod validation.",
		ContinueObservingOption: "Active baseline: zero state changes.",
		RoutedVia:               routeChain,
		GrantsReadiness:         false,
		BypassesDecapodValidate: false,
		SelectionIsContextOnly:  true,
		MutatingActionExecuted:  false,
	})
	return out
}

func buildComplianceAuditorRoom(
	anchor sdlc.Anchor,
	snap *snapshot.Snapshot,
	obs *sdlc.AggregatedObservation,
	sec *SecurityLensResponse,
	receiptChainValid bool,
	frameworkFilter string,
) ComplianceAuditorRoom {
	hasExactProof := false
	hasAnyProof := false
	if snap != nil {
		hasAnyProof = snap.Summary.ProofsApplicableCount > 0 || len(snap.Proofs) > 0
		hasExactProof = snap.Summary.ProofsCurrentVerifiedCount > 0 && snap.Summary.ProofsFailedCount == 0 && snap.Summary.ProofsContradictoryCount == 0
	}
	if !hasExactProof && obs != nil && obs.Summary.ExactHeadReceipts > 0 {
		hasExactProof = true
		hasAnyProof = true
	}

	changeControlVerdict := VerdictUnobserved
	changeControlEvidence := []string{}
	changeControlGap := "No exact-head Decapod validation receipt observed."
	if hasExactProof {
		changeControlVerdict = VerdictSatisfied
		changeControlEvidence = append(changeControlEvidence, "exact_head_proof:"+shortSHA(anchor.CommitSHA))
		changeControlGap = ""
	} else if hasAnyProof {
		changeControlVerdict = VerdictPartial
		changeControlEvidence = append(changeControlEvidence, "historical_or_partial_proof:"+shortSHA(anchor.CommitSHA))
		changeControlGap = "Only stale or partial validation proofs observed behind HEAD."
	}

	cryptoVerdict := VerdictUnobserved
	cryptoEvidence := []string{}
	cryptoGap := "No CBOM cryptographic inventory observed."
	if sec != nil && sec.CBOMFrontier.Status == "observed" {
		cryptoEvidence = append(cryptoEvidence, "cbom_schema:"+sec.CBOMFrontier.SchemaVersion)
		weak := 0
		if sec.CBOMFrontier.Summary.WeakDeprecatedCount != nil {
			weak = *sec.CBOMFrontier.Summary.WeakDeprecatedCount
		}
		classical := 0
		if sec.CBOMFrontier.Summary.ClassicalHNDLRiskCount != nil {
			classical = *sec.CBOMFrontier.Summary.ClassicalHNDLRiskCount
		}
		if weak > 0 {
			cryptoVerdict = VerdictUnsatisfied
			cryptoGap = fmt.Sprintf("%d weak/deprecated cryptographic findings require remediation.", weak)
		} else if classical > 0 {
			cryptoVerdict = VerdictPartial
			cryptoGap = fmt.Sprintf("%d classical asymmetric primitives remain on HNDL migration path to FIPS 203/204/205.", classical)
		} else {
			cryptoVerdict = VerdictSatisfied
			cryptoGap = ""
		}
	}

	dataPrivacyVerdict := VerdictNotApplicable
	dataPrivacyEvidence := []string{"zero_row_data_sampled:true"}
	dataPrivacyGap := ""
	if sec != nil && sec.DataLineage.TotalSchemas > 0 {
		dataPrivacyEvidence = append(dataPrivacyEvidence, fmt.Sprintf("schemas_observed:%d", sec.DataLineage.TotalSchemas))
		if sec.DataLineage.RLSMissingCount > 0 || sec.DataLineage.BreakingMigrations > 0 {
			dataPrivacyVerdict = VerdictUnsatisfied
			dataPrivacyGap = fmt.Sprintf("Detected %d schema(s) missing RLS and %d breaking migration(s).", sec.DataLineage.RLSMissingCount, sec.DataLineage.BreakingMigrations)
		} else {
			dataPrivacyVerdict = VerdictSatisfied
		}
	}

	doraVerdict := VerdictPartial
	doraEvidence := []string{fmt.Sprintf("delivery_receipt_chain_valid:%t", receiptChainValid)}
	doraGap := "Continuous DR/Chaos drill freshness remains unobserved."
	if !receiptChainValid {
		doraVerdict = VerdictUnsatisfied
		doraGap = "Delivery audit receipt chain integrity check failed."
	} else if obs != nil && len(obs.RuntimeDeployments) > 0 && hasExactProof {
		doraVerdict = VerdictPartial
	} else if obs == nil {
		doraVerdict = VerdictUnobserved
		doraGap = "No operational resilience or runtime deployment telemetry observed."
	}

	euAIVerdict := VerdictSatisfied
	euAIEvidence := []string{"silent_model_routing:false", "auto_promotion_enabled:false", "selection_is_context_only:true"}
	euAIGap := ""
	if !hasExactProof {
		euAIVerdict = VerdictPartial
		euAIGap = "Human/policy oversight boundaries active, but exact-head verification receipt is pending."
	}

	rawControls := []ComplianceControlRow{
		{
			ControlID:    "SOC2-CC8.1",
			Framework:    "SOC2",
			Title:        "Authorized, Commit-Anchored Change Verification",
			Verdict:      changeControlVerdict,
			EvidenceRefs: changeControlEvidence,
			GapSummary:   changeControlGap,
			GapTodoRef:   "compliance:SOC2-CC8.1",
		},
		{
			ControlID:    "ISO27001-A.8.24",
			Framework:    "ISO-27001",
			Title:        "Cryptographic Inventory & Post-Quantum Migration Hygiene",
			Verdict:      cryptoVerdict,
			EvidenceRefs: cryptoEvidence,
			GapSummary:   cryptoGap,
			GapTodoRef:   "compliance:ISO27001-A.8.24",
		},
		{
			ControlID:    "HIPAA-164.312(a)",
			Framework:    "HIPAA",
			Title:        "Data Schema Access Control, RLS & PII Boundary Isolation",
			Verdict:      dataPrivacyVerdict,
			EvidenceRefs: dataPrivacyEvidence,
			GapSummary:   dataPrivacyGap,
			GapTodoRef:   "compliance:HIPAA-164.312(a)",
		},
		{
			ControlID:    "DORA-ART.11",
			Framework:    "DORA",
			Title:        "Operational Resilience, Delivery Audit Chain & DR Readiness",
			Verdict:      doraVerdict,
			EvidenceRefs: doraEvidence,
			GapSummary:   doraGap,
			GapTodoRef:   "compliance:DORA-ART.11",
		},
		{
			ControlID:    "EU-AI-ACT-ART.14",
			Framework:    "EU-AI-Act",
			Title:        "Human Oversight, Bounded Autonomous Steering & Zero Silent Routing",
			Verdict:      euAIVerdict,
			EvidenceRefs: euAIEvidence,
			GapSummary:   euAIGap,
			GapTodoRef:   "compliance:EU-AI-ACT-ART.14",
		},
	}

	controls := make([]ComplianceControlRow, 0, len(rawControls))
	for _, c := range rawControls {
		if frameworkFilter != "" && !strings.EqualFold(c.Framework, frameworkFilter) {
			continue
		}
		controls = append(controls, c)
	}
	if len(controls) == 0 {
		controls = rawControls
	}

	return sealComplianceMerklePack(anchor, controls)
}

func ComputeComplianceLeafHash(anchor sdlc.Anchor, c ComplianceControlRow) string {
	return sha256Hex(
		"leaf:"+CompliancePackSchemaVersion,
		anchor.RepoID,
		anchor.CommitSHA,
		anchor.HashAlg,
		c.ControlID,
		c.Framework,
		string(c.Verdict),
		strings.Join(sortedUnique(c.EvidenceRefs), ","),
	)
}

func merkleHashPair(leftHex, rightHex string) string {
	h := sha256.New()
	_, _ = h.Write([]byte("node:"))
	_, _ = h.Write([]byte(leftHex))
	_, _ = h.Write([]byte(":"))
	_, _ = h.Write([]byte(rightHex))
	return hex.EncodeToString(h.Sum(nil))
}

func sealComplianceMerklePack(anchor sdlc.Anchor, controls []ComplianceControlRow) ComplianceAuditorRoom {
	sort.Slice(controls, func(i, j int) bool { return controls[i].ControlID < controls[j].ControlID })
	leaves := make([]string, len(controls))
	counts := ComplianceVerdictCounts{Total: len(controls)}
	fwSet := map[string]bool{}
	for i := range controls {
		leaves[i] = ComputeComplianceLeafHash(anchor, controls[i])
		controls[i].MerkleLeafHash = leaves[i]
		fwSet[controls[i].Framework] = true
		switch controls[i].Verdict {
		case VerdictSatisfied:
			counts.Satisfied++
		case VerdictPartial:
			counts.Partial++
		case VerdictUnsatisfied:
			counts.Unsatisfied++
		case VerdictUnobserved:
			counts.Unobserved++
		case VerdictNotApplicable:
			counts.NotApplicable++
		}
	}

	levels := [][]string{}
	if len(leaves) > 0 {
		cur := append([]string(nil), leaves...)
		levels = append(levels, cur)
		for len(cur) > 1 {
			next := make([]string, 0, (len(cur)+1)/2)
			for i := 0; i < len(cur); i += 2 {
				left := cur[i]
				right := left
				if i+1 < len(cur) {
					right = cur[i+1]
				}
				next = append(next, merkleHashPair(left, right))
			}
			levels = append(levels, next)
			cur = next
		}
	}

	root := ""
	if len(levels) > 0 {
		root = levels[len(levels)-1][0]
	}
	for leafIdx := range controls {
		proof := make([]MerkleProofStep, 0, len(levels))
		idx := leafIdx
		for lvl := 0; lvl < len(levels)-1; lvl++ {
			row := levels[lvl]
			if idx%2 == 0 {
				sib := row[idx]
				if idx+1 < len(row) {
					sib = row[idx+1]
				}
				proof = append(proof, MerkleProofStep{Position: "right", SiblingHash: sib})
			} else {
				proof = append(proof, MerkleProofStep{Position: "left", SiblingHash: row[idx-1]})
			}
			idx /= 2
		}
		controls[leafIdx].MerkleProofPath = proof
	}

	fws := make([]string, 0, len(fwSet))
	for fw := range fwSet {
		fws = append(fws, fw)
	}
	sort.Strings(fws)

	packDigest := sha256Hex(CompliancePackSchemaVersion, anchor.RepoID, anchor.CommitSHA, root, fmt.Sprintf("%d", len(controls)))
	return ComplianceAuditorRoom{
		PackSchema:        CompliancePackSchemaVersion,
		MerkleRootSHA256:  root,
		PackDigestSHA256:  packDigest,
		OfflineVerifiable: root != "",
		LeafCount:         len(controls),
		Frameworks:        fws,
		VerdictCounts:     counts,
		Controls:          controls,
		Anchor:            anchor,
		GrantsReadiness:   false,
	}
}

func VerifyComplianceMerkleProof(leafHex string, proof []MerkleProofStep, rootHex string) bool {
	cur := strings.TrimSpace(strings.ToLower(leafHex))
	want := strings.TrimSpace(strings.ToLower(rootHex))
	if cur == "" || want == "" {
		return false
	}
	for _, step := range proof {
		sib := strings.TrimSpace(strings.ToLower(step.SiblingHash))
		if sib == "" {
			return false
		}
		switch step.Position {
		case "left":
			cur = merkleHashPair(sib, cur)
		case "right":
			cur = merkleHashPair(cur, sib)
		default:
			return false
		}
	}
	return cur == want
}

func buildEvidenceAnchoredTodoDrafts(
	anchor sdlc.Anchor,
	obs *sdlc.AggregatedObservation,
	sec *SecurityLensResponse,
	room ComplianceAuditorRoom,
	canLocal bool,
) []EvidenceAnchoredTodoDraft {
	drafts := make([]EvidenceAnchoredTodoDraft, 0, 8)
	addDraft := func(kind, title, prio, scope, ref string, tags []string) {
		if len(drafts) >= 12 {
			return
		}
		id := "draft_" + sha256Hex(anchor.RepoID, kind, ref, title)[:12]
		prompt := fmt.Sprintf("Investigate %s (%s) in %s at %s; produce exact-head Decapod validation proof without transcript replay.", title, ref, nonEmpty(scope, anchor.RepoID), shortSHA(anchor.CommitSHA))
		drafts = append(drafts, EvidenceAnchoredTodoDraft{
			DraftID:        id,
			FindingKind:    kind,
			Title:          title,
			Priority:       prio,
			Scope:          nonEmpty(scope, anchor.RepoID),
			Ref:            ref,
			Tags:           sortedUnique(tags),
			RepoID:         anchor.RepoID,
			CommitSHA:      anchor.CommitSHA,
			HandoffPrompt:  prompt,
			ZeroTranscript: true,
			CanQueueLocal:  canLocal,
		})
	}

	if obs != nil {
		for _, r := range obs.CIRuns {
			if r.Status == "failed" {
				addDraft("ci_failure", "Fix failed CI pipeline "+r.Pipeline, "high", nonEmpty(r.ComponentID, anchor.RepoID), "ci:"+r.ID, []string{"ci", "steering"})
			}
		}
		for _, rt := range obs.RuntimeDeployments {
			if rt.State == "degraded" || (rt.CommitSHA != "" && anchor.CommitSHA != "" && !strings.EqualFold(rt.CommitSHA, anchor.CommitSHA)) {
				addDraft("stale_deploy", "Reconcile runtime deployment "+rt.Name, "high", nonEmpty(rt.ComponentID, rt.Name), "runtime:"+rt.ID, []string{"runtime", "drift"})
			}
		}
	}
	if sec != nil {
		for _, e := range sec.CBOMFrontier.Entries {
			if e.MigrationTier == "weak_deprecated" {
				addDraft("cbom_weak", fmt.Sprintf("Replace weak %s in %s", e.Algorithm, e.Path), "high", e.ComponentID, "cbom:"+e.ID, []string{"security", "cbom"})
			}
		}
	}
	for _, c := range room.Controls {
		if c.Verdict == VerdictUnsatisfied || c.Verdict == VerdictPartial {
			addDraft("compliance_gap", fmt.Sprintf("Close %s (%s) gap: %s", c.ControlID, c.Framework, c.Title), "medium", anchor.RepoID, c.GapTodoRef, []string{"compliance", strings.ToLower(c.Framework)})
		}
	}
	return drafts
}

func buildExecutivePerspective(
	anchor sdlc.Anchor,
	snap *snapshot.Snapshot,
	obs *sdlc.AggregatedObservation,
	sec *SecurityLensResponse,
	room ComplianceAuditorRoom,
) ExecutivePerspective {
	var verOut, totOut *int
	if snap != nil {
		tot := snap.Summary.TasksDone + snap.Summary.TasksInProgress + snap.Summary.TasksOpen
		if tot > 0 {
			v := snap.Summary.TasksVerifiedDone
			verOut = &v
			totOut = &tot
		}
	}

	prodRisks, driftCnt, blindSpots := 0, 0, 0
	if obs != nil {
		for _, rt := range obs.RuntimeDeployments {
			if rt.State == "degraded" {
				prodRisks++
			}
			if rt.CommitSHA != "" && anchor.CommitSHA != "" && !strings.EqualFold(rt.CommitSHA, anchor.CommitSHA) {
				driftCnt++
			}
			if rt.CommitSHA == "" {
				blindSpots++
			}
		}
		for _, sig := range obs.TelemetrySignals {
			if (sig.Kind == "slo_burn" || sig.Kind == "latency" || sig.Kind == "error_rate") && (sig.Severity == "high" || sig.Severity == "critical") {
				prodRisks++
			}
		}
	} else {
		blindSpots++
	}
	blindSpots += room.VerdictCounts.Unobserved

	var pqReady, pqTotal *int
	if sec != nil && sec.CBOMFrontier.Summary.TotalCryptoAssets != nil {
		pqReady = sec.CBOMFrontier.Summary.PQReadyCount
		pqTotal = sec.CBOMFrontier.Summary.TotalCryptoAssets
	}

	headline := fmt.Sprintf("Verified outcomes %s; compliance %d/%d satisfied; %d active risk(s); %d blind spot(s).",
		formatDenominator(verOut, totOut), room.VerdictCounts.Satisfied, room.VerdictCounts.Total, prodRisks, blindSpots)

	return ExecutivePerspective{
		ZeroSourceCodeClutter:    true,
		ZeroEmployeeSurveillance: true,
		GrantsReadiness:          false,
		VerifiedOutcomes:         verOut,
		TotalTrackedOutcomes:     totOut,
		ActiveProdRiskCount:      prodRisks,
		DriftCount:               driftCnt,
		BlindSpotCount:           blindSpots,
		ComplianceSatisfiedCount: room.VerdictCounts.Satisfied,
		ComplianceTotalCount:     room.VerdictCounts.Total,
		PQCBOMReadyCount:         pqReady,
		PQCBOMTotalCount:         pqTotal,
		UnitEconomicsStatus:      "unobserved",
		Headline:                 headline,
		Anchor:                   anchor,
	}
}

func buildFixtureSteeringOverview(in SteeringInput, env, nowISO string, started time.Time) SteeringOverviewResponse {
	anchor := sdlc.Anchor{
		RepoID:    nonEmpty(in.RepoID, "fixture"),
		CommitSHA: "22222222bbbbbbbb22222222bbbbbbbb22222222",
		HashAlg:   "sha1",
		Branch:    "main",
		Tag:       "v5.2.0-fixture",
	}
	allControls := []ComplianceControlRow{
		{ControlID: "SOC2-CC8.1", Framework: "SOC2", Title: "Authorized, Commit-Anchored Change Verification", Verdict: VerdictSatisfied, EvidenceRefs: []string{"rcpt:fixture_head_01"}, GapTodoRef: "compliance:SOC2-CC8.1"},
		{ControlID: "ISO27001-A.8.24", Framework: "ISO-27001", Title: "Cryptographic Inventory & Post-Quantum Migration Hygiene", Verdict: VerdictPartial, EvidenceRefs: []string{"cbom:fixture_v1"}, GapSummary: "1 classical RSA endpoint pending ML-DSA migration.", GapTodoRef: "compliance:ISO27001-A.8.24"},
		{ControlID: "HIPAA-164.312(a)", Framework: "HIPAA", Title: "Data Schema Access Control, RLS & PII Boundary Isolation", Verdict: VerdictSatisfied, EvidenceRefs: []string{"sql:rls_enforced"}, GapTodoRef: "compliance:HIPAA-164.312(a)"},
		{ControlID: "DORA-ART.11", Framework: "DORA", Title: "Operational Resilience, Delivery Audit Chain & DR Readiness", Verdict: VerdictUnobserved, EvidenceRefs: []string{}, GapSummary: "No recent chaos drill receipt observed.", GapTodoRef: "compliance:DORA-ART.11"},
		{ControlID: "EU-AI-ACT-ART.14", Framework: "EU-AI-Act", Title: "Human Oversight, Bounded Autonomous Steering & Zero Silent Routing", Verdict: VerdictSatisfied, EvidenceRefs: []string{"silent_model_routing:false", "selection_is_context_only:true"}, GapTodoRef: "compliance:EU-AI-ACT-ART.14"},
	}
	fwFilter := strings.TrimSpace(in.FrameworkFilter)
	controls := make([]ComplianceControlRow, 0, len(allControls))
	for _, c := range allControls {
		if fwFilter == "" || strings.EqualFold(c.Framework, fwFilter) {
			controls = append(controls, c)
		}
	}
	room := sealComplianceMerklePack(anchor, controls)

	canLocal := !in.RemoteViewReadOnly && in.AmnionEnabled
	targetRepos := sortedUnique(in.AuthorizedRepos)
	if len(targetRepos) == 0 {
		targetRepos = []string{anchor.RepoID}
	}
	drafts := buildEvidenceAnchoredTodoDrafts(anchor, nil, nil, room, canLocal)

	return SteeringOverviewResponse{
		SchemaVersion:           SteeringOverviewSchemaVersion,
		GeneratedAt:             nowISO,
		ReadOnly:                true,
		SelectionIsContextOnly:  true,
		MutatingActionExecuted:  false,
		GrantsReadiness:         false,
		BypassesDecapodValidate: false,
		RemoteViewReadOnly:      in.RemoteViewReadOnly,
		AuthorityBoundary:       SteeringAuthorityBoundary,
		Repository:              anchor.RepoID,
		Anchor:                  anchor,
		InterventionPreview: InterventionPreviewPanel{
			EffectiveMode:           delivery.ModeObserveOnly,
			MutationsAllowed:        false,
			HooksAllowed:            false,
			KillSwitchActive:        false,
			HooksPaused:             false,
			AdapterCount:            8,
			ReceiptChainValid:       true,
			ReceiptsTotal:           0,
			GrantsReadiness:         false,
			BypassesDecapodValidate: false,
			SelectionIsContextOnly:  true,
			MutatingActionExecuted:  false,
			Candidates: []InterventionCandidate{
				{
					InterventionID:          "intv:fixture:canary_rollback",
					Kind:                    "rollback_canary",
					Title:                   "Preview rollback of staging canary to verified commit",
					Environment:             env,
					DeliveryPolicyMode:      delivery.ModeObserveOnly,
					CandidateSHA:            anchor.CommitSHA,
					LastVerifiedSHA:         "11111111aaaaaaaa11111111aaaaaaaa11111111",
					AffectedRepos:           targetRepos,
					AffectedComponents:      []string{"internal/gateway"},
					CounterfactualSummary:   "Counterfactual preview: rollback affects internal/gateway only; zero mutations executed in observe_only.",
					ContinueObservingOption: "Continue Observing: maintain observe_only with zero delivery mutations.",
					RoutedVia:               "fresh_governed_intent -> amnion/pincher -> decapod action.admit -> execute_confined -> reconcile",
					GrantsReadiness:         false,
					BypassesDecapodValidate: false,
					SelectionIsContextOnly:  true,
					MutatingActionExecuted:  false,
				},
				{
					InterventionID:          "intv:continue_observing",
					Kind:                    "continue_observing",
					Title:                   "Continue Observing (Zero Mutation)",
					Environment:             env,
					DeliveryPolicyMode:      delivery.ModeObserveOnly,
					CandidateSHA:            anchor.CommitSHA,
					LastVerifiedSHA:         "11111111aaaaaaaa11111111aaaaaaaa11111111",
					AffectedRepos:           targetRepos,
					AffectedComponents:      []string{},
					CounterfactualSummary:   "Zero-mutation baseline option.",
					ContinueObservingOption: "Active baseline: zero state changes.",
					RoutedVia:               "fresh_governed_intent -> amnion/pincher -> decapod action.admit -> execute_confined -> reconcile",
					GrantsReadiness:         false,
					BypassesDecapodValidate: false,
					SelectionIsContextOnly:  true,
					MutatingActionExecuted:  false,
				},
			},
		},
		AmnionLoop: FleetInitiativeDraft{
			SchemaVersion:          FleetInitiativeSchemaVersion,
			InitiativeID:           "init_fixture_wave3b",
			Title:                  "Fixture Multi-Repo Compliance & PQ Migration Loop",
			TargetRepos:            targetRepos,
			TodoDrafts:             drafts,
			ZeroTranscript:         true,
			CanDispatchLocal:       canLocal,
			OverseerReadOnlyNotice: "Strictly read-only disclosure for remote viewers and Overseers; local queueing routes exclusively via loopback Amnion.",
			MutatingActionExecuted: false,
		},
		ComplianceRoom: room,
		ExecutivePerspective: ExecutivePerspective{
			ZeroSourceCodeClutter:    true,
			ZeroEmployeeSurveillance: true,
			GrantsReadiness:          false,
			VerifiedOutcomes:         intPtr(6),
			TotalTrackedOutcomes:     intPtr(7),
			ActiveProdRiskCount:      1,
			DriftCount:               1,
			BlindSpotCount:           1,
			ComplianceSatisfiedCount: room.VerdictCounts.Satisfied,
			ComplianceTotalCount:     room.VerdictCounts.Total,
			PQCBOMReadyCount:         intPtr(2),
			PQCBOMTotalCount:         intPtr(3),
			UnitEconomicsStatus:      "observed",
			Headline:                 "Verified outcomes 6/7; compliance 3/5 satisfied; 1 active risk; 1 unobserved blind spot.",
			Anchor:                   anchor,
		},
		ComputeMs: float64(time.Since(started).Microseconds()) / 1000.0,
	}
}
