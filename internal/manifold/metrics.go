package manifold

import (
	"context"
	"fmt"
	"math"
	"sort"
	"strings"
	"sync"
	"time"
)

const (
	QuantitativeMetricsSchemaVersion = "darkmatter.quantitative_metrics.v1"
	MissingSemanticsNullNeverZero    = "null_never_zero"
)

type MetricRegistryEntry struct {
	ID               string   `json:"id"`
	Label            string   `json:"label"`
	Formula          string   `json:"formula"`
	Units            string   `json:"units"`
	Denominator      string   `json:"denominator"`
	Normalization    string   `json:"normalization"`
	Stratum          string   `json:"stratum"`
	InputEdgeTypes   []string `json:"input_edge_types"`
	InputEntityTypes []string `json:"input_entity_types"`
	Provenance       string   `json:"provenance"`
	Applicability    string   `json:"applicability"`
	Limitations      string   `json:"limitations"`
	MissingSemantics string   `json:"missing_semantics"`
}

type ModuleQuantitativeMetrics struct {
	ID          string   `json:"id"`
	CanonicalID string   `json:"canonical_id,omitempty"`
	Layer       string   `json:"layer"`
	Ca          int      `json:"ca"`
	Ce          int      `json:"ce"`
	Instability *float64 `json:"instability"`
	CBDir       float64  `json:"cb_dir"`
	CBUndir     float64  `json:"cb_undir"`
	InSCC       bool     `json:"in_scc"`
}

type SDPViolation struct {
	From     string  `json:"from"`
	To       string  `json:"to"`
	EdgeKind string  `json:"edge_kind"`
	IFrom    float64 `json:"i_from"`
	ITo      float64 `json:"i_to"`
	DeltaI   float64 `json:"delta_i"`
}

type StratumMetrics struct {
	Stratum             string                      `json:"stratum"`
	EdgeFilterRule      string                      `json:"edge_filter_rule"`
	V                   int                         `json:"v"`
	EDir                int                         `json:"e_dir"`
	EUndir              int                         `json:"e_undir"`
	Beta0               int                         `json:"beta_0"`
	IsolatedCount       int                         `json:"isolated_count"`
	GiantComponentSize  int                         `json:"giant_component_size"`
	Beta1               int                         `json:"beta_1"`
	TrianglesTotal      int                         `json:"triangles_total"`
	TrianglesTransitive int                         `json:"triangles_transitive"`
	TrianglesCyclic     int                         `json:"triangles_cyclic"`
	EulerChi            int                         `json:"euler_chi"`
	SCCs                [][]string                  `json:"sccs"`
	MutualTwoCycles     [][2]string                 `json:"mutual_two_cycles"`
	Modules             []ModuleQuantitativeMetrics `json:"modules"`
	SDPViolations       []SDPViolation              `json:"sdp_violations"`
	HDeg                *float64                    `json:"h_deg"`
	HDegNorm            *float64                    `json:"h_deg_norm"`
	HStruct             *float64                    `json:"h_struct"`
	HStructNorm         *float64                    `json:"h_struct_norm"`
	QLayer              *float64                    `json:"q_layer"`
	QOpt                *float64                    `json:"q_opt"`
	OptCommunities      [][]string                  `json:"opt_communities"`
	ConductanceByLayer  map[string]*float64         `json:"conductance_by_layer"`
	HHIIn               *float64                    `json:"hhi_in"`
	NEffIn              *float64                    `json:"n_eff_in"`
	HHIWeighted         *float64                    `json:"hhi_weighted"`
}

type StructuralDiff struct {
	Stratum         string         `json:"stratum"`
	BaseRevSHA      string         `json:"base_rev_sha"`
	TargetRevSHA    string         `json:"target_rev_sha"`
	DeltaV          int            `json:"delta_v"`
	DeltaEUndir     int            `json:"delta_e_undir"`
	DeltaBeta0      int            `json:"delta_beta_0"`
	DeltaBeta1      int            `json:"delta_beta_1"`
	DeltaTriangles  int            `json:"delta_triangles"`
	DeltaEulerChi   int            `json:"delta_euler_chi"`
	DeltaQLayer     *float64       `json:"delta_q_layer"`
	DeltaQOpt       *float64       `json:"delta_q_opt"`
	DeltaHStruct    *float64       `json:"delta_h_struct"`
	DeltaHHIIn      *float64       `json:"delta_hhi_in"`
	DeltaSDP        int            `json:"delta_sdp"`
	AddedSCCs       [][]string     `json:"added_sccs"`
	RemovedSCCs     [][]string     `json:"removed_sccs"`
	AddedSDPEdges   []SDPViolation `json:"added_sdp_edges"`
	RemovedSDPEdges []SDPViolation `json:"removed_sdp_edges"`
}

type FourRealityBucket struct {
	State     string   `json:"state"`
	Count     int      `json:"count"`
	EntityIDs []string `json:"entity_ids"`
	Basis     string   `json:"basis"`
}

type FourRealityTensor struct {
	IntendedUnobserved          FourRealityBucket `json:"intended_unobserved"`
	ObservedUnproven            FourRealityBucket `json:"observed_unproven"`
	ProvenStale                 FourRealityBucket `json:"proven_stale"`
	PotentialUntouched          FourRealityBucket `json:"potential_untouched"`
	VerifiedCurrent             FourRealityBucket `json:"verified_current"`
	UnobservedKnowledgeBoundary FourRealityBucket `json:"unobserved_knowledge_boundary"`
}

type CodebaseMetricsOptions struct {
	RepoRoot      string
	Rev           string
	CompareRev    string
	PinnedHeadSHA string
}

type QuantitativeMetricsResponse struct {
	SchemaVersion      string                     `json:"schema_version"`
	GeneratedAt        string                     `json:"generated_at"`
	ReadOnly           bool                       `json:"read_only"`
	Repository         string                     `json:"repository"`
	RepoScope          string                     `json:"repo_scope"`
	Revision           CodebaseRevisionMeta       `json:"revision"`
	CompareRevision    *CodebaseRevisionMeta      `json:"compare_revision,omitempty"`
	MetricRegistry     []MetricRegistryEntry      `json:"metric_registry"`
	CodeGraph          StratumMetrics             `json:"code_graph"`
	FullGraph          StratumMetrics             `json:"full_graph"`
	StructuralDiff     *StructuralDiff            `json:"structural_diff,omitempty"`
	FullStructuralDiff *StructuralDiff            `json:"full_structural_diff,omitempty"`
	FourReality        FourRealityTensor          `json:"four_reality"`
	Coverage           CodebaseCoverageDisclosure `json:"coverage"`
	ComputeMs          float64                    `json:"compute_ms"`
}

func round6(v float64) float64 {
	if math.IsNaN(v) || math.IsInf(v, 0) {
		return 0
	}
	r := math.Round(v*1e6) / 1e6
	if r == 0 {
		return 0
	}
	return r
}

func floatPtr(v float64) *float64 {
	r := round6(v)
	return &r
}

func diffFloatPtr(target, base *float64) *float64 {
	if target == nil || base == nil {
		return nil
	}
	return floatPtr(*target - *base)
}

