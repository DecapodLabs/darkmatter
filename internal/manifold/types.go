package manifold

const (
	ManifoldSchemaVersion        = "darkmatter.manifold.v1"
	AssemblySchemaVersion        = "darkmatter.assembly.v1"
	OverviewProjectionSchema     = "manifold.overview.v1"
	DeltaProjectionSchema        = "manifold.revision_delta.v1"
	ComponentDetailSchema        = "manifold.component_detail.v1"
	MaxProjectionUnitBytes       = 256 * 1024
	DefaultRevisionLimit         = 80
	MaxRevisionLimit             = 150
	NonCausalSubsequentTouchNote = "Subsequent modification to a dependent component does not independently establish causality."
)

type ManifoldOptions struct {
	RepoID           string
	RepoRoot         string
	Rev              string
	CompareRev       string
	IsolateComponent string
	Cursor           string
	Limit            int
}

type LineageOptions struct {
	RepoID      string
	RepoRoot    string
	ComponentID string
	Rev         string
	Cursor      string
	Limit       int
}

type ProjectionOptions struct {
	RepoID      string
	RepoRoot    string
	Unit        string
	Rev         string
	CompareRev  string
	ComponentID string
	Cursor      string
	Limit       int
}

type ManifoldResponse struct {
	SchemaVersion          string                   `json:"schema_version"`
	GeneratedAt            string                   `json:"generated_at"`
	ReadOnly               bool                     `json:"read_only"`
	Repository             string                   `json:"repository"`
	DefaultBranch          string                   `json:"default_branch"`
	SelectedRev            string                   `json:"selected_rev"`
	CompareRev             string                   `json:"compare_rev,omitempty"`
	IsolatedComponent      string                   `json:"isolated_component,omitempty"`
	Window                 TimelineWindow           `json:"window"`
	Revisions              []RevisionNode           `json:"revisions"`
	Components             []ComponentNode          `json:"components"`
	Edges                  []RelationshipEdge       `json:"edges"`
	Collision              *CollisionAnalysis       `json:"collision,omitempty"`
	Compare                *RevisionCompare         `json:"compare,omitempty"`
	Correspondences        []SemanticCorrespondence `json:"correspondences,omitempty"`
	Extraction             *ExtractionCoverage      `json:"extraction_coverage,omitempty"`
	SpatialGraph           *SpatialGraphMeta        `json:"spatial_graph,omitempty"`
	Emerging               *EmergingOverlay         `json:"emerging,omitempty"`
	Proposed               *ProposedOverlay         `json:"proposed,omitempty"`
	Signals                []EngineeringSignal      `json:"signals,omitempty"`
	RelationshipExtraction *RelationshipExtraction  `json:"relationship_extraction,omitempty"`
	NetworkLayoutRevision  string                   `json:"network_layout_revision,omitempty"`
	ComputeMs              float64                  `json:"compute_ms"`
}

type ExtractionCoverage struct {
	DependencyInputPartial bool     `json:"-"`
	EdgeStatus             string   `json:"edge_status"`
	TotalFiles             int      `json:"total_files"`
	ParsedFiles            int      `json:"parsed_files"`
	SupportedLanguages     []string `json:"supported_languages"`
	UnsupportedLanguages   []string `json:"unsupported_languages,omitempty"`
	RecordedEdgeCount      int      `json:"recorded_edge_count"`
	CycleCount             int      `json:"cycle_count"`
	Disclosure             string   `json:"disclosure"`
}

type SpatialCluster struct {
	ID         string   `json:"id"`
	Label      string   `json:"label"`
	Layer      string   `json:"layer"`
	Components []string `json:"components"`
	X          float64  `json:"x"`
	Y          float64  `json:"y"`
	W          float64  `json:"w"`
	H          float64  `json:"h"`
}

