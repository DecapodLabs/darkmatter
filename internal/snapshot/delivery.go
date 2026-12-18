package snapshot

import (
	"fmt"
	"path"
	"slices"
	"strings"
)

const ProspectiveDeliverySchema = "darkmatter.prospective_delivery.v1"

const (
	DeliveryStatusNoPR                       = "no_pr"
	DeliveryStatusPlanOnly                   = "plan_only"
	DeliveryStatusPROpened                   = "pr_opened"
	DeliveryStatusHeadChangedAfterValidation = "head_changed_after_validation"
	DeliveryStatusBaseMoved                  = "base_moved"
	DeliveryStatusPRSuperseded               = "pr_superseded"
	DeliveryStatusScopeDrift                 = "scope_drift"

	DriftFlagUncommittedWorkOmitted = "uncommitted_work_omitted"
)

type ProspectiveDeliveryProjection struct {
	SchemaVersion          string                      `json:"schema_version"`
	Observation            DeliveryObservation         `json:"observation"`
	DeliveryStatus         string                      `json:"delivery_status"`
	DeliveryStatusLabel    string                      `json:"delivery_status_label"`
	DriftFlags             []string                    `json:"drift_flags"`
	UncommittedWorkOmitted bool                        `json:"uncommitted_work_omitted"`
	Baseline               DeliveryBaseline            `json:"baseline"`
	Workspace              DeliveryWorkspace           `json:"workspace"`
	Validation             *DeliveryValidationState    `json:"validation,omitempty"`
	RecordedPRPlan         *RecordedPRPlan             `json:"recorded_pr_plan,omitempty"`
	PublishedPR            *PublishedPR                `json:"published_pr,omitempty"`
	SupersededPRs          []SupersededPRRef           `json:"superseded_prs,omitempty"`
	ScopeComparison        *DeliveryScopeComparison    `json:"scope_comparison,omitempty"`
	CapsuleSequence        []DeliveryCapsuleStep       `json:"capsule_sequence"`
	UnclassifiedChanges    DeliveryUnclassifiedChanges `json:"unclassified_changes"`
	RemainingObligations   []DeliveryObligation        `json:"remaining_obligations"`
	RequiredEvidence       []DeliveryEvidenceItem      `json:"required_evidence"`
	Exceptions             []DeliveryException         `json:"exceptions"`
	AuditDetail            DeliveryAuditDetail         `json:"audit_detail"`
	UncertaintyDisclosures []string                    `json:"uncertainty_disclosures"`
}

type DeliveryObservation struct {
	Repository   string `json:"repository"`
	CheckoutID   string `json:"checkout_id,omitempty"`
	Branch       string `json:"branch,omitempty"`
	ObservedHead string `json:"observed_head,omitempty"`
	Watermark    string `json:"watermark"`
	ObservedAt   string `json:"observed_at"`
	Freshness    string `json:"freshness"`
	ReadOnly     bool   `json:"read_only"`
	Provenance   string `json:"provenance"`
}

type DeliveryBaseline struct {
	TargetBaseRef   string `json:"target_base_ref,omitempty"`
	AcceptedBaseSHA string `json:"accepted_base_sha,omitempty"`
	RecordedBaseSHA string `json:"recorded_base_sha,omitempty"`
	MergeBaseSHA    string `json:"merge_base_sha,omitempty"`
	BaseMoved       bool   `json:"base_moved"`
	Provenance      string `json:"provenance"`
}

type DeliveryWorkspace struct {
	Branch             string              `json:"branch,omitempty"`
	HeadSHA            string              `json:"head_sha,omitempty"`
	TreeSHA            string              `json:"tree_sha,omitempty"`
	ActiveWorkspaceIDs []string            `json:"active_workspace_ids"`
	CommittedFileCount int                 `json:"committed_file_count"`
	UncommittedFiles   []DeliveryAuditFile `json:"uncommitted_files"`
	UncommittedCount   int                 `json:"uncommitted_count"`
	Provenance         string              `json:"provenance"`
}

type DeliveryValidationState struct {
	ReceiptID                string `json:"receipt_id,omitempty"`
	Status                   string `json:"status"`
	CandidateSHA             string `json:"candidate_sha,omitempty"`
	BaseSHA                  string `json:"base_sha,omitempty"`
	TreeSHA                  string `json:"tree_sha,omitempty"`
	RecordedAt               string `json:"recorded_at,omitempty"`
	ApplicableToObservedHead bool   `json:"applicable_to_observed_head"`
	ApplicableToPublishedPR  bool   `json:"applicable_to_published_pr"`
	Provenance               string `json:"provenance"`
	Disclosure               string `json:"disclosure"`
}

type RecordedPRPlan struct {
	PlanID            string   `json:"plan_id,omitempty"`
	Title             string   `json:"title"`
	Intent            string   `json:"intent,omitempty"`
	State             string   `json:"state,omitempty"`
	Authority         string   `json:"authority"`
	IsPublished       bool     `json:"is_published"`
	TargetBaseRef     string   `json:"target_base_ref,omitempty"`
	PlannedBaseSHA    string   `json:"planned_base_sha,omitempty"`
	PlannedScopePaths []string `json:"planned_scope_paths"`
	TodoIDs           []string `json:"todo_ids"`
	ProofHooks        []string `json:"proof_hooks"`
	UpdatedAt         string   `json:"updated_at,omitempty"`
	Provenance        string   `json:"provenance"`
	Disclosure        string   `json:"disclosure"`
}

type PublishedPR struct {
	Number             int      `json:"number,omitempty"`
	URL                string   `json:"url,omitempty"`
	Title              string   `json:"title,omitempty"`
	State              string   `json:"state"`
	Authority          string   `json:"authority"`
	HeadRef            string   `json:"head_ref,omitempty"`
	HeadSHA            string   `json:"head_sha,omitempty"`
	BaseRef            string   `json:"base_ref,omitempty"`
	BaseSHA            string   `json:"base_sha,omitempty"`
	IncludedFiles      []string `json:"included_files"`
	IncludedCommits    []string `json:"included_commits"`
	SupersededByPR     string   `json:"superseded_by_pr,omitempty"`
	SupersededByBranch string   `json:"superseded_by_branch,omitempty"`
	ObservedAt         string   `json:"observed_at,omitempty"`
	Provenance         string   `json:"provenance"`
	Freshness          string   `json:"freshness"`
}

type SupersededPRRef struct {
	Number             int    `json:"number,omitempty"`
	URL                string `json:"url,omitempty"`
	HeadRef            string `json:"head_ref,omitempty"`
	HeadSHA            string `json:"head_sha,omitempty"`
	SupersededByPR     string `json:"superseded_by_pr,omitempty"`
	SupersededByBranch string `json:"superseded_by_branch,omitempty"`
	Reason             string `json:"reason,omitempty"`
	Provenance         string `json:"provenance"`
}

type DeliveryScopeComparison struct {
	PlannedFiles            []string `json:"planned_files"`
	ObservedWorkspaceFiles  []string `json:"observed_workspace_files"`
	PublishedPRFiles        []string `json:"published_pr_files"`
	AddedOutsidePlan        []string `json:"added_outside_plan"`
	MissingFromPR           []string `json:"missing_from_pr"`
	OmittedUncommittedFiles []string `json:"omitted_uncommitted_files"`
	HasScopeDrift           bool     `json:"has_scope_drift"`
	Provenance              string   `json:"provenance"`
}