func DefaultMetricRegistry() []MetricRegistryEntry {
	dualEdges := []string{"import", "contract", "schema", "spec_ref", "ci_validates", "infra_provisions"}
	codeEntity := []string{"codebase_component"}
	treeProv := "committed_git_tree_static_extraction"
	return []MetricRegistryEntry{
		{
			ID:               "beta_0",
			Label:            "Connected Components (Beta-0)",
			Formula:          "count of connected components in undirected projection G_u",
			Units:            "components",
			Denominator:      "none (exact count)",
			Normalization:    "unnormalized",
			Stratum:          "dual (code_graph, full_graph)",
			InputEdgeTypes:   dualEdges,
			InputEntityTypes: codeEntity,
			Provenance:       treeProv,
			Applicability:    "defined for all |V| >= 0 over present committed components",
			Limitations:      "Static dependency projection only; dynamic runtime dispatch is not inferred.",
			MissingSemantics: MissingSemanticsNullNeverZero,
		},
		{
			ID:               "beta_1",
			Label:            "Cyclomatic 1-Skeleton Betti Number (Beta-1)",
			Formula:          "|E_undir| - |V| + beta_0",
			Units:            "independent cycles",
			Denominator:      "none (exact integer invariant)",
			Normalization:    "unnormalized",
			Stratum:          "dual (code_graph, full_graph)",
			InputEdgeTypes:   dualEdges,
			InputEntityTypes: codeEntity,
			Provenance:       treeProv,
			Applicability:    "defined for all |V| >= 0 over undirected 1-skeleton projection",
			Limitations:      "Counts undirected cycle rank; pair with Tarjan SCCs for directed circularity.",
			MissingSemantics: MissingSemanticsNullNeverZero,
		},
		{
			ID:               "triangles_decomposition",
			Label:            "Triangle Motif Decomposition (Transitive vs Cyclic)",
			Formula:          "T_total = T_transitive + T_cyclic over undirected 3-cliques",
			Units:            "triangles",
			Denominator:      "none (exact count)",
			Normalization:    "unnormalized",
			Stratum:          "dual (code_graph, full_graph)",
			InputEdgeTypes:   dualEdges,
			InputEntityTypes: codeEntity,
			Provenance:       treeProv,
			Applicability:    "requires |V| >= 3 for non-zero 3-cliques (0 when |V| < 3)",
			Limitations:      "Sensitive to missing inter-language static edges.",
			MissingSemantics: MissingSemanticsNullNeverZero,
		},
		{
			ID:               "euler_chi",
			Label:            "2-Skeleton Euler Characteristic (Chi)",
			Formula:          "|V| - |E_undir| + T_total",
			Units:            "topological index",
			Denominator:      "none (exact integer invariant)",
			Normalization:    "unnormalized",
			Stratum:          "dual (code_graph, full_graph)",
			InputEdgeTypes:   dualEdges,
			InputEntityTypes: codeEntity,
			Provenance:       treeProv,
			Applicability:    "defined for all |V| >= 0 over discrete 2-clique complex",
			Limitations:      "Discrete 2-clique complex invariant; does not imply continuous manifold smoothness.",
			MissingSemantics: MissingSemanticsNullNeverZero,
		},
		{
			ID:               "cb_dir",
			Label:            "Directed Brandes Betweenness Centrality",
			Formula:          "C_B^dir(v) = sum_{s!=v!=t} (sigma_st(v)/sigma_st) / ((|V|-1)(|V|-2))",
			Units:            "normalized shortest-path share [0,1]",
			Denominator:      "(|V|-1)(|V|-2) for |V| >= 3",
			Normalization:    "0..1 directed pair count",
			Stratum:          "dual (code_graph, full_graph)",
			InputEdgeTypes:   dualEdges,
			InputEntityTypes: codeEntity,
			Provenance:       treeProv,
			Applicability:    "defined for |V| >= 3; undefined for |V| < 3 (zero pair normalization denominator)",
			Limitations:      "Undefined for |V| < 3; unweighted shortest paths highlight structural choke points, not defect rates.",
			MissingSemantics: MissingSemanticsNullNeverZero,
		},
		{
			ID:               "cb_undir",
			Label:            "Undirected Brandes Betweenness Centrality",
			Formula:          "C_B^undir(v) = sum_{s<t, s!=v!=t} (sigma_st(v)/sigma_st) / ((|V|-1)(|V|-2)/2)",
			Units:            "normalized shortest-path share [0,1]",
			Denominator:      "(|V|-1)(|V|-2)/2 for |V| >= 3",
			Normalization:    "0..1 unordered pair count",
			Stratum:          "dual (code_graph, full_graph)",
			InputEdgeTypes:   dualEdges,
			InputEntityTypes: codeEntity,
			Provenance:       treeProv,
			Applicability:    "defined for |V| >= 3; undefined for |V| < 3 (zero pair normalization denominator)",
			Limitations:      "Undefined for |V| < 3; inspect code_graph separately from full_graph so spec_ref hubs do not dominate.",
			MissingSemantics: MissingSemanticsNullNeverZero,
		},
		{
			ID:               "instability",
			Label:            "Martin Instability Index (I)",
			Formula:          "I(m) = Ce(m) / (Ca(m) + Ce(m))",
			Units:            "ratio [0,1]",
			Denominator:      "Ca(m) + Ce(m) > 0 (null when 0)",
			Normalization:    "0 (maximally stable) to 1 (maximally instable)",
			Stratum:          "dual (code_graph, full_graph)",
			InputEdgeTypes:   dualEdges,
			InputEntityTypes: codeEntity,
			Provenance:       treeProv,
			Applicability:    "defined per module when Ca(m) + Ce(m) > 0; null for isolated modules",
			Limitations:      "Null for isolated modules with zero incident edges; never coerced to 0.",
			MissingSemantics: MissingSemanticsNullNeverZero,
		},
		{
			ID:               "sdp_violations",
			Label:            "Stable Dependencies Principle Violations",
			Formula:          "directed edge u -> v where I(u) < I(v); delta_i = I(v) - I(u)",
			Units:            "violation edges and delta_i [0,1]",
			Denominator:      "directed edges with defined I(u) and I(v)",
			Normalization:    "unnormalized edge list",
			Stratum:          "dual (code_graph, full_graph)",
			InputEdgeTypes:   dualEdges,
			InputEntityTypes: codeEntity,
			Provenance:       treeProv,
			Applicability:    "defined over directed edges u -> v where both I(u) and I(v) are defined",
			Limitations:      "Structural indicator of stability inversion; deliberate extension points may require inspection.",
			MissingSemantics: MissingSemanticsNullNeverZero,
		},
		{
			ID:               "h_deg",
			Label:            "Degree Distribution Shannon Entropy",
			Formula:          "H_deg = -sum_{deg(v)>0} p_v log2(p_v), p_v = deg(v) / (2|E_undir|)",
			Units:            "bits",
			Denominator:      "2|E_undir| > 0 (null when |E_undir| == 0)",
			Normalization:    "H_deg_norm = H_deg / log2(|V_connected|) when |V_connected| > 1",
			Stratum:          "dual (code_graph, full_graph)",
			InputEdgeTypes:   dualEdges,
			InputEntityTypes: codeEntity,
			Provenance:       treeProv,
			Applicability:    "defined when |E_undir| > 0 (null when |E_undir| == 0); H_deg_norm requires |V_connected| > 1",
			Limitations:      "Null when no undirected edges are recorded.",
			MissingSemantics: MissingSemanticsNullNeverZero,
		},
		{
			ID:               "h_struct",
			Label:            "Structural Degree-Sequence Entropy",
			Formula:          "H_struct = -sum_k P(k) log2(P(k)), P(k) = count(deg==k)/|V|",
			Units:            "bits",
			Denominator:      "|V| > 0 (null when |V| == 0)",
			Normalization:    "H_struct_norm = H_struct / log2(|V|) when |V| > 1",
			Stratum:          "dual (code_graph, full_graph)",
			InputEdgeTypes:   dualEdges,
			InputEntityTypes: codeEntity,
			Provenance:       treeProv,
			Applicability:    "defined when |V| > 0 (null when |V| == 0); H_struct_norm requires |V| > 1",
			Limitations:      "Null on empty graphs; depends on module decomposition granularity.",
			MissingSemantics: MissingSemanticsNullNeverZero,
		},
		{
			ID:               "q_layer",
			Label:            "Declared Layer Modularity (Q_layer)",
			Formula:          "sum_c [ (e_c / m) - (a_c / (2m))^2 ] over declared component layers",
			Units:            "modularity [-0.5, 1.0]",
			Denominator:      "m = |E_undir| > 0 (null when m == 0)",
			Normalization:    "standard Newman-Girvan modularity",
			Stratum:          "dual (code_graph, full_graph)",
			InputEdgeTypes:   dualEdges,
			InputEntityTypes: codeEntity,
			Provenance:       treeProv,
			Applicability:    "defined when |E_undir| > 0 over declared component layers (null when |E_undir| == 0)",
			Limitations:      "Null when |E_undir| == 0; compares declared layer boundaries against null model.",
			MissingSemantics: MissingSemanticsNullNeverZero,
		},
		{
			ID:               "q_opt",
			Label:            "Deterministic CNM Greedy Modularity (Q_opt)",
			Formula:          "Clauset-Newman-Moore deterministic greedy merge with lexicographic tie-breaking",
			Units:            "modularity [-0.5, 1.0]",
			Denominator:      "m = |E_undir| > 0 (null when m == 0)",
			Normalization:    "standard Newman-Girvan modularity",
			Stratum:          "dual (code_graph, full_graph)",
			InputEdgeTypes:   dualEdges,
			InputEntityTypes: codeEntity,
			Provenance:       treeProv,
			Applicability:    "defined when |E_undir| > 0 (null when |E_undir| == 0)",
			Limitations:      "Greedy optimum (not NP-hard global optimum); 100% deterministic via lexicographic tie-break.",
			MissingSemantics: MissingSemanticsNullNeverZero,
		},
		{
			ID:               "conductance_by_layer",
			Label:            "Layer Cut Conductance",
			Formula:          "phi(L) = cut(L) / min(vol(L), 2m - vol(L))",
			Units:            "ratio [0,1]",
			Denominator:      "min(vol(L), 2m - vol(L)) > 0 (null when 0)",
			Normalization:    "0 (isolated layer) to 1 (all edges cross boundary)",
			Stratum:          "dual (code_graph, full_graph)",
			InputEdgeTypes:   dualEdges,
			InputEntityTypes: codeEntity,
			Provenance:       treeProv,
			Applicability:    "defined per layer L when min(vol(L), 2m - vol(L)) > 0; null otherwise",
			Limitations:      "Null when a layer contains zero incident edges or all incident edges.",
			MissingSemantics: MissingSemanticsNullNeverZero,
		},
		{
			ID:               "hhi_in",
			Label:            "In-Degree Dependency Concentration (HHI_in & N_eff)",
			Formula:          "HHI_in = sum_v (Ca(v)/sum_u Ca(u))^2; N_eff = 1 / HHI_in",
			Units:            "concentration [0,1] and effective hub count",
			Denominator:      "sum Ca(v) > 0 (null when 0)",
			Normalization:    "1/N (uniform) to 1.0 (single hub monopoly)",
			Stratum:          "dual (code_graph, full_graph)",
			InputEdgeTypes:   dualEdges,
			InputEntityTypes: codeEntity,
			Provenance:       treeProv,
			Applicability:    "defined when sum_v Ca(v) > 0; null when no directed edges exist",
			Limitations:      "Null when no directed edges exist; unweighted edge count concentration.",
			MissingSemantics: MissingSemanticsNullNeverZero,
		},
		{
			ID:               "hhi_weighted",
			Label:            "Weighted In-Degree Dependency Concentration",
			Formula:          "HHI_w = sum_v (W_in(v)/sum_u W_in(u))^2 using positive edge weights",
			Units:            "concentration [0,1]",
			Denominator:      "sum W_in(v) > 0 (null when 0)",
			Normalization:    "1/N (uniform) to 1.0 (single hub monopoly)",
			Stratum:          "dual (code_graph, full_graph)",
			InputEdgeTypes:   dualEdges,
			InputEntityTypes: codeEntity,
			Provenance:       treeProv,
			Applicability:    "defined when sum_v W_in(v) > 0; null when total incoming edge weight is 0",
			Limitations:      "Null when total incoming edge weight is 0.",
			MissingSemantics: MissingSemanticsNullNeverZero,
		},
		{
			ID:               "four_reality_tensor",
			Label:            "6-State 4-Reality Discrepancy Tensor",
			Formula:          "deterministic set algebra over committed mesh, governance overlay, diff touches, and coverage boundaries",
			Units:            "exact entity counts and canonical ID sets",
			Denominator:      "none (exact set partition / disclosures)",
			Normalization:    "unnormalized (zero fabricated probabilities or 0-100 scores)",
			Stratum:          "repository_epistemic",
			InputEdgeTypes:   []string{"import", "contract", "schema"},
			InputEntityTypes: []string{"codebase_component", "governance_binding", "coverage_boundary"},
			Provenance:       "committed_git_tree_and_revision_bound_governance_overlay",
			Applicability:    "defined for any committed revision; absent governance overlay classifies present components as observed_unproven",
			Limitations:      "Only reports observed committed state and revision-bound governance bindings; missing governance yields observed_unproven rather than inferred health.",
			MissingSemantics: MissingSemanticsNullNeverZero,
		},
	}
}

