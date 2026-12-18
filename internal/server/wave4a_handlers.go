package server

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"

	"github.com/DecapodLabs/darkmatter/internal/constellation"
	"github.com/DecapodLabs/darkmatter/internal/delivery"
	"github.com/DecapodLabs/darkmatter/internal/lenses"
	"github.com/DecapodLabs/darkmatter/internal/manifold"
	"github.com/DecapodLabs/darkmatter/internal/marketplace"
	"github.com/DecapodLabs/darkmatter/internal/scorecards"
	"github.com/DecapodLabs/darkmatter/internal/sdlc"
	"github.com/DecapodLabs/darkmatter/internal/snapshot"
	"github.com/DecapodLabs/darkmatter/internal/warroom"
)

const maxWarRoomBodyBytes = 64 * 1024

func parseWarRoomPath(path string) (sessionID, subAction string, matched bool) {
	if path == "/api/v1/warroom/sessions" {
		return "", "list", true
	}
	const prefix = "/api/v1/warroom/sessions/"
	if !strings.HasPrefix(path, prefix) {
		return "", "", false
	}
	rest := strings.TrimPrefix(path, prefix)
	if rest == "" {
		return "", "", false
	}
	parts := strings.Split(rest, "/")
	if len(parts) == 1 {
		id := strings.TrimSpace(parts[0])
		if id == "" {
			return "", "", false
		}
		return id, "detail", true
	}
	if len(parts) == 2 {
		id := strings.TrimSpace(parts[0])
		act := strings.TrimSpace(parts[1])
		if id == "" || (act != "events" && act != "postmortem") {
			return "", "", false
		}
		return id, act, true
	}
	return "", "", false
}

func seedDefaultWarRoomForRequest(
	r *http.Request,
	provider SnapshotProvider,
	sdlcHost *sdlc.Host,
	deliveryPlane *delivery.Plane,
	wrStore *warroom.Store,
	remoteViewActive bool,
	remotePrincipal RemoteViewPrincipal,
) {
	if wrStore == nil {
		return
	}
	target, isFixture, status, _, _ := resolveSDLCTarget(r, provider)
	if status != http.StatusOK {
		return
	}
	orgID := "workspace"
	if remoteViewActive && strings.TrimSpace(remotePrincipal.OrgID) != "" {
		orgID = remotePrincipal.OrgID
	}
	if isFixture {
		repoID := "default"
		if remoteViewActive && len(remotePrincipal.AllowedRepos) > 0 {
			repoID = remotePrincipal.AllowedRepos[0]
		}
		inq := lenses.BuildInquisitionCockpit(r.Context(), lenses.InquisitionInput{
			RepoID:             repoID,
			RemoteViewReadOnly: remoteViewActive,
			Fixture:            true,
		})
		var receipts []delivery.DeliveryActionReceipt
		if deliveryPlane != nil {
			receipts = deliveryPlane.ListReceipts(repoID).Receipts
		}
		wrStore.SeedDefaultSession(repoID, orgID, sdlc.Anchor{
			RepoID:      repoID,
			CommitSHA:   "5c8b2687567378e6e9ae02309d66317335411109",
			HashAlg:     "sha1",
			Branch:      "main",
			Tag:         "v5.2.0",
			ComponentID: "api/gateway",
		}, &inq, receipts, true)
		return
	}

	anchor := sdlc.ResolveAnchor(r.Context(), target)
	snap := readOptionalSnapshot(r.Context(), provider, target.RepoID)
	obs := observeOptionalSDLC(r.Context(), sdlcHost, target)
	inq := lenses.BuildInquisitionCockpit(r.Context(), lenses.InquisitionInput{
		RepoID:             target.RepoID,
		RepoRoot:           target.RepoRoot,
		Anchor:             anchor,
		Snapshot:           snap,
		SDLCObs:            obs,
		RemoteViewReadOnly: remoteViewActive,
		Fixture:            false,
	})
	var receipts []delivery.DeliveryActionReceipt
	if deliveryPlane != nil {
		receipts = deliveryPlane.ListReceipts(target.RepoID).Receipts
	}
	wrStore.SeedDefaultSession(target.RepoID, orgID, anchor, &inq, receipts, false)
}

