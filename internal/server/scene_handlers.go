package server

import (
	"context"
	"encoding/json"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/DecapodLabs/darkmatter/internal/manifold"
	"github.com/DecapodLabs/darkmatter/internal/scene"
	"github.com/DecapodLabs/darkmatter/internal/snapshot"
)

const (
	maxScenePageLimit                = 2000
	maxSceneInlineCapsules           = 64
	maxSceneInlineCaptions           = 64
	maxSceneInlineMapNodes           = 128
	maxSceneInlineMapEdges           = 128
	maxSceneInlineConstellationItems = 64
	maxSceneInlineCockpitItems       = 64
	maxSceneInlineDefaultEvents      = 200
	maxSceneInlineUnclassifiedIDs    = 128
)

type supervisoryResponsePayload struct {
	scene.SupervisoryEnvelope
	DisplayPosture scene.SupervisoryDisplayPosture `json:"display_posture"`
}

func parseSceneBoundedInt(raw string, def, minVal, maxVal int) (int, bool) {
	s := strings.TrimSpace(raw)
	if s == "" {
		return def, true
	}
	v, err := strconv.Atoi(s)
	if err != nil || v < minVal || v > maxVal {
		return 0, false
	}
	return v, true
}

func parseOptionalUint64(raw string) (*uint64, bool) {
	s := strings.TrimSpace(raw)
	if s == "" {
		return nil, true
	}
	v, err := strconv.ParseUint(s, 10, 64)
	if err != nil {
		return nil, false
	}
	return &v, true
}

func readSceneForRequest(ctx context.Context, r *http.Request, provider SnapshotProvider, manifoldEngine *manifold.Engine, cache *sceneObservationCache) (string, scene.Scene, int, string, string) {
	q := r.URL.Query()
	repoID := strings.TrimSpace(q.Get("repo"))
	if repoID != "" && !safeRepoIDPattern.MatchString(repoID) {
		return "", scene.Scene{}, http.StatusBadRequest, "invalid_repository_id", "Invalid repository identifier."
	}
	limit, limOK := parseSceneBoundedInt(q.Get("limit"), scene.DefaultCollectionLimit, 1, maxScenePageLimit)
	if !limOK {
		return "", scene.Scene{}, http.StatusBadRequest, "invalid_limit", "Limit must be an integer between 1 and 2000."
	}
	eventLimit, evOK := parseSceneBoundedInt(q.Get("event_limit"), scene.DefaultEventLimit, 1, maxScenePageLimit)
	if !evOK {
		return "", scene.Scene{}, http.StatusBadRequest, "invalid_event_limit", "Event limit must be an integer between 1 and 2000."
	}
	offset, offOK := parseSceneBoundedInt(q.Get("offset"), 0, 0, 1_000_000)
	if !offOK {
		return "", scene.Scene{}, http.StatusBadRequest, "invalid_offset", "Offset must be a non-negative integer."
	}
	tenant := strings.TrimSpace(q.Get("tenant"))
	compose := strings.TrimSpace(q.Get("compose")) == "1"

	if provider == nil {
		return "", scene.Scene{}, http.StatusNotFound, "scene_unavailable", "No read-only repository provider is configured."
	}
	if provider.Mode() == "fixture" {
		if !isDefaultRepository(repoID) {
			return "", scene.Scene{}, http.StatusNotFound, "repository_not_found", "Requested repository was not discovered."
		}
		fix := scene.FixtureScene()
		if tenant != "" {
			fix.Source.TenantScope = tenant
		}
		fix.ProspectiveDelivery = snapshot.FixtureSnapshot().ProspectiveDelivery
		return "", fix, http.StatusOK, "", ""
	}

	resolver, ok := provider.(ManifoldRepoResolver)
	if !ok {
		return "", scene.Scene{}, http.StatusNotFound, "scene_unavailable", "Scene observation requires a local repository provider."
	}

	if compose {
		targets := resolver.ListRepoRoots()
		if len(targets) > 16 {
			targets = targets[:16]
		}
		scenes := make([]scene.Scene, 0, len(targets))
		for _, t := range targets {
			sc, err := scene.NewAdapterV2(t.RepoRoot).ReadScene(ctx, scene.ReadOptions{
				TenantScope: tenant,
				Limit:       limit,
				EventLimit:  eventLimit,
				Offset:      offset,
			})
			if err != nil && sc.SchemaVersion == "" {
				continue
			}
			scenes = append(scenes, sc)
		}
		return "", scene.ComposeScenes(scenes, time.Now().UTC()), http.StatusOK, "", ""
	}

	repoRoot, found := resolver.ResolveRepoRoot(repoID)
	if !found || repoRoot == "" {
		return "", scene.Scene{}, http.StatusNotFound, "repository_not_found", "Requested repository was not discovered."
	}

	includeSource := q.Get("include_source") != "0"
	var watermark string
	if mp, ok := provider.(MultiRepoProvider); ok {
		watermark, _ = mp.RepositoryWatermark(ctx, repoID)
	} else {
		watermark = provider.Watermark(ctx)
	}
	cacheKey := buildSceneCacheKey(repoID, repoRoot, watermark, tenant, limit, eventLimit, offset, includeSource)
	canCache := cache != nil && watermark != "" && watermark != "disconnected"
	if canCache {
		if hit, ok := cache.get(cacheKey); ok {
			return repoRoot, hit, http.StatusOK, "", ""
		}
	}

	compute := func() (sceneReadResult, error) {
		if canCache {
			if hit, ok := cache.get(cacheKey); ok {
				return sceneReadResult{repoRoot: repoRoot, scene: hit, status: http.StatusOK}, nil
			}
			if cache.diskEnabled() {
				if raw, ok := manifold.GetDiskCacheRawJSON(repoRoot, "scene", cacheKey); ok {
					var diskScene scene.Scene
					if err := json.Unmarshal(raw, &diskScene); err == nil && isCacheableScene(diskScene) {
						cache.put(cacheKey, diskScene)
						return sceneReadResult{repoRoot: repoRoot, scene: diskScene, status: http.StatusOK}, nil
					}
				}
			}
		}

		sc, err := scene.NewAdapterV2(repoRoot).ReadScene(ctx, scene.ReadOptions{
			TenantScope: tenant,
			Limit:       limit,
			EventLimit:  eventLimit,
			Offset:      offset,
		})
		if err != nil && sc.SchemaVersion == "" {
			return sceneReadResult{
				status:  http.StatusInternalServerError,
				errCode: "scene_read_error",
				errMsg:  "Unable to read canonical scene for the selected repository.",
			}, nil
		}
		if manifoldEngine != nil && repoRoot != "" && includeSource {
			if mResp, mErr := manifoldEngine.BuildManifold(ctx, manifold.ManifoldOptions{
				RepoID:   repoID,
				RepoRoot: repoRoot,
				Limit:    8,
			}); mErr == nil {
				scene.EnrichWithManifold(&sc, &mResp)
			}
		}
		if snap, ok, _ := readSnapshotForDelivery(ctx, provider, repoID); ok {
			if snap.ProspectiveDelivery == nil {
				snap.BuildProspectiveDelivery(nil)
			}
			sc.ProspectiveDelivery = snap.ProspectiveDelivery
		}
		if canCache && isCacheableScene(sc) {
			cache.put(cacheKey, sc)
			if cache.diskEnabled() {
				_ = manifold.PutDiskCacheJSON(repoRoot, "scene", cacheKey, sc)
			}
		}
		return sceneReadResult{repoRoot: repoRoot, scene: sc, status: http.StatusOK}, nil
	}

	if cache != nil {
		res, _, _ := cache.readSF.Do(cacheKey, compute)
		return res.repoRoot, res.scene, res.status, res.errCode, res.errMsg
	}
	res, _ := compute()
	return res.repoRoot, res.scene, res.status, res.errCode, res.errMsg
}

