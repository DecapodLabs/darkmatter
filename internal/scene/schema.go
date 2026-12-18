package scene

import (
	"fmt"
	"strings"

	"github.com/DecapodLabs/darkmatter/internal/snapshot"
)

const (
	SceneSchemaVersion     = "darkmatter.scene.v1"
	PreviewSchemaVersion   = "darkmatter.intervention_preview.v1"
	LayoutVersion          = "morphogenesis.coord.v1"
	LogicalContractRelease = "0.181.1"
	LogicalContractABI     = "decapod.logical_storage_abi.v1"
	LogicalContractDigest  = "sha256:59dcdc16cf4e32ce59318d89c267642e165a24bae7d54028be1ad7e3568c2dcd"
)

type AuthorityClass string

const (
	AuthorityAuthoritativeOperational AuthorityClass = "authoritative_operational"
	AuthorityImmutableHistory         AuthorityClass = "immutable_history"
	AuthorityAuthoredInput            AuthorityClass = "authored_input"
	AuthorityAssertion                AuthorityClass = "assertion"
	AuthorityAdvisoryKnowledge        AuthorityClass = "advisory_knowledge"
	AuthorityDerivedCache             AuthorityClass = "derived_cache"
	AuthorityArtifactRef              AuthorityClass = "artifact_ref"
	AuthorityServiceMetadata          AuthorityClass = "service_metadata"
)

type RelationshipBasis string

const (
	BasisExplicitFK           RelationshipBasis = "explicit_fk"
	BasisValidatedRef         RelationshipBasis = "validated_ref"
	BasisRecordedAssertion    RelationshipBasis = "recorded_assertion"
	BasisInferredRef          RelationshipBasis = "inferred_ref"
	BasisPotentialConsequence RelationshipBasis = "potential_consequence"
	BasisWitnessedEffect      RelationshipBasis = "witnessed_effect"
)

type CoverageState string

const (
	CoverageObserved    CoverageState = "observed"
	CoveragePartial     CoverageState = "partial"
	CoverageTruncated   CoverageState = "truncated"
	CoverageStale       CoverageState = "stale"
	CoverageMissing     CoverageState = "missing"
	CoverageUnsupported CoverageState = "unsupported"
	CoverageDenied      CoverageState = "denied"
	CoverageExcluded    CoverageState = "excluded"
)

type MorphogenesisStratum string

const (
	StratumSeed         MorphogenesisStratum = "seed"
	StratumRoot         MorphogenesisStratum = "root"
	StratumGrowth       MorphogenesisStratum = "growth"
	StratumLivingObject MorphogenesisStratum = "living_object"
)

type LogicalTableSpec struct {
	Table       string
	Authority   AuthorityClass
	Mode        string
	Description string
}

