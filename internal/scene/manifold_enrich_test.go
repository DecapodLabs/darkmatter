package scene

import (
	"testing"

	"github.com/DecapodLabs/darkmatter/internal/manifold"
)

func TestEnrichWithManifold_PreservesAuthorityAndSameRepoBoundaries(t *testing.T) {
	sc := FixtureScene()
	repoScope := sc.Source.RepoScope

	specKey := RecordKey{Kind: "spec_doc", RepoScope: repoScope, ID: ".decapod/managed/specs/ARCHITECTURE.md"}
	sc.Entities = append(sc.Entities, SceneEntity{
		Key:         specKey,
		CanonicalID: specKey.CanonicalID(),
		Label:       "ARCHITECTURE.md",
		Stratum:     StratumSeed,
		Authority:   AuthorityAuthoredInput,
		Coverage:    CoverageObserved,
		Provenance: ProvenanceRef{
			Carrier:        "git_tracked_markdown",
			SourceLocation: ".decapod/managed/specs/ARCHITECTURE.md",
		},
	})

	m := &manifold.ManifoldResponse{
		DefaultBranch: "main",
		SelectedRev:   "abcdef1234567890",
		Components: []manifold.ComponentNode{
			{
				ID:            "internal/core",
				Label:         "internal/core",
				Layer:         "domain",
				NodeKind:      "component",
				Language:      "go",
				PresentAtRev:  true,
				StatusAtRev:   "epicenter",
				FileCount:     12,
				ApproxLines:   2400,
				Mass:          4.2,
				SpecCitations: []string{".decapod/managed/specs/ARCHITECTURE.md"},
			},
			{
				ID:           "internal/api",
				Label:        "internal/api",
				Layer:        "interface",
				NodeKind:     "interface",
				Language:     "go",
				PresentAtRev: true,
				StatusAtRev:  "unchanged",
				FileCount:    6,
				ApproxLines:  900,
				Mass:         2.5,
			},
			{
				ID:           "removed/ghost",
				Label:        "removed/ghost",
				Layer:        "domain",
				PresentAtRev: false,
			},
		},
		Edges: []manifold.RelationshipEdge{
			{
				ID:            "e1",
				From:          "internal/api",
				To:            "internal/core",
				Kind:          "import",
				Recorded:      true,
				EvidenceCount: 3,
			},
		},
	}

	EnrichWithManifold(&sc, m)

	foundCore := false
	foundAPI := false
	for _, e := range sc.Entities {
		if e.Key.Kind == "source_component" {
			if e.Key.RepoScope != repoScope {
				t.Fatalf("cross-repo leak: got %q want %q", e.Key.RepoScope, repoScope)
			}
			if e.Authority != AuthorityArtifactRef {
				t.Fatalf("source_component authority must be artifact_ref, got %q", e.Authority)
			}
			if e.Stratum != StratumLivingObject {
				t.Fatalf("source_component stratum must be living_object, got %q", e.Stratum)
			}
			if e.Key.ID == "removed/ghost" {
				t.Fatalf("non-present ghost component must not be added")
			}
			if e.Key.ID == "internal/core" {
				foundCore = true
			}
			if e.Key.ID == "internal/api" {
				foundAPI = true
			}
		}
	}
	if !foundCore || !foundAPI {
		t.Fatalf("expected both present source components (core=%v, api=%v)", foundCore, foundAPI)
	}

	foundSourceDep := false
	foundSpecGov := false
	for _, ed := range sc.Edges {
		if ed.EdgeKind == "source_depends_on" && ed.FromKey.ID == "internal/api" && ed.ToKey.ID == "internal/core" {
			foundSourceDep = true
		}
		if ed.EdgeKind == "spec_governs_component" && ed.ToKey.ID == "internal/core" {
			foundSpecGov = true
		}
	}
	if !foundSourceDep {
		t.Fatalf("expected source_depends_on edge between internal/api and internal/core")
	}
	if !foundSpecGov {
		t.Fatalf("expected spec_governs_component edge from ARCHITECTURE.md to internal/core")
	}

	foundCol := false
	for _, c := range sc.Collections {
		if c.Table == "git_source_components" && c.ReturnedRows == 2 {
			foundCol = true
		}
	}
	if !foundCol {
		t.Fatalf("expected git_source_components collection coverage entry")
	}
}
