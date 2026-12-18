package server

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strings"

	"github.com/DecapodLabs/darkmatter/internal/localgit"
	"github.com/DecapodLabs/darkmatter/internal/manifold"
	"github.com/DecapodLabs/darkmatter/internal/scene"
	"github.com/DecapodLabs/darkmatter/internal/snapshot"
)

type parsedExplorerQuery struct {
	RepoID       string
	WorktreeID   string
	BaselineRef  string
	StateFilter  string
	InspectPath  string
	IncludePatch bool
}

func parseExplorerQuery(r *http.Request) (parsedExplorerQuery, int, string, string) {
	q := r.URL.Query()
	repoID := strings.TrimSpace(q.Get("repo"))
	if repoID != "" && !safeRepoIDPattern.MatchString(repoID) {
		return parsedExplorerQuery{}, http.StatusBadRequest, "invalid_repository_id", "Invalid repository identifier."
	}
	worktree := strings.TrimSpace(q.Get("worktree"))
	if !localgit.ValidateWorktreeID(worktree) {
		return parsedExplorerQuery{}, http.StatusBadRequest, "invalid_worktree", "Invalid worktree identifier."
	}
	baseline := strings.TrimSpace(q.Get("baseline"))
	if !localgit.ValidateBaselineRef(baseline) {
		return parsedExplorerQuery{}, http.StatusBadRequest, "invalid_baseline", "Invalid baseline reference."
	}
	state := strings.TrimSpace(q.Get("state"))
	if !localgit.ValidateChangeStateFilter(state) {
		return parsedExplorerQuery{}, http.StatusBadRequest, "invalid_state", "State must be one of all, staged, unstaged, untracked, both_staged_and_unstaged, or deleted."
	}
	inspectPath := strings.TrimSpace(q.Get("path"))
	if inspectPath != "" {
		if !localgit.ValidateRepoRelativePath(inspectPath) {
			return parsedExplorerQuery{}, http.StatusBadRequest, "invalid_path", "Invalid repository-relative path."
		}
		if localgit.IsSensitivePath(inspectPath) {
			return parsedExplorerQuery{}, http.StatusForbidden, "sensitive_path_excluded", "Sensitive file content is excluded from read-only exploration."
		}
	}
	includePatchRaw := strings.TrimSpace(q.Get("include_patch"))
	includePatch := false
	switch strings.ToLower(includePatchRaw) {
	case "", "0", "false":
		includePatch = false
	case "1", "true":
		includePatch = true
	default:
		return parsedExplorerQuery{}, http.StatusBadRequest, "invalid_include_patch", "include_patch must be 0, 1, true, or false."
	}

	return parsedExplorerQuery{
		RepoID:       repoID,
		WorktreeID:   worktree,
		BaselineRef:  baseline,
		StateFilter:  state,
		InspectPath:  inspectPath,
		IncludePatch: includePatch,
	}, http.StatusOK, "", ""
}

func writeExplorerJSON(w http.ResponseWriter, r *http.Request, status int, payload any) {
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	if r.Method == http.MethodHead {
		return
	}
	_ = json.NewEncoder(w).Encode(payload)
}

func writeExplorerError(w http.ResponseWriter, r *http.Request, err error) {
	switch {
	case errors.Is(err, localgit.ErrInvalidWorktreeID):
		writeExplorerErrorBody(w, r, http.StatusBadRequest, "invalid_worktree", "Invalid worktree identifier.")
	case errors.Is(err, localgit.ErrWorktreeNotFound):
		writeExplorerErrorBody(w, r, http.StatusNotFound, "worktree_not_found", "Requested worktree was not discovered.")
	case errors.Is(err, localgit.ErrInvalidBaseline):
		writeExplorerErrorBody(w, r, http.StatusBadRequest, "invalid_baseline", "Invalid baseline reference.")
	case errors.Is(err, localgit.ErrBaselineNotFound):
		writeExplorerErrorBody(w, r, http.StatusNotFound, "baseline_not_found", "Requested baseline reference was not found.")
	case errors.Is(err, localgit.ErrInvalidState):
		writeExplorerErrorBody(w, r, http.StatusBadRequest, "invalid_state", "Invalid change state filter.")
	case errors.Is(err, localgit.ErrInvalidPath):
		writeExplorerErrorBody(w, r, http.StatusBadRequest, "invalid_path", "Invalid repository-relative path.")
	case errors.Is(err, localgit.ErrSensitivePath):
		writeExplorerErrorBody(w, r, http.StatusForbidden, "sensitive_path_excluded", "Sensitive file content is excluded from read-only exploration.")
	case errors.Is(err, localgit.ErrSymlinkRejected):
		writeExplorerErrorBody(w, r, http.StatusBadRequest, "symlink_rejected", "Symlink paths are rejected by the confined workspace reader.")
	default:
		writeExplorerErrorBody(w, r, http.StatusInternalServerError, "explorer_unavailable", "Unable to observe the selected workspace.")
	}
}

