package sqliteadapter

import (
	"bytes"
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/DecapodLabs/darkmatter/internal/localgit"
	"github.com/DecapodLabs/darkmatter/internal/snapshot"
)

const (
	defaultAdapterEvidenceLimit    = 200
	maxAdapterEvidenceLimit        = 500
	defaultAdapterMaxWorktreeFiles = 256
	maxAdapterMaxWorktreeFiles     = 1024
	maxGovernanceArtifactBytes     = 2 * 1024 * 1024
	maxWorktreeDigestFileBytes     = 4 * 1024 * 1024
	adapterGitTimeout              = 10 * time.Second
)

var canonicalAdapterTables = []string{
	"repository_scope",
	"tasks",
	"task_dependencies",
	"task_tags",
	"task_owners",
	"task_verification",
	"events",
	"agents",
	"authoring_bindings",
	"sessions",
	"claims",
	"proof_events",
	"approvals",
	"health_cache",
	"knowledge",
	"decisions",
	"obligations",
	"obligation_edges",
	"risk_zones",
	"nodes",
	"node_edges",
	"reflexes",
	"summaries",
	"context_capsules",
}

type AdapterEvidenceOptions struct {
	Limit              int
	MaxWorktreeFiles   int
	IncludeFileDigests *bool
	TaskID             string
	CapsuleID          string
	ObservedAt         time.Time
}

func (o AdapterEvidenceOptions) normalized() (limit, maxFiles int, includeDigests bool, now time.Time) {
	limit = o.Limit
	if limit <= 0 {
		limit = defaultAdapterEvidenceLimit
	} else if limit > maxAdapterEvidenceLimit {
		limit = maxAdapterEvidenceLimit
	}
	maxFiles = o.MaxWorktreeFiles
	if maxFiles <= 0 {
		maxFiles = defaultAdapterMaxWorktreeFiles
	} else if maxFiles > maxAdapterMaxWorktreeFiles {
		maxFiles = maxAdapterMaxWorktreeFiles
	}
	includeDigests = true
	if o.IncludeFileDigests != nil {
		includeDigests = *o.IncludeFileDigests
	}
	now = o.ObservedAt
	if now.IsZero() {
		now = time.Now().UTC()
	} else {
		now = now.UTC()
	}
	return limit, maxFiles, includeDigests, now
}

func (r *Reader) ReadAdapterEvidence(ctx context.Context, opts AdapterEvidenceOptions) (snapshot.DecapodAdapterEvidence, error) {
	limit, maxFiles, includeDigests, now := opts.normalized()
	nowRFC := now.Format(time.RFC3339)

	checkoutID := canonicalCheckoutID(r.RepoRoot)
	repoName := detectRepoName(r.RepoRoot)
	initialBranch, initialHead := localgit.ReadHead(r.RepoRoot)

	ev := snapshot.DecapodAdapterEvidence{
		SchemaVersion: snapshot.DecapodAdapterEvidenceSchema,
		GeneratedAt:   nowRFC,
		Authority:     snapshot.DefaultAuthorityBoundary(),
		Source: snapshot.AdapterSourceIdentity{
			Mode:                "local_sqlite",
			Repository:          repoName,
			CheckoutID:          checkoutID,
			Branch:              initialBranch,
			HeadCommit:          initialHead,
			ObservedAt:          nowRFC,
			Watermark:           "disconnected",
			Freshness:           "live",
			SourceQuality:       "complete",
			SchemaCompatibility: "unavailable",
			ReadOnly:            true,
			ExcludedSensitivePaths: []string{
				"<user_config_or_state>/cloud-sessions",
				".decapod/data/workspace-leases/*.lock",
				"<user_config_or_state>/cloud-custody",
				".decapod/data/.retired-jsonl/*",
			},
		},
	}

	var carriers []string
	addCarrier := func(c string) {
		carriers = appendUnique(carriers, c)
	}
	addTypedErr := func(code, source, msg string, recoverable bool) {
		ev.Source.TypedErrors = append(ev.Source.TypedErrors, snapshot.AdapterTypedError{
			Code:        code,
			Source:      source,
			Message:     msg,
			Recoverable: recoverable,
		})
	}
	addUncertainty := func(u snapshot.EvidenceUncertaintyItem) {
		ev.CapsuleInputs.Uncertainty = append(ev.CapsuleInputs.Uncertainty, u)
	}

	gitPaths, gitErr := localgit.Resolve(r.RepoRoot)
	var worktreeDigestHash string
	if gitErr != nil {
		ev.Workspace = snapshot.LiveWorkspaceSnapshot{
			Available:         false,
			UnavailableReason: gitErr.Error(),
			Branch:            initialBranch,
			HeadCommit:        initialHead,
			MaxEntries:        maxFiles,
		}
		addTypedErr("GIT_METADATA_UNAVAILABLE", "git", gitErr.Error(), true)
		addUncertainty(snapshot.EvidenceUncertaintyItem{
			Code:                    "GIT_METADATA_UNAVAILABLE",
			Severity:                "warning",
			Domain:                  "live_workspace",
			Message:                 "Git metadata is unavailable in the selected checkout; live worktree diff and tree digests cannot be verified.",
			MissingOrPartialSources: []string{"git"},
		})
	} else {
		addCarrier("git_worktree")
		ev.Source.IsLinkedWorktree = gitPaths.GitDir != gitPaths.CommonDir
		if ev.Source.IsLinkedWorktree {
			ev.Source.WorktreeID = filepath.Base(gitPaths.GitDir)
		} else {
			ev.Source.WorktreeID = checkoutID
		}
		if initialHead != "" {
			if treeOut, err := runReadOnlyGit(ctx, r.RepoRoot, gitPaths, "rev-parse", "--verify", initialHead+"^{tree}"); err == nil {
				ev.Source.HeadTree = strings.ToLower(strings.TrimSpace(string(treeOut)))
			}
		}
		ws, wsDigest, wsErr := readLiveWorkspaceSnapshot(ctx, r.RepoRoot, gitPaths, ev.Source.WorktreeID, initialBranch, initialHead, ev.Source.HeadTree, maxFiles, includeDigests)
		ev.Workspace = ws
		worktreeDigestHash = wsDigest
		if wsErr != nil {
			addTypedErr("GIT_WORKTREE_STATUS_ERROR", "git", wsErr.Error(), true)
			addUncertainty(snapshot.EvidenceUncertaintyItem{
				Code:                    "GIT_WORKTREE_STATUS_ERROR",
				Severity:                "warning",
				Domain:                  "live_workspace",
				Message:                 "Unable to inspect complete live Git worktree status.",
				MissingOrPartialSources: []string{"git:status"},
			})
		}
		if ws.Truncated {
			addUncertainty(snapshot.EvidenceUncertaintyItem{
				Code:     "LIVE_WORKTREE_TRUNCATED",
				Severity: "warning",
				Domain:   "live_workspace",
				Message:  fmt.Sprintf("Live worktree status capped at %d of %d entries.", ws.MaxEntries, ws.TotalEntries),
			})
		}
	}

	worktreeFileByPath := map[string]snapshot.WorkspaceFileDigest{}
	for _, f := range ev.Workspace.Files {
		worktreeFileByPath[f.Path] = f
	}
	govParsed := readTrackedDecapodArtifacts(r.RepoRoot, worktreeFileByPath, &ev, addCarrier, addTypedErr, addUncertainty)

	ev.Source.PinnedBaseline = resolvePinnedBaseline(ctx, r.RepoRoot, gitPaths, gitErr == nil, initialHead, govParsed)
	if ev.Source.PinnedBaseline == nil || ev.Source.PinnedBaseline.CommitSHA == "" {
		addUncertainty(snapshot.EvidenceUncertaintyItem{
			Code:                    "PINNED_BASELINE_UNAVAILABLE",
			Severity:                "warning",
			Domain:                  "provenance",
			Message:                 "No pinned accepted baseline commit was observed in governance.json or Git refs.",
			MissingOrPartialSources: []string{"governance.json:change.base_commit", "git:origin/main"},
		})
	}

	state, dbPath, dbFile, stateErr := r.localSourceState()
	ev.Source.LocalState = state
	sqliteMutatedDuringRead := false
	sqliteStorageWatermark := ""

	switch state {
	case snapshot.LocalSourceReady:
		db, openErr := openReadOnlySQLiteZeroSidecar(dbPath)
		if openErr != nil {
			ev.Source.SourceQuality = "unavailable"
			ev.Source.Freshness = "degraded"
			addTypedErr("SQLITE_OPEN_FAILED", "sqlite", "Failed to open local Decapod SQLite store in read-only mode.", true)
			addUncertainty(snapshot.EvidenceUncertaintyItem{
				Code:                    "SQLITE_OPEN_FAILED",
				Severity:                "blocker",
				Domain:                  "sqlite",
				Message:                 "Local SQLite store could not be opened strictly read-only.",
				MissingOrPartialSources: []string{"sqlite:decapod.db"},
			})
		} else {
			defer db.Close()
			obs, beginErr := beginSQLiteObservation(ctx, db)
			if beginErr != nil {
				ev.Source.SourceQuality = "unavailable"
				ev.Source.Freshness = "degraded"
				addTypedErr("SQLITE_READ_TX_FAILED", "sqlite", "Unable to start a query-only SQLite read transaction.", true)
			} else {
				defer obs.close()
				addCarrier("local_sqlite")
				sqliteMutatedDuringRead, sqliteStorageWatermark = r.populateSQLiteAdapterInputs(
					ctx, obs, dbFile, limit, now, initialHead, &ev, addTypedErr, addUncertainty,
				)
			}
		}
	case snapshot.LocalSourceMissing, snapshot.LocalSourceNotDirectory, snapshot.LocalSourceInaccessible:
		ev.Source.Mode = "disconnected"
		ev.Source.Freshness = "disconnected"
		ev.Source.SourceQuality = "unavailable"
		addTypedErr("CHECKOUT_UNAVAILABLE", "filesystem", "Selected repository directory is unavailable or inaccessible.", true)
	case snapshot.LocalSourceStoreUnreadable:
		ev.Source.Freshness = "degraded"
		ev.Source.SourceQuality = "unavailable"
		msg := "Local SQLite store or sidecar is unreadable or escapes checkout scope."
		if stateErr != nil {
			msg = stateErr.Error()
		}
		addTypedErr("SQLITE_STORE_UNREADABLE", "sqlite", msg, false)
		addUncertainty(snapshot.EvidenceUncertaintyItem{
			Code:                    "SQLITE_STORE_UNREADABLE",
			Severity:                "blocker",
			Domain:                  "sqlite",
			Message:                 msg,
			MissingOrPartialSources: []string{"sqlite:decapod.db"},
		})
	default:

		ev.Source.Freshness = "degraded"
		ev.Source.SourceQuality = "partial"
		addTypedErr("SQLITE_STORE_MISSING", "sqlite", "No local .decapod/data/decapod.db SQLite store was found in the selected checkout.", true)
		addUncertainty(snapshot.EvidenceUncertaintyItem{
			Code:                    "SQLITE_STORE_MISSING",
			Severity:                "warning",
			Domain:                  "sqlite",
			Message:                 "Local SQLite database is absent; only Git worktree and tracked repository artifacts were observed.",
			MissingOrPartialSources: []string{"sqlite:decapod.db"},
		})
	}

	tornRead := sqliteMutatedDuringRead
	if canonicalCheckoutID(r.RepoRoot) != checkoutID {
		tornRead = true
		ev.Source.Freshness = "stale"
		ev.Source.SourceQuality = "torn_or_mutated"
		addTypedErr("TORN_SNAPSHOT_CHECKOUT_MOVED", "filesystem", "Selected checkout path changed while reading.", true)
		addUncertainty(snapshot.EvidenceUncertaintyItem{
			Code:     "TORN_SNAPSHOT_CHECKOUT_MOVED",
			Severity: "blocker",
			Domain:   "provenance",
			Message:  "Checkout directory changed during observation; refresh before relying on this evidence.",
		})
	}
	if currentBranch, currentHead := localgit.ReadHead(r.RepoRoot); currentBranch != initialBranch || currentHead != initialHead {
		tornRead = true
		ev.Source.Freshness = "stale"
		ev.Source.SourceQuality = "torn_or_mutated"
		addTypedErr("TORN_SNAPSHOT_HEAD_CHANGED", "git", "Checkout HEAD changed during read-only observation.", true)
		addUncertainty(snapshot.EvidenceUncertaintyItem{
			Code:     "TORN_SNAPSHOT_HEAD_CHANGED",
			Severity: "blocker",
			Domain:   "provenance",
			Message:  "Git HEAD moved during observation; receipts cannot certify the mutated revision.",
		})
	}

	for _, c := range ev.Inputs.Custody {
		if c.RecordKind == "authoring_binding" && c.Branch != "" && c.Branch == ev.Source.Branch && c.WorktreeID != "" {
			ev.Source.WorktreeID = c.WorktreeID
			ev.Workspace.WorktreeIdentity = c.WorktreeID
			break
		}
	}

	ev.Source.Watermark = composeAdapterWatermark(sqliteStorageWatermark, ev.Source.LatestEventSeq, initialHead, worktreeDigestHash)

	buildCapsuleEvidenceInputs(&ev, govParsed, carriers, tornRead, opts.TaskID, opts.CapsuleID)

	if ev.Source.Notice == "" && len(ev.Source.TypedErrors) > 0 {
		codes := make([]string, 0, len(ev.Source.TypedErrors))
		for _, te := range ev.Source.TypedErrors {
			codes = appendUnique(codes, te.Code)
		}
		ev.Source.Notice = "Observation completed with typed disclosures: " + strings.Join(codes, ", ") + "."
	}
	ev.EnsureNonNilSlices()
	return ev, nil
}

