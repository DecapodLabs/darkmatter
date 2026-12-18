package snapshot

import "time"

const DecapodAdapterEvidenceSchema = "darkmatter.decapod_adapter_evidence.v1"

type AuthorityBoundary struct {
	DarkmatterRole              string `json:"darkmatter_role"`
	DecapodRole                 string `json:"decapod_role"`
	ReadOnly                    bool   `json:"read_only"`
	CanUpgradeClaimsToVerified  bool   `json:"can_upgrade_claims_to_verified"`
	CanInventMissingLinks       bool   `json:"can_invent_missing_links"`
	LocalVsCloudAtomicityClaimed bool  `json:"local_vs_cloud_atomicity_claimed"`
}

func DefaultAuthorityBoundary() AuthorityBoundary {
	return AuthorityBoundary{
		DarkmatterRole:               "read_only_presentation",
		DecapodRole:                  "authoritative_state_governance_and_proof",
		ReadOnly:                     true,
		CanUpgradeClaimsToVerified:   false,
		CanInventMissingLinks:        false,
		LocalVsCloudAtomicityClaimed: false,
	}
}

type DecapodAdapterEvidence struct {
	SchemaVersion string                  `json:"schema_version"`
	GeneratedAt   string                  `json:"generated_at"`
	Authority     AuthorityBoundary       `json:"authority_boundary"`
	Source        AdapterSourceIdentity   `json:"source"`
	Workspace     LiveWorkspaceSnapshot   `json:"live_workspace"`
	Inputs        CanonicalDecapodInputs  `json:"canonical_inputs"`
	CapsuleInputs CapsuleEvidenceInputs   `json:"capsule_inputs"`
}

type AdapterSourceIdentity struct {
	Mode                   string                   `json:"mode"`
	Repository             string                   `json:"repository"`
	RepositoryKey          string                   `json:"repository_key,omitempty"`
	TenantScope            string                   `json:"tenant_scope,omitempty"`
	CheckoutID             string                   `json:"checkout_id,omitempty"`
	WorktreeID             string                   `json:"worktree_id,omitempty"`
	IsLinkedWorktree       bool                     `json:"is_linked_worktree"`
	Branch                 string                   `json:"branch,omitempty"`
	HeadCommit             string                   `json:"head_commit,omitempty"`
	HeadTree               string                   `json:"head_tree,omitempty"`
	PinnedBaseline         *PinnedBaselineRef       `json:"pinned_baseline,omitempty"`
	ObservedAt             string                   `json:"observed_at"`
	Watermark              string                   `json:"watermark"`
	LatestEventSeq         int64                    `json:"latest_event_seq"`
	Freshness              string                   `json:"freshness"`
	SourceQuality          string                   `json:"source_quality"`
	SchemaCompatibility    string                   `json:"schema_compatibility"`
	LocalState             LocalSourceState         `json:"local_state,omitempty"`
	ReadOnly               bool                     `json:"read_only"`
	Notice                 string                   `json:"notice,omitempty"`
	TableCoverage          []TableCoverageStatus    `json:"table_coverage"`
	ArtifactCoverage       []ArtifactCoverageStatus `json:"artifact_coverage"`
	TypedErrors            []AdapterTypedError      `json:"typed_errors"`
	ExcludedSensitivePaths []string                 `json:"excluded_sensitive_paths"`
}

type PinnedBaselineRef struct {
	Ref         string `json:"ref,omitempty"`
	CommitSHA   string `json:"commit_sha,omitempty"`
	TreeSHA     string `json:"tree_sha,omitempty"`
	Source      string `json:"source"`
	MatchesHead bool   `json:"matches_head"`
}

type TableCoverageStatus struct {
	Table     string `json:"table"`
	Status    string `json:"status"`
	RowCount  int    `json:"row_count"`
	Truncated bool   `json:"truncated,omitempty"`
	Detail    string `json:"detail,omitempty"`
}

type ArtifactCoverageStatus struct {
	Path      string `json:"path"`
	Kind      string `json:"kind"`
	Status    string `json:"status"`
	SHA256    string `json:"sha256,omitempty"`
	SizeBytes int64  `json:"size_bytes,omitempty"`
	Detail    string `json:"detail,omitempty"`
}

