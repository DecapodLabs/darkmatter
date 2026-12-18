package scene

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/DecapodLabs/darkmatter/internal/snapshot"
)

func TestFixtureSceneEmitsContradictedCapsuleCaptionsWithoutConfidentVerbs(t *testing.T) {
	sc := FixtureScene()
	if len(sc.CapsuleCaptions) == 0 {
		t.Fatal("expected FixtureScene to populate CapsuleCaptions")
	}
	foundContradicted := false
	for _, cap := range sc.CapsuleCaptions {
		if cap.SchemaVersion != snapshot.CapsuleCaptionSchema {
			t.Fatalf("unexpected schema_version %q", cap.SchemaVersion)
		}
		if cap.Certainty.Tier == snapshot.TierKernelProven {
			t.Fatalf("fixture scene caption %s must not claim kernel_proven", cap.CapsuleID)
		}
		if cap.Certainty.Tier == snapshot.TierContradicted {
			foundContradicted = true
		}
		for _, text := range []string{
			cap.ShortText, cap.LongText,
			cap.Dimensions.WhatIsDifferent, cap.Dimensions.Why,
			cap.Dimensions.Impact, cap.Dimensions.CurrentCertainty, cap.Dimensions.RemainingWork,
		} {
			if word, bad := snapshot.ContainsDisallowedConfidentVerb(text); bad {
				t.Errorf("fixture caption %s emitted confident verb %q in %q", cap.CapsuleID, word, text)
			}
			if strings.ContainsRune(text, '\u2014') {
				t.Errorf("fixture caption %s contains U+2014 em-dash", cap.CapsuleID)
			}
		}
	}
	if !foundContradicted {
		t.Fatalf("expected FixtureScene lease_fence_mismatch finding to produce at least one contradicted caption, got %+v", sc.CapsuleCaptions)
	}

	raw, err := json.Marshal(sc)
	if err != nil {
		t.Fatalf("marshal scene: %v", err)
	}
	var roundTrip Scene
	if err := json.Unmarshal(raw, &roundTrip); err != nil {
		t.Fatalf("unmarshal scene: %v", err)
	}
	if len(roundTrip.CapsuleCaptions) != len(sc.CapsuleCaptions) {
		t.Fatalf("round-trip lost capsule captions: got %d, want %d", len(roundTrip.CapsuleCaptions), len(sc.CapsuleCaptions))
	}
}