func (r *Reader) AdapterEvidenceWatermark(ctx context.Context) string {
	base := r.Watermark(ctx)
	var parts []string
	parts = append(parts, base)
	if root, err := os.OpenRoot(r.RepoRoot); err == nil {
		defer root.Close()
		for _, rel := range []string{
			filepath.Join(".decapod", "governance.json"),
			filepath.Join(".decapod", "config.toml"),
			filepath.Join(".decapod", "managed", ".manifest.json"),
		} {
			if info, err := root.Stat(rel); err == nil && info.Mode().IsRegular() {
				parts = append(parts, fmt.Sprintf("%s:%d:%d", filepath.Base(rel), info.ModTime().UnixNano(), info.Size()))
			}
		}
	}
	if gitPaths, err := localgit.Resolve(r.RepoRoot); err == nil {
		if out, err := runReadOnlyGit(ctx, r.RepoRoot, gitPaths, "status", "--porcelain=v1", "-z", "-uall"); err == nil {
			sum := sha256.Sum256(out)
			parts = append(parts, "wt:"+hex.EncodeToString(sum[:8]))
		}
	}
	return strings.Join(parts, "|")
}

func composeAdapterWatermark(sqliteWM string, latestSeq int64, headCommit, worktreeDigest string) string {
	var parts []string
	if latestSeq > 0 {
		parts = append(parts, "seq:"+strconv.FormatInt(latestSeq, 10))
	}
	if sqliteWM != "" && sqliteWM != "disconnected" {
		parts = append(parts, sqliteWM)
	}
	if headCommit != "" {
		parts = append(parts, "head:"+headCommit[:min(12, len(headCommit))])
	}
	if worktreeDigest != "" {
		parts = append(parts, "wt:"+worktreeDigest)
	}
	if len(parts) == 0 {
		return "disconnected"
	}
	return strings.Join(parts, "|")
}

func runReadOnlyGit(ctx context.Context, repoRoot string, paths localgit.Paths, args ...string) ([]byte, error) {
	tctx, cancel := context.WithTimeout(ctx, adapterGitTimeout)
	defer cancel()

	fullArgs := []string{"--no-pager", "-C", repoRoot, "-c", "core.fsmonitor=false", "--git-dir=" + paths.GitDir}
	if !paths.Bare {
		fullArgs = append(fullArgs, "--work-tree="+repoRoot)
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

func readLiveWorkspaceSnapshot(
	ctx context.Context,
	repoRoot string,
	gitPaths localgit.Paths,
	worktreeID, branch, headCommit, headTree string,
	maxFiles int,
	includeDigests bool,
) (snapshot.LiveWorkspaceSnapshot, string, error) {
	ws := snapshot.LiveWorkspaceSnapshot{
		Available:        true,
		WorktreeIdentity: worktreeID,
		Branch:           branch,
		HeadCommit:       headCommit,
		HeadTree:         headTree,
		MaxEntries:       maxFiles,
		Files:            []snapshot.WorkspaceFileDigest{},
	}
	if gitPaths.Bare {
		ws.Available = false
		ws.UnavailableReason = "bare repository has no live worktree"
		return ws, "bare", nil
	}

	raw, err := runReadOnlyGit(ctx, repoRoot, gitPaths, "status", "--porcelain=v1", "-z", "-uall")
	if err != nil {
		ws.Available = false
		ws.UnavailableReason = "git worktree status unavailable"
		return ws, "", err
	}

	root, rootErr := os.OpenRoot(repoRoot)
	if rootErr == nil {
		defer root.Close()
	}

	hasher := sha256.New()
	hasher.Write(raw)

	tokens := bytes.Split(raw, []byte{0})
	for i := 0; i < len(tokens); i++ {
		tok := tokens[i]
		if len(tok) < 4 || tok[2] != ' ' {
			continue
		}
		x := tok[0]
		y := tok[1]
		path := filepath.ToSlash(string(tok[3:]))
		prevPath := ""
		if (x == 'R' || x == 'C' || y == 'R' || y == 'C') && i+1 < len(tokens) {
			i++
			prevPath = filepath.ToSlash(string(tokens[i]))
		}
		if path == "" {
			continue
		}

		ws.TotalEntries++
		state, isStaged, isUnstaged, isUntracked := classifyPorcelainStatus(x, y)
		if isStaged {
			ws.StagedCount++
		}
		if isUnstaged {
			ws.UnstagedCount++
		}
		if isUntracked {
			ws.UntrackedCount++
		}

		if len(ws.Files) >= maxFiles {
			ws.Truncated = true
			continue
		}

		entry := snapshot.WorkspaceFileDigest{
			Path:           path,
			PreviousPath:   prevPath,
			State:          state,
			IndexStatus:    string(x),
			WorktreeStatus: string(y),
			DigestStatus:   "skipped",
		}
		if state == "deleted" || y == 'D' || (x == 'D' && y == ' ') {
			entry.DigestStatus = "deleted"
		} else if includeDigests {
			if rootErr != nil {
				entry.DigestStatus = "unreadable"
			} else {
				digest, size, dStatus := hashConfinedRegularFile(root, path, maxWorktreeDigestFileBytes)
				entry.SHA256 = digest
				entry.SizeBytes = size
				entry.DigestStatus = dStatus
				hasher.Write([]byte(path + "\x00" + digest + "\x00"))
			}
		}
		ws.Files = append(ws.Files, entry)
	}

	sort.Slice(ws.Files, func(i, j int) bool {
		return ws.Files[i].Path < ws.Files[j].Path
	})
	ws.Dirty = ws.TotalEntries > 0
	return ws, hex.EncodeToString(hasher.Sum(nil)[:8]), nil
}

func classifyPorcelainStatus(x, y byte) (state string, staged, unstaged, untracked bool) {
	if x == '?' && y == '?' {
		return "untracked", false, false, true
	}
	if x == 'U' || y == 'U' || (x == 'A' && y == 'A') || (x == 'D' && y == 'D') {
		return "conflicted", true, true, false
	}
	staged = x != ' ' && x != '?'
	unstaged = y != ' ' && y != '?'
	switch {
	case x == 'D' && y == ' ', x == ' ' && y == 'D':
		return "deleted", staged, unstaged, false
	case x == 'R' || y == 'R':
		return "renamed", staged, unstaged, false
	case staged && unstaged:
		return "staged_and_unstaged", true, true, false
	case staged:
		return "staged", true, false, false
	default:
		return "unstaged", false, true, false
	}
}

func hashConfinedRegularFile(root *os.Root, relSlash string, maxBytes int64) (digest string, size int64, status string) {
	rel := filepath.FromSlash(relSlash)
	if !filepath.IsLocal(rel) {
		return "", 0, "unreadable"
	}
	info, err := root.Lstat(rel)
	if err != nil {
		if os.IsNotExist(err) {
			return "", 0, "deleted"
		}
		return "", 0, "unreadable"
	}
	if !info.Mode().IsRegular() {
		return "", 0, "non_regular"
	}
	if info.Size() > maxBytes {
		return "", info.Size(), "oversized"
	}
	f, err := root.Open(rel)
	if err != nil {
		return "", 0, "unreadable"
	}
	defer f.Close()
	h := sha256.New()
	n, err := io.Copy(h, io.LimitReader(f, maxBytes+1))
	if err != nil {
		return "", 0, "unreadable"
	}
	if n > maxBytes {
		return "", n, "oversized"
	}
	return hex.EncodeToString(h.Sum(nil)), n, "computed"
}

func readConfinedRegularFile(root *os.Root, relSlash string, maxBytes int64) (data []byte, digest string, size int64, status string) {
	rel := filepath.FromSlash(relSlash)
	if !filepath.IsLocal(rel) {
		return nil, "", 0, "unreadable"
	}
	info, err := root.Lstat(rel)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, "", 0, "missing"
		}
		return nil, "", 0, "unreadable"
	}
	if !info.Mode().IsRegular() {
		return nil, "", 0, "unreadable"
	}
	if info.Size() > maxBytes {
		return nil, "", info.Size(), "truncated"
	}
	f, err := root.Open(rel)
	if err != nil {
		return nil, "", 0, "unreadable"
	}
	defer f.Close()
	raw, err := io.ReadAll(io.LimitReader(f, maxBytes+1))
	if err != nil {
		return nil, "", 0, "unreadable"
	}
	if int64(len(raw)) > maxBytes {
		return nil, "", int64(len(raw)), "truncated"
	}
	sum := sha256.Sum256(raw)
	return raw, hex.EncodeToString(sum[:]), int64(len(raw)), "observed"
}

type parsedGovernanceJournal struct {
	ChangeID         string
	BaseCommit       string
	TargetBase       string
	AcceptedCommit   string
	PlanTitle        string
	PlanIntent       string
	PlanState        string
	IntentIDs        []string
	UnresolvedClaims map[string]struct {
		Statement string
		Falsifier string
		Status    string
	}
}

