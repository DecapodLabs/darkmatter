package server

import (
	"encoding/json"
	"io"
	"net/http"
	"strings"

	"github.com/DecapodLabs/darkmatter/internal/controlplane"
	"github.com/DecapodLabs/darkmatter/internal/delivery"
	"github.com/DecapodLabs/darkmatter/internal/diligence"
	"github.com/DecapodLabs/darkmatter/internal/sdlc"
	"github.com/DecapodLabs/darkmatter/internal/sdlc/connectors"
	"github.com/DecapodLabs/darkmatter/internal/vaultbridge"
	"github.com/DecapodLabs/darkmatter/internal/warroom"
)

const maxControlPlaneBodyBytes = 64 * 1024

func isControlPlanePath(p string) bool {
	return p == "/api/v1/control-plane" || strings.HasPrefix(p, "/api/v1/control-plane/")
}

func parseControlPlaneDomainPath(path string) (string, bool) {
	const prefix = "/api/v1/control-plane/domain/"
	if !strings.HasPrefix(path, prefix) {
		return "", false
	}
	raw := strings.TrimSpace(strings.TrimPrefix(path, prefix))
	if raw == "" || strings.Contains(raw, "/") {
		return "", false
	}
	return raw, true
}

func resolveControlPlaneCaller(
	r *http.Request,
	provider SnapshotProvider,
	hostedConnected bool,
	remoteViewActive bool,
	remotePrincipal RemoteViewPrincipal,
) (controlplane.CallerContext, sdlc.RepoTarget, int, string, string) {
	q := r.URL.Query()
	env, okE := validateWave3BQueryToken(q.Get("env"))
	if !okE {
		return controlplane.CallerContext{}, sdlc.RepoTarget{}, http.StatusBadRequest, "invalid_query_param", "Invalid env query parameter."
	}
	rawRepoKey, okRK := validateWave3BQueryToken(q.Get("repository_key"))
	if !okRK {
		return controlplane.CallerContext{}, sdlc.RepoTarget{}, http.StatusBadRequest, "invalid_query_param", "Invalid repository_key query parameter."
	}

	target, isFixture, status, code, msg := resolveSDLCTarget(r, provider)
	if status != http.StatusOK {
		return controlplane.CallerContext{}, sdlc.RepoTarget{}, status, code, msg
	}

	repoID := nonEmptyStr(target.RepoID, "default")
	caller := controlplane.CallerContext{
		RepoID:             repoID,
		RepositoryKey:      rawRepoKey,
		Environment:        nonEmptyStr(env, "default"),
		HostedConnected:    hostedConnected && !remoteViewActive,
		RemoteViewReadOnly: remoteViewActive,
		Fixture:            isFixture,
	}

	if remoteViewActive {
		if rawRepoKey != "" && rawRepoKey != repoID {
			allowed := false
			for _, ar := range remotePrincipal.AllowedRepos {
				if ar == rawRepoKey {
					allowed = true
					break
				}
			}
			if !allowed {
				return controlplane.CallerContext{}, sdlc.RepoTarget{}, http.StatusForbidden, "repository_forbidden", "Requested repository_key is outside the remote viewer allowlist."
			}
		}

		caller.Role = controlplane.RoleOverseer
		caller.AAL = controlplane.AAL1
		caller.Principal = nonEmptyStr(remotePrincipal.Principal, "remote-observer")
		caller.PrincipalKind = "Human"
		caller.OrgID = nonEmptyStr(remotePrincipal.OrgID, "remote-org")
		caller.AllowedRepos = append([]string(nil), remotePrincipal.AllowedRepos...)
		return caller, target, http.StatusOK, "", ""
	}

	rawRole := strings.TrimSpace(r.Header.Get("X-Darkmatter-Role"))
	if rawRole == "" {
		rawRole = strings.TrimSpace(q.Get("role"))
	}
	if rawRole != "" {
		parsedRole, ok := controlplane.ParseRole(rawRole)
		if !ok {
			return controlplane.CallerContext{}, sdlc.RepoTarget{}, http.StatusBadRequest, "invalid_role", "Supported roles are org_admin, contributor, and overseer."
		}
		caller.Role = parsedRole
	} else {
		caller.Role = controlplane.RoleOrgAdmin
	}

	rawAAL := strings.TrimSpace(r.Header.Get("X-Darkmatter-AAL"))
	if rawAAL == "" {
		rawAAL = strings.TrimSpace(q.Get("aal"))
	}
	if rawAAL != "" {
		parsedAAL, ok := controlplane.ParseAAL(rawAAL)
		if !ok {
			return controlplane.CallerContext{}, sdlc.RepoTarget{}, http.StatusBadRequest, "invalid_aal", "Supported AAL values are aal1, aal2, and aal3."
		}
		caller.AAL = parsedAAL
	} else {
		caller.AAL = controlplane.AAL1
	}

	rawPrincipal := strings.TrimSpace(r.Header.Get("X-Darkmatter-Principal"))
	if rawPrincipal == "" {
		rawPrincipal = strings.TrimSpace(q.Get("principal"))
	}
	if rawPrincipal != "" {
		cleanP, okP := validateWave3BQueryToken(rawPrincipal)
		if !okP {
			return controlplane.CallerContext{}, sdlc.RepoTarget{}, http.StatusBadRequest, "invalid_principal", "Invalid principal parameter."
		}
		caller.Principal = cleanP
	}

	rawOrg := strings.TrimSpace(r.Header.Get("X-Darkmatter-Org"))
	if rawOrg == "" {
		rawOrg = strings.TrimSpace(q.Get("org"))
	}
	if rawOrg != "" {
		cleanO, okO := validateWave3BQueryToken(rawOrg)
		if !okO {
			return controlplane.CallerContext{}, sdlc.RepoTarget{}, http.StatusBadRequest, "invalid_org", "Invalid org parameter."
		}
		caller.OrgID = cleanO
	}

	return caller, target, http.StatusOK, "", ""
}

