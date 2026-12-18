package scene

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os/exec"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"
)

const ObserveSchemaVersion = "decapod.observe.v1"

const SupervisorySchemaVersion = "decapod.observe-supervisory.v1"

type EpistemicClass string

const (
	EpistemicObservedRecordedFact          EpistemicClass = "observed_recorded_fact"
	EpistemicAgentDeclaredRationale        EpistemicClass = "agent_declared_rationale"
	EpistemicSupportedPotentialConsequence EpistemicClass = "supported_potential_consequence"
	EpistemicUnknown                       EpistemicClass = "unknown"
)

type SupervisoryRelationBasis string

const (
	RelRecordedCausalOrContract SupervisoryRelationBasis = "recorded_causal_or_contract"
	RelStructuralReachability   SupervisoryRelationBasis = "structural_reachability"
	RelAgentDeclared            SupervisoryRelationBasis = "agent_declared"
	RelUnknown                  SupervisoryRelationBasis = "unknown"
)

type BaselineResolutionStatus string

const (
	BaselineResolved     BaselineResolutionStatus = "resolved"
	BaselinePartial      BaselineResolutionStatus = "partial"
	BaselineUnavailable  BaselineResolutionStatus = "unavailable"
	BaselineNotSpecified BaselineResolutionStatus = "not_specified"
)

type HistoryCompleteness string

const (
	HistoryComplete    HistoryCompleteness = "complete"
	HistoryPartial     HistoryCompleteness = "partial"
	HistoryUnavailable HistoryCompleteness = "unavailable"
)

type ProofApplicability string

const (
	ProofProven    ProofApplicability = "proven"
	ProofNotProven ProofApplicability = "not_proven"
	ProofFailed    ProofApplicability = "failed"
	ProofStale     ProofApplicability = "stale"
	ProofUnknown   ProofApplicability = "unknown"
)

type DecisionAuthorityClass string

const (
	DecisionOrdinaryDelegated       DecisionAuthorityClass = "ordinary_delegated"
	DecisionMaterialDelegated       DecisionAuthorityClass = "material_delegated"
	DecisionProposedIntentDeviation DecisionAuthorityClass = "proposed_intent_deviation"
	DecisionReservedAuthority       DecisionAuthorityClass = "reserved_authority"
)

type DecisionDisposition string

const (
	DispositionAcceptedDecision DecisionDisposition = "accepted_decision"
	DispositionSuperseded       DecisionDisposition = "superseded"
	DispositionCorrected        DecisionDisposition = "corrected"
	DispositionProposed         DecisionDisposition = "proposed"
	DispositionRejected         DecisionDisposition = "rejected"
	DispositionRequiresHuman    DecisionDisposition = "requires_human"
	DispositionUnknown          DecisionDisposition = "unknown"
)

type ObligationChangeKind string

const (
	ObligationAdded               ObligationChangeKind = "added"
	ObligationStatusChanged       ObligationChangeKind = "status_changed"
	ObligationEvidenceInvalidated ObligationChangeKind = "evidence_invalidated"
	ObligationUnchanged           ObligationChangeKind = "unchanged"
	ObligationUnknown             ObligationChangeKind = "unknown"
)

type WorkDependencyClass string

const (
	WorkRequiredHumanDecision     WorkDependencyClass = "required_human_decision"
	WorkPolicyRequiredHumanReview WorkDependencyClass = "policy_required_human_review"
	WorkAutonomousWorkInProgress  WorkDependencyClass = "autonomous_work_in_progress"
	WorkVerificationPending       WorkDependencyClass = "verification_pending"
	WorkAutonomousRepairPossible  WorkDependencyClass = "autonomous_repair_possible"
	WorkBlockedOnAdmittedWork     WorkDependencyClass = "blocked_on_admitted_work"
	WorkExternalEffectUnknown     WorkDependencyClass = "external_effect_unknown"
	WorkStaleOrFailedEvidence     WorkDependencyClass = "stale_or_failed_evidence"
	WorkEligibleCompletion        WorkDependencyClass = "eligible_completion"
)

type SupervisoryReentryQuery struct {
	BaselineRef   string `json:"baseline_ref,omitempty"`
	SinceSeq      *uint64 `json:"since_seq,omitempty"`
	SinceRevision string `json:"since_revision,omitempty"`
	TaskID        string `json:"task_id,omitempty"`
	IntentID      string `json:"intent_id,omitempty"`
	ScopeFilter   string `json:"scope_filter,omitempty"`
	Offset        int    `json:"offset,omitempty"`
	Limit         int    `json:"limit,omitempty"`
}

