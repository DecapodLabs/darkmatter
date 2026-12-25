package manifold

import (
	"bufio"
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/DecapodLabs/darkmatter/internal/localgit"
)

const (
	gitCmdTimeout  = 15 * time.Second
	maxBatchObject = 512 * 1024
)

var (
	validSHAPattern      = regexp.MustCompile(`^[a-fA-F0-9]{4,40}$`)
	validComponentIDRe   = regexp.MustCompile(`^[a-zA-Z0-9._/@:-]{1,180}$`)
	prNumberMergePattern = regexp.MustCompile(`(?:Merge pull request #(\d+)|\(#(\d+)\))`)
)

func ValidateRevParam(rev string) bool {
	s := strings.TrimSpace(rev)
	if s == "" || strings.EqualFold(s, "HEAD") {
		return true
	}
	return validSHAPattern.MatchString(s)
}

func ValidateComponentParam(comp string) bool {
	s := strings.TrimSpace(comp)
	if s == "" {
		return true
	}
	if strings.HasPrefix(s, "-") || strings.Contains(s, "..") {
		return false
	}
	return validComponentIDRe.MatchString(s)
}

type gitRunner struct {
	repoRoot string
	paths    localgit.Paths
	scopeErr error
}

func newGitRunner(repoRoot string) *gitRunner {
	abs, err := filepath.Abs(repoRoot)
	if err != nil {
		abs = repoRoot
	}
	paths, scopeErr := localgit.Resolve(abs)
	return &gitRunner{repoRoot: abs, paths: paths, scopeErr: scopeErr}
}

func (g *gitRunner) command(ctx context.Context, args ...string) (*exec.Cmd, error) {
	if g.scopeErr != nil {
		return nil, g.scopeErr
	}
	fullArgs := []string{"--no-pager", "-C", g.repoRoot, "-c", "core.fsmonitor=false", "--git-dir=" + g.paths.GitDir}
	if !g.paths.Bare {
		fullArgs = append(fullArgs, "--work-tree="+g.repoRoot)
	}
	cmd := exec.CommandContext(ctx, "git", append(fullArgs, args...)...)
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
	return cmd, nil
}

func (g *gitRunner) run(ctx context.Context, args ...string) ([]byte, error) {
	return g.runWithInput(ctx, "", args...)
}

func (g *gitRunner) runWithInput(ctx context.Context, input string, args ...string) ([]byte, error) {
	tctx, cancel := context.WithTimeout(ctx, gitCmdTimeout)
	defer cancel()

	cmd, err := g.command(tctx, args...)
	if err != nil {
		return nil, err
	}
	var stdout, stderr bytes.Buffer
	if input != "" {
		cmd.Stdin = strings.NewReader(input)
	}
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		return nil, fmt.Errorf("git %s: %w (%s)", strings.Join(args, " "), err, strings.TrimSpace(stderr.String()))
	}
	return stdout.Bytes(), nil
}

type cachedDefaultBranch struct {
	displayName string
	gitRef      string
	headSHA     string
}

var (
	defaultBranchCacheMu sync.RWMutex
	defaultBranchCache   = map[string]cachedDefaultBranch{}
	defaultBranchSF      SingleflightGroup[cachedDefaultBranch]
)

func resetDefaultBranchCache() {
	defaultBranchCacheMu.Lock()
	defaultBranchCache = map[string]cachedDefaultBranch{}
	defaultBranchCacheMu.Unlock()
}

