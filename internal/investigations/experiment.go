package investigations

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/DecapodLabs/darkmatter/internal/manifold"
)

const (
	ComparativeExperimentSchemaVersion       = "darkmatter.comparative_experiment.v1"
	ComparativeExperimentReplaySchemaVersion = "darkmatter.comparative_experiment_replay.v1"
	ExperimentAuthorityBoundary              = "Comparative computational experiment is read-only structural observation over bounded reasoning programs; metric-relative Pareto rankings and sensitivity deltas are non-authoritative and never predict runtime behavior or mutate repositories."

	MinExperimentArms       = 2
	MaxExperimentArms       = 8
	MaxExperimentTitleChars = 160
	MaxExperimentNotesChars = 1000
	MaxExperimentLabelChars = 120
	MaxAssumptionChars      = 240
	MaxSavedExperiments     = 256
)

var (
	ErrInvalidExperiment      = errors.New("invalid comparative experiment")
	ErrIncompatibleComparison = errors.New("incompatible comparative experiment arms")
	ErrExperimentNotFound     = errors.New("comparative experiment not found")
)

type ObjectiveSpec struct {
	Key         string `json:"key"`
	Label       string `json:"label"`
	Direction   string `json:"direction"`
	Unit        string `json:"unit"`
	Description string `json:"description"`
}

var canonicalObjectiveCatalog = []ObjectiveSpec{
	{
		Key:         "coupling_edges",
		Label:       "Coupling Edges",
		Direction:   "minimize",
		Unit:        "edges",
		Description: "Directed induced dependency edges (e_dir) inside the matched architectural slice.",
	},
	{
		Key:         "cycle_complexity",
		Label:       "Cycle Complexity",
		Direction:   "minimize",
		Unit:        "cycles",
		Description: "Sum of first Betti number (beta_1) and non-trivial strongly connected component count.",
	},
	{
		Key:         "sdp_violations",
		Label:       "SDP Violations",
		Direction:   "minimize",
		Unit:        "edges",
		Description: "Stable Dependencies Principle violations within the induced subgraph.",
	},
	{
		Key:         "unproven_exposure",
		Label:       "Unproven Governance Exposure",
		Direction:   "minimize",
		Unit:        "modules",
		Description: "Matched modules in observed_unproven, proven_stale, or unobserved_knowledge_boundary states.",
	},
}

func DefaultExperimentObjectives() []ObjectiveSpec {
	out := make([]ObjectiveSpec, len(canonicalObjectiveCatalog))
	copy(out, canonicalObjectiveCatalog)
	return out
}

func resolveObjectives(keys []string) ([]ObjectiveSpec, error) {
	byKey := make(map[string]ObjectiveSpec, len(canonicalObjectiveCatalog))
	for _, spec := range canonicalObjectiveCatalog {
		byKey[spec.Key] = spec
	}
	if len(keys) == 0 {
		return DefaultExperimentObjectives(), nil
	}
	seen := make(map[string]bool, len(keys))
	out := make([]ObjectiveSpec, 0, len(keys))
	for _, raw := range keys {
		k := strings.ToLower(strings.TrimSpace(raw))
		if k == "" {
			continue
		}
		spec, ok := byKey[k]
		if !ok {
			return nil, fmt.Errorf("%w: unknown objective %q", ErrInvalidExperiment, raw)
		}
		if !seen[k] {
			seen[k] = true
			out = append(out, spec)
		}
	}
	if len(out) == 0 {
		return nil, fmt.Errorf("%w: at least one valid objective is required", ErrInvalidExperiment)
	}
	return out, nil
}

type ExperimentArmInput struct {
	ArmID                string                 `json:"arm_id"`
	Label                string                 `json:"label"`
	InvestigationID      string                 `json:"investigation_id,omitempty"`
	InvestigationVersion int                    `json:"investigation_version,omitempty"`
	Repository           string                 `json:"repository"`
	Rev                  string                 `json:"rev"`
	CompareRev           string                 `json:"compare_rev,omitempty"`
	Stratum              string                 `json:"stratum"`
	Assumption           string                 `json:"assumption,omitempty"`
	Expr                 manifold.ReasoningExpr `json:"expr"`
	ExpectedResultDigest string                 `json:"expected_result_digest,omitempty"`
	ExpectedRev          string                 `json:"expected_rev,omitempty"`
	ExpectedTreeSHA      string                 `json:"expected_tree_sha,omitempty"`
}

type ComparativeExperimentSpec struct {
	ExperimentID string               `json:"experiment_id,omitempty"`
	Title        string               `json:"title"`
	Notes        string               `json:"notes,omitempty"`
	Objectives   []string             `json:"objectives,omitempty"`
	Arms         []ExperimentArmInput `json:"arms"`
}

type ArmEvalOutput struct {
	Result         manifold.ReasoningResult
	CurrentHeadRev string
}

type ArmEvalFunc func(arm ExperimentArmInput) (ArmEvalOutput, error)

type EvaluatedArm struct {
	ArmID                string                                 `json:"arm_id"`
	Label                string                                 `json:"label"`
	Role                 string                                 `json:"role"`
	InvestigationID      string                                 `json:"investigation_id,omitempty"`
	InvestigationVersion int                                    `json:"investigation_version,omitempty"`
	Repository           string                                 `json:"repository"`
	Rev                  string                                 `json:"rev"`
	TreeSHA              string                                 `json:"tree_sha"`
	CompareRev           string                                 `json:"compare_rev,omitempty"`
	CurrentHeadRev       string                                 `json:"current_head_rev,omitempty"`
	StaleAgainstHead     bool                                   `json:"stale_against_head"`
	FreshnessStatus      string                                 `json:"freshness_status"`
	ReplayStatus         string                                 `json:"replay_status"`
	ReplayDriftReasons   []string                               `json:"replay_drift_reasons"`
	Stratum              string                                 `json:"stratum"`
	Assumption           string                                 `json:"assumption,omitempty"`
	Expr                 manifold.ReasoningExpr                 `json:"expr"`
	ExprDigest           string                                 `json:"expr_digest"`
	ResultDigest         string                                 `json:"result_digest"`
	ResultCount          int                                    `json:"result_count"`
	TotalUniverseCount   int                                    `json:"total_universe_count"`
	CoverageRatio        float64                                `json:"coverage_ratio"`
	ResultIDs            []string                               `json:"result_ids"`
	InducedMetrics       manifold.ReasoningInducedMetrics       `json:"induced_metrics"`
	FourRealityBreakdown manifold.ReasoningFourRealityBreakdown `json:"four_reality_breakdown"`
	AmnionQuestion       string                                 `json:"amnion_question"`
	AmnionSummary        string                                 `json:"amnion_summary"`
	ObjectiveScores      map[string]float64                     `json:"objective_scores"`
	ParetoRank           int                                    `json:"pareto_rank"`
	ParetoOptimal        bool                                   `json:"pareto_optimal"`
	DominatedBy          []string                               `json:"dominated_by"`
}

