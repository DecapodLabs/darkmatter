package scene

import (
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/DecapodLabs/darkmatter/internal/snapshot"
)

func TestFixtureSceneAttachesEvolutionCapsuleContract(t *testing.T) {
	sc := FixtureScene()
	if sc.EvolutionCapsules == nil {
		t.Fatal("expected FixtureScene to attach EvolutionCapsules")
	}
	if sc.EvolutionCapsules.SchemaVersion != snapshot.EvolutionCapsuleSchema {
		t.Fatalf("schema_version=%q, want %q", sc.EvolutionCapsules.SchemaVersion, snapshot.EvolutionCapsuleSchema)
	}
	if sc.EvolutionCapsules.ContractVersion != snapshot.EvolutionCapsuleContractSchema {
		t.Fatalf("contract_version=%q, want %q", sc.EvolutionCapsules.ContractVersion, snapshot.EvolutionCapsuleContractSchema)
	}
	if len(sc.EvolutionCapsules.Items) != 2 {
		t.Fatalf("expected 2 task capsules in FixtureScene, got %d", len(sc.EvolutionCapsules.Items))
	}

	for _, item := range sc.EvolutionCapsules.Items {
		if item.Contract == nil {
			t.Fatalf("capsule %s missing Contract", item.ID)
		}
		if errs := snapshot.ValidateCapsuleLabelTraces(*item.Contract); len(errs) > 0 {
			t.Fatalf("capsule %s failed label trace validation: %s", item.ID, strings.Join(errs, "; "))
		}
		if !item.Contract.PresentationOnly || item.Contract.GovernsAcceptance {
			t.Fatalf("capsule %s must remain presentation_only=true, governs_acceptance=false", item.ID)
		}
		if item.Contract.LifecycleState == snapshot.CapsuleStateProven {
			t.Fatalf("FixtureScene task %s has stale/in-progress work and must never be proven", item.ID)
		}
	}

	sc2 := FixtureScene()
	if !reflect.DeepEqual(sc.EvolutionCapsules, sc2.EvolutionCapsules) {
		t.Fatal("FixtureScene EvolutionCapsules projection was non-deterministic")
	}
}

