package investigations

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/DecapodLabs/darkmatter/internal/manifold"
)

func sampleInvestigation(id, repo, title string) Investigation {
	res := manifold.ReasoningResult{
		TreeSHA:    "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa",
		Stratum:    "code_graph",
		ExprDigest: strings.Repeat("b", 64),
		ResultIDs:  []string{"alpha::codebase_component::src/core", "alpha::codebase_component::src/api"},
		InducedEdges: []manifold.ReasoningInducedEdge{
			{EdgeID: "e1", From: "src/api", To: "src/core", EdgeKind: "import", Weight: 1},
		},
		InducedMetrics: manifold.ReasoningInducedMetrics{
			V:         2,
			EDir:      1,
			EUndir:    1,
			Beta0:     1,
			Beta1:     0,
			SCCsCount: 0,
		},
	}
	return Investigation{
		InvestigationID: id,
		Title:           title,
		Notes:           "Verified core dependency slice",
		Repository:      repo,
		Rev:             "1111111111111111111111111111111111111111",
		TreeSHA:         res.TreeSHA,
		CompareRev:      "2222222222222222222222222222222222222222",
		Perspective:     "codebase",
		Stratum:         "code_graph",
		ScaleLevel:      "module",
		ActiveDimensions: []string{
			"dependency_topology",
			"governance_proof",
		},
		ActiveLens: "coupling_risk",
		CameraPose: &CameraPose{
			Yaw:   0.75,
			Pitch: -0.35,
			Dist:  4.2,
			Tx:    0.1,
			Ty:    0.2,
			Tz:    -0.3,
		},
		Expr: manifold.ReasoningExpr{
			Op:  "entity",
			IDs: []string{"src/core", "src/api"},
		},
		ExprDigest:                 res.ExprDigest,
		RecordedResultDigest:       ComputeResultDigest(res),
		RecordedResultCount:        2,
		RecordedTotalUniverseCount: 5,
		RecordedAmnionQuestion:     "Which modules match src/core and src/api?",
		RecordedAmnionSummary:      "2 of 5 modules matched with 1 induced edge.",
	}
}

