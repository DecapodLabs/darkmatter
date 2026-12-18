package snapshot

import (
	"reflect"
	"slices"
	"strings"
	"testing"
)

func boolPtr(v bool) *bool { return &v }

func findCapsuleByIntent(t *testing.T, proj *EvolutionCapsuleProjection, intent string) EvolutionCapsule {
	t.Helper()
	for _, item := range proj.Items {
		if item.IntentAnchor == intent {
			return item
		}
	}
	t.Fatalf("capsule with intent %q not found in %+v", intent, proj.Items)
	return EvolutionCapsule{}
}

func findCapsuleByTask(t *testing.T, proj *EvolutionCapsuleProjection, taskID string) EvolutionCapsule {
	t.Helper()
	for _, item := range proj.Items {
		if slices.Contains(item.TaskIDs, taskID) {
			return item
		}
	}
	t.Fatalf("capsule containing task %q not found in %+v", taskID, proj.Items)
	return EvolutionCapsule{}
}

func assertValidContract(t *testing.T, c *EvolutionCapsuleContract) {
	t.Helper()
	if c == nil {
		t.Fatal("expected non-nil EvolutionCapsuleContract")
	}
	if errs := ValidateCapsuleLabelTraces(*c); len(errs) > 0 {
		t.Fatalf("capsule %s failed label trace validation: %s", c.CapsuleID, strings.Join(errs, "; "))
	}
}

func TestCapsuleContract_OverlappingOutcomesOneToManyAndManyToOne(t *testing.T) {
	const (
		baseCommit = "1111111111111111111111111111111111111111"
		baseTree   = "2222222222222222222222222222222222222222"
		headCommit = "3333333333333333333333333333333333333333"
	)
	snap := Snapshot{
		GeneratedAt: "2026-12-11T05:00:00Z",
		Source: Source{
			Mode:       "local_sqlite",
			Repository: "DecapodLabs/darkmatter",
			CheckoutID: "checkout:main",
			Branch:     "agent/dm-15/overlap",
			HeadCommit: headCommit,
			Watermark:  "wm-100",
			Freshness:  "live",
			ReadOnly:   true,
		},
		Tasks: []Task{
			{
				ID:           "task-auth-1",
				Title:        "Enforce loopback read-only guard",
				IntentAnchor: "intent:auth-hardening",
				Component:    "internal/server",
				Status:       "in_progress",
				AssignedTo:   "agent-alpha",
				LeaseState:   "active",
				Tags:         []string{"category:safety", "contract:http.readonly.v1"},
			},
			{
				ID:           "task-audit-1",
				Title:        "Record structured request audit logs",
				IntentAnchor: "intent:audit-logging",
				Component:    "internal/server",
				Status:       "in_progress",
				AssignedTo:   "agent-beta",
				LeaseState:   "active",
				Tags:         []string{"category:behavior", "contract:audit.log.v1"},
			},
		},
		Knowledge: []KnowledgeItem{
			{ID: "intent:auth-hardening", Kind: "intent", Title: "Harden read-only HTTP guard"},
			{ID: "intent:audit-logging", Kind: "intent", Title: "Add read-only request audit logging"},
		},
		Agents: []Agent{
			{AgentID: "agent-alpha", Status: "active", CurrentTaskID: "task-auth-1", CurrentTaskTitle: "Enforce loopback read-only guard"},
			{AgentID: "agent-beta", Status: "active", CurrentTaskID: "task-audit-1", CurrentTaskTitle: "Record structured request audit logs"},
		},
	}
	opts := CapsuleBuildOptions{
		Baseline: &CapsuleBaseline{Ref: "origin/main", Commit: baseCommit, TreeSHA: baseTree, SourceRef: "git:origin/main"},
		WorkspaceSnapshot: &ObservedWorkspaceSnapshot{
			WorktreeDirty: boolPtr(true),
			StagedFiles:   []string{"internal/auth/guard.go"},
			UnstagedFiles: []string{"internal/server/server.go", "internal/audit/log.go"},
		},
		FileAnchors: []CapsuleSourceAnchor{
			{Path: "internal/auth/guard.go", Component: "internal/auth", Status: "present", TaskIDs: []string{"task-auth-1"}, SourceRef: "git:diff:guard"},
			{Path: "internal/server/server.go", Component: "internal/server", Status: "present", TaskIDs: []string{"task-auth-1", "task-audit-1"}, SourceRef: "git:diff:server"},
			{Path: "internal/audit/log.go", Component: "internal/audit", Status: "present", TaskIDs: []string{"task-audit-1"}, SourceRef: "git:diff:audit"},
		},
	}

	snap.BuildEvolutionCapsulesWithOptions(opts)
	first := snap.Capsules
	if first.ContractVersion != EvolutionCapsuleContractSchema {
		t.Fatalf("contract_version=%q, want %q", first.ContractVersion, EvolutionCapsuleContractSchema)
	}
	if len(first.Items) != 2 {
		t.Fatalf("expected 2 capsules, got %d", len(first.Items))
	}

	authCap := findCapsuleByIntent(t, first, "intent:auth-hardening")
	auditCap := findCapsuleByIntent(t, first, "intent:audit-logging")
	assertValidContract(t, authCap.Contract)
	assertValidContract(t, auditCap.Contract)

	if len(authCap.Contract.FileLinks) != 2 {
		t.Fatalf("expected 2 file_links on auth capsule, got %+v", authCap.Contract.FileLinks)
	}

	var sharedLink *CapsuleFileLink
	for i := range authCap.Contract.FileLinks {
		if authCap.Contract.FileLinks[i].Path == "internal/server/server.go" {
			sharedLink = &authCap.Contract.FileLinks[i]
		}
	}
	if sharedLink == nil || !sharedLink.SharedAcrossOutcomes || len(sharedLink.OutcomeIDs) != 2 ||
		!slices.Contains(sharedLink.OutcomeIDs, authCap.ID) || !slices.Contains(sharedLink.OutcomeIDs, auditCap.ID) {
		t.Fatalf("expected shared one-to-many file link across both outcomes, got %+v", sharedLink)
	}

	if len(authCap.Contract.OverlappingOutcomes) != 1 || authCap.Contract.OverlappingOutcomes[0].CapsuleID != auditCap.ID {
		t.Fatalf("expected auth capsule to overlap with audit capsule, got %+v", authCap.Contract.OverlappingOutcomes)
	}
	ov := authCap.Contract.OverlappingOutcomes[0]
	if !slices.Contains(ov.OverlapKinds, "shared_file") || !slices.Contains(ov.OverlapKinds, "shared_component") ||
		!slices.Equal(ov.SharedFiles, []string{"internal/server/server.go"}) {
		t.Fatalf("unexpected overlap details: %+v", ov)
	}
	if authCap.Contract.OutcomeCategory != "safety" || auditCap.Contract.OutcomeCategory != "behavior" {
		t.Fatalf("unexpected categories: auth=%q audit=%q", authCap.Contract.OutcomeCategory, auditCap.Contract.OutcomeCategory)
	}

	slices.Reverse(snap.Tasks)
	slices.Reverse(snap.Knowledge)
	slices.Reverse(snap.Agents)
	slices.Reverse(opts.FileAnchors)
	snap.BuildEvolutionCapsulesWithOptions(opts)
	if !reflect.DeepEqual(snap.Capsules, first) {
		t.Fatal("reversing input order altered EvolutionCapsuleContract output")
	}
}