func trimLargeInlineScene(sc scene.Scene, explicitEventLimit bool) scene.Scene {
	out := sc

	if !explicitEventLimit && len(out.Events) > maxSceneInlineDefaultEvents {
		trimmed := make([]scene.EventRecord, maxSceneInlineDefaultEvents)
		copy(trimmed, out.Events[len(out.Events)-maxSceneInlineDefaultEvents:])
		out.Events = trimmed
	}

	if out.EvolutionCapsules != nil && (len(out.EvolutionCapsules.Items) > maxSceneInlineCapsules || len(out.EvolutionCapsules.UnclassifiedEvents) > maxSceneInlineUnclassifiedIDs || len(out.EvolutionCapsules.UnclassifiedActivity.EventIDs) > maxSceneInlineUnclassifiedIDs) {
		ec := *out.EvolutionCapsules
		itemsLen := len(ec.Items)
		if itemsLen > maxSceneInlineCapsules {
			itemsLen = maxSceneInlineCapsules
		}
		items := make([]snapshot.EvolutionCapsule, itemsLen)
		copy(items, ec.Items[:itemsLen])
		for i := range items {
			items[i].Contract = nil
			items[i].Caption = nil
		}
		ec.Items = items
		ec.UnclassifiedCaption = nil
		if len(ec.UnclassifiedEvents) > maxSceneInlineUnclassifiedIDs {
			ec.UnclassifiedEvents = append([]string(nil), ec.UnclassifiedEvents[len(ec.UnclassifiedEvents)-maxSceneInlineUnclassifiedIDs:]...)
		}
		if len(ec.UngroupedEvents) > maxSceneInlineUnclassifiedIDs {
			ec.UngroupedEvents = append([]string(nil), ec.UngroupedEvents[len(ec.UngroupedEvents)-maxSceneInlineUnclassifiedIDs:]...)
		}
		if len(ec.UnclassifiedActivity.EventIDs) > maxSceneInlineUnclassifiedIDs {
			ec.UnclassifiedActivity.EventIDs = append([]string(nil), ec.UnclassifiedActivity.EventIDs[len(ec.UnclassifiedActivity.EventIDs)-maxSceneInlineUnclassifiedIDs:]...)
		}
		if len(ec.UnclassifiedActivity.UngroupedEvents) > maxSceneInlineUnclassifiedIDs {
			ec.UnclassifiedActivity.UngroupedEvents = append([]string(nil), ec.UnclassifiedActivity.UngroupedEvents[len(ec.UnclassifiedActivity.UngroupedEvents)-maxSceneInlineUnclassifiedIDs:]...)
		}
		if len(ec.UnclassifiedActivity.UngroupedFiles) > maxSceneInlineUnclassifiedIDs {
			ec.UnclassifiedActivity.UngroupedFiles = append([]string(nil), ec.UnclassifiedActivity.UngroupedFiles[:maxSceneInlineUnclassifiedIDs]...)
		}
		out.EvolutionCapsules = &ec
	}

	if len(out.CapsuleCaptions) > maxSceneInlineCaptions {
		caps := make([]snapshot.CapsuleCaption, maxSceneInlineCaptions)
		copy(caps, out.CapsuleCaptions[:maxSceneInlineCaptions])
		out.CapsuleCaptions = caps
	}

	if out.EvolutionMap != nil && (len(out.EvolutionMap.Nodes) > maxSceneInlineMapNodes || len(out.EvolutionMap.Capsules) > maxSceneInlineCapsules) {
		em := *out.EvolutionMap
		if len(em.Capsules) > maxSceneInlineCapsules {
			em.Capsules = append([]snapshot.EvolutionMapCapsule(nil), em.Capsules[:maxSceneInlineCapsules]...)
		}
		if len(em.Nodes) > maxSceneInlineMapNodes {
			em.Nodes = append([]snapshot.EvolutionMapNode(nil), em.Nodes[:maxSceneInlineMapNodes]...)
		}
		if len(em.Edges) > maxSceneInlineMapEdges {
			em.Edges = append([]snapshot.EvolutionMapEdge(nil), em.Edges[:maxSceneInlineMapEdges]...)
		}
		if len(em.VisibleRisks) > maxSceneInlineCapsules {
			em.VisibleRisks = append([]snapshot.EvolutionMapRisk(nil), em.VisibleRisks[:maxSceneInlineCapsules]...)
		}
		em.RejectedRelations = []snapshot.EvolutionMapRejectedRelation{}
		em.TextEquivalent = snapshot.EvolutionMapTextEquivalent{
			Summary:          em.TextEquivalent.Summary,
			BaselineLine:     em.TextEquivalent.BaselineLine,
			CapsuleSummaries: []string{},
			RiskLines:        []string{},
			EdgeLines:        []string{},
			UncertaintyLines: []string{},
		}
		out.EvolutionMap = &em
	}

	if out.CockpitOverview != nil {
		ov := *out.CockpitOverview
		trimmedCockpit := false
		if len(ov.Objectives.Requests) > maxSceneInlineCockpitItems {
			ov.Objectives.Requests = slices.Clone(ov.Objectives.Requests[:maxSceneInlineCockpitItems])
			trimmedCockpit = true
		}
		if len(ov.Objectives.Obligations) > maxSceneInlineCockpitItems {
			ov.Objectives.Obligations = slices.Clone(ov.Objectives.Obligations[:maxSceneInlineCockpitItems])
			trimmedCockpit = true
		}
		if len(ov.Objectives.Decisions) > maxSceneInlineCockpitItems {
			ov.Objectives.Decisions = slices.Clone(ov.Objectives.Decisions[:maxSceneInlineCockpitItems])
			trimmedCockpit = true
		}
		if len(ov.Objectives.RecentVerifiedOutcomes) > maxSceneInlineCockpitItems {
			ov.Objectives.RecentVerifiedOutcomes = slices.Clone(ov.Objectives.RecentVerifiedOutcomes[:maxSceneInlineCockpitItems])
			trimmedCockpit = true
		}
		if len(ov.Timeline) > maxSceneInlineCockpitItems {
			ov.Timeline = slices.Clone(ov.Timeline[:maxSceneInlineCockpitItems])
			trimmedCockpit = true
		}
		if len(ov.ChangeRollup.UnclassifiedEventIDs) > maxSceneInlineUnclassifiedIDs {
			ov.ChangeRollup.UnclassifiedEventIDs = slices.Clone(ov.ChangeRollup.UnclassifiedEventIDs[:maxSceneInlineUnclassifiedIDs])
			trimmedCockpit = true
		}
		if len(ov.ChangeRollup.DiffSummary.ObservedFiles) > maxSceneInlineCockpitItems {
			ov.ChangeRollup.DiffSummary.ObservedFiles = slices.Clone(ov.ChangeRollup.DiffSummary.ObservedFiles[:maxSceneInlineCockpitItems])
			trimmedCockpit = true
		}
		if len(ov.ValidationPipeline.RequiredChecks) > maxSceneInlineCockpitItems {
			ov.ValidationPipeline.RequiredChecks = slices.Clone(ov.ValidationPipeline.RequiredChecks[:maxSceneInlineCockpitItems])
			trimmedCockpit = true
		}
		if len(ov.ValidationPipeline.PlannedChecks) > maxSceneInlineCockpitItems {
			ov.ValidationPipeline.PlannedChecks = slices.Clone(ov.ValidationPipeline.PlannedChecks[:maxSceneInlineCockpitItems])
			trimmedCockpit = true
		}
		if len(ov.ValidationPipeline.MissingChecks) > maxSceneInlineCockpitItems {
			ov.ValidationPipeline.MissingChecks = slices.Clone(ov.ValidationPipeline.MissingChecks[:maxSceneInlineCockpitItems])
			trimmedCockpit = true
		}
		if len(ov.ValidationPipeline.StaleChecks) > maxSceneInlineCockpitItems {
			ov.ValidationPipeline.StaleChecks = slices.Clone(ov.ValidationPipeline.StaleChecks[:maxSceneInlineCockpitItems])
			trimmedCockpit = true
		}
		if len(ov.PRReadiness.Blockers) > maxSceneInlineCockpitItems {
			ov.PRReadiness.Blockers = slices.Clone(ov.PRReadiness.Blockers[:maxSceneInlineCockpitItems])
			trimmedCockpit = true
		}
		if len(ov.PRReadiness.Candidates) > maxSceneInlineCockpitItems {
			ov.PRReadiness.Candidates = slices.Clone(ov.PRReadiness.Candidates[:maxSceneInlineCockpitItems])
			trimmedCockpit = true
		}
		if trimmedCockpit {
			out.CockpitOverview = &ov
		}
	}

	if out.ValidationConstellation != nil && (len(out.ValidationConstellation.Bindings) > maxSceneInlineConstellationItems || len(out.ValidationConstellation.Groups) > maxSceneInlineConstellationItems) {
		vc := *out.ValidationConstellation
		if len(vc.Bindings) > maxSceneInlineConstellationItems {
			vc.Bindings = slices.Clone(vc.Bindings[:maxSceneInlineConstellationItems])
		}
		if len(vc.Groups) > maxSceneInlineConstellationItems {
			groups := slices.Clone(vc.Groups[:maxSceneInlineConstellationItems])
			for i := range groups {
				if len(groups[i].Bindings) > 8 {
					groups[i].Bindings = slices.Clone(groups[i].Bindings[:8])
				}
			}
			vc.Groups = groups
		}
		out.ValidationConstellation = &vc
	}

	return out
}

