package manifold

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"sort"
	"strings"
	"time"
)

const (
	ReasoningResultSchemaVersion = "darkmatter.reasoning_result.v1"
	ReasoningMaxDepth            = 8
	ReasoningMaxNodes            = 16
	ReasoningMaxHops             = 3
)

type ReasoningExpr struct {
	Op            string          `json:"op"`
	IDs           []string        `json:"ids,omitempty"`
	RegionID      string          `json:"region_id,omitempty"`
	Layer         string          `json:"layer,omitempty"`
	PathPrefix    string          `json:"path_prefix,omitempty"`
	SeedIDs       []string        `json:"seed_ids,omitempty"`
	Direction     string          `json:"direction,omitempty"`
	Hops          int             `json:"hops,omitempty"`
	Stratum       string          `json:"stratum,omitempty"`
	GovernanceRef string          `json:"governance_ref,omitempty"`
	State         string          `json:"state,omitempty"`
	CompareRev    string          `json:"compare_rev,omitempty"`
	ChangeKinds   []string        `json:"change_kinds,omitempty"`
	Metric        string          `json:"metric,omitempty"`
	Cmp           string          `json:"cmp,omitempty"`
	Value         *float64        `json:"value,omitempty"`
	Target        string          `json:"target,omitempty"`
	Axis          string          `json:"axis,omitempty"`
	Children      []ReasoningExpr `json:"children,omitempty"`
	Left          *ReasoningExpr  `json:"left,omitempty"`
	Right         *ReasoningExpr  `json:"right,omitempty"`
	Child         *ReasoningExpr  `json:"child,omitempty"`
}

func (e *ReasoningExpr) UnmarshalJSON(data []byte) error {
	type rawExpr struct {
		Type          string          `json:"type"`
		Op            string          `json:"op"`
		IDs           []string        `json:"ids,omitempty"`
		RegionID      string          `json:"region_id,omitempty"`
		Layer         string          `json:"layer,omitempty"`
		PathPrefix    string          `json:"path_prefix,omitempty"`
		SeedIDs       []string        `json:"seed_ids,omitempty"`
		Direction     string          `json:"direction,omitempty"`
		Hops          int             `json:"hops,omitempty"`
		Stratum       string          `json:"stratum,omitempty"`
		GovernanceRef string          `json:"governance_ref,omitempty"`
		State         string          `json:"state,omitempty"`
		CompareRev    string          `json:"compare_rev,omitempty"`
		ChangeKinds   []string        `json:"change_kinds,omitempty"`
		Metric        string          `json:"metric,omitempty"`
		Cmp           string          `json:"cmp,omitempty"`
		Comparator    string          `json:"comparator,omitempty"`
		MetricOp      string          `json:"metric_op,omitempty"`
		Value         *float64        `json:"value,omitempty"`
		Target        string          `json:"target,omitempty"`
		Axis          string          `json:"axis,omitempty"`
		Children      []ReasoningExpr `json:"children,omitempty"`
		Left          *ReasoningExpr  `json:"left,omitempty"`
		Right         *ReasoningExpr  `json:"right,omitempty"`
		Child         *ReasoningExpr  `json:"child,omitempty"`
	}
	var raw rawExpr
	if err := json.Unmarshal(data, &raw); err != nil {
		return err
	}
	op := strings.ToLower(strings.TrimSpace(raw.Op))
	cmp := strings.TrimSpace(raw.Cmp)
	if cmp == "" {
		cmp = strings.TrimSpace(raw.Comparator)
	}
	if cmp == "" {
		cmp = strings.TrimSpace(raw.MetricOp)
	}
	if raw.Type != "" {
		t := strings.ToLower(strings.TrimSpace(raw.Type))
		if t == "metric_filter" && cmp == "" && isMetricComparator(op) {
			cmp = op
			op = "metric_filter"
		} else if op == "" {
			op = t
		}
	}
	e.Op = op
	e.IDs = raw.IDs
	e.RegionID = raw.RegionID
	e.Layer = raw.Layer
	e.PathPrefix = raw.PathPrefix
	e.SeedIDs = raw.SeedIDs
	e.Direction = raw.Direction
	e.Hops = raw.Hops
	e.Stratum = raw.Stratum
	e.GovernanceRef = raw.GovernanceRef
	e.State = raw.State
	e.CompareRev = raw.CompareRev
	e.ChangeKinds = raw.ChangeKinds
	e.Metric = raw.Metric
	e.Cmp = cmp
	e.Value = raw.Value
	e.Target = raw.Target
	e.Axis = raw.Axis
	e.Children = raw.Children
	e.Left = raw.Left
	e.Right = raw.Right
	e.Child = raw.Child
	return nil
}

type ReasoningInducedEdge struct {
	EdgeID          string `json:"edge_id"`
	FromCanonicalID string `json:"from_canonical_id"`
	ToCanonicalID   string `json:"to_canonical_id"`
	From            string `json:"from"`
	To              string `json:"to"`
	EdgeKind        string `json:"edge_kind"`
	Weight          int    `json:"weight"`
}

type ReasoningInducedMetrics struct {
	V                  int      `json:"v"`
	EDir               int      `json:"e_dir"`
	EUndir             int      `json:"e_undir"`
	Beta0              int      `json:"beta_0"`
	Beta1              int      `json:"beta_1"`
	TrianglesTotal     int      `json:"triangles_total"`
	TrianglesCyclic    int      `json:"triangles_cyclic"`
	SCCsCount          int      `json:"sccs_count"`
	SDPViolationsCount int      `json:"sdp_violations_count"`
	MeanInstability    *float64 `json:"mean_instability"`
	HHIIn              *float64 `json:"hhi_in"`
}

type ReasoningSubgraphDiff struct {
	DeltaV         int `json:"delta_v"`
	DeltaE         int `json:"delta_e"`
	DeltaEDir      int `json:"delta_e_dir"`
	DeltaBeta1     int `json:"delta_beta_1"`
	DeltaTriangles int `json:"delta_triangles"`
	DeltaSCC       int `json:"delta_scc"`
	DeltaSDP       int `json:"delta_sdp"`
}

type ReasoningVenn struct {
	LeftIDs       []string                 `json:"left_ids"`
	RightIDs      []string                 `json:"right_ids"`
	OnlyLeft      []string                 `json:"only_left"`
	Both          []string                 `json:"both"`
	OnlyRight     []string                 `json:"only_right"`
	LeftCount     int                      `json:"left_count"`
	RightCount    int                      `json:"right_count"`
	OnlyLeftCount int                      `json:"only_left_count"`
	BothCount     int                      `json:"both_count"`
	OnlyRightCount int                     `json:"only_right_count"`
	Jaccard       *float64                 `json:"jaccard"`
	LeftMetrics   *ReasoningInducedMetrics `json:"left_metrics,omitempty"`
	RightMetrics  *ReasoningInducedMetrics `json:"right_metrics,omitempty"`
	Diff          *ReasoningSubgraphDiff   `json:"diff,omitempty"`
}

type ReasoningProjectionEdge struct {
	From        string `json:"from"`
	To          string `json:"to"`
	Relation    string `json:"relation"`
	Basis       string `json:"basis"`
	Status      string `json:"status"`
	RevisionSHA string `json:"revision_sha,omitempty"`
}

type ReasoningProjection struct {
	Target          string                    `json:"target"`
	SourceIDs       []string                  `json:"source_ids"`
	ProjectedIDs    []string                  `json:"projected_ids"`
	ProjectionEdges []ReasoningProjectionEdge `json:"projection_edges"`
	UnprojectedIDs  []string                  `json:"unprojected_ids"`
}

type ReasoningPartition struct {
	Key            string                  `json:"key"`
	Label          string                  `json:"label"`
	IDs            []string                `json:"ids"`
	Count          int                     `json:"count"`
	InducedMetrics ReasoningInducedMetrics `json:"induced_metrics"`
}

type ReasoningFourRealityBreakdown struct {
	IntendedUnobserved          int `json:"intended_unobserved"`
	ObservedUnproven            int `json:"observed_unproven"`
	ProvenStale                 int `json:"proven_stale"`
	PotentialUntouched          int `json:"potential_untouched"`
	VerifiedCurrent             int `json:"verified_current"`
	UnobservedKnowledgeBoundary int `json:"unobserved_knowledge_boundary"`
}

type ReasoningMeasuredFact struct {
	ID           string   `json:"id"`
	Label        string   `json:"label"`
	Value        any      `json:"value"`
	Unit         string   `json:"unit"`
	Basis        string   `json:"basis"`
	HighlightIDs []string `json:"highlight_ids"`
}

type ReasoningDiscrepancy struct {
	Kind         string   `json:"kind"`
	Scope        string   `json:"scope"`
	Detail       string   `json:"detail"`
	HighlightIDs []string `json:"highlight_ids,omitempty"`
}

type ReasoningSuggestedIntent struct {
	Title                string   `json:"title"`
	ScopeIDs             []string `json:"scope_ids"`
	ExprDigest           string   `json:"expr_digest"`
	Rev                  string   `json:"rev"`
	ProofGapsCount       int      `json:"proof_gaps_count"`
	SummaryText          string   `json:"summary_text"`
	AdjudicatorBoundary  string   `json:"adjudicator_boundary"`
}

type ReasoningAmnionInterpretation struct {
	PlainEnglishQuestion    string                   `json:"plain_english_question"`
	SupportedSummary        string                   `json:"supported_summary"`
	MeasuredFacts           []ReasoningMeasuredFact  `json:"measured_facts"`
	DiscrepanciesAndLimits  []ReasoningDiscrepancy   `json:"discrepancies_and_limits"`
	SuggestedGovernedIntent ReasoningSuggestedIntent `json:"suggested_governed_intent"`
	InterpretationBoundary  string                   `json:"interpretation_boundary"`
}

type ReasoningResult struct {
	SchemaVersion        string                        `json:"schema_version"`
	ReadOnly             bool                          `json:"read_only"`
	RepoScope            string                        `json:"repo_scope"`
	Repository           string                        `json:"repository"`
	Rev                  string                        `json:"rev"`
	TreeSHA              string                        `json:"tree_sha"`
	CompareRev           string                        `json:"compare_rev,omitempty"`
	Stratum              string                        `json:"stratum"`
	ExprDigest           string                        `json:"expr_digest"`
	ASTNodes             int                           `json:"ast_nodes"`
	ASTDepth             int                           `json:"ast_depth"`
	TopOp                string                        `json:"top_op"`
	ResultIDs            []string                      `json:"result_ids"`
	ResultCount          int                           `json:"result_count"`
	TotalUniverseCount   int                           `json:"total_universe_count"`
	InducedEdges         []ReasoningInducedEdge        `json:"induced_edges"`
	InducedMetrics       ReasoningInducedMetrics       `json:"induced_metrics"`
	Venn                 *ReasoningVenn                `json:"venn,omitempty"`
	Projection           *ReasoningProjection          `json:"projection,omitempty"`
	Partitions           []ReasoningPartition          `json:"partitions,omitempty"`
	DecomposeAxis        string                        `json:"decompose_axis,omitempty"`
	FourRealityBreakdown ReasoningFourRealityBreakdown `json:"four_reality_breakdown"`
	AmnionInterpretation ReasoningAmnionInterpretation `json:"amnion_interpretation"`
	ComputeMs            float64                       `json:"compute_ms"`
}