type MetricDelta struct {
	DeltaV                  int      `json:"delta_v"`
	DeltaEDir               int      `json:"delta_e_dir"`
	DeltaEUndir             int      `json:"delta_e_undir"`
	DeltaBeta0              int      `json:"delta_beta_0"`
	DeltaBeta1              int      `json:"delta_beta_1"`
	DeltaTrianglesTotal     int      `json:"delta_triangles_total"`
	DeltaTrianglesCyclic    int      `json:"delta_triangles_cyclic"`
	DeltaSCCsCount          int      `json:"delta_sccs_count"`
	DeltaSDPViolationsCount int      `json:"delta_sdp_violations_count"`
	DeltaMeanInstability    *float64 `json:"delta_mean_instability"`
	DeltaHHIIn              *float64 `json:"delta_hhi_in"`
}

type FourRealityDelta struct {
	DeltaVerifiedCurrent             int `json:"delta_verified_current"`
	DeltaObservedUnproven            int `json:"delta_observed_unproven"`
	DeltaProvenStale                 int `json:"delta_proven_stale"`
	DeltaIntendedUnobserved          int `json:"delta_intended_unobserved"`
	DeltaPotentialUntouched          int `json:"delta_potential_untouched"`
	DeltaUnobservedKnowledgeBoundary int `json:"delta_unobserved_knowledge_boundary"`
}

type ArmComparison struct {
	BaselineArmID         string           `json:"baseline_arm_id"`
	VariantArmID          string           `json:"variant_arm_id"`
	BaselineLabel         string           `json:"baseline_label"`
	VariantLabel          string           `json:"variant_label"`
	BaselineDigest        string           `json:"baseline_digest"`
	VariantDigest         string           `json:"variant_digest"`
	DeltaDigest           string           `json:"delta_digest"`
	OnlyBaseline          []string         `json:"only_baseline"`
	Shared                []string         `json:"shared"`
	OnlyVariant           []string         `json:"only_variant"`
	OnlyBaselineCount     int              `json:"only_baseline_count"`
	SharedCount           int              `json:"shared_count"`
	OnlyVariantCount      int              `json:"only_variant_count"`
	Jaccard               float64          `json:"jaccard"`
	MetricDelta           MetricDelta      `json:"metric_delta"`
	FourRealityDelta      FourRealityDelta `json:"four_reality_delta"`
	MembershipSensitivity float64          `json:"membership_sensitivity"`
	StructuralSensitivity float64          `json:"structural_sensitivity"`
	ProofCoverageDelta    float64          `json:"proof_coverage_delta"`
	ExplanatoryValue      bool             `json:"explanatory_value"`
	ExplanatoryReason     string           `json:"explanatory_reason"`
}

type SensitivityEntry struct {
	Rank                  int     `json:"rank"`
	ArmID                 string  `json:"arm_id"`
	Label                 string  `json:"label"`
	StructuralSensitivity float64 `json:"structural_sensitivity"`
	MembershipSensitivity float64 `json:"membership_sensitivity"`
	ProofCoverageDelta    float64 `json:"proof_coverage_delta"`
	ParetoRank            int     `json:"pareto_rank"`
	ParetoOptimal         bool    `json:"pareto_optimal"`
	ExplanatoryValue      bool    `json:"explanatory_value"`
}

type ArmProvenance struct {
	ArmID                string `json:"arm_id"`
	Role                 string `json:"role"`
	InvestigationID      string `json:"investigation_id,omitempty"`
	InvestigationVersion int    `json:"investigation_version,omitempty"`
	Repository           string `json:"repository"`
	Rev                  string `json:"rev"`
	TreeSHA              string `json:"tree_sha"`
	CurrentHeadRev       string `json:"current_head_rev,omitempty"`
	StaleAgainstHead     bool   `json:"stale_against_head"`
	FreshnessStatus      string `json:"freshness_status"`
	Stratum              string `json:"stratum"`
	ExprDigest           string `json:"expr_digest"`
	ResultDigest         string `json:"result_digest"`
}

type ExperimentProvenance struct {
	SchemaVersion        string          `json:"schema_version"`
	EngineVersion        string          `json:"engine_version"`
	CrossRepo            bool            `json:"cross_repo"`
	AtomicGlobalSnapshot bool            `json:"atomic_global_snapshot"`
	HasRevisionDrift     bool            `json:"has_revision_drift"`
	StaleArmIDs          []string        `json:"stale_arm_ids"`
	Arms                 []ArmProvenance `json:"arms"`
}

type EpistemicBoundary struct {
	Kind     string   `json:"kind"`
	Severity string   `json:"severity"`
	Detail   string   `json:"detail"`
	ArmIDs   []string `json:"arm_ids,omitempty"`
}

type ComparativeExperimentResult struct {
	SchemaVersion        string               `json:"schema_version"`
	ReadOnly             bool                 `json:"read_only"`
	ExperimentID         string               `json:"experiment_id"`
	Title                string               `json:"title"`
	Notes                string               `json:"notes,omitempty"`
	BaselineArmID        string               `json:"baseline_arm_id"`
	BaselineDigest       string               `json:"baseline_digest"`
	VariantDigest        string               `json:"variant_digest"`
	DeltaDigest          string               `json:"delta_digest"`
	ExperimentDigest     string               `json:"experiment_digest"`
	Stratum              string               `json:"stratum"`
	CrossRepo            bool                 `json:"cross_repo"`
	AtomicGlobalSnapshot bool                 `json:"atomic_global_snapshot"`
	AnyStaleAgainstHead  bool                 `json:"any_stale_against_head"`
	StaleArmIDs          []string             `json:"stale_arm_ids"`
	Objectives           []ObjectiveSpec      `json:"objectives"`
	Arms                 []EvaluatedArm       `json:"arms"`
	Comparisons          []ArmComparison      `json:"comparisons"`
	ParetoFrontier       []string             `json:"pareto_frontier"`
	SensitivityRanking   []SensitivityEntry   `json:"sensitivity_ranking"`
	Provenance           ExperimentProvenance `json:"provenance"`
	EpistemicBoundaries  []EpistemicBoundary  `json:"epistemic_boundaries"`
	AuthorityBoundary    string               `json:"authority_boundary"`
}

type SavedExperiment struct {
	SchemaVersion      string                      `json:"schema_version"`
	ExperimentID       string                      `json:"experiment_id"`
	Version            int                         `json:"version"`
	Title              string                      `json:"title"`
	Notes              string                      `json:"notes,omitempty"`
	CreatedAt          string                      `json:"created_at"`
	UpdatedAt          string                      `json:"updated_at"`
	Spec               ComparativeExperimentSpec   `json:"spec"`
	RecordedBaseline   string                      `json:"recorded_baseline_digest"`
	RecordedVariant    string                      `json:"recorded_variant_digest"`
	RecordedDelta      string                      `json:"recorded_delta_digest"`
	RecordedExperiment string                      `json:"recorded_experiment_digest"`
	Repositories       []string                    `json:"repositories"`
	Result             ComparativeExperimentResult `json:"result"`
	AuthorityBoundary  string                      `json:"authority_boundary"`
}