func TestStoreRoundtripPersistencePermissionsAndSorting(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "investigations")
	store, err := NewStore(dir)
	if err != nil {
		t.Fatalf("NewStore: %v", err)
	}

	empty, err := store.List("")
	if err != nil {
		t.Fatalf("List on empty store: %v", err)
	}
	if len(empty) != 0 {
		t.Fatalf("expected 0 items, got %d", len(empty))
	}

	invA := sampleInvestigation("inv-alpha-01", "repo-alpha", "Alpha core blast radius")
	savedA, created, err := store.Save(invA)
	if err != nil {
		t.Fatalf("Save invA: %v", err)
	}
	if !created {
		t.Fatalf("expected created=true on first save")
	}
	if savedA.SchemaVersion != SchemaVersion {
		t.Fatalf("unexpected schema_version %q", savedA.SchemaVersion)
	}
	if savedA.AuthorityBoundary != AuthorityBoundary {
		t.Fatalf("unexpected authority_boundary %q", savedA.AuthorityBoundary)
	}
	if savedA.CreatedAt == "" || savedA.UpdatedAt == "" {
		t.Fatalf("expected RFC3339 timestamps, got created=%q updated=%q", savedA.CreatedAt, savedA.UpdatedAt)
	}

	dirInfo, err := os.Stat(dir)
	if err != nil {
		t.Fatalf("stat state dir: %v", err)
	}
	if perm := dirInfo.Mode().Perm(); perm != 0o700 {
		t.Fatalf("expected state dir perm 0700, got %04o", perm)
	}
	fileInfo, err := os.Stat(filepath.Join(dir, "inv-alpha-01.json"))
	if err != nil {
		t.Fatalf("stat record file: %v", err)
	}
	if perm := fileInfo.Mode().Perm(); perm != 0o600 {
		t.Fatalf("expected record file perm 0600, got %04o", perm)
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatalf("ReadDir: %v", err)
	}
	for _, e := range entries {
		if strings.HasSuffix(e.Name(), ".tmp") {
			t.Fatalf("unexpected leftover temp file %q", e.Name())
		}
	}

	invB := sampleInvestigation("inv-beta-02", "repo-beta", "Beta coupling lens")
	if _, createdB, err := store.Save(invB); err != nil || !createdB {
		t.Fatalf("Save invB: created=%v err=%v", createdB, err)
	}

	reopenedStore, err := NewStore(dir)
	if err != nil {
		t.Fatalf("reopen NewStore: %v", err)
	}
	gotA, err := reopenedStore.Get("inv-alpha-01")
	if err != nil {
		t.Fatalf("Get inv-alpha-01 after restart: %v", err)
	}
	if gotA.Title != savedA.Title || gotA.RecordedResultDigest != savedA.RecordedResultDigest || gotA.CameraPose == nil || gotA.CameraPose.Yaw != 0.75 {
		t.Fatalf("roundtrip mismatch after restart: %+v", gotA)
	}

	invA.Title = "Alpha core blast radius (updated)"
	updatedA, createdUpdate, err := reopenedStore.Save(invA)
	if err != nil {
		t.Fatalf("update Save invA: %v", err)
	}
	if createdUpdate {
		t.Fatalf("expected created=false on update")
	}
	if updatedA.CreatedAt != savedA.CreatedAt {
		t.Fatalf("expected CreatedAt preserved: got %q want %q", updatedA.CreatedAt, savedA.CreatedAt)
	}

	older := time.Date(2026, 6, 1, 10, 0, 0, 0, time.UTC).Format(time.RFC3339)
	newer := time.Date(2026, 6, 1, 10, 5, 0, 0, time.UTC).Format(time.RFC3339)
	writeTimestamp := func(id, ts string) {
		p := filepath.Join(dir, id+".json")
		raw, rErr := os.ReadFile(p)
		if rErr != nil {
			t.Fatalf("read %s: %v", id, rErr)
		}
		var doc map[string]any
		if uErr := json.Unmarshal(raw, &doc); uErr != nil {
			t.Fatalf("unmarshal %s: %v", id, uErr)
		}
		doc["updated_at"] = ts
		encoded, mErr := json.MarshalIndent(doc, "", "  ")
		if mErr != nil {
			t.Fatalf("marshal %s: %v", id, mErr)
		}
		if err := os.WriteFile(p, append(encoded, '\n'), 0o600); err != nil {
			t.Fatalf("write %s: %v", id, err)
		}
	}
	invC := sampleInvestigation("inv-alpha-00", "repo-alpha", "Alpha tie-break first")
	if _, _, err := reopenedStore.Save(invC); err != nil {
		t.Fatalf("Save invC: %v", err)
	}
	writeTimestamp("inv-alpha-01", newer)
	writeTimestamp("inv-alpha-00", newer)
	writeTimestamp("inv-beta-02", older)

	listed, err := reopenedStore.List("")
	if err != nil {
		t.Fatalf("List all: %v", err)
	}
	if len(listed) != 3 {
		t.Fatalf("expected 3 records, got %d", len(listed))
	}
	if listed[0].InvestigationID != "inv-alpha-00" || listed[1].InvestigationID != "inv-alpha-01" || listed[2].InvestigationID != "inv-beta-02" {
		t.Fatalf("unexpected sort order: [%s, %s, %s]", listed[0].InvestigationID, listed[1].InvestigationID, listed[2].InvestigationID)
	}

	filtered, err := reopenedStore.List("repo-beta")
	if err != nil {
		t.Fatalf("List repo-beta: %v", err)
	}
	if len(filtered) != 1 || filtered[0].InvestigationID != "inv-beta-02" {
		t.Fatalf("unexpected repo filter result: %+v", filtered)
	}

	if err := reopenedStore.Delete("inv-beta-02"); err != nil {
		t.Fatalf("Delete inv-beta-02: %v", err)
	}
	if _, err := reopenedStore.Get("inv-beta-02"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("expected ErrNotFound after delete, got %v", err)
	}
	if err := reopenedStore.Delete("inv-beta-02"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("expected ErrNotFound on second delete, got %v", err)
	}
}