func TestCapsuleContract_AgentReworkPreservesStableCapsuleID(t *testing.T) {
	const (
		baseCommit = "aaaa1111aaaa1111aaaa1111aaaa1111aaaa1111"
		baseTree   = "bbbb2222bbbb2222bbbb2222bbbb2222bbbb2222"
	)

	r1 := Snapshot{
		GeneratedAt: "2026-12-11T05:00:00Z",
		Source: Source{
			Repository: "DecapodLabs/darkmatter",
			HeadCommit: "1000000000000000000000000000000000000001",
			Watermark:  "wm-1",
			Freshness:  "live",
		},
		Tasks: []Task{
			{ID: "task-r1", Title: "Draft retention policy", IntentAnchor: "intent:retention", Status: "in_progress", AssignedTo: "agent-1", LeaseState: "active"},
			{ID: "task-solo", Title: "Fix parser edge case", Status: "in_progress", AssignedTo: "agent-2", LeaseState: "active"},
		},
		Knowledge: []KnowledgeItem{
			{ID: "intent:retention", Kind: "intent", Title: "Retain recent records"},
		},
		Events: []Event{
			{EventID: "ev-1", Seq: 1, TaskID: "task-r1", Kind: "edit"},
		},
	}
	baseOpts := CapsuleBuildOptions{
		Baseline: &CapsuleBaseline{Ref: "origin/main", Commit: baseCommit, TreeSHA: baseTree},
	}
	r1.BuildEvolutionCapsulesWithOptions(baseOpts)
	ret1 := findCapsuleByIntent(t, r1.Capsules, "intent:retention")
	solo1 := findCapsuleByTask(t, r1.Capsules, "task-solo")
	assertValidContract(t, ret1.Contract)
	assertValidContract(t, solo1.Contract)
	if ret1.Contract.LifecycleState != CapsuleStateObserved || ret1.Contract.Lineage.ReworkCount != 0 {
		t.Fatalf("unexpected initial state: %+v", ret1.Contract)
	}

	r2 := Snapshot{
		GeneratedAt: "2026-12-11T05:10:00Z",
		Source: Source{
			Repository: "DecapodLabs/darkmatter",
			HeadCommit: "2000000000000000000000000000000000000002",
			Watermark:  "wm-2",
			Freshness:  "live",
		},
		Tasks: []Task{
			{ID: "task-r1", Title: "Refine retention policy after review", IntentAnchor: "intent:retention", Status: "done", AssignedTo: "agent-1", LeaseState: "active"},
			{ID: "task-r2", Title: "Add retention unit tests", IntentAnchor: "intent:retention", Status: "in_progress", AssignedTo: "agent-3", LeaseState: "active"},
			{ID: "task-solo", Title: "Fix parser edge case (reworked)", IntentAnchor: "intent:parser-fix", Status: "done", AssignedTo: "agent-2", LeaseState: "active"},
		},
		Knowledge: []KnowledgeItem{
			{ID: "intent:retention", Kind: "intent", Title: "Retain recent records"},
			{ID: "intent:parser-fix", Kind: "intent", Title: "Parser edge case fix"},
		},
		Events: []Event{
			{EventID: "ev-1", Seq: 1, TaskID: "task-r1", Kind: "edit"},
			{EventID: "ev-2", Seq: 2, TaskID: "task-r2", Kind: "rework"},
		},
	}
	r2Opts := baseOpts
	r2Opts.Previous = r1.Capsules
	r2.BuildEvolutionCapsulesWithOptions(r2Opts)
	ret2 := findCapsuleByIntent(t, r2.Capsules, "intent:retention")
	solo2 := findCapsuleByTask(t, r2.Capsules, "task-solo")
	assertValidContract(t, ret2.Contract)
	assertValidContract(t, solo2.Contract)

	if ret2.ID != ret1.ID || ret2.Contract.CapsuleID != ret1.Contract.CapsuleID {
		t.Fatalf("intent capsule_id drifted across rework: %q -> %q", ret1.ID, ret2.ID)
	}
	if solo2.ID != solo1.ID || solo2.Contract.CapsuleID != solo1.Contract.CapsuleID {
		t.Fatalf("continuing task capsule_id drifted across rework: %q -> %q", solo1.ID, solo2.ID)
	}
	if ret2.Contract.Lineage.ReworkCount != 1 || solo2.Contract.Lineage.ReworkCount != 1 {
		t.Fatalf("expected rework_count=1, got ret=%d solo=%d", ret2.Contract.Lineage.ReworkCount, solo2.Contract.Lineage.ReworkCount)
	}

	const head3 = "3000000000000000000000000000000000000003"
	r3 := r2
	r3.GeneratedAt = "2026-12-11T05:20:00Z"
	r3.Source.HeadCommit = head3
	r3.Source.Watermark = "wm-3"
	r3.Tasks = []Task{
		{ID: "task-r1", Title: "Refine retention policy after review", IntentAnchor: "intent:retention", Status: "done"},
		{ID: "task-r2", Title: "Add retention unit tests", IntentAnchor: "intent:retention", Status: "done"},
	}
	r3.Proofs = []Proof{
		{
			ID:             "proof:retention-v3",
			Kind:           "task_verification",
			TargetRef:      "intent:retention",
			Status:         "verified",
			Applicability:  "current_verified",
			CanonicalBound: true,
			CandidateSHA:   head3,
			BaseSHA:        baseCommit,
			TreeSHA:        baseTree,
			ReceiptID:      "rcpt-3",
		},
	}
	r3Opts := baseOpts
	r3Opts.Previous = r2.Capsules
	r3.BuildEvolutionCapsulesWithOptions(r3Opts)
	ret3 := findCapsuleByIntent(t, r3.Capsules, "intent:retention")
	assertValidContract(t, ret3.Contract)
	if ret3.ID != ret1.ID || ret3.Contract.LifecycleState != CapsuleStateProven || ret3.Contract.Lineage.ReworkCount != 2 {
		t.Fatalf("expected stable ID + proven + rework_count=2, got id=%s state=%s rework=%d",
			ret3.ID, ret3.Contract.LifecycleState, ret3.Contract.Lineage.ReworkCount)
	}
}

