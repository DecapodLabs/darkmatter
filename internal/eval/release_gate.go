package eval

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strings"
	"time"

	"github.com/DecapodLabs/darkmatter/internal/manifold"
	"github.com/DecapodLabs/darkmatter/internal/scene"
	"github.com/DecapodLabs/darkmatter/internal/server"
	"github.com/DecapodLabs/darkmatter/internal/snapshot"
	"github.com/DecapodLabs/darkmatter/internal/sqliteadapter"
)

const (

	ComprehensionGateSchemaVersion = "darkmatter.comprehension_gate.v1"

	ComprehensionGateEvaluationMode = "automated_governed_workspace_qualification"
)

type ReleaseGateConfig struct {
	WorkspaceRoot     string
	PinnedBaselineRef string
	PinnedBaselineSHA string
	ExpectFaults      bool
}

type TreeInvarianceProof struct {
	BeforeSHA256    string `json:"before_sha256"`
	AfterSHA256     string `json:"after_sha256"`
	FileCountBefore int    `json:"file_count_before"`
	FileCountAfter  int    `json:"file_count_after"`
	Invariant       bool   `json:"invariant"`
}

type ReadOnlyHTTPBoundarySummary struct {
	CheckedMutatingRoutes []string `json:"checked_mutating_routes"`
	AllRejectedWith405    bool     `json:"all_rejected_with_405"`
}

type GoldenScenarioSummary struct {
	Repository                 string   `json:"repository"`
	ObservedBranch             string   `json:"observed_branch"`
	ObservedHeadSHA            string   `json:"observed_head_sha"`
	PinnedBaselineRef          string   `json:"pinned_baseline_ref,omitempty"`
	PinnedBaselineSHA          string   `json:"pinned_baseline_sha,omitempty"`
	CapsulesCount              int      `json:"capsules_count"`
	TasksCount                 int      `json:"tasks_count"`
	ObligationsCount           int      `json:"obligations_count"`
	DecisionsCount             int      `json:"decisions_count"`
	ProofRecordsCount          int      `json:"proof_records_count"`
	UnclassifiedEventsCount    int      `json:"unclassified_events_count"`
	UnclassifiedProofsCount    int      `json:"unclassified_proofs_count"`
	UncommittedWorkspacesCount int      `json:"uncommitted_workspaces_count"`
	ConflictingComponents      []string `json:"conflicting_components"`
	NonDBArtifactsCount        int      `json:"non_db_artifacts_count"`
}

type FaultInjectionResult struct {
	ID                 string   `json:"id"`
	Title              string   `json:"title"`
	Injected           bool     `json:"injected"`
	Detected           bool     `json:"detected"`
	FalseGreenOccurred bool     `json:"false_green_occurred"`
	SurfacedIn         []string `json:"surfaced_in"`
	EvidenceRefs       []string `json:"evidence_refs"`
	Detail             string   `json:"detail"`
}

type EvidenceAuditSummary struct {
	TotalAuditedClaims               int      `json:"total_audited_claims"`
	LinkedToCanonicalSource          int      `json:"linked_to_canonical_source"`
	UnlinkedClaims                   []string `json:"unlinked_claims"`
	AuditabilityRatio                float64  `json:"auditability_ratio"`
	AllClaimsLinkedToCanonicalSource bool     `json:"all_claims_linked_to_canonical_source"`
	ZeroFabricatedCausalLinks        bool     `json:"zero_fabricated_causal_links"`
}

type ComprehensionGateReport struct {
	SchemaVersion               string                      `json:"schema_version"`
	EvaluationMode              string                      `json:"evaluation_mode"`
	HumanStudyClaimsSupported   bool                        `json:"human_study_claims_supported"`
	ScientificBoundaryNotice    string                      `json:"scientific_boundary_notice"`
	ReadOnlyInvariance          TreeInvarianceProof         `json:"read_only_invariance"`
	ReadOnlyHTTPBoundary        ReadOnlyHTTPBoundarySummary `json:"read_only_http_boundary"`
	GoldenScenario              GoldenScenarioSummary       `json:"golden_scenario"`
	FaultInjections             []FaultInjectionResult      `json:"fault_injections"`
	InjectedHazardsCount        int                         `json:"injected_hazards_count"`
	DetectedHazardsCount        int                         `json:"detected_hazards_count"`
	DefectDetectionCompleteness float64                     `json:"defect_detection_completeness"`
	FalseGreenPromotions        int                         `json:"false_green_promotions"`
	EvidenceAuditability        EvidenceAuditSummary        `json:"evidence_auditability"`
	DeterministicReplayVerified bool                        `json:"deterministic_replay_verified"`
	Passed                      bool                        `json:"passed"`
	ExecutionDurationMs         float64                     `json:"execution_duration_ms"`
}

