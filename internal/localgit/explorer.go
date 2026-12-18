package localgit

import (
	"bufio"
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"sort"
	"strconv"
	"strings"
	"time"
)

const (
	MaxExplorerLiveChanges     = 500
	MaxExplorerCommittedDelta  = 500
	MaxExplorerTreeEntries     = 2000
	MaxExplorerSpecs           = 64
	MaxExplorerSymbols         = 250
	MaxExplorerDigestBytes     = 16 * 1024 * 1024
	MaxExplorerPreviewBytes    = 64 * 1024
	MaxExplorerPatchBytes      = 32 * 1024
	MaxExplorerGovernanceBytes = 2 * 1024 * 1024
	MaxExplorerSpecReadBytes   = 256 * 1024
	explorerSmallRehashBytes   = 256 * 1024
	explorerGitTimeout         = 10 * time.Second
)

var (
	ErrInvalidWorktreeID = errors.New("invalid worktree identifier")
	ErrWorktreeNotFound  = errors.New("requested worktree was not discovered")
	ErrInvalidBaseline   = errors.New("invalid baseline reference")
	ErrBaselineNotFound  = errors.New("requested baseline reference was not found")
	ErrInvalidState      = errors.New("invalid change state filter")
	ErrInvalidPath       = errors.New("invalid repository-relative path")
	ErrSensitivePath     = errors.New("sensitive file content is excluded from read-only exploration")
	ErrSymlinkRejected   = errors.New("symlink paths are rejected by the confined workspace reader")

	safeWorktreeIDPattern = regexp.MustCompile(`^[a-zA-Z0-9._-]{1,128}$`)
	safeBaselinePattern   = regexp.MustCompile(`^[a-zA-Z0-9._/-]{1,128}$`)

	goTypeRe     = regexp.MustCompile(`^type\s+([A-Za-z_][A-Za-z0-9_]*)\s+(struct|interface|\S+)`)
	goFuncRe     = regexp.MustCompile(`^func\s+(?:\([^)]*\)\s*)?([A-Za-z_][A-Za-z0-9_]*)\s*\(`)
	goConstRe    = regexp.MustCompile(`^const\s+([A-Za-z_][A-Za-z0-9_]*)\b`)
	jsExportFnRe = regexp.MustCompile(`^export\s+(?:async\s+)?function\s+([A-Za-z_$][A-Za-z0-9_$]*)\s*\(`)
	jsExportCtRe = regexp.MustCompile(`^export\s+(?:const|let|class)\s+([A-Za-z_$][A-Za-z0-9_$]*)\b`)
	rustItemRe   = regexp.MustCompile(`^pub(?:\([^)]*\))?\s+(?:async\s+)?(fn|struct|enum|trait|type)\s+([A-Za-z_][A-Za-z0-9_]*)`)
	pyDefRe      = regexp.MustCompile(`^(?:async\s+)?(def|class)\s+([A-Za-z_][A-Za-z0-9_]*)`)
)

type ObserveWorkspaceOptions struct {
	RepoRoot     string
	WorktreeID   string
	BaselineRef  string
	StateFilter  string
	InspectPath  string
	IncludePatch bool

	AfterInitialPassHook func()
}

type ObservedWorktree struct {
	ID          string `json:"worktree_id"`
	DisplayName string `json:"display_name"`
	Branch      string `json:"branch"`
	HeadSHA     string `json:"head_sha"`
	ShortHead   string `json:"short_head"`
	IsMain      bool   `json:"is_main"`
	IsSelected  bool   `json:"is_selected"`
	Detached    bool   `json:"detached,omitempty"`
	Bare        bool   `json:"bare,omitempty"`
	Locked      bool   `json:"locked,omitempty"`

	internalPath string
}

type ObservedBaseline struct {
	Ref             string `json:"ref"`
	CommitSHA       string `json:"commit_sha"`
	ShortSHA        string `json:"short_sha"`
	TreeSHA         string `json:"tree_sha"`
	CommitTimestamp string `json:"commit_timestamp,omitempty"`
	Subject         string `json:"subject,omitempty"`
	IsDefault       bool   `json:"is_default"`
	TreeEntryCount  int    `json:"tree_entry_count"`
	TreeTruncated   bool   `json:"tree_truncated,omitempty"`
}

type ObservedLiveFile struct {
	Path              string `json:"path"`
	ChangeState       string `json:"change_state"`
	StatusXY          string `json:"status_xy"`
	Staged            bool   `json:"staged"`
	Unstaged          bool   `json:"unstaged"`
	SHA256            string `json:"sha256,omitempty"`
	SizeBytes         int64  `json:"size_bytes"`
	MTime             string `json:"mtime,omitempty"`
	BaselineBlobSHA   string `json:"baseline_blob_sha,omitempty"`
	IndexBlobSHA      string `json:"index_blob_sha,omitempty"`
	DigestTruncated   bool   `json:"digest_truncated,omitempty"`
	SensitiveRedacted bool   `json:"sensitive_redacted,omitempty"`
	AnchorStatus      string `json:"anchor_status"`
}

type ObservedCommittedDelta struct {
	Path            string `json:"path"`
	OldPath         string `json:"old_path,omitempty"`
	ChangeKind      string `json:"change_kind"`
	BaselineBlobSHA string `json:"baseline_blob_sha,omitempty"`
	HeadBlobSHA     string `json:"head_blob_sha,omitempty"`
}

type ObservedSpecFile struct {
	Path         string   `json:"path"`
	Name         string   `json:"name"`
	SHA256       string   `json:"sha256,omitempty"`
	SizeBytes    int64    `json:"size_bytes"`
	MTime        string   `json:"mtime,omitempty"`
	ChangeState  string   `json:"change_state,omitempty"`
	Headings     []string `json:"headings"`
	AnchorStatus string   `json:"anchor_status"`
}

type ObservedGovernanceFile struct {
	Path         string `json:"path"`
	Present      bool   `json:"present"`
	SHA256       string `json:"sha256,omitempty"`
	SizeBytes    int64  `json:"size_bytes"`
	MTime        string `json:"mtime,omitempty"`
	ChangeState  string `json:"change_state,omitempty"`
	AnchorStatus string `json:"anchor_status"`
	Truncated    bool   `json:"truncated,omitempty"`
	RawBytes     []byte `json:"-"`
}

type ObservedSymbolRef struct {
	Path         string `json:"path"`
	Symbol       string `json:"symbol"`
	Kind         string `json:"kind"`
	Line         int    `json:"line"`
	Location     string `json:"location"`
	AnchorSHA256 string `json:"anchor_sha256,omitempty"`
	AnchorStatus string `json:"anchor_status"`
}

