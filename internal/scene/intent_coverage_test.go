package scene

import (
	"slices"
	"testing"

	"github.com/DecapodLabs/darkmatter/internal/snapshot"
)

func TestBuildSceneIntentCoverage_FixtureSceneHasAttachedCoverage(t *testing.T) {
	sc := FixtureScene()
	if sc.IntentCoverage == nil {
		t.Fatalf("expected FixtureScene() to attach IntentCoverage")
	}
	cov := sc.IntentCoverage
	if cov.SchemaVersion != snapshot.IntentCoverageSchema || !cov.ReadOnly {
		t.Fatalf("unexpected schema/read_only: %q / %v", cov.SchemaVersion, cov.ReadOnly)
	}
	if cov.Summary.UsesFileCounts {
		t.Fatalf("scene intent coverage must never use file counts")
	}
	if len(cov.Obligations) == 0 {
		t.Fatalf("expected at least one obligation in FixtureScene IntentCoverage")
	}
	if cov.Summary.ProvenObligations != 0 {
		t.Fatalf("expected FixtureScene open/unproven obligations not to appear proven, got %d", cov.Summary.ProvenObligations)
	}
}

func TestBuildSceneIntentCoverage_AdverseCasesAndCycleSafety(t *testing.T) {
	repo := "DecapodLabs/test-repo"
	head := "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"
	oldSHA := "2222222222222222222222222222222222222222"
	matchTrue := true
	matchFalse := false

	kOblA := RecordKey{Kind: "obligation", RepoScope: repo, ID: "OB-A"}
	kOblB := RecordKey{Kind: "obligation", RepoScope: repo, ID: "OB-B"}
	kOblStale := RecordKey{Kind: "obligation", RepoScope: repo, ID: "OB-STALE"}
	kOblContra := RecordKey{Kind: "obligation", RepoScope: repo, ID: "OB-CONTRA"}
	kTaskA := RecordKey{Kind: "task", RepoScope: repo, ID: "T-A"}
	kTaskContra := RecordKey{Kind: "task", RepoScope: repo, ID: "T-CONTRA"}
	kClaimContra := RecordKey{Kind: "claim", RepoScope: repo, ID: "C-contra"}
	kHC := RecordKey{Kind: "health_cache", RepoScope: repo, ID: "C-contra"}
	kPEPass := RecordKey{Kind: "proof_event", RepoScope: repo, ID: "PE-1"}
	kPEFail := RecordKey{Kind: "proof_event", RepoScope: repo, ID: "PE-2"}
	kTV := RecordKey{Kind: "task_verification", RepoScope: repo, ID: "T-A"}
	kApp := RecordKey{Kind: "approval", RepoScope: repo, ID: "APP-1"}
	kDecRev := RecordKey{Kind: "decision", RepoScope: repo, ID: "DEC-REV"}
	kGhost := RecordKey{Kind: "obligation", RepoScope: repo, ID: "OB-MISSING"}

	sc := Scene{
		SchemaVersion: SceneSchemaVersion,
		ObservedAt:    "2026-12-11T00:00:00Z",
		Source: ObservationSource{
			Mode:            "local_sqlite",
			RepoScope:       repo,
			RepositoryName:  "test-repo",
			Branch:          "main",
			ObservedHeadSHA: head,
			ReadOnly:        true,
			Coverage:        CoverageObserved,
			SnapshotID:      "snap_test",
		},
		NonDBArtifacts: []NonDBArtifact{
			{
				ArtifactID: "governance.json",
				RepoScope:  repo,
				BaseSHA:    oldSHA,
				Metadata: map[string]any{
					"original_intent": "Original human prompt intent",
					"accepted_intent": "Accepted governed plan intent",
					"intent_revision": "change_01test",
				},
			},
		},
		Entities: []SceneEntity{
			{
				Key: kOblA, CanonicalID: kOblA.CanonicalID(), Label: "[high] Obl A", EpistemicState: "met",
				CandidateBinding: &CandidateBinding{CandidateSHA: head, MatchesHeadSHA: &matchTrue},
				Fields:           map[string]any{"intent_ref": "intent:a", "risk_tier": "high", "required_proofs": "[]", "state_commit_root": head},
			},
			{
				Key: kOblB, CanonicalID: kOblB.CanonicalID(), Label: "[high] Obl B unimplemented", EpistemicState: "open",
				Fields: map[string]any{"intent_ref": "intent:b", "risk_tier": "high", "required_proofs": `["missing_ref"]`},
			},
			{
				Key: kOblStale, CanonicalID: kOblStale.CanonicalID(), Label: "[high] Obl Stale", EpistemicState: "met",
				EpistemicFlags:   []string{"candidate_sha_mismatch"},
				CandidateBinding: &CandidateBinding{CandidateSHA: oldSHA, MatchesHeadSHA: &matchFalse},
				Fields:           map[string]any{"intent_ref": "intent:stale", "risk_tier": "high", "required_proofs": "[]", "state_commit_root": oldSHA},
			},
			{
				Key: kOblContra, CanonicalID: kOblContra.CanonicalID(), Label: "[high] Obl Contra", EpistemicState: "met",
				Fields: map[string]any{"intent_ref": "intent:contra", "risk_tier": "high", "required_proofs": `["C-contra"]`},
			},
			{
				Key: kTaskA, CanonicalID: kTaskA.CanonicalID(), Label: "Task A", EpistemicState: "done",
				TaskCustody: &TaskCustodyDetails{IntentAnchor: "intent:a"},
			},
			{
				Key: kTaskContra, CanonicalID: kTaskContra.CanonicalID(), Label: "Task Contra", EpistemicState: "done",
				TaskCustody: &TaskCustodyDetails{IntentAnchor: "intent:contra"},
			},
			{
				Key: kTV, CanonicalID: kTV.CanonicalID(), Label: "Task A verification", EpistemicState: "verified",
				CandidateBinding: &CandidateBinding{CandidateSHA: head, MatchesHeadSHA: &matchTrue},
				Fields:           map[string]any{"todo_id": "T-A"},
			},
			{
				Key: kClaimContra, CanonicalID: kClaimContra.CanonicalID(), Label: "Claim Contra", EpistemicState: "contradictory",
				EpistemicFlags: []string{"contradictory"},
			},
			{
				Key: kHC, CanonicalID: kHC.CanonicalID(), Label: "Stale health cache", Coverage: CoverageStale,
				EpistemicFlags: []string{"stale_cache", "contradictory"},
				Fields:         map[string]any{"claim_id": "C-contra"},
			},
			{
				Key: kPEPass, CanonicalID: kPEPass.CanonicalID(), Label: "pass", EpistemicState: "verified",
				CandidateBinding: &CandidateBinding{CandidateSHA: head, MatchesHeadSHA: &matchTrue},
				Fields:           map[string]any{"claim_id": "C-contra", "result": "pass"},
			},
			{
				Key: kPEFail, CanonicalID: kPEFail.CanonicalID(), Label: "fail", EpistemicState: "failed",
				CandidateBinding: &CandidateBinding{CandidateSHA: head, MatchesHeadSHA: &matchTrue},
				Fields:           map[string]any{"claim_id": "C-contra", "result": "fail"},
			},
			{
				Key: kApp, CanonicalID: kApp.CanonicalID(), Label: "Approval only", EpistemicState: "active",
				Fields: map[string]any{"scope": "OB-B"},
			},
			{
				Key: kDecRev, CanonicalID: kDecRev.CanonicalID(), Label: "Revoked decision", EpistemicState: "revoked",
				EpistemicFlags: []string{"revoked"},
			},
		},
		Edges: []SceneEdge{

			{EdgeID: "e1", FromCanonicalID: kOblA.CanonicalID(), ToCanonicalID: kOblB.CanonicalID(), FromKey: kOblA, ToKey: kOblB, EdgeKind: "obligation_depends_on", Resolved: true},
			{EdgeID: "e2", FromCanonicalID: kOblB.CanonicalID(), ToCanonicalID: kOblA.CanonicalID(), FromKey: kOblB, ToKey: kOblA, EdgeKind: "obligation_depends_on", Resolved: true},

			{EdgeID: "e3", FromCanonicalID: kOblB.CanonicalID(), ToCanonicalID: kGhost.CanonicalID(), FromKey: kOblB, ToKey: kGhost, EdgeKind: "obligation_depends_on", Resolved: false},

			{EdgeID: "e4", FromCanonicalID: kOblContra.CanonicalID(), ToCanonicalID: kDecRev.CanonicalID(), FromKey: kOblContra, ToKey: kDecRev, EdgeKind: "governed_by", Resolved: true},
		},
	}

	cov := BuildSceneIntentCoverage(sc)
	if cov.IntentProvenance.OriginalIntent != "Original human prompt intent" || cov.IntentProvenance.AcceptedIntent != "Accepted governed plan intent" {
		t.Fatalf("expected governance.json original/accepted intent provenance, got %+v", cov.IntentProvenance)
	}
	if len(cov.Graph.Cycles) == 0 {
		t.Fatalf("expected cycle between OB-A and OB-B to be detected")
	}
	if len(cov.Graph.UnresolvedReferences) == 0 {
		t.Fatalf("expected unresolved references for dangling edge and missing required proof")
	}

	byID := map[string]snapshot.ObligationCoverageRow{}
	for _, r := range cov.Obligations {
		byID[r.ID] = r
	}
	if byID["OB-A"].CoverageState != snapshot.CoverageStateProven {
		t.Fatalf("expected OB-A to be proven, got %q (gaps=%v)", byID["OB-A"].CoverageState, byID["OB-A"].GapStates)
	}
	if byID["OB-B"].CoverageState == snapshot.CoverageStateProven {
		t.Fatalf("approval-only + unimplemented OB-B must NEVER be proven")
	}
	if !slices.Contains(byID["OB-B"].GapStates, snapshot.CoverageStateMissingImpl) || !slices.Contains(byID["OB-B"].GapStates, snapshot.CoverageStateUnresolvedRef) {
		t.Fatalf("expected missing_implementation and unresolved_reference on OB-B, got %v", byID["OB-B"].GapStates)
	}
	if !slices.Contains(byID["OB-STALE"].GapStates, snapshot.CoverageStateStale) {
		t.Fatalf("expected stale on OB-STALE, got %v", byID["OB-STALE"].GapStates)
	}
	if byID["OB-CONTRA"].CoverageState != snapshot.CoverageStateContradicted {
		t.Fatalf("expected contradicted on OB-CONTRA, got %q (gaps=%v)", byID["OB-CONTRA"].CoverageState, byID["OB-CONTRA"].GapStates)
	}

	sc.Collections = append(sc.Collections, CollectionCoverage{
		Table: "obligations", RepoScope: repo, Coverage: CoverageTruncated, TotalRows: 500, ReturnedRows: 100, Truncated: true,
	})
	covTrunc := BuildSceneIntentCoverage(sc)
	if !covTrunc.Observation.IncompleteDenominators || covTrunc.Summary.DenominatorKnown || covTrunc.Summary.AuthoritativeRatio != nil {
		t.Fatalf("truncated obligations table must disclose incomplete denominator and suppress synthetic ratio: %+v", covTrunc.Summary)
	}
}
