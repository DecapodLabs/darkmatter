package server

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/DecapodLabs/darkmatter/internal/delivery"
	"github.com/DecapodLabs/darkmatter/internal/diligence"
	"github.com/DecapodLabs/darkmatter/internal/formal"
	"github.com/DecapodLabs/darkmatter/internal/manifold"
	"github.com/DecapodLabs/darkmatter/internal/sandbox"
	"github.com/DecapodLabs/darkmatter/internal/sdlc"
	"github.com/DecapodLabs/darkmatter/internal/snapshot"
)

const maxSandboxBodyBytes = 64 * 1024

func buildSandboxInputForTarget(
	ctx context.Context,
	provider SnapshotProvider,
	manifoldEngine *manifold.Engine,
	sdlcHost *sdlc.Host,
	deliveryPlane *delivery.Plane,
	target sdlc.RepoTarget,
	isFixture bool,
	canSimulateLocal bool,
	remoteViewActive bool,
) sandbox.Input {
	if isFixture {
		return sandbox.Input{
			RepoID:             nonEmptyStr(target.RepoID, "default"),
			CanSimulateLocal:   canSimulateLocal,
			RemoteViewReadOnly: remoteViewActive,
			Fixture:            true,
		}
	}
	anchor := sdlc.ResolveAnchor(ctx, target)
	snap := readOptionalSnapshot(ctx, provider, target.RepoID)
	obs := observeOptionalSDLC(ctx, sdlcHost, target)
	var meshPtr *manifold.CodebaseMeshResponse
	if strings.TrimSpace(target.RepoRoot) != "" {
		if m, err := manifold.BuildCodebaseMesh(ctx, manifold.CodebaseMeshOptions{
			RepoRoot: target.RepoRoot,
			Rev:      anchor.CommitSHA,
		}); err == nil {
			meshPtr = &m
		}
	}
	return sandbox.Input{
		RepoID:             target.RepoID,
		RepoRoot:           target.RepoRoot,
		Anchor:             anchor,
		Snapshot:           snap,
		SDLCObs:            obs,
		Mesh:               meshPtr,
		DeliveryPlane:      deliveryPlane,
		CanSimulateLocal:   canSimulateLocal,
		RemoteViewReadOnly: remoteViewActive,
		Fixture:            false,
	}
}

func serveSandboxOverview(
	w http.ResponseWriter,
	r *http.Request,
	provider SnapshotProvider,
	manifoldEngine *manifold.Engine,
	sdlcHost *sdlc.Host,
	deliveryPlane *delivery.Plane,
	canSimulateLocal bool,
	remoteViewActive bool,
) {
	target, isFixture, status, code, msg := resolveSDLCTarget(r, provider)
	if status != http.StatusOK {
		writeJSONError(w, status, code, msg)
		return
	}
	in := buildSandboxInputForTarget(
		r.Context(), provider, manifoldEngine, sdlcHost, deliveryPlane,
		target, isFixture, canSimulateLocal, remoteViewActive,
	)
	writeJSON(w, http.StatusOK, sandbox.BuildOverview(r.Context(), in))
}

func decodeBoundedSandboxJSON(w http.ResponseWriter, r *http.Request, dst any) bool {
	if r.Body == nil {
		writeJSONError(w, http.StatusBadRequest, "missing_body", "JSON request body is required.")
		return false
	}
	raw, err := io.ReadAll(io.LimitReader(r.Body, maxSandboxBodyBytes+1))
	if err != nil || len(raw) > maxSandboxBodyBytes {
		writeJSONError(w, http.StatusBadRequest, "invalid_body", "Request body exceeds 64 KiB limit.")
		return false
	}
	if len(strings.TrimSpace(string(raw))) == 0 {
		writeJSONError(w, http.StatusBadRequest, "missing_body", "JSON request body is required.")
		return false
	}

	var probe any
	if json.Unmarshal(raw, &probe) == nil {
		if _, found := findForbiddenSecretField(probe); found {
			writeJSONError(w, http.StatusBadRequest, "secret_input_rejected", "Plaintext secret fields are rejected fail-closed in Counterfactual Sandbox requests.")
			return false
		}
	}
	if err := json.Unmarshal(raw, dst); err != nil {
		writeJSONError(w, http.StatusBadRequest, "invalid_json", "Invalid JSON payload.")
		return false
	}
	return true
}

