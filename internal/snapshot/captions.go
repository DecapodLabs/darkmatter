package snapshot

import (
	"fmt"
	"regexp"
	"slices"
	"strings"
)

const CapsuleCaptionSchema = "darkmatter.capsule_caption.v1"

type EpistemicTier string

const (
	TierPlanned      EpistemicTier = "planned"
	TierClaimed      EpistemicTier = "claimed"
	TierObserved     EpistemicTier = "observed"
	TierKernelProven EpistemicTier = "kernel_proven"
	TierContradicted EpistemicTier = "contradicted"
	TierUnobserved   EpistemicTier = "unobserved"
)

var AllEpistemicTiers = []EpistemicTier{
	TierPlanned,
	TierClaimed,
	TierObserved,
	TierKernelProven,
	TierContradicted,
	TierUnobserved,
}

var disallowedConfidentVerbRe = regexp.MustCompile(`(?i)\b(fixed|verified|proven|complete|completed)\b`)

func ContainsDisallowedConfidentVerb(text string) (string, bool) {
	m := disallowedConfidentVerbRe.FindString(text)
	return m, m != ""
}

func EpistemicTierLabel(tier EpistemicTier) string {
	switch tier {
	case TierPlanned:
		return "Planned"
	case TierClaimed:
		return "Claimed (unproven)"
	case TierObserved:
		return "Observed"
	case TierKernelProven:
		return "Kernel-proven"
	case TierContradicted:
		return "Contradicted"
	case TierUnobserved:
		return "Unobserved"
	default:
		return "Unobserved"
	}
}

type EvidenceLocator struct {
	ID            string `json:"id"`
	Kind          string `json:"kind"`
	Label         string `json:"label"`
	SourceRef     string `json:"source_ref"`
	Revision      string `json:"revision,omitempty"`
	Applicability string `json:"applicability,omitempty"`
}

type CaptionContradiction struct {
	Code        string   `json:"code"`
	Severity    string   `json:"severity"`
	Summary     string   `json:"summary"`
	EvidenceIDs []string `json:"evidence_ids,omitempty"`
}

type CertaintyPosture struct {
	Tier                   EpistemicTier `json:"tier"`
	Label                  string        `json:"label"`
	ConfidentVerbsAdmitted bool          `json:"confident_verbs_admitted"`
	SourceRevision         string        `json:"source_revision"`
	Freshness              string        `json:"freshness"`
	ObservedAt             string        `json:"observed_at,omitempty"`
	CandidateMatched       bool          `json:"candidate_matched"`
	StaleOrMismatched      bool          `json:"stale_or_mismatched"`
	DowngradeReasons       []string      `json:"downgrade_reasons,omitempty"`
	ProvenanceNote         string        `json:"provenance_note"`
}

type CaptionDimensions struct {
	WhatIsDifferent  string `json:"what_is_different"`
	Why              string `json:"why"`
	Impact           string `json:"impact"`
	CurrentCertainty string `json:"current_certainty"`
	RemainingWork    string `json:"remaining_work"`
}

type UnclassifiedOutcome struct {
	Label     string   `json:"label"`
	Summary   string   `json:"summary"`
	RecordIDs []string `json:"record_ids,omitempty"`
}

type CapsuleCaption struct {
	SchemaVersion        string                 `json:"schema_version"`
	CapsuleID            string                 `json:"capsule_id"`
	ShortText            string                 `json:"short_text"`
	LongText             string                 `json:"long_text"`
	Dimensions           CaptionDimensions      `json:"dimensions"`
	Certainty            CertaintyPosture       `json:"certainty"`
	Contradictions       []CaptionContradiction `json:"contradictions,omitempty"`
	Risks                []string               `json:"risks,omitempty"`
	UnclassifiedOutcomes []UnclassifiedOutcome  `json:"unclassified_outcomes,omitempty"`
	EvidenceLocators     []EvidenceLocator      `json:"evidence_locators,omitempty"`
}

type captionSnapshotIndex struct {
	tasksByID        map[string]*Task
	eventsByID       map[string]*Event
	proofsByID       map[string]*Proof
	workspacesByID   map[string]*Workspace
	knowledgeByID    map[string]*KnowledgeItem
	intentItems      map[string][]*KnowledgeItem
	relatedByID      map[string][]string
	riskZones        []*KnowledgeItem
	observedHead     string
	shortHead        string
	effectiveFresh   string
	rawFreshness     string
	replayed         bool
	observedAt       string
	repository       string
}

func newCaptionSnapshotIndex(s *Snapshot, obs CapsuleObservation) captionSnapshotIndex {
	idx := captionSnapshotIndex{
		tasksByID:      make(map[string]*Task, len(s.Tasks)),
		eventsByID:     make(map[string]*Event, len(s.Events)),
		proofsByID:     make(map[string]*Proof, len(s.Proofs)),
		workspacesByID: make(map[string]*Workspace, len(s.Workspaces)),
		knowledgeByID:  make(map[string]*KnowledgeItem, len(s.Knowledge)),
		intentItems:    map[string][]*KnowledgeItem{},
		relatedByID:    make(map[string][]string, len(s.Relations)),
		observedHead:   strings.TrimSpace(obs.ObservedHead),
		effectiveFresh: strings.TrimSpace(obs.Freshness),
		rawFreshness:   strings.TrimSpace(s.Source.Freshness),
		replayed:       s.Source.Replayed,
		observedAt:     strings.TrimSpace(obs.ObservedAt),
		repository:     strings.TrimSpace(obs.Repository),
	}
	if idx.effectiveFresh == "" {
		idx.effectiveFresh = "disconnected"
	}
	if idx.rawFreshness == "" {
		idx.rawFreshness = idx.effectiveFresh
	}
	idx.shortHead = shortRev(idx.observedHead)

	for i := range s.Tasks {
		t := &s.Tasks[i]
		if t.ID != "" {
			idx.tasksByID[t.ID] = t
		}
	}
	for i := range s.Events {
		ev := &s.Events[i]
		if ev.EventID != "" {
			idx.eventsByID[ev.EventID] = ev
		}
	}
	for i := range s.Proofs {
		p := &s.Proofs[i]
		if p.ID != "" {
			idx.proofsByID[p.ID] = p
		}
	}
	for i := range s.Workspaces {
		w := &s.Workspaces[i]
		if w.ID != "" {
			idx.workspacesByID[w.ID] = w
		}
	}
	for i := range s.Knowledge {
		k := &s.Knowledge[i]
		if k.ID != "" {
			if _, exists := idx.knowledgeByID[k.ID]; !exists {
				idx.knowledgeByID[k.ID] = k
			}
			if k.Kind == "intent" || k.Kind == "commitment" {
				idx.intentItems[k.ID] = append(idx.intentItems[k.ID], k)
			}
			if k.Kind == "risk_zone" {
				idx.riskZones = append(idx.riskZones, k)
			}
		}
	}
	slices.SortFunc(idx.riskZones, func(a, b *KnowledgeItem) int {
		return strings.Compare(a.ID, b.ID)
	})
	for _, rel := range s.Relations {
		if rel.FromID != "" && rel.ToID != "" {
			idx.relatedByID[rel.FromID] = append(idx.relatedByID[rel.FromID], rel.ToID)
			idx.relatedByID[rel.ToID] = append(idx.relatedByID[rel.ToID], rel.FromID)
		}
	}
	for k := range idx.relatedByID {
		idx.relatedByID[k] = sortedCapsuleRefs(idx.relatedByID[k])
	}
	return idx
}

