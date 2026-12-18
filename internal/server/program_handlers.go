package server

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"path/filepath"
	"strings"
	"time"

	"github.com/DecapodLabs/darkmatter/internal/manifold"
	"github.com/DecapodLabs/darkmatter/internal/programs"
)

const maxProgramRequestBytes = programs.MaxRecordBytes

type codebaseProgramRequest struct {
	Repository    string                    `json:"repository,omitempty"`
	Repo          string                    `json:"repo,omitempty"`
	Rev           string                    `json:"rev,omitempty"`
	CompareRev    string                    `json:"compare_rev,omitempty"`
	PinnedHeadSHA string                    `json:"pinned_head,omitempty"`
	Program       manifold.ReasoningProgram `json:"program"`
}

type codebaseCounterfactualRequest struct {
	Repository    string                              `json:"repository,omitempty"`
	Repo          string                              `json:"repo,omitempty"`
	Rev           string                              `json:"rev,omitempty"`
	PinnedHeadSHA string                              `json:"pinned_head,omitempty"`
	Perturbation  manifold.CounterfactualPerturbation `json:"perturbation"`
}

type codebaseDesignSpaceRequest struct {
	Repository         string                                `json:"repository,omitempty"`
	Repo               string                                `json:"repo,omitempty"`
	Rev                string                                `json:"rev,omitempty"`
	PinnedHeadSHA      string                                `json:"pinned_head,omitempty"`
	Stratum            string                                `json:"stratum,omitempty"`
	SelectedObjectives []string                              `json:"selected_objectives,omitempty"`
	CustomCandidates   []manifold.CounterfactualPerturbation `json:"custom_candidates,omitempty"`
	MaxCandidates      int                                   `json:"max_candidates,omitempty"`
}

type codebaseTemporalDriftRequest struct {
	Repository         string   `json:"repository,omitempty"`
	Repo               string   `json:"repo,omitempty"`
	FromRev            string   `json:"from_rev,omitempty"`
	ToRev              string   `json:"to_rev,omitempty"`
	PinnedHeadSHA      string   `json:"pinned_head,omitempty"`
	Stratum            string   `json:"stratum,omitempty"`
	Objectives         []string `json:"objectives,omitempty"`
	SelectedObjectives []string `json:"selected_objectives,omitempty"`
	ScopeModuleIDs     []string `json:"scope_module_ids,omitempty"`
	MaxCandidates      int      `json:"max_candidates,omitempty"`
}

type saveProgramRequest struct {
	ProgramID     string                    `json:"program_id,omitempty"`
	Title         string                    `json:"title"`
	Notes         string                    `json:"notes,omitempty"`
	Repository    string                    `json:"repository,omitempty"`
	Repo          string                    `json:"repo,omitempty"`
	Rev           string                    `json:"rev,omitempty"`
	CompareRev    string                    `json:"compare_rev,omitempty"`
	PinnedHeadSHA string                    `json:"pinned_head,omitempty"`
	Program       manifold.ReasoningProgram `json:"program"`
}

type replayProgramRequest struct {
	Mode          string `json:"mode,omitempty"`
	TargetRev     string `json:"target_rev,omitempty"`
	PinnedHeadSHA string `json:"pinned_head,omitempty"`
}

type programListResponse struct {
	SchemaVersion   string                  `json:"schema_version"`
	ReadOnlyToRepos bool                    `json:"read_only_to_repos"`
	Count           int                     `json:"count"`
	Programs        []programs.SavedProgram `json:"programs"`
}

type programSaveResponse struct {
	SavedProgram  programs.SavedProgram  `json:"saved_program"`
	ProgramResult manifold.ProgramResult `json:"program_result"`
}

type programPinnedReplayResponse struct {
	SchemaVersion          string                    `json:"schema_version"`
	Mode                   string                    `json:"mode"`
	DeliberateReevaluation bool                      `json:"deliberate_reevaluation"`
	SavedProgram           programs.SavedProgram     `json:"saved_program"`
	Reproduced             bool                      `json:"reproduced"`
	ReproductionStatus     string                    `json:"reproduction_status"`
	VerifiedRev            string                    `json:"verified_rev"`
	VerifiedTreeSHA        string                    `json:"verified_tree_sha"`
	VerifiedProgramDigest  string                    `json:"verified_program_digest"`
	DriftReasons           []string                  `json:"drift_reasons"`
	StageDiffs             []manifold.StageDriftDiff `json:"stage_diffs"`
	Result                 manifold.ProgramResult    `json:"result"`
}

func resolveBodyRepoRoot(r *http.Request, provider SnapshotProvider, bodyRepo string) (string, string, bool, int, string, string) {
	repoID := strings.TrimSpace(bodyRepo)
	if repoID == "" {
		repoID = strings.TrimSpace(r.URL.Query().Get("repo"))
	}
	if repoID != "" && !safeRepoIDPattern.MatchString(repoID) {
		return "", "", false, http.StatusBadRequest, "invalid_repository_id", "Invalid repository identifier."
	}
	if provider == nil {
		return "", "", false, http.StatusNotFound, "codebase_unavailable", "No read-only repository provider is configured."
	}
	if provider.Mode() == "fixture" {
		if !isDefaultRepository(repoID) {
			return "", "", false, http.StatusNotFound, "repository_not_found", "Requested repository was not discovered."
		}
		return "", "default", true, http.StatusOK, "", ""
	}
	resolver, ok := provider.(ManifoldRepoResolver)
	if !ok {
		return "", "", false, http.StatusNotFound, "codebase_unavailable", "Codebase observation requires a local repository provider."
	}
	repoRoot, found := resolver.ResolveRepoRoot(repoID)
	if !found || repoRoot == "" {
		return "", "", false, http.StatusNotFound, "repository_not_found", "Requested repository was not discovered."
	}
	resolvedID := repoID
	if resolvedID == "" || resolvedID == "default" {
		for _, rt := range resolver.ListRepoRoots() {
			if rt.RepoRoot == repoRoot && strings.TrimSpace(rt.ID) != "" {
				resolvedID = rt.ID
				break
			}
		}
		if resolvedID == "" || resolvedID == "default" {
			resolvedID = filepath.Base(repoRoot)
		}
	}
	return repoRoot, resolvedID, false, http.StatusOK, "", ""
}

