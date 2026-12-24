package snapshot

import (
	"errors"
	"fmt"
	"strings"
	"time"
)

const SchemaVersion = "darkmatter.snapshot.v1"

type Snapshot struct {
	SchemaVersion string          `json:"schema_version"`
	GeneratedAt   string          `json:"generated_at"`
	Source        Source          `json:"source"`
	Summary       Summary         `json:"summary"`
	Window        *WindowBounds   `json:"window,omitempty"`
	EventCoverage *EventCoverage  `json:"event_coverage,omitempty"`
	Tasks         []Task          `json:"tasks"`
	Events        []Event         `json:"events"`
	Agents        []Agent         `json:"agents"`
	Workspaces    []Workspace     `json:"workspaces"`
	Proofs        []Proof         `json:"proofs"`
	Knowledge     []KnowledgeItem `json:"knowledge"`
	Relations       []RelationEdge       `json:"relations,omitempty"`
	ObservedChanges []ObservedFileChange `json:"observed_changes,omitempty"`
	GravityWells    []GravityWell        `json:"gravity_wells,omitempty"`
	Attention       []AttentionItem      `json:"attention,omitempty"`

	Capsules                *EvolutionCapsuleProjection    `json:"evolution_capsules,omitempty"`
	ValidationConstellation *ValidationConstellation       `json:"validation_constellation,omitempty"`
	ProspectiveDelivery     *ProspectiveDeliveryProjection `json:"prospective_delivery,omitempty"`
	IntentCoverage          *IntentCoverageProjection      `json:"intent_coverage,omitempty"`
	CockpitOverview         *CockpitOverview               `json:"cockpit_overview,omitempty"`
	EvolutionMap            *EvolutionMapProjection        `json:"evolution_map,omitempty"`
}

type WindowBounds struct {
	ObservedEvents          int   `json:"observed_events"`
	TotalEvents             int   `json:"total_events"`
	TotalEventsIsLowerBound bool  `json:"total_events_is_lower_bound,omitempty"`
	MinSeq                  int64 `json:"min_seq"`
	MaxSeq                  int64 `json:"max_seq"`
	Bounded                 bool  `json:"bounded"`
}

type EventCoverage struct {
	SampledRows        int                `json:"sampled_rows"`
	OlderRowsUnchecked bool               `json:"older_rows_unchecked"`
	GapCount           int                `json:"gap_count"`
	Gaps               []EventSequenceGap `json:"gaps,omitempty"`
	DuplicateIDs       int                `json:"duplicate_ids"`
	DuplicatePositions int                `json:"duplicate_positions"`
	UnusableRows       int                `json:"unusable_rows"`
	InvalidPayloads    int                `json:"invalid_payloads"`

	StreamWindows        []EventStreamWindow `json:"stream_windows,omitempty"`
	StreamWindowsLimited bool                `json:"stream_windows_limited,omitempty"`
}

type EventSequenceGap struct {
	Stream string `json:"stream"`
	First  int64  `json:"first,string"`
	Last   int64  `json:"last,string"`
}

type EventStreamWindow struct {
	Stream      string `json:"stream"`
	First       int64  `json:"first,string"`
	Last        int64  `json:"last,string"`
	SampledRows int    `json:"sampled_rows"`
}

func (c EventCoverage) HasUnresolvedHistory() bool {
	return c.GapCount > 0 || c.DuplicateIDs > 0 || c.DuplicatePositions > 0 || c.UnusableRows > 0 || c.InvalidPayloads > 0
}

type GravityWell struct {
	ID                string   `json:"id"`
	Kind              string   `json:"kind"`
	Title             string   `json:"title"`
	Status            string   `json:"status"`
	VerificationPhase string   `json:"verification_phase"`
	CustodyState      string   `json:"custody_state"`
	TaskIDs           []string `json:"task_ids"`
	DecisionIDs       []string `json:"decision_ids"`
	ObservationIDs    []string `json:"observation_ids"`
	ProofIDs          []string `json:"proof_ids"`
	ActiveAgentIDs    []string `json:"active_agent_ids"`
	WorkspaceIDs      []string `json:"workspace_ids"`
	RecordedEdgeCount int      `json:"recorded_edge_count"`
	ChildCount        int      `json:"child_count"`
	UpdatedAt         string   `json:"updated_at"`
}

type AttentionItem struct {
	ID                       string   `json:"id"`
	Category                 string   `json:"category"`
	GovernanceState          string   `json:"governance_state,omitempty"`
	Severity                 string   `json:"severity"`
	RequiresHumanAction      bool     `json:"requires_human_action"`
	AutonomousRepairPossible bool     `json:"autonomous_repair_possible"`
	Title                    string   `json:"title"`
	Explanation              string   `json:"explanation"`
	OutcomeID                string   `json:"outcome_id"`
	ProvenanceIDs            []string `json:"provenance_ids"`
	RecordedAt               string   `json:"recorded_at"`
}

type HorizonSnapshot struct {
	SchemaVersion string              `json:"schema_version"`
	GeneratedAt   string              `json:"generated_at"`
	ReadOnly      bool                `json:"read_only"`
	Totals        HorizonTotals       `json:"totals"`
	Repositories  []RepositorySummary `json:"repositories"`
	Discovery     *DiscoveryReport    `json:"discovery,omitempty"`
}

type HorizonTotals struct {
	RepositoriesTotal                    int  `json:"repositories_total"`
	CanonicalRepositoriesTotal           int  `json:"canonical_repositories_total"`
	DuplicateClonesCount                 int  `json:"duplicate_clones_count"`
	QuietVerifiedCount                   int  `json:"quiet_verified_count"`
	BusyUnprovenCount                    int  `json:"busy_unproven_count"`
	AttentionRequiredCount               int  `json:"attention_required_count"`
	ActiveVerifiedCount                  int  `json:"active_verified_count"`
	ActiveReposCount                     int  `json:"active_repos_count"`
	VerifiedReposCount                   int  `json:"verified_repos_count"`
	MixedAssuranceReposCount             int  `json:"mixed_assurance_repos_count"`
	UnprovenReposCount                   int  `json:"unproven_repos_count"`
	HumanAttentionReposCount             int  `json:"human_attention_repos_count"`
	HygieneAttentionReposCount           int  `json:"hygiene_attention_repos_count"`
	TotalVerifiedDone                    int  `json:"total_verified_done"`
	TotalClaimedUnverified               int  `json:"total_claimed_unverified"`
	TotalActiveLeases                    int  `json:"total_active_leases"`
	TotalStaleLeases                     int  `json:"total_stale_leases"`
	TotalBlockedTasks                    int  `json:"total_blocked_tasks"`
	TotalHumanAttention                  int  `json:"total_human_attention"`
	TotalHumanAttentionIsLowerBound      bool `json:"total_human_attention_is_lower_bound,omitempty"`
	CanonicalVerifiedDone                int  `json:"canonical_verified_done,omitempty"`
	CanonicalClaimedUnverified           int  `json:"canonical_claimed_unverified,omitempty"`
	CanonicalBlockedTasks                int  `json:"canonical_blocked_tasks,omitempty"`
	CanonicalHumanAttention              int  `json:"canonical_human_attention,omitempty"`
	RepositoriesWithActiveWork           int  `json:"repositories_with_active_work"`
	RepositoriesWithReportedVerification int  `json:"repositories_with_reported_verification"`
	RepositoriesWithReportedAttention    int  `json:"repositories_with_reported_attention"`
	RepositoriesWithoutLiveObservation   int  `json:"repositories_without_live_observation"`
}

type LocalSourceState string

const (
	LocalSourceReady            LocalSourceState = "ready"
	LocalSourceEmptyScan        LocalSourceState = "no_repositories"
	LocalSourceMissing          LocalSourceState = "directory_missing"
	LocalSourceNotDirectory     LocalSourceState = "directory_required"
	LocalSourceInaccessible     LocalSourceState = "directory_unavailable"
	LocalSourceNotGit           LocalSourceState = "no_git_checkout"
	LocalSourceWithoutStore     LocalSourceState = "no_local_store"
	LocalSourceConfigured       LocalSourceState = "configured_source_unavailable"
	LocalSourceStoreUnreadable  LocalSourceState = "local_store_unavailable"
	LocalSourceStoreUnsupported LocalSourceState = "local_store_schema_unsupported"
)

type FixtureBaseline struct {
	Ref    string `json:"ref"`
	Commit string `json:"commit"`
}

type RepositoryDimensions struct {
	Activity         string `json:"activity"`
	WorkActivity     string `json:"work_activity,omitempty"`
	Assurance        string `json:"assurance"`
	EvidenceCoverage string `json:"evidence_coverage,omitempty"`
	Attention        string `json:"attention"`
	Freshness        string `json:"freshness"`
}

type AttentionBreakdown struct {
	HumanDecisions    int `json:"human_decisions"`
	BlockedTasks      int `json:"blocked_tasks"`
	OpenObligations   int `json:"open_obligations,omitempty"`
	FailedProofs      int `json:"failed_proofs"`
	StaleLeases       int `json:"stale_leases"`
	ClaimedUnverified int `json:"claimed_unverified"`
}

type AggregateProvenance struct {
	TasksExact         bool     `json:"tasks_exact"`
	ObligationsExact   bool     `json:"obligations_exact"`
	CommitmentsExact   bool     `json:"commitments_exact"`
	FailedProofsExact  bool     `json:"failed_proofs_exact"`
	FailedProofSources []string `json:"failed_proof_sources,omitempty"`
	AgentsExact        bool     `json:"agents_exact"`
	EventsBounded      bool     `json:"events_bounded,omitempty"`
	DegradedReasons    []string `json:"degraded_reasons,omitempty"`
}

type Source struct {
	Mode        string           `json:"mode"`
	Repository  string           `json:"repository"`
	CheckoutID  string           `json:"checkout_id,omitempty"`
	Branch      string           `json:"branch"`
	HeadSHA     string           `json:"head_sha"`
	Freshness   string           `json:"freshness"`
	Watermark   string           `json:"watermark"`
	ReadOnly    bool             `json:"read_only"`
	Notice      string           `json:"notice"`
	ViewerRole  string           `json:"viewer_role,omitempty"`
	LocalState  LocalSourceState `json:"local_state,omitempty"`
	Discovery   *DiscoveryReport `json:"discovery,omitempty"`
	HeadCommit  string           `json:"head_commit,omitempty"`
	HeadTreeSHA string           `json:"head_tree_sha,omitempty"`

	Replayed          bool             `json:"replayed,omitempty"`
	CapturedFreshness string           `json:"captured_freshness,omitempty"`
	FixtureBaseline   *FixtureBaseline `json:"fixture_baseline,omitempty"`
}

