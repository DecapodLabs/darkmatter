package snapshot

import (
	"fmt"
	"slices"
	"strings"
)

const ValidationConstellationSchemaVersion = "darkmatter.validation_constellation.v1"

type ProofApplicability string

const (
	ApplicabilityApplicable     ProofApplicability = "applicable"
	ApplicabilityStale          ProofApplicability = "stale"
	ApplicabilityWrongCandidate ProofApplicability = "wrong_candidate"
	ApplicabilityMissingBinding ProofApplicability = "missing_binding"
	ApplicabilityContradicted   ProofApplicability = "contradicted"
	ApplicabilityPending        ProofApplicability = "pending"
	ApplicabilitySkipped        ProofApplicability = "skipped"
	ApplicabilityUnrelated      ProofApplicability = "unrelated"
)

type ProgressionStageName string

const (
	StageRequired     ProgressionStageName = "required"
	StagePlanned      ProgressionStageName = "planned"
	StageRunning      ProgressionStageName = "running"
	StageResult       ProgressionStageName = "result"
	StageProofBinding ProgressionStageName = "proof_binding"
)

type ProgressionStep struct {
	Stage       ProgressionStageName `json:"stage"`
	Status      string               `json:"status"`
	Detail      string               `json:"detail,omitempty"`
	EvidenceRef string               `json:"evidence_ref,omitempty"`
}

type StageEvidenceSummary struct {
	State          string   `json:"state"`
	Summary        string   `json:"summary"`
	RecordIDs      []string `json:"record_ids,omitempty"`
	PolicyRevision string   `json:"policy_revision,omitempty"`
	Custody        string   `json:"custody,omitempty"`
	SourceRef      string   `json:"source_ref,omitempty"`
}

type DecisionEffectProofStages struct {
	Admission        StageEvidenceSummary `json:"admission"`
	Effect           StageEvidenceSummary `json:"effect"`
	Verification     StageEvidenceSummary `json:"verification"`
	IndependentProof StageEvidenceSummary `json:"independent_proof"`
}

type BindingSubject struct {
	Kind           string `json:"kind"`
	ID             string `json:"id"`
	CanonicalID    string `json:"canonical_id,omitempty"`
	Label          string `json:"label"`
	Component      string `json:"component,omitempty"`
	WorktreeID     string `json:"worktree_id,omitempty"`
	WorktreeBranch string `json:"worktree_branch,omitempty"`
}

type BindingCriterion struct {
	ID              string `json:"id"`
	ObligationID    string `json:"obligation_id,omitempty"`
	ObligationTitle string `json:"obligation_title,omitempty"`
	ClaimID         string `json:"claim_id,omitempty"`
	IntentRef       string `json:"intent_ref,omitempty"`
	RiskTier        string `json:"risk_tier,omitempty"`
	Kind            string `json:"kind"`
	Required        bool   `json:"required"`
	Description     string `json:"description,omitempty"`
}

type BindingCandidate struct {
	CandidateSHA    string `json:"candidate_sha,omitempty"`
	TreeSHA         string `json:"tree_sha,omitempty"`
	BaseSHA         string `json:"base_sha,omitempty"`
	ObservedHeadSHA string `json:"observed_head_sha,omitempty"`
	WorktreeRef     string `json:"worktree_ref,omitempty"`
	MatchesHeadSHA  *bool  `json:"matches_head_sha,omitempty"`
	HistoricalHead  bool   `json:"historical_head,omitempty"`
}

type BindingPolicyCustody struct {
	PolicyRevision          string `json:"policy_revision,omitempty"`
	CustodyAgent            string `json:"custody_agent,omitempty"`
	CustodyState            string `json:"custody_state,omitempty"`
	TaskRevision            *int64 `json:"task_revision,omitempty"`
	ObservedTaskRevision    *int64 `json:"observed_task_revision,omitempty"`
	LeaseGeneration         *int64 `json:"lease_generation,omitempty"`
	ObservedLeaseGeneration *int64 `json:"observed_lease_generation,omitempty"`
	RevisionMismatch        bool   `json:"revision_mismatch,omitempty"`
	LeaseMismatch           bool   `json:"lease_mismatch,omitempty"`
	PolicyWindowDays        int64  `json:"policy_window_days,omitempty"`
	PolicyExpired           bool   `json:"policy_expired,omitempty"`
}

type BindingEvidence struct {
	EvidenceID       string `json:"evidence_id,omitempty"`
	RecordKind       string `json:"record_kind"`
	Authority        string `json:"authority,omitempty"`
	Producer         string `json:"producer,omitempty"`
	Surface          string `json:"surface,omitempty"`
	Environment      string `json:"environment,omitempty"`
	AssuranceClass   string `json:"assurance_class,omitempty"`
	CoverageScope    string `json:"coverage_scope,omitempty"`
	ReceiptID        string `json:"receipt_id,omitempty"`
	ReceiptSource    string `json:"receipt_source,omitempty"`
	RecordedStatus   string `json:"recorded_status,omitempty"`
	RecordedAt       string `json:"recorded_at,omitempty"`
	ObservedAt       string `json:"observed_at,omitempty"`
	Freshness        string `json:"freshness"`
	CanonicalBound   bool   `json:"canonical_bound,omitempty"`
	Revoked          bool   `json:"revoked,omitempty"`
	RevokedByEventID string `json:"revoked_by_event_id,omitempty"`
}

type ProofBinding struct {
	ID                  string               `json:"id"`
	Subject             BindingSubject       `json:"subject"`
	Criterion           BindingCriterion     `json:"criterion"`
	Candidate           BindingCandidate     `json:"candidate"`
	PolicyCustody       BindingPolicyCustody `json:"policy_custody"`
	Evidence            BindingEvidence      `json:"evidence"`
	Stage               ProgressionStageName `json:"stage"`
	Progression         []ProgressionStep    `json:"progression"`
	Applicability       ProofApplicability   `json:"applicability"`
	ApplicabilityReason string               `json:"applicability_reason"`
	NonProofReason      string               `json:"non_proof_reason,omitempty"`
	ContradictionIDs    []string             `json:"contradiction_ids,omitempty"`
	SourceAnchor        string               `json:"source_anchor"`
}

type ConstellationGroup struct {
	ID                  string                    `json:"id"`
	GroupKind           string                    `json:"group_kind"`
	Title               string                    `json:"title"`
	IntentRef           string                    `json:"intent_ref,omitempty"`
	RiskTier            string                    `json:"risk_tier,omitempty"`
	Required            bool                      `json:"required"`
	RecordedStatus      string                    `json:"recorded_status,omitempty"`
	ConservativeState   ProofApplicability        `json:"conservative_state"`
	RequiredChecksCount int                       `json:"required_checks_count"`
	OptionalChecksCount int                       `json:"optional_checks_count"`
	ApplicableCount     int                       `json:"applicable_count"`
	Bindings            []ProofBinding            `json:"bindings"`
	Stages              DecisionEffectProofStages `json:"stages"`
	SourceAnchor        string                    `json:"source_anchor"`
}

type SeparatedDomainRecord struct {
	ID             string             `json:"id"`
	RecordKind     string             `json:"record_kind"`
	Title          string             `json:"title"`
	TargetRef      string             `json:"target_ref,omitempty"`
	RecordedStatus string             `json:"recorded_status,omitempty"`
	Applicability  ProofApplicability `json:"applicability"`
	Reason         string             `json:"reason"`
	CandidateSHA   string             `json:"candidate_sha,omitempty"`
	RecordedAt     string             `json:"recorded_at,omitempty"`
	SourceAnchor   string             `json:"source_anchor"`
	Revoked        bool               `json:"revoked,omitempty"`
}

type SeparatedDomains struct {
	Approvals          []SeparatedDomainRecord `json:"approvals"`
	ClaimDefinitions   []SeparatedDomainRecord `json:"claim_definitions"`
	ProofEvents        []SeparatedDomainRecord `json:"proof_events"`
	TaskVerifications  []SeparatedDomainRecord `json:"task_verifications"`
	HealthCache        []SeparatedDomainRecord `json:"health_cache"`
	GovernanceReceipts []SeparatedDomainRecord `json:"governance_receipts"`
	UnrelatedChecks    []SeparatedDomainRecord `json:"unrelated_checks"`
}

type ConstellationContradiction struct {
	ID          string   `json:"id"`
	Kind        string   `json:"kind"`
	SubjectID   string   `json:"subject_id"`
	Summary     string   `json:"summary"`
	EvidenceIDs []string `json:"evidence_ids"`
}

