package manifold

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
	"unicode"
	"unicode/utf8"
)

const (
	WorkspaceEpochsSchemaVersion      = "darkmatter.workspace.epochs.v1"
	WorkspaceEpochDetailSchemaVersion = "darkmatter.workspace.epoch_detail.v1"
	WorkspaceEpochArchSchemaVersion   = "darkmatter.workspace.epoch_arch.v1"
	WorkspaceSourceSchemaVersion      = "darkmatter.workspace.source.v1"
	WorkspaceDiffSchemaVersion        = "darkmatter.workspace.diff.v1"
	WorkspaceSymbolsSchemaVersion     = "darkmatter.workspace.symbols.v1"

	workspaceRepoKey              = "repo"
	workspaceMaxIndexedCommits    = 4500
	workspaceRecentCommits        = 90
	workspaceRecentMaxUnits       = 30
	workspaceDetailMaxUnits       = 36
	workspaceDetailMaxResolved    = 48
	workspaceFileDetailsPerComp   = 7
	workspaceFileDetailsMax       = 180
	workspaceSourceWindow         = 220
	workspaceDiffMaxLines         = 200
	workspaceSymbolsMax           = 32
	workspaceFileDetailSymbolsMax = 18
	workspaceMaxPathLen           = 1024
	workspaceMaxFocusLine         = 10_000_000
	workspaceIndexCacheMax        = 8
	workspaceDetailCacheMax       = 64
	workspaceTreeCacheMax         = 64
	workspaceUnitMaxCommits       = 24
)

var (
	ErrWorkspaceInvalidPath   = errors.New("workspace: invalid path")
	ErrWorkspaceInvalidRev    = errors.New("workspace: invalid revision")
	ErrWorkspaceInvalidSHA    = errors.New("workspace: invalid commit sha")
	ErrWorkspaceNotFound      = errors.New("workspace: not found")
	ErrWorkspaceUnprocessable = errors.New("workspace: unprocessable request")
)

var (
	wsCommitSHAPattern   = regexp.MustCompile(`^[a-f0-9]{7,40}$`)
	wsCheckpointPattern  = regexp.MustCompile(`Decapod-Checkpoint:\s*(\{[^\n]+\})`)
	wsPRPattern          = regexp.MustCompile(`#(\d+)`)
	wsTaskPattern        = regexp.MustCompile(`(?i)\b((?:todo|code|bugs|feat|secu|data|cicd)_[a-z0-9]{8,})\b`)
	wsReleasePattern     = regexp.MustCompile(`(?i)release \d+\.\d+`)
	wsNumstatPattern     = regexp.MustCompile(`^(\d+|-)\t(\d+|-)\t(.+)$`)
	wsRenameBracePattern = regexp.MustCompile(`\{[^{}]*=>\s*([^}]*)\}`)
	wsRenameArrowPattern = regexp.MustCompile(`^.*=>\s*`)
	wsMultiSlashPattern  = regexp.MustCompile(`/+`)

	wsRustSymRe = regexp.MustCompile(`^\s*(pub(?:\([^)]*\))?\s+)?(?:async\s+)?(fn|struct|enum|trait|type|const|mod)\s+([A-Za-z_][A-Za-z0-9_]*)`)
	wsImplSymRe = regexp.MustCompile(`^\s*impl(?:<[^>]*>)?\s+([A-Za-z_][A-Za-z0-9_:<>]*(?:\s+for\s+[A-Za-z_][A-Za-z0-9_:<>]*)?)`)
	wsGoFuncRe  = regexp.MustCompile(`^func\s+(?:\([^)]*\)\s*)?([A-Za-z_][A-Za-z0-9_]*)`)
	wsJSSymRe   = regexp.MustCompile(`^\s*(?:export\s+)?(?:default\s+)?(?:async\s+)?(function|class|const)\s+([A-Za-z_][A-Za-z0-9_]*)`)
	wsMDSymRe   = regexp.MustCompile(`^(#{1,3})\s+(.+)$`)
)

const (
	wsLogCommitSep = "<<<C>>>"
	wsLogFieldSep  = "<<<F>>>"
	wsShowSHAMark  = "@@DMWSSHA@@"
)

var wsLogFormat = "--format=" + wsLogCommitSep + "%H" + wsLogFieldSep + "%h" + wsLogFieldSep + "%T" + wsLogFieldSep + "%P" + wsLogFieldSep + "%aI" + wsLogFieldSep + "%an" + wsLogFieldSep + "%s" + wsLogFieldSep + "%b" + wsLogFieldSep

type WorkspaceEpochOptions struct {
	RepoRoot      string
	PinnedHeadSHA string
}

type WorkspaceTopComponent struct {
	ComponentID  string `json:"component_id"`
	FilesTouched int    `json:"files_touched"`
}

type WorkspaceEpoch struct {
	EpochID               string                  `json:"epoch_id"`
	Index                 int                     `json:"index"`
	Label                 string                  `json:"label"`
	DateStart             string                  `json:"date_start"`
	DateEnd               string                  `json:"date_end"`
	FromSHA               string                  `json:"from_sha"`
	FromShort             string                  `json:"from_short"`
	ToSHA                 string                  `json:"to_sha"`
	ToShort               string                  `json:"to_short"`
	CommitCount           int                     `json:"commit_count"`
	CheckpointCount       int                     `json:"checkpoint_count"`
	PRLinkedCount         int                     `json:"pr_linked_count"`
	UnlinkedCount         int                     `json:"unlinked_count"`
	AuthorsCount          int                     `json:"authors_count"`
	FilesTouchedCount     int                     `json:"files_touched_count"`
	TouchesSpecs          bool                    `json:"touches_specs"`
	TouchesGovernance     bool                    `json:"touches_governance"`
	EpistemicClass        string                  `json:"epistemic_class"`
	Headline              string                  `json:"headline"`
	GenesisSubject        string                  `json:"genesis_subject"`
	ContainsAnchor        bool                    `json:"contains_anchor"`
	TopComponents         []WorkspaceTopComponent `json:"top_components"`
	ComponentIDs          []string                `json:"component_ids"`
	SourceClockSpan       string                  `json:"source_clock_span"`
	GovernanceClockLatest *string                 `json:"governance_clock_latest"`

	commits []wsCommit
}

type WorkspaceFileChange struct {
	Path        string  `json:"path"`
	RawPath     string  `json:"raw_path"`
	Renamed     bool    `json:"renamed"`
	ComponentID *string `json:"component_id"`
	Additions   int     `json:"additions"`
	Deletions   int     `json:"deletions"`
}

type WorkspaceUnitCommit struct {
	SHA           string `json:"sha"`
	ShortSHA      string `json:"short_sha"`
	Subject       string `json:"subject"`
	Date          string `json:"date"`
	HasCheckpoint bool   `json:"has_checkpoint"`
}

type WorkspaceContribution struct {
	TreeSHA            string                `json:"tree_sha"`
	ParentSHA          string                `json:"parent_sha"`
	ID                 string                `json:"id"`
	Index              int                   `json:"index"`
	SourceRev          string                `json:"source_rev"`
	SourceShort        string                `json:"source_short"`
	SourceClock        string                `json:"source_clock"`
	GovernanceClock    *string               `json:"governance_clock"`
	Author             string                `json:"author"`
	Title              string                `json:"title"`
	PRNumber           *int                  `json:"pr_number"`
	TaskID             *string               `json:"task_id"`
	ChangeID           *string               `json:"change_id"`
	CommitCount        int                   `json:"commit_count"`
	CheckpointCount    int                   `json:"checkpoint_count"`
	TouchesSpecs       bool                  `json:"touches_specs"`
	TouchesGovernance  bool                  `json:"touches_governance"`
	HasRenameOrSplit   bool                  `json:"has_rename_or_split"`
	IsPreDecapodAnchor bool                  `json:"is_pre_decapod_anchor"`
	EpistemicClass     string                `json:"epistemic_class"`
	Additions          int                   `json:"additions"`
	Deletions          int                   `json:"deletions"`
	ComponentIDs       []string              `json:"component_ids"`
	FilesChanged       []WorkspaceFileChange `json:"files_changed"`
	Commits            []WorkspaceUnitCommit `json:"commits"`
	CoverageNote       string                `json:"coverage_note"`
}

type WorkspaceSymbol struct {
	Kind       string `json:"kind"`
	Name       string `json:"name"`
	Visibility string `json:"visibility"`
	Line       int    `json:"line"`
	Signature  string `json:"signature"`
}

type WorkspaceFileDetail struct {
	LOC     int               `json:"loc"`
	Symbols []WorkspaceSymbol `json:"symbols"`
}

type WorkspaceEpochCoverage struct {
	SampledCommits                     int    `json:"sampled_commits"`
	ContributionUnits                  int    `json:"contribution_units"`
	IndexedEpochCommits                int    `json:"indexed_epoch_commits"`
	EpochCount                         int    `json:"epoch_count"`
	FullHistoryProgressivelyAccessible bool   `json:"full_history_progressively_accessible"`
	TotalGovernedCommits               int    `json:"total_governed_commits"`
	PreDecapodCommitCount              *int   `json:"pre_decapod_commit_count"`
	IndexCapped                        bool   `json:"index_capped"`
	Disclosure                         string `json:"disclosure"`
}

