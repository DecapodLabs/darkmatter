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
