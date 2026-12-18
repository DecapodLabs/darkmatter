package server

import (
	"net/http"
	"strings"

	"github.com/DecapodLabs/darkmatter/internal/manifold"
	"github.com/DecapodLabs/darkmatter/internal/scene"
	"github.com/DecapodLabs/darkmatter/internal/snapshot"
)

func isValidEvolutionMapIDParam(raw string) bool {
	if len(raw) > 256 || strings.Contains(raw, "..") {
		return false
	}
	for _, r := range raw {
		if r < 0x20 || r == 0x7f {
			return false
		}
	}
	return true
}

func parseEvolutionMapFilterParams(r *http.Request) (snapshot.EvolutionMapFilter, int, string, string) {
	q := r.URL.Query()

	capsuleID := strings.TrimSpace(q.Get("capsule"))
	if capsuleID != "" && !isValidEvolutionMapIDParam(capsuleID) {
		return snapshot.EvolutionMapFilter{}, http.StatusBadRequest, "invalid_capsule_id", "Invalid capsule identifier."
	}

	focusID := strings.TrimSpace(q.Get("focus"))
	if focusID != "" && !isValidEvolutionMapIDParam(focusID) {
		return snapshot.EvolutionMapFilter{}, http.StatusBadRequest, "invalid_focus_id", "Invalid focus identifier."
	}

	var relKinds []string
	if rawRel := strings.TrimSpace(q.Get("relation_kind")); rawRel != "" {
		parts := strings.Split(rawRel, ",")
		for _, p := range parts {
			kind := strings.TrimSpace(strings.ToLower(p))
			if kind == "" || !snapshot.IsValidEvolutionMapRelationKind(kind) {
				return snapshot.EvolutionMapFilter{}, http.StatusBadRequest, "invalid_relation_kind",
					"relation_kind must be one or more of: architecture, behavior, dependency, ownership, requirement, evidence."
			}
			relKinds = append(relKinds, kind)
		}
	}

	return snapshot.EvolutionMapFilter{
		CapsuleID:     capsuleID,
		RelationKinds: relKinds,
		FocusID:       focusID,
	}, http.StatusOK, "", ""
}

func writeEvolutionMapResponse(w http.ResponseWriter, r *http.Request, base *snapshot.EvolutionMapProjection, filter snapshot.EvolutionMapFilter) {
	w.Header().Set("Cache-Control", "no-store")
	if base == nil {
		writeJSONError(w, http.StatusNotFound, "evolution_map_unavailable", "Evolution map projection is unavailable.")
		return
	}
	filtered, capFound, focusFound := snapshot.FilterEvolutionMap(base, filter)
	if !capFound {
		writeJSONError(w, http.StatusNotFound, "capsule_not_found", "Requested evolution capsule was not found in the observed map.")
		return
	}
	if !focusFound {
		writeJSONError(w, http.StatusNotFound, "focus_not_found", "Requested focus target was not found in the observed map.")
		return
	}
	if r.Method == http.MethodHead {
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		w.WriteHeader(http.StatusOK)
		return
	}
	writeJSON(w, http.StatusOK, filtered)
}

func serveEvolutionMapV1(w http.ResponseWriter, r *http.Request, provider SnapshotProvider, manifoldEngine *manifold.Engine) {
	w.Header().Set("Cache-Control", "no-store")
	repoID := strings.TrimSpace(r.URL.Query().Get("repo"))
	if repoID != "" && !safeRepoIDPattern.MatchString(repoID) {
		writeJSONError(w, http.StatusBadRequest, "invalid_repository_id", "Invalid repository identifier.")
		return
	}
	filter, fStatus, fCode, fMsg := parseEvolutionMapFilterParams(r)
	if fStatus != http.StatusOK {
		writeJSONError(w, fStatus, fCode, fMsg)
		return
	}

	var snap snapshot.Snapshot
	if mp, ok := provider.(MultiRepoProvider); ok {
		s, found, err := mp.ReadRepositorySnapshot(r.Context(), repoID)
		if !found {
			writeJSONError(w, http.StatusNotFound, "repository_not_found", "Requested repository was not discovered.")
			return
		}
		if err != nil && s.SchemaVersion == "" {
			s = snapshot.DisconnectedSnapshot(repoID, "Read-only snapshot temporarily unavailable.")
		}
		snap = s
	} else {
		if !isDefaultRepository(repoID) {
			writeJSONError(w, http.StatusNotFound, "repository_not_found", "Requested repository was not discovered.")
			return
		}
		if provider == nil {
			snap = snapshot.DisconnectedSnapshot("unconnected", "No read-only repository provider is configured.")
		} else {
			s, err := provider.ReadSnapshot(r.Context())
			if err != nil && s.SchemaVersion == "" {
				s = snapshot.DisconnectedSnapshot("unconnected", "Read-only snapshot temporarily unavailable.")
			}
			snap = s
		}
	}

	snap.Source.ReadOnly = true
	if snap.EvolutionMap == nil {
		snap.BuildEvolutionMap()
	}

	if manifoldEngine != nil && provider != nil && provider.Mode() != "fixture" {
		if resolver, ok := provider.(ManifoldRepoResolver); ok {
			if repoRoot, found := resolver.ResolveRepoRoot(repoID); found && repoRoot != "" {
				if mResp, mErr := manifoldEngine.BuildManifold(r.Context(), manifold.ManifoldOptions{
					RepoID:   repoID,
					RepoRoot: repoRoot,
					Limit:    8,
				}); mErr == nil {
					scene.EnrichSnapshotEvolutionMapWithManifold(snap.EvolutionMap, &mResp)
				}
			}
		}
	}

	writeEvolutionMapResponse(w, r, snap.EvolutionMap, filter)
}

func serveSceneEvolutionMapV1(w http.ResponseWriter, r *http.Request, provider SnapshotProvider, manifoldEngine *manifold.Engine, sceneCache *sceneObservationCache) {
	w.Header().Set("Cache-Control", "no-store")
	filter, fStatus, fCode, fMsg := parseEvolutionMapFilterParams(r)
	if fStatus != http.StatusOK {
		writeJSONError(w, fStatus, fCode, fMsg)
		return
	}
	_, sc, status, errCode, errMsg := readSceneForRequest(r.Context(), r, provider, manifoldEngine, sceneCache)
	if status != http.StatusOK {
		writeJSONError(w, status, errCode, errMsg)
		return
	}
	em := sc.EvolutionMap
	if em == nil {
		em = scene.BuildEvolutionMap(&sc)
	}
	writeEvolutionMapResponse(w, r, em, filter)
}
