package manifold

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func runGitForSymbolTest(t *testing.T, dir string, args ...string) string {
	t.Helper()
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(),
		"GIT_AUTHOR_NAME=Tester",
		"GIT_AUTHOR_EMAIL=test@example.com",
		"GIT_COMMITTER_NAME=Tester",
		"GIT_COMMITTER_EMAIL=test@example.com",
	)
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("git %v failed: %v\n%s", args, err, string(out))
	}
	return strings.TrimSpace(string(out))
}

func writeTestRepoFile(t *testing.T, root, rel string, content []byte) {
	t.Helper()
	full := filepath.Join(root, filepath.FromSlash(rel))
	if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
		t.Fatalf("mkdir %s: %v", full, err)
	}
	if err := os.WriteFile(full, content, 0o644); err != nil {
		t.Fatalf("write %s: %v", full, err)
	}
}

func TestBuildCodebaseComponentDetailMultiLanguageStaticExtractionAndIsolation(t *testing.T) {
	ResetCodebaseCaches()
	dir := t.TempDir()
	runGitForSymbolTest(t, dir, "init", "-b", "main")
	runGitForSymbolTest(t, dir, "config", "user.email", "test@example.com")
	runGitForSymbolTest(t, dir, "config", "user.name", "Tester")

	writeTestRepoFile(t, dir, ".decapod/config.toml", []byte("schema_version = \"1.0.0\"\n"))

	writeTestRepoFile(t, dir, "internal/engine/types.go", []byte(`package engine

type SpecimenConfig struct {
	MaxDepth int
}

type SpecimenRunner interface {
	Execute(cfg SpecimenConfig) error
}
`))
	writeTestRepoFile(t, dir, "internal/engine/runner.go", []byte(`package engine

type MineralRunner struct {
	Cfg SpecimenConfig
}

func NewMineralRunner(cfg SpecimenConfig) *MineralRunner {
	return &MineralRunner{Cfg: cfg}
}

func (m *MineralRunner) Execute(cfg SpecimenConfig) error {
	return nil
}
`))
	writeTestRepoFile(t, dir, "internal/engine/notes.txt", []byte("plain unsupported text note\n"))
	writeTestRepoFile(t, dir, "internal/engine/icon.png", []byte{0x89, 0x50, 0x4e, 0x47, 0x00, 0x01})
	writeTestRepoFile(t, dir, "internal/engine/schema.pb.go", []byte("package engine\ntype Generated struct{}\n"))

	writeTestRepoFile(t, dir, "src/kernel/traits.rs", []byte(`pub trait CustodyGate {
    fn verify(&self) -> bool;
}
`))
	writeTestRepoFile(t, dir, "src/kernel/store.rs", []byte(`use crate::kernel::traits;

pub struct LedgerStore {
    pub depth: usize,
}

impl CustodyGate for LedgerStore {
    fn verify(&self) -> bool {
        true
    }
}

pub enum StoreMode {
    ReadOnly,
    Mirrored,
}
`))

	writeTestRepoFile(t, dir, "web/layout.ts", []byte(`export interface LayoutNode {
  id: string;
}
export function computeLayout(nodes: LayoutNode[]): number {
  return nodes.length;
}
`))
	writeTestRepoFile(t, dir, "web/viewer.ts", []byte(`import { computeLayout, LayoutNode } from './layout.ts';

export class SpecimenViewer {
  render(items: LayoutNode[]) {
    return computeLayout(items);
  }
}
`))

	writeTestRepoFile(t, dir, ".decapod/managed/specs/INTENT.md", []byte("# Product Intent\n\nSee [Architecture](ARCHITECTURE.md).\n\n```markdown\n# Fake Fenced Heading\n```\n\n## Core Boundaries\n"))
	writeTestRepoFile(t, dir, ".decapod/managed/specs/ARCHITECTURE.md", []byte("# Architecture\n\n## Mineral Engine\n"))

	runGitForSymbolTest(t, dir, "add", ".")
	runGitForSymbolTest(t, dir, "commit", "-m", "init governed multi-lang repo")
	headSHA := runGitForSymbolTest(t, dir, "rev-parse", "HEAD")

	writeTestRepoFile(t, dir, "internal/engine/runner.go", []byte("package engine\nfunc DirtyUncommittedLeak() {}\n"))

	ctx := context.Background()

	goDetail, err := BuildCodebaseComponentDetail(ctx, ComponentDetailOptions{
		RepoRoot:    dir,
		Rev:         headSHA,
		ComponentID: "internal/engine",
	})
	if err != nil {
		t.Fatalf("BuildCodebaseComponentDetail(internal/engine): %v", err)
	}
	if goDetail.SchemaVersion != CodebaseComponentDetailSchemaVersion {
		t.Fatalf("unexpected schema: %s", goDetail.SchemaVersion)
	}
	if !goDetail.ReadOnly || goDetail.CacheHit {
		t.Fatalf("expected read_only=true, cache_hit=false on first call")
	}
	if goDetail.Coverage.ExcludedBinaryFiles != 1 || goDetail.Coverage.ExcludedGeneratedFiles != 1 {
		t.Fatalf("expected 1 binary and 1 generated excluded, got %+v", goDetail.Coverage)
	}
	if len(goDetail.Coverage.UnsupportedFiles) != 1 || goDetail.Coverage.UnsupportedFiles[0] != "internal/engine/notes.txt" {
		t.Fatalf("expected notes.txt in unsupported_files, got %+v", goDetail.Coverage.UnsupportedFiles)
	}

	foundSyms := map[string]CodebaseSymbolNode{}
	for _, f := range goDetail.Files {
		for _, s := range f.Symbols {
			foundSyms[s.Name] = s
			if s.Name == "DirtyUncommittedLeak" {
				t.Fatalf("working-tree leakage detected!")
			}
			if s.Line <= 0 {
				t.Fatalf("expected positive line for symbol %s", s.Name)
			}
		}
	}
	for _, want := range []string{"SpecimenConfig", "SpecimenRunner", "MineralRunner", "NewMineralRunner", "Execute"} {
		if _, ok := foundSyms[want]; !ok {
			t.Fatalf("missing Go symbol %q in %+v", want, foundSyms)
		}
	}
	if foundSyms["Execute"].Kind != "method" || foundSyms["Execute"].OwnerType != "MineralRunner" {
		t.Fatalf("expected Execute method of MineralRunner, got %+v", foundSyms["Execute"])
	}

	hasMethodOf := false
	hasTypeRef := false
	for _, se := range goDetail.SymbolEdges {
		if !strings.Contains(se.EvidenceRef, ":") {
			t.Fatalf("symbol edge missing path:line evidence_ref: %+v", se)
		}
		if se.Kind == "method_of" && se.Basis == "static_syntax_declaration" {
			hasMethodOf = true
		}
		if se.Kind == "type_ref" && se.Basis == "static_import_or_type_ref" {
			hasTypeRef = true
		}
	}
	if !hasMethodOf || !hasTypeRef {
		t.Fatalf("expected both method_of and type_ref symbol edges, got %+v", goDetail.SymbolEdges)
	}
	if len(goDetail.FileEdges) == 0 {
		t.Fatalf("expected intra-component Go file edge from runner.go -> types.go")
	}

	goDetail2, err := BuildCodebaseComponentDetail(ctx, ComponentDetailOptions{
		RepoRoot:    dir,
		Rev:         headSHA,
		ComponentID: "internal/engine",
	})
	if err != nil {
		t.Fatalf("second BuildCodebaseComponentDetail: %v", err)
	}
	if !goDetail2.CacheHit {
		t.Fatalf("expected cache_hit=true on repeated identical tree_sha query")
	}

	rsDetail, err := BuildCodebaseComponentDetail(ctx, ComponentDetailOptions{
		RepoRoot:    dir,
		Rev:         headSHA,
		ComponentID: "src/kernel",
	})
	if err != nil {
		t.Fatalf("BuildCodebaseComponentDetail(src/kernel): %v", err)
	}
	rsSyms := map[string]CodebaseSymbolNode{}
	for _, f := range rsDetail.Files {
		for _, s := range f.Symbols {
			rsSyms[s.Name] = s
		}
	}
	for _, want := range []string{"CustodyGate", "LedgerStore", "StoreMode", "verify"} {
		if _, ok := rsSyms[want]; !ok {
			t.Fatalf("missing Rust symbol %q in %+v", want, rsSyms)
		}
	}
	hasImplEdge := false
	for _, se := range rsDetail.SymbolEdges {
		if se.Kind == "implements" && se.Basis == "static_syntax_declaration" {
			hasImplEdge = true
		}
	}
	if !hasImplEdge {
		t.Fatalf("expected Rust implements static_syntax_declaration edge, got %+v", rsDetail.SymbolEdges)
	}
	if len(rsDetail.FileEdges) == 0 {
		t.Fatalf("expected Rust file edge from store.rs -> traits.rs")
	}

	tsDetail, err := BuildCodebaseComponentDetail(ctx, ComponentDetailOptions{
		RepoRoot:    dir,
		Rev:         headSHA,
		ComponentID: "web",
	})
	if err != nil {
		t.Fatalf("BuildCodebaseComponentDetail(web): %v", err)
	}
	if tsDetail.TotalSymbols < 3 || len(tsDetail.FileEdges) == 0 {
		t.Fatalf("expected TS symbols & relative import file edge, got syms=%d fileEdges=%+v", tsDetail.TotalSymbols, tsDetail.FileEdges)
	}

	mdDetail, err := BuildCodebaseComponentDetail(ctx, ComponentDetailOptions{
		RepoRoot:    dir,
		Rev:         headSHA,
		ComponentID: ".decapod/managed/specs",
	})
	if err != nil {
		t.Fatalf("BuildCodebaseComponentDetail(specs): %v", err)
	}
	mdNames := map[string]bool{}
	for _, f := range mdDetail.Files {
		for _, s := range f.Symbols {
			mdNames[s.Name] = true
		}
	}
	if !mdNames["Product Intent"] || !mdNames["Core Boundaries"] || !mdNames["Mineral Engine"] {
		t.Fatalf("missing expected markdown headings: %+v", mdNames)
	}
	if mdNames["Fake Fenced Heading"] {
		t.Fatalf("fenced markdown heading should have been ignored!")
	}
	if len(mdDetail.FileEdges) == 0 {
		t.Fatalf("expected spec_ref edge from INTENT.md -> ARCHITECTURE.md")
	}
}