var (
	metricsCacheMu  sync.RWMutex
	metricsCacheMap = map[string]QuantitativeMetricsResponse{}
	metricsCacheOrd []string
)

const maxMetricsCacheEntries = 48

var metricsSF SingleflightGroup[QuantitativeMetricsResponse]

func resetMetricsCache() {
	metricsCacheMu.Lock()
	metricsCacheMap = map[string]QuantitativeMetricsResponse{}
	metricsCacheOrd = nil
	metricsCacheMu.Unlock()
}

func BuildCodebaseMetrics(ctx context.Context, opts CodebaseMetricsOptions) (QuantitativeMetricsResponse, error) {
	t0 := time.Now()
	mesh, err := BuildCodebaseMesh(ctx, CodebaseMeshOptions{
		RepoRoot:      opts.RepoRoot,
		Rev:           opts.Rev,
		CompareRev:    opts.CompareRev,
		PinnedHeadSHA: opts.PinnedHeadSHA,
	})
	if err != nil {
		return QuantitativeMetricsResponse{}, err
	}

	resolvedPinnedHead := strings.TrimSpace(opts.PinnedHeadSHA)
	if sp, spErr := loadCommitSpine(ctx, opts.RepoRoot, opts.PinnedHeadSHA); spErr == nil && sp != nil {
		resolvedPinnedHead = sp.PinnedHeadSHA
	}
	compareKey := ""
	if mesh.CompareRevision != nil {
		compareKey = mesh.CompareRevision.SHA + ":" + mesh.CompareRevision.TreeSHA
	} else {
		compareKey = strings.TrimSpace(opts.CompareRev)
	}
	headKey := fmt.Sprintf("head=%s|is_head=%t", resolvedPinnedHead, mesh.Revision.IsHead)
	cacheKey := mesh.RepoScope + "|" + mesh.Revision.SHA + "|" + mesh.Revision.TreeSHA + "|" + compareKey + "|" + headKey
	diskKey := fmt.Sprintf("schema=%s|ext=%s|scope=%s|rev=%s|tree=%s|cmp=%s|%s",
		QuantitativeMetricsSchemaVersion, CodebaseExtractorVersion, mesh.RepoScope, mesh.Revision.SHA, mesh.Revision.TreeSHA, compareKey, headKey)

	metricsCacheMu.RLock()
	if cached, ok := metricsCacheMap[cacheKey]; ok {
		metricsCacheMu.RUnlock()
		cached.ComputeMs = math.Round(float64(time.Since(t0).Microseconds())/10.0) / 100.0
		return cached, nil
	}
	metricsCacheMu.RUnlock()

	resp, sfErr, _ := metricsSF.Do(cacheKey, func() (QuantitativeMetricsResponse, error) {
		metricsCacheMu.RLock()
		if cached, ok := metricsCacheMap[cacheKey]; ok {
			metricsCacheMu.RUnlock()
			return cached, nil
		}
		metricsCacheMu.RUnlock()

		var diskResp QuantitativeMetricsResponse
		if GetDiskCacheJSON(opts.RepoRoot, "codebase_metrics", diskKey, &diskResp) &&
			diskResp.SchemaVersion == QuantitativeMetricsSchemaVersion &&
			diskResp.Revision.SHA == mesh.Revision.SHA &&
			diskResp.Revision.TreeSHA == mesh.Revision.TreeSHA {
			metricsCacheMu.Lock()
			if _, exists := metricsCacheMap[cacheKey]; !exists {
				metricsCacheOrd = append(metricsCacheOrd, cacheKey)
				if len(metricsCacheOrd) > maxMetricsCacheEntries {
					evict := metricsCacheOrd[0]
					metricsCacheOrd = metricsCacheOrd[1:]
					delete(metricsCacheMap, evict)
				}
			}
			metricsCacheMap[cacheKey] = diskResp
			metricsCacheMu.Unlock()
			return diskResp, nil
		}

		var compareMesh *CodebaseMeshResponse
		if strings.TrimSpace(opts.CompareRev) != "" {
			cm, cerr := BuildCodebaseMesh(ctx, CodebaseMeshOptions{
				RepoRoot:      opts.RepoRoot,
				Rev:           opts.CompareRev,
				PinnedHeadSHA: opts.PinnedHeadSHA,
			})
			if cerr == nil {
				compareMesh = &cm
			}
		}

		var overlay *CodebaseOverlayResponse
		if ov, oerr := BuildCodebaseGovernanceOverlay(ctx, opts.RepoRoot, mesh.Revision.SHA, opts.PinnedHeadSHA); oerr == nil {
			overlay = &ov
		}

		computed := ComputeQuantitativeMetrics(mesh, compareMesh, overlay)
		metricsCacheMu.Lock()
		if _, exists := metricsCacheMap[cacheKey]; !exists {
			metricsCacheOrd = append(metricsCacheOrd, cacheKey)
			if len(metricsCacheOrd) > maxMetricsCacheEntries {
				evict := metricsCacheOrd[0]
				metricsCacheOrd = metricsCacheOrd[1:]
				delete(metricsCacheMap, evict)
			}
		}
		metricsCacheMap[cacheKey] = computed
		metricsCacheMu.Unlock()
		_ = PutDiskCacheJSON(opts.RepoRoot, "codebase_metrics", diskKey, computed)
		return computed, nil
	})
	if sfErr != nil {
		return QuantitativeMetricsResponse{}, sfErr
	}

	resp.ComputeMs = math.Round(float64(time.Since(t0).Microseconds())/10.0) / 100.0
	return resp, nil
}

