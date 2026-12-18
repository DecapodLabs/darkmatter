package manifold

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"testing"
)

func initTempGitRepoForExport(t *testing.T) (repoDir string, commit1 string, commit2 string) {
	t.Helper()
	dir := t.TempDir()

	runGit := func(args ...string) string { return runProjectionGit(t, dir, args...) }
	runGit("init", "-b", "main")
	writeFixtureFile(t, filepath.Join(dir, "go.mod"), "module example.com/sample\n\ngo 1.24\n")
	writeFixtureFile(t, filepath.Join(dir, "cmd/app/main.go"), "package main\n\nimport \"example.com/sample/internal/core\"\n\nfunc main() { _ = core.Sentinel() }\n")
	writeFixtureFile(t, filepath.Join(dir, "internal/core/core.go"), "package core\n\n// SECRET_RAW_SOURCE_BLOB_MARKER_DO_NOT_EMIT\nfunc Sentinel() string { return \"ok\" }\n")
	runGit("add", ".")
	runGit("commit", "-m", "feat: seed app and core")
	c1 := runGit("rev-parse", "HEAD")

	writeFixtureFile(t, filepath.Join(dir, "internal/core/core.go"), "package core\n\n// SECRET_RAW_SOURCE_BLOB_MARKER_DO_NOT_EMIT\nfunc Sentinel() string { return \"ok-v2\" }\n")
	writeFixtureFile(t, filepath.Join(dir, "internal/api/api.go"), "package api\n\nimport \"example.com/sample/internal/core\"\n\nfunc Route() string { return core.Sentinel() }\n")
	runGit("add", ".")
	runGit("commit", "-m", "feat: add api layer (#2)")
	c2 := runGit("rev-parse", "HEAD")

	return dir, c1, c2
}

func writeFixtureFile(t *testing.T, fullPath, body string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(fullPath), 0o755); err != nil {
		t.Fatalf("mkdir %s: %v", fullPath, err)
	}
	if err := os.WriteFile(fullPath, []byte(body), 0o644); err != nil {
		t.Fatalf("write %s: %v", fullPath, err)
	}
}

func gitStatusPorcelain(t *testing.T, dir string) string {
	t.Helper()
	cmd := exec.Command("git", "-C", dir, "status", "--porcelain")
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("git status failed: %v\n%s", err, string(out))
	}
	return strings.TrimSpace(string(out))
}

