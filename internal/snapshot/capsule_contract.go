package snapshot

import (
	"crypto/sha256"
	"fmt"
	"slices"
	"sort"
	"strings"
)

const EvolutionCapsuleContractSchema = "darkmatter.evolution_capsule_contract.v1"

type CapsuleLifecycleState string

const (
	CapsuleStateDraftProposed   CapsuleLifecycleState = "draft_proposed"
	CapsuleStateObserved        CapsuleLifecycleState = "observed"
	CapsuleStateEvidencePending CapsuleLifecycleState = "evidence_pending"
	CapsuleStateProven          CapsuleLifecycleState = "proven"
	CapsuleStateContradicted    CapsuleLifecycleState = "contradicted"
	CapsuleStateStale           CapsuleLifecycleState = "stale"
	CapsuleStateSuperseded      CapsuleLifecycleState = "superseded"
)

var validCapsuleLifecycleStates = []CapsuleLifecycleState{
	CapsuleStateDraftProposed,
	CapsuleStateObserved,
	CapsuleStateEvidencePending,
	CapsuleStateProven,
	CapsuleStateContradicted,
	CapsuleStateStale,
	CapsuleStateSuperseded,
}

func IsValidCapsuleLifecycleState(state CapsuleLifecycleState) bool {
	return slices.Contains(validCapsuleLifecycleStates, state)
}

var validOutcomeCategories = map[string]bool{
	"capability":   true,
	"behavior":     true,
	"contract":     true,
	"architecture": true,
	"safety":       true,
	"migration":    true,
	"regression":   true,
	"validation":   true,
}

type CapsuleBaseline struct {
	Ref       string `json:"ref,omitempty"`
	Commit    string `json:"commit,omitempty"`
	TreeSHA   string `json:"tree_sha,omitempty"`
	SourceRef string `json:"source_ref,omitempty"`
}

type ObservedWorkspaceSnapshot struct {
	Repository     string   `json:"repository"`
	CheckoutID     string   `json:"checkout_id,omitempty"`
	Branch         string   `json:"branch,omitempty"`
	HeadCommit     string   `json:"head_commit,omitempty"`
	Watermark      string   `json:"watermark"`
	ObservedAt     string   `json:"observed_at"`
	Freshness      string   `json:"freshness"`
	WorkspaceIDs   []string `json:"workspace_ids"`
	WorktreeDirty  *bool    `json:"worktree_dirty,omitempty"`
	StagedFiles    []string `json:"staged_files,omitempty"`
	UnstagedFiles  []string `json:"unstaged_files,omitempty"`
	UntrackedFiles []string `json:"untracked_files,omitempty"`
	MissingFiles   []string `json:"missing_files,omitempty"`
	Consistency    string   `json:"consistency"`
}

type OriginatingRequestRef struct {
	ID         string `json:"id"`
	Kind       string `json:"kind"`
	Title      string `json:"title"`
	Provenance string `json:"provenance,omitempty"`
	SourceRef  string `json:"source_ref"`
}

type CapsuleObligationRef struct {
	ID             string   `json:"id"`
	Title          string   `json:"title"`
	Status         string   `json:"status"`
	Provenance     string   `json:"provenance,omitempty"`
	RequiredProofs []string `json:"required_proofs,omitempty"`
	SourceRef      string   `json:"source_ref"`
}

type CapsuleAgentRef struct {
	AgentID          string `json:"agent_id"`
	Status           string `json:"status"`
	TrustLevel       string `json:"trust_level,omitempty"`
	CurrentTaskID    string `json:"current_task_id,omitempty"`
	CurrentTaskTitle string `json:"current_task_title,omitempty"`
	WorkspaceBranch  string `json:"workspace_branch,omitempty"`
	LeaseExpiresAt   string `json:"lease_expires_at,omitempty"`
}

type CapsuleObjectiveRef struct {
	TaskID     string `json:"task_id"`
	Title      string `json:"title"`
	AgentID    string `json:"agent_id,omitempty"`
	Status     string `json:"status"`
	LeaseState string `json:"lease_state,omitempty"`
}

type CapsuleAgentCustody struct {
	PrimaryCustodian string                `json:"primary_custodian,omitempty"`
	CustodyState     string                `json:"custody_state"`
	Agents           []CapsuleAgentRef     `json:"agents"`
	Objectives       []CapsuleObjectiveRef `json:"objectives"`
}

type ImpactedContractRef struct {
	ID        string `json:"id"`
	Kind      string `json:"kind"`
	Name      string `json:"name"`
	Basis     string `json:"basis"`
	SourceRef string `json:"source_ref"`
}

type CapsuleSourceAnchor struct {
	AnchorID   string   `json:"anchor_id"`
	Path       string   `json:"path,omitempty"`
	Symbol     string   `json:"symbol,omitempty"`
	Component  string   `json:"component,omitempty"`
	CommitSHA  string   `json:"commit_sha,omitempty"`
	Status     string   `json:"status"`
	SourceRef  string   `json:"source_ref"`
	TaskIDs    []string `json:"task_ids,omitempty"`
	OutcomeIDs []string `json:"outcome_ids,omitempty"`
}

type CapsuleFileLink struct {
	Path                 string   `json:"path"`
	Status               string   `json:"status"`
	OutcomeIDs           []string `json:"outcome_ids"`
	SharedAcrossOutcomes bool     `json:"shared_across_outcomes"`
	SourceRef            string   `json:"source_ref"`
}

type CapsuleOutcomeRelation struct {
	CapsuleID    string   `json:"capsule_id"`
	RelationKind string   `json:"relation_kind"`
	SharedFiles  []string `json:"shared_files,omitempty"`
	SourceRefs   []string `json:"source_refs"`
}

type CapsuleOverlapRef struct {
	CapsuleID         string   `json:"capsule_id"`
	Title             string   `json:"title"`
	OverlapKinds      []string `json:"overlap_kinds"`
	SharedFiles       []string `json:"shared_files,omitempty"`
	SharedComponents  []string `json:"shared_components,omitempty"`
	SharedObligations []string `json:"shared_obligations,omitempty"`
	SourceRefs        []string `json:"source_refs"`
}

type CapsuleProofRef struct {
	ProofID                string `json:"proof_id"`
	Kind                   string `json:"kind"`
	RecordedStatus         string `json:"recorded_status"`
	Applicability          string `json:"applicability"`
	CanonicalBound         bool   `json:"canonical_bound"`
	CandidateSHA           string `json:"candidate_sha,omitempty"`
	CandidateApplicability string `json:"candidate_applicability,omitempty"`
	BaseSHA                string `json:"base_sha,omitempty"`
	TreeSHA                string `json:"tree_sha,omitempty"`
	ReceiptID              string `json:"receipt_id,omitempty"`
	ObservedAt             string `json:"observed_at,omitempty"`
	RecordedAt             string `json:"recorded_at,omitempty"`
	Summary                string `json:"summary,omitempty"`
	Stance                 string `json:"stance"`
}

type CapsuleContradiction struct {
	ContradictionID   string   `json:"contradiction_id"`
	Summary           string   `json:"summary"`
	SupportingRefs    []string `json:"supporting_refs"`
	ContradictingRefs []string `json:"contradicting_refs"`
	SourceRefs        []string `json:"source_refs"`
}

type CapsuleClaimConfidence struct {
	Level                 string   `json:"level"`
	ProvenCount           int      `json:"proven_count"`
	PendingCount          int      `json:"pending_count"`
	StaleCount            int      `json:"stale_count"`
	ContradictingCount    int      `json:"contradicting_count"`
	UnmetObligationCount  int      `json:"unmet_obligation_count"`
	UnknownFieldCount     int      `json:"unknown_field_count"`
	Rationale             string   `json:"rationale"`
	BasisRefs             []string `json:"basis_refs"`
}

type UnknownFieldDisclosure struct {
	Field      string   `json:"field"`
	Reason     string   `json:"reason"`
	Detail     string   `json:"detail"`
	SourceRefs []string `json:"source_refs"`
}

type CapsuleRebaseLineage struct {
	BaselineRef         string   `json:"baseline_ref,omitempty"`
	PriorBaselineCommit string   `json:"prior_baseline_commit"`
	NewBaselineCommit   string   `json:"new_baseline_commit"`
	PriorBaselineTree   string   `json:"prior_baseline_tree,omitempty"`
	NewBaselineTree     string   `json:"new_baseline_tree,omitempty"`
	BaselineChanged     bool     `json:"baseline_changed"`
	PriorObservedAt     string   `json:"prior_observed_at,omitempty"`
	NewObservedAt       string   `json:"new_observed_at,omitempty"`
	SourceRefs          []string `json:"source_refs"`
}

type CapsuleLineage struct {
	StableKey      string                `json:"stable_key"`
	ParentIDs      []string              `json:"parent_ids"`
	SplitFrom      []string              `json:"split_from"`
	MergedFrom     []string              `json:"merged_from"`
	SupersededBy   string                `json:"superseded_by,omitempty"`
	ReworkCount    int                   `json:"rework_count"`
	RebaseLineage  *CapsuleRebaseLineage `json:"rebase_lineage,omitempty"`
	ProvenanceRefs []string              `json:"provenance_refs"`
}

type LabelSourceTrace struct {
	LabelField     string `json:"label_field"`
	DisplayedValue string `json:"displayed_value"`
	SourceKind     string `json:"source_kind"`
	SourceID       string `json:"source_id"`
	SourceRevision string `json:"source_revision,omitempty"`
	ObservedAt     string `json:"observed_at,omitempty"`
	Authority      string `json:"authority"`
}

type CapsuleLineageHint struct {
	Kind       string   `json:"kind"`
	TargetRef  string   `json:"target_ref"`
	RelatedRef string   `json:"related_ref"`
	SourceRef  string   `json:"source_ref"`
}

type CapsuleBuildOptions struct {
	Previous          *EvolutionCapsuleProjection
	Baseline          *CapsuleBaseline
	WorkspaceSnapshot *ObservedWorkspaceSnapshot
	FileAnchors       []CapsuleSourceAnchor
	LineageHints      []CapsuleLineageHint
}

type EvolutionCapsuleContract struct {
	CapsuleID                 string                    `json:"capsule_id"`
	SchemaVersion             string                    `json:"schema_version"`
	ContractVersion           int                       `json:"contract_version"`
	PresentationOnly          bool                      `json:"presentation_only"`
	GovernsAcceptance         bool                      `json:"governs_acceptance"`
	Title                     string                    `json:"title"`
	Caption                   string                    `json:"caption"`
	RecordedCaptions          []string                  `json:"recorded_captions,omitempty"`
	OutcomeCategory           string                    `json:"outcome_category"`
	LifecycleState            CapsuleLifecycleState     `json:"lifecycle_state"`
	LifecycleReason           string                    `json:"lifecycle_reason"`
	OriginatingRequests       []OriginatingRequestRef   `json:"originating_requests"`
	Obligations               []CapsuleObligationRef    `json:"obligations"`
	BaselineRef               string                    `json:"baseline_ref,omitempty"`
	BaselineCommit            string                    `json:"baseline_commit"`
	BaselineTree              string                    `json:"baseline_tree"`
	ObservedWorkspaceSnapshot ObservedWorkspaceSnapshot `json:"observed_workspace_snapshot"`
	AgentCustody              CapsuleAgentCustody       `json:"agent_custody"`
	ImpactedContracts         []ImpactedContractRef     `json:"impacted_contracts"`
	SourceAnchors             []CapsuleSourceAnchor     `json:"source_anchors"`
	FileLinks                 []CapsuleFileLink         `json:"file_links"`
	RelatedOutcomes           []CapsuleOutcomeRelation  `json:"related_outcomes"`
	OverlappingOutcomes       []CapsuleOverlapRef       `json:"overlapping_outcomes"`
	ProofReferences           []CapsuleProofRef         `json:"proof_references"`
	Contradictions            []CapsuleContradiction    `json:"contradictions,omitempty"`
	ClaimConfidence           CapsuleClaimConfidence    `json:"claim_confidence"`
	UnknownFields             []UnknownFieldDisclosure  `json:"unknown_fields"`
	Lineage                   CapsuleLineage            `json:"lineage"`
	LabelTraces               []LabelSourceTrace        `json:"label_traces"`
}

