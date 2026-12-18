package lenses

import (
	"context"
	"encoding/json"
	"fmt"
	"path"
	"regexp"
	"sort"
	"strings"
	"time"

	"github.com/DecapodLabs/darkmatter/internal/manifold"
	"github.com/DecapodLabs/darkmatter/internal/sdlc"
	"github.com/DecapodLabs/darkmatter/internal/sdlc/connectors"
	"github.com/DecapodLabs/darkmatter/internal/vaultbridge"
)

const (

	SecurityLensSchemaVersion = "darkmatter.security_lens.v1"

	SecretTopologySchemaVersion = "darkmatter.secret_topology.v1"

	CBOMFrontierSchemaVersion = "decapod.cbom.v1"

	SecurityAuthorityBoundary = "Darkmatter Security Lenses emit strictly read-only metadata projections (grants_readiness=false, zero_secret_values=true); plaintext secret values, private keys, and raw tokens are never read or returned."
)

type SecurityLensInput struct {
	RepoID             string
	RepoRoot           string
	Anchor             sdlc.Anchor
	SDLCObs            *sdlc.AggregatedObservation
	VaultStatus        *vaultbridge.StatusResponse
	QueryPURL          string
	QueryCVE           string
	RemoteViewReadOnly bool
	Fixture            bool
	Now                func() time.Time
}

type SecretStoreNode struct {
	StoreID        string `json:"store_id"`
	Provider       string `json:"provider"`
	Name           string `json:"name"`
	Health         string `json:"health"`
	SlotCount      int    `json:"slot_count"`
	ZeroValuesOnly bool   `json:"zero_values_only"`
}

type SecretBindingNode struct {
	BindingID         string      `json:"binding_id"`
	SlotName          string      `json:"slot_name"`
	StoreProvider     string      `json:"store_provider"`
	ComponentID       string      `json:"component_id"`
	SourcePath        string      `json:"source_path"`
	Line              int         `json:"line,omitempty"`
	Environments      []string    `json:"environments"`
	Principals        []string    `json:"principals"`
	Workloads         []string    `json:"workloads"`
	RotationState     string      `json:"rotation_state"`
	ScopePosture      string      `json:"scope_posture"`
	BlastRadiusCount  int         `json:"blast_radius_count"`
	ZeroPlaintextHeld bool        `json:"zero_plaintext_held"`
	Anchor            sdlc.Anchor `json:"anchor"`
}

type SecretBlastEdge struct {
	FromID   string `json:"from_id"`
	ToID     string `json:"to_id"`
	Relation string `json:"relation"`
	RiskFlag string `json:"risk_flag,omitempty"`
}

type SecretTopologySummary struct {
	StoresCount           int `json:"stores_count"`
	SlotsCount            int `json:"slots_count"`
	PrincipalsCount       int `json:"principals_count"`
	OverScopedCount       int `json:"over_scoped_count"`
	MissingInTargetCount  int `json:"missing_in_target_count"`
	RotationAtRiskCount   int `json:"rotation_at_risk_count"`
	UnobservedRotationCnt int `json:"unobserved_rotation_count"`
}

type SecretTopologyLens struct {
	SchemaVersion    string                `json:"schema_version"`
	ZeroSecretValues bool                  `json:"zero_secret_values"`
	Status           string                `json:"status"`
	Stores           []SecretStoreNode     `json:"stores"`
	Bindings         []SecretBindingNode   `json:"bindings"`
	Edges            []SecretBlastEdge     `json:"edges"`
	Summary          SecretTopologySummary `json:"summary"`
}

type CBOMFrontierEntry struct {
	ID              string      `json:"id"`
	Algorithm       string      `json:"algorithm"`
	Category        string      `json:"category"`
	FIPSStandard    string      `json:"fips_standard,omitempty"`
	MigrationTier   string      `json:"migration_tier"`
	TargetAlgorithm string      `json:"target_algorithm,omitempty"`
	HNDLExposure    bool        `json:"hndl_exposure"`
	QuantumSafe     bool        `json:"quantum_safe"`
	Severity        string      `json:"severity"`
	ComponentID     string      `json:"component_id"`
	Path            string      `json:"path"`
	Line            int         `json:"line,omitempty"`
	Anchor          sdlc.Anchor `json:"anchor"`
}

type CBOMFrontierSummary struct {
	PQReadyCount             *int `json:"pq_ready_count"`
	HybridPQCount            *int `json:"hybrid_pq_count"`
	SymmetricSafeCount       *int `json:"symmetric_safe_count"`
	ClassicalHNDLRiskCount   *int `json:"classical_hndl_risk_count"`
	WeakDeprecatedCount      *int `json:"weak_deprecated_count"`
	TotalCryptoAssets        *int `json:"total_crypto_assets"`
	HNDLSensitiveWorkloads   int  `json:"hndl_sensitive_workloads"`
	FIPS203MLKEMDetected     int  `json:"fips_203_mlkem_detected"`
	FIPS204MLDSADetected     int  `json:"fips_204_mldsa_detected"`
	FIPS205SLHDSADetected    int  `json:"fips_205_slhdsa_detected"`
}

type CBOMFrontierLens struct {
	SchemaVersion string              `json:"schema_version"`
	Status        string              `json:"status"`
	Entries       []CBOMFrontierEntry `json:"entries"`
	Summary       CBOMFrontierSummary `json:"summary"`
}

type ProvenanceTier7 string

const (
	TierProdRunningVulnerable    ProvenanceTier7 = "prod_running_vulnerable"
	TierStagingRunningVulnerable ProvenanceTier7 = "staging_running_vulnerable"
	TierBuiltNotDeployed         ProvenanceTier7 = "built_not_deployed"
	TierDevOnlyTransitive        ProvenanceTier7 = "dev_only_transitive"
	TierVEXNotReachable          ProvenanceTier7 = "vex_not_reachable"
	TierPatchedVerified          ProvenanceTier7 = "patched_verified"
	TierStaleUnobserved          ProvenanceTier7 = "stale_unobserved"
)

type SupplyChainHop struct {
	HopIndex   int    `json:"hop_index"`
	Stage      string `json:"stage"`
	Status     string `json:"status"`
	DigestOrID string `json:"digest_or_id,omitempty"`
	Source     string `json:"source,omitempty"`
	Detail     string `json:"detail"`
}

type SupplyChainPackage struct {
	PURL           string          `json:"purl"`
	Ecosystem      string          `json:"ecosystem"`
	Name           string          `json:"name"`
	Version        string          `json:"version"`
	Direct         bool            `json:"direct"`
	ManifestPath   string          `json:"manifest_path"`
	ComponentID    string          `json:"component_id"`
	ProvenanceTier ProvenanceTier7 `json:"provenance_tier"`
	CVEStatus      string          `json:"cve_status"`
	AdvisoryIDs    []string        `json:"advisory_ids"`
}

type SupplyChainLens struct {
	Status                string               `json:"status"`
	QueryPURL             string               `json:"query_purl,omitempty"`
	QueryCVE              string               `json:"query_cve,omitempty"`
	CVEFeedStatus         string               `json:"cve_feed_status"`
	SixHopChain           []SupplyChainHop     `json:"six_hop_chain"`
	ObservedHopsCount     int                  `json:"observed_hops_count"`
	TotalHopsCount        int                  `json:"total_hops_count"`
	UnobservedGapReasons  []string             `json:"unobserved_gap_reasons"`
	Packages              []SupplyChainPackage `json:"packages"`
	TotalPackagesObserved *int                 `json:"total_packages_observed"`
	TierCounts            map[string]int       `json:"tier_counts"`
}