func buildControlPlaneInput(
	r *http.Request,
	caller controlplane.CallerContext,
	target sdlc.RepoTarget,
	provider SnapshotProvider,
	sdlcHost *sdlc.Host,
	connReg *connectors.Registry,
	deliveryPlane *delivery.Plane,
	vBridge *vaultbridge.Bridge,
	wrStore *warroom.Store,
	groupManifestPath string,
	airGapMode bool,
	sovereignRegion string,
	partnerGrants []diligence.PartnerGrant,
	amnionEnabled bool,
) controlplane.BuildInput {
	repos, _ := collectRepositorySummaries(r.Context(), provider)
	if len(caller.AllowedRepos) == 0 && len(repos) > 0 {
		ids := make([]string, 0, len(repos))
		for _, rep := range repos {
			if rep.ID != "" {
				ids = append(ids, rep.ID)
			}
		}
		caller.AllowedRepos = ids
	}
	return controlplane.BuildInput{
		Caller:            caller,
		RepoRoot:          target.RepoRoot,
		Repositories:      repos,
		SDLCHost:          sdlcHost,
		ConnectorRegistry: connReg,
		DeliveryPlane:     deliveryPlane,
		VaultBridge:       vBridge,
		WarRoomStore:      wrStore,
		GroupManifestPath: groupManifestPath,
		AirGapMode:        airGapMode,
		SovereignRegion:   sovereignRegion,
		PartnerGrants:     partnerGrants,
		AmnionEnabled:     amnionEnabled,
	}
}

func writeControlPlanePolicyError(w http.ResponseWriter, pe *controlplane.PolicyError) {
	status := pe.HTTPStatus
	if status == 0 {
		status = http.StatusForbidden
	}
	payload := map[string]any{
		"error":            pe.Code,
		"message":          pe.Message,
		"grants_readiness": false,
	}
	if pe.StepUpRequired {
		payload["step_up_required"] = true
		payload["step_up_command"] = pe.StepUpCommand
	}
	if pe.Receipt != nil {
		payload["receipt"] = pe.Receipt
	}
	writeJSON(w, status, payload)
}

