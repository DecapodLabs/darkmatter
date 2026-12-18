package manifold

import (
	"context"
	"errors"
	"fmt"
	"math"
	"sort"
	"strings"
	"sync"
	"time"
)

const (
	TemporalDesignSpaceSchemaVersion         = "darkmatter.temporal_design_space.v1"
	TemporalDefaultMaxCandidates             = 16
	TemporalEpistemicKind                    = "hypothetical_structural_perturbation_copy"
	TemporalParetoMetricRelativityDisclosure = DesignSpaceParetoGuardrail
)

var (
	ErrInvalidTemporalRevision = errors.New("invalid temporal design space revision")

	temporalCacheMu       sync.RWMutex
	temporalOverlayCache  = map[string]CodebaseOverlayResponse{}
	temporalOverlayOrder  []string
	temporalSensCache     = map[string]SensitivitySpectrumResult{}
	temporalSensOrder     []string
)

const maxTemporalAuxCacheEntries = 32

func getCachedTemporalOverlay(key string) (CodebaseOverlayResponse, bool) {
	temporalCacheMu.RLock()
	defer temporalCacheMu.RUnlock()
	v, ok := temporalOverlayCache[key]
	return v, ok
}

func putCachedTemporalOverlay(key string, ov CodebaseOverlayResponse) {
	temporalCacheMu.Lock()
	defer temporalCacheMu.Unlock()
	if _, exists := temporalOverlayCache[key]; !exists {
		if len(temporalOverlayOrder) >= maxTemporalAuxCacheEntries {
			evict := temporalOverlayOrder[0]
			temporalOverlayOrder = temporalOverlayOrder[1:]
			delete(temporalOverlayCache, evict)
		}
		temporalOverlayOrder = append(temporalOverlayOrder, key)
	}
	temporalOverlayCache[key] = ov
}

func getCachedTemporalSensitivity(key string) (SensitivitySpectrumResult, bool) {
	temporalCacheMu.RLock()
	defer temporalCacheMu.RUnlock()
	v, ok := temporalSensCache[key]
	return v, ok
}

func putCachedTemporalSensitivity(key string, spec SensitivitySpectrumResult) {
	temporalCacheMu.Lock()
	defer temporalCacheMu.Unlock()
	if _, exists := temporalSensCache[key]; !exists {
		if len(temporalSensOrder) >= maxTemporalAuxCacheEntries {
			evict := temporalSensOrder[0]
			temporalSensOrder = temporalSensOrder[1:]
			delete(temporalSensCache, evict)
		}
		temporalSensOrder = append(temporalSensOrder, key)
	}
	temporalSensCache[key] = spec
}

func ValidateTemporalRevParam(rev string) bool {
	s := strings.TrimSpace(rev)
	if s == "" || strings.EqualFold(s, "HEAD") || strings.EqualFold(s, "genesis") || strings.EqualFold(s, "anchor") {
		return true
	}
	return ValidateRevParam(s)
}

type TemporalDesignSpaceRequest struct {
	FromRev            string   `json:"from_rev,omitempty"`
	ToRev              string   `json:"to_rev,omitempty"`
	PinnedHeadSHA      string   `json:"pinned_head,omitempty"`
	Stratum            string   `json:"stratum,omitempty"`
	Objectives         []string `json:"objectives,omitempty"`
	SelectedObjectives []string `json:"selected_objectives,omitempty"`
	ScopeModuleIDs     []string `json:"scope_module_ids,omitempty"`
	MaxCandidates      int      `json:"max_candidates,omitempty"`
}

type TemporalEpochMeta struct {
	SHA       string `json:"sha"`
	ShortSHA  string `json:"short_sha"`
	TreeSHA   string `json:"tree_sha"`
	Timestamp string `json:"timestamp"`
	Author    string `json:"author"`
	Subject   string `json:"subject"`
	Index     int    `json:"index"`
	IsGenesis bool   `json:"is_genesis"`
	IsHead    bool   `json:"is_head"`
}

type TemporalEpochOption struct {
	Label     string `json:"label"`
	SHA       string `json:"sha"`
	ShortSHA  string `json:"short_sha"`
	Timestamp string `json:"timestamp"`
	Subject   string `json:"subject"`
	Index     int    `json:"index"`
}

type TemporalBaselineDelta struct {
	DeltaV                 int      `json:"delta_v"`
	DeltaEDir              int      `json:"delta_e_dir"`
	DeltaBeta0             int      `json:"delta_beta_0"`
	DeltaBeta1             int      `json:"delta_beta_1"`
	DeltaSCCCount          int      `json:"delta_scc_count"`
	DeltaSCCNodes          int      `json:"delta_scc_nodes"`
	DeltaSDPViolations     int      `json:"delta_sdp_violations"`
	DeltaReachabilityPairs int      `json:"delta_reachability_pairs"`
	DeltaHHIIn             *float64 `json:"delta_hhi_in"`
	DeltaMaxCBDir          float64  `json:"delta_max_cb_dir"`
}

type TemporalDriftSummary struct {
	FromCandidateCount           int `json:"from_candidate_count"`
	ToCandidateCount             int `json:"to_candidate_count"`
	FromParetoCount              int `json:"from_pareto_count"`
	ToParetoCount                int `json:"to_pareto_count"`
	MatchedBothCount             int `json:"matched_both_count"`
	OnlyAtFromCount              int `json:"only_at_from_count"`
	OnlyAtToCount                int `json:"only_at_to_count"`
	PersistedParetoOptimalCount  int `json:"persisted_pareto_optimal_count"`
	EnteredParetoFrontierCount   int `json:"entered_pareto_frontier_count"`
	ExitedParetoFrontierCount    int `json:"exited_pareto_frontier_count"`
	EmergedFragilityCliffCount   int `json:"emerged_fragility_cliff_count"`
	EmergedReboundTrapCount      int `json:"emerged_rebound_trap_count"`
}

type TemporalAlternativeDrift struct {
	CanonicalAlternativeID  string                     `json:"canonical_alternative_id"`
	CandidateIDFrom         string                     `json:"candidate_id_from,omitempty"`
	CandidateIDTo           string                     `json:"candidate_id_to,omitempty"`
	Label                   string                     `json:"label"`
	Op                      string                     `json:"op"`
	Perturbation            CounterfactualPerturbation `json:"perturbation"`
	Availability            string                     `json:"availability"`
	ParetoStatus            string                     `json:"pareto_status"`
	RankFrom                *int                       `json:"rank_from"`
	RankTo                  *int                       `json:"rank_to"`
	DeltaRank               *int                       `json:"delta_rank"`
	IsParetoFrom            bool                       `json:"is_pareto_from"`
	IsParetoTo              bool                       `json:"is_pareto_to"`
	ClassificationFrom      string                     `json:"classification_from,omitempty"`
	ClassificationTo        string                     `json:"classification_to,omitempty"`
	EmergedFragilityCliff   bool                       `json:"emerged_fragility_cliff"`
	EmergedReboundTrap      bool                       `json:"emerged_rebound_trap"`
	DeltaCoupling           *float64                   `json:"delta_coupling"`
	DeltaCycles             *float64                   `json:"delta_cycles"`
	DeltaConcentration      *float64                   `json:"delta_concentration"`
	DeltaInterfaceStability *float64                   `json:"delta_interface_stability"`
	DeltaGovernedWorkScope  *float64                   `json:"delta_governed_work_scope"`
	FromObjectives          map[string]*float64        `json:"from_objectives,omitempty"`
	ToObjectives            map[string]*float64        `json:"to_objectives,omitempty"`
	ObjectiveDeltas         map[string]*float64        `json:"objective_deltas,omitempty"`
}

