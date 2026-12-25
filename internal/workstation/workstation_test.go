package workstation

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/DecapodLabs/darkmatter/internal/terminal"
)

type stubRepoResolver map[string]string

func (s stubRepoResolver) ResolveRepoRoot(id string) (string, bool) {
	v, ok := s[id]
	return v, ok
}

func TestWorkspaceJournalContinuityRebootAndAccountIsolation120(t *testing.T) {
	dir := t.TempDir()
	repoA := t.TempDir()
	boot := "boot-session-1"
	store := NewJournalStore(dir).WithBootIDFunc(func() string { return boot })

	scopeA := JournalScope{LocalUserID: "eng-1", AccountID: "acct-a", CanonicalRepoRoot: repoA}

	// 1. Temporary hosted view MUST refuse save/load (#21/#120)
	tempScope := JournalScope{LocalUserID: "eng-1", AccountID: "acct-a", CanonicalRepoRoot: repoA, TemporaryView: true}
	if _, err := store.Save(WorkspaceJournalSnapshot{Scope: tempScope}); err != ErrJournalTemporaryDenied {
		t.Fatalf("expected ErrJournalTemporaryDenied, got %v", err)
	}

	// 2. Save live PTY + browser tab with secret query stripped
	mgr := terminal.NewManager(terminal.ManagerOptions{
		Enabled:      true,
		RepoResolver: stubRepoResolver{"alpha": repoA},
		DefaultShell: "/bin/sh",
	})
	defer mgr.Close()

	liveSess, err := mgr.Create(terminal.CreateRequest{
		RepoID:  "alpha",
		Command: "/bin/sh",
		Args:    []string{"-i"},
	})
	if err != nil {
		t.Fatalf("create live PTY: %v", err)
	}

	seqVal := uint64(88)
	saved, err := store.Save(WorkspaceJournalSnapshot{
		Scope:            scopeA,
		SelectedRepoID:   "alpha",
		SelectedRevision: "deadbeef1234",
		LayoutMode:       "split-horizontal",
		SplitRatio:       0.6,
		PinnedBriefingCursor: &PinnedBriefingCursor{
			SinceSeq:        &seqVal,
			SinceRevision:   "11112222",
			BaselineRef:     "baseline:overnight",
			WindowID:        "win-overnight-01",
			GrantsAuthority: true, // MUST be forced false!
		},
		Terminals: []PersistedTerminalMeta{
			{
				SessionID:        liveSess.Info(false).SessionID,
				Title:            "Live Shell",
				RepoID:           "alpha",
				AuthorityProfile: terminal.AuthorityTrustedLocalHumanShell,
				SavedState:       terminal.StateRunning,
				TranscriptStored: true, // MUST be forced false
			},
			{
				SessionID:        "pty_dead_governed",
				Title:            "Governed Task",
				RepoID:           "alpha",
				AuthorityProfile: terminal.AuthorityManagedAgentExecution,
				TaskID:           "todo_123",
				SavedState:       terminal.StateRunning,
			},
		},
		BrowserTabs: []PersistedBrowserTab{
			{TabID: "b1", Title: "Docs", URL: "https://decapodlabs.ai/docs/darkmatter/?token=secret123#frag"},
			{TabID: "b2", Title: "Evil", URL: "javascript:alert(1)"},
			{TabID: "b3", Title: "Loopback", URL: "http://127.0.0.1:3000/api"},
		},
	})
	if err != nil {
		t.Fatalf("Save journal: %v", err)
	}
	if saved.Terminals[0].TranscriptStored {
		t.Fatal("raw terminal transcripts must never be persisted by default")
	}
	if saved.PinnedBriefingCursor == nil || saved.PinnedBriefingCursor.GrantsAuthority || saved.PinnedBriefingCursor.WindowID != "win-overnight-01" || *saved.PinnedBriefingCursor.SinceSeq != 88 {
		t.Fatalf("expected sanitized PinnedBriefingCursor with GrantsAuthority=false, got %+v", saved.PinnedBriefingCursor)
	}
	if len(saved.BrowserTabs) != 1 || strings.Contains(saved.BrowserTabs[0].URL, "secret123") {
		t.Fatalf("expected sanitized single https browser tab without query/fragment, got %+v", saved.BrowserTabs)
	}

	// 3. Same boot: live PTY reconciles as live_reattachable, missing governed task as recoverable_governed_task
	restored, status, err := store.LoadAndReconcile(scopeA, mgr)
	if err != nil || status != "restored" || restored.RestoredAfterBoot {
		t.Fatalf("unexpected same-boot restore: status=%q err=%v rebooted=%v", status, err, restored.RestoredAfterBoot)
	}
	if restored.Terminals[0].ReconciledState != "live_reattachable" {
		t.Fatalf("expected live_reattachable, got %+v", restored.Terminals[0])
	}
	if restored.Terminals[1].ReconciledState != "recoverable_governed_task" {
		t.Fatalf("expected recoverable_governed_task, got %+v", restored.Terminals[1])
	}

	// 4. Simulated OS reboot: NEVER report running! Must reconcile as killed_after_reboot!
	boot = "boot-session-2"
	afterReboot, status2, err := store.LoadAndReconcile(scopeA, nil)
	if err != nil || status2 != "restored" || !afterReboot.RestoredAfterBoot || !afterReboot.ImplicitRerunBlock {
		t.Fatalf("expected reboot restore flags, got status=%q err=%v snap=%+v", status2, err, afterReboot)
	}
	for _, tm := range afterReboot.Terminals {
		if tm.ReconciledState != terminal.StateKilledAfterReboot {
			t.Fatalf("after OS reboot terminal must be killed_after_reboot (never running), got %+v", tm)
		}
	}

	// 5. Different account or different repo with same display name gets clean empty scope (zero leakage)
	scopeOtherAccount := JournalScope{LocalUserID: "eng-1", AccountID: "acct-b", CanonicalRepoRoot: repoA}
	otherSnap, otherStatus, err := store.LoadAndReconcile(scopeOtherAccount, nil)
	if err != nil || otherStatus != "empty" || len(otherSnap.Terminals) != 0 {
		t.Fatalf("other account must not see acct-a state, got status=%q snap=%+v", otherStatus, otherSnap)
	}

	// 6. Corrupted JSON recovers cleanly without crashing
	corruptPath := filepath.Join(dir, scopeA.StorageKey()+".json")
	if err := os.WriteFile(corruptPath, []byte(`{"schema_version": truncated`), 0o600); err != nil {
		t.Fatal(err)
	}
	_, corrStatus, err := store.LoadAndReconcile(scopeA, nil)
	if err != nil || corrStatus != "corrupted" {
		t.Fatalf("expected graceful corrupted status, got status=%q err=%v", corrStatus, err)
	}
}

