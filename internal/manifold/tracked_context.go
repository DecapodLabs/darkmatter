package manifold

import (
	"context"
	"encoding/json"
	"path"
	"sort"
	"strings"
)

const (
	TrackedDecapodContextSchemaVersion = "darkmatter.tracked_decapod_context.v1"
	maxTrackedBlobBytes                = 512 << 10
	maxTrackedContextFiles             = 128
)

type TrackedContextChange struct {
	Path         string `json:"path"`
	PreviousPath string `json:"previous_path,omitempty"`
	Status       string `json:"status"`
	Category     string `json:"category"`
}

type TrackedContextPlanSummary struct {
	Present    bool     `json:"present"`
	Title      string   `json:"title,omitempty"`
	State      string   `json:"state,omitempty"`
	Intent     string   `json:"intent,omitempty"`
	NonGoals   []string `json:"non_goals,omitempty"`
	PhaseCount int      `json:"phase_count"`
	Changed    bool     `json:"changed"`
}

type TrackedContextClaimDelta struct {
	ID      string `json:"id"`
	Summary string `json:"summary,omitempty"`
	Status  string `json:"status,omitempty"`
	Change  string `json:"change"`
}

type TrackedContextCheckpointDelta struct {
	ID      string `json:"id"`
	Summary string `json:"summary,omitempty"`
	Change  string `json:"change"`
}

type TrackedContextResolvedPath struct {
	Path         string `json:"path"`
	Role         string `json:"role"`
	ExistsAtRev  bool   `json:"exists_at_rev"`
	RenamedFrom  string `json:"renamed_from,omitempty"`
	ComponentID  string `json:"component_id,omitempty"`
}

type TrackedContextDiagnostic struct {
	Path      string `json:"path"`
	Kind      string `json:"kind"`
	Malformed bool   `json:"malformed,omitempty"`
	Message   string `json:"message"`
}

type TrackedDecapodContextResponse struct {
	SchemaVersion                string                          `json:"schema_version"`
	ReadOnly                     bool                            `json:"read_only"`
	SourceBasis                  string                          `json:"source_basis"`
	UntrackedDBExcluded          bool                            `json:"untracked_db_excluded"`
	AuthoritativeForAuthorization bool                           `json:"authoritative_for_authorization"`
	Repository                   string                          `json:"repository"`
	SHA                          string                          `json:"sha"`
	ShortSHA                     string                          `json:"short_sha"`
	TreeSHA                      string                          `json:"tree_sha"`
	ParentSHA                    string                          `json:"parent_sha"`
	Parents                      []string                        `json:"parents"`
	Comparison                   string                          `json:"comparison"`
	HistoryCompleteness          string                          `json:"history_completeness"`
	HasTrackedContext            bool                            `json:"has_tracked_context"`
	TrackedFilesCount            int                             `json:"tracked_files_count"`
	EmptyReason                  string                          `json:"empty_reason,omitempty"`
	Disclosure                   string                          `json:"disclosure"`
	Plan                         TrackedContextPlanSummary       `json:"plan"`
	Claims                       []TrackedContextClaimDelta      `json:"claims"`
	Checkpoints                  []TrackedContextCheckpointDelta `json:"checkpoints"`
	ChangedFiles                 []TrackedContextChange          `json:"changed_files"`
	TrackedFiles                 []string                        `json:"tracked_files"`
	ResolvedPaths                []TrackedContextResolvedPath    `json:"resolved_paths"`
	Diagnostics                  []TrackedContextDiagnostic      `json:"diagnostics"`
}

