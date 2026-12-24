package manifold

import (
	"context"
	"errors"
	"path"
	"sort"
	"strconv"
	"strings"
)

const (
	WorkspaceGitRefsSchemaVersion    = "darkmatter.workspace_git_refs.v1"
	WorkspaceGitCommitsSchemaVersion = "darkmatter.workspace_git_commits.v1"
	WorkspaceGitCommitSchemaVersion  = "darkmatter.workspace_git_commit.v1"
	WorkspaceGitTreeSchemaVersion    = "darkmatter.workspace_git_tree.v1"

	maxGitRefsLimit        = 200
	defaultGitCommitsLimit = 25
	maxGitCommitsLimit     = 100
	maxGitTreeEntries      = 500
	maxGitCommitFiles      = 300
)

var ErrWorkspaceAmbiguousRevision = errors.New("revision abbreviation is ambiguous")

type WorkspaceGitRefItem struct {
	Name      string `json:"name"`
	SHA       string `json:"sha"`
	ShortSHA  string `json:"short_sha"`
	IsDefault bool   `json:"is_default,omitempty"`
}

type WorkspaceGitRefsResponse struct {
	SchemaVersion string                `json:"schema_version"`
	ReadOnly      bool                  `json:"read_only"`
	Repository    string                `json:"repository"`
	DefaultBranch string                `json:"default_branch"`
	HeadSHA       string                `json:"head_sha"`
	HeadShortSHA  string                `json:"head_short_sha"`
	Branches      []WorkspaceGitRefItem `json:"branches"`
	Tags          []WorkspaceGitRefItem `json:"tags"`
	Truncated     bool                  `json:"truncated,omitempty"`
}

type WorkspaceGitCommitSummary struct {
	SHA       string   `json:"sha"`
	ShortSHA  string   `json:"short_sha"`
	TreeSHA   string   `json:"tree_sha"`
	Parents   []string `json:"parents"`
	Author    string   `json:"author"`
	Timestamp string   `json:"timestamp"`
	Subject   string   `json:"subject"`
}

type WorkspaceGitCommitsResponse struct {
	SchemaVersion string                      `json:"schema_version"`
	ReadOnly      bool                        `json:"read_only"`
	Repository    string                      `json:"repository"`
	Ref           string                      `json:"ref"`
	ResolvedSHA   string                      `json:"resolved_sha"`
	Page          int                         `json:"page"`
	PerPage       int                         `json:"per_page"`
	HasMore       bool                        `json:"has_more"`
	NextPage      int                         `json:"next_page,omitempty"`
	Commits       []WorkspaceGitCommitSummary `json:"commits"`
}

type WorkspaceGitCommitFile struct {
	Path         string `json:"path"`
	PreviousPath string `json:"previous_path,omitempty"`
	Status       string `json:"status"`
}

type WorkspaceGitCommitDetailResponse struct {
	SchemaVersion string                   `json:"schema_version"`
	ReadOnly      bool                     `json:"read_only"`
	Repository    string                   `json:"repository"`
	SHA           string                   `json:"sha"`
	ShortSHA      string                   `json:"short_sha"`
	TreeSHA       string                   `json:"tree_sha"`
	Parents       []string                 `json:"parents"`
	Author        string                   `json:"author"`
	Timestamp     string                   `json:"timestamp"`
	Subject       string                   `json:"subject"`
	Body          string                   `json:"body,omitempty"`
	Files         []WorkspaceGitCommitFile `json:"files"`
	FilesTruncated bool                    `json:"files_truncated,omitempty"`
}

type WorkspaceGitTreeEntry struct {
	Name string `json:"name"`
	Path string `json:"path"`
	Type string `json:"type"`
	SHA  string `json:"sha"`
	Size int64  `json:"size"`
}

type WorkspaceGitTreeResponse struct {
	SchemaVersion string                  `json:"schema_version"`
	ReadOnly      bool                    `json:"read_only"`
	Repository    string                  `json:"repository"`
	SHA           string                  `json:"sha"`
	TreeSHA       string                  `json:"tree_sha"`
	Path          string                  `json:"path"`
	Entries       []WorkspaceGitTreeEntry `json:"entries"`
	Partial       bool                    `json:"partial,omitempty"`
	Truncated     bool                    `json:"truncated,omitempty"`
}

func validateStrictGitRefInput(raw string) error {
	s := strings.TrimSpace(raw)
	if s == "" || len(s) > 256 {
		return ErrWorkspaceInvalidRev
	}
	if strings.HasPrefix(s, "-") || strings.ContainsAny(s, " \t\r\n\x00~^:?*[\\") || strings.Contains(s, "..") || strings.Contains(s, "@{") {
		return ErrWorkspaceInvalidRev
	}
	return nil
}