func TestExportProjectionBundleCompleteAndDeterministic(t *testing.T) {
	dir, c1, c2 := initTempGitRepoForExport(t)
	hex40 := regexp.MustCompile(`^[0-9a-f]{40}$`)
	sha256Re := regexp.MustCompile(`^sha256:[0-9a-f]{64}$`)

	eng1 := NewEngine()
	bundle1, err := eng1.ExportProjectionBundle(context.Background(), ExportProjectionOptions{
		RepoRoot: dir,
	})
	if err != nil {
		t.Fatalf("ExportProjectionBundle failed: %v", err)
	}

	if bundle1.SchemaVersion != ProjectionBundleSchemaVersion {
		t.Fatalf("schema_version=%q, want %q", bundle1.SchemaVersion, ProjectionBundleSchemaVersion)
	}
	if bundle1.CommitSHA != c2 || !hex40.MatchString(bundle1.CommitSHA) {
		t.Fatalf("commit_sha=%q, want %q", bundle1.CommitSHA, c2)
	}
	if !hex40.MatchString(bundle1.TreeSHA) {
		t.Fatalf("tree_sha=%q is not 40-hex", bundle1.TreeSHA)
	}
	if bundle1.PredecessorSHA == nil || *bundle1.PredecessorSHA != c1 {
		t.Fatalf("predecessor_sha=%v, want %q", bundle1.PredecessorSHA, c1)
	}
	if bundle1.ProducerVersion != DefaultProducerVersion {
		t.Fatalf("producer_version=%q, want %q", bundle1.ProducerVersion, DefaultProducerVersion)
	}
	if bundle1.LayoutRevision != DefaultLayoutRevision {
		t.Fatalf("layout_revision=%q, want %q", bundle1.LayoutRevision, DefaultLayoutRevision)
	}

	if len(bundle1.Units) < 3 {
		t.Fatalf("expected overview + delta + component units, got %d units", len(bundle1.Units))
	}
	if bundle1.Units[0].UnitKind != "overview" || bundle1.Units[0].UnitKey != "overview" {
		t.Fatalf("first unit must be overview/overview, got %s/%s", bundle1.Units[0].UnitKind, bundle1.Units[0].UnitKey)
	}
	wantDeltaKey := c1[:7] + ".." + c2[:7]
	if bundle1.Units[1].UnitKind != "delta" || bundle1.Units[1].UnitKey != wantDeltaKey {
		t.Fatalf("second unit must be delta/%s, got %s/%s", wantDeltaKey, bundle1.Units[1].UnitKind, bundle1.Units[1].UnitKey)
	}

	var compKeys []string
	for i, u := range bundle1.Units {
		if u.SchemaVersion != ProjectionUnitSchemaVersion {
			t.Fatalf("unit[%d] schema_version=%q", i, u.SchemaVersion)
		}
		if u.CommitSHA != bundle1.CommitSHA || !hex40.MatchString(u.CommitSHA) {
			t.Fatalf("unit[%d] commit_sha=%q mismatch", i, u.CommitSHA)
		}
		if u.TreeSHA != bundle1.TreeSHA || !hex40.MatchString(u.TreeSHA) {
			t.Fatalf("unit[%d] tree_sha=%q mismatch", i, u.TreeSHA)
		}
		if u.PredecessorSHA == nil || *u.PredecessorSHA != c1 {
			t.Fatalf("unit[%d] predecessor_sha=%v, want %q", i, u.PredecessorSHA, c1)
		}
		if !sha256Re.MatchString(u.ContentDigest) {
			t.Fatalf("unit[%d] invalid content_digest %q", i, u.ContentDigest)
		}
		if len(u.Payload) == 0 || len(u.Payload) > MaxProjectionUnitBytes {
			t.Fatalf("unit[%d] payload bytes=%d out of bounds (1..%d)", i, len(u.Payload), MaxProjectionUnitBytes)
		}
		sum := sha256.Sum256(u.Payload)
		wantDigest := "sha256:" + hex.EncodeToString(sum[:])
		if u.ContentDigest != wantDigest {
			t.Fatalf("unit[%d] content_digest=%q, want %q", i, u.ContentDigest, wantDigest)
		}
		if u.Completeness.Status != "complete" || u.Completeness.PartialCoverage {
			t.Fatalf("unit[%d] unexpected completeness: %+v", i, u.Completeness)
		}
		if strings.Contains(string(u.Payload), "SECRET_RAW_SOURCE_BLOB_MARKER_DO_NOT_EMIT") {
			t.Fatalf("unit[%d] leaked raw source code into payload!", i)
		}
		var payloadObj map[string]any
		if err := json.Unmarshal(u.Payload, &payloadObj); err != nil {
			t.Fatalf("unit[%d] invalid payload JSON: %v", i, err)
		}
		ro, _ := payloadObj["read_only"].(bool)
		if !ro {
			t.Fatalf("unit[%d] payload read_only must be true", i)
		}
		if u.UnitKind == "component" {
			compKeys = append(compKeys, u.UnitKey)
		}
	}

	if !sort.StringsAreSorted(compKeys) {
		t.Fatalf("component unit keys must be sorted deterministically, got %v", compKeys)
	}
	wantComps := map[string]bool{"cmd/app": false, "internal/api": false, "internal/core": false, "repo/root": false}
	for _, k := range compKeys {
		wantComps[k] = true
	}
	for k, seen := range wantComps {
		if !seen {
			t.Fatalf("expected active component %q in exported units (got %v)", k, compKeys)
		}
	}

	eng2 := NewEngine()
	bundle2, err := eng2.ExportProjectionBundle(context.Background(), ExportProjectionOptions{
		RepoRoot: dir,
	})
	if err != nil {
		t.Fatalf("second ExportProjectionBundle failed: %v", err)
	}
	b1, err := MarshalProjectionBundle(bundle1)
	if err != nil {
		t.Fatalf("MarshalProjectionBundle(1): %v", err)
	}
	b2, err := MarshalProjectionBundle(bundle2)
	if err != nil {
		t.Fatalf("MarshalProjectionBundle(2): %v", err)
	}
	if !bytes.Equal(b1, b2) {
		t.Fatalf("expected byte-for-byte deterministic projection bundle output across runs")
	}

	if st := gitStatusPorcelain(t, dir); st != "" {
		t.Fatalf("expected clean git working tree after export, got:\n%s", st)
	}
}

