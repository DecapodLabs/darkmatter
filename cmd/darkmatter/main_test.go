package main

import (
	"bufio"
	"bytes"
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/DecapodLabs/darkmatter/internal/manifold"
	"github.com/DecapodLabs/darkmatter/internal/snapshot"
	_ "modernc.org/sqlite"
)

func TestSavedObservationReplaysAcrossCLIProcesses(t *testing.T) {
	const childFile = "DARKMATTER_TEST_SAVED_OBSERVATION"
	if path := os.Getenv(childFile); path != "" {
		os.Exit(run([]string{"--snapshot", path, "--addr", "127.0.0.1:0"}))
	}

	record := snapshot.FixtureSnapshot()
	record.Source.Mode = "local_sqlite"
	record.Source.Freshness = "live"
	record.Source.HeadSHA = strings.Repeat("a", 40)
	record.Source.Watermark = "test-replay-seq:42"
	path := filepath.Join(t.TempDir(), "recorded-observation.json")
	original, err := json.Marshal(record)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, original, 0o600); err != nil {
		t.Fatal(err)
	}

	replay := func() []byte {
		t.Helper()
		ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
		defer cancel()
		child := exec.CommandContext(ctx, os.Args[0], "-test.run=^TestSavedObservationReplaysAcrossCLIProcesses$")
		child.Env = append(os.Environ(), childFile+"="+path)
		stdout, err := child.StdoutPipe()
		if err != nil {
			t.Fatal(err)
		}
		child.Stderr = os.Stderr
		if err := child.Start(); err != nil {
			t.Fatal(err)
		}
		defer func() {
			if child.ProcessState == nil {
				_ = child.Process.Kill()
				_ = child.Wait()
			}
		}()
		var url string
		scanner := bufio.NewScanner(stdout)
		for scanner.Scan() {
			if address, found := strings.CutPrefix(strings.TrimSpace(scanner.Text()), "URL:"); found {
				url = strings.TrimSpace(address)
				break
			}
		}
		if url == "" {
			t.Fatal("snapshot server failed to announce its loopback URL")
		}
		get := func(path string) []byte {
			t.Helper()
			req, err := http.NewRequestWithContext(ctx, http.MethodGet, url+path, nil)
			if err != nil {
				t.Fatal(err)
			}
			res, err := http.DefaultClient.Do(req)
			if err != nil {
				t.Fatal(err)
			}
			defer res.Body.Close()
			body, err := io.ReadAll(res.Body)
			if err != nil || res.StatusCode != http.StatusOK || res.Header.Get("Cache-Control") != "no-store" {
				t.Fatalf("%s returned HTTP %d, cache %q, read error %v", path, res.StatusCode, res.Header.Get("Cache-Control"), err)
			}
			return body
		}
		body := get("/api/v1/snapshot")
		var horizon snapshot.HorizonSnapshot
		if err := json.Unmarshal(get("/api/v1/horizon"), &horizon); err != nil {
			t.Fatal(err)
		}
		if len(horizon.Repositories) != 1 || !horizon.Repositories[0].Replayed || horizon.Repositories[0].Posture != "historical_observation" ||
			horizon.Totals.TotalVerifiedDone != 0 || horizon.Totals.TotalActiveLeases != 0 {
			t.Fatalf("saved evidence entered current Horizon totals: %+v", horizon)
		}
		if err := child.Process.Signal(os.Interrupt); err != nil {
			t.Fatal(err)
		}
		if err := child.Wait(); err != nil {
			t.Fatalf("snapshot server shutdown: %v", err)
		}
		return body
	}

	before, after := replay(), replay()
	if !bytes.Equal(before, after) {
		t.Fatal("saved observation changed across process restart")
	}
	var observed snapshot.Snapshot
	if err := json.Unmarshal(after, &observed); err != nil {
		t.Fatal(err)
	}
	if !observed.Source.Replayed || observed.Source.Freshness != "stale" || observed.Source.CapturedFreshness != "live" ||
		observed.GeneratedAt != record.GeneratedAt || observed.Source.HeadSHA != record.Source.HeadSHA || observed.Source.Watermark != record.Source.Watermark ||
		len(observed.Proofs) != len(record.Proofs) || observed.Summary.TasksVerifiedDone != record.Summary.TasksVerifiedDone {
		t.Fatalf("replay lost its recorded provenance: %+v", observed.Source)
	}
	retained, err := os.ReadFile(path)
	if err != nil || !bytes.Equal(original, retained) {
		t.Fatalf("snapshot input changed during replay: %v", err)
	}
}

func TestCLIRejectsNonLoopbackAndPrintsVersion(t *testing.T) {
	if code := run([]string{"--version"}); code != 0 {
		t.Fatalf("expected --version exit 0, got %d", code)
	}
	if code := run([]string{"--addr=0.0.0.0:3000"}); code == 0 {
		t.Fatalf("expected non-loopback bind 0.0.0.0:3000 to be refused")
	}
	if !isLoopbackAddr("127.0.0.1:3000") || !isLoopbackAddr("localhost:8080") || !isLoopbackAddr("[::1]:3000") {
		t.Fatalf("expected loopback addresses to be permitted")
	}
	if isLoopbackAddr("0.0.0.0:3000") || isLoopbackAddr("192.168.1.10:3000") {
		t.Fatalf("expected non-loopback addresses to be rejected")
	}
}

func TestExplicitCheckoutDuringScanIsNeverSilentlyReplaced(t *testing.T) {
	root := t.TempDir()
	var output, diagnostics bytes.Buffer
	code := runWithWriters([]string{"--repo", filepath.Join(root, "missing"), "--scan", root, "--addr", "127.0.0.1:0"}, &output, &diagnostics)
	if code != 2 || output.Len() != 0 || !strings.Contains(diagnostics.String(), "--repo must select") {
		t.Fatalf("invalid explicit selection returned %d, stdout %q, stderr %q", code, output.String(), diagnostics.String())
	}
}

