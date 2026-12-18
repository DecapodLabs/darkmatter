package snapshot

import (
	"fmt"
	"slices"
	"strings"
)

const CockpitOverviewSchemaVersion = "darkmatter.cockpit_overview.v1"

type CockpitOverview struct {
	SchemaVersion      string                     `json:"schema_version"`
	GeneratedAt        string                     `json:"generated_at"`
	ReadOnly           bool                       `json:"read_only"`
	Observation        CockpitObservation         `json:"observation"`
	Summary            CockpitSummary             `json:"summary"`
	Objectives         CockpitObjectivesPanel     `json:"objectives_panel"`
	Agents             CockpitAgentsPanel         `json:"agents_panel"`
	ChangeRollup       CockpitChangeRollupPanel   `json:"change_rollup_panel"`
	ValidationPipeline CockpitValidationPanel     `json:"validation_pipeline_panel"`
	PRReadiness        CockpitPRReadinessPanel    `json:"pr_readiness_panel"`
	Timeline           []CockpitTimelineEntry     `json:"timeline"`
	Unknowns           []CockpitUnknownDisclosure `json:"unknowns"`
}

type CockpitObservation struct {
	Mode            string `json:"mode"`
	Repository      string `json:"repository"`
	CheckoutID      string `json:"checkout_id,omitempty"`
	Branch          string `json:"branch,omitempty"`
	ObservedHeadSHA string `json:"observed_head_sha,omitempty"`
	BaseRef         string `json:"base_ref,omitempty"`
	BaseSHA         string `json:"base_sha,omitempty"`
	Watermark       string `json:"watermark"`
	ObservedAt      string `json:"observed_at"`
	Freshness       string `json:"freshness"`
	Replayed        bool   `json:"replayed,omitempty"`
	Notice          string `json:"notice,omitempty"`
}

type CockpitSummary struct {
	AcceptedObjectivesTotal  int `json:"accepted_objectives_total"`
	RemainingObligations     int `json:"remaining_obligations"`
	BlockedItems             int `json:"blocked_items"`
	ActiveAgents             int `json:"active_agents"`
	UnknownObjectiveAgents   int `json:"unknown_objective_agents"`
	ConflictedOwnershipCount int `json:"conflicted_ownership_count"`
	RequiredChecksTotal      int `json:"required_checks_total"`
	VerifiedChecks           int `json:"verified_checks"`
	FailedChecks             int `json:"failed_checks"`
	StaleChecks              int `json:"stale_checks"`
	MissingChecks            int `json:"missing_checks"`
	PRReadyCount             int `json:"pr_ready_count"`
	PRBlockedCount           int `json:"pr_blocked_count"`
	PRUnknownCount           int `json:"pr_unknown_count"`
	PRPublishedCount         int `json:"pr_published_count"`
	RecentVerifiedOutcomes   int `json:"recent_verified_outcomes"`
}

type CockpitObjectivesPanel struct {
	Requests               []CockpitObjectiveItem  `json:"requests"`
	Obligations            []CockpitObligationItem `json:"obligations"`
	Decisions              []CockpitDecisionItem   `json:"decisions"`
	RecentVerifiedOutcomes []CockpitVerifiedOutcome `json:"recent_verified_outcomes"`
}

type CockpitObjectiveItem struct {
	ID            string   `json:"id"`
	Kind          string   `json:"kind"`
	Title         string   `json:"title"`
	IntentAnchor  string   `json:"intent_anchor,omitempty"`
	State         string   `json:"state"`
	Priority      string   `json:"priority,omitempty"`
	Component     string   `json:"component,omitempty"`
	AssignedAgent string   `json:"assigned_agent,omitempty"`
	TaskIDs       []string `json:"task_ids"`
	BlockedByIDs  []string `json:"blocked_by_ids,omitempty"`
	ObligationIDs []string `json:"obligation_ids,omitempty"`
	ProofIDs      []string `json:"proof_ids,omitempty"`
	UpdatedAt     string   `json:"updated_at,omitempty"`
	ProvenanceRef string   `json:"provenance_ref"`
}

type CockpitObligationItem struct {
	ID                     string   `json:"id"`
	Title                  string   `json:"title"`
	Status                 string   `json:"status"`
	IntentRef              string   `json:"intent_ref,omitempty"`
	RequiredProofsDeclared bool     `json:"required_proofs_declared"`
	RequiredProofs         []string `json:"required_proofs"`
	SatisfiedProofs        []string `json:"satisfied_proofs"`
	MissingProofs          []string `json:"missing_proofs"`
	State                  string   `json:"state"`
	UpdatedAt              string   `json:"updated_at,omitempty"`
	ProvenanceRef          string   `json:"provenance_ref"`
}

type CockpitDecisionItem struct {
	ID                  string `json:"id"`
	Title               string `json:"title"`
	Status              string `json:"status"`
	RequiresHumanAction bool   `json:"requires_human_action"`
	UpdatedAt           string `json:"updated_at,omitempty"`
	ProvenanceRef       string `json:"provenance_ref"`
}

type CockpitVerifiedOutcome struct {
	ID             string `json:"id"`
	Title          string `json:"title"`
	TargetRef      string `json:"target_ref"`
	CandidateSHA   string `json:"candidate_sha,omitempty"`
	AssuranceClass string `json:"assurance_class,omitempty"`
	RecordedAt     string `json:"recorded_at,omitempty"`
	ProvenanceRef  string `json:"provenance_ref"`
}

type CockpitAgentsPanel struct {
	Deliveries []CockpitAgentDelivery `json:"deliveries"`
}

type CockpitPRScope struct {
	Branch        string   `json:"branch,omitempty"`
	TargetBase    string   `json:"target_base,omitempty"`
	TaskIDs       []string `json:"task_ids"`
	Components    []string `json:"components"`
	ObligationIDs []string `json:"obligation_ids"`
	ScopeState    string   `json:"scope_state"`
}

type CockpitAgentDelivery struct {
	AgentID                string         `json:"agent_id"`
	Status                 string         `json:"status"`
	TrustLevel             string         `json:"trust_level,omitempty"`
	LastSeenAt             string         `json:"last_seen_at,omitempty"`
	WorkspaceID            string         `json:"workspace_id,omitempty"`
	WorktreeID             string         `json:"worktree_id,omitempty"`
	Branch                 string         `json:"branch,omitempty"`
	WorkspaceStatus        string         `json:"workspace_status,omitempty"`
	CustodyState           string         `json:"custody_state"`
	LeaseExpiresAt         string         `json:"lease_expires_at,omitempty"`
	LeaseGeneration        int64          `json:"lease_generation,omitempty"`
	RecordedObjectiveState string         `json:"recorded_objective_state"`
	CurrentTaskID          string         `json:"current_task_id,omitempty"`
	CurrentObjective       string         `json:"current_objective"`
	IntentAnchor           string         `json:"intent_anchor,omitempty"`
	ProspectivePRScope     CockpitPRScope `json:"prospective_pr_scope"`
	DeliveryPhase          string         `json:"delivery_phase"`
	BlockerCount           int            `json:"blocker_count"`
	EvidenceRefs           []string       `json:"evidence_refs"`
	ProvenanceRef          string         `json:"provenance_ref"`
}

type CockpitChangeRollupPanel struct {
	DiffSummary          CockpitDiffSummary         `json:"diff_summary"`
	ConflictedOwnership  []CockpitOwnershipConflict `json:"conflicted_ownership"`
	OutstandingScope     []CockpitScopeItem         `json:"outstanding_scope"`
	UnclassifiedEventIDs []string                   `json:"unclassified_event_ids"`
	UnclassifiedProofIDs []string                   `json:"unclassified_proof_ids"`
}

type CockpitDiffSummary struct {
	Availability      string               `json:"availability"`
	FilesChangedCount *int                 `json:"files_changed_count,omitempty"`
	LinesAdded        *int                 `json:"lines_added,omitempty"`
	LinesRemoved      *int                 `json:"lines_removed,omitempty"`
	CommitsCount      *int                 `json:"commits_count,omitempty"`
	ObservedFiles     []CockpitChangedFile `json:"observed_files"`
	ObservedCommits   []CockpitCommitRef   `json:"observed_commits"`
	Notice            string               `json:"notice,omitempty"`
}

type CockpitChangedFile struct {
	Path          string   `json:"path"`
	Status        string   `json:"status"`
	Component     string   `json:"component,omitempty"`
	OwnerAgents   []string `json:"owner_agents,omitempty"`
	Conflicted    bool     `json:"conflicted,omitempty"`
	ProvenanceRef string   `json:"provenance_ref"`
}

type CockpitCommitRef struct {
	SHA         string `json:"sha"`
	ShortSHA    string `json:"short_sha"`
	Subject     string `json:"subject"`
	Author      string `json:"author,omitempty"`
	Branch      string `json:"branch,omitempty"`
	TaskID      string `json:"task_id,omitempty"`
	CommittedAt string `json:"committed_at,omitempty"`
}

type CockpitOwnershipConflict struct {
	ConflictID        string   `json:"conflict_id"`
	SubjectKind       string   `json:"subject_kind"`
	SubjectID         string   `json:"subject_id"`
	Title             string   `json:"title"`
	PrimaryCustodian  string   `json:"primary_custodian"`
	ConflictingActors []string `json:"conflicting_actors"`
	Reason            string   `json:"reason"`
	ProvenanceRefs    []string `json:"provenance_refs"`
}

type CockpitScopeItem struct {
	ID           string   `json:"id"`
	Kind         string   `json:"kind"`
	Title        string   `json:"title"`
	Status       string   `json:"status"`
	Component    string   `json:"component,omitempty"`
	Reason       string   `json:"reason"`
	BlockedByIDs []string `json:"blocked_by_ids,omitempty"`
}

type CockpitValidationPanel struct {
	EvidenceFreshness CockpitEvidenceFreshness `json:"evidence_freshness"`
	RequiredChecks    []CockpitValidationCheck `json:"required_checks"`
	PlannedChecks     []CockpitValidationCheck `json:"planned_checks"`
	RunningOutcomes   []CockpitValidationCheck `json:"running_outcomes"`
	MissingChecks     []CockpitMissingCheck    `json:"missing_checks"`
	StaleChecks       []CockpitValidationCheck `json:"stale_checks"`
}

type CockpitEvidenceFreshness struct {
	OverallState      string `json:"overall_state"`
	ObservedHeadSHA   string `json:"observed_head_sha,omitempty"`
	SnapshotFreshness string `json:"snapshot_freshness"`
	SnapshotAgeBasis  string `json:"snapshot_age_basis,omitempty"`
	VerifiedCount     int    `json:"verified_count"`
	FailedCount       int    `json:"failed_count"`
	StaleCount        int    `json:"stale_count"`
	MissingCount      int    `json:"missing_count"`
	PendingCount      int    `json:"pending_count"`
}

