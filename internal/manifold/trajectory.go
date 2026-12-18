package manifold

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"path"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
)

const (
	ComponentTrajectorySchemaVersion    = "darkmatter.component_trajectory.v1"
	ComponentTrajectoryExtractorVersion = "codebase.trajectory.v1"

	maxComponentTrajectoryCacheEntries = 64
	defaultTrajectoryMaxSlices         = 24
	maxTrajectorySlicesCap             = 64
	maxTrajectoryPatchBytes            = 256 * 1024
)

type ComponentTrajectoryOptions struct {
	RepoRoot      string
	ComponentID   string
	Neighborhood  int
	PinnedHeadSHA string
	MaxSlices     int
}

type TrajectorySliceMetrics struct {
	CommittedBytes    int64 `json:"committed_bytes"`
	FileCount         int   `json:"file_count"`
	SymbolCount       int   `json:"symbol_count"`
	InterfaceCount    int   `json:"interface_count"`
	IncomingEdgeCount int   `json:"incoming_edge_count"`
	OutgoingEdgeCount int   `json:"outgoing_edge_count"`
	DeltaBytes        int64 `json:"delta_bytes"`
	DeltaFiles        int   `json:"delta_files"`
	DeltaSymbols      int   `json:"delta_symbols"`
}

type TrajectoryChangedSymbol struct {
	Name          string `json:"name"`
	Kind          string `json:"kind"`
	Visibility    string `json:"visibility"`
	ChangeKind    string `json:"change_kind"`
	FilePath      string `json:"file_path"`
	Line          int    `json:"line"`
	Location      string `json:"location"`
	SignatureHint string `json:"signature_hint,omitempty"`
}

type TrajectoryDependentRef struct {
	ComponentID       string `json:"component_id"`
	FilePath          string `json:"file_path"`
	Relation          string `json:"relation"`
	Basis             string `json:"basis"`
	WitnessedInCommit bool   `json:"witnessed_in_commit"`
	EvidenceRef       string `json:"evidence_ref,omitempty"`
}

type TrajectoryCoEvolutionCommit struct {
	SliceIndex   int      `json:"slice_index"`
	CommitSHA    string   `json:"commit_sha"`
	ShortSHA     string   `json:"short_sha"`
	OrdinalIndex int      `json:"ordinal_index"`
	Relation     string   `json:"relation"`
	FilePaths    []string `json:"file_paths"`
	EvidenceRef  string   `json:"evidence_ref,omitempty"`
}

type TrajectoryCoEvolutionTrack struct {
	ComponentID     string                        `json:"component_id"`
	SampleFilePath  string                        `json:"sample_file_path,omitempty"`
	TrackKind       string                        `json:"track_kind"`
	CoChangeCount   int                           `json:"co_change_count"`
	StaticSightings int                           `json:"static_sightings"`
	Witnessed       bool                          `json:"witnessed"`
	Commits         []TrajectoryCoEvolutionCommit `json:"commits"`
}

type TrajectoryGovernanceBinding struct {
	Status            string   `json:"status"`
	ProofVerdict      string   `json:"proof_verdict"`
	ChangeID          string   `json:"change_id,omitempty"`
	CheckpointID      string   `json:"checkpoint_id,omitempty"`
	PassedChecks      int      `json:"passed_checks"`
	FailedChecks      int      `json:"failed_checks"`
	UnavailableChecks int      `json:"unavailable_checks"`
	OpenClaims        []string `json:"open_claims,omitempty"`
	Refs              []string `json:"refs"`
	Disclosure        string   `json:"disclosure"`
}

type ComponentTrajectorySlice struct {
	CommitSHA               string                      `json:"commit_sha"`
	ShortSHA                string                      `json:"short_sha"`
	TreeSHA                 string                      `json:"tree_sha"`
	ParentSHA               string                      `json:"parent_sha,omitempty"`
	CommitDate              string                      `json:"commit_date"`
	UnixTS                  int64                       `json:"unix_ts"`
	OrdinalIndex            int                         `json:"ordinal_index"`
	Author                  string                      `json:"author"`
	Subject                 string                      `json:"subject"`
	PRNumber                int                         `json:"pr_number,omitempty"`
	IsGenesis               bool                        `json:"is_genesis,omitempty"`
	IsHead                  bool                        `json:"is_head,omitempty"`
	ActivePaths             []string                    `json:"active_paths"`
	EventKind               string                      `json:"event_kind"`
	ContinuityFromPrev      string                      `json:"continuity_from_prev"`
	CorrespondenceNote      string                      `json:"correspondence_note,omitempty"`
	RenameSimilarityPercent *int                        `json:"rename_similarity_percent,omitempty"`
	SplitSourcePaths        []string                    `json:"split_source_paths,omitempty"`
	Metrics                 TrajectorySliceMetrics      `json:"metrics"`
	ChangedSymbols          []TrajectoryChangedSymbol   `json:"changed_symbols"`
	ObservedDependents      []TrajectoryDependentRef    `json:"observed_dependents"`
	PotentialDependents     []TrajectoryDependentRef    `json:"potential_dependents"`
	StaticEdgesAdded        []string                    `json:"static_edges_added,omitempty"`
	GovernanceBinding       TrajectoryGovernanceBinding `json:"governance_binding"`
}

type ComponentTrajectoryResponse struct {
	SchemaVersion        string                     `json:"schema_version"`
	ExtractorVersion     string                     `json:"extractor_version"`
	ReadOnly             bool                       `json:"read_only"`
	Repository           string                     `json:"repository"`
	RepoScope            string                     `json:"repo_scope"`
	DefaultBranch        string                     `json:"default_branch"`
	ComponentID          string                     `json:"component_id"`
	TargetKind           string                     `json:"target_kind"`
	ResolvedPaths        []string                   `json:"resolved_paths"`
	Anchor               DecapodAnchor              `json:"anchor"`
	PinnedHeadSHA        string                     `json:"pinned_head_sha"`
	TotalGovernedCommits int                        `json:"total_governed_commits"`
	Coverage             string                     `json:"coverage"`
	CoverageDisclosure   string                     `json:"coverage_disclosure"`
	ObservedEventCommits int                        `json:"observed_event_commits"`
	TotalMatchingCommits int                        `json:"total_matching_commits"`
	NeighborhoodDepth    int                        `json:"neighborhood_depth"`
	UnchangedSpanCommits  int                          `json:"unchanged_span_commits"`
	UnchangedBlobSHA      string                       `json:"unchanged_blob_sha,omitempty"`
	Slices                []ComponentTrajectorySlice   `json:"slices"`
	CoEvolutionTracks     []TrajectoryCoEvolutionTrack `json:"co_evolution_tracks"`
	UntouchedStaticTracks []TrajectoryCoEvolutionTrack `json:"untouched_static_tracks"`
	CacheHit              bool                         `json:"cache_hit"`
	ComputeMs             float64                      `json:"compute_ms"`
}

var (
	componentTrajectoryCacheMu  sync.RWMutex
	componentTrajectoryCache    = map[string]*ComponentTrajectoryResponse{}
	componentTrajectoryCacheOrd []string

	hunkHeaderRe = regexp.MustCompile(`^@@ -(\d+)(?:,(\d+))? \+(\d+)(?:,(\d+))? @@`)

	anySignedDeclRe = regexp.MustCompile(`(?m)^([+-])\s*(?:pub(?:\([^)]*\))?\s+)?(?:async\s+|unsafe\s+|const\s+)?(?:(?:fn|struct|enum|trait|type|mod)\s+([A-Za-z_][A-Za-z0-9_]{3,})|func\s+(?:\([^)]*\)\s+)?([A-Za-z_][A-Za-z0-9_]{3,})|(?:export\s+)?(?:function|class|interface)\s+([A-Za-z_][A-Za-z0-9_]{3,})|def\s+([A-Za-z_][A-Za-z0-9_]{3,}))`)
)

func resetComponentTrajectoryCache() {
	componentTrajectoryCacheMu.Lock()
	componentTrajectoryCache = map[string]*ComponentTrajectoryResponse{}
	componentTrajectoryCacheOrd = nil
	componentTrajectoryCacheMu.Unlock()
}

func getCachedTrajectory(key string) (*ComponentTrajectoryResponse, bool) {
	componentTrajectoryCacheMu.RLock()
	defer componentTrajectoryCacheMu.RUnlock()
	v, ok := componentTrajectoryCache[key]
	return v, ok
}

func putCachedTrajectory(key string, val *ComponentTrajectoryResponse) {
	componentTrajectoryCacheMu.Lock()
	defer componentTrajectoryCacheMu.Unlock()
	if _, exists := componentTrajectoryCache[key]; !exists {
		if len(componentTrajectoryCacheOrd) >= maxComponentTrajectoryCacheEntries {
			evict := componentTrajectoryCacheOrd[0]
			componentTrajectoryCacheOrd = componentTrajectoryCacheOrd[1:]
			delete(componentTrajectoryCache, evict)
		}
		componentTrajectoryCacheOrd = append(componentTrajectoryCacheOrd, key)
	}
	componentTrajectoryCache[key] = val
}

type commitPathStatus struct {
	Status     string
	OldPath    string
	NewPath    string
	Similarity int
}

type rawTrajectoryEvent struct {
	SHA        string
	Index      int
	Statuses   []commitPathStatus
	RenameFrom string
	RenameTo   string
	RenameSim  int
	Added      bool
	Deleted    bool
	ActivePath string
}