type DeliveryCapsuleStep struct {
	Order                  int                   `json:"order"`
	CapsuleID              string                `json:"capsule_id"`
	Title                  string                `json:"title"`
	IntentAnchor           string                `json:"intent_anchor,omitempty"`
	State                  string                `json:"state"`
	RecordedCaptions       []string              `json:"recorded_captions,omitempty"`
	Summary                string                `json:"summary"`
	Components             []string              `json:"components"`
	TaskIDs                []string              `json:"task_ids"`
	ObligationIDs          []string              `json:"obligation_ids"`
	RemainingObligationIDs []string              `json:"remaining_obligation_ids"`
	ProofIDs               []string              `json:"proof_ids"`
	MissingEvidenceRefs    []string              `json:"missing_evidence_refs"`
	WorkspaceIDs           []string              `json:"workspace_ids"`
	AuditCommits           []DeliveryAuditCommit `json:"audit_commits,omitempty"`
	AuditFiles             []DeliveryAuditFile   `json:"audit_files,omitempty"`
	Provenance             string                `json:"provenance"`
	Freshness              string                `json:"freshness"`
}

type DeliveryUnclassifiedChanges struct {
	EventIDs   []string              `json:"event_ids"`
	ProofIDs   []string              `json:"proof_ids"`
	Files      []DeliveryAuditFile   `json:"files"`
	Commits    []DeliveryAuditCommit `json:"commits"`
	TotalCount int                   `json:"total_count"`
	Disclosure string                `json:"disclosure"`
}

type DeliveryObligation struct {
	ID                string   `json:"id"`
	Title             string   `json:"title"`
	Status            string   `json:"status"`
	CapsuleID         string   `json:"capsule_id,omitempty"`
	Provenance        string   `json:"provenance"`
	RequiredProofRefs []string `json:"required_proof_refs"`
	MissingProofRefs  []string `json:"missing_proof_refs"`
	ObservedProofIDs  []string `json:"observed_proof_ids"`
	Coverage          string   `json:"coverage"`
}

type DeliveryEvidenceItem struct {
	ID                     string `json:"id"`
	Label                  string `json:"label"`
	SourceKind             string `json:"source_kind"`
	Status                 string `json:"status"`
	RecordedStatus         string `json:"recorded_status,omitempty"`
	CandidateSHA           string `json:"candidate_sha,omitempty"`
	CandidateApplicability string `json:"candidate_applicability,omitempty"`
	TargetRef              string `json:"target_ref,omitempty"`
	CapsuleID              string `json:"capsule_id,omitempty"`
	ObligationID           string `json:"obligation_id,omitempty"`
	Provenance             string `json:"provenance"`
	Disclosure             string `json:"disclosure"`
}

type DeliveryException struct {
	ID                  string   `json:"id"`
	Code                string   `json:"code"`
	Severity            string   `json:"severity"`
	Title               string   `json:"title"`
	Detail              string   `json:"detail"`
	RequiresHumanAction bool     `json:"requires_human_action"`
	Provenance          string   `json:"provenance"`
	SourceRefs          []string `json:"source_refs"`
}

type DeliveryAuditCommit struct {
	SHA          string   `json:"sha"`
	ShortSHA     string   `json:"short_sha"`
	Subject      string   `json:"subject"`
	Timestamp    string   `json:"timestamp,omitempty"`
	FilesChanged int      `json:"files_changed,omitempty"`
	CapsuleIDs   []string `json:"capsule_ids,omitempty"`
	Reason       string   `json:"reason,omitempty"`
}

type DeliveryAuditFile struct {
	Path          string   `json:"path"`
	Status        string   `json:"status"`
	Component     string   `json:"component,omitempty"`
	Uncommitted   bool     `json:"uncommitted,omitempty"`
	OmittedFromPR bool     `json:"omitted_from_pr,omitempty"`
	CapsuleIDs    []string `json:"capsule_ids,omitempty"`
	Reason        string   `json:"reason,omitempty"`
}

type DeliveryAuditDetail struct {
	BaseSHA      string                `json:"base_sha,omitempty"`
	MergeBaseSHA string                `json:"merge_base_sha,omitempty"`
	HeadSHA      string                `json:"head_sha,omitempty"`
	DiffRange    string                `json:"diff_range,omitempty"`
	Commits      []DeliveryAuditCommit `json:"commits"`
	Files        []DeliveryAuditFile   `json:"files"`
	Provenance   string                `json:"provenance"`
	Note         string                `json:"note"`
}

type DeliveryWorkspaceObservation struct {
	TargetBaseRef    string
	AcceptedBaseSHA  string
	RecordedBaseSHA  string
	MergeBaseSHA     string
	BaselineProv     string
	Branch           string
	HeadSHA          string
	TreeSHA          string
	WorkspaceProv    string
	RecordedPRPlan   *RecordedPRPlan
	PublishedPR      *PublishedPR
	SupersededPRs    []SupersededPRRef
	Validation       *DeliveryValidationState
	CommittedCommits []DeliveryAuditCommit
	CommittedFiles   []DeliveryAuditFile
	UncommittedFiles []DeliveryAuditFile
	Disclosures      []string
}

func DeliveryStatusDisplayLabel(status string) string {
	switch status {
	case DeliveryStatusNoPR:
		return "No PR exists"
	case DeliveryStatusPlanOnly:
		return "Recorded plan only (unpublished)"
	case DeliveryStatusPROpened:
		return "PR opened (aligned)"
	case DeliveryStatusHeadChangedAfterValidation:
		return "Drift: Head changed after validation"
	case DeliveryStatusBaseMoved:
		return "Drift: Base moved"
	case DeliveryStatusPRSuperseded:
		return "Drift: PR superseded"
	case DeliveryStatusScopeDrift:
		return "Drift: Scope diverged from plan"
	default:
		return "Unknown delivery posture"
	}
}