type SpatialGraphMeta struct {
	CanvasW     float64          `json:"canvas_w"`
	CanvasH     float64          `json:"canvas_h"`
	Clusters    []SpatialCluster `json:"clusters"`
	Cycles      [][]string       `json:"cycles,omitempty"`
	MatrixOrder []string         `json:"matrix_order"`
}

type EmergingOverlay struct {
	Workspaces            []EmergingWorkspace `json:"workspaces"`
	TouchedComponents     map[string][]string `json:"touched_components,omitempty"`
	ConflictingComponents []ComponentConflict `json:"conflicting_components,omitempty"`
	Disclaimer            string              `json:"disclaimer"`
}

type EmergingWorkspace struct {
	Name              string   `json:"name"`
	Branch            string   `json:"branch"`
	ModifiedFiles     int      `json:"modified_files"`
	TouchedComponents []string `json:"touched_components"`
	SamplePaths       []string `json:"sample_paths,omitempty"`
}

type ComponentConflict struct {
	ComponentID string   `json:"component_id"`
	Workspaces  []string `json:"workspaces"`
}

type ProposedOverlay struct {
	Items      []ProposedItem `json:"items"`
	Disclaimer string         `json:"disclaimer"`
}

type ProposedItem struct {
	ID         string   `json:"id"`
	Kind       string   `json:"kind"`
	Title      string   `json:"title"`
	Status     string   `json:"status"`
	Component  string   `json:"component,omitempty"`
	Owner      string   `json:"owner,omitempty"`
	Provenance []string `json:"provenance,omitempty"`
}

type EngineeringSignal struct {
	ID         string   `json:"id"`
	Kind       string   `json:"kind"`
	Severity   string   `json:"severity"`
	Title      string   `json:"title"`
	Detail     string   `json:"detail"`
	Count      int      `json:"count"`
	Components []string `json:"components,omitempty"`
	Evidence   []string `json:"evidence,omitempty"`
}

type TimelineWindow struct {
	ObservedRevisions int    `json:"observed_revisions"`
	TotalRevisions    int    `json:"total_revisions"`
	OldestSHA         string `json:"oldest_sha"`
	NewestSHA         string `json:"newest_sha"`
	NextCursor        string `json:"next_cursor,omitempty"`
	Bounded           bool   `json:"bounded"`
}

type RevisionNode struct {
	SHA               string             `json:"sha"`
	ShortSHA          string             `json:"short_sha"`
	Index             int                `json:"index"`
	Timestamp         string             `json:"timestamp"`
	Subject           string             `json:"subject"`
	PRNumber          int                `json:"pr_number,omitempty"`
	Author            string             `json:"author"`
	FilesChanged      int                `json:"files_changed"`
	Insertions        int                `json:"insertions"`
	Deletions         int                `json:"deletions"`
	TouchedComponents []string           `json:"touched_components"`
	SpecsTouched      []string           `json:"specs_touched,omitempty"`
	GovernanceSummary *GovernanceSummary `json:"governance_summary,omitempty"`
}

type GovernanceSummary struct {
	OriginalIntent string                `json:"original_intent,omitempty"`
	DerivedIntent  string                `json:"derived_intent,omitempty"`
	ClaimsCount    int                   `json:"claims_count"`
	ClaimIDs       []string              `json:"claim_ids,omitempty"`
	Boundaries     []string              `json:"boundaries,omitempty"`
	Assumptions    []string              `json:"assumptions,omitempty"`
	ProofStatus    string                `json:"proof_status"`
	RecordedChecks *RecordedResultCounts `json:"recorded_checks,omitempty"`
	RecordedClaims *RecordedResultCounts `json:"recorded_claims,omitempty"`
	SourceCommit   string                `json:"source_commit"`
}

type RecordedResultCounts struct {
	Total  int `json:"total"`
	Passed int `json:"passed"`
	Failed int `json:"failed"`
	Other  int `json:"other"`
}