func TestCLIExportProjectionReadOnlyAndDeterministic(t *testing.T) {
	dir := t.TempDir()
	runGit := func(args ...string) string {
		t.Helper()
		cmd := exec.Command("git", append([]string{"-C", dir}, args...)...)
		cmd.Env = append(os.Environ(),
			"GIT_AUTHOR_NAME=CLI Test",
			"GIT_AUTHOR_EMAIL=cli@example.invalid",
			"GIT_COMMITTER_NAME=CLI Test",
			"GIT_COMMITTER_EMAIL=cli@example.invalid",
			"GIT_AUTHOR_DATE=2026-12-02T12:00:00Z",
			"GIT_COMMITTER_DATE=2026-12-02T12:00:00Z",
		)
		out, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("git %v failed: %v\n%s", args, err, string(out))
		}
		return strings.TrimSpace(string(out))
	}
	writeFile := func(rel, content string) {
		t.Helper()
		full := filepath.Join(dir, rel)
		if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			t.Fatalf("mkdir %s: %v", rel, err)
		}
		if err := os.WriteFile(full, []byte(content), 0o644); err != nil {
			t.Fatalf("write %s: %v", rel, err)
		}
	}

	runGit("init", "-b", "main")
	writeFile("go.mod", "module example.com/cli\n\ngo 1.24\n")
	writeFile("internal/engine/engine.go", "package engine\n\n// RAW_SOURCE_CANARY_CLI\nfunc Run() int { return 1 }\n")
	runGit("add", ".")
	runGit("commit", "-m", "feat: initial engine")
	c1 := runGit("rev-parse", "HEAD")

	writeFile("cmd/cli/main.go", "package main\n\nimport \"example.com/cli/internal/engine\"\n\nfunc main() { _ = engine.Run() }\n")
	runGit("add", ".")
	runGit("commit", "-m", "feat: add cli entrypoint (#2)")
	c2 := runGit("rev-parse", "HEAD")

	var out1, err1 bytes.Buffer
	code := runWithWriters([]string{"-repo", dir, "-export-projection"}, &out1, &err1)
	if code != 0 {
		t.Fatalf("expected exit 0, got %d (stderr=%s)", code, err1.String())
	}
	if err1.Len() != 0 {
		t.Fatalf("expected empty stderr, got %q", err1.String())
	}

	var bundle manifold.ProjectionBundleV1
	if err := json.Unmarshal(out1.Bytes(), &bundle); err != nil {
		t.Fatalf("failed to unmarshal CLI bundle JSON: %v", err)
	}
	hex40 := regexp.MustCompile(`^[0-9a-f]{40}$`)
	if bundle.SchemaVersion != manifold.ProjectionBundleSchemaVersion {
		t.Fatalf("schema_version=%q", bundle.SchemaVersion)
	}
	if bundle.CommitSHA != c2 || !hex40.MatchString(bundle.CommitSHA) {
		t.Fatalf("commit_sha=%q, want %q", bundle.CommitSHA, c2)
	}
	if !hex40.MatchString(bundle.TreeSHA) {
		t.Fatalf("tree_sha=%q is not 40-hex", bundle.TreeSHA)
	}
	if bundle.PredecessorSHA == nil || *bundle.PredecessorSHA != c1 {
		t.Fatalf("predecessor_sha=%v, want %q", bundle.PredecessorSHA, c1)
	}
	if bundle.ProducerVersion != "darkmatter/"+Version {
		t.Fatalf("producer_version=%q, want darkmatter/%s", bundle.ProducerVersion, Version)
	}
	if bundle.LayoutRevision != "manifold-v3.1" {
		t.Fatalf("layout_revision=%q, want manifold-v3.1", bundle.LayoutRevision)
	}
	if len(bundle.Units) < 3 {
		t.Fatalf("expected >= 3 units (overview, delta, components), got %d", len(bundle.Units))
	}
	if bundle.Units[0].UnitKind != "overview" || bundle.Units[1].UnitKind != "delta" {
		t.Fatalf("expected overview then delta, got %s then %s", bundle.Units[0].UnitKind, bundle.Units[1].UnitKind)
	}
	for i, u := range bundle.Units {
		sum := sha256.Sum256(u.Payload)
		want := "sha256:" + hex.EncodeToString(sum[:])
		if u.ContentDigest != want {
			t.Fatalf("unit[%d] digest=%q, want %q", i, u.ContentDigest, want)
		}
		if len(u.Payload) > manifold.MaxProjectionUnitBytes {
			t.Fatalf("unit[%d] payload %d exceeds 256 KiB", i, len(u.Payload))
		}
		if strings.Contains(string(u.Payload), "RAW_SOURCE_CANARY_CLI") {
			t.Fatalf("unit[%d] leaked raw source code!", i)
		}
	}

	var out2, err2 bytes.Buffer
	if code := runWithWriters([]string{"-repo", dir, "-export-projection"}, &out2, &err2); code != 0 {
		t.Fatalf("second invocation failed with %d: %s", code, err2.String())
	}
	if !bytes.Equal(out1.Bytes(), out2.Bytes()) {
		t.Fatalf("expected deterministic identical stdout across repeated -export-projection runs")
	}

	var outRev, errRev bytes.Buffer
	if code := runWithWriters([]string{"-repo", dir, "-export-projection", "-rev", c1}, &outRev, &errRev); code != 0 {
		t.Fatalf("-rev invocation failed with %d: %s", code, errRev.String())
	}
	var revBundle manifold.ProjectionBundleV1
	if err := json.Unmarshal(outRev.Bytes(), &revBundle); err != nil {
		t.Fatalf("unmarshal -rev bundle: %v", err)
	}
	if revBundle.CommitSHA != c1 || revBundle.PredecessorSHA != nil {
		t.Fatalf("unexpected -rev bundle commit/predecessor: %s / %v", revBundle.CommitSHA, revBundle.PredecessorSHA)
	}

	if st := runGit("status", "--porcelain"); st != "" {
		t.Fatalf("expected zero git working-tree mutations, got:\n%s", st)
	}
}