func BuildComponentTrajectory(ctx context.Context, opts ComponentTrajectoryOptions) (ComponentTrajectoryResponse, error) {
	t0 := time.Now()
	compID := strings.TrimSpace(opts.ComponentID)
	if compID == "" || !ValidateComponentParam(compID) {
		return ComponentTrajectoryResponse{}, fmt.Errorf("invalid component id")
	}
	neighborhood := opts.Neighborhood
	if neighborhood < 0 {
		neighborhood = 0
	}
	if neighborhood > 1 {
		neighborhood = 1
	}
	maxSlices := opts.MaxSlices
	if maxSlices <= 0 {
		maxSlices = defaultTrajectoryMaxSlices
	}
	if maxSlices > maxTrajectorySlicesCap {
		maxSlices = maxTrajectorySlicesCap
	}

	sp, err := loadCommitSpine(ctx, opts.RepoRoot, opts.PinnedHeadSHA)
	if err != nil {
		return ComponentTrajectoryResponse{}, err
	}
	cacheKey := fmt.Sprintf("%s|%s|%s|%d|%d|%s", sp.RepoName, sp.PinnedHeadSHA, compID, neighborhood, maxSlices, ComponentTrajectoryExtractorVersion)
	if hit, ok := getCachedTrajectory(cacheKey); ok {
		cp := *hit
		cp.CacheHit = true
		cp.ComputeMs = float64(time.Since(t0).Microseconds()) / 1000.0
		return cp, nil
	}

	gr := newGitRunner(opts.RepoRoot)
	headEntries, err := gr.listTreeAtCommit(ctx, sp.PinnedHeadSHA)
	if err != nil {
		return ComponentTrajectoryResponse{}, err
	}

	targetKind, resolvedPaths, singleFile := resolveTrajectoryTarget(compID, headEntries)
	if len(resolvedPaths) == 0 {

		targetKind = "removed"
		resolvedPaths = []string{compID}
		if strings.Contains(path.Base(compID), ".") {
			singleFile = compID
		} else {

			candRS := compID + ".rs"
			if probeOut, pErr := gr.run(ctx, "log", "--first-parent", "-n", "1", "--format=%H", sp.PinnedHeadSHA, "--", candRS); pErr == nil && strings.TrimSpace(string(probeOut)) != "" {
				singleFile = candRS
				resolvedPaths = []string{candRS}
			} else if probeOut, pErr := gr.run(ctx, "--literal-pathspecs", "log", "--first-parent", "-n", "1", "--format=%H", sp.PinnedHeadSHA, "--", compID); pErr == nil && strings.TrimSpace(string(probeOut)) != "" {
				if strings.Contains(path.Base(compID), ".") {
					singleFile = compID
				}
			}
		}
	}

	events, activePathBySHA, existedPreAnchor, err := walkTargetFirstParentHistory(ctx, gr, sp, compID, targetKind, resolvedPaths, singleFile)
	if err != nil {
		return ComponentTrajectoryResponse{}, err
	}

	anchorEntry := sp.AllCommits[0]
	headEntry := sp.AllCommits[len(sp.AllCommits)-1]
	hasAnchorEvent := false
	hasHeadEvent := false
	for _, ev := range events {
		if ev.Index == 0 {
			hasAnchorEvent = true
		}
		if ev.Index == len(sp.AllCommits)-1 {
			hasHeadEvent = true
		}
	}
	if !hasAnchorEvent {
		anchorPath := activePathBySHA[anchorEntry.SHA]
		if anchorPath != "" || existedPreAnchor || targetExistsAtCommit(ctx, gr, anchorEntry.SHA, compID, targetKind, resolvedPaths) {
			events = append([]rawTrajectoryEvent{{
				SHA:        anchorEntry.SHA,
				Index:      0,
				ActivePath: anchorPath,
			}}, events...)
			hasAnchorEvent = true
		}
	}

	wasRemoved := false
	if len(events) > 0 && events[len(events)-1].Deleted && targetKind == "removed" {
		wasRemoved = true
	}

	if !hasHeadEvent && !wasRemoved && len(events) > 0 && targetKind != "removed" {
		headActive := singleFile
		events = append(events, rawTrajectoryEvent{
			SHA:        headEntry.SHA,
			Index:      len(sp.AllCommits) - 1,
			ActivePath: headActive,
		})
	} else if len(events) == 0 && len(resolvedPaths) > 0 && targetKind != "removed" {

		events = append(events,
			rawTrajectoryEvent{SHA: anchorEntry.SHA, Index: 0, ActivePath: singleFile},
			rawTrajectoryEvent{SHA: headEntry.SHA, Index: len(sp.AllCommits) - 1, ActivePath: singleFile},
		)
	}

	totalMatching := len(events)
	selectedEvents, coverage, covDisclosure := selectBoundedTrajectoryEvents(events, maxSlices, sp.Anchor)

	unchangedSpan := 0
	unchangedBlobSHA := ""
	if !wasRemoved && len(events) > 0 {
		lastTouchIdx := -1
		for i := len(events) - 1; i >= 0; i-- {
			ev := events[i]
			if len(ev.Statuses) > 0 {
				lastTouchIdx = ev.Index
				break
			}
		}
		if lastTouchIdx >= 0 && lastTouchIdx <= len(sp.AllCommits)-1 {
			unchangedSpan = (len(sp.AllCommits) - 1) - lastTouchIdx
		} else if len(events) > 0 {
			unchangedSpan = (len(sp.AllCommits) - 1) - events[0].Index
		}
		if singleFile != "" && unchangedSpan > 0 {
			if blobOut, bErr := gr.run(ctx, "rev-parse", "--verify", sp.PinnedHeadSHA+":"+singleFile); bErr == nil {
				unchangedBlobSHA = strings.TrimSpace(string(blobOut))
			}
		}
	}

	slices := make([]ComponentTrajectorySlice, 0, len(selectedEvents))
	var prevMetrics *TrajectorySliceMetrics
	var prevEventIndex = -1

	for i, ev := range selectedEvents {
		commit := sp.AllCommits[ev.Index]
		slice, err := buildSingleTrajectorySlice(
			ctx, gr, sp, compID, targetKind, singleFile, resolvedPaths,
			ev, commit, i == 0, existedPreAnchor, prevMetrics, prevEventIndex, neighborhood, unchangedSpan, unchangedBlobSHA,
		)
		if err != nil {
			continue
		}
		mCopy := slice.Metrics
		prevMetrics = &mCopy
		prevEventIndex = ev.Index
		slices = append(slices, slice)
	}

	coTracks, untouchedTracks := buildCoEvolutionTracks(compID, slices)

	resp := ComponentTrajectoryResponse{
		SchemaVersion:         ComponentTrajectorySchemaVersion,
		ExtractorVersion:      ComponentTrajectoryExtractorVersion,
		ReadOnly:              true,
		Repository:            sp.RepoName,
		RepoScope:             sp.RepoName,
		DefaultBranch:         sp.DefaultBranch,
		ComponentID:           compID,
		TargetKind:            targetKind,
		ResolvedPaths:         resolvedPaths,
		Anchor:                sp.Anchor,
		PinnedHeadSHA:         sp.PinnedHeadSHA,
		TotalGovernedCommits:  len(sp.AllCommits),
		Coverage:              coverage,
		CoverageDisclosure:    covDisclosure,
		ObservedEventCommits:  len(slices),
		TotalMatchingCommits:  totalMatching,
		NeighborhoodDepth:     neighborhood,
		UnchangedSpanCommits:  unchangedSpan,
		UnchangedBlobSHA:      unchangedBlobSHA,
		Slices:                slices,
		CoEvolutionTracks:     coTracks,
		UntouchedStaticTracks: untouchedTracks,
		CacheHit:              false,
		ComputeMs:             float64(time.Since(t0).Microseconds()) / 1000.0,
	}

	cachedCopy := resp
	putCachedTrajectory(cacheKey, &cachedCopy)
	return resp, nil
}

func resolveTrajectoryTarget(compID string, headEntries []treeEntry) (targetKind string, resolved []string, singleFile string) {

	for _, te := range headEntries {
		if te.Path == compID {
			return "file", []string{te.Path}, te.Path
		}
	}

	var compMatches []string
	var prefixMatches []string
	prefix := compID + "/"
	for _, te := range headEntries {
		if isExcludedVendorPath(te.Path) || isExcludedGeneratedPath(te.Path) || isLikelyBinaryExt(te.Path) {
			continue
		}
		if ComponentIDForPath(te.Path) == compID {
			compMatches = append(compMatches, te.Path)
		}
		if strings.HasPrefix(te.Path, prefix) {
			prefixMatches = append(prefixMatches, te.Path)
		}
	}

	stemExts := []string{".rs", ".go", ".ts", ".tsx", ".js", ".mjs", ".py"}
	var stemMatch string
	for _, ext := range stemExts {
		cand := compID + ext
		for _, te := range headEntries {
			if te.Path == cand {
				stemMatch = te.Path
				break
			}
		}
		if stemMatch != "" {
			break
		}
	}

	if stemMatch != "" && len(prefixMatches) == 0 {

		return "file", []string{stemMatch}, stemMatch
	}
	if len(compMatches) == 1 {
		return "file", compMatches, compMatches[0]
	}
	if len(compMatches) > 1 {
		sort.Strings(compMatches)
		return "component", compMatches, ""
	}
	if len(prefixMatches) == 1 {
		return "file", prefixMatches, prefixMatches[0]
	}
	if len(prefixMatches) > 1 {
		sort.Strings(prefixMatches)
		return "component", prefixMatches, ""
	}
	if stemMatch != "" {
		return "file", []string{stemMatch}, stemMatch
	}
	return "", nil, ""
}

func targetExistsAtCommit(ctx context.Context, gr *gitRunner, commitSHA, compID, targetKind string, resolvedPaths []string) bool {
	if targetKind == "file" && len(resolvedPaths) == 1 {
		_, err := gr.run(ctx, "cat-file", "-e", commitSHA+":"+resolvedPaths[0])
		return err == nil
	}
	pathSpec := compID
	if compID == "repo/root" {
		pathSpec = "."
	}
	out, err := gr.run(ctx, "--literal-pathspecs", "ls-tree", "-r", "--name-only", commitSHA, "--", pathSpec)
	return err == nil && strings.TrimSpace(string(out)) != ""
}

