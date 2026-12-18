package lenses

import (
	"bufio"
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"os/exec"
	"path/filepath"
	"slices"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/DecapodLabs/darkmatter/internal/localgit"
	"github.com/DecapodLabs/darkmatter/internal/sdlc"
)

const (
	maxCommittedBlobBytes = 256 * 1024
	maxCommittedTreeFiles = 4096
	gitReadTimeout        = 12 * time.Second
)

type committedTreeEntry struct {
	Path    string
	BlobSHA string
	Size    int64
}

type readOnlyGit struct {
	repoRoot string
	paths    localgit.Paths
	scopeErr error
}

func newReadOnlyGit(repoRoot string) *readOnlyGit {
	if strings.TrimSpace(repoRoot) == "" {
		return &readOnlyGit{scopeErr: errors.New("empty repo root")}
	}
	abs, err := filepath.Abs(repoRoot)
	if err != nil {
		abs = repoRoot
	}
	paths, scopeErr := localgit.Resolve(abs)
	return &readOnlyGit{repoRoot: abs, paths: paths, scopeErr: scopeErr}
}

func (g *readOnlyGit) command(ctx context.Context, args ...string) (*exec.Cmd, error) {
	if g == nil || g.scopeErr != nil {
		if g == nil {
			return nil, errors.New("nil git reader")
		}
		return nil, g.scopeErr
	}
	fullArgs := []string{"--no-pager", "-C", g.repoRoot, "-c", "core.fsmonitor=false", "--git-dir=" + g.paths.GitDir}
	if !g.paths.Bare {
		fullArgs = append(fullArgs, "--work-tree="+g.repoRoot)
	}
	cmd := exec.CommandContext(ctx, "git", append(fullArgs, args...)...)
	env := slices.DeleteFunc(cmd.Environ(), func(entry string) bool {
		k, _, _ := strings.Cut(entry, "=")
		return strings.HasPrefix(k, "GIT_")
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

func (g *readOnlyGit) listTree(ctx context.Context, commitSHA string) ([]committedTreeEntry, error) {
	rev := strings.TrimSpace(commitSHA)
	if rev == "" {
		rev = "HEAD"
	}
	tctx, cancel := context.WithTimeout(ctx, gitReadTimeout)
	defer cancel()
	cmd, err := g.command(tctx, "ls-tree", "-r", "-l", "-z", rev)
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
	sc := bufio.NewScanner(stdout)
	sc.Buffer(make([]byte, 0, 64*1024), 4*1024*1024)
	sc.Split(func(data []byte, atEOF bool) (int, []byte, error) {
		if i := bytes.IndexByte(data, 0); i >= 0 {
			return i + 1, data[:i], nil
		}
		if atEOF && len(data) != 0 {
			return 0, nil, errors.New("incomplete ls-tree record")
		}
		return 0, nil, nil
	})
	entries := make([]committedTreeEntry, 0, 128)
	for sc.Scan() {
		line := sc.Text()
		tab := strings.IndexByte(line, '\t')
		if tab == -1 {
			continue
		}
		meta := strings.Fields(line[:tab])
		if len(meta) < 4 || meta[1] != "blob" {
			continue
		}
		sz, err := strconv.ParseInt(meta[3], 10, 64)
		if err != nil || sz < 0 {
			continue
		}
		entries = append(entries, committedTreeEntry{
			BlobSHA: meta[2],
			Size:    sz,
			Path:    line[tab+1:],
		})
		if len(entries) >= maxCommittedTreeFiles {
			break
		}
	}
	_ = cmd.Wait()
	return entries, sc.Err()
}

func (g *readOnlyGit) readBlobs(ctx context.Context, blobSHAs []string) (map[string][]byte, error) {
	out := make(map[string][]byte, len(blobSHAs))
	if len(blobSHAs) == 0 {
		return out, nil
	}
	tctx, cancel := context.WithTimeout(ctx, gitReadTimeout)
	defer cancel()
	cmd, err := g.command(tctx, "cat-file", "--batch")
	if err != nil {
		return nil, err
	}
	var inBuf bytes.Buffer
	for _, s := range blobSHAs {
		inBuf.WriteString(s)
		inBuf.WriteByte('\n')
	}
	cmd.Stdin = &inBuf
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return nil, err
	}
	if err := cmd.Start(); err != nil {
		return nil, err
	}
	br := bufio.NewReaderSize(stdout, 128*1024)
	for _, spec := range blobSHAs {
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
		sz, err := strconv.ParseInt(fields[2], 10, 64)
		if err != nil || sz < 0 {
			continue
		}
		if sz > maxCommittedBlobBytes {
			if _, err := io.CopyN(io.Discard, br, sz+1); err != nil {
				break
			}
			continue
		}
		buf := make([]byte, sz)
		if _, err := io.ReadFull(br, buf); err != nil {
			break
		}
		_, _ = br.ReadByte()
		out[spec] = buf
	}
	_ = cmd.Wait()
	return out, nil
}

func isIgnoredPath(p string) bool {
	low := strings.ToLower(p)
	return strings.Contains(low, "node_modules/") ||
		strings.HasPrefix(low, "vendor/") || strings.Contains(low, "/vendor/") ||
		strings.HasPrefix(low, "target/") || strings.Contains(low, "/target/") ||
		strings.HasPrefix(low, "dist/") || strings.Contains(low, "/dist/") ||
		strings.HasPrefix(low, ".decapod/data/") || strings.HasPrefix(low, ".decapod/workspaces/")
}

func lineOfOffset(src string, offset int) int {
	if offset <= 0 {
		return 1
	}
	if offset > len(src) {
		offset = len(src)
	}
	return strings.Count(src[:offset], "\n") + 1
}

func sha256Hex(parts ...string) string {
	h := sha256.New()
	for _, p := range parts {
		_, _ = h.Write([]byte(p))
		_, _ = h.Write([]byte{'\n'})
	}
	return hex.EncodeToString(h.Sum(nil))
}

func normalizeAnchor(a sdlc.Anchor, repoID string) sdlc.Anchor {
	if strings.TrimSpace(a.RepoID) == "" {
		a.RepoID = strings.TrimSpace(repoID)
	}
	a.Normalize("")
	return a
}

func intPtr(v int) *int       { return &v }
func uint64Ptr(v uint64) *uint64 { return &v }

func sortedUnique(in []string) []string {
	if len(in) == 0 {
		return []string{}
	}
	seen := make(map[string]struct{}, len(in))
	out := make([]string, 0, len(in))
	for _, s := range in {
		t := strings.TrimSpace(s)
		if t == "" {
			continue
		}
		if _, dup := seen[t]; !dup {
			seen[t] = struct{}{}
			out = append(out, t)
		}
	}
	sort.Strings(out)
	return out
}

func nonEmpty(v, fallback string) string {
	if t := strings.TrimSpace(v); t != "" {
		return t
	}
	return fallback
}

func shortSHA(sha string) string {
	s := strings.TrimSpace(sha)
	if len(s) > 12 {
		return s[:12]
	}
	if s == "" {
		return "unobserved"
	}
	return s
}

func formatDenominator(ver, tot *int) string {
	if ver == nil || tot == nil {
		return "unobserved"
	}
	return fmt.Sprintf("%d/%d", *ver, *tot)
}