type ConstellationSummary struct {
	ObligationsTotal        int      `json:"obligations_total"`
	ClaimsTotal             int      `json:"claims_total"`
	GroupsTotal             int      `json:"groups_total"`
	BindingsTotal           int      `json:"bindings_total"`
	RequiredTotal           int      `json:"required_total"`
	OptionalTotal           int      `json:"optional_total"`
	Applicable              int      `json:"applicable"`
	Stale                   int      `json:"stale"`
	WrongCandidate          int      `json:"wrong_candidate"`
	MissingBinding          int      `json:"missing_binding"`
	Contradicted            int      `json:"contradicted"`
	Pending                 int      `json:"pending"`
	Skipped                 int      `json:"skipped"`
	Unrelated               int      `json:"unrelated"`
	StageRequired           int      `json:"stage_required"`
	StagePlanned            int      `json:"stage_planned"`
	StageRunning            int      `json:"stage_running"`
	StageResult             int      `json:"stage_result"`
	StageProofBinding       int      `json:"stage_proof_binding"`
	ApprovalsCount          int      `json:"approvals_count"`
	ProofEventsCount        int      `json:"proof_events_count"`
	ClaimsCount             int      `json:"claims_count"`
	TaskVerificationsCount  int      `json:"task_verifications_count"`
	HealthCacheCount        int      `json:"health_cache_count"`
	GovernanceReceiptsCount int      `json:"governance_receipts_count"`
	ContradictionsCount     int      `json:"contradictions_count"`
	MissingRequiredCount    int      `json:"missing_required_count"`
	RevokedCount            int      `json:"revoked_count"`
	HistoricalProofCount    int      `json:"historical_proof_count"`
	ConservativeReadiness   string   `json:"conservative_readiness"`
	ReadinessReasons        []string `json:"readiness_reasons"`
}

type ValidationConstellation struct {
	SchemaVersion   string                       `json:"schema_version"`
	GeneratedAt     string                       `json:"generated_at"`
	ReadOnly        bool                         `json:"read_only"`
	Repository      string                       `json:"repository"`
	CheckoutID      string                       `json:"checkout_id,omitempty"`
	Branch          string                       `json:"branch,omitempty"`
	ObservedHeadSHA string                       `json:"observed_head_sha,omitempty"`
	SourceMode      string                       `json:"source_mode"`
	SourceFreshness string                       `json:"source_freshness"`
	Watermark       string                       `json:"watermark,omitempty"`
	Summary         ConstellationSummary         `json:"summary"`
	Groups          []ConstellationGroup         `json:"groups"`
	Bindings        []ProofBinding               `json:"bindings"`
	Separated       SeparatedDomains             `json:"separated"`
	Contradictions  []ConstellationContradiction `json:"contradictions"`
	Disclosures     []string                     `json:"disclosures,omitempty"`
}

func (c *ValidationConstellation) EnsureNonNilSlices() {
	if c.Groups == nil {
		c.Groups = []ConstellationGroup{}
	}
	for i := range c.Groups {
		if c.Groups[i].Bindings == nil {
			c.Groups[i].Bindings = []ProofBinding{}
		}
	}
	if c.Bindings == nil {
		c.Bindings = []ProofBinding{}
	}
	if c.Separated.Approvals == nil {
		c.Separated.Approvals = []SeparatedDomainRecord{}
	}
	if c.Separated.ClaimDefinitions == nil {
		c.Separated.ClaimDefinitions = []SeparatedDomainRecord{}
	}
	if c.Separated.ProofEvents == nil {
		c.Separated.ProofEvents = []SeparatedDomainRecord{}
	}
	if c.Separated.TaskVerifications == nil {
		c.Separated.TaskVerifications = []SeparatedDomainRecord{}
	}
	if c.Separated.HealthCache == nil {
		c.Separated.HealthCache = []SeparatedDomainRecord{}
	}
	if c.Separated.GovernanceReceipts == nil {
		c.Separated.GovernanceReceipts = []SeparatedDomainRecord{}
	}
	if c.Separated.UnrelatedChecks == nil {
		c.Separated.UnrelatedChecks = []SeparatedDomainRecord{}
	}
	if c.Contradictions == nil {
		c.Contradictions = []ConstellationContradiction{}
	}
	if c.Summary.ReadinessReasons == nil {
		c.Summary.ReadinessReasons = []string{}
	}
}

func (c ValidationConstellation) Filter(applicability, obligationID string) ValidationConstellation {
	appFilter := strings.ToLower(strings.TrimSpace(applicability))
	oblFilter := strings.TrimSpace(obligationID)
	if appFilter == "" && oblFilter == "" {
		c.EnsureNonNilSlices()
		return c
	}
	out := c
	out.Groups = []ConstellationGroup{}
	out.Bindings = []ProofBinding{}
	for _, g := range c.Groups {
		if oblFilter != "" && g.ID != oblFilter {
			continue
		}
		var kept []ProofBinding
		for _, b := range g.Bindings {
			if appFilter != "" && string(b.Applicability) != appFilter {
				continue
			}
			kept = append(kept, b)
		}
		if appFilter != "" && len(kept) == 0 {
			continue
		}
		gc := g
		gc.Bindings = kept
		if gc.Bindings == nil {
			gc.Bindings = []ProofBinding{}
		}
		out.Groups = append(out.Groups, gc)
		out.Bindings = append(out.Bindings, kept...)
	}
	out.EnsureNonNilSlices()
	return out
}

func IsFullGitObjectID(s string) bool {
	n := len(s)
	if n != 40 && n != 64 {
		return false
	}
	for i := 0; i < n; i++ {
		ch := s[i]
		isHex := (ch >= '0' && ch <= '9') || (ch >= 'a' && ch <= 'f') || (ch >= 'A' && ch <= 'F')
		if !isHex {
			return false
		}
	}
	return true
}

func CompareCandidateToHead(candidateSHA, observedHead string) (matches *bool, known bool, historical bool) {
	cand := strings.TrimSpace(candidateSHA)
	head := strings.TrimSpace(observedHead)
	if cand == "" || head == "" {
		return nil, false, false
	}
	if IsFullGitObjectID(head) && !IsFullGitObjectID(cand) {
		return nil, false, false
	}
	if !IsFullGitObjectID(head) && IsFullGitObjectID(cand) {
		return nil, false, false
	}
	m := strings.EqualFold(cand, head)
	return &m, true, !m
}

func ClassifyStatusToken(raw string) string {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "pass", "passed", "verified", "ok", "succeeded", "success", "healthy":
		return "passed"
	case "fail", "failed", "error", "rejected", "denied", "refuted", "broken", "unhealthy":
		return "failed"
	case "skip", "skipped", "omitted", "bypassed", "not_run", "not_executed", "ignored":
		return "skipped"
	case "running", "in_progress", "executing", "in_flight":
		return "running"
	case "planned", "queued", "scheduled", "pending", "awaiting", "open":
		return "pending"
	case "stale", "expired", "outdated", "superseded":
		return "stale"
	case "revoked":
		return "revoked"
	case "approved":
		return "approved"
	default:
		return "unknown"
	}
}