type ComponentNode struct {
	ID                     string   `json:"id"`
	Label                  string   `json:"label"`
	Layer                  string   `json:"layer"`
	NodeKind               string   `json:"node_kind"`
	Language               string   `json:"language"`
	PresentAtRev           bool     `json:"present_at_rev"`
	StatusAtRev            string   `json:"status_at_rev"`
	FileCount              int      `json:"file_count"`
	ApproxLines            int      `json:"approx_lines"`
	Mass                   float64  `json:"mass"`
	StabilityScore         float64  `json:"stability_score"`
	ChurnHeat              float64  `json:"churn_heat"`
	BirthRev               string   `json:"birth_rev"`
	LastChangedRev         string   `json:"last_changed_rev"`
	TransformCount         int      `json:"transform_count"`
	X                      float64  `json:"x"`
	Y                      float64  `json:"y"`
	W                      float64  `json:"w"`
	H                      float64  `json:"h"`
	CentroidX              float64  `json:"centroid_x"`
	CentroidY              float64  `json:"centroid_y"`
	GraphX                 float64  `json:"graph_x"`
	GraphY                 float64  `json:"graph_y"`
	ClusterID              string   `json:"cluster_id,omitempty"`
	InDegree               int      `json:"in_degree"`
	OutDegree              int      `json:"out_degree"`
	InCycle                bool     `json:"in_cycle,omitempty"`
	SpecCitations          []string `json:"spec_citations,omitempty"`
	TopFiles               []string `json:"top_files,omitempty"`
	RelocatedFrom          []string `json:"relocated_from,omitempty"`
	IdentityPreserved      bool     `json:"identity_preserved,omitempty"`
	SemanticDriftScore     float64  `json:"semantic_drift_score"`
	SemanticShiftRevisions []string `json:"semantic_shift_revisions,omitempty"`

	NetworkPosition *NetworkPosition `json:"network_position,omitempty"`
}

type NetworkPosition struct {
	X    int `json:"x"`
	Y    int `json:"y"`
	Rank int `json:"rank"`
}

type RelationshipEdge struct {
	ID             string   `json:"id"`
	From           string   `json:"from"`
	To             string   `json:"to"`
	Kind           string   `json:"kind"`
	Recorded       bool     `json:"recorded"`
	EvidenceCount  int      `json:"evidence_count"`
	EvidenceSample []string `json:"evidence_sample,omitempty"`
}

type RelationshipExtraction struct {
	Available     bool `json:"available"`
	EligibleFiles int  `json:"eligible_files"`
	SelectedFiles int  `json:"selected_files"`
	ExaminedFiles int  `json:"examined_files"`
	OversizeFiles int  `json:"oversize_files"`
	ExcludedFiles int  `json:"excluded_files"`
	RecordedEdges int  `json:"recorded_edges"`
}

type FileRelocation struct {
	FromPath      string `json:"from_path"`
	ToPath        string `json:"to_path"`
	FromComponent string `json:"from_component"`
	ToComponent   string `json:"to_component"`
}

type CollisionAnalysis struct {
	EpicenterRev                       string                  `json:"epicenter_rev"`
	CompareFromRev                     string                  `json:"compare_from_rev,omitempty"`
	ObservedChanges                    []ObservedChange        `json:"observed_changes"`
	Relocations                        []FileRelocation        `json:"relocations,omitempty"`
	EdgesAdded                         []RelationshipEdge      `json:"edges_added,omitempty"`
	EdgesRemoved                       []RelationshipEdge      `json:"edges_removed,omitempty"`
	RecordedRelationships              []RelationshipEdge      `json:"recorded_relationships"`
	PotentialRamifications             []PotentialRamification `json:"potential_ramifications"`
	EmpiricallyEstablishedConsequences []EmpiricalConsequence  `json:"empirically_established_consequences"`
}

