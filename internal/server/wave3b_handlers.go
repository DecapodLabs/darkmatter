package server

import (
	"context"
	"net/http"
	"strings"

	"github.com/DecapodLabs/darkmatter/internal/delivery"
	"github.com/DecapodLabs/darkmatter/internal/identity"
	"github.com/DecapodLabs/darkmatter/internal/lenses"
	"github.com/DecapodLabs/darkmatter/internal/sdlc"
	"github.com/DecapodLabs/darkmatter/internal/snapshot"
	"github.com/DecapodLabs/darkmatter/internal/vaultbridge"
)

const maxWave3BQueryParamBytes = 160

func validateWave3BQueryToken(raw string) (string, bool) {
	s := strings.TrimSpace(raw)
	if len(s) > maxWave3BQueryParamBytes || strings.Contains(s, "..") {
		return "", false
	}
	for i := 0; i < len(s); i++ {
		if s[i] <= 0x20 || s[i] == 0x7f {
			return "", false
		}
	}
	return s, true
}

func readOptionalSnapshot(ctx context.Context, provider SnapshotProvider, repoID string) *snapshot.Snapshot {
	if provider == nil {
		return nil
	}
	if mp, ok := provider.(MultiRepoProvider); ok {
		if snap, found, err := mp.ReadRepositorySnapshot(ctx, repoID); err == nil && found {
			return &snap
		}
		return nil
	}
	if snap, err := provider.ReadSnapshot(ctx); err == nil {
		return &snap
	}
	return nil
}

func observeOptionalSDLC(ctx context.Context, host *sdlc.Host, target sdlc.RepoTarget) *sdlc.AggregatedObservation {
	if host == nil || strings.TrimSpace(target.RepoRoot) == "" {
		return nil
	}
	if agg, err := host.Observe(ctx, sdlc.ObserveRequest{
		RepoID:   target.RepoID,
		RepoRoot: target.RepoRoot,
	}); err == nil {
		return &agg
	}
	return nil
}

func serveSecurityLens(
	w http.ResponseWriter,
	r *http.Request,
	provider SnapshotProvider,
	sdlcHost *sdlc.Host,
	vBridge *vaultbridge.Bridge,
	remoteViewActive bool,
) {
	q := r.URL.Query()
	purl, okP := validateWave3BQueryToken(q.Get("purl"))
	cve, okC := validateWave3BQueryToken(q.Get("cve"))
	if !okP || !okC {
		writeJSONError(w, http.StatusBadRequest, "invalid_query_param", "Query parameters purl/cve exceed length or character bounds.")
		return
	}

	target, isFixture, status, code, msg := resolveSDLCTarget(r, provider)
	if status != http.StatusOK {
		writeJSONError(w, status, code, msg)
		return
	}

	if isFixture {
		resp := lenses.BuildSecurityLens(r.Context(), lenses.SecurityLensInput{
			RepoID:             "fixture",
			QueryPURL:          purl,
			QueryCVE:           cve,
			RemoteViewReadOnly: remoteViewActive,
			Fixture:            true,
		})
		writeJSON(w, http.StatusOK, resp)
		return
	}

	anchor := sdlc.ResolveAnchor(r.Context(), target)
	obs := observeOptionalSDLC(r.Context(), sdlcHost, target)
	var vStatus *vaultbridge.StatusResponse

	if !remoteViewActive && vBridge != nil {
		st := vBridge.Status(r.Context(), false)
		vStatus = &st
	}

	resp := lenses.BuildSecurityLens(r.Context(), lenses.SecurityLensInput{
		RepoID:             target.RepoID,
		RepoRoot:           target.RepoRoot,
		Anchor:             anchor,
		SDLCObs:            obs,
		VaultStatus:        vStatus,
		QueryPURL:          purl,
		QueryCVE:           cve,
		RemoteViewReadOnly: remoteViewActive,
		Fixture:            false,
	})
	writeJSON(w, http.StatusOK, resp)
}