func ComputeQuantitativeMetrics(mesh CodebaseMeshResponse, compareMesh *CodebaseMeshResponse, overlay *CodebaseOverlayResponse) QuantitativeMetricsResponse {
	t0 := time.Now()
	codeGraph := computeStratumMetrics(mesh.Components, mesh.Edges, "code_graph", false)
	fullGraph := computeStratumMetrics(mesh.Components, mesh.Edges, "full_graph", true)

	var diffCode *StructuralDiff
	var diffFull *StructuralDiff
	if compareMesh != nil {
		baseCode := computeStratumMetrics(compareMesh.Components, compareMesh.Edges, "code_graph", false)
		baseFull := computeStratumMetrics(compareMesh.Components, compareMesh.Edges, "full_graph", true)
		dc := ComputeStructuralDiff(baseCode, codeGraph, compareMesh.Revision.SHA, mesh.Revision.SHA)
		df := ComputeStructuralDiff(baseFull, fullGraph, compareMesh.Revision.SHA, mesh.Revision.SHA)
		diffCode = &dc
		diffFull = &df
	}

	fourReality := ComputeFourRealityTensor(mesh, overlay)

	return QuantitativeMetricsResponse{
		SchemaVersion:      QuantitativeMetricsSchemaVersion,
		GeneratedAt:        time.Now().UTC().Format(time.RFC3339),
		ReadOnly:           true,
		Repository:         mesh.Repository,
		RepoScope:          mesh.RepoScope,
		Revision:           mesh.Revision,
		CompareRevision:    mesh.CompareRevision,
		MetricRegistry:     DefaultMetricRegistry(),
		CodeGraph:          codeGraph,
		FullGraph:          fullGraph,
		StructuralDiff:     diffCode,
		FullStructuralDiff: diffFull,
		FourReality:        fourReality,
		Coverage:           mesh.Coverage,
		ComputeMs:          math.Round(float64(time.Since(t0).Microseconds())/10.0) / 100.0,
	}
}

