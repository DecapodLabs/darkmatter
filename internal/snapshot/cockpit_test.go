package snapshot

import (
	"slices"
	"testing"
)

func TestCockpitOverviewMultiAgentAcceptanceScenarios(t *testing.T) {
	const headSHA = "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"
	const staleSHA = "bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb"
	const baseSHA = "1111111111111111111111111111111111111111"
	missingReq := []string{"prf_missing_readback"}

	snap := Snapshot{
		SchemaVersion: SchemaVersion,
		GeneratedAt:   "2026-12-11T06:00:00Z",
		Source: Source{
			Mode:       "local_sqlite",
			Repository: "DecapodLabs/darkmatter",
			CheckoutID: "chk-cockpit-acceptance",
			Branch:     "agent/agent-vega/t-partial",
			HeadSHA:    headSHA[:12],
			HeadCommit: headSHA,
			FixtureBaseline: &FixtureBaseline{
				Ref:    "refs/heads/main",
				Commit: baseSHA,
			},
			Freshness: "live",
			Watermark: "seq-900",
			ReadOnly:  true,
		},
		Tasks: []Task{
			{
				ID:           "t-planned",
				Title:        "Planned future PR for federation export",
				Status:       "open",
				Priority:     "medium",
				Component:    "federation",
				IntentAnchor: "intent:federation-export",
			},
			{
				ID:                "t-partial",
				Title:             "Partial implementation of streaming delta reader",
				Status:            "in_progress",
				Priority:          "high",
				Owner:             "agent-vega",
				AssignedTo:        "agent-vega",
				Component:         "stream",
				LeaseState:        "active",
				LeaseGeneration:   2,
				VerificationState: "unverified",
				IntentAnchor:      "intent:delta-reader",
			},
			{
				ID:                "t-failed",
				Title:             "Harden CSP header parser",
				Status:            "in_progress",
				Priority:          "high",
				Owner:             "agent-orion",
				AssignedTo:        "agent-orion",
				Component:         "server",
				LeaseState:        "active",
				LeaseGeneration:   3,
				VerificationState: "unverified",
				IntentAnchor:      "intent:csp-hardening",
			},
			{
				ID:                "t-stale",
				Title:             "Reindex spatial topology cache",
				Status:            "done",
				Priority:          "high",
				Owner:             "agent-lyra",
				AssignedTo:        "agent-lyra",
				Component:         "topology",
				LeaseState:        "active",
				LeaseGeneration:   1,
				VerificationState: "verified",
				IntentAnchor:      "intent:topology-cache",
			},
			{
				ID:                "t-published",
				Title:             "Ship read-only health endpoint",
				Status:            "done",
				Priority:          "low",
				Owner:             "agent-atlas",
				AssignedTo:        "agent-atlas",
				Component:         "server",
				LeaseState:        "none",
				VerificationState: "verified",
				IntentAnchor:      "intent:health-endpoint",
			},
			{
				ID:                "t-claimed-only",
				Title:             "Claimed done without proof artifact",
				Status:            "done",
				Priority:          "medium",
				Owner:             "agent-nova",
				AssignedTo:        "agent-nova",
				Component:         "ui",
				LeaseState:        "none",
				VerificationState: "claimed_unverified",
				IntentAnchor:      "intent:ui-polish",
			},
		},
		Agents: []Agent{
			{
				AgentID:          "agent-vega",
				Status:           "active",
				CurrentTaskID:    "t-partial",
				CurrentTaskTitle: "Partial implementation of streaming delta reader",
				WorkspaceBranch:  "agent/agent-vega/t-partial",
				TrustLevel:       "verified",
			},
			{
				AgentID:          "agent-orion",
				Status:           "active",
				CurrentTaskID:    "t-failed",
				CurrentTaskTitle: "Harden CSP header parser",
				WorkspaceBranch:  "agent/agent-orion/t-failed",
				TrustLevel:       "verified",
			},
			{
				AgentID:          "agent-lyra",
				Status:           "active",
				CurrentTaskID:    "t-stale",
				CurrentTaskTitle: "Reindex spatial topology cache",
				WorkspaceBranch:  "agent/agent-lyra/t-stale",
				TrustLevel:       "verified",
			},
			{
				AgentID:          "agent-atlas",
				Status:           "idle",
				CurrentTaskID:    "t-published",
				CurrentTaskTitle: "Ship read-only health endpoint",
				WorkspaceBranch:  "agent/agent-atlas/t-published",
				TrustLevel:       "verified",
			},
			{
				AgentID:          "agent-ghost",
				Status:           "active",
				CurrentTaskID:    "",
				CurrentTaskTitle: "",
				WorkspaceBranch:  "agent/agent-ghost/unrecorded",
				TrustLevel:       "basic",
			},
		},
		Workspaces: []Workspace{
			{
				ID:              "ws-vega",
				Branch:          "agent/agent-vega/t-partial",
				Owner:           "agent-vega",
				Status:          "active",
				TaskID:          "t-partial",
				LeaseGeneration: 2,
			},
			{

				ID:              "ws-rival",
				Branch:          "agent/agent-rival/t-partial",
				Owner:           "agent-rival",
				Status:          "active",
				TaskID:          "t-partial",
				LeaseGeneration: 1,
			},
			{
				ID:              "ws-orion",
				Branch:          "agent/agent-orion/t-failed",
				Owner:           "agent-orion",
				Status:          "active",
				TaskID:          "t-failed",
				LeaseGeneration: 3,
			},
			{
				ID:              "ws-lyra",
				Branch:          "agent/agent-lyra/t-stale",
				Owner:           "agent-lyra",
				Status:          "active",
				TaskID:          "t-stale",
				LeaseGeneration: 1,
			},
			{
				ID:              "ws-atlas",
				Branch:          "agent/agent-atlas/t-published",
				Owner:           "agent-atlas",
				Status:          "retired",
				TaskID:          "t-published",
				LeaseGeneration: 1,
			},
		},
		Proofs: []Proof{
			{
				ID:           "prf-partial-pending",
				Kind:         "claim",
				Status:       "pending",
				CandidateSHA: headSHA,
				TargetRef:    "t-partial",
				Summary:      "Streaming delta reader soak test pending",
			},
			{
				ID:           "prf-failed-csp",
				Kind:         "task_verification",
				Status:       "failed",
				CandidateSHA: headSHA,
				TargetRef:    "t-failed",
				Summary:      "CSP header parser rejected valid self directive",
			},
			{
				ID:           "prf-stale-topo",
				Kind:         "task_verification",
				Status:       "verified",
				CandidateSHA: staleSHA,
				TargetRef:    "t-stale",
				Summary:      "Topology cache verified against older commit",
			},
			{
				ID:           "prf-published-health",
				Kind:         "task_verification",
				Status:       "verified",
				CandidateSHA: headSHA,
				TargetRef:    "t-published",
				Summary:      "Health endpoint verified on current head",
			},
		},
		Knowledge: []KnowledgeItem{
			{
				ID:             "obl-csp",
				Kind:           "obligation",
				Title:          "CSP must never allow unsafe-inline",
				Status:         "open",
				Provenance:     "intent:csp-hardening",
				RequiredProofs: &missingReq,
			},
			{
				ID:         "dec-stream",
				Kind:       "decision",
				Title:      "Approve bounded SSE watermark format",
				Status:     "pending",
				Provenance: "session:review-1",
			},
		},
		Events: []Event{
			{
				EventID: "ev-pub-1",
				Seq:     900,
				TS:      "2026-12-11T05:55:00Z",
				Stream:  "governance",
				Kind:    "pr.published",
				Tier:    "milestone",
				Actor:   "agent-atlas",
				TaskID:  "t-published",
				Summary: "Published PR #101 for read-only health endpoint",
				Payload: map[string]any{"branch": "agent/agent-atlas/t-published", "commit_sha": headSHA},
			},
		},
	}

	snap.RecomputeSummary(len(snap.Events))
	ov := snap.CockpitOverview
	if ov == nil {
		t.Fatal("expected CockpitOverview to be populated")
	}
	if ov.SchemaVersion != CockpitOverviewSchemaVersion || !ov.ReadOnly {
		t.Fatalf("unexpected cockpit header: schema=%q read_only=%v", ov.SchemaVersion, ov.ReadOnly)
	}

	if len(ov.Objectives.Obligations) != 1 || len(ov.Objectives.Obligations[0].MissingProofs) != 1 || ov.Objectives.Obligations[0].MissingProofs[0] != "prf_missing_readback" {
		t.Fatalf("expected missing required proof on obl-csp, got %+v", ov.Objectives.Obligations)
	}
	if len(ov.Objectives.Decisions) != 1 || !ov.Objectives.Decisions[0].RequiresHumanAction {
		t.Fatalf("expected pending decision requiring human action, got %+v", ov.Objectives.Decisions)
	}

	ghostIdx := slices.IndexFunc(ov.Agents.Deliveries, func(d CockpitAgentDelivery) bool { return d.AgentID == "agent-ghost" })
	if ghostIdx < 0 {
		t.Fatal("expected agent-ghost delivery row")
	}
	ghost := ov.Agents.Deliveries[ghostIdx]
	if ghost.RecordedObjectiveState != "unknown" || ghost.CurrentObjective != "unknown" {
		t.Fatalf("expected explicit unknown objective for agent-ghost, got state=%q objective=%q", ghost.RecordedObjectiveState, ghost.CurrentObjective)
	}
	if ov.Summary.UnknownObjectiveAgents != 1 {
		t.Fatalf("expected 1 unknown objective agent, got %d", ov.Summary.UnknownObjectiveAgents)
	}

	if len(ov.ChangeRollup.ConflictedOwnership) < 2 {
		t.Fatalf("expected task and custody_fence conflicts for t-partial, got %+v", ov.ChangeRollup.ConflictedOwnership)
	}
	if ov.ChangeRollup.DiffSummary.Availability != "partial" || ov.ChangeRollup.DiffSummary.FilesChangedCount != nil {
		t.Fatalf("expected partial diff summary with nil FilesChangedCount (never fabricated 0), got %+v", ov.ChangeRollup.DiffSummary)
	}

	if len(ov.ValidationPipeline.StaleChecks) != 1 || ov.ValidationPipeline.StaleChecks[0].CheckID != "prf-stale-topo" {
		t.Fatalf("expected prf-stale-topo in StaleChecks due to head SHA mismatch, got %+v", ov.ValidationPipeline.StaleChecks)
	}
	if len(ov.ValidationPipeline.MissingChecks) < 2 {
		t.Fatalf("expected at least 2 missing checks (obligation required proof + claimed_unverified done task), got %+v", ov.ValidationPipeline.MissingChecks)
	}
	if ov.ValidationPipeline.EvidenceFreshness.OverallState != "failed" {
		t.Fatalf("expected validation overall_state=failed, got %q", ov.ValidationPipeline.EvidenceFreshness.OverallState)
	}

	findCand := func(taskID string) CockpitPRCandidate {
		t.Helper()
		idx := slices.IndexFunc(ov.PRReadiness.Candidates, func(c CockpitPRCandidate) bool { return c.TaskID == taskID })
		if idx < 0 {
			t.Fatalf("missing PR candidate for task %q", taskID)
		}
		return ov.PRReadiness.Candidates[idx]
	}

	if c := findCand("t-planned"); c.DeliveryState != "planned" || c.Verdict != "blocked" {
		t.Fatalf("expected planned future PR to be delivery_state=planned verdict=blocked, got %+v", c)
	}
	if c := findCand("t-partial"); c.DeliveryState != "partial" || c.Verdict != "blocked" || len(c.Blockers) == 0 {
		t.Fatalf("expected partial implementation with ownership conflict to be partial/blocked, got %+v", c)
	}
	if c := findCand("t-failed"); c.DeliveryState != "validation_failed" || c.Verdict != "failed" || c.PublicationStatus != "blocked" {
		t.Fatalf("expected failed validation candidate to be validation_failed/failed/blocked, got %+v", c)
	}
	if c := findCand("t-stale"); c.DeliveryState != "stale_check" || c.Verdict != "stale" || c.StaleCheckCount != 1 {
		t.Fatalf("expected stale check candidate to be stale_check/stale, got %+v", c)
	}
	if c := findCand("t-published"); c.DeliveryState != "published" || c.Verdict != "published" || c.PublicationStatus != "published" {
		t.Fatalf("expected completed published PR to be published/published/published, got %+v", c)
	}
	if ov.PRReadiness.Verdict != "failed" || ov.PRReadiness.PublicationStatus != "blocked" {
		t.Fatalf("expected repo PR readiness verdict=failed publication_status=blocked, got verdict=%q pub=%q", ov.PRReadiness.Verdict, ov.PRReadiness.PublicationStatus)
	}
}