func BuildProgressionSteps(
	required bool,
	stage ProgressionStageName,
	applicability ProofApplicability,
	recordedToken string,
	evidenceRef string,
	reason string,
) []ProgressionStep {
	reqStatus := "satisfied"
	reqDetail := "Required by obligation, claim, or repository proof contract"
	if !required {
		reqStatus = "not_applicable"
		reqDetail = "Optional or advisory check"
	}

	planStatus := "missing"
	planDetail := "No check execution plan recorded"
	runStatus := "missing"
	runDetail := "No execution observed"
	resStatus := "missing"
	resDetail := "No terminal check result recorded"
	bindStatus := "missing"
	bindDetail := reason

	switch stage {
	case StageRequired:
		bindStatus = "missing"
	case StagePlanned:
		planStatus = "satisfied"
		planDetail = "Check declared in proof plan"
		runStatus = "missing"
		bindStatus = "blocked"
	case StageRunning:
		planStatus = "satisfied"
		planDetail = "Check planned"
		runStatus = "active"
		runDetail = "Check currently executing"
		resStatus = "missing"
		bindStatus = "blocked"
	case StageResult:
		planStatus = "satisfied"
		planDetail = "Check planned"
		runStatus = "satisfied"
		runDetail = "Execution recorded"
		switch applicability {
		case ApplicabilitySkipped:
			runStatus = "skipped"
			runDetail = "Execution was skipped"
			resStatus = "skipped"
			resDetail = "Skipped result cannot satisfy required proof"
			bindStatus = "blocked"
		case ApplicabilityContradicted:
			if recordedToken == "failed" {
				resStatus = "failed"
				resDetail = "Execution failed"
			} else {
				resStatus = "contradicted"
				resDetail = "Conflicting execution results exist"
			}
			bindStatus = "contradicted"
		case ApplicabilityWrongCandidate:
			resStatus = "satisfied"
			resDetail = "Execution passed on a different candidate SHA"
			bindStatus = "stale"
		case ApplicabilityStale:
			resStatus = "stale"
			resDetail = "Execution is stale, expired, or mismatched with current custody/revision"
			bindStatus = "stale"
		case ApplicabilityMissingBinding:
			if recordedToken == "passed" {
				resStatus = "satisfied"
				resDetail = "Execution passed without canonical candidate/receipt binding"
			} else {
				resStatus = "missing"
				resDetail = "Execution outcome lacks canonical binding"
			}
			bindStatus = "missing"
		case ApplicabilityUnrelated:
			resStatus = "not_applicable"
			resDetail = "Record is outside proof scope or belongs to a non-proof domain"
			bindStatus = "not_applicable"
		default:
			resStatus = "satisfied"
			resDetail = "Terminal result recorded"
			bindStatus = "blocked"
		}
	case StageProofBinding:
		planStatus = "satisfied"
		planDetail = "Check planned"
		runStatus = "satisfied"
		runDetail = "Execution completed"
		resStatus = "satisfied"
		resDetail = "Passing result recorded"
		if applicability == ApplicabilityApplicable {
			bindStatus = "satisfied"
			bindDetail = "Canonical receipt bound to observed HEAD, policy, and custody"
		} else {
			bindStatus = string(applicability)
		}
	}

	return []ProgressionStep{
		{Stage: StageRequired, Status: reqStatus, Detail: reqDetail},
		{Stage: StagePlanned, Status: planStatus, Detail: planDetail},
		{Stage: StageRunning, Status: runStatus, Detail: runDetail},
		{Stage: StageResult, Status: resStatus, Detail: resDetail, EvidenceRef: evidenceRef},
		{Stage: StageProofBinding, Status: bindStatus, Detail: bindDetail, EvidenceRef: evidenceRef},
	}
}

func ConservativeGroupApplicability(bindings []ProofBinding) ProofApplicability {
	if len(bindings) == 0 {
		return ApplicabilityMissingBinding
	}
	priority := func(a ProofApplicability) int {
		switch a {
		case ApplicabilityContradicted:
			return 0
		case ApplicabilityMissingBinding:
			return 1
		case ApplicabilityWrongCandidate:
			return 2
		case ApplicabilityStale:
			return 3
		case ApplicabilitySkipped:
			return 4
		case ApplicabilityPending:
			return 5
		case ApplicabilityUnrelated:
			return 6
		case ApplicabilityApplicable:
			return 7
		default:
			return 1
		}
	}

	hasRequired := false
	for _, b := range bindings {
		if b.Criterion.Required {
			hasRequired = true
			break
		}
	}
	best := ApplicabilityApplicable
	bestRank := 999
	for _, b := range bindings {
		if hasRequired && !b.Criterion.Required {
			continue
		}
		r := priority(b.Applicability)
		if r < bestRank {
			bestRank = r
			best = b.Applicability
		}
	}
	if bestRank == 999 {
		return ApplicabilityMissingBinding
	}
	return best
}

func ComputeConstellationSummary(c *ValidationConstellation) ConstellationSummary {
	c.EnsureNonNilSlices()
	sum := ConstellationSummary{
		GroupsTotal:             len(c.Groups),
		BindingsTotal:           len(c.Bindings),
		ApprovalsCount:          len(c.Separated.Approvals),
		ProofEventsCount:        len(c.Separated.ProofEvents),
		ClaimsCount:             len(c.Separated.ClaimDefinitions),
		TaskVerificationsCount:  len(c.Separated.TaskVerifications),
		HealthCacheCount:        len(c.Separated.HealthCache),
		GovernanceReceiptsCount: len(c.Separated.GovernanceReceipts),
		ContradictionsCount:     len(c.Contradictions),
		ReadinessReasons:        []string{},
	}

	for _, g := range c.Groups {
		switch g.GroupKind {
		case "obligation":
			sum.ObligationsTotal++
		case "claim":
			sum.ClaimsTotal++
		}
	}

	reqApplicable := 0
	reqContradicted := 0
	reqMissing := 0
	reqWrongCand := 0
	reqStale := 0
	reqSkipped := 0
	reqPending := 0

	for _, b := range c.Bindings {
		if b.Criterion.Required {
			sum.RequiredTotal++
		} else {
			sum.OptionalTotal++
		}
		if b.Evidence.Revoked {
			sum.RevokedCount++
		}
		if b.Candidate.HistoricalHead {
			sum.HistoricalProofCount++
		}
		switch b.Applicability {
		case ApplicabilityApplicable:
			sum.Applicable++
			if b.Criterion.Required {
				reqApplicable++
			}
		case ApplicabilityStale:
			sum.Stale++
			if b.Criterion.Required {
				reqStale++
			}
		case ApplicabilityWrongCandidate:
			sum.WrongCandidate++
			if b.Criterion.Required {
				reqWrongCand++
			}
		case ApplicabilityMissingBinding:
			sum.MissingBinding++
			if b.Criterion.Required {
				reqMissing++
				sum.MissingRequiredCount++
			}
		case ApplicabilityContradicted:
			sum.Contradicted++
			if b.Criterion.Required {
				reqContradicted++
			}
		case ApplicabilityPending:
			sum.Pending++
			if b.Criterion.Required {
				reqPending++
			}
		case ApplicabilitySkipped:
			sum.Skipped++
			if b.Criterion.Required {
				reqSkipped++
			}
		case ApplicabilityUnrelated:
			sum.Unrelated++
		}

		switch b.Stage {
		case StageRequired:
			sum.StageRequired++
		case StagePlanned:
			sum.StagePlanned++
		case StageRunning:
			sum.StageRunning++
		case StageResult:
			sum.StageResult++
		case StageProofBinding:
			sum.StageProofBinding++
		}
	}

	switch {
	case c.SourceFreshness == "disconnected" || c.SourceFreshness == "degraded":
		sum.ConservativeReadiness = "incomplete_observation"
		sum.ReadinessReasons = append(sum.ReadinessReasons, fmt.Sprintf("Source observation freshness is %q; complete current verification cannot be asserted.", c.SourceFreshness))
	case sum.ContradictionsCount > 0 || reqContradicted > 0:
		sum.ConservativeReadiness = "blocked_contradicted"
		sum.ReadinessReasons = append(sum.ReadinessReasons, fmt.Sprintf("%d contradiction(s) or failing proof refutations detected.", max(sum.ContradictionsCount, reqContradicted)))
	case sum.RequiredTotal == 0:
		sum.ConservativeReadiness = "no_required_bindings"
		sum.ReadinessReasons = append(sum.ReadinessReasons, "No required obligations or proof bindings observed in this snapshot.")
	case reqMissing > 0 || reqSkipped > 0:
		sum.ConservativeReadiness = "blocked_missing_proof"
		if reqMissing > 0 {
			sum.ReadinessReasons = append(sum.ReadinessReasons, fmt.Sprintf("%d required check(s) lack canonical current proof bindings.", reqMissing))
		}
		if reqSkipped > 0 {
			sum.ReadinessReasons = append(sum.ReadinessReasons, fmt.Sprintf("%d required check(s) were skipped and cannot satisfy proof.", reqSkipped))
		}
	case reqWrongCand > 0 || reqStale > 0 || c.SourceFreshness == "stale":
		sum.ConservativeReadiness = "stale_head_drift"
		if reqWrongCand > 0 {
			sum.ReadinessReasons = append(sum.ReadinessReasons, fmt.Sprintf("%d required check(s) passed only for a different candidate SHA.", reqWrongCand))
		}
		if reqStale > 0 {
			sum.ReadinessReasons = append(sum.ReadinessReasons, fmt.Sprintf("%d required check(s) are stale, revoked, or custody-mismatched.", reqStale))
		}
		if c.SourceFreshness == "stale" {
			sum.ReadinessReasons = append(sum.ReadinessReasons, "Repository storage changed during observation; refresh before trusting current proof.")
		}
	case reqPending > 0:
		sum.ConservativeReadiness = "pending_checks"
		sum.ReadinessReasons = append(sum.ReadinessReasons, fmt.Sprintf("%d required check(s) are planned or still running.", reqPending))
	case reqApplicable == sum.RequiredTotal && sum.RequiredTotal > 0:
		if c.SourceMode == "fixture" {
			sum.ConservativeReadiness = "incomplete_observation"
			sum.ReadinessReasons = append(sum.ReadinessReasons, "Fixture demonstration data never establishes live repository readiness.")
		} else {
			sum.ConservativeReadiness = "verified_current"
			sum.ReadinessReasons = append(sum.ReadinessReasons, fmt.Sprintf("All %d required proof binding(s) are canonically bound to observed HEAD.", sum.RequiredTotal))
		}
	default:
		sum.ConservativeReadiness = "blocked_missing_proof"
		sum.ReadinessReasons = append(sum.ReadinessReasons, fmt.Sprintf("Only %d of %d required proof binding(s) are currently applicable.", reqApplicable, sum.RequiredTotal))
	}

	if sum.ApprovalsCount > 0 {
		sum.ReadinessReasons = append(sum.ReadinessReasons, fmt.Sprintf("%d approval record(s) kept separate as pre-action admission (never delivery proof).", sum.ApprovalsCount))
	}
	if sum.HealthCacheCount > 0 {
		sum.ReadinessReasons = append(sum.ReadinessReasons, fmt.Sprintf("%d derived health_cache row(s) kept non-authoritative.", sum.HealthCacheCount))
	}

	return sum
}