type ObservedChange struct {
	ComponentID        string   `json:"component_id"`
	Layer              string   `json:"layer"`
	FilesChanged       int      `json:"files_changed"`
	FilesAdded         int      `json:"files_added,omitempty"`
	FilesRemoved       int      `json:"files_removed,omitempty"`
	FilesRenamed       int      `json:"files_renamed,omitempty"`
	Insertions         int      `json:"insertions"`
	Deletions          int      `json:"deletions"`
	ContractFilesHit   []string `json:"contract_files_hit,omitempty"`
	ChangedFilesSample []string `json:"changed_files_sample,omitempty"`
	GovernanceIntent   string   `json:"governance_intent,omitempty"`
}

type CorroboratingTouch struct {
	SubsequentSHA     string   `json:"subsequent_sha"`
	SubsequentShort   string   `json:"subsequent_short"`
	SubsequentPR      int      `json:"subsequent_pr,omitempty"`
	SubsequentSubject string   `json:"subsequent_subject"`
	SubsequentTS      string   `json:"subsequent_ts"`
	CausalityProven   bool     `json:"causality_proven"`
	Note              string   `json:"note"`
	FilesSample       []string `json:"files_sample,omitempty"`
}

type PotentialRamification struct {
	ComponentID                  string               `json:"component_id"`
	Depth                        int                  `json:"depth"`
	Path                         []string             `json:"path"`
	EdgeKinds                    []string             `json:"edge_kinds"`
	Basis                        string               `json:"basis"`
	Empirical                    bool                 `json:"empirical"`
	CorroboratingSubsequentTouch []CorroboratingTouch `json:"corroborating_subsequent_touches,omitempty"`
}

type EmpiricalConsequence struct {
	SubsequentSHA     string   `json:"subsequent_sha"`
	SubsequentShort   string   `json:"subsequent_short"`
	SubsequentPR      int      `json:"subsequent_pr,omitempty"`
	SubsequentSubject string   `json:"subsequent_subject"`
	SubsequentTS      string   `json:"subsequent_ts"`
	EpicenterID       string   `json:"epicenter_id"`
	ComponentID       string   `json:"component_id"`
	Depth             int      `json:"depth"`
	WitnessKind       string   `json:"witness_kind"`
	WitnessDetail     string   `json:"witness_detail"`
	LinkBasis         string   `json:"link_basis"`
	EvidenceFiles     []string `json:"evidence_files"`
}

type ComponentLineageResponse struct {
	SchemaVersion     string                 `json:"schema_version"`
	GeneratedAt       string                 `json:"generated_at"`
	ReadOnly          bool                   `json:"read_only"`
	Repository        string                 `json:"repository"`
	SelectedRev       string                 `json:"selected_rev"`
	Window            TimelineWindow         `json:"window"`
	Component         ComponentNode          `json:"component"`
	ArchitecturalRole string                 `json:"architectural_role"`
	SpecSummary       string                 `json:"spec_summary,omitempty"`
	TotalTransforms   int                    `json:"total_transforms"`
	MassTrajectory    []MassPoint            `json:"mass_trajectory"`
	KeyRevisions      []RevisionNode         `json:"key_revisions"`
	UpstreamDeps      []RelationshipEdge     `json:"upstream_dependencies"`
	DownstreamDeps    []RelationshipEdge     `json:"downstream_dependents"`
	OriginatedWaves   []EmpiricalConsequence `json:"originated_waves"`
	AbsorbedWaves     []EmpiricalConsequence `json:"absorbed_waves"`
}

type MassPoint struct {
	SHA         string  `json:"sha"`
	ShortSHA    string  `json:"short_sha"`
	Index       int     `json:"index"`
	Timestamp   string  `json:"timestamp"`
	Insertions  int     `json:"insertions"`
	Deletions   int     `json:"deletions"`
	CumulativeM float64 `json:"cumulative_mass"`
}

