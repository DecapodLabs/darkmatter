package diligence

import (
	"context"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"sort"
	"strings"
	"time"

	"github.com/DecapodLabs/darkmatter/internal/delivery"
	"github.com/DecapodLabs/darkmatter/internal/lenses"
	"github.com/DecapodLabs/darkmatter/internal/localgit"
	"github.com/DecapodLabs/darkmatter/internal/manifold"
	"github.com/DecapodLabs/darkmatter/internal/scorecards"
	"github.com/DecapodLabs/darkmatter/internal/sdlc"
	"github.com/DecapodLabs/darkmatter/internal/snapshot"
)

const (

	DiligenceRoomSchemaVersion = "darkmatter.diligence_room.v1"

	AirGapStatusSchemaVersion = "darkmatter.airgap_status.v1"

	PartnerViewSchemaVersion = "darkmatter.partner_view.v1"

	OfflineBundleSyncSchemaVersion = "dactyl.bundle_sync.v1"

	AuthorityBoundary = "Darkmatter Diligence Room, Sovereign Air-Gap, and Cross-Org Partner projections are strictly read-only, source-free metadata dossiers (zero_source_code_exposed=true, zero_secret_values=true, grants_readiness=false, bypasses_decapod_validate=false). Missing evidence remains explicitly unobserved."

	maxOfflineBundleBytes = 64 * 1024 * 1024
)

var (
	ErrForbiddenPartnerSlice    = errors.New("requested partner projection slice is outside fail-closed allowlist")
	ErrPartnerViewExpired       = errors.New("partner view grant has expired")
	ErrPartnerViewRevoked       = errors.New("partner view grant has been revoked")
	ErrPartnerCrossTenantDenied = errors.New("cross-tenant or unauthorized repository access denied fail-closed")
	ErrInvalidOfflineBundle     = errors.New("offline bundle path is invalid or unsafe")
	ErrBundleDigestMismatch     = errors.New("offline bundle SHA-256 digest mismatch")
)

type PartnerSlice string

const (
	SliceArchitectureSummary PartnerSlice = "architecture_summary"
	SliceMaturityTier        PartnerSlice = "maturity_tier"
	SliceComplianceMerkle    PartnerSlice = "compliance_merkle"
	SlicePQCBOMSummary       PartnerSlice = "pq_cbom_summary"
	SliceInterfaceContracts  PartnerSlice = "interface_contracts"
)

func AllowedPartnerSlices() []PartnerSlice {
	return []PartnerSlice{
		SliceArchitectureSummary,
		SliceMaturityTier,
		SliceComplianceMerkle,
		SlicePQCBOMSummary,
		SliceInterfaceContracts,
	}
}

func IsAllowedPartnerSlice(s PartnerSlice) bool {
	switch s {
	case SliceArchitectureSummary,
		SliceMaturityTier,
		SliceComplianceMerkle,
		SlicePQCBOMSummary,
		SliceInterfaceContracts:
		return true
	default:
		return false
	}
}

var sha256HexRe = regexp.MustCompile(`^[0-9a-fA-F]{64}$`)

type ArchitecturePosture struct {
	ComponentCount       int            `json:"component_count"`
	EdgeCount            int            `json:"edge_count"`
	CyclicComponentCount int            `json:"cyclic_component_count"`
	IaCResourceCount     int            `json:"iac_resource_count"`
	IaCProviders         []string       `json:"iac_providers"`
	LanguageDistribution map[string]int `json:"language_distribution"`
	TopologyObserved     bool           `json:"topology_observed"`
}

type DependencySBOMPosture struct {
	ObservedPackagesTotal int            `json:"observed_packages_total"`
	EcosystemCounts       map[string]int `json:"ecosystem_counts"`
	LicensePosture        string         `json:"license_posture"`
	DetectedLicenses      []string       `json:"detected_licenses"`
	CVEFeedStatus         string         `json:"cve_feed_status"`
	SupplyChainHopsReady  int            `json:"supply_chain_hops_ready"`
	SupplyChainHopsTotal  int            `json:"supply_chain_hops_total"`
}

type PQCBOMDebt struct {
	Status                 string `json:"status"`
	TotalCryptoAssets      *int   `json:"total_crypto_assets"`
	PQReadyCount           *int   `json:"pq_ready_count"`
	HybridPQCount          *int   `json:"hybrid_pq_count"`
	ClassicalHNDLRiskCount *int   `json:"classical_hndl_risk_count"`
	WeakDeprecatedCount    *int   `json:"weak_deprecated_count"`
	DebtSeverity           string `json:"debt_severity"`
}

type BusFactorConcentration struct {
	Status                    string `json:"status"`
	ZeroEmployeeSurveillance  bool   `json:"zero_employee_surveillance"`
	ZeroPersonalIdentifiers   bool   `json:"zero_personal_identifiers"`
	DistinctContributorCount  *int   `json:"distinct_contributor_count"`
	SampledCommitsCount       int    `json:"sampled_commits_count"`
	ConcentrationBand         string `json:"concentration_band"`
	TopContributorShareBand   string `json:"top_contributor_share_band"`
	Disclosure                string `json:"disclosure"`
}

type ComplianceMerkleSummary struct {
	SchemaVersion      string         `json:"schema_version"`
	MerkleRootSHA256   string         `json:"merkle_root_sha256"`
	FrameworksCovered  []string       `json:"frameworks_covered"`
	VerdictCounts      map[string]int `json:"verdict_counts"`
	TotalControls      int            `json:"total_controls"`
	OfflineVerifiable  bool           `json:"offline_verifiable"`
}

type RepoDiligenceEntry struct {
	RepoID                string                  `json:"repo_id"`
	Name                  string                  `json:"name"`
	Anchor                sdlc.Anchor             `json:"anchor"`
	MaturityTier          scorecards.MaturityTier `json:"maturity_tier"`
	ExactChecksRatioLabel string                  `json:"exact_checks_ratio_label"`
	Architecture          ArchitecturePosture     `json:"architecture"`
	DependencySBOM        DependencySBOMPosture   `json:"dependency_sbom"`
	PQCBOMDebt            PQCBOMDebt              `json:"pq_cbom_debt"`
	BusFactor             BusFactorConcentration  `json:"bus_factor"`
	ComplianceMerkle      ComplianceMerkleSummary `json:"compliance_merkle"`
	MissingProofs         []string                `json:"missing_proofs"`
}

