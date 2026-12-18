package server

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"os/exec"
	"path"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/DecapodLabs/darkmatter/internal/manifold"
	"github.com/DecapodLabs/darkmatter/internal/sdlc"
	"github.com/DecapodLabs/darkmatter/internal/snapshot"
)

const (

	WorkbenchPRSchemaVersion = "darkmatter.pr_workbench.v1"

	WorkbenchAuthorityBoundary = "Darkmatter PR Review Workbench is a strictly read-only evidence and cryptographic binding preview (grants_readiness=false, bypasses_decapod_validate=false). Decapod validation alone establishes publication readiness."

	maxWorkbenchFiles     = 512
	maxWorkbenchSpecBytes = 256 * 1024
)

var (
	reBreakingSQLMigration = regexp.MustCompile(`(?i)\b(drop\s+table|drop\s+column|truncate\s+table|lock\s+table|rename\s+column|rename\s+to|alter\s+column\s+\S+\s+(?:type|set\s+not\s+null)|alter\s+table\s+\S+\s+drop)\b`)
	reGeneratedBlockStrip  = regexp.MustCompile(`(?s)<!--\s*(?:decapod-[a-z0-9_-]+:.*?|BEGIN\s+GENERATED.*?END\s+GENERATED.*?)\s*-->`)
)

type WorkbenchRevisionAnchor struct {
	RepoID    string `json:"repo_id"`
	CommitSHA string `json:"commit_sha,omitempty"`
	TreeSHA   string `json:"tree_sha,omitempty"`
	HashAlg   string `json:"hash_alg,omitempty"`
	Branch    string `json:"branch,omitempty"`
	Tag       string `json:"tag,omitempty"`
	RefLabel  string `json:"ref_label,omitempty"`
}

type WorkbenchTouchedFile struct {
	Path        string `json:"path"`
	ComponentID string `json:"component_id"`
	Additions   int    `json:"additions"`
	Deletions   int    `json:"deletions"`
	Category    string `json:"category"`
}

type WorkbenchMigrationFinding struct {
	Path           string `json:"path"`
	ComponentID    string `json:"component_id"`
	Classification string `json:"classification"`
	Reason         string `json:"reason"`
}

type WorkbenchTrajectoryCoverage struct {
	RunID                       string   `json:"run_id,omitempty"`
	Observed                    bool     `json:"observed"`
	InspectedFiles              []string `json:"inspected_files"`
	ModifiedFiles               []string `json:"modified_files"`
	ModifiedWithoutInspection   []string `json:"modified_without_inspection"`
	ProofStatus                 string   `json:"proof_status,omitempty"`
	ShortcutRiskSignals         []string `json:"shortcut_risk_signals"`
	UnresolvedAssumptions       []string `json:"unresolved_assumptions"`
}

type WorkbenchBlastRadius struct {
	TouchedFiles         []WorkbenchTouchedFile      `json:"touched_files"`
	TouchedComponents    []string                    `json:"touched_components"`
	TransitiveCallers    []string                    `json:"transitive_callers"`
	TransitiveCallees    []string                    `json:"transitive_callees"`
	AffectedIaCStacks    []string                    `json:"affected_iac_stacks"`
	AffectedMigrations   []WorkbenchMigrationFinding `json:"affected_migrations"`
	TrajectoryCoverage   WorkbenchTrajectoryCoverage `json:"trajectory_coverage"`
	TotalAdditions       int                         `json:"total_additions"`
	TotalDeletions       int                         `json:"total_deletions"`
	GraphCoverageStatus  string                      `json:"graph_coverage_status"`
}

type WorkbenchSpecFileDiff struct {
	Path                 string `json:"path"`
	Changed              bool   `json:"changed"`
	MaterialProseChanged bool   `json:"material_prose_changed"`
	Additions            int    `json:"additions"`
	Deletions            int    `json:"deletions"`
}

type WorkbenchLivingSpecDiff struct {
	SpecMaterialHash     string                  `json:"spec_material_hash"`
	BaseSpecMaterialHash string                  `json:"base_spec_material_hash"`
	MaterialChanged      bool                    `json:"material_changed"`
	FingerprintOnlyRisk  bool                    `json:"fingerprint_only_risk"`
	SpecFiles            []WorkbenchSpecFileDiff `json:"spec_files"`
}

type WorkbenchProofChecklist struct {
	ApplicableVerified  *int     `json:"applicable_verified"`
	ApplicableTotal     *int     `json:"applicable_total"`
	Posture             string   `json:"posture"`
	CandidateMatch      bool     `json:"candidate_match"`
	ReceiptID           string   `json:"receipt_id,omitempty"`
	ReceiptCandidateSHA string   `json:"receipt_candidate_sha,omitempty"`
	StaleCount          int      `json:"stale_count"`
	WrongCandidateCount int      `json:"wrong_candidate_count"`
	ContradictedCount   int      `json:"contradicted_count"`
	MissingBindingCount int      `json:"missing_binding_count"`
	Blockers            []string `json:"blockers"`
	CBOMWeakFindings    int      `json:"cbom_weak_findings"`
	SecretKeySlotsCount int      `json:"secret_key_slots_count"`
	GrantsReadiness     bool     `json:"grants_readiness"`
}