type CockpitValidationCheck struct {
	CheckID         string `json:"check_id"`
	Name            string `json:"name"`
	Kind            string `json:"kind"`
	Category        string `json:"category"`
	Status          string `json:"status"`
	Freshness       string `json:"freshness"`
	Applicability   string `json:"applicability"`
	TargetRef       string `json:"target_ref,omitempty"`
	CandidateSHA    string `json:"candidate_sha,omitempty"`
	ObservedHeadSHA string `json:"observed_head_sha,omitempty"`
	ReceiptID       string `json:"receipt_id,omitempty"`
	AssuranceClass  string `json:"assurance_class,omitempty"`
	Summary         string `json:"summary,omitempty"`
	RecordedAt      string `json:"recorded_at,omitempty"`
	ProvenanceRef   string `json:"provenance_ref"`
}

type CockpitMissingCheck struct {
	CheckID        string `json:"check_id"`
	RequiredByID   string `json:"required_by_id"`
	RequiredByKind string `json:"required_by_kind"`
	Reason         string `json:"reason"`
	ProvenanceRef  string `json:"provenance_ref"`
}

type CockpitPRReadinessPanel struct {
	Verdict               string                    `json:"verdict"`
	GovernedVerdictSource string                    `json:"governed_verdict_source"`
	GovernedVerdictRaw    string                    `json:"governed_verdict_raw"`
	PublicationStatus     string                    `json:"publication_status"`
	RecordedHead          CockpitGitIdentity        `json:"recorded_head"`
	Blockers              []CockpitReadinessBlocker `json:"blockers"`
	Candidates            []CockpitPRCandidate      `json:"candidates"`
}

type CockpitGitIdentity struct {
	Branch              string `json:"branch,omitempty"`
	HeadSHA             string `json:"head_sha,omitempty"`
	TreeSHA             string `json:"tree_sha,omitempty"`
	BaseRef             string `json:"base_ref,omitempty"`
	BaseSHA             string `json:"base_sha,omitempty"`
	ReceiptID           string `json:"receipt_id,omitempty"`
	MatchesObservedHead *bool  `json:"matches_observed_head,omitempty"`
}

type CockpitReadinessBlocker struct {
	BlockerID                string   `json:"blocker_id"`
	Kind                     string   `json:"kind"`
	Severity                 string   `json:"severity"`
	RequiresHumanAction      bool     `json:"requires_human_action"`
	AutonomousRepairPossible bool     `json:"autonomous_repair_possible"`
	Title                    string   `json:"title"`
	Detail                   string   `json:"detail"`
	SubjectID                string   `json:"subject_id,omitempty"`
	ProvenanceRefs           []string `json:"provenance_refs"`
}

type CockpitPRCandidate struct {
	CandidateID        string                    `json:"candidate_id"`
	AgentID            string                    `json:"agent_id"`
	Branch             string                    `json:"branch,omitempty"`
	WorkspaceID        string                    `json:"workspace_id,omitempty"`
	TaskID             string                    `json:"task_id,omitempty"`
	Objective          string                    `json:"objective"`
	ObjectiveState     string                    `json:"objective_state"`
	DeliveryState      string                    `json:"delivery_state"`
	Verdict            string                    `json:"verdict"`
	PublicationStatus  string                    `json:"publication_status"`
	HeadSHA            string                    `json:"head_sha,omitempty"`
	BaseRef            string                    `json:"base_ref,omitempty"`
	BaseSHA            string                    `json:"base_sha,omitempty"`
	RequiredCheckCount int                       `json:"required_check_count"`
	VerifiedCheckCount int                       `json:"verified_check_count"`
	FailedCheckCount   int                       `json:"failed_check_count"`
	StaleCheckCount    int                       `json:"stale_check_count"`
	MissingCheckCount  int                       `json:"missing_check_count"`
	Blockers           []CockpitReadinessBlocker `json:"blockers"`
	ProvenanceRefs     []string                  `json:"provenance_refs"`
}

type CockpitTimelineEntry struct {
	EventID string `json:"event_id"`
	Seq     int64  `json:"seq"`
	TS      string `json:"ts,omitempty"`
	Stream  string `json:"stream,omitempty"`
	Kind    string `json:"kind"`
	Tier    string `json:"tier,omitempty"`
	Actor   string `json:"actor,omitempty"`
	TaskID  string `json:"task_id,omitempty"`
	Summary string `json:"summary"`
}

type CockpitUnknownDisclosure struct {
	Code        string   `json:"code"`
	Panel       string   `json:"panel"`
	Detail      string   `json:"detail"`
	AffectedIDs []string `json:"affected_ids,omitempty"`
}

func (c *CockpitOverview) EnsureNonNilSlices() {
	if c == nil {
		return
	}
	if c.Objectives.Requests == nil {
		c.Objectives.Requests = []CockpitObjectiveItem{}
	}
	for i := range c.Objectives.Requests {
		if c.Objectives.Requests[i].TaskIDs == nil {
			c.Objectives.Requests[i].TaskIDs = []string{}
		}
	}
	if c.Objectives.Obligations == nil {
		c.Objectives.Obligations = []CockpitObligationItem{}
	}
	for i := range c.Objectives.Obligations {
		if c.Objectives.Obligations[i].RequiredProofs == nil {
			c.Objectives.Obligations[i].RequiredProofs = []string{}
		}
		if c.Objectives.Obligations[i].SatisfiedProofs == nil {
			c.Objectives.Obligations[i].SatisfiedProofs = []string{}
		}
		if c.Objectives.Obligations[i].MissingProofs == nil {
			c.Objectives.Obligations[i].MissingProofs = []string{}
		}
	}
	if c.Objectives.Decisions == nil {
		c.Objectives.Decisions = []CockpitDecisionItem{}
	}
	if c.Objectives.RecentVerifiedOutcomes == nil {
		c.Objectives.RecentVerifiedOutcomes = []CockpitVerifiedOutcome{}
	}
	if c.Agents.Deliveries == nil {
		c.Agents.Deliveries = []CockpitAgentDelivery{}
	}
	for i := range c.Agents.Deliveries {
		if c.Agents.Deliveries[i].ProspectivePRScope.TaskIDs == nil {
			c.Agents.Deliveries[i].ProspectivePRScope.TaskIDs = []string{}
		}
		if c.Agents.Deliveries[i].ProspectivePRScope.Components == nil {
			c.Agents.Deliveries[i].ProspectivePRScope.Components = []string{}
		}
		if c.Agents.Deliveries[i].ProspectivePRScope.ObligationIDs == nil {
			c.Agents.Deliveries[i].ProspectivePRScope.ObligationIDs = []string{}
		}
		if c.Agents.Deliveries[i].EvidenceRefs == nil {
			c.Agents.Deliveries[i].EvidenceRefs = []string{}
		}
	}
	if c.ChangeRollup.DiffSummary.ObservedFiles == nil {
		c.ChangeRollup.DiffSummary.ObservedFiles = []CockpitChangedFile{}
	}
	if c.ChangeRollup.DiffSummary.ObservedCommits == nil {
		c.ChangeRollup.DiffSummary.ObservedCommits = []CockpitCommitRef{}
	}
	if c.ChangeRollup.ConflictedOwnership == nil {
		c.ChangeRollup.ConflictedOwnership = []CockpitOwnershipConflict{}
	}
	if c.ChangeRollup.OutstandingScope == nil {
		c.ChangeRollup.OutstandingScope = []CockpitScopeItem{}
	}
	if c.ChangeRollup.UnclassifiedEventIDs == nil {
		c.ChangeRollup.UnclassifiedEventIDs = []string{}
	}
	if c.ChangeRollup.UnclassifiedProofIDs == nil {
		c.ChangeRollup.UnclassifiedProofIDs = []string{}
	}
	if c.ValidationPipeline.RequiredChecks == nil {
		c.ValidationPipeline.RequiredChecks = []CockpitValidationCheck{}
	}
	if c.ValidationPipeline.PlannedChecks == nil {
		c.ValidationPipeline.PlannedChecks = []CockpitValidationCheck{}
	}
	if c.ValidationPipeline.RunningOutcomes == nil {
		c.ValidationPipeline.RunningOutcomes = []CockpitValidationCheck{}
	}
	if c.ValidationPipeline.MissingChecks == nil {
		c.ValidationPipeline.MissingChecks = []CockpitMissingCheck{}
	}
	if c.ValidationPipeline.StaleChecks == nil {
		c.ValidationPipeline.StaleChecks = []CockpitValidationCheck{}
	}
	if c.PRReadiness.Blockers == nil {
		c.PRReadiness.Blockers = []CockpitReadinessBlocker{}
	}
	if c.PRReadiness.Candidates == nil {
		c.PRReadiness.Candidates = []CockpitPRCandidate{}
	}
	for i := range c.PRReadiness.Candidates {
		if c.PRReadiness.Candidates[i].Blockers == nil {
			c.PRReadiness.Candidates[i].Blockers = []CockpitReadinessBlocker{}
		}
		if c.PRReadiness.Candidates[i].ProvenanceRefs == nil {
			c.PRReadiness.Candidates[i].ProvenanceRefs = []string{}
		}
	}
	if c.Timeline == nil {
		c.Timeline = []CockpitTimelineEntry{}
	}
	if c.Unknowns == nil {
		c.Unknowns = []CockpitUnknownDisclosure{}
	}
}

