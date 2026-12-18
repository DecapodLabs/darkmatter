package manifold

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"regexp"
	"sort"
	"strings"
	"time"
)

const (
	ReasoningProgramSchemaVersion     = "darkmatter.reasoning_program.v1"
	ReasoningProgramReevalSchema      = "darkmatter.reasoning_program_reeval.v1"
	ProgramMaxStages                  = 8
	ProgramMaxASTNodes                = 32
	ProgramMaxStageASTDepth           = 8
	ProgramStageTypeEntitySet         = "EntitySet"
	ProgramStageTypeGovernanceSet     = "GovernanceSet"
	ProgramStageTypePartitionMap      = "PartitionMap"
	ProgramStageTypeComparisonDiff    = "ComparisonDiff"
	ProgramStageTypeCounterfactual    = "CounterfactualDelta"
	ProgramStageTypeDesignSpace       = "design_space_result"
	ProgramAuthorityBoundary          = "Darkmatter analytical programs are strictly read-only observation workflows; saved programs never execute hypotheticals and never constitute Decapod governance approval."
)

var (
	validStageIDPattern       = regexp.MustCompile(`^[a-z][a-z0-9_]{0,31}$`)
	ErrInvalidProgram         = errors.New("invalid reasoning program")
	ErrProgramCycle           = errors.New("reasoning program contains a stage dependency cycle")
	ErrProgramTypeMismatch    = errors.New("reasoning program static type error")
	ErrProgramStratumMismatch = errors.New("reasoning program stratum mismatch")
)

var validNarrowFields = map[string]bool{
	"affected_modules":    true,
	"freed_from_scc":      true,
	"cascade_sdp_modules": true,
}

var validSurgicalModes = map[string]bool{
	"articulation_points": true,
	"bridges":             true,
	"mfas":                true,
	"scc_core":            true,
}

type ProgramExpr struct {
	Op            string        `json:"op"`
	StageID       string        `json:"stage_id,omitempty"`
	Field         string        `json:"field,omitempty"`
	SurgicalKind  string        `json:"surgical_kind,omitempty"`
	IDs           []string      `json:"ids,omitempty"`
	RegionID      string        `json:"region_id,omitempty"`
	Layer         string        `json:"layer,omitempty"`
	PathPrefix    string        `json:"path_prefix,omitempty"`
	SeedIDs       []string      `json:"seed_ids,omitempty"`
	Direction     string        `json:"direction,omitempty"`
	Hops          int           `json:"hops,omitempty"`
	Stratum       string        `json:"stratum,omitempty"`
	GovernanceRef string        `json:"governance_ref,omitempty"`
	State         string        `json:"state,omitempty"`
	CompareRev    string        `json:"compare_rev,omitempty"`
	ChangeKinds   []string      `json:"change_kinds,omitempty"`
	Metric        string        `json:"metric,omitempty"`
	Cmp           string        `json:"cmp,omitempty"`
	Value         *float64      `json:"value,omitempty"`
	Target        string        `json:"target,omitempty"`
	Axis          string        `json:"axis,omitempty"`
	Children      []ProgramExpr `json:"children,omitempty"`
	Left          *ProgramExpr  `json:"left,omitempty"`
	Right         *ProgramExpr  `json:"right,omitempty"`
	Child         *ProgramExpr  `json:"child,omitempty"`
}

type ProgramNarrowSpec struct {
	StageID string `json:"stage_id"`
	Field   string `json:"field"`
}

type ProgramSurgicalSpec struct {
	Mode string `json:"mode"`
	MaxK int    `json:"max_k,omitempty"`
}

type ProgramDesignSpaceEvalSpec struct {
	StageID            string   `json:"stage_id,omitempty"`
	InputStageID       string   `json:"input_stage_id,omitempty"`
	SelectedObjectives []string `json:"selected_objectives,omitempty"`
	Objectives         []string `json:"objectives,omitempty"`
	MaxCandidates      int      `json:"max_candidates,omitempty"`
}

type ProgramStage struct {
	ID              string                      `json:"id"`
	Label           string                      `json:"label,omitempty"`
	Kind            string                      `json:"kind,omitempty"`
	Stratum         string                      `json:"stratum,omitempty"`
	Expr            *ProgramExpr                `json:"expr,omitempty"`
	Perturbation    *CounterfactualPerturbation `json:"perturbation,omitempty"`
	Narrow          *ProgramNarrowSpec          `json:"narrow,omitempty"`
	Surgical        *ProgramSurgicalSpec        `json:"surgical,omitempty"`
	DesignSpaceEval *ProgramDesignSpaceEvalSpec `json:"design_space_eval,omitempty"`
}

type ReasoningProgram struct {
	SchemaVersion string         `json:"schema_version,omitempty"`
	Title         string         `json:"title,omitempty"`
	Stratum       string         `json:"stratum,omitempty"`
	Stages        []ProgramStage `json:"stages"`
}

type StageValueType struct {
	Kind                string `json:"kind"`
	Stratum             string `json:"stratum,omitempty"`
	HypotheticalDerived bool   `json:"hypothetical_derived"`
}

func (t StageValueType) String() string {
	if t.Kind == ProgramStageTypeEntitySet && t.Stratum != "" {
		if t.HypotheticalDerived {
			return fmt.Sprintf("EntitySet<%s>[hypothetical_derived]", t.Stratum)
		}
		return fmt.Sprintf("EntitySet<%s>", t.Stratum)
	}
	if t.Kind == ProgramStageTypeDesignSpace && t.Stratum != "" {
		return fmt.Sprintf("design_space_result<%s>[hypothetical_derived]", t.Stratum)
	}
	if t.HypotheticalDerived && t.Kind != ProgramStageTypeCounterfactual {
		return t.Kind + "[hypothetical_derived]"
	}
	return t.Kind
}

type ProgramStageResult struct {
	ID                   string                        `json:"id"`
	Label                string                        `json:"label,omitempty"`
	Kind                 string                        `json:"kind"`
	DependsOn            []string                      `json:"depends_on"`
	ValueType            StageValueType                `json:"value_type"`
	TypeNotation         string                        `json:"type_notation"`
	HypotheticalDerived  bool                          `json:"hypothetical_derived"`
	EpistemicTag         string                        `json:"epistemic_tag"`
	StageResultDigest    string                        `json:"stage_result_digest"`
	ResultIDs            []string                      `json:"result_ids"`
	ResultCount          int                           `json:"result_count"`
	InducedEdges         []ReasoningInducedEdge        `json:"induced_edges,omitempty"`
	InducedMetrics       *ReasoningInducedMetrics      `json:"induced_metrics,omitempty"`
	Venn                 *ReasoningVenn                `json:"venn,omitempty"`
	Projection           *ReasoningProjection          `json:"projection,omitempty"`
	Partitions           []ReasoningPartition          `json:"partitions,omitempty"`
	DecomposeAxis        string                        `json:"decompose_axis,omitempty"`
	Counterfactual       *CounterfactualResult         `json:"counterfactual,omitempty"`
	Surgical             *SurgicalTopologyResult       `json:"surgical,omitempty"`
	DesignSpace          *DesignSpaceResult            `json:"design_space,omitempty"`
	FourRealityBreakdown ReasoningFourRealityBreakdown `json:"four_reality_breakdown"`
}

type ProgramResult struct {
	SchemaVersion      string               `json:"schema_version"`
	ReadOnly           bool                 `json:"read_only"`
	MutatesRepository  bool                 `json:"mutates_repository"`
	AuthorityBoundary  string               `json:"authority_boundary"`
	Repository         string               `json:"repository"`
	RepoScope          string               `json:"repo_scope"`
	Rev                string               `json:"rev"`
	TreeSHA            string               `json:"tree_sha"`
	CompareRev         string               `json:"compare_rev,omitempty"`
	Stratum            string               `json:"stratum"`
	Title              string               `json:"title,omitempty"`
	ProgramDigest      string               `json:"program_digest"`
	StageCount         int                  `json:"stage_count"`
	TotalASTNodes      int                  `json:"total_ast_nodes"`
	ExecutionOrder     []string             `json:"execution_order"`
	HasCounterfactual  bool                 `json:"has_counterfactual"`
	Stages             []ProgramStageResult `json:"stages"`
	FinalStageID       string               `json:"final_stage_id"`
	AmnionBrief        ProgramAmnionBrief   `json:"amnion_brief"`
	ComputeMs          float64              `json:"compute_ms"`
}