func warRoomScopeFilter(r *http.Request, remoteViewActive bool, remotePrincipal RemoteViewPrincipal, canMutateLocal bool) (warroom.ScopeFilter, bool) {
	q := r.URL.Query()
	repoFilter, okR := validateWave3BQueryToken(q.Get("repo"))
	if !okR {
		return warroom.ScopeFilter{}, false
	}
	var sinceSeq uint64
	if rawSince := strings.TrimSpace(q.Get("since_seq")); rawSince != "" {
		v, err := strconv.ParseUint(rawSince, 10, 64)
		if err != nil {
			return warroom.ScopeFilter{}, false
		}
		sinceSeq = v
	}
	var allowed []string
	var orgID string
	if remoteViewActive {
		allowed = append([]string(nil), remotePrincipal.AllowedRepos...)
		orgID = remotePrincipal.OrgID
	}
	return warroom.ScopeFilter{
		RemoteViewReadOnly: remoteViewActive,
		CanMutateLocal:     !remoteViewActive && canMutateLocal,
		ViewerOrgID:        orgID,
		AllowedRepos:       allowed,
		RepoFilter:         repoFilter,
		SinceSeq:           sinceSeq,
	}, true
}

func serveWarRoomSessionsList(
	w http.ResponseWriter,
	r *http.Request,
	provider SnapshotProvider,
	sdlcHost *sdlc.Host,
	deliveryPlane *delivery.Plane,
	wrStore *warroom.Store,
	canMutateLocal bool,
	remoteViewActive bool,
	remotePrincipal RemoteViewPrincipal,
) {
	filter, ok := warRoomScopeFilter(r, remoteViewActive, remotePrincipal, canMutateLocal)
	if !ok {
		writeJSONError(w, http.StatusBadRequest, "invalid_query_param", "Invalid repo or since_seq query parameter.")
		return
	}
	seedDefaultWarRoomForRequest(r, provider, sdlcHost, deliveryPlane, wrStore, remoteViewActive, remotePrincipal)
	writeJSON(w, http.StatusOK, wrStore.ListSessions(filter))
}

func serveWarRoomSessionGet(
	w http.ResponseWriter,
	r *http.Request,
	sessionID string,
	subAction string,
	provider SnapshotProvider,
	sdlcHost *sdlc.Host,
	deliveryPlane *delivery.Plane,
	wrStore *warroom.Store,
	canMutateLocal bool,
	remoteViewActive bool,
	remotePrincipal RemoteViewPrincipal,
) {
	filter, ok := warRoomScopeFilter(r, remoteViewActive, remotePrincipal, canMutateLocal)
	if !ok {
		writeJSONError(w, http.StatusBadRequest, "invalid_query_param", "Invalid repo or since_seq query parameter.")
		return
	}
	seedDefaultWarRoomForRequest(r, provider, sdlcHost, deliveryPlane, wrStore, remoteViewActive, remotePrincipal)

	ses, err := wrStore.GetSession(sessionID, filter)
	if err != nil {
		if errors.Is(err, warroom.ErrSessionForbidden) {
			writeJSONError(w, http.StatusForbidden, "repository_forbidden", "Requested War-Room session is outside authorized scope.")
			return
		}
		writeJSONError(w, http.StatusNotFound, "session_not_found", "War-Room session not found.")
		return
	}

	if subAction == "postmortem" || strings.EqualFold(strings.TrimSpace(r.URL.Query().Get("export")), "postmortem") {
		writeJSON(w, http.StatusOK, ses.Postmortem)
		return
	}
	writeJSON(w, http.StatusOK, ses)
}

