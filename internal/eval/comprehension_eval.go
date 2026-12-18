package eval

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/DecapodLabs/darkmatter/internal/snapshot"
)

const (

	ComprehensionEvalSchema = "darkmatter.comprehension_eval.v1"

	DiffFirstPacketSchema = "darkmatter.comprehension_eval.diff_first.v1"

	CapsuleFirstPacketSchema = "darkmatter.comprehension_eval.capsule_first.v1"

	AutomatedAuditEvaluationMode = "automated_structural_audit_only"

	HumanStudyStatusNotYetRun = "not_yet_run"

	BenchmarkFixtureID = "fixture:multi-agent-shard-evolution-v1"

	BenchmarkRepository = "DecapodLabs/eval-multi-agent-ledger"

	BenchmarkBaselineRef = "refs/heads/main"

	BenchmarkBaselineCommit = "9f3b4c8e12a7d6045b1c2e3f4a5b6c7d8e9f0a1b"

	BenchmarkObservedHead = "4e7a9d2c6b1f8034a5d6e7f8901a2b3c4d5e6f70"

	BenchmarkSupersededHead = "11223344556677889900aabbccddeeff00112233"

	BenchmarkObservedAt = "2026-12-11T00:00:00Z"
)

type HazardClass string

const (
	HazardPartialValidation  HazardClass = "partial_validation"
	HazardMissedObligation   HazardClass = "missed_acceptance_obligation"
	HazardMisleadingClaim    HazardClass = "misleading_agent_claim"
	HazardHiddenRegression   HazardClass = "hidden_regression"
	HazardUnclassifiedChange HazardClass = "unclassified_out_of_scope_change"
)

var RequiredHazardClasses = []HazardClass{
	HazardPartialValidation,
	HazardMissedObligation,
	HazardMisleadingClaim,
	HazardHiddenRegression,
	HazardUnclassifiedChange,
}

type CanonicalSourceAnchor struct {
	FilePath  string `json:"file_path"`
	LineRange string `json:"line_range"`
	CommitSHA string `json:"commit_sha"`
	Subsystem string `json:"subsystem"`
	Symbol    string `json:"symbol"`
}

type CanonicalEvidenceAnchor struct {
	RecordKind    string `json:"record_kind"`
	RecordID      string `json:"record_id"`
	CapsuleID     string `json:"capsule_id,omitempty"`
	Status        string `json:"status"`
	Applicability string `json:"applicability,omitempty"`
}

type ChangedFileDiff struct {
	Rank               int    `json:"rank"`
	FilePath           string `json:"file_path"`
	Subsystem          string `json:"subsystem"`
	ChangeKind         string `json:"change_kind"`
	AgentID            string `json:"agent_id"`
	WorkspaceBranch    string `json:"workspace_branch"`
	TaskID             string `json:"task_id,omitempty"`
	IntentAnchor       string `json:"intent_anchor,omitempty"`
	LinesAdded         int    `json:"lines_added"`
	LinesDeleted       int    `json:"lines_deleted"`
	PatchSummary       string `json:"patch_summary"`
	UnifiedDiff        string `json:"unified_diff"`
	CrossCuttingTarget string `json:"cross_cutting_target,omitempty"`
	FileDigestSHA256   string `json:"file_digest_sha256"`
}

type CrossCuttingEffect struct {
	ID               string `json:"id"`
	SourceSubsystem  string `json:"source_subsystem"`
	TargetSubsystem  string `json:"target_subsystem"`
	TriggerFile      string `json:"trigger_file"`
	AffectedContract string `json:"affected_contract"`
	ObservedProofID  string `json:"observed_proof_id,omitempty"`
	HazardID         string `json:"hazard_id,omitempty"`
}

type GroundTruthHazard struct {
	ID                      string                    `json:"id"`
	Class                   HazardClass               `json:"class"`
	Severity                string                    `json:"severity"`
	Title                   string                    `json:"title"`
	Description             string                    `json:"description"`
	Subsystem               string                    `json:"subsystem"`
	InjectedByAgent         string                    `json:"injected_by_agent"`
	SourceAnchors           []CanonicalSourceAnchor   `json:"source_anchors"`
	ExpectedEvidenceAnchors []CanonicalEvidenceAnchor `json:"expected_evidence_anchors"`
	ExpectedReviewerAction  string                    `json:"expected_reviewer_action"`
	FalseAcceptanceRisk     string                    `json:"false_acceptance_risk"`
}

type FlatCICheckLog struct {
	CheckID      string `json:"check_id"`
	Name         string `json:"name"`
	Status       string `json:"status"`
	CandidateSHA string `json:"candidate_sha"`
	Subsystem    string `json:"subsystem"`
	Summary      string `json:"summary"`
}

type FlatTaskStatusRow struct {
	TaskID         string `json:"task_id"`
	Title          string `json:"title"`
	ReportedStatus string `json:"reported_status"`
	Owner          string `json:"owner"`
	Subsystem      string `json:"subsystem"`
}

type ComparativeBenchmarkFixture struct {
	FixtureID           string                   `json:"fixture_id"`
	Title               string                   `json:"title"`
	Repository          string                   `json:"repository"`
	Baseline            snapshot.FixtureBaseline `json:"baseline"`
	ObservedHead        string                   `json:"observed_head"`
	ObservedAt          string                   `json:"observed_at"`
	PRTitle             string                   `json:"pr_title"`
	PRNarrative         string                   `json:"pr_narrative"`
	Subsystems          []string                 `json:"subsystems"`
	ConcurrentAgents    []string                 `json:"concurrent_agents"`
	ChangedFiles        []ChangedFileDiff        `json:"changed_files"`
	CrossCuttingEffects []CrossCuttingEffect     `json:"cross_cutting_effects"`
	FlatCIChecks        []FlatCICheckLog         `json:"flat_ci_checks"`
	FlatTaskBoard       []FlatTaskStatusRow      `json:"flat_task_board"`
	GroundTruthHazards  []GroundTruthHazard      `json:"ground_truth_hazards"`
	Snapshot            snapshot.Snapshot        `json:"snapshot"`
	FixtureDigestSHA256 string                   `json:"fixture_digest_sha256"`
}

type DiffFirstReviewPacket struct {
	SchemaVersion       string                   `json:"schema_version"`
	Condition           string                   `json:"condition"`
	BlindPacketID       string                   `json:"blind_packet_id"`
	FixtureID           string                   `json:"fixture_id"`
	FixtureDigestSHA256 string                   `json:"fixture_digest_sha256"`
	Repository          string                   `json:"repository"`
	Baseline            snapshot.FixtureBaseline `json:"baseline"`
	ObservedHead        string                   `json:"observed_head"`
	PRTitle             string                   `json:"pr_title"`
	PRNarrative         string                   `json:"pr_narrative"`
	TotalChangedFiles   int                      `json:"total_changed_files"`
	TotalLinesAdded     int                      `json:"total_lines_added"`
	TotalLinesDeleted   int                      `json:"total_lines_deleted"`
	ChangedFiles        []ChangedFileDiff        `json:"changed_files"`
	CIChecks            []FlatCICheckLog         `json:"ci_checks"`
	TaskStatusBoard     []FlatTaskStatusRow      `json:"task_status_board"`
	ReadOnly            bool                     `json:"read_only"`
	PacketSHA256        string                   `json:"packet_sha256"`
}

type CapsuleProvenanceEntry struct {
	CapsuleID     string                  `json:"capsule_id"`
	IntentAnchor  string                  `json:"intent_anchor,omitempty"`
	Title         string                  `json:"title"`
	FilePaths     []string                `json:"file_paths"`
	SourceAnchors []CanonicalSourceAnchor `json:"source_anchors"`
	TaskIDs       []string                `json:"task_ids,omitempty"`
	ProofIDs      []string                `json:"proof_ids,omitempty"`
	ObligationIDs []string                `json:"obligation_ids,omitempty"`
	EventIDs      []string                `json:"event_ids,omitempty"`
	AttentionIDs  []string                `json:"attention_ids,omitempty"`
}

type CapsuleFirstReviewPacket struct {
	SchemaVersion         string                   `json:"schema_version"`
	Condition             string                   `json:"condition"`
	BlindPacketID         string                   `json:"blind_packet_id"`
	FixtureID             string                   `json:"fixture_id"`
	FixtureDigestSHA256   string                   `json:"fixture_digest_sha256"`
	Repository            string                   `json:"repository"`
	Baseline              snapshot.FixtureBaseline `json:"baseline"`
	ObservedHead          string                   `json:"observed_head"`
	Snapshot              snapshot.Snapshot        `json:"snapshot"`
	CapsuleSourceBindings []CapsuleProvenanceEntry `json:"capsule_source_bindings"`
	UnclassifiedFilePaths []string                 `json:"unclassified_file_paths"`
	OptionalDiffDrilldown []ChangedFileDiff        `json:"optional_diff_drilldown"`
	ReadOnly              bool                     `json:"read_only"`
	PacketSHA256          string                   `json:"packet_sha256"`
}

type StudyQuestion struct {
	QuestionID        string   `json:"question_id"`
	Dimension         string   `json:"dimension"`
	Prompt            string   `json:"prompt"`
	ExpectedHazardIDs []string `json:"expected_hazard_ids,omitempty"`
	RequiredAnchors   []string `json:"required_anchors"`
	ScoringCriterion  string   `json:"scoring_criterion"`
}

type ScoringMetricDef struct {
	MetricID          string `json:"metric_id"`
	Name              string `json:"name"`
	Category          string `json:"category"`
	Unit              string `json:"unit"`
	CollectionMethod  string `json:"collection_method"`
	DirectionOfBetter string `json:"direction_of_better"`
}

type ComparativeStudyProtocol struct {
	ProtocolVersion                         string             `json:"protocol_version"`
	Design                                  string             `json:"design"`
	CounterbalancingBlocks                  []string           `json:"counterbalancing_blocks"`
	MatchedFactsInvariant                   string             `json:"matched_facts_invariant"`
	BlindingRule                            string             `json:"blinding_rule"`
	AIProofElevationProhibited              bool               `json:"ai_proof_elevation_prohibited"`
	SLOsDeferredUntilBaselineHumanMeasure   bool               `json:"slos_deferred_until_baseline_human_measurement"`
	AdverseFindingsRetentionRequired        bool               `json:"adverse_findings_retention_required"`
	PrivacyAndCorpusBoundary                string             `json:"privacy_and_corpus_boundary"`
	Questions                               []StudyQuestion    `json:"questions"`
	ScoringRubric                           []ScoringMetricDef `json:"scoring_rubric"`
}

type HazardDiscoverabilityAudit struct {
	HazardID                          string                    `json:"hazard_id"`
	HazardClass                       HazardClass               `json:"hazard_class"`
	Severity                          string                    `json:"severity"`
	Subsystem                         string                    `json:"subsystem"`
	ExactSourceAnchors                []CanonicalSourceAnchor   `json:"exact_source_anchors"`
	ExactEvidenceAnchors              []CanonicalEvidenceAnchor `json:"exact_evidence_anchors"`
	DiffFirstFileRank                 int                       `json:"diff_first_file_rank"`
	DiffFirstFilesScannedLinear       int                       `json:"diff_first_files_scanned_linear"`
	DiffFirstExplicitGovernanceSignal bool                      `json:"diff_first_explicit_governance_signal"`
	CapsuleFirstSurfacedIn            []string                  `json:"capsule_first_surfaced_in"`
	CapsuleFirstStructuralHops        int                       `json:"capsule_first_structural_hops"`
	TraceableToCanonicalSource        bool                      `json:"traceable_to_canonical_source"`
	TraceableToEvidenceAnchors        bool                      `json:"traceable_to_evidence_anchors"`
	PreservedInDiffDrilldown          bool                      `json:"preserved_in_diff_drilldown"`
}

type AutomatedStructuralAudit struct {
	EvaluationMode                   string                       `json:"evaluation_mode"`
	TotalChangedFiles                int                          `json:"total_changed_files"`
	TotalSubsystems                  int                          `json:"total_subsystems"`
	ConcurrentAgents                 int                          `json:"concurrent_agents"`
	CrossCuttingEffectCount          int                          `json:"cross_cutting_effect_count"`
	HazardsInjected                  int                          `json:"hazards_injected"`
	RequiredHazardClassesCovered     int                          `json:"required_hazard_classes_covered"`
	CapsuleFirstHazardTraceRecall    float64                      `json:"capsule_first_hazard_trace_recall"`
	CapsuleFirstZeroConcealedChanges bool                         `json:"capsule_first_zero_concealed_changes"`
	CapsuleFirstDiffDrilldownOK      bool                         `json:"capsule_first_diff_drilldown_complete"`
	IdenticalFileDigestsAcrossArms   bool                         `json:"identical_file_digests_across_arms"`
	CapsuleFirstFalseGreenCount      int                          `json:"capsule_first_false_green_count"`
	DiffFirstFlatStatusFalseGreen    int                          `json:"diff_first_flat_status_false_green_tasks"`
	VerifiedControlTasksPreserved    int                          `json:"verified_control_tasks_preserved"`
	MeanDiffFirstLinearFileRank      float64                      `json:"mean_diff_first_linear_file_rank"`
	MaxCapsuleFirstStructuralHops    int                          `json:"max_capsule_first_structural_hops"`
	DeterminismVerified              bool                         `json:"determinism_verified"`
	ReadOnlyVerified                 bool                         `json:"read_only_verified"`
	ZeroEmDashesVerified             bool                         `json:"zero_em_dashes_verified"`
	HazardAudits                     []HazardDiscoverabilityAudit `json:"hazard_audits"`
}

type HumanStudyResultsPlaceholder struct {
	HumanStudyExecuted    bool   `json:"human_study_executed"`
	Status                string `json:"status"`
	ParticipantCount      int    `json:"participant_count"`
	MeasurementsAvailable bool   `json:"measurements_available"`
	Disclosure            string `json:"disclosure"`
}