func TestCapsuleContract_SplitAndMergeLineageProvenance(t *testing.T) {

	beforeSplit := Snapshot{
		GeneratedAt: "2026-12-11T05:00:00Z",
		Source:      Source{Repository: "DecapodLabs/darkmatter", HeadCommit: "aaaa", Watermark: "wm-1", Freshness: "live"},
		Tasks: []Task{
			{ID: "task-schema", Title: "Schema types", IntentAnchor: "intent:monolith", Status: "in_progress"},
			{ID: "task-ui", Title: "UI rendering", IntentAnchor: "intent:monolith", Status: "in_progress"},
		},
		Knowledge: []KnowledgeItem{
			{ID: "intent:monolith", Kind: "intent", Title: "Combined schema and UI delivery"},
		},
	}
	beforeSplit.BuildEvolutionCapsules()
	monolithID := beforeSplit.Capsules.Items[0].ID

	afterSplit := Snapshot{
		GeneratedAt: "2026-12-11T05:10:00Z",
		Source:      Source{Repository: "DecapodLabs/darkmatter", HeadCommit: "bbbb", Watermark: "wm-2", Freshness: "live"},
		Tasks: []Task{
			{ID: "task-schema", Title: "Schema types", IntentAnchor: "intent:schema-only", Status: "done"},
			{ID: "task-ui", Title: "UI rendering", IntentAnchor: "intent:ui-only", Status: "in_progress"},
		},
		Knowledge: []KnowledgeItem{
			{ID: "intent:schema-only", Kind: "intent", Title: "Schema contract delivery"},
			{ID: "intent:ui-only", Kind: "intent", Title: "Web UI contract rendering"},
		},
	}
	afterSplit.BuildEvolutionCapsulesWithOptions(CapsuleBuildOptions{Previous: beforeSplit.Capsules})
	schemaCap := findCapsuleByIntent(t, afterSplit.Capsules, "intent:schema-only")
	uiCap := findCapsuleByIntent(t, afterSplit.Capsules, "intent:ui-only")
	assertValidContract(t, schemaCap.Contract)
	assertValidContract(t, uiCap.Contract)

	if !slices.Equal(schemaCap.Contract.Lineage.SplitFrom, []string{monolithID}) ||
		!slices.Equal(uiCap.Contract.Lineage.SplitFrom, []string{monolithID}) ||
		!slices.Equal(schemaCap.Contract.Lineage.ParentIDs, []string{monolithID}) {
		t.Fatalf("expected split_from=[%s] on both children, got schema=%+v ui=%+v",
			monolithID, schemaCap.Contract.Lineage, uiCap.Contract.Lineage)
	}
	hasSibling := false
	for _, rel := range schemaCap.Contract.RelatedOutcomes {
		if rel.CapsuleID == uiCap.ID && rel.RelationKind == "split_sibling" {
			hasSibling = true
		}
	}
	if !hasSibling {
		t.Fatalf("expected split_sibling relation to %s, got %+v", uiCap.ID, schemaCap.Contract.RelatedOutcomes)
	}

	afterMerge := Snapshot{
		GeneratedAt: "2026-12-11T05:20:00Z",
		Source:      Source{Repository: "DecapodLabs/darkmatter", HeadCommit: "cccc", Watermark: "wm-3", Freshness: "live"},
		Tasks: []Task{
			{ID: "task-schema", Title: "Schema types", IntentAnchor: "intent:unified-v1", Status: "done"},
			{ID: "task-ui", Title: "UI rendering", IntentAnchor: "intent:unified-v1", Status: "done"},
			{ID: "task-legacy", Title: "Legacy draft", IntentAnchor: "intent:legacy-draft", Status: "closed"},
		},
		Knowledge: []KnowledgeItem{
			{ID: "intent:unified-v1", Kind: "intent", Title: "Unified capsule contract v1"},
			{ID: "intent:legacy-draft", Kind: "intent", Title: "Superseded draft"},
		},
		Relations: []RelationEdge{
			{ID: "rel:supersede-1", FromID: "intent:unified-v1", ToID: "intent:legacy-draft", Kind: "supersedes"},
		},
	}
	afterMerge.BuildEvolutionCapsulesWithOptions(CapsuleBuildOptions{Previous: afterSplit.Capsules})
	mergedCap := findCapsuleByIntent(t, afterMerge.Capsules, "intent:unified-v1")
	legacyCap := findCapsuleByIntent(t, afterMerge.Capsules, "intent:legacy-draft")
	assertValidContract(t, mergedCap.Contract)
	assertValidContract(t, legacyCap.Contract)

	wantMergedFrom := sortedCapsuleRefs([]string{schemaCap.ID, uiCap.ID})
	if !slices.Equal(mergedCap.Contract.Lineage.MergedFrom, wantMergedFrom) {
		t.Fatalf("merged_from=%v, want %v", mergedCap.Contract.Lineage.MergedFrom, wantMergedFrom)
	}
	if legacyCap.Contract.LifecycleState != CapsuleStateSuperseded || legacyCap.Contract.Lineage.SupersededBy != mergedCap.ID {
		t.Fatalf("expected legacy capsule superseded by %s, got state=%s superseded_by=%s",
			mergedCap.ID, legacyCap.Contract.LifecycleState, legacyCap.Contract.Lineage.SupersededBy)
	}
}