func serveSandboxSimulate(
	w http.ResponseWriter,
	r *http.Request,
	provider SnapshotProvider,
	manifoldEngine *manifold.Engine,
	sdlcHost *sdlc.Host,
	deliveryPlane *delivery.Plane,
	verifyToken func(string) bool,
) {
	if !verifyDeliveryControlAuth(w, r, verifyToken) {
		return
	}
	var req sandbox.SimulationRequest
	if !decodeBoundedSandboxJSON(w, r, &req) {
		return
	}
	target, isFixture, status, code, msg := resolveSDLCTargetByID(req.RepoID, provider)
	if status != http.StatusOK {
		writeJSONError(w, status, code, msg)
		return
	}
	if req.RepoID == "" {
		req.RepoID = target.RepoID
	}
	in := buildSandboxInputForTarget(
		r.Context(), provider, manifoldEngine, sdlcHost, deliveryPlane,
		target, isFixture, true, false,
	)
	report, err := sandbox.Simulate(r.Context(), in, req)
	if err != nil {
		if errors.Is(err, sandbox.ErrSecretInputRejected) {
			writeJSONError(w, http.StatusBadRequest, "secret_input_rejected", "Plaintext secret detected and rejected fail-closed.")
			return
		}
		writeJSONError(w, http.StatusBadRequest, "invalid_simulation_request", err.Error())
		return
	}
	writeJSON(w, http.StatusOK, report)
}

func buildDiligenceRoomForRequest(
	r *http.Request,
	provider SnapshotProvider,
	manifoldEngine *manifold.Engine,
	sdlcHost *sdlc.Host,
	deliveryPlane *delivery.Plane,
	airGapMode bool,
	remoteViewActive bool,
	remotePrincipal RemoteViewPrincipal,
) (diligence.DiligenceRoomResponse, int, string, string) {
	q := r.URL.Query()
	repoParam, okR := validateWave3BQueryToken(q.Get("repo"))
	if !okR {
		return diligence.DiligenceRoomResponse{}, http.StatusBadRequest, "invalid_query_param", "Invalid repo query parameter."
	}

	if provider != nil && provider.Mode() == "fixture" {
		if remoteViewActive && repoParam != "" && !isDefaultRepository(repoParam) && !remotePrincipal.AllowsRepo(repoParam) {
			return diligence.DiligenceRoomResponse{}, http.StatusForbidden, "repository_forbidden", "Requested repository is outside authorized scope."
		}
		room := diligence.BuildDiligenceRoom(r.Context(), diligence.RoomInput{
			AirGapEnforced:     airGapMode,
			RemoteViewReadOnly: remoteViewActive,
			Fixture:            true,
		})
		return room, http.StatusOK, "", ""
	}

	summaries, _ := collectRepositorySummaries(r.Context(), provider)
	sumByID := make(map[string]snapshot.RepositorySummary, len(summaries))
	for _, s := range summaries {
		sumByID[s.ID] = s
	}
	var targets []manifold.AssemblyRepoTarget
	if mr, ok := provider.(ManifoldRepoResolver); ok {
		targets = mr.ListRepoRoots()
	}

	inputs := make([]diligence.RepoInput, 0, max(len(targets), len(summaries)))
	seen := map[string]bool{}
	addRepo := func(id, root string) {
		id = strings.TrimSpace(id)
		if id == "" || seen[id] {
			return
		}
		if repoParam != "" && !isDefaultRepository(repoParam) && id != repoParam {
			return
		}
		if remoteViewActive && !remotePrincipal.AllowsRepo(id) {
			return
		}
		seen[id] = true
		name := id
		if s, ok := sumByID[id]; ok && strings.TrimSpace(s.Name) != "" {
			name = s.Name
		}
		orgID := "workspace"
		if remoteViewActive && remotePrincipal.OrgID != "" {
			orgID = remotePrincipal.OrgID
		}
		tgt := sdlc.RepoTarget{RepoID: id, RepoRoot: root}
		anchor := sdlc.ResolveAnchor(r.Context(), tgt)
		snap := readOptionalSnapshot(r.Context(), provider, id)
		obs := observeOptionalSDLC(r.Context(), sdlcHost, tgt)
		var meshPtr *manifold.CodebaseMeshResponse
		if root != "" {
			if m, err := manifold.BuildCodebaseMesh(r.Context(), manifold.CodebaseMeshOptions{
				RepoRoot: root,
				Rev:      anchor.CommitSHA,
			}); err == nil {
				meshPtr = &m
			}
		}
		inputs = append(inputs, diligence.RepoInput{
			RepoID:        id,
			Name:          name,
			OrgID:         orgID,
			RepoRoot:      root,
			Anchor:        anchor,
			Snapshot:      snap,
			SDLCObs:       obs,
			Mesh:          meshPtr,
			DeliveryPlane: deliveryPlane,
		})
	}
	for _, rt := range targets {
		addRepo(rt.ID, rt.RepoRoot)
	}
	for _, s := range summaries {
		addRepo(s.ID, "")
	}
	if len(inputs) == 0 && repoParam == "" {
		if snap := readOptionalSnapshot(r.Context(), provider, "default"); snap != nil {
			inputs = append(inputs, diligence.RepoInput{
				RepoID:        "default",
				Name:          "default",
				OrgID:         "workspace",
				Anchor:        sdlc.Anchor{RepoID: "default"},
				Snapshot:      snap,
				DeliveryPlane: deliveryPlane,
			})
		}
	}

	room := diligence.BuildDiligenceRoom(r.Context(), diligence.RoomInput{
		Repos:              inputs,
		AirGapEnforced:     airGapMode,
		RemoteViewReadOnly: remoteViewActive,
		Fixture:            false,
	})
	return room, http.StatusOK, "", ""
}