type CodebaseReasoningOptions struct {
	RepoRoot      string
	Rev           string
	CompareRev    string
	PinnedHeadSHA string
	Stratum       string
	Expr          ReasoningExpr
}

var validFourRealityStates = map[string]bool{
	"intended_unobserved":           true,
	"observed_unproven":             true,
	"proven_stale":                  true,
	"potential_untouched":           true,
	"verified_current":              true,
	"unobserved_knowledge_boundary": true,
}

var validReasoningMetrics = map[string]bool{
	"cb_dir":        true,
	"cb_undir":      true,
	"instability":   true,
	"ca":            true,
	"ce":            true,
	"in_scc":        true,
	"sdp_violating": true,
	"bytes":         true,
}

var validProjectTargets = map[string]bool{
	"governance": true,
	"code":       true,
	"spacetime":  true,
}

var validDecomposeAxes = map[string]bool{
	"layer":            true,
	"scc_vs_acyclic":   true,
	"four_reality":     true,
	"instability_band": true,
	"language":         true,
}

var validChangeKinds = map[string]bool{
	"added":    true,
	"modified": true,
	"removed":  true,
}

func isMetricComparator(s string) bool {
	switch s {
	case ">=", "<=", ">", "<", "==":
		return true
	default:
		return false
	}
}

func normalizedChildren(expr ReasoningExpr) []ReasoningExpr {
	if len(expr.Children) > 0 {
		return expr.Children
	}
	if expr.Left != nil && expr.Right != nil {
		return []ReasoningExpr{*expr.Left, *expr.Right}
	}
	if expr.Child != nil {
		return []ReasoningExpr{*expr.Child}
	}
	if expr.Left != nil {
		return []ReasoningExpr{*expr.Left}
	}
	return nil
}

func NormalizeReasoningExpr(expr ReasoningExpr) ReasoningExpr {
	out := ReasoningExpr{
		Op:            strings.ToLower(strings.TrimSpace(expr.Op)),
		RegionID:      strings.TrimSpace(expr.RegionID),
		Layer:         strings.TrimSpace(expr.Layer),
		PathPrefix:    strings.TrimSpace(expr.PathPrefix),
		Direction:     strings.ToLower(strings.TrimSpace(expr.Direction)),
		Hops:          expr.Hops,
		Stratum:       strings.ToLower(strings.TrimSpace(expr.Stratum)),
		GovernanceRef: strings.TrimSpace(expr.GovernanceRef),
		State:         strings.ToLower(strings.TrimSpace(expr.State)),
		CompareRev:    strings.TrimSpace(expr.CompareRev),
		Metric:        strings.ToLower(strings.TrimSpace(expr.Metric)),
		Cmp:           strings.TrimSpace(expr.Cmp),
		Target:        strings.ToLower(strings.TrimSpace(expr.Target)),
		Axis:          strings.ToLower(strings.TrimSpace(expr.Axis)),
	}
	if expr.Value != nil {
		v := *expr.Value
		if !math.IsNaN(v) && !math.IsInf(v, 0) {
			v = round6(v)
		}
		out.Value = &v
	}
	if len(expr.IDs) > 0 {
		out.IDs = dedupSortedTrim(expr.IDs)
	}
	if len(expr.SeedIDs) > 0 {
		out.SeedIDs = dedupSortedTrim(expr.SeedIDs)
	}
	if len(expr.ChangeKinds) > 0 {
		out.ChangeKinds = dedupSortedLower(expr.ChangeKinds)
	}
	kids := normalizedChildren(expr)
	if len(kids) > 0 {
		out.Children = make([]ReasoningExpr, len(kids))
		for i, k := range kids {
			out.Children[i] = NormalizeReasoningExpr(k)
		}
	}
	return out
}

func dedupSortedTrim(in []string) []string {
	seen := make(map[string]struct{}, len(in))
	out := make([]string, 0, len(in))
	for _, s := range in {
		t := strings.TrimSpace(s)
		if t == "" {
			continue
		}
		if _, ok := seen[t]; !ok {
			seen[t] = struct{}{}
			out = append(out, t)
		}
	}
	sort.Strings(out)
	return out
}

func dedupSortedLower(in []string) []string {
	seen := make(map[string]struct{}, len(in))
	out := make([]string, 0, len(in))
	for _, s := range in {
		t := strings.ToLower(strings.TrimSpace(s))
		if t == "" {
			continue
		}
		if _, ok := seen[t]; !ok {
			seen[t] = struct{}{}
			out = append(out, t)
		}
	}
	sort.Strings(out)
	return out
}

func validateRawFiniteValues(expr ReasoningExpr) error {
	nodes := 0
	var walk func(n ReasoningExpr, depth int) error
	walk = func(n ReasoningExpr, depth int) error {
		nodes++
		if nodes > ReasoningMaxNodes {
			return fmt.Errorf("reasoning expression exceeds node budget (%d > %d)", nodes, ReasoningMaxNodes)
		}
		if depth > ReasoningMaxDepth {
			return fmt.Errorf("reasoning expression exceeds max depth (%d > %d)", depth, ReasoningMaxDepth)
		}
		if n.Value != nil && (math.IsNaN(*n.Value) || math.IsInf(*n.Value, 0)) {
			return errors.New("metric_filter value must be finite")
		}
		for _, c := range normalizedChildren(n) {
			if err := walk(c, depth+1); err != nil {
				return err
			}
		}
		return nil
	}
	return walk(expr, 1)
}

func ValidateReasoningExpr(expr ReasoningExpr) (int, int, error) {
	if err := validateRawFiniteValues(expr); err != nil {
		return 0, 0, err
	}
	norm := NormalizeReasoningExpr(expr)
	totalNodes := 0
	maxDepth := 0

	var walk func(n ReasoningExpr, depth int) error
	walk = func(n ReasoningExpr, depth int) error {
		totalNodes++
		if totalNodes > ReasoningMaxNodes {
			return fmt.Errorf("reasoning expression exceeds node budget (%d > %d)", totalNodes, ReasoningMaxNodes)
		}
		if depth > ReasoningMaxDepth {
			return fmt.Errorf("reasoning expression exceeds max depth (%d > %d)", depth, ReasoningMaxDepth)
		}
		if depth > maxDepth {
			maxDepth = depth
		}

		switch n.Op {
		case "entity":
			if len(n.Children) > 0 {
				return errors.New("entity atom must not have children")
			}
			return nil

		case "region":
			if len(n.Children) > 0 {
				return errors.New("region atom must not have children")
			}
			if n.RegionID == "" && n.Layer == "" && n.PathPrefix == "" {
				return errors.New("region atom requires region_id, layer, or path_prefix")
			}
			return nil

		case "neighborhood":
			if len(n.Children) > 0 {
				return errors.New("neighborhood atom must not have children")
			}
			if len(n.SeedIDs) == 0 {
				return errors.New("neighborhood atom requires at least one seed_id")
			}
			dir := n.Direction
			if dir == "" {
				dir = "both"
			}
			if dir != "upstream" && dir != "downstream" && dir != "both" {
				return fmt.Errorf("invalid neighborhood direction %q", n.Direction)
			}
			hops := n.Hops
			if hops == 0 {
				hops = 1
			}
			if hops < 1 || hops > ReasoningMaxHops {
				return fmt.Errorf("neighborhood hops %d out of bounds [1..%d]", hops, ReasoningMaxHops)
			}
			if n.Stratum != "" && n.Stratum != "code_graph" && n.Stratum != "full_graph" {
				return fmt.Errorf("invalid neighborhood stratum %q", n.Stratum)
			}
			return nil

		case "governed_by":
			if len(n.Children) > 0 {
				return errors.New("governed_by atom must not have children")
			}
			return nil

		case "four_reality":
			if len(n.Children) > 0 {
				return errors.New("four_reality atom must not have children")
			}
			if !validFourRealityStates[n.State] {
				return fmt.Errorf("invalid four_reality state %q", n.State)
			}
			return nil

		case "revision_delta":
			if len(n.Children) > 0 {
				return errors.New("revision_delta atom must not have children")
			}
			if n.CompareRev != "" && !ValidateRevParam(n.CompareRev) {
				return fmt.Errorf("invalid revision_delta compare_rev %q", n.CompareRev)
			}
			for _, ck := range n.ChangeKinds {
				if !validChangeKinds[ck] {
					return fmt.Errorf("invalid revision_delta change_kind %q", ck)
				}
			}
			return nil

		case "metric_filter":
			if len(n.Children) > 0 {
				return errors.New("metric_filter atom must not have children")
			}
			if !validReasoningMetrics[n.Metric] {
				return fmt.Errorf("invalid metric_filter metric %q", n.Metric)
			}
			cmp := n.Cmp
			if cmp == "" && (n.Metric == "in_scc" || n.Metric == "sdp_violating") {
				cmp = "=="
			}
			if !isMetricComparator(cmp) {
				return fmt.Errorf("invalid metric_filter comparator %q", n.Cmp)
			}
			if n.Value == nil && n.Metric != "in_scc" && n.Metric != "sdp_violating" {
				return fmt.Errorf("metric_filter %q requires numeric value", n.Metric)
			}
			if n.Value != nil && (math.IsNaN(*n.Value) || math.IsInf(*n.Value, 0)) {
				return errors.New("metric_filter value must be finite")
			}
			if n.Stratum != "" && n.Stratum != "code_graph" && n.Stratum != "full_graph" {
				return fmt.Errorf("invalid metric_filter stratum %q", n.Stratum)
			}
			return nil

		case "union", "intersect":
			if len(n.Children) < 2 {
				return fmt.Errorf("%s operator requires at least 2 children", n.Op)
			}
			for _, c := range n.Children {
				if err := walk(c, depth+1); err != nil {
					return err
				}
			}
			return nil

		case "difference", "compare":
			if len(n.Children) != 2 {
				return fmt.Errorf("%s operator requires exactly 2 children", n.Op)
			}
			for _, c := range n.Children {
				if err := walk(c, depth+1); err != nil {
					return err
				}
			}
			return nil

		case "project":
			if len(n.Children) != 1 {
				return errors.New("project operator requires exactly 1 child")
			}
			if !validProjectTargets[n.Target] {
				return fmt.Errorf("invalid project target %q", n.Target)
			}
			return walk(n.Children[0], depth+1)

		case "decompose":
			if len(n.Children) != 1 {
				return errors.New("decompose operator requires exactly 1 child")
			}
			if !validDecomposeAxes[n.Axis] {
				return fmt.Errorf("invalid decompose axis %q", n.Axis)
			}
			return walk(n.Children[0], depth+1)

		default:
			return fmt.Errorf("unsupported reasoning operator %q", n.Op)
		}
	}

	if err := walk(norm, 1); err != nil {
		return 0, 0, err
	}
	return totalNodes, maxDepth, nil
}