type WorkbenchDispositionPreview struct {
	SupportedDispositions   []string `json:"supported_dispositions"`
	SelectedDisposition     string   `json:"selected_disposition"`
	BindingDigestSHA256     string   `json:"binding_digest_sha256"`
	BoundCommitSHA          string   `json:"bound_commit_sha"`
	BoundTreeSHA            string   `json:"bound_tree_sha"`
	BoundBranch             string   `json:"bound_branch"`
	BoundSpecMaterialHash   string   `json:"bound_spec_material_hash"`
	ReadOnlyPreview         bool     `json:"read_only_preview"`
	RemoteViewReadOnly      bool     `json:"remote_view_read_only"`
	CanSubmitViaAmnion      bool     `json:"can_submit_via_amnion"`
	ApprovalBlockedReasons  []string `json:"approval_blocked_reasons"`
	BypassesDecapodValidate bool     `json:"bypasses_decapod_validate"`
	GrantsReadiness         bool     `json:"grants_readiness"`
}

type WorkbenchPRResponse struct {
	SchemaVersion      string                      `json:"schema_version"`
	GeneratedAt        string                      `json:"generated_at"`
	ReadOnly           bool                        `json:"read_only"`
	GrantsReadiness    bool                        `json:"grants_readiness"`
	RemoteViewReadOnly bool                        `json:"remote_view_read_only"`
	AuthorityBoundary  string                      `json:"authority_boundary"`
	Repository         string                      `json:"repository"`
	DiffStatus         string                      `json:"diff_status"`
	BaseAnchor         WorkbenchRevisionAnchor     `json:"base_anchor"`
	CandidateAnchor    WorkbenchRevisionAnchor     `json:"candidate_anchor"`
	BlastRadius        WorkbenchBlastRadius        `json:"blast_radius"`
	LivingSpecs        WorkbenchLivingSpecDiff     `json:"living_specs"`
	ProofChecklist     WorkbenchProofChecklist     `json:"proof_checklist"`
	ReviewDisposition  WorkbenchDispositionPreview `json:"review_disposition"`
	ComputeMs          float64                     `json:"compute_ms"`
}