type DataSchemaAsset struct {
	AssetID        string      `json:"asset_id"`
	Kind           string      `json:"kind"`
	Path           string      `json:"path"`
	ComponentID    string      `json:"component_id"`
	Entities       []string    `json:"entities"`
	Compatibility  string      `json:"compatibility"`
	CompatReason   string      `json:"compat_reason"`
	RLSPosture     string      `json:"rls_posture"`
	PIIFieldNames  []string    `json:"pii_field_names"`
	ConsumerComps  []string    `json:"consumer_components"`
	EgressBoundary string      `json:"egress_boundary"`
	Anchor         sdlc.Anchor `json:"anchor"`
}

type DataLineageLens struct {
	Status                string            `json:"status"`
	Assets                []DataSchemaAsset `json:"assets"`
	TotalSchemas          int               `json:"total_schemas"`
	BreakingMigrations    int               `json:"breaking_migrations"`
	RLSMissingCount       int               `json:"rls_missing_count"`
	PIISchemaCount        int               `json:"pii_schema_count"`
	ZeroRowDataSampled    bool              `json:"zero_row_data_sampled"`
}

type SecurityLensResponse struct {
	SchemaVersion      string             `json:"schema_version"`
	GeneratedAt        string             `json:"generated_at"`
	ReadOnly           bool               `json:"read_only"`
	GrantsReadiness    bool               `json:"grants_readiness"`
	ZeroSecretValues   bool               `json:"zero_secret_values"`
	RemoteViewReadOnly bool               `json:"remote_view_read_only"`
	AuthorityBoundary  string             `json:"authority_boundary"`
	Repository         string             `json:"repository"`
	Anchor             sdlc.Anchor        `json:"anchor"`
	SecretTopology     SecretTopologyLens `json:"secret_topology"`
	CBOMFrontier       CBOMFrontierLens   `json:"cbom_frontier"`
	SupplyChain        SupplyChainLens    `json:"supply_chain"`
	DataLineage        DataLineageLens    `json:"data_lineage"`
	ComputeMs          float64            `json:"compute_ms"`
}

var (
	reGHASecretRef     = regexp.MustCompile(`\bsecrets\.([A-Z][A-Z0-9_]{2,64})\b`)
	reEnvSlotName      = regexp.MustCompile(`(?m)^([A-Z][A-Z0-9_]{2,64})\s*=`)
	reTFSecretResource = regexp.MustCompile(`(?m)^\s*resource\s+"(aws_secretsmanager_secret|vault_generic_secret|google_secret_manager_secret|azurerm_key_vault_secret|aws_kms_key)"\s+"([a-zA-Z0-9_-]+)"`)
	reIAMPrincipalRef  = regexp.MustCompile(`(?i)\b(arn:aws:iam::[0-9]{12}:(?:role|user)/[a-zA-Z0-9._/-]+|serviceAccountName:\s*[a-zA-Z0-9._-]+|spiffe://[a-zA-Z0-9._/-]+)\b`)
	reGoRequireLine    = regexp.MustCompile(`(?m)^\s*([a-zA-Z0-9._-]+/[a-zA-Z0-9._/-]+)\s+(v[0-9][^\s]+)(.*)$`)
	reBreakingSQL      = regexp.MustCompile(`(?i)\b(drop\s+table|drop\s+column|truncate\s+table|lock\s+table|rename\s+column|rename\s+to|alter\s+column\s+\S+\s+(?:type|set\s+not\s+null)|alter\s+table\s+\S+\s+drop)\b`)
	reSQLTable         = regexp.MustCompile(`(?im)^\s*CREATE\s+(?:TABLE|VIEW)\s+(?:IF\s+NOT\s+EXISTS\s+)?(?:public\.)?([a-zA-Z0-9_."]+)`)
	reSQLRLS           = regexp.MustCompile(`(?i)\b(ENABLE\s+ROW\s+LEVEL\s+SECURITY|CREATE\s+POLICY)\b`)
	reProtoEntity      = regexp.MustCompile(`(?m)^\s*(?:message|service)\s+([A-Za-z0-9_]+)`)
	reGraphQLEntity    = regexp.MustCompile(`(?m)^\s*(?:type|input|interface)\s+([A-Za-z0-9_]+)`)
	rePIIFieldName     = regexp.MustCompile(`(?i)\b(email|email_address|phone|phone_number|ssn|social_security|date_of_birth|dob|home_address|street_address|tax_id|passport_number|credit_card|card_number|ip_address|national_id)\b`)
	reSLHDSA           = regexp.MustCompile(`(?i)\b(SLH-DSA|SPHINCS\+|SPHINCS)\b`)
	reMLKEM            = regexp.MustCompile(`(?i)\b(crypto/mlkem|ML-KEM-512|ML-KEM-768|ML-KEM-1024|X25519MLKEM768|Kyber768|Kyber1024)\b`)
	reMLDSA            = regexp.MustCompile(`(?i)\b(ML-DSA-44|ML-DSA-65|ML-DSA-87|Dilithium3|Dilithium5)\b`)
)

func BuildSecurityLens(ctx context.Context, in SecurityLensInput) SecurityLensResponse {
	started := time.Now()
	nowFn := in.Now
	if nowFn == nil {
		nowFn = time.Now
	}
	nowISO := nowFn().UTC().Format(time.RFC3339)
	anchor := normalizeAnchor(in.Anchor, in.RepoID)

	if in.Fixture {
		return buildFixtureSecurityLens(in, nowISO, started)
	}

	gr := newReadOnlyGit(in.RepoRoot)
	var tree []committedTreeEntry
	blobs := map[string][]byte{}
	if strings.TrimSpace(in.RepoRoot) != "" {
		if list, err := gr.listTree(ctx, anchor.CommitSHA); err == nil {
			tree = list
			wantSpecs := make([]string, 0, 64)
			seen := map[string]bool{}
			addBlob := func(sha string) {
				if sha != "" && !seen[sha] && len(wantSpecs) < 256 {
					seen[sha] = true
					wantSpecs = append(wantSpecs, sha)
				}
			}
			for _, te := range tree {
				if isIgnoredPath(te.Path) || te.Size <= 0 || te.Size > maxCommittedBlobBytes {
					continue
				}
				if isSecurityScanCandidate(te.Path) {
					addBlob(te.BlobSHA)
				}
			}
			if bmap, err := gr.readBlobs(ctx, wantSpecs); err == nil {
				blobs = bmap
			}
		}
	}

	secretTopo := buildSecretTopologyLens(anchor, tree, blobs, in.SDLCObs, in.VaultStatus)
	cbomFrontier := buildCBOMFrontierLens(anchor, tree, blobs, in.SDLCObs)
	supplyChain := buildSupplyChainLens(anchor, tree, blobs, in.SDLCObs, strings.TrimSpace(in.QueryPURL), strings.TrimSpace(in.QueryCVE))
	dataLineage := buildDataLineageLens(anchor, tree, blobs)

	return SecurityLensResponse{
		SchemaVersion:      SecurityLensSchemaVersion,
		GeneratedAt:        nowISO,
		ReadOnly:           true,
		GrantsReadiness:    false,
		ZeroSecretValues:   true,
		RemoteViewReadOnly: in.RemoteViewReadOnly,
		AuthorityBoundary:  SecurityAuthorityBoundary,
		Repository:         nonEmpty(anchor.RepoID, in.RepoID),
		Anchor:             anchor,
		SecretTopology:     secretTopo,
		CBOMFrontier:       cbomFrontier,
		SupplyChain:        supplyChain,
		DataLineage:        dataLineage,
		ComputeMs:          float64(time.Since(started).Microseconds()) / 1000.0,
	}
}