func shortRev(rev string) string {
	r := strings.TrimSpace(rev)
	if r == "" {
		return "unavailable"
	}
	if len(r) > 12 {
		return r[:12]
	}
	return r
}

func isFailedProof(p Proof) bool {
	st := strings.ToLower(strings.TrimSpace(p.Status))
	rec := strings.ToLower(strings.TrimSpace(p.RecordedStatus))
	app := strings.ToLower(strings.TrimSpace(p.Applicability))
	return st == "failed" || app == "failed" || rec == "fail" || rec == "failed" || rec == "error"
}

func isPassingProofRecord(p Proof) bool {
	st := strings.ToLower(strings.TrimSpace(p.Status))
	rec := strings.ToLower(strings.TrimSpace(p.RecordedStatus))
	return st == "verified" || rec == "pass" || rec == "passed" || rec == "verified"
}

func isKernelProofKind(kind string) bool {
	k := strings.ToLower(strings.TrimSpace(kind))
	return k == "task_verification" || k == "proof_event"
}

func proofCandidateComparison(p Proof, observedHead string) (matched bool, applicability string, downgradeReason string) {
	kind := strings.ToLower(strings.TrimSpace(p.Kind))
	status := strings.ToLower(strings.TrimSpace(p.Status))
	candApp := strings.ToLower(strings.TrimSpace(p.CandidateApplicability))
	app := strings.ToLower(strings.TrimSpace(p.Applicability))
	candSHA := strings.TrimSpace(p.CandidateSHA)

	if isFailedProof(p) {
		return false, "failed", "linked proof recorded failure"
	}
	if kind == "approval" || app == "approval_only" {
		return false, "approval_only", "linked record is an approval receipt rather than kernel execution proof"
	}
	if kind == "claim" || app == "claim_only" {
		return false, "claim_only", "linked record is a claim assertion rather than kernel execution proof"
	}
	if kind == "health_cache" || app == "health_cache_only" {
		return false, "health_cache_only", "linked record is derived cache state rather than kernel execution proof"
	}
	if status == "stale" || app == "historical_stale_head" {
		return false, "stale", "linked proof is marked stale or historical"
	}
	if status == "pending" || app == "pending" {
		return false, "pending", "linked proof is pending execution"
	}
	if candApp == "unknown" || app == "unknown_binding" || candSHA == "" {
		return false, "unknown_candidate", "linked proof has unknown candidate revision binding"
	}
	if observedHead == "" {
		return false, "unknown_candidate", "observed HEAD revision is unavailable to match linked proof"
	}
	if !strings.EqualFold(candSHA, observedHead) {
		return false, "different_candidate", fmt.Sprintf("linked proof candidate rev %s differs from observed HEAD %s", shortRev(candSHA), shortRev(observedHead))
	}
	if status != "verified" {
		return false, "unproven", fmt.Sprintf("linked proof status is %q rather than kernel acceptance", status)
	}
	if !isKernelProofKind(kind) {
		return false, "non_kernel_kind", fmt.Sprintf("linked record kind %q is not a kernel execution proof", kind)
	}
	return true, "current_candidate", ""
}

func isObligationUnmet(status string) bool {
	s := strings.ToLower(strings.TrimSpace(status))
	switch s {
	case "met", "satisfied", "closed", "waived":
		return false
	default:
		return true
	}
}

func isObligationFailed(status string) bool {
	s := strings.ToLower(strings.TrimSpace(status))
	return s == "failed" || s == "violated" || s == "unmet" || s == "contradicted"
}

func safeQuotedTitle(raw string, admitConfident bool) string {
	cleaned := strings.TrimSpace(strings.ReplaceAll(raw, "\u2014", "-"))
	if cleaned == "" {
		return ""
	}
	if !admitConfident {
		if _, has := ContainsDisallowedConfidentVerb(cleaned); has {
			return ""
		}
	}
	if len(cleaned) > 96 {
		cleaned = strings.TrimSpace(cleaned[:93]) + "..."
	}
	return cleaned
}