func readTrackedDecapodArtifacts(
	repoRoot string,
	worktreeFiles map[string]snapshot.WorkspaceFileDigest,
	ev *snapshot.DecapodAdapterEvidence,
	addCarrier func(string),
	addTypedErr func(code, source, msg string, recoverable bool),
	addUncertainty func(snapshot.EvidenceUncertaintyItem),
) parsedGovernanceJournal {
	parsed := parsedGovernanceJournal{
		UnresolvedClaims: map[string]struct {
			Statement string
			Falsifier string
			Status    string
		}{},
	}

	root, err := os.OpenRoot(repoRoot)
	if err != nil {
		addTypedErr("REPO_ROOT_UNOPENABLE", "filesystem", "Unable to open repository root confined filesystem handle.", true)
		return parsed
	}
	defer root.Close()

	govRel := ".decapod/governance.json"
	govRaw, govDigest, govSize, govStatus := readConfinedRegularFile(root, govRel, maxGovernanceArtifactBytes)
	ev.Source.ArtifactCoverage = append(ev.Source.ArtifactCoverage, snapshot.ArtifactCoverageStatus{
		Path:      govRel,
		Kind:      "governance_journal",
		Status:    govStatus,
		SHA256:    govDigest,
		SizeBytes: govSize,
	})
	if govStatus == "observed" {
		var doc map[string]any
		if err := json.Unmarshal(govRaw, &doc); err != nil {
			ev.Source.ArtifactCoverage[len(ev.Source.ArtifactCoverage)-1].Status = "invalid"
			ev.Source.ArtifactCoverage[len(ev.Source.ArtifactCoverage)-1].Detail = "malformed JSON"
			addTypedErr("GOVERNANCE_JSON_INVALID", govRel, "Tracked .decapod/governance.json is malformed JSON.", true)
			addUncertainty(snapshot.EvidenceUncertaintyItem{
				Code:                    "GOVERNANCE_JSON_INVALID",
				Severity:                "warning",
				Domain:                  "governance_journal",
				Message:                 "Tracked .decapod/governance.json could not be parsed.",
				MissingOrPartialSources: []string{govRel},
			})
		} else {
			addCarrier("governance_json")
			extractGovernanceJournal(doc, ev, &parsed)
		}
	} else if govStatus != "missing" {
		addTypedErr("GOVERNANCE_JSON_UNREADABLE", govRel, "Tracked .decapod/governance.json could not be read safely.", true)
	}

	cfgRel := ".decapod/config.toml"
	cfgRaw, cfgDigest, cfgSize, cfgStatus := readConfinedRegularFile(root, cfgRel, maxGovernanceArtifactBytes)
	ev.Source.ArtifactCoverage = append(ev.Source.ArtifactCoverage, snapshot.ArtifactCoverageStatus{
		Path:      cfgRel,
		Kind:      "project_config",
		Status:    cfgStatus,
		SHA256:    cfgDigest,
		SizeBytes: cfgSize,
	})
	if cfgStatus == "observed" {
		addCarrier("config_toml")
		extractConfigValidationPlans(string(cfgRaw), ev)
	}

	if specDir, err := root.OpenRoot(filepath.Join(".decapod", "managed", "specs")); err == nil {
		defer specDir.Close()
		if dirFile, err := specDir.Open("."); err == nil {
			entries, _ := dirFile.Readdir(-1)
			dirFile.Close()
			sort.Slice(entries, func(i, j int) bool { return entries[i].Name() < entries[j].Name() })
			foundSpec := false
			for _, ent := range entries {
				name := ent.Name()
				if ent.IsDir() || !strings.HasSuffix(name, ".md") {
					continue
				}
				foundSpec = true
				rel := ".decapod/managed/specs/" + name
				raw, digest, size, st := readConfinedRegularFile(root, rel, maxGovernanceArtifactBytes)
				ev.Source.ArtifactCoverage = append(ev.Source.ArtifactCoverage, snapshot.ArtifactCoverageStatus{
					Path:      rel,
					Kind:      "living_spec",
					Status:    st,
					SHA256:    digest,
					SizeBytes: size,
				})
				if st != "observed" {
					continue
				}
				wtEntry, dirty := worktreeFiles[rel]
				specRec := snapshot.LivingSpecRecord{
					Name:                    name,
					Path:                    rel,
					SHA256:                  digest,
					SizeBytes:               size,
					HasGeneratedAttestation: bytes.Contains(raw, []byte("<!-- decapod:codebase-attestation:")) || bytes.Contains(raw, []byte("<!-- decapod:declared-capabilities:")),
					ModifiedInWorktree:      dirty,
					WorktreeState:           wtEntry.State,
				}
				ev.Inputs.LivingSpecs = append(ev.Inputs.LivingSpecs, specRec)
				ev.Inputs.CodeContractRefs = append(ev.Inputs.CodeContractRefs, snapshot.CodeContractReference{
					ID:           "spec:" + name,
					RefKind:      "spec",
					PathOrSymbol: rel,
					Basis:        "recorded_assertion",
					Source:       rel,
				})
			}
			if foundSpec {
				addCarrier("living_specs")
			}
		}
	} else {
		ev.Source.ArtifactCoverage = append(ev.Source.ArtifactCoverage, snapshot.ArtifactCoverageStatus{
			Path:   ".decapod/managed/specs",
			Kind:   "living_spec_dir",
			Status: "missing",
		})
	}

	return parsed
}

func extractGovernanceJournal(doc map[string]any, ev *snapshot.DecapodAdapterEvidence, parsed *parsedGovernanceJournal) {

	if baseObj, ok := doc["baseline"].(map[string]any); ok {
		parsed.AcceptedCommit = firstString(baseObj, "accepted_commit", "base_commit")
		if unres, ok := baseObj["unresolved"].(map[string]any); ok {
			keys := sortedMapKeys(unres)
			for _, k := range keys {
				if cm, ok := unres[k].(map[string]any); ok {
					stmt := firstString(cm, "statement")
					fals := firstString(cm, "falsifier")
					st := firstString(cm, "status")
					if stmt != "" {
						parsed.UnresolvedClaims[k] = struct {
							Statement string
							Falsifier string
							Status    string
						}{Statement: stmt, Falsifier: fals, Status: st}
					}
				}
			}
		}
	}

	if chObj, ok := doc["change"].(map[string]any); ok {
		parsed.ChangeID = firstString(chObj, "id")
		parsed.BaseCommit = firstString(chObj, "base_commit")
		parsed.TargetBase = firstString(chObj, "target_base")
		if parsed.ChangeID != "" || parsed.BaseCommit != "" {
			ev.Inputs.RecordedChanges = append(ev.Inputs.RecordedChanges, snapshot.RecordedChangeRecord{
				ID:         "change:" + parsed.ChangeID,
				ChangeID:   parsed.ChangeID,
				BaseCommit: parsed.BaseCommit,
				TargetBase: parsed.TargetBase,
				Summary:    "Active PR change boundary targeting " + parsed.TargetBase,
				Source:     ".decapod/governance.json",
			})
		}
	}

	if intentsObj, ok := doc["intents"].(map[string]any); ok {
		for _, id := range sortedMapKeys(intentsObj) {
			im, ok := intentsObj[id].(map[string]any)
			if !ok {
				continue
			}
			parsed.IntentIDs = appendUnique(parsed.IntentIDs, id)
			srcRef := ".decapod/governance.json"
			if orig, ok := im["instruction_origin"].(map[string]any); ok {
				if sr := firstString(orig, "source_ref"); sr != "" {
					srcRef = sr
				}
			}
			ev.Inputs.HumanIntents = append(ev.Inputs.HumanIntents, snapshot.HumanIntentRecord{
				ID:                 id,
				RawIntent:          firstString(im, "raw_intent"),
				RefinedIntent:      firstString(im, "refined_intent"),
				Status:             firstString(im, "status"),
				Boundaries:         stringSliceFromAny(im["boundaries"]),
				Constraints:        stringSliceFromAny(im["constraints"]),
				AcceptanceCriteria: stringSliceFromAny(im["acceptance_criteria"]),
				ProofRequirements:  stringSliceFromAny(im["proof_requirements"]),
				SourceRef:          srcRef,
				Authority:          "authored_input",
			})
		}
	}

	sections, _ := doc["sections"].(map[string]any)
	if sections == nil {
		sections = map[string]any{}
	}

	if planObj, ok := sections["plan"].(map[string]any); ok {
		parsed.PlanTitle = firstString(planObj, "title")
		parsed.PlanIntent = firstString(planObj, "intent")
		parsed.PlanState = firstString(planObj, "state")
		todoIDs := stringSliceFromAny(planObj["todo_ids"])
		proofHooks := stringSliceFromAny(planObj["proof_hooks"])
		dest := ""
		if trajObj, ok := sections["trajectory"].(map[string]any); ok {
			dest = firstString(trajObj, "destination")
		}
		ev.Inputs.PRPlans = append(ev.Inputs.PRPlans, snapshot.PRPlanRecord{
			ChangeID:    parsed.ChangeID,
			Title:       parsed.PlanTitle,
			State:       parsed.PlanState,
			TargetBase:  parsed.TargetBase,
			BaseCommit:  parsed.BaseCommit,
			Destination: dest,
			TodoIDs:     todoIDs,
			ProofHooks:  proofHooks,
			UpdatedAt:   normalizeTimestamp(firstString(planObj, "updated_at")),
		})
		for _, hook := range proofHooks {
			ev.Inputs.ValidationPlans = append(ev.Inputs.ValidationPlans, snapshot.ValidationPlanRecord{
				ID:          "hook:" + hook,
				CommandName: hook,
				Description: "Declared governance plan proof hook",
				Required:    true,
				Source:      ".decapod/governance.json#sections.plan.proof_hooks",
			})
		}
		if len(ev.Inputs.HumanIntents) == 0 && parsed.PlanIntent != "" {
			ev.Inputs.HumanIntents = append(ev.Inputs.HumanIntents, snapshot.HumanIntentRecord{
				ID:            "intent:plan",
				RefinedIntent: parsed.PlanIntent,
				Status:        parsed.PlanState,
				SourceRef:     ".decapod/governance.json#sections.plan",
				RecordTime:    normalizeTimestamp(firstString(planObj, "updated_at")),
				Authority:     "authored_input",
			})
		}
	}

	if claimsSection, ok := sections["claims"].(map[string]any); ok {
		for _, cid := range sortedMapKeys(claimsSection) {
			cm, ok := claimsSection[cid].(map[string]any)
			if !ok {
				continue
			}
			stmt := firstString(cm, "statement")
			fals := firstString(cm, "falsifier")
			st := firstString(cm, "status")
			parsed.UnresolvedClaims[cid] = struct {
				Statement string
				Falsifier string
				Status    string
			}{Statement: stmt, Falsifier: fals, Status: st}
			ev.Inputs.VerificationReceipts = append(ev.Inputs.VerificationReceipts, snapshot.VerificationReceiptRecord{
				ID:              "gov-claim:" + cid,
				Kind:            "claim",
				SubjectRef:      cid,
				AssuranceClass:  "governance_claim",
				RecordedStatus:  st,
				ObservedHeadSHA: ev.Source.HeadCommit,
				Applicability:   "claim_only",
				CanonicalBound:  false,
				Summary:         truncate(stmt, 220),
				Source:          ".decapod/governance.json#sections.claims",
			})
		}
	}

	if trajObj, ok := sections["trajectory"].(map[string]any); ok {
		runID := firstString(trajObj, "run_id")
		taskID := firstString(trajObj, "task_id")
		intentID := firstString(trajObj, "intent_id")
		for _, f := range stringSliceFromAny(trajObj["inspected_files"]) {
			ev.Inputs.ContextConsultations = append(ev.Inputs.ContextConsultations, snapshot.ContextConsultationRecord{
				ID:          "inspected:" + f,
				Kind:        "trajectory_inspection",
				Scope:       runID,
				Title:       f,
				Summary:     "Inspected repository file recorded in trajectory",
				Provenance:  ".decapod/governance.json#sections.trajectory",
				SourceTable: "governance.json",
			})
			ev.Inputs.CodeContractRefs = append(ev.Inputs.CodeContractRefs, snapshot.CodeContractReference{
				ID:                 "traj-inspected:" + f,
				RefKind:            "file",
				PathOrSymbol:       f,
				LinkedObjectiveIDs: nonEmptySlice(taskID),
				LinkedIntentIDs:    nonEmptySlice(intentID),
				Basis:              "recorded_assertion",
				Source:             ".decapod/governance.json#sections.trajectory.inspected_files",
			})
		}
		modFiles := stringSliceFromAny(trajObj["modified_files"])
		if len(modFiles) > 0 {
			ev.Inputs.RecordedChanges = append(ev.Inputs.RecordedChanges, snapshot.RecordedChangeRecord{
				ID:            "trajectory:" + runID,
				ChangeID:      parsed.ChangeID,
				BaseCommit:    parsed.BaseCommit,
				TargetBase:    parsed.TargetBase,
				Summary:       fmt.Sprintf("Trajectory recorded %d modified file(s)", len(modFiles)),
				ModifiedFiles: modFiles,
				Source:        ".decapod/governance.json#sections.trajectory",
			})
			for _, f := range modFiles {
				ev.Inputs.CodeContractRefs = append(ev.Inputs.CodeContractRefs, snapshot.CodeContractReference{
					ID:                 "traj-modified:" + f,
					RefKind:            "file",
					PathOrSymbol:       f,
					LinkedObjectiveIDs: nonEmptySlice(taskID),
					LinkedIntentIDs:    nonEmptySlice(intentID),
					Basis:              "recorded_assertion",
					Source:             ".decapod/governance.json#sections.trajectory.modified_files",
				})
			}
		}
		if checks, ok := trajObj["checks"].([]any); ok {
			for idx, raw := range checks {
				switch c := raw.(type) {
				case map[string]any:
					name := firstString(c, "name", "command", "id")
					st := firstString(c, "status", "result")
					if name != "" {
						ev.Inputs.ValidationPlans = append(ev.Inputs.ValidationPlans, snapshot.ValidationPlanRecord{
							ID:          fmt.Sprintf("traj-check:%d:%s", idx, name),
							CommandName: name,
							Status:      st,
							Required:    true,
							Source:      ".decapod/governance.json#sections.trajectory.checks",
						})
					}
				case string:
					if strings.TrimSpace(c) != "" {
						name, st, _ := strings.Cut(c, "=")
						ev.Inputs.ValidationPlans = append(ev.Inputs.ValidationPlans, snapshot.ValidationPlanRecord{
							ID:          fmt.Sprintf("traj-check:%d:%s", idx, strings.TrimSpace(name)),
							CommandName: strings.TrimSpace(name),
							Status:      strings.TrimSpace(st),
							Required:    true,
							Source:      ".decapod/governance.json#sections.trajectory.checks",
						})
					}
				}
			}
		}
	}

	var valObj map[string]any
	if v, ok := sections["validation"].(map[string]any); ok {
		valObj = v
	} else if v, ok := doc["validation"].(map[string]any); ok {
		valObj = v
	}
	if valObj != nil {
		candSHA := firstString(valObj, "candidate_sha", "commit_sha", "head_sha")
		treeSHA := firstString(valObj, "tree_sha")
		baseSHA := firstString(valObj, "base_sha", "accepted_base_sha")
		status := firstString(valObj, "status", "verdict", "result")
		receiptID := firstString(valObj, "receipt_id", "validation_id", "id")
		ts := normalizeTimestamp(firstString(valObj, "validated_at", "recorded_at", "updated_at", "ts"))
		if receiptID != "" || status != "" || candSHA != "" {
			if receiptID == "" {
				receiptID = "governance_validation"
			}
			app, bound := classifyReceiptApplicability(status, candSHA, treeSHA, ev.Source.HeadCommit, ev.Source.HeadTree, ev.Workspace.Dirty, false)
			ev.Inputs.VerificationReceipts = append(ev.Inputs.VerificationReceipts, snapshot.VerificationReceiptRecord{
				ID:              receiptID,
				Kind:            "governance_validation",
				SubjectRef:      parsed.ChangeID,
				AssuranceClass:  "decapod_validate",
				RecordedStatus:  truncate(status, 64),
				CandidateSHA:    candSHA,
				TreeSHA:         treeSHA,
				BaseSHA:         baseSHA,
				ObservedHeadSHA: ev.Source.HeadCommit,
				Applicability:   app,
				CanonicalBound:  bound,
				Summary:         fmt.Sprintf("Governance validation receipt (%s)", status),
				RecordTime:      ts,
				Source:          ".decapod/governance.json#validation",
			})
		}
	}

	var pubObj map[string]any
	if p, ok := sections["publication"].(map[string]any); ok {
		pubObj = p
	} else if p, ok := doc["publication"].(map[string]any); ok {
		pubObj = p
	}
	if pubObj != nil {
		st := firstString(pubObj, "status", "outcome", "state")
		cand := firstString(pubObj, "candidate_sha", "commit_sha")
		target := firstString(pubObj, "target_ref", "target_branch", "target_base")
		prURL := firstString(pubObj, "pr_url", "url")
		ts := normalizeTimestamp(firstString(pubObj, "recorded_at", "published_at", "updated_at"))
		if st != "" || prURL != "" || cand != "" {
			ev.Inputs.PublicationOutcomes = append(ev.Inputs.PublicationOutcomes, snapshot.PublicationOutcomeRecord{
				ID:                      "gov-publication:" + parsed.ChangeID,
				Status:                  st,
				CandidateSHA:            cand,
				TargetRef:               target,
				PRURL:                   prURL,
				RecordedAt:              ts,
				Source:                  ".decapod/governance.json#publication",
				ApplicableToCurrentHead: cand != "" && ev.Source.HeadCommit != "" && strings.EqualFold(cand, ev.Source.HeadCommit) && !ev.Workspace.Dirty,
			})
		}
	}
}