func BuildValidationConstellation(s *Snapshot) *ValidationConstellation {
	observedHead := strings.TrimSpace(s.Source.HeadCommit)
	if observedHead == "" {
		observedHead = strings.TrimSpace(s.Source.HeadSHA)
	}
	freshness := strings.TrimSpace(s.Source.Freshness)
	if freshness == "" {
		freshness = "disconnected"
	}

	constellation := &ValidationConstellation{
		SchemaVersion:   ValidationConstellationSchemaVersion,
		GeneratedAt:     s.GeneratedAt,
		ReadOnly:        true,
		Repository:      s.Source.Repository,
		CheckoutID:      s.Source.CheckoutID,
		Branch:          s.Source.Branch,
		ObservedHeadSHA: observedHead,
		SourceMode:      s.Source.Mode,
		SourceFreshness: freshness,
		Watermark:       s.Source.Watermark,
	}

	taskByID := make(map[string]*Task, len(s.Tasks))
	for i := range s.Tasks {
		taskByID[s.Tasks[i].ID] = &s.Tasks[i]
	}
	wsByTask := make(map[string]*Workspace, len(s.Workspaces))
	for i := range s.Workspaces {
		w := &s.Workspaces[i]
		if w.TaskID != "" {
			if prev, exists := wsByTask[w.TaskID]; !exists || (w.Status == "active" && prev.Status != "active") {
				wsByTask[w.TaskID] = w
			}
		}
	}

	obligations := make([]*KnowledgeItem, 0, len(s.Knowledge)/2)
	decisionsByTarget := make(map[string][]KnowledgeItem)
	for i := range s.Knowledge {
		k := &s.Knowledge[i]
		switch k.Kind {
		case "obligation":
			obligations = append(obligations, k)
		case "decision":
			decisionsByTarget[k.Provenance] = append(decisionsByTarget[k.Provenance], *k)
		}
	}

	passByTarget := map[string][]string{}
	failByTarget := map[string][]string{}
	for _, p := range s.Proofs {
		if p.Kind != "proof_event" && p.Kind != "task_verification" && p.Kind != "governance_receipt" {
			continue
		}
		tok := ClassifyStatusToken(firstNonEmpty(p.RecordedStatus, p.Status))
		ref := strings.TrimSpace(p.TargetRef)
		if ref == "" {
			continue
		}
		if tok == "passed" {
			passByTarget[ref] = append(passByTarget[ref], p.ID)
		} else if tok == "failed" {
			failByTarget[ref] = append(failByTarget[ref], p.ID)
		}
	}
	contradictedTargets := map[string]string{}
	for target, passIDs := range passByTarget {
		if failIDs := failByTarget[target]; len(failIDs) > 0 {
			cid := "contra:pass_vs_fail:" + target
			contradictedTargets[target] = cid
			evIDs := append(slices.Clone(passIDs), failIDs...)
			slices.Sort(evIDs)
			constellation.Contradictions = append(constellation.Contradictions, ConstellationContradiction{
				ID:          cid,
				Kind:        "pass_vs_fail",
				SubjectID:   target,
				Summary:     fmt.Sprintf("Target %s has both passing (%d) and failing (%d) execution records; never collapsed to green.", target, len(passIDs), len(failIDs)),
				EvidenceIDs: evIDs,
			})
		}
	}

	proofByID := make(map[string]*Proof, len(s.Proofs))
	proofsByTarget := make(map[string][]*Proof, len(s.Proofs))
	approvalsByTarget := make(map[string][]Proof)
	claims := make([]*Proof, 0, len(s.Proofs)/4)
	for i := range s.Proofs {
		p := &s.Proofs[i]
		proofByID[p.ID] = p
		if p.TargetRef != "" {
			proofsByTarget[p.TargetRef] = append(proofsByTarget[p.TargetRef], p)
		}
		sourceAnchor := snapshotProofSourceAnchor(*p)
		switch p.Kind {
		case "approval":
			approvalsByTarget[p.TargetRef] = append(approvalsByTarget[p.TargetRef], *p)
			app := ApplicabilityUnrelated
			reason := "Pre-action human approval grants action admission only; never satisfies delivery proof."
			if p.Revoked {
				app = ApplicabilityStale
				reason = "Approval was revoked and grants neither admission nor proof."
			}
			constellation.Separated.Approvals = append(constellation.Separated.Approvals, SeparatedDomainRecord{
				ID:             p.ID,
				RecordKind:     "approval",
				Title:          p.Summary,
				TargetRef:      p.TargetRef,
				RecordedStatus: firstNonEmpty(p.RecordedStatus, p.Status),
				Applicability:  app,
				Reason:         reason,
				CandidateSHA:   p.CandidateSHA,
				RecordedAt:     p.RecordedAt,
				SourceAnchor:   sourceAnchor,
				Revoked:        p.Revoked,
			})
		case "claim":
			claims = append(claims, p)
			constellation.Separated.ClaimDefinitions = append(constellation.Separated.ClaimDefinitions, SeparatedDomainRecord{
				ID:             p.ID,
				RecordKind:     "claim",
				Title:          p.Summary,
				TargetRef:      p.TargetRef,
				RecordedStatus: firstNonEmpty(p.RecordedStatus, p.Status),
				Applicability:  ApplicabilityUnrelated,
				Reason:         "Claim definition declares an assertion to be proved; it is not execution proof.",
				CandidateSHA:   p.CandidateSHA,
				RecordedAt:     p.RecordedAt,
				SourceAnchor:   sourceAnchor,
			})
			if strings.TrimSpace(p.HealthCacheState) != "" || p.Applicability == "health_cache_only" {
				hcState := firstNonEmpty(p.HealthCacheState, p.RecordedStatus)
				constellation.Separated.HealthCache = append(constellation.Separated.HealthCache, SeparatedDomainRecord{
					ID:             "health_cache:" + strings.TrimPrefix(p.ID, "claim:"),
					RecordKind:     "health_cache",
					Title:          fmt.Sprintf("Derived health_cache for %s (%s)", p.ID, hcState),
					TargetRef:      p.ID,
					RecordedStatus: hcState,
					Applicability:  ApplicabilityUnrelated,
					Reason:         "Derived health_cache is non-authoritative and never overrides proof_events or creates current proof.",
					RecordedAt:     p.RecordedAt,
					SourceAnchor:   "sqlite:health_cache/" + strings.TrimPrefix(p.ID, "claim:"),
				})
			}
		case "health_cache":
			constellation.Separated.HealthCache = append(constellation.Separated.HealthCache, SeparatedDomainRecord{
				ID:             p.ID,
				RecordKind:     "health_cache",
				Title:          p.Summary,
				TargetRef:      p.TargetRef,
				RecordedStatus: firstNonEmpty(p.RecordedStatus, p.Status),
				Applicability:  ApplicabilityUnrelated,
				Reason:         "Derived health_cache is non-authoritative and never creates current proof.",
				RecordedAt:     p.RecordedAt,
				SourceAnchor:   sourceAnchor,
			})
		case "proof_event":
			constellation.Separated.ProofEvents = append(constellation.Separated.ProofEvents, SeparatedDomainRecord{
				ID:             p.ID,
				RecordKind:     "proof_event",
				Title:          p.Summary,
				TargetRef:      p.TargetRef,
				RecordedStatus: firstNonEmpty(p.RecordedStatus, p.Status),
				Applicability:  evaluateSnapshotProofApplicability(*p, observedHead, freshness, contradictedTargets[p.TargetRef] != "", true),
				Reason:         "Immutable proof execution event recorded against target.",
				CandidateSHA:   p.CandidateSHA,
				RecordedAt:     p.RecordedAt,
				SourceAnchor:   sourceAnchor,
				Revoked:        p.Revoked,
			})
		case "task_verification":
			constellation.Separated.TaskVerifications = append(constellation.Separated.TaskVerifications, SeparatedDomainRecord{
				ID:             p.ID,
				RecordKind:     "task_verification",
				Title:          p.Summary,
				TargetRef:      p.TargetRef,
				RecordedStatus: firstNonEmpty(p.RecordedStatus, p.Status),
				Applicability:  evaluateSnapshotProofApplicability(*p, observedHead, freshness, contradictedTargets[p.TargetRef] != "", true),
				Reason:         "Operational task verification record; requires candidate/tree/revision binding to certify current HEAD.",
				CandidateSHA:   p.CandidateSHA,
				RecordedAt:     p.RecordedAt,
				SourceAnchor:   sourceAnchor,
				Revoked:        p.Revoked,
			})
		case "governance_receipt":
			constellation.Separated.GovernanceReceipts = append(constellation.Separated.GovernanceReceipts, SeparatedDomainRecord{
				ID:             p.ID,
				RecordKind:     "governance_receipt",
				Title:          p.Summary,
				TargetRef:      p.TargetRef,
				RecordedStatus: firstNonEmpty(p.RecordedStatus, p.Status),
				Applicability:  evaluateSnapshotProofApplicability(*p, observedHead, freshness, contradictedTargets[p.TargetRef] != "", true),
				Reason:         "Canonical tracked governance validation receipt.",
				CandidateSHA:   p.CandidateSHA,
				RecordedAt:     p.RecordedAt,
				SourceAnchor:   sourceAnchor,
				Revoked:        p.Revoked,
			})
		}
	}

	buildBindingForProof := func(p *Proof, crit BindingCriterion, subj BindingSubject, inScope bool) ProofBinding {
		contraID := contradictedTargets[p.TargetRef]
		if contraID == "" {
			contraID = contradictedTargets[crit.ID]
		}
		hasContra := contraID != ""
		rawStatus := firstNonEmpty(p.RecordedStatus, p.Status)
		token := ClassifyStatusToken(rawStatus)
		app := evaluateSnapshotProofApplicability(*p, observedHead, freshness, hasContra, inScope)

		matches, known, historical := CompareCandidateToHead(p.CandidateSHA, observedHead)
		stage := StageResult
		switch app {
		case ApplicabilityApplicable:
			stage = StageProofBinding
		case ApplicabilityPending:
			if token == "running" {
				stage = StageRunning
			} else {
				stage = StagePlanned
			}
		default:
			stage = StageResult
		}

		reason, nonProofReason := describeSnapshotApplicability(*p, app, observedHead, known, historical)
		fresh := "unknown"
		switch {
		case app == ApplicabilityApplicable:
			fresh = "current"
		case app == ApplicabilityWrongCandidate || historical:
			fresh = "historical"
		case app == ApplicabilityStale:
			fresh = "stale"
		case app == ApplicabilityMissingBinding:
			fresh = "unknown"
		case app == ApplicabilityPending:
			fresh = "unknown"
		}

		sourceAnchor := snapshotProofSourceAnchor(*p)
		receiptSource := firstNonEmpty(p.ReceiptSource, sourceAnchor)
		var contraIDs []string
		if hasContra {
			contraIDs = []string{contraID}
		} else if app == ApplicabilityContradicted && token == "failed" {
			cid := "contra:failed:" + p.ID
			contraIDs = []string{cid}
		}

		custodyAgent := ""
		custodyState := ""
		var obsRev, obsLease *int64
		if t, ok := taskByID[subj.ID]; ok {
			custodyAgent = firstNonEmpty(t.AssignedTo, t.Owner)
			custodyState = t.LeaseState
			r := int64(t.Revision)
			l := int64(t.LeaseGeneration)
			obsRev = &r
			obsLease = &l
			if subj.Component == "" {
				subj.Component = t.Component
			}
		}
		if w, ok := wsByTask[subj.ID]; ok {
			if subj.WorktreeID == "" {
				subj.WorktreeID = w.ID
			}
			if subj.WorktreeBranch == "" {
				subj.WorktreeBranch = w.Branch
			}
			if custodyAgent == "" {
				custodyAgent = w.Owner
			}
		}

		revMismatch := p.TaskRevision != nil && obsRev != nil && *p.TaskRevision != *obsRev
		leaseMismatch := p.LeaseGeneration != nil && obsLease != nil && *p.LeaseGeneration != *obsLease
		if (revMismatch || leaseMismatch) && app == ApplicabilityApplicable {
			app = ApplicabilityStale
			stage = StageResult
			fresh = "stale"
			reason = "Task revision or lease generation fence no longer matches observed task state."
		}

		return ProofBinding{
			ID:        "binding:" + crit.ID + ":" + p.ID,
			Subject:   subj,
			Criterion: crit,
			Candidate: BindingCandidate{
				CandidateSHA:    p.CandidateSHA,
				TreeSHA:         p.TreeSHA,
				BaseSHA:         p.BaseSHA,
				ObservedHeadSHA: observedHead,
				WorktreeRef:     firstNonEmpty(subj.WorktreeBranch, s.Source.Branch),
				MatchesHeadSHA:  matches,
				HistoricalHead:  historical,
			},
			PolicyCustody: BindingPolicyCustody{
				PolicyRevision:          p.PolicyRevision,
				CustodyAgent:            custodyAgent,
				CustodyState:            custodyState,
				TaskRevision:            p.TaskRevision,
				ObservedTaskRevision:    obsRev,
				LeaseGeneration:         p.LeaseGeneration,
				ObservedLeaseGeneration: obsLease,
				RevisionMismatch:        revMismatch,
				LeaseMismatch:           leaseMismatch,
			},
			Evidence: BindingEvidence{
				EvidenceID:       p.ID,
				RecordKind:       p.Kind,
				Authority:        snapshotProofAuthority(p.Kind),
				Producer:         firstNonEmpty(p.Producer, p.AssuranceClass),
				Surface:          firstNonEmpty(p.Environment, p.AssuranceClass),
				Environment:      firstNonEmpty(p.Environment, p.AssuranceClass),
				AssuranceClass:   p.AssuranceClass,
				CoverageScope:    firstNonEmpty(p.CoverageScope, p.TargetRef),
				ReceiptID:        p.ReceiptID,
				ReceiptSource:    receiptSource,
				RecordedStatus:   rawStatus,
				RecordedAt:       p.RecordedAt,
				ObservedAt:       firstNonEmpty(p.ObservedAt, s.GeneratedAt),
				Freshness:        fresh,
				CanonicalBound:   p.CanonicalBound,
				Revoked:          p.Revoked,
				RevokedByEventID: p.RevokedByEventID,
			},
			Stage:               stage,
			Progression:         BuildProgressionSteps(crit.Required, stage, app, token, receiptSource, reason),
			Applicability:       app,
			ApplicabilityReason: reason,
			NonProofReason:      nonProofReason,
			ContradictionIDs:    contraIDs,
			SourceAnchor:        sourceAnchor,
		}
	}

	consumedProofIDs := make(map[string]bool, len(s.Proofs))
	constellation.Groups = make([]ConstellationGroup, 0, len(obligations)+len(claims)+16)

	slices.SortFunc(obligations, func(a, b *KnowledgeItem) int { return strings.Compare(a.ID, b.ID) })
	for _, obl := range obligations {
		grp := ConstellationGroup{
			ID:             obl.ID,
			GroupKind:      "obligation",
			Title:          firstNonEmpty(obl.Title, obl.ID),
			IntentRef:      obl.Provenance,
			Required:       true,
			RecordedStatus: obl.Status,
			Bindings:       []ProofBinding{},
			SourceAnchor:   "sqlite:obligations/" + obl.ID,
		}
		subj := BindingSubject{
			Kind:           "obligation",
			ID:             obl.ID,
			Label:          grp.Title,
			WorktreeBranch: s.Source.Branch,
		}

		if obl.RequiredProofs != nil {
			for _, reqRef := range *obl.RequiredProofs {
				crit := BindingCriterion{
					ID:              obl.ID + ":" + reqRef,
					ObligationID:    obl.ID,
					ObligationTitle: grp.Title,
					IntentRef:       obl.Provenance,
					Kind:            "obligation",
					Required:        true,
					Description:     "Required proof reference: " + reqRef,
				}
				var matched []*Proof
				if p, ok := proofByID[reqRef]; ok && p.Kind != "approval" && p.Kind != "claim" && p.Kind != "health_cache" {
					matched = append(matched, p)
				}
				for _, p := range proofsByTarget[reqRef] {
					if p.Kind == "approval" || p.Kind == "claim" || p.Kind == "health_cache" {
						continue
					}
					if !containsProofPtrID(matched, p.ID) {
						matched = append(matched, p)
					}
				}
				if len(matched) == 0 {
					missingReason := fmt.Sprintf("Declared required proof %q has no canonical execution or receipt record in this snapshot.", reqRef)
					grp.Bindings = append(grp.Bindings, ProofBinding{
						ID:        "binding:missing:" + obl.ID + ":" + reqRef,
						Subject:   subj,
						Criterion: crit,
						Candidate: BindingCandidate{
							ObservedHeadSHA: observedHead,
							WorktreeRef:     s.Source.Branch,
						},
						Evidence: BindingEvidence{
							RecordKind:    "missing_evidence",
							CoverageScope: reqRef,
							ObservedAt:    s.GeneratedAt,
							Freshness:     "missing",
						},
						Stage:               StageRequired,
						Progression:         BuildProgressionSteps(true, StageRequired, ApplicabilityMissingBinding, "unknown", "", missingReason),
						Applicability:       ApplicabilityMissingBinding,
						ApplicabilityReason: missingReason,
						SourceAnchor:        "sqlite:obligations/" + obl.ID,
					})
				} else {
					for _, p := range matched {
						consumedProofIDs[p.ID] = true
						grp.Bindings = append(grp.Bindings, buildBindingForProof(p, crit, subj, true))
					}
				}
			}
		}

		for _, p := range proofsByTarget[obl.ID] {
			if p.Kind == "approval" || p.Kind == "claim" || p.Kind == "health_cache" || consumedProofIDs[p.ID] {
				continue
			}
			consumedProofIDs[p.ID] = true
			crit := BindingCriterion{
				ID:              obl.ID,
				ObligationID:    obl.ID,
				ObligationTitle: grp.Title,
				IntentRef:       obl.Provenance,
				Kind:            "obligation",
				Required:        true,
				Description:     obl.Content,
			}
			grp.Bindings = append(grp.Bindings, buildBindingForProof(p, crit, subj, true))
		}

		if len(grp.Bindings) == 0 {
			missingReason := "Open obligation has no bound proof evidence in this snapshot."
			if obl.RequiredProofs == nil {
				missingReason = "Obligation required_proofs declarations are unavailable and no direct proof bindings were observed."
			}
			crit := BindingCriterion{
				ID:              obl.ID,
				ObligationID:    obl.ID,
				ObligationTitle: grp.Title,
				IntentRef:       obl.Provenance,
				Kind:            "obligation",
				Required:        true,
				Description:     obl.Content,
			}
			grp.Bindings = append(grp.Bindings, ProofBinding{
				ID:        "binding:missing:" + obl.ID,
				Subject:   subj,
				Criterion: crit,
				Candidate: BindingCandidate{ObservedHeadSHA: observedHead, WorktreeRef: s.Source.Branch},
				Evidence:  BindingEvidence{RecordKind: "missing_evidence", ObservedAt: s.GeneratedAt, Freshness: "missing"},
				Stage:     StageRequired,
				Progression: BuildProgressionSteps(
					true, StageRequired, ApplicabilityMissingBinding, "unknown", "", missingReason,
				),
				Applicability:       ApplicabilityMissingBinding,
				ApplicabilityReason: missingReason,
				SourceAnchor:        "sqlite:obligations/" + obl.ID,
			})
		}

		grp.Stages = buildSnapshotStages(obl.ID, obl.Provenance, approvalsByTarget[obl.ID], decisionsByTarget[obl.Provenance], nil, grp.Bindings)
		finalizeGroup(&grp)
		constellation.Groups = append(constellation.Groups, grp)
	}

	slices.SortFunc(claims, func(a, b *Proof) int { return strings.Compare(a.ID, b.ID) })
	for _, cl := range claims {
		rawClaimID := strings.TrimPrefix(cl.ID, "claim:")
		grp := ConstellationGroup{
			ID:             cl.ID,
			GroupKind:      "claim",
			Title:          firstNonEmpty(cl.Summary, cl.ID),
			IntentRef:      cl.TargetRef,
			Required:       true,
			RecordedStatus: firstNonEmpty(cl.RecordedStatus, cl.Status),
			Bindings:       []ProofBinding{},
			SourceAnchor:   snapshotProofSourceAnchor(*cl),
		}
		subj := BindingSubject{
			Kind:           "claim",
			ID:             rawClaimID,
			Label:          grp.Title,
			WorktreeBranch: s.Source.Branch,
		}
		if t, ok := taskByID[cl.TargetRef]; ok {
			subj.Component = t.Component
			if w, ok := wsByTask[t.ID]; ok {
				subj.WorktreeID = w.ID
				subj.WorktreeBranch = w.Branch
			}
		}

		crit := BindingCriterion{
			ID:          cl.ID,
			ClaimID:     rawClaimID,
			IntentRef:   cl.TargetRef,
			Kind:        "claim",
			Required:    true,
			Description: cl.Summary,
		}

		for _, targetKey := range []string{rawClaimID, cl.ID} {
			for _, p := range proofsByTarget[targetKey] {
				if p.ID == cl.ID || p.Kind == "approval" || p.Kind == "claim" || p.Kind == "health_cache" || consumedProofIDs[p.ID] {
					continue
				}
				consumedProofIDs[p.ID] = true
				grp.Bindings = append(grp.Bindings, buildBindingForProof(p, crit, subj, true))
			}
		}

		if len(grp.Bindings) == 0 {
			tok := ClassifyStatusToken(firstNonEmpty(cl.RecordedStatus, cl.Status))
			app := ApplicabilityMissingBinding
			stage := StageRequired
			reason := "Claim definition recorded with no proof_event or canonical validation receipt in this snapshot."
			if tok == "pending" || tok == "running" {
				app = ApplicabilityPending
				stage = StagePlanned
				if tok == "running" {
					stage = StageRunning
				}
				reason = "Claim check is pending or in flight; no terminal proof binding yet."
			}
			grp.Bindings = append(grp.Bindings, ProofBinding{
				ID:        "binding:claim_pending:" + cl.ID,
				Subject:   subj,
				Criterion: crit,
				Candidate: BindingCandidate{
					CandidateSHA:    cl.CandidateSHA,
					ObservedHeadSHA: observedHead,
					WorktreeRef:     subj.WorktreeBranch,
				},
				Evidence: BindingEvidence{
					EvidenceID:     cl.ID,
					RecordKind:     "claim",
					Authority:      "assertion",
					AssuranceClass: cl.AssuranceClass,
					CoverageScope:  firstNonEmpty(cl.CoverageScope, cl.TargetRef),
					RecordedStatus: firstNonEmpty(cl.RecordedStatus, cl.Status),
					RecordedAt:     cl.RecordedAt,
					ObservedAt:     s.GeneratedAt,
					Freshness:      "unknown",
				},
				Stage:               stage,
				Progression:         BuildProgressionSteps(true, stage, app, tok, snapshotProofSourceAnchor(*cl), reason),
				Applicability:       app,
				ApplicabilityReason: reason,
				NonProofReason:      "Claim definitions declare what must be proved and never substitute for execution receipts.",
				SourceAnchor:        snapshotProofSourceAnchor(*cl),
			})
		}

		linkedTask := taskByID[cl.TargetRef]
		grp.Stages = buildSnapshotStages(cl.ID, cl.TargetRef, approvalsByTarget[cl.TargetRef], nil, linkedTask, grp.Bindings)
		finalizeGroup(&grp)
		constellation.Groups = append(constellation.Groups, grp)
	}

	byRemainingTarget := make(map[string][]*Proof, len(s.Proofs)/4)
	var remainingKeys []string
	for i := range s.Proofs {
		p := &s.Proofs[i]
		if consumedProofIDs[p.ID] || p.Kind == "approval" || p.Kind == "claim" || p.Kind == "health_cache" {
			continue
		}
		ref := strings.TrimSpace(p.TargetRef)
		if _, exists := byRemainingTarget[ref]; !exists {
			remainingKeys = append(remainingKeys, ref)
		}
		byRemainingTarget[ref] = append(byRemainingTarget[ref], p)
	}
	slices.Sort(remainingKeys)
	for _, ref := range remainingKeys {
		list := byRemainingTarget[ref]
		t, hasTask := taskByID[ref]
		if !hasTask && ref != "" {

			for _, p := range list {
				subj := BindingSubject{Kind: "unknown", ID: ref, Label: "Out-of-scope target " + ref, WorktreeBranch: s.Source.Branch}
				crit := BindingCriterion{ID: "unrelated:" + p.ID, Kind: "unlinked", Required: false, Description: "Check target is outside observed obligations, claims, and tasks"}
				b := buildBindingForProof(p, crit, subj, false)
				constellation.Bindings = append(constellation.Bindings, b)
				constellation.Separated.UnrelatedChecks = append(constellation.Separated.UnrelatedChecks, SeparatedDomainRecord{
					ID:             p.ID,
					RecordKind:     p.Kind,
					Title:          p.Summary,
					TargetRef:      p.TargetRef,
					RecordedStatus: firstNonEmpty(p.RecordedStatus, p.Status),
					Applicability:  b.Applicability,
					Reason:         b.ApplicabilityReason,
					CandidateSHA:   p.CandidateSHA,
					RecordedAt:     p.RecordedAt,
					SourceAnchor:   b.SourceAnchor,
				})
			}
			continue
		}

		title := ref
		intentRef := ""
		subjKind := "task"
		taskStatus := ""
		taskComponent := ""
		if hasTask {
			title = firstNonEmpty(t.Title, t.ID)
			intentRef = t.IntentAnchor
			taskStatus = t.Status
			taskComponent = t.Component
		} else {
			subjKind = "repository"
			title = "Unscoped repository verification evidence"
		}
		grp := ConstellationGroup{
			ID:             "subject:" + firstNonEmpty(ref, "unscoped"),
			GroupKind:      "task_subject",
			Title:          title,
			IntentRef:      intentRef,
			Required:       hasTask,
			RecordedStatus: taskStatus,
			Bindings:       make([]ProofBinding, 0, len(list)),
			SourceAnchor:   "sqlite:tasks/" + ref,
		}
		subj := BindingSubject{
			Kind:           subjKind,
			ID:             ref,
			Label:          title,
			Component:      taskComponent,
			WorktreeBranch: s.Source.Branch,
		}
		if w, ok := wsByTask[ref]; ok {
			subj.WorktreeID = w.ID
			subj.WorktreeBranch = w.Branch
		}
		for _, p := range list {
			req := hasTask
			if p.Required != nil {
				req = *p.Required
			}
			crit := BindingCriterion{
				ID:          firstNonEmpty(ref, p.ID),
				IntentRef:   intentRef,
				Kind:        "task_verification",
				Required:    req,
				Description: p.Summary,
			}
			grp.Bindings = append(grp.Bindings, buildBindingForProof(p, crit, subj, hasTask))
		}
		grp.Stages = buildSnapshotStages(ref, intentRef, approvalsByTarget[ref], nil, t, grp.Bindings)
		finalizeGroup(&grp)
		constellation.Groups = append(constellation.Groups, grp)
	}

	totalGroupBindings := 0
	for i := range constellation.Groups {
		totalGroupBindings += len(constellation.Groups[i].Bindings)
	}
	if cap(constellation.Bindings) < len(constellation.Bindings)+totalGroupBindings {
		grown := make([]ProofBinding, len(constellation.Bindings), len(constellation.Bindings)+totalGroupBindings)
		copy(grown, constellation.Bindings)
		constellation.Bindings = grown
	}
	for i := range constellation.Groups {
		constellation.Bindings = append(constellation.Bindings, constellation.Groups[i].Bindings...)
	}

	if freshness != "live" {
		constellation.Disclosures = append(constellation.Disclosures,
			fmt.Sprintf("Observation freshness is %q (mode=%q); historical or fixture proof never certifies live readiness.", freshness, s.Source.Mode))
	}
	if len(constellation.Separated.Approvals) > 0 {
		constellation.Disclosures = append(constellation.Disclosures,
			"Approvals represent pre-action authorization and are kept strictly separate from delivery proof.")
	}
	if len(constellation.Separated.HealthCache) > 0 {
		constellation.Disclosures = append(constellation.Disclosures,
			"Derived health_cache entries are non-authoritative projections and never override proof_events.")
	}

	constellation.Summary = ComputeConstellationSummary(constellation)
	constellation.EnsureNonNilSlices()
	return constellation
}