func TestCapsuleContract_RebasedMainMarksStaleAndRecordsRebaseLineage(t *testing.T) {
	const (
		baseA = "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"
		treeA = "1111111111111111111111111111111111111111"
		baseB = "bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb"
		treeB = "2222222222222222222222222222222222222222"
		head  = "cccccccccccccccccccccccccccccccccccccccc"
	)

	s1 := Snapshot{
		GeneratedAt: "2026-12-11T05:00:00Z",
		Source: Source{
			Repository: "DecapodLabs/darkmatter",
			HeadCommit: head,
			Watermark:  "wm-10",
			Freshness:  "live",
		},
		Tasks: []Task{
			{ID: "task-1", Title: "Deliver contract", IntentAnchor: "intent:contract", Status: "done"},
		},
		Knowledge: []KnowledgeItem{
			{ID: "intent:contract", Kind: "intent", Title: "Deliver Evolution Capsule contract"},
		},
		Proofs: []Proof{
			{
				ID:             "proof:current-1",
				Kind:           "task_verification",
				TargetRef:      "task-1",
				Status:         "verified",
				Applicability:  "current_verified",
				CanonicalBound: true,
				CandidateSHA:   head,
				BaseSHA:        baseA,
				TreeSHA:        treeA,
				ReceiptID:      "rcpt-1",
			},
		},
	}
	s1.BuildEvolutionCapsulesWithOptions(CapsuleBuildOptions{
		Baseline: &CapsuleBaseline{Ref: "origin/main", Commit: baseA, TreeSHA: treeA, SourceRef: "git:origin/main@1"},
	})
	c1 := s1.Capsules.Items[0].Contract
	assertValidContract(t, c1)
	if c1.LifecycleState != CapsuleStateProven || c1.ClaimConfidence.Level != "proven_current" {
		t.Fatalf("expected proven before rebase, got state=%s conf=%s", c1.LifecycleState, c1.ClaimConfidence.Level)
	}

	s2 := s1
	s2.GeneratedAt = "2026-12-11T05:30:00Z"
	s2.Source.Watermark = "wm-11"
	s2.BuildEvolutionCapsulesWithOptions(CapsuleBuildOptions{
		Previous: s1.Capsules,
		Baseline: &CapsuleBaseline{Ref: "origin/main", Commit: baseB, TreeSHA: treeB, SourceRef: "git:origin/main@2"},
	})
	c2 := s2.Capsules.Items[0].Contract
	assertValidContract(t, c2)

	if c2.CapsuleID != c1.CapsuleID {
		t.Fatalf("capsule_id changed across rebase: %s -> %s", c1.CapsuleID, c2.CapsuleID)
	}
	if c2.LifecycleState != CapsuleStateStale || c2.ClaimConfidence.Level != "stale_evidence" {
		t.Fatalf("expected stale after rebase, got state=%s conf=%s", c2.LifecycleState, c2.ClaimConfidence.Level)
	}
	rl := c2.Lineage.RebaseLineage
	if rl == nil || !rl.BaselineChanged || rl.PriorBaselineCommit != baseA || rl.NewBaselineCommit != baseB ||
		rl.PriorBaselineTree != treeA || rl.NewBaselineTree != treeB {
		t.Fatalf("unexpected rebase_lineage: %+v", rl)
	}
	if len(c2.ProofReferences) != 1 || c2.ProofReferences[0].Stance != "stale" {
		t.Fatalf("expected prior proof downgraded to stale after rebase, got %+v", c2.ProofReferences)
	}
}