func ValidateExperimentSpec(spec *ComparativeExperimentSpec) error {
	if spec == nil {
		return fmt.Errorf("%w: nil experiment spec", ErrInvalidExperiment)
	}
	spec.Title = strings.TrimSpace(spec.Title)
	if spec.Title == "" || utf8.RuneCountInString(spec.Title) > MaxExperimentTitleChars {
		return fmt.Errorf("%w: title is required and must be <= %d characters", ErrInvalidExperiment, MaxExperimentTitleChars)
	}
	if containsDisallowedControl(spec.Title, false) {
		return fmt.Errorf("%w: title contains disallowed control characters", ErrInvalidExperiment)
	}
	spec.Notes = strings.TrimSpace(spec.Notes)
	if utf8.RuneCountInString(spec.Notes) > MaxExperimentNotesChars {
		return fmt.Errorf("%w: notes must be <= %d characters", ErrInvalidExperiment, MaxExperimentNotesChars)
	}
	if containsDisallowedControl(spec.Notes, true) {
		return fmt.Errorf("%w: notes contain disallowed control characters", ErrInvalidExperiment)
	}
	spec.ExperimentID = strings.TrimSpace(spec.ExperimentID)
	if spec.ExperimentID != "" {
		if err := ValidateID(spec.ExperimentID); err != nil {
			return fmt.Errorf("%w: invalid experiment_id: %v", ErrInvalidExperiment, err)
		}
	}

	if _, err := resolveObjectives(spec.Objectives); err != nil {
		return err
	}

	if len(spec.Arms) < MinExperimentArms || len(spec.Arms) > MaxExperimentArms {
		return fmt.Errorf("%w: arms count must be between %d and %d", ErrInvalidExperiment, MinExperimentArms, MaxExperimentArms)
	}

	seenIDs := make(map[string]bool, len(spec.Arms))
	commonStratum := ""
	for i := range spec.Arms {
		arm := &spec.Arms[i]
		arm.ArmID = strings.TrimSpace(arm.ArmID)
		if arm.ArmID == "" {
			if i == 0 {
				arm.ArmID = "baseline"
			} else {
				arm.ArmID = fmt.Sprintf("variant-%d", i)
			}
		}
		if err := ValidateID(arm.ArmID); err != nil {
			return fmt.Errorf("%w: arm[%d] invalid arm_id: %v", ErrInvalidExperiment, i, err)
		}
		if seenIDs[arm.ArmID] {
			return fmt.Errorf("%w: duplicate arm_id %q", ErrInvalidExperiment, arm.ArmID)
		}
		seenIDs[arm.ArmID] = true

		arm.Label = strings.TrimSpace(arm.Label)
		if arm.Label == "" {
			arm.Label = arm.ArmID
		}
		if utf8.RuneCountInString(arm.Label) > MaxExperimentLabelChars || containsDisallowedControl(arm.Label, false) {
			return fmt.Errorf("%w: arm %q label is invalid", ErrInvalidExperiment, arm.ArmID)
		}

		arm.Assumption = strings.TrimSpace(arm.Assumption)
		if utf8.RuneCountInString(arm.Assumption) > MaxAssumptionChars || containsDisallowedControl(arm.Assumption, false) {
			return fmt.Errorf("%w: arm %q assumption is invalid", ErrInvalidExperiment, arm.ArmID)
		}

		arm.InvestigationID = strings.TrimSpace(arm.InvestigationID)
		if arm.InvestigationID != "" {
			if err := ValidateID(arm.InvestigationID); err != nil {
				return fmt.Errorf("%w: arm %q invalid investigation_id: %v", ErrInvalidExperiment, arm.ArmID, err)
			}
		}
		if arm.InvestigationVersion < 0 {
			return fmt.Errorf("%w: arm %q investigation_version must be non-negative", ErrInvalidExperiment, arm.ArmID)
		}

		arm.Repository = strings.TrimSpace(arm.Repository)
		if arm.Repository == "" || !safeRepoPattern.MatchString(arm.Repository) || strings.Contains(arm.Repository, "..") {
			return fmt.Errorf("%w: arm %q requires a valid repository identifier", ErrInvalidExperiment, arm.ArmID)
		}

		arm.Rev = strings.TrimSpace(arm.Rev)
		if !isAllowedExperimentRev(arm.Rev) {
			return fmt.Errorf("%w: arm %q has invalid rev %q", ErrInvalidExperiment, arm.ArmID, arm.Rev)
		}
		arm.CompareRev = strings.TrimSpace(arm.CompareRev)
		if arm.CompareRev != "" && !isAllowedExperimentRev(arm.CompareRev) {
			return fmt.Errorf("%w: arm %q has invalid compare_rev %q", ErrInvalidExperiment, arm.ArmID, arm.CompareRev)
		}

		arm.Stratum = strings.ToLower(strings.TrimSpace(arm.Stratum))
		if arm.Stratum == "" {
			if commonStratum != "" {
				arm.Stratum = commonStratum
			} else {
				arm.Stratum = "code_graph"
			}
		}
		if !IsValidStratum(arm.Stratum) {
			return fmt.Errorf("%w: arm %q stratum must be code_graph or full_graph", ErrInvalidExperiment, arm.ArmID)
		}
		if commonStratum == "" {
			commonStratum = arm.Stratum
		} else if arm.Stratum != commonStratum {
			return fmt.Errorf("%w: arm %q stratum %q is incompatible with baseline stratum %q", ErrIncompatibleComparison, arm.ArmID, arm.Stratum, commonStratum)
		}

		arm.Expr = manifold.NormalizeReasoningExpr(arm.Expr)
		if _, _, err := manifold.ValidateReasoningExpr(arm.Expr); err != nil {
			return fmt.Errorf("%w: arm %q invalid reasoning expr: %v", ErrInvalidExperiment, arm.ArmID, err)
		}

		arm.ExpectedResultDigest = strings.ToLower(strings.TrimSpace(arm.ExpectedResultDigest))
		if arm.ExpectedResultDigest != "" && !sha256HexPattern.MatchString(arm.ExpectedResultDigest) {
			return fmt.Errorf("%w: arm %q invalid expected_result_digest", ErrInvalidExperiment, arm.ArmID)
		}
		arm.ExpectedRev = strings.TrimSpace(arm.ExpectedRev)
		if arm.ExpectedRev != "" && !fullHexSHAPattern.MatchString(arm.ExpectedRev) {
			return fmt.Errorf("%w: arm %q invalid expected_rev", ErrInvalidExperiment, arm.ArmID)
		}
		arm.ExpectedTreeSHA = strings.TrimSpace(arm.ExpectedTreeSHA)
		if arm.ExpectedTreeSHA != "" && !shortHexSHAPattern.MatchString(arm.ExpectedTreeSHA) {
			return fmt.Errorf("%w: arm %q invalid expected_tree_sha", ErrInvalidExperiment, arm.ArmID)
		}
	}

	return nil
}

