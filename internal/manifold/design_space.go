package manifold

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"math"
	"sort"
	"strings"
	"time"
)

const (
	DesignSpaceSchemaVersion         = "darkmatter.design_space.v1"
	SensitivitySpectrumSchemaVersion = "darkmatter.sensitivity_spectrum.v1"

	MaxDesignSpaceCandidates = 24
	MaxSensitivityEdges      = 64
	MaxSensitivityModules    = 32
	MinSelectedObjectives    = 2
	MaxSelectedObjectives    = 6
	ParetoFloatTolerance     = 1e-9

	DesignSpaceEpistemicClass       = "hypothetical_design_space_exploration_copy"
	DesignSpaceGovernanceAuthority  = "none"
	DesignSpaceParetoGuardrail      = "Pareto frontier reflects strict non-dominance solely across the explicitly selected structural metrics; it does NOT represent an objectively optimal software architecture, runtime reliability, or implementation cost."
	DesignSpaceAuthorityBoundary    = "Darkmatter architectural design space exploration and sensitivity spectra evaluate strictly subtractive perturbations on isolated copies; they NEVER mutate the repository, NEVER imply runtime causality or failure probability, and NEVER constitute Decapod governance approval."
	SensitivityMagnitudeDisclosure  = "sensitivity_magnitude is a normalized [0,1] non-authoritative L1 weighted count of structural shifts (3*extra_splits + 2*|delta_scc_nodes| + 2*sdp_created_by_cascade + 2*scc_split + 1.5*|delta_sdp_net| + |delta_beta_1| + 0.25*|delta_reachability_pairs| + 4*|delta_hhi_in| + 4*|delta_max_cb_dir|) intended solely for terrain scalar rendering; it is NOT a failure probability, runtime causality score, or architectural quality grade."

	SensitivityClassFragilityCliff      = "fragility_cliff"
	SensitivityClassReboundTrap         = "rebound_trap"
	SensitivityClassSuperLinearLeverage = "super_linear_leverage"
	SensitivityClassImprovement         = "improvement"
	SensitivityClassNeutralOrLocal      = "neutral_or_local"
)

var (
	ErrInvalidDesignSpaceRequest = errors.New("invalid architectural design space request")
	ErrInvalidObjectives         = errors.New("invalid pareto objective selection")
)

var DefaultDesignSpaceObjectives = []string{
	"after_scc_nodes",
	"after_sdp_violations",
	"after_hhi_in",
	"affected_modules_count",
}

type DesignSpaceObjectiveSpec struct {
	ID          string `json:"id"`
	Label       string `json:"label"`
	Family      string `json:"family"`
	Direction   string `json:"direction"`
	Units       string `json:"units"`
	Description string `json:"description"`
}

func AllowedDesignSpaceObjectives() []DesignSpaceObjectiveSpec {
	return []DesignSpaceObjectiveSpec{
		{
			ID:          "after_scc_nodes",
			Label:       "SCC Nodes After Cut",
			Family:      "dependency_cycles",
			Direction:   "minimize",
			Units:       "modules",
			Description: "Total modules remaining inside non-trivial strongly connected components (|C| >= 2) after the hypothetical cut.",
		},
		{
			ID:          "after_beta_1",
			Label:       "Cyclomatic Rank (Beta-1) After Cut",
			Family:      "dependency_cycles",
			Direction:   "minimize",
			Units:       "independent cycles",
			Description: "Undirected 1-skeleton first Betti number (|E_undir| - |V| + beta_0) after the hypothetical cut.",
		},
		{
			ID:          "after_sdp_violations",
			Label:       "SDP Violations After Cut",
			Family:      "interface_stability",
			Direction:   "minimize",
			Units:       "edges",
			Description: "Total Stable Dependencies Principle violations (I(u) < I(v)) remaining after the hypothetical cut.",
		},
		{
			ID:          "after_hhi_in",
			Label:       "In-Degree Concentration (HHI_in) After Cut",
			Family:      "structural_concentration",
			Direction:   "minimize",
			Units:       "concentration [0,1]",
			Description: "Herfindahl-Hirschman concentration index over incoming module dependency shares after the hypothetical cut (null when e_dir == 0).",
		},
		{
			ID:          "after_max_cb_dir",
			Label:       "Peak Directed Betweenness (max C_B^dir) After Cut",
			Family:      "structural_concentration",
			Direction:   "minimize",
			Units:       "normalized share [0,1]",
			Description: "Maximum directed Brandes shortest-path betweenness centrality across modules after the hypothetical cut.",
		},
		{
			ID:          "delta_reachability_pairs",
			Label:       "Directed Reachability Pairs Delta",
			Family:      "coupling",
			Direction:   "minimize",
			Units:       "ordered pairs delta",
			Description: "Net change in ordered directed reachable module pairs (more negative indicates greater transitive decoupling).",
		},
		{
			ID:          "affected_modules_count",
			Label:       "Affected Modules Scope",
			Family:      "governed_work_scope",
			Direction:   "minimize",
			Units:       "modules",
			Description: "Exact count of distinct modules touched by cut endpoints plus direct 1-hop incoming dependents in the observed stratum.",
		},
		{
			ID:          "affected_unproven_count",
			Label:       "Affected Unproven/Stale Modules",
			Family:      "governed_work_scope",
			Direction:   "minimize",
			Units:       "modules",
			Description: "Exact count of affected modules classified as observed_unproven or proven_stale in the 4-Reality Discrepancy Tensor.",
		},
		{
			ID:          "cut_edges_count",
			Label:       "Severed Directed Edges",
			Family:      "governed_work_scope",
			Direction:   "minimize",
			Units:       "edges",
			Description: "Exact number of observed directed edges severed by the hypothetical perturbation.",
		},
	}
}

var allowedObjectiveMap = func() map[string]DesignSpaceObjectiveSpec {
	list := AllowedDesignSpaceObjectives()
	m := make(map[string]DesignSpaceObjectiveSpec, len(list))
	for _, spec := range list {
		m[spec.ID] = spec
	}
	return m
}()

func ValidateSelectedObjectives(raw []string) ([]string, []string, error) {
	var selected []string
	if raw == nil {
		selected = append([]string(nil), DefaultDesignSpaceObjectives...)
	} else {
		if len(raw) < MinSelectedObjectives || len(raw) > MaxSelectedObjectives {
			return nil, nil, fmt.Errorf("%w: selected_objectives must contain between %d and %d objectives (got %d)",
				ErrInvalidObjectives, MinSelectedObjectives, MaxSelectedObjectives, len(raw))
		}
		seen := make(map[string]bool, len(raw))
		selected = make([]string, 0, len(raw))
		for _, item := range raw {
			id := strings.ToLower(strings.TrimSpace(item))
			if _, ok := allowedObjectiveMap[id]; !ok {
				return nil, nil, fmt.Errorf("%w: unknown objective %q", ErrInvalidObjectives, item)
			}
			if seen[id] {
				return nil, nil, fmt.Errorf("%w: duplicate objective %q", ErrInvalidObjectives, id)
			}
			seen[id] = true
			selected = append(selected, id)
		}
	}

	selectedSet := make(map[string]bool, len(selected))
	for _, id := range selected {
		selectedSet[id] = true
	}
	omitted := make([]string, 0, len(allowedObjectiveMap)-len(selected))
	for _, spec := range AllowedDesignSpaceObjectives() {
		if !selectedSet[spec.ID] {
			omitted = append(omitted, spec.ID)
		}
	}
	return selected, omitted, nil
}

func normalizeDesignSpaceStratum(raw string) (string, error) {
	st := strings.ToLower(strings.TrimSpace(raw))
	if st == "" {
		return "code_graph", nil
	}
	if st != "code_graph" && st != "full_graph" {
		return "", fmt.Errorf("%w: invalid stratum %q (must be code_graph or full_graph)", ErrInvalidDesignSpaceRequest, raw)
	}
	return st, nil
}

type DesignSpaceBaselineSnapshot struct {
	V                 int      `json:"v"`
	EDir              int      `json:"e_dir"`
	EUndir            int      `json:"e_undir"`
	Beta0             int      `json:"beta_0"`
	Beta1             int      `json:"beta_1"`
	SCCCount          int      `json:"scc_count"`
	SCCNodes          int      `json:"scc_nodes"`
	SDPViolations     int      `json:"sdp_violations"`
	ReachabilityPairs int      `json:"reachability_pairs"`
	HHIIn             *float64 `json:"hhi_in"`
	MaxCBDir          float64  `json:"max_cb_dir"`
	ObservedUnproven  int      `json:"observed_unproven"`
	ProvenStale       int      `json:"proven_stale"`
}

func computeHHIInAndMaxCBDir(g StratumGraph) (*float64, float64) {
	n := len(g.Nodes)
	eDir := len(g.Edges)
	var hhiIn *float64
	if eDir > 0 {
		sumIn := float64(eDir)
		sumSq := 0.0
		for i := 0; i < n; i++ {
			share := float64(len(g.InAdj[i])) / sumIn
			sumSq += share * share
		}
		hhiIn = floatPtr(sumSq)
	}
	cbDir := computeBrandesBetweenness(n, g.OutAdj, true)
	maxCBDir := 0.0
	for _, v := range cbDir {
		r := round6(v)
		if r > maxCBDir {
			maxCBDir = r
		}
	}
	return hhiIn, maxCBDir
}

func subtractStratumEdges(before StratumGraph, removed []StratumEdge) StratumGraph {
	if len(removed) == 0 {
		return before
	}
	type dirPair struct{ from, to string }
	remSet := make(map[dirPair]bool, len(removed))
	for _, e := range removed {
		remSet[dirPair{from: e.From, to: e.To}] = true
	}
	n := len(before.Nodes)
	outAdj := make([][]int, n)
	inAdj := make([][]int, n)
	undirAdj := make([][]int, n)
	type idxPair struct{ a, b int }
	undirSeen := make(map[idxPair]bool, len(before.Edges))
	keptEdges := make([]StratumEdge, 0, len(before.Edges))
	for _, e := range before.Edges {
		if remSet[dirPair{from: e.From, to: e.To}] {
			continue
		}
		keptEdges = append(keptEdges, e)
		u := before.IdxOf[e.From]
		v := before.IdxOf[e.To]
		outAdj[u] = append(outAdj[u], v)
		inAdj[v] = append(inAdj[v], u)
		a, b := u, v
		if a > b {
			a, b = b, a
		}
		pk := idxPair{a: a, b: b}
		if !undirSeen[pk] {
			undirSeen[pk] = true
			undirAdj[a] = append(undirAdj[a], b)
			undirAdj[b] = append(undirAdj[b], a)
		}
	}
	for i := 0; i < n; i++ {
		sort.Ints(outAdj[i])
		sort.Ints(inAdj[i])
		sort.Ints(undirAdj[i])
	}
	return StratumGraph{
		Stratum:  before.Stratum,
		Nodes:    before.Nodes,
		NodeByID: before.NodeByID,
		Edges:    keptEdges,
		OutAdj:   outAdj,
		InAdj:    inAdj,
		UndirAdj: undirAdj,
		IdxOf:    before.IdxOf,
	}
}

func classifySensitivity(extraSplits, sdpCreatedByCascade int, sccSplitDetected bool, deltaSDPNet, deltaSCCNodes int) string {
	if extraSplits > 0 {
		return SensitivityClassFragilityCliff
	}
	if sdpCreatedByCascade > 0 || sccSplitDetected {
		return SensitivityClassReboundTrap
	}
	if deltaSDPNet <= -2 || (deltaSCCNodes < 0 && extraSplits == 0 && sdpCreatedByCascade == 0) {
		return SensitivityClassSuperLinearLeverage
	}
	if deltaSDPNet < 0 && extraSplits == 0 && sdpCreatedByCascade == 0 {
		return SensitivityClassImprovement
	}
	return SensitivityClassNeutralOrLocal
}

