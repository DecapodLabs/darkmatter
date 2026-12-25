package server

import (
	"net/http"
	"strings"
	"time"

	"github.com/DecapodLabs/darkmatter/internal/manifold"
)

func resolveCodebaseRepoRoot(r *http.Request, provider SnapshotProvider) (string, bool, int, string, string) {
	q := r.URL.Query()
	repoID := strings.TrimSpace(q.Get("repo"))
	if repoID != "" && !safeRepoIDPattern.MatchString(repoID) {
		return "", false, http.StatusBadRequest, "invalid_repository_id", "Invalid repository identifier."
	}
	if provider == nil {
		return "", false, http.StatusNotFound, "codebase_unavailable", "No read-only repository provider is configured."
	}
	if provider.Mode() == "fixture" {
		if !isDefaultRepository(repoID) {
			return "", false, http.StatusNotFound, "repository_not_found", "Requested repository was not discovered."
		}
		return "", true, http.StatusOK, "", ""
	}
	resolver, ok := provider.(ManifoldRepoResolver)
	if !ok {
		return "", false, http.StatusNotFound, "codebase_unavailable", "Codebase observation requires a local repository provider."
	}
	repoRoot, found := resolver.ResolveRepoRoot(repoID)
	if !found || repoRoot == "" {
		if isDefaultRepository(repoID) {
			if dp, ok := provider.(DiscoveryProvider); ok {
				report := dp.DiscoveryReport()
				if strings.TrimSpace(report.Summary) != "" {
					return "", false, http.StatusNotFound, "repository_not_found", report.Summary
				}
			}
		}
		return "", false, http.StatusNotFound, "repository_not_found", "Requested repository was not discovered."
	}
	return repoRoot, false, http.StatusOK, "", ""
}

func validateOptionalCodebaseRev(raw string) bool {
	s := strings.TrimSpace(raw)
	if s == "" || strings.EqualFold(s, "HEAD") || strings.EqualFold(s, "genesis") || strings.EqualFold(s, "anchor") {
		return true
	}
	return manifold.ValidateRevParam(s)
}

func serveCodebaseHistory(w http.ResponseWriter, r *http.Request, provider SnapshotProvider) {
	w.Header().Set("Cache-Control", "no-store")
	repoRoot, isFixture, status, errCode, errMsg := resolveCodebaseRepoRoot(r, provider)
	if status != http.StatusOK {
		writeJSONError(w, status, errCode, errMsg)
		return
	}
	q := r.URL.Query()
	limit, limOK := parseSceneBoundedInt(q.Get("limit"), 100, 1, 250)
	if !limOK {
		writeJSONError(w, http.StatusBadRequest, "invalid_limit", "Limit must be an integer between 1 and 250.")
		return
	}
	pinnedHead := strings.TrimSpace(q.Get("pinned_head"))
	if pinnedHead != "" && !manifold.ValidateRevParam(pinnedHead) {
		writeJSONError(w, http.StatusBadRequest, "invalid_pinned_head", "Invalid pinned_head revision.")
		return
	}
	if isFixture {
		writeJSON(w, http.StatusOK, fixtureCodebaseHistory())
		return
	}
	resp, err := manifold.BuildCodebaseHistory(r.Context(), manifold.CodebaseHistoryOptions{
		RepoRoot:      repoRoot,
		PinnedHeadSHA: pinnedHead,
		Cursor:        strings.TrimSpace(q.Get("cursor")),
		Limit:         limit,
	})
	if err != nil {
		writeJSONError(w, http.StatusInternalServerError, "codebase_history_error", "Unable to read accepted Git history for the selected repository.")
		return
	}
	writeJSONForRequest(w, r, http.StatusOK, resp)
}