func serveControlPlaneManifest(
	w http.ResponseWriter,
	r *http.Request,
	cpStore *controlplane.Store,
	provider SnapshotProvider,
	sdlcHost *sdlc.Host,
	connReg *connectors.Registry,
	deliveryPlane *delivery.Plane,
	vBridge *vaultbridge.Bridge,
	wrStore *warroom.Store,
	groupManifestPath string,
	airGapMode bool,
	sovereignRegion string,
	partnerGrants []diligence.PartnerGrant,
	amnionEnabled bool,
	hostedConnected bool,
	remoteViewActive bool,
	remotePrincipal RemoteViewPrincipal,
) {
	caller, target, status, code, msg := resolveControlPlaneCaller(r, provider, hostedConnected, remoteViewActive, remotePrincipal)
	if status != http.StatusOK {
		writeJSONError(w, status, code, msg)
		return
	}
	in := buildControlPlaneInput(
		r, caller, target, provider, sdlcHost, connReg, deliveryPlane, vBridge, wrStore,
		groupManifestPath, airGapMode, sovereignRegion, partnerGrants, amnionEnabled,
	)
	writeJSON(w, http.StatusOK, cpStore.BuildManifest(r.Context(), in))
}

func serveControlPlaneAgentConfig(
	w http.ResponseWriter,
	r *http.Request,
	cpStore *controlplane.Store,
	provider SnapshotProvider,
	sdlcHost *sdlc.Host,
	connReg *connectors.Registry,
	deliveryPlane *delivery.Plane,
	vBridge *vaultbridge.Bridge,
	wrStore *warroom.Store,
	groupManifestPath string,
	airGapMode bool,
	sovereignRegion string,
	partnerGrants []diligence.PartnerGrant,
	amnionEnabled bool,
	hostedConnected bool,
	remoteViewActive bool,
	remotePrincipal RemoteViewPrincipal,
) {
	caller, target, status, code, msg := resolveControlPlaneCaller(r, provider, hostedConnected, remoteViewActive, remotePrincipal)
	if status != http.StatusOK {
		writeJSONError(w, status, code, msg)
		return
	}
	in := buildControlPlaneInput(
		r, caller, target, provider, sdlcHost, connReg, deliveryPlane, vBridge, wrStore,
		groupManifestPath, airGapMode, sovereignRegion, partnerGrants, amnionEnabled,
	)
	writeJSON(w, http.StatusOK, cpStore.BuildAgentEffectiveConfig(r.Context(), in))
}

func serveControlPlaneDomainGet(
	w http.ResponseWriter,
	r *http.Request,
	rawDomain string,
	cpStore *controlplane.Store,
	provider SnapshotProvider,
	sdlcHost *sdlc.Host,
	connReg *connectors.Registry,
	deliveryPlane *delivery.Plane,
	vBridge *vaultbridge.Bridge,
	wrStore *warroom.Store,
	groupManifestPath string,
	airGapMode bool,
	sovereignRegion string,
	partnerGrants []diligence.PartnerGrant,
	amnionEnabled bool,
	hostedConnected bool,
	remoteViewActive bool,
	remotePrincipal RemoteViewPrincipal,
) {
	domainID, ok := controlplane.ParseDomainID(rawDomain)
	if !ok {
		writeJSONError(w, http.StatusNotFound, controlplane.ErrCodeUnknownDomain, "Unknown control-plane domain.")
		return
	}
	caller, target, status, code, msg := resolveControlPlaneCaller(r, provider, hostedConnected, remoteViewActive, remotePrincipal)
	if status != http.StatusOK {
		writeJSONError(w, status, code, msg)
		return
	}
	in := buildControlPlaneInput(
		r, caller, target, provider, sdlcHost, connReg, deliveryPlane, vBridge, wrStore,
		groupManifestPath, airGapMode, sovereignRegion, partnerGrants, amnionEnabled,
	)
	resp, pe := cpStore.BuildDomainDetail(r.Context(), domainID, in)
	if pe != nil {
		writeControlPlanePolicyError(w, pe)
		return
	}
	writeJSON(w, http.StatusOK, resp)
}