type StageDriftDiff struct {
	StageID                string   `json:"stage_id"`
	BaselineDigest         string   `json:"baseline_digest"`
	CurrentDigest          string   `json:"current_digest"`
	Changed                bool     `json:"changed"`
	AddedIDs               []string `json:"added_ids"`
	RemovedIDs             []string `json:"removed_ids"`
	RetainedIDs            []string `json:"retained_ids"`
	JaccardRetention       *float64 `json:"jaccard_retention"`
	DeliberateReevaluation bool     `json:"deliberate_reevaluation"`
}

type ProgramReevaluationResult struct {
	SchemaVersion          string           `json:"schema_version"`
	Mode                   string           `json:"mode"`
	DeliberateReevaluation bool             `json:"deliberate_reevaluation"`
	BaselineRev            string           `json:"baseline_rev"`
	BaselineTreeSHA        string           `json:"baseline_tree_sha"`
	TargetRev              string           `json:"target_rev"`
	TargetTreeSHA          string           `json:"target_tree_sha"`
	BaselineProgramDigest  string           `json:"baseline_program_digest"`
	TargetProgramDigest    string           `json:"target_program_digest"`
	AnyStageDrifted        bool             `json:"any_stage_drifted"`
	StageDiffs             []StageDriftDiff `json:"stage_diffs"`
	Result                 ProgramResult    `json:"result"`
}

type CodebaseProgramOptions struct {
	RepoRoot      string
	Rev           string
	CompareRev    string
	PinnedHeadSHA string
	Program       ReasoningProgram
}

func programExprChildren(e ProgramExpr) []ProgramExpr {
	if len(e.Children) > 0 {
		return e.Children
	}
	if e.Left != nil && e.Right != nil {
		return []ProgramExpr{*e.Left, *e.Right}
	}
	if e.Child != nil {
		return []ProgramExpr{*e.Child}
	}
	if e.Left != nil {
		return []ProgramExpr{*e.Left}
	}
	return nil
}

func NormalizeProgramExpr(e ProgramExpr) ProgramExpr {
	op := strings.ToLower(strings.TrimSpace(e.Op))
	if op == "filter_metric" {
		op = "metric_filter"
	}
	out := ProgramExpr{
		Op:            op,
		StageID:       strings.TrimSpace(e.StageID),
		Field:         strings.ToLower(strings.TrimSpace(e.Field)),
		SurgicalKind:  strings.ToLower(strings.TrimSpace(e.SurgicalKind)),
		RegionID:      strings.TrimSpace(e.RegionID),
		Layer:         strings.TrimSpace(e.Layer),
		PathPrefix:    strings.TrimSpace(e.PathPrefix),
		Direction:     strings.ToLower(strings.TrimSpace(e.Direction)),
		Hops:          e.Hops,
		Stratum:       strings.ToLower(strings.TrimSpace(e.Stratum)),
		GovernanceRef: strings.TrimSpace(e.GovernanceRef),
		State:         strings.ToLower(strings.TrimSpace(e.State)),
		CompareRev:    strings.TrimSpace(e.CompareRev),
		Metric:        strings.ToLower(strings.TrimSpace(e.Metric)),
		Cmp:           strings.TrimSpace(e.Cmp),
		Target:        strings.ToLower(strings.TrimSpace(e.Target)),
		Axis:          strings.ToLower(strings.TrimSpace(e.Axis)),
	}
	if e.Value != nil {
		v := *e.Value
		if !math.IsNaN(v) && !math.IsInf(v, 0) {
			v = round6(v)
		}
		out.Value = &v
	}
	if len(e.IDs) > 0 {
		out.IDs = dedupSortedTrim(e.IDs)
	}
	if len(e.SeedIDs) > 0 {
		out.SeedIDs = dedupSortedTrim(e.SeedIDs)
	}
	if len(e.ChangeKinds) > 0 {
		out.ChangeKinds = dedupSortedLower(e.ChangeKinds)
	}
	kids := programExprChildren(e)
	if len(kids) > 0 {
		out.Children = make([]ProgramExpr, len(kids))
		for i, k := range kids {
			out.Children[i] = NormalizeProgramExpr(k)
		}
	}
	return out
}

type ProgramPlan struct {
	Normalized     ReasoningProgram
	ExecutionOrder []string
	DepsByStage    map[string][]string
	TypesByStage   map[string]StageValueType
	TotalASTNodes  int
}