func TestStoreIDValidationAndPathTraversalRejection(t *testing.T) {
	store, err := NewStore(filepath.Join(t.TempDir(), "investigations"))
	if err != nil {
		t.Fatalf("NewStore: %v", err)
	}

	badIDs := []string{
		"",
		".",
		"..",
		"../",
		"../escape",
		"foo/../bar",
		"foo/bar",
		`foo\bar`,
		"-bad",
		"--flag",
		".hidden",
		"has space",
		"ctrl\x00byte",
		"ctrl\nnewline",
		"ctrl\x7fdel",
		strings.Repeat("a", MaxIDLength+1),
	}

	for _, id := range badIDs {
		if err := ValidateID(id); !errors.Is(err, ErrInvalidID) {
			t.Fatalf("ValidateID(%q) expected ErrInvalidID, got %v", id, err)
		}
		if _, err := store.Get(id); !errors.Is(err, ErrInvalidID) {
			t.Fatalf("Get(%q) expected ErrInvalidID, got %v", id, err)
		}
		if err := store.Delete(id); !errors.Is(err, ErrInvalidID) {
			t.Fatalf("Delete(%q) expected ErrInvalidID, got %v", id, err)
		}
		inv := sampleInvestigation(id, "repo-alpha", "Bad ID test")
		if _, _, err := store.Save(inv); !errors.Is(err, ErrInvalidID) {
			t.Fatalf("Save(%q) expected ErrInvalidID, got %v", id, err)
		}
	}

	for _, title := range []string{"", "   ", "---leading-dashes---", "../../etc/passwd", "Core Blast Radius: v4.4 RC!"} {
		gen := GenerateID(title)
		if err := ValidateID(gen); err != nil {
			t.Fatalf("GenerateID(%q) produced invalid ID %q: %v", title, gen, err)
		}
	}
}

func TestStoreCapacityCap256(t *testing.T) {
	store, err := NewStore(filepath.Join(t.TempDir(), "investigations"))
	if err != nil {
		t.Fatalf("NewStore: %v", err)
	}

	for i := 0; i < MaxInvestigations; i++ {
		inv := sampleInvestigation(fmt.Sprintf("inv-%03d", i), "repo-alpha", fmt.Sprintf("Investigation %d", i))
		if _, created, err := store.Save(inv); err != nil || !created {
			t.Fatalf("Save %d failed: created=%v err=%v", i, created, err)
		}
	}

	overflow := sampleInvestigation("inv-overflow", "repo-alpha", "Overflow investigation")
	if _, _, err := store.Save(overflow); !errors.Is(err, ErrCapacityExceeded) {
		t.Fatalf("expected ErrCapacityExceeded at 257th save, got %v", err)
	}

	existing := sampleInvestigation("inv-000", "repo-alpha", "Updated while at capacity")
	if _, created, err := store.Save(existing); err != nil || created {
		t.Fatalf("expected update at cap to succeed with created=false, got created=%v err=%v", created, err)
	}

	if err := store.Delete("inv-255"); err != nil {
		t.Fatalf("Delete inv-255: %v", err)
	}
	if _, created, err := store.Save(overflow); err != nil || !created {
		t.Fatalf("expected save after delete to succeed, got created=%v err=%v", created, err)
	}
}

