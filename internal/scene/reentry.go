package scene

import "fmt"

type SupervisoryDisplayPosture struct {
	Posture                   string   `json:"posture"`
	ActionableHumanCount      int      `json:"actionable_human_count"`
	InvalidatedProofCount     int      `json:"invalidated_proof_count"`
	MaterialDecisionCount     int      `json:"material_decision_count"`
	UnknownCount              int      `json:"unknown_count"`
	BaselineIsObservationOnly bool     `json:"baseline_is_observation_only"`
	Completeness              string   `json:"completeness"`
	StructuralReasons         []string `json:"structural_reasons"`
}

func DeriveSupervisoryDisplayPosture(proj SupervisoryReentryProjection) SupervisoryDisplayPosture {
	admissibleHuman := 0
	for _, dep := range proj.ActionableHumanDependencies {
		if dep.AdmissibleDependency {
			admissibleHuman++
		}
	}
	invalidatedProofs := 0
	for _, pc := range proj.AssumptionProofDelta.ProofChanges {
		if pc.InvalidatedOrStale || pc.CurrentApplicability == ProofFailed {
			invalidatedProofs++
		}
	}
	materialDecisions := len(proj.MaterialDecisions)
	unknowns := len(proj.EpistemicSummary.Unknowns)
	completeness := string(proj.Baseline.Completeness)
	if completeness == "" {
		completeness = string(HistoryUnavailable)
	}

	out := SupervisoryDisplayPosture{
		ActionableHumanCount:      admissibleHuman,
		InvalidatedProofCount:     invalidatedProofs,
		MaterialDecisionCount:     materialDecisions,
		UnknownCount:              unknowns,
		BaselineIsObservationOnly: proj.Baseline.IsObservationBaselineOnly,
		Completeness:              completeness,
		StructuralReasons:         []string{},
	}

	if proj.Baseline.Completeness == HistoryUnavailable || proj.Baseline.ResolutionStatus == BaselineUnavailable {
		out.Posture = "incomplete_observation"
		out.StructuralReasons = append(out.StructuralReasons, "Canonical Decapod supervisory baseline is unavailable; Darkmatter fails closed without fabricating an empty delta.")
		return out
	}

	if admissibleHuman > 0 || invalidatedProofs > 0 {
		out.Posture = "actionable_exception"
		if admissibleHuman > 0 {
			out.StructuralReasons = append(out.StructuralReasons, fmt.Sprintf("Decapod kernel surfaced %d admissible actionable human dependency item(s).", admissibleHuman))
		}
		if invalidatedProofs > 0 {
			out.StructuralReasons = append(out.StructuralReasons, fmt.Sprintf("Decapod kernel surfaced %d stale, failed, or invalidated proof applicability change(s).", invalidatedProofs))
		}
		if proj.Baseline.Completeness == HistoryPartial {
			out.StructuralReasons = append(out.StructuralReasons, "Baseline history is partial; additional unexamined records may exist.")
		}
		return out
	}

	if proj.Baseline.Completeness == HistoryPartial {
		out.Posture = "incomplete_observation"
		out.StructuralReasons = append(out.StructuralReasons, "Canonical Decapod supervisory history is partial; cannot certify quiet complete coverage.")
		return out
	}

	hasQuietChanges := materialDecisions > 0 ||
		len(proj.IntentConstraintDelta.AcceptedConstraintsAdded) > 0 ||
		len(proj.IntentConstraintDelta.AcceptedConstraintsRemoved) > 0 ||
		len(proj.IntentConstraintDelta.ObligationsDelta) > 0 ||
		len(proj.AssumptionProofDelta.AssumptionChanges) > 0 ||
		len(proj.EpistemicSummary.ObservedRecordedFacts) > 0 ||
		proj.NonHumanWorkSummary.EligibleCompletionCount > 0

	if hasQuietChanges {
		out.Posture = "quiet_verified_evolution"
		out.StructuralReasons = append(out.StructuralReasons, "Zero admissible human dependencies and zero invalidated proofs across complete Decapod supervisory observation.")
		return out
	}

	out.Posture = "no_material_change"
	out.StructuralReasons = append(out.StructuralReasons, "No material supervisory delta reported by Decapod between baseline and current observation.")
	return out
}

func isEntityActionable(e SceneEntity) bool {
	switch e.EpistemicState {
	case "contradictory", "revoked", "expired", "stale", "failed", "mismatched_fence", "orphaned", "unresolved":
		return true
	}
	if e.InCycle {
		return true
	}
	for _, f := range e.EpistemicFlags {
		switch f {
		case "contradictory", "revoked", "expired", "candidate_sha_mismatch", "task_revision_mismatch", "lease_fence_mismatch", "mismatched_fence", "validation_failed", "in_cycle":
			return true
		}
	}
	return false
}

func fmtInt64Ptr(p *int64) string {
	if p == nil {
		return "none"
	}
	return fmt.Sprintf("%d", *p)
}
