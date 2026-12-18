package server

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mime"
	"net/http"
	"path/filepath"
	"strings"

	"github.com/DecapodLabs/darkmatter/internal/investigations"
	"github.com/DecapodLabs/darkmatter/internal/manifold"
)

const maxInvestigationRequestBytes = investigations.MaxRecordBytes

type saveInvestigationRequest struct {
	InvestigationID       string                        `json:"investigation_id,omitempty"`
	ParentInvestigationID string                        `json:"parent_investigation_id,omitempty"`
	ParentVersion         int                           `json:"parent_version,omitempty"`
	Title                 string                        `json:"title"`
	Notes                 string                        `json:"notes,omitempty"`
	Repository            string                        `json:"repository,omitempty"`
	Repo                  string                        `json:"repo,omitempty"`
	RepoID                string                        `json:"repo_id,omitempty"`
	Rev                   string                        `json:"rev,omitempty"`
	CompareRev            string                        `json:"compare_rev,omitempty"`
	Compare               string                        `json:"compare,omitempty"`
	Perspective           string                        `json:"perspective,omitempty"`
	Stratum               string                        `json:"stratum,omitempty"`
	ScaleLevel            string                        `json:"scale_level,omitempty"`
	ActiveDimensions      []string                      `json:"active_dimensions,omitempty"`
	ActiveLens            string                        `json:"active_lens,omitempty"`
	CameraPose            *investigations.CameraPose    `json:"camera_pose,omitempty"`
	Workspace             *investigations.WorkspaceView `json:"workspace,omitempty"`
	WorkspaceTree         string                        `json:"workspace_tree,omitempty"`
	Expr                  manifold.ReasoningExpr        `json:"expr"`
}

type reopenInvestigationRequest struct {
	Mode                string `json:"mode,omitempty"`
	EvaluateAgainstHead bool   `json:"evaluate_against_head,omitempty"`
}

type investigationListResponse struct {
	SchemaVersion   string                         `json:"schema_version"`
	ReadOnlyToRepos bool                           `json:"read_only_to_repos"`
	Count           int                            `json:"count"`
	Investigations  []investigations.Investigation `json:"investigations"`
}

type investigationSaveResponse struct {
	Investigation   investigations.Investigation `json:"investigation"`
	ReasoningResult manifold.ReasoningResult     `json:"reasoning_result"`
}

type investigationReopenResponse struct {
	SchemaVersion        string                                      `json:"schema_version"`
	Investigation        investigations.Investigation                `json:"investigation"`
	ReproductionStatus   string                                      `json:"reproduction_status"`
	Reproduced           bool                                        `json:"reproduced"`
	VerifiedRev          string                                      `json:"verified_rev"`
	VerifiedTreeSHA      string                                      `json:"verified_tree_sha"`
	VerifiedExprDigest   string                                      `json:"verified_expr_digest"`
	VerifiedResultDigest string                                      `json:"verified_result_digest"`
	CurrentHeadRev       string                                      `json:"current_head_rev,omitempty"`
	StaleAgainstHead     bool                                        `json:"stale_against_head"`
	HeadFreshnessStatus  string                                      `json:"head_freshness_status,omitempty"`
	DriftReasons         []string                                    `json:"drift_reasons"`
	ReasoningResult      *manifold.ReasoningResult                   `json:"reasoning_result"`
	HeadComparison       *investigations.ComparativeExperimentResult `json:"head_comparison,omitempty"`
}

type compareExperimentArmRequest struct {
	ArmID           string                  `json:"arm_id,omitempty"`
	Label           string                  `json:"label,omitempty"`
	InvestigationID string                  `json:"investigation_id,omitempty"`
	Repository      string                  `json:"repository,omitempty"`
	Repo            string                  `json:"repo,omitempty"`
	RepoID          string                  `json:"repo_id,omitempty"`
	Rev             string                  `json:"rev,omitempty"`
	CompareRev      string                  `json:"compare_rev,omitempty"`
	Stratum         string                  `json:"stratum,omitempty"`
	Assumption      string                  `json:"assumption,omitempty"`
	Expr            *manifold.ReasoningExpr `json:"expr,omitempty"`
}

type compareExperimentRequest struct {
	ExperimentID string                        `json:"experiment_id,omitempty"`
	Title        string                        `json:"title"`
	Notes        string                        `json:"notes,omitempty"`
	Objectives   []string                      `json:"objectives,omitempty"`
	Save         bool                          `json:"save,omitempty"`
	Arms         []compareExperimentArmRequest `json:"arms"`
}

type compareExperimentResponse struct {
	Experiment investigations.ComparativeExperimentResult `json:"experiment"`
	Saved      *investigations.SavedExperiment            `json:"saved,omitempty"`
}

type experimentListResponse struct {
	SchemaVersion   string                           `json:"schema_version"`
	ReadOnlyToRepos bool                             `json:"read_only_to_repos"`
	Count           int                              `json:"count"`
	Experiments     []investigations.SavedExperiment `json:"experiments"`
}

type experimentReplayResponse struct {
	SchemaVersion            string                                      `json:"schema_version"`
	SavedExperiment          investigations.SavedExperiment              `json:"saved_experiment"`
	ReproductionStatus       string                                      `json:"reproduction_status"`
	Reproduced               bool                                        `json:"reproduced"`
	AnyStaleAgainstHead      bool                                        `json:"any_stale_against_head"`
	StaleArmIDs              []string                                    `json:"stale_arm_ids"`
	VerifiedBaselineDigest   string                                      `json:"verified_baseline_digest"`
	VerifiedVariantDigest    string                                      `json:"verified_variant_digest"`
	VerifiedDeltaDigest      string                                      `json:"verified_delta_digest"`
	VerifiedExperimentDigest string                                      `json:"verified_experiment_digest"`
	DriftReasons             []string                                    `json:"drift_reasons"`
	Experiment               *investigations.ComparativeExperimentResult `json:"experiment"`
}