func serveWorkbenchPR(
	w http.ResponseWriter,
	r *http.Request,
	provider SnapshotProvider,
	sdlcHost *sdlc.Host,
	remoteViewActive bool,
	amnionEnabled bool,
) {
	started := time.Now()
	q := r.URL.Query()

	baseParam := strings.TrimSpace(q.Get("base"))
	candParam := strings.TrimSpace(q.Get("candidate"))
	if baseParam != "" && !manifold.ValidateRevParam(baseParam) {
		writeJSONError(w, http.StatusBadRequest, "invalid_base_rev", "Invalid base revision parameter.")
		return
	}
	if candParam != "" && !manifold.ValidateRevParam(candParam) {
		writeJSONError(w, http.StatusBadRequest, "invalid_candidate_rev", "Invalid candidate revision parameter.")
		return
	}
	disp, okDisp := normalizeReviewDisposition(q.Get("disposition"))
	if !okDisp {
		writeJSONError(w, http.StatusBadRequest, "invalid_disposition", "disposition must be Approve, RequestRevision, or Escalate.")
		return
	}

	target, isFixture, status, code, msg := resolveSDLCTarget(r, provider)
	if status != http.StatusOK {
		writeJSONError(w, status, code, msg)
		return
	}
	if isFixture {
		writeJSON(w, http.StatusOK, buildFixtureWorkbenchPR(started, disp, remoteViewActive, amnionEnabled))
		return
	}

	ctx := r.Context()
	if candParam == "" {
		candParam = "HEAD"
	}

	candAnchor := resolveWorkbenchGitAnchor(ctx, target.RepoID, target.RepoRoot, candParam)
	if candAnchor.CommitSHA == "" {
		writeJSONError(w, http.StatusNotFound, "candidate_not_found", "Candidate revision could not be resolved.")
		return
	}

	resolvedBaseRef := baseParam
	if resolvedBaseRef == "" {
		for _, candBase := range []string{"origin/main", "main", "master"} {
			probe := resolveWorkbenchGitAnchor(ctx, target.RepoID, target.RepoRoot, candBase)
			if probe.CommitSHA != "" && probe.CommitSHA != candAnchor.CommitSHA {
				resolvedBaseRef = candBase
				break
			}
		}
		if resolvedBaseRef == "" {
			resolvedBaseRef = candAnchor.CommitSHA + "~1"
		}
	}
	baseAnchor := resolveWorkbenchGitAnchor(ctx, target.RepoID, target.RepoRoot, resolvedBaseRef)

	diffStatus := "observed"
	if baseAnchor.CommitSHA == "" {
		diffStatus = "base_unavailable"
	} else if baseAnchor.CommitSHA == candAnchor.CommitSHA {
		diffStatus = "identical_revisions"
	}

	touchedFiles := []WorkbenchTouchedFile{}
	totalAdd, totalDel := 0, 0
	if diffStatus == "observed" {
		touchedFiles, totalAdd, totalDel = diffNumstatBetweenRevs(ctx, target.RepoRoot, baseAnchor.CommitSHA, candAnchor.CommitSHA)
	}

	compSet := map[string]bool{}
	iacSet := map[string]bool{}
	migrations := make([]WorkbenchMigrationFinding, 0)
	for _, tf := range touchedFiles {
		compSet[tf.ComponentID] = true
		if tf.Category == "iac" {
			iacSet[tf.Path] = true
		}
		if tf.Category == "migration" {
			body := readCommittedFileAtRev(ctx, target.RepoRoot, candAnchor.CommitSHA, tf.Path)
			migrations = append(migrations, classifyMigrationSQL(tf.Path, tf.ComponentID, body))
		}
	}
	touchedComps := sortedKeysBool(compSet)

	callers := []string{}
	callees := []string{}
	graphStatus := "unavailable"
	if len(touchedComps) > 0 {
		if mesh, err := manifold.BuildCodebaseMesh(ctx, manifold.CodebaseMeshOptions{
			RepoRoot:      target.RepoRoot,
			Rev:           candAnchor.CommitSHA,
			PinnedHeadSHA: candAnchor.CommitSHA,
		}); err == nil && len(mesh.Edges) > 0 {
			graphStatus = "observed"
			callers, callees = computeTransitiveBlastRadius(touchedComps, mesh.Edges, 2)
		}
	}

	cbomWeak := 0
	secretSlots := 0
	if sdlcHost != nil {
		if agg, err := sdlcHost.Observe(ctx, sdlc.ObserveRequest{
			RepoID:      target.RepoID,
			RepoRoot:    target.RepoRoot,
			ExtensionID: "builtin.local_iac",
		}); err == nil {
			cbomWeak = agg.Summary.WeakCryptoFindings
			for _, loc := range agg.IaCLocations {
				if compSet[loc.ComponentID] {
					iacSet[loc.Path] = true
				}
				for _, tc := range loc.TargetComponents {
					if compSet[tc] {
						iacSet[loc.Path] = true
					}
				}
			}
			secretSlots = len(collectSecretKeySlotReferences(agg.IaCLocations, nil))
		}
	}
	affectedIaC := sortedKeysBool(iacSet)

	livingSpecs := computeLivingSpecMaterialDiff(ctx, target.RepoRoot, baseAnchor.CommitSHA, candAnchor.CommitSHA, touchedFiles)

	trajCov, govValidationStatus, govCandidateSHA, govReceiptID := readGovernanceWorkbenchData(ctx, target.RepoRoot, candAnchor.CommitSHA)

	checklist := buildWorkbenchProofChecklist(
		ctx,
		provider,
		target.RepoID,
		candAnchor.CommitSHA,
		govValidationStatus,
		govCandidateSHA,
		govReceiptID,
		livingSpecs,
		migrations,
		trajCov,
		cbomWeak,
		secretSlots,
	)

	preview := buildDispositionPreview(
		target.RepoID,
		candAnchor,
		baseAnchor,
		livingSpecs.SpecMaterialHash,
		disp,
		checklist,
		remoteViewActive,
		amnionEnabled,
	)

	resp := WorkbenchPRResponse{
		SchemaVersion:      WorkbenchPRSchemaVersion,
		GeneratedAt:        time.Now().UTC().Format(time.RFC3339),
		ReadOnly:           true,
		GrantsReadiness:    false,
		RemoteViewReadOnly: remoteViewActive,
		AuthorityBoundary:  WorkbenchAuthorityBoundary,
		Repository:         target.RepoID,
		DiffStatus:         diffStatus,
		BaseAnchor:         baseAnchor,
		CandidateAnchor:    candAnchor,
		BlastRadius: WorkbenchBlastRadius{
			TouchedFiles:        touchedFiles,
			TouchedComponents:   touchedComps,
			TransitiveCallers:   callers,
			TransitiveCallees:   callees,
			AffectedIaCStacks:   affectedIaC,
			AffectedMigrations:  migrations,
			TrajectoryCoverage:  trajCov,
			TotalAdditions:      totalAdd,
			TotalDeletions:      totalDel,
			GraphCoverageStatus: graphStatus,
		},
		LivingSpecs:       livingSpecs,
		ProofChecklist:    checklist,
		ReviewDisposition: preview,
		ComputeMs:         float64(time.Since(started).Microseconds()) / 1000.0,
	}
	writeJSON(w, http.StatusOK, resp)
}

func normalizeReviewDisposition(raw string) (string, bool) {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "", "approve":
		return "Approve", true
	case "requestrevision", "request_revision", "revise":
		return "RequestRevision", true
	case "escalate":
		return "Escalate", true
	default:
		return "", false
	}
}

func runWorkbenchGit(ctx context.Context, repoRoot string, args ...string) (string, error) {
	cctx, cancel := context.WithTimeout(ctx, 4*time.Second)
	defer cancel()
	fullArgs := append([]string{"-C", repoRoot, "-c", "core.fsmonitor=false"}, args...)
	cmd := exec.CommandContext(cctx, "git", fullArgs...)
	var out bytes.Buffer
	cmd.Stdout = &out
	if err := cmd.Run(); err != nil {
		return "", err
	}
	return strings.TrimSpace(out.String()), nil
}