func (g *gitRunner) defaultBranchRefFingerprint() (string, bool) {
	if g == nil || g.scopeErr != nil || g.paths.CommonDir == "" || g.paths.GitDir == "" {
		return "", false
	}
	h := sha256.New()
	_, _ = h.Write([]byte(g.paths.GitDir + "\x00" + g.paths.CommonDir + "\x00"))
	readSmall := func(path string) {
		raw, err := os.ReadFile(path)
		if err != nil {
			_, _ = h.Write([]byte("missing\x00"))
			return
		}
		if len(raw) > 512 {
			raw = raw[:512]
		}
		_, _ = h.Write(raw)
		_, _ = h.Write([]byte{0})
	}
	readSmall(filepath.Join(g.paths.GitDir, "HEAD"))
	for _, rel := range []string{
		"refs/remotes/origin/HEAD",
		"refs/remotes/origin/main",
		"refs/remotes/origin/master",
		"refs/heads/main",
		"refs/heads/master",
	} {
		readSmall(filepath.Join(g.paths.CommonDir, rel))
	}
	if info, err := os.Stat(filepath.Join(g.paths.CommonDir, "packed-refs")); err == nil && info.Mode().IsRegular() {
		_, _ = fmt.Fprintf(h, "packed:%d:%d\x00", info.Size(), info.ModTime().UnixNano())
	} else {
		_, _ = h.Write([]byte("packed:missing\x00"))
	}
	return hex.EncodeToString(h.Sum(nil)[:20]), true
}

func (g *gitRunner) detectDefaultBranch(ctx context.Context) (displayName string, gitRef string, headSHA string, err error) {
	if fp, ok := g.defaultBranchRefFingerprint(); ok {
		defaultBranchCacheMu.RLock()
		if hit, found := defaultBranchCache[fp]; found {
			defaultBranchCacheMu.RUnlock()
			return hit.displayName, hit.gitRef, hit.headSHA, nil
		}
		defaultBranchCacheMu.RUnlock()

		res, sfErr, _ := defaultBranchSF.Do(fp, func() (cachedDefaultBranch, error) {
			d, r, s, e := g.detectDefaultBranchUncached(ctx)
			if e != nil {
				return cachedDefaultBranch{}, e
			}
			val := cachedDefaultBranch{displayName: d, gitRef: r, headSHA: s}
			defaultBranchCacheMu.Lock()
			if len(defaultBranchCache) >= 64 {
				defaultBranchCache = map[string]cachedDefaultBranch{}
			}
			defaultBranchCache[fp] = val
			defaultBranchCacheMu.Unlock()
			return val, nil
		})
		if sfErr != nil {
			return "", "", "", sfErr
		}
		return res.displayName, res.gitRef, res.headSHA, nil
	}
	return g.detectDefaultBranchUncached(ctx)
}

func (g *gitRunner) detectDefaultBranchUncached(ctx context.Context) (displayName string, gitRef string, headSHA string, err error) {

	if out, e := g.run(ctx, "symbolic-ref", "--short", "refs/remotes/origin/HEAD"); e == nil {
		ref := strings.TrimSpace(string(out))
		if shaOut, e2 := g.run(ctx, "rev-parse", "--verify", ref+"^{commit}"); e2 == nil {
			disp := strings.TrimPrefix(ref, "origin/")
			return disp, ref, strings.TrimSpace(string(shaOut)), nil
		}
	}

	for _, cand := range []struct{ disp, ref string }{
		{"main", "refs/remotes/origin/main"},
		{"master", "refs/remotes/origin/master"},
		{"main", "refs/heads/main"},
		{"master", "refs/heads/master"},
		{"HEAD", "HEAD"},
	} {
		if shaOut, e := g.run(ctx, "rev-parse", "--verify", cand.ref+"^{commit}"); e == nil {
			return cand.disp, cand.ref, strings.TrimSpace(string(shaOut)), nil
		}
	}
	return "", "", "", errors.New("unable to resolve canonical default branch commit")
}

func ResolveCurrentHeadSHA(ctx context.Context, repoRoot string) (string, error) {
	gr := newGitRunner(repoRoot)
	_, _, headSHA, err := gr.detectDefaultBranch(ctx)
	if err != nil {
		return "", err
	}
	return headSHA, nil
}