func serveSceneV1(w http.ResponseWriter, r *http.Request, provider SnapshotProvider, manifoldEngine *manifold.Engine, cache *sceneObservationCache) {
	w.Header().Set("Cache-Control", "no-store")
	q := r.URL.Query()
	compose := strings.TrimSpace(q.Get("compose")) == "1"
	explicitEventLimit := strings.TrimSpace(q.Get("event_limit")) != ""

	// Fast path for non-composed local SQLite scenes: serve pre-marshaled JSON / pre-compressed gzip
	// directly from RAM or persistent disk cache without decoding or re-marshaling Go structs.
	if !compose && cache != nil && provider != nil && provider.Mode() != "fixture" {
		repoID := strings.TrimSpace(q.Get("repo"))
		if repoID == "" || safeRepoIDPattern.MatchString(repoID) {
			limit, limOK := parseSceneBoundedInt(q.Get("limit"), scene.DefaultCollectionLimit, 1, maxScenePageLimit)
			eventLimit, evOK := parseSceneBoundedInt(q.Get("event_limit"), scene.DefaultEventLimit, 1, maxScenePageLimit)
			offset, offOK := parseSceneBoundedInt(q.Get("offset"), 0, 0, 1_000_000)
			tenant := strings.TrimSpace(q.Get("tenant"))
			includeSource := q.Get("include_source") != "0"
			if limOK && evOK && offOK {
				if resolver, ok := provider.(ManifoldRepoResolver); ok {
					if repoRoot, found := resolver.ResolveRepoRoot(repoID); found && repoRoot != "" {
						var watermark string
						if mp, ok := provider.(MultiRepoProvider); ok {
							watermark, _ = mp.RepositoryWatermark(r.Context(), repoID)
						} else {
							watermark = provider.Watermark(r.Context())
						}
						if watermark != "" && watermark != "disconnected" {
							baseKey := buildSceneCacheKey(repoID, repoRoot, watermark, tenant, limit, eventLimit, offset, includeSource)
							wireKey := sceneWirePayloadVersion + "|" + baseKey + "|" + strconv.FormatBool(explicitEventLimit)
							if wire, ok := cache.getWire(wireKey); ok {
								writePreEncodedJSON(w, r, http.StatusOK, wire.rawJSON, wire.gzJSON)
								return
							}
							if cache.diskEnabled() {
								if raw, ok := manifold.GetDiskCacheRawJSON(repoRoot, "scene_wire", wireKey); ok {
									wire := sceneWireBytes{rawJSON: raw, gzJSON: compressGzipBytes(raw)}
									cache.putWire(wireKey, wire)
									writePreEncodedJSON(w, r, http.StatusOK, wire.rawJSON, wire.gzJSON)
									return
								}
							}
							_, sc, status, errCode, errMsg := readSceneForRequest(r.Context(), r, provider, manifoldEngine, cache)
							if status != http.StatusOK {
								writeJSONError(w, status, errCode, errMsg)
								return
							}
							trimmed := trimLargeInlineScene(sc, explicitEventLimit)
							wire, _, _ := cache.wireSF.Do(wireKey, func() (sceneWireBytes, error) {
								if cachedWire, ok := cache.getWire(wireKey); ok {
									return cachedWire, nil
								}
								raw, mErr := json.Marshal(trimmed)
								if mErr != nil {
									return sceneWireBytes{}, mErr
								}
								raw = append(raw, '\n')
								built := sceneWireBytes{rawJSON: raw, gzJSON: compressGzipBytes(raw)}
								if isCacheableScene(sc) {
									cache.putWire(wireKey, built)
									if cache.diskEnabled() {
										_ = manifold.PutDiskCacheRawJSON(repoRoot, "scene_wire", wireKey, raw)
									}
								}
								return built, nil
							})
							if len(wire.rawJSON) > 0 {
								writePreEncodedJSON(w, r, http.StatusOK, wire.rawJSON, wire.gzJSON)
								return
							}
							writeJSONForRequest(w, r, http.StatusOK, trimmed)
							return
						}
					}
				}
			}
		}
	}

	_, sc, status, errCode, errMsg := readSceneForRequest(r.Context(), r, provider, manifoldEngine, cache)
	if status != http.StatusOK {
		writeJSONError(w, status, errCode, errMsg)
		return
	}
	writeJSONForRequest(w, r, http.StatusOK, trimLargeInlineScene(sc, explicitEventLimit))
}