type PaginationMetadata struct {
	Offset   int  `json:"offset"`
	Limit    int  `json:"limit"`
	Total    int  `json:"total"`
	Returned int  `json:"returned"`
	HasMore  bool `json:"has_more"`
}

type BaselineObservationRef struct {
	BaselineRef               string                   `json:"baseline_ref,omitempty"`
	ResolvedBaselineCommit    string                   `json:"resolved_baseline_commit,omitempty"`
	SinceSeq                  *uint64                  `json:"since_seq,omitempty"`
	SinceRevision             string                   `json:"since_revision,omitempty"`
	IsObservationBaselineOnly bool                     `json:"is_observation_baseline_only"`
	ResolutionStatus          BaselineResolutionStatus `json:"resolution_status"`
	Completeness              HistoryCompleteness      `json:"completeness"`
	CompletenessReasons       []string                 `json:"completeness_reasons,omitempty"`
	ObservedMinEventSeq       *uint64                  `json:"observed_min_event_seq,omitempty"`
	ObservedMaxEventSeq       *uint64                  `json:"observed_max_event_seq,omitempty"`
}

type ObligationDeltaRecord struct {
	ObligationID         string                   `json:"obligation_id"`
	IntentRef            string                   `json:"intent_ref"`
	RiskTier             string                   `json:"risk_tier"`
	Status               string                   `json:"status"`
	ChangeKind           ObligationChangeKind     `json:"change_kind"`
	RequiredProofs       []string                 `json:"required_proofs,omitempty"`
	EvidenceApplicability ProofApplicability      `json:"evidence_applicability"`
	EpistemicClass       EpistemicClass           `json:"epistemic_class"`
	RelationBasis        SupervisoryRelationBasis `json:"relation_basis"`
	SourceRef            string                   `json:"source_ref"`
}

type IntentConstraintDelta struct {
	IntentID                    string                  `json:"intent_id,omitempty"`
	OriginatingIntentImmutable  string                  `json:"originating_intent_immutable,omitempty"`
	CurrentRefinedIntent        string                  `json:"current_refined_intent,omitempty"`
	OriginatingRequestPreserved bool                    `json:"originating_request_preserved"`
	BaselineInstructionRevision string                  `json:"baseline_instruction_revision,omitempty"`
	CurrentInstructionRevision  string                  `json:"current_instruction_revision,omitempty"`
	IntentChanged               *bool                   `json:"intent_changed,omitempty"`
	AcceptedConstraintsAdded    []string                `json:"accepted_constraints_added,omitempty"`
	AcceptedConstraintsRemoved  []string                `json:"accepted_constraints_removed,omitempty"`
	ObligationsDelta            []ObligationDeltaRecord `json:"obligations_delta,omitempty"`
}

type MaterialDecisionDelta struct {
	DecisionID            string                   `json:"decision_id"`
	DecisionClass         DecisionAuthorityClass   `json:"decision_class"`
	Disposition           DecisionDisposition      `json:"disposition"`
	AcceptedDecision      string                   `json:"accepted_decision"`
	Superseded            bool                     `json:"superseded"`
	SupersededBy          string                   `json:"superseded_by,omitempty"`
	Corrected             bool                     `json:"corrected"`
	StatedRationale       string                   `json:"stated_rationale,omitempty"`
	ObservedEffect        string                   `json:"observed_effect,omitempty"`
	AffectedObligations   []string                 `json:"affected_obligations,omitempty"`
	EvidenceApplicability ProofApplicability       `json:"evidence_applicability"`
	EpistemicClass        EpistemicClass           `json:"epistemic_class"`
	RelationBasis         SupervisoryRelationBasis `json:"relation_basis"`
	Actor                 string                   `json:"actor"`
	RevisionOrSeq         string                   `json:"revision_or_seq,omitempty"`
	SourceRefs            []string                 `json:"source_refs,omitempty"`
	KnownUnknowns         []string                 `json:"known_unknowns,omitempty"`
}