func TestStore64KiBRecordCap(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "investigations")
	store, err := NewStore(dir)
	if err != nil {
		t.Fatalf("NewStore: %v", err)
	}

	oversized := sampleInvestigation("inv-too-large", "repo-alpha", "Oversized record")
	oversized.RecordedAmnionSummary = strings.Repeat("X", MaxRecordBytes+1024)
	if _, _, err := store.Save(oversized); !errors.Is(err, ErrRecordTooLarge) {
		t.Fatalf("expected ErrRecordTooLarge on Save, got %v", err)
	}
	if _, err := os.Stat(filepath.Join(dir, "inv-too-large.json")); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("oversized record must not be written to disk, stat err=%v", err)
	}

	if err := os.MkdirAll(dir, 0o700); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	bigPath := filepath.Join(dir, "inv-external-big.json")
	if err := os.WriteFile(bigPath, make([]byte, MaxRecordBytes+128), 0o600); err != nil {
		t.Fatalf("write external big file: %v", err)
	}
	if _, err := store.Get("inv-external-big"); !errors.Is(err, ErrRecordTooLarge) {
		t.Fatalf("expected ErrRecordTooLarge on Get, got %v", err)
	}
}

func TestStoreRepoIsolationAndStateDirResolution(t *testing.T) {
	customState := filepath.Join(t.TempDir(), "dm-state")
	t.Setenv("DARKMATTER_STATE_DIR", customState)

	resolved := ResolveStateDir()
	expected := filepath.Join(customState, "investigations")
	if resolved != expected {
		t.Fatalf("ResolveStateDir with DARKMATTER_STATE_DIR: got %q want %q", resolved, expected)
	}
	if strings.Contains(resolved, ".decapod") {
		t.Fatalf("ResolveStateDir must never point inside .decapod: %q", resolved)
	}

	observedRepo := filepath.Join(t.TempDir(), "observed-repo")
	if err := os.MkdirAll(filepath.Join(observedRepo, ".git"), 0o755); err != nil {
		t.Fatalf("mkdir observed repo: %v", err)
	}
	beforeEntries, err := os.ReadDir(observedRepo)
	if err != nil {
		t.Fatalf("ReadDir before: %v", err)
	}

	store, err := NewDefaultStore()
	if err != nil {
		t.Fatalf("NewDefaultStore: %v", err)
	}
	inv := sampleInvestigation("inv-iso-01", "observed-repo", "Isolation check")
	if _, _, err := store.Save(inv); err != nil {
		t.Fatalf("Save: %v", err)
	}
	if _, err := store.List("observed-repo"); err != nil {
		t.Fatalf("List: %v", err)
	}
	if err := store.Delete("inv-iso-01"); err != nil {
		t.Fatalf("Delete: %v", err)
	}

	afterEntries, err := os.ReadDir(observedRepo)
	if err != nil {
		t.Fatalf("ReadDir after: %v", err)
	}
	if len(beforeEntries) != len(afterEntries) {
		t.Fatalf("observed repository directory mutated: before=%d after=%d", len(beforeEntries), len(afterEntries))
	}
}

func TestComputeResultDigestCanonicalDeterminism(t *testing.T) {
	r1 := manifold.ReasoningResult{
		TreeSHA:      "1111222233334444555566667777888899990000",
		Stratum:      "code_graph",
		ExprDigest:   strings.Repeat("a", 64),
		ResultIDs:    []string{"b", "a", "c"},
		InducedEdges: []manifold.ReasoningInducedEdge{{EdgeID: "e1"}},
		InducedMetrics: manifold.ReasoningInducedMetrics{
			Beta0:     1,
			Beta1:     2,
			SCCsCount: 1,
		},
	}
	r2 := r1
	r2.ResultIDs = []string{"c", "b", "a"}

	d1 := ComputeResultDigest(r1)
	d2 := ComputeResultDigest(r2)
	if len(d1) != 64 {
		t.Fatalf("expected 64-char sha256 digest, got %q", d1)
	}
	if d1 != d2 {
		t.Fatalf("expected order-independent canonical digest, got %s vs %s", d1, d2)
	}

	r3 := r1
	r3.InducedMetrics.Beta1 = 3
	if ComputeResultDigest(r3) == d1 {
		t.Fatalf("changing beta1 must change result digest")
	}
}