func isSecurityScanCandidate(p string) bool {
	low := strings.ToLower(p)
	base := path.Base(low)
	ext := path.Ext(low)
	switch {
	case base == "go.mod" || base == "cargo.toml" || base == "package.json" || base == "requirements.txt":
		return true
	case base == ".env.example" || base == ".env.sample" || base == ".env.template":
		return true
	case strings.HasPrefix(low, ".github/workflows/") && (ext == ".yml" || ext == ".yaml"):
		return true
	case strings.HasPrefix(low, ".buildkite/") && (ext == ".yml" || ext == ".yaml"):
		return true
	case ext == ".tf" || ext == ".tofu" || ext == ".sql" || ext == ".proto" || ext == ".graphql" || ext == ".gql":
		return true
	case strings.Contains(base, "openapi") && (ext == ".yaml" || ext == ".yml" || ext == ".json"):
		return true
	case strings.Contains(base, "sbom") || strings.Contains(base, "cyclonedx") || strings.Contains(base, "spdx") || strings.Contains(base, "slsa"):
		return true
	case ext == ".go" || ext == ".rs" || ext == ".ts" || ext == ".js" || ext == ".mjs" || ext == ".py":
		return strings.Contains(low, "crypto") || strings.Contains(low, "tls") || strings.Contains(low, "auth") ||
			strings.Contains(low, "security") || strings.Contains(low, "vault") || strings.Contains(low, "secret") ||
			strings.Contains(low, "pqc") || strings.Contains(low, "cbom")
	default:
		return false
	}
}