func (g *gitRunner) detectRepoName(ctx context.Context) string {
	if out, err := g.run(ctx, "config", "--local", "--no-includes", "--get", "remote.origin.url"); err == nil {
		raw := strings.TrimSpace(string(out))
		raw = strings.TrimSuffix(raw, ".git")
		if idx := strings.LastIndex(raw, ":"); idx != -1 && strings.Contains(raw[:idx], "@") {
			return strings.TrimPrefix(raw[idx+1:], "/")
		}
		if parts := strings.Split(raw, "/"); len(parts) >= 2 {
			return parts[len(parts)-2] + "/" + parts[len(parts)-1]
		}
	}
	return filepath.Base(g.repoRoot)
}

func (g *gitRunner) countFirstParent(ctx context.Context, ref string) int {
	out, err := g.run(ctx, "rev-list", "--first-parent", "--count", ref)
	if err != nil {
		return 0
	}
	n, _ := strconv.Atoi(strings.TrimSpace(string(out)))
	return n
}

type rawFileStat struct {
	OldPath    string
	Path       string
	Renamed    bool
	Insertions int
	Deletions  int
}

type rawRevision struct {
	SHA        string
	ParentSHA  string
	Timestamp  string
	Author     string
	Subject    string
	Files      []rawFileStat
	Insertions int
	Deletions  int
}

func (g *gitRunner) readFirstParentHistory(ctx context.Context, startRef string, limit int) ([]rawRevision, error) {
	const sep = "\x1e"
	const fieldSep = "\x1f"
	format := fmt.Sprintf("format:%s%%H%s%%P%s%%cI%s%%an%s%%s", sep, fieldSep, fieldSep, fieldSep, fieldSep)

	out, err := g.run(ctx, "log", "--first-parent", "-n", strconv.Itoa(limit), "--numstat", "-M", "-m", "--first-parent", "--pretty="+format, startRef, "--")
	if err != nil {
		return nil, err
	}

	var revs []rawRevision
	var cur *rawRevision
	scanner := bufio.NewScanner(bytes.NewReader(out))
	scanner.Buffer(make([]byte, 0, 64*1024), 4*1024*1024)

	flush := func() {
		if cur != nil {
			revs = append(revs, *cur)
			cur = nil
		}
	}

	for scanner.Scan() {
		line := scanner.Text()
		if strings.HasPrefix(line, sep) {
			flush()
			parts := strings.SplitN(strings.TrimPrefix(line, sep), fieldSep, 5)
			if len(parts) < 5 {
				continue
			}
			firstParent := ""
			if pfields := strings.Fields(parts[1]); len(pfields) > 0 {
				firstParent = pfields[0]
			}
			cur = &rawRevision{
				SHA:       strings.TrimSpace(parts[0]),
				ParentSHA: firstParent,
				Timestamp: strings.TrimSpace(parts[2]),
				Author:    strings.TrimSpace(parts[3]),
				Subject:   strings.TrimSpace(parts[4]),
			}
			continue
		}
		if cur == nil || strings.TrimSpace(line) == "" {
			continue
		}
		cols := strings.SplitN(line, "\t", 3)
		if len(cols) != 3 {
			continue
		}
		ins, _ := strconv.Atoi(cols[0])
		del, _ := strconv.Atoi(cols[1])
		oldP, newP, renamed := parseRenamePath(cols[2])
		if newP == "" {
			continue
		}
		cur.Files = append(cur.Files, rawFileStat{
			OldPath:    oldP,
			Path:       newP,
			Renamed:    renamed,
			Insertions: ins,
			Deletions:  del,
		})
		cur.Insertions += ins
		cur.Deletions += del
	}
	flush()

	for i, j := 0, len(revs)-1; i < j; i, j = i+1, j-1 {
		revs[i], revs[j] = revs[j], revs[i]
	}
	return revs, nil
}