func TestExportProjectionBundleRootCommitOmitsDelta(t *testing.T) {
	dir, c1, _ := initTempGitRepoForExport(t)

	eng := NewEngine()
	bundle, err := eng.ExportProjectionBundle(context.Background(), ExportProjectionOptions{
		RepoRoot: dir,
		Rev:      c1,
	})
	if err != nil {
		t.Fatalf("ExportProjectionBundle(rev=c1) failed: %v", err)
	}
	if bundle.CommitSHA != c1 {
		t.Fatalf("commit_sha=%q, want %q", bundle.CommitSHA, c1)
	}
	if bundle.PredecessorSHA != nil {
		t.Fatalf("expected nil predecessor_sha for root commit, got %q", *bundle.PredecessorSHA)
	}
	if bundle.Units[0].UnitKind != "overview" {
		t.Fatalf("first unit must be overview, got %q", bundle.Units[0].UnitKind)
	}
	for _, u := range bundle.Units {
		if u.UnitKind == "delta" {
			t.Fatalf("did not expect delta unit for root commit with no parent")
		}
		if u.UnitKey == "internal/api" {
			t.Fatalf("component internal/api did not exist at commit1 and must not be emitted")
		}
	}

	raw, err := MarshalProjectionBundle(bundle)
	if err != nil {
		t.Fatalf("MarshalProjectionBundle: %v", err)
	}
	if !strings.Contains(string(raw), `"predecessor_sha":null`) {
		t.Fatalf("expected explicit JSON null predecessor_sha in output")
	}
}