type ObservedFileAudit struct {
	Path              string `json:"path"`
	ChangeState       string `json:"change_state"`
	BaselinePresent   bool   `json:"baseline_present"`
	BaselineSHA256    string `json:"baseline_sha256,omitempty"`
	BaselineSizeBytes int64  `json:"baseline_size_bytes"`
	BaselineExcerpt   string `json:"baseline_excerpt,omitempty"`
	BaselineTruncated bool   `json:"baseline_truncated,omitempty"`
	BaselineBinary    bool   `json:"baseline_binary,omitempty"`
	LivePresent       bool   `json:"live_present"`
	LiveSHA256        string `json:"live_sha256,omitempty"`
	LiveSizeBytes     int64  `json:"live_size_bytes"`
	LiveMTime         string `json:"live_mtime,omitempty"`
	LiveExcerpt       string `json:"live_excerpt,omitempty"`
	LiveTruncated     bool   `json:"live_truncated,omitempty"`
	LiveBinary        bool   `json:"live_binary,omitempty"`
	PatchIncluded     bool   `json:"patch_included"`
	PatchExcerpt      string `json:"patch_excerpt,omitempty"`
	PatchTruncated    bool   `json:"patch_truncated,omitempty"`
	AnchorStatus      string `json:"anchor_status"`
}

type WorkspaceObservation struct {
	ObservedStartedAt     string                   `json:"observed_started_at"`
	ObservedCompletedAt   string                   `json:"observed_completed_at"`
	HeadBefore            string                   `json:"head_before"`
	HeadAfter             string                   `json:"head_after"`
	HeadChangedDuringRead bool                     `json:"head_changed_during_read"`
	FilesChangedDuring    []string                 `json:"files_changed_during_read"`
	NonAtomicWarning      bool                     `json:"non_atomic_warning"`
	NonAtomicDisclosure   string                   `json:"non_atomic_disclosure,omitempty"`
	Baseline              ObservedBaseline         `json:"baseline"`
	Worktrees             []ObservedWorktree       `json:"worktrees"`
	SelectedWorktree      ObservedWorktree         `json:"selected_worktree"`
	LiveChanges           []ObservedLiveFile       `json:"live_changes"`
	LiveChangesTotal      int                      `json:"live_changes_total"`
	LiveChangesTruncated  bool                     `json:"live_changes_truncated,omitempty"`
	CommittedDelta        []ObservedCommittedDelta `json:"committed_delta"`
	CommittedDeltaTotal   int                      `json:"committed_delta_total"`
	CommittedTruncated    bool                     `json:"committed_delta_truncated,omitempty"`
	Specs                 []ObservedSpecFile       `json:"specs"`
	GovernanceFile        ObservedGovernanceFile   `json:"governance_file"`
	SymbolReferences      []ObservedSymbolRef      `json:"symbol_references"`
	FileAudit             *ObservedFileAudit       `json:"file_audit,omitempty"`
}

func ValidateWorktreeID(raw string) bool {
	s := strings.TrimSpace(raw)
	if s == "" {
		return true
	}
	if strings.Contains(s, "..") {
		return false
	}
	return safeWorktreeIDPattern.MatchString(s)
}

func ValidateChangeStateFilter(raw string) bool {
	switch strings.TrimSpace(raw) {
	case "", "all", "staged", "unstaged", "untracked", "both_staged_and_unstaged", "deleted":
		return true
	default:
		return false
	}
}

func ValidateRepoRelativePath(raw string) bool {
	s := strings.TrimSpace(raw)
	if s == "" || len(s) > 512 {
		return false
	}
	if strings.HasPrefix(s, "/") || strings.HasPrefix(s, "-") || strings.Contains(s, "\\") {
		return false
	}
	for _, r := range s {
		if r < 0x20 || r == 0x7f {
			return false
		}
	}
	parts := strings.Split(s, "/")
	for _, seg := range parts {
		if seg == "" || seg == "." || seg == ".." {
			return false
		}
	}
	cleaned := path.Clean(s)
	if cleaned != s || cleaned == ".git" || strings.HasPrefix(cleaned, ".git/") {
		return false
	}
	return true
}

func IsSensitivePath(rel string) bool {
	clean := path.Clean(strings.TrimSpace(rel))
	lower := strings.ToLower(clean)
	if lower == ".git" || strings.HasPrefix(lower, ".git/") ||
		lower == ".decapod/data" || strings.HasPrefix(lower, ".decapod/data/") ||
		lower == ".decapod/sessions" || strings.HasPrefix(lower, ".decapod/sessions/") {
		return true
	}
	base := path.Base(lower)
	if base == ".env" || strings.HasPrefix(base, ".env.") ||
		base == ".npmrc" || base == ".netrc" || base == ".pypirc" ||
		base == "id_rsa" || base == "id_ed25519" || base == "id_ecdsa" ||
		strings.HasSuffix(base, ".pem") || strings.HasSuffix(base, ".key") ||
		strings.HasSuffix(base, ".p12") || strings.HasSuffix(base, ".pfx") ||
		strings.HasSuffix(base, ".jks") || strings.Contains(base, "credentials") ||
		strings.Contains(base, ".secret") {
		return true
	}
	return false
}