func computeStratumMetrics(components []CodebaseComponentNode, edges []CodebaseDependencyEdge, stratum string, includeSpecRef bool) StratumMetrics {
	filterRule := `imports.v1: edge_kind == "import"`
	if includeSpecRef {
		filterRule = "all recorded static edges"
	}

	nodeByID := make(map[string]CodebaseComponentNode, len(components))
	ids := make([]string, 0, len(components))
	for _, c := range components {
		if strings.EqualFold(c.ChangeKind, "removed") {
			continue
		}
		if _, exists := nodeByID[c.ID]; !exists {
			nodeByID[c.ID] = c
			ids = append(ids, c.ID)
		}
	}
	sort.Strings(ids)
	n := len(ids)
	idxOf := make(map[string]int, n)
	for i, id := range ids {
		idxOf[id] = i
	}

	type dirKey struct{ u, v int }
	dirEdgeKind := make(map[dirKey]string, len(edges))
	dirEdgeWeight := make(map[dirKey]float64, len(edges))

	outAdj := make([][]int, n)
	inAdj := make([][]int, n)
	undirAdj := make([][]int, n)

	words := (n + 63) / 64
	dirBits := make([]uint64, n*words)
	undirBits := make([]uint64, n*words)
	setBit := func(bits []uint64, row, col int) bool {
		idx := row*words + col/64
		mask := uint64(1) << (uint(col) & 63)
		was := (bits[idx] & mask) != 0
		bits[idx] |= mask
		return was
	}
	hasBit := func(bits []uint64, row, col int) bool {
		return (bits[row*words+col/64] & (uint64(1) << (uint(col) & 63))) != 0
	}

	for _, e := range edges {
		if strings.EqualFold(e.ChangeKind, "removed") {
			continue
		}
		if !includeSpecRef && e.EdgeKind != "import" {
			continue
		}
		u, uOK := idxOf[e.From]
		v, vOK := idxOf[e.To]
		if !uOK || !vOK || u == v {
			continue
		}
		k := dirKey{u: u, v: v}
		w := float64(e.Weight)
		if w <= 0 {
			w = 1
		}
		if !setBit(dirBits, u, v) {
			dirEdgeKind[k] = e.EdgeKind
			outAdj[u] = append(outAdj[u], v)
			inAdj[v] = append(inAdj[v], u)
		}
		dirEdgeWeight[k] += w
		if !setBit(undirBits, u, v) {
			setBit(undirBits, v, u)
			undirAdj[u] = append(undirAdj[u], v)
			undirAdj[v] = append(undirAdj[v], u)
		}
	}

	eDir := len(dirEdgeWeight)
	eUndirDouble := 0
	for i := 0; i < n; i++ {
		sort.Ints(outAdj[i])
		sort.Ints(inAdj[i])
		sort.Ints(undirAdj[i])
		eUndirDouble += len(undirAdj[i])
	}
	eUndir := eUndirDouble / 2

	visited := make([]bool, n)
	beta0 := 0
	isolated := 0
	giantComp := 0
	for i := 0; i < n; i++ {
		if len(undirAdj[i]) == 0 {
			isolated++
		}
		if visited[i] {
			continue
		}
		beta0++
		queue := []int{i}
		visited[i] = true
		compSize := 0
		for head := 0; head < len(queue); head++ {
			cur := queue[head]
			compSize++
			for _, nb := range undirAdj[cur] {
				if !visited[nb] {
					visited[nb] = true
					queue = append(queue, nb)
				}
			}
		}
		if compSize > giantComp {
			giantComp = compSize
		}
	}

	beta1 := 0
	if n > 0 {
		beta1 = eUndir - n + beta0
	}

	hasDir := func(u, v int) bool {
		return hasBit(dirBits, u, v)
	}
	trianglesTotal := 0
	trianglesCyclic := 0
	trianglesTransitive := 0
	for a := 0; a < n; a++ {
		for _, b := range undirAdj[a] {
			if b <= a {
				continue
			}
			for _, c := range undirAdj[b] {
				if c <= b {
					continue
				}
				if !hasBit(undirBits, a, c) {
					continue
				}
				trianglesTotal++
				isCyclic := (hasDir(a, b) && hasDir(b, c) && hasDir(c, a)) ||
					(hasDir(a, c) && hasDir(c, b) && hasDir(b, a))
				if isCyclic {
					trianglesCyclic++
				} else {
					trianglesTransitive++
				}
			}
		}
	}
	eulerChi := n - eUndir + trianglesTotal

	sccs, inSCC := computeTarjanSCCs(n, outAdj, ids)

	mutualTwoCycles := make([][2]string, 0)
	for u := 0; u < n; u++ {
		for _, v := range outAdj[u] {
			if v > u && hasDir(v, u) {
				mutualTwoCycles = append(mutualTwoCycles, [2]string{ids[u], ids[v]})
			}
		}
	}

	cbDir := computeBrandesBetweenness(n, outAdj, true)
	cbUndir := computeBrandesBetweenness(n, undirAdj, false)

	modules := make([]ModuleQuantitativeMetrics, n)
	instabByIdx := make([]*float64, n)
	for i, id := range ids {
		c := nodeByID[id]
		ca := len(inAdj[i])
		ce := len(outAdj[i])
		var instab *float64
		if ca+ce > 0 {
			instab = floatPtr(float64(ce) / float64(ca+ce))
		}
		instabByIdx[i] = instab
		modules[i] = ModuleQuantitativeMetrics{
			ID:          id,
			CanonicalID: c.CanonicalID,
			Layer:       c.Layer,
			Ca:          ca,
			Ce:          ce,
			Instability: instab,
			CBDir:       round6(cbDir[i]),
			CBUndir:     round6(cbUndir[i]),
			InSCC:       inSCC[i],
		}
	}

	sdpViolations := make([]SDPViolation, 0)
	for u := 0; u < n; u++ {
		iu := instabByIdx[u]
		if iu == nil {
			continue
		}
		for _, v := range outAdj[u] {
			iv := instabByIdx[v]
			if iv == nil {
				continue
			}
			if *iu+1e-9 < *iv {
				sdpViolations = append(sdpViolations, SDPViolation{
					From:     ids[u],
					To:       ids[v],
					EdgeKind: dirEdgeKind[dirKey{u: u, v: v}],
					IFrom:    round6(*iu),
					ITo:      round6(*iv),
					DeltaI:   round6(*iv - *iu),
				})
			}
		}
	}
	sort.Slice(sdpViolations, func(i, j int) bool {
		if sdpViolations[i].DeltaI != sdpViolations[j].DeltaI {
			return sdpViolations[i].DeltaI > sdpViolations[j].DeltaI
		}
		if sdpViolations[i].From != sdpViolations[j].From {
			return sdpViolations[i].From < sdpViolations[j].From
		}
		return sdpViolations[i].To < sdpViolations[j].To
	})

	var hDeg, hDegNorm *float64
	if eUndir > 0 {
		twoM := float64(2 * eUndir)
		h := 0.0
		nonZeroCount := 0
		for i := 0; i < n; i++ {
			d := len(undirAdj[i])
			if d > 0 {
				nonZeroCount++
				p := float64(d) / twoM
				h -= p * math.Log2(p)
			}
		}
		hDeg = floatPtr(h)
		if nonZeroCount > 1 {
			hDegNorm = floatPtr(h / math.Log2(float64(nonZeroCount)))
		}
	}

	var hStruct, hStructNorm *float64
	if n > 0 {
		degHist := make(map[int]int)
		for i := 0; i < n; i++ {
			degHist[len(undirAdj[i])]++
		}
		h := 0.0
		nf := float64(n)
		for _, cnt := range degHist {
			p := float64(cnt) / nf
			if p > 0 {
				h -= p * math.Log2(p)
			}
		}
		hStruct = floatPtr(h)
		if n > 1 {
			hStructNorm = floatPtr(h / math.Log2(nf))
		}
	}

	var qLayer *float64
	conductanceByLayer := make(map[string]*float64)
	layerMembers := make(map[string][]int)
	for i, id := range ids {
		layer := strings.TrimSpace(nodeByID[id].Layer)
		if layer == "" {
			layer = "unassigned"
		}
		layerMembers[layer] = append(layerMembers[layer], i)
	}
	layerNames := make([]string, 0, len(layerMembers))
	for l := range layerMembers {
		layerNames = append(layerNames, l)
	}
	sort.Strings(layerNames)

	if eUndir > 0 {
		layerPartition := make([]int, n)
		for lIdx, lName := range layerNames {
			for _, u := range layerMembers[lName] {
				layerPartition[u] = lIdx
			}
		}
		qLayer = floatPtr(computeModularity(n, eUndir, undirAdj, layerPartition))
	}

	twoMInt := 2 * eUndir
	for _, lName := range layerNames {
		inLayer := make([]bool, n)
		vol := 0
		for _, u := range layerMembers[lName] {
			inLayer[u] = true
			vol += len(undirAdj[u])
		}
		cut := 0
		for _, u := range layerMembers[lName] {
			for _, nb := range undirAdj[u] {
				if !inLayer[nb] {
					cut++
				}
			}
		}
		compVol := twoMInt - vol
		denom := vol
		if compVol < denom {
			denom = compVol
		}
		if denom > 0 {
			conductanceByLayer[lName] = floatPtr(float64(cut) / float64(denom))
		} else {
			conductanceByLayer[lName] = nil
		}
	}

	qOpt, optCommunities := computeDeterministicCNM(n, eUndir, undirAdj, ids)

	var hhiIn, nEffIn, hhiWeighted *float64
	if eDir > 0 {
		sumIn := float64(eDir)
		sumSq := 0.0
		for i := 0; i < n; i++ {
			share := float64(len(inAdj[i])) / sumIn
			sumSq += share * share
		}
		hhiIn = floatPtr(sumSq)
		if sumSq > 1e-12 {
			nEffIn = floatPtr(1.0 / sumSq)
		}

		wIn := make([]float64, n)
		totalW := 0.0
		for k, w := range dirEdgeWeight {
			wIn[k.v] += w
			totalW += w
		}
		if totalW > 0 {
			sumWSq := 0.0
			for i := 0; i < n; i++ {
				sh := wIn[i] / totalW
				sumWSq += sh * sh
			}
			hhiWeighted = floatPtr(sumWSq)
		}
	}

	return StratumMetrics{
		Stratum:             stratum,
		EdgeFilterRule:      filterRule,
		V:                   n,
		EDir:                eDir,
		EUndir:              eUndir,
		Beta0:               beta0,
		IsolatedCount:       isolated,
		GiantComponentSize:  giantComp,
		Beta1:               beta1,
		TrianglesTotal:      trianglesTotal,
		TrianglesTransitive: trianglesTransitive,
		TrianglesCyclic:     trianglesCyclic,
		EulerChi:            eulerChi,
		SCCs:                sccs,
		MutualTwoCycles:     mutualTwoCycles,
		Modules:             modules,
		SDPViolations:       sdpViolations,
		HDeg:                hDeg,
		HDegNorm:            hDegNorm,
		HStruct:             hStruct,
		HStructNorm:         hStructNorm,
		QLayer:              qLayer,
		QOpt:                qOpt,
		OptCommunities:      optCommunities,
		ConductanceByLayer:  conductanceByLayer,
		HHIIn:               hhiIn,
		NEffIn:              nEffIn,
		HHIWeighted:         hhiWeighted,
	}
}