func computeRawSensitivityL1(
	extraSplits int,
	deltaBeta1 int,
	deltaSCCNodes int,
	sccSplitDetected bool,
	deltaSDPNet int,
	sdpCreatedByCascade int,
	deltaReachabilityPairs int,
	deltaHHIIn *float64,
	deltaMaxCBDir float64,
) float64 {
	absDeltaHHI := 0.0
	if deltaHHIIn != nil {
		absDeltaHHI = math.Abs(*deltaHHIIn)
	}
	sccSplitTerm := 0.0
	if sccSplitDetected {
		sccSplitTerm = 2.0
	}
	raw := 3.0*float64(extraSplits) +
		2.0*math.Abs(float64(deltaSCCNodes)) +
		2.0*float64(sdpCreatedByCascade) +
		sccSplitTerm +
		1.5*math.Abs(float64(deltaSDPNet)) +
		1.0*math.Abs(float64(deltaBeta1)) +
		0.25*math.Abs(float64(deltaReachabilityPairs)) +
		4.0*absDeltaHHI +
		4.0*math.Abs(deltaMaxCBDir)
	return round6(raw)
}

func cloneIsolatedMesh(mesh CodebaseMeshResponse) CodebaseMeshResponse {
	clonedComps, clonedEdges := deepCloneComponentsAndEdges(mesh.Components, mesh.Edges)
	out := mesh
	out.Components = clonedComps
	out.Edges = clonedEdges
	return out
}

func canonicalModuleID(comp CodebaseComponentNode) string {
	if strings.TrimSpace(comp.CanonicalID) != "" {
		return strings.TrimSpace(comp.CanonicalID)
	}
	return comp.ID
}

type CodebaseSensitivityOptions struct {
	RepoRoot      string
	Rev           string
	PinnedHeadSHA string
	Stratum       string
	MaxEdges      int
	MaxModules    int
}

type SensitivityEntry struct {
	TargetKind             string   `json:"target_kind"`
	TargetID               string   `json:"target_id"`
	From                   string   `json:"from,omitempty"`
	To                     string   `json:"to,omitempty"`
	EdgeKind               string   `json:"edge_kind,omitempty"`
	ModuleID               string   `json:"module_id,omitempty"`
	Op                     string   `json:"op"`
	Classification         string   `json:"classification"`
	DeltaBeta0             int      `json:"delta_beta_0"`
	ExtraSplits            int      `json:"extra_splits"`
	DeltaBeta1             int      `json:"delta_beta_1"`
	DeltaSCCCount          int      `json:"delta_scc_count"`
	DeltaSCCNodes          int      `json:"delta_scc_nodes"`
	SCCSplitDetected       bool     `json:"scc_split_detected"`
	DeltaSDPNet            int      `json:"delta_sdp_net"`
	SDPEliminated          int      `json:"sdp_eliminated"`
	SDPCreatedByCascade    int      `json:"sdp_created_by_cascade"`
	DeltaReachabilityPairs int      `json:"delta_reachability_pairs"`
	DeltaHHIIn             *float64 `json:"delta_hhi_in"`
	DeltaMaxCBDir          float64  `json:"delta_max_cb_dir"`
	RawSensitivityL1       float64  `json:"raw_sensitivity_l1"`
	SensitivityMagnitude   float64  `json:"sensitivity_magnitude"`
	PerturbationDigest     string   `json:"perturbation_digest"`
}

type SensitivityClassificationCounts struct {
	FragilityCliff      int `json:"fragility_cliff"`
	ReboundTrap         int `json:"rebound_trap"`
	SuperLinearLeverage int `json:"super_linear_leverage"`
	Improvement         int `json:"improvement"`
	NeutralOrLocal      int `json:"neutral_or_local"`
}

func (c *SensitivityClassificationCounts) add(class string) {
	switch class {
	case SensitivityClassFragilityCliff:
		c.FragilityCliff++
	case SensitivityClassReboundTrap:
		c.ReboundTrap++
	case SensitivityClassSuperLinearLeverage:
		c.SuperLinearLeverage++
	case SensitivityClassImprovement:
		c.Improvement++
	default:
		c.NeutralOrLocal++
	}
}

type SensitivitySpectrumResult struct {
	SchemaVersion                  string                          `json:"schema_version"`
	GeneratedAt                    string                          `json:"generated_at"`
	ReadOnly                       bool                            `json:"read_only"`
	EpistemicClass                 string                          `json:"epistemic_class"`
	MutatesRepository              bool                            `json:"mutates_repository"`
	ImpliesRuntimeCausality        bool                            `json:"implies_runtime_causality"`
	ImpliesFailureProbability      bool                            `json:"implies_failure_probability"`
	ImpliesGovernanceApproval      bool                            `json:"implies_governance_approval"`
	GovernanceAuthority            string                          `json:"governance_authority"`
	SensitivityMagnitudeDisclosure string                          `json:"sensitivity_magnitude_disclosure"`
	Repository                     string                          `json:"repository"`
	RepoScope                      string                          `json:"repo_scope"`
	Rev                            string                          `json:"rev"`
	TreeSHA                        string                          `json:"tree_sha"`
	Stratum                        string                          `json:"stratum"`
	Baseline                       DesignSpaceBaselineSnapshot     `json:"baseline"`
	MaxEdgesCap                    int                             `json:"max_edges_cap"`
	MaxModulesCap                  int                             `json:"max_modules_cap"`
	TotalObservedEdges             int                             `json:"total_observed_edges"`
	EvaluatedEdgesCount            int                             `json:"evaluated_edges_count"`
	EdgesTruncated                 bool                            `json:"edges_truncated"`
	TotalObservedModules           int                             `json:"total_observed_modules"`
	EvaluatedModulesCount          int                             `json:"evaluated_modules_count"`
	ModulesTruncated               bool                            `json:"modules_truncated"`
	EdgeSummary                    SensitivityClassificationCounts `json:"edge_summary"`
	ModuleSummary                  SensitivityClassificationCounts `json:"module_summary"`
	EdgeSensitivities              []SensitivityEntry              `json:"edge_sensitivities"`
	ModuleSensitivities            []SensitivityEntry              `json:"module_sensitivities"`
	ComputeMs                      float64                         `json:"compute_ms"`
}

func ComputeSensitivitySpectrum(ctx context.Context, opts CodebaseSensitivityOptions) (SensitivitySpectrumResult, error) {
	if ctx == nil {
		ctx = context.Background()
	}
	stratum, err := normalizeDesignSpaceStratum(opts.Stratum)
	if err != nil {
		return SensitivitySpectrumResult{}, err
	}
	if opts.MaxEdges < 0 || opts.MaxEdges > MaxSensitivityEdges {
		return SensitivitySpectrumResult{}, fmt.Errorf("%w: max_edges %d out of bounds [1..%d]", ErrInvalidDesignSpaceRequest, opts.MaxEdges, MaxSensitivityEdges)
	}
	if opts.MaxModules < 0 || opts.MaxModules > MaxSensitivityModules {
		return SensitivitySpectrumResult{}, fmt.Errorf("%w: max_modules %d out of bounds [1..%d]", ErrInvalidDesignSpaceRequest, opts.MaxModules, MaxSensitivityModules)
	}
	mesh, err := BuildCodebaseMesh(ctx, CodebaseMeshOptions{
		RepoRoot:      opts.RepoRoot,
		Rev:           opts.Rev,
		PinnedHeadSHA: opts.PinnedHeadSHA,
	})
	if err != nil {
		return SensitivitySpectrumResult{}, err
	}
	return EvaluateSensitivitySpectrumWithBounds(mesh, stratum, opts.MaxEdges, opts.MaxModules)
}

func EvaluateSensitivitySpectrum(mesh CodebaseMeshResponse, stratum string) (SensitivitySpectrumResult, error) {
	return EvaluateSensitivitySpectrumWithBounds(mesh, stratum, MaxSensitivityEdges, MaxSensitivityModules)
}

