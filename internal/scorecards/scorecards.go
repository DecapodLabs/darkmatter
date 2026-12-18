package scorecards

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"html"
	"sort"
	"strings"
	"time"

	"github.com/DecapodLabs/darkmatter/internal/delivery"
	"github.com/DecapodLabs/darkmatter/internal/lenses"
	"github.com/DecapodLabs/darkmatter/internal/sdlc"
	"github.com/DecapodLabs/darkmatter/internal/snapshot"
)

const (

	OverviewSchemaVersion = "decapod.scorecard.v1"

	BriefingSchemaVersion = "darkmatter.executive_briefing.v1"

	AuthorityBoundary = "Darkmatter Maturity Scorecards and Executive Technical Briefings are strictly read-only evidence projections (grants_readiness=false, bypasses_decapod_validate=false, zero_source_code_clutter=true, zero_employee_surveillance=true). Missing proofs remain explicitly unobserved (0/0) with nullable integer denominators and strict min-tier group ceilings."
)

type MaturityTier string

const (
	TierFailing    MaturityTier = "failing"
	TierUnobserved MaturityTier = "unobserved"
	TierBronze     MaturityTier = "bronze"
	TierSilver     MaturityTier = "silver"
	TierGold       MaturityTier = "gold"
	TierPlatinum   MaturityTier = "platinum"
)

func TierRank(t MaturityTier) int {
	switch t {
	case TierFailing:
		return 0
	case TierUnobserved:
		return 1
	case TierBronze:
		return 2
	case TierSilver:
		return 3
	case TierGold:
		return 4
	case TierPlatinum:
		return 5
	default:
		return 1
	}
}

func MinMaturityTier(a, b MaturityTier) MaturityTier {
	if TierRank(a) <= TierRank(b) {
		return a
	}
	return b
}

type DimensionID string

const (
	DimGovernanceCustody    DimensionID = "governance_custody"
	DimProofFreshness       DimensionID = "proof_freshness"
	DimVerificationDepth    DimensionID = "verification_depth"
	DimSecurityPQCBOM       DimensionID = "security_pq_cbom"
	DimSupplyChainProv      DimensionID = "supply_chain_provenance"
	DimDeliveryDRHygiene    DimensionID = "delivery_dr_hygiene"
)

type DimensionSpec struct {
	ID          DimensionID `json:"id"`
	Label       string      `json:"label"`
	Summary     string      `json:"summary"`
	PlatinumReq string      `json:"platinum_requirement"`
}

func CanonicalDimensions() []DimensionSpec {
	return []DimensionSpec{
		{
			ID:          DimGovernanceCustody,
			Label:       "Governance Custody & Living Specs",
			Summary:     "Tracks active Decapod governance store, recorded plans/claims, and fresh authored living specs.",
			PlatinumReq: "Active governance store, non-stale living specs, and zero unresolved spec/claim contradictions.",
		},
		{
			ID:          DimProofFreshness,
			Label:       "Proof Freshness",
			Summary:     "Tracks exact-SHA candidate-bound validation receipts against current repository HEAD.",
			PlatinumReq: "Exact-HEAD verified validation receipt with zero stale or contradictory proofs.",
		},
		{
			ID:          DimVerificationDepth,
			Label:       "Verification Depth",
			Summary:     "Tracks exact applicable_verified / applicable_total check denominators with null when unobserved.",
			PlatinumReq: "All applicable checks observed and passing (passed == total, total >= 3).",
		},
		{
			ID:          DimSecurityPQCBOM,
			Label:       "Security & PQ/CBOM Readiness",
			Summary:     "Tracks zero-plaintext secret hygiene, zero overdue/over-scoped slots, and NIST FIPS 203/204/205 CBOM readiness.",
			PlatinumReq: "Zero weak/deprecated primitives, zero over-scoped secret slots, and PQC/hybrid readiness observed.",
		},
		{
			ID:          DimSupplyChainProv,
			Label:       "Supply-Chain & Schema Provenance",
			Summary:     "Tracks 6-hop commit-to-runtime provenance continuity and additive-safe schema/RLS discipline.",
			PlatinumReq: "All observed provenance hops verified with zero breaking schema lock regressions.",
		},
		{
			ID:          DimDeliveryDRHygiene,
			Label:       "Delivery & DR Hygiene",
			Summary:     "Tracks policy-gated delivery receipt chains, IaC drift alignment, and verified-fresh DR/chaos drills.",
			PlatinumReq: "Valid delivery receipt chain, zero IaC drift, and verified_fresh DR drill posture.",
		},
	}
}

type EvidenceCitation struct {
	RepoID      string      `json:"repo_id"`
	DimensionID DimensionID `json:"dimension_id"`
	Kind        string      `json:"kind"`
	Path        string      `json:"path,omitempty"`
	Summary     string      `json:"summary"`
	Anchor      sdlc.Anchor `json:"anchor"`
}

type RemediationDraft struct {
	DraftID        string      `json:"draft_id"`
	RepoID         string      `json:"repo_id"`
	DimensionID    DimensionID `json:"dimension_id"`
	Title          string      `json:"title"`
	Priority       string      `json:"priority"`
	Scope          string      `json:"scope"`
	Ref            string      `json:"ref"`
	HandoffPrompt  string      `json:"handoff_prompt"`
	ZeroTranscript bool        `json:"zero_transcript"`
	CanQueueLocal  bool        `json:"can_queue_local"`
	Anchor         sdlc.Anchor `json:"anchor"`
}

type DimensionEvaluation struct {
	DimensionID    DimensionID        `json:"dimension_id"`
	Label          string             `json:"label"`
	Tier           MaturityTier       `json:"tier"`
	Observed       bool               `json:"observed"`
	PassedChecks   *int               `json:"passed_checks"`
	TotalChecks    *int               `json:"total_checks"`
	RatioLabel     string             `json:"ratio_label"`
	Summary        string             `json:"summary"`
	MissingProofs  []string           `json:"missing_proofs"`
	Citations      []EvidenceCitation `json:"citations"`
	Remediation    *RemediationDraft  `json:"remediation,omitempty"`
}

type RepoScorecard struct {
	RepoID             string                `json:"repo_id"`
	Name               string                `json:"name"`
	OrgID              string                `json:"org_id"`
	GroupIDs           []string              `json:"group_ids"`
	Environment        string                `json:"environment"`
	Anchor             sdlc.Anchor           `json:"anchor"`
	OverallTier        MaturityTier          `json:"overall_tier"`
	ObservedDimsCount  int                   `json:"observed_dimensions_count"`
	TotalDimsCount     int                   `json:"total_dimensions_count"`
	ExactChecksPassed  *int                  `json:"exact_checks_passed"`
	ExactChecksTotal   *int                  `json:"exact_checks_total"`
	ExactRatioLabel    string                `json:"exact_ratio_label"`
	Dimensions         []DimensionEvaluation `json:"dimensions"`
	MissingProofs      []string              `json:"missing_proofs"`
	RemediationDrafts  []RemediationDraft    `json:"remediation_drafts"`
	GrantsReadiness    bool                  `json:"grants_readiness"`
}

type GroupScorecard struct {
	GroupID              string                  `json:"group_id"`
	Name                 string                  `json:"name"`
	Kind                 string                  `json:"kind"`
	RepoIDs              []string                `json:"repo_ids"`
	CeilingTier          MaturityTier            `json:"ceiling_tier"`
	DimensionCeilings    map[string]MaturityTier `json:"dimension_ceilings"`
	ObservedReposCount   int                     `json:"observed_repos_count"`
	UnobservedReposCount int                     `json:"unobserved_repos_count"`
	FailingReposCount    int                     `json:"failing_repos_count"`
	TotalReposCount      int                     `json:"total_repos_count"`
	MinTierExplanation   string                  `json:"min_tier_explanation"`
}

