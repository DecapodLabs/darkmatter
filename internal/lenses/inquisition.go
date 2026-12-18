package lenses

import (
	"context"
	"encoding/json"
	"fmt"
	"path"
	"sort"
	"strings"
	"time"

	"github.com/DecapodLabs/darkmatter/internal/manifold"
	"github.com/DecapodLabs/darkmatter/internal/sdlc"
	"github.com/DecapodLabs/darkmatter/internal/snapshot"
)

const (

	InquisitionCockpitSchemaVersion = "darkmatter.inquisition_cockpit.v1"

	IncidentAttributionSchemaVersion = "decapod.incident-attribution.v1"

	InquisitionAuthorityBoundary = "Darkmatter Inquisition Cockpit is strictly read-only (grants_readiness=false); causal incident backtraces abstain honestly as CauseUnknown on missing or contradictory evidence, and AI/ML lenses never silently route or promote models."
)

type InquisitionInput struct {
	RepoID             string
	RepoRoot           string
	Anchor             sdlc.Anchor
	Snapshot           *snapshot.Snapshot
	SDLCObs            *sdlc.AggregatedObservation
	AlertFilter        string
	RemoteViewReadOnly bool
	Fixture            bool
	Now                func() time.Time
}

type AgentBeacon struct {
	AgentID             string      `json:"agent_id"`
	RuntimeFamily       string      `json:"runtime_family"`
	Status              string      `json:"status"`
	CurrentTaskID       string      `json:"current_task_id,omitempty"`
	CurrentTaskTitle    string      `json:"current_task_title,omitempty"`
	WorkspaceBranch     string      `json:"workspace_branch,omitempty"`
	ComponentID         string      `json:"component_id,omitempty"`
	LeaseExpiresAt      string      `json:"lease_expires_at,omitempty"`
	LeaseGeneration     *int64      `json:"lease_generation"`
	CapsuleStaleness    string      `json:"capsule_staleness"`
	ZeroTranscript      bool        `json:"zero_transcript"`
	HandoffSummary      string      `json:"handoff_summary,omitempty"`
	Anchor              sdlc.Anchor `json:"anchor"`
}

type ContentionArc struct {
	FromAgentID string `json:"from_agent_id"`
	ToAgentID   string `json:"to_agent_id"`
	ComponentID string `json:"component_id"`
	Reason      string `json:"reason"`
	Severity    string `json:"severity"`
}

type FleetDisputeMarker struct {
	DisputeID       string   `json:"dispute_id"`
	Kind            string   `json:"kind"`
	Summary         string   `json:"summary"`
	Counterexample  string   `json:"counterexample"`
	InvolvedAgents  []string `json:"involved_agents"`
	ComponentID     string   `json:"component_id,omitempty"`
	Resolved        bool     `json:"resolved"`
}

type AgentFleetWorkforce struct {
	Status                string               `json:"status"`
	ActiveAgentsCount     int                  `json:"active_agents_count"`
	TotalAgentsObserved   int                  `json:"total_agents_observed"`
	ActiveLeasesCount     int                  `json:"active_leases_count"`
	StaleCapsulesCount    int                  `json:"stale_capsules_count"`
	ZeroTranscriptHandoff bool                 `json:"zero_transcript_handoff"`
	Beacons               []AgentBeacon        `json:"beacons"`
	ContentionArcs        []ContentionArc      `json:"contention_arcs"`
	FleetDisputes         []FleetDisputeMarker `json:"fleet_disputes"`
}

type BacktraceStage struct {
	StageIndex int    `json:"stage_index"`
	StageKind  string `json:"stage_kind"`
	Status     string `json:"status"`
	SubjectID  string `json:"subject_id,omitempty"`
	Detail     string `json:"detail"`
}

type CausalHypothesis struct {
	HypothesisID          string           `json:"hypothesis_id"`
	Rank                  int              `json:"rank"`
	Status                string           `json:"status"`
	Title                 string           `json:"title"`
	ComponentID           string           `json:"component_id,omitempty"`
	CandidateSHA          string           `json:"candidate_sha,omitempty"`
	SupportingEvidence    []string         `json:"supporting_evidence"`
	ContradictingEvidence []string         `json:"contradicting_evidence"`
	CounterfactualReach   int              `json:"counterfactual_reach"`
	Retracted             bool             `json:"retracted"`
	RetractionReason      string           `json:"retraction_reason,omitempty"`
	TraceChain            []BacktraceStage `json:"trace_chain"`
}

type CausalIncidentBacktrace struct {
	SchemaVersion      string             `json:"schema_version"`
	AttributionVerdict string             `json:"attribution_verdict"`
	CauseUnknown       bool               `json:"cause_unknown"`
	AbstentionReason   string             `json:"abstention_reason,omitempty"`
	FiringAlertsCount  int                `json:"firing_alerts_count"`
	Hypotheses         []CausalHypothesis `json:"hypotheses"`
	RetractedBranches  []string           `json:"retracted_branches"`
	CounterfactualOnly bool               `json:"counterfactual_only"`
	MutatesRepository  bool               `json:"mutates_repository"`
}

type DRChaosOrbital struct {
	OrbitalID      string      `json:"orbital_id"`
	TargetService  string      `json:"target_service"`
	Environment    string      `json:"environment"`
	FreshnessState string      `json:"freshness_state"`
	LastDrillAt    string      `json:"last_drill_at,omitempty"`
	Detail         string      `json:"detail"`
	Anchor         sdlc.Anchor `json:"anchor"`
}

type VerificationWorldlinePoint struct {
	CommitSHA          string  `json:"commit_sha"`
	HashAlg            string  `json:"hash_alg"`
	Branch             string  `json:"branch,omitempty"`
	Tag                string  `json:"tag,omitempty"`
	VerifiedChecksU64  *uint64 `json:"verified_checks_u64"`
	TotalChecksU64     *uint64 `json:"total_checks_u64"`
	FlakyRetriesU64    *uint64 `json:"flaky_retries_u64"`
	MutationKilledU64  *uint64 `json:"mutation_killed_u64"`
	MutationTotalU64   *uint64 `json:"mutation_total_u64"`
	P99LatencyMsU64    *uint64 `json:"p99_latency_ms_u64"`
	BinarySizeBytesU64 *uint64 `json:"binary_size_bytes_u64"`
	ContradictionsU64  uint64  `json:"contradictions_u64"`
}

