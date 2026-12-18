package manifold

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func runGitTestCmd(t *testing.T, dir string, args ...string) string {
	t.Helper()
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(),
		"GIT_AUTHOR_NAME=Tester",
		"GIT_AUTHOR_EMAIL=tester@example.com",
		"GIT_COMMITTER_NAME=Tester",
		"GIT_COMMITTER_EMAIL=tester@example.com",
	)
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("git %v failed: %v\n%s", args, err, string(out))
	}
	return strings.TrimSpace(string(out))
}

func writeTrajTestFile(t *testing.T, root, rel, content string) {
	t.Helper()
	p := filepath.Join(root, rel)
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatalf("mkdir %s: %v", p, err)
	}
	if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
		t.Fatalf("write %s: %v", p, err)
	}
}

func TestBuildComponentTrajectoryFullLifecycleAndInvariants(t *testing.T) {
	ResetCodebaseCaches()
	dir := t.TempDir()
	runGitTestCmd(t, dir, "init", "-b", "main")

	writeTrajTestFile(t, dir, "README.md", "# Test Repo\n")
	runGitTestCmd(t, dir, "add", ".")
	runGitTestCmd(t, dir, "commit", "-m", "Initial pre-decapod commit")

	writeTrajTestFile(t, dir, ".decapod/config.toml", "[repo]\nproduct_name = \"demo\"\n")
	writeTrajTestFile(t, dir, "src/lib.rs", "pub mod schema;\n")
	writeTrajTestFile(t, dir, "src/schema.rs", "pub struct TableSchema {\n    pub name: String,\n}\n")
	writeTrajTestFile(t, dir, "src/adapter/sqlite/mod.rs", `pub struct SqliteAdapter;

pub struct SchemaObject {
    pub name: String,
}

pub struct RebuildResult {
    pub rows: usize,
}

pub fn rebuild_database() -> RebuildResult {
    RebuildResult { rows: 0 }
}

pub fn copy_table_rows() -> usize {
    42
}

pub fn validate_recovery_paths() -> bool {
    true
}
`)
	writeTrajTestFile(t, dir, "src/old_runtime.rs", `pub struct RuntimeEngine {
    pub id: u64,
    pub label: String,
    pub retries: usize,
    pub timeout_ms: u64,
    pub strict: bool,
}

impl RuntimeEngine {
    pub fn start(&self) -> bool {
        self.strict && self.retries > 0
    }
    pub fn stop(&self) -> bool {
        true
    }
}
`)
	runGitTestCmd(t, dir, "add", ".")
	runGitTestCmd(t, dir, "commit", "-m", "Bootstrap Decapod governance")

	writeTrajTestFile(t, dir, "src/budget.rs", `pub struct ResourceBudget {
    pub max_rows: usize,
}

impl ResourceBudget {
    pub fn v1() -> Self {
        Self { max_rows: 1000 }
    }
    pub fn validate(&self) -> bool {
        self.max_rows > 0
    }
}
`)
	writeTrajTestFile(t, dir, "src/http_pool.rs", "use crate::budget::ResourceBudget;\npub fn pool_init(b: &ResourceBudget) -> usize { b.max_rows }\n")
	writeTrajTestFile(t, dir, "src/sqlite_consumer.rs", "use crate::budget::ResourceBudget;\npub fn local_rows(b: &ResourceBudget) -> usize { b.max_rows }\n")
	writeTrajTestFile(t, dir, ".decapod/governance.json", `{"change":{"id":"chg_birth"},"sections":{"trajectory":{"checks":[{"name":"cargo_test","status":"passed"}]}},"claims":{}}`)
	runGitTestCmd(t, dir, "add", ".")
	birthSHA := runGitTestCmd(t, dir, "commit", "-m", "Add resource budgets")
	_ = birthSHA

	writeTrajTestFile(t, dir, "src/budget.rs", `pub struct ResourceBudget {
    pub max_rows: usize,
    pub http_max_in_flight: usize,
}

impl ResourceBudget {
    pub fn v1() -> Self {
        Self { max_rows: 1000, http_max_in_flight: 16 }
    }
    pub fn http_max_in_flight(&self) -> usize {
        self.http_max_in_flight
    }
    pub fn validate(&self) -> bool {
        self.max_rows > 0 && self.http_max_in_flight > 0
    }
}
`)
	writeTrajTestFile(t, dir, "src/http_pool.rs", "use crate::budget::ResourceBudget;\npub fn pool_init(b: &ResourceBudget) -> usize { b.http_max_in_flight() }\n")
	writeTrajTestFile(t, dir, "tests/http_pool_async.rs", "use crate::budget::ResourceBudget;\n#[test] fn test_pool() { let _ = ResourceBudget::v1().http_max_in_flight(); }\n")
	writeTrajTestFile(t, dir, ".decapod/governance.json", `{"change":{"id":"chg_http_pool"},"checkpoints":[{"id":"cp_141","proof_refs":["tests/http_pool_async.rs"]}],"sections":{"trajectory":{"checks":[{"name":"cargo_test","status":"passed"},{"name":"live_supabase","status":"unavailable"}]}},"claims":{"dactyl-http-pool-budgets":{"status":"open"}}}`)
	runGitTestCmd(t, dir, "add", ".")
	runGitTestCmd(t, dir, "commit", "-m", "Extend ResourceBudget with HTTP pool limits")

	writeTrajTestFile(t, dir, "src/adapter/sqlite/mod.rs", "pub struct SqliteAdapter;\npub mod recovery;\n")
	writeTrajTestFile(t, dir, "src/adapter/sqlite/recovery.rs", `pub struct SchemaObject {
    pub name: String,
    pub sql: String,
}

pub struct RebuildResult {
    pub rows: usize,
    pub verified: bool,
}

pub fn rebuild_database() -> RebuildResult {
    RebuildResult { rows: 0, verified: true }
}

pub fn copy_table_rows() -> usize {
    42
}

pub fn validate_recovery_paths() -> bool {
    true
}

pub fn hardened_staging_check() -> bool {
    true
}
`)
	runGitTestCmd(t, dir, "add", ".")
	runGitTestCmd(t, dir, "commit", "-m", "Extract sqlite recovery module")

	runGitTestCmd(t, dir, "mv", "src/old_runtime.rs", "src/new_runtime.rs")
	writeTrajTestFile(t, dir, "src/new_runtime.rs", `pub struct RuntimeEngine {
    pub id: u64,
    pub label: String,
    pub retries: usize,
    pub timeout_ms: u64,
    pub strict: bool,
}

impl RuntimeEngine {
    pub fn start(&self) -> bool {
        self.strict && self.retries > 0
    }
    pub fn stop(&self) -> bool {
        false
    }
}
`)
	runGitTestCmd(t, dir, "add", ".")
	runGitTestCmd(t, dir, "commit", "-m", "Rename old_runtime to new_runtime")

	writeTrajTestFile(t, dir, "README.md", "# Test Repo\nUpdated\n")
	writeTrajTestFile(t, dir, ".decapod/governance.json", `{"change":{"id":"chg_head_readme"},"baseline":{"unresolved":{"claim:dactyl-http-pool-budgets":{"status":"open"}}},"checkpoints":[{"id":"cp_head","proof_refs":["/private/tmp/local-check.json"]}],"sections":{"trajectory":{"checks":[{"name":"cargo_fmt","status":"passed"},{"name":"failing_check","status":"failed"}]}}}`)
	runGitTestCmd(t, dir, "add", ".")
	runGitTestCmd(t, dir, "commit", "-m", "Update README at HEAD")

	ctx := context.Background()

	traj, err := BuildComponentTrajectory(ctx, ComponentTrajectoryOptions{
		RepoRoot:     dir,
		ComponentID:  "src/budget",
		Neighborhood: 1,
	})
	if err != nil {
		t.Fatalf("BuildComponentTrajectory(src/budget): %v", err)
	}
	if traj.SchemaVersion != ComponentTrajectorySchemaVersion {
		t.Fatalf("unexpected schema: %s", traj.SchemaVersion)
	}
	if traj.Anchor.PreDecapodCommitCount != 1 {
		t.Fatalf("expected 1 pre-decapod commit, got %d", traj.Anchor.PreDecapodCommitCount)
	}
	if traj.Coverage != "complete_trajectory" {
		t.Fatalf("expected complete_trajectory, got %s", traj.Coverage)
	}
	if len(traj.Slices) != 3 {
		t.Fatalf("expected 3 slices (birth, interface_change, head unchanged_checkpoint), got %d: %+v", len(traj.Slices), traj.Slices)
	}
	if traj.Slices[0].EventKind != "birth" || traj.Slices[0].ContinuityFromPrev != "pre_birth" {
		t.Fatalf("slice[0] expected birth/pre_birth, got %s/%s", traj.Slices[0].EventKind, traj.Slices[0].ContinuityFromPrev)
	}
	if traj.Slices[1].EventKind != "interface_change" || traj.Slices[1].ContinuityFromPrev != "verified_exact" {
		t.Fatalf("slice[1] expected interface_change/verified_exact, got %s/%s", traj.Slices[1].EventKind, traj.Slices[1].ContinuityFromPrev)
	}
	foundHttpGetter := false
	for _, cs := range traj.Slices[1].ChangedSymbols {
		if cs.Name == "http_max_in_flight" && cs.ChangeKind == "added" && strings.HasPrefix(cs.Location, "src/budget.rs:") {
			foundHttpGetter = true
		}
	}
	if !foundHttpGetter {
		t.Fatalf("expected http_max_in_flight added symbol with file:line, got %+v", traj.Slices[1].ChangedSymbols)
	}

	obsSet := map[string]bool{}
	for _, od := range traj.Slices[1].ObservedDependents {
		if !od.WitnessedInCommit {
			t.Fatalf("observed dependent must have witnessed_in_commit=true: %+v", od)
		}
		obsSet[od.FilePath] = true
	}
	if !obsSet["src/http_pool.rs"] {
		t.Fatalf("expected src/http_pool.rs in observed_dependents, got %+v", traj.Slices[1].ObservedDependents)
	}
	potSet := map[string]bool{}
	for _, pd := range traj.Slices[1].PotentialDependents {
		if pd.WitnessedInCommit {
			t.Fatalf("potential dependent must have witnessed_in_commit=false: %+v", pd)
		}
		if obsSet[pd.FilePath] {
			t.Fatalf("observed and potential dependents must be disjoint, overlap on %s", pd.FilePath)
		}
		potSet[pd.FilePath] = true
	}
	if !potSet["src/sqlite_consumer.rs"] {
		t.Fatalf("expected untouched src/sqlite_consumer.rs in potential_dependents, got %+v", traj.Slices[1].PotentialDependents)
	}

	if traj.Slices[0].GovernanceBinding.ProofVerdict != "recorded_unverified" {
		t.Fatalf("slice[0] all-passed committed governance.json must emit proof_verdict=recorded_unverified, got %+v", traj.Slices[0].GovernanceBinding)
	}
	if traj.Slices[1].GovernanceBinding.Status != "historical" {
		t.Fatalf("slice[1] governance status must be historical, got %s", traj.Slices[1].GovernanceBinding.Status)
	}
	if traj.Slices[2].EventKind != "unchanged_checkpoint" || !traj.Slices[2].IsHead {
		t.Fatalf("slice[2] expected HEAD unchanged_checkpoint, got %+v", traj.Slices[2])
	}
	if traj.Slices[2].GovernanceBinding.Status != "current" || traj.Slices[2].GovernanceBinding.ProofVerdict != "failed" {
		t.Fatalf("HEAD governance binding with failed check must be status=current, proof_verdict=failed, got %+v", traj.Slices[2].GovernanceBinding)
	}
	if !strings.Contains(traj.Slices[2].GovernanceBinding.Disclosure, "/tmp") {
		t.Fatalf("expected ephemeral /tmp warning in disclosure, got: %s", traj.Slices[2].GovernanceBinding.Disclosure)
	}

	writeTrajTestFile(t, dir, ".decapod/data/todo.db", "fake mutable task state")
	traj2, err := BuildComponentTrajectory(ctx, ComponentTrajectoryOptions{
		RepoRoot:     dir,
		ComponentID:  "src/budget",
		Neighborhood: 1,
	})
	if err != nil {
		t.Fatalf("second BuildComponentTrajectory: %v", err)
	}
	if !traj2.CacheHit || len(traj2.Slices) != len(traj.Slices) {
		t.Fatalf("expected cache hit with identical slices, got hit=%v len=%d", traj2.CacheHit, len(traj2.Slices))
	}

	splitTraj, err := BuildComponentTrajectory(ctx, ComponentTrajectoryOptions{
		RepoRoot:     dir,
		ComponentID:  "src/adapter/sqlite",
		Neighborhood: 1,
	})
	if err != nil {
		t.Fatalf("BuildComponentTrajectory(src/adapter/sqlite): %v", err)
	}
	foundSplit := false
	for _, sl := range splitTraj.Slices {
		if sl.EventKind == "derived_ambiguous_split" && sl.ContinuityFromPrev == "derived_ambiguous_split" {
			foundSplit = true
			if sl.RenameSimilarityPercent != nil {
				t.Fatalf("derived_ambiguous_split must not fabricate rename similarity, got %v", *sl.RenameSimilarityPercent)
			}
		}
	}
	if !foundSplit {
		t.Fatalf("expected derived_ambiguous_split slice on src/adapter/sqlite, got %+v", splitTraj.Slices)
	}

	renameTraj, err := BuildComponentTrajectory(ctx, ComponentTrajectoryOptions{
		RepoRoot:     dir,
		ComponentID:  "src/new_runtime",
		Neighborhood: 0,
	})
	if err != nil {
		t.Fatalf("BuildComponentTrajectory(src/new_runtime): %v", err)
	}
	foundRename := false
	for _, sl := range renameTraj.Slices {
		if sl.EventKind == "exact_git_rename" && sl.ContinuityFromPrev == "exact_git_rename" && sl.RenameSimilarityPercent != nil && *sl.RenameSimilarityPercent >= 70 {
			foundRename = true
		}
	}
	if !foundRename {
		t.Fatalf("expected exact_git_rename slice on src/new_runtime, got %+v", renameTraj.Slices)
	}

	unchTraj, err := BuildComponentTrajectory(ctx, ComponentTrajectoryOptions{
		RepoRoot:     dir,
		ComponentID:  "src/schema",
		Neighborhood: 0,
	})
	if err != nil {
		t.Fatalf("BuildComponentTrajectory(src/schema): %v", err)
	}
	if unchTraj.UnchangedSpanCommits != 5 {
		t.Fatalf("expected unchanged_span_commits=5 on src/schema, got %d", unchTraj.UnchangedSpanCommits)
	}
	if unchTraj.UnchangedBlobSHA == "" {
		t.Fatalf("expected invariant unchanged_blob_sha on src/schema")
	}
	if len(unchTraj.Slices) != 2 || unchTraj.Slices[1].EventKind != "unchanged_checkpoint" {
		t.Fatalf("expected 2 slices (genesis + unchanged_checkpoint) for unchanged control, got %+v", unchTraj.Slices)
	}

	ResetCodebaseCaches()
	capped, err := BuildComponentTrajectory(ctx, ComponentTrajectoryOptions{
		RepoRoot:     dir,
		ComponentID:  "src/budget",
		Neighborhood: 0,
		MaxSlices:    2,
	})
	if err != nil {
		t.Fatalf("BuildComponentTrajectory capped: %v", err)
	}
	if capped.Coverage != "bounded_sampled" || len(capped.Slices) != 2 {
		t.Fatalf("expected bounded_sampled with 2 slices, got coverage=%s len=%d", capped.Coverage, len(capped.Slices))
	}
}