type Summary struct {
	TasksTotal                 int   `json:"tasks_total"`
	TasksTotalExact            int   `json:"tasks_total_exact,omitempty"`
	TasksSampleBounded         bool  `json:"tasks_sample_bounded,omitempty"`
	TasksOpen                  int   `json:"tasks_open"`
	TasksInProgress            int   `json:"tasks_in_progress"`
	TasksBlocked               int   `json:"tasks_blocked"`
	TasksDone                  int   `json:"tasks_done"`
	TasksVerifiedDone          int   `json:"tasks_verified_done"`
	TasksClaimedDone           int   `json:"tasks_claimed_done"`
	TasksActiveLeased          int   `json:"tasks_active_leased"`
	TasksStaleLeased           int   `json:"tasks_stale_leased"`
	ActiveAgents               int   `json:"active_agents"`
	ActiveWorkspaces           int   `json:"active_workspaces"`
	ProofCount                 int   `json:"proof_count"`
	ProofsApplicableCount      int   `json:"proofs_applicable_count"`
	ProofsCurrentVerifiedCount int   `json:"proofs_current_verified_count"`
	ProofsStaleCount           int   `json:"proofs_stale_count"`
	ProofsFailedCount          int   `json:"proofs_failed_count"`
	ProofsContradictoryCount   int   `json:"proofs_contradictory_count"`
	ProofsUnknownBindingCount  int   `json:"proofs_unknown_binding_count"`
	ProofsNonProofRecordsCount int   `json:"proofs_non_proof_records_count"`
	KnowledgeCount             int   `json:"knowledge_count"`
	EventCount                 int   `json:"event_count"`
	EventCountIsLowerBound     bool  `json:"event_count_is_lower_bound,omitempty"`
	MilestonesCount            int   `json:"milestones_count"`
	ActivityBuckets            []int `json:"activity_buckets,omitempty"`
}

type RepositorySummary struct {
	ID                         string                `json:"id"`
	Name                       string                `json:"name"`
	Label                      string                `json:"label"`
	CanonicalKey               string                `json:"canonical_key,omitempty"`
	CanonicalIdentityProven    bool                  `json:"canonical_identity_proven,omitempty"`
	CheckoutName               string                `json:"checkout_name,omitempty"`
	CheckoutPathHint           string                `json:"checkout_path_hint,omitempty"`
	IsDuplicateClone           bool                  `json:"is_duplicate_clone,omitempty"`
	CloneGroupCount            int                   `json:"clone_group_count,omitempty"`
	Mode                       string                `json:"mode"`
	Freshness                  string                `json:"freshness"`
	Replayed                   bool                  `json:"replayed,omitempty"`
	Posture                    string                `json:"posture,omitempty"`
	Dimensions                 *RepositoryDimensions `json:"dimensions,omitempty"`
	AttentionBreakdown         *AttentionBreakdown   `json:"attention_breakdown,omitempty"`
	AggregateProvenance        *AggregateProvenance  `json:"aggregate_provenance,omitempty"`
	ActiveAgents               int                   `json:"active_agents"`
	TasksOpen                  int                   `json:"tasks_open"`
	TasksInProgress            int                   `json:"tasks_in_progress"`
	TasksBlocked               int                   `json:"tasks_blocked"`
	TasksDone                  int                   `json:"tasks_done"`
	TasksVerifiedDone          int                   `json:"tasks_verified_done"`
	TasksClaimedDone           int                   `json:"tasks_claimed_done"`
	TasksActiveLeased          int                   `json:"tasks_active_leased"`
	TasksStaleLeased           int                   `json:"tasks_stale_leased"`
	ProofsApplicableCount      int                   `json:"proofs_applicable_count,omitempty"`
	ProofsCurrentVerifiedCount int                   `json:"proofs_current_verified_count,omitempty"`
	ProofsStaleCount           int                   `json:"proofs_stale_count,omitempty"`
	ProofsFailedCount          int                   `json:"proofs_failed_count,omitempty"`
	ProofsContradictoryCount   int                   `json:"proofs_contradictory_count,omitempty"`
	ProofsUnknownBindingCount  int                   `json:"proofs_unknown_binding_count,omitempty"`
	GravityMass                int                   `json:"gravity_mass"`
	GravityMassIsLowerBound    bool                  `json:"gravity_mass_is_lower_bound,omitempty"`
	AttentionCount             int                   `json:"attention_count"`
	AttentionCountIsLowerBound bool                  `json:"attention_count_is_lower_bound,omitempty"`
	HumanAttentionCount        int                   `json:"human_attention_count"`
	EventCount                 int                   `json:"event_count"`
	EventCountIsLowerBound     bool                  `json:"event_count_is_lower_bound,omitempty"`
	Watermark                  string                `json:"watermark"`
}

func ClassifyRepositoryDimensions(r RepositorySummary) RepositoryDimensions {
	fresh := strings.TrimSpace(r.Freshness)
	if fresh == "" {
		fresh = "unknown"
	}
	if fresh == "disconnected" {
		return RepositoryDimensions{
			Activity:         "unknown",
			WorkActivity:     "unknown",
			Assurance:        "unknown",
			EvidenceCoverage: "unknown",
			Attention:        "unknown",
			Freshness:        "disconnected",
		}
	}

	activity := "idle"
	if r.TasksActiveLeased > 0 || r.ActiveAgents > 0 || r.TasksInProgress > 0 {
		activity = "active"
	} else if r.TasksDone > 0 || r.TasksOpen > 0 || r.TasksBlocked > 0 || r.EventCount > 0 {
		activity = "quiet"
	}

	hasNegativeProof := r.ProofsFailedCount > 0 || r.ProofsContradictoryCount > 0
	completionConflict := r.TasksDone < 0 || r.TasksVerifiedDone < 0 || r.TasksClaimedDone < 0 ||
		r.TasksVerifiedDone > r.TasksDone || r.TasksClaimedDone > r.TasksDone-r.TasksVerifiedDone

	assurance := "unproven"
	switch {
	case r.Replayed || fresh != "live" || completionConflict:
		assurance = "unknown"
	case !hasNegativeProof && r.TasksVerifiedDone > 0 && r.TasksClaimedDone == 0 && r.TasksVerifiedDone == r.TasksDone:
		assurance = "verified"
	case r.TasksVerifiedDone > 0:
		assurance = "mixed"
	case r.TasksClaimedDone > 0:
		assurance = "claimed_only"
	default:
		assurance = "unproven"
	}

	attention := "clear"
	if r.HumanAttentionCount > 0 || r.TasksBlocked > 0 || hasNegativeProof {
		attention = "human_required"
	} else if r.TasksStaleLeased > 0 || r.TasksClaimedDone > 0 || r.AttentionCount > 0 || r.ProofsStaleCount > 0 {
		attention = "hygiene"
	}

	return RepositoryDimensions{
		Activity:         activity,
		WorkActivity:     activity,
		Assurance:        assurance,
		EvidenceCoverage: assurance,
		Attention:        attention,
		Freshness:        fresh,
	}
}

func (r RepositorySummary) EffectiveHumanAttention() int {
	if r.Freshness == "disconnected" || r.Replayed {
		return 0
	}
	if r.HumanAttentionCount >= r.TasksBlocked {
		return max(0, r.HumanAttentionCount)
	}
	return max(0, r.TasksBlocked)
}

func (r RepositorySummary) HasActiveWork() bool {
	return r.Freshness == "live" && (r.TasksInProgress > 0 || r.TasksActiveLeased > 0 || r.ActiveAgents > 0)
}

func (r RepositorySummary) HasReportedAttention() bool {
	return r.Freshness != "disconnected" && (r.AttentionCount > 0 || r.HumanAttentionCount > 0 || r.TasksBlocked > 0)
}

func (r RepositorySummary) HasLiveVerifiedOutcomes() bool {
	return r.Freshness == "live" && r.TasksVerifiedDone > 0 && r.TasksVerifiedDone <= r.TasksDone &&
		r.TasksClaimedDone >= 0 && r.TasksClaimedDone <= r.TasksDone-r.TasksVerifiedDone
}

func ClassifyRepositoryPosture(r RepositorySummary) string {
	if r.Freshness == "disconnected" {
		return "disconnected"
	}
	if r.Replayed {
		return "historical_observation"
	}
	if r.Freshness != "live" {
		return "observation_incomplete"
	}
	if r.TasksBlocked > 0 || r.HumanAttentionCount > 0 || r.ProofsFailedCount > 0 || r.ProofsContradictoryCount > 0 {
		return "attention_required"
	}
	fullyVerified := r.HasLiveVerifiedOutcomes() && r.TasksVerifiedDone == r.TasksDone
	if r.HasActiveWork() {
		if fullyVerified {
			return "active_verified"
		}
		return "busy_unproven"
	}
	if fullyVerified {
		return "quiet_verified"
	}
	if r.TasksClaimedDone > 0 {
		return "busy_unproven"
	}
	return "idle_unproven"
}

type Task struct {
	ID                string   `json:"id"`
	Title             string   `json:"title"`
	Description       string   `json:"description"`
	Status            string   `json:"status"`
	Priority          string   `json:"priority"`
	Owner             string   `json:"owner"`
	AssignedTo        string   `json:"assigned_to"`
	Tags              []string `json:"tags"`
	DependsOn         []string `json:"depends_on"`
	Blocks            []string `json:"blocks"`
	ParentTaskID      string   `json:"parent_task_id"`
	Component         string   `json:"component"`
	LeaseExpiresAt    string   `json:"lease_expires_at"`
	LeaseGeneration   int      `json:"lease_generation"`
	LeaseState        string   `json:"lease_state,omitempty"`
	VerificationState string   `json:"verification_state,omitempty"`
	IntentAnchor      string   `json:"intent_anchor"`
	Revision          int      `json:"revision"`
	CreatedAt         string   `json:"created_at"`
	UpdatedAt         string   `json:"updated_at"`
	CompletedAt       string   `json:"completed_at"`

	RecordedVerificationStatus string `json:"recorded_verification_status,omitempty"`
}

type Event struct {
	EventID string         `json:"event_id"`
	Seq     int64          `json:"seq"`
	TS      string         `json:"ts"`
	Stream  string         `json:"stream"`
	Kind    string         `json:"kind"`
	Tier    string         `json:"tier,omitempty"`
	Actor   string         `json:"actor"`
	TaskID  string         `json:"task_id"`
	Summary string         `json:"summary"`
	Payload map[string]any `json:"payload"`
}