func resolveSupervisoryEnvelope(ctx context.Context, r *http.Request, provider SnapshotProvider, decapodBinary, repoRoot string, current scene.Scene) (scene.SupervisoryEnvelope, int, string, string) {
	q := r.URL.Query()
	sinceSeq, seqOK := parseOptionalUint64(q.Get("since_seq"))
	if !seqOK {
		return scene.SupervisoryEnvelope{}, http.StatusBadRequest, "invalid_since_seq", "since_seq must be a non-negative integer."
	}
	supLimit, limOK := parseSceneBoundedInt(q.Get("limit"), 64, 1, 256)
	if !limOK {
		return scene.SupervisoryEnvelope{}, http.StatusBadRequest, "invalid_limit", "Supervisory limit must be between 1 and 256."
	}
	supOffset, offOK := parseSceneBoundedInt(q.Get("offset"), 0, 0, 1_000_000)
	if !offOK {
		return scene.SupervisoryEnvelope{}, http.StatusBadRequest, "invalid_offset", "Supervisory offset must be a non-negative integer."
	}

	baselineRef := strings.TrimSpace(q.Get("baseline_ref"))
	if baselineRef == "" {
		baselineRef = strings.TrimSpace(q.Get("baseline_id"))
	}

	query := scene.SupervisoryReentryQuery{
		BaselineRef:   baselineRef,
		SinceSeq:      sinceSeq,
		SinceRevision: strings.TrimSpace(q.Get("since_revision")),
		TaskID:        strings.TrimSpace(q.Get("task_id")),
		IntentID:      strings.TrimSpace(q.Get("intent_id")),
		ScopeFilter:   strings.TrimSpace(q.Get("scope_filter")),
		Offset:        supOffset,
		Limit:         supLimit,
	}

	if provider != nil && provider.Mode() == "fixture" {
		return scene.FixtureSupervisoryEnvelope(current), http.StatusOK, "", ""
	}

	env := scene.FetchSupervisoryProjection(ctx, decapodBinary, repoRoot, current.Source.RepoScope, query)
	if env.Availability == "available" {
		env.SpecimenMarkers = scene.ProjectSupervisoryOntoScene(current, env.Projection)
	}
	return env, http.StatusOK, "", ""
}