func extractConfigValidationPlans(tomlText string, ev *snapshot.DecapodAdapterEvidence) {
	var profileID string
	var currentCmd *snapshot.ValidationPlanRecord
	section := ""
	flush := func() {
		if currentCmd != nil && currentCmd.CommandName != "" {
			if currentCmd.ID == "" {
				currentCmd.ID = "config-proof:" + currentCmd.CommandName
			}
			currentCmd.ProfileID = profileID
			ev.Inputs.ValidationPlans = append(ev.Inputs.ValidationPlans, *currentCmd)
		}
		currentCmd = nil
	}

	for _, rawLine := range strings.Split(tomlText, "\n") {
		line := strings.TrimSpace(rawLine)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		if strings.HasPrefix(line, "[[") && strings.HasSuffix(line, "]]") {
			flush()
			section = strings.TrimSpace(line[2 : len(line)-2])
			if section == "proof.commands" {
				currentCmd = &snapshot.ValidationPlanRecord{Source: ".decapod/config.toml"}
			}
			continue
		}
		if strings.HasPrefix(line, "[") && strings.HasSuffix(line, "]") {
			flush()
			section = strings.TrimSpace(line[1 : len(line)-1])
			continue
		}
		k, v, ok := strings.Cut(line, "=")
		if !ok {
			continue
		}
		key := strings.TrimSpace(k)
		val := strings.TrimSpace(v)
		switch section {
		case "proof.required_profile":
			if key == "id" {
				profileID = unquoteTOMLString(val)
			}
		case "proof.commands":
			if currentCmd == nil {
				continue
			}
			switch key {
			case "name":
				currentCmd.CommandName = unquoteTOMLString(val)
			case "description":
				currentCmd.Description = unquoteTOMLString(val)
			case "required":
				currentCmd.Required = strings.EqualFold(val, "true")
			}
		}
	}
	flush()
	if profileID != "" {
		for i := range ev.Inputs.ValidationPlans {
			if ev.Inputs.ValidationPlans[i].Source == ".decapod/config.toml" && ev.Inputs.ValidationPlans[i].ProfileID == "" {
				ev.Inputs.ValidationPlans[i].ProfileID = profileID
			}
		}
	}
}

func unquoteTOMLString(s string) string {
	s = strings.TrimSpace(s)
	if len(s) >= 2 && ((s[0] == '"' && s[len(s)-1] == '"') || (s[0] == '\'' && s[len(s)-1] == '\'')) {
		if unq, err := strconv.Unquote(s); err == nil {
			return unq
		}
		return s[1 : len(s)-1]
	}
	return s
}

func resolvePinnedBaseline(
	ctx context.Context,
	repoRoot string,
	gitPaths localgit.Paths,
	gitAvailable bool,
	headCommit string,
	gov parsedGovernanceJournal,
) *snapshot.PinnedBaselineRef {

	baseCommit := gov.BaseCommit
	if baseCommit == "" {
		baseCommit = gov.AcceptedCommit
	}
	if baseCommit != "" {
		ref := &snapshot.PinnedBaselineRef{
			Ref:         gov.TargetBase,
			CommitSHA:   strings.ToLower(baseCommit),
			Source:      "governance_json",
			MatchesHead: headCommit != "" && strings.EqualFold(baseCommit, headCommit),
		}
		if gitAvailable {
			if treeOut, err := runReadOnlyGit(ctx, repoRoot, gitPaths, "rev-parse", "--verify", baseCommit+"^{tree}"); err == nil {
				ref.TreeSHA = strings.ToLower(strings.TrimSpace(string(treeOut)))
			}
		}
		return ref
	}
	if !gitAvailable {
		return &snapshot.PinnedBaselineRef{Source: "unavailable"}
	}

	candidates := []struct {
		ref    string
		source string
	}{
		{"refs/remotes/origin/main", "git_remote_head"},
		{"refs/remotes/origin/master", "git_remote_head"},
		{"refs/heads/main", "git_local_branch"},
		{"refs/heads/master", "git_local_branch"},
	}
	for _, cand := range candidates {
		out, err := runReadOnlyGit(ctx, repoRoot, gitPaths, "rev-parse", "--verify", cand.ref+"^{commit}")
		if err != nil {
			continue
		}
		sha := strings.ToLower(strings.TrimSpace(string(out)))
		if sha == "" {
			continue
		}
		shortRef := strings.TrimPrefix(strings.TrimPrefix(cand.ref, "refs/remotes/"), "refs/heads/")
		ref := &snapshot.PinnedBaselineRef{
			Ref:         shortRef,
			CommitSHA:   sha,
			Source:      cand.source,
			MatchesHead: headCommit != "" && strings.EqualFold(sha, headCommit),
		}
		if treeOut, err := runReadOnlyGit(ctx, repoRoot, gitPaths, "rev-parse", "--verify", sha+"^{tree}"); err == nil {
			ref.TreeSHA = strings.ToLower(strings.TrimSpace(string(treeOut)))
		}
		return ref
	}
	return &snapshot.PinnedBaselineRef{Source: "unavailable"}
}

