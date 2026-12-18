package investigations

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestSavedComparisonPreservesAndRequiresHistoricalTree(t *testing.T) {
	for _, tree := range []string{strings.Repeat("b", 40), "", "abc"} {
		row := map[string]any{"treeSha": tree, "sha": strings.Repeat("a", 40), "parentSha": strings.Repeat("c", 40),
			"side": "old", "number": 41, "file": "src/old.go", "offset": 200, "path": ""}
		raw, err := json.Marshal(row)
		if err != nil {
			t.Fatal(err)
		}
		var comparison WorkspaceComparison
		if err := json.Unmarshal(raw, &comparison); err != nil {
			t.Fatal(err)
		}
		view := &WorkspaceView{SchemaVersion: WorkspaceViewSchema, Theme: "dark", ActivePaneID: "pane_1",
			Panes:  []WorkspacePane{{PaneID: "pane_1", SliceID: "slice_repo", Representation: "source", Comparison: &comparison}},
			Slices: []json.RawMessage{json.RawMessage(`{"id":"slice_repo","recipe":{}}`)}}
		err = validateWorkspaceView(view)
		if len(tree) != 40 {
			if err == nil {
				t.Errorf("accepted tree %q", tree)
			}
			continue
		}
		if err != nil {
			t.Fatal(err)
		}
		out, err := json.Marshal(comparison)
		if err != nil || !strings.Contains(string(out), `"treeSha":"`+tree+`"`) {
			t.Errorf("lost comparison tree %s %v", out, err)
		}
	}
}