func evaluateSnapshotProofApplicability(p Proof, observedHead, sourceFreshness string, hasContradiction, inScope bool) ProofApplicability {
	if p.Kind == "approval" || p.Kind == "claim" || p.Kind == "health_cache" {
		if p.Revoked {
			return ApplicabilityStale
		}
		return ApplicabilityUnrelated
	}
	if p.Revoked {
		return ApplicabilityStale
	}
	if !inScope {
		return ApplicabilityUnrelated
	}
	raw := firstNonEmpty(p.RecordedStatus, p.Status)
	tok := ClassifyStatusToken(raw)

	if hasContradiction {
		return ApplicabilityContradicted
	}
	switch tok {
	case "skipped":
		return ApplicabilitySkipped
	case "pending", "running":
		return ApplicabilityPending
	case "failed":

		if matches, known, _ := CompareCandidateToHead(p.CandidateSHA, observedHead); known && matches != nil && !*matches {
			return ApplicabilityWrongCandidate
		}
		return ApplicabilityContradicted
	case "stale", "revoked":
		return ApplicabilityStale
	}

	if tok == "passed" {
		if strings.TrimSpace(p.CandidateSHA) == "" || p.CandidateApplicability == "unknown" {
			return ApplicabilityMissingBinding
		}
		matches, known, _ := CompareCandidateToHead(p.CandidateSHA, observedHead)
		if !known || matches == nil {
			return ApplicabilityMissingBinding
		}
		if !*matches {
			return ApplicabilityWrongCandidate
		}
		if sourceFreshness == "stale" || p.Status == "stale" || p.Applicability == "historical_stale_head" {
			return ApplicabilityStale
		}
		if !p.CanonicalBound && strings.TrimSpace(p.ReceiptID) == "" && p.Kind != "governance_receipt" && p.Applicability != "current_verified" {
			return ApplicabilityMissingBinding
		}
		return ApplicabilityApplicable
	}

	return ApplicabilityMissingBinding
}