type TemporalHazardTransition struct {
	CanonicalAlternativeID string                     `json:"canonical_alternative_id"`
	Label                  string                     `json:"label"`
	TargetKind             string                     `json:"target_kind"`
	HazardKind             string                     `json:"hazard_kind"`
	PreviousState          string                     `json:"previous_state"`
	CurrentState           string                     `json:"current_state"`
	ExtraSplitsFrom        int                        `json:"extra_splits_from"`
	ExtraSplitsTo          int                        `json:"extra_splits_to"`
	DeltaSDPNetFrom        int                        `json:"delta_sdp_net_from"`
	DeltaSDPNetTo          int                        `json:"delta_sdp_net_to"`
	SDPCascadeFrom         int                        `json:"sdp_cascade_from"`
	SDPCascadeTo           int                        `json:"sdp_cascade_to"`
	SCCSplitTo             bool                       `json:"scc_split_to"`
	Perturbation           CounterfactualPerturbation `json:"perturbation"`
	Detail                 string                     `json:"detail"`
}

type TemporalDesignSpaceBrief struct {
	Headline                         string   `json:"headline"`
	Summary                          string   `json:"summary"`
	FrontierShifts                   []string `json:"frontier_shifts"`
	HazardEmergence                  []string `json:"hazard_emergence"`
	ExplicitLimits                   []string `json:"explicit_limits"`
	ParetoMetricRelativityDisclosure string   `json:"pareto_metric_relativity_disclosure"`
	AuthorityBoundary                string   `json:"authority_boundary"`
}

type TemporalDesignSpaceReport struct {
	SchemaVersion                    string                       `json:"schema_version"`
	GeneratedAt                      string                       `json:"generated_at"`
	ReadOnly                         bool                         `json:"read_only"`
	Kind                             string                       `json:"kind"`
	MutatesRepository                bool                         `json:"mutates_repository"`
	ProvesRuntimeBehavior            bool                         `json:"proves_runtime_behavior"`
	ImpliesRuntimeCausality          bool                         `json:"implies_runtime_causality"`
	ImpliesFailureProbability        bool                         `json:"implies_failure_probability"`
	ImpliesGovernanceApproval        bool                         `json:"implies_governance_approval"`
	GovernanceAuthority              string                       `json:"governance_authority"`
	ParetoMetricRelativityDisclosure string                       `json:"pareto_metric_relativity_disclosure"`
	EpistemicContract                DesignSpaceEpistemicContract `json:"epistemic_contract"`
	Repository                       string                       `json:"repository"`
	RepoScope                        string                       `json:"repo_scope"`
	Stratum                          string                       `json:"stratum"`
	SelectedObjectives               []string                     `json:"selected_objectives"`
	OmittedObjectives                []string                     `json:"omitted_objectives"`
	ScopeModuleIDs                   []string                     `json:"scope_module_ids,omitempty"`
	MaxCandidates                    int                          `json:"max_candidates"`
	FromRev                          TemporalEpochMeta            `json:"from_rev"`
	ToRev                            TemporalEpochMeta            `json:"to_rev"`
	AutoSelectedFromRev              bool                         `json:"auto_selected_from_rev"`
	AvailableEpochs                  []TemporalEpochOption        `json:"available_epochs,omitempty"`
	BaselineDelta                    TemporalBaselineDelta        `json:"baseline_delta"`
	Summary                          TemporalDriftSummary         `json:"summary"`
	PersistedParetoOptimal           []string                     `json:"persisted_pareto_optimal"`
	EnteredParetoFrontier            []string                     `json:"entered_pareto_frontier"`
	ExitedParetoFrontier             []string                     `json:"exited_pareto_frontier"`
	EmergedFragilityCliffs           []TemporalHazardTransition   `json:"emerged_fragility_cliffs"`
	EmergedReboundTraps              []TemporalHazardTransition   `json:"emerged_rebound_traps"`
	Alternatives                     []TemporalAlternativeDrift   `json:"alternatives"`
	FromDesignSpace                  DesignSpaceResult            `json:"from_design_space"`
	ToDesignSpace                    DesignSpaceResult            `json:"to_design_space"`
	Brief                            TemporalDesignSpaceBrief     `json:"brief"`
	ComputeMs                        float64                      `json:"compute_ms"`
}

func resolveTemporalObjectives(req TemporalDesignSpaceRequest) ([]string, []string, error) {
	var raw []string
	switch {
	case req.Objectives != nil && req.SelectedObjectives != nil:
		a, _, errA := ValidateSelectedObjectives(req.Objectives)
		if errA != nil {
			return nil, nil, errA
		}
		b, _, errB := ValidateSelectedObjectives(req.SelectedObjectives)
		if errB != nil {
			return nil, nil, errB
		}
		if len(a) != len(b) {
			return nil, nil, fmt.Errorf("%w: conflicting objectives and selected_objectives parameters", ErrInvalidObjectives)
		}
		for i := range a {
			if a[i] != b[i] {
				return nil, nil, fmt.Errorf("%w: conflicting objectives and selected_objectives parameters", ErrInvalidObjectives)
			}
		}
		raw = req.Objectives
	case req.Objectives != nil:
		raw = req.Objectives
	case req.SelectedObjectives != nil:
		raw = req.SelectedObjectives
	}
	return ValidateSelectedObjectives(raw)
}

func resolveTemporalCommitEntry(
	ctx context.Context,
	gr *gitRunner,
	sp *commitSpineCache,
	ref string,
	fieldName string,
) (CodebaseCommitEntry, error) {
	r := strings.TrimSpace(ref)
	if r == "" || strings.EqualFold(r, "HEAD") {
		if len(sp.AllCommits) == 0 {
			return CodebaseCommitEntry{}, fmt.Errorf("%w: repository has no commits", ErrInvalidTemporalRevision)
		}
		return sp.AllCommits[len(sp.AllCommits)-1], nil
	}
	if strings.EqualFold(r, "genesis") || strings.EqualFold(r, "anchor") {
		if len(sp.AllCommits) == 0 {
			return CodebaseCommitEntry{}, fmt.Errorf("%w: repository has no commits", ErrInvalidTemporalRevision)
		}
		return sp.AllCommits[0], nil
	}
	if !ValidateRevParam(r) {
		return CodebaseCommitEntry{}, fmt.Errorf("%w: invalid %s %q", ErrInvalidTemporalRevision, fieldName, ref)
	}
	if idx, ok := sp.IndexBySHA[r]; ok {
		return sp.AllCommits[idx], nil
	}
	fullSHA, vErr := resolveHistoryPin(ctx, gr, r, sp.PinnedHeadSHA)
	if vErr != nil {
		return CodebaseCommitEntry{}, fmt.Errorf("%w: %s %q does not resolve to an observed commit", ErrInvalidTemporalRevision, fieldName, ref)
	}
	if idx, ok := sp.IndexBySHA[fullSHA]; ok {
		return sp.AllCommits[idx], nil
	}
	metaOut, mErr := gr.run(ctx, "show", "-s", "--pretty=format:%H\x1f%T\x1f%P\x1f%cI\x1f%an\x1f%s", fullSHA)
	if mErr != nil {
		return CodebaseCommitEntry{}, fmt.Errorf("%w: unable to read %s %q", ErrInvalidTemporalRevision, fieldName, ref)
	}
	parts := strings.SplitN(strings.TrimSpace(string(metaOut)), "\x1f", 6)
	if len(parts) < 6 {
		return CodebaseCommitEntry{}, fmt.Errorf("%w: malformed commit metadata for %s %q", ErrInvalidTemporalRevision, fieldName, ref)
	}
	parent := ""
	if pf := strings.Fields(parts[2]); len(pf) > 0 {
		parent = pf[0]
	}
	subj := strings.TrimSpace(parts[5])
	return CodebaseCommitEntry{
		Index:     -1,
		SHA:       strings.TrimSpace(parts[0]),
		ShortSHA:  shortSHA(strings.TrimSpace(parts[0])),
		TreeSHA:   strings.TrimSpace(parts[1]),
		ParentSHA: parent,
		Timestamp: strings.TrimSpace(parts[3]),
		Author:    strings.TrimSpace(parts[4]),
		Subject:   subj,
		PRNumber:  parsePRNumber(subj),
	}, nil
}