func buildCapsuleCaption(capsule EvolutionCapsule, idx captionSnapshotIndex) *CapsuleCaption {
	var (
		openTasks        []string
		inProgressTasks  []string
		blockedTasks     []string
		doneTasks        []string
		closedTasks      []string
		unknownTasks     []string
		claimedUnverIDs  []string
		staleLeaseTasks  []string
		downstreamBlocks []string
		linkedDecisions  []string
		linkedRiskZones  []string
		openObligations  []string
		failedOblIDs     []string
		eventKinds       []string
		wsBranches       []string
		contradictions   []CaptionContradiction
		risks            []string
		unclassified     []UnclassifiedOutcome
		locators         []EvidenceLocator
		downgradeReasons []string
	)

	seenLocator := map[string]bool{}
	addLocator := func(loc EvidenceLocator) {
		key := loc.Kind + "::" + loc.ID
		if loc.ID == "" || seenLocator[key] {
			return
		}
		seenLocator[key] = true
		locators = append(locators, loc)
	}

	for _, taskID := range capsule.TaskIDs {
		t, ok := idx.tasksByID[taskID]
		if !ok {
			unknownTasks = append(unknownTasks, taskID)
			addLocator(EvidenceLocator{
				ID:            taskID,
				Kind:          "task",
				Label:         taskID,
				SourceRef:     "task:" + taskID,
				Applicability: "unavailable_in_snapshot",
			})
			continue
		}
		norm := NormalizeTaskStatus(t.Status)
		switch norm {
		case "open":
			openTasks = append(openTasks, t.ID)
		case "in_progress":
			inProgressTasks = append(inProgressTasks, t.ID)
		case "blocked":
			blockedTasks = append(blockedTasks, t.ID)
		case "done":
			doneTasks = append(doneTasks, t.ID)
		case "closed":
			closedTasks = append(closedTasks, t.ID)
		default:
			unknownTasks = append(unknownTasks, t.ID)
		}
		if t.VerificationState == "claimed_unverified" {
			claimedUnverIDs = append(claimedUnverIDs, t.ID)
		}
		if t.LeaseState == "stale" {
			staleLeaseTasks = append(staleLeaseTasks, t.ID)
		}
		for _, blk := range t.Blocks {
			if strings.TrimSpace(blk) != "" {
				downstreamBlocks = append(downstreamBlocks, blk)
			}
		}
		for _, relID := range idx.relatedByID[t.ID] {
			if k, exists := idx.knowledgeByID[relID]; exists {
				if k.Kind == "decision" {
					linkedDecisions = append(linkedDecisions, k.ID)
				} else if k.Kind == "risk_zone" {
					linkedRiskZones = append(linkedRiskZones, k.ID)
				}
			}
		}
		lbl := strings.TrimSpace(t.Title)
		if lbl == "" {
			lbl = t.ID
		}
		addLocator(EvidenceLocator{
			ID:            t.ID,
			Kind:          "task",
			Label:         lbl,
			SourceRef:     "task:" + t.ID,
			Revision:      idx.shortHead,
			Applicability: norm,
		})
	}

	for _, oblID := range capsule.ObligationIDs {
		k, ok := idx.knowledgeByID[oblID]
		if !ok {
			openObligations = append(openObligations, oblID)
			addLocator(EvidenceLocator{
				ID:            oblID,
				Kind:          "obligation",
				Label:         oblID,
				SourceRef:     "obligation:" + oblID,
				Applicability: "unavailable_in_snapshot",
			})
			continue
		}
		if isObligationFailed(k.Status) {
			failedOblIDs = append(failedOblIDs, k.ID)
			openObligations = append(openObligations, k.ID)
		} else if isObligationUnmet(k.Status) {
			openObligations = append(openObligations, k.ID)
		}
		for _, relID := range idx.relatedByID[k.ID] {
			if rk, exists := idx.knowledgeByID[relID]; exists {
				if rk.Kind == "decision" {
					linkedDecisions = append(linkedDecisions, rk.ID)
				} else if rk.Kind == "risk_zone" {
					linkedRiskZones = append(linkedRiskZones, rk.ID)
				}
			}
		}
		lbl := strings.TrimSpace(k.Title)
		if lbl == "" {
			lbl = k.ID
		}
		addLocator(EvidenceLocator{
			ID:            k.ID,
			Kind:          "obligation",
			Label:         lbl,
			SourceRef:     "obligation:" + k.ID,
			Applicability: strings.TrimSpace(k.Status),
		})
	}

	if capsule.IntentAnchor != "" {
		addLocator(EvidenceLocator{
			ID:            capsule.IntentAnchor,
			Kind:          "intent",
			Label:         capsule.Title,
			SourceRef:     capsule.IntentAnchor,
			Applicability: "recorded",
		})
	}

	var (
		matchedKernelProofIDs []string
		failedProofIDs        []string
		passingProofIDs       []string
		claimOnlyProofIDs     []string
		mismatchedProofIDs    []string
		unknownAppProofIDs    []string
		staleProofIDs         []string
	)
	for _, proofID := range capsule.ProofIDs {
		p, ok := idx.proofsByID[proofID]
		if !ok {
			unknownAppProofIDs = append(unknownAppProofIDs, proofID)
			addLocator(EvidenceLocator{
				ID:            proofID,
				Kind:          "proof",
				Label:         proofID,
				SourceRef:     "proof:" + proofID,
				Applicability: "unavailable_in_snapshot",
			})
			continue
		}
		matched, app, reason := proofCandidateComparison(*p, idx.observedHead)
		if isFailedProof(*p) {
			failedProofIDs = append(failedProofIDs, p.ID)
		} else if isPassingProofRecord(*p) {
			passingProofIDs = append(passingProofIDs, p.ID)
		}
		if matched {
			matchedKernelProofIDs = append(matchedKernelProofIDs, p.ID)
		} else {
			if reason != "" {
				downgradeReasons = append(downgradeReasons, reason)
			}
			switch app {
			case "different_candidate":
				mismatchedProofIDs = append(mismatchedProofIDs, p.ID)
			case "unknown_candidate":
				unknownAppProofIDs = append(unknownAppProofIDs, p.ID)
			case "stale":
				staleProofIDs = append(staleProofIDs, p.ID)
			case "claim_only", "approval_only":
				claimOnlyProofIDs = append(claimOnlyProofIDs, p.ID)
			}
		}
		lbl := strings.TrimSpace(p.Summary)
		if lbl == "" {
			lbl = p.ID
		}
		addLocator(EvidenceLocator{
			ID:            p.ID,
			Kind:          "proof",
			Label:         lbl,
			SourceRef:     "proof:" + p.ID,
			Revision:      shortRev(p.CandidateSHA),
			Applicability: app,
		})
	}

	var loadedEvents []*Event
	for _, evID := range capsule.EventIDs {
		if ev, ok := idx.eventsByID[evID]; ok {
			loadedEvents = append(loadedEvents, ev)
			if k := strings.TrimSpace(ev.Kind); k != "" {
				eventKinds = append(eventKinds, k)
			}
		}
	}
	slices.SortFunc(loadedEvents, func(a, b *Event) int {
		aMile := a.Tier == "" || a.Tier == "milestone"
		bMile := b.Tier == "" || b.Tier == "milestone"
		if aMile != bMile {
			if aMile {
				return -1
			}
			return 1
		}
		if a.Seq != b.Seq {
			if a.Seq > b.Seq {
				return -1
			}
			return 1
		}
		return strings.Compare(a.EventID, b.EventID)
	})
	for i, ev := range loadedEvents {
		if i >= 8 {
			break
		}
		lbl := strings.TrimSpace(ev.Summary)
		if lbl == "" {
			lbl = ev.Kind
		}
		if lbl == "" {
			lbl = ev.EventID
		}
		addLocator(EvidenceLocator{
			ID:            ev.EventID,
			Kind:          "event",
			Label:         lbl,
			SourceRef:     "event:" + ev.EventID,
			Applicability: "observed",
		})
	}

	for _, wsID := range capsule.WorkspaceIDs {
		if w, ok := idx.workspacesByID[wsID]; ok {
			if strings.TrimSpace(w.Branch) != "" {
				wsBranches = append(wsBranches, w.Branch)
			}
			lbl := strings.TrimSpace(w.Branch)
			if lbl == "" {
				lbl = w.ID
			}
			addLocator(EvidenceLocator{
				ID:            w.ID,
				Kind:          "workspace",
				Label:         lbl,
				SourceRef:     "workspace:" + w.ID,
				Applicability: strings.TrimSpace(w.Status),
			})
		}
	}
	for _, comp := range capsule.Components {
		addLocator(EvidenceLocator{
			ID:            comp,
			Kind:          "component",
			Label:         comp,
			SourceRef:     "component:" + comp,
			Revision:      idx.shortHead,
			Applicability: "recorded_reference",
		})
	}
	downstreamBlocks = sortedCapsuleRefs(downstreamBlocks)
	linkedDecisions = sortedCapsuleRefs(linkedDecisions)
	linkedRiskZones = sortedCapsuleRefs(linkedRiskZones)
	eventKinds = sortedCapsuleRefs(eventKinds)
	wsBranches = sortedCapsuleRefs(wsBranches)
	openObligations = sortedCapsuleRefs(openObligations)
	failedOblIDs = sortedCapsuleRefs(failedOblIDs)
	openTasks = sortedCapsuleRefs(openTasks)
	inProgressTasks = sortedCapsuleRefs(inProgressTasks)
	blockedTasks = sortedCapsuleRefs(blockedTasks)
	doneTasks = sortedCapsuleRefs(doneTasks)
	closedTasks = sortedCapsuleRefs(closedTasks)
	unknownTasks = sortedCapsuleRefs(unknownTasks)
	claimedUnverIDs = sortedCapsuleRefs(claimedUnverIDs)
	staleLeaseTasks = sortedCapsuleRefs(staleLeaseTasks)
	matchedKernelProofIDs = sortedCapsuleRefs(matchedKernelProofIDs)
	failedProofIDs = sortedCapsuleRefs(failedProofIDs)
	passingProofIDs = sortedCapsuleRefs(passingProofIDs)
	claimOnlyProofIDs = sortedCapsuleRefs(claimOnlyProofIDs)
	mismatchedProofIDs = sortedCapsuleRefs(mismatchedProofIDs)
	unknownAppProofIDs = sortedCapsuleRefs(unknownAppProofIDs)
	staleProofIDs = sortedCapsuleRefs(staleProofIDs)

	for _, decID := range linkedDecisions {
		if k, ok := idx.knowledgeByID[decID]; ok {
			addLocator(EvidenceLocator{
				ID:            k.ID,
				Kind:          "decision",
				Label:         strings.TrimSpace(k.Title),
				SourceRef:     "decision:" + k.ID,
				Applicability: strings.TrimSpace(k.Status),
			})
		}
	}
	for _, rzID := range linkedRiskZones {
		if k, ok := idx.knowledgeByID[rzID]; ok {
			addLocator(EvidenceLocator{
				ID:            k.ID,
				Kind:          "risk_zone",
				Label:         strings.TrimSpace(k.Title),
				SourceRef:     "risk_zone:" + k.ID,
				Applicability: strings.TrimSpace(k.Status),
			})
		}
	}

	if len(failedProofIDs) > 0 && len(passingProofIDs) > 0 {
		contradictions = append(contradictions, CaptionContradiction{
			Code:        "proof_conflict",
			Severity:    "high",
			Summary:     fmt.Sprintf("Conflicting proof records: %d passing and %d failing", len(passingProofIDs), len(failedProofIDs)),
			EvidenceIDs: sortedCapsuleRefs(append(slices.Clone(passingProofIDs), failedProofIDs...)),
		})
	} else if len(failedProofIDs) > 0 {
		contradictions = append(contradictions, CaptionContradiction{
			Code:        "proof_failed",
			Severity:    "high",
			Summary:     fmt.Sprintf("%d linked proof record(s) reported failure (%s)", len(failedProofIDs), strings.Join(failedProofIDs, ", ")),
			EvidenceIDs: failedProofIDs,
		})
	}
	if len(capsule.RecordedCaptions) > 1 {
		contradictions = append(contradictions, CaptionContradiction{
			Code:        "caption_conflict",
			Severity:    "medium",
			Summary:     fmt.Sprintf("%d competing recorded intent captions exist for %s", len(capsule.RecordedCaptions), capsule.IntentAnchor),
			EvidenceIDs: []string{capsule.IntentAnchor},
		})
	}
	if len(doneTasks)+len(closedTasks) > 0 && len(failedOblIDs) > 0 {
		contradictions = append(contradictions, CaptionContradiction{
			Code:        "obligation_unmet_on_done",
			Severity:    "high",
			Summary:     fmt.Sprintf("Task(s) marked done while %d linked obligation(s) remain unmet/failed (%s)", len(failedOblIDs), strings.Join(failedOblIDs, ", ")),
			EvidenceIDs: failedOblIDs,
		})
	}

	if len(mismatchedProofIDs) > 0 {
		risks = append(risks, fmt.Sprintf("Candidate revision mismatch on %d proof record(s): %s", len(mismatchedProofIDs), strings.Join(mismatchedProofIDs, ", ")))
	}
	if len(staleProofIDs) > 0 {
		risks = append(risks, fmt.Sprintf("Stale proof evidence on %d record(s): %s", len(staleProofIDs), strings.Join(staleProofIDs, ", ")))
	}
	if len(unknownAppProofIDs) > 0 {
		risks = append(risks, fmt.Sprintf("Unknown candidate applicability on %d proof record(s): %s", len(unknownAppProofIDs), strings.Join(unknownAppProofIDs, ", ")))
	}
	if len(blockedTasks) > 0 {
		risks = append(risks, fmt.Sprintf("%d blocked task(s): %s", len(blockedTasks), strings.Join(blockedTasks, ", ")))
	}
	if len(staleLeaseTasks) > 0 {
		risks = append(risks, fmt.Sprintf("Stale custody lease on %d task(s): %s", len(staleLeaseTasks), strings.Join(staleLeaseTasks, ", ")))
	}
	if len(downstreamBlocks) > 0 {
		risks = append(risks, fmt.Sprintf("Downstream dependency impact on %d task(s): %s", len(downstreamBlocks), strings.Join(downstreamBlocks, ", ")))
	}
	if len(linkedRiskZones) > 0 {
		risks = append(risks, fmt.Sprintf("Touches %d enforced risk zone(s): %s", len(linkedRiskZones), strings.Join(linkedRiskZones, ", ")))
	}

	if len(capsule.Components) == 0 {
		unclassified = append(unclassified, UnclassifiedOutcome{
			Label:     "unclassified_component_scope",
			Summary:   "No component path is recorded on linked tasks; affected module boundary is unclassified",
			RecordIDs: capsule.TaskIDs,
		})
	}
	if capsule.IntentAnchor == "" {
		unclassified = append(unclassified, UnclassifiedOutcome{
			Label:     "unclassified_intent_provenance",
			Summary:   "No intent anchor is linked; causality provenance is unclassified",
			RecordIDs: capsule.TaskIDs,
		})
	}
	if len(unknownAppProofIDs) > 0 {
		unclassified = append(unclassified, UnclassifiedOutcome{
			Label:     "unclassified_candidate_applicability",
			Summary:   fmt.Sprintf("%d proof record(s) lack a candidate revision binding", len(unknownAppProofIDs)),
			RecordIDs: unknownAppProofIDs,
		})
	}
	if len(unknownTasks) > 0 {
		unclassified = append(unclassified, UnclassifiedOutcome{
			Label:     "unclassified_task_status",
			Summary:   fmt.Sprintf("%d task(s) have unavailable or unrecognized status", len(unknownTasks)),
			RecordIDs: unknownTasks,
		})
	}

	freshnessOK := idx.rawFreshness == "live" && idx.effectiveFresh == "live" && !idx.replayed
	if idx.replayed {
		downgradeReasons = append(downgradeReasons, "replayed historical capture; not a live observation")
	} else if idx.rawFreshness != "live" || idx.effectiveFresh != "live" {
		downgradeReasons = append(downgradeReasons, fmt.Sprintf("observation freshness is %s rather than live", idx.rawFreshness))
	}
	if len(openObligations) > 0 {
		downgradeReasons = append(downgradeReasons, fmt.Sprintf("%d open or unmet obligation(s) remain", len(openObligations)))
	}
	if len(openTasks)+len(inProgressTasks)+len(blockedTasks)+len(unknownTasks) > 0 {
		downgradeReasons = append(downgradeReasons, fmt.Sprintf("%d task(s) remain open, in progress, blocked, or unknown", len(openTasks)+len(inProgressTasks)+len(blockedTasks)+len(unknownTasks)))
	}
	if len(matchedKernelProofIDs) == 0 && len(capsule.ProofIDs) == 0 {
		downgradeReasons = append(downgradeReasons, "no kernel execution proof is linked to this capsule")
	}
	downgradeReasons = sortedCapsuleRefs(downgradeReasons)

	staleOrMismatched := idx.rawFreshness == "stale" || idx.effectiveFresh == "stale" ||
		idx.replayed || len(mismatchedProofIDs) > 0 || len(staleProofIDs) > 0 || len(unknownAppProofIDs) > 0

	allTasksTerminal := len(capsule.TaskIDs) > 0 && len(doneTasks)+len(closedTasks) == len(capsule.TaskIDs)
	hasContradiction := len(contradictions) > 0
	hasCompletionClaim := len(doneTasks) > 0 || len(claimedUnverIDs) > 0 || len(claimOnlyProofIDs) > 0
	hasObservedActivity := len(loadedEvents) > 0 || len(capsule.WorkspaceIDs) > 0 || len(inProgressTasks) > 0 ||
		len(blockedTasks) > 0 || len(closedTasks) > 0 || len(capsule.ProofIDs) > 0

	var tier EpistemicTier
	switch {
	case idx.rawFreshness == "disconnected" || (len(capsule.TaskIDs) == 0 && len(capsule.EventIDs) == 0 && len(capsule.ProofIDs) == 0 && len(capsule.ObligationIDs) == 0):
		tier = TierUnobserved
	case hasContradiction:
		tier = TierContradicted
	case freshnessOK && len(matchedKernelProofIDs) > 0 && allTasksTerminal && len(openObligations) == 0 && len(claimedUnverIDs) == 0:
		tier = TierKernelProven
	case hasCompletionClaim:
		tier = TierClaimed
	case hasObservedActivity:
		tier = TierObserved
	default:
		tier = TierPlanned
	}

	admitConfident := tier == TierKernelProven
	tierLabel := EpistemicTierLabel(tier)

	what := buildWhatDimension(capsule, openTasks, inProgressTasks, blockedTasks, doneTasks, closedTasks, unknownTasks, len(capsule.EventIDs), eventKinds, wsBranches, matchedKernelProofIDs, admitConfident)
	why := buildWhyDimension(capsule, idx, linkedDecisions, admitConfident)
	impact := buildImpactDimension(capsule, downstreamBlocks, linkedRiskZones, wsBranches)
	certaintyText := buildCertaintyDimension(tier, tierLabel, idx, matchedKernelProofIDs, contradictions, downgradeReasons)
	remaining := buildRemainingDimension(tier, idx, openTasks, inProgressTasks, blockedTasks, unknownTasks, openObligations, contradictions, matchedKernelProofIDs)

	dims := CaptionDimensions{
		WhatIsDifferent:  what,
		Why:              why,
		Impact:           impact,
		CurrentCertainty: certaintyText,
		RemainingWork:    remaining,
	}

	shortText := buildShortCaption(tierLabel, dims, idx)
	longText := buildLongCaption(dims, contradictions, risks, unclassified)

	provenanceNote := fmt.Sprintf("repo=%s rev=%s freshness=%s", idx.repository, idx.shortHead, idx.rawFreshness)
	if idx.observedAt != "" {
		provenanceNote += " observed_at=" + idx.observedAt
	}

	slices.SortFunc(contradictions, func(a, b CaptionContradiction) int {
		if a.Severity != b.Severity {
			return severityRank(a.Severity) - severityRank(b.Severity)
		}
		if a.Code != b.Code {
			return strings.Compare(a.Code, b.Code)
		}
		return strings.Compare(a.Summary, b.Summary)
	})
	risks = sortedCapsuleRefs(risks)
	slices.SortFunc(unclassified, func(a, b UnclassifiedOutcome) int {
		return strings.Compare(a.Label, b.Label)
	})
	slices.SortFunc(locators, func(a, b EvidenceLocator) int {
		if a.Kind != b.Kind {
			return strings.Compare(a.Kind, b.Kind)
		}
		return strings.Compare(a.ID, b.ID)
	})

	var finalDowngrades []string
	if !admitConfident {
		finalDowngrades = downgradeReasons
	}

	return &CapsuleCaption{
		SchemaVersion: CapsuleCaptionSchema,
		CapsuleID:     capsule.ID,
		ShortText:     shortText,
		LongText:      longText,
		Dimensions:    dims,
		Certainty: CertaintyPosture{
			Tier:                   tier,
			Label:                  tierLabel,
			ConfidentVerbsAdmitted: admitConfident,
			SourceRevision:         idx.shortHead,
			Freshness:              idx.rawFreshness,
			ObservedAt:             idx.observedAt,
			CandidateMatched:       len(matchedKernelProofIDs) > 0,
			StaleOrMismatched:      staleOrMismatched,
			DowngradeReasons:       finalDowngrades,
			ProvenanceNote:         provenanceNote,
		},
		Contradictions:       contradictions,
		Risks:                risks,
		UnclassifiedOutcomes: unclassified,
		EvidenceLocators:     locators,
	}
}

