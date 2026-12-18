package server

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"

	"github.com/DecapodLabs/darkmatter/internal/amnionbridge"
	"github.com/DecapodLabs/darkmatter/internal/delivery"
	"github.com/DecapodLabs/darkmatter/internal/loopback"
	"github.com/DecapodLabs/darkmatter/internal/manifold"
	"github.com/DecapodLabs/darkmatter/internal/sdlc"
	"github.com/DecapodLabs/darkmatter/internal/sdlc/connectors"
)

const maxDeliveryBodyBytes = 64 * 1024

func parseConnectorSubroute(path string) (connectorID, action string, ok bool) {
	const prefix = "/api/sdlc/v1/connectors/"
	if !strings.HasPrefix(path, prefix) {
		return "", "", false
	}
	rest := strings.TrimPrefix(path, prefix)
	parts := strings.Split(rest, "/")
	if len(parts) != 2 {
		return "", "", false
	}
	id := strings.TrimSpace(parts[0])
	act := strings.TrimSpace(parts[1])
	if id == "" || (act != "observe" && act != "health") {
		return "", "", false
	}
	return id, act, true
}

func serveSDLCConnectorsList(w http.ResponseWriter, r *http.Request, provider SnapshotProvider, reg *connectors.Registry) {
	var anchorPtr *sdlc.Anchor
	if strings.TrimSpace(r.URL.Query().Get("repo")) != "" {
		target, isFixture, status, code, msg := resolveSDLCTarget(r, provider)
		if status != http.StatusOK {
			writeJSONError(w, status, code, msg)
			return
		}
		if isFixture {
			a := sdlc.Anchor{RepoID: "fixture"}
			anchorPtr = &a
		} else {
			a := sdlc.ResolveAnchor(r.Context(), target)
			anchorPtr = &a
		}
	}
	writeJSON(w, http.StatusOK, reg.List(r.Context(), anchorPtr))
}

func serveSDLCConnectorObserve(w http.ResponseWriter, r *http.Request, provider SnapshotProvider, reg *connectors.Registry, connectorID string) {
	target, isFixture, status, code, msg := resolveSDLCTarget(r, provider)
	if status != http.StatusOK {
		writeJSONError(w, status, code, msg)
		return
	}
	comp := strings.TrimSpace(r.URL.Query().Get("component"))
	if comp != "" && !manifold.ValidateComponentParam(comp) {
		writeJSONError(w, http.StatusBadRequest, "invalid_component", "Invalid component identifier.")
		return
	}

	var anchor sdlc.Anchor
	var hints *sdlc.RepoHints
	if isFixture {
		anchor = sdlc.Anchor{RepoID: "fixture"}
	} else {
		anchor = sdlc.ResolveAnchor(r.Context(), target)
		if loaded, err := sdlc.LoadRepoHints(target.RepoRoot); err == nil {
			hints = loaded
		}
	}

	obs, err := reg.Observe(r.Context(), connectorID, anchor, hints, comp)
	if err != nil {
		if errors.Is(err, connectors.ErrConnectorNotFound) {
			writeJSONError(w, http.StatusNotFound, "connector_not_found", "Requested read-only connector is not registered.")
			return
		}
		writeJSONError(w, http.StatusInternalServerError, "connector_observation_error", "Unable to collect connector observation.")
		return
	}
	writeJSON(w, http.StatusOK, obs)
}

func serveSDLCConnectorHealth(w http.ResponseWriter, r *http.Request, provider SnapshotProvider, reg *connectors.Registry, connectorID string) {
	target, isFixture, status, code, msg := resolveSDLCTarget(r, provider)
	if status != http.StatusOK {
		writeJSONError(w, status, code, msg)
		return
	}
	var anchor sdlc.Anchor
	if isFixture {
		anchor = sdlc.Anchor{RepoID: "fixture"}
	} else {
		anchor = sdlc.ResolveAnchor(r.Context(), target)
	}
	h, err := reg.Health(r.Context(), connectorID, &anchor)
	if err != nil {
		if errors.Is(err, connectors.ErrConnectorNotFound) {
			writeJSONError(w, http.StatusNotFound, "connector_not_found", "Requested read-only connector is not registered.")
			return
		}
		writeJSONError(w, http.StatusInternalServerError, "connector_health_error", "Unable to check connector health.")
		return
	}
	writeJSON(w, http.StatusOK, h)
}

func verifyDeliveryControlAuth(w http.ResponseWriter, r *http.Request, verifyToken func(string) bool) bool {
	if reason := loopback.RequestRejection(r); reason != "" {
		writeJSONError(w, http.StatusForbidden, "forbidden_origin", reason)
		return false
	}
	if verifyToken == nil || !verifyToken(r.Header.Get(amnionbridge.SessionTokenHeader)) {
		writeJSONError(w, http.StatusUnauthorized, "unauthorized", "Missing or invalid X-Amnion-Token.")
		return false
	}
	return true
}

