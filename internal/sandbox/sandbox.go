package sandbox

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"sort"
	"strings"
	"time"

	"github.com/DecapodLabs/darkmatter/internal/delivery"
	"github.com/DecapodLabs/darkmatter/internal/lenses"
	"github.com/DecapodLabs/darkmatter/internal/manifold"
	"github.com/DecapodLabs/darkmatter/internal/scorecards"
	"github.com/DecapodLabs/darkmatter/internal/sdlc"
	"github.com/DecapodLabs/darkmatter/internal/snapshot"
)

const (

	OverviewSchemaVersion = "darkmatter.sandbox_overview.v1"

	ReportSchemaVersion = "decapod.simulation-report.v1"

	EpistemicLabel = "CounterfactualEstimate"

	AuthorityBoundary = "Darkmatter Pre-Merge Counterfactual Simulations emit non-authoritative CounterfactualEstimate overlays (authoritative=false, grants_readiness=false, bypasses_decapod_validate=false, zero_repo_writes=true). Simulations never mutate Git, infrastructure, or Decapod governance state and never substitute for candidate-bound decapod validate proof."

	maxCandidateMutations = 32
)

var (

	ErrInvalidSimulationRequest = errors.New("invalid counterfactual simulation request")

	ErrSecretInputRejected = errors.New("plaintext secret detected and rejected fail-closed in sandbox input")
)

var secretInputPatterns = []*regexp.Regexp{
	regexp.MustCompile(`-----BEGIN [A-Z0-9 ]*PRIVATE KEY-----`),
	regexp.MustCompile(`\b(?:ghp|gho|ghu|ghs|ghr)_[A-Za-z0-9]{20,}\b`),
	regexp.MustCompile(`\bgithub_pat_[A-Za-z0-9_]{20,}\b`),
	regexp.MustCompile(`\b(?:AKIA|ASIA|AIDA|AROA)[0-9A-Z]{16}\b`),
	regexp.MustCompile(`\bsk-ant-[A-Za-z0-9_-]{20,}\b`),
	regexp.MustCompile(`\bsk-(?:proj-|live-|test-)?[A-Za-z0-9_-]{24,}\b`),
	regexp.MustCompile(`\bhvs\.[A-Za-z0-9_-]{20,}\b`),
	regexp.MustCompile(`\beyJ[A-Za-z0-9_-]{10,}\.eyJ[A-Za-z0-9_-]{10,}\.[A-Za-z0-9_-]{10,}\b`),
	regexp.MustCompile(`(?i)\bBearer\s+[A-Za-z0-9._~+/=-]{16,}`),
	regexp.MustCompile(`(?i)\b(?:postgres(?:ql)?|mysql|mongodb(?:\+srv)?|redis|rediss|amqp|amqps|mssql|sqlserver)://[^/\s:@]+:[^@\s]+@`),
	regexp.MustCompile(`DARKMATTER_SECRET_CANARY_[A-Za-z0-9_-]+`),
}

type MutationKind string

const (
	MutationFileEdit            MutationKind = "file_edit"
	MutationComponentEdgeChange MutationKind = "component_edge_change"
	MutationIaCChange           MutationKind = "iac_change"
	MutationSQLMigration        MutationKind = "sql_migration"
	MutationSecretPolicyChange  MutationKind = "secret_policy_change"
	MutationDependencyBump      MutationKind = "dependency_bump"
	MutationFeatureFlagRollout  MutationKind = "feature_flag_rollout"
)

func IsValidMutationKind(k MutationKind) bool {
	switch k {
	case MutationFileEdit,
		MutationComponentEdgeChange,
		MutationIaCChange,
		MutationSQLMigration,
		MutationSecretPolicyChange,
		MutationDependencyBump,
		MutationFeatureFlagRollout:
		return true
	default:
		return false
	}
}

func ContainsPlaintextSecret(raw string) bool {
	if strings.TrimSpace(raw) == "" {
		return false
	}
	for _, re := range secretInputPatterns {
		if re.MatchString(raw) {
			return true
		}
	}
	return false
}

type CandidateMutation struct {
	MutationID        string       `json:"mutation_id,omitempty"`
	Kind              MutationKind `json:"kind"`
	Operation         string       `json:"operation,omitempty"`
	Path              string       `json:"path,omitempty"`
	ComponentID       string       `json:"component_id,omitempty"`
	TargetComponentID string       `json:"target_component_id,omitempty"`
	Environment       string       `json:"environment,omitempty"`
	Summary           string       `json:"summary,omitempty"`
	SQLSnippet        string       `json:"sql_snippet,omitempty"`
	SlotName          string       `json:"slot_name,omitempty"`
	Principal         string       `json:"principal,omitempty"`
	AlgorithmFrom     string       `json:"algorithm_from,omitempty"`
	AlgorithmTo       string       `json:"algorithm_to,omitempty"`
	DependencyPURL    string       `json:"dependency_purl,omitempty"`
	FeatureFlag       string       `json:"feature_flag,omitempty"`
	RolloutPercent    int          `json:"rollout_percent,omitempty"`
}

type SimulationRequest struct {
	RepoID          string              `json:"repo_id,omitempty"`
	ScenarioID      string              `json:"scenario_id,omitempty"`
	Title           string              `json:"title,omitempty"`
	BaseRev         string              `json:"base_rev,omitempty"`
	TargetBranch    string              `json:"target_branch,omitempty"`
	Mutations       []CandidateMutation `json:"mutations"`
	IncludeScorecard bool               `json:"include_scorecard,omitempty"`
}

type ScenarioPreset struct {
	PresetID    string              `json:"preset_id"`
	Title       string              `json:"title"`
	Category    string              `json:"category"`
	Summary     string              `json:"summary"`
	Mutations   []CandidateMutation `json:"mutations"`
}

type GhostTopologyNode struct {
	ComponentID    string `json:"component_id"`
	HopDistance    int    `json:"hop_distance"`
	ImpactKind     string `json:"impact_kind"`
	OverlayStyle   string `json:"overlay_style"`
	EpistemicLabel string `json:"epistemic_label"`
	Detail         string `json:"detail"`
}

type GhostTopologyEdge struct {
	FromComponentID string `json:"from_component_id"`
	ToComponentID   string `json:"to_component_id"`
	ChangeKind      string `json:"change_kind"`
	OverlayStyle    string `json:"overlay_style"`
	EpistemicLabel  string `json:"epistemic_label"`
}

type StructuralBlastRadius struct {
	DirectComponents     []string            `json:"direct_components"`
	TransitiveComponents []string            `json:"transitive_components"`
	CrossRepoRipples     []string            `json:"cross_repo_ripples"`
	AffectedIaCStacks    []string            `json:"affected_iac_stacks"`
	DirectCount          int                 `json:"direct_count"`
	TransitiveCount      int                 `json:"transitive_count"`
	MaxObservedHops      int                 `json:"max_observed_hops"`
	TopologyObserved     bool                `json:"topology_observed"`
	GhostNodes           []GhostTopologyNode `json:"ghost_nodes"`
	GhostEdges           []GhostTopologyEdge `json:"ghost_edges"`
}

