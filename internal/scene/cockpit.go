package scene

import (
	"fmt"
	"slices"
	"strings"

	"github.com/DecapodLabs/darkmatter/internal/snapshot"
)

func BuildCockpitOverview(sc Scene) snapshot.CockpitOverview {
	snap := sceneToSnapshot(sc)
	snap.BuildCockpitOverview()
	ov := *snap.CockpitOverview

	var govArt *NonDBArtifact
	for i := range sc.NonDBArtifacts {
		if sc.NonDBArtifacts[i].ArtifactID == "governance.json" || sc.NonDBArtifacts[i].Path == ".decapod/governance.json" {
			cp := sc.NonDBArtifacts[i]
			govArt = &cp
			break
		}
	}

	if govArt != nil {
		valStatus := ""
		receiptID := ""
		if govArt.Metadata != nil {
			if s, ok := govArt.Metadata["validation_status"].(string); ok {
				valStatus = strings.TrimSpace(s)
			}
			if s, ok := govArt.Metadata["receipt_id"].(string); ok {
				receiptID = strings.TrimSpace(s)
			}
		}
		if receiptID == "" && len(govArt.ValidationRefs) > 0 {
			receiptID = strings.TrimSpace(govArt.ValidationRefs[0])
		}

		ov.PRReadiness.GovernedVerdictSource = "governance.json"
		if valStatus != "" {
			ov.PRReadiness.GovernedVerdictRaw = valStatus
		} else {
			ov.PRReadiness.GovernedVerdictRaw = "unrecorded"
		}
		if govArt.CandidateSHA != "" {
			ov.PRReadiness.RecordedHead.HeadSHA = govArt.CandidateSHA
		}
		if govArt.TreeSHA != "" {
			ov.PRReadiness.RecordedHead.TreeSHA = govArt.TreeSHA
		}
		if govArt.BaseSHA != "" {
			ov.PRReadiness.RecordedHead.BaseSHA = govArt.BaseSHA
			if ov.Observation.BaseSHA == "" {
				ov.Observation.BaseSHA = govArt.BaseSHA
			}
		}
		if receiptID != "" {
			ov.PRReadiness.RecordedHead.ReceiptID = receiptID
		}

		headSHA := strings.TrimSpace(sc.Source.ObservedHeadSHA)
		candSHA := strings.TrimSpace(govArt.CandidateSHA)
		var matchesHead *bool
		if headSHA != "" && candSHA != "" {
			m := strings.EqualFold(headSHA, candSHA) ||
				(len(headSHA) >= 7 && len(candSHA) >= 7 && (strings.HasPrefix(strings.ToLower(headSHA), strings.ToLower(candSHA)) || strings.HasPrefix(strings.ToLower(candSHA), strings.ToLower(headSHA))))
			matchesHead = &m
			ov.PRReadiness.RecordedHead.MatchesObservedHead = matchesHead
		}

		govCheck := snapshot.CockpitValidationCheck{
			CheckID:         "governance_validation:" + cockpitFirstNonEmpty(receiptID, "governance.json"),
			Name:            "Tracked .decapod/governance.json validation verdict",
			Kind:            "governance_validation",
			Category:        "required",
			Status:          "unknown",
			Freshness:       "unknown",
			Applicability:   "unknown_binding",
			TargetRef:       ".decapod/governance.json",
			CandidateSHA:    candSHA,
			ObservedHeadSHA: headSHA,
			ReceiptID:       receiptID,
			AssuranceClass:  "governed_validation_receipt",
			Summary:         govArt.Summary,
			ProvenanceRef:   ".decapod/governance.json",
		}

		if isFailedToken(valStatus) {
			govCheck.Status = "failed"
			govCheck.Freshness = "current"
			govCheck.Applicability = "failed"
			ov.ValidationPipeline.RequiredChecks = append(ov.ValidationPipeline.RequiredChecks, govCheck)
			ov.ValidationPipeline.EvidenceFreshness.FailedCount++
			ov.ValidationPipeline.EvidenceFreshness.OverallState = "failed"
			ov.PRReadiness.Blockers = append(ov.PRReadiness.Blockers, snapshot.CockpitReadinessBlocker{
				BlockerID:                "scene:gov:validation_failed",
				Kind:                     "failed_validation",
				Severity:                 "critical",
				RequiresHumanAction:      false,
				AutonomousRepairPossible: true,
				Title:                    "Governed validation failed in .decapod/governance.json",
				Detail:                   fmt.Sprintf("Recorded validation_status=%q (receipt=%s).", valStatus, cockpitFirstNonEmpty(receiptID, "unrecorded")),
				SubjectID:                ".decapod/governance.json",
				ProvenanceRefs:           []string{".decapod/governance.json"},
			})
			ov.PRReadiness.Verdict = "failed"
			ov.PRReadiness.PublicationStatus = "blocked"
		} else if matchesHead != nil && !*matchesHead {
			govCheck.Status = "stale"
			govCheck.Freshness = "stale"
			govCheck.Applicability = "historical_stale_head"
			ov.ValidationPipeline.RequiredChecks = append(ov.ValidationPipeline.RequiredChecks, govCheck)
			ov.ValidationPipeline.StaleChecks = append(ov.ValidationPipeline.StaleChecks, govCheck)
			ov.ValidationPipeline.EvidenceFreshness.StaleCount++
			if ov.ValidationPipeline.EvidenceFreshness.OverallState != "failed" {
				ov.ValidationPipeline.EvidenceFreshness.OverallState = "stale"
			}
			ov.PRReadiness.Blockers = append(ov.PRReadiness.Blockers, snapshot.CockpitReadinessBlocker{
				BlockerID:                "scene:gov:candidate_mismatch",
				Kind:                     "stale_check",
				Severity:                 "high",
				RequiresHumanAction:      false,
				AutonomousRepairPossible: true,
				Title:                    "Governed validation receipt is stale against observed HEAD",
				Detail:                   fmt.Sprintf("governance.json candidate_sha=%s does not match observed HEAD=%s.", candSHA, headSHA),
				SubjectID:                ".decapod/governance.json",
				ProvenanceRefs:           []string{".decapod/governance.json"},
			})
			if ov.PRReadiness.Verdict != "failed" {
				ov.PRReadiness.Verdict = "stale"
				ov.PRReadiness.PublicationStatus = "blocked"
			}
		} else if isPassedToken(valStatus) && matchesHead != nil && *matchesHead {
			govCheck.Status = "verified"
			govCheck.Freshness = "current"
			govCheck.Applicability = "current_verified"
			ov.ValidationPipeline.RequiredChecks = append(ov.ValidationPipeline.RequiredChecks, govCheck)
			ov.ValidationPipeline.EvidenceFreshness.VerifiedCount++
			if len(ov.PRReadiness.Blockers) == 0 && sc.Source.Coverage == CoverageObserved {
				if ov.PRReadiness.Verdict != "published" {
					ov.PRReadiness.Verdict = "ready"
				}
				if ov.ValidationPipeline.EvidenceFreshness.OverallState == "unknown" {
					ov.ValidationPipeline.EvidenceFreshness.OverallState = "current"
				}
			}
		} else {
			ov.ValidationPipeline.RequiredChecks = append(ov.ValidationPipeline.RequiredChecks, govCheck)
		}

		if valStatus != "" {
			filtered := make([]snapshot.CockpitUnknownDisclosure, 0, len(ov.Unknowns))
			for _, u := range ov.Unknowns {
				if u.Code != "governed_pr_verdict_unrecorded" {
					filtered = append(filtered, u)
				}
			}
			ov.Unknowns = filtered
		}
	}

	existingConflicts := map[string]bool{}
	for _, c := range ov.ChangeRollup.ConflictedOwnership {
		existingConflicts[c.ConflictID] = true
	}
	for _, e := range sc.Entities {
		if e.Key.Kind != "task" || e.TaskCustody == nil || len(e.TaskCustody.SecondaryOwners) == 0 {
			continue
		}
		primary := strings.TrimSpace(e.TaskCustody.PrimaryCustody)
		others := []string{}
		refs := []string{"task:" + e.Key.ID}
		for _, so := range e.TaskCustody.SecondaryOwners {
			if ag := strings.TrimSpace(so.AgentID); ag != "" && ag != primary {
				others = append(others, ag)
				refs = append(refs, "task_owner:"+so.OwnerRowID)
			}
		}
		if len(others) > 0 {
			cid := "conflict:secondary_owners:" + e.Key.ID
			if !existingConflicts[cid] {
				existingConflicts[cid] = true
				actors := append([]string{}, others...)
				if primary != "" {
					actors = append(actors, primary)
				}
				slices.Sort(actors)
				actors = slices.Compact(actors)
				ov.ChangeRollup.ConflictedOwnership = append(ov.ChangeRollup.ConflictedOwnership, snapshot.CockpitOwnershipConflict{
					ConflictID:        cid,
					SubjectKind:       "task",
					SubjectID:         e.Key.ID,
					Title:             e.Label,
					PrimaryCustodian:  cockpitFirstNonEmpty(primary, "unknown"),
					ConflictingActors: actors,
					Reason:            fmt.Sprintf("Secondary task_owners entries (%s) overlap with primary custody %q.", strings.Join(others, ", "), cockpitFirstNonEmpty(primary, "unclaimed")),
					ProvenanceRefs:    refs,
				})
			}
		}
	}

	existingBlockers := map[string]bool{}
	for _, b := range ov.PRReadiness.Blockers {
		existingBlockers[b.BlockerID] = true
	}
	for _, f := range sc.Findings {
		if f.Severity != "critical" && f.Severity != "warning" {
			continue
		}
		bid := "scene:finding:" + f.FindingID
		if existingBlockers[bid] {
			continue
		}
		existingBlockers[bid] = true

		bKind := "incomplete_observation"
		requiresHuman := false
		autoRepair := true
		switch {
		case strings.Contains(f.Kind, "candidate_sha") || strings.Contains(f.Kind, "stale"):
			bKind = "stale_check"
		case strings.Contains(f.Kind, "lease") || strings.Contains(f.Kind, "custody"):
			bKind = "ownership_conflict"
			requiresHuman = true
			autoRepair = false
			cid := "conflict:finding:" + f.FindingID
			if !existingConflicts[cid] {
				existingConflicts[cid] = true
				ov.ChangeRollup.ConflictedOwnership = append(ov.ChangeRollup.ConflictedOwnership, snapshot.CockpitOwnershipConflict{
					ConflictID:        cid,
					SubjectKind:       "custody_fence",
					SubjectID:         f.FindingID,
					Title:             f.Title,
					PrimaryCustodian:  "unknown",
					ConflictingActors: f.AffectedEntities,
					Reason:            f.Detail,
					ProvenanceRefs:    append([]string{"finding:" + f.FindingID}, f.AffectedEntities...),
				})
			}
		case strings.Contains(f.Kind, "validation") || strings.Contains(f.Kind, "contradict"):
			bKind = "failed_validation"
		case strings.Contains(f.Kind, "revoked") || strings.Contains(f.Kind, "denied"):
			bKind = "incomplete_observation"
			requiresHuman = true
			autoRepair = false
		}

		sev := "medium"
		if f.Severity == "critical" {
			sev = "critical"
		} else if f.Severity == "warning" {
			sev = "high"
		}
		ov.PRReadiness.Blockers = append(ov.PRReadiness.Blockers, snapshot.CockpitReadinessBlocker{
			BlockerID:                bid,
			Kind:                     bKind,
			Severity:                 sev,
			RequiresHumanAction:      requiresHuman,
			AutonomousRepairPossible: autoRepair,
			Title:                    f.Title,
			Detail:                   f.Detail,
			SubjectID:                firstSliceItem(f.AffectedEntities),
			ProvenanceRefs:           append([]string{"finding:" + f.FindingID}, f.EvidenceRefs...),
		})
		if bKind == "failed_validation" {
			ov.PRReadiness.Verdict = "failed"
			ov.PRReadiness.PublicationStatus = "blocked"
		} else if bKind == "stale_check" && ov.PRReadiness.Verdict != "failed" {
			ov.PRReadiness.Verdict = "stale"
			ov.PRReadiness.PublicationStatus = "blocked"
		} else if ov.PRReadiness.Verdict == "ready" || ov.PRReadiness.Verdict == "unknown" {
			ov.PRReadiness.Verdict = "blocked"
			ov.PRReadiness.PublicationStatus = "blocked"
		}
	}

	for _, col := range sc.Collections {
		if col.Truncated || col.Coverage == CoverageTruncated || col.Coverage == CoverageDenied || col.Coverage == CoveragePartial {
			ov.Unknowns = append(ov.Unknowns, snapshot.CockpitUnknownDisclosure{
				Code:        "collection_" + string(col.Coverage) + ":" + col.Table,
				Panel:       "observation",
				Detail:      fmt.Sprintf("Table %q coverage is %s (%d of %d rows returned).", col.Table, col.Coverage, col.ReturnedRows, col.TotalRows),
				AffectedIDs: []string{col.Table},
			})
		}
	}

	ov.RecomputeSummary()
	ov.EnsureNonNilSlices()
	return ov
}