func TestCockpitOverviewCleanVerifiedReadyPR(t *testing.T) {
	const headSHA = "cccccccccccccccccccccccccccccccccccccccc"
	snap := Snapshot{
		SchemaVersion: SchemaVersion,
		GeneratedAt:   "2026-12-11T06:00:00Z",
		Source: Source{
			Mode:       "local_sqlite",
			Repository: "DecapodLabs/darkmatter",
			Branch:     "agent/agent-vega/t-ready",
			HeadSHA:    headSHA[:12],
			HeadCommit: headSHA,
			Freshness:  "live",
			Watermark:  "seq-42",
			ReadOnly:   true,
		},
		Tasks: []Task{
			{
				ID:                "t-ready",
				Title:             "Clean verified cockpit feature",
				Status:            "done",
				Priority:          "high",
				Owner:             "agent-vega",
				AssignedTo:        "agent-vega",
				LeaseState:        "active",
				LeaseGeneration:   1,
				VerificationState: "verified",
			},
		},
		Agents: []Agent{
			{
				AgentID:          "agent-vega",
				Status:           "active",
				CurrentTaskID:    "t-ready",
				CurrentTaskTitle: "Clean verified cockpit feature",
				WorkspaceBranch:  "agent/agent-vega/t-ready",
			},
		},
		Workspaces: []Workspace{
			{
				ID:              "ws-ready",
				Branch:          "agent/agent-vega/t-ready",
				Owner:           "agent-vega",
				Status:          "active",
				TaskID:          "t-ready",
				LeaseGeneration: 1,
			},
		},
		Proofs: []Proof{
			{
				ID:           "prf-ready",
				Kind:         "task_verification",
				Status:       "verified",
				CandidateSHA: headSHA,
				TargetRef:    "t-ready",
				Summary:      "All Go and Node tests passed on current head",
			},
		},
	}

	snap.RecomputeSummary(0)
	ov := snap.CockpitOverview
	if ov.PRReadiness.Verdict != "ready" {
		t.Fatalf("expected clean verified PR verdict=ready, got %q (blockers=%+v)", ov.PRReadiness.Verdict, ov.PRReadiness.Blockers)
	}
	if ov.PRReadiness.PublicationStatus != "not_published" {
		t.Fatalf("expected publication_status=not_published without publication event, got %q", ov.PRReadiness.PublicationStatus)
	}
	if len(ov.PRReadiness.Blockers) != 0 {
		t.Fatalf("expected 0 readiness blockers, got %+v", ov.PRReadiness.Blockers)
	}
	if ov.Summary.PRReadyCount != 1 || ov.Summary.PRPublishedCount != 0 {
		t.Fatalf("unexpected PR summary counts: %+v", ov.Summary)
	}
}