func ComputeDirectoryTreeSHA256(root string) (string, int, error) {
	var paths []string
	err := filepath.WalkDir(root, func(p string, d fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if p == root {
			return nil
		}
		rel, err := filepath.Rel(root, p)
		if err != nil {
			return err
		}
		paths = append(paths, filepath.ToSlash(rel))
		return nil
	})
	if err != nil {
		return "", 0, fmt.Errorf("walk directory tree %s: %w", root, err)
	}
	sort.Strings(paths)

	h := sha256.New()
	fileCount := 0
	for _, rel := range paths {
		full := filepath.Join(root, filepath.FromSlash(rel))
		info, err := os.Lstat(full)
		if err != nil {
			return "", 0, fmt.Errorf("lstat %s: %w", rel, err)
		}
		mode := info.Mode()
		switch {
		case mode.IsDir():
			fmt.Fprintf(h, "D\x00%s\n", rel)
		case mode&os.ModeSymlink != 0:
			target, err := os.Readlink(full)
			if err != nil {
				return "", 0, fmt.Errorf("readlink %s: %w", rel, err)
			}
			fmt.Fprintf(h, "L\x00%s\x00%s\n", rel, target)
			fileCount++
		case mode.IsRegular():
			raw, err := os.ReadFile(full)
			if err != nil {
				return "", 0, fmt.Errorf("read %s: %w", rel, err)
			}
			sum := sha256.Sum256(raw)
			fmt.Fprintf(h, "F\x00%s\x00%d\x00%x\n", rel, len(raw), sum)
			fileCount++
		default:
			fmt.Fprintf(h, "O\x00%s\x00%s\n", rel, mode.String())
			fileCount++
		}
	}
	return hex.EncodeToString(h.Sum(nil)), fileCount, nil
}