func decodeBoundedDeliveryJSON(w http.ResponseWriter, r *http.Request, dst any) bool {
	if r.Body == nil {
		writeJSONError(w, http.StatusBadRequest, "missing_body", "JSON request body is required.")
		return false
	}
	raw, err := io.ReadAll(io.LimitReader(r.Body, maxDeliveryBodyBytes+1))
	if err != nil || len(raw) > maxDeliveryBodyBytes {
		writeJSONError(w, http.StatusBadRequest, "invalid_body", "Request body exceeds size limit.")
		return false
	}
	if len(strings.TrimSpace(string(raw))) == 0 {
		writeJSONError(w, http.StatusBadRequest, "missing_body", "JSON request body is required.")
		return false
	}
	if err := json.Unmarshal(raw, dst); err != nil {
		writeJSONError(w, http.StatusBadRequest, "invalid_json", "Invalid JSON payload.")
		return false
	}
	return true
}

func writeDeliveryPolicyError(w http.ResponseWriter, pe *delivery.PolicyError) {
	status := pe.HTTPStatus
	if status == 0 {
		status = http.StatusForbidden
	}
	payload := map[string]any{
		"error":            pe.Code,
		"message":          pe.Message,
		"grants_readiness": false,
	}
	if pe.Receipt != nil {
		payload["receipt"] = pe.Receipt
	}
	writeJSON(w, status, payload)
}

func resolveDeliveryRepoID(r *http.Request, bodyRepo string, provider SnapshotProvider) (string, int, string, string) {
	repoID := strings.TrimSpace(bodyRepo)
	if repoID == "" {
		repoID = strings.TrimSpace(r.URL.Query().Get("repo"))
	}
	target, _, status, code, msg := resolveSDLCTargetByID(repoID, provider)
	if status != http.StatusOK {
		return "", status, code, msg
	}
	return target.RepoID, http.StatusOK, "", ""
}

func serveDeliveryPolicyGet(w http.ResponseWriter, r *http.Request, provider SnapshotProvider, plane *delivery.Plane) {
	repoID, status, code, msg := resolveDeliveryRepoID(r, "", provider)
	if status != http.StatusOK {
		writeJSONError(w, status, code, msg)
		return
	}
	env := strings.TrimSpace(r.URL.Query().Get("env"))
	writeJSON(w, http.StatusOK, plane.GetPolicy(repoID, env))
}

func serveDeliveryPolicyPost(w http.ResponseWriter, r *http.Request, provider SnapshotProvider, plane *delivery.Plane, verifyToken func(string) bool) {
	if !verifyDeliveryControlAuth(w, r, verifyToken) {
		return
	}
	var body struct {
		Action           string                       `json:"action,omitempty"`
		RepoID           string                       `json:"repo_id,omitempty"`
		Environment      string                       `json:"environment,omitempty"`
		Actor            string                       `json:"actor,omitempty"`
		Reason           string                       `json:"reason,omitempty"`
		Policy           *delivery.EnvironmentPolicy  `json:"policy,omitempty"`
	}
	if !decodeBoundedDeliveryJSON(w, r, &body) {
		return
	}
	repoHint := body.RepoID
	if repoHint == "" && body.Policy != nil {
		repoHint = body.Policy.RepoID
	}
	repoID, status, code, msg := resolveDeliveryRepoID(r, repoHint, provider)
	if status != http.StatusOK {
		writeJSONError(w, status, code, msg)
		return
	}

	switch strings.ToLower(strings.TrimSpace(body.Action)) {
	case "kill_switch":
		resp, rec := plane.EngageKillSwitch(repoID, body.Environment, body.Actor, body.Reason)
		writeJSON(w, http.StatusOK, map[string]any{"policy_state": resp, "receipt": rec})
		return
	case "pause_hooks":
		resp, rec := plane.PauseHooks(repoID, body.Environment, body.Actor, body.Reason, true)
		writeJSON(w, http.StatusOK, map[string]any{"policy_state": resp, "receipt": rec})
		return
	case "resume_hooks":
		resp, rec := plane.PauseHooks(repoID, body.Environment, body.Actor, body.Reason, false)
		writeJSON(w, http.StatusOK, map[string]any{"policy_state": resp, "receipt": rec})
		return
	default:
		if body.Policy == nil {
			writeJSONError(w, http.StatusBadRequest, "missing_policy", "Provide policy object or action (kill_switch | pause_hooks | resume_hooks).")
			return
		}
		pol := *body.Policy
		pol.RepoID = repoID
		if pol.Environment == "" {
			pol.Environment = body.Environment
		}
		resp, rec, err := plane.SetPolicy(pol, body.Actor)
		if err != nil {
			writeJSONError(w, http.StatusBadRequest, "invalid_policy", err.Error())
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"policy_state": resp, "receipt": rec})
	}
}