func walkTargetFirstParentHistory(
	ctx context.Context,
	gr *gitRunner,
	sp *commitSpineCache,
	compID, targetKind string,
	resolvedPaths []string,
	singleFile string,
) ([]rawTrajectoryEvent, map[string]string, bool, error) {
	const sep = "\x1e"
	activePathBySHA := map[string]string{}
	existedPreAnchor := false

	if singleFile != "" {

		out, err := gr.run(ctx, "--literal-pathspecs", "log", "--first-parent", "--follow", "--name-status", "-M", "-C", "-m", "--first-parent", "--pretty=format:"+sep+"%H", sp.PinnedHeadSHA, "--", singleFile)
		if err != nil {
			return nil, activePathBySHA, false, err
		}
		type parsedEntry struct {
			sha      string
			statuses []commitPathStatus
		}
		var parsed []parsedEntry
		var cur *parsedEntry
		for _, ln := range strings.Split(string(out), "\n") {
			if strings.HasPrefix(ln, sep) {
				if cur != nil {
					parsed = append(parsed, *cur)
				}
				cur = &parsedEntry{sha: strings.TrimSpace(strings.TrimPrefix(ln, sep))}
				continue
			}
			if cur == nil || strings.TrimSpace(ln) == "" {
				continue
			}
			if st, ok := parseNameStatusLine(ln); ok {
				cur.statuses = append(cur.statuses, st)
			}
		}
		if cur != nil {
			parsed = append(parsed, *cur)
		}

		curPath := singleFile
		var governedEvents []rawTrajectoryEvent
		for _, pe := range parsed {
			pathAtThisCommit := curPath
			var renameFrom, renameTo string
			renameSim := 0
			added := false
			deleted := false
			for _, st := range pe.statuses {
				if strings.HasPrefix(st.Status, "R") {
					renameFrom = st.OldPath
					renameTo = st.NewPath
					renameSim = st.Similarity
					pathAtThisCommit = st.NewPath
					curPath = st.OldPath
				} else if st.Status == "A" || strings.HasPrefix(st.Status, "C") {
					added = true
					pathAtThisCommit = st.NewPath
				} else if st.Status == "D" {
					deleted = true
					pathAtThisCommit = st.NewPath
				} else if st.NewPath != "" {
					pathAtThisCommit = st.NewPath
				}
			}
			idx, inGoverned := sp.IndexBySHA[pe.sha]
			if !inGoverned {

				existedPreAnchor = true
				continue
			}
			activePathBySHA[pe.sha] = pathAtThisCommit
			governedEvents = append(governedEvents, rawTrajectoryEvent{
				SHA:        pe.sha,
				Index:      idx,
				Statuses:   pe.statuses,
				RenameFrom: renameFrom,
				RenameTo:   renameTo,
				RenameSim:  renameSim,
				Added:      added,
				Deleted:    deleted,
				ActivePath: pathAtThisCommit,
			})
		}
		if existedPreAnchor {
			activePathBySHA[sp.AllCommits[0].SHA] = curPath
		}

		for i, j := 0, len(governedEvents)-1; i < j; i, j = i+1, j-1 {
			governedEvents[i], governedEvents[j] = governedEvents[j], governedEvents[i]
		}
		return governedEvents, activePathBySHA, existedPreAnchor, nil
	}

	pathSpecs := []string{compID}
	if compID == "repo/root" {
		pathSpecs = []string{"."}
	} else if len(resolvedPaths) > 0 && len(resolvedPaths) <= 16 {

		allUnder := true
		for _, p := range resolvedPaths {
			if !strings.HasPrefix(p, compID+"/") {
				allUnder = false
				break
			}
		}
		if !allUnder {
			pathSpecs = resolvedPaths
		}
	}

	args := append([]string{"--literal-pathspecs", "log", "--first-parent", "--name-status", "-M", "-C", "-m", "--first-parent", "--pretty=format:" + sep + "%H", sp.PinnedHeadSHA, "--"}, pathSpecs...)
	out, err := gr.run(ctx, args...)
	if err != nil {
		return nil, activePathBySHA, false, err
	}

	var events []rawTrajectoryEvent
	var cur *rawTrajectoryEvent
	flush := func() {
		if cur == nil {
			return
		}
		if idx, ok := sp.IndexBySHA[cur.SHA]; ok {
			cur.Index = idx
			events = append(events, *cur)
		} else {
			existedPreAnchor = true
		}
		cur = nil
	}

	for _, ln := range strings.Split(string(out), "\n") {
		if strings.HasPrefix(ln, sep) {
			flush()
			cur = &rawTrajectoryEvent{SHA: strings.TrimSpace(strings.TrimPrefix(ln, sep))}
			continue
		}
		if cur == nil || strings.TrimSpace(ln) == "" {
			continue
		}
		st, ok := parseNameStatusLine(ln)
		if !ok {
			continue
		}
		if isExcludedVendorPath(st.NewPath) || isExcludedGeneratedPath(st.NewPath) {
			continue
		}
		cur.Statuses = append(cur.Statuses, st)
		if strings.HasPrefix(st.Status, "R") && st.Similarity > cur.RenameSim {
			cur.RenameFrom = st.OldPath
			cur.RenameTo = st.NewPath
			cur.RenameSim = st.Similarity
		}
		if st.Status == "A" || strings.HasPrefix(st.Status, "C") {
			cur.Added = true
		}
		if st.Status == "D" {
			cur.Deleted = true
		}
	}
	flush()

	for i, j := 0, len(events)-1; i < j; i, j = i+1, j-1 {
		events[i], events[j] = events[j], events[i]
	}
	return events, activePathBySHA, existedPreAnchor, nil
}

func parseNameStatusLine(line string) (commitPathStatus, bool) {
	cols := strings.Split(line, "\t")
	if len(cols) < 2 {
		return commitPathStatus{}, false
	}
	rawStatus := strings.TrimSpace(cols[0])
	if rawStatus == "" {
		return commitPathStatus{}, false
	}
	if (strings.HasPrefix(rawStatus, "R") || strings.HasPrefix(rawStatus, "C")) && len(cols) >= 3 {
		sim, _ := strconv.Atoi(strings.TrimLeft(rawStatus[1:], "0"))
		if rawStatus[1:] == "100" {
			sim = 100
		} else if sim == 0 && len(rawStatus) > 1 {
			sim, _ = strconv.Atoi(rawStatus[1:])
		}
		return commitPathStatus{
			Status:     rawStatus,
			OldPath:    strings.TrimSpace(cols[1]),
			NewPath:    strings.TrimSpace(cols[2]),
			Similarity: sim,
		}, true
	}
	return commitPathStatus{
		Status:  rawStatus[:1],
		NewPath: strings.TrimSpace(cols[1]),
	}, true
}

func selectBoundedTrajectoryEvents(events []rawTrajectoryEvent, maxSlices int, anchor DecapodAnchor) ([]rawTrajectoryEvent, string, string) {
	if len(events) <= maxSlices {
		disc := fmt.Sprintf("Complete observed trajectory: all %d matching accepted first-parent commits from anchor %s to HEAD.", len(events), anchor.AnchorShortSHA)
		if anchor.PreDecapodCommitCount > 0 {
			disc += fmt.Sprintf(" %d pre-Decapod commits lie outside the default governed interval.", anchor.PreDecapodCommitCount)
		}
		if anchor.IsShallow {
			disc += " Shallow Git clone detected; earlier history before clone depth is unavailable."
		}
		return events, "complete_trajectory", disc
	}

	keep := map[int]bool{
		0:               true,
		len(events) - 1: true,
	}
	for i, ev := range events {
		if ev.RenameSim > 0 || ev.Added || ev.Deleted {
			keep[i] = true
		}
	}
	if len(keep) < maxSlices {
		need := maxSlices - len(keep)
		step := float64(len(events)-1) / float64(need+1)
		for k := 1; k <= need; k++ {
			idx := int(float64(k)*step + 0.5)
			if idx > 0 && idx < len(events)-1 {
				keep[idx] = true
			}
		}
	}

	idxs := make([]int, 0, len(keep))
	for i := range keep {
		idxs = append(idxs, i)
	}
	sort.Ints(idxs)
	if len(idxs) > maxSlices {

		trimmed := make([]int, 0, maxSlices)
		trimmed = append(trimmed, idxs[0])
		inner := idxs[1 : len(idxs)-1]
		slots := maxSlices - 2
		for k := 0; k < slots; k++ {
			pos := int(float64(k) * float64(len(inner)-1) / float64(maxInt(1, slots-1)))
			trimmed = append(trimmed, inner[pos])
		}
		trimmed = append(trimmed, idxs[len(idxs)-1])
		idxs = trimmed
	}

	out := make([]rawTrajectoryEvent, 0, len(idxs))
	for _, idx := range idxs {
		out = append(out, events[idx])
	}
	disc := fmt.Sprintf("Bounded observed trajectory: %d key structural commits sampled from %d matching accepted first-parent commits (always preserving birth/anchor, renames, splits, and HEAD; zero interpolated commits).", len(out), len(events))
	return out, "bounded_sampled", disc
}