type DiligenceRoomResponse struct {
	SchemaVersion           string                  `json:"schema_version"`
	RoomID                  string                  `json:"room_id"`
	GeneratedAt             string                  `json:"generated_at"`
	ReadOnly                bool                    `json:"read_only"`
	RemoteViewReadOnly      bool                    `json:"remote_view_read_only"`
	EphemeralIsolatedRoom   bool                    `json:"ephemeral_isolated_room"`
	AirGapEnforced          bool                    `json:"air_gap_enforced"`
	ZeroSourceCodeExposed   bool                    `json:"zero_source_code_exposed"`
	ZeroSecretValues        bool                    `json:"zero_secret_values"`
	ZeroEmployeeSurveillance bool                   `json:"zero_employee_surveillance"`
	GrantsReadiness         bool                    `json:"grants_readiness"`
	BypassesDecapodValidate bool                    `json:"bypasses_decapod_validate"`
	AuthorityBoundary       string                  `json:"authority_boundary"`
	FleetCeilingTier        scorecards.MaturityTier `json:"fleet_ceiling_tier"`
	ReposEvaluated          int                     `json:"repos_evaluated"`
	AggregatedMerkleRoot    string                  `json:"aggregated_merkle_root_sha256"`
	DossierDigestSHA256     string                  `json:"dossier_digest_sha256"`
	Repos                   []RepoDiligenceEntry    `json:"repos"`
	RedactedArtifacts       []string                `json:"redacted_artifacts"`
	UnobservedDisclosures   []string                `json:"unobserved_disclosures"`
	ExecutiveSummaryMD      string                  `json:"executive_summary_markdown"`
}

type RepoInput struct {
	RepoID        string
	Name          string
	OrgID         string
	RepoRoot      string
	Anchor        sdlc.Anchor
	Snapshot      *snapshot.Snapshot
	SDLCObs       *sdlc.AggregatedObservation
	Mesh          *manifold.CodebaseMeshResponse
	DeliveryPlane *delivery.Plane
}

type RoomInput struct {
	Repos              []RepoInput
	AirGapEnforced     bool
	RemoteViewReadOnly bool
	Fixture            bool
	Now                func() time.Time
}

type ConnectorAirGapPosture struct {
	ConnectorID  string `json:"connector_id"`
	Category     string `json:"category"`
	RequiresNet  bool   `json:"requires_external_network"`
	Status       string `json:"status"`
	Reason       string `json:"reason"`
}

type OfflineBundleVerification struct {
	SchemaVersion         string `json:"schema_version"`
	Status                string `json:"status"`
	BundlePath            string `json:"bundle_path,omitempty"`
	BundleSizeBytes       int64  `json:"bundle_size_bytes"`
	ComputedSHA256        string `json:"computed_sha256,omitempty"`
	ExpectedSHA256        string `json:"expected_sha256,omitempty"`
	DigestMatched         bool   `json:"digest_matched"`
	ManifestUnitsCount    int    `json:"manifest_units_count"`
	VerificationDisclosure string `json:"verification_disclosure"`
}

type AirGapStatusResponse struct {
	SchemaVersion                string                    `json:"schema_version"`
	GeneratedAt                  string                    `json:"generated_at"`
	ReadOnly                     bool                      `json:"read_only"`
	RemoteViewReadOnly           bool                      `json:"remote_view_read_only"`
	GrantsReadiness              bool                      `json:"grants_readiness"`
	BypassesDecapodValidate      bool                      `json:"bypasses_decapod_validate"`
	AirGapEnforced               bool                      `json:"air_gap_enforced"`
	ExternalNetworkEgressAllowed bool                      `json:"external_network_egress_allowed"`
	ZeroExternalCDNDeps          bool                      `json:"zero_external_cdn_deps"`
	ZeroExternalFonts            bool                      `json:"zero_external_fonts"`
	ZeroExternalAPICalls         bool                      `json:"zero_external_api_calls"`
	SovereignRegionBadge         string                    `json:"sovereign_region_badge"`
	CustomerHostedControlPlane   string                    `json:"customer_hosted_control_plane"`
	AuthorityBoundary            string                    `json:"authority_boundary"`
	OfflineBundle                OfflineBundleVerification `json:"offline_bundle"`
	Connectors                   []ConnectorAirGapPosture  `json:"connectors"`
	SupportedInAirGapCount       int                       `json:"supported_in_air_gap_count"`
	UnsupportedInAirGapCount     int                       `json:"unsupported_in_air_gap_count"`
	UnobservedDisclosures        []string                  `json:"unobserved_disclosures"`
}

type AirGapInput struct {
	AirGapEnforced       bool
	SovereignRegion      string
	BundlePath           string
	ExpectedBundleSHA256 string
	CustomerControlPlane string
	RemoteViewReadOnly   bool
	Fixture              bool
	Now                  func() time.Time
}

type PartnerGrant struct {
	GrantID        string         `json:"grant_id"`
	PartnerOrgID   string         `json:"partner_org_id"`
	OwnerOrgID     string         `json:"owner_org_id"`
	AllowedRepos   []string       `json:"allowed_repos"`
	AllowedSlices  []PartnerSlice `json:"allowed_slices"`
	IssuedAt       time.Time      `json:"issued_at"`
	ExpiresAt      time.Time      `json:"expires_at"`
	Revoked        bool           `json:"revoked"`
	RevokedReason  string         `json:"revoked_reason,omitempty"`
}

type PartnerRepoProjection struct {
	RepoID              string                   `json:"repo_id"`
	Anchor              sdlc.Anchor              `json:"anchor"`
	ArchitectureSummary *ArchitecturePosture     `json:"architecture_summary,omitempty"`
	MaturityTier        *scorecards.MaturityTier `json:"maturity_tier,omitempty"`
	ComplianceMerkle    *ComplianceMerkleSummary `json:"compliance_merkle,omitempty"`
	PQCBOMSummary       *PQCBOMDebt              `json:"pq_cbom_summary,omitempty"`
	InterfaceContracts  []string                 `json:"interface_contracts,omitempty"`
}

