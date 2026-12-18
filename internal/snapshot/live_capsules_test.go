package snapshot

import (
	"fmt"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/DecapodLabs/darkmatter/internal/localgit"
)

func TestBuildLiveEvolutionCapsulesMultiFileSemanticGroupingAndDrift(t *testing.T) {
	headSHA := strings.Repeat("a", 40)
	oldSHA := strings.Repeat("b", 40)
	baseSHA := strings.Repeat("c", 40)
	baseTree := strings.Repeat("d", 40)

	snap := Snapshot{
		GeneratedAt: "2026-12-11T06:30:00Z",
		Source: Source{
			Repository: "DecapodLabs/darkmatter",
			CheckoutID: "wt-live",
			Branch:     "agent/dm4/live-delivery",
			HeadSHA:    headSHA,
			Watermark:  "99",
			Freshness:  "live",
		},
		Tasks: []Task{
			{ID: "task-store-1", Title: "Implement retention policy", IntentAnchor: "intent:retention", Component: "internal/store", Status: "done"},
			{ID: "task-store-2", Title: "Add retention audit metrics", IntentAnchor: "intent:retention", Component: "internal/store", Status: "in_progress"},
			{ID: "task-api-1", Title: "Expose read-only evolution-capsules API contract", IntentAnchor: "intent:api", Component: "internal/server", Status: "done"},
			{ID: "task-shared-1", Title: "Shared server boundary review for internal/server/handler.go", IntentAnchor: "intent:safety", Component: "internal/auth", Status: "open"},
		},
		Knowledge: []KnowledgeItem{
			{ID: "intent:retention", Kind: "intent", Title: "Enforce bounded record retention", Content: "Prevent unbounded history growth while preserving audit proofs."},
			{ID: "intent:api", Kind: "intent", Title: "Read-only Evolution Capsules API", Content: "Serve pinned baseline vs live workspace capsules over GET/HEAD."},
			{ID: "intent:safety", Kind: "intent", Title: "Read-only safety boundary", Content: "Ensure zero repository mutations and strict verb enforcement."},
			{ID: "ob:retention-test", Kind: "obligation", Provenance: "intent:retention", Title: "Verify retention under race detector", Status: "unmet"},
		},
		Proofs: []Proof{
			{ID: "proof-old-store", Kind: "task_verification", TargetRef: "task-store-1", Status: "verified", CandidateSHA: oldSHA, Summary: "Old candidate test run"},
			{ID: "proof-head-api", Kind: "task_verification", TargetRef: "task-api-1", Status: "verified", CandidateSHA: headSHA, Summary: "HEAD API verification"},
		},
		Events: []Event{
			{EventID: "ev-1", Seq: 1, TaskID: "task-store-1", Summary: "Updated store retention"},
			{EventID: "ev-orphan", Seq: 2, Summary: "Unbound workspace notice"},
		},
	}

	changes := make([]localgit.WorkspaceFileChange, 0, 26)
	for i := range 12 {
		changes = append(changes, localgit.WorkspaceFileChange{
			Path:            fmt.Sprintf("internal/store/part_%02d.go", i),
			ChangeKind:      "modified",
			States:          []string{"committed_ahead"},
			InCommittedDiff: true,
			Additions:       10,
			Component:       "internal/store",
		})
	}
	changes = append(changes, localgit.WorkspaceFileChange{
		Path:      "internal/server/handler.go",
		ChangeKind: "modified",
		States:    []string{"committed_ahead", "unstaged"},
		InCommittedDiff: true,
		Unstaged:  true,
		Additions: 25,
		Component: "internal/server",
	})
	for i := range 8 {
		changes = append(changes, localgit.WorkspaceFileChange{
			Path:            fmt.Sprintf("internal/server/route_%02d.go", i),
			ChangeKind:      "added",
			States:          []string{"staged"},
			Staged:          true,
			Additions:       15,
			Component:       "internal/server",
		})
	}
	changes = append(changes, localgit.WorkspaceFileChange{
		Path:            "internal/server/handler_test.go",
		ChangeKind:      "added",
		States:          []string{"staged"},
		Staged:          true,
		Additions:       40,
		Component:       "internal/server",
	})
	for i := range 2 {
		changes = append(changes, localgit.WorkspaceFileChange{
			Path:      fmt.Sprintf("internal/auth/guard_%02d.go", i),
			ChangeKind: "modified",
			States:    []string{"committed_ahead"},
			InCommittedDiff: true,
			Component: "internal/auth",
		})
	}

	changes = append(changes,
		localgit.WorkspaceFileChange{
			Path:       "docs/unlinked_notes.md",
			ChangeKind: "untracked",
			States:     []string{"untracked"},
			Untracked:  true,
			Additions:  5,
			Component:  "docs",
		},
		localgit.WorkspaceFileChange{
			Path:       "misc/stray.txt",
			ChangeKind: "untracked",
			States:     []string{"untracked"},
			Untracked:  true,
			Additions:  2,
			Component:  "misc",
		},
	)

	obs := localgit.LiveObservation{
		Baseline: localgit.PinnedBaseline{
			Role:                  localgit.BaselineRoleRemoteTracking,
			Ref:                   "refs/remotes/origin/main",
			DisplayRef:            "origin/main",
			CommitSHA:             baseSHA,
			TreeSHA:               baseTree,
			RefSeparationDistinct: true,
		},
		Workspace: localgit.LiveWorkspaceState{
			WorktreeID:         "wt-live",
			IsLinkedWorktree:   true,
			Branch:             "agent/dm4/live-delivery",
			HeadSHA:            headSHA,
			HeadTreeSHA:        strings.Repeat("e", 40),
			Dirty:              true,
			CommitsAhead:       2,
			CommittedDiffCount: 15,
			StagedCount:        9,
			UnstagedCount:      1,
			UntrackedCount:     2,
			WorkspaceDigest:    "sha256:live-dirty-1",
			Changes:            changes,
		},
		ObservationConsistency: localgit.ConsistencyConsistent,
		Freshness:              localgit.FreshnessLive,
		ObservedAt:             "2026-12-11T06:30:01Z",
	}

	proj := BuildLiveEvolutionCapsules(snap, obs)
	if proj.SchemaVersion != LiveEvolutionCapsuleSchema || !proj.ReadOnly {
		t.Fatalf("unexpected header: schema=%s read_only=%v", proj.SchemaVersion, proj.ReadOnly)
	}
	if proj.GroupingPolicy.Version != LiveCapsuleGroupingVersion || !proj.GroupingPolicy.Auditable || proj.GroupingPolicy.CompletenessClaimed {
		t.Fatalf("unexpected grouping policy: %+v", proj.GroupingPolicy)
	}
	if len(proj.Capsules) != 3 {
		t.Fatalf("expected 3 coherent capsules for 26 changed files, got %d", len(proj.Capsules))
	}
	if len(proj.UnclassifiedChanges) != 2 || !proj.Coverage.HasUnclassifiedChanges || proj.Coverage.CompletenessVerified || proj.Coverage.ClassifiedFiles != 24 || proj.Coverage.TotalLiveFiles != 26 {
		t.Fatalf("unexpected coverage/unclassified: cov=%+v unclassified=%+v", proj.Coverage, proj.UnclassifiedChanges)
	}
	if !proj.ProspectiveDelivery.DriftDetected {
		t.Fatal("expected prospective delivery drift when workspace is dirty and unclassified changes exist")
	}
	for _, reason := range []string{"uncommitted_workspace_changes", "unclassified_live_changes", "stale_validation_for_live_head", "baseline_refs_diverged"} {
		if !slices.Contains(proj.ProspectiveDelivery.DriftReasons, reason) {
			t.Errorf("expected drift reason %q in %v", reason, proj.ProspectiveDelivery.DriftReasons)
		}
	}

	if proj.ProspectiveDelivery.VerifiedChecks != 0 || proj.ProspectiveDelivery.StaleChecks != 2 {
		t.Fatalf("dirty workspace must invalidate verified proofs: verified=%d stale=%d", proj.ProspectiveDelivery.VerifiedChecks, proj.ProspectiveDelivery.StaleChecks)
	}

	byIntent := map[string]LiveEvolutionCapsule{}
	for _, c := range proj.Capsules {
		byIntent[c.IntentAnchor] = c
	}

	retCap := byIntent["intent:retention"]
	if len(retCap.Anchors) != 12 || retCap.BaselineCommitSHA != baseSHA || retCap.BaselineTreeSHA != baseTree || !retCap.ClaimedByAgent {
		t.Fatalf("unexpected retention capsule: %+v", retCap)
	}
	if len(retCap.Evidence.Verified) != 0 || len(retCap.Evidence.StaleOrMismatched) != 1 {
		t.Fatalf("expected old proof to be stale/mismatched: %+v", retCap.Evidence)
	}
	hasOmittedTestRisk := false
	hasUnmetObRisk := false
	for _, r := range retCap.RemainingRisks {
		if strings.Contains(r, "omitted regression risk") {
			hasOmittedTestRisk = true
		}
		if strings.Contains(r, "unmet obligation ob:retention-test") {
			hasUnmetObRisk = true
		}
	}
	if !hasOmittedTestRisk || !hasUnmetObRisk {
		t.Fatalf("expected omitted regression risk and unmet obligation risk in %v", retCap.RemainingRisks)
	}

	apiCap := byIntent["intent:api"]
	safetyCap := byIntent["intent:safety"]
	apiHasHandler := slices.ContainsFunc(apiCap.Anchors, func(a CapsuleFileAnchor) bool { return a.Path == "internal/server/handler.go" })
	safetyHasHandler := slices.ContainsFunc(safetyCap.Anchors, func(a CapsuleFileAnchor) bool { return a.Path == "internal/server/handler.go" })
	if !apiHasHandler || !safetyHasHandler {
		t.Fatalf("expected internal/server/handler.go to contribute to both api and safety capsules: api=%v safety=%v", apiHasHandler, safetyHasHandler)
	}
	if apiCap.State != "stale_due_to_live_edits" || apiCap.Confidence != "stale_invalidated" {
		t.Fatalf("expected dirty workspace to mark api capsule stale_due_to_live_edits/stale_invalidated, got %s/%s", apiCap.State, apiCap.Confidence)
	}

	slices.Reverse(snap.Tasks)
	slices.Reverse(snap.Knowledge)
	slices.Reverse(snap.Proofs)
	slices.Reverse(snap.Events)
	snap.Capsules = nil
	reordered := BuildLiveEvolutionCapsules(snap, obs)
	if !reflect.DeepEqual(reordered, proj) {
		t.Fatal("reordering snapshot records changed LiveEvolutionCapsuleProjection")
	}

	cleanObs := obs
	cleanObs.Workspace.Dirty = false
	cleanObs.Workspace.StagedCount = 0
	cleanObs.Workspace.UnstagedCount = 0
	cleanObs.Workspace.UntrackedCount = 0
	cleanObs.Workspace.Changes = []localgit.WorkspaceFileChange{
		{Path: "internal/server/handler.go", ChangeKind: "modified", States: []string{"committed_ahead"}, InCommittedDiff: true, Component: "internal/server"},
		{Path: "internal/server/handler_test.go", ChangeKind: "added", States: []string{"committed_ahead"}, InCommittedDiff: true, Component: "internal/server"},
	}
	cleanProj := BuildLiveEvolutionCapsules(snap, cleanObs)
	for _, c := range cleanProj.Capsules {
		if c.IntentAnchor == "intent:api" {
			if c.State != "verified_on_head" || c.Confidence != "verified_clean_head" || len(c.Evidence.Verified) != 1 {
				t.Fatalf("expected clean matching HEAD proof to verify api capsule, got state=%s conf=%s ev=%+v", c.State, c.Confidence, c.Evidence)
			}
		}
	}
}

func TestBuildDegradedLiveEvolutionCapsules(t *testing.T) {
	snap := FixtureSnapshot()
	proj := BuildDegradedLiveEvolutionCapsules(snap, "local git unavailable in fixture mode")
	if proj.SchemaVersion != LiveEvolutionCapsuleSchema || proj.ObservationConsistency != localgit.ConsistencyDegraded {
		t.Fatalf("unexpected degraded projection: schema=%s cons=%s", proj.SchemaVersion, proj.ObservationConsistency)
	}
	if proj.Freshness != "fixture" || !proj.ProspectiveDelivery.DriftDetected {
		t.Fatalf("expected fixture freshness and degraded drift signal, got fresh=%s drift=%v", proj.Freshness, proj.ProspectiveDelivery.DriftDetected)
	}
}