func readBoundedJSONBody(w http.ResponseWriter, r *http.Request, maxBytes int) ([]byte, bool) {
	if !requireJSONContentType(w, r) {
		return nil, false
	}
	if r.Body == nil {
		writeJSONError(w, http.StatusBadRequest, "invalid_request_body", "JSON request payload is required.")
		return nil, false
	}
	raw, err := io.ReadAll(io.LimitReader(r.Body, int64(maxBytes)+1))
	if err != nil {
		writeJSONError(w, http.StatusBadRequest, "invalid_request_body", "Unable to read request body.")
		return nil, false
	}
	if len(raw) == 0 {
		writeJSONError(w, http.StatusBadRequest, "invalid_request_body", "Request body must not be empty.")
		return nil, false
	}
	if len(raw) > maxBytes {
		writeJSONError(w, http.StatusRequestEntityTooLarge, "request_too_large", "Request body exceeds 64 KiB limit.")
		return nil, false
	}
	return raw, true
}

func serveCodebaseProgram(w http.ResponseWriter, r *http.Request, provider SnapshotProvider) {
	w.Header().Set("Cache-Control", "no-store")
	raw, ok := readBoundedJSONBody(w, r, maxProgramRequestBytes)
	if !ok {
		return
	}
	var req codebaseProgramRequest
	if err := json.Unmarshal(raw, &req); err != nil {
		writeJSONError(w, http.StatusBadRequest, "invalid_json", "Malformed JSON reasoning program payload.")
		return
	}
	if _, err := manifold.ValidateAndTypeCheckProgram(req.Program); err != nil {
		writeJSONError(w, http.StatusBadRequest, "invalid_reasoning_program", err.Error())
		return
	}
	rev := strings.TrimSpace(req.Rev)
	if rev == "" {
		rev = strings.TrimSpace(r.URL.Query().Get("rev"))
	}
	compareRev := strings.TrimSpace(req.CompareRev)
	if compareRev == "" {
		compareRev = strings.TrimSpace(r.URL.Query().Get("compare"))
	}
	pinnedHead := strings.TrimSpace(req.PinnedHeadSHA)
	if pinnedHead == "" {
		pinnedHead = strings.TrimSpace(r.URL.Query().Get("pinned_head"))
	}
	if !validateOptionalCodebaseRev(rev) {
		writeJSONError(w, http.StatusBadRequest, "invalid_rev", "Invalid rev parameter.")
		return
	}
	if !validateOptionalCodebaseRev(compareRev) {
		writeJSONError(w, http.StatusBadRequest, "invalid_compare", "Invalid compare_rev parameter.")
		return
	}
	if pinnedHead != "" && !manifold.ValidateRevParam(pinnedHead) {
		writeJSONError(w, http.StatusBadRequest, "invalid_pinned_head", "Invalid pinned_head parameter.")
		return
	}

	bodyRepo := strings.TrimSpace(req.Repo)
	if bodyRepo == "" {
		bodyRepo = strings.TrimSpace(req.Repository)
	}
	repoRoot, _, isFixture, status, errCode, errMsg := resolveBodyRepoRoot(r, provider, bodyRepo)
	if status != http.StatusOK {
		writeJSONError(w, status, errCode, errMsg)
		return
	}

	var (
		res manifold.ProgramResult
		err error
	)
	if isFixture {
		mesh := fixtureCodebaseMesh(rev, compareRev)
		metrics := manifold.ComputeQuantitativeMetrics(mesh, nil, nil)
		res, err = manifold.EvaluateReasoningProgram(mesh, metrics, nil, req.Program, nil)
	} else {
		res, err = manifold.BuildCodebaseProgram(r.Context(), manifold.CodebaseProgramOptions{
			RepoRoot:      repoRoot,
			Rev:           rev,
			CompareRev:    compareRev,
			PinnedHeadSHA: pinnedHead,
			Program:       req.Program,
		})
	}
	if err != nil {
		if errors.Is(err, manifold.ErrInvalidProgram) ||
			errors.Is(err, manifold.ErrProgramCycle) ||
			errors.Is(err, manifold.ErrProgramTypeMismatch) ||
			errors.Is(err, manifold.ErrProgramStratumMismatch) ||
			errors.Is(err, manifold.ErrInvalidCounterfactualOp) ||
			errors.Is(err, manifold.ErrCounterfactualTargetMissing) ||
			errors.Is(err, manifold.ErrCounterfactualCutSetBounds) {
			writeJSONError(w, http.StatusBadRequest, "invalid_reasoning_program", err.Error())
			return
		}
		writeJSONError(w, http.StatusInternalServerError, "program_evaluation_error", "Unable to evaluate analytical DAG program.")
		return
	}
	writeJSON(w, http.StatusOK, res)
}