func ComputeReasoningExprDigest(expr ReasoningExpr, repoScope, rev, stratum string, compareRev ...string) string {
	norm := NormalizeReasoningExpr(expr)
	cmp := ""
	if len(compareRev) > 0 {
		cmp = strings.TrimSpace(compareRev[0])
	}
	payload := struct {
		RepoScope  string        `json:"repo_scope"`
		Rev        string        `json:"rev"`
		CompareRev string        `json:"compare_rev,omitempty"`
		Stratum    string        `json:"stratum"`
		Expr       ReasoningExpr `json:"expr"`
	}{
		RepoScope:  repoScope,
		Rev:        rev,
		CompareRev: cmp,
		Stratum:    stratum,
		Expr:       norm,
	}
	raw, _ := json.Marshal(payload)
	sum := sha256.Sum256(raw)
	return hex.EncodeToString(sum[:])
}

func extractCompareRevFromExpr(expr ReasoningExpr) string {
	norm := NormalizeReasoningExpr(expr)
	if norm.Op == "revision_delta" && norm.CompareRev != "" {
		return norm.CompareRev
	}
	for _, c := range norm.Children {
		if r := extractCompareRevFromExpr(c); r != "" {
			return r
		}
	}
	return ""
}

func collectRevisionDeltaNeeds(expr ReasoningExpr) (compareRevs []string, hasFallback bool, wantsRemoved bool) {
	norm := NormalizeReasoningExpr(expr)
	seen := map[string]struct{}{}
	nodes := 0
	var walk func(n ReasoningExpr)
	walk = func(n ReasoningExpr) {
		nodes++
		if nodes > ReasoningMaxNodes {
			return
		}
		if n.Op == "revision_delta" {
			if n.CompareRev != "" {
				seen[n.CompareRev] = struct{}{}
			} else {
				hasFallback = true
			}
			if len(n.ChangeKinds) == 0 {
				wantsRemoved = true
			} else {
				for _, ck := range n.ChangeKinds {
					if ck == "removed" {
						wantsRemoved = true
						break
					}
				}
			}
		}
		for _, c := range n.Children {
			walk(c)
		}
	}
	walk(norm)
	return sortedSetKeys(seen), hasFallback, wantsRemoved
}

func BuildCodebaseReasoning(ctx context.Context, opts CodebaseReasoningOptions) (ReasoningResult, error) {
	t0 := time.Now()
	if _, _, err := ValidateReasoningExpr(opts.Expr); err != nil {
		return ReasoningResult{}, err
	}
	stratum := strings.ToLower(strings.TrimSpace(opts.Stratum))
	if stratum == "" {
		stratum = "code_graph"
	}
	if stratum != "code_graph" && stratum != "full_graph" {
		return ReasoningResult{}, fmt.Errorf("invalid stratum %q", opts.Stratum)
	}

	exprCompareRevs, hasFallbackDelta, wantsRemoved := collectRevisionDeltaNeeds(opts.Expr)
	optsCompareRev := strings.TrimSpace(opts.CompareRev)
	primaryCompareRev := optsCompareRev
	if primaryCompareRev == "" && !hasFallbackDelta && len(exprCompareRevs) == 1 {
		primaryCompareRev = exprCompareRevs[0]
	}

	mesh, err := BuildCodebaseMesh(ctx, CodebaseMeshOptions{
		RepoRoot:      opts.RepoRoot,
		Rev:           opts.Rev,
		CompareRev:    primaryCompareRev,
		PinnedHeadSHA: opts.PinnedHeadSHA,
	})
	if err != nil {
		return ReasoningResult{}, err
	}
	metrics, err := BuildCodebaseMetrics(ctx, CodebaseMetricsOptions{
		RepoRoot:      opts.RepoRoot,
		Rev:           mesh.Revision.SHA,
		CompareRev:    primaryCompareRev,
		PinnedHeadSHA: opts.PinnedHeadSHA,
	})
	if err != nil {
		return ReasoningResult{}, err
	}
	var overlay *CodebaseOverlayResponse
	if ov, oerr := BuildCodebaseGovernanceOverlay(ctx, opts.RepoRoot, mesh.Revision.SHA, opts.PinnedHeadSHA); oerr == nil {
		overlay = &ov
	}

	deltaMeshes := make(map[string]CodebaseMeshResponse, len(exprCompareRevs)+1)
	for _, cr := range exprCompareRevs {
		if cr == primaryCompareRev && mesh.CompareRevision != nil {
			deltaMeshes[cr] = mesh
			continue
		}
		dm, dmErr := BuildCodebaseMesh(ctx, CodebaseMeshOptions{
			RepoRoot:      opts.RepoRoot,
			Rev:           mesh.Revision.SHA,
			CompareRev:    cr,
			PinnedHeadSHA: opts.PinnedHeadSHA,
		})
		if dmErr != nil {
			return ReasoningResult{}, dmErr
		}
		deltaMeshes[cr] = dm
	}
	if hasFallbackDelta && wantsRemoved && mesh.CompareRevision == nil && mesh.Revision.ParentSHA != "" {
		if parentMesh, pErr := BuildCodebaseMesh(ctx, CodebaseMeshOptions{
			RepoRoot:      opts.RepoRoot,
			Rev:           mesh.Revision.SHA,
			CompareRev:    mesh.Revision.ParentSHA,
			PinnedHeadSHA: opts.PinnedHeadSHA,
		}); pErr == nil {
			deltaMeshes[""] = parentMesh
		}
	}

	res, err := evaluateReasoningExprWithDeltas(mesh, metrics, overlay, opts.Expr, stratum, deltaMeshes)
	if err != nil {
		return ReasoningResult{}, err
	}
	res.ComputeMs = math.Round(float64(time.Since(t0).Microseconds())/10.0) / 100.0
	return res, nil
}

type reasoningEvalEnv struct {
	mesh           CodebaseMeshResponse
	metrics        QuantitativeMetricsResponse
	overlay        *CodebaseOverlayResponse
	defaultStratum string
	deltaMeshes    map[string]CodebaseMeshResponse

	compByCanonical map[string]CodebaseComponentNode
	canonicalByID   map[string]string
	allPresentIDs   []string
	removedByCanon  map[string]CodebaseComponentNode

	modMetricsCode map[string]ModuleQuantitativeMetrics
	modMetricsFull map[string]ModuleQuantitativeMetrics
	sdpSetCode     map[string]bool
	sdpSetFull     map[string]bool

	bindingByCanon map[string]CodebaseGovernanceBinding
	frSets         map[string]map[string]bool
	frPrimaryState map[string]string

	upAdjCode   map[string][]string
	downAdjCode map[string][]string
	upAdjFull   map[string][]string
	downAdjFull map[string][]string
}