func TestExportProjectionBundleRenamesRemovalsMergesAndInvalidRev(t *testing.T) {
	dir, _, c2 := initTempGitRepoForExport(t)
	runGit := func(args ...string) string {
		t.Helper()
		cmd := exec.Command("git", append([]string{"-C", dir}, args...)...)
		cmd.Env = append(os.Environ(),
			"GIT_AUTHOR_NAME=Darkmatter Test",
			"GIT_AUTHOR_EMAIL=test@example.invalid",
			"GIT_COMMITTER_NAME=Darkmatter Test",
			"GIT_COMMITTER_EMAIL=test@example.invalid",
			"GIT_AUTHOR_DATE=2026-12-02T10:00:00Z",
			"GIT_COMMITTER_DATE=2026-12-02T10:00:00Z",
		)
		out, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("git %v failed: %v\n%s", args, err, string(out))
		}
		return strings.TrimSpace(string(out))
	}

	if err := os.MkdirAll(filepath.Join(dir, "internal", "service"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Rename(filepath.Join(dir, "internal", "api", "api.go"), filepath.Join(dir, "internal", "service", "api.go")); err != nil {
		t.Fatal(err)
	}
	_ = os.Remove(filepath.Join(dir, "internal", "api"))
	runGit("add", "-A")
	runGit("commit", "-m", "refactor: rename internal/api to internal/service")
	c3 := runGit("rev-parse", "HEAD")

	runGit("checkout", "-b", "feat-merge-test")
	writeFixtureFile(t, filepath.Join(dir, "internal", "service", "extra.go"), "package service\nfunc Extra() int { return 7 }\n")
	runGit("add", "-A")
	runGit("commit", "-m", "feat: add extra service helper")
	runGit("checkout", "main")
	runGit("merge", "--no-ff", "feat-merge-test", "-m", "Merge pull request #99 from feat-merge-test")
	c4 := runGit("rev-parse", "HEAD")

	eng := NewEngine()
	bundle3, err := eng.ExportProjectionBundle(context.Background(), ExportProjectionOptions{
		RepoRoot: dir,
		Rev:      c3,
	})
	if err != nil {
		t.Fatalf("ExportProjectionBundle(c3) failed: %v", err)
	}
	if bundle3.PredecessorSHA == nil || *bundle3.PredecessorSHA != c2 {
		t.Fatalf("c3 predecessor=%v, want %s", bundle3.PredecessorSHA, c2)
	}
	hasService := false
	for _, u := range bundle3.Units {
		if u.UnitKind == "component" && u.UnitKey == "internal/api" {
			t.Fatalf("removed component internal/api must not be emitted at c3")
		}
		if u.UnitKind == "component" && u.UnitKey == "internal/service" {
			hasService = true
		}
	}
	if !hasService {
		t.Fatalf("expected renamed component internal/service at c3")
	}

	bundle4, err := eng.ExportProjectionBundle(context.Background(), ExportProjectionOptions{
		RepoRoot: dir,
		Rev:      c4,
	})
	if err != nil {
		t.Fatalf("ExportProjectionBundle(c4 merge) failed: %v", err)
	}
	if bundle4.PredecessorSHA == nil || *bundle4.PredecessorSHA != c3 {
		t.Fatalf("merge commit c4 first-parent predecessor=%v, want %s", bundle4.PredecessorSHA, c3)
	}

	b4a, err := MarshalProjectionBundle(bundle4)
	if err != nil {
		t.Fatal(err)
	}
	bundle4Repeat, err := NewEngine().ExportProjectionBundle(context.Background(), ExportProjectionOptions{
		RepoRoot: dir,
		Rev:      c4,
	})
	if err != nil {
		t.Fatal(err)
	}
	b4b, err := MarshalProjectionBundle(bundle4Repeat)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(b4a, b4b) {
		t.Fatalf("single-pass ExportProjectionBundle not deterministic across fresh Engine instances")
	}

	if _, err := eng.ExportProjectionBundle(context.Background(), ExportProjectionOptions{
		RepoRoot: dir,
		Rev:      "deadbeefdeadbeefdeadbeefdeadbeefdeadbeef",
	}); err == nil {
		t.Fatalf("expected error for missing commit SHA")
	}
}

func TestExportProjectionBundleSquashAndRebasePreservePriorObservations(t *testing.T) {
	dir, _, c2 := initTempGitRepoForExport(t)
	runGit := func(args ...string) string {
		t.Helper()
		cmd := exec.Command("git", append([]string{"-C", dir}, args...)...)
		cmd.Env = append(os.Environ(),
			"GIT_AUTHOR_NAME=Darkmatter Test",
			"GIT_AUTHOR_EMAIL=test@example.invalid",
			"GIT_COMMITTER_NAME=Darkmatter Test",
			"GIT_COMMITTER_EMAIL=test@example.invalid",
			"GIT_AUTHOR_DATE=2026-12-03T10:00:00Z",
			"GIT_COMMITTER_DATE=2026-12-03T10:00:00Z",
		)
		out, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("git %v failed: %v\n%s", args, err, string(out))
		}
		return strings.TrimSpace(string(out))
	}

	eng := NewEngine()
	priorBundle, err := eng.ExportProjectionBundle(context.Background(), ExportProjectionOptions{
		RepoRoot: dir,
		Rev:      c2,
	})
	if err != nil {
		t.Fatalf("prior ExportProjectionBundle(c2): %v", err)
	}
	priorBytes, err := MarshalProjectionBundle(priorBundle)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := ValidateProjectionBundle(priorBytes); err != nil {
		t.Fatalf("ValidateProjectionBundle(c2) failed: %v", err)
	}

	runGit("checkout", "-b", "feat-squash")
	writeFixtureFile(t, filepath.Join(dir, "internal/worker/worker.go"), "package worker\nfunc Run() int { return 1 }\n")
	runGit("add", ".")
	runGit("commit", "-m", "wip: add worker step 1")
	writeFixtureFile(t, filepath.Join(dir, "internal/worker/worker.go"), "package worker\nfunc Run() int { return 2 }\n")
	runGit("add", ".")
	runGit("commit", "-m", "wip: refine worker step 2")
	runGit("checkout", "main")
	runGit("merge", "--squash", "feat-squash")
	runGit("commit", "-m", "feat: add worker (squash #101)")
	cSquash := runGit("rev-parse", "HEAD")

	squashBundle, err := eng.ExportProjectionBundle(context.Background(), ExportProjectionOptions{
		RepoRoot: dir,
		Rev:      cSquash,
	})
	if err != nil {
		t.Fatalf("ExportProjectionBundle(squash): %v", err)
	}
	if squashBundle.PredecessorSHA == nil || *squashBundle.PredecessorSHA != c2 {
		t.Fatalf("squash predecessor=%v, want %s", squashBundle.PredecessorSHA, c2)
	}
	squashBytes, err := MarshalProjectionBundle(squashBundle)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := ValidateProjectionBundle(squashBytes); err != nil {
		t.Fatalf("ValidateProjectionBundle(squash) failed: %v", err)
	}

	runGit("checkout", "-b", "rebased-tip", cSquash)
	runGit("commit", "--amend", "--no-edit", "--date=2026-12-04T10:00:00Z")
	cRebased := runGit("rev-parse", "HEAD")
	if cRebased == cSquash {
		t.Fatalf("expected amended/rebased commit SHA to differ from %s", cSquash)
	}
	rebasedBundle, err := eng.ExportProjectionBundle(context.Background(), ExportProjectionOptions{
		RepoRoot: dir,
		Rev:      cRebased,
	})
	if err != nil {
		t.Fatalf("ExportProjectionBundle(rebased): %v", err)
	}
	if rebasedBundle.TreeSHA != squashBundle.TreeSHA {
		t.Fatalf("rebased tree_sha=%s, want identical tree_sha=%s", rebasedBundle.TreeSHA, squashBundle.TreeSHA)
	}
	if rebasedBundle.CommitSHA != cRebased {
		t.Fatalf("rebased commit_sha=%s, want %s", rebasedBundle.CommitSHA, cRebased)
	}
	rebasedBytes, err := MarshalProjectionBundle(rebasedBundle)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := ValidateProjectionBundle(rebasedBytes); err != nil {
		t.Fatalf("ValidateProjectionBundle(rebased) failed: %v", err)
	}

	priorAgain, err := NewEngine().ExportProjectionBundle(context.Background(), ExportProjectionOptions{
		RepoRoot: dir,
		Rev:      c2,
	})
	if err != nil {
		t.Fatalf("prior ExportProjectionBundle(c2) repeat: %v", err)
	}
	priorAgainBytes, err := MarshalProjectionBundle(priorAgain)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(priorBytes, priorAgainBytes) {
		for i := range priorBundle.Units {
			if i >= len(priorAgain.Units) {
				t.Fatalf("unit count changed: %d vs %d", len(priorBundle.Units), len(priorAgain.Units))
			}
			if !bytes.Equal(priorBundle.Units[i].Payload, priorAgain.Units[i].Payload) {
				t.Fatalf("unit[%d] (%s/%s) changed:\nBEFORE: %s\nAFTER:  %s", i, priorBundle.Units[i].UnitKind, priorBundle.Units[i].UnitKey, string(priorBundle.Units[i].Payload), string(priorAgain.Units[i].Payload))
			}
		}
		t.Fatalf("prior commit observation changed after squash/rebase; old valid observations must remain immutable")
	}
}

