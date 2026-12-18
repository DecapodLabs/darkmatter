package snapshot

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"slices"
	"sort"
	"strings"
)

const (

	CapsuleClusteringVersion = "darkmatter.capsule_clustering.v1"

	CaptionAuthorityUntrusted = "untrusted_claim"

	AnomalyFalseSemanticRelation      = "false_semantic_relation"
	AnomalyContradictoryCaption       = "contradictory_caption"
	AnomalyUntrustedCaptionConfidence = "untrusted_caption_confidence_claim"
	AnomalyUnknownEffect              = "unknown_effect"
	AnomalyAmbiguousProofTarget       = "ambiguous_proof_target"
	AnomalyAmbiguousFileLinkage       = "ambiguous_file_linkage"

	CapsuleCoverageVerified         = "verified_evidence_linked"
	CapsuleCoverageEvidenceWithGaps = "evidence_linked_with_gaps"
	CapsuleCoverageClaimsOnly       = "claims_only_unverified"
	CapsuleCoverageStale            = "observation_stale"
)

type SupportingAnchor struct {
	Kind      string `json:"kind"`
	Ref       string `json:"ref"`
	Authority string `json:"authority"`
	Basis     string `json:"basis"`
}

type CaptionClaim struct {
	Text               string `json:"text"`
	Source             string `json:"source"`
	Authority          string `json:"authority"`
	ClaimedStatus      string `json:"claimed_status,omitempty"`
	UpgradedConfidence bool   `json:"upgraded_confidence"`
}

type ClusteringCaptionContradiction struct {
	CapsuleID    string   `json:"capsule_id"`
	IntentAnchor string   `json:"intent_anchor,omitempty"`
	Captions     []string `json:"captions"`
	Sources      []string `json:"sources,omitempty"`
	Reason       string   `json:"reason"`
}

type ClusteringAnomaly struct {
	ID         string `json:"id"`
	Kind       string `json:"kind"`
	Severity   string `json:"severity"`
	CapsuleID  string `json:"capsule_id,omitempty"`
	SubjectRef string `json:"subject_ref"`
	RelatedRef string `json:"related_ref,omitempty"`
	Detail     string `json:"detail"`
	Authority  string `json:"authority"`
}

type UnknownEffectRecord struct {
	SourceKind string `json:"source_kind"`
	SourceRef  string `json:"source_ref"`
	Path       string `json:"path,omitempty"`
	Effect     string `json:"effect"`
	Detail     string `json:"detail"`
	CapsuleID  string `json:"capsule_id,omitempty"`
}

type UnclassifiedActivity struct {
	EventIDs        []string              `json:"event_ids"`
	ProofIDs        []string              `json:"proof_ids"`
	UngroupedFiles  []string              `json:"ungrouped_files"`
	UngroupedEvents []string              `json:"ungrouped_events"`
	ObligationIDs   []string              `json:"obligation_ids,omitempty"`
	WorkspaceIDs    []string              `json:"workspace_ids,omitempty"`
	UnknownEffects  []UnknownEffectRecord `json:"unknown_effects,omitempty"`
	TotalCount      int                   `json:"total_count"`
}

type CapsuleCoverageIndicator struct {
	Status              string `json:"status"`
	GroupedTasks        int    `json:"grouped_tasks"`
	TotalTasks          int    `json:"total_tasks"`
	GroupedFiles        int    `json:"grouped_files"`
	UngroupedFiles      int    `json:"ungrouped_files"`
	TotalFiles          int    `json:"total_files"`
	GroupedEvents       int    `json:"grouped_events"`
	UnclassifiedEvents  int    `json:"unclassified_events"`
	GroupedProofs       int    `json:"grouped_proofs"`
	UnclassifiedProofs  int    `json:"unclassified_proofs"`
	AnomaliesTotal      int    `json:"anomalies_total"`
	UnknownEffectsTotal int    `json:"unknown_effects_total"`
	ContradictionsTotal int    `json:"contradictions_total"`
}

func canonicalCapsuleID(repository, anchorKind, anchor string) string {
	sum := sha256.Sum256([]byte(repository + "\x00" + anchorKind + "\x00" + anchor))
	return fmt.Sprintf("capsule:%x", sum[:12])
}