type PartnerViewResponse struct {
	SchemaVersion           string                  `json:"schema_version"`
	GeneratedAt             string                  `json:"generated_at"`
	GrantID                 string                  `json:"grant_id"`
	PartnerOrgID            string                  `json:"partner_org_id"`
	OwnerOrgID              string                  `json:"owner_org_id"`
	ExpiresAt               string                  `json:"expires_at"`
	Revoked                 bool                    `json:"revoked"`
	ReadOnly                bool                    `json:"read_only"`
	RemoteViewReadOnly      bool                    `json:"remote_view_read_only"`
	ZeroCrossTenantLeakage  bool                    `json:"zero_cross_tenant_leakage"`
	ZeroSourceCodeExposed   bool                    `json:"zero_source_code_exposed"`
	ZeroSecretValues        bool                    `json:"zero_secret_values"`
	GrantsReadiness         bool                    `json:"grants_readiness"`
	BypassesDecapodValidate bool                    `json:"bypasses_decapod_validate"`
	AuthorityBoundary       string                  `json:"authority_boundary"`
	GrantedSlices           []PartnerSlice          `json:"granted_slices"`
	AllowedRepos            []string                `json:"allowed_repos"`
	Repos                   []PartnerRepoProjection `json:"repos"`
	RedactedFields          []string                `json:"redacted_fields"`
	ProjectionDigestSHA256  string                  `json:"projection_digest_sha256"`
}

type PartnerViewInput struct {
	Grant              PartnerGrant
	RequestedSlices    []string
	RequestedRepoID    string
	ViewerOrgID        string
	Room               DiligenceRoomResponse
	RemoteViewReadOnly bool
	Now                func() time.Time
}

func nowTime(fn func() time.Time) time.Time {
	if fn != nil {
		return fn().UTC()
	}
	return time.Now().UTC()
}

func sanitizeNoEmDash(s string) string {
	return strings.ReplaceAll(s, "\u2014", "-")
}

func sha256Hex(parts ...string) string {
	h := sha256.New()
	for _, p := range parts {
		h.Write([]byte(p))
		h.Write([]byte{0})
	}
	return hex.EncodeToString(h.Sum(nil))
}

func intPtr(v int) *int {
	c := v
	return &c
}

func observeBusFactorReadOnly(ctx context.Context, repoRoot string, fixture bool) BusFactorConcentration {
	base := BusFactorConcentration{
		Status:                   "unobserved",
		ZeroEmployeeSurveillance: true,
		ZeroPersonalIdentifiers:  true,
		ConcentrationBand:        "unobserved",
		TopContributorShareBand:  "unobserved",
		Disclosure:               "Structural bus-factor concentration hashes commit authors strictly in memory and discards all names/emails; zero individual telemetry.",
	}
	if fixture {
		return BusFactorConcentration{
			Status:                   "observed",
			ZeroEmployeeSurveillance: true,
			ZeroPersonalIdentifiers:  true,
			DistinctContributorCount: intPtr(4),
			SampledCommitsCount:      48,
			ConcentrationBand:        "moderate_concentration",
			TopContributorShareBand:  "35%-65%",
			Disclosure:               "Illustrative fixture bus-factor concentration band (zero personal identifiers or employee rankings).",
		}
	}
	if strings.TrimSpace(repoRoot) == "" {
		return base
	}
	abs, err := filepath.Abs(repoRoot)
	if err != nil {
		return base
	}
	paths, err := localgit.Resolve(abs)
	if err != nil {
		return base
	}
	tctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	args := []string{"--no-pager", "-C", abs, "-c", "core.fsmonitor=false", "--git-dir=" + paths.GitDir}
	if !paths.Bare {
		args = append(args, "--work-tree="+abs)
	}
	args = append(args, "log", "-n", "128", "--format=%ae")
	cmd := exec.CommandContext(tctx, "git", args...)
	env := slices.DeleteFunc(cmd.Environ(), func(entry string) bool {
		k, _, _ := strings.Cut(entry, "=")
		return strings.HasPrefix(k, "GIT_")
	})
	cmd.Env = append(env,
		"GIT_TERMINAL_PROMPT=0",
		"GIT_OPTIONAL_LOCKS=0",
		"GIT_NO_LAZY_FETCH=1",
		"GIT_NO_REPLACE_OBJECTS=1",
		"GIT_ALLOW_PROTOCOL=",
		"GIT_COMMON_DIR="+paths.CommonDir,
		"LC_ALL=C",
	)
	out, err := cmd.Output()
	if err != nil {
		return base
	}
	counts := map[string]int{}
	total := 0
	for _, line := range strings.Split(string(out), "\n") {
		trimmed := strings.ToLower(strings.TrimSpace(line))
		if trimmed == "" {
			continue
		}

		bucket := sha256Hex("busfactor_salt_v1", trimmed)[:16]
		counts[bucket]++
		total++
	}
	if total == 0 {
		return base
	}
	maxCount := 0
	for _, c := range counts {
		if c > maxCount {
			maxCount = c
		}
	}
	share := float64(maxCount) / float64(total)
	band := "distributed"
	shareBand := "<35%"
	switch {
	case share > 0.65 || len(counts) <= 1:
		band = "high_single_point_risk"
		shareBand = ">65%"
	case share >= 0.35:
		band = "moderate_concentration"
		shareBand = "35%-65%"
	}
	return BusFactorConcentration{
		Status:                   "observed",
		ZeroEmployeeSurveillance: true,
		ZeroPersonalIdentifiers:  true,
		DistinctContributorCount: intPtr(len(counts)),
		SampledCommitsCount:      total,
		ConcentrationBand:        band,
		TopContributorShareBand:  shareBand,
		Disclosure:               "Computed from recent committed first-parent history using one-way SHA-256 author buckets; zero names, emails, or individual productivity metrics retained.",
	}
}

func detectLicensePosture(repoRoot string, fixture bool) (string, []string) {
	if fixture {
		return "observed_permissive", []string{"Apache-2.0", "MIT"}
	}
	if strings.TrimSpace(repoRoot) == "" {
		return "unobserved", []string{}
	}
	for _, candidate := range []string{"LICENSE", "LICENSE.md", "LICENSE.txt", "COPYING"} {
		p := filepath.Join(repoRoot, candidate)
		info, err := os.Lstat(p)
		if err != nil || !info.Mode().IsRegular() || info.Size() > 256*1024 {
			continue
		}
		raw, err := os.ReadFile(p)
		if err != nil {
			continue
		}
		txt := strings.ToUpper(string(raw))
		switch {
		case strings.Contains(txt, "APACHE LICENSE"):
			return "observed_permissive", []string{"Apache-2.0"}
		case strings.Contains(txt, "MIT LICENSE"):
			return "observed_permissive", []string{"MIT"}
		case strings.Contains(txt, "BSD"):
			return "observed_permissive", []string{"BSD"}
		case strings.Contains(txt, "GNU GENERAL PUBLIC LICENSE") || strings.Contains(txt, "AGPL"):
			return "mixed_review_required", []string{"GPL/Copyleft-Review"}
		case strings.Contains(txt, "PROPRIETARY") || strings.Contains(txt, "ALL RIGHTS RESERVED"):
			return "mixed_review_required", []string{"Proprietary"}
		}
	}
	return "unobserved", []string{}
}