type FinOpsCostPoint struct {
	CommitSHA                       string  `json:"commit_sha"`
	HashAlg                         string  `json:"hash_alg"`
	AgentTokensU64                  *uint64 `json:"agent_tokens_u64"`
	CIComputeSecondsU64             *uint64 `json:"ci_compute_seconds_u64"`
	CloudSpendMicroUSDU64           *uint64 `json:"cloud_spend_micro_usd_u64"`
	CloudSpendDeltaMicroUSDI64      *int64  `json:"cloud_spend_delta_micro_usd_i64"`
	VerifiedOutcomesU64             *uint64 `json:"verified_outcomes_u64"`
	CostPerVerifiedOutcomeMicroUSD  *uint64 `json:"cost_per_verified_outcome_micro_usd"`
	Status                          string  `json:"status"`
}

type VerificationFinOpsWorldlines struct {
	Status                   string                       `json:"status"`
	NullNeverZero            bool                         `json:"null_never_zero"`
	NeutralReporting         bool                         `json:"neutral_reporting"`
	ZeroEmployeeSurveillance bool                         `json:"zero_employee_surveillance"`
	VerificationPoints       []VerificationWorldlinePoint `json:"verification_points"`
	DRChaosOrbitals          []DRChaosOrbital             `json:"dr_chaos_orbitals"`
	FinOpsPoints             []FinOpsCostPoint            `json:"finops_points"`
}

type AIMLNode struct {
	NodeID      string      `json:"node_id"`
	Stage       string      `json:"stage"`
	Label       string      `json:"label"`
	Path        string      `json:"path,omitempty"`
	ComponentID string      `json:"component_id,omitempty"`
	Freshness   string      `json:"freshness"`
	TaintFlags  []string    `json:"taint_flags"`
	Anchor      sdlc.Anchor `json:"anchor"`
}

type AIMLEdge struct {
	FromNodeID string `json:"from_node_id"`
	ToNodeID   string `json:"to_node_id"`
	Kind       string `json:"kind"`
}

type AIMLParetoPoint struct {
	CandidateID     string   `json:"candidate_id"`
	Label           string   `json:"label"`
	QualityScoreBps *uint64  `json:"quality_score_bps"`
	LatencyMsU64    *uint64  `json:"latency_ms_u64"`
	CostMicroUSDU64 *uint64  `json:"cost_micro_usd_u64"`
	EvalCohort      string   `json:"eval_cohort"`
	ParetoOptimal   bool     `json:"pareto_optimal"`
	DominatedBy     []string `json:"dominated_by"`
}

type AIMLParetoLens struct {
	Status                  string            `json:"status"`
	SilentModelRouting      bool              `json:"silent_model_routing"`
	AutoPromotionEnabled    bool              `json:"auto_promotion_enabled"`
	GrantsReadiness         bool              `json:"grants_readiness"`
	NonOptimalityDisclosure string            `json:"non_optimality_disclosure"`
	Nodes                   []AIMLNode        `json:"nodes"`
	Edges                   []AIMLEdge        `json:"edges"`
	StaleIndexWarnings      []string          `json:"stale_index_warnings"`
	ParetoPoints            []AIMLParetoPoint `json:"pareto_points"`
}

type InquisitionCockpitResponse struct {
	SchemaVersion      string                       `json:"schema_version"`
	GeneratedAt        string                       `json:"generated_at"`
	ReadOnly           bool                         `json:"read_only"`
	GrantsReadiness    bool                         `json:"grants_readiness"`
	RemoteViewReadOnly bool                         `json:"remote_view_read_only"`
	AuthorityBoundary  string                       `json:"authority_boundary"`
	Repository         string                       `json:"repository"`
	Anchor             sdlc.Anchor                  `json:"anchor"`
	AgentFleet         AgentFleetWorkforce          `json:"agent_fleet"`
	IncidentBacktrace  CausalIncidentBacktrace      `json:"incident_backtrace"`
	Worldlines         VerificationFinOpsWorldlines `json:"worldlines"`
	AIMLPareto         AIMLParetoLens               `json:"aiml_pareto"`
	ComputeMs          float64                      `json:"compute_ms"`
}

func BuildInquisitionCockpit(ctx context.Context, in InquisitionInput) InquisitionCockpitResponse {
	started := time.Now()
	nowFn := in.Now
	if nowFn == nil {
		nowFn = time.Now
	}
	nowISO := nowFn().UTC().Format(time.RFC3339)
	anchor := normalizeAnchor(in.Anchor, in.RepoID)

	if in.Fixture {
		return buildFixtureInquisitionCockpit(in, nowISO, started)
	}

	var tree []committedTreeEntry
	if strings.TrimSpace(in.RepoRoot) != "" {
		gr := newReadOnlyGit(in.RepoRoot)
		if list, err := gr.listTree(ctx, anchor.CommitSHA); err == nil {
			tree = list
		}
	}

	govClaims, govAssumptions := readGovernanceClaimsAndAssumptions(ctx, in.RepoRoot, anchor.CommitSHA)
	agentFleet := buildAgentFleetWorkforce(anchor, in.Snapshot, govClaims)
	backtrace := buildCausalIncidentBacktrace(ctx, anchor, in.RepoRoot, in.Snapshot, in.SDLCObs, govAssumptions, strings.TrimSpace(in.AlertFilter))
	worldlines := buildVerificationFinOpsWorldlines(anchor, in.Snapshot, in.SDLCObs)
	aiml := buildAIMLParetoLens(anchor, tree)

	return InquisitionCockpitResponse{
		SchemaVersion:      InquisitionCockpitSchemaVersion,
		GeneratedAt:        nowISO,
		ReadOnly:           true,
		GrantsReadiness:    false,
		RemoteViewReadOnly: in.RemoteViewReadOnly,
		AuthorityBoundary:  InquisitionAuthorityBoundary,
		Repository:         nonEmpty(anchor.RepoID, in.RepoID),
		Anchor:             anchor,
		AgentFleet:         agentFleet,
		IncidentBacktrace:  backtrace,
		Worldlines:         worldlines,
		AIMLPareto:         aiml,
		ComputeMs:          float64(time.Since(started).Microseconds()) / 1000.0,
	}
}