type SecretIAMDelta struct {
	ZeroSecretValues       bool     `json:"zero_secret_values"`
	BaselineOverScoped     int      `json:"baseline_over_scoped"`
	ProjectedOverScoped    int      `json:"projected_over_scoped"`
	BaselineSlotsCount     int      `json:"baseline_slots_count"`
	ProjectedSlotsCount    int      `json:"projected_slots_count"`
	AffectedSlots          []string `json:"affected_slots"`
	AffectedPrincipals     []string `json:"affected_principals"`
	DriftClassification    string   `json:"drift_classification"`
	RiskFlags              []string `json:"risk_flags"`
}

type MigrationFinding struct {
	Path               string `json:"path"`
	CompatibilityClass string `json:"compatibility_class"`
	LockRisk           string `json:"lock_risk"`
	RollbackSafe       bool   `json:"rollback_safe"`
	Reason             string `json:"reason"`
}

type MigrationImpact struct {
	EvaluatedCount     int                `json:"evaluated_count"`
	BreakingLockCount  int                `json:"breaking_lock_count"`
	AdditiveSafeCount  int                `json:"additive_safe_count"`
	OverallLockRisk    string             `json:"overall_lock_risk"`
	Findings           []MigrationFinding `json:"findings"`
}

type PQCBOMDelta struct {
	BaselineWeakCount       *int     `json:"baseline_weak_count"`
	ProjectedWeakCount      *int     `json:"projected_weak_count"`
	BaselineClassicalHNDL   *int     `json:"baseline_classical_hndl_count"`
	ProjectedClassicalHNDL  *int     `json:"projected_classical_hndl_count"`
	BaselinePQReadyCount    *int     `json:"baseline_pq_ready_count"`
	ProjectedPQReadyCount   *int     `json:"projected_pq_ready_count"`
	DeltaDirection          string   `json:"delta_direction"`
	TargetFIPSStandards     []string `json:"target_fips_standards"`
	Notes                   []string `json:"notes"`
}

type DimensionTierShift struct {
	DimensionID   scorecards.DimensionID  `json:"dimension_id"`
	Label         string                  `json:"label"`
	BaselineTier  scorecards.MaturityTier `json:"baseline_tier"`
	ProjectedTier scorecards.MaturityTier `json:"projected_tier"`
	Direction     string                  `json:"direction"`
	Reason        string                  `json:"reason"`
}

type ScorecardShift struct {
	BaselineOverallTier   scorecards.MaturityTier `json:"baseline_overall_tier"`
	ProjectedOverallTier  scorecards.MaturityTier `json:"projected_overall_tier"`
	ImpactedControls      []string                `json:"impacted_controls"`
	DimensionShifts       []DimensionTierShift    `json:"dimension_shifts"`
}

type HistoricalPriors struct {
	PriorBasis          string   `json:"prior_basis"`
	EstimatedLatencyMs  *float64 `json:"estimated_latency_delta_ms"`
	EstimatedCostPct    *float64 `json:"estimated_cost_delta_pct"`
	Disclosure          string   `json:"disclosure"`
}

type RemediationDraft struct {
	DraftID        string      `json:"draft_id"`
	Title          string      `json:"title"`
	Priority       string      `json:"priority"`
	Scope          string      `json:"scope"`
	Ref            string      `json:"ref"`
	HandoffPrompt  string      `json:"handoff_prompt"`
	ZeroTranscript bool        `json:"zero_transcript"`
	Anchor         sdlc.Anchor `json:"anchor"`
}

type OverviewResponse struct {
	SchemaVersion           string                  `json:"schema_version"`
	GeneratedAt             string                  `json:"generated_at"`
	RepoID                  string                  `json:"repo_id"`
	Anchor                  sdlc.Anchor             `json:"anchor"`
	ReadOnly                bool                    `json:"read_only"`
	RemoteViewReadOnly      bool                    `json:"remote_view_read_only"`
	CanSimulateLocal        bool                    `json:"can_simulate_local"`
	Authoritative           bool                    `json:"authoritative"`
	GrantsReadiness         bool                    `json:"grants_readiness"`
	BypassesDecapodValidate bool                    `json:"bypasses_decapod_validate"`
	ZeroRepoWrites          bool                    `json:"zero_repo_writes"`
	EpistemicLabel          string                  `json:"epistemic_label"`
	AuthorityBoundary       string                  `json:"authority_boundary"`
	ObservedComponentCount  int                     `json:"observed_component_count"`
	ObservedEdgeCount       int                     `json:"observed_edge_count"`
	ObservedIaCStacksCount  int                     `json:"observed_iac_stacks_count"`
	BaselineOverallTier     scorecards.MaturityTier `json:"baseline_overall_tier"`
	Presets                 []ScenarioPreset        `json:"presets"`
	DefaultPreviewReport    *SimulationReport       `json:"default_preview_report,omitempty"`
	UnobservedDisclosures   []string                `json:"unobserved_disclosures"`
}

type SimulationReport struct {
	SchemaVersion           string                `json:"schema_version"`
	SimulationID            string                `json:"simulation_id"`
	GeneratedAt             string                `json:"generated_at"`
	RepoID                  string                `json:"repo_id"`
	Title                   string                `json:"title"`
	Anchor                  sdlc.Anchor           `json:"anchor"`
	EpistemicLabel          string                `json:"epistemic_label"`
	Authoritative           bool                  `json:"authoritative"`
	GrantsReadiness         bool                  `json:"grants_readiness"`
	BypassesDecapodValidate bool                  `json:"bypasses_decapod_validate"`
	ZeroRepoWrites          bool                  `json:"zero_repo_writes"`
	MutatesRepository       bool                  `json:"mutates_repository"`
	RemoteViewReadOnly      bool                  `json:"remote_view_read_only"`
	Confidence              string                `json:"confidence"`
	ConfidenceReason        string                `json:"confidence_reason"`
	OverallRiskLevel        string                `json:"overall_risk_level"`
	AuthorityBoundary       string                `json:"authority_boundary"`
	Mutations               []CandidateMutation   `json:"mutations"`
	BlastRadius             StructuralBlastRadius `json:"blast_radius"`
	SecretIAMDelta          SecretIAMDelta        `json:"secret_iam_delta"`
	MigrationImpact         MigrationImpact       `json:"migration_impact"`
	PQCBOMDelta             PQCBOMDelta           `json:"pq_cbom_delta"`
	ScorecardShift          ScorecardShift        `json:"scorecard_shift"`
	HistoricalPriors        HistoricalPriors      `json:"historical_priors"`
	RemediationDrafts       []RemediationDraft    `json:"remediation_drafts"`
	UnobservedDisclosures   []string              `json:"unobserved_disclosures"`
	SimulationDigestSHA256  string                `json:"simulation_digest_sha256"`
}