func isAllowedExperimentRev(raw string) bool {
	s := strings.TrimSpace(raw)
	if s == "" || strings.EqualFold(s, "HEAD") || strings.EqualFold(s, "genesis") || strings.EqualFold(s, "anchor") {
		return true
	}
	return manifold.ValidateRevParam(s)
}

func EvaluateComparativeExperiment(spec ComparativeExperimentSpec, evalFn ArmEvalFunc) (ComparativeExperimentResult, error) {
	if evalFn == nil {
		return ComparativeExperimentResult{}, fmt.Errorf("%w: nil arm evaluator", ErrInvalidExperiment)
	}
	if err := ValidateExperimentSpec(&spec); err != nil {
		return ComparativeExperimentResult{}, err
	}
	objectives, err := resolveObjectives(spec.Objectives)
	if err != nil {
		return ComparativeExperimentResult{}, err
	}
	expID := spec.ExperimentID
	if expID == "" {
		expID = deterministicExperimentID(spec)
	}

	evaluated := make([]EvaluatedArm, 0, len(spec.Arms))
	repoSet := make(map[string]bool)
	revSet := make(map[string]bool)
	staleArmIDs := make([]string, 0)
	unprovenOrUnknownTotal := 0

	for i, arm := range spec.Arms {
		out, evalErr := evalFn(arm)
		if evalErr != nil {
			return ComparativeExperimentResult{}, fmt.Errorf("evaluate arm %q: %w", arm.ArmID, evalErr)
		}
		res := out.Result
		resultDigest := ComputeResultDigest(res)
		ids := make([]string, len(res.ResultIDs))
		copy(ids, res.ResultIDs)
		sort.Strings(ids)

		role := "variant"
		if i == 0 {
			role = "baseline"
		}

		currentHead := strings.TrimSpace(out.CurrentHeadRev)
		stale := false
		freshness := "head_unknown"
		if currentHead != "" {
			if strings.EqualFold(res.Rev, currentHead) {
				freshness = "current_at_head"
			} else {
				stale = true
				freshness = "stale_against_head"
				staleArmIDs = append(staleArmIDs, arm.ArmID)
			}
		}

		replayStatus := "live"
		replayDrift := []string{}
		if arm.ExpectedResultDigest != "" || arm.ExpectedRev != "" || arm.ExpectedTreeSHA != "" {
			if arm.ExpectedRev != "" && !strings.EqualFold(res.Rev, arm.ExpectedRev) {
				replayDrift = append(replayDrift, fmt.Sprintf("rev mismatch: expected %s, evaluated %s", arm.ExpectedRev, res.Rev))
			}
			if arm.ExpectedTreeSHA != "" && !strings.EqualFold(res.TreeSHA, arm.ExpectedTreeSHA) {
				replayDrift = append(replayDrift, fmt.Sprintf("tree_sha mismatch: expected %s, evaluated %s", arm.ExpectedTreeSHA, res.TreeSHA))
			}
			if arm.ExpectedResultDigest != "" && !strings.EqualFold(resultDigest, arm.ExpectedResultDigest) {
				replayDrift = append(replayDrift, fmt.Sprintf("result_digest mismatch: expected %s, evaluated %s", arm.ExpectedResultDigest, resultDigest))
			}
			if len(replayDrift) == 0 {
				replayStatus = "exact_match"
			} else {
				replayStatus = "drifted"
			}
		}

		coverage := 0.0
		if res.TotalUniverseCount > 0 {
			coverage = round6(float64(len(ids)) / float64(res.TotalUniverseCount))
		}
		scores := computeObjectiveScores(res, objectives)
		unprovenOrUnknownTotal += res.FourRealityBreakdown.ObservedUnproven +
			res.FourRealityBreakdown.ProvenStale +
			res.FourRealityBreakdown.UnobservedKnowledgeBoundary

		repoSet[arm.Repository] = true
		revSet[arm.Repository+"@"+res.Rev] = true

		evaluated = append(evaluated, EvaluatedArm{
			ArmID:                arm.ArmID,
			Label:                arm.Label,
			Role:                 role,
			InvestigationID:      arm.InvestigationID,
			InvestigationVersion: arm.InvestigationVersion,
			Repository:           arm.Repository,
			Rev:                  res.Rev,
			TreeSHA:              res.TreeSHA,
			CompareRev:           res.CompareRev,
			CurrentHeadRev:       currentHead,
			StaleAgainstHead:     stale,
			FreshnessStatus:      freshness,
			ReplayStatus:         replayStatus,
			ReplayDriftReasons:   replayDrift,
			Stratum:              res.Stratum,
			Assumption:           arm.Assumption,
			Expr:                 arm.Expr,
			ExprDigest:           res.ExprDigest,
			ResultDigest:         resultDigest,
			ResultCount:          len(ids),
			TotalUniverseCount:   res.TotalUniverseCount,
			CoverageRatio:        coverage,
			ResultIDs:            ids,
			InducedMetrics:       res.InducedMetrics,
			FourRealityBreakdown: res.FourRealityBreakdown,
			AmnionQuestion:       res.AmnionInterpretation.PlainEnglishQuestion,
			AmnionSummary:        res.AmnionInterpretation.SupportedSummary,
			ObjectiveScores:      scores,
			DominatedBy:          []string{},
		})
	}

	paretoFrontier := computeParetoRanks(evaluated, objectives)

	baseline := evaluated[0]
	comparisons := make([]ArmComparison, 0, len(evaluated)-1)
	variantDigests := make([]string, 0, len(evaluated)-1)
	deltaDigests := make([]string, 0, len(evaluated)-1)
	noExplanatoryArmIDs := make([]string, 0)

	for i := 1; i < len(evaluated); i++ {
		cmp := compareArms(baseline, evaluated[i])
		comparisons = append(comparisons, cmp)
		variantDigests = append(variantDigests, evaluated[i].ResultDigest)
		deltaDigests = append(deltaDigests, cmp.DeltaDigest)
		if !cmp.ExplanatoryValue {
			noExplanatoryArmIDs = append(noExplanatoryArmIDs, evaluated[i].ArmID)
		}
	}

	baselineDigest := baseline.ResultDigest
	variantDigest := variantDigests[0]
	if len(variantDigests) > 1 {
		variantDigest = sha256Canonical(variantDigests)
	}
	deltaDigest := deltaDigests[0]
	if len(deltaDigests) > 1 {
		deltaDigest = sha256Canonical(deltaDigests)
	}

	objKeys := make([]string, len(objectives))
	for i, o := range objectives {
		objKeys[i] = o.Key
	}
	paretoRankVector := make([]int, len(evaluated))
	for i, a := range evaluated {
		paretoRankVector[i] = a.ParetoRank
	}
	experimentDigest := sha256Canonical(struct {
		SchemaVersion  string   `json:"schema_version"`
		Stratum        string   `json:"stratum"`
		BaselineDigest string   `json:"baseline_digest"`
		VariantDigest  string   `json:"variant_digest"`
		DeltaDigest    string   `json:"delta_digest"`
		Objectives     []string `json:"objectives"`
		ParetoRanks    []int    `json:"pareto_ranks"`
	}{
		SchemaVersion:  ComparativeExperimentSchemaVersion,
		Stratum:        baseline.Stratum,
		BaselineDigest: baselineDigest,
		VariantDigest:  variantDigest,
		DeltaDigest:    deltaDigest,
		Objectives:     objKeys,
		ParetoRanks:    paretoRankVector,
	})

	sensitivity := make([]SensitivityEntry, 0, len(comparisons))
	for i, cmp := range comparisons {
		arm := evaluated[i+1]
		sensitivity = append(sensitivity, SensitivityEntry{
			ArmID:                 arm.ArmID,
			Label:                 arm.Label,
			StructuralSensitivity: cmp.StructuralSensitivity,
			MembershipSensitivity: cmp.MembershipSensitivity,
			ProofCoverageDelta:    cmp.ProofCoverageDelta,
			ParetoRank:            arm.ParetoRank,
			ParetoOptimal:         arm.ParetoOptimal,
			ExplanatoryValue:      cmp.ExplanatoryValue,
		})
	}
	sort.Slice(sensitivity, func(i, j int) bool {
		if sensitivity[i].StructuralSensitivity != sensitivity[j].StructuralSensitivity {
			return sensitivity[i].StructuralSensitivity > sensitivity[j].StructuralSensitivity
		}
		if sensitivity[i].MembershipSensitivity != sensitivity[j].MembershipSensitivity {
			return sensitivity[i].MembershipSensitivity > sensitivity[j].MembershipSensitivity
		}
		return sensitivity[i].ArmID < sensitivity[j].ArmID
	})
	for i := range sensitivity {
		sensitivity[i].Rank = i + 1
	}

	crossRepo := len(repoSet) > 1
	atomicGlobal := !crossRepo && len(revSet) == 1
	anyStale := len(staleArmIDs) > 0

	armProv := make([]ArmProvenance, len(evaluated))
	for i, a := range evaluated {
		armProv[i] = ArmProvenance{
			ArmID:                a.ArmID,
			Role:                 a.Role,
			InvestigationID:      a.InvestigationID,
			InvestigationVersion: a.InvestigationVersion,
			Repository:           a.Repository,
			Rev:                  a.Rev,
			TreeSHA:              a.TreeSHA,
			CurrentHeadRev:       a.CurrentHeadRev,
			StaleAgainstHead:     a.StaleAgainstHead,
			FreshnessStatus:      a.FreshnessStatus,
			Stratum:              a.Stratum,
			ExprDigest:           a.ExprDigest,
			ResultDigest:         a.ResultDigest,
		}
	}

	boundaries := []EpistemicBoundary{
		{
			Kind:     "metric_relativity",
			Severity: "info",
			Detail:   fmt.Sprintf("Pareto dominance is strictly relative to the %d declared static graph objective(s) (%s) on stratum %s.", len(objKeys), strings.Join(objKeys, ", "), baseline.Stratum),
		},
		{
			Kind:     "non_causal_boundary",
			Severity: "info",
			Detail:   "Observed structural differences quantify static graph topology and governance bindings only; they do not predict runtime failures, prove causation, or authorize repository mutations.",
		},
	}
	if anyStale {
		boundaries = append(boundaries, EpistemicBoundary{
			Kind:     "stale_against_head",
			Severity: "warn",
			Detail:   fmt.Sprintf("%d arm(s) evaluated against historical revision(s) behind current repository HEAD; historical provenance is preserved without silent HEAD substitution.", len(staleArmIDs)),
			ArmIDs:   staleArmIDs,
		})
	}
	if !atomicGlobal {
		boundaries = append(boundaries, EpistemicBoundary{
			Kind:     "non_atomic_snapshot",
			Severity: "info",
			Detail:   "Arms span multiple repositories or Git revisions (atomic_global_snapshot: false); each arm retains its own independent revision and tree watermark.",
		})
	}
	if unprovenOrUnknownTotal > 0 {
		boundaries = append(boundaries, EpistemicBoundary{
			Kind:     "coverage_uncertainty",
			Severity: "warn",
			Detail:   fmt.Sprintf("%d matched module observation(s) across arms fall in observed_unproven, proven_stale, or unobserved_knowledge_boundary states.", unprovenOrUnknownTotal),
		})
	}
	if len(noExplanatoryArmIDs) > 0 {
		boundaries = append(boundaries, EpistemicBoundary{
			Kind:     "no_explanatory_delta",
			Severity: "info",
			Detail:   "One or more variant arms produced identical membership and induced graph metrics as baseline and add no structural explanatory value beyond baseline.",
			ArmIDs:   noExplanatoryArmIDs,
		})
	}

	return ComparativeExperimentResult{
		SchemaVersion:        ComparativeExperimentSchemaVersion,
		ReadOnly:             true,
		ExperimentID:         expID,
		Title:                spec.Title,
		Notes:                spec.Notes,
		BaselineArmID:        baseline.ArmID,
		BaselineDigest:       baselineDigest,
		VariantDigest:        variantDigest,
		DeltaDigest:          deltaDigest,
		ExperimentDigest:     experimentDigest,
		Stratum:              baseline.Stratum,
		CrossRepo:            crossRepo,
		AtomicGlobalSnapshot: atomicGlobal,
		AnyStaleAgainstHead:  anyStale,
		StaleArmIDs:          staleArmIDs,
		Objectives:           objectives,
		Arms:                 evaluated,
		Comparisons:          comparisons,
		ParetoFrontier:       paretoFrontier,
		SensitivityRanking:   sensitivity,
		Provenance: ExperimentProvenance{
			SchemaVersion:        ComparativeExperimentSchemaVersion,
			EngineVersion:        manifold.ReasoningResultSchemaVersion,
			CrossRepo:            crossRepo,
			AtomicGlobalSnapshot: atomicGlobal,
			HasRevisionDrift:     anyStale,
			StaleArmIDs:          staleArmIDs,
			Arms:                 armProv,
		},
		EpistemicBoundaries: boundaries,
		AuthorityBoundary:   ExperimentAuthorityBoundary,
	}, nil
}