func ValidateAndTypeCheckProgram(raw ReasoningProgram) (ProgramPlan, error) {
	defaultStratum := strings.ToLower(strings.TrimSpace(raw.Stratum))
	if defaultStratum == "" {
		defaultStratum = "code_graph"
	}
	if defaultStratum != "code_graph" && defaultStratum != "full_graph" {
		return ProgramPlan{}, fmt.Errorf("%w: invalid program stratum %q", ErrInvalidProgram, raw.Stratum)
	}

	if len(raw.Stages) < 1 || len(raw.Stages) > ProgramMaxStages {
		return ProgramPlan{}, fmt.Errorf("%w: stage count %d out of bounds [1..%d]", ErrInvalidProgram, len(raw.Stages), ProgramMaxStages)
	}

	norm := ReasoningProgram{
		SchemaVersion: ReasoningProgramSchemaVersion,
		Title:         strings.TrimSpace(raw.Title),
		Stratum:       defaultStratum,
		Stages:        make([]ProgramStage, len(raw.Stages)),
	}

	stageByID := make(map[string]ProgramStage, len(raw.Stages))
	stageIdx := make(map[string]int, len(raw.Stages))
	depsByStage := make(map[string][]string, len(raw.Stages))
	totalASTNodes := 0

	for i, st := range raw.Stages {
		id := strings.TrimSpace(st.ID)
		if !validStageIDPattern.MatchString(id) {
			return ProgramPlan{}, fmt.Errorf("%w: invalid stage id %q (must match ^[a-z][a-z0-9_]{0,31}$)", ErrInvalidProgram, st.ID)
		}
		if _, dup := stageByID[id]; dup {
			return ProgramPlan{}, fmt.Errorf("%w: duplicate stage id %q", ErrInvalidProgram, id)
		}

		kind := strings.ToLower(strings.TrimSpace(st.Kind))
		if kind == "" {
			switch {
			case st.Perturbation != nil:
				kind = "counterfactual"
			case st.Narrow != nil:
				kind = "narrow"
			case st.Surgical != nil:
				kind = "surgical"
			case st.DesignSpaceEval != nil:
				kind = "design_space_eval"
			default:
				kind = "expr"
			}
		}

		stStratum := strings.ToLower(strings.TrimSpace(st.Stratum))
		if stStratum == "" {
			stStratum = defaultStratum
		}
		if stStratum != "code_graph" && stStratum != "full_graph" {
			return ProgramPlan{}, fmt.Errorf("%w: stage %q has invalid stratum %q", ErrInvalidProgram, id, st.Stratum)
		}

		nst := ProgramStage{
			ID:      id,
			Label:   strings.TrimSpace(st.Label),
			Kind:    kind,
			Stratum: stStratum,
		}

		depSet := make(map[string]bool)

		switch kind {
		case "expr":
			if st.Expr == nil {
				return ProgramPlan{}, fmt.Errorf("%w: stage %q of kind expr requires expr", ErrInvalidProgram, id)
			}

			if err := validateProgramExprRawFinite(*st.Expr); err != nil {
				return ProgramPlan{}, fmt.Errorf("%w: stage %q: %v", ErrInvalidProgram, id, err)
			}
			ne := NormalizeProgramExpr(*st.Expr)
			nodes, err := validateProgramExprShape(ne, 1, depSet)
			if err != nil {
				return ProgramPlan{}, fmt.Errorf("%w: stage %q: %v", ErrInvalidProgram, id, err)
			}
			totalASTNodes += nodes
			nst.Expr = &ne

		case "counterfactual":
			if st.Perturbation == nil {
				return ProgramPlan{}, fmt.Errorf("%w: stage %q of kind counterfactual requires perturbation", ErrInvalidProgram, id)
			}
			p := *st.Perturbation
			if strings.TrimSpace(p.Stratum) == "" {
				p.Stratum = stStratum
			}
			np, err := NormalizePerturbation(p)
			if err != nil {
				return ProgramPlan{}, fmt.Errorf("%w: stage %q: %v", ErrInvalidProgram, id, err)
			}
			nst.Stratum = np.Stratum
			nst.Perturbation = &np
			totalASTNodes++

		case "narrow":
			if st.Narrow == nil {
				return ProgramPlan{}, fmt.Errorf("%w: stage %q of kind narrow requires narrow spec", ErrInvalidProgram, id)
			}
			refID := strings.TrimSpace(st.Narrow.StageID)
			field := strings.ToLower(strings.TrimSpace(st.Narrow.Field))
			if !validStageIDPattern.MatchString(refID) {
				return ProgramPlan{}, fmt.Errorf("%w: stage %q narrow references invalid stage_id %q", ErrInvalidProgram, id, st.Narrow.StageID)
			}
			if !validNarrowFields[field] {
				return ProgramPlan{}, fmt.Errorf("%w: stage %q invalid narrow field %q (allowed: affected_modules, freed_from_scc, cascade_sdp_modules)", ErrInvalidProgram, id, st.Narrow.Field)
			}
			depSet[refID] = true
			nst.Narrow = &ProgramNarrowSpec{StageID: refID, Field: field}
			totalASTNodes++

		case "surgical":
			if st.Surgical == nil {
				return ProgramPlan{}, fmt.Errorf("%w: stage %q of kind surgical requires surgical spec", ErrInvalidProgram, id)
			}
			mode := strings.ToLower(strings.TrimSpace(st.Surgical.Mode))
			if !validSurgicalModes[mode] {
				return ProgramPlan{}, fmt.Errorf("%w: stage %q invalid surgical mode %q", ErrInvalidProgram, id, st.Surgical.Mode)
			}
			maxK := st.Surgical.MaxK
			if maxK <= 0 {
				maxK = SurgicalMFASDefaultMaxK
			}
			if maxK > SurgicalMFASMaxAllowedK {
				maxK = SurgicalMFASMaxAllowedK
			}
			nst.Surgical = &ProgramSurgicalSpec{Mode: mode, MaxK: maxK}
			totalASTNodes++

		case "design_space_eval":
			if st.DesignSpaceEval == nil {
				return ProgramPlan{}, fmt.Errorf("%w: stage %q of kind design_space_eval requires design_space_eval spec", ErrInvalidProgram, id)
			}
			refID := strings.TrimSpace(st.DesignSpaceEval.StageID)
			if refID == "" {
				refID = strings.TrimSpace(st.DesignSpaceEval.InputStageID)
			}
			if !validStageIDPattern.MatchString(refID) {
				return ProgramPlan{}, fmt.Errorf("%w: stage %q design_space_eval references invalid stage_id %q", ErrInvalidProgram, id, refID)
			}
			var rawObjs []string
			switch {
			case st.DesignSpaceEval.SelectedObjectives != nil && st.DesignSpaceEval.Objectives != nil:
				rawObjs = st.DesignSpaceEval.SelectedObjectives
			case st.DesignSpaceEval.SelectedObjectives != nil:
				rawObjs = st.DesignSpaceEval.SelectedObjectives
			case st.DesignSpaceEval.Objectives != nil:
				rawObjs = st.DesignSpaceEval.Objectives
			}
			selObjs, _, oErr := ValidateSelectedObjectives(rawObjs)
			if oErr != nil {
				return ProgramPlan{}, fmt.Errorf("%w: stage %q: %v", ErrInvalidProgram, id, oErr)
			}
			maxCands := st.DesignSpaceEval.MaxCandidates
			if maxCands == 0 {
				maxCands = TemporalDefaultMaxCandidates
			}
			if maxCands < 0 || maxCands > MaxDesignSpaceCandidates {
				return ProgramPlan{}, fmt.Errorf("%w: stage %q max_candidates %d out of bounds [1..%d]", ErrInvalidProgram, id, st.DesignSpaceEval.MaxCandidates, MaxDesignSpaceCandidates)
			}
			depSet[refID] = true
			nst.DesignSpaceEval = &ProgramDesignSpaceEvalSpec{
				StageID:            refID,
				SelectedObjectives: selObjs,
				MaxCandidates:      maxCands,
			}
			totalASTNodes++

		default:
			return ProgramPlan{}, fmt.Errorf("%w: stage %q has unsupported kind %q", ErrInvalidProgram, id, st.Kind)
		}

		if totalASTNodes > ProgramMaxASTNodes {
			return ProgramPlan{}, fmt.Errorf("%w: total AST nodes %d exceeds budget %d", ErrInvalidProgram, totalASTNodes, ProgramMaxASTNodes)
		}

		deps := sortedBoolKeys(depSet)
		depsByStage[id] = deps
		norm.Stages[i] = nst
		stageByID[id] = nst
		stageIdx[id] = i
	}

	inDeg := make(map[string]int, len(norm.Stages))
	dependents := make(map[string][]string, len(norm.Stages))
	for _, st := range norm.Stages {
		inDeg[st.ID] = 0
	}
	for _, st := range norm.Stages {
		for _, dep := range depsByStage[st.ID] {
			if _, ok := stageByID[dep]; !ok {
				return ProgramPlan{}, fmt.Errorf("%w: stage %q references undefined stage %q", ErrInvalidProgram, st.ID, dep)
			}
			if dep == st.ID {
				return ProgramPlan{}, fmt.Errorf("%w: stage %q cannot reference itself", ErrProgramCycle, st.ID)
			}
			dependents[dep] = append(dependents[dep], st.ID)
			inDeg[st.ID]++
		}
	}

	ready := make([]string, 0, len(norm.Stages))
	for _, st := range norm.Stages {
		if inDeg[st.ID] == 0 {
			ready = append(ready, st.ID)
		}
	}
	sort.Slice(ready, func(i, j int) bool { return stageIdx[ready[i]] < stageIdx[ready[j]] })

	order := make([]string, 0, len(norm.Stages))
	for len(ready) > 0 {
		cur := ready[0]
		ready = ready[1:]
		order = append(order, cur)
		for _, nxt := range dependents[cur] {
			inDeg[nxt]--
			if inDeg[nxt] == 0 {
				ready = append(ready, nxt)
				sort.Slice(ready, func(i, j int) bool { return stageIdx[ready[i]] < stageIdx[ready[j]] })
			}
		}
	}
	if len(order) != len(norm.Stages) {
		return ProgramPlan{}, fmt.Errorf("%w: cyclic stage dependencies detected", ErrProgramCycle)
	}

	typesByStage := make(map[string]StageValueType, len(norm.Stages))
	for _, id := range order {
		st := stageByID[id]
		vt, err := typeCheckStage(st, typesByStage)
		if err != nil {
			return ProgramPlan{}, err
		}
		typesByStage[id] = vt
	}

	return ProgramPlan{
		Normalized:     norm,
		ExecutionOrder: order,
		DepsByStage:    depsByStage,
		TypesByStage:   typesByStage,
		TotalASTNodes:  totalASTNodes,
	}, nil
}

func validateProgramExprRawFinite(e ProgramExpr) error {
	if e.Value != nil && (math.IsNaN(*e.Value) || math.IsInf(*e.Value, 0)) {
		return errors.New("metric_filter value must be finite")
	}
	for _, c := range programExprChildren(e) {
		if err := validateProgramExprRawFinite(c); err != nil {
			return err
		}
	}
	return nil
}