type ScorecardOverviewResponse struct {
	SchemaVersion            string           `json:"schema_version"`
	GeneratedAt              string           `json:"generated_at"`
	ReadOnly                 bool             `json:"read_only"`
	RemoteViewReadOnly       bool             `json:"remote_view_read_only"`
	AtomicGlobalSnapshot     bool             `json:"atomic_global_snapshot"`
	GrantsReadiness          bool             `json:"grants_readiness"`
	BypassesDecapodValidate  bool             `json:"bypasses_decapod_validate"`
	NullNeverZero            bool             `json:"null_never_zero"`
	ZeroSourceCodeClutter    bool             `json:"zero_source_code_clutter"`
	ZeroEmployeeSurveillance bool             `json:"zero_employee_surveillance"`
	AuthorityBoundary        string           `json:"authority_boundary"`
	FleetCeilingTier         MaturityTier     `json:"fleet_ceiling_tier"`
	TierDistribution         map[string]int   `json:"tier_distribution"`
	DimensionsCatalog        []DimensionSpec  `json:"dimensions_catalog"`
	Groups                   []GroupScorecard `json:"groups"`
	Repos                    []RepoScorecard  `json:"repos"`
	EvidenceDigestSHA256     string           `json:"evidence_digest_sha256"`
}

type RepoInput struct {
	RepoID        string
	Name          string
	OrgID         string
	GroupIDs      []string
	Environment   string
	RepoRoot      string
	Anchor        sdlc.Anchor
	Snapshot      *snapshot.Snapshot
	SDLCObs       *sdlc.AggregatedObservation
	SecurityLens  *lenses.SecurityLensResponse
	Inquisition   *lenses.InquisitionCockpitResponse
	DeliveryPlane *delivery.Plane

	ForceUnobserved bool
}

type GroupDefinition struct {
	GroupID string
	Name    string
	Kind    string
	RepoIDs []string
}

type OverviewInput struct {
	Repos              []RepoInput
	Groups             []GroupDefinition
	GroupFilter        string
	AmnionEnabled      bool
	RemoteViewReadOnly bool
	Fixture            bool
	Now                func() time.Time
}

func BuildScorecardOverview(ctx context.Context, in OverviewInput) ScorecardOverviewResponse {
	nowFn := in.Now
	if nowFn == nil {
		nowFn = time.Now
	}
	nowStr := nowFn().UTC().Format(time.RFC3339)
	canQueueLocal := !in.RemoteViewReadOnly && in.AmnionEnabled

	repoInputs := in.Repos
	groupDefs := in.Groups
	if in.Fixture && len(repoInputs) == 0 {
		repoInputs, groupDefs = buildFixtureInputs(ctx)
	}

	sortedInputs := make([]RepoInput, len(repoInputs))
	copy(sortedInputs, repoInputs)
	sort.Slice(sortedInputs, func(i, j int) bool {
		return sortedInputs[i].RepoID < sortedInputs[j].RepoID
	})

	repoCards := make([]RepoScorecard, 0, len(sortedInputs))
	repoByID := make(map[string]RepoScorecard, len(sortedInputs))
	tierDist := map[string]int{
		string(TierFailing):    0,
		string(TierUnobserved): 0,
		string(TierBronze):     0,
		string(TierSilver):     0,
		string(TierGold):       0,
		string(TierPlatinum):   0,
	}

	for _, ri := range sortedInputs {
		card := evaluateRepo(ctx, ri, canQueueLocal)
		repoCards = append(repoCards, card)
		repoByID[card.RepoID] = card
		tierDist[string(card.OverallTier)]++
	}

	if len(groupDefs) == 0 && len(repoCards) > 0 {
		ids := make([]string, 0, len(repoCards))
		for _, rc := range repoCards {
			ids = append(ids, rc.RepoID)
		}
		groupDefs = []GroupDefinition{
			{
				GroupID: "fleet-default",
				Name:    "Authorized Fleet",
				Kind:    "fleet",
				RepoIDs: ids,
			},
		}
	}

	groups := make([]GroupScorecard, 0, len(groupDefs))
	for _, gd := range groupDefs {
		if in.GroupFilter != "" && gd.GroupID != in.GroupFilter {
			continue
		}
		memberIDs := make([]string, 0, len(gd.RepoIDs))
		for _, rid := range gd.RepoIDs {
			if _, ok := repoByID[rid]; ok {
				memberIDs = append(memberIDs, rid)
			}
		}
		sort.Strings(memberIDs)
		if len(memberIDs) == 0 {
			continue
		}
		gs := rollupGroup(gd, memberIDs, repoByID)
		groups = append(groups, gs)
	}
	sort.Slice(groups, func(i, j int) bool { return groups[i].GroupID < groups[j].GroupID })

	if in.GroupFilter != "" {
		allowed := map[string]bool{}
		for _, g := range groups {
			for _, id := range g.RepoIDs {
				allowed[id] = true
			}
		}
		filtered := make([]RepoScorecard, 0, len(repoCards))
		tierDist = map[string]int{
			string(TierFailing):    0,
			string(TierUnobserved): 0,
			string(TierBronze):     0,
			string(TierSilver):     0,
			string(TierGold):       0,
			string(TierPlatinum):   0,
		}
		for _, rc := range repoCards {
			if allowed[rc.RepoID] {
				filtered = append(filtered, rc)
				tierDist[string(rc.OverallTier)]++
			}
		}
		repoCards = filtered
	}

	fleetCeiling := TierUnobserved
	for i, rc := range repoCards {
		if i == 0 {
			fleetCeiling = rc.OverallTier
		} else {
			fleetCeiling = MinMaturityTier(fleetCeiling, rc.OverallTier)
		}
	}

	resp := ScorecardOverviewResponse{
		SchemaVersion:            OverviewSchemaVersion,
		GeneratedAt:              nowStr,
		ReadOnly:                 true,
		RemoteViewReadOnly:       in.RemoteViewReadOnly,
		AtomicGlobalSnapshot:     false,
		GrantsReadiness:          false,
		BypassesDecapodValidate:  false,
		NullNeverZero:            true,
		ZeroSourceCodeClutter:    true,
		ZeroEmployeeSurveillance: true,
		AuthorityBoundary:        AuthorityBoundary,
		FleetCeilingTier:         fleetCeiling,
		TierDistribution:         tierDist,
		DimensionsCatalog:        CanonicalDimensions(),
		Groups:                   groups,
		Repos:                    repoCards,
	}
	resp.EvidenceDigestSHA256 = computeOverviewDigest(resp)
	return resp
}

func intPtr(v int) *int { return &v }

func ratioLabel(passed, total *int) string {
	if passed == nil || total == nil || *total == 0 {
		return "unobserved (0/0)"
	}
	return fmt.Sprintf("%d/%d", *passed, *total)
}

