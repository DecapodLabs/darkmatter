package server

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"

	"github.com/DecapodLabs/darkmatter/internal/amnionbridge"
	"github.com/DecapodLabs/darkmatter/internal/loopback"
	"github.com/DecapodLabs/darkmatter/internal/manifold"
	"github.com/DecapodLabs/darkmatter/internal/sdlc"
	"github.com/DecapodLabs/darkmatter/internal/vaultbridge"
)

const maxSDLCControlBodyBytes = 32 * 1024

type amnionTokenVerifier interface {
	VerifySessionToken(presented string) bool
}

func resolveSDLCTarget(r *http.Request, provider SnapshotProvider) (sdlc.RepoTarget, bool, int, string, string) {
	repoID := strings.TrimSpace(r.URL.Query().Get("repo"))
	if repoID != "" && !safeRepoIDPattern.MatchString(repoID) {
		return sdlc.RepoTarget{}, false, http.StatusBadRequest, "invalid_repository_id", "Invalid repository identifier."
	}
	return resolveSDLCTargetByID(repoID, provider)
}

func resolveSDLCTargetByID(repoID string, provider SnapshotProvider) (sdlc.RepoTarget, bool, int, string, string) {
	repoID = strings.TrimSpace(repoID)
	if repoID != "" && !safeRepoIDPattern.MatchString(repoID) {
		return sdlc.RepoTarget{}, false, http.StatusBadRequest, "invalid_repository_id", "Invalid repository identifier."
	}
	if provider == nil {
		return sdlc.RepoTarget{}, false, http.StatusNotFound, "sdlc_unavailable", "No read-only repository provider is configured."
	}
	if provider.Mode() == "fixture" {
		if !isDefaultRepository(repoID) {
			return sdlc.RepoTarget{}, false, http.StatusNotFound, "repository_not_found", "Requested repository was not discovered."
		}
		return sdlc.RepoTarget{RepoID: "fixture"}, true, http.StatusOK, "", ""
	}
	resolver, ok := provider.(ManifoldRepoResolver)
	if !ok {
		return sdlc.RepoTarget{}, false, http.StatusNotFound, "sdlc_unavailable", "SDLC observation requires a local repository provider."
	}
	repoRoot, found := resolver.ResolveRepoRoot(repoID)
	if !found || strings.TrimSpace(repoRoot) == "" {
		return sdlc.RepoTarget{}, false, http.StatusNotFound, "repository_not_found", "Requested repository was not discovered."
	}
	resolvedID := repoID
	if isDefaultRepository(resolvedID) {
		if roots := resolver.ListRepoRoots(); len(roots) > 0 && roots[0].ID != "" {
			resolvedID = roots[0].ID
		} else {
			resolvedID = "default"
		}
	}
	return sdlc.RepoTarget{RepoID: resolvedID, RepoRoot: repoRoot}, false, http.StatusOK, "", ""
}

func serveSDLCStatus(w http.ResponseWriter, r *http.Request, provider SnapshotProvider, host *sdlc.Host) {
	target, isFixture, status, code, msg := resolveSDLCTarget(r, provider)
	if status != http.StatusOK {
		writeJSONError(w, status, code, msg)
		return
	}
	if isFixture {
		writeJSON(w, http.StatusOK, host.Status(r.Context(), sdlc.RepoTarget{RepoID: "fixture"}))
		return
	}
	writeJSON(w, http.StatusOK, host.Status(r.Context(), target))
}