func TestCLIComponentsAndAmnionSubcommands(t *testing.T) {

	var vOut, vErr bytes.Buffer
	if code := runWithWriters([]string{"--version"}, &vOut, &vErr); code != 0 {
		t.Fatalf("--version exit=%d stderr=%s", code, vErr.String())
	}
	if !strings.Contains(vOut.String(), "darkmatter "+Version) || !strings.Contains(vOut.String(), "runtime:") {
		t.Fatalf("unexpected --version output: %q", vOut.String())
	}

	var cOut, cErr bytes.Buffer
	if code := runWithWriters([]string{"components", "--json"}, &cOut, &cErr); code != 0 {
		t.Fatalf("components --json exit=%d stderr=%s", code, cErr.String())
	}
	var st map[string]any
	if err := json.Unmarshal(cOut.Bytes(), &st); err != nil {
		t.Fatalf("decode components json: %v\n%s", err, cOut.String())
	}
	if st["schema_version"] != "darkmatter.bundle.v1" {
		t.Fatalf("unexpected schema_version: %+v", st["schema_version"])
	}

	devDir := t.TempDir()
	repoDir := t.TempDir()
	fakeAmnion := filepath.Join(devDir, "amnion")
	script := "#!/bin/sh\necho \"AMNION_OK:$*\"\n"
	if err := os.WriteFile(fakeAmnion, []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("DARKMATTER_DEV_COMPONENTS_DIR", devDir)

	var aOut, aErr bytes.Buffer
	if code := runWithWriters([]string{"amnion", "--repo", repoDir}, &aOut, &aErr); code != 0 {
		t.Fatalf("darkmatter amnion exit=%d stderr=%s", code, aErr.String())
	}
	if !strings.Contains(aOut.String(), "AMNION_OK:--repo "+repoDir) {
		t.Fatalf("unexpected amnion subcommand stdout: %q", aOut.String())
	}
}

func TestDesktopPresentationGuardsAndResolution(t *testing.T) {
	var buf bytes.Buffer
	if isInteractiveTerminal(&buf) {
		t.Fatalf("bytes.Buffer must never be detected as an interactive terminal")
	}

	tmpDir := t.TempDir()
	fakeDesktop := filepath.Join(tmpDir, "DarkmatterDesktop")
	if err := os.WriteFile(fakeDesktop, []byte("#!/bin/sh\nexit 0\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("DARKMATTER_DESKTOP_BIN", fakeDesktop)
	if got := resolveDesktopAppExecutable(); got != fakeDesktop {
		t.Fatalf("expected resolveDesktopAppExecutable=%q, got %q", fakeDesktop, got)
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	if cmd, _ := startDesktopPresentation(ctx, cancel, "http://127.0.0.1:3000", false, false, &buf); cmd != nil {
		t.Fatalf("expected non-TTY stdout not to launch desktop window")
	}
	if cmd, _ := startDesktopPresentation(ctx, cancel, "http://127.0.0.1:3000", true, false, os.Stdout); cmd != nil {
		t.Fatalf("expected -no-open not to launch desktop window")
	}
	t.Setenv("DARKMATTER_NO_DESKTOP", "1")
	if cmd, _ := startDesktopPresentation(ctx, cancel, "http://127.0.0.1:3000", false, false, os.Stdout); cmd != nil {
		t.Fatalf("expected DARKMATTER_NO_DESKTOP=1 not to launch desktop window")
	}
}

func TestCLIPortCollisionReturnsActionableError(t *testing.T) {
	occupied, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("reserve loopback port: %v", err)
	}
	defer occupied.Close()

	_, portStr, err := net.SplitHostPort(occupied.Addr().String())
	if err != nil {
		t.Fatalf("split host/port: %v", err)
	}
	var out, errBuf bytes.Buffer
	code := runWithWriters([]string{"--fixture", "--no-open", "--port", portStr}, &out, &errBuf)
	if code != 1 {
		t.Fatalf("expected exit 1 on port collision, got %d (stderr=%q)", code, errBuf.String())
	}
	if out.Len() != 0 {
		t.Fatalf("expected empty stdout on bind collision, got %q", out.String())
	}
	diag := errBuf.String()
	if !strings.Contains(diag, "EADDRINUSE") || !strings.Contains(diag, "already in use") || !strings.Contains(diag, "--port") {
		t.Fatalf("expected actionable EADDRINUSE diagnostic with --port hint, got %q", diag)
	}
	if strings.Contains(diag, "panic:") || strings.Contains(diag, "goroutine ") {
		t.Fatalf("port collision diagnostic must never emit panic/stack dump: %q", diag)
	}

	for _, badPort := range []string{"-1", "70000"} {
		var bOut, bErr bytes.Buffer
		if got := runWithWriters([]string{"--fixture", "--no-open", "--port", badPort}, &bOut, &bErr); got != 2 {
			t.Fatalf("expected exit 2 for --port %s, got %d (stderr=%q)", badPort, got, bErr.String())
		}
		if !strings.Contains(bErr.String(), "invalid --port") {
			t.Fatalf("expected invalid --port diagnostic for %s, got %q", badPort, bErr.String())
		}
	}
}

func TestCLIGracefulShutdownOnSIGTERMAndSIGINT(t *testing.T) {
	const childEnv = "DARKMATTER_TEST_GRACEFUL_CHILD"
	if os.Getenv(childEnv) == "1" {
		os.Exit(run([]string{"--fixture", "--no-open", "--addr", "127.0.0.1:0"}))
	}

	for _, sig := range []os.Signal{syscall.SIGTERM, syscall.SIGINT} {
		t.Run(sig.String(), func(t *testing.T) {
			ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
			defer cancel()

			child := exec.CommandContext(ctx, os.Args[0], "-test.run=^TestCLIGracefulShutdownOnSIGTERMAndSIGINT$")
			child.Env = append(os.Environ(), childEnv+"=1")
			stdout, err := child.StdoutPipe()
			if err != nil {
				t.Fatal(err)
			}
			var stderr bytes.Buffer
			child.Stderr = &stderr
			if err := child.Start(); err != nil {
				t.Fatal(err)
			}
			defer func() {
				if child.ProcessState == nil {
					_ = child.Process.Kill()
					_ = child.Wait()
				}
			}()

			var url, modeLine string
			scanner := bufio.NewScanner(stdout)
			for scanner.Scan() {
				line := strings.TrimSpace(scanner.Text())
				if strings.HasPrefix(line, "Mode:") {
					modeLine = line
				}
				if address, found := strings.CutPrefix(line, "URL:"); found {
					url = strings.TrimSpace(address)
					break
				}
			}
			if url == "" {
				t.Fatalf("server failed to print loopback URL (stderr=%q)", stderr.String())
			}
			if !strings.Contains(modeLine, "OFFLINE FIXTURE") {
				t.Fatalf("expected OFFLINE FIXTURE startup Mode line, got %q", modeLine)
			}

			sseReq, err := http.NewRequestWithContext(ctx, http.MethodGet, url+"/api/v1/events", nil)
			if err != nil {
				t.Fatal(err)
			}
			sseResp, err := http.DefaultClient.Do(sseReq)
			if err != nil {
				t.Fatalf("connect SSE: %v", err)
			}
			defer sseResp.Body.Close()
			if sseResp.StatusCode != http.StatusOK {
				t.Fatalf("SSE HTTP %d", sseResp.StatusCode)
			}

			sseReader := bufio.NewReader(sseResp.Body)
			line, err := sseReader.ReadString('\n')
			if err != nil || !strings.Contains(line, "event: connected") {
				t.Fatalf("expected connected SSE frame, got %q (err=%v)", line, err)
			}

			hResp, err := http.Get(url + "/api/v1/health")
			if err != nil {
				t.Fatalf("GET /api/v1/health: %v", err)
			}
			var health map[string]any
			if err := json.NewDecoder(hResp.Body).Decode(&health); err != nil {
				hResp.Body.Close()
				t.Fatalf("decode health: %v", err)
			}
			hResp.Body.Close()
			if health["is_fixture"] != true || health["projection_kind"] != "offline_fixture" {
				t.Fatalf("expected unmistakable offline_fixture health metadata, got %+v", health)
			}

			if err := child.Process.Signal(sig); err != nil {
				t.Fatalf("signal %s: %v", sig, err)
			}
			waitDone := make(chan error, 1)
			go func() { waitDone <- child.Wait() }()
			select {
			case waitErr := <-waitDone:
				if waitErr != nil {
					t.Fatalf("expected clean exit 0 on %s, got %v (stderr=%q)", sig, waitErr, stderr.String())
				}
			case <-time.After(3 * time.Second):
				t.Fatalf("server hung during graceful shutdown on %s with open SSE stream", sig)
			}
		})
	}
}

func snapshotDirSHA256(t *testing.T, root string) map[string]string {
	t.Helper()
	inventory := make(map[string]string)
	err := filepath.WalkDir(root, func(p string, d os.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		rel, err := filepath.Rel(root, p)
		if err != nil {
			return err
		}
		if rel == "." {
			return nil
		}
		if d.IsDir() {
			inventory[rel+"/"] = "dir"
			return nil
		}
		raw, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		sum := sha256.Sum256(raw)
		inventory[rel] = hex.EncodeToString(sum[:])
		return nil
	})
	if err != nil {
		t.Fatalf("hash directory %s: %v", root, err)
	}
	return inventory
}

func makeTempDecapodGitRepo(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	runGit := func(args ...string) {
		t.Helper()
		cmd := exec.Command("git", append([]string{"-C", dir}, args...)...)
		cmd.Env = append(os.Environ(),
			"GIT_AUTHOR_NAME=Release Qualification",
			"GIT_AUTHOR_EMAIL=qual@example.invalid",
			"GIT_COMMITTER_NAME=Release Qualification",
			"GIT_COMMITTER_EMAIL=qual@example.invalid",
			"GIT_AUTHOR_DATE=2026-12-05T12:00:00Z",
			"GIT_COMMITTER_DATE=2026-12-05T12:00:00Z",
		)
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, string(out))
		}
	}
	runGit("init", "-b", "main")
	if err := os.WriteFile(filepath.Join(dir, "go.mod"), []byte("module example.com/qual\n\ngo 1.24\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(dir, "pkg", "core"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "pkg", "core", "core.go"), []byte("package core\n\nfunc Value() int { return 42 }\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	runGit("add", ".")
	runGit("commit", "-m", "feat: seed qualification repository")

	dataDir := filepath.Join(dir, ".decapod", "data")
	if err := os.MkdirAll(dataDir, 0o755); err != nil {
		t.Fatal(err)
	}
	dbPath := filepath.Join(dataDir, "decapod.db")
	db, err := sql.Open("sqlite", dbPath)
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}
	if _, err := db.Exec(`CREATE TABLE tasks (
		id TEXT PRIMARY KEY,
		title TEXT NOT NULL,
		status TEXT NOT NULL,
		priority TEXT NOT NULL DEFAULT 'medium',
		assigned_to TEXT NOT NULL DEFAULT '',
		created_at TEXT NOT NULL DEFAULT '2026-12-05T12:00:00Z',
		updated_at TEXT NOT NULL DEFAULT '2026-12-05T12:00:00Z'
	);
	INSERT INTO tasks (id, title, status, priority) VALUES ('todo_qual_1', 'Verify read-only invariance', 'open', 'high');`); err != nil {
		db.Close()
		t.Fatalf("seed sqlite: %v", err)
	}
	if err := db.Close(); err != nil {
		t.Fatalf("close sqlite: %v", err)
	}
	return dir
}

func TestCLIObservationZeroWriteInvarianceAndUnavailableInteractionDegradation(t *testing.T) {
	const childRepoEnv = "DARKMATTER_TEST_REAL_REPO_CHILD"
	if target := os.Getenv(childRepoEnv); target != "" {
		os.Exit(run([]string{"--repo", target, "--no-open", "--addr", "127.0.0.1:0"}))
	}

	repoDir := makeTempDecapodGitRepo(t)
	beforeHashes := snapshotDirSHA256(t, repoDir)

	decoyDir := t.TempDir()
	canaryPath := filepath.Join(decoyDir, "PATH_WAS_SUBSTITUTED")
	for _, bin := range []string{"pincher", "amnion", "decapod"} {
		script := fmt.Sprintf("#!/bin/sh\necho substituted > %q\nexit 0\n", canaryPath)
		if err := os.WriteFile(filepath.Join(decoyDir, bin), []byte(script), 0o755); err != nil {
			t.Fatal(err)
		}
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	child := exec.CommandContext(ctx, os.Args[0], "-test.run=^TestCLIObservationZeroWriteInvarianceAndUnavailableInteractionDegradation$")
	child.Env = append(os.Environ(),
		childRepoEnv+"="+repoDir,
		"DARKMATTER_DEV_COMPONENTS_DIR=",
		"PATH="+decoyDir+string(os.PathListSeparator)+os.Getenv("PATH"),
	)
	stdout, err := child.StdoutPipe()
	if err != nil {
		t.Fatal(err)
	}
	var stderr bytes.Buffer
	child.Stderr = &stderr
	if err := child.Start(); err != nil {
		t.Fatal(err)
	}
	defer func() {
		if child.ProcessState == nil {
			_ = child.Process.Kill()
			_ = child.Wait()
		}
	}()

	var url, modeLine, amnionLine string
	scanner := bufio.NewScanner(stdout)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if strings.HasPrefix(line, "Mode:") {
			modeLine = line
		}
		if strings.HasPrefix(line, "Amnion:") {
			amnionLine = line
		}
		if address, found := strings.CutPrefix(line, "URL:"); found {
			url = strings.TrimSpace(address)
			break
		}
	}
	if url == "" {
		t.Fatalf("real-repo server failed to announce URL (stderr=%q)", stderr.String())
	}
	if !strings.Contains(modeLine, "REAL PROJECTION") || strings.Contains(modeLine, "OFFLINE FIXTURE") {
		t.Fatalf("expected REAL PROJECTION Mode line, got %q", modeLine)
	}
	if !strings.Contains(amnionLine, "degraded") || !strings.Contains(amnionLine, "PATH never substituted") {
		t.Fatalf("expected explicit degraded interaction startup line, got %q", amnionLine)
	}

	hResp, err := http.Get(url + "/api/v1/health")
	if err != nil {
		t.Fatalf("GET /api/v1/health: %v", err)
	}
	var health struct {
		Mode                string   `json:"mode"`
		ProjectionKind      string   `json:"projection_kind"`
		IsFixture           bool     `json:"is_fixture"`
		ModeLabel           string   `json:"mode_label"`
		ReadOnly            bool     `json:"read_only"`
		ObservationReadOnly bool     `json:"observation_read_only"`
		InteractionDegraded bool     `json:"interaction_degraded"`
		DegradedComponents  []string `json:"degraded_components"`
	}
	if err := json.NewDecoder(hResp.Body).Decode(&health); err != nil {
		hResp.Body.Close()
		t.Fatalf("decode health: %v", err)
	}
	hResp.Body.Close()
	if health.Mode != "local_sqlite" || health.ProjectionKind != "real_projection" || health.IsFixture ||
		!strings.Contains(health.ModeLabel, "REAL PROJECTION") || !health.ReadOnly || !health.ObservationReadOnly ||
		!health.InteractionDegraded || len(health.DegradedComponents) != 3 {
		t.Fatalf("unexpected real-repo degraded health: %+v", health)
	}

	for _, endpoint := range []string{
		"/api/v1/repositories",
		"/api/v1/horizon",
		"/api/v1/snapshot",
		"/api/manifold",
		"/api/codebase/v1/history",
		"/api/codebase/v1/mesh",
		"/api/scene/v1",
	} {
		res, err := http.Get(url + endpoint)
		if err != nil {
			t.Fatalf("GET %s failed: %v", endpoint, err)
		}
		_, _ = io.ReadAll(res.Body)
		res.Body.Close()
		if res.StatusCode != http.StatusOK {
			t.Fatalf("GET %s returned HTTP %d when optional components unavailable", endpoint, res.StatusCode)
		}
	}

	sessResp, err := http.Get(url + "/api/amnion/v1/session")
	if err != nil {
		t.Fatalf("GET /api/amnion/v1/session: %v", err)
	}
	var sess struct {
		Token string `json:"token"`
	}
	if err := json.NewDecoder(sessResp.Body).Decode(&sess); err != nil {
		sessResp.Body.Close()
		t.Fatalf("decode session: %v", err)
	}
	sessResp.Body.Close()

	stReq, err := http.NewRequest(http.MethodGet, url+"/api/amnion/v1/status", nil)
	if err != nil {
		t.Fatal(err)
	}
	stReq.Header.Set("X-Amnion-Token", sess.Token)
	stResp, err := http.DefaultClient.Do(stReq)
	if err != nil {
		t.Fatalf("GET /api/amnion/v1/status: %v", err)
	}
	var amnionSt struct {
		Available    bool   `json:"available"`
		DegradedCode string `json:"degraded_code"`
	}
	if err := json.NewDecoder(stResp.Body).Decode(&amnionSt); err != nil {
		stResp.Body.Close()
		t.Fatalf("decode amnion status: %v", err)
	}
	stResp.Body.Close()
	if stResp.StatusCode != http.StatusOK || amnionSt.Available || amnionSt.DegradedCode != "runtime_unavailable" {
		t.Fatalf("expected explicit degraded amnion status, got HTTP %d %+v", stResp.StatusCode, amnionSt)
	}

	if err := child.Process.Signal(syscall.SIGTERM); err != nil {
		t.Fatalf("SIGTERM: %v", err)
	}
	if err := child.Wait(); err != nil {
		t.Fatalf("clean shutdown failed: %v (stderr=%q)", err, stderr.String())
	}

	if _, statErr := os.Stat(canaryPath); !os.IsNotExist(statErr) {
		t.Fatalf("ambient PATH binary was silently substituted (canary exists at %s)", canaryPath)
	}

	afterHashes := snapshotDirSHA256(t, repoDir)
	if len(beforeHashes) != len(afterHashes) {
		t.Fatalf("observed repository file count changed: before=%d after=%d", len(beforeHashes), len(afterHashes))
	}
	keys := make([]string, 0, len(beforeHashes))
	for k := range beforeHashes {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		if afterHashes[k] != beforeHashes[k] {
			t.Fatalf("observed repository file %q mutated during observation (before=%s after=%s)", k, beforeHashes[k], afterHashes[k])
		}
	}
}

func TestCLIDiskCacheRespectsGitignoreAndReadOnlyZeroWrites(t *testing.T) {
	const childRepoEnv = "DARKMATTER_TEST_CACHE_REPO_CHILD"
	const childROEnv = "DARKMATTER_TEST_CACHE_REPO_RO"
	if target := os.Getenv(childRepoEnv); target != "" {
		args := []string{"--repo", target, "--no-open", "--addr", "127.0.0.1:0"}
		if os.Getenv(childROEnv) == "1" {
			args = append(args, "--read-only")
		}
		os.Exit(run(args))
	}

	makeGitignoredDecapodRepo := func(t *testing.T) string {
		t.Helper()
		dir := makeTempDecapodGitRepo(t)
		if err := os.WriteFile(filepath.Join(dir, ".gitignore"), []byte(".decapod/data/*\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		for _, args := range [][]string{
			{"add", ".gitignore"},
			{"commit", "-m", "chore: ignore decapod data"},
		} {
			cmd := exec.Command("git", append([]string{"-C", dir}, args...)...)
			cmd.Env = append(os.Environ(),
				"GIT_AUTHOR_NAME=Release Qualification",
				"GIT_AUTHOR_EMAIL=qual@example.invalid",
				"GIT_COMMITTER_NAME=Release Qualification",
				"GIT_COMMITTER_EMAIL=qual@example.invalid",
				"GIT_AUTHOR_DATE=2026-12-05T12:00:00Z",
				"GIT_COMMITTER_DATE=2026-12-05T12:00:00Z",
			)
			if out, err := cmd.CombinedOutput(); err != nil {
				t.Fatalf("git %v: %v\n%s", args, err, string(out))
			}
		}
		return dir
	}

	runServerAndFetch := func(t *testing.T, repoDir string, readOnly bool) {
		t.Helper()
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		child := exec.CommandContext(ctx, os.Args[0], "-test.run=^TestCLIDiskCacheRespectsGitignoreAndReadOnlyZeroWrites$")
		roVal := "0"
		if readOnly {
			roVal = "1"
		}
		child.Env = append(os.Environ(),
			childRepoEnv+"="+repoDir,
			childROEnv+"="+roVal,
			"DARKMATTER_DEV_COMPONENTS_DIR=",
		)
		stdout, err := child.StdoutPipe()
		if err != nil {
			t.Fatal(err)
		}
		var stderr bytes.Buffer
		child.Stderr = &stderr
		if err := child.Start(); err != nil {
			t.Fatal(err)
		}
		defer func() {
			if child.ProcessState == nil {
				_ = child.Process.Kill()
				_ = child.Wait()
			}
		}()
		var url string
		scanner := bufio.NewScanner(stdout)
		for scanner.Scan() {
			line := strings.TrimSpace(scanner.Text())
			if address, found := strings.CutPrefix(line, "URL:"); found {
				url = strings.TrimSpace(address)
				break
			}
		}
		if url == "" {
			t.Fatalf("server failed to announce URL (stderr=%q)", stderr.String())
		}
		for _, ep := range []string{"/api/codebase/v1/history", "/api/codebase/v1/mesh", "/api/scene/v1"} {
			res, err := http.Get(url + ep)
			if err != nil {
				t.Fatalf("GET %s: %v", ep, err)
			}
			_, _ = io.ReadAll(res.Body)
			res.Body.Close()
			if res.StatusCode != http.StatusOK {
				t.Fatalf("GET %s status=%d", ep, res.StatusCode)
			}
		}
		if err := child.Process.Signal(syscall.SIGTERM); err != nil {
			t.Fatalf("SIGTERM: %v", err)
		}
		if err := child.Wait(); err != nil {
			t.Fatalf("clean shutdown failed: %v (stderr=%q)", err, stderr.String())
		}
	}

	t.Run("read_only_mode_zero_repo_writes", func(t *testing.T) {
		repoDir := makeGitignoredDecapodRepo(t)
		before := snapshotDirSHA256(t, repoDir)
		runServerAndFetch(t, repoDir, true)
		after := snapshotDirSHA256(t, repoDir)
		if len(before) != len(after) {
			t.Fatalf("--read-only changed repo file count: before=%d after=%d", len(before), len(after))
		}
		for k, v := range before {
			if after[k] != v {
				t.Fatalf("--read-only mutated %q", k)
			}
		}
		if _, err := os.Stat(filepath.Join(repoDir, ".decapod", "data", "darkmatter-cache")); !os.IsNotExist(err) {
			t.Fatalf("--read-only must never create .decapod/data/darkmatter-cache")
		}
	})

	t.Run("interactive_mode_caches_only_in_gitignored_darkmatter_cache", func(t *testing.T) {
		repoDir := makeGitignoredDecapodRepo(t)
		before := snapshotDirSHA256(t, repoDir)
		runServerAndFetch(t, repoDir, false)
		after := snapshotDirSHA256(t, repoDir)

		cachePrefix := filepath.ToSlash(filepath.Join(".decapod", "data", "darkmatter-cache"))
		cacheFiles := 0
		for k, v := range after {
			if strings.HasPrefix(filepath.ToSlash(k), cachePrefix) {
				cacheFiles++
				continue
			}
			if before[k] != v {
				t.Fatalf("interactive mode unexpectedly created or mutated %q outside darkmatter-cache", k)
			}
		}
		for k, v := range before {
			if after[k] != v {
				t.Fatalf("interactive mode mutated existing file %q", k)
			}
		}
		if cacheFiles == 0 {
			t.Fatalf("expected interactive mode to populate %s", cachePrefix)
		}
		stOut, err := exec.Command("git", "-C", repoDir, "status", "--porcelain").CombinedOutput()
		if err != nil {
			t.Fatalf("git status: %v", err)
		}
		if strings.TrimSpace(string(stOut)) != "" {
			t.Fatalf("expected clean git status after caching, got:\n%s", string(stOut))
		}
	})
}

func TestCLIComponentsJSONProvenancePlatformTruthAndLicensingAudit(t *testing.T) {
	t.Setenv("DARKMATTER_DEV_COMPONENTS_DIR", "")
	var out, errBuf bytes.Buffer
	if code := runWithWriters([]string{"components", "--json"}, &out, &errBuf); code != 0 {
		t.Fatalf("components --json exit=%d stderr=%s", code, errBuf.String())
	}
	var payload struct {
		SchemaVersion        string `json:"schema_version"`
		Mode                 string `json:"mode"`
		HostOS               string `json:"host_os"`
		HostArch             string `json:"host_arch"`
		PlatformSupported    bool   `json:"platform_supported"`
		PlatformAvailability []struct {
			OS                        string `json:"os"`
			Arch                      string `json:"arch"`
			Status                    string `json:"status"`
			BundledComponentsIncluded bool   `json:"bundled_components_included"`
			ChecksumsVerified         bool   `json:"checksums_verified"`
			ManifestDigest            string `json:"manifest_digest"`
		} `json:"platform_availability"`
		ExternalAgentHandoff struct {
			QualifiedSeparately bool `json:"qualified_separately"`
			AutoSubstitutePATH  bool `json:"auto_substitute_path"`
		} `json:"external_agent_handoff"`
		Components map[string]struct {
			Available bool `json:"available"`
			Verified  bool `json:"verified"`
		} `json:"components"`
	}
	if err := json.Unmarshal(out.Bytes(), &payload); err != nil {
		t.Fatalf("decode components --json: %v\n%s", err, out.String())
	}
	if payload.SchemaVersion != "darkmatter.bundle.v1" || payload.HostOS == "" || payload.HostArch == "" {
		t.Fatalf("unexpected bundle provenance header: %+v", payload)
	}
	if !payload.ExternalAgentHandoff.QualifiedSeparately || payload.ExternalAgentHandoff.AutoSubstitutePATH {
		t.Fatalf("external agent handoff must be qualified separately without PATH substitution: %+v", payload.ExternalAgentHandoff)
	}
	if len(payload.PlatformAvailability) != 4 {
		t.Fatalf("expected 4 platform availability entries, got %d", len(payload.PlatformAvailability))
	}
	for _, entry := range payload.PlatformAvailability {
		if entry.ChecksumsVerified || entry.ManifestDigest != "" || entry.BundledComponentsIncluded {
			t.Fatalf("unbundled build must never fabricate verified platform checksums: %+v", entry)
		}
	}

	repoRoot := filepath.Join("..", "..")
	goModBytes, err := os.ReadFile(filepath.Join(repoRoot, "go.mod"))
	if err != nil {
		t.Fatalf("read go.mod: %v", err)
	}
	noticesBytes, err := os.ReadFile(filepath.Join(repoRoot, "THIRD_PARTY_NOTICES.md"))
	if err != nil {
		t.Fatalf("read THIRD_PARTY_NOTICES.md: %v", err)
	}
	notices := string(noticesBytes)
	for _, component := range []string{"Decapod", "Pincher", "Amnion"} {
		if !strings.Contains(notices, component) {
			t.Fatalf("THIRD_PARTY_NOTICES.md missing bundled component %s", component)
		}
	}
	reqRe := regexp.MustCompile(`(?m)^\s*([a-zA-Z0-9._/-]+)\s+(v[0-9]+\.[0-9]+\.[0-9]+[^\s]*)`)
	matches := reqRe.FindAllStringSubmatch(string(goModBytes), -1)
	if len(matches) == 0 {
		t.Fatal("failed to parse pinned Go dependencies from go.mod")
	}
	for _, m := range matches {
		modPath, modVer := m[1], m[2]
		if !strings.Contains(notices, modPath) || !strings.Contains(notices, modVer) {
			t.Fatalf("THIRD_PARTY_NOTICES.md missing audited go.mod dependency %s %s", modPath, modVer)
		}
	}

	buildScriptBytes, err := os.ReadFile(filepath.Join(repoRoot, "scripts", "build-release.sh"))
	if err != nil {
		t.Fatalf("read scripts/build-release.sh: %v", err)
	}
	buildScript := string(buildScriptBytes)
	for _, requiredFlag := range []string{
		"CGO_ENABLED=0",
		"-trimpath",
		"SOURCE_DATE_EPOCH",
		"gzip -9 -n",
		"tarfile.USTAR_FORMAT",
		"THIRD_PARTY_NOTICES.md",
	} {
		if !strings.Contains(buildScript, requiredFlag) {
			t.Fatalf("scripts/build-release.sh missing reproducible build requirement %q", requiredFlag)
		}
	}

	// Verify darkmatter components --json and text output surface decapod embedded_memoria from manifest.json.
	devDir := t.TempDir()
	decBin := []byte("#!/bin/sh\necho decapod\n")
	if err := os.WriteFile(filepath.Join(devDir, "decapod"), decBin, 0o755); err != nil {
		t.Fatal(err)
	}
	devManifest := `{"schema_version":"darkmatter.bundle.v1","darkmatter_version":"5.2.0-dev","components":{"decapod":{"version":"0.201.2","commit":"f08c404346e0c3ca112fd5fff91ae60675886337","license":"MIT","embedded_memoria":"0.2.0"}}}`
	if err := os.WriteFile(filepath.Join(devDir, "manifest.json"), []byte(devManifest), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("DARKMATTER_DEV_COMPONENTS_DIR", devDir)
	var memJSONOut, memJSONErr bytes.Buffer
	if code := runWithWriters([]string{"components", "--json"}, &memJSONOut, &memJSONErr); code != 0 {
		t.Fatalf("components --json (dev memoria) exit=%d stderr=%s", code, memJSONErr.String())
	}
	if !strings.Contains(memJSONOut.String(), `"embedded_memoria": "0.2.0"`) {
		t.Fatalf("components --json missing embedded_memoria: %s", memJSONOut.String())
	}
	var memTextOut, memTextErr bytes.Buffer
	if code := runWithWriters([]string{"components"}, &memTextOut, &memTextErr); code != 0 {
		t.Fatalf("components text (dev memoria) exit=%d stderr=%s", code, memTextErr.String())
	}
	if !strings.Contains(memTextOut.String(), "embedded_memoria=0.2.0") {
		t.Fatalf("components text output missing embedded_memoria=0.2.0: %s", memTextOut.String())
	}
}

func TestCLIRemoteViewConfigFailClosedAndLoopbackDefault(t *testing.T) {
	var stdout, stderr bytes.Buffer

	if code := runWithWriters([]string{"-remote-view-config", filepath.Join(t.TempDir(), "missing.json")}, &stdout, &stderr); code != 2 {
		t.Fatalf("missing -remote-view-config exit = %d, want 2 (stderr=%s)", code, stderr.String())
	}

	tmp := t.TempDir()
	emptyTokensCfg := filepath.Join(tmp, "empty-tokens.json")
	if err := os.WriteFile(emptyTokensCfg, []byte(`{"schema_version":"darkmatter.remote_view.v1","enabled":true,"tokens":[]}`), 0o600); err != nil {
		t.Fatal(err)
	}
	stdout.Reset()
	stderr.Reset()
	if code := runWithWriters([]string{"-remote-view-config", emptyTokensCfg}, &stdout, &stderr); code != 2 {
		t.Fatalf("zero-token -remote-view-config exit = %d, want 2 (stderr=%s)", code, stderr.String())
	}

	validCfg := filepath.Join(tmp, "valid-loopback.json")
	cfgJSON := `{"schema_version":"darkmatter.remote_view.v1","enabled":true,"org_id":"org-acme","tokens":[{"token_id":"tok-1","token_sha256":"` +
		strings.Repeat("a", 64) +
		`","principal":"alice@acme.io","org_id":"org-acme","allowed_repos":["default"],"expires_at":"2099-01-01T00:00:00Z"}]}`
	if err := os.WriteFile(validCfg, []byte(cfgJSON), 0o600); err != nil {
		t.Fatal(err)
	}
	stdout.Reset()
	stderr.Reset()
	if code := runWithWriters([]string{"-remote-view-config", validCfg, "-addr", "0.0.0.0:3000"}, &stdout, &stderr); code != 2 {
		t.Fatalf("non-loopback bind without allow_non_loopback_bind exit = %d, want 2 (stderr=%s)", code, stderr.String())
	}
}

func TestCLITUISubcommandFixtureRepoReplayAndGuards(t *testing.T) {

	var fixOut, fixErr bytes.Buffer
	if code := runWithWriters([]string{"tui", "--fixture", "--once", "--width", "120", "--height", "36"}, &fixOut, &fixErr); code != 0 {
		t.Fatalf("tui --fixture --once exit=%d stderr=%s", code, fixErr.String())
	}
	if fixErr.Len() != 0 {
		t.Fatalf("expected empty stderr on tui --fixture --once, got %q", fixErr.String())
	}
	for _, token := range []string{
		"[OFFLINE FIXTURE]",
		"[READ-ONLY]",
		"DecapodLabs/demo-cockpit",
		"Posture: observation_incomplete",
		"STRICTLY READ-ONLY",
	} {
		if !strings.Contains(fixOut.String(), token) {
			t.Fatalf("tui --fixture --once missing %q:\n%s", token, fixOut.String())
		}
	}

	var prfOut, prfErr bytes.Buffer
	if code := runWithWriters([]string{"tui", "--fixture", "--once", "--view", "proofs", "--width", "120", "--height", "36"}, &prfOut, &prfErr); code != 0 {
		t.Fatalf("tui --fixture --once --view proofs exit=%d stderr=%s", code, prfErr.String())
	}
	if !strings.Contains(prfOut.String(), "[*6:Proofs(") || !strings.Contains(prfOut.String(), "prf_01dm_pg17_mig") {
		t.Fatalf("expected Proofs view in output:\n%s", prfOut.String())
	}

	var intOut, intErr bytes.Buffer
	if code := runWithIO([]string{"tui", "--fixture", "--width", "120", "--height", "36"}, strings.NewReader("23456\rrq"), &intOut, &intErr); code != 0 {
		t.Fatalf("interactive tui exit=%d stderr=%s", code, intErr.String())
	}
	if !strings.Contains(intOut.String(), "Proof Provenance Anchor") || !strings.Contains(intOut.String(), "Refreshes: 1") {
		t.Fatalf("interactive tui missing inspector or refresh output:\n%s", intOut.String())
	}

	repoDir := t.TempDir()
	dbDir := filepath.Join(repoDir, ".decapod", "data")
	if err := os.MkdirAll(dbDir, 0o755); err != nil {
		t.Fatal(err)
	}
	db, err := sql.Open("sqlite", filepath.Join(dbDir, "decapod.db"))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`CREATE TABLE tasks (id TEXT PRIMARY KEY, title TEXT, description TEXT, status TEXT, priority TEXT, owner TEXT, assigned_to TEXT, component TEXT, intent_anchor TEXT, revision INTEGER, created_at TEXT, updated_at TEXT, completed_at TEXT);`); err != nil {
		_ = db.Close()
		t.Fatal(err)
	}
	if _, err := db.Exec(`INSERT INTO tasks (id, title, description, status, priority, owner, assigned_to, component, intent_anchor, revision, created_at, updated_at, completed_at) VALUES ('tsk_cli_1', 'CLI TUI read-only check', 'Verify SHA256 invariance', 'open', 'medium', 'agent-cli', '', 'cli', 'intent:cli-tui', 1, '2026-12-11T05:00:00Z', '2026-12-11T05:00:00Z', '');`); err != nil {
		_ = db.Close()
		t.Fatal(err)
	}
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}

	hashTree := func(root string) string {
		var rows []string
		if err := filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			rel, _ := filepath.Rel(root, p)
			if d.IsDir() {
				rows = append(rows, "D:"+rel)
				return nil
			}
			b, err := os.ReadFile(p)
			if err != nil {
				return err
			}
			sum := sha256.Sum256(b)
			rows = append(rows, "F:"+rel+":"+hex.EncodeToString(sum[:]))
			return nil
		}); err != nil {
			t.Fatal(err)
		}
		sort.Strings(rows)
		return strings.Join(rows, "\n")
	}

	before := hashTree(repoDir)
	var repoOut, repoErr bytes.Buffer
	if code := runWithWriters([]string{"tui", "--repo", repoDir, "--once", "--width", "120", "--height", "36"}, &repoOut, &repoErr); code != 0 {
		t.Fatalf("tui --repo --once exit=%d stderr=%s", code, repoErr.String())
	}
	after := hashTree(repoDir)
	if before != after {
		t.Fatalf("tui --repo mutated inspected repository!\nbefore:\n%s\nafter:\n%s", before, after)
	}
	if !strings.Contains(repoOut.String(), "[REAL PROJECTION]") || !strings.Contains(repoOut.String(), "CLI TUI read-only check") {
		t.Fatalf("tui --repo output missing REAL PROJECTION or task:\n%s", repoOut.String())
	}

	snapRec := snapshot.FixtureSnapshot()
	snapRec.Source.Mode = "local_sqlite"
	snapRec.Source.Freshness = "live"
	snapPath := filepath.Join(t.TempDir(), "saved.json")
	rawSnap, err := json.Marshal(snapRec)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(snapPath, rawSnap, 0o600); err != nil {
		t.Fatal(err)
	}
	var repOut, repErr bytes.Buffer
	if code := runWithWriters([]string{"tui", "--snapshot", snapPath, "--once", "--width", "120", "--height", "36"}, &repOut, &repErr); code != 0 {
		t.Fatalf("tui --snapshot --once exit=%d stderr=%s", code, repErr.String())
	}
	if !strings.Contains(repOut.String(), "[REAL PROJECTION (REPLAYED)]") || !strings.Contains(repOut.String(), "Posture: historical_observation") {
		t.Fatalf("tui --snapshot output missing replayed provenance:\n%s", repOut.String())
	}

	var badOut, badErr bytes.Buffer
	if code := runWithWriters([]string{"tui", "--fixture", "--repo", repoDir, "--once"}, &badOut, &badErr); code != 2 {
		t.Fatalf("expected exit 2 on conflicting source flags, got %d", code)
	}
	badOut.Reset()
	badErr.Reset()
	if code := runWithWriters([]string{"tui", "--fixture", "--once", "--view", "nope"}, &badOut, &badErr); code != 2 {
		t.Fatalf("expected exit 2 on invalid --view, got %d", code)
	}
}