func canonicalAnomalyID(kind, capsuleID, subjectRef, relatedRef, detail string) string {
	sum := sha256.Sum256([]byte(kind + "\x00" + capsuleID + "\x00" + subjectRef + "\x00" + relatedRef + "\x00" + detail))
	return fmt.Sprintf("anomaly:%x", sum[:10])
}

func ComputeClusteringDigest(s *Snapshot) string {
	h := sha256.New()
	writePart := func(parts ...string) {
		for _, p := range parts {
			_, _ = h.Write([]byte(p))
			_, _ = h.Write([]byte{0})
		}
		_, _ = h.Write([]byte{'\n'})
	}

	observedHead := s.Source.HeadCommit
	if observedHead == "" {
		observedHead = s.Source.HeadSHA
	}
	freshness := s.Source.Freshness
	if s.Source.Replayed && s.Source.CapturedFreshness != "" {
		freshness = s.Source.CapturedFreshness
	}
	writePart("version", CapsuleClusteringVersion)
	writePart("source", s.Source.Repository, s.Source.CheckoutID, s.Source.Branch, observedHead, s.Source.Watermark, freshness)

	tasks := make([]*Task, len(s.Tasks))
	for i := range s.Tasks {
		tasks[i] = &s.Tasks[i]
	}
	slices.SortFunc(tasks, func(a, b *Task) int { return strings.Compare(a.ID, b.ID) })
	for _, t := range tasks {
		tags := sortedCapsuleRefs(slices.Clone(t.Tags))
		deps := sortedCapsuleRefs(slices.Clone(t.DependsOn))
		blocks := sortedCapsuleRefs(slices.Clone(t.Blocks))
		writePart("task", t.ID, t.Title, t.Description, NormalizeTaskStatus(t.Status),
			t.Component, t.IntentAnchor, t.ParentTaskID, t.VerificationState, t.RecordedVerificationStatus,
			fmt.Sprintf("%d", t.Revision), strings.Join(tags, ","), strings.Join(deps, ","), strings.Join(blocks, ","))
	}

	events := make([]*Event, len(s.Events))
	for i := range s.Events {
		events[i] = &s.Events[i]
	}
	slices.SortFunc(events, func(a, b *Event) int {
		if c := strings.Compare(a.EventID, b.EventID); c != 0 {
			return c
		}
		if a.Seq < b.Seq {
			return -1
		}
		if a.Seq > b.Seq {
			return 1
		}
		return 0
	})
	for _, ev := range events {
		payloadJSON := canonicalMapDigestJSON(ev.Payload)
		writePart("event", ev.EventID, fmt.Sprintf("%d", ev.Seq), ev.Stream, ev.Kind, ev.Tier, ev.Actor, ev.TaskID, ev.Summary, payloadJSON)
	}

	workspaces := make([]*Workspace, len(s.Workspaces))
	for i := range s.Workspaces {
		workspaces[i] = &s.Workspaces[i]
	}
	slices.SortFunc(workspaces, func(a, b *Workspace) int {
		if c := strings.Compare(a.ID, b.ID); c != 0 {
			return c
		}
		if c := strings.Compare(a.TaskID, b.TaskID); c != 0 {
			return c
		}
		return strings.Compare(a.Branch, b.Branch)
	})
	for _, ws := range workspaces {
		writePart("workspace", ws.ID, ws.Branch, ws.Owner, ws.Status, ws.TaskID, ws.CustodyState, ws.WorktreeID)
	}

	proofs := make([]*Proof, len(s.Proofs))
	for i := range s.Proofs {
		proofs[i] = &s.Proofs[i]
	}
	slices.SortFunc(proofs, func(a, b *Proof) int {
		if c := strings.Compare(a.ID, b.ID); c != 0 {
			return c
		}
		if c := strings.Compare(a.TargetRef, b.TargetRef); c != 0 {
			return c
		}
		return strings.Compare(a.Kind, b.Kind)
	})
	for _, p := range proofs {
		writePart("proof", p.ID, p.Kind, p.Status, p.CandidateSHA, p.CandidateApplicability,
			p.RecordedStatus, p.Applicability, fmt.Sprintf("%t", p.CanonicalBound), p.TargetRef, p.Summary, p.AssuranceClass)
	}

	knowledge := make([]*KnowledgeItem, len(s.Knowledge))
	for i := range s.Knowledge {
		knowledge[i] = &s.Knowledge[i]
	}
	slices.SortFunc(knowledge, func(a, b *KnowledgeItem) int { return compareKnowledgeItems(*a, *b) })
	for _, k := range knowledge {
		req := ""
		if k.RequiredProofs != nil {
			req = strings.Join(sortedCapsuleRefs(slices.Clone(*k.RequiredProofs)), ",")
		}
		writePart("knowledge", k.ID, k.Kind, strings.TrimSpace(k.Title), strings.TrimSpace(k.Content), k.Provenance, k.Status, req)
	}

	relations := make([]*RelationEdge, len(s.Relations))
	for i := range s.Relations {
		relations[i] = &s.Relations[i]
	}
	slices.SortFunc(relations, func(a, b *RelationEdge) int { return compareRelationEdges(*a, *b) })
	for _, r := range relations {
		writePart("relation", r.ID, r.FromID, r.ToID, r.Kind)
	}

	changes := make([]*ObservedFileChange, len(s.ObservedChanges))
	for i := range s.ObservedChanges {
		changes[i] = &s.ObservedChanges[i]
	}
	slices.SortFunc(changes, func(a, b *ObservedFileChange) int { return compareObservedFileChanges(*a, *b) })
	for _, c := range changes {
		syms := sortedCapsuleRefs(slices.Clone(c.Symbols))
		writePart("change", c.Path, c.Component, c.Contract, strings.Join(syms, ","), c.ChangeKind,
			c.TaskID, c.IntentAnchor, c.ObligationID, c.ProofID, c.WorkspaceID, c.Effect,
			strings.TrimSpace(c.Caption), c.CaptionSource, c.CaptionClaimedStatus)
	}

	return fmt.Sprintf("sha256:%x", h.Sum(nil))
}