func TestCapsuleContract_MissingFilesPreservedInUnknownFields(t *testing.T) {
	const head = "dddddddddddddddddddddddddddddddddddddddd"
	snap := Snapshot{
		GeneratedAt: "2026-12-11T05:00:00Z",
		Source: Source{
			Repository: "DecapodLabs/darkmatter",
			HeadCommit: head,
			Watermark:  "wm-20",
			Freshness:  "live",
		},
		Tasks: []Task{
			{ID: "task-files", Title: "Update snapshot adapter", IntentAnchor: "intent:adapter", Status: "done"},
		},
		Knowledge: []KnowledgeItem{
			{ID: "intent:adapter", Kind: "intent", Title: "Update snapshot adapter"},
		},
		Proofs: []Proof{
			{
				ID:             "proof:adapter-check",
				Kind:           "task_verification",
				TargetRef:      "task-files",
				Status:         "verified",
				Applicability:  "current_verified",
				CanonicalBound: true,
				CandidateSHA:   head,
			},
		},
	}
	snap.BuildEvolutionCapsulesWithOptions(CapsuleBuildOptions{
		WorkspaceSnapshot: &ObservedWorkspaceSnapshot{
			MissingFiles: []string{"internal/snapshot/removed_file.go"},
		},
		FileAnchors: []CapsuleSourceAnchor{
			{Path: "internal/snapshot/capsules.go", Status: "present", TaskIDs: []string{"task-files"}, SourceRef: "git:diff:1"},
			{Path: "internal/snapshot/removed_file.go", Status: "missing", TaskIDs: []string{"task-files"}, SourceRef: "task:task-files"},
		},
	})
	c := snap.Capsules.Items[0].Contract
	assertValidContract(t, c)

	if c.BaselineCommit != "" || c.BaselineTree != "" {
		t.Fatalf("missing baseline was fabricated: commit=%q tree=%q", c.BaselineCommit, c.BaselineTree)
	}

	foundMissingLink := false
	for _, fl := range c.FileLinks {
		if fl.Path == "internal/snapshot/removed_file.go" && fl.Status == "missing" {
			foundMissingLink = true
		}
	}
	if !foundMissingLink {
		t.Fatalf("missing file was dropped from file_links: %+v", c.FileLinks)
	}

	unknownByField := map[string]UnknownFieldDisclosure{}
	for _, u := range c.UnknownFields {
		unknownByField[u.Field] = u
	}
	if u, ok := unknownByField["source_anchors[internal/snapshot/removed_file.go]"]; !ok || u.Reason != "missing_file" {
		t.Fatalf("missing file not disclosed in unknown_fields: %+v", c.UnknownFields)
	}
	if _, ok := unknownByField["baseline_commit"]; !ok {
		t.Fatalf("missing baseline_commit not disclosed in unknown_fields: %+v", c.UnknownFields)
	}
	if _, ok := unknownByField["baseline_tree"]; !ok {
		t.Fatalf("missing baseline_tree not disclosed in unknown_fields: %+v", c.UnknownFields)
	}

	if c.LifecycleState == CapsuleStateProven {
		t.Fatalf("capsule with missing file was promoted to proven: %+v", c)
	}
}