func newReasoningEvalEnv(mesh CodebaseMeshResponse, metrics QuantitativeMetricsResponse, overlay *CodebaseOverlayResponse, defaultStratum string, deltaMeshes map[string]CodebaseMeshResponse) *reasoningEvalEnv {
	env := &reasoningEvalEnv{
		mesh:            mesh,
		metrics:         metrics,
		overlay:         overlay,
		defaultStratum:  defaultStratum,
		deltaMeshes:     deltaMeshes,
		compByCanonical: make(map[string]CodebaseComponentNode, len(mesh.Components)),
		canonicalByID:   make(map[string]string, len(mesh.Components)*2),
		removedByCanon:  make(map[string]CodebaseComponentNode),
		modMetricsCode:  make(map[string]ModuleQuantitativeMetrics, len(metrics.CodeGraph.Modules)),
		modMetricsFull:  make(map[string]ModuleQuantitativeMetrics, len(metrics.FullGraph.Modules)),
		sdpSetCode:      make(map[string]bool),
		sdpSetFull:      make(map[string]bool),
		bindingByCanon:  make(map[string]CodebaseGovernanceBinding),
		frSets:          make(map[string]map[string]bool, 6),
		frPrimaryState:  make(map[string]string, len(mesh.Components)),
		upAdjCode:       make(map[string][]string),
		downAdjCode:     make(map[string][]string),
		upAdjFull:       make(map[string][]string),
		downAdjFull:     make(map[string][]string),
	}

	for _, c := range mesh.Components {
		cid := c.CanonicalID
		if cid == "" {
			cid = c.ID
		}
		env.canonicalByID[cid] = cid
		env.canonicalByID[c.ID] = cid
		if c.Path != "" {
			env.canonicalByID[c.Path] = cid
		}
		if strings.EqualFold(c.ChangeKind, "removed") {
			env.removedByCanon[cid] = c
			continue
		}
		if _, exists := env.compByCanonical[cid]; !exists {
			env.compByCanonical[cid] = c
			env.allPresentIDs = append(env.allPresentIDs, cid)
		}
	}
	for _, dm := range deltaMeshes {
		for _, c := range dm.Components {
			if !strings.EqualFold(c.ChangeKind, "removed") {
				continue
			}
			cid := c.CanonicalID
			if cid == "" {
				cid = c.ID
			}
			if _, exists := env.removedByCanon[cid]; !exists {
				env.removedByCanon[cid] = c
			}
		}
	}
	sort.Strings(env.allPresentIDs)

	for _, m := range metrics.CodeGraph.Modules {
		cid := env.resolveCanonical(m.CanonicalID)
		if cid == "" {
			cid = env.resolveCanonical(m.ID)
		}
		if cid != "" {
			env.modMetricsCode[cid] = m
		}
	}
	for _, m := range metrics.FullGraph.Modules {
		cid := env.resolveCanonical(m.CanonicalID)
		if cid == "" {
			cid = env.resolveCanonical(m.ID)
		}
		if cid != "" {
			env.modMetricsFull[cid] = m
		}
	}
	for _, v := range metrics.CodeGraph.SDPViolations {
		if fc := env.resolveCanonical(v.From); fc != "" {
			env.sdpSetCode[fc] = true
		}
		if tc := env.resolveCanonical(v.To); tc != "" {
			env.sdpSetCode[tc] = true
		}
	}
	for _, v := range metrics.FullGraph.SDPViolations {
		if fc := env.resolveCanonical(v.From); fc != "" {
			env.sdpSetFull[fc] = true
		}
		if tc := env.resolveCanonical(v.To); tc != "" {
			env.sdpSetFull[tc] = true
		}
	}

	if overlay != nil {
		for _, b := range overlay.Bindings {
			cid := env.resolveCanonical(b.ComponentID)
			if cid == "" {
				cid = strings.TrimSpace(b.ComponentID)
			}
			if cid != "" {
				env.bindingByCanon[cid] = b
			}
		}
	}

	buckets := []FourRealityBucket{
		metrics.FourReality.IntendedUnobserved,
		metrics.FourReality.ObservedUnproven,
		metrics.FourReality.ProvenStale,
		metrics.FourReality.PotentialUntouched,
		metrics.FourReality.VerifiedCurrent,
		metrics.FourReality.UnobservedKnowledgeBoundary,
	}
	for _, b := range buckets {
		set := make(map[string]bool, len(b.EntityIDs))
		for _, raw := range b.EntityIDs {
			cid := env.resolveCanonical(raw)
			if cid == "" {
				cid = raw
			}
			set[cid] = true
		}
		env.frSets[b.State] = set
	}

	frUniverseSet := make(map[string]struct{}, len(env.allPresentIDs))
	for _, cid := range env.allPresentIDs {
		frUniverseSet[cid] = struct{}{}
	}
	for _, set := range env.frSets {
		for cid := range set {
			frUniverseSet[cid] = struct{}{}
		}
	}
	for _, cid := range sortedSetKeys(frUniverseSet) {
		_, isPresent := env.compByCanonical[cid]
		switch {
		case env.frSets["verified_current"][cid]:
			env.frPrimaryState[cid] = "verified_current"
		case env.frSets["proven_stale"][cid]:
			env.frPrimaryState[cid] = "proven_stale"
		case env.frSets["intended_unobserved"][cid]:
			env.frPrimaryState[cid] = "intended_unobserved"
		case env.frSets["unobserved_knowledge_boundary"][cid]:
			env.frPrimaryState[cid] = "unobserved_knowledge_boundary"
		case env.frSets["potential_untouched"][cid]:
			env.frPrimaryState[cid] = "potential_untouched"
		case env.frSets["observed_unproven"][cid] || isPresent:
			env.frPrimaryState[cid] = "observed_unproven"
		default:
			env.frPrimaryState[cid] = "unobserved_knowledge_boundary"
		}
	}

	for _, e := range mesh.Edges {
		if strings.EqualFold(e.ChangeKind, "removed") {
			continue
		}
		fromC := env.resolveCanonical(e.FromCanonicalID)
		if fromC == "" {
			fromC = env.resolveCanonical(e.From)
		}
		toC := env.resolveCanonical(e.ToCanonicalID)
		if toC == "" {
			toC = env.resolveCanonical(e.To)
		}
		if fromC == "" || toC == "" || fromC == toC {
			continue
		}
		env.upAdjFull[fromC] = append(env.upAdjFull[fromC], toC)
		env.downAdjFull[toC] = append(env.downAdjFull[toC], fromC)
		if e.EdgeKind == "import" {
			env.upAdjCode[fromC] = append(env.upAdjCode[fromC], toC)
			env.downAdjCode[toC] = append(env.downAdjCode[toC], fromC)
		}
	}
	for k := range env.upAdjCode {
		env.upAdjCode[k] = dedupSortedTrim(env.upAdjCode[k])
	}
	for k := range env.downAdjCode {
		env.downAdjCode[k] = dedupSortedTrim(env.downAdjCode[k])
	}
	for k := range env.upAdjFull {
		env.upAdjFull[k] = dedupSortedTrim(env.upAdjFull[k])
	}
	for k := range env.downAdjFull {
		env.downAdjFull[k] = dedupSortedTrim(env.downAdjFull[k])
	}

	return env
}

func (env *reasoningEvalEnv) resolveCanonical(ref string) string {
	r := strings.TrimSpace(ref)
	if r == "" {
		return ""
	}
	if cid, ok := env.canonicalByID[r]; ok {
		return cid
	}
	if idx := strings.LastIndex(r, "::"); idx >= 0 && idx+2 < len(r) {
		short := r[idx+2:]
		if cid, ok := env.canonicalByID[short]; ok {
			return cid
		}
	}
	return ""
}

func (env *reasoningEvalEnv) shortLabel(cid string) string {
	if c, ok := env.compByCanonical[cid]; ok {
		if c.ID != "" {
			return c.ID
		}
		if c.Name != "" {
			return c.Name
		}
	}
	if c, ok := env.removedByCanon[cid]; ok && c.ID != "" {
		return c.ID
	}
	if idx := strings.LastIndex(cid, "::"); idx >= 0 && idx+2 < len(cid) {
		return cid[idx+2:]
	}
	return cid
}

type evalNodeOutput struct {
	ids           []string
	venn          *ReasoningVenn
	projection    *ReasoningProjection
	partitions    []ReasoningPartition
	decomposeAxis string
}

func EvaluateReasoningExpr(
	mesh CodebaseMeshResponse,
	metrics QuantitativeMetricsResponse,
	overlay *CodebaseOverlayResponse,
	expr ReasoningExpr,
	defaultStratum string,
) (ReasoningResult, error) {
	return evaluateReasoningExprWithDeltas(mesh, metrics, overlay, expr, defaultStratum, nil)
}

func evaluateReasoningExprWithDeltas(
	mesh CodebaseMeshResponse,
	metrics QuantitativeMetricsResponse,
	overlay *CodebaseOverlayResponse,
	expr ReasoningExpr,
	defaultStratum string,
	deltaMeshes map[string]CodebaseMeshResponse,
) (ReasoningResult, error) {
	t0 := time.Now()
	astNodes, astDepth, err := ValidateReasoningExpr(expr)
	if err != nil {
		return ReasoningResult{}, err
	}
	norm := NormalizeReasoningExpr(expr)
	stratum := strings.ToLower(strings.TrimSpace(defaultStratum))
	if stratum == "" {
		stratum = "code_graph"
	}
	if stratum != "code_graph" && stratum != "full_graph" {
		return ReasoningResult{}, fmt.Errorf("invalid stratum %q", defaultStratum)
	}

	env := newReasoningEvalEnv(mesh, metrics, overlay, stratum, deltaMeshes)
	out := env.eval(norm)

	inducedEdges, inducedMetrics := env.computeInducedSubgraph(out.ids, stratum)
	frBreakdown := env.computeFourRealityBreakdown(out.ids)
	compareRev := ""
	if mesh.CompareRevision != nil {
		compareRev = mesh.CompareRevision.SHA
	} else if pm, ok := deltaMeshes[""]; ok && pm.CompareRevision != nil {
		compareRev = pm.CompareRevision.SHA
	} else {
		compareRev = extractCompareRevFromExpr(norm)
	}
	digest := ComputeReasoningExprDigest(norm, mesh.RepoScope, mesh.Revision.SHA, stratum, compareRev)

	amnion := env.buildAmnionInterpretation(norm, out, inducedMetrics, frBreakdown, digest, stratum)

	return ReasoningResult{
		SchemaVersion:        ReasoningResultSchemaVersion,
		ReadOnly:             true,
		RepoScope:            mesh.RepoScope,
		Repository:           mesh.Repository,
		Rev:                  mesh.Revision.SHA,
		TreeSHA:              mesh.Revision.TreeSHA,
		CompareRev:           compareRev,
		Stratum:              stratum,
		ExprDigest:           digest,
		ASTNodes:             astNodes,
		ASTDepth:             astDepth,
		TopOp:                norm.Op,
		ResultIDs:            out.ids,
		ResultCount:          len(out.ids),
		TotalUniverseCount:   len(env.allPresentIDs),
		InducedEdges:         inducedEdges,
		InducedMetrics:       inducedMetrics,
		Venn:                 out.venn,
		Projection:           out.projection,
		Partitions:           out.partitions,
		DecomposeAxis:        out.decomposeAxis,
		FourRealityBreakdown: frBreakdown,
		AmnionInterpretation: amnion,
		ComputeMs:            math.Round(float64(time.Since(t0).Microseconds())/10.0) / 100.0,
	}, nil
}