func TestExportComprehensionEvalCLI(t *testing.T) {

	var out1, err1 bytes.Buffer
	if code := runWithWriters([]string{"-export-comprehension-eval"}, &out1, &err1); code != 0 {
		t.Fatalf("-export-comprehension-eval exit=%d stderr=%s", code, err1.String())
	}
	var out2, err2 bytes.Buffer
	if code := runWithWriters([]string{"-export-comprehension-eval", "-comprehension-packet", "suite"}, &out2, &err2); code != 0 {
		t.Fatalf("-export-comprehension-eval suite exit=%d stderr=%s", code, err2.String())
	}
	if out1.String() != out2.String() {
		t.Fatal("CLI -export-comprehension-eval output must be byte-identical across runs")
	}
	var suite map[string]any
	if err := json.Unmarshal(out1.Bytes(), &suite); err != nil {
		t.Fatalf("decode suite json: %v", err)
	}
	if suite["schema_version"] != "darkmatter.comprehension_eval.v1" {
		t.Fatalf("unexpected schema_version: %+v", suite["schema_version"])
	}
	if suite["human_study_executed"] != false {
		t.Fatalf("expected human_study_executed=false, got %+v", suite["human_study_executed"])
	}

	for _, tc := range []struct {
		kind   string
		schema string
	}{
		{"diff_first", "darkmatter.comprehension_eval.diff_first.v1"},
		{"capsule_first", "darkmatter.comprehension_eval.capsule_first.v1"},
		{"snapshot", "darkmatter.snapshot.v1"},
	} {
		var pOut, pErr bytes.Buffer
		if code := runWithWriters([]string{"-export-comprehension-eval", "-comprehension-packet", tc.kind}, &pOut, &pErr); code != 0 {
			t.Fatalf("-comprehension-packet=%s exit=%d stderr=%s", tc.kind, code, pErr.String())
		}
		var doc map[string]any
		if err := json.Unmarshal(pOut.Bytes(), &doc); err != nil {
			t.Fatalf("decode %s json: %v", tc.kind, err)
		}
		if doc["schema_version"] != tc.schema {
			t.Fatalf("packet %s schema_version=%v, want %q", tc.kind, doc["schema_version"], tc.schema)
		}
	}

	var badOut, badErr bytes.Buffer
	if code := runWithWriters([]string{"-export-comprehension-eval", "-comprehension-packet", "unknown"}, &badOut, &badErr); code != 2 {
		t.Fatalf("expected exit=2 for invalid comprehension packet, got %d (stderr=%s)", code, badErr.String())
	}
}