func parseRenamePath(raw string) (string, string, bool) {
	s := strings.TrimSpace(raw)
	if !strings.Contains(s, "=>") {
		return "", s, false
	}
	if lb := strings.Index(s, "{"); lb != -1 {
		if rb := strings.Index(s[lb:], "}"); rb != -1 {
			rb += lb
			inside := s[lb+1 : rb]
			parts := strings.Split(inside, "=>")
			if len(parts) == 2 {
				oldRepl := strings.TrimSpace(parts[0])
				newRepl := strings.TrimSpace(parts[1])
				oldFull := strings.TrimPrefix(strings.ReplaceAll(s[:lb]+oldRepl+s[rb+1:], "//", "/"), "/")
				newFull := strings.TrimPrefix(strings.ReplaceAll(s[:lb]+newRepl+s[rb+1:], "//", "/"), "/")
				return oldFull, newFull, oldFull != newFull
			}
		}
	}
	parts := strings.Split(s, "=>")
	if len(parts) == 2 {
		oldFull := strings.TrimSpace(parts[0])
		newFull := strings.TrimSpace(parts[1])
		return oldFull, newFull, oldFull != newFull
	}
	return "", s, false
}

func (g *gitRunner) readBoundedPatch(ctx context.Context, sha string, paths []string) string {
	if sha == "" || len(paths) == 0 {
		return ""
	}
	if len(paths) > 12 {
		paths = paths[:12]
	}
	args := []string{"show", "--no-ext-diff", "-M", "-m", "--first-parent", "--unified=0", "--format=", sha, "--"}
	args = append(args, paths...)
	out, err := g.run(ctx, args...)
	if err != nil {
		return ""
	}
	if len(out) > 128*1024 {
		out = out[:128*1024]
	}
	return string(out)
}

type treeEntry struct {
	Path    string
	BlobSHA string
	Size    int64
}

func (g *gitRunner) listTreeAtCommit(ctx context.Context, sha string) ([]treeEntry, error) {
	return g.readCommittedTree(ctx, sha, 0)
}

func (g *gitRunner) readCommittedTree(ctx context.Context, sha string, limit int) ([]treeEntry, error) {
	ctx, cancel := context.WithTimeout(ctx, gitCmdTimeout)
	defer cancel()
	cmd, err := g.command(ctx, "ls-tree", "-r", "-l", "-z", sha)
	if err != nil {
		return nil, err
	}
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return nil, err
	}
	if err := cmd.Start(); err != nil {
		return nil, err
	}
	scanner := bufio.NewScanner(stdout)
	scanner.Split(scanTreeEntry)
	var entries []treeEntry
	for scanner.Scan() {
		line := scanner.Text()
		tab := strings.IndexByte(line, '\t')
		if tab == -1 {
			continue
		}
		meta := strings.Fields(line[:tab])
		if len(meta) < 4 || meta[1] != "blob" {
			continue
		}
		if limit > 0 && len(entries) == limit {
			cancel()
			_ = cmd.Wait()
			return nil, ErrSourceRevisionBudget
		}
		sz, err := strconv.ParseInt(meta[3], 10, 64)
		if err != nil || sz < 0 {
			cancel()
			_ = cmd.Wait()
			return nil, errors.New("invalid committed tree object size")
		}
		entries = append(entries, treeEntry{
			BlobSHA: meta[2],
			Size:    sz,
			Path:    line[tab+1:],
		})
	}
	if err := scanner.Err(); err != nil {
		cancel()
		_ = cmd.Wait()
		return nil, err
	}
	if err := cmd.Wait(); err != nil {
		return nil, err
	}
	return entries, nil
}

func scanTreeEntry(data []byte, atEOF bool) (int, []byte, error) {
	if i := bytes.IndexByte(data, 0); i >= 0 {
		return i + 1, data[:i], nil
	}
	if atEOF && len(data) != 0 {
		return 0, nil, errors.New("incomplete committed tree entry")
	}
	return 0, nil, nil
}