func serveInvestigationsV1(w http.ResponseWriter, r *http.Request, provider SnapshotProvider, store *investigations.Store) {
	w.Header().Set("Cache-Control", "no-store")
	if store == nil {
		writeJSONError(w, http.StatusServiceUnavailable, "investigations_unavailable", "Investigation store is unavailable.")
		return
	}

	if r.URL.Path == "/api/investigations/v1" {
		switch r.Method {
		case http.MethodGet:
			handleListInvestigations(w, r, store)
		case http.MethodPost:
			handleSaveInvestigation(w, r, provider, store)
		default:
			w.Header().Set("Allow", "GET, POST")
			writeJSONError(w, http.StatusMethodNotAllowed, "method_not_allowed", "Use GET or POST for /api/investigations/v1.")
		}
		return
	}

	rest := strings.TrimPrefix(r.URL.Path, "/api/investigations/v1/")
	if rest == "" {
		writeJSONError(w, http.StatusBadRequest, "invalid_investigation_id", "Investigation identifier is required.")
		return
	}
	parts := strings.Split(rest, "/")
	if parts[0] == "compare" && len(parts) == 1 {
		if r.Method != http.MethodPost {
			w.Header().Set("Allow", "POST")
			writeJSONError(w, http.StatusMethodNotAllowed, "method_not_allowed", "Use POST for /api/investigations/v1/compare.")
			return
		}
		handleCompareExperiment(w, r, provider, store)
		return
	}
	if parts[0] == "experiments" {
		serveComparativeExperimentsV1(w, r, provider, store, parts[1:])
		return
	}
	if len(parts) == 1 {
		id := parts[0]
		switch r.Method {
		case http.MethodGet:
			handleGetInvestigation(w, store, id)
		case http.MethodDelete:
			handleDeleteInvestigation(w, store, id)
		default:
			w.Header().Set("Allow", "GET, DELETE")
			writeJSONError(w, http.StatusMethodNotAllowed, "method_not_allowed", "Use GET or DELETE for /api/investigations/v1/{id}.")
		}
		return
	}

	if len(parts) == 2 && parts[1] == "reopen" {
		id := parts[0]
		if r.Method != http.MethodPost {
			w.Header().Set("Allow", "POST")
			writeJSONError(w, http.StatusMethodNotAllowed, "method_not_allowed", "Use POST for /api/investigations/v1/{id}/reopen.")
			return
		}
		handleReopenInvestigation(w, r, provider, store, id)
		return
	}

	if investigations.ValidateID(parts[0]) != nil {
		writeJSONError(w, http.StatusBadRequest, "invalid_investigation_id", "Invalid investigation identifier.")
		return
	}
	writeJSONError(w, http.StatusNotFound, "not_found", "Investigation route not found.")
}

func requireJSONContentType(w http.ResponseWriter, r *http.Request) bool {
	rawCT := strings.TrimSpace(r.Header.Get("Content-Type"))
	if rawCT == "" {
		writeJSONError(w, http.StatusUnsupportedMediaType, "unsupported_media_type", "Content-Type must be application/json.")
		return false
	}
	mediaType, _, err := mime.ParseMediaType(rawCT)
	if err != nil || mediaType != "application/json" {
		writeJSONError(w, http.StatusUnsupportedMediaType, "unsupported_media_type", "Content-Type must be application/json.")
		return false
	}
	return true
}

func handleListInvestigations(w http.ResponseWriter, r *http.Request, store *investigations.Store) {
	repoFilter := strings.TrimSpace(r.URL.Query().Get("repo"))
	if repoFilter != "" && !safeRepoIDPattern.MatchString(repoFilter) {
		writeJSONError(w, http.StatusBadRequest, "invalid_repository_id", "Invalid repository identifier.")
		return
	}
	items, err := store.List(repoFilter)
	if err != nil {
		writeJSONError(w, http.StatusInternalServerError, "investigations_list_error", "Unable to list saved investigations.")
		return
	}
	if items == nil {
		items = []investigations.Investigation{}
	}
	writeJSON(w, http.StatusOK, investigationListResponse{
		SchemaVersion:   investigations.SchemaVersion,
		ReadOnlyToRepos: true,
		Count:           len(items),
		Investigations:  items,
	})
}

func handleGetInvestigation(w http.ResponseWriter, store *investigations.Store, id string) {
	if err := investigations.ValidateID(id); err != nil {
		writeJSONError(w, http.StatusBadRequest, "invalid_investigation_id", "Invalid investigation identifier.")
		return
	}
	inv, err := store.Get(id)
	if err != nil {
		switch {
		case errors.Is(err, investigations.ErrInvalidID):
			writeJSONError(w, http.StatusBadRequest, "invalid_investigation_id", "Invalid investigation identifier.")
		case errors.Is(err, investigations.ErrNotFound):
			writeJSONError(w, http.StatusNotFound, "investigation_not_found", "Saved investigation not found.")
		case errors.Is(err, investigations.ErrRecordTooLarge):
			writeJSONError(w, http.StatusInternalServerError, "investigation_corrupt", "Saved investigation exceeds maximum size limit.")
		default:
			writeJSONError(w, http.StatusInternalServerError, "investigation_read_error", "Unable to read saved investigation.")
		}
		return
	}
	writeJSON(w, http.StatusOK, inv)
}

func handleDeleteInvestigation(w http.ResponseWriter, store *investigations.Store, id string) {
	if err := investigations.ValidateID(id); err != nil {
		writeJSONError(w, http.StatusBadRequest, "invalid_investigation_id", "Invalid investigation identifier.")
		return
	}
	if err := store.Delete(id); err != nil {
		switch {
		case errors.Is(err, investigations.ErrInvalidID):
			writeJSONError(w, http.StatusBadRequest, "invalid_investigation_id", "Invalid investigation identifier.")
		case errors.Is(err, investigations.ErrNotFound):
			writeJSONError(w, http.StatusNotFound, "investigation_not_found", "Saved investigation not found.")
		default:
			writeJSONError(w, http.StatusInternalServerError, "investigation_delete_error", "Unable to delete saved investigation.")
		}
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"deleted":          true,
		"investigation_id": id,
	})
}