func ObserveWorkspace(ctx context.Context, opts ObserveWorkspaceOptions) (WorkspaceObservation, error) {
	if !ValidateWorktreeID(opts.WorktreeID) {
		return WorkspaceObservation{}, ErrInvalidWorktreeID
	}
	if !ValidateBaselineRef(opts.BaselineRef) {
		return WorkspaceObservation{}, ErrInvalidBaseline
	}
	if !ValidateChangeStateFilter(opts.StateFilter) {
		return WorkspaceObservation{}, ErrInvalidState
	}
	if opts.InspectPath != "" {
		if !ValidateRepoRelativePath(opts.InspectPath) {
			return WorkspaceObservation{}, ErrInvalidPath
		}
		if IsSensitivePath(opts.InspectPath) {
			return WorkspaceObservation{}, ErrSensitivePath
		}
	}

	repoRoot, err := filepath.Abs(opts.RepoRoot)
	if err != nil {
		return WorkspaceObservation{}, err
	}
	if resolved, evalErr := filepath.EvalSymlinks(repoRoot); evalErr == nil {
		repoRoot = resolved
	}
	repoPaths, err := Resolve(repoRoot)
	if err != nil {
		return WorkspaceObservation{}, err
	}

	startedAt := time.Now().UTC()

	worktrees, err := discoverWorktrees(ctx, repoRoot, repoPaths)
	if err != nil {
		return WorkspaceObservation{}, err
	}
	selectedIdx := selectWorktreeIndex(worktrees, strings.TrimSpace(opts.WorktreeID))
	if selectedIdx < 0 {
		return WorkspaceObservation{}, ErrWorktreeNotFound
	}
	worktrees[selectedIdx].IsSelected = true
	selected := worktrees[selectedIdx]

	selectedPaths, err := Resolve(selected.internalPath)
	if err != nil {
		return WorkspaceObservation{}, err
	}

	_, headBefore := ReadHead(selected.internalPath)
	if headBefore == "" {
		headBefore = selected.HeadSHA
	}

	baseline, baselineTree, err := resolveBaseline(ctx, repoRoot, repoPaths, strings.TrimSpace(opts.BaselineRef))
	if err != nil {
		return WorkspaceObservation{}, err
	}

	wtRoot, err := os.OpenRoot(selected.internalPath)
	if err != nil {
		return WorkspaceObservation{}, err
	}
	defer wtRoot.Close()

	type fileProbe struct {
		existed bool
		size    int64
		mtime   time.Time
		sha256  string
	}
	probed := map[string]fileProbe{}

	rawStatus, err := readLiveStatus(ctx, selected.internalPath, selectedPaths)
	if err != nil {
		return WorkspaceObservation{}, err
	}
	indexBlobs := readIndexBlobMap(ctx, selected.internalPath, selectedPaths)

	stateFilter := strings.TrimSpace(opts.StateFilter)
	if stateFilter == "all" {
		stateFilter = ""
	}
	liveByPath := map[string]string{}
	liveFiles := make([]ObservedLiveFile, 0, min(len(rawStatus), MaxExplorerLiveChanges))
	totalMatching := 0

	for _, st := range rawStatus {
		if !ValidateRepoRelativePath(st.Path) {
			continue
		}
		liveByPath[st.Path] = st.ChangeState
		if stateFilter != "" && st.ChangeState != stateFilter {
			continue
		}
		totalMatching++
		if len(liveFiles) >= MaxExplorerLiveChanges {
			continue
		}
		entry := ObservedLiveFile{
			Path:            st.Path,
			ChangeState:     st.ChangeState,
			StatusXY:        st.XY,
			Staged:          st.Staged,
			Unstaged:        st.Unstaged,
			BaselineBlobSHA: baselineTree[st.Path],
			IndexBlobSHA:    indexBlobs[st.Path],
			AnchorStatus:    "valid",
		}
		if IsSensitivePath(st.Path) {
			entry.SensitiveRedacted = true
			entry.AnchorStatus = "sensitive_excluded"
			liveFiles = append(liveFiles, entry)
			continue
		}
		if st.ChangeState == "deleted" {
			entry.AnchorStatus = "deleted"
			probed[st.Path] = fileProbe{existed: false}
			liveFiles = append(liveFiles, entry)
			continue
		}
		meta, readErr := statAndHashConfinedFile(wtRoot, st.Path)
		if errors.Is(readErr, ErrSymlinkRejected) {
			entry.AnchorStatus = "symlink_rejected"
			liveFiles = append(liveFiles, entry)
			continue
		}
		if readErr != nil {
			if os.IsNotExist(readErr) {
				entry.AnchorStatus = "deleted"
				probed[st.Path] = fileProbe{existed: false}
			} else {
				entry.AnchorStatus = "unavailable"
			}
			liveFiles = append(liveFiles, entry)
			continue
		}
		entry.SHA256 = meta.sha256
		entry.SizeBytes = meta.size
		entry.MTime = meta.mtime.UTC().Format(time.RFC3339Nano)
		entry.DigestTruncated = meta.truncated
		probed[st.Path] = fileProbe{existed: true, size: meta.size, mtime: meta.mtime, sha256: meta.sha256}
		liveFiles = append(liveFiles, entry)
	}

	committedDelta, committedTotal, committedTrunc := readCommittedDelta(ctx, selected.internalPath, selectedPaths, baseline.CommitSHA, headBefore, baselineTree)

	specs, specProbes := readObservedSpecs(wtRoot, liveByPath)
	for rel, p := range specProbes {
		if _, exists := probed[rel]; !exists {
			probed[rel] = fileProbe{existed: true, size: p.size, mtime: p.mtime, sha256: p.sha256}
		}
	}

	govFile, govProbe := readObservedGovernanceFile(wtRoot, liveByPath)
	if govFile.Present {
		probed[govFile.Path] = fileProbe{existed: true, size: govProbe.size, mtime: govProbe.mtime, sha256: govProbe.sha256}
	}

	var fileAudit *ObservedFileAudit
	if opts.InspectPath != "" {
		audit, auditProbe, auditErr := readObservedFileAudit(ctx, selected.internalPath, selectedPaths, wtRoot, baseline.CommitSHA, opts.InspectPath, liveByPath[opts.InspectPath], opts.IncludePatch)
		if auditErr != nil {
			return WorkspaceObservation{}, auditErr
		}
		fileAudit = audit
		if auditProbe.existed {
			if _, exists := probed[opts.InspectPath]; !exists {
				probed[opts.InspectPath] = fileProbe{existed: true, size: auditProbe.size, mtime: auditProbe.mtime, sha256: auditProbe.sha256}
			}
		} else {
			if _, exists := probed[opts.InspectPath]; !exists {
				probed[opts.InspectPath] = fileProbe{existed: false}
			}
		}
	}

	symbols := extractObservedSymbols(wtRoot, liveFiles, specs, opts.InspectPath)

	if opts.AfterInitialPassHook != nil {
		opts.AfterInitialPassHook()
	}

	_, headAfter := ReadHead(selected.internalPath)
	if headAfter == "" {
		headAfter = headBefore
	}
	headChanged := headBefore != headAfter

	changedDuringSet := map[string]bool{}
	for rel, before := range probed {
		if fileMovedSinceProbe(wtRoot, rel, before.existed, before.size, before.mtime, before.sha256) {
			changedDuringSet[rel] = true
		}
	}
	filesChangedDuring := make([]string, 0, len(changedDuringSet))
	for rel := range changedDuringSet {
		filesChangedDuring = append(filesChangedDuring, rel)
	}
	sort.Strings(filesChangedDuring)

	if len(changedDuringSet) > 0 {
		for i := range liveFiles {
			if changedDuringSet[liveFiles[i].Path] {
				liveFiles[i].AnchorStatus = "moved_during_read"
			}
		}
		for i := range specs {
			if changedDuringSet[specs[i].Path] {
				specs[i].AnchorStatus = "moved_during_read"
			}
		}
		if changedDuringSet[govFile.Path] {
			govFile.AnchorStatus = "moved_during_read"
		}
		for i := range symbols {
			if changedDuringSet[symbols[i].Path] {
				symbols[i].AnchorStatus = "moved_during_read"
			}
		}
		if fileAudit != nil && changedDuringSet[fileAudit.Path] {
			fileAudit.AnchorStatus = "moved_during_read"
		}
	}

	completedAt := time.Now().UTC()
	nonAtomic := headChanged || len(filesChangedDuring) > 0
	disclosure := ""
	if nonAtomic {
		parts := []string{}
		if headChanged {
			parts = append(parts, fmt.Sprintf("HEAD moved from %s to %s during observation", shortObj(headBefore), shortObj(headAfter)))
		}
		if len(filesChangedDuring) > 0 {
			parts = append(parts, fmt.Sprintf("%d file(s) changed during the read window", len(filesChangedDuring)))
		}
		disclosure = "Non-atomic workspace observation detected: " + strings.Join(parts, "; ") + ". Source anchors marked moved_during_read may be stale; re-read for a fresh snapshot."
	}

	if selected.HeadSHA == "" {
		selected.HeadSHA = headBefore
		selected.ShortHead = shortObj(headBefore)
	}

	return WorkspaceObservation{
		ObservedStartedAt:     startedAt.Format(time.RFC3339Nano),
		ObservedCompletedAt:   completedAt.Format(time.RFC3339Nano),
		HeadBefore:            headBefore,
		HeadAfter:             headAfter,
		HeadChangedDuringRead: headChanged,
		FilesChangedDuring:    filesChangedDuring,
		NonAtomicWarning:      nonAtomic,
		NonAtomicDisclosure:   disclosure,
		Baseline:              baseline,
		Worktrees:             worktrees,
		SelectedWorktree:      selected,
		LiveChanges:           liveFiles,
		LiveChangesTotal:      totalMatching,
		LiveChangesTruncated:  totalMatching > len(liveFiles),
		CommittedDelta:        committedDelta,
		CommittedDeltaTotal:   committedTotal,
		CommittedTruncated:    committedTrunc,
		Specs:                 specs,
		GovernanceFile:        govFile,
		SymbolReferences:      symbols,
		FileAudit:             fileAudit,
	}, nil
}