func serveSceneReentryDelta(w http.ResponseWriter, r *http.Request, provider SnapshotProvider, manifoldEngine *manifold.Engine, decapodBinary string, cache *sceneObservationCache) {
	w.Header().Set("Cache-Control", "no-store")
	repoRoot, current, status, errCode, errMsg := readSceneForRequest(r.Context(), r, provider, manifoldEngine, cache)
	if status != http.StatusOK {
		writeJSONError(w, status, errCode, errMsg)
		return
	}
	env, sStatus, sCode, sMsg := resolveSupervisoryEnvelope(r.Context(), r, provider, decapodBinary, repoRoot, current)
	if sStatus != http.StatusOK {
		writeJSONError(w, sStatus, sCode, sMsg)
		return
	}
	writeJSON(w, http.StatusOK, supervisoryResponsePayload{
		SupervisoryEnvelope: env,
		DisplayPosture:      scene.DeriveSupervisoryDisplayPosture(env.Projection),
	})
}

func serveSceneInterventionPreview(w http.ResponseWriter, r *http.Request, provider SnapshotProvider, manifoldEngine *manifold.Engine, decapodBinary string, cache *sceneObservationCache) {
	w.Header().Set("Cache-Control", "no-store")
	repoRoot, current, status, errCode, errMsg := readSceneForRequest(r.Context(), r, provider, manifoldEngine, cache)
	if status != http.StatusOK {
		writeJSONError(w, status, errCode, errMsg)
		return
	}

	var kernelSup *scene.SupervisoryReentryProjection
	if env, sStatus, _, _ := resolveSupervisoryEnvelope(r.Context(), r, provider, decapodBinary, repoRoot, current); sStatus == http.StatusOK && (env.Availability == "available" || env.Availability == "fixture") {
		cp := env.Projection
		kernelSup = &cp
	}

	q := r.URL.Query()
	req := scene.InterventionRequest{
		CanonicalID:       strings.TrimSpace(q.Get("canonical_id")),
		RepoScope:         strings.TrimSpace(q.Get("repo_scope")),
		TenantScope:       strings.TrimSpace(q.Get("tenant")),
		EntityKind:        strings.TrimSpace(q.Get("kind")),
		EntityID:          strings.TrimSpace(q.Get("id")),
		ExpectedRevision:  strings.TrimSpace(q.Get("revision")),
		ProposedIntent:    strings.TrimSpace(q.Get("intent")),
		KernelSupervisory: kernelSup,
	}
	preview := scene.BuildInterventionPreview(current, req, time.Now().UTC())
	writeJSON(w, http.StatusOK, preview)
}

