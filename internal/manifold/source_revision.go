package manifold

import (
	"context"
	"encoding/hex"
	"errors"
	"slices"
	"sort"
	"strconv"
	"strings"
)

const (
	maxSourceRevisionHistory = 32768
	maxSourceRevisionFiles   = 32768
	maxSourceRevisionNodes   = 4096
	maxSourceRevisionEdges   = 8192
)

var (
	ErrSourceHeadChanged     = errors.New("accepted source head changed")
	ErrSourceRevisionUnknown = errors.New("source revision is outside accepted first-parent history")
	ErrSourceHistoryPartial  = errors.New("source revision could not be established in available history")
	ErrSourceRevisionBudget  = errors.New("committed source tree exceeds the observation budget")
)

type SourceRevision struct {
	SchemaVersion     string                 `json:"schema_version"`
	AcceptedHead      string                 `json:"accepted_head"`
	Commit            string                 `json:"commit"`
	Tree              string                 `json:"tree"`
	Components        []SourceComponent      `json:"components"`
	Relationships     []RelationshipEdge     `json:"relationships"`
	ObservedFiles     int                    `json:"observed_files"`
	ObservedNodes     int                    `json:"observed_components"`
	ObservedEdges     int                    `json:"observed_relationships"`
	Bounded           bool                   `json:"bounded"`
	Extraction        ExtractionCoverage     `json:"extraction_coverage"`
	RelationshipScope RelationshipExtraction `json:"relationship_extraction"`
}

type SourceComponent struct {
	ID    string `json:"id"`
	Files int    `json:"files"`
	Bytes int64  `json:"committed_bytes"`
}

func ValidSourceObjectID(sha string) bool {
	if len(sha) != 40 && len(sha) != 64 || strings.ToLower(sha) != sha {
		return false
	}
	_, err := hex.DecodeString(sha)
	return err == nil
}

func ObserveSourceRevision(ctx context.Context, repoRoot, revision, expectedHead string) (SourceRevision, error) {
	if revision != "" && !ValidSourceObjectID(revision) || expectedHead != "" && !ValidSourceObjectID(expectedHead) {
		return SourceRevision{}, ErrSourceRevisionUnknown
	}
	ctx, cancel := context.WithTimeout(ctx, gitCmdTimeout)
	defer cancel()
	git := newGitRunner(repoRoot)
	_, _, head, err := git.detectDefaultBranch(ctx)
	if err != nil {
		return SourceRevision{}, err
	}
	if expectedHead != "" && expectedHead != head {
		return SourceRevision{}, ErrSourceHeadChanged
	}
	if revision == "" {
		revision = head
	}
	if err := git.requireSourceAncestor(ctx, head, revision); err != nil {
		return SourceRevision{}, err
	}
	tree, err := git.run(ctx, "rev-parse", "--verify", revision+"^{tree}")
	if err != nil {
		return SourceRevision{}, err
	}
	entries, err := git.readCommittedTree(ctx, strings.TrimSpace(string(tree)), maxSourceRevisionFiles)
	if err != nil {
		return SourceRevision{}, err
	}
	result := summarizeSourceRevision(ctx, git, revision, entries)
	if err := ctx.Err(); err != nil {
		return SourceRevision{}, err
	}
	result.SchemaVersion = "darkmatter.source_revision.v1"
	result.AcceptedHead = head
	result.Commit = revision
	result.Tree = strings.TrimSpace(string(tree))
	return result, nil
}

func (g *gitRunner) requireSourceAncestor(ctx context.Context, head, revision string) error {
	if revision == head {
		return nil
	}
	out, err := g.run(ctx, "rev-list", "--first-parent", "-n", strconv.Itoa(maxSourceRevisionHistory+1), head, "--")
	if err != nil {
		return err
	}
	revisions := strings.Fields(string(out))
	if len(revisions) > maxSourceRevisionHistory {
		if slices.Contains(revisions[:maxSourceRevisionHistory], revision) {
			return nil
		}
		return ErrSourceHistoryPartial
	}
	if slices.Contains(revisions, revision) {
		return nil
	}
	shallow, err := g.run(ctx, "rev-parse", "--is-shallow-repository")
	if err != nil {
		return err
	}
	if strings.TrimSpace(string(shallow)) == "true" {
		return ErrSourceHistoryPartial
	}
	return ErrSourceRevisionUnknown
}

func summarizeSourceRevision(ctx context.Context, g *gitRunner, revision string, entries []treeEntry) SourceRevision {
	entries = slices.DeleteFunc(entries, func(entry treeEntry) bool {
		return strings.HasPrefix(entry.Path, ".decapod/") && !strings.HasPrefix(entry.Path, ".decapod/managed/specs/")
	})
	byID := make(map[string]SourceComponent)
	allIDs := make(map[string]bool)
	for _, entry := range entries {
		id := ComponentIDForPath(entry.Path)
		component := byID[id]
		component.ID = id
		component.Files++
		component.Bytes += entry.Size
		byID[id] = component
		allIDs[id] = true
	}
	components := make([]SourceComponent, 0, len(byID))
	for _, component := range byID {
		components = append(components, component)
	}
	sort.Slice(components, func(i, j int) bool { return components[i].ID < components[j].ID })
	edges, _, extraction, relationshipScope := extractRecordedEdges(ctx, g, revision, entries, allIDs)
	result := SourceRevision{
		ObservedFiles:     len(entries),
		ObservedNodes:     len(components),
		ObservedEdges:     len(edges),
		Extraction:        extraction,
		RelationshipScope: relationshipScope,
		Components:        components[:min(len(components), maxSourceRevisionNodes)],
		Relationships:     make([]RelationshipEdge, 0, min(len(edges), maxSourceRevisionEdges)),
		Bounded:           len(components) > maxSourceRevisionNodes || len(edges) > maxSourceRevisionEdges,
	}
	shown := make(map[string]bool, len(result.Components))
	for _, component := range result.Components {
		shown[component.ID] = true
	}
	for _, edge := range edges {
		if len(result.Relationships) == maxSourceRevisionEdges {
			break
		}
		if shown[edge.From] && shown[edge.To] {
			result.Relationships = append(result.Relationships, edge)
		}
	}
	return result
}