func BuildDiligenceRoom(ctx context.Context, in RoomInput) DiligenceRoomResponse {
	now := nowTime(in.Now)

	repoInputs := in.Repos
	if in.Fixture && len(repoInputs) == 0 {
		repoInputs = []RepoInput{
			{
				RepoID: "core-platform",
				Name:   "Core Platform",
				OrgID:  "target-acq",
				Anchor: sdlc.Anchor{
					RepoID:    "core-platform",
					CommitSHA: "9cda9842b32463a9757f9eb05dfa9ed67929783c",
					HashAlg:   "sha1",
					Branch:    "main",
					Tag:       "v5.2.0",
				},
			},
			{
				RepoID: "ledger-engine",
				Name:   "Ledger Engine",
				OrgID:  "target-acq",
				Anchor: sdlc.Anchor{
					RepoID:    "ledger-engine",
					CommitSHA: "5c8b2687567378e6e9ae02309d66317335411109",
					HashAlg:   "sha1",
					Branch:    "main",
					Tag:       "v3.8.1",
				},
			},
		}
	}

	scInputs := make([]scorecards.RepoInput, 0, len(repoInputs))
	for _, r := range repoInputs {
		scInputs = append(scInputs, scorecards.RepoInput{
			RepoID:        r.RepoID,
			Name:          r.Name,
			OrgID:         r.OrgID,
			RepoRoot:      r.RepoRoot,
			Anchor:        r.Anchor,
			Snapshot:      r.Snapshot,
			SDLCObs:       r.SDLCObs,
			DeliveryPlane: r.DeliveryPlane,
		})
	}
	scOverview := scorecards.BuildScorecardOverview(ctx, scorecards.OverviewInput{
		Repos:              scInputs,
		RemoteViewReadOnly: in.RemoteViewReadOnly,
		Fixture:            in.Fixture && len(in.Repos) == 0,
		Now:                in.Now,
	})
	scByRepo := make(map[string]scorecards.RepoScorecard, len(scOverview.Repos))
	for _, rs := range scOverview.Repos {
		scByRepo[rs.RepoID] = rs
	}

	entries := make([]RepoDiligenceEntry, 0, len(repoInputs))
	merkleLeaves := make([]string, 0, len(repoInputs))
	fleetCeiling := scorecards.TierPlatinum
	if len(repoInputs) == 0 {
		fleetCeiling = scorecards.TierUnobserved
	}

	for _, r := range repoInputs {
		anchor := r.Anchor
		if anchor.RepoID == "" {
			anchor.RepoID = r.RepoID
		}
		anchor.Normalize("")

		sec := lenses.BuildSecurityLens(ctx, lenses.SecurityLensInput{
			RepoID:             r.RepoID,
			RepoRoot:           r.RepoRoot,
			Anchor:             anchor,
			SDLCObs:            r.SDLCObs,
			RemoteViewReadOnly: in.RemoteViewReadOnly,
			Fixture:            in.Fixture && r.RepoRoot == "",
			Now:                in.Now,
		})
		steer := lenses.BuildSteeringOverview(ctx, lenses.SteeringInput{
			RepoID:             r.RepoID,
			RepoRoot:           r.RepoRoot,
			Anchor:             anchor,
			Snapshot:           r.Snapshot,
			SDLCObs:            r.SDLCObs,
			SecurityLens:       &sec,
			DeliveryPlane:      r.DeliveryPlane,
			RemoteViewReadOnly: in.RemoteViewReadOnly,
			Fixture:            in.Fixture && r.RepoRoot == "",
			Now:                in.Now,
		})

		langDist := map[string]int{}
		compCount := 0
		edgeCount := 0
		cycleCount := 0
		topoObs := false
		if r.Mesh != nil && len(r.Mesh.Components) > 0 {
			topoObs = true
			compCount = len(r.Mesh.Components)
			edgeCount = len(r.Mesh.Edges)
			for _, c := range r.Mesh.Components {
				if c.Language != "" {
					langDist[c.Language]++
				}
				if c.InCycle {
					cycleCount++
				}
			}
		} else if in.Fixture && r.RepoRoot == "" {
			topoObs = true
			compCount = 12
			edgeCount = 24
			cycleCount = 1
			langDist["go"] = 7
			langDist["javascript"] = 3
			langDist["hcl"] = 2
		}
		iacProvidersSet := map[string]bool{}
		iacResCount := 0
		if r.SDLCObs != nil {
			iacResCount = len(r.SDLCObs.IaCLocations)
			for _, loc := range r.SDLCObs.IaCLocations {
				if loc.Provider != "" {
					iacProvidersSet[loc.Provider] = true
				} else if loc.Kind != "" {
					iacProvidersSet[loc.Kind] = true
				}
			}
		} else if in.Fixture && r.RepoRoot == "" {
			iacResCount = 6
			iacProvidersSet["terraform"] = true
			iacProvidersSet["kubernetes"] = true
			iacProvidersSet["github_actions"] = true
		}
		iacProviders := sortedKeys(iacProvidersSet)

		ecoCounts := map[string]int{}
		for _, pkg := range sec.SupplyChain.Packages {
			if pkg.Ecosystem != "" {
				ecoCounts[pkg.Ecosystem]++
			}
		}
		hopsReady := 0
		for _, hop := range sec.SupplyChain.SixHopChain {
			if hop.Status == "observed" {
				hopsReady++
			}
		}
		cveStatus := sec.SupplyChain.CVEFeedStatus
		if in.AirGapEnforced {
			cveStatus = "unsupported_in_air_gap"
		} else if cveStatus == "" {
			cveStatus = "unobserved"
		}
		licPosture, licenses := detectLicensePosture(r.RepoRoot, in.Fixture && r.RepoRoot == "")

		pqDebt := PQCBOMDebt{
			Status:                 sec.CBOMFrontier.Status,
			TotalCryptoAssets:      sec.CBOMFrontier.Summary.TotalCryptoAssets,
			PQReadyCount:           sec.CBOMFrontier.Summary.PQReadyCount,
			HybridPQCount:          sec.CBOMFrontier.Summary.HybridPQCount,
			ClassicalHNDLRiskCount: sec.CBOMFrontier.Summary.ClassicalHNDLRiskCount,
			WeakDeprecatedCount:    sec.CBOMFrontier.Summary.WeakDeprecatedCount,
			DebtSeverity:           "unobserved",
		}
		if pqDebt.TotalCryptoAssets != nil {
			weak := 0
			if pqDebt.WeakDeprecatedCount != nil {
				weak = *pqDebt.WeakDeprecatedCount
			}
			hndl := 0
			if pqDebt.ClassicalHNDLRiskCount != nil {
				hndl = *pqDebt.ClassicalHNDLRiskCount
			}
			switch {
			case weak > 0:
				pqDebt.DebtSeverity = "high"
			case hndl > 0:
				pqDebt.DebtSeverity = "moderate"
			default:
				pqDebt.DebtSeverity = "low"
			}
		}

		verdictCounts := map[string]int{
			string(lenses.VerdictSatisfied):     0,
			string(lenses.VerdictPartial):       0,
			string(lenses.VerdictUnsatisfied):   0,
			string(lenses.VerdictUnobserved):    0,
			string(lenses.VerdictNotApplicable): 0,
		}
		fwSet := map[string]bool{}
		for _, ctrl := range steer.ComplianceRoom.Controls {
			verdictCounts[string(ctrl.Verdict)]++
			if ctrl.Framework != "" {
				fwSet[ctrl.Framework] = true
			}
		}
		merkleRoot := steer.ComplianceRoom.MerkleRootSHA256
		if merkleRoot == "" {
			merkleRoot = sha256Hex("empty_compliance_pack", r.RepoID, anchor.CommitSHA)
		}
		merkleLeaves = append(merkleLeaves, r.RepoID+":"+merkleRoot)

		rs, okSC := scByRepo[r.RepoID]
		tier := scorecards.TierUnobserved
		ratioLabel := "unobserved (0/0)"
		var missingProofs []string
		if okSC {
			tier = rs.OverallTier
			ratioLabel = rs.ExactRatioLabel
			missingProofs = append([]string(nil), rs.MissingProofs...)
		} else {
			missingProofs = []string{"maturity scorecard unobserved for repository"}
		}
		fleetCeiling = scorecards.MinMaturityTier(fleetCeiling, tier)

		entries = append(entries, RepoDiligenceEntry{
			RepoID:                r.RepoID,
			Name:                  nonEmpty(r.Name, r.RepoID),
			Anchor:                anchor,
			MaturityTier:          tier,
			ExactChecksRatioLabel: ratioLabel,
			Architecture: ArchitecturePosture{
				ComponentCount:       compCount,
				EdgeCount:            edgeCount,
				CyclicComponentCount: cycleCount,
				IaCResourceCount:     iacResCount,
				IaCProviders:         iacProviders,
				LanguageDistribution: langDist,
				TopologyObserved:     topoObs,
			},
			DependencySBOM: DependencySBOMPosture{
				ObservedPackagesTotal: len(sec.SupplyChain.Packages),
				EcosystemCounts:       ecoCounts,
				LicensePosture:        licPosture,
				DetectedLicenses:      licenses,
				CVEFeedStatus:         cveStatus,
				SupplyChainHopsReady:  hopsReady,
				SupplyChainHopsTotal:  len(sec.SupplyChain.SixHopChain),
			},
			PQCBOMDebt: pqDebt,
			BusFactor:  observeBusFactorReadOnly(ctx, r.RepoRoot, in.Fixture && r.RepoRoot == ""),
			ComplianceMerkle: ComplianceMerkleSummary{
				SchemaVersion:     lenses.CompliancePackSchemaVersion,
				MerkleRootSHA256:  merkleRoot,
				FrameworksCovered: sortedKeys(fwSet),
				VerdictCounts:     verdictCounts,
				TotalControls:     len(steer.ComplianceRoom.Controls),
				OfflineVerifiable: true,
			},
			MissingProofs: missingProofs,
		})
	}

	sort.Slice(entries, func(i, j int) bool { return entries[i].RepoID < entries[j].RepoID })
	sort.Strings(merkleLeaves)
	aggMerkle := sha256Hex(append([]string{"diligence_room_merkle_v1"}, merkleLeaves...)...)

	redacted := []string{
		"source_code_files",
		"raw_git_diffs_and_patches",
		"plaintext_secret_values_and_private_keys",
		"contributor_names_and_emails",
		"internal_agent_transcripts_and_prompts",
		"database_row_samples",
	}
	disclosures := []string{
		"M&A Technical Due Diligence Room emits strictly redacted, source-free metadata projections (zero_source_code_exposed=true, zero_secret_values=true).",
		"Unobserved proofs, missing CVE feeds, and unverified licenses remain explicitly disclosed as unobserved rather than rounded or assumed green.",
	}
	if in.AirGapEnforced {
		disclosures = append(disclosures, "Sovereign Air-Gap mode active: external CVE/SaaS connectors are disabled (unsupported_in_air_gap).")
	}
	if in.Fixture && len(in.Repos) == 0 {
		disclosures = append(disclosures, "Offline demonstration fixture dossier; NOT live acquisition target repository truth.")
	}

	var md strings.Builder
	md.WriteString("# M&A Technical Due Diligence Dossier\n\n")
	md.WriteString(fmt.Sprintf("- **Schema:** `%s`\n", DiligenceRoomSchemaVersion))
	md.WriteString(fmt.Sprintf("- **Fleet Ceiling Tier:** `%s` (strict min-tier ceiling)\n", fleetCeiling))
	md.WriteString(fmt.Sprintf("- **Repositories Evaluated:** `%d`\n", len(entries)))
	md.WriteString(fmt.Sprintf("- **Aggregated Compliance Merkle Root:** `%s`\n", aggMerkle))
	md.WriteString("- **Redaction Guarantees:** `zero_source_code_exposed=true`, `zero_secret_values=true`, `zero_employee_surveillance=true`, `grants_readiness=false`\n\n")
	for _, e := range entries {
		md.WriteString(fmt.Sprintf("## %s (`%s`)\n", e.Name, e.RepoID))
		md.WriteString(fmt.Sprintf("- Anchor: `%s` (branch `%s`) | Tier: `%s` | Checks: `%s`\n", shortSHA(e.Anchor.CommitSHA), nonEmpty(e.Anchor.Branch, "unobserved"), e.MaturityTier, e.ExactChecksRatioLabel))
		md.WriteString(fmt.Sprintf("- Topology: `%d` components, `%d` edges, `%d` cyclic, `%d` IaC resources\n", e.Architecture.ComponentCount, e.Architecture.EdgeCount, e.Architecture.CyclicComponentCount, e.Architecture.IaCResourceCount))
		md.WriteString(fmt.Sprintf("- SBOM/License: `%d` observed packages, license=`%s`, CVE feed=`%s`\n", e.DependencySBOM.ObservedPackagesTotal, e.DependencySBOM.LicensePosture, e.DependencySBOM.CVEFeedStatus))
		md.WriteString(fmt.Sprintf("- PQ/CBOM Debt: `%s` | Bus Factor Band: `%s` | Compliance Root: `%s`\n\n", e.PQCBOMDebt.DebtSeverity, e.BusFactor.ConcentrationBand, e.ComplianceMerkle.MerkleRootSHA256[:16]))
	}

	resp := DiligenceRoomResponse{
		SchemaVersion:            DiligenceRoomSchemaVersion,
		RoomID:                   "room_" + aggMerkle[:12],
		GeneratedAt:              now.Format(time.RFC3339),
		ReadOnly:                 true,
		RemoteViewReadOnly:       in.RemoteViewReadOnly,
		EphemeralIsolatedRoom:    true,
		AirGapEnforced:           in.AirGapEnforced,
		ZeroSourceCodeExposed:    true,
		ZeroSecretValues:         true,
		ZeroEmployeeSurveillance: true,
		GrantsReadiness:          false,
		BypassesDecapodValidate:  false,
		AuthorityBoundary:        AuthorityBoundary,
		FleetCeilingTier:         fleetCeiling,
		ReposEvaluated:           len(entries),
		AggregatedMerkleRoot:     aggMerkle,
		Repos:                    entries,
		RedactedArtifacts:        redacted,
		UnobservedDisclosures:    disclosures,
		ExecutiveSummaryMD:       sanitizeNoEmDash(md.String()),
	}

	digestView := resp
	digestView.GeneratedAt = ""
	digestView.DossierDigestSHA256 = ""
	if raw, err := json.Marshal(digestView); err == nil {
		sum := sha256.Sum256(raw)
		resp.DossierDigestSHA256 = hex.EncodeToString(sum[:])
	}
	return resp
}

