package manifold

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path"
	"path/filepath"
	"slices"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
)

const (
	CodebaseMeshSchemaVersion    = "darkmatter.codebase_mesh.v1"
	CodebaseHistorySchemaVersion = "darkmatter.codebase_history.v1"
	CodebaseOverlaySchemaVersion = "darkmatter.codebase_overlay.v1"
	CodebaseExtractorVersion     = "codebase.mesh.v1"

	maxTreeMeshCacheEntries   = 64
	maxCommitSpineCacheEntry  = 8
	defaultHistoryPageLimit   = 100
	maxHistoryPageLimit       = 250
	overviewSampleTargetCount = 120
)

type DecapodAnchor struct {
	AnchorSHA               string   `json:"anchor_sha"`
	AnchorShortSHA          string   `json:"anchor_short_sha"`
	AnchorTreeSHA           string   `json:"anchor_tree_sha"`
	AnchorDate              string   `json:"anchor_date"`
	AnchorSubject           string   `json:"anchor_subject"`
	Basis                   string   `json:"basis"`
	Confidence              string   `json:"confidence"`
	IsShallow               bool     `json:"is_shallow"`
	HistoryCompleteness     string   `json:"history_completeness"`
	PreDecapodCommitCount   int      `json:"pre_decapod_commit_count"`
	GovernedCommitCount     int      `json:"governed_commit_count"`
	TotalFirstParentCommits int      `json:"total_first_parent_commits"`
	AnchorIndex             int      `json:"anchor_index"`
	MatchedArtifacts        []string `json:"matched_artifacts,omitempty"`
	Disclosure              string   `json:"disclosure"`
}

type CodebaseCommitEntry struct {
	Index     int    `json:"index"`
	SHA       string `json:"sha"`
	ShortSHA  string `json:"short_sha"`
	TreeSHA   string `json:"tree_sha"`
	ParentSHA string `json:"parent_sha,omitempty"`
	Timestamp string `json:"timestamp"`
	Author    string `json:"author"`
	Subject   string `json:"subject"`
	PRNumber  int    `json:"pr_number,omitempty"`
	IsGenesis bool   `json:"is_genesis,omitempty"`
	IsHead    bool   `json:"is_head,omitempty"`
}

type CodebaseHistoryResponse struct {
	SchemaVersion        string                `json:"schema_version"`
	ReadOnly             bool                  `json:"read_only"`
	Repository           string                `json:"repository"`
	RepoScope            string                `json:"repo_scope"`
	DefaultBranch        string                `json:"default_branch"`
	PinnedHeadSHA        string                `json:"pinned_head_sha"`
	Anchor               DecapodAnchor         `json:"anchor"`
	TotalGovernedCommits int                   `json:"total_governed_commits"`
	PageOffset           int                   `json:"page_offset"`
	PageLimit            int                   `json:"page_limit"`
	NextCursor           string                `json:"next_cursor,omitempty"`
	HasMore              bool                  `json:"has_more"`
	Commits              []CodebaseCommitEntry `json:"commits"`
	OverviewSamples      []CodebaseCommitEntry `json:"overview_samples"`
	ComputeMs            float64               `json:"compute_ms"`
}

type CodebaseRevisionMeta struct {
	SHA                string `json:"sha"`
	ShortSHA           string `json:"short_sha"`
	TreeSHA            string `json:"tree_sha"`
	ParentSHA          string `json:"parent_sha,omitempty"`
	Timestamp          string `json:"timestamp"`
	Author             string `json:"author"`
	Subject            string `json:"subject"`
	PRNumber           int    `json:"pr_number,omitempty"`
	Index              int    `json:"index"`
	GovernedCount      int    `json:"governed_count"`
	IsGenesis          bool   `json:"is_genesis"`
	IsHead             bool   `json:"is_head"`
	HistoricalReadOnly bool   `json:"historical_read_only"`
}

type CodebaseComponentNode struct {
	CanonicalID         string   `json:"canonical_id"`
	ID                  string   `json:"id"`
	Path                string   `json:"path"`
	Name                string   `json:"name"`
	Layer               string   `json:"layer"`
	Language            string   `json:"language"`
	FileCount           int      `json:"file_count"`
	SourceBytes         int64    `json:"source_bytes"`
	Interfaces          []string `json:"interfaces,omitempty"`
	Files               []string `json:"files,omitempty"`
	ChangeKind          string   `json:"change_kind"`
	CorrespondenceBasis string   `json:"correspondence_basis,omitempty"`
	RelocatedFrom       []string `json:"relocated_from,omitempty"`
	InCycle             bool     `json:"in_cycle,omitempty"`
	DeltaFiles          int      `json:"delta_files,omitempty"`
	DeltaBytes          int64    `json:"delta_bytes,omitempty"`
}

type CodebaseDependencyEdge struct {
	EdgeID          string   `json:"edge_id"`
	FromCanonicalID string   `json:"from_canonical_id"`
	ToCanonicalID   string   `json:"to_canonical_id"`
	From            string   `json:"from"`
	To              string   `json:"to"`
	EdgeKind        string   `json:"edge_kind"`
	Basis           string   `json:"basis"`
	Weight          int      `json:"weight"`
	ChangeKind      string   `json:"change_kind"`
	InCycle         bool     `json:"in_cycle,omitempty"`
	EvidenceRefs    []string `json:"evidence_refs,omitempty"`
}

type CodebaseCoverageDisclosure struct {
	TotalTreeEntries       int      `json:"total_tree_entries"`
	AnalyzedSourceFiles    int      `json:"analyzed_source_files"`
	ExcludedBinaryFiles    int      `json:"excluded_binary_files"`
	ExcludedVendorFiles    int      `json:"excluded_vendor_files"`
	ExcludedGeneratedFiles int      `json:"excluded_generated_files"`
	SupportedLanguages     []string `json:"supported_languages"`
	UnsupportedLanguages   []string `json:"unsupported_languages,omitempty"`
	EdgeStatus             string   `json:"edge_status"`
	Disclosure             string   `json:"disclosure"`
}

type CodebaseMeshResponse struct {
	SchemaVersion    string                     `json:"schema_version"`
	ExtractorVersion string                     `json:"extractor_version"`
	GeneratedAt      string                     `json:"generated_at"`
	ReadOnly         bool                       `json:"read_only"`
	Repository       string                     `json:"repository"`
	RepoScope        string                     `json:"repo_scope"`
	DefaultBranch    string                     `json:"default_branch"`
	Anchor           DecapodAnchor              `json:"anchor"`
	Revision         CodebaseRevisionMeta       `json:"revision"`
	CompareRevision  *CodebaseRevisionMeta      `json:"compare_revision,omitempty"`
	Components       []CodebaseComponentNode    `json:"components"`
	Edges            []CodebaseDependencyEdge   `json:"edges"`
	Coverage         CodebaseCoverageDisclosure `json:"coverage"`
	CacheHit         bool                       `json:"cache_hit"`
	ComputeMs        float64                    `json:"compute_ms"`
}

type ComponentHistoryResponse struct {
	Repository          string                `json:"repository"`
	ComponentID         string                `json:"component_id"`
	AnchorSHA           string                `json:"anchor_sha"`
	PinnedHeadSHA       string                `json:"pinned_head_sha"`
	IntroducedRev       *CodebaseCommitEntry  `json:"introduced_rev,omitempty"`
	LastTransformedRev  *CodebaseCommitEntry  `json:"last_transformed_rev,omitempty"`
	TransformCount      int                   `json:"transform_count"`
	RecentTransforms    []CodebaseCommitEntry `json:"recent_transforms,omitempty"`
	HistoryCompleteness string                `json:"history_completeness"`
	ComputeMs           float64               `json:"compute_ms"`
}

type CodebaseSourceTaskLink struct {
	Path   string `json:"path"`
	TaskID string `json:"task_id"`
}

type CodebaseGovernanceBinding struct {
	ComponentID         string                   `json:"component_id"`
	Status              string                   `json:"status"`
	RevisionSHA         string                   `json:"revision_sha"`
	IntentSummary       string                   `json:"intent_summary,omitempty"`
	ProofStatus         string                   `json:"proof_status,omitempty"`
	ClaimsCount         int                      `json:"claims_count,omitempty"`
	LinkedTasks         []string                 `json:"linked_tasks,omitempty"`
	RecordedSourceLinks []CodebaseSourceTaskLink `json:"recorded_source_links,omitempty"`
	LinkedSpecs         []string                 `json:"linked_specs,omitempty"`
	ProvenanceNotes     string                   `json:"provenance_notes,omitempty"`
}

type CodebaseOverlayResponse struct {
	SchemaVersion string                      `json:"schema_version"`
	Repository    string                      `json:"repository"`
	RevisionSHA   string                      `json:"revision_sha"`
	IsCurrentHead bool                        `json:"is_current_head"`
	Status        string                      `json:"status"`
	Disclosure    string                      `json:"disclosure"`
	Bindings      []CodebaseGovernanceBinding `json:"bindings"`
	ComputeMs     float64                     `json:"compute_ms"`
}

type treeMeshSnapshot struct {
	TreeSHA    string
	Components []CodebaseComponentNode
	Edges      []CodebaseDependencyEdge
	Coverage   CodebaseCoverageDisclosure
}

type commitSpineCache struct {
	RepoRoot      string
	RepoName      string
	DefaultBranch string
	PinnedHeadSHA string
	Anchor        DecapodAnchor
	AllCommits    []CodebaseCommitEntry
	IndexBySHA    map[string]int
}

type CodebaseHistoryOptions struct {
	RepoRoot      string
	PinnedHeadSHA string
	Cursor        string
	Limit         int
}

type CodebaseMeshOptions struct {
	RepoRoot      string
	Rev           string
	CompareRev    string
	PinnedHeadSHA string
}

type ComponentHistoryOptions struct {
	RepoRoot      string
	ComponentID   string
	PinnedHeadSHA string
}

