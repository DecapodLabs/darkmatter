package manifold

import (
	"fmt"
	"sort"
	"strings"
)

type ProgramStageNarrativeItem struct {
	StageID             string   `json:"stage_id"`
	Label               string   `json:"label,omitempty"`
	Kind                string   `json:"kind"`
	TypeNotation        string   `json:"type_notation"`
	EpistemicTag        string   `json:"epistemic_tag"`
	DependsOn           []string `json:"depends_on"`
	ResultCount         int      `json:"result_count"`
	StageResultDigest   string   `json:"stage_result_digest"`
	Narrative           string   `json:"narrative"`
	HighlightIDs        []string `json:"highlight_ids,omitempty"`
}

type ProgramCounterfactualLedgerRow struct {
	StageID                string                  `json:"stage_id"`
	PerturbationSummary    string                  `json:"perturbation_summary"`
	EpistemicClass         string                  `json:"epistemic_class"`
	DeltaBeta0             int                     `json:"delta_beta_0"`
	ExtraComponentSplits   int                     `json:"extra_component_splits"`
	DeltaBeta1             int                     `json:"delta_beta_1"`
	DeltaSCCCount          int                     `json:"delta_scc_count"`
	DeltaSCCNodes          int                     `json:"delta_scc_nodes"`
	SCCSplitDetected       bool                    `json:"scc_split_detected"`
	DeltaSDPNet            int                     `json:"delta_sdp_net"`
	SDPEliminatedCount     int                     `json:"sdp_eliminated_count"`
	SDPCascadeCreatedCount int                     `json:"sdp_cascade_created_count"`
	ReboundCascadeDetected bool                    `json:"rebound_cascade_detected"`
	DeltaReachabilityPairs int                     `json:"delta_reachability_pairs"`
	TopCBShifts            []CBRedistributionEntry `json:"top_cb_shifts,omitempty"`
	LedgerNote             string                  `json:"ledger_note"`
}

type ProgramBottleneckSynthesis struct {
	ZeroCBDirArticulationIDs []string `json:"zero_cb_dir_articulation_ids"`
	TotalArticulationPoints  int      `json:"total_articulation_points"`
	TotalBridges             int      `json:"total_bridges"`
	TotalSCCs                int      `json:"total_sccs"`
	ExactMinimalSCCs         int      `json:"exact_minimal_sccs"`
	BoundedUpperBoundSCCs    int      `json:"bounded_upper_bound_sccs"`
	TotalMFASCutEdges        int      `json:"total_mfas_cut_edges"`
	UnprovenFinalStageCount  int      `json:"unproven_final_stage_count"`
	StaleFinalStageCount     int      `json:"stale_final_stage_count"`
	Summary                  string   `json:"summary"`
}

type ProgramSuggestedIntent struct {
	Title                  string   `json:"title"`
	ScopeIDs               []string `json:"scope_ids"`
	ProgramDigest          string   `json:"program_digest"`
	Rev                    string   `json:"rev"`
	StageCount             int      `json:"stage_count"`
	ProofGapsCount         int      `json:"proof_gaps_count"`
	ContainsHypothetical   bool     `json:"contains_hypothetical"`
	ExecutesHypotheticals  bool     `json:"executes_hypotheticals"`
	SavedProgramIsApproval bool     `json:"saved_program_is_approval"`
	SummaryText            string   `json:"summary_text"`
	AdjudicatorBoundary    string   `json:"adjudicator_boundary"`
}

type ProgramAmnionBrief struct {
	Headline                       string                           `json:"headline"`
	StageLineageNarrative          []ProgramStageNarrativeItem      `json:"stage_lineage_narrative"`
	ObservedVsCounterfactualLedger []ProgramCounterfactualLedgerRow `json:"observed_vs_counterfactual_ledger"`
	UnprovenBottleneckAndMFAS      ProgramBottleneckSynthesis       `json:"unproven_bottleneck_and_mfas"`
	ExplicitProofAndCoverageLimits []string                         `json:"explicit_proof_and_coverage_limits"`
	SuggestedIntent                ProgramSuggestedIntent           `json:"suggested_intent"`
	InterpretationBoundary         string                           `json:"interpretation_boundary"`
}