type AssumptionDeltaRecord struct {
	AssumptionID         string                   `json:"assumption_id"`
	Statement            string                   `json:"statement"`
	Status               string                   `json:"status"`
	ChangedSinceBaseline *bool                    `json:"changed_since_baseline,omitempty"`
	SupersededBy         string                   `json:"superseded_by,omitempty"`
	AffectedObligations  []string                 `json:"affected_obligations,omitempty"`
	AffectedEvidenceRefs []string                 `json:"affected_evidence_refs,omitempty"`
	EpistemicClass       EpistemicClass           `json:"epistemic_class"`
	RelationBasis        SupervisoryRelationBasis `json:"relation_basis"`
	SourceRef            string                   `json:"source_ref"`
}

type ProofApplicabilityDelta struct {
	SubjectKind           string              `json:"subject_kind"`
	SubjectID             string              `json:"subject_id"`
	ClaimID               string              `json:"claim_id,omitempty"`
	PreviousApplicability *ProofApplicability `json:"previous_applicability,omitempty"`
	CurrentApplicability  ProofApplicability  `json:"current_applicability"`
	InvalidatedOrStale    bool                `json:"invalidated_or_stale"`
	Reason                string              `json:"reason"`
	EvidenceRef           string              `json:"evidence_ref"`
	BoundCommit           string              `json:"bound_commit,omitempty"`
	CurrentHead           string              `json:"current_head,omitempty"`
}

type AssumptionProofDelta struct {
	AssumptionChanges []AssumptionDeltaRecord   `json:"assumption_changes,omitempty"`
	ProofChanges      []ProofApplicabilityDelta `json:"proof_changes,omitempty"`
}

type DecisionOptionConsequence struct {
	Option           string         `json:"option"`
	KnownConsequence string         `json:"known_consequence"`
	EpistemicClass   EpistemicClass `json:"epistemic_class"`
}

type ActionableHumanDependency struct {
	DependencyID           string                      `json:"dependency_id"`
	Class                  WorkDependencyClass         `json:"class"`
	SubjectKind            string                      `json:"subject_kind"`
	SubjectID              string                      `json:"subject_id"`
	SubjectRevision        string                      `json:"subject_revision"`
	Scope                  string                      `json:"scope"`
	DecisionQuestion       string                      `json:"decision_question"`
	WhyAgentCannotSettle   string                      `json:"why_agent_cannot_settle"`
	OptionsAndConsequences []DecisionOptionConsequence `json:"options_and_consequences,omitempty"`
	RequiredAuthority      string                      `json:"required_authority"`
	ExpiresAt              string                      `json:"expires_at,omitempty"`
	Freshness              string                      `json:"freshness"`
	PermittedContinuation  string                      `json:"permitted_continuation"`
	AdmissibleDependency   bool                        `json:"admissible_dependency"`
	EvidenceRefs           []string                    `json:"evidence_refs,omitempty"`
	EpistemicClass         EpistemicClass              `json:"epistemic_class"`
}

type NonHumanWorkSummary struct {
	AutonomousInProgressCount    int `json:"autonomous_in_progress_count"`
	VerificationPendingCount     int `json:"verification_pending_count"`
	AutonomousRepairPossibleCount int `json:"autonomous_repair_possible_count"`
	BlockedOnAdmittedWorkCount   int `json:"blocked_on_admitted_work_count"`
	StaleOrFailedEvidenceCount   int `json:"stale_or_failed_evidence_count"`
	ExternalEffectUnknownCount   int `json:"external_effect_unknown_count"`
	EligibleCompletionCount      int `json:"eligible_completion_count"`
	SuppressedRoutineAdminCount  int `json:"suppressed_routine_admin_count"`
	DeduplicatedCount            int `json:"deduplicated_count"`
}

type SupervisoryStatement struct {
	Code           string                   `json:"code"`
	Summary        string                   `json:"summary"`
	SourceRef      string                   `json:"source_ref"`
	RelationBasis  SupervisoryRelationBasis `json:"relation_basis"`
	EpistemicClass EpistemicClass           `json:"epistemic_class"`
}

type SupervisoryEpistemicSummary struct {
	ObservedRecordedFacts          []SupervisoryStatement `json:"observed_recorded_facts,omitempty"`
	AgentDeclaredRationales        []SupervisoryStatement `json:"agent_declared_rationales,omitempty"`
	SupportedPotentialConsequences []SupervisoryStatement `json:"supported_potential_consequences,omitempty"`
	Unknowns                       []SupervisoryStatement `json:"unknowns,omitempty"`
}