type Input struct {
	RepoID             string
	RepoRoot           string
	Anchor             sdlc.Anchor
	Snapshot           *snapshot.Snapshot
	SDLCObs            *sdlc.AggregatedObservation
	SecurityLens       *lenses.SecurityLensResponse
	Scorecard          *scorecards.RepoScorecard
	Mesh               *manifold.CodebaseMeshResponse
	DeliveryPlane      *delivery.Plane
	CanSimulateLocal   bool
	RemoteViewReadOnly bool
	Fixture            bool
	Now                func() time.Time
}

func nowUTC(fn func() time.Time) string {
	if fn != nil {
		return fn().UTC().Format(time.RFC3339)
	}
	return time.Now().UTC().Format(time.RFC3339)
}

func intPtr(v int) *int {
	c := v
	return &c
}

func floatPtr(v float64) *float64 {
	c := v
	return &c
}

func sanitizeNoEmDash(s string) string {
	return strings.ReplaceAll(s, "\u2014", "-")
}

func shortHash(parts ...string) string {
	h := sha256.New()
	for _, p := range parts {
		h.Write([]byte(p))
		h.Write([]byte{0})
	}
	return hex.EncodeToString(h.Sum(nil))
}

func validateMutation(m CandidateMutation, idx int) (CandidateMutation, error) {
	if !IsValidMutationKind(m.Kind) {
		return CandidateMutation{}, fmt.Errorf("%w: mutation[%d] unsupported kind %q", ErrInvalidSimulationRequest, idx, m.Kind)
	}
	for _, field := range []string{
		m.MutationID, m.Operation, m.Path, m.ComponentID, m.TargetComponentID,
		m.Environment, m.Summary, m.SQLSnippet, m.SlotName, m.Principal,
		m.AlgorithmFrom, m.AlgorithmTo, m.DependencyPURL, m.FeatureFlag,
	} {
		if len(field) > 2048 {
			return CandidateMutation{}, fmt.Errorf("%w: mutation[%d] field exceeds 2048 bytes", ErrInvalidSimulationRequest, idx)
		}
		if ContainsPlaintextSecret(field) {
			return CandidateMutation{}, ErrSecretInputRejected
		}
	}
	out := m
	out.Operation = strings.TrimSpace(out.Operation)
	out.Path = strings.TrimSpace(out.Path)
	out.ComponentID = strings.TrimSpace(out.ComponentID)
	out.TargetComponentID = strings.TrimSpace(out.TargetComponentID)
	out.Environment = strings.TrimSpace(out.Environment)
	out.Summary = sanitizeNoEmDash(strings.TrimSpace(out.Summary))
	out.SQLSnippet = strings.TrimSpace(out.SQLSnippet)
	out.SlotName = strings.TrimSpace(out.SlotName)
	out.Principal = strings.TrimSpace(out.Principal)
	out.AlgorithmFrom = strings.TrimSpace(out.AlgorithmFrom)
	out.AlgorithmTo = strings.TrimSpace(out.AlgorithmTo)
	out.DependencyPURL = strings.TrimSpace(out.DependencyPURL)
	out.FeatureFlag = strings.TrimSpace(out.FeatureFlag)
	if out.MutationID == "" {
		out.MutationID = fmt.Sprintf("mut_%02d_%s", idx+1, shortHash(string(out.Kind), out.Path, out.ComponentID, out.Operation)[:8])
	}
	if out.ComponentID == "" && out.Path != "" {
		out.ComponentID = manifold.ComponentIDForPath(out.Path)
	}
	if out.RolloutPercent < 0 {
		out.RolloutPercent = 0
	}
	if out.RolloutPercent > 100 {
		out.RolloutPercent = 100
	}
	return out, nil
}

func defaultPresets(repoID string, anchor sdlc.Anchor, primaryComp, secondaryComp string) []ScenarioPreset {
	if primaryComp == "" {
		primaryComp = "internal/server"
	}
	if secondaryComp == "" {
		secondaryComp = "internal/snapshot"
	}
	return []ScenarioPreset{
		{
			PresetID: "preset_sql_breaking_migration",
			Title:    "Breaking SQL Migration on Core Table",
			Category: "sql_migration",
			Summary:  "Simulates a column drop and non-concurrent index build to surface lock risk, transitive callers, and compliance impact before merge.",
			Mutations: []CandidateMutation{
				{
					MutationID:  "mut_sql_drop",
					Kind:        MutationSQLMigration,
					Operation:   "migrate_drop_column",
					Path:        "db/migrations/20261216_drop_legacy_ledger_col.sql",
					ComponentID: primaryComp,
					Environment: "production",
					Summary:     "Drop legacy column and add blocking index on ledger_events",
					SQLSnippet:  "ALTER TABLE ledger_events DROP COLUMN legacy_state; CREATE INDEX idx_ledger_ts ON ledger_events(created_at);",
				},
			},
		},
		{
			PresetID: "preset_pq_hybrid_upgrade",
			Title:    "Post-Quantum Hybrid ML-KEM + ML-DSA Upgrade",
			Category: "pq_cbom",
			Summary:  "Simulates upgrading classical RSA-2048/ECDSA key-exchange and signing boundaries to NIST FIPS 203/204 hybrid primitives.",
			Mutations: []CandidateMutation{
				{
					MutationID:    "mut_pq_upgrade",
					Kind:          MutationFileEdit,
					Operation:     "upgrade_pq",
					Path:          "internal/crypto/tls_handshake.go",
					ComponentID:   primaryComp,
					AlgorithmFrom: "RSA-2048",
					AlgorithmTo:   "X25519MLKEM768+ML-DSA-65",
					Summary:       "Upgrade TLS key exchange and attestation signatures to hybrid FIPS 203/204",
				},
			},
		},
		{
			PresetID: "preset_iam_secret_expansion",
			Title:    "Terraform IAM & Secret Scope Expansion",
			Category: "iam_boundary",
			Summary:  "Simulates binding a production credential slot to a broader staging/prod workload principal via IaC.",
			Mutations: []CandidateMutation{
				{
					MutationID:  "mut_iam_expand",
					Kind:        MutationSecretPolicyChange,
					Operation:   "expand_iam",
					Path:        "infra/terraform/iam_roles.tf",
					ComponentID: secondaryComp,
					SlotName:    "BILLING_SIGNING_KEY_REF",
					Principal:   "role/shared-ci-runner",
					Environment: "production",
					Summary:     "Grant shared CI runner role read access to billing signing reference slot",
				},
			},
		},
		{
			PresetID: "preset_cross_repo_dep_bump",
			Title:    "Major Dependency Bump & Structural Edge Shift",
			Category: "dependency",
			Summary:  "Simulates a major contract dependency bump and new cross-component coupling edge across " + repoID + " (" + anchor.Branch + ").",
			Mutations: []CandidateMutation{
				{
					MutationID:        "mut_dep_bump",
					Kind:              MutationDependencyBump,
					Operation:         "bump_major",
					Path:              "go.mod",
					ComponentID:       primaryComp,
					TargetComponentID: secondaryComp,
					DependencyPURL:    "pkg:golang/github.com/example/wire-protocol@v3.0.0",
					Summary:           "Major wire protocol upgrade introducing breaking contract checks",
				},
			},
		},
	}
}