func resolveWorkbenchGitAnchor(ctx context.Context, repoID, repoRoot, rev string) WorkbenchRevisionAnchor {
	anchor := WorkbenchRevisionAnchor{
		RepoID:   repoID,
		RefLabel: rev,
	}
	sha, err := runWorkbenchGit(ctx, repoRoot, "rev-parse", "--verify", rev+"^{commit}")
	if err != nil || sha == "" {
		return anchor
	}
	anchor.CommitSHA = strings.ToLower(sha)
	anchor.HashAlg = sdlc.DetectHashAlg(anchor.CommitSHA)
	if tree, err := runWorkbenchGit(ctx, repoRoot, "rev-parse", "--verify", anchor.CommitSHA+"^{tree}"); err == nil {
		anchor.TreeSHA = strings.ToLower(tree)
	}
	if rev == "HEAD" {
		if br, err := runWorkbenchGit(ctx, repoRoot, "symbolic-ref", "--short", "-q", "HEAD"); err == nil && br != "" {
			anchor.Branch = br
		}
	} else if !strings.Contains(rev, "~") && !strings.Contains(rev, "^") && sdlc.DetectHashAlg(rev) == "" {
		anchor.Branch = strings.TrimPrefix(rev, "origin/")
	}
	if anchor.Branch == "" && anchor.CommitSHA != "" {
		if headSHA, err := runWorkbenchGit(ctx, repoRoot, "rev-parse", "--verify", "HEAD^{commit}"); err == nil && strings.EqualFold(headSHA, anchor.CommitSHA) {
			if br, err := runWorkbenchGit(ctx, repoRoot, "symbolic-ref", "--short", "-q", "HEAD"); err == nil && br != "" {
				anchor.Branch = br
			}
		}
		if anchor.Branch == "" {
			if refs, err := runWorkbenchGit(ctx, repoRoot, "for-each-ref", "--points-at", anchor.CommitSHA, "--format=%(refname:short)", "refs/heads"); err == nil && refs != "" {
				lines := strings.Split(refs, "\n")
				sort.Strings(lines)
				for _, line := range lines {
					if trimmed := strings.TrimSpace(line); trimmed != "" {
						anchor.Branch = trimmed
						break
					}
				}
			}
		}
	}
	if tag, err := runWorkbenchGit(ctx, repoRoot, "describe", "--tags", "--exact-match", anchor.CommitSHA); err == nil && tag != "" {
		anchor.Tag = tag
	}
	return anchor
}

func diffNumstatBetweenRevs(ctx context.Context, repoRoot, baseSHA, candSHA string) ([]WorkbenchTouchedFile, int, int) {
	out, err := runWorkbenchGit(ctx, repoRoot, "diff", "--numstat", baseSHA+".."+candSHA)
	if err != nil || out == "" {
		return []WorkbenchTouchedFile{}, 0, 0
	}
	lines := strings.Split(out, "\n")
	files := make([]WorkbenchTouchedFile, 0, min(len(lines), maxWorkbenchFiles))
	totalAdd, totalDel := 0, 0
	for _, line := range lines {
		parts := strings.SplitN(line, "\t", 3)
		if len(parts) != 3 {
			continue
		}
		add, _ := strconv.Atoi(parts[0])
		del, _ := strconv.Atoi(parts[1])
		p := strings.TrimSpace(parts[2])
		if p == "" {
			continue
		}
		if idx := strings.Index(p, " => "); idx >= 0 {
			p = strings.Trim(strings.TrimSpace(p[idx+4:]), "}")
		}
		comp := manifold.ComponentIDForPath(p)
		cat := classifyWorkbenchFileCategory(p)
		files = append(files, WorkbenchTouchedFile{
			Path:        p,
			ComponentID: comp,
			Additions:   add,
			Deletions:   del,
			Category:    cat,
		})
		totalAdd += add
		totalDel += del
		if len(files) >= maxWorkbenchFiles {
			break
		}
	}
	sort.Slice(files, func(i, j int) bool {
		return files[i].Path < files[j].Path
	})
	return files, totalAdd, totalDel
}

func classifyWorkbenchFileCategory(filePath string) string {
	low := strings.ToLower(strings.TrimPrefix(filePath, "./"))
	base := path.Base(low)
	switch {
	case strings.HasPrefix(low, ".decapod/managed/specs/") && strings.HasSuffix(low, ".md"):
		return "living_spec"
	case strings.HasPrefix(low, ".decapod/"):
		return "governance"
	case strings.HasSuffix(low, ".sql") && (strings.Contains(low, "migration") || strings.Contains(low, "schema")):
		return "migration"
	case strings.HasSuffix(low, ".tf") || strings.HasSuffix(low, ".tfvars") || strings.HasSuffix(low, ".hcl") ||
		strings.HasPrefix(low, ".github/workflows/") || strings.HasPrefix(low, ".buildkite/") ||
		strings.HasPrefix(low, "k8s/") || strings.HasPrefix(low, "helm/") || strings.HasPrefix(low, "infra/") ||
		strings.HasPrefix(low, "terraform/") || base == "dockerfile" || strings.HasPrefix(base, "docker-compose"):
		return "iac"
	case strings.Contains(base, "_test.") || strings.Contains(base, ".test.") || strings.Contains(base, ".spec.") || strings.HasPrefix(low, "tests/"):
		return "test"
	case strings.HasSuffix(low, ".go") || strings.HasSuffix(low, ".rs") || strings.HasSuffix(low, ".js") ||
		strings.HasSuffix(low, ".mjs") || strings.HasSuffix(low, ".ts") || strings.HasSuffix(low, ".tsx") ||
		strings.HasSuffix(low, ".py") || strings.HasSuffix(low, ".css") || strings.HasSuffix(low, ".html"):
		return "source"
	default:
		return "other"
	}
}

