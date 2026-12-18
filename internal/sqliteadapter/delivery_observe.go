package sqliteadapter

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/DecapodLabs/darkmatter/internal/localgit"
	"github.com/DecapodLabs/darkmatter/internal/snapshot"
)

const (
	maxGovernanceJSONBytes  = 2 * 1024 * 1024
	deliveryGitTimeout      = 5 * time.Second
	maxDeliveryAuditCommits = 32
	maxDeliveryAuditFiles   = 256
)

type deliveryEventHints struct {
	publishedPR   *snapshot.PublishedPR
	supersededPRs []snapshot.SupersededPRRef
}

func extractDeliveryEventHints(events []snapshot.Event) deliveryEventHints {
	var hints deliveryEventHints
	for _, ev := range events {
		kind := strings.ToLower(strings.TrimSpace(ev.Kind))
		if len(ev.Payload) == 0 {
			continue
		}
		switch kind {
		case "pr.opened", "pr.published", "pr.updated", "delivery.pr_published", "delivery.pr_opened":
			if pr := parsePublishedPRMap(ev.Payload, "event:"+ev.EventID, ev.TS); pr != nil {
				hints.publishedPR = pr
			}
		case "pr.superseded", "delivery.pr_superseded":
			if sup := parseSupersededPRMap(ev.Payload, "event:"+ev.EventID); sup != nil {
				hints.supersededPRs = append(hints.supersededPRs, *sup)
				if hints.publishedPR != nil && (sup.Number == 0 || sup.Number == hints.publishedPR.Number) {
					hints.publishedPR.State = "superseded"
					if sup.SupersededByPR != "" {
						hints.publishedPR.SupersededByPR = sup.SupersededByPR
					}
					if sup.SupersededByBranch != "" {
						hints.publishedPR.SupersededByBranch = sup.SupersededByBranch
					}
				}
			}
		}
	}
	return hints
}