var (
	codebaseTreeCacheMu  sync.RWMutex
	codebaseTreeCache    = map[string]*treeMeshSnapshot{}
	codebaseTreeCacheOrd []string

	codebaseSpineMu  sync.RWMutex
	codebaseSpineMap = map[string]*commitSpineCache{}
	codebaseSpineOrd []string

	codebaseMeshCacheMu  sync.RWMutex
	codebaseMeshCache    = map[string]CodebaseMeshResponse{}
	codebaseMeshCacheOrd []string

	codebaseOverlayCacheMu  sync.RWMutex
	codebaseOverlayCache    = map[string]CodebaseOverlayResponse{}
	codebaseOverlayCacheOrd []string

	commitSpineSF     SingleflightGroup[*commitSpineCache]
	treeMeshSF        SingleflightGroup[*treeMeshSnapshot]
	codebaseMeshSF    SingleflightGroup[CodebaseMeshResponse]
	codebaseHistorySF SingleflightGroup[CodebaseHistoryResponse]
	codebaseOverlaySF SingleflightGroup[CodebaseOverlayResponse]
)

const (
	maxCodebaseMeshCacheEntries    = 48
	maxCodebaseOverlayCacheEntries = 64
)

func ResetCodebaseCaches() {
	codebaseTreeCacheMu.Lock()
	codebaseTreeCache = map[string]*treeMeshSnapshot{}
	codebaseTreeCacheOrd = nil
	codebaseTreeCacheMu.Unlock()

	codebaseSpineMu.Lock()
	codebaseSpineMap = map[string]*commitSpineCache{}
	codebaseSpineOrd = nil
	codebaseSpineMu.Unlock()

	codebaseMeshCacheMu.Lock()
	codebaseMeshCache = map[string]CodebaseMeshResponse{}
	codebaseMeshCacheOrd = nil
	codebaseMeshCacheMu.Unlock()

	codebaseOverlayCacheMu.Lock()
	codebaseOverlayCache = map[string]CodebaseOverlayResponse{}
	codebaseOverlayCacheOrd = nil
	codebaseOverlayCacheMu.Unlock()

	resetDefaultBranchCache()
	resetComponentDetailCache()
	resetComponentTrajectoryCache()
	resetMetricsCache()
}

func getCachedCodebaseMesh(key string) (CodebaseMeshResponse, bool) {
	codebaseMeshCacheMu.RLock()
	v, ok := codebaseMeshCache[key]
	codebaseMeshCacheMu.RUnlock()
	if !ok {
		return CodebaseMeshResponse{}, false
	}
	v.Components = slices.Clone(v.Components)
	v.Edges = slices.Clone(v.Edges)
	return v, true
}

func putCachedCodebaseMesh(key string, resp CodebaseMeshResponse) {
	stored := resp
	stored.Components = slices.Clone(resp.Components)
	stored.Edges = slices.Clone(resp.Edges)
	codebaseMeshCacheMu.Lock()
	if _, exists := codebaseMeshCache[key]; !exists {
		if len(codebaseMeshCacheOrd) >= maxCodebaseMeshCacheEntries {
			evict := codebaseMeshCacheOrd[0]
			codebaseMeshCacheOrd = codebaseMeshCacheOrd[1:]
			delete(codebaseMeshCache, evict)
		}
		codebaseMeshCacheOrd = append(codebaseMeshCacheOrd, key)
	}
	codebaseMeshCache[key] = stored
	codebaseMeshCacheMu.Unlock()
}

func getCachedCodebaseOverlay(key string) (CodebaseOverlayResponse, bool) {
	codebaseOverlayCacheMu.RLock()
	v, ok := codebaseOverlayCache[key]
	codebaseOverlayCacheMu.RUnlock()
	if !ok {
		return CodebaseOverlayResponse{}, false
	}
	v.Bindings = slices.Clone(v.Bindings)
	return v, true
}

func putCachedCodebaseOverlay(key string, resp CodebaseOverlayResponse) {
	stored := resp
	stored.Bindings = slices.Clone(resp.Bindings)
	codebaseOverlayCacheMu.Lock()
	if _, exists := codebaseOverlayCache[key]; !exists {
		if len(codebaseOverlayCacheOrd) >= maxCodebaseOverlayCacheEntries {
			evict := codebaseOverlayCacheOrd[0]
			codebaseOverlayCacheOrd = codebaseOverlayCacheOrd[1:]
			delete(codebaseOverlayCache, evict)
		}
		codebaseOverlayCacheOrd = append(codebaseOverlayCacheOrd, key)
	}
	codebaseOverlayCache[key] = stored
	codebaseOverlayCacheMu.Unlock()
}

func getCachedTreeMesh(key string) (*treeMeshSnapshot, bool) {
	codebaseTreeCacheMu.RLock()
	defer codebaseTreeCacheMu.RUnlock()
	v, ok := codebaseTreeCache[key]
	return v, ok
}

func putCachedTreeMesh(key string, snap *treeMeshSnapshot) {
	codebaseTreeCacheMu.Lock()
	defer codebaseTreeCacheMu.Unlock()
	if _, exists := codebaseTreeCache[key]; !exists {
		if len(codebaseTreeCacheOrd) >= maxTreeMeshCacheEntries {
			evict := codebaseTreeCacheOrd[0]
			codebaseTreeCacheOrd = codebaseTreeCacheOrd[1:]
			delete(codebaseTreeCache, evict)
		}
		codebaseTreeCacheOrd = append(codebaseTreeCacheOrd, key)
	}
	codebaseTreeCache[key] = snap
}

func getCachedSpine(key string) (*commitSpineCache, bool) {
	codebaseSpineMu.RLock()
	defer codebaseSpineMu.RUnlock()
	v, ok := codebaseSpineMap[key]
	return v, ok
}

func putCachedSpine(key string, sp *commitSpineCache) {
	codebaseSpineMu.Lock()
	defer codebaseSpineMu.Unlock()
	if _, exists := codebaseSpineMap[key]; !exists {
		if len(codebaseSpineOrd) >= maxCommitSpineCacheEntry {
			evict := codebaseSpineOrd[0]
			codebaseSpineOrd = codebaseSpineOrd[1:]
			delete(codebaseSpineMap, evict)
		}
		codebaseSpineOrd = append(codebaseSpineOrd, key)
	}
	codebaseSpineMap[key] = sp
}

func isShallowRepo(gr *gitRunner) bool {
	if gr == nil || gr.paths.CommonDir == "" {
		return false
	}
	_, err := os.Stat(filepath.Join(gr.paths.CommonDir, "shallow"))
	return err == nil
}

func resolveHistoryPin(ctx context.Context, gr *gitRunner, raw, current string) (string, error) {
	ref := strings.TrimSpace(raw)
	if ref == "" || strings.EqualFold(ref, "HEAD") {
		return current, nil
	}
	if !validSHAPattern.MatchString(ref) {
		return "", fmt.Errorf("invalid historical commit %q", ref)
	}
	objects, err := gr.run(ctx, "rev-parse", "--disambiguate="+strings.ToLower(ref))
	if err != nil {
		return "", err
	}
	ids := strings.Fields(string(objects))
	if len(ids) == 0 {
		return "", fmt.Errorf("historical commit %q unavailable", ref)
	}
	if len(ids) != 1 {
		return "", fmt.Errorf("%w: ambiguous historical object %q", ErrWorkspaceAmbiguousRevision, ref)
	}
	kind, err := gr.run(ctx, "cat-file", "-t", ids[0])
	if err != nil {
		return "", err
	}
	if strings.TrimSpace(string(kind)) != "commit" {
		return "", fmt.Errorf("historical object %q is not a commit", ref)
	}
	return ids[0], nil
}

