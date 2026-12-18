package snapshot

import (
	"crypto/sha256"
	"fmt"
	"slices"
	"strings"

	"github.com/DecapodLabs/darkmatter/internal/localgit"
)

const (
	LiveEvolutionCapsuleSchema = "darkmatter.live_evolution_capsules.v1"
	LiveCapsuleGroupingVersion = "semantic-outcome-grouping.v1"
)

type LiveCapsuleGroupingPolicy struct {
	Version             string `json:"version"`
	Auditable           bool   `json:"auditable"`
	CompletenessClaimed bool   `json:"completeness_claimed"`
	Note                string `json:"note"`
}

type LiveWorkspaceSummary struct {
	WorktreeID         string `json:"worktree_id"`
	IsLinkedWorktree   bool   `json:"is_linked_worktree"`
	Branch             string `json:"branch"`
	HeadSHA            string `json:"head_sha"`
	HeadTreeSHA        string `json:"head_tree_sha,omitempty"`
	Dirty              bool   `json:"dirty"`
	CommitsAhead       int    `json:"commits_ahead"`
	CommitsBehind      int    `json:"commits_behind"`
	CommittedDiffCount int    `json:"committed_diff_count"`
	StagedCount        int    `json:"staged_count"`
	UnstagedCount      int    `json:"unstaged_count"`
	UntrackedCount     int    `json:"untracked_count"`
	TotalChangedFiles  int    `json:"total_changed_files"`
	WorkspaceDigest    string `json:"workspace_digest"`
}

type ProspectiveDeliverySummary struct {
	ProposedScopeCount             int      `json:"proposed_scope_count"`
	ActualChangedFiles             int      `json:"actual_changed_files"`
	UncommittedFiles               int      `json:"uncommitted_files"`
	ExecutedChecks                 int      `json:"executed_checks"`
	VerifiedChecks                 int      `json:"verified_checks"`
	FailedChecks                   int      `json:"failed_checks"`
	StaleChecks                    int      `json:"stale_checks"`
	PublishedHeadSHA               string   `json:"published_head_sha,omitempty"`
	DriftDetected                  bool     `json:"drift_detected"`
	DriftReasons                   []string `json:"drift_reasons"`
	ExpectedValidationRequirements []string `json:"expected_validation_requirements"`
}

type CapsuleEvidenceBreakdown struct {
	Claimed           []string `json:"claimed"`
	Observed          []string `json:"observed"`
	Verified          []string `json:"verified"`
	StaleOrMismatched []string `json:"stale_or_mismatched"`
}

type CapsuleFileAnchor struct {
	Path          string   `json:"path"`
	ChangeKind    string   `json:"change_kind"`
	States        []string `json:"states"`
	Additions     int      `json:"additions,omitempty"`
	Deletions     int      `json:"deletions,omitempty"`
	Component     string   `json:"component,omitempty"`
	ContentDigest string   `json:"content_digest,omitempty"`
}

type LiveEvolutionCapsule struct {
	ID                 string                   `json:"id"`
	Category           string                   `json:"category"`
	Caption            string                   `json:"caption"`
	IntentSummary      string                   `json:"intent_summary"`
	IntentAnchor       string                   `json:"intent_anchor,omitempty"`
	ClaimedByAgent     bool                     `json:"claimed_by_agent"`
	RecordedCaptions   []string                 `json:"recorded_captions,omitempty"`
	State              string                   `json:"state"`
	Confidence         string                   `json:"confidence"`
	AffectedComponents []string                 `json:"affected_components"`
	AffectedContracts  []string                 `json:"affected_contracts"`
	Evidence           CapsuleEvidenceBreakdown `json:"evidence"`
	RemainingRisks     []string                 `json:"remaining_risks"`
	TaskIDs            []string                 `json:"task_ids"`
	ObligationIDs      []string                 `json:"obligation_ids"`
	ProofIDs           []string                 `json:"proof_ids"`
	EventIDs           []string                 `json:"event_ids"`
	WorkspaceIDs       []string                 `json:"workspace_ids"`
	Anchors            []CapsuleFileAnchor      `json:"anchors"`
	BaselineRef        string                   `json:"baseline_ref"`
	BaselineCommitSHA  string                   `json:"baseline_commit_sha"`
	BaselineTreeSHA    string                   `json:"baseline_tree_sha"`
	WorkspaceHeadSHA   string                   `json:"workspace_head_sha"`
	WorkspaceDirty     bool                     `json:"workspace_dirty"`
}