func (s *Snapshot) BuildCockpitOverview() {
	s.EnsureNonNilSlices()

	observedHead := strings.TrimSpace(s.Source.HeadCommit)
	if observedHead == "" {
		observedHead = strings.TrimSpace(s.Source.HeadSHA)
	}
	freshness := strings.TrimSpace(s.Source.Freshness)
	if s.Source.Replayed && strings.TrimSpace(s.Source.CapturedFreshness) != "" {
		freshness = strings.TrimSpace(s.Source.CapturedFreshness)
	}
	if freshness == "" {
		freshness = "disconnected"
	}

	baseRef := ""
	baseSHA := ""
	if s.Source.FixtureBaseline != nil {
		baseRef = strings.TrimSpace(s.Source.FixtureBaseline.Ref)
		baseSHA = strings.TrimSpace(s.Source.FixtureBaseline.Commit)
	}

	ov := &CockpitOverview{
		SchemaVersion: CockpitOverviewSchemaVersion,
		GeneratedAt:   s.GeneratedAt,
		ReadOnly:      true,
		Observation: CockpitObservation{
			Mode:            s.Source.Mode,
			Repository:      s.Source.Repository,
			CheckoutID:      s.Source.CheckoutID,
			Branch:          s.Source.Branch,
			ObservedHeadSHA: observedHead,
			BaseRef:         baseRef,
			BaseSHA:         baseSHA,
			Watermark:       s.Source.Watermark,
			ObservedAt:      s.GeneratedAt,
			Freshness:       freshness,
			Replayed:        s.Source.Replayed,
			Notice:          s.Source.Notice,
		},
	}

	tasksByID := make(map[string]Task, len(s.Tasks))
	sortedTasks := slices.Clone(s.Tasks)
	slices.SortFunc(sortedTasks, func(a, b Task) int { return strings.Compare(a.ID, b.ID) })
	for _, t := range sortedTasks {
		if t.ID != "" {
			tasksByID[t.ID] = t
		}
	}

	proofsByID := make(map[string]Proof, len(s.Proofs))
	proofsByTarget := map[string][]Proof{}
	sortedProofs := slices.Clone(s.Proofs)
	slices.SortFunc(sortedProofs, func(a, b Proof) int { return strings.Compare(a.ID, b.ID) })
	for _, p := range sortedProofs {
		if p.ID != "" {
			proofsByID[p.ID] = p
		}
		if p.TargetRef != "" {
			proofsByTarget[p.TargetRef] = append(proofsByTarget[p.TargetRef], p)
		}
	}

	wsByTask := map[string][]Workspace{}
	wsByOwner := map[string][]Workspace{}
	wsByBranch := map[string][]Workspace{}
	sortedWS := slices.Clone(s.Workspaces)
	slices.SortFunc(sortedWS, func(a, b Workspace) int { return strings.Compare(a.ID, b.ID) })
	for _, w := range sortedWS {
		if w.TaskID != "" {
			wsByTask[w.TaskID] = append(wsByTask[w.TaskID], w)
		}
		if w.Owner != "" {
			wsByOwner[w.Owner] = append(wsByOwner[w.Owner], w)
		}
		if w.Branch != "" {
			wsByBranch[w.Branch] = append(wsByBranch[w.Branch], w)
		}
	}

	obligationsByIntent := map[string][]KnowledgeItem{}
	sortedKnowledge := slices.Clone(s.Knowledge)
	slices.SortFunc(sortedKnowledge, func(a, b KnowledgeItem) int { return strings.Compare(a.ID, b.ID) })
	for _, k := range sortedKnowledge {
		if k.Kind == "obligation" && k.Provenance != "" {
			obligationsByIntent[k.Provenance] = append(obligationsByIntent[k.Provenance], k)
		}
	}

	publishedByTask := map[string]Event{}
	publishedByBranch := map[string]Event{}
	var repoPublishedEvent *Event
	observedCommits := []CockpitCommitRef{}
	seenCommitSHA := map[string]bool{}
	sortedEvents := slices.Clone(s.Events)
	slices.SortFunc(sortedEvents, func(a, b Event) int {
		if a.Seq != b.Seq {
			if a.Seq > b.Seq {
				return -1
			}
			return 1
		}
		return strings.Compare(b.EventID, a.EventID)
	})
	for _, ev := range sortedEvents {
		kindLow := strings.ToLower(strings.TrimSpace(ev.Kind))
		if isPublicationEventKind(kindLow, ev.Payload) {
			if ev.TaskID != "" {
				if _, exists := publishedByTask[ev.TaskID]; !exists {
					publishedByTask[ev.TaskID] = ev
				}
			}
			if b, ok := stringPayloadField(ev.Payload, "branch", "head_branch", "workspace_branch"); ok && b != "" {
				if _, exists := publishedByBranch[b]; !exists {
					publishedByBranch[b] = ev
				}
			}
			if repoPublishedEvent == nil {
				cp := ev
				repoPublishedEvent = &cp
			}
		}
		if sha, ok := stringPayloadField(ev.Payload, "commit_sha", "candidate_sha", "head_sha"); ok && sha != "" && !seenCommitSHA[sha] {
			seenCommitSHA[sha] = true
			branch, _ := stringPayloadField(ev.Payload, "branch", "workspace_branch")
			short := sha
			if len(short) > 12 {
				short = short[:12]
			}
			observedCommits = append(observedCommits, CockpitCommitRef{
				SHA:         sha,
				ShortSHA:    short,
				Subject:     ev.Summary,
				Author:      ev.Actor,
				Branch:      branch,
				TaskID:      ev.TaskID,
				CommittedAt: ev.TS,
			})
		}
	}

	requiredChecks := []CockpitValidationCheck{}
	plannedChecks := []CockpitValidationCheck{}
	runningOutcomes := []CockpitValidationCheck{}
	missingChecks := []CockpitMissingCheck{}
	staleChecks := []CockpitValidationCheck{}
	verifiedProofIDs := map[string]bool{}
	targetFailedChecks := map[string][]CockpitValidationCheck{}
	targetStaleChecks := map[string][]CockpitValidationCheck{}
	targetVerifiedChecks := map[string][]CockpitValidationCheck{}
	targetPendingChecks := map[string][]CockpitValidationCheck{}
	targetMissingChecks := map[string][]CockpitMissingCheck{}

	for _, p := range sortedProofs {
		check := classifyProofAsCheck(p, observedHead)
		switch check.Status {
		case "verified", "passed":
			if check.Freshness == "current" {
				verifiedProofIDs[p.ID] = true
				targetVerifiedChecks[p.TargetRef] = append(targetVerifiedChecks[p.TargetRef], check)
			} else {
				staleChecks = append(staleChecks, check)
				targetStaleChecks[p.TargetRef] = append(targetStaleChecks[p.TargetRef], check)
			}
		case "stale":
			staleChecks = append(staleChecks, check)
			targetStaleChecks[p.TargetRef] = append(targetStaleChecks[p.TargetRef], check)
		case "failed":
			targetFailedChecks[p.TargetRef] = append(targetFailedChecks[p.TargetRef], check)
		case "pending", "running":
			plannedChecks = append(plannedChecks, check)
			targetPendingChecks[p.TargetRef] = append(targetPendingChecks[p.TargetRef], check)
		default:
			if check.Freshness == "stale" || check.Applicability == "unknown_binding" || check.Applicability == "historical_stale_head" {
				staleChecks = append(staleChecks, check)
				targetStaleChecks[p.TargetRef] = append(targetStaleChecks[p.TargetRef], check)
			}
		}

		if p.Kind == "task_verification" || p.Kind == "proof_event" || p.Kind == "governance_validation" {
			requiredChecks = append(requiredChecks, check)
		}
		if p.Kind == "proof_event" || p.Kind == "claim" || p.Kind == "task_verification" {
			runningOutcomes = append(runningOutcomes, check)
		}
		if p.Kind == "approval" {
			requiredChecks = append(requiredChecks, check)
		}
	}

	requests := make([]CockpitObjectiveItem, 0, len(sortedTasks))
	obligations := []CockpitObligationItem{}
	decisions := []CockpitDecisionItem{}
	verifiedOutcomes := []CockpitVerifiedOutcome{}

	for _, k := range sortedKnowledge {
		switch k.Kind {
		case "obligation":
			item := CockpitObligationItem{
				ID:                     k.ID,
				Title:                  k.Title,
				Status:                 normalizeObligationStatus(k.Status),
				IntentRef:              k.Provenance,
				RequiredProofsDeclared: k.RequiredProofs != nil,
				RequiredProofs:         []string{},
				SatisfiedProofs:        []string{},
				MissingProofs:          []string{},
				UpdatedAt:              k.UpdatedAt,
				ProvenanceRef:          "obligation:" + k.ID,
			}
			if k.RequiredProofs != nil {
				reqIDs := sortedUnique(*k.RequiredProofs)
				item.RequiredProofs = reqIDs
				for _, pid := range reqIDs {
					if verifiedProofIDs[pid] {
						item.SatisfiedProofs = append(item.SatisfiedProofs, pid)
					} else {
						item.MissingProofs = append(item.MissingProofs, pid)
						mc := CockpitMissingCheck{
							CheckID:        pid,
							RequiredByID:   k.ID,
							RequiredByKind: "obligation",
							Reason:         fmt.Sprintf("Required proof %q for obligation %q has no current verified receipt.", pid, k.ID),
							ProvenanceRef:  "obligation:" + k.ID,
						}
						missingChecks = append(missingChecks, mc)
						targetMissingChecks[k.ID] = append(targetMissingChecks[k.ID], mc)
						if k.Provenance != "" {
							targetMissingChecks[k.Provenance] = append(targetMissingChecks[k.Provenance], mc)
						}
						plannedChecks = append(plannedChecks, CockpitValidationCheck{
							CheckID:         pid,
							Name:            "Required obligation proof: " + pid,
							Kind:            "obligation_required_proof",
							Category:        "required",
							Status:          "missing",
							Freshness:       "missing",
							Applicability:   "missing",
							TargetRef:       k.ID,
							ObservedHeadSHA: observedHead,
							Summary:         mc.Reason,
							ProvenanceRef:   "obligation:" + k.ID,
						})
					}
				}
			}
			switch {
			case len(item.MissingProofs) > 0:
				item.State = "missing_evidence"
			case item.Status == "satisfied" && (!item.RequiredProofsDeclared || len(item.SatisfiedProofs) == len(item.RequiredProofs)):
				item.State = "verified"
			case item.Status == "open":
				item.State = "planned"
			case item.Status == "unknown":
				item.State = "unknown"
			default:
				item.State = "observed"
			}
			obligations = append(obligations, item)

		case "decision":
			stLow := strings.ToLower(strings.TrimSpace(k.Status))
			needsHuman := stLow == "open" || stLow == "pending" || stLow == "proposed" || stLow == "requires_human"
			decisions = append(decisions, CockpitDecisionItem{
				ID:                  k.ID,
				Title:               k.Title,
				Status:              nonEmptyOrUnknown(k.Status),
				RequiresHumanAction: needsHuman,
				UpdatedAt:           k.UpdatedAt,
				ProvenanceRef:       "decision:" + k.ID,
			})

		case "commitment":
			requests = append(requests, CockpitObjectiveItem{
				ID:            k.ID,
				Kind:          "commitment",
				Title:         k.Title,
				IntentAnchor:  k.Provenance,
				State:         "observed",
				TaskIDs:       []string{},
				UpdatedAt:     k.UpdatedAt,
				ProvenanceRef: "commitment:" + k.ID,
			})
		}
	}

	for _, t := range sortedTasks {
		normSt := NormalizeTaskStatus(t.Status)
		oblIDs := []string{}
		if t.IntentAnchor != "" {
			for _, ob := range obligationsByIntent[t.IntentAnchor] {
				oblIDs = append(oblIDs, ob.ID)
			}
		}
		pIDs := []string{}
		for _, p := range proofsByTarget[t.ID] {
			pIDs = append(pIDs, p.ID)
		}

		objState := classifyTaskObjectiveState(t, targetVerifiedChecks[t.ID], targetFailedChecks[t.ID], targetStaleChecks[t.ID])
		requests = append(requests, CockpitObjectiveItem{
			ID:            t.ID,
			Kind:          "task",
			Title:         t.Title,
			IntentAnchor:  t.IntentAnchor,
			State:         objState,
			Priority:      NormalizePriority(t.Priority),
			Component:     t.Component,
			AssignedAgent: firstNonEmpty(t.AssignedTo, t.Owner),
			TaskIDs:       []string{t.ID},
			BlockedByIDs:  sortedUnique(t.DependsOn),
			ObligationIDs: sortedUnique(oblIDs),
			ProofIDs:      sortedUnique(pIDs),
			UpdatedAt:     t.UpdatedAt,
			ProvenanceRef: "task:" + t.ID,
		})

		if (normSt == "done" || normSt == "closed") && t.VerificationState != "verified" && len(targetVerifiedChecks[t.ID]) == 0 {
			mc := CockpitMissingCheck{
				CheckID:        "missing_verification:" + t.ID,
				RequiredByID:   t.ID,
				RequiredByKind: "task",
				Reason:         fmt.Sprintf("Task %q is marked %s without a current verified proof artifact.", t.ID, normSt),
				ProvenanceRef:  "task:" + t.ID,
			}
			missingChecks = append(missingChecks, mc)
			targetMissingChecks[t.ID] = append(targetMissingChecks[t.ID], mc)
		}
	}

	for _, p := range sortedProofs {
		if verifiedProofIDs[p.ID] && p.Kind != "approval" {
			title := p.Summary
			if t, ok := tasksByID[p.TargetRef]; ok && t.Title != "" {
				title = t.Title
			}
			verifiedOutcomes = append(verifiedOutcomes, CockpitVerifiedOutcome{
				ID:             p.ID,
				Title:          title,
				TargetRef:      p.TargetRef,
				CandidateSHA:   p.CandidateSHA,
				AssuranceClass: p.AssuranceClass,
				RecordedAt:     p.RecordedAt,
				ProvenanceRef:  "proof:" + p.ID,
			})
		}
	}

	conflicts := detectOwnershipConflicts(sortedTasks, sortedWS, s.Agents)
	conflictedTaskIDs := map[string]bool{}
	conflictedBranches := map[string]bool{}
	conflictedAgents := map[string]bool{}
	for _, c := range conflicts {
		switch c.SubjectKind {
		case "task", "custody_fence":
			conflictedTaskIDs[c.SubjectID] = true
		case "branch":
			conflictedBranches[c.SubjectID] = true
		}
		if c.PrimaryCustodian != "" && c.PrimaryCustodian != "unknown" {
			conflictedAgents[c.PrimaryCustodian] = true
		}
		for _, a := range c.ConflictingActors {
			conflictedAgents[a] = true
		}
	}

	outstanding := []CockpitScopeItem{}
	for _, t := range sortedTasks {
		normSt := NormalizeTaskStatus(t.Status)
		switch normSt {
		case "open":
			if strings.TrimSpace(t.AssignedTo) == "" && len(wsByTask[t.ID]) == 0 {
				outstanding = append(outstanding, CockpitScopeItem{
					ID:           t.ID,
					Kind:         "planned_unclaimed",
					Title:        t.Title,
					Status:       normSt,
					Component:    t.Component,
					Reason:       "Planned scope with no active agent custody or workspace binding.",
					BlockedByIDs: sortedUnique(t.DependsOn),
				})
			}
		case "blocked":
			outstanding = append(outstanding, CockpitScopeItem{
				ID:           t.ID,
				Kind:         "blocked_task",
				Title:        t.Title,
				Status:       normSt,
				Component:    t.Component,
				Reason:       "Blocked task preventing downstream PR readiness.",
				BlockedByIDs: sortedUnique(t.DependsOn),
			})
		case "in_progress":
			if len(wsByTask[t.ID]) == 0 {
				outstanding = append(outstanding, CockpitScopeItem{
					ID:        t.ID,
					Kind:      "unattached_task",
					Title:     t.Title,
					Status:    normSt,
					Component: t.Component,
					Reason:    "In-progress task has no observed isolated workspace binding.",
				})
			}
		}
	}
	for _, ob := range obligations {
		if ob.Status == "open" || len(ob.MissingProofs) > 0 {
			reason := "Open acceptance obligation awaiting verification evidence."
			if len(ob.MissingProofs) > 0 {
				reason = fmt.Sprintf("Missing %d required proof receipt(s): %s", len(ob.MissingProofs), strings.Join(ob.MissingProofs, ", "))
			}
			outstanding = append(outstanding, CockpitScopeItem{
				ID:     ob.ID,
				Kind:   "open_obligation",
				Title:  ob.Title,
				Status: ob.Status,
				Reason: reason,
			})
		}
	}

	var unclassifiedEvents, unclassifiedProofs []string
	if s.Capsules != nil {
		unclassifiedEvents = slices.Clone(s.Capsules.UnclassifiedEvents)
		unclassifiedProofs = slices.Clone(s.Capsules.UnclassifiedProofs)
	} else {
		for _, ev := range sortedEvents {
			if ev.TaskID == "" || tasksByID[ev.TaskID].ID == "" {
				unclassifiedEvents = append(unclassifiedEvents, ev.EventID)
			}
		}
		for _, p := range sortedProofs {
			if p.TargetRef == "" || (tasksByID[p.TargetRef].ID == "" && len(obligationsByIntent[p.TargetRef]) == 0) {
				unclassifiedProofs = append(unclassifiedProofs, p.ID)
			}
		}
	}

	diffAvailability := "unavailable"
	diffNotice := "File and line diff statistics are unavailable from database-only snapshot observations."
	var commitsCountPtr *int
	if len(observedCommits) > 0 {
		diffAvailability = "partial"
		n := len(observedCommits)
		commitsCountPtr = &n
		diffNotice = "Observed commit references from recorded events; file/line diff statistics require local Git worktree inspection."
	}

	deliveries := []CockpitAgentDelivery{}
	candidates := []CockpitPRCandidate{}
	repoBlockers := []CockpitReadinessBlocker{}
	seenAgentWS := map[string]bool{}

	sortedAgents := slices.Clone(s.Agents)
	slices.SortFunc(sortedAgents, func(a, b Agent) int { return strings.Compare(a.AgentID, b.AgentID) })

	for _, ag := range sortedAgents {

		var matchedWS *Workspace
		if wsList := wsByOwner[ag.AgentID]; len(wsList) > 0 {
			for i := range wsList {
				if ag.WorkspaceBranch != "" && wsList[i].Branch == ag.WorkspaceBranch {
					matchedWS = &wsList[i]
					break
				}
			}
			if matchedWS == nil {
				matchedWS = &wsList[0]
			}
		}
		if matchedWS == nil && ag.WorkspaceBranch != "" {
			if wsList := wsByBranch[ag.WorkspaceBranch]; len(wsList) > 0 {
				matchedWS = &wsList[0]
			}
		}

		wsID := ""
		worktreeID := ""
		branch := strings.TrimSpace(ag.WorkspaceBranch)
		wsStatus := ""
		var leaseGen int64
		leaseExp := ag.LeaseExpiresAt
		custody := "unknown"
		if matchedWS != nil {
			seenAgentWS[matchedWS.ID] = true
			wsID = matchedWS.ID
			worktreeID = matchedWS.WorktreeID
			if branch == "" {
				branch = strings.TrimSpace(matchedWS.Branch)
			}
			wsStatus = matchedWS.Status
			leaseGen = matchedWS.LeaseGeneration
			if leaseExp == "" {
				leaseExp = matchedWS.LeaseExpiresAt
			}
			custody = deriveWorkspaceCustody(*matchedWS)
		}

		taskID := strings.TrimSpace(ag.CurrentTaskID)
		if taskID == "" && matchedWS != nil && matchedWS.Status != "retired" {
			taskID = strings.TrimSpace(matchedWS.TaskID)
		}
		objective := strings.TrimSpace(ag.CurrentTaskTitle)
		intentAnchor := ""
		var linkedTask *Task
		if taskID != "" {
			if t, ok := tasksByID[taskID]; ok {
				cp := t
				linkedTask = &cp
				if objective == "" {
					objective = strings.TrimSpace(t.Title)
				}
				intentAnchor = t.IntentAnchor
				if custody == "unknown" {
					switch t.LeaseState {
					case "active":
						custody = "active_lease"
					case "stale":
						custody = "stale_lease"
					}
				}
			}
		}

		objState := "recorded"
		if objective == "" {
			objState = "unknown"
			objective = "unknown"
		}

		if conflictedTaskIDs[taskID] || (branch != "" && conflictedBranches[branch]) || conflictedAgents[ag.AgentID] {
			custody = "conflicted"
		}

		scopeTaskIDs := []string{}
		scopeComponents := []string{}
		scopeOblIDs := []string{}
		if taskID != "" {
			scopeTaskIDs = append(scopeTaskIDs, taskID)
		}
		if linkedTask != nil {
			if linkedTask.Component != "" {
				scopeComponents = append(scopeComponents, linkedTask.Component)
			}
			if linkedTask.IntentAnchor != "" {
				for _, ob := range obligationsByIntent[linkedTask.IntentAnchor] {
					scopeOblIDs = append(scopeOblIDs, ob.ID)
				}
			}
		}

		cand, phase, evidenceRefs := evaluateCandidateReadiness(
			ag.AgentID, wsID, branch, baseRef, baseSHA, observedHead,
			taskID, objective, objState, linkedTask, custody,
			targetVerifiedChecks, targetFailedChecks, targetStaleChecks, targetPendingChecks, targetMissingChecks,
			obligationsByIntent, publishedByTask, publishedByBranch, conflicts, s.Source.Freshness,
		)

		scopeState := "unknown"
		switch phase {
		case "planned":
			scopeState = "planned"
		case "ready", "published":
			scopeState = "verified"
		case "partial", "blocked", "validation_failed", "stale_check":
			scopeState = "observed"
		}

		deliveries = append(deliveries, CockpitAgentDelivery{
			AgentID:                ag.AgentID,
			Status:                 nonEmptyOrUnknown(ag.Status),
			TrustLevel:             ag.TrustLevel,
			LastSeenAt:             ag.LastSeenAt,
			WorkspaceID:            wsID,
			WorktreeID:             worktreeID,
			Branch:                 branch,
			WorkspaceStatus:        wsStatus,
			CustodyState:           custody,
			LeaseExpiresAt:         leaseExp,
			LeaseGeneration:        leaseGen,
			RecordedObjectiveState: objState,
			CurrentTaskID:          taskID,
			CurrentObjective:       objective,
			IntentAnchor:           intentAnchor,
			ProspectivePRScope: CockpitPRScope{
				Branch:        branch,
				TargetBase:    baseRef,
				TaskIDs:       sortedUnique(scopeTaskIDs),
				Components:    sortedUnique(scopeComponents),
				ObligationIDs: sortedUnique(scopeOblIDs),
				ScopeState:    scopeState,
			},
			DeliveryPhase: phase,
			BlockerCount:  len(cand.Blockers),
			EvidenceRefs:  sortedUnique(evidenceRefs),
			ProvenanceRef: "agent:" + ag.AgentID,
		})
		candidates = append(candidates, cand)
	}

	for _, w := range sortedWS {
		if seenAgentWS[w.ID] {
			continue
		}
		agentID := strings.TrimSpace(w.Owner)
		if agentID == "" {
			agentID = "unassigned"
		}
		taskID := strings.TrimSpace(w.TaskID)
		objective := ""
		intentAnchor := ""
		var linkedTask *Task
		if taskID != "" {
			if t, ok := tasksByID[taskID]; ok {
				cp := t
				linkedTask = &cp
				objective = strings.TrimSpace(t.Title)
				intentAnchor = t.IntentAnchor
			}
		}
		objState := "recorded"
		if objective == "" {
			objState = "unknown"
			objective = "unknown"
		}
		custody := deriveWorkspaceCustody(w)
		if conflictedTaskIDs[taskID] || (w.Branch != "" && conflictedBranches[w.Branch]) {
			custody = "conflicted"
		}

		cand, phase, evidenceRefs := evaluateCandidateReadiness(
			agentID, w.ID, w.Branch, baseRef, baseSHA, observedHead,
			taskID, objective, objState, linkedTask, custody,
			targetVerifiedChecks, targetFailedChecks, targetStaleChecks, targetPendingChecks, targetMissingChecks,
			obligationsByIntent, publishedByTask, publishedByBranch, conflicts, s.Source.Freshness,
		)

		scopeTaskIDs := []string{}
		scopeComponents := []string{}
		scopeOblIDs := []string{}
		if taskID != "" {
			scopeTaskIDs = append(scopeTaskIDs, taskID)
		}
		if linkedTask != nil && linkedTask.Component != "" {
			scopeComponents = append(scopeComponents, linkedTask.Component)
		}
		if intentAnchor != "" {
			for _, ob := range obligationsByIntent[intentAnchor] {
				scopeOblIDs = append(scopeOblIDs, ob.ID)
			}
		}
		scopeState := "unknown"
		switch phase {
		case "planned":
			scopeState = "planned"
		case "ready", "published":
			scopeState = "verified"
		case "partial", "blocked", "validation_failed", "stale_check":
			scopeState = "observed"
		}

		deliveries = append(deliveries, CockpitAgentDelivery{
			AgentID:                agentID,
			Status:                 nonEmptyOrUnknown(w.Status),
			WorkspaceID:            w.ID,
			WorktreeID:             w.WorktreeID,
			Branch:                 w.Branch,
			WorkspaceStatus:        w.Status,
			CustodyState:           custody,
			LeaseExpiresAt:         w.LeaseExpiresAt,
			LeaseGeneration:        w.LeaseGeneration,
			RecordedObjectiveState: objState,
			CurrentTaskID:          taskID,
			CurrentObjective:       objective,
			IntentAnchor:           intentAnchor,
			ProspectivePRScope: CockpitPRScope{
				Branch:        w.Branch,
				TargetBase:    baseRef,
				TaskIDs:       sortedUnique(scopeTaskIDs),
				Components:    sortedUnique(scopeComponents),
				ObligationIDs: sortedUnique(scopeOblIDs),
				ScopeState:    scopeState,
			},
			DeliveryPhase: phase,
			BlockerCount:  len(cand.Blockers),
			EvidenceRefs:  sortedUnique(evidenceRefs),
			ProvenanceRef: "workspace:" + w.ID,
		})
		candidates = append(candidates, cand)
	}

	coveredTaskIDs := map[string]bool{}
	for _, c := range candidates {
		if c.TaskID != "" {
			coveredTaskIDs[c.TaskID] = true
		}
	}
	for _, t := range sortedTasks {
		if coveredTaskIDs[t.ID] {
			continue
		}
		cp := t
		cand, _, _ := evaluateCandidateReadiness(
			firstNonEmpty(t.AssignedTo, "unassigned"), "", "", baseRef, baseSHA, observedHead,
			t.ID, t.Title, "recorded", &cp, "unclaimed",
			targetVerifiedChecks, targetFailedChecks, targetStaleChecks, targetPendingChecks, targetMissingChecks,
			obligationsByIntent, publishedByTask, publishedByBranch, conflicts, s.Source.Freshness,
		)
		candidates = append(candidates, cand)
	}

	repoBlockers = buildRepositoryBlockers(sortedTasks, obligations, conflicts, requiredChecks, staleChecks, missingChecks, s.Source.Freshness)

	hasFailed := false
	hasStale := len(staleChecks) > 0
	verifiedCount := 0
	failedCount := 0
	for _, chk := range requiredChecks {
		switch chk.Status {
		case "failed":
			hasFailed = true
			failedCount++
		case "verified", "passed":
			if chk.Freshness == "current" {
				verifiedCount++
			}
		}
	}

	evFreshState := "unknown"
	switch {
	case freshness == "disconnected":
		evFreshState = "unknown"
	case failedCount > 0:
		evFreshState = "failed"
	case len(staleChecks) > 0 || freshness == "stale":
		evFreshState = "stale"
	case len(missingChecks) > 0 || len(plannedChecks) > 0:
		evFreshState = "incomplete"
	case verifiedCount > 0:
		evFreshState = "current"
	}

	repoVerdict := "unknown"
	verdictSource := "unrecorded"
	verdictRaw := "unrecorded"
	pubStatus := "unknown"

	if repoPublishedEvent != nil && len(repoBlockers) == 0 && !hasFailed && !hasStale && len(missingChecks) == 0 {
		repoVerdict = "published"
		verdictSource = "kernel_proofs"
		verdictRaw = repoPublishedEvent.Kind
		pubStatus = "published"
	} else if hasFailed {
		repoVerdict = "failed"
		verdictSource = "kernel_proofs"
		verdictRaw = "validation_failed"
		pubStatus = "blocked"
	} else if hasStale {
		repoVerdict = "stale"
		verdictSource = "kernel_proofs"
		verdictRaw = "stale_evidence"
		pubStatus = "blocked"
	} else if len(repoBlockers) > 0 {
		repoVerdict = "blocked"
		verdictSource = "kernel_proofs"
		verdictRaw = fmt.Sprintf("blocked_by_%d_items", len(repoBlockers))
		pubStatus = "blocked"
	} else if verifiedCount > 0 && freshness != "disconnected" && freshness != "stale" && len(sortedTasks) > 0 {
		repoVerdict = "ready"
		verdictSource = "kernel_proofs"
		verdictRaw = "verified_current_head"
		pubStatus = "not_published"
	} else if repoPublishedEvent != nil {
		pubStatus = "published"
	} else if len(sortedTasks) > 0 {
		pubStatus = "not_published"
	}

	unknowns := []CockpitUnknownDisclosure{}
	if freshness == "disconnected" || freshness == "degraded" || freshness == "stale" {
		unknowns = append(unknowns, CockpitUnknownDisclosure{
			Code:   "observation_freshness_" + freshness,
			Panel:  "observation",
			Detail: fmt.Sprintf("Snapshot freshness is %q; readiness and validation claims cannot be treated as current.", freshness),
		})
	}
	if s.EventCoverage != nil && s.EventCoverage.HasUnresolvedHistory() {
		unknowns = append(unknowns, CockpitUnknownDisclosure{
			Code:   "event_history_incomplete",
			Panel:  "validation_pipeline",
			Detail: fmt.Sprintf("Event stream audit reports %d gap(s), %d unusable row(s), and %d invalid payload(s).", s.EventCoverage.GapCount, s.EventCoverage.UnusableRows, s.EventCoverage.InvalidPayloads),
		})
	}
	var unknownObjAgents []string
	for _, d := range deliveries {
		if d.RecordedObjectiveState == "unknown" {
			unknownObjAgents = append(unknownObjAgents, d.AgentID)
		}
	}
	if len(unknownObjAgents) > 0 {
		unknowns = append(unknowns, CockpitUnknownDisclosure{
			Code:        "unrecorded_agent_objective",
			Panel:       "agents",
			Detail:      "One or more agents have no recorded current task or objective in Decapod state; labeled unknown rather than inferred.",
			AffectedIDs: sortedUnique(unknownObjAgents),
		})
	}
	if diffAvailability != "observed" {
		unknowns = append(unknowns, CockpitUnknownDisclosure{
			Code:   "diff_rollup_" + diffAvailability,
			Panel:  "change_rollup",
			Detail: diffNotice,
		})
	}
	if verdictSource == "unrecorded" {
		unknowns = append(unknowns, CockpitUnknownDisclosure{
			Code:   "governed_pr_verdict_unrecorded",
			Panel:  "pr_readiness",
			Detail: "No canonical governance.json or passing candidate-bound validation verdict is recorded for the observed head.",
		})
	}

	timelineLimit := len(sortedEvents)
	if timelineLimit > 40 {
		timelineLimit = 40
	}
	timeline := make([]CockpitTimelineEntry, 0, timelineLimit)
	for i := 0; i < timelineLimit; i++ {
		ev := sortedEvents[i]
		timeline = append(timeline, CockpitTimelineEntry{
			EventID: ev.EventID,
			Seq:     ev.Seq,
			TS:      ev.TS,
			Stream:  ev.Stream,
			Kind:    ev.Kind,
			Tier:    ev.Tier,
			Actor:   ev.Actor,
			TaskID:  ev.TaskID,
			Summary: ev.Summary,
		})
	}

	ov.Objectives = CockpitObjectivesPanel{
		Requests:               requests,
		Obligations:            obligations,
		Decisions:              decisions,
		RecentVerifiedOutcomes: verifiedOutcomes,
	}
	ov.Agents = CockpitAgentsPanel{
		Deliveries: deliveries,
	}
	ov.ChangeRollup = CockpitChangeRollupPanel{
		DiffSummary: CockpitDiffSummary{
			Availability:    diffAvailability,
			CommitsCount:    commitsCountPtr,
			ObservedFiles:   []CockpitChangedFile{},
			ObservedCommits: observedCommits,
			Notice:          diffNotice,
		},
		ConflictedOwnership:  conflicts,
		OutstandingScope:     outstanding,
		UnclassifiedEventIDs: sortedUnique(unclassifiedEvents),
		UnclassifiedProofIDs: sortedUnique(unclassifiedProofs),
	}
	ov.ValidationPipeline = CockpitValidationPanel{
		EvidenceFreshness: CockpitEvidenceFreshness{
			OverallState:      evFreshState,
			ObservedHeadSHA:   observedHead,
			SnapshotFreshness: freshness,
			SnapshotAgeBasis:  s.GeneratedAt,
			VerifiedCount:     verifiedCount,
			FailedCount:       failedCount,
			StaleCount:        len(staleChecks),
			MissingCount:      len(missingChecks),
			PendingCount:      len(plannedChecks),
		},
		RequiredChecks:  requiredChecks,
		PlannedChecks:   plannedChecks,
		RunningOutcomes: runningOutcomes,
		MissingChecks:   missingChecks,
		StaleChecks:     staleChecks,
	}
	ov.PRReadiness = CockpitPRReadinessPanel{
		Verdict:               repoVerdict,
		GovernedVerdictSource: verdictSource,
		GovernedVerdictRaw:    verdictRaw,
		PublicationStatus:     pubStatus,
		RecordedHead: CockpitGitIdentity{
			Branch:  s.Source.Branch,
			HeadSHA: observedHead,
			BaseRef: baseRef,
			BaseSHA: baseSHA,
		},
		Blockers:   repoBlockers,
		Candidates: candidates,
	}
	ov.Timeline = timeline
	ov.Unknowns = unknowns

	ov.RecomputeSummary()
	ov.EnsureNonNilSlices()
	s.CockpitOverview = ov
}