func runReadOnlyGit(ctx context.Context, workDir string, paths Paths, args ...string) ([]byte, error) {
	tctx, cancel := context.WithTimeout(ctx, explorerGitTimeout)
	defer cancel()

	fullArgs := []string{
		"--no-optional-locks",
		"--no-pager",
		"-C", workDir,
		"-c", "core.fsmonitor=false",
		"--git-dir=" + paths.GitDir,
	}
	if !paths.Bare {
		fullArgs = append(fullArgs, "--work-tree="+workDir)
	}
	cmd := exec.CommandContext(tctx, "git", append(fullArgs, args...)...)
	env := slices.DeleteFunc(cmd.Environ(), func(entry string) bool {
		return strings.HasPrefix(entry, "GIT_")
	})
	cmd.Env = append(env,
		"GIT_OPTIONAL_LOCKS=0",
		"GIT_TERMINAL_PROMPT=0",
		"GIT_NO_LAZY_FETCH=1",
		"GIT_NO_REPLACE_OBJECTS=1",
		"GIT_ALLOW_PROTOCOL=",
		"GIT_COMMON_DIR="+paths.CommonDir,
		"LC_ALL=C",
	)
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		return nil, fmt.Errorf("git %s: %w (%s)", strings.Join(args, " "), err, strings.TrimSpace(stderr.String()))
	}
	return stdout.Bytes(), nil
}

func discoverWorktrees(ctx context.Context, repoRoot string, paths Paths) ([]ObservedWorktree, error) {
	out, err := runReadOnlyGit(ctx, repoRoot, paths, "worktree", "list", "--porcelain")
	if err != nil {

		branch, head := ReadHead(repoRoot)
		return []ObservedWorktree{{
			ID:           "main",
			DisplayName:  filepath.Base(repoRoot),
			Branch:       branch,
			HeadSHA:      head,
			ShortHead:    shortObj(head),
			IsMain:       true,
			Bare:         paths.Bare,
			internalPath: repoRoot,
		}}, nil
	}

	var list []ObservedWorktree
	var cur *ObservedWorktree
	flush := func() {
		if cur == nil || cur.internalPath == "" {
			return
		}
		canon := cur.internalPath
		if eval, e := filepath.EvalSymlinks(canon); e == nil {
			canon = eval
		}
		cur.internalPath = canon
		if cur.HeadSHA == "" || cur.Branch == "" {
			b, h := ReadHead(canon)
			if cur.Branch == "" {
				cur.Branch = b
			}
			if cur.HeadSHA == "" {
				cur.HeadSHA = h
			}
		}
		cur.ShortHead = shortObj(cur.HeadSHA)
		cur.IsMain = canon == repoRoot
		cur.ID, cur.DisplayName = deriveWorktreeIdentity(repoRoot, canon, cur.IsMain)
		list = append(list, *cur)
		cur = nil
	}

	scanner := bufio.NewScanner(bytes.NewReader(out))
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			flush()
			continue
		}
		switch {
		case strings.HasPrefix(line, "worktree "):
			flush()
			cur = &ObservedWorktree{internalPath: strings.TrimSpace(strings.TrimPrefix(line, "worktree "))}
		case cur == nil:
			continue
		case strings.HasPrefix(line, "HEAD "):
			cur.HeadSHA = gitObjectID(strings.TrimSpace(strings.TrimPrefix(line, "HEAD ")))
		case strings.HasPrefix(line, "branch "):
			ref := strings.TrimSpace(strings.TrimPrefix(line, "branch "))
			cur.Branch = strings.TrimPrefix(ref, "refs/heads/")
		case line == "detached":
			cur.Detached = true
			if cur.Branch == "" {
				cur.Branch = "detached"
			}
		case line == "bare":
			cur.Bare = true
		case line == "locked" || strings.HasPrefix(line, "locked "):
			cur.Locked = true
		}
	}
	flush()

	seen := map[string]int{}
	for i := range list {
		id := list[i].ID
		if seen[id] > 0 {
			sum := sha256.Sum256([]byte(list[i].internalPath))
			list[i].ID = fmt.Sprintf("%s-%x", trimTo(id, 48), sum[:4])
		}
		seen[list[i].ID]++
	}
	sort.SliceStable(list, func(i, j int) bool {
		if list[i].IsMain != list[j].IsMain {
			return list[i].IsMain
		}
		return list[i].ID < list[j].ID
	})
	if len(list) == 0 {
		branch, head := ReadHead(repoRoot)
		list = append(list, ObservedWorktree{
			ID:           "main",
			DisplayName:  filepath.Base(repoRoot),
			Branch:       branch,
			HeadSHA:      head,
			ShortHead:    shortObj(head),
			IsMain:       true,
			internalPath: repoRoot,
		})
	}
	return list, nil
}

