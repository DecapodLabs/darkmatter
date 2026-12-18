package localgit

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"
)

const (
	BaselineRoleLocalBase      = "local_base"
	BaselineRoleRemoteTracking = "remote_tracking"
	BaselineRoleMergeBase      = "merge_base"
	BaselineRoleExplicitRef    = "explicit_ref"

	ConsistencyConsistent     = "consistent"
	ConsistencyNonAtomicDrift = "non_atomic_drift"
	ConsistencyDegraded       = "degraded"

	FreshnessLive     = "live"
	FreshnessStale    = "stale"
	FreshnessDegraded = "degraded"

	liveGitCmdTimeout     = 15 * time.Second
	maxUntrackedReadBytes = 64 * 1024
	maxDigestedWorkFiles  = 256
	maxBaselineRefLen     = 256
)

var (
	ErrInvalidBaselineRef = errors.New("invalid baseline ref")

	safeBaselineRefRe = regexp.MustCompile(`^[a-zA-Z0-9._/@+-]{1,256}$`)

	testHookAfterPreProbe func()
)

type BaselineCandidate struct {
	Role         string `json:"role"`
	Ref          string `json:"ref"`
	DisplayRef   string `json:"display_ref"`
	CommitSHA    string `json:"commit_sha,omitempty"`
	TreeSHA      string `json:"tree_sha,omitempty"`
	Available    bool   `json:"available"`
	DivergedFrom string `json:"diverged_from,omitempty"`
}

type PinnedBaseline struct {
	Role                  string              `json:"role"`
	Ref                   string              `json:"ref"`
	DisplayRef            string              `json:"display_ref"`
	CommitSHA             string              `json:"commit_sha"`
	TreeSHA               string              `json:"tree_sha"`
	ExplicitSelection     bool                `json:"explicit_selection"`
	LocalBase             *BaselineCandidate  `json:"local_base,omitempty"`
	RemoteTracking        *BaselineCandidate  `json:"remote_tracking,omitempty"`
	MergeBase             *BaselineCandidate  `json:"merge_base,omitempty"`
	Candidates            []BaselineCandidate `json:"candidates"`
	RefSeparationDistinct bool                `json:"ref_separation_distinct"`
}

type WorkspaceFileChange struct {
	Path            string   `json:"path"`
	ChangeKind      string   `json:"change_kind"`
	States          []string `json:"states"`
	InCommittedDiff bool     `json:"in_committed_diff,omitempty"`
	Staged          bool     `json:"staged,omitempty"`
	Unstaged        bool     `json:"unstaged,omitempty"`
	Untracked       bool     `json:"untracked,omitempty"`
	IndexStatus     string   `json:"index_status,omitempty"`
	WorktreeStatus  string   `json:"worktree_status,omitempty"`
	Additions       int      `json:"additions,omitempty"`
	Deletions       int      `json:"deletions,omitempty"`
	ContentDigest   string   `json:"content_digest,omitempty"`
	Component       string   `json:"component,omitempty"`
}

type LiveWorkspaceState struct {
	WorktreeID         string                `json:"worktree_id"`
	IsLinkedWorktree   bool                  `json:"is_linked_worktree"`
	Branch             string                `json:"branch"`
	HeadSHA            string                `json:"head_sha"`
	HeadTreeSHA        string                `json:"head_tree_sha,omitempty"`
	Dirty              bool                  `json:"dirty"`
	CommitsAhead       int                   `json:"commits_ahead"`
	CommitsBehind      int                   `json:"commits_behind"`
	CommittedDiffCount int                   `json:"committed_diff_count"`
	StagedCount        int                   `json:"staged_count"`
	UnstagedCount      int                   `json:"unstaged_count"`
	UntrackedCount     int                   `json:"untracked_count"`
	WorkspaceDigest    string                `json:"workspace_digest"`
	Changes            []WorkspaceFileChange `json:"changes"`
}

type LiveObservation struct {
	Baseline               PinnedBaseline     `json:"baseline"`
	Workspace              LiveWorkspaceState `json:"workspace"`
	ObservationConsistency string             `json:"observation_consistency"`
	ConsistencyReason      string             `json:"consistency_reason,omitempty"`
	Freshness              string             `json:"freshness"`
	ObservedAt             string             `json:"observed_at"`
}