func serveWarRoomSessionSSE(
	w http.ResponseWriter,
	r *http.Request,
	sessionID string,
	provider SnapshotProvider,
	sdlcHost *sdlc.Host,
	deliveryPlane *delivery.Plane,
	wrStore *warroom.Store,
	secretGate *ZeroSecretGate,
	canMutateLocal bool,
	remoteViewActive bool,
	remotePrincipal RemoteViewPrincipal,
) {
	filter, ok := warRoomScopeFilter(r, remoteViewActive, remotePrincipal, canMutateLocal)
	if !ok {
		writeJSONError(w, http.StatusBadRequest, "invalid_query_param", "Invalid repo or since_seq query parameter.")
		return
	}
	seedDefaultWarRoomForRequest(r, provider, sdlcHost, deliveryPlane, wrStore, remoteViewActive, remotePrincipal)

	ses, err := wrStore.GetSession(sessionID, filter)
	if err != nil {
		if errors.Is(err, warroom.ErrSessionForbidden) {
			writeJSONError(w, http.StatusForbidden, "repository_forbidden", "Requested War-Room session is outside authorized scope.")
			return
		}
		writeJSONError(w, http.StatusNotFound, "session_not_found", "War-Room session not found.")
		return
	}

	w.Header().Set("Content-Type", "text/event-stream; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("Pragma", "no-cache")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("X-Darkmatter-Secret-Gate", "enforced")

	var frames []byte
	for _, ev := range ses.Timeline {
		raw, err := json.Marshal(ev)
		if err != nil {
			continue
		}
		if blocked, _ := secretGate.ScanResponse(raw); blocked {
			writeSecretGateBlocked(w, r.Method)
			return
		}
		frames = append(frames, []byte(fmt.Sprintf("id: %d\nevent: warroom_event\ndata: %s\n\n", ev.Seq, raw))...)
	}
	w.WriteHeader(http.StatusOK)
	if r.Method != http.MethodHead && len(frames) > 0 {
		_, _ = w.Write(frames)
		if f, ok := w.(http.Flusher); ok {
			f.Flush()
		}
	}
}

func decodeBoundedWarRoomJSON(w http.ResponseWriter, r *http.Request, dst any) bool {
	if r.Body == nil {
		writeJSONError(w, http.StatusBadRequest, "missing_body", "JSON request body is required.")
		return false
	}
	raw, err := io.ReadAll(io.LimitReader(r.Body, maxWarRoomBodyBytes+1))
	if err != nil || len(raw) > maxWarRoomBodyBytes {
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
			writeJSONError(w, http.StatusBadRequest, "secret_input_rejected", "Plaintext secret fields are rejected fail-closed in War-Room requests.")
			return false
		}
	}
	if err := json.Unmarshal(raw, dst); err != nil {
		writeJSONError(w, http.StatusBadRequest, "invalid_json", "Invalid JSON payload.")
		return false
	}
	return true
}