func EvaluateSensitivitySpectrumWithBounds(mesh CodebaseMeshResponse, rawStratum string, maxEdges, maxModules int) (SensitivitySpectrumResult, error) {
	t0 := time.Now()
	stratum, err := normalizeDesignSpaceStratum(rawStratum)
	if err != nil {
		return SensitivitySpectrumResult{}, err
	}
	if maxEdges <= 0 {
		maxEdges = MaxSensitivityEdges
	}
	if maxEdges > MaxSensitivityEdges {
		return SensitivitySpectrumResult{}, fmt.Errorf("%w: max_edges %d exceeds %d", ErrInvalidDesignSpaceRequest, maxEdges, MaxSensitivityEdges)
	}
	if maxModules <= 0 {
		maxModules = MaxSensitivityModules
	}
	if maxModules > MaxSensitivityModules {
		return SensitivitySpectrumResult{}, fmt.Errorf("%w: max_modules %d exceeds %d", ErrInvalidDesignSpaceRequest, maxModules, MaxSensitivityModules)
	}

	isolatedMesh := cloneIsolatedMesh(mesh)
	includeSpecRef := stratum == "full_graph"
	beforeGraph := BuildStratumGraph(isolatedMesh.Components, isolatedMesh.Edges, stratum)
	beforeMetrics := computeStratumMetrics(isolatedMesh.Components, isolatedMesh.Edges, stratum, includeSpecRef)
	beforeReach := computeDirectedReachabilityPairs(len(beforeGraph.Nodes), beforeGraph.OutAdj)
	beforeHHIIn, beforeMaxCBDir := computeHHIInAndMaxCBDir(beforeGraph)
	beforeSCCNodes := countSCCNodes(beforeMetrics.SCCs)

	totalEdges := len(beforeGraph.Edges)
	edgesLimit := totalEdges
	if edgesLimit > maxEdges {
		edgesLimit = maxEdges
	}
	totalModules := len(beforeGraph.Nodes)
	modulesLimit := totalModules
	if modulesLimit > maxModules {
		modulesLimit = maxModules
	}

	edgeEntries := make([]SensitivityEntry, 0, edgesLimit)
	var edgeSummary SensitivityClassificationCounts
	maxRawL1 := 0.0

	for i := 0; i < edgesLimit; i++ {
		se := beforeGraph.Edges[i]
		cf, cfErr := EvaluateCounterfactual(isolatedMesh, CounterfactualPerturbation{
			Op:      "omit_edge",
			From:    se.From,
			To:      se.To,
			Stratum: stratum,
		})
		if cfErr != nil {
			return SensitivitySpectrumResult{}, cfErr
		}
		afterGraph := subtractStratumEdges(beforeGraph, cf.RemovedEdges)
		afterHHIIn, afterMaxCBDir := computeHHIInAndMaxCBDir(afterGraph)
		deltaHHIIn := diffFloatPtr(afterHHIIn, beforeHHIIn)
		deltaMaxCBDir := round6(afterMaxCBDir - beforeMaxCBDir)

		sdpElim := len(cf.Delta.SDPEliminated)
		sdpCascade := len(cf.Delta.SDPCreatedByCascade)
		cls := classifySensitivity(
			cf.Delta.ExtraComponentSplits,
			sdpCascade,
			cf.Delta.SCCSplitDetected,
			cf.Delta.DeltaSDPNet,
			cf.Delta.DeltaSCCNodes,
		)
		rawL1 := computeRawSensitivityL1(
			cf.Delta.ExtraComponentSplits,
			cf.Delta.DeltaBeta1,
			cf.Delta.DeltaSCCNodes,
			cf.Delta.SCCSplitDetected,
			cf.Delta.DeltaSDPNet,
			sdpCascade,
			cf.Delta.DeltaReachabilityPairs,
			deltaHHIIn,
			deltaMaxCBDir,
		)
		if rawL1 > maxRawL1 {
			maxRawL1 = rawL1
		}
		edgeSummary.add(cls)
		edgeEntries = append(edgeEntries, SensitivityEntry{
			TargetKind:             "edge",
			TargetID:               se.From + "->" + se.To,
			From:                   se.From,
			To:                     se.To,
			EdgeKind:               se.EdgeKind,
			Op:                     "omit_edge",
			Classification:         cls,
			DeltaBeta0:             cf.Delta.DeltaBeta0,
			ExtraSplits:            cf.Delta.ExtraComponentSplits,
			DeltaBeta1:             cf.Delta.DeltaBeta1,
			DeltaSCCCount:          cf.Delta.DeltaSCCCount,
			DeltaSCCNodes:          cf.Delta.DeltaSCCNodes,
			SCCSplitDetected:       cf.Delta.SCCSplitDetected,
			DeltaSDPNet:            cf.Delta.DeltaSDPNet,
			SDPEliminated:          sdpElim,
			SDPCreatedByCascade:    sdpCascade,
			DeltaReachabilityPairs: cf.Delta.DeltaReachabilityPairs,
			DeltaHHIIn:             deltaHHIIn,
			DeltaMaxCBDir:          deltaMaxCBDir,
			RawSensitivityL1:       rawL1,
			PerturbationDigest:     cf.PerturbationDigest,
		})
	}

	moduleEntries := make([]SensitivityEntry, 0, modulesLimit)
	var moduleSummary SensitivityClassificationCounts

	for i := 0; i < modulesLimit; i++ {
		modID := beforeGraph.Nodes[i]
		cf, cfErr := EvaluateCounterfactual(isolatedMesh, CounterfactualPerturbation{
			Op:       "isolate_module",
			ModuleID: modID,
			Stratum:  stratum,
		})
		if cfErr != nil {
			return SensitivitySpectrumResult{}, cfErr
		}
		afterGraph := subtractStratumEdges(beforeGraph, cf.RemovedEdges)
		afterHHIIn, afterMaxCBDir := computeHHIInAndMaxCBDir(afterGraph)
		deltaHHIIn := diffFloatPtr(afterHHIIn, beforeHHIIn)
		deltaMaxCBDir := round6(afterMaxCBDir - beforeMaxCBDir)

		sdpElim := len(cf.Delta.SDPEliminated)
		sdpCascade := len(cf.Delta.SDPCreatedByCascade)
		cls := classifySensitivity(
			cf.Delta.ExtraComponentSplits,
			sdpCascade,
			cf.Delta.SCCSplitDetected,
			cf.Delta.DeltaSDPNet,
			cf.Delta.DeltaSCCNodes,
		)
		rawL1 := computeRawSensitivityL1(
			cf.Delta.ExtraComponentSplits,
			cf.Delta.DeltaBeta1,
			cf.Delta.DeltaSCCNodes,
			cf.Delta.SCCSplitDetected,
			cf.Delta.DeltaSDPNet,
			sdpCascade,
			cf.Delta.DeltaReachabilityPairs,
			deltaHHIIn,
			deltaMaxCBDir,
		)
		if rawL1 > maxRawL1 {
			maxRawL1 = rawL1
		}
		moduleSummary.add(cls)
		moduleEntries = append(moduleEntries, SensitivityEntry{
			TargetKind:             "module",
			TargetID:               modID,
			ModuleID:               modID,
			Op:                     "isolate_module",
			Classification:         cls,
			DeltaBeta0:             cf.Delta.DeltaBeta0,
			ExtraSplits:            cf.Delta.ExtraComponentSplits,
			DeltaBeta1:             cf.Delta.DeltaBeta1,
			DeltaSCCCount:          cf.Delta.DeltaSCCCount,
			DeltaSCCNodes:          cf.Delta.DeltaSCCNodes,
			SCCSplitDetected:       cf.Delta.SCCSplitDetected,
			DeltaSDPNet:            cf.Delta.DeltaSDPNet,
			SDPEliminated:          sdpElim,
			SDPCreatedByCascade:    sdpCascade,
			DeltaReachabilityPairs: cf.Delta.DeltaReachabilityPairs,
			DeltaHHIIn:             deltaHHIIn,
			DeltaMaxCBDir:          deltaMaxCBDir,
			RawSensitivityL1:       rawL1,
			PerturbationDigest:     cf.PerturbationDigest,
		})
	}

	if maxRawL1 > 0 {
		for i := range edgeEntries {
			edgeEntries[i].SensitivityMagnitude = round6(edgeEntries[i].RawSensitivityL1 / maxRawL1)
		}
		for i := range moduleEntries {
			moduleEntries[i].SensitivityMagnitude = round6(moduleEntries[i].RawSensitivityL1 / maxRawL1)
		}
	}

	return SensitivitySpectrumResult{
		SchemaVersion:                  SensitivitySpectrumSchemaVersion,
		GeneratedAt:                    time.Now().UTC().Format(time.RFC3339),
		ReadOnly:                       true,
		EpistemicClass:                 DesignSpaceEpistemicClass,
		MutatesRepository:              false,
		ImpliesRuntimeCausality:        false,
		ImpliesFailureProbability:      false,
		ImpliesGovernanceApproval:      false,
		GovernanceAuthority:            DesignSpaceGovernanceAuthority,
		SensitivityMagnitudeDisclosure: SensitivityMagnitudeDisclosure,
		Repository:                     isolatedMesh.Repository,
		RepoScope:                      isolatedMesh.RepoScope,
		Rev:                            isolatedMesh.Revision.SHA,
		TreeSHA:                        isolatedMesh.Revision.TreeSHA,
		Stratum:                        stratum,
		Baseline: DesignSpaceBaselineSnapshot{
			V:                 beforeMetrics.V,
			EDir:              beforeMetrics.EDir,
			EUndir:            beforeMetrics.EUndir,
			Beta0:             beforeMetrics.Beta0,
			Beta1:             beforeMetrics.Beta1,
			SCCCount:          len(beforeMetrics.SCCs),
			SCCNodes:          beforeSCCNodes,
			SDPViolations:     len(beforeMetrics.SDPViolations),
			ReachabilityPairs: beforeReach,
			HHIIn:             beforeHHIIn,
			MaxCBDir:          beforeMaxCBDir,
		},
		MaxEdgesCap:           maxEdges,
		MaxModulesCap:         maxModules,
		TotalObservedEdges:    totalEdges,
		EvaluatedEdgesCount:   len(edgeEntries),
		EdgesTruncated:        totalEdges > len(edgeEntries),
		TotalObservedModules:  totalModules,
		EvaluatedModulesCount: len(moduleEntries),
		ModulesTruncated:      totalModules > len(moduleEntries),
		EdgeSummary:           edgeSummary,
		ModuleSummary:         moduleSummary,
		EdgeSensitivities:     edgeEntries,
		ModuleSensitivities:   moduleEntries,
		ComputeMs:             math.Round(float64(time.Since(t0).Microseconds())/10.0) / 100.0,
	}, nil
}

type CodebaseDesignSpaceOptions struct {
	RepoRoot           string
	Rev                string
	PinnedHeadSHA      string
	Stratum            string
	SelectedObjectives []string
	CustomCandidates   []CounterfactualPerturbation
	ScopeModuleIDs     []string
	MaxCandidates      int
}

type CouplingObjectives struct {
	DeltaReachabilityPairs int `json:"delta_reachability_pairs"`
	AfterEdges             int `json:"after_edges"`
}

type DependencyCycleObjectives struct {
	AfterSCCNodes    int  `json:"after_scc_nodes"`
	AfterSCCCount    int  `json:"after_scc_count"`
	DeltaSCCNodes    int  `json:"delta_scc_nodes"`
	AfterBeta1       int  `json:"after_beta_1"`
	DeltaBeta1       int  `json:"delta_beta_1"`
	SCCSplitDetected bool `json:"scc_split_detected"`
}

type StructuralConcentrationObjectives struct {
	AfterHHIIn    *float64 `json:"after_hhi_in"`
	DeltaHHIIn    *float64 `json:"delta_hhi_in"`
	AfterMaxCBDir float64  `json:"after_max_cb_dir"`
	DeltaMaxCBDir float64  `json:"delta_max_cb_dir"`
}

type InterfaceStabilityObjectives struct {
	AfterSDPViolations       int `json:"after_sdp_violations"`
	DeltaSDPNet              int `json:"delta_sdp_net"`
	SDPEliminatedCount       int `json:"sdp_eliminated_count"`
	SDPCreatedByCascadeCount int `json:"sdp_created_by_cascade_count"`
}

type GovernedWorkScopeObjectives struct {
	AffectedModulesCount           int      `json:"affected_modules_count"`
	AffectedUnprovenCount          int      `json:"affected_unproven_count"`
	CutEdgesCount                  int      `json:"cut_edges_count"`
	TouchedGovernanceBindingsCount int      `json:"touched_governance_bindings_count"`
	AffectedModuleIDs              []string `json:"affected_module_ids"`
	TouchedGovernanceSpecs         []string `json:"touched_governance_specs,omitempty"`
	TouchedGovernanceTasks         []string `json:"touched_governance_tasks,omitempty"`
}

type CandidateObjectiveFamilies struct {
	Coupling                CouplingObjectives                `json:"coupling"`
	DependencyCycles        DependencyCycleObjectives         `json:"dependency_cycles"`
	StructuralConcentration StructuralConcentrationObjectives `json:"structural_concentration"`
	InterfaceStability      InterfaceStabilityObjectives      `json:"interface_stability"`
	GovernedWorkScope       GovernedWorkScopeObjectives       `json:"governed_work_scope"`
}

type ObjectiveCompare struct {
	Objective      string   `json:"objective"`
	DominatorValue *float64 `json:"dominator_value"`
	CandidateValue *float64 `json:"candidate_value"`
}

type DominanceWitness struct {
	DominatorID       string             `json:"dominator_id"`
	StrictlyBetterOn  []string           `json:"strictly_better_on"`
	MetricComparisons []ObjectiveCompare `json:"metric_comparisons,omitempty"`
}

type DesignSpaceCandidate struct {
	CandidateID        string                     `json:"candidate_id"`
	CanonicalOpKey     string                     `json:"canonical_op_key"`
	Label              string                     `json:"label"`
	Origins            []string                   `json:"origins"`
	Perturbation       CounterfactualPerturbation `json:"perturbation"`
	PerturbationDigest string                     `json:"perturbation_digest"`
	RemovedEdges       []StratumEdge              `json:"removed_edges"`
	Classification     string                     `json:"classification"`
	DeltaBeta0         int                        `json:"delta_beta_0"`
	ExtraSplits        int                        `json:"extra_splits"`
	Objectives         CandidateObjectiveFamilies `json:"objectives"`
	ObjectiveVector    map[string]*float64        `json:"objective_vector"`
	ParetoRank         int                        `json:"pareto_rank"`
	IsParetoOptimal    bool                       `json:"is_pareto_optimal"`
	DominatedBy        []string                   `json:"dominated_by"`
	DominanceWitnesses []DominanceWitness         `json:"dominance_witnesses"`
}

type DesignSpaceEpistemicContract struct {
	EpistemicClass            string   `json:"epistemic_class"`
	ParetoGuardrail           string   `json:"pareto_guardrail"`
	MutatesRepository         bool     `json:"mutates_repository"`
	ImpliesRuntimeCausality   bool     `json:"implies_runtime_causality"`
	ImpliesFailureProbability bool     `json:"implies_failure_probability"`
	ImpliesGovernanceApproval bool     `json:"implies_governance_approval"`
	GovernanceAuthority       string   `json:"governance_authority"`
	SelectedObjectives        []string `json:"selected_objectives"`
	OmittedObjectives         []string `json:"omitted_objectives"`
}