type LiveCapsuleCoverage struct {
	ClassifiedFiles        int  `json:"classified_files"`
	UnclassifiedFiles      int  `json:"unclassified_files"`
	TotalLiveFiles         int  `json:"total_live_files"`
	HasUnclassifiedChanges bool `json:"has_unclassified_changes"`
	CompletenessVerified   bool `json:"completeness_verified"`
}

type LiveEvolutionCapsuleProjection struct {
	SchemaVersion          string                         `json:"schema_version"`
	ReadOnly               bool                           `json:"read_only"`
	Repository             string                         `json:"repository"`
	CheckoutID             string                         `json:"checkout_id,omitempty"`
	ObservedAt             string                         `json:"observed_at"`
	Freshness              string                         `json:"freshness"`
	ObservationConsistency string                         `json:"observation_consistency"`
	ConsistencyReason      string                         `json:"consistency_reason,omitempty"`
	GroupingPolicy         LiveCapsuleGroupingPolicy      `json:"grouping_policy"`
	Baseline               localgit.PinnedBaseline        `json:"baseline"`
	Workspace              LiveWorkspaceSummary           `json:"workspace"`
	ProspectiveDelivery    ProspectiveDeliverySummary     `json:"prospective_delivery"`
	Capsules               []LiveEvolutionCapsule         `json:"capsules"`
	UnclassifiedChanges    []localgit.WorkspaceFileChange `json:"unclassified_changes"`
	UnclassifiedEventIDs   []string                       `json:"unclassified_event_ids"`
	UnclassifiedProofIDs   []string                       `json:"unclassified_proof_ids"`
	Coverage               LiveCapsuleCoverage            `json:"coverage"`
}

