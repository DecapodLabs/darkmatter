package scene

import (
	"testing"
	"time"

	"github.com/DecapodLabs/darkmatter/internal/snapshot"
)

func TestReturnToWorkBriefingRestartDedupUnresolvedObligationAndFalseCompletion139(t *testing.T) {
	sinceSeq := uint64(42)
	headSHA := "9999aaaa11112222333344445555666677778888"
	priorSHA := "1111222233334444555566667777888899990000"

	snap := snapshot.Snapshot{
		SchemaVersion: snapshot.SchemaVersion,
		GeneratedAt:   "2026-12-24T08:00:00Z",
		Source: snapshot.Source{
			Mode:       "local_sqlite",
			Repository: "org/repo-alpha",
			Branch:     "agent/unattended/work",
			HeadSHA:    headSHA[:12],
			HeadCommit: headSHA,
			Freshness:  "live",
			Watermark:  "seq:55",
			ReadOnly:   true,
		},
		Tasks: []snapshot.Task{
			{
				ID:                "task-false-done",
				Title:             "Agent claimed done without canonical receipt",
				Status:            "done",
				VerificationState: "claimed_unverified",
			},
			{
				ID:                "task-real-verified",
				Title:             "Independently qualified task",
				Status:            "done",
				VerificationState: "verified",
			},
			{
				ID:         "task-running",
				Title:      "Ongoing work item",
				Status:     "in_progress",
				LeaseState: "active",
				AssignedTo: "agent-1",
			},
		},
		Proofs: []snapshot.Proof{
			{
				ID:             "prf-green-unqualified",
				Kind:           "proof_event",
				Status:         "unverified",
				RecordedStatus: "passed",
				TargetRef:      "task-false-done",
				Summary:        "Local green check without canonical receipt",
			},
			{
				ID:             "prf-stale",
				Kind:           "task_verification",
				Status:         "verified",
				CandidateSHA:   priorSHA,
				TargetRef:      "task-false-done",
				Summary:        "Stale passing check from prior SHA",
			},
			{
				ID:             "prf-failed",
				Kind:           "proof_event",
				Status:         "failed",
				CandidateSHA:   headSHA,
				TargetRef:      "task-running",
				Summary:        "Integration test failed on current candidate",
			},
			{
				ID:             "prf-current-verified",
				Kind:           "task_verification",
				Status:         "verified",
				CanonicalBound: true,
				CandidateSHA:   headSHA,
				TargetRef:      "task-real-verified",
				ReceiptID:      "rcpt-canon-001",
				Summary:        "Canonical Decapod validation passed at HEAD",
			},
		},
		Knowledge: []snapshot.KnowledgeItem{
			{
				ID:         "OB-real-unresolved",
				Kind:       "obligation",
				Title:      "Verify zero secret leakage across briefing endpoints",
				Status:     "open",
				Provenance: "intent:139",
			},
		},
		ProspectiveDelivery: &snapshot.ProspectiveDeliveryProjection{
			SchemaVersion: snapshot.ProspectiveDeliverySchema,
			Observation:   snapshot.DeliveryObservation{Freshness: "live"},
			PublishedPR: &snapshot.PublishedPR{
				Number:  201,
				Title:   "Published disposable target PR",
				State:   "open",
				HeadRef: "agent/unattended/work",
				BaseRef: "main",
				HeadSHA: headSHA,
				BaseSHA: priorSHA,
			},
		},
	}

	elapsed := int64(2400)
	briefing := BuildReturnToWorkBriefing(BriefingInput{
		RepoID: "org/repo-alpha",
		OrgID:  "org-a",
		Cursor: BriefingCursor{
			SinceSeq:      &sinceSeq,
			SinceRevision: priorSHA,
			BaselineRef:   "baseline:overnight-start",
			WindowID:      "win-restart-01",
		},
		Actor: BriefingActorScope{
			Principal:    "alice",
			OrgID:        "org-a",
			AllowedRepos: []string{"org/repo-alpha"},
			EnforceScope: true,
		},
		Snapshot: &snap,
		WindowState: &ClackWindowState{
			WindowID:      "win-restart-01",
			RepoID:        "org/repo-alpha",
			OrgID:         "org-a",
			Status:        "idle",
			StopReason:    "host_restarted_reconciled",
			HostRestarted: true,
		},
		Notifications: []AmnionNotificationRecord{
			// Duplicate notification emitted before & after restart with identical canonical key
			{
				NotificationID:   "n-1",
				CanonicalKey:     "org/repo-alpha|task-running|prereq|cred-1",
				RepoID:           "org/repo-alpha",
				OrgID:            "org-a",
				TargetActor:      "alice",
				TaskID:           "task-running",
				RevisionSHA:      headSHA,
				Kind:             "typed_external_prerequisite",
				PrerequisiteKind: "external_credentials",
				ScopedTarget:     "disposable-pr-token",
				Title:            "Scoped disposable token required",
				Summary:          "Provide scoped token for disposable target only.",
			},
			{
				NotificationID:   "n-2-dup-after-restart",
				CanonicalKey:     "org/repo-alpha|task-running|prereq|cred-1",
				RepoID:           "org/repo-alpha",
				OrgID:            "org-a",
				TargetActor:      "alice",
				TaskID:           "task-running",
				RevisionSHA:      headSHA,
				Kind:             "typed_external_prerequisite",
				PrerequisiteKind: "external_credentials",
				ScopedTarget:     "disposable-pr-token",
				Title:            "Scoped disposable token required",
				Summary:          "Re-emitted after restart.",
			},
			// Conversation summary MUST be rejected!
			{
				NotificationID:        "n-chat-summary",
				RepoID:                "org/repo-alpha",
				OrgID:                 "org-a",
				TargetActor:           "alice",
				Kind:                  "conversation_summary",
				IsConversationSummary: true,
				Title:                 "Agent chat summary: everything looks good",
				Summary:               "Never trust conversation summaries as briefing truth.",
			},
			// False-completion notification claiming verified without receipt -> demoted to agent_reported_done!
			{
				NotificationID:        "n-fake-qualified",
				RepoID:                "org/repo-alpha",
				OrgID:                 "org-a",
				TargetActor:           "alice",
				TaskID:                "task-false-done",
				RevisionSHA:           headSHA,
				Kind:                  "independently_qualified",
				IndependentlyVerified: false,
				ReceiptID:             "",
				Title:                 "Agent says all checks look green",
				Summary:               "Missing canonical receipt.",
			},
			// Out-of-scope repository notification MUST be dropped BEFORE aggregation/counting!
			{
				NotificationID: "n-foreign-repo",
				RepoID:         "org/secret-repo-beta",
				OrgID:          "org-a",
				TargetActor:    "alice",
				Kind:           "waiting_for_authority",
				Title:          "SECRET FOREIGN REPO DECISION",
				Summary:        "Must never leak to org/repo-alpha scope.",
			},
			// Different actor notification MUST be dropped BEFORE aggregation!
			{
				NotificationID: "n-other-actor",
				RepoID:         "org/repo-alpha",
				OrgID:          "org-a",
				TargetActor:    "bob",
				Kind:           "waiting_for_authority",
				Title:          "BOB ONLY DECISION",
				Summary:        "Must not leak to alice.",
			},
		},
		Resources: []BriefingResourceObservation{
			{
				RepoID:      "org/repo-alpha",
				OrgID:       "org-a",
				TaskID:      "task-real-verified",
				RevisionSHA: headSHA,
				Harness:     "pincher",
				ElapsedMs:   &elapsed,
				CostStatus:  "unknown",
			},
			{
				RepoID:      "org/secret-repo-beta",
				OrgID:       "org-a",
				TaskID:      "task-secret",
				RevisionSHA: headSHA,
				Harness:     "pincher",
				ElapsedMs:   &elapsed,
			},
		},
		Now: time.Date(2026, 12, 24, 9, 0, 0, 0, time.UTC),
	})

	// Core governance invariants
	if briefing.SchemaVersion != ReturnToWorkBriefingSchemaVersion || !briefing.ReadOnly || briefing.GrantsAuthority ||
		briefing.DerivedFromConversationSummary || briefing.MandatoryMorningRitual || briefing.GreenChecksProveCompletion || briefing.SmallChangesClaimedSafe {
		t.Fatalf("core briefing invariants violated: %+v", briefing)
	}
	if !briefing.WindowState.HostRestarted || briefing.ExecutionState != BriefingExecIdle {
		t.Fatalf("expected reconciled restart window idle state, got window=%+v exec=%q", briefing.WindowState, briefing.ExecutionState)
	}

	// Deduplication: 4 in-scope notifications (2 foreign dropped before counting!), 1 conversation summary rejected, 1 duplicate suppressed
	if briefing.Deduplication.RawNotifications != 4 ||
		briefing.Deduplication.ConversationSummariesRejected != 1 ||
		briefing.Deduplication.DuplicatesSuppressed != 1 ||
		briefing.Deduplication.DeduplicatedNotifications != 2 {
		t.Fatalf("unexpected dedup summary (foreign notifications must be filtered before aggregation): %+v", briefing.Deduplication)
	}
	if len(briefing.TypedExternalPrerequisites) != 1 || briefing.TypedExternalPrerequisites[0].DuplicateCount != 2 {
		t.Fatalf("expected 1 deduplicated prerequisite with duplicate_count=2, got %+v", briefing.TypedExternalPrerequisites)
	}

	// Real unresolved obligation preserved
	if len(briefing.UnresolvedObligations) != 1 || briefing.UnresolvedObligations[0].ID != "OB-real-unresolved" {
		t.Fatalf("expected OB-real-unresolved, got %+v", briefing.UnresolvedObligations)
	}

	// False-completion control: agent-reported done, green unqualified check, fake qualified notification, and stale proof NEVER enter independently_qualified!
	for _, q := range briefing.IndependentlyQualified {
		if q.TaskID == "task-false-done" || q.ID == "prf-stale" || q.ID == "prf-green-unqualified" || q.ID == "n-fake-qualified" {
			t.Fatalf("false completion leaked into independently_qualified: %+v", q)
		}
	}
	if len(briefing.AgentReportedDone) < 3 {
		t.Fatalf("expected agent_reported_done to hold task-false-done, prf-green-unqualified, and demoted n-fake-qualified; got %+v", briefing.AgentReportedDone)
	}
	if len(briefing.StaleProof) != 1 || briefing.StaleProof[0].ID != "prf-stale" {
		t.Fatalf("expected stale proof separated, got %+v", briefing.StaleProof)
	}
	if len(briefing.AttemptedFailedChecks) != 1 || briefing.AttemptedFailedChecks[0].ID != "prf-failed" {
		t.Fatalf("expected attempted failed check separated, got %+v", briefing.AttemptedFailedChecks)
	}
	if len(briefing.ChangedMaterialScope) < 1 {
		t.Fatalf("expected HEAD revision drift in changed_material_scope")
	}
	if len(briefing.Published) != 1 || briefing.Published[0].ID != "pr:201" {
		t.Fatalf("expected published PR readback separated, got %+v", briefing.Published)
	}
	if len(briefing.WaitingForAuthority) != 0 {
		t.Fatalf("out-of-scope foreign/other-actor waiting_for_authority leaked: %+v", briefing.WaitingForAuthority)
	}
	if len(briefing.Resources) != 1 || briefing.Resources[0].RepoID != "org/repo-alpha" || briefing.Resources[0].CostUSD != nil {
		t.Fatalf("out-of-scope resource leaked or nil cost turned into zero: %+v", briefing.Resources)
	}
}