func observeDeliveryWorkspace(ctx context.Context, repoRoot, branch, headCommit string, hints deliveryEventHints) *snapshot.DeliveryWorkspaceObservation {
	obs := &snapshot.DeliveryWorkspaceObservation{
		Branch:        branch,
		HeadSHA:       headCommit,
		WorkspaceProv: "local_checkout:readonly",
		BaselineProv:  "local_checkout:git_refs",
		PublishedPR:   hints.publishedPR,
		SupersededPRs: hints.supersededPRs,
	}

	if raw, err := readScopedRegularFile(repoRoot, filepath.Join(".decapod", "governance.json"), maxGovernanceJSONBytes); err == nil {
		var doc map[string]any
		if json.Unmarshal(raw, &doc) == nil {
			parseDeliveryGovernanceDoc(doc, obs)
		}
	}

	paths, err := localgit.Resolve(repoRoot)
	if err != nil || paths.Bare {
		if err != nil {
			obs.Disclosures = append(obs.Disclosures, "Local Git inspection unavailable for this checkout; commit/diff audit detail and uncommitted file detection are omitted.")
		}
		return obs
	}

	runGit := func(args ...string) (string, error) {
		gctx, cancel := context.WithTimeout(ctx, deliveryGitTimeout)
		defer cancel()
		fullArgs := append([]string{"--git-dir=" + paths.GitDir, "--work-tree=" + repoRoot}, args...)
		cmd := exec.CommandContext(gctx, "git", fullArgs...)
		cmd.Dir = repoRoot
		cmd.Env = sanitizedDeliveryGitEnv(paths.CommonDir)
		var out bytes.Buffer
		cmd.Stdout = &out
		if err := cmd.Run(); err != nil {
			return "", err
		}
		return out.String(), nil
	}

	if headCommit != "" {
		if treeOut, err := runGit("rev-parse", "--verify", headCommit+"^{tree}"); err == nil {
			obs.TreeSHA = strings.TrimSpace(treeOut)
		}
	}

	baseCandidates := []string{}
	if obs.TargetBaseRef != "" {
		baseCandidates = append(baseCandidates, obs.TargetBaseRef)
	}
	baseCandidates = append(baseCandidates, "origin/HEAD", "origin/main", "origin/master", "main", "master")
	for _, ref := range baseCandidates {
		if ref == "" {
			continue
		}
		if shaOut, err := runGit("rev-parse", "--verify", "--quiet", ref+"^{commit}"); err == nil {
			sha := strings.TrimSpace(shaOut)
			if len(sha) == 40 || len(sha) == 64 {
				if obs.TargetBaseRef == "" {
					obs.TargetBaseRef = ref
				}
				obs.AcceptedBaseSHA = sha
				obs.BaselineProv = "git:ref:" + ref
				break
			}
		}
	}

	if obs.AcceptedBaseSHA != "" && headCommit != "" {
		if mbOut, err := runGit("merge-base", obs.AcceptedBaseSHA, headCommit); err == nil {
			obs.MergeBaseSHA = strings.TrimSpace(mbOut)
		}
	}

	diffBase := obs.MergeBaseSHA
	if diffBase == "" {
		diffBase = obs.AcceptedBaseSHA
	}
	if diffBase == "" {
		diffBase = obs.RecordedBaseSHA
	}

	if diffBase != "" && headCommit != "" && !strings.EqualFold(diffBase, headCommit) {

		if logOut, err := runGit("log", "--max-count="+strconv.Itoa(maxDeliveryAuditCommits), "--format=%H%x1f%aI%x1f%s", diffBase+".."+headCommit); err == nil {
			for _, line := range strings.Split(strings.TrimSpace(logOut), "\n") {
				if strings.TrimSpace(line) == "" {
					continue
				}
				parts := strings.SplitN(line, "\x1f", 3)
				if len(parts) < 3 {
					continue
				}
				sha := strings.TrimSpace(parts[0])
				obs.CommittedCommits = append(obs.CommittedCommits, snapshot.DeliveryAuditCommit{
					SHA:       sha,
					Timestamp: strings.TrimSpace(parts[1]),
					Subject:   strings.TrimSpace(parts[2]),
				})
			}
		}

		if diffOut, err := runGit("diff", "--name-status", diffBase+"..."+headCommit); err == nil {
			for _, line := range strings.Split(strings.TrimSpace(diffOut), "\n") {
				if len(obs.CommittedFiles) >= maxDeliveryAuditFiles {
					break
				}
				if f, ok := parseGitNameStatusLine(line); ok {
					obs.CommittedFiles = append(obs.CommittedFiles, f)
				}
			}
		}
	}

	if stOut, err := runGit("status", "--porcelain", "--untracked-files=normal"); err == nil {
		for _, line := range strings.Split(stOut, "\n") {
			if len(obs.UncommittedFiles) >= maxDeliveryAuditFiles {
				break
			}
			if f, ok := parseGitPorcelainLine(line); ok {
				obs.UncommittedFiles = append(obs.UncommittedFiles, f)
			}
		}
	}

	return obs
}