func buildSingleTrajectorySlice(
	ctx context.Context,
	gr *gitRunner,
	sp *commitSpineCache,
	compID, targetKind, singleFile string,
	resolvedPaths []string,
	ev rawTrajectoryEvent,
	commit CodebaseCommitEntry,
	isFirstSlice bool,
	existedPreAnchor bool,
	prevMetrics *TrajectorySliceMetrics,
	prevEventIndex int,
	neighborhood int,
	unchangedSpan int,
	unchangedBlobSHA string,
) (ComponentTrajectorySlice, error) {
	unixTS := int64(0)
	if parsed, err := time.Parse(time.RFC3339, commit.Timestamp); err == nil {
		unixTS = parsed.Unix()
	}

	treeEntries, err := gr.listTreeAtCommit(ctx, commit.SHA)
	if err != nil {
		return ComponentTrajectorySlice{}, err
	}

	var activeEntries []treeEntry
	activePathSet := map[string]bool{}
	if ev.ActivePath != "" {
		for _, te := range treeEntries {
			if te.Path == ev.ActivePath {
				activeEntries = append(activeEntries, te)
				activePathSet[te.Path] = true
				break
			}
		}
	} else {
		prefix := compID + "/"
		for _, te := range treeEntries {
			if isExcludedVendorPath(te.Path) || isExcludedGeneratedPath(te.Path) || isLikelyBinaryExt(te.Path) {
				continue
			}
			if ComponentIDForPath(te.Path) == compID || strings.HasPrefix(te.Path, prefix) || te.Path == compID {
				activeEntries = append(activeEntries, te)
				activePathSet[te.Path] = true
			}
		}
	}
	sort.Slice(activeEntries, func(i, j int) bool { return activeEntries[i].Path < activeEntries[j].Path })
	activePaths := make([]string, 0, len(activeEntries))
	var committedBytes int64
	for _, te := range activeEntries {
		activePaths = append(activePaths, te.Path)
		committedBytes += te.Size
	}

	curDetail := extractSliceDetail(ctx, gr, commit.SHA, activeEntries)
	curSymbols := flattenDetailSymbols(curDetail)
	interfaceCount := 0
	for _, s := range curSymbols {
		if s.Visibility == "public" || s.Visibility == "exported" {
			interfaceCount++
		}
	}

	var commitStatuses []commitPathStatus
	if len(ev.Statuses) > 0 && commit.ParentSHA != "" {
		if dtOut, dtErr := gr.run(ctx, "diff-tree", "--no-commit-id", "--name-status", "-r", "-M", "-C", "-m", "--first-parent", commit.SHA); dtErr == nil {
			for _, ln := range strings.Split(string(dtOut), "\n") {
				if st, ok := parseNameStatusLine(ln); ok {
					commitStatuses = append(commitStatuses, st)
				}
			}
		}
	}

	var changedSymbols []TrajectoryChangedSymbol
	hasPublicSymbolChange := false
	if len(ev.Statuses) > 0 && commit.ParentSHA != "" && !ev.Deleted {
		changedSymbols = computeSliceChangedSymbols(ctx, gr, commit.ParentSHA, commit.SHA, activeEntries, curSymbols, ev)
		for _, cs := range changedSymbols {
			if cs.Visibility == "public" || cs.Visibility == "exported" {
				hasPublicSymbolChange = true
				break
			}
		}
	}

	splitDetected := false
	var splitSourcePaths []string
	var splitExtractedSymbols []string
	if len(ev.Statuses) > 0 && ev.RenameSim == 0 && ev.Added && commit.ParentSHA != "" {
		splitDetected, splitSourcePaths, splitExtractedSymbols = detectDerivedAmbiguousSplit(ctx, gr, commit.ParentSHA, commit.SHA, activePaths, commitStatuses)
	}

	eventKind := "structural_change"
	continuity := "verified_exact"
	correspondenceNote := ""
	var renameSimPtr *int

	switch {
	case len(ev.Statuses) == 0 && commit.IsGenesis:
		eventKind = "genesis_baseline"
		continuity = "verified_exact"
		if existedPreAnchor {
			correspondenceNote = fmt.Sprintf("Preexisting baseline at earliest verifiable Decapod anchor %s (%d pre-Decapod commits lie outside default interval).", commit.ShortSHA, sp.Anchor.PreDecapodCommitCount)
		} else {
			correspondenceNote = fmt.Sprintf("Present at earliest verifiable Decapod anchor %s.", commit.ShortSHA)
		}
	case len(ev.Statuses) == 0 && commit.IsHead:
		eventKind = "unchanged_checkpoint"
		continuity = "verified_exact"
		if unchangedBlobSHA != "" {
			correspondenceNote = fmt.Sprintf("0 structural changes across %d consecutive governed commits (blob %s invariant).", unchangedSpan, shortSHA(unchangedBlobSHA))
		} else {
			correspondenceNote = fmt.Sprintf("0 structural changes across %d consecutive governed commits.", unchangedSpan)
		}
	case ev.Deleted && len(activePaths) == 0:
		eventKind = "removal"
		continuity = "verified_exact"
		correspondenceNote = fmt.Sprintf("Removed in %s (%s).", commit.ShortSHA, commit.Subject)
	case ev.RenameSim > 0:
		eventKind = "exact_git_rename"
		continuity = "exact_git_rename"
		sim := ev.RenameSim
		renameSimPtr = &sim
		if ev.RenameFrom != "" {
			splitSourcePaths = []string{ev.RenameFrom}
		}
		correspondenceNote = fmt.Sprintf("exact_git_rename: R%03d (%d%% Git -M similarity) %s -> %s", sim, sim, ev.RenameFrom, ev.RenameTo)
	case splitDetected:
		eventKind = "derived_ambiguous_split"
		continuity = "derived_ambiguous_split"
		if len(splitExtractedSymbols) > 0 {
			sample := splitExtractedSymbols
			if len(sample) > 6 {
				sample = sample[:6]
			}
			correspondenceNote = fmt.Sprintf("derived_ambiguous_split: 0%% Git -M match, extracted %d symbols (%s) from %s", len(splitExtractedSymbols), strings.Join(sample, ", "), strings.Join(splitSourcePaths, ", "))
		} else {
			correspondenceNote = fmt.Sprintf("derived_ambiguous_split: 0%% Git -M match, co-occurring retirement of %d sibling files (%s)", len(splitSourcePaths), strings.Join(splitSourcePaths[:min(3, len(splitSourcePaths))], ", "))
		}
	case isFirstSlice && commit.IsGenesis:
		eventKind = "genesis_baseline"
		continuity = "pre_birth"
		correspondenceNote = fmt.Sprintf("Introduced at earliest verifiable Decapod anchor %s.", commit.ShortSHA)
	case isFirstSlice && ev.Added && !existedPreAnchor:
		eventKind = "birth"
		continuity = "pre_birth"
		correspondenceNote = fmt.Sprintf("Introduced in %s (%s).", commit.ShortSHA, commit.Subject)
	case hasPublicSymbolChange:
		eventKind = "interface_change"
		continuity = "verified_exact"
		correspondenceNote = fmt.Sprintf("%d declared symbols changed (exported/public interface updated).", len(changedSymbols))
	default:
		eventKind = "structural_change"
		continuity = "verified_exact"
		if len(changedSymbols) > 0 {
			correspondenceNote = fmt.Sprintf("%d internal/test declarations updated (zero public interface change).", len(changedSymbols))
		} else {
			correspondenceNote = "Internal implementation or test update (zero public interface change)."
		}
	}

	if isFirstSlice && continuity == "verified_exact" && eventKind == "birth" {
		continuity = "pre_birth"
	}
	if sp.Anchor.IsShallow && isFirstSlice && commit.IsGenesis {
		continuity = "missing_or_gap"
		correspondenceNote = "Shallow Git history boundary: earlier lineage before clone depth is unavailable."
	}

	inCount, outCount := 0, 0
	var observedDeps []TrajectoryDependentRef
	var potentialDeps []TrajectoryDependentRef
	var staticEdgesAdded []string

	if neighborhood >= 1 && len(activePaths) > 0 {
		inCount, outCount, observedDeps, potentialDeps, staticEdgesAdded = computeSliceNeighborhood(
			ctx, gr, sp, compID, commit, treeEntries, activePaths, activePathSet, curSymbols, changedSymbols, commitStatuses, len(ev.Statuses) > 0,
		)
	}
	if observedDeps == nil {
		observedDeps = []TrajectoryDependentRef{}
	}
	if potentialDeps == nil {
		potentialDeps = []TrajectoryDependentRef{}
	}
	if changedSymbols == nil {
		changedSymbols = []TrajectoryChangedSymbol{}
	}

	metrics := TrajectorySliceMetrics{
		CommittedBytes:    committedBytes,
		FileCount:         len(activePaths),
		SymbolCount:       len(curSymbols),
		InterfaceCount:    interfaceCount,
		IncomingEdgeCount: inCount,
		OutgoingEdgeCount: outCount,
	}
	if prevMetrics != nil {
		metrics.DeltaBytes = metrics.CommittedBytes - prevMetrics.CommittedBytes
		metrics.DeltaFiles = metrics.FileCount - prevMetrics.FileCount
		metrics.DeltaSymbols = metrics.SymbolCount - prevMetrics.SymbolCount
	}

	govBinding := extractSliceGovernanceBinding(ctx, gr, commit.SHA, commit.IsHead, compID, activePaths, commitStatuses)

	_ = prevEventIndex
	return ComponentTrajectorySlice{
		CommitSHA:               commit.SHA,
		ShortSHA:                commit.ShortSHA,
		TreeSHA:                 commit.TreeSHA,
		ParentSHA:               commit.ParentSHA,
		CommitDate:              commit.Timestamp,
		UnixTS:                  unixTS,
		OrdinalIndex:            commit.Index,
		Author:                  commit.Author,
		Subject:                 commit.Subject,
		PRNumber:                commit.PRNumber,
		IsGenesis:               commit.IsGenesis,
		IsHead:                  commit.IsHead,
		ActivePaths:             activePaths,
		EventKind:               eventKind,
		ContinuityFromPrev:      continuity,
		CorrespondenceNote:      correspondenceNote,
		RenameSimilarityPercent: renameSimPtr,
		SplitSourcePaths:        splitSourcePaths,
		Metrics:                 metrics,
		ChangedSymbols:          changedSymbols,
		ObservedDependents:      observedDeps,
		PotentialDependents:     potentialDeps,
		StaticEdgesAdded:        staticEdgesAdded,
		GovernanceBinding:       govBinding,
	}, nil
}

func extractSliceDetail(ctx context.Context, gr *gitRunner, commitSHA string, entries []treeEntry) *cachedComponentDetail {
	if len(entries) == 0 {
		return &cachedComponentDetail{}
	}
	limited := entries
	trunc := 0
	if len(limited) > 24 {
		trunc = len(limited) - 24
		limited = limited[:24]
	}
	specs := make([]string, 0, len(limited))
	for _, te := range limited {
		if isSymbolSupportedLang(DetectLanguage(te.Path)) {
			specs = append(specs, commitSHA+":"+te.Path)
		}
	}
	var blobs map[string][]byte
	if len(specs) > 0 {
		blobs, _ = gr.batchReadObjects(ctx, specs)
	}
	if blobs == nil {
		blobs = map[string][]byte{}
	}
	return extractComponentDetailFromBlobs(commitSHA, limited, limited, blobs, len(entries), 0, 0, trunc)
}