type Agent struct {
	AgentID          string `json:"agent_id"`
	Status           string `json:"status"`
	CurrentTaskID    string `json:"current_task_id"`
	CurrentTaskTitle string `json:"current_task_title"`
	WorkspaceBranch  string `json:"workspace_branch"`
	LastSeenAt       string `json:"last_seen_at"`
	LeaseExpiresAt   string `json:"lease_expires_at"`
	TrustLevel       string `json:"trust_level,omitempty"`
}

type Workspace struct {
	ID                  string `json:"id"`
	Branch              string `json:"branch"`
	Owner               string `json:"owner"`
	Status              string `json:"status"`
	TaskID              string `json:"task_id"`
	LeaseExpiresAt      string `json:"lease_expires_at"`
	UpdatedAt           string `json:"updated_at"`
	RecordKind          string `json:"record_kind,omitempty"`
	CustodyState        string `json:"custody_state,omitempty"`
	LeaseGeneration     int64  `json:"lease_generation,omitempty"`
	TaskLeaseGeneration int64  `json:"task_lease_generation,omitempty"`
	TaskLeaseAssignee   string `json:"task_lease_assignee,omitempty"`
	TaskLeaseLifecycle  string `json:"task_lease_lifecycle,omitempty"`
	SessionTitle        string `json:"session_title,omitempty"`
	SessionStatus       string `json:"session_status,omitempty"`
	WorktreeID          string `json:"worktree_id,omitempty"`
	ReleaseEventID      string `json:"release_event_id,omitempty"`
	ReleaseActor        string `json:"release_actor,omitempty"`
}

type Proof struct {
	ID                     string `json:"id"`
	Kind                   string `json:"kind"`
	Status                 string `json:"status"`
	CandidateSHA           string `json:"candidate_sha"`
	CandidateApplicability string `json:"candidate_applicability,omitempty"`
	RecordedStatus         string `json:"recorded_status,omitempty"`
	ObservationHeadSHA     string `json:"observation_head_sha,omitempty"`
	BaseSHA                string `json:"base_sha,omitempty"`
	TreeSHA                string `json:"tree_sha,omitempty"`
	PolicyRevision         string `json:"policy_revision,omitempty"`
	IntentRevision         string `json:"intent_revision,omitempty"`
	ObligationRevision     string `json:"obligation_revision,omitempty"`
	CustodyGrantID         string `json:"custody_grant_id,omitempty"`
	CustodyState           string `json:"custody_state,omitempty"`
	TaskRevision           *int64 `json:"task_revision,omitempty"`
	LeaseGeneration        *int64 `json:"lease_generation,omitempty"`
	RepoScope              string `json:"repo_scope,omitempty"`
	ReceiptID              string `json:"receipt_id,omitempty"`
	Applicability          string `json:"applicability,omitempty"`
	Disposition            string `json:"disposition,omitempty"`
	AcceptanceState        string `json:"acceptance_state,omitempty"`
	PublicationState       string `json:"publication_state,omitempty"`
	CanonicalSource        string `json:"canonical_source,omitempty"`
	CanonicalBound         bool   `json:"canonical_bound,omitempty"`
	TargetRef              string `json:"target_ref"`
	Summary                string `json:"summary"`
	RecordedAt             string `json:"recorded_at"`
	ObservedAt             string `json:"observed_at,omitempty"`
	AssuranceClass         string `json:"assurance_class"`
	Producer               string `json:"producer,omitempty"`
	Environment            string `json:"environment,omitempty"`
	CoverageScope          string `json:"coverage_scope,omitempty"`
	ReceiptSource          string `json:"receipt_source,omitempty"`
	Required               *bool  `json:"required,omitempty"`
	Revoked                bool   `json:"revoked,omitempty"`
	RevokedByEventID       string `json:"revoked_by_event_id,omitempty"`
	HealthCacheState       string `json:"health_cache_state,omitempty"`
}

func (p Proof) IsNonProofRecord() bool {
	switch strings.ToLower(strings.TrimSpace(p.Kind)) {
	case "approval", "claim", "health_cache":
		return true
	}
	switch strings.ToLower(strings.TrimSpace(p.Applicability)) {
	case "approval_only", "claim_only", "health_cache_only":
		return true
	}
	return false
}

func IsRetiredCustody(state string) bool {
	switch strings.ToLower(strings.TrimSpace(state)) {
	case "expired", "released", "retired", "superseded", "revoked":
		return true
	default:
		return false
	}
}

func IsSyntheticReceiptID(id string) bool {
	s := strings.ToLower(strings.TrimSpace(id))
	if s == "" {
		return false
	}
	for _, bad := range []string{"synthetic", "fake", "forged", "mock", "placeholder", "spoof", "unverified", "declared_only"} {
		if strings.HasPrefix(s, bad) || strings.Contains(s, ":"+bad) || strings.Contains(s, "_"+bad) || strings.Contains(s, "-"+bad) {
			return true
		}
	}
	return false
}

func (p Proof) IsCurrentVerified() bool {
	if p.IsNonProofRecord() || p.Revoked {
		return false
	}
	if !p.CanonicalBound || strings.TrimSpace(p.CandidateSHA) == "" {
		return false
	}
	if IsSyntheticReceiptID(p.ReceiptID) || IsRetiredCustody(p.CustodyState) {
		return false
	}
	switch strings.ToLower(strings.TrimSpace(p.AssuranceClass)) {
	case "bounded_observed", "bounded_exploration", "bounded_simulation", "conditional":
		return false
	}
	return strings.EqualFold(strings.TrimSpace(p.Status), "verified") &&
		strings.EqualFold(strings.TrimSpace(p.Applicability), "current_verified")
}

func (p Proof) IsApplicableProof() bool {
	if p.IsNonProofRecord() {
		return false
	}
	if strings.TrimSpace(p.CandidateSHA) == "" {
		return false
	}
	app := strings.ToLower(strings.TrimSpace(p.Applicability))
	if app == "unknown_binding" || app == "missing" {
		return false
	}
	return strings.ToLower(strings.TrimSpace(p.CandidateApplicability)) != "unknown"
}