func handleSaveInvestigation(w http.ResponseWriter, r *http.Request, provider SnapshotProvider, store *investigations.Store) {
	if !requireJSONContentType(w, r) {
		return
	}
	if r.Body == nil {
		writeJSONError(w, http.StatusBadRequest, "invalid_request_body", "JSON investigation payload is required.")
		return
	}
	raw, err := io.ReadAll(io.LimitReader(r.Body, maxInvestigationRequestBytes+1))
	if err != nil {
		writeJSONError(w, http.StatusBadRequest, "invalid_request_body", "Unable to read investigation request body.")
		return
	}
	if len(raw) == 0 {
		writeJSONError(w, http.StatusBadRequest, "invalid_request_body", "Investigation request body must not be empty.")
		return
	}
	if len(raw) > maxInvestigationRequestBytes {
		writeJSONError(w, http.StatusRequestEntityTooLarge, "request_too_large", "Investigation request body exceeds 64 KiB limit.")
		return
	}

	var req saveInvestigationRequest
	if err := json.Unmarshal(raw, &req); err != nil {
		writeJSONError(w, http.StatusBadRequest, "invalid_json", "Malformed JSON investigation payload.")
		return
	}

	if _, _, err := manifold.ValidateReasoningExpr(req.Expr); err != nil {
		writeJSONError(w, http.StatusBadRequest, "invalid_reasoning_expr", err.Error())
		return
	}

	title := strings.TrimSpace(req.Title)
	if title == "" {
		writeJSONError(w, http.StatusBadRequest, "invalid_title", "Investigation title is required.")
		return
	}

	invID := strings.TrimSpace(req.InvestigationID)
	if invID == "" {
		invID = investigations.GenerateID(title)
	} else if err := investigations.ValidateID(invID); err != nil {
		writeJSONError(w, http.StatusBadRequest, "invalid_investigation_id", "Invalid investigation identifier.")
		return
	}

	perspective := strings.ToLower(strings.TrimSpace(req.Perspective))
	if perspective == "" {
		perspective = "codebase"
	}
	if !investigations.IsValidPerspective(perspective) {
		writeJSONError(w, http.StatusBadRequest, "invalid_perspective", "Perspective must be codebase, governance, or unified.")
		return
	}

	stratum := strings.ToLower(strings.TrimSpace(req.Stratum))
	if stratum == "" {
		stratum = "code_graph"
	}
	if !investigations.IsValidStratum(stratum) {
		writeJSONError(w, http.StatusBadRequest, "invalid_stratum", "Stratum must be code_graph or full_graph.")
		return
	}

	scaleLevel := strings.ToLower(strings.TrimSpace(req.ScaleLevel))
	if scaleLevel == "" {
		scaleLevel = "repository"
	}
	if !investigations.IsValidScaleLevel(scaleLevel) {
		writeJSONError(w, http.StatusBadRequest, "invalid_scale_level", "Scale level must be ecosystem, repository, region, module, file, or symbol.")
		return
	}

	requestedRepo := strings.TrimSpace(req.Repository)
	if requestedRepo == "" {
		requestedRepo = strings.TrimSpace(req.Repo)
	}
	if requestedRepo == "" {
		requestedRepo = strings.TrimSpace(req.RepoID)
	}
	if requestedRepo == "" {
		requestedRepo = strings.TrimSpace(r.URL.Query().Get("repo"))
	}

	canonicalRepo, repoRoot, isFixture, status, errCode, errMsg := resolveInvestigationRepoForSave(provider, requestedRepo)
	if status != http.StatusOK {
		writeJSONError(w, status, errCode, errMsg)
		return
	}

	rev := strings.TrimSpace(req.Rev)
	if !validateOptionalCodebaseRev(rev) {
		writeJSONError(w, http.StatusBadRequest, "invalid_rev", "Invalid rev parameter.")
		return
	}
	compareRev := strings.TrimSpace(req.CompareRev)
	if compareRev == "" {
		compareRev = strings.TrimSpace(req.Compare)
	}
	if !validateOptionalCodebaseRev(compareRev) {
		writeJSONError(w, http.StatusBadRequest, "invalid_compare_rev", "Invalid compare_rev parameter.")
		return
	}

	res, evalErr := evaluateInvestigationReasoning(r.Context(), repoRoot, isFixture, rev, compareRev, stratum, req.Expr)
	if evalErr != nil {
		writeJSONError(w, http.StatusUnprocessableEntity, "subject_unavailable", "Unable to evaluate reasoning expression against the requested repository revision.")
		return
	}

	if req.Workspace != nil && (rev != res.Rev || req.WorkspaceTree != res.TreeSHA) {
		writeJSONError(w, http.StatusUnprocessableEntity, "workspace_anchor_mismatch", "Workspace save requires the exact observed commit and tree.")
		return
	}

	headAtSave := resolveInvestigationHeadSHA(r.Context(), repoRoot, isFixture)
	metricsCopy := res.InducedMetrics
	fourRealityCopy := res.FourRealityBreakdown

	inv := investigations.Investigation{
		SchemaVersion:              investigations.SchemaVersion,
		InvestigationID:            invID,
		ParentInvestigationID:      strings.TrimSpace(req.ParentInvestigationID),
		ParentVersion:              req.ParentVersion,
		EngineVersion:              manifold.ReasoningResultSchemaVersion,
		Title:                      title,
		Notes:                      req.Notes,
		Repository:                 canonicalRepo,
		Rev:                        res.Rev,
		TreeSHA:                    res.TreeSHA,
		HeadRevAtSave:              headAtSave,
		CompareRev:                 res.CompareRev,
		Perspective:                perspective,
		Stratum:                    res.Stratum,
		ScaleLevel:                 scaleLevel,
		ActiveDimensions:           req.ActiveDimensions,
		ActiveLens:                 req.ActiveLens,
		CameraPose:                 req.CameraPose,
		Expr:                       manifold.NormalizeReasoningExpr(req.Expr),
		ExprDigest:                 res.ExprDigest,
		RecordedResultDigest:       investigations.ComputeResultDigest(res),
		RecordedResultCount:        res.ResultCount,
		RecordedTotalUniverseCount: res.TotalUniverseCount,
		RecordedInducedMetrics:     &metricsCopy,
		RecordedFourReality:        &fourRealityCopy,
		RecordedAmnionQuestion:     res.AmnionInterpretation.PlainEnglishQuestion,
		RecordedAmnionSummary:      res.AmnionInterpretation.SupportedSummary,
		Workspace:                  req.Workspace,
		AuthorityBoundary:          investigations.AuthorityBoundary,
	}

	saved, created, err := store.Save(inv)
	if err != nil {
		switch {
		case errors.Is(err, investigations.ErrInvalidID):
			writeJSONError(w, http.StatusBadRequest, "invalid_investigation_id", "Invalid investigation identifier.")
		case errors.Is(err, investigations.ErrInvalidInvestigation):
			writeJSONError(w, http.StatusBadRequest, "invalid_investigation", err.Error())
		case errors.Is(err, investigations.ErrCapacityExceeded):
			writeJSONError(w, http.StatusConflict, "capacity_exceeded", "Saved investigation limit (256) reached; delete an existing investigation first.")
		case errors.Is(err, investigations.ErrRecordTooLarge):
			writeJSONError(w, http.StatusRequestEntityTooLarge, "record_too_large", "Investigation record exceeds 64 KiB limit.")
		default:
			writeJSONError(w, http.StatusInternalServerError, "investigation_save_error", "Unable to persist investigation.")
		}
		return
	}

	httpStatus := http.StatusOK
	if created {
		httpStatus = http.StatusCreated
	}
	writeJSON(w, httpStatus, investigationSaveResponse{
		Investigation:   saved,
		ReasoningResult: res,
	})
}

