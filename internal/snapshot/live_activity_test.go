package snapshot

import (
	"errors"
	"strings"
	"testing"
	"time"
)

func TestLiveActivityDeterministicIdentitiesAndFilterStability(t *testing.T) {
	base := time.Date(2026, 12, 11, 5, 0, 0, 0, time.UTC)
	fullA := FixtureLiveActivity(ActivityQuery{Now: base, Limit: 100})
	fullB := FixtureLiveActivity(ActivityQuery{Now: base, Limit: 100})

	if fullA.SchemaVersion != LiveActivitySchemaVersion {
		t.Fatalf("unexpected schema version: %q", fullA.SchemaVersion)
	}
	if !fullA.ReadOnly || !fullA.Source.ReadOnly {
		t.Fatalf("live activity must be strictly read-only")
	}
	if fullA.Source.SourceIdentity == "" || fullA.Source.SourceIdentity != fullB.Source.SourceIdentity {
		t.Fatalf("source_identity not deterministic: %q vs %q", fullA.Source.SourceIdentity, fullB.Source.SourceIdentity)
	}
	if fullA.Source.SourceDigest != fullB.Source.SourceDigest {
		t.Fatalf("source_digest not deterministic: %q vs %q", fullA.Source.SourceDigest, fullB.Source.SourceDigest)
	}
	if fullA.Window.SnapshotDigest != fullB.Window.SnapshotDigest {
		t.Fatalf("snapshot_digest not deterministic: %q vs %q", fullA.Window.SnapshotDigest, fullB.Window.SnapshotDigest)
	}

	byRecord := make(map[string]string, len(fullA.Events))
	for _, ev := range fullA.Events {
		if !strings.HasPrefix(ev.EventIdentity, "evid:") {
			t.Fatalf("invalid event_identity prefix: %q", ev.EventIdentity)
		}
		if ev.SourceIdentity != fullA.Source.SourceIdentity {
			t.Fatalf("event source_identity mismatch: %q vs %q", ev.SourceIdentity, fullA.Source.SourceIdentity)
		}
		byRecord[ev.Origin+":"+ev.RecordID] = ev.EventIdentity
	}

	filtered := FixtureLiveActivity(ActivityQuery{
		Now:   base,
		Kinds: []string{"action_ledger"},
		Agent: "agent-vega",
		Limit: 50,
	})
	if filtered.Source.SourceIdentity != fullA.Source.SourceIdentity {
		t.Fatalf("source_identity drifted under filters: %q vs %q", filtered.Source.SourceIdentity, fullA.Source.SourceIdentity)
	}
	if len(filtered.Events) == 0 {
		t.Fatalf("expected action_ledger events for agent-vega")
	}
	for _, ev := range filtered.Events {
		want := byRecord[ev.Origin+":"+ev.RecordID]
		if ev.EventIdentity != want {
			t.Fatalf("event_identity changed under filter for %s: got %q want %q", ev.RecordID, ev.EventIdentity, want)
		}
	}
}

