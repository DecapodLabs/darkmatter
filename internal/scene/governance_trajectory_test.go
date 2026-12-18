package scene

import (
	"reflect"
	"testing"
	"time"

	"github.com/DecapodLabs/darkmatter/internal/manifold"
)

func TestBuildGovernanceTrajectory_LifecycleAndEvidence(t *testing.T) {
	headSHA := "abc1234567890def"
	repo := "decapod/dactyl"
	taskKey := RecordKey{Kind: "task", RepoScope: repo, ID: "todo_alpha"}
	blockerKey := RecordKey{Kind: "task", RepoScope: repo, ID: "todo_blocker"}
	downstreamKey := RecordKey{Kind: "task", RepoScope: repo, ID: "todo_downstream"}
	bindingKey := RecordKey{Kind: "authoring_binding", RepoScope: repo, ID: "wt_alpha"}
	verKey := RecordKey{Kind: "task_verification", RepoScope: repo, ID: "todo_alpha"}
	compVerifiedKey := RecordKey{Kind: "source_component", RepoScope: repo, ID: "src/adapter"}
	compUnrelatedKey := RecordKey{Kind: "source_component", RepoScope: repo, ID: "src/budget"}
	leaseGen := int64(3)
	matchesHead := true

	sc := Scene{
		SchemaVersion: SceneSchemaVersion,
		Source: ObservationSource{
			Mode:            "local_sqlite",
			RepoScope:       repo,
			ObservedHeadSHA: headSHA,
			ReadOnly:        true,
			Coverage:        CoverageObserved,
		},
		EventStreams: []EventStreamMeta{
			{
				RepoScope:      repo,
				Stream:         "todo",
				MinSeq:         10,
				MaxSeq:         15,
				TotalEvents:    6,
				ReturnedEvents: 6,
				Truncated:      false,
				Coverage:       CoverageObserved,
			},
		},
		Entities: []SceneEntity{
			{
				Key:             taskKey,
				CanonicalID:     taskKey.CanonicalID(),
				Label:           "Harden adapter boundary",
				Stratum:         StratumGrowth,
				Authority:       AuthorityAuthoritativeOperational,
				Coverage:        CoverageObserved,
				EpistemicState:  "done",
				LeaseGeneration: &leaseGen,
				TaskCustody: &TaskCustodyDetails{
					PrimaryCustody: "agent-claude",
					LeaseLifecycle: "active",
				},
				CandidateBinding: &CandidateBinding{
					CandidateSHA:   headSHA,
					MatchesHeadSHA: &matchesHead,
				},
				CreatedAt: "2026-12-09T10:00:00Z",
				UpdatedAt: "2026-12-09T12:00:00Z",
			},
			{
				Key:            blockerKey,
				CanonicalID:    blockerKey.CanonicalID(),
				Label:          "Upstream schema migration",
				Stratum:        StratumGrowth,
				Authority:      AuthorityAuthoritativeOperational,
				Coverage:       CoverageObserved,
				EpistemicState: "done",
			},
			{
				Key:            downstreamKey,
				CanonicalID:    downstreamKey.CanonicalID(),
				Label:          "Downstream release gate",
				Stratum:        StratumGrowth,
				Authority:      AuthorityAuthoritativeOperational,
				Coverage:       CoverageObserved,
				EpistemicState: "open",
			},
			{
				Key:             bindingKey,
				CanonicalID:     bindingKey.CanonicalID(),
				Label:           "agent/claude/todo_alpha-adapter",
				Stratum:         StratumGrowth,
				Authority:       AuthorityAuthoritativeOperational,
				Coverage:        CoverageObserved,
				EpistemicState:  "active",
				LeaseGeneration: &leaseGen,
				UpdatedAt:       "2026-12-09T10:05:00Z",
				Fields: map[string]any{
					"task_id":  "todo_alpha",
					"agent_id": "agent-claude",
					"branch":   "agent/claude/todo_alpha-adapter",
				},
			},
			{
				Key:            verKey,
				CanonicalID:    verKey.CanonicalID(),
				Label:          "verify:todo_alpha (verified)",
				Stratum:        StratumLivingObject,
				Authority:      AuthorityArtifactRef,
				Coverage:       CoverageObserved,
				EpistemicState: "verified",
				CandidateBinding: &CandidateBinding{
					CandidateSHA:   headSHA,
					MatchesHeadSHA: &matchesHead,
				},
				UpdatedAt: "2026-12-09T11:50:00Z",
			},
			{
				Key:            compVerifiedKey,
				CanonicalID:    compVerifiedKey.CanonicalID(),
				Label:          "src/adapter",
				Stratum:        StratumLivingObject,
				Authority:      AuthorityArtifactRef,
				Coverage:       CoverageObserved,
				EpistemicState: "observed_git_tree",
				Fields:         map[string]any{"selected_rev": headSHA},
			},
			{
				Key:            compUnrelatedKey,
				CanonicalID:    compUnrelatedKey.CanonicalID(),
				Label:          "src/budget",
				Stratum:        StratumLivingObject,
				Authority:      AuthorityArtifactRef,
				Coverage:       CoverageObserved,
				EpistemicState: "observed_git_tree",
				Fields:         map[string]any{"selected_rev": headSHA},
			},
		},
		Edges: []SceneEdge{
			{
				EdgeID:          "e:dep:1",
				FromCanonicalID: taskKey.CanonicalID(),
				ToCanonicalID:   blockerKey.CanonicalID(),
				FromKey:         taskKey,
				ToKey:           blockerKey,
				EdgeKind:        "depends_on",
				Basis:           BasisExplicitFK,
				Resolved:        true,
			},
			{
				EdgeID:          "e:dep:2",
				FromCanonicalID: downstreamKey.CanonicalID(),
				ToCanonicalID:   taskKey.CanonicalID(),
				FromKey:         downstreamKey,
				ToKey:           taskKey,
				EdgeKind:        "depends_on",
				Basis:           BasisExplicitFK,
				Resolved:        true,
			},
			{
				EdgeID:          "e:bind:1",
				FromCanonicalID: bindingKey.CanonicalID(),
				ToCanonicalID:   taskKey.CanonicalID(),
				FromKey:         bindingKey,
				ToKey:           taskKey,
				EdgeKind:        "binds_task_custody",
				Basis:           BasisValidatedRef,
				Resolved:        true,
			},
			{
				EdgeID:          "e:ver:1",
				FromCanonicalID: verKey.CanonicalID(),
				ToCanonicalID:   taskKey.CanonicalID(),
				FromKey:         verKey,
				ToKey:           taskKey,
				EdgeKind:        "verifies_task",
				Basis:           BasisExplicitFK,
				Resolved:        true,
			},

			{
				EdgeID:          "e:weak:budget",
				FromCanonicalID: taskKey.CanonicalID(),
				ToCanonicalID:   compUnrelatedKey.CanonicalID(),
				FromKey:         taskKey,
				ToKey:           compUnrelatedKey,
				EdgeKind:        "task_touches_component",
				Basis:           BasisInferredRef,
				Resolved:        true,
			},
		},
		Events: []EventRecord{
			{
				Stream:      "todo",
				Seq:         10,
				EventID:     "ev-10",
				TS:          "2026-12-09T10:00:00Z",
				SubjectKind: "task",
				SubjectID:   "todo_alpha",
				EventType:   "todo.add",
				Actor:       "founder",
				Payload:     map[string]any{"title": "Harden adapter boundary"},
			},
			{
				Stream:      "todo",
				Seq:         11,
				EventID:     "ev-11",
				TS:          "2026-12-09T10:05:00Z",
				SubjectKind: "task",
				SubjectID:   "todo_alpha",
				EventType:   "todo.claim",
				Actor:       "agent-claude",
				Payload:     map[string]any{"worktree_id": "wt_alpha"},
			},
			{
				Stream:      "todo",
				Seq:         12,
				EventID:     "ev-12",
				TS:          "2026-12-09T11:00:00Z",
				SubjectKind: "task",
				SubjectID:   "todo_alpha",
				EventType:   "govern.checkpoint",
				Actor:       "agent-claude",
				Payload:     map[string]any{"candidate_sha": headSHA, "summary": "Checkpoint adapter boundary"},
			},
			{
				Stream:      "todo",
				Seq:         13,
				EventID:     "ev-13",
				TS:          "2026-12-09T11:50:00Z",
				SubjectKind: "task",
				SubjectID:   "todo_alpha",
				EventType:   "proof.verified",
				Actor:       "decapod-validator",
				Payload:     map[string]any{"candidate_sha": headSHA},
			},
			{
				Stream:      "todo",
				Seq:         14,
				EventID:     "ev-14",
				TS:          "2026-12-09T12:00:00Z",
				SubjectKind: "task",
				SubjectID:   "todo_alpha",
				EventType:   "todo.done",
				Actor:       "agent-claude",
				Payload:     map[string]any{"candidate_sha": headSHA},
			},
		},
	}

	overlay := &manifold.CodebaseOverlayResponse{
		SchemaVersion: manifold.CodebaseOverlaySchemaVersion,
		RevisionSHA:   headSHA,
		IsCurrentHead: true,
		Bindings: []manifold.CodebaseGovernanceBinding{
			{
				ComponentID: "src/adapter",
				RevisionSHA: headSHA,
				ProofStatus: "verified",
				LinkedTasks: []string{"todo_alpha"},
			},
			{
				ComponentID: "src/budget",
				RevisionSHA: headSHA,
				ProofStatus: "verified",
				LinkedTasks: []string{"todo_other"},
			},
		},
	}

	fixedNow := time.Date(2026, 12, 9, 13, 0, 0, 0, time.UTC)
	resp, ok := BuildGovernanceTrajectory(sc, GovernanceTrajectoryOptions{
		SubjectCanonicalID: taskKey.CanonicalID(),
		Overlay:            overlay,
		Now:                fixedNow,
	})
	if !ok {
		t.Fatalf("expected subject trajectory to be found")
	}
	if resp.SchemaVersion != GovernanceTrajectorySchemaVersion || !resp.ReadOnly {
		t.Fatalf("unexpected header: %+v", resp)
	}
	if resp.Coverage.TotalEventsObserved != 5 || resp.Coverage.StreamName != "todo" || resp.Coverage.Truncated {
		t.Fatalf("unexpected coverage: %+v", resp.Coverage)
	}

	wantStages := []string{"task_created", "claimed_custody", "checkpoint_recorded", "proof_verified", "completed"}
	if len(resp.Milestones) != len(wantStages) {
		t.Fatalf("expected %d milestones, got %d: %+v", len(wantStages), len(resp.Milestones), resp.Milestones)
	}
	for i, want := range wantStages {
		m := resp.Milestones[i]
		if m.Stage != want {
			t.Errorf("milestone[%d] stage=%q, want %q", i, m.Stage, want)
		}
		if m.OrdinalIndex != i {
			t.Errorf("milestone[%d] ordinal=%d, want %d", i, m.OrdinalIndex, i)
		}
		if m.Continuity != "verified_sequence" {
			t.Errorf("milestone[%d] continuity=%q, want verified_sequence", i, m.Continuity)
		}
	}

	if len(resp.CustodyBindings) != 2 {
		t.Fatalf("expected 2 custody bindings, got %d: %+v", len(resp.CustodyBindings), resp.CustodyBindings)
	}

	if len(resp.BlockingChain) != 2 {
		t.Fatalf("expected 2 blocking chain links, got %d: %+v", len(resp.BlockingChain), resp.BlockingChain)
	}

	if len(resp.CodeIntersections) != 1 {
		t.Fatalf("expected exactly 1 evidence-grounded code intersection, got %d: %+v", len(resp.CodeIntersections), resp.CodeIntersections)
	}
	ci := resp.CodeIntersections[0]
	if ci.ComponentID != "src/adapter" || ci.CandidateSHA != headSHA || ci.Applicability != "current_verified" {
		t.Fatalf("unexpected code intersection: %+v", ci)
	}

	scMutated := sc
	scMutated.Entities = append(append([]SceneEntity(nil), sc.Entities...), SceneEntity{
		Key:            RecordKey{Kind: "source_component", RepoScope: repo, ID: "src/new_module"},
		CanonicalID:    RecordKey{Kind: "source_component", RepoScope: repo, ID: "src/new_module"}.CanonicalID(),
		Label:          "src/new_module",
		Stratum:        StratumLivingObject,
		Authority:      AuthorityArtifactRef,
		Coverage:       CoverageObserved,
		EpistemicState: "observed_git_tree",
	})
	resp2, ok2 := BuildGovernanceTrajectory(scMutated, GovernanceTrajectoryOptions{
		SubjectCanonicalID: taskKey.CanonicalID(),
		Overlay:            overlay,
		Now:                fixedNow,
	})
	if !ok2 || !reflect.DeepEqual(resp, resp2) {
		t.Fatalf("expected 100%% zero-code-mutation invariance when unrelated source components change")
	}
}