func deriveWorktreeIdentity(repoRoot, wtPath string, isMain bool) (id, display string) {
	if isMain {
		return "main", filepath.Base(repoRoot)
	}
	wsBase := filepath.Join(repoRoot, ".decapod", "workspaces")
	if rel, err := filepath.Rel(wsBase, wtPath); err == nil && filepath.IsLocal(rel) && rel != "." && !strings.Contains(rel, string(filepath.Separator)) {
		clean := sanitizeWorktreeSlug(rel)
		if clean != "" {
			return clean, rel
		}
	}
	base := filepath.Base(wtPath)
	sum := sha256.Sum256([]byte(wtPath))
	slug := sanitizeWorktreeSlug(base)
	if slug == "" {
		slug = "worktree"
	}
	return fmt.Sprintf("wt-%s-%x", trimTo(slug, 48), sum[:4]), base
}

func sanitizeWorktreeSlug(raw string) string {
	var b strings.Builder
	for _, r := range raw {
		if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') || r == '.' || r == '_' || r == '-' {
			b.WriteRune(r)
		} else {
			b.WriteByte('-')
		}
		if b.Len() >= 96 {
			break
		}
	}
	out := strings.Trim(b.String(), ".-")
	out = strings.ReplaceAll(out, "..", "-")
	return out
}

func selectWorktreeIndex(worktrees []ObservedWorktree, requested string) int {
	if requested == "" {
		for i := range worktrees {
			if worktrees[i].IsMain {
				return i
			}
		}
		if len(worktrees) > 0 {
			return 0
		}
		return -1
	}
	for i := range worktrees {
		if worktrees[i].ID == requested || worktrees[i].Branch == requested {
			return i
		}
	}
	return -1
}

func resolveBaseline(ctx context.Context, repoRoot string, paths Paths, requested string) (ObservedBaseline, map[string]string, error) {
	ref := requested
	isDefault := false
	if ref == "" {
		isDefault = true
		if out, err := runReadOnlyGit(ctx, repoRoot, paths, "symbolic-ref", "--short", "refs/remotes/origin/HEAD"); err == nil {
			cand := strings.TrimSpace(string(out))
			if cand != "" {
				if _, vErr := runReadOnlyGit(ctx, repoRoot, paths, "rev-parse", "--verify", cand+"^{commit}"); vErr == nil {
					ref = cand
				}
			}
		}
		if ref == "" {
			for _, cand := range []string{"origin/main", "origin/master", "main", "master", "HEAD"} {
				if _, vErr := runReadOnlyGit(ctx, repoRoot, paths, "rev-parse", "--verify", cand+"^{commit}"); vErr == nil {
					ref = cand
					break
				}
			}
		}
	}
	if ref == "" {
		return ObservedBaseline{}, map[string]string{}, ErrBaselineNotFound
	}
	metaOut, err := runReadOnlyGit(ctx, repoRoot, paths, "log", "-1", "--format=%H%x1f%T%x1f%cI%x1f%s", ref, "--")
	if err != nil {
		return ObservedBaseline{}, map[string]string{}, ErrBaselineNotFound
	}
	parts := strings.SplitN(strings.TrimSpace(string(metaOut)), "\x1f", 4)
	if len(parts) < 2 {
		return ObservedBaseline{}, map[string]string{}, ErrBaselineNotFound
	}
	commitSHA := gitObjectID(strings.TrimSpace(parts[0]))
	treeSHA := gitObjectID(strings.TrimSpace(parts[1]))
	if commitSHA == "" {
		return ObservedBaseline{}, map[string]string{}, ErrBaselineNotFound
	}
	ts := ""
	subject := ""
	if len(parts) >= 3 {
		ts = strings.TrimSpace(parts[2])
	}
	if len(parts) >= 4 {
		subject = strings.TrimSpace(parts[3])
	}

	treeMap, totalEntries, truncated := readTreeBlobMap(ctx, repoRoot, paths, commitSHA)

	return ObservedBaseline{
		Ref:             ref,
		CommitSHA:       commitSHA,
		ShortSHA:        shortObj(commitSHA),
		TreeSHA:         treeSHA,
		CommitTimestamp: ts,
		Subject:         subject,
		IsDefault:       isDefault,
		TreeEntryCount:  totalEntries,
		TreeTruncated:   truncated,
	}, treeMap, nil
}

func readTreeBlobMap(ctx context.Context, repoRoot string, paths Paths, commitSHA string) (map[string]string, int, bool) {
	out, err := runReadOnlyGit(ctx, repoRoot, paths, "ls-tree", "-r", commitSHA)
	if err != nil {
		return map[string]string{}, 0, false
	}
	res := map[string]string{}
	total := 0
	scanner := bufio.NewScanner(bytes.NewReader(out))
	scanner.Buffer(make([]byte, 0, 64*1024), 4*1024*1024)
	for scanner.Scan() {
		line := scanner.Text()
		tab := strings.IndexByte(line, '\t')
		if tab == -1 {
			continue
		}
		meta := strings.Fields(line[:tab])
		if len(meta) < 3 || meta[1] != "blob" {
			continue
		}
		total++
		if len(res) < MaxExplorerTreeEntries {
			res[line[tab+1:]] = meta[2]
		}
	}
	return res, total, total > MaxExplorerTreeEntries
}

type rawStatusEntry struct {
	Path        string
	XY          string
	ChangeState string
	Staged      bool
	Unstaged    bool
}