type WorkspaceEpochIndexResponse struct {
	SchemaVersion             string                         `json:"schema_version"`
	ReadOnly                  bool                           `json:"read_only"`
	RepoKey                   string                         `json:"repo_key"`
	Repository                string                         `json:"repository"`
	HeadSHA                   string                         `json:"head_sha"`
	HeadShort                 string                         `json:"head_short"`
	Anchor                    *DecapodAnchor                 `json:"anchor"`
	AnchorSHA                 *string                        `json:"anchor_sha"`
	AnchorIncluded            bool                           `json:"anchor_included"`
	TotalGovernedCommitsExact int                            `json:"total_governed_commits_exact"`
	TotalIndexedCommits       int                            `json:"total_indexed_commits"`
	CoverageRatio             float64                        `json:"coverage_ratio"`
	EpochCount                int                            `json:"epoch_count"`
	Epochs                    []WorkspaceEpoch               `json:"epochs"`
	Contributions             []WorkspaceContribution        `json:"contributions"`
	FileDetails               map[string]WorkspaceFileDetail `json:"file_details"`
	Coverage                  WorkspaceEpochCoverage         `json:"coverage"`
	ComputeMs                 float64                        `json:"compute_ms"`
}

type WorkspaceComponentState struct {
	CanonicalID           string  `json:"canonical_id"`
	ComponentID           string  `json:"component_id"`
	Status                string  `json:"status"`
	FilesAtEpoch          int     `json:"files_at_epoch"`
	BytesAtEpoch          int64   `json:"bytes_at_epoch"`
	FilesAtPrev           int     `json:"files_at_prev"`
	BytesAtPrev           int64   `json:"bytes_at_prev"`
	FilesAtHead           int     `json:"files_at_head"`
	BytesAtHead           int64   `json:"bytes_at_head"`
	FilesDeltaFromPrev    int     `json:"files_delta_from_prev"`
	BytesDeltaFromPrev    int64   `json:"bytes_delta_from_prev"`
	ScaleRatioVsHead      float64 `json:"scale_ratio_vs_head"`
	ResolvedUnitsTouching int     `json:"resolved_units_touching"`
	CheckpointsTouching   int     `json:"checkpoints_touching"`
	UnlinkedTouching      int     `json:"unlinked_touching"`
	AttributionClass      string  `json:"attribution_class"`
}

type WorkspaceArchSummary struct {
	AbsentAtEpoch        int `json:"absent_at_epoch"`
	BornInEpoch          int `json:"born_in_epoch"`
	TransformedInEpoch   int `json:"transformed_in_epoch"`
	PreexistingUnchanged int `json:"preexisting_unchanged"`
	TotalHeadComponents  int `json:"total_head_components"`
}

type WorkspaceEpochArchitecture struct {
	SchemaVersion               string                             `json:"schema_version"`
	RepoKey                     string                             `json:"repo_key"`
	EpochID                     string                             `json:"epoch_id"`
	RevisionSHA                 string                             `json:"revision_sha"`
	RevisionShort               string                             `json:"revision_short"`
	PrevRevisionSHA             *string                            `json:"prev_revision_sha"`
	PrevRevisionShort           *string                            `json:"prev_revision_short"`
	CoverageMode                string                             `json:"coverage_mode"`
	FirstParentCommitsInEpoch   int                                `json:"first_parent_commits_in_epoch"`
	FullDAGCommitsInEpoch       int                                `json:"full_dag_commits_in_epoch"`
	TreeFilesAtEpoch            int                                `json:"tree_files_at_epoch"`
	TreeBytesAtEpoch            int64                              `json:"tree_bytes_at_epoch"`
	RemovedOrUnmappedFilesCount int                                `json:"removed_or_unmapped_files_count"`
	RemovedOrUnmappedSample     []string                           `json:"removed_or_unmapped_sample"`
	Summary                     WorkspaceArchSummary               `json:"summary"`
	ComponentStates             map[string]WorkspaceComponentState `json:"component_states"`
	EpistemicDisclosure         string                             `json:"epistemic_disclosure"`
}

type WorkspaceEpochDetailResponse struct {
	SchemaVersion              string                     `json:"schema_version"`
	ReadOnly                   bool                       `json:"read_only"`
	RepoKey                    string                     `json:"repo_key"`
	EpochID                    string                     `json:"epoch_id"`
	Index                      int                        `json:"index"`
	Label                      string                     `json:"label"`
	FromSHA                    string                     `json:"from_sha"`
	FromShort                  string                     `json:"from_short"`
	ToSHA                      string                     `json:"to_sha"`
	ToShort                    string                     `json:"to_short"`
	DateStart                  string                     `json:"date_start"`
	DateEnd                    string                     `json:"date_end"`
	TotalCommitsInEpoch        int                        `json:"total_commits_in_epoch"`
	ResolvedCommitsCount       int                        `json:"resolved_commits_count"`
	BoundedSampled             bool                       `json:"bounded_sampled"`
	Contributions              []WorkspaceContribution    `json:"contributions"`
	ArchitectureTransformation WorkspaceEpochArchitecture `json:"architecture_transformation"`
	CoverageDisclosure         string                     `json:"coverage_disclosure"`
}

type WorkspaceSourceResponse struct {
	SchemaVersion string `json:"schema_version"`
	Repository    string `json:"repository,omitempty"`
	Revision      string `json:"revision"`
	Path          string `json:"path"`
	TotalLines    int    `json:"total_lines"`
	StartLine     int    `json:"start_line"`
	FocusLine     int    `json:"focus_line"`
	Truncated     bool   `json:"truncated"`
	Content       string `json:"content"`
}

type WorkspaceDiffResponse struct {
	RepoID        string   `json:"repo_id"`
	ParentSHA     string   `json:"parent_sha"`
	Parents       []string `json:"parents,omitempty"`
	TreeSHA       string   `json:"tree_sha"`
	Comparison    string   `json:"comparison"`
	Path          string   `json:"path"`
	Offset        int      `json:"offset"`
	NextOffset    *int     `json:"next_offset,omitempty"`
	OldLine       int      `json:"old_line"`
	NewLine       int      `json:"new_line"`
	OldPath       string   `json:"old_path"`
	NewPath       string   `json:"new_path"`
	Hunk          string   `json:"hunk,omitempty"`
	Limit         string   `json:"limit,omitempty"`
	SchemaVersion string   `json:"schema_version"`
	Repository    string   `json:"repository,omitempty"`
	SHA           string   `json:"sha"`
	TotalLines    int      `json:"total_lines"`
	Truncated     bool     `json:"truncated"`
	Diff          string   `json:"diff"`
}

type WorkspaceSymbolsResponse struct {
	SchemaVersion string            `json:"schema_version"`
	Repository    string            `json:"repository,omitempty"`
	Revision      string            `json:"revision"`
	Path          string            `json:"path"`
	LOC           int               `json:"loc"`
	Symbols       []WorkspaceSymbol `json:"symbols"`
}

func ValidateWorkspacePath(p string) error {
	if p == "" || len(p) > workspaceMaxPathLen || !utf8.ValidString(p) {
		return ErrWorkspaceInvalidPath
	}
	if strings.HasPrefix(p, "/") || strings.HasPrefix(p, "\\") || filepath.IsAbs(p) {
		return ErrWorkspaceInvalidPath
	}
	if strings.Contains(p, "..") || strings.ContainsRune(p, '\\') {
		return ErrWorkspaceInvalidPath
	}
	for _, r := range p {
		if r == 0 || unicode.IsControl(r) {
			return ErrWorkspaceInvalidPath
		}
	}
	if strings.HasPrefix(p, ":") || strings.HasPrefix(p, "-") {
		return ErrWorkspaceInvalidPath
	}
	return nil
}

func ValidateWorkspaceRev(rev string) error {
	if !ValidateRevParam(rev) {
		return ErrWorkspaceInvalidRev
	}
	return nil
}

func ValidateWorkspaceSHA(sha string) error {
	if !wsCommitSHAPattern.MatchString(sha) {
		return ErrWorkspaceInvalidSHA
	}
	return nil
}

type wsCommit struct {
	TreeSHA    string
	ParentSHA  string
	SHA        string
	ShortSHA   string
	Date       string
	Author     string
	Subject    string
	Body       string
	Checkpoint map[string]any
	PRNumber   *int
	TaskID     *string
}

func (c wsCommit) changeID() *string {
	if c.Checkpoint == nil {
		return nil
	}
	switch v := c.Checkpoint["change_id"].(type) {
	case string:
		if v != "" {
			return &v
		}
	case float64:
		s := strconv.FormatFloat(v, 'f', -1, 64)
		return &s
	}
	return nil
}

