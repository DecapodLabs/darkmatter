package scene

import (
	"fmt"
	"slices"
	"strings"

	"github.com/DecapodLabs/darkmatter/internal/snapshot"
)

func BuildSceneCapsuleCaptions(sc *Scene) {
	if sc == nil {
		return
	}

	freshness := sceneCaptionFreshness(sc.Source)
	snap := snapshot.Snapshot{
		SchemaVersion: snapshot.SchemaVersion,
		GeneratedAt:   sc.ObservedAt,
		Source: snapshot.Source{
			Mode:       sc.Source.Mode,
			Repository: sc.Source.RepositoryName,
			Branch:     sc.Source.Branch,
			HeadSHA:    sc.Source.ObservedHeadSHA,
			HeadCommit: sc.Source.ObservedHeadSHA,
			Freshness:  freshness,
			Watermark:  sc.Source.SnapshotID,
			ReadOnly:   true,
		},
	}

	targetsByFrom := map[string][]SceneEdge{}
	dependentsByTarget := map[string][]string{}
	entityByCanonical := make(map[string]SceneEntity, len(sc.Entities))
	for _, ent := range sc.Entities {
		entityByCanonical[ent.CanonicalID] = ent
	}
	for _, ed := range sc.Edges {
		targetsByFrom[ed.FromCanonicalID] = append(targetsByFrom[ed.FromCanonicalID], ed)
		if ed.EdgeKind == "depends_on" || ed.EdgeKind == "depends_on_resolved" {
			if fromEnt, ok := entityByCanonical[ed.FromCanonicalID]; ok && fromEnt.Key.Kind == "task" {
				if toEnt, ok2 := entityByCanonical[ed.ToCanonicalID]; ok2 && toEnt.Key.Kind == "task" {
					dependentsByTarget[toEnt.Key.ID] = append(dependentsByTarget[toEnt.Key.ID], fromEnt.Key.ID)
				}
			}
		}
		if fromEnt, ok := entityByCanonical[ed.FromCanonicalID]; ok {
			if toEnt, ok2 := entityByCanonical[ed.ToCanonicalID]; ok2 {
				snap.Relations = append(snap.Relations, snapshot.RelationEdge{
					ID:     ed.EdgeID,
					FromID: fromEnt.Key.ID,
					ToID:   toEnt.Key.ID,
					Kind:   ed.EdgeKind,
				})
			}
		}
	}

	canonicalByRecordKey := map[string]string{}
	for _, ent := range sc.Entities {
		canonicalByRecordKey[ent.Key.Kind+"::"+ent.Key.ID] = ent.CanonicalID
		switch ent.Key.Kind {
		case "task":
			snap.Tasks = append(snap.Tasks, projectSceneTask(ent, dependentsByTarget[ent.Key.ID]))
		case "obligation", "decision", "risk_zone", "commitment", "intent":
			snap.Knowledge = append(snap.Knowledge, projectSceneKnowledge(ent))
		case "task_verification", "proof_event", "claim", "approval", "health_cache":
			snap.Proofs = append(snap.Proofs, projectSceneProof(ent, targetsByFrom[ent.CanonicalID], entityByCanonical, sc.Source.ObservedHeadSHA))
		case "authoring_binding":
			snap.Workspaces = append(snap.Workspaces, projectSceneWorkspace(ent, targetsByFrom[ent.CanonicalID], entityByCanonical))
		}
	}

	for _, ev := range sc.Events {
		taskID := ""
		if strings.EqualFold(ev.SubjectKind, "task") {
			taskID = ev.SubjectID
		}
		snap.Events = append(snap.Events, snapshot.Event{
			EventID: ev.EventID,
			Seq:     ev.Seq,
			TS:      ev.TS,
			Stream:  ev.Stream,
			Kind:    ev.EventType,
			Actor:   ev.Actor,
			TaskID:  taskID,
			Summary: ev.EventType,
		})
	}

	snap.EnsureNonNilSlices()
	snap.BuildEvolutionCapsules()
	if snap.Capsules == nil {
		sc.CapsuleCaptions = []snapshot.CapsuleCaption{}
		return
	}

	out := make([]snapshot.CapsuleCaption, 0, len(snap.Capsules.Items)+1)
	for _, item := range snap.Capsules.Items {
		if item.Caption == nil {
			continue
		}
		capCopy := *item.Caption
		applySceneFindingsToCaption(&capCopy, sc, canonicalByRecordKey)
		out = append(out, capCopy)
	}
	if snap.Capsules.UnclassifiedCaption != nil {
		uncl := *snap.Capsules.UnclassifiedCaption
		applySceneFindingsToCaption(&uncl, sc, canonicalByRecordKey)
		out = append(out, uncl)
	}

	sc.CapsuleCaptions = out
}