func TestCapsuleContract_StaleAndNonProofEvidenceNeverPromotedToProven(t *testing.T) {
	const head = "eeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeee"
	const oldHead = "9999999999999999999999999999999999999999"

	cases := []struct {
		name           string
		proof          Proof
		wantState      CapsuleLifecycleState
		wantConfidence string
	}{
		{
			name:           "stale_status_proof",
			proof:          Proof{ID: "p-stale", Kind: "task_verification", TargetRef: "t1", Status: "stale", CandidateSHA: head},
			wantState:      CapsuleStateStale,
			wantConfidence: "stale_evidence",
		},
		{
			name:           "historical_stale_head_applicability",
			proof:          Proof{ID: "p-hist", Kind: "task_verification", TargetRef: "t1", Status: "verified", Applicability: "historical_stale_head", CandidateSHA: oldHead},
			wantState:      CapsuleStateStale,
			wantConfidence: "stale_evidence",
		},
		{
			name:           "candidate_sha_mismatch",
			proof:          Proof{ID: "p-mismatch", Kind: "task_verification", TargetRef: "t1", Status: "verified", CanonicalBound: true, CandidateSHA: oldHead},
			wantState:      CapsuleStateStale,
			wantConfidence: "stale_evidence",
		},
		{
			name:           "health_cache_only",
			proof:          Proof{ID: "p-cache", Kind: "health_cache", TargetRef: "t1", Status: "verified", CandidateSHA: head},
			wantState:      CapsuleStateEvidencePending,
			wantConfidence: "claimed_unverified",
		},
		{
			name:           "approval_only",
			proof:          Proof{ID: "p-appr", Kind: "approval", TargetRef: "t1", Status: "approved", CandidateSHA: head},
			wantState:      CapsuleStateEvidencePending,
			wantConfidence: "claimed_unverified",
		},
		{
			name:           "claim_only",
			proof:          Proof{ID: "p-claim", Kind: "claim", TargetRef: "t1", Status: "verified", CandidateSHA: head},
			wantState:      CapsuleStateEvidencePending,
			wantConfidence: "claimed_unverified",
		},
		{
			name:           "unknown_candidate_binding",
			proof:          Proof{ID: "p-unbound", Kind: "task_verification", TargetRef: "t1", Status: "verified", CandidateApplicability: "unknown"},
			wantState:      CapsuleStateEvidencePending,
			wantConfidence: "claimed_unverified",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			snap := Snapshot{
				GeneratedAt: "2026-12-11T05:00:00Z",
				Source:      Source{Repository: "DecapodLabs/darkmatter", HeadCommit: head, Watermark: "wm-30", Freshness: "live"},
				Tasks:       []Task{{ID: "t1", Title: "Completed work", IntentAnchor: "intent:x", Status: "done"}},
				Knowledge:   []KnowledgeItem{{ID: "intent:x", Kind: "intent", Title: "Completed intent"}},
				Proofs:      []Proof{tc.proof},
			}
			snap.BuildEvolutionCapsules()
			c := snap.Capsules.Items[0].Contract
			assertValidContract(t, c)
			if c.LifecycleState == CapsuleStateProven {
				t.Fatalf("case %s was erroneously promoted to proven", tc.name)
			}
			if c.LifecycleState != tc.wantState {
				t.Fatalf("case %s: lifecycle_state=%q, want %q", tc.name, c.LifecycleState, tc.wantState)
			}
			if c.ClaimConfidence.Level != tc.wantConfidence {
				t.Fatalf("case %s: claim_confidence=%q, want %q", tc.name, c.ClaimConfidence.Level, tc.wantConfidence)
			}
		})
	}
}