func TestBuildComponentTrajectoryShallowAndRemoval(t *testing.T) {
	ResetCodebaseCaches()
	originDir := t.TempDir()
	runGitTestCmd(t, originDir, "init", "-b", "main")
	writeTrajTestFile(t, originDir, ".decapod/config.toml", "[repo]\nproduct_name = \"shallow-demo\"\n")
	writeTrajTestFile(t, originDir, "src/legacy.rs", "pub fn old_api() -> i32 { 1 }\n")
	runGitTestCmd(t, originDir, "add", ".")
	runGitTestCmd(t, originDir, "commit", "-m", "Genesis with legacy")

	writeTrajTestFile(t, originDir, "src/legacy.rs", "pub fn old_api() -> i32 { 2 }\n")
	runGitTestCmd(t, originDir, "add", ".")
	runGitTestCmd(t, originDir, "commit", "-m", "Update legacy")

	runGitTestCmd(t, originDir, "rm", "src/legacy.rs")
	writeTrajTestFile(t, originDir, "src/current.rs", "pub fn new_api() -> i32 { 3 }\n")
	runGitTestCmd(t, originDir, "add", ".")
	runGitTestCmd(t, originDir, "commit", "-m", "Remove legacy and add current")

	ctx := context.Background()

	remTraj, err := BuildComponentTrajectory(ctx, ComponentTrajectoryOptions{
		RepoRoot:     originDir,
		ComponentID:  "src/legacy.rs",
		Neighborhood: 0,
	})
	if err != nil {
		t.Fatalf("removed trajectory: %v", err)
	}
	if remTraj.TargetKind != "removed" || len(remTraj.Slices) < 2 {
		t.Fatalf("expected removed trajectory with >=2 slices, got kind=%s slices=%d", remTraj.TargetKind, len(remTraj.Slices))
	}
	last := remTraj.Slices[len(remTraj.Slices)-1]
	if last.EventKind != "removal" {
		t.Fatalf("expected final slice event_kind=removal, got %+v", last)
	}

	shallowDir := t.TempDir()
	runGitTestCmd(t, shallowDir, "clone", "--depth=1", "file://"+originDir, ".")
	ResetCodebaseCaches()
	shTraj, err := BuildComponentTrajectory(ctx, ComponentTrajectoryOptions{
		RepoRoot:     shallowDir,
		ComponentID:  "src/current",
		Neighborhood: 0,
	})
	if err != nil {
		t.Fatalf("shallow trajectory: %v", err)
	}
	if !shTraj.Anchor.IsShallow || shTraj.Anchor.HistoryCompleteness != "shallow" {
		t.Fatalf("expected shallow anchor disclosure, got %+v", shTraj.Anchor)
	}
	if len(shTraj.Slices) == 0 || shTraj.Slices[0].ContinuityFromPrev != "missing_or_gap" {
		t.Fatalf("expected shallow genesis slice continuity=missing_or_gap, got %+v", shTraj.Slices)
	}
}