func serveInquisitionCockpit(
	w http.ResponseWriter,
	r *http.Request,
	provider SnapshotProvider,
	sdlcHost *sdlc.Host,
	remoteViewActive bool,
) {
	alertFilter, ok := validateWave3BQueryToken(r.URL.Query().Get("alert"))
	if !ok {
		writeJSONError(w, http.StatusBadRequest, "invalid_query_param", "Query parameter alert exceeds length or character bounds.")
		return
	}

	target, isFixture, status, code, msg := resolveSDLCTarget(r, provider)
	if status != http.StatusOK {
		writeJSONError(w, status, code, msg)
		return
	}

	if isFixture {
		resp := lenses.BuildInquisitionCockpit(r.Context(), lenses.InquisitionInput{
			RepoID:             "fixture",
			AlertFilter:        alertFilter,
			RemoteViewReadOnly: remoteViewActive,
			Fixture:            true,
		})
		writeJSON(w, http.StatusOK, resp)
		return
	}

	anchor := sdlc.ResolveAnchor(r.Context(), target)
	snap := readOptionalSnapshot(r.Context(), provider, target.RepoID)
	obs := observeOptionalSDLC(r.Context(), sdlcHost, target)

	resp := lenses.BuildInquisitionCockpit(r.Context(), lenses.InquisitionInput{
		RepoID:             target.RepoID,
		RepoRoot:           target.RepoRoot,
		Anchor:             anchor,
		Snapshot:           snap,
		SDLCObs:            obs,
		AlertFilter:        alertFilter,
		RemoteViewReadOnly: remoteViewActive,
		Fixture:            false,
	})
	writeJSON(w, http.StatusOK, resp)
}

func serveSteeringOverview(
	w http.ResponseWriter,
	r *http.Request,
	provider SnapshotProvider,
	sdlcHost *sdlc.Host,
	vBridge *vaultbridge.Bridge,
	deliveryPlane *delivery.Plane,
	amnionEnabled bool,
	remoteViewActive bool,
	remotePrincipal RemoteViewPrincipal,
) {
	q := r.URL.Query()
	env, okE := validateWave3BQueryToken(q.Get("env"))
	fw, okF := validateWave3BQueryToken(q.Get("framework"))
	if !okE || !okF {
		writeJSONError(w, http.StatusBadRequest, "invalid_query_param", "Query parameters env/framework exceed length or character bounds.")
		return
	}
	if fw != "" {
		switch strings.ToUpper(fw) {
		case "SOC2", "ISO-27001", "HIPAA", "DORA", "EU-AI-ACT":
		default:
			writeJSONError(w, http.StatusBadRequest, "invalid_framework", "Supported compliance frameworks are SOC2, ISO-27001, HIPAA, DORA, and EU-AI-Act.")
			return
		}
	}

	target, isFixture, status, code, msg := resolveSDLCTarget(r, provider)
	if status != http.StatusOK {
		writeJSONError(w, status, code, msg)
		return
	}

	var authorizedRepos []string
	if remoteViewActive {
		authorizedRepos = append([]string(nil), remotePrincipal.AllowedRepos...)
	} else if mr, ok := provider.(ManifoldRepoResolver); ok {
		for _, rt := range mr.ListRepoRoots() {
			if rt.ID != "" {
				authorizedRepos = append(authorizedRepos, rt.ID)
			}
		}
	}

	if isFixture {
		resp := lenses.BuildSteeringOverview(r.Context(), lenses.SteeringInput{
			RepoID:             "fixture",
			Environment:        env,
			FrameworkFilter:    fw,
			DeliveryPlane:      deliveryPlane,
			AuthorizedRepos:    authorizedRepos,
			AmnionEnabled:      amnionEnabled,
			RemoteViewReadOnly: remoteViewActive,
			Fixture:            true,
		})
		writeJSON(w, http.StatusOK, resp)
		return
	}

	anchor := sdlc.ResolveAnchor(r.Context(), target)
	snap := readOptionalSnapshot(r.Context(), provider, target.RepoID)
	obs := observeOptionalSDLC(r.Context(), sdlcHost, target)
	var vStatus *vaultbridge.StatusResponse
	if !remoteViewActive && vBridge != nil {
		st := vBridge.Status(r.Context(), false)
		vStatus = &st
	}
	secLens := lenses.BuildSecurityLens(r.Context(), lenses.SecurityLensInput{
		RepoID:             target.RepoID,
		RepoRoot:           target.RepoRoot,
		Anchor:             anchor,
		SDLCObs:            obs,
		VaultStatus:        vStatus,
		RemoteViewReadOnly: remoteViewActive,
		Fixture:            false,
	})

	resp := lenses.BuildSteeringOverview(r.Context(), lenses.SteeringInput{
		RepoID:             target.RepoID,
		RepoRoot:           target.RepoRoot,
		Environment:        env,
		FrameworkFilter:    fw,
		Anchor:             anchor,
		Snapshot:           snap,
		SDLCObs:            obs,
		SecurityLens:       &secLens,
		DeliveryPlane:      deliveryPlane,
		AuthorizedRepos:    authorizedRepos,
		AmnionEnabled:      amnionEnabled,
		RemoteViewReadOnly: remoteViewActive,
		Fixture:            false,
	})
	writeJSON(w, http.StatusOK, resp)
}