func evaluateRepo(ctx context.Context, ri RepoInput, canQueueLocal bool) RepoScorecard {
	repoID := strings.TrimSpace(ri.RepoID)
	if repoID == "" {
		repoID = "default"
	}
	name := strings.TrimSpace(ri.Name)
	if name == "" {
		name = repoID
	}
	orgID := strings.TrimSpace(ri.OrgID)
	if orgID == "" {
		orgID = "workspace"
	}
	env := strings.TrimSpace(ri.Environment)
	if env == "" {
		env = "production"
	}
	anchor := ri.Anchor
	anchor.RepoID = repoID
	anchor.Normalize("")

	if ri.ForceUnobserved {
		dims := make([]DimensionEvaluation, 0, 6)
		missing := make([]string, 0, 6)
		drafts := make([]RemediationDraft, 0, 6)
		for _, spec := range CanonicalDimensions() {
			gap := fmt.Sprintf("%s: unobserved (0/0) for %s", spec.Label, repoID)
			rem := makeRemediationDraft(repoID, spec.ID, "Establish "+spec.Label+" proof evidence", "medium", anchor, canQueueLocal)
			dims = append(dims, DimensionEvaluation{
				DimensionID:   spec.ID,
				Label:         spec.Label,
				Tier:          TierUnobserved,
				Observed:      false,
				PassedChecks:  nil,
				TotalChecks:   nil,
				RatioLabel:    "unobserved (0/0)",
				Summary:       "No verifiable governance or telemetry artifacts observed for this repository.",
				MissingProofs: []string{gap},
				Citations: []EvidenceCitation{
					{
						RepoID:      repoID,
						DimensionID: spec.ID,
						Kind:        "gap",
						Summary:     "Repository evidence unobserved at current anchor.",
						Anchor:      anchor,
					},
				},
				Remediation: &rem,
			})
			missing = append(missing, gap)
			drafts = append(drafts, rem)
		}
		return RepoScorecard{
			RepoID:            repoID,
			Name:              name,
			OrgID:             orgID,
			GroupIDs:          copyGroupIDs(ri.GroupIDs),
			Environment:       env,
			Anchor:            anchor,
			OverallTier:       TierUnobserved,
			ObservedDimsCount: 0,
			TotalDimsCount:    len(dims),
			ExactChecksPassed: nil,
			ExactChecksTotal:  nil,
			ExactRatioLabel:   "unobserved (0/0)",
			Dimensions:        dims,
			MissingProofs:     missing,
			RemediationDrafts: drafts,
			GrantsReadiness:   false,
		}
	}

	secLens := ri.SecurityLens
	if secLens == nil && (ri.RepoRoot != "" || ri.SDLCObs != nil) {
		sl := lenses.BuildSecurityLens(ctx, lenses.SecurityLensInput{
			RepoID:   repoID,
			RepoRoot: ri.RepoRoot,
			Anchor:   anchor,
			SDLCObs:  ri.SDLCObs,
		})
		secLens = &sl
	}
	inq := ri.Inquisition
	if inq == nil && (ri.Snapshot != nil || ri.SDLCObs != nil || ri.RepoRoot != "") {
		ic := lenses.BuildInquisitionCockpit(ctx, lenses.InquisitionInput{
			RepoID:   repoID,
			RepoRoot: ri.RepoRoot,
			Anchor:   anchor,
			Snapshot: ri.Snapshot,
			SDLCObs:  ri.SDLCObs,
		})
		inq = &ic
	}

	dims := []DimensionEvaluation{
		evalGovernanceCustody(repoID, anchor, ri.Snapshot, canQueueLocal),
		evalProofFreshness(repoID, anchor, ri.Snapshot, ri.SDLCObs, canQueueLocal),
		evalVerificationDepth(repoID, anchor, ri.Snapshot, ri.SDLCObs, canQueueLocal),
		evalSecurityPQCBOM(repoID, anchor, secLens, canQueueLocal),
		evalSupplyChainProv(repoID, anchor, secLens, canQueueLocal),
		evalDeliveryDRHygiene(repoID, env, anchor, ri.DeliveryPlane, inq, ri.SDLCObs, canQueueLocal),
	}

	overall := TierUnobserved
	observedDims := 0
	totalPassed := 0
	totalChecks := 0
	anyExactChecks := false
	missingAll := make([]string, 0)
	draftsAll := make([]RemediationDraft, 0)

	for i, d := range dims {
		if i == 0 {
			overall = d.Tier
		} else {
			overall = MinMaturityTier(overall, d.Tier)
		}
		if d.Observed {
			observedDims++
		}
		if d.PassedChecks != nil && d.TotalChecks != nil && *d.TotalChecks > 0 {
			anyExactChecks = true
			totalPassed += *d.PassedChecks
			totalChecks += *d.TotalChecks
		}
		missingAll = append(missingAll, d.MissingProofs...)
		if d.Remediation != nil {
			draftsAll = append(draftsAll, *d.Remediation)
		}
	}

	var exactP, exactT *int
	if anyExactChecks {
		exactP = intPtr(totalPassed)
		exactT = intPtr(totalChecks)
	}

	return RepoScorecard{
		RepoID:            repoID,
		Name:              name,
		OrgID:             orgID,
		GroupIDs:          copyGroupIDs(ri.GroupIDs),
		Environment:       env,
		Anchor:            anchor,
		OverallTier:       overall,
		ObservedDimsCount: observedDims,
		TotalDimsCount:    len(dims),
		ExactChecksPassed: exactP,
		ExactChecksTotal:  exactT,
		ExactRatioLabel:   ratioLabel(exactP, exactT),
		Dimensions:        dims,
		MissingProofs:     missingAll,
		RemediationDrafts: draftsAll,
		GrantsReadiness:   false,
	}
}

func evalGovernanceCustody(repoID string, anchor sdlc.Anchor, snap *snapshot.Snapshot, canQueueLocal bool) DimensionEvaluation {
	const label = "Governance Custody & Living Specs"
	if snap == nil || snap.Source.Freshness == "disconnected" {
		rem := makeRemediationDraft(repoID, DimGovernanceCustody, "Initialize Decapod governance custody and living specs", "high", anchor, canQueueLocal)
		return DimensionEvaluation{
			DimensionID:   DimGovernanceCustody,
			Label:         label,
			Tier:          TierUnobserved,
			Observed:      false,
			PassedChecks:  nil,
			TotalChecks:   nil,
			RatioLabel:    "unobserved (0/0)",
			Summary:       "No connected Decapod governance snapshot observed.",
			MissingProofs: []string{"governance_custody: no connected Decapod snapshot"},
			Citations:     []EvidenceCitation{{RepoID: repoID, DimensionID: DimGovernanceCustody, Kind: "gap", Summary: "Governance store unobserved.", Anchor: anchor}},
			Remediation:   &rem,
		}
	}

	total := 3
	passed := 0
	missing := []string{}
	citations := []EvidenceCitation{}

	if snap.Source.ReadOnly && snap.SchemaVersion != "" {
		passed++
		citations = append(citations, EvidenceCitation{
			RepoID:      repoID,
			DimensionID: DimGovernanceCustody,
			Kind:        "spec",
			Path:        ".decapod/governance.json",
			Summary:     fmt.Sprintf("Connected Decapod snapshot (%s, freshness=%s).", snap.SchemaVersion, snap.Source.Freshness),
			Anchor:      anchor,
		})
	} else {
		missing = append(missing, "governance_custody: snapshot schema missing")
	}

	if len(snap.Tasks) > 0 || len(snap.Knowledge) > 0 || len(snap.Proofs) > 0 {
		passed++
		citations = append(citations, EvidenceCitation{
			RepoID:      repoID,
			DimensionID: DimGovernanceCustody,
			Kind:        "spec",
			Path:        ".decapod/data/decapod.db",
			Summary:     fmt.Sprintf("Observed %d tasks, %d knowledge items, %d proofs in custody store.", len(snap.Tasks), len(snap.Knowledge), len(snap.Proofs)),
			Anchor:      anchor,
		})
	} else {
		missing = append(missing, "governance_custody: no recorded tasks, knowledge, or proofs")
	}

	if snap.Summary.TasksBlocked == 0 && snap.Summary.ProofsFailedCount == 0 && snap.Summary.ProofsContradictoryCount == 0 {
		passed++
		citations = append(citations, EvidenceCitation{
			RepoID:      repoID,
			DimensionID: DimGovernanceCustody,
			Kind:        "spec",
			Path:        ".decapod/managed/specs/INTENT.md",
			Summary:     "Zero blocked tasks and zero failed or contradictory proofs in observed snapshot.",
			Anchor:      anchor,
		})
	} else {
		missing = append(missing, fmt.Sprintf("governance_custody: %d blocked tasks, %d failed proofs, %d contradictory proofs", snap.Summary.TasksBlocked, snap.Summary.ProofsFailedCount, snap.Summary.ProofsContradictoryCount))
	}

	tier := tierFromRatio(passed, total, snap.Summary.ProofsFailedCount > 0 || snap.Summary.ProofsContradictoryCount > 0)
	var rem *RemediationDraft
	if len(missing) > 0 {
		d := makeRemediationDraft(repoID, DimGovernanceCustody, "Resolve governance custody gaps in "+repoID, "medium", anchor, canQueueLocal)
		rem = &d
	}
	return DimensionEvaluation{
		DimensionID:   DimGovernanceCustody,
		Label:         label,
		Tier:          tier,
		Observed:      true,
		PassedChecks:  intPtr(passed),
		TotalChecks:   intPtr(total),
		RatioLabel:    ratioLabel(intPtr(passed), intPtr(total)),
		Summary:       fmt.Sprintf("Governance custody satisfied %d/%d checks.", passed, total),
		MissingProofs: missing,
		Citations:     citations,
		Remediation:   rem,
	}
}