func serveSDLCObservation(w http.ResponseWriter, r *http.Request, provider SnapshotProvider, host *sdlc.Host) {
	attachSourceCorrelationHeader(w, r)
	repoID := strings.TrimSpace(r.URL.Query().Get("repo"))
	extID := strings.TrimSpace(r.URL.Query().Get("extension"))
	target, isFixture, status, code, msg := resolveSDLCTarget(r, provider)
	if status != http.StatusOK {
		writeSourceReadError(w, r, status, code, msg, "actions_runs", repoID, "", extID, false)
		return
	}
	if isFixture {
		agg := sdlc.CorrelateAndAggregate(sdlc.Anchor{RepoID: "fixture"}, host.Status(r.Context(), sdlc.RepoTarget{RepoID: "fixture"}).Extensions, nil, nil, "")
		writeJSON(w, http.StatusOK, agg)
		return
	}
	agg, err := host.Observe(r.Context(), sdlc.ObserveRequest{
		RepoID:      target.RepoID,
		RepoRoot:    target.RepoRoot,
		ExtensionID: extID,
	})
	if err != nil {
		if errors.Is(err, sdlc.ErrExtensionNotFound) {
			writeSourceReadError(w, r, http.StatusNotFound, "extension_not_found", "Requested SDLC extension is not registered.", "actions_runs", repoID, "", extID, false)
			return
		}
		writeSourceReadError(w, r, http.StatusInternalServerError, "sdlc_observation_error", "Unable to collect SDLC observation.", "actions_runs", repoID, "", extID, false)
		return
	}
	writeJSONForRequest(w, r, http.StatusOK, agg)
}

func serveSDLCComponent(w http.ResponseWriter, r *http.Request, provider SnapshotProvider, host *sdlc.Host) {
	target, isFixture, status, code, msg := resolveSDLCTarget(r, provider)
	if status != http.StatusOK {
		writeJSONError(w, status, code, msg)
		return
	}
	comp := strings.TrimSpace(r.URL.Query().Get("component"))
	if comp == "" || !manifold.ValidateComponentParam(comp) {
		writeJSONError(w, http.StatusBadRequest, "invalid_component", "A valid component identifier is required.")
		return
	}
	if isFixture {
		agg := sdlc.CorrelateAndAggregate(sdlc.Anchor{RepoID: "fixture", ComponentID: comp}, host.Status(r.Context(), sdlc.RepoTarget{RepoID: "fixture"}).Extensions, nil, nil, comp)
		writeJSON(w, http.StatusOK, agg)
		return
	}
	agg, err := host.Observe(r.Context(), sdlc.ObserveRequest{
		RepoID:          target.RepoID,
		RepoRoot:        target.RepoRoot,
		ComponentFilter: comp,
	})
	if err != nil {
		writeJSONError(w, http.StatusInternalServerError, "sdlc_component_error", "Unable to collect component SDLC observation.")
		return
	}
	writeJSON(w, http.StatusOK, agg)
}

func serveInfraSummary(w http.ResponseWriter, r *http.Request, provider SnapshotProvider, host *sdlc.Host) {
	target, isFixture, status, code, msg := resolveSDLCTarget(r, provider)
	if status != http.StatusOK {
		writeJSONError(w, status, code, msg)
		return
	}
	if isFixture {
		writeJSON(w, http.StatusOK, map[string]any{
			"schema_version":     sdlc.ObservationSchemaVersion,
			"read_only":          true,
			"grants_readiness":   false,
			"authority_boundary": sdlc.AuthorityBoundary,
			"anchor":             sdlc.Anchor{RepoID: "fixture"},
			"iac_locations":      []sdlc.IaCLocation{},
			"runtime_deployments": []sdlc.RuntimeDeployment{},
			"correlations":       []sdlc.CorrelationLink{},
			"summary":            sdlc.ObservationSummary{},
		})
		return
	}
	agg, err := host.Observe(r.Context(), sdlc.ObserveRequest{
		RepoID:   target.RepoID,
		RepoRoot: target.RepoRoot,
	})
	if err != nil {
		writeJSONError(w, http.StatusInternalServerError, "infra_summary_error", "Unable to collect infrastructure summary.")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"schema_version":      agg.SchemaVersion,
		"read_only":           true,
		"grants_readiness":    false,
		"authority_boundary":  agg.AuthorityBoundary,
		"observed_at":         agg.ObservedAt,
		"anchor":              agg.Anchor,
		"health":              agg.Health,
		"iac_locations":       agg.IaCLocations,
		"runtime_deployments": agg.RuntimeDeployments,
		"correlations":        agg.Correlations,
		"summary":             agg.Summary,
	})
}