type RevisionCompare struct {
	FromRev                    string             `json:"from_rev"`
	ToRev                      string             `json:"to_rev"`
	RevisionsBetween           int                `json:"revisions_between"`
	AddedComponents            []string           `json:"added_components"`
	ReshapedComponents         []string           `json:"reshaped_components"`
	UnchangedBedrockComponents []string           `json:"unchanged_bedrock_components"`
	RemovedComponents          []string           `json:"removed_components"`
	NewEdges                   []RelationshipEdge `json:"new_edges"`
	BrokenEdges                []RelationshipEdge `json:"broken_edges"`
	CumulativeIntentLog        []IntentLogEntry   `json:"cumulative_intent_log"`
	NetMassDelta               float64            `json:"net_mass_delta"`
}

type IntentLogEntry struct {
	SHA           string `json:"sha"`
	ShortSHA      string `json:"short_sha"`
	PRNumber      int    `json:"pr_number,omitempty"`
	Timestamp     string `json:"timestamp"`
	Subject       string `json:"subject"`
	DerivedIntent string `json:"derived_intent,omitempty"`
	ProofStatus   string `json:"proof_status,omitempty"`
}

type MilestoneEpoch struct {
	ShortSHA          string   `json:"short_sha"`
	Timestamp         string   `json:"timestamp"`
	PRNumber          int      `json:"pr_number,omitempty"`
	Label             string   `json:"label"`
	ComponentsTouched int      `json:"components_touched"`
	ChurnLines        int      `json:"churn_lines"`
	SpecsTouched      []string `json:"specs_touched,omitempty"`
}

type OverviewProjectionV1 struct {
	DependencyCoverage *ProjectionDependencyCoverage `json:"dependency_coverage,omitempty"`
	SchemaVersion      string                        `json:"schema_version"`
	Unit               string                        `json:"unit"`
	GeneratedAt        string                        `json:"generated_at"`
	ReadOnly           bool                          `json:"read_only"`
	RepoDigest         string                        `json:"repo_digest"`
	DefaultBranch      string                        `json:"default_branch"`
	HeadSHA            string                        `json:"head_sha"`
	Window             TimelineWindow                `json:"window"`
	MilestoneEpochs    []MilestoneEpoch              `json:"milestone_epochs"`
	Components         []ProjectionComponent         `json:"components"`
	Edges              []ProjectionEdge              `json:"edges"`
	Revisions          []ProjectionRevisionSummary   `json:"revisions"`
	ByteSize           int                           `json:"byte_size,omitempty"`

	RelationshipExtraction *RelationshipExtraction `json:"relationship_extraction,omitempty"`
	NetworkLayoutRevision  string                  `json:"network_layout_revision,omitempty"`
	InfraSummary           *ProjectionInfraSummary `json:"infra_summary,omitempty"`
}

type ProjectionInfraSummary struct {
	IaCComponentCount    int            `json:"iac_component_count"`
	CIWorkflowCount      int            `json:"ci_workflow_count"`
	InfraProvisionsEdges int            `json:"infra_provisions_edges"`
	CIValidatesEdges     int            `json:"ci_validates_edges"`
	InfraComponents      []string       `json:"infra_components,omitempty"`
	ByKind               map[string]int `json:"by_kind,omitempty"`
}

type SDLCSummaryProjectionV1 struct {
	SchemaVersion    string                 `json:"schema_version"`
	Unit             string                 `json:"unit"`
	GeneratedAt      string                 `json:"generated_at"`
	ReadOnly         bool                   `json:"read_only"`
	GrantsReadiness  bool                   `json:"grants_readiness"`
	RepoDigest       string                 `json:"repo_digest"`
	CommitSHA        string                 `json:"commit_sha"`
	Summary          ProjectionInfraSummary `json:"summary"`
	CorrelationEdges []ProjectionEdge       `json:"correlation_edges"`
	ByteSize         int                    `json:"byte_size,omitempty"`
}