func TestWorkloadReconcilerLifecycleOrphanAndNoBlindRetry125(t *testing.T) {
	repoDir := t.TempDir()
	mgr := terminal.NewManager(terminal.ManagerOptions{
		Enabled:      true,
		RepoResolver: stubRepoResolver{"alpha": repoDir},
		DefaultShell: "/bin/sh",
	})
	defer mgr.Close()

	sess, err := mgr.Create(terminal.CreateRequest{RepoID: "alpha", Command: "/bin/sh", Args: []string{"-i"}})
	if err != nil {
		t.Fatal(err)
	}

	rec := NewWorkloadReconciler()
	st, err := rec.Register(WorkloadSpec{
		WorkloadID:              "wl-1",
		SessionID:               sess.Info(false).SessionID,
		RepoID:                  "alpha",
		TaskID:                  "todo-1",
		RevisionSHA:             "abc123",
		Kind:                    "local_human_shell",
		AuthorityProfile:        terminal.AuthorityTrustedLocalHumanShell,
		DesiredState:            DesiredRunning,
		RestartPolicy:           RestartOnFailureSafe,
		MaxRetries:              2,
		AmbiguousExternalEffect: true,
	})
	if err != nil {
		t.Fatal(err)
	}
	if st.GrantsAuthority || st.EstablishesVerifiedCompletion {
		t.Fatal("workload reconciler must never grant authority or establish verified completion")
	}

	// Out-of-order / duplicate event ignored
	if _, applied := rec.ApplyEvent(LifecycleEvent{WorkloadID: "wl-1", Seq: 5, ObservedState: ObservedRunning}); !applied {
		t.Fatal("seq 5 should apply")
	}
	if _, applied := rec.ApplyEvent(LifecycleEvent{WorkloadID: "wl-1", Seq: 3, ObservedState: ObservedFailed}); applied {
		t.Fatal("out-of-order seq 3 must be ignored")
	}

	// Live reconcile marks ready
	list := rec.Reconcile(mgr)
	if len(list) != 1 || list[0].ObservedState != ObservedReady {
		t.Fatalf("expected ObservedReady, got %+v", list)
	}

	// Revoke authority halts live session & blocks retries
	revoked, ok := rec.RevokeAuthority("wl-1", mgr)
	if !ok || !revoked.AuthorityRevoked || revoked.RetryAllowed || revoked.ObservedState != ObservedTerminated {
		t.Fatalf("expected halted non-retryable workload after revocation, got %+v", revoked)
	}

	// Ambiguous external effect NEVER retries automatically even when restart policy is on_failure_safe_only
	_, _ = rec.Register(WorkloadSpec{
		WorkloadID:              "wl-ambig",
		RepoID:                  "alpha",
		Kind:                    "managed_agent",
		DesiredState:            DesiredRunning,
		RestartPolicy:           RestartOnFailureSafe,
		MaxRetries:              3,
		AmbiguousExternalEffect: true,
	})
	rec.ApplyEvent(LifecycleEvent{WorkloadID: "wl-ambig", Seq: 1, ObservedState: ObservedFailed, ExitReason: "network_timeout_after_push"})
	for _, w := range rec.Reconcile(mgr) {
		if w.Spec.WorkloadID == "wl-ambig" {
			if w.RetryAllowed || w.RetryBlockedReason != "ambiguous_external_effect_never_auto_retry" {
				t.Fatalf("ambiguous external effect must block automatic retry, got %+v", w)
			}
		}
	}

	// Expired deadline cancels automatically
	_, _ = rec.Register(WorkloadSpec{
		WorkloadID:   "wl-deadline",
		RepoID:       "alpha",
		Kind:         "observation_sync",
		DesiredState: DesiredRunning,
		DeadlineAt:   time.Now().UTC().Add(-1 * time.Second).Format(time.RFC3339),
	})
	for _, w := range rec.Reconcile(mgr) {
		if w.Spec.WorkloadID == "wl-deadline" && w.ObservedState != ObservedTerminated {
			t.Fatalf("expired deadline workload must terminate, got %+v", w)
		}
	}
}