func handleReopenInvestigation(w http.ResponseWriter, r *http.Request, provider SnapshotProvider, store *investigations.Store, id string) {
	if !requireJSONContentType(w, r) {
		return
	}
	var reopenReq reopenInvestigationRequest
	if r.Body != nil {
		raw, err := io.ReadAll(io.LimitReader(r.Body, maxInvestigationRequestBytes+1))
		if err != nil {
			writeJSONError(w, http.StatusBadRequest, "invalid_request_body", "Unable to read reopen request body.")
			return
		}
		if len(raw) > maxInvestigationRequestBytes {
			writeJSONError(w, http.StatusRequestEntityTooLarge, "request_too_large", "Reopen request body exceeds 64 KiB limit.")
			return
		}
		if len(strings.TrimSpace(string(raw))) > 0 {
			if err := json.Unmarshal(raw, &reopenReq); err != nil {
				writeJSONError(w, http.StatusBadRequest, "invalid_json", "Malformed JSON reopen payload.")
				return
			}
		}
	}
	reopenMode := strings.ToLower(strings.TrimSpace(reopenReq.Mode))
	if reopenMode == "" {
		if reopenReq.EvaluateAgainstHead {
			reopenMode = "compare_head"
		} else {
			reopenMode = "pinned"
		}
	}
	if reopenMode != "pinned" && reopenMode != "compare_head" {
		writeJSONError(w, http.StatusBadRequest, "invalid_reopen_mode", "Reopen mode must be pinned or compare_head.")
		return
	}

	if err := investigations.ValidateID(id); err != nil {
		writeJSONError(w, http.StatusBadRequest, "invalid_investigation_id", "Invalid investigation identifier.")
		return
	}

	inv, err := store.Get(id)
	if err != nil {
		switch {
		case errors.Is(err, investigations.ErrInvalidID):
			writeJSONError(w, http.StatusBadRequest, "invalid_investigation_id", "Invalid investigation identifier.")
		case errors.Is(err, investigations.ErrNotFound):
			writeJSONError(w, http.StatusNotFound, "investigation_not_found", "Saved investigation not found.")
		default:
			writeJSONError(w, http.StatusInternalServerError, "investigation_read_error", "Unable to read saved investigation.")
		}
		return
	}

	repoRoot, isFixture, authorized := resolveInvestigationRepoForReopen(provider, inv.Repository)
	if !authorized {
		writeJSON(w, http.StatusOK, investigationReopenResponse{
			SchemaVersion:      investigations.ReopenSchemaVersion,
			Investigation:      inv,
			ReproductionStatus: "unauthorized_repo",
			Reproduced:         false,
			DriftReasons:       []string{"saved repository is not currently authorized or discovered in Darkmatter"},
			ReasoningResult:    nil,
		})
		return
	}

	res, evalErr := evaluateInvestigationReasoning(r.Context(), repoRoot, isFixture, inv.Rev, inv.CompareRev, inv.Stratum, inv.Expr)
	if evalErr != nil {
		writeJSON(w, http.StatusOK, investigationReopenResponse{
			SchemaVersion:      investigations.ReopenSchemaVersion,
			Investigation:      inv,
			ReproductionStatus: "subject_unavailable",
			Reproduced:         false,
			DriftReasons:       []string{"pinned commit or tree is unavailable in the authorized repository"},
			ReasoningResult:    nil,
		})
		return
	}

	verifiedResultDigest := investigations.ComputeResultDigest(res)
	driftReasons := []string{}
	if res.Rev != inv.Rev {
		driftReasons = append(driftReasons, fmt.Sprintf("rev mismatch: saved %s, verified %s", inv.Rev, res.Rev))
	}
	if res.TreeSHA != inv.TreeSHA {
		driftReasons = append(driftReasons, fmt.Sprintf("tree_sha mismatch: saved %s, verified %s", inv.TreeSHA, res.TreeSHA))
	}
	if res.ExprDigest != inv.ExprDigest {
		driftReasons = append(driftReasons, fmt.Sprintf("expr_digest mismatch: saved %s, verified %s", inv.ExprDigest, res.ExprDigest))
	}
	if verifiedResultDigest != inv.RecordedResultDigest {
		driftReasons = append(driftReasons, fmt.Sprintf("result_digest mismatch: saved %s, verified %s", inv.RecordedResultDigest, verifiedResultDigest))
	}

	currentHead := resolveInvestigationHeadSHA(r.Context(), repoRoot, isFixture)
	staleAgainstHead := false
	headFreshness := "head_unknown"
	if currentHead != "" {
		if strings.EqualFold(currentHead, inv.Rev) {
			headFreshness = "current_at_head"
		} else {
			staleAgainstHead = true
			headFreshness = "stale_against_head"
		}
	}

	status := "exact_match"
	reproduced := true
	if len(driftReasons) > 0 {
		status = "drifted"
		reproduced = false
	}

	var headComparison *investigations.ComparativeExperimentResult
	if reopenMode == "compare_head" && currentHead != "" {
		if staleAgainstHead {
			status = "stale_against_head"
			reproduced = false
			driftReasons = append(driftReasons, fmt.Sprintf("saved revision %s is stale_against_head %s (historical provenance preserved)", inv.Rev, currentHead))
		}
		headRes, headErr := evaluateInvestigationReasoning(r.Context(), repoRoot, isFixture, currentHead, inv.CompareRev, inv.Stratum, inv.Expr)
		if headErr == nil {
			cmpSpec := investigations.ComparativeExperimentSpec{
				Title: fmt.Sprintf("Pinned vs HEAD: %s", inv.Title),
				Arms: []investigations.ExperimentArmInput{
					{
						ArmID:                "pinned",
						Label:                "Saved pinned revision",
						InvestigationID:      inv.InvestigationID,
						InvestigationVersion: inv.Version,
						Repository:           inv.Repository,
						Rev:                  inv.Rev,
						CompareRev:           inv.CompareRev,
						Stratum:              inv.Stratum,
						Assumption:           "Pinned historical investigation provenance",
						Expr:                 inv.Expr,
						ExpectedResultDigest: inv.RecordedResultDigest,
						ExpectedRev:          inv.Rev,
						ExpectedTreeSHA:      inv.TreeSHA,
					},
					{
						ArmID:      "current-head",
						Label:      "Current repository HEAD",
						Repository: inv.Repository,
						Rev:        currentHead,
						CompareRev: inv.CompareRev,
						Stratum:    inv.Stratum,
						Assumption: "Re-evaluated at current HEAD without overwriting saved record",
						Expr:       inv.Expr,
					},
				},
			}
			if cmpOut, cmpErr := investigations.EvaluateComparativeExperiment(cmpSpec, func(arm investigations.ExperimentArmInput) (investigations.ArmEvalOutput, error) {
				if arm.ArmID == "pinned" {
					return investigations.ArmEvalOutput{Result: res, CurrentHeadRev: currentHead}, nil
				}
				return investigations.ArmEvalOutput{Result: headRes, CurrentHeadRev: currentHead}, nil
			}); cmpErr == nil {
				headComparison = &cmpOut
			}
		}
	}

	resCopy := res
	writeJSON(w, http.StatusOK, investigationReopenResponse{
		SchemaVersion:        investigations.ReopenSchemaVersion,
		Investigation:        inv,
		ReproductionStatus:   status,
		Reproduced:           reproduced,
		VerifiedRev:          res.Rev,
		VerifiedTreeSHA:      res.TreeSHA,
		VerifiedExprDigest:   res.ExprDigest,
		VerifiedResultDigest: verifiedResultDigest,
		CurrentHeadRev:       currentHead,
		StaleAgainstHead:     staleAgainstHead,
		HeadFreshnessStatus:  headFreshness,
		DriftReasons:         driftReasons,
		ReasoningResult:      &resCopy,
		HeadComparison:       headComparison,
	})
}