func TestBuildComponentTrajectoryCoEvolutionTracks(t *testing.T) {
	ResetCodebaseCaches()
	dir := t.TempDir()
	runGitTestCmd(t, dir, "init", "-b", "main")

	writeTrajTestFile(t, dir, ".decapod/config.toml", "[repo]\nproduct_name = \"coev-demo\"\n")
	writeTrajTestFile(t, dir, "src/budget.rs", "pub struct ResourceBudget { pub max_rows: usize }\npub fn check_budget(b: &ResourceBudget) -> bool { b.max_rows > 0 }\n")
	writeTrajTestFile(t, dir, "src/http_pool.rs", "use crate::budget::ResourceBudget;\npub fn pool_limit(b: &ResourceBudget) -> usize { b.max_rows }\n")
	writeTrajTestFile(t, dir, "src/adapter/neon/mod.rs", "use crate::budget::ResourceBudget;\npub fn neon_limit(b: &ResourceBudget) -> usize { b.max_rows }\n")
	writeTrajTestFile(t, dir, "src/adapter/sqlite/mod.rs", "use crate::budget::ResourceBudget;\npub fn sqlite_limit(b: &ResourceBudget) -> usize { b.max_rows }\n")
	runGitTestCmd(t, dir, "add", ".")
	runGitTestCmd(t, dir, "commit", "-m", "Genesis budget and adapters")

	writeTrajTestFile(t, dir, "src/budget.rs", "pub struct ResourceBudget { pub max_rows: usize, pub max_bytes: usize }\npub fn check_budget(b: &ResourceBudget) -> bool { b.max_rows > 0 && b.max_bytes > 0 }\n")
	writeTrajTestFile(t, dir, "src/http_pool.rs", "use crate::budget::ResourceBudget;\npub fn pool_limit(b: &ResourceBudget) -> usize { b.max_rows + b.max_bytes }\n")
	writeTrajTestFile(t, dir, "src/adapter/neon/mod.rs", "use crate::budget::ResourceBudget;\npub fn neon_limit(b: &ResourceBudget) -> usize { b.max_rows + b.max_bytes }\n")
	runGitTestCmd(t, dir, "add", ".")
	runGitTestCmd(t, dir, "commit", "-m", "Expand ResourceBudget across http_pool and neon")
	coSHA1 := runGitTestCmd(t, dir, "rev-parse", "HEAD")

	writeTrajTestFile(t, dir, "src/budget.rs", "pub struct ResourceBudget { pub max_rows: usize, pub max_bytes: usize, pub strict: bool }\npub fn check_budget(b: &ResourceBudget) -> bool { b.strict && b.max_rows > 0 }\n")
	writeTrajTestFile(t, dir, "src/http_pool.rs", "use crate::budget::ResourceBudget;\npub fn pool_limit(b: &ResourceBudget) -> usize { if b.strict { b.max_rows } else { b.max_bytes } }\n")
	runGitTestCmd(t, dir, "add", ".")
	runGitTestCmd(t, dir, "commit", "-m", "Add strict mode to budget and http_pool")
	coSHA2 := runGitTestCmd(t, dir, "rev-parse", "HEAD")

	ctx := context.Background()
	traj, err := BuildComponentTrajectory(ctx, ComponentTrajectoryOptions{
		RepoRoot:     dir,
		ComponentID:  "src/budget",
		Neighborhood: 1,
	})
	if err != nil {
		t.Fatalf("BuildComponentTrajectory: %v", err)
	}

	if len(traj.CoEvolutionTracks) < 2 {
		t.Fatalf("expected >= 2 co_evolution_tracks (http_pool, adapter/neon), got %+v", traj.CoEvolutionTracks)
	}
	if len(traj.CoEvolutionTracks) > 3 {
		t.Fatalf("co_evolution_tracks must be bounded to <= 3, got %d", len(traj.CoEvolutionTracks))
	}

	byID := map[string]TrajectoryCoEvolutionTrack{}
	for _, tr := range traj.CoEvolutionTracks {
		if !tr.Witnessed || tr.TrackKind != "co_modified" || tr.CoChangeCount != len(tr.Commits) || tr.CoChangeCount == 0 {
			t.Fatalf("invalid co_evolution_track invariants: %+v", tr)
		}
		byID[tr.ComponentID] = tr
	}
	hp, okHP := byID["src/http_pool"]
	neon, okNeon := byID["src/adapter/neon"]
	if !okHP || !okNeon {
		t.Fatalf("expected src/http_pool and src/adapter/neon in co_evolution_tracks, got %+v", traj.CoEvolutionTracks)
	}
	if hp.CoChangeCount < 2 {
		t.Fatalf("expected src/http_pool to record >= 2 co-changes, got %+v", hp)
	}

	foundCo1, foundCo2 := false, false
	for _, c := range hp.Commits {
		if c.CommitSHA == coSHA1 {
			foundCo1 = true
		}
		if c.CommitSHA == coSHA2 {
			foundCo2 = true
		}
	}
	if !foundCo1 || !foundCo2 {
		t.Fatalf("expected src/http_pool track to contain exact co-change commits %s and %s, got %+v", coSHA1, coSHA2, hp.Commits)
	}

	for _, c := range neon.Commits {
		if c.CommitSHA == coSHA2 {
			t.Fatalf("src/adapter/neon was untouched in %s and must NOT appear in its commits", coSHA2)
		}
	}

	if len(traj.UntouchedStaticTracks) == 0 {
		t.Fatalf("expected untouched_static_tracks to include src/adapter/sqlite, got empty")
	}
	foundSQLite := false
	for _, ut := range traj.UntouchedStaticTracks {
		if ut.Witnessed || ut.TrackKind != "untouched_static" || ut.CoChangeCount != 0 || len(ut.Commits) != 0 {
			t.Fatalf("invalid untouched_static_track invariants: %+v", ut)
		}
		if _, inCo := byID[ut.ComponentID]; inCo {
			t.Fatalf("disjointness violated: %s appeared in both co_evolution_tracks and untouched_static_tracks", ut.ComponentID)
		}
		if ut.ComponentID == "src/adapter/sqlite" {
			foundSQLite = true
		}
	}
	if !foundSQLite {
		t.Fatalf("expected src/adapter/sqlite in untouched_static_tracks, got %+v", traj.UntouchedStaticTracks)
	}
}