func parseDeliveryGovernanceDoc(doc map[string]any, obs *snapshot.DeliveryWorkspaceObservation) {
	if change, ok := doc["change"].(map[string]any); ok {
		if base := deliveryMapString(change, "base_commit", "base_sha"); base != "" {
			obs.RecordedBaseSHA = base
		}
		if ref := deliveryMapString(change, "target_base", "base_ref"); ref != "" {
			obs.TargetBaseRef = ref
		}
	}

	var planMap map[string]any
	if sections, ok := doc["sections"].(map[string]any); ok {
		if p, ok := sections["plan"].(map[string]any); ok {
			planMap = p
		}
		if valObj, ok := sections["validation"].(map[string]any); ok {
			if v := parseValidationMap(valObj, ".decapod/governance.json#/sections/validation"); v != nil {
				obs.Validation = v
			}
		}
	}
	if planMap == nil {
		if p, ok := doc["plan"].(map[string]any); ok {
			planMap = p
		}
	}
	if planMap != nil {
		title := deliveryMapString(planMap, "title")
		intent := deliveryMapString(planMap, "intent")
		state := deliveryMapString(planMap, "state")
		scopePaths := deliveryMapStringSlice(planMap, "planned_scope_paths", "scope_paths", "files")
		todoIDs := deliveryMapStringSlice(planMap, "todo_ids")
		proofHooks := deliveryMapStringSlice(planMap, "proof_hooks")
		if title != "" || intent != "" || state != "" || len(scopePaths) > 0 || len(todoIDs) > 0 || len(proofHooks) > 0 {
			planID := deliveryMapString(planMap, "id", "plan_id")
			if planID == "" {
				if change, ok := doc["change"].(map[string]any); ok {
					planID = deliveryMapString(change, "id")
				}
			}
			obs.RecordedPRPlan = &snapshot.RecordedPRPlan{
				PlanID:            planID,
				Title:             title,
				Intent:            intent,
				State:             state,
				Authority:         "authored_plan",
				IsPublished:       false,
				TargetBaseRef:     deliveryMapString(planMap, "target_base", "target_base_ref"),
				PlannedBaseSHA:    deliveryMapString(planMap, "planned_base_sha", "base_sha"),
				PlannedScopePaths: scopePaths,
				TodoIDs:           todoIDs,
				ProofHooks:        proofHooks,
				UpdatedAt:         deliveryMapString(planMap, "updated_at"),
				Provenance:        ".decapod/governance.json#/sections/plan",
			}
		}
	}

	if obs.Validation == nil {
		if valObj, ok := doc["validation"].(map[string]any); ok {
			if v := parseValidationMap(valObj, ".decapod/governance.json#/validation"); v != nil {
				obs.Validation = v
			}
		}
	}

	if obs.PublishedPR == nil {
		for _, candidate := range []struct {
			obj  map[string]any
			prov string
		}{
			{nestedMap(doc, "publication", "pull_request"), ".decapod/governance.json#/publication/pull_request"},
			{nestedMap(doc, "delivery", "published_pr"), ".decapod/governance.json#/delivery/published_pr"},
			{nestedMap(doc, "published_pr"), ".decapod/governance.json#/published_pr"},
			{nestedMap(doc, "pull_request"), ".decapod/governance.json#/pull_request"},
		} {
			if candidate.obj != nil {
				if pr := parsePublishedPRMap(candidate.obj, candidate.prov, ""); pr != nil {
					obs.PublishedPR = pr
					break
				}
			}
		}
	}

	for _, list := range [][]any{
		nestedSlice(doc, "superseded_prs"),
		nestedSlice(doc, "publication", "superseded_prs"),
		nestedSlice(doc, "delivery", "superseded_prs"),
	} {
		for _, rawItem := range list {
			if m, ok := rawItem.(map[string]any); ok {
				if sup := parseSupersededPRMap(m, ".decapod/governance.json#/superseded_prs"); sup != nil {
					obs.SupersededPRs = append(obs.SupersededPRs, *sup)
				}
			}
		}
	}
}

func parseValidationMap(m map[string]any, prov string) *snapshot.DeliveryValidationState {
	candSHA := deliveryMapString(m, "candidate_sha", "commit_sha", "head_sha")
	baseSHA := deliveryMapString(m, "base_sha", "accepted_base_sha")
	treeSHA := deliveryMapString(m, "tree_sha")
	status := deliveryMapString(m, "status", "verdict", "result")
	receiptID := deliveryMapString(m, "receipt_id", "validation_id", "id")
	if candSHA == "" && status == "" && receiptID == "" {
		return nil
	}
	return &snapshot.DeliveryValidationState{
		ReceiptID:    receiptID,
		Status:       status,
		CandidateSHA: candSHA,
		BaseSHA:      baseSHA,
		TreeSHA:      treeSHA,
		RecordedAt:   deliveryMapString(m, "recorded_at", "timestamp", "updated_at"),
		Provenance:   prov,
	}
}