var LogicalStorageTableInventory = []LogicalTableSpec{

	{Table: "repository_scope", Authority: AuthorityServiceMetadata, Mode: "metadata_observed", Description: "Repository and tenant scope binding"},
	{Table: "tasks", Authority: AuthorityAuthoritativeOperational, Mode: "projected", Description: "Primary task operational state, CAS revision, and primary custody"},
	{Table: "task_dependencies", Authority: AuthorityAuthoritativeOperational, Mode: "projected", Description: "Resolved FK task dependency graph"},
	{Table: "task_owners", Authority: AuthorityAuthoritativeOperational, Mode: "projected", Description: "Secondary and co-owner task claim rows (never promoted to primary custody)"},
	{Table: "task_verification", Authority: AuthorityArtifactRef, Mode: "projected", Description: "Candidate-bound verification artifacts and policy"},
	{Table: "authoring_bindings", Authority: AuthorityAuthoritativeOperational, Mode: "projected", Description: "Active and historical worktree custody bindings with lease fence"},
	{Table: "agents", Authority: AuthorityAuthoritativeOperational, Mode: "projected", Description: "Registered agent trust levels and operational status"},
	{Table: "risk_zones", Authority: AuthorityAuthoritativeOperational, Mode: "projected", Description: "Enforced repository risk zones and approval policy"},
	{Table: "obligations", Authority: AuthorityAuthoritativeOperational, Mode: "projected", Description: "Governed intent obligations bound to state_commit_root"},
	{Table: "obligation_edges", Authority: AuthorityAuthoritativeOperational, Mode: "projected", Description: "Directed obligation dependency edges"},
	{Table: "approvals", Authority: AuthorityAuthoritativeOperational, Mode: "projected", Description: "Action-scoped approval receipts (distinct from delivery proof)"},

	{Table: "events", Authority: AuthorityImmutableHistory, Mode: "projected", Description: "Stream-local append-only event log ordered by (seq, event_id)"},
	{Table: "claims", Authority: AuthorityAssertion, Mode: "projected", Description: "Recorded falsifiable claims and provenance"},
	{Table: "proof_events", Authority: AuthorityImmutableHistory, Mode: "projected", Description: "Recorded proof execution events per claim"},
	{Table: "sessions", Authority: AuthorityImmutableHistory, Mode: "projected", Description: "Decision tree sessions (strictly disjoint from workspaces and auth sessions)"},
	{Table: "decisions", Authority: AuthorityImmutableHistory, Mode: "projected", Description: "Recorded human/delegated architectural decisions and rationale"},
	{Table: "request_dedupe", Authority: AuthorityImmutableHistory, Mode: "projected", Description: "Action execution witnesses, admission decisions, and reconcile receipts"},

	{Table: "health_cache", Authority: AuthorityDerivedCache, Mode: "projected", Description: "Derived claim health cache (non-authoritative; checked for staleness)"},
	{Table: "nodes", Authority: AuthorityAdvisoryKnowledge, Mode: "projected", Description: "Advisory federation knowledge nodes"},
	{Table: "node_edges", Authority: AuthorityAdvisoryKnowledge, Mode: "projected", Description: "Advisory federation knowledge edges"},
	{Table: "knowledge", Authority: AuthorityAdvisoryKnowledge, Mode: "projected", Description: "Advisory knowledge records and supersession links"},

	{Table: "task_events", Authority: AuthorityImmutableHistory, Mode: "metadata_observed", Description: "Legacy task event projection"},
	{Table: "task_tags", Authority: AuthorityAuthoredInput, Mode: "metadata_observed", Description: "Normalized task tag associations"},
	{Table: "task_comments", Authority: AuthorityAuthoredInput, Mode: "metadata_observed", Description: "Recorded task commentary"},
	{Table: "task_leases", Authority: AuthorityAuthoritativeOperational, Mode: "metadata_observed", Description: "Task lease history and expiration records"},
	{Table: "agent_heartbeats", Authority: AuthorityServiceMetadata, Mode: "metadata_observed", Description: "Agent liveness heartbeat metadata"},
	{Table: "agent_capabilities", Authority: AuthorityServiceMetadata, Mode: "metadata_observed", Description: "Declared agent capability records"},
	{Table: "approval_rules", Authority: AuthorityAuthoredInput, Mode: "metadata_observed", Description: "Policy approval rule definitions"},
	{Table: "obligation_proofs", Authority: AuthorityArtifactRef, Mode: "metadata_observed", Description: "Obligation proof attachment records"},
	{Table: "decision_options", Authority: AuthorityImmutableHistory, Mode: "metadata_observed", Description: "Decision tree option metadata"},
	{Table: "knowledge_links", Authority: AuthorityAdvisoryKnowledge, Mode: "metadata_observed", Description: "Advisory knowledge cross-links"},
	{Table: "context_capsules", Authority: AuthorityDerivedCache, Mode: "metadata_observed", Description: "Derived context capsule projections"},
	{Table: "policy_rules", Authority: AuthorityAuthoredInput, Mode: "metadata_observed", Description: "Governance policy rules table"},
	{Table: "schema_migrations", Authority: AuthorityServiceMetadata, Mode: "metadata_observed", Description: "SQLite schema migration ledger"},
	{Table: "audit_log", Authority: AuthorityImmutableHistory, Mode: "metadata_observed", Description: "Local governance audit ledger"},
	{Table: "workspace_leases", Authority: AuthorityServiceMetadata, Mode: "excluded_sensitive", Description: "Machine-local ephemeral workspace lock/lease coordination excluded from portable scene"},
}

type RecordKey struct {
	Kind      string `json:"kind"`
	RepoScope string `json:"repo_scope"`
	ID        string `json:"id"`
}

func (k RecordKey) CanonicalID() string {
	return fmt.Sprintf("%s::%s::%s", strings.TrimSpace(k.RepoScope), strings.TrimSpace(k.Kind), strings.TrimSpace(k.ID))
}