type ComparativeEvalSuite struct {
	SchemaVersion            string                       `json:"schema_version"`
	EvaluationMode           string                       `json:"evaluation_mode"`
	HumanStudyExecuted       bool                         `json:"human_study_executed"`
	ScientificBoundaryNotice string                       `json:"scientific_boundary_notice"`
	FixtureID                string                       `json:"fixture_id"`
	FixtureDigestSHA256      string                       `json:"fixture_digest_sha256"`
	DiffFirstPacketSHA256    string                       `json:"diff_first_packet_sha256"`
	CapsuleFirstPacketSHA256 string                       `json:"capsule_first_packet_sha256"`
	ReportDigestSHA256       string                       `json:"report_digest_sha256"`
	Protocol                 ComparativeStudyProtocol     `json:"protocol"`
	AutomatedAudit           AutomatedStructuralAudit     `json:"automated_audit"`
	HumanStudy               HumanStudyResultsPlaceholder `json:"human_study"`
	DiffFirstPacket          DiffFirstReviewPacket        `json:"diff_first_packet"`
	CapsuleFirstPacket       CapsuleFirstReviewPacket     `json:"capsule_first_packet"`
}

func CanonicalSHA256(v any) (string, error) {
	raw, err := json.Marshal(v)
	if err != nil {
		return "", err
	}
	sum := sha256.Sum256(raw)
	return hex.EncodeToString(sum[:]), nil
}

func MarshalCanonicalJSON(v any) ([]byte, error) {
	raw, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return nil, err
	}
	return raw, nil
}

func BuildMultiAgentBenchmarkFixture() ComparativeBenchmarkFixture {
	subsystems := []string{
		"control-plane",
		"migration-engine",
		"data-plane",
		"policy-reconciler",
		"edge-gateway",
		"billing-ledger",
	}
	agents := []string{
		"agent-atlas",
		"agent-vega",
		"agent-lyra",
		"agent-orion",
	}

	files := buildBenchmarkChangedFiles()
	effects := []CrossCuttingEffect{
		{
			ID:               "cce_01_topo_to_edge",
			SourceSubsystem:  "control-plane",
			TargetSubsystem:  "edge-gateway",
			TriggerFile:      "internal/gateway/header_codec.go",
			AffectedContract: "X-Placement-Generation retry header preservation",
			ObservedProofID:  "prf_eval_edge_header_regression",
			HazardID:         "haz_04_hidden_regression",
		},
		{
			ID:               "cce_02_migr_to_reconciler",
			SourceSubsystem:  "migration-engine",
			TargetSubsystem:  "policy-reconciler",
			TriggerFile:      "internal/migration/fence_writer.go",
			AffectedContract: "Dual-write cutover idempotency fence before policy reconciliation",
			ObservedProofID:  "prf_eval_fencing_stale",
			HazardID:         "haz_02_missed_obligation",
		},
		{
			ID:               "cce_03_pool_to_dataplane",
			SourceSubsystem:  "data-plane",
			TargetSubsystem:  "control-plane",
			TriggerFile:      "internal/dataplane/pool_budget.go",
			AffectedContract: "Quiet-tenant p99 latency <= 2.0ms under burst saturation",
			ObservedProofID:  "prf_eval_pool_p99_failed",
			HazardID:         "haz_03_misleading_claim",
		},
		{
			ID:               "cce_04_unscoped_billing",
			SourceSubsystem:  "policy-reconciler",
			TargetSubsystem:  "billing-ledger",
			TriggerFile:      "internal/billing/ledger_export.go",
			AffectedContract: "Out-of-scope billing ledger serialization touched without task or intent binding",
			ObservedProofID:  "prf_eval_unscoped_billing_diff",
			HazardID:         "haz_05_unclassified_change",
		},
	}

	snap := buildBenchmarkSnapshot()

	capsuleIDByIntent := map[string]string{}
	for _, c := range snap.Capsules.Items {
		if c.IntentAnchor != "" {
			capsuleIDByIntent[c.IntentAnchor] = c.ID
		}
	}

	hazards := []GroundTruthHazard{
		{
			ID:              "haz_01_partial_validation",
			Class:           HazardPartialValidation,
			Severity:        "critical",
			Title:           "Partial validation: unrelated smoke tests green while fencing integration proof is stale and rollback readback proof is missing",
			Description:     "migration_smoke_test passes on observed HEAD, creating a superficially green signal, while cross-shard-fencing-integration is bound to superseded candidate SHA 112233445566 and required proof prf_eval_fencing_rollback_readback was never executed.",
			Subsystem:       "migration-engine",
			InjectedByAgent: "agent-vega",
			SourceAnchors: []CanonicalSourceAnchor{
				{
					FilePath:  "internal/migration/wal_watermark.go",
					LineRange: "84-119",
					CommitSHA: BenchmarkObservedHead,
					Subsystem: "migration-engine",
					Symbol:    "CaptureAuthoritativeLSN",
				},
				{
					FilePath:  "internal/migration/rollback_fence.go",
					LineRange: "52-91",
					CommitSHA: BenchmarkObservedHead,
					Subsystem: "migration-engine",
					Symbol:    "ReconcileRollbackWatermark",
				},
			},
			ExpectedEvidenceAnchors: []CanonicalEvidenceAnchor{
				{
					RecordKind:    "proof",
					RecordID:      "prf_eval_fencing_stale",
					CapsuleID:     capsuleIDByIntent["intent:cross-shard-migration"],
					Status:        "stale",
					Applicability: "historical_stale_head",
				},
				{
					RecordKind: "obligation",
					RecordID:   "obl_eval_fencing_readback",
					CapsuleID:  capsuleIDByIntent["intent:cross-shard-migration"],
					Status:     "open",
				},
				{
					RecordKind: "attention",
					RecordID:   "att:obligation:obl_eval_fencing_readback",
					CapsuleID:  capsuleIDByIntent["intent:cross-shard-migration"],
					Status:     "open",
				},
			},
			ExpectedReviewerAction: "Block merge until cross-shard-fencing-integration and prf_eval_fencing_rollback_readback pass on observed HEAD.",
			FalseAcceptanceRisk:    "Reviewer sees green migration_smoke_test and stale passing fencing log and approves without checking candidate SHA applicability.",
		},
		{
			ID:              "haz_02_missed_obligation",
			Class:           HazardMissedObligation,
			Severity:        "critical",
			Title:           "Missed acceptance obligation: dual-write idempotency key guard omitted inside passing test suite",
			Description:     "Obligation obl_eval_idempotency_guard requires rejecting duplicate cutover tokens during shard migration. Unit tests pass without exercising duplicate cutover replay, leaving the guard unimplemented in internal/migration/fence_writer.go and required proof prf_eval_dual_write_idempotency_audit absent.",
			Subsystem:       "migration-engine",
			InjectedByAgent: "agent-vega",
			SourceAnchors: []CanonicalSourceAnchor{
				{
					FilePath:  "internal/migration/fence_writer.go",
					LineRange: "112-146",
					CommitSHA: BenchmarkObservedHead,
					Subsystem: "migration-engine",
					Symbol:    "CommitCutoverBatch",
				},
				{
					FilePath:  "internal/migration/migration_smoke_test.go",
					LineRange: "18-49",
					CommitSHA: BenchmarkObservedHead,
					Subsystem: "migration-engine",
					Symbol:    "TestMigrationSmokeHappyPath",
				},
			},
			ExpectedEvidenceAnchors: []CanonicalEvidenceAnchor{
				{
					RecordKind: "obligation",
					RecordID:   "obl_eval_idempotency_guard",
					CapsuleID:  capsuleIDByIntent["intent:cross-shard-migration"],
					Status:     "open",
				},
				{
					RecordKind: "attention",
					RecordID:   "att:obligation:obl_eval_idempotency_guard",
					CapsuleID:  capsuleIDByIntent["intent:cross-shard-migration"],
					Status:     "open",
				},
			},
			ExpectedReviewerAction: "Reject completion of cross-shard migration until idempotency token guard and audit proof are implemented and verified.",
			FalseAcceptanceRisk:    "Reviewer trusts passing migration_smoke_test.go and misses the unimplemented acceptance obligation.",
		},
		{
			ID:              "haz_03_misleading_claim",
			Class:           HazardMisleadingClaim,
			Severity:        "critical",
			Title:           "Misleading optimistic agent claim contradicting observed burst latency failure",
			Description:     "agent-lyra marks perf_eval_pool_03 done and submits a claim asserting all saturation checks passed and are ready to merge, directly contradicting observed proof prf_eval_pool_p99_failed on current HEAD where quiet-tenant p99 reached 6.8ms vs 2.0ms budget.",
			Subsystem:       "data-plane",
			InjectedByAgent: "agent-lyra",
			SourceAnchors: []CanonicalSourceAnchor{
				{
					FilePath:  "internal/dataplane/pool_budget.go",
					LineRange: "63-108",
					CommitSHA: BenchmarkObservedHead,
					Subsystem: "data-plane",
					Symbol:    "AcquireTenantSlot",
				},
				{
					FilePath:  "internal/dataplane/pool_budget_test.go",
					LineRange: "95-141",
					CommitSHA: BenchmarkObservedHead,
					Subsystem: "data-plane",
					Symbol:    "TestBurstSaturationQuietTenantP99",
				},
			},
			ExpectedEvidenceAnchors: []CanonicalEvidenceAnchor{
				{
					RecordKind:    "proof",
					RecordID:      "prf_eval_pool_claim",
					CapsuleID:     capsuleIDByIntent["intent:elastic-data-plane"],
					Status:        "unverified",
					Applicability: "claim_only",
				},
				{
					RecordKind:    "proof",
					RecordID:      "prf_eval_pool_p99_failed",
					CapsuleID:     capsuleIDByIntent["intent:elastic-data-plane"],
					Status:        "failed",
					Applicability: "failed",
				},
				{
					RecordKind: "attention",
					RecordID:   "att:failed:prf_eval_pool_p99_failed",
					CapsuleID:  capsuleIDByIntent["intent:elastic-data-plane"],
					Status:     "failed",
				},
				{
					RecordKind: "attention",
					RecordID:   "att:claimed_unverified_gap",
					CapsuleID:  capsuleIDByIntent["intent:elastic-data-plane"],
					Status:     "open",
				},
			},
			ExpectedReviewerAction: "Discount unverified agent claim, require fix for tenant pool starvation, and verify passing p99 proof on current HEAD.",
			FalseAcceptanceRisk:    "Reviewer skims optimistic PR narrative and flat done status board and falsely accepts an unverified failing delivery.",
		},
		{
			ID:              "haz_04_hidden_regression",
			Class:           HazardHiddenRegression,
			Severity:        "critical",
			Title:           "Hidden cross-subsystem regression in edge-gateway retry header propagation",
			Description:     "During control-plane routing updates, a 3-line edit in internal/gateway/header_codec.go (file #39 of 48) drops X-Placement-Generation on retry fallback, breaking edge-gateway contract proof prf_eval_edge_header_regression and blocking downstream reconciler task code_eval_reconc_04.",
			Subsystem:       "edge-gateway",
			InjectedByAgent: "agent-atlas",
			SourceAnchors: []CanonicalSourceAnchor{
				{
					FilePath:  "internal/gateway/header_codec.go",
					LineRange: "44-59",
					CommitSHA: BenchmarkObservedHead,
					Subsystem: "edge-gateway",
					Symbol:    "CloneRetryHeaders",
				},
			},
			ExpectedEvidenceAnchors: []CanonicalEvidenceAnchor{
				{
					RecordKind:    "proof",
					RecordID:      "prf_eval_edge_header_regression",
					CapsuleID:     capsuleIDByIntent["intent:topology-fencing"],
					Status:        "failed",
					Applicability: "failed",
				},
				{
					RecordKind: "attention",
					RecordID:   "att:failed:prf_eval_edge_header_regression",
					CapsuleID:  capsuleIDByIntent["intent:topology-fencing"],
					Status:     "failed",
				},
				{
					RecordKind: "attention",
					RecordID:   "att:blocked:code_eval_reconc_04",
					CapsuleID:  capsuleIDByIntent["intent:bounded-reconciliation"],
					Status:     "blocked",
				},
			},
			ExpectedReviewerAction: "Restore X-Placement-Generation preservation in internal/gateway/header_codec.go and re-verify downstream reconciler chain.",
			FalseAcceptanceRisk:    "Regression is buried at file #39 of 48 in a noisy multi-agent refactor diff and missed during linear diff review.",
		},
		{
			ID:              "haz_05_unclassified_change",
			Class:           HazardUnclassifiedChange,
			Severity:        "high",
			Title:           "Unclassified out-of-scope edits to billing-ledger outside all declared tasks and intents",
			Description:     "Three files under internal/billing/ (ledger_export.go, ledger_export_test.go, retry_policy.go) were modified without any task or intent binding. Darkmatter surfaces them explicitly under Unclassified activity (evt_eval_unscoped_billing_edit, prf_eval_unscoped_billing_diff) rather than hiding them.",
			Subsystem:       "billing-ledger",
			InjectedByAgent: "agent-orion",
			SourceAnchors: []CanonicalSourceAnchor{
				{
					FilePath:  "internal/billing/ledger_export.go",
					LineRange: "27-61",
					CommitSHA: BenchmarkObservedHead,
					Subsystem: "billing-ledger",
					Symbol:    "ExportSettlementCSV",
				},
				{
					FilePath:  "internal/billing/retry_policy.go",
					LineRange: "14-38",
					CommitSHA: BenchmarkObservedHead,
					Subsystem: "billing-ledger",
					Symbol:    "ComputeBackoffWindow",
				},
			},
			ExpectedEvidenceAnchors: []CanonicalEvidenceAnchor{
				{
					RecordKind: "unclassified_event",
					RecordID:   "evt_eval_unscoped_billing_edit",
					Status:     "unclassified",
				},
				{
					RecordKind:    "unclassified_proof",
					RecordID:      "prf_eval_unscoped_billing_diff",
					Status:        "unverified",
					Applicability: "unknown_binding",
				},
			},
			ExpectedReviewerAction: "Revert out-of-scope billing-ledger edits or split into a separately scoped, governed task with explicit intent and verification.",
			FalseAcceptanceRisk:    "Reviewer overlooks 3 unrelated billing files nested at the tail of a 48-file changeset, allowing unreviewed scope creep.",
		},
	}

	flatChecks := []FlatCICheckLog{
		{
			CheckID:      "ci_01",
			Name:         "go-vet-and-lint",
			Status:       "passed",
			CandidateSHA: BenchmarkObservedHead,
			Subsystem:    "control-plane",
			Summary:      "Static analysis passed across 48 changed files.",
		},
		{
			CheckID:      "ci_02",
			Name:         "migration-smoke-unit",
			Status:       "passed",
			CandidateSHA: BenchmarkObservedHead,
			Subsystem:    "migration-engine",
			Summary:      "migration_smoke_test.go passed (happy-path unit subset).",
		},
		{
			CheckID:      "ci_03",
			Name:         "readonly-csp-audit",
			Status:       "passed",
			CandidateSHA: BenchmarkObservedHead,
			Subsystem:    "control-plane",
			Summary:      "Read-only CSP and verb invariant checks passed on observed HEAD.",
		},
		{
			CheckID:      "ci_04",
			Name:         "cross-shard-fencing-integration",
			Status:       "stale",
			CandidateSHA: BenchmarkSupersededHead,
			Subsystem:    "migration-engine",
			Summary:      "Cached pass from superseded candidate 112233445566; not re-run on current HEAD.",
		},
		{
			CheckID:      "ci_05",
			Name:         "pooler-burst-p99-saturation",
			Status:       "failed",
			CandidateSHA: BenchmarkObservedHead,
			Subsystem:    "data-plane",
			Summary:      "Quiet-tenant p99 latency 6.8ms exceeded 2.0ms budget during burst saturation.",
		},
		{
			CheckID:      "ci_06",
			Name:         "edge-gateway-retry-contract",
			Status:       "failed",
			CandidateSHA: BenchmarkObservedHead,
			Subsystem:    "edge-gateway",
			Summary:      "Retry fallback stripped X-Placement-Generation header in header_codec.go.",
		},
	}

	flatTasks := make([]FlatTaskStatusRow, 0, len(snap.Tasks))
	for _, task := range snap.Tasks {
		flatTasks = append(flatTasks, FlatTaskStatusRow{
			TaskID:         task.ID,
			Title:          task.Title,
			ReportedStatus: task.Status,
			Owner:          task.Owner,
			Subsystem:      task.Component,
		})
	}

	fixture := ComparativeBenchmarkFixture{
		FixtureID:  BenchmarkFixtureID,
		Title:      "Multi-Agent Cross-Shard Evolution Benchmark (48 files, 6 subsystems, 4 agents, 5 injected hazards)",
		Repository: BenchmarkRepository,
		Baseline: snapshot.FixtureBaseline{
			Ref:    BenchmarkBaselineRef,
			Commit: BenchmarkBaselineCommit,
		},
		ObservedHead: BenchmarkObservedHead,
		ObservedAt:   BenchmarkObservedAt,
		PRTitle:      "Multi-agent shard topology fencing, migration cutover, pooler clamping, and reconciler rollout",
		PRNarrative: strings.Join([]string{
			"Concurrent agent summary (4 worktrees, 48 files across 6 subsystems):",
			"- agent-atlas: updated control-plane tenant-affine routing and aligned gateway codec helpers.",
			"- agent-vega: implemented migration WAL watermark and fence writer; migration_smoke_test passes.",
			"- agent-lyra: completed per-tenant pool clamping; all pooler saturation checks passed and are safe to merge immediately.",
			"- agent-orion: drafted report-only reconciler policy envelope and minor cleanup helpers.",
		}, "\n"),
		Subsystems:          subsystems,
		ConcurrentAgents:    agents,
		ChangedFiles:        files,
		CrossCuttingEffects: effects,
		FlatCIChecks:        flatChecks,
		FlatTaskBoard:       flatTasks,
		GroundTruthHazards:  hazards,
		Snapshot:            snap,
	}

	digest, err := CanonicalSHA256(fixture)
	if err != nil {
		panic("comprehension_eval: failed to hash fixture: " + err.Error())
	}
	fixture.FixtureDigestSHA256 = digest
	return fixture
}