func readLiveStatus(ctx context.Context, wtPath string, paths Paths) ([]rawStatusEntry, error) {
	out, err := runReadOnlyGit(ctx, wtPath, paths, "status", "--porcelain=v1", "-z", "-uall")
	if err != nil {
		return nil, err
	}
	tokens := bytes.Split(out, []byte{0})
	entries := make([]rawStatusEntry, 0, len(tokens))
	for i := 0; i < len(tokens); i++ {
		tok := tokens[i]
		if len(tok) < 4 {
			continue
		}
		x := tok[0]
		y := tok[1]
		if tok[2] != ' ' {
			continue
		}
		rel := string(tok[3:])

		if x == 'R' || x == 'C' || y == 'R' || y == 'C' {
			i++
		}
		state, staged, unstaged := classifyPorcelainState(x, y)
		if state == "" {
			continue
		}
		entries = append(entries, rawStatusEntry{
			Path:        rel,
			XY:          string([]byte{x, y}),
			ChangeState: state,
			Staged:      staged,
			Unstaged:    unstaged,
		})
	}
	sort.Slice(entries, func(i, j int) bool {
		return entries[i].Path < entries[j].Path
	})
	return entries, nil
}

func classifyPorcelainState(x, y byte) (state string, staged, unstaged bool) {
	if x == '?' && y == '?' {
		return "untracked", false, true
	}
	if x == '!' && y == '!' {
		return "", false, false
	}
	if x == 'D' || y == 'D' {
		return "deleted", x == 'D', y == 'D'
	}
	hasX := x != ' ' && x != '?'
	hasY := y != ' ' && y != '?'
	switch {
	case hasX && hasY:
		return "both_staged_and_unstaged", true, true
	case hasX:
		return "staged", true, false
	case hasY:
		return "unstaged", false, true
	default:
		return "", false, false
	}
}

func readIndexBlobMap(ctx context.Context, wtPath string, paths Paths) map[string]string {
	out, err := runReadOnlyGit(ctx, wtPath, paths, "ls-files", "-s")
	if err != nil {
		return map[string]string{}
	}
	res := map[string]string{}
	scanner := bufio.NewScanner(bytes.NewReader(out))
	scanner.Buffer(make([]byte, 0, 64*1024), 4*1024*1024)
	for scanner.Scan() {
		line := scanner.Text()
		tab := strings.IndexByte(line, '\t')
		if tab == -1 {
			continue
		}
		meta := strings.Fields(line[:tab])
		if len(meta) < 2 {
			continue
		}
		if len(res) < MaxExplorerTreeEntries {
			res[line[tab+1:]] = meta[1]
		}
	}
	return res
}

func readCommittedDelta(ctx context.Context, wtPath string, paths Paths, baselineCommit, headCommit string, baselineTree map[string]string) ([]ObservedCommittedDelta, int, bool) {
	if baselineCommit == "" || headCommit == "" || baselineCommit == headCommit {
		return []ObservedCommittedDelta{}, 0, false
	}
	out, err := runReadOnlyGit(ctx, wtPath, paths, "diff", "--name-status", "-z", baselineCommit+".."+headCommit)
	if err != nil {
		return []ObservedCommittedDelta{}, 0, false
	}
	headTree, _, _ := readTreeBlobMap(ctx, wtPath, paths, headCommit)
	tokens := bytes.Split(out, []byte{0})
	delta := make([]ObservedCommittedDelta, 0)
	total := 0
	for i := 0; i < len(tokens); i++ {
		statusTok := strings.TrimSpace(string(tokens[i]))
		if statusTok == "" {
			continue
		}
		kindCode := statusTok[0]
		var oldP, newP string
		if (kindCode == 'R' || kindCode == 'C') && i+2 < len(tokens) {
			oldP = string(tokens[i+1])
			newP = string(tokens[i+2])
			i += 2
		} else if i+1 < len(tokens) {
			newP = string(tokens[i+1])
			i++
		} else {
			break
		}
		if !ValidateRepoRelativePath(newP) {
			continue
		}
		total++
		if len(delta) >= MaxExplorerCommittedDelta {
			continue
		}
		changeKind := "modified"
		switch kindCode {
		case 'A':
			changeKind = "added"
		case 'D':
			changeKind = "deleted"
		case 'R':
			changeKind = "renamed"
		case 'C':
			changeKind = "copied"
		}
		baseLookup := newP
		if oldP != "" {
			baseLookup = oldP
		}
		delta = append(delta, ObservedCommittedDelta{
			Path:            newP,
			OldPath:         oldP,
			ChangeKind:      changeKind,
			BaselineBlobSHA: baselineTree[baseLookup],
			HeadBlobSHA:     headTree[newP],
		})
	}
	return delta, total, total > len(delta)
}

type confinedFileMeta struct {
	existed   bool
	sha256    string
	size      int64
	mtime     time.Time
	truncated bool
}

func checkNoSymlinkComponents(root *os.Root, rel string) (os.FileInfo, error) {
	if !ValidateRepoRelativePath(rel) {
		return nil, ErrInvalidPath
	}
	parts := strings.Split(rel, "/")
	cur := ""
	var lastInfo os.FileInfo
	for _, seg := range parts {
		if cur == "" {
			cur = seg
		} else {
			cur = cur + "/" + seg
		}
		info, err := root.Lstat(cur)
		if err != nil {
			return nil, err
		}
		if info.Mode()&os.ModeSymlink != 0 {
			return nil, ErrSymlinkRejected
		}
		lastInfo = info
	}
	return lastInfo, nil
}

func statAndHashConfinedFile(root *os.Root, rel string) (confinedFileMeta, error) {
	info, err := checkNoSymlinkComponents(root, rel)
	if err != nil {
		return confinedFileMeta{}, err
	}
	if !info.Mode().IsRegular() {
		return confinedFileMeta{}, errors.New("path is not a regular file")
	}
	file, err := root.Open(rel)
	if err != nil {
		return confinedFileMeta{}, err
	}
	defer file.Close()

	openedInfo, err := file.Stat()
	if err != nil || !openedInfo.Mode().IsRegular() || !os.SameFile(info, openedInfo) {
		return confinedFileMeta{}, errors.New("file changed while opening")
	}

	h := sha256.New()
	n, err := io.Copy(h, io.LimitReader(file, MaxExplorerDigestBytes+1))
	if err != nil {
		return confinedFileMeta{}, err
	}
	truncated := n > MaxExplorerDigestBytes
	return confinedFileMeta{
		existed:   true,
		sha256:    hex.EncodeToString(h.Sum(nil)),
		size:      openedInfo.Size(),
		mtime:     openedInfo.ModTime(),
		truncated: truncated,
	}, nil
}