type SubjectRef struct {
	RepoScope     string         `json:"repo_scope"`
	TenantScope   string         `json:"tenant_scope,omitempty"`
	EntityKind    string         `json:"entity_kind"`
	EntityID      string         `json:"entity_id"`
	CanonicalID   string         `json:"canonical_id"`
	Revision      string         `json:"revision"`
	Provenance    ProvenanceRef  `json:"provenance"`
	Freshness     CoverageState  `json:"freshness"`
	ObservedAt    string         `json:"observed_at"`
	Authority     AuthorityClass `json:"authority"`
	SelectionOnly bool           `json:"selection_only"`
}

type LogicalContractRef struct {
	Release         string `json:"release"`
	ABIVersion      string `json:"abi_version"`
	InventoryDigest string `json:"inventory_digest"`
	TableCount      int    `json:"table_count"`
}

type CoordinatePolicy struct {
	LayoutVersion               string `json:"layout_version"`
	CrossStreamSeqComparable    bool   `json:"cross_stream_seq_comparable"`
	CrossRepoAutoLinkForbidden  bool   `json:"cross_repo_auto_link_forbidden"`
	CrossNamespaceLinkForbidden bool   `json:"cross_namespace_link_forbidden"`
	WallClockAuthoritative      bool   `json:"wall_clock_authoritative"`
	NewGraphDBIntroduced        bool   `json:"new_graph_db_introduced"`
}

type ObservationSource struct {
	Mode              string        `json:"mode"`
	SnapshotID        string        `json:"snapshot_id,omitempty"`
	RepoScope         string        `json:"repo_scope"`
	TenantScope       string        `json:"tenant_scope,omitempty"`
	RepositoryName    string        `json:"repository_name"`
	Branch            string        `json:"branch,omitempty"`
	ObservedHeadSHA   string        `json:"observed_head_sha,omitempty"`
	ReadOnly          bool          `json:"read_only"`
	Coverage          CoverageState `json:"coverage"`
	Notice            string        `json:"notice,omitempty"`
	ExcludedResources []string      `json:"excluded_resources,omitempty"`
}

type CollectionCoverage struct {
	Table        string        `json:"table"`
	RepoScope    string        `json:"repo_scope"`
	Coverage     CoverageState `json:"coverage"`
	TotalRows    int64         `json:"total_rows"`
	ReturnedRows int           `json:"returned_rows"`
	Limit        int           `json:"limit"`
	Offset       int           `json:"offset"`
	Truncated    bool          `json:"truncated"`
	NextCursor   string        `json:"next_cursor,omitempty"`
	Notice       string        `json:"notice,omitempty"`
}

type EventStreamMeta struct {
	RepoScope        string        `json:"repo_scope"`
	Stream           string        `json:"stream"`
	MinSeq           int64         `json:"min_seq"`
	MaxSeq           int64         `json:"max_seq"`
	TotalEvents      int64         `json:"total_events"`
	ReturnedEvents   int           `json:"returned_events"`
	Truncated        bool          `json:"truncated"`
	NextCursor       string        `json:"next_cursor,omitempty"`
	Coverage         CoverageState `json:"coverage"`
	OutOfOrderClocks bool          `json:"out_of_order_clocks"`
	GappedRowIDs     bool          `json:"gapped_rowids"`
}

type ProvenanceRef struct {
	Carrier           string `json:"carrier"`
	SourceLocation    string `json:"source_location"`
	PrimaryKey        string `json:"primary_key,omitempty"`
	LegacyMissingProv bool   `json:"legacy_missing_provenance,omitempty"`
}

type EntityCoordinates struct {
	LayoutVersion string  `json:"layout_version"`
	X             float64 `json:"x"`
	Y             float64 `json:"y"`
	Z             float64 `json:"z"`
	Radius        float64 `json:"radius"`
	StratumIndex  int     `json:"stratum_index"`
}