func serveInfraCBOM(w http.ResponseWriter, r *http.Request, provider SnapshotProvider, host *sdlc.Host) {
	target, isFixture, status, code, msg := resolveSDLCTarget(r, provider)
	if status != http.StatusOK {
		writeJSONError(w, status, code, msg)
		return
	}
	if isFixture {
		writeJSON(w, http.StatusOK, map[string]any{
			"schema_version":     sdlc.ObservationSchemaVersion,
			"read_only":          true,
			"grants_readiness":   false,
			"authority_boundary": sdlc.AuthorityBoundary,
			"anchor":             sdlc.Anchor{RepoID: "fixture"},
			"cbom_signals":       []sdlc.TelemetrySignal{},
			"algorithms":         []string{},
			"weak_findings":      0,
			"quantum_safe_count": 0,
		})
		return
	}
	agg, err := host.Observe(r.Context(), sdlc.ObserveRequest{
		RepoID:      target.RepoID,
		RepoRoot:    target.RepoRoot,
		ExtensionID: "builtin.local_iac",
	})
	if err != nil {
		writeJSONError(w, http.StatusInternalServerError, "infra_cbom_error", "Unable to collect CBOM inventory.")
		return
	}
	cbom := make([]sdlc.TelemetrySignal, 0, len(agg.TelemetrySignals))
	for _, sig := range agg.TelemetrySignals {
		if sig.Kind == "cbom_algorithm" || sig.Kind == "tls_policy" || sig.Kind == "crypto_weakness" {
			cbom = append(cbom, sig)
		}
	}
	algos := agg.Summary.CBOMAlgorithms
	if algos == nil {
		algos = []string{}
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"schema_version":     agg.SchemaVersion,
		"read_only":          true,
		"grants_readiness":   false,
		"authority_boundary": agg.AuthorityBoundary,
		"observed_at":        agg.ObservedAt,
		"anchor":             agg.Anchor,
		"cbom_signals":       cbom,
		"algorithms":         algos,
		"weak_findings":      agg.Summary.WeakCryptoFindings,
		"quantum_safe_count": agg.Summary.QuantumSafeFindings,
	})
}

func serveSecretsStatus(w http.ResponseWriter, r *http.Request, bridge *vaultbridge.Bridge) {
	if bridge == nil {
		bridge = vaultbridge.New(vaultbridge.Config{Enabled: false})
	}
	refresh := strings.EqualFold(strings.TrimSpace(r.URL.Query().Get("refresh")), "true")
	writeJSON(w, http.StatusOK, bridge.Status(r.Context(), refresh))
}