func buildUnclassifiedCaption(doc *EvolutionCapsuleProjection, idx captionSnapshotIndex) *CapsuleCaption {
	if len(doc.UnclassifiedEvents) == 0 && len(doc.UnclassifiedProofs) == 0 {
		return nil
	}
	var (
		contradictions []CaptionContradiction
		risks          []string
		unclassified   []UnclassifiedOutcome
		locators       []EvidenceLocator
		failedProofs   []string
	)
	if len(doc.UnclassifiedEvents) > 0 {
		unclassified = append(unclassified, UnclassifiedOutcome{
			Label:     "unclassified_events",
			Summary:   fmt.Sprintf("%d event(s) have no recorded task binding in this snapshot", len(doc.UnclassifiedEvents)),
			RecordIDs: doc.UnclassifiedEvents,
		})
		for i, id := range doc.UnclassifiedEvents {
			if i >= 8 {
				break
			}
			lbl := id
			if ev, ok := idx.eventsByID[id]; ok && strings.TrimSpace(ev.Summary) != "" {
				lbl = strings.TrimSpace(ev.Summary)
			}
			locators = append(locators, EvidenceLocator{
				ID:            id,
				Kind:          "event",
				Label:         lbl,
				SourceRef:     "event:" + id,
				Applicability: "unclassified",
			})
		}
	}
	if len(doc.UnclassifiedProofs) > 0 {
		unclassified = append(unclassified, UnclassifiedOutcome{
			Label:     "unclassified_proofs",
			Summary:   fmt.Sprintf("%d proof or approval record(s) have no unambiguous capsule binding", len(doc.UnclassifiedProofs)),
			RecordIDs: doc.UnclassifiedProofs,
		})
		for _, id := range doc.UnclassifiedProofs {
			lbl := id
			rev := ""
			app := "unclassified"
			if p, ok := idx.proofsByID[id]; ok {
				if strings.TrimSpace(p.Summary) != "" {
					lbl = strings.TrimSpace(p.Summary)
				}
				rev = shortRev(p.CandidateSHA)
				_, app, _ = proofCandidateComparison(*p, idx.observedHead)
				if isFailedProof(*p) {
					failedProofs = append(failedProofs, p.ID)
				}
			}
			locators = append(locators, EvidenceLocator{
				ID:            id,
				Kind:          "proof",
				Label:         lbl,
				SourceRef:     "proof:" + id,
				Revision:      rev,
				Applicability: app,
			})
		}
	}

	tier := TierObserved
	if idx.rawFreshness == "disconnected" {
		tier = TierUnobserved
	} else if len(failedProofs) > 0 {
		tier = TierContradicted
		contradictions = append(contradictions, CaptionContradiction{
			Code:        "unclassified_proof_failed",
			Severity:    "high",
			Summary:     fmt.Sprintf("%d unclassified proof record(s) reported failure (%s)", len(failedProofs), strings.Join(failedProofs, ", ")),
			EvidenceIDs: failedProofs,
		})
	}
	risks = append(risks, "Unbound activity cannot be attributed to an intent capsule without explicit source references")
	downgrades := []string{"unclassified records lack unambiguous task or intent binding"}
	if idx.rawFreshness != "live" {
		downgrades = append(downgrades, fmt.Sprintf("observation freshness is %s rather than live", idx.rawFreshness))
	}

	tierLabel := EpistemicTierLabel(tier)
	dims := CaptionDimensions{
		WhatIsDifferent:  fmt.Sprintf("%d unclassified event(s) and %d unclassified proof/approval record(s) observed outside intent capsules", len(doc.UnclassifiedEvents), len(doc.UnclassifiedProofs)),
		Why:              "Unclassified causality (no unambiguous task or intent reference in snapshot)",
		Impact:           "Unclassified impact boundary (unbound activity may affect unattributed components or obligations)",
		CurrentCertainty: fmt.Sprintf("%s at rev %s (%s observation): records are unbound to any capsule", tierLabel, idx.shortHead, idx.rawFreshness),
		RemainingWork:    fmt.Sprintf("Review %d unclassified event(s) and %d unclassified proof record(s) to establish explicit attribution", len(doc.UnclassifiedEvents), len(doc.UnclassifiedProofs)),
	}
	shortText := buildShortCaption(tierLabel, dims, idx)
	longText := buildLongCaption(dims, contradictions, risks, unclassified)
	provenanceNote := fmt.Sprintf("repo=%s rev=%s freshness=%s", idx.repository, idx.shortHead, idx.rawFreshness)
	if idx.observedAt != "" {
		provenanceNote += " observed_at=" + idx.observedAt
	}

	return &CapsuleCaption{
		SchemaVersion: CapsuleCaptionSchema,
		CapsuleID:     "capsule:unclassified",
		ShortText:     shortText,
		LongText:      longText,
		Dimensions:    dims,
		Certainty: CertaintyPosture{
			Tier:                   tier,
			Label:                  tierLabel,
			ConfidentVerbsAdmitted: false,
			SourceRevision:         idx.shortHead,
			Freshness:              idx.rawFreshness,
			ObservedAt:             idx.observedAt,
			CandidateMatched:       false,
			StaleOrMismatched:      idx.rawFreshness != "live",
			DowngradeReasons:       downgrades,
			ProvenanceNote:         provenanceNote,
		},
		Contradictions:       contradictions,
		Risks:                risks,
		UnclassifiedOutcomes: unclassified,
		EvidenceLocators:     locators,
	}
}