type DesignSpaceTradeoffHighlight struct {
	CandidateAID      string   `json:"candidate_a_id"`
	CandidateALabel   string   `json:"candidate_a_label"`
	CandidateBID      string   `json:"candidate_b_id"`
	CandidateBLabel   string   `json:"candidate_b_label"`
	ABetterObjectives []string `json:"a_better_objectives"`
	BBetterObjectives []string `json:"b_better_objectives"`
	Summary           string   `json:"summary"`
}

type DesignSpaceHazardFlag struct {
	CandidateID         string `json:"candidate_id"`
	Label               string `json:"label"`
	HazardKind          string `json:"hazard_kind"`
	ExtraSplits         int    `json:"extra_splits"`
	SDPCreatedByCascade int    `json:"sdp_created_by_cascade"`
	SCCSplitDetected    bool   `json:"scc_split_detected"`
	IsParetoOptimal     bool   `json:"is_pareto_optimal"`
	Detail              string `json:"detail"`
}

type DesignSpaceSuggestedIntentTemplate struct {
	Title                     string   `json:"title"`
	Rev                       string   `json:"rev"`
	Stratum                   string   `json:"stratum"`
	SelectedObjectives        []string `json:"selected_objectives"`
	FrontierCandidateIDs      []string `json:"frontier_candidate_ids"`
	AffectedScopeIDs          []string `json:"affected_scope_ids"`
	ExecutesHypotheticals     bool     `json:"executes_hypotheticals"`
	ImpliesGovernanceApproval bool     `json:"implies_governance_approval"`
	TemplateMarkdown          string   `json:"template_markdown"`
	AdjudicatorBoundary       string   `json:"adjudicator_boundary"`
}

type DesignSpaceAmnionBrief struct {
	Headline                        string                             `json:"headline"`
	BaselineVsFrontierSummary       string                             `json:"baseline_vs_frontier_summary"`
	PairwiseTradeoffs               []DesignSpaceTradeoffHighlight     `json:"pairwise_tradeoffs"`
	HazardFlags                     []DesignSpaceHazardFlag            `json:"hazard_flags"`
	ExplicitLimits                  []string                           `json:"explicit_limits"`
	SuggestedGovernedIntentTemplate DesignSpaceSuggestedIntentTemplate `json:"suggested_governed_intent_template"`
	InterpretationBoundary          string                             `json:"interpretation_boundary"`
}

type DesignSpaceResult struct {
	SchemaVersion            string                       `json:"schema_version"`
	GeneratedAt              string                       `json:"generated_at"`
	ReadOnly                 bool                         `json:"read_only"`
	EpistemicContract        DesignSpaceEpistemicContract `json:"epistemic_contract"`
	Repository               string                       `json:"repository"`
	RepoScope                string                       `json:"repo_scope"`
	Rev                      string                       `json:"rev"`
	TreeSHA                  string                       `json:"tree_sha"`
	Stratum                  string                       `json:"stratum"`
	OverlayStatus            string                       `json:"overlay_status"`
	Baseline                 DesignSpaceBaselineSnapshot  `json:"baseline"`
	ObjectiveRegistry        []DesignSpaceObjectiveSpec   `json:"objective_registry"`
	SelectedObjectives       []string                     `json:"selected_objectives"`
	OmittedObjectives        []string                     `json:"omitted_objectives"`
	MaxCandidatesCap         int                          `json:"max_candidates_cap"`
	TotalEnumeratedBeforeCap int                          `json:"total_enumerated_before_cap"`
	CandidatesTruncated      bool                         `json:"candidates_truncated"`
	SkippedOversizeMFASCount int                          `json:"skipped_oversize_mfas_count,omitempty"`
	CandidateCount           int                          `json:"candidate_count"`
	ParetoFrontCount         int                          `json:"pareto_front_count"`
	ParetoFrontierIDs        []string                     `json:"pareto_frontier_ids"`
	Candidates               []DesignSpaceCandidate       `json:"candidates"`
	AmnionBrief              DesignSpaceAmnionBrief       `json:"amnion_brief"`
	ComputeMs                float64                      `json:"compute_ms"`
}

func BuildArchitecturalDesignSpace(ctx context.Context, opts CodebaseDesignSpaceOptions) (DesignSpaceResult, error) {
	if ctx == nil {
		ctx = context.Background()
	}
	stratum, err := normalizeDesignSpaceStratum(opts.Stratum)
	if err != nil {
		return DesignSpaceResult{}, err
	}
	if _, _, err := ValidateSelectedObjectives(opts.SelectedObjectives); err != nil {
		return DesignSpaceResult{}, err
	}
	if opts.MaxCandidates < 0 || opts.MaxCandidates > MaxDesignSpaceCandidates {
		return DesignSpaceResult{}, fmt.Errorf("%w: max_candidates %d out of bounds [1..%d]", ErrInvalidDesignSpaceRequest, opts.MaxCandidates, MaxDesignSpaceCandidates)
	}

	for i, cc := range opts.CustomCandidates {
		p := cc
		if strings.TrimSpace(p.Stratum) == "" {
			p.Stratum = stratum
		} else if strings.ToLower(strings.TrimSpace(p.Stratum)) != stratum {
			return DesignSpaceResult{}, fmt.Errorf("%w: custom_candidates[%d] stratum %q does not match request stratum %q",
				ErrInvalidDesignSpaceRequest, i, p.Stratum, stratum)
		}
		if _, err := NormalizePerturbation(p); err != nil {
			return DesignSpaceResult{}, fmt.Errorf("custom_candidates[%d]: %w", i, err)
		}
	}

	mesh, err := BuildCodebaseMesh(ctx, CodebaseMeshOptions{
		RepoRoot:      opts.RepoRoot,
		Rev:           opts.Rev,
		PinnedHeadSHA: opts.PinnedHeadSHA,
	})
	if err != nil {
		return DesignSpaceResult{}, err
	}
	var overlay *CodebaseOverlayResponse
	if ov, oErr := BuildCodebaseGovernanceOverlay(ctx, opts.RepoRoot, mesh.Revision.SHA, opts.PinnedHeadSHA); oErr == nil {
		overlay = &ov
	}
	return EvaluateArchitecturalDesignSpace(mesh, overlay, opts)
}

type rawCandidateSpec struct {
	perturbation CounterfactualPerturbation
	origins      []string
	label        string
	canonicalKey string
	dedupKey     string
}

func CanonicalAlternativeID(p CounterfactualPerturbation) string {
	switch strings.ToLower(strings.TrimSpace(p.Op)) {
	case "omit_edge":
		return fmt.Sprintf("omit_edge:%s->%s", strings.TrimSpace(p.From), strings.TrimSpace(p.To))
	case "isolate_module":
		return fmt.Sprintf("isolate_module:%s", strings.TrimSpace(p.ModuleID))
	case "sever_cut_set":
		parts := make([]string, len(p.Edges))
		for i, e := range p.Edges {
			parts[i] = strings.TrimSpace(e.From) + "->" + strings.TrimSpace(e.To)
		}
		sort.Strings(parts)
		return fmt.Sprintf("sever_cut_set:%s", strings.Join(parts, ","))
	default:
		return strings.ToLower(strings.TrimSpace(p.Op))
	}
}

func perturbationTouchesScope(p CounterfactualPerturbation, scopeSet map[string]bool) bool {
	if len(scopeSet) == 0 {
		return false
	}
	switch p.Op {
	case "omit_edge":
		return scopeSet[p.From] || scopeSet[p.To]
	case "isolate_module":
		return scopeSet[p.ModuleID]
	case "sever_cut_set":
		for _, e := range p.Edges {
			if scopeSet[e.From] || scopeSet[e.To] {
				return true
			}
		}
		return false
	default:
		return false
	}
}

func canonicalPerturbationKey(p CounterfactualPerturbation) string {
	switch p.Op {
	case "omit_edge":
		return fmt.Sprintf("omit_edge|%s|%s->%s", p.Stratum, p.From, p.To)
	case "isolate_module":
		return fmt.Sprintf("isolate_module|%s|%s", p.Stratum, p.ModuleID)
	case "sever_cut_set":
		parts := make([]string, len(p.Edges))
		for i, e := range p.Edges {
			parts[i] = e.From + "->" + e.To
		}
		return fmt.Sprintf("sever_cut_set|%s|%s", p.Stratum, strings.Join(parts, ","))
	default:
		return p.Op
	}
}

func perturbationEffectDedupKey(p CounterfactualPerturbation) string {
	switch p.Op {
	case "omit_edge":
		return fmt.Sprintf("edges|%s|%s->%s", p.Stratum, p.From, p.To)
	case "sever_cut_set":
		parts := make([]string, len(p.Edges))
		for i, e := range p.Edges {
			parts[i] = e.From + "->" + e.To
		}
		return fmt.Sprintf("edges|%s|%s", p.Stratum, strings.Join(parts, ","))
	case "isolate_module":
		return fmt.Sprintf("isolate|%s|%s", p.Stratum, p.ModuleID)
	default:
		return canonicalPerturbationKey(p)
	}
}

func stableCandidateID(p CounterfactualPerturbation, canonicalKey string) string {
	prefix := "cand"
	switch p.Op {
	case "omit_edge":
		prefix = "cand_omit"
	case "sever_cut_set":
		prefix = "cand_cut"
	case "isolate_module":
		prefix = "cand_iso"
	}
	sum := sha256.Sum256([]byte(canonicalKey))
	return prefix + "_" + hex.EncodeToString(sum[:])[:10]
}

func buildCandidateLabel(p CounterfactualPerturbation, origins []string) string {
	switch p.Op {
	case "omit_edge":
		return fmt.Sprintf("Omit %s -> %s", p.From, p.To)
	case "isolate_module":
		return fmt.Sprintf("Isolate %s", p.ModuleID)
	case "sever_cut_set":
		if len(p.Edges) == 1 {
			return fmt.Sprintf("Sever MFAS cut [%s -> %s]", p.Edges[0].From, p.Edges[0].To)
		}
		parts := make([]string, 0, len(p.Edges))
		for i, e := range p.Edges {
			if i >= 3 {
				parts = append(parts, fmt.Sprintf("+%d more", len(p.Edges)-3))
				break
			}
			parts = append(parts, e.From+"->"+e.To)
		}
		prefix := "Sever cut set"
		for _, o := range origins {
			if o == "mfas_cut_set" {
				prefix = "Sever MFAS cut"
				break
			}
		}
		return fmt.Sprintf("%s (%d edges: %s)", prefix, len(p.Edges), strings.Join(parts, ", "))
	default:
		return describePerturbation(p)
	}
}