func TestLiveActivityMissingObjectiveExplicitUnknownAndFactSeparation(t *testing.T) {
	base := time.Date(2026, 12, 11, 5, 0, 0, 0, time.UTC)
	resp := FixtureLiveActivity(ActivityQuery{Now: base, Limit: 50})

	var foundUnknown, foundRecorded bool
	for _, obj := range resp.Objectives {
		if obj.Hypotheses == nil {
			t.Fatalf("agent %s hypotheses slice must be non-nil for clean observed-vs-hypothesis contract", obj.AgentID)
		}
		if len(obj.Hypotheses) != 0 {
			t.Fatalf("agent %s must not fabricate hypotheses from unrecorded internal thought: %+v", obj.AgentID, obj.Hypotheses)
		}
		if obj.AgentID == "agent-nova" {
			foundUnknown = true
			if obj.ObjectiveStatus != "unknown" || obj.Objective != "unknown" {
				t.Fatalf("agent-nova without recorded task must have unknown objective, got status=%q obj=%q", obj.ObjectiveStatus, obj.Objective)
			}
			if !strings.Contains(strings.ToLower(obj.EpistemicNotice), "not observable") {
				t.Fatalf("expected explicit epistemic notice on unknown objective, got %q", obj.EpistemicNotice)
			}
		}
		if obj.AgentID == "agent-vega" {
			foundRecorded = true
			if obj.ObjectiveStatus != "recorded" || obj.Objective == "unknown" || obj.ObjectiveTaskID != "feat_01dm_migr02" {
				t.Fatalf("agent-vega should expose recorded task objective, got %+v", obj)
			}
			if len(obj.ObservedFacts) == 0 {
				t.Fatalf("agent-vega should carry source-grounded observed_facts")
			}
		}
	}
	if !foundUnknown || !foundRecorded {
		t.Fatalf("expected both unknown and recorded objectives in fixture (foundUnknown=%v foundRecorded=%v)", foundUnknown, foundRecorded)
	}
	if resp.Dimensions.UnknownObjectiveAgents < 1 {
		t.Fatalf("expected unknown_objective_agents >= 1, got %d", resp.Dimensions.UnknownObjectiveAgents)
	}
}

func TestLiveActivityActionLedgerReplayTruthfulnessAndAnomalies(t *testing.T) {
	base := time.Date(2026, 12, 11, 5, 0, 0, 0, time.UTC)
	resp := FixtureLiveActivity(ActivityQuery{Now: base, Kinds: []string{"action_ledger"}, Limit: 50})

	var sawDenied, sawCompleted, sawTimeoutUnknown, sawOutOfOrder bool
	for _, ev := range resp.Events {
		if ev.ActionLedger == nil {
			t.Fatalf("action_ledger event %s missing action_ledger detail", ev.RecordID)
		}
		al := ev.ActionLedger
		if al.ReceiptRef == "" || al.IdempotencyKey == "" || al.CausalParentID == "" || al.CustodyIdentity == "" {
			t.Fatalf("action_ledger event %s missing causal/receipt fields: %+v", ev.RecordID, al)
		}
		switch ev.RecordID {
		case "action_admission_decision:act_denied_01":
			sawDenied = true
			if al.ActionState != "denied" || al.EffectOutcome != "denied" {
				t.Fatalf("denied action mismatch: %+v", al)
			}
		case "action_execution_witness:act_completed_02":
			sawCompleted = true
			if al.ActionState != "completed" || al.EffectOutcome != "completed" {
				t.Fatalf("completed action mismatch: %+v", al)
			}
		case "action_reconcile_receipt:act_timeout_03":
			sawTimeoutUnknown = true
			if al.ActionState != "admitted" || al.EffectOutcome != "unknown" || !al.Interrupted {
				t.Fatalf("admitted timeout action must remain effect_outcome=unknown, got %+v", al)
			}
			if !containsStr(ev.Anomalies, "admission_without_effect") || !containsStr(ev.Anomalies, "interrupted_process") {
				t.Fatalf("timeout action missing expected anomalies: %v", ev.Anomalies)
			}
		case "action_execution_witness:act_ooo_04":
			sawOutOfOrder = true
			if !al.OutOfOrder || !containsStr(ev.Anomalies, "out_of_order_delivery") {
				t.Fatalf("out-of-order action must be flagged, got ledger=%+v anomalies=%v", al, ev.Anomalies)
			}
		}
	}
	if !sawDenied || !sawCompleted || !sawTimeoutUnknown || !sawOutOfOrder {
		t.Fatalf("replay fixture missing required action states: denied=%v completed=%v timeout=%v ooo=%v",
			sawDenied, sawCompleted, sawTimeoutUnknown, sawOutOfOrder)
	}

	norm := NormalizeActionLedgerDetail(&ActionLedgerDetail{
		ActionState:   "admitted",
		EffectOutcome: "completed",
	})
	if norm.EffectOutcome != "unknown" {
		t.Fatalf("admitted record must NEVER report effect_outcome=completed; got %q", norm.EffectOutcome)
	}
}