func (env *reasoningEvalEnv) eval(n ReasoningExpr) evalNodeOutput {
	switch n.Op {
	case "entity":
		set := make(map[string]struct{}, len(n.IDs))
		for _, raw := range n.IDs {
			if cid := env.resolveCanonical(raw); cid != "" {
				if _, present := env.compByCanonical[cid]; present {
					set[cid] = struct{}{}
				}
			}
		}
		return evalNodeOutput{ids: sortedSetKeys(set)}

	case "region":
		regLow := strings.ToLower(strings.TrimSpace(n.RegionID))
		layerLow := strings.ToLower(strings.TrimSpace(n.Layer))
		prefix := strings.TrimPrefix(strings.TrimSpace(n.PathPrefix), "./")
		prefix = strings.TrimSuffix(prefix, "/")
		set := make(map[string]struct{})
		for _, cid := range env.allPresentIDs {
			c := env.compByCanonical[cid]
			matched := false
			if layerLow != "" && strings.EqualFold(c.Layer, layerLow) {
				matched = true
			}
			if prefix != "" {
				cPath := strings.TrimPrefix(c.Path, "./")
				cID := strings.TrimPrefix(c.ID, "./")
				if cPath == prefix || strings.HasPrefix(cPath, prefix+"/") || cID == prefix || strings.HasPrefix(cID, prefix+"/") {
					matched = true
				}
			}
			if regLow != "" {
				cPath := strings.ToLower(strings.TrimPrefix(c.Path, "./"))
				cID := strings.ToLower(strings.TrimPrefix(c.ID, "./"))
				cLayer := strings.ToLower(c.Layer)
				regClean := strings.TrimPrefix(regLow, "region::")
				regClean = strings.TrimPrefix(regClean, "region:")
				regClean = strings.TrimPrefix(regClean, "layer::")
				regClean = strings.TrimPrefix(regClean, "reg_")
				regClean = strings.TrimSuffix(regClean, "/")
				if cLayer == regClean || cPath == regClean || strings.HasPrefix(cPath, regClean+"/") || cID == regClean || strings.HasPrefix(cID, regClean+"/") {
					matched = true
				}
			}
			if matched {
				set[cid] = struct{}{}
			}
		}
		return evalNodeOutput{ids: sortedSetKeys(set)}

	case "neighborhood":
		st := n.Stratum
		if st == "" {
			st = env.defaultStratum
		}
		dir := n.Direction
		if dir == "" {
			dir = "both"
		}
		hops := n.Hops
		if hops < 1 {
			hops = 1
		}
		if hops > ReasoningMaxHops {
			hops = ReasoningMaxHops
		}
		upAdj := env.upAdjCode
		downAdj := env.downAdjCode
		if st == "full_graph" {
			upAdj = env.upAdjFull
			downAdj = env.downAdjFull
		}
		visited := make(map[string]struct{})
		frontier := make([]string, 0, len(n.SeedIDs))
		for _, raw := range n.SeedIDs {
			if cid := env.resolveCanonical(raw); cid != "" {
				if _, present := env.compByCanonical[cid]; present {
					if _, seen := visited[cid]; !seen {
						visited[cid] = struct{}{}
						frontier = append(frontier, cid)
					}
				}
			}
		}
		for step := 0; step < hops && len(frontier) > 0; step++ {
			next := make([]string, 0)
			for _, cur := range frontier {
				if dir == "upstream" || dir == "both" {
					for _, nb := range upAdj[cur] {
						if _, seen := visited[nb]; !seen {
							visited[nb] = struct{}{}
							next = append(next, nb)
						}
					}
				}
				if dir == "downstream" || dir == "both" {
					for _, nb := range downAdj[cur] {
						if _, seen := visited[nb]; !seen {
							visited[nb] = struct{}{}
							next = append(next, nb)
						}
					}
				}
			}
			frontier = next
		}
		return evalNodeOutput{ids: sortedSetKeys(visited)}

	case "governed_by":
		ref := strings.TrimSpace(n.GovernanceRef)
		refLow := strings.ToLower(ref)
		anyBound := refLow == "" || refLow == "any_bound" || refLow == "*"
		set := make(map[string]struct{})
		for cid, b := range env.bindingByCanon {
			if _, present := env.compByCanonical[cid]; !present {
				continue
			}
			if anyBound {
				set[cid] = struct{}{}
				continue
			}
			matched := strings.EqualFold(b.Status, ref) ||
				strings.EqualFold(b.ProofStatus, ref) ||
				strings.Contains(strings.ToLower(b.IntentSummary), refLow)
			if !matched {
				for _, sp := range b.LinkedSpecs {
					if strings.EqualFold(sp, ref) || strings.Contains(strings.ToLower(sp), refLow) {
						matched = true
						break
					}
				}
			}
			if !matched {
				for _, tk := range b.LinkedTasks {
					if strings.EqualFold(tk, ref) || strings.Contains(strings.ToLower(tk), refLow) {
						matched = true
						break
					}
				}
			}
			if matched {
				set[cid] = struct{}{}
			}
		}
		return evalNodeOutput{ids: sortedSetKeys(set)}

	case "four_reality":
		bucket := env.frSets[n.State]
		set := make(map[string]struct{}, len(bucket))
		for cid := range bucket {

			if _, present := env.compByCanonical[cid]; present {
				set[cid] = struct{}{}
			} else if n.State == "intended_unobserved" || n.State == "unobserved_knowledge_boundary" {
				set[cid] = struct{}{}
			}
		}
		return evalNodeOutput{ids: sortedSetKeys(set)}

	case "revision_delta":
		want := make(map[string]bool)
		if len(n.ChangeKinds) == 0 {
			want["added"] = true
			want["modified"] = true
			want["removed"] = true
		} else {
			for _, ck := range n.ChangeKinds {
				want[ck] = true
			}
		}
		sourceComps := env.mesh.Components
		if n.CompareRev != "" {
			if dm, ok := env.deltaMeshes[n.CompareRev]; ok {
				sourceComps = dm.Components
			}
		} else if dm, ok := env.deltaMeshes[""]; ok {
			sourceComps = dm.Components
		}
		set := make(map[string]struct{})
		for _, c := range sourceComps {
			cid := c.CanonicalID
			if cid == "" {
				cid = c.ID
			}
			ck := strings.ToLower(strings.TrimSpace(c.ChangeKind))
			switch ck {
			case "added":
				if want["added"] {
					set[cid] = struct{}{}
				}
			case "modified", "renamed_exact_git", "renamed_derived_ambiguous", "split", "merged":
				if want["modified"] {
					set[cid] = struct{}{}
				}
			case "removed":
				if want["removed"] {
					set[cid] = struct{}{}
				}
			}
		}
		return evalNodeOutput{ids: sortedSetKeys(set)}

	case "metric_filter":
		st := n.Stratum
		if st == "" {
			st = env.defaultStratum
		}
		modMap := env.modMetricsCode
		sdpSet := env.sdpSetCode
		if st == "full_graph" {
			modMap = env.modMetricsFull
			sdpSet = env.sdpSetFull
		}
		cmp := n.Cmp
		if cmp == "" && (n.Metric == "in_scc" || n.Metric == "sdp_violating") {
			cmp = "=="
		}
		targetVal := 1.0
		if n.Value != nil {
			targetVal = *n.Value
		}
		set := make(map[string]struct{})
		for _, cid := range env.allPresentIDs {
			c := env.compByCanonical[cid]
			m, hasMod := modMap[cid]
			var v float64
			defined := true
			switch n.Metric {
			case "cb_dir":
				if !hasMod {
					defined = false
				} else {
					v = m.CBDir
				}
			case "cb_undir":
				if !hasMod {
					defined = false
				} else {
					v = m.CBUndir
				}
			case "instability":

				if !hasMod || m.Instability == nil {
					defined = false
				} else {
					v = *m.Instability
				}
			case "ca":
				if !hasMod {
					defined = false
				} else {
					v = float64(m.Ca)
				}
			case "ce":
				if !hasMod {
					defined = false
				} else {
					v = float64(m.Ce)
				}
			case "in_scc":
				if !hasMod {
					defined = false
				} else if m.InSCC {
					v = 1
				} else {
					v = 0
				}
			case "sdp_violating":
				if !hasMod {
					defined = false
				} else if sdpSet[cid] {
					v = 1
				} else {
					v = 0
				}
			case "bytes":
				v = float64(c.SourceBytes)
			default:
				defined = false
			}
			if defined && compareMetricFloat(v, cmp, targetVal) {
				set[cid] = struct{}{}
			}
		}
		return evalNodeOutput{ids: sortedSetKeys(set)}

	case "union":
		set := make(map[string]struct{})
		for _, child := range n.Children {
			co := env.eval(child)
			for _, id := range co.ids {
				set[id] = struct{}{}
			}
		}
		return evalNodeOutput{ids: sortedSetKeys(set)}

	case "intersect":
		childOuts := make([]evalNodeOutput, len(n.Children))
		for i, child := range n.Children {
			childOuts[i] = env.eval(child)
		}
		res := intersectSlices(childOuts[0].ids, childOuts[1].ids)
		for i := 2; i < len(childOuts); i++ {
			res = intersectSlices(res, childOuts[i].ids)
		}
		var venn *ReasoningVenn
		if len(childOuts) == 2 {
			v := env.buildVenn(childOuts[0].ids, childOuts[1].ids, false)
			venn = &v
		}
		return evalNodeOutput{ids: res, venn: venn}

	case "difference":
		left := env.eval(n.Children[0]).ids
		right := env.eval(n.Children[1]).ids
		res := diffSlices(left, right)
		v := env.buildVenn(left, right, false)
		return evalNodeOutput{ids: res, venn: &v}

	case "compare":
		left := env.eval(n.Children[0]).ids
		right := env.eval(n.Children[1]).ids
		v := env.buildVenn(left, right, true)
		unionIDs := unionSlices(left, right)
		return evalNodeOutput{ids: unionIDs, venn: &v}

	case "project":
		child := env.eval(n.Children[0])
		proj := env.computeProjection(child.ids, n.Target)
		return evalNodeOutput{ids: child.ids, projection: &proj}

	case "decompose":
		child := env.eval(n.Children[0])
		parts := env.computeDecompose(child.ids, n.Axis)
		return evalNodeOutput{ids: child.ids, partitions: parts, decomposeAxis: n.Axis}
	}
	return evalNodeOutput{ids: []string{}}
}

func compareMetricFloat(a float64, cmp string, b float64) bool {
	const eps = 1e-9
	switch cmp {
	case ">=":
		return a >= b-eps
	case "<=":
		return a <= b+eps
	case ">":
		return a > b+eps
	case "<":
		return a < b-eps
	case "==":
		return math.Abs(a-b) <= eps
	default:
		return false
	}
}