func (c *CockpitOverview) RecomputeSummary() {
	if c == nil {
		return
	}
	var sum CockpitSummary
	sum.AcceptedObjectivesTotal = len(c.Objectives.Requests)
	for _, ob := range c.Objectives.Obligations {
		if ob.Status == "open" || len(ob.MissingProofs) > 0 {
			sum.RemainingObligations++
		}
	}
	for _, req := range c.Objectives.Requests {
		if req.State == "blocked" {
			sum.BlockedItems++
		}
	}
	for _, ag := range c.Agents.Deliveries {
		if ag.Status == "active" {
			sum.ActiveAgents++
		}
		if ag.RecordedObjectiveState == "unknown" {
			sum.UnknownObjectiveAgents++
		}
	}
	sum.ConflictedOwnershipCount = len(c.ChangeRollup.ConflictedOwnership)
	sum.RequiredChecksTotal = len(c.ValidationPipeline.RequiredChecks)
	sum.VerifiedChecks = c.ValidationPipeline.EvidenceFreshness.VerifiedCount
	sum.FailedChecks = c.ValidationPipeline.EvidenceFreshness.FailedCount
	sum.StaleChecks = len(c.ValidationPipeline.StaleChecks)
	sum.MissingChecks = len(c.ValidationPipeline.MissingChecks)
	for _, cand := range c.PRReadiness.Candidates {
		switch cand.Verdict {
		case "ready":
			sum.PRReadyCount++
		case "published":
			sum.PRPublishedCount++
		case "blocked", "failed", "stale":
			sum.PRBlockedCount++
		default:
			sum.PRUnknownCount++
		}
	}
	sum.RecentVerifiedOutcomes = len(c.Objectives.RecentVerifiedOutcomes)
	c.Summary = sum
}