func selectAutoEarlierAnchor(ctx context.Context, gr *gitRunner, sp *commitSpineCache, toCommit CodebaseCommitEntry) (CodebaseCommitEntry, error) {
	if toCommit.Index > 0 && toCommit.Index < len(sp.AllCommits) {
		var pickIdx int
		if toCommit.Index <= 6 {
			pickIdx = 0
		} else {
			pickIdx = toCommit.Index / 2
		}

		for idx := pickIdx; idx >= 0; idx-- {
			if sp.AllCommits[idx].TreeSHA != toCommit.TreeSHA {
				return sp.AllCommits[idx], nil
			}
		}
		return sp.AllCommits[0], nil
	}

	out, err := gr.run(ctx, "rev-list", "--first-parent", "-n", "32", toCommit.SHA)
	if err == nil {
		lines := strings.Fields(strings.TrimSpace(string(out)))
		if len(lines) >= 2 {
			pick := len(lines) / 2
			if len(lines) <= 6 {
				pick = len(lines) - 1
			}
			if pick < 1 {
				pick = 1
			}
			if c, rErr := resolveTemporalCommitEntry(ctx, gr, sp, lines[pick], "from_rev"); rErr == nil {
				return c, nil
			}
		}
	}
	return toCommit, nil
}

func buildAvailableEpochOptions(sp *commitSpineCache, toCommit CodebaseCommitEntry) []TemporalEpochOption {
	if sp == nil || len(sp.AllCommits) < 2 {
		return nil
	}
	toIdx := toCommit.Index
	if toIdx < 0 || toIdx >= len(sp.AllCommits) {
		toIdx = len(sp.AllCommits) - 1
	}
	if toIdx <= 0 {
		return nil
	}

	type candidateEpoch struct {
		idx   int
		label string
	}
	raw := []candidateEpoch{
		{idx: 0, label: "Genesis"},
		{idx: toIdx / 4, label: "Early (25%)"},
		{idx: toIdx / 2, label: "Midpoint (50%)"},
		{idx: (3 * toIdx) / 4, label: "Recent (75%)"},
	}
	if toIdx > 10 {
		raw = append(raw, candidateEpoch{idx: toIdx - 10, label: "-10 Commits"})
	}
	raw = append(raw, candidateEpoch{idx: toIdx - 1, label: "Parent (-1)"})

	seen := make(map[string]bool, len(raw))
	out := make([]TemporalEpochOption, 0, len(raw))
	for _, ce := range raw {
		if ce.idx < 0 || ce.idx >= toIdx {
			continue
		}
		c := sp.AllCommits[ce.idx]
		if seen[c.SHA] {
			continue
		}
		seen[c.SHA] = true
		out = append(out, TemporalEpochOption{
			Label:     fmt.Sprintf("%s · %s", ce.label, c.ShortSHA),
			SHA:       c.SHA,
			ShortSHA:  c.ShortSHA,
			Timestamp: c.Timestamp,
			Subject:   c.Subject,
			Index:     c.Index,
		})
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Index != out[j].Index {
			return out[i].Index < out[j].Index
		}
		return out[i].SHA < out[j].SHA
	})
	return out
}

func buildCodebaseSnapshotAtRev(
	ctx context.Context,
	gr *gitRunner,
	sp *commitSpineCache,
	commit CodebaseCommitEntry,
) (CodebaseMeshResponse, error) {
	snap, cacheHit, err := buildPureTreeMesh(ctx, gr, sp.RepoName, commit.SHA, commit.TreeSHA)
	if err != nil {
		return CodebaseMeshResponse{}, err
	}
	comps := make([]CodebaseComponentNode, len(snap.Components))
	copy(comps, snap.Components)
	edges := make([]CodebaseDependencyEdge, len(snap.Edges))
	copy(edges, snap.Edges)

	return CodebaseMeshResponse{
		SchemaVersion:    CodebaseMeshSchemaVersion,
		ExtractorVersion: CodebaseExtractorVersion,
		GeneratedAt:      time.Now().UTC().Format(time.RFC3339),
		ReadOnly:         true,
		Repository:       sp.RepoName,
		RepoScope:        sp.RepoName,
		DefaultBranch:    sp.DefaultBranch,
		Anchor:           sp.Anchor,
		Revision: CodebaseRevisionMeta{
			SHA:                commit.SHA,
			ShortSHA:           commit.ShortSHA,
			TreeSHA:            commit.TreeSHA,
			ParentSHA:          commit.ParentSHA,
			Timestamp:          commit.Timestamp,
			Author:             commit.Author,
			Subject:            commit.Subject,
			PRNumber:           commit.PRNumber,
			Index:              commit.Index,
			GovernedCount:      len(sp.AllCommits),
			IsGenesis:          commit.SHA == sp.Anchor.AnchorSHA,
			IsHead:             commit.SHA == sp.PinnedHeadSHA,
			HistoricalReadOnly: commit.SHA != sp.PinnedHeadSHA,
		},
		Components: comps,
		Edges:      edges,
		Coverage:   snap.Coverage,
		CacheHit:   cacheHit,
	}, nil
}

func epochMetaFromCommit(c CodebaseCommitEntry, sp *commitSpineCache) TemporalEpochMeta {
	isGenesis := c.IsGenesis
	isHead := c.IsHead
	if sp != nil {
		isGenesis = c.SHA == sp.Anchor.AnchorSHA
		isHead = c.SHA == sp.PinnedHeadSHA
	}
	return TemporalEpochMeta{
		SHA:       c.SHA,
		ShortSHA:  c.ShortSHA,
		TreeSHA:   c.TreeSHA,
		Timestamp: c.Timestamp,
		Author:    c.Author,
		Subject:   c.Subject,
		Index:     c.Index,
		IsGenesis: isGenesis,
		IsHead:    isHead,
	}
}

func epochMetaFromDesignSpace(ds DesignSpaceResult) TemporalEpochMeta {
	return TemporalEpochMeta{
		SHA:      ds.Rev,
		ShortSHA: shortSHA(ds.Rev),
		TreeSHA:  ds.TreeSHA,
		Index:    -1,
	}
}

func filterSensitivityByScope(spec SensitivitySpectrumResult, scopeModuleIDs []string, mesh CodebaseMeshResponse, stratum string) SensitivitySpectrumResult {
	if len(scopeModuleIDs) == 0 {
		return spec
	}
	g := BuildStratumGraph(mesh.Components, mesh.Edges, stratum)
	scopeSet := make(map[string]bool, len(scopeModuleIDs))
	for _, raw := range scopeModuleIDs {
		if resolved := resolveObservedNodeID(g, raw); resolved != "" {
			scopeSet[resolved] = true
		}
	}
	filteredEdges := make([]SensitivityEntry, 0, len(spec.EdgeSensitivities))
	var edgeSummary SensitivityClassificationCounts
	for _, e := range spec.EdgeSensitivities {
		if scopeSet[e.From] || scopeSet[e.To] {
			filteredEdges = append(filteredEdges, e)
			edgeSummary.add(e.Classification)
		}
	}
	filteredMods := make([]SensitivityEntry, 0, len(spec.ModuleSensitivities))
	var modSummary SensitivityClassificationCounts
	for _, m := range spec.ModuleSensitivities {
		if scopeSet[m.ModuleID] {
			filteredMods = append(filteredMods, m)
			modSummary.add(m.Classification)
		}
	}
	out := spec
	out.EdgeSensitivities = filteredEdges
	out.ModuleSensitivities = filteredMods
	out.EvaluatedEdgesCount = len(filteredEdges)
	out.EvaluatedModulesCount = len(filteredMods)
	out.EdgeSummary = edgeSummary
	out.ModuleSummary = modSummary
	return out
}