func classifyMigrationSQL(filePath, compID, content string) WorkbenchMigrationFinding {
	if m := reBreakingSQLMigration.FindString(content); m != "" {
		return WorkbenchMigrationFinding{
			Path:           filePath,
			ComponentID:    compID,
			Classification: "breaking_wire_or_lock",
			Reason:         fmt.Sprintf("Detected destructive or table-locking DDL pattern (%s).", strings.TrimSpace(m)),
		}
	}
	return WorkbenchMigrationFinding{
		Path:           filePath,
		ComponentID:    compID,
		Classification: "additive_safe",
		Reason:         "No destructive DROP/TRUNCATE/LOCK/RENAME/NOT-NULL-alter DDL statements detected.",
	}
}

func computeTransitiveBlastRadius(seeds []string, edges []manifold.CodebaseDependencyEdge, maxHops int) (callers []string, callees []string) {
	seedSet := make(map[string]bool, len(seeds))
	for _, s := range seeds {
		seedSet[s] = true
	}
	inAdj := map[string][]string{}
	outAdj := map[string][]string{}
	for _, e := range edges {
		if e.From == "" || e.To == "" || e.From == e.To {
			continue
		}
		outAdj[e.From] = append(outAdj[e.From], e.To)
		inAdj[e.To] = append(inAdj[e.To], e.From)
	}
	bfs := func(adj map[string][]string) []string {
		visited := map[string]bool{}
		type node struct {
			id   string
			hop  int
		}
		q := make([]node, 0, len(seeds))
		for _, s := range seeds {
			visited[s] = true
			q = append(q, node{id: s, hop: 0})
		}
		found := map[string]bool{}
		for len(q) > 0 {
			cur := q[0]
			q = q[1:]
			if cur.hop >= maxHops {
				continue
			}
			for _, nxt := range adj[cur.id] {
				if visited[nxt] {
					continue
				}
				visited[nxt] = true
				if !seedSet[nxt] {
					found[nxt] = true
				}
				q = append(q, node{id: nxt, hop: cur.hop + 1})
			}
		}
		return sortedKeysBool(found)
	}
	return bfs(inAdj), bfs(outAdj)
}

func readCommittedFileAtRev(ctx context.Context, repoRoot, revSHA, relPath string) string {
	if revSHA == "" || relPath == "" {
		return ""
	}
	out, err := runWorkbenchGit(ctx, repoRoot, "show", revSHA+":"+relPath)
	if err != nil {
		return ""
	}
	if len(out) > maxWorkbenchSpecBytes {
		return out[:maxWorkbenchSpecBytes]
	}
	return out
}

func computeLivingSpecMaterialDiff(ctx context.Context, repoRoot, baseSHA, candSHA string, touched []WorkbenchTouchedFile) WorkbenchLivingSpecDiff {
	touchedMap := map[string]WorkbenchTouchedFile{}
	for _, tf := range touched {
		if tf.Category == "living_spec" {
			touchedMap[tf.Path] = tf
		}
	}
	listSpecPaths := func(sha string) []string {
		if sha == "" {
			return nil
		}
		out, err := runWorkbenchGit(ctx, repoRoot, "ls-tree", "-r", "--name-only", sha, "--", ".decapod/managed/specs")
		if err != nil || out == "" {
			return nil
		}
		var res []string
		for _, line := range strings.Split(out, "\n") {
			p := strings.TrimSpace(line)
			if strings.HasSuffix(strings.ToLower(p), ".md") {
				res = append(res, p)
			}
		}
		sort.Strings(res)
		return res
	}

	candPaths := listSpecPaths(candSHA)
	basePaths := listSpecPaths(baseSHA)

	hashAuthoredProse := func(sha string, paths []string) (string, map[string]string) {
		h := sha256.New()
		perFile := make(map[string]string, len(paths))
		for _, p := range paths {
			raw := readCommittedFileAtRev(ctx, repoRoot, sha, p)
			prose := stripGeneratedSpecBlocks(raw)
			fh := sha256.Sum256([]byte(prose))
			fhex := hex.EncodeToString(fh[:])
			perFile[p] = fhex
			_, _ = h.Write([]byte(p + "\n" + fhex + "\n"))
		}
		return "sha256:" + hex.EncodeToString(h.Sum(nil)), perFile
	}

	candHash, candFileHashes := hashAuthoredProse(candSHA, candPaths)
	baseHash := ""
	baseFileHashes := map[string]string{}
	if baseSHA != "" {
		baseHash, baseFileHashes = hashAuthoredProse(baseSHA, basePaths)
	}

	allPathSet := map[string]bool{}
	for _, p := range candPaths {
		allPathSet[p] = true
	}
	for _, p := range basePaths {
		allPathSet[p] = true
	}
	allPaths := sortedKeysBool(allPathSet)
	specFiles := make([]WorkbenchSpecFileDiff, 0, len(allPaths))
	anyTouched := false
	anyProseChanged := false
	for _, p := range allPaths {
		tf, wasTouched := touchedMap[p]
		proseDiff := baseSHA != "" && candFileHashes[p] != baseFileHashes[p]
		if wasTouched {
			anyTouched = true
		}
		if proseDiff {
			anyProseChanged = true
		}
		specFiles = append(specFiles, WorkbenchSpecFileDiff{
			Path:                 p,
			Changed:              wasTouched || proseDiff,
			MaterialProseChanged: proseDiff,
			Additions:            tf.Additions,
			Deletions:            tf.Deletions,
		})
	}

	materialChanged := baseSHA != "" && candHash != baseHash
	fingerprintOnlyRisk := anyTouched && !anyProseChanged && baseSHA != ""
	return WorkbenchLivingSpecDiff{
		SpecMaterialHash:     candHash,
		BaseSpecMaterialHash: baseHash,
		MaterialChanged:      materialChanged,
		FingerprintOnlyRisk:  fingerprintOnlyRisk,
		SpecFiles:            specFiles,
	}
}