func TestTrajectoryFailedClaimsAndCommittedJSONProofHonesty(t *testing.T) {
	ResetCodebaseCaches()
	dir := t.TempDir()
	runGitTestCmd(t, dir, "init", "-b", "main")

	writeTrajTestFile(t, dir, ".decapod/config.toml", "[repo]\nproduct_name = \"honesty-demo\"\n")
	writeTrajTestFile(t, dir, "src/core.rs", "pub fn alpha() -> i32 { 1 }\n")
	writeTrajTestFile(t, dir, ".decapod/governance.json", `{"change":{"id":"chg_pass"},"sections":{"trajectory":{"checks":[{"name":"cargo_test","status":"passed"}]}},"claims":{"c1":{"status":"verified"}}}`)
	runGitTestCmd(t, dir, "add", ".")
	runGitTestCmd(t, dir, "commit", "-m", "Commit 1: all checks passed in committed JSON")

	for i, claimStatus := range []string{"failed", "falsified", "rejected"} {
		writeTrajTestFile(t, dir, "src/core.rs", "pub fn alpha() -> i32 { "+string(rune('2'+i))+" }\n")
		writeTrajTestFile(t, dir, ".decapod/governance.json", `{"change":{"id":"chg_`+claimStatus+`"},"sections":{"trajectory":{"checks":[{"name":"cargo_test","status":"passed"}]}},"claims":{"claim_`+claimStatus+`":{"status":"`+claimStatus+`"}}}`)
		runGitTestCmd(t, dir, "add", ".")
		runGitTestCmd(t, dir, "commit", "-m", "Commit with "+claimStatus+" claim")
	}

	writeTrajTestFile(t, dir, "src/core.rs", "pub fn alpha() -> i32 { 9 }\n")
	writeTrajTestFile(t, dir, ".decapod/governance.json", `{"change":{"id":"chg_partial"},"sections":{"trajectory":{"checks":[{"name":"cargo_test","status":"passed"}]}},"claims":[{"id":"unrelated_claim","status":"open"}]}`)
	runGitTestCmd(t, dir, "add", ".")
	runGitTestCmd(t, dir, "commit", "-m", "Commit with open unrelated claim")

	traj, err := BuildComponentTrajectory(context.Background(), ComponentTrajectoryOptions{
		RepoRoot:     dir,
		ComponentID:  "src/core",
		Neighborhood: 0,
	})
	if err != nil {
		t.Fatalf("BuildComponentTrajectory: %v", err)
	}
	if len(traj.Slices) != 5 {
		t.Fatalf("expected 5 slices, got %d", len(traj.Slices))
	}

	if traj.Slices[0].GovernanceBinding.ProofVerdict != "recorded_unverified" {
		t.Fatalf("slice[0] expected recorded_unverified, got %+v", traj.Slices[0].GovernanceBinding)
	}

	for _, idx := range []int{1, 2, 3} {
		if traj.Slices[idx].GovernanceBinding.ProofVerdict != "failed" {
			t.Fatalf("slice[%d] with failed/falsified/rejected claim must emit verdict=failed, got %+v", idx, traj.Slices[idx].GovernanceBinding)
		}
	}

	if traj.Slices[4].GovernanceBinding.ProofVerdict != "partial" {
		t.Fatalf("slice[4] with open claim expected partial, got %+v", traj.Slices[4].GovernanceBinding)
	}
}

