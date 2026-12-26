package workstation

import (
	"encoding/json"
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

func TestContinuity120_CrashDuringAtomicCheckpointSave(t *testing.T) {
	dir := t.TempDir()
	repoDir := t.TempDir()
	boot := "boot-crash-120"
	now := time.Date(2026, 12, 26, 3, 0, 0, 0, time.UTC)

	store := NewJournalStore(dir).
		WithBootIDFunc(func() string { return boot }).
		WithNowFunc(func() time.Time { return now })

	scope := JournalScope{
		PrincipalID:       "principal:alice",
		LocalUserID:       "alice",
		AccountID:         "acct-alice",
		RepoID:            "org-a/app",
		CanonicalRepoRoot: repoDir,
	}

	// 1. Persist initial valid atomic checkpoint (seq=1)
	saved1, err := store.Save(WorkspaceJournalSnapshot{
		Scope:            scope,
		SelectedRepoID:   "org-a/app",
		SelectedRevision: "rev_good_0001",
		LayoutMode:       "split-horizontal",
		SplitRatio:       0.62,
		SearchQuery:      "continuity",
		Camera:           map[string]any{"x": 12, "y": -4, "zoom": 1.5},
		Filters:          map[string]any{"lane": "verified"},
		BrowserTabs: []PersistedBrowserTab{
			{TabID: "bt-1", Title: "Docs", URL: "https://decapodlabs.ai/docs/"},
		},
	})
	if err != nil {
		t.Fatalf("initial Save failed: %v", err)
	}
	if saved1.SchemaVersion != JournalSchemaVersion || saved1.CheckpointSeq != 1 || !strings.HasPrefix(saved1.ChecksumSHA256, "sha256:") {
		t.Fatalf("unexpected v2 checkpoint metadata: %+v", saved1)
	}

	// Verify 0600 file permissions on checkpoint file
	targetPath := filepath.Join(dir, scope.StorageKey()+".json")
	fi, err := os.Stat(targetPath)
	if err != nil {
		t.Fatalf("stat checkpoint: %v", err)
	}
	if perm := fi.Mode().Perm(); perm != 0o600 {
		t.Fatalf("checkpoint permissions = %o, want 0600", perm)
	}
	goodBytesBefore, err := os.ReadFile(targetPath)
	if err != nil {
		t.Fatal(err)
	}

	// 2. Simulate crash mid-save: write a truncated partial .tmp file and abort before rename
	simulatedCrash := errors.New("simulated_power_loss_before_rename")
	store.WithWriteFailureHook(func(tmpPath string) error {
		// Truncate tmp file to partial invalid JSON simulating crash mid-write
		_ = os.WriteFile(tmpPath, []byte(`{"schema_version":"darkmatter.workspace_journal.v2","partial":`), 0o600)
		return simulatedCrash
	})

	_, crashErr := store.Save(WorkspaceJournalSnapshot{
		Scope:            scope,
		SelectedRepoID:   "org-a/app",
		SelectedRevision: "rev_crashed_0002",
		LayoutMode:       "stack",
	})
	if !errors.Is(crashErr, simulatedCrash) {
		t.Fatalf("expected simulated crash error, got %v", crashErr)
	}

	// 3. Last good atomic checkpoint MUST remain byte-for-byte intact and restore cleanly!
	goodBytesAfter, err := os.ReadFile(targetPath)
	if err != nil {
		t.Fatal(err)
	}
	if string(goodBytesBefore) != string(goodBytesAfter) {
		t.Fatal("last good atomic checkpoint was mutated during crashed write")
	}

	restored, status, err := store.LoadAndReconcile(scope, nil)
	if err != nil || status != "restored" {
		t.Fatalf("expected clean restore of last good checkpoint, got status=%q err=%v", status, err)
	}
	if restored.Revision != "rev_good_0001" || restored.CheckpointSeq != 1 || restored.SearchQuery != "continuity" {
		t.Fatalf("unexpected restored state after simulated crash: %+v", restored)
	}

	// 4. Storage directory inside .git or .decapod/data MUST be refused fail-closed
	badGitStore := NewJournalStore(filepath.Join(repoDir, ".git", "journal"))
	if _, err := badGitStore.Save(WorkspaceJournalSnapshot{Scope: scope, SelectedRepoID: "org-a/app"}); !errors.Is(err, ErrJournalRepoDirStorageDenied) {
		t.Fatalf("expected ErrJournalRepoDirStorageDenied for .git storage, got %v", err)
	}
	badDecapodStore := NewJournalStore(filepath.Join(repoDir, ".decapod", "data", "journal"))
	if _, err := badDecapodStore.Save(WorkspaceJournalSnapshot{Scope: scope, SelectedRepoID: "org-a/app"}); !errors.Is(err, ErrJournalRepoDirStorageDenied) {
		t.Fatalf("expected ErrJournalRepoDirStorageDenied for .decapod/data storage, got %v", err)
	}
}

func TestContinuity120_CorruptedBadChecksumFutureAndLegacySchemaMigration(t *testing.T) {
	dir := t.TempDir()
	repoDir := t.TempDir()
	boot := "boot-schema-120"
	store := NewJournalStore(dir).WithBootIDFunc(func() string { return boot })
	scope := JournalScope{
		LocalUserID:       "eng-1",
		AccountID:         "acct-a",
		RepoID:            "org/repo",
		CanonicalRepoRoot: repoDir,
	}
	targetPath := filepath.Join(dir, scope.StorageKey()+".json")

	// 1. Save valid v2, then tamper a single byte -> bad SHA-256 detected cleanly (zero panic, zero tampered data)
	_, err := store.Save(WorkspaceJournalSnapshot{
		Scope:            scope,
		SelectedRepoID:   "org/repo",
		SelectedRevision: "aaaa1111",
		SearchQuery:      "trusted",
	})
	if err != nil {
		t.Fatal(err)
	}
	raw, _ := os.ReadFile(targetPath)
	tampered := strings.Replace(string(raw), `"trusted"`, `"tampered"`, 1)
	if err := os.WriteFile(targetPath, []byte(tampered), 0o600); err != nil {
		t.Fatal(err)
	}
	snapBadHash, stBadHash, err := store.LoadAndReconcile(scope, nil)
	if err != nil || stBadHash != "checksum_mismatch" || snapBadHash.RestoreStatus != "checksum_mismatch_recovered_clean" || snapBadHash.SearchQuery != "" {
		t.Fatalf("expected checksum_mismatch safe recovery, got status=%q err=%v snap=%+v", stBadHash, err, snapBadHash)
	}

	// 2. Corrupted/truncated JSON -> zero panic, explicit corrupted diagnostic
	if err := os.WriteFile(targetPath, []byte(`{"schema_version":"darkmatter.workspace_journal.v2", truncated`), 0o600); err != nil {
		t.Fatal(err)
	}
	snapCorr, stCorr, err := store.LoadAndReconcile(scope, nil)
	if err != nil || stCorr != "corrupted" || snapCorr.RestoreStatus != "corrupted_recovered_clean" {
		t.Fatalf("expected corrupted recovery, got status=%q err=%v snap=%+v", stCorr, err, snapCorr)
	}

	// 3. Unknown future schema (v99) -> zero panic, safe fallback diagnostic
	futureJSON := `{"schema_version":"darkmatter.workspace_journal.v99","scope":{"local_user_id":"eng-1","account_id":"acct-a","canonical_repo_root":"` + filepath.ToSlash(repoDir) + `"}}`
	if err := os.WriteFile(targetPath, []byte(futureJSON), 0o600); err != nil {
		t.Fatal(err)
	}
	snapFut, stFut, err := store.LoadAndReconcile(scope, nil)
	if err != nil || stFut != "schema_unsupported" || snapFut.RestoreStatus != "schema_unsupported_reset" {
		t.Fatalf("expected schema_unsupported fallback, got status=%q err=%v snap=%+v", stFut, err, snapFut)
	}

	// 4. Legacy v1 schema -> deterministic migration to v2 + secret rejection + URL stripping + honest reconcile
	legacyV1 := map[string]any{
		"schema_version":    JournalSchemaVersionV1,
		"saved_at":          "2026-12-26T02:00:00Z",
		"boot_id":           boot,
		"selected_repo_id":  "org/repo",
		"selected_revision": "legacyrev999",
		"layout_mode":       "split-vertical",
		"split_ratio":       0.55,
		"search_query":      "inspect Bearer secretTokenValue99999999",
		"cookies":           "session=evilcookievalue",
		"scope": map[string]any{
			"local_user_id":       "eng-1",
			"account_id":          "acct-a",
			"canonical_repo_root": repoDir,
		},
		"camera": map[string]any{
			"zoom":         2.0,
			"access_token": "ghp_12345678901234567890123456",
		},
		"filters": map[string]any{
			"status":   "open",
			"password": "super-secret-password",
		},
		"terminals": []map[string]any{
			{
				"session_id":        "pty_legacy_1",
				"title":             "Legacy Shell",
				"repo_id":           "org/repo",
				"authority_profile": terminal.AuthorityTrustedLocalHumanShell,
				"saved_state":       terminal.StateRunning,
				"raw_transcript":    "raw secret output should never restore",
			},
		},
		"browser_tabs": []map[string]any{
			{"tab_id": "b1", "title": "Good", "url": "https://decapodlabs.ai/docs/?token=stripme#sec"},
			{"tab_id": "b2", "title": "SSRF", "url": "http://169.254.169.254/latest/meta-data/"},
			{"tab_id": "b3", "title": "XSS", "url": "javascript:alert(1)"},
		},
	}
	v1Bytes, _ := json.Marshal(legacyV1)
	if err := os.WriteFile(targetPath, v1Bytes, 0o600); err != nil {
		t.Fatal(err)
	}
	migrated, stMig, err := store.LoadAndReconcile(scope, nil)
	if err != nil || stMig != "restored" || migrated.SchemaVersion != JournalSchemaVersion || migrated.MigratedFromSchema != JournalSchemaVersionV1 {
		t.Fatalf("expected v1 -> v2 migration, got status=%q err=%v snap=%+v", stMig, err, migrated)
	}
	if migrated.Revision != "legacyrev999" || migrated.LayoutMode != "split-vertical" {
		t.Fatalf("legacy metadata not preserved: %+v", migrated)
	}
	if migrated.SecretsRejectedCount < 3 || strings.Contains(migrated.SearchQuery, "secretTokenValue") {
		t.Fatalf("expected secret fields rejected on v1 restore, got rejected=%v search=%q", migrated.RejectedSecretFields, migrated.SearchQuery)
	}
	if _, hasTok := migrated.Camera["access_token"]; hasTok {
		t.Fatal("camera.access_token must be stripped on v1 restore")
	}
	if _, hasPwd := migrated.Filters["password"]; hasPwd {
		t.Fatal("filters.password must be stripped on v1 restore")
	}
	if len(migrated.BrowserTabs) != 1 || migrated.BrowserTabs[0].URL != "https://decapodlabs.ai/docs/" || migrated.DroppedBrowserTabs != 2 {
		t.Fatalf("expected 1 sanitized browser tab and 2 dropped, got tabs=%+v dropped=%d", migrated.BrowserTabs, migrated.DroppedBrowserTabs)
	}
	if len(migrated.Terminals) != 1 || migrated.Terminals[0].LifecycleStatus != LifecycleInterrupted || migrated.Terminals[0].RawTranscript != "" || migrated.Terminals[0].TranscriptStored {
		t.Fatalf("expected interrupted legacy terminal with zero transcript, got %+v", migrated.Terminals)
	}
}

func TestContinuity120_HonestLifecycleReconciliationSleepWakeAndReboot(t *testing.T) {
	dir := t.TempDir()
	repoDir := t.TempDir()
	boot := "boot-reconcile-1"
	now := time.Date(2026, 12, 26, 3, 0, 0, 0, time.UTC)

	holdFIFO := makeTestHoldFIFO(t, "continuity120-hold")
	holdCmd := `read _hold < "$1"`

	// Live in-process PTY (simulates UI detach: Subscribers == 0, backend PTY alive)
	mgr := terminal.NewManager(terminal.ManagerOptions{
		Enabled:      true,
		RepoResolver: stubRepoResolver{"alpha": repoDir},
		DefaultShell: "/bin/sh",
	})
	defer mgr.Close()

	liveDetachedPTY, err := mgr.Create(terminal.CreateRequest{
		RepoID:  "alpha",
		Command: "/bin/sh",
		Args:    []string{"-c", holdCmd, "_", holdFIFO},
	})
	if err != nil {
		t.Fatal(err)
	}
	exitedPTY, err := mgr.Create(terminal.CreateRequest{
		RepoID:  "alpha",
		Command: "/bin/sh",
		Args:    []string{"-c", "exit 0"},
	})
	if err != nil {
		t.Fatal(err)
	}
	time.Sleep(120 * time.Millisecond)

	// Spawn a real external live process group (simulates live external session surviving relaunch)
	extCmd := exec.Command("/bin/sh", "-c", holdCmd, "_", holdFIFO)
	extCmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
	if err := extCmd.Start(); err != nil {
		t.Fatal(err)
	}
	defer func() {
		if extCmd.Process != nil {
			_ = syscall.Kill(-extCmd.Process.Pid, syscall.SIGKILL)
			_ = extCmd.Wait()
		}
	}()
	extPI := osProcessInspector{}.CaptureProcess(extCmd.Process.Pid, extCmd.Process.Pid, boot)

	// Spawn an unrelated host process to prove PID-reuse mismatch NEVER falsely reports live/running
	unrelatedCmd := exec.Command("/bin/sh", "-c", holdCmd, "_", holdFIFO)
	unrelatedCmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
	if err := unrelatedCmd.Start(); err != nil {
		t.Fatal(err)
	}
	defer func() {
		if unrelatedCmd.Process != nil {
			_ = syscall.Kill(-unrelatedCmd.Process.Pid, syscall.SIGKILL)
			_ = unrelatedCmd.Wait()
		}
	}()

	store := NewJournalStore(dir).
		WithBootIDFunc(func() string { return boot }).
		WithNowFunc(func() time.Time { return now })

	scope := JournalScope{
		LocalUserID:       "eng-1",
		AccountID:         "acct-a",
		RepoID:            "alpha",
		CanonicalRepoRoot: repoDir,
	}

	_, err = store.Save(WorkspaceJournalSnapshot{
		Scope:            scope,
		SelectedRepoID:   "alpha",
		SelectedRevision: "rev120",
		Terminals: []PersistedTerminalMeta{
			{
				SessionID:        liveDetachedPTY.Info(false).SessionID,
				Title:            "Detached Local PTY",
				RepoID:           "alpha",
				AuthorityProfile: terminal.AuthorityTrustedLocalHumanShell,
				SavedState:       terminal.StateRunning,
			},
			{
				SessionID:        "pty_ext_live",
				Title:            "External Tmux/Session",
				RepoID:           "alpha",
				AuthorityProfile: terminal.AuthorityTrustedLocalHumanShell,
				ExternalSession:  true,
				ExternalHandle:   "ext-handle-01",
				Process:          &extPI,
				SavedState:       terminal.StateRunning,
			},
			{
				SessionID:        exitedPTY.Info(false).SessionID,
				Title:            "Exited Shell",
				RepoID:           "alpha",
				AuthorityProfile: terminal.AuthorityTrustedLocalHumanShell,
				SavedState:       terminal.StateExited,
			},
			{
				SessionID:        "pty_vanished",
				Title:            "Vanished Shell",
				RepoID:           "alpha",
				AuthorityProfile: terminal.AuthorityTrustedLocalHumanShell,
				Process:          &ProcessIdentity{PID: 999992, PGID: 999992, StartTime: "Thu Jan 01 00:00:01 2026", BootID: boot},
				SavedState:       terminal.StateRunning,
			},
			{
				SessionID:        "pty_pid_reused",
				Title:            "PID Reused Shell",
				RepoID:           "alpha",
				AuthorityProfile: terminal.AuthorityTrustedLocalHumanShell,
				ExternalSession:  true,
				Process:          &ProcessIdentity{PID: unrelatedCmd.Process.Pid, PGID: unrelatedCmd.Process.Pid, StartTime: "Mon Jan 01 00:00:01 2024", CommandHint: "sh", BootID: boot},
				SavedState:       terminal.StateRunning,
			},
			{
				SessionID:        "pty_unknown",
				Title:            "Unobserved Shell",
				RepoID:           "alpha",
				AuthorityProfile: terminal.AuthorityTrustedLocalHumanShell,
				SavedState:       "pending",
			},
			{
				SessionID:        "pty_governed",
				Title:            "Governed Agent",
				RepoID:           "alpha",
				AuthorityProfile: terminal.AuthorityManagedAgentExecution,
				TaskID:           "task_gov_120",
				SavedState:       terminal.StateRunning,
			},
		},
		Workloads: []PersistedWorkloadMeta{
			{
				WorkloadID:       "wl_gov_120",
				RepoID:           "alpha",
				TaskID:           "task_gov_120",
				Kind:             "managed_agent",
				AuthorityProfile: terminal.AuthorityManagedAgentExecution,
				SavedState:       ObservedRunning,
			},
			{
				WorkloadID: "wl_ext_live",
				RepoID:     "alpha",
				Kind:       "local_human_shell",
				ExternalSession: true,
				Process:    &extPI,
				SavedState: ObservedRunning,
			},
		},
	})
	if err != nil {
		t.Fatalf("Save failed: %v", err)
	}

	// 1. Same boot, simulated sleep/wake (+4 hours clock jump!)
	now = now.Add(4 * time.Hour)
	restored, status, err := store.LoadAndReconcileWithOptions(scope, ReconcileOptions{
		TerminalManager: mgr,
		Trigger:         "sleep_wake",
	})
	if err != nil || status != "restored" {
		t.Fatalf("reconcile failed: status=%q err=%v", status, err)
	}
	if !restored.ClockJumpDetected || restored.ClockJumpSeconds < 4*3600 || restored.ReconcileTrigger != "sleep_wake" {
		t.Fatalf("expected sleep/wake clock jump detection, got %+v", restored)
	}
	if !restored.ImplicitRerunBlock {
		t.Fatal("implicit_rerun_blocked must always be true")
	}

	gotByID := make(map[string]PersistedTerminalMeta)
	for _, tm := range restored.Terminals {
		if tm.ReconciledState == "running" || tm.LifecycleStatus == "running" {
			t.Fatalf("NEVER emit synthetic running status: %+v", tm)
		}
		gotByID[tm.SessionID] = tm
	}
	if gotByID[liveDetachedPTY.Info(false).SessionID].LifecycleStatus != LifecycleDetachedLive || gotByID[liveDetachedPTY.Info(false).SessionID].ReconciledState != "live_reattachable" {
		t.Fatalf("detached live PTY mismatch: %+v", gotByID[liveDetachedPTY.Info(false).SessionID])
	}
	if gotByID["pty_ext_live"].LifecycleStatus != LifecycleReattachedLiveExternal || gotByID["pty_ext_live"].ReconciledState != LifecycleReattachedLiveExternal {
		t.Fatalf("external live session must be reattached_live_external: %+v", gotByID["pty_ext_live"])
	}
	if gotByID[exitedPTY.Info(false).SessionID].LifecycleStatus != LifecycleProcessExited {
		t.Fatalf("exited PTY must be process_exited: %+v", gotByID[exitedPTY.Info(false).SessionID])
	}
	if gotByID["pty_vanished"].LifecycleStatus != LifecycleInterrupted {
		t.Fatalf("vanished process must be interrupted: %+v", gotByID["pty_vanished"])
	}
	if gotByID["pty_pid_reused"].LifecycleStatus != LifecycleInterrupted {
		t.Fatalf("recycled PID mismatch must be interrupted (never running/reattached): %+v", gotByID["pty_pid_reused"])
	}
	if gotByID["pty_unknown"].LifecycleStatus != LifecycleUnknown {
		t.Fatalf("unobserved shell must be unknown: %+v", gotByID["pty_unknown"])
	}
	if gotByID["pty_governed"].LifecycleStatus != LifecycleRecoverableGovernedTask || !gotByID["pty_governed"].RequiresManualTaskVerification {
		t.Fatalf("governed task must be recoverable_governed_task: %+v", gotByID["pty_governed"])
	}
	if len(restored.Workloads) != 2 ||
		restored.Workloads[0].LifecycleStatus != LifecycleRecoverableGovernedTask ||
		restored.Workloads[1].LifecycleStatus != LifecycleReattachedLiveExternal ||
		restored.Workloads[0].GrantsAuthority {
		t.Fatalf("unexpected reconciled workloads: %+v", restored.Workloads)
	}

	// 2. Simulated OS reboot (boot_id changed): all previously active sessions MUST become killed_after_reboot (zero synthetic running)
	boot = "boot-reconcile-2-AFTER-REBOOT"
	rebootSnap, rbStatus, err := store.LoadAndReconcile(scope, nil)
	if err != nil || rbStatus != "restored" || !rebootSnap.RestoredAfterBoot || !rebootSnap.ImplicitRerunBlock {
		t.Fatalf("reboot reconcile failed: status=%q err=%v snap=%+v", rbStatus, err, rebootSnap)
	}
	for _, tm := range rebootSnap.Terminals {
		if tm.ReconciledState == "running" || tm.LifecycleStatus == "running" {
			t.Fatalf("reboot emitted synthetic running: %+v", tm)
		}
		if tm.SavedState == terminal.StateExited {
			if tm.LifecycleStatus != LifecycleProcessExited {
				t.Fatalf("previously exited terminal must remain process_exited after reboot: %+v", tm)
			}
		} else if tm.LifecycleStatus != LifecycleKilledAfterReboot {
			t.Fatalf("previously active/unended terminal must be killed_after_reboot after OS reboot: %+v", tm)
		}
	}
	for _, wl := range rebootSnap.Workloads {
		if wl.LifecycleStatus != LifecycleKilledAfterReboot || wl.GrantsAuthority {
			t.Fatalf("workload after reboot must be killed_after_reboot with grants_authority=false: %+v", wl)
		}
	}
	// Unrelated process must still be alive (reboot reconcile sends zero signals)
	if err := syscall.Kill(unrelatedCmd.Process.Pid, 0); err != nil {
		t.Fatalf("unrelated process must not be signaled on reboot reconcile: %v", err)
	}
}

func TestContinuity120_SameBasenameReposPrivacyModesTranscriptsEventsAndTemporaryPath(t *testing.T) {
	dir := t.TempDir()
	base := t.TempDir()
	repoA := filepath.Join(base, "org-a", "app")
	repoB := filepath.Join(base, "org-b", "app")
	if err := os.MkdirAll(repoA, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(repoB, 0o755); err != nil {
		t.Fatal(err)
	}

	boot := "boot-iso-120"
	store := NewJournalStore(dir).WithBootIDFunc(func() string { return boot })

	// 1. Private & incognito modes MUST write ZERO bytes to disk!
	privScope := JournalScope{LocalUserID: "alice", AccountID: "acct-a", RepoID: "app", CanonicalRepoRoot: repoA, PrivacyMode: PrivacyModePrivate}
	incogScope := JournalScope{LocalUserID: "alice", AccountID: "acct-a", RepoID: "app", CanonicalRepoRoot: repoA, PrivacyMode: PrivacyModeIncognito}
	if _, err := store.Save(WorkspaceJournalSnapshot{Scope: privScope, SelectedRepoID: "app"}); !errors.Is(err, ErrJournalPrivateModeDenied) {
		t.Fatalf("private mode Save must fail with ErrJournalPrivateModeDenied, got %v", err)
	}
	if _, err := store.Save(WorkspaceJournalSnapshot{Scope: incogScope, SelectedRepoID: "app"}); !errors.Is(err, ErrJournalPrivateModeDenied) {
		t.Fatalf("incognito mode Save must fail with ErrJournalPrivateModeDenied, got %v", err)
	}
	entries, _ := os.ReadDir(dir)
	if len(entries) != 0 {
		t.Fatalf("private/incognito mode wrote %d file(s) to disk; want 0", len(entries))
	}
	if _, err := store.Save(WorkspaceJournalSnapshot{Scope: JournalScope{LocalUserID: "alice", CanonicalRepoRoot: repoA, PrivacyMode: "bogus"}}); !errors.Is(err, ErrJournalInvalidPrivacyMode) {
		t.Fatalf("invalid privacy_mode must fail closed, got %v", err)
	}

	// 2. Default zero raw terminal transcript persistence & opt-in denial without store policy
	scopeA := JournalScope{LocalUserID: "alice", AccountID: "acct-a", RepoID: "app", CanonicalRepoRoot: repoA}
	scopeB := JournalScope{LocalUserID: "alice", AccountID: "acct-a", RepoID: "app", CanonicalRepoRoot: repoB}

	if _, err := store.Save(WorkspaceJournalSnapshot{
		Scope:                 scopeA,
		SelectedRepoID:        "app",
		PersistRawTranscripts: true,
	}); !errors.Is(err, ErrJournalTranscriptRetentionDenied) {
		t.Fatalf("persist_raw_transcripts=true without opt-in policy must fail closed, got %v", err)
	}

	// Standard save strips any raw transcript fields AND redacts secrets before writing to disk
	savedA, err := store.Save(WorkspaceJournalSnapshot{
		Scope:            scopeA,
		SelectedRepoID:   "app",
		SelectedRevision: "rev_org_a",
		SearchQuery:      "query with ghp_12345678901234567890123456",
		Camera:           map[string]any{"x": 100, "api_key": "sk_live_abcdefghijklmnop1234"},
		Filters:          map[string]any{"branch": "main", "cookie": "sid=secretcookie"},
		Terminals: []PersistedTerminalMeta{
			{
				SessionID:     "pty_a1",
				Title:         "Shell A",
				RepoID:        "app",
				SavedState:    terminal.StateRunning,
				RawTranscript: "RAW_PTY_SECRET_OUTPUT_DO_NOT_SAVE",
				Scrollback:    "SCROLLBACK_SECRET_DO_NOT_SAVE",
			},
		},
		BrowserTabs: []PersistedBrowserTab{
			{TabID: "t1", Title: "Docs", URL: "https://decapodlabs.ai/docs/?token=leak#frag"},
			{TabID: "t2", Title: "Auth", URL: "https://accounts.google.com/signin"},
			{TabID: "t3", Title: "PrivateNet", URL: "https://10.0.0.1/admin"},
		},
	})
	if err != nil {
		t.Fatalf("Save scopeA failed: %v", err)
	}
	if savedA.PersistRawTranscripts || savedA.TranscriptRetentionPolicy != TranscriptRetentionNoneDefault {
		t.Fatalf("default transcript policy must be none_default/false: %+v", savedA)
	}
	if savedA.Terminals[0].TranscriptStored || !savedA.Terminals[0].TranscriptStripped || savedA.Terminals[0].RawTranscript != "" {
		t.Fatalf("raw terminal transcript must be stripped: %+v", savedA.Terminals[0])
	}
	rawDiskBytes, _ := os.ReadFile(filepath.Join(dir, scopeA.StorageKey()+".json"))
	for _, forbidden := range []string{"RAW_PTY_SECRET_OUTPUT", "SCROLLBACK_SECRET", "ghp_1234567890", "sk_live_abcdef", "secretcookie", "token=leak", "10.0.0.1", "accounts.google.com"} {
		if strings.Contains(string(rawDiskBytes), forbidden) {
			t.Fatalf("forbidden secret/transcript/URL %q persisted to disk!", forbidden)
		}
	}

	// 3. Private/incognito Load MUST NOT leak existing standard checkpoint on disk!
	privLoad, privSt, err := store.LoadAndReconcile(privScope, nil)
	if err != nil || privSt != "private_mode_ephemeral" || privLoad.Revision != "" || len(privLoad.Terminals) != 0 {
		t.Fatalf("private mode load must return clean ephemeral state without leaking standard checkpoint: status=%q err=%v snap=%+v", privSt, err, privLoad)
	}

	// 4. Different repo with the EXACT same directory basename (/org-a/app vs /org-b/app) -> ZERO cross-repo restore!
	snapB, stB, err := store.LoadAndReconcile(scopeB, nil)
	if err != nil || stB != "empty" || snapB.Revision != "" || len(snapB.Terminals) != 0 {
		t.Fatalf("different repo with same basename must not restore repoA state: status=%q err=%v snap=%+v", stB, err, snapB)
	}
	// Even if someone copies repoA's checkpoint file onto repoB's storage key, canonical_repo_root verification fails closed!
	if err := os.WriteFile(filepath.Join(dir, scopeB.StorageKey()+".json"), rawDiskBytes, 0o600); err != nil {
		t.Fatal(err)
	}
	if _, stMismatch, err := store.LoadAndReconcile(scopeB, nil); !errors.Is(err, ErrJournalScopeMismatch) || stMismatch != "scope_mismatch" {
		t.Fatalf("copied cross-repo journal must fail closed ErrJournalScopeMismatch, got status=%q err=%v", stMismatch, err)
	}
	_ = store.ResetScope(scopeB)

	// 5. Duplicate & out-of-order lifecycle events (idempotent reconciliation, zero synthetic running)
	res1, err := store.ApplyLifecycleEvent(scopeA, JournalLifecycleEvent{
		EventID:    "ev-1",
		Seq:        5,
		TargetKind: "terminal",
		TargetID:   "pty_a1",
		State:      LifecycleProcessExited,
		Reason:     "clean_exit",
		BootID:     boot,
	})
	if err != nil || !res1.Applied || res1.Snapshot.Terminals[0].SavedState != LifecycleProcessExited {
		t.Fatalf("expected seq 5 applied, got res=%+v err=%v", res1, err)
	}
	// Duplicate event_id rejected
	resDup, err := store.ApplyLifecycleEvent(scopeA, JournalLifecycleEvent{
		EventID:    "ev-1",
		Seq:        6,
		TargetKind: "terminal",
		TargetID:   "pty_a1",
		State:      LifecycleInterrupted,
	})
	if err != nil || resDup.Applied || resDup.Reason != "duplicate_event_id" {
		t.Fatalf("expected duplicate_event_id rejection, got res=%+v err=%v", resDup, err)
	}
	// Out-of-order lower seq rejected
	resStale, err := store.ApplyLifecycleEvent(scopeA, JournalLifecycleEvent{
		EventID:    "ev-stale",
		Seq:        3,
		TargetKind: "terminal",
		TargetID:   "pty_a1",
		State:      LifecycleInterrupted,
	})
	if err != nil || resStale.Applied || resStale.Reason != "stale_or_out_of_order_seq" {
		t.Fatalf("expected stale_or_out_of_order_seq rejection, got res=%+v err=%v", resStale, err)
	}
	// Synthetic "running" event rejected
	resSynth, err := store.ApplyLifecycleEvent(scopeA, JournalLifecycleEvent{
		EventID:    "ev-synth",
		Seq:        7,
		TargetKind: "terminal",
		TargetID:   "pty_a1",
		State:      "running",
	})
	if err != nil || resSynth.Applied || resSynth.Reason != "synthetic_running_forbidden" {
		t.Fatalf("expected synthetic_running_forbidden rejection, got res=%+v err=%v", resSynth, err)
	}

	// 6. #21 temporary view refuses save/load without polluting persistent scopeA journal
	tempScope := scopeA
	tempScope.TemporaryView = true
	if _, err := store.Save(WorkspaceJournalSnapshot{Scope: tempScope, SelectedRepoID: "app"}); !errors.Is(err, ErrJournalTemporaryDenied) {
		t.Fatalf("temporary view save must fail ErrJournalTemporaryDenied, got %v", err)
	}
	if _, stTemp, err := store.LoadAndReconcile(tempScope, nil); !errors.Is(err, ErrJournalTemporaryDenied) || stTemp != "temporary_denied" {
		t.Fatalf("temporary view load must fail ErrJournalTemporaryDenied, got status=%q err=%v", stTemp, err)
	}
	stillGood, stGood, err := store.LoadAndReconcile(scopeA, nil)
	if err != nil || stGood != "restored" || stillGood.Revision != "rev_org_a" {
		t.Fatalf("temporary view polluted persistent journal: status=%q err=%v snap=%+v", stGood, err, stillGood)
	}

	// 7. Explicit bounded audited opt-in transcript policy still caps bytes & redacts secrets
	optInStore := NewJournalStore(t.TempDir()).
		WithBootIDFunc(func() string { return boot }).
		WithTranscriptRetentionPolicy(TranscriptRetentionConfig{
			Enabled:        true,
			MaxBytesPerTab: 64,
			AuditRef:       "audit:opt-in-policy-01",
		})
	optSaved, err := optInStore.Save(WorkspaceJournalSnapshot{
		Scope:                 scopeA,
		SelectedRepoID:        "app",
		PersistRawTranscripts: true,
		Terminals: []PersistedTerminalMeta{
			{
				SessionID:     "pty_optin",
				RepoID:        "app",
				SavedState:    terminal.StateRunning,
				RawTranscript: strings.Repeat("safe-line ", 20) + "ghp_12345678901234567890123456",
			},
		},
	})
	if err != nil {
		t.Fatalf("opt-in Save failed: %v", err)
	}
	if !optSaved.PersistRawTranscripts || optSaved.TranscriptRetentionPolicy != TranscriptRetentionOptInBounded || optSaved.TranscriptOptInAuditRef != "audit:opt-in-policy-01" {
		t.Fatalf("unexpected opt-in policy metadata: %+v", optSaved)
	}
	if len(optSaved.Terminals[0].TranscriptPreview) > 64 || strings.Contains(optSaved.Terminals[0].TranscriptPreview, "ghp_1234567890") {
		t.Fatalf("opt-in transcript must be bounded <=64B and redacted: %q", optSaved.Terminals[0].TranscriptPreview)
	}
}