func ValidateCapsuleLabelTraces(c EvolutionCapsuleContract) []string {
	var errs []string
	if c.SchemaVersion != EvolutionCapsuleContractSchema {
		errs = append(errs, fmt.Sprintf("schema_version=%q, want %q", c.SchemaVersion, EvolutionCapsuleContractSchema))
	}
	if !c.PresentationOnly || c.GovernsAcceptance {
		errs = append(errs, "contract must remain presentation_only=true and governs_acceptance=false")
	}
	if !IsValidCapsuleLifecycleState(c.LifecycleState) {
		errs = append(errs, fmt.Sprintf("invalid lifecycle_state=%q", c.LifecycleState))
	}

	tracesByField := make(map[string][]LabelSourceTrace, len(c.LabelTraces))
	for i, tr := range c.LabelTraces {
		if strings.TrimSpace(tr.LabelField) == "" {
			errs = append(errs, fmt.Sprintf("label_traces[%d] missing label_field", i))
			continue
		}
		if strings.TrimSpace(tr.DisplayedValue) == "" {
			errs = append(errs, fmt.Sprintf("label_traces[%s] missing displayed_value", tr.LabelField))
		}
		if strings.TrimSpace(tr.SourceKind) == "" {
			errs = append(errs, fmt.Sprintf("label_traces[%s] missing source_kind", tr.LabelField))
		}
		if strings.TrimSpace(tr.SourceID) == "" {
			errs = append(errs, fmt.Sprintf("label_traces[%s] missing source_id", tr.LabelField))
		}
		if strings.TrimSpace(tr.Authority) == "" {
			errs = append(errs, fmt.Sprintf("label_traces[%s] missing authority", tr.LabelField))
		}
		tracesByField[tr.LabelField] = append(tracesByField[tr.LabelField], tr)
	}

	requireTrace := func(field, expectedVal string) {
		trs := tracesByField[field]
		if len(trs) == 0 {
			errs = append(errs, fmt.Sprintf("missing label_trace for %q", field))
			return
		}
		if expectedVal != "" {
			matched := false
			for _, tr := range trs {
				if tr.DisplayedValue == expectedVal {
					matched = true
					break
				}
			}
			if !matched {
				errs = append(errs, fmt.Sprintf("label_trace for %q does not match displayed value %q", field, expectedVal))
			}
		}
	}

	requireTrace("title", c.Title)
	requireTrace("caption", c.Caption)
	requireTrace("lifecycle_state", string(c.LifecycleState))
	requireTrace("outcome_category", c.OutcomeCategory)
	requireTrace("claim_confidence", c.ClaimConfidence.Level)
	requireTrace("agent_custody", c.AgentCustody.CustodyState)

	if c.BaselineCommit != "" {
		requireTrace("baseline_commit", c.BaselineCommit)
	}
	for _, fl := range c.FileLinks {
		requireTrace("file_links:"+fl.Path, fl.Path+" ("+fl.Status+")")
	}
	for _, ov := range c.OverlappingOutcomes {
		requireTrace("overlapping_outcomes:"+ov.CapsuleID, ov.Title)
	}
	for _, unk := range c.UnknownFields {
		requireTrace("unknown_fields:"+unk.Field, unk.Reason)
	}
	for _, con := range c.Contradictions {
		requireTrace("contradictions:"+con.ContradictionID, con.Summary)
	}
	if len(c.Lineage.SplitFrom) > 0 {
		requireTrace("lineage.split_from", strings.Join(c.Lineage.SplitFrom, ","))
	}
	if len(c.Lineage.MergedFrom) > 0 {
		requireTrace("lineage.merged_from", strings.Join(c.Lineage.MergedFrom, ","))
	}
	if c.Lineage.SupersededBy != "" {
		requireTrace("lineage.superseded_by", c.Lineage.SupersededBy)
	}
	if c.Lineage.RebaseLineage != nil && c.Lineage.RebaseLineage.BaselineChanged {
		requireTrace("lineage.rebase", c.Lineage.RebaseLineage.PriorBaselineCommit+" -> "+c.Lineage.RebaseLineage.NewBaselineCommit)
	}
	return errs
}

func deterministicCapsuleID(repository, kind, anchor string) string {
	sum := sha256.Sum256([]byte(repository + "\x00" + kind + "\x00" + anchor))
	return fmt.Sprintf("capsule:%x", sum[:12])
}

func stableCapsuleKey(repository, kind, anchor string) string {
	return fmt.Sprintf("%s|%s:%s", strings.TrimSpace(repository), strings.TrimSpace(kind), strings.TrimSpace(anchor))
}

func resolveSnapshotBaseline(s *Snapshot, opts CapsuleBuildOptions) (ref, commit, tree, sourceRef string) {
	if opts.Baseline != nil {
		ref = strings.TrimSpace(opts.Baseline.Ref)
		commit = strings.TrimSpace(opts.Baseline.Commit)
		tree = strings.TrimSpace(opts.Baseline.TreeSHA)
		sourceRef = strings.TrimSpace(opts.Baseline.SourceRef)
		if sourceRef == "" && (commit != "" || tree != "" || ref != "") {
			sourceRef = "options:baseline"
		}
	}
	if commit == "" && s.Source.FixtureBaseline != nil && strings.TrimSpace(s.Source.FixtureBaseline.Commit) != "" {
		commit = strings.TrimSpace(s.Source.FixtureBaseline.Commit)
		if ref == "" {
			ref = strings.TrimSpace(s.Source.FixtureBaseline.Ref)
		}
		if sourceRef == "" {
			sourceRef = "source:fixture_baseline"
		}
	}

	if commit == "" || tree == "" {
		evCommits := map[string]string{}
		evTrees := map[string]string{}
		for _, ev := range s.Events {
			if bc, ok := payloadString(ev.Payload, "baseline_commit"); ok && bc != "" {
				evCommits[bc] = ev.EventID
			}
			if bt, ok := payloadString(ev.Payload, "baseline_tree"); ok && bt != "" {
				evTrees[bt] = ev.EventID
			}
		}
		if commit == "" && len(evCommits) == 1 {
			for k, evID := range evCommits {
				commit = k
				if sourceRef == "" {
					sourceRef = "event:" + evID
				}
			}
		}
		if tree == "" && len(evTrees) == 1 {
			for k, evID := range evTrees {
				tree = k
				if sourceRef == "" {
					sourceRef = "event:" + evID
				}
			}
		}
	}
	return ref, commit, tree, sourceRef
}

func payloadString(m map[string]any, key string) (string, bool) {
	if len(m) == 0 {
		return "", false
	}
	raw, ok := m[key]
	if !ok || raw == nil {
		return "", false
	}
	s, ok := raw.(string)
	if !ok {
		return "", false
	}
	return strings.TrimSpace(s), true
}

func payloadStringSlice(m map[string]any, key string) []string {
	if len(m) == 0 {
		return nil
	}
	raw, ok := m[key]
	if !ok || raw == nil {
		return nil
	}
	switch v := raw.(type) {
	case []string:
		out := make([]string, 0, len(v))
		for _, item := range v {
			if trimmed := strings.TrimSpace(item); trimmed != "" {
				out = append(out, trimmed)
			}
		}
		return sortedCapsuleRefs(out)
	case []any:
		out := make([]string, 0, len(v))
		for _, item := range v {
			if str, ok := item.(string); ok {
				if trimmed := strings.TrimSpace(str); trimmed != "" {
					out = append(out, trimmed)
				}
			}
		}
		return sortedCapsuleRefs(out)
	case string:
		if trimmed := strings.TrimSpace(v); trimmed != "" {
			return []string{trimmed}
		}
	}
	return nil
}

func normalizeProofStance(p Proof, observedHead, baselineCommit string) (applicability, stance string) {
	app := strings.TrimSpace(p.Applicability)
	status := strings.ToLower(strings.TrimSpace(p.Status))
	recStatus := strings.ToLower(strings.TrimSpace(p.RecordedStatus))
	kind := strings.ToLower(strings.TrimSpace(p.Kind))
	candApp := strings.ToLower(strings.TrimSpace(p.CandidateApplicability))

	if kind == "contradiction" || app == "failed" || status == "failed" || recStatus == "failed" || status == "refuted" || status == "contradicted" {
		if app == "" {
			app = "failed"
		}
		return app, "contradicting"
	}

	switch kind {
	case "approval":
		if app == "" {
			app = "approval_only"
		}
		return app, "unqualified"
	case "claim":
		if app == "" {
			app = "claim_only"
		}
		return app, "pending"
	case "health_cache":
		if app == "" {
			app = "health_cache_only"
		}
		if status == "stale" {
			return app, "stale"
		}
		return app, "unqualified"
	}

	if app == "historical_stale_head" || status == "stale" || recStatus == "stale" {
		if app == "" {
			app = "historical_stale_head"
		}
		return app, "stale"
	}
	if p.CandidateSHA != "" && observedHead != "" && p.CandidateSHA != observedHead {
		if app == "" || app == "current_verified" {
			app = "historical_stale_head"
		}
		return app, "stale"
	}
	if p.BaseSHA != "" && baselineCommit != "" && p.BaseSHA != baselineCommit {
		if app == "" || app == "current_verified" {
			app = "historical_stale_head"
		}
		return app, "stale"
	}

	if candApp == "unknown" || app == "unknown_binding" || app == "pending" || status == "pending" || status == "unverified" {
		if app == "" {
			app = "unknown_binding"
		}
		return app, "pending"
	}

	if status == "verified" {
		if app == "current_verified" {
			return app, "supporting"
		}
		if p.CanonicalBound && p.CandidateSHA != "" && observedHead != "" && p.CandidateSHA == observedHead {
			return "current_verified", "supporting"
		}
		if app == "" {
			app = "unknown_binding"
		}
		return app, "pending"
	}

	if app == "" {
		app = "unknown_binding"
	}
	return app, "unqualified"
}

func isUnmetObligationStatus(status string) bool {
	switch strings.ToLower(strings.TrimSpace(status)) {
	case "met", "satisfied", "waived", "closed", "resolved":
		return false
	default:
		return true
	}
}

func sortLabelTraces(traces []LabelSourceTrace) []LabelSourceTrace {
	sort.Slice(traces, func(i, j int) bool {
		if traces[i].LabelField != traces[j].LabelField {
			return traces[i].LabelField < traces[j].LabelField
		}
		if traces[i].SourceKind != traces[j].SourceKind {
			return traces[i].SourceKind < traces[j].SourceKind
		}
		if traces[i].SourceID != traces[j].SourceID {
			return traces[i].SourceID < traces[j].SourceID
		}
		return traces[i].DisplayedValue < traces[j].DisplayedValue
	})
	return slices.Compact(traces)
}

func sortUnknownFields(items []UnknownFieldDisclosure) []UnknownFieldDisclosure {
	for i := range items {
		items[i].SourceRefs = sortedCapsuleRefs(items[i].SourceRefs)
	}
	sort.Slice(items, func(i, j int) bool {
		if items[i].Field != items[j].Field {
			return items[i].Field < items[j].Field
		}
		if items[i].Reason != items[j].Reason {
			return items[i].Reason < items[j].Reason
		}
		return items[i].Detail < items[j].Detail
	})
	out := make([]UnknownFieldDisclosure, 0, len(items))
	for _, it := range items {
		if len(out) > 0 && out[len(out)-1].Field == it.Field && out[len(out)-1].Reason == it.Reason {
			out[len(out)-1].SourceRefs = sortedCapsuleRefs(append(out[len(out)-1].SourceRefs, it.SourceRefs...))
			continue
		}
		out = append(out, it)
	}
	return out
}

func sortImpactedContracts(items []ImpactedContractRef) []ImpactedContractRef {
	sort.Slice(items, func(i, j int) bool {
		if items[i].ID != items[j].ID {
			return items[i].ID < items[j].ID
		}
		if items[i].Kind != items[j].Kind {
			return items[i].Kind < items[j].Kind
		}
		return items[i].SourceRef < items[j].SourceRef
	})
	out := make([]ImpactedContractRef, 0, len(items))
	for _, it := range items {
		if len(out) > 0 && out[len(out)-1].ID == it.ID && out[len(out)-1].Kind == it.Kind {
			continue
		}
		out = append(out, it)
	}
	return out
}

func sortSourceAnchors(items []CapsuleSourceAnchor) []CapsuleSourceAnchor {
	for i := range items {
		items[i].TaskIDs = sortedCapsuleRefs(items[i].TaskIDs)
		items[i].OutcomeIDs = sortedCapsuleRefs(items[i].OutcomeIDs)
	}
	sort.Slice(items, func(i, j int) bool {
		if items[i].Path != items[j].Path {
			return items[i].Path < items[j].Path
		}
		if items[i].AnchorID != items[j].AnchorID {
			return items[i].AnchorID < items[j].AnchorID
		}
		return items[i].SourceRef < items[j].SourceRef
	})
	return items
}

func mergeAnchorStatus(a, b string) string {

	if a == "missing" || b == "missing" {
		return "missing"
	}
	if a == "present" || b == "present" {
		return "present"
	}
	return "unverified"
}