func resolveBaselineComponents(in Input) ([]string, map[string][]string, map[string][]string, []string, bool) {
	outgoing := map[string][]string{}
	incoming := map[string][]string{}
	compSet := map[string]bool{}
	iacStacks := map[string]bool{}
	observed := false

	if in.Mesh != nil && len(in.Mesh.Components) > 0 {
		observed = true
		for _, c := range in.Mesh.Components {
			id := strings.TrimSpace(c.ID)
			if id != "" {
				compSet[id] = true
			}
		}
		for _, e := range in.Mesh.Edges {
			from := strings.TrimSpace(e.From)
			to := strings.TrimSpace(e.To)
			if from == "" || to == "" {
				continue
			}
			compSet[from] = true
			compSet[to] = true
			outgoing[from] = append(outgoing[from], to)
			incoming[to] = append(incoming[to], from)
		}
	}
	if in.SDLCObs != nil {
		for _, loc := range in.SDLCObs.IaCLocations {
			if loc.ComponentID != "" {
				compSet[loc.ComponentID] = true
			}
			if loc.Path != "" {
				iacStacks[loc.Kind+":"+loc.Path] = true
			}
		}
	}
	if in.Fixture && !observed {
		observed = true
		fixtureNodes := []string{"api/gateway", "core/billing", "core/ledger", "infra/terraform", "db/migrations"}
		for _, n := range fixtureNodes {
			compSet[n] = true
		}
		edges := [][2]string{
			{"api/gateway", "core/billing"},
			{"core/billing", "core/ledger"},
			{"core/ledger", "db/migrations"},
			{"infra/terraform", "api/gateway"},
			{"infra/terraform", "core/billing"},
		}
		for _, e := range edges {
			outgoing[e[0]] = append(outgoing[e[0]], e[1])
			incoming[e[1]] = append(incoming[e[1]], e[0])
		}
		iacStacks["terraform:infra/terraform/iam_roles.tf"] = true
		iacStacks["kubernetes:deploy/k8s/gateway.yaml"] = true
	}

	comps := make([]string, 0, len(compSet))
	for k := range compSet {
		comps = append(comps, k)
	}
	sort.Strings(comps)
	for k := range outgoing {
		sort.Strings(outgoing[k])
	}
	for k := range incoming {
		sort.Strings(incoming[k])
	}
	stacks := make([]string, 0, len(iacStacks))
	for k := range iacStacks {
		stacks = append(stacks, k)
	}
	sort.Strings(stacks)
	return comps, outgoing, incoming, stacks, observed
}

func resolveSecurityLens(ctx context.Context, in Input) lenses.SecurityLensResponse {
	if in.SecurityLens != nil {
		return *in.SecurityLens
	}
	return lenses.BuildSecurityLens(ctx, lenses.SecurityLensInput{
		RepoID:             in.RepoID,
		RepoRoot:           in.RepoRoot,
		Anchor:             in.Anchor,
		SDLCObs:            in.SDLCObs,
		RemoteViewReadOnly: in.RemoteViewReadOnly,
		Fixture:            in.Fixture,
		Now:                in.Now,
	})
}

func resolveScorecard(ctx context.Context, in Input) scorecards.RepoScorecard {
	if in.Scorecard != nil {
		return *in.Scorecard
	}
	ov := scorecards.BuildScorecardOverview(ctx, scorecards.OverviewInput{
		Repos: []scorecards.RepoInput{
			{
				RepoID:        in.RepoID,
				Name:          in.RepoID,
				OrgID:         "workspace",
				RepoRoot:      in.RepoRoot,
				Anchor:        in.Anchor,
				Snapshot:      in.Snapshot,
				SDLCObs:       in.SDLCObs,
				DeliveryPlane: in.DeliveryPlane,
			},
		},
		RemoteViewReadOnly: in.RemoteViewReadOnly,
		Fixture:            in.Fixture,
		Now:                in.Now,
	})
	if len(ov.Repos) > 0 {
		return ov.Repos[0]
	}
	return scorecards.RepoScorecard{
		RepoID:      in.RepoID,
		OverallTier: scorecards.TierUnobserved,
	}
}

func BuildOverview(ctx context.Context, in Input) OverviewResponse {
	repoID := strings.TrimSpace(in.RepoID)
	if repoID == "" {
		repoID = "default"
	}
	anchor := in.Anchor
	if anchor.RepoID == "" {
		anchor.RepoID = repoID
	}
	if in.Fixture && anchor.CommitSHA == "" {
		anchor.CommitSHA = "9cda9842b32463a9757f9eb05dfa9ed67929783c"
		anchor.HashAlg = "sha1"
		anchor.Branch = "main"
		anchor.Tag = "v5.2.0"
	}
	anchor.Normalize("")

	comps, outgoing, _, stacks, topoObserved := resolveBaselineComponents(in)
	edgeCount := 0
	for _, outs := range outgoing {
		edgeCount += len(outs)
	}
	primary := ""
	secondary := ""
	if len(comps) > 0 {
		primary = comps[0]
	}
	if len(comps) > 1 {
		secondary = comps[1]
	}
	presets := defaultPresets(repoID, anchor, primary, secondary)
	sc := resolveScorecard(ctx, in)

	disclosures := []string{
		"Counterfactual simulations are strictly non-authoritative estimates (authoritative=false, grants_readiness=false, bypasses_decapod_validate=false).",
		"Zero writes are performed against observed Git repositories, .decapod/ governance stores, databases, or cloud infrastructure.",
	}
	if !topoObserved {
		disclosures = append(disclosures, "Repository structural mesh is currently unobserved; blast radius defaults to declared target component only.")
	}
	if in.Fixture {
		disclosures = append(disclosures, "Running against offline demonstration fixture; priors and topology are illustrative rather than live repository truth.")
	} else {
		disclosures = append(disclosures, "Live runtime latency/cost telemetry priors are unobserved in local zero-egress mode; historical priors remain explicitly unobserved.")
	}

	var defaultReport *SimulationReport
	if len(presets) > 0 {
		rep, err := Simulate(ctx, in, SimulationRequest{
			RepoID:           repoID,
			ScenarioID:       presets[0].PresetID,
			Title:            presets[0].Title,
			BaseRev:          anchor.CommitSHA,
			TargetBranch:     anchor.Branch,
			Mutations:        presets[0].Mutations,
			IncludeScorecard: true,
		})
		if err == nil {
			defaultReport = &rep
		}
	}

	return OverviewResponse{
		SchemaVersion:           OverviewSchemaVersion,
		GeneratedAt:             nowUTC(in.Now),
		RepoID:                  repoID,
		Anchor:                  anchor,
		ReadOnly:                true,
		RemoteViewReadOnly:      in.RemoteViewReadOnly,
		CanSimulateLocal:        in.CanSimulateLocal && !in.RemoteViewReadOnly,
		Authoritative:           false,
		GrantsReadiness:         false,
		BypassesDecapodValidate: false,
		ZeroRepoWrites:          true,
		EpistemicLabel:          EpistemicLabel,
		AuthorityBoundary:       AuthorityBoundary,
		ObservedComponentCount:  len(comps),
		ObservedEdgeCount:       edgeCount,
		ObservedIaCStacksCount:  len(stacks),
		BaselineOverallTier:     sc.OverallTier,
		Presets:                 presets,
		DefaultPreviewReport:    defaultReport,
		UnobservedDisclosures:   disclosures,
	}
}

