package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"

	"github.com/DecapodLabs/darkmatter/internal/cloudaccount"
	"github.com/DecapodLabs/darkmatter/internal/manifold"
	"github.com/DecapodLabs/darkmatter/internal/scene"
	"github.com/DecapodLabs/darkmatter/internal/server"
	"github.com/DecapodLabs/darkmatter/internal/snapshot"
	"github.com/DecapodLabs/darkmatter/internal/sqliteadapter"
)

const (
	LocalQuerySchemaVersion = "darkmatter.local_query.v1"

	queryExitOK              = 0
	queryExitError           = 1
	queryExitInvalidInput    = 2
	queryExitAmbiguousRev    = 3
	queryExitNotFound        = 4
	queryExitUnauthenticated = 5

	queryDefaultLimit = 50
	queryMaxLimit     = 200
)

type LocalQuerySession struct {
	Required        bool   `json:"required"`
	Authenticated   bool   `json:"authenticated"`
	GitHubLogin     string `json:"github_login,omitempty"`
	NetworkRequests int    `json:"network_requests"`
}

type LocalQueryRevision struct {
	SHA           string `json:"sha"`
	ShortSHA      string `json:"short_sha"`
	TreeSHA       string `json:"tree_sha,omitempty"`
	ParentSHA     string `json:"parent_sha,omitempty"`
	DefaultBranch string `json:"default_branch,omitempty"`
	IsHead        bool   `json:"is_head"`
}

type LocalQueryEvidence struct {
	Status                string `json:"status"` // missing | incomplete | complete
	LocalStoreState       string `json:"local_store_state"`
	GovernanceRecords     bool   `json:"governance_records"`
	TasksTotal            int    `json:"tasks_total"`
	TasksVerifiedDone     int    `json:"tasks_verified_done"`
	TasksClaimedDone      int    `json:"tasks_claimed_done"`
	ProofsTotal           int    `json:"proofs_total"`
	ProofsCurrentVerified int    `json:"proofs_current_verified"`
	ProofsStale           int    `json:"proofs_stale"`
	ProofsFailed          int    `json:"proofs_failed"`
	Disclosure            string `json:"disclosure"`
}

type LocalQueryBounds struct {
	Limit               int  `json:"limit"`
	ComponentsTotal     int  `json:"components_total"`
	ComponentsReturned  int  `json:"components_returned"`
	ComponentsTruncated bool `json:"components_truncated"`
	EdgesTotal          int  `json:"edges_total"`
	EdgesReturned       int  `json:"edges_returned"`
	EdgesTruncated      bool `json:"edges_truncated"`
	TasksTotal          int  `json:"tasks_total"`
	TasksReturned       int  `json:"tasks_returned"`
	TasksTruncated      bool `json:"tasks_truncated"`
	ProofsTotal         int  `json:"proofs_total"`
	ProofsReturned      int  `json:"proofs_returned"`
	ProofsTruncated     bool `json:"proofs_truncated"`
}

type LocalQueryComponent struct {
	ID          string `json:"id"`
	CanonicalID string `json:"canonical_id,omitempty"`
	Path        string `json:"path,omitempty"`
	Language    string `json:"language,omitempty"`
	FileCount   int    `json:"file_count"`
	SourceBytes int64  `json:"source_bytes"`
}

type LocalQueryEdge struct {
	From     string `json:"from"`
	To       string `json:"to"`
	EdgeKind string `json:"edge_kind"`
	Weight   int    `json:"weight"`
}

type LocalQueryTask struct {
	ID                string `json:"id"`
	Title             string `json:"title"`
	Status            string `json:"status"`
	VerificationState string `json:"verification_state,omitempty"`
}

type LocalQueryProof struct {
	ID           string `json:"id"`
	Kind         string `json:"kind"`
	Status       string `json:"status"`
	CandidateSHA string `json:"candidate_sha,omitempty"`
	TargetRef    string `json:"target_ref,omitempty"`
}

type LocalQueryResult struct {
	SchemaVersion string                `json:"schema_version"`
	ReadOnly      bool                  `json:"read_only"`
	SourceMode    string                `json:"source_mode"` // local_git | local_sqlite | fixture
	Fixture       bool                  `json:"fixture"`
	Repository    string                `json:"repository"`
	View          string                `json:"view"`
	Component     string                `json:"component,omitempty"`
	Revision      LocalQueryRevision    `json:"revision"`
	Session       LocalQuerySession     `json:"session"`
	Evidence      LocalQueryEvidence    `json:"evidence"`
	Bounds        LocalQueryBounds      `json:"bounds"`
	Components    []LocalQueryComponent      `json:"components,omitempty"`
	Dependencies  []LocalQueryEdge           `json:"dependencies,omitempty"`
	Tasks         []LocalQueryTask           `json:"tasks,omitempty"`
	Proofs        []LocalQueryProof          `json:"proofs,omitempty"`
	Briefing      *scene.ReturnToWorkBriefing `json:"briefing,omitempty"`
}