func TestExportProjectionBundleShallowCloneAndTruncatedWindowReportPartialHonesty(t *testing.T) {
	dir, _, c2 := initTempGitRepoForExport(t)

	shallowDir := filepath.Join(t.TempDir(), "shallow-repo")
	cloneCmd := exec.Command("git", "clone", "--depth=1", "file://"+dir, shallowDir)
	if out, err := cloneCmd.CombinedOutput(); err != nil {
		t.Fatalf("git clone --depth=1 failed: %v\n%s", err, string(out))
	}

	eng := NewEngine()
	shallowBundle, err := eng.ExportProjectionBundle(context.Background(), ExportProjectionOptions{
		RepoRoot: shallowDir,
		Rev:      c2,
	})
	if err != nil {
		t.Fatalf("ExportProjectionBundle(shallow) failed: %v", err)
	}
	if shallowBundle.CommitSHA != c2 {
		t.Fatalf("shallow commit_sha=%s, want %s", shallowBundle.CommitSHA, c2)
	}
	for i, u := range shallowBundle.Units {
		if u.UnitKind == "delta" {
			t.Fatalf("shallow depth=1 clone must not synthesize fake delta unit")
		}
		if u.Completeness.Status != "partial" || !u.Completeness.PartialCoverage {
			t.Fatalf("shallow unit[%d] completeness=%+v, want partial/true", i, u.Completeness)
		}
	}
	shallowRaw, err := MarshalProjectionBundle(shallowBundle)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := ValidateProjectionBundle(shallowRaw); err != nil {
		t.Fatalf("ValidateProjectionBundle(shallow) failed: %v", err)
	}
	if st := gitStatusPorcelain(t, shallowDir); st != "" {
		t.Fatalf("shallow repo mutated during read-only export:\n%s", st)
	}

	truncBundle, err := NewEngine().ExportProjectionBundle(context.Background(), ExportProjectionOptions{
		RepoRoot: dir,
		Rev:      c2,
		Limit:    1,
	})
	if err != nil {
		t.Fatalf("ExportProjectionBundle(Limit=1) failed: %v", err)
	}
	for i, u := range truncBundle.Units {
		if u.Completeness.Status != "partial" || !u.Completeness.PartialCoverage {
			t.Fatalf("truncated window unit[%d] completeness=%+v, want partial/true", i, u.Completeness)
		}
	}
}