func serveCodebaseMesh(w http.ResponseWriter, r *http.Request, provider SnapshotProvider) {
	w.Header().Set("Cache-Control", "no-store")
	repoRoot, isFixture, status, errCode, errMsg := resolveCodebaseRepoRoot(r, provider)
	if status != http.StatusOK {
		writeJSONError(w, status, errCode, errMsg)
		return
	}
	q := r.URL.Query()
	rev := strings.TrimSpace(q.Get("rev"))
	compare := strings.TrimSpace(q.Get("compare"))
	pinnedHead := strings.TrimSpace(q.Get("pinned_head"))
	if !validateOptionalCodebaseRev(rev) {
		writeJSONError(w, http.StatusBadRequest, "invalid_rev", "Invalid rev parameter.")
		return
	}
	if !validateOptionalCodebaseRev(compare) {
		writeJSONError(w, http.StatusBadRequest, "invalid_compare", "Invalid compare parameter.")
		return
	}
	if pinnedHead != "" && !manifold.ValidateRevParam(pinnedHead) {
		writeJSONError(w, http.StatusBadRequest, "invalid_pinned_head", "Invalid pinned_head parameter.")
		return
	}
	if isFixture {
		writeJSON(w, http.StatusOK, fixtureCodebaseMesh(rev, compare))
		return
	}
	resp, err := manifold.BuildCodebaseMesh(r.Context(), manifold.CodebaseMeshOptions{
		RepoRoot:      repoRoot,
		Rev:           rev,
		CompareRev:    compare,
		PinnedHeadSHA: pinnedHead,
	})
	if err != nil {
		writeJSONError(w, http.StatusInternalServerError, "codebase_mesh_error", "Unable to reconstruct codebase mesh for the requested revision.")
		return
	}
	writeJSONForRequest(w, r, http.StatusOK, resp)
}

func serveCodebaseComponentHistory(w http.ResponseWriter, r *http.Request, provider SnapshotProvider) {
	w.Header().Set("Cache-Control", "no-store")
	repoRoot, isFixture, status, errCode, errMsg := resolveCodebaseRepoRoot(r, provider)
	if status != http.StatusOK {
		writeJSONError(w, status, errCode, errMsg)
		return
	}
	q := r.URL.Query()
	comp := strings.TrimSpace(q.Get("component"))
	if comp == "" || !manifold.ValidateComponentParam(comp) {
		writeJSONError(w, http.StatusBadRequest, "invalid_component", "A valid component identifier is required.")
		return
	}
	pinnedHead := strings.TrimSpace(q.Get("pinned_head"))
	if pinnedHead != "" && !manifold.ValidateRevParam(pinnedHead) {
		writeJSONError(w, http.StatusBadRequest, "invalid_pinned_head", "Invalid pinned_head parameter.")
		return
	}
	if isFixture {
		h := fixtureCodebaseHistory()
		intro := h.Commits[0]
		last := h.Commits[len(h.Commits)-1]
		writeJSON(w, http.StatusOK, manifold.ComponentHistoryResponse{
			Repository:          h.Repository,
			ComponentID:         comp,
			AnchorSHA:           h.Anchor.AnchorSHA,
			PinnedHeadSHA:       h.PinnedHeadSHA,
			IntroducedRev:       &intro,
			LastTransformedRev:  &last,
			TransformCount:      2,
			RecentTransforms:    h.Commits,
			HistoryCompleteness: "complete",
		})
		return
	}
	resp, err := manifold.BuildComponentHistory(r.Context(), manifold.ComponentHistoryOptions{
		RepoRoot:      repoRoot,
		ComponentID:   comp,
		PinnedHeadSHA: pinnedHead,
	})
	if err != nil {
		writeJSONError(w, http.StatusInternalServerError, "component_history_error", "Unable to read component history.")
		return
	}
	writeJSON(w, http.StatusOK, resp)
}