type parsedGovernanceDoc struct {
	Plan struct {
		Title    string   `json:"title"`
		State    string   `json:"state"`
		Intent   string   `json:"intent"`
		NonGoals []string `json:"non_goals"`
		Phases   []any    `json:"phases"`
	} `json:"plan"`
	Claims      []map[string]any `json:"claims"`
	Checkpoints []map[string]any `json:"checkpoints"`
	Artifacts   struct {
		Claims      []map[string]any `json:"claims"`
		Checkpoints []map[string]any `json:"checkpoints"`
	} `json:"artifacts"`
	Trajectory struct {
		OriginalIntent string   `json:"original_intent"`
		DerivedIntent  string   `json:"derived_intent"`
		InspectedFiles []string `json:"inspected_files"`
		ModifiedFiles  []string `json:"modified_files"`
	} `json:"trajectory"`
}

func (d *parsedGovernanceDoc) allClaims() []map[string]any {
	if len(d.Claims) > 0 {
		return d.Claims
	}
	return d.Artifacts.Claims
}

func (d *parsedGovernanceDoc) allCheckpoints() []map[string]any {
	if len(d.Checkpoints) > 0 {
		return d.Checkpoints
	}
	return d.Artifacts.Checkpoints
}

func categorizeDecapodPath(p string) string {
	switch {
	case p == ".decapod/governance.json":
		return "governance"
	case p == ".decapod/config.toml":
		return "config"
	case p == ".decapod/OVERRIDE.md":
		return "override"
	case strings.HasPrefix(p, ".decapod/managed/specs/"):
		return "spec"
	case p == ".decapod/managed/.manifest.json":
		return "manifest"
	default:
		return "decapod"
	}
}

func readTrackedGitBlob(ctx context.Context, gr *gitRunner, rev, filePath string) ([]byte, bool, bool) {
	out, err := gr.run(ctx, "cat-file", "-s", rev+":"+filePath)
	if err != nil {
		return nil, false, false
	}
	sizeStr := strings.TrimSpace(string(out))
	if len(sizeStr) > 12 {
		return nil, true, true
	}
	blob, err := gr.run(ctx, "cat-file", "blob", rev+":"+filePath)
	if err != nil {
		return nil, false, false
	}
	if len(blob) > maxTrackedBlobBytes {
		return blob[:maxTrackedBlobBytes], true, true
	}
	return blob, true, false
}

func stringField(m map[string]any, keys ...string) string {
	for _, k := range keys {
		if v, ok := m[k]; ok {
			if s, ok := v.(string); ok && strings.TrimSpace(s) != "" {
				return strings.TrimSpace(s)
			}
		}
	}
	return ""
}