func (g *gitRunner) batchReadObjects(ctx context.Context, specs []string) (map[string][]byte, error) {
	result := make(map[string][]byte, len(specs))
	if len(specs) == 0 {
		return result, nil
	}

	tctx, cancel := context.WithTimeout(ctx, gitCmdTimeout)
	defer cancel()

	cmd, err := g.command(tctx, "cat-file", "--batch")
	if err != nil {
		return nil, err
	}

	var inBuf bytes.Buffer
	for _, s := range specs {
		inBuf.WriteString(s)
		inBuf.WriteByte('\n')
	}
	cmd.Stdin = &inBuf

	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return result, err
	}
	if err := cmd.Start(); err != nil {
		return result, err
	}

	br := bufio.NewReaderSize(stdout, 128*1024)
	for _, spec := range specs {
		hdr, err := br.ReadString('\n')
		if err != nil {
			break
		}
		hdr = strings.TrimRight(hdr, "\r\n")
		if strings.HasSuffix(hdr, " missing") {
			continue
		}
		fields := strings.Fields(hdr)
		if len(fields) < 3 {
			continue
		}
		size, err := strconv.ParseInt(fields[2], 10, 64)
		if err != nil || size < 0 {
			continue
		}
		if size > maxBatchObject {

			if _, err := io.CopyN(io.Discard, br, size+1); err != nil {
				break
			}
			continue
		}
		data := make([]byte, size)
		if _, err := io.ReadFull(br, data); err != nil {
			break
		}

		_, _ = br.ReadByte()
		result[spec] = data
	}

	_ = cmd.Wait()
	return result, nil
}

func parsePRNumber(subject string) int {
	m := prNumberMergePattern.FindStringSubmatch(subject)
	if len(m) >= 3 {
		if m[1] != "" {
			n, _ := strconv.Atoi(m[1])
			return n
		}
		if m[2] != "" {
			n, _ := strconv.Atoi(m[2])
			return n
		}
	}
	return 0
}