func TestLiveActivityPaginationReplayAndFreezeImmutability(t *testing.T) {
	base := time.Date(2026, 12, 11, 5, 0, 0, 0, time.UTC)
	ts := func(d time.Duration) string { return base.Add(d).Format(time.RFC3339) }

	input := LiveActivityInput{
		Source: Source{
			Mode:       "local_sqlite",
			Repository: "DecapodLabs/darkmatter",
			CheckoutID: "chk-local-1",
			Freshness:  "live",
			Watermark:  "seq:5",
			ReadOnly:   true,
		},
		Tasks: []Task{
			{ID: "t1", Title: "Initial task", Status: "in_progress", AssignedTo: "agent-a", CreatedAt: ts(-30 * time.Minute), UpdatedAt: ts(-5 * time.Minute)},
		},
		RawEvents: []RawActivityEvent{
			{Origin: "events", RecordID: "e1", Stream: "work", Seq: 1, RecordedAt: ts(-20 * time.Minute), EventType: "task.claimed", Actor: "agent-a", TaskID: "t1", Summary: "Claimed t1"},
			{Origin: "events", RecordID: "e2", Stream: "governance", Seq: 2, RecordedAt: ts(-15 * time.Minute), EventType: "consultation.recorded", Actor: "agent-a", TaskID: "t1", Summary: "Consulted core/DECAPOD"},
			{Origin: "events", RecordID: "e3", Stream: "work", Seq: 4, RecordedAt: ts(-10 * time.Minute), EventType: "task.handoff", Actor: "agent-a", TargetAgent: "agent-b", TaskID: "t1", Summary: "Handed off to agent-b"},

			{Origin: "events", RecordID: "e2", Stream: "governance", Seq: 2, RecordedAt: ts(-15 * time.Minute), EventType: "consultation.recorded", Actor: "agent-a", TaskID: "t1", Summary: "Consulted core/DECAPOD"},
		},
	}

	seen := map[string]bool{}
	var collected []string
	cursor := ""
	for page := 0; page < 10; page++ {
		resp, err := BuildLiveActivity(input, ActivityQuery{Now: base, Limit: 2, Cursor: cursor})
		if err != nil {
			t.Fatalf("page %d error: %v", page, err)
		}
		for _, ev := range resp.Events {
			if seen[ev.EventIdentity] {
				t.Fatalf("duplicate event_identity across pagination: %s", ev.EventIdentity)
			}
			seen[ev.EventIdentity] = true
			collected = append(collected, ev.RecordID)
		}
		if !resp.Window.HasMore {
			break
		}
		cursor = resp.Window.NextCursor
	}
	if len(collected) != 3 {
		t.Fatalf("expected 3 unique canonical events across pagination, got %d (%v)", len(collected), collected)
	}

	freezeAt := base.Add(-8 * time.Minute)
	frozenBefore, err := BuildLiveActivity(input, ActivityQuery{Now: base, FreezeAt: freezeAt, Limit: 50})
	if err != nil {
		t.Fatalf("frozenBefore error: %v", err)
	}
	if !frozenBefore.Window.Frozen {
		t.Fatalf("expected frozen=true")
	}

	liveRespBefore, err := BuildLiveActivity(input, ActivityQuery{Now: base, Limit: 50})
	if err != nil {
		t.Fatalf("liveRespBefore error: %v", err)
	}
	resumeCursor := liveRespBefore.Window.ResumeCursor
	if !strings.HasPrefix(resumeCursor, "after:v1:") {
		t.Fatalf("expected after:v1: resume cursor, got %q", resumeCursor)
	}

	input.Tasks = append(input.Tasks, Task{
		ID: "t2", Title: "Post-freeze task", Status: "in_progress", AssignedTo: "agent-c", CreatedAt: ts(-2 * time.Minute), UpdatedAt: ts(-1 * time.Minute),
	})
	input.RawEvents = append(input.RawEvents,
		RawActivityEvent{Origin: "events", RecordID: "e4", Stream: "work", Seq: 5, RecordedAt: ts(-4 * time.Minute), EventType: "task.unblocked", Actor: "agent-b", TaskID: "t1", Summary: "Unblocked t1"},
		RawActivityEvent{Origin: "events", RecordID: "e5", Stream: "proof", Seq: 6, RecordedAt: ts(-1 * time.Minute), EventType: "proof.verified", Actor: "agent-b", TaskID: "t1", Summary: "Verified t1"},
	)

	frozenAfter, err := BuildLiveActivity(input, ActivityQuery{Now: base.Add(5 * time.Minute), FreezeAt: freezeAt, Limit: 50})
	if err != nil {
		t.Fatalf("frozenAfter error: %v", err)
	}
	if frozenAfter.Window.SnapshotDigest != frozenBefore.Window.SnapshotDigest {
		t.Fatalf("live writes mutated frozen snapshot digest: before=%s after=%s", frozenBefore.Window.SnapshotDigest, frozenAfter.Window.SnapshotDigest)
	}
	if len(frozenAfter.Events) != len(frozenBefore.Events) {
		t.Fatalf("live writes mutated frozen event count: before=%d after=%d", len(frozenBefore.Events), len(frozenAfter.Events))
	}
	if frozenAfter.Source.Watermark != frozenBefore.Source.Watermark {
		t.Fatalf("frozen watermark changed: before=%q after=%q", frozenBefore.Source.Watermark, frozenAfter.Source.Watermark)
	}

	delta, err := BuildLiveActivity(input, ActivityQuery{Now: base, Cursor: resumeCursor, Limit: 50})
	if err != nil {
		t.Fatalf("resume cursor query error: %v", err)
	}
	if len(delta.Events) != 2 || delta.Events[0].RecordID != "e5" || delta.Events[1].RecordID != "e4" {
		t.Fatalf("unexpected delta events after resume cursor: %+v", delta.Events)
	}
}