func canonicalMapDigestJSON(m map[string]any) string {
	if len(m) == 0 {
		return "{}"
	}
	raw, err := json.Marshal(m)
	if err != nil {
		return "{}"
	}
	return string(raw)
}

func compareKnowledgeItems(a, b KnowledgeItem) int {
	for _, cmp := range []int{
		strings.Compare(a.ID, b.ID),
		strings.Compare(a.Kind, b.Kind),
		strings.Compare(a.Provenance, b.Provenance),
		strings.Compare(strings.TrimSpace(a.Title), strings.TrimSpace(b.Title)),
		strings.Compare(a.Status, b.Status),
		strings.Compare(strings.TrimSpace(a.Content), strings.TrimSpace(b.Content)),
	} {
		if cmp != 0 {
			return cmp
		}
	}
	return 0
}

func compareRelationEdges(a, b RelationEdge) int {
	for _, cmp := range []int{
		strings.Compare(a.ID, b.ID),
		strings.Compare(a.FromID, b.FromID),
		strings.Compare(a.ToID, b.ToID),
		strings.Compare(a.Kind, b.Kind),
	} {
		if cmp != 0 {
			return cmp
		}
	}
	return 0
}

func compareObservedFileChanges(a, b ObservedFileChange) int {
	for _, cmp := range []int{
		strings.Compare(a.Path, b.Path),
		strings.Compare(a.TaskID, b.TaskID),
		strings.Compare(a.IntentAnchor, b.IntentAnchor),
		strings.Compare(a.ObligationID, b.ObligationID),
		strings.Compare(a.ProofID, b.ProofID),
		strings.Compare(a.Component, b.Component),
		strings.Compare(a.Contract, b.Contract),
		strings.Compare(a.ChangeKind, b.ChangeKind),
		strings.Compare(a.Effect, b.Effect),
		strings.Compare(strings.TrimSpace(a.Caption), strings.TrimSpace(b.Caption)),
		strings.Compare(a.CaptionSource, b.CaptionSource),
		strings.Compare(a.CaptionClaimedStatus, b.CaptionClaimedStatus),
	} {
		if cmp != 0 {
			return cmp
		}
	}
	return 0
}