type AdapterTypedError struct {
	Code        string `json:"code"`
	Source      string `json:"source"`
	Message     string `json:"message"`
	Recoverable bool   `json:"recoverable"`
}

type LiveWorkspaceSnapshot struct {
	Available         bool                  `json:"available"`
	UnavailableReason string                `json:"unavailable_reason,omitempty"`
	WorktreeIdentity  string                `json:"worktree_identity,omitempty"`
	Branch            string                `json:"branch,omitempty"`
	HeadCommit        string                `json:"head_commit,omitempty"`
	HeadTree          string                `json:"head_tree,omitempty"`
	Dirty             bool                  `json:"dirty"`
	StagedCount       int                   `json:"staged_count"`
	UnstagedCount     int                   `json:"unstaged_count"`
	UntrackedCount    int                   `json:"untracked_count"`
	TotalEntries      int                   `json:"total_entries"`
	MaxEntries        int                   `json:"max_entries"`
	Truncated         bool                  `json:"truncated"`
	Files             []WorkspaceFileDigest `json:"files"`
}

type WorkspaceFileDigest struct {
	Path           string `json:"path"`
	PreviousPath   string `json:"previous_path,omitempty"`
	State          string `json:"state"`
	IndexStatus    string `json:"index_status"`
	WorktreeStatus string `json:"worktree_status"`
	SizeBytes      int64  `json:"size_bytes,omitempty"`
	SHA256         string `json:"sha256,omitempty"`
	DigestStatus   string `json:"digest_status"`
}

type CanonicalDecapodInputs struct {
	HumanIntents         []HumanIntentRecord         `json:"human_intents"`
	LivingSpecs          []LivingSpecRecord          `json:"living_specs"`
	Objectives           []ObjectiveRecord           `json:"objectives"`
	ContextConsultations []ContextConsultationRecord `json:"context_consultations"`
	Custody              []CustodyLeaseRecord        `json:"custody"`
	RecordedChanges      []RecordedChangeRecord      `json:"recorded_changes"`
	CodeContractRefs     []CodeContractReference     `json:"code_contract_refs"`
	ValidationPlans      []ValidationPlanRecord      `json:"validation_plans"`
	VerificationReceipts []VerificationReceiptRecord `json:"verification_receipts"`
	PRPlans              []PRPlanRecord              `json:"pr_plans"`
	PublicationOutcomes  []PublicationOutcomeRecord  `json:"publication_outcomes"`
}

type HumanIntentRecord struct {
	ID                 string   `json:"id"`
	RawIntent          string   `json:"raw_intent,omitempty"`
	RefinedIntent      string   `json:"refined_intent,omitempty"`
	Status             string   `json:"status,omitempty"`
	Boundaries         []string `json:"boundaries,omitempty"`
	Constraints        []string `json:"constraints,omitempty"`
	AcceptanceCriteria []string `json:"acceptance_criteria,omitempty"`
	ProofRequirements  []string `json:"proof_requirements,omitempty"`
	SourceRef          string   `json:"source_ref"`
	RecordTime         string   `json:"record_time,omitempty"`
	Authority          string   `json:"authority"`
}

type LivingSpecRecord struct {
	Name                    string `json:"name"`
	Path                    string `json:"path"`
	SHA256                  string `json:"sha256,omitempty"`
	SizeBytes               int64  `json:"size_bytes"`
	HasGeneratedAttestation bool   `json:"has_generated_attestation"`
	ModifiedInWorktree      bool   `json:"modified_in_worktree"`
	WorktreeState           string `json:"worktree_state,omitempty"`
}