func serveDiligenceRoom(
	w http.ResponseWriter,
	r *http.Request,
	provider SnapshotProvider,
	manifoldEngine *manifold.Engine,
	sdlcHost *sdlc.Host,
	deliveryPlane *delivery.Plane,
	airGapMode bool,
	remoteViewActive bool,
	remotePrincipal RemoteViewPrincipal,
) {
	format := strings.ToLower(strings.TrimSpace(r.URL.Query().Get("format")))
	switch format {
	case "", "json", "markdown", "md":
	default:
		writeJSONError(w, http.StatusBadRequest, "invalid_format", "Supported diligence room formats are json and markdown.")
		return
	}
	room, status, code, msg := buildDiligenceRoomForRequest(
		r, provider, manifoldEngine, sdlcHost, deliveryPlane, airGapMode, remoteViewActive, remotePrincipal,
	)
	if status != http.StatusOK {
		writeJSONError(w, status, code, msg)
		return
	}
	if format == "markdown" || format == "md" {
		w.Header().Set("Content-Type", "text/markdown; charset=utf-8")
		w.WriteHeader(http.StatusOK)
		if r.Method != http.MethodHead {
			_, _ = w.Write([]byte(room.ExecutiveSummaryMD))
		}
		return
	}
	writeJSON(w, http.StatusOK, room)
}

func serveDiligenceAirGap(
	w http.ResponseWriter,
	r *http.Request,
	provider SnapshotProvider,
	airGapMode bool,
	airGapBundlePath string,
	sovereignRegion string,
	remoteViewActive bool,
) {
	expectedDigest := strings.TrimSpace(r.URL.Query().Get("verify_digest"))
	if expectedDigest != "" && len(expectedDigest) != 64 {
		writeJSONError(w, http.StatusBadRequest, "invalid_digest", "verify_digest must be a 64-character hex SHA-256 digest.")
		return
	}
	isFixture := provider != nil && provider.Mode() == "fixture"
	resp := diligence.BuildAirGapStatus(diligence.AirGapInput{
		AirGapEnforced:       airGapMode,
		SovereignRegion:      sovereignRegion,
		BundlePath:           airGapBundlePath,
		ExpectedBundleSHA256: expectedDigest,
		RemoteViewReadOnly:   remoteViewActive,
		Fixture:              isFixture,
	})
	writeJSON(w, http.StatusOK, resp)
}