func TestAirGapCLIFlagsAndEnv(t *testing.T) {
	t.Setenv("DARKMATTER_AIR_GAP", "1")
	t.Setenv("DARKMATTER_SOVEREIGN_REGION", "eu-sovereign-vpc")
	var out, errBuf bytes.Buffer
	if code := runWithWriters([]string{"-air-gap", "-sovereign-region", "us-gov-airgap", "-air-gap-bundle", "", "-version"}, &out, &errBuf); code != 0 {
		t.Fatalf("expected air-gap flags to parse cleanly with -version, got exit=%d stderr=%s", code, errBuf.String())
	}
	if !strings.Contains(out.String(), "darkmatter") {
		t.Fatalf("expected version output, got %q", out.String())
	}
}

func TestCLIStartupDistinguishesMissingInaccessibleEmptyAndPartialDiscovery(t *testing.T) {
	const childModeEnv = "DARKMATTER_TEST_DISCOVERY_CHILD"
	if argsJSON := os.Getenv(childModeEnv); argsJSON != "" {
		var args []string
		if err := json.Unmarshal([]byte(argsJSON), &args); err != nil {
			os.Exit(99)
		}
		os.Exit(run(args))
	}
	if os.Geteuid() == 0 {
		t.Skip("root bypasses chmod 0000 permission checks")
	}

	runScenario := func(t *testing.T, cliArgs []string, homeOverride string) (stdoutText, stderrText string, reposBody map[string]any) {
		t.Helper()
		rawArgs, err := json.Marshal(cliArgs)
		if err != nil {
			t.Fatal(err)
		}
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()

		child := exec.CommandContext(ctx, os.Args[0], "-test.run=^TestCLIStartupDistinguishesMissingInaccessibleEmptyAndPartialDiscovery$")
		env := append(os.Environ(), childModeEnv+"="+string(rawArgs), "DARKMATTER_NO_DESKTOP=1")
		if homeOverride != "" {
			env = append(env, "HOME="+homeOverride)
		}
		child.Env = env
		stdoutPipe, err := child.StdoutPipe()
		if err != nil {
			t.Fatal(err)
		}
		var stderrBuf bytes.Buffer
		child.Stderr = &stderrBuf
		if err := child.Start(); err != nil {
			t.Fatal(err)
		}
		defer func() {
			if child.ProcessState == nil {
				_ = child.Process.Kill()
				_ = child.Wait()
			}
		}()

		var outLines []string
		var url string
		sc := bufio.NewScanner(stdoutPipe)
		for sc.Scan() {
			line := sc.Text()
			outLines = append(outLines, line)
			if addr, ok := strings.CutPrefix(strings.TrimSpace(line), "URL:"); ok {
				url = strings.TrimSpace(addr)
				break
			}
		}
		if url == "" {
			t.Fatalf("CLI failed to announce loopback URL; stdout=%q stderr=%q", strings.Join(outLines, "\n"), stderrBuf.String())
		}

		resp, err := http.Get(url + "/api/v1/repositories")
		if err != nil {
			t.Fatalf("GET /api/v1/repositories: %v", err)
		}
		if err := json.NewDecoder(resp.Body).Decode(&reposBody); err != nil {
			resp.Body.Close()
			t.Fatalf("decode /api/v1/repositories: %v", err)
		}
		resp.Body.Close()

		if err := child.Process.Signal(syscall.SIGTERM); err != nil {
			t.Fatalf("SIGTERM: %v", err)
		}
		if err := child.Wait(); err != nil {
			t.Fatalf("CLI clean shutdown failed: %v (stderr=%q)", err, stderrBuf.String())
		}
		return strings.Join(outLines, "\n"), stderrBuf.String(), reposBody
	}

	t.Run("absent default home src", func(t *testing.T) {
		fakeHome := t.TempDir()
		absentSrc := filepath.Join(fakeHome, "src")
		stdout, stderr, body := runScenario(t, []string{"--no-open", "--addr", "127.0.0.1:0"}, fakeHome)
		if !strings.Contains(stdout, "missing_root") || !strings.Contains(stdout, absentSrc) {
			t.Fatalf("expected missing_root and scanned path %s in stdout:\n%s\nstderr:\n%s", absentSrc, stdout, stderr)
		}
		if !strings.Contains(stdout, "--repo") || !strings.Contains(strings.ToLower(stdout), "choose") {
			t.Fatalf("expected Choose folder and --repo recovery in stdout:\n%s", stdout)
		}
		if !strings.Contains(stderr, "missing_root") {
			t.Fatalf("expected missing_root warning on stderr, got %q", stderr)
		}
		if _, err := os.Stat(absentSrc); !os.IsNotExist(err) {
			t.Fatalf("CLI must NEVER create absent default scan directory %s", absentSrc)
		}
		disc, _ := body["discovery"].(map[string]any)
		if disc == nil || disc["status"] != "missing_root" {
			t.Fatalf("expected discovery.status=missing_root, got %+v", body["discovery"])
		}
	})

	t.Run("inaccessible root", func(t *testing.T) {
		locked := filepath.Join(t.TempDir(), "unreadable-root")
		if err := os.MkdirAll(locked, 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.Chmod(locked, 0o000); err != nil {
			t.Fatal(err)
		}
		defer func() { _ = os.Chmod(locked, 0o755) }()

		stdout, stderr, body := runScenario(t, []string{"--scan", locked, "--no-open", "--addr", "127.0.0.1:0"}, "")
		if !strings.Contains(stdout, "unreadable_root") || !strings.Contains(stdout, locked) {
			t.Fatalf("expected unreadable_root and scanned path %s in stdout:\n%s\nstderr:\n%s", locked, stdout, stderr)
		}
		if !strings.Contains(stderr, "unreadable_root") {
			t.Fatalf("expected unreadable_root warning on stderr, got %q", stderr)
		}
		disc, _ := body["discovery"].(map[string]any)
		if disc == nil || disc["status"] != "unreadable_root" {
			t.Fatalf("expected discovery.status=unreadable_root, got %+v", body["discovery"])
		}
	})

	t.Run("empty folder", func(t *testing.T) {
		emptyDir := t.TempDir()
		stdout, stderr, body := runScenario(t, []string{"--scan", emptyDir, "--no-open", "--addr", "127.0.0.1:0"}, "")
		if !strings.Contains(stdout, "empty") || !strings.Contains(stdout, emptyDir) {
			t.Fatalf("expected empty status and scanned path %s in stdout:\n%s\nstderr:\n%s", emptyDir, stdout, stderr)
		}
		if !strings.Contains(stdout, "--repo") || !strings.Contains(strings.ToLower(stdout), "choose") {
			t.Fatalf("expected Choose folder and --repo recovery in stdout:\n%s", stdout)
		}
		entries, err := os.ReadDir(emptyDir)
		if err != nil || len(entries) != 0 {
			t.Fatalf("CLI must NEVER initialize anything inside empty scan dir: entries=%v err=%v", entries, err)
		}
		disc, _ := body["discovery"].(map[string]any)
		if disc == nil || disc["status"] != "empty" {
			t.Fatalf("expected discovery.status=empty, got %+v", body["discovery"])
		}
	})

	t.Run("partial failure with one readable project beside broken sibling", func(t *testing.T) {
		mixed := t.TempDir()
		goodDir := filepath.Join(mixed, "healthy-project")
		dataDir := filepath.Join(goodDir, ".decapod", "data")
		if err := os.MkdirAll(dataDir, 0o755); err != nil {
			t.Fatal(err)
		}
		cmd := exec.Command("git", "-C", goodDir, "init", "-b", "main")
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git init: %v\n%s", err, string(out))
		}
		db, err := sql.Open("sqlite", filepath.Join(dataDir, "decapod.db"))
		if err != nil {
			t.Fatal(err)
		}
		if _, err := db.Exec(`CREATE TABLE tasks (id TEXT PRIMARY KEY, title TEXT, status TEXT);
			INSERT INTO tasks VALUES ('t1', 'Healthy repo task', 'open');`); err != nil {
			_ = db.Close()
			t.Fatal(err)
		}
		_ = db.Close()
		beforeGood := snapshotDirSHA256(t, goodDir)

		brokenDir := filepath.Join(mixed, "locked-project")
		if err := os.MkdirAll(brokenDir, 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.Chmod(brokenDir, 0o000); err != nil {
			t.Fatal(err)
		}
		defer func() { _ = os.Chmod(brokenDir, 0o755) }()

		stdout, stderr, body := runScenario(t, []string{"--scan", mixed, "--no-open", "--addr", "127.0.0.1:0"}, "")
		if !strings.Contains(stdout, "partial_error") || !strings.Contains(stdout, mixed) || !strings.Contains(stdout, "locked-project") {
			t.Fatalf("expected partial_error, scanned path, and broken sibling in stdout:\n%s\nstderr:\n%s", stdout, stderr)
		}
		if !strings.Contains(stderr, "partial_error") {
			t.Fatalf("expected partial_error warning on stderr, got %q", stderr)
		}
		repos, _ := body["repositories"].([]any)
		if len(repos) != 1 {
			t.Fatalf("readable project must be preserved on partial_error, got %d repos: %+v", len(repos), body["repositories"])
		}
		disc, _ := body["discovery"].(map[string]any)
		if disc == nil || disc["status"] != "partial_error" {
			t.Fatalf("expected discovery.status=partial_error, got %+v", body["discovery"])
		}
		afterGood := snapshotDirSHA256(t, goodDir)
		if len(beforeGood) != len(afterGood) {
			t.Fatalf("healthy repo mutated during discovery: before=%d after=%d", len(beforeGood), len(afterGood))
		}
		for k, v := range beforeGood {
			if afterGood[k] != v {
				t.Fatalf("healthy repo file %s changed during discovery", k)
			}
		}
	})
}

func TestBuildMetadataResolutionAndVersionOutput(t *testing.T) {
	prevCommit, prevTime := BuildCommit, BuildTime
	defer func() {
		BuildCommit = prevCommit
		BuildTime = prevTime
	}()

	BuildCommit = ""
	BuildTime = ""
	commit, _ := resolveBuildMetadata()
	if strings.TrimSpace(commit) == "" {
		t.Fatalf("resolveBuildMetadata must never return an empty commit")
	}

	BuildCommit = "deadbeef"
	BuildTime = "2026-12-26T04:00:00Z"
	gotCommit, gotTime := resolveBuildMetadata()
	if gotCommit != "deadbeef" || gotTime != "2026-12-26T04:00:00Z" {
		t.Fatalf("resolveBuildMetadata override = (%q, %q), want (deadbeef, 2026-12-26T04:00:00Z)", gotCommit, gotTime)
	}

	var out, errOut bytes.Buffer
	if code := runWithWriters([]string{"--version"}, &out, &errOut); code != 0 {
		t.Fatalf("--version exit=%d stderr=%s", code, errOut.String())
	}
	if !strings.Contains(out.String(), "darkmatter "+Version) || !strings.Contains(out.String(), "build deadbeef") {
		t.Fatalf("expected --version to expose version and build commit, got %q", out.String())
	}
}