func buildWhatDimension(
	capsule EvolutionCapsule,
	openTasks, inProgressTasks, blockedTasks, doneTasks, closedTasks, unknownTasks []string,
	eventCount int,
	eventKinds, wsBranches, matchedProofIDs []string,
	admitConfident bool,
) string {
	scope := "unclassified component scope"
	if len(capsule.Components) > 0 {
		scope = strings.Join(capsule.Components, ", ")
	}
	if admitConfident {
		return fmt.Sprintf(
			"Verified delta across %s: %d task(s) complete with exact current-candidate proof (%s); %d observed event(s)",
			scope, len(capsule.TaskIDs), strings.Join(matchedProofIDs, ", "), eventCount,
		)
	}
	var statusParts []string
	if len(doneTasks) > 0 {
		statusParts = append(statusParts, fmt.Sprintf("%d marked done (unproven)", len(doneTasks)))
	}
	if len(closedTasks) > 0 {
		statusParts = append(statusParts, fmt.Sprintf("%d closed", len(closedTasks)))
	}
	if len(inProgressTasks) > 0 {
		statusParts = append(statusParts, fmt.Sprintf("%d in progress", len(inProgressTasks)))
	}
	if len(blockedTasks) > 0 {
		statusParts = append(statusParts, fmt.Sprintf("%d blocked", len(blockedTasks)))
	}
	if len(openTasks) > 0 {
		statusParts = append(statusParts, fmt.Sprintf("%d open", len(openTasks)))
	}
	if len(unknownTasks) > 0 {
		statusParts = append(statusParts, fmt.Sprintf("%d status unavailable", len(unknownTasks)))
	}
	if len(statusParts) == 0 {
		statusParts = append(statusParts, "0 recorded tasks")
	}
	evPart := fmt.Sprintf("%d event(s)", eventCount)
	if len(eventKinds) > 0 {
		shown := make([]string, 0, min(len(eventKinds), 3))
		for _, k := range eventKinds {
			nk := neutralizeEventKind(k, admitConfident)
			if nk != "" {
				shown = append(shown, nk)
			}
			if len(shown) >= 3 {
				break
			}
		}
		if len(shown) > 0 {
			evPart += fmt.Sprintf(" [%s]", strings.Join(shown, ", "))
		}
	}
	wsPart := ""
	if len(wsBranches) > 0 {
		wsPart = fmt.Sprintf("; %d workspace(s)", len(wsBranches))
	}
	return fmt.Sprintf("Recorded activity across %s: %s; %s%s", scope, strings.Join(statusParts, ", "), evPart, wsPart)
}