func describeSnapshotApplicability(p Proof, app ProofApplicability, observedHead string, known, historical bool) (string, string) {
	switch app {
	case ApplicabilityApplicable:
		return fmt.Sprintf("Canonical %s passes and matches observed HEAD %s.", p.Kind, shortDigest(observedHead)), ""
	case ApplicabilityWrongCandidate:
		return fmt.Sprintf("Passing %s is bound to candidate %s, not observed HEAD %s; wrong-SHA green check cannot become current proof.", p.Kind, shortDigest(p.CandidateSHA), shortDigest(observedHead)), ""
	case ApplicabilityStale:
		if p.Revoked {
			return "Evidence or authorization was revoked and is no longer applicable.", ""
		}
		return "Evidence is stale, expired, or custody-mismatched against the current checkout.", ""
	case ApplicabilitySkipped:
		return "Check was skipped; skipped checks are preserved explicitly and never count as proof.", ""
	case ApplicabilityPending:
		return "Check is planned or running; no terminal proof binding exists yet.", ""
	case ApplicabilityContradicted:
		if ClassifyStatusToken(firstNonEmpty(p.RecordedStatus, p.Status)) == "failed" {
			return "Failing check refutes the claim/obligation and blocks current proof.", ""
		}
		return "Contradictory pass/fail evidence exists for this target; preserved without collapsing to green.", ""
	case ApplicabilityUnrelated:
		switch p.Kind {
		case "approval":
			return "Action approval recorded separately from delivery proof.", "Approvals confer pre-action admission only, never delivery proof."
		case "claim":
			return "Claim definition recorded separately from execution proof.", "Claim definitions declare requirements and never self-certify."
		case "health_cache":
			return "Derived health_cache entry recorded separately.", "Derived caches are non-authoritative."
		default:
			return "Check target falls outside observed obligations, claims, and tasks.", "Out-of-scope verifier cannot prove an unrelated obligation."
		}
	default:
		if strings.TrimSpace(p.CandidateSHA) == "" {
			return "Evidence lacks an immutable candidate SHA binding; cannot verify applicability to current HEAD.", ""
		}
		if !known {
			return fmt.Sprintf("Candidate %q cannot be canonically compared against observed HEAD %q.", shortDigest(p.CandidateSHA), shortDigest(observedHead)), ""
		}
		if historical {
			return "Historical evidence does not bind to the current HEAD.", ""
		}
		return "Evidence matches HEAD SHA but lacks canonical receipt readback binding.", ""
	}
}