func parseWorkspaceGitLog(raw string) []wsCommit {
	chunks := strings.Split(raw, wsLogCommitSep)
	out := make([]wsCommit, 0, len(chunks))
	for _, chunk := range chunks {
		if chunk == "" {
			continue
		}
		p := strings.Split(chunk, wsLogFieldSep)
		get := func(i int) string {
			if i < len(p) {
				return strings.TrimSpace(p[i])
			}
			return ""
		}
		c := wsCommit{SHA: get(0), ShortSHA: get(1), TreeSHA: get(2), Date: get(4), Author: get(5), Subject: get(6), Body: get(7)}
		if parents := strings.Fields(get(3)); len(parents) > 0 {
			c.ParentSHA = parents[0]
		}
		if len(c.SHA) != 40 {
			continue
		}
		if m := wsCheckpointPattern.FindStringSubmatch(c.Body); m != nil {
			var cp map[string]any
			if json.Unmarshal([]byte(m[1]), &cp) == nil && cp != nil {
				c.Checkpoint = cp
			}
		}
		prM := wsPRPattern.FindStringSubmatch(c.Subject)
		if prM == nil {
			prM = wsPRPattern.FindStringSubmatch(c.Body)
		}
		if prM != nil {
			if n, err := strconv.Atoi(prM[1]); err == nil {
				c.PRNumber = &n
			}
		}
		if tm := wsTaskPattern.FindStringSubmatch(c.Subject + " " + c.Body); tm != nil {
			t := tm[1]
			c.TaskID = &t
		}
		out = append(out, c)
	}
	return out
}

type wsMatcher struct {
	fileMap  map[string]string
	prefixes []struct{ path, id string }
	byShort  map[string]string
}

func newWorkspaceMatcher(comps []CodebaseComponentNode) *wsMatcher {
	m := &wsMatcher{fileMap: map[string]string{}, byShort: map[string]string{}}
	for _, c := range comps {
		id := wsCompID(c)
		for _, f := range c.Files {
			if _, ok := m.fileMap[f]; !ok {
				m.fileMap[f] = id
			}
		}
		if c.Path != "" {
			m.prefixes = append(m.prefixes, struct{ path, id string }{c.Path, id})
		}
		if c.ID != "" {
			if _, ok := m.byShort[c.ID]; !ok {
				m.byShort[c.ID] = id
			}
		}
	}
	return m
}

func (m *wsMatcher) match(fp string) string {
	if id, ok := m.fileMap[fp]; ok {
		return id
	}
	best, bestLen := "", -1
	for _, p := range m.prefixes {
		if fp == p.path || strings.HasPrefix(fp, p.path+"/") {
			if len(p.path) > bestLen {
				bestLen = len(p.path)
				best = p.id
			}
		}
	}
	if best != "" {
		return best
	}
	if id, ok := m.byShort[ComponentIDForPath(fp)]; ok {
		return id
	}
	return ""
}

func wsCompID(c CodebaseComponentNode) string {
	if c.CanonicalID != "" {
		return c.CanonicalID
	}
	return c.ID
}

func wsStrPtr(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}

func wsShort8(s string) string {
	if len(s) > 8 {
		return s[:8]
	}
	return s
}

func wsDay(date string) string {
	if len(date) >= 10 {
		return date[:10]
	}
	return date
}

func wsTruncRunes(s string, n int) string {
	if utf8.RuneCountInString(s) <= n {
		return s
	}
	r := []rune(s)
	return string(r[:n])
}

func readWorkspaceNumstats(ctx context.Context, gr *gitRunner, shas []string) map[string][]string {
	result := make(map[string][]string, len(shas))
	const batch = 200
	for start := 0; start < len(shas); start += batch {
		end := minInt(len(shas), start+batch)
		args := []string{"show", "--numstat", "--find-renames", "--no-ext-diff", "--no-textconv", "--no-color", "--format=" + wsShowSHAMark + "%H"}
		args = append(args, shas[start:end]...)
		out, err := gr.run(ctx, args...)
		if err != nil {

			for _, s := range shas[start:end] {
				if o, e := gr.run(ctx, "show", "--numstat", "--find-renames", "--no-ext-diff", "--no-textconv", "--no-color", "--format=", s); e == nil {
					result[s] = strings.Split(string(o), "\n")
				}
			}
			continue
		}
		cur := ""
		sc := bufio.NewScanner(bytes.NewReader(out))
		sc.Buffer(make([]byte, 0, 64*1024), 4*1024*1024)
		for sc.Scan() {
			line := sc.Text()
			if strings.HasPrefix(line, wsShowSHAMark) {
				cur = strings.TrimSpace(strings.TrimPrefix(line, wsShowSHAMark))
				if _, ok := result[cur]; !ok {
					result[cur] = nil
				}
				continue
			}
			if cur != "" && line != "" {
				result[cur] = append(result[cur], line)
			}
		}
	}
	return result
}

const workspaceCheckpointTrailerObserved = "checkpoint_trailer_observed"

type wsUnitAcc struct {
	id               string
	gKey             string
	sourceRev        string
	sourceShort      string
	sourceClock      string
	author           string
	title            string
	prNumber         *int
	taskID           *string
	changeID         *string
	checkpointCount  int
	hasRenameOrSplit bool
	isAnchor         bool
	commits          []WorkspaceUnitCommit
	fileOrder        []string
	fmap             map[string]*WorkspaceFileChange
	mergeSHA         string
}

func groupWorkspaceCommitsIntoUnits(ctx context.Context, gr *gitRunner, commits []wsCommit, matcher *wsMatcher, anchorSHA string, maxUnits int, idPrefix string) []WorkspaceContribution {
	bySHA := make(map[string]wsCommit, len(commits))
	shas := make([]string, 0, len(commits))
	for _, c := range commits {
		bySHA[c.SHA] = c
		shas = append(shas, c.SHA)
	}
	numstats := readWorkspaceNumstats(ctx, gr, shas)

	var units []*wsUnitAcc
	var cur *wsUnitAcc
	for _, c := range commits {
		var files []WorkspaceFileChange
		hasRename := false
		for _, line := range numstats[c.SHA] {
			m := wsNumstatPattern.FindStringSubmatch(line)
			if m == nil {
				continue
			}
			rawPath := strings.TrimSpace(m[3])
			isRename := strings.Contains(rawPath, "=>")
			if isRename {
				hasRename = true
			}
			clean := wsRenameBracePattern.ReplaceAllString(rawPath, "${1}")
			clean = wsRenameArrowPattern.ReplaceAllString(clean, "")
			clean = strings.TrimSpace(wsMultiSlashPattern.ReplaceAllString(clean, "/"))
			add, _ := strconv.Atoi(m[1])
			del, _ := strconv.Atoi(m[2])
			files = append(files, WorkspaceFileChange{
				Path:        clean,
				RawPath:     rawPath,
				Renamed:     isRename,
				ComponentID: wsStrPtr(matcher.match(clean)),
				Additions:   add,
				Deletions:   del,
			})
		}
		if len(files) == 0 {
			continue
		}

		if strings.HasPrefix(c.Subject, "Merge pull request #") && c.PRNumber != nil {
			var prev *wsUnitAcc
			for i := len(units) - 1; i >= 0; i-- {
				if units[i].prNumber != nil && *units[i].prNumber == *c.PRNumber {
					prev = units[i]
					break
				}
			}
			if prev != nil {
				prev.mergeSHA = c.SHA
				if c.TaskID != nil && prev.taskID == nil {
					prev.taskID = c.TaskID
				}
				continue
			}
		}

		gKey := ""
		if cid := c.changeID(); cid != nil {
			gKey = *cid
		} else if c.PRNumber != nil {
			gKey = fmt.Sprintf("pr_%d", *c.PRNumber)
		} else {
			gKey = "unlinked_" + c.ShortSHA
		}
		uc := WorkspaceUnitCommit{SHA: c.SHA, ShortSHA: c.ShortSHA, Subject: c.Subject, Date: c.Date, HasCheckpoint: c.Checkpoint != nil}

		if cur != nil && cur.gKey == gKey && len(cur.commits) < workspaceUnitMaxCommits {
			cur.commits = append(cur.commits, uc)
			if c.Checkpoint != nil {
				cur.checkpointCount++
			}
			if hasRename {
				cur.hasRenameOrSplit = true
			}
			for _, f := range files {
				if ex, ok := cur.fmap[f.Path]; ok {
					ex.Additions += f.Additions
					ex.Deletions += f.Deletions
					ex.Renamed = ex.Renamed || f.Renamed
				} else {
					fc := f
					cur.fmap[f.Path] = &fc
					cur.fileOrder = append(cur.fileOrder, f.Path)
				}
			}
			cur.sourceRev = c.SHA
			cur.sourceShort = c.ShortSHA
			cur.sourceClock = c.Date
			continue
		}

		cur = &wsUnitAcc{
			id:               fmt.Sprintf("%s_%s_%02d_%s", idPrefix, workspaceRepoKey, len(units)+1, c.ShortSHA),
			gKey:             gKey,
			sourceRev:        c.SHA,
			sourceShort:      c.ShortSHA,
			sourceClock:      c.Date,
			author:           c.Author,
			title:            c.Subject,
			prNumber:         c.PRNumber,
			taskID:           c.TaskID,
			changeID:         c.changeID(),
			hasRenameOrSplit: hasRename,
			isAnchor:         anchorSHA != "" && c.SHA == anchorSHA,
			commits:          []WorkspaceUnitCommit{uc},
			fmap:             map[string]*WorkspaceFileChange{},
		}
		if c.Checkpoint != nil {
			cur.checkpointCount = 1
		}
		for _, f := range files {
			if ex, ok := cur.fmap[f.Path]; ok {

				*ex = f
				continue
			}
			fc := f
			cur.fmap[f.Path] = &fc
			cur.fileOrder = append(cur.fileOrder, f.Path)
		}
		units = append(units, cur)
	}

	if len(units) > maxUnits {
		units = units[len(units)-maxUnits:]
	}
	out := make([]WorkspaceContribution, 0, len(units))
	for idx, u := range units {
		files := make([]WorkspaceFileChange, 0, len(u.fileOrder))
		compIDs := []string{}
		seen := map[string]bool{}
		touchesSpecs, touchesGov := false, false
		adds, dels := 0, 0
		for _, p := range u.fileOrder {
			f := *u.fmap[p]
			files = append(files, f)
			if f.ComponentID != nil && !seen[*f.ComponentID] {
				seen[*f.ComponentID] = true
				compIDs = append(compIDs, *f.ComponentID)
			}
			if strings.HasPrefix(f.Path, ".decapod/managed/specs/") {
				touchesSpecs = true
			}
			if f.Path == ".decapod/governance.json" {
				touchesGov = true
			}
			adds += f.Additions
			dels += f.Deletions
		}
		class := "unlinked_observed"
		switch {
		case u.checkpointCount > 0:
			class = workspaceCheckpointTrailerObserved
		case u.prNumber != nil || u.taskID != nil:
			class = "pr_linked_no_checkpoint"
		case wsReleasePattern.MatchString(u.title):
			class = "release_cut"
		}
		note := "No Decapod-Checkpoint trailer recorded on this commit; attributed strictly as observed Git change."
		if u.checkpointCount > 0 {
			note = "Decapod-Checkpoint trailer observed in Git; verified custody and governance time are unavailable from this source."
		}
		out = append(out, WorkspaceContribution{
			ID:        u.id,
			Index:     idx,
			SourceRev: u.sourceRev,
			TreeSHA:   bySHA[u.sourceRev].TreeSHA, ParentSHA: bySHA[u.sourceRev].ParentSHA,
			SourceShort:        u.sourceShort,
			SourceClock:        u.sourceClock,
			Author:             u.author,
			Title:              u.title,
			PRNumber:           u.prNumber,
			TaskID:             u.taskID,
			ChangeID:           u.changeID,
			CommitCount:        len(u.commits),
			CheckpointCount:    u.checkpointCount,
			TouchesSpecs:       touchesSpecs,
			TouchesGovernance:  touchesGov,
			HasRenameOrSplit:   u.hasRenameOrSplit,
			IsPreDecapodAnchor: u.isAnchor,
			EpistemicClass:     class,
			Additions:          adds,
			Deletions:          dels,
			ComponentIDs:       compIDs,
			FilesChanged:       files,
			Commits:            u.commits,
			CoverageNote:       note,
		})
	}
	return out
}