func NormalizeProofRecord(p Proof, observationHead, observationTree, expectedBase, expectedPolicy, expectedRepo string) Proof {
	p.CandidateSHA = strings.TrimSpace(p.CandidateSHA)
	p.TreeSHA = strings.TrimSpace(p.TreeSHA)
	p.BaseSHA = strings.TrimSpace(p.BaseSHA)
	p.PolicyRevision = strings.TrimSpace(p.PolicyRevision)
	p.IntentRevision = strings.TrimSpace(p.IntentRevision)
	p.ObligationRevision = strings.TrimSpace(p.ObligationRevision)
	p.ReceiptID = strings.TrimSpace(p.ReceiptID)
	p.RepoScope = strings.TrimSpace(p.RepoScope)
	observationHead = strings.TrimSpace(observationHead)
	observationTree = strings.TrimSpace(observationTree)
	expectedBase = strings.TrimSpace(expectedBase)
	expectedPolicy = strings.TrimSpace(expectedPolicy)
	expectedRepo = strings.TrimSpace(expectedRepo)

	if p.ObservationHeadSHA == "" && observationHead != "" {
		p.ObservationHeadSHA = observationHead
	}
	if p.RecordedStatus == "" {
		p.RecordedStatus = strings.TrimSpace(p.Status)
	}

	if p.IsNonProofRecord() {
		p.CanonicalBound = false
		switch strings.ToLower(strings.TrimSpace(p.Kind)) {
		case "approval":
			if p.Applicability == "" {
				p.Applicability = "approval_only"
			}
			if p.Disposition == "" {
				p.Disposition = p.Applicability
			}
			if p.CandidateApplicability == "" {
				p.CandidateApplicability = "not_applicable"
			}
			if strings.EqualFold(p.Status, "verified") || p.Status == "" {
				p.Status = "approved"
			}
			if p.AcceptanceState == "" {
				if p.Status == "revoked" || p.Status == "expired" || p.Status == "denied" {
					p.AcceptanceState = "rejected"
				} else {
					p.AcceptanceState = "accepted"
				}
			}
			if p.PublicationState == "" {
				p.PublicationState = "not_published"
			}
		default:
			if p.Applicability == "" {
				if strings.EqualFold(p.Kind, "health_cache") {
					p.Applicability = "health_cache_only"
				} else {
					p.Applicability = "claim_only"
				}
			}
			if p.Disposition == "" {
				p.Disposition = p.Applicability
			}
			if p.CandidateApplicability == "" {
				p.CandidateApplicability = "unknown"
			}
			if strings.EqualFold(p.Status, "verified") || p.Status == "" {
				p.Status = "unverified"
			}
		}
		return p
	}

	rawTok := strings.ToLower(strings.TrimSpace(p.RecordedStatus))
	if rawTok == "" {
		rawTok = strings.ToLower(strings.TrimSpace(p.Status))
	}
	if p.Revoked {
		p.Status = "failed"
		p.Applicability = "revoked"
		p.Disposition = "revoked"
		p.CanonicalBound = false
		if p.CandidateSHA == "" {
			p.CandidateApplicability = "unknown"
		} else {
			p.CandidateApplicability = "revoked"
		}
		return p
	}
	switch rawTok {
	case "denied", "forbidden", "unauthorized":
		p.Status = "denied"
		p.Applicability = "denied"
		p.Disposition = "denied"
		p.CanonicalBound = false
		if p.CandidateSHA == "" {
			p.CandidateApplicability = "unknown"
		} else {
			p.CandidateApplicability = "denied"
		}
		return p
	case "contradictory", "conflict":
		p.Status = "contradictory"
		p.Applicability = "contradictory"
		p.Disposition = "contradictory"
		p.CanonicalBound = false
		p.CandidateApplicability = "contradictory"
		return p
	case "persistence_failed", "storage_error", "write_failed":
		p.Status = "persistence_failed"
		p.Applicability = "persistence_failed"
		p.Disposition = "persistence_failed"
		p.CanonicalBound = false
		p.CandidateApplicability = "persistence_failed"
		return p
	case "fail", "failed", "error", "rejected", "unhealthy":
		p.Status = "failed"
		p.Applicability = "failed"
		p.Disposition = "failed"
		p.CanonicalBound = false
		if p.CandidateSHA == "" {
			p.CandidateApplicability = "unknown"
		} else if observationHead != "" && !strings.EqualFold(p.CandidateSHA, observationHead) {
			p.CandidateApplicability = "historical_stale_head"
		} else {
			p.CandidateApplicability = "failed"
		}
		return p
	case "partial", "truncated", "incomplete":
		p.Status = "partial"
		p.Applicability = "partial"
		p.Disposition = "partial"
		p.CanonicalBound = false
		if p.CandidateSHA == "" {
			p.CandidateApplicability = "unknown"
		}
		return p
	case "not_executed", "not_run", "skipped":
		p.Status = "not_executed"
		p.Applicability = "not_executed"
		p.Disposition = "not_executed"
		p.CanonicalBound = false
		if p.CandidateSHA == "" {
			p.CandidateApplicability = "unknown"
		}
		return p
	case "unsupported":
		p.Status = "unsupported"
		p.Applicability = "unsupported"
		p.Disposition = "unsupported"
		p.CanonicalBound = false
		if p.CandidateSHA == "" {
			p.CandidateApplicability = "unknown"
		}
		return p
	case "missing", "unavailable":
		p.Status = "missing"
		p.Applicability = "missing"
		p.Disposition = "missing"
		p.CanonicalBound = false
		p.CandidateApplicability = "unknown"
		return p
	case "pending", "running", "in_progress":
		p.Status = "pending"
		p.Applicability = "pending"
		p.Disposition = "pending"
		p.CanonicalBound = false
		if p.CandidateSHA == "" {
			p.CandidateApplicability = "unknown"
		}
		return p
	}

	if p.CandidateSHA == "" {
		p.Status = "unverified"
		p.Applicability = "unknown_binding"
		p.CandidateApplicability = "unknown"
		p.Disposition = "unknown_binding"
		p.CanonicalBound = false
		return p
	}

	if IsSyntheticReceiptID(p.ReceiptID) {
		p.Status = "unverified"
		p.Applicability = "synthetic_receipt"
		p.CandidateApplicability = "synthetic_receipt"
		p.Disposition = "denied"
		p.CanonicalBound = false
		return p
	}

	if expectedRepo != "" && p.RepoScope != "" && !strings.EqualFold(p.RepoScope, expectedRepo) {
		p.Status = "stale"
		p.Applicability = "mismatched_repo"
		p.CandidateApplicability = "mismatched_repo"
		p.Disposition = "stale"
		p.CanonicalBound = false
		return p
	}
	if observationHead == "" {
		p.Status = "unverified"
		p.Applicability = "unknown_binding"
		p.CandidateApplicability = "unknown"
		p.Disposition = "unknown_binding"
		p.CanonicalBound = false
		return p
	}
	if !strings.EqualFold(p.CandidateSHA, observationHead) {
		p.Status = "stale"
		p.Applicability = "historical_stale_head"
		p.CandidateApplicability = "historical_stale_head"
		p.Disposition = "stale"
		p.CanonicalBound = false
		return p
	}
	if observationTree != "" && p.TreeSHA != "" && !strings.EqualFold(p.TreeSHA, observationTree) {
		p.Status = "stale"
		p.Applicability = "mismatched_tree"
		p.CandidateApplicability = "mismatched_tree"
		p.Disposition = "stale"
		p.CanonicalBound = false
		return p
	}
	if expectedBase != "" && p.BaseSHA != "" && !strings.EqualFold(p.BaseSHA, expectedBase) {
		p.Status = "stale"
		p.Applicability = "mismatched_base"
		p.CandidateApplicability = "mismatched_base"
		p.Disposition = "stale"
		p.CanonicalBound = false
		return p
	}
	if expectedPolicy != "" && p.PolicyRevision != "" && p.PolicyRevision != expectedPolicy {
		p.Status = "stale"
		p.Applicability = "mismatched_policy"
		p.CandidateApplicability = "mismatched_policy"
		p.Disposition = "stale"
		p.CanonicalBound = false
		return p
	}
	if IsRetiredCustody(p.CustodyState) {
		p.Status = "stale"
		p.Applicability = "custody_retired"
		p.CandidateApplicability = "custody_retired"
		p.Disposition = "stale"
		p.CanonicalBound = false
		return p
	}

	assuranceTok := strings.ToLower(strings.TrimSpace(p.AssuranceClass))
	if rawTok == "conditional" || assuranceTok == "conditional" {
		p.Status = "conditional"
		p.Applicability = "conditional"
		p.CandidateApplicability = "conditional"
		p.Disposition = "conditional"
		p.CanonicalBound = false
		return p
	}
	if rawTok == "bounded_observed" || assuranceTok == "bounded_observed" || assuranceTok == "bounded_exploration" || assuranceTok == "bounded_simulation" {
		p.Status = "bounded_observed"
		p.Applicability = "bounded_observed"
		p.CandidateApplicability = "bounded_observed"
		p.Disposition = "bounded_observed"
		p.CanonicalBound = false
		return p
	}

	switch rawTok {
	case "pass", "passed", "verified", "ok":
		p.Status = "verified"
		p.Applicability = "current_verified"
		p.CandidateApplicability = "current_verified"
		p.Disposition = "current_verified"
		p.CanonicalBound = true
		return p
	default:
		p.Status = "unverified"
		if p.Applicability == "" {
			p.Applicability = "unknown_binding"
		}
		if p.CandidateApplicability == "" {
			p.CandidateApplicability = "unknown"
		}
		if p.Disposition == "" {
			p.Disposition = p.Applicability
		}
		p.CanonicalBound = false
		return p
	}
}

type KnowledgeItem struct {
	ID             string    `json:"id"`
	Kind           string    `json:"kind"`
	Title          string    `json:"title"`
	Content        string    `json:"content"`
	Provenance     string    `json:"provenance"`
	Status         string    `json:"status"`
	UpdatedAt      string    `json:"updated_at"`
	RequiredProofs *[]string `json:"required_proofs,omitempty"`
}

type RelationEdge struct {
	ID     string `json:"id"`
	FromID string `json:"from_id"`
	ToID   string `json:"to_id"`
	Kind   string `json:"kind"`
}

type ObservedFileChange struct {
	Path                 string   `json:"path"`
	Component            string   `json:"component,omitempty"`
	Contract             string   `json:"contract,omitempty"`
	Symbols              []string `json:"symbols,omitempty"`
	ChangeKind           string   `json:"change_kind,omitempty"`
	TaskID               string   `json:"task_id,omitempty"`
	IntentAnchor         string   `json:"intent_anchor,omitempty"`
	ObligationID         string   `json:"obligation_id,omitempty"`
	ProofID              string   `json:"proof_id,omitempty"`
	WorkspaceID          string   `json:"workspace_id,omitempty"`
	Effect               string   `json:"effect,omitempty"`
	Caption              string   `json:"caption,omitempty"`
	CaptionSource        string   `json:"caption_source,omitempty"`
	CaptionClaimedStatus string   `json:"caption_claimed_status,omitempty"`
}

func (s *Snapshot) EnsureNonNilSlices() {
	if s.Tasks == nil {
		s.Tasks = []Task{}
	}
	for i := range s.Tasks {
		if s.Tasks[i].Tags == nil {
			s.Tasks[i].Tags = []string{}
		}
		if s.Tasks[i].DependsOn == nil {
			s.Tasks[i].DependsOn = []string{}
		}
		if s.Tasks[i].Blocks == nil {
			s.Tasks[i].Blocks = []string{}
		}
	}
	if s.Events == nil {
		s.Events = []Event{}
	}
	for i := range s.Events {
		if s.Events[i].Payload == nil {
			s.Events[i].Payload = map[string]any{}
		}
	}
	if s.Agents == nil {
		s.Agents = []Agent{}
	}
	if s.Workspaces == nil {
		s.Workspaces = []Workspace{}
	}
	if s.Proofs == nil {
		s.Proofs = []Proof{}
	}
	if s.Knowledge == nil {
		s.Knowledge = []KnowledgeItem{}
	}
	if s.Relations == nil {
		s.Relations = []RelationEdge{}
	}
	if s.GravityWells == nil {
		s.GravityWells = []GravityWell{}
	}
	if s.Attention == nil {
		s.Attention = []AttentionItem{}
	}
}

func (s *Snapshot) RecomputeSummary(totalEventCount int) {
	s.EnsureNonNilSlices()
	prevBuckets := s.Summary.ActivityBuckets
	sum := Summary{
		TasksTotal:             len(s.Tasks),
		TasksTotalExact:        s.Summary.TasksTotalExact,
		TasksSampleBounded:     s.Summary.TasksSampleBounded,
		ProofCount:             len(s.Proofs),
		KnowledgeCount:         len(s.Knowledge),
		EventCount:             len(s.Events),
		EventCountIsLowerBound: s.Summary.EventCountIsLowerBound,
		ActivityBuckets:        prevBuckets,
	}
	if totalEventCount > sum.EventCount {
		sum.EventCount = totalEventCount
	}
	for _, t := range s.Tasks {
		switch NormalizeTaskStatus(t.Status) {
		case "open":
			sum.TasksOpen++
		case "in_progress":
			sum.TasksInProgress++
		case "blocked":
			sum.TasksBlocked++
		case "done", "closed":
			sum.TasksDone++
			if t.VerificationState == "verified" {
				sum.TasksVerifiedDone++
			} else {
				sum.TasksClaimedDone++
			}
		}
		if t.LeaseState == "active" {
			sum.TasksActiveLeased++
		} else if t.LeaseState == "stale" {
			sum.TasksStaleLeased++
		}
	}
	for _, ev := range s.Events {
		if ev.Tier == "" || ev.Tier == "milestone" {
			sum.MilestonesCount++
		}
	}
	for _, a := range s.Agents {
		if a.Status == "active" {
			sum.ActiveAgents++
		}
	}
	for _, w := range s.Workspaces {
		if w.Status == "active" {
			sum.ActiveWorkspaces++
		}
	}
	for _, p := range s.Proofs {
		if p.IsNonProofRecord() {
			sum.ProofsNonProofRecordsCount++
			continue
		}
		if p.IsApplicableProof() {
			sum.ProofsApplicableCount++
		} else {
			sum.ProofsUnknownBindingCount++
		}
		switch {
		case p.IsCurrentVerified():
			sum.ProofsCurrentVerifiedCount++
		case p.Status == "contradictory" || p.Applicability == "contradictory" || p.Disposition == "contradictory":
			sum.ProofsContradictoryCount++
		case p.Status == "failed" || p.Status == "denied" || p.Status == "persistence_failed" ||
			p.Applicability == "failed" || p.Applicability == "denied" || p.Applicability == "persistence_failed" || p.Applicability == "synthetic_receipt":
			sum.ProofsFailedCount++
		case p.Status == "stale" || p.Applicability == "historical_stale_head" || p.Applicability == "custody_retired" ||
			strings.HasPrefix(p.Applicability, "mismatched_"):
			sum.ProofsStaleCount++
		}
	}
	s.Summary = sum
	if len(s.Summary.ActivityBuckets) == 0 && len(s.Events) > 0 {
		tsList := make([]string, 0, len(s.Events))
		for _, ev := range s.Events {
			if ev.TS != "" {
				tsList = append(tsList, ev.TS)
			}
		}
		s.Summary.ActivityBuckets = ComputeActivityBuckets(tsList, 16)
	}
	var minSeq, maxSeq int64
	for _, ev := range s.Events {
		if ev.Seq > 0 {
			if minSeq == 0 || ev.Seq < minSeq {
				minSeq = ev.Seq
			}
			if ev.Seq > maxSeq {
				maxSeq = ev.Seq
			}
		}
	}
	s.Window = &WindowBounds{
		ObservedEvents:          len(s.Events),
		TotalEvents:             s.Summary.EventCount,
		TotalEventsIsLowerBound: s.Summary.EventCountIsLowerBound,
		MinSeq:                  minSeq,
		MaxSeq:                  maxSeq,
		Bounded:                 s.Summary.EventCountIsLowerBound || s.Summary.EventCount > len(s.Events),
	}
	s.BuildEvolutionModel()
	s.BuildEvolutionCapsules()
	if len(s.Tasks) <= 256 {
		s.ValidationConstellation = BuildValidationConstellation(s)
		s.BuildProspectiveDelivery(nil)
		s.BuildIntentCoverage()
		s.BuildCockpitOverview()
		s.BuildEvolutionMap()
	}
}