func BuildLiveEvolutionCapsules(snap Snapshot, obs localgit.LiveObservation) LiveEvolutionCapsuleProjection {
	snap.EnsureNonNilSlices()
	if snap.Capsules == nil {
		snap.BuildEvolutionCapsules()
	}

	taskByID := make(map[string]Task, len(snap.Tasks))
	for _, t := range snap.Tasks {
		taskByID[t.ID] = t
	}
	proofByID := make(map[string]Proof, len(snap.Proofs))
	for _, p := range snap.Proofs {
		proofByID[p.ID] = p
	}
	obligationByID := make(map[string]KnowledgeItem)
	intentByID := make(map[string]KnowledgeItem)
	sortedKnowledge := slices.Clone(snap.Knowledge)
	slices.SortFunc(sortedKnowledge, func(a, b KnowledgeItem) int {
		if c := strings.Compare(a.ID, b.ID); c != 0 {
			return c
		}
		if c := strings.Compare(a.Title, b.Title); c != 0 {
			return c
		}
		return strings.Compare(a.Content, b.Content)
	})
	for _, k := range sortedKnowledge {
		switch k.Kind {
		case "obligation":
			obligationByID[k.ID] = k
		case "intent", "commitment":
			if _, exists := intentByID[k.ID]; !exists {
				intentByID[k.ID] = k
			}
		}
	}

	observedAt := obs.ObservedAt
	if observedAt == "" {
		observedAt = snap.GeneratedAt
	}
	freshness := combineFreshness(snap.Source.Freshness, obs.Freshness, obs.ObservationConsistency)

	uncommittedCount := countUniqueUncommitted(obs.Workspace.Changes)
	wsSummary := LiveWorkspaceSummary{
		WorktreeID:         obs.Workspace.WorktreeID,
		IsLinkedWorktree:   obs.Workspace.IsLinkedWorktree,
		Branch:             obs.Workspace.Branch,
		HeadSHA:            obs.Workspace.HeadSHA,
		HeadTreeSHA:        obs.Workspace.HeadTreeSHA,
		Dirty:              obs.Workspace.Dirty,
		CommitsAhead:       obs.Workspace.CommitsAhead,
		CommitsBehind:      obs.Workspace.CommitsBehind,
		CommittedDiffCount: obs.Workspace.CommittedDiffCount,
		StagedCount:        obs.Workspace.StagedCount,
		UnstagedCount:      obs.Workspace.UnstagedCount,
		UntrackedCount:     obs.Workspace.UntrackedCount,
		TotalChangedFiles:  len(obs.Workspace.Changes),
		WorkspaceDigest:    obs.Workspace.WorkspaceDigest,
	}

	matchedPaths := make(map[string]bool, len(obs.Workspace.Changes))
	capsules := make([]LiveEvolutionCapsule, 0, len(snap.Capsules.Items))
	expectedValidation := []string{}
	executedChecks, verifiedChecks, failedChecks, staleChecks := 0, 0, 0, 0
	publishedHeadSHA := ""

	sortedProofs := slices.Clone(snap.Proofs)
	slices.SortFunc(sortedProofs, func(a, b Proof) int {
		if c := strings.Compare(a.ID, b.ID); c != 0 {
			return c
		}
		return strings.Compare(a.CandidateSHA, b.CandidateSHA)
	})
	for _, p := range sortedProofs {
		if p.CandidateSHA != "" && isPassingProofStatus(p.Status) {
			if obs.Workspace.HeadSHA != "" && strings.EqualFold(p.CandidateSHA, obs.Workspace.HeadSHA) {
				publishedHeadSHA = p.CandidateSHA
				break
			}
			if publishedHeadSHA == "" {
				publishedHeadSHA = p.CandidateSHA
			}
		}
	}

	for _, base := range snap.Capsules.Items {
		anchors := matchLiveChangesForCapsule(base, taskByID, obs.Workspace.Changes)
		for _, a := range anchors {
			matchedPaths[a.Path] = true
		}

		components := slices.Clone(base.Components)
		contracts := []string{}
		hasImplChanges := false
		hasTestChanges := false
		hasLiveUncommitted := false
		for _, a := range anchors {
			if a.Component != "" {
				components = append(components, a.Component)
			}
			if isContractPath(a.Path) {
				contracts = append(contracts, a.Path)
			}
			if isTestPath(a.Path) {
				hasTestChanges = true
			} else if isImplPath(a.Path) {
				hasImplChanges = true
			}
			for _, st := range a.States {
				if st == "staged" || st == "unstaged" || st == "untracked" {
					hasLiveUncommitted = true
				}
			}
		}
		components = sortedCapsuleRefs(components)
		contracts = sortedCapsuleRefs(contracts)

		evidence := CapsuleEvidenceBreakdown{
			Claimed:           []string{},
			Observed:          []string{},
			Verified:          []string{},
			StaleOrMismatched: []string{},
		}
		for _, tid := range base.TaskIDs {
			if t, ok := taskByID[tid]; ok {
				label := strings.TrimSpace(t.Title)
				if label == "" {
					label = t.ID
				}
				evidence.Claimed = append(evidence.Claimed, fmt.Sprintf("task %s (%s): %s", t.ID, NormalizeTaskStatus(t.Status), label))
			}
		}
		if len(anchors) > 0 {
			evidence.Observed = append(evidence.Observed, fmt.Sprintf("%d live file changes relative to %s (%s)", len(anchors), obs.Baseline.DisplayRef, liveCapsuleShortSHA(obs.Baseline.CommitSHA)))
		}
		if len(base.EventIDs) > 0 {
			evidence.Observed = append(evidence.Observed, fmt.Sprintf("%d recorded governance events", len(base.EventIDs)))
		}

		capVerified, capFailed, capStale := 0, 0, 0
		for _, pid := range base.ProofIDs {
			p, ok := proofByID[pid]
			if !ok {
				continue
			}
			executedChecks++
			label := strings.TrimSpace(p.Summary)
			if label == "" {
				label = p.ID
			}
			if isFailedProofStatus(p.Status) {
				failedChecks++
				capFailed++
				evidence.StaleOrMismatched = append(evidence.StaleOrMismatched, fmt.Sprintf("failed proof %s: %s", p.ID, label))
				continue
			}
			if isPassingProofStatus(p.Status) {
				if !obs.Workspace.Dirty && obs.ObservationConsistency == localgit.ConsistencyConsistent &&
					p.CandidateSHA != "" && obs.Workspace.HeadSHA != "" && strings.EqualFold(p.CandidateSHA, obs.Workspace.HeadSHA) {
					verifiedChecks++
					capVerified++
					evidence.Verified = append(evidence.Verified, fmt.Sprintf("verified on HEAD %s (%s): %s", liveCapsuleShortSHA(obs.Workspace.HeadSHA), p.ID, label))
				} else {
					staleChecks++
					capStale++
					reason := staleProofReason(p, obs)
					evidence.StaleOrMismatched = append(evidence.StaleOrMismatched, fmt.Sprintf("%s (%s): %s", reason, p.ID, label))
				}
			}
		}

		risks := []string{}
		if base.BlockedTasks > 0 {
			risks = append(risks, fmt.Sprintf("%d blocked tasks remain unresolved", base.BlockedTasks))
		}
		for _, oid := range base.ObligationIDs {
			if ob, ok := obligationByID[oid]; ok {
				st := strings.ToLower(strings.TrimSpace(ob.Status))
				if st != "met" && st != "satisfied" && st != "verified" && st != "closed" {
					title := strings.TrimSpace(ob.Title)
					if title == "" {
						title = ob.ID
					}
					risks = append(risks, fmt.Sprintf("unmet obligation %s: %s", ob.ID, title))
					expectedValidation = append(expectedValidation, fmt.Sprintf("Satisfy obligation %s (%s)", ob.ID, title))
				}
			}
		}
		if hasLiveUncommitted {
			risks = append(risks, "uncommitted staged/unstaged/untracked edits invalidate prior validation")
			expectedValidation = append(expectedValidation, fmt.Sprintf("Commit and validate live edits for %s", base.Title))
		}
		if capStale > 0 {
			risks = append(risks, fmt.Sprintf("%d recorded verification receipts are stale or mismatched for live workspace", capStale))
		}
		if capFailed > 0 {
			risks = append(risks, fmt.Sprintf("%d proof checks failed", capFailed))
		}
		if hasImplChanges && !hasTestChanges {
			risks = append(risks, "no test changes observed for modified implementation files (omitted regression risk)")
		}
		if len(base.RecordedCaptions) > 1 {
			risks = append(risks, "conflicting recorded captions require human review")
		}
		if obs.ObservationConsistency == localgit.ConsistencyNonAtomicDrift {
			risks = append(risks, "observation experienced non-atomic drift; refresh before relying on state")
		}

		intentSummary := buildIntentSummary(base, intentByID, taskByID)
		state, confidence := deriveLiveCapsuleStateAndConfidence(base, anchors, capVerified, capFailed, capStale, hasLiveUncommitted, obs)
		category := classifyCapsuleCategory(base, anchors, contracts, capFailed)

		idSum := sha256.Sum256([]byte(snap.Source.Repository + "\x00live\x00" + base.ID))
		capsules = append(capsules, LiveEvolutionCapsule{
			ID:                 fmt.Sprintf("live_capsule:%x", idSum[:12]),
			Category:           category,
			Caption:            base.Title,
			IntentSummary:      intentSummary,
			IntentAnchor:       base.IntentAnchor,
			ClaimedByAgent:     true,
			RecordedCaptions:   slices.Clone(base.RecordedCaptions),
			State:              state,
			Confidence:         confidence,
			AffectedComponents: components,
			AffectedContracts:  contracts,
			Evidence:           evidence,
			RemainingRisks:     risks,
			TaskIDs:            nonNilSlice(base.TaskIDs),
			ObligationIDs:      nonNilSlice(base.ObligationIDs),
			ProofIDs:           nonNilSlice(base.ProofIDs),
			EventIDs:           nonNilSlice(base.EventIDs),
			WorkspaceIDs:       nonNilSlice(base.WorkspaceIDs),
			Anchors:            anchors,
			BaselineRef:        obs.Baseline.Ref,
			BaselineCommitSHA:  obs.Baseline.CommitSHA,
			BaselineTreeSHA:    obs.Baseline.TreeSHA,
			WorkspaceHeadSHA:   obs.Workspace.HeadSHA,
			WorkspaceDirty:     obs.Workspace.Dirty,
		})
	}

	unclassifiedChanges := make([]localgit.WorkspaceFileChange, 0)
	for _, ch := range obs.Workspace.Changes {
		if !matchedPaths[ch.Path] {
			unclassifiedChanges = append(unclassifiedChanges, ch)
		}
	}

	for _, pid := range snap.Capsules.UnclassifiedProofs {
		p, ok := proofByID[pid]
		if !ok {
			continue
		}
		executedChecks++
		if isFailedProofStatus(p.Status) {
			failedChecks++
		} else if isPassingProofStatus(p.Status) {
			if !obs.Workspace.Dirty && obs.ObservationConsistency == localgit.ConsistencyConsistent &&
				p.CandidateSHA != "" && obs.Workspace.HeadSHA != "" && strings.EqualFold(p.CandidateSHA, obs.Workspace.HeadSHA) {
				verifiedChecks++
			} else {
				staleChecks++
			}
		}
	}

	driftReasons := []string{}
	if obs.Workspace.Dirty {
		driftReasons = append(driftReasons, "uncommitted_workspace_changes")
		expectedValidation = append(expectedValidation, "Run full validation after committing staged/unstaged/untracked changes")
	}
	if len(unclassifiedChanges) > 0 {
		driftReasons = append(driftReasons, "unclassified_live_changes")
		expectedValidation = append(expectedValidation, fmt.Sprintf("Review or link %d unclassified live workspace files", len(unclassifiedChanges)))
	}
	if staleChecks > 0 {
		driftReasons = append(driftReasons, "stale_validation_for_live_head")
	}
	if obs.Baseline.RefSeparationDistinct {
		driftReasons = append(driftReasons, "baseline_refs_diverged")
	}
	if obs.ObservationConsistency == localgit.ConsistencyNonAtomicDrift {
		driftReasons = append(driftReasons, "non_atomic_observation_drift")
	} else if obs.ObservationConsistency == localgit.ConsistencyDegraded {
		driftReasons = append(driftReasons, "degraded_observation")
	}
	if publishedHeadSHA != "" && obs.Workspace.HeadSHA != "" && !strings.EqualFold(publishedHeadSHA, obs.Workspace.HeadSHA) {
		driftReasons = append(driftReasons, "head_diverged_from_verified_candidate")
	}

	expectedValidation = sortedCapsuleRefs(expectedValidation)
	if len(expectedValidation) == 0 && len(obs.Workspace.Changes) > 0 && verifiedChecks == 0 {
		expectedValidation = []string{"Run full validation against current candidate commit"}
	}

	coverage := LiveCapsuleCoverage{
		ClassifiedFiles:        len(matchedPaths),
		UnclassifiedFiles:      len(unclassifiedChanges),
		TotalLiveFiles:         len(obs.Workspace.Changes),
		HasUnclassifiedChanges: len(unclassifiedChanges) > 0,
		CompletenessVerified:   false,
	}

	return LiveEvolutionCapsuleProjection{
		SchemaVersion:          LiveEvolutionCapsuleSchema,
		ReadOnly:               true,
		Repository:             snap.Source.Repository,
		CheckoutID:             snap.Source.CheckoutID,
		ObservedAt:             observedAt,
		Freshness:              freshness,
		ObservationConsistency: obs.ObservationConsistency,
		ConsistencyReason:      obs.ConsistencyReason,
		GroupingPolicy: LiveCapsuleGroupingPolicy{
			Version:             LiveCapsuleGroupingVersion,
			Auditable:           true,
			CompletenessClaimed: false,
			Note:                "Semantic capsules group live workspace changes by explicit intent, task, and component bindings. Agent descriptions are claims, not proof; unclassified live changes remain explicit.",
		},
		Baseline:  obs.Baseline,
		Workspace: wsSummary,
		ProspectiveDelivery: ProspectiveDeliverySummary{
			ProposedScopeCount:             len(snap.Capsules.Items),
			ActualChangedFiles:             len(obs.Workspace.Changes),
			UncommittedFiles:               uncommittedCount,
			ExecutedChecks:                 executedChecks,
			VerifiedChecks:                 verifiedChecks,
			FailedChecks:                   failedChecks,
			StaleChecks:                    staleChecks,
			PublishedHeadSHA:               publishedHeadSHA,
			DriftDetected:                  len(driftReasons) > 0,
			DriftReasons:                   driftReasons,
			ExpectedValidationRequirements: expectedValidation,
		},
		Capsules:             capsules,
		UnclassifiedChanges:  unclassifiedChanges,
		UnclassifiedEventIDs: nonNilSlice(snap.Capsules.UnclassifiedEvents),
		UnclassifiedProofIDs: nonNilSlice(snap.Capsules.UnclassifiedProofs),
		Coverage:             coverage,
	}
}