func buildSecretTopologyLens(
	anchor sdlc.Anchor,
	tree []committedTreeEntry,
	blobs map[string][]byte,
	obs *sdlc.AggregatedObservation,
	vStatus *vaultbridge.StatusResponse,
) SecretTopologyLens {
	storesByID := map[string]SecretStoreNode{}
	bindingsByID := map[string]SecretBindingNode{}
	edges := make([]SecretBlastEdge, 0, 16)
	principalsSet := map[string]bool{}

	ensureStore := func(id, provider, name, health string) {
		if _, ok := storesByID[id]; !ok {
			storesByID[id] = SecretStoreNode{
				StoreID:        id,
				Provider:       provider,
				Name:           name,
				Health:         health,
				ZeroValuesOnly: true,
			}
		}
	}

	if vStatus != nil {
		for _, p := range vStatus.Providers {
			if p.Provider == "vault" || p.Provider == "openbao" || p.Provider == "aws_sso" || p.Provider == "gcp" || p.Provider == "azure" || p.Provider == "os_keychain" {
				stHealth := "unconfigured"
				switch p.AuthStatus {
				case vaultbridge.AuthStatusAuthenticatedSSO:
					stHealth = "active_fresh"
				case vaultbridge.AuthStatusAuthExpired:
					stHealth = "degraded"
				}
				ensureStore("store:local:"+p.Provider, p.Provider, p.DisplayName, stHealth)
				if p.Principal != "" {
					principalsSet[connectors.ScrubString(p.Principal)] = true
				}
			}
		}
	}

	if obs != nil {
		for _, sig := range obs.TelemetrySignals {
			if sig.Kind != "secret_metadata" {
				continue
			}
			prov := "vault"
			switch {
			case strings.HasPrefix(sig.ID, "aws_sm:"):
				prov = "aws_secrets_manager"
			case strings.HasPrefix(sig.ID, "gcp_sm:"):
				prov = "gcp_secret_manager"
			case strings.HasPrefix(sig.ID, "azure_kv:"):
				prov = "azure_key_vault"
			}
			storeID := "store:" + prov
			ensureStore(storeID, prov, strings.ReplaceAll(prov, "_", " "), "active_fresh")

			slotName := connectors.ScrubString(nonEmpty(sig.Attributes["name"], nonEmpty(sig.Attributes["mount_path"], sig.ID)))
			rotState := "unobserved"
			if sig.Severity == "high" {
				rotState = "overdue"
			} else if sig.Severity == "medium" {
				rotState = "expiring_soon"
			} else if sig.Attributes["rotation_enabled"] == "true" {
				rotState = "healthy"
			} else if sig.Attributes["rotation_enabled"] == "false" {
				rotState = "unconfigured"
			}
			workloads := []string{}
			if svc := connectors.ScrubString(sig.Attributes["owning_service"]); svc != "" {
				workloads = append(workloads, svc)
			}
			bindID := "slot:" + prov + ":" + slotName
			a := sig.Anchor
			if a.RepoID == "" {
				a = anchor
			}
			bindingsByID[bindID] = SecretBindingNode{
				BindingID:         bindID,
				SlotName:          slotName,
				StoreProvider:     prov,
				ComponentID:       nonEmpty(sig.ComponentID, "infra/secrets"),
				SourcePath:        nonEmpty(sig.Path, prov),
				Environments:      []string{nonEmpty(sig.Attributes["region"], "default")},
				Principals:        []string{},
				Workloads:         workloads,
				RotationState:     rotState,
				ScopePosture:      "aligned",
				BlastRadiusCount:  max(1, len(workloads)),
				ZeroPlaintextHeld: true,
				Anchor:            a,
			}
			edges = append(edges, SecretBlastEdge{FromID: bindID, ToID: storeID, Relation: "stored_in"})
		}
	}

	for _, te := range tree {
		raw, ok := blobs[te.BlobSHA]
		if !ok || len(raw) == 0 {
			continue
		}
		src := string(raw)
		low := strings.ToLower(te.Path)
		base := path.Base(low)
		compID := manifold.ComponentIDForPath(te.Path)

		var foundPrincipals []string
		for _, pm := range reIAMPrincipalRef.FindAllStringSubmatch(src, 16) {
			p := connectors.ScrubString(strings.TrimSpace(pm[1]))
			if p != "" {
				foundPrincipals = append(foundPrincipals, p)
				principalsSet[p] = true
			}
		}
		foundPrincipals = sortedUnique(foundPrincipals)

		if strings.HasPrefix(low, ".github/workflows/") {
			matches := reGHASecretRef.FindAllStringSubmatchIndex(src, 32)
			if len(matches) > 0 {
				ensureStore("store:github_actions", "github_actions", "GitHub Actions Secrets (Metadata)", "configured")
			}
			for _, m := range matches {
				slot := src[m[2]:m[3]]
				if slot == "GITHUB_TOKEN" {
					continue
				}
				bindID := "slot:gha:" + slot
				if existing, exists := bindingsByID[bindID]; exists {
					existing.Workloads = sortedUnique(append(existing.Workloads, te.Path))
					existing.BlastRadiusCount = len(existing.Workloads) + len(existing.Principals)
					bindingsByID[bindID] = existing
				} else {
					a := anchor
					a.ComponentID = compID
					bindingsByID[bindID] = SecretBindingNode{
						BindingID:         bindID,
						SlotName:          slot,
						StoreProvider:     "github_actions",
						ComponentID:       compID,
						SourcePath:        te.Path,
						Line:              lineOfOffset(src, m[0]),
						Environments:      []string{"ci"},
						Principals:        foundPrincipals,
						Workloads:         []string{te.Path},
						RotationState:     "unobserved",
						ScopePosture:      "aligned",
						BlastRadiusCount:  1 + len(foundPrincipals),
						ZeroPlaintextHeld: true,
						Anchor:            a,
					}
					edges = append(edges,
						SecretBlastEdge{FromID: bindID, ToID: "store:github_actions", Relation: "stored_in"},
						SecretBlastEdge{FromID: bindID, ToID: "workflow:" + te.Path, Relation: "injected_into_ci"},
					)
				}
			}
		}

		if base == ".env.example" || base == ".env.sample" || base == ".env.template" {
			matches := reEnvSlotName.FindAllStringSubmatchIndex(src, 32)
			if len(matches) > 0 {
				ensureStore("store:env_template", "env_template", "Committed Env Template Slots", "configured")
			}
			for _, m := range matches {
				slot := src[m[2]:m[3]]
				if !sdlc.IsSecretLikeKey(slot) {
					continue
				}
				bindID := "slot:env_template:" + slot
				if _, exists := bindingsByID[bindID]; exists {
					continue
				}
				a := anchor
				a.ComponentID = compID
				bindingsByID[bindID] = SecretBindingNode{
					BindingID:         bindID,
					SlotName:          slot,
					StoreProvider:     "env_template",
					ComponentID:       compID,
					SourcePath:        te.Path,
					Line:              lineOfOffset(src, m[0]),
					Environments:      []string{"template"},
					Principals:        []string{},
					Workloads:         []string{compID},
					RotationState:     "unobserved",
					ScopePosture:      "unobserved",
					BlastRadiusCount:  1,
					ZeroPlaintextHeld: true,
					Anchor:            a,
				}
				edges = append(edges, SecretBlastEdge{FromID: bindID, ToID: "store:env_template", Relation: "stored_in"})
			}
		}

		if strings.HasSuffix(low, ".tf") || strings.HasSuffix(low, ".tofu") {
			for _, m := range reTFSecretResource.FindAllStringSubmatchIndex(src, 32) {
				resType := src[m[2]:m[3]]
				resName := src[m[4]:m[5]]
				prov := strings.SplitN(resType, "_", 2)[0]
				storeID := "store:iac:" + prov
				ensureStore(storeID, prov, "IaC Secret Store ("+prov+")", "configured")
				bindID := fmt.Sprintf("slot:iac:%s.%s", resType, resName)
				a := anchor
				a.ComponentID = compID
				bindingsByID[bindID] = SecretBindingNode{
					BindingID:         bindID,
					SlotName:          resType + "." + resName,
					StoreProvider:     prov,
					ComponentID:       compID,
					SourcePath:        te.Path,
					Line:              lineOfOffset(src, m[0]),
					Environments:      []string{"iac"},
					Principals:        foundPrincipals,
					Workloads:         []string{compID},
					RotationState:     "unobserved",
					ScopePosture:      "aligned",
					BlastRadiusCount:  1 + len(foundPrincipals),
					ZeroPlaintextHeld: true,
					Anchor:            a,
				}
				edges = append(edges, SecretBlastEdge{FromID: bindID, ToID: storeID, Relation: "stored_in"})
				for _, p := range foundPrincipals {
					edges = append(edges, SecretBlastEdge{FromID: bindID, ToID: "principal:" + p, Relation: "bound_to_principal"})
				}
			}
		}
	}

	slotCountByStore := map[string]int{}
	bindings := make([]SecretBindingNode, 0, len(bindingsByID))
	summary := SecretTopologySummary{PrincipalsCount: len(principalsSet)}
	for _, b := range bindingsByID {
		if len(b.Environments) > 1 && b.ScopePosture == "aligned" {
			b.ScopePosture = "over_scoped"
		}
		bindings = append(bindings, b)
		summary.SlotsCount++
		switch b.ScopePosture {
		case "over_scoped":
			summary.OverScopedCount++
		case "missing_in_target":
			summary.MissingInTargetCount++
		}
		switch b.RotationState {
		case "overdue", "expiring_soon":
			summary.RotationAtRiskCount++
		case "unobserved", "unconfigured":
			summary.UnobservedRotationCnt++
		}
		for _, e := range edges {
			if e.FromID == b.BindingID && e.Relation == "stored_in" {
				slotCountByStore[e.ToID]++
			}
		}
	}
	sort.Slice(bindings, func(i, j int) bool { return bindings[i].BindingID < bindings[j].BindingID })

	stores := make([]SecretStoreNode, 0, len(storesByID))
	for _, st := range storesByID {
		st.SlotCount = slotCountByStore[st.StoreID]
		stores = append(stores, st)
	}
	sort.Slice(stores, func(i, j int) bool { return stores[i].StoreID < stores[j].StoreID })
	summary.StoresCount = len(stores)

	status := "unobserved"
	if len(stores) > 0 || len(bindings) > 0 {
		status = "observed"
	}
	return SecretTopologyLens{
		SchemaVersion:    SecretTopologySchemaVersion,
		ZeroSecretValues: true,
		Status:           status,
		Stores:           stores,
		Bindings:         bindings,
		Edges:            edges,
		Summary:          summary,
	}
}