func BuildProgramAmnionBrief(
	res ProgramResult,
	coverage CodebaseCoverageDisclosure,
	metrics QuantitativeMetricsResponse,
	surgical SurgicalTopologyResult,
) ProgramAmnionBrief {
	narrative := make([]ProgramStageNarrativeItem, 0, len(res.Stages))
	ledger := make([]ProgramCounterfactualLedgerRow, 0)

	for _, st := range res.Stages {
		var text string
		switch {
		case st.Counterfactual != nil:
			cf := st.Counterfactual
			pDesc := describePerturbation(cf.Perturbation)
			rebound := len(cf.Delta.SDPCreatedByCascade) > 0
			note := fmt.Sprintf(
				"Hypothetical copy perturbation (%s) changed Beta-0 by %+d (extra splits %+d), Beta-1 by %+d, SCCs by %+d (%+d nodes), net SDP by %+d (-%d eliminated, +%d cascade), and directed reachability by %+d pairs.",
				pDesc,
				cf.Delta.DeltaBeta0,
				cf.Delta.ExtraComponentSplits,
				cf.Delta.DeltaBeta1,
				cf.Delta.DeltaSCCCount,
				cf.Delta.DeltaSCCNodes,
				cf.Delta.DeltaSDPNet,
				len(cf.Delta.SDPEliminated),
				len(cf.Delta.SDPCreatedByCascade),
				cf.Delta.DeltaReachabilityPairs,
			)
			if rebound {
				note += " Rebound SDP cascade detected on isolated copy."
			}
			if cf.Delta.SCCSplitDetected {
				note += " Original SCC fragmented into multiple smaller SCCs."
			}
			ledger = append(ledger, ProgramCounterfactualLedgerRow{
				StageID:                st.ID,
				PerturbationSummary:    pDesc,
				EpistemicClass:         cf.EpistemicClass,
				DeltaBeta0:             cf.Delta.DeltaBeta0,
				ExtraComponentSplits:   cf.Delta.ExtraComponentSplits,
				DeltaBeta1:             cf.Delta.DeltaBeta1,
				DeltaSCCCount:          cf.Delta.DeltaSCCCount,
				DeltaSCCNodes:          cf.Delta.DeltaSCCNodes,
				SCCSplitDetected:       cf.Delta.SCCSplitDetected,
				DeltaSDPNet:            cf.Delta.DeltaSDPNet,
				SDPEliminatedCount:     len(cf.Delta.SDPEliminated),
				SDPCascadeCreatedCount: len(cf.Delta.SDPCreatedByCascade),
				ReboundCascadeDetected: rebound,
				DeltaReachabilityPairs: cf.Delta.DeltaReachabilityPairs,
				TopCBShifts:            append([]CBRedistributionEntry(nil), cf.Delta.CBDirRedistribution...),
				LedgerNote:             note,
			})
			text = fmt.Sprintf(
				"Stage %s [%s, %s] evaluated hypothetical %s on an isolated copy: %d affected modules, delta SCC=%+d, delta SDP=%+d.",
				st.ID, st.TypeNotation, st.EpistemicTag, pDesc, st.ResultCount, cf.Delta.DeltaSCCCount, cf.Delta.DeltaSDPNet,
			)

		case st.DesignSpace != nil:
			ds := st.DesignSpace
			text = fmt.Sprintf(
				"Stage %s [%s, %s] evaluated %d scoped hypothetical structural alternatives from [%s] across [%s]: %d Rank-1 Pareto frontier alternative(s) (%d total fronts). Pareto optimality is strictly relative to selected metrics only.",
				st.ID, st.TypeNotation, st.EpistemicTag, ds.CandidateCount,
				strings.Join(st.DependsOn, ", "),
				strings.Join(ds.SelectedObjectives, ", "),
				len(ds.ParetoFrontierIDs), ds.ParetoFrontCount,
			)

		case st.Surgical != nil:
			text = fmt.Sprintf(
				"Stage %s [%s, %s] ran exact surgical topology over %s: %d articulation points, %d undirected bridges, %d SCCs (%d total MFAS cut edges), yielding %d modules.",
				st.ID, st.TypeNotation, st.EpistemicTag, st.ValueType.Stratum,
				len(st.Surgical.ArticulationResult.ArticulationPoints),
				len(st.Surgical.ArticulationResult.Bridges),
				st.Surgical.MFASResult.SCCCount,
				st.Surgical.MFASResult.TotalCutEdges,
				st.ResultCount,
			)

		case st.Kind == "narrow":
			text = fmt.Sprintf(
				"Stage %s [%s, hypothetical_derived] explicitly narrowed counterfactual output from %s into %d candidate modules.",
				st.ID, st.TypeNotation, strings.Join(st.DependsOn, ", "), st.ResultCount,
			)

		default:
			depSuffix := ""
			if len(st.DependsOn) > 0 {
				depSuffix = " from [" + strings.Join(st.DependsOn, ", ") + "]"
			}
			extra := ""
			if st.InducedMetrics != nil {
				extra = fmt.Sprintf(" (induced V=%d, E_dir=%d, Beta-1=%d, SCCs=%d, SDP=%d)",
					st.InducedMetrics.V, st.InducedMetrics.EDir, st.InducedMetrics.Beta1,
					st.InducedMetrics.SCCsCount, st.InducedMetrics.SDPViolationsCount)
			}
			text = fmt.Sprintf(
				"Stage %s [%s, %s]%s produced %d entities%s.",
				st.ID, st.TypeNotation, st.EpistemicTag, depSuffix, st.ResultCount, extra,
			)
		}

		hl := st.ResultIDs
		if len(hl) > 12 {
			hl = hl[:12]
		}
		narrative = append(narrative, ProgramStageNarrativeItem{
			StageID:           st.ID,
			Label:             st.Label,
			Kind:              st.Kind,
			TypeNotation:      st.TypeNotation,
			EpistemicTag:      st.EpistemicTag,
			DependsOn:         append([]string(nil), st.DependsOn...),
			ResultCount:       st.ResultCount,
			StageResultDigest: st.StageResultDigest,
			Narrative:         text,
			HighlightIDs:      append([]string(nil), hl...),
		})
	}

	zeroCBAPs := make([]string, 0)
	for _, ap := range surgical.ArticulationResult.ArticulationPoints {
		if ap.CBDir == 0 {
			zeroCBAPs = append(zeroCBAPs, ap.ModuleID)
		}
	}
	sort.Strings(zeroCBAPs)

	exactSCCs := 0
	boundedSCCs := 0
	for _, scc := range surgical.MFASResult.SCCs {
		switch scc.SolverProof {
		case MFASProofExactMinimal:
			exactSCCs++
		case MFASProofBoundedUpperBound:
			boundedSCCs++
		}
	}

	var finalStage ProgramStageResult
	if len(res.Stages) > 0 {
		finalStage = res.Stages[len(res.Stages)-1]
	}
	unprovenCount := finalStage.FourRealityBreakdown.ObservedUnproven
	staleCount := finalStage.FourRealityBreakdown.ProvenStale

	synthSummary := fmt.Sprintf(
		"Stratum %s exposes %d articulation points (%d with directed Brandes C_B^dir == 0.0), %d undirected bridges, and %d SCCs (%d exact_minimal MFAS, %d bounded upper-bound, %d total cut edges). Final stage %s contains %d observed_unproven and %d proven_stale modules.",
		res.Stratum,
		len(surgical.ArticulationResult.ArticulationPoints),
		len(zeroCBAPs),
		len(surgical.ArticulationResult.Bridges),
		surgical.MFASResult.SCCCount,
		exactSCCs,
		boundedSCCs,
		surgical.MFASResult.TotalCutEdges,
		finalStage.ID,
		unprovenCount,
		staleCount,
	)

	synthesis := ProgramBottleneckSynthesis{
		ZeroCBDirArticulationIDs: zeroCBAPs,
		TotalArticulationPoints:  len(surgical.ArticulationResult.ArticulationPoints),
		TotalBridges:             len(surgical.ArticulationResult.Bridges),
		TotalSCCs:                surgical.MFASResult.SCCCount,
		ExactMinimalSCCs:         exactSCCs,
		BoundedUpperBoundSCCs:    boundedSCCs,
		TotalMFASCutEdges:        surgical.MFASResult.TotalCutEdges,
		UnprovenFinalStageCount:  unprovenCount,
		StaleFinalStageCount:     staleCount,
		Summary:                  synthSummary,
	}

	limits := []string{
		fmt.Sprintf("Static extraction analyzed %d source files across %d committed tree entries (excluded: %d binary, %d vendor, %d generated). Dynamic runtime dispatch is never inferred.",
			coverage.AnalyzedSourceFiles, coverage.TotalTreeEntries, coverage.ExcludedBinaryFiles, coverage.ExcludedVendorFiles, coverage.ExcludedGeneratedFiles),
	}
	if len(coverage.UnsupportedLanguages) > 0 {
		limits = append(limits, fmt.Sprintf("Unsupported languages excluded from static edge extraction: %s.", strings.Join(coverage.UnsupportedLanguages, ", ")))
	}
	if res.HasCounterfactual {
		limits = append(limits, "Counterfactual and design_space_eval stages execute strictly subtractive perturbations on isolated copies (epistemic_class=hypothetical_structural_perturbation_copy); they never mutate the repository, never imply runtime causality, never prove runtime behavior, and never imply failure probability.")
	}
	for _, st := range res.Stages {
		if st.DesignSpace != nil {
			limits = append(limits, DesignSpaceParetoGuardrail)
			break
		}
	}
	if boundedSCCs > 0 {
		limits = append(limits, fmt.Sprintf("%d SCC(s) exceeded exact MFAS search bounds (|E_SCC| <= %d, k <= %d) and report bounded_upper_bound_not_proven_minimal via deterministic Eades-Lin-Smyth.",
			boundedSCCs, SurgicalMFASExactEdgeLimit, SurgicalMFASDefaultMaxK))
	}
	if metrics.FourReality.UnobservedKnowledgeBoundary.Count > 0 {
		limits = append(limits, fmt.Sprintf("%d module or file boundary items lie inside unobserved_knowledge_boundary and cannot be treated as verified zero-dependency surfaces.",
			metrics.FourReality.UnobservedKnowledgeBoundary.Count))
	}
	limits = append(limits, ProgramAuthorityBoundary)

	scopeIDs := append([]string(nil), finalStage.ResultIDs...)
	if len(scopeIDs) > 32 {
		scopeIDs = scopeIDs[:32]
	}
	shortRev := res.Rev
	if len(shortRev) > 10 {
		shortRev = shortRev[:10]
	}
	shortDigest := res.ProgramDigest
	if len(shortDigest) > 12 {
		shortDigest = shortDigest[:12]
	}
	title := strings.TrimSpace(res.Title)
	if title == "" {
		title = fmt.Sprintf("Review %d-stage analytical program on %s@%s", res.StageCount, res.Repository, shortRev)
	}
	proofGaps := unprovenCount + staleCount
	intentSummary := fmt.Sprintf(
		"Read-only observation brief for program %s (%d stages, final stage %s: %d entities, %d proof gaps) pinned to %s@%s. Any proposed code or architecture change requires independent Decapod intent review and validation.",
		shortDigest, res.StageCount, finalStage.ID, finalStage.ResultCount, proofGaps, res.Repository, shortRev,
	)

	headline := fmt.Sprintf("%d-stage analytical program on %s@%s (%s)", res.StageCount, res.Repository, shortRev, res.Stratum)
	if res.HasCounterfactual {
		headline += " [includes hypothetical perturbation copy]"
	}

	return ProgramAmnionBrief{
		Headline:                       headline,
		StageLineageNarrative:          narrative,
		ObservedVsCounterfactualLedger: ledger,
		UnprovenBottleneckAndMFAS:      synthesis,
		ExplicitProofAndCoverageLimits: limits,
		SuggestedIntent: ProgramSuggestedIntent{
			Title:                  title,
			ScopeIDs:               scopeIDs,
			ProgramDigest:          res.ProgramDigest,
			Rev:                    res.Rev,
			StageCount:             res.StageCount,
			ProofGapsCount:         proofGaps,
			ContainsHypothetical:   res.HasCounterfactual,
			ExecutesHypotheticals:  false,
			SavedProgramIsApproval: false,
			SummaryText:            intentSummary,
			AdjudicatorBoundary:    ProgramAuthorityBoundary,
		},
		InterpretationBoundary: ProgramAuthorityBoundary,
	}
}

func describePerturbation(p CounterfactualPerturbation) string {
	switch p.Op {
	case "omit_edge":
		return fmt.Sprintf("omit_edge(%s -> %s)", p.From, p.To)
	case "isolate_module":
		return fmt.Sprintf("isolate_module(%s)", p.ModuleID)
	case "sever_cut_set":
		parts := make([]string, 0, len(p.Edges))
		for _, e := range p.Edges {
			parts = append(parts, e.From+"->"+e.To)
		}
		return fmt.Sprintf("sever_cut_set([%s])", strings.Join(parts, ", "))
	default:
		return p.Op
	}
}