func serveIdentityCockpit(
	w http.ResponseWriter,
	r *http.Request,
	provider SnapshotProvider,
	sdlcHost *sdlc.Host,
	deliveryPlane *delivery.Plane,
	remoteAuth *RemoteViewAuthorizer,
	remoteViewActive bool,
	remotePrincipal RemoteViewPrincipal,
) {
	q := r.URL.Query()
	env, okE := validateWave3BQueryToken(q.Get("env"))
	principalFilter, okP := validateWave3BQueryToken(q.Get("principal"))
	ouFilter, okO := validateWave3BQueryToken(q.Get("ou"))
	if !okE || !okP || !okO {
		writeJSONError(w, http.StatusBadRequest, "invalid_query_param", "Query parameters env/principal/ou exceed length or character bounds.")
		return
	}

	target, isFixture, status, code, msg := resolveSDLCTarget(r, provider)
	if status != http.StatusOK {
		writeJSONError(w, status, code, msg)
		return
	}

	revokedCount := 0
	if remoteAuth != nil {
		revokedCount = remoteAuth.RevokedCount()
	}

	var allowedRepos []string
	var viewerOrg, viewerPrincipal string
	if remoteViewActive {
		allowedRepos = append([]string(nil), remotePrincipal.AllowedRepos...)
		viewerOrg = remotePrincipal.OrgID
		viewerPrincipal = remotePrincipal.Principal
	}

	if isFixture {
		repoID := "default"
		if remoteViewActive && len(allowedRepos) > 0 {
			repoID = allowedRepos[0]
		}
		resp := identity.BuildCockpit(r.Context(), identity.CockpitInput{
			RepoID:               repoID,
			Environment:          env,
			PrincipalFilter:      principalFilter,
			OUFilter:             ouFilter,
			DeliveryPlane:        deliveryPlane,
			ViewerOrgID:          viewerOrg,
			ViewerPrincipal:      viewerPrincipal,
			AllowedRepos:         allowedRepos,
			RemoteViewReadOnly:   remoteViewActive,
			RevokedSessionsCount: revokedCount,
			Fixture:              true,
		})
		writeJSON(w, http.StatusOK, resp)
		return
	}

	anchor := sdlc.ResolveAnchor(r.Context(), target)
	snap := readOptionalSnapshot(r.Context(), provider, target.RepoID)
	obs := observeOptionalSDLC(r.Context(), sdlcHost, target)

	resp := identity.BuildCockpit(r.Context(), identity.CockpitInput{
		RepoID:               target.RepoID,
		RepoRoot:             target.RepoRoot,
		Environment:          env,
		PrincipalFilter:      principalFilter,
		OUFilter:             ouFilter,
		Anchor:               anchor,
		Snapshot:             snap,
		SDLCObs:              obs,
		DeliveryPlane:        deliveryPlane,
		ViewerOrgID:          viewerOrg,
		ViewerPrincipal:      viewerPrincipal,
		AllowedRepos:         allowedRepos,
		RemoteViewReadOnly:   remoteViewActive,
		RevokedSessionsCount: revokedCount,
		Fixture:              false,
	})
	writeJSON(w, http.StatusOK, resp)
}