func resolvePerturbationAgainstGraph(g StratumGraph, raw CounterfactualPerturbation, stratum string) (CounterfactualPerturbation, error) {
	p := raw
	if strings.TrimSpace(p.Stratum) == "" {
		p.Stratum = stratum
	} else if strings.ToLower(strings.TrimSpace(p.Stratum)) != stratum {
		return CounterfactualPerturbation{}, fmt.Errorf("%w: candidate stratum %q does not match request stratum %q",
			ErrInvalidDesignSpaceRequest, p.Stratum, stratum)
	}
	norm, err := NormalizePerturbation(p)
	if err != nil {
		return CounterfactualPerturbation{}, err
	}
	type dirPair struct{ from, to string }
	observedEdges := make(map[dirPair]bool, len(g.Edges))
	for _, e := range g.Edges {
		observedEdges[dirPair{from: e.From, to: e.To}] = true
	}

	switch norm.Op {
	case "omit_edge":
		f := resolveObservedNodeID(g, norm.From)
		t := resolveObservedNodeID(g, norm.To)
		if f == "" || t == "" || !observedEdges[dirPair{from: f, to: t}] {
			return CounterfactualPerturbation{}, fmt.Errorf("%w: edge %s -> %s does not exist in %s",
				ErrCounterfactualTargetMissing, norm.From, norm.To, stratum)
		}
		norm.From = f
		norm.To = t
		return norm, nil

	case "isolate_module":
		m := resolveObservedNodeID(g, norm.ModuleID)
		if m == "" {
			return CounterfactualPerturbation{}, fmt.Errorf("%w: module %q does not exist in %s",
				ErrCounterfactualTargetMissing, norm.ModuleID, stratum)
		}
		norm.ModuleID = m
		return norm, nil

	case "sever_cut_set":
		resolved := make([]CounterfactualEdgeRef, 0, len(norm.Edges))
		seen := make(map[dirPair]bool, len(norm.Edges))
		for _, er := range norm.Edges {
			f := resolveObservedNodeID(g, er.From)
			t := resolveObservedNodeID(g, er.To)
			pk := dirPair{from: f, to: t}
			if f == "" || t == "" || !observedEdges[pk] {
				return CounterfactualPerturbation{}, fmt.Errorf("%w: cut edge %s -> %s does not exist in %s",
					ErrCounterfactualTargetMissing, er.From, er.To, stratum)
			}
			if seen[pk] {
				return CounterfactualPerturbation{}, fmt.Errorf("%w: duplicate resolved cut edge %s -> %s",
					ErrCounterfactualCutSetBounds, f, t)
			}
			seen[pk] = true
			resolved = append(resolved, CounterfactualEdgeRef{From: f, To: t})
		}
		sort.Slice(resolved, func(i, j int) bool {
			if resolved[i].From != resolved[j].From {
				return resolved[i].From < resolved[j].From
			}
			return resolved[i].To < resolved[j].To
		})
		norm.Edges = resolved
		return norm, nil
	default:
		return CounterfactualPerturbation{}, fmt.Errorf("%w: unsupported operation %q", ErrInvalidCounterfactualOp, norm.Op)
	}
}

func EvaluateDesignSpace(
	mesh CodebaseMeshResponse,
	overlay *CodebaseOverlayResponse,
	opts CodebaseDesignSpaceOptions,
) (DesignSpaceResult, error) {
	return EvaluateArchitecturalDesignSpace(mesh, overlay, opts)
}