func stripGeneratedSpecBlocks(markdown string) string {
	stripped := reGeneratedBlockStrip.ReplaceAllString(markdown, "")
	lines := strings.Split(stripped, "\n")
	out := make([]string, 0, len(lines))
	for _, ln := range lines {
		t := strings.TrimSpace(ln)
		if strings.HasPrefix(t, "<!-- decapod-") && strings.HasSuffix(t, "-->") {
			continue
		}
		out = append(out, strings.TrimRight(ln, " \t\r"))
	}
	return strings.TrimSpace(strings.Join(out, "\n"))
}

func readGovernanceWorkbenchData(ctx context.Context, repoRoot, candSHA string) (WorkbenchTrajectoryCoverage, string, string, string) {
	cov := WorkbenchTrajectoryCoverage{
		InspectedFiles:            []string{},
		ModifiedFiles:             []string{},
		ModifiedWithoutInspection: []string{},
		ShortcutRiskSignals:       []string{},
		UnresolvedAssumptions:     []string{},
	}
	raw := readCommittedFileAtRev(ctx, repoRoot, candSHA, ".decapod/governance.json")
	if raw == "" {
		return cov, "", "", ""
	}
	var doc map[string]any
	if err := json.Unmarshal([]byte(raw), &doc); err != nil {
		return cov, "", "", ""
	}
	sections, _ := doc["sections"].(map[string]any)
	if sections == nil {
		sections = doc
	}

	valStatus, valCandSHA, valReceiptID := "", "", ""
	if valSec, ok := sections["validation"].(map[string]any); ok {
		valStatus = strings.TrimSpace(asStringVal(valSec["status"]))
		valCandSHA = strings.ToLower(strings.TrimSpace(asStringVal(valSec["candidate_sha"])))
		if valCandSHA == "" {
			valCandSHA = strings.ToLower(strings.TrimSpace(asStringVal(valSec["head_sha"])))
		}
		valReceiptID = strings.TrimSpace(asStringVal(valSec["receipt_id"]))
	}

	if trajSec, ok := sections["trajectory"].(map[string]any); ok {
		cov.Observed = true
		cov.RunID = strings.TrimSpace(asStringVal(trajSec["run_id"]))
		cov.ProofStatus = strings.TrimSpace(asStringVal(trajSec["proof_status"]))
		cov.InspectedFiles = asStringSliceVal(trajSec["inspected_files"])
		cov.ModifiedFiles = asStringSliceVal(trajSec["modified_files"])
		cov.ShortcutRiskSignals = asStringSliceVal(trajSec["shortcut_risk_signals"])
		cov.UnresolvedAssumptions = asStringSliceVal(trajSec["unresolved_assumptions"])

		inspSet := make(map[string]bool, len(cov.InspectedFiles))
		for _, f := range cov.InspectedFiles {
			inspSet[f] = true
		}
		for _, mf := range cov.ModifiedFiles {
			if !inspSet[mf] {
				cov.ModifiedWithoutInspection = append(cov.ModifiedWithoutInspection, mf)
			}
		}
		sort.Strings(cov.ModifiedWithoutInspection)
	}
	return cov, valStatus, valCandSHA, valReceiptID
}