func ExtractWorkspaceSymbols(text string, maxCount int) WorkspaceFileDetail {
	lines := strings.Split(text, "\n")
	syms := []WorkspaceSymbol{}
	sig := func(raw string) string { return wsTruncRunes(strings.TrimSpace(raw), 96) }
	for i := 0; i < len(lines) && len(syms) < maxCount; i++ {
		raw := strings.TrimSuffix(lines[i], "\r")
		if m := wsGoFuncRe.FindStringSubmatch(raw); m != nil {
			vis := "internal"
			if r, _ := utf8.DecodeRuneInString(m[1]); unicode.IsUpper(r) {
				vis = "export"
			}
			if vis == "export" || len(syms) < 10 {
				syms = append(syms, WorkspaceSymbol{Kind: "func", Name: m[1], Visibility: vis, Line: i + 1, Signature: sig(raw)})
			}
			continue
		}
		if m := wsRustSymRe.FindStringSubmatch(raw); m != nil {
			vis := "internal"
			if m[1] != "" {
				vis = "pub"
			}
			if vis == "pub" || len(syms) < 10 {
				syms = append(syms, WorkspaceSymbol{Kind: m[2], Name: m[3], Visibility: vis, Line: i + 1, Signature: sig(raw)})
			}
			continue
		}
		if m := wsImplSymRe.FindStringSubmatch(raw); m != nil {
			syms = append(syms, WorkspaceSymbol{Kind: "impl", Name: wsTruncRunes(strings.TrimSpace(m[1]), 48), Visibility: "pub", Line: i + 1, Signature: sig(raw)})
			continue
		}
		if m := wsJSSymRe.FindStringSubmatch(raw); m != nil && (strings.Contains(raw, "export") || m[1] != "const") {
			vis := "internal"
			if strings.Contains(raw, "export") {
				vis = "export"
			}
			syms = append(syms, WorkspaceSymbol{Kind: m[1], Name: m[2], Visibility: vis, Line: i + 1, Signature: sig(raw)})
			continue
		}
		if m := wsMDSymRe.FindStringSubmatch(raw); m != nil && len(syms) < 10 {
			syms = append(syms, WorkspaceSymbol{Kind: "section", Name: wsTruncRunes(strings.TrimSpace(m[2]), 56), Visibility: "doc", Line: i + 1, Signature: sig(raw)})
		}
	}
	return WorkspaceFileDetail{LOC: len(lines), Symbols: syms}
}

type wsIndexState struct {
	resp       WorkspaceEpochIndexResponse
	rawEpochs  []WorkspaceEpoch
	comps      []CodebaseComponentNode
	anchorSHA  string
	headSHA    string
	absRoot    string
	matcherRef *wsMatcher
}

type wsTreeSnap struct {
	byComp          map[string]*wsCompSize
	totalFiles      int
	totalBytes      int64
	unmatchedCount  int
	unmatchedSample []string
}

type wsCompSize struct {
	files int
	bytes int64
}

var (
	wsCacheMu     sync.Mutex
	wsIndexCache  = map[string]*wsIndexState{}
	wsDetailCache = map[string]WorkspaceEpochDetailResponse{}
	wsTreeCache   = map[string]*wsTreeSnap{}
	wsIndexSF     SingleflightGroup[*wsIndexState]
)

type diskWorkspaceIndex struct {
	Resp  WorkspaceEpochIndexResponse `json:"resp"`
	Comps []CodebaseComponentNode     `json:"comps"`
}

func ResetWorkspaceInspectCaches() {
	wsCacheMu.Lock()
	defer wsCacheMu.Unlock()
	wsIndexCache = map[string]*wsIndexState{}
	wsDetailCache = map[string]WorkspaceEpochDetailResponse{}
	wsTreeCache = map[string]*wsTreeSnap{}
}

func BuildWorkspaceEpochIndex(ctx context.Context, opts WorkspaceEpochOptions) (WorkspaceEpochIndexResponse, error) {
	st, err := loadWorkspaceIndex(ctx, opts)
	if err != nil {
		return WorkspaceEpochIndexResponse{}, err
	}
	return st.resp, nil
}

func loadWorkspaceIndex(ctx context.Context, opts WorkspaceEpochOptions) (*wsIndexState, error) {
	t0 := time.Now()
	if strings.TrimSpace(opts.PinnedHeadSHA) != "" && !ValidateRevParam(opts.PinnedHeadSHA) {
		return nil, ErrWorkspaceInvalidRev
	}
	sp, err := loadCommitSpine(ctx, opts.RepoRoot, opts.PinnedHeadSHA)
	if err != nil {
		return nil, err
	}
	headSHA := sp.PinnedHeadSHA
	key := sp.RepoRoot + "|" + headSHA
	wsCacheMu.Lock()
	if hit, ok := wsIndexCache[key]; ok {
		wsCacheMu.Unlock()
		return hit, nil
	}
	wsCacheMu.Unlock()

	anchorKey := strings.ToLower(sp.Anchor.AnchorSHA)
	diskKey := fmt.Sprintf("schema=%s|ext=%s|head=%s|anchor=%s",
		WorkspaceEpochsSchemaVersion, CodebaseExtractorVersion, headSHA, anchorKey)

	st, sfErr, _ := wsIndexSF.Do(key, func() (*wsIndexState, error) {
		wsCacheMu.Lock()
		if hit, ok := wsIndexCache[key]; ok {
			wsCacheMu.Unlock()
			return hit, nil
		}
		wsCacheMu.Unlock()

		var disk diskWorkspaceIndex
		if GetDiskCacheJSON(sp.RepoRoot, "workspace_epochs", diskKey, &disk) &&
			disk.Resp.SchemaVersion == WorkspaceEpochsSchemaVersion &&
			disk.Resp.HeadSHA == headSHA {
			loaded := &wsIndexState{
				resp:       disk.Resp,
				rawEpochs:  disk.Resp.Epochs,
				comps:      disk.Comps,
				anchorSHA:  anchorKey,
				headSHA:    headSHA,
				absRoot:    sp.RepoRoot,
				matcherRef: newWorkspaceMatcher(disk.Comps),
			}
			wsCacheMu.Lock()
			if len(wsIndexCache) >= workspaceIndexCacheMax {
				wsIndexCache = map[string]*wsIndexState{}
			}
			wsIndexCache[key] = loaded
			wsCacheMu.Unlock()
			return loaded, nil
		}

		built, bErr := buildWorkspaceIndexUncached(ctx, opts, sp, t0)
		if bErr != nil {
			return nil, bErr
		}
		wsCacheMu.Lock()
		if len(wsIndexCache) >= workspaceIndexCacheMax {
			wsIndexCache = map[string]*wsIndexState{}
		}
		wsIndexCache[key] = built
		wsCacheMu.Unlock()
		_ = PutDiskCacheJSON(sp.RepoRoot, "workspace_epochs", diskKey, diskWorkspaceIndex{
			Resp:  built.resp,
			Comps: built.comps,
		})
		return built, nil
	})
	if sfErr != nil {
		return nil, sfErr
	}
	return st, nil
}