func classifyAgentRuntime(agentID string) string {
	low := strings.ToLower(strings.TrimSpace(agentID))
	switch {
	case strings.Contains(low, "claude"):
		return "claude_code"
	case strings.Contains(low, "codex"):
		return "codex"
	case strings.Contains(low, "antigravity") || strings.Contains(low, "gemini"):
		return "antigravity"
	case strings.Contains(low, "cursor"):
		return "cursor"
	case strings.Contains(low, "pincher") || strings.Contains(low, "amnion"):
		return "pincher"
	case strings.Contains(low, "ci") || strings.Contains(low, "bot") || strings.Contains(low, "github") || strings.Contains(low, "buildkite"):
		return "ci_bot"
	default:
		return "unknown"
	}
}

func readGovernanceClaimsAndAssumptions(ctx context.Context, repoRoot, commitSHA string) ([]map[string]any, []string) {
	if strings.TrimSpace(repoRoot) == "" {
		return nil, nil
	}
	gr := newReadOnlyGit(repoRoot)
	rev := nonEmpty(commitSHA, "HEAD")
	cmd, err := gr.command(ctx, "show", rev+":.decapod/governance.json")
	if err != nil {
		return nil, nil
	}
	raw, err := cmd.Output()
	if err != nil || len(raw) == 0 || len(raw) > maxCommittedBlobBytes {
		return nil, nil
	}
	var doc map[string]any
	if json.Unmarshal(raw, &doc) != nil {
		return nil, nil
	}
	sections, _ := doc["sections"].(map[string]any)
	if sections == nil {
		sections = doc
	}
	var claims []map[string]any
	if cSec, ok := sections["claims"].(map[string]any); ok {
		if items, ok := cSec["items"].([]any); ok {
			for _, it := range items {
				if m, ok := it.(map[string]any); ok {
					claims = append(claims, m)
				}
			}
		}
	}
	var assumptions []string
	if tSec, ok := sections["trajectory"].(map[string]any); ok {
		if arr, ok := tSec["unresolved_assumptions"].([]any); ok {
			for _, it := range arr {
				if s, ok := it.(string); ok && strings.TrimSpace(s) != "" {
					assumptions = append(assumptions, strings.TrimSpace(s))
				}
			}
		}
	}
	return claims, assumptions
}

func buildAgentFleetWorkforce(anchor sdlc.Anchor, snap *snapshot.Snapshot, govClaims []map[string]any) AgentFleetWorkforce {
	beacons := make([]AgentBeacon, 0, 8)
	arcs := make([]ContentionArc, 0, 4)
	disputes := make([]FleetDisputeMarker, 0, 4)

	if snap == nil {
		return AgentFleetWorkforce{
			Status:                "unobserved",
			ZeroTranscriptHandoff: true,
			Beacons:               beacons,
			ContentionArcs:        arcs,
			FleetDisputes:         disputes,
		}
	}

	taskComp := map[string]string{}
	taskTitle := map[string]string{}
	for _, t := range snap.Tasks {
		taskComp[t.ID] = strings.TrimSpace(t.Component)
		taskTitle[t.ID] = strings.TrimSpace(t.Title)
	}
	wsByOwner := map[string]snapshot.Workspace{}
	activeLeases := 0
	for _, ws := range snap.Workspaces {
		if ws.Status == "active" {
			activeLeases++
		}
		if ws.Owner != "" {
			wsByOwner[ws.Owner] = ws
		}

		if ws.LeaseGeneration > 0 && ws.TaskLeaseGeneration > 0 && ws.LeaseGeneration != ws.TaskLeaseGeneration {
			disputes = append(disputes, FleetDisputeMarker{
				DisputeID:      "dispute:lease_fence:" + ws.ID,
				Kind:           "lease_fence_mismatch",
				Summary:        fmt.Sprintf("Workspace %s lease generation (%d) mismatches task lease generation (%d).", ws.Branch, ws.LeaseGeneration, ws.TaskLeaseGeneration),
				Counterexample: fmt.Sprintf("ws_gen=%d != task_gen=%d (assignee=%s)", ws.LeaseGeneration, ws.TaskLeaseGeneration, nonEmpty(ws.TaskLeaseAssignee, "unknown")),
				InvolvedAgents: sortedUnique([]string{ws.Owner, ws.TaskLeaseAssignee}),
				ComponentID:    taskComp[ws.TaskID],
				Resolved:       false,
			})
		}
	}

	activeCount := 0
	staleCapsules := 0
	agentsByComp := map[string][]string{}
	for _, ag := range snap.Agents {
		if ag.Status == "active" {
			activeCount++
		}
		ws, hasWS := wsByOwner[ag.AgentID]
		var leaseGen *int64
		branch := ag.WorkspaceBranch
		if hasWS {
			if ws.LeaseGeneration > 0 {
				g := ws.LeaseGeneration
				leaseGen = &g
			}
			if branch == "" {
				branch = ws.Branch
			}
		}
		comp := taskComp[ag.CurrentTaskID]
		if comp != "" {
			agentsByComp[comp] = append(agentsByComp[comp], ag.AgentID)
		}
		capState := "unobserved"
		if ag.Status == "stale" {
			capState = "stale_behind_head"
			staleCapsules++
		} else if snap.Source.Freshness == "live" && ag.Status == "active" {
			capState = "fresh"
		}
		handoff := fmt.Sprintf("Zero-transcript handoff for %s on task %s (branch %s, head %s).", ag.AgentID, nonEmpty(ag.CurrentTaskID, "unassigned"), nonEmpty(branch, "none"), shortSHA(anchor.CommitSHA))
		beacons = append(beacons, AgentBeacon{
			AgentID:          ag.AgentID,
			RuntimeFamily:    classifyAgentRuntime(ag.AgentID),
			Status:           nonEmpty(ag.Status, "idle"),
			CurrentTaskID:    ag.CurrentTaskID,
			CurrentTaskTitle: nonEmpty(ag.CurrentTaskTitle, taskTitle[ag.CurrentTaskID]),
			WorkspaceBranch:  branch,
			ComponentID:      comp,
			LeaseExpiresAt:   ag.LeaseExpiresAt,
			LeaseGeneration:  leaseGen,
			CapsuleStaleness: capState,
			ZeroTranscript:   true,
			HandoffSummary:   handoff,
			Anchor:           anchor,
		})
	}
	sort.Slice(beacons, func(i, j int) bool { return beacons[i].AgentID < beacons[j].AgentID })

	for comp, ags := range agentsByComp {
		uniq := sortedUnique(ags)
		for i := 0; i < len(uniq); i++ {
			for j := i + 1; j < len(uniq); j++ {
				arcs = append(arcs, ContentionArc{
					FromAgentID: uniq[i],
					ToAgentID:   uniq[j],
					ComponentID: comp,
					Reason:      "Concurrent active task leases targeting component " + comp,
					Severity:    "medium",
				})
			}
		}
	}

	for _, pr := range snap.Proofs {
		if strings.EqualFold(pr.Status, "contradictory") || strings.EqualFold(pr.Applicability, "contradictory") {
			disputes = append(disputes, FleetDisputeMarker{
				DisputeID:      "dispute:proof:" + pr.ID,
				Kind:           "contradictory_proof",
				Summary:        nonEmpty(pr.Summary, "Contradictory proof receipts recorded for candidate "+shortSHA(pr.CandidateSHA)),
				Counterexample: fmt.Sprintf("proof=%s candidate=%s disposition=%s", pr.ID, shortSHA(pr.CandidateSHA), nonEmpty(pr.Disposition, pr.Status)),
				InvolvedAgents: sortedUnique([]string{pr.Producer}),
				Resolved:       false,
			})
		}
	}
	for _, cl := range govClaims {
		st, _ := cl["status"].(string)
		if strings.EqualFold(st, "refuted") || strings.EqualFold(st, "contradicted") {
			cid, _ := cl["id"].(string)
			stmt, _ := cl["statement"].(string)
			fals, _ := cl["falsifier"].(string)
			disputes = append(disputes, FleetDisputeMarker{
				DisputeID:      "dispute:claim:" + cid,
				Kind:           "stale_claim_conflict",
				Summary:        nonEmpty(stmt, "Refuted governance claim "+cid),
				Counterexample: nonEmpty(fals, "Claim marked "+st),
				InvolvedAgents: []string{},
				Resolved:       false,
			})
		}
	}

	status := "unobserved"
	if len(beacons) > 0 || len(disputes) > 0 || activeLeases > 0 {
		status = "observed"
	}
	return AgentFleetWorkforce{
		Status:                status,
		ActiveAgentsCount:     activeCount,
		TotalAgentsObserved:   len(beacons),
		ActiveLeasesCount:     activeLeases,
		StaleCapsulesCount:    staleCapsules,
		ZeroTranscriptHandoff: true,
		Beacons:               beacons,
		ContentionArcs:        arcs,
		FleetDisputes:         disputes,
	}
}