func resolveInvestigationHeadSHA(ctx context.Context, repoRoot string, isFixture bool) string {
	if isFixture {
		return fixtureCodebaseMesh("HEAD", "").Revision.SHA
	}
	headSHA, err := manifold.ResolveCurrentHeadSHA(ctx, repoRoot)
	if err != nil {
		return ""
	}
	return headSHA
}

func serveComparativeExperimentsV1(w http.ResponseWriter, r *http.Request, provider SnapshotProvider, store *investigations.Store, tail []string) {
	if len(tail) == 0 || (len(tail) == 1 && tail[0] == "") {
		if r.Method != http.MethodGet {
			w.Header().Set("Allow", "GET")
			writeJSONError(w, http.StatusMethodNotAllowed, "method_not_allowed", "Use GET for /api/investigations/v1/experiments.")
			return
		}
		handleListExperiments(w, r, store)
		return
	}
	if len(tail) == 1 {
		id := tail[0]
		switch r.Method {
		case http.MethodGet:
			handleGetExperiment(w, store, id)
		case http.MethodDelete:
			handleDeleteExperiment(w, store, id)
		default:
			w.Header().Set("Allow", "GET, DELETE")
			writeJSONError(w, http.StatusMethodNotAllowed, "method_not_allowed", "Use GET or DELETE for /api/investigations/v1/experiments/{id}.")
		}
		return
	}
	if len(tail) == 2 && tail[1] == "replay" {
		if r.Method != http.MethodPost {
			w.Header().Set("Allow", "POST")
			writeJSONError(w, http.StatusMethodNotAllowed, "method_not_allowed", "Use POST for /api/investigations/v1/experiments/{id}/replay.")
			return
		}
		handleReplayExperiment(w, r, provider, store, tail[0])
		return
	}
	if investigations.ValidateID(tail[0]) != nil {
		writeJSONError(w, http.StatusBadRequest, "invalid_experiment_id", "Invalid comparative experiment identifier.")
		return
	}
	writeJSONError(w, http.StatusNotFound, "not_found", "Comparative experiment route not found.")
}

func handleListExperiments(w http.ResponseWriter, r *http.Request, store *investigations.Store) {
	repoFilter := strings.TrimSpace(r.URL.Query().Get("repo"))
	if repoFilter != "" && !safeRepoIDPattern.MatchString(repoFilter) {
		writeJSONError(w, http.StatusBadRequest, "invalid_repository_id", "Invalid repository identifier.")
		return
	}
	items, err := store.ListExperiments(repoFilter)
	if err != nil {
		writeJSONError(w, http.StatusInternalServerError, "experiments_list_error", "Unable to list saved comparative experiments.")
		return
	}
	if items == nil {
		items = []investigations.SavedExperiment{}
	}
	writeJSON(w, http.StatusOK, experimentListResponse{
		SchemaVersion:   investigations.ComparativeExperimentSchemaVersion,
		ReadOnlyToRepos: true,
		Count:           len(items),
		Experiments:     items,
	})
}

func handleGetExperiment(w http.ResponseWriter, store *investigations.Store, id string) {
	if err := investigations.ValidateID(id); err != nil {
		writeJSONError(w, http.StatusBadRequest, "invalid_experiment_id", "Invalid comparative experiment identifier.")
		return
	}
	rec, err := store.GetExperiment(id)
	if err != nil {
		switch {
		case errors.Is(err, investigations.ErrInvalidID):
			writeJSONError(w, http.StatusBadRequest, "invalid_experiment_id", "Invalid comparative experiment identifier.")
		case errors.Is(err, investigations.ErrExperimentNotFound):
			writeJSONError(w, http.StatusNotFound, "experiment_not_found", "Saved comparative experiment not found.")
		case errors.Is(err, investigations.ErrRecordTooLarge):
			writeJSONError(w, http.StatusInternalServerError, "experiment_corrupt", "Saved comparative experiment exceeds maximum size limit.")
		default:
			writeJSONError(w, http.StatusInternalServerError, "experiment_read_error", "Unable to read saved comparative experiment.")
		}
		return
	}
	writeJSON(w, http.StatusOK, rec)
}

func handleDeleteExperiment(w http.ResponseWriter, store *investigations.Store, id string) {
	if err := investigations.ValidateID(id); err != nil {
		writeJSONError(w, http.StatusBadRequest, "invalid_experiment_id", "Invalid comparative experiment identifier.")
		return
	}
	if err := store.DeleteExperiment(id); err != nil {
		switch {
		case errors.Is(err, investigations.ErrInvalidID):
			writeJSONError(w, http.StatusBadRequest, "invalid_experiment_id", "Invalid comparative experiment identifier.")
		case errors.Is(err, investigations.ErrExperimentNotFound):
			writeJSONError(w, http.StatusNotFound, "experiment_not_found", "Saved comparative experiment not found.")
		default:
			writeJSONError(w, http.StatusInternalServerError, "experiment_delete_error", "Unable to delete saved comparative experiment.")
		}
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"deleted":       true,
		"experiment_id": id,
	})
}