func parsePublishedPRMap(m map[string]any, prov, fallbackTS string) *snapshot.PublishedPR {
	num := deliveryMapInt(m, "number", "pr_number")
	urlStr := deliveryMapString(m, "url", "html_url")
	headSHA := deliveryMapString(m, "head_sha", "head_commit")
	state := deliveryMapString(m, "state", "status")

	if num <= 0 && urlStr == "" && headSHA == "" {
		return nil
	}
	obsAt := deliveryMapString(m, "observed_at", "updated_at", "created_at")
	if obsAt == "" {
		obsAt = fallbackTS
	}
	return &snapshot.PublishedPR{
		Number:             num,
		URL:                urlStr,
		Title:              deliveryMapString(m, "title"),
		State:              state,
		Authority:          "observed_publication",
		HeadRef:            deliveryMapString(m, "head_ref", "branch", "head_branch"),
		HeadSHA:            headSHA,
		BaseRef:            deliveryMapString(m, "base_ref", "base_branch"),
		BaseSHA:            deliveryMapString(m, "base_sha"),
		IncludedFiles:      deliveryMapStringSlice(m, "included_files", "files"),
		IncludedCommits:    deliveryMapStringSlice(m, "included_commits", "commits"),
		SupersededByPR:     deliveryMapString(m, "superseded_by_pr", "superseded_by"),
		SupersededByBranch: deliveryMapString(m, "superseded_by_branch"),
		ObservedAt:         obsAt,
		Provenance:         prov,
	}
}

func parseSupersededPRMap(m map[string]any, prov string) *snapshot.SupersededPRRef {
	num := deliveryMapInt(m, "number", "pr_number")
	urlStr := deliveryMapString(m, "url", "html_url")
	headSHA := deliveryMapString(m, "head_sha", "candidate_sha")
	supByPR := deliveryMapString(m, "superseded_by_pr", "superseded_by")
	supByBr := deliveryMapString(m, "superseded_by_branch")
	if num <= 0 && urlStr == "" && headSHA == "" && supByPR == "" && supByBr == "" {
		return nil
	}
	return &snapshot.SupersededPRRef{
		Number:             num,
		URL:                urlStr,
		HeadRef:            deliveryMapString(m, "head_ref", "branch"),
		HeadSHA:            headSHA,
		SupersededByPR:     supByPR,
		SupersededByBranch: supByBr,
		Reason:             deliveryMapString(m, "reason"),
		Provenance:         prov,
	}
}

func parseGitNameStatusLine(line string) (snapshot.DeliveryAuditFile, bool) {
	fields := strings.Split(strings.TrimSpace(line), "\t")
	if len(fields) < 2 {
		return snapshot.DeliveryAuditFile{}, false
	}
	code := strings.TrimSpace(fields[0])
	filePath := strings.TrimSpace(fields[len(fields)-1])
	if isIgnoredDeliveryPath(filePath) {
		return snapshot.DeliveryAuditFile{}, false
	}
	status := "modified"
	switch {
	case strings.HasPrefix(code, "A"):
		status = "added"
	case strings.HasPrefix(code, "D"):
		status = "deleted"
	case strings.HasPrefix(code, "R"):
		status = "renamed"
	}
	return snapshot.DeliveryAuditFile{
		Path:   filePath,
		Status: status,
	}, true
}