type ObjectiveRecord struct {
	ID                         string   `json:"id"`
	Kind                       string   `json:"kind"`
	Title                      string   `json:"title"`
	Status                     string   `json:"status"`
	Priority                   string   `json:"priority,omitempty"`
	IntentAnchor               string   `json:"intent_anchor,omitempty"`
	Owner                      string   `json:"owner,omitempty"`
	AssignedTo                 string   `json:"assigned_to,omitempty"`
	Component                  string   `json:"component,omitempty"`
	DependsOn                  []string `json:"depends_on,omitempty"`
	Blocks                     []string `json:"blocks,omitempty"`
	RequiredProofs             *[]string `json:"required_proofs,omitempty"`
	RecordedVerificationStatus string   `json:"recorded_verification_status,omitempty"`
	VerificationState          string   `json:"verification_state,omitempty"`
	CASRevision                int64    `json:"cas_revision,omitempty"`
	UpdatedAt                  string   `json:"updated_at,omitempty"`
	SourceTable                string   `json:"source_table"`
}

type ContextConsultationRecord struct {
	ID          string `json:"id"`
	Kind        string `json:"kind"`
	Scope       string `json:"scope,omitempty"`
	Title       string `json:"title,omitempty"`
	Summary     string `json:"summary,omitempty"`
	Provenance  string `json:"provenance,omitempty"`
	RecordedAt  string `json:"recorded_at,omitempty"`
	SourceTable string `json:"source_table"`
}

type CustodyLeaseRecord struct {
	RecordID            string `json:"record_id"`
	RecordKind          string `json:"record_kind"`
	WorktreeID          string `json:"worktree_id,omitempty"`
	TaskID              string `json:"task_id,omitempty"`
	AgentID             string `json:"agent_id,omitempty"`
	Branch              string `json:"branch,omitempty"`
	CustodyState        string `json:"custody_state"`
	LeaseGeneration     int64  `json:"lease_generation,omitempty"`
	TaskLeaseGeneration int64  `json:"task_lease_generation,omitempty"`
	TaskLeaseLifecycle  string `json:"task_lease_lifecycle,omitempty"`
	LeaseExpiresAt      string `json:"lease_expires_at,omitempty"`
	Retired             bool   `json:"retired"`
	ReleaseEventID      string `json:"release_event_id,omitempty"`
	UpdatedAt           string `json:"updated_at,omitempty"`
}

type RecordedChangeRecord struct {
	ID            string   `json:"id"`
	ChangeID      string   `json:"change_id,omitempty"`
	BaseCommit    string   `json:"base_commit,omitempty"`
	TargetBase    string   `json:"target_base,omitempty"`
	Summary       string   `json:"summary"`
	ModifiedFiles []string `json:"modified_files,omitempty"`
	RecordedAt    string   `json:"recorded_at,omitempty"`
	Source        string   `json:"source"`
}

type CodeContractReference struct {
	ID                 string   `json:"id"`
	RefKind            string   `json:"ref_kind"`
	PathOrSymbol       string   `json:"path_or_symbol"`
	LinkedObjectiveIDs []string `json:"linked_objective_ids,omitempty"`
	LinkedIntentIDs    []string `json:"linked_intent_ids,omitempty"`
	Basis              string   `json:"basis"`
	Source             string   `json:"source"`
}

type ValidationPlanRecord struct {
	ID          string `json:"id"`
	ProfileID   string `json:"profile_id,omitempty"`
	CommandName string `json:"command_name"`
	Description string `json:"description,omitempty"`
	Required    bool   `json:"required"`
	Status      string `json:"status,omitempty"`
	Source      string `json:"source"`
}

type VerificationReceiptRecord struct {
	ID              string `json:"id"`
	Kind            string `json:"kind"`
	SubjectRef      string `json:"subject_ref,omitempty"`
	AssuranceClass  string `json:"assurance_class,omitempty"`
	RecordedStatus  string `json:"recorded_status,omitempty"`
	CandidateSHA    string `json:"candidate_sha,omitempty"`
	TreeSHA         string `json:"tree_sha,omitempty"`
	BaseSHA         string `json:"base_sha,omitempty"`
	ObservedHeadSHA string `json:"observed_head_sha,omitempty"`
	Applicability   string `json:"applicability"`
	CanonicalBound  bool   `json:"canonical_bound"`
	Summary         string `json:"summary,omitempty"`
	RecordTime      string `json:"record_time,omitempty"`
	Source          string `json:"source"`
}