func serveCodebaseOverlay(w http.ResponseWriter, r *http.Request, provider SnapshotProvider) {
	w.Header().Set("Cache-Control", "no-store")
	repoRoot, isFixture, status, errCode, errMsg := resolveCodebaseRepoRoot(r, provider)
	if status != http.StatusOK {
		writeJSONError(w, status, errCode, errMsg)
		return
	}
	q := r.URL.Query()
	rev := strings.TrimSpace(q.Get("rev"))
	pinnedHead := strings.TrimSpace(q.Get("pinned_head"))
	if !validateOptionalCodebaseRev(rev) {
		writeJSONError(w, http.StatusBadRequest, "invalid_rev", "Invalid rev parameter.")
		return
	}
	if pinnedHead != "" && !manifold.ValidateRevParam(pinnedHead) {
		writeJSONError(w, http.StatusBadRequest, "invalid_pinned_head", "Invalid pinned_head parameter.")
		return
	}
	if isFixture {
		writeJSON(w, http.StatusOK, manifold.CodebaseOverlayResponse{
			SchemaVersion: manifold.CodebaseOverlaySchemaVersion,
			Repository:    "fixture/demo",
			RevisionSHA:   "22222222bbbbbbbb",
			IsCurrentHead: true,
			Status:        "current",
			Disclosure:    "Fixture demonstration overlay.",
			Bindings:      []manifold.CodebaseGovernanceBinding{},
		})
		return
	}
	resp, err := manifold.BuildCodebaseGovernanceOverlay(r.Context(), repoRoot, rev, pinnedHead)
	if err != nil {
		writeJSONError(w, http.StatusInternalServerError, "codebase_overlay_error", "Unable to read revision-bound governance overlay.")
		return
	}
	writeJSONForRequest(w, r, http.StatusOK, resp)
}

func serveCodebaseComponentDetail(w http.ResponseWriter, r *http.Request, provider SnapshotProvider) {
	w.Header().Set("Cache-Control", "no-store")
	attachSourceCorrelationHeader(w, r)
	q := r.URL.Query()
	repoID := strings.TrimSpace(q.Get("repo"))
	comp := strings.TrimSpace(q.Get("component"))
	rev := strings.TrimSpace(q.Get("rev"))
	repoRoot, isFixture, status, errCode, errMsg := resolveCodebaseRepoRoot(r, provider)
	if status != http.StatusOK {
		writeSourceReadError(w, r, status, errCode, errMsg, "component_detail", repoID, rev, comp, false)
		return
	}
	if comp == "" || !manifold.ValidateComponentParam(comp) {
		writeSourceReadError(w, r, http.StatusBadRequest, "invalid_component", "A valid component identifier is required.", "component_detail", repoID, rev, comp, false)
		return
	}
	if !validateOptionalCodebaseRev(rev) {
		writeSourceReadError(w, r, http.StatusBadRequest, "invalid_rev", "Invalid rev parameter.", "component_detail", repoID, rev, comp, false)
		return
	}
	pinnedHead := strings.TrimSpace(q.Get("pinned_head"))
	if pinnedHead != "" && !manifold.ValidateRevParam(pinnedHead) {
		writeSourceReadError(w, r, http.StatusBadRequest, "invalid_pinned_head", "Invalid pinned_head parameter.", "component_detail", repoID, pinnedHead, comp, false)
		return
	}
	if isFixture {
		writeJSON(w, http.StatusOK, fixtureCodebaseComponentDetail(comp, rev))
		return
	}
	resp, err := manifold.BuildCodebaseComponentDetail(r.Context(), manifold.ComponentDetailOptions{
		Inventory: r.URL.Query().Get("inventory") == "1", After: r.URL.Query().Get("after"), ExactPath: r.URL.Query().Get("exact_path"),
		RepoRoot:      repoRoot,
		Rev:           rev,
		ComponentID:   comp,
		PinnedHeadSHA: pinnedHead,
	})
	if err != nil {
		workspaceInspectErrorDiagnostic(w, r, err, "component_detail", repoID, rev, comp, "component_detail_error", "Unable to extract committed source structure for the requested component.")
		return
	}
	writeJSON(w, http.StatusOK, resp)
}

