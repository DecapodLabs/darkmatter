package investigations

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/DecapodLabs/darkmatter/internal/manifold"
)

const WorkspaceViewSchema = "darkmatter.workspace.investigation.v1"

type WorkspaceView struct {
	SchemaVersion string            `json:"schemaVersion"`
	Theme         string            `json:"theme"`
	ActivePaneID  string            `json:"activePaneId"`
	Panes         []WorkspacePane   `json:"panes"`
	Slices        []json.RawMessage `json:"slices"`
	Selected      *WorkspaceSubject `json:"selectedSubject,omitempty"`
}

type WorkspaceComparison struct {
	TreeSHA   string `json:"treeSha"`
	SHA       string `json:"sha"`
	ParentSHA string `json:"parentSha"`
	Path      string `json:"path"`
	Offset    int    `json:"offset"`
	Side      string `json:"side"`
	Number    int    `json:"number"`
	File      string `json:"file"`
}

type WorkspacePane struct {
	Comparison       *WorkspaceComparison       `json:"comparison,omitempty"`
	PaneID           string                     `json:"paneId"`
	SliceID          string                     `json:"sliceId"`
	Representation   string                     `json:"representation"`
	EpochID          *string                    `json:"epochId"`
	FieldID          string                     `json:"fieldId"`
	Camera           *CameraPose                `json:"camera,omitempty"`
	InspectionFrames []WorkspaceObjectFrame     `json:"inspectionFrames,omitempty"`
	SourceReturn     *WorkspaceSourceReturn     `json:"sourceReturn,omitempty"`
	ExperimentReturn *WorkspaceExperimentReturn `json:"experimentReturn,omitempty"`
}

type WorkspaceObjectFrame struct {
	ComponentID string     `json:"componentId"`
	RepoKey     string     `json:"repoKey"`
	Revision    string     `json:"revision"`
	SliceID     string     `json:"sliceId"`
	Offset      [3]float64 `json:"offset"`
	Yaw         float64    `json:"yaw"`
}

type WorkspaceSubject struct {
	Kind          string                 `json:"kind"`
	ID            string                 `json:"id"`
	PaneID        string                 `json:"paneId"`
	SubjectRefs   []string               `json:"subjectRefs,omitempty"`
	EvidenceRefs  []string               `json:"evidenceRefs,omitempty"`
	SourceRev     string                 `json:"sourceRev,omitempty"`
	GovernanceRev string                 `json:"governanceRev,omitempty"`
	Source        *WorkspaceSourceAnchor `json:"source,omitempty"`
}

type WorkspaceSourceAnchor struct {
	ComponentID string `json:"componentId"`
	Path        string `json:"path"`
	Line        int    `json:"line"`
	SymbolName  string `json:"symbolName,omitempty"`
	SymbolKind  string `json:"symbolKind,omitempty"`
}

type WorkspaceSourceReturn struct {
	PaneID   string `json:"paneId"`
	SliceID  string `json:"sliceId"`
	Revision string `json:"revision"`
	RecordID string `json:"recordId"`
}

type WorkspaceExperimentReturn struct {
	PaneID      string `json:"paneId"`
	SliceID     string `json:"sliceId"`
	Revision    string `json:"revision"`
	RecordID    string `json:"recordId,omitempty"`
	SubjectKind string `json:"subjectKind,omitempty"`
	SubjectID   string `json:"subjectId,omitempty"`
}