func TestCapsuleContract_ContradictoryClaimsTraceBothAnchors(t *testing.T) {
	const head = "ffffffffffffffffffffffffffffffffffffffff"
	snap := Snapshot{
		GeneratedAt: "2026-12-11T05:00:00Z",
		Source:      Source{Repository: "DecapodLabs/darkmatter", HeadCommit: head, Watermark: "wm-40", Freshness: "live"},
		Tasks: []Task{
			{ID: "task-sec", Title: "Validate strict read-only verbs", IntentAnchor: "intent:sec-verbs", Status: "done"},
		},
		Knowledge: []KnowledgeItem{
			{ID: "intent:sec-verbs", Kind: "intent", Title: "Strict read-only verbs"},
		},
		Proofs: []Proof{
			{
				ID:             "proof:unit-pass",
				Kind:           "task_verification",
				TargetRef:      "task-sec",
				Status:         "verified",
				Applicability:  "current_verified",
				CanonicalBound: true,
				CandidateSHA:   head,
				Summary:        "Unit test reported pass",
			},
			{
				ID:            "proof:e2e-fail",
				Kind:          "proof_event",
				TargetRef:     "task-sec",
				Status:        "failed",
				Applicability: "failed",
				CandidateSHA:  head,
				Summary:       "Integration probe observed unexpected POST admission",
			},
		},
		Relations: []RelationEdge{
			{ID: "rel:contra-1", FromID: "proof:e2e-fail", ToID: "proof:unit-pass", Kind: "contradicts"},
		},
	}

	snap.BuildEvolutionCapsules()
	c := snap.Capsules.Items[0].Contract
	assertValidContract(t, c)

	if c.LifecycleState != CapsuleStateContradicted || c.ClaimConfidence.Level != "contradicted" {
		t.Fatalf("expected contradicted state & confidence, got state=%s conf=%s", c.LifecycleState, c.ClaimConfidence.Level)
	}
	if len(c.Contradictions) < 1 {
		t.Fatalf("expected explicit contradictions records, got %+v", c.Contradictions)
	}
	foundSupp, foundContr := false, false
	for _, con := range c.Contradictions {
		if slices.Contains(con.SupportingRefs, "proof:unit-pass") {
			foundSupp = true
		}
		if slices.Contains(con.ContradictingRefs, "proof:e2e-fail") {
			foundContr = true
		}
	}
	if !foundSupp || !foundContr {
		t.Fatalf("contradiction must trace both supporting and contradicting anchors: %+v", c.Contradictions)
	}

	stances := map[string]string{}
	for _, pr := range c.ProofReferences {
		stances[pr.ProofID] = pr.Stance
	}
	if stances["proof:unit-pass"] != "supporting" || stances["proof:e2e-fail"] != "contradicting" {
		t.Fatalf("expected both supporting and contradicting proof stances, got %+v", stances)
	}

	hasSuppTrace, hasContrTrace := false, false
	for _, tr := range c.LabelTraces {
		if strings.HasPrefix(tr.LabelField, "contradiction_supporting:") && tr.SourceID == "proof:unit-pass" {
			hasSuppTrace = true
		}
		if strings.HasPrefix(tr.LabelField, "contradiction_contradicting:") && tr.SourceID == "proof:e2e-fail" {
			hasContrTrace = true
		}
	}
	if !hasSuppTrace || !hasContrTrace {
		t.Fatalf("expected label_traces for both supporting and contradicting anchors, got %+v", c.LabelTraces)
	}
}