func (r *Reader) populateSQLiteAdapterInputs(
	ctx context.Context,
	obs *sqliteObservation,
	dbFile os.FileInfo,
	limit int,
	now time.Time,
	headCommit string,
	ev *snapshot.DecapodAdapterEvidence,
	addTypedErr func(code, source, msg string, recoverable bool),
	addUncertainty func(snapshot.EvidenceUncertaintyItem),
) (mutated bool, storageWatermark string) {
	tx := obs.tx

	presentTables := map[string]bool{}
	rows, err := tx.QueryContext(ctx, `SELECT name FROM sqlite_master WHERE type = 'table'`)
	if err != nil {
		ev.Source.SchemaCompatibility = "unavailable"
		ev.Source.SourceQuality = "degraded"
		ev.Source.Freshness = "degraded"
		addTypedErr("SQLITE_SCHEMA_QUERY_ERROR", "sqlite", "Unable to enumerate sqlite_master tables.", true)
		return false, ""
	}
	for rows.Next() {
		var name string
		if rows.Scan(&name) == nil {
			presentTables[name] = true
		}
	}
	rows.Close()

	knownCount := 0
	var missingTables []string
	covIndex := map[string]int{}
	for _, tbl := range canonicalAdapterTables {
		if presentTables[tbl] {
			knownCount++
			covIndex[tbl] = len(ev.Source.TableCoverage)
			ev.Source.TableCoverage = append(ev.Source.TableCoverage, snapshot.TableCoverageStatus{
				Table:  tbl,
				Status: "observed",
			})
		} else {
			missingTables = append(missingTables, tbl)
			covIndex[tbl] = len(ev.Source.TableCoverage)
			ev.Source.TableCoverage = append(ev.Source.TableCoverage, snapshot.TableCoverageStatus{
				Table:  tbl,
				Status: "missing",
			})
		}
	}

	if knownCount == 0 {
		ev.Source.SchemaCompatibility = "unsupported"
		ev.Source.SourceQuality = "schema_unsupported"
		ev.Source.Freshness = "disconnected"
		ev.Source.LocalState = snapshot.LocalSourceStoreUnsupported
		addTypedErr("SQLITE_SCHEMA_UNSUPPORTED", "sqlite", "SQLite store contains zero supported Decapod tables.", false)
		addUncertainty(snapshot.EvidenceUncertaintyItem{
			Code:                    "SQLITE_SCHEMA_UNSUPPORTED",
			Severity:                "blocker",
			Domain:                  "sqlite",
			Message:                 "SQLite database has no supported Decapod tables; refusing to emit empty authoritative state.",
			MissingOrPartialSources: []string{"sqlite:decapod.db"},
		})
		wm, chg, _ := obs.finish(ctx, r, dbFile)
		return chg, wm
	}

	if len(missingTables) == 0 {
		ev.Source.SchemaCompatibility = "compatible"
	} else {
		ev.Source.SchemaCompatibility = "partial_legacy"
		if ev.Source.SourceQuality == "complete" {
			ev.Source.SourceQuality = "partial"
		}
		addUncertainty(snapshot.EvidenceUncertaintyItem{
			Code:                    "MISSING_SQLITE_TABLES",
			Severity:                "info",
			Domain:                  "sqlite",
			Message:                 fmt.Sprintf("%d optional or newer Decapod SQLite table(s) absent from this store.", len(missingTables)),
			MissingOrPartialSources: missingTables,
		})
	}

	markTable := func(tbl string, rowCount int, truncated bool, qErr error) {
		idx, ok := covIndex[tbl]
		if !ok {
			return
		}
		ev.Source.TableCoverage[idx].RowCount = rowCount
		ev.Source.TableCoverage[idx].Truncated = truncated
		if qErr != nil {
			ev.Source.TableCoverage[idx].Status = "query_error"
			ev.Source.TableCoverage[idx].Detail = "table query failed under read-only inspection"
			ev.Source.Freshness = "degraded"
			ev.Source.SourceQuality = "degraded"
			addTypedErr("SQLITE_TABLE_QUERY_ERROR", "sqlite:"+tbl, fmt.Sprintf("Query failed on table %s.", tbl), true)
			addUncertainty(snapshot.EvidenceUncertaintyItem{
				Code:                    "SQLITE_TABLE_QUERY_ERROR",
				Severity:                "warning",
				Domain:                  "sqlite",
				Message:                 fmt.Sprintf("Unable to read table %s; surviving tables remain projected.", tbl),
				MissingOrPartialSources: []string{"sqlite:" + tbl},
			})
		} else if truncated {
			ev.Source.TableCoverage[idx].Status = "truncated"
			if ev.Source.SourceQuality == "complete" {
				ev.Source.SourceQuality = "partial"
			}
		}
	}

	if presentTables["repository_scope"] {
		cols, err := tableColumns(ctx, tx, "repository_scope")
		if err != nil {
			markTable("repository_scope", 0, false, err)
		} else {
			q := fmt.Sprintf(`SELECT %s, %s, %s, %s FROM repository_scope LIMIT 1`,
				colOrDefault(cols, "repository_key", "''"),
				colOrDefault(cols, "organization_id", "''"),
				colOrDefault(cols, "owner_name", "''"),
				colOrDefault(cols, "repository_name", "''"),
			)
			var rKey, orgID, owner, rName string
			err := tx.QueryRowContext(ctx, q).Scan(&rKey, &orgID, &owner, &rName)
			switch {
			case err == nil:
				markTable("repository_scope", 1, false, nil)
				if strings.TrimSpace(rKey) != "" {
					ev.Source.RepositoryKey = strings.TrimSpace(rKey)
				}
				if strings.TrimSpace(rName) != "" {
					ev.Source.Repository = strings.TrimSpace(rName)
				}
				if strings.TrimSpace(orgID) != "" {
					ev.Source.TenantScope = strings.TrimSpace(orgID)
				} else if strings.TrimSpace(owner) != "" {
					ev.Source.TenantScope = strings.TrimSpace(owner)
				}
			case errors.Is(err, sql.ErrNoRows):
				markTable("repository_scope", 0, false, nil)
			default:
				markTable("repository_scope", 0, false, err)
			}
		}
	}

	headTreeSHA := localgit.ReadCommitTree(r.RepoRoot, headCommit)
	govInfo, _ := readLocalGovernanceContext(r.RepoRoot)
	obsCtx := buildProofObservationContext(headCommit, headTreeSHA, ev.Source.Repository, now, govInfo, nil, nil, nil)
	verMap, verErr := readTaskVerificationMap(ctx, tx, presentTables, obsCtx)
	if verErr != nil && presentTables["task_verification"] {
		markTable("task_verification", 0, false, verErr)
	}
	if presentTables["tasks"] {
		tasks, _, taskErr := readTasks(ctx, tx, presentTables, verMap)
		truncated := errors.Is(taskErr, errTaskSampleBounded)
		realErr := taskErr
		if truncated {
			realErr = nil
		}
		if len(tasks) > limit {
			tasks = tasks[:limit]
			truncated = true
		}
		markTable("tasks", len(tasks), truncated, realErr)
		for _, t := range tasks {
			ev.Inputs.Objectives = append(ev.Inputs.Objectives, snapshot.ObjectiveRecord{
				ID:                         t.ID,
				Kind:                       "task",
				Title:                      t.Title,
				Status:                     t.Status,
				Priority:                   t.Priority,
				IntentAnchor:               t.IntentAnchor,
				Owner:                      t.Owner,
				AssignedTo:                 t.AssignedTo,
				Component:                  t.Component,
				DependsOn:                  t.DependsOn,
				Blocks:                     t.Blocks,
				RecordedVerificationStatus: t.RecordedVerificationStatus,
				VerificationState:          t.VerificationState,
				CASRevision:                int64(t.Revision),
				UpdatedAt:                  t.UpdatedAt,
				SourceTable:                "tasks",
			})
			if t.Component != "" {
				ev.Inputs.CodeContractRefs = append(ev.Inputs.CodeContractRefs, snapshot.CodeContractReference{
					ID:                 "task-comp:" + t.ID + ":" + t.Component,
					RefKind:            "component",
					PathOrSymbol:       t.Component,
					LinkedObjectiveIDs: []string{t.ID},
					LinkedIntentIDs:    nonEmptySlice(t.IntentAnchor),
					Basis:              "recorded_assertion",
					Source:             "sqlite:tasks",
				})
			}
		}
	}

	var rawEvents []snapshot.Event
	if presentTables["events"] {
		evProj, err := readEvents(ctx, tx, presentTables)
		if err != nil {
			markTable("events", 0, false, err)
		} else {
			ev.Source.LatestEventSeq = evProj.latestSeq
			rawEvents = evProj.events
			truncated := evProj.coverage != nil && evProj.coverage.OlderRowsUnchecked
			markTable("events", len(evProj.events), truncated, nil)
			if evProj.coverage != nil && evProj.coverage.HasUnresolvedHistory() {
				addUncertainty(snapshot.EvidenceUncertaintyItem{
					Code:     "EVENT_STREAM_GAPS_OR_CONFLICTS",
					Severity: "warning",
					Domain:   "events",
					Message:  fmt.Sprintf("Event stream audit reported %d gap(s), %d duplicate ID(s), %d unusable row(s).", evProj.coverage.GapCount, evProj.coverage.DuplicateIDs, evProj.coverage.UnusableRows),
				})
			}
			for _, e := range evProj.events {
				ek := strings.ToLower(e.Kind)
				switch {
				case strings.Contains(ek, "context") || strings.Contains(ek, "capsule") || strings.Contains(ek, "consult"):
					ev.Inputs.ContextConsultations = append(ev.Inputs.ContextConsultations, snapshot.ContextConsultationRecord{
						ID:          "event:" + e.EventID,
						Kind:        "event_consultation",
						Scope:       e.Stream,
						Title:       e.Kind,
						Summary:     e.Summary,
						Provenance:  e.Actor,
						RecordedAt:  e.TS,
						SourceTable: "events",
					})
				case strings.Contains(ek, "publish") || strings.HasPrefix(ek, "pr.") || strings.Contains(ek, "release") || strings.Contains(ek, "delivery"):
					if e.Stream == "workspace_lifecycle" && strings.Contains(ek, "authoring.release") {
						break
					}
					cand := firstString(e.Payload, "candidate_sha", "commit_sha", "head_sha")
					target := firstString(e.Payload, "target_ref", "base_branch", "branch")
					prURL := firstString(e.Payload, "pr_url", "url")
					st := firstString(e.Payload, "status", "outcome")
					if st == "" {
						st = e.Kind
					}
					ev.Inputs.PublicationOutcomes = append(ev.Inputs.PublicationOutcomes, snapshot.PublicationOutcomeRecord{
						ID:                      "event:" + e.EventID,
						Status:                  st,
						CandidateSHA:            cand,
						TargetRef:               target,
						PRURL:                   prURL,
						RecordedAt:              e.TS,
						Source:                  "sqlite:events",
						ApplicableToCurrentHead: cand != "" && headCommit != "" && strings.EqualFold(cand, headCommit) && !ev.Workspace.Dirty,
					})
				case strings.Contains(ek, "checkpoint") || strings.Contains(ek, "commit") || strings.Contains(ek, "workspace.ensure"):
					ev.Inputs.RecordedChanges = append(ev.Inputs.RecordedChanges, snapshot.RecordedChangeRecord{
						ID:         "event:" + e.EventID,
						Summary:    e.Summary,
						RecordedAt: e.TS,
						Source:     "sqlite:events",
					})
				}
			}
		}
	}

	if presentTables["authoring_bindings"] || presentTables["sessions"] {
		workspaces, err := readWorkspaces(ctx, tx, presentTables, rawEvents, now)
		if err != nil {
			if presentTables["authoring_bindings"] {
				markTable("authoring_bindings", 0, false, err)
			}
		} else {
			bindingCount, sessionCount := 0, 0
			for _, w := range workspaces {
				switch w.RecordKind {
				case "authoring_binding":
					bindingCount++
				case "session":
					sessionCount++
				}
				wtID := w.WorktreeID
				if wtID == "" && w.RecordKind == "authoring_binding" {
					wtID = w.ID
				}
				ev.Inputs.Custody = append(ev.Inputs.Custody, snapshot.CustodyLeaseRecord{
					RecordID:            w.ID,
					RecordKind:          w.RecordKind,
					WorktreeID:          wtID,
					TaskID:              w.TaskID,
					AgentID:             w.Owner,
					Branch:              w.Branch,
					CustodyState:        w.CustodyState,
					LeaseGeneration:     w.LeaseGeneration,
					TaskLeaseGeneration: w.TaskLeaseGeneration,
					TaskLeaseLifecycle:  w.TaskLeaseLifecycle,
					LeaseExpiresAt:      w.LeaseExpiresAt,
					Retired:             w.Status == "retired" || w.CustodyState == "retired" || w.CustodyState == "released",
					ReleaseEventID:      w.ReleaseEventID,
					UpdatedAt:           w.UpdatedAt,
				})
			}
			if presentTables["authoring_bindings"] {
				markTable("authoring_bindings", bindingCount, false, nil)
			}
			if presentTables["sessions"] {
				markTable("sessions", sessionCount, false, nil)
			}
		}
	}

	readSQLiteAdapterReceipts(ctx, tx, presentTables, headCommit, ev.Source.HeadTree, ev.Workspace.Dirty, limit, ev, markTable)

	readSQLiteKnowledgeAndConsultations(ctx, tx, presentTables, limit, ev, markTable)

	wm, chg, finishErr := obs.finish(ctx, r, dbFile)
	if finishErr != nil {
		addTypedErr("SQLITE_FINISH_ERROR", "sqlite", "Unable to verify SQLite transaction end state.", true)
		return true, ""
	}
	if chg {
		ev.Source.Freshness = "stale"
		ev.Source.SourceQuality = "torn_or_mutated"
		addUncertainty(snapshot.EvidenceUncertaintyItem{
			Code:     "SQLITE_CONCURRENT_WRITE_DETECTED",
			Severity: "warning",
			Domain:   "sqlite",
			Message:  "SQLite storage changed concurrently during read-only snapshot; refresh to observe latest committed state.",
		})
	}
	return chg, wm
}