func ResolveDecapodAnchor(ctx context.Context, repoRoot string, pinnedHeadSHA string) (DecapodAnchor, []CodebaseCommitEntry, string, string, string, error) {
	gr := newGitRunner(repoRoot)
	branch, gitRef, headSHA, err := gr.detectDefaultBranch(ctx)
	if err != nil {
		return DecapodAnchor{}, nil, "", "", "", err
	}
	repoName := gr.detectRepoName(ctx)
	headSHA, err = resolveHistoryPin(ctx, gr, pinnedHeadSHA, headSHA)
	if err != nil {
		return DecapodAnchor{}, nil, "", "", "", err
	}
	gitRef = headSHA
	shallow := isShallowRepo(gr)

	const fsep = "\x1f"
	out, err := gr.run(ctx, "log", "--first-parent", "--reverse", "--pretty=format:%H"+fsep+"%T"+fsep+"%P"+fsep+"%cI"+fsep+"%an"+fsep+"%s", gitRef)
	if err != nil {
		return DecapodAnchor{}, nil, "", "", "", err
	}

	var allFP []CodebaseCommitEntry
	fpIndex := map[string]int{}
	scanner := bufio.NewScanner(bytes.NewReader(out))
	scanner.Buffer(make([]byte, 0, 64*1024), 4*1024*1024)
	for scanner.Scan() {
		line := scanner.Text()
		if line == "" {
			continue
		}
		parts := strings.SplitN(line, fsep, 6)
		if len(parts) < 6 {
			continue
		}
		sha := strings.TrimSpace(parts[0])
		parent := ""
		if pf := strings.Fields(parts[2]); len(pf) > 0 {
			parent = pf[0]
		}
		subj := strings.TrimSpace(parts[5])
		fpIndex[sha] = len(allFP)
		allFP = append(allFP, CodebaseCommitEntry{
			Index:     len(allFP),
			SHA:       sha,
			ShortSHA:  shortSHA(sha),
			TreeSHA:   strings.TrimSpace(parts[1]),
			ParentSHA: parent,
			Timestamp: strings.TrimSpace(parts[3]),
			Author:    strings.TrimSpace(parts[4]),
			Subject:   subj,
			PRNumber:  parsePRNumber(subj),
		})
	}
	if len(allFP) == 0 {
		return DecapodAnchor{}, nil, repoName, branch, headSHA, fmt.Errorf("no first-parent commits found at %s", gitRef)
	}

	anchorIdx := -1
	anchorBasis := ""
	var matchedArtifacts []string

	if dotOut, dErr := gr.run(ctx, "log", "--first-parent", "--reverse", "--format=%H", gitRef, "--", ".decapod"); dErr == nil {
		candSHA := ""
		for _, ln := range strings.Split(string(dotOut), "\n") {
			if s := strings.TrimSpace(ln); s != "" {
				candSHA = s
				break
			}
		}
		if idx, ok := fpIndex[candSHA]; ok {
			anchorIdx = idx

			if treeOut, tErr := gr.run(ctx, "ls-tree", "--name-only", candSHA, ".decapod/"); tErr == nil {
				for _, ln := range strings.Split(string(treeOut), "\n") {
					p := strings.TrimSpace(ln)
					if p != "" {
						matchedArtifacts = append(matchedArtifacts, p)
					}
				}
			}
			sort.Strings(matchedArtifacts)
			switch {
			case containsStr(matchedArtifacts, ".decapod/config.toml"):
				anchorBasis = "decapod_config_toml"
			case containsStr(matchedArtifacts, ".decapod/managed"):
				anchorBasis = "decapod_managed_dir"
			case containsStr(matchedArtifacts, ".decapod/OVERRIDE.md"):
				anchorBasis = "decapod_override_md"
			default:
				anchorBasis = "decapod_dir_artifact"
			}
		}
	}

	if epOut, eErr := gr.run(ctx, "log", "--first-parent", "--reverse", "--format=%H", gitRef, "--", "AGENTS.md", "GEMINI.md", "CLAUDE.md", "CODEX.md"); eErr == nil {
		checked := 0
		for _, ln := range strings.Split(string(epOut), "\n") {
			candSHA := strings.TrimSpace(ln)
			if candSHA == "" {
				continue
			}
			checked++
			if checked > 5 {
				break
			}
			idx, ok := fpIndex[candSHA]
			if !ok {
				continue
			}
			if anchorIdx >= 0 && idx >= anchorIdx {
				break
			}
			specs := []string{
				candSHA + ":AGENTS.md",
				candSHA + ":GEMINI.md",
				candSHA + ":CLAUDE.md",
				candSHA + ":CODEX.md",
			}
			blobs, _ := gr.batchReadObjects(ctx, specs)
			var epMatched []string
			for _, sp := range specs {
				raw := blobs[sp]
				if len(raw) == 0 {
					continue
				}
				txt := string(raw)
				hasStrictMarker := strings.Contains(txt, "decapod-release:") || strings.Contains(txt, "decapod-fingerprint:")
				hasLegacyProse := strings.Contains(txt, "Decapod-managed repository") || strings.Contains(txt, "decapod docs ingest")

				if hasStrictMarker || (anchorIdx < 0 && hasLegacyProse) {
					epMatched = append(epMatched, strings.TrimPrefix(sp, candSHA+":"))
				}
			}
			if len(epMatched) > 0 {
				sort.Strings(epMatched)
				anchorIdx = idx
				anchorBasis = "decapod_entrypoint_marker"
				matchedArtifacts = epMatched
				break
			}
		}
	}

	var anchor DecapodAnchor
	var governed []CodebaseCommitEntry
	if anchorIdx < 0 {

		first := allFP[0]
		completeness := "missing_governed_genesis"
		if shallow {
			completeness = "shallow"
		}
		anchor = DecapodAnchor{
			AnchorSHA:               first.SHA,
			AnchorShortSHA:          first.ShortSHA,
			AnchorTreeSHA:           first.TreeSHA,
			AnchorDate:              first.Timestamp,
			AnchorSubject:           first.Subject,
			Basis:                   "missing_governed_genesis",
			Confidence:              "missing_governed_genesis",
			IsShallow:               shallow,
			HistoryCompleteness:     completeness,
			PreDecapodCommitCount:   0,
			GovernedCommitCount:     len(allFP),
			TotalFirstParentCommits: len(allFP),
			AnchorIndex:             0,
			Disclosure:              "No verifiable Decapod init or managed governance artifact found in reachable accepted first-parent history; displaying earliest observable commit as read-only codebase baseline.",
		}
		governed = make([]CodebaseCommitEntry, len(allFP))
		copy(governed, allFP)
	} else {
		ac := allFP[anchorIdx]
		confidence := "verifiable_init"
		completeness := "complete"
		disclosure := fmt.Sprintf("Earliest verifiable Decapod-governed state resolved at %s (%s). %d pre-Decapod commits lie outside the default governed interval; preexisting code at genesis is labeled baseline.", ac.ShortSHA, anchorBasis, anchorIdx)
		if shallow {
			completeness = "shallow"
			if anchorIdx == 0 {
				confidence = "earliest_observable_state"
				disclosure = fmt.Sprintf("Shallow Git clone detected: earliest observable Decapod state at %s (%s) may not be original governed genesis.", ac.ShortSHA, anchorBasis)
			} else {
				disclosure = fmt.Sprintf("Shallow Git clone detected, but verifiable Decapod genesis was found at %s (%s) after %d pre-Decapod commits.", ac.ShortSHA, anchorBasis, anchorIdx)
			}
		}
		anchor = DecapodAnchor{
			AnchorSHA:               ac.SHA,
			AnchorShortSHA:          ac.ShortSHA,
			AnchorTreeSHA:           ac.TreeSHA,
			AnchorDate:              ac.Timestamp,
			AnchorSubject:           ac.Subject,
			Basis:                   anchorBasis,
			Confidence:              confidence,
			IsShallow:               shallow,
			HistoryCompleteness:     completeness,
			PreDecapodCommitCount:   anchorIdx,
			GovernedCommitCount:     len(allFP) - anchorIdx,
			TotalFirstParentCommits: len(allFP),
			AnchorIndex:             anchorIdx,
			MatchedArtifacts:        matchedArtifacts,
			Disclosure:              disclosure,
		}
		governed = make([]CodebaseCommitEntry, len(allFP)-anchorIdx)
		for i := anchorIdx; i < len(allFP); i++ {
			c := allFP[i]
			c.Index = i - anchorIdx
			c.IsGenesis = (i == anchorIdx)
			c.IsHead = (i == len(allFP)-1)
			governed[i-anchorIdx] = c
		}
	}
	if len(governed) > 0 {
		governed[0].IsGenesis = true
		governed[len(governed)-1].IsHead = true
	}
	return anchor, governed, repoName, branch, headSHA, nil
}

func containsStr(list []string, target string) bool {
	for _, s := range list {
		if s == target {
			return true
		}
	}
	return false
}

type diskCommitSpine struct {
	RepoName      string                `json:"repo_name"`
	DefaultBranch string                `json:"default_branch"`
	PinnedHeadSHA string                `json:"pinned_head_sha"`
	Anchor        DecapodAnchor         `json:"anchor"`
	AllCommits    []CodebaseCommitEntry `json:"all_commits"`
}

func loadCommitSpine(ctx context.Context, repoRoot, pinnedHeadSHA string) (*commitSpineCache, error) {
	gr := newGitRunner(repoRoot)
	_, _, detectedHead, err := gr.detectDefaultBranch(ctx)
	if err != nil {
		return nil, err
	}
	effectiveHead, err := resolveHistoryPin(ctx, gr, pinnedHeadSHA, detectedHead)
	if err != nil {
		return nil, err
	}

	absRoot, _ := filepath.Abs(repoRoot)
	key := absRoot + "|" + effectiveHead
	if hit, ok := getCachedSpine(key); ok {
		return hit, nil
	}

	shallow := isShallowRepo(gr)
	diskKey := fmt.Sprintf("schema=%s|head=%s|shallow=%t", CodebaseHistorySchemaVersion, effectiveHead, shallow)

	sp, sfErr, _ := commitSpineSF.Do(key, func() (*commitSpineCache, error) {
		if hit, ok := getCachedSpine(key); ok {
			return hit, nil
		}
		var disk diskCommitSpine
		if GetDiskCacheJSON(absRoot, "commit_spine", diskKey, &disk) && disk.PinnedHeadSHA == effectiveHead && len(disk.AllCommits) > 0 {
			idxBySHA := make(map[string]int, len(disk.AllCommits))
			for i, c := range disk.AllCommits {
				idxBySHA[c.SHA] = i
			}
			loaded := &commitSpineCache{
				RepoRoot:      absRoot,
				RepoName:      disk.RepoName,
				DefaultBranch: disk.DefaultBranch,
				PinnedHeadSHA: disk.PinnedHeadSHA,
				Anchor:        disk.Anchor,
				AllCommits:    disk.AllCommits,
				IndexBySHA:    idxBySHA,
			}
			putCachedSpine(key, loaded)
			return loaded, nil
		}

		anchor, governed, repoName, branch, headSHA, err := ResolveDecapodAnchor(ctx, repoRoot, effectiveHead)
		if err != nil {
			return nil, err
		}
		idxBySHA := make(map[string]int, len(governed))
		for i, c := range governed {
			idxBySHA[c.SHA] = i
		}
		built := &commitSpineCache{
			RepoRoot:      absRoot,
			RepoName:      repoName,
			DefaultBranch: branch,
			PinnedHeadSHA: headSHA,
			Anchor:        anchor,
			AllCommits:    governed,
			IndexBySHA:    idxBySHA,
		}
		putCachedSpine(key, built)
		_ = PutDiskCacheJSON(absRoot, "commit_spine", diskKey, diskCommitSpine{
			RepoName:      built.RepoName,
			DefaultBranch: built.DefaultBranch,
			PinnedHeadSHA: built.PinnedHeadSHA,
			Anchor:        built.Anchor,
			AllCommits:    built.AllCommits,
		})
		return built, nil
	})
	if sfErr != nil {
		return nil, sfErr
	}
	return sp, nil
}