func buildCBOMFrontierLens(
	anchor sdlc.Anchor,
	tree []committedTreeEntry,
	blobs map[string][]byte,
	obs *sdlc.AggregatedObservation,
) CBOMFrontierLens {
	entriesByID := map[string]CBOMFrontierEntry{}

	classifyCrypto := func(algo, category, sev, pathStr string, line int, compID string, qSafe *bool, a sdlc.Anchor) CBOMFrontierEntry {
		up := strings.ToUpper(strings.TrimSpace(algo))
		tier := "symmetric_safe"
		fips := ""
		target := ""
		hndl := false
		safe := qSafe != nil && *qSafe

		switch {
		case strings.Contains(up, "ML-KEM") || strings.Contains(up, "MLKEM") || strings.Contains(up, "KYBER"):
			fips = "FIPS-203"
			safe = true
			if strings.Contains(up, "X25519") {
				tier = "hybrid_pq"
			} else {
				tier = "pq_migrated"
			}
		case strings.Contains(up, "ML-DSA") || strings.Contains(up, "MLDSA") || strings.Contains(up, "DILITHIUM"):
			fips = "FIPS-204"
			safe = true
			tier = "pq_migrated"
		case strings.Contains(up, "SLH-DSA") || strings.Contains(up, "SLHDSA") || strings.Contains(up, "SPHINCS"):
			fips = "FIPS-205"
			safe = true
			tier = "pq_migrated"
		case up == "MD5" || up == "SHA-1" || up == "RC4" || strings.Contains(up, "DES") || up == "TLS-1.0" || up == "TLS-1.1":
			tier = "weak_deprecated"
			safe = false
			hndl = true
			if strings.HasPrefix(up, "TLS") {
				target = "TLS-1.3+X25519MLKEM768"
			} else {
				target = "SHA-256 / AES-256-GCM"
			}
		case up == "RSA" || up == "ECDSA" || up == "ED25519" || category == "asymmetric":
			tier = "classical_hndl_risk"
			safe = false
			hndl = true
			if up == "RSA" {
				target = "ML-KEM-768 (FIPS-203) / ML-DSA-65 (FIPS-204)"
			} else {
				target = "ML-DSA-65 (FIPS-204) / SLH-DSA (FIPS-205)"
			}
		case strings.HasPrefix(up, "TLS-1.2") || strings.HasPrefix(up, "TLS-1.3"):
			tier = "classical_hndl_risk"
			hndl = up == "TLS-1.2"
			safe = false
			target = "TLS-1.3 + X25519MLKEM768 (FIPS-203)"
		default:
			tier = "symmetric_safe"
			safe = true
		}

		id := fmt.Sprintf("cbom:%s:%s:%d", strings.ToLower(strings.ReplaceAll(up, " ", "_")), pathStr, line)
		return CBOMFrontierEntry{
			ID:              id,
			Algorithm:       algo,
			Category:        nonEmpty(category, "crypto"),
			FIPSStandard:    fips,
			MigrationTier:   tier,
			TargetAlgorithm: target,
			HNDLExposure:    hndl,
			QuantumSafe:     safe,
			Severity:        nonEmpty(sev, "info"),
			ComponentID:     nonEmpty(compID, manifold.ComponentIDForPath(pathStr)),
			Path:            pathStr,
			Line:            line,
			Anchor:          a,
		}
	}

	if obs != nil {
		for _, sig := range obs.TelemetrySignals {
			if sig.Kind != "cbom_algorithm" && sig.Kind != "tls_policy" && sig.Kind != "crypto_weakness" {
				continue
			}
			a := sig.Anchor
			if a.RepoID == "" {
				a = anchor
			}
			e := classifyCrypto(sig.Algorithm, sig.Category, sig.Severity, sig.Path, sig.Line, sig.ComponentID, sig.QuantumSafe, a)
			entriesByID[e.ID] = e
		}
	}

	for _, te := range tree {
		raw, ok := blobs[te.BlobSHA]
		if !ok || len(raw) == 0 {
			continue
		}
		src := string(raw)
		compID := manifold.ComponentIDForPath(te.Path)
		a := anchor
		a.ComponentID = compID
		if loc := reMLKEM.FindStringIndex(src); loc != nil {
			algo := src[loc[0]:loc[1]]
			t := true
			e := classifyCrypto(algo, "pqc_kem", "info", te.Path, lineOfOffset(src, loc[0]), compID, &t, a)
			entriesByID[e.ID] = e
		}
		if loc := reMLDSA.FindStringIndex(src); loc != nil {
			algo := src[loc[0]:loc[1]]
			t := true
			e := classifyCrypto(algo, "pqc_sig", "info", te.Path, lineOfOffset(src, loc[0]), compID, &t, a)
			entriesByID[e.ID] = e
		}
		if loc := reSLHDSA.FindStringIndex(src); loc != nil {
			algo := src[loc[0]:loc[1]]
			t := true
			e := classifyCrypto(algo, "pqc_sig", "info", te.Path, lineOfOffset(src, loc[0]), compID, &t, a)
			entriesByID[e.ID] = e
		}

		directChecks := []struct {
			needle   string
			algo     string
			category string
			sev      string
		}{
			{"crypto/rsa", "RSA", "asymmetric", "medium"},
			{"crypto/ecdsa", "ECDSA", "asymmetric", "medium"},
			{"crypto/ed25519", "Ed25519", "asymmetric", "low"},
			{"crypto/md5", "MD5", "hash", "high"},
			{"crypto/sha1", "SHA-1", "hash", "high"},
			{"crypto/rc4", "RC4", "symmetric", "high"},
		}
		for _, dc := range directChecks {
			if idx := strings.Index(src, dc.needle); idx >= 0 {
				f := false
				e := classifyCrypto(dc.algo, dc.category, dc.sev, te.Path, lineOfOffset(src, idx), compID, &f, a)
				entriesByID[e.ID] = e
			}
		}
	}

	entries := make([]CBOMFrontierEntry, 0, len(entriesByID))
	for _, e := range entriesByID {
		entries = append(entries, e)
	}
	sort.Slice(entries, func(i, j int) bool { return entries[i].ID < entries[j].ID })

	if len(entries) == 0 {
		return CBOMFrontierLens{
			SchemaVersion: CBOMFrontierSchemaVersion,
			Status:        "unobserved",
			Entries:       []CBOMFrontierEntry{},
			Summary:       CBOMFrontierSummary{},
		}
	}

	pqReady, hybridPQ, symSafe, classical, weak := 0, 0, 0, 0, 0
	hndlComps := map[string]bool{}
	f203, f204, f205 := 0, 0, 0
	for _, e := range entries {
		switch e.MigrationTier {
		case "pq_migrated":
			pqReady++
		case "hybrid_pq":
			pqReady++
			hybridPQ++
		case "symmetric_safe":
			symSafe++
		case "classical_hndl_risk":
			classical++
		case "weak_deprecated":
			weak++
		}
		if e.HNDLExposure {
			hndlComps[e.ComponentID] = true
		}
		switch e.FIPSStandard {
		case "FIPS-203":
			f203++
		case "FIPS-204":
			f204++
		case "FIPS-205":
			f205++
		}
	}
	tot := len(entries)
	return CBOMFrontierLens{
		SchemaVersion: CBOMFrontierSchemaVersion,
		Status:        "observed",
		Entries:       entries,
		Summary: CBOMFrontierSummary{
			PQReadyCount:           intPtr(pqReady),
			HybridPQCount:          intPtr(hybridPQ),
			SymmetricSafeCount:     intPtr(symSafe),
			ClassicalHNDLRiskCount: intPtr(classical),
			WeakDeprecatedCount:    intPtr(weak),
			TotalCryptoAssets:      intPtr(tot),
			HNDLSensitiveWorkloads: len(hndlComps),
			FIPS203MLKEMDetected:   f203,
			FIPS204MLDSADetected:   f204,
			FIPS205SLHDSADetected:  f205,
		},
	}
}

