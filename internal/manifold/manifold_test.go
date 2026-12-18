package manifold

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestCommittedGovernanceSummariesKeepReportsSeparateFromProof(t *testing.T) {
	sha := strings.Repeat("a", 40)
	for _, raw := range []string{
		`{"sections":{"plan":{"intent":"Test reported outcomes"},"trajectory":{"checks":[{"status":"passed"}]}}}`,
		`{"sections":{"plan":{"intent":"Test reported outcomes"}},"claims":{"claim-1":{"status":"verified"}}}`,
		`{"sections":{"plan":{"intent":"Test reported outcomes"},"trajectory":{"checks":[{"status":"unverified"}]}}}`,
	} {
		summary := parseGovernanceJSON([]byte(raw), sha)
		if summary == nil || summary.ProofStatus != "unverified" || summary.SourceCommit != sha {
			t.Fatalf("committed report was promoted to proof or lost its source: %+v", summary)
		}
	}
	mixed := parseGovernanceJSON([]byte(`{"sections":{"trajectory":{"checks":[{"status":"passed"},{"status":"failed"},{"status":"unverified"}]}},"claims":{"yes":{"status":"verified"},"no":{"status":"rejected"},"unset":{"status":"pending"}}}`), sha)
	want := RecordedResultCounts{Total: 3, Passed: 1, Failed: 1, Other: 1}
	if mixed == nil || mixed.RecordedChecks == nil || *mixed.RecordedChecks != want || mixed.RecordedClaims == nil || *mixed.RecordedClaims != want {
		t.Fatalf("reported outcomes did not preserve all entries: %+v", mixed)
	}
	projection := toProjRev(RevisionNode{GovernanceSummary: mixed})
	if projection.ProofStatus != "unverified" || projection.RecordedChecks != mixed.RecordedChecks || projection.RecordedClaims != mixed.RecordedClaims {
		t.Fatalf("compact projection lost the record boundary: %+v", projection)
	}
}

func runGitTest(t *testing.T, dir string, args ...string) string {
	t.Helper()
	cmd := exec.Command("git", append([]string{"-C", dir}, args...)...)
	cmd.Env = append(cmd.Environ(),
		"GIT_AUTHOR_NAME=Darkmatter Test",
		"GIT_AUTHOR_EMAIL=test@decapodlabs.local",
		"GIT_COMMITTER_NAME=Darkmatter Test",
		"GIT_COMMITTER_EMAIL=test@decapodlabs.local",
	)
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("git %s failed: %v\n%s", strings.Join(args, " "), err, string(out))
	}
	return strings.TrimSpace(string(out))
}