func serveCodebaseCounterfactual(w http.ResponseWriter, r *http.Request, provider SnapshotProvider) {
	w.Header().Set("Cache-Control", "no-store")
	raw, ok := readBoundedJSONBody(w, r, maxProgramRequestBytes)
	if !ok {
		return
	}
	var req codebaseCounterfactualRequest
	if err := json.Unmarshal(raw, &req); err != nil {
		writeJSONError(w, http.StatusBadRequest, "invalid_json", "Malformed JSON counterfactual payload.")
		return
	}
	if _, err := manifold.NormalizePerturbation(req.Perturbation); err != nil {
		writeJSONError(w, http.StatusBadRequest, "invalid_counterfactual", err.Error())
		return
	}
	rev := strings.TrimSpace(req.Rev)
	if rev == "" {
		rev = strings.TrimSpace(r.URL.Query().Get("rev"))
	}
	pinnedHead := strings.TrimSpace(req.PinnedHeadSHA)
	if pinnedHead == "" {
		pinnedHead = strings.TrimSpace(r.URL.Query().Get("pinned_head"))
	}
	if !validateOptionalCodebaseRev(rev) {
		writeJSONError(w, http.StatusBadRequest, "invalid_rev", "Invalid rev parameter.")
		return
	}
	if pinnedHead != "" && !manifold.ValidateRevParam(pinnedHead) {
		writeJSONError(w, http.StatusBadRequest, "invalid_pinned_head", "Invalid pinned_head parameter.")
		return
	}

	bodyRepo := strings.TrimSpace(req.Repo)
	if bodyRepo == "" {
		bodyRepo = strings.TrimSpace(req.Repository)
	}
	repoRoot, _, isFixture, status, errCode, errMsg := resolveBodyRepoRoot(r, provider, bodyRepo)
	if status != http.StatusOK {
		writeJSONError(w, status, errCode, errMsg)
		return
	}

	var (
		res manifold.CounterfactualResult
		err error
	)
	if isFixture {
		mesh := fixtureCodebaseMesh(rev, "")
		res, err = manifold.EvaluateCounterfactual(mesh, req.Perturbation)
	} else {
		res, err = manifold.BuildCodebaseCounterfactual(r.Context(), manifold.CodebaseCounterfactualOptions{
			RepoRoot:      repoRoot,
			Rev:           rev,
			PinnedHeadSHA: pinnedHead,
			Perturbation:  req.Perturbation,
		})
	}
	if err != nil {
		if errors.Is(err, manifold.ErrInvalidCounterfactualOp) ||
			errors.Is(err, manifold.ErrCounterfactualTargetMissing) ||
			errors.Is(err, manifold.ErrCounterfactualCutSetBounds) {
			writeJSONError(w, http.StatusBadRequest, "invalid_counterfactual", err.Error())
			return
		}
		writeJSONError(w, http.StatusInternalServerError, "counterfactual_error", "Unable to evaluate structural counterfactual.")
		return
	}
	writeJSON(w, http.StatusOK, res)
}

func serveCodebaseSurgical(w http.ResponseWriter, r *http.Request, provider SnapshotProvider) {
	w.Header().Set("Cache-Control", "no-store")
	repoRoot, isFixture, status, errCode, errMsg := resolveCodebaseRepoRoot(r, provider)
	if status != http.StatusOK {
		writeJSONError(w, status, errCode, errMsg)
		return
	}
	q := r.URL.Query()
	rev := strings.TrimSpace(q.Get("rev"))
	pinnedHead := strings.TrimSpace(q.Get("pinned_head"))
	stratum := strings.ToLower(strings.TrimSpace(q.Get("stratum")))
	if stratum == "" {
		stratum = "code_graph"
	}
	if stratum != "code_graph" && stratum != "full_graph" {
		writeJSONError(w, http.StatusBadRequest, "invalid_stratum", "Stratum must be code_graph or full_graph.")
		return
	}
	if !validateOptionalCodebaseRev(rev) {
		writeJSONError(w, http.StatusBadRequest, "invalid_rev", "Invalid rev parameter.")
		return
	}
	if pinnedHead != "" && !manifold.ValidateRevParam(pinnedHead) {
		writeJSONError(w, http.StatusBadRequest, "invalid_pinned_head", "Invalid pinned_head parameter.")
		return
	}

	var mesh manifold.CodebaseMeshResponse
	if isFixture {
		mesh = fixtureCodebaseMesh(rev, "")
	} else {
		var err error
		mesh, err = manifold.BuildCodebaseMesh(r.Context(), manifold.CodebaseMeshOptions{
			RepoRoot:      repoRoot,
			Rev:           rev,
			PinnedHeadSHA: pinnedHead,
		})
		if err != nil {
			writeJSONError(w, http.StatusInternalServerError, "surgical_topology_error", "Unable to reconstruct mesh for surgical topology.")
			return
		}
	}
	res := manifold.ComputeSurgicalTopology(mesh.Components, mesh.Edges, stratum, manifold.SurgicalMFASDefaultMaxK)
	writeJSON(w, http.StatusOK, res)
}

func serveCodebaseDesignSpace(w http.ResponseWriter, r *http.Request, provider SnapshotProvider) {
	w.Header().Set("Cache-Control", "no-store")
	raw, ok := readBoundedJSONBody(w, r, maxProgramRequestBytes)
	if !ok {
		return
	}
	var req codebaseDesignSpaceRequest
	if err := json.Unmarshal(raw, &req); err != nil {
		writeJSONError(w, http.StatusBadRequest, "invalid_json", "Malformed JSON design space payload.")
		return
	}
	if _, _, err := manifold.ValidateSelectedObjectives(req.SelectedObjectives); err != nil {
		writeJSONError(w, http.StatusBadRequest, "invalid_objectives", err.Error())
		return
	}
	if req.MaxCandidates < 0 || req.MaxCandidates > manifold.MaxDesignSpaceCandidates {
		writeJSONError(w, http.StatusBadRequest, "invalid_max_candidates", "max_candidates must be between 1 and 24.")
		return
	}

	stratum := strings.ToLower(strings.TrimSpace(req.Stratum))
	if stratum == "" {
		stratum = strings.ToLower(strings.TrimSpace(r.URL.Query().Get("stratum")))
	}
	if stratum == "" {
		stratum = "code_graph"
	}
	if stratum != "code_graph" && stratum != "full_graph" {
		writeJSONError(w, http.StatusBadRequest, "invalid_stratum", "Stratum must be code_graph or full_graph.")
		return
	}

	rev := strings.TrimSpace(req.Rev)
	if rev == "" {
		rev = strings.TrimSpace(r.URL.Query().Get("rev"))
	}
	pinnedHead := strings.TrimSpace(req.PinnedHeadSHA)
	if pinnedHead == "" {
		pinnedHead = strings.TrimSpace(r.URL.Query().Get("pinned_head"))
	}
	if !validateOptionalCodebaseRev(rev) {
		writeJSONError(w, http.StatusBadRequest, "invalid_rev", "Invalid rev parameter.")
		return
	}
	if pinnedHead != "" && !manifold.ValidateRevParam(pinnedHead) {
		writeJSONError(w, http.StatusBadRequest, "invalid_pinned_head", "Invalid pinned_head parameter.")
		return
	}

	bodyRepo := strings.TrimSpace(req.Repo)
	if bodyRepo == "" {
		bodyRepo = strings.TrimSpace(req.Repository)
	}
	repoRoot, _, isFixture, status, errCode, errMsg := resolveBodyRepoRoot(r, provider, bodyRepo)
	if status != http.StatusOK {
		writeJSONError(w, status, errCode, errMsg)
		return
	}

	dsOpts := manifold.CodebaseDesignSpaceOptions{
		RepoRoot:           repoRoot,
		Rev:                rev,
		PinnedHeadSHA:      pinnedHead,
		Stratum:            stratum,
		SelectedObjectives: req.SelectedObjectives,
		CustomCandidates:   req.CustomCandidates,
		MaxCandidates:      req.MaxCandidates,
	}

	var (
		res manifold.DesignSpaceResult
		err error
	)
	if isFixture {
		mesh := fixtureCodebaseMesh(rev, "")
		res, err = manifold.EvaluateArchitecturalDesignSpace(mesh, nil, dsOpts)
	} else {
		res, err = manifold.BuildArchitecturalDesignSpace(r.Context(), dsOpts)
	}
	if err != nil {
		if errors.Is(err, manifold.ErrInvalidDesignSpaceRequest) ||
			errors.Is(err, manifold.ErrInvalidObjectives) ||
			errors.Is(err, manifold.ErrInvalidCounterfactualOp) ||
			errors.Is(err, manifold.ErrCounterfactualTargetMissing) ||
			errors.Is(err, manifold.ErrCounterfactualCutSetBounds) {
			writeJSONError(w, http.StatusBadRequest, "invalid_design_space_request", err.Error())
			return
		}
		writeJSONError(w, http.StatusInternalServerError, "design_space_error", "Unable to evaluate architectural design space.")
		return
	}
	writeJSON(w, http.StatusOK, res)
}

