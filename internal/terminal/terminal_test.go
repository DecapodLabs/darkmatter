package terminal

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/creack/pty"
)

type mapResolver map[string]string

func (m mapResolver) ResolveRepoRoot(repoID string) (string, bool) {
	v, ok := m[repoID]
	return v, ok
}

func waitForOutput(t *testing.T, sub *Subscriber, needle string, timeout time.Duration) string {
	t.Helper()
	var buf bytes.Buffer
	deadline := time.After(timeout)
	for {
		if strings.Contains(buf.String(), needle) {
			return buf.String()
		}
		select {
		case chunk := <-sub.C():
			buf.Write(chunk)
		case <-sub.Done():
			// Drain buffered frames
			for {
				select {
				case chunk := <-sub.C():
					buf.Write(chunk)
				default:
					return buf.String()
				}
			}
		case <-deadline:
			t.Fatalf("timed out waiting for %q; got %q", needle, buf.String())
		}
	}
}

func TestTerminalRealPTYWorktreeResizeUnicodeInterruptReconnectAndOrphanReap(t *testing.T) {
	repoDir := t.TempDir()
	subDir := filepath.Join(repoDir, "pkg")
	if err := os.MkdirAll(subDir, 0o755); err != nil {
		t.Fatal(err)
	}
	// Initialize real git repository so we verify git cwd/worktree inside the PTY
	if out, err := exec.Command("git", "init", repoDir).CombinedOutput(); err != nil {
		t.Fatalf("git init: %v (%s)", err, string(out))
	}

	mgr := NewManager(ManagerOptions{
		Enabled:      true,
		RepoResolver: mapResolver{"demo": repoDir},
		DefaultShell: "/bin/sh",
	})
	defer mgr.Close()

	sess, err := mgr.Create(CreateRequest{
		RepoID:           "demo",
		Cwd:              "pkg",
		UserID:           "engineer-1",
		AuthorityProfile: AuthorityTrustedLocalHumanShell,
		Command:          "/bin/sh",
		Args:             []string{"-i"},
		Cols:             100,
		Rows:             28,
	})
	if err != nil {
		t.Fatalf("Create PTY: %v", err)
	}

	info := sess.Info(true)
	if info.State != StateRunning || info.GrantsProof {
		t.Fatalf("expected running non-proof-granting session, got %+v", info)
	}
	if !strings.HasSuffix(info.CanonicalCwd, filepath.Join(filepath.Base(repoDir), "pkg")) {
		t.Fatalf("unexpected canonical cwd %q", info.CanonicalCwd)
	}

	sub1, _ := sess.Subscribe()

	// 1. Verify git repo cwd & Unicode/grapheme output (avoid matching echoed input)
	if err := sess.WriteInput([]byte("printf '%s:%s\\n' \"$(git rev-parse --is-inside-work-tree)\" \"UNI_OK_日本語_🚀\"\n")); err != nil {
		t.Fatal(err)
	}
	out1 := waitForOutput(t, sub1, "true:UNI_OK_日本語_🚀", 4*time.Second)
	if !strings.Contains(out1, "true:UNI_OK_日本語_🚀") {
		t.Fatalf("expected git rev-parse true and Unicode output, got %q", out1)
	}

	// 2. Verify SIGWINCH resize propagates to kernel PTY winsize (hermetic, no external stty needed)
	if err := sess.Resize(132, 41); err != nil {
		t.Fatalf("Resize: %v", err)
	}
	gotRows, gotCols, err := pty.Getsize(sess.ptmx)
	if err != nil {
		t.Fatalf("pty.Getsize: %v", err)
	}
	if gotRows != 41 || gotCols != 132 {
		t.Fatalf("expected PTY size 41x132, got %dx%d", gotRows, gotCols)
	}

	// 3. Verify disconnect + reconnect preserves live shell & replays scrollback
	sess.Unsubscribe(sub1)
	if err := sess.WriteInput([]byte("printf '%s_%s\\n' REATTACH MARKER_42\n")); err != nil {
		t.Fatal(err)
	}
	time.Sleep(150 * time.Millisecond)
	sub2, replay := sess.Subscribe()
	if !strings.Contains(string(replay), "REATTACH_MARKER_42") {
		waitForOutput(t, sub2, "REATTACH_MARKER_42", 3*time.Second)
	}

	// 4. Verify SIGINT interrupts a blocked shell command without killing shell (pure /bin/sh builtin)
	if err := sess.WriteInput([]byte("read _wait_for_sigint\n")); err != nil {
		t.Fatal(err)
	}
	time.Sleep(120 * time.Millisecond)
	if err := sess.WriteInput([]byte{0x03}); err != nil { // Ctrl+C
		t.Fatal(err)
	}
	if err := sess.WriteInput([]byte("printf '%s_%s\\n' AFTER SIGINT_OK\n")); err != nil {
		t.Fatal(err)
	}
	waitForOutput(t, sub2, "AFTER_SIGINT_OK", 4*time.Second)

	// 5. Verify high-volume output backpressure does not deadlock (pure /bin/sh loop)
	if err := sess.WriteInput([]byte("i=0; while [ $i -lt 1500 ]; do printf 'LINE_%04d_abcdefghijklmnopqrstuvwxyz0123456789\\n' $i; i=$((i+1)); done; printf '%s_%s\\n' FLOOD DONE\n")); err != nil {
		t.Fatal(err)
	}
	waitForOutput(t, sub2, "FLOOD_DONE", 6*time.Second)

	// 6. Spawn zero-CPU blocking child inside session via FIFO and verify Terminate reaps the entire process group
	fifoPath := filepath.Join(t.TempDir(), "hold.fifo")
	if err := syscall.Mkfifo(fifoPath, 0o600); err != nil {
		t.Fatalf("Mkfifo: %v", err)
	}
	if err := sess.WriteInput([]byte("(/bin/sh -c 'read _hold < \"" + fifoPath + "\"') & printf '%s_%s\\n' CHILD STARTED\n")); err != nil {
		t.Fatal(err)
	}
	waitForOutput(t, sub2, "CHILD_STARTED", 4*time.Second)
	pgid := sess.Info(false).PGID

	if err := mgr.Terminate(sess.id, "test_cleanup"); err != nil {
		t.Fatalf("Terminate: %v", err)
	}
	if st := sess.Info(false).State; st != StateTerminated {
		t.Fatalf("expected terminated state, got %q", st)
	}
	// Process group must be dead (ESRCH)
	time.Sleep(80 * time.Millisecond)
	if err := syscall.Kill(-pgid, 0); err == nil {
		t.Fatalf("process group %d still alive after Terminate (orphan leak)", pgid)
	}
}