func buildCausalIncidentBacktrace(
	ctx context.Context,
	anchor sdlc.Anchor,
	repoRoot string,
	snap *snapshot.Snapshot,
	obs *sdlc.AggregatedObservation,
	unresolvedAssumptions []string,
	alertFilter string,
) CausalIncidentBacktrace {
	var firingAlerts []sdlc.TelemetrySignal
	if obs != nil {
		for _, sig := range obs.TelemetrySignals {
			if sig.Kind == "latency" || sig.Kind == "error_rate" || sig.Kind == "slo_burn" || sig.Kind == "extension_signal" {
				if alertFilter != "" && !strings.EqualFold(sig.ID, alertFilter) && !strings.Contains(strings.ToLower(sig.Title), strings.ToLower(alertFilter)) {
					continue
				}
				firingAlerts = append(firingAlerts, sig)
			}
		}
	}

	if len(firingAlerts) == 0 {
		return CausalIncidentBacktrace{
			SchemaVersion:      IncidentAttributionSchemaVersion,
			AttributionVerdict: "CauseUnknown",
			CauseUnknown:       true,
			AbstentionReason:   "No firing runtime alert telemetry is observed for this repository; abstaining honestly as CauseUnknown rather than fabricating an incident cause.",
			FiringAlertsCount:  0,
			Hypotheses:         []CausalHypothesis{},
			RetractedBranches:  []string{},
			CounterfactualOnly: true,
			MutatesRepository:  false,
		}
	}

	reachByComp := map[string]int{}
	if strings.TrimSpace(repoRoot) != "" && anchor.CommitSHA != "" {
		if mesh, err := manifold.BuildCodebaseMesh(ctx, manifold.CodebaseMeshOptions{
			RepoRoot:      repoRoot,
			Rev:           anchor.CommitSHA,
			PinnedHeadSHA: anchor.CommitSHA,
		}); err == nil {
			for _, e := range mesh.Edges {
				reachByComp[e.From]++
				reachByComp[e.To]++
			}
		}
	}

	hypotheses := make([]CausalHypothesis, 0, len(firingAlerts))
	retractedBranches := make([]string, 0)
	anyRanked := false

	for idx, alert := range firingAlerts {
		comp := nonEmpty(alert.ComponentID, alert.Anchor.ComponentID)
		supporting := []string{fmt.Sprintf("alert:%s (%s, severity=%s)", alert.ID, alert.Kind, alert.Severity)}
		contradicting := []string{}

		var matchedDep *sdlc.RuntimeDeployment
		var matchedIaC *sdlc.IaCLocation
		if obs != nil {
			for i := range obs.RuntimeDeployments {
				rt := &obs.RuntimeDeployments[i]
				if comp != "" && rt.ComponentID == comp {
					matchedDep = rt
					break
				}
			}
			for i := range obs.IaCLocations {
				loc := &obs.IaCLocations[i]
				if comp != "" && (loc.ComponentID == comp || containsStr(loc.TargetComponents, comp)) {
					matchedIaC = loc
					break
				}
			}
		}

		s1 := BacktraceStage{StageIndex: 1, StageKind: "alert", Status: "observed", SubjectID: alert.ID, Detail: alert.Title}

		s2 := BacktraceStage{StageIndex: 2, StageKind: "service", Status: "unobserved", Detail: "No mapped service component."}
		if comp != "" {
			s2.Status = "observed"
			s2.SubjectID = comp
			s2.Detail = "Correlated component " + comp
		}

		s3 := BacktraceStage{StageIndex: 3, StageKind: "deploy_iac_flag", Status: "unobserved", Detail: "No runtime deployment or IaC stack linked to alert component."}
		if matchedDep != nil {
			s3.Status = "observed"
			s3.SubjectID = matchedDep.ID
			s3.Detail = fmt.Sprintf("Runtime %s (%s) state=%s", matchedDep.Name, nonEmpty(matchedDep.Namespace, "default"), matchedDep.State)
			supporting = append(supporting, "runtime_deploy:"+matchedDep.Name)
		} else if matchedIaC != nil {
			s3.Status = "observed"
			s3.SubjectID = matchedIaC.ID
			s3.Detail = fmt.Sprintf("IaC %s (%s)", matchedIaC.Path, matchedIaC.Kind)
			supporting = append(supporting, "iac:"+matchedIaC.Path)
		} else {
			contradicting = append(contradicting, "missing_deploy_or_iac_attribution:unobserved")
		}

		candSHA := nonEmpty(alert.Anchor.CommitSHA, "")
		if candSHA == "" && matchedDep != nil {
			candSHA = matchedDep.CommitSHA
		}
		s4 := BacktraceStage{StageIndex: 4, StageKind: "commit_ref", Status: "unobserved", Detail: "No immutable commit SHA bound to alerting deployment."}
		if candSHA != "" {
			s4.Status = "observed"
			s4.SubjectID = candSHA
			s4.Detail = fmt.Sprintf("Bound commit %s (%s)", shortSHA(candSHA), nonEmpty(alert.Anchor.Branch, anchor.Branch))
			supporting = append(supporting, "commit:"+shortSHA(candSHA))

			if snap != nil {
				for _, pr := range snap.Proofs {
					verifiedMatch := pr.IsCurrentVerified() ||
						(strings.EqualFold(pr.Status, "verified") && strings.EqualFold(pr.Applicability, "current_verified"))
					if verifiedMatch && strings.EqualFold(pr.CandidateSHA, candSHA) {
						contradicting = append(contradicting, "verified_proof:"+pr.ID+" passed at "+shortSHA(candSHA))
					}
				}
			}
		} else {
			contradicting = append(contradicting, "missing_commit_attribution:alert_or_deploy_lacks_sha")
		}

		s5 := BacktraceStage{StageIndex: 5, StageKind: "decision", Status: "unobserved", Detail: "No recorded Decapod decision linked to this component."}
		if snap != nil {
			for _, ev := range snap.Events {
				if strings.Contains(strings.ToLower(ev.Kind), "decision") {
					s5.Status = "observed"
					s5.SubjectID = ev.EventID
					s5.Detail = nonEmpty(ev.Summary, ev.Kind)
					supporting = append(supporting, "decision:"+ev.EventID)
					break
				}
			}
		}

		s6 := BacktraceStage{StageIndex: 6, StageKind: "broken_assumption", Status: "unobserved", Detail: "No broken assumption recorded in governance trajectory."}
		if len(unresolvedAssumptions) > 0 {
			s6.Status = "observed"
			s6.SubjectID = "assumption:0"
			s6.Detail = unresolvedAssumptions[0]
			supporting = append(supporting, "unresolved_assumption:"+unresolvedAssumptions[0])
		}

		hypStatus := "ranked_hypothesis"
		retracted := false
		retractReason := ""

		if candSHA == "" || len(contradicting) >= len(supporting) {
			hypStatus = "cause_unknown"
			if len(contradicting) >= len(supporting) && candSHA != "" {
				retracted = true
				retractReason = "Contradicted by verified proof or conflicting evidence; retracted to prevent false attribution."
				retractedBranches = append(retractedBranches, fmt.Sprintf("hyp:%d:%s", idx+1, shortSHA(candSHA)))
			}
		} else {
			anyRanked = true
		}

		hypotheses = append(hypotheses, CausalHypothesis{
			HypothesisID:          fmt.Sprintf("hyp_%d_%s", idx+1, shortSHA(nonEmpty(candSHA, alert.ID))),
			Rank:                  idx + 1,
			Status:                hypStatus,
			Title:                 fmt.Sprintf("Backtrace for %s (%s)", nonEmpty(alert.Title, alert.ID), nonEmpty(comp, "unscoped")),
			ComponentID:           comp,
			CandidateSHA:          candSHA,
			SupportingEvidence:    supporting,
			ContradictingEvidence: contradicting,
			CounterfactualReach:   reachByComp[comp],
			Retracted:             retracted,
			RetractionReason:      retractReason,
			TraceChain:            []BacktraceStage{s1, s2, s3, s4, s5, s6},
		})
	}

	verdict := "CauseUnknown"
	causeUnknown := true
	abstention := "Available alert evidence is incomplete or contradicted; abstaining honestly as CauseUnknown."
	if anyRanked {
		verdict = "RankedHypothesis"
		causeUnknown = false
		abstention = ""
	}
	return CausalIncidentBacktrace{
		SchemaVersion:      IncidentAttributionSchemaVersion,
		AttributionVerdict: verdict,
		CauseUnknown:       causeUnknown,
		AbstentionReason:   abstention,
		FiringAlertsCount:  len(firingAlerts),
		Hypotheses:         hypotheses,
		RetractedBranches:  retractedBranches,
		CounterfactualOnly: true,
		MutatesRepository:  false,
	}
}