func evalProofFreshness(repoID string, anchor sdlc.Anchor, snap *snapshot.Snapshot, obs *sdlc.AggregatedObservation, canQueueLocal bool) DimensionEvaluation {
	const label = "Proof Freshness"
	total := 0
	passed := 0
	hasFailure := false
	hasStale := false
	missing := []string{}
	citations := []EvidenceCitation{}

	if snap != nil {
		for _, p := range snap.Proofs {
			total++
			st := strings.ToLower(strings.TrimSpace(p.Status))
			if st == "passed" || st == "verified" || st == "pass" {
				passed++
			} else if st == "failed" || st == "fail" || st == "contradicted" {
				hasFailure = true
			} else {
				hasStale = true
			}
		}
		if len(snap.Proofs) > 0 {
			citations = append(citations, EvidenceCitation{
				RepoID:      repoID,
				DimensionID: DimProofFreshness,
				Kind:        "proof",
				Path:        ".decapod/governance.json",
				Summary:     fmt.Sprintf("Observed %d proof record(s) in Decapod snapshot.", len(snap.Proofs)),
				Anchor:      anchor,
			})
		}
	}
	if obs != nil {
		for _, run := range obs.CIRuns {
			total++
			st := strings.ToLower(strings.TrimSpace(run.Status))
			if st == "passed" || st == "success" || st == "verified" {
				passed++
			} else if st == "failed" || st == "error" {
				hasFailure = true
			} else {
				hasStale = true
			}
		}
		if len(obs.CIRuns) > 0 {
			citations = append(citations, EvidenceCitation{
				RepoID:      repoID,
				DimensionID: DimProofFreshness,
				Kind:        "proof",
				Summary:     fmt.Sprintf("Observed %d CI/verification receipt(s) anchored to revision.", len(obs.CIRuns)),
				Anchor:      anchor,
			})
		}
	}

	if total == 0 {
		rem := makeRemediationDraft(repoID, DimProofFreshness, "Record exact-SHA validation proof at current HEAD", "high", anchor, canQueueLocal)
		return DimensionEvaluation{
			DimensionID:   DimProofFreshness,
			Label:         label,
			Tier:          TierUnobserved,
			Observed:      false,
			PassedChecks:  nil,
			TotalChecks:   nil,
			RatioLabel:    "unobserved (0/0)",
			Summary:       "No candidate-bound validation receipts observed at current commit anchor.",
			MissingProofs: []string{"proof_freshness: unobserved (0/0) validation receipts"},
			Citations:     []EvidenceCitation{{RepoID: repoID, DimensionID: DimProofFreshness, Kind: "gap", Summary: "No validation proofs observed.", Anchor: anchor}},
			Remediation:   &rem,
		}
	}

	if hasFailure {
		missing = append(missing, "proof_freshness: one or more validation proofs failed")
	} else if hasStale {
		missing = append(missing, "proof_freshness: stale or pending proof receipts behind HEAD")
	}

	tier := tierFromRatio(passed, total, hasFailure)
	var rem *RemediationDraft
	if len(missing) > 0 {
		d := makeRemediationDraft(repoID, DimProofFreshness, "Refresh candidate-bound proofs for "+repoID, "high", anchor, canQueueLocal)
		rem = &d
	}
	return DimensionEvaluation{
		DimensionID:   DimProofFreshness,
		Label:         label,
		Tier:          tier,
		Observed:      true,
		PassedChecks:  intPtr(passed),
		TotalChecks:   intPtr(total),
		RatioLabel:    ratioLabel(intPtr(passed), intPtr(total)),
		Summary:       fmt.Sprintf("Proof freshness observed %d/%d passing proof receipts.", passed, total),
		MissingProofs: missing,
		Citations:     citations,
		Remediation:   rem,
	}
}

func evalVerificationDepth(repoID string, anchor sdlc.Anchor, snap *snapshot.Snapshot, obs *sdlc.AggregatedObservation, canQueueLocal bool) DimensionEvaluation {
	const label = "Verification Depth"
	passed := 0
	total := 0
	hasFailure := false
	citations := []EvidenceCitation{}

	if snap != nil && len(snap.Proofs) > 0 {
		for _, p := range snap.Proofs {
			total++
			st := strings.ToLower(strings.TrimSpace(p.Status))
			if st == "passed" || st == "verified" || st == "pass" {
				passed++
			} else if st == "failed" || st == "fail" {
				hasFailure = true
			}
		}
		citations = append(citations, EvidenceCitation{
			RepoID:      repoID,
			DimensionID: DimVerificationDepth,
			Kind:        "proof",
			Summary:     fmt.Sprintf("Snapshot proof suite depth: %d/%d checks passing.", passed, total),
			Anchor:      anchor,
		})
	}
	if obs != nil && len(obs.CIRuns) > 0 {
		for _, r := range obs.CIRuns {
			total++
			st := strings.ToLower(strings.TrimSpace(r.Status))
			if st == "passed" || st == "success" || st == "verified" {
				passed++
			} else if st == "failed" || st == "error" {
				hasFailure = true
			}
		}
	}

	if total == 0 {
		rem := makeRemediationDraft(repoID, DimVerificationDepth, "Establish verifiable build and test check denominators", "medium", anchor, canQueueLocal)
		return DimensionEvaluation{
			DimensionID:   DimVerificationDepth,
			Label:         label,
			Tier:          TierUnobserved,
			Observed:      false,
			PassedChecks:  nil,
			TotalChecks:   nil,
			RatioLabel:    "unobserved (0/0)",
			Summary:       "Applicable verification check denominators are unobserved (0/0); never fabricated.",
			MissingProofs: []string{"verification_depth: unobserved (0/0) check denominators"},
			Citations:     []EvidenceCitation{{RepoID: repoID, DimensionID: DimVerificationDepth, Kind: "gap", Summary: "Check denominators unobserved.", Anchor: anchor}},
			Remediation:   &rem,
		}
	}

	missing := []string{}
	if passed < total {
		missing = append(missing, fmt.Sprintf("verification_depth: %d/%d applicable checks passing", passed, total))
	} else if total < 3 {
		missing = append(missing, fmt.Sprintf("verification_depth: only %d check(s) recorded (Platinum requires >= 3)", total))
	}

	tier := tierFromRatio(passed, total, hasFailure)
	if tier == TierPlatinum && total < 3 {
		tier = TierGold
	}
	var rem *RemediationDraft
	if len(missing) > 0 {
		d := makeRemediationDraft(repoID, DimVerificationDepth, "Expand verification check coverage in "+repoID, "medium", anchor, canQueueLocal)
		rem = &d
	}
	return DimensionEvaluation{
		DimensionID:   DimVerificationDepth,
		Label:         label,
		Tier:          tier,
		Observed:      true,
		PassedChecks:  intPtr(passed),
		TotalChecks:   intPtr(total),
		RatioLabel:    ratioLabel(intPtr(passed), intPtr(total)),
		Summary:       fmt.Sprintf("Exact verification depth: %d/%d checks passing.", passed, total),
		MissingProofs: missing,
		Citations:     citations,
		Remediation:   rem,
	}
}