func handleCompareExperiment(w http.ResponseWriter, r *http.Request, provider SnapshotProvider, store *investigations.Store) {
	if !requireJSONContentType(w, r) {
		return
	}
	if r.Body == nil {
		writeJSONError(w, http.StatusBadRequest, "invalid_request_body", "JSON comparative experiment payload is required.")
		return
	}
	raw, err := io.ReadAll(io.LimitReader(r.Body, maxInvestigationRequestBytes+1))
	if err != nil {
		writeJSONError(w, http.StatusBadRequest, "invalid_request_body", "Unable to read comparative experiment request body.")
		return
	}
	if len(raw) == 0 {
		writeJSONError(w, http.StatusBadRequest, "invalid_request_body", "Comparative experiment request body must not be empty.")
		return
	}
	if len(raw) > maxInvestigationRequestBytes {
		writeJSONError(w, http.StatusRequestEntityTooLarge, "request_too_large", "Comparative experiment request body exceeds 64 KiB limit.")
		return
	}

	var req compareExperimentRequest
	if err := json.Unmarshal(raw, &req); err != nil {
		writeJSONError(w, http.StatusBadRequest, "invalid_json", "Malformed JSON comparative experiment payload.")
		return
	}

	title := strings.TrimSpace(req.Title)
	if title == "" {
		title = "Comparative spatial reasoning experiment"
	}

	resolvedArms := make([]investigations.ExperimentArmInput, 0, len(req.Arms))
	type resolvedTarget struct {
		canonicalRepo string
		repoRoot      string
		isFixture     bool
	}
	armTargets := make(map[string]resolvedTarget, len(req.Arms))

	for i, rawArm := range req.Arms {
		armID := strings.TrimSpace(rawArm.ArmID)
		if armID == "" {
			if i == 0 {
				armID = "baseline"
			} else {
				armID = fmt.Sprintf("variant-%d", i)
			}
		}

		armInput := investigations.ExperimentArmInput{
			ArmID:      armID,
			Label:      strings.TrimSpace(rawArm.Label),
			Assumption: strings.TrimSpace(rawArm.Assumption),
		}

		invID := strings.TrimSpace(rawArm.InvestigationID)
		if invID != "" {
			if err := investigations.ValidateID(invID); err != nil {
				writeJSONError(w, http.StatusBadRequest, "invalid_investigation_id", "Invalid investigation_id referenced by experiment arm.")
				return
			}
			savedInv, gErr := store.Get(invID)
			if gErr != nil {
				if errors.Is(gErr, investigations.ErrNotFound) {
					writeJSONError(w, http.StatusNotFound, "investigation_not_found", "Referenced saved investigation was not found.")
					return
				}
				writeJSONError(w, http.StatusInternalServerError, "investigation_read_error", "Unable to read referenced saved investigation.")
				return
			}
			armInput.InvestigationID = savedInv.InvestigationID
			armInput.InvestigationVersion = savedInv.Version
			if armInput.Label == "" {
				armInput.Label = savedInv.Title
			}
			armInput.Repository = savedInv.Repository
			armInput.Rev = savedInv.Rev
			armInput.CompareRev = savedInv.CompareRev
			armInput.Stratum = savedInv.Stratum
			armInput.Expr = savedInv.Expr
			armInput.ExpectedResultDigest = savedInv.RecordedResultDigest
			armInput.ExpectedRev = savedInv.Rev
			armInput.ExpectedTreeSHA = savedInv.TreeSHA

			if rOverride := strings.TrimSpace(rawArm.Rev); rOverride != "" {
				armInput.Rev = rOverride
				if rOverride != savedInv.Rev {
					armInput.ExpectedResultDigest = ""
					armInput.ExpectedRev = ""
					armInput.ExpectedTreeSHA = ""
				}
			}
			if rawArm.Expr != nil {
				armInput.Expr = *rawArm.Expr
				armInput.ExpectedResultDigest = ""
			}
			if sOverride := strings.TrimSpace(rawArm.Stratum); sOverride != "" {
				armInput.Stratum = sOverride
			}
		} else {
			if rawArm.Expr == nil {
				writeJSONError(w, http.StatusBadRequest, "invalid_experiment", "Each inline experiment arm requires an expr or investigation_id.")
				return
			}
			reqRepo := strings.TrimSpace(rawArm.Repository)
			if reqRepo == "" {
				reqRepo = strings.TrimSpace(rawArm.Repo)
			}
			if reqRepo == "" {
				reqRepo = strings.TrimSpace(rawArm.RepoID)
			}
			if reqRepo == "" {
				reqRepo = strings.TrimSpace(r.URL.Query().Get("repo"))
			}
			armInput.Repository = reqRepo
			armInput.Rev = strings.TrimSpace(rawArm.Rev)
			armInput.CompareRev = strings.TrimSpace(rawArm.CompareRev)
			armInput.Stratum = strings.TrimSpace(rawArm.Stratum)
			armInput.Expr = *rawArm.Expr
		}

		canonicalRepo, repoRoot, isFixture, status, errCode, errMsg := resolveInvestigationRepoForSave(provider, armInput.Repository)
		if status != http.StatusOK {
			writeJSONError(w, status, errCode, errMsg)
			return
		}
		armInput.Repository = canonicalRepo
		armTargets[armInput.ArmID] = resolvedTarget{
			canonicalRepo: canonicalRepo,
			repoRoot:      repoRoot,
			isFixture:     isFixture,
		}
		resolvedArms = append(resolvedArms, armInput)
	}

	spec := investigations.ComparativeExperimentSpec{
		ExperimentID: strings.TrimSpace(req.ExperimentID),
		Title:        title,
		Notes:        req.Notes,
		Objectives:   req.Objectives,
		Arms:         resolvedArms,
	}
	if err := investigations.ValidateExperimentSpec(&spec); err != nil {
		if errors.Is(err, investigations.ErrIncompatibleComparison) {
			writeJSONError(w, http.StatusUnprocessableEntity, "incompatible_comparison", err.Error())
			return
		}
		writeJSONError(w, http.StatusBadRequest, "invalid_experiment", err.Error())
		return
	}

	result, evalErr := investigations.EvaluateComparativeExperiment(spec, func(arm investigations.ExperimentArmInput) (investigations.ArmEvalOutput, error) {
		target := armTargets[arm.ArmID]
		res, err := evaluateInvestigationReasoning(r.Context(), target.repoRoot, target.isFixture, arm.Rev, arm.CompareRev, arm.Stratum, arm.Expr)
		if err != nil {
			return investigations.ArmEvalOutput{}, err
		}
		headSHA := resolveInvestigationHeadSHA(r.Context(), target.repoRoot, target.isFixture)
		return investigations.ArmEvalOutput{
			Result:         res,
			CurrentHeadRev: headSHA,
		}, nil
	})
	if evalErr != nil {
		writeJSONError(w, http.StatusUnprocessableEntity, "subject_unavailable", "Unable to evaluate one or more comparative experiment arms against authorized repository revisions.")
		return
	}

	resp := compareExperimentResponse{Experiment: result}
	httpStatus := http.StatusOK
	if req.Save {

		pinnedSpec := spec
		pinnedSpec.ExperimentID = result.ExperimentID
		pinnedSpec.Arms = make([]investigations.ExperimentArmInput, len(spec.Arms))
		for i := range spec.Arms {
			armCopy := spec.Arms[i]
			armCopy.Rev = result.Arms[i].Rev
			armCopy.ExpectedRev = result.Arms[i].Rev
			armCopy.ExpectedTreeSHA = result.Arms[i].TreeSHA
			armCopy.ExpectedResultDigest = result.Arms[i].ResultDigest
			pinnedSpec.Arms[i] = armCopy
		}
		saved, created, sErr := store.SaveExperiment(investigations.SavedExperiment{
			ExperimentID: result.ExperimentID,
			Spec:         pinnedSpec,
			Result:       result,
		})
		if sErr != nil {
			switch {
			case errors.Is(sErr, investigations.ErrInvalidID), errors.Is(sErr, investigations.ErrInvalidExperiment):
				writeJSONError(w, http.StatusBadRequest, "invalid_experiment", sErr.Error())
			case errors.Is(sErr, investigations.ErrCapacityExceeded):
				writeJSONError(w, http.StatusConflict, "capacity_exceeded", "Saved comparative experiment limit (256) reached.")
			case errors.Is(sErr, investigations.ErrRecordTooLarge):
				writeJSONError(w, http.StatusRequestEntityTooLarge, "record_too_large", "Comparative experiment record exceeds 64 KiB limit.")
			default:
				writeJSONError(w, http.StatusInternalServerError, "experiment_save_error", "Unable to persist comparative experiment.")
			}
			return
		}
		resp.Saved = &saved
		if created {
			httpStatus = http.StatusCreated
		}
	}

	writeJSON(w, httpStatus, resp)
}