func TestValidateProjectionBundleRejectsUnsupportedSchemasAndTampering(t *testing.T) {
	dir, _, _ := initTempGitRepoForExport(t)
	bundle, err := NewEngine().ExportProjectionBundle(context.Background(), ExportProjectionOptions{
		RepoRoot: dir,
	})
	if err != nil {
		t.Fatalf("ExportProjectionBundle: %v", err)
	}
	validBytes, err := MarshalProjectionBundle(bundle)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := ValidateProjectionBundle(validBytes); err != nil {
		t.Fatalf("expected valid bundle to pass ValidateProjectionBundle: %v", err)
	}

	badBundleSchema := bundle
	badBundleSchema.SchemaVersion = "darkmatter.structural_projection.bundle.v2"
	raw, _ := MarshalProjectionBundle(badBundleSchema)
	if _, err := ValidateProjectionBundle(raw); err == nil || !strings.Contains(err.Error(), "unsupported projection bundle schema_version") {
		t.Fatalf("expected unsupported bundle schema rejection, got err=%v", err)
	}

	badUnitSchema := bundle
	badUnitSchema.Units = append([]ProjectionBundleUnitV1(nil), bundle.Units...)
	badUnitSchema.Units[0].SchemaVersion = "darkmatter.structural_projection.v2"
	raw, _ = MarshalProjectionBundle(badUnitSchema)
	if _, err := ValidateProjectionBundle(raw); err == nil || !strings.Contains(err.Error(), "unsupported schema_version") {
		t.Fatalf("expected unsupported unit schema rejection, got err=%v", err)
	}

	badDigest := bundle
	badDigest.Units = append([]ProjectionBundleUnitV1(nil), bundle.Units...)
	badDigest.Units[0].ContentDigest = "sha256:0000000000000000000000000000000000000000000000000000000000000000"
	raw, _ = MarshalProjectionBundle(badDigest)
	if _, err := ValidateProjectionBundle(raw); err == nil || !strings.Contains(err.Error(), "mismatches payload sha256") {
		t.Fatalf("expected digest mismatch rejection, got err=%v", err)
	}

	mixedGen := bundle
	mixedGen.Units = append([]ProjectionBundleUnitV1(nil), bundle.Units...)
	mixedGen.Units[1].CommitSHA = "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"
	raw, _ = MarshalProjectionBundle(mixedGen)
	if _, err := ValidateProjectionBundle(raw); err == nil || !strings.Contains(err.Error(), "mixed revision generation") {
		t.Fatalf("expected mixed revision generation rejection, got err=%v", err)
	}

	noOverview := bundle
	noOverview.Units = append([]ProjectionBundleUnitV1(nil), bundle.Units[1:]...)
	raw, _ = MarshalProjectionBundle(noOverview)
	if _, err := ValidateProjectionBundle(raw); err == nil || !strings.Contains(err.Error(), "first projection unit must be overview") {
		t.Fatalf("expected missing overview rejection, got err=%v", err)
	}

	leaked := bundle
	leaked.Units = append([]ProjectionBundleUnitV1(nil), bundle.Units...)
	var obj map[string]any
	if err := json.Unmarshal(leaked.Units[0].Payload, &obj); err != nil {
		t.Fatal(err)
	}
	obj["raw_source"] = "package secret"
	leakedPayload, _ := canonicalCompactJSON(obj)
	sum := sha256.Sum256(leakedPayload)
	leaked.Units[0].Payload = json.RawMessage(leakedPayload)
	leaked.Units[0].ContentDigest = "sha256:" + hex.EncodeToString(sum[:])
	raw, _ = MarshalProjectionBundle(leaked)
	if _, err := ValidateProjectionBundle(raw); err == nil || !strings.Contains(err.Error(), "forbidden source/secret key") {
		t.Fatalf("expected forbidden raw_source key rejection, got err=%v", err)
	}
}