func sceneToSnapshot(sc Scene) snapshot.Snapshot {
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

	head := strings.TrimSpace(sc.Source.ObservedHeadSHA)
	shortHead := head
	if len(shortHead) > 12 {
		shortHead = shortHead[:12]
	}

	snap := snapshot.Snapshot{
		SchemaVersion: snapshot.SchemaVersion,
		GeneratedAt:   cockpitFirstNonEmpty(sc.ObservedAt, sc.GeneratedAt),
		Source: snapshot.Source{
			Mode:       cockpitFirstNonEmpty(sc.Source.Mode, "local_sqlite"),
			Repository: cockpitFirstNonEmpty(sc.Source.RepositoryName, sc.Source.RepoScope),
			CheckoutID: sc.Source.RepoScope,
			Branch:     sc.Source.Branch,
			HeadSHA:    shortHead,
			HeadCommit: head,
			Freshness:  freshness,
			Watermark:  cockpitFirstNonEmpty(sc.Source.SnapshotID, "scene"),
			ReadOnly:   true,
			Notice:     sc.Source.Notice,
		},
	}

	for _, e := range sc.Entities {
		switch e.Key.Kind {
		case "task":
			t := snapshot.Task{
				ID:          e.Key.ID,
				Title:       e.Label,
				Status:      cockpitFieldString(e.Fields, "status"),
				Priority:    cockpitFieldString(e.Fields, "priority"),
				Component:   cockpitFieldString(e.Fields, "component"),
				Description: cockpitFieldString(e.Fields, "description"),
				CreatedAt:   e.CreatedAt,
				UpdatedAt:   e.UpdatedAt,
			}
			if e.TaskCustody != nil {
				t.AssignedTo = e.TaskCustody.PrimaryCustody
				t.Owner = cockpitFirstNonEmpty(e.TaskCustody.AuthoredOwner, e.TaskCustody.PrimaryCustody)
				t.LeaseExpiresAt = e.TaskCustody.LeaseExpiresAt
				t.IntentAnchor = e.TaskCustody.IntentAnchor
				t.DependsOn = slices.Clone(e.TaskCustody.ResolvedDependencies)
				switch strings.ToLower(strings.TrimSpace(e.TaskCustody.LeaseLifecycle)) {
				case "active", "claimed":
					t.LeaseState = "active"
				case "expired", "stale":
					t.LeaseState = "stale"
				}
			}
			if e.LeaseGeneration != nil {
				t.LeaseGeneration = int(*e.LeaseGeneration)
			}
			if e.EpistemicState == "verified" {
				t.VerificationState = "verified"
			} else if e.EpistemicState == "claimed_unverified" {
				t.VerificationState = "claimed_unverified"
			} else {
				t.VerificationState = "unverified"
			}
			snap.Tasks = append(snap.Tasks, t)

		case "agent":
			snap.Agents = append(snap.Agents, snapshot.Agent{
				AgentID:          e.Key.ID,
				Status:           cockpitFirstNonEmpty(cockpitFieldString(e.Fields, "status"), e.EpistemicState),
				CurrentTaskID:    cockpitFieldString(e.Fields, "current_task_id"),
				CurrentTaskTitle: cockpitFieldString(e.Fields, "current_task_title"),
				WorkspaceBranch:  cockpitFieldString(e.Fields, "workspace_branch"),
				LastSeenAt:       cockpitFirstNonEmpty(cockpitFieldString(e.Fields, "last_seen_at"), e.UpdatedAt),
				LeaseExpiresAt:   cockpitFieldString(e.Fields, "lease_expires_at"),
				TrustLevel:       cockpitFieldString(e.Fields, "trust_level"),
			})

		case "authoring_binding", "workspace":
			var leaseGen int64
			if e.LeaseGeneration != nil {
				leaseGen = *e.LeaseGeneration
			}
			snap.Workspaces = append(snap.Workspaces, snapshot.Workspace{
				ID:              e.Key.ID,
				Branch:          cockpitFieldString(e.Fields, "branch"),
				Owner:           cockpitFirstNonEmpty(cockpitFieldString(e.Fields, "agent_id"), cockpitFieldString(e.Fields, "owner")),
				Status:          cockpitFirstNonEmpty(cockpitFieldString(e.Fields, "status"), e.EpistemicState),
				TaskID:          cockpitFieldString(e.Fields, "task_id"),
				WorktreeID:      cockpitFieldString(e.Fields, "worktree_id"),
				LeaseExpiresAt:  cockpitFieldString(e.Fields, "lease_expires_at"),
				LeaseGeneration: leaseGen,
				UpdatedAt:       e.UpdatedAt,
			})

		case "task_verification", "proof_event", "claim", "approval":
			p := snapshot.Proof{
				ID:             e.Key.ID,
				Kind:           e.Key.Kind,
				Status:         normalizeSceneProofStatus(e),
				TargetRef:      cockpitFirstNonEmpty(cockpitFieldString(e.Fields, "task_id"), cockpitFieldString(e.Fields, "claim_id"), cockpitFieldString(e.Fields, "target_ref"), cockpitFieldString(e.Fields, "subject_id")),
				Summary:        cockpitFirstNonEmpty(e.Label, e.Subtitle),
				RecordedAt:     cockpitFirstNonEmpty(e.UpdatedAt, e.CreatedAt),
				AssuranceClass: cockpitFirstNonEmpty(cockpitFieldString(e.Fields, "assurance_class"), string(e.Authority)),
			}
			if e.CandidateBinding != nil {
				p.CandidateSHA = e.CandidateBinding.CandidateSHA
				p.BaseSHA = e.CandidateBinding.BaseSHA
				p.TreeSHA = e.CandidateBinding.TreeSHA
				p.ReceiptID = e.CandidateBinding.ReceiptID
				if e.CandidateBinding.MatchesHeadSHA != nil && !*e.CandidateBinding.MatchesHeadSHA {
					p.Status = "stale"
					p.Applicability = "historical_stale_head"
				}
			}
			snap.Proofs = append(snap.Proofs, p)

		case "obligation":
			var reqProofs *[]string
			if rawList, ok := e.Fields["required_proofs"]; ok {
				if parsed := anyToStringSlice(rawList); parsed != nil {
					reqProofs = &parsed
				}
			}
			snap.Knowledge = append(snap.Knowledge, snapshot.KnowledgeItem{
				ID:             e.Key.ID,
				Kind:           "obligation",
				Title:          e.Label,
				Content:        e.Subtitle,
				Provenance:     cockpitFirstNonEmpty(cockpitFieldString(e.Fields, "intent_ref"), cockpitFieldString(e.Fields, "provenance")),
				Status:         cockpitFirstNonEmpty(cockpitFieldString(e.Fields, "status"), e.EpistemicState),
				UpdatedAt:      e.UpdatedAt,
				RequiredProofs: reqProofs,
			})

		case "decision":
			snap.Knowledge = append(snap.Knowledge, snapshot.KnowledgeItem{
				ID:         e.Key.ID,
				Kind:       "decision",
				Title:      e.Label,
				Content:    e.Subtitle,
				Provenance: cockpitFieldString(e.Fields, "session_id"),
				Status:     cockpitFirstNonEmpty(cockpitFieldString(e.Fields, "status"), e.EpistemicState),
				UpdatedAt:  e.UpdatedAt,
			})
		}
	}

	for _, ev := range sc.Events {
		snap.Events = append(snap.Events, snapshot.Event{
			EventID: ev.EventID,
			Seq:     ev.Seq,
			TS:      ev.TS,
			Stream:  ev.Stream,
			Kind:    ev.EventType,
			Actor:   ev.Actor,
			TaskID:  ev.SubjectID,
			Summary: cockpitFirstNonEmpty(cockpitFieldString(ev.Payload, "summary"), ev.EventType),
			Payload: ev.Payload,
		})
	}

	return snap
}