func handleReplayExperiment(w http.ResponseWriter, r *http.Request, provider SnapshotProvider, store *investigations.Store, id string) {
	if !requireJSONContentType(w, r) {
		return
	}
	if r.Body != nil {
		raw, err := io.ReadAll(io.LimitReader(r.Body, maxInvestigationRequestBytes+1))
		if err != nil {
			writeJSONError(w, http.StatusBadRequest, "invalid_request_body", "Unable to read replay request body.")
			return
		}
		if len(raw) > maxInvestigationRequestBytes {
			writeJSONError(w, http.StatusRequestEntityTooLarge, "request_too_large", "Replay request body exceeds 64 KiB limit.")
			return
		}
		if len(strings.TrimSpace(string(raw))) > 0 {
			var ignored map[string]any
			if err := json.Unmarshal(raw, &ignored); err != nil {
				writeJSONError(w, http.StatusBadRequest, "invalid_json", "Malformed JSON replay payload.")
				return
			}
		}
	}

	if err := investigations.ValidateID(id); err != nil {
		writeJSONError(w, http.StatusBadRequest, "invalid_experiment_id", "Invalid comparative experiment identifier.")
		return
	}

	saved, err := store.GetExperiment(id)
	if err != nil {
		switch {
		case errors.Is(err, investigations.ErrInvalidID):
			writeJSONError(w, http.StatusBadRequest, "invalid_experiment_id", "Invalid comparative experiment identifier.")
		case errors.Is(err, investigations.ErrExperimentNotFound):
			writeJSONError(w, http.StatusNotFound, "experiment_not_found", "Saved comparative experiment not found.")
		default:
			writeJSONError(w, http.StatusInternalServerError, "experiment_read_error", "Unable to read saved comparative experiment.")
		}
		return
	}

	type repoBinding struct {
		repoRoot  string
		isFixture bool
	}
	bindings := make(map[string]repoBinding, len(saved.Spec.Arms))
	for _, arm := range saved.Spec.Arms {
		repoRoot, isFixture, authorized := resolveInvestigationRepoForReopen(provider, arm.Repository)
		if !authorized {
			writeJSON(w, http.StatusOK, experimentReplayResponse{
				SchemaVersion:      investigations.ComparativeExperimentReplaySchemaVersion,
				SavedExperiment:    saved,
				ReproductionStatus: "unauthorized_repo",
				Reproduced:         false,
				StaleArmIDs:        []string{},
				DriftReasons:       []string{fmt.Sprintf("arm %s repository %s is not currently authorized or discovered in Darkmatter", arm.ArmID, arm.Repository)},
				Experiment:         nil,
			})
			return
		}
		bindings[arm.ArmID] = repoBinding{repoRoot: repoRoot, isFixture: isFixture}
	}

	replayed, evalErr := investigations.EvaluateComparativeExperiment(saved.Spec, func(arm investigations.ExperimentArmInput) (investigations.ArmEvalOutput, error) {
		b := bindings[arm.ArmID]
		res, err := evaluateInvestigationReasoning(r.Context(), b.repoRoot, b.isFixture, arm.Rev, arm.CompareRev, arm.Stratum, arm.Expr)
		if err != nil {
			return investigations.ArmEvalOutput{}, err
		}
		headSHA := resolveInvestigationHeadSHA(r.Context(), b.repoRoot, b.isFixture)
		return investigations.ArmEvalOutput{
			Result:         res,
			CurrentHeadRev: headSHA,
		}, nil
	})
	if evalErr != nil {
		writeJSON(w, http.StatusOK, experimentReplayResponse{
			SchemaVersion:      investigations.ComparativeExperimentReplaySchemaVersion,
			SavedExperiment:    saved,
			ReproductionStatus: "subject_unavailable",
			Reproduced:         false,
			StaleArmIDs:        []string{},
			DriftReasons:       []string{"one or more pinned commits or trees are unavailable in the authorized repository"},
			Experiment:         nil,
		})
		return
	}

	driftReasons := []string{}
	if replayed.BaselineDigest != saved.RecordedBaseline {
		driftReasons = append(driftReasons, fmt.Sprintf("baseline_digest mismatch: saved %s, verified %s", saved.RecordedBaseline, replayed.BaselineDigest))
	}
	if replayed.VariantDigest != saved.RecordedVariant {
		driftReasons = append(driftReasons, fmt.Sprintf("variant_digest mismatch: saved %s, verified %s", saved.RecordedVariant, replayed.VariantDigest))
	}
	if replayed.DeltaDigest != saved.RecordedDelta {
		driftReasons = append(driftReasons, fmt.Sprintf("delta_digest mismatch: saved %s, verified %s", saved.RecordedDelta, replayed.DeltaDigest))
	}
	if replayed.ExperimentDigest != saved.RecordedExperiment {
		driftReasons = append(driftReasons, fmt.Sprintf("experiment_digest mismatch: saved %s, verified %s", saved.RecordedExperiment, replayed.ExperimentDigest))
	}

	status := "exact_match"
	reproduced := true
	if len(driftReasons) > 0 {
		status = "drifted"
		reproduced = false
	}

	expCopy := replayed
	writeJSON(w, http.StatusOK, experimentReplayResponse{
		SchemaVersion:            investigations.ComparativeExperimentReplaySchemaVersion,
		SavedExperiment:          saved,
		ReproductionStatus:       status,
		Reproduced:               reproduced,
		AnyStaleAgainstHead:      replayed.AnyStaleAgainstHead,
		StaleArmIDs:              replayed.StaleArmIDs,
		VerifiedBaselineDigest:   replayed.BaselineDigest,
		VerifiedVariantDigest:    replayed.VariantDigest,
		VerifiedDeltaDigest:      replayed.DeltaDigest,
		VerifiedExperimentDigest: replayed.ExperimentDigest,
		DriftReasons:             driftReasons,
		Experiment:               &expCopy,
	})
}