func buildSupplyChainLens(
	anchor sdlc.Anchor,
	tree []committedTreeEntry,
	blobs map[string][]byte,
	obs *sdlc.AggregatedObservation,
	queryPURL, queryCVE string,
) SupplyChainLens {
	var sbomPath, slsaPath string
	pkgs := make([]SupplyChainPackage, 0, 32)
	for _, te := range tree {
		low := strings.ToLower(te.Path)
		base := path.Base(low)
		if strings.Contains(base, "sbom") || strings.Contains(base, "cyclonedx") || strings.Contains(base, "spdx") {
			if sbomPath == "" {
				sbomPath = te.Path
			}
		}
		if strings.Contains(base, "slsa") || strings.HasSuffix(low, ".intoto.jsonl") || strings.Contains(base, "cosign") {
			if slsaPath == "" {
				slsaPath = te.Path
			}
		}
		raw, ok := blobs[te.BlobSHA]
		if !ok || len(raw) == 0 {
			continue
		}
		if base == "go.mod" {
			for _, m := range reGoRequireLine.FindAllStringSubmatch(string(raw), 128) {
				modPath, ver, tail := m[1], m[2], m[3]
				direct := !strings.Contains(tail, "// indirect")
				tier := TierStaleUnobserved
				if !direct {
					tier = TierDevOnlyTransitive
				}
				pkgs = append(pkgs, SupplyChainPackage{
					PURL:           "pkg:golang/" + modPath + "@" + ver,
					Ecosystem:      "golang",
					Name:           modPath,
					Version:        ver,
					Direct:         direct,
					ManifestPath:   te.Path,
					ComponentID:    manifold.ComponentIDForPath(te.Path),
					ProvenanceTier: tier,
					CVEStatus:      "unobserved_cve_feed",
					AdvisoryIDs:    []string{},
				})
			}
		}
		if base == "package.json" {
			var doc struct {
				Dependencies    map[string]string `json:"dependencies"`
				DevDependencies map[string]string `json:"devDependencies"`
			}
			if json.Unmarshal(raw, &doc) == nil {
				for name, ver := range doc.Dependencies {
					pkgs = append(pkgs, SupplyChainPackage{
						PURL:           "pkg:npm/" + name + "@" + strings.TrimLeft(ver, "^~"),
						Ecosystem:      "npm",
						Name:           name,
						Version:        ver,
						Direct:         true,
						ManifestPath:   te.Path,
						ComponentID:    manifold.ComponentIDForPath(te.Path),
						ProvenanceTier: TierStaleUnobserved,
						CVEStatus:      "unobserved_cve_feed",
						AdvisoryIDs:    []string{},
					})
				}
				for name, ver := range doc.DevDependencies {
					pkgs = append(pkgs, SupplyChainPackage{
						PURL:           "pkg:npm/" + name + "@" + strings.TrimLeft(ver, "^~"),
						Ecosystem:      "npm",
						Name:           name,
						Version:        ver,
						Direct:         false,
						ManifestPath:   te.Path,
						ComponentID:    manifold.ComponentIDForPath(te.Path),
						ProvenanceTier: TierDevOnlyTransitive,
						CVEStatus:      "unobserved_cve_feed",
						AdvisoryIDs:    []string{},
					})
				}
			}
		}
	}

	sort.Slice(pkgs, func(i, j int) bool { return pkgs[i].PURL < pkgs[j].PURL })

	if queryPURL != "" || queryCVE != "" {
		lqPURL := strings.ToLower(queryPURL)
		lqCVE := strings.ToLower(queryCVE)
		filtered := make([]SupplyChainPackage, 0, len(pkgs))
		for _, p := range pkgs {
			if lqPURL != "" && !strings.Contains(strings.ToLower(p.PURL), lqPURL) && !strings.Contains(strings.ToLower(p.Name), lqPURL) {
				continue
			}
			if lqCVE != "" {
				matchedCVE := false
				for _, adv := range p.AdvisoryIDs {
					if strings.Contains(strings.ToLower(adv), lqCVE) {
						matchedCVE = true
					}
				}
				if !matchedCVE {
					continue
				}
			}
			filtered = append(filtered, p)
		}
		pkgs = filtered
	}

	commitHop := SupplyChainHop{HopIndex: 1, Stage: "commit", Status: "unobserved", Detail: "No committed HEAD anchor observed."}
	if anchor.CommitSHA != "" {
		commitHop.Status = "observed"
		commitHop.DigestOrID = anchor.CommitSHA
		commitHop.Source = anchor.HashAlg
		commitHop.Detail = fmt.Sprintf("Anchored at %s (%s)", shortSHA(anchor.CommitSHA), nonEmpty(anchor.Branch, "detached"))
	}

	sbomHop := SupplyChainHop{HopIndex: 2, Stage: "sbom", Status: "unobserved", Detail: "No CycloneDX/SPDX SBOM manifest observed in repository tree."}
	if sbomPath != "" {
		sbomHop.Status = "observed"
		sbomHop.Source = sbomPath
		sbomHop.Detail = "SBOM manifest detected at " + sbomPath
	} else if len(pkgs) > 0 {
		sbomHop.Status = "observed"
		sbomHop.Source = "committed_lockfile_inventory"
		sbomHop.Detail = fmt.Sprintf("Derived %d package coordinates from committed manifests (formal CycloneDX/SPDX SBOM absent).", len(pkgs))
	}

	buildHop := SupplyChainHop{HopIndex: 3, Stage: "build_witness", Status: "unobserved", Detail: "No exact-head CI or Decapod build witness observed."}
	if obs != nil && len(obs.CIRuns) > 0 {
		for _, run := range obs.CIRuns {
			if run.BindingStatus == "exact_head" {
				buildHop.Status = "observed"
				buildHop.DigestOrID = nonEmpty(run.RunID, run.ID)
				buildHop.Source = run.Provider
				buildHop.Detail = fmt.Sprintf("Exact-head build witness %s (%s)", run.Pipeline, run.Status)
				break
			}
		}
		if buildHop.Status == "unobserved" {
			buildHop.Status = "stale"
			buildHop.Detail = "Only stale-behind-head CI runs observed; exact-head build witness absent."
		}
	}

	slsaHop := SupplyChainHop{HopIndex: 4, Stage: "slsa_cosign", Status: "unobserved", Detail: "No SLSA provenance or Cosign attestation observed."}
	if slsaPath != "" {
		slsaHop.Status = "observed"
		slsaHop.Source = slsaPath
		slsaHop.Detail = "SLSA/Cosign provenance artifact observed at " + slsaPath
	}

	artifactHop := SupplyChainHop{HopIndex: 5, Stage: "artifact", Status: "unobserved", Detail: "No immutable container/binary artifact digest observed."}
	runtimeHop := SupplyChainHop{HopIndex: 6, Stage: "running_digest", Status: "unobserved", Detail: "No live runtime deployment digest observed."}
	if obs != nil && len(obs.RuntimeDeployments) > 0 {
		for _, rt := range obs.RuntimeDeployments {
			if rt.ImageDigest != "" {
				artifactHop.Status = "observed"
				artifactHop.DigestOrID = rt.ImageDigest
				artifactHop.Source = rt.Image
				artifactHop.Detail = "Observed immutable image digest " + rt.ImageDigest
				runtimeHop.Status = "observed"
				runtimeHop.DigestOrID = rt.ImageDigest
				runtimeHop.Source = rt.Runtime + ":" + rt.Name
				runtimeHop.Detail = fmt.Sprintf("Running %s in %s (%s)", rt.Name, nonEmpty(rt.Namespace, "default"), rt.State)
				break
			}
		}
		if runtimeHop.Status == "unobserved" {
			runtimeHop.Status = "stale"
			runtimeHop.Detail = "Runtime deployment observed without immutable sha256 image_digest."
		}
	}

	hops := []SupplyChainHop{commitHop, sbomHop, buildHop, slsaHop, artifactHop, runtimeHop}
	observedHops := 0
	gaps := make([]string, 0, 6)
	for _, h := range hops {
		if h.Status == "observed" {
			observedHops++
		} else {
			gaps = append(gaps, fmt.Sprintf("hop_%d_%s:%s", h.HopIndex, h.Stage, h.Status))
		}
	}
	gaps = append(gaps, "cve_vex_feed:unobserved")

	tierCounts := map[string]int{
		string(TierProdRunningVulnerable):    0,
		string(TierStagingRunningVulnerable): 0,
		string(TierBuiltNotDeployed):         0,
		string(TierDevOnlyTransitive):        0,
		string(TierVEXNotReachable):          0,
		string(TierPatchedVerified):          0,
		string(TierStaleUnobserved):          0,
	}
	for _, p := range pkgs {
		tierCounts[string(p.ProvenanceTier)]++
	}

	status := "unobserved"
	if observedHops == 6 {
		status = "observed"
	} else if observedHops > 0 {
		status = "partial_unobserved"
	}
	var pkgTotal *int
	if len(pkgs) > 0 || sbomPath != "" {
		n := len(pkgs)
		pkgTotal = &n
	}
	return SupplyChainLens{
		Status:                status,
		QueryPURL:             queryPURL,
		QueryCVE:              queryCVE,
		CVEFeedStatus:         "unobserved",
		SixHopChain:           hops,
		ObservedHopsCount:     observedHops,
		TotalHopsCount:        6,
		UnobservedGapReasons:  gaps,
		Packages:              pkgs,
		TotalPackagesObserved: pkgTotal,
		TierCounts:            tierCounts,
	}
}