func writeExplorerErrorBody(w http.ResponseWriter, r *http.Request, status int, code, message string) {
	writeExplorerJSON(w, r, status, map[string]any{
		"error":   code,
		"message": message,
	})
}

func readOptionalSnapshotForExplorer(ctx context.Context, provider SnapshotProvider, repoID string) *snapshot.Snapshot {
	if provider == nil {
		return nil
	}
	if mp, ok := provider.(MultiRepoProvider); ok {
		snap, found, err := mp.ReadRepositorySnapshot(ctx, repoID)
		if found && (err == nil || snap.SchemaVersion != "") {
			return &snap
		}
		return nil
	}
	snap, err := provider.ReadSnapshot(ctx)
	if err == nil || snap.SchemaVersion != "" {
		return &snap
	}
	return nil
}

func serveExplorerV1(w http.ResponseWriter, r *http.Request, provider SnapshotProvider) {
	w.Header().Set("Cache-Control", "no-store")
	params, status, errCode, errMsg := parseExplorerQuery(r)
	if status != http.StatusOK {
		writeExplorerErrorBody(w, r, status, errCode, errMsg)
		return
	}
	repoRoot, isFixture, rStatus, rCode, rMsg := resolveCodebaseRepoRoot(r, provider)
	if rStatus != http.StatusOK {
		writeExplorerErrorBody(w, r, rStatus, rCode, rMsg)
		return
	}
	if isFixture {
		if params.WorktreeID != "" && params.WorktreeID != "main" && params.WorktreeID != "agent-explorer-wt" && params.WorktreeID != "agent/demo/todo-5-explorer" {
			writeExplorerErrorBody(w, r, http.StatusNotFound, "worktree_not_found", "Requested worktree was not discovered.")
			return
		}
		resp := snapshot.FixtureWorkspaceExplorer(params.WorktreeID, params.BaselineRef, params.StateFilter, params.InspectPath, params.IncludePatch)
		writeExplorerJSON(w, r, http.StatusOK, resp)
		return
	}

	snap := readOptionalSnapshotForExplorer(r.Context(), provider, params.RepoID)
	resp, err := snapshot.BuildWorkspaceExplorer(r.Context(), localgit.ObserveWorkspaceOptions{
		RepoRoot:     repoRoot,
		WorktreeID:   params.WorktreeID,
		BaselineRef:  params.BaselineRef,
		StateFilter:  params.StateFilter,
		InspectPath:  params.InspectPath,
		IncludePatch: params.IncludePatch,
	}, snap)
	if err != nil {
		writeExplorerError(w, r, err)
		return
	}
	writeExplorerJSON(w, r, http.StatusOK, resp)
}

func serveSceneExplorerV1(w http.ResponseWriter, r *http.Request, provider SnapshotProvider, manifoldEngine *manifold.Engine, sceneCache *sceneObservationCache) {
	w.Header().Set("Cache-Control", "no-store")
	params, status, errCode, errMsg := parseExplorerQuery(r)
	if status != http.StatusOK {
		writeExplorerErrorBody(w, r, status, errCode, errMsg)
		return
	}
	repoRoot, isFixture, rStatus, rCode, rMsg := resolveCodebaseRepoRoot(r, provider)
	if rStatus != http.StatusOK {
		writeExplorerErrorBody(w, r, rStatus, rCode, rMsg)
		return
	}
	if isFixture {
		if params.WorktreeID != "" && params.WorktreeID != "main" && params.WorktreeID != "agent-explorer-wt" && params.WorktreeID != "agent/demo/todo-5-explorer" {
			writeExplorerErrorBody(w, r, http.StatusNotFound, "worktree_not_found", "Requested worktree was not discovered.")
			return
		}
		fixScene := scene.FixtureScene()
		resp := scene.FixtureSceneWorkspaceExplorer(params.WorktreeID, params.BaselineRef, params.StateFilter, params.InspectPath, params.IncludePatch, &fixScene)
		writeExplorerJSON(w, r, http.StatusOK, resp)
		return
	}

	snap := readOptionalSnapshotForExplorer(r.Context(), provider, params.RepoID)
	var scPtr *scene.Scene
	if _, sc, scStatus, _, _ := readSceneForRequest(r.Context(), r, provider, manifoldEngine, sceneCache); scStatus == http.StatusOK {
		scCopy := sc
		scPtr = &scCopy
	}
	resp, err := scene.BuildSceneWorkspaceExplorer(r.Context(), localgit.ObserveWorkspaceOptions{
		RepoRoot:     repoRoot,
		WorktreeID:   params.WorktreeID,
		BaselineRef:  params.BaselineRef,
		StateFilter:  params.StateFilter,
		InspectPath:  params.InspectPath,
		IncludePatch: params.IncludePatch,
	}, snap, scPtr)
	if err != nil {
		writeExplorerError(w, r, err)
		return
	}
	writeExplorerJSON(w, r, http.StatusOK, resp)
}