func readBoundedConfinedBytes(root *os.Root, rel string, limit int64) ([]byte, confinedFileMeta, error) {
	info, err := checkNoSymlinkComponents(root, rel)
	if err != nil {
		return nil, confinedFileMeta{}, err
	}
	if !info.Mode().IsRegular() {
		return nil, confinedFileMeta{}, errors.New("path is not a regular file")
	}
	file, err := root.Open(rel)
	if err != nil {
		return nil, confinedFileMeta{}, err
	}
	defer file.Close()

	openedInfo, err := file.Stat()
	if err != nil || !openedInfo.Mode().IsRegular() || !os.SameFile(info, openedInfo) {
		return nil, confinedFileMeta{}, errors.New("file changed while opening")
	}

	buf, err := io.ReadAll(io.LimitReader(file, limit+1))
	if err != nil {
		return nil, confinedFileMeta{}, err
	}
	truncated := int64(len(buf)) > limit
	if truncated {
		buf = buf[:limit]
	}
	sum := sha256.Sum256(buf)
	fullDigest := hex.EncodeToString(sum[:])

	if truncated {
		if meta, mErr := statAndHashConfinedFile(root, rel); mErr == nil {
			fullDigest = meta.sha256
		}
	}
	return buf, confinedFileMeta{
		existed:   true,
		sha256:    fullDigest,
		size:      openedInfo.Size(),
		mtime:     openedInfo.ModTime(),
		truncated: truncated,
	}, nil
}

func fileMovedSinceProbe(root *os.Root, rel string, prevExisted bool, prevSize int64, prevMTime time.Time, prevSHA string) bool {
	info, err := checkNoSymlinkComponents(root, rel)
	if err != nil {
		if os.IsNotExist(err) {
			return prevExisted
		}
		return true
	}
	if !prevExisted {
		return true
	}
	if !info.Mode().IsRegular() || info.Size() != prevSize || !info.ModTime().Equal(prevMTime) {
		return true
	}

	if prevSHA != "" && info.Size() <= explorerSmallRehashBytes {
		meta, hErr := statAndHashConfinedFile(root, rel)
		if hErr != nil || meta.sha256 != prevSHA {
			return true
		}
	}
	return false
}

func readObservedSpecs(wtRoot *os.Root, liveByPath map[string]string) ([]ObservedSpecFile, map[string]confinedFileMeta) {
	specs := []ObservedSpecFile{}
	probes := map[string]confinedFileMeta{}
	const specsDirRel = ".decapod/managed/specs"
	info, err := checkNoSymlinkComponents(wtRoot, specsDirRel)
	if err != nil || !info.IsDir() {
		return specs, probes
	}
	dir, err := wtRoot.Open(specsDirRel)
	if err != nil {
		return specs, probes
	}
	defer dir.Close()
	entries, err := dir.ReadDir(MaxExplorerSpecs * 2)
	if err != nil {
		return specs, probes
	}
	names := make([]string, 0, len(entries))
	for _, e := range entries {
		if !e.IsDir() && strings.HasSuffix(e.Name(), ".md") {
			names = append(names, e.Name())
		}
	}
	sort.Strings(names)
	if len(names) > MaxExplorerSpecs {
		names = names[:MaxExplorerSpecs]
	}
	for _, name := range names {
		rel := specsDirRel + "/" + name
		raw, meta, rErr := readBoundedConfinedBytes(wtRoot, rel, MaxExplorerSpecReadBytes)
		if rErr != nil {
			status := "unavailable"
			if errors.Is(rErr, ErrSymlinkRejected) {
				status = "symlink_rejected"
			}
			specs = append(specs, ObservedSpecFile{
				Path:         rel,
				Name:         name,
				ChangeState:  liveByPath[rel],
				Headings:     []string{},
				AnchorStatus: status,
			})
			continue
		}
		probes[rel] = meta
		specs = append(specs, ObservedSpecFile{
			Path:         rel,
			Name:         name,
			SHA256:       meta.sha256,
			SizeBytes:    meta.size,
			MTime:        meta.mtime.UTC().Format(time.RFC3339Nano),
			ChangeState:  liveByPath[rel],
			Headings:     extractMarkdownHeadings(raw, 10),
			AnchorStatus: "valid",
		})
	}
	return specs, probes
}

func readObservedGovernanceFile(wtRoot *os.Root, liveByPath map[string]string) (ObservedGovernanceFile, confinedFileMeta) {
	const govRel = ".decapod/governance.json"
	out := ObservedGovernanceFile{
		Path:         govRel,
		ChangeState:  liveByPath[govRel],
		AnchorStatus: "missing",
	}
	raw, meta, err := readBoundedConfinedBytes(wtRoot, govRel, MaxExplorerGovernanceBytes)
	if err != nil {
		if errors.Is(err, ErrSymlinkRejected) {
			out.AnchorStatus = "symlink_rejected"
		}
		return out, confinedFileMeta{}
	}
	out.Present = true
	out.SHA256 = meta.sha256
	out.SizeBytes = meta.size
	out.MTime = meta.mtime.UTC().Format(time.RFC3339Nano)
	out.Truncated = meta.truncated
	out.AnchorStatus = "valid"
	out.RawBytes = raw
	return out, meta
}

func readObservedFileAudit(
	ctx context.Context,
	wtPath string,
	paths Paths,
	wtRoot *os.Root,
	baselineCommit string,
	rel string,
	changeState string,
	includePatch bool,
) (*ObservedFileAudit, confinedFileMeta, error) {
	if !ValidateRepoRelativePath(rel) {
		return nil, confinedFileMeta{}, ErrInvalidPath
	}
	if IsSensitivePath(rel) {
		return nil, confinedFileMeta{}, ErrSensitivePath
	}

	audit := &ObservedFileAudit{
		Path:          rel,
		ChangeState:   changeState,
		PatchIncluded: false,
		AnchorStatus:  "valid",
	}
	if audit.ChangeState == "" {
		audit.ChangeState = "unchanged"
	}

	if baselineCommit != "" {
		if blobBytes, err := runReadOnlyGit(ctx, wtPath, paths, "cat-file", "-p", baselineCommit+":"+rel); err == nil {
			audit.BaselinePresent = true
			audit.BaselineSizeBytes = int64(len(blobBytes))
			sum := sha256.Sum256(blobBytes)
			audit.BaselineSHA256 = hex.EncodeToString(sum[:])
			if isBinaryBytes(blobBytes) {
				audit.BaselineBinary = true
			} else {
				if len(blobBytes) > MaxExplorerPreviewBytes {
					audit.BaselineTruncated = true
					blobBytes = blobBytes[:MaxExplorerPreviewBytes]
				}
				audit.BaselineExcerpt = string(blobBytes)
			}
		}
	}

	var liveProbe confinedFileMeta
	rawLive, meta, err := readBoundedConfinedBytes(wtRoot, rel, MaxExplorerPreviewBytes)
	if errors.Is(err, ErrSymlinkRejected) {
		return nil, confinedFileMeta{}, ErrSymlinkRejected
	}
	if err == nil {
		liveProbe = meta
		audit.LivePresent = true
		audit.LiveSHA256 = meta.sha256
		audit.LiveSizeBytes = meta.size
		audit.LiveMTime = meta.mtime.UTC().Format(time.RFC3339Nano)
		audit.LiveTruncated = meta.truncated
		if isBinaryBytes(rawLive) {
			audit.LiveBinary = true
		} else {
			audit.LiveExcerpt = string(rawLive)
		}
	} else if os.IsNotExist(err) {
		audit.LivePresent = false
		if audit.ChangeState == "deleted" || audit.BaselinePresent {
			audit.AnchorStatus = "deleted"
		}
	} else {
		audit.AnchorStatus = "unavailable"
	}

	if includePatch && baselineCommit != "" && !audit.BaselineBinary && !audit.LiveBinary && audit.ChangeState != "untracked" {
		if diffOut, dErr := runReadOnlyGit(ctx, wtPath, paths, "diff", "--no-ext-diff", "--unified=3", baselineCommit, "--", rel); dErr == nil && len(diffOut) > 0 {
			audit.PatchIncluded = true
			if len(diffOut) > MaxExplorerPatchBytes {
				audit.PatchTruncated = true
				diffOut = diffOut[:MaxExplorerPatchBytes]
			}
			audit.PatchExcerpt = string(diffOut)
		}
	}

	return audit, liveProbe, nil
}