func buildWorkspaceIndexUncached(ctx context.Context, opts WorkspaceEpochOptions, sp *commitSpineCache, t0 time.Time) (*wsIndexState, error) {
	headSHA := sp.PinnedHeadSHA
	gr := newGitRunner(opts.RepoRoot)
	var comps []CodebaseComponentNode
	if mesh, mErr := BuildCodebaseMesh(ctx, CodebaseMeshOptions{RepoRoot: opts.RepoRoot, Rev: "HEAD", PinnedHeadSHA: headSHA}); mErr == nil {
		comps = mesh.Components
	}
	matcher := newWorkspaceMatcher(comps)

	var anchorPtr *DecapodAnchor
	anchorSHA := ""
	if sp.Anchor.AnchorSHA != "" {
		a := sp.Anchor
		anchorPtr = &a
		anchorSHA = strings.ToLower(sp.Anchor.AnchorSHA)
	}

	rangeArg := headSHA
	anchorIncluded := false
	if anchorSHA != "" && wsCommitSHAPattern.MatchString(anchorSHA) {
		anchorIncluded = true
		if _, e := gr.run(ctx, "rev-parse", "--verify", "--quiet", anchorSHA+"^"); e == nil {
			rangeArg = anchorSHA + "^.." + headSHA
		}
	}

	totalExact := 0
	if out, e := gr.run(ctx, "rev-list", "--count", rangeArg); e == nil {
		totalExact, _ = strconv.Atoi(strings.TrimSpace(string(out)))
	}
	limitArg := "-n" + strconv.Itoa(workspaceMaxIndexedCommits)
	raw, err := gr.run(ctx, "log", "--reverse", "--first-parent", limitArg, rangeArg, wsLogFormat)
	if err != nil {
		return nil, err
	}
	all := parseWorkspaceGitLog(string(raw))
	if totalExact == 0 {
		totalExact = len(all)
	}
	if float64(len(all)) < math.Max(24, float64(totalExact)*0.45) && totalExact <= workspaceMaxIndexedCommits {
		if fullRaw, e := gr.run(ctx, "log", "--reverse", limitArg, rangeArg, wsLogFormat); e == nil {
			all = parseWorkspaceGitLog(string(fullRaw))
		}
	}

	totalIndexed := len(all)
	epochTarget := 0
	switch {
	case totalIndexed >= 400:
		epochTarget = 14
	case totalIndexed >= 80:
		epochTarget = 10
	default:
		epochTarget = maxInt(4, minInt(8, totalIndexed))
	}
	chunk := maxInt(1, int(math.Ceil(float64(totalIndexed)/float64(epochTarget))))

	epochs := []WorkspaceEpoch{}
	for i := 0; i < totalIndexed; i += chunk {
		slice := all[i:minInt(totalIndexed, i+chunk)]
		if len(slice) == 0 {
			continue
		}
		epochs = append(epochs, buildWorkspaceEpoch(ctx, gr, matcher, len(epochs), slice, anchorSHA))
	}

	var recent []wsCommit
	if out, e := gr.run(ctx, "log", "-n", strconv.Itoa(workspaceRecentCommits), "--reverse", headSHA, wsLogFormat); e == nil {
		recent = parseWorkspaceGitLog(string(out))
	}
	contributions := groupWorkspaceCommitsIntoUnits(ctx, gr, recent, matcher, anchorSHA, workspaceRecentMaxUnits, "contrib")

	var specs []string
	specPath := map[string]string{}
	for _, c := range comps {
		files := c.Files
		if len(files) > workspaceFileDetailsPerComp {
			files = files[:workspaceFileDetailsPerComp]
		}
		for _, fp := range files {
			if len(specs) >= workspaceFileDetailsMax {
				break
			}
			if ValidateWorkspacePath(fp) != nil {
				continue
			}
			s := headSHA + ":" + fp
			if _, dup := specPath[s]; dup {
				continue
			}
			specPath[s] = fp
			specs = append(specs, s)
		}
	}
	fileDetails := map[string]WorkspaceFileDetail{}
	if blobs, e := gr.batchReadObjects(ctx, specs); e == nil {
		for _, s := range specs {
			data, ok := blobs[s]
			if !ok || bytes.IndexByte(data, 0) >= 0 {
				continue
			}
			fileDetails[specPath[s]] = ExtractWorkspaceSymbols(string(data), workspaceFileDetailSymbolsMax)
		}
	}

	ratio := 1.0
	if totalExact > 0 {
		ratio = math.Min(1, math.Round(float64(totalIndexed)/float64(totalExact)*10000)/10000)
	}
	totalGoverned := totalExact
	var preDecapod *int
	if anchorPtr != nil {
		if anchorPtr.GovernedCommitCount > 0 {
			totalGoverned = anchorPtr.GovernedCommitCount
		}
		n := anchorPtr.PreDecapodCommitCount
		preDecapod = &n
	}
	capped := totalExact > totalIndexed && totalIndexed >= workspaceMaxIndexedCommits
	disclosure := "The selected Git range is partitioned into bounded progressive epochs. Git commits, task mentions and checkpoint trailers are source observations. Custody and governance time require separate evidence."
	if capped {
		disclosure += fmt.Sprintf(" Index bounded to the most recent %d commits of %d; older Git commits are not partitioned.", totalIndexed, totalExact)
	}

	repoName := sp.RepoName
	resp := WorkspaceEpochIndexResponse{
		SchemaVersion:             WorkspaceEpochsSchemaVersion,
		ReadOnly:                  true,
		RepoKey:                   workspaceRepoKey,
		Repository:                repoName,
		HeadSHA:                   headSHA,
		HeadShort:                 wsShort8(headSHA),
		Anchor:                    anchorPtr,
		AnchorSHA:                 wsStrPtr(anchorSHA),
		AnchorIncluded:            anchorIncluded,
		TotalGovernedCommitsExact: totalExact,
		TotalIndexedCommits:       totalIndexed,
		CoverageRatio:             ratio,
		EpochCount:                len(epochs),
		Epochs:                    epochs,
		Contributions:             contributions,
		FileDetails:               fileDetails,
		Coverage: WorkspaceEpochCoverage{
			SampledCommits:                     len(recent),
			ContributionUnits:                  len(contributions),
			IndexedEpochCommits:                totalIndexed,
			EpochCount:                         len(epochs),
			FullHistoryProgressivelyAccessible: !capped,
			TotalGovernedCommits:               totalGoverned,
			PreDecapodCommitCount:              preDecapod,
			IndexCapped:                        capped,
			Disclosure:                         disclosure,
		},
		ComputeMs: float64(time.Since(t0).Microseconds()) / 1000.0,
	}
	st := &wsIndexState{resp: resp, rawEpochs: epochs, comps: comps, anchorSHA: anchorSHA, headSHA: headSHA, absRoot: sp.RepoRoot, matcherRef: matcher}
	return st, nil
}

func buildWorkspaceEpoch(ctx context.Context, gr *gitRunner, matcher *wsMatcher, idx int, slice []wsCommit, anchorSHA string) WorkspaceEpoch {
	first, last := slice[0], slice[len(slice)-1]
	checkpoints, prLinked, unlinked, releases := 0, 0, 0, 0
	authors := map[string]bool{}
	for _, c := range slice {
		authors[c.Author] = true
		switch {
		case c.Checkpoint != nil:
			checkpoints++
		case c.PRNumber != nil || c.TaskID != nil:
			prLinked++
		case wsReleasePattern.MatchString(c.Subject):
			releases++
		default:
			unlinked++
		}
	}

	compCounts := map[string]int{}
	filesTouched := 0
	touchesSpecs, touchesGov := false, false
	names, err := gr.run(ctx, "diff", "--name-only", "--no-ext-diff", "--no-textconv", first.SHA+"^", last.SHA)
	if err == nil {
		for _, fp := range strings.Split(string(names), "\n") {
			if fp == "" {
				continue
			}
			filesTouched++
			if strings.HasPrefix(fp, ".decapod/managed/specs/") {
				touchesSpecs = true
			}
			if fp == ".decapod/governance.json" {
				touchesGov = true
			}
			if cid := matcher.match(fp); cid != "" {
				compCounts[cid]++
			}
		}
	} else if out, e := gr.run(ctx, "show", "--name-only", "--no-ext-diff", "--no-textconv", "--format=", first.SHA); e == nil {
		for _, fp := range strings.Split(string(out), "\n") {
			if fp == "" {
				continue
			}
			filesTouched++
			if cid := matcher.match(fp); cid != "" {
				compCounts[cid]++
			}
		}
	}

	top := make([]WorkspaceTopComponent, 0, len(compCounts))
	for id, n := range compCounts {
		top = append(top, WorkspaceTopComponent{ComponentID: id, FilesTouched: n})
	}
	sort.SliceStable(top, func(i, j int) bool {
		if top[i].FilesTouched != top[j].FilesTouched {
			return top[i].FilesTouched > top[j].FilesTouched
		}
		return top[i].ComponentID < top[j].ComponentID
	})
	if len(top) > 12 {
		top = top[:12]
	}
	compIDs := make([]string, 0, len(top))
	for _, t := range top {
		compIDs = append(compIDs, t.ComponentID)
	}

	class := "unlinked_observed"
	switch {
	case checkpoints > 0:
		class = workspaceCheckpointTrailerObserved
	case prLinked > 0:
		class = "pr_linked_no_checkpoint"
	case releases > 0:
		class = "release_cut"
	}

	containsAnchor := idx == 0
	if anchorSHA != "" {
		containsAnchor = false
		for _, c := range slice {
			if c.SHA == anchorSHA {
				containsAnchor = true
				break
			}
		}
	}
	n := fmt.Sprintf("%02d", idx+1)
	return WorkspaceEpoch{
		EpochID:               fmt.Sprintf("epoch_%s_%s_%s_%s", workspaceRepoKey, n, first.ShortSHA, last.ShortSHA),
		Index:                 idx,
		Label:                 fmt.Sprintf("E%s · %s", n, wsDay(first.Date)),
		DateStart:             first.Date,
		DateEnd:               last.Date,
		FromSHA:               first.SHA,
		FromShort:             first.ShortSHA,
		ToSHA:                 last.SHA,
		ToShort:               last.ShortSHA,
		CommitCount:           len(slice),
		CheckpointCount:       checkpoints,
		PRLinkedCount:         prLinked,
		UnlinkedCount:         unlinked,
		AuthorsCount:          len(authors),
		FilesTouchedCount:     filesTouched,
		TouchesSpecs:          touchesSpecs,
		TouchesGovernance:     touchesGov,
		EpistemicClass:        class,
		Headline:              last.Subject,
		GenesisSubject:        first.Subject,
		ContainsAnchor:        containsAnchor,
		TopComponents:         top,
		ComponentIDs:          compIDs,
		SourceClockSpan:       wsDay(first.Date) + " .. " + wsDay(last.Date),
		GovernanceClockLatest: nil,
		commits:               slice,
	}
}

