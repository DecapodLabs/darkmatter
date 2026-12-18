package scene

import (
	"slices"
	"testing"

	"github.com/DecapodLabs/darkmatter/internal/snapshot"
)

func TestFixtureSceneAttachesCockpitOverviewWithFindings(t *testing.T) {
	sc := FixtureScene()
	if sc.CockpitOverview == nil {
		t.Fatal("expected FixtureScene to attach CockpitOverview")
	}
	ov := sc.CockpitOverview
	if ov.SchemaVersion != snapshot.CockpitOverviewSchemaVersion || !ov.ReadOnly {
		t.Fatalf("unexpected cockpit header: %+v", ov)
	}
	if ov.PRReadiness.Verdict == "ready" {
		t.Fatalf("fixture scene with candidate_sha_mismatch and lease_fence_mismatch must never report ready: %+v", ov.PRReadiness)
	}
	if len(ov.PRReadiness.Blockers) < 2 {
		t.Fatalf("expected fixture findings to surface as blockers, got %+v", ov.PRReadiness.Blockers)
	}
	if len(ov.ChangeRollup.ConflictedOwnership) == 0 {
		t.Fatalf("expected lease_fence_mismatch finding to surface in ConflictedOwnership")
	}
}

func TestSceneCockpitGovernanceVerdictsAndConflicts(t *testing.T) {
	const headSHA = "abcdef1234567890abcdef1234567890abcdef12"
	const oldSHA = "0000000000000000000000000000000000000000"
	const baseSHA = "1111111111111111111111111111111111111111"

	baseScene := func(valStatus, candSHA string) Scene {
		return Scene{
			SchemaVersion: SceneSchemaVersion,
			GeneratedAt:   "2026-12-11T06:00:00Z",
			ObservedAt:    "2026-12-11T06:00:00Z",
			Source: ObservationSource{
				Mode:            "local_sqlite",
				RepoScope:       "repo:darkmatter",
				RepositoryName:  "DecapodLabs/darkmatter",
				Branch:          "agent/antigravity-dm-3/cockpit",
				ObservedHeadSHA: headSHA,
				ReadOnly:        true,
				Coverage:        CoverageObserved,
			},
			Entities: []SceneEntity{
				{
					Key:            RecordKey{Kind: "task", RepoScope: "repo:darkmatter", ID: "T-1"},
					Label:          "Deliver Cockpit Overview",
					EpistemicState: "verified",
					TaskCustody: &TaskCustodyDetails{
						PrimaryCustody: "agent-a",
						LeaseLifecycle: "active",
					},
					Fields: map[string]any{"status": "done", "priority": "high"},
				},
			},
			NonDBArtifacts: []NonDBArtifact{
				{
					ArtifactID:     "governance.json",
					RepoScope:      "repo:darkmatter",
					Path:           ".decapod/governance.json",
					Carrier:        "git_tracked_json",
					Authority:      AuthorityArtifactRef,
					Coverage:       CoverageObserved,
					CandidateSHA:   candSHA,
					BaseSHA:        baseSHA,
					TreeSHA:        "tree1234",
					ValidationRefs: []string{"rcpt_01"},
					Summary:        "PR governance journal",
					Metadata: map[string]any{
						"validation_status": valStatus,
						"receipt_id":        "rcpt_01",
					},
				},
			},
		}
	}

	failedOV := BuildCockpitOverview(baseScene("failed", headSHA))
	if failedOV.PRReadiness.Verdict != "failed" || failedOV.PRReadiness.GovernedVerdictSource != "governance.json" || failedOV.PRReadiness.GovernedVerdictRaw != "failed" {
		t.Fatalf("expected failed governance verdict, got %+v", failedOV.PRReadiness)
	}
	if failedOV.PRReadiness.PublicationStatus != "blocked" {
		t.Fatalf("expected blocked publication on failed validation, got %q", failedOV.PRReadiness.PublicationStatus)
	}

	staleOV := BuildCockpitOverview(baseScene("passed", oldSHA))
	if staleOV.PRReadiness.Verdict != "stale" {
		t.Fatalf("expected stale verdict on candidate_sha mismatch, got %+v", staleOV.PRReadiness)
	}
	if staleOV.PRReadiness.RecordedHead.MatchesObservedHead == nil || *staleOV.PRReadiness.RecordedHead.MatchesObservedHead {
		t.Fatalf("expected MatchesObservedHead=false, got %+v", staleOV.PRReadiness.RecordedHead)
	}
	if len(staleOV.ValidationPipeline.StaleChecks) == 0 {
		t.Fatal("expected governance receipt in StaleChecks")
	}

	readyOV := BuildCockpitOverview(baseScene("passed", headSHA))
	if readyOV.PRReadiness.Verdict != "ready" || readyOV.PRReadiness.PublicationStatus != "not_published" {
		t.Fatalf("expected clean ready PR verdict with not_published status, got verdict=%q pub=%q blockers=%+v", readyOV.PRReadiness.Verdict, readyOV.PRReadiness.PublicationStatus, readyOV.PRReadiness.Blockers)
	}
	if readyOV.PRReadiness.RecordedHead.ReceiptID != "rcpt_01" || readyOV.PRReadiness.RecordedHead.BaseSHA != baseSHA {
		t.Fatalf("expected recorded head identity with receipt and base SHA, got %+v", readyOV.PRReadiness.RecordedHead)
	}

	conflictScene := baseScene("passed", headSHA)
	conflictScene.Entities[0].TaskCustody.SecondaryOwners = []TaskOwnerRef{
		{OwnerRowID: "row-1", AgentID: "agent-b", ClaimType: "secondary"},
	}
	conflictScene.Collections = []CollectionCoverage{
		{Table: "events", Coverage: CoverageTruncated, TotalRows: 5000, ReturnedRows: 500, Truncated: true},
	}
	conflictOV := BuildCockpitOverview(conflictScene)
	if len(conflictOV.ChangeRollup.ConflictedOwnership) == 0 {
		t.Fatalf("expected secondary owner conflict to surface, got %+v", conflictOV.ChangeRollup.ConflictedOwnership)
	}
	hasTruncUnknown := slices.ContainsFunc(conflictOV.Unknowns, func(u snapshot.CockpitUnknownDisclosure) bool {
		return u.Code == "collection_truncated:events"
	})
	if !hasTruncUnknown {
		t.Fatalf("expected collection_truncated:events unknown disclosure, got %+v", conflictOV.Unknowns)
	}
}