func buildCapsuleContractCaption(title string, state CapsuleLifecycleState, confidence CapsuleClaimConfidence, taskCount, fileCount, overlapCount, unknownCount int) string {
	parts := []string{
		title,
		"state=" + string(state),
		"confidence=" + confidence.Level,
		fmt.Sprintf("%d tasks", taskCount),
	}
	if fileCount > 0 {
		parts = append(parts, fmt.Sprintf("%d files", fileCount))
	}
	if overlapCount > 0 {
		parts = append(parts, fmt.Sprintf("%d overlapping outcomes", overlapCount))
	}
	if unknownCount > 0 {
		parts = append(parts, fmt.Sprintf("%d unknown fields", unknownCount))
	}
	return strings.Join(parts, " | ")
}

type capsuleLineageAcc struct {
	parentIDs      []string
	splitFrom      []string
	mergedFrom     []string
	supersededBy   string
	reworkCount    int
	rebaseLineage  *CapsuleRebaseLineage
	provenanceRefs []string
	extraRelations []CapsuleOutcomeRelation
}

func applyStableCapsuleContinuity(
	s *Snapshot,
	groups []*EvolutionCapsule,
	opts CapsuleBuildOptions,
	prevContracts map[string]*EvolutionCapsuleContract,
	prevBaseline CapsuleBaseline,
	baselineRef, baselineCommit, baselineTree, baselineSourceRef string,
) map[string]*capsuleLineageAcc {
	accByID := make(map[string]*capsuleLineageAcc, len(groups))
	for _, g := range groups {
		accByID[g.ID] = &capsuleLineageAcc{
			parentIDs:      []string{},
			splitFrom:      []string{},
			mergedFrom:     []string{},
			provenanceRefs: []string{},
			extraRelations: []CapsuleOutcomeRelation{},
		}
	}

	groupByTask := make(map[string]*EvolutionCapsule, len(s.Tasks))
	groupByIntent := make(map[string]*EvolutionCapsule, len(groups))
	groupByID := make(map[string]*EvolutionCapsule, len(groups))
	for _, g := range groups {
		groupByID[g.ID] = g
		if g.IntentAnchor != "" {
			groupByIntent[g.IntentAnchor] = g
		}
		for _, tid := range g.TaskIDs {
			groupByTask[tid] = g
		}
	}

	if opts.Previous != nil && len(opts.Previous.Items) > 0 {
		prevByID := make(map[string]EvolutionCapsule, len(opts.Previous.Items))
		prevByTask := make(map[string][]string)
		for _, prev := range opts.Previous.Items {
			prevByID[prev.ID] = prev
			for _, tid := range prev.TaskIDs {
				prevByTask[tid] = append(prevByTask[tid], prev.ID)
			}
		}

		prevToCurr := make(map[string][]string)
		currToPrev := make(map[string][]string)
		for _, g := range groups {
			matchedPrev := []string{}
			if _, exact := prevByID[g.ID]; exact {
				matchedPrev = append(matchedPrev, g.ID)
			}
			for _, tid := range g.TaskIDs {
				matchedPrev = append(matchedPrev, prevByTask[tid]...)
			}
			matchedPrev = sortedCapsuleRefs(matchedPrev)
			if len(matchedPrev) > 0 {
				currToPrev[g.ID] = matchedPrev
				for _, pid := range matchedPrev {
					prevToCurr[pid] = append(prevToCurr[pid], g.ID)
				}
			}
		}
		for pid := range prevToCurr {
			prevToCurr[pid] = sortedCapsuleRefs(prevToCurr[pid])
		}

		for _, g := range groups {
			prevIDs := currToPrev[g.ID]
			if len(prevIDs) != 1 {
				continue
			}
			pid := prevIDs[0]
			if len(prevToCurr[pid]) != 1 {
				continue
			}
			oldID := g.ID
			if oldID != pid && groupByID[pid] == nil {

				acc := accByID[oldID]
				delete(accByID, oldID)
				delete(groupByID, oldID)
				g.ID = pid
				groupByID[pid] = g
				accByID[pid] = acc
				currToPrev[pid] = prevIDs
				prevToCurr[pid] = []string{pid}
			}
			prev := prevByID[g.ID]
			acc := accByID[g.ID]
			priorRework := 0
			if prevContract := prevContracts[g.ID]; prevContract != nil {
				priorRework = prevContract.Lineage.ReworkCount
				acc.parentIDs = append(acc.parentIDs, prevContract.Lineage.ParentIDs...)
				acc.splitFrom = append(acc.splitFrom, prevContract.Lineage.SplitFrom...)
				acc.mergedFrom = append(acc.mergedFrom, prevContract.Lineage.MergedFrom...)
			}
			changed := prev.Title != g.Title ||
				!slices.Equal(prev.TaskIDs, g.TaskIDs) ||
				!slices.Equal(prev.EventIDs, g.EventIDs) ||
				!slices.Equal(prev.ProofIDs, g.ProofIDs) ||
				opts.Previous.Observation.Watermark != s.Source.Watermark ||
				opts.Previous.Observation.ObservedHead != firstNonEmpty(s.Source.HeadCommit, s.Source.HeadSHA)
			if changed {
				acc.reworkCount = priorRework + 1
				acc.provenanceRefs = append(acc.provenanceRefs, "prior_capsule:"+prev.ID+"@"+opts.Previous.Observation.Watermark)
			} else {
				acc.reworkCount = priorRework
			}
		}

		for pid, currIDs := range prevToCurr {
			if len(currIDs) > 1 {
				for _, cid := range currIDs {
					acc := accByID[cid]
					if acc == nil {
						continue
					}
					acc.splitFrom = append(acc.splitFrom, pid)
					acc.parentIDs = append(acc.parentIDs, pid)
					acc.provenanceRefs = append(acc.provenanceRefs, "prior_capsule:"+pid+"@"+opts.Previous.Observation.Watermark)
					for _, sib := range currIDs {
						if sib != cid {
							acc.extraRelations = append(acc.extraRelations, CapsuleOutcomeRelation{
								CapsuleID:    sib,
								RelationKind: "split_sibling",
								SourceRefs:   []string{"prior_capsule:" + pid},
							})
						}
					}
				}
			}
		}
		for cid, prevIDs := range currToPrev {
			if len(prevIDs) > 1 {
				acc := accByID[cid]
				if acc == nil {
					continue
				}
				for _, pid := range prevIDs {
					acc.mergedFrom = append(acc.mergedFrom, pid)
					acc.parentIDs = append(acc.parentIDs, pid)
					acc.provenanceRefs = append(acc.provenanceRefs, "prior_capsule:"+pid+"@"+opts.Previous.Observation.Watermark)
				}
			}
		}

		priorBaseCommit := strings.TrimSpace(prevBaseline.Commit)
		priorBaseTree := strings.TrimSpace(prevBaseline.TreeSHA)
		for _, g := range groups {
			acc := accByID[g.ID]
			if acc == nil {
				continue
			}
			prevCommit := priorBaseCommit
			prevTree := priorBaseTree
			prevObsAt := opts.Previous.Observation.ObservedAt
			if prevContract := prevContracts[g.ID]; prevContract != nil {
				if prevContract.BaselineCommit != "" {
					prevCommit = prevContract.BaselineCommit
				}
				if prevContract.BaselineTree != "" {
					prevTree = prevContract.BaselineTree
				}
			}
			if prevCommit != "" && baselineCommit != "" && prevCommit != baselineCommit {
				refs := []string{"prior_observation:" + opts.Previous.Observation.Watermark}
				if baselineSourceRef != "" {
					refs = append(refs, baselineSourceRef)
				}
				acc.rebaseLineage = &CapsuleRebaseLineage{
					BaselineRef:         baselineRef,
					PriorBaselineCommit: prevCommit,
					NewBaselineCommit:   baselineCommit,
					PriorBaselineTree:   prevTree,
					NewBaselineTree:     baselineTree,
					BaselineChanged:     true,
					PriorObservedAt:     prevObsAt,
					NewObservedAt:       s.GeneratedAt,
					SourceRefs:          sortedCapsuleRefs(refs),
				}
				acc.provenanceRefs = append(acc.provenanceRefs, sortedCapsuleRefs(refs)...)
			}
		}
	}

	resolveRefToCapsuleID := func(ref string) string {
		trimmed := strings.TrimSpace(ref)
		if trimmed == "" {
			return ""
		}
		if strings.HasPrefix(trimmed, "capsule:") {
			return trimmed
		}
		if g := groupByID[trimmed]; g != nil {
			return g.ID
		}
		if g := groupByIntent[trimmed]; g != nil {
			return g.ID
		}
		if g := groupByTask[trimmed]; g != nil {
			return g.ID
		}

		if strings.HasPrefix(trimmed, "intent:") {
			return deterministicCapsuleID(s.Source.Repository, "intent", trimmed)
		}
		return deterministicCapsuleID(s.Source.Repository, "task", trimmed)
	}

	resolveRefToCurrentGroup := func(ref string) *EvolutionCapsule {
		trimmed := strings.TrimSpace(ref)
		if g := groupByID[trimmed]; g != nil {
			return g
		}
		if g := groupByIntent[trimmed]; g != nil {
			return g
		}
		if g := groupByTask[trimmed]; g != nil {
			return g
		}
		return nil
	}

	applyLineageLink := func(kind, targetRef, relatedRef, sourceRef string) {
		k := strings.ToLower(strings.TrimSpace(kind))
		targetGroup := resolveRefToCurrentGroup(targetRef)
		relatedGroup := resolveRefToCurrentGroup(relatedRef)
		relatedID := resolveRefToCapsuleID(relatedRef)
		targetID := resolveRefToCapsuleID(targetRef)
		if sourceRef == "" {
			sourceRef = "lineage:" + k + ":" + targetRef + ":" + relatedRef
		}

		switch k {
		case "split_from", "capsule_split":
			if targetGroup != nil && relatedID != "" && relatedID != targetGroup.ID {
				acc := accByID[targetGroup.ID]
				acc.splitFrom = append(acc.splitFrom, relatedID)
				acc.parentIDs = append(acc.parentIDs, relatedID)
				acc.provenanceRefs = append(acc.provenanceRefs, sourceRef)
				acc.extraRelations = append(acc.extraRelations, CapsuleOutcomeRelation{
					CapsuleID:    relatedID,
					RelationKind: "parent",
					SourceRefs:   []string{sourceRef},
				})
			}
			if relatedGroup != nil && targetID != "" && targetID != relatedGroup.ID {
				acc := accByID[relatedGroup.ID]
				acc.extraRelations = append(acc.extraRelations, CapsuleOutcomeRelation{
					CapsuleID:    targetID,
					RelationKind: "child",
					SourceRefs:   []string{sourceRef},
				})
			}
		case "merged_from", "capsule_merge":
			if targetGroup != nil && relatedID != "" && relatedID != targetGroup.ID {
				acc := accByID[targetGroup.ID]
				acc.mergedFrom = append(acc.mergedFrom, relatedID)
				acc.parentIDs = append(acc.parentIDs, relatedID)
				acc.provenanceRefs = append(acc.provenanceRefs, sourceRef)
				acc.extraRelations = append(acc.extraRelations, CapsuleOutcomeRelation{
					CapsuleID:    relatedID,
					RelationKind: "merged_source",
					SourceRefs:   []string{sourceRef},
				})
			}
			if relatedGroup != nil && targetID != "" && targetID != relatedGroup.ID {
				acc := accByID[relatedGroup.ID]
				if acc.supersededBy == "" {
					acc.supersededBy = targetID
				}
				acc.provenanceRefs = append(acc.provenanceRefs, sourceRef)
				acc.extraRelations = append(acc.extraRelations, CapsuleOutcomeRelation{
					CapsuleID:    targetID,
					RelationKind: "superseded_by",
					SourceRefs:   []string{sourceRef},
				})
			}
		case "supersedes":

			if targetGroup != nil && relatedID != "" && relatedID != targetGroup.ID {
				acc := accByID[targetGroup.ID]
				acc.parentIDs = append(acc.parentIDs, relatedID)
				acc.provenanceRefs = append(acc.provenanceRefs, sourceRef)
				acc.extraRelations = append(acc.extraRelations, CapsuleOutcomeRelation{
					CapsuleID:    relatedID,
					RelationKind: "supersedes",
					SourceRefs:   []string{sourceRef},
				})
			}
			if relatedGroup != nil && targetID != "" && targetID != relatedGroup.ID {
				acc := accByID[relatedGroup.ID]
				if acc.supersededBy == "" || targetID < acc.supersededBy {
					acc.supersededBy = targetID
				}
				acc.provenanceRefs = append(acc.provenanceRefs, sourceRef)
				acc.extraRelations = append(acc.extraRelations, CapsuleOutcomeRelation{
					CapsuleID:    targetID,
					RelationKind: "superseded_by",
					SourceRefs:   []string{sourceRef},
				})
			}
		case "superseded_by":

			if targetGroup != nil && relatedID != "" && relatedID != targetGroup.ID {
				acc := accByID[targetGroup.ID]
				if acc.supersededBy == "" || relatedID < acc.supersededBy {
					acc.supersededBy = relatedID
				}
				acc.provenanceRefs = append(acc.provenanceRefs, sourceRef)
				acc.extraRelations = append(acc.extraRelations, CapsuleOutcomeRelation{
					CapsuleID:    relatedID,
					RelationKind: "superseded_by",
					SourceRefs:   []string{sourceRef},
				})
			}
			if relatedGroup != nil && targetID != "" && targetID != relatedGroup.ID {
				acc := accByID[relatedGroup.ID]
				acc.parentIDs = append(acc.parentIDs, targetID)
				acc.provenanceRefs = append(acc.provenanceRefs, sourceRef)
				acc.extraRelations = append(acc.extraRelations, CapsuleOutcomeRelation{
					CapsuleID:    targetID,
					RelationKind: "supersedes",
					SourceRefs:   []string{sourceRef},
				})
			}
		case "depends_on", "blocks":
			if targetGroup != nil && relatedGroup != nil && targetGroup.ID != relatedGroup.ID {
				acc := accByID[targetGroup.ID]
				acc.extraRelations = append(acc.extraRelations, CapsuleOutcomeRelation{
					CapsuleID:    relatedGroup.ID,
					RelationKind: k,
					SourceRefs:   []string{sourceRef},
				})
			}
		}
	}

	sortedRels := slices.Clone(s.Relations)
	sort.Slice(sortedRels, func(i, j int) bool {
		if sortedRels[i].ID != sortedRels[j].ID {
			return sortedRels[i].ID < sortedRels[j].ID
		}
		if sortedRels[i].FromID != sortedRels[j].FromID {
			return sortedRels[i].FromID < sortedRels[j].FromID
		}
		return sortedRels[i].ToID < sortedRels[j].ToID
	})
	for _, rel := range sortedRels {
		srcRef := "relation:" + rel.ID
		if rel.ID == "" {
			srcRef = fmt.Sprintf("relation:%s:%s:%s", rel.Kind, rel.FromID, rel.ToID)
		}
		applyLineageLink(rel.Kind, rel.FromID, rel.ToID, srcRef)
	}

	sortedHints := slices.Clone(opts.LineageHints)
	sort.Slice(sortedHints, func(i, j int) bool {
		if sortedHints[i].Kind != sortedHints[j].Kind {
			return sortedHints[i].Kind < sortedHints[j].Kind
		}
		if sortedHints[i].TargetRef != sortedHints[j].TargetRef {
			return sortedHints[i].TargetRef < sortedHints[j].TargetRef
		}
		return sortedHints[i].RelatedRef < sortedHints[j].RelatedRef
	})
	for _, h := range sortedHints {
		srcRef := strings.TrimSpace(h.SourceRef)
		if srcRef == "" {
			srcRef = "lineage_hint:" + h.Kind + ":" + h.TargetRef
		}
		applyLineageLink(h.Kind, h.TargetRef, h.RelatedRef, srcRef)
	}

	sortedEvents := make([]*Event, len(s.Events))
	for i := range s.Events {
		sortedEvents[i] = &s.Events[i]
	}
	sort.Slice(sortedEvents, func(i, j int) bool { return sortedEvents[i].EventID < sortedEvents[j].EventID })
	for _, ev := range sortedEvents {
		g := groupByTask[ev.TaskID]
		if g == nil {
			continue
		}
		for _, sf := range payloadStringSlice(ev.Payload, "split_from") {
			applyLineageLink("split_from", g.ID, sf, "event:"+ev.EventID)
		}
		for _, mf := range payloadStringSlice(ev.Payload, "merged_from") {
			applyLineageLink("merged_from", g.ID, mf, "event:"+ev.EventID)
		}
		if sb, ok := payloadString(ev.Payload, "superseded_by"); ok && sb != "" {
			applyLineageLink("superseded_by", g.ID, sb, "event:"+ev.EventID)
		}
		if priorBC, ok := payloadString(ev.Payload, "prior_baseline_commit"); ok && priorBC != "" && baselineCommit != "" && priorBC != baselineCommit {
			acc := accByID[g.ID]
			if acc.rebaseLineage == nil {
				priorTree, _ := payloadString(ev.Payload, "prior_baseline_tree")
				refs := []string{"event:" + ev.EventID}
				if baselineSourceRef != "" {
					refs = append(refs, baselineSourceRef)
				}
				acc.rebaseLineage = &CapsuleRebaseLineage{
					BaselineRef:         baselineRef,
					PriorBaselineCommit: priorBC,
					NewBaselineCommit:   baselineCommit,
					PriorBaselineTree:   priorTree,
					NewBaselineTree:     baselineTree,
					BaselineChanged:     true,
					NewObservedAt:       s.GeneratedAt,
					SourceRefs:          sortedCapsuleRefs(refs),
				}
				acc.provenanceRefs = append(acc.provenanceRefs, sortedCapsuleRefs(refs)...)
			}
		}
	}

	sortedTasks := make([]*Task, len(s.Tasks))
	for i := range s.Tasks {
		sortedTasks[i] = &s.Tasks[i]
	}
	sort.Slice(sortedTasks, func(i, j int) bool { return sortedTasks[i].ID < sortedTasks[j].ID })
	for _, task := range sortedTasks {
		g := groupByTask[task.ID]
		if g == nil {
			continue
		}
		for _, dep := range task.DependsOn {
			applyLineageLink("depends_on", task.ID, dep, "task:"+task.ID)
		}
		for _, blk := range task.Blocks {
			applyLineageLink("blocks", task.ID, blk, "task:"+task.ID)
		}
		for _, tag := range task.Tags {
			if after, ok := strings.CutPrefix(tag, "split_from:"); ok && after != "" {
				applyLineageLink("split_from", task.ID, after, "task:"+task.ID)
			} else if after, ok := strings.CutPrefix(tag, "merged_from:"); ok && after != "" {
				applyLineageLink("merged_from", task.ID, after, "task:"+task.ID)
			} else if after, ok := strings.CutPrefix(tag, "superseded_by:"); ok && after != "" {
				applyLineageLink("superseded_by", task.ID, after, "task:"+task.ID)
			}
		}
	}

	splitChildren := make(map[string][]string)
	for _, g := range groups {
		acc := accByID[g.ID]
		acc.splitFrom = sortedCapsuleRefs(acc.splitFrom)
		acc.mergedFrom = sortedCapsuleRefs(acc.mergedFrom)
		acc.parentIDs = sortedCapsuleRefs(acc.parentIDs)
		acc.provenanceRefs = sortedCapsuleRefs(acc.provenanceRefs)
		for _, parent := range acc.splitFrom {
			splitChildren[parent] = append(splitChildren[parent], g.ID)
		}
	}
	for parent, children := range splitChildren {
		children = sortedCapsuleRefs(children)
		if len(children) <= 1 {
			continue
		}
		for _, cid := range children {
			acc := accByID[cid]
			for _, sib := range children {
				if sib != cid {
					acc.extraRelations = append(acc.extraRelations, CapsuleOutcomeRelation{
						CapsuleID:    sib,
						RelationKind: "split_sibling",
						SourceRefs:   []string{"lineage:split_from:" + parent},
					})
				}
			}
		}
	}

	return accByID
}