func isCanonicalVerifiedProof(p Proof) bool {
	if p.Kind == "approval" || p.Kind == "claim" {
		return false
	}
	if strings.ToLower(strings.TrimSpace(p.Status)) != "verified" {
		return false
	}
	if strings.ToLower(strings.TrimSpace(p.CandidateApplicability)) == "unknown" {
		return false
	}
	switch strings.ToLower(strings.TrimSpace(p.Applicability)) {
	case "historical_stale_head", "unknown_binding", "approval_only", "claim_only", "health_cache_only", "failed", "pending":
		return false
	}
	return true
}

func isFailedOrStaleProof(p Proof) bool {
	switch strings.ToLower(strings.TrimSpace(p.Status)) {
	case "failed", "stale":
		return true
	}
	switch strings.ToLower(strings.TrimSpace(p.Applicability)) {
	case "failed", "historical_stale_head":
		return true
	}
	return false
}

func isUnmetObligation(k KnowledgeItem) bool {
	switch strings.ToLower(strings.TrimSpace(k.Status)) {
	case "open", "unmet", "pending", "failed", "blocked", "unknown", "":
		return true
	}
	return false
}

func isUnknownEffectValue(effect, changeKind string) bool {
	norm := strings.ToLower(strings.TrimSpace(effect))
	switch norm {
	case "unknown", "unknown_effect", "unclassified", "unverified_effect", "side_effect_unknown", "indeterminate":
		return true
	}
	if norm == "" && strings.ToLower(strings.TrimSpace(changeKind)) == "unknown" {
		return true
	}
	return false
}

func isOptimisticVerificationClaim(c CaptionClaim) bool {
	claimed := strings.ToLower(strings.TrimSpace(c.ClaimedStatus))
	switch claimed {
	case "verified", "passed", "pass", "complete", "completed", "closed", "safe", "approved", "proven", "certified", "green":
		return true
	}
	lower := strings.ToLower(strings.TrimSpace(c.Text))
	if lower == "" {
		return false
	}
	for _, phrase := range []string{
		"100% verified",
		"fully verified",
		"verified safe",
		"proven safe",
		"all checks pass",
		"all tests pass",
		"certified safe",
		"safe to ship",
		"safe to merge",
		"guaranteed safe",
		"fully complete",
		"zero risk",
	} {
		if strings.Contains(lower, phrase) {
			return true
		}
	}
	return false
}

func isSemanticRelationKind(kind string) bool {
	switch strings.ToLower(strings.TrimSpace(kind)) {
	case "semantic_link", "same_intent", "related_to", "touches_file", "modifies_file",
		"defines_symbol", "implements_contract", "satisfies_obligation", "verifies",
		"belongs_to_component", "contradicts", "false_relation", "conflicts_with", "semantic_conflict":
		return true
	}
	return false
}

func isExplicitContradictionEdge(kind string) bool {
	switch strings.ToLower(strings.TrimSpace(kind)) {
	case "contradicts", "false_relation", "conflicts_with", "semantic_conflict":
		return true
	}
	return false
}

func extractPayloadStrings(payload map[string]any, keys ...string) []string {
	if len(payload) == 0 {
		return nil
	}
	var out []string
	for _, key := range keys {
		raw, ok := payload[key]
		if !ok || raw == nil {
			continue
		}
		switch v := raw.(type) {
		case string:
			if trimmed := strings.TrimSpace(v); trimmed != "" {
				out = append(out, trimmed)
			}
		case []string:
			for _, s := range v {
				if trimmed := strings.TrimSpace(s); trimmed != "" {
					out = append(out, trimmed)
				}
			}
		case []any:
			for _, item := range v {
				if s, ok := item.(string); ok {
					if trimmed := strings.TrimSpace(s); trimmed != "" {
						out = append(out, trimmed)
					}
				}
			}
		}
	}
	return sortedCapsuleRefs(out)
}

func extractPayloadBool(payload map[string]any, key string) bool {
	if len(payload) == 0 {
		return false
	}
	v, ok := payload[key]
	if !ok {
		return false
	}
	b, ok := v.(bool)
	return ok && b
}

func sortSupportingAnchors(anchors []SupportingAnchor) []SupportingAnchor {
	if len(anchors) == 0 {
		return []SupportingAnchor{}
	}
	slices.SortFunc(anchors, func(a, b SupportingAnchor) int {
		for _, cmp := range []int{
			strings.Compare(a.Kind, b.Kind),
			strings.Compare(a.Ref, b.Ref),
			strings.Compare(a.Authority, b.Authority),
			strings.Compare(a.Basis, b.Basis),
		} {
			if cmp != 0 {
				return cmp
			}
		}
		return 0
	})
	return slices.Compact(anchors)
}

