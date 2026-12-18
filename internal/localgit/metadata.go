package localgit

import (
	"bufio"
	"bytes"
	"compress/zlib"
	"crypto/sha1"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

const (
	maxGitConfigBytes  = 64 * 1024
	maxGitPointerBytes = 4 * 1024
	maxGitCommitBytes  = 64 * 1024
	maxPackedRefsBytes = 16 * 1024 * 1024
)

type Paths struct {
	GitDir    string
	CommonDir string
	Bare      bool
}

func Resolve(repoRoot string) (Paths, error) {
	unavailable := errors.New("Git metadata is unavailable in the selected checkout")
	root, err := os.OpenRoot(repoRoot)
	if err != nil {
		return Paths{}, unavailable
	}
	defer root.Close()

	gitDir, common := checkoutGitDirs(root, repoRoot)
	bare := gitDir == nil
	if bare {
		if _, err := root.Lstat(".git"); !os.IsNotExist(err) {
			return Paths{}, unavailable
		}
		gitDir, common = root, root
	} else {
		defer gitDir.Close()
		if common != gitDir {
			defer common.Close()
		}
	}
	if _, err := readGitMetadata(gitDir, "HEAD", maxGitPointerBytes); err != nil {
		return Paths{}, unavailable
	}
	objects, err := common.OpenRoot("objects")
	if err != nil {
		return Paths{}, unavailable
	}
	defer objects.Close()
	for _, name := range []string{"alternates", "http-alternates"} {
		list, err := readGitMetadata(objects, filepath.Join("info", name), maxGitPointerBytes)
		if os.IsNotExist(err) || (err == nil && strings.TrimSpace(string(list)) == "") {
			continue
		}
		return Paths{}, errors.New("Git alternates are unavailable in local checkout observation")
	}
	return Paths{GitDir: gitDir.Name(), CommonDir: common.Name(), Bare: bare}, nil
}

func ReadCheckoutConfig(repoRoot string) []byte {
	root, err := os.OpenRoot(repoRoot)
	if err != nil {
		return nil
	}
	defer root.Close()
	raw, _ := readGitMetadata(root, filepath.Join(".git", "config"), maxGitConfigBytes)
	return raw
}

// ReadGitHubRemoteSlug parses the local GitHub owner/repo slug read-only from git config.
// It performs zero network calls and never returns credentials or remote URLs.
func ReadGitHubRemoteSlug(repoRoot string) string {
	if strings.TrimSpace(repoRoot) == "" {
		return ""
	}
	var raw []byte
	checkout, err := os.OpenRoot(repoRoot)
	if err != nil {
		return ""
	}
	defer checkout.Close()
	gitDir, common := checkoutGitDirs(checkout, repoRoot)
	if gitDir != nil {
		defer gitDir.Close()
		if common != nil && common != gitDir {
			defer common.Close()
		}
		if common != nil {
			raw, _ = readGitMetadata(common, "config", maxGitConfigBytes)
		}
		if len(raw) == 0 {
			raw, _ = readGitMetadata(gitDir, "config", maxGitConfigBytes)
		}
	}
	if len(raw) == 0 {
		raw, _ = readGitMetadata(checkout, filepath.Join(".git", "config"), maxGitConfigBytes)
	}
	if len(raw) == 0 {
		return ""
	}
	var originURL, firstRemoteURL string
	inRemote := false
	isOrigin := false
	scanner := bufio.NewScanner(bytes.NewReader(raw))
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") || strings.HasPrefix(line, ";") {
			continue
		}
		if strings.HasPrefix(line, "[") && strings.HasSuffix(line, "]") {
			sec := strings.TrimSpace(line[1 : len(line)-1])
			low := strings.ToLower(sec)
			if strings.HasPrefix(low, "remote ") {
				inRemote = true
				name := strings.TrimSpace(sec[len("remote "):])
				name = strings.Trim(name, "\"")
				isOrigin = strings.EqualFold(name, "origin")
			} else {
				inRemote = false
				isOrigin = false
			}
			continue
		}
		if !inRemote {
			continue
		}
		eq := strings.IndexByte(line, '=')
		if eq <= 0 {
			continue
		}
		key := strings.ToLower(strings.TrimSpace(line[:eq]))
		if key != "url" {
			continue
		}
		val := strings.TrimSpace(line[eq+1:])
		if val == "" {
			continue
		}
		if isOrigin && originURL == "" {
			originURL = val
		}
		if firstRemoteURL == "" {
			firstRemoteURL = val
		}
	}
	if originURL != "" {
		if slug := ParseGitHubRemoteSlug(originURL); slug != "" {
			return slug
		}
	}
	return ParseGitHubRemoteSlug(firstRemoteURL)
}