func runProjectionGit(t *testing.T, dir string, args ...string) string {
	t.Helper()
	cmd := exec.Command("git", append([]string{"-C", dir}, args...)...)
	cmd.Env = append(os.Environ(),
		"GIT_AUTHOR_NAME=Darkmatter Test",
		"GIT_AUTHOR_EMAIL=test@example.invalid",
		"GIT_COMMITTER_NAME=Darkmatter Test",
		"GIT_COMMITTER_EMAIL=test@example.invalid",
		"GIT_AUTHOR_DATE=2026-12-01T10:00:00Z",
		"GIT_COMMITTER_DATE=2026-12-01T10:00:00Z",
	)
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("git %v failed: %v\n%s", args, err, string(out))
	}
	return strings.TrimSpace(string(out))
}

func TestOverviewDependencyCoverageBindsSelectedGitTree(t *testing.T) {
	dir, first, second := initTempGitRepoForExport(t)
	writeFixtureFile(t, filepath.Join(dir, "cmd/app/main.go"), "package main\n\nfunc main() {}\n")
	writeFixtureFile(t, filepath.Join(dir, "internal/api/api.go"), "package api\n\nfunc Route() {}\n")
	runProjectionGit(t, dir, "add", ".")
	runProjectionGit(t, dir, "commit", "-m", "Remove cross-component imports")
	third := runProjectionGit(t, dir, "rev-parse", "HEAD")

	var imports strings.Builder
	imports.WriteString("package main\n\nimport (\n")
	for i := 0; i < 80; i++ {
		fmt.Fprintf(&imports, "\t_ %q\n", fmt.Sprintf("example.net/dependency%d", i))
	}
	imports.WriteString("\t_ \"example.com/sample/internal/core\"\n)\n\nfunc main() {}\n")
	writeFixtureFile(t, filepath.Join(dir, "cmd/app/main.go"), imports.String())
	runProjectionGit(t, dir, "add", ".")
	runProjectionGit(t, dir, "commit", "-m", "Place a local import beyond the static match limit")
	fourth := runProjectionGit(t, dir, "rev-parse", "HEAD")

	eng := NewEngine()
	for _, tc := range []struct {
		rev, status string
		count       int
	}{
		{first, "recorded", 1},
		{second, "recorded", 2},
		{third, "none_recorded", 0},
		{fourth, "partial", 0},
	} {
		t.Run(tc.rev, func(t *testing.T) {
			bundle, err := eng.ExportProjectionBundle(context.Background(), ExportProjectionOptions{
				RepoRoot: dir,
				Rev:      tc.rev,
			})
			if err != nil {
				t.Fatal(err)
			}
			unit := bundle.Units[0]
			var overview OverviewProjectionV1
			if err := json.Unmarshal(unit.Payload, &overview); err != nil {
				t.Fatal(err)
			}
			tree := runProjectionGit(t, dir, "rev-parse", tc.rev+"^{tree}")
			want := ProjectionDependencyCoverage{
				SchemaVersion:     "darkmatter.dependency_coverage.v1",
				CommitSHA:         tc.rev,
				TreeSHA:           tree,
				Status:            tc.status,
				RecordedEdgeCount: tc.count,
				EmittedEdgeCount:  tc.count,
			}
			if coverage := overview.DependencyCoverage; coverage == nil || *coverage != want {
				t.Fatalf("dependency coverage = %+v, want %+v", coverage, want)
			}
			if unit.CommitSHA != tc.rev || unit.TreeSHA != tree || projectionDependencyCount(overview.Edges) != tc.count {
				t.Fatalf("overview coverage diverges from selected unit or emitted edges")
			}
		})
	}
}