func ValidateBaselineRef(ref string) bool {
	s := strings.TrimSpace(ref)
	if s == "" {
		return true
	}
	if len(s) > maxBaselineRefLen {
		return false
	}
	if strings.HasPrefix(s, "-") || strings.HasPrefix(s, "/") || strings.HasSuffix(s, "/") {
		return false
	}
	if strings.Contains(s, "..") || strings.Contains(s, "@{") || strings.Contains(s, "//") || strings.HasSuffix(s, ".lock") {
		return false
	}
	if strings.ContainsAny(s, " \t\r\n\\~^:?*[]") {
		return false
	}
	return safeBaselineRefRe.MatchString(s)
}

type indexBoundaryProbe struct {
	exists  bool
	size    int64
	modTime int64
}

type readOnlyGitRunner struct {
	repoRoot string
	paths    Paths
}

func (g *readOnlyGitRunner) run(ctx context.Context, args ...string) ([]byte, error) {
	tctx, cancel := context.WithTimeout(ctx, liveGitCmdTimeout)
	defer cancel()

	fullArgs := []string{"--no-pager", "-C", g.repoRoot, "-c", "core.fsmonitor=false", "--git-dir=" + g.paths.GitDir}
	if !g.paths.Bare {
		fullArgs = append(fullArgs, "--work-tree="+g.repoRoot)
	}
	cmd := exec.CommandContext(tctx, "git", append(fullArgs, args...)...)
	env := slices.DeleteFunc(cmd.Environ(), func(entry string) bool {
		return strings.HasPrefix(entry, "GIT_")
	})
	cmd.Env = append(env,
		"GIT_TERMINAL_PROMPT=0",
		"GIT_OPTIONAL_LOCKS=0",
		"GIT_NO_LAZY_FETCH=1",
		"GIT_NO_REPLACE_OBJECTS=1",
		"GIT_ALLOW_PROTOCOL=",
		"GIT_COMMON_DIR="+g.paths.CommonDir,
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

func ObserveLiveWorkspace(ctx context.Context, repoRoot string, explicitBaselineRef string) (LiveObservation, error) {
	explicitRef := strings.TrimSpace(explicitBaselineRef)
	if !ValidateBaselineRef(explicitRef) {
		return LiveObservation{}, ErrInvalidBaselineRef
	}
	absRoot, err := filepath.Abs(repoRoot)
	if err != nil {
		return LiveObservation{}, err
	}
	paths, err := Resolve(absRoot)
	if err != nil {
		return LiveObservation{}, err
	}
	runner := &readOnlyGitRunner{repoRoot: absRoot, paths: paths}

	preBranch, preHead := ReadHead(absRoot)
	preIndex := probeGitIndex(paths.GitDir)
	if testHookAfterPreProbe != nil {
		testHookAfterPreProbe()
	}

	headSHA := preHead
	if headSHA == "" {
		if sha, _, ok := resolveCommitAndTree(ctx, runner, "HEAD"); ok {
			headSHA = sha
		}
	}
	headTreeSHA := ""
	if headSHA != "" {
		if _, tree, ok := resolveCommitAndTree(ctx, runner, headSHA); ok {
			headTreeSHA = tree
		}
	}

	baseline, err := resolvePinnedBaseline(ctx, runner, headSHA, explicitRef)
	if err != nil {
		return LiveObservation{}, err
	}

	degradedReasons := []string{}
	ahead, behind := 0, 0
	if baseline.CommitSHA != "" && headSHA != "" {
		if out, revErr := runner.run(ctx, "rev-list", "--left-right", "--count", baseline.CommitSHA+"..."+headSHA); revErr == nil {
			fields := strings.Fields(strings.TrimSpace(string(out)))
			if len(fields) == 2 {
				behind, _ = strconv.Atoi(fields[0])
				ahead, _ = strconv.Atoi(fields[1])
			}
		} else {
			degradedReasons = append(degradedReasons, "ahead/behind commit distance unavailable")
		}
	}

	changeMap := map[string]*WorkspaceFileChange{}
	getOrCreate := func(path string) *WorkspaceFileChange {
		norm := filepath.ToSlash(strings.TrimPrefix(path, "./"))
		if existing, ok := changeMap[norm]; ok {
			return existing
		}
		entry := &WorkspaceFileChange{
			Path:      norm,
			Component: inferComponentPath(norm),
		}
		changeMap[norm] = entry
		return entry
	}

	if baseline.CommitSHA != "" && headSHA != "" && baseline.CommitSHA != headSHA {
		if out, diffErr := runner.run(ctx, "diff", "--name-status", "-z", "-M", baseline.CommitSHA, headSHA); diffErr == nil {
			for _, rec := range parseNameStatusZ(out) {
				entry := getOrCreate(rec.path)
				entry.InCommittedDiff = true
				if entry.ChangeKind == "" {
					entry.ChangeKind = mapGitStatusKind(rec.code)
				}
			}
		} else {
			degradedReasons = append(degradedReasons, "baseline-to-HEAD committed diff unavailable")
		}
		if out, statErr := runner.run(ctx, "diff", "--numstat", "-z", baseline.CommitSHA, headSHA); statErr == nil {
			for path, stats := range parseNumstatZ(out) {
				entry := getOrCreate(path)
				entry.Additions += stats.additions
				entry.Deletions += stats.deletions
			}
		}
	}

	if !paths.Bare {
		if out, stErr := runner.run(ctx, "status", "--porcelain=v1", "-z", "-uall"); stErr == nil {
			parsePorcelainStatusZ(out, getOrCreate)
		} else {
			degradedReasons = append(degradedReasons, "live worktree status unavailable")
		}

		if out, stErr := runner.run(ctx, "diff", "--cached", "--numstat", "-z"); stErr == nil {
			for path, stats := range parseNumstatZ(out) {
				entry := getOrCreate(path)
				entry.Staged = true
				entry.Additions += stats.additions
				entry.Deletions += stats.deletions
			}
		}
		if out, stErr := runner.run(ctx, "diff", "--numstat", "-z"); stErr == nil {
			for path, stats := range parseNumstatZ(out) {
				entry := getOrCreate(path)
				entry.Unstaged = true
				entry.Additions += stats.additions
				entry.Deletions += stats.deletions
			}
		}
	}

	changes := make([]WorkspaceFileChange, 0, len(changeMap))
	pathsSorted := make([]string, 0, len(changeMap))
	for p := range changeMap {
		pathsSorted = append(pathsSorted, p)
	}
	slices.Sort(pathsSorted)

	var checkoutRoot *os.Root
	if !paths.Bare {
		if r, openErr := os.OpenRoot(absRoot); openErr == nil {
			checkoutRoot = r
			defer checkoutRoot.Close()
		} else {
			degradedReasons = append(degradedReasons, "confined worktree root unavailable for content digests")
		}
	}

	digestedCount := 0
	committedCount, stagedCount, unstagedCount, untrackedCount := 0, 0, 0, 0
	for _, p := range pathsSorted {
		entry := changeMap[p]
		states := make([]string, 0, 4)
		if entry.InCommittedDiff {
			states = append(states, "committed_ahead")
			committedCount++
		}
		if entry.Staged {
			states = append(states, "staged")
			stagedCount++
		}
		if entry.Unstaged {
			states = append(states, "unstaged")
			unstagedCount++
		}
		if entry.Untracked {
			states = append(states, "untracked")
			untrackedCount++
			if entry.ChangeKind == "" {
				entry.ChangeKind = "untracked"
			}
		}
		if entry.ChangeKind == "" {
			entry.ChangeKind = "modified"
		}
		entry.States = states

		if checkoutRoot != nil && (entry.Untracked || entry.Unstaged || entry.Staged) && entry.ChangeKind != "deleted" && digestedCount < maxDigestedWorkFiles {
			if digest, lines, ok := readConfinedFileDigest(checkoutRoot, entry.Path); ok {
				entry.ContentDigest = digest
				if entry.Untracked && entry.Additions == 0 {
					entry.Additions = lines
				}
				digestedCount++
			}
		}
		changes = append(changes, *entry)
	}

	postBranch, postHead := ReadHead(absRoot)
	postIndex := probeGitIndex(paths.GitDir)

	consistency := ConsistencyConsistent
	consistencyReason := ""
	freshness := FreshnessLive
	if preBranch != postBranch || preHead != postHead || preIndex != postIndex {
		consistency = ConsistencyNonAtomicDrift
		consistencyReason = "Worktree HEAD or Git index changed while read-only observation was in progress."
		freshness = FreshnessStale
	} else if len(degradedReasons) > 0 {
		consistency = ConsistencyDegraded
		consistencyReason = strings.Join(degradedReasons, "; ")
		freshness = FreshnessDegraded
	}

	isLinked := paths.GitDir != paths.CommonDir
	worktreeID := "main-worktree"
	if isLinked {
		worktreeID = filepath.Base(paths.GitDir)
	}
	branch := postBranch
	if branch == "" {
		branch = preBranch
	}
	if branch == "" {
		branch = "detached"
	}

	ws := LiveWorkspaceState{
		WorktreeID:         worktreeID,
		IsLinkedWorktree:   isLinked,
		Branch:             branch,
		HeadSHA:            headSHA,
		HeadTreeSHA:        headTreeSHA,
		Dirty:              stagedCount > 0 || unstagedCount > 0 || untrackedCount > 0,
		CommitsAhead:       ahead,
		CommitsBehind:      behind,
		CommittedDiffCount: committedCount,
		StagedCount:        stagedCount,
		UnstagedCount:      unstagedCount,
		UntrackedCount:     untrackedCount,
		Changes:            changes,
	}
	ws.WorkspaceDigest = computeWorkspaceDigest(baseline, ws, consistency)

	return LiveObservation{
		Baseline:               baseline,
		Workspace:              ws,
		ObservationConsistency: consistency,
		ConsistencyReason:      consistencyReason,
		Freshness:              freshness,
		ObservedAt:             time.Now().UTC().Format(time.RFC3339),
	}, nil
}

func resolvePinnedBaseline(ctx context.Context, runner *readOnlyGitRunner, headSHA, explicitRef string) (PinnedBaseline, error) {
	baseBranch := detectBaseBranchName(ctx, runner)

	localRef := "refs/heads/" + baseBranch
	remoteRef := "refs/remotes/origin/" + baseBranch

	var localCand *BaselineCandidate
	if sha, tree, ok := resolveCommitAndTree(ctx, runner, localRef); ok {
		localCand = &BaselineCandidate{
			Role:       BaselineRoleLocalBase,
			Ref:        localRef,
			DisplayRef: baseBranch,
			CommitSHA:  sha,
			TreeSHA:    tree,
			Available:  true,
		}
	}

	var remoteCand *BaselineCandidate
	if sha, tree, ok := resolveCommitAndTree(ctx, runner, remoteRef); ok {
		remoteCand = &BaselineCandidate{
			Role:       BaselineRoleRemoteTracking,
			Ref:        remoteRef,
			DisplayRef: "origin/" + baseBranch,
			CommitSHA:  sha,
			TreeSHA:    tree,
			Available:  true,
		}
	}

	var mergeTargetRef, mergeTargetSHA string
	if remoteCand != nil {
		mergeTargetRef = remoteCand.Ref
		mergeTargetSHA = remoteCand.CommitSHA
	} else if localCand != nil {
		mergeTargetRef = localCand.Ref
		mergeTargetSHA = localCand.CommitSHA
	}
	var mergeCand *BaselineCandidate
	if mergeTargetSHA != "" && headSHA != "" {
		if out, err := runner.run(ctx, "merge-base", mergeTargetSHA, headSHA); err == nil {
			mbSHA := gitObjectID(strings.TrimSpace(string(out)))
			if mbSHA != "" {
				if _, tree, ok := resolveCommitAndTree(ctx, runner, mbSHA); ok {
					mergeCand = &BaselineCandidate{
						Role:       BaselineRoleMergeBase,
						Ref:        fmt.Sprintf("merge-base(%s, HEAD)", mergeTargetRef),
						DisplayRef: "merge-base",
						CommitSHA:  mbSHA,
						TreeSHA:    tree,
						Available:  true,
					}
				}
			}
		}
	}

	distinctSHAs := map[string]bool{}
	if localCand != nil {
		distinctSHAs[localCand.CommitSHA] = true
		if remoteCand != nil && localCand.CommitSHA != remoteCand.CommitSHA {
			localCand.DivergedFrom = remoteCand.DisplayRef
			remoteCand.DivergedFrom = localCand.DisplayRef
		}
	}
	if remoteCand != nil {
		distinctSHAs[remoteCand.CommitSHA] = true
	}
	if mergeCand != nil {
		distinctSHAs[mergeCand.CommitSHA] = true
		if remoteCand != nil && mergeCand.CommitSHA != remoteCand.CommitSHA {
			mergeCand.DivergedFrom = remoteCand.DisplayRef
		} else if localCand != nil && mergeCand.CommitSHA != localCand.CommitSHA {
			mergeCand.DivergedFrom = localCand.DisplayRef
		}
	}

	candidates := make([]BaselineCandidate, 0, 4)
	if remoteCand != nil {
		candidates = append(candidates, *remoteCand)
	}
	if localCand != nil {
		candidates = append(candidates, *localCand)
	}
	if mergeCand != nil {
		candidates = append(candidates, *mergeCand)
	}

	pinned := PinnedBaseline{
		LocalBase:             localCand,
		RemoteTracking:        remoteCand,
		MergeBase:             mergeCand,
		Candidates:            candidates,
		RefSeparationDistinct: len(distinctSHAs) > 1,
	}

	if explicitRef != "" {
		pinned.ExplicitSelection = true
		switch explicitRef {
		case BaselineRoleRemoteTracking:
			if remoteCand == nil {
				return PinnedBaseline{}, ErrBaselineNotFound
			}
			pinned.Role = remoteCand.Role
			pinned.Ref = remoteCand.Ref
			pinned.DisplayRef = remoteCand.DisplayRef
			pinned.CommitSHA = remoteCand.CommitSHA
			pinned.TreeSHA = remoteCand.TreeSHA
			return pinned, nil
		case BaselineRoleLocalBase:
			if localCand == nil {
				return PinnedBaseline{}, ErrBaselineNotFound
			}
			pinned.Role = localCand.Role
			pinned.Ref = localCand.Ref
			pinned.DisplayRef = localCand.DisplayRef
			pinned.CommitSHA = localCand.CommitSHA
			pinned.TreeSHA = localCand.TreeSHA
			return pinned, nil
		case BaselineRoleMergeBase:
			if mergeCand == nil {
				return PinnedBaseline{}, ErrBaselineNotFound
			}
			pinned.Role = mergeCand.Role
			pinned.Ref = mergeCand.Ref
			pinned.DisplayRef = mergeCand.DisplayRef
			pinned.CommitSHA = mergeCand.CommitSHA
			pinned.TreeSHA = mergeCand.TreeSHA
			return pinned, nil
		}

		if remoteCand != nil && (explicitRef == remoteCand.Ref || explicitRef == remoteCand.DisplayRef) {
			pinned.Role = remoteCand.Role
			pinned.Ref = remoteCand.Ref
			pinned.DisplayRef = remoteCand.DisplayRef
			pinned.CommitSHA = remoteCand.CommitSHA
			pinned.TreeSHA = remoteCand.TreeSHA
			return pinned, nil
		}
		if localCand != nil && (explicitRef == localCand.Ref || explicitRef == localCand.DisplayRef) {
			pinned.Role = localCand.Role
			pinned.Ref = localCand.Ref
			pinned.DisplayRef = localCand.DisplayRef
			pinned.CommitSHA = localCand.CommitSHA
			pinned.TreeSHA = localCand.TreeSHA
			return pinned, nil
		}

		sha, tree, ok := resolveCommitAndTree(ctx, runner, explicitRef)
		if !ok {
			return PinnedBaseline{}, ErrBaselineNotFound
		}
		pinned.Role = BaselineRoleExplicitRef
		pinned.Ref = explicitRef
		pinned.DisplayRef = explicitRef
		pinned.CommitSHA = sha
		pinned.TreeSHA = tree
		pinned.Candidates = append(pinned.Candidates, BaselineCandidate{
			Role:       BaselineRoleExplicitRef,
			Ref:        explicitRef,
			DisplayRef: explicitRef,
			CommitSHA:  sha,
			TreeSHA:    tree,
			Available:  true,
		})
		return pinned, nil
	}

	if remoteCand != nil {
		pinned.Role = remoteCand.Role
		pinned.Ref = remoteCand.Ref
		pinned.DisplayRef = remoteCand.DisplayRef
		pinned.CommitSHA = remoteCand.CommitSHA
		pinned.TreeSHA = remoteCand.TreeSHA
		return pinned, nil
	}
	if localCand != nil {
		pinned.Role = localCand.Role
		pinned.Ref = localCand.Ref
		pinned.DisplayRef = localCand.DisplayRef
		pinned.CommitSHA = localCand.CommitSHA
		pinned.TreeSHA = localCand.TreeSHA
		return pinned, nil
	}
	if mergeCand != nil {
		pinned.Role = mergeCand.Role
		pinned.Ref = mergeCand.Ref
		pinned.DisplayRef = mergeCand.DisplayRef
		pinned.CommitSHA = mergeCand.CommitSHA
		pinned.TreeSHA = mergeCand.TreeSHA
		return pinned, nil
	}
	sha, tree, ok := resolveCommitAndTree(ctx, runner, "HEAD")
	if !ok {
		return PinnedBaseline{}, ErrBaselineNotFound
	}
	pinned.Role = BaselineRoleExplicitRef
	pinned.Ref = "HEAD"
	pinned.DisplayRef = "HEAD"
	pinned.CommitSHA = sha
	pinned.TreeSHA = tree
	pinned.Candidates = append(pinned.Candidates, BaselineCandidate{
		Role:       BaselineRoleExplicitRef,
		Ref:        "HEAD",
		DisplayRef: "HEAD",
		CommitSHA:  sha,
		TreeSHA:    tree,
		Available:  true,
	})
	return pinned, nil
}

func detectBaseBranchName(ctx context.Context, runner *readOnlyGitRunner) string {
	if out, err := runner.run(ctx, "symbolic-ref", "--short", "refs/remotes/origin/HEAD"); err == nil {
		ref := strings.TrimSpace(string(out))
		if trimmed, ok := strings.CutPrefix(ref, "origin/"); ok && trimmed != "" {
			return trimmed
		}
	}
	for _, candidate := range []struct{ branch, ref string }{
		{"main", "refs/remotes/origin/main"},
		{"main", "refs/heads/main"},
		{"master", "refs/remotes/origin/master"},
		{"master", "refs/heads/master"},
	} {
		if _, _, ok := resolveCommitAndTree(ctx, runner, candidate.ref); ok {
			return candidate.branch
		}
	}
	return "main"
}

func resolveCommitAndTree(ctx context.Context, runner *readOnlyGitRunner, ref string) (string, string, bool) {
	commitOut, err := runner.run(ctx, "rev-parse", "--verify", "--quiet", ref+"^{commit}")
	if err != nil {
		return "", "", false
	}
	commitSHA := gitObjectID(strings.TrimSpace(string(commitOut)))
	if commitSHA == "" {
		return "", "", false
	}
	treeOut, err := runner.run(ctx, "rev-parse", "--verify", "--quiet", commitSHA+"^{tree}")
	if err != nil {
		return "", "", false
	}
	treeSHA := gitObjectID(strings.TrimSpace(string(treeOut)))
	if treeSHA == "" {
		return "", "", false
	}
	return commitSHA, treeSHA, true
}

func probeGitIndex(gitDir string) indexBoundaryProbe {
	root, err := os.OpenRoot(gitDir)
	if err != nil {
		return indexBoundaryProbe{}
	}
	defer root.Close()
	info, err := root.Stat("index")
	if err != nil || !info.Mode().IsRegular() {
		return indexBoundaryProbe{}
	}
	return indexBoundaryProbe{
		exists:  true,
		size:    info.Size(),
		modTime: info.ModTime().UnixNano(),
	}
}

type nameStatusRecord struct {
	code string
	path string
}

func parseNameStatusZ(raw []byte) []nameStatusRecord {
	tokens := bytes.Split(raw, []byte{0})
	out := make([]nameStatusRecord, 0, len(tokens)/2)
	for i := 0; i < len(tokens); {
		code := string(tokens[i])
		i++
		if code == "" {
			continue
		}
		if (strings.HasPrefix(code, "R") || strings.HasPrefix(code, "C")) && i+1 < len(tokens) {

			i++
			dest := string(tokens[i])
			i++
			if dest != "" {
				out = append(out, nameStatusRecord{code: code[:1], path: dest})
			}
			continue
		}
		if i < len(tokens) {
			p := string(tokens[i])
			i++
			if p != "" {
				out = append(out, nameStatusRecord{code: code[:1], path: p})
			}
		}
	}
	return out
}

type lineDelta struct {
	additions int
	deletions int
}

func parseNumstatZ(raw []byte) map[string]lineDelta {
	out := map[string]lineDelta{}
	tokens := bytes.Split(raw, []byte{0})
	for i := 0; i < len(tokens); i++ {
		tok := string(tokens[i])
		if tok == "" {
			continue
		}
		parts := strings.Split(tok, "\t")
		if len(parts) < 3 {
			continue
		}
		add, _ := strconv.Atoi(parts[0])
		del, _ := strconv.Atoi(parts[1])
		path := parts[2]
		if path == "" && i+2 < len(tokens) {

			path = string(tokens[i+2])
			i += 2
		}
		if path == "" {
			continue
		}
		norm := filepath.ToSlash(strings.TrimPrefix(path, "./"))
		cur := out[norm]
		cur.additions += add
		cur.deletions += del
		out[norm] = cur
	}
	return out
}

func parsePorcelainStatusZ(raw []byte, getOrCreate func(string) *WorkspaceFileChange) {
	tokens := bytes.Split(raw, []byte{0})
	for i := 0; i < len(tokens); i++ {
		rec := string(tokens[i])
		if len(rec) < 4 {
			continue
		}
		x := rec[0]
		y := rec[1]
		path := rec[3:]

		if x == 'R' || x == 'C' || y == 'R' || y == 'C' {
			if i+1 < len(tokens) {
				i++
			}
		}
		if path == "" {
			continue
		}
		entry := getOrCreate(path)
		if x == '?' && y == '?' {
			entry.Untracked = true
			entry.WorktreeStatus = "?"
			entry.ChangeKind = "untracked"
			continue
		}
		if x != ' ' && x != '?' && x != '!' {
			entry.Staged = true
			entry.IndexStatus = string(x)
			if entry.ChangeKind == "" {
				entry.ChangeKind = mapGitStatusKind(string(x))
			}
		}
		if y != ' ' && y != '?' && y != '!' {
			entry.Unstaged = true
			entry.WorktreeStatus = string(y)
			if entry.ChangeKind == "" {
				entry.ChangeKind = mapGitStatusKind(string(y))
			}
		}
	}
}

func mapGitStatusKind(code string) string {
	switch code {
	case "A":
		return "added"
	case "D":
		return "deleted"
	case "R":
		return "renamed"
	case "C":
		return "copied"
	case "?":
		return "untracked"
	default:
		return "modified"
	}
}

func readConfinedFileDigest(root *os.Root, relPath string) (string, int, bool) {
	clean := filepath.Clean(filepath.FromSlash(relPath))
	if !filepath.IsLocal(clean) {
		return "", 0, false
	}
	info, err := root.Lstat(clean)
	if err != nil || !info.Mode().IsRegular() {
		return "", 0, false
	}
	f, err := root.Open(clean)
	if err != nil {
		return "", 0, false
	}
	defer f.Close()
	data, err := io.ReadAll(io.LimitReader(f, maxUntrackedReadBytes+1))
	if err != nil {
		return "", 0, false
	}
	truncated := len(data) > maxUntrackedReadBytes
	if truncated {
		data = data[:maxUntrackedReadBytes]
	}
	h := sha256.New()
	_, _ = h.Write(data)
	_, _ = fmt.Fprintf(h, "\x00size=%d\x00trunc=%t", info.Size(), truncated)
	lines := bytes.Count(data, []byte{'\n'})
	if len(data) > 0 && data[len(data)-1] != '\n' {
		lines++
	}
	return "sha256:" + hex.EncodeToString(h.Sum(nil))[:24], lines, true
}

func inferComponentPath(slashPath string) string {
	parts := strings.Split(strings.TrimPrefix(slashPath, "./"), "/")
	if len(parts) == 1 {
		return "."
	}
	if len(parts) >= 3 && (parts[0] == "internal" || parts[0] == "cmd" || parts[0] == "pkg" || parts[0] == "web") {
		return parts[0] + "/" + parts[1]
	}
	if parts[0] == ".decapod" && len(parts) >= 3 {
		return parts[0] + "/" + parts[1] + "/" + parts[2]
	}
	return parts[0]
}

func computeWorkspaceDigest(baseline PinnedBaseline, ws LiveWorkspaceState, consistency string) string {
	h := sha256.New()
	_, _ = fmt.Fprintf(h, "base=%s|%s|%s\x00head=%s|%s\x00cons=%s\x00",
		baseline.Ref, baseline.CommitSHA, baseline.TreeSHA, ws.HeadSHA, ws.HeadTreeSHA, consistency)
	for _, ch := range ws.Changes {
		_, _ = fmt.Fprintf(h, "%s|%s|%s|%d|%d|%s\n",
			ch.Path, ch.ChangeKind, strings.Join(ch.States, ","), ch.Additions, ch.Deletions, ch.ContentDigest)
	}
	return "sha256:" + hex.EncodeToString(h.Sum(nil))[:32]
}