func runQuerySubcommand(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("darkmatter query", flag.ContinueOnError)
	fs.SetOutput(stderr)
	repoPath := fs.String("repo", "", "local Git repository path to inspect strictly read-only")
	useFixture := fs.Bool("fixture", false, "query the built-in synthetic demonstration fixture (watermarked FIXTURE)")
	rev := fs.String("rev", "", "explicit Git revision (defaults to accepted default-branch HEAD)")
	view := fs.String("view", "all", "observation view: summary | components | dependencies | governance | proofs | briefing | all")
	componentFilter := fs.String("component", "", "optional exact component ID filter")
	limit := fs.Int("limit", queryDefaultLimit, "maximum items per collection (1..200)")
	sinceSeqRaw := fs.String("since-seq", "", "optional pinned briefing cursor sequence number")
	sinceRev := fs.String("since-revision", "", "optional pinned briefing cursor prior revision")
	baselineRef := fs.String("baseline-ref", "", "optional pinned briefing cursor baseline ref")
	windowID := fs.String("window-id", "", "optional pinned briefing cursor unattended window ID")
	requireSession := fs.Bool("require-session", false, "require an authenticated local GitHub sign-in session (fails closed with exit 5 without exposing project data)")
	sessionFile := fs.String("session-file", strings.TrimSpace(os.Getenv("DARKMATTER_CLOUD_SESSION_FILE")), "optional override path for the local GitHub sign-in session file")

	if err := fs.Parse(args); err != nil {
		return queryExitInvalidInput
	}
	if fs.NArg() > 0 {
		fmt.Fprintf(stderr, "darkmatter query: unexpected positional argument(s): %s\n", strings.Join(fs.Args(), " "))
		return queryExitInvalidInput
	}

	viewNorm := strings.ToLower(strings.TrimSpace(*view))
	switch viewNorm {
	case "summary", "components", "dependencies", "governance", "proofs", "briefing", "all":
	default:
		fmt.Fprintf(stderr, "darkmatter query: unsupported --view %q (use summary|components|dependencies|governance|proofs|briefing|all)\n", *view)
		return queryExitInvalidInput
	}

	var sinceSeq *uint64
	if s := strings.TrimSpace(*sinceSeqRaw); s != "" {
		v, err := strconv.ParseUint(s, 10, 64)
		if err != nil {
			fmt.Fprintf(stderr, "darkmatter query: invalid --since-seq %q (expected non-negative integer)\n", s)
			return queryExitInvalidInput
		}
		sinceSeq = &v
	}
	briefingCursor := scene.BriefingCursor{
		SinceSeq:                sinceSeq,
		SinceRevision:           strings.TrimSpace(*sinceRev),
		BaselineRef:             strings.TrimSpace(*baselineRef),
		WindowID:                strings.TrimSpace(*windowID),
		IsObservationCursorOnly: true,
		GrantsAuthority:         false,
	}

	if *limit < 1 || *limit > queryMaxLimit {
		fmt.Fprintf(stderr, "darkmatter query: --limit must be between 1 and %d (got %d)\n", queryMaxLimit, *limit)
		return queryExitInvalidInput
	}

	repo := strings.TrimSpace(*repoPath)
	if (*useFixture && repo != "") || (!*useFixture && repo == "") {
		fmt.Fprintln(stderr, "darkmatter query: specify exactly one of --repo <path> or --fixture")
		return queryExitInvalidInput
	}

	// Enforce session gate BEFORE inspecting any local repository files or emitting any project metadata.
	sessionInfo := LocalQuerySession{
		Required:        *requireSession,
		Authenticated:   false,
		NetworkRequests: 0,
	}
	if *requireSession || strings.TrimSpace(*sessionFile) != "" {
		mgr := cloudaccount.New(cloudaccount.Config{
			SessionPath:           strings.TrimSpace(*sessionFile),
			DisableBackgroundSync: true,
		})
		st := mgr.Status(context.Background())
		if st.SignedIn && st.Profile != nil {
			sessionInfo.Authenticated = true
			sessionInfo.GitHubLogin = st.Profile.GitHubLogin
		}
		if *requireSession && !sessionInfo.Authenticated {
			fmt.Fprintln(stderr, "darkmatter query: authentication required (no active local GitHub sign-in session); no project data exposed")
			return queryExitUnauthenticated
		}
	}

	ctx := context.Background()
	if *useFixture {
		return runFixtureQuery(ctx, viewNorm, strings.TrimSpace(*componentFilter), *limit, briefingCursor, sessionInfo, stdout, stderr)
	}

	return runLocalRepoQuery(ctx, repo, strings.TrimSpace(*rev), viewNorm, strings.TrimSpace(*componentFilter), *limit, briefingCursor, sessionInfo, stdout, stderr)
}