// ParseGitHubRemoteSlug extracts a clean owner/repo slug from a GitHub git remote URL.
func ParseGitHubRemoteSlug(rawURL string) string {
	s := strings.TrimSpace(rawURL)
	if s == "" {
		return ""
	}
	var pathPart string
	low := strings.ToLower(s)
	switch {
	case strings.HasPrefix(low, "git@github.com:"):
		pathPart = s[len("git@github.com:"):]
	case strings.HasPrefix(low, "ssh://"):
		rest := s[len("ssh://"):]
		if at := strings.IndexByte(rest, '@'); at >= 0 {
			rest = rest[at+1:]
		}
		slash := strings.IndexByte(rest, '/')
		if slash < 0 {
			return ""
		}
		host := strings.ToLower(strings.Split(rest[:slash], ":")[0])
		if host != "github.com" {
			return ""
		}
		pathPart = rest[slash+1:]
	case strings.HasPrefix(low, "https://") || strings.HasPrefix(low, "http://"):
		idx := strings.Index(s, "://")
		rest := s[idx+3:]
		slash := strings.IndexByte(rest, '/')
		if slash < 0 {
			return ""
		}
		authority := rest[:slash]
		if at := strings.LastIndexByte(authority, '@'); at >= 0 {
			authority = authority[at+1:]
		}
		host := strings.ToLower(strings.Split(authority, ":")[0])
		if host != "github.com" {
			return ""
		}
		pathPart = rest[slash+1:]
	default:
		return ""
	}
	if q := strings.IndexAny(pathPart, "?#"); q >= 0 {
		pathPart = pathPart[:q]
	}
	pathPart = strings.Trim(pathPart, "/")
	pathPart = strings.TrimSuffix(pathPart, ".git")
	parts := strings.Split(pathPart, "/")
	if len(parts) != 2 {
		return ""
	}
	owner, repo := parts[0], parts[1]
	if !isSafeGitHubSlugPart(owner) || !isSafeGitHubSlugPart(repo) {
		return ""
	}
	return owner + "/" + repo
}