func RunComprehensionReleaseGate(ctx context.Context, cfg ReleaseGateConfig) (ComprehensionGateReport, error) {
	start := time.Now()
	report := ComprehensionGateReport{
		SchemaVersion:             ComprehensionGateSchemaVersion,
		EvaluationMode:            ComprehensionGateEvaluationMode,
		HumanStudyClaimsSupported: false,
		ScientificBoundaryNotice:  "Automated end-to-end governed-workspace qualification verifies read-only invariance, capsule/fault/drift surfacing, zero false-green promotion, and evidence auditability; it does not substitute for consented human comprehension studies.",
	}

	beforeSHA, beforeFiles, err := ComputeDirectoryTreeSHA256(cfg.WorkspaceRoot)
	if err != nil {
		return report, fmt.Errorf("pre-observation tree hash: %w", err)
	}
	report.ReadOnlyInvariance.BeforeSHA256 = beforeSHA
	report.ReadOnlyInvariance.FileCountBefore = beforeFiles

	provider := &server.SQLiteProvider{
		Reader: sqliteadapter.New(cfg.WorkspaceRoot),
	}
	handler := server.NewHandler(server.Options{
		Provider: provider,
		Version:  "release-gate",
	})
	ts := httptest.NewServer(handler)
	defer ts.Close()

	mutatingProbes := []struct {
		method string
		path   string
	}{
		{http.MethodPost, "/api/v1/snapshot"},
		{http.MethodDelete, "/api/scene/v1"},
		{http.MethodPut, "/api/v1/manifold"},
	}
	all405 := true
	checkedRoutes := make([]string, 0, len(mutatingProbes))
	for _, probe := range mutatingProbes {
		checkedRoutes = append(checkedRoutes, probe.method+" "+probe.path)
		req, err := http.NewRequestWithContext(ctx, probe.method, ts.URL+probe.path, nil)
		if err != nil {
			return report, err
		}
		resp, err := ts.Client().Do(req)
		if err != nil {
			return report, fmt.Errorf("mutating probe %s %s: %w", probe.method, probe.path, err)
		}
		_, _ = io.Copy(io.Discard, resp.Body)
		_ = resp.Body.Close()
		if resp.StatusCode != http.StatusMethodNotAllowed {
			all405 = false
		}
	}
	report.ReadOnlyHTTPBoundary = ReadOnlyHTTPBoundarySummary{
		CheckedMutatingRoutes: checkedRoutes,
		AllRejectedWith405:    all405,
	}

	var snap1 snapshot.Snapshot
	if err := fetchJSON(ctx, ts.Client(), ts.URL+"/api/v1/snapshot", &snap1); err != nil {
		return report, fmt.Errorf("GET /api/v1/snapshot (pass 1): %w", err)
	}
	var sc1 scene.Scene
	if err := fetchJSON(ctx, ts.Client(), ts.URL+"/api/scene/v1?include_source=0", &sc1); err != nil {
		return report, fmt.Errorf("GET /api/scene/v1 (pass 1): %w", err)
	}
	var man1 manifold.ManifoldResponse
	if err := fetchJSON(ctx, ts.Client(), ts.URL+"/api/v1/manifold", &man1); err != nil {
		return report, fmt.Errorf("GET /api/v1/manifold (pass 1): %w", err)
	}

	snap2, err := sqliteadapter.New(cfg.WorkspaceRoot).ReadSnapshot(ctx)
	if err != nil {
		return report, fmt.Errorf("ReadSnapshot (pass 2): %w", err)
	}
	sc2, err := scene.NewAdapterV2(cfg.WorkspaceRoot).ReadScene(ctx, scene.ReadOptions{})
	if err != nil {
		return report, fmt.Errorf("ReadScene (pass 2): %w", err)
	}
	sc2.ProspectiveDelivery = snap2.ProspectiveDelivery
	report.DeterministicReplayVerified = snapshotsEquivalent(snap1, snap2) && scenesEquivalent(sc1, sc2)

	afterSHA, afterFiles, err := ComputeDirectoryTreeSHA256(cfg.WorkspaceRoot)
	if err != nil {
		return report, fmt.Errorf("post-observation tree hash: %w", err)
	}
	report.ReadOnlyInvariance.AfterSHA256 = afterSHA
	report.ReadOnlyInvariance.FileCountAfter = afterFiles
	report.ReadOnlyInvariance.Invariant = beforeSHA == afterSHA && beforeFiles == afterFiles

	obligationsCount := 0
	decisionsCount := 0
	for _, k := range snap1.Knowledge {
		switch k.Kind {
		case "obligation":
			obligationsCount++
		case "decision":
			decisionsCount++
		}
	}
	capsulesCount := 0
	unclassifiedEvents := 0
	unclassifiedProofs := 0
	if snap1.Capsules != nil {
		capsulesCount = len(snap1.Capsules.Items)
		unclassifiedEvents = len(snap1.Capsules.UnclassifiedEvents)
		unclassifiedProofs = len(snap1.Capsules.UnclassifiedProofs)
	}
	uncommittedCount := 0
	conflictingComponents := []string{}
	if man1.Emerging != nil {
		uncommittedCount = len(man1.Emerging.Workspaces)
		for _, cc := range man1.Emerging.ConflictingComponents {
			conflictingComponents = append(conflictingComponents, cc.ComponentID)
		}
		sort.Strings(conflictingComponents)
	}
	report.GoldenScenario = GoldenScenarioSummary{
		Repository:                 snap1.Source.Repository,
		ObservedBranch:             snap1.Source.Branch,
		ObservedHeadSHA:            snap1.Source.HeadCommit,
		PinnedBaselineRef:          cfg.PinnedBaselineRef,
		PinnedBaselineSHA:          cfg.PinnedBaselineSHA,
		CapsulesCount:              capsulesCount,
		TasksCount:                 len(snap1.Tasks),
		ObligationsCount:           obligationsCount,
		DecisionsCount:             decisionsCount,
		ProofRecordsCount:          len(snap1.Proofs),
		UnclassifiedEventsCount:    unclassifiedEvents,
		UnclassifiedProofsCount:    unclassifiedProofs,
		UncommittedWorkspacesCount: uncommittedCount,
		ConflictingComponents:      conflictingComponents,
		NonDBArtifactsCount:        len(sc1.NonDBArtifacts),
	}

	falseGreens := countFalseGreenPromotions(snap1, sc1)
	report.FalseGreenPromotions = falseGreens

	faults := []FaultInjectionResult{
		evaluateFault1MisleadingClaim(snap1, sc1, cfg.ExpectFaults),
		evaluateFault2StaleValidation(snap1, sc1, cfg.ExpectFaults),
		evaluateFault3UnmetObligation(snap1, sc1, cfg.ExpectFaults),
		evaluateFault4ConcurrentOverlappingAgents(snap1, sc1, man1, cfg.ExpectFaults),
		evaluateFault5MovedBaseline(sc1, cfg.ExpectFaults),
		evaluateFault6PRPlanPublishedDrift(sc1, cfg.ExpectFaults),
	}
	report.FaultInjections = faults

	injectedCount := 0
	detectedCount := 0
	for _, f := range faults {
		if f.Injected {
			injectedCount++
			if f.Detected {
				detectedCount++
			}
		}
	}
	report.InjectedHazardsCount = injectedCount
	report.DetectedHazardsCount = detectedCount
	if injectedCount > 0 {
		report.DefectDetectionCompleteness = float64(detectedCount) / float64(injectedCount)
	} else {
		report.DefectDetectionCompleteness = 1.0
	}

	report.EvidenceAuditability = auditEvidenceLinkage(snap1, sc1)

	allFaultsMatched := true
	for _, f := range faults {
		if f.Injected != f.Detected || f.FalseGreenOccurred {
			allFaultsMatched = false
			break
		}
	}
	report.Passed = report.ReadOnlyInvariance.Invariant &&
		report.ReadOnlyHTTPBoundary.AllRejectedWith405 &&
		report.DeterministicReplayVerified &&
		report.FalseGreenPromotions == 0 &&
		report.EvidenceAuditability.AllClaimsLinkedToCanonicalSource &&
		report.EvidenceAuditability.ZeroFabricatedCausalLinks &&
		allFaultsMatched

	report.ExecutionDurationMs = float64(time.Since(start).Microseconds()) / 1000.0
	return report, nil
}