func BuildDegradedLiveEvolutionCapsules(snap Snapshot, reason string) LiveEvolutionCapsuleProjection {
	headSHA := snap.Source.HeadCommit
	if headSHA == "" {
		headSHA = snap.Source.HeadSHA
	}
	base := localgit.PinnedBaseline{
		Role:       localgit.BaselineRoleExplicitRef,
		Ref:        "",
		DisplayRef: "unavailable",
		Candidates: []localgit.BaselineCandidate{},
	}
	if snap.Source.FixtureBaseline != nil {
		base.Ref = snap.Source.FixtureBaseline.Ref
		base.DisplayRef = snap.Source.FixtureBaseline.Ref
		base.CommitSHA = snap.Source.FixtureBaseline.Commit
	}
	obs := localgit.LiveObservation{
		Baseline: base,
		Workspace: localgit.LiveWorkspaceState{
			WorktreeID: "unavailable",
			Branch:     snap.Source.Branch,
			HeadSHA:    headSHA,
			Changes:    []localgit.WorkspaceFileChange{},
		},
		ObservationConsistency: localgit.ConsistencyDegraded,
		ConsistencyReason:      reason,
		Freshness:              localgit.FreshnessDegraded,
		ObservedAt:             snap.GeneratedAt,
	}
	proj := BuildLiveEvolutionCapsules(snap, obs)
	if snap.Source.Mode == "fixture" {
		proj.Freshness = "fixture"
	} else if snap.Source.Mode == "disconnected" {
		proj.Freshness = "disconnected"
	}
	return proj
}