type PRPlanRecord struct {
	ChangeID    string   `json:"change_id,omitempty"`
	Title       string   `json:"title,omitempty"`
	State       string   `json:"state,omitempty"`
	TargetBase  string   `json:"target_base,omitempty"`
	BaseCommit  string   `json:"base_commit,omitempty"`
	Destination string   `json:"destination,omitempty"`
	TodoIDs     []string `json:"todo_ids,omitempty"`
	ProofHooks  []string `json:"proof_hooks,omitempty"`
	UpdatedAt   string   `json:"updated_at,omitempty"`
}

type PublicationOutcomeRecord struct {
	ID                       string `json:"id"`
	Status                   string `json:"status"`
	CandidateSHA             string `json:"candidate_sha,omitempty"`
	TargetRef                string `json:"target_ref,omitempty"`
	PRURL                    string `json:"pr_url,omitempty"`
	RecordedAt               string `json:"recorded_at,omitempty"`
	Source                   string `json:"source"`
	ApplicableToCurrentHead  bool   `json:"applicable_to_current_head"`
}

type CapsuleEvidenceInputs struct {
	IntendedImpact            []IntendedImpactClaim     `json:"intended_impact"`
	AffectedBehaviorContracts []AffectedContractRef     `json:"affected_behavior_contracts"`
	RequirementLinks          []RequirementLink         `json:"requirement_links"`
	ImplementationLinks       []ImplementationLink      `json:"implementation_links"`
	Provenance                CapsuleEvidenceProvenance `json:"provenance"`
	Uncertainty               []EvidenceUncertaintyItem `json:"uncertainty"`
	ProofJudgments            []ProofJudgment           `json:"proof_judgments"`
}

type IntendedImpactClaim struct {
	ClaimID                   string   `json:"claim_id"`
	CapsuleID                 string   `json:"capsule_id,omitempty"`
	IntentID                  string   `json:"intent_id,omitempty"`
	Statement                 string   `json:"statement"`
	Falsifier                 string   `json:"falsifier,omitempty"`
	Scope                     string   `json:"scope,omitempty"`
	RecordedStatus            string   `json:"recorded_status,omitempty"`
	Authority                 string   `json:"authority"`
	SourceRef                 string   `json:"source_ref"`
	IndependentCaptionSources []string `json:"independent_caption_sources"`
}

type AffectedContractRef struct {
	ContractID         string   `json:"contract_id"`
	Kind               string   `json:"kind"`
	PathOrRef          string   `json:"path_or_ref"`
	Title              string   `json:"title,omitempty"`
	ImpactBasis        string   `json:"impact_basis"`
	ModifiedInWorktree bool     `json:"modified_in_worktree"`
	SpecSHA256         string   `json:"spec_sha256,omitempty"`
	LinkedClaimIDs     []string `json:"linked_claim_ids,omitempty"`
	SourceRef          string   `json:"source_ref"`
}

type RequirementLink struct {
	LinkID              string `json:"link_id"`
	SourceID            string `json:"source_id"`
	TargetRequirementID string `json:"target_requirement_id"`
	RequirementKind     string `json:"requirement_kind"`
	Basis               string `json:"basis"`
	Resolved            bool   `json:"resolved"`
	SourceRef           string `json:"source_ref"`
}

type ImplementationLink struct {
	LinkID        string `json:"link_id"`
	SourceID      string `json:"source_id"`
	TargetPath    string `json:"target_path"`
	TargetKind    string `json:"target_kind"`
	FileSHA256    string `json:"file_sha256,omitempty"`
	WorktreeState string `json:"worktree_state,omitempty"`
	Basis         string `json:"basis"`
	SourceRef     string `json:"source_ref"`
}