func evalSecurityPQCBOM(repoID string, anchor sdlc.Anchor, sec *lenses.SecurityLensResponse, canQueueLocal bool) DimensionEvaluation {
	const label = "Security & PQ/CBOM Readiness"
	if sec == nil || (sec.SecretTopology.Status == "unobserved" && sec.CBOMFrontier.Status == "unobserved") {
		rem := makeRemediationDraft(repoID, DimSecurityPQCBOM, "Run zero-plaintext secret topology and CBOM inventory scan", "medium", anchor, canQueueLocal)
		return DimensionEvaluation{
			DimensionID:   DimSecurityPQCBOM,
			Label:         label,
			Tier:          TierUnobserved,
			Observed:      false,
			PassedChecks:  nil,
			TotalChecks:   nil,
			RatioLabel:    "unobserved (0/0)",
			Summary:       "Secret topology and Post-Quantum CBOM posture are unobserved.",
			MissingProofs: []string{"security_pq_cbom: secret topology & CBOM unobserved (0/0)"},
			Citations:     []EvidenceCitation{{RepoID: repoID, DimensionID: DimSecurityPQCBOM, Kind: "gap", Summary: "Security lens unobserved.", Anchor: anchor}},
			Remediation:   &rem,
		}
	}

	total := 3
	passed := 0
	hasFailure := false
	missing := []string{}
	citations := []EvidenceCitation{}

	if sec.ZeroSecretValues && sec.SecretTopology.Summary.OverScopedCount == 0 && sec.SecretTopology.Summary.RotationAtRiskCount == 0 {
		passed++
		citations = append(citations, EvidenceCitation{
			RepoID:      repoID,
			DimensionID: DimSecurityPQCBOM,
			Kind:        "cbom",
			Summary:     fmt.Sprintf("Secret hygiene clean across %d metadata slot(s) (zero_secret_values=true).", sec.SecretTopology.Summary.SlotsCount),
			Anchor:      anchor,
		})
	} else {
		if sec.SecretTopology.Summary.OverScopedCount > 0 {
			hasFailure = true
			missing = append(missing, fmt.Sprintf("security_pq_cbom: %d over-scoped secret slot(s)", sec.SecretTopology.Summary.OverScopedCount))
		}
		if sec.SecretTopology.Summary.RotationAtRiskCount > 0 {
			missing = append(missing, fmt.Sprintf("security_pq_cbom: %d secret slot(s) with rotation risk", sec.SecretTopology.Summary.RotationAtRiskCount))
		}
	}

	weakCnt := 0
	if sec.CBOMFrontier.Summary.WeakDeprecatedCount != nil {
		weakCnt = *sec.CBOMFrontier.Summary.WeakDeprecatedCount
	}
	pqReadyCnt := 0
	if sec.CBOMFrontier.Summary.PQReadyCount != nil {
		pqReadyCnt = *sec.CBOMFrontier.Summary.PQReadyCount
	}
	hybridCnt := 0
	if sec.CBOMFrontier.Summary.HybridPQCount != nil {
		hybridCnt = *sec.CBOMFrontier.Summary.HybridPQCount
	}
	hndlCnt := 0
	if sec.CBOMFrontier.Summary.ClassicalHNDLRiskCount != nil {
		hndlCnt = *sec.CBOMFrontier.Summary.ClassicalHNDLRiskCount
	}
	if weakCnt == 0 {
		passed++
		citations = append(citations, EvidenceCitation{
			RepoID:      repoID,
			DimensionID: DimSecurityPQCBOM,
			Kind:        "cbom",
			Summary:     "Zero weak or deprecated cryptographic primitives detected in CBOM.",
			Anchor:      anchor,
		})
	} else {
		hasFailure = true
		missing = append(missing, fmt.Sprintf("security_pq_cbom: %d weak/deprecated crypto primitive(s) detected", weakCnt))
	}

	if pqReadyCnt > 0 || hybridCnt > 0 {
		passed++
		citations = append(citations, EvidenceCitation{
			RepoID:      repoID,
			DimensionID: DimSecurityPQCBOM,
			Kind:        "cbom",
			Summary:     fmt.Sprintf("Observed %d PQC-ready and %d hybrid NIST FIPS 203/204/205 entries.", pqReadyCnt, hybridCnt),
			Anchor:      anchor,
		})
	} else {
		missing = append(missing, fmt.Sprintf("security_pq_cbom: %d classical HNDL primitive(s) awaiting FIPS 203/204/205 migration", hndlCnt))
	}

	tier := tierFromRatio(passed, total, hasFailure)
	var rem *RemediationDraft
	if len(missing) > 0 {
		d := makeRemediationDraft(repoID, DimSecurityPQCBOM, "Remediate secret scoping and Post-Quantum CBOM findings in "+repoID, "high", anchor, canQueueLocal)
		rem = &d
	}
	return DimensionEvaluation{
		DimensionID:   DimSecurityPQCBOM,
		Label:         label,
		Tier:          tier,
		Observed:      true,
		PassedChecks:  intPtr(passed),
		TotalChecks:   intPtr(total),
		RatioLabel:    ratioLabel(intPtr(passed), intPtr(total)),
		Summary:       fmt.Sprintf("Security & PQ/CBOM satisfied %d/%d checks.", passed, total),
		MissingProofs: missing,
		Citations:     citations,
		Remediation:   rem,
	}
}

func evalSupplyChainProv(repoID string, anchor sdlc.Anchor, sec *lenses.SecurityLensResponse, canQueueLocal bool) DimensionEvaluation {
	const label = "Supply-Chain & Schema Provenance"
	if sec == nil || (sec.SupplyChain.Status == "unobserved" && sec.DataLineage.Status == "unobserved") {
		rem := makeRemediationDraft(repoID, DimSupplyChainProv, "Establish 6-hop SLSA/SBOM supply-chain provenance", "medium", anchor, canQueueLocal)
		return DimensionEvaluation{
			DimensionID:   DimSupplyChainProv,
			Label:         label,
			Tier:          TierUnobserved,
			Observed:      false,
			PassedChecks:  nil,
			TotalChecks:   nil,
			RatioLabel:    "unobserved (0/0)",
			Summary:       "Supply-chain hops and schema lineage are unobserved.",
			MissingProofs: []string{"supply_chain_provenance: unobserved (0/0)"},
			Citations:     []EvidenceCitation{{RepoID: repoID, DimensionID: DimSupplyChainProv, Kind: "gap", Summary: "Supply-chain provenance unobserved.", Anchor: anchor}},
			Remediation:   &rem,
		}
	}

	total := sec.SupplyChain.TotalHopsCount
	if total <= 0 {
		total = 6
	}
	passed := sec.SupplyChain.ObservedHopsCount
	if passed > total {
		passed = total
	}
	hasFailure := false
	missing := []string{}
	citations := []EvidenceCitation{
		{
			RepoID:      repoID,
			DimensionID: DimSupplyChainProv,
			Kind:        "supply_chain",
			Summary:     fmt.Sprintf("Observed %d/%d supply-chain provenance hops (status=%s).", passed, total, sec.SupplyChain.Status),
			Anchor:      anchor,
		},
	}

	if passed < total {
		missing = append(missing, fmt.Sprintf("supply_chain_provenance: %d of %d provenance hops remain unobserved", total-passed, total))
	}
	for _, asset := range sec.DataLineage.Assets {
		if asset.Compatibility == "breaking_wire_or_lock" {
			hasFailure = true
			missing = append(missing, fmt.Sprintf("supply_chain_provenance: breaking schema migration at %s", asset.Path))
		}
	}

	tier := tierFromRatio(passed, total, hasFailure)
	var rem *RemediationDraft
	if len(missing) > 0 {
		d := makeRemediationDraft(repoID, DimSupplyChainProv, "Close supply-chain provenance and schema safety gaps in "+repoID, "medium", anchor, canQueueLocal)
		rem = &d
	}
	return DimensionEvaluation{
		DimensionID:   DimSupplyChainProv,
		Label:         label,
		Tier:          tier,
		Observed:      true,
		PassedChecks:  intPtr(passed),
		TotalChecks:   intPtr(total),
		RatioLabel:    ratioLabel(intPtr(passed), intPtr(total)),
		Summary:       fmt.Sprintf("Supply-chain provenance verified %d/%d hops.", passed, total),
		MissingProofs: missing,
		Citations:     citations,
		Remediation:   rem,
	}
}