func ReadTrackedDecapodContext(ctx context.Context, repoRoot, rev, parentSha string) (TrackedDecapodContextResponse, error) {
	if parentSha != "" {
		if err := ValidateWorkspaceSHA(parentSha); err != nil {
			return TrackedDecapodContextResponse{}, err
		}
	}
	ctx, cancel := context.WithTimeout(ctx, gitCmdTimeout)
	defer cancel()
	gr := newGitRunner(repoRoot)
	sha, err := resolveStrictCommitSHA(ctx, gr, rev)
	if err != nil {
		return TrackedDecapodContextResponse{}, err
	}
	header, err := gr.run(ctx, "show", "-s", "--format=%T %P", sha)
	fields := strings.Fields(string(header))
	if err != nil || len(fields) == 0 {
		return TrackedDecapodContextResponse{}, ErrWorkspaceNotFound
	}
	treeSHA := fields[0]
	parents := fields[1:]
	if parents == nil {
		parents = []string{}
	}
	selectedParent := ""
	comparison := "root"
	if parentSha != "" {
		found := false
		for _, candidate := range parents {
			if candidate == parentSha {
				found = true
				break
			}
		}
		if !found {
			return TrackedDecapodContextResponse{}, ErrWorkspaceNotFound
		}
		selectedParent = parentSha
		if len(parents) > 0 && selectedParent == parents[0] {
			comparison = "first_parent"
		} else {
			comparison = "selected_parent"
		}
	} else if len(parents) > 0 {
		selectedParent = parents[0]
		comparison = "first_parent"
	}

	historyCompleteness := "complete"
	if shallowOut, sErr := gr.run(ctx, "rev-parse", "--is-shallow-repository"); sErr == nil && strings.TrimSpace(string(shallowOut)) == "true" {
		historyCompleteness = "shallow"
	}

	resp := TrackedDecapodContextResponse{
		SchemaVersion:                 TrackedDecapodContextSchemaVersion,
		ReadOnly:                      true,
		SourceBasis:                   "tracked_git_tree",
		UntrackedDBExcluded:           true,
		AuthoritativeForAuthorization: false,
		Repository:                    gr.detectRepoName(ctx),
		SHA:                           sha,
		ShortSHA:                      shortSHASafe(sha),
		TreeSHA:                       treeSHA,
		ParentSHA:                     selectedParent,
		Parents:                       parents,
		Comparison:                    comparison,
		HistoryCompleteness:           historyCompleteness,
		Disclosure:                    "Derived strictly from tracked Git blobs under .decapod/ at the selected revision. Untracked local databases are excluded and tracked statements never grant authorization.",
		Claims:                        []TrackedContextClaimDelta{},
		Checkpoints:                   []TrackedContextCheckpointDelta{},
		ChangedFiles:                  []TrackedContextChange{},
		TrackedFiles:                  []string{},
		ResolvedPaths:                 []TrackedContextResolvedPath{},
		Diagnostics:                   []TrackedContextDiagnostic{},
	}

	if historyCompleteness == "shallow" {
		resp.Diagnostics = append(resp.Diagnostics, TrackedContextDiagnostic{
			Path:    ".decapod/",
			Kind:    "partial_history",
			Message: "Repository history is shallow; parent comparison may be incomplete.",
		})
	}
	if selectedParent == "" {
		resp.Diagnostics = append(resp.Diagnostics, TrackedContextDiagnostic{
			Path:    ".decapod/",
			Kind:    "root_commit",
			Message: "Selected revision has no parent commit; tracked context is shown as a root baseline.",
		})
	}

	// List tracked files under .decapod/ at rev.
	if lsOut, lErr := gr.run(ctx, "-c", "core.quotePath=false", "ls-tree", "-r", "--name-only", sha, "--", ".decapod"); lErr == nil {
		for _, p := range nonEmptyLines(string(lsOut)) {
			if len(resp.TrackedFiles) >= maxTrackedContextFiles {
				resp.Diagnostics = append(resp.Diagnostics, TrackedContextDiagnostic{
					Path:    ".decapod/",
					Kind:    "truncated",
					Message: "Tracked .decapod file listing capped at 128 entries.",
				})
				break
			}
			resp.TrackedFiles = append(resp.TrackedFiles, p)
		}
	}
	sort.Strings(resp.TrackedFiles)
	resp.TrackedFilesCount = len(resp.TrackedFiles)

	// Diff tracked .decapod/ files between selectedParent and sha with rename detection.
	renameMap := map[string]string{}
	diffArgs := []string{"-c", "core.quotePath=false", "diff-tree", "--root", "--no-commit-id", "-r", "-M", "--name-status"}
	if selectedParent != "" {
		diffArgs = append(diffArgs, selectedParent, sha, "--", ".decapod")
	} else {
		diffArgs = append(diffArgs, sha, "--", ".decapod")
	}
	if diffOut, dErr := gr.run(ctx, diffArgs...); dErr == nil {
		for _, line := range nonEmptyLines(string(diffOut)) {
			parts := strings.Split(line, "\t")
			if len(parts) < 2 {
				continue
			}
			code := parts[0]
			if (strings.HasPrefix(code, "R") || strings.HasPrefix(code, "C")) && len(parts) >= 3 {
				renameMap[parts[2]] = parts[1]
				resp.ChangedFiles = append(resp.ChangedFiles, TrackedContextChange{
					Status:       string(code[0]),
					PreviousPath: parts[1],
					Path:         parts[2],
					Category:     categorizeDecapodPath(parts[2]),
				})
			} else {
				resp.ChangedFiles = append(resp.ChangedFiles, TrackedContextChange{
					Status:   code,
					Path:     parts[1],
					Category: categorizeDecapodPath(parts[1]),
				})
			}
		}
	}

	// Build full tree path set at rev for resolving inspected/modified paths.
	treePaths := map[string]bool{}
	if allOut, aErr := gr.run(ctx, "-c", "core.quotePath=false", "ls-tree", "-r", "--name-only", sha); aErr == nil {
		for _, p := range nonEmptyLines(string(allOut)) {
			treePaths[p] = true
		}
	}
	// Also record whole-commit renames so referenced paths can report renamed_from.
	commitRenames := map[string]string{}
	if selectedParent != "" {
		if rOut, rErr := gr.run(ctx, "-c", "core.quotePath=false", "diff-tree", "--no-commit-id", "-r", "-M", "--diff-filter=R", "--name-status", selectedParent, sha); rErr == nil {
			for _, line := range nonEmptyLines(string(rOut)) {
				parts := strings.Split(line, "\t")
				if len(parts) >= 3 {
					commitRenames[parts[2]] = parts[1]
				}
			}
		}
	}

	// Parse tracked .decapod/governance.json at rev and selectedParent.
	var curDoc, prevDoc parsedGovernanceDoc
	curHasGov := false
	prevHasGov := false
	if blob, ok, truncated := readTrackedGitBlob(ctx, gr, sha, ".decapod/governance.json"); ok {
		if truncated {
			resp.Diagnostics = append(resp.Diagnostics, TrackedContextDiagnostic{
				Path:    ".decapod/governance.json",
				Kind:    "truncated",
				Message: "Tracked governance.json exceeds 512 KiB inspection limit at this revision.",
			})
		} else if err := json.Unmarshal(blob, &curDoc); err != nil {
			resp.Diagnostics = append(resp.Diagnostics, TrackedContextDiagnostic{
				Path:      ".decapod/governance.json",
				Kind:      "malformed_json",
				Malformed: true,
				Message:   "Tracked .decapod/governance.json is malformed JSON at the selected revision.",
			})
		} else {
			curHasGov = true
		}
	}
	if selectedParent != "" {
		if blob, ok, truncated := readTrackedGitBlob(ctx, gr, selectedParent, ".decapod/governance.json"); ok && !truncated {
			if err := json.Unmarshal(blob, &prevDoc); err == nil {
				prevHasGov = true
			}
		}
	}

	if curHasGov {
		intent := strings.TrimSpace(curDoc.Plan.Intent)
		if intent == "" {
			intent = strings.TrimSpace(curDoc.Trajectory.DerivedIntent)
		}
		if intent == "" {
			intent = strings.TrimSpace(curDoc.Trajectory.OriginalIntent)
		}
		prevIntent := strings.TrimSpace(prevDoc.Plan.Intent)
		if prevIntent == "" {
			prevIntent = strings.TrimSpace(prevDoc.Trajectory.DerivedIntent)
		}
		planChanged := !prevHasGov ||
			curDoc.Plan.Title != prevDoc.Plan.Title ||
			curDoc.Plan.State != prevDoc.Plan.State ||
			intent != prevIntent ||
			len(curDoc.Plan.Phases) != len(prevDoc.Plan.Phases)
		resp.Plan = TrackedContextPlanSummary{
			Present:    curDoc.Plan.Title != "" || intent != "" || curDoc.Plan.State != "",
			Title:      curDoc.Plan.Title,
			State:      curDoc.Plan.State,
			Intent:     intent,
			NonGoals:   curDoc.Plan.NonGoals,
			PhaseCount: len(curDoc.Plan.Phases),
			Changed:    planChanged,
		}

		prevClaims := map[string]string{}
		for _, c := range prevDoc.allClaims() {
			id := stringField(c, "id", "claim_id")
			if id != "" {
				b, _ := json.Marshal(c)
				prevClaims[id] = string(b)
			}
		}
		seenClaims := map[string]bool{}
		for _, c := range curDoc.allClaims() {
			id := stringField(c, "id", "claim_id")
			if id == "" {
				continue
			}
			seenClaims[id] = true
			b, _ := json.Marshal(c)
			change := "unchanged"
			if prevRaw, ok := prevClaims[id]; !ok {
				change = "added"
			} else if prevRaw != string(b) {
				change = "modified"
			}
			resp.Claims = append(resp.Claims, TrackedContextClaimDelta{
				ID:      id,
				Summary: stringField(c, "summary", "claim", "statement", "title"),
				Status:  stringField(c, "status", "verdict"),
				Change:  change,
			})
		}
		for id := range prevClaims {
			if !seenClaims[id] {
				resp.Claims = append(resp.Claims, TrackedContextClaimDelta{
					ID:     id,
					Change: "removed",
				})
			}
		}

		prevCheckpoints := map[string]string{}
		for _, cp := range prevDoc.allCheckpoints() {
			id := stringField(cp, "id", "checkpoint_id")
			if id != "" {
				b, _ := json.Marshal(cp)
				prevCheckpoints[id] = string(b)
			}
		}
		for _, cp := range curDoc.allCheckpoints() {
			id := stringField(cp, "id", "checkpoint_id")
			if id == "" {
				continue
			}
			b, _ := json.Marshal(cp)
			change := "unchanged"
			if prevRaw, ok := prevCheckpoints[id]; !ok {
				change = "added"
			} else if prevRaw != string(b) {
				change = "modified"
			}
			resp.Checkpoints = append(resp.Checkpoints, TrackedContextCheckpointDelta{
				ID:      id,
				Summary: stringField(cp, "summary", "description"),
				Change:  change,
			})
		}

		// Resolve inspected and modified paths against the selected revision tree.
		addedPaths := map[string]bool{}
		addResolved := func(rawPath, role string) {
			clean := path.Clean(strings.TrimPrefix(strings.TrimSpace(rawPath), "./"))
			if clean == "" || clean == "." || strings.HasPrefix(clean, "..") || addedPaths[clean+":"+role] {
				return
			}
			addedPaths[clean+":"+role] = true
			renamedFrom := commitRenames[clean]
			if renamedFrom == "" {
				renamedFrom = renameMap[clean]
			}
			resp.ResolvedPaths = append(resp.ResolvedPaths, TrackedContextResolvedPath{
				Path:        clean,
				Role:        role,
				ExistsAtRev: treePaths[clean],
				RenamedFrom: renamedFrom,
				ComponentID: ComponentIDForPath(clean),
			})
		}
		for _, p := range curDoc.Trajectory.ModifiedFiles {
			addResolved(p, "modified")
		}
		for _, p := range curDoc.Trajectory.InspectedFiles {
			addResolved(p, "inspected")
		}
		for _, ch := range resp.ChangedFiles {
			addResolved(ch.Path, "tracked_"+ch.Category)
		}
	} else {
		for _, ch := range resp.ChangedFiles {
			resp.ResolvedPaths = append(resp.ResolvedPaths, TrackedContextResolvedPath{
				Path:        ch.Path,
				Role:        "tracked_" + ch.Category,
				ExistsAtRev: treePaths[ch.Path],
				RenamedFrom: ch.PreviousPath,
				ComponentID: ComponentIDForPath(ch.Path),
			})
		}
	}

	resp.HasTrackedContext = resp.TrackedFilesCount > 0 || len(resp.ChangedFiles) > 0
	if !resp.HasTrackedContext {
		resp.EmptyReason = "No tracked .decapod governance or specification files exist at this revision."
	}
	return resp, nil
}