type SupervisoryReentryProjection struct {
	SchemaVersion                        string                      `json:"schema_version"`
	ProjectionSchemaVersion              string                      `json:"projection_schema_version"`
	ReadOnly                             bool                        `json:"read_only"`
	Authoritative                        bool                        `json:"authoritative"`
	NoFabricatedCausalLinks              bool                        `json:"no_fabricated_causal_links"`
	NoHumanCLIInstructions               bool                        `json:"no_human_cli_instructions"`
	Snapshot                             json.RawMessage             `json:"snapshot,omitempty"`
	Baseline                             BaselineObservationRef      `json:"baseline"`
	IntentConstraintDelta                IntentConstraintDelta       `json:"intent_constraint_delta"`
	MaterialDecisions                    []MaterialDecisionDelta     `json:"material_decisions"`
	MaterialDecisionsPagination          PaginationMetadata          `json:"material_decisions_pagination"`
	AssumptionProofDelta                 AssumptionProofDelta        `json:"assumption_proof_delta"`
	ActionableHumanDependencies          []ActionableHumanDependency `json:"actionable_human_dependencies"`
	ActionableHumanDependenciesPagination PaginationMetadata         `json:"actionable_human_dependencies_pagination"`
	NonHumanWorkSummary                  NonHumanWorkSummary         `json:"non_human_work_summary"`
	EpistemicSummary                     SupervisoryEpistemicSummary `json:"epistemic_summary"`
}

type SupervisorySpecimenMarker struct {
	CanonicalID       string         `json:"canonical_id"`
	MarkerKind        string         `json:"marker_kind"`
	RequiresHuman     bool           `json:"requires_human"`
	Summary           string         `json:"summary"`
	KernelReferenceID string         `json:"kernel_reference_id"`
	EpistemicClass    EpistemicClass `json:"epistemic_class"`
}

type SupervisoryEnvelope struct {
	ContractVersion string                        `json:"contract_version"`
	Availability    string                        `json:"availability"`
	ReadOnly        bool                          `json:"read_only"`
	RepoScope       string                        `json:"repo_scope"`
	Notice          string                        `json:"notice,omitempty"`
	Projection      SupervisoryReentryProjection  `json:"projection"`
	SpecimenMarkers []SupervisorySpecimenMarker   `json:"specimen_markers"`
}

var safeSupervisoryArgPattern = regexp.MustCompile(`^[a-zA-Z0-9._:/@^~-]{1,256}$`)

func ParseSupervisoryProjection(raw []byte) (SupervisoryReentryProjection, error) {
	trimmed := bytes.TrimSpace(raw)
	if len(trimmed) == 0 {
		return SupervisoryReentryProjection{}, errors.New("empty supervisory projection payload")
	}

	var proj SupervisoryReentryProjection
	if err := json.Unmarshal(trimmed, &proj); err == nil &&
		proj.SchemaVersion == ObserveSchemaVersion &&
		proj.ProjectionSchemaVersion == SupervisorySchemaVersion {
		return validateSupervisoryProjection(proj)
	}

	var env map[string]json.RawMessage
	if err := json.Unmarshal(trimmed, &env); err != nil {
		return SupervisoryReentryProjection{}, fmt.Errorf("invalid supervisory JSON: %w", err)
	}
	for _, key := range []string{"result", "data", "projection"} {
		if inner, ok := env[key]; ok && len(inner) > 0 {
			var nested SupervisoryReentryProjection
			if err := json.Unmarshal(inner, &nested); err == nil &&
				nested.SchemaVersion == ObserveSchemaVersion &&
				nested.ProjectionSchemaVersion == SupervisorySchemaVersion {
				return validateSupervisoryProjection(nested)
			}
		}
	}
	return SupervisoryReentryProjection{}, fmt.Errorf("unsupported supervisory schema/projection version (expected schema_version=%s, projection_schema_version=%s)", ObserveSchemaVersion, SupervisorySchemaVersion)
}

func validateSupervisoryProjection(p SupervisoryReentryProjection) (SupervisoryReentryProjection, error) {
	if p.SchemaVersion != ObserveSchemaVersion {
		return SupervisoryReentryProjection{}, fmt.Errorf("unexpected schema_version %q (expected %s)", p.SchemaVersion, ObserveSchemaVersion)
	}
	if p.ProjectionSchemaVersion != SupervisorySchemaVersion {
		return SupervisoryReentryProjection{}, fmt.Errorf("unexpected projection_schema_version %q (expected %s)", p.ProjectionSchemaVersion, SupervisorySchemaVersion)
	}
	if !p.ReadOnly {
		return SupervisoryReentryProjection{}, errors.New("supervisory projection must declare read_only=true")
	}
	if !p.Baseline.IsObservationBaselineOnly {
		return SupervisoryReentryProjection{}, errors.New("supervisory baseline must declare is_observation_baseline_only=true")
	}
	if p.MaterialDecisions == nil {
		p.MaterialDecisions = []MaterialDecisionDelta{}
	}
	if p.ActionableHumanDependencies == nil {
		p.ActionableHumanDependencies = []ActionableHumanDependency{}
	}
	return p, nil
}