func buildVerificationFinOpsWorldlines(
	anchor sdlc.Anchor,
	snap *snapshot.Snapshot,
	obs *sdlc.AggregatedObservation,
) VerificationFinOpsWorldlines {
	var verChecks, totChecks, flakyRetries *uint64
	var contradictions uint64

	if snap != nil {
		if snap.Summary.ProofsApplicableCount > 0 {
			v := uint64(snap.Summary.ProofsCurrentVerifiedCount)
			t := uint64(snap.Summary.ProofsApplicableCount)
			verChecks = &v
			totChecks = &t
		}
		contradictions = uint64(max(0, snap.Summary.ProofsContradictoryCount))
	}
	if obs != nil && len(obs.CIRuns) > 0 {

		passedByPipe := map[string]bool{}
		failedByPipe := map[string]bool{}
		for _, r := range obs.CIRuns {
			key := r.Pipeline + ":" + r.CandidateSHA
			if r.Status == "passed" {
				passedByPipe[key] = true
			} else if r.Status == "failed" {
				failedByPipe[key] = true
			}
		}
		var flaky uint64
		for k := range passedByPipe {
			if failedByPipe[k] {
				flaky++
			}
		}
		flakyRetries = &flaky
		if totChecks == nil {
			var p, tot uint64
			for _, r := range obs.CIRuns {
				tot++
				if r.Status == "passed" && r.BindingStatus == "exact_head" {
					p++
				}
			}
			if tot > 0 {
				verChecks = &p
				totChecks = &tot
			}
		}
	}

	verPoints := []VerificationWorldlinePoint{}
	if anchor.CommitSHA != "" || totChecks != nil {
		verPoints = append(verPoints, VerificationWorldlinePoint{
			CommitSHA:          anchor.CommitSHA,
			HashAlg:            anchor.HashAlg,
			Branch:             anchor.Branch,
			Tag:                anchor.Tag,
			VerifiedChecksU64:  verChecks,
			TotalChecksU64:     totChecks,
			FlakyRetriesU64:    flakyRetries,
			MutationKilledU64:  nil,
			MutationTotalU64:   nil,
			P99LatencyMsU64:    nil,
			BinarySizeBytesU64: nil,
			ContradictionsU64:  contradictions,
		})
	}

	orbitals := []DRChaosOrbital{}
	if obs != nil {
		for _, rt := range obs.RuntimeDeployments {
			orbitals = append(orbitals, DRChaosOrbital{
				OrbitalID:      "dr:" + rt.ID,
				TargetService:  rt.Name,
				Environment:    nonEmpty(rt.Namespace, "default"),
				FreshnessState: "unobserved",
				Detail:         "No DR/Chaos drill receipt observed for " + rt.Name + "; state remains honestly unobserved.",
				Anchor:         rt.Anchor,
			})
		}
	}

	var verifiedOutcomes *uint64
	if snap != nil && snap.Summary.TasksVerifiedDone > 0 {
		vo := uint64(snap.Summary.TasksVerifiedDone)
		verifiedOutcomes = &vo
	}
	finOpsStatus := "unobserved"
	if verifiedOutcomes != nil {
		finOpsStatus = "partial_unobserved"
	}
	finOpsPoints := []FinOpsCostPoint{
		{
			CommitSHA:                      anchor.CommitSHA,
			HashAlg:                        anchor.HashAlg,
			AgentTokensU64:                 nil,
			CIComputeSecondsU64:            nil,
			CloudSpendMicroUSDU64:          nil,
			CloudSpendDeltaMicroUSDI64:     nil,
			VerifiedOutcomesU64:            verifiedOutcomes,
			CostPerVerifiedOutcomeMicroUSD: nil,
			Status:                         finOpsStatus,
		},
	}

	status := "unobserved"
	if totChecks != nil || len(orbitals) > 0 {
		status = "partial_unobserved"
	}
	return VerificationFinOpsWorldlines{
		Status:                   status,
		NullNeverZero:            true,
		NeutralReporting:         true,
		ZeroEmployeeSurveillance: true,
		VerificationPoints:       verPoints,
		DRChaosOrbitals:          orbitals,
		FinOpsPoints:             finOpsPoints,
	}
}