func TestLiveActivityValidationRejectsInvalidCursorsWindowsAndKinds(t *testing.T) {
	base := time.Date(2026, 12, 11, 5, 0, 0, 0, time.UTC)
	if _, err := DecodeActivityCursor("bad-cursor"); !errors.Is(err, ErrInvalidCursor) {
		t.Fatalf("expected ErrInvalidCursor, got %v", err)
	}
	if _, err := DecodeActivityCursor("page:v1:10:1:evid:NOTHEX000000000000000000"); !errors.Is(err, ErrInvalidCursor) {
		t.Fatalf("expected ErrInvalidCursor on non-hex identity, got %v", err)
	}
	if _, err := ParseActivityKinds("consultation,bogus_kind"); !errors.Is(err, ErrInvalidKind) {
		t.Fatalf("expected ErrInvalidKind, got %v", err)
	}
	if _, err := BuildLiveActivity(LiveActivityInput{}, ActivityQuery{
		Since: base,
		Until: base.Add(-1 * time.Minute),
	}); !errors.Is(err, ErrInvalidTimeWindow) {
		t.Fatalf("expected ErrInvalidTimeWindow, got %v", err)
	}
}

func TestLiveActivityPulseSignalsKeepDimensionsIndependent(t *testing.T) {
	base := time.Date(2026, 12, 11, 5, 0, 0, 0, time.UTC)
	resp := FixtureLiveActivity(ActivityQuery{Now: base, Limit: 50})

	if len(resp.Signals) == 0 {
		t.Fatalf("expected compact v4 Pulse signals in fixture")
	}
	for _, sig := range resp.Signals {
		if sig.TimeWindow == "" || sig.Denominator < sig.Numerator || len(sig.ProvenanceRefs) == 0 || sig.Uncertainty == "" {
			t.Fatalf("signal %s missing required v4 provenance/denominator/uncertainty fields: %+v", sig.SignalID, sig)
		}
		switch sig.Dimension {
		case "activity", "completion", "assurance", "human_attention":
		default:
			t.Fatalf("signal %s has invalid dimension %q", sig.SignalID, sig.Dimension)
		}
	}
}

func containsStr(slice []string, target string) bool {
	for _, s := range slice {
		if s == target {
			return true
		}
	}
	return false
}