func serveCodebaseTrajectory(w http.ResponseWriter, r *http.Request, provider SnapshotProvider) {
	w.Header().Set("Cache-Control", "no-store")
	repoRoot, isFixture, status, errCode, errMsg := resolveCodebaseRepoRoot(r, provider)
	if status != http.StatusOK {
		writeJSONError(w, status, errCode, errMsg)
		return
	}
	q := r.URL.Query()
	comp := strings.TrimSpace(q.Get("component"))
	if comp == "" || !manifold.ValidateComponentParam(comp) {
		writeJSONError(w, http.StatusBadRequest, "invalid_component", "A valid component identifier is required.")
		return
	}
	neighborhood, nOK := parseSceneBoundedInt(q.Get("neighborhood"), 1, 0, 1)
	if !nOK {
		writeJSONError(w, http.StatusBadRequest, "invalid_neighborhood", "Neighborhood must be 0 or 1.")
		return
	}
	maxSlices, msOK := parseSceneBoundedInt(q.Get("max_slices"), 24, 2, 64)
	if !msOK {
		writeJSONError(w, http.StatusBadRequest, "invalid_max_slices", "max_slices must be between 2 and 64.")
		return
	}
	pinnedHead := strings.TrimSpace(q.Get("pinned_head"))
	if pinnedHead != "" && !manifold.ValidateRevParam(pinnedHead) {
		writeJSONError(w, http.StatusBadRequest, "invalid_pinned_head", "Invalid pinned_head parameter.")
		return
	}
	if isFixture {
		writeJSON(w, http.StatusOK, fixtureCodebaseTrajectory(comp, neighborhood))
		return
	}
	resp, err := manifold.BuildComponentTrajectory(r.Context(), manifold.ComponentTrajectoryOptions{
		RepoRoot:      repoRoot,
		ComponentID:   comp,
		Neighborhood:  neighborhood,
		PinnedHeadSHA: pinnedHead,
		MaxSlices:     maxSlices,
	})
	if err != nil {
		writeJSONError(w, http.StatusInternalServerError, "component_trajectory_error", "Unable to reconstruct architectural spacetime trajectory for the requested component.")
		return
	}
	writeJSON(w, http.StatusOK, resp)
}

func serveCodebaseEcosystem(w http.ResponseWriter, r *http.Request, provider SnapshotProvider) {
	w.Header().Set("Cache-Control", "no-store")
	if provider == nil {
		writeJSONError(w, http.StatusNotFound, "codebase_unavailable", "No read-only repository provider is configured.")
		return
	}
	if provider.Mode() == "fixture" {
		writeJSON(w, http.StatusOK, fixtureCodebaseEcosystem())
		return
	}
	resolver, ok := provider.(ManifoldRepoResolver)
	if !ok {
		writeJSONError(w, http.StatusNotFound, "codebase_unavailable", "Ecosystem observation requires a local repository provider.")
		return
	}

	postureByID := map[string]string{}
	nameByID := map[string]string{}
	if summaries, err := collectRepositorySummaries(r.Context(), provider); err == nil {
		for _, s := range summaries {
			postureByID[s.ID] = s.Posture
			if s.Label != "" {
				nameByID[s.ID] = s.Label
			} else if s.Name != "" {
				nameByID[s.ID] = s.Name
			}
		}
	}

	roots := resolver.ListRepoRoots()
	targets := make([]manifold.EcosystemRepoInput, 0, len(roots))
	for _, rt := range roots {
		targets = append(targets, manifold.EcosystemRepoInput{
			RepoID:            rt.ID,
			Name:              nameByID[rt.ID],
			RepoRoot:          rt.RepoRoot,
			GovernancePosture: postureByID[rt.ID],
		})
	}

	resp, err := manifold.BuildCodebaseEcosystem(r.Context(), targets)
	if err != nil {
		writeJSONError(w, http.StatusInternalServerError, "codebase_ecosystem_error", "Unable to build bounded ecosystem summary.")
		return
	}
	if dp, ok := provider.(DiscoveryProvider); ok {
		disc := dp.DiscoveryReport()
		resp.Discovery = &disc
	}
	writeJSON(w, http.StatusOK, resp)
}