func EvaluateArchitecturalDesignSpace(
	mesh CodebaseMeshResponse,
	overlay *CodebaseOverlayResponse,
	opts CodebaseDesignSpaceOptions,
) (DesignSpaceResult, error) {
	t0 := time.Now()

	stratum, err := normalizeDesignSpaceStratum(opts.Stratum)
	if err != nil {
		return DesignSpaceResult{}, err
	}
	selectedObjectives, omittedObjectives, err := ValidateSelectedObjectives(opts.SelectedObjectives)
	if err != nil {
		return DesignSpaceResult{}, err
	}
	maxCandidates := opts.MaxCandidates
	if maxCandidates <= 0 {
		maxCandidates = MaxDesignSpaceCandidates
	}
	if maxCandidates > MaxDesignSpaceCandidates {
		return DesignSpaceResult{}, fmt.Errorf("%w: max_candidates %d exceeds %d", ErrInvalidDesignSpaceRequest, maxCandidates, MaxDesignSpaceCandidates)
	}

	isolatedMesh := cloneIsolatedMesh(mesh)
	includeSpecRef := stratum == "full_graph"
	beforeGraph := BuildStratumGraph(isolatedMesh.Components, isolatedMesh.Edges, stratum)
	beforeMetrics := computeStratumMetrics(isolatedMesh.Components, isolatedMesh.Edges, stratum, includeSpecRef)
	beforeReach := computeDirectedReachabilityPairs(len(beforeGraph.Nodes), beforeGraph.OutAdj)
	beforeHHIIn, beforeMaxCBDir := computeHHIInAndMaxCBDir(beforeGraph)
	beforeSCCNodes := countSCCNodes(beforeMetrics.SCCs)
	fourReality := ComputeFourRealityTensor(isolatedMesh, overlay)

	unprovenOrStale := make(map[string]bool, len(fourReality.ObservedUnproven.EntityIDs)+len(fourReality.ProvenStale.EntityIDs))
	for _, cid := range fourReality.ObservedUnproven.EntityIDs {
		unprovenOrStale[cid] = true
	}
	for _, cid := range fourReality.ProvenStale.EntityIDs {
		unprovenOrStale[cid] = true
	}

	bindingsByModID := make(map[string][]CodebaseGovernanceBinding)
	overlayStatus := "unlinked"
	if overlay != nil {
		if strings.TrimSpace(overlay.Status) != "" {
			overlayStatus = strings.TrimSpace(overlay.Status)
		}
		for _, b := range overlay.Bindings {
			mid := resolveObservedNodeID(beforeGraph, b.ComponentID)
			if mid == "" {
				continue
			}
			bindingsByModID[mid] = append(bindingsByModID[mid], b)
		}
	}

	customSpecs := make([]rawCandidateSpec, 0, len(opts.CustomCandidates))
	customSeen := make(map[string]bool, len(opts.CustomCandidates))
	for i, raw := range opts.CustomCandidates {
		resolved, rErr := resolvePerturbationAgainstGraph(beforeGraph, raw, stratum)
		if rErr != nil {
			return DesignSpaceResult{}, fmt.Errorf("custom_candidates[%d]: %w", i, rErr)
		}
		ck := canonicalPerturbationKey(resolved)
		dk := perturbationEffectDedupKey(resolved)
		if customSeen[dk] {
			continue
		}
		customSeen[dk] = true
		customSpecs = append(customSpecs, rawCandidateSpec{
			perturbation: resolved,
			origins:      []string{"custom"},
			canonicalKey: ck,
			dedupKey:     dk,
		})
	}
	if len(customSpecs) > maxCandidates {
		return DesignSpaceResult{}, fmt.Errorf("%w: %d unique custom_candidates exceed max_candidates cap %d",
			ErrInvalidDesignSpaceRequest, len(customSpecs), maxCandidates)
	}

	scopedMode := len(opts.ScopeModuleIDs) > 0
	scopeSet := make(map[string]bool, len(opts.ScopeModuleIDs))
	if scopedMode {
		for _, rawMod := range opts.ScopeModuleIDs {
			if resolved := resolveObservedNodeID(beforeGraph, rawMod); resolved != "" {
				scopeSet[resolved] = true
			}
		}
	}
	inScope := func(p CounterfactualPerturbation) bool {
		if !scopedMode {
			return true
		}
		return perturbationTouchesScope(p, scopeSet)
	}

	mfas := ComputeBoundedMFAS(beforeGraph, SurgicalMFASDefaultMaxK)
	art := ComputeArticulationAndBridges(beforeGraph)

	mfasSpecs := make([]rawCandidateSpec, 0, len(mfas.SCCs))
	skippedOversizeMFAS := 0
	for _, scc := range mfas.SCCs {
		if len(scc.CutEdges) == 0 {
			continue
		}
		if len(scc.CutEdges) > CounterfactualMaxCutSetEdges {
			skippedOversizeMFAS++
			continue
		}
		refs := make([]CounterfactualEdgeRef, len(scc.CutEdges))
		for i, ce := range scc.CutEdges {
			refs[i] = CounterfactualEdgeRef{From: ce.From, To: ce.To}
		}
		p, nErr := NormalizePerturbation(CounterfactualPerturbation{
			Op:      "sever_cut_set",
			Edges:   refs,
			Stratum: stratum,
		})
		if nErr != nil || !inScope(p) {
			continue
		}
		mfasSpecs = append(mfasSpecs, rawCandidateSpec{
			perturbation: p,
			origins:      []string{"mfas_cut_set"},
			canonicalKey: canonicalPerturbationKey(p),
			dedupKey:     perturbationEffectDedupKey(p),
		})
	}

	sdpSpecs := make([]rawCandidateSpec, 0, len(beforeMetrics.SDPViolations))
	for _, v := range beforeMetrics.SDPViolations {
		p, nErr := NormalizePerturbation(CounterfactualPerturbation{
			Op:      "omit_edge",
			From:    v.From,
			To:      v.To,
			Stratum: stratum,
		})
		if nErr != nil || !inScope(p) {
			continue
		}
		sdpSpecs = append(sdpSpecs, rawCandidateSpec{
			perturbation: p,
			origins:      []string{"sdp_violation"},
			canonicalKey: canonicalPerturbationKey(p),
			dedupKey:     perturbationEffectDedupKey(p),
		})
	}

	sccOfMod := make(map[string]int, beforeSCCNodes)
	for sccIdx, members := range beforeMetrics.SCCs {
		for _, id := range members {
			sccOfMod[id] = sccIdx + 1
		}
	}
	modMetricsByID := make(map[string]ModuleQuantitativeMetrics, len(beforeMetrics.Modules))
	for _, m := range beforeMetrics.Modules {
		modMetricsByID[m.ID] = m
	}
	type scoredCycleEdge struct {
		edge     StratumEdge
		cbDirSum float64
		cbUndSum float64
	}
	cycleEdges := make([]scoredCycleEdge, 0)
	for _, e := range beforeGraph.Edges {
		sFrom := sccOfMod[e.From]
		if sFrom > 0 && sFrom == sccOfMod[e.To] {
			mf := modMetricsByID[e.From]
			mt := modMetricsByID[e.To]
			cycleEdges = append(cycleEdges, scoredCycleEdge{
				edge:     e,
				cbDirSum: mf.CBDir + mt.CBDir,
				cbUndSum: mf.CBUndir + mt.CBUndir,
			})
		}
	}
	sort.Slice(cycleEdges, func(i, j int) bool {
		if math.Abs(cycleEdges[i].cbDirSum-cycleEdges[j].cbDirSum) > 1e-9 {
			return cycleEdges[i].cbDirSum > cycleEdges[j].cbDirSum
		}
		if math.Abs(cycleEdges[i].cbUndSum-cycleEdges[j].cbUndSum) > 1e-9 {
			return cycleEdges[i].cbUndSum > cycleEdges[j].cbUndSum
		}
		if cycleEdges[i].edge.Weight != cycleEdges[j].edge.Weight {
			return cycleEdges[i].edge.Weight > cycleEdges[j].edge.Weight
		}
		if cycleEdges[i].edge.From != cycleEdges[j].edge.From {
			return cycleEdges[i].edge.From < cycleEdges[j].edge.From
		}
		return cycleEdges[i].edge.To < cycleEdges[j].edge.To
	})
	cycleEdgeSpecs := make([]rawCandidateSpec, 0, len(cycleEdges))
	for _, ce := range cycleEdges {
		p, nErr := NormalizePerturbation(CounterfactualPerturbation{
			Op:      "omit_edge",
			From:    ce.edge.From,
			To:      ce.edge.To,
			Stratum: stratum,
		})
		if nErr != nil || !inScope(p) {
			continue
		}
		cycleEdgeSpecs = append(cycleEdgeSpecs, rawCandidateSpec{
			perturbation: p,
			origins:      []string{"high_betweenness_cycle_edge"},
			canonicalKey: canonicalPerturbationKey(p),
			dedupKey:     perturbationEffectDedupKey(p),
		})
	}

	bottleneckSpecs := make([]rawCandidateSpec, 0)
	addedMod := make(map[string]bool)
	for _, ap := range art.ArticulationPoints {
		if addedMod[ap.ModuleID] {
			continue
		}
		p := CounterfactualPerturbation{Op: "isolate_module", ModuleID: ap.ModuleID, Stratum: stratum}
		if !inScope(p) {
			continue
		}
		addedMod[ap.ModuleID] = true
		bottleneckSpecs = append(bottleneckSpecs, rawCandidateSpec{
			perturbation: p,
			origins:      []string{"articulation_or_bottleneck"},
			canonicalKey: canonicalPerturbationKey(p),
			dedupKey:     perturbationEffectDedupKey(p),
		})
	}
	rankedMods := append([]ModuleQuantitativeMetrics(nil), beforeMetrics.Modules...)
	sort.Slice(rankedMods, func(i, j int) bool {
		if math.Abs(rankedMods[i].CBDir-rankedMods[j].CBDir) > 1e-9 {
			return rankedMods[i].CBDir > rankedMods[j].CBDir
		}
		di := rankedMods[i].Ca + rankedMods[i].Ce
		dj := rankedMods[j].Ca + rankedMods[j].Ce
		if di != dj {
			return di > dj
		}
		if rankedMods[i].Ca != rankedMods[j].Ca {
			return rankedMods[i].Ca > rankedMods[j].Ca
		}
		return rankedMods[i].ID < rankedMods[j].ID
	})
	for _, m := range rankedMods {
		if addedMod[m.ID] || (m.Ca+m.Ce == 0) {
			continue
		}
		p := CounterfactualPerturbation{Op: "isolate_module", ModuleID: m.ID, Stratum: stratum}
		if !inScope(p) {
			continue
		}
		addedMod[m.ID] = true
		bottleneckSpecs = append(bottleneckSpecs, rawCandidateSpec{
			perturbation: p,
			origins:      []string{"articulation_or_bottleneck"},
			canonicalKey: canonicalPerturbationKey(p),
			dedupKey:     perturbationEffectDedupKey(p),
		})
	}

	uniqueAll := make(map[string]bool)
	for _, list := range [][]rawCandidateSpec{customSpecs, mfasSpecs, sdpSpecs, cycleEdgeSpecs, bottleneckSpecs} {
		for _, spec := range list {
			uniqueAll[spec.dedupKey] = true
		}
	}
	totalEnumeratedBeforeCap := len(uniqueAll)

	selectedSpecs := make([]rawCandidateSpec, 0, maxCandidates)
	specIdxByDedup := make(map[string]int, maxCandidates)
	tryAdd := func(spec rawCandidateSpec) bool {
		if idx, exists := specIdxByDedup[spec.dedupKey]; exists {

			for _, o := range spec.origins {
				found := false
				for _, prev := range selectedSpecs[idx].origins {
					if prev == o {
						found = true
						break
					}
				}
				if !found {
					selectedSpecs[idx].origins = append(selectedSpecs[idx].origins, o)
				}
			}
			return false
		}
		if len(selectedSpecs) >= maxCandidates {
			return false
		}
		specIdxByDedup[spec.dedupKey] = len(selectedSpecs)
		selectedSpecs = append(selectedSpecs, spec)
		return true
	}

	addUpTo := func(list []rawCandidateSpec, quota int) {
		added := 0
		for _, spec := range list {
			if added >= quota || len(selectedSpecs) >= maxCandidates {
				break
			}
			if tryAdd(spec) {
				added++
			}
		}
	}

	for _, spec := range customSpecs {
		tryAdd(spec)
	}

	addUpTo(mfasSpecs, 6)
	addUpTo(sdpSpecs, 8)
	addUpTo(cycleEdgeSpecs, 4)
	addUpTo(bottleneckSpecs, 4)

	addUpTo(mfasSpecs, maxCandidates)
	addUpTo(sdpSpecs, maxCandidates)
	addUpTo(cycleEdgeSpecs, maxCandidates)
	addUpTo(bottleneckSpecs, maxCandidates)

	if len(selectedSpecs) < 4 && len(beforeGraph.Edges) > 0 && len(selectedSpecs) < maxCandidates {
		hubEdges := append([]StratumEdge(nil), beforeGraph.Edges...)
		sort.Slice(hubEdges, func(i, j int) bool {
			caI := modMetricsByID[hubEdges[i].To].Ca
			caJ := modMetricsByID[hubEdges[j].To].Ca
			if caI != caJ {
				return caI > caJ
			}
			if hubEdges[i].From != hubEdges[j].From {
				return hubEdges[i].From < hubEdges[j].From
			}
			return hubEdges[i].To < hubEdges[j].To
		})
		for _, he := range hubEdges {
			if len(selectedSpecs) >= maxCandidates || len(selectedSpecs) >= 6 {
				break
			}
			p := CounterfactualPerturbation{Op: "omit_edge", From: he.From, To: he.To, Stratum: stratum}
			if !inScope(p) {
				continue
			}
			spec := rawCandidateSpec{
				perturbation: p,
				origins:      []string{"observed_hub_edge"},
				canonicalKey: canonicalPerturbationKey(p),
				dedupKey:     perturbationEffectDedupKey(p),
			}
			if tryAdd(spec) {
				if !uniqueAll[spec.dedupKey] {
					uniqueAll[spec.dedupKey] = true
					totalEnumeratedBeforeCap++
				}
			}
		}
	}

	evaluated := make([]DesignSpaceCandidate, 0, len(selectedSpecs))
	for _, spec := range selectedSpecs {
		cf, cfErr := EvaluateCounterfactual(isolatedMesh, spec.perturbation)
		if cfErr != nil {
			return DesignSpaceResult{}, cfErr
		}
		afterGraph := subtractStratumEdges(beforeGraph, cf.RemovedEdges)
		afterHHIIn, afterMaxCBDir := computeHHIInAndMaxCBDir(afterGraph)
		deltaHHIIn := diffFloatPtr(afterHHIIn, beforeHHIIn)
		deltaMaxCBDir := round6(afterMaxCBDir - beforeMaxCBDir)

		cutEndpoints := make(map[string]bool)
		if cf.IsolatedModule != "" {
			cutEndpoints[cf.IsolatedModule] = true
		}
		for _, re := range cf.RemovedEdges {
			cutEndpoints[re.From] = true
			cutEndpoints[re.To] = true
		}
		affectedModSet := make(map[string]bool, len(cutEndpoints)*2)
		for ep := range cutEndpoints {
			affectedModSet[ep] = true
			if idx, ok := beforeGraph.IdxOf[ep]; ok {
				for _, depIdx := range beforeGraph.InAdj[idx] {
					affectedModSet[beforeGraph.Nodes[depIdx]] = true
				}
			}
		}

		affectedCanonicalIDs := make([]string, 0, len(affectedModSet))
		affectedUnprovenCount := 0
		touchedSpecsSet := make(map[string]bool)
		touchedTasksSet := make(map[string]bool)
		provenanceClaims := make(map[string]int)
		directObligations := 0

		affectedModList := sortedBoolKeys(affectedModSet)
		for _, modID := range affectedModList {
			comp := beforeGraph.NodeByID[modID]
			cid := canonicalModuleID(comp)
			affectedCanonicalIDs = append(affectedCanonicalIDs, cid)
			if unprovenOrStale[cid] || unprovenOrStale[modID] {
				affectedUnprovenCount++
			}
			for _, b := range bindingsByModID[modID] {
				bHasExplicit := false
				for _, sp := range b.LinkedSpecs {
					s := strings.TrimSpace(sp)
					if s != "" {
						touchedSpecsSet[s] = true
						bHasExplicit = true
					}
				}
				for _, tk := range b.LinkedTasks {
					t := strings.TrimSpace(tk)
					if t != "" {
						touchedTasksSet[t] = true
						bHasExplicit = true
					}
				}
				if b.ClaimsCount > 0 {
					bHasExplicit = true
					prov := strings.TrimSpace(b.ProvenanceNotes)
					if prov != "" {
						if b.ClaimsCount > provenanceClaims[prov] {
							provenanceClaims[prov] = b.ClaimsCount
						}
					} else {
						directObligations += b.ClaimsCount
					}
				}
				stLower := strings.ToLower(strings.TrimSpace(b.Status))
				if !bHasExplicit && stLower != "" && stLower != "unlinked" && stLower != "unavailable" {
					directObligations++
				}
			}
		}
		sort.Strings(affectedCanonicalIDs)
		touchedSpecs := sortedBoolKeys(touchedSpecsSet)
		touchedTasks := sortedBoolKeys(touchedTasksSet)
		claimsTotal := directObligations
		for _, c := range provenanceClaims {
			claimsTotal += c
		}
		touchedGovBindingsCount := len(touchedSpecs) + len(touchedTasks) + claimsTotal

		sdpCascadeCount := len(cf.Delta.SDPCreatedByCascade)
		cls := classifySensitivity(
			cf.Delta.ExtraComponentSplits,
			sdpCascadeCount,
			cf.Delta.SCCSplitDetected,
			cf.Delta.DeltaSDPNet,
			cf.Delta.DeltaSCCNodes,
		)

		families := CandidateObjectiveFamilies{
			Coupling: CouplingObjectives{
				DeltaReachabilityPairs: cf.Delta.DeltaReachabilityPairs,
				AfterEdges:             cf.After.EDir,
			},
			DependencyCycles: DependencyCycleObjectives{
				AfterSCCNodes:    cf.After.SCCNodes,
				AfterSCCCount:    cf.After.SCCCount,
				DeltaSCCNodes:    cf.Delta.DeltaSCCNodes,
				AfterBeta1:       cf.After.Beta1,
				DeltaBeta1:       cf.Delta.DeltaBeta1,
				SCCSplitDetected: cf.Delta.SCCSplitDetected,
			},
			StructuralConcentration: StructuralConcentrationObjectives{
				AfterHHIIn:    afterHHIIn,
				DeltaHHIIn:    deltaHHIIn,
				AfterMaxCBDir: afterMaxCBDir,
				DeltaMaxCBDir: deltaMaxCBDir,
			},
			InterfaceStability: InterfaceStabilityObjectives{
				AfterSDPViolations:       cf.After.SDPCount,
				DeltaSDPNet:              cf.Delta.DeltaSDPNet,
				SDPEliminatedCount:       len(cf.Delta.SDPEliminated),
				SDPCreatedByCascadeCount: sdpCascadeCount,
			},
			GovernedWorkScope: GovernedWorkScopeObjectives{
				AffectedModulesCount:           len(affectedCanonicalIDs),
				AffectedUnprovenCount:          affectedUnprovenCount,
				CutEdgesCount:                  len(cf.RemovedEdges),
				TouchedGovernanceBindingsCount: touchedGovBindingsCount,
				AffectedModuleIDs:              affectedCanonicalIDs,
				TouchedGovernanceSpecs:         touchedSpecs,
				TouchedGovernanceTasks:         touchedTasks,
			},
		}

		objVec := buildObjectiveVector(families)
		origins := append([]string(nil), spec.origins...)
		sort.Strings(origins)

		candID := stableCandidateID(spec.perturbation, spec.canonicalKey)
		evaluated = append(evaluated, DesignSpaceCandidate{
			CandidateID:        candID,
			CanonicalOpKey:     spec.canonicalKey,
			Label:              buildCandidateLabel(spec.perturbation, origins),
			Origins:            origins,
			Perturbation:       cf.Perturbation,
			PerturbationDigest: cf.PerturbationDigest,
			RemovedEdges:       cf.RemovedEdges,
			Classification:     cls,
			DeltaBeta0:         cf.Delta.DeltaBeta0,
			ExtraSplits:        cf.Delta.ExtraComponentSplits,
			Objectives:         families,
			ObjectiveVector:    objVec,
			DominatedBy:        []string{},
			DominanceWitnesses: []DominanceWitness{},
		})
	}

	ranked, frontierIDs, frontCount, err := ComputeParetoRanks(evaluated, selectedObjectives)
	if err != nil {
		return DesignSpaceResult{}, err
	}

	baseline := DesignSpaceBaselineSnapshot{
		V:                 beforeMetrics.V,
		EDir:              beforeMetrics.EDir,
		EUndir:            beforeMetrics.EUndir,
		Beta0:             beforeMetrics.Beta0,
		Beta1:             beforeMetrics.Beta1,
		SCCCount:          len(beforeMetrics.SCCs),
		SCCNodes:          beforeSCCNodes,
		SDPViolations:     len(beforeMetrics.SDPViolations),
		ReachabilityPairs: beforeReach,
		HHIIn:             beforeHHIIn,
		MaxCBDir:          beforeMaxCBDir,
		ObservedUnproven:  fourReality.ObservedUnproven.Count,
		ProvenStale:       fourReality.ProvenStale.Count,
	}

	contract := DesignSpaceEpistemicContract{
		EpistemicClass:            DesignSpaceEpistemicClass,
		ParetoGuardrail:           DesignSpaceParetoGuardrail,
		MutatesRepository:         false,
		ImpliesRuntimeCausality:   false,
		ImpliesFailureProbability: false,
		ImpliesGovernanceApproval: false,
		GovernanceAuthority:       DesignSpaceGovernanceAuthority,
		SelectedObjectives:        selectedObjectives,
		OmittedObjectives:         omittedObjectives,
	}

	res := DesignSpaceResult{
		SchemaVersion:            DesignSpaceSchemaVersion,
		GeneratedAt:              time.Now().UTC().Format(time.RFC3339),
		ReadOnly:                 true,
		EpistemicContract:        contract,
		Repository:               isolatedMesh.Repository,
		RepoScope:                isolatedMesh.RepoScope,
		Rev:                      isolatedMesh.Revision.SHA,
		TreeSHA:                  isolatedMesh.Revision.TreeSHA,
		Stratum:                  stratum,
		OverlayStatus:            overlayStatus,
		Baseline:                 baseline,
		ObjectiveRegistry:        AllowedDesignSpaceObjectives(),
		SelectedObjectives:       selectedObjectives,
		OmittedObjectives:        omittedObjectives,
		MaxCandidatesCap:         maxCandidates,
		TotalEnumeratedBeforeCap: totalEnumeratedBeforeCap,
		CandidatesTruncated:      totalEnumeratedBeforeCap > len(ranked),
		SkippedOversizeMFASCount: skippedOversizeMFAS,
		CandidateCount:           len(ranked),
		ParetoFrontCount:         frontCount,
		ParetoFrontierIDs:        frontierIDs,
		Candidates:               ranked,
	}

	res.AmnionBrief = BuildDesignSpaceAmnionBrief(res, isolatedMesh.Coverage)
	res.ComputeMs = math.Round(float64(time.Since(t0).Microseconds())/10.0) / 100.0
	return res, nil
}