func (s *Snapshot) BuildProspectiveDelivery(obs *DeliveryWorkspaceObservation) {
	s.ProspectiveDelivery = BuildProspectiveDeliveryProjection(s, obs)
}

func (s *Snapshot) BuildEvolutionModel() {
	s.EnsureNonNilSlices()

	neighbors := make(map[string][]string, len(s.Relations))
	edgeCount := make(map[string]int, len(s.Relations))
	for i := range s.Relations {
		r := &s.Relations[i]
		neighbors[r.FromID] = append(neighbors[r.FromID], r.ToID)
		neighbors[r.ToID] = append(neighbors[r.ToID], r.FromID)
		edgeCount[r.FromID]++
		edgeCount[r.ToID]++
	}

	knowledgeByID := make(map[string]*KnowledgeItem, len(s.Knowledge))
	for i := range s.Knowledge {
		k := &s.Knowledge[i]
		knowledgeByID[k.ID] = k
	}
	proofsByTarget := make(map[string][]*Proof, len(s.Proofs))
	for i := range s.Proofs {
		p := &s.Proofs[i]
		if p.TargetRef != "" {
			proofsByTarget[p.TargetRef] = append(proofsByTarget[p.TargetRef], p)
		}
	}
	wsByTask := make(map[string][]*Workspace, len(s.Workspaces))
	for i := range s.Workspaces {
		w := &s.Workspaces[i]
		if w.TaskID != "" {
			wsByTask[w.TaskID] = append(wsByTask[w.TaskID], w)
		}
	}
	childrenByParent := make(map[string][]*Task, len(s.Tasks)/4)
	for i := range s.Tasks {
		t := &s.Tasks[i]
		if t.ParentTaskID != "" {
			childrenByParent[t.ParentTaskID] = append(childrenByParent[t.ParentTaskID], t)
		}
	}

	wells := make([]GravityWell, 0, 16)
	seenWell := make(map[string]bool, 16)

	for i := range s.Tasks {
		t := &s.Tasks[i]
		if len(wells) >= 16 {
			break
		}
		if t.ParentTaskID != "" && len(childrenByParent[t.ID]) == 0 {
			continue
		}
		if seenWell[t.ID] {
			continue
		}
		seenWell[t.ID] = true

		childTasks := childrenByParent[t.ID]
		taskIDs := []string{t.ID}
		for _, c := range childTasks {
			taskIDs = append(taskIDs, c.ID)
		}

		decIDs := []string{}
		obsIDs := []string{}
		for _, nb := range neighbors[t.ID] {
			if k, ok := knowledgeByID[nb]; ok {
				switch k.Kind {
				case "decision":
					decIDs = append(decIDs, k.ID)
				case "observation", "knowledge":
					obsIDs = append(obsIDs, k.ID)
				}
			}
		}

		proofIDs := []string{}
		verPhase := t.VerificationState
		if verPhase == "" {
			verPhase = "unverified"
		}
		hasFailed := verPhase == "failed" || verPhase == "denied" || verPhase == "persistence_failed"
		hasContradictory := verPhase == "contradictory"
		hasStale := verPhase == "stale_proof" || verPhase == "stale"
		hasCurrentVerified := verPhase == "verified"
		for _, p := range proofsByTarget[t.ID] {
			proofIDs = append(proofIDs, p.ID)
			if p.IsNonProofRecord() {

				continue
			}
			switch {
			case p.Status == "failed" || p.Status == "denied" || p.Status == "persistence_failed" || p.Applicability == "synthetic_receipt":
				hasFailed = true
			case p.Status == "contradictory" || p.Applicability == "contradictory":
				hasContradictory = true
			case p.Status == "stale" || p.Applicability == "historical_stale_head" || p.Applicability == "custody_retired" || strings.HasPrefix(p.Applicability, "mismatched_"):
				hasStale = true
			case p.IsCurrentVerified():
				hasCurrentVerified = true
			case p.Status == "claimed_unverified" && verPhase == "unverified":
				verPhase = "claimed_unverified"
			}
		}
		switch {
		case hasFailed:
			verPhase = "failed"
		case hasContradictory:
			verPhase = "contradictory"
		case hasStale:
			verPhase = "stale_proof"
		case hasCurrentVerified:
			verPhase = "verified"
		}
		if t.Status == "blocked" && verPhase == "unverified" {
			verPhase = "failed"
		}

		wsIDs := []string{}
		activeAgents := []string{}
		custody := "unclaimed"
		switch t.LeaseState {
		case "active":
			custody = "active_lease"
		case "stale":
			custody = "stale_lease"
		}
		for _, w := range wsByTask[t.ID] {
			wsIDs = append(wsIDs, w.ID)
			if w.Owner != "" && w.Status == "active" {
				activeAgents = append(activeAgents, w.Owner)
			}
			if custody == "unclaimed" {
				if w.Status == "active" {
					custody = "active_lease"
				} else if w.Status == "retired" {
					custody = "retired_custody"
				}
			}
		}
		if len(activeAgents) == 0 && t.LeaseState == "active" && t.AssignedTo != "" {
			activeAgents = append(activeAgents, t.AssignedTo)
		}

		wells = append(wells, GravityWell{
			ID:                t.ID,
			Kind:              "root_task",
			Title:             t.Title,
			Status:            t.Status,
			VerificationPhase: verPhase,
			CustodyState:      custody,
			TaskIDs:           taskIDs,
			DecisionIDs:       decIDs,
			ObservationIDs:    obsIDs,
			ProofIDs:          proofIDs,
			ActiveAgentIDs:    activeAgents,
			WorkspaceIDs:      wsIDs,
			RecordedEdgeCount: edgeCount[t.ID] + len(t.DependsOn) + len(t.Blocks),
			ChildCount:        len(childTasks),
			UpdatedAt:         t.UpdatedAt,
		})
	}

	for _, k := range s.Knowledge {
		if len(wells) >= 20 {
			break
		}
		if k.Kind != "commitment" && k.Kind != "obligation" {
			continue
		}
		if seenWell[k.ID] {
			continue
		}
		seenWell[k.ID] = true

		decIDs := []string{}
		obsIDs := []string{}
		for _, nb := range neighbors[k.ID] {
			if nk, ok := knowledgeByID[nb]; ok {
				if nk.Kind == "decision" {
					decIDs = append(decIDs, nk.ID)
				} else if nk.Kind == "observation" || nk.Kind == "knowledge" {
					obsIDs = append(obsIDs, nk.ID)
				}
			}
		}
		wells = append(wells, GravityWell{
			ID:                k.ID,
			Kind:              k.Kind,
			Title:             k.Title,
			Status:            k.Status,
			VerificationPhase: "unverified",
			CustodyState:      "unclaimed",
			TaskIDs:           []string{},
			DecisionIDs:       decIDs,
			ObservationIDs:    obsIDs,
			ProofIDs:          []string{},
			ActiveAgentIDs:    []string{},
			WorkspaceIDs:      []string{},
			RecordedEdgeCount: edgeCount[k.ID],
			ChildCount:        len(decIDs) + len(obsIDs),
			UpdatedAt:         k.UpdatedAt,
		})
	}
	s.GravityWells = wells

	var att []AttentionItem
	for _, p := range s.Proofs {
		if len(att) >= 24 {
			break
		}
		switch p.Status {
		case "failed", "denied", "contradictory", "persistence_failed":
			titlePrefix := "Failed verification proof: "
			switch p.Status {
			case "denied":
				titlePrefix = "Denied verification proof: "
			case "contradictory":
				titlePrefix = "Contradictory verification evidence: "
			case "persistence_failed":
				titlePrefix = "Evidence persistence failure: "
			}
			att = append(att, AttentionItem{
				ID:                       "att:failed:" + p.ID,
				Category:                 "failed_proof",
				GovernanceState:          "rejected_or_blocked",
				Severity:                 "high",
				RequiresHumanAction:      true,
				AutonomousRepairPossible: p.Status == "failed",
				Title:                    titlePrefix + p.TargetRef,
				Explanation:              p.Summary,
				OutcomeID:                p.TargetRef,
				ProvenanceIDs:            []string{p.ID, p.TargetRef},
				RecordedAt:               p.RecordedAt,
			})
		}
	}
	for _, t := range s.Tasks {
		if len(att) >= 24 {
			break
		}
		if t.Status == "blocked" {
			att = append(att, AttentionItem{
				ID:                       "att:blocked:" + t.ID,
				Category:                 "blocked_chain",
				GovernanceState:          "rejected_or_blocked",
				Severity:                 "high",
				RequiresHumanAction:      true,
				AutonomousRepairPossible: false,
				Title:                    "Blocked work item: " + t.Title,
				Explanation:              "Task is blocked awaiting dependency resolution or kernel-adjudicated reconciliation.",
				OutcomeID:                t.ID,
				ProvenanceIDs:            append([]string{t.ID}, t.DependsOn...),
				RecordedAt:               t.UpdatedAt,
			})
		}
	}

	if s.Summary.TasksClaimedDone > 0 {
		var sampleIDs []string
		for _, t := range s.Tasks {
			if (t.Status == "done" || t.Status == "closed") && t.VerificationState != "verified" {
				sampleIDs = append(sampleIDs, t.ID)
				if len(sampleIDs) >= 8 {
					break
				}
			}
		}
		att = append(att, AttentionItem{
			ID:                       "att:claimed_unverified_gap",
			Category:                 "claimed_unverified_gap",
			GovernanceState:          "evidence_pending",
			Severity:                 "high",
			RequiresHumanAction:      true,
			AutonomousRepairPossible: true,
			Title:                    fmt.Sprintf("%d completed tasks are claimed-only (unverified)", s.Summary.TasksClaimedDone),
			Explanation:              "Tasks marked done without passing verification proof are never displayed as verified. Independent proof execution is required before treating delivery as verified.",
			OutcomeID:                firstOrEmpty(sampleIDs),
			ProvenanceIDs:            sampleIDs,
			RecordedAt:               s.GeneratedAt,
		})
	}

	if s.Summary.TasksStaleLeased > 0 {
		var staleIDs []string
		for _, t := range s.Tasks {
			if t.LeaseState == "stale" {
				staleIDs = append(staleIDs, t.ID)
				if len(staleIDs) >= 8 {
					break
				}
			}
		}
		att = append(att, AttentionItem{
			ID:                       "att:stale_leases",
			Category:                 "stale_lease",
			GovernanceState:          "autonomous_remediation",
			Severity:                 "medium",
			RequiresHumanAction:      false,
			AutonomousRepairPossible: true,
			Title:                    fmt.Sprintf("%d open tasks hold expired leases", s.Summary.TasksStaleLeased),
			Explanation:              "Expired leases can be reclaimed or renewed autonomously by an agent without human escalation.",
			OutcomeID:                firstOrEmpty(staleIDs),
			ProvenanceIDs:            staleIDs,
			RecordedAt:               s.GeneratedAt,
		})
	}
	for _, k := range s.Knowledge {
		if len(att) >= 24 {
			break
		}
		if k.Kind == "obligation" && strings.EqualFold(k.Status, "open") {
			att = append(att, AttentionItem{
				ID:                       "att:obligation:" + k.ID,
				Category:                 "unresolved_obligation",
				GovernanceState:          "evidence_pending",
				Severity:                 "medium",
				RequiresHumanAction:      true,
				AutonomousRepairPossible: false,
				Title:                    "Open governance obligation: " + k.Title,
				Explanation:              k.Content,
				OutcomeID:                k.ID,
				ProvenanceIDs:            []string{k.ID},
				RecordedAt:               k.UpdatedAt,
			})
		}
	}
	s.Attention = att
}

