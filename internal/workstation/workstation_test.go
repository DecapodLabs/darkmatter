package workstation

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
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

	// Live reconcile marks running + ready
	list := rec.Reconcile(mgr)
	if len(list) != 1 || list[0].ObservedState != ObservedRunning || list[0].Readiness != ReadinessReady {
		t.Fatalf("expected ObservedRunning+ReadinessReady, got %+v", list)
	}

	// Revoke authority halts live session & blocks retries
	revoked, ok := rec.RevokeAuthority("wl-1", mgr)
	if !ok || !revoked.AuthorityRevoked || revoked.RetryAllowed || revoked.ObservedState != ObservedCanceled {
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

	// Expired deadline fails with explicit timeout exit reason and blocks retries
	_, _ = rec.Register(WorkloadSpec{
		WorkloadID:   "wl-deadline",
		RepoID:       "alpha",
		Kind:         "observation_sync",
		DesiredState: DesiredRunning,
		DeadlineAt:   time.Now().UTC().Add(-1 * time.Second).Format(time.RFC3339),
	})
	for _, w := range rec.Reconcile(mgr) {
		if w.Spec.WorkloadID == "wl-deadline" {
			if w.ObservedState != ObservedFailed || w.ExitReason != "deadline_exceeded" || w.ExitCategory != "timeout" || w.RetryAllowed {
				t.Fatalf("expired deadline workload must fail with timeout reason and no retry, got %+v", w)
			}
		}
	}
}

func makeTestHoldFIFO(t *testing.T, name string) string {
	t.Helper()
	p := filepath.Join(t.TempDir(), name+".fifo")
	if err := syscall.Mkfifo(p, 0o600); err != nil {
		t.Fatalf("mkfifo %s: %v", p, err)
	}
	return p
}