func sortCaptionClaims(claims []CaptionClaim) []CaptionClaim {
	if len(claims) == 0 {
		return nil
	}
	slices.SortFunc(claims, func(a, b CaptionClaim) int {
		for _, cmp := range []int{
			strings.Compare(a.Source, b.Source),
			strings.Compare(a.Text, b.Text),
			strings.Compare(a.ClaimedStatus, b.ClaimedStatus),
			strings.Compare(a.Authority, b.Authority),
		} {
			if cmp != 0 {
				return cmp
			}
		}
		return 0
	})
	return slices.Compact(claims)
}

func sortAnomalies(anomalies []ClusteringAnomaly) []ClusteringAnomaly {
	if len(anomalies) == 0 {
		return []ClusteringAnomaly{}
	}
	severityRank := func(s string) int {
		switch s {
		case "high":
			return 0
		case "medium":
			return 1
		default:
			return 2
		}
	}
	slices.SortFunc(anomalies, func(a, b ClusteringAnomaly) int {
		if r := severityRank(a.Severity) - severityRank(b.Severity); r != 0 {
			return r
		}
		for _, cmp := range []int{
			strings.Compare(a.Kind, b.Kind),
			strings.Compare(a.CapsuleID, b.CapsuleID),
			strings.Compare(a.SubjectRef, b.SubjectRef),
			strings.Compare(a.RelatedRef, b.RelatedRef),
			strings.Compare(a.ID, b.ID),
			strings.Compare(a.Detail, b.Detail),
		} {
			if cmp != 0 {
				return cmp
			}
		}
		return 0
	})
	return slices.Compact(anomalies)
}

func sortContradictions(list []ClusteringCaptionContradiction) []ClusteringCaptionContradiction {
	if len(list) == 0 {
		return nil
	}
	for i := range list {
		list[i].Captions = sortedCapsuleRefs(list[i].Captions)
		list[i].Sources = sortedCapsuleRefs(list[i].Sources)
	}
	slices.SortFunc(list, func(a, b ClusteringCaptionContradiction) int {
		for _, cmp := range []int{
			strings.Compare(a.CapsuleID, b.CapsuleID),
			strings.Compare(a.IntentAnchor, b.IntentAnchor),
			strings.Compare(a.Reason, b.Reason),
			strings.Compare(strings.Join(a.Captions, "\x00"), strings.Join(b.Captions, "\x00")),
		} {
			if cmp != 0 {
				return cmp
			}
		}
		return 0
	})
	dedup := make([]ClusteringCaptionContradiction, 0, len(list))
	for _, item := range list {
		if len(dedup) > 0 {
			prev := dedup[len(dedup)-1]
			if prev.CapsuleID == item.CapsuleID && prev.IntentAnchor == item.IntentAnchor &&
				prev.Reason == item.Reason && slices.Equal(prev.Captions, item.Captions) &&
				slices.Equal(prev.Sources, item.Sources) {
				continue
			}
		}
		dedup = append(dedup, item)
	}
	return dedup
}

func sortUnknownEffects(list []UnknownEffectRecord) []UnknownEffectRecord {
	if len(list) == 0 {
		return nil
	}
	slices.SortFunc(list, func(a, b UnknownEffectRecord) int {
		for _, cmp := range []int{
			strings.Compare(a.CapsuleID, b.CapsuleID),
			strings.Compare(a.SourceKind, b.SourceKind),
			strings.Compare(a.SourceRef, b.SourceRef),
			strings.Compare(a.Path, b.Path),
			strings.Compare(a.Effect, b.Effect),
			strings.Compare(a.Detail, b.Detail),
		} {
			if cmp != 0 {
				return cmp
			}
		}
		return 0
	})
	return slices.Compact(list)
}

func sortedMapKeys(m map[string]bool) []string {
	if len(m) == 0 {
		return nil
	}
	keys := make([]string, 0, len(m))
	for k := range m {
		if k != "" {
			keys = append(keys, k)
		}
	}
	sort.Strings(keys)
	return keys
}