func BuildProspectiveDeliveryProjection(s *Snapshot, obs *DeliveryWorkspaceObservation) *ProspectiveDeliveryProjection {
	if s == nil {
		return nil
	}
	if s.Capsules == nil {
		s.BuildEvolutionCapsules()
	}

	observedHead := s.Source.HeadCommit
	if observedHead == "" {
		observedHead = s.Source.HeadSHA
	}
	if obs != nil && obs.HeadSHA != "" && observedHead == "" {
		observedHead = obs.HeadSHA
	}
	branch := s.Source.Branch
	if branch == "" && obs != nil {
		branch = obs.Branch
	}
	freshness := s.Source.Freshness
	if s.Source.Replayed && s.Source.CapturedFreshness != "" {
		freshness = s.Source.CapturedFreshness
	}

	var plan *RecordedPRPlan
	var pubPR *PublishedPR
	var superseded []SupersededPRRef
	var validation *DeliveryValidationState
	var committedCommits []DeliveryAuditCommit
	var committedFiles []DeliveryAuditFile
	var uncommittedFiles []DeliveryAuditFile
	var disclosures []string

	baseline := DeliveryBaseline{
		Provenance: "snapshot:source",
	}
	if s.Source.FixtureBaseline != nil {
		baseline.TargetBaseRef = s.Source.FixtureBaseline.Ref
		baseline.AcceptedBaseSHA = s.Source.FixtureBaseline.Commit
		baseline.RecordedBaseSHA = s.Source.FixtureBaseline.Commit
		baseline.Provenance = "snapshot:fixture_baseline"
	}

	wsProv := "snapshot:source"
	treeSHA := ""
	if obs != nil {
		if obs.TargetBaseRef != "" {
			baseline.TargetBaseRef = obs.TargetBaseRef
		}
		if obs.AcceptedBaseSHA != "" {
			baseline.AcceptedBaseSHA = obs.AcceptedBaseSHA
		}
		if obs.RecordedBaseSHA != "" {
			baseline.RecordedBaseSHA = obs.RecordedBaseSHA
		}
		if obs.MergeBaseSHA != "" {
			baseline.MergeBaseSHA = obs.MergeBaseSHA
		}
		if obs.BaselineProv != "" {
			baseline.Provenance = obs.BaselineProv
		}
		if obs.TreeSHA != "" {
			treeSHA = obs.TreeSHA
		}
		if obs.WorkspaceProv != "" {
			wsProv = obs.WorkspaceProv
		}
		if obs.RecordedPRPlan != nil {
			cp := normalizeRecordedPlan(*obs.RecordedPRPlan)
			if cp.PlannedBaseSHA != "" && baseline.RecordedBaseSHA == "" {
				baseline.RecordedBaseSHA = cp.PlannedBaseSHA
			}
			if cp.TargetBaseRef != "" && baseline.TargetBaseRef == "" {
				baseline.TargetBaseRef = cp.TargetBaseRef
			}
			plan = &cp
		}
		if obs.PublishedPR != nil {
			cp := normalizePublishedPR(*obs.PublishedPR, freshness)
			pubPR = &cp
		}
		if len(obs.SupersededPRs) > 0 {
			superseded = slices.Clone(obs.SupersededPRs)
			slices.SortFunc(superseded, func(a, b SupersededPRRef) int {
				if a.Number != b.Number {
					return a.Number - b.Number
				}
				return strings.Compare(a.HeadSHA, b.HeadSHA)
			})
		}
		if obs.Validation != nil {
			cp := *obs.Validation
			validation = &cp
		}
		committedCommits = normalizeAuditCommits(obs.CommittedCommits)
		committedFiles = normalizeAuditFiles(obs.CommittedFiles, false)
		uncommittedFiles = normalizeAuditFiles(obs.UncommittedFiles, true)
		for _, d := range obs.Disclosures {
			if trimmed := strings.TrimSpace(d); trimmed != "" {
				disclosures = append(disclosures, trimmed)
			}
		}
	}

	if validation == nil {
		validation = deriveValidationFromProofs(s.Proofs)
	}
	if validation != nil && validation.BaseSHA != "" && baseline.RecordedBaseSHA == "" {
		baseline.RecordedBaseSHA = validation.BaseSHA
	}

	var activeWSIDs []string
	for _, w := range s.Workspaces {
		if w.Status == "active" && w.ID != "" {
			activeWSIDs = append(activeWSIDs, w.ID)
		}
	}
	activeWSIDs = sortedCapsuleRefs(activeWSIDs)

	for i := range uncommittedFiles {
		uncommittedFiles[i].Uncommitted = true
		uncommittedFiles[i].OmittedFromPR = true
	}

	baseMoved := false
	if baseline.AcceptedBaseSHA != "" {
		if baseline.RecordedBaseSHA != "" && !sameGitSHA(baseline.AcceptedBaseSHA, baseline.RecordedBaseSHA) {
			baseMoved = true
		}
		if pubPR != nil && pubPR.BaseSHA != "" && !sameGitSHA(baseline.AcceptedBaseSHA, pubPR.BaseSHA) {
			baseMoved = true
		}
		if validation != nil && validation.BaseSHA != "" && !sameGitSHA(baseline.AcceptedBaseSHA, validation.BaseSHA) {
			baseMoved = true
		}
	} else if pubPR != nil && pubPR.BaseSHA != "" && baseline.RecordedBaseSHA != "" && !sameGitSHA(pubPR.BaseSHA, baseline.RecordedBaseSHA) {
		baseMoved = true
	}
	baseline.BaseMoved = baseMoved

	prSuperseded := false
	if pubPR != nil {
		if strings.EqualFold(pubPR.State, "superseded") || pubPR.SupersededByPR != "" || pubPR.SupersededByBranch != "" {
			prSuperseded = true
		}
	} else if len(superseded) > 0 {
		prSuperseded = true
	}

	headChangedAfterValidation := false
	workspaceHeadDiffersFromPR := false
	if validation != nil && validation.CandidateSHA != "" {
		if observedHead != "" && !sameGitSHA(validation.CandidateSHA, observedHead) {
			headChangedAfterValidation = true
		}
		if pubPR != nil && pubPR.HeadSHA != "" && !sameGitSHA(validation.CandidateSHA, pubPR.HeadSHA) {
			headChangedAfterValidation = true
		}
		valPassed := isValidationPassStatus(validation.Status)
		validation.ApplicableToObservedHead = valPassed && observedHead != "" && sameGitSHA(validation.CandidateSHA, observedHead) && !baseMoved && freshness != "stale" && freshness != "disconnected"
		validation.ApplicableToPublishedPR = valPassed && pubPR != nil && pubPR.HeadSHA != "" && sameGitSHA(validation.CandidateSHA, pubPR.HeadSHA) && !baseMoved && (pubPR.BaseSHA == "" || validation.BaseSHA == "" || sameGitSHA(pubPR.BaseSHA, validation.BaseSHA))
		if headChangedAfterValidation && validation.Disclosure == "" {
			validation.Disclosure = "Recorded validation targets an earlier candidate commit and does not prove the current head."
		}
	}
	if pubPR != nil && pubPR.HeadSHA != "" && observedHead != "" && !sameGitSHA(pubPR.HeadSHA, observedHead) {
		workspaceHeadDiffersFromPR = true
		headChangedAfterValidation = true
	}

	scopeComp := computeDeliveryScopeComparison(plan, pubPR, committedFiles, uncommittedFiles)
	scopeDrift := scopeComp != nil && scopeComp.HasScopeDrift && pubPR != nil

	uncommittedOmitted := len(uncommittedFiles) > 0

	var driftFlags []string
	if prSuperseded {
		driftFlags = append(driftFlags, DeliveryStatusPRSuperseded)
	}
	if headChangedAfterValidation {
		driftFlags = append(driftFlags, DeliveryStatusHeadChangedAfterValidation)
	}
	if baseMoved {
		driftFlags = append(driftFlags, DeliveryStatusBaseMoved)
	}
	if scopeDrift {
		driftFlags = append(driftFlags, DeliveryStatusScopeDrift)
	}
	if uncommittedOmitted {
		driftFlags = append(driftFlags, DriftFlagUncommittedWorkOmitted)
	}

	deliveryStatus := DeliveryStatusNoPR
	switch {
	case prSuperseded:
		deliveryStatus = DeliveryStatusPRSuperseded
	case headChangedAfterValidation:
		deliveryStatus = DeliveryStatusHeadChangedAfterValidation
	case baseMoved:
		deliveryStatus = DeliveryStatusBaseMoved
	case scopeDrift:
		deliveryStatus = DeliveryStatusScopeDrift
	case pubPR != nil:
		deliveryStatus = DeliveryStatusPROpened
	case plan != nil:
		deliveryStatus = DeliveryStatusPlanOnly
	default:
		deliveryStatus = DeliveryStatusNoPR
	}

	allFiles := make([]DeliveryAuditFile, 0, len(committedFiles)+len(uncommittedFiles))
	allFiles = append(allFiles, committedFiles...)
	allFiles = append(allFiles, uncommittedFiles...)

	capsuleSteps, unclassifiedFiles, unclassifiedCommits := buildDeliveryCapsuleSequence(
		s, freshness, allFiles, committedCommits,
	)

	remainingObligations, obligationMissingByCapsule := buildDeliveryObligations(s, capsuleSteps)
	for i := range capsuleSteps {
		if missing := obligationMissingByCapsule[capsuleSteps[i].CapsuleID]; len(missing) > 0 {
			capsuleSteps[i].MissingEvidenceRefs = sortedCapsuleRefs(append(capsuleSteps[i].MissingEvidenceRefs, missing...))
		}
		var remIDs []string
		for _, obl := range remainingObligations {
			if obl.CapsuleID == capsuleSteps[i].CapsuleID {
				remIDs = append(remIDs, obl.ID)
			}
		}
		capsuleSteps[i].RemainingObligationIDs = sortedCapsuleRefs(remIDs)
	}

	requiredEvidence := buildDeliveryRequiredEvidence(s, plan, observedHead, pubPR, remainingObligations, capsuleSteps)

	unclassified := DeliveryUnclassifiedChanges{
		EventIDs: slices.Clone(s.Capsules.UnclassifiedEvents),
		ProofIDs: slices.Clone(s.Capsules.UnclassifiedProofs),
		Files:    unclassifiedFiles,
		Commits:  unclassifiedCommits,
	}
	if unclassified.EventIDs == nil {
		unclassified.EventIDs = []string{}
	}
	if unclassified.ProofIDs == nil {
		unclassified.ProofIDs = []string{}
	}
	if unclassified.Files == nil {
		unclassified.Files = []DeliveryAuditFile{}
	}
	if unclassified.Commits == nil {
		unclassified.Commits = []DeliveryAuditCommit{}
	}
	unclassified.TotalCount = len(unclassified.EventIDs) + len(unclassified.ProofIDs) + len(unclassified.Files) + len(unclassified.Commits)
	if unclassified.TotalCount > 0 {
		unclassified.Disclosure = "Unclassified changes and records lack an unambiguous Evolution Capsule link and remain visible for independent review."
	} else {
		unclassified.Disclosure = "No unclassified changes, events, or proofs observed in this snapshot."
	}

	exceptions := buildDeliveryExceptions(
		deliveryStatus, baseline, observedHead, validation, plan, pubPR, superseded,
		scopeComp, workspaceHeadDiffersFromPR, uncommittedFiles, unclassified,
		remainingObligations, requiredEvidence, freshness,
	)

	if baseline.AcceptedBaseSHA == "" {
		disclosures = append(disclosures, "Accepted base commit SHA is unavailable in this observation; base movement cannot be verified.")
	}
	if pubPR == nil {
		disclosures = append(disclosures, "No actual published pull request was observed; recorded plans and local workspace state are not publication proof.")
	}
	if validation == nil {
		disclosures = append(disclosures, "No candidate-bound validation receipt was observed for this workspace.")
	}
	if freshness != "live" {
		disclosures = append(disclosures, fmt.Sprintf("Observation freshness is %q; delivery status reflects the captured observation rather than live verification.", freshness))
	}
	disclosures = sortedCapsuleRefs(disclosures)

	diffRange := ""
	baseForRange := baseline.MergeBaseSHA
	if baseForRange == "" {
		baseForRange = baseline.AcceptedBaseSHA
	}
	if baseForRange == "" {
		baseForRange = baseline.RecordedBaseSHA
	}
	if baseForRange != "" && observedHead != "" {
		diffRange = shortDeliverySHA(baseForRange) + "..." + shortDeliverySHA(observedHead)
	}

	if driftFlags == nil {
		driftFlags = []string{}
	}
	if capsuleSteps == nil {
		capsuleSteps = []DeliveryCapsuleStep{}
	}
	if remainingObligations == nil {
		remainingObligations = []DeliveryObligation{}
	}
	if requiredEvidence == nil {
		requiredEvidence = []DeliveryEvidenceItem{}
	}
	if exceptions == nil {
		exceptions = []DeliveryException{}
	}

	return &ProspectiveDeliveryProjection{
		SchemaVersion: ProspectiveDeliverySchema,
		Observation: DeliveryObservation{
			Repository:   s.Source.Repository,
			CheckoutID:   s.Source.CheckoutID,
			Branch:       branch,
			ObservedHead: observedHead,
			Watermark:    s.Source.Watermark,
			ObservedAt:   s.GeneratedAt,
			Freshness:    freshness,
			ReadOnly:     true,
			Provenance:   "snapshot:" + s.Source.Mode,
		},
		DeliveryStatus:         deliveryStatus,
		DeliveryStatusLabel:    DeliveryStatusDisplayLabel(deliveryStatus),
		DriftFlags:             driftFlags,
		UncommittedWorkOmitted: uncommittedOmitted,
		Baseline:               baseline,
		Workspace: DeliveryWorkspace{
			Branch:             branch,
			HeadSHA:            observedHead,
			TreeSHA:            treeSHA,
			ActiveWorkspaceIDs: activeWSIDs,
			CommittedFileCount: len(committedFiles),
			UncommittedFiles:   uncommittedFiles,
			UncommittedCount:   len(uncommittedFiles),
			Provenance:         wsProv,
		},
		Validation:           validation,
		RecordedPRPlan:       plan,
		PublishedPR:          pubPR,
		SupersededPRs:        superseded,
		ScopeComparison:      scopeComp,
		CapsuleSequence:      capsuleSteps,
		UnclassifiedChanges:  unclassified,
		RemainingObligations: remainingObligations,
		RequiredEvidence:     requiredEvidence,
		Exceptions:           exceptions,
		AuditDetail: DeliveryAuditDetail{
			BaseSHA:      baseline.AcceptedBaseSHA,
			MergeBaseSHA: baseline.MergeBaseSHA,
			HeadSHA:      observedHead,
			DiffRange:    diffRange,
			Commits:      committedCommits,
			Files:        allFiles,
			Provenance:   wsProv,
			Note:         "Source commits and file references are preserved strictly as audit detail; prospective delivery is organized by Evolution Capsules.",
		},
		UncertaintyDisclosures: disclosures,
	}
}