func serveWarRoomCreate(
	w http.ResponseWriter,
	r *http.Request,
	provider SnapshotProvider,
	sdlcHost *sdlc.Host,
	deliveryPlane *delivery.Plane,
	wrStore *warroom.Store,
	verifyToken func(string) bool,
) {
	if !verifyDeliveryControlAuth(w, r, verifyToken) {
		return
	}
	var req warroom.CreateSessionRequest
	if !decodeBoundedWarRoomJSON(w, r, &req) {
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
	if !isFixture {
		if req.Anchor.CommitSHA == "" {
			req.Anchor = sdlc.ResolveAnchor(r.Context(), target)
		}
		snap := readOptionalSnapshot(r.Context(), provider, target.RepoID)
		obs := observeOptionalSDLC(r.Context(), sdlcHost, target)
		inq := lenses.BuildInquisitionCockpit(r.Context(), lenses.InquisitionInput{
			RepoID:   target.RepoID,
			RepoRoot: target.RepoRoot,
			Anchor:   req.Anchor,
			Snapshot: snap,
			SDLCObs:  obs,
		})
		req.Inquisition = &inq
	} else {
		inq := lenses.BuildInquisitionCockpit(r.Context(), lenses.InquisitionInput{
			RepoID:  req.RepoID,
			Fixture: true,
		})
		req.Inquisition = &inq
	}
	if deliveryPlane != nil {
		req.Receipts = deliveryPlane.ListReceipts(req.RepoID).Receipts
	}

	ses, err := wrStore.CreateSession(req)
	if err != nil {
		if errors.Is(err, warroom.ErrSecretInputRejected) {
			writeJSONError(w, http.StatusBadRequest, "secret_input_rejected", "Plaintext secret detected and rejected fail-closed.")
			return
		}
		writeJSONError(w, http.StatusBadRequest, "invalid_warroom_request", err.Error())
		return
	}
	writeJSON(w, http.StatusCreated, ses)
}

func serveWarRoomEventPost(
	w http.ResponseWriter,
	r *http.Request,
	sessionID string,
	wrStore *warroom.Store,
	verifyToken func(string) bool,
) {
	if !verifyDeliveryControlAuth(w, r, verifyToken) {
		return
	}
	var req warroom.AppendEventRequest
	if !decodeBoundedWarRoomJSON(w, r, &req) {
		return
	}
	ses, ev, err := wrStore.AppendEvent(sessionID, req)
	if err != nil {
		switch {
		case errors.Is(err, warroom.ErrSecretInputRejected):
			writeJSONError(w, http.StatusBadRequest, "secret_input_rejected", "Plaintext secret detected and rejected fail-closed.")
		case errors.Is(err, warroom.ErrSessionNotFound):
			writeJSONError(w, http.StatusNotFound, "session_not_found", "War-Room session not found.")
		default:
			writeJSONError(w, http.StatusBadRequest, "invalid_warroom_event", err.Error())
		}
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"schema_version": warroom.EventSchemaVersion,
		"event":          ev,
		"session":        ses,
		"grants_readiness": false,
		"zero_repo_writes": true,
	})
}

