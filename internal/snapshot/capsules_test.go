package snapshot

import (
	"fmt"
	"reflect"
	"slices"
	"testing"
)

func TestEvolutionCapsulesKeepExplicitIntentAndUnclassifiedEvidence(t *testing.T) {
	observation := Snapshot{
		GeneratedAt: "2026-12-08T12:00:00Z",
		Source: Source{
			Repository: "DecapodLabs/fixture", HeadSHA: "1234", Watermark: "52", Freshness: "live",
		},
		Tasks: []Task{
			{ID: "task-alpha", Title: "Add a retention policy", IntentAnchor: "intent:retention", Component: "internal/store", Status: "done"},
			{ID: "task-beta", Title: "Verify the retention window", IntentAnchor: "intent:retention", Component: "internal/store", Status: "blocked"},
			{ID: "intent:retention", Title: "Unrelated repair", Component: "internal/store", Status: "closed"},
		},
		Knowledge: []KnowledgeItem{
			{ID: "intent:retention", Title: "Retain recent records", Kind: "intent"},
			{ID: "obligation:window", Provenance: "intent:retention", Kind: "obligation", Status: "unmet"},
		},
		Proofs: []Proof{
			{ID: "record:verified", Kind: "task_verification", TargetRef: "task-alpha", Status: "verified"},
			{ID: "record:ambiguous", Kind: "proof_event", TargetRef: "intent:retention"},
			{ID: "record:approval", Kind: "approval", TargetRef: "task-alpha"},
		},
		Workspaces: []Workspace{{ID: "workspace:one", TaskID: "task-beta", Branch: "agent/retention"}},
	}
	for i := range 52 {
		event := Event{EventID: fmt.Sprintf("event:%02d", i), Seq: int64(i + 1)}
		if i < 48 {
			event.TaskID = "task-alpha"
		}
		observation.Events = append(observation.Events, event)
	}
	observation.RecomputeSummary(120)
	first := observation.Capsules
	if len(first.Items) != 2 || len(first.UnclassifiedEvents) != 4 || len(first.UnclassifiedProofs) != 2 {
		t.Fatalf("unexpected grouping: %+v", first)
	}
	capsule := first.Items[0]
	if capsule.Title != "Retain recent records" || capsule.State != "observed" ||
		capsule.BlockedTasks != 1 || capsule.CompletedTasks != 1 ||
		len(capsule.EventIDs) != 48 || len(capsule.TaskIDs) != 2 || len(capsule.Components) != 1 ||
		!slices.Equal(capsule.ProofIDs, []string{"record:verified"}) ||
		!slices.Equal(capsule.ObligationIDs, []string{"obligation:window"}) ||
		!slices.Equal(capsule.WorkspaceIDs, []string{"workspace:one"}) {
		t.Fatalf("unexpected intent capsule: %+v", capsule)
	}
	if first.Items[1].State != "closed" || first.Items[1].CompletedTasks != 0 {
		t.Fatalf("closed work was counted as completed: %+v", first.Items[1])
	}

	slices.Reverse(observation.Tasks)
	slices.Reverse(observation.Proofs)
	slices.Reverse(observation.Knowledge)
	slices.Reverse(observation.Events)
	observation.BuildEvolutionCapsules()
	if !reflect.DeepEqual(observation.Capsules, first) {
		t.Fatal("reordering snapshot records changed capsule grouping")
	}
	observation.Source.Watermark = "53"
	observation.Source.HeadSHA = "5678"
	observation.Source.Freshness = "stale"
	observation.BuildEvolutionCapsules()
	if observation.Capsules.Items[0].ID != capsule.ID || observation.Capsules.Items[0].State != "stale" ||
		observation.Capsules.Observation.Watermark != "53" || observation.Capsules.Observation.ObservedHead != "5678" {
		t.Fatalf("identity or source scope drifted after refresh: %+v", observation.Capsules)
	}
}

func TestEvolutionCapsulesKeepDifferingRecordedCaptions(t *testing.T) {
	const intent = "intent:retention"
	s := Snapshot{
		Source: Source{Repository: "fixture", Freshness: "live"},
		Tasks:  []Task{{ID: "task_alpha", Title: "Recorded implementation activity", IntentAnchor: intent, Status: "done"}},
		Knowledge: []KnowledgeItem{
			{ID: intent, Kind: "commitment", Title: "Retain recent records"},
			{ID: intent, Kind: "intent", Title: "Clear recorded data"},
			{ID: intent, Kind: "intent", Title: " Retain recent records "},
			{ID: "intent:other", Kind: "intent", Title: "Unrelated caption"},
		},
		Proofs: []Proof{{ID: "check_one", Kind: "task_verification", TargetRef: "task_alpha", Status: "verified"}},
	}
	s.BuildEvolutionCapsules()
	first := s.Capsules.Items[0]
	if first.Title != "Intent retention" || !slices.Equal(first.RecordedCaptions, []string{"Clear recorded data", "Retain recent records"}) ||
		first.State != "evidence_pending" || !slices.Equal(first.ProofIDs, []string{"check_one"}) {
		t.Fatalf("differing captions changed title scope or assurance: %+v", first)
	}
	slices.Reverse(s.Knowledge)
	s.BuildEvolutionCapsules()
	if !reflect.DeepEqual(s.Capsules.Items[0], first) {
		t.Fatal("caption conflict changed when input ordering changed")
	}
	s.Knowledge = s.Knowledge[:2]
	s.BuildEvolutionCapsules()
	resolved := s.Capsules.Items[0]
	if resolved.ID != first.ID || resolved.Title != "Retain recent records" || len(resolved.RecordedCaptions) != 0 ||
		resolved.State != first.State || !slices.Equal(resolved.ProofIDs, first.ProofIDs) {
		t.Fatalf("single recorded caption changed capsule identity or evidence: %+v", resolved)
	}
}