func buildSnapshotStages(
	subjectID, intentRef string,
	approvals []Proof,
	decisions []KnowledgeItem,
	task *Task,
	bindings []ProofBinding,
) DecisionEffectProofStages {

	admission := StageEvidenceSummary{State: "missing", Summary: "No pre-action approval or decision record observed."}
	if len(approvals) > 0 || len(decisions) > 0 {
		var ids []string
		revoked := false
		for _, a := range approvals {
			ids = append(ids, a.ID)
			if a.Revoked {
				revoked = true
			}
		}
		for _, d := range decisions {
			ids = append(ids, d.ID)
		}
		admission.RecordIDs = ids
		if revoked {
			admission.State = "revoked"
			admission.Summary = "Recorded approval was later revoked; does not authorize current action."
		} else {
			admission.State = "observed"
			admission.Summary = fmt.Sprintf("%d admission record(s) observed (distinct from delivery proof).", len(ids))
		}
	}

	effect := StageEvidenceSummary{State: "missing", Summary: "No terminal execution effect observed."}
	if task != nil {
		effect.Custody = firstNonEmpty(task.AssignedTo, task.Owner)
		effect.RecordIDs = []string{task.ID}
		effect.SourceRef = "sqlite:tasks/" + task.ID
		switch NormalizeTaskStatus(task.Status) {
		case "done", "closed":
			effect.State = "observed"
			effect.Summary = fmt.Sprintf("Task %s reports terminal status %q (requires independent proof).", task.ID, task.Status)
		case "blocked":
			effect.State = "denied"
			effect.Summary = fmt.Sprintf("Task %s is blocked; terminal effect incomplete.", task.ID)
		case "in_progress":
			effect.State = "pending"
			effect.Summary = fmt.Sprintf("Task %s is in progress.", task.ID)
		default:
			effect.State = "missing"
			effect.Summary = fmt.Sprintf("Task %s is open with no completed effect yet.", task.ID)
		}
	} else if len(approvals) > 0 {
		effect.State = "missing"
		effect.Summary = "Permitted action has no observed effect receipt; not complete."
	}

	verification := StageEvidenceSummary{State: "missing", Summary: "No verification execution recorded."}
	var verIDs []string
	hasPassVer, hasFailVer, hasSkipVer, hasPendingVer := false, false, false, false
	for _, b := range bindings {
		if b.Evidence.RecordKind == "missing_evidence" || b.Evidence.RecordKind == "claim" {
			continue
		}
		verIDs = append(verIDs, b.Evidence.EvidenceID)
		tok := ClassifyStatusToken(b.Evidence.RecordedStatus)
		switch tok {
		case "passed":
			hasPassVer = true
		case "failed":
			hasFailVer = true
		case "skipped":
			hasSkipVer = true
		case "pending", "running":
			hasPendingVer = true
		}
	}
	if len(verIDs) > 0 {
		verification.RecordIDs = verIDs
		switch {
		case hasPassVer && hasFailVer:
			verification.State = "contradicted"
			verification.Summary = "Conflicting pass and fail verification assertions recorded."
		case hasFailVer:
			verification.State = "contradicted"
			verification.Summary = "Verification execution failed."
		case hasPassVer:
			verification.State = "observed"
			verification.Summary = fmt.Sprintf("%d passing verification assertion(s) recorded (subject to candidate/receipt applicability).", len(verIDs))
		case hasSkipVer:
			verification.State = "stale"
			verification.Summary = "Recorded check was skipped; cannot prove criterion."
		case hasPendingVer:
			verification.State = "pending"
			verification.Summary = "Verification check is pending or running."
		default:
			verification.State = "observed"
			verification.Summary = fmt.Sprintf("%d verification record(s) observed.", len(verIDs))
		}
	}

	indProof := StageEvidenceSummary{State: "missing", Summary: "No canonically bound current proof for observed HEAD."}
	var applicableIDs []string
	hasHistorical, hasContradicted, hasStale := false, false, false
	for _, b := range bindings {
		switch b.Applicability {
		case ApplicabilityApplicable:
			applicableIDs = append(applicableIDs, b.Evidence.EvidenceID)
			if indProof.SourceRef == "" {
				indProof.SourceRef = b.Evidence.ReceiptSource
			}
			if indProof.PolicyRevision == "" {
				indProof.PolicyRevision = b.PolicyCustody.PolicyRevision
			}
		case ApplicabilityWrongCandidate:
			hasHistorical = true
		case ApplicabilityContradicted:
			hasContradicted = true
		case ApplicabilityStale:
			hasStale = true
		}
	}
	switch {
	case hasContradicted:
		indProof.State = "contradicted"
		indProof.Summary = "Contradicted or failing evidence blocks independent current proof."
	case len(applicableIDs) > 0 && ConservativeGroupApplicability(bindings) == ApplicabilityApplicable:
		indProof.State = "verified_current"
		indProof.RecordIDs = applicableIDs
		indProof.Summary = fmt.Sprintf("%d canonically bound proof receipt(s) verified against current HEAD.", len(applicableIDs))
	case hasHistorical:
		indProof.State = "historical"
		indProof.Summary = "Historical proof exists for a prior candidate SHA; current HEAD remains unproven."
	case hasStale:
		indProof.State = "stale"
		indProof.Summary = "Recorded proof is stale, revoked, or custody-mismatched."
	}

	_ = subjectID
	_ = intentRef
	return DecisionEffectProofStages{
		Admission:        admission,
		Effect:           effect,
		Verification:     verification,
		IndependentProof: indProof,
	}
}