func TestAttachEvolutionCapsulesProjectsOverlapsAndContradictions(t *testing.T) {
	const repo = "DecapodLabs/scene-fixture"
	const head = "abcdef1234567890abcdef1234567890abcdef12"
	const base = "1111111122222222333333334444444455555555"
	matchTrue := true

	kTaskA := RecordKey{Kind: "task", RepoScope: repo, ID: "T-a"}
	kTaskB := RecordKey{Kind: "task", RepoScope: repo, ID: "T-b"}
	kFile := RecordKey{Kind: "source_file", RepoScope: repo, ID: "internal/server/server.go"}
	kProofPass := RecordKey{Kind: "task_verification", RepoScope: repo, ID: "P-pass"}
	kProofFail := RecordKey{Kind: "proof_event", RepoScope: repo, ID: "P-fail"}

	sc := Scene{
		SchemaVersion: SceneSchemaVersion,
		GeneratedAt:   "2026-12-11T05:00:00Z",
		ObservedAt:    "2026-12-11T05:00:00Z",
		Source: ObservationSource{
			Mode:            "local_sqlite",
			SnapshotID:      "snap_test_01",
			RepoScope:       repo,
			RepositoryName:  repo,
			Branch:          "agent/dm-15/scene",
			ObservedHeadSHA: head,
			ReadOnly:        true,
			Coverage:        CoverageObserved,
		},
		Entities: []SceneEntity{
			{
				Key: kTaskA, CanonicalID: kTaskA.CanonicalID(), Label: "Guard server endpoints",
				Stratum: StratumGrowth, Authority: AuthorityAuthoritativeOperational, Coverage: CoverageObserved,
				EpistemicState: "done",
				TaskCustody:    &TaskCustodyDetails{PrimaryCustody: "agent-1", IntentAnchor: "intent:guard"},
			},
			{
				Key: kTaskB, CanonicalID: kTaskB.CanonicalID(), Label: "Audit server endpoints",
				Stratum: StratumGrowth, Authority: AuthorityAuthoritativeOperational, Coverage: CoverageObserved,
				EpistemicState: "in_progress",
				TaskCustody:    &TaskCustodyDetails{PrimaryCustody: "agent-2", IntentAnchor: "intent:audit"},
			},
			{
				Key: kProofPass, CanonicalID: kProofPass.CanonicalID(), Label: "Guard unit test passed",
				Stratum: StratumLivingObject, Authority: AuthorityArtifactRef, Coverage: CoverageObserved,
				EpistemicState:   "verified",
				CandidateBinding: &CandidateBinding{CandidateSHA: head, BaseSHA: base, MatchesHeadSHA: &matchTrue},
			},
			{
				Key: kProofFail, CanonicalID: kProofFail.CanonicalID(), Label: "Security probe failed",
				Stratum: StratumLivingObject, Authority: AuthorityImmutableHistory, Coverage: CoverageObserved,
				EpistemicState: "failed",
				EpistemicFlags: []string{"contradictory"},
			},
		},
		Edges: []SceneEdge{
			{EdgeID: "e-file-a", FromCanonicalID: kTaskA.CanonicalID(), ToCanonicalID: kFile.CanonicalID(), FromKey: kTaskA, ToKey: kFile, EdgeKind: "touches_file", Basis: BasisValidatedRef, Resolved: true},
			{EdgeID: "e-file-b", FromCanonicalID: kTaskB.CanonicalID(), ToCanonicalID: kFile.CanonicalID(), FromKey: kTaskB, ToKey: kFile, EdgeKind: "touches_file", Basis: BasisValidatedRef, Resolved: true},
			{EdgeID: "e-ver-pass", FromCanonicalID: kProofPass.CanonicalID(), ToCanonicalID: kTaskA.CanonicalID(), FromKey: kProofPass, ToKey: kTaskA, EdgeKind: "verifies_task", Basis: BasisExplicitFK, Resolved: true},
			{EdgeID: "e-ver-fail", FromCanonicalID: kProofFail.CanonicalID(), ToCanonicalID: kTaskA.CanonicalID(), FromKey: kProofFail, ToKey: kTaskA, EdgeKind: "verifies_task", Basis: BasisExplicitFK, Resolved: true},
		},
		NonDBArtifacts: []NonDBArtifact{
			{ArtifactID: "gov:1", RepoScope: repo, Path: ".decapod/governance.json", BaseSHA: base, TreeSHA: "9999"},
		},
	}

	AttachEvolutionCapsules(&sc)
	if sc.EvolutionCapsules == nil || len(sc.EvolutionCapsules.Items) != 2 {
		t.Fatalf("expected 2 projected capsules, got %+v", sc.EvolutionCapsules)
	}
	var guardCap *snapshot.EvolutionCapsule
	for i := range sc.EvolutionCapsules.Items {
		c := sc.EvolutionCapsules.Items[i]
		if errs := snapshot.ValidateCapsuleLabelTraces(*c.Contract); len(errs) > 0 {
			t.Fatalf("label trace errors for %s: %v", c.ID, errs)
		}
		if c.IntentAnchor == "intent:guard" {
			guardCap = &sc.EvolutionCapsules.Items[i]
		}
	}
	if guardCap == nil {
		t.Fatal("intent:guard capsule not found")
	}
	if guardCap.Contract.LifecycleState != snapshot.CapsuleStateContradicted {
		t.Fatalf("expected contradicted lifecycle_state, got %q", guardCap.Contract.LifecycleState)
	}
	if guardCap.Contract.BaselineCommit != base {
		t.Fatalf("baseline_commit=%q, want %q", guardCap.Contract.BaselineCommit, base)
	}
	if len(guardCap.Contract.OverlappingOutcomes) != 1 || !slices.Equal(guardCap.Contract.OverlappingOutcomes[0].SharedFiles, []string{"internal/server/server.go"}) {
		t.Fatalf("expected shared file overlap on internal/server/server.go, got %+v", guardCap.Contract.OverlappingOutcomes)
	}
}