func writeTestFile(t *testing.T, root, rel, content string) {
	t.Helper()
	full := filepath.Join(root, rel)
	if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(full, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestGitObservationUsesOnlyTheSelectedCheckout(t *testing.T) {
	repo := t.TempDir()
	runGitTest(t, repo, "init", "-b", "main")
	runGitTest(t, repo, "-c", "commit.gpgSign=false", "commit", "--allow-empty", "-m", "Observed fixture")
	head := runGitTest(t, repo, "rev-parse", "HEAD")
	child := filepath.Join(repo, "non-checkout")
	if err := os.Mkdir(child, 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("GIT_DIR", filepath.Join(t.TempDir(), "unavailable"))
	t.Setenv("GIT_WORK_TREE", child)
	ctx := context.Background()
	runner := newGitRunner(repo)
	actual, err := runner.run(ctx, "rev-parse", "HEAD")
	if err != nil || strings.TrimSpace(string(actual)) != head {
		t.Fatalf("read did not retain repository scope: %q (%v)", actual, err)
	}
	objects, err := runner.batchReadObjects(ctx, []string{head})
	if err != nil || !strings.Contains(string(objects[head]), "Observed fixture") {
		t.Fatalf("batch object read escaped repository scope: %v", err)
	}
	if _, err := newGitRunner(child).run(ctx, "rev-parse", "HEAD"); err == nil {
		t.Fatal("a directory without Git metadata inherited its parent's history")
	}
}

func TestGitObservationChecksLinkedCheckoutScope(t *testing.T) {
	root := t.TempDir()
	repo := filepath.Join(root, "main")
	linked := filepath.Join(root, "linked")
	runGitTest(t, root, "init", "-b", "main", repo)
	runGitTest(t, repo, "-c", "commit.gpgSign=false", "commit", "--allow-empty", "-m", "Linked fixture")
	head := runGitTest(t, repo, "rev-parse", "HEAD")
	runGitTest(t, repo, "worktree", "add", "--detach", linked, "HEAD")
	ctx := context.Background()
	actual, err := newGitRunner(linked).run(ctx, "rev-parse", "HEAD")
	if err != nil || strings.TrimSpace(string(actual)) != head {
		t.Fatalf("linked checkout observation lost its HEAD: %q (%v)", actual, err)
	}

	outside := t.TempDir()
	foreign := filepath.Join(outside, ".git")
	runGitTest(t, outside, "init", "-b", "main")
	unbound := filepath.Join(root, "unbound")
	writeTestFile(t, unbound, ".git", "gitdir: "+foreign+"\n")
	if _, err := newGitRunner(unbound).run(ctx, "rev-parse", "HEAD"); err == nil || !strings.Contains(err.Error(), "metadata is unavailable") {
		t.Fatalf("unbound external Git metadata was admitted: %v", err)
	}

	writeTestFile(t, repo, ".git/objects/info/alternates", filepath.Join(foreign, "objects")+"\n")
	if _, err := newGitRunner(repo).run(ctx, "rev-parse", "HEAD"); err == nil || !strings.Contains(err.Error(), "alternates are unavailable") {
		t.Fatalf("separate object storage was admitted: %v", err)
	}
}

func TestRelationshipExtractionCoverageFollowsAcceptedRevision(t *testing.T) {
	dir := t.TempDir()
	runGitTest(t, dir, "init", "-b", "main")
	writeTestFile(t, dir, "README.md", "# Sparse revision\n")
	runGitTest(t, dir, "add", "-A")
	runGitTest(t, dir, "commit", "-m", "docs: add overview")
	sparseRevision := runGitTest(t, dir, "rev-parse", "HEAD")

	writeTestFile(t, dir, "go.mod", "module example.com/coverage\n")
	writeTestFile(t, dir, "internal/api/handler.go", "package api\nimport \"example.com/coverage/internal/storage\"\n")
	writeTestFile(t, dir, "internal/storage/store.go", "package storage\n")
	writeTestFile(t, dir, "internal/zzlarge/large.go", strings.Repeat(" ", 256*1024+1))
	for i := range 322 {
		writeTestFile(t, dir, fmt.Sprintf("internal/zzfixtures/file%03d.go", i), "package fixtures\n")
	}
	runGitTest(t, dir, "add", "-A")
	runGitTest(t, dir, "commit", "-m", "feat: add bounded static relationship fixture")

	engine := NewEngine()
	ctx := context.Background()
	for _, test := range []struct {
		name string
		rev  string
		want RelationshipExtraction
	}{
		{"sparse", sparseRevision, RelationshipExtraction{Available: true, ExcludedFiles: 1}},
		{"capped", "", RelationshipExtraction{Available: true, EligibleFiles: 325, SelectedFiles: 320, ExaminedFiles: 320, OversizeFiles: 1, ExcludedFiles: 1, RecordedEdges: 1}},
	} {
		t.Run(test.name, func(t *testing.T) {
			result, err := engine.BuildManifold(ctx, ManifoldOptions{RepoRoot: dir, Rev: test.rev})
			if err != nil {
				t.Fatal(err)
			}
			if result.RelationshipExtraction == nil || *result.RelationshipExtraction != test.want {
				t.Fatalf("coverage = %+v, want %+v", result.RelationshipExtraction, test.want)
			}
			if len(result.Edges) != test.want.RecordedEdges {
				t.Fatalf("recorded edges = %+v", result.Edges)
			}
			if test.want.RecordedEdges > 0 {
				edge := result.Edges[0]
				if edge.From != "internal/api" || edge.To != "internal/storage" || !edge.Recorded || len(edge.EvidenceSample) == 0 {
					t.Fatalf("expected cited API-to-storage relationship, got %+v", edge)
				}
			}
		})
	}

	overview, size, err := engine.buildOverviewProjection(ctx, ProjectionOptions{RepoRoot: dir, Unit: "overview"})
	if err != nil {
		t.Fatal(err)
	}
	if overview.RelationshipExtraction == nil || overview.RelationshipExtraction.ExaminedFiles != 320 ||
		overview.RelationshipExtraction.RecordedEdges != len(overview.Edges) || size > MaxProjectionUnitBytes {
		t.Fatalf("unexpected overview coverage %+v (%d bytes)", overview.RelationshipExtraction, size)
	}
	payload, err := json.Marshal(overview)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(payload), "handler.go") || strings.Contains(string(payload), "evidence_sample") {
		t.Fatal("source-free overview contains local relationship citations")
	}
}

func TestNegativeControlTemporalProximityAndUnwitnessedDependentTouch(t *testing.T) {
	dir := t.TempDir()
	runGitTest(t, dir, "init", "-b", "main")

	writeTestFile(t, dir, "go.mod", "module example.com/testrepo\n\ngo 1.24\n")
	writeTestFile(t, dir, "internal/storage/store.go", "package storage\n\n// SECRET_SOURCE_BODY_SENTINEL\nfunc OpenStore() error { return nil }\n")
	writeTestFile(t, dir, "internal/api/handler.go", "package api\n\nimport \"example.com/testrepo/internal/storage\"\n\nfunc Handle() error { return storage.OpenStore() }\n")
	writeTestFile(t, dir, "internal/unrelated/helper.go", "package unrelated\n\nfunc Ping() string { return \"pong\" }\n")
	writeTestFile(t, dir, ".decapod/managed/specs/INTERFACES.md", "# Interfaces\nStorage contract lives in `internal/storage/store.go`.\n")
	runGitTest(t, dir, "add", "-A")
	runGitTest(t, dir, "commit", "-m", "chore: initial baseline")

	writeTestFile(t, dir, "internal/storage/store.go", "package storage\n\n// SECRET_SOURCE_BODY_SENTINEL\nfunc OpenStore() error { return nil }\nfunc VerifyShardLease(id string) bool { return id != \"\" }\n")
	writeTestFile(t, dir, ".decapod/governance.json", `{
		"schema_version": "1",
		"intents": {
			"intent:101": {
				"raw_intent": "Add shard lease verification contract",
				"refined_intent": "Introduce VerifyShardLease in internal/storage",
				"boundaries": ["internal/storage contract only"],
				"assumptions": ["callers opt into lease checks"]
			}
		},
		"claims": {
			"claim-shard-lease": {"statement": "VerifyShardLease enforces non-empty id", "status": "verified"}
		}
	}`)
	runGitTest(t, dir, "add", "-A")
	runGitTest(t, dir, "commit", "-m", "feat(storage): introduce VerifyShardLease contract (#101)")
	epicenterSHA := runGitTest(t, dir, "rev-parse", "HEAD")

	writeTestFile(t, dir, "internal/unrelated/helper.go", "package unrelated\n\nfunc Ping() string { return \"pong-v2\" }\n")
	runGitTest(t, dir, "add", "-A")
	runGitTest(t, dir, "commit", "-m", "chore(unrelated): tweak ping response")
	unrelatedSHA := runGitTest(t, dir, "rev-parse", "HEAD")

	writeTestFile(t, dir, "internal/api/handler.go", "package api\n\nimport \"example.com/testrepo/internal/storage\"\n\nfunc Handle() error { return storage.OpenStore() }\nfunc Healthz() string { return \"ok\" }\n")
	runGitTest(t, dir, "add", "-A")
	runGitTest(t, dir, "commit", "-m", "chore(api): add standalone healthz for claim-shard-lease-followup")
	unwitnessedDepSHA := runGitTest(t, dir, "rev-parse", "HEAD")

	writeTestFile(t, dir, "internal/api/handler.go", "package api\n\nimport \"example.com/testrepo/internal/storage\"\n\nfunc Handle() error {\n\tif !storage.VerifyShardLease(\"s1\") { return nil }\n\treturn storage.OpenStore()\n}\nfunc Healthz() string { return \"ok\" }\n")
	runGitTest(t, dir, "add", "-A")
	runGitTest(t, dir, "commit", "-m", "feat(api): enforce shard lease check in handler")
	witnessedDepSHA := runGitTest(t, dir, "rev-parse", "HEAD")

	writeTestFile(t, dir, ".decapod/managed/specs/INTERFACES.md", "# Interfaces\nStorage contract lives in `internal/storage/store.go` (updated for #101 VerifyShardLease).\n")
	runGitTest(t, dir, "add", "-A")
	runGitTest(t, dir, "commit", "-m", "docs(specs): document VerifyShardLease contract from #101")
	specWitnessSHA := runGitTest(t, dir, "rev-parse", "HEAD")

	writeTestFile(t, dir, ".decapod/governance.json", `{"intents":{"poison":{"raw_intent":"POISONED_UNCOMMITTED_WORKTREE"}}}`)

	eng := NewEngine()
	resp, err := eng.BuildManifold(context.Background(), ManifoldOptions{
		RepoRoot: dir,
		Rev:      epicenterSHA,
		Limit:    20,
	})
	if err != nil {
		t.Fatalf("BuildManifold failed: %v", err)
	}

	rawJSON, _ := json.Marshal(resp)
	if strings.Contains(string(rawJSON), "POISONED_UNCOMMITTED_WORKTREE") {
		t.Fatal("SECURITY/EPISTEMIC VIOLATION: engine read uncommitted worktree .decapod/governance.json!")
	}
	if !strings.Contains(string(rawJSON), "Introduce VerifyShardLease in internal/storage") {
		t.Fatal("expected merged governance intent from committed epicenter SHA")
	}

	col := resp.Collision
	if col == nil {
		t.Fatal("expected non-nil CollisionAnalysis")
	}

	for _, pr := range col.PotentialRamifications {
		if pr.ComponentID == "internal/unrelated" {
			t.Fatalf("unrelated component falsely appeared in potential_ramifications: %+v", pr)
		}
	}
	for _, ec := range col.EmpiricallyEstablishedConsequences {
		if ec.SubsequentSHA == unrelatedSHA || ec.ComponentID == "internal/unrelated" {
			t.Fatalf("temporal-proximity unrelated commit falsely appeared in empirically_established_consequences: %+v", ec)
		}
	}

	for _, ec := range col.EmpiricallyEstablishedConsequences {
		if ec.SubsequentSHA == unwitnessedDepSHA {
			t.Fatalf("EPISTEMIC VIOLATION: unwitnessed dependent edit (%s) was falsely upgraded to empirically_established_consequences: %+v", unwitnessedDepSHA, ec)
		}
	}

	foundCorroborating := false
	for _, pr := range col.PotentialRamifications {
		if pr.ComponentID == "internal/api" {
			for _, ct := range pr.CorroboratingSubsequentTouch {
				if ct.SubsequentSHA == unwitnessedDepSHA {
					if ct.CausalityProven {
						t.Fatalf("corroborating touch must have causality_proven=false, got %+v", ct)
					}
					if ct.Note != NonCausalSubsequentTouchNote {
						t.Fatalf("missing explicit non-causality disclaimer: %q", ct.Note)
					}
					foundCorroborating = true
				}
			}
		}
	}
	if !foundCorroborating {
		t.Fatalf("expected unwitnessed dependent edit to be recorded under corroborating_subsequent_touches (causality_proven=false), got %+v", col.PotentialRamifications)
	}

	foundSymWitness := false
	foundGovWitness := false
	for _, ec := range col.EmpiricallyEstablishedConsequences {
		if ec.SubsequentSHA == witnessedDepSHA && ec.ComponentID == "internal/api" && ec.WitnessKind == "symbol_or_contract_adaptation" {
			foundSymWitness = true
		}
		if ec.SubsequentSHA == specWitnessSHA && ec.ComponentID == ".decapod/managed/specs" {
			foundGovWitness = true
		}
	}
	if !foundSymWitness {
		t.Fatalf("expected symbol_or_contract_adaptation witness for %s, got %+v", witnessedDepSHA, col.EmpiricallyEstablishedConsequences)
	}
	if !foundGovWitness {
		t.Fatalf("expected governance/PR/spec witness for %s, got %+v", specWitnessSHA, col.EmpiricallyEstablishedConsequences)
	}
}

func TestGovernanceWitnessMatchesCompleteReferences(t *testing.T) {
	sha := strings.Repeat("a", 40)
	prs := map[int]bool{101: true}
	commits := map[string]bool{sha: true, sha[:8]: true}
	claims := map[string]bool{"claim-shard-lease": true}
	for _, tc := range []struct {
		subject string
		witness string
	}{
		{subject: "Follow-up to claim-shard-lease-extra"},
		{subject: "Unrelated identifier x" + sha[:8]},
		{subject: "Inspect #1010, then compare #101.", witness: "PR #101"},
		{subject: "Inspect (" + sha + ").", witness: "commit " + sha},
		{subject: "Inspect (" + sha[:8] + ").", witness: "commit " + sha[:8]},
		{subject: "Inspect claim-shard-lease.", witness: "claim 'claim-shard-lease'"},
	} {
		t.Run(tc.subject, func(t *testing.T) {
			got := findGovernanceOrPRWitness(RevisionNode{Subject: tc.subject}, false, prs, commits, claims)
			if (tc.witness == "" && got != "") || (tc.witness != "" && !strings.Contains(got, tc.witness)) {
				t.Fatalf("reference match = %q, want %q", got, tc.witness)
			}
		})
	}
}

func TestSpatialContinuityRelocationCompareAndComposableProjections(t *testing.T) {
	dir := t.TempDir()
	runGitTest(t, dir, "init", "-b", "main")

	writeTestFile(t, dir, "go.mod", "module example.com/cont\n\ngo 1.24\n")
	writeTestFile(t, dir, "internal/legacy/codec.go", "package legacy\n\n// SECRET_SOURCE_BODY_SENTINEL\nfunc EncodePayload(in string) string { return \"v1:\" + in }\n")
	writeTestFile(t, dir, "cmd/app/main.go", "package main\n\nimport \"example.com/cont/internal/legacy\"\n\nfunc main() { _ = legacy.EncodePayload(\"hi\") }\n")
	runGitTest(t, dir, "add", "-A")
	runGitTest(t, dir, "commit", "-m", "feat: initial app with legacy codec")
	rev0 := runGitTest(t, dir, "rev-parse", "HEAD")

	if err := os.MkdirAll(filepath.Join(dir, "internal/codec"), 0o755); err != nil {
		t.Fatal(err)
	}
	runGitTest(t, dir, "mv", "internal/legacy/codec.go", "internal/codec/codec.go")
	writeTestFile(t, dir, "cmd/app/main.go", "package main\n\nimport \"example.com/cont/internal/codec\"\n\nfunc main() { _ = codec.EncodePayload(\"hi\") }\n")
	runGitTest(t, dir, "add", "-A")
	runGitTest(t, dir, "commit", "-m", "refactor: relocate legacy codec to internal/codec")
	rev1 := runGitTest(t, dir, "rev-parse", "HEAD")

	eng := NewEngine()
	ctx := context.Background()

	m0, err := eng.BuildManifold(ctx, ManifoldOptions{RepoRoot: dir, Rev: rev0, Limit: 20})
	if err != nil {
		t.Fatal(err)
	}
	m1, err := eng.BuildManifold(ctx, ManifoldOptions{RepoRoot: dir, Rev: rev1, CompareRev: rev0, Limit: 20})
	if err != nil {
		t.Fatal(err)
	}

	if m0.NetworkLayoutRevision != rev1 || m1.NetworkLayoutRevision != rev1 {
		t.Fatalf("network anchor should remain at the accepted window tip %s", rev1)
	}
	networkPositions := make(map[string]NetworkPosition, len(m0.Components))
	pos0 := map[string][2]float64{}
	for _, c := range m0.Components {
		if c.NetworkPosition == nil {
			t.Fatalf("missing Network position for %s", c.ID)
		}
		if c.ID == "internal/codec" && (len(c.RelocatedFrom) != 0 || c.IdentityPreserved) {
			t.Fatalf("historical component contains a relocation from a future revision: %+v", c)
		}
		networkPositions[c.ID] = *c.NetworkPosition
		pos0[c.ID] = [2]float64{c.CentroidX, c.CentroidY}
	}
	for _, c := range m1.Components {
		p0, ok := pos0[c.ID]
		if !ok {
			t.Fatalf("component %s missing from union layout at rev0", c.ID)
		}
		if p0[0] != c.CentroidX || p0[1] != c.CentroidY {
			t.Fatalf("SPATIAL CONTINUITY VIOLATION: %s teleported from %v to [%v, %v]", c.ID, p0, c.CentroidX, c.CentroidY)
		}
		if c.NetworkPosition == nil || networkPositions[c.ID] != *c.NetworkPosition {
			t.Fatalf("Network placement drifted for %s", c.ID)
		}
	}

	foundReloc := false
	for _, c := range m1.Components {
		if c.ID == "internal/codec" && c.IdentityPreserved && len(c.RelocatedFrom) > 0 && c.RelocatedFrom[0] == "internal/legacy" {
			foundReloc = true
		}
	}
	if !foundReloc {
		t.Fatalf("expected internal/codec to record relocated_from=[internal/legacy] with identity_preserved=true, got %+v", m1.Components)
	}
	if m1.Compare == nil || len(m1.Compare.AddedComponents) == 0 || len(m1.Compare.RemovedComponents) == 0 {
		t.Fatalf("expected non-empty Compare added/removed components, got %+v", m1.Compare)
	}

	for _, u := range []ProjectionOptions{
		{RepoRoot: dir, Unit: "overview", Limit: 20},
		{RepoRoot: dir, Unit: "delta", Rev: rev1, CompareRev: rev0, Limit: 20},
		{RepoRoot: dir, Unit: "component", ComponentID: "internal/codec", Limit: 20},
	} {
		proj, sz, err := eng.BuildProjection(ctx, u)
		if err != nil {
			t.Fatalf("BuildProjection(unit=%s) failed: %v", u.Unit, err)
		}
		if sz <= 0 || sz > MaxProjectionUnitBytes {
			t.Fatalf("projection unit %s violated <=256KiB bound: %d bytes", u.Unit, sz)
		}
		if ov, ok := proj.(OverviewProjectionV1); ok {
			if ov.NetworkLayoutRevision != rev1 || ov.Components[0].NetworkPosition == nil {
				t.Fatal("source-free overview should include the anchored Network placement")
			}
		}
		raw, _ := json.Marshal(proj)
		if strings.Contains(string(raw), "SECRET_SOURCE_BODY_SENTINEL") {
			t.Fatalf("CLOUD PRIVACY VIOLATION: projection unit %s leaked source code!", u.Unit)
		}
	}
}

func TestRealCorpusDecapodQualificationAndMultiRepoBenchmark(t *testing.T) {
	home, configured := os.LookupEnv("DARKMATTER_TEST_HOME")
	if !configured || !filepath.IsAbs(home) {
		t.Skip("DARKMATTER_TEST_HOME must point to an absolute test directory")
	}
	eng := NewEngine()
	ctx := context.Background()

	decapodRoot := filepath.Join(home, "src", "decapod")
	if _, err := os.Stat(filepath.Join(decapodRoot, ".git")); err == nil {
		mf, err := eng.BuildManifold(ctx, ManifoldOptions{RepoRoot: decapodRoot, Limit: 100})
		if err != nil {
			t.Fatalf("BuildManifold on real decapod failed: %v", err)
		}
		if len(mf.Revisions) < 50 {
			t.Fatalf("expected >=50 real accepted revisions on decapod, got %d", len(mf.Revisions))
		}

		compByID := map[string]ComponentNode{}
		for _, c := range mf.Components {
			compByID[c.ID] = c
		}
		for _, landmark := range []string{
			"src/decapod/core/storage",
			"src/decapod/core/dactyl",
			"src/decapod/core/cloud",
			"src/decapod/core/custody",
			".decapod/managed/specs",
		} {
			if _, ok := compByID[landmark]; !ok {
				t.Errorf("expected landmark Decapod subsystem %q in manifold components", landmark)
			}
		}

		mfOld, err := eng.BuildManifold(ctx, ManifoldOptions{
			RepoRoot: decapodRoot,
			Rev:      mf.Revisions[0].SHA,
			Limit:    100,
		})
		if err != nil {
			t.Fatalf("BuildManifold at oldest decapod rev failed: %v", err)
		}
		teleports := 0
		for _, cOld := range mfOld.Components {
			if cNew, ok := compByID[cOld.ID]; ok {
				if cOld.CentroidX != cNew.CentroidX || cOld.CentroidY != cNew.CentroidY {
					teleports++
				}
			}
		}
		if teleports != 0 {
			t.Fatalf("expected 0 spatial centroid teleports across 100 decapod commits, got %d", teleports)
		}

		_, ovBytes, err := eng.BuildProjection(ctx, ProjectionOptions{RepoRoot: decapodRoot, Unit: "overview", Limit: 100})
		if err != nil || ovBytes > MaxProjectionUnitBytes {
			t.Fatalf("decapod overview projection failed or exceeded 256KiB: err=%v bytes=%d", err, ovBytes)
		}
		_, dlBytes, err := eng.BuildProjection(ctx, ProjectionOptions{RepoRoot: decapodRoot, Unit: "delta", Rev: mf.Revisions[len(mf.Revisions)-1].SHA, Limit: 100})
		if err != nil || dlBytes > MaxProjectionUnitBytes {
			t.Fatalf("decapod delta projection failed or exceeded 256KiB: err=%v bytes=%d", err, dlBytes)
		}
		_, cdBytes, err := eng.BuildProjection(ctx, ProjectionOptions{RepoRoot: decapodRoot, Unit: "component", ComponentID: "src/decapod/core/storage", Limit: 100})
		if err != nil || cdBytes > MaxProjectionUnitBytes {
			t.Fatalf("decapod component detail projection failed or exceeded 256KiB: err=%v bytes=%d", err, cdBytes)
		}

		linStorage, err := eng.BuildLineage(ctx, LineageOptions{RepoRoot: decapodRoot, ComponentID: "src/decapod/core/storage", Limit: 100})
		if err != nil {
			t.Fatalf("BuildLineage(storage) failed: %v", err)
		}
		t.Logf("DECAPOD QUALIFICATION PASS: revs=%d/%d comps=%d edges=%d build=%.1fms scrub_old=%.1fms teleports=%d | storage(files=%d transforms=%d upstream=%d downstream=%d drift=%.2f) | projections(overview=%dB delta=%dB component=%dB <= %dB)",
			len(mf.Revisions), mf.Window.TotalRevisions, len(mf.Components), len(mf.Edges),
			mf.ComputeMs, mfOld.ComputeMs, teleports,
			linStorage.Component.FileCount, linStorage.TotalTransforms, len(linStorage.UpstreamDeps), len(linStorage.DownstreamDeps), linStorage.Component.SemanticDriftScore,
			ovBytes, dlBytes, cdBytes, MaxProjectionUnitBytes)
	}

	for _, name := range []string{"service", "dactyl", "darkmatter", "clack"} {
		root := filepath.Join(home, "src", name)
		if _, err := os.Stat(filepath.Join(root, ".git")); err != nil {
			continue
		}
		mf, err := eng.BuildManifold(ctx, ManifoldOptions{RepoRoot: root, Limit: 100})
		if err != nil {
			t.Fatalf("BuildManifold on %s failed: %v", name, err)
		}
		_, ovBytes, err := eng.BuildProjection(ctx, ProjectionOptions{RepoRoot: root, Unit: "overview", Limit: 100})
		if err != nil || ovBytes > MaxProjectionUnitBytes {
			t.Fatalf("%s overview projection exceeded 256KiB: err=%v bytes=%d", name, err, ovBytes)
		}
		govCount := 0
		for _, r := range mf.Revisions {
			if r.GovernanceSummary != nil {
				govCount++
			}
		}
		potN := 0
		empN := 0
		if mf.Collision != nil {
			potN = len(mf.Collision.PotentialRamifications)
			empN = len(mf.Collision.EmpiricallyEstablishedConsequences)
		}
		t.Logf("CORPUS %-12s | revs=%3d/%-4d | comps=%2d | edges=%3d | gov_revs=%2d | head_col(pot=%2d emp=%2d) | build=%6.1fms | overview_proj=%6dB",
			name, len(mf.Revisions), mf.Window.TotalRevisions, len(mf.Components), len(mf.Edges), govCount, potN, empN, mf.ComputeMs, ovBytes)
	}
}