func EvaluateTemporalDesignSpaceDrift(
	ctx context.Context,
	repoPath string,
	req TemporalDesignSpaceRequest,
) (*TemporalDesignSpaceReport, error) {
	t0 := time.Now()
	if ctx == nil {
		ctx = context.Background()
	}
	if strings.TrimSpace(repoPath) == "" {
		return nil, fmt.Errorf("%w: repository path is required", ErrInvalidDesignSpaceRequest)
	}
	stratum, err := normalizeDesignSpaceStratum(req.Stratum)
	if err != nil {
		return nil, err
	}
	selectedObjectives, _, err := resolveTemporalObjectives(req)
	if err != nil {
		return nil, err
	}
	maxCandidates := req.MaxCandidates
	if maxCandidates == 0 {
		maxCandidates = TemporalDefaultMaxCandidates
	}
	if maxCandidates < 0 || maxCandidates > MaxDesignSpaceCandidates {
		return nil, fmt.Errorf("%w: max_candidates %d out of bounds [1..%d]", ErrInvalidDesignSpaceRequest, req.MaxCandidates, MaxDesignSpaceCandidates)
	}
	if !ValidateTemporalRevParam(req.FromRev) {
		return nil, fmt.Errorf("%w: invalid from_rev %q", ErrInvalidTemporalRevision, req.FromRev)
	}
	if !ValidateTemporalRevParam(req.ToRev) {
		return nil, fmt.Errorf("%w: invalid to_rev %q", ErrInvalidTemporalRevision, req.ToRev)
	}
	if strings.TrimSpace(req.PinnedHeadSHA) != "" && !ValidateRevParam(req.PinnedHeadSHA) {
		return nil, fmt.Errorf("%w: invalid pinned_head %q", ErrInvalidTemporalRevision, req.PinnedHeadSHA)
	}

	sp, err := loadCommitSpine(ctx, repoPath, req.PinnedHeadSHA)
	if err != nil {
		return nil, err
	}
	gr := newGitRunner(repoPath)

	toRevRaw := strings.TrimSpace(req.ToRev)
	if toRevRaw == "" {
		toRevRaw = "HEAD"
	}
	toCommit, err := resolveTemporalCommitEntry(ctx, gr, sp, toRevRaw, "to_rev")
	if err != nil {
		return nil, err
	}

	autoSelectedFrom := strings.TrimSpace(req.FromRev) == ""
	var fromCommit CodebaseCommitEntry
	if autoSelectedFrom {
		fromCommit, err = selectAutoEarlierAnchor(ctx, gr, sp, toCommit)
		if err != nil {
			return nil, err
		}
	} else {
		fromCommit, err = resolveTemporalCommitEntry(ctx, gr, sp, req.FromRev, "from_rev")
		if err != nil {
			return nil, err
		}
	}

	scopeIDs := dedupSortedTrim(req.ScopeModuleIDs)
	dsOpts := CodebaseDesignSpaceOptions{
		Stratum:            stratum,
		SelectedObjectives: selectedObjectives,
		ScopeModuleIDs:     scopeIDs,
		MaxCandidates:      maxCandidates,
	}

	type epochEval struct {
		mesh CodebaseMeshResponse
		ds   DesignSpaceResult
		sens SensitivitySpectrumResult
		err  error
	}

	evalEpoch := func(commit CodebaseCommitEntry) epochEval {
		var (
			mesh    CodebaseMeshResponse
			mErr    error
			overlay *CodebaseOverlayResponse
		)
		ovKey := sp.RepoName + "|" + commit.SHA + "|" + commit.TreeSHA
		var ioWG sync.WaitGroup
		ioWG.Add(2)
		go func() {
			defer ioWG.Done()
			mesh, mErr = buildCodebaseSnapshotAtRev(ctx, gr, sp, commit)
		}()
		go func() {
			defer ioWG.Done()
			if hit, ok := getCachedTemporalOverlay(ovKey); ok {
				cp := hit
				overlay = &cp
				return
			}
			if ov, oErr := BuildCodebaseGovernanceOverlay(ctx, repoPath, commit.SHA, req.PinnedHeadSHA); oErr == nil {
				putCachedTemporalOverlay(ovKey, ov)
				cp := ov
				overlay = &cp
			}
		}()
		ioWG.Wait()
		if mErr != nil {
			return epochEval{err: mErr}
		}

		var (
			ds   DesignSpaceResult
			dErr error
			sens SensitivitySpectrumResult
			sErr error
		)
		sensKey := sp.RepoName + "|" + commit.TreeSHA + "|" + stratum
		var evalWG sync.WaitGroup
		evalWG.Add(2)
		go func() {
			defer evalWG.Done()
			ds, dErr = EvaluateArchitecturalDesignSpace(mesh, overlay, dsOpts)
		}()
		go func() {
			defer evalWG.Done()
			if hit, ok := getCachedTemporalSensitivity(sensKey); ok {
				sens = hit
			} else {
				sens, sErr = EvaluateSensitivitySpectrumWithBounds(mesh, stratum, MaxSensitivityEdges, MaxSensitivityModules)
				if sErr == nil {
					putCachedTemporalSensitivity(sensKey, sens)
				}
			}
			if sErr == nil && len(scopeIDs) > 0 {
				sens = filterSensitivityByScope(sens, scopeIDs, mesh, stratum)
			}
		}()
		evalWG.Wait()
		if dErr != nil {
			return epochEval{err: dErr}
		}
		if sErr != nil {
			return epochEval{err: sErr}
		}
		return epochEval{mesh: mesh, ds: ds, sens: sens}
	}

	var fromRes, toRes epochEval
	if fromCommit.TreeSHA == toCommit.TreeSHA && fromCommit.SHA == toCommit.SHA {
		fromRes = evalEpoch(fromCommit)
		toRes = fromRes
	} else {
		var wg sync.WaitGroup
		wg.Add(2)
		go func() {
			defer wg.Done()
			fromRes = evalEpoch(fromCommit)
		}()
		go func() {
			defer wg.Done()
			toRes = evalEpoch(toCommit)
		}()
		wg.Wait()
	}
	if fromRes.err != nil {
		return nil, fromRes.err
	}
	if toRes.err != nil {
		return nil, toRes.err
	}

	report := ComputeTemporalDesignSpaceDrift(fromRes.ds, toRes.ds, &fromRes.sens, &toRes.sens)
	report.ScopeModuleIDs = scopeIDs
	report.MaxCandidates = maxCandidates
	report.FromRev = epochMetaFromCommit(fromCommit, sp)
	report.ToRev = epochMetaFromCommit(toCommit, sp)
	report.AutoSelectedFromRev = autoSelectedFrom
	report.AvailableEpochs = buildAvailableEpochOptions(sp, toCommit)
	report.Brief = buildTemporalDesignSpaceBrief(report, fromRes.mesh.Coverage, toRes.mesh.Coverage)
	report.ComputeMs = math.Round(float64(time.Since(t0).Microseconds())/10.0) / 100.0
	return &report, nil
}

func isFragilityCliffCandidate(c DesignSpaceCandidate) bool {
	return c.Classification == SensitivityClassFragilityCliff || c.ExtraSplits > 0 || c.DeltaBeta0 > 0
}