func serveDiligencePartner(
	w http.ResponseWriter,
	r *http.Request,
	provider SnapshotProvider,
	manifoldEngine *manifold.Engine,
	sdlcHost *sdlc.Host,
	deliveryPlane *delivery.Plane,
	airGapMode bool,
	configuredGrants []diligence.PartnerGrant,
	remoteViewActive bool,
	remotePrincipal RemoteViewPrincipal,
) {
	q := r.URL.Query()
	partnerID, okP := validateWave3BQueryToken(q.Get("partner_id"))
	repoParam, okR := validateWave3BQueryToken(q.Get("repo"))
	viewerOrg, okV := validateWave3BQueryToken(q.Get("viewer_org"))
	if !okP || !okR || !okV {
		writeJSONError(w, http.StatusBadRequest, "invalid_query_param", "Invalid partner_id, repo, or viewer_org query parameter.")
		return
	}

	var requestedSlices []string
	if rawSlices := strings.TrimSpace(q.Get("slices")); rawSlices != "" {
		for _, part := range strings.Split(rawSlices, ",") {
			t := strings.TrimSpace(part)
			if t != "" {
				requestedSlices = append(requestedSlices, t)
			}
		}
	}

	room, status, code, msg := buildDiligenceRoomForRequest(
		r, provider, manifoldEngine, sdlcHost, deliveryPlane, airGapMode, remoteViewActive, remotePrincipal,
	)
	if status != http.StatusOK {
		writeJSONError(w, status, code, msg)
		return
	}

	var grant diligence.PartnerGrant
	matched := false
	if len(configuredGrants) > 0 {
		for _, g := range configuredGrants {
			if partnerID == "" || g.GrantID == partnerID || g.PartnerOrgID == partnerID {
				grant = g
				matched = true
				break
			}
		}
		if !matched {
			writeJSONError(w, http.StatusForbidden, "partner_grant_not_found", "Requested partner grant is not authorized.")
			return
		}
	} else {
		allowedRepos := make([]string, 0, len(room.Repos))
		for _, rEntry := range room.Repos {
			allowedRepos = append(allowedRepos, rEntry.RepoID)
		}
		if len(allowedRepos) == 0 {
			allowedRepos = []string{"default"}
		}
		ownerOrg := "workspace"
		pOrg := nonEmptyStr(partnerID, "partner-diligence")
		if remoteViewActive {
			if remotePrincipal.OrgID != "" {
				ownerOrg = remotePrincipal.OrgID
			}
			allowedRepos = append([]string(nil), remotePrincipal.AllowedRepos...)
			if len(allowedRepos) == 0 {
				allowedRepos = []string{"default"}
			}
		}
		grant = diligence.PartnerGrant{
			GrantID:       "grant_" + pOrg,
			PartnerOrgID:  pOrg,
			OwnerOrgID:    ownerOrg,
			AllowedRepos:  allowedRepos,
			AllowedSlices: diligence.AllowedPartnerSlices(),
			IssuedAt:      time.Now().UTC().Add(-1 * time.Hour),
			ExpiresAt:     time.Now().UTC().Add(24 * time.Hour),
			Revoked:       false,
		}
	}

	if remoteViewActive && remotePrincipal.OrgID != "" {

		viewerOrg = remotePrincipal.OrgID
	}

	resp, err := diligence.BuildPartnerView(diligence.PartnerViewInput{
		Grant:              grant,
		RequestedSlices:    requestedSlices,
		RequestedRepoID:    repoParam,
		ViewerOrgID:        viewerOrg,
		Room:               room,
		RemoteViewReadOnly: remoteViewActive,
	})
	if err != nil {
		switch {
		case errors.Is(err, diligence.ErrForbiddenPartnerSlice):
			writeJSONError(w, http.StatusForbidden, "forbidden_partner_slice", err.Error())
		case errors.Is(err, diligence.ErrPartnerViewExpired):
			writeJSONError(w, http.StatusForbidden, "partner_view_expired", "Partner view grant has expired (fail-closed).")
		case errors.Is(err, diligence.ErrPartnerViewRevoked):
			writeJSONError(w, http.StatusForbidden, "partner_view_revoked", "Partner view grant has been revoked (fail-closed).")
		case errors.Is(err, diligence.ErrPartnerCrossTenantDenied):
			writeJSONError(w, http.StatusForbidden, "cross_tenant_denied", "Cross-tenant or unauthorized repository partner access denied fail-closed.")
		default:
			writeJSONError(w, http.StatusBadRequest, "invalid_partner_view", err.Error())
		}
		return
	}
	writeJSON(w, http.StatusOK, resp)
}