func TestTerminalSecurityDenialsAndEscapeSanitizer(t *testing.T) {
	repoDir := t.TempDir()
	outsideDir := t.TempDir()
	symlinkEscape := filepath.Join(repoDir, "escape-link")
	if err := os.Symlink(outsideDir, symlinkEscape); err != nil {
		t.Fatal(err)
	}

	// Read-only manager MUST refuse PTY creation fail-closed
	roMgr := NewManager(ManagerOptions{Enabled: false, RepoResolver: mapResolver{"demo": repoDir}})
	if _, err := roMgr.Create(CreateRequest{RepoID: "demo"}); err != ErrTerminalDisabled {
		t.Fatalf("expected ErrTerminalDisabled in read-only mode, got %v", err)
	}

	mgr := NewManager(ManagerOptions{Enabled: true, RepoResolver: mapResolver{"demo": repoDir}})
	defer mgr.Close()

	// Unregistered repo rejected
	if _, err := mgr.Create(CreateRequest{RepoID: "unknown-repo"}); err != ErrRepoForbidden {
		t.Fatalf("expected ErrRepoForbidden, got %v", err)
	}
	// Path traversal rejected
	if _, err := mgr.Create(CreateRequest{RepoID: "demo", Cwd: "../../etc"}); err == nil {
		t.Fatal("expected path traversal rejection")
	}
	// Symlink escaping repo root rejected
	if _, err := mgr.Create(CreateRequest{RepoID: "demo", Cwd: "escape-link"}); err == nil {
		t.Fatal("expected symlink escape rejection")
	}
	// Managed agent execution without task_id rejected
	if _, err := mgr.Create(CreateRequest{RepoID: "demo", AuthorityProfile: AuthorityManagedAgentExecution}); err == nil {
		t.Fatal("expected managed_agent_execution without task_id to be rejected")
	}

	// Escape sanitizer strips OSC 52 clipboard exfil, javascript:/file:/localhost OSC 8 links, and oversized floods
	san := NewEscapeSanitizer()
	malicious := []byte(
		"safe-before" +
			"\x1b]52;c;c2VjcmV0\x07" +
			"\x1b]8;;javascript:alert(1)\x1b\\bad\x1b]8;;\x1b\\" +
			"\x1b]8;;file:///etc/passwd\x07passwd\x1b]8;;\x07" +
			"\x1b]8;;http://127.0.0.1:3000/api\x07local\x1b]8;;\x07" +
			"\x1b]8;;https://decapodlabs.ai/docs/\x1b\\docs\x1b]8;;\x1b\\" +
			"\x1b]1337;File=name=pwned\x07" +
			"safe-after",
	)
	out := string(san.Sanitize(malicious))
	if strings.Contains(out, "c2VjcmV0") || strings.Contains(out, "javascript:") ||
		strings.Contains(out, "file:///etc/passwd") || strings.Contains(out, "127.0.0.1") ||
		strings.Contains(out, "1337") {
		t.Fatalf("malicious escape leaked through sanitizer: %q", out)
	}
	if !strings.Contains(out, "safe-before") || !strings.Contains(out, "safe-after") || !strings.Contains(out, "https://decapodlabs.ai/docs/") {
		t.Fatalf("safe output/https link unexpectedly stripped: %q", out)
	}
	stats := san.Stats()
	if stats.BlockedOSC52 != 1 || stats.BlockedUnsafeOSC < 4 {
		t.Fatalf("unexpected sanitizer stats: %+v", stats)
	}
}