type CapsuleEvidenceProvenance struct {
	Repository                string   `json:"repository"`
	RepositoryKey             string   `json:"repository_key,omitempty"`
	CheckoutID                string   `json:"checkout_id,omitempty"`
	WorktreeID                string   `json:"worktree_id,omitempty"`
	Branch                    string   `json:"branch,omitempty"`
	ObservedHeadCommit        string   `json:"observed_head_commit,omitempty"`
	ObservedHeadTree          string   `json:"observed_head_tree,omitempty"`
	PinnedBaselineRef         string   `json:"pinned_baseline_ref,omitempty"`
	PinnedBaselineCommit      string   `json:"pinned_baseline_commit,omitempty"`
	Watermark                 string   `json:"watermark"`
	ObservedAt                string   `json:"observed_at"`
	SourceCarriers            []string `json:"source_carriers"`
	LocalCloudIdentityBinding string   `json:"local_cloud_identity_binding,omitempty"`
	AtomicAcrossSources       bool     `json:"atomic_across_sources"`
}

type EvidenceUncertaintyItem struct {
	Code                    string   `json:"code"`
	Severity                string   `json:"severity"`
	Domain                  string   `json:"domain"`
	Message                 string   `json:"message"`
	AffectedIDs             []string `json:"affected_ids,omitempty"`
	MissingOrPartialSources []string `json:"missing_or_partial_sources,omitempty"`
}

type ProofJudgment struct {
	JudgmentID                 string `json:"judgment_id"`
	SubjectRef                 string `json:"subject_ref"`
	ReceiptID                  string `json:"receipt_id,omitempty"`
	Verdict                    string `json:"verdict"`
	RecordedStatus             string `json:"recorded_status,omitempty"`
	CandidateSHA               string `json:"candidate_sha,omitempty"`
	TreeSHA                    string `json:"tree_sha,omitempty"`
	ObservedHeadSHA            string `json:"observed_head_sha,omitempty"`
	WorktreeDirty              bool   `json:"worktree_dirty"`
	HistoricalVsCurrent        string `json:"historical_vs_current"`
	CanCertifyCurrentWorkspace bool   `json:"can_certify_current_workspace"`
	Reason                     string `json:"reason"`
	SourceRef                  string `json:"source_ref"`
}

func (e *DecapodAdapterEvidence) EnsureNonNilSlices() {
	if e.Source.TableCoverage == nil {
		e.Source.TableCoverage = []TableCoverageStatus{}
	}
	if e.Source.ArtifactCoverage == nil {
		e.Source.ArtifactCoverage = []ArtifactCoverageStatus{}
	}
	if e.Source.TypedErrors == nil {
		e.Source.TypedErrors = []AdapterTypedError{}
	}
	if e.Source.ExcludedSensitivePaths == nil {
		e.Source.ExcludedSensitivePaths = []string{}
	}
	if e.Workspace.Files == nil {
		e.Workspace.Files = []WorkspaceFileDigest{}
	}
	if e.Inputs.HumanIntents == nil {
		e.Inputs.HumanIntents = []HumanIntentRecord{}
	}
	if e.Inputs.LivingSpecs == nil {
		e.Inputs.LivingSpecs = []LivingSpecRecord{}
	}
	if e.Inputs.Objectives == nil {
		e.Inputs.Objectives = []ObjectiveRecord{}
	}
	if e.Inputs.ContextConsultations == nil {
		e.Inputs.ContextConsultations = []ContextConsultationRecord{}
	}
	if e.Inputs.Custody == nil {
		e.Inputs.Custody = []CustodyLeaseRecord{}
	}
	if e.Inputs.RecordedChanges == nil {
		e.Inputs.RecordedChanges = []RecordedChangeRecord{}
	}
	if e.Inputs.CodeContractRefs == nil {
		e.Inputs.CodeContractRefs = []CodeContractReference{}
	}
	if e.Inputs.ValidationPlans == nil {
		e.Inputs.ValidationPlans = []ValidationPlanRecord{}
	}
	if e.Inputs.VerificationReceipts == nil {
		e.Inputs.VerificationReceipts = []VerificationReceiptRecord{}
	}
	if e.Inputs.PRPlans == nil {
		e.Inputs.PRPlans = []PRPlanRecord{}
	}
	if e.Inputs.PublicationOutcomes == nil {
		e.Inputs.PublicationOutcomes = []PublicationOutcomeRecord{}
	}
	if e.CapsuleInputs.IntendedImpact == nil {
		e.CapsuleInputs.IntendedImpact = []IntendedImpactClaim{}
	}
	if e.CapsuleInputs.AffectedBehaviorContracts == nil {
		e.CapsuleInputs.AffectedBehaviorContracts = []AffectedContractRef{}
	}
	if e.CapsuleInputs.RequirementLinks == nil {
		e.CapsuleInputs.RequirementLinks = []RequirementLink{}
	}
	if e.CapsuleInputs.ImplementationLinks == nil {
		e.CapsuleInputs.ImplementationLinks = []ImplementationLink{}
	}
	if e.CapsuleInputs.Provenance.SourceCarriers == nil {
		e.CapsuleInputs.Provenance.SourceCarriers = []string{}
	}
	if e.CapsuleInputs.Uncertainty == nil {
		e.CapsuleInputs.Uncertainty = []EvidenceUncertaintyItem{}
	}
	if e.CapsuleInputs.ProofJudgments == nil {
		e.CapsuleInputs.ProofJudgments = []ProofJudgment{}
	}
}