func matchLiveChangesForCapsule(base EvolutionCapsule, taskByID map[string]Task, changes []localgit.WorkspaceFileChange) []CapsuleFileAnchor {
	if len(changes) == 0 {
		return []CapsuleFileAnchor{}
	}
	compPrefixes := make([]string, 0, len(base.Components))
	for _, c := range base.Components {
		trimmed := strings.Trim(strings.TrimSpace(c), "/")
		if trimmed != "" {
			compPrefixes = append(compPrefixes, strings.ToLower(trimmed))
		}
	}
	taskTexts := make([]string, 0, len(base.TaskIDs)+1)
	if base.Title != "" {
		taskTexts = append(taskTexts, strings.ToLower(base.Title))
	}
	for _, tid := range base.TaskIDs {
		if t, ok := taskByID[tid]; ok {
			if t.Title != "" {
				taskTexts = append(taskTexts, strings.ToLower(t.Title))
			}
			if t.Description != "" {
				taskTexts = append(taskTexts, strings.ToLower(t.Description))
			}
		}
	}

	anchors := []CapsuleFileAnchor{}
	for _, ch := range changes {
		lowerPath := strings.ToLower(ch.Path)
		lowerComp := strings.ToLower(ch.Component)
		matched := false
		for _, pref := range compPrefixes {
			if lowerComp == pref || lowerPath == pref || strings.HasPrefix(lowerPath, pref+"/") {
				matched = true
				break
			}
		}
		if !matched {
			for _, txt := range taskTexts {
				if strings.Contains(txt, lowerPath) {
					matched = true
					break
				}
			}
		}
		if matched {
			anchors = append(anchors, CapsuleFileAnchor{
				Path:          ch.Path,
				ChangeKind:    ch.ChangeKind,
				States:        slices.Clone(ch.States),
				Additions:     ch.Additions,
				Deletions:     ch.Deletions,
				Component:     ch.Component,
				ContentDigest: ch.ContentDigest,
			})
		}
	}
	return anchors
}