func buildDataLineageLens(anchor sdlc.Anchor, tree []committedTreeEntry, blobs map[string][]byte) DataLineageLens {
	assets := make([]DataSchemaAsset, 0, 16)
	breaking, rlsMissing, piiCount := 0, 0, 0

	for _, te := range tree {
		low := strings.ToLower(te.Path)
		base := path.Base(low)
		ext := path.Ext(low)
		kind := ""
		switch {
		case ext == ".sql" && (strings.Contains(low, "migration") || strings.HasPrefix(low, "migrations/") || strings.HasPrefix(low, "db/") || strings.HasPrefix(low, "schema")):
			kind = "sql_migration"
		case ext == ".proto":
			kind = "protobuf"
		case strings.Contains(base, "openapi") && (ext == ".yaml" || ext == ".yml" || ext == ".json"):
			kind = "openapi"
		case ext == ".graphql" || ext == ".gql":
			kind = "graphql"
		default:
			continue
		}
		raw, ok := blobs[te.BlobSHA]
		if !ok || len(raw) == 0 {
			continue
		}
		src := string(raw)
		compID := manifold.ComponentIDForPath(te.Path)
		a := anchor
		a.ComponentID = compID

		var entities []string
		compat := "additive_safe"
		compatReason := "No destructive schema-breaking DDL/wire pattern detected."
		rls := "not_applicable"

		switch kind {
		case "sql_migration":
			for _, m := range reSQLTable.FindAllStringSubmatch(src, 32) {
				entities = append(entities, strings.Trim(m[1], "\""))
			}
			if m := reBreakingSQL.FindString(src); m != "" {
				compat = "breaking_wire_or_lock"
				compatReason = fmt.Sprintf("Destructive or table-locking DDL pattern detected (%s).", strings.TrimSpace(m))
				breaking++
			}
			if reSQLRLS.MatchString(src) {
				rls = "rls_enforced"
			} else if len(entities) > 0 {
				rls = "rls_missing"
				rlsMissing++
			}
		case "protobuf":
			for _, m := range reProtoEntity.FindAllStringSubmatch(src, 32) {
				entities = append(entities, m[1])
			}
		case "graphql":
			for _, m := range reGraphQLEntity.FindAllStringSubmatch(src, 32) {
				entities = append(entities, m[1])
			}
		case "openapi":
			entities = append(entities, path.Base(te.Path))
		}

		var piiFields []string
		for _, pm := range rePIIFieldName.FindAllStringSubmatch(src, 24) {
			piiFields = append(piiFields, strings.ToLower(pm[1]))
		}
		piiFields = sortedUnique(piiFields)
		egress := "internal_only"
		if len(piiFields) > 0 {
			piiCount++
			if kind == "openapi" || kind == "graphql" {
				egress = "external_egress_candidate"
			}
		}

		assets = append(assets, DataSchemaAsset{
			AssetID:        kind + ":" + te.Path,
			Kind:           kind,
			Path:           te.Path,
			ComponentID:    compID,
			Entities:       sortedUnique(entities),
			Compatibility:  compat,
			CompatReason:   compatReason,
			RLSPosture:     rls,
			PIIFieldNames:  piiFields,
			ConsumerComps:  []string{},
			EgressBoundary: egress,
			Anchor:         a,
		})
	}
	sort.Slice(assets, func(i, j int) bool { return assets[i].AssetID < assets[j].AssetID })

	status := "unobserved"
	if len(assets) > 0 {
		status = "observed"
	}
	return DataLineageLens{
		Status:             status,
		Assets:             assets,
		TotalSchemas:       len(assets),
		BreakingMigrations: breaking,
		RLSMissingCount:    rlsMissing,
		PIISchemaCount:     piiCount,
		ZeroRowDataSampled: true,
	}
}