func readSQLiteAdapterReceipts(
	ctx context.Context,
	tx *sql.Tx,
	tables map[string]bool,
	headCommit, headTree string,
	worktreeDirty bool,
	limit int,
	ev *snapshot.DecapodAdapterEvidence,
	markTable func(string, int, bool, error),
) {
	healthByClaim := map[string]string{}
	if tables["health_cache"] {
		count := 0
		err := scanSQLiteRows(ctx, tx, `SELECT claim_id, computed_state FROM health_cache LIMIT ?`, func(rows *sql.Rows) error {
			var cid, state string
			if err := rows.Scan(&cid, &state); err != nil {
				return err
			}
			count++
			healthByClaim[cid] = state
			return nil
		}, limit)
		markTable("health_cache", count, count >= limit, err)
	}

	if tables["task_verification"] {
		cols, err := tableColumns(ctx, tx, "task_verification")
		if err != nil {
			markTable("task_verification", 0, false, err)
		} else {
			tsCol := colOrDefault(cols, "last_verified_at", colOrDefault(cols, "updated_at", "''"))
			notesCol := colOrDefault(cols, "last_verified_notes", "''")
			candCol := firstCandidateCol(cols)
			treeCol := "''"
			if cols["tree_sha"] {
				treeCol = "COALESCE(tree_sha, '')"
			}
			artCol := "'[]'"
			if cols["verification_artifacts"] {
				artCol = "COALESCE(verification_artifacts, '[]')"
			}
			q := fmt.Sprintf(`
				SELECT todo_id, COALESCE(last_verified_status, ''), %s AS ts, %s, %s, %s, %s
				FROM task_verification ORDER BY ts DESC, todo_id LIMIT ?
			`, tsCol, notesCol, candCol, treeCol, artCol)
			count := 0
			err = scanSQLiteRows(ctx, tx, q, func(rows *sql.Rows) error {
				var tid, status, ts, notes, candSHA, treeSHA, artifactsJSON string
				if err := rows.Scan(&tid, &status, &ts, &notes, &candSHA, &treeSHA, &artifactsJSON); err != nil {
					return err
				}
				count++
				baseSHA := ""

				if candSHA == "" || treeSHA == "" {
					var artList []map[string]any
					if json.Unmarshal([]byte(artifactsJSON), &artList) == nil {
						for _, item := range artList {
							if candSHA == "" {
								candSHA = firstString(item, "candidate_sha", "commit_sha", "head_sha")
							}
							if treeSHA == "" {
								treeSHA = firstString(item, "tree_sha")
							}
							if baseSHA == "" {
								baseSHA = firstString(item, "base_sha", "accepted_base_sha")
							}
						}
					}
				}
				app, bound := classifyReceiptApplicability(status, candSHA, treeSHA, headCommit, headTree, worktreeDirty, false)
				summary := strings.TrimSpace(notes)
				if summary == "" {
					summary = "Task verification receipt for " + tid
				}
				ev.Inputs.VerificationReceipts = append(ev.Inputs.VerificationReceipts, snapshot.VerificationReceiptRecord{
					ID:              "verify:" + tid,
					Kind:            "task_verification",
					SubjectRef:      tid,
					AssuranceClass:  "task_verification",
					RecordedStatus:  truncate(strings.TrimSpace(status), 64),
					CandidateSHA:    strings.TrimSpace(candSHA),
					TreeSHA:         strings.TrimSpace(treeSHA),
					BaseSHA:         strings.TrimSpace(baseSHA),
					ObservedHeadSHA: headCommit,
					Applicability:   app,
					CanonicalBound:  bound,
					Summary:         truncate(summary, 220),
					RecordTime:      normalizeTimestamp(ts),
					Source:          "sqlite:task_verification",
				})
				return nil
			}, limit)
			markTable("task_verification", count, count >= limit, err)
		}
	}

	if tables["proof_events"] {
		cols, err := tableColumns(ctx, tx, "proof_events")
		if err != nil {
			markTable("proof_events", 0, false, err)
		} else {
			candCol := firstCandidateCol(cols)
			treeCol := "''"
			if cols["tree_sha"] {
				treeCol = "COALESCE(tree_sha, '')"
			}
			q := fmt.Sprintf(`
				SELECT event_id, claim_id, COALESCE(ts, ''), COALESCE(surface, ''), COALESCE(result, ''), %s, %s
				FROM proof_events ORDER BY ts DESC LIMIT ?
			`, candCol, treeCol)
			count := 0
			err = scanSQLiteRows(ctx, tx, q, func(rows *sql.Rows) error {
				var id, claimID, ts, surface, result, candSHA, treeSHA string
				if err := rows.Scan(&id, &claimID, &ts, &surface, &result, &candSHA, &treeSHA); err != nil {
					return err
				}
				count++
				app, bound := classifyReceiptApplicability(result, candSHA, treeSHA, headCommit, headTree, worktreeDirty, false)
				ev.Inputs.VerificationReceipts = append(ev.Inputs.VerificationReceipts, snapshot.VerificationReceiptRecord{
					ID:              id,
					Kind:            "proof_event",
					SubjectRef:      claimID,
					AssuranceClass:  surface,
					RecordedStatus:  truncate(strings.TrimSpace(result), 64),
					CandidateSHA:    strings.TrimSpace(candSHA),
					TreeSHA:         strings.TrimSpace(treeSHA),
					ObservedHeadSHA: headCommit,
					Applicability:   app,
					CanonicalBound:  bound,
					Summary:         fmt.Sprintf("%s (%s)", surface, result),
					RecordTime:      normalizeTimestamp(ts),
					Source:          "sqlite:proof_events",
				})
				return nil
			}, limit)
			markTable("proof_events", count, count >= limit, err)
		}
	}

	if tables["claims"] {
		cols, err := tableColumns(ctx, tx, "claims")
		if err != nil {
			markTable("claims", 0, false, err)
		} else {
			statusCol := colOrDefault(cols, "status", "''")
			q := fmt.Sprintf(`
				SELECT id, COALESCE(subject,''), COALESCE(kind,''), COALESCE(provenance,''), COALESCE(created_at,''), %s
				FROM claims ORDER BY created_at DESC LIMIT ?
			`, statusCol)
			count := 0
			err = scanSQLiteRows(ctx, tx, q, func(rows *sql.Rows) error {
				var id, subject, kind, provenance, ts, st string
				if err := rows.Scan(&id, &subject, &kind, &provenance, &ts, &st); err != nil {
					return err
				}
				count++
				hc := healthByClaim[id]
				recorded := strings.TrimSpace(st)
				app := "claim_only"
				if strings.TrimSpace(hc) != "" {
					if recorded == "" {
						recorded = strings.TrimSpace(hc)
					}
					app = "health_cache_only"
				}

				ev.Inputs.VerificationReceipts = append(ev.Inputs.VerificationReceipts, snapshot.VerificationReceiptRecord{
					ID:              "claim:" + id,
					Kind:            "claim",
					SubjectRef:      provenance,
					AssuranceClass:  kind,
					RecordedStatus:  truncate(recorded, 64),
					ObservedHeadSHA: headCommit,
					Applicability:   app,
					CanonicalBound:  false,
					Summary:         truncate(subject, 220),
					RecordTime:      normalizeTimestamp(ts),
					Source:          "sqlite:claims",
				})
				return nil
			}, limit)
			markTable("claims", count, count >= limit, err)
		}
	}

	if tables["approvals"] {
		count := 0
		err := scanSQLiteRows(ctx, tx, `
			SELECT approval_id, COALESCE(action_fingerprint,''), COALESCE(actor,''), COALESCE(ts,''), COALESCE(scope,'')
			FROM approvals ORDER BY ts DESC LIMIT ?
		`, func(rows *sql.Rows) error {
			var id, fp, actor, ts, scope string
			if err := rows.Scan(&id, &fp, &actor, &ts, &scope); err != nil {
				return err
			}
			count++
			ev.Inputs.VerificationReceipts = append(ev.Inputs.VerificationReceipts, snapshot.VerificationReceiptRecord{
				ID:              "approval:" + id,
				Kind:            "approval",
				SubjectRef:      scope,
				AssuranceClass:  "human_approval",
				RecordedStatus:  "approved",
				ObservedHeadSHA: headCommit,
				Applicability:   "approval_only",
				CanonicalBound:  false,
				Summary:         fmt.Sprintf("Approved by %s (%s)", actor, truncate(fp, 48)),
				RecordTime:      normalizeTimestamp(ts),
				Source:          "sqlite:approvals",
			})
			return nil
		}, limit)
		markTable("approvals", count, count >= limit, err)
	}
}