func resolveStrictCommitSHA(ctx context.Context, gr *gitRunner, ref string) (string, error) {
	trimmed := strings.TrimSpace(ref)
	if trimmed == "" {
		_, _, head, err := gr.detectDefaultBranch(ctx)
		if err != nil {
			return "", ErrWorkspaceNotFound
		}
		return head, nil
	}
	if err := validateStrictGitRefInput(trimmed); err != nil {
		return "", err
	}
	// Reject ambiguous short hex prefixes explicitly rather than letting git guess or pick another object.
	if len(trimmed) >= 4 && len(trimmed) < 40 && isHexString(trimmed) {
		matchesOut, err := gr.run(ctx, "rev-parse", "--disambiguate="+trimmed)
		if err == nil {
			lines := nonEmptyLines(string(matchesOut))
			if len(lines) > 1 {
				return "", ErrWorkspaceAmbiguousRevision
			}
			if len(lines) == 0 {
				return "", ErrWorkspaceNotFound
			}
		}
	}
	out, err := gr.run(ctx, "rev-parse", "--verify", "--quiet", trimmed+"^{commit}")
	if err != nil {
		return "", ErrWorkspaceNotFound
	}
	sha := strings.TrimSpace(string(out))
	if !ValidSourceObjectID(sha) {
		return "", ErrWorkspaceNotFound
	}
	return sha, nil
}

func isHexString(s string) bool {
	for i := 0; i < len(s); i++ {
		c := s[i]
		if !((c >= '0' && c <= '9') || (c >= 'a' && c <= 'f') || (c >= 'A' && c <= 'F')) {
			return false
		}
	}
	return len(s) > 0
}

func nonEmptyLines(s string) []string {
	raw := strings.Split(s, "\n")
	out := make([]string, 0, len(raw))
	for _, line := range raw {
		t := strings.TrimSpace(line)
		if t != "" {
			out = append(out, t)
		}
	}
	return out
}

func shortSHASafe(sha string) string {
	if len(sha) >= 8 {
		return sha[:8]
	}
	return sha
}

func ReadWorkspaceGitRefs(ctx context.Context, repoRoot string) (WorkspaceGitRefsResponse, error) {
	ctx, cancel := context.WithTimeout(ctx, gitCmdTimeout)
	defer cancel()
	gr := newGitRunner(repoRoot)
	defaultBranch, _, headSHA, err := gr.detectDefaultBranch(ctx)
	if err != nil {
		return WorkspaceGitRefsResponse{}, err
	}
	resp := WorkspaceGitRefsResponse{
		SchemaVersion: WorkspaceGitRefsSchemaVersion,
		ReadOnly:      true,
		Repository:    gr.detectRepoName(ctx),
		DefaultBranch: defaultBranch,
		HeadSHA:       headSHA,
		HeadShortSHA:  shortSHASafe(headSHA),
		Branches:      []WorkspaceGitRefItem{},
		Tags:          []WorkspaceGitRefItem{},
	}
	if out, err := gr.run(ctx, "for-each-ref", "--sort=-committerdate", "--format=%(refname:short)\t%(objectname)", "refs/heads"); err == nil {
		for _, line := range nonEmptyLines(string(out)) {
			parts := strings.SplitN(line, "\t", 2)
			if len(parts) != 2 || !ValidSourceObjectID(parts[1]) {
				continue
			}
			if len(resp.Branches) >= maxGitRefsLimit {
				resp.Truncated = true
				break
			}
			resp.Branches = append(resp.Branches, WorkspaceGitRefItem{
				Name:      parts[0],
				SHA:       parts[1],
				ShortSHA:  shortSHASafe(parts[1]),
				IsDefault: parts[0] == defaultBranch,
			})
		}
	}
	if out, err := gr.run(ctx, "for-each-ref", "--sort=-creatordate", "--format=%(refname:short)\t%(*objectname)\t%(objectname)", "refs/tags"); err == nil {
		for _, line := range nonEmptyLines(string(out)) {
			parts := strings.SplitN(line, "\t", 3)
			if len(parts) < 3 {
				continue
			}
			sha := strings.TrimSpace(parts[1])
			if sha == "" {
				sha = strings.TrimSpace(parts[2])
			}
			if !ValidSourceObjectID(sha) {
				continue
			}
			if len(resp.Tags) >= maxGitRefsLimit {
				resp.Truncated = true
				break
			}
			resp.Tags = append(resp.Tags, WorkspaceGitRefItem{
				Name:     parts[0],
				SHA:      sha,
				ShortSHA: shortSHASafe(sha),
			})
		}
	}
	return resp, nil
}