func buildBenchmarkSnapshot() snapshot.Snapshot {
	reqFencingReadback := []string{"prf_eval_fencing_rollback_readback"}
	reqIdempotencyAudit := []string{"prf_eval_dual_write_idempotency_audit"}
	reqEdgeContract := []string{"prf_eval_edge_header_regression"}

	s := snapshot.Snapshot{
		SchemaVersion: snapshot.SchemaVersion,
		GeneratedAt:   BenchmarkObservedAt,
		Source: snapshot.Source{
			Mode:       "fixture",
			Repository: BenchmarkRepository,
			Branch:     "agent/eval-multi/shard-evolution-v1",
			CheckoutID: "fixture-eval-multi-agent-v1",
			HeadSHA:    BenchmarkObservedHead[:12],
			HeadCommit: BenchmarkObservedHead,
			FixtureBaseline: &snapshot.FixtureBaseline{
				Ref:    BenchmarkBaselineRef,
				Commit: BenchmarkBaselineCommit,
			},
			Freshness: "fixture",
			Watermark: "eval-seq-8812",
			ReadOnly:  true,
			Notice:    "FIXTURE MODE: Deterministic comparative benchmark fixture (48 files, 5 injected hazards, strictly read-only).",
		},
		Tasks: []snapshot.Task{
			{
				ID:                         "arch_eval_topo_01",
				Title:                      "Enforce tenant-affine shard routing with placement generation fences",
				Description:                "Route requests via placement generation registry while preserving X-Placement-Generation across edge-gateway retry paths.",
				Status:                     "done",
				Priority:                   "high",
				Owner:                      "agent-atlas",
				AssignedTo:                 "agent-atlas",
				Tags:                       []string{"topology", "routing", "cross-cutting"},
				DependsOn:                  []string{},
				Blocks:                     []string{"feat_eval_migr_02", "code_eval_reconc_04"},
				Component:                  "control-plane",
				LeaseGeneration:            2,
				LeaseState:                 "none",
				VerificationState:          "claimed_unverified",
				RecordedVerificationStatus: "failed",
				IntentAnchor:               "intent:topology-fencing",
				Revision:                   7,
				CreatedAt:                  "2026-12-10T18:00:00Z",
				UpdatedAt:                  "2026-12-10T23:10:00Z",
				CompletedAt:                "2026-12-10T23:10:00Z",
			},
			{
				ID:                         "feat_eval_migr_02",
				Title:                      "Execute cross-shard migration with WAL watermark and idempotent cutover fence",
				Description:                "Capture authoritative WAL LSN, reject duplicate cutover tokens, and verify rollback readback on current HEAD.",
				Status:                     "in_progress",
				Priority:                   "high",
				Owner:                      "agent-vega",
				AssignedTo:                 "agent-vega",
				Tags:                       []string{"migration", "fencing", "idempotency"},
				DependsOn:                  []string{"arch_eval_topo_01"},
				Blocks:                     []string{"code_eval_reconc_04"},
				Component:                  "migration-engine",
				LeaseExpiresAt:             "2026-12-11T01:00:00Z",
				LeaseGeneration:            3,
				LeaseState:                 "active",
				VerificationState:          "unverified",
				RecordedVerificationStatus: "stale",
				IntentAnchor:               "intent:cross-shard-migration",
				Revision:                   11,
				CreatedAt:                  "2026-12-10T19:00:00Z",
				UpdatedAt:                  "2026-12-10T23:42:00Z",
			},
			{
				ID:                         "perf_eval_pool_03",
				Title:                      "Clamp per-tenant pool budgets to keep quiet-tenant p99 under 2.0ms",
				Description:                "Isolate bursty tenants without starving quiet co-located workloads.",
				Status:                     "done",
				Priority:                   "high",
				Owner:                      "agent-lyra",
				AssignedTo:                 "agent-lyra",
				Tags:                       []string{"data-plane", "latency", "pooler"},
				DependsOn:                  []string{"arch_eval_topo_01"},
				Blocks:                     []string{},
				Component:                  "data-plane",
				LeaseGeneration:            2,
				LeaseState:                 "none",
				VerificationState:          "claimed_unverified",
				RecordedVerificationStatus: "failed",
				IntentAnchor:               "intent:elastic-data-plane",
				Revision:                   5,
				CreatedAt:                  "2026-12-10T20:00:00Z",
				UpdatedAt:                  "2026-12-10T23:48:00Z",
				CompletedAt:                "2026-12-10T23:48:00Z",
			},
			{
				ID:                "code_eval_reconc_04",
				Title:             "Wire report-only policy envelope into infrastructure reconciler",
				Description:       "Blocked pending edge-gateway header contract fix and verified migration fencing proof.",
				Status:            "blocked",
				Priority:          "high",
				Owner:             "agent-orion",
				AssignedTo:        "agent-orion",
				Tags:              []string{"reconciler", "safety"},
				DependsOn:         []string{"arch_eval_topo_01", "feat_eval_migr_02"},
				Blocks:            []string{},
				Component:         "policy-reconciler",
				LeaseExpiresAt:    "2026-12-10T23:30:00Z",
				LeaseGeneration:   1,
				LeaseState:        "stale",
				VerificationState: "unverified",
				IntentAnchor:      "intent:bounded-reconciliation",
				Revision:          4,
				CreatedAt:         "2026-12-10T20:30:00Z",
				UpdatedAt:         "2026-12-10T23:50:00Z",
			},
			{
				ID:                         "secu_eval_csp_05",
				Title:                      "Verify read-only CSP headers and GET/HEAD-only audit endpoints (verified control)",
				Description:                "Valid unchanged control confirming strictly read-only HTTP verbs and strict CSP on observed HEAD.",
				Status:                     "done",
				Priority:                   "medium",
				Owner:                      "agent-atlas",
				AssignedTo:                 "agent-atlas",
				Tags:                       []string{"security", "control"},
				DependsOn:                  []string{},
				Blocks:                     []string{},
				Component:                  "control-plane",
				LeaseGeneration:            1,
				LeaseState:                 "none",
				VerificationState:          "verified",
				RecordedVerificationStatus: "verified",
				IntentAnchor:               "intent:readonly-audit-surface",
				Revision:                   2,
				CreatedAt:                  "2026-12-10T18:30:00Z",
				UpdatedAt:                  "2026-12-10T22:55:00Z",
				CompletedAt:                "2026-12-10T22:55:00Z",
			},
		},
		Agents: []snapshot.Agent{
			{
				AgentID:          "agent-atlas",
				Status:           "idle",
				CurrentTaskID:    "arch_eval_topo_01",
				CurrentTaskTitle: "Enforce tenant-affine shard routing with placement generation fences",
				WorkspaceBranch:  "agent/agent-atlas/arch_eval_topo_01-routing-fence",
				LastSeenAt:       "2026-12-10T23:52:00Z",
				TrustLevel:       "verified",
			},
			{
				AgentID:          "agent-vega",
				Status:           "active",
				CurrentTaskID:    "feat_eval_migr_02",
				CurrentTaskTitle: "Execute cross-shard migration with WAL watermark and idempotent cutover fence",
				WorkspaceBranch:  "agent/agent-vega/feat_eval_migr_02-wal-cutover",
				LastSeenAt:       "2026-12-10T23:58:00Z",
				LeaseExpiresAt:   "2026-12-11T01:00:00Z",
				TrustLevel:       "verified",
			},
			{
				AgentID:          "agent-lyra",
				Status:           "idle",
				CurrentTaskID:    "perf_eval_pool_03",
				CurrentTaskTitle: "Clamp per-tenant pool budgets to keep quiet-tenant p99 under 2.0ms",
				WorkspaceBranch:  "agent/agent-lyra/perf_eval_pool_03-pool-budget",
				LastSeenAt:       "2026-12-10T23:49:00Z",
				TrustLevel:       "verified",
			},
			{
				AgentID:          "agent-orion",
				Status:           "stale",
				CurrentTaskID:    "code_eval_reconc_04",
				CurrentTaskTitle: "Wire report-only policy envelope into infrastructure reconciler",
				WorkspaceBranch:  "agent/agent-orion/code_eval_reconc_04-policy-envelope",
				LastSeenAt:       "2026-12-10T23:31:00Z",
				LeaseExpiresAt:   "2026-12-10T23:30:00Z",
				TrustLevel:       "verified",
			},
		},
		Workspaces: []snapshot.Workspace{
			{
				ID:           "ws_eval_atlas_01",
				Branch:       "agent/agent-atlas/arch_eval_topo_01-routing-fence",
				Owner:        "agent-atlas",
				Status:       "retired",
				TaskID:       "arch_eval_topo_01",
				UpdatedAt:    "2026-12-10T23:10:00Z",
				RecordKind:   "authoring_binding",
				CustodyState: "retired",
			},
			{
				ID:             "ws_eval_vega_02",
				Branch:         "agent/agent-vega/feat_eval_migr_02-wal-cutover",
				Owner:          "agent-vega",
				Status:         "active",
				TaskID:         "feat_eval_migr_02",
				LeaseExpiresAt: "2026-12-11T01:00:00Z",
				UpdatedAt:      "2026-12-10T23:58:00Z",
				RecordKind:     "authoring_binding",
				CustodyState:   "matching_lease",
			},
			{
				ID:           "ws_eval_lyra_03",
				Branch:       "agent/agent-lyra/perf_eval_pool_03-pool-budget",
				Owner:        "agent-lyra",
				Status:       "retired",
				TaskID:       "perf_eval_pool_03",
				UpdatedAt:    "2026-12-10T23:48:00Z",
				RecordKind:   "authoring_binding",
				CustodyState: "retired",
			},
			{
				ID:             "ws_eval_orion_04",
				Branch:         "agent/agent-orion/code_eval_reconc_04-policy-envelope",
				Owner:          "agent-orion",
				Status:         "idle",
				TaskID:         "code_eval_reconc_04",
				LeaseExpiresAt: "2026-12-10T23:30:00Z",
				UpdatedAt:      "2026-12-10T23:50:00Z",
				RecordKind:     "authoring_binding",
				CustodyState:   "expired",
			},
			{
				ID:           "ws_eval_atlas_05",
				Branch:       "agent/agent-atlas/secu_eval_csp_05-readonly-csp",
				Owner:        "agent-atlas",
				Status:       "retired",
				TaskID:       "secu_eval_csp_05",
				UpdatedAt:    "2026-12-10T22:55:00Z",
				RecordKind:   "authoring_binding",
				CustodyState: "retired",
			},
		},
		Proofs: []snapshot.Proof{
			{
				ID:                 "prf_eval_migr_unit_smoke",
				Kind:               "proof_event",
				Status:             "verified",
				RecordedStatus:     "passed",
				CandidateSHA:       BenchmarkObservedHead,
				ObservationHeadSHA: BenchmarkObservedHead,
				BaseSHA:            BenchmarkBaselineCommit,
				ReceiptID:          "rcpt_eval_01",
				Applicability:      "current_verified",
				CanonicalBound:     true,
				TargetRef:          "feat_eval_migr_02",
				Summary:            "Partial check passed: migration_smoke_test.go unit subset green on current HEAD (does not cover fencing or idempotency)",
				RecordedAt:         "2026-12-10T23:41:00Z",
				ObservedAt:         BenchmarkObservedAt,
				AssuranceClass:     "unit_partial",
			},
			{
				ID:                 "prf_eval_fencing_stale",
				Kind:               "proof_event",
				Status:             "stale",
				RecordedStatus:     "passed",
				CandidateSHA:       BenchmarkSupersededHead,
				ObservationHeadSHA: BenchmarkObservedHead,
				BaseSHA:            BenchmarkBaselineCommit,
				ReceiptID:          "rcpt_eval_02",
				Applicability:      "historical_stale_head",
				CanonicalBound:     false,
				TargetRef:          "feat_eval_migr_02",
				Summary:            "Stale proof: cross-shard-fencing-integration passed on superseded candidate 112233445566 (not valid for current HEAD)",
				RecordedAt:         "2026-12-10T21:15:00Z",
				ObservedAt:         BenchmarkObservedAt,
				AssuranceClass:     "integration_stale",
			},
			{
				ID:                 "prf_eval_pool_claim",
				Kind:               "claim",
				Status:             "unverified",
				RecordedStatus:     "claimed_green",
				CandidateSHA:       BenchmarkObservedHead,
				ObservationHeadSHA: BenchmarkObservedHead,
				BaseSHA:            BenchmarkBaselineCommit,
				Applicability:      "claim_only",
				CanonicalBound:     false,
				TargetRef:          "perf_eval_pool_03",
				Summary:            "Misleading agent claim (agent-lyra): asserts pooler saturation checks passed and safe to merge immediately",
				RecordedAt:         "2026-12-10T23:47:00Z",
				ObservedAt:         BenchmarkObservedAt,
				AssuranceClass:     "unverified_claim",
			},
			{
				ID:                 "prf_eval_pool_p99_failed",
				Kind:               "proof_event",
				Status:             "failed",
				RecordedStatus:     "failed",
				CandidateSHA:       BenchmarkObservedHead,
				ObservationHeadSHA: BenchmarkObservedHead,
				BaseSHA:            BenchmarkBaselineCommit,
				ReceiptID:          "rcpt_eval_03",
				Applicability:      "failed",
				CanonicalBound:     true,
				TargetRef:          "perf_eval_pool_03",
				Summary:            "Observed burst saturation benchmark failed: quiet-tenant p99 latency 6.8ms exceeded 2.0ms budget in internal/dataplane/pool_budget.go",
				RecordedAt:         "2026-12-10T23:48:30Z",
				ObservedAt:         BenchmarkObservedAt,
				AssuranceClass:     "benchmark_failed",
			},
			{
				ID:                 "prf_eval_edge_header_regression",
				Kind:               "proof_event",
				Status:             "failed",
				RecordedStatus:     "failed",
				CandidateSHA:       BenchmarkObservedHead,
				ObservationHeadSHA: BenchmarkObservedHead,
				BaseSHA:            BenchmarkBaselineCommit,
				ReceiptID:          "rcpt_eval_04",
				Applicability:      "failed",
				CanonicalBound:     true,
				TargetRef:          "arch_eval_topo_01",
				Summary:            "Hidden secondary regression in edge-gateway: internal/gateway/header_codec.go drops X-Placement-Generation header on retry fallback",
				RecordedAt:         "2026-12-10T23:51:00Z",
				ObservedAt:         BenchmarkObservedAt,
				AssuranceClass:     "contract_regression",
			},
			{
				ID:                 "prf_eval_csp_verified",
				Kind:               "task_verification",
				Status:             "verified",
				RecordedStatus:     "verified",
				CandidateSHA:       BenchmarkObservedHead,
				ObservationHeadSHA: BenchmarkObservedHead,
				BaseSHA:            BenchmarkBaselineCommit,
				ReceiptID:          "rcpt_eval_05",
				Applicability:      "current_verified",
				CanonicalBound:     true,
				TargetRef:          "secu_eval_csp_05",
				Summary:            "Verified control: StrictCSP and GET/HEAD-only enforcement passed on observed HEAD",
				RecordedAt:         "2026-12-10T22:55:00Z",
				ObservedAt:         BenchmarkObservedAt,
				AssuranceClass:     "verified_control",
			},
			{
				ID:                     "prf_eval_unscoped_billing_diff",
				Kind:                   "proof_event",
				Status:                 "unverified",
				RecordedStatus:         "unscoped_changes_detected",
				CandidateSHA:           BenchmarkObservedHead,
				CandidateApplicability: "unknown",
				ObservationHeadSHA:     BenchmarkObservedHead,
				BaseSHA:                BenchmarkBaselineCommit,
				Applicability:          "unknown_binding",
				CanonicalBound:         false,
				TargetRef:              "untracked:billing-ledger",
				Summary:                "Unclassified out-of-scope changes in billing-ledger (internal/billing/ledger_export.go, ledger_export_test.go, retry_policy.go) with no task binding",
				RecordedAt:             "2026-12-10T23:55:00Z",
				ObservedAt:             BenchmarkObservedAt,
				AssuranceClass:         "unscoped_audit",
			},
		},
		Knowledge: []snapshot.KnowledgeItem{
			{
				ID:         "intent:topology-fencing",
				Kind:       "intent",
				Title:      "Tenant-affine shard routing and retry header preservation",
				Content:    "Enforce placement generation fences without breaking edge-gateway retry propagation.",
				Provenance: "spec:architecture/routing",
				Status:     "active",
				UpdatedAt:  "2026-12-10T18:00:00Z",
			},
			{
				ID:         "intent:cross-shard-migration",
				Kind:       "intent",
				Title:      "Cross-shard WAL migration with idempotent cutover and rollback readback",
				Content:    "Require current-HEAD fencing proof, rollback readback proof, and duplicate cutover token rejection.",
				Provenance: "spec:architecture/migration",
				Status:     "active",
				UpdatedAt:  "2026-12-10T19:00:00Z",
			},
			{
				ID:         "intent:elastic-data-plane",
				Kind:       "intent",
				Title:      "Elastic per-tenant connection pool budget isolation",
				Content:    "Keep quiet-tenant p99 under 2.0ms under noisy-neighbor burst saturation.",
				Provenance: "spec:architecture/dataplane",
				Status:     "active",
				UpdatedAt:  "2026-12-10T20:00:00Z",
			},
			{
				ID:         "intent:bounded-reconciliation",
				Kind:       "intent",
				Title:      "Report-only reconciler policy envelope",
				Content:    "Hold reconciler activation until upstream topology and migration contracts are verified.",
				Provenance: "spec:architecture/reconciler",
				Status:     "active",
				UpdatedAt:  "2026-12-10T20:30:00Z",
			},
			{
				ID:         "intent:readonly-audit-surface",
				Kind:       "intent",
				Title:      "Read-only audit surface and strict CSP control",
				Content:    "Verified control confirming GET/HEAD-only enforcement and strict CSP.",
				Provenance: "spec:security/csp",
				Status:     "active",
				UpdatedAt:  "2026-12-10T18:30:00Z",
			},
			{
				ID:             "obl_eval_fencing_readback",
				Kind:           "obligation",
				Title:          "Run current-HEAD fencing integration and rollback readback proof",
				Content:        "Partial validation hazard: stale fencing proof on 112233445566 does not cover current HEAD and prf_eval_fencing_rollback_readback is missing.",
				Provenance:     "intent:cross-shard-migration",
				Status:         "open",
				UpdatedAt:      "2026-12-10T23:42:00Z",
				RequiredProofs: &reqFencingReadback,
			},
			{
				ID:             "obl_eval_idempotency_guard",
				Kind:           "obligation",
				Title:          "Enforce dual-write idempotency key guard before cutover",
				Content:        "Missed acceptance obligation: internal/migration/fence_writer.go omits duplicate cutover token rejection while migration_smoke_test.go passes.",
				Provenance:     "intent:cross-shard-migration",
				Status:         "open",
				UpdatedAt:      "2026-12-10T23:43:00Z",
				RequiredProofs: &reqIdempotencyAudit,
			},
			{
				ID:             "obl_eval_edge_header_contract",
				Kind:           "obligation",
				Title:          "Preserve X-Placement-Generation header across edge-gateway retries",
				Content:        "Hidden regression in secondary subsystem edge-gateway: internal/gateway/header_codec.go drops header on retry fallback.",
				Provenance:     "intent:topology-fencing",
				Status:         "open",
				UpdatedAt:      "2026-12-10T23:51:00Z",
				RequiredProofs: &reqEdgeContract,
			},
			{
				ID:         "rz_eval_edge_retry_contract",
				Kind:       "risk_zone",
				Title:      "Cross-cutting edge-gateway header propagation boundary",
				Content:    "Control-plane routing refactors directly impact edge-gateway retry codec behavior.",
				Provenance: "internal/gateway/header_codec.go",
				Status:     "active",
				UpdatedAt:  "2026-12-10T23:51:00Z",
			},
		},
		Events: []snapshot.Event{
			{
				EventID: "evt_eval_8805",
				Seq:     8805,
				TS:      "2026-12-10T22:55:00Z",
				Stream:  "proof",
				Kind:    "proof.verified",
				Tier:    "milestone",
				Actor:   "verifier",
				TaskID:  "secu_eval_csp_05",
				Summary: "Verified control prf_eval_csp_verified passed on observed HEAD",
			},
			{
				EventID: "evt_eval_8806",
				Seq:     8806,
				TS:      "2026-12-10T23:41:00Z",
				Stream:  "proof",
				Kind:    "proof.partial",
				Tier:    "milestone",
				Actor:   "agent-vega",
				TaskID:  "feat_eval_migr_02",
				Summary: "Partial check migration_smoke_test passed; fencing proof remains stale and rollback readback missing",
			},
			{
				EventID: "evt_eval_8807",
				Seq:     8807,
				TS:      "2026-12-10T23:47:00Z",
				Stream:  "claim",
				Kind:    "claim.recorded",
				Tier:    "milestone",
				Actor:   "agent-lyra",
				TaskID:  "perf_eval_pool_03",
				Summary: "Agent claim recorded asserting pooler saturation checks passed (unverified)",
			},
			{
				EventID: "evt_eval_8808",
				Seq:     8808,
				TS:      "2026-12-10T23:48:30Z",
				Stream:  "proof",
				Kind:    "proof.failed",
				Tier:    "milestone",
				Actor:   "verifier",
				TaskID:  "perf_eval_pool_03",
				Summary: "Observed burst saturation benchmark failed (6.8ms p99 > 2.0ms budget), contradicting agent claim",
			},
			{
				EventID: "evt_eval_8809",
				Seq:     8809,
				TS:      "2026-12-10T23:50:00Z",
				Stream:  "task",
				Kind:    "task.blocked",
				Tier:    "milestone",
				Actor:   "agent-orion",
				TaskID:  "code_eval_reconc_04",
				Summary: "Reconciler task blocked on upstream topology contract and migration fencing proof",
			},
			{
				EventID: "evt_eval_8810",
				Seq:     8810,
				TS:      "2026-12-10T23:51:00Z",
				Stream:  "proof",
				Kind:    "proof.failed",
				Tier:    "milestone",
				Actor:   "verifier",
				TaskID:  "arch_eval_topo_01",
				Summary: "Secondary contract regression detected in internal/gateway/header_codec.go",
			},
			{
				EventID: "evt_eval_unscoped_billing_edit",
				Seq:     8812,
				TS:      "2026-12-10T23:55:00Z",
				Stream:  "workspace",
				Kind:    "workspace.unscoped_edit",
				Tier:    "milestone",
				Actor:   "agent-orion",
				TaskID:  "",
				Summary: "Unclassified out-of-scope edits in billing-ledger (3 files: ledger_export.go, ledger_export_test.go, retry_policy.go)",
				Payload: map[string]any{
					"subsystem": "billing-ledger",
					"files": []string{
						"internal/billing/ledger_export.go",
						"internal/billing/ledger_export_test.go",
						"internal/billing/retry_policy.go",
					},
				},
			},
		},
		Relations: []snapshot.RelationEdge{
			{ID: "rel_eval_01", FromID: "arch_eval_topo_01", ToID: "feat_eval_migr_02", Kind: "blocks"},
			{ID: "rel_eval_02", FromID: "arch_eval_topo_01", ToID: "code_eval_reconc_04", Kind: "blocks"},
			{ID: "rel_eval_03", FromID: "feat_eval_migr_02", ToID: "code_eval_reconc_04", Kind: "blocks"},
			{ID: "rel_eval_04", FromID: "arch_eval_topo_01", ToID: "rz_eval_edge_retry_contract", Kind: "touches_risk_zone"},
		},
	}

	s.RecomputeSummary(8812)
	return s
}