func serveCodebaseDesignSpaceTemporalDrift(w http.ResponseWriter, r *http.Request, provider SnapshotProvider) {
	w.Header().Set("Cache-Control", "no-store")
	raw, ok := readBoundedJSONBody(w, r, maxProgramRequestBytes)
	if !ok {
		return
	}
	var req codebaseTemporalDriftRequest
	if err := json.Unmarshal(raw, &req); err != nil {
		writeJSONError(w, http.StatusBadRequest, "invalid_json", "Malformed JSON temporal design-space drift payload.")
		return
	}
	if req.MaxCandidates < 0 || req.MaxCandidates > manifold.MaxDesignSpaceCandidates {
		writeJSONError(w, http.StatusBadRequest, "invalid_max_candidates", "max_candidates must be between 1 and 24.")
		return
	}
	stratum := strings.ToLower(strings.TrimSpace(req.Stratum))
	if stratum == "" {
		stratum = strings.ToLower(strings.TrimSpace(r.URL.Query().Get("stratum")))
	}
	if stratum == "" {
		stratum = "code_graph"
	}
	if stratum != "code_graph" && stratum != "full_graph" {
		writeJSONError(w, http.StatusBadRequest, "invalid_stratum", "Stratum must be code_graph or full_graph.")
		return
	}

	fromRev := strings.TrimSpace(req.FromRev)
	if fromRev == "" {
		fromRev = strings.TrimSpace(r.URL.Query().Get("from_rev"))
	}
	toRev := strings.TrimSpace(req.ToRev)
	if toRev == "" {
		toRev = strings.TrimSpace(r.URL.Query().Get("to_rev"))
	}
	pinnedHead := strings.TrimSpace(req.PinnedHeadSHA)
	if pinnedHead == "" {
		pinnedHead = strings.TrimSpace(r.URL.Query().Get("pinned_head"))
	}
	if !manifold.ValidateTemporalRevParam(fromRev) {
		writeJSONError(w, http.StatusBadRequest, "invalid_rev", "Invalid from_rev parameter.")
		return
	}
	if !manifold.ValidateTemporalRevParam(toRev) {
		writeJSONError(w, http.StatusBadRequest, "invalid_rev", "Invalid to_rev parameter.")
		return
	}
	if pinnedHead != "" && !manifold.ValidateRevParam(pinnedHead) {
		writeJSONError(w, http.StatusBadRequest, "invalid_pinned_head", "Invalid pinned_head parameter.")
		return
	}

	var rawObjectives []string
	switch {
	case req.Objectives != nil:
		rawObjectives = req.Objectives
	case req.SelectedObjectives != nil:
		rawObjectives = req.SelectedObjectives
	}
	if _, _, err := manifold.ValidateSelectedObjectives(rawObjectives); err != nil {
		writeJSONError(w, http.StatusBadRequest, "invalid_objectives", err.Error())
		return
	}

	bodyRepo := strings.TrimSpace(req.Repo)
	if bodyRepo == "" {
		bodyRepo = strings.TrimSpace(req.Repository)
	}
	repoRoot, _, isFixture, status, errCode, errMsg := resolveBodyRepoRoot(r, provider, bodyRepo)
	if status != http.StatusOK {
		writeJSONError(w, status, errCode, errMsg)
		return
	}

	if isFixture {
		maxCands := req.MaxCandidates
		if maxCands == 0 {
			maxCands = manifold.TemporalDefaultMaxCandidates
		}
		fRev := fromRev
		if fRev == "" {
			fRev = "genesis"
		}
		tRev := toRev
		if tRev == "" {
			tRev = "HEAD"
		}
		fromMesh := fixtureCodebaseMesh(fRev, "")
		toMesh := fixtureCodebaseMesh(tRev, "")
		dsOpts := manifold.CodebaseDesignSpaceOptions{
			Stratum:            stratum,
			SelectedObjectives: rawObjectives,
			ScopeModuleIDs:     req.ScopeModuleIDs,
			MaxCandidates:      maxCands,
		}
		fromDS, fErr := manifold.EvaluateArchitecturalDesignSpace(fromMesh, nil, dsOpts)
		if fErr != nil {
			writeJSONError(w, http.StatusBadRequest, "invalid_temporal_drift_request", fErr.Error())
			return
		}
		toDS, tErr := manifold.EvaluateArchitecturalDesignSpace(toMesh, nil, dsOpts)
		if tErr != nil {
			writeJSONError(w, http.StatusBadRequest, "invalid_temporal_drift_request", tErr.Error())
			return
		}
		fromSens, _ := manifold.EvaluateSensitivitySpectrum(fromMesh, stratum)
		toSens, _ := manifold.EvaluateSensitivitySpectrum(toMesh, stratum)
		rep := manifold.ComputeTemporalDesignSpaceDrift(fromDS, toDS, &fromSens, &toSens)
		rep.ScopeModuleIDs = req.ScopeModuleIDs
		rep.MaxCandidates = maxCands
		rep.AutoSelectedFromRev = fromRev == ""
		writeJSON(w, http.StatusOK, rep)
		return
	}

	report, err := manifold.EvaluateTemporalDesignSpaceDrift(r.Context(), repoRoot, manifold.TemporalDesignSpaceRequest{
		FromRev:            fromRev,
		ToRev:              toRev,
		PinnedHeadSHA:      pinnedHead,
		Stratum:            stratum,
		Objectives:         req.Objectives,
		SelectedObjectives: req.SelectedObjectives,
		ScopeModuleIDs:     req.ScopeModuleIDs,
		MaxCandidates:      req.MaxCandidates,
	})
	if err != nil {
		if errors.Is(err, manifold.ErrInvalidTemporalRevision) ||
			errors.Is(err, manifold.ErrInvalidDesignSpaceRequest) ||
			errors.Is(err, manifold.ErrInvalidObjectives) ||
			errors.Is(err, manifold.ErrInvalidCounterfactualOp) ||
			errors.Is(err, manifold.ErrCounterfactualTargetMissing) ||
			errors.Is(err, manifold.ErrCounterfactualCutSetBounds) {
			writeJSONError(w, http.StatusBadRequest, "invalid_temporal_drift_request", err.Error())
			return
		}
		writeJSONError(w, http.StatusInternalServerError, "temporal_design_space_error", "Unable to evaluate temporal design-space drift.")
		return
	}
	writeJSON(w, http.StatusOK, report)
}

