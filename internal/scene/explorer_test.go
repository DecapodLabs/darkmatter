package scene

import (
	"testing"

	"github.com/DecapodLabs/darkmatter/internal/snapshot"
)

func TestFixtureSceneWorkspaceExplorerAttachesSubjectsAndPreservesAuthority(t *testing.T) {
	sc := FixtureScene()
	sc.Source.TenantScope = "tenant-test"
	resp := FixtureSceneWorkspaceExplorer("", "", "", "internal/snapshot/workspace_explorer.go", false, &sc)

	if resp.SchemaVersion != snapshot.WorkspaceExplorerSchema {
		t.Fatalf("expected schema %q, got %q", snapshot.WorkspaceExplorerSchema, resp.SchemaVersion)
	}
	if !resp.SceneLinked {
		t.Fatalf("expected scene_linked=true")
	}
	if resp.TenantScope != "tenant-test" {
		t.Fatalf("expected tenant_scope=tenant-test, got %q", resp.TenantScope)
	}
	if len(resp.SceneSubjects) == 0 {
		t.Fatalf("expected linked scene_subjects")
	}
	for _, subj := range resp.SceneSubjects {
		if !subj.SelectionOnly {
			t.Fatalf("scene subject %s must remain selection_only=true", subj.CanonicalID)
		}
	}
	if resp.RawSource.Authority != snapshot.AuthorityRawObservedSource {
		t.Fatalf("expected raw_source authority=%q, got %q", snapshot.AuthorityRawObservedSource, resp.RawSource.Authority)
	}
	if resp.RawSource.FileAudit == nil || resp.RawSource.FileAudit.PatchIncluded {
		t.Fatalf("expected file audit without default patch")
	}
}