func classifyProofAsCheck(p Proof, observedHead string) CockpitValidationCheck {
	status := strings.ToLower(strings.TrimSpace(p.Status))
	if status == "" {
		status = "unknown"
	}
	app := strings.TrimSpace(p.Applicability)
	candApp := strings.ToLower(strings.TrimSpace(p.CandidateApplicability))

	fresh := "unknown"
	if status == "failed" {
		fresh = "current"
		if app == "" {
			app = "failed"
		}
	} else if status == "stale" || app == "historical_stale_head" {
		status = "stale"
		fresh = "stale"
		if app == "" {
			app = "historical_stale_head"
		}
	} else if candApp == "unknown" || app == "unknown_binding" {
		fresh = "unknown"
		if status == "verified" || status == "passed" {
			status = "unverified"
		}
		if app == "" {
			app = "unknown_binding"
		}
	} else if observedHead != "" && p.CandidateSHA != "" && !shaMatches(p.CandidateSHA, observedHead) {
		status = "stale"
		fresh = "stale"
		app = "historical_stale_head"
	} else if status == "verified" || status == "passed" || status == "approved" {
		if p.Kind == "approval" {
			fresh = "current"
			if app == "" {
				app = "approval_only"
			}
		} else if p.CandidateSHA != "" || p.CanonicalBound || app == "current_verified" {
			fresh = "current"
			if app == "" {
				app = "current_verified"
			}
		} else {
			fresh = "unknown"
			status = "unverified"
			app = "unknown_binding"
		}
	} else if status == "pending" || status == "running" {
		fresh = "current"
		if app == "" {
			app = "pending"
		}
	}

	cat := "observed"
	if p.Kind == "task_verification" || p.Kind == "governance_validation" || p.Kind == "approval" {
		cat = "required"
	} else if status == "pending" || status == "running" {
		cat = "planned"
	}

	name := p.Summary
	if strings.TrimSpace(name) == "" {
		name = p.ID
	}

	return CockpitValidationCheck{
		CheckID:         p.ID,
		Name:            name,
		Kind:            nonEmptyOrUnknown(p.Kind),
		Category:        cat,
		Status:          status,
		Freshness:       fresh,
		Applicability:   nonEmptyOrUnknown(app),
		TargetRef:       p.TargetRef,
		CandidateSHA:    p.CandidateSHA,
		ObservedHeadSHA: firstNonEmpty(p.ObservationHeadSHA, observedHead),
		ReceiptID:       p.ReceiptID,
		AssuranceClass:  p.AssuranceClass,
		Summary:         p.Summary,
		RecordedAt:      p.RecordedAt,
		ProvenanceRef:   "proof:" + p.ID,
	}
}