func computeObjectiveScores(res manifold.ReasoningResult, objectives []ObjectiveSpec) map[string]float64 {
	scores := make(map[string]float64, len(objectives))
	for _, obj := range objectives {
		switch obj.Key {
		case "coupling_edges":
			scores[obj.Key] = float64(res.InducedMetrics.EDir)
		case "cycle_complexity":
			scores[obj.Key] = float64(res.InducedMetrics.Beta1 + res.InducedMetrics.SCCsCount)
		case "sdp_violations":
			scores[obj.Key] = float64(res.InducedMetrics.SDPViolationsCount)
		case "unproven_exposure":
			scores[obj.Key] = float64(
				res.FourRealityBreakdown.ObservedUnproven +
					res.FourRealityBreakdown.ProvenStale +
					res.FourRealityBreakdown.UnobservedKnowledgeBoundary,
			)
		}
	}
	return scores
}

func dominates(a, b EvaluatedArm, objectives []ObjectiveSpec) bool {
	strictlyBetter := false
	for _, obj := range objectives {
		va := a.ObjectiveScores[obj.Key]
		vb := b.ObjectiveScores[obj.Key]
		if va > vb {
			return false
		}
		if va < vb {
			strictlyBetter = true
		}
	}
	return strictlyBetter
}

func computeParetoRanks(arms []EvaluatedArm, objectives []ObjectiveSpec) []string {
	n := len(arms)
	for i := 0; i < n; i++ {
		domBy := make([]string, 0)
		for j := 0; j < n; j++ {
			if i == j {
				continue
			}
			if dominates(arms[j], arms[i], objectives) {
				domBy = append(domBy, arms[j].ArmID)
			}
		}
		sort.Strings(domBy)
		arms[i].DominatedBy = domBy
	}

	remaining := make([]bool, n)
	for i := range remaining {
		remaining[i] = true
	}
	assigned := 0
	rank := 1
	frontier := make([]string, 0)

	for assigned < n {
		layer := make([]int, 0)
		for i := 0; i < n; i++ {
			if !remaining[i] {
				continue
			}
			isDominatedInRemaining := false
			for j := 0; j < n; j++ {
				if i == j || !remaining[j] {
					continue
				}
				if dominates(arms[j], arms[i], objectives) {
					isDominatedInRemaining = true
					break
				}
			}
			if !isDominatedInRemaining {
				layer = append(layer, i)
			}
		}
		if len(layer) == 0 {
			for i := 0; i < n; i++ {
				if remaining[i] {
					layer = append(layer, i)
				}
			}
		}
		for _, idx := range layer {
			remaining[idx] = false
			arms[idx].ParetoRank = rank
			arms[idx].ParetoOptimal = rank == 1
			if rank == 1 {
				frontier = append(frontier, arms[idx].ArmID)
			}
			assigned++
		}
		rank++
	}
	sort.Strings(frontier)
	return frontier
}