func TestCapsuleContract_AllLifecycleStatesAndLabelTraceNegativeControl(t *testing.T) {
	const head = "1234567890abcdef1234567890abcdef12345678"
	snap := Snapshot{
		GeneratedAt: "2026-12-11T05:00:00Z",
		Source:      Source{Repository: "DecapodLabs/darkmatter", HeadCommit: head, Watermark: "wm-50", Freshness: "live"},
		Tasks: []Task{
			{ID: "t-draft", Title: "Draft proposal", IntentAnchor: "intent:draft", Status: "open"},
			{ID: "t-obs", Title: "Observed work", IntentAnchor: "intent:obs", Status: "in_progress"},
			{ID: "t-pend", Title: "Pending evidence", IntentAnchor: "intent:pend", Status: "done"},
			{ID: "t-prov", Title: "Proven delivery", IntentAnchor: "intent:prov", Status: "done"},
			{ID: "t-contra", Title: "Contradicted claim", IntentAnchor: "intent:contra", Status: "done"},
			{ID: "t-stale", Title: "Stale proof work", IntentAnchor: "intent:stale", Status: "done"},
			{ID: "t-super", Title: "Superseded plan", IntentAnchor: "intent:super", Status: "closed"},
		},
		Knowledge: []KnowledgeItem{
			{ID: "intent:draft", Kind: "intent", Title: "Draft capsule"},
			{ID: "intent:obs", Kind: "intent", Title: "Observed capsule"},
			{ID: "intent:pend", Kind: "intent", Title: "Evidence pending capsule"},
			{ID: "intent:prov", Kind: "intent", Title: "Proven capsule"},
			{ID: "intent:contra", Kind: "intent", Title: "Contradicted capsule"},
			{ID: "intent:stale", Kind: "intent", Title: "Stale capsule"},
			{ID: "intent:super", Kind: "intent", Title: "Superseded capsule"},
		},
		Proofs: []Proof{
			{ID: "pr-prov", Kind: "task_verification", TargetRef: "t-prov", Status: "verified", Applicability: "current_verified", CanonicalBound: true, CandidateSHA: head},
			{ID: "pr-contra-ok", Kind: "task_verification", TargetRef: "t-contra", Status: "verified", Applicability: "current_verified", CanonicalBound: true, CandidateSHA: head},
			{ID: "pr-contra-fail", Kind: "proof_event", TargetRef: "t-contra", Status: "failed", Applicability: "failed", CandidateSHA: head},
			{ID: "pr-stale", Kind: "task_verification", TargetRef: "t-stale", Status: "stale", Applicability: "historical_stale_head", CandidateSHA: "0000000000000000000000000000000000000000"},
		},
		Relations: []RelationEdge{
			{ID: "rel:sup", FromID: "intent:prov", ToID: "intent:super", Kind: "supersedes"},
		},
	}

	snap.BuildEvolutionCapsules()
	expected := map[string]CapsuleLifecycleState{
		"intent:draft":  CapsuleStateDraftProposed,
		"intent:obs":    CapsuleStateObserved,
		"intent:pend":   CapsuleStateEvidencePending,
		"intent:prov":   CapsuleStateProven,
		"intent:contra": CapsuleStateContradicted,
		"intent:stale":  CapsuleStateStale,
		"intent:super":  CapsuleStateSuperseded,
	}
	for intent, want := range expected {
		capItem := findCapsuleByIntent(t, snap.Capsules, intent)
		c := capItem.Contract
		assertValidContract(t, c)
		if c.LifecycleState != want {
			t.Fatalf("intent %s: lifecycle_state=%q, want %q", intent, c.LifecycleState, want)
		}
		if !c.PresentationOnly || c.GovernsAcceptance {
			t.Fatalf("intent %s: must be presentation_only=true, governs_acceptance=false", intent)
		}
	}

	tampered := *findCapsuleByIntent(t, snap.Capsules, "intent:prov").Contract
	tampered.LabelTraces = slices.DeleteFunc(slices.Clone(tampered.LabelTraces), func(tr LabelSourceTrace) bool {
		return tr.LabelField == "lifecycle_state"
	})
	if errs := ValidateCapsuleLabelTraces(tampered); len(errs) == 0 {
		t.Fatal("negative control failed: ValidateCapsuleLabelTraces accepted missing lifecycle_state trace")
	}
}