func parseGovernanceJSON(raw []byte, commitSHA string) *GovernanceSummary {
	if len(raw) == 0 {
		return nil
	}
	var doc map[string]any
	if err := json.Unmarshal(raw, &doc); err != nil {
		return nil
	}

	gs := &GovernanceSummary{
		SourceCommit: commitSHA,
		ProofStatus:  "unverified",
	}

	boundSet := map[string]bool{}
	assumpSet := map[string]bool{}
	addBound := func(s string) {
		s = strings.TrimSpace(s)
		if s != "" && !boundSet[s] && len(gs.Boundaries) < 12 {
			boundSet[s] = true
			gs.Boundaries = append(gs.Boundaries, truncateStr(s, 180))
		}
	}
	addAssump := func(s string) {
		s = strings.TrimSpace(s)
		if s != "" && !assumpSet[s] && len(gs.Assumptions) < 12 {
			assumpSet[s] = true
			gs.Assumptions = append(gs.Assumptions, truncateStr(s, 180))
		}
	}

	if intentsMap, ok := doc["intents"].(map[string]any); ok {
		keys := make([]string, 0, len(intentsMap))
		for k := range intentsMap {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		for _, k := range keys {
			entry, ok := intentsMap[k].(map[string]any)
			if !ok {
				continue
			}
			if gs.OriginalIntent == "" {
				gs.OriginalIntent = truncateStr(firstNonEmpty(strVal(entry["raw_intent"]), strVal(entry["original_intent"])), 240)
			}
			if gs.DerivedIntent == "" {
				gs.DerivedIntent = truncateStr(firstNonEmpty(strVal(entry["refined_intent"]), strVal(entry["derived_intent"])), 240)
			}
			for _, b := range toStringSlice(entry["boundaries"]) {
				addBound(b)
			}
			for _, a := range toStringSlice(entry["assumptions"]) {
				addAssump(a)
			}
		}
	}

	var passedChecks, failedChecks, totalChecks int
	if sections, ok := doc["sections"].(map[string]any); ok {
		if plan, ok := sections["plan"].(map[string]any); ok {
			if gs.DerivedIntent == "" {
				gs.DerivedIntent = truncateStr(firstNonEmpty(strVal(plan["intent"]), strVal(plan["title"])), 240)
			}
		}
		if traj, ok := sections["trajectory"].(map[string]any); ok {
			if gs.OriginalIntent == "" {
				gs.OriginalIntent = truncateStr(strVal(traj["original_intent"]), 240)
			}
			if gs.DerivedIntent == "" {
				gs.DerivedIntent = truncateStr(strVal(traj["derived_intent"]), 240)
			}
			for _, b := range toStringSlice(traj["active_boundaries"]) {
				addBound(b)
			}
			for _, a := range toStringSlice(traj["unresolved_assumptions"]) {
				addAssump(a)
			}
			if checks, ok := traj["checks"].([]any); ok {
				for _, ch := range checks {
					totalChecks++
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
					}
				}
			}
		}
	}

	var verifiedClaims, failedClaims int
	switch cl := doc["claims"].(type) {
	case map[string]any:
		gs.ClaimsCount = len(cl)
		cids := make([]string, 0, len(cl))
		for cid, v := range cl {
			cids = append(cids, cid)
			if cm, ok := v.(map[string]any); ok {
				st := strings.ToLower(strVal(cm["status"]))
				if st == "verified" || st == "passed" || st == "pass" || st == "proven" {
					verifiedClaims++
				} else if st == "failed" || st == "falsified" || st == "rejected" {
					failedClaims++
				}
			}
		}
		sort.Strings(cids)
		if len(cids) > 16 {
			cids = cids[:16]
		}
		gs.ClaimIDs = cids
	case []any:
		gs.ClaimsCount = len(cl)
		for _, v := range cl {
			if cm, ok := v.(map[string]any); ok {
				if cid := strVal(cm["id"]); cid != "" && len(gs.ClaimIDs) < 16 {
					gs.ClaimIDs = append(gs.ClaimIDs, cid)
				}
				st := strings.ToLower(strVal(cm["status"]))
				if st == "verified" || st == "passed" || st == "pass" || st == "proven" {
					verifiedClaims++
				} else if st == "failed" || st == "falsified" || st == "rejected" {
					failedClaims++
				}
			}
		}
	}

	if totalChecks > 0 {
		gs.RecordedChecks = &RecordedResultCounts{
			Total: totalChecks, Passed: passedChecks, Failed: failedChecks, Other: totalChecks - passedChecks - failedChecks,
		}
	}
	if gs.ClaimsCount > 0 {
		gs.RecordedClaims = &RecordedResultCounts{
			Total: gs.ClaimsCount, Passed: verifiedClaims, Failed: failedClaims, Other: gs.ClaimsCount - verifiedClaims - failedClaims,
		}
	}

	if gs.OriginalIntent == "" && gs.DerivedIntent == "" && gs.RecordedChecks == nil && gs.RecordedClaims == nil && len(gs.Boundaries) == 0 {
		return nil
	}
	return gs
}

func strVal(v any) string {
	s, _ := v.(string)
	return strings.TrimSpace(s)
}

func firstNonEmpty(vals ...string) string {
	for _, v := range vals {
		if strings.TrimSpace(v) != "" {
			return strings.TrimSpace(v)
		}
	}
	return ""
}

func toStringSlice(v any) []string {
	arr, ok := v.([]any)
	if !ok {
		return nil
	}
	out := make([]string, 0, len(arr))
	for _, item := range arr {
		switch x := item.(type) {
		case string:
			if s := strings.TrimSpace(x); s != "" {
				out = append(out, s)
			}
		case map[string]any:
			if s := firstNonEmpty(strVal(x["summary"]), strVal(x["statement"]), strVal(x["text"]), strVal(x["description"])); s != "" {
				out = append(out, s)
			}
		}
	}
	return out
}

func truncateStr(s string, max int) string {
	s = strings.TrimSpace(s)
	if len(s) <= max {
		return s
	}
	return s[:max-1] + "…"
}