func FixtureDecapodAdapterEvidence() DecapodAdapterEvidence {
	ts := time.Date(2026, 12, 10, 12, 0, 0, 0, time.UTC).Format(time.RFC3339)
	const (
		fixtureBaseCommit = "1111111111111111111111111111111111111111"
		fixtureBaseTree   = "2222222222222222222222222222222222222222"
		fixtureHeadCommit = "3333333333333333333333333333333333333333"
		fixtureHeadTree   = "4444444444444444444444444444444444444444"
	)
	ev := DecapodAdapterEvidence{
		SchemaVersion: DecapodAdapterEvidenceSchema,
		GeneratedAt:   ts,
		Authority:     DefaultAuthorityBoundary(),
		Source: AdapterSourceIdentity{
			Mode:                "fixture",
			Repository:          "DecapodLabs/darkmatter-fixture",
			RepositoryKey:       "DecapodLabs/darkmatter-fixture",
			CheckoutID:          "fixture-checkout-0001",
			WorktreeID:          "fixture-wt-0001",
			IsLinkedWorktree:    true,
			Branch:              "agent/fixture/todo_fixture_01-capsule-evidence",
			HeadCommit:          fixtureHeadCommit,
			HeadTree:            fixtureHeadTree,
			PinnedBaseline: &PinnedBaselineRef{
				Ref:         "origin/main",
				CommitSHA:   fixtureBaseCommit,
				TreeSHA:     fixtureBaseTree,
				Source:      "governance_json",
				MatchesHead: false,
			},
			ObservedAt:          ts,
			Watermark:           "fixture-adapter-evidence-v1",
			LatestEventSeq:      12,
			Freshness:           "fixture",
			SourceQuality:       "complete",
			SchemaCompatibility: "compatible",
			ReadOnly:            true,
			Notice:              "Built-in deterministic fixture evidence; no live repository or SQLite database was inspected.",
			TableCoverage: []TableCoverageStatus{
				{Table: "tasks", Status: "observed", RowCount: 1},
				{Table: "authoring_bindings", Status: "observed", RowCount: 1},
				{Table: "claims", Status: "observed", RowCount: 1},
				{Table: "task_verification", Status: "missing", RowCount: 0, Detail: "fixture omits task_verification to demonstrate explicit missing-proof handling"},
			},
			ArtifactCoverage: []ArtifactCoverageStatus{
				{Path: ".decapod/governance.json", Kind: "governance_journal", Status: "observed"},
				{Path: ".decapod/managed/specs/INTERFACES.md", Kind: "living_spec", Status: "observed"},
			},
			TypedErrors: []AdapterTypedError{},
			ExcludedSensitivePaths: []string{
				"<user_config_or_state>/cloud-sessions",
				".decapod/data/workspace-leases/*.lock",
				"<user_config_or_state>/cloud-custody",
			},
		},
		Workspace: LiveWorkspaceSnapshot{
			Available:        true,
			WorktreeIdentity: "fixture-wt-0001",
			Branch:           "agent/fixture/todo_fixture_01-capsule-evidence",
			HeadCommit:       fixtureHeadCommit,
			HeadTree:         fixtureHeadTree,
			Dirty:            true,
			StagedCount:      1,
			UnstagedCount:    1,
			UntrackedCount:   0,
			TotalEntries:     2,
			MaxEntries:       256,
			Files: []WorkspaceFileDigest{
				{
					Path:           "internal/snapshot/capsule_evidence.go",
					State:          "staged",
					IndexStatus:    "A",
					WorktreeStatus: " ",
					SizeBytes:      1024,
					SHA256:         "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa",
					DigestStatus:   "computed",
				},
				{
					Path:           ".decapod/managed/specs/INTERFACES.md",
					State:          "unstaged",
					IndexStatus:    " ",
					WorktreeStatus: "M",
					SizeBytes:      2048,
					SHA256:         "bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb",
					DigestStatus:   "computed",
				},
			},
		},
		Inputs: CanonicalDecapodInputs{
			HumanIntents: []HumanIntentRecord{
				{
					ID:            "intent:fixture-capsule-adapter",
					RawIntent:     "Expose read-only Decapod live workspace and Evolution Capsule evidence.",
					RefinedIntent: "Project live worktree digests and canonical Decapod records without mutating state or inventing proof.",
					Status:        "refined",
					SourceRef:     ".decapod/governance.json",
					RecordTime:    ts,
					Authority:     "authored_input",
				},
			},
			LivingSpecs: []LivingSpecRecord{
				{
					Name:                    "INTERFACES.md",
					Path:                    ".decapod/managed/specs/INTERFACES.md",
					SHA256:                  "bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb",
					SizeBytes:               2048,
					HasGeneratedAttestation: true,
					ModifiedInWorktree:      true,
					WorktreeState:           "unstaged",
				},
			},
			Objectives: []ObjectiveRecord{
				{
					ID:                "todo_fixture_01",
					Kind:              "task",
					Title:             "Deliver read-only adapter evidence contract",
					Status:            "in_progress",
					Priority:          "high",
					IntentAnchor:      "intent:fixture-capsule-adapter",
					Owner:             "fixture-agent",
					AssignedTo:        "fixture-agent",
					Component:         "internal/sqliteadapter",
					VerificationState: "unverified",
					CASRevision:       2,
					UpdatedAt:         ts,
					SourceTable:       "tasks",
				},
			},
			Custody: []CustodyLeaseRecord{
				{
					RecordID:            "fixture-wt-0001",
					RecordKind:          "authoring_binding",
					WorktreeID:          "fixture-wt-0001",
					TaskID:              "todo_fixture_01",
					AgentID:             "fixture-agent",
					Branch:              "agent/fixture/todo_fixture_01-capsule-evidence",
					CustodyState:        "matching_lease",
					LeaseGeneration:     2,
					TaskLeaseGeneration: 2,
					TaskLeaseLifecycle:  "claimed",
					UpdatedAt:           ts,
				},
			},
			ValidationPlans: []ValidationPlanRecord{
				{
					ID:          "plan:go-test",
					ProfileID:   "repo.pr-readiness.v1",
					CommandName: "go-test",
					Description: "Full Go unit and integration test suite",
					Required:    true,
					Source:      ".decapod/config.toml",
				},
			},
			VerificationReceipts: []VerificationReceiptRecord{
				{
					ID:              "claim:fixture-readonly",
					Kind:            "claim",
					SubjectRef:      "todo_fixture_01",
					AssuranceClass:  "invariant",
					RecordedStatus:  "open",
					ObservedHeadSHA: fixtureHeadCommit,
					Applicability:   "claim_only",
					CanonicalBound:  false,
					Summary:         "Adapter performs zero writes and preserves missing verification receipt.",
					RecordTime:      ts,
					Source:          "sqlite:claims",
				},
			},
			PRPlans: []PRPlanRecord{
				{
					ChangeID:    "change_fixture_01",
					Title:       "Decapod read-only adapter fixture",
					State:       "APPROVED",
					TargetBase:  "origin/main",
					BaseCommit:  fixtureBaseCommit,
					Destination: "pull request",
					TodoIDs:     []string{"todo_fixture_01"},
					ProofHooks:  []string{"decapod validate"},
					UpdatedAt:   ts,
				},
			},
		},
		CapsuleInputs: CapsuleEvidenceInputs{
			IntendedImpact: []IntendedImpactClaim{
				{
					ClaimID:                   "claim:fixture-readonly",
					IntentID:                  "intent:fixture-capsule-adapter",
					Statement:                 "Adapter performs zero writes and preserves missing verification receipt.",
					RecordedStatus:            "open",
					Authority:                 "assertion",
					SourceRef:                 "sqlite:claims",
					IndependentCaptionSources: []string{".decapod/governance.json", "sqlite:claims"},
				},
			},
			AffectedBehaviorContracts: []AffectedContractRef{
				{
					ContractID:         "spec:INTERFACES.md",
					Kind:               "living_spec",
					PathOrRef:          ".decapod/managed/specs/INTERFACES.md",
					Title:              "INTERFACES.md",
					ImpactBasis:        "worktree_modified",
					ModifiedInWorktree: true,
					SpecSHA256:         "bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb",
					SourceRef:          ".decapod/managed/specs/INTERFACES.md",
				},
			},
			RequirementLinks: []RequirementLink{
				{
					LinkID:              "req:todo_fixture_01->intent:fixture-capsule-adapter",
					SourceID:            "todo_fixture_01",
					TargetRequirementID: "intent:fixture-capsule-adapter",
					RequirementKind:     "intent",
					Basis:               "explicit_fk",
					Resolved:            true,
					SourceRef:           "sqlite:tasks",
				},
			},
			ImplementationLinks: []ImplementationLink{
				{
					LinkID:        "impl:worktree:internal/snapshot/capsule_evidence.go",
					SourceID:      "todo_fixture_01",
					TargetPath:    "internal/snapshot/capsule_evidence.go",
					TargetKind:    "worktree_file",
					FileSHA256:    "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa",
					WorktreeState: "staged",
					Basis:         "live_worktree_observation",
					SourceRef:     "git:worktree_status",
				},
			},
			Provenance: CapsuleEvidenceProvenance{
				Repository:           "DecapodLabs/darkmatter-fixture",
				RepositoryKey:        "DecapodLabs/darkmatter-fixture",
				CheckoutID:           "fixture-checkout-0001",
				WorktreeID:           "fixture-wt-0001",
				Branch:               "agent/fixture/todo_fixture_01-capsule-evidence",
				ObservedHeadCommit:   fixtureHeadCommit,
				ObservedHeadTree:     fixtureHeadTree,
				PinnedBaselineRef:    "origin/main",
				PinnedBaselineCommit: fixtureBaseCommit,
				Watermark:            "fixture-adapter-evidence-v1",
				ObservedAt:           ts,
				SourceCarriers:       []string{"fixture"},
				AtomicAcrossSources:  false,
			},
			Uncertainty: []EvidenceUncertaintyItem{
				{
					Code:                    "MISSING_SQLITE_TABLE",
					Severity:                "warning",
					Domain:                  "verification_receipts",
					Message:                 "Fixture omits task_verification table; verification receipt remains absent.",
					MissingOrPartialSources: []string{"sqlite:task_verification"},
				},
				{
					Code:     "LIVE_WORKTREE_DIRTY",
					Severity: "info",
					Domain:   "live_workspace",
					Message:  "Uncommitted staged/unstaged edits exist in the live worktree and cannot be certified by a commit-only receipt.",
				},
			},
			ProofJudgments: []ProofJudgment{
				{
					JudgmentID:                 "judgment:claim:fixture-readonly",
					SubjectRef:                 "todo_fixture_01",
					ReceiptID:                  "claim:fixture-readonly",
					Verdict:                    "unverified_claim_only",
					RecordedStatus:             "open",
					ObservedHeadSHA:            fixtureHeadCommit,
					WorktreeDirty:              true,
					HistoricalVsCurrent:        "unbound",
					CanCertifyCurrentWorkspace: false,
					Reason:                     "Claim record lacks a canonical candidate-bound verification receipt.",
					SourceRef:                  "sqlite:claims",
				},
			},
		},
	}
	ev.EnsureNonNilSlices()
	return ev
}