func isReboundTrapCandidate(c DesignSpaceCandidate) bool {
	return c.Classification == SensitivityClassReboundTrap ||
		c.Objectives.InterfaceStability.SDPCreatedByCascadeCount > 0 ||
		c.Objectives.DependencyCycles.SCCSplitDetected ||
		c.Objectives.InterfaceStability.DeltaSDPNet > 0
}

func isFragilityCliffSensitivity(e SensitivityEntry) bool {
	return e.Classification == SensitivityClassFragilityCliff || e.ExtraSplits > 0 || e.DeltaBeta0 > 0
}

func isReboundTrapSensitivity(e SensitivityEntry) bool {
	return e.Classification == SensitivityClassReboundTrap ||
		e.SDPCreatedByCascade > 0 ||
		e.SCCSplitDetected ||
		e.DeltaSDPNet > 0
}

func canonicalIDForSensitivityEntry(e SensitivityEntry) (string, CounterfactualPerturbation, string) {
	if e.TargetKind == "module" || e.Op == "isolate_module" {
		mod := strings.TrimSpace(e.ModuleID)
		if mod == "" {
			mod = strings.TrimSpace(e.TargetID)
		}
		p := CounterfactualPerturbation{Op: "isolate_module", ModuleID: mod}
		return CanonicalAlternativeID(p), p, fmt.Sprintf("Isolate %s", mod)
	}
	p := CounterfactualPerturbation{Op: "omit_edge", From: strings.TrimSpace(e.From), To: strings.TrimSpace(e.To)}
	return CanonicalAlternativeID(p), p, fmt.Sprintf("Omit %s -> %s", p.From, p.To)
}

func intPtr(v int) *int {
	cp := v
	return &cp
}

func diffObjectiveFloat(fromCand, toCand DesignSpaceCandidate, obj string) *float64 {
	vf, okF := candidateObjectiveValue(fromCand, obj)
	vt, okT := candidateObjectiveValue(toCand, obj)
	if !okF || !okT {
		return nil
	}
	return floatPtr(vt - vf)
}

func paretoStatusOrder(status string) int {
	switch status {
	case "entered_pareto_frontier":
		return 0
	case "persisted_pareto_optimal":
		return 1
	case "exited_pareto_frontier":
		return 2
	case "emerged_dominated":
		return 3
	case "remained_dominated":
		return 4
	default:
		return 5
	}
}

