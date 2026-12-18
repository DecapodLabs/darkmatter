package server

import (
	"net/http"
	"strconv"
	"strings"

	"github.com/DecapodLabs/darkmatter/internal/manifold"
	"github.com/DecapodLabs/darkmatter/internal/scene"
	"github.com/DecapodLabs/darkmatter/internal/snapshot"
)

const maxIntentCoverageRowsLimit = 2000

type intentCoverageQueryParams struct {
	State      string
	Obligation string
	MaxRows    int
}

func parseIntentCoverageQueryParams(r *http.Request) (intentCoverageQueryParams, string, string) {
	q := r.URL.Query()
	state := strings.ToLower(strings.TrimSpace(q.Get("state")))
	if !snapshot.IsValidIntentCoverageState(state) {
		return intentCoverageQueryParams{}, "invalid_state_filter", "State filter must be one of the canonical intent coverage states, 'unproven', or 'all'."
	}

	obligation := strings.TrimSpace(q.Get("obligation"))
	if obligation != "" && !isValidObligationParam(obligation) {
		return intentCoverageQueryParams{}, "invalid_obligation_id", "Invalid obligation identifier."
	}

	maxRows := 0
	if rawMax := strings.TrimSpace(q.Get("max_rows")); rawMax != "" {
		parsed, err := strconv.Atoi(rawMax)
		if err != nil || parsed < 1 || parsed > maxIntentCoverageRowsLimit {
			return intentCoverageQueryParams{}, "invalid_max_rows", "max_rows must be an integer between 1 and 2000."
		}
		maxRows = parsed
	}

	return intentCoverageQueryParams{
		State:      state,
		Obligation: obligation,
		MaxRows:    maxRows,
	}, "", ""
}

func isValidObligationParam(raw string) bool {
	if len(raw) == 0 || len(raw) > 256 || strings.Contains(raw, "..") {
		return false
	}
	for _, r := range raw {
		if r < 0x20 || r == 0x7f {
			return false
		}
	}
	return true
}

func applyIntentCoverageParams(proj snapshot.IntentCoverageProjection, params intentCoverageQueryParams) snapshot.IntentCoverageProjection {
	proj.ReadOnly = true
	proj = proj.Filter(params.State, params.Obligation)
	if params.MaxRows > 0 {
		proj = proj.Compress(params.MaxRows)
	}
	return proj
}

func writeIntentCoverageResponse(w http.ResponseWriter, r *http.Request, proj snapshot.IntentCoverageProjection) {
	w.Header().Set("Cache-Control", "no-store")
	if r.Method == http.MethodHead {
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		w.WriteHeader(http.StatusOK)
		return
	}
	writeJSON(w, http.StatusOK, proj)
}

func serveIntentCoverageV1(w http.ResponseWriter, r *http.Request, provider SnapshotProvider) {
	w.Header().Set("Cache-Control", "no-store")
	repoID := strings.TrimSpace(r.URL.Query().Get("repo"))
	if repoID != "" && !safeRepoIDPattern.MatchString(repoID) {
		writeJSONError(w, http.StatusBadRequest, "invalid_repository_id", "Invalid repository identifier.")
		return
	}
	params, errCode, errMsg := parseIntentCoverageQueryParams(r)
	if errCode != "" {
		writeJSONError(w, http.StatusBadRequest, errCode, errMsg)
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
			snap = snapshot.DisconnectedSnapshot("unconnected", "")
		} else {
			s, err := provider.ReadSnapshot(r.Context())
			if err != nil && s.SchemaVersion == "" {
				s = snapshot.DisconnectedSnapshot("unconnected", "Read-only snapshot temporarily unavailable.")
			}
			snap = s
		}
	}

	snap.Source.ReadOnly = true
	if snap.IntentCoverage == nil {
		snap.BuildIntentCoverage()
	}
	proj := applyIntentCoverageParams(*snap.IntentCoverage, params)
	writeIntentCoverageResponse(w, r, proj)
}

func serveSceneIntentCoverageV1(w http.ResponseWriter, r *http.Request, provider SnapshotProvider, manifoldEngine *manifold.Engine, sceneCache *sceneObservationCache) {
	w.Header().Set("Cache-Control", "no-store")
	params, errCode, errMsg := parseIntentCoverageQueryParams(r)
	if errCode != "" {
		writeJSONError(w, http.StatusBadRequest, errCode, errMsg)
		return
	}

	_, sc, status, sCode, sMsg := readSceneForRequest(r.Context(), r, provider, manifoldEngine, sceneCache)
	if status != http.StatusOK {
		writeJSONError(w, status, sCode, sMsg)
		return
	}

	cov := sc.IntentCoverage
	if cov == nil {
		cov = scene.BuildSceneIntentCoverage(sc)
	}
	proj := applyIntentCoverageParams(*cov, params)
	writeIntentCoverageResponse(w, r, proj)
}