func serveCodebaseSensitivity(w http.ResponseWriter, r *http.Request, provider SnapshotProvider) {
	w.Header().Set("Cache-Control", "no-store")
	repoRoot, isFixture, status, errCode, errMsg := resolveCodebaseRepoRoot(r, provider)
	if status != http.StatusOK {
		writeJSONError(w, status, errCode, errMsg)
		return
	}
	q := r.URL.Query()
	rev := strings.TrimSpace(q.Get("rev"))
	pinnedHead := strings.TrimSpace(q.Get("pinned_head"))
	stratum := strings.ToLower(strings.TrimSpace(q.Get("stratum")))
	if stratum == "" {
		stratum = "code_graph"
	}
	if stratum != "code_graph" && stratum != "full_graph" {
		writeJSONError(w, http.StatusBadRequest, "invalid_stratum", "Stratum must be code_graph or full_graph.")
		return
	}
	if !validateOptionalCodebaseRev(rev) {
		writeJSONError(w, http.StatusBadRequest, "invalid_rev", "Invalid rev parameter.")
		return
	}
	if pinnedHead != "" && !manifold.ValidateRevParam(pinnedHead) {
		writeJSONError(w, http.StatusBadRequest, "invalid_pinned_head", "Invalid pinned_head parameter.")
		return
	}
	maxEdges, edgesOK := parseSceneBoundedInt(q.Get("max_edges"), manifold.MaxSensitivityEdges, 1, manifold.MaxSensitivityEdges)
	if !edgesOK {
		writeJSONError(w, http.StatusBadRequest, "invalid_max_edges", "max_edges must be an integer between 1 and 64.")
		return
	}
	maxModules, modsOK := parseSceneBoundedInt(q.Get("max_modules"), manifold.MaxSensitivityModules, 1, manifold.MaxSensitivityModules)
	if !modsOK {
		writeJSONError(w, http.StatusBadRequest, "invalid_max_modules", "max_modules must be an integer between 1 and 32.")
		return
	}

	var (
		res manifold.SensitivitySpectrumResult
		err error
	)
	if isFixture {
		mesh := fixtureCodebaseMesh(rev, "")
		res, err = manifold.EvaluateSensitivitySpectrumWithBounds(mesh, stratum, maxEdges, maxModules)
	} else {
		res, err = manifold.ComputeSensitivitySpectrum(r.Context(), manifold.CodebaseSensitivityOptions{
			RepoRoot:      repoRoot,
			Rev:           rev,
			PinnedHeadSHA: pinnedHead,
			Stratum:       stratum,
			MaxEdges:      maxEdges,
			MaxModules:    maxModules,
		})
	}
	if err != nil {
		if errors.Is(err, manifold.ErrInvalidDesignSpaceRequest) {
			writeJSONError(w, http.StatusBadRequest, "invalid_sensitivity_request", err.Error())
			return
		}
		writeJSONError(w, http.StatusInternalServerError, "sensitivity_error", "Unable to compute architectural sensitivity spectrum.")
		return
	}
	writeJSON(w, http.StatusOK, res)
}