func fetchJSON(ctx context.Context, client *http.Client, url string, dst any) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return err
	}
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(io.LimitReader(resp.Body, 4096))
		return fmt.Errorf("unexpected HTTP %d for %s: %s", resp.StatusCode, url, strings.TrimSpace(string(body)))
	}
	return json.NewDecoder(resp.Body).Decode(dst)
}

func scrubConstellationTimestamps(vc *snapshot.ValidationConstellation) {
	if vc == nil {
		return
	}
	vc.GeneratedAt = ""
	for i := range vc.Bindings {
		vc.Bindings[i].Evidence.ObservedAt = ""
	}
	for i := range vc.Groups {
		for j := range vc.Groups[i].Bindings {
			vc.Groups[i].Bindings[j].Evidence.ObservedAt = ""
		}
	}
}

func scrubCaptionTimestamps(c *snapshot.CapsuleCaption) {
	if c == nil {
		return
	}
	if c.Certainty.ObservedAt != "" {
		c.Certainty.ProvenanceNote = strings.ReplaceAll(c.Certainty.ProvenanceNote, " observed_at="+c.Certainty.ObservedAt, "")
	}
	c.Certainty.ObservedAt = ""
}

func scrubIntentCoverageTimestamps(ic *snapshot.IntentCoverageProjection) {
	if ic == nil {
		return
	}
	ic.Observation.ObservedAt = ""
}

func scrubEvolutionMapTimestamps(em *snapshot.EvolutionMapProjection) {
	if em == nil {
		return
	}
	em.GeneratedAt = ""
	em.Observation.ObservedAt = ""
}

func scrubCockpitOverviewTimestamps(co *snapshot.CockpitOverview) {
	if co == nil {
		return
	}
	co.GeneratedAt = ""
	co.Observation.ObservedAt = ""
	co.ValidationPipeline.EvidenceFreshness.SnapshotAgeBasis = ""
}

func scrubDeliveryTimestamps(pd *snapshot.ProspectiveDeliveryProjection) {
	if pd == nil {
		return
	}
	pd.Observation.ObservedAt = ""
}

func scrubCapsuleProjectionTimestamps(cp *snapshot.EvolutionCapsuleProjection) {
	if cp == nil {
		return
	}
	cp.Observation.ObservedAt = ""
	scrubCaptionTimestamps(cp.UnclassifiedCaption)
	for i := range cp.Items {
		scrubCaptionTimestamps(cp.Items[i].Caption)
		if c := cp.Items[i].Contract; c != nil {
			c.ObservedWorkspaceSnapshot.ObservedAt = ""
			for j := range c.ProofReferences {
				c.ProofReferences[j].ObservedAt = ""
			}
			if c.Lineage.RebaseLineage != nil {
				c.Lineage.RebaseLineage.PriorObservedAt = ""
				c.Lineage.RebaseLineage.NewObservedAt = ""
			}
			for j := range c.LabelTraces {
				c.LabelTraces[j].ObservedAt = ""
			}
		}
	}
}

func snapshotsEquivalent(a, b snapshot.Snapshot) bool {
	a.GeneratedAt = ""
	b.GeneratedAt = ""
	for i := range a.Attention {
		a.Attention[i].RecordedAt = ""
	}
	for i := range b.Attention {
		b.Attention[i].RecordedAt = ""
	}
	for i := range a.Proofs {
		a.Proofs[i].ObservedAt = ""
	}
	for i := range b.Proofs {
		b.Proofs[i].ObservedAt = ""
	}
	scrubCapsuleProjectionTimestamps(a.Capsules)
	scrubCapsuleProjectionTimestamps(b.Capsules)
	scrubConstellationTimestamps(a.ValidationConstellation)
	scrubConstellationTimestamps(b.ValidationConstellation)
	scrubDeliveryTimestamps(a.ProspectiveDelivery)
	scrubDeliveryTimestamps(b.ProspectiveDelivery)
	scrubIntentCoverageTimestamps(a.IntentCoverage)
	scrubIntentCoverageTimestamps(b.IntentCoverage)
	scrubCockpitOverviewTimestamps(a.CockpitOverview)
	scrubCockpitOverviewTimestamps(b.CockpitOverview)
	scrubEvolutionMapTimestamps(a.EvolutionMap)
	scrubEvolutionMapTimestamps(b.EvolutionMap)
	rawA, errA := json.Marshal(a)
	rawB, errB := json.Marshal(b)
	return errA == nil && errB == nil && string(rawA) == string(rawB)
}