func validateProgramExprShape(n ProgramExpr, depth int, deps map[string]bool) (int, error) {
	if depth > ProgramMaxStageASTDepth {
		return 0, fmt.Errorf("expression exceeds max depth %d", ProgramMaxStageASTDepth)
	}
	count := 1
	switch n.Op {
	case "stage_ref":
		if len(n.Children) > 0 {
			return 0, errors.New("stage_ref must not have children")
		}
		if !validStageIDPattern.MatchString(n.StageID) {
			return 0, fmt.Errorf("invalid stage_ref stage_id %q", n.StageID)
		}
		deps[n.StageID] = true
		return count, nil

	case "narrow":
		if len(n.Children) > 0 {
			return 0, errors.New("narrow expr must not have children")
		}
		if !validStageIDPattern.MatchString(n.StageID) {
			return 0, fmt.Errorf("invalid narrow stage_id %q", n.StageID)
		}
		if !validNarrowFields[n.Field] {
			return 0, fmt.Errorf("invalid narrow field %q", n.Field)
		}
		deps[n.StageID] = true
		return count, nil

	case "surgical_filter":
		if len(n.Children) > 0 {
			return 0, errors.New("surgical_filter must not have children")
		}
		switch n.SurgicalKind {
		case "articulation_points", "bridge_endpoints", "mfas_cut_endpoints", "scc_core":
		default:
			return 0, fmt.Errorf("invalid surgical_filter kind %q", n.SurgicalKind)
		}
		if n.Stratum != "" && n.Stratum != "code_graph" && n.Stratum != "full_graph" {
			return 0, fmt.Errorf("invalid surgical_filter stratum %q", n.Stratum)
		}
		return count, nil

	case "scc_core":
		if len(n.Children) > 0 {
			return 0, errors.New("scc_core must not have children")
		}
		if n.Stratum != "" && n.Stratum != "code_graph" && n.Stratum != "full_graph" {
			return 0, fmt.Errorf("invalid scc_core stratum %q", n.Stratum)
		}
		return count, nil

	case "entity":
		if len(n.Children) > 0 {
			return 0, errors.New("entity must not have children")
		}
		return count, nil

	case "region":
		if len(n.Children) > 0 {
			return 0, errors.New("region must not have children")
		}
		if n.RegionID == "" && n.Layer == "" && n.PathPrefix == "" {
			return 0, errors.New("region requires region_id, layer, or path_prefix")
		}
		return count, nil

	case "neighborhood":
		if len(n.Children) > 0 {
			return 0, errors.New("neighborhood must not have children")
		}
		if len(n.SeedIDs) == 0 {
			return 0, errors.New("neighborhood requires seed_ids")
		}
		dir := n.Direction
		if dir == "" {
			dir = "both"
		}
		if dir != "upstream" && dir != "downstream" && dir != "both" {
			return 0, fmt.Errorf("invalid neighborhood direction %q", n.Direction)
		}
		hops := n.Hops
		if hops == 0 {
			hops = 1
		}
		if hops < 1 || hops > ReasoningMaxHops {
			return 0, fmt.Errorf("neighborhood hops %d out of bounds [1..%d]", hops, ReasoningMaxHops)
		}
		if n.Stratum != "" && n.Stratum != "code_graph" && n.Stratum != "full_graph" {
			return 0, fmt.Errorf("invalid neighborhood stratum %q", n.Stratum)
		}
		return count, nil

	case "governed_by":
		if len(n.Children) > 0 {
			return 0, errors.New("governed_by must not have children")
		}
		return count, nil

	case "four_reality":
		if len(n.Children) > 0 {
			return 0, errors.New("four_reality must not have children")
		}
		if !validFourRealityStates[n.State] {
			return 0, fmt.Errorf("invalid four_reality state %q", n.State)
		}
		return count, nil

	case "revision_delta":
		if len(n.Children) > 0 {
			return 0, errors.New("revision_delta must not have children")
		}
		if n.CompareRev != "" && !ValidateRevParam(n.CompareRev) {
			return 0, fmt.Errorf("invalid revision_delta compare_rev %q", n.CompareRev)
		}
		for _, ck := range n.ChangeKinds {
			if !validChangeKinds[ck] {
				return 0, fmt.Errorf("invalid revision_delta change_kind %q", ck)
			}
		}
		return count, nil

	case "metric_filter":
		if len(n.Children) > 0 {
			return 0, errors.New("metric_filter must not have children")
		}
		if !validReasoningMetrics[n.Metric] {
			return 0, fmt.Errorf("invalid metric_filter metric %q", n.Metric)
		}
		cmp := n.Cmp
		if cmp == "" && (n.Metric == "in_scc" || n.Metric == "sdp_violating") {
			cmp = "=="
		}
		if !isMetricComparator(cmp) {
			return 0, fmt.Errorf("invalid metric_filter comparator %q", n.Cmp)
		}
		if n.Value == nil && n.Metric != "in_scc" && n.Metric != "sdp_violating" {
			return 0, fmt.Errorf("metric_filter %q requires numeric value", n.Metric)
		}
		return count, nil

	case "union", "intersect":
		if len(n.Children) < 2 {
			return 0, fmt.Errorf("%s requires at least 2 children", n.Op)
		}
		for _, c := range n.Children {
			k, err := validateProgramExprShape(c, depth+1, deps)
			if err != nil {
				return 0, err
			}
			count += k
		}
		return count, nil

	case "difference", "compare":
		if len(n.Children) != 2 {
			return 0, fmt.Errorf("%s requires exactly 2 children", n.Op)
		}
		for _, c := range n.Children {
			k, err := validateProgramExprShape(c, depth+1, deps)
			if err != nil {
				return 0, err
			}
			count += k
		}
		return count, nil

	case "project":
		if len(n.Children) != 1 {
			return 0, errors.New("project requires exactly 1 child")
		}
		if !validProjectTargets[n.Target] {
			return 0, fmt.Errorf("invalid project target %q", n.Target)
		}
		k, err := validateProgramExprShape(n.Children[0], depth+1, deps)
		if err != nil {
			return 0, err
		}
		return count + k, nil

	case "decompose":
		if len(n.Children) != 1 {
			return 0, errors.New("decompose requires exactly 1 child")
		}
		if !validDecomposeAxes[n.Axis] {
			return 0, fmt.Errorf("invalid decompose axis %q", n.Axis)
		}
		k, err := validateProgramExprShape(n.Children[0], depth+1, deps)
		if err != nil {
			return 0, err
		}
		return count + k, nil

	default:
		return 0, fmt.Errorf("unsupported program expression op %q", n.Op)
	}
}

func typeCheckStage(st ProgramStage, env map[string]StageValueType) (StageValueType, error) {
	switch st.Kind {
	case "counterfactual":
		return StageValueType{
			Kind:                ProgramStageTypeCounterfactual,
			Stratum:             st.Stratum,
			HypotheticalDerived: true,
		}, nil

	case "surgical":
		return StageValueType{
			Kind:                ProgramStageTypeEntitySet,
			Stratum:             st.Stratum,
			HypotheticalDerived: false,
		}, nil

	case "narrow":
		srcType, ok := env[st.Narrow.StageID]
		if !ok {
			return StageValueType{}, fmt.Errorf("%w: stage %q references unknown stage %q", ErrProgramTypeMismatch, st.ID, st.Narrow.StageID)
		}
		if srcType.Kind != ProgramStageTypeCounterfactual && srcType.Kind != ProgramStageTypeDesignSpace {
			return StageValueType{}, fmt.Errorf("%w: stage %q narrow requires CounterfactualDelta or design_space_result source, got %s", ErrProgramTypeMismatch, st.ID, srcType.String())
		}
		if srcType.Kind == ProgramStageTypeDesignSpace && st.Narrow.Field != "affected_modules" {
			return StageValueType{}, fmt.Errorf("%w: stage %q narrow on design_space_result supports field affected_modules, got %q", ErrProgramTypeMismatch, st.ID, st.Narrow.Field)
		}
		return StageValueType{
			Kind:                ProgramStageTypeEntitySet,
			Stratum:             srcType.Stratum,
			HypotheticalDerived: true,
		}, nil

	case "design_space_eval":
		srcType, ok := env[st.DesignSpaceEval.StageID]
		if !ok {
			return StageValueType{}, fmt.Errorf("%w: stage %q design_space_eval references unknown stage %q", ErrProgramTypeMismatch, st.ID, st.DesignSpaceEval.StageID)
		}
		if srcType.Kind != ProgramStageTypeEntitySet {
			return StageValueType{}, fmt.Errorf("%w: stage %q design_space_eval requires EntitySet upstream stage, got %s", ErrProgramTypeMismatch, st.ID, srcType.String())
		}
		if st.Stratum != "" && srcType.Stratum != "" && st.Stratum != srcType.Stratum {
			return StageValueType{}, fmt.Errorf("%w: stage %q design_space_eval stratum %q mismatches upstream %s", ErrProgramStratumMismatch, st.ID, st.Stratum, srcType.String())
		}
		return StageValueType{
			Kind:                ProgramStageTypeDesignSpace,
			Stratum:             srcType.Stratum,
			HypotheticalDerived: true,
		}, nil

	case "expr":
		return typeCheckExpr(st.ID, *st.Expr, st.Stratum, env)

	default:
		return StageValueType{}, fmt.Errorf("%w: unknown stage kind %q", ErrInvalidProgram, st.Kind)
	}
}