func buildWorkbenchProofChecklist(
	ctx context.Context,
	provider SnapshotProvider,
	repoID, candSHA, govValStatus, govCandSHA, govReceiptID string,
	livingSpecs WorkbenchLivingSpecDiff,
	migrations []WorkbenchMigrationFinding,
	trajCov WorkbenchTrajectoryCoverage,
	cbomWeak, secretSlots int,
) WorkbenchProofChecklist {
	cl := WorkbenchProofChecklist{
		Posture:             "unobserved",
		ReceiptID:           govReceiptID,
		ReceiptCandidateSHA: govCandSHA,
		Blockers:            []string{},
		CBOMWeakFindings:    cbomWeak,
		SecretKeySlotsCount: secretSlots,
		GrantsReadiness:     false,
	}

	var snap snapshot.Snapshot
	var hasSnap bool
	if mp, ok := provider.(MultiRepoProvider); ok {
		if s, found, err := mp.ReadRepositorySnapshot(ctx, repoID); err == nil && found {
			snap = s
			hasSnap = true
		}
	} else if provider != nil {
		if s, err := provider.ReadSnapshot(ctx); err == nil {
			snap = s
			hasSnap = true
		}
	}
	if hasSnap {
		vc := snap.ValidationConstellation
		if vc == nil {
			vc = snapshot.BuildValidationConstellation(&snap)
		}
		if vc != nil {
			tot := vc.Summary.RequiredTotal
			if tot == 0 {
				tot = vc.Summary.BindingsTotal
			}
			if tot > 0 {
				ver := vc.Summary.Applicable
				cl.ApplicableVerified = &ver
				cl.ApplicableTotal = &tot
			}
			cl.StaleCount = vc.Summary.Stale
			cl.WrongCandidateCount = vc.Summary.WrongCandidate
			cl.ContradictedCount = vc.Summary.Contradicted
			cl.MissingBindingCount = vc.Summary.MissingBinding
		}
	}

	if govCandSHA != "" && candSHA != "" && strings.EqualFold(govCandSHA, candSHA) {
		cl.CandidateMatch = true
	}

	switch {
	case cl.ContradictedCount > 0:
		cl.Posture = "blocked"
		cl.Blockers = append(cl.Blockers, "contradicted_proof_evidence")
	case cl.WrongCandidateCount > 0 || (govCandSHA != "" && !cl.CandidateMatch):
		cl.Posture = "stale_behind_head"
		cl.Blockers = append(cl.Blockers, "stale_receipt_behind_candidate")
	case cl.StaleCount > 0:
		cl.Posture = "stale_behind_head"
		cl.Blockers = append(cl.Blockers, "stale_proof_bindings")
	case cl.ApplicableTotal != nil && *cl.ApplicableTotal > 0 && cl.ApplicableVerified != nil && *cl.ApplicableVerified == *cl.ApplicableTotal && cl.CandidateMatch && strings.EqualFold(govValStatus, "passed"):
		cl.Posture = "exact_head_verified"
	case cl.ApplicableTotal == nil || *cl.ApplicableTotal == 0:
		cl.Posture = "unobserved"
		cl.Blockers = append(cl.Blockers, "unobserved_candidate_proofs")
	default:
		cl.Posture = "blocked"
		cl.Blockers = append(cl.Blockers, "incomplete_proof_denominator")
	}

	if livingSpecs.FingerprintOnlyRisk {
		cl.Blockers = append(cl.Blockers, "fingerprint_only_living_specs")
	}
	for _, mig := range migrations {
		if mig.Classification == "breaking_wire_or_lock" {
			cl.Blockers = append(cl.Blockers, "breaking_migration:"+mig.Path)
		}
	}
	if len(trajCov.UnresolvedAssumptions) > 0 {
		cl.Blockers = append(cl.Blockers, "unresolved_assumptions")
	}
	if len(trajCov.ShortcutRiskSignals) > 0 {
		cl.Blockers = append(cl.Blockers, "shortcut_risk_signals_present")
	}
	if cbomWeak > 0 {
		cl.Blockers = append(cl.Blockers, "weak_cbom_findings")
	}
	sort.Strings(cl.Blockers)
	return cl
}

func buildDispositionPreview(
	repoID string,
	cand, base WorkbenchRevisionAnchor,
	specMaterialHash, disposition string,
	checklist WorkbenchProofChecklist,
	remoteViewActive, amnionEnabled bool,
) WorkbenchDispositionPreview {
	material := strings.Join([]string{
		"darkmatter.pr_disposition_binding.v1",
		repoID,
		cand.CommitSHA,
		cand.TreeSHA,
		base.CommitSHA,
		cand.Branch,
		specMaterialHash,
		disposition,
	}, "|")
	sum := sha256.Sum256([]byte(material))

	blockedReasons := make([]string, 0)
	if remoteViewActive {
		blockedReasons = append(blockedReasons, "remote_view_read_only")
	}
	if !amnionEnabled {
		blockedReasons = append(blockedReasons, "local_amnion_unavailable")
	}
	if disposition == "Approve" {
		if checklist.Posture != "exact_head_verified" {
			blockedReasons = append(blockedReasons, "decapod_validate_candidate_proof_required")
		}
		blockedReasons = append(blockedReasons, checklist.Blockers...)
	}

	canSubmit := !remoteViewActive && amnionEnabled && (disposition != "Approve" || len(blockedReasons) == 0)

	return WorkbenchDispositionPreview{
		SupportedDispositions:   []string{"Approve", "RequestRevision", "Escalate"},
		SelectedDisposition:     disposition,
		BindingDigestSHA256:     "sha256:" + hex.EncodeToString(sum[:]),
		BoundCommitSHA:          cand.CommitSHA,
		BoundTreeSHA:            cand.TreeSHA,
		BoundBranch:             cand.Branch,
		BoundSpecMaterialHash:   specMaterialHash,
		ReadOnlyPreview:         true,
		RemoteViewReadOnly:      remoteViewActive,
		CanSubmitViaAmnion:      canSubmit,
		ApprovalBlockedReasons:  blockedReasons,
		BypassesDecapodValidate: false,
		GrantsReadiness:         false,
	}
}