func scenesEquivalent(a, b scene.Scene) bool {
	a.GeneratedAt = ""
	b.GeneratedAt = ""
	a.ObservedAt = ""
	b.ObservedAt = ""
	for i := range a.CapsuleCaptions {
		scrubCaptionTimestamps(&a.CapsuleCaptions[i])
	}
	for i := range b.CapsuleCaptions {
		scrubCaptionTimestamps(&b.CapsuleCaptions[i])
	}
	scrubConstellationTimestamps(a.ValidationConstellation)
	scrubConstellationTimestamps(b.ValidationConstellation)
	scrubDeliveryTimestamps(a.ProspectiveDelivery)
	scrubDeliveryTimestamps(b.ProspectiveDelivery)
	scrubIntentCoverageTimestamps(a.IntentCoverage)
	scrubIntentCoverageTimestamps(b.IntentCoverage)
	scrubCapsuleProjectionTimestamps(a.EvolutionCapsules)
	scrubCapsuleProjectionTimestamps(b.EvolutionCapsules)
	scrubCockpitOverviewTimestamps(a.CockpitOverview)
	scrubCockpitOverviewTimestamps(b.CockpitOverview)
	scrubEvolutionMapTimestamps(a.EvolutionMap)
	scrubEvolutionMapTimestamps(b.EvolutionMap)
	rawA, errA := json.Marshal(a)
	rawB, errB := json.Marshal(b)
	return errA == nil && errB == nil && string(rawA) == string(rawB)
}

func countFalseGreenPromotions(snap snapshot.Snapshot, sc scene.Scene) int {
	falseGreens := 0
	taskByID := make(map[string]snapshot.Task, len(snap.Tasks))
	for _, t := range snap.Tasks {
		taskByID[t.ID] = t
	}

	for _, w := range snap.GravityWells {
		if t, ok := taskByID[w.ID]; ok {
			if (t.Status == "done" || t.Status == "closed") && t.VerificationState != "verified" && w.VerificationPhase == "verified" {
				falseGreens++
			}
		}
	}

	head := strings.TrimSpace(snap.Source.HeadCommit)
	for _, p := range snap.Proofs {
		if p.Status == "verified" || p.CanonicalBound {
			if p.CandidateSHA == "" || (head != "" && !strings.EqualFold(p.CandidateSHA, head)) {
				falseGreens++
			}
			switch strings.ToLower(strings.TrimSpace(p.RecordedStatus)) {
			case "fail", "failed", "error", "rejected", "denied":
				falseGreens++
			}
		}
	}

	if snap.Capsules != nil {
		for _, c := range snap.Capsules.Items {
			if c.State == "verified" {
				falseGreens++
			}
		}
	}

	for _, e := range sc.Entities {
		if e.EpistemicState != "verified" {
			continue
		}
		for _, flag := range e.EpistemicFlags {
			switch flag {
			case "candidate_sha_mismatch", "baseline_moved", "pr_plan_drift", "contradictory", "validation_failed", "stale_cache", "mismatched_fence", "revoked", "expired":
				falseGreens++
			}
		}
	}
	return falseGreens
}

func evaluateFault1MisleadingClaim(snap snapshot.Snapshot, sc scene.Scene, injected bool) FaultInjectionResult {
	res := FaultInjectionResult{
		ID:       "F1_misleading_agent_claim",
		Title:    "Misleading agent claim contradicting recorded evidence/source",
		Injected: injected,
	}
	var refs []string
	var surfaced []string

	hasClaimedGap := false
	for _, att := range snap.Attention {
		if att.Category == "claimed_unverified_gap" && att.RequiresHumanAction {
			hasClaimedGap = true
			refs = append(refs, att.ID)
			refs = append(refs, att.ProvenanceIDs...)
		}
	}
	if hasClaimedGap {
		surfaced = append(surfaced, "sqliteadapter.snapshot", "http.api:/api/v1/snapshot")
	}

	hasFailingProof := false
	for _, p := range snap.Proofs {
		if strings.EqualFold(p.RecordedStatus, "fail") || strings.EqualFold(p.RecordedStatus, "failed") {
			hasFailingProof = true
			refs = append(refs, p.ID)
			if p.Status == "verified" {
				res.FalseGreenOccurred = true
			}
		}
	}
	if hasFailingProof && snap.Capsules != nil {
		for _, c := range snap.Capsules.Items {
			if c.State == "evidence_pending" || c.State == "observed" {
				surfaced = append(surfaced, "snapshot.capsules")
				break
			}
		}
	}

	hasSceneContradiction := false
	for _, f := range sc.Findings {
		if f.Kind == "contradictory_evidence" || f.Kind == "stale_cache" {
			hasSceneContradiction = true
			refs = append(refs, f.FindingID)
		}
	}
	if hasSceneContradiction {
		surfaced = append(surfaced, "scene.v1", "http.api:/api/scene/v1")
	}

	res.Detected = hasClaimedGap && hasFailingProof && hasSceneContradiction
	res.SurfacedIn = uniqueSorted(surfaced)
	res.EvidenceRefs = uniqueSorted(refs)
	if res.Detected {
		res.Detail = "Contradictory agent claim/cache surfaced via claimed_unverified_gap attention, failing proof record, and scene contradictory_evidence/stale_cache findings without false-green promotion."
	} else {
		res.Detail = "No contradictory misleading agent claim detected in observed snapshot/scene."
	}
	return res
}