func finalizeGroup(g *ConstellationGroup) {
	reqCount, optCount, appCount := 0, 0, 0
	for _, b := range g.Bindings {
		if b.Criterion.Required {
			reqCount++
		} else {
			optCount++
		}
		if b.Applicability == ApplicabilityApplicable {
			appCount++
		}
	}
	g.RequiredChecksCount = reqCount
	g.OptionalChecksCount = optCount
	g.ApplicableCount = appCount
	g.ConservativeState = ConservativeGroupApplicability(g.Bindings)
}

func snapshotProofSourceAnchor(p Proof) string {
	if strings.TrimSpace(p.ReceiptSource) != "" {
		return p.ReceiptSource
	}
	switch p.Kind {
	case "proof_event":
		return "sqlite:proof_events/" + p.ID
	case "claim":
		return "sqlite:claims/" + strings.TrimPrefix(p.ID, "claim:")
	case "task_verification":
		return "sqlite:task_verification/" + strings.TrimPrefix(p.ID, "verify:")
	case "approval":
		return "sqlite:approvals/" + strings.TrimPrefix(p.ID, "approval:")
	case "health_cache":
		return "sqlite:health_cache/" + p.ID
	case "governance_receipt":
		return "git:.decapod/governance.json#" + p.ID
	default:
		return "snapshot:proof/" + p.ID
	}
}

func snapshotProofAuthority(kind string) string {
	switch kind {
	case "proof_event":
		return "immutable_history"
	case "claim":
		return "assertion"
	case "task_verification", "governance_receipt":
		return "artifact_ref"
	case "approval":
		return "authoritative_operational"
	case "health_cache":
		return "derived_cache"
	default:
		return "assertion"
	}
}

func containsProofPtrID(list []*Proof, id string) bool {
	for _, p := range list {
		if p.ID == id {
			return true
		}
	}
	return false
}

func firstNonEmpty(values ...string) string {
	for _, v := range values {
		if s := strings.TrimSpace(v); s != "" {
			return s
		}
	}
	return ""
}

func shortDigest(sha string) string {
	s := strings.TrimSpace(sha)
	if len(s) > 12 {
		return s[:12]
	}
	if s == "" {
		return "unknown"
	}
	return s
}