func serveCodebaseFusion(w http.ResponseWriter, r *http.Request, provider SnapshotProvider) {
	w.Header().Set("Cache-Control", "no-store")
	if provider == nil {
		writeJSONError(w, http.StatusNotFound, "codebase_unavailable", "No read-only repository provider is configured.")
		return
	}
	if provider.Mode() == "fixture" {
		writeJSON(w, http.StatusOK, manifold.CrossRepoFusionResponse{
			SchemaVersion:        manifold.CrossRepoFusionSchemaVersion,
			GeneratedAt:          time.Now().UTC().Format(time.RFC3339),
			ReadOnly:             true,
			AtomicGlobalSnapshot: false,
			Watermarks: []manifold.RepoWatermark{
				{
					RepoID:          "default",
					Name:            "fixture/demo",
					Branch:          "main",
					HeadSHA:         "22222222bbbbbbbb22222222bbbbbbbb22222222",
					HeadShortSHA:    "22222222",
					TreeSHA:         "33333333cccccccc33333333cccccccc33333333",
					CommitTimestamp: time.Now().UTC().Format(time.RFC3339),
					ManifestSHA256:  strings.Repeat("0", 64),
					Status:          "observed",
				},
			},
			Edges:            []manifold.FusionEdge{},
			DriftCount:       0,
			ExcludedPatterns: []string{".decapod/managed/specs/*", "*_test.*", "internal/manifold/assembly.go"},
			Disclosure:       manifold.CrossRepoNonAtomicDisclosure,
			ComputeMs:        0.1,
		})
		return
	}
	resolver, ok := provider.(ManifoldRepoResolver)
	if !ok {
		writeJSONError(w, http.StatusNotFound, "codebase_unavailable", "Cross-repo fusion requires a local repository provider.")
		return
	}

	nameByID := map[string]string{}
	if summaries, err := collectRepositorySummaries(r.Context(), provider); err == nil {
		for _, s := range summaries {
			if s.Label != "" {
				nameByID[s.ID] = s.Label
			} else if s.Name != "" {
				nameByID[s.ID] = s.Name
			}
		}
	}

	roots := resolver.ListRepoRoots()
	inputs := make([]manifold.FusionRepoInput, 0, len(roots))
	for _, rt := range roots {
		inputs = append(inputs, manifold.FusionRepoInput{
			RepoID:   rt.ID,
			Name:     nameByID[rt.ID],
			RepoRoot: rt.RepoRoot,
		})
	}

	resp, err := manifold.BuildCrossRepoFusion(r.Context(), inputs)
	if err != nil {
		writeJSONError(w, http.StatusInternalServerError, "codebase_fusion_error", "Unable to build cross-repository fusion view.")
		return
	}
	writeJSON(w, http.StatusOK, resp)
}

func serveProgramsV1(w http.ResponseWriter, r *http.Request, provider SnapshotProvider, store *programs.Store) {
	w.Header().Set("Cache-Control", "no-store")
	if store == nil {
		writeJSONError(w, http.StatusServiceUnavailable, "programs_unavailable", "Analytical program store is unavailable.")
		return
	}

	if r.URL.Path == "/api/programs/v1" {
		switch r.Method {
		case http.MethodGet:
			handleListPrograms(w, r, store)
		case http.MethodPost:
			handleSaveProgram(w, r, provider, store)
		default:
			w.Header().Set("Allow", "GET, POST")
			writeJSONError(w, http.StatusMethodNotAllowed, "method_not_allowed", "Use GET or POST for /api/programs/v1.")
		}
		return
	}

	rest := strings.TrimPrefix(r.URL.Path, "/api/programs/v1/")
	if rest == "" {
		writeJSONError(w, http.StatusBadRequest, "invalid_program_id", "Program identifier is required.")
		return
	}
	parts := strings.Split(rest, "/")
	if len(parts) == 1 {
		id := parts[0]
		switch r.Method {
		case http.MethodGet:
			handleGetProgram(w, store, id)
		case http.MethodDelete:
			handleDeleteProgram(w, store, id)
		default:
			w.Header().Set("Allow", "GET, DELETE")
			writeJSONError(w, http.StatusMethodNotAllowed, "method_not_allowed", "Use GET or DELETE for /api/programs/v1/{id}.")
		}
		return
	}

	if len(parts) == 2 && parts[1] == "replay" {
		if r.Method != http.MethodPost {
			w.Header().Set("Allow", "POST")
			writeJSONError(w, http.StatusMethodNotAllowed, "method_not_allowed", "Use POST for /api/programs/v1/{id}/replay.")
			return
		}
		handleReplayProgram(w, r, provider, store, parts[0])
		return
	}

	if programs.ValidateID(parts[0]) != nil {
		writeJSONError(w, http.StatusBadRequest, "invalid_program_id", "Invalid program identifier.")
		return
	}
	writeJSONError(w, http.StatusNotFound, "not_found", "Program route not found.")
}

func handleListPrograms(w http.ResponseWriter, r *http.Request, store *programs.Store) {
	repoFilter := strings.TrimSpace(r.URL.Query().Get("repo"))
	if repoFilter != "" && !safeRepoIDPattern.MatchString(repoFilter) {
		writeJSONError(w, http.StatusBadRequest, "invalid_repository_id", "Invalid repository identifier.")
		return
	}
	items, err := store.List(repoFilter)
	if err != nil {
		writeJSONError(w, http.StatusInternalServerError, "programs_list_error", "Unable to list saved analytical programs.")
		return
	}
	if items == nil {
		items = []programs.SavedProgram{}
	}
	writeJSON(w, http.StatusOK, programListResponse{
		SchemaVersion:   programs.SchemaVersion,
		ReadOnlyToRepos: true,
		Count:           len(items),
		Programs:        items,
	})
}

func handleGetProgram(w http.ResponseWriter, store *programs.Store, id string) {
	if err := programs.ValidateID(id); err != nil {
		writeJSONError(w, http.StatusBadRequest, "invalid_program_id", "Invalid program identifier.")
		return
	}
	rec, err := store.Get(id)
	if err != nil {
		switch {
		case errors.Is(err, programs.ErrInvalidID):
			writeJSONError(w, http.StatusBadRequest, "invalid_program_id", "Invalid program identifier.")
		case errors.Is(err, programs.ErrNotFound):
			writeJSONError(w, http.StatusNotFound, "program_not_found", "Saved program not found.")
		default:
			writeJSONError(w, http.StatusInternalServerError, "program_read_error", "Unable to read saved program.")
		}
		return
	}
	writeJSON(w, http.StatusOK, rec)
}

func handleDeleteProgram(w http.ResponseWriter, store *programs.Store, id string) {
	if err := programs.ValidateID(id); err != nil {
		writeJSONError(w, http.StatusBadRequest, "invalid_program_id", "Invalid program identifier.")
		return
	}
	if err := store.Delete(id); err != nil {
		switch {
		case errors.Is(err, programs.ErrInvalidID):
			writeJSONError(w, http.StatusBadRequest, "invalid_program_id", "Invalid program identifier.")
		case errors.Is(err, programs.ErrNotFound):
			writeJSONError(w, http.StatusNotFound, "program_not_found", "Saved program not found.")
		default:
			writeJSONError(w, http.StatusInternalServerError, "program_delete_error", "Unable to delete saved program.")
		}
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"deleted":    true,
		"program_id": id,
	})
}