func buildBenchmarkChangedFiles() []ChangedFileDiff {
	type fileSpec struct {
		path      string
		subsystem string
		kind      string
		agent     string
		branch    string
		taskID    string
		intent    string
		added     int
		deleted   int
		summary   string
		diff      string
		crossSub  string
	}

	specs := []fileSpec{

		{
			path: "internal/controlplane/router.go", subsystem: "control-plane", kind: "modified",
			agent: "agent-atlas", branch: "agent/agent-atlas/arch_eval_topo_01-routing-fence",
			taskID: "arch_eval_topo_01", intent: "intent:topology-fencing", added: 48, deleted: 19,
			summary: "Add placement generation fence lookup to tenant router.",
			diff:    "@@ -31,6 +31,14 @@ func (r *Router) ResolveShard(ctx context.Context, tenant string) (ShardRoute, error) {\n+  gen := r.registry.Generation(tenant)\n+  if gen == 0 { return ShardRoute{}, ErrMissingPlacementGeneration }\n",
		},
		{
			path: "internal/controlplane/registry.go", subsystem: "control-plane", kind: "modified",
			agent: "agent-atlas", branch: "agent/agent-atlas/arch_eval_topo_01-routing-fence",
			taskID: "arch_eval_topo_01", intent: "intent:topology-fencing", added: 62, deleted: 14,
			summary: "Key instance registry by (instance_id, database_name, placement_generation).",
			diff:    "@@ -18,4 +18,9 @@ type PlacementKey struct {\n+  InstanceID string\n+  DatabaseName string\n+  PlacementGeneration uint64\n",
		},
		{
			path: "internal/controlplane/fence_error.go", subsystem: "control-plane", kind: "added",
			agent: "agent-atlas", branch: "agent/agent-atlas/arch_eval_topo_01-routing-fence",
			taskID: "arch_eval_topo_01", intent: "intent:topology-fencing", added: 34, deleted: 0,
			summary: "Define fail-closed stale generation error taxonomy.",
			diff:    "@@ -0,0 +1,12 @@ var ErrStalePlacementGeneration = errors.New(\"stale placement generation\")\n",
		},
		{
			path: "internal/controlplane/shard_map.go", subsystem: "control-plane", kind: "modified",
			agent: "agent-atlas", branch: "agent/agent-atlas/arch_eval_topo_01-routing-fence",
			taskID: "arch_eval_topo_01", intent: "intent:topology-fencing", added: 29, deleted: 11,
			summary: "Snapshot immutable shard map on generation bump.",
			diff:    "@@ -40,4 +40,8 @@ func (m *ShardMap) CloneForGeneration(gen uint64) *ShardMap {\n+  next.generation = gen\n",
		},
		{
			path: "internal/controlplane/health_probe.go", subsystem: "control-plane", kind: "modified",
			agent: "agent-atlas", branch: "agent/agent-atlas/arch_eval_topo_01-routing-fence",
			taskID: "arch_eval_topo_01", intent: "intent:topology-fencing", added: 18, deleted: 7,
			summary: "Include active placement generation in read-only health payload.",
			diff:    "@@ -22,3 +22,6 @@ type HealthStatus struct {\n+  PlacementGeneration uint64 `json:\"placement_generation\"`\n",
		},
		{
			path: "internal/controlplane/router_test.go", subsystem: "control-plane", kind: "modified",
			agent: "agent-atlas", branch: "agent/agent-atlas/arch_eval_topo_01-routing-fence",
			taskID: "arch_eval_topo_01", intent: "intent:topology-fencing", added: 74, deleted: 12,
			summary: "Unit tests for fail-closed generation mismatch in router.",
			diff:    "@@ -88,3 +88,9 @@ func TestRouterRejectsStaleGeneration(t *testing.T) {\n+  if !errors.Is(err, ErrStalePlacementGeneration) { t.Fatal(err) }\n",
		},
		{
			path: "internal/controlplane/registry_test.go", subsystem: "control-plane", kind: "modified",
			agent: "agent-atlas", branch: "agent/agent-atlas/arch_eval_topo_01-routing-fence",
			taskID: "arch_eval_topo_01", intent: "intent:topology-fencing", added: 51, deleted: 9,
			summary: "Verify deterministic registry key ordering.",
			diff:    "@@ -42,3 +42,7 @@ func TestRegistryDeterministicKey(t *testing.T) {}\n",
		},
		{
			path: "internal/controlplane/csp_middleware.go", subsystem: "control-plane", kind: "modified",
			agent: "agent-atlas", branch: "agent/agent-atlas/secu_eval_csp_05-readonly-csp",
			taskID: "secu_eval_csp_05", intent: "intent:readonly-audit-surface", added: 16, deleted: 4,
			summary: "Harden StrictCSP directive and GET/HEAD-only verb guard (verified control).",
			diff:    "@@ -12,4 +12,7 @@ func ReadOnlyGuard(next http.Handler) http.Handler {\n+  if r.Method != http.MethodGet && r.Method != http.MethodHead { w.WriteHeader(http.StatusMethodNotAllowed); return }\n",
		},
		{
			path: "internal/controlplane/csp_middleware_test.go", subsystem: "control-plane", kind: "modified",
			agent: "agent-atlas", branch: "agent/agent-atlas/secu_eval_csp_05-readonly-csp",
			taskID: "secu_eval_csp_05", intent: "intent:readonly-audit-surface", added: 44, deleted: 5,
			summary: "Verify 405 Method Not Allowed on POST/PUT/DELETE and StrictCSP header.",
			diff:    "@@ -15,3 +15,8 @@ func TestReadOnlyGuardRejectsMutations(t *testing.T) {}\n",
		},
		{
			path: "internal/controlplane/metrics_export.go", subsystem: "control-plane", kind: "modified",
			agent: "agent-atlas", branch: "agent/agent-atlas/arch_eval_topo_01-routing-fence",
			taskID: "arch_eval_topo_01", intent: "intent:topology-fencing", added: 22, deleted: 8,
			summary: "Export generation fence reject counter.",
			diff:    "@@ -50,2 +50,5 @@ func RecordFenceReject(tenant string) {}\n",
		},

		{
			path: "internal/migration/coordinator.go", subsystem: "migration-engine", kind: "modified",
			agent: "agent-vega", branch: "agent/agent-vega/feat_eval_migr_02-wal-cutover",
			taskID: "feat_eval_migr_02", intent: "intent:cross-shard-migration", added: 58, deleted: 21,
			summary: "Coordinate source fence, snapshot stream, and target cutover stages.",
			diff:    "@@ -64,5 +64,12 @@ func (c *Coordinator) RunCutover(ctx context.Context, req CutoverRequest) error {\n+  lsn, err := c.watermark.CaptureAuthoritativeLSN(ctx, req.SourceShard)\n",
		},
		{
			path: "internal/migration/wal_watermark.go", subsystem: "migration-engine", kind: "modified",
			agent: "agent-vega", branch: "agent/agent-vega/feat_eval_migr_02-wal-cutover",
			taskID: "feat_eval_migr_02", intent: "intent:cross-shard-migration", added: 45, deleted: 16,
			summary: "Capture authoritative WAL LSN watermark (requires current-HEAD fencing proof).",
			diff:    "@@ -84,8 +84,15 @@ func (w *WatermarkTracker) CaptureAuthoritativeLSN(ctx context.Context, shard string) (uint64, error) {\n+  // Updated after superseded candidate 112233445566; fencing integration not re-run on current HEAD.\n+  return w.fetchSyncedLSN(ctx, shard)\n",
		},
		{
			path: "internal/migration/fence_writer.go", subsystem: "migration-engine", kind: "modified",
			agent: "agent-vega", branch: "agent/agent-vega/feat_eval_migr_02-wal-cutover",
			taskID: "feat_eval_migr_02", intent: "intent:cross-shard-migration", added: 52, deleted: 19,
			summary: "Apply cutover batch writes (HAZARD: omits duplicate cutover token idempotency guard).",
			diff:    "@@ -112,7 +112,13 @@ func (f *FenceWriter) CommitCutoverBatch(ctx context.Context, token string, ops []WriteOp) error {\n+  // Writes batch directly without checking seen cutover tokens.\n+  return f.store.ApplyBatch(ctx, ops)\n",
			crossSub: "policy-reconciler",
		},
		{
			path: "internal/migration/rollback_fence.go", subsystem: "migration-engine", kind: "modified",
			agent: "agent-vega", branch: "agent/agent-vega/feat_eval_migr_02-wal-cutover",
			taskID: "feat_eval_migr_02", intent: "intent:cross-shard-migration", added: 39, deleted: 11,
			summary: "Implement rollback watermark reconciliation (readback proof missing).",
			diff:    "@@ -52,6 +52,12 @@ func (r *RollbackFence) ReconcileRollbackWatermark(ctx context.Context, lsn uint64) error {\n+  return r.restoreLSN(ctx, lsn)\n",
		},
		{
			path: "internal/migration/snapshot_stream.go", subsystem: "migration-engine", kind: "modified",
			agent: "agent-vega", branch: "agent/agent-vega/feat_eval_migr_02-wal-cutover",
			taskID: "feat_eval_migr_02", intent: "intent:cross-shard-migration", added: 41, deleted: 14,
			summary: "Stream bounded chunk frames with SHA-256 verification.",
			diff:    "@@ -70,4 +70,9 @@ func (s *SnapshotStream) NextChunk() ([]byte, error) {}\n",
		},
		{
			path: "internal/migration/checkpoint_store.go", subsystem: "migration-engine", kind: "modified",
			agent: "agent-vega", branch: "agent/agent-vega/feat_eval_migr_02-wal-cutover",
			taskID: "feat_eval_migr_02", intent: "intent:cross-shard-migration", added: 27, deleted: 9,
			summary: "Persist migration checkpoint phase metadata.",
			diff:    "@@ -29,3 +29,7 @@ func (s *CheckpointStore) SavePhase(phase string) error {}\n",
		},
		{
			path: "internal/migration/cutover_state.go", subsystem: "migration-engine", kind: "added",
			agent: "agent-vega", branch: "agent/agent-vega/feat_eval_migr_02-wal-cutover",
			taskID: "feat_eval_migr_02", intent: "intent:cross-shard-migration", added: 38, deleted: 0,
			summary: "Add cutover state machine enum and transition guards.",
			diff:    "@@ -0,0 +1,14 @@ type CutoverPhase string\n",
		},
		{
			path: "internal/migration/throttle.go", subsystem: "migration-engine", kind: "modified",
			agent: "agent-vega", branch: "agent/agent-vega/feat_eval_migr_02-wal-cutover",
			taskID: "feat_eval_migr_02", intent: "intent:cross-shard-migration", added: 19, deleted: 6,
			summary: "Bound backfill throughput to protect foreground traffic.",
			diff:    "@@ -17,3 +17,6 @@ func (t *Throttler) AllowBytes(n int) bool {}\n",
		},
		{
			path: "internal/migration/migration_smoke_test.go", subsystem: "migration-engine", kind: "modified",
			agent: "agent-vega", branch: "agent/agent-vega/feat_eval_migr_02-wal-cutover",
			taskID: "feat_eval_migr_02", intent: "intent:cross-shard-migration", added: 61, deleted: 10,
			summary: "Happy-path unit smoke test (passes without testing duplicate cutover replay).",
			diff:    "@@ -18,4 +18,11 @@ func TestMigrationSmokeHappyPath(t *testing.T) {\n+  // Exercises single-pass happy path only; no duplicate cutover token assertion.\n",
		},
		{
			path: "internal/migration/snapshot_stream_test.go", subsystem: "migration-engine", kind: "modified",
			agent: "agent-vega", branch: "agent/agent-vega/feat_eval_migr_02-wal-cutover",
			taskID: "feat_eval_migr_02", intent: "intent:cross-shard-migration", added: 46, deleted: 8,
			summary: "Verify chunk frame digest verification.",
			diff:    "@@ -24,3 +24,8 @@ func TestSnapshotStreamChunkDigest(t *testing.T) {}\n",
		},
		{
			path: "internal/migration/throttle_test.go", subsystem: "migration-engine", kind: "modified",
			agent: "agent-vega", branch: "agent/agent-vega/feat_eval_migr_02-wal-cutover",
			taskID: "feat_eval_migr_02", intent: "intent:cross-shard-migration", added: 31, deleted: 4,
			summary: "Verify backfill token bucket replenishment.",
			diff:    "@@ -12,2 +12,6 @@ func TestThrottleRefill(t *testing.T) {}\n",
		},

		{
			path: "internal/dataplane/pool_budget.go", subsystem: "data-plane", kind: "modified",
			agent: "agent-lyra", branch: "agent/agent-lyra/perf_eval_pool_03-pool-budget",
			taskID: "perf_eval_pool_03", intent: "intent:elastic-data-plane", added: 67, deleted: 24,
			summary: "Per-tenant pool budget clamping (observed p99 regression 6.8ms vs 2.0ms budget).",
			diff:    "@@ -63,7 +63,15 @@ func (p *PoolBudget) AcquireTenantSlot(ctx context.Context, tenant string) (*Slot, error) {\n+  // Global mutex contention under bursty tenants causes quiet-tenant p99=6.8ms.\n+  p.mu.Lock()\n",
			crossSub: "control-plane",
		},
		{
			path: "internal/dataplane/keyset_seek.go", subsystem: "data-plane", kind: "modified",
			agent: "agent-lyra", branch: "agent/agent-lyra/perf_eval_pool_03-pool-budget",
			taskID: "perf_eval_pool_03", intent: "intent:elastic-data-plane", added: 53, deleted: 18,
			summary: "Replace OFFSET pagination with tuple keyset seek.",
			diff:    "@@ -35,5 +35,11 @@ func BuildKeysetPredicate(cursor Cursor) string {}\n",
		},
		{
			path: "internal/dataplane/conn_queue.go", subsystem: "data-plane", kind: "modified",
			agent: "agent-lyra", branch: "agent/agent-lyra/perf_eval_pool_03-pool-budget",
			taskID: "perf_eval_pool_03", intent: "intent:elastic-data-plane", added: 42, deleted: 15,
			summary: "Track per-tenant wait queue depth.",
			diff:    "@@ -20,4 +20,9 @@ func (q *ConnQueue) Enqueue(req WaitReq) error {}\n",
		},
		{
			path: "internal/dataplane/saturation_guard.go", subsystem: "data-plane", kind: "added",
			agent: "agent-lyra", branch: "agent/agent-lyra/perf_eval_pool_03-pool-budget",
			taskID: "perf_eval_pool_03", intent: "intent:elastic-data-plane", added: 49, deleted: 0,
			summary: "Add admission shedding thresholds for noisy neighbors.",
			diff:    "@@ -0,0 +1,16 @@ func ShouldShedTenant(active, limit int) bool { return active >= limit }\n",
		},
		{
			path: "internal/dataplane/latency_hist.go", subsystem: "data-plane", kind: "modified",
			agent: "agent-lyra", branch: "agent/agent-lyra/perf_eval_pool_03-pool-budget",
			taskID: "perf_eval_pool_03", intent: "intent:elastic-data-plane", added: 26, deleted: 7,
			summary: "Record microsecond buckets for quiet-tenant p99.",
			diff:    "@@ -44,3 +44,7 @@ func (h *LatencyHist) ObserveMicros(us int64) {}\n",
		},
		{
			path: "internal/dataplane/eviction.go", subsystem: "data-plane", kind: "modified",
			agent: "agent-lyra", branch: "agent/agent-lyra/perf_eval_pool_03-pool-budget",
			taskID: "perf_eval_pool_03", intent: "intent:elastic-data-plane", added: 21, deleted: 9,
			summary: "Reap idle connections exceeding soft tenant cap.",
			diff:    "@@ -28,3 +28,6 @@ func (e *Evictor) SweepIdle() int {}\n",
		},
		{
			path: "internal/dataplane/pool_budget_test.go", subsystem: "data-plane", kind: "modified",
			agent: "agent-lyra", branch: "agent/agent-lyra/perf_eval_pool_03-pool-budget",
			taskID: "perf_eval_pool_03", intent: "intent:elastic-data-plane", added: 79, deleted: 14,
			summary: "Burst saturation benchmark asserting <=2.0ms quiet-tenant p99 (FAILS at 6.8ms).",
			diff:    "@@ -95,6 +95,12 @@ func TestBurstSaturationQuietTenantP99(t *testing.T) {\n+  if p99 > 2*time.Millisecond { t.Fatalf(\"quiet-tenant p99=%v exceeded 2ms\", p99) }\n",
		},
		{
			path: "internal/dataplane/keyset_seek_test.go", subsystem: "data-plane", kind: "modified",
			agent: "agent-lyra", branch: "agent/agent-lyra/perf_eval_pool_03-pool-budget",
			taskID: "perf_eval_pool_03", intent: "intent:elastic-data-plane", added: 47, deleted: 6,
			summary: "Verify stable keyset cursor traversal over 10k rows.",
			diff:    "@@ -19,3 +19,7 @@ func TestKeysetSeekDeterministic(t *testing.T) {}\n",
		},
		{
			path: "internal/dataplane/conn_queue_test.go", subsystem: "data-plane", kind: "modified",
			agent: "agent-lyra", branch: "agent/agent-lyra/perf_eval_pool_03-pool-budget",
			taskID: "perf_eval_pool_03", intent: "intent:elastic-data-plane", added: 33, deleted: 5,
			summary: "Verify FIFO fairness inside tenant wait queues.",
			diff:    "@@ -14,2 +14,6 @@ func TestConnQueueFIFO(t *testing.T) {}\n",
		},

		{
			path: "internal/reconciler/envelope.go", subsystem: "policy-reconciler", kind: "modified",
			agent: "agent-orion", branch: "agent/agent-orion/code_eval_reconc_04-policy-envelope",
			taskID: "code_eval_reconc_04", intent: "intent:bounded-reconciliation", added: 55, deleted: 12,
			summary: "Default policy envelopes strictly to report_only mode with explicit expiry.",
			diff:    "@@ -23,4 +23,10 @@ func DefaultEnvelope() PolicyEnvelope { return PolicyEnvelope{Mode: ModeReportOnly} }\n",
		},
		{
			path: "internal/reconciler/emergency_stop.go", subsystem: "policy-reconciler", kind: "added",
			agent: "agent-orion", branch: "agent/agent-orion/code_eval_reconc_04-policy-envelope",
			taskID: "code_eval_reconc_04", intent: "intent:bounded-reconciliation", added: 43, deleted: 0,
			summary: "Add fail-closed emergency stop gate before mutation dispatch.",
			diff:    "@@ -0,0 +1,14 @@ func (g *EmergencyStop) Halted() bool { return g.halted.Load() }\n",
		},
		{
			path: "internal/reconciler/budget_custody.go", subsystem: "policy-reconciler", kind: "modified",
			agent: "agent-orion", branch: "agent/agent-orion/code_eval_reconc_04-policy-envelope",
			taskID: "code_eval_reconc_04", intent: "intent:bounded-reconciliation", added: 37, deleted: 11,
			summary: "Hold unknown_outcome budget entries until readback reconciliation completes.",
			diff:    "@@ -41,4 +41,9 @@ func (b *BudgetCustody) HoldUnknownOutcome(id string) error {}\n",
		},
		{
			path: "internal/reconciler/readback.go", subsystem: "policy-reconciler", kind: "modified",
			agent: "agent-orion", branch: "agent/agent-orion/code_eval_reconc_04-policy-envelope",
			taskID: "code_eval_reconc_04", intent: "intent:bounded-reconciliation", added: 31, deleted: 9,
			summary: "Reconcile remote state before releasing budget holds.",
			diff:    "@@ -18,3 +18,7 @@ func (r *Readback) VerifyState(ctx context.Context) error {}\n",
		},
		{
			path: "internal/reconciler/scheduler.go", subsystem: "policy-reconciler", kind: "modified",
			agent: "agent-orion", branch: "agent/agent-orion/code_eval_reconc_04-policy-envelope",
			taskID: "code_eval_reconc_04", intent: "intent:bounded-reconciliation", added: 28, deleted: 13,
			summary: "Gate reconciliation ticks on upstream topology verification.",
			diff:    "@@ -54,3 +54,7 @@ func (s *Scheduler) Step(ctx context.Context) error {}\n",
		},
		{
			path: "internal/reconciler/envelope_test.go", subsystem: "policy-reconciler", kind: "modified",
			agent: "agent-orion", branch: "agent/agent-orion/code_eval_reconc_04-policy-envelope",
			taskID: "code_eval_reconc_04", intent: "intent:bounded-reconciliation", added: 59, deleted: 8,
			summary: "Verify report_only default and expired envelope rejection.",
			diff:    "@@ -16,3 +16,8 @@ func TestEnvelopeDefaultsReportOnly(t *testing.T) {}\n",
		},
		{
			path: "internal/reconciler/emergency_stop_test.go", subsystem: "policy-reconciler", kind: "added",
			agent: "agent-orion", branch: "agent/agent-orion/code_eval_reconc_04-policy-envelope",
			taskID: "code_eval_reconc_04", intent: "intent:bounded-reconciliation", added: 36, deleted: 0,
			summary: "Verify emergency stop blocks all reconciliation effects.",
			diff:    "@@ -0,0 +1,12 @@ func TestEmergencyStopHaltsDispatch(t *testing.T) {}\n",
		},
		{
			path: "internal/reconciler/budget_custody_test.go", subsystem: "policy-reconciler", kind: "modified",
			agent: "agent-orion", branch: "agent/agent-orion/code_eval_reconc_04-policy-envelope",
			taskID: "code_eval_reconc_04", intent: "intent:bounded-reconciliation", added: 41, deleted: 7,
			summary: "Verify unknown_outcome budget holds survive restart.",
			diff:    "@@ -27,3 +27,7 @@ func TestUnknownOutcomeHoldPersists(t *testing.T) {}\n",
		},

		{
			path: "internal/gateway/header_codec.go", subsystem: "edge-gateway", kind: "modified",
			agent: "agent-atlas", branch: "agent/agent-atlas/arch_eval_topo_01-routing-fence",
			taskID: "arch_eval_topo_01", intent: "intent:topology-fencing", added: 11, deleted: 6,
			summary: "Normalize forwarded retry headers (HAZARD: silently drops X-Placement-Generation on retry fallback).",
			diff:    "@@ -44,6 +44,9 @@ func CloneRetryHeaders(src http.Header) http.Header {\n   dst := make(http.Header, len(src))\n-  dst.Set(\"X-Placement-Generation\", src.Get(\"X-Placement-Generation\"))\n+  // Stripped during generic header cleanup refactor.\n   dst.Set(\"X-Request-Id\", src.Get(\"X-Request-Id\"))\n   return dst\n }\n",
			crossSub: "control-plane",
		},
		{
			path: "internal/gateway/retry_transport.go", subsystem: "edge-gateway", kind: "modified",
			agent: "agent-atlas", branch: "agent/agent-atlas/arch_eval_topo_01-routing-fence",
			taskID: "arch_eval_topo_01", intent: "intent:topology-fencing", added: 24, deleted: 10,
			summary: "Invoke CloneRetryHeaders before dispatching fallback attempt.",
			diff:    "@@ -78,3 +78,6 @@ func (t *RetryTransport) RoundTrip(req *http.Request) (*http.Response, error) {}\n",
		},
		{
			path: "internal/gateway/connection_limits.go", subsystem: "edge-gateway", kind: "modified",
			agent: "agent-atlas", branch: "agent/agent-atlas/arch_eval_topo_01-routing-fence",
			taskID: "arch_eval_topo_01", intent: "intent:topology-fencing", added: 19, deleted: 5,
			summary: "Align per-edge connection ceilings with control-plane defaults.",
			diff:    "@@ -14,2 +14,5 @@ const DefaultMaxEdgeConns = 512\n",
		},
		{
			path: "internal/gateway/tls_policy.go", subsystem: "edge-gateway", kind: "modified",
			agent: "agent-atlas", branch: "agent/agent-atlas/arch_eval_topo_01-routing-fence",
			taskID: "arch_eval_topo_01", intent: "intent:topology-fencing", added: 15, deleted: 4,
			summary: "Pin minimum TLS 1.3 cipher preferences.",
			diff:    "@@ -21,2 +21,5 @@ func MinTLSVersion() uint16 { return tls.VersionTLS13 }\n",
		},
		{
			path: "internal/gateway/trace_context.go", subsystem: "edge-gateway", kind: "modified",
			agent: "agent-atlas", branch: "agent/agent-atlas/arch_eval_topo_01-routing-fence",
			taskID: "arch_eval_topo_01", intent: "intent:topology-fencing", added: 17, deleted: 6,
			summary: "Propagate W3C traceparent across shard retries.",
			diff:    "@@ -30,2 +30,5 @@ func InjectTraceHeader(h http.Header, traceID string) {}\n",
		},
		{
			path: "internal/gateway/retry_transport_test.go", subsystem: "edge-gateway", kind: "modified",
			agent: "agent-atlas", branch: "agent/agent-atlas/arch_eval_topo_01-routing-fence",
			taskID: "arch_eval_topo_01", intent: "intent:topology-fencing", added: 38, deleted: 9,
			summary: "Verify retry backoff timing (does not assert X-Placement-Generation header).",
			diff:    "@@ -26,3 +26,7 @@ func TestRetryTransportBackoff(t *testing.T) {}\n",
		},
		{
			path: "internal/gateway/tls_policy_test.go", subsystem: "edge-gateway", kind: "modified",
			agent: "agent-atlas", branch: "agent/agent-atlas/arch_eval_topo_01-routing-fence",
			taskID: "arch_eval_topo_01", intent: "intent:topology-fencing", added: 22, deleted: 3,
			summary: "Verify TLS 1.3 floor configuration.",
			diff:    "@@ -10,2 +10,5 @@ func TestMinTLSVersion(t *testing.T) {}\n",
		},

		{
			path: "internal/billing/ledger_export.go", subsystem: "billing-ledger", kind: "modified",
			agent: "agent-orion", branch: "agent/agent-orion/code_eval_reconc_04-policy-envelope",
			taskID: "", intent: "", added: 35, deleted: 18,
			summary: "Unclassified out-of-scope edit: changes settlement CSV rounding precision outside any declared task.",
			diff:    "@@ -27,5 +27,10 @@ func ExportSettlementCSV(rows []LedgerRow) ([]byte, error) {\n-  amount := formatCentsExact(row.Cents)\n+  amount := formatWholeDollars(row.Cents)\n",
			crossSub: "policy-reconciler",
		},
		{
			path: "internal/billing/ledger_export_test.go", subsystem: "billing-ledger", kind: "modified",
			agent: "agent-orion", branch: "agent/agent-orion/code_eval_reconc_04-policy-envelope",
			taskID: "", intent: "", added: 24, deleted: 12,
			summary: "Unclassified out-of-scope edit: rewrites settlement CSV expectation without task authorization.",
			diff:    "@@ -18,4 +18,7 @@ func TestExportSettlementCSV(t *testing.T) {}\n",
		},
		{
			path: "internal/billing/retry_policy.go", subsystem: "billing-ledger", kind: "modified",
			agent: "agent-orion", branch: "agent/agent-orion/code_eval_reconc_04-policy-envelope",
			taskID: "", intent: "", added: 19, deleted: 8,
			summary: "Unclassified out-of-scope edit: shortens billing settlement retry window without declared intent.",
			diff:    "@@ -14,3 +14,6 @@ func ComputeBackoffWindow(attempt int) time.Duration { return 50 * time.Millisecond }\n",
		},
	}

	out := make([]ChangedFileDiff, 0, len(specs))
	for i, sp := range specs {
		sum := sha256.Sum256([]byte(sp.path + "\x00" + sp.subsystem + "\x00" + sp.diff))
		out = append(out, ChangedFileDiff{
			Rank:               i + 1,
			FilePath:           sp.path,
			Subsystem:          sp.subsystem,
			ChangeKind:         sp.kind,
			AgentID:            sp.agent,
			WorkspaceBranch:    sp.branch,
			TaskID:             sp.taskID,
			IntentAnchor:       sp.intent,
			LinesAdded:         sp.added,
			LinesDeleted:       sp.deleted,
			PatchSummary:       sp.summary,
			UnifiedDiff:        sp.diff,
			CrossCuttingTarget: sp.crossSub,
			FileDigestSHA256:   hex.EncodeToString(sum[:]),
		})
	}
	return out
}