func ReadWorkspaceGitCommits(ctx context.Context, repoRoot, ref string, page, perPage int) (WorkspaceGitCommitsResponse, error) {
	if page < 1 {
		page = 1
	}
	if perPage < 1 {
		perPage = defaultGitCommitsLimit
	}
	if perPage > maxGitCommitsLimit {
		perPage = maxGitCommitsLimit
	}
	ctx, cancel := context.WithTimeout(ctx, gitCmdTimeout)
	defer cancel()
	gr := newGitRunner(repoRoot)
	resolvedSHA, err := resolveStrictCommitSHA(ctx, gr, ref)
	if err != nil {
		return WorkspaceGitCommitsResponse{}, err
	}
	refLabel := strings.TrimSpace(ref)
	if refLabel == "" {
		if defBranch, _, _, bErr := gr.detectDefaultBranch(ctx); bErr == nil && defBranch != "" {
			refLabel = defBranch
		} else {
			refLabel = resolvedSHA
		}
	}
	skip := (page - 1) * perPage
	out, err := gr.run(ctx, "log",
		"--skip="+strconv.Itoa(skip),
		"-n", strconv.Itoa(perPage+1),
		"--format=%H%x1f%T%x1f%P%x1f%an%x1f%aI%x1f%s%x1e",
		resolvedSHA,
	)
	if err != nil {
		return WorkspaceGitCommitsResponse{}, err
	}
	records := strings.Split(string(out), "\x1e")
	commits := make([]WorkspaceGitCommitSummary, 0, perPage)
	hasMore := false
	for _, rec := range records {
		rec = strings.TrimSpace(rec)
		if rec == "" {
			continue
		}
		fields := strings.Split(rec, "\x1f")
		if len(fields) < 6 {
			continue
		}
		if len(commits) == perPage {
			hasMore = true
			break
		}
		parents := strings.Fields(fields[2])
		if parents == nil {
			parents = []string{}
		}
		commits = append(commits, WorkspaceGitCommitSummary{
			SHA:       fields[0],
			ShortSHA:  shortSHASafe(fields[0]),
			TreeSHA:   fields[1],
			Parents:   parents,
			Author:    fields[3],
			Timestamp: fields[4],
			Subject:   fields[5],
		})
	}
	resp := WorkspaceGitCommitsResponse{
		SchemaVersion: WorkspaceGitCommitsSchemaVersion,
		ReadOnly:      true,
		Repository:    gr.detectRepoName(ctx),
		Ref:           refLabel,
		ResolvedSHA:   resolvedSHA,
		Page:          page,
		PerPage:       perPage,
		HasMore:       hasMore,
		Commits:       commits,
	}
	if hasMore {
		resp.NextPage = page + 1
	}
	return resp, nil
}

func ReadWorkspaceGitCommit(ctx context.Context, repoRoot, ref string) (WorkspaceGitCommitDetailResponse, error) {
	ctx, cancel := context.WithTimeout(ctx, gitCmdTimeout)
	defer cancel()
	gr := newGitRunner(repoRoot)
	sha, err := resolveStrictCommitSHA(ctx, gr, ref)
	if err != nil {
		return WorkspaceGitCommitDetailResponse{}, err
	}
	out, err := gr.run(ctx, "show", "-s", "--format=%H%x1f%T%x1f%P%x1f%an%x1f%aI%x1f%s%x1f%b", sha)
	if err != nil {
		return WorkspaceGitCommitDetailResponse{}, ErrWorkspaceNotFound
	}
	fields := strings.Split(strings.TrimRight(string(out), "\r\n"), "\x1f")
	if len(fields) < 7 {
		return WorkspaceGitCommitDetailResponse{}, ErrWorkspaceNotFound
	}
	parents := strings.Fields(fields[2])
	if parents == nil {
		parents = []string{}
	}
	files := []WorkspaceGitCommitFile{}
	filesTruncated := false
	diffArgs := []string{"-c", "core.quotePath=false", "diff-tree", "--root", "--no-commit-id", "-r", "-M", "--name-status"}
	if len(parents) > 0 {
		diffArgs = append(diffArgs, parents[0], sha)
	} else {
		diffArgs = append(diffArgs, sha)
	}
	if diffOut, dErr := gr.run(ctx, diffArgs...); dErr == nil {
		for _, line := range nonEmptyLines(string(diffOut)) {
			parts := strings.Split(line, "\t")
			if len(parts) < 2 {
				continue
			}
			if len(files) >= maxGitCommitFiles {
				filesTruncated = true
				break
			}
			statusCode := parts[0]
			if (strings.HasPrefix(statusCode, "R") || strings.HasPrefix(statusCode, "C")) && len(parts) >= 3 {
				files = append(files, WorkspaceGitCommitFile{
					Status:       string(statusCode[0]),
					PreviousPath: parts[1],
					Path:         parts[2],
				})
			} else {
				files = append(files, WorkspaceGitCommitFile{
					Status: statusCode,
					Path:   parts[1],
				})
			}
		}
	}
	return WorkspaceGitCommitDetailResponse{
		SchemaVersion:  WorkspaceGitCommitSchemaVersion,
		ReadOnly:       true,
		Repository:     gr.detectRepoName(ctx),
		SHA:            fields[0],
		ShortSHA:       shortSHASafe(fields[0]),
		TreeSHA:        fields[1],
		Parents:        parents,
		Author:         fields[3],
		Timestamp:      fields[4],
		Subject:        fields[5],
		Body:           strings.TrimSpace(fields[6]),
		Files:          files,
		FilesTruncated: filesTruncated,
	}, nil
}