type RevisionDeltaProjectionV1 struct {
	SchemaVersion string             `json:"schema_version"`
	Unit          string             `json:"unit"`
	GeneratedAt   string             `json:"generated_at"`
	ReadOnly      bool               `json:"read_only"`
	RepoDigest    string             `json:"repo_digest"`
	SelectedRev   string             `json:"selected_rev"`
	CompareRev    string             `json:"compare_rev,omitempty"`
	Revision      RevisionNode       `json:"revision"`
	Collision     *CollisionAnalysis `json:"collision,omitempty"`
	Compare       *RevisionCompare   `json:"compare,omitempty"`
	ByteSize      int                `json:"byte_size,omitempty"`
}

type ComponentDetailProjectionV1 struct {
	SchemaVersion     string                      `json:"schema_version"`
	Unit              string                      `json:"unit"`
	GeneratedAt       string                      `json:"generated_at"`
	ReadOnly          bool                        `json:"read_only"`
	RepoDigest        string                      `json:"repo_digest"`
	Component         ProjectionComponent         `json:"component"`
	ArchitecturalRole string                      `json:"architectural_role"`
	SpecCitations     []string                    `json:"spec_citations,omitempty"`
	SubModules        []string                    `json:"sub_modules"`
	ExportedContracts []string                    `json:"exported_contracts,omitempty"`
	UpstreamEdges     []ProjectionEdge            `json:"upstream_edges"`
	DownstreamEdges   []ProjectionEdge            `json:"downstream_edges"`
	TotalTransforms   int                         `json:"total_transforms"`
	LineagePage       []ProjectionRevisionSummary `json:"lineage_page"`
	NextCursor        string                      `json:"next_cursor,omitempty"`
	OriginatedWaves   []EmpiricalConsequence      `json:"originated_waves"`
	AbsorbedWaves     []EmpiricalConsequence      `json:"absorbed_waves"`
	ByteSize          int                         `json:"byte_size,omitempty"`
}

type ProjectionComponent struct {
	ID             string  `json:"id"`
	Slug           string  `json:"slug"`
	Layer          string  `json:"layer"`
	Language       string  `json:"language"`
	FileCount      int     `json:"file_count"`
	Mass           float64 `json:"mass"`
	StabilityScore float64 `json:"stability_score"`
	ChurnHeat      float64 `json:"churn_heat"`
	TransformCount int     `json:"transform_count"`
	X              float64 `json:"x"`
	Y              float64 `json:"y"`
	W              float64 `json:"w"`
	H              float64 `json:"h"`

	NetworkPosition *NetworkPosition `json:"network_position,omitempty"`
}

type ProjectionEdge struct {
	From          string `json:"from"`
	To            string `json:"to"`
	Kind          string `json:"kind"`
	Recorded      bool   `json:"recorded"`
	EvidenceCount int    `json:"evidence_count"`
}

type ProjectionRevisionSummary struct {
	ShortSHA          string                `json:"short_sha"`
	Index             int                   `json:"index"`
	Timestamp         string                `json:"timestamp"`
	PRNumber          int                   `json:"pr_number,omitempty"`
	FilesChanged      int                   `json:"files_changed"`
	Insertions        int                   `json:"insertions"`
	Deletions         int                   `json:"deletions"`
	TouchedComponents []string              `json:"touched_components"`
	ProofStatus       string                `json:"proof_status,omitempty"`
	ClaimsCount       int                   `json:"claims_count,omitempty"`
	RecordedChecks    *RecordedResultCounts `json:"recorded_checks,omitempty"`
	RecordedClaims    *RecordedResultCounts `json:"recorded_claims,omitempty"`
	DerivedIntent     string                `json:"derived_intent,omitempty"`
}

type CompetingCandidate struct {
	ComponentID     string   `json:"component_id"`
	SharedSymbols   []string `json:"shared_symbols,omitempty"`
	SharedContracts []string `json:"shared_contracts,omitempty"`
	EvidenceReason  string   `json:"evidence_reason"`
}