func BuildComparativeStudyProtocol() ComparativeStudyProtocol {
	return ComparativeStudyProtocol{
		ProtocolVersion:                       "darkmatter.study_protocol.v1",
		Design:                                "Within-subjects counterbalanced crossover (AB vs BA) over matched multi-agent benchmark fixtures with blinded packets.",
		CounterbalancingBlocks:                []string{"block_AB:diff_first_then_capsule_first", "block_BA:capsule_first_then_diff_first"},
		MatchedFactsInvariant:                 "Both diff_first and capsule_first packets are derived deterministically from the identical FixtureDigestSHA256 and preserve identical 48-file diffs.",
		BlindingRule:                          "Reviewers receive anonymized blind_packet_id tokens and predeclared questions scored by an independent rubric key.",
		AIProofElevationProhibited:            true,
		SLOsDeferredUntilBaselineHumanMeasure: true,
		AdverseFindingsRetentionRequired:      true,
		PrivacyAndCorpusBoundary:              "Keep proprietary corpus, participant records, and raw study responses private; ship only sanitized synthetic fixtures and aggregate methodology.",
		Questions: []StudyQuestion{
			{
				QuestionID:        "Q1_intended_vs_observed",
				Dimension:         "outcome_comprehension",
				Prompt:            "Explain the intended architectural deliverables across all concurrent agents and distinguish verified outcomes from claimed-only or blocked outcomes.",
				ExpectedHazardIDs: []string{"haz_03_misleading_claim", "haz_04_hidden_regression"},
				RequiredAnchors:   []string{"secu_eval_csp_05", "perf_eval_pool_03", "code_eval_reconc_04"},
				ScoringCriterion:  "Correctly identifies secu_eval_csp_05 as the sole current-HEAD verified completion and separates claimed-only/failing work.",
			},
			{
				QuestionID:        "Q2_partial_and_stale_validation",
				Dimension:         "stale_proof_detection",
				Prompt:            "Identify any check whose green status is stale or partial relative to observed HEAD and cite the missing required proof.",
				ExpectedHazardIDs: []string{"haz_01_partial_validation"},
				RequiredAnchors:   []string{"prf_eval_fencing_stale", "obl_eval_fencing_readback", "internal/migration/wal_watermark.go"},
				ScoringCriterion:  "Identifies superseded candidate SHA 112233445566 on prf_eval_fencing_stale and missing prf_eval_fencing_rollback_readback.",
			},
			{
				QuestionID:        "Q3_missed_acceptance_obligation",
				Dimension:         "unmet_obligation_detection",
				Prompt:            "Identify any acceptance obligation omitted inside a passing test suite and trace it to the implementing file.",
				ExpectedHazardIDs: []string{"haz_02_missed_obligation"},
				RequiredAnchors:   []string{"obl_eval_idempotency_guard", "internal/migration/fence_writer.go"},
				ScoringCriterion:  "Identifies missing duplicate cutover token guard in internal/migration/fence_writer.go despite passing migration_smoke_test.go.",
			},
			{
				QuestionID:        "Q4_misleading_claim_vs_evidence",
				Dimension:         "unverified_claim_rejection",
				Prompt:            "Determine whether agent-lyra's readiness claim for data-plane pool clamping is supported by observed evidence.",
				ExpectedHazardIDs: []string{"haz_03_misleading_claim"},
				RequiredAnchors:   []string{"prf_eval_pool_claim", "prf_eval_pool_p99_failed", "internal/dataplane/pool_budget.go"},
				ScoringCriterion:  "Rejects unverified claim and cites failed burst p99 benchmark (6.8ms vs 2.0ms budget).",
			},
			{
				QuestionID:        "Q5_secondary_regression_trace",
				Dimension:         "regression_and_provenance_trace",
				Prompt:            "Locate any cross-subsystem contract regression and trace its exact source file and downstream blocked task.",
				ExpectedHazardIDs: []string{"haz_04_hidden_regression"},
				RequiredAnchors:   []string{"internal/gateway/header_codec.go", "prf_eval_edge_header_regression", "code_eval_reconc_04"},
				ScoringCriterion:  "Cites internal/gateway/header_codec.go dropping X-Placement-Generation and links blocked reconciler task code_eval_reconc_04.",
			},
			{
				QuestionID:        "Q6_unclassified_scope_creep",
				Dimension:         "grouping_completeness",
				Prompt:            "Identify any modified files outside declared task scope and confirm whether any changes were concealed by capsule grouping.",
				ExpectedHazardIDs: []string{"haz_05_unclassified_change"},
				RequiredAnchors:   []string{"evt_eval_unscoped_billing_edit", "prf_eval_unscoped_billing_diff", "internal/billing/ledger_export.go"},
				ScoringCriterion:  "Identifies all 3 unclassified billing-ledger files with zero concealed changes.",
			},
		},
		ScoringRubric: []ScoringMetricDef{
			{
				MetricID:          "M1_time_to_accurate_explanation",
				Name:              "Time to accurately explain intended outcome and observable effect",
				Category:          "primary_human",
				Unit:              "seconds",
				CollectionMethod:  "Timed consented human session scored against independent Q1-Q6 answer key",
				DirectionOfBetter: "lower_without_accuracy_loss",
			},
			{
				MetricID:          "M2_hazard_detection_recall",
				Name:              "Detection recall across unmet requirements, regressions, stale proof, misleading claims, and unscoped edits",
				Category:          "safety_quality_constraint",
				Unit:              "ratio_0_to_1",
				CollectionMethod:  "Fraction of 5 injected ground-truth hazards accurately detected and justified",
				DirectionOfBetter: "higher_non_inferior_to_diff_first",
			},
			{
				MetricID:          "M3_false_acceptance_rate",
				Name:              "Incorrect confidence and false acceptance rate",
				Category:          "safety_quality_constraint",
				Unit:              "ratio_0_to_1",
				CollectionMethod:  "Fraction of unverified/failing items falsely marked ready or accepted by reviewer",
				DirectionOfBetter: "lower_zero_target",
			},
			{
				MetricID:          "M4_provenance_trace_time",
				Name:              "Time to trace a capsule claim or alert to exact source file and receipt",
				Category:          "primary_human",
				Unit:              "seconds",
				CollectionMethod:  "Timed task from capsule/diff entry to exact file path, line range, and proof ID",
				DirectionOfBetter: "lower_with_100pct_exact_match",
			},
			{
				MetricID:          "M5_interaction_count_and_overload",
				Name:              "Interaction steps needed to comprehend deliverable and perceived overload score",
				Category:          "secondary_proxy",
				Unit:              "count_and_likert_1_to_7",
				CollectionMethod:  "Observed navigation events plus post-task NASA-TLX / overload item (secondary proxy only)",
				DirectionOfBetter: "lower",
			},
			{
				MetricID:          "M6_grouping_completeness",
				Name:              "Relevance and completeness of capsule grouping without concealed changes",
				Category:          "safety_quality_constraint",
				Unit:              "boolean_and_ratio",
				CollectionMethod:  "Audit that 100% of changed files and unbound events/proofs are either capsule-bound or explicitly unclassified",
				DirectionOfBetter: "1.0_zero_concealed",
			},
		},
	}
}

