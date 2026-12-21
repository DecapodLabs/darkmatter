package snapshot

import (
	"fmt"
	"testing"
	"time"
)

// A day of synthetic Git observations. The proof ledger is independent of
// commit count. Count an objective once, across checkout and session boundaries.
func TestFleetActivityDay(t *testing.T) {
	start := time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)
	source := Source{Mode: "fixture", Repository: "example/project", CheckoutID: "clone-a", Freshness: "live", ReadOnly: true}
	input := LiveActivityInput{Source: source}
	heads := map[string]string{}
	proofs := map[string]Proof{}
	for i := 0; i < 4000; i++ {
		id := fmt.Sprintf("objective-%03d", i/4)
		sha := fmt.Sprintf("%040x", i+1)
		event := RawActivityEvent{Origin: "git", RecordID: sha, Seq: int64(i + 1), RecordedAt: start.Add(time.Duration(i) * 20 * time.Second).Format(time.RFC3339),
			EventType:    []string{"execution.commit", "execution.retry", "execution.revert", "execution.merge"}[i%4],
			ObjectiveRef: id, Actor: fmt.Sprintf("host-%d/session-%d", i%2, i/99), WorktreeID: fmt.Sprintf("tree-%d", i%3), ProvenanceRefs: []string{"commit:" + sha}}
		input.RawEvents = append(input.RawEvents, event)
		heads[id] = sha
		if i%4 == 3 {
			p := Proof{Kind: "governance_receipt", ReceiptID: "receipt:" + id, CandidateSHA: sha, Status: "passed"}
			switch (i / 4) % 5 {
			case 0:
				continue
			case 1:
				p.CandidateSHA = input.RawEvents[i-1].RecordID
			case 2:
				p.Revoked = true
			}
			proofs[id] = p
		}
	}
	for _, kind := range []string{"handoff", "heartbeat", "validation.run"} {
		input.RawEvents = append(input.RawEvents, RawActivityEvent{Origin: "events", EventType: kind, RecordID: kind, RecordedAt: start.Format(time.RFC3339), Seq: int64(len(input.RawEvents) + 1)})
	}
	inspect := func(input LiveActivityInput, cutoff time.Time, credited map[string]bool) map[string]int {
		t.Helper()
		query := ActivityQuery{FreezeAt: cutoff, Limit: MaxActivityLimit}
		counts := map[string]int{}
		seen := map[string]bool{}
		for page := 0; ; page++ {
			if page > 8 {
				t.Fatal("cursor did not terminate")
			}
			r, err := BuildLiveActivity(input, query)
			if err != nil {
				t.Fatal(err)
			}
			for _, e := range r.Events {
				if seen[e.EventIdentity] {
					t.Fatal("duplicate across pages")
				}
				seen[e.EventIdentity] = true
				counts[e.ActivityKind]++
				if e.Origin != "git" {
					continue
				}
				if e.WorktreeID == "" || e.Actor == "unknown" || len(e.ProvenanceRefs) != 2 || e.ProvenanceRefs[1] != "commit:"+e.RecordID {
					t.Fatalf("lost attribution %v", e)
				}
				counts[e.EventType]++
				if heads[e.ObjectiveRef] != e.RecordID {
					continue
				}
				if credited[e.ObjectiveRef] {
					continue
				}
				credited[e.ObjectiveRef] = true
				counts["final"]++
				if p, ok := proofs[e.ObjectiveRef]; ok && evaluateSnapshotProofApplicability(p, e.RecordID, "live", false, true) == ApplicabilityApplicable {
					counts["verified"]++
				}
			}
			if !r.Window.HasMore {
				return counts
			}
			query.Cursor = r.Window.NextCursor
		}
	}
	credited := map[string]bool{}
	day := inspect(input, start.Add(24*time.Hour), credited)
	clone := input
	clone.Source.CheckoutID = "clone-b"
	clone.RawEvents = input.RawEvents[:100]
	if again := inspect(clone, start.Add(24*time.Hour), credited); again["action_ledger"] != 100 || again["final"] != 0 || again["verified"] != 0 {
		t.Fatal(again)
	}
	for kind, want := range map[string]int{"action_ledger": 4000, "execution.retry": 1000, "execution.revert": 1000, "execution.merge": 1000, "final": 1000, "verified": 400, "handoff": 1, "heartbeat": 1, "validation": 1} {
		if day[kind] != want {
			t.Fatalf("%s expected %d in %v", kind, want, day)
		}
	}
	if early := inspect(input, start.Add(39*time.Second), map[string]bool{}); early["final"] != 0 || early["action_ledger"] != 2 {
		t.Fatal(early)
	}
	a, _ := ComputeSourceIdentity(source.Mode, source.Repository, source.CheckoutID)
	b, _ := ComputeSourceIdentity(source.Mode, source.Repository, "clone-b")
	if a == b {
		t.Fatal("clone identity collision")
	}
	for _, p := range proofs {
		if evaluateSnapshotProofApplicability(p, p.CandidateSHA, "live", false, false) == ApplicabilityApplicable {
			t.Fatal("out-of-scope proof credited")
		}
	}
	t.Logf("synthetic day %v unresolved=%d; human effort and cached input unavailable", day, day["final"]-day["verified"])
}