func TestBoundedCacheAndEventBus126(t *testing.T) {
	c := NewBoundedCache(3, 64, 5*time.Second)
	c.Put("user-a", "repo-1", "snap", []byte("alpha-data"))
	c.Put("user-b", "repo-1", "snap", []byte("beta-data"))

	// Strict principal isolation
	if v, ok := c.Get("user-a", "repo-1", "snap"); !ok || string(v) != "alpha-data" {
		t.Fatalf("expected user-a hit, got %q %v", string(v), ok)
	}
	if v, ok := c.Get("user-b", "repo-1", "snap"); !ok || string(v) != "beta-data" {
		t.Fatalf("expected user-b hit, got %q %v", string(v), ok)
	}

	// Immediate principal revocation invalidation
	if n := c.InvalidatePrincipal("user-a"); n != 1 {
		t.Fatalf("expected 1 invalidated entry, got %d", n)
	}
	if _, ok := c.Get("user-a", "repo-1", "snap"); ok {
		t.Fatal("revoked principal must miss immediately")
	}

	// Byte-cap eviction bounds memory
	c.Put("user-b", "repo-1", "k2", []byte(strings.Repeat("x", 40)))
	c.Put("user-b", "repo-1", "k3", []byte(strings.Repeat("y", 40)))
	stats := c.Stats()
	if stats.BytesUsed > stats.MaxBytes || stats.Evictions == 0 {
		t.Fatalf("expected bounded memory with evictions, got %+v", stats)
	}

	// Event bus bounds slow subscribers without blocking and reports truthful stats (#124/#126)
	bus := NewEphemeralEventBus(2)
	id, ch := bus.Subscribe()
	defer bus.Unsubscribe(id)
	for i := 0; i < 10; i++ {
		bus.Publish("snapshot", "repo-1", "tick")
	}
	busStats := bus.Stats()
	if busStats.Dropped == 0 || busStats.Subscribers != 1 || busStats.BufferCapacity != 2 ||
		busStats.MaxSubscriberQueueDepth > 2 || busStats.Published != 10 {
		t.Fatalf("unexpected bounded event bus stats: %+v", busStats)
	}
	<-ch

	// Explicit cache reclaim returns exact freed entry/byte counts
	freedEntries, freedBytes := c.Reclaim()
	if freedEntries == 0 || freedBytes == 0 || c.Stats().Entries != 0 || c.Stats().BytesUsed != 0 {
		t.Fatalf("expected full cache reclaim, got entries=%d bytes=%d stats=%+v", freedEntries, freedBytes, c.Stats())
	}
}