func validateWorkspaceView(view *WorkspaceView) error {
	invalid := fmt.Errorf("%w: invalid or oversized Workspace state", ErrInvalidInvestigation)
	if view.SchemaVersion != WorkspaceViewSchema || len(view.Panes) < 1 || len(view.Panes) > 3 ||
		len(view.Slices) < 1 || len(view.Slices) > 32 || (view.Theme != "dark" && view.Theme != "light") {
		return invalid
	}
	slices := make(map[string]bool, len(view.Slices))
	for _, raw := range view.Slices {
		var slice struct {
			ID     string          `json:"id"`
			Recipe json.RawMessage `json:"recipe"`
		}
		if json.Unmarshal(raw, &slice) != nil || ValidateID(slice.ID) != nil || slices[slice.ID] ||
			len(slice.Recipe) == 0 || slice.Recipe[0] != '{' {
			return invalid
		}
		slices[slice.ID] = true
	}
	panes := make(map[string]WorkspacePane, len(view.Panes))
	for _, pane := range view.Panes {
		if ValidateID(pane.PaneID) != nil || panes[pane.PaneID].PaneID != "" || !slices[pane.SliceID] ||
			pane.Representation == "" || len(pane.Representation) > 32 || len(pane.FieldID) > 64 ||
			(pane.EpochID != nil && (len(*pane.EpochID) == 0 || len(*pane.EpochID) > 200)) ||
			len(pane.InspectionFrames) > 16 {
			return invalid
		}
		panes[pane.PaneID] = pane
	}
	if panes[view.ActivePaneID].PaneID == "" {
		return invalid
	}
	for _, pane := range view.Panes {
		if c := pane.Comparison; c != nil {
			if pane.Representation != "source" || !fullHexSHAPattern.MatchString(c.SHA) || !fullHexSHAPattern.MatchString(c.TreeSHA) ||
				(c.ParentSHA != "" && !fullHexSHAPattern.MatchString(c.ParentSHA)) || c.SHA == c.ParentSHA ||
				c.Offset < 0 || c.Offset > 4<<20 || c.Offset%200 != 0 || (c.Side != "old" && c.Side != "new") ||
				c.Number < 1 || c.Number > 10000000 || manifold.ValidateWorkspacePath(c.File) != nil ||
				(c.Path != "" && manifold.ValidateWorkspacePath(c.Path) != nil) {
				return invalid
			}
		}
		if origin := pane.SourceReturn; origin != nil {
			parent := panes[origin.PaneID]
			if pane.Representation != "source" || parent.PaneID == "" || parent.PaneID == pane.PaneID ||
				parent.Representation == "source" || parent.SliceID != origin.SliceID ||
				!fullHexSHAPattern.MatchString(origin.Revision) || len(origin.RecordID) == 0 || len(origin.RecordID) > 1024 {
				return invalid
			}
		}
		if origin := pane.ExperimentReturn; origin != nil {
			parent := panes[origin.PaneID]
			if pane.Representation != "matrix" || parent.PaneID == "" || parent.PaneID == pane.PaneID ||
				parent.SliceID != origin.SliceID || pane.SliceID == origin.SliceID || pane.EpochID == nil ||
				parent.EpochID == nil || *pane.EpochID != *parent.EpochID || !fullHexSHAPattern.MatchString(origin.Revision) {
				return invalid
			}
			switch origin.SubjectKind {
			case "":
				if origin.SubjectID != "" || origin.RecordID != "" {
					return invalid
				}
			case "matrix_cell", "dependency_edge", "scc_cycle", "component_node":
				if len(origin.SubjectID) == 0 || len(origin.SubjectID) > 1024 ||
					len(origin.RecordID) == 0 || len(origin.RecordID) > 1024 {
					return invalid
				}
			default:
				return invalid
			}
		}
	}
	if selected := view.Selected; selected != nil {
		pane := panes[selected.PaneID]
		if pane.PaneID == "" || len(selected.Kind) == 0 || len(selected.Kind) > 64 ||
			len(selected.ID) == 0 || len(selected.ID) > 1024 || len(selected.SubjectRefs) > 64 ||
			len(selected.EvidenceRefs) > 64 {
			return invalid
		}
		if source := selected.Source; source != nil {
			if pane.Representation != "source" || !fullHexSHAPattern.MatchString(selected.SourceRev) ||
				!manifold.ValidateComponentParam(source.ComponentID) || manifold.ValidateWorkspacePath(source.Path) != nil ||
				source.Line < 1 || source.Line > 10_000_000 {
				return invalid
			}
			switch selected.Kind {
			case "file_record":
				if source.SymbolName != "" || source.SymbolKind != "" {
					return invalid
				}
			case "symbol_record":
				if strings.TrimSpace(source.SymbolName) == "" || len(source.SymbolName) > 256 ||
					strings.TrimSpace(source.SymbolKind) == "" || len(source.SymbolKind) > 64 {
					return invalid
				}
			default:
				return invalid
			}
		}
	}
	raw, err := json.Marshal(view)
	if err != nil || len(raw) > 48*1024 {
		return invalid
	}
	return nil
}