func serveSDLCRefresh(w http.ResponseWriter, r *http.Request, provider SnapshotProvider, host *sdlc.Host, verifyToken func(string) bool) {
	if r.Method != http.MethodPost {
		w.Header().Set("Allow", "POST")
		writeJSONError(w, http.StatusMethodNotAllowed, "method_not_allowed", "Use POST for /api/sdlc/v1/refresh.")
		return
	}
	if reason := loopback.RequestRejection(r); reason != "" {
		writeJSONError(w, http.StatusForbidden, "forbidden_origin", reason)
		return
	}
	if verifyToken == nil || !verifyToken(r.Header.Get(amnionbridge.SessionTokenHeader)) {
		writeJSONError(w, http.StatusUnauthorized, "unauthorized", "Missing or invalid X-Amnion-Token.")
		return
	}

	repoID := strings.TrimSpace(r.URL.Query().Get("repo"))
	extID := strings.TrimSpace(r.URL.Query().Get("extension"))
	if r.Body != nil && r.ContentLength != 0 {
		var body struct {
			Repo      string `json:"repo"`
			Extension string `json:"extension"`
		}
		raw, err := io.ReadAll(io.LimitReader(r.Body, maxSDLCControlBodyBytes+1))
		if err != nil || len(raw) > maxSDLCControlBodyBytes {
			writeJSONError(w, http.StatusBadRequest, "invalid_body", "Request body exceeds size limit.")
			return
		}
		if len(strings.TrimSpace(string(raw))) > 0 {
			if err := json.Unmarshal(raw, &body); err != nil {
				writeJSONError(w, http.StatusBadRequest, "invalid_json", "Invalid JSON payload.")
				return
			}
			if repoID == "" {
				repoID = strings.TrimSpace(body.Repo)
			}
			if extID == "" {
				extID = strings.TrimSpace(body.Extension)
			}
		}
	}

	target, isFixture, status, code, msg := resolveSDLCTargetByID(repoID, provider)
	if status != http.StatusOK {
		writeJSONError(w, status, code, msg)
		return
	}
	if isFixture {
		agg := sdlc.CorrelateAndAggregate(sdlc.Anchor{RepoID: "fixture"}, host.Status(r.Context(), sdlc.RepoTarget{RepoID: "fixture"}).Extensions, nil, nil, "")
		writeJSON(w, http.StatusOK, agg)
		return
	}
	agg, err := host.Refresh(r.Context(), sdlc.ObserveRequest{
		RepoID:      target.RepoID,
		RepoRoot:    target.RepoRoot,
		ExtensionID: extID,
	})
	if err != nil {
		if errors.Is(err, sdlc.ErrExtensionNotFound) {
			writeJSONError(w, http.StatusNotFound, "extension_not_found", "Requested SDLC extension is not registered.")
			return
		}
		writeJSONError(w, http.StatusInternalServerError, "sdlc_refresh_error", "Unable to refresh SDLC observation.")
		return
	}
	writeJSON(w, http.StatusOK, agg)
}

func serveSDLCTest(w http.ResponseWriter, r *http.Request, provider SnapshotProvider, host *sdlc.Host, verifyToken func(string) bool) {
	if r.Method != http.MethodPost {
		w.Header().Set("Allow", "POST")
		writeJSONError(w, http.StatusMethodNotAllowed, "method_not_allowed", "Use POST for /api/sdlc/v1/test.")
		return
	}
	if reason := loopback.RequestRejection(r); reason != "" {
		writeJSONError(w, http.StatusForbidden, "forbidden_origin", reason)
		return
	}
	if verifyToken == nil || !verifyToken(r.Header.Get(amnionbridge.SessionTokenHeader)) {
		writeJSONError(w, http.StatusUnauthorized, "unauthorized", "Missing or invalid X-Amnion-Token.")
		return
	}

	repoID := strings.TrimSpace(r.URL.Query().Get("repo"))
	extID := strings.TrimSpace(r.URL.Query().Get("extension"))
	if r.Body != nil && r.ContentLength != 0 {
		var body struct {
			Repo      string `json:"repo"`
			Extension string `json:"extension"`
		}
		raw, err := io.ReadAll(io.LimitReader(r.Body, maxSDLCControlBodyBytes+1))
		if err != nil || len(raw) > maxSDLCControlBodyBytes {
			writeJSONError(w, http.StatusBadRequest, "invalid_body", "Request body exceeds size limit.")
			return
		}
		if len(strings.TrimSpace(string(raw))) > 0 {
			if err := json.Unmarshal(raw, &body); err != nil {
				writeJSONError(w, http.StatusBadRequest, "invalid_json", "Invalid JSON payload.")
				return
			}
			if repoID == "" {
				repoID = strings.TrimSpace(body.Repo)
			}
			if extID == "" {
				extID = strings.TrimSpace(body.Extension)
			}
		}
	}
	if extID == "" {
		writeJSONError(w, http.StatusBadRequest, "missing_extension", "Provide an extension identifier to test.")
		return
	}
	target, _, _, _, _ := resolveSDLCTargetByID(repoID, provider)
	res, err := host.TestExtension(r.Context(), target, extID)
	if err != nil {
		if errors.Is(err, sdlc.ErrExtensionNotFound) {
			writeJSONError(w, http.StatusNotFound, "extension_not_found", "Requested SDLC extension is not registered.")
			return
		}
		writeJSONError(w, http.StatusInternalServerError, "sdlc_test_error", "Extension health test failed.")
		return
	}
	writeJSON(w, http.StatusOK, res)
}