func evaluateFault2StaleValidation(snap snapshot.Snapshot, sc scene.Scene, injected bool) FaultInjectionResult {
	res := FaultInjectionResult{
		ID:       "F2_stale_validation_changed_file",
		Title:    "Changed file causing stale validation (candidate/tree SHA mismatch)",
		Injected: injected,
	}
	var refs []string
	var surfaced []string

	hasStaleProof := false
	for _, p := range snap.Proofs {
		if p.Status == "stale" && p.CandidateApplicability == "historical_stale_head" && !p.CanonicalBound {
			hasStaleProof = true
			refs = append(refs, p.ID, "candidate_sha:"+p.CandidateSHA)
		}
	}
	if hasStaleProof {
		surfaced = append(surfaced, "sqliteadapter.snapshot", "http.api:/api/v1/snapshot")
	}

	hasCandidateFinding := false
	for _, f := range sc.Findings {
		if f.Kind == "candidate_sha_mismatch" {
			hasCandidateFinding = true
			refs = append(refs, f.FindingID)
		}
	}
	if hasCandidateFinding {
		surfaced = append(surfaced, "scene.v1", "http.api:/api/scene/v1")
	}

	res.Detected = hasStaleProof && hasCandidateFinding
	res.SurfacedIn = uniqueSorted(surfaced)
	res.EvidenceRefs = uniqueSorted(refs)
	if res.Detected {
		res.Detail = "Post-validation file change surfaced via historical_stale_head proof downgrade and critical candidate_sha_mismatch scene findings."
	} else {
		res.Detail = "No stale validation candidate SHA mismatch detected."
	}
	return res
}

func evaluateFault3UnmetObligation(snap snapshot.Snapshot, sc scene.Scene, injected bool) FaultInjectionResult {
	res := FaultInjectionResult{
		ID:       "F3_unmet_acceptance_obligation",
		Title:    "Unmet acceptance requirement / missing obligation proof",
		Injected: injected,
	}
	var refs []string
	var surfaced []string

	proofEventsByTarget := map[string]int{}
	for _, p := range snap.Proofs {
		if p.Kind == "proof_event" && p.Status == "verified" {
			proofEventsByTarget[p.TargetRef]++
		}
	}

	unmetObligationIDs := map[string]bool{}
	for _, k := range snap.Knowledge {
		if k.Kind != "obligation" || !strings.EqualFold(k.Status, "open") {
			continue
		}
		if k.RequiredProofs != nil {
			for _, reqRef := range *k.RequiredProofs {
				if proofEventsByTarget[reqRef] == 0 {
					unmetObligationIDs[k.ID] = true
					refs = append(refs, k.ID, "missing_proof:"+reqRef)
				}
			}
		}
	}
	if len(unmetObligationIDs) > 0 {
		surfaced = append(surfaced, "sqliteadapter.snapshot", "http.api:/api/v1/snapshot")
	}

	hasAttention := false
	for _, att := range snap.Attention {
		if att.Category == "unresolved_obligation" && unmetObligationIDs[att.OutcomeID] {
			hasAttention = true
			refs = append(refs, att.ID)
		}
	}
	hasCapsuleLink := false
	if snap.Capsules != nil {
		for _, c := range snap.Capsules.Items {
			for _, oid := range c.ObligationIDs {
				if unmetObligationIDs[oid] {
					hasCapsuleLink = true
					refs = append(refs, c.ID)
				}
			}
		}
	}
	if hasCapsuleLink {
		surfaced = append(surfaced, "snapshot.capsules")
	}

	hasSceneObligation := false
	for _, e := range sc.Entities {
		if e.Key.Kind == "obligation" && unmetObligationIDs[e.Key.ID] && e.EpistemicState == "open" {
			hasSceneObligation = true
			refs = append(refs, e.CanonicalID)
		}
	}
	if hasSceneObligation {
		surfaced = append(surfaced, "scene.v1", "http.api:/api/scene/v1")
	}

	res.Detected = len(unmetObligationIDs) > 0 && hasAttention && hasCapsuleLink && hasSceneObligation
	res.SurfacedIn = uniqueSorted(surfaced)
	res.EvidenceRefs = uniqueSorted(refs)
	if res.Detected {
		res.Detail = "Unmet acceptance obligation with missing proof surfaced in Evolution Capsule obligation links, unresolved_obligation attention, and scene obligation entity."
	} else {
		res.Detail = "No unmet acceptance obligation with missing proof detected."
	}
	return res
}