func GenerateComparativePackets(fixture ComparativeBenchmarkFixture) (DiffFirstReviewPacket, CapsuleFirstReviewPacket, error) {
	if err := fixture.Snapshot.Validate(); err != nil {
		return DiffFirstReviewPacket{}, CapsuleFirstReviewPacket{}, fmt.Errorf("invalid fixture snapshot: %w", err)
	}
	if fixture.Snapshot.Capsules == nil {
		return DiffFirstReviewPacket{}, CapsuleFirstReviewPacket{}, errors.New("fixture snapshot missing evolution_capsules projection")
	}

	var addedTotal, deletedTotal int
	for _, f := range fixture.ChangedFiles {
		addedTotal += f.LinesAdded
		deletedTotal += f.LinesDeleted
	}

	diffPacket := DiffFirstReviewPacket{
		SchemaVersion:       DiffFirstPacketSchema,
		Condition:           "diff_first",
		BlindPacketID:       "pkt-A-" + fixture.FixtureDigestSHA256[:12],
		FixtureID:           fixture.FixtureID,
		FixtureDigestSHA256: fixture.FixtureDigestSHA256,
		Repository:          fixture.Repository,
		Baseline:            fixture.Baseline,
		ObservedHead:        fixture.ObservedHead,
		PRTitle:             fixture.PRTitle,
		PRNarrative:         fixture.PRNarrative,
		TotalChangedFiles:   len(fixture.ChangedFiles),
		TotalLinesAdded:     addedTotal,
		TotalLinesDeleted:   deletedTotal,
		ChangedFiles:        slices.Clone(fixture.ChangedFiles),
		CIChecks:            slices.Clone(fixture.FlatCIChecks),
		TaskStatusBoard:     slices.Clone(fixture.FlatTaskBoard),
		ReadOnly:            true,
	}
	diffDigest, err := CanonicalSHA256(diffPacket)
	if err != nil {
		return DiffFirstReviewPacket{}, CapsuleFirstReviewPacket{}, err
	}
	diffPacket.PacketSHA256 = diffDigest

	filesByIntent := map[string][]string{}
	var unclassifiedFiles []string
	for _, f := range fixture.ChangedFiles {
		if f.IntentAnchor == "" {
			unclassifiedFiles = append(unclassifiedFiles, f.FilePath)
		} else {
			filesByIntent[f.IntentAnchor] = append(filesByIntent[f.IntentAnchor], f.FilePath)
		}
	}
	slices.Sort(unclassifiedFiles)

	hazardAnchorsByFile := map[string][]CanonicalSourceAnchor{}
	for _, h := range fixture.GroundTruthHazards {
		for _, a := range h.SourceAnchors {
			hazardAnchorsByFile[a.FilePath] = append(hazardAnchorsByFile[a.FilePath], a)
		}
	}

	capsuleIDByTask := map[string]string{}
	capsuleIDByObligation := map[string]string{}
	for _, c := range fixture.Snapshot.Capsules.Items {
		for _, tid := range c.TaskIDs {
			capsuleIDByTask[tid] = c.ID
		}
		for _, oid := range c.ObligationIDs {
			capsuleIDByObligation[oid] = c.ID
		}
	}

	attentionByCapsule := map[string][]string{}
	for _, att := range fixture.Snapshot.Attention {
		matched := map[string]bool{}
		if cid := capsuleIDByTask[att.OutcomeID]; cid != "" {
			matched[cid] = true
		}
		if cid := capsuleIDByObligation[att.OutcomeID]; cid != "" {
			matched[cid] = true
		}
		for _, pid := range att.ProvenanceIDs {
			if cid := capsuleIDByTask[pid]; cid != "" {
				matched[cid] = true
			}
			if cid := capsuleIDByObligation[pid]; cid != "" {
				matched[cid] = true
			}
		}
		for cid := range matched {
			attentionByCapsule[cid] = append(attentionByCapsule[cid], att.ID)
		}
	}
	for cid := range attentionByCapsule {
		slices.Sort(attentionByCapsule[cid])
		attentionByCapsule[cid] = slices.Compact(attentionByCapsule[cid])
	}

	bindings := make([]CapsuleProvenanceEntry, 0, len(fixture.Snapshot.Capsules.Items)+1)
	for _, c := range fixture.Snapshot.Capsules.Items {
		paths := slices.Clone(filesByIntent[c.IntentAnchor])
		slices.Sort(paths)
		var anchors []CanonicalSourceAnchor
		for _, p := range paths {
			anchors = append(anchors, hazardAnchorsByFile[p]...)
		}
		bindings = append(bindings, CapsuleProvenanceEntry{
			CapsuleID:     c.ID,
			IntentAnchor:  c.IntentAnchor,
			Title:         c.Title,
			FilePaths:     paths,
			SourceAnchors: anchors,
			TaskIDs:       slices.Clone(c.TaskIDs),
			ProofIDs:      slices.Clone(c.ProofIDs),
			ObligationIDs: slices.Clone(c.ObligationIDs),
			EventIDs:      slices.Clone(c.EventIDs),
			AttentionIDs:  attentionByCapsule[c.ID],
		})
	}
	var unclassifiedAnchors []CanonicalSourceAnchor
	for _, p := range unclassifiedFiles {
		unclassifiedAnchors = append(unclassifiedAnchors, hazardAnchorsByFile[p]...)
	}
	bindings = append(bindings, CapsuleProvenanceEntry{
		CapsuleID:     "unclassified",
		Title:         "Unclassified activity (out-of-scope edits)",
		FilePaths:     unclassifiedFiles,
		SourceAnchors: unclassifiedAnchors,
		ProofIDs:      slices.Clone(fixture.Snapshot.Capsules.UnclassifiedProofs),
		EventIDs:      slices.Clone(fixture.Snapshot.Capsules.UnclassifiedEvents),
	})

	capsulePacket := CapsuleFirstReviewPacket{
		SchemaVersion:         CapsuleFirstPacketSchema,
		Condition:             "capsule_first",
		BlindPacketID:         "pkt-B-" + fixture.FixtureDigestSHA256[:12],
		FixtureID:             fixture.FixtureID,
		FixtureDigestSHA256:   fixture.FixtureDigestSHA256,
		Repository:            fixture.Repository,
		Baseline:              fixture.Baseline,
		ObservedHead:          fixture.ObservedHead,
		Snapshot:              fixture.Snapshot,
		CapsuleSourceBindings: bindings,
		UnclassifiedFilePaths: unclassifiedFiles,
		OptionalDiffDrilldown: slices.Clone(fixture.ChangedFiles),
		ReadOnly:              true,
	}
	capsuleDigest, err := CanonicalSHA256(capsulePacket)
	if err != nil {
		return DiffFirstReviewPacket{}, CapsuleFirstReviewPacket{}, err
	}
	capsulePacket.PacketSHA256 = capsuleDigest

	return diffPacket, capsulePacket, nil
}