func serveFormalStrata(
	w http.ResponseWriter,
	r *http.Request,
	provider SnapshotProvider,
	remoteViewActive bool,
) {
	q := r.URL.Query()
	prover, okP := validateWave3BQueryToken(q.Get("prover"))
	verdict, okV := validateWave3BQueryToken(q.Get("verdict"))
	if !okP || !okV {
		writeJSONError(w, http.StatusBadRequest, "invalid_query_param", "Invalid prover or verdict query parameter.")
		return
	}
	if prover != "" && !formal.IsValidProverKind(formal.ProverKind(prover)) {
		writeJSONError(w, http.StatusBadRequest, "invalid_prover", "Supported provers are Kani, TLA+, Verus, Lean, and PropertySymbolic.")
		return
	}
	if verdict != "" && !formal.IsValidProofVerdict(formal.ProofVerdict(verdict)) {
		writeJSONError(w, http.StatusBadRequest, "invalid_verdict", "Supported verdicts are Unproven, CounterexampleFound, ProofObligationDischarged, SolverTimeout, and SolverUnavailable.")
		return
	}

	target, isFixture, status, code, msg := resolveSDLCTarget(r, provider)
	if status != http.StatusOK {
		writeJSONError(w, status, code, msg)
		return
	}
	var anchor sdlc.Anchor
	if !isFixture {
		anchor = sdlc.ResolveAnchor(r.Context(), target)
	}
	resp := formal.BuildFormalStrata(r.Context(), formal.StrataInput{
		RepoID:             nonEmptyStr(target.RepoID, "default"),
		RepoRoot:           target.RepoRoot,
		Anchor:             anchor,
		ProverFilter:       prover,
		VerdictFilter:      verdict,
		RemoteViewReadOnly: remoteViewActive,
		Fixture:            isFixture,
	})
	writeJSON(w, http.StatusOK, resp)
}

func serveFormalPQGraph(
	w http.ResponseWriter,
	r *http.Request,
	provider SnapshotProvider,
	sdlcHost *sdlc.Host,
	remoteViewActive bool,
) {
	q := r.URL.Query()
	fipsFilter, okF := validateWave3BQueryToken(q.Get("fips"))
	if !okF {
		writeJSONError(w, http.StatusBadRequest, "invalid_query_param", "Invalid fips query parameter.")
		return
	}
	weakOnly := strings.EqualFold(strings.TrimSpace(q.Get("weak_only")), "1") ||
		strings.EqualFold(strings.TrimSpace(q.Get("weak_only")), "true")

	target, isFixture, status, code, msg := resolveSDLCTarget(r, provider)
	if status != http.StatusOK {
		writeJSONError(w, status, code, msg)
		return
	}
	var anchor sdlc.Anchor
	var obs *sdlc.AggregatedObservation
	if !isFixture {
		anchor = sdlc.ResolveAnchor(r.Context(), target)
		obs = observeOptionalSDLC(r.Context(), sdlcHost, target)
	}
	resp := formal.BuildPQAttestationGraph(r.Context(), formal.PQGraphInput{
		RepoID:             nonEmptyStr(target.RepoID, "default"),
		RepoRoot:           target.RepoRoot,
		Anchor:             anchor,
		SDLCObs:            obs,
		FIPSFilter:         fipsFilter,
		WeakOnly:           weakOnly,
		RemoteViewReadOnly: remoteViewActive,
		Fixture:            isFixture,
	})
	writeJSON(w, http.StatusOK, resp)
}

func serveFormalOutcomes(
	w http.ResponseWriter,
	r *http.Request,
	provider SnapshotProvider,
	sdlcHost *sdlc.Host,
	deliveryPlane *delivery.Plane,
	remoteViewActive bool,
) {
	q := r.URL.Query()
	horizon, okH := validateWave3BQueryToken(q.Get("horizon"))
	initiative, okI := validateWave3BQueryToken(q.Get("initiative"))
	if !okH || !okI {
		writeJSONError(w, http.StatusBadRequest, "invalid_query_param", "Invalid horizon or initiative query parameter.")
		return
	}

	target, isFixture, status, code, msg := resolveSDLCTarget(r, provider)
	if status != http.StatusOK {
		writeJSONError(w, status, code, msg)
		return
	}
	var anchor sdlc.Anchor
	var snap *snapshot.Snapshot
	var obs *sdlc.AggregatedObservation
	if !isFixture {
		anchor = sdlc.ResolveAnchor(r.Context(), target)
		snap = readOptionalSnapshot(r.Context(), provider, target.RepoID)
		obs = observeOptionalSDLC(r.Context(), sdlcHost, target)
	}
	resp := formal.BuildStrategicOutcomes(r.Context(), formal.OutcomesInput{
		RepoID:             nonEmptyStr(target.RepoID, "default"),
		RepoRoot:           target.RepoRoot,
		Anchor:             anchor,
		Snapshot:           snap,
		SDLCObs:            obs,
		DeliveryPlane:      deliveryPlane,
		HorizonFilter:      horizon,
		InitiativeFilter:   initiative,
		RemoteViewReadOnly: remoteViewActive,
		Fixture:            isFixture,
	})
	writeJSON(w, http.StatusOK, resp)
}

func nonEmptyStr(a, b string) string {
	if strings.TrimSpace(a) != "" {
		return strings.TrimSpace(a)
	}
	return strings.TrimSpace(b)
}