func sceneCaptionFreshness(src ObservationSource) string {
	if strings.EqualFold(strings.TrimSpace(src.Mode), "fixture") {
		return "fixture"
	}
	switch src.Coverage {
	case CoverageMissing, CoverageDenied:
		return "disconnected"
	case CoverageStale:
		return "stale"
	case CoveragePartial, CoverageTruncated:
		return "degraded"
	case CoverageObserved:
		return "live"
	default:
		return "degraded"
	}
}

func projectSceneTask(ent SceneEntity, blocks []string) snapshot.Task {
	status := strings.TrimSpace(stringField(ent.Fields, "status"))
	if status == "" {
		status = strings.TrimSpace(ent.EpistemicState)
	}
	intent := ""
	leaseState := "none"
	primaryOwner := ""
	if ent.TaskCustody != nil {
		intent = strings.TrimSpace(ent.TaskCustody.IntentAnchor)
		primaryOwner = strings.TrimSpace(ent.TaskCustody.PrimaryCustody)
		switch strings.ToLower(strings.TrimSpace(ent.TaskCustody.LeaseLifecycle)) {
		case "active":
			leaseState = "active"
		case "stale", "expired":
			leaseState = "stale"
		}
	}
	if intent == "" {
		intent = strings.TrimSpace(stringField(ent.Fields, "intent_anchor"))
	}
	comp := strings.TrimSpace(stringField(ent.Fields, "component", "scope", "dir_path"))
	verState := strings.TrimSpace(stringField(ent.Fields, "verification_state"))
	if verState == "" {
		switch strings.ToLower(strings.TrimSpace(ent.EpistemicState)) {
		case "verified":
			verState = "verified"
		case "claimed_unverified":
			verState = "claimed_unverified"
		default:
			verState = "unverified"
		}
	}
	blocksSorted := slices.Clone(blocks)
	slices.Sort(blocksSorted)
	blocksSorted = slices.Compact(blocksSorted)

	return snapshot.Task{
		ID:                ent.Key.ID,
		Title:             ent.Label,
		Status:            status,
		Owner:             primaryOwner,
		AssignedTo:        primaryOwner,
		Blocks:            blocksSorted,
		Component:         comp,
		LeaseState:        leaseState,
		VerificationState: verState,
		IntentAnchor:      intent,
		UpdatedAt:         ent.UpdatedAt,
	}
}

func projectSceneKnowledge(ent SceneEntity) snapshot.KnowledgeItem {
	status := strings.TrimSpace(stringField(ent.Fields, "status"))
	if status == "" {
		status = strings.TrimSpace(ent.EpistemicState)
	}
	prov := strings.TrimSpace(stringField(ent.Fields, "provenance", "intent_anchor", "intent_id"))
	if prov == "" && ent.Provenance.PrimaryKey != "" && ent.Key.Kind != "obligation" {
		prov = ent.Provenance.PrimaryKey
	}
	return snapshot.KnowledgeItem{
		ID:         ent.Key.ID,
		Kind:       ent.Key.Kind,
		Title:      ent.Label,
		Content:    ent.Subtitle,
		Provenance: prov,
		Status:     status,
		UpdatedAt:  ent.UpdatedAt,
	}
}

func projectSceneProof(ent SceneEntity, outEdges []SceneEdge, byCanonical map[string]SceneEntity, observedHead string) snapshot.Proof {
	targetRef := strings.TrimSpace(stringField(ent.Fields, "target_ref", "task_id", "claim_id", "subject"))
	if targetRef == "" {
		for _, ed := range outEdges {
			if target, ok := byCanonical[ed.ToCanonicalID]; ok {
				if target.Key.Kind == "task" || target.Key.Kind == "claim" || target.Key.Kind == "obligation" {
					targetRef = target.Key.ID
					break
				}
			}
		}
	}

	candSHA := ""
	candApp := ""
	app := strings.TrimSpace(stringField(ent.Fields, "proof_applicability", "applicability"))
	if ent.CandidateBinding != nil {
		candSHA = strings.TrimSpace(ent.CandidateBinding.CandidateSHA)
		if ent.CandidateBinding.MatchesHeadSHA != nil && !*ent.CandidateBinding.MatchesHeadSHA {
			app = "historical_stale_head"
		}
		if ent.CandidateBinding.RevisionMismatch || ent.CandidateBinding.LeaseMismatch {
			app = "failed"
		}
	}
	if candSHA == "" {
		candSHA = strings.TrimSpace(stringField(ent.Fields, "candidate_sha"))
	}
	if candSHA == "" && ent.Key.Kind != "claim" && ent.Key.Kind != "approval" {
		candApp = "unknown"
	}

	status := strings.ToLower(strings.TrimSpace(ent.EpistemicState))
	for _, fl := range ent.EpistemicFlags {
		switch strings.ToLower(strings.TrimSpace(fl)) {
		case "contradictory", "failed", "revoked", "mismatched_fence", "lease_fence_mismatch", "revision_mismatch":
			status = "failed"
		case "candidate_sha_mismatch", "stale", "expired":
			if status != "failed" {
				status = "stale"
			}
		}
	}
	switch status {
	case "verified", "passed", "pass":
		status = "verified"
	case "failed", "fail", "contradictory", "revoked", "denied":
		status = "failed"
	case "stale", "expired":
		status = "stale"
	case "pending":
		status = "pending"
	default:
		status = "unverified"
	}

	return snapshot.Proof{
		ID:                     ent.Key.ID,
		Kind:                   ent.Key.Kind,
		Status:                 status,
		CandidateSHA:           candSHA,
		CandidateApplicability: candApp,
		ObservationHeadSHA:     observedHead,
		Applicability:          app,
		TargetRef:              targetRef,
		Summary:                ent.Label,
		RecordedAt:             ent.UpdatedAt,
	}
}