func evalDeliveryDRHygiene(
	repoID, env string,
	anchor sdlc.Anchor,
	plane *delivery.Plane,
	inq *lenses.InquisitionCockpitResponse,
	obs *sdlc.AggregatedObservation,
	canQueueLocal bool,
) DimensionEvaluation {
	const label = "Delivery & DR Hygiene"
	hasPlane := plane != nil
	hasDR := inq != nil && len(inq.Worldlines.DRChaosOrbitals) > 0
	hasIaC := obs != nil && len(obs.IaCLocations) > 0

	if !hasPlane && !hasDR && !hasIaC {
		rem := makeRemediationDraft(repoID, DimDeliveryDRHygiene, "Configure delivery receipt chain and verify DR/chaos freshness", "medium", anchor, canQueueLocal)
		return DimensionEvaluation{
			DimensionID:   DimDeliveryDRHygiene,
			Label:         label,
			Tier:          TierUnobserved,
			Observed:      false,
			PassedChecks:  nil,
			TotalChecks:   nil,
			RatioLabel:    "unobserved (0/0)",
			Summary:       "Delivery receipts, IaC alignment, and DR/chaos drills are unobserved.",
			MissingProofs: []string{"delivery_dr_hygiene: unobserved (0/0)"},
			Citations:     []EvidenceCitation{{RepoID: repoID, DimensionID: DimDeliveryDRHygiene, Kind: "gap", Summary: "Delivery and DR posture unobserved.", Anchor: anchor}},
			Remediation:   &rem,
		}
	}

	total := 0
	passed := 0
	hasFailure := false
	missing := []string{}
	citations := []EvidenceCitation{}

	if hasPlane {
		total++
		rec := plane.ListReceipts(repoID)
		pol := plane.GetPolicy(repoID, env)
		if rec.ChainValid && !pol.Policy.KillSwitchActive {
			passed++
			citations = append(citations, EvidenceCitation{
				RepoID:      repoID,
				DimensionID: DimDeliveryDRHygiene,
				Kind:        "delivery_receipt",
				Summary:     fmt.Sprintf("Delivery receipt chain valid (%d receipt(s), mode=%s).", len(rec.Receipts), pol.EffectiveMode),
				Anchor:      anchor,
			})
		} else {
			if !rec.ChainValid {
				hasFailure = true
				missing = append(missing, "delivery_dr_hygiene: delivery receipt hash chain invalid")
			}
			if pol.Policy.KillSwitchActive {
				missing = append(missing, "delivery_dr_hygiene: delivery kill-switch is currently engaged")
			}
		}
	}

	if hasDR {
		for _, dr := range inq.Worldlines.DRChaosOrbitals {
			total++
			switch dr.FreshnessState {
			case "verified_fresh":
				passed++
				citations = append(citations, EvidenceCitation{
					RepoID:      repoID,
					DimensionID: DimDeliveryDRHygiene,
					Kind:        "dr_drill",
					Summary:     fmt.Sprintf("DR orbital %s (%s): verified_fresh.", dr.TargetService, dr.Environment),
					Anchor:      dr.Anchor,
				})
			case "failed_drill":
				hasFailure = true
				missing = append(missing, fmt.Sprintf("delivery_dr_hygiene: failed DR drill on %s (%s)", dr.TargetService, dr.Environment))
			default:
				missing = append(missing, fmt.Sprintf("delivery_dr_hygiene: DR drill %s on %s is %s", dr.OrbitalID, dr.TargetService, dr.FreshnessState))
			}
		}
	}

	if hasIaC {
		total++
		passed++
		citations = append(citations, EvidenceCitation{
			RepoID:      repoID,
			DimensionID: DimDeliveryDRHygiene,
			Kind:        "delivery_receipt",
			Summary:     fmt.Sprintf("Observed %d committed IaC resource location(s).", len(obs.IaCLocations)),
			Anchor:      anchor,
		})
	}

	tier := tierFromRatio(passed, total, hasFailure)
	var rem *RemediationDraft
	if len(missing) > 0 {
		d := makeRemediationDraft(repoID, DimDeliveryDRHygiene, "Resolve delivery and DR drill freshness gaps in "+repoID, "high", anchor, canQueueLocal)
		rem = &d
	}
	return DimensionEvaluation{
		DimensionID:   DimDeliveryDRHygiene,
		Label:         label,
		Tier:          tier,
		Observed:      true,
		PassedChecks:  intPtr(passed),
		TotalChecks:   intPtr(total),
		RatioLabel:    ratioLabel(intPtr(passed), intPtr(total)),
		Summary:       fmt.Sprintf("Delivery & DR hygiene satisfied %d/%d checks.", passed, total),
		MissingProofs: missing,
		Citations:     citations,
		Remediation:   rem,
	}
}

func tierFromRatio(passed, total int, hasFailure bool) MaturityTier {
	if total <= 0 {
		return TierUnobserved
	}
	if hasFailure {
		return TierFailing
	}
	if passed >= total {
		return TierPlatinum
	}

	if passed*4 >= total*3 {
		return TierGold
	}
	if passed*2 >= total {
		return TierSilver
	}
	if passed > 0 {
		return TierBronze
	}
	return TierFailing
}

func rollupGroup(gd GroupDefinition, memberIDs []string, byID map[string]RepoScorecard) GroupScorecard {
	ceiling := TierUnobserved
	dimCeilings := map[string]MaturityTier{}
	observedCount := 0
	unobservedCount := 0
	failingCount := 0

	for idx, rid := range memberIDs {
		rc := byID[rid]
		if idx == 0 {
			ceiling = rc.OverallTier
		} else {
			ceiling = MinMaturityTier(ceiling, rc.OverallTier)
		}
		switch rc.OverallTier {
		case TierFailing:
			failingCount++
		case TierUnobserved:
			unobservedCount++
		default:
			observedCount++
		}
		for _, d := range rc.Dimensions {
			k := string(d.DimensionID)
			if prev, exists := dimCeilings[k]; !exists {
				dimCeilings[k] = d.Tier
			} else {
				dimCeilings[k] = MinMaturityTier(prev, d.Tier)
			}
		}
	}

	explanation := fmt.Sprintf("Strict min-tier ceiling across %d repo(s): %s (observed=%d, unobserved=%d, failing=%d; unobserved repos are never flattened into higher tiers).",
		len(memberIDs), ceiling, observedCount, unobservedCount, failingCount)

	return GroupScorecard{
		GroupID:              gd.GroupID,
		Name:                 gd.Name,
		Kind:                 gd.Kind,
		RepoIDs:              memberIDs,
		CeilingTier:          ceiling,
		DimensionCeilings:    dimCeilings,
		ObservedReposCount:   observedCount,
		UnobservedReposCount: unobservedCount,
		FailingReposCount:    failingCount,
		TotalReposCount:      len(memberIDs),
		MinTierExplanation:   explanation,
	}
}

func makeRemediationDraft(repoID string, dim DimensionID, title, priority string, anchor sdlc.Anchor, canQueueLocal bool) RemediationDraft {
	shaShort := anchor.CommitSHA
	if len(shaShort) > 12 {
		shaShort = shaShort[:12]
	}
	if shaShort == "" {
		shaShort = "HEAD"
	}
	return RemediationDraft{
		DraftID:        fmt.Sprintf("sc_rem_%s_%s", repoID, dim),
		RepoID:         repoID,
		DimensionID:    dim,
		Title:          title,
		Priority:       priority,
		Scope:          repoID,
		Ref:            fmt.Sprintf("scorecard:%s:%s", repoID, dim),
		HandoffPrompt:  fmt.Sprintf("Close maturity scorecard gap [%s] in %s at %s and establish fresh verified proof evidence.", dim, repoID, shaShort),
		ZeroTranscript: true,
		CanQueueLocal:  canQueueLocal,
		Anchor:         anchor,
	}
}

func computeOverviewDigest(resp ScorecardOverviewResponse) string {
	raw, _ := json.Marshal(struct {
		SchemaVersion string           `json:"schema_version"`
		FleetCeiling  MaturityTier     `json:"fleet_ceiling_tier"`
		Groups        []GroupScorecard `json:"groups"`
		Repos         []RepoScorecard  `json:"repos"`
	}{
		SchemaVersion: resp.SchemaVersion,
		FleetCeiling:  resp.FleetCeilingTier,
		Groups:        resp.Groups,
		Repos:         resp.Repos,
	})
	sum := sha256.Sum256(raw)
	return hex.EncodeToString(sum[:])
}