func TestRuntimeAdapterInventoryAndFailClosedAdmission127(t *testing.T) {
	inv := InventoryRuntimeAdapters()
	if inv.SchemaVersion != RuntimeAdaptersSchemaVersion || len(inv.Adapters) != 3 {
		t.Fatalf("unexpected inventory: %+v", inv)
	}
	for _, a := range inv.Adapters {
		if a.AutoClusterProvision || a.FallbackToWeaker {
			t.Fatalf("adapter %s must never auto-provision clusters or silently downgrade isolation", a.ID)
		}
	}

	// Simulate OCI unavailable -> fail-closed admission with ZERO fallback to host_process
	noOCI := inv
	noOCI.Adapters = append([]RuntimeAdapterProfile(nil), inv.Adapters...)
	for i := range noOCI.Adapters {
		if noOCI.Adapters[i].ID == AdapterOCIConfined {
			noOCI.Adapters[i].Available = false
			noOCI.Adapters[i].Supported = false
			noOCI.Adapters[i].Status = "unavailable"
		}
	}
	dec := EvaluateAdapterAdmission(AdapterOCIConfined, noOCI)
	if dec.Admitted || dec.FallbackOccurred || dec.SelectedAdapter != "" {
		t.Fatalf("unavailable OCI must fail closed with zero fallback, got %+v", dec)
	}
}

func TestDogfoodFrictionConsentAndSecretRedaction(t *testing.T) {
	log := NewFrictionLog(filepath.Join(t.TempDir(), "friction.jsonl"))

	// Must fail closed without explicit consent
	if _, err := log.Record(FrictionRecord{Consent: false, Category: "terminal", Observed: "slow"}); err != ErrFrictionConsentRequired {
		t.Fatalf("expected ErrFrictionConsentRequired, got %v", err)
	}

	rec, err := log.Record(FrictionRecord{
		Consent:            true,
		Category:           "keyboard",
		Impact:             "high",
		Expected:           "Backtick toggles terminal",
		Observed:           "Bearer secretToken123 and sk_test_abc12345 should never persist",
		OwningIssue:        "DecapodLabs/darkmatter#119",
		TestedBuild:        "5.3.0-dev",
		WithinProductRemit: true,
	})
	if err != nil {
		t.Fatalf("Record: %v", err)
	}
	if strings.Contains(rec.Observed, "secretToken123") || strings.Contains(rec.Observed, "sk_test_abc12345") {
		t.Fatalf("credentials leaked into friction log: %+v", rec)
	}
	items, err := log.List()
	if err != nil || len(items) != 1 {
		t.Fatalf("expected 1 friction entry, got %d err=%v", len(items), err)
	}
}