type CandidateBinding struct {
	CandidateSHA       string `json:"candidate_sha,omitempty"`
	ObservedHeadSHA    string `json:"observed_head_sha,omitempty"`
	TreeSHA            string `json:"tree_sha,omitempty"`
	ObservedTreeSHA    string `json:"observed_tree_sha,omitempty"`
	BaseSHA            string `json:"base_sha,omitempty"`
	PolicyRevision     string `json:"policy_revision,omitempty"`
	IntentRevision     string `json:"intent_revision,omitempty"`
	ObligationRevision string `json:"obligation_revision,omitempty"`
	CustodyGrantID     string `json:"custody_grant_id,omitempty"`
	CustodyState       string `json:"custody_state,omitempty"`
	RepoScope          string `json:"repo_scope,omitempty"`
	TaskID             string `json:"task_id,omitempty"`
	ReceiptID          string `json:"receipt_id,omitempty"`
	TaskRevision       *int64 `json:"task_revision,omitempty"`
	LeaseGeneration    *int64 `json:"lease_generation,omitempty"`
	BindingSource      string `json:"binding_source"`
	Disposition        string `json:"disposition,omitempty"`
	MatchesHeadSHA     *bool  `json:"matches_head_sha,omitempty"`
	TreeMismatch       bool   `json:"tree_mismatch,omitempty"`
	BaseMismatch       bool   `json:"base_mismatch,omitempty"`
	PolicyMismatch     bool   `json:"policy_mismatch,omitempty"`
	RepoMismatch       bool   `json:"repo_mismatch,omitempty"`
	TaskMismatch       bool   `json:"task_mismatch,omitempty"`
	RevisionMismatch   bool   `json:"revision_mismatch,omitempty"`
	LeaseMismatch      bool   `json:"lease_mismatch,omitempty"`
	CustodyRetired     bool   `json:"custody_retired,omitempty"`
	SyntheticReceipt   bool   `json:"synthetic_receipt,omitempty"`
}

type TaskOwnerRef struct {
	OwnerRowID string `json:"owner_row_id"`
	AgentID    string `json:"agent_id"`
	ClaimType  string `json:"claim_type"`
	ClaimedAt  string `json:"claimed_at,omitempty"`
}

type TaskCustodyDetails struct {
	PrimaryCustody                 string         `json:"primary_custody"`
	AuthoredOwner                  string         `json:"authored_owner,omitempty"`
	SecondaryOwners                []TaskOwnerRef `json:"secondary_owners,omitempty"`
	ResolvedDependencies           []string       `json:"resolved_dependencies,omitempty"`
	UnresolvedAuthoredDependencies []string       `json:"unresolved_authored_dependencies,omitempty"`
	LeaseLifecycle                 string         `json:"lease_lifecycle,omitempty"`
	LeaseExpiresAt                 string         `json:"lease_expires_at,omitempty"`
	IntentAnchor                   string         `json:"intent_anchor,omitempty"`
}

type SceneEntity struct {
	Key              RecordKey            `json:"key"`
	CanonicalID      string               `json:"canonical_id"`
	Label            string               `json:"label"`
	Subtitle         string               `json:"subtitle,omitempty"`
	Stratum          MorphogenesisStratum `json:"stratum"`
	Authority        AuthorityClass       `json:"authority"`
	Coverage         CoverageState        `json:"coverage"`
	EpistemicState   string               `json:"epistemic_state"`
	EpistemicFlags   []string             `json:"epistemic_flags,omitempty"`
	Provenance       ProvenanceRef        `json:"provenance"`
	Coordinates      EntityCoordinates    `json:"coordinates"`
	Revision         *int64               `json:"revision,omitempty"`
	LeaseGeneration  *int64               `json:"lease_generation,omitempty"`
	CandidateBinding *CandidateBinding    `json:"candidate_binding,omitempty"`
	TaskCustody      *TaskCustodyDetails  `json:"task_custody,omitempty"`
	InCycle          bool                 `json:"in_cycle,omitempty"`
	CycleIDs         []string             `json:"cycle_ids,omitempty"`
	CreatedAt        string               `json:"created_at,omitempty"`
	UpdatedAt        string               `json:"updated_at,omitempty"`
	Fields           map[string]any       `json:"fields,omitempty"`
}

type SceneEdge struct {
	EdgeID          string            `json:"edge_id"`
	FromCanonicalID string            `json:"from_canonical_id"`
	ToCanonicalID   string            `json:"to_canonical_id"`
	FromKey         RecordKey         `json:"from_key"`
	ToKey           RecordKey         `json:"to_key"`
	EdgeKind        string            `json:"edge_kind"`
	Basis           RelationshipBasis `json:"basis"`
	Authority       AuthorityClass    `json:"authority"`
	Resolved        bool              `json:"resolved"`
	InCycle         bool              `json:"in_cycle,omitempty"`
	CycleID         string            `json:"cycle_id,omitempty"`
	EpistemicFlags  []string          `json:"epistemic_flags,omitempty"`
	EvidenceRefs    []string          `json:"evidence_refs,omitempty"`
	Metadata        map[string]any    `json:"metadata,omitempty"`
}