func decodeBoundedControlPlaneJSON(w http.ResponseWriter, r *http.Request, dst *controlplane.MutationRequest) bool {
	if r.Body == nil {
		writeJSONError(w, http.StatusBadRequest, "missing_body", "JSON request body is required.")
		return false
	}
	raw, err := io.ReadAll(io.LimitReader(r.Body, maxControlPlaneBodyBytes+1))
	if err != nil || len(raw) > maxControlPlaneBodyBytes {
		writeJSONError(w, http.StatusBadRequest, "invalid_body", "Request body exceeds 64 KiB limit.")
		return false
	}
	if len(strings.TrimSpace(string(raw))) == 0 {
		writeJSONError(w, http.StatusBadRequest, "missing_body", "JSON request body is required.")
		return false
	}

	var probe any
	if err := json.Unmarshal(raw, &probe); err != nil {
		writeJSONError(w, http.StatusBadRequest, "invalid_json", "Invalid JSON payload.")
		return false
	}
	if found, reason := controlplane.DetectPlaintextSecretInAny(probe); found {
		writeJSON(w, http.StatusBadRequest, map[string]any{
			"error":            controlplane.ErrCodePlaintextSecretForbidden,
			"message":          "Plaintext secrets, tokens, PEM keys, or credential DSNs are strictly forbidden (" + reason + "); use decapod.secret.ref.v1 references instead.",
			"grants_readiness": false,
		})
		return false
	}
	if badKey, found := findForbiddenSecretField(probe); found {
		writeJSON(w, http.StatusBadRequest, map[string]any{
			"error":            controlplane.ErrCodePlaintextSecretForbidden,
			"message":          "Plaintext secret field " + badKey + " is strictly forbidden; use decapod.secret.ref.v1 references instead.",
			"grants_readiness": false,
		})
		return false
	}
	if err := json.Unmarshal(raw, dst); err != nil {
		writeJSONError(w, http.StatusBadRequest, "invalid_json", "Invalid JSON payload.")
		return false
	}
	return true
}

func serveControlPlaneDomainPost(
	w http.ResponseWriter,
	r *http.Request,
	rawDomain string,
	cpStore *controlplane.Store,
	provider SnapshotProvider,
	sdlcHost *sdlc.Host,
	connReg *connectors.Registry,
	deliveryPlane *delivery.Plane,
	vBridge *vaultbridge.Bridge,
	wrStore *warroom.Store,
	groupManifestPath string,
	airGapMode bool,
	sovereignRegion string,
	partnerGrants []diligence.PartnerGrant,
	amnionEnabled bool,
	hostedConnected bool,
	verifyToken func(string) bool,
) {
	if !verifyDeliveryControlAuth(w, r, verifyToken) {
		return
	}
	domainID, ok := controlplane.ParseDomainID(rawDomain)
	if !ok {
		writeJSONError(w, http.StatusNotFound, controlplane.ErrCodeUnknownDomain, "Unknown control-plane domain.")
		return
	}
	caller, target, status, code, msg := resolveControlPlaneCaller(r, provider, hostedConnected, false, RemoteViewPrincipal{})
	if status != http.StatusOK {
		writeJSONError(w, status, code, msg)
		return
	}

	if caller.Role == controlplane.RoleOverseer {
		writeJSON(w, http.StatusForbidden, map[string]any{
			"error":            controlplane.ErrCodeControlPlaneReadOnly,
			"message":          "Control-plane mutations are strictly forbidden for Observer (overseer) principals.",
			"read_only":        true,
			"grants_readiness": false,
		})
		return
	}
	var req controlplane.MutationRequest
	if !decodeBoundedControlPlaneJSON(w, r, &req) {
		return
	}
	in := buildControlPlaneInput(
		r, caller, target, provider, sdlcHost, connReg, deliveryPlane, vBridge, wrStore,
		groupManifestPath, airGapMode, sovereignRegion, partnerGrants, amnionEnabled,
	)
	res, pe := cpStore.ExecuteMutation(r.Context(), domainID, in, req)
	if pe != nil {
		writeControlPlanePolicyError(w, pe)
		return
	}
	writeJSON(w, http.StatusOK, res)
}