func Simulate(ctx context.Context, in Input, req SimulationRequest) (SimulationReport, error) {
	if len(req.Mutations) == 0 {
		return SimulationReport{}, fmt.Errorf("%w: at least one candidate mutation is required", ErrInvalidSimulationRequest)
	}
	if len(req.Mutations) > maxCandidateMutations {
		return SimulationReport{}, fmt.Errorf("%w: mutations count %d exceeds limit %d", ErrInvalidSimulationRequest, len(req.Mutations), maxCandidateMutations)
	}
	if ContainsPlaintextSecret(req.Title) || ContainsPlaintextSecret(req.ScenarioID) || ContainsPlaintextSecret(req.RepoID) {
		return SimulationReport{}, ErrSecretInputRejected
	}

	validated := make([]CandidateMutation, 0, len(req.Mutations))
	for i, m := range req.Mutations {
		vm, err := validateMutation(m, i)
		if err != nil {
			return SimulationReport{}, err
		}
		validated = append(validated, vm)
	}

	repoID := strings.TrimSpace(req.RepoID)
	if repoID == "" {
		repoID = strings.TrimSpace(in.RepoID)
	}
	if repoID == "" {
		repoID = "default"
	}
	anchor := in.Anchor
	if anchor.RepoID == "" {
		anchor.RepoID = repoID
	}
	if strings.TrimSpace(req.BaseRev) != "" && anchor.CommitSHA == "" {
		anchor.CommitSHA = strings.TrimSpace(req.BaseRev)
	}
	if in.Fixture && anchor.CommitSHA == "" {
		anchor.CommitSHA = "9cda9842b32463a9757f9eb05dfa9ed67929783c"
		anchor.HashAlg = "sha1"
		anchor.Branch = "main"
		anchor.Tag = "v5.2.0"
	}
	anchor.Normalize("")

	title := sanitizeNoEmDash(strings.TrimSpace(req.Title))
	if title == "" {
		title = fmt.Sprintf("Counterfactual Sandbox (%d candidate mutation(s))", len(validated))
	}

	comps, outgoing, incoming, iacStacks, topoObserved := resolveBaselineComponents(in)
	secLens := resolveSecurityLens(ctx, in)
	sc := resolveScorecard(ctx, in)

	directSet := map[string]bool{}
	transitiveSet := map[string]bool{}
	crossRepoSet := map[string]bool{}
	affectedIaCSet := map[string]bool{}
	ghostNodes := make([]GhostTopologyNode, 0, 16)
	ghostEdges := make([]GhostTopologyEdge, 0, 16)
	seenGhostNodes := map[string]bool{}

	for _, m := range validated {
		comp := m.ComponentID
		if comp == "" && len(comps) > 0 {
			comp = comps[0]
		}
		if comp == "" {
			comp = "repo/root"
		}
		directSet[comp] = true
		if !seenGhostNodes[comp] {
			seenGhostNodes[comp] = true
			ghostNodes = append(ghostNodes, GhostTopologyNode{
				ComponentID:    comp,
				HopDistance:    0,
				ImpactKind:     "direct_mutation",
				OverlayStyle:   "translucent_dashed",
				EpistemicLabel: EpistemicLabel,
				Detail:         fmt.Sprintf("%s (%s)", m.Kind, m.Operation),
			})
		}
		if m.TargetComponentID != "" && m.TargetComponentID != comp {
			directSet[m.TargetComponentID] = true
			changeKind := "risk_propagated"
			if m.Operation == "sever_edge" {
				changeKind = "severed"
			} else if m.Operation == "add_edge" {
				changeKind = "added"
			}
			ghostEdges = append(ghostEdges, GhostTopologyEdge{
				FromComponentID: comp,
				ToComponentID:   m.TargetComponentID,
				ChangeKind:      changeKind,
				OverlayStyle:    "translucent_dashed",
				EpistemicLabel:  EpistemicLabel,
			})
			if !seenGhostNodes[m.TargetComponentID] {
				seenGhostNodes[m.TargetComponentID] = true
				ghostNodes = append(ghostNodes, GhostTopologyNode{
					ComponentID:    m.TargetComponentID,
					HopDistance:    1,
					ImpactKind:     "transitive_callee",
					OverlayStyle:   "translucent_dashed",
					EpistemicLabel: EpistemicLabel,
					Detail:         "Targeted by candidate edge/dependency mutation",
				})
			}
		}
		if m.Kind == MutationIaCChange || m.Kind == MutationSecretPolicyChange {
			if m.Path != "" {
				affectedIaCSet["iac:"+m.Path] = true
			}
			for _, st := range iacStacks {
				affectedIaCSet[st] = true
			}
		}
		if m.Kind == MutationDependencyBump && m.DependencyPURL != "" {
			crossRepoSet[m.DependencyPURL] = true
			ghostEdges = append(ghostEdges, GhostTopologyEdge{
				FromComponentID: comp,
				ToComponentID:   m.DependencyPURL,
				ChangeKind:      "cross_repo_ripple",
				OverlayStyle:    "translucent_dashed",
				EpistemicLabel:  EpistemicLabel,
			})
		}
	}

	frontier := make([]string, 0, len(directSet))
	for c := range directSet {
		frontier = append(frontier, c)
	}
	sort.Strings(frontier)
	visitedHop := map[string]int{}
	for _, c := range frontier {
		visitedHop[c] = 0
	}
	maxObservedHops := 0
	for hop := 1; hop <= 2 && len(frontier) > 0; hop++ {
		nextFrontier := make([]string, 0)
		for _, cur := range frontier {
			for _, caller := range incoming[cur] {
				if _, seen := visitedHop[caller]; !seen {
					visitedHop[caller] = hop
					nextFrontier = append(nextFrontier, caller)
					transitiveSet[caller] = true
					if hop > maxObservedHops {
						maxObservedHops = hop
					}
					if !seenGhostNodes[caller] {
						seenGhostNodes[caller] = true
						ghostNodes = append(ghostNodes, GhostTopologyNode{
							ComponentID:    caller,
							HopDistance:    hop,
							ImpactKind:     "transitive_caller",
							OverlayStyle:   "translucent_dashed",
							EpistemicLabel: EpistemicLabel,
							Detail:         fmt.Sprintf("Hop-%d upstream caller of %s", hop, cur),
						})
					}
					ghostEdges = append(ghostEdges, GhostTopologyEdge{
						FromComponentID: caller,
						ToComponentID:   cur,
						ChangeKind:      "risk_propagated",
						OverlayStyle:    "translucent_dashed",
						EpistemicLabel:  EpistemicLabel,
					})
				}
			}
			for _, callee := range outgoing[cur] {
				if _, seen := visitedHop[callee]; !seen {
					visitedHop[callee] = hop
					nextFrontier = append(nextFrontier, callee)
					transitiveSet[callee] = true
					if hop > maxObservedHops {
						maxObservedHops = hop
					}
					if !seenGhostNodes[callee] {
						seenGhostNodes[callee] = true
						ghostNodes = append(ghostNodes, GhostTopologyNode{
							ComponentID:    callee,
							HopDistance:    hop,
							ImpactKind:     "transitive_callee",
							OverlayStyle:   "translucent_dashed",
							EpistemicLabel: EpistemicLabel,
							Detail:         fmt.Sprintf("Hop-%d downstream dependency of %s", hop, cur),
						})
					}
					ghostEdges = append(ghostEdges, GhostTopologyEdge{
						FromComponentID: cur,
						ToComponentID:   callee,
						ChangeKind:      "risk_propagated",
						OverlayStyle:    "translucent_dashed",
						EpistemicLabel:  EpistemicLabel,
					})
				}
			}
		}
		sort.Strings(nextFrontier)
		frontier = nextFrontier
	}

	directList := sortedMapKeys(directSet)
	transitiveList := sortedMapKeys(transitiveSet)
	crossRepoList := sortedMapKeys(crossRepoSet)
	affectedIaCList := sortedMapKeys(affectedIaCSet)

	blast := StructuralBlastRadius{
		DirectComponents:     directList,
		TransitiveComponents: transitiveList,
		CrossRepoRipples:     crossRepoList,
		AffectedIaCStacks:    affectedIaCList,
		DirectCount:          len(directList),
		TransitiveCount:      len(transitiveList),
		MaxObservedHops:      maxObservedHops,
		TopologyObserved:     topoObserved,
		GhostNodes:           ghostNodes,
		GhostEdges:           ghostEdges,
	}

	baseOverScoped := secLens.SecretTopology.Summary.OverScopedCount
	baseSlots := secLens.SecretTopology.Summary.SlotsCount
	projOverScoped := baseOverScoped
	projSlots := baseSlots
	affSlots := map[string]bool{}
	affPrincipals := map[string]bool{}
	iamFlags := make([]string, 0)

	for _, m := range validated {
		if m.Kind == MutationSecretPolicyChange || m.Kind == MutationIaCChange {
			if m.SlotName != "" {
				affSlots[m.SlotName] = true
			}
			if m.Principal != "" {
				affPrincipals[m.Principal] = true
			}
			op := strings.ToLower(m.Operation)
			switch {
			case op == "expand_iam" || op == "add" || strings.Contains(strings.ToLower(m.Summary), "broad") || strings.Contains(strings.ToLower(m.Summary), "shared"):
				projOverScoped++
				if m.SlotName != "" {
					projSlots++
				}
				iamFlags = append(iamFlags, fmt.Sprintf("Projected secret/IAM scope expansion on %s (%s)", nonEmpty(m.SlotName, m.Path), nonEmpty(m.Principal, "workload")))
			case op == "restrict_iam" || op == "remove":
				if projOverScoped > 0 {
					projOverScoped--
				}
				iamFlags = append(iamFlags, fmt.Sprintf("Projected least-privilege tightening on %s", nonEmpty(m.SlotName, m.Path)))
			}
		}
	}
	iamDrift := "neutral"
	if projOverScoped > baseOverScoped {
		iamDrift = "expanded_blast_radius"
	} else if projOverScoped < baseOverScoped {
		iamDrift = "improved"
	} else if secLens.SecretTopology.Status == "unobserved" && len(affSlots) == 0 {
		iamDrift = "unobserved"
	}
	secretDelta := SecretIAMDelta{
		ZeroSecretValues:    true,
		BaselineOverScoped:  baseOverScoped,
		ProjectedOverScoped: projOverScoped,
		BaselineSlotsCount:  baseSlots,
		ProjectedSlotsCount: projSlots,
		AffectedSlots:       sortedMapKeys(affSlots),
		AffectedPrincipals:  sortedMapKeys(affPrincipals),
		DriftClassification: iamDrift,
		RiskFlags:           iamFlags,
	}

	migFindings := make([]MigrationFinding, 0)
	breakingCount := 0
	additiveCount := 0
	overallLockRisk := "none"
	for _, m := range validated {
		if m.Kind != MutationSQLMigration && !strings.HasSuffix(strings.ToLower(m.Path), ".sql") {
			continue
		}
		sqlUpper := strings.ToUpper(m.SQLSnippet + " " + m.Summary + " " + m.Operation)
		finding := MigrationFinding{
			Path:               nonEmpty(m.Path, "migration.sql"),
			CompatibilityClass: "additive_safe",
			LockRisk:           "low",
			RollbackSafe:       true,
			Reason:             "Additive schema migration without detected table rewrite or destructive drop.",
		}
		switch {
		case strings.Contains(sqlUpper, "DROP COLUMN") || strings.Contains(sqlUpper, "DROP TABLE") || strings.Contains(sqlUpper, "MIGRATE_DROP_COLUMN"):
			finding.CompatibilityClass = "breaking_wire_or_lock"
			finding.LockRisk = "high"
			finding.RollbackSafe = false
			finding.Reason = "Destructive DROP breaks running readers and acquires ACCESS EXCLUSIVE lock."
			breakingCount++
			overallLockRisk = "high"
		case strings.Contains(sqlUpper, "ALTER COLUMN") && strings.Contains(sqlUpper, "TYPE"):
			finding.CompatibilityClass = "breaking_wire_or_lock"
			finding.LockRisk = "high"
			finding.RollbackSafe = false
			finding.Reason = "In-place column TYPE rewrite acquires ACCESS EXCLUSIVE lock and breaks wire compatibility."
			breakingCount++
			overallLockRisk = "high"
		case strings.Contains(sqlUpper, "CREATE INDEX") && !strings.Contains(sqlUpper, "CONCURRENTLY"):
			finding.CompatibilityClass = "breaking_wire_or_lock"
			finding.LockRisk = "elevated"
			finding.RollbackSafe = true
			finding.Reason = "Non-CONCURRENTLY CREATE INDEX blocks concurrent writes during index build."
			breakingCount++
			if overallLockRisk != "high" {
				overallLockRisk = "elevated"
			}
		case strings.Contains(sqlUpper, "NOT NULL") && !strings.Contains(sqlUpper, "DEFAULT"):
			finding.CompatibilityClass = "breaking_wire_or_lock"
			finding.LockRisk = "elevated"
			finding.RollbackSafe = false
			finding.Reason = "Adding NOT NULL without DEFAULT requires full table scan lock and breaks older writers."
			breakingCount++
			if overallLockRisk != "high" {
				overallLockRisk = "elevated"
			}
		default:
			additiveCount++
			if overallLockRisk == "none" {
				overallLockRisk = "low"
			}
		}
		migFindings = append(migFindings, finding)
	}
	migImpact := MigrationImpact{
		EvaluatedCount:    len(migFindings),
		BreakingLockCount: breakingCount,
		AdditiveSafeCount: additiveCount,
		OverallLockRisk:   overallLockRisk,
		Findings:          migFindings,
	}

	var baseWeak, projWeak, baseHNDL, projHNDL, basePQ, projPQ *int
	if secLens.CBOMFrontier.Summary.TotalCryptoAssets != nil {
		bw := derefInt(secLens.CBOMFrontier.Summary.WeakDeprecatedCount)
		bh := derefInt(secLens.CBOMFrontier.Summary.ClassicalHNDLRiskCount)
		bp := derefInt(secLens.CBOMFrontier.Summary.PQReadyCount) + derefInt(secLens.CBOMFrontier.Summary.HybridPQCount)
		baseWeak, projWeak = intPtr(bw), intPtr(bw)
		baseHNDL, projHNDL = intPtr(bh), intPtr(bh)
		basePQ, projPQ = intPtr(bp), intPtr(bp)
	}
	pqNotes := make([]string, 0)
	fipsSet := map[string]bool{}
	pqImproved := 0
	pqRegressed := 0
	for _, m := range validated {
		algFrom := strings.ToUpper(m.AlgorithmFrom)
		algTo := strings.ToUpper(m.AlgorithmTo)
		op := strings.ToLower(m.Operation)
		if algFrom == "" && algTo == "" && op != "upgrade_pq" && op != "downgrade_crypto" {
			continue
		}
		if strings.Contains(algTo, "ML-KEM") || strings.Contains(algTo, "MLKEM") {
			fipsSet["FIPS-203"] = true
		}
		if strings.Contains(algTo, "ML-DSA") || strings.Contains(algTo, "MLDSA") {
			fipsSet["FIPS-204"] = true
		}
		if strings.Contains(algTo, "SLH-DSA") || strings.Contains(algTo, "SLHDSA") {
			fipsSet["FIPS-205"] = true
		}
		if op == "upgrade_pq" || len(fipsSet) > 0 {
			pqImproved++
			if projPQ == nil {
				basePQ = intPtr(0)
				projPQ = intPtr(1)
			} else {
				*projPQ = *projPQ + 1
			}
			if projHNDL != nil && *projHNDL > 0 {
				*projHNDL = *projHNDL - 1
			}
			pqNotes = append(pqNotes, fmt.Sprintf("Upgrading %s -> %s advances NIST PQ migration readiness.", nonEmpty(m.AlgorithmFrom, "classical"), nonEmpty(m.AlgorithmTo, "hybrid-pq")))
		}
		if op == "downgrade_crypto" || strings.Contains(algTo, "MD5") || strings.Contains(algTo, "SHA-1") || strings.Contains(algTo, "SHA1") || strings.Contains(algTo, "RC4") {
			pqRegressed++
			if projWeak == nil {
				baseWeak = intPtr(0)
				projWeak = intPtr(1)
			} else {
				*projWeak = *projWeak + 1
			}
			pqNotes = append(pqNotes, fmt.Sprintf("Weak/deprecated primitive %s introduced; fails PQ/CBOM hygiene.", nonEmpty(m.AlgorithmTo, "weak-crypto")))
		}
	}
	pqDirection := "neutral"
	if pqRegressed > 0 {
		pqDirection = "regressed"
	} else if pqImproved > 0 {
		pqDirection = "improved"
	} else if secLens.CBOMFrontier.Status == "unobserved" {
		pqDirection = "unobserved"
	}
	pqDelta := PQCBOMDelta{
		BaselineWeakCount:      baseWeak,
		ProjectedWeakCount:     projWeak,
		BaselineClassicalHNDL:  baseHNDL,
		ProjectedClassicalHNDL: projHNDL,
		BaselinePQReadyCount:   basePQ,
		ProjectedPQReadyCount:  projPQ,
		DeltaDirection:         pqDirection,
		TargetFIPSStandards:    sortedMapKeys(fipsSet),
		Notes:                  pqNotes,
	}

	dimShifts := make([]DimensionTierShift, 0, len(sc.Dimensions))
	impactedControls := map[string]bool{}
	projOverall := sc.OverallTier
	if projOverall == "" {
		projOverall = scorecards.TierUnobserved
	}
	for _, d := range sc.Dimensions {
		projTier := d.Tier
		dir := "unchanged"
		reason := "No projected change in counterfactual scenario."
		switch d.DimensionID {
		case scorecards.DimSecurityPQCBOM:
			if iamDrift == "expanded_blast_radius" || pqDirection == "regressed" {
				projTier = downgradeTier(d.Tier)
				dir = "regressed"
				reason = "Projected secret/IAM scope expansion or weak crypto introduction lowers security posture."
				impactedControls["SOC2-CC6.1"] = true
				impactedControls["ISO27001-A.8.24"] = true
			} else if pqDirection == "improved" && d.Tier != scorecards.TierUnobserved && d.Tier != scorecards.TierPlatinum {
				projTier = upgradeTierBounded(d.Tier)
				dir = "improved"
				reason = "Projected FIPS 203/204/205 migration reduces HNDL exposure (still requires candidate proof)."
				impactedControls["ISO27001-A.8.24"] = true
			} else if d.Tier == scorecards.TierUnobserved {
				dir = "unobserved_preserved"
				reason = "Baseline security checks remain unobserved; counterfactual never fabricates proof."
			}
		case scorecards.DimSupplyChainProv:
			if breakingCount > 0 || len(crossRepoList) > 0 {
				projTier = downgradeTier(d.Tier)
				dir = "regressed"
				reason = "Breaking SQL lock/schema change or major cross-repo dependency bump introduces supply-chain/compatibility risk."
				impactedControls["SOC2-CC8.1"] = true
				impactedControls["DORA-Art9"] = true
			}
		case scorecards.DimDeliveryDRHygiene:
			if len(affectedIaCList) > 0 && iamDrift == "expanded_blast_radius" {
				projTier = downgradeTier(d.Tier)
				dir = "regressed"
				reason = "IaC boundary drift requires fresh plan/apply reconciliation and DR review."
				impactedControls["DORA-Art11"] = true
			}
		default:
			if d.Tier == scorecards.TierUnobserved {
				dir = "unobserved_preserved"
				reason = "Baseline dimension is unobserved; simulation preserves unobserved status honestly."
			}
		}
		if scorecards.TierRank(projTier) < scorecards.TierRank(projOverall) {
			projOverall = projTier
		}
		dimShifts = append(dimShifts, DimensionTierShift{
			DimensionID:   d.DimensionID,
			Label:         d.Label,
			BaselineTier:  d.Tier,
			ProjectedTier: projTier,
			Direction:     dir,
			Reason:        reason,
		})
	}
	scShift := ScorecardShift{
		BaselineOverallTier:  sc.OverallTier,
		ProjectedOverallTier: projOverall,
		ImpactedControls:     sortedMapKeys(impactedControls),
		DimensionShifts:      dimShifts,
	}

	priors := HistoricalPriors{
		PriorBasis: "unobserved",
		Disclosure: "Live APM latency and cloud billing priors are unobserved in zero-egress mode; numeric cost/latency estimates remain null.",
	}
	if in.Fixture {
		lat := 0.0
		cost := 0.0
		if breakingCount > 0 {
			lat = 185.0
			cost = 4.2
		} else if pqImproved > 0 {
			lat = 1.4
			cost = 0.6
		} else if iamDrift == "expanded_blast_radius" {
			lat = 0.0
			cost = 0.0
		} else {
			lat = 12.5
			cost = 1.8
		}
		priors = HistoricalPriors{
			PriorBasis:         "fixture_prior",
			EstimatedLatencyMs: floatPtr(lat),
			EstimatedCostPct:   floatPtr(cost),
			Disclosure:         "Illustrative offline fixture CounterfactualEstimate prior; NOT live production telemetry.",
		}
	}

	overallRisk := "low"
	switch {
	case breakingCount > 0 || iamDrift == "expanded_blast_radius" || pqDirection == "regressed":
		overallRisk = "high"
	case len(crossRepoList) > 0 || len(transitiveList) >= 3 || len(affectedIaCList) > 0:
		overallRisk = "elevated"
	case len(transitiveList) > 0:
		overallRisk = "moderate"
	}

	confidence := "medium"
	confidenceReason := "Derived from static committed-tree topology, SDLC metadata, and SQL/CBOM heuristics without executing live runtime traffic."
	if !topoObserved {
		confidence = "low"
		confidenceReason = "Observed repository component graph is unavailable; transitive caller/callee reach is unobserved."
	} else if in.Fixture {
		confidence = "low"
		confidenceReason = "Evaluated against offline demonstration fixture rather than a live repository snapshot."
	}

	disclosures := []string{
		"CounterfactualEstimate only: authoritative=false, grants_readiness=false, bypasses_decapod_validate=false.",
		"Zero repository writes or external network calls were performed during simulation.",
		priors.Disclosure,
	}
	if !topoObserved {
		disclosures = append(disclosures, "Transitive component edges were unobserved; additional indirect callers may exist.")
	}

	remediations := make([]RemediationDraft, 0)
	if breakingCount > 0 {
		remediations = append(remediations, RemediationDraft{
			DraftID:        "rem_sandbox_sql_" + shortHash(repoID, title)[:8],
			Title:          "Convert breaking SQL migration to expand-and-contract safe rollout",
			Priority:       "high",
			Scope:          nonEmpty(firstOrEmpty(directList), repoID),
			Ref:            "sandbox:sql_migration:" + repoID,
			HandoffPrompt:  fmt.Sprintf("Refactor candidate SQL migration in %s (%s) to avoid blocking locks and destructive drops before merge.", repoID, anchor.CommitSHA),
			ZeroTranscript: true,
			Anchor:         anchor,
		})
	}
	if iamDrift == "expanded_blast_radius" {
		remediations = append(remediations, RemediationDraft{
			DraftID:        "rem_sandbox_iam_" + shortHash(repoID, title)[:8],
			Title:          "Scope secret/IAM binding to least-privilege workload principal",
			Priority:       "high",
			Scope:          nonEmpty(firstOrEmpty(directList), repoID),
			Ref:            "sandbox:iam_boundary:" + repoID,
			HandoffPrompt:  fmt.Sprintf("Tighten candidate IAM/secret policy binding in %s so production slots remain isolated from shared principals.", repoID),
			ZeroTranscript: true,
			Anchor:         anchor,
		})
	}

	report := SimulationReport{
		SchemaVersion:           ReportSchemaVersion,
		SimulationID:            "sim_" + shortHash(repoID, anchor.CommitSHA, title, fmt.Sprintf("%d", len(validated)))[:12],
		GeneratedAt:             nowUTC(in.Now),
		RepoID:                  repoID,
		Title:                   title,
		Anchor:                  anchor,
		EpistemicLabel:          EpistemicLabel,
		Authoritative:           false,
		GrantsReadiness:         false,
		BypassesDecapodValidate: false,
		ZeroRepoWrites:          true,
		MutatesRepository:       false,
		RemoteViewReadOnly:      in.RemoteViewReadOnly,
		Confidence:              confidence,
		ConfidenceReason:        confidenceReason,
		OverallRiskLevel:        overallRisk,
		AuthorityBoundary:       AuthorityBoundary,
		Mutations:               validated,
		BlastRadius:             blast,
		SecretIAMDelta:          secretDelta,
		MigrationImpact:         migImpact,
		PQCBOMDelta:             pqDelta,
		ScorecardShift:          scShift,
		HistoricalPriors:        priors,
		RemediationDrafts:       remediations,
		UnobservedDisclosures:   disclosures,
	}

	digestView := report
	digestView.GeneratedAt = ""
	digestView.SimulationDigestSHA256 = ""
	if raw, err := json.Marshal(digestView); err == nil {
		sum := sha256.Sum256(raw)
		report.SimulationDigestSHA256 = hex.EncodeToString(sum[:])
	}
	return report, nil
}