func parseGitPorcelainLine(line string) (snapshot.DeliveryAuditFile, bool) {
	if len(line) < 4 {
		return snapshot.DeliveryAuditFile{}, false
	}
	xy := line[:2]
	p := strings.TrimSpace(line[3:])
	if idx := strings.Index(p, " -> "); idx >= 0 {
		p = strings.TrimSpace(p[idx+4:])
	}
	p = strings.Trim(p, "\"")
	if isIgnoredDeliveryPath(p) {
		return snapshot.DeliveryAuditFile{}, false
	}
	status := "unstaged"
	switch {
	case xy == "??":
		status = "untracked"
	case xy[0] != ' ' && xy[0] != '?':
		status = "staged"
	}
	return snapshot.DeliveryAuditFile{
		Path:          p,
		Status:        status,
		Uncommitted:   true,
		OmittedFromPR: true,
	}, true
}

func isIgnoredDeliveryPath(p string) bool {
	p = strings.TrimPrefix(strings.TrimSpace(p), "./")
	if p == "" {
		return true
	}
	return strings.HasPrefix(p, ".decapod/data/") ||
		strings.HasPrefix(p, ".decapod/workspaces/") ||
		strings.HasPrefix(p, ".decapod/managed/awareness/")
}

func readScopedRegularFile(rootDir, relPath string, limit int64) ([]byte, error) {
	root, err := os.OpenRoot(rootDir)
	if err != nil {
		return nil, err
	}
	defer root.Close()
	info, err := root.Stat(relPath)
	if err != nil || !info.Mode().IsRegular() || info.Size() > limit {
		return nil, os.ErrNotExist
	}
	f, err := root.Open(relPath)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	raw, err := io.ReadAll(io.LimitReader(f, limit+1))
	if err != nil || int64(len(raw)) > limit {
		return nil, os.ErrInvalid
	}
	return raw, nil
}

func sanitizedDeliveryGitEnv(commonDir string) []string {
	env := make([]string, 0, len(os.Environ())+3)
	for _, entry := range os.Environ() {
		key, _, _ := strings.Cut(entry, "=")
		if strings.HasPrefix(key, "GIT_") {
			continue
		}
		env = append(env, entry)
	}
	env = append(env,
		"GIT_OPTIONAL_LOCKS=0",
		"GIT_TERMINAL_PROMPT=0",
		"GIT_COMMON_DIR="+commonDir,
	)
	return env
}

func nestedMap(root map[string]any, keys ...string) map[string]any {
	cur := root
	for _, k := range keys {
		if cur == nil {
			return nil
		}
		next, ok := cur[k].(map[string]any)
		if !ok {
			return nil
		}
		cur = next
	}
	return cur
}

func nestedSlice(root map[string]any, keys ...string) []any {
	if len(keys) == 0 {
		return nil
	}
	parent := root
	if len(keys) > 1 {
		parent = nestedMap(root, keys[:len(keys)-1]...)
	}
	if parent == nil {
		return nil
	}
	if list, ok := parent[keys[len(keys)-1]].([]any); ok {
		return list
	}
	return nil
}

func deliveryMapString(m map[string]any, keys ...string) string {
	for _, k := range keys {
		if v, ok := m[k].(string); ok {
			if s := strings.TrimSpace(v); s != "" {
				return s
			}
		}
	}
	return ""
}

func deliveryMapInt(m map[string]any, keys ...string) int {
	for _, k := range keys {
		switch v := m[k].(type) {
		case float64:
			if v > 0 {
				return int(v)
			}
		case int:
			if v > 0 {
				return v
			}
		case string:
			if n, err := strconv.Atoi(strings.TrimSpace(v)); err == nil && n > 0 {
				return n
			}
		}
	}
	return 0
}

func deliveryMapStringSlice(m map[string]any, keys ...string) []string {
	for _, k := range keys {
		raw, ok := m[k].([]any)
		if !ok {
			continue
		}
		out := make([]string, 0, len(raw))
		for _, item := range raw {
			if s, ok := item.(string); ok {
				if trimmed := strings.TrimSpace(s); trimmed != "" {
					out = append(out, trimmed)
				}
			}
		}
		if len(out) > 0 {
			return out
		}
	}
	return nil
}