func BuildWorkspaceEpochDetail(ctx context.Context, opts WorkspaceEpochOptions, epochID string) (WorkspaceEpochDetailResponse, bool, error) {
	st, err := loadWorkspaceIndex(ctx, opts)
	if err != nil {
		return WorkspaceEpochDetailResponse{}, false, err
	}
	dkey := st.absRoot + "|" + st.headSHA + "|" + epochID
	wsCacheMu.Lock()
	if hit, ok := wsDetailCache[dkey]; ok {
		wsCacheMu.Unlock()
		return hit, true, nil
	}
	wsCacheMu.Unlock()

	var raw *WorkspaceEpoch
	for i := range st.rawEpochs {
		if st.rawEpochs[i].EpochID == epochID {
			raw = &st.rawEpochs[i]
			break
		}
	}
	if raw == nil {
		return WorkspaceEpochDetailResponse{}, false, nil
	}

	gr := newGitRunner(opts.RepoRoot)
	all := raw.commits
	chosen := all
	sampled := false
	if len(all) > workspaceDetailMaxResolved {
		sampled = true
		picked := map[string]bool{all[0].SHA: true, all[len(all)-1].SHA: true}
		step := maxInt(1, len(all)/44)
		for i := 0; i < len(all) && len(picked) < workspaceDetailMaxResolved; i += step {
			picked[all[i].SHA] = true
		}
		chosen = make([]wsCommit, 0, len(picked))
		for _, c := range all {
			if picked[c.SHA] {
				chosen = append(chosen, c)
			}
		}
	}

	mesh, err := BuildCodebaseMesh(ctx, CodebaseMeshOptions{RepoRoot: opts.RepoRoot, Rev: raw.ToSHA, PinnedHeadSHA: st.headSHA})
	if err != nil || mesh.Revision.SHA != raw.ToSHA {
		return WorkspaceEpochDetailResponse{}, false, ErrWorkspaceNotFound
	}
	selected := *st
	selected.comps = append([]CodebaseComponentNode(nil), st.comps...)
	current := map[string]bool{}
	for _, c := range st.comps {
		current[wsCompID(c)] = true
	}
	for _, c := range mesh.Components {
		if !current[wsCompID(c)] && c.ChangeKind != "removed" {
			c.FileCount = 0
			c.Files = nil
			c.SourceBytes = 0
			selected.comps = append(selected.comps, c)
		}
	}
	selected.matcherRef = newWorkspaceMatcher(mesh.Components)
	contributions := groupWorkspaceCommitsIntoUnits(ctx, gr, chosen, selected.matcherRef, st.anchorSHA, workspaceDetailMaxUnits, fmt.Sprintf("ep%02d", raw.Index+1))
	arch := buildWorkspaceEpochArchitecture(ctx, gr, &selected, raw, contributions)
	if arch.RevisionSHA == "" {
		return WorkspaceEpochDetailResponse{}, false, ErrWorkspaceNotFound
	}
	arch.Summary.TotalHeadComponents = len(st.comps)

	disclosure := fmt.Sprintf("Resolved all %d commits (%d full DAG commits) in %s with exact git ls-tree architectural transformation, rename detection, and independent source/governance clocks.", len(all), arch.FullDAGCommitsInEpoch, raw.Label)
	if sampled {
		disclosure = fmt.Sprintf("Resolved %d representative commits (always including epoch boundaries) across %d indexed commits (%d full DAG commits) in %s; unlinked commits remain strictly unattributed.", len(chosen), len(all), arch.FullDAGCommitsInEpoch, raw.Label)
	}
	detail := WorkspaceEpochDetailResponse{
		SchemaVersion:              WorkspaceEpochDetailSchemaVersion,
		ReadOnly:                   true,
		RepoKey:                    workspaceRepoKey,
		EpochID:                    raw.EpochID,
		Index:                      raw.Index,
		Label:                      raw.Label,
		FromSHA:                    raw.FromSHA,
		FromShort:                  raw.FromShort,
		ToSHA:                      raw.ToSHA,
		ToShort:                    raw.ToShort,
		DateStart:                  raw.DateStart,
		DateEnd:                    raw.DateEnd,
		TotalCommitsInEpoch:        len(all),
		ResolvedCommitsCount:       len(chosen),
		BoundedSampled:             sampled,
		Contributions:              contributions,
		ArchitectureTransformation: arch,
		CoverageDisclosure:         disclosure,
	}
	wsCacheMu.Lock()
	if len(wsDetailCache) >= workspaceDetailCacheMax {
		wsDetailCache = map[string]WorkspaceEpochDetailResponse{}
	}
	wsDetailCache[dkey] = detail
	wsCacheMu.Unlock()
	return detail, true, nil
}

func snapshotWorkspaceTree(ctx context.Context, gr *gitRunner, absRoot, rev string, matcher *wsMatcher) *wsTreeSnap {
	key := absRoot + "|" + rev
	wsCacheMu.Lock()
	if hit, ok := wsTreeCache[key]; ok {
		wsCacheMu.Unlock()
		return hit
	}
	wsCacheMu.Unlock()
	snap := &wsTreeSnap{byComp: map[string]*wsCompSize{}, unmatchedSample: []string{}}
	if entries, err := gr.listTreeAtCommit(ctx, rev); err == nil {
		for _, e := range entries {
			snap.totalFiles++
			snap.totalBytes += e.Size
			if cid := matcher.match(e.Path); cid != "" {
				ex := snap.byComp[cid]
				if ex == nil {
					ex = &wsCompSize{}
					snap.byComp[cid] = ex
				}
				ex.files++
				ex.bytes += e.Size
			} else {
				snap.unmatchedCount++
				if len(snap.unmatchedSample) < 18 {
					snap.unmatchedSample = append(snap.unmatchedSample, e.Path)
				}
			}
		}
	} else {
		return nil
	}
	wsCacheMu.Lock()
	if len(wsTreeCache) >= workspaceTreeCacheMax {
		wsTreeCache = map[string]*wsTreeSnap{}
	}
	wsTreeCache[key] = snap
	wsCacheMu.Unlock()
	return snap
}