func serveDeliveryAdapters(w http.ResponseWriter, _ *http.Request, plane *delivery.Plane) {
	writeJSON(w, http.StatusOK, plane.ListAdapters())
}

func serveDeliveryPreview(w http.ResponseWriter, r *http.Request, provider SnapshotProvider, plane *delivery.Plane, verifyToken func(string) bool) {
	if !verifyDeliveryControlAuth(w, r, verifyToken) {
		return
	}
	var req delivery.DeliveryRequest
	if !decodeBoundedDeliveryJSON(w, r, &req) {
		return
	}
	repoID, status, code, msg := resolveDeliveryRepoID(r, req.Target.RepoID, provider)
	if status != http.StatusOK {
		writeJSONError(w, status, code, msg)
		return
	}
	req.Target.RepoID = repoID
	rec, pe := plane.Preview(r.Context(), req)
	if pe != nil {
		writeDeliveryPolicyError(w, pe)
		return
	}
	writeJSON(w, http.StatusOK, rec)
}

func serveDeliveryExecute(w http.ResponseWriter, r *http.Request, provider SnapshotProvider, plane *delivery.Plane, verifyToken func(string) bool) {
	if !verifyDeliveryControlAuth(w, r, verifyToken) {
		return
	}
	var req delivery.DeliveryRequest
	if !decodeBoundedDeliveryJSON(w, r, &req) {
		return
	}
	repoID, status, code, msg := resolveDeliveryRepoID(r, req.Target.RepoID, provider)
	if status != http.StatusOK {
		writeJSONError(w, status, code, msg)
		return
	}
	req.Target.RepoID = repoID
	rec, pe := plane.Execute(r.Context(), req)
	if pe != nil {
		writeDeliveryPolicyError(w, pe)
		return
	}
	writeJSON(w, http.StatusOK, rec)
}

func serveDeliveryRollback(w http.ResponseWriter, r *http.Request, provider SnapshotProvider, plane *delivery.Plane, verifyToken func(string) bool) {
	if !verifyDeliveryControlAuth(w, r, verifyToken) {
		return
	}
	var req delivery.DeliveryRequest
	if !decodeBoundedDeliveryJSON(w, r, &req) {
		return
	}
	repoID, status, code, msg := resolveDeliveryRepoID(r, req.Target.RepoID, provider)
	if status != http.StatusOK {
		writeJSONError(w, status, code, msg)
		return
	}
	req.Target.RepoID = repoID
	rec, pe := plane.Rollback(r.Context(), req)
	if pe != nil {
		writeDeliveryPolicyError(w, pe)
		return
	}
	writeJSON(w, http.StatusOK, rec)
}

func serveDeliveryHooksGet(w http.ResponseWriter, r *http.Request, provider SnapshotProvider, plane *delivery.Plane) {
	repoID, status, code, msg := resolveDeliveryRepoID(r, "", provider)
	if status != http.StatusOK {
		writeJSONError(w, status, code, msg)
		return
	}
	writeJSON(w, http.StatusOK, plane.ListHooks(repoID))
}

func serveDeliveryHooksPost(w http.ResponseWriter, r *http.Request, provider SnapshotProvider, plane *delivery.Plane, verifyToken func(string) bool) {
	if !verifyDeliveryControlAuth(w, r, verifyToken) {
		return
	}
	var req delivery.HookRequest
	if !decodeBoundedDeliveryJSON(w, r, &req) {
		return
	}
	repoID, status, code, msg := resolveDeliveryRepoID(r, req.Target.RepoID, provider)
	if status != http.StatusOK {
		writeJSONError(w, status, code, msg)
		return
	}
	req.Target.RepoID = repoID
	res, pe := plane.EmitHook(r.Context(), req)
	if pe != nil {
		writeDeliveryPolicyError(w, pe)
		return
	}
	writeJSON(w, http.StatusOK, res)
}

func serveDeliveryReceipts(w http.ResponseWriter, r *http.Request, provider SnapshotProvider, plane *delivery.Plane) {
	repoID, status, code, msg := resolveDeliveryRepoID(r, "", provider)
	if status != http.StatusOK {
		writeJSONError(w, status, code, msg)
		return
	}
	writeJSON(w, http.StatusOK, plane.ListReceipts(repoID))
}