func ReadWorkspaceGitTree(ctx context.Context, repoRoot, rev, treePath string) (WorkspaceGitTreeResponse, error) {
	cleanPath := strings.Trim(strings.TrimSpace(treePath), "/")
	if cleanPath != "" {
		if err := ValidateWorkspacePath(cleanPath); err != nil {
			return WorkspaceGitTreeResponse{}, err
		}
	}
	ctx, cancel := context.WithTimeout(ctx, gitCmdTimeout)
	defer cancel()
	gr := newGitRunner(repoRoot)
	sha, err := resolveStrictCommitSHA(ctx, gr, rev)
	if err != nil {
		return WorkspaceGitTreeResponse{}, err
	}
	treeSpec := sha + "^{tree}"
	if cleanPath != "" {
		treeSpec = sha + ":" + cleanPath
	}
	treeSHAOut, err := gr.run(ctx, "rev-parse", "--verify", "--quiet", treeSpec)
	if err != nil {
		return WorkspaceGitTreeResponse{}, ErrWorkspaceNotFound
	}
	if cleanPath != "" {
		if typ, tErr := gr.run(ctx, "cat-file", "-t", treeSpec); tErr == nil && strings.TrimSpace(string(typ)) != "tree" {
			return WorkspaceGitTreeResponse{}, ErrWorkspaceUnprocessable
		}
	}
	treeSHA := strings.TrimSpace(string(treeSHAOut))
	out, err := gr.run(ctx, "-c", "core.quotePath=false", "ls-tree", "-l", treeSpec)
	if err != nil {
		return WorkspaceGitTreeResponse{}, ErrWorkspaceNotFound
	}
	entries := []WorkspaceGitTreeEntry{}
	truncated := false
	for _, line := range nonEmptyLines(string(out)) {
		tabIdx := strings.IndexByte(line, '\t')
		if tabIdx < 0 {
			continue
		}
		meta := strings.Fields(line[:tabIdx])
		name := line[tabIdx+1:]
		if len(meta) < 4 || name == "" {
			continue
		}
		if len(entries) >= maxGitTreeEntries {
			truncated = true
			break
		}
		size := int64(0)
		if meta[3] != "-" {
			if parsed, pErr := strconv.ParseInt(meta[3], 10, 64); pErr == nil {
				size = parsed
			}
		}
		fullPath := name
		if cleanPath != "" {
			fullPath = path.Join(cleanPath, name)
		}
		entries = append(entries, WorkspaceGitTreeEntry{
			Name: name,
			Path: fullPath,
			Type: meta[1],
			SHA:  meta[2],
			Size: size,
		})
	}
	sort.Slice(entries, func(i, j int) bool {
		if entries[i].Type != entries[j].Type {
			return entries[i].Type == "tree"
		}
		return entries[i].Name < entries[j].Name
	})
	return WorkspaceGitTreeResponse{
		SchemaVersion: WorkspaceGitTreeSchemaVersion,
		ReadOnly:      true,
		Repository:    gr.detectRepoName(ctx),
		SHA:           sha,
		TreeSHA:       treeSHA,
		Path:          cleanPath,
		Entries:       entries,
		Partial:       truncated,
		Truncated:     truncated,
	}, nil
}