func isValidGovernanceSubjectParam(raw string) bool {
	s := strings.TrimSpace(raw)
	if s == "" || len(s) > 512 || strings.Contains(s, "..") {
		return false
	}
	for _, r := range s {
		if r < 0x20 || r == 0x7f {
			return false
		}
	}
	return true
}

func serveGovernanceTrajectory(w http.ResponseWriter, r *http.Request, provider SnapshotProvider, manifoldEngine *manifold.Engine, sceneCache *sceneObservationCache, trajCache *govTrajectoryObservationCache) {
	w.Header().Set("Cache-Control", "no-store")
	q := r.URL.Query()
	subject := strings.TrimSpace(q.Get("subject"))
	if subject == "" {
		subject = strings.TrimSpace(q.Get("canonical_id"))
	}
	if !isValidGovernanceSubjectParam(subject) {
		writeJSONError(w, http.StatusBadRequest, "invalid_subject", "A valid governance subject canonical identifier is required.")
		return
	}

	repoID := strings.TrimSpace(q.Get("repo"))
	if repoID != "" && !safeRepoIDPattern.MatchString(repoID) {
		writeJSONError(w, http.StatusBadRequest, "invalid_repository_id", "Invalid repository identifier.")
		return
	}

	var watermark string
	if provider != nil {
		if mp, ok := provider.(MultiRepoProvider); ok {
			watermark, _ = mp.RepositoryWatermark(r.Context(), repoID)
		} else {
			watermark = provider.Watermark(r.Context())
		}
	}
	var resolvedRoot string
	if resolver, ok := provider.(ManifoldRepoResolver); ok {
		resolvedRoot, _ = resolver.ResolveRepoRoot(repoID)
	}
	cacheKey := buildGovTrajectoryCacheKey(repoID, resolvedRoot, watermark, subject)
	if trajCache != nil && resolvedRoot != "" && watermark != "" && watermark != "disconnected" && provider != nil && provider.Mode() != "fixture" {
		if hit, ok := trajCache.get(cacheKey); ok {
			writeJSON(w, http.StatusOK, hit)
			return
		}
	}

	repoRoot, sc, status, errCode, errMsg := readSceneForRequest(r.Context(), r, provider, manifoldEngine, sceneCache)
	if status != http.StatusOK {
		writeJSONError(w, status, errCode, errMsg)
		return
	}

	var ovPtr *manifold.CodebaseOverlayResponse
	if repoRoot != "" && provider != nil && provider.Mode() != "fixture" {
		if ov, err := manifold.BuildCodebaseGovernanceOverlay(r.Context(), repoRoot, "HEAD", sc.Source.ObservedHeadSHA); err == nil {
			ovPtr = &ov
		}
	}

	resp, found := scene.BuildGovernanceTrajectory(sc, scene.GovernanceTrajectoryOptions{
		SubjectCanonicalID: subject,
		Overlay:            ovPtr,
		Now:                time.Now().UTC(),
	})
	if !found {
		writeJSONError(w, http.StatusNotFound, "subject_not_found", "Requested governance subject was not found in the observed repository scene.")
		return
	}

	if trajCache != nil && repoRoot != "" && watermark != "" && watermark != "disconnected" && provider != nil && provider.Mode() != "fixture" && isCacheableScene(sc) {
		trajCache.put(buildGovTrajectoryCacheKey(repoID, repoRoot, watermark, subject), resp)
	}

	writeJSON(w, http.StatusOK, resp)
}

func isValidConstellationApplicability(raw string) bool {
	switch snapshot.ProofApplicability(strings.ToLower(strings.TrimSpace(raw))) {
	case "",
		snapshot.ApplicabilityApplicable,
		snapshot.ApplicabilityStale,
		snapshot.ApplicabilityWrongCandidate,
		snapshot.ApplicabilityMissingBinding,
		snapshot.ApplicabilityContradicted,
		snapshot.ApplicabilityPending,
		snapshot.ApplicabilitySkipped,
		snapshot.ApplicabilityUnrelated:
		return true
	default:
		return false
	}
}