func readSQLiteKnowledgeAndConsultations(
	ctx context.Context,
	tx *sql.Tx,
	tables map[string]bool,
	limit int,
	ev *snapshot.DecapodAdapterEvidence,
	markTable func(string, int, bool, error),
) {
	if tables["obligations"] {
		cols, err := tableColumns(ctx, tx, "obligations")
		if err != nil {
			markTable("obligations", 0, false, err)
		} else {
			reqCol := "''"
			if cols["required_proofs"] {
				reqCol = "COALESCE(required_proofs, '')"
			}
			q := fmt.Sprintf(`
				SELECT id, COALESCE(title,''), COALESCE(status,'open'), COALESCE(intent_ref,''), %s, COALESCE(updated_at, created_at, '')
				FROM obligations ORDER BY updated_at DESC LIMIT ?
			`, reqCol)
			count := 0
			err = scanSQLiteRows(ctx, tx, q, func(rows *sql.Rows) error {
				var id, title, status, intentRef, reqRaw, ts string
				if err := rows.Scan(&id, &title, &status, &intentRef, &reqRaw, &ts); err != nil {
					return err
				}
				count++
				ev.Inputs.Objectives = append(ev.Inputs.Objectives, snapshot.ObjectiveRecord{
					ID:             "obl:" + id,
					Kind:           "obligation",
					Title:          title,
					Status:         status,
					IntentAnchor:   intentRef,
					RequiredProofs: observedRequiredProofs(reqRaw),
					UpdatedAt:      normalizeTimestamp(ts),
					SourceTable:    "obligations",
				})
				return nil
			}, limit)
			markTable("obligations", count, count >= limit, err)
		}
	}

	if tables["decisions"] {
		count := 0
		err := scanSQLiteRows(ctx, tx, `
			SELECT id, COALESCE(title,''), COALESCE(status,'recorded'), COALESCE(rationale,''), COALESCE(updated_at, created_at, '')
			FROM decisions ORDER BY created_at DESC LIMIT ?
		`, func(rows *sql.Rows) error {
			var id, title, status, rationale, ts string
			if err := rows.Scan(&id, &title, &status, &rationale, &ts); err != nil {
				return err
			}
			count++
			ev.Inputs.Objectives = append(ev.Inputs.Objectives, snapshot.ObjectiveRecord{
				ID:          "dec:" + id,
				Kind:        "decision",
				Title:       title,
				Status:      status,
				UpdatedAt:   normalizeTimestamp(ts),
				SourceTable: "decisions",
			})
			return nil
		}, limit)
		markTable("decisions", count, count >= limit, err)
	}

	if tables["knowledge"] {
		count := 0
		err := scanSQLiteRows(ctx, tx, `
			SELECT id, COALESCE(title,''), COALESCE(content,''), COALESCE(provenance,''), COALESCE(updated_at, created_at, '')
			FROM knowledge ORDER BY created_at DESC LIMIT ?
		`, func(rows *sql.Rows) error {
			var id, title, content, prov, ts string
			if err := rows.Scan(&id, &title, &content, &prov, &ts); err != nil {
				return err
			}
			count++
			ev.Inputs.ContextConsultations = append(ev.Inputs.ContextConsultations, snapshot.ContextConsultationRecord{
				ID:          "knowledge:" + id,
				Kind:        "knowledge",
				Title:       title,
				Summary:     truncate(content, 400),
				Provenance:  prov,
				RecordedAt:  normalizeTimestamp(ts),
				SourceTable: "knowledge",
			})
			return nil
		}, limit)
		markTable("knowledge", count, count >= limit, err)
	}

	if tables["summaries"] {
		count := 0
		err := scanSQLiteRows(ctx, tx, `
			SELECT summary_hash, COALESCE(scope,'repo'), COALESCE(summary_text,''), COALESCE(ts,'')
			FROM summaries ORDER BY ts DESC LIMIT ?
		`, func(rows *sql.Rows) error {
			var hash, scope, text, ts string
			if err := rows.Scan(&hash, &scope, &text, &ts); err != nil {
				return err
			}
			count++
			ev.Inputs.ContextConsultations = append(ev.Inputs.ContextConsultations, snapshot.ContextConsultationRecord{
				ID:          "summary:" + truncate(hash, 16),
				Kind:        "summary",
				Scope:       scope,
				Title:       "Context summary (" + scope + ")",
				Summary:     truncate(text, 400),
				Provenance:  "summary:" + truncate(hash, 16),
				RecordedAt:  normalizeTimestamp(ts),
				SourceTable: "summaries",
			})
			return nil
		}, limit)
		markTable("summaries", count, count >= limit, err)
	}

	if tables["context_capsules"] {
		cols, err := tableColumns(ctx, tx, "context_capsules")
		if err != nil {
			markTable("context_capsules", 0, false, err)
		} else {
			q := fmt.Sprintf(`SELECT %s, %s, %s, %s, %s FROM context_capsules ORDER BY rowid DESC LIMIT ?`,
				colOrDefault(cols, "id", "''"),
				colOrDefault(cols, "topic", colOrDefault(cols, "title", "''")),
				colOrDefault(cols, "scope", "'repo'"),
				colOrDefault(cols, "summary", colOrDefault(cols, "policy_hash", "''")),
				colOrDefault(cols, "created_at", colOrDefault(cols, "ts", "''")),
			)
			count := 0
			err = scanSQLiteRows(ctx, tx, q, func(rows *sql.Rows) error {
				var id, topic, scope, summary, ts string
				if err := rows.Scan(&id, &topic, &scope, &summary, &ts); err != nil {
					return err
				}
				count++
				ev.Inputs.ContextConsultations = append(ev.Inputs.ContextConsultations, snapshot.ContextConsultationRecord{
					ID:          "capsule-ctx:" + id,
					Kind:        "context_capsule",
					Scope:       scope,
					Title:       topic,
					Summary:     truncate(summary, 400),
					Provenance:  "sqlite:context_capsules",
					RecordedAt:  normalizeTimestamp(ts),
					SourceTable: "context_capsules",
				})
				return nil
			}, limit)
			markTable("context_capsules", count, count >= limit, err)
		}
	}

	if tables["nodes"] {
		count := 0
		err := scanSQLiteRows(ctx, tx, `
			SELECT id, COALESCE(node_type,''), COALESCE(title,''), COALESCE(body,''), COALESCE(status,''), COALESCE(updated_at, created_at, '')
			FROM nodes ORDER BY updated_at DESC LIMIT ?
		`, func(rows *sql.Rows) error {
			var id, ntype, title, body, status, ts string
			if err := rows.Scan(&id, &ntype, &title, &body, &status, &ts); err != nil {
				return err
			}
			count++
			nt := strings.ToLower(strings.TrimSpace(ntype))
			if nt == "intent" || nt == "commitment" {
				ev.Inputs.HumanIntents = append(ev.Inputs.HumanIntents, snapshot.HumanIntentRecord{
					ID:            id,
					RefinedIntent: title,
					RawIntent:     truncate(body, 400),
					Status:        status,
					SourceRef:     "sqlite:nodes",
					RecordTime:    normalizeTimestamp(ts),
					Authority:     "authored_input",
				})
			}
			return nil
		}, limit)
		markTable("nodes", count, count >= limit, err)
	}

	if tables["risk_zones"] {
		cols, err := tableColumns(ctx, tx, "risk_zones")
		if err != nil {
			markTable("risk_zones", 0, false, err)
		} else {
			q := fmt.Sprintf(`SELECT %s, %s, %s FROM risk_zones LIMIT ?`,
				colOrDefault(cols, "zone_id", colOrDefault(cols, "id", "''")),
				colOrDefault(cols, "path_pattern", colOrDefault(cols, "pattern", "''")),
				colOrDefault(cols, "risk_level", colOrDefault(cols, "level", "'medium'")),
			)
			count := 0
			err = scanSQLiteRows(ctx, tx, q, func(rows *sql.Rows) error {
				var id, pat, level string
				if err := rows.Scan(&id, &pat, &level); err != nil {
					return err
				}
				count++
				ev.Inputs.CodeContractRefs = append(ev.Inputs.CodeContractRefs, snapshot.CodeContractReference{
					ID:           "risk-zone:" + id,
					RefKind:      "contract",
					PathOrSymbol: pat,
					Basis:        "recorded_assertion",
					Source:       "sqlite:risk_zones",
				})
				ev.CapsuleInputs.AffectedBehaviorContracts = append(ev.CapsuleInputs.AffectedBehaviorContracts, snapshot.AffectedContractRef{
					ContractID:  "risk-zone:" + id,
					Kind:        "risk_zone",
					PathOrRef:   pat,
					Title:       fmt.Sprintf("Risk zone (%s)", level),
					ImpactBasis: "risk_zone_recorded",
					SourceRef:   "sqlite:risk_zones",
				})
				return nil
			}, limit)
			markTable("risk_zones", count, count >= limit, err)
		}
	}
}

func isFailingVerificationStatus(raw string) bool {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "fail", "failed", "error", "rejected", "blocked":
		return true
	default:
		return false
	}
}

func classifyReceiptApplicability(recordedStatus, candidateSHA, treeSHA, headCommit, headTree string, worktreeDirty, tornRead bool) (applicability string, canonicalBound bool) {
	cand := strings.TrimSpace(candidateSHA)
	tree := strings.TrimSpace(treeSHA)
	if isFailingVerificationStatus(recordedStatus) {
		return "failed", false
	}
	if cand == "" {
		return "unknown_binding", false
	}
	if !isPassingVerificationStatus(recordedStatus) {
		return "unknown_binding", false
	}
	if headCommit == "" {
		return "unknown_binding", false
	}
	if !strings.EqualFold(cand, headCommit) {
		return "historical_stale_head", false
	}
	if tree != "" && headTree != "" && !strings.EqualFold(tree, headTree) {
		return "historical_stale_head", false
	}
	if worktreeDirty || tornRead {
		return "worktree_dirty_invalidated", false
	}
	return "current_verified", true
}

