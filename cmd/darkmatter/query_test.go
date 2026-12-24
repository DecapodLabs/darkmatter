package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io/fs"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/DecapodLabs/darkmatter/internal/cloudaccount"
	"github.com/DecapodLabs/darkmatter/internal/manifold"
	"github.com/DecapodLabs/darkmatter/internal/server"
	"github.com/DecapodLabs/darkmatter/internal/snapshot"
	"github.com/DecapodLabs/darkmatter/internal/sqliteadapter"
	_ "modernc.org/sqlite"
)

func hashDirTree(t *testing.T, root string) string {
	t.Helper()
	h := sha256.New()
	err := filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, rErr := filepath.Rel(root, p)
		if rErr != nil {
			return rErr
		}
		h.Write([]byte(rel))
		if d.IsDir() {
			h.Write([]byte{0})
			return nil
		}
		raw, readErr := os.ReadFile(p)
		if readErr != nil {
			return readErr
		}
		h.Write([]byte{1})
		h.Write(raw)
		return nil
	})
	if err != nil {
		t.Fatalf("hashDirTree(%s): %v", root, err)
	}
	return hex.EncodeToString(h.Sum(nil))
}

func createDisposableQueryRepo(t *testing.T) (dir, c1, c2 string) {
	t.Helper()
	dir = t.TempDir()
	runGit := func(args ...string) string {
		t.Helper()
		cmd := exec.Command("git", append([]string{"-c", "commit.gpgsign=false"}, args...)...)
		cmd.Dir = dir
		cmd.Env = append(os.Environ(),
			"GIT_AUTHOR_NAME=Query Test",
			"GIT_AUTHOR_EMAIL=query@example.invalid",
			"GIT_COMMITTER_NAME=Query Test",
			"GIT_COMMITTER_EMAIL=query@example.invalid",
			"GIT_AUTHOR_DATE=2026-12-01T12:00:00Z",
			"GIT_COMMITTER_DATE=2026-12-01T12:00:00Z",
		)
		out, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, string(out))
		}
		return strings.TrimSpace(string(out))
	}
	write := func(rel, body string) {
		t.Helper()
		full := filepath.Join(dir, rel)
		if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(full, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	runGit("init", "-b", "main")
	write("go.mod", "module example.invalid/querydemo\n\ngo 1.24\n")
	write("internal/core/core.go", "package core\n\nfunc Value() int { return 42 }\n")
	runGit("add", ".")
	runGit("commit", "-m", "initial core")
	c1 = runGit("rev-parse", "HEAD")

	write("cmd/app/main.go", "package main\n\nimport \"example.invalid/querydemo/internal/core\"\n\nfunc main() { _ = core.Value() }\n")
	runGit("add", ".")
	runGit("commit", "-m", "add app entrypoint")
	c2 = runGit("rev-parse", "HEAD")
	return dir, c1, c2
}

func writeQueryGovernanceDB(t *testing.T, repoRoot, candidateSHA, proofStatus, taskStatus string) {
	t.Helper()
	dbDir := filepath.Join(repoRoot, ".decapod", "data")
	if err := os.MkdirAll(dbDir, 0o755); err != nil {
		t.Fatal(err)
	}
	dbPath := filepath.Join(dbDir, "decapod.db")
	_ = os.Remove(dbPath)
	db, err := sql.Open("sqlite", dbPath)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	stmts := []string{
		`CREATE TABLE tasks (id TEXT PRIMARY KEY, title TEXT, description TEXT, status TEXT, priority TEXT, owner TEXT, assigned_to TEXT, created_at TEXT, updated_at TEXT);`,
		`CREATE TABLE task_verification (todo_id TEXT PRIMARY KEY, last_verified_status TEXT, candidate_sha TEXT, updated_at TEXT);`,
	}
	for _, s := range stmts {
		if _, err := db.Exec(s); err != nil {
			t.Fatalf("exec %q: %v", s, err)
		}
	}
	now := time.Now().UTC().Format(time.RFC3339)
	if _, err := db.Exec(`INSERT INTO tasks (id, title, description, status, priority, owner, assigned_to, created_at, updated_at) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		"todo_query_1", "Verify query parity", "Synthetic query task", taskStatus, "high", "agent-query", "agent-query", now, now); err != nil {
		t.Fatal(err)
	}
	if proofStatus != "" {
		if _, err := db.Exec(`INSERT INTO task_verification (todo_id, last_verified_status, candidate_sha, updated_at) VALUES (?, ?, ?, ?)`,
			"todo_query_1", proofStatus, candidateSHA, now); err != nil {
			t.Fatal(err)
		}
	}
}

func TestCLIQueryFixtureAndDisposableEvidenceStatesParity20(t *testing.T) {
	// 1. Fixture mode compares directly against FixtureProvider (visual selection).
	var fixOut, fixErr bytes.Buffer
	if code := runWithWriters([]string{"query", "--fixture", "--limit", "5"}, &fixOut, &fixErr); code != queryExitOK {
		t.Fatalf("query --fixture exit=%d stderr=%s", code, fixErr.String())
	}
	// Diagnostics must remain on stderr and stdout must parse cleanly as JSON.
	if !strings.Contains(fixErr.String(), "OFFLINE FIXTURE") {
		t.Fatalf("expected fixture notice on stderr, got %q", fixErr.String())
	}
	var fixRes LocalQueryResult
	if err := json.Unmarshal(fixOut.Bytes(), &fixRes); err != nil {
		t.Fatalf("unmarshal fixture json: %v\nstdout=%s", err, fixOut.String())
	}
	visualFix, err := (&server.FixtureProvider{}).ReadSnapshot(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if !fixRes.Fixture || !fixRes.ReadOnly || fixRes.Repository != visualFix.Source.Repository || fixRes.Bounds.TasksTotal != len(visualFix.Tasks) {
		t.Fatalf("fixture CLI query diverged from visual FixtureProvider: cli=%+v visual_repo=%q visual_tasks=%d", fixRes, visualFix.Source.Repository, len(visualFix.Tasks))
	}
	if fixRes.Bounds.Limit != 5 || len(fixRes.Tasks) > 5 || len(fixRes.Proofs) > 5 {
		t.Fatalf("expected bounded limit=5, got bounds=%+v", fixRes.Bounds)
	}

	// 2. Disposable checkout WITHOUT .decapod/ -> evidence.status == "missing", zero checkout mutation, parity with visual mesh!
	dir, c1, c2 := createDisposableQueryRepo(t)
	beforeHash := hashDirTree(t, dir)

	var missOut1, missErr1 bytes.Buffer
	if code := runWithWriters([]string{"query", "--repo", dir, "--rev", c2, "--limit", "1"}, &missOut1, &missErr1); code != queryExitOK {
		t.Fatalf("query missing-evidence exit=%d stderr=%s", code, missErr1.String())
	}
	var missRes LocalQueryResult
	if err := json.Unmarshal(missOut1.Bytes(), &missRes); err != nil {
		t.Fatalf("unmarshal missing-evidence json: %v", err)
	}
	if missRes.Evidence.Status != "missing" || missRes.Evidence.GovernanceRecords {
		t.Fatalf("expected missing evidence, got %+v", missRes.Evidence)
	}
	if missRes.Revision.SHA != c2 || !missRes.Revision.IsHead || !missRes.Bounds.ComponentsTruncated || len(missRes.Components) != 1 {
		t.Fatalf("unexpected revision/bounds: rev=%+v bounds=%+v comps=%+v", missRes.Revision, missRes.Bounds, missRes.Components)
	}
	if !strings.Contains(missErr1.String(), "No local .decapod/data/decapod.db") {
		t.Fatalf("expected missing-store diagnostic on stderr, got %q", missErr1.String())
	}

	// Compare with visual HTTP /api/codebase/v1/mesh selection for exact revision & component counts.
	visualMesh, err := manifold.BuildCodebaseMesh(context.Background(), manifold.CodebaseMeshOptions{RepoRoot: dir, Rev: c2})
	if err != nil {
		t.Fatal(err)
	}
	if missRes.Repository != visualMesh.Repository || missRes.Revision.TreeSHA != visualMesh.Revision.TreeSHA || missRes.Bounds.ComponentsTotal != len(visualMesh.Components) {
		t.Fatalf("CLI query diverged from visual codebase mesh: cli=%+v mesh_repo=%q mesh_tree=%q mesh_comps=%d",
			missRes, visualMesh.Repository, visualMesh.Revision.TreeSHA, len(visualMesh.Components))
	}

	// Deterministic repeated run produces byte-for-byte identical stdout.
	var missOut2, missErr2 bytes.Buffer
	if code := runWithWriters([]string{"query", "--repo", dir, "--rev", c2, "--limit", "1"}, &missOut2, &missErr2); code != queryExitOK {
		t.Fatalf("second query exit=%d stderr=%s", code, missErr2.String())
	}
	if !bytes.Equal(missOut1.Bytes(), missOut2.Bytes()) {
		t.Fatalf("expected deterministic identical stdout across repeated local queries")
	}

	// Checkout MUST remain byte-for-byte unchanged!
	if afterHash := hashDirTree(t, dir); afterHash != beforeHash {
		t.Fatalf("local query mutated checkout bytes! before=%s after=%s", beforeHash, afterHash)
	}

	// 3. Disposable checkout with INCOMPLETE evidence (stale proof targeting c1 while HEAD is c2).
	writeQueryGovernanceDB(t, dir, c1, "verified", "done")
	var incOut, incErr bytes.Buffer
	if code := runWithWriters([]string{"query", "--repo", dir}, &incOut, &incErr); code != queryExitOK {
		t.Fatalf("query incomplete-evidence exit=%d stderr=%s", code, incErr.String())
	}
	var incRes LocalQueryResult
	if err := json.Unmarshal(incOut.Bytes(), &incRes); err != nil {
		t.Fatal(err)
	}
	if incRes.Evidence.Status != "incomplete" || !incRes.Evidence.GovernanceRecords {
		t.Fatalf("expected incomplete evidence for stale c1 proof at HEAD c2, got %+v", incRes.Evidence)
	}

	// 4. Disposable checkout with COMPLETE evidence (current HEAD-matched verified proof at c2) matching visual /api/snapshot.
	writeQueryGovernanceDB(t, dir, c2, "verified", "done")
	var compOut, compErr bytes.Buffer
	if code := runWithWriters([]string{"query", "--repo", dir}, &compOut, &compErr); code != queryExitOK {
		t.Fatalf("query complete-evidence exit=%d stderr=%s", code, compErr.String())
	}
	var compRes LocalQueryResult
	if err := json.Unmarshal(compOut.Bytes(), &compRes); err != nil {
		t.Fatal(err)
	}
	visualSnap, err := sqliteadapter.New(dir).ReadSnapshot(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if compRes.Evidence.Status != "complete" || compRes.Evidence.TasksTotal != visualSnap.Summary.TasksTotal || compRes.Evidence.ProofsCurrentVerified != visualSnap.Summary.ProofsCurrentVerifiedCount {
		t.Fatalf("complete evidence mismatch vs visual snapshot: cli=%+v visual=%+v", compRes.Evidence, visualSnap.Summary)
	}

	// Meaningful exit codes: invalid flags (2), invalid rev (2), unknown rev (4), unknown component (4).
	var sinkOut, sinkErr bytes.Buffer
	if code := runWithWriters([]string{"query"}, &sinkOut, &sinkErr); code != queryExitInvalidInput || sinkOut.Len() != 0 {
		t.Fatalf("expected exit 2 and empty stdout for missing source, got code=%d stdout=%q", code, sinkOut.String())
	}
	sinkOut.Reset()
	sinkErr.Reset()
	if code := runWithWriters([]string{"query", "--repo", dir, "--rev", "--all"}, &sinkOut, &sinkErr); code != queryExitInvalidInput || sinkOut.Len() != 0 {
		t.Fatalf("expected exit 2 for invalid rev, got code=%d stdout=%q", code, sinkOut.String())
	}
	sinkOut.Reset()
	sinkErr.Reset()
	if code := runWithWriters([]string{"query", "--repo", dir, "--rev", "0000000000000000000000000000000000000000"}, &sinkOut, &sinkErr); code != queryExitNotFound || sinkOut.Len() != 0 {
		t.Fatalf("expected exit 4 for missing rev, got code=%d stdout=%q", code, sinkOut.String())
	}
	sinkOut.Reset()
	sinkErr.Reset()
	if code := runWithWriters([]string{"query", "--repo", dir, "--component", "nonexistent/component"}, &sinkOut, &sinkErr); code != queryExitNotFound || sinkOut.Len() != 0 {
		t.Fatalf("expected exit 4 for missing component, got code=%d stdout=%q", code, sinkOut.String())
	}
	_ = snapshot.SchemaVersion
}

type failOnNetworkTransport struct {
	hits *int
}

func (f failOnNetworkTransport) RoundTrip(r *http.Request) (*http.Response, error) {
	*f.hits++
	return nil, errors.New("unexpected network request: " + r.URL.String())
}

func TestCLIQuerySignedInZeroNetworkAndUnauthenticatedIsolation20(t *testing.T) {
	dir, _, c2 := createDisposableQueryRepo(t)
	beforeHash := hashDirTree(t, dir)

	// Trap ANY accidental network attempt through http.DefaultTransport.
	networkHits := 0
	origTransport := http.DefaultTransport
	http.DefaultTransport = failOnNetworkTransport{hits: &networkHits}
	t.Cleanup(func() { http.DefaultTransport = origTransport })

	// 1. Fresh unauthenticated session with --require-session MUST fail closed (exit 5) and expose ZERO project data.
	emptySession := filepath.Join(t.TempDir(), "cloud-account.json")
	var unauthOut, unauthErr bytes.Buffer
	code := runWithWriters([]string{
		"query", "--repo", dir, "--require-session", "--session-file", emptySession,
	}, &unauthOut, &unauthErr)
	if code != queryExitUnauthenticated {
		t.Fatalf("expected exit %d for unauthenticated session, got %d (stderr=%s)", queryExitUnauthenticated, code, unauthErr.String())
	}
	if unauthOut.Len() != 0 {
		t.Fatalf("unauthenticated session MUST emit zero stdout project data, got %q", unauthOut.String())
	}
	for _, secret := range []string{filepath.Base(dir), c2, "internal/core", "cmd/app"} {
		if strings.Contains(unauthErr.String(), secret) {
			t.Fatalf("unauthenticated stderr leaked project data %q: %s", secret, unauthErr.String())
		}
	}

	// 2. Signed-in local GitHub session executes read-only query with ZERO network requests and ZERO checkout mutations.
	signedInSession := filepath.Join(t.TempDir(), "cloud-account.json")
	sessionPayload := map[string]any{
		"version":       1,
		"api_origin":    cloudaccount.DefaultAPIOrigin,
		"access_token":  "synthetic-access-token",
		"refresh_token": "synthetic-refresh-token",
		"expires_at":    time.Now().Add(time.Hour).Unix(),
		"profile": map[string]any{
			"user_id":      "usr_synthetic_1",
			"github_login": "synthetic-reviewer",
		},
		"signed_in_at": time.Now().UTC().Format(time.RFC3339),
		"sync":         map[string]any{"status": "never"},
	}
	rawSess, err := json.Marshal(sessionPayload)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(signedInSession, rawSess, 0o600); err != nil {
		t.Fatal(err)
	}

	var authOut, authErr bytes.Buffer
	code = runWithWriters([]string{
		"query", "--repo", dir, "--rev", c2, "--require-session", "--session-file", signedInSession,
	}, &authOut, &authErr)
	if code != queryExitOK {
		t.Fatalf("signed-in local query failed: exit=%d stderr=%s", code, authErr.String())
	}
	var authRes LocalQueryResult
	if err := json.Unmarshal(authOut.Bytes(), &authRes); err != nil {
		t.Fatalf("unmarshal signed-in query json: %v", err)
	}
	if !authRes.Session.Authenticated || authRes.Session.GitHubLogin != "synthetic-reviewer" || authRes.Session.NetworkRequests != 0 {
		t.Fatalf("unexpected session metadata: %+v", authRes.Session)
	}
	if networkHits != 0 {
		t.Fatalf("local query after GitHub sign-in made %d unexpected network requests!", networkHits)
	}
	if afterHash := hashDirTree(t, dir); afterHash != beforeHash {
		t.Fatalf("signed-in local query mutated checkout! before=%s after=%s", beforeHash, afterHash)
	}
}

func TestCLIQueryReturnToWorkBriefingView139(t *testing.T) {
	// 1. Fixture briefing with explicit pinned cursor flags
	var fixOut, fixErr bytes.Buffer
	code := runWithWriters([]string{
		"query", "--fixture", "--view", "briefing",
		"--since-seq", "42",
		"--since-revision", "111122223333",
		"--baseline-ref", "baseline:overnight",
		"--window-id", "win-cli-01",
	}, &fixOut, &fixErr)
	if code != queryExitOK {
		t.Fatalf("query --fixture --view briefing exit=%d stderr=%s", code, fixErr.String())
	}
	var fixRes LocalQueryResult
	if err := json.Unmarshal(fixOut.Bytes(), &fixRes); err != nil {
		t.Fatalf("unmarshal fixture briefing: %v", err)
	}
	if fixRes.Briefing == nil || fixRes.Briefing.SchemaVersion != "darkmatter.return_to_work_briefing.v1" {
		t.Fatalf("expected return_to_work_briefing.v1 payload, got %+v", fixRes.Briefing)
	}
	if fixRes.Briefing.GrantsAuthority || fixRes.Briefing.Cursor.SinceSeq == nil || *fixRes.Briefing.Cursor.SinceSeq != 42 ||
		fixRes.Briefing.Cursor.SinceRevision != "111122223333" || fixRes.Briefing.Cursor.BaselineRef != "baseline:overnight" ||
		fixRes.Briefing.Cursor.WindowID != "win-cli-01" {
		t.Fatalf("unexpected briefing cursor metadata: %+v", fixRes.Briefing.Cursor)
	}

	// 2. Local repo briefing with stale proof (c1 proof at HEAD c2) MUST keep false completion out of independently_qualified
	dir, c1, c2 := createDisposableQueryRepo(t)
	writeQueryGovernanceDB(t, dir, c1, "verified", "done")
	beforeHash := hashDirTree(t, dir)

	var localOut, localErr bytes.Buffer
	code = runWithWriters([]string{
		"query", "--repo", dir, "--view", "briefing",
		"--since-revision", c1,
		"--window-id", "win-local-02",
	}, &localOut, &localErr)
	if code != queryExitOK {
		t.Fatalf("query --repo --view briefing exit=%d stderr=%s", code, localErr.String())
	}
	var localRes LocalQueryResult
	if err := json.Unmarshal(localOut.Bytes(), &localRes); err != nil {
		t.Fatalf("unmarshal local briefing: %v", err)
	}
	if localRes.Briefing == nil || len(localRes.Briefing.IndependentlyQualified) != 0 || len(localRes.Briefing.StaleProof) == 0 || len(localRes.Briefing.AgentReportedDone) == 0 {
		t.Fatalf("stale proof + claimed done must stay out of independently_qualified: %+v", localRes.Briefing)
	}
	if len(localRes.Briefing.ChangedMaterialScope) == 0 || localRes.Revision.SHA != c2 {
		t.Fatalf("expected HEAD drift vs since-revision c1 in changed_material_scope: %+v", localRes.Briefing)
	}
	if afterHash := hashDirTree(t, dir); afterHash != beforeHash {
		t.Fatalf("briefing CLI query mutated checkout!")
	}

	// 3. Invalid --since-seq returns exit 2 with zero stdout
	var badOut, badErr bytes.Buffer
	if code := runWithWriters([]string{"query", "--fixture", "--view", "briefing", "--since-seq", "notanint"}, &badOut, &badErr); code != queryExitInvalidInput || badOut.Len() != 0 {
		t.Fatalf("expected exit 2 on bad --since-seq, got %d stdout=%q", code, badOut.String())
	}
}