func shaMatches(candidate, observed string) bool {
	c := strings.ToLower(strings.TrimSpace(candidate))
	o := strings.ToLower(strings.TrimSpace(observed))
	if c == "" || o == "" {
		return false
	}
	if c == o {
		return true
	}

	if len(c) >= 7 && len(o) >= 7 {
		if strings.HasPrefix(o, c) || strings.HasPrefix(c, o) {
			return true
		}
	}
	return false
}

func classifyTaskObjectiveState(t Task, verified, failed, stale []CockpitValidationCheck) string {
	norm := NormalizeTaskStatus(t.Status)
	switch norm {
	case "blocked":
		return "blocked"
	case "done", "closed":
		if len(failed) > 0 {
			return "blocked"
		}
		if len(stale) > 0 {
			return "claimed_unverified"
		}
		if t.VerificationState == "verified" || len(verified) > 0 {
			return "verified"
		}
		return "claimed_unverified"
	case "in_progress":
		return "in_progress"
	case "open":
		return "planned"
	default:
		return "unknown"
	}
}

func deriveWorkspaceCustody(w Workspace) string {
	if strings.TrimSpace(w.CustodyState) != "" {
		return strings.TrimSpace(w.CustodyState)
	}
	switch strings.ToLower(strings.TrimSpace(w.Status)) {
	case "active":
		return "active_lease"
	case "retired":
		return "retired_custody"
	case "idle":
		return "stale_lease"
	default:
		return "unknown"
	}
}