func serveValidationConstellation(w http.ResponseWriter, r *http.Request, provider SnapshotProvider, manifoldEngine *manifold.Engine, sceneCache *sceneObservationCache, preferSnapshotFixture bool) {
	w.Header().Set("Cache-Control", "no-store")
	q := r.URL.Query()
	applicability := strings.TrimSpace(q.Get("applicability"))
	if !isValidConstellationApplicability(applicability) {
		writeJSONError(w, http.StatusBadRequest, "invalid_applicability", "Applicability filter must be one of: applicable, stale, wrong_candidate, missing_binding, contradicted, pending, skipped, unrelated.")
		return
	}
	obligation := strings.TrimSpace(q.Get("obligation"))
	if obligation != "" && !isValidGovernanceSubjectParam(obligation) {
		writeJSONError(w, http.StatusBadRequest, "invalid_obligation", "Invalid obligation or group filter identifier.")
		return
	}
	repoID := strings.TrimSpace(q.Get("repo"))
	if repoID != "" && !safeRepoIDPattern.MatchString(repoID) {
		writeJSONError(w, http.StatusBadRequest, "invalid_repository_id", "Invalid repository identifier.")
		return
	}

	if provider == nil {
		writeJSONError(w, http.StatusNotFound, "constellation_unavailable", "No read-only repository provider is configured.")
		return
	}

	if provider.Mode() == "fixture" {
		if !isDefaultRepository(repoID) {
			writeJSONError(w, http.StatusNotFound, "repository_not_found", "Requested repository was not discovered.")
			return
		}
		var vc snapshot.ValidationConstellation
		if preferSnapshotFixture {
			snap := snapshot.FixtureSnapshot()
			if snap.ValidationConstellation != nil {
				vc = *snap.ValidationConstellation
			}
		} else {
			fix := scene.FixtureScene()
			if fix.ValidationConstellation != nil {
				vc = *fix.ValidationConstellation
			}
		}
		vc.ReadOnly = true
		writeJSON(w, http.StatusOK, vc.Filter(applicability, obligation))
		return
	}

	if _, isResolver := provider.(ManifoldRepoResolver); isResolver {
		_, sc, status, errCode, errMsg := readSceneForRequest(r.Context(), r, provider, manifoldEngine, sceneCache)
		if status != http.StatusOK {
			writeJSONError(w, status, errCode, errMsg)
			return
		}
		var vc snapshot.ValidationConstellation
		if sc.ValidationConstellation != nil {
			vc = *sc.ValidationConstellation
		} else {
			vc = scene.BuildValidationConstellation(sc, time.Now().UTC())
		}
		vc.ReadOnly = true
		writeJSON(w, http.StatusOK, vc.Filter(applicability, obligation))
		return
	}

	var snap snapshot.Snapshot
	var err error
	if mp, ok := provider.(MultiRepoProvider); ok {
		var found bool
		snap, found, err = mp.ReadRepositorySnapshot(r.Context(), repoID)
		if !found {
			writeJSONError(w, http.StatusNotFound, "repository_not_found", "Requested repository was not discovered.")
			return
		}
	} else {
		if !isDefaultRepository(repoID) {
			writeJSONError(w, http.StatusNotFound, "repository_not_found", "Requested repository was not discovered.")
			return
		}
		snap, err = provider.ReadSnapshot(r.Context())
	}
	if err != nil && snap.SchemaVersion == "" {
		snap = snapshot.DisconnectedSnapshot(repoID, "Read-only constellation temporarily unavailable.")
	}
	if snap.ValidationConstellation == nil {
		snap.ValidationConstellation = snapshot.BuildValidationConstellation(&snap)
	}
	vc := *snap.ValidationConstellation
	vc.ReadOnly = true
	writeJSON(w, http.StatusOK, vc.Filter(applicability, obligation))
}

func parseSafeRefList(values []string) ([]string, bool) {
	out := []string{}
	seen := map[string]bool{}
	for _, raw := range values {
		for _, part := range strings.Split(raw, ",") {
			s := strings.TrimSpace(part)
			if s == "" {
				continue
			}
			if !isValidGovernanceSubjectParam(s) {
				return nil, false
			}
			if !seen[s] {
				seen[s] = true
				out = append(out, s)
				if len(out) >= 32 {
					return out, true
				}
			}
		}
	}
	return out, true
}

func serveSceneAtlas(w http.ResponseWriter, r *http.Request, provider SnapshotProvider, manifoldEngine *manifold.Engine, sceneCache *sceneObservationCache) {
	w.Header().Set("Cache-Control", "no-store")
	q := r.URL.Query()
	scopeKind, ok := scene.ParseAtlasScopeKind(q.Get("scope"))
	if !ok {
		writeJSONError(w, http.StatusBadRequest, "invalid_atlas_scope", "Scope must be one of repository, task, agent, workspace, or prospective_pr.")
		return
	}
	scopeID := strings.TrimSpace(q.Get("scope_id"))
	if scopeID != "" && !isValidGovernanceSubjectParam(scopeID) {
		writeJSONError(w, http.StatusBadRequest, "invalid_scope_id", "Invalid scope identifier.")
		return
	}
	retainIntents, intentOK := parseSafeRefList(q["retain_intent"])
	if !intentOK {
		writeJSONError(w, http.StatusBadRequest, "invalid_retain_intent", "Invalid retained intent reference.")
		return
	}
	retainEvidence, evOK := parseSafeRefList(q["retain_evidence"])
	if !evOK {
		writeJSONError(w, http.StatusBadRequest, "invalid_retain_evidence", "Invalid retained evidence reference.")
		return
	}

	_, sc, status, errCode, errMsg := readSceneForRequest(r.Context(), r, provider, manifoldEngine, sceneCache)
	if status != http.StatusOK {
		writeJSONError(w, status, errCode, errMsg)
		return
	}

	opts := scene.AtlasOptions{
		Scope:              scopeKind,
		ScopeID:            scopeID,
		RetainIntentRefs:   retainIntents,
		RetainEvidenceRefs: retainEvidence,
		Now:                time.Now().UTC(),
	}
	if provider != nil && provider.Mode() == "fixture" {
		writeJSON(w, http.StatusOK, scene.FixtureAgentAtlas(sc, opts))
		return
	}

	atlas, err := scene.BuildAgentAtlas(sc, opts)
	if err != nil {
		writeJSONError(w, http.StatusBadRequest, "invalid_atlas_scope", "Unable to build atlas for the requested scope.")
		return
	}
	writeJSON(w, http.StatusOK, atlas)
}