func runFixtureQuery(
	ctx context.Context,
	view string,
	componentFilter string,
	limit int,
	cursor scene.BriefingCursor,
	sessionInfo LocalQuerySession,
	stdout, stderr io.Writer,
) int {
	snap, err := (&server.FixtureProvider{}).ReadSnapshot(ctx)
	if err != nil {
		fmt.Fprintf(stderr, "darkmatter query: read fixture error: %v\n", err)
		return queryExitError
	}

	res := LocalQueryResult{
		SchemaVersion: LocalQuerySchemaVersion,
		ReadOnly:      true,
		SourceMode:    "fixture",
		Fixture:       true,
		Repository:    snap.Source.Repository,
		View:          view,
		Component:     componentFilter,
		Revision: LocalQueryRevision{
			SHA:           firstNonEmpty(snap.Source.HeadCommit, snap.Source.HeadSHA),
			ShortSHA:      snap.Source.HeadSHA,
			TreeSHA:       snap.Source.HeadTreeSHA,
			DefaultBranch: snap.Source.Branch,
			IsHead:        true,
		},
		Session:  sessionInfo,
		Evidence: classifyQueryEvidence(snap, true, false),
		Bounds:   LocalQueryBounds{Limit: limit},
	}

	populateSnapshotCollections(&res, snap, view, limit)
	if view == "briefing" {
		b := scene.FixtureReturnToWorkBriefing(scene.FixtureScene(), snap, cursor)
		res.Briefing = &b
	}
	fmt.Fprintln(stderr, "darkmatter query: notice: querying built-in OFFLINE FIXTURE (demonstration data; not live repository truth)")
	return writeQueryJSON(res, stdout, stderr)
}