func BuildCodebaseHistory(ctx context.Context, opts CodebaseHistoryOptions) (CodebaseHistoryResponse, error) {
	t0 := time.Now()
	sp, err := loadCommitSpine(ctx, opts.RepoRoot, opts.PinnedHeadSHA)
	if err != nil {
		return CodebaseHistoryResponse{}, err
	}

	limit := opts.Limit
	if limit <= 0 {
		limit = defaultHistoryPageLimit
	}
	if limit > maxHistoryPageLimit {
		limit = maxHistoryPageLimit
	}
	headTreeSHA := ""
	if len(sp.AllCommits) > 0 {
		headTreeSHA = sp.AllCommits[len(sp.AllCommits)-1].TreeSHA
	}
	cursorStr := strings.TrimSpace(opts.Cursor)
	diskKey := fmt.Sprintf("schema=%s|head=%s|tree=%s|cur=%s|lim=%d",
		CodebaseHistorySchemaVersion, sp.PinnedHeadSHA, headTreeSHA, cursorStr, limit)
	sfKey := sp.RepoRoot + "|" + diskKey

	var diskHit CodebaseHistoryResponse
	if GetDiskCacheJSON(sp.RepoRoot, "codebase_history", diskKey, &diskHit) && diskHit.SchemaVersion == CodebaseHistorySchemaVersion && diskHit.PinnedHeadSHA == sp.PinnedHeadSHA {
		diskHit.ComputeMs = float64(time.Since(t0).Microseconds()) / 1000.0
		return diskHit, nil
	}

	resp, sfErr, _ := codebaseHistorySF.Do(sfKey, func() (CodebaseHistoryResponse, error) {
		var cached CodebaseHistoryResponse
		if GetDiskCacheJSON(sp.RepoRoot, "codebase_history", diskKey, &cached) && cached.SchemaVersion == CodebaseHistorySchemaVersion && cached.PinnedHeadSHA == sp.PinnedHeadSHA {
			return cached, nil
		}
		built, bErr := buildCodebaseHistoryFromSpine(ctx, opts.RepoRoot, sp, cursorStr, limit, t0)
		if bErr != nil {
			return CodebaseHistoryResponse{}, bErr
		}
		_ = PutDiskCacheJSON(sp.RepoRoot, "codebase_history", diskKey, built)
		return built, nil
	})
	if sfErr != nil {
		return CodebaseHistoryResponse{}, sfErr
	}
	resp.ComputeMs = float64(time.Since(t0).Microseconds()) / 1000.0
	return resp, nil
}

func buildCodebaseHistoryFromSpine(ctx context.Context, repoRoot string, sp *commitSpineCache, cur string, limit int, t0 time.Time) (CodebaseHistoryResponse, error) {
	total := len(sp.AllCommits)
	offset := 0
	if cur != "" {
		if n, nErr := strconv.Atoi(cur); nErr == nil && n >= 0 {
			offset = n
		} else {
			if !validSHAPattern.MatchString(cur) {
				return CodebaseHistoryResponse{}, fmt.Errorf("invalid history cursor")
			}
			full, err := resolveHistoryPin(ctx, newGitRunner(repoRoot), cur, sp.PinnedHeadSHA)
			if err != nil {
				return CodebaseHistoryResponse{}, err
			}
			idx, ok := sp.IndexBySHA[full]
			if !ok {
				return CodebaseHistoryResponse{}, fmt.Errorf("history cursor outside selected history")
			}
			offset = idx
		}
	}
	if offset > total {
		offset = total
	}
	end := offset + limit
	if end > total {
		end = total
	}
	page := make([]CodebaseCommitEntry, end-offset)
	copy(page, sp.AllCommits[offset:end])

	nextCursor := ""
	hasMore := end < total
	if hasMore {
		nextCursor = strconv.Itoa(end)
	}

	var samples []CodebaseCommitEntry
	if total <= overviewSampleTargetCount {
		samples = make([]CodebaseCommitEntry, total)
		copy(samples, sp.AllCommits)
	} else {
		samples = make([]CodebaseCommitEntry, 0, overviewSampleTargetCount)
		step := float64(total-1) / float64(overviewSampleTargetCount-1)
		seen := map[int]bool{}
		for i := 0; i < overviewSampleTargetCount; i++ {
			idx := int(float64(i)*step + 0.5)
			if idx >= total {
				idx = total - 1
			}
			if !seen[idx] {
				seen[idx] = true
				samples = append(samples, sp.AllCommits[idx])
			}
		}
	}

	return CodebaseHistoryResponse{
		SchemaVersion:        CodebaseHistorySchemaVersion,
		ReadOnly:             true,
		Repository:           sp.RepoName,
		RepoScope:            sp.RepoName,
		DefaultBranch:        sp.DefaultBranch,
		PinnedHeadSHA:        sp.PinnedHeadSHA,
		Anchor:               sp.Anchor,
		TotalGovernedCommits: total,
		PageOffset:           offset,
		PageLimit:            limit,
		NextCursor:           nextCursor,
		HasMore:              hasMore,
		Commits:              page,
		OverviewSamples:      samples,
		ComputeMs:            float64(time.Since(t0).Microseconds()) / 1000.0,
	}, nil
}

func isExcludedVendorPath(p string) bool {
	low := strings.ToLower(p)
	return strings.Contains(low, "node_modules/") ||
		strings.Contains(low, "/vendor/") ||
		strings.HasPrefix(low, "vendor/") ||
		strings.Contains(low, "/target/") ||
		strings.HasPrefix(low, "target/") ||
		strings.Contains(low, "/dist/") ||
		strings.HasPrefix(low, "dist/") ||
		strings.Contains(low, "/.git/")
}

func isExcludedGeneratedPath(p string) bool {
	low := strings.ToLower(p)
	base := path.Base(low)
	return base == "package-lock.json" ||
		base == "cargo.lock" ||
		base == "yarn.lock" ||
		base == "pnpm-lock.yaml" ||
		base == "go.sum" ||
		strings.HasSuffix(low, ".min.js") ||
		strings.HasSuffix(low, ".min.css") ||
		strings.HasSuffix(low, ".pb.go") ||
		strings.HasPrefix(low, ".decapod/data/") ||
		strings.HasPrefix(low, ".decapod/workspaces/")
}

func isLikelyBinaryExt(p string) bool {
	ext := strings.ToLower(path.Ext(p))
	switch ext {
	case ".png", ".jpg", ".jpeg", ".gif", ".webp", ".ico", ".svg", ".pdf",
		".woff", ".woff2", ".ttf", ".otf", ".eot",
		".zip", ".tar", ".gz", ".bz2", ".xz", ".7z", ".wasm",
		".db", ".sqlite", ".sqlite3", ".bin", ".exe", ".dylib", ".so", ".a", ".o",
		".mp4", ".mov", ".mp3", ".wav":
		return true
	default:
		return false
	}
}

func buildPureTreeMesh(ctx context.Context, gr *gitRunner, repoScope, commitSHA, treeSHA string) (*treeMeshSnapshot, bool, error) {
	cacheKey := repoScope + "|" + treeSHA + "|" + CodebaseExtractorVersion
	if hit, ok := getCachedTreeMesh(cacheKey); ok {
		return hit, true, nil
	}
	diskKey := fmt.Sprintf("ext=%s|scope=%s|tree=%s", CodebaseExtractorVersion, repoScope, treeSHA)
	var fromCache bool
	snap, err, shared := treeMeshSF.Do(cacheKey, func() (*treeMeshSnapshot, error) {
		if hit, ok := getCachedTreeMesh(cacheKey); ok {
			fromCache = true
			return hit, nil
		}
		var diskSnap treeMeshSnapshot
		if gr != nil && GetDiskCacheJSON(gr.repoRoot, "tree_mesh", diskKey, &diskSnap) && diskSnap.TreeSHA == treeSHA {
			loaded := &diskSnap
			putCachedTreeMesh(cacheKey, loaded)
			fromCache = true
			return loaded, nil
		}
		built, bErr := buildPureTreeMeshUncached(ctx, gr, repoScope, commitSHA, treeSHA)
		if bErr != nil {
			return nil, bErr
		}
		putCachedTreeMesh(cacheKey, built)
		if gr != nil {
			_ = PutDiskCacheJSON(gr.repoRoot, "tree_mesh", diskKey, built)
		}
		return built, nil
	})
	if err != nil {
		return nil, false, err
	}
	return snap, fromCache || shared, nil
}