func buildWhyDimension(capsule EvolutionCapsule, idx captionSnapshotIndex, linkedDecisions []string, admitConfident bool) string {
	var parts []string
	if capsule.IntentAnchor != "" {
		if len(capsule.RecordedCaptions) > 1 {
			parts = append(parts, fmt.Sprintf("Intent %s has %d competing recorded captions", capsule.IntentAnchor, len(capsule.RecordedCaptions)))
		} else if q := safeQuotedTitle(capsule.Title, admitConfident); q != "" && q != capsule.IntentAnchor {
			parts = append(parts, fmt.Sprintf("Intent %s (%q)", capsule.IntentAnchor, q))
		} else {
			parts = append(parts, fmt.Sprintf("Intent %s", capsule.IntentAnchor))
		}
	}
	if len(capsule.ObligationIDs) > 0 {
		parts = append(parts, fmt.Sprintf("%d linked obligation(s): %s", len(capsule.ObligationIDs), strings.Join(capsule.ObligationIDs, ", ")))
	}
	if len(linkedDecisions) > 0 {
		parts = append(parts, fmt.Sprintf("governed by decision(s): %s", strings.Join(linkedDecisions, ", ")))
	}
	if len(parts) == 0 {
		return "Unclassified causality (no recorded intent anchor, obligation, or decision link in snapshot)"
	}
	return strings.Join(parts, "; ")
}