func buildAIMLParetoLens(anchor sdlc.Anchor, tree []committedTreeEntry) AIMLParetoLens {
	const nonOptDisclosure = "AI/ML Pareto points represent explicit tradeoffs among measured quality, latency, and cost on recorded cohorts; Darkmatter performs zero silent model routing and zero automatic promotion."
	nodes := make([]AIMLNode, 0, 8)
	edges := make([]AIMLEdge, 0, 8)
	staleWarnings := []string{}

	stageSeen := map[string]string{}
	for _, te := range tree {
		if isIgnoredPath(te.Path) {
			continue
		}
		low := strings.ToLower(te.Path)
		base := path.Base(low)
		stage := ""
		switch {
		case strings.Contains(low, "dataset") || strings.Contains(low, "corpus"):
			stage = "dataset"
		case strings.Contains(low, "embed") && (strings.HasSuffix(low, ".go") || strings.HasSuffix(low, ".py") || strings.HasSuffix(low, ".ts")):
			stage = "embedder"
		case strings.Contains(low, "vector") || strings.Contains(low, "pgvector") || strings.Contains(low, "qdrant"):
			stage = "vector_index"
		case strings.Contains(low, "prompt") || strings.Contains(low, "model_catalog"):
			stage = "prompt_model"
		case strings.Contains(low, "eval/") && (strings.Contains(base, "eval") || strings.Contains(base, "rubric") || strings.Contains(base, "benchmark")):
			stage = "eval_cohort"
		}
		if stage == "" || stageSeen[stage] != "" {
			continue
		}
		nid := "aiml:" + stage + ":" + te.Path
		stageSeen[stage] = nid
		comp := manifold.ComponentIDForPath(te.Path)
		a := anchor
		a.ComponentID = comp
		nodes = append(nodes, AIMLNode{
			NodeID:      nid,
			Stage:       stage,
			Label:       base,
			Path:        te.Path,
			ComponentID: comp,
			Freshness:   "fresh",
			TaintFlags:  []string{},
			Anchor:      a,
		})
	}

	stageOrder := []string{"dataset", "embedder", "vector_index", "prompt_model", "workflow", "eval_cohort"}
	prev := ""
	for _, st := range stageOrder {
		if nid := stageSeen[st]; nid != "" {
			if prev != "" {
				edges = append(edges, AIMLEdge{FromNodeID: prev, ToNodeID: nid, Kind: "feeds"})
			}
			prev = nid
		}
	}

	status := "unobserved"
	if len(nodes) > 0 {
		status = "observed"
	}
	return AIMLParetoLens{
		Status:                  status,
		SilentModelRouting:      false,
		AutoPromotionEnabled:    false,
		GrantsReadiness:         false,
		NonOptimalityDisclosure: nonOptDisclosure,
		Nodes:                   nodes,
		Edges:                   edges,
		StaleIndexWarnings:      staleWarnings,
		ParetoPoints:            []AIMLParetoPoint{},
	}
}