func UnavailableSupervisoryEnvelope(repoScope, availability, reason string, q SupervisoryReentryQuery) SupervisoryEnvelope {
	if availability != "unsupported_decapod_release" && availability != "unavailable" {
		availability = "unavailable"
	}
	code := "supervisory_projection_unavailable"
	if availability == "unsupported_decapod_release" {
		code = "unsupported_decapod_release"
	}
	proj := SupervisoryReentryProjection{
		SchemaVersion:           ObserveSchemaVersion,
		ProjectionSchemaVersion: SupervisorySchemaVersion,
		ReadOnly:                true,
		Authoritative:           false,
		NoFabricatedCausalLinks: true,
		NoHumanCLIInstructions:  true,
		Baseline: BaselineObservationRef{
			BaselineRef:               strings.TrimSpace(q.BaselineRef),
			SinceSeq:                  q.SinceSeq,
			SinceRevision:             strings.TrimSpace(q.SinceRevision),
			IsObservationBaselineOnly: true,
			ResolutionStatus:          BaselineUnavailable,
			Completeness:              HistoryUnavailable,
			CompletenessReasons:       []string{reason},
		},
		MaterialDecisions:           []MaterialDecisionDelta{},
		ActionableHumanDependencies: []ActionableHumanDependency{},
		EpistemicSummary: SupervisoryEpistemicSummary{
			Unknowns: []SupervisoryStatement{
				{
					Code:           code,
					Summary:        reason,
					SourceRef:      "decapod:observe.supervisory",
					RelationBasis:  RelUnknown,
					EpistemicClass: EpistemicUnknown,
				},
			},
		},
	}
	return SupervisoryEnvelope{
		ContractVersion: SupervisorySchemaVersion,
		Availability:    availability,
		ReadOnly:        true,
		RepoScope:       repoScope,
		Notice:          reason,
		Projection:      proj,
		SpecimenMarkers: []SupervisorySpecimenMarker{},
	}
}