func typeCheckExpr(stageID string, n ProgramExpr, stageStratum string, env map[string]StageValueType) (StageValueType, error) {
	switch n.Op {
	case "stage_ref":
		t, ok := env[n.StageID]
		if !ok {
			return StageValueType{}, fmt.Errorf("%w: stage %q references unknown stage %q", ErrProgramTypeMismatch, stageID, n.StageID)
		}
		return t, nil

	case "narrow":
		srcType, ok := env[n.StageID]
		if !ok {
			return StageValueType{}, fmt.Errorf("%w: stage %q narrow references unknown stage %q", ErrProgramTypeMismatch, stageID, n.StageID)
		}
		if srcType.Kind != ProgramStageTypeCounterfactual && srcType.Kind != ProgramStageTypeDesignSpace {
			return StageValueType{}, fmt.Errorf("%w: stage %q narrow requires CounterfactualDelta or design_space_result, got %s", ErrProgramTypeMismatch, stageID, srcType.String())
		}
		if srcType.Kind == ProgramStageTypeDesignSpace && n.Field != "affected_modules" {
			return StageValueType{}, fmt.Errorf("%w: stage %q narrow on design_space_result supports field affected_modules, got %q", ErrProgramTypeMismatch, stageID, n.Field)
		}
		return StageValueType{
			Kind:                ProgramStageTypeEntitySet,
			Stratum:             srcType.Stratum,
			HypotheticalDerived: true,
		}, nil

	case "neighborhood", "surgical_filter", "scc_core":
		st := n.Stratum
		if st == "" {
			st = stageStratum
		}
		return StageValueType{Kind: ProgramStageTypeEntitySet, Stratum: st}, nil

	case "entity", "region", "governed_by", "four_reality", "revision_delta", "metric_filter":
		st := n.Stratum
		if st == "" {
			st = stageStratum
		}
		return StageValueType{Kind: ProgramStageTypeEntitySet, Stratum: st}, nil

	case "union", "intersect", "difference", "compare":
		var baseStratum string
		hyp := false
		for idx, c := range n.Children {
			ct, err := typeCheckExpr(stageID, c, stageStratum, env)
			if err != nil {
				return StageValueType{}, err
			}
			if ct.Kind != ProgramStageTypeEntitySet {
				return StageValueType{}, fmt.Errorf("%w: stage %q operator %q requires EntitySet operands, child %d has type %s", ErrProgramTypeMismatch, stageID, n.Op, idx, ct.String())
			}
			if baseStratum == "" {
				baseStratum = ct.Stratum
			} else if ct.Stratum != baseStratum {
				return StageValueType{}, fmt.Errorf("%w: stage %q operator %q mixes EntitySet<%s> and EntitySet<%s>", ErrProgramStratumMismatch, stageID, n.Op, baseStratum, ct.Stratum)
			}
			if ct.HypotheticalDerived {
				hyp = true
			}
		}
		if n.Op == "compare" {
			return StageValueType{Kind: ProgramStageTypeComparisonDiff, Stratum: baseStratum, HypotheticalDerived: hyp}, nil
		}
		return StageValueType{Kind: ProgramStageTypeEntitySet, Stratum: baseStratum, HypotheticalDerived: hyp}, nil

	case "project":
		ct, err := typeCheckExpr(stageID, n.Children[0], stageStratum, env)
		if err != nil {
			return StageValueType{}, err
		}
		if ct.Kind != ProgramStageTypeEntitySet && ct.Kind != ProgramStageTypeGovernanceSet {
			return StageValueType{}, fmt.Errorf("%w: stage %q project requires EntitySet or GovernanceSet input, got %s", ErrProgramTypeMismatch, stageID, ct.String())
		}
		if n.Target == "governance" {
			return StageValueType{Kind: ProgramStageTypeGovernanceSet, Stratum: ct.Stratum, HypotheticalDerived: ct.HypotheticalDerived}, nil
		}
		return StageValueType{Kind: ProgramStageTypeEntitySet, Stratum: ct.Stratum, HypotheticalDerived: ct.HypotheticalDerived}, nil

	case "decompose":
		ct, err := typeCheckExpr(stageID, n.Children[0], stageStratum, env)
		if err != nil {
			return StageValueType{}, err
		}
		if ct.Kind != ProgramStageTypeEntitySet {
			return StageValueType{}, fmt.Errorf("%w: stage %q decompose requires EntitySet input, got %s", ErrProgramTypeMismatch, stageID, ct.String())
		}
		return StageValueType{Kind: ProgramStageTypePartitionMap, Stratum: ct.Stratum, HypotheticalDerived: ct.HypotheticalDerived}, nil

	default:
		return StageValueType{}, fmt.Errorf("%w: unknown op %q", ErrInvalidProgram, n.Op)
	}
}

func ComputeProgramDigest(prog ReasoningProgram, repoScope, revSHA, compareRev string) string {
	payload := struct {
		SchemaVersion string           `json:"schema_version"`
		RepoScope     string           `json:"repo_scope"`
		Rev           string           `json:"rev"`
		CompareRev    string           `json:"compare_rev,omitempty"`
		Program       ReasoningProgram `json:"program"`
	}{
		SchemaVersion: ReasoningProgramSchemaVersion,
		RepoScope:     strings.TrimSpace(repoScope),
		Rev:           strings.TrimSpace(revSHA),
		CompareRev:    strings.TrimSpace(compareRev),
		Program:       prog,
	}
	raw, _ := json.Marshal(payload)
	sum := sha256.Sum256(raw)
	return hex.EncodeToString(sum[:])
}

func computeStageResultDigest(res ProgramStageResult, treeSHA string) string {
	ids := append([]string(nil), res.ResultIDs...)
	sort.Strings(ids)
	type cfDigest struct {
		PerturbationDigest string `json:"perturbation_digest"`
		DeltaBeta0         int    `json:"delta_beta_0"`
		DeltaBeta1         int    `json:"delta_beta_1"`
		DeltaSCCCount      int    `json:"delta_scc_count"`
		DeltaSDPNet        int    `json:"delta_sdp_net"`
		DeltaReach         int    `json:"delta_reach"`
	}
	var cfd *cfDigest
	if res.Counterfactual != nil {
		cfd = &cfDigest{
			PerturbationDigest: res.Counterfactual.PerturbationDigest,
			DeltaBeta0:         res.Counterfactual.Delta.DeltaBeta0,
			DeltaBeta1:         res.Counterfactual.Delta.DeltaBeta1,
			DeltaSCCCount:      res.Counterfactual.Delta.DeltaSCCCount,
			DeltaSDPNet:        res.Counterfactual.Delta.DeltaSDPNet,
			DeltaReach:         res.Counterfactual.Delta.DeltaReachabilityPairs,
		}
	}
	type dsCandDigest struct {
		CanonicalID        string `json:"canonical_id"`
		ParetoRank         int    `json:"pareto_rank"`
		PerturbationDigest string `json:"perturbation_digest"`
		Classification     string `json:"classification"`
	}
	type dsDigest struct {
		SelectedObjectives []string       `json:"selected_objectives"`
		CandidateCount     int            `json:"candidate_count"`
		ParetoFrontCount   int            `json:"pareto_front_count"`
		BaselineSCCNodes   int            `json:"baseline_scc_nodes"`
		BaselineSDP        int            `json:"baseline_sdp"`
		Candidates         []dsCandDigest `json:"candidates"`
	}
	var dsd *dsDigest
	if res.DesignSpace != nil {
		cands := make([]dsCandDigest, 0, len(res.DesignSpace.Candidates))
		for _, c := range res.DesignSpace.Candidates {
			cands = append(cands, dsCandDigest{
				CanonicalID:        CanonicalAlternativeID(c.Perturbation),
				ParetoRank:         c.ParetoRank,
				PerturbationDigest: c.PerturbationDigest,
				Classification:     c.Classification,
			})
		}
		sort.Slice(cands, func(i, j int) bool {
			return cands[i].CanonicalID < cands[j].CanonicalID
		})
		dsd = &dsDigest{
			SelectedObjectives: res.DesignSpace.SelectedObjectives,
			CandidateCount:     res.DesignSpace.CandidateCount,
			ParetoFrontCount:   res.DesignSpace.ParetoFrontCount,
			BaselineSCCNodes:   res.DesignSpace.Baseline.SCCNodes,
			BaselineSDP:        res.DesignSpace.Baseline.SDPViolations,
			Candidates:         cands,
		}
	}
	payload := struct {
		TreeSHA             string         `json:"tree_sha"`
		StageID             string         `json:"stage_id"`
		Kind                string         `json:"kind"`
		ValueType           StageValueType `json:"value_type"`
		ResultIDs           []string       `json:"result_ids"`
		InducedEdgesCount   int            `json:"induced_edges_count"`
		PartitionCount      int            `json:"partition_count"`
		CounterfactualCheck *cfDigest      `json:"counterfactual,omitempty"`
		DesignSpaceCheck    *dsDigest      `json:"design_space,omitempty"`
	}{
		TreeSHA:             strings.TrimSpace(treeSHA),
		StageID:             res.ID,
		Kind:                res.Kind,
		ValueType:           res.ValueType,
		ResultIDs:           ids,
		InducedEdgesCount:   len(res.InducedEdges),
		PartitionCount:      len(res.Partitions),
		CounterfactualCheck: cfd,
		DesignSpaceCheck:    dsd,
	}
	raw, _ := json.Marshal(payload)
	sum := sha256.Sum256(raw)
	return hex.EncodeToString(sum[:])
}