func buildImpactDimension(capsule EvolutionCapsule, downstreamBlocks, linkedRiskZones, wsBranches []string) string {
	var parts []string
	if len(capsule.Components) > 0 {
		parts = append(parts, fmt.Sprintf("components: %s", strings.Join(capsule.Components, ", ")))
	}
	if len(downstreamBlocks) > 0 {
		parts = append(parts, fmt.Sprintf("blocks %d downstream task(s): %s", len(downstreamBlocks), strings.Join(downstreamBlocks, ", ")))
	}
	if len(linkedRiskZones) > 0 {
		parts = append(parts, fmt.Sprintf("risk zone(s): %s", strings.Join(linkedRiskZones, ", ")))
	}
	if len(wsBranches) > 0 {
		parts = append(parts, fmt.Sprintf("workspace(s): %s", strings.Join(wsBranches, ", ")))
	}
	if len(parts) == 0 {
		return "Unclassified impact boundary (no recorded component, downstream dependency, or risk-zone link)"
	}
	return strings.Join(parts, "; ")
}

func buildCertaintyDimension(
	tier EpistemicTier,
	tierLabel string,
	idx captionSnapshotIndex,
	matchedProofIDs []string,
	contradictions []CaptionContradiction,
	downgradeReasons []string,
) string {
	switch tier {
	case TierKernelProven:
		return fmt.Sprintf(
			"%s at rev %s (live observation; exact candidate match via %s)",
			tierLabel, idx.shortHead, strings.Join(matchedProofIDs, ", "),
		)
	case TierContradicted:
		detail := "recorded evidence contains an unresolved conflict"
		if len(contradictions) > 0 {
			detail = contradictions[0].Summary
		}
		return fmt.Sprintf("%s at rev %s (%s observation): %s", tierLabel, idx.shortHead, idx.rawFreshness, detail)
	case TierUnobserved:
		return fmt.Sprintf("%s (%s observation; rev %s): current state cannot be established from this snapshot", tierLabel, idx.rawFreshness, idx.shortHead)
	default:
		reason := "no current-candidate kernel proof linked"
		if len(downgradeReasons) > 0 {
			reason = downgradeReasons[0]
		}
		return fmt.Sprintf("%s at rev %s (%s observation): %s", tierLabel, idx.shortHead, idx.rawFreshness, reason)
	}
}