func FetchSupervisoryProjection(ctx context.Context, decapodBinary, repoRoot, repoScope string, q SupervisoryReentryQuery) SupervisoryEnvelope {
	bin := strings.TrimSpace(decapodBinary)
	if bin == "" {
		return UnavailableSupervisoryEnvelope(
			repoScope,
			"unavailable",
			"No verified Decapod runtime binary is configured for observe.supervisory; Darkmatter will not fabricate governance deltas.",
			q,
		)
	}

	args := []string{"observe", "supervisory", "--format", "json"}
	if s := strings.TrimSpace(q.BaselineRef); s != "" {
		if !safeSupervisoryArgPattern.MatchString(s) || strings.HasPrefix(s, "-") || strings.Contains(s, "..") {
			return UnavailableSupervisoryEnvelope(repoScope, "unavailable", "Invalid baseline_ref parameter rejected before kernel invocation.", q)
		}
		args = append(args, "--baseline-ref", s)
	}
	if q.SinceSeq != nil {
		args = append(args, "--since-seq", strconv.FormatUint(*q.SinceSeq, 10))
	}
	if s := strings.TrimSpace(q.SinceRevision); s != "" {
		if !safeSupervisoryArgPattern.MatchString(s) || strings.HasPrefix(s, "-") {
			return UnavailableSupervisoryEnvelope(repoScope, "unavailable", "Invalid since_revision parameter rejected before kernel invocation.", q)
		}
		args = append(args, "--since-revision", s)
	}
	if s := strings.TrimSpace(q.TaskID); s != "" && safeSupervisoryArgPattern.MatchString(s) {
		args = append(args, "--task-id", s)
	}
	if s := strings.TrimSpace(q.IntentID); s != "" && safeSupervisoryArgPattern.MatchString(s) {
		args = append(args, "--intent-id", s)
	}
	if s := strings.TrimSpace(q.ScopeFilter); s != "" && safeSupervisoryArgPattern.MatchString(s) {
		args = append(args, "--scope-filter", s)
	}
	if q.Offset > 0 {
		args = append(args, "--offset", strconv.Itoa(q.Offset))
	}
	if q.Limit > 0 {
		lim := q.Limit
		if lim > 256 {
			lim = 256
		}
		args = append(args, "--limit", strconv.Itoa(lim))
	}

	runCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	cmd := exec.CommandContext(runCtx, bin, args...)
	cmd.Dir = repoRoot
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	err := cmd.Run()
	if err != nil {
		errText := strings.ToLower(stderr.String() + " " + stdout.String() + " " + err.Error())
		if strings.Contains(errText, "unrecognized subcommand") ||
			strings.Contains(errText, "unknown subcommand") ||
			strings.Contains(errText, "unknown operation") ||
			strings.Contains(errText, "unsupported") {
			return UnavailableSupervisoryEnvelope(
				repoScope,
				"unsupported_decapod_release",
				"Installed Decapod release does not expose canonical observe.supervisory (decapod.observe-supervisory.v1); upgrade Decapod runtime rather than duplicating governance rules in Darkmatter.",
				q,
			)
		}
		return UnavailableSupervisoryEnvelope(
			repoScope,
			"unavailable",
			"Unable to obtain canonical decapod.observe-supervisory.v1 projection from Decapod runtime.",
			q,
		)
	}

	proj, parseErr := ParseSupervisoryProjection(stdout.Bytes())
	if parseErr != nil {
		return UnavailableSupervisoryEnvelope(
			repoScope,
			"unsupported_decapod_release",
			fmt.Sprintf("Decapod runtime returned incompatible supervisory projection (%v).", parseErr),
			q,
		)
	}

	return SupervisoryEnvelope{
		ContractVersion: SupervisorySchemaVersion,
		Availability:    "available",
		ReadOnly:        true,
		RepoScope:       repoScope,
		Projection:      proj,
		SpecimenMarkers: []SupervisorySpecimenMarker{},
	}
}

func ProjectSupervisoryOntoScene(s Scene, proj SupervisoryReentryProjection) []SupervisorySpecimenMarker {
	byKindID := make(map[string]string, len(s.Entities))
	for _, e := range s.Entities {
		byKindID[strings.ToLower(e.Key.Kind)+"::"+e.Key.ID] = e.CanonicalID
	}
	resolve := func(kind, id string) string {
		k := strings.ToLower(strings.TrimSpace(kind))
		if k == "todo" {
			k = "task"
		}
		if cid, ok := byKindID[k+"::"+strings.TrimSpace(id)]; ok {
			return cid
		}
		return ""
	}

	var markers []SupervisorySpecimenMarker
	seen := map[string]bool{}
	addMarker := func(m SupervisorySpecimenMarker) {
		if m.CanonicalID == "" {
			return
		}
		key := m.CanonicalID + "|" + m.MarkerKind + "|" + m.KernelReferenceID
		if seen[key] {
			return
		}
		seen[key] = true
		markers = append(markers, m)
	}

	for _, dep := range proj.ActionableHumanDependencies {
		cid := resolve(dep.SubjectKind, dep.SubjectID)
		if cid == "" {
			continue
		}
		addMarker(SupervisorySpecimenMarker{
			CanonicalID:       cid,
			MarkerKind:        "actionable_human_dependency",
			RequiresHuman:     dep.AdmissibleDependency,
			Summary:           dep.DecisionQuestion,
			KernelReferenceID: dep.DependencyID,
			EpistemicClass:    dep.EpistemicClass,
		})
	}
	for _, pc := range proj.AssumptionProofDelta.ProofChanges {
		if !pc.InvalidatedOrStale && pc.CurrentApplicability != ProofFailed {
			continue
		}
		cid := resolve(pc.SubjectKind, pc.SubjectID)
		if cid == "" && pc.ClaimID != "" {
			cid = resolve("claim", pc.ClaimID)
		}
		if cid == "" {
			cid = resolve("task_verification", pc.SubjectID)
		}
		addMarker(SupervisorySpecimenMarker{
			CanonicalID:       cid,
			MarkerKind:        "invalidated_proof",
			RequiresHuman:     false,
			Summary:           pc.Reason,
			KernelReferenceID: pc.EvidenceRef,
			EpistemicClass:    EpistemicObservedRecordedFact,
		})
	}
	for _, dec := range proj.MaterialDecisions {
		cid := resolve("decision", dec.DecisionID)
		addMarker(SupervisorySpecimenMarker{
			CanonicalID:       cid,
			MarkerKind:        "material_decision",
			RequiresHuman:     dec.Disposition == DispositionRequiresHuman,
			Summary:           dec.AcceptedDecision,
			KernelReferenceID: dec.DecisionID,
			EpistemicClass:    dec.EpistemicClass,
		})
	}
	for _, ob := range proj.IntentConstraintDelta.ObligationsDelta {
		if ob.ChangeKind == ObligationUnchanged {
			continue
		}
		cid := resolve("obligation", ob.ObligationID)
		addMarker(SupervisorySpecimenMarker{
			CanonicalID:       cid,
			MarkerKind:        "obligation_delta",
			RequiresHuman:     false,
			Summary:           fmt.Sprintf("Obligation %s: %s (%s)", ob.ObligationID, ob.ChangeKind, ob.Status),
			KernelReferenceID: ob.ObligationID,
			EpistemicClass:    ob.EpistemicClass,
		})
	}

	sort.Slice(markers, func(i, j int) bool {
		if markers[i].CanonicalID != markers[j].CanonicalID {
			return markers[i].CanonicalID < markers[j].CanonicalID
		}
		return markers[i].KernelReferenceID < markers[j].KernelReferenceID
	})
	return markers
}