func buildFixtureWorkbenchPR(started time.Time, disp string, remoteViewActive, amnionEnabled bool) WorkbenchPRResponse {
	ver := 4
	tot := 5
	cand := WorkbenchRevisionAnchor{
		RepoID:    "fixture",
		CommitSHA: "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa",
		TreeSHA:   "1111111111111111111111111111111111111111",
		HashAlg:   "sha1",
		Branch:    "agent/fixture/pr-review",
		Tag:       "",
		RefLabel:  "HEAD",
	}
	base := WorkbenchRevisionAnchor{
		RepoID:    "fixture",
		CommitSHA: "bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb",
		TreeSHA:   "2222222222222222222222222222222222222222",
		HashAlg:   "sha1",
		Branch:    "main",
		RefLabel:  "main",
	}
	livingSpecs := WorkbenchLivingSpecDiff{
		SpecMaterialHash:     "sha256:aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa",
		BaseSpecMaterialHash: "sha256:bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb",
		MaterialChanged:      true,
		FingerprintOnlyRisk:  false,
		SpecFiles: []WorkbenchSpecFileDiff{
			{Path: ".decapod/managed/specs/INTERFACES.md", Changed: true, MaterialProseChanged: true, Additions: 18, Deletions: 2},
		},
	}
	checklist := WorkbenchProofChecklist{
		ApplicableVerified:  &ver,
		ApplicableTotal:     &tot,
		Posture:             "stale_behind_head",
		CandidateMatch:      false,
		ReceiptID:           "val_fixture_stale",
		ReceiptCandidateSHA: base.CommitSHA,
		StaleCount:          1,
		Blockers:            []string{"stale_receipt_behind_candidate"},
		CBOMWeakFindings:    0,
		SecretKeySlotsCount: 1,
		GrantsReadiness:     false,
	}
	preview := buildDispositionPreview("fixture", cand, base, livingSpecs.SpecMaterialHash, disp, checklist, remoteViewActive, amnionEnabled)
	return WorkbenchPRResponse{
		SchemaVersion:      WorkbenchPRSchemaVersion,
		GeneratedAt:        time.Now().UTC().Format(time.RFC3339),
		ReadOnly:           true,
		GrantsReadiness:    false,
		RemoteViewReadOnly: remoteViewActive,
		AuthorityBoundary:  WorkbenchAuthorityBoundary,
		Repository:         "fixture",
		DiffStatus:         "fixture",
		BaseAnchor:         base,
		CandidateAnchor:    cand,
		BlastRadius: WorkbenchBlastRadius{
			TouchedFiles: []WorkbenchTouchedFile{
				{Path: "internal/server/workbench_handlers.go", ComponentID: "internal/server", Additions: 120, Deletions: 0, Category: "source"},
				{Path: "migrations/0042_add_review_index.sql", ComponentID: "migrations", Additions: 8, Deletions: 0, Category: "migration"},
				{Path: ".decapod/managed/specs/INTERFACES.md", ComponentID: ".decapod/managed/specs", Additions: 18, Deletions: 2, Category: "living_spec"},
			},
			TouchedComponents:  []string{".decapod/managed/specs", "internal/server", "migrations"},
			TransitiveCallers:  []string{"cmd/darkmatter"},
			TransitiveCallees:  []string{"internal/manifold", "internal/sdlc"},
			AffectedIaCStacks:  []string{".github/workflows/decapod-validate.yml"},
			AffectedMigrations: []WorkbenchMigrationFinding{{Path: "migrations/0042_add_review_index.sql", ComponentID: "migrations", Classification: "additive_safe", Reason: "Additive index creation only."}},
			TrajectoryCoverage: WorkbenchTrajectoryCoverage{
				RunID:                     "fixture_run_1",
				Observed:                  true,
				InspectedFiles:            []string{"internal/server/server.go", "internal/server/workbench_handlers.go"},
				ModifiedFiles:             []string{"internal/server/workbench_handlers.go", "migrations/0042_add_review_index.sql"},
				ModifiedWithoutInspection: []string{"migrations/0042_add_review_index.sql"},
				ProofStatus:               "partial",
				ShortcutRiskSignals:       []string{},
				UnresolvedAssumptions:     []string{"Verify exact candidate receipt before Approve"},
			},
			TotalAdditions:      146,
			TotalDeletions:      2,
			GraphCoverageStatus: "observed",
		},
		LivingSpecs:       livingSpecs,
		ProofChecklist:    checklist,
		ReviewDisposition: preview,
		ComputeMs:         float64(time.Since(started).Microseconds()) / 1000.0,
	}
}

func asStringVal(v any) string {
	if s, ok := v.(string); ok {
		return s
	}
	return ""
}

func asStringSliceVal(v any) []string {
	arr, ok := v.([]any)
	if !ok {
		return []string{}
	}
	out := make([]string, 0, len(arr))
	for _, item := range arr {
		if s, ok := item.(string); ok && strings.TrimSpace(s) != "" {
			out = append(out, strings.TrimSpace(s))
		}
	}
	sort.Strings(out)
	return out
}

func sortedKeysBool(m map[string]bool) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		if k != "" {
			out = append(out, k)
		}
	}
	sort.Strings(out)
	return out
}