func handleSaveProgram(w http.ResponseWriter, r *http.Request, provider SnapshotProvider, store *programs.Store) {
	raw, ok := readBoundedJSONBody(w, r, maxProgramRequestBytes)
	if !ok {
		return
	}
	var req saveProgramRequest
	if err := json.Unmarshal(raw, &req); err != nil {
		writeJSONError(w, http.StatusBadRequest, "invalid_json", "Malformed JSON saved program payload.")
		return
	}
	plan, err := manifold.ValidateAndTypeCheckProgram(req.Program)
	if err != nil {
		writeJSONError(w, http.StatusBadRequest, "invalid_reasoning_program", err.Error())
		return
	}
	title := strings.TrimSpace(req.Title)
	if title == "" {
		title = strings.TrimSpace(req.Program.Title)
	}
	if title == "" {
		writeJSONError(w, http.StatusBadRequest, "invalid_title", "Program title is required.")
		return
	}
	progID := strings.TrimSpace(req.ProgramID)
	if progID == "" {
		progID = programs.GenerateID(title)
	} else if err := programs.ValidateID(progID); err != nil {
		writeJSONError(w, http.StatusBadRequest, "invalid_program_id", "Invalid program identifier.")
		return
	}

	rev := strings.TrimSpace(req.Rev)
	compareRev := strings.TrimSpace(req.CompareRev)
	pinnedHead := strings.TrimSpace(req.PinnedHeadSHA)
	if !validateOptionalCodebaseRev(rev) {
		writeJSONError(w, http.StatusBadRequest, "invalid_rev", "Invalid rev parameter.")
		return
	}
	if !validateOptionalCodebaseRev(compareRev) {
		writeJSONError(w, http.StatusBadRequest, "invalid_compare", "Invalid compare_rev parameter.")
		return
	}
	if pinnedHead != "" && !manifold.ValidateRevParam(pinnedHead) {
		writeJSONError(w, http.StatusBadRequest, "invalid_pinned_head", "Invalid pinned_head parameter.")
		return
	}

	bodyRepo := strings.TrimSpace(req.Repo)
	if bodyRepo == "" {
		bodyRepo = strings.TrimSpace(req.Repository)
	}
	repoRoot, resolvedRepoID, isFixture, status, errCode, errMsg := resolveBodyRepoRoot(r, provider, bodyRepo)
	if status != http.StatusOK {
		writeJSONError(w, status, errCode, errMsg)
		return
	}

	var progRes manifold.ProgramResult
	if isFixture {
		mesh := fixtureCodebaseMesh(rev, compareRev)
		metrics := manifold.ComputeQuantitativeMetrics(mesh, nil, nil)
		progRes, err = manifold.EvaluateReasoningProgram(mesh, metrics, nil, plan.Normalized, nil)
	} else {
		progRes, err = manifold.BuildCodebaseProgram(r.Context(), manifold.CodebaseProgramOptions{
			RepoRoot:      repoRoot,
			Rev:           rev,
			CompareRev:    compareRev,
			PinnedHeadSHA: pinnedHead,
			Program:       plan.Normalized,
		})
	}
	if err != nil {
		writeJSONError(w, http.StatusBadRequest, "program_evaluation_error", err.Error())
		return
	}

	baselines := make([]programs.SavedStageBaseline, 0, len(progRes.Stages))
	for _, st := range progRes.Stages {
		baselines = append(baselines, programs.SavedStageBaseline{
			StageID:           st.ID,
			StageResultDigest: st.StageResultDigest,
			ResultIDs:         append([]string(nil), st.ResultIDs...),
			ResultCount:       st.ResultCount,
			EpistemicTag:      st.EpistemicTag,
		})
	}

	savedRec, err := store.Save(programs.SavedProgram{
		ProgramID:         progID,
		Title:             title,
		Notes:             strings.TrimSpace(req.Notes),
		Repository:        resolvedRepoID,
		Rev:               progRes.Rev,
		TreeSHA:           progRes.TreeSHA,
		CompareRev:        progRes.CompareRev,
		Stratum:           progRes.Stratum,
		Program:           plan.Normalized,
		ProgramDigest:     progRes.ProgramDigest,
		HasCounterfactual: progRes.HasCounterfactual,
		RecordedStages:    baselines,
	})
	if err != nil {
		switch {
		case errors.Is(err, programs.ErrCapacityExceeded):
			writeJSONError(w, http.StatusConflict, "program_capacity_exceeded", err.Error())
		case errors.Is(err, programs.ErrRecordTooLarge):
			writeJSONError(w, http.StatusRequestEntityTooLarge, "record_too_large", err.Error())
		case errors.Is(err, programs.ErrInvalidProgram), errors.Is(err, programs.ErrInvalidID):
			writeJSONError(w, http.StatusBadRequest, "invalid_program", err.Error())
		default:
			writeJSONError(w, http.StatusInternalServerError, "program_save_error", "Unable to save analytical program.")
		}
		return
	}

	writeJSON(w, http.StatusCreated, programSaveResponse{
		SavedProgram:  savedRec,
		ProgramResult: progRes,
	})
}