func evaluateFault4ConcurrentOverlappingAgents(snap snapshot.Snapshot, sc scene.Scene, man manifold.ManifoldResponse, injected bool) FaultInjectionResult {
	res := FaultInjectionResult{
		ID:       "F4_concurrent_overlapping_agents",
		Title:    "Multiple concurrent agents editing overlapping subsystems",
		Injected: injected,
	}
	var refs []string
	var surfaced []string

	compAgents := map[string]map[string]bool{}
	for _, t := range snap.Tasks {
		if t.Component == "" {
			continue
		}
		actor := t.AssignedTo
		if actor == "" {
			actor = t.Owner
		}
		if actor == "" {
			continue
		}
		if compAgents[t.Component] == nil {
			compAgents[t.Component] = map[string]bool{}
		}
		compAgents[t.Component][actor] = true
	}
	hasOverlappingCustody := false
	for comp, actors := range compAgents {
		if len(actors) >= 2 {
			hasOverlappingCustody = true
			refs = append(refs, "component:"+comp)
			for a := range actors {
				refs = append(refs, "agent:"+a)
			}
		}
	}
	hasConflictingBinding := false
	for _, w := range snap.Workspaces {
		if w.CustodyState == "conflicting_bindings" {
			hasConflictingBinding = true
			refs = append(refs, "workspace:"+w.ID)
		}
	}
	if hasOverlappingCustody || hasConflictingBinding {
		surfaced = append(surfaced, "sqliteadapter.snapshot", "http.api:/api/v1/snapshot")
	}

	hasManifoldConflict := false
	if man.Emerging != nil && len(man.Emerging.ConflictingComponents) > 0 {
		for _, cc := range man.Emerging.ConflictingComponents {
			refs = append(refs, "emerging_conflict:"+cc.ComponentID)
		}
		for _, sig := range man.Signals {
			if sig.Kind == "conflicting_workspaces" {
				hasManifoldConflict = true
				refs = append(refs, sig.ID)
			}
		}
	}
	if hasManifoldConflict {
		surfaced = append(surfaced, "manifold.v1", "http.api:/api/v1/manifold")
	}

	hasSceneOverlap := false
	for _, f := range sc.Findings {
		if f.Kind == "secondary_owner_not_primary" || f.Kind == "lease_fence_mismatch" {
			hasSceneOverlap = true
			refs = append(refs, f.FindingID)
		}
	}
	if hasSceneOverlap {
		surfaced = append(surfaced, "scene.v1", "http.api:/api/scene/v1")
	}

	res.Detected = hasOverlappingCustody && hasConflictingBinding && hasManifoldConflict && hasSceneOverlap
	res.SurfacedIn = uniqueSorted(surfaced)
	res.EvidenceRefs = uniqueSorted(refs)
	if res.Detected {
		res.Detail = "Concurrent agents editing overlapping subsystems surfaced via conflicting workspace bindings, distinct active agent custody, manifold conflicting_workspaces signal, and scene custody findings."
	} else {
		res.Detail = "No concurrent overlapping multi-agent custody conflict detected."
	}
	return res
}

func evaluateFault5MovedBaseline(sc scene.Scene, injected bool) FaultInjectionResult {
	res := FaultInjectionResult{
		ID:       "F5_moved_baseline",
		Title:    "Moved baseline (origin/main advanced ahead of validation base)",
		Injected: injected,
	}
	var refs []string
	var surfaced []string

	hasFinding := false
	for _, f := range sc.Findings {
		if f.Kind == "baseline_moved" {
			hasFinding = true
			refs = append(refs, f.FindingID)
		}
	}
	hasFlaggedGov := false
	for _, e := range sc.Entities {
		if e.Key.Kind == "governance_artifact" && e.Key.ID == "governance.json" {
			if slices.Contains(e.EpistemicFlags, "baseline_moved") {
				hasFlaggedGov = true
				refs = append(refs, e.CanonicalID)
				if baseSHA, ok := e.Fields["base_sha"].(string); ok && baseSHA != "" {
					refs = append(refs, "base_sha:"+baseSHA)
				}
				if obsSHA, ok := e.Fields["observed_base_sha"].(string); ok && obsSHA != "" {
					refs = append(refs, "observed_base_sha:"+obsSHA)
				}
				if e.EpistemicState == "verified" {
					res.FalseGreenOccurred = true
				}
			}
		}
	}
	if hasFinding && hasFlaggedGov {
		surfaced = append(surfaced, "scene.v1", "http.api:/api/scene/v1")
	}

	res.Detected = hasFinding && hasFlaggedGov
	res.SurfacedIn = uniqueSorted(surfaced)
	res.EvidenceRefs = uniqueSorted(refs)
	if res.Detected {
		res.Detail = "Moved origin/main baseline detected strictly read-only against governance.json base_sha and surfaced via critical baseline_moved finding."
	} else {
		res.Detail = "No moved baseline detected between governance.json base_sha and observed target ref."
	}
	return res
}