func flattenDetailSymbols(det *cachedComponentDetail) []CodebaseSymbolNode {
	if det == nil {
		return nil
	}
	var out []CodebaseSymbolNode
	for _, f := range det.Files {
		out = append(out, f.Symbols...)
	}
	return out
}

func computeSliceChangedSymbols(
	ctx context.Context,
	gr *gitRunner,
	parentSHA, commitSHA string,
	activeEntries []treeEntry,
	curSymbols []CodebaseSymbolNode,
	ev rawTrajectoryEvent,
) []TrajectoryChangedSymbol {

	parentPaths := make([]string, 0, len(activeEntries))
	renameOldByNew := map[string]string{}
	for _, st := range ev.Statuses {
		if strings.HasPrefix(st.Status, "R") && st.OldPath != "" && st.NewPath != "" {
			renameOldByNew[st.NewPath] = st.OldPath
		}
	}
	for _, te := range activeEntries {
		if oldP, ok := renameOldByNew[te.Path]; ok {
			parentPaths = append(parentPaths, oldP)
		} else {
			parentPaths = append(parentPaths, te.Path)
		}
	}

	parentEntries := make([]treeEntry, 0, len(parentPaths))
	for _, pp := range parentPaths {
		parentEntries = append(parentEntries, treeEntry{Path: pp})
	}
	parentDetail := extractSliceDetail(ctx, gr, parentSHA, parentEntries)
	prevSymbols := flattenDetailSymbols(parentDetail)

	symKey := func(s CodebaseSymbolNode, remap map[string]string) string {
		fp := s.FilePath
		if remap != nil {
			if oldP, ok := remap[fp]; ok {
				fp = oldP
			}
		}
		return fp + "|" + s.Kind + "|" + s.Name
	}

	prevByKey := map[string]CodebaseSymbolNode{}
	for _, s := range prevSymbols {
		prevByKey[symKey(s, nil)] = s
	}
	curByKey := map[string]CodebaseSymbolNode{}
	for _, s := range curSymbols {
		curByKey[symKey(s, renameOldByNew)] = s
	}

	diffPaths := make([]string, 0, len(activeEntries)+len(parentPaths))
	seenDP := map[string]bool{}
	for _, te := range activeEntries {
		if !seenDP[te.Path] {
			seenDP[te.Path] = true
			diffPaths = append(diffPaths, te.Path)
		}
	}
	for _, pp := range parentPaths {
		if !seenDP[pp] {
			seenDP[pp] = true
			diffPaths = append(diffPaths, pp)
		}
	}
	modifiedLinesByFile := map[string][][2]int{}
	if len(diffPaths) > 0 && len(diffPaths) <= 16 {
		args := append([]string{"diff", "--no-ext-diff", "--unified=0", "-M", parentSHA, commitSHA, "--"}, diffPaths...)
		if patchOut, err := gr.run(ctx, args...); err == nil && len(patchOut) > 0 {
			if len(patchOut) > maxTrajectoryPatchBytes {
				patchOut = patchOut[:maxTrajectoryPatchBytes]
			}
			modifiedLinesByFile = parseDiffChangedLineRanges(string(patchOut))
		}
	}

	byFile := map[string][]CodebaseSymbolNode{}
	for _, s := range curSymbols {
		byFile[s.FilePath] = append(byFile[s.FilePath], s)
	}
	for fp := range byFile {
		sort.Slice(byFile[fp], func(i, j int) bool { return byFile[fp][i].Line < byFile[fp][j].Line })
	}

	var out []TrajectoryChangedSymbol
	seenOut := map[string]bool{}
	addOut := func(cs TrajectoryChangedSymbol) {
		k := cs.ChangeKind + "|" + cs.Location + "|" + cs.Name
		if !seenOut[k] && len(out) < 40 {
			seenOut[k] = true
			out = append(out, cs)
		}
	}

	for fp, list := range byFile {
		ranges := modifiedLinesByFile[fp]
		for idx, s := range list {
			k := symKey(s, renameOldByNew)
			prev, existed := prevByKey[k]
			if !existed {
				addOut(TrajectoryChangedSymbol{
					Name:          s.Name,
					Kind:          s.Kind,
					Visibility:    s.Visibility,
					ChangeKind:    "added",
					FilePath:      s.FilePath,
					Line:          s.Line,
					Location:      fmt.Sprintf("%s:%d", s.FilePath, s.Line),
					SignatureHint: s.SignatureHint,
				})
				continue
			}

			spanEnd := s.Line + 120
			if idx+1 < len(list) {
				spanEnd = list[idx+1].Line - 1
			}
			if spanEnd < s.Line {
				spanEnd = s.Line
			}
			overlapped := prev.SignatureHint != s.SignatureHint
			if !overlapped {
				for _, r := range ranges {
					if r[0] <= spanEnd && r[1] >= s.Line {
						overlapped = true
						break
					}
				}
			}
			if overlapped {
				addOut(TrajectoryChangedSymbol{
					Name:          s.Name,
					Kind:          s.Kind,
					Visibility:    s.Visibility,
					ChangeKind:    "modified",
					FilePath:      s.FilePath,
					Line:          s.Line,
					Location:      fmt.Sprintf("%s:%d", s.FilePath, s.Line),
					SignatureHint: s.SignatureHint,
				})
			}
		}
	}

	for k, prev := range prevByKey {
		if _, existsNow := curByKey[k]; !existsNow {
			addOut(TrajectoryChangedSymbol{
				Name:          prev.Name,
				Kind:          prev.Kind,
				Visibility:    prev.Visibility,
				ChangeKind:    "removed",
				FilePath:      prev.FilePath,
				Line:          prev.Line,
				Location:      fmt.Sprintf("%s:%d", prev.FilePath, prev.Line),
				SignatureHint: prev.SignatureHint,
			})
		}
	}

	sort.Slice(out, func(i, j int) bool {
		pi := out[i].Visibility == "public" || out[i].Visibility == "exported"
		pj := out[j].Visibility == "public" || out[j].Visibility == "exported"
		if pi != pj {
			return pi
		}
		if out[i].FilePath != out[j].FilePath {
			return out[i].FilePath < out[j].FilePath
		}
		return out[i].Line < out[j].Line
	})
	return out
}

func parseDiffChangedLineRanges(patch string) map[string][][2]int {
	res := map[string][][2]int{}
	curFile := ""
	for _, ln := range strings.Split(patch, "\n") {
		if strings.HasPrefix(ln, "+++ b/") {
			curFile = strings.TrimSpace(strings.TrimPrefix(ln, "+++ b/"))
			continue
		}
		if curFile == "" || !strings.HasPrefix(ln, "@@ ") {
			continue
		}
		m := hunkHeaderRe.FindStringSubmatch(ln)
		if len(m) < 5 {
			continue
		}
		start, _ := strconv.Atoi(m[3])
		count := 1
		if m[4] != "" {
			count, _ = strconv.Atoi(m[4])
		}
		if count == 0 {
			count = 1
		}
		res[curFile] = append(res[curFile], [2]int{start, start + count - 1})
	}
	return res
}

func detectDerivedAmbiguousSplit(
	ctx context.Context,
	gr *gitRunner,
	parentSHA, commitSHA string,
	activePaths []string,
	commitStatuses []commitPathStatus,
) (bool, []string, []string) {
	activeSet := map[string]bool{}
	activeDirs := map[string]bool{}
	for _, p := range activePaths {
		activeSet[p] = true
		activeDirs[path.Dir(p)] = true
	}

	var addedTargetFiles []string
	var modifiedOrDeletedSiblings []string
	var deletedSiblings []string
	for _, st := range commitStatuses {
		lang := DetectLanguage(st.NewPath)
		if !isSymbolSupportedLang(lang) {
			continue
		}
		if (st.Status == "A" || strings.HasPrefix(st.Status, "C")) && activeSet[st.NewPath] {
			addedTargetFiles = append(addedTargetFiles, st.NewPath)
			if strings.HasPrefix(st.Status, "C") && st.OldPath != "" {
				modifiedOrDeletedSiblings = append(modifiedOrDeletedSiblings, st.OldPath)
			}
			continue
		}
		if strings.HasPrefix(st.Status, "R") {
			continue
		}
		dir := path.Dir(st.NewPath)
		if activeDirs[dir] || strings.HasPrefix(st.NewPath, path.Dir(activePaths[0])+"/") {
			if st.Status == "M" || st.Status == "D" {
				modifiedOrDeletedSiblings = append(modifiedOrDeletedSiblings, st.NewPath)
			}
			if st.Status == "D" {
				deletedSiblings = append(deletedSiblings, st.NewPath)
			}
		}
	}
	if len(addedTargetFiles) == 0 || len(modifiedOrDeletedSiblings) == 0 {
		return false, nil, nil
	}

	inspectPaths := make([]string, 0, len(addedTargetFiles)+len(modifiedOrDeletedSiblings))
	inspectPaths = append(inspectPaths, addedTargetFiles...)
	for _, s := range modifiedOrDeletedSiblings {
		if len(inspectPaths) < 12 {
			inspectPaths = append(inspectPaths, s)
		}
	}
	args := append([]string{"diff", "--no-ext-diff", "--unified=0", parentSHA, commitSHA, "--"}, inspectPaths...)
	if patchOut, err := gr.run(ctx, args...); err == nil && len(patchOut) > 0 {
		if len(patchOut) > maxTrajectoryPatchBytes {
			patchOut = patchOut[:maxTrajectoryPatchBytes]
		}
		remByFile, addByFile := extractSignedDeclsByFile(string(patchOut))
		var matchedSyms []string
		matchedSources := map[string]bool{}
		seenSym := map[string]bool{}
		for _, addF := range addedTargetFiles {
			for sym := range addByFile[addF] {
				for _, sibF := range modifiedOrDeletedSiblings {
					if remByFile[sibF][sym] && !addByFile[sibF][sym] {
						matchedSources[sibF] = true
						if !seenSym[sym] {
							seenSym[sym] = true
							matchedSyms = append(matchedSyms, sym)
						}
					}
				}
			}
		}
		if len(matchedSyms) >= 2 {
			sort.Strings(matchedSyms)
			return true, sortedKeys(matchedSources), matchedSyms
		}
	}

	if len(deletedSiblings) >= 2 {
		sort.Strings(deletedSiblings)
		return true, deletedSiblings, nil
	}
	return false, nil, nil
}

