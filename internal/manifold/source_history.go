package manifold

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

const (
	DefaultSourceHistoryLimit = 256
	MaxSourceHistoryLimit     = 1024

	sourceHistoryManifest   = ".decapod/managed/.manifest.json"
	sourceHistoryEntrypoint = "AGENTS.md"
	sourceHistoryBlobLimit  = 64 * 1024
	sourceHistoryBatchSize  = 16
)

var decapodReleasePattern = regexp.MustCompile(`^[0-9]+\.[0-9]+\.[0-9]+(?:[-+][A-Za-z0-9.-]+)?$`)

type SourceHistory struct {
	SchemaVersion string               `json:"schema_version"`
	AcceptedHead  string               `json:"accepted_head"`
	DefaultBranch string               `json:"default_branch"`
	OldestScanned string               `json:"oldest_scanned"`
	Scanned       int                  `json:"scanned"`
	Limit         int                  `json:"limit"`
	Bounded       bool                 `json:"bounded"`
	Shallow       bool                 `json:"shallow"`
	Anchor        *SourceHistoryAnchor `json:"earliest_observed_managed_state"`
}

type SourceHistoryAnchor struct {
	Commit         string `json:"commit"`
	Tree           string `json:"tree"`
	Basis          string `json:"basis"`
	DecapodRelease string `json:"decapod_release"`
	ManifestBlob   string `json:"manifest_blob"`
	EntrypointBlob string `json:"entrypoint_blob"`
}

func ObserveSourceHistory(ctx context.Context, repoRoot string, limit int) (SourceHistory, error) {
	if limit <= 0 || limit > MaxSourceHistoryLimit {
		return SourceHistory{}, errors.New("invalid source history limit")
	}
	ctx, cancel := context.WithTimeout(ctx, gitCmdTimeout)
	defer cancel()
	git := newGitRunner(repoRoot)
	branch, _, head, err := git.detectDefaultBranch(ctx)
	if err != nil {
		return SourceHistory{}, err
	}
	history, err := git.run(ctx, "rev-list", "--first-parent", "-n", strconv.Itoa(limit+1), head, "--")
	if err != nil {
		return SourceHistory{}, err
	}
	commits := strings.Fields(string(history))
	if len(commits) == 0 || commits[0] != head || len(commits) > limit+1 {
		return SourceHistory{}, errors.New("invalid accepted history")
	}
	shallow, err := git.run(ctx, "rev-parse", "--is-shallow-repository")
	if err != nil {
		return SourceHistory{}, err
	}
	report := SourceHistory{
		SchemaVersion: "darkmatter.source_history.v1",
		AcceptedHead:  head,
		DefaultBranch: branch,
		Limit:         limit,
		Bounded:       len(commits) > limit,
		Shallow:       strings.TrimSpace(string(shallow)) == "true",
	}
	if report.Bounded {
		commits = commits[:limit]
	}
	report.OldestScanned = commits[len(commits)-1]
	report.Scanned = len(commits)
	report.Anchor, err = git.earliestManagedState(ctx, commits)
	if err != nil {
		return SourceHistory{}, err
	}
	return report, nil
}