func normalizeRecordedPlan(p RecordedPRPlan) RecordedPRPlan {
	p.Authority = "authored_plan"
	p.IsPublished = false
	if p.PlannedScopePaths == nil {
		p.PlannedScopePaths = []string{}
	} else {
		p.PlannedScopePaths = normalizePathList(p.PlannedScopePaths)
	}
	if p.TodoIDs == nil {
		p.TodoIDs = []string{}
	} else {
		p.TodoIDs = sortedCapsuleRefs(slices.Clone(p.TodoIDs))
	}
	if p.ProofHooks == nil {
		p.ProofHooks = []string{}
	} else {
		p.ProofHooks = sortedCapsuleRefs(slices.Clone(p.ProofHooks))
	}
	if p.Provenance == "" {
		p.Provenance = ".decapod/governance.json#/sections/plan"
	}
	if p.Disclosure == "" {
		p.Disclosure = "Recorded PR plan is an authored governance artifact; it does not prove publication or merge."
	}
	return p
}

func normalizePublishedPR(pr PublishedPR, fallbackFreshness string) PublishedPR {
	pr.Authority = "observed_publication"
	if pr.State == "" {
		pr.State = "unknown"
	}
	if pr.IncludedFiles == nil {
		pr.IncludedFiles = []string{}
	} else {
		pr.IncludedFiles = normalizePathList(pr.IncludedFiles)
	}
	if pr.IncludedCommits == nil {
		pr.IncludedCommits = []string{}
	} else {
		pr.IncludedCommits = sortedCapsuleRefs(slices.Clone(pr.IncludedCommits))
	}
	if pr.Freshness == "" {
		pr.Freshness = fallbackFreshness
	}
	if pr.Provenance == "" {
		pr.Provenance = "observed_pr_publication"
	}
	return pr
}

func normalizeAuditCommits(commits []DeliveryAuditCommit) []DeliveryAuditCommit {
	if len(commits) == 0 {
		return []DeliveryAuditCommit{}
	}
	out := make([]DeliveryAuditCommit, 0, len(commits))
	for _, c := range commits {
		if strings.TrimSpace(c.SHA) == "" {
			continue
		}
		if c.ShortSHA == "" {
			c.ShortSHA = shortDeliverySHA(c.SHA)
		}
		out = append(out, c)
	}
	return out
}

func normalizeAuditFiles(files []DeliveryAuditFile, uncommitted bool) []DeliveryAuditFile {
	if len(files) == 0 {
		return []DeliveryAuditFile{}
	}
	seen := map[string]bool{}
	out := make([]DeliveryAuditFile, 0, len(files))
	for _, f := range files {
		clean := normalizeDeliveryPath(f.Path)
		if clean == "" || seen[clean] {
			continue
		}
		seen[clean] = true
		f.Path = clean
		if f.Status == "" {
			if uncommitted {
				f.Status = "unstaged"
			} else {
				f.Status = "modified"
			}
		}
		if f.Component == "" {
			f.Component = inferDeliveryComponent(clean)
		}
		f.Uncommitted = uncommitted || f.Uncommitted
		out = append(out, f)
	}
	slices.SortFunc(out, func(a, b DeliveryAuditFile) int { return strings.Compare(a.Path, b.Path) })
	return out
}

