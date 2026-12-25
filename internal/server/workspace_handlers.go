package server

import (
	"errors"
	"net/http"
	"strconv"
	"strings"

	"github.com/DecapodLabs/darkmatter/internal/manifold"
)

const maxWorkspaceEpochIDLen = 200

func workspaceRequireGET(w http.ResponseWriter, r *http.Request) bool {
	w.Header().Set("Cache-Control", "no-store")
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		w.Header().Set("Allow", "GET, HEAD")
		writeJSONError(w, http.StatusMethodNotAllowed, "method_not_allowed", "Workspace inspection is strictly read-only; use GET.")
		return false
	}
	return true
}

func workspaceInspectErrorStatus(w http.ResponseWriter, err error, internalCode, internalMsg string) {
	switch {
	case errors.Is(err, manifold.ErrWorkspaceInvalidPath):
		writeJSONError(w, http.StatusBadRequest, "invalid_path", "Path must be a non-empty repository-relative path without '..'.")
	case errors.Is(err, manifold.ErrWorkspaceInvalidRev):
		writeJSONError(w, http.StatusBadRequest, "invalid_rev", "Invalid rev parameter.")
	case errors.Is(err, manifold.ErrWorkspaceInvalidSHA):
		writeJSONError(w, http.StatusBadRequest, "invalid_sha", "sha must be 7-40 lowercase hex characters.")
	case errors.Is(err, manifold.ErrWorkspaceNotFound):
		writeJSONError(w, http.StatusNotFound, "not_found", "Requested object was not found at the selected revision.")
	default:
		writeJSONError(w, http.StatusInternalServerError, internalCode, internalMsg)
	}
}