func compareArms(base, variant EvaluatedArm) ArmComparison {
	onlyBase, shared, onlyVar := partitionSortedSets(base.ResultIDs, variant.ResultIDs)
	unionCount := len(onlyBase) + len(shared) + len(onlyVar)
	jaccard := 1.0
	if unionCount > 0 {
		jaccard = round6(float64(len(shared)) / float64(unionCount))
	}
	membershipSensitivity := round6(1.0 - jaccard)

	md := MetricDelta{
		DeltaV:                  variant.InducedMetrics.V - base.InducedMetrics.V,
		DeltaEDir:               variant.InducedMetrics.EDir - base.InducedMetrics.EDir,
		DeltaEUndir:             variant.InducedMetrics.EUndir - base.InducedMetrics.EUndir,
		DeltaBeta0:              variant.InducedMetrics.Beta0 - base.InducedMetrics.Beta0,
		DeltaBeta1:              variant.InducedMetrics.Beta1 - base.InducedMetrics.Beta1,
		DeltaTrianglesTotal:     variant.InducedMetrics.TrianglesTotal - base.InducedMetrics.TrianglesTotal,
		DeltaTrianglesCyclic:    variant.InducedMetrics.TrianglesCyclic - base.InducedMetrics.TrianglesCyclic,
		DeltaSCCsCount:          variant.InducedMetrics.SCCsCount - base.InducedMetrics.SCCsCount,
		DeltaSDPViolationsCount: variant.InducedMetrics.SDPViolationsCount - base.InducedMetrics.SDPViolationsCount,
		DeltaMeanInstability:    subOptionalFloat(variant.InducedMetrics.MeanInstability, base.InducedMetrics.MeanInstability),
		DeltaHHIIn:              subOptionalFloat(variant.InducedMetrics.HHIIn, base.InducedMetrics.HHIIn),
	}

	fd := FourRealityDelta{
		DeltaVerifiedCurrent:             variant.FourRealityBreakdown.VerifiedCurrent - base.FourRealityBreakdown.VerifiedCurrent,
		DeltaObservedUnproven:            variant.FourRealityBreakdown.ObservedUnproven - base.FourRealityBreakdown.ObservedUnproven,
		DeltaProvenStale:                 variant.FourRealityBreakdown.ProvenStale - base.FourRealityBreakdown.ProvenStale,
		DeltaIntendedUnobserved:          variant.FourRealityBreakdown.IntendedUnobserved - base.FourRealityBreakdown.IntendedUnobserved,
		DeltaPotentialUntouched:          variant.FourRealityBreakdown.PotentialUntouched - base.FourRealityBreakdown.PotentialUntouched,
		DeltaUnobservedKnowledgeBoundary: variant.FourRealityBreakdown.UnobservedKnowledgeBoundary - base.FourRealityBreakdown.UnobservedKnowledgeBoundary,
	}

	num := float64(absInt(md.DeltaEDir) + absInt(md.DeltaBeta1) + absInt(md.DeltaSCCsCount) + absInt(md.DeltaSDPViolationsCount))
	den := float64(maxInt(base.InducedMetrics.EDir, variant.InducedMetrics.EDir) +
		maxInt(base.InducedMetrics.Beta1, variant.InducedMetrics.Beta1) +
		maxInt(base.InducedMetrics.SCCsCount, variant.InducedMetrics.SCCsCount) +
		maxInt(base.InducedMetrics.SDPViolationsCount, variant.InducedMetrics.SDPViolationsCount))
	structuralSensitivity := 0.0
	if den > 0 {
		structuralSensitivity = round6(math.Min(1.0, num/den))
	} else if num > 0 {
		structuralSensitivity = 1.0
	}

	baseProofRatio := 0.0
	if base.ResultCount > 0 {
		baseProofRatio = float64(base.FourRealityBreakdown.VerifiedCurrent) / float64(base.ResultCount)
	}
	varProofRatio := 0.0
	if variant.ResultCount > 0 {
		varProofRatio = float64(variant.FourRealityBreakdown.VerifiedCurrent) / float64(variant.ResultCount)
	}
	proofCoverageDelta := round6(varProofRatio - baseProofRatio)

	hasDiff := len(onlyBase) > 0 || len(onlyVar) > 0 ||
		md.DeltaV != 0 || md.DeltaEDir != 0 || md.DeltaEUndir != 0 ||
		md.DeltaBeta0 != 0 || md.DeltaBeta1 != 0 ||
		md.DeltaSCCsCount != 0 || md.DeltaSDPViolationsCount != 0 ||
		fd.DeltaVerifiedCurrent != 0 || fd.DeltaObservedUnproven != 0 || fd.DeltaProvenStale != 0

	explanatoryReason := "Variant diverges from baseline in membership, induced topology, or governance proof coverage."
	if !hasDiff {
		explanatoryReason = "Variant matches baseline identically across membership, induced topology, and governance proof buckets."
	}

	deltaDigest := sha256Canonical(struct {
		BaselineDigest        string           `json:"baseline_digest"`
		VariantDigest         string           `json:"variant_digest"`
		OnlyBaseline          []string         `json:"only_baseline"`
		Shared                []string         `json:"shared"`
		OnlyVariant           []string         `json:"only_variant"`
		Jaccard               float64          `json:"jaccard"`
		MetricDelta           MetricDelta      `json:"metric_delta"`
		FourRealityDelta      FourRealityDelta `json:"four_reality_delta"`
		MembershipSensitivity float64          `json:"membership_sensitivity"`
		StructuralSensitivity float64          `json:"structural_sensitivity"`
	}{
		BaselineDigest:        base.ResultDigest,
		VariantDigest:         variant.ResultDigest,
		OnlyBaseline:          onlyBase,
		Shared:                shared,
		OnlyVariant:           onlyVar,
		Jaccard:               jaccard,
		MetricDelta:           md,
		FourRealityDelta:      fd,
		MembershipSensitivity: membershipSensitivity,
		StructuralSensitivity: structuralSensitivity,
	})

	return ArmComparison{
		BaselineArmID:         base.ArmID,
		VariantArmID:          variant.ArmID,
		BaselineLabel:         base.Label,
		VariantLabel:          variant.Label,
		BaselineDigest:        base.ResultDigest,
		VariantDigest:         variant.ResultDigest,
		DeltaDigest:           deltaDigest,
		OnlyBaseline:          onlyBase,
		Shared:                shared,
		OnlyVariant:           onlyVar,
		OnlyBaselineCount:     len(onlyBase),
		SharedCount:           len(shared),
		OnlyVariantCount:      len(onlyVar),
		Jaccard:               jaccard,
		MetricDelta:           md,
		FourRealityDelta:      fd,
		MembershipSensitivity: membershipSensitivity,
		StructuralSensitivity: structuralSensitivity,
		ProofCoverageDelta:    proofCoverageDelta,
		ExplanatoryValue:      hasDiff,
		ExplanatoryReason:     explanatoryReason,
	}
}

