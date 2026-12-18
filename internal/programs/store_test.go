package programs

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/DecapodLabs/darkmatter/internal/manifold"
)

func sampleSavedProgram(id string) SavedProgram {
	return SavedProgram{
		ProgramID:     id,
		Title:         "Dactyl MFAS Cut Investigation",
		Notes:         "Pinned read-only observation DAG.",
		Repository:    "dactyl",
		Rev:           "0e7213a40d0e7213a40d0e7213a40d0e7213a40d",
		TreeSHA:       "1111111111111111111111111111111111111111",
		Stratum:       "code_graph",
		ProgramDigest: strings.Repeat("a", 64),
		Program: manifold.ReasoningProgram{
			Title:   "Dactyl MFAS Cut Investigation",
			Stratum: "code_graph",
			Stages: []manifold.ProgramStage{
				{
					ID:       "step_1",
					Kind:     "surgical",
					Surgical: &manifold.ProgramSurgicalSpec{Mode: "mfas", MaxK: 4},
				},
			},
		},
		RecordedStages: []SavedStageBaseline{
			{
				StageID:           "step_1",
				StageResultDigest: strings.Repeat("b", 64),
				ResultIDs:         []string{"mod::src/error", "mod::src/budget"},
				ResultCount:       2,
				EpistemicTag:      "observed_committed",
			},
		},
	}
}

func TestStore_PermissionsValidationCRUDAndCaps(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "programs")
	store, err := NewStore(dir)
	if err != nil {
		t.Fatalf("NewStore failed: %v", err)
	}

	dirInfo, err := os.Stat(dir)
	if err != nil {
		t.Fatalf("stat dir: %v", err)
	}
	if dirInfo.Mode().Perm() != 0o700 {
		t.Fatalf("expected 0700 dir permissions, got %o", dirInfo.Mode().Perm())
	}

	for _, bad := range []string{"", ".", "..", "../escape", ".hidden", "-flag", "a/b", "a\\b", "bad id", "ctrl\x00id"} {
		if err := ValidateID(bad); !errors.Is(err, ErrInvalidID) {
			t.Fatalf("expected ErrInvalidID for %q, got %v", bad, err)
		}
	}

	rec := sampleSavedProgram("dactyl-mfas-01")
	saved, err := store.Save(rec)
	if err != nil {
		t.Fatalf("Save failed: %v", err)
	}
	if saved.SchemaVersion != SchemaVersion || saved.AuthorityBoundary != AuthorityBoundary {
		t.Fatalf("unexpected saved metadata: %+v", saved)
	}
	fileInfo, err := os.Stat(filepath.Join(dir, "dactyl-mfas-01.json"))
	if err != nil {
		t.Fatalf("stat record: %v", err)
	}
	if fileInfo.Mode().Perm() != 0o600 {
		t.Fatalf("expected 0600 file permissions, got %o", fileInfo.Mode().Perm())
	}

	got, err := store.Get("dactyl-mfas-01")
	if err != nil {
		t.Fatalf("Get failed: %v", err)
	}
	if got.ProgramDigest != rec.ProgramDigest || len(got.RecordedStages) != 1 {
		t.Fatalf("Get mismatch: %+v", got)
	}

	list, err := store.List("dactyl")
	if err != nil || len(list) != 1 {
		t.Fatalf("List(dactyl) expected 1, got %d err=%v", len(list), err)
	}
	emptyList, err := store.List("other-repo")
	if err != nil || len(emptyList) != 0 {
		t.Fatalf("List(other-repo) expected 0, got %d err=%v", len(emptyList), err)
	}

	symTarget := filepath.Join(t.TempDir(), "target.json")
	_ = os.WriteFile(symTarget, []byte(`{}`), 0o600)
	_ = os.Symlink(symTarget, filepath.Join(dir, "symlinked.json"))
	if _, err := store.Get("symlinked"); !errors.Is(err, ErrInvalidProgram) {
		t.Fatalf("expected ErrInvalidProgram on symlink, got %v", err)
	}

	huge := sampleSavedProgram("too-big")
	hugeIDs := make([]string, 3000)
	for i := range hugeIDs {
		hugeIDs[i] = fmt.Sprintf("mod::very/long/module/path/number_%04d", i)
	}
	huge.RecordedStages[0].ResultIDs = hugeIDs
	if _, err := store.Save(huge); !errors.Is(err, ErrRecordTooLarge) {
		t.Fatalf("expected ErrRecordTooLarge, got %v", err)
	}

	if err := store.Delete("dactyl-mfas-01"); err != nil {
		t.Fatalf("Delete failed: %v", err)
	}
	if _, err := store.Get("dactyl-mfas-01"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("expected ErrNotFound after delete, got %v", err)
	}
}

func TestStore_CapacityCapAndStateDir(t *testing.T) {
	t.Setenv("DARKMATTER_STATE_DIR", "/tmp/dm-custom-state")
	if got := ResolveStateDir(); got != filepath.Join("/tmp/dm-custom-state", "programs") {
		t.Fatalf("unexpected ResolveStateDir: %s", got)
	}

	dir := filepath.Join(t.TempDir(), "cap")
	store, err := NewStore(dir)
	if err != nil {
		t.Fatalf("NewStore: %v", err)
	}

	for i := 0; i < MaxPrograms; i++ {
		p := filepath.Join(dir, fmt.Sprintf("p-%03d.json", i))
		if err := os.WriteFile(p, []byte("{}"), 0o600); err != nil {
			t.Fatalf("seed file: %v", err)
		}
	}
	if _, err := store.Save(sampleSavedProgram("overflow-257")); !errors.Is(err, ErrCapacityExceeded) {
		t.Fatalf("expected ErrCapacityExceeded at 256 cap, got %v", err)
	}
}