func buildPureTreeMeshUncached(ctx context.Context, gr *gitRunner, repoScope, commitSHA, treeSHA string) (*treeMeshSnapshot, error) {
	entries, err := gr.listTreeAtCommit(ctx, commitSHA)
	if err != nil {
		return nil, err
	}

	var analyzed []treeEntry
	exclBinary := 0
	exclVendor := 0
	exclGen := 0

	type compAcc struct {
		id         string
		files      []string
		interfaces []string
		bytes      int64
		langCounts map[string]int
	}
	accMap := map[string]*compAcc{}

	for _, te := range entries {
		if isExcludedVendorPath(te.Path) {
			exclVendor++
			continue
		}
		if isExcludedGeneratedPath(te.Path) {
			exclGen++
			continue
		}
		if isLikelyBinaryExt(te.Path) {
			exclBinary++
			continue
		}
		analyzed = append(analyzed, te)

		cid := ComponentIDForPath(te.Path)
		acc := accMap[cid]
		if acc == nil {
			acc = &compAcc{id: cid, langCounts: map[string]int{}}
			accMap[cid] = acc
		}
		acc.files = append(acc.files, te.Path)
		acc.bytes += te.Size
		lang := DetectLanguage(te.Path)
		if lang != "" {
			acc.langCounts[lang]++
		}
		if IsContractFile(te.Path) {
			acc.interfaces = append(acc.interfaces, te.Path)
		}
	}

	compSet := make(map[string]bool, len(accMap))
	compIDs := make([]string, 0, len(accMap))
	for cid := range accMap {
		compSet[cid] = true
		compIDs = append(compIDs, cid)
	}
	sort.Strings(compIDs)

	rawEdges, _, extCov, _ := extractRecordedEdges(ctx, gr, commitSHA, analyzed, compSet)

	outAdj := map[string][]string{}
	for _, ed := range rawEdges {
		if ed.From != ed.To {
			outAdj[ed.From] = append(outAdj[ed.From], ed.To)
		}
	}
	sccIDByNode := detectDirectedCycleNodes(compIDs, outAdj)

	nodes := make([]CodebaseComponentNode, 0, len(compIDs))
	for _, cid := range compIDs {
		acc := accMap[cid]
		sort.Strings(acc.files)
		sort.Strings(acc.interfaces)
		domLang := "other"
		domCnt := -1
		for l, c := range acc.langCounts {
			if c > domCnt || (c == domCnt && l < domLang) {
				domLang = l
				domCnt = c
			}
		}
		topFiles := acc.files
		if len(topFiles) > 16 {
			topFiles = topFiles[:16]
		}
		ifaces := acc.interfaces
		if len(ifaces) > 12 {
			ifaces = ifaces[:12]
		}
		nodes = append(nodes, CodebaseComponentNode{
			CanonicalID: fmt.Sprintf("%s::codebase_component::%s", repoScope, cid),
			ID:          cid,
			Path:        cid,
			Name:        ComponentLabel(cid),
			Layer:       ClassifyLayer(cid),
			Language:    domLang,
			FileCount:   len(acc.files),
			SourceBytes: acc.bytes,
			Interfaces:  ifaces,
			Files:       topFiles,
			ChangeKind:  "unchanged",
			InCycle:     sccIDByNode[cid] > 0,
		})
	}

	edges := make([]CodebaseDependencyEdge, 0, len(rawEdges))
	for _, ed := range rawEdges {
		if !compSet[ed.From] || !compSet[ed.To] || ed.From == ed.To {
			continue
		}
		basis := "validated_ref"
		switch ed.Kind {
		case "import":
			basis = "explicit_fk"
		case "contract", "schema":
			basis = "validated_ref"
		case "spec_ref":
			basis = "recorded_assertion"
		}
		inCyc := sccIDByNode[ed.From] > 0 && sccIDByNode[ed.From] == sccIDByNode[ed.To]
		edges = append(edges, CodebaseDependencyEdge{
			EdgeID:          fmt.Sprintf("cb:%s->%s:%s", ed.From, ed.To, ed.Kind),
			FromCanonicalID: fmt.Sprintf("%s::codebase_component::%s", repoScope, ed.From),
			ToCanonicalID:   fmt.Sprintf("%s::codebase_component::%s", repoScope, ed.To),
			From:            ed.From,
			To:              ed.To,
			EdgeKind:        ed.Kind,
			Basis:           basis,
			Weight:          maxInt(1, ed.EvidenceCount),
			ChangeKind:      "unchanged",
			InCycle:         inCyc,
			EvidenceRefs:    ed.EvidenceSample,
		})
	}
	sort.Slice(edges, func(i, j int) bool {
		return edges[i].EdgeID < edges[j].EdgeID
	})

	cov := CodebaseCoverageDisclosure{
		TotalTreeEntries:       len(entries),
		AnalyzedSourceFiles:    len(analyzed),
		ExcludedBinaryFiles:    exclBinary,
		ExcludedVendorFiles:    exclVendor,
		ExcludedGeneratedFiles: exclGen,
		SupportedLanguages:     extCov.SupportedLanguages,
		UnsupportedLanguages:   extCov.UnsupportedLanguages,
		EdgeStatus:             extCov.EdgeStatus,
		Disclosure:             extCov.Disclosure,
	}

	snap := &treeMeshSnapshot{
		TreeSHA:    treeSHA,
		Components: nodes,
		Edges:      edges,
		Coverage:   cov,
	}
	return snap, nil
}

func detectDirectedCycleNodes(ids []string, outAdj map[string][]string) map[string]int {

	idx := 0
	indices := map[string]int{}
	low := map[string]int{}
	onStack := map[string]bool{}
	var stack []string
	sccIDByNode := map[string]int{}
	nextSCCID := 1

	type frame struct {
		v string
		i int
	}
	for _, root := range ids {
		if _, seen := indices[root]; seen {
			continue
		}
		indices[root] = idx
		low[root] = idx
		idx++
		stack = append(stack, root)
		onStack[root] = true
		call := []frame{{v: root, i: 0}}

		for len(call) > 0 {
			f := &call[len(call)-1]
			nbrs := outAdj[f.v]
			if f.i < len(nbrs) {
				w := nbrs[f.i]
				f.i++
				if _, seen := indices[w]; !seen {
					indices[w] = idx
					low[w] = idx
					idx++
					stack = append(stack, w)
					onStack[w] = true
					call = append(call, frame{v: w, i: 0})
				} else if onStack[w] {
					if indices[w] < low[f.v] {
						low[f.v] = indices[w]
					}
				}
			} else {
				v := f.v
				call = call[:len(call)-1]
				if len(call) > 0 {
					p := call[len(call)-1].v
					if low[v] < low[p] {
						low[p] = low[v]
					}
				}
				if low[v] == indices[v] {
					var comp []string
					for {
						w := stack[len(stack)-1]
						stack = stack[:len(stack)-1]
						onStack[w] = false
						comp = append(comp, w)
						if w == v {
							break
						}
					}
					if len(comp) >= 2 {
						sccID := nextSCCID
						nextSCCID++
						for _, m := range comp {
							sccIDByNode[m] = sccID
						}
					}
				}
			}
		}
	}
	return sccIDByNode
}