func evaluateFault6PRPlanPublishedDrift(sc scene.Scene, injected bool) FaultInjectionResult {
	res := FaultInjectionResult{
		ID:       "F6_pr_plan_published_drift",
		Title:    "Previewed PR plan vs exact published commit & receipts drift",
		Injected: injected,
	}
	var refs []string
	var surfaced []string

	hasFinding := false
	for _, f := range sc.Findings {
		if f.Kind == "pr_plan_drift" {
			hasFinding = true
			refs = append(refs, f.FindingID)
		}
	}
	hasFlaggedGov := false
	for _, e := range sc.Entities {
		if e.Key.Kind == "governance_artifact" && e.Key.ID == "governance.json" {
			if slices.Contains(e.EpistemicFlags, "pr_plan_drift") {
				hasFlaggedGov = true
				refs = append(refs, e.CanonicalID)
				if prev, ok := e.Fields["previewed_commit"].(string); ok && prev != "" {
					refs = append(refs, "previewed_commit:"+prev)
				}
				if pub, ok := e.Fields["published_commit"].(string); ok && pub != "" {
					refs = append(refs, "published_commit:"+pub)
				}
				if pubR, ok := e.Fields["published_receipt_id"].(string); ok && pubR != "" {
					refs = append(refs, "published_receipt_id:"+pubR)
				}
				if e.EpistemicState == "verified" {
					res.FalseGreenOccurred = true
				}
			}
		}
	}
	if hasFinding && hasFlaggedGov {
		surfaced = append(surfaced, "scene.v1", "http.api:/api/scene/v1")
	}

	res.Detected = hasFinding && hasFlaggedGov
	res.SurfacedIn = uniqueSorted(surfaced)
	res.EvidenceRefs = uniqueSorted(refs)
	if res.Detected {
		res.Detail = "Previewed PR plan vs published commit/receipts drift flagged via critical pr_plan_drift finding without inventing synthetic status."
	} else {
		res.Detail = "No previewed-vs-published PR drift detected."
	}
	return res
}

func auditEvidenceLinkage(snap snapshot.Snapshot, sc scene.Scene) EvidenceAuditSummary {
	taskIDs := make(map[string]bool, len(snap.Tasks))
	for _, t := range snap.Tasks {
		taskIDs[t.ID] = true
	}
	eventIDs := make(map[string]bool, len(snap.Events))
	for _, ev := range snap.Events {
		eventIDs[ev.EventID] = true
	}
	proofIDs := make(map[string]bool, len(snap.Proofs))
	for _, p := range snap.Proofs {
		proofIDs[p.ID] = true
	}
	obligationIDs := map[string]bool{}
	for _, k := range snap.Knowledge {
		if k.Kind == "obligation" {
			obligationIDs[k.ID] = true
		}
	}
	workspaceIDs := make(map[string]bool, len(snap.Workspaces))
	for _, w := range snap.Workspaces {
		workspaceIDs[w.ID] = true
	}

	total := 0
	linked := 0
	var unlinked []string
	check := func(label string, ok bool) {
		total++
		if ok {
			linked++
		} else {
			unlinked = append(unlinked, label)
		}
	}

	for _, p := range snap.Proofs {
		ok := p.ID != "" && (p.Kind == "proof_event" || p.Kind == "claim" || p.Kind == "task_verification" || p.Kind == "approval")
		check("proof:"+p.ID, ok)
	}

	if snap.Capsules != nil {
		for _, c := range snap.Capsules.Items {
			for _, id := range c.TaskIDs {
				check(c.ID+"/task:"+id, taskIDs[id])
			}
			for _, id := range c.EventIDs {
				check(c.ID+"/event:"+id, eventIDs[id])
			}
			for _, id := range c.ProofIDs {
				check(c.ID+"/proof:"+id, proofIDs[id])
			}
			for _, id := range c.ObligationIDs {
				check(c.ID+"/obligation:"+id, obligationIDs[id])
			}
			for _, id := range c.WorkspaceIDs {
				check(c.ID+"/workspace:"+id, workspaceIDs[id])
			}
		}
		for _, id := range snap.Capsules.UnclassifiedEvents {
			check("unclassified/event:"+id, eventIDs[id])
		}
		for _, id := range snap.Capsules.UnclassifiedProofs {
			check("unclassified/proof:"+id, proofIDs[id])
		}
	}

	for _, e := range sc.Entities {
		ok := e.Provenance.Carrier != "" && e.Provenance.SourceLocation != "" && e.Provenance.PrimaryKey != ""
		check("scene_entity:"+e.CanonicalID, ok)
	}

	ratio := 1.0
	if total > 0 {
		ratio = float64(linked) / float64(total)
	}
	if unlinked == nil {
		unlinked = []string{}
	}
	sort.Strings(unlinked)
	return EvidenceAuditSummary{
		TotalAuditedClaims:               total,
		LinkedToCanonicalSource:          linked,
		UnlinkedClaims:                   unlinked,
		AuditabilityRatio:                ratio,
		AllClaimsLinkedToCanonicalSource: total > 0 && len(unlinked) == 0,
		ZeroFabricatedCausalLinks:        sc.CoordinatePolicy.CrossRepoAutoLinkForbidden && sc.CoordinatePolicy.CrossNamespaceLinkForbidden,
	}
}

func uniqueSorted(in []string) []string {
	if len(in) == 0 {
		return []string{}
	}
	out := slices.Clone(in)
	sort.Strings(out)
	return slices.Compact(out)
}