func fixtureCodebaseEcosystem() manifold.CodebaseEcosystemResponse {
	return manifold.CodebaseEcosystemResponse{
		SchemaVersion: manifold.CodebaseEcosystemSchemaVersion,
		GeneratedAt:   time.Now().UTC().Format(time.RFC3339),
		ReadOnly:      true,
		Repositories: []manifold.EcosystemRepoNode{
			{
				RepoID:              "default",
				Name:                "fixture/demo",
				RepoScope:           "fixture/demo",
				HeadSHA:             "22222222bbbbbbbb22222222bbbbbbbb22222222",
				HeadShortSHA:        "22222222",
				Branch:              "main",
				ModuleCount:         3,
				EdgeCount:           2,
				FileCount:           15,
				TotalBytes:          44500,
				GovernedCommitCount: 2,
				GovernancePosture:   "quiet_verified",
				Languages:           []string{"go"},
				RegionSilhouettes: []manifold.EcosystemRegionSilhouette{
					{ID: "src/core", Label: "src/core", Layer: "domain", Centroid: [3]float64{0, 0.05, 0}, Radius: 0.48, ModuleCount: 1, SourceBytes: 18400},
					{ID: "src/api", Label: "src/api", Layer: "interface", Centroid: [3]float64{0.62, 0.14, 0.28}, Radius: 0.36, ModuleCount: 1, SourceBytes: 11200},
					{ID: "src/adapter", Label: "src/adapter", Layer: "interface", Centroid: [3]float64{-0.58, -0.08, 0.42}, Radius: 0.40, ModuleCount: 1, SourceBytes: 14900},
				},
				CoverageNote: "Fixture demonstration repository.",
			},
		},
		CrossRepoEdges: []manifold.EcosystemCrossRepoEdge{},
		Disclosure:     "Fixture ecosystem summary. Zero invented cross-repository links.",
		ComputeMs:      0.1,
	}
}