func TestBuildGovernanceTrajectory_SparseMissingEventsAndStaleProof(t *testing.T) {
	headSHA := "99999999aaaaaaaa"
	staleSHA := "11111111bbbbbbbb"
	repo := "decapod/sparse"
	taskKey := RecordKey{Kind: "task", RepoScope: repo, ID: "todo_sparse"}
	verKey := RecordKey{Kind: "task_verification", RepoScope: repo, ID: "todo_sparse"}
	matchesHead := false

	sc := Scene{
		SchemaVersion: SceneSchemaVersion,
		Source: ObservationSource{
			Mode:            "local_sqlite",
			RepoScope:       repo,
			ObservedHeadSHA: headSHA,
			ReadOnly:        true,
			Coverage:        CoveragePartial,
		},
		Entities: []SceneEntity{
			{
				Key:            taskKey,
				CanonicalID:    taskKey.CanonicalID(),
				Label:          "Sparse task without events",
				Stratum:        StratumGrowth,
				Authority:      AuthorityAuthoritativeOperational,
				Coverage:       CoverageObserved,
				EpistemicState: "open",
				CreatedAt:      "2026-12-08T08:00:00Z",
			},
			{
				Key:            verKey,
				CanonicalID:    verKey.CanonicalID(),
				Label:          "verify:todo_sparse (stale)",
				Stratum:        StratumLivingObject,
				Authority:      AuthorityArtifactRef,
				Coverage:       CoverageObserved,
				EpistemicState: "stale",
				EpistemicFlags: []string{"candidate_sha_mismatch"},
				CandidateBinding: &CandidateBinding{
					CandidateSHA:   staleSHA,
					MatchesHeadSHA: &matchesHead,
				},
				UpdatedAt: "2026-12-08T09:00:00Z",
			},
		},
		Edges: []SceneEdge{
			{
				EdgeID:          "e:ver:sparse",
				FromCanonicalID: verKey.CanonicalID(),
				ToCanonicalID:   taskKey.CanonicalID(),
				FromKey:         verKey,
				ToKey:           taskKey,
				EdgeKind:        "verifies_task",
				Basis:           BasisExplicitFK,
				Resolved:        true,
			},
		},
		Events: []EventRecord{},
	}

	resp, ok := BuildGovernanceTrajectory(sc, GovernanceTrajectoryOptions{
		SubjectCanonicalID: taskKey.CanonicalID(),
	})
	if !ok {
		t.Fatalf("expected sparse task trajectory to build")
	}
	if resp.Coverage.TotalEventsObserved != 0 {
		t.Fatalf("expected 0 observed events, got %d", resp.Coverage.TotalEventsObserved)
	}
	if resp.Coverage.UnavailableReason == "" {
		t.Fatalf("expected honest unavailable_reason disclosure when event stream is empty")
	}
	if len(resp.CodeIntersections) != 0 {
		t.Fatalf("expected zero fabricated code_intersections, got %+v", resp.CodeIntersections)
	}
	foundStale := false
	for _, m := range resp.Milestones {
		if m.Continuity != "missing_event_gap" {
			t.Errorf("expected missing_event_gap continuity on state-only milestone, got %q", m.Continuity)
		}
		if m.Stage == "proof_stale_or_failed" && m.ProofApplicability == "stale_candidate" {
			foundStale = true
		}
	}
	if !foundStale {
		t.Fatalf("expected stale verification milestone with proof_applicability=stale_candidate, got %+v", resp.Milestones)
	}
}
