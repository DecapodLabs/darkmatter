package sqliteadapter

import (
	"context"
	"database/sql"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	_ "modernc.org/sqlite"
)

func createMinimalRepoDB(t *testing.T, repoDir string) {
	t.Helper()
	dataDir := filepath.Join(repoDir, ".decapod", "data")
	if err := os.MkdirAll(dataDir, 0o755); err != nil {
		t.Fatal(err)
	}
	db, err := sql.Open("sqlite", filepath.Join(dataDir, "decapod.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if _, err := db.Exec(`
		CREATE TABLE tasks (id TEXT PRIMARY KEY, title TEXT, status TEXT, priority TEXT, updated_at TEXT);
		CREATE TABLE events (event_id TEXT PRIMARY KEY, ts TEXT, seq INTEGER, stream TEXT, event_type TEXT, payload TEXT, actor TEXT);
		INSERT INTO tasks VALUES ('t1', 'Test task', 'open', 'high', '2026-12-04T00:00:00Z');
		INSERT INTO events VALUES ('e1', '1796380084Z', 1, 'work', 'todo.add', '{}', 'agent-1');
	`); err != nil {
		t.Fatal(err)
	}
}

func TestScanDirectoriesSafetyAndSymlinkContainment(t *testing.T) {
	scanRoot := t.TempDir()
	outsideDir := t.TempDir()

	createMinimalRepoDB(t, filepath.Join(scanRoot, "alpha"))
	createMinimalRepoDB(t, filepath.Join(scanRoot, "beta"))

	if err := os.MkdirAll(filepath.Join(scanRoot, "plain-dir"), 0o755); err != nil {
		t.Fatal(err)
	}

	outsideRepo := filepath.Join(outsideDir, "escaped-repo")
	createMinimalRepoDB(t, outsideRepo)
	if err := os.Symlink(outsideRepo, filepath.Join(scanRoot, "evil-symlink")); err != nil {
		t.Fatal(err)
	}

	repos, err := ScanDirectories([]string{scanRoot})
	if err != nil {
		t.Fatalf("ScanDirectories failed: %v", err)
	}
	if len(repos) != 2 || repos[0].Name != "alpha" || repos[1].Name != "beta" {
		t.Fatalf("expected exactly [alpha, beta] with symlink rejected, got %+v", repos)
	}

	sum := repos[0].Reader.ReadQuickSummary(context.Background(), repos[0].ID, repos[0].Name)
	if sum.Freshness != "live" || sum.TasksOpen != 1 || sum.EventCount != 1 {
		t.Fatalf("unexpected quick summary: %+v", sum)
	}

	explicit, err := FromPaths([]string{filepath.Join(scanRoot, "beta"), filepath.Join(scanRoot, "alpha")})
	if err != nil || len(explicit) != 2 {
		t.Fatalf("FromPaths failed: %v len=%d", err, len(explicit))
	}
}

func TestCheckoutIDsAreStableAcrossDiscoveryOrderAndAliases(t *testing.T) {
	firstRoot, secondRoot := t.TempDir(), t.TempDir()
	firstPath := filepath.Join(firstRoot, "project")
	secondPath := filepath.Join(secondRoot, "project")
	alias := filepath.Join(firstRoot, "alias")
	createMinimalRepoDB(t, firstPath)
	createMinimalRepoDB(t, secondPath)
	if err := os.Symlink(firstPath, alias); err != nil {
		t.Fatal(err)
	}

	byRoot := func(repos []DiscoveredRepo, err error) map[string]string {
		t.Helper()
		if err != nil || len(repos) != 2 {
			t.Fatalf("wanted two checkouts, got %v (%v)", repos, err)
		}
		out := make(map[string]string, len(repos))
		for _, repo := range repos {
			if repo.Name != "project" || !strings.HasPrefix(repo.ID, "checkout-") || len(repo.ID) != 73 {
				t.Fatalf("expected an opaque checkout ID and unchanged label, got %+v", repo)
			}
			out[repo.RepoRoot] = repo.ID
		}
		return out
	}
	first := byRoot(ScanDirectories([]string{firstRoot, secondRoot}))
	reversed := byRoot(ScanDirectories([]string{secondRoot, firstRoot}))
	explicit := byRoot(FromPaths([]string{alias, secondPath, firstPath}))
	resolvedFirst, err := filepath.EvalSymlinks(firstPath)
	if err != nil {
		t.Fatal(err)
	}
	resolvedSecond, err := filepath.EvalSymlinks(secondPath)
	if err != nil {
		t.Fatal(err)
	}
	if first[resolvedFirst] == first[resolvedSecond] {
		t.Fatalf("distinct checkouts shared an ID: %v", first)
	}
	for path, id := range first {
		if reversed[path] != id || explicit[path] != id {
			t.Fatalf("checkout identity depends on discovery order or path alias: %v %v %v", first, reversed, explicit)
		}
	}
}

func TestClassifyEventTierAndTruthfulVerification(t *testing.T) {
	cases := []struct {
		stream, kind, want string
	}{
		{"work", "todo.add", "milestone"},
		{"work", "todo.claim", "milestone"},
		{"work", "todo.done", "milestone"},
		{"work", "workspace.authoring.bind", "milestone"},
		{"work", "proof.verified", "milestone"},
		{"work", "todo.heartbeat", "heartbeat"},
		{"broker", "agent.heartbeat", "heartbeat"},
		{"broker", "agent.init", "system"},
		{"policy", "policy.zone.get", "system"},
		{"work", "todo.list", "system"},
		{"federation", "federation.graph.export", "system"},
		{"broker", "effective_grant.resolve", "system"},
	}
	for _, tc := range cases {
		if got := ClassifyEventTier(tc.stream, tc.kind); got != tc.want {
			t.Fatalf("ClassifyEventTier(%q, %q) = %q, want %q", tc.stream, tc.kind, got, tc.want)
		}
	}

	if got := normalizeVerificationState("pass"); got != "claimed_unverified" {
		t.Fatalf("pass -> %q, want claimed_unverified", got)
	}
	if got := normalizeVerificationState("CLAIMED"); got != "claimed_unverified" {
		t.Fatalf("CLAIMED -> %q, want claimed_unverified", got)
	}
	if got := normalizeVerificationState("unknown"); got != "unverified" {
		t.Fatalf("unknown -> %q, want unverified", got)
	}
}

func TestSQLiteAdapterRealLocalScanBenchmark13Repos(t *testing.T) {
	scanDir := "testdata/checkouts"
	if info, err := os.Stat(scanDir); err != nil || !info.IsDir() {
		t.Skip("testdata/checkouts not present on this host")
	}
	repos, err := ScanDirectories([]string{scanDir})
	if err != nil {
		t.Fatalf("ScanDirectories(%s): %v", scanDir, err)
	}
	if len(repos) == 0 {
		t.Skip("no local decapod.db repositories found under testdata/checkouts")
	}

	ctx := context.Background()
	for _, repo := range repos {
		start := time.Now()
		snap, err := repo.Reader.ReadSnapshot(ctx)
		elapsed := time.Since(start)
		if err != nil {
			t.Fatalf("repo %s ReadSnapshot failed: %v", repo.ID, err)
		}
		if err := snap.Validate(); err != nil {
			t.Fatalf("repo %s snapshot invalid: %v", repo.ID, err)
		}
		if snap.Source.Mode != "local_sqlite" || !snap.Source.ReadOnly {
			t.Fatalf("repo %s unexpected source: %+v", repo.ID, snap.Source)
		}
		quickStart := time.Now()
		qsum := repo.Reader.ReadQuickSummary(ctx, repo.ID, repo.Name)
		quickElapsed := time.Since(quickStart)

		t.Logf("REPO %-20s | snap=%5.1fms | quick=%4.1fms | freshness=%-8s | tasks=%3d (vDone=%d cDone=%d actLease=%d staleLease=%d) | events=%7d (milestones=%3d) | agents=%3d(act=%2d) | proofs=%3d | knowledge=%3d | rels=%3d | buckets=%d",
			repo.ID,
			float64(elapsed.Microseconds())/1000.0,
			float64(quickElapsed.Microseconds())/1000.0,
			snap.Source.Freshness,
			snap.Summary.TasksTotal,
			snap.Summary.TasksVerifiedDone,
			snap.Summary.TasksClaimedDone,
			snap.Summary.TasksActiveLeased,
			snap.Summary.TasksStaleLeased,
			snap.Summary.EventCount,
			snap.Summary.MilestonesCount,
			len(snap.Agents),
			snap.Summary.ActiveAgents,
			snap.Summary.ProofCount,
			snap.Summary.KnowledgeCount,
			len(snap.Relations),
			len(snap.Summary.ActivityBuckets),
		)
		switch qsum.Freshness {
		case "live":
			if qsum.AttentionCountIsLowerBound || qsum.GravityMassIsLowerBound {
				t.Fatalf("repo %s marked a capped quick summary live: %+v", repo.ID, qsum)
			}
		case "stale":

			if qsum.Posture != "observation_incomplete" {
				t.Fatalf("repo %s reported current posture for an overtaken summary: %+v", repo.ID, qsum)
			}
		case "degraded":
			if (!qsum.AttentionCountIsLowerBound && !qsum.GravityMassIsLowerBound) || qsum.Posture != "observation_incomplete" {
				t.Fatalf("repo %s returned a degraded summary without an explicit count limit: %+v", repo.ID, qsum)
			}
		default:
			t.Fatalf("repo %s could not read a coherent quick summary: %q", repo.ID, qsum.Freshness)
		}
	}
	t.Logf("Scanned and verified %d real local Decapod repositories strictly read-only with 0 errors.", len(repos))
}

func TestMacScanPreference(t *testing.T) {
	home := t.TempDir()
	pref := filepath.Join(home, "Library", "Application Support", "Darkmatter", "scan-root")
	if err := os.MkdirAll(filepath.Dir(pref), 0700); err != nil {
		t.Fatal(err)
	}
	fallback := filepath.Join(home, "src")
	if got := macScanDir(home); got != fallback {
		t.Fatal(got)
	}
	for _, value := range []string{"", "../relative", "/broken\x00value", "/Volumes/Work, Projects"} {
		if err := os.WriteFile(pref, []byte(value), 0600); err != nil {
			t.Fatal(err)
		}
		want := fallback
		if value == "/Volumes/Work, Projects" {
			want = value
		}
		if got := macScanDir(home); got != want {
			t.Fatalf("got %q, want %q", got, want)
		}
	}
}