func projectSceneWorkspace(ent SceneEntity, outEdges []SceneEdge, byCanonical map[string]SceneEntity) snapshot.Workspace {
	taskID := strings.TrimSpace(stringField(ent.Fields, "task_id"))
	if taskID == "" {
		for _, ed := range outEdges {
			if target, ok := byCanonical[ed.ToCanonicalID]; ok && target.Key.Kind == "task" {
				taskID = target.Key.ID
				break
			}
		}
	}
	return snapshot.Workspace{
		ID:        ent.Key.ID,
		Branch:    strings.TrimSpace(stringField(ent.Fields, "branch", "worktree_branch")),
		Owner:     strings.TrimSpace(stringField(ent.Fields, "owner", "agent_id")),
		Status:    strings.TrimSpace(ent.EpistemicState),
		TaskID:    taskID,
		UpdatedAt: ent.UpdatedAt,
	}
}

func applySceneFindingsToCaption(cap *snapshot.CapsuleCaption, sc *Scene, canonicalByRecordKey map[string]string) {
	if cap == nil || sc == nil {
		return
	}
	affected := map[string]bool{}
	for i := range cap.EvidenceLocators {
		loc := &cap.EvidenceLocators[i]
		if cid, ok := canonicalByRecordKey[loc.Kind+"::"+loc.ID]; ok {
			affected[cid] = true
			loc.SourceRef = cid
		}
		if loc.Kind == "proof" {
			for _, k := range []string{"task_verification", "proof_event", "claim", "approval", "health_cache"} {
				if cid, ok := canonicalByRecordKey[k+"::"+loc.ID]; ok {
					affected[cid] = true
					loc.SourceRef = cid
					break
				}
			}
		} else if loc.Kind == "workspace" {
			if cid, ok := canonicalByRecordKey["authoring_binding::"+loc.ID]; ok {
				affected[cid] = true
				loc.SourceRef = cid
			}
		}
	}

	var addedContradiction bool
	existingCode := map[string]bool{}
	for _, c := range cap.Contradictions {
		existingCode[c.Code+"::"+c.Summary] = true
	}

	for _, f := range sc.Findings {
		touches := false
		for _, entCID := range f.AffectedEntities {
			if affected[entCID] {
				touches = true
				break
			}
		}
		if !touches && f.Kind != "truncated_collection" && f.Kind != "tenant_scope_denied" {
			continue
		}
		switch f.Kind {
		case "lease_fence_mismatch", "mismatched_fence", "revision_mismatch", "contradictory", "revoked", "tenant_scope_denied":
			summary := neutralizeSceneFindingText(f.Title)
			key := f.Kind + "::" + summary
			if !existingCode[key] {
				existingCode[key] = true
				cap.Contradictions = append(cap.Contradictions, snapshot.CaptionContradiction{
					Code:        f.Kind,
					Severity:    "high",
					Summary:     summary,
					EvidenceIDs: slices.Clone(f.AffectedEntities),
				})
				addedContradiction = true
			}
		case "candidate_sha_mismatch":
			cap.Certainty.StaleOrMismatched = true
			cap.Risks = appendUniqueSorted(cap.Risks, neutralizeSceneFindingText(f.Title))
		case "truncated_collection":
			cap.Risks = appendUniqueSorted(cap.Risks, neutralizeSceneFindingText(f.Title))
		}
	}

	if addedContradiction && cap.Certainty.Tier != snapshot.TierUnobserved {
		cap.Certainty.Tier = snapshot.TierContradicted
		cap.Certainty.Label = snapshot.EpistemicTierLabel(snapshot.TierContradicted)
		cap.Certainty.ConfidentVerbsAdmitted = false
		cap.Certainty.StaleOrMismatched = true
		cap.Certainty.DowngradeReasons = appendUniqueSorted(cap.Certainty.DowngradeReasons, "scene finding reported contradiction or fence mismatch")

		if _, bad := snapshot.ContainsDisallowedConfidentVerb(cap.Dimensions.WhatIsDifferent); bad {
			cap.Dimensions.WhatIsDifferent = fmt.Sprintf("Recorded activity with %d unresolved scene contradiction(s)", len(cap.Contradictions))
		}
		if _, bad := snapshot.ContainsDisallowedConfidentVerb(cap.Dimensions.Why); bad {
			cap.Dimensions.Why = "Recorded intent requires reconciliation against active scene contradictions"
		}
		cap.Dimensions.CurrentCertainty = fmt.Sprintf(
			"%s at rev %s (%s observation): %s",
			cap.Certainty.Label,
			cap.Certainty.SourceRevision,
			cap.Certainty.Freshness,
			cap.Contradictions[0].Summary,
		)
		cap.Dimensions.RemainingWork = fmt.Sprintf(
			"Reconcile %d scene contradiction(s) and re-run current-candidate kernel proof at rev %s",
			len(cap.Contradictions),
			cap.Certainty.SourceRevision,
		)
		cap.ShortText = fmt.Sprintf(
			"[%s] %s | Why: %s | Remaining: %s (rev %s, %s)",
			cap.Certainty.Label,
			trimSceneClause(cap.Dimensions.WhatIsDifferent, 110),
			trimSceneClause(cap.Dimensions.Why, 72),
			trimSceneClause(cap.Dimensions.RemainingWork, 88),
			cap.Certainty.SourceRevision,
			cap.Certainty.Freshness,
		)
		lines := []string{
			"What is different: " + cap.Dimensions.WhatIsDifferent,
			"Why: " + cap.Dimensions.Why,
			"Impact: " + cap.Dimensions.Impact,
			"Current certainty: " + cap.Dimensions.CurrentCertainty,
			"Remaining work: " + cap.Dimensions.RemainingWork,
		}
		if len(cap.Contradictions) > 0 {
			cs := make([]string, 0, len(cap.Contradictions))
			for _, c := range cap.Contradictions {
				cs = append(cs, c.Summary)
			}
			lines = append(lines, "Contradictions: "+strings.Join(cs, "; "))
		}
		if len(cap.Risks) > 0 {
			lines = append(lines, "Risks: "+strings.Join(cap.Risks, "; "))
		}
		if len(cap.UnclassifiedOutcomes) > 0 {
			us := make([]string, 0, len(cap.UnclassifiedOutcomes))
			for _, u := range cap.UnclassifiedOutcomes {
				us = append(us, u.Summary)
			}
			lines = append(lines, "Unclassified: "+strings.Join(us, "; "))
		}
		cap.LongText = strings.Join(lines, "\n")
	}
}