func buildWorkspaceEpochArchitecture(ctx context.Context, gr *gitRunner, st *wsIndexState, raw *WorkspaceEpoch, contributions []WorkspaceContribution) WorkspaceEpochArchitecture {
	matcher := st.matcherRef
	curSnap := snapshotWorkspaceTree(ctx, gr, st.absRoot+"|"+raw.ToSHA, raw.ToSHA, matcher)
	prevRef := ""
	if raw.Index > 0 {
		prevRef = st.rawEpochs[raw.Index-1].ToSHA
	} else if out, err := gr.run(ctx, "rev-parse", "--verify", "--quiet", raw.FromSHA+"^"); err == nil {
		prevRef = strings.TrimSpace(string(out))
	}
	prevSnap := &wsTreeSnap{byComp: map[string]*wsCompSize{}, unmatchedSample: []string{}}
	if prevRef != "" {
		prevSnap = snapshotWorkspaceTree(ctx, gr, st.absRoot+"|"+raw.ToSHA, prevRef, matcher)
	}

	if curSnap == nil || prevSnap == nil {
		return WorkspaceEpochArchitecture{}
	}
	fullDAG, firstParent := raw.CommitCount, raw.CommitCount
	span := raw.ToSHA
	if prevRef != "" {
		span = prevRef + ".." + raw.ToSHA
	}
	if out, err := gr.run(ctx, "rev-list", "--count", span); err == nil {
		if n, e := strconv.Atoi(strings.TrimSpace(string(out))); e == nil {
			fullDAG = n
		}
	}
	if out, err := gr.run(ctx, "rev-list", "--count", "--first-parent", span); err == nil {
		if n, e := strconv.Atoi(strings.TrimSpace(string(out))); e == nil {
			firstParent = n
		}
	}

	type cstat struct {
		units, checkpoints, unlinked int
		epistemic                    string
	}
	cstats := map[string]*cstat{}
	for _, u := range contributions {
		for _, cid := range u.ComponentIDs {
			ex := cstats[cid]
			if ex == nil {
				ex = &cstat{epistemic: u.EpistemicClass}
				cstats[cid] = ex
			}
			ex.units++
			if u.CheckpointCount > 0 {
				ex.checkpoints += u.CheckpointCount
			} else {
				ex.unlinked++
			}
			if u.EpistemicClass == workspaceCheckpointTrailerObserved {
				ex.epistemic = workspaceCheckpointTrailerObserved
			}
		}
	}
	touchedSet := map[string]bool{}
	for _, id := range raw.ComponentIDs {
		touchedSet[id] = true
	}

	states := map[string]WorkspaceComponentState{}
	var sum WorkspaceArchSummary
	for _, c := range st.comps {
		fullID := wsCompID(c)
		shortID := fullID
		if i := strings.Index(fullID, "::codebase_component::"); i >= 0 {
			shortID = fullID[i+len("::codebase_component::"):]
		}
		headFiles := c.FileCount
		if headFiles == 0 {
			headFiles = len(c.Files)
		}
		headBytes := c.SourceBytes
		cur := wsCompSize{}
		if v := curSnap.byComp[fullID]; v != nil {
			cur = *v
		}
		prev := wsCompSize{}
		if v := prevSnap.byComp[fullID]; v != nil {
			prev = *v
		}
		cs := cstats[fullID]
		touched := touchedSet[fullID] || cs != nil

		status := "preexisting_unchanged"
		switch {
		case cur.files == 0:
			status = "absent_at_epoch"
			sum.AbsentAtEpoch++
		case prev.files == 0:
			status = "born_in_epoch"
			sum.BornInEpoch++
		case touched || cur.files != prev.files || cur.bytes != prev.bytes:
			status = "transformed_in_epoch"
			sum.TransformedInEpoch++
		default:
			sum.PreexistingUnchanged++
		}
		scale := 0.0
		if cur.files > 0 && headBytes > 0 {
			r := math.Round(float64(cur.bytes)/float64(headBytes)*1000) / 1000
			scale = math.Min(1.35, math.Max(0.32, r))
		}
		attribution := raw.EpistemicClass
		switch {
		case status == "absent_at_epoch":
			attribution = "absent_at_epoch"
		case status == "preexisting_unchanged":
			attribution = "pre_window_baseline"
		case cs != nil && cs.epistemic != "":
			attribution = cs.epistemic
		}
		cstate := WorkspaceComponentState{
			CanonicalID:        fullID,
			ComponentID:        shortID,
			Status:             status,
			FilesAtEpoch:       cur.files,
			BytesAtEpoch:       cur.bytes,
			FilesAtPrev:        prev.files,
			BytesAtPrev:        prev.bytes,
			FilesAtHead:        headFiles,
			BytesAtHead:        headBytes,
			FilesDeltaFromPrev: cur.files - prev.files,
			BytesDeltaFromPrev: cur.bytes - prev.bytes,
			ScaleRatioVsHead:   scale,
			AttributionClass:   attribution,
		}
		if cs != nil {
			cstate.ResolvedUnitsTouching = cs.units
			cstate.CheckpointsTouching = cs.checkpoints
			cstate.UnlinkedTouching = cs.unlinked
		}
		states[shortID] = cstate
	}
	sum.TotalHeadComponents = len(st.comps)

	mode := "full_dag_ancestry"
	if fullDAG > firstParent {
		mode = "first_parent_mainline"
	}
	prevLabel := "empty root"
	if prevRef != "" {
		prevLabel = wsShort8(prevRef)
	}
	sample := curSnap.unmatchedSample
	if len(sample) > 8 {
		sample = sample[:8]
	}
	disclosure := fmt.Sprintf("Exact git ls-tree snapshot at %s compared against %s. First-parent commits=%d, full Git DAG commits=%d. %d HEAD components did not yet exist; %d born; %d transformed; %d unchanged baseline. %d historical files at %s map outside the selected inventory (removed/renamed/root).",
		raw.ToShort, prevLabel, firstParent, fullDAG, sum.AbsentAtEpoch, sum.BornInEpoch, sum.TransformedInEpoch, sum.PreexistingUnchanged, curSnap.unmatchedCount, raw.ToShort)

	var prevPtr, prevShortPtr *string
	if prevRef != "" {
		p, s := prevRef, wsShort8(prevRef)
		prevPtr, prevShortPtr = &p, &s
	}
	return WorkspaceEpochArchitecture{
		SchemaVersion:               WorkspaceEpochArchSchemaVersion,
		RepoKey:                     workspaceRepoKey,
		EpochID:                     raw.EpochID,
		RevisionSHA:                 raw.ToSHA,
		RevisionShort:               raw.ToShort,
		PrevRevisionSHA:             prevPtr,
		PrevRevisionShort:           prevShortPtr,
		CoverageMode:                mode,
		FirstParentCommitsInEpoch:   firstParent,
		FullDAGCommitsInEpoch:       fullDAG,
		TreeFilesAtEpoch:            curSnap.totalFiles,
		TreeBytesAtEpoch:            curSnap.totalBytes,
		RemovedOrUnmappedFilesCount: curSnap.unmatchedCount,
		RemovedOrUnmappedSample:     append([]string{}, sample...),
		Summary:                     sum,
		ComponentStates:             states,
		EpistemicDisclosure:         disclosure,
	}
}

func resolveWorkspaceRev(ctx context.Context, gr *gitRunner, rev string) (string, error) {
	r := strings.TrimSpace(rev)
	if err := ValidateWorkspaceRev(r); err != nil {
		return "", err
	}
	if r == "" || strings.EqualFold(r, "HEAD") {
		_, _, head, err := gr.detectDefaultBranch(ctx)
		if err != nil {
			return "", err
		}
		return head, nil
	}
	resolved, err := resolveHistoryPin(ctx, gr, r, "")
	if err != nil {
		if errors.Is(err, ErrWorkspaceAmbiguousRevision) {
			return "", ErrWorkspaceAmbiguousRevision
		}
		return "", ErrWorkspaceNotFound
	}
	return resolved, nil
}

func readWorkspaceBlob(ctx context.Context, gr *gitRunner, rev, p string) ([]byte, error) {
	spec := rev + ":" + p
	typ, err := gr.run(ctx, "cat-file", "-t", spec)
	if err != nil || strings.TrimSpace(string(typ)) != "blob" {
		return nil, ErrWorkspaceNotFound
	}

	data, err := gr.run(ctx, "cat-file", "blob", spec)
	if err != nil {
		return nil, ErrWorkspaceNotFound
	}
	return data, nil
}

func ReadWorkspaceSource(ctx context.Context, repoRoot, rev, filePath string, line int) (WorkspaceSourceResponse, error) {
	if err := ValidateWorkspacePath(filePath); err != nil {
		return WorkspaceSourceResponse{}, err
	}
	if err := ValidateWorkspaceRev(strings.TrimSpace(rev)); err != nil {
		return WorkspaceSourceResponse{}, err
	}
	gr := newGitRunner(repoRoot)
	target, err := resolveWorkspaceRev(ctx, gr, rev)
	if err != nil {
		return WorkspaceSourceResponse{}, err
	}
	data, err := readWorkspaceBlob(ctx, gr, target, filePath)
	if err != nil {
		return WorkspaceSourceResponse{}, err
	}
	if line < 1 {
		line = 1
	}
	if line > workspaceMaxFocusLine {
		line = workspaceMaxFocusLine
	}
	lines := strings.Split(string(data), "\n")
	winStart := 0
	if line > 1 {
		winStart = maxInt(0, line-12)
	}
	if winStart >= len(lines) {

		winStart = maxInt(0, len(lines)-12)
	}
	winEnd := minInt(len(lines), winStart+workspaceSourceWindow)
	return WorkspaceSourceResponse{
		SchemaVersion: WorkspaceSourceSchemaVersion,
		Repository:    gr.detectRepoName(ctx),
		Revision:      target,
		Path:          filePath,
		TotalLines:    len(lines),
		StartLine:     winStart + 1,
		FocusLine:     line,
		Truncated:     winEnd < len(lines) || winStart > 0,
		Content:       strings.Join(lines[winStart:winEnd], "\n"),
	}, nil
}

func ReadWorkspaceCommitDiff(ctx context.Context, repoRoot, sha string) (WorkspaceDiffResponse, error) {
	return ReadWorkspaceDiffPage(ctx, repoRoot, sha, "", 0)
}