func ComputeTemporalDesignSpaceDrift(
	fromRes DesignSpaceResult,
	toRes DesignSpaceResult,
	fromSens *SensitivitySpectrumResult,
	toSens *SensitivitySpectrumResult,
) TemporalDesignSpaceReport {
	t0 := time.Now()

	selectedObjectives := append([]string(nil), toRes.SelectedObjectives...)
	if len(selectedObjectives) == 0 {
		selectedObjectives = append([]string(nil), fromRes.SelectedObjectives...)
	}
	if len(selectedObjectives) == 0 {
		selectedObjectives = append([]string(nil), DefaultDesignSpaceObjectives...)
	}
	omittedObjectives := append([]string(nil), toRes.OmittedObjectives...)
	if len(omittedObjectives) == 0 {
		_, omitted, err := ValidateSelectedObjectives(selectedObjectives)
		if err == nil {
			omittedObjectives = omitted
		}
	}

	stratum := toRes.Stratum
	if stratum == "" {
		stratum = fromRes.Stratum
	}
	if stratum == "" {
		stratum = "code_graph"
	}

	fromByCanon := make(map[string]DesignSpaceCandidate, len(fromRes.Candidates))
	for _, c := range fromRes.Candidates {
		cid := CanonicalAlternativeID(c.Perturbation)
		if cid == "" {
			cid = c.CandidateID
		}
		if _, exists := fromByCanon[cid]; !exists {
			fromByCanon[cid] = c
		}
	}
	toByCanon := make(map[string]DesignSpaceCandidate, len(toRes.Candidates))
	for _, c := range toRes.Candidates {
		cid := CanonicalAlternativeID(c.Perturbation)
		if cid == "" {
			cid = c.CandidateID
		}
		if _, exists := toByCanon[cid]; !exists {
			toByCanon[cid] = c
		}
	}

	fromSensByCanon := make(map[string]SensitivityEntry)
	if fromSens != nil {
		for _, e := range fromSens.EdgeSensitivities {
			cid, _, _ := canonicalIDForSensitivityEntry(e)
			fromSensByCanon[cid] = e
		}
		for _, m := range fromSens.ModuleSensitivities {
			cid, _, _ := canonicalIDForSensitivityEntry(m)
			fromSensByCanon[cid] = m
		}
	}
	toSensByCanon := make(map[string]SensitivityEntry)
	if toSens != nil {
		for _, e := range toSens.EdgeSensitivities {
			cid, _, _ := canonicalIDForSensitivityEntry(e)
			toSensByCanon[cid] = e
		}
		for _, m := range toSens.ModuleSensitivities {
			cid, _, _ := canonicalIDForSensitivityEntry(m)
			toSensByCanon[cid] = m
		}
	}

	allCanonSet := make(map[string]bool, len(fromByCanon)+len(toByCanon))
	for cid := range fromByCanon {
		allCanonSet[cid] = true
	}
	for cid := range toByCanon {
		allCanonSet[cid] = true
	}
	allCanonIDs := sortedBoolKeys(allCanonSet)

	persisted := make([]string, 0)
	entered := make([]string, 0)
	exited := make([]string, 0)
	cliffsByCanon := make(map[string]TemporalHazardTransition)
	trapsByCanon := make(map[string]TemporalHazardTransition)
	alternatives := make([]TemporalAlternativeDrift, 0, len(allCanonIDs))

	var summary TemporalDriftSummary
	summary.FromCandidateCount = len(fromRes.Candidates)
	summary.ToCandidateCount = len(toRes.Candidates)
	for _, c := range fromRes.Candidates {
		if c.IsParetoOptimal || c.ParetoRank == 1 {
			summary.FromParetoCount++
		}
	}
	for _, c := range toRes.Candidates {
		if c.IsParetoOptimal || c.ParetoRank == 1 {
			summary.ToParetoCount++
		}
	}

	allObjSpecs := AllowedDesignSpaceObjectives()

	for _, cid := range allCanonIDs {
		cf, hasFrom := fromByCanon[cid]
		ct, hasTo := toByCanon[cid]

		var availability string
		switch {
		case hasFrom && hasTo:
			availability = "matched_both"
			summary.MatchedBothCount++
		case hasFrom:
			availability = "only_at_from"
			summary.OnlyAtFromCount++
		default:
			availability = "only_at_to"
			summary.OnlyAtToCount++
		}

		isParetoFrom := hasFrom && (cf.IsParetoOptimal || cf.ParetoRank == 1)
		isParetoTo := hasTo && (ct.IsParetoOptimal || ct.ParetoRank == 1)

		var rankFrom, rankTo, deltaRank *int
		if hasFrom && cf.ParetoRank > 0 {
			rankFrom = intPtr(cf.ParetoRank)
		}
		if hasTo && ct.ParetoRank > 0 {
			rankTo = intPtr(ct.ParetoRank)
		}
		if rankFrom != nil && rankTo != nil {
			deltaRank = intPtr(*rankTo - *rankFrom)
		}

		var paretoStatus string
		switch {
		case isParetoFrom && isParetoTo:
			paretoStatus = "persisted_pareto_optimal"
			persisted = append(persisted, cid)
		case !isParetoFrom && isParetoTo:
			paretoStatus = "entered_pareto_frontier"
			entered = append(entered, cid)
		case isParetoFrom && !isParetoTo:
			paretoStatus = "exited_pareto_frontier"
			exited = append(exited, cid)
		case availability == "only_at_to":
			paretoStatus = "emerged_dominated"
		case availability == "only_at_from":
			paretoStatus = "retired_dominated"
		default:
			paretoStatus = "remained_dominated"
		}

		sf, hasSensFrom := fromSensByCanon[cid]
		fromIsCliff := (hasFrom && isFragilityCliffCandidate(cf)) || (hasSensFrom && isFragilityCliffSensitivity(sf))
		fromIsTrap := (hasFrom && isReboundTrapCandidate(cf)) || (hasSensFrom && isReboundTrapSensitivity(sf))

		st, hasSensTo := toSensByCanon[cid]
		toIsCliff := (hasTo && isFragilityCliffCandidate(ct)) || (hasSensTo && isFragilityCliffSensitivity(st))
		toIsTrap := (hasTo && isReboundTrapCandidate(ct)) || (hasSensTo && isReboundTrapSensitivity(st))

		emergedCliff := toIsCliff && !fromIsCliff
		emergedTrap := toIsTrap && !fromIsTrap

		primary := ct
		if !hasTo {
			primary = cf
		}

		alt := TemporalAlternativeDrift{
			CanonicalAlternativeID: cid,
			CandidateIDFrom:        cf.CandidateID,
			CandidateIDTo:          ct.CandidateID,
			Label:                  primary.Label,
			Op:                     primary.Perturbation.Op,
			Perturbation:           primary.Perturbation,
			Availability:           availability,
			ParetoStatus:           paretoStatus,
			RankFrom:               rankFrom,
			RankTo:                 rankTo,
			DeltaRank:              deltaRank,
			IsParetoFrom:           isParetoFrom,
			IsParetoTo:             isParetoTo,
			ClassificationFrom:     cf.Classification,
			ClassificationTo:       ct.Classification,
			EmergedFragilityCliff:  emergedCliff,
			EmergedReboundTrap:     emergedTrap,
		}

		if hasFrom {
			alt.FromObjectives = cloneObjectiveVector(cf.ObjectiveVector, cf.Objectives)
		}
		if hasTo {
			alt.ToObjectives = cloneObjectiveVector(ct.ObjectiveVector, ct.Objectives)
		}
		if hasFrom && hasTo {
			alt.DeltaCoupling = diffObjectiveFloat(cf, ct, "delta_reachability_pairs")
			alt.DeltaCycles = diffObjectiveFloat(cf, ct, "after_scc_nodes")
			alt.DeltaConcentration = diffObjectiveFloat(cf, ct, "after_hhi_in")
			alt.DeltaInterfaceStability = diffObjectiveFloat(cf, ct, "after_sdp_violations")
			alt.DeltaGovernedWorkScope = diffObjectiveFloat(cf, ct, "affected_modules_count")

			deltas := make(map[string]*float64, len(allObjSpecs))
			for _, spec := range allObjSpecs {
				deltas[spec.ID] = diffObjectiveFloat(cf, ct, spec.ID)
			}
			alt.ObjectiveDeltas = deltas
		}

		if emergedCliff && hasTo {
			prevState := "absent"
			extraFrom := 0
			if hasFrom {
				prevState = cf.Classification
				extraFrom = cf.ExtraSplits
			} else if hasSensFrom {
				prevState = sf.Classification
				extraFrom = sf.ExtraSplits
			}
			tKind := targetKindForOp(ct.Perturbation.Op)
			cliffsByCanon[cid] = TemporalHazardTransition{
				CanonicalAlternativeID: cid,
				Label:                  ct.Label,
				TargetKind:             tKind,
				HazardKind:             SensitivityClassFragilityCliff,
				PreviousState:          prevState,
				CurrentState:           SensitivityClassFragilityCliff,
				ExtraSplitsFrom:        extraFrom,
				ExtraSplitsTo:          ct.ExtraSplits,
				DeltaSDPNetFrom:        cf.Objectives.InterfaceStability.DeltaSDPNet,
				DeltaSDPNetTo:          ct.Objectives.InterfaceStability.DeltaSDPNet,
				SDPCascadeFrom:         cf.Objectives.InterfaceStability.SDPCreatedByCascadeCount,
				SDPCascadeTo:           ct.Objectives.InterfaceStability.SDPCreatedByCascadeCount,
				SCCSplitTo:             ct.Objectives.DependencyCycles.SCCSplitDetected,
				Perturbation:           ct.Perturbation,
				Detail: fmt.Sprintf("%s transitioned from %s to fragility_cliff (extra_splits: %d -> %d, delta_beta_0=%+d).",
					ct.Label, prevState, extraFrom, ct.ExtraSplits, ct.DeltaBeta0),
			}
		}

		if emergedTrap && hasTo {
			prevState := "absent"
			sdpNetFrom := 0
			sdpCascFrom := 0
			if hasFrom {
				prevState = cf.Classification
				sdpNetFrom = cf.Objectives.InterfaceStability.DeltaSDPNet
				sdpCascFrom = cf.Objectives.InterfaceStability.SDPCreatedByCascadeCount
			} else if hasSensFrom {
				prevState = sf.Classification
				sdpNetFrom = sf.DeltaSDPNet
				sdpCascFrom = sf.SDPCreatedByCascade
			}
			tKind := targetKindForOp(ct.Perturbation.Op)
			trapsByCanon[cid] = TemporalHazardTransition{
				CanonicalAlternativeID: cid,
				Label:                  ct.Label,
				TargetKind:             tKind,
				HazardKind:             SensitivityClassReboundTrap,
				PreviousState:          prevState,
				CurrentState:           SensitivityClassReboundTrap,
				ExtraSplitsFrom:        cf.ExtraSplits,
				ExtraSplitsTo:          ct.ExtraSplits,
				DeltaSDPNetFrom:        sdpNetFrom,
				DeltaSDPNetTo:          ct.Objectives.InterfaceStability.DeltaSDPNet,
				SDPCascadeFrom:         sdpCascFrom,
				SDPCascadeTo:           ct.Objectives.InterfaceStability.SDPCreatedByCascadeCount,
				SCCSplitTo:             ct.Objectives.DependencyCycles.SCCSplitDetected,
				Perturbation:           ct.Perturbation,
				Detail: fmt.Sprintf("%s transitioned from %s to rebound_trap (delta_sdp_net=%+d, cascade_created=%d, scc_split=%v).",
					ct.Label, prevState, ct.Objectives.InterfaceStability.DeltaSDPNet, ct.Objectives.InterfaceStability.SDPCreatedByCascadeCount, ct.Objectives.DependencyCycles.SCCSplitDetected),
			}
		}

		alternatives = append(alternatives, alt)
	}

	if toSens != nil {
		scanSensEntry := func(te SensitivityEntry) {
			cid, pert, label := canonicalIDForSensitivityEntry(te)
			pert.Stratum = stratum
			fe, hadFrom := fromSensByCanon[cid]

			fromCliff := hadFrom && isFragilityCliffSensitivity(fe)
			toCliff := isFragilityCliffSensitivity(te)
			if toCliff && !fromCliff {
				if _, exists := cliffsByCanon[cid]; !exists {
					prevState := "absent"
					extraFrom := 0
					if hadFrom {
						prevState = fe.Classification
						extraFrom = fe.ExtraSplits
					}
					cliffsByCanon[cid] = TemporalHazardTransition{
						CanonicalAlternativeID: cid,
						Label:                  label,
						TargetKind:             te.TargetKind,
						HazardKind:             SensitivityClassFragilityCliff,
						PreviousState:          prevState,
						CurrentState:           SensitivityClassFragilityCliff,
						ExtraSplitsFrom:        extraFrom,
						ExtraSplitsTo:          te.ExtraSplits,
						DeltaSDPNetFrom:        fe.DeltaSDPNet,
						DeltaSDPNetTo:          te.DeltaSDPNet,
						SDPCascadeFrom:         fe.SDPCreatedByCascade,
						SDPCascadeTo:           te.SDPCreatedByCascade,
						SCCSplitTo:             te.SCCSplitDetected,
						Perturbation:           pert,
						Detail: fmt.Sprintf("%s transitioned from %s to fragility_cliff (extra_splits: %d -> %d, delta_beta_0=%+d).",
							label, prevState, extraFrom, te.ExtraSplits, te.DeltaBeta0),
					}
				}
			}

			fromTrap := hadFrom && isReboundTrapSensitivity(fe)
			toTrap := isReboundTrapSensitivity(te)
			if toTrap && !fromTrap {
				if _, exists := trapsByCanon[cid]; !exists {
					prevState := "absent"
					sdpNetFrom := 0
					sdpCascFrom := 0
					if hadFrom {
						prevState = fe.Classification
						sdpNetFrom = fe.DeltaSDPNet
						sdpCascFrom = fe.SDPCreatedByCascade
					}
					trapsByCanon[cid] = TemporalHazardTransition{
						CanonicalAlternativeID: cid,
						Label:                  label,
						TargetKind:             te.TargetKind,
						HazardKind:             SensitivityClassReboundTrap,
						PreviousState:          prevState,
						CurrentState:           SensitivityClassReboundTrap,
						ExtraSplitsFrom:        fe.ExtraSplits,
						ExtraSplitsTo:          te.ExtraSplits,
						DeltaSDPNetFrom:        sdpNetFrom,
						DeltaSDPNetTo:          te.DeltaSDPNet,
						SDPCascadeFrom:         sdpCascFrom,
						SDPCascadeTo:           te.SDPCreatedByCascade,
						SCCSplitTo:             te.SCCSplitDetected,
						Perturbation:           pert,
						Detail: fmt.Sprintf("%s transitioned from %s to rebound_trap (delta_sdp_net=%+d, cascade_created=%d, scc_split=%v).",
							label, prevState, te.DeltaSDPNet, te.SDPCreatedByCascade, te.SCCSplitDetected),
					}
				}
			}
		}
		for _, e := range toSens.EdgeSensitivities {
			scanSensEntry(e)
		}
		for _, m := range toSens.ModuleSensitivities {
			scanSensEntry(m)
		}
	}

	sort.Strings(persisted)
	sort.Strings(entered)
	sort.Strings(exited)

	emergedCliffs := make([]TemporalHazardTransition, 0, len(cliffsByCanon))
	for _, h := range cliffsByCanon {
		emergedCliffs = append(emergedCliffs, h)
	}
	sort.Slice(emergedCliffs, func(i, j int) bool {
		return emergedCliffs[i].CanonicalAlternativeID < emergedCliffs[j].CanonicalAlternativeID
	})

	emergedTraps := make([]TemporalHazardTransition, 0, len(trapsByCanon))
	for _, h := range trapsByCanon {
		emergedTraps = append(emergedTraps, h)
	}
	sort.Slice(emergedTraps, func(i, j int) bool {
		return emergedTraps[i].CanonicalAlternativeID < emergedTraps[j].CanonicalAlternativeID
	})

	sort.Slice(alternatives, func(i, j int) bool {
		oi := paretoStatusOrder(alternatives[i].ParetoStatus)
		oj := paretoStatusOrder(alternatives[j].ParetoStatus)
		if oi != oj {
			return oi < oj
		}
		if alternatives[i].EmergedFragilityCliff != alternatives[j].EmergedFragilityCliff {
			return alternatives[i].EmergedFragilityCliff
		}
		if alternatives[i].EmergedReboundTrap != alternatives[j].EmergedReboundTrap {
			return alternatives[i].EmergedReboundTrap
		}
		ri := math.MaxInt
		if alternatives[i].RankTo != nil {
			ri = *alternatives[i].RankTo
		}
		rj := math.MaxInt
		if alternatives[j].RankTo != nil {
			rj = *alternatives[j].RankTo
		}
		if ri != rj {
			return ri < rj
		}
		return alternatives[i].CanonicalAlternativeID < alternatives[j].CanonicalAlternativeID
	})

	summary.PersistedParetoOptimalCount = len(persisted)
	summary.EnteredParetoFrontierCount = len(entered)
	summary.ExitedParetoFrontierCount = len(exited)
	summary.EmergedFragilityCliffCount = len(emergedCliffs)
	summary.EmergedReboundTrapCount = len(emergedTraps)

	baseDelta := TemporalBaselineDelta{
		DeltaV:                 toRes.Baseline.V - fromRes.Baseline.V,
		DeltaEDir:              toRes.Baseline.EDir - fromRes.Baseline.EDir,
		DeltaBeta0:             toRes.Baseline.Beta0 - fromRes.Baseline.Beta0,
		DeltaBeta1:             toRes.Baseline.Beta1 - fromRes.Baseline.Beta1,
		DeltaSCCCount:          toRes.Baseline.SCCCount - fromRes.Baseline.SCCCount,
		DeltaSCCNodes:          toRes.Baseline.SCCNodes - fromRes.Baseline.SCCNodes,
		DeltaSDPViolations:     toRes.Baseline.SDPViolations - fromRes.Baseline.SDPViolations,
		DeltaReachabilityPairs: toRes.Baseline.ReachabilityPairs - fromRes.Baseline.ReachabilityPairs,
		DeltaHHIIn:             diffFloatPtr(toRes.Baseline.HHIIn, fromRes.Baseline.HHIIn),
		DeltaMaxCBDir:          round6(toRes.Baseline.MaxCBDir - fromRes.Baseline.MaxCBDir),
	}

	contract := DesignSpaceEpistemicContract{
		EpistemicClass:            TemporalEpistemicKind,
		ParetoGuardrail:           TemporalParetoMetricRelativityDisclosure,
		MutatesRepository:         false,
		ImpliesRuntimeCausality:   false,
		ImpliesFailureProbability: false,
		ImpliesGovernanceApproval: false,
		GovernanceAuthority:       DesignSpaceGovernanceAuthority,
		SelectedObjectives:        selectedObjectives,
		OmittedObjectives:         omittedObjectives,
	}

	repoName := toRes.Repository
	if repoName == "" {
		repoName = fromRes.Repository
	}
	repoScope := toRes.RepoScope
	if repoScope == "" {
		repoScope = fromRes.RepoScope
	}
	maxCap := toRes.MaxCandidatesCap
	if maxCap <= 0 {
		maxCap = TemporalDefaultMaxCandidates
	}

	report := TemporalDesignSpaceReport{
		SchemaVersion:                    TemporalDesignSpaceSchemaVersion,
		GeneratedAt:                      time.Now().UTC().Format(time.RFC3339),
		ReadOnly:                         true,
		Kind:                             TemporalEpistemicKind,
		MutatesRepository:                false,
		ProvesRuntimeBehavior:            false,
		ImpliesRuntimeCausality:          false,
		ImpliesFailureProbability:        false,
		ImpliesGovernanceApproval:        false,
		GovernanceAuthority:              DesignSpaceGovernanceAuthority,
		ParetoMetricRelativityDisclosure: TemporalParetoMetricRelativityDisclosure,
		EpistemicContract:                contract,
		Repository:                       repoName,
		RepoScope:                        repoScope,
		Stratum:                          stratum,
		SelectedObjectives:               selectedObjectives,
		OmittedObjectives:                omittedObjectives,
		MaxCandidates:                    maxCap,
		FromRev:                          epochMetaFromDesignSpace(fromRes),
		ToRev:                            epochMetaFromDesignSpace(toRes),
		BaselineDelta:                    baseDelta,
		Summary:                          summary,
		PersistedParetoOptimal:           persisted,
		EnteredParetoFrontier:            entered,
		ExitedParetoFrontier:             exited,
		EmergedFragilityCliffs:           emergedCliffs,
		EmergedReboundTraps:              emergedTraps,
		Alternatives:                     alternatives,
		FromDesignSpace:                  fromRes,
		ToDesignSpace:                    toRes,
		ComputeMs:                        math.Round(float64(time.Since(t0).Microseconds())/10.0) / 100.0,
	}
	report.Brief = buildTemporalDesignSpaceBrief(report, CodebaseCoverageDisclosure{}, CodebaseCoverageDisclosure{})
	return report
}