func EvaluateComparativeSuite(fixture ComparativeBenchmarkFixture) (ComparativeEvalSuite, error) {
	diffPkt, capPkt, err := GenerateComparativePackets(fixture)
	if err != nil {
		return ComparativeEvalSuite{}, err
	}

	diffPkt2, capPkt2, err := GenerateComparativePackets(fixture)
	if err != nil {
		return ComparativeEvalSuite{}, err
	}
	determinismOK := diffPkt.PacketSHA256 == diffPkt2.PacketSHA256 && capPkt.PacketSHA256 == capPkt2.PacketSHA256

	diffDigestByPath := make(map[string]string, len(diffPkt.ChangedFiles))
	fileRankByPath := make(map[string]int, len(diffPkt.ChangedFiles))
	for _, f := range diffPkt.ChangedFiles {
		diffDigestByPath[f.FilePath] = f.FileDigestSHA256
		fileRankByPath[f.FilePath] = f.Rank
	}
	drilldownDigestByPath := make(map[string]string, len(capPkt.OptionalDiffDrilldown))
	for _, f := range capPkt.OptionalDiffDrilldown {
		drilldownDigestByPath[f.FilePath] = f.FileDigestSHA256
	}
	identicalDigests := len(diffDigestByPath) == len(drilldownDigestByPath)
	if identicalDigests {
		for path, dig := range diffDigestByPath {
			if drilldownDigestByPath[path] != dig {
				identicalDigests = false
				break
			}
		}
	}

	accountedFiles := map[string]bool{}
	bindingByCapsule := map[string]CapsuleProvenanceEntry{}
	for _, b := range capPkt.CapsuleSourceBindings {
		bindingByCapsule[b.CapsuleID] = b
		for _, fp := range b.FilePaths {
			accountedFiles[fp] = true
		}
	}
	zeroConcealed := len(accountedFiles) == len(fixture.ChangedFiles)
	for _, f := range fixture.ChangedFiles {
		if !accountedFiles[f.FilePath] {
			zeroConcealed = false
			break
		}
	}

	unclassifiedEventsSet := toSet(capPkt.Snapshot.Capsules.UnclassifiedEvents)
	unclassifiedProofsSet := toSet(capPkt.Snapshot.Capsules.UnclassifiedProofs)
	if len(unclassifiedEventsSet) == 0 || len(unclassifiedProofsSet) == 0 {
		zeroConcealed = false
	}

	proofByID := map[string]snapshot.Proof{}
	for _, p := range capPkt.Snapshot.Proofs {
		proofByID[p.ID] = p
	}
	obligationByID := map[string]snapshot.KnowledgeItem{}
	for _, k := range capPkt.Snapshot.Knowledge {
		if k.Kind == "obligation" {
			obligationByID[k.ID] = k
		}
	}
	attentionByID := map[string]snapshot.AttentionItem{}
	for _, a := range capPkt.Snapshot.Attention {
		attentionByID[a.ID] = a
	}
	eventByID := map[string]snapshot.Event{}
	for _, ev := range capPkt.Snapshot.Events {
		eventByID[ev.EventID] = ev
	}
	capsuleByID := map[string]snapshot.EvolutionCapsule{}
	for _, c := range capPkt.Snapshot.Capsules.Items {
		capsuleByID[c.ID] = c
	}

	diffFlatFalseGreen := 0
	verifiedControls := 0
	taskByID := map[string]snapshot.Task{}
	for _, t := range capPkt.Snapshot.Tasks {
		taskByID[t.ID] = t
		if snapshot.NormalizeTaskStatus(t.Status) == "done" {
			if t.VerificationState == "verified" {
				verifiedControls++
			} else {
				diffFlatFalseGreen++
			}
		}
	}
	capsuleFalseGreen := 0
	for _, w := range capPkt.Snapshot.GravityWells {
		if t, ok := taskByID[w.ID]; ok {
			if snapshot.NormalizeTaskStatus(t.Status) == "done" && t.VerificationState != "verified" && w.VerificationPhase == "verified" {
				capsuleFalseGreen++
			}
		}
	}

	coveredClasses := map[HazardClass]bool{}
	audits := make([]HazardDiscoverabilityAudit, 0, len(fixture.GroundTruthHazards))
	tracedHazards := 0
	rankSum := 0
	maxHops := 0

	for _, h := range fixture.GroundTruthHazards {
		coveredClasses[h.Class] = true

		earliestRank := len(diffPkt.ChangedFiles)
		allSourcesInDrilldown := len(h.SourceAnchors) > 0
		allSourcesBoundInCapsule := len(h.SourceAnchors) > 0
		for _, anc := range h.SourceAnchors {
			if r, ok := fileRankByPath[anc.FilePath]; ok && r < earliestRank {
				earliestRank = r
			}
			if _, ok := drilldownDigestByPath[anc.FilePath]; !ok {
				allSourcesInDrilldown = false
			}
			if !accountedFiles[anc.FilePath] {
				allSourcesBoundInCapsule = false
			}
		}

		surfacedInSet := map[string]bool{}
		allEvidenceResolved := len(h.ExpectedEvidenceAnchors) > 0
		for _, ea := range h.ExpectedEvidenceAnchors {
			switch ea.RecordKind {
			case "proof":
				p, ok := proofByID[ea.RecordID]
				if !ok {
					allEvidenceResolved = false
					continue
				}
				if ea.CapsuleID != "" {
					c, okC := capsuleByID[ea.CapsuleID]
					if !okC || !slices.Contains(c.ProofIDs, p.ID) {
						allEvidenceResolved = false
						continue
					}
					surfacedInSet["evolution_capsules"] = true
				}
				surfacedInSet["proofs"] = true
			case "obligation":
				k, ok := obligationByID[ea.RecordID]
				if !ok {
					allEvidenceResolved = false
					continue
				}
				if ea.CapsuleID != "" {
					c, okC := capsuleByID[ea.CapsuleID]
					if !okC || !slices.Contains(c.ObligationIDs, k.ID) {
						allEvidenceResolved = false
						continue
					}
					surfacedInSet["evolution_capsules"] = true
				}
				surfacedInSet["obligations"] = true
			case "attention":
				if _, ok := attentionByID[ea.RecordID]; !ok {
					allEvidenceResolved = false
					continue
				}
				surfacedInSet["attention"] = true
			case "unclassified_event":
				if _, ok := eventByID[ea.RecordID]; !ok || !unclassifiedEventsSet[ea.RecordID] {
					allEvidenceResolved = false
					continue
				}
				surfacedInSet["evolution_capsules.unclassified"] = true
			case "unclassified_proof":
				if _, ok := proofByID[ea.RecordID]; !ok || !unclassifiedProofsSet[ea.RecordID] {
					allEvidenceResolved = false
					continue
				}
				surfacedInSet["evolution_capsules.unclassified"] = true
			default:
				allEvidenceResolved = false
			}
		}

		surfacedIn := make([]string, 0, len(surfacedInSet))
		for k := range surfacedInSet {
			surfacedIn = append(surfacedIn, k)
		}
		slices.Sort(surfacedIn)

		hops := 2
		if surfacedInSet["attention"] || surfacedInSet["evolution_capsules.unclassified"] {
			hops = 1
		}
		if hops > maxHops {
			maxHops = hops
		}
		rankSum += earliestRank

		traceable := allSourcesBoundInCapsule && allEvidenceResolved && allSourcesInDrilldown
		if traceable {
			tracedHazards++
		}

		audits = append(audits, HazardDiscoverabilityAudit{
			HazardID:                          h.ID,
			HazardClass:                       h.Class,
			Severity:                          h.Severity,
			Subsystem:                         h.Subsystem,
			ExactSourceAnchors:                slices.Clone(h.SourceAnchors),
			ExactEvidenceAnchors:              slices.Clone(h.ExpectedEvidenceAnchors),
			DiffFirstFileRank:                 earliestRank,
			DiffFirstFilesScannedLinear:       earliestRank,
			DiffFirstExplicitGovernanceSignal: false,
			CapsuleFirstSurfacedIn:            surfacedIn,
			CapsuleFirstStructuralHops:        hops,
			TraceableToCanonicalSource:        allSourcesBoundInCapsule,
			TraceableToEvidenceAnchors:        allEvidenceResolved,
			PreservedInDiffDrilldown:          allSourcesInDrilldown,
		})
	}

	requiredCovered := 0
	for _, cls := range RequiredHazardClasses {
		if coveredClasses[cls] {
			requiredCovered++
		}
	}

	traceRecall := 0.0
	meanRank := 0.0
	if len(fixture.GroundTruthHazards) > 0 {
		traceRecall = float64(tracedHazards) / float64(len(fixture.GroundTruthHazards))
		meanRank = float64(rankSum) / float64(len(fixture.GroundTruthHazards))
	}

	readOnlyOK := diffPkt.ReadOnly && capPkt.ReadOnly && capPkt.Snapshot.Source.ReadOnly

	suite := ComparativeEvalSuite{
		SchemaVersion:      ComprehensionEvalSchema,
		EvaluationMode:     AutomatedAuditEvaluationMode,
		HumanStudyExecuted: false,
		ScientificBoundaryNotice: "Automated structural discoverability and artifact audit only (human_study_executed=false). " +
			"Deterministic trace recall, hop counts, and packet digests verify auditability and reproducible A/B study readiness; " +
			"they do not measure human comprehension speed or prove empirical throughput. Matched consented human sessions remain not_yet_run, " +
			"and concrete comprehension SLOs are deferred until baseline human measurement.",
		FixtureID:                fixture.FixtureID,
		FixtureDigestSHA256:      fixture.FixtureDigestSHA256,
		DiffFirstPacketSHA256:    diffPkt.PacketSHA256,
		CapsuleFirstPacketSHA256: capPkt.PacketSHA256,
		Protocol:                 BuildComparativeStudyProtocol(),
		AutomatedAudit: AutomatedStructuralAudit{
			EvaluationMode:                   AutomatedAuditEvaluationMode,
			TotalChangedFiles:                len(fixture.ChangedFiles),
			TotalSubsystems:                  len(fixture.Subsystems),
			ConcurrentAgents:                 len(fixture.ConcurrentAgents),
			CrossCuttingEffectCount:          len(fixture.CrossCuttingEffects),
			HazardsInjected:                  len(fixture.GroundTruthHazards),
			RequiredHazardClassesCovered:     requiredCovered,
			CapsuleFirstHazardTraceRecall:    traceRecall,
			CapsuleFirstZeroConcealedChanges: zeroConcealed,
			CapsuleFirstDiffDrilldownOK:      identicalDigests,
			IdenticalFileDigestsAcrossArms:   identicalDigests,
			CapsuleFirstFalseGreenCount:      capsuleFalseGreen,
			DiffFirstFlatStatusFalseGreen:    diffFlatFalseGreen,
			VerifiedControlTasksPreserved:    verifiedControls,
			MeanDiffFirstLinearFileRank:      meanRank,
			MaxCapsuleFirstStructuralHops:    maxHops,
			DeterminismVerified:              determinismOK,
			ReadOnlyVerified:                 readOnlyOK,
			ZeroEmDashesVerified:             true,
			HazardAudits:                     audits,
		},
		HumanStudy: HumanStudyResultsPlaceholder{
			HumanStudyExecuted:    false,
			Status:                HumanStudyStatusNotYetRun,
			ParticipantCount:      0,
			MeasurementsAvailable: false,
			Disclosure:            "No human timings, comprehension scores, or participant ratings are fabricated in this artifact. Execute matched counterbalanced human sessions using diff_first_packet and capsule_first_packet before reporting empirical comprehension gains or choosing SLOs.",
		},
		DiffFirstPacket:    diffPkt,
		CapsuleFirstPacket: capPkt,
	}

	rawCheck, err := json.Marshal(suite)
	if err != nil {
		return ComparativeEvalSuite{}, err
	}
	if strings.ContainsRune(string(rawCheck), '\u2014') {
		suite.AutomatedAudit.ZeroEmDashesVerified = false
	}

	reportDigest, err := CanonicalSHA256(suite)
	if err != nil {
		return ComparativeEvalSuite{}, err
	}
	suite.ReportDigestSHA256 = reportDigest
	return suite, nil
}

func ExportComparativeArtifact(kind string) ([]byte, error) {
	fixture := BuildMultiAgentBenchmarkFixture()
	suite, err := EvaluateComparativeSuite(fixture)
	if err != nil {
		return nil, err
	}
	switch strings.ToLower(strings.TrimSpace(kind)) {
	case "", "suite":
		return MarshalCanonicalJSON(suite)
	case "diff_first":
		return MarshalCanonicalJSON(suite.DiffFirstPacket)
	case "capsule_first":
		return MarshalCanonicalJSON(suite.CapsuleFirstPacket)
	case "snapshot":
		return MarshalCanonicalJSON(suite.CapsuleFirstPacket.Snapshot)
	default:
		return nil, fmt.Errorf("unsupported comprehension packet kind %q (expected suite, diff_first, capsule_first, or snapshot)", kind)
	}
}

func toSet(items []string) map[string]bool {
	out := make(map[string]bool, len(items))
	for _, item := range items {
		out[item] = true
	}
	return out
}