func focusedRename(ctx context.Context, gr *gitRunner, parent, commit, path string) (string, error) {
	const budget = 4 << 20
	cmd, err := gr.command(ctx, "diff-tree", "--no-commit-id", "-r", "--find-renames", "--diff-filter=R", "--name-status", "-z", parent, commit, "--")
	if err != nil {
		return "", err
	}
	out, err := cmd.StdoutPipe()
	if err != nil {
		return "", err
	}
	if err = cmd.Start(); err != nil {
		return "", err
	}
	b, err := io.ReadAll(io.LimitReader(out, budget+1))
	if err != nil || len(b) > budget {
		_ = cmd.Process.Kill()
		_ = cmd.Wait()
		return "", ErrWorkspaceNotFound
	}
	if err = cmd.Wait(); err != nil {
		return "", err
	}
	next := func() string {
		var part []byte
		part, b, _ = bytes.Cut(b, []byte{0})
		return string(part)
	}
	for len(b) > 0 {
		status, from, to := next(), next(), next()
		if !strings.HasPrefix(status, "R") || from == "" || to == "" {
			return "", ErrWorkspaceNotFound
		}
		if from == path || to == path {
			other := from
			if from == path {
				other = to
			}
			if err = ValidateWorkspacePath(other); err != nil {
				return "", err
			}
			return other, nil
		}
	}
	return "", nil
}

func ReadWorkspaceDiffPage(ctx context.Context, repoRoot, sha, path string, offset int) (WorkspaceDiffResponse, error) {
	return ReadWorkspaceDiffPageWithParent(ctx, repoRoot, sha, "", path, offset)
}

func ReadWorkspaceDiffPageWithParent(ctx context.Context, repoRoot, sha, parentSha, path string, offset int) (WorkspaceDiffResponse, error) {
	var result WorkspaceDiffResponse
	if err := ValidateWorkspaceSHA(sha); err != nil {
		return result, err
	}
	if parentSha != "" {
		if err := ValidateWorkspaceSHA(parentSha); err != nil {
			return result, err
		}
	}
	if path != "" {
		if err := ValidateWorkspacePath(path); err != nil {
			return result, err
		}
	}
	const maxBytes = 4 << 20
	if offset < 0 || offset > maxBytes || offset%workspaceDiffMaxLines != 0 {
		return result, ErrWorkspaceInvalidPath
	}
	ctx, cancel := context.WithTimeout(ctx, gitCmdTimeout)
	defer cancel()
	gr := newGitRunner(repoRoot)
	id, err := resolveHistoryPin(ctx, gr, sha, "")
	if err != nil {
		if errors.Is(err, ErrWorkspaceAmbiguousRevision) {
			return result, ErrWorkspaceAmbiguousRevision
		}
		return result, ErrWorkspaceNotFound
	}
	header, err := gr.run(ctx, "show", "-s", "--format=%T %P", id)
	fields := strings.Fields(string(header))
	if err != nil || len(fields) == 0 {
		return result, ErrWorkspaceNotFound
	}
	parents := fields[1:]
	result = WorkspaceDiffResponse{SchemaVersion: WorkspaceDiffSchemaVersion, Repository: gr.detectRepoName(ctx), SHA: id, TreeSHA: fields[0], Parents: parents, Comparison: "root", Path: path, Offset: offset}
	args := []string{"-c", "core.quotePath=false", "diff-tree", "--root", "--no-commit-id", "-r", "--find-renames", "--unified=2", "--patch", "--no-ext-diff", "--no-textconv", "--no-color"}
	if parentSha != "" {
		resolvedParent, pErr := resolveHistoryPin(ctx, gr, parentSha, "")
		if pErr != nil {
			if errors.Is(pErr, ErrWorkspaceAmbiguousRevision) {
				return WorkspaceDiffResponse{}, ErrWorkspaceAmbiguousRevision
			}
			return WorkspaceDiffResponse{}, ErrWorkspaceNotFound
		}
		matchedParent := ""
		for _, candidate := range parents {
			if candidate == resolvedParent {
				matchedParent = candidate
				break
			}
		}
		if matchedParent == "" {
			return WorkspaceDiffResponse{}, ErrWorkspaceNotFound
		}
		result.ParentSHA = matchedParent
		if len(parents) > 0 && matchedParent == parents[0] {
			result.Comparison = "first_parent"
		} else {
			result.Comparison = "selected_parent"
		}
		args = append(args, matchedParent)
	} else if len(parents) > 0 {
		result.ParentSHA = parents[0]
		result.Comparison = "first_parent"
		args = append(args, parents[0])
	}
	args = append(args, id, "--")
	if path != "" {
		args = append(args, ":(literal)"+path)
		if result.ParentSHA != "" {
			paired, lookupErr := focusedRename(ctx, gr, result.ParentSHA, id, path)
			if lookupErr != nil {
				result.Limit = "Cannot resolve both sides of this comparison. Open the whole comparison."
				result.Truncated = true
				return result, nil
			}
			if paired != "" {
				args = append(args, ":(literal)"+paired)
			}
		}
	}
	cmd, err := gr.command(ctx, args...)
	if err != nil {
		return WorkspaceDiffResponse{}, err
	}
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return WorkspaceDiffResponse{}, err
	}
	if err = cmd.Start(); err != nil {
		return WorkspaceDiffResponse{}, err
	}
	data, readErr := io.ReadAll(io.LimitReader(stdout, maxBytes+1))
	if readErr != nil || len(data) > maxBytes {
		cancel()
		_ = cmd.Wait()
		result.Truncated = true
		result.Limit = "Comparison exceeds 4 MiB. Select a file or inspect locally."
		return result, nil
	}
	if err = cmd.Wait(); err != nil {
		return WorkspaceDiffResponse{}, ErrWorkspaceNotFound
	}
	if !utf8.Valid(data) {
		result.Limit = "Unsupported patch encoding"
		return result, nil
	}

	scan := bufio.NewScanner(bytes.NewReader(data))
	scan.Buffer(nil, 256<<10)
	var page []string
	oldLine, newLine := 0, 0
	oldPath, newPath := "", ""
	currentHunk := ""
	for scan.Scan() {
		line := scan.Text()
		if result.TotalLines == offset {
			result.OldLine = oldLine
			result.NewLine = newLine
			result.OldPath = oldPath
			result.NewPath = newPath
			result.Hunk = currentHunk
		}
		if result.TotalLines >= offset && len(page) < workspaceDiffMaxLines {
			page = append(page, line)
		}
		result.TotalLines++
		switch {
		case strings.HasPrefix(line, "diff --git "):
			oldLine, newLine = 0, 0
			oldPath, newPath = "", ""
			currentHunk = ""
		case strings.HasPrefix(line, "@@ "):
			groups := diffRange.FindStringSubmatch(line)
			if groups == nil {
				return WorkspaceDiffResponse{}, ErrWorkspaceNotFound
			}
			oldLine, _ = strconv.Atoi(groups[1])
			newLine, _ = strconv.Atoi(groups[3])
			currentHunk = groups[0]
		case oldLine != 0 || newLine != 0:
			if strings.HasPrefix(line, " ") || strings.HasPrefix(line, "-") {
				oldLine++
			}
			if strings.HasPrefix(line, " ") || strings.HasPrefix(line, "+") {
				newLine++
			}
		case strings.HasPrefix(line, "rename from "):
			oldPath = strings.TrimSpace(strings.TrimPrefix(line, "rename from "))
		case strings.HasPrefix(line, "rename to "):
			newPath = strings.TrimSpace(strings.TrimPrefix(line, "rename to "))
		case strings.HasPrefix(line, "--- /dev/null"):
			oldPath = ""
		case strings.HasPrefix(line, "+++ /dev/null"):
			newPath = ""
		case strings.HasPrefix(line, "--- a/"):
			oldPath = strings.TrimSuffix(line[6:], "\t")
		case strings.HasPrefix(line, "+++ b/"):
			newPath = strings.TrimSuffix(line[6:], "\t")
		}
	}
	if scan.Err() != nil {
		result.Limit = "Patch line exceeds 256 KiB"
		result.Truncated = true
		return result, nil
	}
	if offset > 0 && offset >= result.TotalLines {
		return WorkspaceDiffResponse{}, ErrWorkspaceNotFound
	}
	result.Diff = strings.Join(page, "\n")
	result.Truncated = result.TotalLines > offset+len(page)
	if result.Truncated && result.Limit == "" {
		nextOff := offset + workspaceDiffMaxLines
		result.NextOffset = &nextOff
	}
	return result, nil
}

var diffRange = regexp.MustCompile(`^@@ -([0-9]+)(,[0-9]+)? \+([0-9]+)(,[0-9]+)? @@`)

func ReadWorkspaceFileSymbols(ctx context.Context, repoRoot, rev, filePath string) (WorkspaceSymbolsResponse, error) {
	if err := ValidateWorkspacePath(filePath); err != nil {
		return WorkspaceSymbolsResponse{}, err
	}
	if err := ValidateWorkspaceRev(strings.TrimSpace(rev)); err != nil {
		return WorkspaceSymbolsResponse{}, err
	}
	gr := newGitRunner(repoRoot)
	target, err := resolveWorkspaceRev(ctx, gr, rev)
	if err != nil {
		return WorkspaceSymbolsResponse{}, err
	}
	data, err := readWorkspaceBlob(ctx, gr, target, filePath)
	if err != nil {
		return WorkspaceSymbolsResponse{}, err
	}
	d := ExtractWorkspaceSymbols(string(data), workspaceSymbolsMax)
	return WorkspaceSymbolsResponse{
		SchemaVersion: WorkspaceSymbolsSchemaVersion,
		Repository:    gr.detectRepoName(ctx),
		Revision:      target,
		Path:          filePath,
		LOC:           d.LOC,
		Symbols:       d.Symbols,
	}, nil
}