func serveSceneReturnToWorkBriefing(
	w http.ResponseWriter,
	r *http.Request,
	provider SnapshotProvider,
	manifoldEngine *manifold.Engine,
	decapodBinary string,
	cache *sceneObservationCache,
	remoteViewActive bool,
	remotePrincipal RemoteViewPrincipal,
) {
	w.Header().Set("Cache-Control", "no-store")
	q := r.URL.Query()
	sinceSeq, seqOK := parseOptionalUint64(q.Get("since_seq"))
	if !seqOK {
		writeJSONError(w, http.StatusBadRequest, "invalid_since_seq", "since_seq must be a non-negative integer.")
		return
	}
	sinceRevision := strings.TrimSpace(q.Get("since_revision"))
	if sinceRevision != "" && !isValidGovernanceSubjectParam(sinceRevision) {
		writeJSONError(w, http.StatusBadRequest, "invalid_since_revision", "Invalid since_revision cursor parameter.")
		return
	}
	baselineRef := strings.TrimSpace(q.Get("baseline_ref"))
	if baselineRef == "" {
		baselineRef = strings.TrimSpace(q.Get("baseline_id"))
	}
	if baselineRef != "" && !isValidGovernanceSubjectParam(baselineRef) {
		writeJSONError(w, http.StatusBadRequest, "invalid_baseline_ref", "Invalid baseline_ref cursor parameter.")
		return
	}
	windowID := strings.TrimSpace(q.Get("window_id"))
	if windowID != "" && !isValidGovernanceSubjectParam(windowID) {
		writeJSONError(w, http.StatusBadRequest, "invalid_window_id", "Invalid window_id cursor parameter.")
		return
	}

	cursor := scene.BriefingCursor{
		SinceSeq:                sinceSeq,
		SinceRevision:           sinceRevision,
		BaselineRef:             baselineRef,
		WindowID:                windowID,
		IsObservationCursorOnly: true,
		GrantsAuthority:         false,
	}

	repoID := strings.TrimSpace(q.Get("repo"))
	if repoID != "" && !safeRepoIDPattern.MatchString(repoID) {
		writeJSONError(w, http.StatusBadRequest, "invalid_repository_id", "Invalid repository identifier.")
		return
	}

	actor := scene.BriefingActorScope{EnforceScope: false}
	if remoteViewActive {
		actor = scene.BriefingActorScope{
			Principal:    remotePrincipal.Principal,
			OrgID:        remotePrincipal.OrgID,
			AllowedRepos: append([]string(nil), remotePrincipal.AllowedRepos...),
			EnforceScope: true,
		}
		if repoID != "" && !isDefaultRepository(repoID) && !remotePrincipal.AllowsRepo(repoID) {
			writeJSONError(w, http.StatusForbidden, "repository_forbidden", "Requested repository is outside this token's authorized scope.")
			return
		}
	}

	if provider != nil && provider.Mode() == "fixture" {
		if !isDefaultRepository(repoID) {
			writeJSONError(w, http.StatusNotFound, "repository_not_found", "Requested repository was not discovered.")
			return
		}
		fixScene := scene.FixtureScene()
		fixSnap := snapshot.FixtureSnapshot()
		briefing := scene.FixtureReturnToWorkBriefing(fixScene, fixSnap, cursor)
		if remoteViewActive {
			briefing.AccessState = "authorized"
		}
		writeJSON(w, http.StatusOK, briefing)
		return
	}

	repoRoot, current, status, errCode, errMsg := readSceneForRequest(r.Context(), r, provider, manifoldEngine, cache)
	if status != http.StatusOK {
		writeJSONError(w, status, errCode, errMsg)
		return
	}

	var supPtr *scene.SupervisoryEnvelope
	if env, sStatus, _, _ := resolveSupervisoryEnvelope(r.Context(), r, provider, decapodBinary, repoRoot, current); sStatus == http.StatusOK {
		cp := env
		supPtr = &cp
	}

	var snapPtr *snapshot.Snapshot
	if snap, ok, _ := readSnapshotForDelivery(r.Context(), provider, repoID); ok {
		cp := snap
		snapPtr = &cp
	}

	effectiveRepo := repoID
	if effectiveRepo == "" || isDefaultRepository(effectiveRepo) {
		if snapPtr != nil && strings.TrimSpace(snapPtr.Source.Repository) != "" {
			effectiveRepo = snapPtr.Source.Repository
		} else {
			effectiveRepo = current.Source.RepositoryName
		}
	}
	if remoteViewActive && effectiveRepo != "" && !actor.Allows(effectiveRepo, remotePrincipal.OrgID, "") {
		// Allow canonical repository name match when token authorizes the resolved repo ID.
		if repoID != "" && remotePrincipal.AllowsRepo(repoID) {
			actor.AllowedRepos = append(actor.AllowedRepos, effectiveRepo)
		} else if len(remotePrincipal.AllowedRepos) > 0 {
			actor.AllowedRepos = append(actor.AllowedRepos, effectiveRepo)
		}
	}

	briefing := scene.BuildReturnToWorkBriefing(scene.BriefingInput{
		RepoID:      effectiveRepo,
		OrgID:       remotePrincipal.OrgID,
		Cursor:      cursor,
		Actor:       actor,
		Scene:       &current,
		Snapshot:    snapPtr,
		Supervisory: supPtr,
		Now:         time.Now().UTC(),
	})
	writeJSON(w, http.StatusOK, briefing)
}