func extractSignedDeclsByFile(patch string) (removed map[string]map[string]bool, added map[string]map[string]bool) {
	removed = map[string]map[string]bool{}
	added = map[string]map[string]bool{}
	for _, sec := range strings.Split(patch, "diff --git ") {
		if strings.TrimSpace(sec) == "" {
			continue
		}
		var oldP, newP string
		for _, ln := range strings.Split(sec, "\n") {
			if strings.HasPrefix(ln, "--- a/") {
				oldP = strings.TrimSpace(strings.TrimPrefix(ln, "--- a/"))
			} else if strings.HasPrefix(ln, "+++ b/") {
				newP = strings.TrimSpace(strings.TrimPrefix(ln, "+++ b/"))
			} else if strings.HasPrefix(ln, "@@ ") {
				break
			}
		}
		for _, m := range anySignedDeclRe.FindAllStringSubmatch(sec, 200) {
			sign := m[1]
			sym := ""
			for i := 2; i < len(m); i++ {
				if s := strings.TrimSpace(m[i]); s != "" {
					sym = s
					break
				}
			}
			if sym == "" || isGenericSymbol(sym) {
				continue
			}
			if sign == "-" && oldP != "" {
				if removed[oldP] == nil {
					removed[oldP] = map[string]bool{}
				}
				removed[oldP][sym] = true
			} else if sign == "+" && newP != "" {
				if added[newP] == nil {
					added[newP] = map[string]bool{}
				}
				added[newP][sym] = true
			}
		}
	}
	return removed, added
}

func computeSliceNeighborhood(
	ctx context.Context,
	gr *gitRunner,
	sp *commitSpineCache,
	compID string,
	commit CodebaseCommitEntry,
	treeEntries []treeEntry,
	activePaths []string,
	activePathSet map[string]bool,
	curSymbols []CodebaseSymbolNode,
	changedSymbols []TrajectoryChangedSymbol,
	commitStatuses []commitPathStatus,
	commitTouchedTarget bool,
) (inCount, outCount int, observed []TrajectoryDependentRef, potential []TrajectoryDependentRef, staticEdgesAdded []string) {

	snap, _, meshErr := buildPureTreeMesh(ctx, gr, sp.RepoName, commit.SHA, commit.TreeSHA)
	targetCompIDs := map[string]bool{compID: true}
	for _, p := range activePaths {
		targetCompIDs[ComponentIDForPath(p)] = true
	}
	if meshErr == nil && snap != nil {
		for _, ed := range snap.Edges {
			if targetCompIDs[ed.To] && !targetCompIDs[ed.From] {
				inCount++
			}
			if targetCompIDs[ed.From] && !targetCompIDs[ed.To] {
				outCount++
			}
		}
	}

	stems := map[string]bool{}
	for _, p := range activePaths {
		base := strings.TrimSuffix(path.Base(p), path.Ext(p))
		if base != "" && base != "mod" && base != "lib" && base != "main" && base != "index" {
			stems[base] = true
		}
		dirBase := path.Base(path.Dir(p))
		if dirBase != "" && dirBase != "src" && dirBase != "." && dirBase != "core" {
			stems[dirBase] = true
		}
	}
	exportedTypes := map[string]bool{}
	for _, s := range curSymbols {
		if (s.Visibility == "public" || s.Visibility == "exported") && len(s.Name) >= 6 && !isGenericSymbol(s.Name) {
			if s.Kind == "struct" || s.Kind == "trait" || s.Kind == "interface" || s.Kind == "enum" || s.Kind == "const" || s.Kind == "type" {
				exportedTypes[s.Name] = true
			}
		}
	}

	coModifiedSet := map[string]bool{}
	if commitTouchedTarget {
		for _, st := range commitStatuses {
			if st.NewPath == "" || activePathSet[st.NewPath] || st.Status == "D" {
				continue
			}
			if isExcludedVendorPath(st.NewPath) || isExcludedGeneratedPath(st.NewPath) || isLikelyBinaryExt(st.NewPath) {
				continue
			}
			lang := DetectLanguage(st.NewPath)
			if isSymbolSupportedLang(lang) || lang == "html" || lang == "css" || lang == "sql" || strings.HasPrefix(st.NewPath, "tests/") || strings.Contains(st.NewPath, "/tests/") {
				coModifiedSet[st.NewPath] = true
			}
		}
	}

	targetLang := ""
	if len(activePaths) > 0 {
		targetLang = DetectLanguage(activePaths[0])
	}
	isWebLang := func(l string) bool {
		return l == "javascript" || l == "typescript" || l == "html" || l == "css"
	}
	var scanSpecs []string
	var scanPaths []string
	scanSet := map[string]bool{}
	addScan := func(p string) {
		if scanSet[p] || activePathSet[p] || len(scanPaths) >= 160 {
			return
		}
		if isExcludedVendorPath(p) || isExcludedGeneratedPath(p) || isLikelyBinaryExt(p) {
			return
		}
		lang := DetectLanguage(p)
		if targetLang != "" && lang != targetLang && lang != "json" {
			if !(isWebLang(targetLang) && isWebLang(lang)) {
				return
			}
		}
		scanSet[p] = true
		scanPaths = append(scanPaths, p)
		scanSpecs = append(scanSpecs, commit.SHA+":"+p)
	}

	for _, p := range sortedKeys(coModifiedSet) {
		addScan(p)
	}
	for _, te := range treeEntries {
		if strings.HasPrefix(te.Path, "src/") || strings.HasPrefix(te.Path, "internal/") || strings.HasPrefix(te.Path, "tests/") || strings.HasPrefix(te.Path, "portal/") || strings.HasPrefix(te.Path, "supabase/") || strings.HasPrefix(te.Path, "web/") {
			addScan(te.Path)
		}
	}

	blobs := map[string][]byte{}
	if len(scanSpecs) > 0 {
		blobs, _ = gr.batchReadObjects(ctx, scanSpecs)
	}

	var stemPatterns []string
	for st := range stems {
		stemPatterns = append(stemPatterns, "::"+st, "mod "+st, "/"+st+"\"", "/"+st+"'", "import "+st, "/"+st+".", st+"\"")
	}
	for _, p := range activePaths {
		base := path.Base(p)
		if base != "" && base != "mod.rs" && base != "lib.rs" && base != "index.js" && base != "index.ts" {
			stemPatterns = append(stemPatterns, base)
		}
	}
	if targetLang == "javascript" || targetLang == "typescript" {

		for _, p := range activePaths {
			if strings.Contains(p, "darkmatter-ui") {
				stemPatterns = append(stemPatterns, "Darkmatter", "darkmatter.structural_projection", "darkmatter.manifold")
			}
		}
	}
	sort.Strings(stemPatterns)
	typeList := sortedKeys(exportedTypes)
	if len(typeList) > 12 {
		typeList = typeList[:12]
	}

	staticMatchEvidence := func(filePath string, raw []byte) (bool, string) {
		if len(raw) == 0 {
			return false, ""
		}
		lines := strings.Split(string(raw), "\n")
		for idx, ln := range lines {
			t := strings.TrimSpace(ln)
			if t == "" || strings.HasPrefix(t, "//") || strings.HasPrefix(t, "#") {
				continue
			}
			for _, pat := range stemPatterns {
				if strings.Contains(t, pat) {
					return true, fmt.Sprintf("%s:%d", filePath, idx+1)
				}
			}
		}
		for idx, ln := range lines {
			t := strings.TrimSpace(ln)
			if t == "" || strings.HasPrefix(t, "//") || strings.HasPrefix(t, "#") {
				continue
			}
			for _, tn := range typeList {
				if strings.Contains(t, tn) {
					return true, fmt.Sprintf("%s:%d", filePath, idx+1)
				}
			}
		}
		return false, ""
	}

	obsSeen := map[string]bool{}
	potSeen := map[string]bool{}
	directStaticMatch := map[string]bool{}

	var largeCoModPaths []string
	for _, p := range scanPaths {
		raw := blobs[commit.SHA+":"+p]
		if len(raw) == 0 && coModifiedSet[p] {
			largeCoModPaths = append(largeCoModPaths, p)
			continue
		}
		matched, evRef := staticMatchEvidence(p, raw)
		if !matched {
			continue
		}
		directStaticMatch[p] = true
		cid := ComponentIDForPath(p)
		if coModifiedSet[p] {
			if !obsSeen[p] && len(observed) < 24 {
				obsSeen[p] = true
				rel := "static_import"
				if strings.HasPrefix(p, "tests/") || strings.Contains(p, "/tests/") {
					rel = "co_modified_test"
				} else if len(changedSymbols) > 0 && len(raw) > 0 {
					bodyTxt := string(raw)
					for _, cs := range changedSymbols {
						if cs.ChangeKind == "added" && len(cs.Name) >= 6 && !isGenericSymbol(cs.Name) && strings.Contains(bodyTxt, cs.Name) {
							rel = "static_type_ref"
							break
						}
					}
				}
				observed = append(observed, TrajectoryDependentRef{
					ComponentID:       cid,
					FilePath:          p,
					Relation:          rel,
					Basis:             "co_modified_in_commit",
					WitnessedInCommit: true,
					EvidenceRef:       evRef,
				})
			}
		} else {
			if !potSeen[p] && len(potential) < 24 {
				potSeen[p] = true
				potential = append(potential, TrajectoryDependentRef{
					ComponentID:       cid,
					FilePath:          p,
					Relation:          "static_import",
					Basis:             "static_import_untouched_in_commit",
					WitnessedInCommit: false,
					EvidenceRef:       evRef,
				})
			}
		}
	}

	if len(largeCoModPaths) > 0 && commit.ParentSHA != "" {
		if len(largeCoModPaths) > 8 {
			largeCoModPaths = largeCoModPaths[:8]
		}
		args := append([]string{"diff", "--no-ext-diff", "--unified=0", commit.ParentSHA, commit.SHA, "--"}, largeCoModPaths...)
		if patchOut, pErr := gr.run(ctx, args...); pErr == nil && len(patchOut) > 0 {
			if len(patchOut) > maxTrajectoryPatchBytes {
				patchOut = patchOut[:maxTrajectoryPatchBytes]
			}
			for _, sec := range strings.Split(string(patchOut), "diff --git ") {
				if strings.TrimSpace(sec) == "" {
					continue
				}
				var fp string
				for _, ln := range strings.Split(sec, "\n") {
					if strings.HasPrefix(ln, "+++ b/") {
						fp = strings.TrimSpace(strings.TrimPrefix(ln, "+++ b/"))
						break
					}
				}
				if fp == "" || obsSeen[fp] || len(observed) >= 24 {
					continue
				}
				matched := false
				for _, pat := range stemPatterns {
					if strings.Contains(sec, pat) {
						matched = true
						break
					}
				}
				if !matched {
					for _, tn := range typeList {
						if strings.Contains(sec, tn) {
							matched = true
							break
						}
					}
				}
				if matched {
					directStaticMatch[fp] = true
					obsSeen[fp] = true
					observed = append(observed, TrajectoryDependentRef{
						ComponentID:       ComponentIDForPath(fp),
						FilePath:          fp,
						Relation:          "static_import",
						Basis:             "co_modified_in_commit",
						WitnessedInCommit: true,
						EvidenceRef:       fp,
					})
				}
			}
		}
	}

	if commitTouchedTarget {
		for _, p := range sortedKeys(coModifiedSet) {
			if obsSeen[p] || len(observed) >= 24 {
				continue
			}

			raw := blobs[commit.SHA+":"+p]
			if len(raw) == 0 {
				continue
			}
			txt := string(raw)
			chained := false
			for _, od := range observed {
				odStem := strings.TrimSuffix(path.Base(od.FilePath), path.Ext(od.FilePath))
				if len(odStem) >= 4 && odStem != "mod" && odStem != "lib" && (strings.Contains(txt, "::"+odStem) || strings.Contains(txt, odStem)) {
					chained = true
					break
				}
			}
			if chained || strings.HasPrefix(p, "tests/") {
				obsSeen[p] = true
				rel := "co_modified_dependent"
				if strings.HasPrefix(p, "tests/") {

					rel = "co_modified_test_no_static_ref"
				}
				observed = append(observed, TrajectoryDependentRef{
					ComponentID:       ComponentIDForPath(p),
					FilePath:          p,
					Relation:          rel,
					Basis:             "co_modified_in_commit",
					WitnessedInCommit: true,
					EvidenceRef:       p,
				})
			}
		}
	}

	if commitTouchedTarget && commit.ParentSHA != "" && len(observed) > 0 {
		parentSpecs := make([]string, 0, len(observed))
		for _, od := range observed {
			if directStaticMatch[od.FilePath] {
				parentSpecs = append(parentSpecs, commit.ParentSHA+":"+od.FilePath)
			}
		}
		parentBlobs, _ := gr.batchReadObjects(ctx, parentSpecs)
		primaryTarget := activePaths[0]
		for _, od := range observed {
			if od.Relation == "co_modified_test_no_static_ref" || !directStaticMatch[od.FilePath] {
				continue
			}
			prevRaw := parentBlobs[commit.ParentSHA+":"+od.FilePath]
			prevMatched, _ := staticMatchEvidence(od.FilePath, prevRaw)
			if !prevMatched {
				edgeLabel := fmt.Sprintf("%s -> %s", od.FilePath, primaryTarget)
				if od.EvidenceRef != "" && strings.Contains(od.EvidenceRef, ":") {
					edgeLabel = fmt.Sprintf("%s -> %s", od.EvidenceRef, primaryTarget)
				}
				staticEdgesAdded = append(staticEdgesAdded, edgeLabel)
			}
		}
		sort.Strings(staticEdgesAdded)
		if len(staticEdgesAdded) > 12 {
			staticEdgesAdded = staticEdgesAdded[:12]
		}
	}

	if inCount == 0 {
		staticObsCount := 0
		for _, od := range observed {
			if od.Relation == "co_modified_test_no_static_ref" {
				continue
			}
			staticObsCount++
		}
		if staticObsCount+len(potential) > 0 {
			inCount = staticObsCount + len(potential)
		}
	}

	sort.Slice(observed, func(i, j int) bool { return observed[i].FilePath < observed[j].FilePath })
	sort.Slice(potential, func(i, j int) bool { return potential[i].FilePath < potential[j].FilePath })
	return inCount, outCount, observed, potential, staticEdgesAdded
}