func TestCockpitOverviewStaleOrDisconnectedNeverReady(t *testing.T) {
	const headSHA = "dddddddddddddddddddddddddddddddddddddddd"
	snap := Snapshot{
		SchemaVersion: SchemaVersion,
		GeneratedAt:   "2026-12-11T06:00:00Z",
		Source: Source{
			Mode:       "local_sqlite",
			Repository: "DecapodLabs/darkmatter",
			HeadSHA:    headSHA[:12],
			HeadCommit: headSHA,
			Freshness:  "stale",
			Watermark:  "seq-10",
			ReadOnly:   true,
		},
		Tasks: []Task{
			{ID: "t-1", Title: "Verified task", Status: "done", VerificationState: "verified"},
		},
		Proofs: []Proof{
			{ID: "p-1", Kind: "task_verification", Status: "verified", CandidateSHA: headSHA, TargetRef: "t-1"},
		},
	}
	snap.RecomputeSummary(0)
	if snap.CockpitOverview.PRReadiness.Verdict == "ready" {
		t.Fatalf("stale observation must never report ready verdict: %+v", snap.CockpitOverview.PRReadiness)
	}
	if len(snap.CockpitOverview.PRReadiness.Blockers) == 0 {
		t.Fatal("expected incomplete_observation blocker when freshness=stale")
	}

	disc := DisconnectedSnapshot("DecapodLabs/darkmatter", "")
	if disc.CockpitOverview == nil || disc.CockpitOverview.PRReadiness.Verdict == "ready" {
		t.Fatalf("disconnected snapshot must never report ready verdict: %+v", disc.CockpitOverview)
	}
}

func TestFixtureSnapshotAttachesCockpitOverview(t *testing.T) {
	fix := FixtureSnapshot()
	if fix.CockpitOverview == nil {
		t.Fatal("expected FixtureSnapshot to attach CockpitOverview")
	}
	if fix.CockpitOverview.SchemaVersion != CockpitOverviewSchemaVersion {
		t.Fatalf("unexpected schema version: %q", fix.CockpitOverview.SchemaVersion)
	}
	if len(fix.CockpitOverview.Objectives.Requests) == 0 || len(fix.CockpitOverview.Agents.Deliveries) == 0 {
		t.Fatalf("expected populated fixture panels: %+v", fix.CockpitOverview.Summary)
	}

	if fix.CockpitOverview.Summary.UnknownObjectiveAgents < 1 {
		t.Fatalf("expected agent-atlas to be flagged as unknown objective in fixture, got %+v", fix.CockpitOverview.Agents.Deliveries)
	}
}