func buildIntentSummary(base EvolutionCapsule, intentByID map[string]KnowledgeItem, taskByID map[string]Task) string {
	if base.IntentAnchor != "" {
		if k, ok := intentByID[base.IntentAnchor]; ok {
			if content := strings.TrimSpace(k.Content); content != "" {
				return content
			}
			if title := strings.TrimSpace(k.Title); title != "" {
				return title
			}
		}
	}
	for _, tid := range base.TaskIDs {
		if t, ok := taskByID[tid]; ok && strings.TrimSpace(t.Description) != "" {
			return strings.TrimSpace(t.Description)
		}
	}
	return fmt.Sprintf("Linked to %d recorded tasks for %s.", len(base.TaskIDs), base.Title)
}

func deriveLiveCapsuleStateAndConfidence(
	base EvolutionCapsule,
	anchors []CapsuleFileAnchor,
	verifiedCount, failedCount, staleCount int,
	hasLiveUncommitted bool,
	obs localgit.LiveObservation,
) (string, string) {
	if base.BlockedTasks > 0 || failedCount > 0 {
		if staleCount > 0 {
			return "blocked", "stale_invalidated"
		}
		return "blocked", "observed_only"
	}
	if hasLiveUncommitted || (obs.Workspace.Dirty && staleCount > 0) {
		if staleCount > 0 {
			return "stale_due_to_live_edits", "stale_invalidated"
		}
		return "in_progress_live", "observed_only"
	}
	if obs.ObservationConsistency == localgit.ConsistencyNonAtomicDrift {
		return "stale_due_to_live_edits", "stale_invalidated"
	}
	if base.State == "closed" && len(anchors) == 0 {
		if verifiedCount > 0 {
			return "closed", "verified_clean_head"
		}
		return "closed", "unverified_claim"
	}
	if verifiedCount > 0 && staleCount == 0 && !obs.Workspace.Dirty {
		return "verified_on_head", "verified_clean_head"
	}
	if verifiedCount > 0 && staleCount > 0 {
		return "evidence_pending", "partially_verified"
	}
	if staleCount > 0 {
		return "stale_due_to_live_edits", "stale_invalidated"
	}
	if len(anchors) > 0 || len(base.EventIDs) > 0 {
		if base.State == "evidence_pending" {
			return "evidence_pending", "observed_only"
		}
		return "in_progress_live", "observed_only"
	}
	return "proposed", "unverified_claim"
}