func partitionSortedSets(left, right []string) (onlyLeft, both, onlyRight []string) {
	lSet := make(map[string]bool, len(left))
	rSet := make(map[string]bool, len(right))
	for _, id := range left {
		lSet[id] = true
	}
	for _, id := range right {
		rSet[id] = true
	}
	onlyLeft = make([]string, 0)
	both = make([]string, 0)
	onlyRight = make([]string, 0)
	for id := range lSet {
		if rSet[id] {
			both = append(both, id)
		} else {
			onlyLeft = append(onlyLeft, id)
		}
	}
	for id := range rSet {
		if !lSet[id] {
			onlyRight = append(onlyRight, id)
		}
	}
	sort.Strings(onlyLeft)
	sort.Strings(both)
	sort.Strings(onlyRight)
	return onlyLeft, both, onlyRight
}

func deterministicExperimentID(spec ComparativeExperimentSpec) string {
	digest := sha256Canonical(spec)
	return "exp-" + digest[:12]
}

func sha256Canonical(v any) string {
	raw, _ := json.Marshal(v)
	sum := sha256.Sum256(raw)
	return hex.EncodeToString(sum[:])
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

func subOptionalFloat(a, b *float64) *float64 {
	if a == nil || b == nil {
		return nil
	}
	v := round6(*a - *b)
	return &v
}

func absInt(v int) int {
	if v < 0 {
		return -v
	}
	return v
}

func maxInt(a, b int) int {
	if a >= b {
		return a
	}
	return b
}

func (s *Store) experimentsDir() string {
	return filepath.Join(s.dir, "experiments")
}

func (s *Store) experimentPath(id string) (string, error) {
	if err := ValidateID(id); err != nil {
		return "", err
	}
	expDir := s.experimentsDir()
	fileName := id + ".json"
	full := filepath.Join(expDir, fileName)
	if filepath.Dir(full) != expDir || filepath.Base(full) != fileName {
		return "", ErrInvalidID
	}
	return full, nil
}

func (s *Store) SaveExperiment(rec SavedExperiment) (SavedExperiment, bool, error) {
	if err := ValidateExperimentSpec(&rec.Spec); err != nil {
		return SavedExperiment{}, false, err
	}
	if rec.ExperimentID == "" {
		if rec.Spec.ExperimentID != "" {
			rec.ExperimentID = rec.Spec.ExperimentID
		} else {
			rec.ExperimentID = GenerateID(rec.Spec.Title)
		}
	}
	if err := ValidateID(rec.ExperimentID); err != nil {
		return SavedExperiment{}, false, err
	}
	rec.Spec.ExperimentID = rec.ExperimentID
	rec.SchemaVersion = ComparativeExperimentSchemaVersion
	rec.AuthorityBoundary = ExperimentAuthorityBoundary
	rec.Title = rec.Spec.Title
	rec.Notes = rec.Spec.Notes
	if rec.Result.ExperimentID == "" {
		rec.Result.ExperimentID = rec.ExperimentID
	}
	if rec.RecordedBaseline == "" {
		rec.RecordedBaseline = rec.Result.BaselineDigest
	}
	if rec.RecordedVariant == "" {
		rec.RecordedVariant = rec.Result.VariantDigest
	}
	if rec.RecordedDelta == "" {
		rec.RecordedDelta = rec.Result.DeltaDigest
	}
	if rec.RecordedExperiment == "" {
		rec.RecordedExperiment = rec.Result.ExperimentDigest
	}
	for _, digest := range []string{rec.RecordedBaseline, rec.RecordedVariant, rec.RecordedDelta, rec.RecordedExperiment} {
		if !sha256HexPattern.MatchString(digest) {
			return SavedExperiment{}, false, fmt.Errorf("%w: recorded experiment digests must be valid SHA-256 hex", ErrInvalidExperiment)
		}
	}
	repoSeen := make(map[string]bool)
	repos := make([]string, 0, len(rec.Spec.Arms))
	for _, arm := range rec.Spec.Arms {
		if !repoSeen[arm.Repository] {
			repoSeen[arm.Repository] = true
			repos = append(repos, arm.Repository)
		}
	}
	sort.Strings(repos)
	rec.Repositories = repos

	s.mu.Lock()
	defer s.mu.Unlock()

	finalPath, err := s.experimentPath(rec.ExperimentID)
	if err != nil {
		return SavedExperiment{}, false, err
	}

	created := true
	if existing, gErr := s.readExperimentLocked(finalPath); gErr == nil {
		created = false
		if existing.CreatedAt != "" {
			rec.CreatedAt = existing.CreatedAt
		}
		prevVer := existing.Version
		if prevVer < 1 {
			prevVer = 1
		}
		rec.Version = prevVer + 1
	} else if !errors.Is(gErr, ErrExperimentNotFound) && !errors.Is(gErr, os.ErrNotExist) {
		if _, statErr := os.Lstat(finalPath); statErr == nil {
			created = false
		}
	}
	if created {
		count, cErr := s.countExperimentsLocked()
		if cErr != nil {
			return SavedExperiment{}, false, cErr
		}
		if count >= MaxSavedExperiments {
			return SavedExperiment{}, false, ErrCapacityExceeded
		}
		if rec.Version < 1 {
			rec.Version = 1
		}
	}

	now := time.Now().UTC().Format(time.RFC3339)
	if created || strings.TrimSpace(rec.CreatedAt) == "" {
		rec.CreatedAt = now
	}
	rec.UpdatedAt = now

	encoded, err := json.MarshalIndent(rec, "", "  ")
	if err != nil {
		return SavedExperiment{}, false, fmt.Errorf("marshal experiment: %w", err)
	}
	encoded = append(encoded, '\n')
	if len(encoded) > MaxRecordBytes {
		return SavedExperiment{}, false, ErrRecordTooLarge
	}

	expDir := s.experimentsDir()
	if err := os.MkdirAll(expDir, 0o700); err != nil {
		return SavedExperiment{}, false, fmt.Errorf("create experiments state dir: %w", err)
	}
	if err := os.Chmod(expDir, 0o700); err != nil {
		return SavedExperiment{}, false, fmt.Errorf("chmod experiments state dir: %w", err)
	}

	tmp, err := os.CreateTemp(expDir, ".exp-*.tmp")
	if err != nil {
		return SavedExperiment{}, false, fmt.Errorf("create temp experiment file: %w", err)
	}
	tmpPath := tmp.Name()
	cleanup := true
	defer func() {
		if cleanup {
			_ = os.Remove(tmpPath)
		}
	}()

	if _, err := tmp.Write(encoded); err != nil {
		_ = tmp.Close()
		return SavedExperiment{}, false, fmt.Errorf("write temp experiment file: %w", err)
	}
	if err := tmp.Sync(); err != nil {
		_ = tmp.Close()
		return SavedExperiment{}, false, fmt.Errorf("sync temp experiment file: %w", err)
	}
	if err := tmp.Close(); err != nil {
		return SavedExperiment{}, false, fmt.Errorf("close temp experiment file: %w", err)
	}
	if err := os.Chmod(tmpPath, 0o600); err != nil {
		return SavedExperiment{}, false, fmt.Errorf("chmod temp experiment file: %w", err)
	}
	if err := os.Rename(tmpPath, finalPath); err != nil {
		return SavedExperiment{}, false, fmt.Errorf("commit experiment file: %w", err)
	}
	cleanup = false
	return rec, created, nil
}

func (s *Store) GetExperiment(id string) (SavedExperiment, error) {
	finalPath, err := s.experimentPath(id)
	if err != nil {
		return SavedExperiment{}, err
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.readExperimentLocked(finalPath)
}

func (s *Store) ListExperiments(repoFilter string) ([]SavedExperiment, error) {
	repoFilter = strings.TrimSpace(repoFilter)

	s.mu.RLock()
	defer s.mu.RUnlock()

	entries, err := os.ReadDir(s.experimentsDir())
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return []SavedExperiment{}, nil
		}
		return nil, fmt.Errorf("list experiments dir: %w", err)
	}

	out := make([]SavedExperiment, 0, len(entries))
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		name := entry.Name()
		if !strings.HasSuffix(name, ".json") || strings.HasPrefix(name, ".") {
			continue
		}
		id := strings.TrimSuffix(name, ".json")
		if ValidateID(id) != nil {
			continue
		}
		full, pErr := s.experimentPath(id)
		if pErr != nil {
			continue
		}
		rec, rErr := s.readExperimentLocked(full)
		if rErr != nil {
			continue
		}
		if repoFilter != "" && !containsString(rec.Repositories, repoFilter) {
			continue
		}
		out = append(out, rec)
	}

	sort.Slice(out, func(i, j int) bool {
		ti, okI := parseTimestamp(out[i].UpdatedAt)
		tj, okJ := parseTimestamp(out[j].UpdatedAt)
		if okI && okJ && !ti.Equal(tj) {
			return ti.After(tj)
		}
		if out[i].UpdatedAt != out[j].UpdatedAt {
			return out[i].UpdatedAt > out[j].UpdatedAt
		}
		return out[i].ExperimentID < out[j].ExperimentID
	})
	return out, nil
}