func BuildCodebaseProgram(ctx context.Context, opts CodebaseProgramOptions) (ProgramResult, error) {
	plan, err := ValidateAndTypeCheckProgram(opts.Program)
	if err != nil {
		return ProgramResult{}, err
	}

	compareRev := strings.TrimSpace(opts.CompareRev)
	mesh, err := BuildCodebaseMesh(ctx, CodebaseMeshOptions{
		RepoRoot:      opts.RepoRoot,
		Rev:           opts.Rev,
		CompareRev:    compareRev,
		PinnedHeadSHA: opts.PinnedHeadSHA,
	})
	if err != nil {
		return ProgramResult{}, err
	}
	var overlay *CodebaseOverlayResponse
	if ov, oerr := BuildCodebaseGovernanceOverlay(ctx, opts.RepoRoot, mesh.Revision.SHA, opts.PinnedHeadSHA); oerr == nil {
		overlay = &ov
	}
	metrics := ComputeQuantitativeMetrics(mesh, nil, overlay)

	deltaMeshes := make(map[string]CodebaseMeshResponse)
	if compareRev != "" {
		deltaMeshes[""] = mesh
		deltaMeshes[compareRev] = mesh
	}
	for _, st := range plan.Normalized.Stages {
		if st.Expr != nil {
			for _, cr := range collectProgramExprCompareRevs(*st.Expr) {
				if cr == "" {
					continue
				}
				if _, exists := deltaMeshes[cr]; exists {
					continue
				}
				if dm, derr := BuildCodebaseMesh(ctx, CodebaseMeshOptions{
					RepoRoot:      opts.RepoRoot,
					Rev:           mesh.Revision.SHA,
					CompareRev:    cr,
					PinnedHeadSHA: opts.PinnedHeadSHA,
				}); derr == nil {
					deltaMeshes[cr] = dm
				}
			}
		}
	}

	return EvaluateReasoningProgram(mesh, metrics, overlay, plan.Normalized, deltaMeshes)
}

func collectProgramExprCompareRevs(e ProgramExpr) []string {
	var out []string
	if e.Op == "revision_delta" && e.CompareRev != "" {
		out = append(out, e.CompareRev)
	}
	for _, c := range e.Children {
		out = append(out, collectProgramExprCompareRevs(c)...)
	}
	return out
}