func firstOrEmpty(list []string) string {
	if len(list) == 0 {
		return ""
	}
	return list[0]
}

func ComputeActivityBuckets(timestamps []string, numBuckets int) []int {
	if numBuckets < 2 {
		numBuckets = 16
	}
	buckets := make([]int, numBuckets)
	if len(timestamps) == 0 {
		return buckets
	}
	parsed := make([]int64, 0, len(timestamps))
	var minT, maxT int64
	for _, raw := range timestamps {
		t, err := time.Parse(time.RFC3339, raw)
		if err != nil {
			continue
		}
		sec := t.Unix()
		if len(parsed) == 0 || sec < minT {
			minT = sec
		}
		if len(parsed) == 0 || sec > maxT {
			maxT = sec
		}
		parsed = append(parsed, sec)
	}
	if len(parsed) == 0 {
		return buckets
	}
	span := maxT - minT
	if span <= 0 {
		buckets[numBuckets-1] = len(parsed)
		return buckets
	}
	for _, sec := range parsed {
		idx := int(((sec - minT) * int64(numBuckets-1)) / span)
		if idx < 0 {
			idx = 0
		}
		if idx >= numBuckets {
			idx = numBuckets - 1
		}
		buckets[idx]++
	}
	return buckets
}

func NormalizeTaskStatus(raw string) string {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "in_progress", "in-progress", "active", "claimed", "working":
		return "in_progress"
	case "blocked", "waiting", "stalled":
		return "blocked"
	case "done", "completed", "verified":
		return "done"
	case "closed", "cancelled", "archived":
		return "closed"
	case "open", "todo", "pending", "queued", "new", "ready":
		return "open"
	default:
		return "unknown"
	}
}

func NormalizePriority(raw string) string {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "critical", "urgent", "p0", "p1", "high":
		return "high"
	case "low", "p3", "minor", "trivial":
		return "low"
	default:
		return "medium"
	}
}

func (s *Snapshot) Validate() error {
	if s == nil {
		return errors.New("snapshot is nil")
	}
	if s.SchemaVersion != SchemaVersion {
		return fmt.Errorf("unsupported schema_version %q (expected %q)", s.SchemaVersion, SchemaVersion)
	}
	if !s.Source.ReadOnly {
		return errors.New("snapshot source must declare read_only=true")
	}
	switch s.Source.Mode {
	case "local_sqlite", "cloud", "cloud_dpop", "fixture", "disconnected":
	default:
		return fmt.Errorf("invalid source.mode %q", s.Source.Mode)
	}
	switch s.Source.Freshness {
	case "live", "stale", "degraded", "fixture", "disconnected":
	default:
		return fmt.Errorf("invalid source.freshness %q", s.Source.Freshness)
	}
	return nil
}

func DisconnectedSnapshot(repo, notice string) Snapshot {
	if strings.TrimSpace(repo) == "" {
		repo = "unconnected"
	}
	if strings.TrimSpace(notice) == "" {
		notice = "No Decapod database connected. Point --repo at a repository containing .decapod/data/decapod.db or launch with --fixture."
	}
	s := Snapshot{
		SchemaVersion: SchemaVersion,
		GeneratedAt:   time.Now().UTC().Format(time.RFC3339),
		Source: Source{
			Mode:       "disconnected",
			Repository: repo,
			Branch:     "",
			HeadSHA:    "",
			Freshness:  "disconnected",
			Watermark:  "0",
			ReadOnly:   true,
			Notice:     notice,
		},
	}
	s.RecomputeSummary(0)
	return s
}