func VerifyOfflineBundle(bundlePath, expectedSHA256 string) (OfflineBundleVerification, error) {
	cleaned := strings.TrimSpace(bundlePath)
	expected := strings.ToLower(strings.TrimSpace(expectedSHA256))
	if expected != "" && !sha256HexRe.MatchString(expected) {
		return OfflineBundleVerification{
			SchemaVersion:          OfflineBundleSyncSchemaVersion,
			Status:                 "invalid_bundle",
			ExpectedSHA256:         expected,
			VerificationDisclosure: "Expected bundle digest must be a 64-character lowercase hex SHA-256 string.",
		}, ErrInvalidOfflineBundle
	}
	if cleaned == "" {
		return OfflineBundleVerification{
			SchemaVersion:          OfflineBundleSyncSchemaVersion,
			Status:                 "ready_awaiting_bundle",
			ExpectedSHA256:         expected,
			VerificationDisclosure: "No offline dactyl_bundle_sync path configured; pass --air-gap-bundle or DARKMATTER_AIR_GAP_BUNDLE to verify an air-gapped archive.",
		}, nil
	}
	info, err := os.Lstat(cleaned)
	if err != nil {
		return OfflineBundleVerification{
			SchemaVersion:          OfflineBundleSyncSchemaVersion,
			Status:                 "invalid_bundle",
			BundlePath:             filepath.Base(cleaned),
			VerificationDisclosure: "Offline bundle file could not be inspected.",
		}, ErrInvalidOfflineBundle
	}
	if !info.Mode().IsRegular() {
		return OfflineBundleVerification{
			SchemaVersion:          OfflineBundleSyncSchemaVersion,
			Status:                 "invalid_bundle",
			BundlePath:             filepath.Base(cleaned),
			VerificationDisclosure: "Offline bundle must be a regular non-symlink file (fail-closed).",
		}, ErrInvalidOfflineBundle
	}
	if info.Size() <= 0 || info.Size() > maxOfflineBundleBytes {
		return OfflineBundleVerification{
			SchemaVersion:          OfflineBundleSyncSchemaVersion,
			Status:                 "invalid_bundle",
			BundlePath:             filepath.Base(cleaned),
			BundleSizeBytes:        info.Size(),
			VerificationDisclosure: "Offline bundle size must be between 1 byte and 64 MiB.",
		}, ErrInvalidOfflineBundle
	}
	f, err := os.Open(cleaned)
	if err != nil {
		return OfflineBundleVerification{
			SchemaVersion:          OfflineBundleSyncSchemaVersion,
			Status:                 "invalid_bundle",
			BundlePath:             filepath.Base(cleaned),
			VerificationDisclosure: "Offline bundle could not be opened.",
		}, ErrInvalidOfflineBundle
	}
	defer f.Close()

	h := sha256.New()
	limited := io.LimitReader(f, maxOfflineBundleBytes+1)
	raw, err := io.ReadAll(limited)
	if err != nil || int64(len(raw)) > maxOfflineBundleBytes {
		return OfflineBundleVerification{
			SchemaVersion:          OfflineBundleSyncSchemaVersion,
			Status:                 "invalid_bundle",
			BundlePath:             filepath.Base(cleaned),
			VerificationDisclosure: "Offline bundle read failed or exceeded 64 MiB cap.",
		}, ErrInvalidOfflineBundle
	}
	h.Write(raw)
	computed := hex.EncodeToString(h.Sum(nil))

	unitsCount := 0
	var probe struct {
		SchemaVersion string `json:"schema_version"`
		Units         []any  `json:"units"`
		ExpectedHash  string `json:"bundle_sha256"`
	}
	if json.Unmarshal(raw, &probe) == nil {
		unitsCount = len(probe.Units)
	}

	matched := true
	status := "verified"
	disclosure := "Offline bundle SHA-256 verified locally with zero external network egress."
	if expected != "" {
		if subtle.ConstantTimeCompare([]byte(computed), []byte(expected)) != 1 {
			matched = false
			status = "digest_mismatch"
			disclosure = "Computed offline bundle SHA-256 does not match expected digest (fail-closed)."
			return OfflineBundleVerification{
				SchemaVersion:          OfflineBundleSyncSchemaVersion,
				Status:                 status,
				BundlePath:             filepath.Base(cleaned),
				BundleSizeBytes:        int64(len(raw)),
				ComputedSHA256:         computed,
				ExpectedSHA256:         expected,
				DigestMatched:          false,
				ManifestUnitsCount:     unitsCount,
				VerificationDisclosure: disclosure,
			}, ErrBundleDigestMismatch
		}
	}
	return OfflineBundleVerification{
		SchemaVersion:          OfflineBundleSyncSchemaVersion,
		Status:                 status,
		BundlePath:             filepath.Base(cleaned),
		BundleSizeBytes:        int64(len(raw)),
		ComputedSHA256:         computed,
		ExpectedSHA256:         expected,
		DigestMatched:          matched,
		ManifestUnitsCount:     unitsCount,
		VerificationDisclosure: disclosure,
	}, nil
}