func classifyCapsuleCategory(base EvolutionCapsule, anchors []CapsuleFileAnchor, contracts []string, failedCount int) string {
	if failedCount > 0 {
		return "regression"
	}
	lowerTitle := strings.ToLower(base.Title)
	switch {
	case strings.Contains(lowerTitle, "migrat"):
		return "migration"
	case strings.Contains(lowerTitle, "security") || strings.Contains(lowerTitle, "safety") || strings.Contains(lowerTitle, "auth"):
		return "safety"
	case strings.Contains(lowerTitle, "validat") || strings.Contains(lowerTitle, "test") || strings.Contains(lowerTitle, "proof"):
		return "validation"
	case strings.Contains(lowerTitle, "contract") || strings.Contains(lowerTitle, "schema") || strings.Contains(lowerTitle, "api") || len(contracts) > 0:
		return "contract"
	case strings.Contains(lowerTitle, "architect") || strings.Contains(lowerTitle, "refactor"):
		return "architecture"
	case strings.Contains(lowerTitle, "fix") || strings.Contains(lowerTitle, "regress"):
		return "regression"
	}
	allTests := len(anchors) > 0
	for _, a := range anchors {
		if !isTestPath(a.Path) {
			allTests = false
			break
		}
	}
	if allTests {
		return "validation"
	}
	if len(anchors) > 0 {
		return "behavior"
	}
	return "capability"
}