func FixtureSupervisoryEnvelope(fixScene Scene) SupervisoryEnvelope {
	changed := false
	prevProven := ProofProven
	minSeq := uint64(1)
	maxSeq := uint64(2)
	proj := SupervisoryReentryProjection{
		SchemaVersion:           ObserveSchemaVersion,
		ProjectionSchemaVersion: SupervisorySchemaVersion,
		ReadOnly:                true,
		Authoritative:           false,
		NoFabricatedCausalLinks: true,
		NoHumanCLIInstructions:  true,
		Baseline: BaselineObservationRef{
			BaselineRef:               "fixture-baseline-11112222",
			ResolvedBaselineCommit:    "1111222233334444",
			IsObservationBaselineOnly: true,
			ResolutionStatus:          BaselineResolved,
			Completeness:              HistoryComplete,
			ObservedMinEventSeq:       &minSeq,
			ObservedMaxEventSeq:       &maxSeq,
		},
		IntentConstraintDelta: IntentConstraintDelta{
			IntentID:                    "intent:fixture-morphogenesis-58",
			OriginatingIntentImmutable:  "Observe repository architecture and surface irreducible human decisions without CLI noise.",
			CurrentRefinedIntent:        "Observe repository architecture and surface irreducible human decisions without CLI noise.",
			OriginatingRequestPreserved: true,
			IntentChanged:               &changed,
			ObligationsDelta: []ObligationDeltaRecord{
				{
					ObligationID:          "OB-58",
					IntentRef:             "intent:fixture-morphogenesis-58",
					RiskTier:              "high",
					Status:                "open",
					ChangeKind:            ObligationEvidenceInvalidated,
					RequiredProofs:        []string{"C-auth-boundary"},
					EvidenceApplicability: ProofStale,
					EpistemicClass:        EpistemicObservedRecordedFact,
					RelationBasis:         RelRecordedCausalOrContract,
					SourceRef:             "sqlite:obligations/OB-58",
				},
			},
		},
		MaterialDecisions: []MaterialDecisionDelta{
			{
				DecisionID:            "DEC-zero-cdn",
				DecisionClass:         DecisionMaterialDelegated,
				Disposition:           DispositionAcceptedDecision,
				AcceptedDecision:      "Zero-CDN browser bundle policy",
				Superseded:            false,
				Corrected:             false,
				StatedRationale:       "Local-first deterministic specimens must run offline with strict CSP.",
				ObservedEffect:        "Embedded zero-CDN specimen bundle verified.",
				AffectedObligations:   []string{"OB-58"},
				EvidenceApplicability: ProofProven,
				EpistemicClass:        EpistemicObservedRecordedFact,
				RelationBasis:         RelRecordedCausalOrContract,
				Actor:                 "human-lead",
				SourceRefs:            []string{"sqlite:decisions/DEC-zero-cdn"},
			},
		},
		MaterialDecisionsPagination: PaginationMetadata{Offset: 0, Limit: 64, Total: 1, Returned: 1, HasMore: false},
		AssumptionProofDelta: AssumptionProofDelta{
			ProofChanges: []ProofApplicabilityDelta{
				{
					SubjectKind:           "task",
					SubjectID:             "T-scene",
					PreviousApplicability: &prevProven,
					CurrentApplicability:  ProofStale,
					InvalidatedOrStale:    true,
					Reason:                "Candidate SHA 11112222 differs from observed HEAD 9999aaaa",
					EvidenceRef:           "sqlite:task_verification/T-scene",
					BoundCommit:           "1111222233334444",
					CurrentHead:           fixScene.Source.ObservedHeadSHA,
				},
			},
		},
		ActionableHumanDependencies: []ActionableHumanDependency{
			{
				DependencyID:         "dep:fixture:release-policy",
				Class:                WorkPolicyRequiredHumanReview,
				SubjectKind:          "task",
				SubjectID:            "T-scene",
				SubjectRevision:      fixScene.Source.ObservedHeadSHA,
				Scope:                "release_signing_boundary",
				DecisionQuestion:     "Approve updated signing boundary scope for release candidate?",
				WhyAgentCannotSettle: "Release signing boundary expansion requires reserved human policy authority.",
				OptionsAndConsequences: []DecisionOptionConsequence{
					{Option: "Keep current boundary", KnownConsequence: "Autonomous work continues inside existing scope.", EpistemicClass: EpistemicObservedRecordedFact},
					{Option: "Expand boundary", KnownConsequence: "Requires fresh verification across release zone.", EpistemicClass: EpistemicSupportedPotentialConsequence},
				},
				RequiredAuthority:     "repository_maintainer",
				Freshness:             "current",
				PermittedContinuation: "Autonomous verification on unaffected tasks may continue while awaiting review.",
				AdmissibleDependency:  true,
				EvidenceRefs:          []string{"sqlite:tasks/T-scene", "sqlite:risk_zones/RZ-release"},
				EpistemicClass:        EpistemicObservedRecordedFact,
			},
		},
		ActionableHumanDependenciesPagination: PaginationMetadata{Offset: 0, Limit: 64, Total: 1, Returned: 1, HasMore: false},
		NonHumanWorkSummary: NonHumanWorkSummary{
			AutonomousInProgressCount:    1,
			VerificationPendingCount:     1,
			StaleOrFailedEvidenceCount:   1,
			SuppressedRoutineAdminCount:  2,
		},
		EpistemicSummary: SupervisoryEpistemicSummary{
			ObservedRecordedFacts: []SupervisoryStatement{
				{
					Code:           "proof_candidate_mismatch",
					Summary:        "Recorded verification for T-scene targets prior candidate 11112222 instead of HEAD 9999aaaa.",
					SourceRef:      "sqlite:task_verification/T-scene",
					RelationBasis:  RelRecordedCausalOrContract,
					EpistemicClass: EpistemicObservedRecordedFact,
				},
			},
			AgentDeclaredRationales: []SupervisoryStatement{
				{
					Code:           "decision_rationale",
					Summary:        "Local-first deterministic specimens must run offline with strict CSP.",
					SourceRef:      "sqlite:decisions/DEC-zero-cdn",
					RelationBasis:  RelAgentDeclared,
					EpistemicClass: EpistemicAgentDeclaredRationale,
				},
			},
			SupportedPotentialConsequences: []SupervisoryStatement{
				{
					Code:           "downstream_obligation_reverify",
					Summary:        "Obligation OB-58 requires fresh candidate-bound verification before completion.",
					SourceRef:      "sqlite:obligations/OB-58",
					RelationBasis:  RelStructuralReachability,
					EpistemicClass: EpistemicSupportedPotentialConsequence,
				},
			},
			Unknowns: []SupervisoryStatement{
				{
					Code:           "stale_health_cache",
					Summary:        "Derived health_cache disagrees with latest proof_events for claim C-auth-boundary.",
					SourceRef:      "sqlite:health_cache/C-auth-boundary",
					RelationBasis:  RelUnknown,
					EpistemicClass: EpistemicUnknown,
				},
			},
		},
	}

	return SupervisoryEnvelope{
		ContractVersion: SupervisorySchemaVersion,
		Availability:    "fixture",
		ReadOnly:        true,
		RepoScope:       fixScene.Source.RepoScope,
		Notice:          "FIXTURE: illustrative decapod.observe-supervisory.v1 projection aligned with FixtureScene.",
		Projection:      proj,
		SpecimenMarkers: ProjectSupervisoryOntoScene(fixScene, proj),
	}
}