func handleReplayProgram(w http.ResponseWriter, r *http.Request, provider SnapshotProvider, store *programs.Store, id string) {
	if err := programs.ValidateID(id); err != nil {
		writeJSONError(w, http.StatusBadRequest, "invalid_program_id", "Invalid program identifier.")
		return
	}
	raw, ok := readBoundedJSONBody(w, r, maxProgramRequestBytes)
	if !ok {
		return
	}
	var req replayProgramRequest
	if err := json.Unmarshal(raw, &req); err != nil {
		writeJSONError(w, http.StatusBadRequest, "invalid_json", "Malformed JSON replay payload.")
		return
	}
	mode := strings.ToLower(strings.TrimSpace(req.Mode))
	if mode == "" {
		mode = "pinned"
	}
	if mode != "pinned" && mode != "reevaluate_at_rev" {
		writeJSONError(w, http.StatusBadRequest, "invalid_replay_mode", "Replay mode must be pinned or reevaluate_at_rev.")
		return
	}

	rec, err := store.Get(id)
	if err != nil {
		if errors.Is(err, programs.ErrNotFound) {
			writeJSONError(w, http.StatusNotFound, "program_not_found", "Saved program not found.")
			return
		}
		writeJSONError(w, http.StatusInternalServerError, "program_read_error", "Unable to load saved program.")
		return
	}

	repoRoot, _, isFixture, status, errCode, errMsg := resolveBodyRepoRoot(r, provider, rec.Repository)
	if status != http.StatusOK {
		writeJSONError(w, status, errCode, errMsg)
		return
	}

	baseline := manifold.ProgramResult{
		Rev:           rec.Rev,
		TreeSHA:       rec.TreeSHA,
		CompareRev:    rec.CompareRev,
		ProgramDigest: rec.ProgramDigest,
		Stages:        make([]manifold.ProgramStageResult, len(rec.RecordedStages)),
	}
	for i, sb := range rec.RecordedStages {
		baseline.Stages[i] = manifold.ProgramStageResult{
			ID:                sb.StageID,
			StageResultDigest: sb.StageResultDigest,
			ResultIDs:         append([]string(nil), sb.ResultIDs...),
			ResultCount:       sb.ResultCount,
			EpistemicTag:      sb.EpistemicTag,
		}
	}

	if mode == "reevaluate_at_rev" {
		targetRev := strings.TrimSpace(req.TargetRev)
		if targetRev == "" || strings.EqualFold(targetRev, "HEAD") {
			writeJSONError(w, http.StatusBadRequest, "explicit_target_rev_required", "reevaluate_at_rev requires an explicit target_rev commit SHA (silent HEAD substitution is forbidden).")
			return
		}
		if !manifold.ValidateRevParam(targetRev) {
			writeJSONError(w, http.StatusBadRequest, "invalid_target_rev", "Invalid target_rev parameter.")
			return
		}
		var (
			reeval manifold.ProgramReevaluationResult
			rErr   error
		)
		if isFixture {
			mesh := fixtureCodebaseMesh(targetRev, rec.CompareRev)
			metrics := manifold.ComputeQuantitativeMetrics(mesh, nil, nil)
			curRes, eErr := manifold.EvaluateReasoningProgram(mesh, metrics, nil, rec.Program, nil)
			if eErr != nil {
				writeJSONError(w, http.StatusBadRequest, "program_reeval_error", eErr.Error())
				return
			}
			diffs, anyDrifted := manifold.ComputeStageDriftDiffs(baseline, curRes)
			reeval = manifold.ProgramReevaluationResult{
				SchemaVersion:          manifold.ReasoningProgramReevalSchema,
				Mode:                   "reevaluate_at_rev",
				DeliberateReevaluation: true,
				BaselineRev:            rec.Rev,
				BaselineTreeSHA:        rec.TreeSHA,
				TargetRev:              curRes.Rev,
				TargetTreeSHA:          curRes.TreeSHA,
				BaselineProgramDigest:  rec.ProgramDigest,
				TargetProgramDigest:    curRes.ProgramDigest,
				AnyStageDrifted:        anyDrifted,
				StageDiffs:             diffs,
				Result:                 curRes,
			}
		} else {
			reeval, rErr = manifold.ReevaluateProgramAtRev(r.Context(), repoRoot, rec.Program, baseline, targetRev, strings.TrimSpace(req.PinnedHeadSHA))
			if rErr != nil {
				writeJSONError(w, http.StatusBadRequest, "program_reeval_error", rErr.Error())
				return
			}
		}
		writeJSON(w, http.StatusOK, reeval)
		return
	}

	var curRes manifold.ProgramResult
	if isFixture {
		mesh := fixtureCodebaseMesh(rec.Rev, rec.CompareRev)
		metrics := manifold.ComputeQuantitativeMetrics(mesh, nil, nil)
		curRes, err = manifold.EvaluateReasoningProgram(mesh, metrics, nil, rec.Program, nil)
	} else {
		curRes, err = manifold.BuildCodebaseProgram(r.Context(), manifold.CodebaseProgramOptions{
			RepoRoot:      repoRoot,
			Rev:           rec.Rev,
			CompareRev:    rec.CompareRev,
			PinnedHeadSHA: strings.TrimSpace(req.PinnedHeadSHA),
			Program:       rec.Program,
		})
	}
	if err != nil {
		writeJSONError(w, http.StatusInternalServerError, "program_replay_error", "Unable to replay pinned analytical program.")
		return
	}

	diffs, anyDrifted := manifold.ComputeStageDriftDiffs(baseline, curRes)
	for i := range diffs {
		diffs[i].DeliberateReevaluation = false
	}
	driftReasons := []string{}
	if curRes.TreeSHA != rec.TreeSHA {
		driftReasons = append(driftReasons, "pinned tree_sha mismatch")
	}
	if curRes.ProgramDigest != rec.ProgramDigest {
		driftReasons = append(driftReasons, "program_digest mismatch")
	}
	if anyDrifted {
		driftReasons = append(driftReasons, "one or more stage_result_digest values drifted")
	}
	reproduced := len(driftReasons) == 0
	repStatus := "exact_reproduction"
	if !reproduced {
		repStatus = "drifted"
	}

	writeJSON(w, http.StatusOK, programPinnedReplayResponse{
		SchemaVersion:          programs.ReplaySchemaVersion,
		Mode:                   "pinned",
		DeliberateReevaluation: false,
		SavedProgram:           rec,
		Reproduced:             reproduced,
		ReproductionStatus:     repStatus,
		VerifiedRev:            curRes.Rev,
		VerifiedTreeSHA:        curRes.TreeSHA,
		VerifiedProgramDigest:  curRes.ProgramDigest,
		DriftReasons:           driftReasons,
		StageDiffs:             diffs,
		Result:                 curRes,
	})
}