func computeTarjanSCCs(n int, outAdj [][]int, ids []string) ([][]string, []bool) {
	index := 0
	indices := make([]int, n)
	lowlink := make([]int, n)
	onStack := make([]bool, n)
	for i := 0; i < n; i++ {
		indices[i] = -1
	}
	var stack []int
	sccs := make([][]string, 0)
	inSCC := make([]bool, n)

	var strongConnect func(v int)
	strongConnect = func(v int) {
		indices[v] = index
		lowlink[v] = index
		index++
		stack = append(stack, v)
		onStack[v] = true

		for _, w := range outAdj[v] {
			if indices[w] == -1 {
				strongConnect(w)
				if lowlink[w] < lowlink[v] {
					lowlink[v] = lowlink[w]
				}
			} else if onStack[w] {
				if indices[w] < lowlink[v] {
					lowlink[v] = indices[w]
				}
			}
		}

		if lowlink[v] == indices[v] {
			var compIdx []int
			for {
				w := stack[len(stack)-1]
				stack = stack[:len(stack)-1]
				onStack[w] = false
				compIdx = append(compIdx, w)
				if w == v {
					break
				}
			}
			if len(compIdx) >= 2 {
				members := make([]string, len(compIdx))
				for i, idx := range compIdx {
					inSCC[idx] = true
					members[i] = ids[idx]
				}
				sort.Strings(members)
				sccs = append(sccs, members)
			}
		}
	}

	for v := 0; v < n; v++ {
		if indices[v] == -1 {
			strongConnect(v)
		}
	}
	sort.Slice(sccs, func(i, j int) bool {
		if len(sccs[i]) != len(sccs[j]) {
			return len(sccs[i]) > len(sccs[j])
		}
		return strings.Join(sccs[i], "|") < strings.Join(sccs[j], "|")
	})
	return sccs, inSCC
}

func computeBrandesBetweenness(n int, adj [][]int, directed bool) []float64 {
	cb := make([]float64, n)
	if n < 3 {
		return cb
	}

	pred := make([][]int, n)
	sigma := make([]float64, n)
	dist := make([]int, n)
	delta := make([]float64, n)
	queue := make([]int, 0, n)
	order := make([]int, 0, n)

	for s := 0; s < n; s++ {
		for i := 0; i < n; i++ {
			pred[i] = pred[i][:0]
			sigma[i] = 0
			dist[i] = -1
			delta[i] = 0
		}
		sigma[s] = 1
		dist[s] = 0
		queue = queue[:0]
		order = order[:0]
		queue = append(queue, s)

		for head := 0; head < len(queue); head++ {
			v := queue[head]
			order = append(order, v)
			dv := dist[v]
			for _, w := range adj[v] {
				if dist[w] < 0 {
					queue = append(queue, w)
					dist[w] = dv + 1
				}
				if dist[w] == dv+1 {
					sigma[w] += sigma[v]
					pred[w] = append(pred[w], v)
				}
			}
		}

		for i := len(order) - 1; i >= 0; i-- {
			w := order[i]
			if sigma[w] == 0 {
				continue
			}
			coeff := (1.0 + delta[w]) / sigma[w]
			for _, v := range pred[w] {
				delta[v] += sigma[v] * coeff
			}
			if w != s {
				cb[w] += delta[w]
			}
		}
	}

	norm := float64((n - 1) * (n - 2))
	if !directed {

		for i := 0; i < n; i++ {
			cb[i] /= norm
		}
	} else {
		for i := 0; i < n; i++ {
			cb[i] /= norm
		}
	}
	return cb
}

