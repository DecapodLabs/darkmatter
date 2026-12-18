package scene

import (
	"slices"
	"strings"

	"github.com/DecapodLabs/darkmatter/internal/snapshot"
)

func AttachEvolutionCapsules(sc *Scene) {
	if sc == nil {
		return
	}

	freshness := "live"
	switch sc.Source.Coverage {
	case CoverageStale:
		freshness = "stale"
	case CoveragePartial, CoverageTruncated:
		freshness = "degraded"
	case CoverageMissing, CoverageDenied, CoverageUnsupported:
		freshness = "disconnected"
	}
	if sc.Source.Mode == "fixture" {
		freshness = "fixture"
	}

	snap := snapshot.Snapshot{
		SchemaVersion: snapshot.SchemaVersion,
		GeneratedAt:   firstNonEmptyString(sc.ObservedAt, sc.GeneratedAt),
		Source: snapshot.Source{
			Mode:       sc.Source.Mode,
			Repository: firstNonEmptyString(sc.Source.RepositoryName, sc.Source.RepoScope),
			CheckoutID: sc.Source.RepoScope,
			Branch:     sc.Source.Branch,
			HeadCommit: sc.Source.ObservedHeadSHA,
			HeadSHA:    sc.Source.ObservedHeadSHA,
			Watermark:  firstNonEmptyString(sc.Source.SnapshotID, "scene"),
			Freshness:  freshness,
			ReadOnly:   true,
			Notice:     sc.Source.Notice,
		},
	}

	bindingToTask := map[string]string{}
	proofToTarget := map[string]string{}
	taskComponents := map[string]string{}
	var fileAnchors []snapshot.CapsuleSourceAnchor

	for _, edge := range sc.Edges {
		switch edge.EdgeKind {
		case "binds_task_custody":
			if edge.ToKey.Kind == "task" && edge.FromKey.ID != "" {
				bindingToTask[edge.FromKey.ID] = edge.ToKey.ID
			}
		case "verifies_task", "proves_claim", "approves_target", "caches_claim_health":
			if edge.FromKey.ID != "" && edge.ToKey.ID != "" {
				proofToTarget[edge.FromCanonicalID] = edge.ToKey.ID
			}
		case "touches_component", "impacts_component", "implements_component":
			if edge.FromKey.Kind == "task" && edge.ToKey.ID != "" {
				taskComponents[edge.FromKey.ID] = edge.ToKey.ID
			}
		case "touches_file", "source_anchor":
			if edge.FromKey.Kind == "task" && edge.ToKey.ID != "" {
				fileAnchors = append(fileAnchors, snapshot.CapsuleSourceAnchor{
					AnchorID:  "anchor:" + edge.ToKey.ID,
					Path:      edge.ToKey.ID,
					CommitSHA: sc.Source.ObservedHeadSHA,
					Status:    "present",
					SourceRef: "scene_edge:" + edge.EdgeID,
					TaskIDs:   []string{edge.FromKey.ID},
				})
			}
		case "depends_on_resolved":
			snap.Relations = append(snap.Relations, snapshot.RelationEdge{
				ID:     edge.EdgeID,
				FromID: edge.FromKey.ID,
				ToID:   edge.ToKey.ID,
				Kind:   "depends_on",
			})
		case "split_from", "merged_from", "supersedes", "superseded_by", "contradicts", "impacts_contract":
			snap.Relations = append(snap.Relations, snapshot.RelationEdge{
				ID:     edge.EdgeID,
				FromID: edge.FromKey.ID,
				ToID:   edge.ToKey.ID,
				Kind:   edge.EdgeKind,
			})
		}
	}

	for _, ent := range sc.Entities {
		switch ent.Key.Kind {
		case "task":
			t := snapshot.Task{
				ID:        ent.Key.ID,
				Title:     ent.Label,
				Status:    ent.EpistemicState,
				Component: taskComponents[ent.Key.ID],
				CreatedAt: ent.CreatedAt,
				UpdatedAt: ent.UpdatedAt,
			}
			if ent.TaskCustody != nil {
				t.AssignedTo = ent.TaskCustody.PrimaryCustody
				t.Owner = ent.TaskCustody.AuthoredOwner
				t.IntentAnchor = ent.TaskCustody.IntentAnchor
				t.LeaseState = ent.TaskCustody.LeaseLifecycle
				t.LeaseExpiresAt = ent.TaskCustody.LeaseExpiresAt
				t.DependsOn = slices.Clone(ent.TaskCustody.ResolvedDependencies)
			}
			if ent.Revision != nil {
				t.Revision = int(*ent.Revision)
			}
			if ent.LeaseGeneration != nil {
				t.LeaseGeneration = int(*ent.LeaseGeneration)
			}
			if comp, ok := fieldString(ent.Fields, "component"); ok && t.Component == "" {
				t.Component = comp
			}
			if tags := fieldStringSlice(ent.Fields, "tags"); len(tags) > 0 {
				t.Tags = tags
			}
			snap.Tasks = append(snap.Tasks, t)

		case "authoring_binding":
			w := snapshot.Workspace{
				ID:         ent.Key.ID,
				Branch:     ent.Label,
				Status:     ent.EpistemicState,
				TaskID:     bindingToTask[ent.Key.ID],
				UpdatedAt:  ent.UpdatedAt,
				RecordKind: "authoring_binding",
			}
			if owner, ok := fieldString(ent.Fields, "agent_id"); ok {
				w.Owner = owner
			}
			if tid, ok := fieldString(ent.Fields, "task_id"); ok && w.TaskID == "" {
				w.TaskID = tid
			}
			snap.Workspaces = append(snap.Workspaces, w)

		case "agent":
			a := snapshot.Agent{
				AgentID: ent.Key.ID,
				Status:  ent.EpistemicState,
			}
			if tid, ok := fieldString(ent.Fields, "current_task_id"); ok {
				a.CurrentTaskID = tid
			}
			if tl, ok := fieldString(ent.Fields, "trust_level"); ok {
				a.TrustLevel = tl
			}
			snap.Agents = append(snap.Agents, a)

		case "task_verification", "proof_event", "claim", "approval", "health_cache":
			target := proofToTarget[ent.CanonicalID]
			if target == "" {
				if tr, ok := fieldString(ent.Fields, "target_ref"); ok {
					target = tr
				} else if ent.Key.Kind == "task_verification" {
					target = ent.Key.ID
				}
			}
			p := snapshot.Proof{
				ID:             ent.Key.Kind + ":" + ent.Key.ID,
				Kind:           ent.Key.Kind,
				Status:         ent.EpistemicState,
				RecordedStatus: ent.EpistemicState,
				TargetRef:      target,
				Summary:        ent.Label,
				RecordedAt:     ent.UpdatedAt,
			}
			if ent.CandidateBinding != nil {
				p.CandidateSHA = ent.CandidateBinding.CandidateSHA
				p.BaseSHA = ent.CandidateBinding.BaseSHA
				p.TreeSHA = ent.CandidateBinding.TreeSHA
				p.ReceiptID = ent.CandidateBinding.ReceiptID
				if ent.CandidateBinding.MatchesHeadSHA != nil && *ent.CandidateBinding.MatchesHeadSHA &&
					strings.EqualFold(ent.EpistemicState, "verified") && ent.Key.Kind != "health_cache" && ent.Key.Kind != "approval" && ent.Key.Kind != "claim" {
					p.Applicability = "current_verified"
					p.CanonicalBound = true
				} else if ent.CandidateBinding.MatchesHeadSHA != nil && !*ent.CandidateBinding.MatchesHeadSHA {
					p.Applicability = "historical_stale_head"
				}
			}
			if slices.Contains(ent.EpistemicFlags, "contradictory") {
				p.Status = "failed"
				p.Applicability = "failed"
			}
			snap.Proofs = append(snap.Proofs, p)

		case "obligation", "intent", "commitment", "decision", "knowledge":
			ki := snapshot.KnowledgeItem{
				ID:        ent.Key.ID,
				Kind:      ent.Key.Kind,
				Title:     ent.Label,
				Content:   ent.Subtitle,
				Status:    ent.EpistemicState,
				UpdatedAt: ent.UpdatedAt,
			}
			if prov, ok := fieldString(ent.Fields, "provenance"); ok {
				ki.Provenance = prov
			}
			snap.Knowledge = append(snap.Knowledge, ki)
		}
	}

	for _, ev := range sc.Events {
		taskID := ""
		if ev.SubjectKind == "task" {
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
			Payload: ev.Payload,
		})
	}

	var baseline *snapshot.CapsuleBaseline
	baseCommits := map[string]string{}
	baseTrees := map[string]string{}
	for _, art := range sc.NonDBArtifacts {
		if strings.TrimSpace(art.BaseSHA) != "" {
			baseCommits[strings.TrimSpace(art.BaseSHA)] = art.ArtifactID
		}
		if strings.TrimSpace(art.TreeSHA) != "" {
			baseTrees[strings.TrimSpace(art.TreeSHA)] = art.ArtifactID
		}
	}
	if len(baseCommits) == 1 {
		for commit, artID := range baseCommits {
			b := &snapshot.CapsuleBaseline{
				Commit:    commit,
				SourceRef: "non_db_artifact:" + artID,
			}
			if len(baseTrees) == 1 {
				for tree := range baseTrees {
					b.TreeSHA = tree
				}
			}
			baseline = b
		}
	}

	snap.EnsureNonNilSlices()
	snap.BuildEvolutionCapsulesWithOptions(snapshot.CapsuleBuildOptions{
		Baseline:    baseline,
		FileAnchors: fileAnchors,
	})
	sc.EvolutionCapsules = snap.Capsules
}

func firstNonEmptyString(values ...string) string {
	for _, v := range values {
		if trimmed := strings.TrimSpace(v); trimmed != "" {
			return trimmed
		}
	}
	return ""
}

func fieldString(m map[string]any, key string) (string, bool) {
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

func fieldStringSlice(m map[string]any, key string) []string {
	if len(m) == 0 {
		return nil
	}
	raw, ok := m[key]
	if !ok || raw == nil {
		return nil
	}
	switch v := raw.(type) {
	case []string:
		return slices.Clone(v)
	case []any:
		out := make([]string, 0, len(v))
		for _, item := range v {
			if s, ok := item.(string); ok && strings.TrimSpace(s) != "" {
				out = append(out, strings.TrimSpace(s))
			}
		}
		return out
	}
	return nil
}