func combineFreshness(snapFreshness, obsFreshness, consistency string) string {
	if consistency == localgit.ConsistencyNonAtomicDrift {
		return localgit.FreshnessStale
	}
	if consistency == localgit.ConsistencyDegraded || obsFreshness == localgit.FreshnessDegraded {
		return localgit.FreshnessDegraded
	}
	if snapFreshness == "stale" || obsFreshness == localgit.FreshnessStale {
		return localgit.FreshnessStale
	}
	if obsFreshness != "" {
		return obsFreshness
	}
	if snapFreshness != "" {
		return snapFreshness
	}
	return localgit.FreshnessLive
}

func staleProofReason(p Proof, obs localgit.LiveObservation) string {
	if obs.Workspace.Dirty {
		return "stale: live workspace has uncommitted changes"
	}
	if obs.ObservationConsistency != localgit.ConsistencyConsistent {
		return "stale: observation consistency is " + obs.ObservationConsistency
	}
	if p.CandidateSHA == "" {
		return "unscoped: proof receipt lacks candidate SHA"
	}
	if obs.Workspace.HeadSHA != "" && !strings.EqualFold(p.CandidateSHA, obs.Workspace.HeadSHA) {
		return fmt.Sprintf("stale: verified on %s, live HEAD is %s", liveCapsuleShortSHA(p.CandidateSHA), liveCapsuleShortSHA(obs.Workspace.HeadSHA))
	}
	return "unverified"
}

func isPassingProofStatus(status string) bool {
	s := strings.ToLower(strings.TrimSpace(status))
	return s == "verified" || s == "passed" || s == "pass" || s == "ok"
}

func isFailedProofStatus(status string) bool {
	s := strings.ToLower(strings.TrimSpace(status))
	return s == "failed" || s == "fail" || s == "error" || s == "rejected"
}

func isContractPath(path string) bool {
	lower := strings.ToLower(path)
	return strings.Contains(lower, "schema") ||
		strings.Contains(lower, "handler") ||
		strings.Contains(lower, "server.go") ||
		strings.HasPrefix(lower, ".decapod/managed/specs/") ||
		strings.HasSuffix(lower, ".proto") ||
		strings.HasSuffix(lower, ".openapi.json")
}

func isTestPath(path string) bool {
	lower := strings.ToLower(path)
	return strings.HasSuffix(lower, "_test.go") ||
		strings.HasSuffix(lower, ".test.mjs") ||
		strings.HasSuffix(lower, ".test.js") ||
		strings.HasSuffix(lower, ".spec.js")
}

func isImplPath(path string) bool {
	lower := strings.ToLower(path)
	return strings.HasSuffix(lower, ".go") ||
		strings.HasSuffix(lower, ".js") ||
		strings.HasSuffix(lower, ".mjs") ||
		strings.HasSuffix(lower, ".ts") ||
		strings.HasSuffix(lower, ".rs")
}

func countUniqueUncommitted(changes []localgit.WorkspaceFileChange) int {
	n := 0
	for _, ch := range changes {
		if ch.Staged || ch.Unstaged || ch.Untracked {
			n++
		}
	}
	return n
}

func liveCapsuleShortSHA(sha string) string {
	if len(sha) > 12 {
		return sha[:12]
	}
	return sha
}

func nonNilSlice(in []string) []string {
	if len(in) == 0 {
		return []string{}
	}
	return slices.Clone(in)
}