func resolveInvestigationRepoForSave(provider SnapshotProvider, requestedRepo string) (canonicalID, repoRoot string, isFixture bool, status int, errCode, errMsg string) {
	req := strings.TrimSpace(requestedRepo)
	if req != "" && !safeRepoIDPattern.MatchString(req) {
		return "", "", false, http.StatusBadRequest, "invalid_repository_id", "Invalid repository identifier."
	}
	if provider == nil {
		return "", "", false, http.StatusNotFound, "repository_not_found", "No authorized repository provider is configured."
	}
	if provider.Mode() == "fixture" {
		if !isDefaultRepository(req) {
			return "", "", false, http.StatusNotFound, "repository_not_found", "Requested repository was not discovered."
		}
		return "default", "", true, http.StatusOK, "", ""
	}
	resolver, ok := provider.(ManifoldRepoResolver)
	if !ok {
		return "", "", false, http.StatusNotFound, "repository_not_found", "Investigation persistence requires a local repository provider."
	}
	roots := resolver.ListRepoRoots()
	if req != "" && !isDefaultRepository(req) {
		for _, rt := range roots {
			if rt.ID == req && strings.TrimSpace(rt.RepoRoot) != "" {
				return rt.ID, rt.RepoRoot, false, http.StatusOK, "", ""
			}
		}
		return "", "", false, http.StatusNotFound, "repository_not_found", "Requested repository is not authorized or discovered."
	}
	root, found := resolver.ResolveRepoRoot(req)
	if !found || strings.TrimSpace(root) == "" {
		return "", "", false, http.StatusNotFound, "repository_not_found", "Requested repository was not discovered."
	}
	cleanedRoot := filepath.Clean(root)
	for _, rt := range roots {
		if filepath.Clean(rt.RepoRoot) == cleanedRoot && strings.TrimSpace(rt.ID) != "" {
			return rt.ID, rt.RepoRoot, false, http.StatusOK, "", ""
		}
	}
	return "default", root, false, http.StatusOK, "", ""
}

func resolveInvestigationRepoForReopen(provider SnapshotProvider, canonicalRepo string) (repoRoot string, isFixture bool, authorized bool) {
	repoID := strings.TrimSpace(canonicalRepo)
	if repoID == "" || !safeRepoIDPattern.MatchString(repoID) || provider == nil {
		return "", false, false
	}
	if provider.Mode() == "fixture" {
		if repoID == "default" {
			return "", true, true
		}
		return "", false, false
	}
	resolver, ok := provider.(ManifoldRepoResolver)
	if !ok {
		return "", false, false
	}
	for _, rt := range resolver.ListRepoRoots() {
		if rt.ID == repoID && strings.TrimSpace(rt.RepoRoot) != "" {
			return rt.RepoRoot, false, true
		}
	}
	return "", false, false
}

func evaluateInvestigationReasoning(ctx context.Context, repoRoot string, isFixture bool, rev, compareRev, stratum string, expr manifold.ReasoningExpr) (manifold.ReasoningResult, error) {
	if isFixture {
		if rev != "" && !strings.EqualFold(rev, "HEAD") && !strings.EqualFold(rev, "genesis") && !strings.EqualFold(rev, "anchor") {
			h := fixtureCodebaseHistory()
			matched := false
			for _, c := range h.Commits {
				if c.SHA == rev || strings.HasPrefix(c.SHA, rev) {
					matched = true
					break
				}
			}
			if !matched {
				return manifold.ReasoningResult{}, errors.New("fixture revision unavailable")
			}
		}
		mesh := fixtureCodebaseMesh(rev, compareRev)
		metrics := fixtureCodebaseMetrics(rev, compareRev)
		ov := &manifold.CodebaseOverlayResponse{
			SchemaVersion: manifold.CodebaseOverlaySchemaVersion,
			Repository:    mesh.Repository,
			RevisionSHA:   mesh.Revision.SHA,
			IsCurrentHead: mesh.Revision.IsHead,
			Status:        "current",
			Disclosure:    "Fixture revision-bound governance overlay.",
			Bindings: []manifold.CodebaseGovernanceBinding{
				{
					ComponentID:   "src/core",
					Status:        "current",
					RevisionSHA:   mesh.Revision.SHA,
					IntentSummary: "Core architectural kernel verified under fixture proof plan.",
					ProofStatus:   "verified",
					ClaimsCount:   2,
					LinkedSpecs:   []string{".decapod/managed/specs/ARCHITECTURE.md"},
					LinkedTasks:   []string{"todo_fixture_core"},
				},
				{
					ComponentID:   "src/api",
					Status:        "stale",
					RevisionSHA:   "11111111aaaaaaaa11111111aaaaaaaa11111111",
					IntentSummary: "API surface proof recorded on prior baseline revision.",
					ProofStatus:   "verified",
					ClaimsCount:   1,
					LinkedTasks:   []string{"todo_fixture_api"},
				},
			},
		}
		return manifold.EvaluateReasoningExpr(mesh, metrics, ov, expr, stratum)
	}

	return manifold.BuildCodebaseReasoning(ctx, manifold.CodebaseReasoningOptions{
		RepoRoot:   repoRoot,
		Rev:        rev,
		CompareRev: compareRev,
		Stratum:    stratum,
		Expr:       expr,
	})
}