func normalizeSceneProofStatus(e SceneEntity) string {
	ep := strings.ToLower(strings.TrimSpace(e.EpistemicState))
	switch ep {
	case "contradictory", "failed", "revoked":
		return "failed"
	case "stale":
		return "stale"
	case "verified", "passed", "approved":
		return "verified"
	case "pending", "running":
		return "pending"
	}
	st := strings.ToLower(strings.TrimSpace(cockpitFieldString(e.Fields, "status", "result", "verdict")))
	if st != "" {
		return st
	}
	return "unverified"
}

func cockpitFieldString(fields map[string]any, keys ...string) string {
	if fields == nil {
		return ""
	}
	for _, k := range keys {
		if raw, ok := fields[k]; ok {
			if s, ok := raw.(string); ok && strings.TrimSpace(s) != "" {
				return strings.TrimSpace(s)
			}
		}
	}
	return ""
}

func anyToStringSlice(raw any) []string {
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
	default:
		return nil
	}
}

func cockpitFirstNonEmpty(vals ...string) string {
	for _, v := range vals {
		if t := strings.TrimSpace(v); t != "" {
			return t
		}
	}
	return ""
}

func firstSliceItem(vals []string) string {
	if len(vals) == 0 {
		return ""
	}
	return vals[0]
}