func detectOwnershipConflicts(tasks []Task, workspaces []Workspace, agents []Agent) []CockpitOwnershipConflict {
	out := []CockpitOwnershipConflict{}
	seen := map[string]bool{}

	tasksByID := make(map[string]Task, len(tasks))
	for _, t := range tasks {
		tasksByID[t.ID] = t
	}

	activeWSByTask := map[string][]Workspace{}
	activeWSByBranch := map[string][]Workspace{}
	for _, w := range workspaces {
		if strings.EqualFold(w.Status, "retired") {
			continue
		}
		if w.TaskID != "" {
			activeWSByTask[w.TaskID] = append(activeWSByTask[w.TaskID], w)
		}
		if w.Branch != "" {
			activeWSByBranch[w.Branch] = append(activeWSByBranch[w.Branch], w)
		}
	}

	taskIDs := make([]string, 0, len(activeWSByTask))
	for tid := range activeWSByTask {
		taskIDs = append(taskIDs, tid)
	}
	slices.Sort(taskIDs)
	for _, tid := range taskIDs {
		wsList := activeWSByTask[tid]
		owners := []string{}
		refs := []string{"task:" + tid}
		for _, w := range wsList {
			if w.Owner != "" {
				owners = append(owners, w.Owner)
			}
			refs = append(refs, "workspace:"+w.ID)
		}
		uniqueOwners := sortedUnique(owners)
		t := tasksByID[tid]
		primary := firstNonEmpty(t.AssignedTo, t.Owner, firstOrEmpty(uniqueOwners), "unknown")

		if len(uniqueOwners) > 1 {
			id := "conflict:task:" + tid
			if !seen[id] {
				seen[id] = true
				out = append(out, CockpitOwnershipConflict{
					ConflictID:        id,
					SubjectKind:       "task",
					SubjectID:         tid,
					Title:             firstNonEmpty(t.Title, tid),
					PrimaryCustodian:  primary,
					ConflictingActors: uniqueOwners,
					Reason:            fmt.Sprintf("Multiple non-retired workspaces claim task %q (%s).", tid, strings.Join(uniqueOwners, ", ")),
					ProvenanceRefs:    sortedUnique(refs),
				})
			}
		}

		for _, w := range wsList {
			if t.ID != "" && t.AssignedTo != "" && w.Owner != "" && w.Owner != t.AssignedTo {
				id := fmt.Sprintf("conflict:custody:%s:%s", tid, w.ID)
				if !seen[id] {
					seen[id] = true
					out = append(out, CockpitOwnershipConflict{
						ConflictID:        id,
						SubjectKind:       "custody_fence",
						SubjectID:         tid,
						Title:             firstNonEmpty(t.Title, tid),
						PrimaryCustodian:  t.AssignedTo,
						ConflictingActors: sortedUnique([]string{t.AssignedTo, w.Owner}),
						Reason:            fmt.Sprintf("Workspace %q owner %q differs from task primary custody %q.", w.ID, w.Owner, t.AssignedTo),
						ProvenanceRefs:    []string{"task:" + tid, "workspace:" + w.ID},
					})
				}
			}
			if t.ID != "" && w.LeaseGeneration > 0 && t.LeaseGeneration > 0 && int(w.LeaseGeneration) != t.LeaseGeneration {
				id := fmt.Sprintf("conflict:lease_gen:%s:%s", tid, w.ID)
				if !seen[id] {
					seen[id] = true
					out = append(out, CockpitOwnershipConflict{
						ConflictID:        id,
						SubjectKind:       "custody_fence",
						SubjectID:         tid,
						Title:             firstNonEmpty(t.Title, tid),
						PrimaryCustodian:  primary,
						ConflictingActors: sortedUnique([]string{t.AssignedTo, w.Owner}),
						Reason:            fmt.Sprintf("Workspace lease generation (%d) does not match task lease generation (%d).", w.LeaseGeneration, t.LeaseGeneration),
						ProvenanceRefs:    []string{"task:" + tid, "workspace:" + w.ID},
					})
				}
			}
		}
	}

	branchNames := make([]string, 0, len(activeWSByBranch))
	for br := range activeWSByBranch {
		branchNames = append(branchNames, br)
	}
	slices.Sort(branchNames)
	for _, br := range branchNames {
		wsList := activeWSByBranch[br]
		owners := []string{}
		refs := []string{}
		for _, w := range wsList {
			if w.Owner != "" {
				owners = append(owners, w.Owner)
			}
			refs = append(refs, "workspace:"+w.ID)
		}
		uniqueOwners := sortedUnique(owners)
		if len(uniqueOwners) > 1 {
			id := "conflict:branch:" + br
			if !seen[id] {
				seen[id] = true
				out = append(out, CockpitOwnershipConflict{
					ConflictID:        id,
					SubjectKind:       "branch",
					SubjectID:         br,
					Title:             br,
					PrimaryCustodian:  uniqueOwners[0],
					ConflictingActors: uniqueOwners,
					Reason:            fmt.Sprintf("Branch %q is referenced by multiple active workspaces (%s).", br, strings.Join(uniqueOwners, ", ")),
					ProvenanceRefs:    sortedUnique(refs),
				})
			}
		}
	}

	agentsByTask := map[string][]string{}
	for _, a := range agents {
		if a.Status != "stale" && a.CurrentTaskID != "" {
			agentsByTask[a.CurrentTaskID] = append(agentsByTask[a.CurrentTaskID], a.AgentID)
		}
	}
	aTaskIDs := make([]string, 0, len(agentsByTask))
	for tid := range agentsByTask {
		aTaskIDs = append(aTaskIDs, tid)
	}
	slices.Sort(aTaskIDs)
	for _, tid := range aTaskIDs {
		actors := sortedUnique(agentsByTask[tid])
		if len(actors) > 1 {
			id := "conflict:task:" + tid
			if !seen[id] {
				seen[id] = true
				t := tasksByID[tid]
				refs := []string{"task:" + tid}
				for _, act := range actors {
					refs = append(refs, "agent:"+act)
				}
				out = append(out, CockpitOwnershipConflict{
					ConflictID:        id,
					SubjectKind:       "task",
					SubjectID:         tid,
					Title:             firstNonEmpty(t.Title, tid),
					PrimaryCustodian:  firstNonEmpty(t.AssignedTo, actors[0]),
					ConflictingActors: actors,
					Reason:            fmt.Sprintf("Multiple active agents (%s) report custody of task %q.", strings.Join(actors, ", "), tid),
					ProvenanceRefs:    sortedUnique(refs),
				})
			}
		}
	}

	return out
}

func evaluateCandidateReadiness(
	agentID, wsID, branch, baseRef, baseSHA, observedHead string,
	taskID, objective, objState string,
	linkedTask *Task,
	custody string,
	targetVerified, targetFailed, targetStale, targetPending map[string][]CockpitValidationCheck,
	targetMissing map[string][]CockpitMissingCheck,
	obligationsByIntent map[string][]KnowledgeItem,
	publishedByTask, publishedByBranch map[string]Event,
	conflicts []CockpitOwnershipConflict,
	sourceFreshness string,
) (CockpitPRCandidate, string, []string) {
	blockers := []CockpitReadinessBlocker{}
	evRefs := []string{}
	provRefs := []string{}
	if agentID != "" && agentID != "unassigned" {
		provRefs = append(provRefs, "agent:"+agentID)
	}
	if wsID != "" {
		provRefs = append(provRefs, "workspace:"+wsID)
	}
	if taskID != "" {
		provRefs = append(provRefs, "task:"+taskID)
	}

	verified := append([]CockpitValidationCheck{}, targetVerified[taskID]...)
	failed := append([]CockpitValidationCheck{}, targetFailed[taskID]...)
	stale := append([]CockpitValidationCheck{}, targetStale[taskID]...)
	pending := append([]CockpitValidationCheck{}, targetPending[taskID]...)
	missing := append([]CockpitMissingCheck{}, targetMissing[taskID]...)

	if linkedTask != nil && linkedTask.IntentAnchor != "" {
		missing = append(missing, targetMissing[linkedTask.IntentAnchor]...)
		for _, ob := range obligationsByIntent[linkedTask.IntentAnchor] {
			if strings.EqualFold(ob.Status, "open") {
				blockers = append(blockers, CockpitReadinessBlocker{
					BlockerID:                "blocker:obligation:" + ob.ID,
					Kind:                     "open_obligation",
					Severity:                 "high",
					RequiresHumanAction:      true,
					AutonomousRepairPossible: false,
					Title:                    "Open acceptance obligation: " + ob.Title,
					Detail:                   firstNonEmpty(ob.Content, "Obligation remains open."),
					SubjectID:                ob.ID,
					ProvenanceRefs:           []string{"obligation:" + ob.ID},
				})
				provRefs = append(provRefs, "obligation:"+ob.ID)
			}
		}
	}

	for _, f := range failed {
		evRefs = append(evRefs, f.CheckID)
		blockers = append(blockers, CockpitReadinessBlocker{
			BlockerID:                "blocker:failed:" + f.CheckID,
			Kind:                     "failed_validation",
			Severity:                 "critical",
			RequiresHumanAction:      false,
			AutonomousRepairPossible: true,
			Title:                    "Failed check: " + f.Name,
			Detail:                   firstNonEmpty(f.Summary, "Validation check failed."),
			SubjectID:                f.CheckID,
			ProvenanceRefs:           []string{f.ProvenanceRef},
		})
	}
	for _, st := range stale {
		evRefs = append(evRefs, st.CheckID)
		kind := "stale_check"
		title := "Stale check: " + st.Name
		if st.Applicability == "unknown_binding" {
			kind = "unknown_candidate_binding"
			title = "Unbound check candidate: " + st.Name
		}
		blockers = append(blockers, CockpitReadinessBlocker{
			BlockerID:                "blocker:stale:" + st.CheckID,
			Kind:                     kind,
			Severity:                 "high",
			RequiresHumanAction:      false,
			AutonomousRepairPossible: true,
			Title:                    title,
			Detail:                   fmt.Sprintf("Applicability is %s (candidate=%s, head=%s).", st.Applicability, nonEmptyOrUnknown(st.CandidateSHA), nonEmptyOrUnknown(st.ObservedHeadSHA)),
			SubjectID:                st.CheckID,
			ProvenanceRefs:           []string{st.ProvenanceRef},
		})
	}
	for _, mc := range missing {
		blockers = append(blockers, CockpitReadinessBlocker{
			BlockerID:                "blocker:missing:" + mc.CheckID,
			Kind:                     "missing_check",
			Severity:                 "high",
			RequiresHumanAction:      false,
			AutonomousRepairPossible: true,
			Title:                    "Missing required proof: " + mc.CheckID,
			Detail:                   mc.Reason,
			SubjectID:                mc.RequiredByID,
			ProvenanceRefs:           []string{mc.ProvenanceRef},
		})
	}
	for _, v := range verified {
		evRefs = append(evRefs, v.CheckID)
	}
	for _, p := range pending {
		evRefs = append(evRefs, p.CheckID)
	}

	if custody == "conflicted" {
		for _, c := range conflicts {
			if (taskID != "" && c.SubjectID == taskID) || (branch != "" && c.SubjectID == branch) || slices.Contains(c.ConflictingActors, agentID) {
				blockers = append(blockers, CockpitReadinessBlocker{
					BlockerID:                "blocker:" + c.ConflictID,
					Kind:                     "ownership_conflict",
					Severity:                 "critical",
					RequiresHumanAction:      true,
					AutonomousRepairPossible: false,
					Title:                    "Conflicted ownership on " + c.SubjectID,
					Detail:                   c.Reason,
					SubjectID:                c.SubjectID,
					ProvenanceRefs:           c.ProvenanceRefs,
				})
			}
		}
	}
	if custody == "stale_lease" || (linkedTask != nil && linkedTask.LeaseState == "stale") {
		blockers = append(blockers, CockpitReadinessBlocker{
			BlockerID:                "blocker:stale_lease:" + firstNonEmpty(taskID, wsID, agentID),
			Kind:                     "stale_lease",
			Severity:                 "medium",
			RequiresHumanAction:      false,
			AutonomousRepairPossible: true,
			Title:                    "Expired custody lease",
			Detail:                   "Custody lease has expired and must be renewed or reclaimed before publication.",
			SubjectID:                firstNonEmpty(taskID, wsID),
			ProvenanceRefs:           provRefs,
		})
	}

	if linkedTask != nil {
		norm := NormalizeTaskStatus(linkedTask.Status)
		if norm == "blocked" {
			blockers = append(blockers, CockpitReadinessBlocker{
				BlockerID:                "blocker:task:" + linkedTask.ID,
				Kind:                     "blocked_task",
				Severity:                 "high",
				RequiresHumanAction:      true,
				AutonomousRepairPossible: false,
				Title:                    "Blocked work item: " + linkedTask.Title,
				Detail:                   "Task is blocked awaiting dependency resolution or human decision.",
				SubjectID:                linkedTask.ID,
				ProvenanceRefs:           append([]string{"task:" + linkedTask.ID}, linkedTask.DependsOn...),
			})
		}
	}

	_, taskPublished := publishedByTask[taskID]
	_, branchPublished := publishedByBranch[branch]
	isPublished := (taskID != "" && taskPublished) || (branch != "" && branchPublished)

	deliveryState := "unknown"
	verdict := "unknown"
	pubStatus := "not_published"

	switch {
	case isPublished && len(failed) == 0 && len(stale) == 0 && len(missing) == 0:
		deliveryState = "published"
		verdict = "published"
		pubStatus = "published"
	case len(failed) > 0:
		deliveryState = "validation_failed"
		verdict = "failed"
		pubStatus = "blocked"
	case len(stale) > 0:
		deliveryState = "stale_check"
		verdict = "stale"
		pubStatus = "blocked"
	case linkedTask != nil && NormalizeTaskStatus(linkedTask.Status) == "open" && custody == "unclaimed":
		deliveryState = "planned"
		verdict = "blocked"
		pubStatus = "not_published"
	case linkedTask != nil && NormalizeTaskStatus(linkedTask.Status) == "blocked":
		deliveryState = "blocked"
		verdict = "blocked"
		pubStatus = "blocked"
	case len(blockers) > 0:
		if linkedTask != nil && NormalizeTaskStatus(linkedTask.Status) == "in_progress" {
			deliveryState = "partial"
		} else {
			deliveryState = "blocked"
		}
		verdict = "blocked"
		pubStatus = "blocked"
	case linkedTask != nil && (NormalizeTaskStatus(linkedTask.Status) == "done" || NormalizeTaskStatus(linkedTask.Status) == "closed") && (linkedTask.VerificationState == "verified" || len(verified) > 0) && sourceFreshness != "disconnected" && sourceFreshness != "stale":
		deliveryState = "ready"
		verdict = "ready"
		pubStatus = "not_published"
	case linkedTask != nil && NormalizeTaskStatus(linkedTask.Status) == "in_progress":
		deliveryState = "partial"
		verdict = "blocked"
		pubStatus = "not_published"
		if len(pending) > 0 || len(verified) == 0 {
			blockers = append(blockers, CockpitReadinessBlocker{
				BlockerID:                "blocker:in_progress:" + linkedTask.ID,
				Kind:                     "unverified_claim",
				Severity:                 "medium",
				RequiresHumanAction:      false,
				AutonomousRepairPossible: true,
				Title:                    "Implementation still in progress",
				Detail:                   "Task is in progress and has not yet completed final candidate validation.",
				SubjectID:                linkedTask.ID,
				ProvenanceRefs:           []string{"task:" + linkedTask.ID},
			})
		}
	case objState == "unknown":
		deliveryState = "unknown"
		verdict = "unknown"
		pubStatus = "unknown"
	}

	candID := fmt.Sprintf("cand:%s:%s", firstNonEmpty(agentID, "unassigned"), firstNonEmpty(taskID, wsID, branch, "unknown"))
	reqTotal := len(verified) + len(failed) + len(stale) + len(pending) + len(missing)

	return CockpitPRCandidate{
		CandidateID:        candID,
		AgentID:            firstNonEmpty(agentID, "unassigned"),
		Branch:             branch,
		WorkspaceID:        wsID,
		TaskID:             taskID,
		Objective:          objective,
		ObjectiveState:     objState,
		DeliveryState:      deliveryState,
		Verdict:            verdict,
		PublicationStatus:  pubStatus,
		HeadSHA:            observedHead,
		BaseRef:            baseRef,
		BaseSHA:            baseSHA,
		RequiredCheckCount: reqTotal,
		VerifiedCheckCount: len(verified),
		FailedCheckCount:   len(failed),
		StaleCheckCount:    len(stale),
		MissingCheckCount:  len(missing),
		Blockers:           dedupeBlockers(blockers),
		ProvenanceRefs:     sortedUnique(provRefs),
	}, deliveryState, evRefs
}