func buildCapsuleEvidenceInputs(
	ev *snapshot.DecapodAdapterEvidence,
	gov parsedGovernanceJournal,
	carriers []string,
	tornRead bool,
	filterTaskID, filterCapsuleID string,
) {
	filterTask := strings.TrimSpace(filterTaskID)
	filterCapsule := strings.TrimSpace(filterCapsuleID)

	prov := snapshot.CapsuleEvidenceProvenance{
		Repository:          ev.Source.Repository,
		RepositoryKey:       ev.Source.RepositoryKey,
		CheckoutID:          ev.Source.CheckoutID,
		WorktreeID:          ev.Source.WorktreeID,
		Branch:              ev.Source.Branch,
		ObservedHeadCommit:  ev.Source.HeadCommit,
		ObservedHeadTree:    ev.Source.HeadTree,
		Watermark:           ev.Source.Watermark,
		ObservedAt:          ev.Source.ObservedAt,
		SourceCarriers:      carriers,
		AtomicAcrossSources: false,
	}
	if ev.Source.PinnedBaseline != nil {
		prov.PinnedBaselineRef = ev.Source.PinnedBaseline.Ref
		prov.PinnedBaselineCommit = ev.Source.PinnedBaseline.CommitSHA
	}
	if ev.Source.RepositoryKey != "" && ev.Source.CheckoutID != "" {
		prov.LocalCloudIdentityBinding = ev.Source.RepositoryKey + "@" + ev.Source.CheckoutID
	}
	ev.CapsuleInputs.Provenance = prov

	intentSet := map[string]bool{}
	for _, hi := range ev.Inputs.HumanIntents {
		intentSet[hi.ID] = true
	}

	seenClaim := map[string]bool{}
	for _, cid := range sortedMapKeys(gov.UnresolvedClaims) {
		c := gov.UnresolvedClaims[cid]
		if seenClaim[cid] {
			continue
		}
		seenClaim[cid] = true
		intentID := ""
		if len(gov.IntentIDs) > 0 {
			intentID = gov.IntentIDs[0]
		}
		ev.CapsuleInputs.IntendedImpact = append(ev.CapsuleInputs.IntendedImpact, snapshot.IntendedImpactClaim{
			ClaimID:                   cid,
			IntentID:                  intentID,
			Statement:                 c.Statement,
			Falsifier:                 c.Falsifier,
			RecordedStatus:            c.Status,
			Authority:                 "assertion",
			SourceRef:                 ".decapod/governance.json",
			IndependentCaptionSources: []string{".decapod/governance.json"},
		})
	}
	for _, r := range ev.Inputs.VerificationReceipts {
		if r.Kind != "claim" || seenClaim[r.ID] {
			continue
		}
		seenClaim[r.ID] = true
		ev.CapsuleInputs.IntendedImpact = append(ev.CapsuleInputs.IntendedImpact, snapshot.IntendedImpactClaim{
			ClaimID:                   r.ID,
			Statement:                 r.Summary,
			Scope:                     r.SubjectRef,
			RecordedStatus:            r.RecordedStatus,
			Authority:                 "assertion",
			SourceRef:                 r.Source,
			IndependentCaptionSources: []string{r.Source},
		})
	}
	for _, hi := range ev.Inputs.HumanIntents {
		stmt := hi.RefinedIntent
		if stmt == "" {
			stmt = hi.RawIntent
		}
		if stmt == "" || seenClaim[hi.ID] {
			continue
		}
		seenClaim[hi.ID] = true
		ev.CapsuleInputs.IntendedImpact = append(ev.CapsuleInputs.IntendedImpact, snapshot.IntendedImpactClaim{
			ClaimID:                   hi.ID,
			IntentID:                  hi.ID,
			Statement:                 stmt,
			RecordedStatus:            hi.Status,
			Authority:                 hi.Authority,
			SourceRef:                 hi.SourceRef,
			IndependentCaptionSources: []string{hi.SourceRef},
		})
	}

	for _, sp := range ev.Inputs.LivingSpecs {
		basis := "declared_spec"
		if sp.ModifiedInWorktree {
			basis = "worktree_modified"
		}
		ev.CapsuleInputs.AffectedBehaviorContracts = append(ev.CapsuleInputs.AffectedBehaviorContracts, snapshot.AffectedContractRef{
			ContractID:         "spec:" + sp.Name,
			Kind:               "living_spec",
			PathOrRef:          sp.Path,
			Title:              sp.Name,
			ImpactBasis:        basis,
			ModifiedInWorktree: sp.ModifiedInWorktree,
			SpecSHA256:         sp.SHA256,
			SourceRef:          sp.Path,
		})
	}

	seenReq := map[string]bool{}
	addReqLink := func(l snapshot.RequirementLink) {
		if seenReq[l.LinkID] {
			return
		}
		seenReq[l.LinkID] = true
		ev.CapsuleInputs.RequirementLinks = append(ev.CapsuleInputs.RequirementLinks, l)
	}
	for _, obj := range ev.Inputs.Objectives {
		if filterTask != "" && obj.ID != filterTask {
			continue
		}
		if obj.IntentAnchor != "" {
			addReqLink(snapshot.RequirementLink{
				LinkID:              "req:" + obj.ID + "->" + obj.IntentAnchor,
				SourceID:            obj.ID,
				TargetRequirementID: obj.IntentAnchor,
				RequirementKind:     "intent",
				Basis:               "explicit_fk",
				Resolved:            intentSet[obj.IntentAnchor],
				SourceRef:           "sqlite:" + obj.SourceTable,
			})
		}
		for _, dep := range obj.DependsOn {
			addReqLink(snapshot.RequirementLink{
				LinkID:              "dep:" + obj.ID + "->" + dep,
				SourceID:            obj.ID,
				TargetRequirementID: dep,
				RequirementKind:     "objective",
				Basis:               "explicit_fk",
				Resolved:            true,
				SourceRef:           "sqlite:task_dependencies",
			})
		}
	}
	for _, plan := range ev.Inputs.PRPlans {
		for _, tid := range plan.TodoIDs {
			if filterTask != "" && tid != filterTask {
				continue
			}
			addReqLink(snapshot.RequirementLink{
				LinkID:              "plan:" + plan.ChangeID + "->" + tid,
				SourceID:            "plan:" + plan.ChangeID,
				TargetRequirementID: tid,
				RequirementKind:     "objective",
				Basis:               "governance_journal",
				Resolved:            true,
				SourceRef:           ".decapod/governance.json#sections.plan",
			})
		}
	}

	seenImpl := map[string]bool{}
	addImplLink := func(l snapshot.ImplementationLink) {
		if seenImpl[l.LinkID] {
			return
		}
		seenImpl[l.LinkID] = true
		ev.CapsuleInputs.ImplementationLinks = append(ev.CapsuleInputs.ImplementationLinks, l)
	}
	for _, f := range ev.Workspace.Files {
		kind := "worktree_file"
		if strings.HasPrefix(f.Path, ".decapod/managed/specs/") {
			kind = "spec_file"
		}
		addImplLink(snapshot.ImplementationLink{
			LinkID:        "impl:wt:" + f.Path,
			SourceID:      ev.Workspace.WorktreeIdentity,
			TargetPath:    f.Path,
			TargetKind:    kind,
			FileSHA256:    f.SHA256,
			WorktreeState: f.State,
			Basis:         "live_worktree_observation",
			SourceRef:     "git:worktree_status",
		})
	}
	for _, ref := range ev.Inputs.CodeContractRefs {
		if filterTask != "" && len(ref.LinkedObjectiveIDs) > 0 && !slices.Contains(ref.LinkedObjectiveIDs, filterTask) {
			continue
		}
		kind := "recorded_file"
		if ref.RefKind == "component" {
			kind = "component"
		} else if ref.RefKind == "spec" {
			kind = "spec_file"
		}
		src := ref.Source
		if len(ref.LinkedObjectiveIDs) > 0 {
			src = ref.LinkedObjectiveIDs[0]
		}
		addImplLink(snapshot.ImplementationLink{
			LinkID:     "impl:ref:" + ref.ID,
			SourceID:   src,
			TargetPath: ref.PathOrSymbol,
			TargetKind: kind,
			Basis:      ref.Basis,
			SourceRef:  ref.Source,
		})
	}

	receiptSubjects := map[string]bool{}
	for _, r := range ev.Inputs.VerificationReceipts {
		if filterTask != "" && r.SubjectRef != "" && r.SubjectRef != filterTask && r.Kind != "governance_validation" {
			continue
		}
		if r.SubjectRef != "" && (r.Kind == "task_verification" || r.Kind == "proof_event" || r.Kind == "governance_validation") {
			receiptSubjects[r.SubjectRef] = true
		}
		j := evaluateProofJudgment(r, ev.Source.HeadCommit, ev.Source.HeadTree, ev.Workspace.Dirty, tornRead)
		ev.CapsuleInputs.ProofJudgments = append(ev.CapsuleInputs.ProofJudgments, j)
	}

	for _, obj := range ev.Inputs.Objectives {
		if obj.Kind != "task" {
			continue
		}
		if filterTask != "" && obj.ID != filterTask {
			continue
		}
		if !receiptSubjects[obj.ID] {
			ev.CapsuleInputs.ProofJudgments = append(ev.CapsuleInputs.ProofJudgments, snapshot.ProofJudgment{
				JudgmentID:                 "judgment:missing:" + obj.ID,
				SubjectRef:                 obj.ID,
				Verdict:                    "missing_proof",
				ObservedHeadSHA:            ev.Source.HeadCommit,
				WorktreeDirty:              ev.Workspace.Dirty,
				HistoricalVsCurrent:        "absent",
				CanCertifyCurrentWorkspace: false,
				Reason:                     "No verification receipt is recorded for this objective.",
				SourceRef:                  "sqlite:" + obj.SourceTable,
			})
		}
	}

	if ev.Workspace.Dirty {
		ev.CapsuleInputs.Uncertainty = append(ev.CapsuleInputs.Uncertainty, snapshot.EvidenceUncertaintyItem{
			Code:     "LIVE_WORKTREE_DIRTY",
			Severity: "info",
			Domain:   "live_workspace",
			Message:  fmt.Sprintf("Live worktree has %d uncommitted entry/entries (staged=%d, unstaged=%d, untracked=%d); commit-level receipts cannot certify uncommitted edits.", ev.Workspace.TotalEntries, ev.Workspace.StagedCount, ev.Workspace.UnstagedCount, ev.Workspace.UntrackedCount),
		})
	}

	if filterCapsule != "" {
		matched := false
		for _, ic := range ev.CapsuleInputs.IntendedImpact {
			if ic.CapsuleID == filterCapsule || ic.IntentID == filterCapsule || ic.ClaimID == filterCapsule {
				matched = true
				break
			}
		}
		if !matched {
			ev.CapsuleInputs.Uncertainty = append(ev.CapsuleInputs.Uncertainty, snapshot.EvidenceUncertaintyItem{
				Code:        "CAPSULE_FILTER_UNMATCHED",
				Severity:    "info",
				Domain:      "capsule_inputs",
				Message:     "Requested capsule_id did not match an explicit recorded intent/claim identifier in this observation.",
				AffectedIDs: []string{filterCapsule},
			})
		}
	}

	sort.Slice(ev.CapsuleInputs.IntendedImpact, func(i, j int) bool {
		return ev.CapsuleInputs.IntendedImpact[i].ClaimID < ev.CapsuleInputs.IntendedImpact[j].ClaimID
	})
	sort.Slice(ev.CapsuleInputs.AffectedBehaviorContracts, func(i, j int) bool {
		return ev.CapsuleInputs.AffectedBehaviorContracts[i].ContractID < ev.CapsuleInputs.AffectedBehaviorContracts[j].ContractID
	})
	sort.Slice(ev.CapsuleInputs.RequirementLinks, func(i, j int) bool {
		return ev.CapsuleInputs.RequirementLinks[i].LinkID < ev.CapsuleInputs.RequirementLinks[j].LinkID
	})
	sort.Slice(ev.CapsuleInputs.ImplementationLinks, func(i, j int) bool {
		return ev.CapsuleInputs.ImplementationLinks[i].LinkID < ev.CapsuleInputs.ImplementationLinks[j].LinkID
	})
	sort.Slice(ev.CapsuleInputs.ProofJudgments, func(i, j int) bool {
		return ev.CapsuleInputs.ProofJudgments[i].JudgmentID < ev.CapsuleInputs.ProofJudgments[j].JudgmentID
	})
}

func evaluateProofJudgment(
	r snapshot.VerificationReceiptRecord,
	headCommit, headTree string,
	worktreeDirty, tornRead bool,
) snapshot.ProofJudgment {
	j := snapshot.ProofJudgment{
		JudgmentID:                 "judgment:" + r.ID,
		SubjectRef:                 r.SubjectRef,
		ReceiptID:                  r.ID,
		RecordedStatus:             r.RecordedStatus,
		CandidateSHA:               r.CandidateSHA,
		TreeSHA:                    r.TreeSHA,
		ObservedHeadSHA:            headCommit,
		WorktreeDirty:              worktreeDirty,
		CanCertifyCurrentWorkspace: false,
		SourceRef:                  r.Source,
	}

	if r.Kind == "claim" || r.Kind == "approval" || r.Applicability == "claim_only" || r.Applicability == "health_cache_only" || r.Applicability == "approval_only" {
		j.Verdict = "unverified_claim_only"
		j.HistoricalVsCurrent = "unbound"
		j.Reason = fmt.Sprintf("Record kind %q (%s) is non-certifying evidence and cannot be upgraded to verified proof.", r.Kind, r.Applicability)
		return j
	}

	if isFailingVerificationStatus(r.RecordedStatus) {
		j.Verdict = "failed"
		if r.CandidateSHA != "" && headCommit != "" && strings.EqualFold(r.CandidateSHA, headCommit) {
			j.HistoricalVsCurrent = "current"
		} else if r.CandidateSHA != "" {
			j.HistoricalVsCurrent = "historical"
		} else {
			j.HistoricalVsCurrent = "unbound"
		}
		j.Reason = fmt.Sprintf("Recorded verification status is failing (%q).", r.RecordedStatus)
		return j
	}

	if r.CandidateSHA == "" {
		j.Verdict = "unknown_binding"
		j.HistoricalVsCurrent = "unbound"
		j.Reason = "Verification receipt omits candidate_sha; Darkmatter never substitutes observed HEAD."
		return j
	}

	if !isPassingVerificationStatus(r.RecordedStatus) {
		j.Verdict = "unverified_claim_only"
		j.HistoricalVsCurrent = "unbound"
		j.Reason = fmt.Sprintf("Recorded status %q is not a passing verification verdict.", r.RecordedStatus)
		return j
	}

	if headCommit == "" {
		j.Verdict = "unknown_binding"
		j.HistoricalVsCurrent = "unbound"
		j.Reason = "Observed checkout HEAD commit is unavailable to compare against receipt candidate_sha."
		return j
	}

	if !strings.EqualFold(r.CandidateSHA, headCommit) {
		j.Verdict = "historical_stale"
		j.HistoricalVsCurrent = "historical"
		j.Reason = fmt.Sprintf("Receipt candidate %s does not match observed HEAD %s.", truncate(r.CandidateSHA, 12), truncate(headCommit, 12))
		return j
	}

	if r.TreeSHA != "" && headTree != "" && !strings.EqualFold(r.TreeSHA, headTree) {
		j.Verdict = "historical_stale"
		j.HistoricalVsCurrent = "historical"
		j.Reason = fmt.Sprintf("Receipt tree %s does not match observed HEAD tree %s.", truncate(r.TreeSHA, 12), truncate(headTree, 12))
		return j
	}

	if tornRead {
		j.Verdict = "invalidated_by_dirty_worktree"
		j.HistoricalVsCurrent = "historical"
		j.Reason = "Repository storage or HEAD mutated concurrently during observation; refresh before certifying."
		return j
	}

	if worktreeDirty {
		j.Verdict = "invalidated_by_dirty_worktree"
		j.HistoricalVsCurrent = "historical"
		j.Reason = "Receipt matches HEAD commit, but uncommitted live worktree changes invalidate certification of the live workspace."
		return j
	}

	j.Verdict = "verified_current"
	j.HistoricalVsCurrent = "current"
	j.CanCertifyCurrentWorkspace = true
	j.Reason = "Candidate-bound passing receipt matches observed clean HEAD commit and tree."
	return j
}

func sortedMapKeys[V any](m map[string]V) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}

func stringSliceFromAny(v any) []string {
	raw, ok := v.([]any)
	if !ok || len(raw) == 0 {
		return nil
	}
	out := make([]string, 0, len(raw))
	for _, item := range raw {
		if s, ok := item.(string); ok && strings.TrimSpace(s) != "" {
			out = append(out, strings.TrimSpace(s))
		}
	}
	return out
}

func nonEmptySlice(s string) []string {
	s = strings.TrimSpace(s)
	if s == "" {
		return nil
	}
	return []string{s}
}

func openReadOnlySQLiteZeroSidecar(dbPath string) (*sql.DB, error) {
	walInfo, walErr := os.Stat(dbPath + "-wal")
	hasActiveWAL := walErr == nil && walInfo.Mode().IsRegular() && walInfo.Size() > 0
	if hasActiveWAL {
		return openReadOnlySQLite(dbPath)
	}
	u := url.URL{
		Scheme: "file",
		Path:   filepath.ToSlash(dbPath),
	}
	q := url.Values{}
	q.Set("mode", "ro")
	q.Set("immutable", "1")
	q.Add("_pragma", "query_only(1)")
	q.Add("_pragma", "busy_timeout(2000)")
	u.RawQuery = q.Encode()
	db, err := sql.Open("sqlite", u.String())
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(1)
	db.SetMaxIdleConns(1)
	return db, nil
}