func FixtureSnapshot() Snapshot {
	now := time.Now().UTC()
	ts := func(delta time.Duration) string {
		return now.Add(delta).Format(time.RFC3339)
	}
	const observedHead = "8f4c2a1d34932aee485a7c42ada73ce09399518e"
	missingReadback := []string{"prf_01dm_unknown_budget_readback"}

	s := Snapshot{
		SchemaVersion: SchemaVersion,
		GeneratedAt:   now.Format(time.RFC3339),
		Source: Source{
			Mode:       "fixture",
			Repository: "DecapodLabs/demo-cockpit",
			Branch:     "agent/agent-orion/code_01dm_reconc04-policy-envelope",
			CheckoutID: "fixture-orion-policy-envelope",
			HeadSHA:    observedHead[:12],
			HeadCommit: observedHead,
			FixtureBaseline: &FixtureBaseline{
				Ref:    "refs/heads/main",
				Commit: "842cb988339a6f0d82449fe5425caebfdbf11317",
			},
			Freshness: "fixture",
			Watermark: "fixture-seq-4208",
			ReadOnly:  true,
			Notice:    "FIXTURE MODE: Displaying built-in demonstration data. Connect a Decapod repository (--repo <path>) to inspect live SQLite state.",
		},
		Tasks: []Task{
			{
				ID:                "arch_01dm_topo01",
				Title:             "Enforce multi-shard tenant-affine routing with fail-closed generation fences",
				Description:       "Route authenticated device requests via server-owned instance registry keyed by (instance_id, database_name, placement_generation).",
				Status:            "done",
				Priority:          "high",
				Owner:             "agent-atlas",
				AssignedTo:        "agent-atlas",
				Tags:              []string{"topology", "routing", "security"},
				DependsOn:         []string{},
				Blocks:            []string{"feat_01dm_migr02", "perf_01dm_pool03"},
				Component:         "control-plane",
				LeaseExpiresAt:    ts(-5 * time.Minute),
				LeaseGeneration:   2,
				LeaseState:        "none",
				VerificationState: "verified",
				IntentAnchor:      "intent:topology-v2",
				Revision:          6,
				CreatedAt:         ts(-6 * time.Hour),
				UpdatedAt:         ts(-25 * time.Minute),
				CompletedAt:       ts(-25 * time.Minute),
			},
			{
				ID:                "feat_01dm_migr02",
				Title:             "Execute cross-shard migration with mutation-boundary write fencing",
				Description:       "Fence source writes, capture authoritative WAL LSN watermark, transfer snapshot, commit atomic generation bump, and verify rollback continuity.",
				Status:            "in_progress",
				Priority:          "high",
				Owner:             "agent-vega",
				AssignedTo:        "agent-vega",
				Tags:              []string{"migration", "fencing", "pg17"},
				DependsOn:         []string{"arch_01dm_topo01"},
				Blocks:            []string{"code_01dm_reconc04"},
				Component:         "migration-engine",
				LeaseExpiresAt:    ts(24 * time.Minute),
				LeaseGeneration:   3,
				LeaseState:        "active",
				VerificationState: "verified",
				IntentAnchor:      "intent:cross-shard-migration",
				Revision:          9,
				CreatedAt:         ts(-4 * time.Hour),
				UpdatedAt:         ts(-90 * time.Second),
			},
			{
				ID:                "perf_01dm_pool03",
				Title:             "Clamp per-tenant pool budgets and keyset seek over 10k+ tasks",
				Description:       "Isolate noisy-neighbor connection bursts while keeping quiet co-located tenant p99 under 2ms.",
				Status:            "in_progress",
				Priority:          "high",
				Owner:             "agent-lyra",
				AssignedTo:        "agent-lyra",
				Tags:              []string{"data-plane", "latency", "pooler"},
				DependsOn:         []string{"arch_01dm_topo01"},
				Blocks:            []string{},
				Component:         "data-plane",
				LeaseExpiresAt:    ts(18 * time.Minute),
				LeaseGeneration:   1,
				LeaseState:        "active",
				VerificationState: "claimed_unverified",
				IntentAnchor:      "intent:elastic-data-plane",
				Revision:          4,
				CreatedAt:         ts(-3 * time.Hour),
				UpdatedAt:         ts(-3 * time.Minute),
			},
			{
				ID:                "code_01dm_reconc04",
				Title:             "Wire report-only policy envelope into infrastructure reconciler",
				Description:       "Default all policy envelopes strictly to report_only with explicit expiry, emergency stop, and unknown_outcome budget custody.",
				Status:            "blocked",
				Priority:          "high",
				Owner:             "agent-orion",
				AssignedTo:        "agent-orion",
				Tags:              []string{"reconciler", "economics", "safety"},
				DependsOn:         []string{"feat_01dm_migr02"},
				Blocks:            []string{"docs_01dm_roll05"},
				Component:         "reconciler",
				LeaseExpiresAt:    ts(-11 * time.Minute),
				LeaseGeneration:   1,
				LeaseState:        "stale",
				VerificationState: "unverified",
				IntentAnchor:      "intent:bounded-reconciliation",
				Revision:          3,
				CreatedAt:         ts(-2 * time.Hour),
				UpdatedAt:         ts(-6 * time.Minute),
			},
			{
				ID:              "docs_01dm_roll05",
				Title:           "Publish operator runbook for emergency stop and readback recovery",
				Description:     "Document non-destructive readback reconciliation for unknown_outcome budget holds.",
				Status:          "open",
				Priority:        "medium",
				Owner:           "",
				AssignedTo:      "",
				Tags:            []string{"runbook", "ops"},
				DependsOn:       []string{"code_01dm_reconc04"},
				Blocks:          []string{},
				Component:       "operations",
				LeaseGeneration: 0,
				IntentAnchor:    "intent:operator-runbook",
				Revision:        1,
				CreatedAt:       ts(-90 * time.Minute),
				UpdatedAt:       ts(-40 * time.Minute),
			},
			{
				ID:                "secu_01dm_csp06",
				Title:             "Verify strict CSP and zero mutating verbs on cockpit surface",
				Description:       "Confirm GET/HEAD-only enforcement, 405 Method Not Allowed on mutations, and strict textContent rendering.",
				Status:            "done",
				Priority:          "low",
				Owner:             "agent-atlas",
				AssignedTo:        "agent-atlas",
				Tags:              []string{"security", "cockpit"},
				DependsOn:         []string{},
				Blocks:            []string{},
				Component:         "cockpit",
				LeaseGeneration:   1,
				LeaseState:        "none",
				VerificationState: "claimed_unverified",
				IntentAnchor:      "intent:readonly-cockpit",
				Revision:          2,
				CreatedAt:         ts(-5 * time.Hour),
				UpdatedAt:         ts(-50 * time.Minute),
				CompletedAt:       ts(-50 * time.Minute),
			},
		},
		Events: []Event{
			{
				EventID: "evt_01dm_4208",
				Seq:     4208,
				TS:      ts(-45 * time.Second),
				Stream:  "proof",
				Kind:    "proof.verified",
				Tier:    "milestone",
				Actor:   "agent-vega",
				TaskID:  "feat_01dm_migr02",
				Summary: "3-instance PG17 -race proof passed: gen 1->2 cutover (103ms) and rollback 2->3 with 0 lost writes",
				Payload: map[string]any{"duration_ms": 103, "watermark_lsn": "0/1E6E040", "split_brain_writes": 0},
			},
			{
				EventID: "evt_01dm_4207",
				Seq:     4207,
				TS:      ts(-2 * time.Minute),
				Stream:  "work",
				Kind:    "task.lease.renewed",
				Tier:    "heartbeat",
				Actor:   "agent-lyra",
				TaskID:  "perf_01dm_pool03",
				Summary: "Renewed exclusive custody lease for noisy-neighbor pool isolation benchmark",
				Payload: map[string]any{"quiet_p99_ms": 1.91, "noisy_saturated": 10},
			},
			{
				EventID: "evt_01dm_4206",
				Seq:     4206,
				TS:      ts(-5 * time.Minute),
				Stream:  "governance",
				Kind:    "obligation.evaluated",
				Tier:    "milestone",
				Actor:   "agent-orion",
				TaskID:  "code_01dm_reconc04",
				Summary: "Policy envelope verified: default report_only enforced; emergency_stop cut-off tested",
				Payload: map[string]any{"execution_mode": "report_only", "dispatches": 0},
			},
			{
				EventID: "evt_01dm_4205",
				Seq:     4205,
				TS:      ts(-14 * time.Minute),
				Stream:  "work",
				Kind:    "task.completed",
				Tier:    "milestone",
				Actor:   "agent-atlas",
				TaskID:  "arch_01dm_topo01",
				Summary: "Completed multi-shard tenant-affine routing with full forced-RLS verification",
				Payload: map[string]any{"forced_rls_relations": 149, "status": "done"},
			},
			{
				EventID: "evt_01dm_4204",
				Seq:     4204,
				TS:      ts(-28 * time.Minute),
				Stream:  "knowledge",
				Kind:    "decision.recorded",
				Tier:    "milestone",
				Actor:   "agent-atlas",
				TaskID:  "arch_01dm_topo01",
				Summary: "Recorded architecture decision: separate control-plane survivability from data-plane shard transitions",
				Payload: map[string]any{"decision_id": "dec_01dm_control_plane"},
			},
		},
		Agents: []Agent{
			{
				AgentID:          "agent-vega",
				Status:           "active",
				CurrentTaskID:    "feat_01dm_migr02",
				CurrentTaskTitle: "Execute cross-shard migration with mutation-boundary write fencing",
				WorkspaceBranch:  "agent/agent-vega/feat_01dm_migr02-cross-shard",
				LastSeenAt:       ts(-45 * time.Second),
				LeaseExpiresAt:   ts(24 * time.Minute),
				TrustLevel:       "verified",
			},
			{
				AgentID:          "agent-lyra",
				Status:           "active",
				CurrentTaskID:    "perf_01dm_pool03",
				CurrentTaskTitle: "Clamp per-tenant pool budgets and keyset seek over 10k+ tasks",
				WorkspaceBranch:  "agent/agent-lyra/perf_01dm_pool03-elastic-pool",
				LastSeenAt:       ts(-2 * time.Minute),
				LeaseExpiresAt:   ts(18 * time.Minute),
				TrustLevel:       "verified",
			},
			{
				AgentID:          "agent-orion",
				Status:           "idle",
				CurrentTaskID:    "code_01dm_reconc04",
				CurrentTaskTitle: "Wire report-only policy envelope into infrastructure reconciler",
				WorkspaceBranch:  "agent/agent-orion/code_01dm_reconc04-policy-envelope",
				LastSeenAt:       ts(-6 * time.Minute),
				LeaseExpiresAt:   ts(11 * time.Minute),
				TrustLevel:       "basic",
			},
			{
				AgentID:          "agent-atlas",
				Status:           "stale",
				CurrentTaskID:    "",
				CurrentTaskTitle: "",
				WorkspaceBranch:  "agent/agent-atlas/arch_01dm_topo01-topology",
				LastSeenAt:       ts(-45 * time.Minute),
				LeaseExpiresAt:   "",
				TrustLevel:       "verified",
			},
		},
		Workspaces: []Workspace{
			{
				ID:             "ws_vega_migr02",
				Branch:         "agent/agent-vega/feat_01dm_migr02-cross-shard",
				Owner:          "agent-vega",
				Status:         "active",
				TaskID:         "feat_01dm_migr02",
				LeaseExpiresAt: ts(24 * time.Minute),
				UpdatedAt:      ts(-45 * time.Second),
			},
			{
				ID:             "ws_lyra_pool03",
				Branch:         "agent/agent-lyra/perf_01dm_pool03-elastic-pool",
				Owner:          "agent-lyra",
				Status:         "active",
				TaskID:         "perf_01dm_pool03",
				LeaseExpiresAt: ts(18 * time.Minute),
				UpdatedAt:      ts(-2 * time.Minute),
			},
			{
				ID:             "ws_orion_reconc04",
				Branch:         "agent/agent-orion/code_01dm_reconc04-policy-envelope",
				Owner:          "agent-orion",
				Status:         "idle",
				TaskID:         "code_01dm_reconc04",
				LeaseExpiresAt: ts(11 * time.Minute),
				UpdatedAt:      ts(-6 * time.Minute),
			},
			{
				ID:             "ws_atlas_topo01",
				Branch:         "agent/agent-atlas/arch_01dm_topo01-topology",
				Owner:          "agent-atlas",
				Status:         "retired",
				TaskID:         "arch_01dm_topo01",
				LeaseExpiresAt: "",
				UpdatedAt:      ts(-25 * time.Minute),
			},
		},
		Proofs: []Proof{
			{
				ID:                     "prf_01dm_report_only",
				Kind:                   "proof_event",
				Status:                 "unverified",
				RecordedStatus:         "pass",
				ObservationHeadSHA:     observedHead,
				CandidateApplicability: "unknown",
				Applicability:          "unknown_binding",
				Disposition:            "unknown_binding",
				CanonicalSource:        "fixture:proof_events",
				TargetRef:              "code_01dm_reconc04",
				Summary:                "Policy envelope report-only check",
				RecordedAt:             ts(-10 * time.Minute),
				ObservedAt:             now.Format(time.RFC3339),
				AssuranceClass:         "fixture_check",
			},
			{
				ID:                     "prf_01dm_pg17_mig",
				Kind:                   "task_verification",
				Status:                 "verified",
				RecordedStatus:         "passed",
				CandidateSHA:           observedHead,
				ObservationHeadSHA:     observedHead,
				TreeSHA:                "3b7d1a9f0c2e4815a6d9302c7f14b8e2019c5d4a",
				BaseSHA:                "842cb988339a6f0d82449fe5425caebfdbf11317",
				CandidateApplicability: "current_verified",
				Applicability:          "current_verified",
				Disposition:            "current_verified",
				ReceiptID:              "rcpt_01dm_pg17_mig",
				ReceiptSource:          "sqlite:task_verification/feat_01dm_migr02",
				CanonicalSource:        "fixture:task_verification",
				CanonicalBound:         true,
				Producer:               "pg17-race-harness",
				Environment:            "darwin/arm64 · pg17 · -race",
				CoverageScope:          "migration-engine/cutover+rollback",
				PolicyRevision:         "policy:repo.pr-readiness.v1",
				TargetRef:              "feat_01dm_migr02",
				Summary:                "3-instance PG17 -race forward migration, write fence, crash-after-commit recovery, and rollback verified",
				RecordedAt:             ts(-45 * time.Second),
				ObservedAt:             now.Format(time.RFC3339),
				AssuranceClass:         "measured_pg17_race",
			},
			{
				ID:                     "prf_01dm_dr_restore",
				Kind:                   "proof_event",
				Status:                 "verified",
				RecordedStatus:         "passed",
				CandidateSHA:           observedHead,
				ObservationHeadSHA:     observedHead,
				TreeSHA:                "3b7d1a9f0c2e4815a6d9302c7f14b8e2019c5d4a",
				BaseSHA:                "842cb988339a6f0d82449fe5425caebfdbf11317",
				CandidateApplicability: "current_verified",
				Applicability:          "current_verified",
				Disposition:            "current_verified",
				ReceiptID:              "rcpt_01dm_dr_restore",
				ReceiptSource:          "sqlite:proof_events/prf_01dm_dr_restore",
				CanonicalSource:        "fixture:proof_events",
				CanonicalBound:         true,
				Producer:               "catalog-digest-verifier",
				Environment:            "linux/amd64 · pg17 · rls-audit",
				CoverageScope:          "control-plane/149-rls-relations",
				PolicyRevision:         "policy:repo.pr-readiness.v1",
				TargetRef:              "arch_01dm_topo01",
				Summary:                "Encrypted logical DR full restore verified across 149 forced-RLS relations",
				RecordedAt:             ts(-15 * time.Minute),
				ObservedAt:             now.Format(time.RFC3339),
				AssuranceClass:         "cryptographic_catalog_digest",
			},
			{
				ID:                     "prf_01dm_pool_slo",
				Kind:                   "claim",
				Status:                 "pending",
				RecordedStatus:         "running",
				ObservationHeadSHA:     observedHead,
				CandidateApplicability: "unknown",
				Applicability:          "claim_only",
				Disposition:            "claim_only",
				CanonicalSource:        "fixture:claims",
				CanonicalBound:         false,
				Producer:               "pool-slo-bench",
				Environment:            "linux/amd64 · 10x-saturation",
				CoverageScope:          "data-plane/tenant-pool-p99",
				PolicyRevision:         "policy:repo.pr-readiness.v1",
				TargetRef:              "perf_01dm_pool03",
				Summary:                "Quiet co-located tenant p99 latency <= 2ms under 10x noisy-neighbor saturation",
				RecordedAt:             ts(-3 * time.Minute),
				ObservedAt:             now.Format(time.RFC3339),
				AssuranceClass:         "in_flight_benchmark",
			},
			{
				ID:                     "prf_01dm_policy_gate",
				Kind:                   "approval",
				Status:                 "approved",
				RecordedStatus:         "approved",
				ObservationHeadSHA:     observedHead,
				CandidateApplicability: "not_applicable",
				Applicability:          "approval_only",
				Disposition:            "approval_only",
				AcceptanceState:        "accepted",
				PublicationState:       "not_published",
				CanonicalSource:        "fixture:approvals",
				CanonicalBound:         false,
				Producer:               "operator-review",
				Environment:            "governance-gate",
				CoverageScope:          "reconciler/policy-envelope",
				PolicyRevision:         "policy:destructive-ops.v1",
				TargetRef:              "code_01dm_reconc04",
				Summary:                "Operator policy envelope guardrails approved: report_only default & mandatory expiry",
				RecordedAt:             ts(-8 * time.Minute),
				ObservedAt:             now.Format(time.RFC3339),
				AssuranceClass:         "human_approval",
			},
			{
				ID:             "prf_01dm_csp_prior_sha",
				Kind:           "proof_event",
				Status:         "stale",
				RecordedStatus: "passed",
				CandidateSHA:   "842cb988339a6f0d82449fe5425caebfdbf11317",
				BaseSHA:        "842cb988339a6f0d82449fe5425caebfdbf11317",
				ReceiptID:      "rcpt_01dm_csp_prior",
				ReceiptSource:  "sqlite:proof_events/prf_01dm_csp_prior_sha",
				CanonicalBound: false,
				Applicability:  "historical_stale_head",
				Producer:       "csp-header-probe",
				Environment:    "node-24 · ui-test",
				CoverageScope:  "cockpit/csp-readonly",
				PolicyRevision: "policy:repo.pr-readiness.v1",
				TargetRef:      "secu_01dm_csp06",
				Summary:        "CSP & 405 readonly suite passed on prior base commit before HEAD moved",
				RecordedAt:     ts(-55 * time.Minute),
				AssuranceClass: "historical_ci_check",
			},
			{
				ID:             "prf_01dm_csp_skipped_fuzz",
				Kind:           "proof_event",
				Status:         "pending",
				RecordedStatus: "skipped",
				CandidateSHA:   observedHead,
				Producer:       "csp-fuzz-suite",
				Environment:    "ci-optional-runner",
				CoverageScope:  "cockpit/csp-fuzz",
				PolicyRevision: "policy:repo.pr-readiness.v1",
				TargetRef:      "secu_01dm_csp06",
				Summary:        "Extended header fuzzing check was skipped in fast lane",
				RecordedAt:     ts(-12 * time.Minute),
				AssuranceClass: "skipped_check",
			},
		},
		Knowledge: []KnowledgeItem{
			{
				ID:         "knw_01dm_fence",
				Kind:       "commitment",
				Title:      "Mutation-boundary write fencing requires DB-level read-only enforcement",
				Content:    "Router cache eviction alone cannot stop already-open connections during cutover. Source shards must revoke DML grants, flip default_transaction_read_only=on, and terminate active writers before capturing the WAL LSN watermark.",
				Provenance: "claim:migration-write-fence",
				Status:     "active",
				UpdatedAt:  ts(-20 * time.Minute),
			},
			{
				ID:         "dec_01dm_control_plane",
				Kind:       "decision",
				Title:      "Separate control-plane survivability from data-plane shard transitions",
				Content:    "Identity, billing, placement authority, and encrypted credential custody remain strictly on the control plane so data-plane shard maintenance or quarantine never interrupts authentication.",
				Provenance: "session:arch-review-01",
				Status:     "accepted",
				UpdatedAt:  ts(-28 * time.Minute),
			},
			{
				ID:             "obl_01dm_unknown_budget",
				Kind:           "obligation",
				Title:          "Preserve unknown_outcome spend holds until independent readback reconciles",
				Content:        "Any timeout or lost acknowledgment after external provider dispatch must hold reserved budget in unknown_outcome against portfolio margin until read-only observation proves completion or non-effect.",
				Provenance:     "intent:bounded-reconciliation",
				Status:         "open",
				RequiredProofs: &missingReadback,
				UpdatedAt:      ts(-7 * time.Minute),
			},
			{
				ID:         "rz_01dm_schema_migrations",
				Kind:       "risk_zone",
				Title:      "Historical schema migrations (001..N) are byte-for-byte immutable",
				Content:    "Trust level: elevated | Approval required: true. Any schema evolution must ship as an additive forward migration without rewriting prior migration checksums.",
				Provenance: "risk_zone:schema_immutability",
				Status:     "enforced",
				UpdatedAt:  ts(-3 * time.Hour),
			},
		},
		Relations: []RelationEdge{
			{ID: "rel_1", FromID: "feat_01dm_migr02", ToID: "arch_01dm_topo01", Kind: "depends_on"},
			{ID: "rel_2", FromID: "perf_01dm_pool03", ToID: "arch_01dm_topo01", Kind: "depends_on"},
			{ID: "rel_3", FromID: "code_01dm_reconc04", ToID: "feat_01dm_migr02", Kind: "depends_on"},
			{ID: "rel_4", FromID: "docs_01dm_roll05", ToID: "code_01dm_reconc04", Kind: "depends_on"},
			{ID: "rel_5", FromID: "obl_01dm_unknown_budget", ToID: "dec_01dm_control_plane", Kind: "governed_by"},
		},
	}
	s.Summary.ActivityBuckets = []int{2, 4, 3, 6, 8, 5, 9, 12, 7, 14, 18, 11, 15, 22, 19, 25}
	s.RecomputeSummary(len(s.Events))
	s.BuildProspectiveDelivery(&DeliveryWorkspaceObservation{
		TargetBaseRef:   "refs/heads/main",
		AcceptedBaseSHA: "842cb988339a6f0d82449fe5425caebfdbf11317",
		RecordedBaseSHA: "842cb988339a6f0d82449fe5425caebfdbf11317",
		MergeBaseSHA:    "842cb988339a6f0d82449fe5425caebfdbf11317",
		BaselineProv:    "fixture:pinned_baseline",
		Branch:          s.Source.Branch,
		HeadSHA:         observedHead,
		WorkspaceProv:   "fixture:workspace_observation",
		RecordedPRPlan: &RecordedPRPlan{
			PlanID:            "plan:fixture-policy-envelope",
			Title:             "Enforce report-only policy envelope and cross-shard write fencing",
			Intent:            "Deliver bounded reconciliation guardrails, cross-shard migration fencing, and tenant pool clamps with independent proof.",
			State:             "APPROVED",
			TargetBaseRef:     "refs/heads/main",
			PlannedBaseSHA:    "842cb988339a6f0d82449fe5425caebfdbf11317",
			PlannedScopePaths: []string{"reconciler/policy_envelope.go", "migration-engine/write_fence.go", "data-plane/pool_budget.go"},
			TodoIDs:           []string{"feat_01dm_migr02", "perf_01dm_pool03", "code_01dm_reconc04"},
			ProofHooks:        []string{"go test -race ./...", "decapod validate"},
			UpdatedAt:         ts(-6 * time.Minute),
			Provenance:        "fixture:.decapod/governance.json#/sections/plan",
		},
		PublishedPR: nil,
		CommittedCommits: []DeliveryAuditCommit{
			{
				SHA:          observedHead,
				ShortSHA:     observedHead[:12],
				Subject:      "feat(reconciler): enforce report-only policy envelope for code_01dm_reconc04",
				Timestamp:    ts(-6 * time.Minute),
				FilesChanged: 2,
			},
			{
				SHA:          "3c9b117a20d8e4419fb0042f1077cc1aa88e1209",
				ShortSHA:     "3c9b117a20d8",
				Subject:      "feat(migration-engine): add WAL LSN write fence for feat_01dm_migr02",
				Timestamp:    ts(-20 * time.Minute),
				FilesChanged: 1,
			},
		},
		CommittedFiles: []DeliveryAuditFile{
			{Path: "reconciler/policy_envelope.go", Status: "modified", Component: "reconciler"},
			{Path: "migration-engine/write_fence.go", Status: "modified", Component: "migration-engine"},
			{Path: "scripts/fixture-notes.md", Status: "added", Component: "scripts"},
		},
		UncommittedFiles: []DeliveryAuditFile{
			{Path: "data-plane/pool_budget.go", Status: "unstaged", Component: "data-plane", Uncommitted: true, OmittedFromPR: true},
		},
	})
	return s
}