func isSafeGitHubSlugPart(s string) bool {
	if s == "" || len(s) > 100 || s == "." || s == ".." || strings.Contains(s, "..") || strings.HasPrefix(s, "-") {
		return false
	}
	for i := 0; i < len(s); i++ {
		c := s[i]
		ok := (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || (c >= '0' && c <= '9') || c == '-' || c == '_' || c == '.'
		if !ok {
			return false
		}
	}
	return true
}

func ReadHead(repoRoot string) (string, string) {
	checkout, err := os.OpenRoot(repoRoot)
	if err != nil {
		return "", ""
	}
	defer checkout.Close()
	gitDir, common := checkoutGitDirs(checkout, repoRoot)
	if gitDir == nil {
		return "", ""
	}
	defer gitDir.Close()
	if common != gitDir {
		defer common.Close()
	}
	head, err := readGitMetadata(gitDir, "HEAD", maxGitPointerBytes)
	if err != nil {
		return "", ""
	}
	headText := strings.TrimSpace(string(head))
	ref, symbolic := strings.CutPrefix(headText, "ref:")
	if !symbolic {
		return "detached", gitObjectID(headText)
	}
	ref = strings.TrimSpace(ref)
	if !strings.HasPrefix(ref, "refs/") || !filepath.IsLocal(ref) || filepath.Clean(ref) != ref {
		return "", ""
	}
	branch := strings.TrimPrefix(ref, "refs/heads/")
	return branch, readGitRefFromDirs(gitDir, common, ref)
}

func ReadRef(repoRoot, ref string) string {
	ref = strings.TrimSpace(ref)
	if !strings.HasPrefix(ref, "refs/") || !filepath.IsLocal(ref) || filepath.Clean(ref) != ref {
		return ""
	}
	checkout, err := os.OpenRoot(repoRoot)
	if err != nil {
		return ""
	}
	defer checkout.Close()
	gitDir, common := checkoutGitDirs(checkout, repoRoot)
	if gitDir == nil {
		return ""
	}
	defer gitDir.Close()
	if common != gitDir {
		defer common.Close()
	}
	return readGitRefFromDirs(gitDir, common, ref)
}

func readGitRefFromDirs(gitDir, common *os.Root, ref string) string {
	raw, err := readGitMetadata(gitDir, ref, maxGitPointerBytes)
	if os.IsNotExist(err) && common != gitDir {
		raw, err = readGitMetadata(common, ref, maxGitPointerBytes)
	}
	if err == nil {
		return gitObjectID(strings.TrimSpace(string(raw)))
	}
	if !os.IsNotExist(err) {
		return ""
	}
	return readPackedGitRef(common, ref)
}

func ReadHeadTree(repoRoot string) string {
	_, head := ReadHead(repoRoot)
	if head == "" {
		return ""
	}
	return ReadCommitTree(repoRoot, head)
}

func ReadCommitTree(repoRoot, commitSHA string) string {
	oid := gitObjectID(strings.TrimSpace(commitSHA))
	if oid == "" {
		return ""
	}
	checkout, err := os.OpenRoot(repoRoot)
	if err != nil {
		return ""
	}
	defer checkout.Close()
	gitDir, common := checkoutGitDirs(checkout, repoRoot)
	if gitDir == nil {
		return ""
	}
	defer gitDir.Close()
	if common != gitDir {
		defer common.Close()
	}
	rel := filepath.Join("objects", oid[:2], oid[2:])
	raw, err := readGitMetadata(common, rel, maxGitCommitBytes)
	if err != nil {
		return ""
	}
	zr, err := zlib.NewReader(bytes.NewReader(raw))
	if err != nil {
		return ""
	}
	defer zr.Close()
	inflated, err := io.ReadAll(io.LimitReader(zr, maxGitCommitBytes+1))
	if err != nil || len(inflated) > maxGitCommitBytes {
		return ""
	}
	nul := bytes.IndexByte(inflated, 0)
	if nul <= 0 || string(inflated[:nul]) != "commit "+strconv.Itoa(len(inflated)-nul-1) {
		return ""
	}

	if len(oid) == sha1.Size*2 {
		sum := sha1.Sum(inflated)
		if hex.EncodeToString(sum[:]) != oid {
			return ""
		}
	} else {
		sum := sha256.Sum256(inflated)
		if hex.EncodeToString(sum[:]) != oid {
			return ""
		}
	}
	first, _, ok := strings.Cut(string(inflated[nul+1:]), "\n")
	tree, found := strings.CutPrefix(first, "tree ")
	if !ok || !found || len(tree) != len(oid) {
		return ""
	}
	return gitObjectID(tree)
}

func checkoutGitDirs(checkout *os.Root, repoRoot string) (work, common *os.Root) {
	if gitDir, err := checkout.OpenRoot(".git"); err == nil {
		return gitDir, gitDir
	}
	gitFile, err := readGitMetadata(checkout, ".git", maxGitPointerBytes)
	if err != nil {
		return nil, nil
	}
	pointer, ok := strings.CutPrefix(strings.TrimSpace(string(gitFile)), "gitdir:")
	if !ok || strings.TrimSpace(pointer) == "" {
		return nil, nil
	}
	target := metadataPath(repoRoot, pointer)
	if rel, err := filepath.Rel(repoRoot, target); err == nil && filepath.IsLocal(rel) && rel != "." {
		gitDir, err := checkout.OpenRoot(rel)
		if err != nil {
			return nil, nil
		}
		return gitDir, gitDir
	}
	return linkedGitDirs(repoRoot, target)
}

func linkedGitDirs(repoRoot, target string) (work, common *os.Root) {

	worktrees := filepath.Dir(target)
	if filepath.Base(worktrees) != "worktrees" {
		return nil, nil
	}
	sharedPath := filepath.Dir(worktrees)
	shared, err := os.OpenRoot(sharedPath)
	if err != nil {
		return nil, nil
	}
	gitDir, err := shared.OpenRoot(filepath.Join("worktrees", filepath.Base(target)))
	if err != nil {
		shared.Close()
		return nil, nil
	}
	backlink, backErr := readGitMetadata(gitDir, "gitdir", maxGitPointerBytes)
	sharedLink, sharedErr := readGitMetadata(gitDir, "commondir", maxGitPointerBytes)
	checkoutFile, checkoutErr := filepath.EvalSymlinks(filepath.Join(repoRoot, ".git"))
	backTarget, targetErr := filepath.EvalSymlinks(metadataPath(target, string(backlink)))
	if backErr != nil || sharedErr != nil || checkoutErr != nil || targetErr != nil ||
		backTarget != checkoutFile || metadataPath(target, string(sharedLink)) != sharedPath {
		gitDir.Close()
		shared.Close()
		return nil, nil
	}
	return gitDir, shared
}

func metadataPath(parent, pointer string) string {
	path := strings.TrimSpace(pointer)
	if filepath.IsAbs(path) {
		return filepath.Clean(path)
	}
	return filepath.Join(parent, path)
}

func openGitMetadata(root *os.Root, name string, limit int64) (*os.File, error) {
	info, err := root.Stat(name)
	if err != nil {
		return nil, err
	}
	if !info.Mode().IsRegular() || info.Size() > limit {
		return nil, errors.New("Git metadata is not a bounded regular file")
	}
	return root.Open(name)
}

func readGitMetadata(root *os.Root, name string, limit int64) ([]byte, error) {
	file, err := openGitMetadata(root, name, limit)
	if err != nil {
		return nil, err
	}
	defer file.Close()
	raw, err := io.ReadAll(io.LimitReader(file, limit+1))
	if err != nil {
		return nil, err
	}
	if int64(len(raw)) > limit {
		return nil, errors.New("Git metadata exceeded the read limit")
	}
	return raw, nil
}

func gitObjectID(raw string) string {
	if len(raw) != 40 && len(raw) != 64 {
		return ""
	}
	if _, err := hex.DecodeString(raw); err != nil {
		return ""
	}
	return strings.ToLower(raw)
}

func readPackedGitRef(gitDir *os.Root, name string) string {
	file, err := openGitMetadata(gitDir, "packed-refs", maxPackedRefsBytes)
	if err != nil {
		return ""
	}
	defer file.Close()
	scanner := bufio.NewScanner(io.LimitReader(file, maxPackedRefsBytes))
	for scanner.Scan() {
		object, ref, ok := strings.Cut(scanner.Text(), " ")
		if ok && ref == name {
			return gitObjectID(object)
		}
	}
	return ""
}