func downgradeTier(t scorecards.MaturityTier) scorecards.MaturityTier {
	switch t {
	case scorecards.TierPlatinum:
		return scorecards.TierGold
	case scorecards.TierGold:
		return scorecards.TierSilver
	case scorecards.TierSilver:
		return scorecards.TierBronze
	case scorecards.TierBronze:
		return scorecards.TierFailing
	case scorecards.TierUnobserved:
		return scorecards.TierFailing
	default:
		return scorecards.TierFailing
	}
}

func upgradeTierBounded(t scorecards.MaturityTier) scorecards.MaturityTier {
	switch t {
	case scorecards.TierBronze:
		return scorecards.TierSilver
	case scorecards.TierSilver:
		return scorecards.TierGold
	default:
		return t
	}
}

func derefInt(p *int) int {
	if p == nil {
		return 0
	}
	return *p
}

func nonEmpty(a, b string) string {
	if strings.TrimSpace(a) != "" {
		return strings.TrimSpace(a)
	}
	return strings.TrimSpace(b)
}

func firstOrEmpty(xs []string) string {
	if len(xs) > 0 {
		return xs[0]
	}
	return ""
}

func sortedMapKeys(m map[string]bool) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		if strings.TrimSpace(k) != "" {
			out = append(out, k)
		}
	}
	sort.Strings(out)
	return out
}