func buildObjectiveVector(f CandidateObjectiveFamilies) map[string]*float64 {
	vec := map[string]*float64{
		"after_scc_nodes":          floatPtr(float64(f.DependencyCycles.AfterSCCNodes)),
		"after_beta_1":             floatPtr(float64(f.DependencyCycles.AfterBeta1)),
		"after_sdp_violations":     floatPtr(float64(f.InterfaceStability.AfterSDPViolations)),
		"after_hhi_in":             nil,
		"after_max_cb_dir":         floatPtr(f.StructuralConcentration.AfterMaxCBDir),
		"delta_reachability_pairs": floatPtr(float64(f.Coupling.DeltaReachabilityPairs)),
		"affected_modules_count":   floatPtr(float64(f.GovernedWorkScope.AffectedModulesCount)),
		"affected_unproven_count":  floatPtr(float64(f.GovernedWorkScope.AffectedUnprovenCount)),
		"cut_edges_count":          floatPtr(float64(f.GovernedWorkScope.CutEdgesCount)),
	}
	if f.StructuralConcentration.AfterHHIIn != nil {
		vec["after_hhi_in"] = floatPtr(*f.StructuralConcentration.AfterHHIIn)
	}
	return vec
}

func candidateObjectiveValue(c DesignSpaceCandidate, obj string) (float64, bool) {
	if c.ObjectiveVector != nil {
		if ptr, exists := c.ObjectiveVector[obj]; exists {
			if ptr == nil {
				return 0, false
			}
			return *ptr, true
		}
	}
	switch obj {
	case "after_scc_nodes":
		return float64(c.Objectives.DependencyCycles.AfterSCCNodes), true
	case "after_beta_1":
		return float64(c.Objectives.DependencyCycles.AfterBeta1), true
	case "after_sdp_violations":
		return float64(c.Objectives.InterfaceStability.AfterSDPViolations), true
	case "after_hhi_in":
		if c.Objectives.StructuralConcentration.AfterHHIIn == nil {
			return 0, false
		}
		return *c.Objectives.StructuralConcentration.AfterHHIIn, true
	case "after_max_cb_dir":
		return c.Objectives.StructuralConcentration.AfterMaxCBDir, true
	case "delta_reachability_pairs":
		return float64(c.Objectives.Coupling.DeltaReachabilityPairs), true
	case "affected_modules_count":
		return float64(c.Objectives.GovernedWorkScope.AffectedModulesCount), true
	case "affected_unproven_count":
		return float64(c.Objectives.GovernedWorkScope.AffectedUnprovenCount), true
	case "cut_edges_count":
		return float64(c.Objectives.GovernedWorkScope.CutEdgesCount), true
	default:
		return 0, false
	}
}

func StrictParetoDominates(a, b DesignSpaceCandidate, selectedObjectives []string) (bool, []string) {
	strictlyBetter := make([]string, 0, len(selectedObjectives))
	for _, obj := range selectedObjectives {
		va, okA := candidateObjectiveValue(a, obj)
		vb, okB := candidateObjectiveValue(b, obj)
		if !okA || !okB || math.IsNaN(va) || math.IsInf(va, 0) || math.IsNaN(vb) || math.IsInf(vb, 0) {
			return false, nil
		}
		if va > vb+ParetoFloatTolerance {
			return false, nil
		}
		if va < vb-ParetoFloatTolerance {
			strictlyBetter = append(strictlyBetter, obj)
		}
	}
	if len(strictlyBetter) == 0 {
		return false, nil
	}
	return true, strictlyBetter
}

func ComputeParetoRanks(
	input []DesignSpaceCandidate,
	selectedObjectives []string,
) ([]DesignSpaceCandidate, []string, int, error) {
	selected, _, err := ValidateSelectedObjectives(selectedObjectives)
	if err != nil {
		return nil, nil, 0, err
	}

	m := len(input)
	if m == 0 {
		return []DesignSpaceCandidate{}, []string{}, 0, nil
	}

	cands := make([]DesignSpaceCandidate, m)
	for i := range input {
		cp := input[i]
		if cp.ObjectiveVector == nil {
			cp.ObjectiveVector = buildObjectiveVector(cp.Objectives)
		}
		cp.ParetoRank = 0
		cp.IsParetoOptimal = false
		cp.DominatedBy = []string{}
		cp.DominanceWitnesses = []DominanceWitness{}
		cands[i] = cp
	}

	domMatrix := make([][]bool, m)
	for i := 0; i < m; i++ {
		domMatrix[i] = make([]bool, m)
	}
	for i := 0; i < m; i++ {
		for j := 0; j < m; j++ {
			if i == j {
				continue
			}
			ok, betterOn := StrictParetoDominates(cands[i], cands[j], selected)
			if !ok {
				continue
			}
			domMatrix[i][j] = true
			comps := make([]ObjectiveCompare, 0, len(selected))
			for _, obj := range selected {
				var domPtr, candPtr *float64
				if va, okA := candidateObjectiveValue(cands[i], obj); okA {
					domPtr = floatPtr(va)
				}
				if vb, okB := candidateObjectiveValue(cands[j], obj); okB {
					candPtr = floatPtr(vb)
				}
				comps = append(comps, ObjectiveCompare{
					Objective:      obj,
					DominatorValue: domPtr,
					CandidateValue: candPtr,
				})
			}
			cands[j].DominatedBy = append(cands[j].DominatedBy, cands[i].CandidateID)
			cands[j].DominanceWitnesses = append(cands[j].DominanceWitnesses, DominanceWitness{
				DominatorID:       cands[i].CandidateID,
				StrictlyBetterOn:  betterOn,
				MetricComparisons: comps,
			})
		}
	}

	for j := 0; j < m; j++ {
		sort.Strings(cands[j].DominatedBy)
		sort.Slice(cands[j].DominanceWitnesses, func(a, b int) bool {
			return cands[j].DominanceWitnesses[a].DominatorID < cands[j].DominanceWitnesses[b].DominatorID
		})
	}

	assigned := make([]bool, m)
	assignedCount := 0
	rank := 1
	frontCount := 0
	for assignedCount < m {
		front := make([]int, 0)
		for j := 0; j < m; j++ {
			if assigned[j] {
				continue
			}
			domInRemaining := false
			for i := 0; i < m; i++ {
				if assigned[i] || i == j {
					continue
				}
				if domMatrix[i][j] {
					domInRemaining = true
					break
				}
			}
			if !domInRemaining {
				front = append(front, j)
			}
		}
		if len(front) == 0 {
			for j := 0; j < m; j++ {
				if !assigned[j] {
					front = append(front, j)
				}
			}
		}
		for _, idx := range front {
			assigned[idx] = true
			assignedCount++
			cands[idx].ParetoRank = rank
			cands[idx].IsParetoOptimal = (rank == 1)
		}
		frontCount = rank
		rank++
	}

	sort.Slice(cands, func(i, j int) bool {
		if cands[i].ParetoRank != cands[j].ParetoRank {
			return cands[i].ParetoRank < cands[j].ParetoRank
		}
		if cands[i].Objectives.DependencyCycles.AfterSCCNodes != cands[j].Objectives.DependencyCycles.AfterSCCNodes {
			return cands[i].Objectives.DependencyCycles.AfterSCCNodes < cands[j].Objectives.DependencyCycles.AfterSCCNodes
		}
		if cands[i].Objectives.InterfaceStability.AfterSDPViolations != cands[j].Objectives.InterfaceStability.AfterSDPViolations {
			return cands[i].Objectives.InterfaceStability.AfterSDPViolations < cands[j].Objectives.InterfaceStability.AfterSDPViolations
		}
		if cands[i].Objectives.GovernedWorkScope.AffectedModulesCount != cands[j].Objectives.GovernedWorkScope.AffectedModulesCount {
			return cands[i].Objectives.GovernedWorkScope.AffectedModulesCount < cands[j].Objectives.GovernedWorkScope.AffectedModulesCount
		}
		return cands[i].CandidateID < cands[j].CandidateID
	})

	frontierIDs := make([]string, 0)
	for _, c := range cands {
		if c.ParetoRank == 1 {
			frontierIDs = append(frontierIDs, c.CandidateID)
		}
	}

	return cands, frontierIDs, frontCount, nil
}

