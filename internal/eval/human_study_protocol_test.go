package eval

import "testing"

func TestHumanComprehensionStudyProtocol(t *testing.T) {
	p := DefaultHumanComprehensionStudyProtocol()
	if p.SchemaVersion != "darkmatter.human_comprehension_protocol.v1" {
		t.Fatalf("unexpected schema version: %q", p.SchemaVersion)
	}
	if p.StudyStatus != "not_yet_run" {
		t.Fatalf("unmeasured study must remain not_yet_run, got %q", p.StudyStatus)
	}
	if p.ParticipantCount != 0 || p.FabricatedResults {
		t.Fatalf("must not fabricate participant results: count=%d fabricated=%v", p.ParticipantCount, p.FabricatedResults)
	}
	if len(p.ComparisonArms) != 3 {
		t.Fatalf("expected 3 comparison arms, got %d", len(p.ComparisonArms))
	}
}