func targetKindForOp(op string) string {
	switch strings.ToLower(strings.TrimSpace(op)) {
	case "isolate_module":
		return "module"
	case "sever_cut_set":
		return "cut_set"
	default:
		return "edge"
	}
}

func cloneObjectiveVector(vec map[string]*float64, families CandidateObjectiveFamilies) map[string]*float64 {
	if vec == nil {
		return buildObjectiveVector(families)
	}
	out := make(map[string]*float64, len(vec))
	for k, v := range vec {
		if v == nil {
			out[k] = nil
		} else {
			out[k] = floatPtr(*v)
		}
	}
	return out
}

func buildTemporalDesignSpaceBrief(
	report TemporalDesignSpaceReport,
	fromCov CodebaseCoverageDisclosure,
	toCov CodebaseCoverageDisclosure,
) TemporalDesignSpaceBrief {
	fromShort := report.FromRev.ShortSHA
	if fromShort == "" {
		fromShort = shortSHA(report.FromRev.SHA)
	}
	toShort := report.ToRev.ShortSHA
	if toShort == "" {
		toShort = shortSHA(report.ToRev.SHA)
	}

	headline := fmt.Sprintf(
		"Temporal Pareto Drift (%s %s -> %s, %s): %d persisted, %d entered, %d exited Rank-1; %d emerged fragility cliff(s), %d emerged rebound trap(s)",
		report.Repository,
		fromShort,
		toShort,
		report.Stratum,
		report.Summary.PersistedParetoOptimalCount,
		report.Summary.EnteredParetoFrontierCount,
		report.Summary.ExitedParetoFrontierCount,
		report.Summary.EmergedFragilityCliffCount,
		report.Summary.EmergedReboundTrapCount,
	)

	summary := fmt.Sprintf(
		"Between %s and %s, observed %s topology shifted by V %+d, E_dir %+d, Beta-1 %+d, SCC nodes %+d, and SDP violations %+d. Across selected objectives [%s], Rank-1 Pareto membership changed from %d to %d alternatives (%d persisted, %d entered, %d exited). All temporal drift evaluations run strictly on isolated hypothetical copies with zero repository mutation and zero runtime proof.",
		fromShort,
		toShort,
		report.Stratum,
		report.BaselineDelta.DeltaV,
		report.BaselineDelta.DeltaEDir,
		report.BaselineDelta.DeltaBeta1,
		report.BaselineDelta.DeltaSCCNodes,
		report.BaselineDelta.DeltaSDPViolations,
		strings.Join(report.SelectedObjectives, ", "),
		report.Summary.FromParetoCount,
		report.Summary.ToParetoCount,
		report.Summary.PersistedParetoOptimalCount,
		report.Summary.EnteredParetoFrontierCount,
		report.Summary.ExitedParetoFrontierCount,
	)

	shifts := make([]string, 0, 8)
	for _, alt := range report.Alternatives {
		if len(shifts) >= 6 {
			break
		}
		switch alt.ParetoStatus {
		case "entered_pareto_frontier":
			if alt.Availability == "matched_both" && alt.RankFrom != nil {
				shifts = append(shifts, fmt.Sprintf("Entered Rank-1: %s rose from Rank %d to Rank 1 (delta_cycles=%s, delta_sdp=%s, delta_scope=%s).",
					alt.Label, *alt.RankFrom, formatSignedOptFloat(alt.DeltaCycles), formatSignedOptFloat(alt.DeltaInterfaceStability), formatSignedOptFloat(alt.DeltaGovernedWorkScope)))
			} else {
				shifts = append(shifts, fmt.Sprintf("Entered Rank-1: %s newly appeared on the %s Pareto frontier.", alt.Label, toShort))
			}
		case "exited_pareto_frontier":
			if alt.Availability == "matched_both" && alt.RankTo != nil {
				shifts = append(shifts, fmt.Sprintf("Exited Rank-1: %s dropped from Rank 1 to Rank %d (delta_cycles=%s, delta_sdp=%s, delta_scope=%s).",
					alt.Label, *alt.RankTo, formatSignedOptFloat(alt.DeltaCycles), formatSignedOptFloat(alt.DeltaInterfaceStability), formatSignedOptFloat(alt.DeltaGovernedWorkScope)))
			} else {
				shifts = append(shifts, fmt.Sprintf("Exited Rank-1: %s was Rank-1 at %s and is no longer present or enumerated at %s.", alt.Label, fromShort, toShort))
			}
		case "persisted_pareto_optimal":
			shifts = append(shifts, fmt.Sprintf("Persisted Rank-1: %s remained non-dominated at both %s and %s (delta_cycles=%s, delta_sdp=%s, delta_scope=%s).",
				alt.Label, fromShort, toShort, formatSignedOptFloat(alt.DeltaCycles), formatSignedOptFloat(alt.DeltaInterfaceStability), formatSignedOptFloat(alt.DeltaGovernedWorkScope)))
		}
	}

	hazards := make([]string, 0, 8)
	for _, c := range report.EmergedFragilityCliffs {
		if len(hazards) >= 4 {
			break
		}
		hazards = append(hazards, "Emerged Fragility Cliff: "+c.Detail)
	}
	for _, tr := range report.EmergedReboundTraps {
		if len(hazards) >= 8 {
			break
		}
		hazards = append(hazards, "Emerged Rebound Trap: "+tr.Detail)
	}

	limits := []string{
		TemporalParetoMetricRelativityDisclosure,
		"Hypothetical copy boundary: kind=hypothetical_structural_perturbation_copy, mutates_repository=false, proves_runtime_behavior=false, governance_authority=none.",
		fmt.Sprintf("Candidate evaluation is strictly subtractive and bounded at %d candidates per epoch; omitted objectives (%s) were excluded from Pareto dominance.",
			report.MaxCandidates, strings.Join(report.OmittedObjectives, ", ")),
		DesignSpaceAuthorityBoundary,
	}
	if fromCov.TotalTreeEntries > 0 || toCov.TotalTreeEntries > 0 {
		limits = append(limits, fmt.Sprintf("Static extraction coverage: %s analyzed %d/%d tree entries; %s analyzed %d/%d tree entries. Dynamic runtime dispatch is never inferred.",
			fromShort, fromCov.AnalyzedSourceFiles, fromCov.TotalTreeEntries,
			toShort, toCov.AnalyzedSourceFiles, toCov.TotalTreeEntries))
	}

	return TemporalDesignSpaceBrief{
		Headline:                         headline,
		Summary:                          summary,
		FrontierShifts:                   shifts,
		HazardEmergence:                  hazards,
		ExplicitLimits:                   limits,
		ParetoMetricRelativityDisclosure: TemporalParetoMetricRelativityDisclosure,
		AuthorityBoundary:                DesignSpaceAuthorityBoundary,
	}
}

func formatSignedOptFloat(v *float64) string {
	if v == nil {
		return "n/a"
	}
	val := *v
	if math.Abs(val-math.Round(val)) <= 1e-6 {
		return fmt.Sprintf("%+d", int(math.Round(val)))
	}
	return fmt.Sprintf("%+.4f", val)
}