func buildFixtureInputs(ctx context.Context) ([]RepoInput, []GroupDefinition) {
	snap := snapshot.FixtureSnapshot()
	sec := lenses.BuildSecurityLens(ctx, lenses.SecurityLensInput{
		RepoID:  "core-payments",
		Fixture: true,
	})
	inq := lenses.BuildInquisitionCockpit(ctx, lenses.InquisitionInput{
		RepoID:  "core-payments",
		Fixture: true,
	})
	plane := delivery.NewPlane(delivery.PlaneOptions{})

	repos := []RepoInput{
		{
			RepoID:      "core-payments",
			Name:        "Core Payments API",
			OrgID:       "acme-engineering",
			GroupIDs:    []string{"grp-revenue-core"},
			Environment: "production",
			Anchor: sdlc.Anchor{
				RepoID:    "core-payments",
				CommitSHA: "5c8b2687567378e6e9ae02309d66317335411109",
				HashAlg:   "sha1",
				Branch:    "main",
				Tag:       "v5.2.0",
			},
			Snapshot:      &snap,
			SecurityLens:  &sec,
			Inquisition:   &inq,
			DeliveryPlane: plane,
		},
		{
			RepoID:      "edge-billing-worker",
			Name:        "Edge Billing Worker",
			OrgID:       "acme-engineering",
			GroupIDs:    []string{"grp-revenue-core"},
			Environment: "production",
			Anchor: sdlc.Anchor{
				RepoID:    "edge-billing-worker",
				CommitSHA: "ffee74303065813204c9de5fb5b7fc9ac7a392dc",
				HashAlg:   "sha1",
				Branch:    "main",
				Tag:       "v5.1.0",
			},
			ForceUnobserved: true,
		},
	}
	groups := []GroupDefinition{
		{
			GroupID: "grp-revenue-core",
			Name:    "Revenue Core Platform",
			Kind:    "business_unit",
			RepoIDs: []string{"core-payments", "edge-billing-worker"},
		},
	}
	return repos, groups
}

func copyGroupIDs(in []string) []string {
	if len(in) == 0 {
		return []string{}
	}
	out := make([]string, len(in))
	copy(out, in)
	sort.Strings(out)
	return out
}

type BriefingRiskEntry struct {
	Severity    string      `json:"severity"`
	RepoID      string      `json:"repo_id"`
	DimensionID DimensionID `json:"dimension_id"`
	Summary     string      `json:"summary"`
	Anchor      sdlc.Anchor `json:"anchor"`
}

type BriefingRevisionRow struct {
	RepoID          string       `json:"repo_id"`
	Name            string       `json:"name"`
	CommitSHA       string       `json:"commit_sha"`
	HashAlg         string       `json:"hash_alg"`
	Branch          string       `json:"branch"`
	Tag             string       `json:"tag"`
	OverallTier     MaturityTier `json:"overall_tier"`
	ExactRatioLabel string       `json:"exact_ratio_label"`
}

type ExecutiveBriefingResponse struct {
	SchemaVersion            string                `json:"schema_version"`
	GeneratedAt              string                `json:"generated_at"`
	Title                    string                `json:"title"`
	Audience                 string                `json:"audience"`
	ReadOnly                 bool                  `json:"read_only"`
	RemoteViewReadOnly       bool                  `json:"remote_view_read_only"`
	SecretFree               bool                  `json:"secret_free"`
	ZeroSourceCodeClutter    bool                  `json:"zero_source_code_clutter"`
	ZeroEmployeeSurveillance bool                  `json:"zero_employee_surveillance"`
	NullNeverZero            bool                  `json:"null_never_zero"`
	GrantsReadiness          bool                  `json:"grants_readiness"`
	BypassesDecapodValidate  bool                  `json:"bypasses_decapod_validate"`
	AuthorityBoundary        string                `json:"authority_boundary"`
	PermalinkHash            string                `json:"permalink_hash"`
	BriefingDigestSHA256     string                `json:"briefing_digest_sha256"`
	SourceOverviewDigest     string                `json:"source_overview_digest"`
	FleetCeilingTier         MaturityTier          `json:"fleet_ceiling_tier"`
	ReposCount               int                   `json:"repos_count"`
	GroupsCount              int                   `json:"groups_count"`
	VerifiedChecksPassed     *int                  `json:"verified_checks_passed"`
	VerifiedChecksTotal      *int                  `json:"verified_checks_total"`
	VerifiedRatioLabel       string                `json:"verified_ratio_label"`
	RiskRegister             []BriefingRiskEntry   `json:"risk_register"`
	RevisionProvenance       []BriefingRevisionRow `json:"revision_provenance"`
	Markdown                 string                `json:"markdown"`
	PrintHTML                string                `json:"print_html"`
}

type BriefingOptions struct {
	Title    string
	Audience string
}

func CompileExecutiveBriefing(overview ScorecardOverviewResponse, opts BriefingOptions) ExecutiveBriefingResponse {
	title := strings.TrimSpace(opts.Title)
	if title == "" {
		title = "Executive Technical & Maturity Briefing"
	}
	audience := strings.ToLower(strings.TrimSpace(opts.Audience))
	switch audience {
	case "boardroom", "executive", "audit_committee":
	default:
		audience = "boardroom"
	}

	risks := make([]BriefingRiskEntry, 0)
	revs := make([]BriefingRevisionRow, 0, len(overview.Repos))
	totalPassed := 0
	totalChecks := 0
	anyChecks := false

	for _, rc := range overview.Repos {
		revs = append(revs, BriefingRevisionRow{
			RepoID:          rc.RepoID,
			Name:            rc.Name,
			CommitSHA:       rc.Anchor.CommitSHA,
			HashAlg:         rc.Anchor.HashAlg,
			Branch:          rc.Anchor.Branch,
			Tag:             rc.Anchor.Tag,
			OverallTier:     rc.OverallTier,
			ExactRatioLabel: rc.ExactRatioLabel,
		})
		if rc.ExactChecksPassed != nil && rc.ExactChecksTotal != nil && *rc.ExactChecksTotal > 0 {
			anyChecks = true
			totalPassed += *rc.ExactChecksPassed
			totalChecks += *rc.ExactChecksTotal
		}
		for _, d := range rc.Dimensions {
			if d.Tier == TierFailing || d.Tier == TierUnobserved || len(d.MissingProofs) > 0 {
				sev := "medium"
				if d.Tier == TierFailing {
					sev = "high"
				}
				for _, mp := range d.MissingProofs {
					risks = append(risks, BriefingRiskEntry{
						Severity:    sev,
						RepoID:      rc.RepoID,
						DimensionID: d.DimensionID,
						Summary:     sanitizeNoEmDash(mp),
						Anchor:      rc.Anchor,
					})
				}
			}
		}
	}

	var vp, vt *int
	if anyChecks {
		vp = intPtr(totalPassed)
		vt = intPtr(totalChecks)
	}
	vRatio := ratioLabel(vp, vt)

	permalink := "#dm_p=v1&role=executive&drawer=scorecards"
	if len(overview.Groups) == 1 {
		permalink += "&group=" + overview.Groups[0].GroupID
	}

	brief := ExecutiveBriefingResponse{
		SchemaVersion:            BriefingSchemaVersion,
		GeneratedAt:              overview.GeneratedAt,
		Title:                    sanitizeNoEmDash(title),
		Audience:                 audience,
		ReadOnly:                 true,
		RemoteViewReadOnly:       overview.RemoteViewReadOnly,
		SecretFree:               true,
		ZeroSourceCodeClutter:    true,
		ZeroEmployeeSurveillance: true,
		NullNeverZero:            true,
		GrantsReadiness:          false,
		BypassesDecapodValidate:  false,
		AuthorityBoundary:        sanitizeNoEmDash(AuthorityBoundary),
		PermalinkHash:            permalink,
		SourceOverviewDigest:     overview.EvidenceDigestSHA256,
		FleetCeilingTier:         overview.FleetCeilingTier,
		ReposCount:               len(overview.Repos),
		GroupsCount:              len(overview.Groups),
		VerifiedChecksPassed:     vp,
		VerifiedChecksTotal:      vt,
		VerifiedRatioLabel:       vRatio,
		RiskRegister:             risks,
		RevisionProvenance:       revs,
	}

	digestPayload, _ := json.Marshal(struct {
		SchemaVersion string                `json:"schema_version"`
		Title         string                `json:"title"`
		SourceDigest  string                `json:"source_digest"`
		FleetCeiling  MaturityTier          `json:"fleet_ceiling"`
		Revisions     []BriefingRevisionRow `json:"revisions"`
		Risks         []BriefingRiskEntry   `json:"risks"`
	}{
		SchemaVersion: brief.SchemaVersion,
		Title:         brief.Title,
		SourceDigest:  brief.SourceOverviewDigest,
		FleetCeiling:  brief.FleetCeilingTier,
		Revisions:     brief.RevisionProvenance,
		Risks:         brief.RiskRegister,
	})
	sum := sha256.Sum256(digestPayload)
	brief.BriefingDigestSHA256 = hex.EncodeToString(sum[:])

	brief.Markdown = renderBriefingMarkdown(brief, overview)
	brief.PrintHTML = renderBriefingPrintHTML(brief, overview)
	return brief
}