func BuildCodebaseMesh(ctx context.Context, opts CodebaseMeshOptions) (CodebaseMeshResponse, error) {
	t0 := time.Now()
	sp, err := loadCommitSpine(ctx, opts.RepoRoot, opts.PinnedHeadSHA)
	if err != nil {
		return CodebaseMeshResponse{}, err
	}
	gr := newGitRunner(opts.RepoRoot)

	resolveCommit := func(ref string) (CodebaseCommitEntry, bool, error) {
		r := strings.TrimSpace(ref)
		if r == "" || strings.EqualFold(r, "HEAD") {
			c := sp.AllCommits[len(sp.AllCommits)-1]
			return c, true, nil
		}
		if strings.EqualFold(r, "genesis") || strings.EqualFold(r, "anchor") {
			c := sp.AllCommits[0]
			return c, true, nil
		}
		if idx, ok := sp.IndexBySHA[r]; ok {
			return sp.AllCommits[idx], true, nil
		}
		r, err := resolveHistoryPin(ctx, gr, r, sp.PinnedHeadSHA)
		if err != nil {
			return CodebaseCommitEntry{}, false, err
		}
		if idx, ok := sp.IndexBySHA[r]; ok {
			return sp.AllCommits[idx], true, nil
		}
		metaOut, mErr := gr.run(ctx, "show", "-s", "--pretty=format:%H\x1f%T\x1f%P\x1f%cI\x1f%an\x1f%s", r)
		if mErr != nil {
			return CodebaseCommitEntry{}, false, mErr
		}
		parts := strings.SplitN(strings.TrimSpace(string(metaOut)), "\x1f", 6)
		if len(parts) < 6 {
			return CodebaseCommitEntry{}, false, fmt.Errorf("unable to parse commit metadata for %s", r)
		}
		sha := strings.TrimSpace(parts[0])
		if idx, ok := sp.IndexBySHA[sha]; ok {
			return sp.AllCommits[idx], true, nil
		}
		parent := ""
		if pf := strings.Fields(parts[2]); len(pf) > 0 {
			parent = pf[0]
		}
		subj := strings.TrimSpace(parts[5])
		return CodebaseCommitEntry{
			Index:     -1,
			SHA:       sha,
			ShortSHA:  shortSHA(sha),
			TreeSHA:   strings.TrimSpace(parts[1]),
			ParentSHA: parent,
			Timestamp: strings.TrimSpace(parts[3]),
			Author:    strings.TrimSpace(parts[4]),
			Subject:   subj,
			PRNumber:  parsePRNumber(subj),
		}, false, nil
	}

	targetCommit, _, err := resolveCommit(opts.Rev)
	if err != nil {
		return CodebaseMeshResponse{}, err
	}

	compareRef := strings.TrimSpace(opts.CompareRev)
	var baseCommit CodebaseCommitEntry
	hasCompare := false
	if compareRef != "" {
		bc, _, cErr := resolveCommit(compareRef)
		if cErr != nil {
			return CodebaseMeshResponse{}, cErr
		}
		baseCommit = bc
		hasCompare = true
	}

	compareKey := ""
	if hasCompare {
		compareKey = baseCommit.SHA + ":" + baseCommit.TreeSHA
	}
	diskKey := fmt.Sprintf("schema=%s|ext=%s|head=%s|target=%s|tree=%s|cmp=%s",
		CodebaseMeshSchemaVersion, CodebaseExtractorVersion, sp.PinnedHeadSHA, targetCommit.SHA, targetCommit.TreeSHA, compareKey)
	ramKey := sp.RepoRoot + "|" + diskKey

	if cached, ok := getCachedCodebaseMesh(ramKey); ok {
		cached.CacheHit = true
		cached.ComputeMs = float64(time.Since(t0).Microseconds()) / 1000.0
		return cached, nil
	}

	resp, sfErr, shared := codebaseMeshSF.Do(ramKey, func() (CodebaseMeshResponse, error) {
		if cached, ok := getCachedCodebaseMesh(ramKey); ok {
			cached.CacheHit = true
			return cached, nil
		}
		var diskResp CodebaseMeshResponse
		if GetDiskCacheJSON(sp.RepoRoot, "codebase_mesh", diskKey, &diskResp) &&
			diskResp.SchemaVersion == CodebaseMeshSchemaVersion &&
			diskResp.ExtractorVersion == CodebaseExtractorVersion &&
			diskResp.Revision.SHA == targetCommit.SHA &&
			diskResp.Revision.TreeSHA == targetCommit.TreeSHA {
			diskResp.CacheHit = true
			putCachedCodebaseMesh(ramKey, diskResp)
			return diskResp, nil
		}

		targetSnap, cacheHit, err := buildPureTreeMesh(ctx, gr, sp.RepoName, targetCommit.SHA, targetCommit.TreeSHA)
		if err != nil {
			return CodebaseMeshResponse{}, err
		}

		comps := make([]CodebaseComponentNode, len(targetSnap.Components))
		copy(comps, targetSnap.Components)
		edges := make([]CodebaseDependencyEdge, len(targetSnap.Edges))
		copy(edges, targetSnap.Edges)

		revMeta := CodebaseRevisionMeta{
			SHA:                targetCommit.SHA,
			ShortSHA:           targetCommit.ShortSHA,
			TreeSHA:            targetCommit.TreeSHA,
			ParentSHA:          targetCommit.ParentSHA,
			Timestamp:          targetCommit.Timestamp,
			Author:             targetCommit.Author,
			Subject:            targetCommit.Subject,
			PRNumber:           targetCommit.PRNumber,
			Index:              targetCommit.Index,
			GovernedCount:      len(sp.AllCommits),
			IsGenesis:          targetCommit.SHA == sp.Anchor.AnchorSHA,
			IsHead:             targetCommit.SHA == sp.PinnedHeadSHA,
			HistoricalReadOnly: targetCommit.SHA != sp.PinnedHeadSHA,
		}

		var compareMeta *CodebaseRevisionMeta
		if hasCompare {
			baseSnap, _, bErr := buildPureTreeMesh(ctx, gr, sp.RepoName, baseCommit.SHA, baseCommit.TreeSHA)
			if bErr != nil {
				return CodebaseMeshResponse{}, bErr
			}
			cm := CodebaseRevisionMeta{
				SHA:                baseCommit.SHA,
				ShortSHA:           baseCommit.ShortSHA,
				TreeSHA:            baseCommit.TreeSHA,
				ParentSHA:          baseCommit.ParentSHA,
				Timestamp:          baseCommit.Timestamp,
				Author:             baseCommit.Author,
				Subject:            baseCommit.Subject,
				PRNumber:           baseCommit.PRNumber,
				Index:              baseCommit.Index,
				GovernedCount:      len(sp.AllCommits),
				IsGenesis:          baseCommit.SHA == sp.Anchor.AnchorSHA,
				IsHead:             baseCommit.SHA == sp.PinnedHeadSHA,
				HistoricalReadOnly: baseCommit.SHA != sp.PinnedHeadSHA,
			}
			compareMeta = &cm
			comps, edges = applyStructuralDiff(ctx, gr, baseCommit.SHA, targetCommit.SHA, baseSnap, comps, edges, true)
		} else if revMeta.IsGenesis {
			for i := range comps {
				comps[i].ChangeKind = "baseline"
				comps[i].CorrespondenceBasis = "genesis_baseline"
			}
			for i := range edges {
				edges[i].ChangeKind = "baseline"
			}
		} else if targetCommit.ParentSHA != "" {
			parentTreeOut, pErr := gr.run(ctx, "rev-parse", targetCommit.ParentSHA+"^{tree}")
			if pErr == nil {
				parentTreeSHA := strings.TrimSpace(string(parentTreeOut))
				if parentSnap, _, bErr := buildPureTreeMesh(ctx, gr, sp.RepoName, targetCommit.ParentSHA, parentTreeSHA); bErr == nil {
					comps, edges = applyStructuralDiff(ctx, gr, targetCommit.ParentSHA, targetCommit.SHA, parentSnap, comps, edges, false)
				}
			}
		}

		built := CodebaseMeshResponse{
			SchemaVersion:    CodebaseMeshSchemaVersion,
			ExtractorVersion: CodebaseExtractorVersion,
			GeneratedAt:      time.Now().UTC().Format(time.RFC3339),
			ReadOnly:         true,
			Repository:       sp.RepoName,
			RepoScope:        sp.RepoName,
			DefaultBranch:    sp.DefaultBranch,
			Anchor:           sp.Anchor,
			Revision:         revMeta,
			CompareRevision:  compareMeta,
			Components:       comps,
			Edges:            edges,
			Coverage:         targetSnap.Coverage,
			CacheHit:         cacheHit,
			ComputeMs:        float64(time.Since(t0).Microseconds()) / 1000.0,
		}
		putCachedCodebaseMesh(ramKey, built)
		_ = PutDiskCacheJSON(sp.RepoRoot, "codebase_mesh", diskKey, built)
		return built, nil
	})
	if sfErr != nil {
		return CodebaseMeshResponse{}, sfErr
	}
	if shared {
		resp.CacheHit = true
	}
	resp.Components = slices.Clone(resp.Components)
	resp.Edges = slices.Clone(resp.Edges)
	resp.ComputeMs = float64(time.Since(t0).Microseconds()) / 1000.0
	return resp, nil
}

func applyStructuralDiff(
	ctx context.Context,
	gr *gitRunner,
	baseSHA, targetSHA string,
	baseSnap *treeMeshSnapshot,
	targetComps []CodebaseComponentNode,
	targetEdges []CodebaseDependencyEdge,
	includeRemovedGhosts bool,
) ([]CodebaseComponentNode, []CodebaseDependencyEdge) {
	baseByID := make(map[string]CodebaseComponentNode, len(baseSnap.Components))
	for _, c := range baseSnap.Components {
		baseByID[c.ID] = c
	}
	targetByID := make(map[string]int, len(targetComps))
	for i, c := range targetComps {
		targetByID[c.ID] = i
	}

	diffOut, _ := gr.run(ctx, "diff", "--name-status", "-M", baseSHA, targetSHA)
	modifiedComps := map[string]bool{}
	renameFromTo := map[string]map[string]bool{}
	renameToFrom := map[string]map[string]bool{}
	var diffInspectPaths []string

	for _, ln := range strings.Split(string(diffOut), "\n") {
		if strings.TrimSpace(ln) == "" {
			continue
		}
		cols := strings.Split(ln, "\t")
		if len(cols) < 2 {
			continue
		}
		status := cols[0]
		if strings.HasPrefix(status, "R") && len(cols) >= 3 {
			oldC := ComponentIDForPath(cols[1])
			newC := ComponentIDForPath(cols[2])
			modifiedComps[newC] = true
			if oldC != newC {
				if renameFromTo[oldC] == nil {
					renameFromTo[oldC] = map[string]bool{}
				}
				renameFromTo[oldC][newC] = true
				if renameToFrom[newC] == nil {
					renameToFrom[newC] = map[string]bool{}
				}
				renameToFrom[newC][oldC] = true
			}
		} else {
			p := cols[1]
			c := ComponentIDForPath(p)
			modifiedComps[c] = true
			if len(diffInspectPaths) < 16 {
				lang := DetectLanguage(p)
				if lang == "go" || lang == "rust" || lang == "typescript" || lang == "javascript" {
					diffInspectPaths = append(diffInspectPaths, p)
				}
			}
		}
	}

	var removedIDs, addedIDs []string
	for id := range baseByID {
		if _, ok := targetByID[id]; !ok {
			removedIDs = append(removedIDs, id)
		}
	}
	for _, c := range targetComps {
		if _, ok := baseByID[c.ID]; !ok {
			addedIDs = append(addedIDs, c.ID)
		}
	}
	derivedAmbiguousTo := map[string][]string{}
	if len(removedIDs) > 0 && len(addedIDs) > 0 && len(diffInspectPaths) > 0 {
		patchArgs := append([]string{"diff", "--no-ext-diff", "--unified=0", baseSHA, targetSHA, "--"}, diffInspectPaths...)
		if patchOut, pErr := gr.run(ctx, patchArgs...); pErr == nil && len(patchOut) > 0 {
			if len(patchOut) > 128*1024 {
				patchOut = patchOut[:128*1024]
			}
			remSyms, addSyms := extractSignedSymbolsByComponent(string(patchOut))
			for _, aID := range addedIDs {
				if len(renameToFrom[aID]) > 0 {
					continue
				}
				var matchedPreds []string
				for _, rID := range removedIDs {
					overlap := 0
					for sym := range remSyms[rID] {
						if addSyms[aID][sym] {
							overlap++
						}
					}
					if overlap > 0 {
						matchedPreds = append(matchedPreds, rID)
					}
				}
				if len(matchedPreds) > 0 {
					sort.Strings(matchedPreds)
					derivedAmbiguousTo[aID] = matchedPreds
				}
			}
		}
	}

	for i := range targetComps {
		c := &targetComps[i]
		prev, existed := baseByID[c.ID]
		if existed {
			c.DeltaFiles = c.FileCount - prev.FileCount
			c.DeltaBytes = c.SourceBytes - prev.SourceBytes
			if len(renameToFrom[c.ID]) >= 2 {
				c.ChangeKind = "merged"
				c.CorrespondenceBasis = "git_rename_exact"
				c.RelocatedFrom = sortedKeys(renameToFrom[c.ID])
			} else if modifiedComps[c.ID] || c.DeltaFiles != 0 || c.DeltaBytes != 0 {
				c.ChangeKind = "modified"
				c.CorrespondenceBasis = "exact_path"
			} else {
				c.ChangeKind = "unchanged"
				c.CorrespondenceBasis = "exact_path"
			}
			continue
		}

		c.DeltaFiles = c.FileCount
		c.DeltaBytes = c.SourceBytes
		preds := sortedKeys(renameToFrom[c.ID])
		if len(preds) >= 2 {
			c.ChangeKind = "merged"
			c.CorrespondenceBasis = "git_rename_exact"
			c.RelocatedFrom = preds
		} else if len(preds) == 1 {
			pred := preds[0]
			if len(renameFromTo[pred]) >= 2 {
				c.ChangeKind = "split"
			} else {
				c.ChangeKind = "renamed_exact_git"
			}
			c.CorrespondenceBasis = "git_rename_exact"
			c.RelocatedFrom = preds
		} else if deriv := derivedAmbiguousTo[c.ID]; len(deriv) > 0 {
			c.ChangeKind = "renamed_derived_ambiguous"
			c.CorrespondenceBasis = "derived_symbol_transfer_ambiguous"
			c.RelocatedFrom = deriv
		} else {
			c.ChangeKind = "added"
			c.CorrespondenceBasis = "new_path"
		}
	}

	if includeRemovedGhosts {
		sort.Strings(removedIDs)
		for _, rid := range removedIDs {
			rem := baseByID[rid]
			rem.ChangeKind = "removed"
			rem.CorrespondenceBasis = "removed_since_compare"
			rem.DeltaFiles = -rem.FileCount
			rem.DeltaBytes = -rem.SourceBytes
			targetComps = append(targetComps, rem)
		}
	}

	baseEdgeSet := make(map[string]CodebaseDependencyEdge, len(baseSnap.Edges))
	for _, ed := range baseSnap.Edges {
		baseEdgeSet[ed.EdgeID] = ed
	}
	targetEdgeSet := make(map[string]bool, len(targetEdges))
	for i := range targetEdges {
		targetEdgeSet[targetEdges[i].EdgeID] = true
		if _, ok := baseEdgeSet[targetEdges[i].EdgeID]; ok {
			targetEdges[i].ChangeKind = "unchanged"
		} else {
			targetEdges[i].ChangeKind = "added"
		}
	}
	if includeRemovedGhosts {
		for _, bed := range baseSnap.Edges {
			if !targetEdgeSet[bed.EdgeID] {
				remE := bed
				remE.ChangeKind = "removed"
				targetEdges = append(targetEdges, remE)
			}
		}
	}
	return targetComps, targetEdges
}