func buildRepositoryBlockers(
	tasks []Task,
	obligations []CockpitObligationItem,
	conflicts []CockpitOwnershipConflict,
	requiredChecks, staleChecks []CockpitValidationCheck,
	missingChecks []CockpitMissingCheck,
	freshness string,
) []CockpitReadinessBlocker {
	blockers := []CockpitReadinessBlocker{}
	if freshness == "disconnected" || freshness == "degraded" || freshness == "stale" {
		blockers = append(blockers, CockpitReadinessBlocker{
			BlockerID:                "repo:freshness:" + freshness,
			Kind:                     "incomplete_observation",
			Severity:                 "high",
			RequiresHumanAction:      true,
			AutonomousRepairPossible: false,
			Title:                    "Observation freshness is " + freshness,
			Detail:                   "PR readiness cannot be attested as green when snapshot freshness is not live/current.",
			ProvenanceRefs:           []string{"source:freshness"},
		})
	}
	for _, c := range conflicts {
		blockers = append(blockers, CockpitReadinessBlocker{
			BlockerID:                "repo:" + c.ConflictID,
			Kind:                     "ownership_conflict",
			Severity:                 "critical",
			RequiresHumanAction:      true,
			AutonomousRepairPossible: false,
			Title:                    "Ownership conflict: " + c.Title,
			Detail:                   c.Reason,
			SubjectID:                c.SubjectID,
			ProvenanceRefs:           c.ProvenanceRefs,
		})
	}
	for _, chk := range requiredChecks {
		if chk.Status == "failed" {
			blockers = append(blockers, CockpitReadinessBlocker{
				BlockerID:                "repo:failed:" + chk.CheckID,
				Kind:                     "failed_validation",
				Severity:                 "critical",
				RequiresHumanAction:      false,
				AutonomousRepairPossible: true,
				Title:                    "Failed validation: " + chk.Name,
				Detail:                   firstNonEmpty(chk.Summary, "Required validation check failed."),
				SubjectID:                chk.TargetRef,
				ProvenanceRefs:           []string{chk.ProvenanceRef},
			})
		}
	}
	for _, st := range staleChecks {
		kind := "stale_check"
		if st.Applicability == "unknown_binding" {
			kind = "unknown_candidate_binding"
		}
		blockers = append(blockers, CockpitReadinessBlocker{
			BlockerID:                "repo:stale:" + st.CheckID,
			Kind:                     kind,
			Severity:                 "high",
			RequiresHumanAction:      false,
			AutonomousRepairPossible: true,
			Title:                    "Stale or unbound check: " + st.Name,
			Detail:                   fmt.Sprintf("Check applicability is %s (candidate=%s, head=%s).", st.Applicability, nonEmptyOrUnknown(st.CandidateSHA), nonEmptyOrUnknown(st.ObservedHeadSHA)),
			SubjectID:                st.TargetRef,
			ProvenanceRefs:           []string{st.ProvenanceRef},
		})
	}
	for _, mc := range missingChecks {
		blockers = append(blockers, CockpitReadinessBlocker{
			BlockerID:                "repo:missing:" + mc.CheckID,
			Kind:                     "missing_check",
			Severity:                 "high",
			RequiresHumanAction:      false,
			AutonomousRepairPossible: true,
			Title:                    "Missing required check: " + mc.CheckID,
			Detail:                   mc.Reason,
			SubjectID:                mc.RequiredByID,
			ProvenanceRefs:           []string{mc.ProvenanceRef},
		})
	}
	for _, ob := range obligations {
		if ob.Status == "open" {
			blockers = append(blockers, CockpitReadinessBlocker{
				BlockerID:                "repo:obligation:" + ob.ID,
				Kind:                     "open_obligation",
				Severity:                 "high",
				RequiresHumanAction:      true,
				AutonomousRepairPossible: false,
				Title:                    "Open obligation: " + ob.Title,
				Detail:                   "Acceptance obligation has not been satisfied.",
				SubjectID:                ob.ID,
				ProvenanceRefs:           []string{ob.ProvenanceRef},
			})
		}
	}
	for _, t := range tasks {
		if NormalizeTaskStatus(t.Status) == "blocked" {
			blockers = append(blockers, CockpitReadinessBlocker{
				BlockerID:                "repo:blocked:" + t.ID,
				Kind:                     "blocked_task",
				Severity:                 "high",
				RequiresHumanAction:      true,
				AutonomousRepairPossible: false,
				Title:                    "Blocked task: " + t.Title,
				Detail:                   "Work item is blocked awaiting dependency or decision resolution.",
				SubjectID:                t.ID,
				ProvenanceRefs:           append([]string{"task:" + t.ID}, t.DependsOn...),
			})
		}
	}
	return dedupeBlockers(blockers)
}

func dedupeBlockers(in []CockpitReadinessBlocker) []CockpitReadinessBlocker {
	if len(in) == 0 {
		return []CockpitReadinessBlocker{}
	}
	seen := map[string]bool{}
	out := make([]CockpitReadinessBlocker, 0, len(in))
	for _, b := range in {
		if seen[b.BlockerID] {
			continue
		}
		seen[b.BlockerID] = true
		if b.ProvenanceRefs == nil {
			b.ProvenanceRefs = []string{}
		}
		out = append(out, b)
	}
	slices.SortFunc(out, func(a, b CockpitReadinessBlocker) int {
		pa, pb := cockpitSeverityRank(a.Severity), cockpitSeverityRank(b.Severity)
		if pa != pb {
			return pa - pb
		}
		return strings.Compare(a.BlockerID, b.BlockerID)
	})
	return out
}

func cockpitSeverityRank(sev string) int {
	switch strings.ToLower(strings.TrimSpace(sev)) {
	case "critical":
		return 0
	case "high":
		return 1
	case "medium":
		return 2
	default:
		return 3
	}
}

func isPublicationEventKind(kindLow string, payload map[string]any) bool {
	if strings.Contains(kindLow, "pr.published") || strings.Contains(kindLow, "pr.merged") ||
		strings.Contains(kindLow, "pull_request.published") || strings.Contains(kindLow, "pull_request.merged") ||
		strings.Contains(kindLow, "publication.completed") || strings.Contains(kindLow, "release.published") {
		return true
	}
	if pub, ok := stringPayloadField(payload, "publication_status", "pr_status"); ok {
		p := strings.ToLower(pub)
		if p == "published" || p == "merged" {
			return true
		}
	}
	return false
}

func stringPayloadField(payload map[string]any, keys ...string) (string, bool) {
	if payload == nil {
		return "", false
	}
	for _, k := range keys {
		if raw, ok := payload[k]; ok {
			if s, ok := raw.(string); ok && strings.TrimSpace(s) != "" {
				return strings.TrimSpace(s), true
			}
		}
	}
	return "", false
}

func normalizeObligationStatus(raw string) string {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "open", "pending", "active":
		return "open"
	case "satisfied", "met", "verified", "closed", "done":
		return "satisfied"
	case "blocked", "failed":
		return "blocked"
	default:
		return "unknown"
	}
}

func nonEmptyOrUnknown(s string) string {
	s = strings.TrimSpace(s)
	if s == "" {
		return "unknown"
	}
	return s
}

func sortedUnique(in []string) []string {
	if len(in) == 0 {
		return []string{}
	}
	out := make([]string, 0, len(in))
	for _, v := range in {
		if t := strings.TrimSpace(v); t != "" {
			out = append(out, t)
		}
	}
	slices.Sort(out)
	return slices.Compact(out)
}