func buildFixtureSecurityLens(in SecurityLensInput, nowISO string, started time.Time) SecurityLensResponse {
	anchor := sdlc.Anchor{
		RepoID:    nonEmpty(in.RepoID, "fixture"),
		CommitSHA: "22222222bbbbbbbb22222222bbbbbbbb22222222",
		HashAlg:   "sha1",
		Branch:    "main",
		Tag:       "v5.2.0-fixture",
	}
	pkgs := []SupplyChainPackage{
		{
			PURL:           "pkg:golang/github.com/example/tls-edge@v1.4.0",
			Ecosystem:      "golang",
			Name:           "github.com/example/tls-edge",
			Version:        "v1.4.0",
			Direct:         true,
			ManifestPath:   "go.mod",
			ComponentID:    "internal/gateway",
			ProvenanceTier: TierStagingRunningVulnerable,
			CVEStatus:      "matched_advisory",
			AdvisoryIDs:    []string{"CVE-2026-0001"},
		},
		{
			PURL:           "pkg:golang/github.com/example/dev-harness@v0.9.1",
			Ecosystem:      "golang",
			Name:           "github.com/example/dev-harness",
			Version:        "v0.9.1",
			Direct:         false,
			ManifestPath:   "go.mod",
			ComponentID:    "internal/eval",
			ProvenanceTier: TierDevOnlyTransitive,
			CVEStatus:      "vex_not_reachable",
			AdvisoryIDs:    []string{"CVE-2026-0002"},
		},
	}
	if in.QueryPURL != "" || in.QueryCVE != "" {
		lqP := strings.ToLower(strings.TrimSpace(in.QueryPURL))
		lqC := strings.ToLower(strings.TrimSpace(in.QueryCVE))
		var kept []SupplyChainPackage
		for _, p := range pkgs {
			if lqP != "" && !strings.Contains(strings.ToLower(p.PURL), lqP) {
				continue
			}
			if lqC != "" && (len(p.AdvisoryIDs) == 0 || !strings.Contains(strings.ToLower(p.AdvisoryIDs[0]), lqC)) {
				continue
			}
			kept = append(kept, p)
		}
		pkgs = kept
	}
	nPkg := len(pkgs)
	return SecurityLensResponse{
		SchemaVersion:      SecurityLensSchemaVersion,
		GeneratedAt:        nowISO,
		ReadOnly:           true,
		GrantsReadiness:    false,
		ZeroSecretValues:   true,
		RemoteViewReadOnly: in.RemoteViewReadOnly,
		AuthorityBoundary:  SecurityAuthorityBoundary,
		Repository:         anchor.RepoID,
		Anchor:             anchor,
		SecretTopology: SecretTopologyLens{
			SchemaVersion:    SecretTopologySchemaVersion,
			ZeroSecretValues: true,
			Status:           "observed",
			Stores: []SecretStoreNode{
				{StoreID: "store:vault", Provider: "vault", Name: "Vault/OpenBao (Metadata)", Health: "active_fresh", SlotCount: 2, ZeroValuesOnly: true},
			},
			Bindings: []SecretBindingNode{
				{
					BindingID:         "slot:vault:SIGNING_KEY_SLOT",
					SlotName:          "SIGNING_KEY_SLOT",
					StoreProvider:     "vault",
					ComponentID:       "internal/delivery",
					SourcePath:        "infra/secrets.tf",
					Line:              12,
					Environments:      []string{"staging", "prod"},
					Principals:        []string{"spiffe://acme.internal/ns/prod/sa/delivery-runner"},
					Workloads:         []string{"delivery-runner", "release-worker"},
					RotationState:     "expiring_soon",
					ScopePosture:      "over_scoped",
					BlastRadiusCount:  3,
					ZeroPlaintextHeld: true,
					Anchor:            anchor,
				},
				{
					BindingID:         "slot:vault:DB_AUDIT_SLOT",
					SlotName:          "DB_AUDIT_SLOT",
					StoreProvider:     "vault",
					ComponentID:       "internal/sqliteadapter",
					SourcePath:        "infra/secrets.tf",
					Line:              28,
					Environments:      []string{"staging"},
					Principals:        []string{"spiffe://acme.internal/ns/staging/sa/audit-reader"},
					Workloads:         []string{"audit-reader"},
					RotationState:     "healthy",
					ScopePosture:      "missing_in_target",
					BlastRadiusCount:  2,
					ZeroPlaintextHeld: true,
					Anchor:            anchor,
				},
			},
			Edges: []SecretBlastEdge{
				{FromID: "slot:vault:SIGNING_KEY_SLOT", ToID: "store:vault", Relation: "stored_in"},
				{FromID: "slot:vault:SIGNING_KEY_SLOT", ToID: "principal:delivery-runner", Relation: "bound_to_principal", RiskFlag: "over_scoped"},
			},
			Summary: SecretTopologySummary{
				StoresCount:          1,
				SlotsCount:           2,
				PrincipalsCount:      2,
				OverScopedCount:      1,
				MissingInTargetCount: 1,
				RotationAtRiskCount:  1,
			},
		},
		CBOMFrontier: CBOMFrontierLens{
			SchemaVersion: CBOMFrontierSchemaVersion,
			Status:        "observed",
			Entries: []CBOMFrontierEntry{
				{
					ID:              "cbom:ml-kem-768:internal/gateway/tls.go:18",
					Algorithm:       "X25519MLKEM768",
					Category:        "pqc_kem",
					FIPSStandard:    "FIPS-203",
					MigrationTier:   "hybrid_pq",
					QuantumSafe:     true,
					Severity:        "info",
					ComponentID:     "internal/gateway",
					Path:            "internal/gateway/tls.go",
					Line:            18,
					Anchor:          anchor,
				},
				{
					ID:              "cbom:ml-dsa-65:internal/delivery/sign.go:42",
					Algorithm:       "ML-DSA-65",
					Category:        "pqc_sig",
					FIPSStandard:    "FIPS-204",
					MigrationTier:   "pq_migrated",
					QuantumSafe:     true,
					Severity:        "info",
					ComponentID:     "internal/delivery",
					Path:            "internal/delivery/sign.go",
					Line:            42,
					Anchor:          anchor,
				},
				{
					ID:              "cbom:rsa:internal/legacy/jwt.go:9",
					Algorithm:       "RSA",
					Category:        "asymmetric",
					MigrationTier:   "classical_hndl_risk",
					TargetAlgorithm: "ML-DSA-65 (FIPS-204)",
					HNDLExposure:    true,
					QuantumSafe:     false,
					Severity:        "medium",
					ComponentID:     "internal/legacy",
					Path:            "internal/legacy/jwt.go",
					Line:            9,
					Anchor:          anchor,
				},
			},
			Summary: CBOMFrontierSummary{
				PQReadyCount:           intPtr(2),
				HybridPQCount:          intPtr(1),
				SymmetricSafeCount:     intPtr(0),
				ClassicalHNDLRiskCount: intPtr(1),
				WeakDeprecatedCount:    intPtr(0),
				TotalCryptoAssets:      intPtr(3),
				HNDLSensitiveWorkloads: 1,
				FIPS203MLKEMDetected:   1,
				FIPS204MLDSADetected:   1,
				FIPS205SLHDSADetected:  0,
			},
		},
		SupplyChain: SupplyChainLens{
			Status:        "partial_unobserved",
			QueryPURL:     in.QueryPURL,
			QueryCVE:      in.QueryCVE,
			CVEFeedStatus: "fixture_advisory",
			SixHopChain: []SupplyChainHop{
				{HopIndex: 1, Stage: "commit", Status: "observed", DigestOrID: anchor.CommitSHA, Source: "sha1", Detail: "Fixture HEAD commit"},
				{HopIndex: 2, Stage: "sbom", Status: "observed", DigestOrID: "sbom-fixture-cdx", Source: "sbom.cdx.json", Detail: "CycloneDX SBOM observed"},
				{HopIndex: 3, Stage: "build_witness", Status: "observed", DigestOrID: "bw-fixture-01", Source: "decapod_local", Detail: "Exact-head build witness"},
				{HopIndex: 4, Stage: "slsa_cosign", Status: "unobserved", Detail: "No SLSA/Cosign attestation observed in fixture"},
				{HopIndex: 5, Stage: "artifact", Status: "observed", DigestOrID: "sha256:aaaa1111bbbb2222", Source: "registry.invalid/app", Detail: "Artifact digest observed"},
				{HopIndex: 6, Stage: "running_digest", Status: "unobserved", Detail: "Live runtime digest unobserved in offline fixture"},
			},
			ObservedHopsCount:     4,
			TotalHopsCount:        6,
			UnobservedGapReasons:  []string{"hop_4_slsa_cosign:unobserved", "hop_6_running_digest:unobserved"},
			Packages:              pkgs,
			TotalPackagesObserved: &nPkg,
			TierCounts: map[string]int{
				string(TierProdRunningVulnerable):    0,
				string(TierStagingRunningVulnerable): 1,
				string(TierBuiltNotDeployed):         0,
				string(TierDevOnlyTransitive):        1,
				string(TierVEXNotReachable):          0,
				string(TierPatchedVerified):          0,
				string(TierStaleUnobserved):          0,
			},
		},
		DataLineage: DataLineageLens{
			Status: "observed",
			Assets: []DataSchemaAsset{
				{
					AssetID:        "sql_migration:migrations/0010_accounts.sql",
					Kind:           "sql_migration",
					Path:           "migrations/0010_accounts.sql",
					ComponentID:    "migrations",
					Entities:       []string{"accounts"},
					Compatibility:  "additive_safe",
					CompatReason:   "Additive CREATE TABLE with RLS policy.",
					RLSPosture:     "rls_enforced",
					PIIFieldNames:  []string{"email"},
					ConsumerComps:  []string{"internal/server"},
					EgressBoundary: "internal_only",
					Anchor:         anchor,
				},
			},
			TotalSchemas:       1,
			BreakingMigrations: 0,
			RLSMissingCount:    0,
			PIISchemaCount:     1,
			ZeroRowDataSampled: true,
		},
		ComputeMs: float64(time.Since(started).Microseconds()) / 1000.0,
	}
}