func scanComponentChanges(ctx context.Context, gr *gitRunner, sp *commitSpineCache, id string, observe func(CodebaseCommitEntry)) (bool, error) {
	ctx, cancel := context.WithTimeout(ctx, gitCmdTimeout)
	defer cancel()
	roots := []string{strings.SplitN(id, "/", 2)[0]}
	switch roots[0] {
	case "tests":
		roots = append(roots, "Tests")
	case "repo":
		if id == "repo/root" {
			roots = []string{"."}
		}
	}
	eligible := func(name string) bool {
		return ComponentIDForPath(name) == id && !isExcludedVendorPath(name) && !isExcludedGeneratedPath(name) && !isLikelyBinaryExt(name)
	}
	atAnchor := false

	run := func(args []string, log bool) error {
		cmd, err := gr.command(ctx, append(args, roots...)...)
		if err != nil {
			return err
		}
		out, err := cmd.StdoutPipe()
		if err != nil {
			return err
		}
		if err = cmd.Start(); err != nil {
			return err
		}
		scanner := bufio.NewScanner(out)
		scanner.Split(scanTreeEntry)
		var nextSHA, firstPath, matched bool
		var commit CodebaseCommitEntry
		var parseErr error
		for scanner.Scan() {
			name := scanner.Text()
			if !log {
				if !atAnchor && eligible(name) {
					atAnchor = true
				}
				continue
			}
			if nextSHA {
				idx, ok := sp.IndexBySHA[name]
				if !ok {
					parseErr = fmt.Errorf("unexpected commit in component history %q", name)
					break
				}
				commit = sp.AllCommits[idx]
				nextSHA, firstPath, matched = false, true, false
				continue
			}
			if name == "" {
				nextSHA = true
				continue
			}
			if firstPath {
				name = strings.TrimPrefix(name, "\n")
				firstPath = false
			}
			if !matched && eligible(name) {
				observe(commit)
				matched = true
			}
		}
		if scanner.Err() != nil {
			parseErr = scanner.Err()
		}
		if parseErr != nil {
			cancel()
		}
		err = cmd.Wait()
		if parseErr != nil {
			return parseErr
		}
		if err != nil {
			return fmt.Errorf("read component history: %w", err)
		}
		if nextSHA {
			return fmt.Errorf("incomplete commit record in component history")
		}
		return nil
	}
	if err := run([]string{"--literal-pathspecs", "ls-tree", "-r", "-z", "--name-only", sp.Anchor.AnchorSHA, "--"}, false); err != nil {
		return false, err
	}
	interval := sp.Anchor.AnchorSHA + ".." + sp.PinnedHeadSHA
	err := run([]string{"--literal-pathspecs", "log", "--first-parent", "--diff-merges=first-parent", "--no-renames", "--name-only", "-z", "--format=%x00%H", interval, "--"}, true)
	return atAnchor, err
}

func BuildComponentHistory(ctx context.Context, opts ComponentHistoryOptions) (ComponentHistoryResponse, error) {
	t0 := time.Now()
	if !ValidateComponentParam(opts.ComponentID) || strings.TrimSpace(opts.ComponentID) == "" {
		return ComponentHistoryResponse{}, fmt.Errorf("invalid component id")
	}
	sp, err := loadCommitSpine(ctx, opts.RepoRoot, opts.PinnedHeadSHA)
	if err != nil {
		return ComponentHistoryResponse{}, err
	}
	gr := newGitRunner(opts.RepoRoot)
	compID := strings.TrimSpace(opts.ComponentID)

	var introduced, lastChanged *CodebaseCommitEntry
	var recent []CodebaseCommitEntry
	count := 0
	atAnchor, err := scanComponentChanges(ctx, gr, sp, compID, func(c CodebaseCommitEntry) {
		count++
		if len(recent) < 12 {
			recent = append(recent, c)
		}
		if lastChanged == nil {
			lastChanged = &c
		}
		introduced = &c
	})
	if err != nil {
		return ComponentHistoryResponse{}, err
	}
	if atAnchor {
		anchor := sp.AllCommits[0]
		introduced = &anchor
		if lastChanged == nil {
			lastChanged = &anchor
		}
	}

	return ComponentHistoryResponse{
		Repository:          sp.RepoName,
		ComponentID:         compID,
		AnchorSHA:           sp.Anchor.AnchorSHA,
		PinnedHeadSHA:       sp.PinnedHeadSHA,
		IntroducedRev:       introduced,
		LastTransformedRev:  lastChanged,
		TransformCount:      count,
		RecentTransforms:    recent,
		HistoryCompleteness: sp.Anchor.HistoryCompleteness,
		ComputeMs:           float64(time.Since(t0).Microseconds()) / 1000.0,
	}, nil
}

func BuildCodebaseGovernanceOverlay(ctx context.Context, repoRoot, revSHA, pinnedHeadSHA string) (CodebaseOverlayResponse, error) {
	t0 := time.Now()
	gr := newGitRunner(repoRoot)
	response := CodebaseOverlayResponse{
		SchemaVersion: CodebaseOverlaySchemaVersion,
		Bindings:      []CodebaseGovernanceBinding{},
	}
	finish := func() (CodebaseOverlayResponse, error) {
		response.ComputeMs = float64(time.Since(t0).Microseconds()) / 1000.0
		return response, nil
	}
	unavailable := func(revision, disclosure string) (CodebaseOverlayResponse, error) {
		if response.Repository == "" {
			response.Repository = gr.detectRepoName(ctx)
		}
		response.RevisionSHA = revision
		response.IsCurrentHead = false
		response.Status = "unavailable"
		response.Disclosure = disclosure
		return finish()
	}

	pinned := strings.TrimSpace(pinnedHeadSHA)
	if pinned != "" && !strings.EqualFold(pinned, "HEAD") {
		resolved, err := resolveHistoryPin(ctx, gr, pinned, "")
		if err != nil {
			return unavailable(pinned, "The selected accepted head is unavailable.")
		}
		pinned = resolved
	}
	sp, err := loadCommitSpine(ctx, repoRoot, pinned)
	if err != nil {
		return CodebaseOverlayResponse{}, err
	}
	response.Repository = sp.RepoName

	target := sp.PinnedHeadSHA
	switch s := strings.TrimSpace(revSHA); {
	case s == "" || strings.EqualFold(s, "HEAD"):
	case strings.EqualFold(s, "genesis") || strings.EqualFold(s, "anchor"):
		target = sp.Anchor.AnchorSHA
	case ValidateRevParam(s):
		resolved, err := resolveHistoryPin(ctx, gr, s, sp.PinnedHeadSHA)
		if err != nil {
			return unavailable(s, "The selected revision is unavailable.")
		}
		target = resolved
	default:
		return unavailable(s, "The selected revision is invalid.")
	}
	response.RevisionSHA = target
	response.IsCurrentHead = target == sp.PinnedHeadSHA

	targetTreeSHA := ""
	if idx, ok := sp.IndexBySHA[target]; ok {
		targetTreeSHA = sp.AllCommits[idx].TreeSHA
	}
	shallow := isShallowRepo(gr)
	diskKey := fmt.Sprintf("schema=%s|head=%s|target=%s|tree=%s|cur=%t|shallow=%t",
		CodebaseOverlaySchemaVersion, sp.PinnedHeadSHA, target, targetTreeSHA, response.IsCurrentHead, shallow)
	ramKey := sp.RepoRoot + "|" + diskKey
	if cached, ok := getCachedCodebaseOverlay(ramKey); ok {
		cached.ComputeMs = float64(time.Since(t0).Microseconds()) / 1000.0
		return cached, nil
	}

	res, sfErr, _ := codebaseOverlaySF.Do(ramKey, func() (CodebaseOverlayResponse, error) {
		if cached, ok := getCachedCodebaseOverlay(ramKey); ok {
			return cached, nil
		}
		var diskResp CodebaseOverlayResponse
		if GetDiskCacheJSON(sp.RepoRoot, "codebase_overlay", diskKey, &diskResp) &&
			diskResp.SchemaVersion == CodebaseOverlaySchemaVersion &&
			diskResp.RevisionSHA == target {
			putCachedCodebaseOverlay(ramKey, diskResp)
			return diskResp, nil
		}
		built, bErr := buildCodebaseGovernanceOverlayUncached(ctx, gr, target, response)
		if bErr != nil {
			return CodebaseOverlayResponse{}, bErr
		}
		if built.Status != "unavailable" {
			putCachedCodebaseOverlay(ramKey, built)
			_ = PutDiskCacheJSON(sp.RepoRoot, "codebase_overlay", diskKey, built)
		}
		return built, nil
	})
	if sfErr != nil {
		return CodebaseOverlayResponse{}, sfErr
	}
	res.ComputeMs = float64(time.Since(t0).Microseconds()) / 1000.0
	return res, nil
}