func runLocalRepoQuery(
	ctx context.Context,
	repoRoot string,
	rev string,
	view string,
	componentFilter string,
	limit int,
	cursor scene.BriefingCursor,
	sessionInfo LocalQuerySession,
	stdout, stderr io.Writer,
) int {
	absRoot, err := filepath.Abs(repoRoot)
	if err != nil {
		fmt.Fprintf(stderr, "darkmatter query: invalid --repo path: %v\n", err)
		return queryExitInvalidInput
	}
	info, err := os.Stat(absRoot)
	if err != nil || !info.IsDir() {
		fmt.Fprintf(stderr, "darkmatter query: --repo is not a readable directory: %s\n", absRoot)
		return queryExitInvalidInput
	}
	if rev != "" && !manifold.ValidateRevParam(rev) {
		fmt.Fprintf(stderr, "darkmatter query: invalid --rev %q (expected HEAD or 7-40 lowercase hex SHA)\n", rev)
		return queryExitInvalidInput
	}

	mesh, err := manifold.BuildCodebaseMesh(ctx, manifold.CodebaseMeshOptions{
		RepoRoot: absRoot,
		Rev:      rev,
	})
	if err != nil {
		switch {
		case errors.Is(err, manifold.ErrWorkspaceAmbiguousRevision):
			fmt.Fprintf(stderr, "darkmatter query: ambiguous --rev %q: %v\n", rev, err)
			return queryExitAmbiguousRev
		case errors.Is(err, manifold.ErrWorkspaceNotFound):
			fmt.Fprintf(stderr, "darkmatter query: revision %q not found: %v\n", rev, err)
			return queryExitNotFound
		default:
			if rev != "" && strings.Contains(strings.ToLower(err.Error()), "ambiguous") {
				fmt.Fprintf(stderr, "darkmatter query: ambiguous --rev %q: %v\n", rev, err)
				return queryExitAmbiguousRev
			}
			if rev != "" && (strings.Contains(strings.ToLower(err.Error()), "unavailable") || strings.Contains(strings.ToLower(err.Error()), "not found") || strings.Contains(strings.ToLower(err.Error()), "not a commit")) {
				fmt.Fprintf(stderr, "darkmatter query: revision %q not found: %v\n", rev, err)
				return queryExitNotFound
			}
			fmt.Fprintf(stderr, "darkmatter query: failed to observe local repository: %v\n", err)
			return queryExitError
		}
	}

	// Read local governance snapshot strictly read-only if available; never creates .decapod/ or writes to disk.
	reader := sqliteadapter.New(absRoot)
	snap, snapErr := reader.ReadSnapshot(ctx)
	hasStore := snapErr == nil && snap.Source.Mode == "local_sqlite" && snap.Source.LocalState == snapshot.LocalSourceReady

	sourceMode := "local_git"
	if hasStore {
		sourceMode = "local_sqlite"
	}

	// Filter components if --component was requested.
	allComps := make([]LocalQueryComponent, 0, len(mesh.Components))
	for _, c := range mesh.Components {
		if componentFilter != "" && c.ID != componentFilter && c.CanonicalID != componentFilter {
			continue
		}
		allComps = append(allComps, LocalQueryComponent{
			ID:          c.ID,
			CanonicalID: c.CanonicalID,
			Path:        c.Path,
			Language:    c.Language,
			FileCount:   c.FileCount,
			SourceBytes: c.SourceBytes,
		})
	}
	sort.Slice(allComps, func(i, j int) bool { return allComps[i].ID < allComps[j].ID })
	if componentFilter != "" && len(allComps) == 0 {
		fmt.Fprintf(stderr, "darkmatter query: component %q not found at revision %s\n", componentFilter, mesh.Revision.SHA)
		return queryExitNotFound
	}

	allEdges := make([]LocalQueryEdge, 0, len(mesh.Edges))
	for _, e := range mesh.Edges {
		if componentFilter != "" && e.From != componentFilter && e.To != componentFilter {
			continue
		}
		allEdges = append(allEdges, LocalQueryEdge{
			From:     e.From,
			To:       e.To,
			EdgeKind: e.EdgeKind,
			Weight:   e.Weight,
		})
	}
	sort.Slice(allEdges, func(i, j int) bool {
		if allEdges[i].From != allEdges[j].From {
			return allEdges[i].From < allEdges[j].From
		}
		if allEdges[i].To != allEdges[j].To {
			return allEdges[i].To < allEdges[j].To
		}
		return allEdges[i].EdgeKind < allEdges[j].EdgeKind
	})

	isHistorical := !mesh.Revision.IsHead
	evidence := classifyQueryEvidence(snap, hasStore, isHistorical)
	if !hasStore {
		fmt.Fprintf(stderr, "darkmatter query: notice: %s\n", evidence.Disclosure)
	}

	res := LocalQueryResult{
		SchemaVersion: LocalQuerySchemaVersion,
		ReadOnly:      true,
		SourceMode:    sourceMode,
		Fixture:       false,
		Repository:    mesh.Repository,
		View:          view,
		Component:     componentFilter,
		Revision: LocalQueryRevision{
			SHA:           mesh.Revision.SHA,
			ShortSHA:      mesh.Revision.ShortSHA,
			TreeSHA:       mesh.Revision.TreeSHA,
			ParentSHA:     mesh.Revision.ParentSHA,
			DefaultBranch: mesh.DefaultBranch,
			IsHead:        mesh.Revision.IsHead,
		},
		Session:  sessionInfo,
		Evidence: evidence,
		Bounds: LocalQueryBounds{
			Limit:           limit,
			ComponentsTotal: len(allComps),
			EdgesTotal:      len(allEdges),
		},
	}

	if view == "all" || view == "components" {
		if len(allComps) > limit {
			res.Components = allComps[:limit]
			res.Bounds.ComponentsTruncated = true
		} else {
			res.Components = allComps
		}
		res.Bounds.ComponentsReturned = len(res.Components)
	}
	if view == "all" || view == "dependencies" {
		if len(allEdges) > limit {
			res.Dependencies = allEdges[:limit]
			res.Bounds.EdgesTruncated = true
		} else {
			res.Dependencies = allEdges
		}
		res.Bounds.EdgesReturned = len(res.Dependencies)
	}
	if hasStore {
		populateSnapshotCollections(&res, snap, view, limit)
	}
	if view == "briefing" {
		var scPtr *scene.Scene
		if sc, scErr := scene.NewAdapterV2(absRoot).ReadScene(ctx, scene.ReadOptions{Limit: limit}); scErr == nil || sc.SchemaVersion != "" {
			scPtr = &sc
		}
		var snapPtr *snapshot.Snapshot
		if hasStore {
			cp := snap
			snapPtr = &cp
		}
		b := scene.BuildReturnToWorkBriefing(scene.BriefingInput{
			RepoID:   mesh.Repository,
			Cursor:   cursor,
			Scene:    scPtr,
			Snapshot: snapPtr,
		})
		res.Briefing = &b
	}

	if res.Bounds.ComponentsTruncated || res.Bounds.EdgesTruncated || res.Bounds.TasksTruncated || res.Bounds.ProofsTruncated {
		fmt.Fprintf(stderr, "darkmatter query: notice: output bounded by --limit %d\n", limit)
	}
	return writeQueryJSON(res, stdout, stderr)
}