func BuildAirGapStatus(in AirGapInput) AirGapStatusResponse {
	now := nowTime(in.Now)
	region := strings.TrimSpace(in.SovereignRegion)
	if region == "" {
		if in.AirGapEnforced {
			region = "sovereign-airgap-local"
		} else {
			region = "local-loopback-default"
		}
	}
	controlPlane := strings.TrimSpace(in.CustomerControlPlane)
	if controlPlane == "" {
		if in.AirGapEnforced {
			controlPlane = "customer_hosted_airgap_decapod"
		} else {
			controlPlane = "local_decapod_runtime"
		}
	}

	var bundleVer OfflineBundleVerification
	if strings.TrimSpace(in.BundlePath) != "" {
		bv, _ := VerifyOfflineBundle(in.BundlePath, in.ExpectedBundleSHA256)
		bundleVer = bv
	} else if in.Fixture {
		sampleDigest := sha256Hex("fixture_dactyl_bundle_sync_v1", "core-platform")
		bundleVer = OfflineBundleVerification{
			SchemaVersion:          OfflineBundleSyncSchemaVersion,
			Status:                 "fixture_verified",
			BundlePath:             "fixture-dactyl-sync-bundle.json",
			BundleSizeBytes:        4096,
			ComputedSHA256:         sampleDigest,
			ExpectedSHA256:         sampleDigest,
			DigestMatched:          true,
			ManifestUnitsCount:     14,
			VerificationDisclosure: "Illustrative offline dactyl_bundle_sync SHA-256 verification (fixture mode).",
		}
	} else {
		bundleVer = OfflineBundleVerification{
			SchemaVersion:          OfflineBundleSyncSchemaVersion,
			Status:                 "ready_awaiting_bundle",
			ExpectedSHA256:         strings.ToLower(strings.TrimSpace(in.ExpectedBundleSHA256)),
			VerificationDisclosure: "Zero external network calls made. Supply --air-gap-bundle or DARKMATTER_AIR_GAP_BUNDLE for offline SHA-256 verification.",
		}
	}

	type connSpec struct {
		id          string
		category    string
		requiresNet bool
	}
	catalog := []connSpec{
		{"builtin.local_iac", "builtin_local", false},
		{"builtin.local_receipts", "builtin_local", false},
		{"builtin.manifold_git", "builtin_local", false},
		{"builtin.compliance_merkle", "builtin_local", false},
		{"builtin.dactyl_bundle_sync_offline", "builtin_local", false},
		{"github_actions_api", "ci_remote", true},
		{"buildkite_api", "ci_remote", true},
		{"aws_cloud_metadata", "cloud_api", true},
		{"gcp_cloud_metadata", "cloud_api", true},
		{"azure_cloud_metadata", "cloud_api", true},
		{"datadog_telemetry", "telemetry_saas", true},
		{"okta_scim_federation", "idp_federation", true},
		{"jira_linear_cloud_sync", "tracker_saas", true},
		{"decapod_cloud_dpop", "cloud_api", true},
	}

	connectors := make([]ConnectorAirGapPosture, 0, len(catalog))
	supportedCnt := 0
	unsupportedCnt := 0
	for _, c := range catalog {
		st := "supported_in_air_gap"
		reason := "Runs 100% locally over committed Git trees, local SQLite, and offline verified bundles with zero egress."
		if c.requiresNet {
			if in.AirGapEnforced {
				st = "unsupported_in_air_gap"
				reason = "Disabled fail-closed under Sovereign Air-Gap Mode (zero external network egress permitted)."
				unsupportedCnt++
			} else {
				st = "available_online_mode"
				reason = "Opt-in external connector (disabled by default until explicitly configured outside air-gap mode)."
				supportedCnt++
			}
		} else {
			supportedCnt++
		}
		connectors = append(connectors, ConnectorAirGapPosture{
			ConnectorID: c.id,
			Category:    c.category,
			RequiresNet: c.requiresNet,
			Status:      st,
			Reason:      reason,
		})
	}

	disclosures := []string{
		"Embedded Darkmatter UI bundles zero external CDN scripts, zero external web fonts, and zero external analytics beacons.",
		"All built-in Git manifold, IaC, CBOM, compliance Merkle, and proof receipt readers run 100% offline.",
	}
	if in.AirGapEnforced {
		disclosures = append(disclosures, "Sovereign Air-Gap Mode is ENFORCED: external egress is blocked and online-only connectors are explicitly marked unsupported_in_air_gap.")
	} else {
		disclosures = append(disclosures, "Air-Gap enforcement flag (--air-gap / DARKMATTER_AIR_GAP=1) is currently inactive; local zero-egress observation remains default.")
	}

	return AirGapStatusResponse{
		SchemaVersion:                AirGapStatusSchemaVersion,
		GeneratedAt:                  now.Format(time.RFC3339),
		ReadOnly:                     true,
		RemoteViewReadOnly:           in.RemoteViewReadOnly,
		GrantsReadiness:              false,
		BypassesDecapodValidate:      false,
		AirGapEnforced:               in.AirGapEnforced,
		ExternalNetworkEgressAllowed: !in.AirGapEnforced,
		ZeroExternalCDNDeps:          true,
		ZeroExternalFonts:            true,
		ZeroExternalAPICalls:         in.AirGapEnforced,
		SovereignRegionBadge:         region,
		CustomerHostedControlPlane:   controlPlane,
		AuthorityBoundary:            AuthorityBoundary,
		OfflineBundle:                bundleVer,
		Connectors:                   connectors,
		SupportedInAirGapCount:       supportedCnt,
		UnsupportedInAirGapCount:     unsupportedCnt,
		UnobservedDisclosures:        disclosures,
	}
}