func buildEvolutionCapsuleContracts(
	s *Snapshot,
	groups []*EvolutionCapsule,
	opts CapsuleBuildOptions,
	prevContracts map[string]*EvolutionCapsuleContract,
	prevBaseline CapsuleBaseline,
	idx captionSnapshotIndex,
) (baselineRef, baselineCommit, baselineTree string, contracts map[string]*EvolutionCapsuleContract) {
	observedHead := firstNonEmpty(s.Source.HeadCommit, s.Source.HeadSHA)
	freshness := s.Source.Freshness
	if s.Source.Replayed && s.Source.CapturedFreshness != "" {
		freshness = s.Source.CapturedFreshness
	}
	baselineRef, baselineCommit, baselineTree, baselineSourceRef := resolveSnapshotBaseline(s, opts)

	lineageByID := applyStableCapsuleContinuity(s, groups, opts, prevContracts, prevBaseline, baselineRef, baselineCommit, baselineTree, baselineSourceRef)

	taskByID := idx.tasksByID
	proofByID := idx.proofsByID
	eventByID := idx.eventsByID
	wsByID := idx.workspacesByID
	knowledgeByID := make(map[string][]*KnowledgeItem, len(s.Knowledge))
	for i := range s.Knowledge {
		if s.Knowledge[i].ID != "" {
			knowledgeByID[s.Knowledge[i].ID] = append(knowledgeByID[s.Knowledge[i].ID], &s.Knowledge[i])
		}
	}
	for k := range knowledgeByID {
		sort.Slice(knowledgeByID[k], func(i, j int) bool {
			if knowledgeByID[k][i].Kind != knowledgeByID[k][j].Kind {
				return knowledgeByID[k][i].Kind < knowledgeByID[k][j].Kind
			}
			return knowledgeByID[k][i].Title < knowledgeByID[k][j].Title
		})
	}
	agentsByTask := make(map[string][]*Agent, len(s.Agents))
	if len(s.Agents) > 0 {
		sortedAgents := make([]*Agent, len(s.Agents))
		for i := range s.Agents {
			sortedAgents[i] = &s.Agents[i]
		}
		sort.Slice(sortedAgents, func(i, j int) bool { return sortedAgents[i].AgentID < sortedAgents[j].AgentID })
		for _, a := range sortedAgents {
			if a.CurrentTaskID != "" {
				agentsByTask[a.CurrentTaskID] = append(agentsByTask[a.CurrentTaskID], a)
			}
		}
	}

	groupByID := make(map[string]*EvolutionCapsule, len(groups))
	groupByTask := make(map[string]*EvolutionCapsule, len(s.Tasks))
	groupByIntent := make(map[string]*EvolutionCapsule, len(groups))
	for _, g := range groups {
		groupByID[g.ID] = g
		if g.IntentAnchor != "" {
			groupByIntent[g.IntentAnchor] = g
		}
		for _, tid := range g.TaskIDs {
			groupByTask[tid] = g
		}
	}

	missingFileSet := map[string]string{}
	if opts.WorkspaceSnapshot != nil {
		for _, mf := range opts.WorkspaceSnapshot.MissingFiles {
			if p := strings.TrimSpace(mf); p != "" {
				missingFileSet[p] = "workspace_snapshot:missing_files"
			}
		}
	}

	anchorsByCapsule := make(map[string]map[string]CapsuleSourceAnchor, len(groups))
	fileToOutcomes := make(map[string][]string)
	componentToOutcomes := make(map[string][]string)
	obligationToOutcomes := make(map[string][]string)
	for _, g := range groups {
		anchorsByCapsule[g.ID] = map[string]CapsuleSourceAnchor{}
		for _, comp := range g.Components {
			componentToOutcomes[comp] = append(componentToOutcomes[comp], g.ID)
		}
		for _, oid := range g.ObligationIDs {
			obligationToOutcomes[oid] = append(obligationToOutcomes[oid], g.ID)
		}
	}
	for comp := range componentToOutcomes {
		sort.Strings(componentToOutcomes[comp])
	}
	for oid := range obligationToOutcomes {
		sort.Strings(obligationToOutcomes[oid])
	}

	addFileAnchor := func(capsuleID, path, symbol, component, commitSHA, status, sourceRef string, taskIDs []string) {
		p := strings.TrimSpace(path)
		if p == "" || anchorsByCapsule[capsuleID] == nil {
			return
		}
		if status == "" {
			status = "present"
		}
		if _, isMissing := missingFileSet[p]; isMissing {
			status = "missing"
		}
		key := p + "\x00" + strings.TrimSpace(symbol)
		existing, exists := anchorsByCapsule[capsuleID][key]
		if !exists {
			existing = CapsuleSourceAnchor{
				AnchorID:  "anchor:" + p,
				Path:      p,
				Symbol:    strings.TrimSpace(symbol),
				Component: strings.TrimSpace(component),
				CommitSHA: strings.TrimSpace(commitSHA),
				Status:    status,
				SourceRef: sourceRef,
				TaskIDs:   []string{},
			}
		} else {
			existing.Status = mergeAnchorStatus(existing.Status, status)
			if existing.Component == "" && component != "" {
				existing.Component = strings.TrimSpace(component)
			}
			if existing.CommitSHA == "" && commitSHA != "" {
				existing.CommitSHA = strings.TrimSpace(commitSHA)
			}
			if sourceRef != "" && (existing.SourceRef == "" || sourceRef < existing.SourceRef) {
				existing.SourceRef = sourceRef
			}
		}
		existing.TaskIDs = sortedCapsuleRefs(append(existing.TaskIDs, taskIDs...))
		anchorsByCapsule[capsuleID][key] = existing
		fileToOutcomes[p] = append(fileToOutcomes[p], capsuleID)
	}

	sortedAnchors := slices.Clone(opts.FileAnchors)
	sort.Slice(sortedAnchors, func(i, j int) bool {
		if sortedAnchors[i].Path != sortedAnchors[j].Path {
			return sortedAnchors[i].Path < sortedAnchors[j].Path
		}
		return sortedAnchors[i].AnchorID < sortedAnchors[j].AnchorID
	})
	for _, a := range sortedAnchors {
		targetCapsules := []string{}
		for _, oid := range a.OutcomeIDs {
			if g := groupByID[oid]; g != nil {
				targetCapsules = append(targetCapsules, g.ID)
			} else if g := groupByIntent[oid]; g != nil {
				targetCapsules = append(targetCapsules, g.ID)
			} else if g := groupByTask[oid]; g != nil {
				targetCapsules = append(targetCapsules, g.ID)
			}
		}
		for _, tid := range a.TaskIDs {
			if g := groupByTask[tid]; g != nil {
				targetCapsules = append(targetCapsules, g.ID)
			}
		}
		targetCapsules = sortedCapsuleRefs(targetCapsules)
		srcRef := strings.TrimSpace(a.SourceRef)
		if srcRef == "" {
			srcRef = "file_anchor:" + a.Path
		}
		for _, cid := range targetCapsules {
			addFileAnchor(cid, a.Path, a.Symbol, a.Component, a.CommitSHA, a.Status, srcRef, a.TaskIDs)
		}
	}

	for _, rel := range s.Relations {
		k := strings.ToLower(strings.TrimSpace(rel.Kind))
		if k != "touches_file" && k != "source_anchor" {
			continue
		}
		g := groupByTask[rel.FromID]
		if g == nil {
			g = groupByIntent[rel.FromID]
		}
		if g == nil {
			g = groupByID[rel.FromID]
		}
		if g == nil {
			continue
		}
		srcRef := "relation:" + rel.ID
		if rel.ID == "" {
			srcRef = "relation:" + k + ":" + rel.FromID + ":" + rel.ToID
		}
		var taskIDs []string
		if _, isTask := taskByID[rel.FromID]; isTask {
			taskIDs = []string{rel.FromID}
		}
		addFileAnchor(g.ID, rel.ToID, "", "", observedHead, "present", srcRef, taskIDs)
	}

	for _, g := range groups {
		for _, tid := range g.TaskIDs {
			task := taskByID[tid]
			if task == nil {
				continue
			}
			for _, tag := range task.Tags {
				if after, ok := strings.CutPrefix(tag, "file:"); ok && strings.TrimSpace(after) != "" {
					addFileAnchor(g.ID, after, "", task.Component, observedHead, "present", "task:"+tid, []string{tid})
				} else if after, ok := strings.CutPrefix(tag, "missing_file:"); ok && strings.TrimSpace(after) != "" {
					missingFileSet[strings.TrimSpace(after)] = "task:" + tid
					addFileAnchor(g.ID, after, "", task.Component, observedHead, "missing", "task:"+tid, []string{tid})
				}
			}
		}
		for _, evID := range g.EventIDs {
			ev := eventByID[evID]
			if ev == nil {
				continue
			}
			for _, p := range payloadStringSlice(ev.Payload, "files") {
				addFileAnchor(g.ID, p, "", "", observedHead, "present", "event:"+evID, []string{ev.TaskID})
			}
			for _, p := range payloadStringSlice(ev.Payload, "paths") {
				addFileAnchor(g.ID, p, "", "", observedHead, "present", "event:"+evID, []string{ev.TaskID})
			}
			for _, p := range payloadStringSlice(ev.Payload, "missing_files") {
				missingFileSet[p] = "event:" + evID
				addFileAnchor(g.ID, p, "", "", observedHead, "missing", "event:"+evID, []string{ev.TaskID})
			}
		}
	}

	for p := range fileToOutcomes {
		fileToOutcomes[p] = sortedCapsuleRefs(fileToOutcomes[p])
	}
	for comp := range componentToOutcomes {
		componentToOutcomes[comp] = sortedCapsuleRefs(componentToOutcomes[comp])
	}
	for oid := range obligationToOutcomes {
		obligationToOutcomes[oid] = sortedCapsuleRefs(obligationToOutcomes[oid])
	}

	contracts = make(map[string]*EvolutionCapsuleContract, len(groups))
	for _, g := range groups {
		acc := lineageByID[g.ID]
		if acc == nil {
			acc = &capsuleLineageAcc{
				parentIDs:      []string{},
				splitFrom:      []string{},
				mergedFrom:     []string{},
				provenanceRefs: []string{},
				extraRelations: []CapsuleOutcomeRelation{},
			}
		}

		stableKey := stableCapsuleKey(s.Source.Repository, "task", firstRefOrEmpty(g.TaskIDs))
		if g.IntentAnchor != "" {
			stableKey = stableCapsuleKey(s.Source.Repository, "intent", g.IntentAnchor)
		}

		originating := []OriginatingRequestRef{}
		if g.IntentAnchor != "" {
			kItems := knowledgeByID[g.IntentAnchor]
			for _, ki := range kItems {
				if ki.Kind == "intent" || ki.Kind == "commitment" || ki.Kind == "request" {
					originating = append(originating, OriginatingRequestRef{
						ID:         ki.ID,
						Kind:       ki.Kind,
						Title:      strings.TrimSpace(ki.Title),
						Provenance: ki.Provenance,
						SourceRef:  "knowledge:" + ki.ID,
					})
				}
			}
			if len(originating) == 0 {
				originating = append(originating, OriginatingRequestRef{
					ID:        g.IntentAnchor,
					Kind:      "intent",
					Title:     g.Title,
					SourceRef: "task:" + firstRefOrEmpty(g.TaskIDs),
				})
			}
		} else {
			for _, tid := range g.TaskIDs {
				title := ""
				if task := taskByID[tid]; task != nil {
					title = task.Title
				}
				originating = append(originating, OriginatingRequestRef{
					ID:        tid,
					Kind:      "task",
					Title:     title,
					SourceRef: "task:" + tid,
				})
			}
		}

		obligations := []CapsuleObligationRef{}
		unmetObligations := 0
		for _, oid := range g.ObligationIDs {
			items := knowledgeByID[oid]
			if len(items) == 0 {
				obligations = append(obligations, CapsuleObligationRef{
					ID:        oid,
					Title:     oid,
					Status:    "unknown",
					SourceRef: "knowledge:" + oid,
				})
				unmetObligations++
				continue
			}
			ki := items[0]
			st := strings.TrimSpace(ki.Status)
			if st == "" {
				st = "unknown"
			}
			if isUnmetObligationStatus(st) {
				unmetObligations++
			}
			var reqProofs []string
			if ki.RequiredProofs != nil {
				reqProofs = sortedCapsuleRefs(slices.Clone(*ki.RequiredProofs))
			}
			obligations = append(obligations, CapsuleObligationRef{
				ID:             ki.ID,
				Title:          ki.Title,
				Status:         st,
				Provenance:     ki.Provenance,
				RequiredProofs: reqProofs,
				SourceRef:      "knowledge:" + ki.ID,
			})
		}

		category := "unknown"
		categorySourceKind := "snapshot_source"
		categorySourceID := g.ID
		foundCats := map[string][2]string{}
		for _, tid := range g.TaskIDs {
			task := taskByID[tid]
			if task == nil {
				continue
			}
			for _, tag := range task.Tags {
				lower := strings.ToLower(strings.TrimSpace(tag))
				if after, ok := strings.CutPrefix(lower, "category:"); ok && validOutcomeCategories[after] {
					foundCats[after] = [2]string{"task", tid}
				} else if validOutcomeCategories[lower] {
					foundCats[lower] = [2]string{"task", tid}
				}
			}
		}
		for _, evID := range g.EventIDs {
			ev := eventByID[evID]
			if ev == nil {
				continue
			}
			if cVal, ok := payloadString(ev.Payload, "outcome_category"); ok {
				lower := strings.ToLower(cVal)
				if validOutcomeCategories[lower] {
					foundCats[lower] = [2]string{"event", evID}
				}
			}
		}
		if len(foundCats) == 1 {
			for k, src := range foundCats {
				category = k
				categorySourceKind = src[0]
				categorySourceID = src[1]
			}
		}

		wsSnap := ObservedWorkspaceSnapshot{
			Repository:   s.Source.Repository,
			CheckoutID:   s.Source.CheckoutID,
			Branch:       s.Source.Branch,
			HeadCommit:   observedHead,
			Watermark:    s.Source.Watermark,
			ObservedAt:   s.GeneratedAt,
			Freshness:    freshness,
			WorkspaceIDs: slices.Clone(g.WorkspaceIDs),
			Consistency:  "consistent",
		}
		if wsSnap.WorkspaceIDs == nil {
			wsSnap.WorkspaceIDs = []string{}
		}
		if opts.WorkspaceSnapshot != nil {
			if opts.WorkspaceSnapshot.Branch != "" {
				wsSnap.Branch = opts.WorkspaceSnapshot.Branch
			}
			if opts.WorkspaceSnapshot.HeadCommit != "" {
				wsSnap.HeadCommit = opts.WorkspaceSnapshot.HeadCommit
			}
			if opts.WorkspaceSnapshot.WorktreeDirty != nil {
				v := *opts.WorkspaceSnapshot.WorktreeDirty
				wsSnap.WorktreeDirty = &v
			}
			wsSnap.StagedFiles = sortedCapsuleRefs(slices.Clone(opts.WorkspaceSnapshot.StagedFiles))
			wsSnap.UnstagedFiles = sortedCapsuleRefs(slices.Clone(opts.WorkspaceSnapshot.UnstagedFiles))
			wsSnap.UntrackedFiles = sortedCapsuleRefs(slices.Clone(opts.WorkspaceSnapshot.UntrackedFiles))
			wsSnap.MissingFiles = sortedCapsuleRefs(slices.Clone(opts.WorkspaceSnapshot.MissingFiles))
			if opts.WorkspaceSnapshot.Consistency != "" {
				wsSnap.Consistency = opts.WorkspaceSnapshot.Consistency
			}
		}
		if wsSnap.Branch == "" && len(g.WorkspaceIDs) > 0 {
			if w, ok := wsByID[g.WorkspaceIDs[0]]; ok && w.Branch != "" {
				wsSnap.Branch = w.Branch
			}
		}
		switch {
		case s.Source.Replayed:
			wsSnap.Consistency = "replayed"
		case s.Source.Freshness == "stale":
			wsSnap.Consistency = "stale"
		case s.Source.Freshness == "degraded" || s.Source.Freshness == "disconnected":
			wsSnap.Consistency = "incomplete"
		}

		custody := CapsuleAgentCustody{
			CustodyState: "unclaimed",
			Agents:       []CapsuleAgentRef{},
			Objectives:   make([]CapsuleObjectiveRef, 0, len(g.TaskIDs)),
		}
		taskSet := make(map[string]bool, len(g.TaskIDs))
		hasActiveLease := false
		hasStaleLease := false
		hasRetired := false
		custodySourceKind := "task"
		custodySourceID := firstRefOrEmpty(g.TaskIDs)
		for _, tid := range g.TaskIDs {
			taskSet[tid] = true
			t := taskByID[tid]
			if t == nil {
				continue
			}
			custody.Objectives = append(custody.Objectives, CapsuleObjectiveRef{
				TaskID:     tid,
				Title:      t.Title,
				AgentID:    t.AssignedTo,
				Status:     NormalizeTaskStatus(t.Status),
				LeaseState: t.LeaseState,
			})
			if custody.PrimaryCustodian == "" && strings.TrimSpace(t.AssignedTo) != "" {
				custody.PrimaryCustodian = strings.TrimSpace(t.AssignedTo)
				custodySourceKind = "task"
				custodySourceID = tid
			}
			switch strings.ToLower(strings.TrimSpace(t.LeaseState)) {
			case "active":
				hasActiveLease = true
			case "stale":
				hasStaleLease = true
			}
		}
		for _, wid := range g.WorkspaceIDs {
			w := wsByID[wid]
			if w == nil {
				continue
			}
			if custody.PrimaryCustodian == "" && strings.TrimSpace(w.Owner) != "" && w.Status == "active" {
				custody.PrimaryCustodian = strings.TrimSpace(w.Owner)
				custodySourceKind = "workspace"
				custodySourceID = wid
			}
			switch strings.ToLower(strings.TrimSpace(w.Status)) {
			case "active":
				hasActiveLease = true
			case "retired":
				hasRetired = true
			}
		}
		var matchedAgents []*Agent
		for _, tid := range g.TaskIDs {
			matchedAgents = append(matchedAgents, agentsByTask[tid]...)
		}
		if len(matchedAgents) > 1 {
			sort.Slice(matchedAgents, func(i, j int) bool { return matchedAgents[i].AgentID < matchedAgents[j].AgentID })
		}
		for _, a := range matchedAgents {
			custody.Agents = append(custody.Agents, CapsuleAgentRef{
				AgentID:          a.AgentID,
				Status:           a.Status,
				TrustLevel:       a.TrustLevel,
				CurrentTaskID:    a.CurrentTaskID,
				CurrentTaskTitle: a.CurrentTaskTitle,
				WorkspaceBranch:  a.WorkspaceBranch,
				LeaseExpiresAt:   a.LeaseExpiresAt,
			})
			if custody.PrimaryCustodian == "" && strings.TrimSpace(a.AgentID) != "" {
				custody.PrimaryCustodian = strings.TrimSpace(a.AgentID)
				custodySourceKind = "agent"
				custodySourceID = a.AgentID
			}
			if a.Status == "active" {
				hasActiveLease = true
			} else if a.Status == "stale" {
				hasStaleLease = true
			}
		}
		switch {
		case hasActiveLease:
			custody.CustodyState = "active_lease"
		case hasStaleLease:
			custody.CustodyState = "stale_lease"
		case hasRetired:
			custody.CustodyState = "retired_custody"
		case custody.PrimaryCustodian != "":
			custody.CustodyState = "active_lease"
		default:
			custody.CustodyState = "unclaimed"
		}

		impacted := []ImpactedContractRef{}
		for _, comp := range g.Components {
			impacted = append(impacted, ImpactedContractRef{
				ID:        comp,
				Kind:      "component",
				Name:      comp,
				Basis:     "task_component",
				SourceRef: "capsule:" + g.ID,
			})
		}
		for _, tid := range g.TaskIDs {
			t := taskByID[tid]
			if t == nil {
				continue
			}
			for _, tag := range t.Tags {
				if after, ok := strings.CutPrefix(tag, "contract:"); ok && strings.TrimSpace(after) != "" {
					impacted = append(impacted, ImpactedContractRef{
						ID:        strings.TrimSpace(after),
						Kind:      "contract",
						Name:      strings.TrimSpace(after),
						Basis:     "explicit_record",
						SourceRef: "task:" + tid,
					})
				}
			}
		}
		for _, evID := range g.EventIDs {
			ev := eventByID[evID]
			if ev == nil {
				continue
			}
			for _, ic := range payloadStringSlice(ev.Payload, "impacted_contracts") {
				impacted = append(impacted, ImpactedContractRef{
					ID:        ic,
					Kind:      "contract",
					Name:      ic,
					Basis:     "event_payload",
					SourceRef: "event:" + evID,
				})
			}
		}
		for _, rel := range s.Relations {
			if strings.EqualFold(rel.Kind, "impacts_contract") && (rel.FromID == g.ID || rel.FromID == g.IntentAnchor || taskSet[rel.FromID]) {
				impacted = append(impacted, ImpactedContractRef{
					ID:        rel.ToID,
					Kind:      "contract",
					Name:      rel.ToID,
					Basis:     "explicit_record",
					SourceRef: "relation:" + firstNonEmpty(rel.ID, rel.FromID+"->"+rel.ToID),
				})
			}
		}
		impacted = sortImpactedContracts(impacted)

		anchors := make([]CapsuleSourceAnchor, 0, len(anchorsByCapsule[g.ID]))
		fileLinksByPath := map[string]CapsuleFileLink{}
		missingAnchors := []CapsuleSourceAnchor{}
		for _, a := range anchorsByCapsule[g.ID] {
			a.OutcomeIDs = slices.Clone(fileToOutcomes[a.Path])
			anchors = append(anchors, a)
			existing, ok := fileLinksByPath[a.Path]
			if !ok {
				fileLinksByPath[a.Path] = CapsuleFileLink{
					Path:                 a.Path,
					Status:               a.Status,
					OutcomeIDs:           slices.Clone(fileToOutcomes[a.Path]),
					SharedAcrossOutcomes: len(fileToOutcomes[a.Path]) > 1,
					SourceRef:            a.SourceRef,
				}
			} else {
				existing.Status = mergeAnchorStatus(existing.Status, a.Status)
				fileLinksByPath[a.Path] = existing
			}
		}
		anchors = sortSourceAnchors(anchors)
		fileLinks := make([]CapsuleFileLink, 0, len(fileLinksByPath))
		for _, fl := range fileLinksByPath {
			if fl.Status == "missing" {
				missingAnchors = append(missingAnchors, CapsuleSourceAnchor{
					Path:      fl.Path,
					Status:    "missing",
					SourceRef: fl.SourceRef,
				})
			}
			fileLinks = append(fileLinks, fl)
		}
		sort.Slice(fileLinks, func(i, j int) bool { return fileLinks[i].Path < fileLinks[j].Path })
		sort.Slice(missingAnchors, func(i, j int) bool { return missingAnchors[i].Path < missingAnchors[j].Path })

		// Bound per-capsule broad component overlaps to avoid O(N^2) heap/JSON
		// blowup when hundreds of tasks share a common component like "core" (#118).
		// Explicit shared_file and shared_obligation overlaps are prioritized first.
		const maxCapsuleOverlapsPerOutcome = 24
		overlapMap := map[string]*CapsuleOverlapRef{}
		ensureOverlap := func(otherID string) *CapsuleOverlapRef {
			if ov, ok := overlapMap[otherID]; ok {
				return ov
			}
			title := otherID
			if og := groupByID[otherID]; og != nil && og.Title != "" {
				title = og.Title
			}
			ov := &CapsuleOverlapRef{
				CapsuleID:         otherID,
				Title:             title,
				OverlapKinds:      []string{},
				SharedFiles:       []string{},
				SharedComponents:  []string{},
				SharedObligations: []string{},
				SourceRefs:        []string{},
			}
			overlapMap[otherID] = ov
			return ov
		}
		for _, fl := range fileLinks {
			for _, otherID := range fl.OutcomeIDs {
				if otherID == g.ID {
					continue
				}
				if _, exists := overlapMap[otherID]; !exists && len(overlapMap) >= maxCapsuleOverlapsPerOutcome {
					continue
				}
				ov := ensureOverlap(otherID)
				ov.OverlapKinds = append(ov.OverlapKinds, "shared_file")
				ov.SharedFiles = append(ov.SharedFiles, fl.Path)
				ov.SourceRefs = append(ov.SourceRefs, fl.SourceRef)
			}
		}
		for _, oid := range g.ObligationIDs {
			for _, otherID := range obligationToOutcomes[oid] {
				if otherID == g.ID {
					continue
				}
				if _, exists := overlapMap[otherID]; !exists && len(overlapMap) >= maxCapsuleOverlapsPerOutcome {
					continue
				}
				ov := ensureOverlap(otherID)
				ov.OverlapKinds = append(ov.OverlapKinds, "shared_obligation")
				ov.SharedObligations = append(ov.SharedObligations, oid)
				ov.SourceRefs = append(ov.SourceRefs, "knowledge:"+oid)
			}
		}
		for _, comp := range g.Components {
			for _, otherID := range componentToOutcomes[comp] {
				if otherID == g.ID {
					continue
				}
				if _, exists := overlapMap[otherID]; !exists && len(overlapMap) >= maxCapsuleOverlapsPerOutcome {
					break
				}
				ov := ensureOverlap(otherID)
				ov.OverlapKinds = append(ov.OverlapKinds, "shared_component")
				ov.SharedComponents = append(ov.SharedComponents, comp)
				ov.SourceRefs = append(ov.SourceRefs, "component:"+comp)
			}
		}
		overlaps := make([]CapsuleOverlapRef, 0, len(overlapMap))
		for _, ov := range overlapMap {
			ov.OverlapKinds = sortedCapsuleRefs(ov.OverlapKinds)
			ov.SharedFiles = sortedCapsuleRefs(ov.SharedFiles)
			ov.SharedComponents = sortedCapsuleRefs(ov.SharedComponents)
			ov.SharedObligations = sortedCapsuleRefs(ov.SharedObligations)
			ov.SourceRefs = sortedCapsuleRefs(ov.SourceRefs)
			overlaps = append(overlaps, *ov)
		}
		sort.Slice(overlaps, func(i, j int) bool { return overlaps[i].CapsuleID < overlaps[j].CapsuleID })

		relatedMap := map[string]CapsuleOutcomeRelation{}
		addRelation := func(rel CapsuleOutcomeRelation) {
			key := rel.CapsuleID + "|" + rel.RelationKind
			if existing, ok := relatedMap[key]; ok {
				existing.SharedFiles = sortedCapsuleRefs(append(existing.SharedFiles, rel.SharedFiles...))
				existing.SourceRefs = sortedCapsuleRefs(append(existing.SourceRefs, rel.SourceRefs...))
				relatedMap[key] = existing
				return
			}
			rel.SharedFiles = sortedCapsuleRefs(rel.SharedFiles)
			rel.SourceRefs = sortedCapsuleRefs(rel.SourceRefs)
			relatedMap[key] = rel
		}
		for _, ov := range overlaps {
			if len(ov.SharedFiles) > 0 {
				addRelation(CapsuleOutcomeRelation{
					CapsuleID:    ov.CapsuleID,
					RelationKind: "shares_file",
					SharedFiles:  slices.Clone(ov.SharedFiles),
					SourceRefs:   slices.Clone(ov.SourceRefs),
				})
			}
		}
		for _, rel := range acc.extraRelations {
			addRelation(rel)
		}
		relatedOutcomes := make([]CapsuleOutcomeRelation, 0, len(relatedMap))
		for _, rel := range relatedMap {
			relatedOutcomes = append(relatedOutcomes, rel)
		}
		sort.Slice(relatedOutcomes, func(i, j int) bool {
			if relatedOutcomes[i].CapsuleID != relatedOutcomes[j].CapsuleID {
				return relatedOutcomes[i].CapsuleID < relatedOutcomes[j].CapsuleID
			}
			return relatedOutcomes[i].RelationKind < relatedOutcomes[j].RelationKind
		})

		proofRefs := make([]CapsuleProofRef, 0, len(g.ProofIDs))
		supportingProofIDs := []string{}
		contradictingProofIDs := []string{}
		staleProofIDs := []string{}
		pendingProofIDs := []string{}
		unboundProofIDs := []string{}
		for _, pid := range g.ProofIDs {
			p, ok := proofByID[pid]
			if !ok || p == nil {
				continue
			}
			app, stance := normalizeProofStance(*p, observedHead, baselineCommit)

			if acc.rebaseLineage != nil && acc.rebaseLineage.BaselineChanged &&
				(p.BaseSHA == "" || p.BaseSHA != baselineCommit) && stance == "supporting" {
				app = "historical_stale_head"
				stance = "stale"
			}

			if p.BaseSHA != "" && baselineCommit != "" && p.BaseSHA != baselineCommit && acc.rebaseLineage == nil {
				refs := []string{"proof:" + p.ID}
				if baselineSourceRef != "" {
					refs = append(refs, baselineSourceRef)
				}
				acc.rebaseLineage = &CapsuleRebaseLineage{
					BaselineRef:         baselineRef,
					PriorBaselineCommit: p.BaseSHA,
					NewBaselineCommit:   baselineCommit,
					PriorBaselineTree:   p.TreeSHA,
					NewBaselineTree:     baselineTree,
					BaselineChanged:     true,
					PriorObservedAt:     firstNonEmpty(p.ObservedAt, p.RecordedAt),
					NewObservedAt:       s.GeneratedAt,
					SourceRefs:          sortedCapsuleRefs(refs),
				}
				acc.provenanceRefs = sortedCapsuleRefs(append(acc.provenanceRefs, refs...))
			}

			recStatus := p.RecordedStatus
			if recStatus == "" {
				recStatus = p.Status
			}
			proofRefs = append(proofRefs, CapsuleProofRef{
				ProofID:                p.ID,
				Kind:                   p.Kind,
				RecordedStatus:         recStatus,
				Applicability:          app,
				CanonicalBound:         p.CanonicalBound,
				CandidateSHA:           p.CandidateSHA,
				CandidateApplicability: p.CandidateApplicability,
				BaseSHA:                p.BaseSHA,
				TreeSHA:                p.TreeSHA,
				ReceiptID:              p.ReceiptID,
				ObservedAt:             p.ObservedAt,
				RecordedAt:             p.RecordedAt,
				Summary:                p.Summary,
				Stance:                 stance,
			})
			switch stance {
			case "supporting":
				supportingProofIDs = append(supportingProofIDs, p.ID)
			case "contradicting":
				contradictingProofIDs = append(contradictingProofIDs, p.ID)
			case "stale":
				staleProofIDs = append(staleProofIDs, p.ID)
			case "pending":
				pendingProofIDs = append(pendingProofIDs, p.ID)
				if app == "unknown_binding" || strings.EqualFold(p.CandidateApplicability, "unknown") {
					unboundProofIDs = append(unboundProofIDs, p.ID)
				}
			}
		}

		contradictions := []CapsuleContradiction{}

		if len(contradictingProofIDs) > 0 {
			supp := slices.Clone(supportingProofIDs)
			for _, tid := range g.TaskIDs {
				if t := taskByID[tid]; t != nil {
					st := NormalizeTaskStatus(t.Status)
					if st == "done" || st == "closed" {
						supp = append(supp, "task:"+tid)
					}
				}
			}
			for _, pid := range pendingProofIDs {
				if p := proofByID[pid]; p != nil && (strings.EqualFold(p.Kind, "claim") || strings.EqualFold(p.Status, "verified")) {
					supp = append(supp, pid)
				}
			}
			supp = sortedCapsuleRefs(supp)
			contr := sortedCapsuleRefs(contradictingProofIDs)
			srcRefs := sortedCapsuleRefs(append(slices.Clone(supp), contr...))
			contradictions = append(contradictions, CapsuleContradiction{
				ContradictionID:   "contradiction:proof:" + g.ID,
				Summary:           fmt.Sprintf("%d contradicting proof/claim record(s) conflict with %d supporting anchor(s)", len(contr), len(supp)),
				SupportingRefs:    supp,
				ContradictingRefs: contr,
				SourceRefs:        srcRefs,
			})
		}

		proofSet := make(map[string]bool, len(g.ProofIDs))
		for _, pid := range g.ProofIDs {
			proofSet[pid] = true
		}
		for _, rel := range s.Relations {
			if !strings.EqualFold(rel.Kind, "contradicts") {
				continue
			}
			inScope := proofSet[rel.FromID] || proofSet[rel.ToID] ||
				taskSet[rel.FromID] || taskSet[rel.ToID] ||
				(g.IntentAnchor != "" && (rel.FromID == g.IntentAnchor || rel.ToID == g.IntentAnchor))
			if !inScope {
				continue
			}
			cid := "contradiction:relation:" + firstNonEmpty(rel.ID, rel.FromID+":"+rel.ToID)
			contradictions = append(contradictions, CapsuleContradiction{
				ContradictionID:   cid,
				Summary:           fmt.Sprintf("Recorded contradiction between %s and %s", rel.FromID, rel.ToID),
				SupportingRefs:    []string{rel.ToID},
				ContradictingRefs: []string{rel.FromID},
				SourceRefs:        sortedCapsuleRefs([]string{rel.FromID, rel.ToID, "relation:" + firstNonEmpty(rel.ID, rel.FromID+"->"+rel.ToID)}),
			})
		}

		for _, ki := range s.Knowledge {
			if !strings.EqualFold(ki.Kind, "contradiction") {
				continue
			}
			if (g.IntentAnchor != "" && ki.Provenance == g.IntentAnchor) || taskSet[ki.Provenance] {
				supp := slices.Clone(supportingProofIDs)
				if len(supp) == 0 && len(g.TaskIDs) > 0 {
					supp = []string{"task:" + g.TaskIDs[0]}
				}
				contradictions = append(contradictions, CapsuleContradiction{
					ContradictionID:   "contradiction:knowledge:" + ki.ID,
					Summary:           firstNonEmpty(strings.TrimSpace(ki.Title), "Recorded contradiction "+ki.ID),
					SupportingRefs:    sortedCapsuleRefs(supp),
					ContradictingRefs: []string{"knowledge:" + ki.ID},
					SourceRefs:        sortedCapsuleRefs(append(supp, "knowledge:"+ki.ID)),
				})
			}
		}
		sort.Slice(contradictions, func(i, j int) bool { return contradictions[i].ContradictionID < contradictions[j].ContradictionID })

		unknowns := []UnknownFieldDisclosure{}
		if baselineCommit == "" {
			unknowns = append(unknowns, UnknownFieldDisclosure{
				Field:      "baseline_commit",
				Reason:     "missing_in_source",
				Detail:     "Pinned comparison baseline commit is unavailable in this observation; current HEAD is not substituted.",
				SourceRefs: []string{"snapshot_source:" + firstNonEmpty(s.Source.Repository, "unknown")},
			})
		}
		if baselineTree == "" {
			unknowns = append(unknowns, UnknownFieldDisclosure{
				Field:      "baseline_tree",
				Reason:     "missing_in_source",
				Detail:     "Pinned comparison baseline tree SHA is unavailable in this observation.",
				SourceRefs: []string{"snapshot_source:" + firstNonEmpty(s.Source.Repository, "unknown")},
			})
		}
		if observedHead == "" {
			unknowns = append(unknowns, UnknownFieldDisclosure{
				Field:      "observed_workspace_snapshot.head_commit",
				Reason:     "missing_in_source",
				Detail:     "Observed workspace HEAD commit is unavailable in this snapshot.",
				SourceRefs: []string{"snapshot_source:" + firstNonEmpty(s.Source.Repository, "unknown")},
			})
		}
		if wsSnap.WorktreeDirty == nil {
			unknowns = append(unknowns, UnknownFieldDisclosure{
				Field:      "observed_workspace_snapshot.worktree_dirty",
				Reason:     "missing_in_source",
				Detail:     "Live worktree dirty/uncommitted file status is not reported in this projection.",
				SourceRefs: []string{"snapshot_source:" + firstNonEmpty(s.Source.Repository, "unknown")},
			})
		}
		if category == "unknown" {
			reason := "missing_in_source"
			detail := "No explicit outcome category tag or event field is recorded for this capsule."
			if len(foundCats) > 1 {
				reason = "ambiguous_source"
				detail = "Multiple conflicting outcome categories are recorded across source items."
			}
			unknowns = append(unknowns, UnknownFieldDisclosure{
				Field:      "outcome_category",
				Reason:     reason,
				Detail:     detail,
				SourceRefs: []string{"task:" + firstRefOrEmpty(g.TaskIDs)},
			})
		}
		if len(g.RecordedCaptions) > 1 {
			unknowns = append(unknowns, UnknownFieldDisclosure{
				Field:      "title",
				Reason:     "ambiguous_source",
				Detail:     "Multiple differing captions are recorded for this intent; intent identity headline is preserved.",
				SourceRefs: []string{"knowledge:" + g.IntentAnchor},
			})
		}
		for _, ma := range missingAnchors {
			unknowns = append(unknowns, UnknownFieldDisclosure{
				Field:      "source_anchors[" + ma.Path + "]",
				Reason:     "missing_file",
				Detail:     "Referenced source file is missing from the observed workspace snapshot and was preserved rather than dropped.",
				SourceRefs: []string{ma.SourceRef},
			})
		}
		for _, upID := range sortedCapsuleRefs(unboundProofIDs) {
			unknowns = append(unknowns, UnknownFieldDisclosure{
				Field:      "proof_references[" + upID + "].candidate_binding",
				Reason:     "unbound_candidate",
				Detail:     "Proof record lacks canonical binding to the current observed candidate commit.",
				SourceRefs: []string{"proof:" + upID},
			})
		}
		unknowns = sortUnknownFields(unknowns)

		allDoneOrClosed := len(g.TaskIDs) > 0 && (g.CompletedTasks+g.ClosedTasks == len(g.TaskIDs))
		hasObservedActivity := len(g.EventIDs) > 0 || len(g.WorkspaceIDs) > 0 || g.BlockedTasks > 0 || g.CompletedTasks > 0 || g.ClosedTasks > 0
		if !hasObservedActivity {
			for _, tid := range g.TaskIDs {
				if t := taskByID[tid]; t != nil && NormalizeTaskStatus(t.Status) == "in_progress" {
					hasObservedActivity = true
					break
				}
			}
		}

		if acc.supersededBy == "" && g.IntentAnchor != "" {
			for _, ki := range knowledgeByID[g.IntentAnchor] {
				if strings.EqualFold(ki.Status, "superseded") {
					acc.supersededBy = "superseded:" + ki.ID
					acc.provenanceRefs = sortedCapsuleRefs(append(acc.provenanceRefs, "knowledge:"+ki.ID))
					break
				}
			}
		}

		var lifecycle CapsuleLifecycleState
		var lifecycleReason string
		lifecycleSourceKind := "task"
		lifecycleSourceID := firstRefOrEmpty(g.TaskIDs)
		switch {
		case acc.supersededBy != "":
			lifecycle = CapsuleStateSuperseded
			lifecycleReason = "Superseded by " + acc.supersededBy
			lifecycleSourceKind = "relation"
			lifecycleSourceID = firstRefOrEmpty(acc.provenanceRefs)
			if lifecycleSourceID == "" {
				lifecycleSourceID = acc.supersededBy
			}
		case len(contradictions) > 0:
			lifecycle = CapsuleStateContradicted
			lifecycleReason = contradictions[0].Summary
			lifecycleSourceKind = "proof"
			lifecycleSourceID = firstRefOrEmpty(contradictions[0].ContradictingRefs)
		case s.Source.Freshness == "stale":
			lifecycle = CapsuleStateStale
			lifecycleReason = "Observation freshness is stale."
			lifecycleSourceKind = "snapshot_source"
			lifecycleSourceID = firstNonEmpty(s.Source.CheckoutID, s.Source.Repository)
		case acc.rebaseLineage != nil && acc.rebaseLineage.BaselineChanged:
			lifecycle = CapsuleStateStale
			lifecycleReason = fmt.Sprintf("Baseline moved from %s to %s; prior evidence requires re-verification.",
				shortSHA(acc.rebaseLineage.PriorBaselineCommit), shortSHA(acc.rebaseLineage.NewBaselineCommit))
			lifecycleSourceKind = "prior_capsule"
			lifecycleSourceID = firstRefOrEmpty(acc.rebaseLineage.SourceRefs)
		case len(staleProofIDs) > 0 && len(supportingProofIDs) == 0 && allDoneOrClosed:
			lifecycle = CapsuleStateStale
			lifecycleReason = "Only historical or stale proof records exist for completed work; never promoted to proven."
			lifecycleSourceKind = "proof"
			lifecycleSourceID = staleProofIDs[0]
		case allDoneOrClosed && g.BlockedTasks == 0 && unmetObligations == 0 && len(missingAnchors) == 0 && len(supportingProofIDs) > 0:
			lifecycle = CapsuleStateProven
			lifecycleReason = fmt.Sprintf("All %d task(s) completed with %d current canonically bound proof record(s) and zero unmet obligations.",
				len(g.TaskIDs), len(supportingProofIDs))
			lifecycleSourceKind = "proof"
			lifecycleSourceID = supportingProofIDs[0]
		case allDoneOrClosed || (len(pendingProofIDs) > 0 && !hasObservedActivity):
			lifecycle = CapsuleStateEvidencePending
			if len(missingAnchors) > 0 {
				lifecycleReason = fmt.Sprintf("Completed work has %d missing referenced file(s); evidence remains pending.", len(missingAnchors))
				lifecycleSourceKind = "file_anchor"
				lifecycleSourceID = missingAnchors[0].SourceRef
			} else if unmetObligations > 0 {
				lifecycleReason = fmt.Sprintf("%d linked obligation(s) remain unmet.", unmetObligations)
				lifecycleSourceKind = "knowledge"
				lifecycleSourceID = firstRefOrEmpty(g.ObligationIDs)
			} else {
				lifecycleReason = "Work marked done/closed without current canonically bound proof for the observed candidate."
				if len(pendingProofIDs) > 0 {
					lifecycleSourceKind = "proof"
					lifecycleSourceID = pendingProofIDs[0]
				}
			}
		case hasObservedActivity:
			lifecycle = CapsuleStateObserved
			lifecycleReason = "Observed active work, events, or workspace bindings in snapshot."
			if len(g.EventIDs) > 0 {
				lifecycleSourceKind = "event"
				lifecycleSourceID = g.EventIDs[0]
			} else if len(g.WorkspaceIDs) > 0 {
				lifecycleSourceKind = "workspace"
				lifecycleSourceID = g.WorkspaceIDs[0]
			}
		default:
			lifecycle = CapsuleStateDraftProposed
			lifecycleReason = "Proposed tasks recorded with no observed execution activity or proof."
		}

		confidenceBasis := []string{}
		confidenceBasis = append(confidenceBasis, supportingProofIDs...)
		confidenceBasis = append(confidenceBasis, contradictingProofIDs...)
		confidenceBasis = append(confidenceBasis, staleProofIDs...)
		confidenceBasis = append(confidenceBasis, pendingProofIDs...)
		if len(confidenceBasis) == 0 && len(g.TaskIDs) > 0 {
			confidenceBasis = append(confidenceBasis, "task:"+g.TaskIDs[0])
		}
		confidence := CapsuleClaimConfidence{
			ProvenCount:          len(supportingProofIDs),
			PendingCount:         len(pendingProofIDs),
			StaleCount:           len(staleProofIDs),
			ContradictingCount:   len(contradictingProofIDs),
			UnmetObligationCount: unmetObligations,
			UnknownFieldCount:    len(unknowns),
			BasisRefs:            sortedCapsuleRefs(confidenceBasis),
		}
		switch {
		case len(contradictions) > 0:
			confidence.Level = "contradicted"
			confidence.Rationale = fmt.Sprintf("Contradicted by %d conflicting record(s); both supporting and contradicting anchors preserved.", len(contradictions))
		case (acc.rebaseLineage != nil && acc.rebaseLineage.BaselineChanged) || s.Source.Freshness == "stale" || (len(staleProofIDs) > 0 && len(supportingProofIDs) == 0):
			confidence.Level = "stale_evidence"
			confidence.Rationale = "Existing proof or observation is stale relative to current head or baseline."
		case lifecycle == CapsuleStateProven:
			confidence.Level = "proven_current"
			confidence.Rationale = fmt.Sprintf("%d current canonically bound proof record(s) cover all completed tasks and obligations.", len(supportingProofIDs))
		case len(supportingProofIDs) > 0:
			confidence.Level = "partially_evidenced"
			confidence.Rationale = fmt.Sprintf("%d current proof record(s) observed, but work, obligations, or files remain incomplete.", len(supportingProofIDs))
		case len(pendingProofIDs) > 0 || g.CompletedTasks > 0 || g.ClosedTasks > 0:
			confidence.Level = "claimed_unverified"
			confidence.Rationale = "Recorded completion or claim exists without current canonically bound verification."
		default:
			confidence.Level = "unproven"
			confidence.Rationale = "No verification proof records linked to this capsule."
		}

		caption := buildCapsuleContractCaption(g.Title, lifecycle, confidence, len(g.TaskIDs), len(fileLinks), len(overlaps), len(unknowns))

		traces := []LabelSourceTrace{}
		revToken := firstNonEmpty(observedHead, s.Source.Watermark)

		titleSrcKind, titleSrcID, titleAuth := "task", firstRefOrEmpty(g.TaskIDs), "authoritative_operational"
		if g.IntentAnchor != "" && len(knowledgeByID[g.IntentAnchor]) > 0 {
			titleSrcKind = "knowledge"
			titleSrcID = g.IntentAnchor
			titleAuth = "authored_input"
		}
		traces = append(traces, LabelSourceTrace{
			LabelField:     "title",
			DisplayedValue: g.Title,
			SourceKind:     titleSrcKind,
			SourceID:       firstNonEmpty(titleSrcID, g.ID),
			SourceRevision: revToken,
			ObservedAt:     s.GeneratedAt,
			Authority:      titleAuth,
		})

		traces = append(traces, LabelSourceTrace{
			LabelField:     "caption",
			DisplayedValue: caption,
			SourceKind:     titleSrcKind,
			SourceID:       firstNonEmpty(titleSrcID, g.ID),
			SourceRevision: revToken,
			ObservedAt:     s.GeneratedAt,
			Authority:      "derived_presentation",
		})

		traces = append(traces, LabelSourceTrace{
			LabelField:     "lifecycle_state",
			DisplayedValue: string(lifecycle),
			SourceKind:     lifecycleSourceKind,
			SourceID:       firstNonEmpty(lifecycleSourceID, g.ID),
			SourceRevision: revToken,
			ObservedAt:     s.GeneratedAt,
			Authority:      "derived_presentation",
		})

		traces = append(traces, LabelSourceTrace{
			LabelField:     "outcome_category",
			DisplayedValue: category,
			SourceKind:     categorySourceKind,
			SourceID:       firstNonEmpty(categorySourceID, g.ID),
			SourceRevision: revToken,
			ObservedAt:     s.GeneratedAt,
			Authority:      "authored_input",
		})

		confSrcKind := "proof"
		confSrcID := firstRefOrEmpty(confidence.BasisRefs)
		if strings.HasPrefix(confSrcID, "task:") {
			confSrcKind = "task"
			confSrcID = strings.TrimPrefix(confSrcID, "task:")
		} else if confSrcID == "" {
			confSrcKind = "task"
			confSrcID = firstNonEmpty(firstRefOrEmpty(g.TaskIDs), g.ID)
		}
		traces = append(traces, LabelSourceTrace{
			LabelField:     "claim_confidence",
			DisplayedValue: confidence.Level,
			SourceKind:     confSrcKind,
			SourceID:       confSrcID,
			SourceRevision: revToken,
			ObservedAt:     s.GeneratedAt,
			Authority:      "derived_presentation",
		})

		traces = append(traces, LabelSourceTrace{
			LabelField:     "agent_custody",
			DisplayedValue: custody.CustodyState,
			SourceKind:     custodySourceKind,
			SourceID:       firstNonEmpty(custodySourceID, g.ID),
			SourceRevision: revToken,
			ObservedAt:     s.GeneratedAt,
			Authority:      "authoritative_operational",
		})

		if baselineCommit != "" {
			traces = append(traces, LabelSourceTrace{
				LabelField:     "baseline_commit",
				DisplayedValue: baselineCommit,
				SourceKind:     "snapshot_source",
				SourceID:       firstNonEmpty(baselineSourceRef, s.Source.Repository),
				SourceRevision: baselineCommit,
				ObservedAt:     s.GeneratedAt,
				Authority:      "artifact_ref",
			})
		}

		for _, fl := range fileLinks {
			traces = append(traces, LabelSourceTrace{
				LabelField:     "file_links:" + fl.Path,
				DisplayedValue: fl.Path + " (" + fl.Status + ")",
				SourceKind:     "file_anchor",
				SourceID:       firstNonEmpty(fl.SourceRef, fl.Path),
				SourceRevision: revToken,
				ObservedAt:     s.GeneratedAt,
				Authority:      "artifact_ref",
			})
		}

		for _, ov := range overlaps {
			traces = append(traces, LabelSourceTrace{
				LabelField:     "overlapping_outcomes:" + ov.CapsuleID,
				DisplayedValue: ov.Title,
				SourceKind:     "relation",
				SourceID:       firstNonEmpty(firstRefOrEmpty(ov.SourceRefs), ov.CapsuleID),
				SourceRevision: revToken,
				ObservedAt:     s.GeneratedAt,
				Authority:      "derived_presentation",
			})
		}

		for _, unk := range unknowns {
			traces = append(traces, LabelSourceTrace{
				LabelField:     "unknown_fields:" + unk.Field,
				DisplayedValue: unk.Reason,
				SourceKind:     "snapshot_source",
				SourceID:       firstNonEmpty(firstRefOrEmpty(unk.SourceRefs), g.ID),
				SourceRevision: revToken,
				ObservedAt:     s.GeneratedAt,
				Authority:      "derived_presentation",
			})
		}

		for _, con := range contradictions {
			traces = append(traces, LabelSourceTrace{
				LabelField:     "contradictions:" + con.ContradictionID,
				DisplayedValue: con.Summary,
				SourceKind:     "proof",
				SourceID:       firstNonEmpty(firstRefOrEmpty(con.ContradictingRefs), con.ContradictionID),
				SourceRevision: revToken,
				ObservedAt:     s.GeneratedAt,
				Authority:      "assertion",
			})
			for _, ref := range con.SupportingRefs {
				traces = append(traces, LabelSourceTrace{
					LabelField:     "contradiction_supporting:" + con.ContradictionID,
					DisplayedValue: ref,
					SourceKind:     "proof",
					SourceID:       ref,
					SourceRevision: revToken,
					ObservedAt:     s.GeneratedAt,
					Authority:      "assertion",
				})
			}
			for _, ref := range con.ContradictingRefs {
				traces = append(traces, LabelSourceTrace{
					LabelField:     "contradiction_contradicting:" + con.ContradictionID,
					DisplayedValue: ref,
					SourceKind:     "proof",
					SourceID:       ref,
					SourceRevision: revToken,
					ObservedAt:     s.GeneratedAt,
					Authority:      "assertion",
				})
			}
		}

		if len(acc.splitFrom) > 0 {
			traces = append(traces, LabelSourceTrace{
				LabelField:     "lineage.split_from",
				DisplayedValue: strings.Join(acc.splitFrom, ","),
				SourceKind:     "relation",
				SourceID:       firstNonEmpty(firstRefOrEmpty(acc.provenanceRefs), acc.splitFrom[0]),
				SourceRevision: revToken,
				ObservedAt:     s.GeneratedAt,
				Authority:      "immutable_history",
			})
		}
		if len(acc.mergedFrom) > 0 {
			traces = append(traces, LabelSourceTrace{
				LabelField:     "lineage.merged_from",
				DisplayedValue: strings.Join(acc.mergedFrom, ","),
				SourceKind:     "relation",
				SourceID:       firstNonEmpty(firstRefOrEmpty(acc.provenanceRefs), acc.mergedFrom[0]),
				SourceRevision: revToken,
				ObservedAt:     s.GeneratedAt,
				Authority:      "immutable_history",
			})
		}
		if acc.supersededBy != "" {
			traces = append(traces, LabelSourceTrace{
				LabelField:     "lineage.superseded_by",
				DisplayedValue: acc.supersededBy,
				SourceKind:     "relation",
				SourceID:       firstNonEmpty(firstRefOrEmpty(acc.provenanceRefs), acc.supersededBy),
				SourceRevision: revToken,
				ObservedAt:     s.GeneratedAt,
				Authority:      "immutable_history",
			})
		}
		if acc.rebaseLineage != nil && acc.rebaseLineage.BaselineChanged {
			traces = append(traces, LabelSourceTrace{
				LabelField:     "lineage.rebase",
				DisplayedValue: acc.rebaseLineage.PriorBaselineCommit + " -> " + acc.rebaseLineage.NewBaselineCommit,
				SourceKind:     "prior_capsule",
				SourceID:       firstNonEmpty(firstRefOrEmpty(acc.rebaseLineage.SourceRefs), acc.rebaseLineage.PriorBaselineCommit),
				SourceRevision: acc.rebaseLineage.NewBaselineCommit,
				ObservedAt:     s.GeneratedAt,
				Authority:      "artifact_ref",
			})
		}

		lineage := CapsuleLineage{
			StableKey:      stableKey,
			ParentIDs:      sortedCapsuleRefs(acc.parentIDs),
			SplitFrom:      sortedCapsuleRefs(acc.splitFrom),
			MergedFrom:     sortedCapsuleRefs(acc.mergedFrom),
			SupersededBy:   acc.supersededBy,
			ReworkCount:    acc.reworkCount,
			RebaseLineage:  acc.rebaseLineage,
			ProvenanceRefs: sortedCapsuleRefs(acc.provenanceRefs),
		}
		if lineage.ParentIDs == nil {
			lineage.ParentIDs = []string{}
		}
		if lineage.SplitFrom == nil {
			lineage.SplitFrom = []string{}
		}
		if lineage.MergedFrom == nil {
			lineage.MergedFrom = []string{}
		}
		if lineage.ProvenanceRefs == nil {
			lineage.ProvenanceRefs = []string{}
		}

		contracts[g.ID] = &EvolutionCapsuleContract{
			CapsuleID:                 g.ID,
			SchemaVersion:             EvolutionCapsuleContractSchema,
			ContractVersion:           1,
			PresentationOnly:          true,
			GovernsAcceptance:         false,
			Title:                     g.Title,
			Caption:                   caption,
			RecordedCaptions:          slices.Clone(g.RecordedCaptions),
			OutcomeCategory:           category,
			LifecycleState:            lifecycle,
			LifecycleReason:           lifecycleReason,
			OriginatingRequests:       originating,
			Obligations:               obligations,
			BaselineRef:               baselineRef,
			BaselineCommit:            baselineCommit,
			BaselineTree:              baselineTree,
			ObservedWorkspaceSnapshot: wsSnap,
			AgentCustody:              custody,
			ImpactedContracts:         impacted,
			SourceAnchors:             anchors,
			FileLinks:                 fileLinks,
			RelatedOutcomes:           relatedOutcomes,
			OverlappingOutcomes:       overlaps,
			ProofReferences:           proofRefs,
			Contradictions:            contradictions,
			ClaimConfidence:           confidence,
			UnknownFields:             unknowns,
			Lineage:                   lineage,
			LabelTraces:               sortLabelTraces(traces),
		}
	}

	return baselineRef, baselineCommit, baselineTree, contracts
}

func firstRefOrEmpty(list []string) string {
	if len(list) == 0 {
		return ""
	}
	return list[0]
}

func shortSHA(sha string) string {
	if len(sha) > 12 {
		return sha[:12]
	}
	return sha
}