func populateSnapshotCollections(res *LocalQueryResult, snap snapshot.Snapshot, view string, limit int) {
	tasks := make([]LocalQueryTask, 0, len(snap.Tasks))
	for _, t := range snap.Tasks {
		tasks = append(tasks, LocalQueryTask{
			ID:                t.ID,
			Title:             t.Title,
			Status:            t.Status,
			VerificationState: t.VerificationState,
		})
	}
	sort.Slice(tasks, func(i, j int) bool { return tasks[i].ID < tasks[j].ID })
	res.Bounds.TasksTotal = len(tasks)
	if view == "all" || view == "governance" {
		if len(tasks) > limit {
			res.Tasks = tasks[:limit]
			res.Bounds.TasksTruncated = true
		} else {
			res.Tasks = tasks
		}
		res.Bounds.TasksReturned = len(res.Tasks)
	}

	proofs := make([]LocalQueryProof, 0, len(snap.Proofs))
	for _, p := range snap.Proofs {
		proofs = append(proofs, LocalQueryProof{
			ID:           p.ID,
			Kind:         p.Kind,
			Status:       p.Status,
			CandidateSHA: p.CandidateSHA,
			TargetRef:    p.TargetRef,
		})
	}
	sort.Slice(proofs, func(i, j int) bool { return proofs[i].ID < proofs[j].ID })
	res.Bounds.ProofsTotal = len(proofs)
	if view == "all" || view == "governance" || view == "proofs" {
		if len(proofs) > limit {
			res.Proofs = proofs[:limit]
			res.Bounds.ProofsTruncated = true
		} else {
			res.Proofs = proofs
		}
		res.Bounds.ProofsReturned = len(res.Proofs)
	}
}

func classifyQueryEvidence(snap snapshot.Snapshot, hasStore bool, isHistorical bool) LocalQueryEvidence {
	localState := string(snap.Source.LocalState)
	if localState == "" {
		if hasStore {
			localState = string(snapshot.LocalSourceReady)
		} else {
			localState = string(snapshot.LocalSourceWithoutStore)
		}
	}
	if !hasStore {
		return LocalQueryEvidence{
			Status:            "missing",
			LocalStoreState:   localState,
			GovernanceRecords: false,
			Disclosure:        "No local .decapod/data/decapod.db store found; returning read-only Git structural observations only.",
		}
	}

	sum := snap.Summary
	ev := LocalQueryEvidence{
		LocalStoreState:       localState,
		GovernanceRecords:     true,
		TasksTotal:            sum.TasksTotal,
		TasksVerifiedDone:     sum.TasksVerifiedDone,
		TasksClaimedDone:      sum.TasksClaimedDone,
		ProofsTotal:           sum.ProofCount,
		ProofsCurrentVerified: sum.ProofsCurrentVerifiedCount,
		ProofsStale:           sum.ProofsStaleCount,
		ProofsFailed:          sum.ProofsFailedCount,
	}

	switch {
	case isHistorical:
		ev.Status = "incomplete"
		ev.Disclosure = "Local governance records reflect current checkout state; historical revision verification cannot be inferred from HEAD records."
	case sum.ProofsCurrentVerifiedCount > 0 && sum.ProofsFailedCount == 0 && sum.ProofsStaleCount == 0 && sum.TasksClaimedDone == 0:
		ev.Status = "complete"
		ev.Disclosure = "Local governance records include current revision-matched passing proof."
	default:
		ev.Status = "incomplete"
		ev.Disclosure = "Local governance store present, but current revision-matched proof is incomplete, stale, failed, or absent."
	}
	return ev
}

func writeQueryJSON(res LocalQueryResult, stdout, stderr io.Writer) int {
	enc := json.NewEncoder(stdout)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	if err := enc.Encode(res); err != nil {
		fmt.Fprintf(stderr, "darkmatter query: encode json: %v\n", err)
		return queryExitError
	}
	return queryExitOK
}

func firstNonEmpty(values ...string) string {
	for _, v := range values {
		if strings.TrimSpace(v) != "" {
			return strings.TrimSpace(v)
		}
	}
	return ""
}