type EventRecord struct {
	Key              RecordKey      `json:"key"`
	CanonicalID      string         `json:"canonical_id"`
	RepoScope        string         `json:"repo_scope"`
	Stream           string         `json:"stream"`
	Seq              int64          `json:"seq"`
	EventID          string         `json:"event_id"`
	TS               string         `json:"ts,omitempty"`
	SubjectKind      string         `json:"subject_kind,omitempty"`
	SubjectID        string         `json:"subject_id,omitempty"`
	EventType        string         `json:"event_type"`
	Actor            string         `json:"actor,omitempty"`
	Authority        AuthorityClass `json:"authority"`
	ClockSkewWarning bool           `json:"clock_skew_warning,omitempty"`
	OrphanedSubject  bool           `json:"orphaned_subject,omitempty"`
	Payload          map[string]any `json:"payload,omitempty"`
}

type GraphCycle struct {
	CycleID            string         `json:"cycle_id"`
	RepoScope          string         `json:"repo_scope"`
	Domain             string         `json:"domain"`
	Authority          AuthorityClass `json:"authority"`
	MemberCanonicalIDs []string       `json:"member_canonical_ids"`
	EdgeIDs            []string       `json:"edge_ids"`
}

type SceneFinding struct {
	FindingID        string         `json:"finding_id"`
	RepoScope        string         `json:"repo_scope"`
	Kind             string         `json:"kind"`
	Severity         string         `json:"severity"`
	Authority        AuthorityClass `json:"authority"`
	Title            string         `json:"title"`
	Detail           string         `json:"detail"`
	AffectedEntities []string       `json:"affected_entities,omitempty"`
	AffectedEdges    []string       `json:"affected_edges,omitempty"`
	EvidenceRefs     []string       `json:"evidence_refs,omitempty"`
}

type NonDBArtifact struct {
	ArtifactID     string         `json:"artifact_id"`
	RepoScope      string         `json:"repo_scope"`
	Path           string         `json:"path"`
	Carrier        string         `json:"carrier"`
	Authority      AuthorityClass `json:"authority"`
	Coverage       CoverageState  `json:"coverage"`
	CandidateSHA   string         `json:"candidate_sha,omitempty"`
	TreeSHA        string         `json:"tree_sha,omitempty"`
	BaseSHA        string         `json:"base_sha,omitempty"`
	ValidationRefs []string       `json:"validation_refs,omitempty"`
	Summary        string         `json:"summary,omitempty"`
	Metadata       map[string]any `json:"metadata,omitempty"`
}

type DerivedAggregate struct {
	AggregateID        string               `json:"aggregate_id"`
	RepoScope          string               `json:"repo_scope"`
	Resolution         string               `json:"resolution"`
	GroupKey           string               `json:"group_key"`
	Label              string               `json:"label"`
	Stratum            MorphogenesisStratum `json:"stratum"`
	Authority          AuthorityClass       `json:"authority"`
	IsDerivedAggregate bool                 `json:"is_derived_aggregate"`
	Disclaimer         string               `json:"disclaimer"`
	MemberCount        int                  `json:"member_count"`
	MemberCanonicalIDs []string             `json:"member_canonical_ids"`
	AnomalyCount       int                  `json:"anomaly_count"`
	BoundsMin          [3]float64           `json:"bounds_min"`
	BoundsMax          [3]float64           `json:"bounds_max"`
	Center             [3]float64           `json:"center"`
}

type Scene struct {
	SchemaVersion     string               `json:"schema_version"`
	GeneratedAt       string               `json:"generated_at"`
	ObservedAt        string               `json:"observed_at"`
	LogicalContract   LogicalContractRef   `json:"logical_contract"`
	CoordinatePolicy  CoordinatePolicy     `json:"coordinate_policy"`
	Source            ObservationSource    `json:"source"`
	Collections       []CollectionCoverage `json:"collections"`
	EventStreams      []EventStreamMeta    `json:"event_streams"`
	Entities          []SceneEntity        `json:"entities"`
	Edges             []SceneEdge          `json:"edges"`
	Events            []EventRecord        `json:"events"`
	Cycles            []GraphCycle         `json:"cycles"`
	Findings          []SceneFinding       `json:"findings"`
	NonDBArtifacts          []NonDBArtifact                         `json:"non_db_artifacts"`
	DerivedAggregates       []DerivedAggregate                      `json:"derived_aggregates"`
	ValidationConstellation *snapshot.ValidationConstellation       `json:"validation_constellation,omitempty"`
	ProspectiveDelivery     *snapshot.ProspectiveDeliveryProjection `json:"prospective_delivery,omitempty"`
	CapsuleCaptions         []snapshot.CapsuleCaption               `json:"capsule_captions,omitempty"`
	IntentCoverage          *snapshot.IntentCoverageProjection      `json:"intent_coverage,omitempty"`
	EvolutionCapsules       *snapshot.EvolutionCapsuleProjection    `json:"evolution_capsules,omitempty"`
	CockpitOverview         *snapshot.CockpitOverview               `json:"cockpit_overview,omitempty"`
	EvolutionMap            *snapshot.EvolutionMapProjection        `json:"evolution_map,omitempty"`
}