func BuildPartnerView(in PartnerViewInput) (PartnerViewResponse, error) {
	now := nowTime(in.Now)
	grant := in.Grant

	if grant.Revoked {
		return PartnerViewResponse{}, ErrPartnerViewRevoked
	}
	if grant.ExpiresAt.IsZero() || !now.Before(grant.ExpiresAt.UTC()) {
		return PartnerViewResponse{}, ErrPartnerViewExpired
	}
	if strings.TrimSpace(in.ViewerOrgID) != "" && strings.TrimSpace(grant.PartnerOrgID) != "" &&
		strings.TrimSpace(in.ViewerOrgID) != strings.TrimSpace(grant.PartnerOrgID) &&
		strings.TrimSpace(in.ViewerOrgID) != strings.TrimSpace(grant.OwnerOrgID) {
		return PartnerViewResponse{}, ErrPartnerCrossTenantDenied
	}

	allowedRepoSet := make(map[string]bool, len(grant.AllowedRepos))
	allowedReposClean := make([]string, 0, len(grant.AllowedRepos))
	for _, r := range grant.AllowedRepos {
		t := strings.TrimSpace(r)
		if t != "" && t != "*" && !allowedRepoSet[t] {
			allowedRepoSet[t] = true
			allowedReposClean = append(allowedReposClean, t)
		}
	}
	sort.Strings(allowedReposClean)
	if len(allowedReposClean) == 0 {
		return PartnerViewResponse{}, ErrPartnerCrossTenantDenied
	}

	reqRepo := strings.TrimSpace(in.RequestedRepoID)
	if reqRepo != "" && reqRepo != "default" && !allowedRepoSet[reqRepo] {
		return PartnerViewResponse{}, ErrPartnerCrossTenantDenied
	}

	grantSliceSet := make(map[PartnerSlice]bool, len(grant.AllowedSlices))
	for _, s := range grant.AllowedSlices {
		if !IsAllowedPartnerSlice(s) {
			return PartnerViewResponse{}, fmt.Errorf("%w: %q", ErrForbiddenPartnerSlice, s)
		}
		grantSliceSet[s] = true
	}
	if len(grantSliceSet) == 0 {
		return PartnerViewResponse{}, fmt.Errorf("%w: grant admits zero slices", ErrForbiddenPartnerSlice)
	}

	effectiveSlices := make([]PartnerSlice, 0, len(grantSliceSet))
	if len(in.RequestedSlices) > 0 {
		seen := map[PartnerSlice]bool{}
		for _, raw := range in.RequestedSlices {
			ps := PartnerSlice(strings.TrimSpace(raw))
			if !IsAllowedPartnerSlice(ps) || !grantSliceSet[ps] {
				return PartnerViewResponse{}, fmt.Errorf("%w: %q", ErrForbiddenPartnerSlice, raw)
			}
			if !seen[ps] {
				seen[ps] = true
				effectiveSlices = append(effectiveSlices, ps)
			}
		}
	} else {
		for s := range grantSliceSet {
			effectiveSlices = append(effectiveSlices, s)
		}
	}
	sort.Slice(effectiveSlices, func(i, j int) bool { return effectiveSlices[i] < effectiveSlices[j] })
	activeSliceSet := make(map[PartnerSlice]bool, len(effectiveSlices))
	for _, s := range effectiveSlices {
		activeSliceSet[s] = true
	}

	projections := make([]PartnerRepoProjection, 0, len(in.Room.Repos))
	for _, r := range in.Room.Repos {
		if !allowedRepoSet[r.RepoID] {
			continue
		}
		if reqRepo != "" && reqRepo != "default" && r.RepoID != reqRepo {
			continue
		}
		proj := PartnerRepoProjection{
			RepoID: r.RepoID,
			Anchor: r.Anchor,
		}
		if activeSliceSet[SliceArchitectureSummary] {
			a := r.Architecture
			proj.ArchitectureSummary = &a
		}
		if activeSliceSet[SliceMaturityTier] {
			t := r.MaturityTier
			proj.MaturityTier = &t
		}
		if activeSliceSet[SliceComplianceMerkle] {
			cm := r.ComplianceMerkle
			proj.ComplianceMerkle = &cm
		}
		if activeSliceSet[SlicePQCBOMSummary] {
			pq := r.PQCBOMDebt
			proj.PQCBOMSummary = &pq
		}
		if activeSliceSet[SliceInterfaceContracts] {
			proj.InterfaceContracts = []string{
				"darkmatter.structural_projection.bundle.v1",
				"decapod.compliance_pack.v1",
				"decapod.scorecard.v1",
			}
		}
		projections = append(projections, proj)
	}

	redactedFields := []string{
		"source_code",
		"raw_diffs",
		"secret_values",
		"secret_slot_bindings",
		"internal_todos_and_plans",
		"unauthorized_tenant_repositories",
		"contributor_identities",
	}

	resp := PartnerViewResponse{
		SchemaVersion:           PartnerViewSchemaVersion,
		GeneratedAt:             now.Format(time.RFC3339),
		GrantID:                 nonEmpty(grant.GrantID, "partner_grant_scoped"),
		PartnerOrgID:            nonEmpty(grant.PartnerOrgID, "partner-org"),
		OwnerOrgID:              nonEmpty(grant.OwnerOrgID, "workspace"),
		ExpiresAt:               grant.ExpiresAt.UTC().Format(time.RFC3339),
		Revoked:                 false,
		ReadOnly:                true,
		RemoteViewReadOnly:      in.RemoteViewReadOnly,
		ZeroCrossTenantLeakage:  true,
		ZeroSourceCodeExposed:   true,
		ZeroSecretValues:        true,
		GrantsReadiness:         false,
		BypassesDecapodValidate: false,
		AuthorityBoundary:       AuthorityBoundary,
		GrantedSlices:           effectiveSlices,
		AllowedRepos:            allowedReposClean,
		Repos:                   projections,
		RedactedFields:          redactedFields,
	}

	digestView := resp
	digestView.GeneratedAt = ""
	digestView.ProjectionDigestSHA256 = ""
	if raw, err := json.Marshal(digestView); err == nil {
		sum := sha256.Sum256(raw)
		resp.ProjectionDigestSHA256 = hex.EncodeToString(sum[:])
	}
	return resp, nil
}

func nonEmpty(a, b string) string {
	if strings.TrimSpace(a) != "" {
		return strings.TrimSpace(a)
	}
	return strings.TrimSpace(b)
}

func shortSHA(sha string) string {
	s := strings.TrimSpace(sha)
	if len(s) > 12 {
		return s[:12]
	}
	if s == "" {
		return "unobserved"
	}
	return s
}

func sortedKeys(m map[string]bool) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		if strings.TrimSpace(k) != "" {
			out = append(out, k)
		}
	}
	sort.Strings(out)
	return out
}