func buildScorecardOverviewForRequest(
	r *http.Request,
	provider SnapshotProvider,
	sdlcHost *sdlc.Host,
	deliveryPlane *delivery.Plane,
	groupManifestPath string,
	amnionEnabled bool,
	remoteViewActive bool,
	remotePrincipal RemoteViewPrincipal,
) (scorecards.ScorecardOverviewResponse, int, string, string) {
	q := r.URL.Query()
	groupFilter, okG := validateWave3BQueryToken(q.Get("group"))
	envFilter, okE := validateWave3BQueryToken(q.Get("env"))
	repoParam, okR := validateWave3BQueryToken(q.Get("repo"))
	if !okG || !okE || !okR {
		return scorecards.ScorecardOverviewResponse{}, http.StatusBadRequest, "invalid_query_param", "Query parameters group/env/repo exceed length or character bounds."
	}

	if provider != nil && provider.Mode() == "fixture" {
		if remoteViewActive && repoParam != "" && !isDefaultRepository(repoParam) && !remotePrincipal.AllowsRepo(repoParam) {
			return scorecards.ScorecardOverviewResponse{}, http.StatusForbidden, "repository_forbidden", "Requested repository is outside authorized scope."
		}
		ov := scorecards.BuildScorecardOverview(r.Context(), scorecards.OverviewInput{
			GroupFilter:        groupFilter,
			AmnionEnabled:      amnionEnabled,
			RemoteViewReadOnly: remoteViewActive,
			Fixture:            true,
		})
		return ov, http.StatusOK, "", ""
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

	var allowedSet map[string]struct{}
	if remoteViewActive {
		allowedSet = make(map[string]struct{}, len(remotePrincipal.AllowedRepos))
		for _, id := range remotePrincipal.AllowedRepos {
			allowedSet[id] = struct{}{}
		}
	}

	var groupDefs []scorecards.GroupDefinition
	var manifestPtr *constellation.GroupManifest
	if strings.TrimSpace(groupManifestPath) != "" {
		if loaded, err := constellation.LoadGroupManifestFile(groupManifestPath); err == nil {
			if remoteViewActive {
				f := constellation.FilterGroupManifestByAllowedRepos(loaded, allowedSet)
				manifestPtr = &f
			} else {
				manifestPtr = &loaded
			}
		}
	} else {
		for _, rt := range targets {
			if disc, found, err := constellation.DiscoverRepoGroupManifest(rt.RepoRoot); err == nil && found {
				if remoteViewActive {
					f := constellation.FilterGroupManifestByAllowedRepos(disc, allowedSet)
					manifestPtr = &f
				} else {
					manifestPtr = &disc
				}
				break
			}
		}
	}
	if manifestPtr != nil {
		for _, g := range manifestPtr.Groups {
			mIDs := make([]string, 0, len(g.Members))
			for _, m := range g.Members {
				mIDs = append(mIDs, m.RepoID)
			}
			groupDefs = append(groupDefs, scorecards.GroupDefinition{
				GroupID: g.ID,
				Name:    g.Name,
				Kind:    g.Kind,
				RepoIDs: mIDs,
			})
		}
	}

	inputs := make([]scorecards.RepoInput, 0, max(len(targets), len(summaries)))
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
		inputs = append(inputs, scorecards.RepoInput{
			RepoID:        id,
			Name:          name,
			OrgID:         orgID,
			Environment:   envFilter,
			RepoRoot:      root,
			Anchor:        anchor,
			Snapshot:      snap,
			SDLCObs:       obs,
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
			inputs = append(inputs, scorecards.RepoInput{
				RepoID:        "default",
				Name:          "default",
				OrgID:         "workspace",
				Environment:   envFilter,
				Anchor:        sdlc.Anchor{RepoID: "default"},
				Snapshot:      snap,
				DeliveryPlane: deliveryPlane,
			})
		}
	}

	ov := scorecards.BuildScorecardOverview(r.Context(), scorecards.OverviewInput{
		Repos:              inputs,
		Groups:             groupDefs,
		GroupFilter:        groupFilter,
		AmnionEnabled:      amnionEnabled,
		RemoteViewReadOnly: remoteViewActive,
		Fixture:            false,
	})
	return ov, http.StatusOK, "", ""
}

func serveScorecardsOverview(
	w http.ResponseWriter,
	r *http.Request,
	provider SnapshotProvider,
	sdlcHost *sdlc.Host,
	deliveryPlane *delivery.Plane,
	groupManifestPath string,
	amnionEnabled bool,
	remoteViewActive bool,
	remotePrincipal RemoteViewPrincipal,
) {
	ov, status, code, msg := buildScorecardOverviewForRequest(
		r, provider, sdlcHost, deliveryPlane, groupManifestPath, amnionEnabled, remoteViewActive, remotePrincipal,
	)
	if status != http.StatusOK {
		writeJSONError(w, status, code, msg)
		return
	}
	writeJSON(w, http.StatusOK, ov)
}

func serveScorecardsBriefing(
	w http.ResponseWriter,
	r *http.Request,
	provider SnapshotProvider,
	sdlcHost *sdlc.Host,
	deliveryPlane *delivery.Plane,
	groupManifestPath string,
	amnionEnabled bool,
	remoteViewActive bool,
	remotePrincipal RemoteViewPrincipal,
) {
	q := r.URL.Query()
	format := strings.ToLower(strings.TrimSpace(q.Get("format")))
	switch format {
	case "", "json", "markdown", "md", "html":
	default:
		writeJSONError(w, http.StatusBadRequest, "invalid_format", "Supported briefing formats are json, markdown, and html.")
		return
	}
	audience, okA := validateWave3BQueryToken(q.Get("audience"))
	if !okA {
		writeJSONError(w, http.StatusBadRequest, "invalid_query_param", "Invalid audience parameter.")
		return
	}
	title := strings.TrimSpace(q.Get("title"))
	if len(title) > 160 {
		writeJSONError(w, http.StatusBadRequest, "invalid_query_param", "Briefing title exceeds 160 bytes.")
		return
	}

	ov, status, code, msg := buildScorecardOverviewForRequest(
		r, provider, sdlcHost, deliveryPlane, groupManifestPath, amnionEnabled, remoteViewActive, remotePrincipal,
	)
	if status != http.StatusOK {
		writeJSONError(w, status, code, msg)
		return
	}

	brief := scorecards.CompileExecutiveBriefing(ov, scorecards.BriefingOptions{
		Title:    title,
		Audience: audience,
	})

	switch format {
	case "markdown", "md":
		w.Header().Set("Content-Type", "text/markdown; charset=utf-8")
		w.WriteHeader(http.StatusOK)
		if r.Method != http.MethodHead {
			_, _ = w.Write([]byte(brief.Markdown))
		}
	case "html":
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.WriteHeader(http.StatusOK)
		if r.Method != http.MethodHead {
			_, _ = w.Write([]byte(brief.PrintHTML))
		}
	default:
		writeJSON(w, http.StatusOK, brief)
	}
}

func parseMarketplaceWizardID(path string) (string, bool) {
	const prefix = "/api/v1/marketplace/wizard/"
	if !strings.HasPrefix(path, prefix) {
		return "", false
	}
	id := strings.TrimSpace(strings.TrimPrefix(path, prefix))
	if id == "" || strings.Contains(id, "/") {
		return "", false
	}
	return id, true
}

func serveMarketplaceCatalog(
	w http.ResponseWriter,
	r *http.Request,
	provider SnapshotProvider,
	remoteViewActive bool,
) {
	q := r.URL.Query()
	cat, okC := validateWave3BQueryToken(q.Get("category"))
	pos, okP := validateWave3BQueryToken(q.Get("posture"))
	badge, okB := validateWave3BQueryToken(q.Get("badge"))
	query, okQ := validateWave3BQueryToken(q.Get("q"))
	if !okC || !okP || !okB || !okQ {
		writeJSONError(w, http.StatusBadRequest, "invalid_query_param", "Invalid marketplace filter query parameters.")
		return
	}

	var anchorPtr *sdlc.Anchor
	if strings.TrimSpace(q.Get("repo")) != "" {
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

	resp := marketplace.BuildCatalog(marketplace.CatalogFilter{
		Category:           cat,
		Posture:            pos,
		Badge:              badge,
		Query:              query,
		RemoteViewReadOnly: remoteViewActive,
		Anchor:             anchorPtr,
	})
	writeJSON(w, http.StatusOK, resp)
}

func serveMarketplaceWizard(
	w http.ResponseWriter,
	r *http.Request,
	extensionID string,
	remoteViewActive bool,
) {
	q := r.URL.Query()
	rawCheck := make(map[string]string, len(q))
	for k, vals := range q {
		if len(vals) > 0 {
			rawCheck[k] = vals[0]
		}
	}

	wiz, err := marketplace.BuildWizard(extensionID, marketplace.WizardParams{
		OrgID:              strings.TrimSpace(q.Get("org")),
		RepoID:             strings.TrimSpace(q.Get("repo")),
		Environment:        strings.TrimSpace(q.Get("env")),
		RoleARN:            strings.TrimSpace(q.Get("role_arn")),
		ProjectID:          strings.TrimSpace(q.Get("project_id")),
		TenantID:           strings.TrimSpace(q.Get("tenant_id")),
		Namespace:          strings.TrimSpace(q.Get("namespace")),
		ClusterName:        strings.TrimSpace(q.Get("cluster")),
		VaultAddr:          strings.TrimSpace(q.Get("vault_addr")),
		TrackerProject:     strings.TrimSpace(q.Get("tracker_project")),
		MirrorStatus:       strings.EqualFold(strings.TrimSpace(q.Get("mirror_status")), "true"),
		RawQueryCheck:      rawCheck,
		RemoteViewReadOnly: remoteViewActive,
	})
	if err != nil {
		switch {
		case errors.Is(err, marketplace.ErrPlaintextSecretRejected):
			writeJSONError(w, http.StatusBadRequest, "plaintext_secret_rejected", "Plaintext static secrets are strictly refused by Darkmatter wizards; use decapod.secret.ref.v1, OIDC, or workload identity instead.")
		case errors.Is(err, marketplace.ErrExtensionNotFound):
			writeJSONError(w, http.StatusNotFound, "extension_not_found", "Requested marketplace extension was not found.")
		default:
			writeJSONError(w, http.StatusBadRequest, "invalid_wizard_param", err.Error())
		}
		return
	}
	writeJSON(w, http.StatusOK, wiz)
}