type UnknownDisclosure struct {
	UnknownID   string        `json:"unknown_id"`
	Kind        string        `json:"kind"`
	Coverage    CoverageState `json:"coverage"`
	Description string        `json:"description"`
	AffectedIDs []string      `json:"affected_ids,omitempty"`
}

type InterventionRequest struct {
	CanonicalID       string
	RepoScope         string
	TenantScope       string
	EntityKind        string
	EntityID          string
	ExpectedRevision  string
	ProposedIntent    string
	AllowedRepos      []string
	KernelSupervisory *SupervisoryReentryProjection
}

type InterventionScope struct {
	RepoScope       string        `json:"repo_scope"`
	TenantScope     string        `json:"tenant_scope,omitempty"`
	RepositoryName  string        `json:"repository_name"`
	Branch          string        `json:"branch,omitempty"`
	ObservedHeadSHA string        `json:"observed_head_sha,omitempty"`
	Freshness       CoverageState `json:"freshness"`
	ObservedAt      string        `json:"observed_at"`
}

type ApplicableAuthority struct {
	SubjectAuthority       AuthorityClass `json:"subject_authority"`
	SelectionIsContextOnly bool           `json:"selection_is_context_only"`
	AuthorizedToPreview    bool           `json:"authorized_to_preview"`
	FreshIntentRequired    bool           `json:"fresh_intent_required"`
	GovernedExecutionPath  string         `json:"governed_execution_path"`
	DenialReason           string         `json:"denial_reason,omitempty"`
}

type ConsequenceItem struct {
	Kind         string            `json:"kind"`
	Basis        RelationshipBasis `json:"basis"`
	Summary      string            `json:"summary"`
	AffectedIDs  []string          `json:"affected_ids,omitempty"`
	Condition    string            `json:"condition,omitempty"`
}

type InterventionOption struct {
	OptionID             string   `json:"option_id"`
	Label                string   `json:"label"`
	IsAutonomousNoAction bool     `json:"is_autonomous_no_action"`
	RecommendedWhenQuiet bool     `json:"recommended_when_quiet"`
	RequiresFreshIntent  bool     `json:"requires_fresh_intent"`
	Summary              string   `json:"summary"`
	ExpectedEffects      []string `json:"expected_effects"`
	GovernancePath       string   `json:"governance_path"`
}

type InterventionPreview struct {
	SchemaVersion           string               `json:"schema_version"`
	GeneratedAt             string               `json:"generated_at"`
	ReadOnly                bool                 `json:"read_only"`
	SelectionIsContextOnly  bool                 `json:"selection_is_context_only"`
	MutatingActionExecuted  bool                 `json:"mutating_action_executed"`
	ZeroCLICommands         bool                 `json:"zero_cli_commands"`
	SubjectFound            bool                 `json:"subject_found"`
	RevisionMatched         bool                 `json:"revision_matched"`
	ProposedIntent          string               `json:"proposed_intent"`
	Subject                 SubjectRef           `json:"subject"`
	Scope                   InterventionScope    `json:"scope"`
	ApplicableAuthority     ApplicableAuthority        `json:"applicable_authority"`
	KernelHumanDependency   *ActionableHumanDependency `json:"kernel_human_dependency,omitempty"`
	KnownConsequences       []ConsequenceItem          `json:"known_consequences"`
	ConditionalConsequences []ConsequenceItem    `json:"conditional_consequences"`
	Alternatives            []InterventionOption `json:"alternatives"`
	Uncertainty             []UnknownDisclosure  `json:"uncertainty"`
	EvidenceRefs            []string             `json:"evidence_refs"`
	Notice                  string               `json:"notice,omitempty"`
}
