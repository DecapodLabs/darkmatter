package server

import (
	"errors"
	"net/http"
	"strings"

	"github.com/DecapodLabs/darkmatter/internal/localgit"
	"github.com/DecapodLabs/darkmatter/internal/snapshot"
)

func serveEvolutionCapsules(w http.ResponseWriter, r *http.Request, provider SnapshotProvider) {
	w.Header().Set("Cache-Control", "no-store")

	repoID := strings.TrimSpace(r.URL.Query().Get("repo"))
	if repoID != "" && !safeRepoIDPattern.MatchString(repoID) {
		writeJSONError(w, http.StatusBadRequest, "invalid_repository_id", "Invalid repository identifier.")
		return
	}

	baselineRef := strings.TrimSpace(r.URL.Query().Get("baseline_ref"))
	if !localgit.ValidateBaselineRef(baselineRef) {
		writeJSONError(w, http.StatusBadRequest, "invalid_baseline_ref", "Invalid baseline_ref parameter.")
		return
	}

	var snap snapshot.Snapshot
	if mp, ok := provider.(MultiRepoProvider); ok {
		loaded, found, err := mp.ReadRepositorySnapshot(r.Context(), repoID)
		if !found {
			writeJSONError(w, http.StatusNotFound, "repository_not_found", "Requested repository was not discovered.")
			return
		}
		if err != nil && loaded.SchemaVersion == "" {
			loaded = snapshot.DisconnectedSnapshot(repoID, "Read-only snapshot temporarily unavailable.")
		}
		snap = loaded
	} else {
		if !isDefaultRepository(repoID) {
			writeJSONError(w, http.StatusNotFound, "repository_not_found", "Requested repository was not discovered.")
			return
		}
		if provider == nil {
			snap = snapshot.DisconnectedSnapshot("unconnected", "")
		} else {
			loaded, err := provider.ReadSnapshot(r.Context())
			if err != nil && loaded.SchemaVersion == "" {
				loaded = snapshot.DisconnectedSnapshot("unconnected", "Read-only snapshot temporarily unavailable.")
			}
			snap = loaded
		}
	}
	snap.Source.ReadOnly = true

	var proj snapshot.LiveEvolutionCapsuleProjection
	if resolver, ok := provider.(ManifoldRepoResolver); ok && provider != nil {
		if repoRoot, found := resolver.ResolveRepoRoot(repoID); found && repoRoot != "" {
			obs, err := localgit.ObserveLiveWorkspace(r.Context(), repoRoot, baselineRef)
			if err != nil {
				switch {
				case errors.Is(err, localgit.ErrInvalidBaselineRef):
					writeJSONError(w, http.StatusBadRequest, "invalid_baseline_ref", "Invalid baseline_ref parameter.")
					return
				case errors.Is(err, localgit.ErrBaselineNotFound):
					writeJSONError(w, http.StatusNotFound, "baseline_not_found", "Requested baseline_ref could not be resolved in this repository.")
					return
				default:
					if baselineRef != "" {
						writeJSONError(w, http.StatusNotFound, "baseline_not_found", "Unable to resolve requested baseline_ref because local Git metadata is unavailable.")
						return
					}
					proj = snapshot.BuildDegradedLiveEvolutionCapsules(snap, "Local Git metadata is unavailable for live workspace comparison.")
				}
			} else {
				proj = snapshot.BuildLiveEvolutionCapsules(snap, obs)
			}
			writeEvolutionCapsulesResponse(w, r, proj)
			return
		}
	}

	if baselineRef != "" {
		writeJSONError(w, http.StatusNotFound, "baseline_not_found", "Explicit baseline selection requires a local Git repository provider.")
		return
	}
	proj = snapshot.BuildDegradedLiveEvolutionCapsules(snap, "Live Git worktree comparison requires a local Git repository provider.")
	writeEvolutionCapsulesResponse(w, r, proj)
}

func writeEvolutionCapsulesResponse(w http.ResponseWriter, r *http.Request, proj snapshot.LiveEvolutionCapsuleProjection) {
	w.Header().Set("Cache-Control", "no-store")
	if r.Method == http.MethodHead {
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		w.WriteHeader(http.StatusOK)
		return
	}
	writeJSON(w, http.StatusOK, proj)
}