func buildRemainingDimension(
	tier EpistemicTier,
	idx captionSnapshotIndex,
	openTasks, inProgressTasks, blockedTasks, unknownTasks, openObligations []string,
	contradictions []CaptionContradiction,
	matchedProofIDs []string,
) string {
	if tier == TierKernelProven {
		return fmt.Sprintf("Zero remaining obligations (proven at current candidate rev %s)", idx.shortHead)
	}
	if tier == TierUnobserved {
		return "Reconnect and observe current repository state before evaluating remaining work"
	}
	var parts []string
	if len(contradictions) > 0 {
		parts = append(parts, fmt.Sprintf("reconcile %d contradiction(s)", len(contradictions)))
	}
	if len(blockedTasks) > 0 {
		parts = append(parts, fmt.Sprintf("unblock %d task(s) (%s)", len(blockedTasks), strings.Join(blockedTasks, ", ")))
	}
	if len(inProgressTasks) > 0 {
		parts = append(parts, fmt.Sprintf("finish %d in-progress task(s)", len(inProgressTasks)))
	}
	if len(openTasks) > 0 {
		parts = append(parts, fmt.Sprintf("start %d open task(s)", len(openTasks)))
	}
	if len(unknownTasks) > 0 {
		parts = append(parts, fmt.Sprintf("clarify %d task(s) with unavailable status", len(unknownTasks)))
	}
	if len(openObligations) > 0 {
		parts = append(parts, fmt.Sprintf("satisfy %d open obligation(s) (%s)", len(openObligations), strings.Join(openObligations, ", ")))
	}
	if idx.replayed || idx.rawFreshness != "live" {
		parts = append(parts, fmt.Sprintf("obtain live observation (currently %s)", idx.rawFreshness))
	}
	if len(matchedProofIDs) == 0 {
		parts = append(parts, fmt.Sprintf("obtain current-candidate proof for rev %s", idx.shortHead))
	}
	if len(parts) == 0 {
		return fmt.Sprintf("Obtain current-candidate kernel proof for rev %s before claiming readiness", idx.shortHead)
	}
	return strings.Join(parts, "; ")
}

func buildShortCaption(tierLabel string, dims CaptionDimensions, idx captionSnapshotIndex) string {
	return fmt.Sprintf(
		"[%s] %s | Why: %s | Remaining: %s (rev %s, %s)",
		tierLabel,
		trimClause(dims.WhatIsDifferent, 110),
		trimClause(dims.Why, 72),
		trimClause(dims.RemainingWork, 88),
		idx.shortHead,
		idx.rawFreshness,
	)
}

func buildLongCaption(
	dims CaptionDimensions,
	contradictions []CaptionContradiction,
	risks []string,
	unclassified []UnclassifiedOutcome,
) string {
	lines := []string{
		"What is different: " + dims.WhatIsDifferent,
		"Why: " + dims.Why,
		"Impact: " + dims.Impact,
		"Current certainty: " + dims.CurrentCertainty,
		"Remaining work: " + dims.RemainingWork,
	}
	if len(contradictions) > 0 {
		summaries := make([]string, 0, len(contradictions))
		for _, c := range contradictions {
			summaries = append(summaries, c.Summary)
		}
		lines = append(lines, "Contradictions: "+strings.Join(summaries, "; "))
	}
	if len(risks) > 0 {
		lines = append(lines, "Risks: "+strings.Join(risks, "; "))
	}
	if len(unclassified) > 0 {
		summaries := make([]string, 0, len(unclassified))
		for _, u := range unclassified {
			summaries = append(summaries, u.Summary)
		}
		lines = append(lines, "Unclassified: "+strings.Join(summaries, "; "))
	}
	return strings.Join(lines, "\n")
}

func trimClause(s string, maxLen int) string {
	s = strings.TrimSpace(s)
	if len(s) <= maxLen {
		return s
	}
	if maxLen <= 3 {
		return s[:maxLen]
	}
	return strings.TrimSpace(s[:maxLen-3]) + "..."
}

func neutralizeEventKind(kind string, admitConfident bool) string {
	k := strings.TrimSpace(kind)
	if k == "" || admitConfident {
		return k
	}
	if _, bad := ContainsDisallowedConfidentVerb(k); !bad {
		return k
	}
	switch strings.ToLower(k) {
	case "proof.verified":
		return "proof.recorded"
	case "task.completed":
		return "task.marked_done"
	default:
		return disallowedConfidentVerbRe.ReplaceAllString(k, "recorded")
	}
}

func severityRank(sev string) int {
	switch strings.ToLower(strings.TrimSpace(sev)) {
	case "high", "critical":
		return 0
	case "medium", "warning":
		return 1
	default:
		return 2
	}
}