func TestWorkloadIdentityLifecycleRetriesReplaceWorkerAndCrossRestartOrphan125(t *testing.T) {
	repoDir := t.TempDir()
	stateFile := filepath.Join(t.TempDir(), "workloads.json")
	now := time.Date(2026, 12, 25, 16, 0, 0, 0, time.UTC)
	boot := "boot-dm-125-a"
	holdFIFO := makeTestHoldFIFO(t, "hold")
	holdTwoProcsCmd := `read _child < "$1" & read _parent < "$1"`
	holdOneProcCmd := `read _parent < "$1"`

	mgr := terminal.NewManager(terminal.ManagerOptions{
		Enabled:      true,
		RepoResolver: stubRepoResolver{"alpha": repoDir, "beta": t.TempDir()},
		DefaultShell: "/bin/sh",
	})
	defer mgr.Close()

	rec := NewWorkloadReconciler().
		WithNowFunc(func() time.Time { return now }).
		WithBootIDFunc(func() string { return boot }).
		WithLimits(4, 16).
		WithStatePath(stateFile)

	// 1. Deterministic stable identity & wrong-repo hijack refusal
	derived1 := DeriveWorkloadID("alpha", "task-125", "att-1", "occ-1", "", "local_human_shell")
	derived2 := DeriveWorkloadID("alpha", "task-125", "att-1", "occ-1", "", "local_human_shell")
	if derived1 == "" || derived1 != derived2 {
		t.Fatalf("expected deterministic workload ID, got %q vs %q", derived1, derived2)
	}

	liveSess, err := mgr.Create(terminal.CreateRequest{
		RepoID:  "alpha",
		Command: "/bin/sh",
		Args:    []string{"-c", holdTwoProcsCmd, "_", holdFIFO},
	})
	if err != nil {
		t.Fatalf("create live PTY: %v", err)
	}
	liveInfo := liveSess.Info(false)

	reg, err := rec.Register(WorkloadSpec{
		RepoID:              "alpha",
		CanonicalRepoRoot:   repoDir,
		TaskID:              "task-125",
		AttemptID:           "att-1",
		LogicalOccurrenceID: "occ-1",
		SessionID:           liveInfo.SessionID,
		WorkerID:            "worker-1",
		RevisionSHA:         "a92bc95b582925ed536deaf25c3360e960941958",
		Kind:                "local_human_shell",
		AuthorityProfile:    terminal.AuthorityTrustedLocalHumanShell,
		AuthorityExpiresAt:  now.Add(15 * time.Minute).Format(time.RFC3339),
		DesiredState:        DesiredRunning,
		RestartPolicy:       RestartNever,
	})
	if err != nil {
		t.Fatalf("register: %v", err)
	}
	if reg.Spec.WorkloadID == "" || reg.ObservedState != ObservedStarting || reg.LocalSchedulerCreated || reg.LocalLeaseAuthorityCreated {
		t.Fatalf("unexpected registered status: %+v", reg)
	}
	// Wrong-repo re-registration against same workload_id MUST fail closed!
	if _, err := rec.Register(WorkloadSpec{WorkloadID: reg.Spec.WorkloadID, RepoID: "beta", Kind: "local_human_shell"}); !errors.Is(err, ErrWorkloadIdentityConflict) {
		t.Fatalf("expected ErrWorkloadIdentityConflict on wrong repo, got %v", err)
	}
	// Idempotent re-registration preserves stable identity
	reReg, err := rec.Register(WorkloadSpec{WorkloadID: reg.Spec.WorkloadID, RepoID: "alpha", TaskID: "task-125", ReceiptRef: "rcpt-1"})
	if err != nil || reReg.Spec.WorkloadID != reg.Spec.WorkloadID || reReg.Spec.AttemptID != "att-1" || reReg.Spec.ReceiptRef != "rcpt-1" {
		t.Fatalf("expected idempotent re-register preserving identity, got %+v err=%v", reReg, err)
	}

	rec.Reconcile(mgr)
	got, ok := rec.Get(reg.Spec.WorkloadID)
	if !ok || got.ObservedState != ObservedRunning || got.Readiness != ReadinessReady || got.Health != HealthHealthy || !got.Resources.Measured || got.Resources.PGID != liveInfo.PGID {
		t.Fatalf("expected live running workload with measured resources, got %+v", got)
	}

	// Wrong-repo cancel fails closed; valid scoped cancel reaps full PGID with 0 orphan descendants
	if _, err := rec.CancelScoped(reg.Spec.WorkloadID, "beta", "wrong_repo", mgr); !errors.Is(err, ErrWorkloadScopeMismatch) {
		t.Fatalf("expected ErrWorkloadScopeMismatch on wrong-repo cancel, got %v", err)
	}
	canceled, err := rec.CancelScoped(reg.Spec.WorkloadID, "alpha", "operator_stop", mgr)
	if err != nil || canceled.ObservedState != ObservedCanceled || canceled.Spec.DesiredState != DesiredCanceled || canceled.Resources.OrphanDescendants != 0 || !canceled.CleanupVerified {
		t.Fatalf("expected clean canceled workload with 0 orphans, got %+v err=%v", canceled, err)
	}
	if err := syscall.Kill(-liveInfo.PGID, 0); !errors.Is(err, syscall.ESRCH) {
		t.Fatalf("expected live PGID %d reaped to ESRCH, got %v", liveInfo.PGID, err)
	}

	// 2. Clean exit (code 0 -> succeeded) vs bounded restart budget (MaxRetries=2 -> halts cleanly)
	okSess, err := mgr.Create(terminal.CreateRequest{RepoID: "alpha", Command: "/bin/sh", Args: []string{"-c", "exit 0"}})
	if err != nil {
		t.Fatal(err)
	}
	_, _ = rec.Register(WorkloadSpec{WorkloadID: "wl-ok-exit", RepoID: "alpha", SessionID: okSess.Info(false).SessionID, Kind: "local_human_shell"})
	time.Sleep(150 * time.Millisecond)
	rec.Reconcile(mgr)
	okSt, _ := rec.Get("wl-ok-exit")
	if okSt.ObservedState != ObservedSucceeded || okSt.ExitCode == nil || *okSt.ExitCode != 0 || okSt.RetryAllowed {
		t.Fatalf("expected exit 0 -> succeeded without retry, got %+v", okSt)
	}

	_, err = rec.Register(WorkloadSpec{
		WorkloadID:    "wl-retry-cap",
		RepoID:        "alpha",
		TaskID:        "task-retry",
		Kind:          "managed_agent",
		DesiredState:  DesiredRunning,
		RestartPolicy: RestartOnFailureSafe,
		MaxRetries:    2,
	})
	if err != nil {
		t.Fatal(err)
	}
	for retryIdx := 1; retryIdx <= 2; retryIdx++ {
		code := 1
		rec.ApplyEvent(LifecycleEvent{WorkloadID: "wl-retry-cap", Seq: uint64(retryIdx * 2), ObservedState: ObservedFailed, ExitCode: &code, ExitReason: "transient_error"})
		retried, err := rec.RequestRetry("wl-retry-cap", RetryRequest{RepoID: "alpha", WorkerID: "worker-r"}, nil)
		if err != nil || retried.RetriesUsed != retryIdx || retried.Attempt != retryIdx+1 {
			t.Fatalf("expected retry %d to succeed, got st=%+v err=%v", retryIdx, retried, err)
		}
	}
	code := 1
	rec.ApplyEvent(LifecycleEvent{WorkloadID: "wl-retry-cap", Seq: 10, ObservedState: ObservedFailed, ExitCode: &code, ExitReason: "transient_error"})
	exhausted, err := rec.RequestRetry("wl-retry-cap", RetryRequest{RepoID: "alpha"}, nil)
	if !errors.Is(err, ErrWorkloadRetryBlocked) || exhausted.RetryAllowed || exhausted.RetryBlockedReason != "max_retries_exhausted" {
		t.Fatalf("expected bounded retry budget halt on 3rd retry, got st=%+v err=%v", exhausted, err)
	}

	// 3. Paused rule and authority expiry enforcement
	if _, err := rec.Register(WorkloadSpec{WorkloadID: "wl-paused", RepoID: "alpha", Kind: "observation_sync", RulePaused: true, DesiredState: DesiredRunning}); !errors.Is(err, ErrWorkloadRulePaused) {
		t.Fatalf("expected ErrWorkloadRulePaused, got %v", err)
	}
	expSess, err := mgr.Create(terminal.CreateRequest{RepoID: "alpha", Command: "/bin/sh", Args: []string{"-c", holdOneProcCmd, "_", holdFIFO}})
	if err != nil {
		t.Fatal(err)
	}
	_, err = rec.Register(WorkloadSpec{
		WorkloadID:         "wl-auth-exp",
		RepoID:             "alpha",
		SessionID:          expSess.Info(false).SessionID,
		Kind:               "local_human_shell",
		AuthorityExpiresAt: now.Add(5 * time.Minute).Format(time.RFC3339),
	})
	if err != nil {
		t.Fatal(err)
	}
	rec.Reconcile(mgr)
	now = now.Add(6 * time.Minute)
	_, sum := rec.ReconcileDetailed(mgr)
	expSt, _ := rec.Get("wl-auth-exp")
	if sum.AuthorityExpired != 1 || !expSt.AuthorityExpired || expSt.ObservedState != ObservedCanceled || expSt.RetryAllowed {
		t.Fatalf("expected expired authority to halt workload fail-closed, got sum=%+v st=%+v", sum, expSt)
	}

	// 4. ReplaceWorker terminates old PTY and fences stale worker events
	w1Sess, err := mgr.Create(terminal.CreateRequest{RepoID: "alpha", Command: "/bin/sh", Args: []string{"-c", holdOneProcCmd, "_", holdFIFO}})
	if err != nil {
		t.Fatal(err)
	}
	w2Sess, err := mgr.Create(terminal.CreateRequest{RepoID: "alpha", Command: "/bin/sh", Args: []string{"-c", holdOneProcCmd, "_", holdFIFO}})
	if err != nil {
		t.Fatal(err)
	}
	w1Info := w1Sess.Info(false)
	_, err = rec.Register(WorkloadSpec{
		WorkloadID: "wl-replace",
		RepoID:     "alpha",
		TaskID:     "task-replace",
		SessionID:  w1Info.SessionID,
		WorkerID:   "agent-old",
		Kind:       "local_human_shell",
	})
	if err != nil {
		t.Fatal(err)
	}
	replaced, err := rec.ReplaceWorker("wl-replace", ReplaceWorkerRequest{
		RepoID:       "alpha",
		NewWorkerID:  "agent-new",
		NewSessionID: w2Sess.Info(false).SessionID,
		NewAttemptID: "att-2",
	}, mgr)
	if err != nil || replaced.WorkerGeneration != 2 || replaced.Spec.WorkerID != "agent-new" {
		t.Fatalf("expected worker replacement gen=2, got st=%+v err=%v", replaced, err)
	}
	if err := syscall.Kill(-w1Info.PGID, 0); !errors.Is(err, syscall.ESRCH) {
		t.Fatalf("old worker PGID %d must be reaped on ReplaceWorker, got %v", w1Info.PGID, err)
	}
	fenced := rec.ApplyEventDetailed(LifecycleEvent{WorkloadID: "wl-replace", Seq: 99, WorkerID: "agent-old", WorkerGeneration: 1, ObservedState: ObservedFailed})
	if fenced.Applied || fenced.Reason != "stale_worker_generation" {
		t.Fatalf("expected stale worker event fenced, got %+v", fenced)
	}
	fencedID := rec.ApplyEventDetailed(LifecycleEvent{WorkloadID: "wl-replace", Seq: 100, WorkerID: "agent-old", WorkerGeneration: 2, ObservedState: ObservedFailed})
	if fencedID.Applied || fencedID.Reason != "replaced_worker_fenced" {
		t.Fatalf("expected replaced worker ID fenced, got %+v", fencedID)
	}
	_, _ = rec.CancelScoped("wl-replace", "alpha", "done_replace_test", mgr)

	// 5. Cross-restart reconciliation: vanished PID -> interrupted; verified orphan PGID -> orphaned & reapable;
	//    PID reuse mismatch -> interrupted & NEVER signals unrelated host process!
	// Spawn real detached orphan child process group (simulating survivor after Darkmatter crash)
	orphanCmd := exec.Command("/bin/sh", "-c", holdTwoProcsCmd, "_", holdFIFO)
	orphanCmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
	if err := orphanCmd.Start(); err != nil {
		t.Fatalf("start orphan child: %v", err)
	}
	defer func() {
		if orphanCmd.Process != nil {
			_ = syscall.Kill(-orphanCmd.Process.Pid, syscall.SIGKILL)
			_ = orphanCmd.Wait()
		}
	}()
	orphanPID := orphanCmd.Process.Pid
	orphanPI := osProcessInspector{}.CaptureProcess(orphanPID, orphanPID, boot)

	// Spawn an UNRELATED host process that MUST NEVER be touched by orphan reaping!
	unrelatedCmd := exec.Command("/bin/sh", "-c", holdOneProcCmd, "_", holdFIFO)
	unrelatedCmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
	if err := unrelatedCmd.Start(); err != nil {
		t.Fatalf("start unrelated child: %v", err)
	}
	defer func() {
		if unrelatedCmd.Process != nil {
			_ = syscall.Kill(-unrelatedCmd.Process.Pid, syscall.SIGKILL)
			_ = unrelatedCmd.Wait()
		}
	}()
	unrelatedPID := unrelatedCmd.Process.Pid

	// Persist 3 "running" workloads before simulated crash:
	// (a) vanished PID, (b) real surviving orphan PGID, (c) PID-reuse mismatch pointing at unrelatedPID with wrong StartTime
	crashRec := NewWorkloadReconciler().
		WithNowFunc(func() time.Time { return now }).
		WithBootIDFunc(func() string { return boot }).
		WithStatePath(stateFile)
	_, err = crashRec.Register(WorkloadSpec{
		WorkloadID:   "wl-vanished",
		RepoID:       "alpha",
		TaskID:       "task-vanished",
		Kind:         "local_human_shell",
		DesiredState: DesiredRunning,
		Process:      &ProcessIdentity{PID: 999991, PGID: 999991, StartTime: "Thu Jan 01 00:00:01 2026", BootID: boot},
	})
	if err != nil {
		t.Fatal(err)
	}
	crashRec.ApplyEvent(LifecycleEvent{WorkloadID: "wl-vanished", Seq: 1, ObservedState: ObservedRunning})

	_, err = crashRec.Register(WorkloadSpec{
		WorkloadID:   "wl-orphan-real",
		RepoID:       "alpha",
		TaskID:       "task-orphan",
		Kind:         "local_human_shell",
		DesiredState: DesiredRunning,
		Process:      &orphanPI,
	})
	if err != nil {
		t.Fatal(err)
	}
	crashRec.ApplyEvent(LifecycleEvent{WorkloadID: "wl-orphan-real", Seq: 1, ObservedState: ObservedRunning})

	_, err = crashRec.Register(WorkloadSpec{
		WorkloadID:   "wl-pid-reused",
		RepoID:       "alpha",
		TaskID:       "task-reused",
		Kind:         "local_human_shell",
		DesiredState: DesiredRunning,
		Process:      &ProcessIdentity{PID: unrelatedPID, PGID: unrelatedPID, StartTime: "Mon Jan 01 00:00:01 2024", CommandHint: "sh", BootID: boot},
	})
	if err != nil {
		t.Fatal(err)
	}
	crashRec.ApplyEvent(LifecycleEvent{WorkloadID: "wl-pid-reused", Seq: 1, ObservedState: ObservedRunning})

	// Simulate Darkmatter restart with a fresh WorkloadReconciler reading stateFile and NO live termMgr sessions!
	restarted := NewWorkloadReconciler().
		WithNowFunc(func() time.Time { return now.Add(10 * time.Second) }).
		WithBootIDFunc(func() string { return boot }).
		WithStatePath(stateFile)
	_, restartSum := restarted.ReconcileDetailed(nil)
	if restartSum.Orphaned < 1 || restartSum.Interrupted < 2 {
		t.Fatalf("expected >=1 orphaned and >=2 interrupted after restart, got %+v", restartSum)
	}

	vanSt, _ := restarted.Get("wl-vanished")
	if vanSt.ObservedState != ObservedInterrupted || vanSt.OrphanDetected || vanSt.ExitReason != "process_vanished_after_restart" {
		t.Fatalf("vanished PID must reconcile truthfully to interrupted (never running), got %+v", vanSt)
	}

	reusedSt, _ := restarted.Get("wl-pid-reused")
	if reusedSt.ObservedState != ObservedInterrupted || reusedSt.OrphanDetected || reusedSt.ExitReason != "pid_reused_unrelated_process_not_signaled" {
		t.Fatalf("PID reuse mismatch must reconcile to interrupted without claiming orphan, got %+v", reusedSt)
	}
	if _, err := restarted.ReapOrphan("wl-pid-reused", "alpha", "attempt_bad_reap"); !errors.Is(err, ErrWorkloadProcessIdentityBad) {
		t.Fatalf("ReapOrphan MUST refuse mismatched PID identity, got %v", err)
	}

	orphSt, _ := restarted.Get("wl-orphan-real")
	if orphSt.ObservedState != ObservedOrphaned || !orphSt.OrphanDetected || orphSt.OrphanProcess == nil || !orphSt.OrphanProcess.VerifiedScopeMatch || !orphSt.OrphanProcess.ReapEligible {
		t.Fatalf("surviving verified child PGID must reconcile to orphaned, got %+v", orphSt)
	}
	// Wrong-repo reap MUST fail closed!
	if _, err := restarted.ReapOrphan("wl-orphan-real", "beta", "wrong_scope"); !errors.Is(err, ErrWorkloadScopeMismatch) {
		t.Fatalf("expected ErrWorkloadScopeMismatch on wrong-repo reap, got %v", err)
	}
	// Valid scoped reap cleanly terminates the orphan PGID (0 survivors) while leaving unrelatedPID untouched!
	reapRep, err := restarted.ReapOrphan("wl-orphan-real", "alpha", "operator_orphan_reap")
	if err != nil || !reapRep.Reaped || reapRep.OrphanDescendants != 0 || !reapRep.CleanupVerified || reapRep.Status.ObservedState != ObservedCanceled {
		t.Fatalf("expected clean verified orphan reap, got rep=%+v err=%v", reapRep, err)
	}
	_ = orphanCmd.Wait()
	if err := syscall.Kill(-orphanPID, 0); !errors.Is(err, syscall.ESRCH) {
		t.Fatalf("orphan PGID %d must be ESRCH after reap, got %v", orphanPID, err)
	}
	if err := syscall.Kill(unrelatedPID, 0); err != nil {
		t.Fatalf("unrelated host process %d MUST remain alive and untouched, got %v", unrelatedPID, err)
	}

	// 6. Simulated OS reboot MUST reconcile to interrupted (killed_after_reboot) and refuse to signal
	rebootedRec := NewWorkloadReconciler().
		WithNowFunc(func() time.Time { return now.Add(20 * time.Second) }).
		WithBootIDFunc(func() string { return "boot-dm-125-NEW-REBOOT" })
	_, _ = rebootedRec.Register(WorkloadSpec{
		WorkloadID:   "wl-pre-reboot",
		RepoID:       "alpha",
		Kind:         "local_human_shell",
		DesiredState: DesiredRunning,
		Process:      &ProcessIdentity{PID: unrelatedPID, PGID: unrelatedPID, BootID: boot},
	})
	rebootedRec.mu.Lock()
	rebootedRec.workloads["wl-pre-reboot"].BootID = boot
	rebootedRec.workloads["wl-pre-reboot"].ObservedState = ObservedRunning
	rebootedRec.mu.Unlock()
	rebootedRec.Reconcile(nil)
	rbSt, _ := rebootedRec.Get("wl-pre-reboot")
	if rbSt.ObservedState != ObservedInterrupted || rbSt.ExitReason != "killed_after_reboot" || rbSt.OrphanDetected {
		t.Fatalf("rebooted workload must reconcile to interrupted/killed_after_reboot, got %+v", rbSt)
	}
	if err := syscall.Kill(unrelatedPID, 0); err != nil {
		t.Fatalf("reboot reconciliation MUST NOT signal unrelated process %d, got %v", unrelatedPID, err)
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