func fixtureCodebaseTrajectory(comp string, neighborhood int) manifold.ComponentTrajectoryResponse {
	h := fixtureCodebaseHistory()
	c0 := h.Commits[0]
	c1 := h.Commits[1]
	obs := []manifold.TrajectoryDependentRef{}
	pot := []manifold.TrajectoryDependentRef{}
	if neighborhood >= 1 {
		obs = []manifold.TrajectoryDependentRef{
			{ComponentID: "src/adapter", FilePath: "src/adapter/client.go", Relation: "static_import", Basis: "co_modified_in_commit", WitnessedInCommit: true, EvidenceRef: "src/adapter/client.go:18"},
		}
		pot = []manifold.TrajectoryDependentRef{
			{ComponentID: "src/api", FilePath: "src/api/handler.go", Relation: "static_import", Basis: "static_import_untouched_in_commit", WitnessedInCommit: false, EvidenceRef: "src/api/handler.go:12"},
		}
	}
	return manifold.ComponentTrajectoryResponse{
		SchemaVersion:        manifold.ComponentTrajectorySchemaVersion,
		ExtractorVersion:     manifold.ComponentTrajectoryExtractorVersion,
		ReadOnly:             true,
		Repository:           h.Repository,
		RepoScope:            h.RepoScope,
		DefaultBranch:        h.DefaultBranch,
		ComponentID:          comp,
		TargetKind:           "component",
		ResolvedPaths:        []string{comp + "/engine.go"},
		Anchor:               h.Anchor,
		PinnedHeadSHA:        h.PinnedHeadSHA,
		TotalGovernedCommits: 2,
		Coverage:             "complete_trajectory",
		CoverageDisclosure:   "Fixture demonstration trajectory.",
		ObservedEventCommits: 2,
		TotalMatchingCommits: 2,
		NeighborhoodDepth:    neighborhood,
		UnchangedSpanCommits: 0,
		Slices: []manifold.ComponentTrajectorySlice{
			{
				CommitSHA: c0.SHA, ShortSHA: c0.ShortSHA, TreeSHA: c0.TreeSHA, CommitDate: c0.Timestamp, UnixTS: 1790812800,
				OrdinalIndex: 0, Author: c0.Author, Subject: c0.Subject, IsGenesis: true,
				ActivePaths: []string{comp + "/engine.go"}, EventKind: "genesis_baseline", ContinuityFromPrev: "pre_birth",
				CorrespondenceNote:  "Fixture genesis baseline.",
				Metrics:             manifold.TrajectorySliceMetrics{CommittedBytes: 6420, FileCount: 1, SymbolCount: 2, InterfaceCount: 2, IncomingEdgeCount: 1},
				ChangedSymbols:      []manifold.TrajectoryChangedSymbol{},
				ObservedDependents:  []manifold.TrajectoryDependentRef{},
				PotentialDependents: pot,
				GovernanceBinding:   manifold.TrajectoryGovernanceBinding{Status: "historical", ProofVerdict: "unlinked", Refs: []string{}, Disclosure: "Historical fixture slice."},
			},
			{
				CommitSHA: c1.SHA, ShortSHA: c1.ShortSHA, TreeSHA: c1.TreeSHA, ParentSHA: c0.SHA, CommitDate: c1.Timestamp, UnixTS: 1793491200,
				OrdinalIndex: 1, Author: c1.Author, Subject: c1.Subject, IsHead: true,
				ActivePaths: []string{comp + "/engine.go", comp + "/types.go"}, EventKind: "interface_change", ContinuityFromPrev: "verified_exact",
				CorrespondenceNote: "2 declared symbols changed (exported/public interface updated).",
				Metrics:            manifold.TrajectorySliceMetrics{CommittedBytes: 9600, FileCount: 2, SymbolCount: 3, InterfaceCount: 3, IncomingEdgeCount: 2, DeltaBytes: 3180, DeltaFiles: 1, DeltaSymbols: 1},
				ChangedSymbols: []manifold.TrajectoryChangedSymbol{
					{Name: "Run", Kind: "method", Visibility: "exported", ChangeKind: "added", FilePath: comp + "/engine.go", Line: 34, Location: comp + "/engine.go:34", SignatureHint: "func (e *Engine) Run(cfg EngineConfig) error"},
				},
				ObservedDependents:  obs,
				PotentialDependents: pot,
				GovernanceBinding:   manifold.TrajectoryGovernanceBinding{Status: "current", ProofVerdict: "verified", PassedChecks: 2, Refs: []string{"git:22222222:.decapod/governance.json"}, Disclosure: "Fixture HEAD governance binding."},
			},
		},
	}
}