func computeModularity(n, m int, undirAdj [][]int, commOf []int) float64 {
	if m <= 0 || n == 0 {
		return 0
	}
	twoM := float64(2 * m)
	internalEdges2 := make(map[int]float64)
	degSum := make(map[int]float64)
	for u := 0; u < n; u++ {
		cu := commOf[u]
		degSum[cu] += float64(len(undirAdj[u]))
		for _, v := range undirAdj[u] {
			if commOf[v] == cu {
				internalEdges2[cu] += 1.0
			}
		}
	}
	q := 0.0
	for c, a := range degSum {
		ec := internalEdges2[c] / 2.0
		fracA := a / twoM
		q += (ec / float64(m)) - fracA*fracA
	}
	return q
}

func computeDeterministicCNM(n, m int, undirAdj [][]int, ids []string) (*float64, [][]string) {
	if m <= 0 || n == 0 {
		return nil, [][]string{}
	}
	invM := 1.0 / float64(m)
	invTwoM := 1.0 / float64(2*m)
	commOf := make([]int, n)
	active := make([]bool, n)
	commDeg := make([]float64, n)
	commMembers := make([][]int, n)
	commMinID := make([]string, n)

	type commEdge struct {
		peer  int
		count int
	}
	adjList := make([][]commEdge, n)
	for i := 0; i < n; i++ {
		commOf[i] = i
		active[i] = true
		commDeg[i] = float64(len(undirAdj[i]))
		commMembers[i] = []int{i}
		commMinID[i] = ids[i]
		edges := make([]commEdge, 0, len(undirAdj[i]))
		for _, v := range undirAdj[i] {
			if v != i {
				edges = append(edges, commEdge{peer: v, count: 1})
			}
		}
		adjList[i] = edges
	}

	addEdgeCount := func(u, v, delta int) {
		list := adjList[u]
		for i := range list {
			if list[i].peer == v {
				list[i].count += delta
				return
			}
		}
		adjList[u] = append(list, commEdge{peer: v, count: delta})
	}
	removePeer := func(u, v int) {
		list := adjList[u]
		for i := range list {
			if list[i].peer == v {
				list[i] = list[len(list)-1]
				adjList[u] = list[:len(list)-1]
				return
			}
		}
	}

	const eps = 1e-12
	for {
		bestDQ := 0.0
		bestA, bestB := -1, -1
		bestMinA, bestMinB := "", ""

		for ci := 0; ci < n; ci++ {
			if !active[ci] {
				continue
			}
			ai := commDeg[ci] * invTwoM
			minI := commMinID[ci]
			for _, edge := range adjList[ci] {
				cj := edge.peer
				if cj <= ci || edge.count <= 0 || !active[cj] {
					continue
				}
				dq := float64(edge.count)*invM - 2.0*ai*(commDeg[cj]*invTwoM)
				if dq <= eps {
					continue
				}
				minA, minB := minI, commMinID[cj]
				if minA > minB {
					minA, minB = minB, minA
				}
				better := false
				if bestA < 0 || dq > bestDQ+eps {
					better = true
				} else if math.Abs(dq-bestDQ) <= eps {
					if minA < bestMinA || (minA == bestMinA && minB < bestMinB) {
						better = true
					}
				}
				if better {
					bestDQ = dq
					bestA = ci
					bestB = cj
					bestMinA = minA
					bestMinB = minB
				}
			}
		}

		if bestA < 0 {
			break
		}
		target, donor := bestA, bestB
		if donor < target {
			target, donor = donor, target
		}
		active[donor] = false
		commDeg[target] += commDeg[donor]
		if commMinID[donor] < commMinID[target] {
			commMinID[target] = commMinID[donor]
		}
		for _, member := range commMembers[donor] {
			commOf[member] = target
		}
		commMembers[target] = append(commMembers[target], commMembers[donor]...)
		commMembers[donor] = nil

		removePeer(target, donor)
		for _, edge := range adjList[donor] {
			other := edge.peer
			if other == target || !active[other] {
				continue
			}
			removePeer(other, donor)
			addEdgeCount(target, other, edge.count)
			addEdgeCount(other, target, edge.count)
		}
		adjList[donor] = nil
	}

	q := computeModularity(n, m, undirAdj, commOf)
	communities := make([][]string, 0)
	for c := 0; c < n; c++ {
		if !active[c] || len(commMembers[c]) == 0 {
			continue
		}
		mList := make([]string, len(commMembers[c]))
		for i, u := range commMembers[c] {
			mList[i] = ids[u]
		}
		sort.Strings(mList)
		communities = append(communities, mList)
	}
	sort.Slice(communities, func(i, j int) bool {
		if len(communities[i]) != len(communities[j]) {
			return len(communities[i]) > len(communities[j])
		}
		return communities[i][0] < communities[j][0]
	})
	return floatPtr(q), communities
}

func ComputeStructuralDiff(base, target StratumMetrics, baseRevSHA, targetRevSHA string) StructuralDiff {
	sccKey := func(c []string) string { return strings.Join(c, "|") }
	baseSCCs := make(map[string][]string, len(base.SCCs))
	for _, c := range base.SCCs {
		baseSCCs[sccKey(c)] = c
	}
	targetSCCs := make(map[string][]string, len(target.SCCs))
	for _, c := range target.SCCs {
		targetSCCs[sccKey(c)] = c
	}

	addedSCCs := make([][]string, 0)
	for k, c := range targetSCCs {
		if _, existed := baseSCCs[k]; !existed {
			addedSCCs = append(addedSCCs, c)
		}
	}
	removedSCCs := make([][]string, 0)
	for k, c := range baseSCCs {
		if _, exists := targetSCCs[k]; !exists {
			removedSCCs = append(removedSCCs, c)
		}
	}
	sortSCCSlice := func(list [][]string) {
		sort.Slice(list, func(i, j int) bool {
			return sccKey(list[i]) < sccKey(list[j])
		})
	}
	sortSCCSlice(addedSCCs)
	sortSCCSlice(removedSCCs)

	sdpKey := func(s SDPViolation) string { return s.From + "->" + s.To + ":" + s.EdgeKind }
	baseSDP := make(map[string]SDPViolation, len(base.SDPViolations))
	for _, s := range base.SDPViolations {
		baseSDP[sdpKey(s)] = s
	}
	targetSDP := make(map[string]SDPViolation, len(target.SDPViolations))
	for _, s := range target.SDPViolations {
		targetSDP[sdpKey(s)] = s
	}

	addedSDP := make([]SDPViolation, 0)
	for k, s := range targetSDP {
		if _, existed := baseSDP[k]; !existed {
			addedSDP = append(addedSDP, s)
		}
	}
	removedSDP := make([]SDPViolation, 0)
	for k, s := range baseSDP {
		if _, exists := targetSDP[k]; !exists {
			removedSDP = append(removedSDP, s)
		}
	}
	sortSDPSlice := func(list []SDPViolation) {
		sort.Slice(list, func(i, j int) bool {
			return sdpKey(list[i]) < sdpKey(list[j])
		})
	}
	sortSDPSlice(addedSDP)
	sortSDPSlice(removedSDP)

	return StructuralDiff{
		Stratum:         target.Stratum,
		BaseRevSHA:      baseRevSHA,
		TargetRevSHA:    targetRevSHA,
		DeltaV:          target.V - base.V,
		DeltaEUndir:     target.EUndir - base.EUndir,
		DeltaBeta0:      target.Beta0 - base.Beta0,
		DeltaBeta1:      target.Beta1 - base.Beta1,
		DeltaTriangles:  target.TrianglesTotal - base.TrianglesTotal,
		DeltaEulerChi:   target.EulerChi - base.EulerChi,
		DeltaQLayer:     diffFloatPtr(target.QLayer, base.QLayer),
		DeltaQOpt:       diffFloatPtr(target.QOpt, base.QOpt),
		DeltaHStruct:    diffFloatPtr(target.HStruct, base.HStruct),
		DeltaHHIIn:      diffFloatPtr(target.HHIIn, base.HHIIn),
		DeltaSDP:        len(target.SDPViolations) - len(base.SDPViolations),
		AddedSCCs:       addedSCCs,
		RemovedSCCs:     removedSCCs,
		AddedSDPEdges:   addedSDP,
		RemovedSDPEdges: removedSDP,
	}
}