func deriveValidationFromProofs(proofs []Proof) *DeliveryValidationState {
	var selected *Proof
	for i := range proofs {
		p := proofs[i]
		if p.CandidateSHA == "" || p.CandidateApplicability == "unknown" {
			continue
		}
		if p.Kind != "validation" && p.Kind != "task_verification" && p.Kind != "proof_event" {
			continue
		}
		if selected == nil || p.RecordedAt > selected.RecordedAt || (p.RecordedAt == selected.RecordedAt && p.ID > selected.ID) {
			cp := p
			selected = &cp
		}
	}
	if selected == nil {
		return nil
	}
	status := selected.Status
	if status == "verified" {
		status = "passed"
	}
	return &DeliveryValidationState{
		ReceiptID:    selected.ReceiptID,
		Status:       status,
		CandidateSHA: selected.CandidateSHA,
		BaseSHA:      selected.BaseSHA,
		TreeSHA:      selected.TreeSHA,
		RecordedAt:   selected.RecordedAt,
		Provenance:   "snapshot:proof:" + selected.ID,
		Disclosure:   "Derived from observed proof record in snapshot; canonical applicability requires kernel receipt verification.",
	}
}

func computeDeliveryScopeComparison(plan *RecordedPRPlan, pubPR *PublishedPR, committedFiles, uncommittedFiles []DeliveryAuditFile) *DeliveryScopeComparison {
	var planned, observed, prFiles, omitted []string
	if plan != nil {
		planned = slices.Clone(plan.PlannedScopePaths)
	}
	for _, f := range committedFiles {
		observed = append(observed, f.Path)
	}
	observed = normalizePathList(observed)
	if pubPR != nil {
		prFiles = slices.Clone(pubPR.IncludedFiles)
	}
	for _, f := range uncommittedFiles {
		omitted = append(omitted, f.Path)
	}
	omitted = normalizePathList(omitted)

	if len(planned) == 0 && len(observed) == 0 && len(prFiles) == 0 && len(omitted) == 0 {
		return nil
	}

	var addedOutsidePlan, missingFromPR []string
	if pubPR != nil && len(prFiles) > 0 {
		if len(planned) > 0 {
			for _, f := range prFiles {
				if !pathMatchesScopeList(f, planned) {
					addedOutsidePlan = append(addedOutsidePlan, f)
				}
			}
			for _, scope := range planned {
				if !scopeMatchedByFiles(scope, prFiles) {
					missingFromPR = append(missingFromPR, scope)
				}
			}
		} else if len(observed) > 0 {
			for _, f := range prFiles {
				if !pathMatchesScopeList(f, observed) {
					addedOutsidePlan = append(addedOutsidePlan, f)
				}
			}
			for _, f := range observed {
				if !pathMatchesScopeList(f, prFiles) {
					missingFromPR = append(missingFromPR, f)
				}
			}
		}
	}

	addedOutsidePlan = normalizePathList(addedOutsidePlan)
	missingFromPR = normalizePathList(missingFromPR)
	if planned == nil {
		planned = []string{}
	}
	if observed == nil {
		observed = []string{}
	}
	if prFiles == nil {
		prFiles = []string{}
	}
	if omitted == nil {
		omitted = []string{}
	}

	prov := "comparison:workspace"
	if plan != nil && pubPR != nil {
		prov = "comparison:recorded_plan_vs_published_pr"
	} else if pubPR != nil {
		prov = "comparison:workspace_vs_published_pr"
	} else if plan != nil {
		prov = "comparison:recorded_plan_vs_workspace"
	}

	return &DeliveryScopeComparison{
		PlannedFiles:            planned,
		ObservedWorkspaceFiles:  observed,
		PublishedPRFiles:        prFiles,
		AddedOutsidePlan:        addedOutsidePlan,
		MissingFromPR:           missingFromPR,
		OmittedUncommittedFiles: omitted,
		HasScopeDrift:           len(addedOutsidePlan) > 0 || len(missingFromPR) > 0,
		Provenance:              prov,
	}
}

func buildDeliveryCapsuleSequence(s *Snapshot, freshness string, allFiles []DeliveryAuditFile, commits []DeliveryAuditCommit) ([]DeliveryCapsuleStep, []DeliveryAuditFile, []DeliveryAuditCommit) {
	capsules := s.Capsules.Items
	steps := make([]DeliveryCapsuleStep, 0, len(capsules))
	matchedFile := make([]bool, len(allFiles))
	matchedCommit := make([]bool, len(commits))

	for idx, cap := range capsules {
		var linkedFiles []DeliveryAuditFile
		for fi := range allFiles {
			if fileMatchesCapsule(allFiles[fi], cap) {
				matchedFile[fi] = true
				fCopy := allFiles[fi]
				fCopy.CapsuleIDs = sortedCapsuleRefs(append(slices.Clone(fCopy.CapsuleIDs), cap.ID))
				allFiles[fi].CapsuleIDs = fCopy.CapsuleIDs
				linkedFiles = append(linkedFiles, fCopy)
			}
		}

		var linkedCommits []DeliveryAuditCommit
		for ci := range commits {
			if commitMatchesCapsule(commits[ci], cap) {
				matchedCommit[ci] = true
				cCopy := commits[ci]
				cCopy.CapsuleIDs = sortedCapsuleRefs(append(slices.Clone(cCopy.CapsuleIDs), cap.ID))
				commits[ci].CapsuleIDs = cCopy.CapsuleIDs
				linkedCommits = append(linkedCommits, cCopy)
			}
		}

		summaryParts := []string{
			fmt.Sprintf("%d task(s)", len(cap.TaskIDs)),
			fmt.Sprintf("%d proof(s)", len(cap.ProofIDs)),
		}
		if len(cap.ObligationIDs) > 0 {
			summaryParts = append(summaryParts, fmt.Sprintf("%d obligation(s)", len(cap.ObligationIDs)))
		}
		if cap.BlockedTasks > 0 {
			summaryParts = append(summaryParts, fmt.Sprintf("%d blocked", cap.BlockedTasks))
		}
		if len(linkedFiles) > 0 {
			summaryParts = append(summaryParts, fmt.Sprintf("%d audit file ref(s)", len(linkedFiles)))
		}

		components := slices.Clone(cap.Components)
		if components == nil {
			components = []string{}
		}
		taskIDs := slices.Clone(cap.TaskIDs)
		if taskIDs == nil {
			taskIDs = []string{}
		}
		oblIDs := slices.Clone(cap.ObligationIDs)
		if oblIDs == nil {
			oblIDs = []string{}
		}
		proofIDs := slices.Clone(cap.ProofIDs)
		if proofIDs == nil {
			proofIDs = []string{}
		}
		wsIDs := slices.Clone(cap.WorkspaceIDs)
		if wsIDs == nil {
			wsIDs = []string{}
		}

		steps = append(steps, DeliveryCapsuleStep{
			Order:                  idx + 1,
			CapsuleID:              cap.ID,
			Title:                  cap.Title,
			IntentAnchor:           cap.IntentAnchor,
			State:                  cap.State,
			RecordedCaptions:       slices.Clone(cap.RecordedCaptions),
			Summary:                strings.Join(summaryParts, " · "),
			Components:             components,
			TaskIDs:                taskIDs,
			ObligationIDs:          oblIDs,
			RemainingObligationIDs: []string{},
			ProofIDs:               proofIDs,
			MissingEvidenceRefs:    []string{},
			WorkspaceIDs:           wsIDs,
			AuditCommits:           linkedCommits,
			AuditFiles:             linkedFiles,
			Provenance:             "evolution_capsule:" + cap.ID,
			Freshness:              freshness,
		})
	}

	var unclassifiedFiles []DeliveryAuditFile
	for fi, f := range allFiles {
		if !matchedFile[fi] {
			f.Reason = "No recorded Evolution Capsule claims this component or path."
			unclassifiedFiles = append(unclassifiedFiles, f)
		}
	}
	var unclassifiedCommits []DeliveryAuditCommit
	for ci, c := range commits {
		if !matchedCommit[ci] {
			c.Reason = "Commit has no unambiguous task or Evolution Capsule reference."
			unclassifiedCommits = append(unclassifiedCommits, c)
		}
	}
	return steps, unclassifiedFiles, unclassifiedCommits
}