func workspaceValidEpochID(id string) bool {
	if id == "" || len(id) > maxWorkspaceEpochIDLen {
		return false
	}
	for _, r := range id {
		if !(r == '_' || r == '-' || (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9')) {
			return false
		}
	}
	return true
}

func workspacePinnedHead(w http.ResponseWriter, r *http.Request) (string, bool) {
	pinned := strings.TrimSpace(r.URL.Query().Get("pinned_head"))
	if pinned != "" && !manifold.ValidateRevParam(pinned) {
		writeJSONError(w, http.StatusBadRequest, "invalid_pinned_head", "Invalid pinned_head revision.")
		return "", false
	}
	return pinned, true
}

func serveCodebaseEpochs(w http.ResponseWriter, r *http.Request, provider SnapshotProvider) {
	if !workspaceRequireGET(w, r) {
		return
	}
	repoRoot, isFixture, status, errCode, errMsg := resolveCodebaseRepoRoot(r, provider)
	if status != http.StatusOK {
		writeJSONError(w, status, errCode, errMsg)
		return
	}
	pinned, ok := workspacePinnedHead(w, r)
	if !ok {
		return
	}
	if isFixture {
		writeJSON(w, http.StatusOK, fixtureWorkspaceEpochs())
		return
	}
	resp, err := manifold.BuildWorkspaceEpochIndex(r.Context(), manifold.WorkspaceEpochOptions{RepoRoot: repoRoot, PinnedHeadSHA: pinned})
	if err != nil {
		workspaceInspectErrorStatus(w, err, "workspace_epochs_error", "Unable to index accepted Git history for the selected repository.")
		return
	}
	writeJSONForRequest(w, r, http.StatusOK, resp)
}

func serveCodebaseEpochDetail(w http.ResponseWriter, r *http.Request, provider SnapshotProvider) {
	if !workspaceRequireGET(w, r) {
		return
	}
	repoRoot, isFixture, status, errCode, errMsg := resolveCodebaseRepoRoot(r, provider)
	if status != http.StatusOK {
		writeJSONError(w, status, errCode, errMsg)
		return
	}
	epochID := strings.TrimSpace(r.URL.Query().Get("epoch_id"))
	if !workspaceValidEpochID(epochID) {
		writeJSONError(w, http.StatusBadRequest, "invalid_epoch_id", "epoch_id is required and must be an epoch identifier from /api/codebase/v1/epochs.")
		return
	}
	pinned, ok := workspacePinnedHead(w, r)
	if !ok {
		return
	}
	if isFixture {
		detail, found := fixtureWorkspaceEpochDetail(epochID)
		if !found {
			writeJSONError(w, http.StatusNotFound, "epoch_not_found", "Requested epoch was not found.")
			return
		}
		writeJSON(w, http.StatusOK, detail)
		return
	}
	detail, found, err := manifold.BuildWorkspaceEpochDetail(r.Context(), manifold.WorkspaceEpochOptions{RepoRoot: repoRoot, PinnedHeadSHA: pinned}, epochID)
	if err != nil {
		workspaceInspectErrorStatus(w, err, "workspace_epoch_error", "Unable to resolve the requested epoch.")
		return
	}
	if !found {
		writeJSONError(w, http.StatusNotFound, "epoch_not_found", "Requested epoch was not found.")
		return
	}
	writeJSONForRequest(w, r, http.StatusOK, detail)
}

func serveCodebaseSource(w http.ResponseWriter, r *http.Request, provider SnapshotProvider) {
	if !workspaceRequireGET(w, r) {
		return
	}
	attachSourceCorrelationHeader(w, r)
	q := r.URL.Query()
	repoID := strings.TrimSpace(q.Get("repo"))
	filePath := q.Get("path")
	rev := strings.TrimSpace(q.Get("rev"))
	repoRoot, isFixture, status, errCode, errMsg := resolveCodebaseRepoRoot(r, provider)
	if status != http.StatusOK {
		writeSourceReadError(w, r, status, errCode, errMsg, "source_file", repoID, rev, filePath, false)
		return
	}
	if err := manifold.ValidateWorkspacePath(filePath); err != nil {
		workspaceInspectErrorDiagnostic(w, r, err, "source_file", repoID, rev, filePath, "", "")
		return
	}
	if err := manifold.ValidateWorkspaceRev(rev); err != nil {
		workspaceInspectErrorDiagnostic(w, r, err, "source_file", repoID, rev, filePath, "", "")
		return
	}
	line := 1
	if raw := strings.TrimSpace(q.Get("line")); raw != "" {
		n, err := strconv.Atoi(raw)
		if err != nil {
			writeSourceReadError(w, r, http.StatusBadRequest, "invalid_line", "line must be an integer.", "source_file", repoID, rev, filePath, false)
			return
		}
		if n > 1 {
			line = n
		}
	}
	if isFixture {
		resp, found := fixtureWorkspaceSource(filePath, line)
		if !found {
			writeSourceReadError(w, r, http.StatusNotFound, "not_found", "Requested object was not found at the selected revision.", "source_file", repoID, rev, filePath, false)
			return
		}
		writeJSON(w, http.StatusOK, resp)
		return
	}
	resp, err := manifold.ReadWorkspaceSource(r.Context(), repoRoot, rev, filePath, line)
	if err != nil {
		workspaceInspectErrorDiagnostic(w, r, err, "source_file", repoID, rev, filePath, "workspace_source_error", "Unable to read committed source.")
		return
	}
	writeJSON(w, http.StatusOK, resp)
}

func serveCodebaseDiff(w http.ResponseWriter, r *http.Request, provider SnapshotProvider) {
	if !workspaceRequireGET(w, r) {
		return
	}
	attachSourceCorrelationHeader(w, r)
	q := r.URL.Query()
	repoID := strings.TrimSpace(q.Get("repo"))
	sha := strings.TrimSpace(q.Get("sha"))
	diffPath := q.Get("path")
	repoRoot, isFixture, status, errCode, errMsg := resolveCodebaseRepoRoot(r, provider)
	if status != http.StatusOK {
		writeSourceReadError(w, r, status, errCode, errMsg, "revision_compare", repoID, sha, diffPath, false)
		return
	}
	if err := manifold.ValidateWorkspaceSHA(sha); err != nil {
		workspaceInspectErrorDiagnostic(w, r, err, "revision_compare", repoID, sha, diffPath, "", "")
		return
	}
	if isFixture {
		resp, found := fixtureWorkspaceDiff(sha)
		if !found {
			writeSourceReadError(w, r, http.StatusNotFound, "not_found", "Requested object was not found at the selected revision.", "revision_compare", repoID, sha, diffPath, false)
			return
		}
		writeJSON(w, http.StatusOK, resp)
		return
	}
	offset := 0
	if raw := q.Get("offset"); raw != "" {
		value, e := strconv.Atoi(raw)
		if e != nil {
			writeSourceReadError(w, r, http.StatusBadRequest, "invalid_offset", "Invalid diff offset.", "revision_compare", repoID, sha, diffPath, false)
			return
		}
		offset = value
	}
	parentSha := strings.TrimSpace(q.Get("parent"))
	if parentSha != "" {
		if err := manifold.ValidateWorkspaceSHA(parentSha); err != nil {
			workspaceInspectErrorDiagnostic(w, r, err, "revision_compare", repoID, parentSha, diffPath, "", "")
			return
		}
	}
	resp, err := manifold.ReadWorkspaceDiffPageWithParent(r.Context(), repoRoot, sha, parentSha, diffPath, offset)

	resp.RepoID = repoID
	if resp.RepoID == "" {
		resp.RepoID = "default"
	}
	if err != nil {
		workspaceInspectErrorDiagnostic(w, r, err, "revision_compare", repoID, sha, diffPath, "workspace_diff_error", "Unable to read committed diff.")
		return
	}
	writeJSON(w, http.StatusOK, resp)
}

func serveCodebaseSymbols(w http.ResponseWriter, r *http.Request, provider SnapshotProvider) {
	if !workspaceRequireGET(w, r) {
		return
	}
	attachSourceCorrelationHeader(w, r)
	q := r.URL.Query()
	repoID := strings.TrimSpace(q.Get("repo"))
	filePath := q.Get("path")
	rev := strings.TrimSpace(q.Get("rev"))
	repoRoot, isFixture, status, errCode, errMsg := resolveCodebaseRepoRoot(r, provider)
	if status != http.StatusOK {
		writeSourceReadError(w, r, status, errCode, errMsg, "source_symbols", repoID, rev, filePath, false)
		return
	}
	if err := manifold.ValidateWorkspacePath(filePath); err != nil {
		workspaceInspectErrorDiagnostic(w, r, err, "source_symbols", repoID, rev, filePath, "", "")
		return
	}
	if err := manifold.ValidateWorkspaceRev(rev); err != nil {
		workspaceInspectErrorDiagnostic(w, r, err, "source_symbols", repoID, rev, filePath, "", "")
		return
	}
	if isFixture {
		resp, found := fixtureWorkspaceSymbols(filePath)
		if !found {
			writeSourceReadError(w, r, http.StatusNotFound, "not_found", "Requested object was not found at the selected revision.", "source_symbols", repoID, rev, filePath, false)
			return
		}
		writeJSON(w, http.StatusOK, resp)
		return
	}
	resp, err := manifold.ReadWorkspaceFileSymbols(r.Context(), repoRoot, rev, filePath)
	if err != nil {
		workspaceInspectErrorDiagnostic(w, r, err, "source_symbols", repoID, rev, filePath, "workspace_symbols_error", "Unable to read committed symbols.")
		return
	}
	writeJSON(w, http.StatusOK, resp)
}

const (
	fixtureWorkspaceHeadSHA   = "22222222bbbbbbbb22222222bbbbbbbb22222222"
	fixtureWorkspaceAnchorSHA = "11111111aaaaaaaa11111111aaaaaaaa11111111"
	fixtureWorkspaceEpochID   = "epoch_repo_01_1111111_2222222"
	fixtureWorkspaceFile      = "src/core/engine.go"
	fixtureWorkspaceSourceTxt = "package core\n\n// Engine drives the demo domain.\ntype Engine struct{}\n\n// Run executes one step.\nfunc (e *Engine) Run() error { return nil }\n\nfunc helper() {}\n"
)

func fixtureWorkspaceStr(s string) *string { return &s }

func fixtureWorkspaceContributions(prefix string) []manifold.WorkspaceContribution {
	core := "fixture/demo::codebase_component::src/core"
	adapter := "fixture/demo::codebase_component::src/adapter"
	pr := 7
	return []manifold.WorkspaceContribution{
		{
			ID: prefix + "_repo_01_1111111", Index: 0, SourceRev: fixtureWorkspaceAnchorSHA, SourceShort: "1111111", SourceClock: "2026-10-01T00:00:00Z",
			Author: "fixture", Title: "Initialize Decapod governance", CommitCount: 1, IsPreDecapodAnchor: true, EpistemicClass: "unlinked_observed",
			Additions: 12, ComponentIDs: []string{core},
			FilesChanged: []manifold.WorkspaceFileChange{{Path: fixtureWorkspaceFile, RawPath: fixtureWorkspaceFile, ComponentID: &core, Additions: 12}},
			Commits:      []manifold.WorkspaceUnitCommit{{SHA: fixtureWorkspaceAnchorSHA, ShortSHA: "1111111", Subject: "Initialize Decapod governance", Date: "2026-10-01T00:00:00Z"}},
			CoverageNote: "No Decapod-Checkpoint trailer recorded on this commit; attributed strictly as observed Git change.",
		},
		{
			ID: prefix + "_repo_02_2222222", Index: 1, SourceRev: fixtureWorkspaceHeadSHA, SourceShort: "2222222", SourceClock: "2026-11-01T00:00:00Z",
			GovernanceClock: fixtureWorkspaceStr("2026-11-01T00:00:00Z"), Author: "fixture", Title: "Expand domain adapters (#7)", PRNumber: &pr,
			ChangeID: fixtureWorkspaceStr("chg_fixture_adapters"), CommitCount: 1, CheckpointCount: 1, TouchesGovernance: true,
			EpistemicClass: "governed_checkpoint_with_specs", Additions: 30, Deletions: 2, ComponentIDs: []string{adapter},
			FilesChanged: []manifold.WorkspaceFileChange{
				{Path: "src/adapter/adapter.go", RawPath: "src/adapter/adapter.go", ComponentID: &adapter, Additions: 29, Deletions: 2},
				{Path: ".decapod/governance.json", RawPath: ".decapod/governance.json", Additions: 1},
			},
			Commits:      []manifold.WorkspaceUnitCommit{{SHA: fixtureWorkspaceHeadSHA, ShortSHA: "2222222", Subject: "Expand domain adapters (#7)", Date: "2026-11-01T00:00:00Z", HasCheckpoint: true}},
			CoverageNote: "Recorded Decapod-Checkpoint trailer present; checkpoint proves commit custody, NOT behavioral correctness.",
		},
	}
}

func fixtureWorkspaceEpoch() manifold.WorkspaceEpoch {
	return manifold.WorkspaceEpoch{
		EpochID: fixtureWorkspaceEpochID, Index: 0, Label: "E01 · 2026-10-01", DateStart: "2026-10-01T00:00:00Z", DateEnd: "2026-11-01T00:00:00Z",
		FromSHA: fixtureWorkspaceAnchorSHA, FromShort: "1111111", ToSHA: fixtureWorkspaceHeadSHA, ToShort: "2222222",
		CommitCount: 2, CheckpointCount: 1, PRLinkedCount: 0, UnlinkedCount: 1, AuthorsCount: 1, FilesTouchedCount: 3,
		TouchesGovernance: true, EpistemicClass: "governed_checkpoint_with_specs", Headline: "Expand domain adapters (#7)",
		GenesisSubject: "Initialize Decapod governance", ContainsAnchor: true,
		TopComponents: []manifold.WorkspaceTopComponent{
			{ComponentID: "fixture/demo::codebase_component::src/adapter", FilesTouched: 1},
			{ComponentID: "fixture/demo::codebase_component::src/core", FilesTouched: 1},
		},
		ComponentIDs:          []string{"fixture/demo::codebase_component::src/adapter", "fixture/demo::codebase_component::src/core"},
		SourceClockSpan:       "2026-10-01 .. 2026-11-01",
		GovernanceClockLatest: fixtureWorkspaceStr("2026-11-01T00:00:00Z"),
	}
}

func fixtureWorkspaceEpochs() manifold.WorkspaceEpochIndexResponse {
	h := fixtureCodebaseHistory()
	anchor := h.Anchor
	pre := anchor.PreDecapodCommitCount
	return manifold.WorkspaceEpochIndexResponse{
		SchemaVersion:             manifold.WorkspaceEpochsSchemaVersion,
		ReadOnly:                  true,
		RepoKey:                   "repo",
		Repository:                "fixture/demo",
		HeadSHA:                   fixtureWorkspaceHeadSHA,
		HeadShort:                 fixtureWorkspaceHeadSHA[:8],
		Anchor:                    &anchor,
		AnchorSHA:                 fixtureWorkspaceStr(fixtureWorkspaceAnchorSHA),
		AnchorIncluded:            true,
		TotalGovernedCommitsExact: 2,
		TotalIndexedCommits:       2,
		CoverageRatio:             1,
		EpochCount:                1,
		Epochs:                    []manifold.WorkspaceEpoch{fixtureWorkspaceEpoch()},
		Contributions:             fixtureWorkspaceContributions("contrib"),
		FileDetails: map[string]manifold.WorkspaceFileDetail{
			fixtureWorkspaceFile: manifold.ExtractWorkspaceSymbols(fixtureWorkspaceSourceTxt, 18),
		},
		Coverage: manifold.WorkspaceEpochCoverage{
			SampledCommits:                     2,
			ContributionUnits:                  2,
			IndexedEpochCommits:                2,
			EpochCount:                         1,
			FullHistoryProgressivelyAccessible: true,
			TotalGovernedCommits:               2,
			PreDecapodCommitCount:              &pre,
			Disclosure:                         "Deterministic fixture history; no repository was read.",
		},
	}
}

func fixtureWorkspaceEpochDetail(epochID string) (manifold.WorkspaceEpochDetailResponse, bool) {
	if epochID != fixtureWorkspaceEpochID {
		return manifold.WorkspaceEpochDetailResponse{}, false
	}
	e := fixtureWorkspaceEpoch()
	core := "fixture/demo::codebase_component::src/core"
	adapter := "fixture/demo::codebase_component::src/adapter"
	return manifold.WorkspaceEpochDetailResponse{
		SchemaVersion: manifold.WorkspaceEpochDetailSchemaVersion, ReadOnly: true, RepoKey: "repo",
		EpochID: e.EpochID, Index: e.Index, Label: e.Label, FromSHA: e.FromSHA, FromShort: e.FromShort, ToSHA: e.ToSHA, ToShort: e.ToShort,
		DateStart: e.DateStart, DateEnd: e.DateEnd, TotalCommitsInEpoch: 2, ResolvedCommitsCount: 2,
		Contributions: fixtureWorkspaceContributions("ep01"),
		ArchitectureTransformation: manifold.WorkspaceEpochArchitecture{
			SchemaVersion: manifold.WorkspaceEpochArchSchemaVersion, RepoKey: "repo", EpochID: e.EpochID,
			RevisionSHA: e.ToSHA, RevisionShort: e.ToShort, CoverageMode: "full_dag_ancestry",
			FirstParentCommitsInEpoch: 2, FullDAGCommitsInEpoch: 2, TreeFilesAtEpoch: 3, TreeBytesAtEpoch: 2048,
			RemovedOrUnmappedSample: []string{},
			Summary:                 manifold.WorkspaceArchSummary{BornInEpoch: 2, TotalHeadComponents: 2},
			ComponentStates: map[string]manifold.WorkspaceComponentState{
				"src/core": {CanonicalID: core, ComponentID: "src/core", Status: "born_in_epoch", FilesAtEpoch: 1, BytesAtEpoch: 1024, FilesAtHead: 1, BytesAtHead: 1024,
					FilesDeltaFromPrev: 1, BytesDeltaFromPrev: 1024, ScaleRatioVsHead: 1, ResolvedUnitsTouching: 1, UnlinkedTouching: 1, AttributionClass: "unlinked_observed"},
				"src/adapter": {CanonicalID: adapter, ComponentID: "src/adapter", Status: "born_in_epoch", FilesAtEpoch: 1, BytesAtEpoch: 1024, FilesAtHead: 1, BytesAtHead: 1024,
					FilesDeltaFromPrev: 1, BytesDeltaFromPrev: 1024, ScaleRatioVsHead: 1, ResolvedUnitsTouching: 1, CheckpointsTouching: 1, AttributionClass: "governed_checkpoint_with_specs"},
			},
			EpistemicDisclosure: "Deterministic fixture architecture snapshot; no repository was read.",
		},
		CoverageDisclosure: "Deterministic fixture epoch; all 2 commits resolved.",
	}, true
}

func fixtureWorkspaceSource(filePath string, line int) (manifold.WorkspaceSourceResponse, bool) {
	if filePath != fixtureWorkspaceFile {
		return manifold.WorkspaceSourceResponse{}, false
	}
	lines := strings.Split(fixtureWorkspaceSourceTxt, "\n")
	return manifold.WorkspaceSourceResponse{
		SchemaVersion: manifold.WorkspaceSourceSchemaVersion, Repository: "fixture/demo", Revision: fixtureWorkspaceHeadSHA,
		Path: filePath, TotalLines: len(lines), StartLine: 1, FocusLine: line, Content: fixtureWorkspaceSourceTxt,
	}, true
}

func fixtureWorkspaceDiff(sha string) (manifold.WorkspaceDiffResponse, bool) {
	if !strings.HasPrefix(fixtureWorkspaceHeadSHA, sha) && !strings.HasPrefix(fixtureWorkspaceAnchorSHA, sha) {
		return manifold.WorkspaceDiffResponse{}, false
	}
	diff := "commit " + sha + "\nAuthor: fixture\n\n    Fixture commit\n\n src/core/engine.go | 1 +\n 1 file changed, 1 insertion(+)\n"
	return manifold.WorkspaceDiffResponse{
		SchemaVersion: manifold.WorkspaceDiffSchemaVersion, Repository: "fixture/demo", SHA: sha,
		TotalLines: len(strings.Split(diff, "\n")), Diff: diff,
	}, true
}

func fixtureWorkspaceSymbols(filePath string) (manifold.WorkspaceSymbolsResponse, bool) {
	if filePath != fixtureWorkspaceFile {
		return manifold.WorkspaceSymbolsResponse{}, false
	}
	d := manifold.ExtractWorkspaceSymbols(fixtureWorkspaceSourceTxt, 32)
	return manifold.WorkspaceSymbolsResponse{
		SchemaVersion: manifold.WorkspaceSymbolsSchemaVersion, Repository: "fixture/demo", Revision: fixtureWorkspaceHeadSHA,
		Path: filePath, LOC: d.LOC, Symbols: d.Symbols,
	}, true
}

func serveCodebaseGitRefs(w http.ResponseWriter, r *http.Request, provider SnapshotProvider) {
	if !workspaceRequireGET(w, r) {
		return
	}
	attachSourceCorrelationHeader(w, r)
	repoID := strings.TrimSpace(r.URL.Query().Get("repo"))
	repoRoot, isFixture, status, errCode, errMsg := resolveCodebaseRepoRoot(r, provider)
	if status != http.StatusOK {
		writeSourceReadError(w, r, status, errCode, errMsg, "git_refs", repoID, "", "", false)
		return
	}
	if isFixture {
		writeJSON(w, http.StatusOK, manifold.WorkspaceGitRefsResponse{
			SchemaVersion: manifold.WorkspaceGitRefsSchemaVersion,
			ReadOnly:      true,
			Repository:    "fixture/demo",
			DefaultBranch: "main",
			HeadSHA:       fixtureWorkspaceHeadSHA,
			HeadShortSHA:  fixtureWorkspaceHeadSHA[:8],
			Branches: []manifold.WorkspaceGitRefItem{
				{Name: "main", SHA: fixtureWorkspaceHeadSHA, ShortSHA: fixtureWorkspaceHeadSHA[:8], IsDefault: true},
			},
			Tags: []manifold.WorkspaceGitRefItem{},
		})
		return
	}
	resp, err := manifold.ReadWorkspaceGitRefs(r.Context(), repoRoot)
	if err != nil {
		workspaceInspectErrorDiagnostic(w, r, err, "git_refs", repoID, "", "", "workspace_git_refs_error", "Unable to read Git refs.")
		return
	}
	writeJSON(w, http.StatusOK, resp)
}

func serveCodebaseGitCommits(w http.ResponseWriter, r *http.Request, provider SnapshotProvider) {
	if !workspaceRequireGET(w, r) {
		return
	}
	attachSourceCorrelationHeader(w, r)
	q := r.URL.Query()
	repoID := strings.TrimSpace(q.Get("repo"))
	ref := strings.TrimSpace(q.Get("ref"))
	repoRoot, isFixture, status, errCode, errMsg := resolveCodebaseRepoRoot(r, provider)
	if status != http.StatusOK {
		writeSourceReadError(w, r, status, errCode, errMsg, "git_commits", repoID, ref, "", false)
		return
	}
	page, _ := strconv.Atoi(strings.TrimSpace(q.Get("page")))
	perPage, _ := strconv.Atoi(strings.TrimSpace(q.Get("per_page")))
	if isFixture {
		writeJSON(w, http.StatusOK, manifold.WorkspaceGitCommitsResponse{
			SchemaVersion: manifold.WorkspaceGitCommitsSchemaVersion,
			ReadOnly:      true,
			Repository:    "fixture/demo",
			Ref:           "main",
			ResolvedSHA:   fixtureWorkspaceHeadSHA,
			Page:          1,
			PerPage:       25,
			Commits: []manifold.WorkspaceGitCommitSummary{
				{SHA: fixtureWorkspaceHeadSHA, ShortSHA: fixtureWorkspaceHeadSHA[:8], Parents: []string{fixtureWorkspaceAnchorSHA}, Author: "fixture", Timestamp: "2026-11-01T00:00:00Z", Subject: "Expand domain adapters"},
				{SHA: fixtureWorkspaceAnchorSHA, ShortSHA: fixtureWorkspaceAnchorSHA[:8], Parents: []string{}, Author: "fixture", Timestamp: "2026-10-01T00:00:00Z", Subject: "Initialize Decapod governance"},
			},
		})
		return
	}
	resp, err := manifold.ReadWorkspaceGitCommits(r.Context(), repoRoot, ref, page, perPage)
	if err != nil {
		workspaceInspectErrorDiagnostic(w, r, err, "git_commits", repoID, ref, "", "workspace_git_commits_error", "Unable to read Git commits.")
		return
	}
	writeJSON(w, http.StatusOK, resp)
}

func serveCodebaseGitCommit(w http.ResponseWriter, r *http.Request, provider SnapshotProvider) {
	if !workspaceRequireGET(w, r) {
		return
	}
	attachSourceCorrelationHeader(w, r)
	q := r.URL.Query()
	repoID := strings.TrimSpace(q.Get("repo"))
	ref := strings.TrimSpace(q.Get("ref"))
	repoRoot, isFixture, status, errCode, errMsg := resolveCodebaseRepoRoot(r, provider)
	if status != http.StatusOK {
		writeSourceReadError(w, r, status, errCode, errMsg, "git_commit", repoID, ref, "", false)
		return
	}
	if isFixture {
		if ref != "" && !strings.HasPrefix(fixtureWorkspaceHeadSHA, ref) && ref != "main" && ref != "HEAD" {
			writeSourceReadError(w, r, http.StatusNotFound, "not_found", "Requested revision was not found.", "git_commit", repoID, ref, "", false)
			return
		}
		writeJSON(w, http.StatusOK, manifold.WorkspaceGitCommitDetailResponse{
			SchemaVersion: manifold.WorkspaceGitCommitSchemaVersion,
			ReadOnly:      true,
			Repository:    "fixture/demo",
			SHA:           fixtureWorkspaceHeadSHA,
			ShortSHA:      fixtureWorkspaceHeadSHA[:8],
			Parents:       []string{fixtureWorkspaceAnchorSHA},
			Author:        "fixture",
			Timestamp:     "2026-11-01T00:00:00Z",
			Subject:       "Expand domain adapters",
			Files:         []manifold.WorkspaceGitCommitFile{{Path: fixtureWorkspaceFile, Status: "M"}},
		})
		return
	}
	resp, err := manifold.ReadWorkspaceGitCommit(r.Context(), repoRoot, ref)
	if err != nil {
		workspaceInspectErrorDiagnostic(w, r, err, "git_commit", repoID, ref, "", "workspace_git_commit_error", "Unable to resolve requested revision.")
		return
	}
	writeJSON(w, http.StatusOK, resp)
}

func serveCodebaseGitTree(w http.ResponseWriter, r *http.Request, provider SnapshotProvider) {
	if !workspaceRequireGET(w, r) {
		return
	}
	attachSourceCorrelationHeader(w, r)
	q := r.URL.Query()
	repoID := strings.TrimSpace(q.Get("repo"))
	rev := strings.TrimSpace(q.Get("rev"))
	treePath := strings.TrimSpace(q.Get("path"))
	repoRoot, isFixture, status, errCode, errMsg := resolveCodebaseRepoRoot(r, provider)
	if status != http.StatusOK {
		writeSourceReadError(w, r, status, errCode, errMsg, "source_tree", repoID, rev, treePath, false)
		return
	}
	if isFixture {
		writeJSON(w, http.StatusOK, manifold.WorkspaceGitTreeResponse{
			SchemaVersion: manifold.WorkspaceGitTreeSchemaVersion,
			ReadOnly:      true,
			Repository:    "fixture/demo",
			SHA:           fixtureWorkspaceHeadSHA,
			Path:          treePath,
			Entries:       []manifold.WorkspaceGitTreeEntry{{Name: "engine.go", Path: fixtureWorkspaceFile, Type: "blob", Size: int64(len(fixtureWorkspaceSourceTxt))}},
		})
		return
	}
	resp, err := manifold.ReadWorkspaceGitTree(r.Context(), repoRoot, rev, treePath)
	if err != nil {
		workspaceInspectErrorDiagnostic(w, r, err, "source_tree", repoID, rev, treePath, "workspace_git_tree_error", "Unable to read Git tree.")
		return
	}
	writeJSON(w, http.StatusOK, resp)
}

func serveCodebaseTrackedContext(w http.ResponseWriter, r *http.Request, provider SnapshotProvider) {
	if !workspaceRequireGET(w, r) {
		return
	}
	attachSourceCorrelationHeader(w, r)
	q := r.URL.Query()
	repoID := strings.TrimSpace(q.Get("repo"))
	rev := strings.TrimSpace(q.Get("rev"))
	parentSha := strings.TrimSpace(q.Get("parent"))
	repoRoot, isFixture, status, errCode, errMsg := resolveCodebaseRepoRoot(r, provider)
	if status != http.StatusOK {
		writeSourceReadError(w, r, status, errCode, errMsg, "tracked_context", repoID, rev, "", false)
		return
	}
	if isFixture {
		writeJSON(w, http.StatusOK, manifold.TrackedDecapodContextResponse{
			SchemaVersion:                 manifold.TrackedDecapodContextSchemaVersion,
			ReadOnly:                      true,
			SourceBasis:                   "tracked_git_tree",
			UntrackedDBExcluded:           true,
			AuthoritativeForAuthorization: false,
			Repository:                    "fixture/demo",
			SHA:                           fixtureWorkspaceHeadSHA,
			ShortSHA:                      fixtureWorkspaceHeadSHA[:8],
			ParentSHA:                     fixtureWorkspaceAnchorSHA,
			Parents:                       []string{fixtureWorkspaceAnchorSHA},
			Comparison:                    "first_parent",
			HistoryCompleteness:           "complete",
			HasTrackedContext:             true,
			TrackedFilesCount:             2,
			Disclosure:                    "Fixture tracked .decapod context; untracked databases excluded.",
			Plan:                          manifold.TrackedContextPlanSummary{Present: true, Title: "Fixture governance plan", State: "approved", Intent: "Expand domain adapters", Changed: true},
			Claims:                        []manifold.TrackedContextClaimDelta{{ID: "clm_fixture", Summary: "Adapter boundary verified", Status: "verified", Change: "added"}},
			Checkpoints:                   []manifold.TrackedContextCheckpointDelta{{ID: "cp_fixture", Summary: "Fixture checkpoint", Change: "added"}},
			ChangedFiles:                  []manifold.TrackedContextChange{{Path: ".decapod/governance.json", Status: "M", Category: "governance"}},
			TrackedFiles:                  []string{".decapod/config.toml", ".decapod/governance.json"},
			ResolvedPaths:                 []manifold.TrackedContextResolvedPath{{Path: fixtureWorkspaceFile, Role: "modified", ExistsAtRev: true, ComponentID: "src/core"}},
			Diagnostics:                   []manifold.TrackedContextDiagnostic{},
		})
		return
	}
	resp, err := manifold.ReadTrackedDecapodContext(r.Context(), repoRoot, rev, parentSha)
	if err != nil {
		workspaceInspectErrorDiagnostic(w, r, err, "tracked_context", repoID, rev, "", "workspace_tracked_context_error", "Unable to read tracked Decapod context at the selected revision.")
		return
	}
	writeJSON(w, http.StatusOK, resp)
}
