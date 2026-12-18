package scene

import (
	"context"
	"strconv"
	"strings"

	"github.com/DecapodLabs/darkmatter/internal/localgit"
	"github.com/DecapodLabs/darkmatter/internal/snapshot"
)

type SceneWorkspaceExplorer struct {
	snapshot.WorkspaceExplorer
	RepoScope     string       `json:"repo_scope"`
	TenantScope   string       `json:"tenant_scope,omitempty"`
	SceneSubjects []SubjectRef `json:"scene_subjects"`
	SceneLinked   bool         `json:"scene_linked"`
	SceneNotice   string       `json:"scene_notice,omitempty"`
}

func BuildSceneWorkspaceExplorer(
	ctx context.Context,
	opts localgit.ObserveWorkspaceOptions,
	snap *snapshot.Snapshot,
	sc *Scene,
) (SceneWorkspaceExplorer, error) {
	exp, err := snapshot.BuildWorkspaceExplorer(ctx, opts, snap)
	if err != nil {
		return SceneWorkspaceExplorer{}, err
	}
	return AttachSceneContext(exp, sc), nil
}

func AttachSceneContext(exp snapshot.WorkspaceExplorer, sc *Scene) SceneWorkspaceExplorer {
	out := SceneWorkspaceExplorer{
		WorkspaceExplorer: exp,
		RepoScope:         exp.Repository,
		SceneSubjects:     []SubjectRef{},
		SceneLinked:       sc != nil && sc.SchemaVersion != "",
	}
	if sc == nil {
		return out
	}
	if sc.Source.RepoScope != "" {
		out.RepoScope = sc.Source.RepoScope
	}
	out.TenantScope = sc.Source.TenantScope

	selectedBranch := strings.TrimSpace(exp.RawSource.SelectedWorktree.Branch)
	selectedWT := strings.TrimSpace(exp.RawSource.SelectedWorktree.ID)
	seen := map[string]bool{}
	appendEntity := func(ent SceneEntity) {
		if ent.CanonicalID == "" || seen[ent.CanonicalID] || len(out.SceneSubjects) >= 64 {
			return
		}
		seen[ent.CanonicalID] = true
		rev := ""
		if ent.Revision != nil {
			rev = strconv.FormatInt(*ent.Revision, 10)
		}
		observedAt := ent.UpdatedAt
		if observedAt == "" {
			observedAt = sc.GeneratedAt
		}
		out.SceneSubjects = append(out.SceneSubjects, SubjectRef{
			RepoScope:     ent.Key.RepoScope,
			TenantScope:   sc.Source.TenantScope,
			EntityKind:    ent.Key.Kind,
			EntityID:      ent.Key.ID,
			CanonicalID:   ent.CanonicalID,
			Revision:      rev,
			Provenance:    ent.Provenance,
			Freshness:     ent.Coverage,
			ObservedAt:    observedAt,
			Authority:     ent.Authority,
			SelectionOnly: true,
		})
	}

	for _, ent := range sc.Entities {
		switch ent.Key.Kind {
		case "authoring_binding", "workspace":
			if selectedBranch != "" && strings.EqualFold(strings.TrimSpace(ent.Subtitle), selectedBranch) ||
				selectedWT != "" && strings.Contains(ent.Key.ID, selectedWT) ||
				len(out.SceneSubjects) < 12 {
				appendEntity(ent)
			}
		case "task", "obligation", "task_verification", "proof_event":
			if len(out.SceneSubjects) < 32 {
				appendEntity(ent)
			}
		}
	}

	if len(out.Interpretations.SemanticOutcomes) == 0 && len(sc.Entities) > 0 {
		for _, ent := range sc.Entities {
			if ent.Key.Kind != "task" && ent.Key.Kind != "obligation" {
				continue
			}
			if len(out.Interpretations.SemanticOutcomes) >= 16 {
				break
			}
			intentAnchor := ""
			if ent.TaskCustody != nil {
				intentAnchor = ent.TaskCustody.IntentAnchor
			}
			out.Interpretations.SemanticOutcomes = append(out.Interpretations.SemanticOutcomes, snapshot.ExplorerSemanticOutcome{
				Authority:    snapshot.AuthorityPresentationInterpretation,
				CapsuleID:    ent.CanonicalID,
				Title:        ent.Label,
				State:        ent.EpistemicState,
				IntentAnchor: intentAnchor,
				TaskIDs:      []string{ent.Key.ID},
				WorkspaceIDs: []string{},
				ProofIDs:     []string{},
				Components:   []string{},
			})
		}
	}
	return out
}

func FixtureSceneWorkspaceExplorer(worktree, baseline, stateFilter, inspectPath string, includePatch bool, current *Scene) SceneWorkspaceExplorer {
	exp := snapshot.FixtureWorkspaceExplorer(worktree, baseline, stateFilter, inspectPath, includePatch)
	return AttachSceneContext(exp, current)
}