func (s *Store) DeleteExperiment(id string) error {
	finalPath, err := s.experimentPath(id)
	if err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := os.Remove(finalPath); err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return ErrExperimentNotFound
		}
		return fmt.Errorf("delete experiment: %w", err)
	}
	return nil
}

func (s *Store) countExperimentsLocked() (int, error) {
	entries, err := os.ReadDir(s.experimentsDir())
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return 0, nil
		}
		return 0, fmt.Errorf("read experiments dir: %w", err)
	}
	count := 0
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		name := entry.Name()
		if !strings.HasSuffix(name, ".json") || strings.HasPrefix(name, ".") {
			continue
		}
		id := strings.TrimSuffix(name, ".json")
		if ValidateID(id) == nil {
			count++
		}
	}
	return count, nil
}

func (s *Store) readExperimentLocked(path string) (SavedExperiment, error) {
	info, err := os.Lstat(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return SavedExperiment{}, ErrExperimentNotFound
		}
		return SavedExperiment{}, fmt.Errorf("stat experiment: %w", err)
	}
	if !info.Mode().IsRegular() {
		return SavedExperiment{}, ErrInvalidExperiment
	}
	if info.Size() > MaxRecordBytes {
		return SavedExperiment{}, ErrRecordTooLarge
	}

	f, err := os.Open(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return SavedExperiment{}, ErrExperimentNotFound
		}
		return SavedExperiment{}, fmt.Errorf("open experiment: %w", err)
	}
	defer f.Close()

	raw, err := io.ReadAll(io.LimitReader(f, MaxRecordBytes+1))
	if err != nil {
		return SavedExperiment{}, fmt.Errorf("read experiment: %w", err)
	}
	if len(raw) > MaxRecordBytes {
		return SavedExperiment{}, ErrRecordTooLarge
	}

	var rec SavedExperiment
	if err := json.Unmarshal(raw, &rec); err != nil {
		return SavedExperiment{}, fmt.Errorf("decode experiment: %w", err)
	}
	if rec.SchemaVersion == "" {
		rec.SchemaVersion = ComparativeExperimentSchemaVersion
	}
	if rec.Version < 1 {
		rec.Version = 1
	}
	if rec.AuthorityBoundary == "" {
		rec.AuthorityBoundary = ExperimentAuthorityBoundary
	}
	return rec, nil
}

func containsString(list []string, target string) bool {
	for _, item := range list {
		if item == target {
			return true
		}
	}
	return false
}