func ComputeFourRealityTensor(mesh CodebaseMeshResponse, overlay *CodebaseOverlayResponse) FourRealityTensor {
	presentByID := make(map[string]CodebaseComponentNode, len(mesh.Components))
	changedSet := make(map[string]bool)
	for _, c := range mesh.Components {
		if strings.EqualFold(c.ChangeKind, "removed") {
			continue
		}
		presentByID[c.ID] = c
		ck := strings.ToLower(strings.TrimSpace(c.ChangeKind))
		if ck == "added" || ck == "modified" || ck == "renamed_exact_git" || ck == "renamed_derived_ambiguous" || ck == "split" || ck == "merged" {
			changedSet[c.ID] = true
		}
	}

	bindingByID := make(map[string]CodebaseGovernanceBinding)
	intendedUnobservedSet := make(map[string]struct{})
	if overlay != nil {
		for _, b := range overlay.Bindings {
			cid := strings.TrimSpace(b.ComponentID)
			if cid == "" {
				continue
			}
			bindingByID[cid] = b
			if _, present := presentByID[cid]; !present {
				intendedUnobservedSet[cid] = struct{}{}
			}
		}
	}

	verifiedCurrentSet := make(map[string]struct{})
	provenStaleSet := make(map[string]struct{})
	observedUnprovenSet := make(map[string]struct{})
	unobservedBoundarySet := make(map[string]struct{})

	for id, comp := range presentByID {
		canonical := comp.CanonicalID
		if canonical == "" {
			canonical = id
		}
		b, hasBinding := bindingByID[id]
		if hasBinding {
			st := strings.ToLower(strings.TrimSpace(b.Status))
			pv := strings.ToLower(strings.TrimSpace(b.ProofStatus))
			switch {
			case st == "stale":
				provenStaleSet[canonical] = struct{}{}
			case st == "current" && (pv == "verified" || pv == "passed"):
				verifiedCurrentSet[canonical] = struct{}{}
			case st == "historical" && (pv == "verified" || pv == "passed"):
				provenStaleSet[canonical] = struct{}{}
			default:
				observedUnprovenSet[canonical] = struct{}{}
			}
		} else {
			observedUnprovenSet[canonical] = struct{}{}
		}

		if comp.SourceBytes == 0 || (mesh.Coverage.EdgeStatus != "recorded" && mesh.Coverage.EdgeStatus != "") {
			unobservedBoundarySet[canonical] = struct{}{}
		}
	}

	potentialUntouchedSet := make(map[string]struct{})
	for _, e := range mesh.Edges {
		if strings.EqualFold(e.ChangeKind, "removed") || e.EdgeKind != "import" {
			continue
		}
		if changedSet[e.To] && !changedSet[e.From] {
			if c, ok := presentByID[e.From]; ok {
				cid := c.CanonicalID
				if cid == "" {
					cid = c.ID
				}
				potentialUntouchedSet[cid] = struct{}{}
			}
		}
		if changedSet[e.From] && !changedSet[e.To] {
			if c, ok := presentByID[e.To]; ok {
				cid := c.CanonicalID
				if cid == "" {
					cid = c.ID
				}
				potentialUntouchedSet[cid] = struct{}{}
			}
		}
	}

	for _, lang := range mesh.Coverage.UnsupportedLanguages {
		if strings.TrimSpace(lang) != "" {
			unobservedBoundarySet["coverage::unsupported_language::"+strings.TrimSpace(lang)] = struct{}{}
		}
	}
	if mesh.Anchor.IsShallow || strings.EqualFold(mesh.Anchor.HistoryCompleteness, "shallow") {
		unobservedBoundarySet["coverage::history::shallow_clone"] = struct{}{}
	}
	if mesh.Coverage.ExcludedBinaryFiles > 0 {
		unobservedBoundarySet[fmt.Sprintf("coverage::excluded_binary_files::%d", mesh.Coverage.ExcludedBinaryFiles)] = struct{}{}
	}

	sortedKeys := func(m map[string]struct{}) []string {
		out := make([]string, 0, len(m))
		for k := range m {
			out = append(out, k)
		}
		sort.Strings(out)
		return out
	}

	iu := sortedKeys(intendedUnobservedSet)
	ou := sortedKeys(observedUnprovenSet)
	ps := sortedKeys(provenStaleSet)
	pu := sortedKeys(potentialUntouchedSet)
	vc := sortedKeys(verifiedCurrentSet)
	ub := sortedKeys(unobservedBoundarySet)

	return FourRealityTensor{
		IntendedUnobserved: FourRealityBucket{
			State:     "intended_unobserved",
			Count:     len(iu),
			EntityIDs: iu,
			Basis:     "Governance bindings referencing components absent from committed tree at selected revision.",
		},
		ObservedUnproven: FourRealityBucket{
			State:     "observed_unproven",
			Count:     len(ou),
			EntityIDs: ou,
			Basis:     "Committed components observed in tree without current verified governance proof.",
		},
		ProvenStale: FourRealityBucket{
			State:     "proven_stale",
			Count:     len(ps),
			EntityIDs: ps,
			Basis:     "Components whose verified governance proof is marked stale or bound to an earlier historical revision.",
		},
		PotentialUntouched: FourRealityBucket{
			State:     "potential_untouched",
			Count:     len(pu),
			EntityIDs: pu,
			Basis:     "Unchanged committed components statically adjacent in code_graph to a modified or added component.",
		},
		VerifiedCurrent: FourRealityBucket{
			State:     "verified_current",
			Count:     len(vc),
			EntityIDs: vc,
			Basis:     "Committed components carrying a current, verified revision-bound governance proof.",
		},
		UnobservedKnowledgeBoundary: FourRealityBucket{
			State:     "unobserved_knowledge_boundary",
			Count:     len(ub),
			EntityIDs: ub,
			Basis:     "Explicitly disclosed extraction limits, unsupported languages, excluded binaries, or shallow Git boundaries.",
		},
	}
}