func sortedSetKeys(set map[string]struct{}) []string {
	out := make([]string, 0, len(set))
	for k := range set {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

func unionSlices(a, b []string) []string {
	set := make(map[string]struct{}, len(a)+len(b))
	for _, x := range a {
		set[x] = struct{}{}
	}
	for _, x := range b {
		set[x] = struct{}{}
	}
	return sortedSetKeys(set)
}

func intersectSlices(a, b []string) []string {
	bSet := make(map[string]struct{}, len(b))
	for _, x := range b {
		bSet[x] = struct{}{}
	}
	out := make([]string, 0)
	for _, x := range a {
		if _, ok := bSet[x]; ok {
			out = append(out, x)
		}
	}
	return out
}

func diffSlices(a, b []string) []string {
	bSet := make(map[string]struct{}, len(b))
	for _, x := range b {
		bSet[x] = struct{}{}
	}
	out := make([]string, 0)
	for _, x := range a {
		if _, ok := bSet[x]; !ok {
			out = append(out, x)
		}
	}
	return out
}

func (env *reasoningEvalEnv) buildVenn(left, right []string, includeDiff bool) ReasoningVenn {
	leftSet := make(map[string]struct{}, len(left))
	for _, x := range left {
		leftSet[x] = struct{}{}
	}
	rightSet := make(map[string]struct{}, len(right))
	for _, x := range right {
		rightSet[x] = struct{}{}
	}
	onlyLeft := make([]string, 0)
	both := make([]string, 0)
	onlyRight := make([]string, 0)
	for _, x := range left {
		if _, ok := rightSet[x]; ok {
			both = append(both, x)
		} else {
			onlyLeft = append(onlyLeft, x)
		}
	}
	for _, x := range right {
		if _, ok := leftSet[x]; !ok {
			onlyRight = append(onlyRight, x)
		}
	}
	unionCount := len(onlyLeft) + len(both) + len(onlyRight)
	var jaccard *float64
	if unionCount > 0 {
		jaccard = floatPtr(float64(len(both)) / float64(unionCount))
	}
	venn := ReasoningVenn{
		LeftIDs:        left,
		RightIDs:       right,
		OnlyLeft:       onlyLeft,
		Both:           both,
		OnlyRight:      onlyRight,
		LeftCount:      len(left),
		RightCount:     len(right),
		OnlyLeftCount:  len(onlyLeft),
		BothCount:      len(both),
		OnlyRightCount: len(onlyRight),
		Jaccard:        jaccard,
	}
	if includeDiff {
		_, lm := env.computeInducedSubgraph(left, env.defaultStratum)
		_, rm := env.computeInducedSubgraph(right, env.defaultStratum)
		venn.LeftMetrics = &lm
		venn.RightMetrics = &rm
		venn.Diff = &ReasoningSubgraphDiff{
			DeltaV:         rm.V - lm.V,
			DeltaE:         rm.EUndir - lm.EUndir,
			DeltaEDir:      rm.EDir - lm.EDir,
			DeltaBeta1:     rm.Beta1 - lm.Beta1,
			DeltaTriangles: rm.TrianglesTotal - lm.TrianglesTotal,
			DeltaSCC:       rm.SCCsCount - lm.SCCsCount,
			DeltaSDP:       rm.SDPViolationsCount - lm.SDPViolationsCount,
		}
	}
	return venn
}

func (env *reasoningEvalEnv) computeProjection(sourceIDs []string, target string) ReasoningProjection {
	projSet := make(map[string]struct{})
	edges := make([]ReasoningProjectionEdge, 0)
	unprojected := make([]string, 0)

	for _, cid := range sourceIDs {
		switch target {
		case "governance":
			b, has := env.bindingByCanon[cid]
			if !has {
				unprojected = append(unprojected, cid)
				continue
			}
			linkedCount := 0
			for _, sp := range b.LinkedSpecs {
				if strings.TrimSpace(sp) == "" {
					continue
				}
				toID := "gov::spec::" + strings.TrimSpace(sp)
				projSet[toID] = struct{}{}
				edges = append(edges, ReasoningProjectionEdge{
					From:        cid,
					To:          toID,
					Relation:    "governed_by_spec",
					Basis:       fmt.Sprintf("revision_binding(%s,%s)", b.Status, b.ProofStatus),
					Status:      b.Status,
					RevisionSHA: b.RevisionSHA,
				})
				linkedCount++
			}
			for _, tk := range b.LinkedTasks {
				if strings.TrimSpace(tk) == "" {
					continue
				}
				toID := "gov::task::" + strings.TrimSpace(tk)
				projSet[toID] = struct{}{}
				edges = append(edges, ReasoningProjectionEdge{
					From:        cid,
					To:          toID,
					Relation:    "governed_by_task",
					Basis:       fmt.Sprintf("revision_binding(%s,%s)", b.Status, b.ProofStatus),
					Status:      b.Status,
					RevisionSHA: b.RevisionSHA,
				})
				linkedCount++
			}
			if linkedCount == 0 {
				toID := "gov::binding::" + env.shortLabel(cid)
				projSet[toID] = struct{}{}
				edges = append(edges, ReasoningProjectionEdge{
					From:        cid,
					To:          toID,
					Relation:    "revision_governance_binding",
					Basis:       fmt.Sprintf("revision_binding(%s,%s)", b.Status, b.ProofStatus),
					Status:      b.Status,
					RevisionSHA: b.RevisionSHA,
				})
			}

		case "code":
			if _, present := env.compByCanonical[cid]; present {
				projSet[cid] = struct{}{}
				edges = append(edges, ReasoningProjectionEdge{
					From:        cid,
					To:          cid,
					Relation:    "verified_code_identity",
					Basis:       "committed_tree_node",
					Status:      "current",
					RevisionSHA: env.mesh.Revision.SHA,
				})
			} else {
				unprojected = append(unprojected, cid)
			}

		case "spacetime":
			if c, present := env.compByCanonical[cid]; present && env.mesh.Revision.SHA != "" {
				toID := fmt.Sprintf("spacetime::%s@%s", env.shortLabel(cid), shortDigest8(env.mesh.Revision.SHA))
				projSet[toID] = struct{}{}
				basis := "committed_snapshot"
				if c.CorrespondenceBasis != "" {
					basis = c.CorrespondenceBasis
				}
				edges = append(edges, ReasoningProjectionEdge{
					From:        cid,
					To:          toID,
					Relation:    "spacetime_revision_slice",
					Basis:       basis,
					Status:      c.ChangeKind,
					RevisionSHA: env.mesh.Revision.SHA,
				})
			} else {
				unprojected = append(unprojected, cid)
			}
		}
	}

	sort.Slice(edges, func(i, j int) bool {
		if edges[i].From != edges[j].From {
			return edges[i].From < edges[j].From
		}
		if edges[i].To != edges[j].To {
			return edges[i].To < edges[j].To
		}
		return edges[i].Relation < edges[j].Relation
	})
	sort.Strings(unprojected)

	return ReasoningProjection{
		Target:          target,
		SourceIDs:       sourceIDs,
		ProjectedIDs:    sortedSetKeys(projSet),
		ProjectionEdges: edges,
		UnprojectedIDs:  unprojected,
	}
}

func (env *reasoningEvalEnv) computeDecompose(ids []string, axis string) []ReasoningPartition {
	groups := make(map[string][]string)
	labels := make(map[string]string)

	modMap := env.modMetricsCode
	if env.defaultStratum == "full_graph" {
		modMap = env.modMetricsFull
	}

	for _, cid := range ids {
		c, hasComp := env.compByCanonical[cid]
		var key, label string
		switch axis {
		case "layer":
			if hasComp && strings.TrimSpace(c.Layer) != "" {
				key = strings.ToLower(strings.TrimSpace(c.Layer))
				label = "Layer: " + strings.TrimSpace(c.Layer)
			} else {
				key = "unclassified"
				label = "Layer: Unclassified"
			}
		case "scc_vs_acyclic":
			if !hasComp {
				key = "not_in_graph"
				label = "Not in Graph"
			} else if m, ok := modMap[cid]; !ok {
				key = "not_in_graph"
				label = "Not in Graph"
			} else if m.InSCC {
				key = "in_scc"
				label = "In Directed Cycle (SCC)"
			} else {
				key = "acyclic"
				label = "Acyclic (DAG)"
			}
		case "four_reality":
			st := env.frPrimaryState[cid]
			if st == "" {
				st = "unobserved_knowledge_boundary"
			}
			key = st
			label = formatFourRealityLabel(st)
		case "instability_band":
			m, ok := modMap[cid]
			if !ok || m.Instability == nil {
				key = "isolated_null"
				label = "Isolated (I = null)"
			} else if *m.Instability < 0.33 {
				key = "stable"
				label = "Stable (I < 0.33)"
			} else if *m.Instability <= 0.67 {
				key = "balanced"
				label = "Balanced (0.33 <= I <= 0.67)"
			} else {
				key = "volatile"
				label = "Volatile (I > 0.67)"
			}
		case "language":
			if hasComp && strings.TrimSpace(c.Language) != "" {
				key = strings.ToLower(strings.TrimSpace(c.Language))
				label = "Language: " + strings.TrimSpace(c.Language)
			} else {
				key = "unknown"
				label = "Language: Unknown"
			}
		default:
			key = "all"
			label = "All"
		}
		groups[key] = append(groups[key], cid)
		labels[key] = label
	}

	keys := make([]string, 0, len(groups))
	for k := range groups {
		keys = append(keys, k)
	}
	sort.Strings(keys)

	parts := make([]ReasoningPartition, 0, len(keys))
	for _, k := range keys {
		gIDs := groups[k]
		sort.Strings(gIDs)
		_, im := env.computeInducedSubgraph(gIDs, env.defaultStratum)
		parts = append(parts, ReasoningPartition{
			Key:            k,
			Label:          labels[k],
			IDs:            gIDs,
			Count:          len(gIDs),
			InducedMetrics: im,
		})
	}
	return parts
}

func (env *reasoningEvalEnv) computeInducedSubgraph(ids []string, stratum string) ([]ReasoningInducedEdge, ReasoningInducedMetrics) {
	present := make([]string, 0, len(ids))
	idxOf := make(map[string]int, len(ids))
	for _, cid := range ids {
		if _, ok := env.compByCanonical[cid]; ok {
			if _, dup := idxOf[cid]; !dup {
				idxOf[cid] = len(present)
				present = append(present, cid)
			}
		}
	}
	n := len(present)
	if n == 0 {
		return []ReasoningInducedEdge{}, ReasoningInducedMetrics{}
	}

	includeSpec := stratum == "full_graph"
	type dirPair struct{ u, v int }
	dirSeen := make(map[dirPair]bool)
	undirSeen := make(map[dirPair]bool)
	outAdj := make([][]int, n)
	inDeg := make([]int, n)
	outDeg := make([]int, n)
	undirAdj := make([][]int, n)
	inducedEdges := make([]ReasoningInducedEdge, 0)

	for _, e := range env.mesh.Edges {
		if strings.EqualFold(e.ChangeKind, "removed") {
			continue
		}
		if !includeSpec && e.EdgeKind != "import" {
			continue
		}
		fc := env.resolveCanonical(e.FromCanonicalID)
		if fc == "" {
			fc = env.resolveCanonical(e.From)
		}
		tc := env.resolveCanonical(e.ToCanonicalID)
		if tc == "" {
			tc = env.resolveCanonical(e.To)
		}
		u, uOK := idxOf[fc]
		v, vOK := idxOf[tc]
		if !uOK || !vOK || u == v {
			continue
		}
		dp := dirPair{u: u, v: v}
		if !dirSeen[dp] {
			dirSeen[dp] = true
			outAdj[u] = append(outAdj[u], v)
			outDeg[u]++
			inDeg[v]++
			eid := e.EdgeID
			if eid == "" {
				eid = fc + "->" + tc + ":" + e.EdgeKind
			}
			w := e.Weight
			if w <= 0 {
				w = 1
			}
			inducedEdges = append(inducedEdges, ReasoningInducedEdge{
				EdgeID:          eid,
				FromCanonicalID: fc,
				ToCanonicalID:   tc,
				From:            e.From,
				To:              e.To,
				EdgeKind:        e.EdgeKind,
				Weight:          w,
			})
		}
		a, b := u, v
		if a > b {
			a, b = b, a
		}
		up := dirPair{u: a, v: b}
		if !undirSeen[up] {
			undirSeen[up] = true
			undirAdj[u] = append(undirAdj[u], v)
			undirAdj[v] = append(undirAdj[v], u)
		}
	}

	sort.Slice(inducedEdges, func(i, j int) bool {
		if inducedEdges[i].FromCanonicalID != inducedEdges[j].FromCanonicalID {
			return inducedEdges[i].FromCanonicalID < inducedEdges[j].FromCanonicalID
		}
		if inducedEdges[i].ToCanonicalID != inducedEdges[j].ToCanonicalID {
			return inducedEdges[i].ToCanonicalID < inducedEdges[j].ToCanonicalID
		}
		return inducedEdges[i].EdgeID < inducedEdges[j].EdgeID
	})

	for i := 0; i < n; i++ {
		sort.Ints(outAdj[i])
		sort.Ints(undirAdj[i])
	}

	visited := make([]bool, n)
	beta0 := 0
	queue := make([]int, 0, n)
	for i := 0; i < n; i++ {
		if visited[i] {
			continue
		}
		beta0++
		visited[i] = true
		queue = append(queue[:0], i)
		for head := 0; head < len(queue); head++ {
			cur := queue[head]
			for _, nb := range undirAdj[cur] {
				if !visited[nb] {
					visited[nb] = true
					queue = append(queue, nb)
				}
			}
		}
	}

	eDir := len(dirSeen)
	eUndir := len(undirSeen)
	beta1 := eUndir - n + beta0
	if beta1 < 0 {
		beta1 = 0
	}

	trianglesTotal := 0
	trianglesCyclic := 0
	for u := 0; u < n; u++ {
		nu := undirAdj[u]
		for _, v := range nu {
			if v <= u {
				continue
			}
			nv := undirAdj[v]

			i, j := 0, 0
			for i < len(nu) && j < len(nv) {
				if nu[i] < nv[j] {
					i++
				} else if nv[j] < nu[i] {
					j++
				} else {
					w := nu[i]
					if w > v {
						trianglesTotal++
						uv := dirSeen[dirPair{u, v}]
						vw := dirSeen[dirPair{v, w}]
						wu := dirSeen[dirPair{w, u}]
						vu := dirSeen[dirPair{v, u}]
						wv := dirSeen[dirPair{w, v}]
						uw := dirSeen[dirPair{u, w}]
						if (uv && vw && wu) || (vu && uw && wv) {
							trianglesCyclic++
						}
					}
					i++
					j++
				}
			}
		}
	}

	sccsCount := countNonTrivialSCCs(n, outAdj)

	instab := make([]*float64, n)
	instabSum := 0.0
	instabDef := 0
	totalIn := 0
	for i := 0; i < n; i++ {
		tot := inDeg[i] + outDeg[i]
		if tot > 0 {
			val := float64(outDeg[i]) / float64(tot)
			instab[i] = floatPtr(val)
			instabSum += val
			instabDef++
		}
		totalIn += inDeg[i]
	}

	var meanInstab *float64
	if instabDef > 0 {
		meanInstab = floatPtr(instabSum / float64(instabDef))
	}

	sdpCount := 0
	for dp := range dirSeen {
		iu := instab[dp.u]
		iv := instab[dp.v]
		if iu != nil && iv != nil && *iu+1e-9 < *iv {
			sdpCount++
		}
	}

	var hhiIn *float64
	if totalIn > 0 {
		hhi := 0.0
		denom := float64(totalIn)
		for i := 0; i < n; i++ {
			if inDeg[i] > 0 {
				s := float64(inDeg[i]) / denom
				hhi += s * s
			}
		}
		hhiIn = floatPtr(hhi)
	}

	return inducedEdges, ReasoningInducedMetrics{
		V:                  n,
		EDir:               eDir,
		EUndir:             eUndir,
		Beta0:              beta0,
		Beta1:              beta1,
		TrianglesTotal:     trianglesTotal,
		TrianglesCyclic:    trianglesCyclic,
		SCCsCount:          sccsCount,
		SDPViolationsCount: sdpCount,
		MeanInstability:    meanInstab,
		HHIIn:              hhiIn,
	}
}

func countNonTrivialSCCs(n int, outAdj [][]int) int {
	index := 0
	indices := make([]int, n)
	lowlink := make([]int, n)
	onStack := make([]bool, n)
	for i := range indices {
		indices[i] = -1
	}
	stack := make([]int, 0, n)
	count := 0

	var strongconnect func(v int)
	strongconnect = func(v int) {
		indices[v] = index
		lowlink[v] = index
		index++
		stack = append(stack, v)
		onStack[v] = true

		for _, w := range outAdj[v] {
			if indices[w] == -1 {
				strongconnect(w)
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
			size := 0
			for {
				w := stack[len(stack)-1]
				stack = stack[:len(stack)-1]
				onStack[w] = false
				size++
				if w == v {
					break
				}
			}
			if size >= 2 {
				count++
			}
		}
	}

	for i := 0; i < n; i++ {
		if indices[i] == -1 {
			strongconnect(i)
		}
	}
	return count
}

func (env *reasoningEvalEnv) computeFourRealityBreakdown(ids []string) ReasoningFourRealityBreakdown {
	var b ReasoningFourRealityBreakdown
	for _, cid := range ids {
		if env.frSets["intended_unobserved"][cid] {
			b.IntendedUnobserved++
		}
		if env.frSets["observed_unproven"][cid] {
			b.ObservedUnproven++
		}
		if env.frSets["proven_stale"][cid] {
			b.ProvenStale++
		}
		if env.frSets["potential_untouched"][cid] {
			b.PotentialUntouched++
		}
		if env.frSets["verified_current"][cid] {
			b.VerifiedCurrent++
		}
		if env.frSets["unobserved_knowledge_boundary"][cid] {
			b.UnobservedKnowledgeBoundary++
		}
	}
	return b
}

func (env *reasoningEvalEnv) formatExprEnglish(n ReasoningExpr) string {
	switch n.Op {
	case "entity":
		if len(n.IDs) == 0 {
			return "empty entity selection"
		}
		if len(n.IDs) == 1 {
			return fmt.Sprintf("module %s", env.shortLabel(env.resolveCanonical(n.IDs[0])))
		}
		if len(n.IDs) <= 3 {
			lbls := make([]string, len(n.IDs))
			for i, id := range n.IDs {
				lbls[i] = env.shortLabel(env.resolveCanonical(id))
			}
			return fmt.Sprintf("selected modules {%s}", strings.Join(lbls, ", "))
		}
		return fmt.Sprintf("spatial selection of %d modules", len(n.IDs))

	case "region":
		parts := make([]string, 0, 3)
		if n.RegionID != "" {
			parts = append(parts, "region "+n.RegionID)
		}
		if n.Layer != "" {
			parts = append(parts, "layer "+n.Layer)
		}
		if n.PathPrefix != "" {
			parts = append(parts, "path "+n.PathPrefix)
		}
		return strings.Join(parts, " / ")

	case "neighborhood":
		dir := n.Direction
		if dir == "" {
			dir = "both"
		}
		hops := n.Hops
		if hops < 1 {
			hops = 1
		}
		seeds := make([]string, 0, len(n.SeedIDs))
		for i, s := range n.SeedIDs {
			if i >= 2 {
				seeds = append(seeds, fmt.Sprintf("+%d more", len(n.SeedIDs)-2))
				break
			}
			cid := env.resolveCanonical(s)
			if cid != "" {
				seeds = append(seeds, env.shortLabel(cid))
			} else {
				seeds = append(seeds, s)
			}
		}
		return fmt.Sprintf("%d-hop %s neighborhood of %s", hops, dir, strings.Join(seeds, ", "))

	case "governed_by":
		if n.GovernanceRef == "" || strings.EqualFold(n.GovernanceRef, "any_bound") {
			return "modules with revision-bound governance records"
		}
		return fmt.Sprintf("modules governed by %s", n.GovernanceRef)

	case "four_reality":
		return fmt.Sprintf("modules in 4-Reality state %s", formatFourRealityLabel(n.State))

	case "revision_delta":
		kinds := n.ChangeKinds
		if len(kinds) == 0 {
			kinds = []string{"added", "modified", "removed"}
		}
		revLbl := "compare baseline"
		if n.CompareRev != "" {
			revLbl = shortDigest8(n.CompareRev)
		}
		return fmt.Sprintf("committed %s changes since %s", strings.Join(kinds, "/"), revLbl)

	case "metric_filter":
		cmp := n.Cmp
		if cmp == "" {
			cmp = "=="
		}
		valStr := "true"
		if n.Value != nil {
			valStr = fmt.Sprintf("%g", *n.Value)
		}
		return fmt.Sprintf("modules where %s %s %s", n.Metric, cmp, valStr)

	case "union":
		sub := make([]string, len(n.Children))
		for i, c := range n.Children {
			sub[i] = env.formatExprEnglish(c)
		}
		return "(" + strings.Join(sub, " OR ") + ")"

	case "intersect":
		sub := make([]string, len(n.Children))
		for i, c := range n.Children {
			sub[i] = env.formatExprEnglish(c)
		}
		return "(" + strings.Join(sub, " AND ") + ")"

	case "difference":
		return fmt.Sprintf("(%s EXCLUDING %s)", env.formatExprEnglish(n.Children[0]), env.formatExprEnglish(n.Children[1]))

	case "compare":
		return fmt.Sprintf("Compare (%s) vs (%s)", env.formatExprEnglish(n.Children[0]), env.formatExprEnglish(n.Children[1]))

	case "project":
		return fmt.Sprintf("Project (%s) into %s world", env.formatExprEnglish(n.Children[0]), n.Target)

	case "decompose":
		return fmt.Sprintf("Decompose (%s) by %s", env.formatExprEnglish(n.Children[0]), n.Axis)
	}
	return n.Op
}

func (env *reasoningEvalEnv) buildAmnionInterpretation(
	norm ReasoningExpr,
	out evalNodeOutput,
	im ReasoningInducedMetrics,
	fr ReasoningFourRealityBreakdown,
	digest string,
	stratum string,
) ReasoningAmnionInterpretation {
	question := fmt.Sprintf("Which committed modules in %s (%s, %s) satisfy: %s?",
		env.mesh.Repository, shortDigest8(env.mesh.Revision.SHA), stratum, env.formatExprEnglish(norm))

	summary := fmt.Sprintf(
		"Matched %d of %d committed modules (%d directed / %d undirected induced edges, beta_1=%d, %d SCCs, %d SDP violations). Epistemic breakdown: %d verified_current, %d observed_unproven, %d proven_stale, %d potential_untouched.",
		len(out.ids), len(env.allPresentIDs), im.EDir, im.EUndir, im.Beta1, im.SCCsCount, im.SDPViolationsCount,
		fr.VerifiedCurrent, fr.ObservedUnproven, fr.ProvenStale, fr.PotentialUntouched,
	)

	facts := make([]ReasoningMeasuredFact, 0, 8)
	facts = append(facts, ReasoningMeasuredFact{
		ID:           "result_cardinality",
		Label:        "Matched Committed Modules",
		Value:        fmt.Sprintf("%d / %d", len(out.ids), len(env.allPresentIDs)),
		Unit:         "modules",
		Basis:        fmt.Sprintf("Exact AST evaluation (%s) on %s @ %s", norm.Op, stratum, shortDigest8(env.mesh.Revision.SHA)),
		HighlightIDs: limitIDs(out.ids, 8),
	})

	facts = append(facts, ReasoningMeasuredFact{
		ID:           "induced_topology",
		Label:        "Induced Subgraph Invariants",
		Value:        fmt.Sprintf("V=%d, E_u=%d, beta_0=%d, beta_1=%d, T=%d (cyc=%d)", im.V, im.EUndir, im.Beta0, im.Beta1, im.TrianglesTotal, im.TrianglesCyclic),
		Unit:         "topology",
		Basis:        "Exact 1-skeleton Betti numbers and triangle motifs over G[result_ids]",
		HighlightIDs: limitIDs(out.ids, 6),
	})

	meanIStr := "null (all isolated)"
	if im.MeanInstability != nil {
		meanIStr = fmt.Sprintf("%.3f", *im.MeanInstability)
	}
	facts = append(facts, ReasoningMeasuredFact{
		ID:           "induced_stability_cycles",
		Label:        "Cycles, SDP Violations & Mean Instability",
		Value:        fmt.Sprintf("SCCs=%d, SDP=%d, mean_I=%s", im.SCCsCount, im.SDPViolationsCount, meanIStr),
		Unit:         "stability",
		Basis:        "Tarjan non-trivial SCCs and Stable Dependencies Principle over G[result_ids]",
		HighlightIDs: limitIDs(out.ids, 6),
	})

	if out.venn != nil {
		jStr := "null"
		if out.venn.Jaccard != nil {
			jStr = fmt.Sprintf("%.3f", *out.venn.Jaccard)
		}
		facts = append(facts, ReasoningMeasuredFact{
			ID:           "venn_partition",
			Label:        "3-Way Spatial Venn Partition",
			Value:        fmt.Sprintf("A\\B=%d, A∩B=%d, B\\A=%d (Jaccard=%s)", out.venn.OnlyLeftCount, out.venn.BothCount, out.venn.OnlyRightCount, jStr),
			Unit:         "set_partition",
			Basis:        "Exact sorted set comparison between left and right AST operands",
			HighlightIDs: limitIDs(out.venn.Both, 8),
		})
		if out.venn.Diff != nil {
			d := out.venn.Diff
			facts = append(facts, ReasoningMeasuredFact{
				ID:           "compare_subgraph_diff",
				Label:        "Compare Subgraph Differential (B - A)",
				Value:        fmt.Sprintf("dV=%+d, dE=%+d, dBeta1=%+d, dT=%+d, dSCC=%+d, dSDP=%+d", d.DeltaV, d.DeltaE, d.DeltaBeta1, d.DeltaTriangles, d.DeltaSCC, d.DeltaSDP),
				Unit:         "delta",
				Basis:        "Exact induced-subgraph invariant difference between right and left sets",
				HighlightIDs: limitIDs(out.venn.OnlyRight, 8),
			})
		}
	}

	if out.projection != nil {
		facts = append(facts, ReasoningMeasuredFact{
			ID:           "cross_world_projection",
			Label:        fmt.Sprintf("Verified Projection to %s", out.projection.Target),
			Value:        fmt.Sprintf("%d projected targets (%d edges), %d unprojected", len(out.projection.ProjectedIDs), len(out.projection.ProjectionEdges), len(out.projection.UnprojectedIDs)),
			Unit:         "projection",
			Basis:        "Strictly follows verified (repo, component, revision) bindings; zero heuristic links",
			HighlightIDs: limitIDs(out.projection.SourceIDs, 8),
		})
	}

	if len(out.partitions) > 0 {
		sumCount := 0
		partsText := make([]string, 0, len(out.partitions))
		for _, p := range out.partitions {
			sumCount += p.Count
			partsText = append(partsText, fmt.Sprintf("%s=%d", p.Key, p.Count))
		}
		facts = append(facts, ReasoningMeasuredFact{
			ID:           "decompose_conservation",
			Label:        fmt.Sprintf("Decompose by %s (Conservation)", out.decomposeAxis),
			Value:        fmt.Sprintf("sum=%d/%d (%s)", sumCount, len(out.ids), strings.Join(partsText, ", ")),
			Unit:         "partition",
			Basis:        "Exact disjoint partition conserving 100% of constituents (0 dropped, 0 duplicated)",
			HighlightIDs: limitIDs(out.ids, 8),
		})
	}

	discrepancies := make([]ReasoningDiscrepancy, 0, 6)
	if fr.ObservedUnproven > 0 {
		unprovenIDs := make([]string, 0)
		for _, cid := range out.ids {
			if env.frSets["observed_unproven"][cid] {
				unprovenIDs = append(unprovenIDs, cid)
			}
		}
		discrepancies = append(discrepancies, ReasoningDiscrepancy{
			Kind:         "missing_governance_proof",
			Scope:        "four_reality",
			Detail:       fmt.Sprintf("%d matched modules are observed_unproven (present in committed Git tree with no current verified Decapod proof).", fr.ObservedUnproven),
			HighlightIDs: limitIDs(unprovenIDs, 8),
		})
	}
	if fr.ProvenStale > 0 {
		staleIDs := make([]string, 0)
		for _, cid := range out.ids {
			if env.frSets["proven_stale"][cid] {
				staleIDs = append(staleIDs, cid)
			}
		}
		discrepancies = append(discrepancies, ReasoningDiscrepancy{
			Kind:         "stale_governance_proof",
			Scope:        "four_reality",
			Detail:       fmt.Sprintf("%d matched modules carry stale or historical proofs bound to an earlier commit.", fr.ProvenStale),
			HighlightIDs: limitIDs(staleIDs, 8),
		})
	}
	if out.projection != nil && len(out.projection.UnprojectedIDs) > 0 {
		discrepancies = append(discrepancies, ReasoningDiscrepancy{
			Kind:         "unprojected_constituents",
			Scope:        "projection_" + out.projection.Target,
			Detail:       fmt.Sprintf("%d source modules have no verified binding in the %s world and were intentionally left unprojected.", len(out.projection.UnprojectedIDs), out.projection.Target),
			HighlightIDs: limitIDs(out.projection.UnprojectedIDs, 8),
		})
	}
	if len(env.mesh.Coverage.UnsupportedLanguages) > 0 {
		discrepancies = append(discrepancies, ReasoningDiscrepancy{
			Kind:   "unsupported_languages",
			Scope:  "static_edge_extraction",
			Detail: "Static dependency extraction does not parse: " + strings.Join(env.mesh.Coverage.UnsupportedLanguages, ", "),
		})
	}
	if env.mesh.Anchor.IsShallow || strings.EqualFold(env.mesh.Anchor.HistoryCompleteness, "shallow") {
		discrepancies = append(discrepancies, ReasoningDiscrepancy{
			Kind:   "shallow_git_history",
			Scope:  "temporal_anchor",
			Detail: "Repository clone is shallow; temporal bounds reflect earliest available commit.",
		})
	}
	if len(discrepancies) == 0 {
		discrepancies = append(discrepancies, ReasoningDiscrepancy{
			Kind:   "static_analysis_boundary",
			Scope:  "runtime_dispatch",
			Detail: "Static reasoning observes committed tree topology and revision-bound governance only; dynamic runtime dispatch is outside static scope.",
		})
	}

	proofGaps := fr.ObservedUnproven + fr.ProvenStale
	scopePreview := make([]string, 0, 5)
	for i, cid := range out.ids {
		if i >= 5 {
			break
		}
		scopePreview = append(scopePreview, env.shortLabel(cid))
	}
	scopeSuffix := ""
	if len(out.ids) > 5 {
		scopeSuffix = fmt.Sprintf(" (+%d more)", len(out.ids)-5)
	}
	intentTitle := fmt.Sprintf("Review & Govern %d Modules from Spatial Query (%s)", len(out.ids), shortDigest8(digest))
	intentSummary := fmt.Sprintf(
		"Scoped Governed Intent [expr_digest=%s, rev=%s, stratum=%s]: Address %d matched modules [%s%s] (%d proof gaps: %d observed_unproven, %d proven_stale; induced beta_1=%d, SCCs=%d, SDP=%d). Query: %s",
		shortDigest8(digest), shortDigest8(env.mesh.Revision.SHA), stratum,
		len(out.ids), strings.Join(scopePreview, ", "), scopeSuffix,
		proofGaps, fr.ObservedUnproven, fr.ProvenStale, im.Beta1, im.SCCsCount, im.SDPViolationsCount,
		env.formatExprEnglish(norm),
	)

	return ReasoningAmnionInterpretation{
		PlainEnglishQuestion:   question,
		SupportedSummary:       summary,
		MeasuredFacts:          facts,
		DiscrepanciesAndLimits: discrepancies,
		SuggestedGovernedIntent: ReasoningSuggestedIntent{
			Title:               intentTitle,
			ScopeIDs:            out.ids,
			ExprDigest:          digest,
			Rev:                 env.mesh.Revision.SHA,
			ProofGapsCount:      proofGaps,
			SummaryText:         intentSummary,
			AdjudicatorBoundary: "Human Intent -> Agent Execution -> Decapod Adjudication (Darkmatter is strictly read-only)",
		},
		InterpretationBoundary: "deterministic_read_only_spatial_reasoning",
	}
}

func formatFourRealityLabel(st string) string {
	switch st {
	case "verified_current":
		return "Verified Current"
	case "observed_unproven":
		return "Observed Unproven"
	case "proven_stale":
		return "Proven Stale"
	case "intended_unobserved":
		return "Intended Unobserved"
	case "potential_untouched":
		return "Potential Untouched"
	case "unobserved_knowledge_boundary":
		return "Knowledge Boundary"
	default:
		return st
	}
}

func limitIDs(in []string, max int) []string {
	if len(in) <= max {
		out := make([]string, len(in))
		copy(out, in)
		return out
	}
	out := make([]string, max)
	copy(out, in[:max])
	return out
}

func shortDigest8(s string) string {
	if len(s) > 8 {
		return s[:8]
	}
	return s
}