func TestTerminalBoundedExitedRetentionAndActivePreservingReclaim124(t *testing.T) {
	repoDir := t.TempDir()
	mgr := NewManager(ManagerOptions{
		Enabled:           true,
		RepoResolver:      mapResolver{"demo": repoDir},
		DefaultShell:      "/bin/sh",
		MaxSessions:       8,
		MaxExitedSessions: 3,
	})
	defer mgr.Close()

	// Keep one live user session running across burst open/close and explicit reclaim.
	live, err := mgr.Create(CreateRequest{
		RepoID:  "demo",
		Command: "/bin/sh",
		Args:    []string{"-i"},
	})
	if err != nil {
		t.Fatalf("create live session: %v", err)
	}
	sub, _ := live.Subscribe()
	defer live.Unsubscribe(sub)

	// Open and exit 7 short-lived sessions to verify exited retention stays strictly bounded.
	for i := 0; i < 7; i++ {
		s, err := mgr.Create(CreateRequest{
			RepoID:  "demo",
			Command: "/bin/sh",
			Args:    []string{"-c", "printf 'burst_output_%04d\\n' " + strings.Repeat("x", 256)},
		})
		if err != nil {
			t.Fatalf("create burst session %d: %v", i, err)
		}
		select {
		case <-s.closedCh:
		case <-time.After(4 * time.Second):
			t.Fatalf("burst session %d did not exit in time", i)
		}
	}
	// Give onEnded pruning a moment to settle.
	time.Sleep(40 * time.Millisecond)

	snap := mgr.ResourceSnapshot(true)
	if snap.ActiveSessions != 1 {
		t.Fatalf("expected 1 active session, got %+v", snap)
	}
	if snap.ExitedRetainedSessions > 3 {
		t.Fatalf("expected exited retained sessions <= 3, got %+v", snap)
	}
	if snap.ActiveProcessCount < 1 {
		t.Fatalf("expected truthful active process count >= 1, got %+v", snap)
	}

	// Explicit reclaim frees exited sessions & scrollback without touching active user session.
	removed, _ := mgr.ReclaimExited(0)
	if removed == 0 {
		t.Fatalf("expected ReclaimExited(0) to remove retained exited sessions, got removed=0")
	}
	after := mgr.ResourceSnapshot(true)
	if after.ActiveSessions != 1 || after.ExitedRetainedSessions != 0 {
		t.Fatalf("expected 1 active and 0 exited sessions after reclaim, got %+v", after)
	}
	if err := live.WriteInput([]byte("printf '%s_%s\\n' STILL ALIVE_124\n")); err != nil {
		t.Fatalf("active session must remain writable after reclaim: %v", err)
	}
	waitForOutput(t, sub, "STILL_ALIVE_124", 4*time.Second)
}