func EvaluateReasoningProgram(
	mesh CodebaseMeshResponse,
	metrics QuantitativeMetricsResponse,
	overlay *CodebaseOverlayResponse,
	rawProg ReasoningProgram,
	deltaMeshes map[string]CodebaseMeshResponse,
) (ProgramResult, error) {
	t0 := time.Now()
	plan, err := ValidateAndTypeCheckProgram(rawProg)
	if err != nil {
		return ProgramResult{}, err
	}

	norm := plan.Normalized
	stageByID := make(map[string]ProgramStage, len(norm.Stages))
	for _, st := range norm.Stages {
		stageByID[st.ID] = st
	}

	surgicalCache := make(map[string]SurgicalTopologyResult)
	getSurgical := func(stratum string, maxK int) SurgicalTopologyResult {
		key := fmt.Sprintf("%s:%d", stratum, maxK)
		if res, ok := surgicalCache[key]; ok {
			return res
		}
		res := ComputeSurgicalTopology(mesh.Components, mesh.Edges, stratum, maxK)
		surgicalCache[key] = res
		return res
	}

	envCode := newReasoningEvalEnv(mesh, metrics, overlay, "code_graph", deltaMeshes)
	envFull := newReasoningEvalEnv(mesh, metrics, overlay, "full_graph", deltaMeshes)
	envFor := func(stratum string) *reasoningEvalEnv {
		if stratum == "full_graph" {
			return envFull
		}
		return envCode
	}

	evalStages := make(map[string]ProgramStageResult, len(norm.Stages))
	evalOrderResults := make([]ProgramStageResult, 0, len(norm.Stages))
	hasCounterfactual := false

	for _, id := range plan.ExecutionOrder {
		st := stageByID[id]
		vt := plan.TypesByStage[id]
		evEnv := envFor(st.Stratum)

		epTag := "observed_committed"
		if vt.Kind == ProgramStageTypeCounterfactual || vt.Kind == ProgramStageTypeDesignSpace {
			epTag = CounterfactualEpistemicClass
			hasCounterfactual = true
		} else if vt.HypotheticalDerived {
			epTag = "hypothetical_derived"
			hasCounterfactual = true
		}

		sr := ProgramStageResult{
			ID:                  st.ID,
			Label:               st.Label,
			Kind:                st.Kind,
			DependsOn:           plan.DepsByStage[st.ID],
			ValueType:           vt,
			TypeNotation:        vt.String(),
			HypotheticalDerived: vt.HypotheticalDerived,
			EpistemicTag:        epTag,
			ResultIDs:           []string{},
		}

		switch st.Kind {
		case "counterfactual":
			cfRes, err := EvaluateCounterfactual(mesh, *st.Perturbation)
			if err != nil {
				return ProgramResult{}, fmt.Errorf("stage %q counterfactual failed: %w", st.ID, err)
			}
			sr.Counterfactual = &cfRes

			canonAffected := mapObservedToCanonical(evEnv, cfRes.AffectedModules)
			sr.ResultIDs = canonAffected
			sr.ResultCount = len(canonAffected)
			sr.FourRealityBreakdown = evEnv.computeFourRealityBreakdown(canonAffected)

		case "narrow":
			src := evalStages[st.Narrow.StageID]
			var rawIDs []string
			switch {
			case src.Counterfactual != nil:
				switch st.Narrow.Field {
				case "affected_modules":
					rawIDs = src.Counterfactual.AffectedModules
				case "freed_from_scc":
					rawIDs = src.Counterfactual.FreedFromSCC
				case "cascade_sdp_modules":
					rawIDs = src.Counterfactual.CascadeSDPModules
				}
			case src.DesignSpace != nil:
				modSet := make(map[string]bool)
				for _, c := range src.DesignSpace.Candidates {
					if c.IsParetoOptimal || c.ParetoRank == 1 {
						for _, m := range c.Objectives.GovernedWorkScope.AffectedModuleIDs {
							modSet[m] = true
						}
					}
				}
				rawIDs = sortedBoolKeys(modSet)
			default:
				return ProgramResult{}, fmt.Errorf("%w: stage %q narrow source %q has no counterfactual or design-space result", ErrProgramTypeMismatch, st.ID, st.Narrow.StageID)
			}
			canonIDs := mapObservedToCanonical(evEnv, rawIDs)
			sr.ResultIDs = canonIDs
			sr.ResultCount = len(canonIDs)
			ie, im := evEnv.computeInducedSubgraph(canonIDs, vt.Stratum)
			sr.InducedEdges = ie
			sr.InducedMetrics = &im
			sr.FourRealityBreakdown = evEnv.computeFourRealityBreakdown(canonIDs)

		case "design_space_eval":
			src := evalStages[st.DesignSpaceEval.StageID]
			dsRes, dsErr := EvaluateDesignSpace(mesh, overlay, CodebaseDesignSpaceOptions{
				Stratum:            st.Stratum,
				SelectedObjectives: st.DesignSpaceEval.SelectedObjectives,
				ScopeModuleIDs:     src.ResultIDs,
				MaxCandidates:      st.DesignSpaceEval.MaxCandidates,
			})
			if dsErr != nil {
				return ProgramResult{}, fmt.Errorf("stage %q design_space_eval failed: %w", st.ID, dsErr)
			}
			sr.DesignSpace = &dsRes
			frontierCanonSet := make(map[string]bool, len(dsRes.ParetoFrontierIDs))
			affectedSet := make(map[string]bool)
			for _, c := range dsRes.Candidates {
				if c.IsParetoOptimal || c.ParetoRank == 1 {
					frontierCanonSet[CanonicalAlternativeID(c.Perturbation)] = true
					for _, mid := range c.Objectives.GovernedWorkScope.AffectedModuleIDs {
						affectedSet[mid] = true
					}
				}
			}
			frontierIDs := sortedBoolKeys(frontierCanonSet)
			sr.ResultIDs = frontierIDs
			sr.ResultCount = len(frontierIDs)
			sr.FourRealityBreakdown = evEnv.computeFourRealityBreakdown(mapObservedToCanonical(evEnv, sortedBoolKeys(affectedSet)))

		case "surgical":
			surg := getSurgical(st.Stratum, st.Surgical.MaxK)
			sr.Surgical = &surg
			rawSet := make(map[string]bool)
			switch st.Surgical.Mode {
			case "articulation_points":
				for _, ap := range surg.ArticulationResult.ArticulationPoints {
					rawSet[ap.ModuleID] = true
				}
			case "bridges":
				for _, br := range surg.ArticulationResult.Bridges {
					rawSet[br.From] = true
					rawSet[br.To] = true
				}
			case "mfas":
				for _, scc := range surg.MFASResult.SCCs {
					for _, ce := range scc.CutEdges {
						rawSet[ce.From] = true
						rawSet[ce.To] = true
					}
				}
			case "scc_core":
				for _, scc := range surg.MFASResult.SCCs {
					for _, m := range scc.Members {
						rawSet[m] = true
					}
				}
			}
			canonIDs := mapObservedToCanonical(evEnv, sortedBoolKeys(rawSet))
			sr.ResultIDs = canonIDs
			sr.ResultCount = len(canonIDs)
			ie, im := evEnv.computeInducedSubgraph(canonIDs, st.Stratum)
			sr.InducedEdges = ie
			sr.InducedMetrics = &im
			sr.FourRealityBreakdown = evEnv.computeFourRealityBreakdown(canonIDs)

		case "expr":
			out := evalProgramExprNode(*st.Expr, st.Stratum, evEnv, evalStages, getSurgical)
			sr.ResultIDs = out.ids
			sr.ResultCount = len(out.ids)
			sr.Venn = out.venn
			sr.Projection = out.projection
			sr.Partitions = out.partitions
			sr.DecomposeAxis = out.decomposeAxis
			ie, im := evEnv.computeInducedSubgraph(out.ids, vt.Stratum)
			sr.InducedEdges = ie
			sr.InducedMetrics = &im
			sr.FourRealityBreakdown = evEnv.computeFourRealityBreakdown(out.ids)
		}

		sr.StageResultDigest = computeStageResultDigest(sr, mesh.Revision.TreeSHA)
		evalStages[st.ID] = sr
		evalOrderResults = append(evalOrderResults, sr)
	}

	compareRev := ""
	if mesh.CompareRevision != nil {
		compareRev = mesh.CompareRevision.SHA
	}
	progDigest := ComputeProgramDigest(norm, mesh.RepoScope, mesh.Revision.SHA, compareRev)
	finalStageID := plan.ExecutionOrder[len(plan.ExecutionOrder)-1]

	res := ProgramResult{
		SchemaVersion:     ReasoningProgramSchemaVersion,
		ReadOnly:          true,
		MutatesRepository: false,
		AuthorityBoundary: ProgramAuthorityBoundary,
		Repository:        mesh.Repository,
		RepoScope:         mesh.RepoScope,
		Rev:               mesh.Revision.SHA,
		TreeSHA:           mesh.Revision.TreeSHA,
		CompareRev:        compareRev,
		Stratum:           norm.Stratum,
		Title:             norm.Title,
		ProgramDigest:     progDigest,
		StageCount:        len(evalOrderResults),
		TotalASTNodes:     plan.TotalASTNodes,
		ExecutionOrder:    plan.ExecutionOrder,
		HasCounterfactual: hasCounterfactual,
		Stages:            evalOrderResults,
		FinalStageID:      finalStageID,
	}

	defaultSurg := getSurgical(norm.Stratum, SurgicalMFASDefaultMaxK)
	res.AmnionBrief = BuildProgramAmnionBrief(res, mesh.Coverage, metrics, defaultSurg)
	res.ComputeMs = math.Round(float64(time.Since(t0).Microseconds())/10.0) / 100.0
	return res, nil
}

func mapObservedToCanonical(evEnv *reasoningEvalEnv, rawIDs []string) []string {
	set := make(map[string]struct{}, len(rawIDs))
	for _, raw := range rawIDs {
		if cid := evEnv.resolveCanonical(raw); cid != "" {
			if _, present := evEnv.compByCanonical[cid]; present {
				set[cid] = struct{}{}
				continue
			}
		}
		if strings.TrimSpace(raw) != "" {
			set[strings.TrimSpace(raw)] = struct{}{}
		}
	}
	return sortedSetKeys(set)
}