func TestTrajectoryCoModifiedUnrelatedTestDoesNotFabricateStaticEdgeOrLineSuffixedID(t *testing.T) {
	ResetCodebaseCaches()
	dir := t.TempDir()
	runGitTestCmd(t, dir, "init", "-b", "main")

	writeTrajTestFile(t, dir, ".decapod/config.toml", "[repo]\nproduct_name = \"edge-honesty\"\n")
	writeTrajTestFile(t, dir, "src/budget.rs", "pub struct ResourceBudget { pub max_rows: usize }\n")
	runGitTestCmd(t, dir, "add", ".")
	runGitTestCmd(t, dir, "commit", "-m", "Genesis budget")

	writeTrajTestFile(t, dir, "src/budget.rs", "pub struct ResourceBudget { pub max_rows: usize, pub strict: bool }\n")
	writeTrajTestFile(t, dir, "src/real_caller.rs", "use crate::budget::ResourceBudget;\npub fn run(b: &ResourceBudget) -> bool { b.strict }\n")
	writeTrajTestFile(t, dir, "tests/unrelated_smoke.rs", "#[test]\nfn unrelated_math() { assert_eq!(2 + 2, 4); }\n")
	runGitTestCmd(t, dir, "add", ".")
	runGitTestCmd(t, dir, "commit", "-m", "Add real caller and unrelated smoke test")

	traj, err := BuildComponentTrajectory(context.Background(), ComponentTrajectoryOptions{
		RepoRoot:     dir,
		ComponentID:  "src/budget",
		Neighborhood: 1,
	})
	if err != nil {
		t.Fatalf("BuildComponentTrajectory: %v", err)
	}
	if len(traj.Slices) < 2 {
		t.Fatalf("expected >= 2 slices, got %d", len(traj.Slices))
	}
	sl := traj.Slices[1]

	foundUnrelatedTag := false
	for _, od := range sl.ObservedDependents {
		if od.FilePath == "tests/unrelated_smoke.rs" {
			foundUnrelatedTag = true
			if od.Relation != "co_modified_test_no_static_ref" {
				t.Fatalf("BUG-6 regression: unrelated test must have relation=co_modified_test_no_static_ref, got %q", od.Relation)
			}
		}
	}
	if !foundUnrelatedTag {
		t.Fatalf("expected tests/unrelated_smoke.rs tagged in ObservedDependents, got %+v", sl.ObservedDependents)
	}
	foundRealEdge := false
	for _, se := range sl.StaticEdgesAdded {
		if strings.Contains(se, "tests/unrelated_smoke.rs") {
			t.Fatalf("BUG-6 regression: unrelated co-modified test fabricated StaticEdgesAdded entry: %q", se)
		}
		if strings.Contains(se, "src/real_caller.rs") {
			foundRealEdge = true
		}
	}
	if !foundRealEdge {
		t.Fatalf("expected real static caller in StaticEdgesAdded, got %+v", sl.StaticEdgesAdded)
	}

	if sl.Metrics.IncomingEdgeCount != 1 {
		t.Fatalf("BUG-6 regression: IncomingEdgeCount should be 1 (only src/real_caller.rs), got %d", sl.Metrics.IncomingEdgeCount)
	}

	syntheticSlices := []ComponentTrajectorySlice{
		{
			CommitSHA: "11111111", ShortSHA: "11111111", OrdinalIndex: 1, EventKind: "body_change",
			ObservedDependents: []TrajectoryDependentRef{
				{ComponentID: "src/caller_a", FilePath: "src/caller_a.rs", Relation: "static_import", WitnessedInCommit: true},
				{ComponentID: "src/caller_b", FilePath: "src/caller_b.rs", Relation: "static_import", WitnessedInCommit: true},
			},
			StaticEdgesAdded: []string{"src/caller_b.rs:12 -> src/budget.rs"},
		},
	}
	coTracks, _ := buildCoEvolutionTracks("src/budget", syntheticSlices)
	if len(coTracks) < 2 || coTracks[0].ComponentID != "src/caller_b" {
		t.Fatalf("BUG-6 regression: expected src/caller_b ranked first via newEdgeHits after stripping :line suffix, got %+v", coTracks)
	}
}