func fixtureCodebaseComponentDetail(comp, rev string) manifold.CodebaseComponentDetailResponse {
	h := fixtureCodebaseHistory()
	isGen := strings.EqualFold(rev, "genesis") || strings.HasPrefix(rev, "1111")
	cur := h.Commits[1]
	if isGen {
		cur = h.Commits[0]
	}
	f1 := comp + "/engine.go"
	f2 := comp + "/types.go"
	s1 := f2 + "::struct::EngineConfig:12"
	s2 := f1 + "::struct::Engine:18"
	s3 := f1 + "::method::Run:34"
	return manifold.CodebaseComponentDetailResponse{
		SchemaVersion:    manifold.CodebaseComponentDetailSchemaVersion,
		ExtractorVersion: manifold.CodebaseSymbolExtractorVersion,
		ReadOnly:         true,
		Repository:       h.Repository,
		RepoScope:        h.RepoScope,
		ComponentID:      comp,
		ComponentName:    comp,
		Revision: manifold.CodebaseRevisionMeta{
			SHA: cur.SHA, ShortSHA: cur.ShortSHA, TreeSHA: cur.TreeSHA, Timestamp: cur.Timestamp,
			Author: cur.Author, Subject: cur.Subject, Index: cur.Index, GovernedCount: 2,
			IsGenesis: isGen, IsHead: !isGen, HistoricalReadOnly: isGen,
		},
		Files: []manifold.CodebaseFileDetail{
			{
				FilePath: f1, BaseName: "engine.go", CommittedBytes: 6420, Language: "go", LineCount: 184, Supported: true,
				Symbols: []manifold.CodebaseSymbolNode{
					{ID: s2, Name: "Engine", Kind: "struct", Visibility: "exported", FilePath: f1, Line: 18, SignatureHint: "type Engine struct"},
					{ID: s3, Name: "Run", Kind: "method", Visibility: "exported", FilePath: f1, Line: 34, SignatureHint: "func (e *Engine) Run(cfg EngineConfig) error", OwnerType: "Engine"},
				},
			},
			{
				FilePath: f2, BaseName: "types.go", CommittedBytes: 3180, Language: "go", LineCount: 92, Supported: true,
				Symbols: []manifold.CodebaseSymbolNode{
					{ID: s1, Name: "EngineConfig", Kind: "struct", Visibility: "exported", FilePath: f2, Line: 12, SignatureHint: "type EngineConfig struct"},
				},
			},
		},
		FileEdges: []manifold.CodebaseFileEdge{
			{EdgeID: "f:" + f1 + "->" + f2 + ":static_type_ref", FromFile: f1, ToFile: f2, Kind: "static_type_ref", Basis: "static_import_or_type_ref", EvidenceRef: f1 + ":34"},
		},
		SymbolEdges: []manifold.CodebaseSymbolEdge{
			{EdgeID: "s:" + s3 + "->" + s2 + ":method_of", FromSymbolID: s3, ToSymbolID: s2, FromFile: f1, ToFile: f1, Kind: "method_of", Basis: "static_syntax_declaration", EvidenceRef: f1 + ":34"},
			{EdgeID: "s:" + s3 + "->" + s1 + ":type_ref", FromSymbolID: s3, ToSymbolID: s1, FromFile: f1, ToFile: f2, Kind: "type_ref", Basis: "static_import_or_type_ref", EvidenceRef: f1 + ":34"},
		},
		TotalSymbols: 3,
		Coverage: manifold.CodebaseComponentDetailCoverage{
			TotalComponentFiles: 2, AnalyzedFiles: 2, SupportedLanguages: []string{"go"},
			Disclosure: "Fixture committed source declarations.",
		},
	}
}

func fixtureCodebaseHistory() manifold.CodebaseHistoryResponse {
	commits := []manifold.CodebaseCommitEntry{
		{Index: 0, SHA: "11111111aaaaaaaa11111111aaaaaaaa11111111", ShortSHA: "11111111", TreeSHA: "aaaa0001", Timestamp: "2026-10-01T00:00:00Z", Author: "fixture", Subject: "Initialize Decapod governance", IsGenesis: true},
		{Index: 1, SHA: "22222222bbbbbbbb22222222bbbbbbbb22222222", ShortSHA: "22222222", TreeSHA: "bbbb0002", ParentSHA: "11111111aaaaaaaa11111111aaaaaaaa11111111", Timestamp: "2026-11-01T00:00:00Z", Author: "fixture", Subject: "Expand domain adapters", IsHead: true},
	}
	return manifold.CodebaseHistoryResponse{
		SchemaVersion:        manifold.CodebaseHistorySchemaVersion,
		ReadOnly:             true,
		Repository:           "fixture/demo",
		RepoScope:            "fixture/demo",
		DefaultBranch:        "main",
		PinnedHeadSHA:        commits[1].SHA,
		Anchor:               manifold.DecapodAnchor{AnchorSHA: commits[0].SHA, AnchorShortSHA: "11111111", AnchorTreeSHA: "aaaa0001", AnchorDate: commits[0].Timestamp, AnchorSubject: commits[0].Subject, Basis: "decapod_config_toml", Confidence: "verifiable_init", HistoryCompleteness: "complete", GovernedCommitCount: 2, TotalFirstParentCommits: 2, Disclosure: "Fixture genesis anchor."},
		TotalGovernedCommits: 2,
		PageOffset:           0,
		PageLimit:            100,
		Commits:              commits,
		OverviewSamples:      commits,
	}
}