func buildCodebaseGovernanceOverlayUncached(ctx context.Context, gr *gitRunner, target string, response CodebaseOverlayResponse) (CodebaseOverlayResponse, error) {
	finish := func() (CodebaseOverlayResponse, error) {
		return response, nil
	}
	unavailable := func(revision, disclosure string) (CodebaseOverlayResponse, error) {
		if response.Repository == "" {
			response.Repository = gr.detectRepoName(ctx)
		}
		response.RevisionSHA = revision
		response.IsCurrentHead = false
		response.Status = "unavailable"
		response.Disclosure = disclosure
		return finish()
	}

	const governancePath = ":.decapod/governance.json"
	selected := target + governancePath
	parentList, err := gr.run(ctx, "show", "-s", "--format=%P", target)
	if err != nil {
		return unavailable(target, "The selected revision's predecessor could not be read.")
	}
	parents := strings.Fields(string(parentList))
	objects := []string{selected}
	if len(parents) > 0 {
		objects = append(objects, parents[0]+governancePath)
	}
	blobs, err := gr.batchReadObjects(ctx, objects)
	if err != nil {
		return unavailable(target, "The selected revision's governance record could not be read.")
	}
	response.Status = "unlinked"
	response.Disclosure = "No governance record was observed at the selected revision."
	if len(blobs[selected]) == 0 {
		return finish()
	}
	if len(parents) == 0 && isShallowRepo(gr) {
		return unavailable(target, "The recorded relationships could not be compared across the shallow history boundary.")
	}
	if len(parents) > 0 && bytes.Equal(blobs[selected], blobs[objects[1]]) {
		response.Disclosure = "The selected revision inherits its predecessor's governance record. It records no new source relationships."
		return finish()
	}
	current, err := overlayTaskPaths(blobs[selected])
	if err != nil {
		return unavailable(target, "The selected revision's governance record could not be decoded.")
	}

	var changed []byte
	var prior []byte
	if len(parents) > 0 {
		prior = blobs[objects[1]]
		changed, err = gr.run(ctx, "diff", "--name-only", "-z", "--no-ext-diff", "--no-textconv", parents[0], target, "--")
	} else {
		changed, err = gr.run(ctx, "diff-tree", "--root", "--no-commit-id", "--name-only", "-z", "-r", target)
	}
	if err != nil {
		return unavailable(target, "The selected revision's exact source changes could not be read.")
	}
	touched := make(map[string]bool)
	for _, file := range strings.Split(string(changed), "\x00") {
		if file != "" {
			touched[file] = true
		}
	}

	previous, err := overlayTaskPaths(prior)
	if err != nil {
		return unavailable(target, "The predecessor's governance record could not be decoded.")
	}
	proofStatus, intentSummary, claimsCount := overlayGovernanceProofSummary(blobs[selected], target)
	bindings := make(map[string]CodebaseGovernanceBinding)
	status := "historical"
	if response.IsCurrentHead {
		status = "current"
	}
	for taskID, records := range current {
		specs := make(map[string]bool)
		components := make(map[string][]CodebaseSourceTaskLink)
		for file := range records {
			if !touched[file] || previous[taskID][file] {
				continue
			}
			if strings.HasPrefix(file, ".decapod/managed/specs/") {
				specs[file] = true
			} else if !strings.HasPrefix(file, ".decapod/") {
				component := ComponentIDForPath(file)
				components[component] = append(components[component], CodebaseSourceTaskLink{Path: file, TaskID: taskID})
			}
		}
		for component, links := range components {
			binding := bindings[component]
			binding.ComponentID = component
			binding.Status = status
			binding.RevisionSHA = target
			binding.ProofStatus = proofStatus
			if binding.IntentSummary == "" && intentSummary != "" {
				binding.IntentSummary = intentSummary
			}
			if claimsCount > binding.ClaimsCount {
				binding.ClaimsCount = claimsCount
			}
			binding.LinkedTasks = append(binding.LinkedTasks, taskID)
			binding.RecordedSourceLinks = append(binding.RecordedSourceLinks, links...)
			binding.LinkedSpecs = append(binding.LinkedSpecs, sortedKeys(specs)...)
			binding.ProvenanceNotes = fmt.Sprintf("git:%s%s (recorded modified paths)", target, governancePath)
			bindings[component] = binding
		}
	}

	ids := make([]string, 0, len(bindings))
	for id := range bindings {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	for _, id := range ids {
		binding := bindings[id]
		sort.Slice(binding.RecordedSourceLinks, func(i, j int) bool {
			a, b := binding.RecordedSourceLinks[i], binding.RecordedSourceLinks[j]
			if a.Path == b.Path {
				return a.TaskID < b.TaskID
			}
			return a.Path < b.Path
		})
		slices.Sort(binding.LinkedTasks)
		slices.Sort(binding.LinkedSpecs)
		binding.LinkedSpecs = slices.Compact(binding.LinkedSpecs)
		response.Bindings = append(response.Bindings, binding)
	}

	response.Status = status
	response.Disclosure = "Source links identify newly recorded task paths that changed at this revision. These records describe the task's reported changes."
	if len(response.Bindings) == 0 {
		response.Disclosure = "The selected revision has a governance record but no newly recorded relationship to its changed source paths."
	}
	return finish()
}

func overlayTaskPaths(data []byte) (map[string]map[string]bool, error) {
	type trajectory struct {
		TaskID        string   `json:"task_id"`
		ModifiedFiles []string `json:"modified_files"`
	}
	var document struct {
		Sections struct {
			Trajectory trajectory `json:"trajectory"`
		} `json:"sections"`
		Trajectories map[string]trajectory `json:"trajectories"`
	}
	result := make(map[string]map[string]bool)
	if len(data) == 0 {
		return result, nil
	}
	if err := json.Unmarshal(data, &document); err != nil {
		return nil, err
	}
	record := func(entry trajectory) {
		id := strings.TrimSpace(entry.TaskID)
		if id == "" {
			return
		}
		for _, file := range entry.ModifiedFiles {
			if ValidateWorkspacePath(file) != nil {
				continue
			}
			if result[id] == nil {
				result[id] = make(map[string]bool)
			}
			result[id][file] = true
		}
	}
	record(document.Sections.Trajectory)
	for _, entry := range document.Trajectories {
		record(entry)
	}
	return result, nil
}

func overlayGovernanceProofSummary(data []byte, targetSHA string) (proofStatus string, intentSummary string, claimsCount int) {
	proofStatus = "unverified"
	if len(data) == 0 {
		return proofStatus, "", 0
	}
	var doc map[string]any
	if err := json.Unmarshal(data, &doc); err != nil {
		return proofStatus, "", 0
	}

	firstStr := func(m map[string]any, keys ...string) string {
		for _, k := range keys {
			if v, ok := m[k].(string); ok {
				if s := strings.TrimSpace(v); s != "" {
					return s
				}
			}
		}
		return ""
	}

	if sections, ok := doc["sections"].(map[string]any); ok {
		if plan, ok := sections["plan"].(map[string]any); ok {
			intentSummary = firstStr(plan, "intent", "title")
		}
		if traj, ok := sections["trajectory"].(map[string]any); ok && intentSummary == "" {
			intentSummary = firstStr(traj, "derived_intent", "original_intent")
		}
		if arts, ok := sections["artifacts"].(map[string]any); ok {
			if claimsMap, ok := arts["claims"].(map[string]any); ok {
				claimsCount += len(claimsMap)
			} else if claimsArr, ok := arts["claims"].([]any); ok {
				claimsCount += len(claimsArr)
			}
		}
	}
	if base, ok := doc["baseline"].(map[string]any); ok {
		if unres, ok := base["unresolved"].(map[string]any); ok {
			for k := range unres {
				if strings.HasPrefix(k, "claim:") {
					claimsCount++
				}
			}
		}
	}

	var valObj map[string]any
	if v, ok := doc["validation"].(map[string]any); ok {
		valObj = v
	} else if sections, ok := doc["sections"].(map[string]any); ok {
		if v, ok := sections["validation"].(map[string]any); ok {
			valObj = v
		}
	}
	if valObj == nil {
		return proofStatus, intentSummary, claimsCount
	}

	candSHA := firstStr(valObj, "candidate_sha", "commit_sha")
	verdict := strings.ToLower(firstStr(valObj, "status", "verdict", "result"))
	receiptID := strings.ToLower(firstStr(valObj, "receipt_id", "validation_id"))
	if receiptID != "" && (strings.Contains(receiptID, "synthetic") || strings.Contains(receiptID, "placeholder") || strings.Contains(receiptID, "fake")) {
		return "denied", intentSummary, claimsCount
	}

	isPass := verdict == "passed" || verdict == "pass" || verdict == "verified" || verdict == "ok"
	isFail := verdict == "failed" || verdict == "fail" || verdict == "error" || verdict == "blocked"
	if candSHA != "" && targetSHA != "" {
		if !strings.EqualFold(candSHA, targetSHA) {
			return "stale", intentSummary, claimsCount
		}
		if isPass {
			return "verified", intentSummary, claimsCount
		}
		if isFail {
			return "failed", intentSummary, claimsCount
		}
	} else if isFail {
		return "failed", intentSummary, claimsCount
	}

	return proofStatus, intentSummary, claimsCount
}