func evalProgramExprNode(
	n ProgramExpr,
	stageStratum string,
	evEnv *reasoningEvalEnv,
	evalStages map[string]ProgramStageResult,
	getSurgical func(stratum string, maxK int) SurgicalTopologyResult,
) evalNodeOutput {
	switch n.Op {
	case "stage_ref":
		src := evalStages[n.StageID]
		return evalNodeOutput{
			ids:           append([]string(nil), src.ResultIDs...),
			venn:          src.Venn,
			projection:    src.Projection,
			partitions:    src.Partitions,
			decomposeAxis: src.DecomposeAxis,
		}

	case "narrow":
		src := evalStages[n.StageID]
		var rawIDs []string
		switch {
		case src.Counterfactual != nil:
			switch n.Field {
			case "affected_modules":
				rawIDs = src.Counterfactual.AffectedModules
			case "freed_from_scc":
				rawIDs = src.Counterfactual.FreedFromSCC
			case "cascade_sdp_modules":
				rawIDs = src.Counterfactual.CascadeSDPModules
			}
		case src.DesignSpace != nil:
			modSet := make(map[string]bool)
			for _, c := range src.DesignSpace.Candidates {
				if c.IsParetoOptimal || c.ParetoRank == 1 {
					for _, m := range c.Objectives.GovernedWorkScope.AffectedModuleIDs {
						modSet[m] = true
					}
				}
			}
			rawIDs = sortedBoolKeys(modSet)
		default:
			return evalNodeOutput{ids: []string{}}
		}
		return evalNodeOutput{ids: mapObservedToCanonical(evEnv, rawIDs)}

	case "scc_core":
		st := n.Stratum
		if st == "" {
			st = stageStratum
		}
		surg := getSurgical(st, SurgicalMFASDefaultMaxK)
		rawSet := make(map[string]bool)
		for _, scc := range surg.MFASResult.SCCs {
			for _, m := range scc.Members {
				rawSet[m] = true
			}
		}
		return evalNodeOutput{ids: mapObservedToCanonical(evEnv, sortedBoolKeys(rawSet))}

	case "surgical_filter":
		st := n.Stratum
		if st == "" {
			st = stageStratum
		}
		surg := getSurgical(st, SurgicalMFASDefaultMaxK)
		rawSet := make(map[string]bool)
		switch n.SurgicalKind {
		case "articulation_points":
			for _, ap := range surg.ArticulationResult.ArticulationPoints {
				rawSet[ap.ModuleID] = true
			}
		case "bridge_endpoints":
			for _, br := range surg.ArticulationResult.Bridges {
				rawSet[br.From] = true
				rawSet[br.To] = true
			}
		case "mfas_cut_endpoints":
			for _, scc := range surg.MFASResult.SCCs {
				for _, ce := range scc.CutEdges {
					rawSet[ce.From] = true
					rawSet[ce.To] = true
				}
			}
		case "scc_core":
			for _, scc := range surg.MFASResult.SCCs {
				for _, m := range scc.Members {
					rawSet[m] = true
				}
			}
		}
		return evalNodeOutput{ids: mapObservedToCanonical(evEnv, sortedBoolKeys(rawSet))}

	case "union":
		u := make(map[string]struct{})
		for _, c := range n.Children {
			co := evalProgramExprNode(c, stageStratum, evEnv, evalStages, getSurgical)
			for _, id := range co.ids {
				u[id] = struct{}{}
			}
		}
		return evalNodeOutput{ids: sortedSetKeys(u)}

	case "intersect":
		var acc map[string]struct{}
		for i, c := range n.Children {
			co := evalProgramExprNode(c, stageStratum, evEnv, evalStages, getSurgical)
			cur := sliceToSet(co.ids)
			if i == 0 {
				acc = cur
				continue
			}
			next := make(map[string]struct{})
			for id := range acc {
				if _, ok := cur[id]; ok {
					next[id] = struct{}{}
				}
			}
			acc = next
		}
		return evalNodeOutput{ids: sortedSetKeys(acc)}

	case "difference":
		left := evalProgramExprNode(n.Children[0], stageStratum, evEnv, evalStages, getSurgical)
		right := evalProgramExprNode(n.Children[1], stageStratum, evEnv, evalStages, getSurgical)
		rSet := sliceToSet(right.ids)
		out := make([]string, 0, len(left.ids))
		for _, id := range left.ids {
			if _, drop := rSet[id]; !drop {
				out = append(out, id)
			}
		}
		sort.Strings(out)
		return evalNodeOutput{ids: out}

	case "compare":
		left := evalProgramExprNode(n.Children[0], stageStratum, evEnv, evalStages, getSurgical)
		right := evalProgramExprNode(n.Children[1], stageStratum, evEnv, evalStages, getSurgical)

		re := ReasoningExpr{
			Op: "compare",
			Children: []ReasoningExpr{
				{Op: "entity", IDs: left.ids},
				{Op: "entity", IDs: right.ids},
			},
		}
		return evEnv.eval(re)

	case "project":
		child := evalProgramExprNode(n.Children[0], stageStratum, evEnv, evalStages, getSurgical)
		re := ReasoningExpr{
			Op:       "project",
			Target:   n.Target,
			Children: []ReasoningExpr{{Op: "entity", IDs: child.ids}},
		}
		return evEnv.eval(re)

	case "decompose":
		child := evalProgramExprNode(n.Children[0], stageStratum, evEnv, evalStages, getSurgical)
		re := ReasoningExpr{
			Op:       "decompose",
			Axis:     n.Axis,
			Children: []ReasoningExpr{{Op: "entity", IDs: child.ids}},
		}
		return evEnv.eval(re)

	default:

		re := ReasoningExpr{
			Op:            n.Op,
			IDs:           n.IDs,
			RegionID:      n.RegionID,
			Layer:         n.Layer,
			PathPrefix:    n.PathPrefix,
			SeedIDs:       n.SeedIDs,
			Direction:     n.Direction,
			Hops:          n.Hops,
			Stratum:       n.Stratum,
			GovernanceRef: n.GovernanceRef,
			State:         n.State,
			CompareRev:    n.CompareRev,
			ChangeKinds:   n.ChangeKinds,
			Metric:        n.Metric,
			Cmp:           n.Cmp,
			Value:         n.Value,
			Target:        n.Target,
			Axis:          n.Axis,
		}
		return evEnv.eval(re)
	}
}

func sliceToSet(ids []string) map[string]struct{} {
	s := make(map[string]struct{}, len(ids))
	for _, id := range ids {
		s[id] = struct{}{}
	}
	return s
}

func ComputeStageDriftDiffs(baseline, target ProgramResult) ([]StageDriftDiff, bool) {
	baseByID := make(map[string]ProgramStageResult, len(baseline.Stages))
	for _, st := range baseline.Stages {
		baseByID[st.ID] = st
	}
	diffs := make([]StageDriftDiff, 0, len(target.Stages))
	anyDrifted := false

	for _, cur := range target.Stages {
		prev, ok := baseByID[cur.ID]
		prevSet := make(map[string]bool)
		if ok {
			for _, id := range prev.ResultIDs {
				prevSet[id] = true
			}
		}
		curSet := make(map[string]bool, len(cur.ResultIDs))
		for _, id := range cur.ResultIDs {
			curSet[id] = true
		}

		added := make([]string, 0)
		retained := make([]string, 0)
		removed := make([]string, 0)
		for id := range curSet {
			if prevSet[id] {
				retained = append(retained, id)
			} else {
				added = append(added, id)
			}
		}
		for id := range prevSet {
			if !curSet[id] {
				removed = append(removed, id)
			}
		}
		sort.Strings(added)
		sort.Strings(retained)
		sort.Strings(removed)

		unionCount := len(added) + len(removed) + len(retained)
		var jaccard *float64
		if unionCount > 0 {
			jaccard = floatPtr(float64(len(retained)) / float64(unionCount))
		}

		changed := !ok || prev.StageResultDigest != cur.StageResultDigest || len(added) > 0 || len(removed) > 0
		if changed {
			anyDrifted = true
		}
		diffs = append(diffs, StageDriftDiff{
			StageID:                cur.ID,
			BaselineDigest:         prev.StageResultDigest,
			CurrentDigest:          cur.StageResultDigest,
			Changed:                changed,
			AddedIDs:               added,
			RemovedIDs:             removed,
			RetainedIDs:            retained,
			JaccardRetention:       jaccard,
			DeliberateReevaluation: true,
		})
	}
	return diffs, anyDrifted
}

func ReevaluateProgramAtRev(
	ctx context.Context,
	repoRoot string,
	prog ReasoningProgram,
	baseline ProgramResult,
	targetRev string,
	pinnedHeadSHA string,
) (ProgramReevaluationResult, error) {
	rev := strings.TrimSpace(targetRev)
	if rev == "" || strings.EqualFold(rev, "HEAD") {
		return ProgramReevaluationResult{}, fmt.Errorf("%w: deliberate re-evaluation requires an explicit target revision SHA (silent HEAD substitution is forbidden)", ErrInvalidProgram)
	}
	if !ValidateRevParam(rev) {
		return ProgramReevaluationResult{}, fmt.Errorf("%w: invalid target revision %q", ErrInvalidProgram, targetRev)
	}

	curRes, err := BuildCodebaseProgram(ctx, CodebaseProgramOptions{
		RepoRoot:      repoRoot,
		Rev:           rev,
		CompareRev:    baseline.CompareRev,
		PinnedHeadSHA: pinnedHeadSHA,
		Program:       prog,
	})
	if err != nil {
		return ProgramReevaluationResult{}, err
	}

	diffs, anyDrifted := ComputeStageDriftDiffs(baseline, curRes)
	return ProgramReevaluationResult{
		SchemaVersion:          ReasoningProgramReevalSchema,
		Mode:                   "reevaluate_at_rev",
		DeliberateReevaluation: true,
		BaselineRev:            baseline.Rev,
		BaselineTreeSHA:        baseline.TreeSHA,
		TargetRev:              curRes.Rev,
		TargetTreeSHA:          curRes.TreeSHA,
		BaselineProgramDigest:  baseline.ProgramDigest,
		TargetProgramDigest:    curRes.ProgramDigest,
		AnyStageDrifted:        anyDrifted,
		StageDiffs:             diffs,
		Result:                 curRes,
	}, nil
}