type SemanticCorrespondence struct {
	ID                    string               `json:"id"`
	Kind                  string               `json:"kind"`
	Status                string               `json:"status"`
	RevisionSHA           string               `json:"revision_sha"`
	ShortSHA              string               `json:"short_sha"`
	Timestamp             string               `json:"timestamp"`
	PredecessorComponents []string             `json:"predecessor_components"`
	SuccessorComponents   []string             `json:"successor_components"`
	WitnessKind           string               `json:"witness_kind"`
	WitnessEvidence       []string             `json:"witness_evidence"`
	CompetingCandidates   []CompetingCandidate `json:"competing_candidates,omitempty"`
	Note                  string               `json:"note"`
}

type AssemblyRepoTarget struct {
	ID       string
	RepoRoot string
}

type AssemblyOptions struct {
	Targets      []AssemblyRepoTarget
	AllowedRepos []string
}

type AssemblyResponse struct {
	SchemaVersion          string                 `json:"schema_version"`
	GeneratedAt            string                 `json:"generated_at"`
	ReadOnly               bool                   `json:"read_only"`
	AtomicGlobalSnapshot   bool                   `json:"atomic_global_snapshot"`
	SnapshotBoundaryNote   string                 `json:"snapshot_boundary_note"`
	RepositoryLimit        int                    `json:"repository_limit,omitempty"`
	RepositoryScopeLimited bool                   `json:"repository_scope_limited,omitempty"`
	ObservedRevisionSet    []AssemblyMember       `json:"observed_revision_set"`
	CrossRepoContracts     []AssemblyContractEdge `json:"cross_repo_contracts"`
	ComputeMs              float64                `json:"compute_ms"`
}

type AssemblyMember struct {
	RepoID         string   `json:"repo_id"`
	Repository     string   `json:"repository"`
	Status         string   `json:"status"`
	DefaultBranch  string   `json:"default_branch,omitempty"`
	HeadSHA        string   `json:"head_sha,omitempty"`
	ShortSHA       string   `json:"short_sha,omitempty"`
	HeadTimestamp  string   `json:"head_timestamp,omitempty"`
	PrimaryLang    string   `json:"primary_lang,omitempty"`
	ComponentCount int      `json:"component_count"`
	EdgeCount      int      `json:"edge_count"`
	KeySubsystems  []string `json:"key_subsystems,omitempty"`
	BoundaryNote   string   `json:"boundary_note,omitempty"`
	X              float64  `json:"x"`
	Y              float64  `json:"y"`
	W              float64  `json:"w"`
	H              float64  `json:"h"`
	CentroidX      float64  `json:"centroid_x"`
	CentroidY      float64  `json:"centroid_y"`
}

type AssemblyContractEdge struct {
	ID                 string   `json:"id"`
	FromRepo           string   `json:"from_repo"`
	ToRepo             string   `json:"to_repo"`
	Kind               string   `json:"kind"`
	ContractName       string   `json:"contract_name"`
	Recorded           bool     `json:"recorded"`
	DeclaredConstraint string   `json:"declared_constraint,omitempty"`
	ResolvedVersion    string   `json:"resolved_version,omitempty"`
	TargetHeadVersion  string   `json:"target_head_version,omitempty"`
	VersionDrift       bool     `json:"version_drift,omitempty"`
	TargetAuthorized   bool     `json:"target_authorized"`
	ConsumerEvidence   []string `json:"consumer_evidence,omitempty"`
	ProviderEvidence   []string `json:"provider_evidence,omitempty"`
}

type ProjectionDependencyCoverage struct {
	SchemaVersion     string `json:"schema_version"`
	CommitSHA         string `json:"commit_sha"`
	TreeSHA           string `json:"tree_sha"`
	Status            string `json:"status"` // recorded | none_recorded | partial | unsupported | unavailable
	RecordedEdgeCount int    `json:"recorded_edge_count"`
	EmittedEdgeCount  int    `json:"emitted_edge_count"`
}