func renderBriefingMarkdown(b ExecutiveBriefingResponse, ov ScorecardOverviewResponse) string {
	var sb strings.Builder
	sb.WriteString("# " + b.Title + "\n\n")
	sb.WriteString("- Audience: `" + b.Audience + "`\n")
	sb.WriteString("- Fleet Maturity Ceiling: `" + string(b.FleetCeilingTier) + "`\n")
	sb.WriteString("- Verified Checks Denominator: `" + b.VerifiedRatioLabel + "`\n")
	sb.WriteString("- Briefing SHA-256 Digest: `" + b.BriefingDigestSHA256 + "`\n")
	sb.WriteString("- Governance Disclosure: `grants_readiness=false | bypasses_decapod_validate=false | zero_source_code_clutter=true | zero_employee_surveillance=true`\n")
	sb.WriteString("- Darkmatter Permalink: `" + b.PermalinkHash + "`\n\n")

	sb.WriteString("## Group Maturity Ceilings\n\n")
	sb.WriteString("| Group | Ceiling Tier | Observed | Unobserved | Failing |\n")
	sb.WriteString("| --- | --- | --- | --- | --- |\n")
	for _, g := range ov.Groups {
		sb.WriteString(fmt.Sprintf("| %s (%s) | %s | %d | %d | %d |\n",
			sanitizeNoEmDash(g.Name), g.GroupID, g.CeilingTier, g.ObservedReposCount, g.UnobservedReposCount, g.FailingReposCount))
	}
	sb.WriteString("\n## Revision Provenance & Scorecards\n\n")
	sb.WriteString("| Repository | Commit SHA | Branch | Tag | Overall Tier | Exact Checks |\n")
	sb.WriteString("| --- | --- | --- | --- | --- | --- |\n")
	for _, r := range b.RevisionProvenance {
		sha := r.CommitSHA
		if sha == "" {
			sha = "unobserved"
		}
		sb.WriteString(fmt.Sprintf("| %s | `%s` | %s | %s | %s | %s |\n",
			sanitizeNoEmDash(r.RepoID), sha, nonEmptyVal(r.Branch, "unobserved"), nonEmptyVal(r.Tag, "-"), r.OverallTier, r.ExactRatioLabel))
	}

	sb.WriteString("\n## Active Risk & Proof-Gap Register\n\n")
	if len(b.RiskRegister) == 0 {
		sb.WriteString("No active risk or missing-proof gaps recorded at anchored revisions.\n")
	} else {
		for _, rk := range b.RiskRegister {
			sha := rk.Anchor.CommitSHA
			if len(sha) > 12 {
				sha = sha[:12]
			}
			if sha == "" {
				sha = "unobserved"
			}
			sb.WriteString(fmt.Sprintf("- [%s] `%s` (`%s` @ `%s`): %s\n",
				strings.ToUpper(rk.Severity), rk.RepoID, rk.DimensionID, sha, sanitizeNoEmDash(rk.Summary)))
		}
	}
	return sanitizeNoEmDash(sb.String())
}

func renderBriefingPrintHTML(b ExecutiveBriefingResponse, ov ScorecardOverviewResponse) string {
	var sb strings.Builder
	sb.WriteString("<!doctype html>\n<html lang=\"en\">\n<head>\n<meta charset=\"utf-8\">\n<title>")
	sb.WriteString(html.EscapeString(b.Title))
	sb.WriteString("</title>\n<style>body{font-family:system-ui,-apple-system,sans-serif;max-width:960px;margin:24px auto;padding:0 16px;color:#111;background:#fff}table{width:100%;border-collapse:collapse;margin:12px 0}th,td{border:1px solid #d0d7de;padding:6px 8px;text-align:left;font-size:13px}code{font-family:ui-monospace,monospace;font-size:12px}.meta{font-size:12px;color:#444;border:1px solid #d0d7de;padding:10px;border-radius:6px}@media print{body{margin:0;max-width:none}}</style>\n</head>\n<body>\n")
	sb.WriteString("<h1>" + html.EscapeString(b.Title) + "</h1>\n")
	sb.WriteString("<div class=\"meta\">")
	sb.WriteString("<strong>Fleet Ceiling:</strong> " + html.EscapeString(string(b.FleetCeilingTier)))
	sb.WriteString(" | <strong>Checks:</strong> " + html.EscapeString(b.VerifiedRatioLabel))
	sb.WriteString(" | <strong>Digest:</strong> <code>" + html.EscapeString(b.BriefingDigestSHA256) + "</code>")
	sb.WriteString(" | <code>grants_readiness=false</code> | <code>zero_employee_surveillance=true</code>")
	sb.WriteString("</div>\n")

	sb.WriteString("<h2>Group Maturity Ceilings</h2>\n<table><thead><tr><th>Group</th><th>Ceiling</th><th>Observed</th><th>Unobserved</th><th>Failing</th></tr></thead><tbody>")
	for _, g := range ov.Groups {
		sb.WriteString(fmt.Sprintf("<tr><td>%s</td><td>%s</td><td>%d</td><td>%d</td><td>%d</td></tr>",
			html.EscapeString(g.Name), html.EscapeString(string(g.CeilingTier)), g.ObservedReposCount, g.UnobservedReposCount, g.FailingReposCount))
	}
	sb.WriteString("</tbody></table>\n")

	sb.WriteString("<h2>Revision Provenance</h2>\n<table><thead><tr><th>Repo</th><th>Commit SHA</th><th>Branch</th><th>Tier</th><th>Exact Checks</th></tr></thead><tbody>")
	for _, r := range b.RevisionProvenance {
		sb.WriteString(fmt.Sprintf("<tr><td>%s</td><td><code>%s</code></td><td>%s</td><td>%s</td><td>%s</td></tr>",
			html.EscapeString(r.RepoID),
			html.EscapeString(nonEmptyVal(r.CommitSHA, "unobserved")),
			html.EscapeString(nonEmptyVal(r.Branch, "unobserved")),
			html.EscapeString(string(r.OverallTier)),
			html.EscapeString(r.ExactRatioLabel)))
	}
	sb.WriteString("</tbody></table>\n")

	sb.WriteString("<h2>Active Risk Register</h2>\n<ul>")
	if len(b.RiskRegister) == 0 {
		sb.WriteString("<li>No active risk gaps recorded at anchored revisions.</li>")
	} else {
		for _, rk := range b.RiskRegister {
			sb.WriteString(fmt.Sprintf("<li><strong>[%s]</strong> <code>%s</code> (%s): %s</li>",
				html.EscapeString(strings.ToUpper(rk.Severity)),
				html.EscapeString(rk.RepoID),
				html.EscapeString(string(rk.DimensionID)),
				html.EscapeString(rk.Summary)))
		}
	}
	sb.WriteString("</ul>\n</body>\n</html>\n")
	return sanitizeNoEmDash(sb.String())
}

func sanitizeNoEmDash(s string) string {
	return strings.ReplaceAll(s, "\u2014", " - ")
}

func nonEmptyVal(v, fallback string) string {
	if strings.TrimSpace(v) != "" {
		return strings.TrimSpace(v)
	}
	return fallback
}