func TestBuildSceneCapsuleCaptionsKernelProvenAndDowngrades(t *testing.T) {
	const headSHA = "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"
	const oldSHA = "bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb"
	const repo = "DecapodLabs/scene-test"

	makeScene := func(coverage CoverageState, matchesHead bool, candSHA string, revMismatch bool, addFenceFinding bool) Scene {
		kTask := RecordKey{Kind: "task", RepoScope: repo, ID: "T-1"}
		kVer := RecordKey{Kind: "task_verification", RepoScope: repo, ID: "V-1"}
		matched := matchesHead
		sc := Scene{
			SchemaVersion: SceneSchemaVersion,
			ObservedAt:    "2026-12-11T02:00:00Z",
			Source: ObservationSource{
				Mode:            "local_sqlite",
				RepoScope:       repo,
				RepositoryName:  "scene-test",
				ObservedHeadSHA: headSHA,
				ReadOnly:        true,
				Coverage:        coverage,
				SnapshotID:      "snap-1",
			},
			Entities: []SceneEntity{
				{
					Key: kTask, CanonicalID: kTask.CanonicalID(), Label: "Implement caption grammar",
					Stratum: StratumGrowth, Authority: AuthorityAuthoritativeOperational, Coverage: CoverageObserved,
					EpistemicState: "verified",
					TaskCustody:    &TaskCustodyDetails{IntentAnchor: "intent:captions", PrimaryCustody: "agent-a"},
					Fields:         map[string]any{"status": "done", "component": "internal/scene", "verification_state": "verified"},
				},
				{
					Key: kVer, CanonicalID: kVer.CanonicalID(), Label: "go test -race passed",
					Stratum: StratumLivingObject, Authority: AuthorityArtifactRef, Coverage: CoverageObserved,
					EpistemicState: "verified",
					CandidateBinding: &CandidateBinding{
						CandidateSHA:     candSHA,
						MatchesHeadSHA:   &matched,
						RevisionMismatch: revMismatch,
						BindingSource:    "task_verification.verification_artifacts",
					},
					Fields: map[string]any{"task_id": "T-1"},
				},
			},
			Edges: []SceneEdge{
				{
					EdgeID: "e1", FromCanonicalID: kVer.CanonicalID(), ToCanonicalID: kTask.CanonicalID(),
					FromKey: kVer, ToKey: kTask, EdgeKind: "verifies_task", Basis: BasisExplicitFK, Resolved: true,
				},
			},
		}
		if addFenceFinding {
			sc.Findings = append(sc.Findings, SceneFinding{
				FindingID:        "f1",
				RepoScope:        repo,
				Kind:             "lease_fence_mismatch",
				Severity:         "critical",
				Title:            "Lease generation mismatch on T-1",
				AffectedEntities: []string{kTask.CanonicalID()},
			})
		}
		BuildSceneCapsuleCaptions(&sc)
		return sc
	}

	proven := makeScene(CoverageObserved, true, headSHA, false, false)
	if len(proven.CapsuleCaptions) != 1 || proven.CapsuleCaptions[0].Certainty.Tier != snapshot.TierKernelProven {
		t.Fatalf("expected kernel_proven caption, got %+v", proven.CapsuleCaptions)
	}
	if !proven.CapsuleCaptions[0].Certainty.ConfidentVerbsAdmitted {
		t.Fatal("expected confident_verbs_admitted=true for kernel_proven scene caption")
	}
	foundCanonical := false
	for _, loc := range proven.CapsuleCaptions[0].EvidenceLocators {
		if loc.SourceRef == repo+"::task::T-1" {
			foundCanonical = true
		}
	}
	if !foundCanonical {
		t.Fatalf("expected canonical SourceRef locator in scene caption, got %+v", proven.CapsuleCaptions[0].EvidenceLocators)
	}

	staleHead := makeScene(CoverageObserved, false, oldSHA, false, false)
	if staleHead.CapsuleCaptions[0].Certainty.Tier == snapshot.TierKernelProven {
		t.Fatal("mismatched candidate SHA must downgrade kernel_proven")
	}
	if word, bad := snapshot.ContainsDisallowedConfidentVerb(staleHead.CapsuleCaptions[0].LongText); bad {
		t.Fatalf("mismatched candidate SHA emitted confident verb %q: %s", word, staleHead.CapsuleCaptions[0].LongText)
	}

	revMis := makeScene(CoverageObserved, true, headSHA, true, false)
	if revMis.CapsuleCaptions[0].Certainty.Tier != snapshot.TierContradicted {
		t.Fatalf("revision mismatch should yield contradicted, got %s", revMis.CapsuleCaptions[0].Certainty.Tier)
	}

	fence := makeScene(CoverageObserved, true, headSHA, false, true)
	if fence.CapsuleCaptions[0].Certainty.Tier != snapshot.TierContradicted {
		t.Fatalf("lease_fence_mismatch finding should yield contradicted, got %s", fence.CapsuleCaptions[0].Certainty.Tier)
	}
	if word, bad := snapshot.ContainsDisallowedConfidentVerb(fence.CapsuleCaptions[0].LongText); bad {
		t.Fatalf("fence contradiction emitted confident verb %q: %s", word, fence.CapsuleCaptions[0].LongText)
	}

	staleCov := makeScene(CoverageStale, true, headSHA, false, false)
	if staleCov.CapsuleCaptions[0].Certainty.Tier == snapshot.TierKernelProven {
		t.Fatal("stale coverage must downgrade kernel_proven")
	}

	missingCov := makeScene(CoverageMissing, true, headSHA, false, false)
	if missingCov.CapsuleCaptions[0].Certainty.Tier != snapshot.TierUnobserved {
		t.Fatalf("missing coverage should yield unobserved, got %s", missingCov.CapsuleCaptions[0].Certainty.Tier)
	}
}