func fixtureCodebaseMesh(rev, compare string) manifold.CodebaseMeshResponse {
	h := fixtureCodebaseHistory()
	isGen := strings.EqualFold(rev, "genesis") || strings.HasPrefix(rev, "1111")
	cur := h.Commits[1]
	if isGen {
		cur = h.Commits[0]
	}
	comps := []manifold.CodebaseComponentNode{
		{CanonicalID: "fixture/demo::codebase_component::src/core", ID: "src/core", Path: "src/core", Name: "src/core", Layer: "domain", Language: "go", FileCount: 6, SourceBytes: 18400, ChangeKind: "baseline"},
		{CanonicalID: "fixture/demo::codebase_component::src/api", ID: "src/api", Path: "src/api", Name: "src/api", Layer: "interface", Language: "go", FileCount: 4, SourceBytes: 11200, ChangeKind: "baseline"},
	}
	if !isGen {
		comps[0].ChangeKind = "modified"
		comps[1].ChangeKind = "unchanged"
		comps = append(comps, manifold.CodebaseComponentNode{
			CanonicalID: "fixture/demo::codebase_component::src/adapter", ID: "src/adapter", Path: "src/adapter", Name: "src/adapter", Layer: "interface", Language: "go", FileCount: 5, SourceBytes: 14900, ChangeKind: "added",
		})
	}
	edges := []manifold.CodebaseDependencyEdge{
		{EdgeID: "cb:src/api->src/core:import", FromCanonicalID: comps[1].CanonicalID, ToCanonicalID: comps[0].CanonicalID, From: "src/api", To: "src/core", EdgeKind: "import", Basis: "explicit_fk", Weight: 2, ChangeKind: "unchanged"},
	}
	if !isGen {
		edges = append(edges, manifold.CodebaseDependencyEdge{
			EdgeID: "cb:src/adapter->src/core:import", FromCanonicalID: comps[2].CanonicalID, ToCanonicalID: comps[0].CanonicalID, From: "src/adapter", To: "src/core", EdgeKind: "import", Basis: "explicit_fk", Weight: 1, ChangeKind: "added",
		})
	}
	var compRev *manifold.CodebaseRevisionMeta
	if compare != "" {
		g := h.Commits[0]
		compRev = &manifold.CodebaseRevisionMeta{SHA: g.SHA, ShortSHA: g.ShortSHA, TreeSHA: g.TreeSHA, Timestamp: g.Timestamp, Author: g.Author, Subject: g.Subject, Index: 0, GovernedCount: 2, IsGenesis: true}
	}
	return manifold.CodebaseMeshResponse{
		SchemaVersion:    manifold.CodebaseMeshSchemaVersion,
		ExtractorVersion: manifold.CodebaseExtractorVersion,
		GeneratedAt:      time.Now().UTC().Format(time.RFC3339),
		ReadOnly:         true,
		Repository:       h.Repository,
		RepoScope:        h.RepoScope,
		DefaultBranch:    h.DefaultBranch,
		Anchor:           h.Anchor,
		Revision:         manifold.CodebaseRevisionMeta{SHA: cur.SHA, ShortSHA: cur.ShortSHA, TreeSHA: cur.TreeSHA, Timestamp: cur.Timestamp, Author: cur.Author, Subject: cur.Subject, Index: cur.Index, GovernedCount: 2, IsGenesis: isGen, IsHead: !isGen, HistoricalReadOnly: isGen},
		CompareRevision:  compRev,
		Components:       comps,
		Edges:            edges,
		Coverage:         manifold.CodebaseCoverageDisclosure{TotalTreeEntries: 15, AnalyzedSourceFiles: 15, SupportedLanguages: []string{"go"}, EdgeStatus: "recorded", Disclosure: "Fixture demonstration tree."},
	}
}