func BuildDesignSpaceAmnionBrief(res DesignSpaceResult, coverage CodebaseCoverageDisclosure) DesignSpaceAmnionBrief {
	shortRev := res.Rev
	if len(shortRev) > 10 {
		shortRev = shortRev[:10]
	}

	frontier := make([]DesignSpaceCandidate, 0, len(res.ParetoFrontierIDs))
	for _, c := range res.Candidates {
		if c.IsParetoOptimal {
			frontier = append(frontier, c)
		}
	}

	headline := fmt.Sprintf(
		"Design space (%s@%s, %s): %d Rank-1 Pareto alternatives out of %d hypothetical candidates across [%s]",
		res.Repository, shortRev, res.Stratum, len(frontier), res.CandidateCount, strings.Join(res.SelectedObjectives, ", "),
	)

	var baselineSummary string
	if len(frontier) == 0 {
		baselineSummary = fmt.Sprintf(
			"Baseline %s has V=%d, E_dir=%d, Beta-1=%d, SCC nodes=%d (%d SCCs), SDP violations=%d, HHI_in=%s, max C_B^dir=%.4f. Zero subtractive structural alternatives were enumerated.",
			res.Stratum, res.Baseline.V, res.Baseline.EDir, res.Baseline.Beta1,
			res.Baseline.SCCNodes, res.Baseline.SCCCount, res.Baseline.SDPViolations,
			formatOptionalFloat(res.Baseline.HHIIn), res.Baseline.MaxCBDir,
		)
	} else {
		minSCC := frontier[0].Objectives.DependencyCycles.AfterSCCNodes
		minSDP := frontier[0].Objectives.InterfaceStability.AfterSDPViolations
		minScope := frontier[0].Objectives.GovernedWorkScope.AffectedModulesCount
		maxScope := minScope
		for _, f := range frontier[1:] {
			if f.Objectives.DependencyCycles.AfterSCCNodes < minSCC {
				minSCC = f.Objectives.DependencyCycles.AfterSCCNodes
			}
			if f.Objectives.InterfaceStability.AfterSDPViolations < minSDP {
				minSDP = f.Objectives.InterfaceStability.AfterSDPViolations
			}
			if f.Objectives.GovernedWorkScope.AffectedModulesCount < minScope {
				minScope = f.Objectives.GovernedWorkScope.AffectedModulesCount
			}
			if f.Objectives.GovernedWorkScope.AffectedModulesCount > maxScope {
				maxScope = f.Objectives.GovernedWorkScope.AffectedModulesCount
			}
		}
		baselineSummary = fmt.Sprintf(
			"Baseline %s observes V=%d, E_dir=%d, Beta-1=%d, SCC nodes=%d (%d SCCs), SDP violations=%d, HHI_in=%s, max C_B^dir=%.4f. Across %d Rank-1 Pareto alternatives (%d total fronts), hypothetical isolated copies reach as low as %d SCC nodes and %d SDP violations with affected module scope spanning %d..%d modules (strictly relative to selected objectives: %s).",
			res.Stratum, res.Baseline.V, res.Baseline.EDir, res.Baseline.Beta1,
			res.Baseline.SCCNodes, res.Baseline.SCCCount, res.Baseline.SDPViolations,
			formatOptionalFloat(res.Baseline.HHIIn), res.Baseline.MaxCBDir,
			len(frontier), res.ParetoFrontCount, minSCC, minSDP, minScope, maxScope,
			strings.Join(res.SelectedObjectives, ", "),
		)
	}

	type scoredPair struct {
		highlight DesignSpaceTradeoffHighlight
		priority  int
	}
	rawPairs := make([]scoredPair, 0)
	for i := 0; i < len(frontier); i++ {
		for j := i + 1; j < len(frontier); j++ {
			a, b := frontier[i], frontier[j]
			aBetter := make([]string, 0, len(res.SelectedObjectives))
			bBetter := make([]string, 0, len(res.SelectedObjectives))
			aDetails := make([]string, 0)
			bDetails := make([]string, 0)
			for _, obj := range res.SelectedObjectives {
				va, okA := candidateObjectiveValue(a, obj)
				vb, okB := candidateObjectiveValue(b, obj)
				if !okA || !okB {
					continue
				}
				if va < vb-ParetoFloatTolerance {
					aBetter = append(aBetter, obj)
					aDetails = append(aDetails, fmt.Sprintf("%s: %s vs %s", obj, formatObjectiveNum(obj, va), formatObjectiveNum(obj, vb)))
				} else if vb < va-ParetoFloatTolerance {
					bBetter = append(bBetter, obj)
					bDetails = append(bDetails, fmt.Sprintf("%s: %s vs %s", obj, formatObjectiveNum(obj, vb), formatObjectiveNum(obj, va)))
				}
			}
			if len(aBetter) == 0 || len(bBetter) == 0 {
				continue
			}
			prio := len(aBetter) + len(bBetter)
			if a.Perturbation.Op != b.Perturbation.Op {
				prio += 10
			}
			summary := fmt.Sprintf(
				"%s improves [%s] relative to %s, whereas %s improves [%s].",
				a.Label, strings.Join(aDetails, ", "), b.Label, b.Label, strings.Join(bDetails, ", "),
			)
			rawPairs = append(rawPairs, scoredPair{
				highlight: DesignSpaceTradeoffHighlight{
					CandidateAID:      a.CandidateID,
					CandidateALabel:   a.Label,
					CandidateBID:      b.CandidateID,
					CandidateBLabel:   b.Label,
					ABetterObjectives: aBetter,
					BBetterObjectives: bBetter,
					Summary:           summary,
				},
				priority: prio,
			})
		}
	}
	sort.Slice(rawPairs, func(i, j int) bool {
		if rawPairs[i].priority != rawPairs[j].priority {
			return rawPairs[i].priority > rawPairs[j].priority
		}
		if rawPairs[i].highlight.CandidateAID != rawPairs[j].highlight.CandidateAID {
			return rawPairs[i].highlight.CandidateAID < rawPairs[j].highlight.CandidateAID
		}
		return rawPairs[i].highlight.CandidateBID < rawPairs[j].highlight.CandidateBID
	})
	const maxTradeoffHighlights = 6
	tradeoffs := make([]DesignSpaceTradeoffHighlight, 0, minInt(len(rawPairs), maxTradeoffHighlights))
	for i := 0; i < len(rawPairs) && i < maxTradeoffHighlights; i++ {
		tradeoffs = append(tradeoffs, rawPairs[i].highlight)
	}

	hazards := make([]DesignSpaceHazardFlag, 0)
	for _, c := range res.Candidates {
		if c.ExtraSplits > 0 {
			hazards = append(hazards, DesignSpaceHazardFlag{
				CandidateID:         c.CandidateID,
				Label:               c.Label,
				HazardKind:          SensitivityClassFragilityCliff,
				ExtraSplits:         c.ExtraSplits,
				SDPCreatedByCascade: c.Objectives.InterfaceStability.SDPCreatedByCascadeCount,
				SCCSplitDetected:    c.Objectives.DependencyCycles.SCCSplitDetected,
				IsParetoOptimal:     c.IsParetoOptimal,
				Detail: fmt.Sprintf(
					"Fragility cliff on isolated copy: %s causes %+d extra connected-component split(s) (delta_beta_0=%+d).",
					c.Label, c.ExtraSplits, c.DeltaBeta0,
				),
			})
		}
		if c.Objectives.InterfaceStability.SDPCreatedByCascadeCount > 0 || c.Objectives.DependencyCycles.SCCSplitDetected {
			detailParts := make([]string, 0, 2)
			if c.Objectives.InterfaceStability.SDPCreatedByCascadeCount > 0 {
				detailParts = append(detailParts, fmt.Sprintf("creates %d cascade SDP violation(s) (net delta_sdp=%+d)",
					c.Objectives.InterfaceStability.SDPCreatedByCascadeCount, c.Objectives.InterfaceStability.DeltaSDPNet))
			}
			if c.Objectives.DependencyCycles.SCCSplitDetected {
				detailParts = append(detailParts, "fragments an SCC into multiple smaller SCCs")
			}
			hazards = append(hazards, DesignSpaceHazardFlag{
				CandidateID:         c.CandidateID,
				Label:               c.Label,
				HazardKind:          SensitivityClassReboundTrap,
				ExtraSplits:         c.ExtraSplits,
				SDPCreatedByCascade: c.Objectives.InterfaceStability.SDPCreatedByCascadeCount,
				SCCSplitDetected:    c.Objectives.DependencyCycles.SCCSplitDetected,
				IsParetoOptimal:     c.IsParetoOptimal,
				Detail:              fmt.Sprintf("Rebound trap on isolated copy: %s %s.", c.Label, strings.Join(detailParts, " and ")),
			})
		}
	}

	limits := []string{
		DesignSpaceParetoGuardrail,
		fmt.Sprintf("Static extraction analyzed %d source files across %d committed tree entries (excluded: %d binary, %d vendor, %d generated). Dynamic runtime dispatch is never inferred.",
			coverage.AnalyzedSourceFiles, coverage.TotalTreeEntries, coverage.ExcludedBinaryFiles, coverage.ExcludedVendorFiles, coverage.ExcludedGeneratedFiles),
		fmt.Sprintf("Candidate exploration is strictly subtractive and bounded at %d candidates (%d enumerated before cap); omitted objectives (%s) were NOT included in Pareto dominance.",
			res.MaxCandidatesCap, res.TotalEnumeratedBeforeCap, strings.Join(res.OmittedObjectives, ", ")),
		DesignSpaceAuthorityBoundary,
	}
	if res.SkippedOversizeMFASCount > 0 {
		limits = append(limits, fmt.Sprintf("%d SCC MFAS cut set(s) exceeded the %d-edge counterfactual sever_cut_set bound and were omitted from cut-set candidates.",
			res.SkippedOversizeMFASCount, CounterfactualMaxCutSetEdges))
	}

	scopeSet := make(map[string]bool)
	for _, f := range frontier {
		for _, cid := range f.Objectives.GovernedWorkScope.AffectedModuleIDs {
			scopeSet[cid] = true
		}
	}
	scopeIDs := sortedBoolKeys(scopeSet)
	if len(scopeIDs) > 32 {
		scopeIDs = scopeIDs[:32]
	}

	var md strings.Builder
	fmt.Fprintf(&md, "# Read-Only Architectural Exploration Brief (%s@%s)\n\n", res.Repository, shortRev)
	fmt.Fprintf(&md, "- **Epistemic Class**: `%s`\n", DesignSpaceEpistemicClass)
	fmt.Fprintf(&md, "- **Stratum**: `%s` | **Selected Objectives (minimize)**: `%s`\n", res.Stratum, strings.Join(res.SelectedObjectives, ", "))
	fmt.Fprintf(&md, "- **Omitted Objectives**: `%s`\n", strings.Join(res.OmittedObjectives, ", "))
	fmt.Fprintf(&md, "- **Rank-1 Frontier Candidates (%d)**: %s\n", len(res.ParetoFrontierIDs), strings.Join(res.ParetoFrontierIDs, ", "))
	if len(hazards) > 0 {
		fmt.Fprintf(&md, "- **Hazards Flagged**: %d fragility cliff / rebound trap signal(s) observed on isolated copies\n", len(hazards))
	}
	fmt.Fprintf(&md, "\n> **Non-Authority Notice**: %s\n", DesignSpaceParetoGuardrail)
	fmt.Fprintf(&md, "> This template performs ZERO code execution and grants ZERO governance approval. Before modifying code, author an explicit Decapod intent, claim a todo, implement in an isolated workspace, and pass `decapod validate`.\n")

	return DesignSpaceAmnionBrief{
		Headline:                  headline,
		BaselineVsFrontierSummary: baselineSummary,
		PairwiseTradeoffs:         tradeoffs,
		HazardFlags:               hazards,
		ExplicitLimits:            limits,
		SuggestedGovernedIntentTemplate: DesignSpaceSuggestedIntentTemplate{
			Title:                     fmt.Sprintf("Evaluate %d Pareto structural alternatives on %s@%s", len(frontier), res.Repository, shortRev),
			Rev:                       res.Rev,
			Stratum:                   res.Stratum,
			SelectedObjectives:        append([]string(nil), res.SelectedObjectives...),
			FrontierCandidateIDs:      append([]string(nil), res.ParetoFrontierIDs...),
			AffectedScopeIDs:          scopeIDs,
			ExecutesHypotheticals:     false,
			ImpliesGovernanceApproval: false,
			TemplateMarkdown:          md.String(),
			AdjudicatorBoundary:       DesignSpaceAuthorityBoundary,
		},
		InterpretationBoundary: DesignSpaceAuthorityBoundary,
	}
}

func formatOptionalFloat(v *float64) string {
	if v == nil {
		return "null"
	}
	return fmt.Sprintf("%.4f", *v)
}

func formatObjectiveNum(obj string, v float64) string {
	switch obj {
	case "after_hhi_in", "after_max_cb_dir":
		return fmt.Sprintf("%.4f", v)
	default:
		return fmt.Sprintf("%d", int(math.Round(v)))
	}
}