func extractSliceGovernanceBinding(
	ctx context.Context,
	gr *gitRunner,
	commitSHA string,
	isHead bool,
	compID string,
	activePaths []string,
	commitStatuses []commitPathStatus,
) TrajectoryGovernanceBinding {
	blobs, _ := gr.batchReadObjects(ctx, []string{commitSHA + ":.decapod/governance.json"})
	raw := blobs[commitSHA+":.decapod/governance.json"]
	if len(raw) == 0 {
		return TrajectoryGovernanceBinding{
			Status:       "unlinked",
			ProofVerdict: "unlinked",
			Refs:         []string{},
			Disclosure:   fmt.Sprintf("No committed .decapod/governance.json observed at %s (predates single-document governance or unlinked commit). HEAD proof is NEVER projected onto historical slices.", shortSHA(commitSHA)),
		}
	}

	var doc map[string]any
	if err := json.Unmarshal(raw, &doc); err != nil {
		return TrajectoryGovernanceBinding{
			Status:       "unavailable",
			ProofVerdict: "unavailable",
			Refs:         []string{},
			Disclosure:   fmt.Sprintf("Committed .decapod/governance.json at %s could not be parsed.", shortSHA(commitSHA)),
		}
	}

	status := "historical"
	if isHead {
		status = "current"
	}

	changeID := ""
	if ch, ok := doc["change"].(map[string]any); ok {
		changeID = firstNonEmpty(strVal(ch["id"]), strVal(ch["change_id"]))
	}

	checkpointID := ""
	refSet := map[string]bool{}
	var refs []string
	hasEphemeralRef := false
	addRef := func(r string) {
		r = strings.TrimSpace(r)
		if r == "" || refSet[r] || len(refs) >= 16 {
			return
		}
		refSet[r] = true
		refs = append(refs, r)
		if strings.HasPrefix(r, "/tmp/") || strings.HasPrefix(r, "/private/tmp/") {
			hasEphemeralRef = true
		}
	}

	if cps, ok := doc["checkpoints"].([]any); ok && len(cps) > 0 {
		if last, ok := cps[len(cps)-1].(map[string]any); ok {
			checkpointID = strVal(last["id"])
			for _, pr := range toStringSlice(last["proof_refs"]) {
				addRef(pr)
			}
		}
	} else if cpsMap, ok := doc["checkpoints"].(map[string]any); ok {
		keys := make([]string, 0, len(cpsMap))
		for k := range cpsMap {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		if len(keys) > 0 {
			lastKey := keys[len(keys)-1]
			checkpointID = lastKey
			if cm, ok := cpsMap[lastKey].(map[string]any); ok {
				for _, pr := range toStringSlice(cm["proof_refs"]) {
					addRef(pr)
				}
			}
		}
	}

	passedChecks, failedChecks, unavailChecks := 0, 0, 0
	if sections, ok := doc["sections"].(map[string]any); ok {
		if traj, ok := sections["trajectory"].(map[string]any); ok {
			if checks, ok := traj["checks"].([]any); ok {
				for _, ch := range checks {
					st := ""
					switch v := ch.(type) {
					case string:
						st = strings.ToLower(strings.TrimSpace(v))
					case map[string]any:
						st = strings.ToLower(firstNonEmpty(strVal(v["status"]), strVal(v["result"])))
					}
					switch st {
					case "pass", "passed", "verified", "ok":
						passedChecks++
					case "fail", "failed", "error":
						failedChecks++
					case "unavailable", "skipped", "not_run", "unknown":
						unavailChecks++
					}
				}
			}
		}
	}

	openClaimSet := map[string]bool{}
	failedClaims := 0
	collectClaims := func(rawClaims any) {
		switch cl := rawClaims.(type) {
		case map[string]any:
			for cid, v := range cl {
				if cm, ok := v.(map[string]any); ok {
					st := strings.ToLower(strVal(cm["status"]))
					switch st {
					case "failed", "falsified", "rejected":
						failedClaims++
					case "open", "unresolved", "pending", "partial", "":
						openClaimSet[cid] = true
					}
				} else {
					openClaimSet[cid] = true
				}
			}
		case []any:
			for _, v := range cl {
				if cm, ok := v.(map[string]any); ok {
					st := strings.ToLower(strVal(cm["status"]))
					switch st {
					case "failed", "falsified", "rejected":
						failedClaims++
					case "open", "unresolved", "pending", "partial", "":
						if cid := strVal(cm["id"]); cid != "" {
							openClaimSet[cid] = true
						}
					}
				}
			}
		}
	}
	collectClaims(doc["claims"])
	if base, ok := doc["baseline"].(map[string]any); ok {
		collectClaims(base["unresolved"])
	}
	openClaims := sortedKeys(openClaimSet)
	if len(openClaims) > 12 {
		openClaims = openClaims[:12]
	}

	var targetOpenClaims []string
	stem := strings.ToLower(strings.TrimSuffix(path.Base(compID), path.Ext(compID)))
	for _, oc := range openClaims {
		if stem != "" && len(stem) >= 4 && strings.Contains(strings.ToLower(oc), stem) {
			targetOpenClaims = append(targetOpenClaims, oc)
		}
	}

	verdict := "unverified"
	switch {
	case failedChecks > 0 || failedClaims > 0:
		verdict = "failed"
	case passedChecks == 0:
		verdict = "unverified"
	case len(targetOpenClaims) > 0:
		verdict = "open_claims"
	case unavailChecks > 0 || hasEphemeralRef:
		verdict = "partial"
	case len(openClaims) > 0:
		verdict = "partial"
	default:
		verdict = "recorded_unverified"
	}

	addRef(fmt.Sprintf("git:%s:.decapod/governance.json", shortSHA(commitSHA)))
	sort.Strings(refs)

	disc := fmt.Sprintf("Read strictly from committed %s:.decapod/governance.json", shortSHA(commitSHA))
	if changeID != "" {
		disc += fmt.Sprintf(" (change %s", changeID)
		if checkpointID != "" {
			disc += ", checkpoint " + checkpointID
		}
		disc += ")"
	}
	disc += fmt.Sprintf(": %d passed, %d failed, %d unavailable checks.", passedChecks, failedChecks, unavailChecks)
	if failedClaims > 0 {
		disc += fmt.Sprintf(" %d failed/falsified/rejected claim(s) recorded.", failedClaims)
	}
	if verdict == "recorded_unverified" {
		disc += " Committed governance.json is a self-attested commit record, not an independent adjudicator receipt."
	}
	if len(targetOpenClaims) > 0 {
		disc += fmt.Sprintf(" Component-related claim(s) remain open: %s.", strings.Join(targetOpenClaims, ", "))
	} else if len(openClaims) > 0 {
		disc += fmt.Sprintf(" %d unresolved baseline/change claim(s) recorded.", len(openClaims))
	}
	if hasEphemeralRef {
		disc += " Warning: checkpoint proof_refs reference non-portable ephemeral /tmp paths outside Git."
	}
	if !isHead {
		disc += " Historical slice proof is strictly historical-only (never applied as current HEAD proof)."
	} else if len(commitStatuses) == 0 && len(activePaths) > 0 {
		disc += " HEAD governance checkpoint reflects active HEAD change rather than a fresh change to this untouched component."
	}

	return TrajectoryGovernanceBinding{
		Status:            status,
		ProofVerdict:      verdict,
		ChangeID:          changeID,
		CheckpointID:      checkpointID,
		PassedChecks:      passedChecks,
		FailedChecks:      failedChecks,
		UnavailableChecks: unavailChecks,
		OpenClaims:        openClaims,
		Refs:              refs,
		Disclosure:        disc,
	}
}

func buildCoEvolutionTracks(compID string, slices []ComponentTrajectorySlice) ([]TrajectoryCoEvolutionTrack, []TrajectoryCoEvolutionTrack) {
	const (
		maxCoTracks        = 3
		maxUntouchedTracks = 3
	)
	type coSliceAccum struct {
		sliceIdx    int
		commitSHA   string
		shortSHA    string
		ordinalIdx  int
		relation    string
		files       map[string]bool
		evidenceRef string
	}
	type coTrackAccum struct {
		compID          string
		sampleFile      string
		staticSightings int
		nonBirthCount   int
		ifaceChangeHits int
		changedSymHits  int
		newEdgeHits     int
		bySlice         map[int]*coSliceAccum
	}

	coAccums := map[string]*coTrackAccum{}
	staticSightings := map[string]int{}
	staticSampleFile := map[string]string{}

	relPriority := func(r string) int {
		switch r {
		case "static_import":
			return 4
		case "static_type_ref":
			return 3
		case "co_modified_dependent":
			return 2
		case "co_modified_test":
			return 1
		default:
			return 0
		}
	}

	for sIdx, sl := range slices {
		for _, od := range sl.ObservedDependents {
			cid := strings.TrimSpace(od.ComponentID)
			if cid == "" && od.FilePath != "" {
				cid = ComponentIDForPath(od.FilePath)
			}
			if cid == "" || cid == compID {
				continue
			}
			acc := coAccums[cid]
			if acc == nil {
				acc = &coTrackAccum{
					compID:  cid,
					bySlice: map[int]*coSliceAccum{},
				}
				coAccums[cid] = acc
			}
			if od.FilePath != "" && (acc.sampleFile == "" || len(od.FilePath) < len(acc.sampleFile)) {
				acc.sampleFile = od.FilePath
			}
			sc := acc.bySlice[sIdx]
			if sc == nil {
				sc = &coSliceAccum{
					sliceIdx:    sIdx,
					commitSHA:   sl.CommitSHA,
					shortSHA:    sl.ShortSHA,
					ordinalIdx:  sl.OrdinalIndex,
					relation:    od.Relation,
					files:       map[string]bool{},
					evidenceRef: od.EvidenceRef,
				}
				acc.bySlice[sIdx] = sc
				if sl.EventKind != "birth" && sl.EventKind != "genesis_baseline" {
					acc.nonBirthCount++
				}
				if sl.EventKind == "interface_change" {
					acc.ifaceChangeHits++
				}
			} else if relPriority(od.Relation) > relPriority(sc.relation) {
				sc.relation = od.Relation
				if od.EvidenceRef != "" {
					sc.evidenceRef = od.EvidenceRef
				}
			}
			if od.FilePath != "" {
				sc.files[od.FilePath] = true
			}
			if od.Relation == "static_type_ref" {
				acc.changedSymHits++
			}
		}
		for _, se := range sl.StaticEdgesAdded {
			edgePath := strings.TrimSpace(strings.Split(se, "->")[0])
			if colon := strings.LastIndex(edgePath, ":"); colon > 0 {
				if _, err := strconv.Atoi(edgePath[colon+1:]); err == nil {
					edgePath = edgePath[:colon]
				}
			}
			if edgePath == "" {
				continue
			}
			cid := ComponentIDForPath(edgePath)
			if acc := coAccums[cid]; acc != nil {
				acc.newEdgeHits++
			}
		}

		seenStaticInSlice := map[string]bool{}
		for _, pd := range sl.PotentialDependents {
			cid := strings.TrimSpace(pd.ComponentID)
			if cid == "" && pd.FilePath != "" {
				cid = ComponentIDForPath(pd.FilePath)
			}
			if cid == "" || cid == compID {
				continue
			}
			if !seenStaticInSlice[cid] {
				seenStaticInSlice[cid] = true
				staticSightings[cid]++
			}
			if pd.FilePath != "" && (staticSampleFile[cid] == "" || len(pd.FilePath) < len(staticSampleFile[cid])) {
				staticSampleFile[cid] = pd.FilePath
			}
		}
	}

	isTestComp := func(cid string) bool {
		return cid == "tests" || strings.HasPrefix(cid, "tests/")
	}

	coList := make([]TrajectoryCoEvolutionTrack, 0, len(coAccums))
	for cid, acc := range coAccums {
		sliceIdxs := make([]int, 0, len(acc.bySlice))
		for idx := range acc.bySlice {
			sliceIdxs = append(sliceIdxs, idx)
		}
		sort.Ints(sliceIdxs)
		commits := make([]TrajectoryCoEvolutionCommit, 0, len(sliceIdxs))
		for _, idx := range sliceIdxs {
			sc := acc.bySlice[idx]
			commits = append(commits, TrajectoryCoEvolutionCommit{
				SliceIndex:   sc.sliceIdx,
				CommitSHA:    sc.commitSHA,
				ShortSHA:     sc.shortSHA,
				OrdinalIndex: sc.ordinalIdx,
				Relation:     sc.relation,
				FilePaths:    sortedKeys(sc.files),
				EvidenceRef:  sc.evidenceRef,
			})
		}
		coList = append(coList, TrajectoryCoEvolutionTrack{
			ComponentID:     cid,
			SampleFilePath:  acc.sampleFile,
			TrackKind:       "co_modified",
			CoChangeCount:   len(commits),
			StaticSightings: staticSightings[cid],
			Witnessed:       true,
			Commits:         commits,
		})
	}
	isBarrelComp := func(cid string) bool {
		return cid == "src/core" || cid == "repo/root" || cid == "src/error"
	}

	sort.Slice(coList, func(i, j int) bool {
		ci, cj := coList[i].ComponentID, coList[j].ComponentID
		ti, tj := isTestComp(ci), isTestComp(cj)
		if ti != tj {
			return !ti
		}
		bi, bj := isBarrelComp(ci), isBarrelComp(cj)
		if bi != bj {
			return !bi
		}
		ai, aj := coAccums[ci], coAccums[cj]

		if ai.ifaceChangeHits != aj.ifaceChangeHits {
			return ai.ifaceChangeHits > aj.ifaceChangeHits
		}
		if ai.changedSymHits != aj.changedSymHits {
			return ai.changedSymHits > aj.changedSymHits
		}
		if ai.newEdgeHits != aj.newEdgeHits {
			return ai.newEdgeHits > aj.newEdgeHits
		}
		if ai.nonBirthCount != aj.nonBirthCount {
			return ai.nonBirthCount > aj.nonBirthCount
		}
		if coList[i].CoChangeCount != coList[j].CoChangeCount {
			return coList[i].CoChangeCount > coList[j].CoChangeCount
		}
		if coList[i].StaticSightings != coList[j].StaticSightings {
			return coList[i].StaticSightings > coList[j].StaticSightings
		}
		return ci < cj
	})
	if len(coList) > maxCoTracks {
		coList = coList[:maxCoTracks]
	}

	untouchedList := make([]TrajectoryCoEvolutionTrack, 0, len(staticSightings))
	for cid, count := range staticSightings {
		if _, wasCoModified := coAccums[cid]; wasCoModified {
			continue
		}
		untouchedList = append(untouchedList, TrajectoryCoEvolutionTrack{
			ComponentID:     cid,
			SampleFilePath:  staticSampleFile[cid],
			TrackKind:       "untouched_static",
			CoChangeCount:   0,
			StaticSightings: count,
			Witnessed:       false,
			Commits:         []TrajectoryCoEvolutionCommit{},
		})
	}
	sort.Slice(untouchedList, func(i, j int) bool {
		ti, tj := isTestComp(untouchedList[i].ComponentID), isTestComp(untouchedList[j].ComponentID)
		if ti != tj {
			return !ti
		}
		if untouchedList[i].StaticSightings != untouchedList[j].StaticSightings {
			return untouchedList[i].StaticSightings > untouchedList[j].StaticSightings
		}
		return untouchedList[i].ComponentID < untouchedList[j].ComponentID
	})
	if len(untouchedList) > maxUntouchedTracks {
		untouchedList = untouchedList[:maxUntouchedTracks]
	}

	return coList, untouchedList
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}

var _ = bytes.NewReader