func TestOverviewDependencyCoverageDisclosesByteTrimming(t *testing.T) {
	var proj OverviewProjectionV1
	for i := 0; i < 80; i++ {
		proj.Components = append(proj.Components, ProjectionComponent{ID: fmt.Sprintf("internal/component_%d", i), FileCount: 1})
	}
	for _, from := range proj.Components {
		for _, to := range proj.Components {
			if to.ID != from.ID {
				proj.Edges = append(proj.Edges, ProjectionEdge{
					From: from.ID, To: to.ID, Kind: "import", Recorded: true, EvidenceCount: 1,
				})
			}
		}
	}
	initialCount := len(proj.Edges)
	mf := ManifoldResponse{
		SelectedRev: strings.Repeat("a", 40),
		Extraction:  &ExtractionCoverage{SupportedLanguages: []string{"go"}},
		RelationshipExtraction: &RelationshipExtraction{
			Available: true, EligibleFiles: 80, SelectedFiles: 80, ExaminedFiles: 80, RecordedEdges: initialCount,
		},
	}
	proj.DependencyCoverage = overviewDependencyCoverage(mf, &proj, strings.Repeat("b", 40))
	if proj.DependencyCoverage.Status != "recorded" {
		t.Fatalf("untrimmed coverage = %+v, want recorded", proj.DependencyCoverage)
	}
	raw, err := boundOverviewRecords(&proj)
	if err != nil {
		t.Fatal(err)
	}
	var decoded OverviewProjectionV1
	if err := json.Unmarshal(raw, &decoded); err != nil {
		t.Fatal(err)
	}
	emitted := projectionDependencyCount(decoded.Edges)
	coverage := decoded.DependencyCoverage
	if len(raw) > MaxProjectionUnitBytes || coverage == nil || coverage.Status != "partial" ||
		coverage.RecordedEdgeCount != initialCount || coverage.EmittedEdgeCount != emitted || emitted <= 0 || emitted >= initialCount {
		t.Fatalf("bounded overview = %d bytes with %d edges and coverage %+v", len(raw), emitted, coverage)
	}
}

func TestOverviewDependencyCoverageRequiresExaminedCode(t *testing.T) {
	for _, tc := range []struct {
		name, language, want         string
		eligible, selected, examined int
		oversize                     int
		available                    bool
	}{
		{"bounded input", "go", "partial", 321, 320, 320, 0, true},
		{"missing blob", "go", "partial", 10, 10, 9, 0, true},
		{"oversize blob", "go", "partial", 10, 10, 10, 1, true},
		{"specs only", "specs", "unsupported", 1, 1, 1, 0, true},
		{"unavailable blob batch", "go", "unavailable", 1, 1, 0, 0, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			mf := ManifoldResponse{
				SelectedRev: strings.Repeat("a", 40),
				Extraction:  &ExtractionCoverage{SupportedLanguages: []string{tc.language}},
				RelationshipExtraction: &RelationshipExtraction{
					Available: tc.available, EligibleFiles: tc.eligible, SelectedFiles: tc.selected,
					ExaminedFiles: tc.examined, OversizeFiles: tc.oversize,
				},
			}
			coverage := overviewDependencyCoverage(mf, &OverviewProjectionV1{}, strings.Repeat("b", 40))
			if coverage.Status != tc.want {
				t.Fatalf("dependency coverage = %+v, want status %q", coverage, tc.want)
			}
		})
	}
}