func extractObservedSymbols(wtRoot *os.Root, liveFiles []ObservedLiveFile, specs []ObservedSpecFile, inspectPath string) []ObservedSymbolRef {
	refs := make([]ObservedSymbolRef, 0, 32)
	seenPaths := map[string]bool{}
	candidates := make([]struct {
		path   string
		sha256 string
		status string
	}, 0, 32)

	addCand := func(rel, sha, status string) {
		if rel == "" || seenPaths[rel] || IsSensitivePath(rel) || status == "deleted" || status == "symlink_rejected" {
			return
		}
		seenPaths[rel] = true
		candidates = append(candidates, struct {
			path   string
			sha256 string
			status string
		}{path: rel, sha256: sha, status: status})
	}

	if inspectPath != "" {
		addCand(inspectPath, "", "valid")
	}
	for _, lf := range liveFiles {
		if len(candidates) >= 20 {
			break
		}
		addCand(lf.Path, lf.SHA256, lf.AnchorStatus)
	}
	for _, sp := range specs {
		if len(candidates) >= 28 {
			break
		}
		addCand(sp.Path, sp.SHA256, sp.AnchorStatus)
	}

	for _, cand := range candidates {
		if len(refs) >= MaxExplorerSymbols {
			break
		}
		raw, meta, err := readBoundedConfinedBytes(wtRoot, cand.path, MaxExplorerPreviewBytes)
		if err != nil || isBinaryBytes(raw) {
			continue
		}
		sha := cand.sha256
		if sha == "" {
			sha = meta.sha256
		}
		extracted := parseFileSymbols(cand.path, raw, sha, cand.status)
		for _, sym := range extracted {
			if len(refs) >= MaxExplorerSymbols {
				break
			}
			refs = append(refs, sym)
		}
	}
	return refs
}

func parseFileSymbols(rel string, raw []byte, sha, status string) []ObservedSymbolRef {
	ext := strings.ToLower(path.Ext(rel))
	out := make([]ObservedSymbolRef, 0, 8)
	scanner := bufio.NewScanner(bytes.NewReader(raw))
	lineNum := 0
	for scanner.Scan() {
		lineNum++
		if len(out) >= 16 {
			break
		}
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}
		var symName, symKind string
		switch ext {
		case ".go":
			if m := goTypeRe.FindStringSubmatch(line); len(m) >= 3 {
				symName, symKind = m[1], "type_"+m[2]
			} else if m := goFuncRe.FindStringSubmatch(line); len(m) >= 2 {
				symName, symKind = m[1], "func"
			} else if m := goConstRe.FindStringSubmatch(line); len(m) >= 2 {
				symName, symKind = m[1], "const"
			}
		case ".js", ".mjs", ".ts", ".tsx":
			if m := jsExportFnRe.FindStringSubmatch(line); len(m) >= 2 {
				symName, symKind = m[1], "export_func"
			} else if m := jsExportCtRe.FindStringSubmatch(line); len(m) >= 2 {
				symName, symKind = m[1], "export_symbol"
			}
		case ".rs":
			if m := rustItemRe.FindStringSubmatch(line); len(m) >= 3 {
				symName, symKind = m[2], m[1]
			}
		case ".py":
			if m := pyDefRe.FindStringSubmatch(line); len(m) >= 3 {
				symName, symKind = m[2], m[1]
			}
		case ".md":
			if strings.HasPrefix(line, "# ") || strings.HasPrefix(line, "## ") {
				symName = strings.TrimSpace(strings.TrimLeft(line, "#"))
				symKind = "spec_heading"
			}
		}
		if symName != "" {
			if status == "" {
				status = "valid"
			}
			out = append(out, ObservedSymbolRef{
				Path:         rel,
				Symbol:       trimTo(symName, 120),
				Kind:         symKind,
				Line:         lineNum,
				Location:     rel + ":" + strconv.Itoa(lineNum),
				AnchorSHA256: sha,
				AnchorStatus: status,
			})
		}
	}
	return out
}

func extractMarkdownHeadings(raw []byte, maxCount int) []string {
	out := make([]string, 0, maxCount)
	scanner := bufio.NewScanner(bytes.NewReader(raw))
	for scanner.Scan() {
		if len(out) >= maxCount {
			break
		}
		line := strings.TrimSpace(scanner.Text())
		if strings.HasPrefix(line, "# ") || strings.HasPrefix(line, "## ") {
			h := strings.TrimSpace(strings.TrimLeft(line, "#"))
			if h != "" {
				out = append(out, trimTo(h, 120))
			}
		}
	}
	return out
}

func isBinaryBytes(data []byte) bool {
	sample := data
	if len(sample) > 8192 {
		sample = sample[:8192]
	}
	return bytes.IndexByte(sample, 0) >= 0
}

func shortObj(sha string) string {
	if len(sha) <= 12 {
		return sha
	}
	return sha[:12]
}

func trimTo(s string, maxLen int) string {
	if len(s) <= maxLen {
		return s
	}
	return s[:maxLen]
}