func TestStoreVersionLineageAndParentProvenance(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "investigations")
	store, err := NewStore(dir)
	if err != nil {
		t.Fatalf("NewStore: %v", err)
	}

	v1Input := sampleInvestigation("inv-lineage-01", "repo-alpha", "Lineage baseline v1")
	v1Input.HeadRevAtSave = "1111111111111111111111111111111111111111"
	v1, created, err := store.Save(v1Input)
	if err != nil || !created {
		t.Fatalf("Save v1 failed: created=%v err=%v", created, err)
	}
	if v1.Version != 1 || len(v1.RevisionHistory) != 0 {
		t.Fatalf("expected v1 with empty history, got version=%d hist=%d", v1.Version, len(v1.RevisionHistory))
	}
	if v1.EngineVersion != manifold.ReasoningResultSchemaVersion {
		t.Fatalf("expected default engine_version %q, got %q", manifold.ReasoningResultSchemaVersion, v1.EngineVersion)
	}

	v2Input := v1
	v2Input.Title = "Lineage refined v2"
	v2Input.Rev = "2222222222222222222222222222222222222222"
	v2Input.TreeSHA = "bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb"
	v2Input.RecordedResultDigest = strings.Repeat("c", 64)
	v2, created2, err := store.Save(v2Input)
	if err != nil || created2 {
		t.Fatalf("Save v2 failed: created=%v err=%v", created2, err)
	}
	if v2.Version != 2 || v2.CreatedAt != v1.CreatedAt {
		t.Fatalf("expected v2 preserving CreatedAt, got version=%d created=%q vs %q", v2.Version, v2.CreatedAt, v1.CreatedAt)
	}
	if len(v2.RevisionHistory) != 1 {
		t.Fatalf("expected 1 revision_history entry, got %d", len(v2.RevisionHistory))
	}
	if v2.RevisionHistory[0].Version != 1 || v2.RevisionHistory[0].Rev != v1.Rev || v2.RevisionHistory[0].RecordedResultDigest != v1.RecordedResultDigest {
		t.Fatalf("historical v1 provenance was not preserved accurately: %+v", v2.RevisionHistory[0])
	}

	child := sampleInvestigation("inv-lineage-child", "repo-alpha", "Forked refinement")
	child.ParentInvestigationID = v2.InvestigationID
	child.ParentVersion = v2.Version
	savedChild, createdChild, err := store.Save(child)
	if err != nil || !createdChild {
		t.Fatalf("Save child failed: created=%v err=%v", createdChild, err)
	}
	if savedChild.ParentInvestigationID != v2.InvestigationID || savedChild.ParentVersion != 2 {
		t.Fatalf("expected parent lineage preserved, got %+v", savedChild)
	}

	badSelf := sampleInvestigation("inv-self-loop", "repo-alpha", "Self parent")
	badSelf.ParentInvestigationID = "inv-self-loop"
	if _, _, err := store.Save(badSelf); !errors.Is(err, ErrInvalidInvestigation) {
		t.Fatalf("expected ErrInvalidInvestigation on self-parent, got %v", err)
	}
	badTrav := sampleInvestigation("inv-bad-parent", "repo-alpha", "Traversal parent")
	badTrav.ParentInvestigationID = "../escape"
	if _, _, err := store.Save(badTrav); !errors.Is(err, ErrInvalidInvestigation) {
		t.Fatalf("expected ErrInvalidInvestigation on traversal parent, got %v", err)
	}

	cur := v2
	for i := 0; i < MaxRevisionHistory+4; i++ {
		cur.Notes = fmt.Sprintf("Iteration %d", i)
		var sErr error
		cur, _, sErr = store.Save(cur)
		if sErr != nil {
			t.Fatalf("refine iteration %d: %v", i, sErr)
		}
	}
	if len(cur.RevisionHistory) != MaxRevisionHistory {
		t.Fatalf("expected RevisionHistory capped at %d, got %d", MaxRevisionHistory, len(cur.RevisionHistory))
	}
}