func containsStr(list []string, target string) bool {
	for _, s := range list {
		if s == target {
			return true
		}
	}
	return false
}

func buildFixtureInquisitionCockpit(in InquisitionInput, nowISO string, started time.Time) InquisitionCockpitResponse {
	anchor := sdlc.Anchor{
		RepoID:    nonEmpty(in.RepoID, "fixture"),
		CommitSHA: "22222222bbbbbbbb22222222bbbbbbbb22222222",
		HashAlg:   "sha1",
		Branch:    "main",
		Tag:       "v5.2.0-fixture",
	}
	lg1 := int64(4)
	lg2 := int64(2)
	deltaSpend := int64(1850000)

	return InquisitionCockpitResponse{
		SchemaVersion:      InquisitionCockpitSchemaVersion,
		GeneratedAt:        nowISO,
		ReadOnly:           true,
		GrantsReadiness:    false,
		RemoteViewReadOnly: in.RemoteViewReadOnly,
		AuthorityBoundary:  InquisitionAuthorityBoundary,
		Repository:         anchor.RepoID,
		Anchor:             anchor,
		AgentFleet: AgentFleetWorkforce{
			Status:                "observed",
			ActiveAgentsCount:     2,
			TotalAgentsObserved:   2,
			ActiveLeasesCount:     2,
			StaleCapsulesCount:    1,
			ZeroTranscriptHandoff: true,
			Beacons: []AgentBeacon{
				{
					AgentID:          "antigravity-w3b",
					RuntimeFamily:    "antigravity",
					Status:           "active",
					CurrentTaskID:    "todo_fixture_1",
					CurrentTaskTitle: "Harden gateway TLS cipher policy",
					WorkspaceBranch:  "agent/antigravity/tls-policy",
					ComponentID:      "internal/gateway",
					LeaseExpiresAt:   "2026-12-16T02:00:00Z",
					LeaseGeneration:  &lg1,
					CapsuleStaleness: "fresh",
					ZeroTranscript:   true,
					HandoffSummary:   "Zero-transcript handoff scoped to internal/gateway at 22222222bbbb.",
					Anchor:           anchor,
				},
				{
					AgentID:          "claude-code-review",
					RuntimeFamily:    "claude_code",
					Status:           "active",
					CurrentTaskID:    "todo_fixture_2",
					CurrentTaskTitle: "Verify schema migration compatibility",
					WorkspaceBranch:  "agent/claude/schema-check",
					ComponentID:      "internal/gateway",
					LeaseExpiresAt:   "2026-12-16T01:30:00Z",
					LeaseGeneration:  &lg2,
					CapsuleStaleness: "stale_behind_head",
					ZeroTranscript:   true,
					HandoffSummary:   "Zero-transcript handoff with stale capsule receipt behind HEAD.",
					Anchor:           anchor,
				},
			},
			ContentionArcs: []ContentionArc{
				{
					FromAgentID: "antigravity-w3b",
					ToAgentID:   "claude-code-review",
					ComponentID: "internal/gateway",
					Reason:      "Concurrent active task leases targeting internal/gateway",
					Severity:    "medium",
				},
			},
			FleetDisputes: []FleetDisputeMarker{
				{
					DisputeID:      "dispute:fixture:1",
					Kind:           "contradictory_proof",
					Summary:        "Gateway latency gate passed locally but regressed in canary.",
					Counterexample: "local_p99=18ms vs canary_p99=240ms",
					InvolvedAgents: []string{"antigravity-w3b", "claude-code-review"},
					ComponentID:    "internal/gateway",
					Resolved:       false,
				},
			},
		},
		IncidentBacktrace: CausalIncidentBacktrace{
			SchemaVersion:      IncidentAttributionSchemaVersion,
			AttributionVerdict: "CauseUnknown",
			CauseUnknown:       true,
			AbstentionReason:   "Primary hypothesis is contradicted by exact-head verified proof while canary lacks immutable commit attribution; abstaining honestly as CauseUnknown.",
			FiringAlertsCount:  1,
			Hypotheses: []CausalHypothesis{
				{
					HypothesisID:          "hyp_1_fixture",
					Rank:                  1,
					Status:                "cause_unknown",
					Title:                 "Gateway p99 tail latency spike in fixture staging",
					ComponentID:           "internal/gateway",
					CandidateSHA:          anchor.CommitSHA,
					SupportingEvidence:    []string{"alert:slo_burn_gateway", "runtime_deploy:gateway-staging"},
					ContradictingEvidence: []string{"verified_proof:rcpt_head_exact passed", "missing_canary_flag_audit"},
					CounterfactualReach:   4,
					Retracted:             true,
					RetractionReason:      "Contradicted by exact-head verified proof and incomplete flag telemetry.",
					TraceChain: []BacktraceStage{
						{StageIndex: 1, StageKind: "alert", Status: "observed", SubjectID: "alert:slo_burn_gateway", Detail: "Gateway p99 > 200ms"},
						{StageIndex: 2, StageKind: "service", Status: "observed", SubjectID: "internal/gateway", Detail: "Correlated component internal/gateway"},
						{StageIndex: 3, StageKind: "deploy_iac_flag", Status: "observed", SubjectID: "deploy:gateway-staging", Detail: "Staging deploy observed; flag diff missing"},
						{StageIndex: 4, StageKind: "commit_ref", Status: "observed", SubjectID: anchor.CommitSHA, Detail: "Commit 22222222bbbb (main)"},
						{StageIndex: 5, StageKind: "decision", Status: "unobserved", Detail: "No linked decision record"},
						{StageIndex: 6, StageKind: "broken_assumption", Status: "unobserved", Detail: "No broken assumption recorded"},
					},
				},
			},
			RetractedBranches:  []string{"hyp:1:22222222bbbb"},
			CounterfactualOnly: true,
			MutatesRepository:  false,
		},
		Worldlines: VerificationFinOpsWorldlines{
			Status:                   "observed",
			NullNeverZero:            true,
			NeutralReporting:         true,
			ZeroEmployeeSurveillance: true,
			VerificationPoints: []VerificationWorldlinePoint{
				{
					CommitSHA:          anchor.CommitSHA,
					HashAlg:            anchor.HashAlg,
					Branch:             anchor.Branch,
					Tag:                anchor.Tag,
					VerifiedChecksU64:  uint64Ptr(18),
					TotalChecksU64:     uint64Ptr(18),
					FlakyRetriesU64:    uint64Ptr(1),
					MutationKilledU64:  uint64Ptr(94),
					MutationTotalU64:   uint64Ptr(100),
					P99LatencyMsU64:    uint64Ptr(42),
					BinarySizeBytesU64: uint64Ptr(14680064),
					ContradictionsU64:  0,
				},
			},
			DRChaosOrbitals: []DRChaosOrbital{
				{OrbitalID: "dr:gateway:prod", TargetService: "gateway", Environment: "prod", FreshnessState: "verified_fresh", LastDrillAt: "2026-12-10T10:00:00Z", Detail: "Region failover drill passed within RTO", Anchor: anchor},
				{OrbitalID: "dr:ledger:prod", TargetService: "ledger", Environment: "prod", FreshnessState: "stale_drill", LastDrillAt: "2026-08-01T10:00:00Z", Detail: "Backup restore drill > 90 days old", Anchor: anchor},
				{OrbitalID: "dr:billing:staging", TargetService: "billing", Environment: "staging", FreshnessState: "never_tested", Detail: "No recorded chaos drill for staging billing", Anchor: anchor},
			},
			FinOpsPoints: []FinOpsCostPoint{
				{
					CommitSHA:                      anchor.CommitSHA,
					HashAlg:                        anchor.HashAlg,
					AgentTokensU64:                 uint64Ptr(184200),
					CIComputeSecondsU64:            uint64Ptr(312),
					CloudSpendMicroUSDU64:          uint64Ptr(42500000),
					CloudSpendDeltaMicroUSDI64:     &deltaSpend,
					VerifiedOutcomesU64:            uint64Ptr(6),
					CostPerVerifiedOutcomeMicroUSD: uint64Ptr(7083333),
					Status:                         "observed",
				},
			},
		},
		AIMLPareto: AIMLParetoLens{
			Status:                  "observed",
			SilentModelRouting:      false,
			AutoPromotionEnabled:    false,
			GrantsReadiness:         false,
			NonOptimalityDisclosure: "AI/ML Pareto points represent explicit tradeoffs among measured quality, latency, and cost on recorded cohorts; Darkmatter performs zero silent model routing and zero automatic promotion.",
			Nodes: []AIMLNode{
				{NodeID: "aiml:dataset:eval", Stage: "dataset", Label: "eval-corpus-v3", ComponentID: "internal/eval", Freshness: "fresh", TaintFlags: []string{}, Anchor: anchor},
				{NodeID: "aiml:embedder:bge", Stage: "embedder", Label: "embedder-v2", ComponentID: "internal/eval", Freshness: "fresh", TaintFlags: []string{}, Anchor: anchor},
				{NodeID: "aiml:vector_index:idx", Stage: "vector_index", Label: "arch-index", ComponentID: "internal/eval", Freshness: "stale_index", TaintFlags: []string{"index_behind_head"}, Anchor: anchor},
				{NodeID: "aiml:prompt_model:pm", Stage: "prompt_model", Label: "triage-prompt-v4", ComponentID: "internal/eval", Freshness: "fresh", TaintFlags: []string{}, Anchor: anchor},
				{NodeID: "aiml:eval_cohort:c1", Stage: "eval_cohort", Label: "cohort-comprehension-v1", ComponentID: "internal/eval", Freshness: "fresh", TaintFlags: []string{}, Anchor: anchor},
			},
			Edges: []AIMLEdge{
				{FromNodeID: "aiml:dataset:eval", ToNodeID: "aiml:embedder:bge", Kind: "feeds"},
				{FromNodeID: "aiml:embedder:bge", ToNodeID: "aiml:vector_index:idx", Kind: "indexes"},
				{FromNodeID: "aiml:vector_index:idx", ToNodeID: "aiml:prompt_model:pm", Kind: "taint_flow"},
				{FromNodeID: "aiml:prompt_model:pm", ToNodeID: "aiml:eval_cohort:c1", Kind: "evaluates"},
			},
			StaleIndexWarnings: []string{"arch-index vector index predates current HEAD commit"},
			ParetoPoints: []AIMLParetoPoint{
				{CandidateID: "cand_fast", Label: "Compact-Tier", QualityScoreBps: uint64Ptr(8400), LatencyMsU64: uint64Ptr(180), CostMicroUSDU64: uint64Ptr(900), EvalCohort: "cohort-comprehension-v1", ParetoOptimal: true, DominatedBy: []string{}},
				{CandidateID: "cand_deep", Label: "Reasoning-Tier", QualityScoreBps: uint64Ptr(9550), LatencyMsU64: uint64Ptr(640), CostMicroUSDU64: uint64Ptr(4200), EvalCohort: "cohort-comprehension-v1", ParetoOptimal: true, DominatedBy: []string{}},
				{CandidateID: "cand_legacy", Label: "Legacy-Tier", QualityScoreBps: uint64Ptr(8100), LatencyMsU64: uint64Ptr(720), CostMicroUSDU64: uint64Ptr(4900), EvalCohort: "cohort-comprehension-v1", ParetoOptimal: false, DominatedBy: []string{"cand_fast", "cand_deep"}},
			},
		},
		ComputeMs: float64(time.Since(started).Microseconds()) / 1000.0,
	}
}