func buildDeliveryObligations(s *Snapshot, steps []DeliveryCapsuleStep) ([]DeliveryObligation, map[string][]string) {
	capsuleByObligation := map[string]string{}
	capsuleByIntent := map[string]string{}
	for _, st := range steps {
		if st.IntentAnchor != "" {
			capsuleByIntent[st.IntentAnchor] = st.CapsuleID
		}
		for _, oid := range st.ObligationIDs {
			capsuleByObligation[oid] = st.CapsuleID
		}
	}

	proofByID := make(map[string]*Proof, len(s.Proofs))
	proofsByTarget := make(map[string][]*Proof, len(s.Proofs))
	for i := range s.Proofs {
		p := &s.Proofs[i]
		proofByID[p.ID] = p
		if p.TargetRef != "" {
			proofsByTarget[p.TargetRef] = append(proofsByTarget[p.TargetRef], p)
		}
	}

	var obligations []DeliveryObligation
	missingByCapsule := map[string][]string{}
	for _, k := range s.Knowledge {
		if k.Kind != "obligation" {
			continue
		}
		statusLow := strings.ToLower(strings.TrimSpace(k.Status))
		capsuleID := capsuleByObligation[k.ID]
		if capsuleID == "" && k.Provenance != "" {
			capsuleID = capsuleByIntent[k.Provenance]
		}

		var reqRefs, missingRefs, observedIDs []string
		coverage := "declared_unavailable"
		if k.RequiredProofs != nil {
			reqRefs = sortedCapsuleRefs(slices.Clone(*k.RequiredProofs))
			if len(reqRefs) == 0 {
				coverage = "observed_unverified"
			} else {
				for _, ref := range reqRefs {
					if p, ok := proofByID[ref]; ok {
						observedIDs = append(observedIDs, p.ID)
					} else if matched := proofsByTarget[ref]; len(matched) > 0 {
						for _, p := range matched {
							observedIDs = append(observedIDs, p.ID)
						}
					} else {
						missingRefs = append(missingRefs, ref)
					}
				}
				observedIDs = sortedCapsuleRefs(observedIDs)
				missingRefs = sortedCapsuleRefs(missingRefs)
				switch {
				case len(missingRefs) == len(reqRefs):
					coverage = "missing_evidence"
				case len(missingRefs) > 0:
					coverage = "partial"
				default:
					coverage = "observed_unverified"
				}
			}
		}

		isClosed := statusLow == "closed" || statusLow == "satisfied"
		if isClosed && len(missingRefs) == 0 {
			continue
		}

		if reqRefs == nil {
			reqRefs = []string{}
		}
		if missingRefs == nil {
			missingRefs = []string{}
		}
		if observedIDs == nil {
			observedIDs = []string{}
		}
		if capsuleID != "" && len(missingRefs) > 0 {
			missingByCapsule[capsuleID] = append(missingByCapsule[capsuleID], missingRefs...)
		}

		obligations = append(obligations, DeliveryObligation{
			ID:                k.ID,
			Title:             k.Title,
			Status:            k.Status,
			CapsuleID:         capsuleID,
			Provenance:        "knowledge:" + k.ID,
			RequiredProofRefs: reqRefs,
			MissingProofRefs:  missingRefs,
			ObservedProofIDs:  observedIDs,
			Coverage:          coverage,
		})
	}
	slices.SortFunc(obligations, func(a, b DeliveryObligation) int { return strings.Compare(a.ID, b.ID) })
	return obligations, missingByCapsule
}

func buildDeliveryRequiredEvidence(
	s *Snapshot,
	plan *RecordedPRPlan,
	observedHead string,
	pubPR *PublishedPR,
	obligations []DeliveryObligation,
	steps []DeliveryCapsuleStep,
) []DeliveryEvidenceItem {
	capsuleByProof := map[string]string{}
	for _, st := range steps {
		for _, pid := range st.ProofIDs {
			capsuleByProof[pid] = st.CapsuleID
		}
	}

	items := make([]DeliveryEvidenceItem, 0, len(s.Proofs)+len(obligations))
	seenKey := make(map[string]bool, len(s.Proofs)+len(obligations))

	if plan != nil {
		for _, hook := range plan.ProofHooks {
			key := "plan_hook:" + hook
			if seenKey[key] {
				continue
			}
			seenKey[key] = true
			items = append(items, DeliveryEvidenceItem{
				ID:         key,
				Label:      hook,
				SourceKind: "plan_proof_hook",
				Status:     "pending",
				Provenance: plan.Provenance,
				Disclosure: "Required by recorded PR plan; independent execution receipt is required for the current candidate.",
			})
		}
	}

	for _, obl := range obligations {
		for _, ref := range obl.MissingProofRefs {
			key := "obl_missing:" + obl.ID + ":" + ref
			if seenKey[key] {
				continue
			}
			seenKey[key] = true
			items = append(items, DeliveryEvidenceItem{
				ID:           ref,
				Label:        ref,
				SourceKind:   "obligation_required_proof",
				Status:       "missing",
				TargetRef:    obl.ID,
				CapsuleID:    obl.CapsuleID,
				ObligationID: obl.ID,
				Provenance:   obl.Provenance,
				Disclosure:   "Declared by obligation but absent from the observed snapshot.",
			})
		}
	}

	sortedProofs := make([]*Proof, len(s.Proofs))
	for i := range s.Proofs {
		sortedProofs[i] = &s.Proofs[i]
	}
	slices.SortFunc(sortedProofs, func(a, b *Proof) int { return strings.Compare(a.ID, b.ID) })
	for _, p := range sortedProofs {
		status := "observed_unverified"
		disclosure := "Observed proof record; current applicability requires canonical candidate-bound receipt."
		candApp := p.CandidateApplicability
		if candApp == "" {
			if p.CandidateSHA == "" {
				candApp = "unknown"
			} else if observedHead != "" && sameGitSHA(p.CandidateSHA, observedHead) {
				candApp = "matches_observed_head"
			} else {
				candApp = "different_candidate"
			}
		}
		switch {
		case p.Status == "failed":
			status = "failed"
			disclosure = "Observed proof recorded a failure."
		case p.Status == "pending":
			status = "pending"
			disclosure = "Observed proof or claim is still pending."
		case candApp == "unknown":
			status = "unknown_applicability"
			disclosure = "Candidate applicability is unknown; recorded result cannot establish current proof."
		case candApp == "different_candidate" || (pubPR != nil && pubPR.HeadSHA != "" && p.CandidateSHA != "" && !sameGitSHA(p.CandidateSHA, pubPR.HeadSHA)):
			status = "stale"
			disclosure = "Recorded proof targets a different candidate commit than the current head."
		case p.Status == "verified" && candApp == "matches_observed_head":
			status = "observed_verified"
			disclosure = "Recorded verified proof matches observed candidate commit."
		}

		items = append(items, DeliveryEvidenceItem{
			ID:                     p.ID,
			Label:                  firstNonEmpty(p.Summary, p.ID),
			SourceKind:             "observed_proof",
			Status:                 status,
			RecordedStatus:         firstNonEmpty(p.RecordedStatus, p.Status),
			CandidateSHA:           p.CandidateSHA,
			CandidateApplicability: candApp,
			TargetRef:              p.TargetRef,
			CapsuleID:              capsuleByProof[p.ID],
			Provenance:             "snapshot:proof:" + p.ID,
			Disclosure:             disclosure,
		})
	}
	return items
}