func (g *gitRunner) earliestManagedState(ctx context.Context, commits []string) (*SourceHistoryAnchor, error) {
	specs := make([]string, 0, 2*len(commits))
	for i := len(commits) - 1; i >= 0; i-- {
		specs = append(specs, commits[i]+":"+sourceHistoryManifest, commits[i]+":"+sourceHistoryEntrypoint)
	}
	input := strings.Join(specs, "\n") + "\n"
	out, err := g.runWithInput(ctx, input, "cat-file", "--batch-check=%(objectname) %(objecttype) %(objectsize)")
	if err != nil {
		return nil, err
	}
	rows := strings.Split(strings.TrimSuffix(string(out), "\n"), "\n")
	if len(rows) != len(specs) {
		return nil, errors.New("incomplete committed history object inventory")
	}
	type candidate struct{ commit, manifest, entrypoint string }
	candidates := make([]candidate, 0, len(commits))
	for i := 0; i < len(rows); i += 2 {
		manifest := sourceHistoryBlob(rows[i])
		entrypoint := sourceHistoryBlob(rows[i+1])
		if manifest != "" && entrypoint != "" {
			candidates = append(candidates, candidate{commits[len(commits)-1-i/2], manifest, entrypoint})
		}
	}

	for start := 0; start < len(candidates); start += sourceHistoryBatchSize {
		batch := candidates[start:min(start+sourceHistoryBatchSize, len(candidates))]
		objects := make([]string, 0, 2*len(batch))
		for _, c := range batch {
			objects = append(objects, c.manifest, c.entrypoint)
		}
		blobs, err := g.batchReadObjects(ctx, objects)
		if err != nil {
			return nil, err
		}
		for _, c := range batch {
			manifest, haveManifest := blobs[c.manifest]
			entrypoint, haveEntrypoint := blobs[c.entrypoint]
			if !haveManifest || !haveEntrypoint {
				return nil, errors.New("missing inventoried committed history object")
			}
			release := matchingManagedRelease(manifest, entrypoint)
			if release == "" {
				continue
			}
			regular, err := g.sourceHistoryRegularFiles(ctx, c.commit, c.manifest, c.entrypoint)
			if err != nil {
				return nil, err
			}
			if !regular {
				continue
			}
			tree, err := g.run(ctx, "rev-parse", "--verify", c.commit+"^{tree}")
			if err != nil {
				return nil, err
			}
			return &SourceHistoryAnchor{
				Commit: c.commit, Tree: strings.TrimSpace(string(tree)),
				Basis: "matched_committed_managed_entrypoint", DecapodRelease: release,
				ManifestBlob: c.manifest, EntrypointBlob: c.entrypoint,
			}, nil
		}
	}
	return nil, nil
}

func sourceHistoryBlob(row string) string {
	fields := strings.Fields(row)
	if len(fields) != 3 || fields[1] != "blob" {
		return ""
	}
	size, err := strconv.Atoi(fields[2])
	if err != nil || size <= 0 || size > sourceHistoryBlobLimit {
		return ""
	}
	return fields[0]
}

func (g *gitRunner) sourceHistoryRegularFiles(ctx context.Context, commit, manifest, entrypoint string) (bool, error) {
	out, err := g.run(ctx, "ls-tree", "-z", commit, "--", sourceHistoryManifest, sourceHistoryEntrypoint)
	if err != nil {
		return false, err
	}
	want := map[string]string{sourceHistoryManifest: manifest, sourceHistoryEntrypoint: entrypoint}
	for _, row := range strings.Split(strings.TrimSuffix(string(out), "\x00"), "\x00") {
		meta, path, found := strings.Cut(row, "\t")
		fields := strings.Fields(meta)
		id, expected := want[path]
		if !found || !expected || len(fields) != 3 || fields[0] != "100644" && fields[0] != "100755" || fields[1] != "blob" || fields[2] != id {
			return false, nil
		}
		delete(want, path)
	}
	return len(want) == 0, nil
}

func matchingManagedRelease(manifest, entrypoint []byte) string {
	var record struct {
		Schema      string `json:"schema_version"`
		Release     string `json:"decapod_release"`
		Entrypoints []struct {
			Path        string `json:"path"`
			Hash        string `json:"content_hash"`
			Fingerprint string `json:"fingerprint"`
		} `json:"entrypoints"`
	}
	if json.Unmarshal(manifest, &record) != nil || record.Schema != "1.1.0" || !decapodReleasePattern.MatchString(record.Release) {
		return ""
	}
	sum := sha256.Sum256(entrypoint)
	lines := strings.SplitN(string(entrypoint), "\n", 3)
	if len(lines) < 3 || lines[0] != fmt.Sprintf("<!-- decapod-release: %s -->", record.Release) {
		return ""
	}
	for _, file := range record.Entrypoints {
		fingerprint, err := hex.DecodeString(file.Fingerprint)
		if file.Path == sourceHistoryEntrypoint && file.Hash == hex.EncodeToString(sum[:]) &&
			err == nil && len(fingerprint) == sha256.Size &&
			lines[1] == fmt.Sprintf("<!-- decapod-fingerprint: %s -->", file.Fingerprint) {
			return record.Release
		}
	}
	return ""
}