func neutralizeSceneFindingText(raw string) string {
	s := strings.TrimSpace(strings.ReplaceAll(raw, "\u2014", "-"))
	if _, bad := snapshot.ContainsDisallowedConfidentVerb(s); !bad {
		return s
	}
	replacer := strings.NewReplacer(
		"verified", "recorded",
		"Verified", "Recorded",
		"fixed", "changed",
		"Fixed", "Changed",
		"proven", "recorded",
		"Proven", "Recorded",
		"completed", "marked_done",
		"Completed", "Marked_done",
		"complete", "marked_done",
		"Complete", "Marked_done",
	)
	return replacer.Replace(s)
}

func appendUniqueSorted(list []string, val string) []string {
	val = strings.TrimSpace(val)
	if val == "" {
		return list
	}
	list = append(list, val)
	slices.Sort(list)
	return slices.Compact(list)
}

func trimSceneClause(s string, maxLen int) string {
	s = strings.TrimSpace(s)
	if len(s) <= maxLen {
		return s
	}
	if maxLen <= 3 {
		return s[:maxLen]
	}
	return strings.TrimSpace(s[:maxLen-3]) + "..."
}

func stringField(fields map[string]any, keys ...string) string {
	if fields == nil {
		return ""
	}
	for _, k := range keys {
		if v, ok := fields[k]; ok {
			if s, ok2 := v.(string); ok2 && strings.TrimSpace(s) != "" {
				return s
			}
		}
	}
	return ""
}