func buildDeliveryExceptions(
	deliveryStatus string,
	baseline DeliveryBaseline,
	observedHead string,
	validation *DeliveryValidationState,
	plan *RecordedPRPlan,
	pubPR *PublishedPR,
	superseded []SupersededPRRef,
	scopeComp *DeliveryScopeComparison,
	workspaceHeadDiffersFromPR bool,
	uncommittedFiles []DeliveryAuditFile,
	unclassified DeliveryUnclassifiedChanges,
	obligations []DeliveryObligation,
	evidence []DeliveryEvidenceItem,
	freshness string,
) []DeliveryException {
	var out []DeliveryException

	switch deliveryStatus {
	case DeliveryStatusNoPR:
		out = append(out, DeliveryException{
			ID:                  "exc:no_pr",
			Code:                DeliveryStatusNoPR,
			Severity:            "info",
			Title:               "No PR or recorded PR plan exists",
			Detail:              "Workspace work is observed with neither a recorded PR plan nor an actual published pull request.",
			RequiresHumanAction: false,
			Provenance:          "delivery:classification",
			SourceRefs:          nonEmptyList(observedHead),
		})
	case DeliveryStatusPlanOnly:
		out = append(out, DeliveryException{
			ID:                  "exc:plan_only",
			Code:                DeliveryStatusPlanOnly,
			Severity:            "info",
			Title:               "Recorded PR plan exists without an actual published PR",
			Detail:              "An authored PR plan is recorded in governance state, but no actual pull request has been published or merged.",
			RequiresHumanAction: false,
			Provenance:          plan.Provenance,
			SourceRefs:          nonEmptyList(plan.PlanID, observedHead),
		})
	}

	if deliveryStatus == DeliveryStatusPRSuperseded || len(superseded) > 0 {
		var refs []string
		detail := "An earlier pull request or candidate has been superseded by a newer PR or branch."
		if pubPR != nil && (pubPR.SupersededByPR != "" || pubPR.SupersededByBranch != "") {
			target := firstNonEmpty(pubPR.SupersededByPR, pubPR.SupersededByBranch)
			detail = fmt.Sprintf("Published PR #%d (%s) was superseded by %s.", pubPR.Number, shortDeliverySHA(pubPR.HeadSHA), target)
			refs = append(refs, fmt.Sprintf("pr:%d", pubPR.Number), target)
		}
		for _, sup := range superseded {
			if sup.Number > 0 {
				refs = append(refs, fmt.Sprintf("pr:%d", sup.Number))
			}
			if sup.SupersededByPR != "" {
				refs = append(refs, sup.SupersededByPR)
			} else if sup.SupersededByBranch != "" {
				refs = append(refs, sup.SupersededByBranch)
			}
		}
		out = append(out, DeliveryException{
			ID:                  "exc:pr_superseded",
			Code:                DeliveryStatusPRSuperseded,
			Severity:            "high",
			Title:               "Pull request candidate superseded",
			Detail:              detail,
			RequiresHumanAction: true,
			Provenance:          "delivery:publication_drift",
			SourceRefs:          sortedCapsuleRefs(refs),
		})
	}

	if validation != nil && validation.CandidateSHA != "" && ((observedHead != "" && !sameGitSHA(validation.CandidateSHA, observedHead)) || (pubPR != nil && pubPR.HeadSHA != "" && !sameGitSHA(validation.CandidateSHA, pubPR.HeadSHA))) {
		detail := fmt.Sprintf("Observed head %s moved after validation receipt for %s; re-validation is required.", shortDeliverySHA(observedHead), shortDeliverySHA(validation.CandidateSHA))
		if pubPR != nil && pubPR.HeadSHA != "" && !sameGitSHA(validation.CandidateSHA, pubPR.HeadSHA) {
			detail = fmt.Sprintf("Published PR head %s differs from validated candidate %s (workspace head %s).", shortDeliverySHA(pubPR.HeadSHA), shortDeliverySHA(validation.CandidateSHA), shortDeliverySHA(observedHead))
		}
		out = append(out, DeliveryException{
			ID:                  "exc:head_changed_after_validation",
			Code:                DeliveryStatusHeadChangedAfterValidation,
			Severity:            "high",
			Title:               "Head changed after last applicable validation",
			Detail:              detail,
			RequiresHumanAction: true,
			Provenance:          validation.Provenance,
			SourceRefs:          nonEmptyList(validation.CandidateSHA, observedHead, pubPRHead(pubPR)),
		})
	} else if workspaceHeadDiffersFromPR {
		out = append(out, DeliveryException{
			ID:                  "exc:workspace_head_diverged_from_pr",
			Code:                DeliveryStatusHeadChangedAfterValidation,
			Severity:            "high",
			Title:               "Observed workspace head differs from published PR head",
			Detail:              fmt.Sprintf("Workspace head %s does not match published PR head %s.", shortDeliverySHA(observedHead), shortDeliverySHA(pubPR.HeadSHA)),
			RequiresHumanAction: true,
			Provenance:          pubPR.Provenance,
			SourceRefs:          nonEmptyList(observedHead, pubPR.HeadSHA),
		})
	}

	if baseline.BaseMoved {
		prevBase := baseline.RecordedBaseSHA
		if pubPR != nil && pubPR.BaseSHA != "" {
			prevBase = pubPR.BaseSHA
		}
		out = append(out, DeliveryException{
			ID:                  "exc:base_moved",
			Code:                DeliveryStatusBaseMoved,
			Severity:            "high",
			Title:               "Accepted base branch moved ahead of observed candidate base",
			Detail:              fmt.Sprintf("Accepted base %s (%s) moved ahead of recorded/PR base %s.", firstNonEmpty(baseline.TargetBaseRef, "base"), shortDeliverySHA(baseline.AcceptedBaseSHA), shortDeliverySHA(prevBase)),
			RequiresHumanAction: true,
			Provenance:          baseline.Provenance,
			SourceRefs:          nonEmptyList(baseline.AcceptedBaseSHA, prevBase),
		})
	}

	if scopeComp != nil && scopeComp.HasScopeDrift && pubPR != nil {
		var refs []string
		refs = append(refs, scopeComp.AddedOutsidePlan...)
		refs = append(refs, scopeComp.MissingFromPR...)
		out = append(out, DeliveryException{
			ID:                  "exc:scope_drift",
			Code:                DeliveryStatusScopeDrift,
			Severity:            "high",
			Title:               "Published PR scope diverges from recorded plan",
			Detail:              fmt.Sprintf("%d file(s) added outside planned scope and %d planned file(s) missing from published PR.", len(scopeComp.AddedOutsidePlan), len(scopeComp.MissingFromPR)),
			RequiresHumanAction: true,
			Provenance:          scopeComp.Provenance,
			SourceRefs:          sortedCapsuleRefs(refs),
		})
	}

	if len(uncommittedFiles) > 0 {
		sev := "medium"
		detail := fmt.Sprintf("%d uncommitted workspace file(s) are omitted from committed HEAD.", len(uncommittedFiles))
		if pubPR != nil {
			sev = "high"
			detail = fmt.Sprintf("%d uncommitted workspace file(s) exist locally and are omitted from published PR #%d.", len(uncommittedFiles), pubPR.Number)
		}
		refs := make([]string, 0, len(uncommittedFiles))
		for _, f := range uncommittedFiles {
			refs = append(refs, f.Path)
		}
		out = append(out, DeliveryException{
			ID:                  "exc:uncommitted_work_omitted",
			Code:                DriftFlagUncommittedWorkOmitted,
			Severity:            sev,
			Title:               "Uncommitted workspace work omitted",
			Detail:              detail,
			RequiresHumanAction: true,
			Provenance:          "workspace:git_status",
			SourceRefs:          refs,
		})
	}

	if unclassified.TotalCount > 0 {
		var refs []string
		for _, f := range unclassified.Files {
			refs = append(refs, f.Path)
		}
		for _, c := range unclassified.Commits {
			refs = append(refs, c.ShortSHA)
		}
		refs = append(refs, unclassified.EventIDs...)
		refs = append(refs, unclassified.ProofIDs...)
		out = append(out, DeliveryException{
			ID:                  "exc:unclassified_changes",
			Code:                "unclassified_changes",
			Severity:            "medium",
			Title:               fmt.Sprintf("%d unclassified change(s) outside Evolution Capsules", unclassified.TotalCount),
			Detail:              unclassified.Disclosure,
			RequiresHumanAction: false,
			Provenance:          "evolution_capsules:unclassified",
			SourceRefs:          sortedCapsuleRefs(refs),
		})
	}

	for _, obl := range obligations {
		if len(obl.MissingProofRefs) > 0 || strings.EqualFold(obl.Status, "open") || strings.EqualFold(obl.Status, "unmet") {
			out = append(out, DeliveryException{
				ID:                  "exc:obligation:" + obl.ID,
				Code:                "unmet_obligation",
				Severity:            "medium",
				Title:               "Remaining acceptance obligation: " + firstNonEmpty(obl.Title, obl.ID),
				Detail:              fmt.Sprintf("Obligation status is %q (coverage: %s).", obl.Status, obl.Coverage),
				RequiresHumanAction: true,
				Provenance:          obl.Provenance,
				SourceRefs:          sortedCapsuleRefs(append([]string{obl.ID}, obl.MissingProofRefs...)),
			})
		}
	}

	missingEvCount := 0
	var missingEvRefs []string
	for _, ev := range evidence {
		if ev.Status == "missing" || ev.Status == "failed" {
			missingEvCount++
			missingEvRefs = append(missingEvRefs, ev.ID)
		}
	}
	if missingEvCount > 0 {
		out = append(out, DeliveryException{
			ID:                  "exc:missing_or_failed_evidence",
			Code:                "missing_evidence",
			Severity:            "high",
			Title:               fmt.Sprintf("%d required evidence item(s) missing or failed", missingEvCount),
			Detail:              "Declared or observed proof requirements are missing or failed for the current candidate.",
			RequiresHumanAction: true,
			Provenance:          "delivery:required_evidence",
			SourceRefs:          sortedCapsuleRefs(missingEvRefs),
		})
	}

	if freshness == "stale" || freshness == "degraded" || freshness == "disconnected" {
		out = append(out, DeliveryException{
			ID:                  "exc:stale_observation",
			Code:                "stale_observation",
			Severity:            "medium",
			Title:               fmt.Sprintf("Observation freshness is %s", freshness),
			Detail:              "Delivery narrative is derived from a non-live observation and cannot certify current publication readiness.",
			RequiresHumanAction: false,
			Provenance:          "snapshot:source",
			SourceRefs:          []string{},
		})
	}

	return out
}