// Queue intervals, active review and proof are separate observations.
// Synthetic minutes test accounting only. A missing observation stays missing.
func TestObjectiveAcceptanceCost(t *testing.T) {
	type change struct {
		queueMinutes  int
		reviewMinutes *int
		clarification bool
		checks        []Proof
	}
	minutes := func(n int) *int { return &n }
	head := "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"
	prior := "bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb"
	pass := Proof{Kind: "governance_receipt", CandidateSHA: head, ReceiptID: "final", Status: "passed"}
	old := Proof{Kind: "governance_receipt", CandidateSHA: prior, ReceiptID: "prior", Status: "passed"}
	retry := old
	retry.ReceiptID = "retry"
	for _, tc := range []struct {
		name                                string
		changes                             []change
		reviewerRequired                    bool
		wantAccepted                        bool
		wantQueue, wantReturns, wantRepeats int
		wantActive                          *int
	}{
		{"single", []change{{15, minutes(6), false, []Proof{pass}}}, false, true, 15, 0, 0, minutes(6)},
		{"split", []change{{5, minutes(2), true, []Proof{old}}, {7, minutes(3), false, []Proof{old, retry}}, {8, minutes(4), false, []Proof{pass}}}, false, true, 20, 1, 2, minutes(9)},
		{"automated", []change{{15, nil, false, []Proof{pass}}}, false, true, 15, 0, 0, nil},
		{"missing required reviewer", []change{{15, nil, false, []Proof{pass}}}, true, false, 15, 0, 0, nil},
		{"stale", []change{{15, minutes(6), false, []Proof{old}}}, false, false, 15, 0, 0, minutes(6)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			queue, active, returns, runs := 0, 0, 0, 0
			complete := true
			seen := map[string]bool{}
			var final Proof
			for _, pr := range tc.changes {
				queue += pr.queueMinutes
				if pr.reviewMinutes == nil {
					complete = false
				} else {
					active += *pr.reviewMinutes
				}
				if pr.clarification {
					returns++
				}
				for _, p := range pr.checks {
					if seen[p.ReceiptID] {
						continue
					}
					seen[p.ReceiptID] = true
					runs++
					final = p
				}
			}
			// No signed reviewer approvals in these fixtures, even when time is observed.
			accepted := !tc.reviewerRequired && evaluateSnapshotProofApplicability(final, head, "live", false, true) == ApplicabilityApplicable
			if accepted != tc.wantAccepted || queue != tc.wantQueue || returns != tc.wantReturns || runs-1 != tc.wantRepeats || complete != (tc.wantActive != nil) || (complete && active != *tc.wantActive) {
				t.Fatalf("queue=%d complete=%v active=%d returns=%d checks=%d accepted=%v", queue, complete, active, returns, runs, accepted)
			}
		})
	}
}