func TestReturnToWorkBriefingRevokedPrincipalFailClosedZeroLeak139(t *testing.T) {
	fixScene := FixtureScene()
	fixSnap := snapshot.FixtureSnapshot()
	sup := FixtureSupervisoryEnvelope(fixScene)

	revoked := BuildReturnToWorkBriefing(BriefingInput{
		RepoID:      fixSnap.Source.Repository,
		Scene:       &fixScene,
		Snapshot:    &fixSnap,
		Supervisory: &sup,
		Actor: BriefingActorScope{
			Principal:    "revoked-user",
			OrgID:        "org-a",
			AllowedRepos: []string{fixSnap.Source.Repository},
			Revoked:      true,
			EnforceScope: true,
		},
		Notifications: []AmnionNotificationRecord{
			{
				NotificationID: "n-secret",
				RepoID:         fixSnap.Source.Repository,
				Kind:           "waiting_for_authority",
				Title:          "CONFIDENTIAL DECISION",
			},
		},
	})

	if revoked.AccessState != "revoked" || revoked.Summary.Posture != "revoked" || revoked.ExecutionState != BriefingExecUnknown {
		t.Fatalf("expected revoked posture and unknown execution state, got %+v", revoked)
	}
	if revoked.Repository != "" || revoked.ObservedHeadSHA != "" ||
		len(revoked.WaitingForAuthority) != 0 ||
		len(revoked.TypedExternalPrerequisites) != 0 ||
		len(revoked.UnresolvedObligations) != 0 ||
		len(revoked.AgentReportedDone) != 0 ||
		len(revoked.IndependentlyQualified) != 0 ||
		len(revoked.Published) != 0 ||
		len(revoked.Resources) != 0 ||
		revoked.Deduplication.RawNotifications != 0 {
		t.Fatalf("revoked principal MUST leak zero items, counts, or metadata: %+v", revoked)
	}
	if len(revoked.MissingCoverage) != 1 || revoked.MissingCoverage[0].Code != "principal_revoked_access_denied" {
		t.Fatalf("expected principal_revoked_access_denied coverage disclosure, got %+v", revoked.MissingCoverage)
	}
}