func fileMatchesCapsule(f DeliveryAuditFile, cap EvolutionCapsule) bool {
	if len(cap.Components) == 0 {
		return false
	}
	fPath := normalizeDeliveryPath(f.Path)
	fComp := strings.ToLower(strings.TrimSpace(f.Component))
	for _, c := range cap.Components {
		comp := normalizeDeliveryPath(c)
		compLow := strings.ToLower(comp)
		if compLow == "" {
			continue
		}
		if fComp != "" && fComp == compLow {
			return true
		}
		if fPath == comp || strings.HasPrefix(fPath, strings.TrimSuffix(comp, "/")+"/") {
			return true
		}
	}
	return false
}

func commitMatchesCapsule(c DeliveryAuditCommit, cap EvolutionCapsule) bool {
	subj := strings.ToLower(c.Subject)
	if subj == "" {
		return false
	}
	for _, tid := range cap.TaskIDs {
		if tid != "" && strings.Contains(subj, strings.ToLower(tid)) {
			return true
		}
	}
	if cap.IntentAnchor != "" && strings.Contains(subj, strings.ToLower(cap.IntentAnchor)) {
		return true
	}
	for _, comp := range cap.Components {
		if len(comp) >= 4 && strings.Contains(subj, strings.ToLower(comp)) {
			return true
		}
	}
	return false
}

func normalizeDeliveryPath(raw string) string {
	p := strings.TrimSpace(strings.ReplaceAll(raw, "\\", "/"))
	p = strings.TrimPrefix(p, "./")
	if p == "" {
		return ""
	}
	hasTrail := strings.HasSuffix(p, "/")
	clean := path.Clean(p)
	if clean == "." || clean == "/" {
		return ""
	}
	if hasTrail {
		clean += "/"
	}
	return clean
}

func normalizePathList(paths []string) []string {
	if len(paths) == 0 {
		return []string{}
	}
	out := make([]string, 0, len(paths))
	for _, raw := range paths {
		if p := normalizeDeliveryPath(raw); p != "" {
			out = append(out, p)
		}
	}
	return sortedCapsuleRefs(out)
}

func pathMatchesScopeList(filePath string, scopes []string) bool {
	f := normalizeDeliveryPath(filePath)
	for _, s := range scopes {
		sc := normalizeDeliveryPath(s)
		if sc == "" {
			continue
		}
		if f == sc {
			return true
		}
		if strings.HasSuffix(sc, "/") && strings.HasPrefix(f, sc) {
			return true
		}
	}
	return false
}

func scopeMatchedByFiles(scope string, files []string) bool {
	sc := normalizeDeliveryPath(scope)
	for _, raw := range files {
		f := normalizeDeliveryPath(raw)
		if f == sc || (strings.HasSuffix(sc, "/") && strings.HasPrefix(f, sc)) {
			return true
		}
	}
	return false
}

func inferDeliveryComponent(filePath string) string {
	parts := strings.Split(strings.TrimSuffix(filePath, "/"), "/")
	if len(parts) >= 2 && (parts[0] == "internal" || parts[0] == "cmd" || parts[0] == "pkg" || parts[0] == "web") {
		return parts[0] + "/" + parts[1]
	}
	if len(parts) >= 1 {
		return parts[0]
	}
	return ""
}

func sameGitSHA(a, b string) bool {
	a = strings.ToLower(strings.TrimSpace(a))
	b = strings.ToLower(strings.TrimSpace(b))
	if a == "" || b == "" {
		return false
	}
	if a == b {
		return true
	}

	if len(a) >= 12 && len(b) >= 12 {
		if len(a) < len(b) {
			return strings.HasPrefix(b, a)
		}
		return strings.HasPrefix(a, b)
	}
	return false
}

func isValidationPassStatus(status string) bool {
	switch strings.ToLower(strings.TrimSpace(status)) {
	case "pass", "passed", "verified", "ok", "succeeded":
		return true
	default:
		return false
	}
}

func shortDeliverySHA(sha string) string {
	s := strings.TrimSpace(sha)
	if len(s) > 12 {
		return s[:12]
	}
	return s
}

func pubPRHead(pr *PublishedPR) string {
	if pr == nil {
		return ""
	}
	return pr.HeadSHA
}

func nonEmptyList(values ...string) []string {
	var out []string
	for _, v := range values {
		if t := strings.TrimSpace(v); t != "" {
			out = append(out, t)
		}
	}
	return sortedCapsuleRefs(out)
}
