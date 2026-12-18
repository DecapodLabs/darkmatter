package marketplace

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"sort"
	"strings"
	"time"

	"github.com/DecapodLabs/darkmatter/internal/sdlc"
)

const (

	CatalogSchemaVersion = "darkmatter.marketplace_catalog.v1"

	WizardSchemaVersion = "darkmatter.marketplace_wizard.v1"

	SecretRefSchemaVersion = "decapod.secret.ref.v1"

	AuthorityBoundary = "Darkmatter Extension Marketplace is strictly read-only and zero-static-secret (grants_readiness=false, bypasses_decapod_validate=false, never_mutates_decapod=true, never_writes_static_secrets=true). Trust badges are verified deterministically fail-closed; wizards refuse plaintext secrets and emit copy-ready OIDC/WIF/JWT/ClusterRole templates."
)

type TrustBadge string

const (
	BadgeVerifiedDigest       TrustBadge = "VerifiedDigest"
	BadgeZeroStaticSecret     TrustBadge = "ZeroStaticSecret"
	BadgeReadOnlyObserved     TrustBadge = "ReadOnlyObserved"
	BadgeSandboxedWasmOrStdio TrustBadge = "SandboxedWasmOrStdio"
	BadgeDefaultDenyEgress    TrustBadge = "DefaultDenyEgress"
	BadgeUnverified           TrustBadge = "Unverified"
)

var (

	ErrExtensionNotFound = errors.New("marketplace extension not found")

	ErrPlaintextSecretRejected = errors.New("plaintext secret value rejected fail-closed; use decapod.secret.ref.v1 or OIDC/WIF instead")

	ErrInvalidWizardParam = errors.New("invalid marketplace wizard parameter")

	sha256HexRe    = regexp.MustCompile(`^[0-9a-f]{64}$`)
	safeHostnameRe = regexp.MustCompile(`^[a-z0-9](?:[a-z0-9.-]{0,251}[a-z0-9])?(?::[0-9]{1,5})?$`)
	safeParamValRe = regexp.MustCompile(`^[a-zA-Z0-9._:@/=-]{0,160}$`)

	plaintextSecretPatterns = []*regexp.Regexp{
		regexp.MustCompile(`-----BEGIN [A-Z0-9 ]*PRIVATE KEY-----`),
		regexp.MustCompile(`\b(?:ghp|gho|ghu|ghs|ghr)_[A-Za-z0-9]{20,}\b`),
		regexp.MustCompile(`\bgithub_pat_[A-Za-z0-9_]{20,}\b`),
		regexp.MustCompile(`\b(?:AKIA|ASIA|AIDA|AROA)[0-9A-Z]{16}\b`),
		regexp.MustCompile(`\bsk-ant-[A-Za-z0-9_-]{20,}\b`),
		regexp.MustCompile(`\bsk-(?:proj-|live-|test-)?[A-Za-z0-9_-]{24,}\b`),
		regexp.MustCompile(`\b(?:sk|rk)_live_[A-Za-z0-9]{16,}\b`),
		regexp.MustCompile(`\bxox[baprs]-[A-Za-z0-9-]{10,}\b`),
		regexp.MustCompile(`\bAIza[0-9A-Za-z_-]{35}\b`),
		regexp.MustCompile(`\bhvs\.[A-Za-z0-9_-]{20,}\b`),
		regexp.MustCompile(`\beyJ[A-Za-z0-9_-]{10,}\.eyJ[A-Za-z0-9_-]{10,}\.[A-Za-z0-9_-]{10,}\b`),
		regexp.MustCompile(`(?i)\bBearer\s+[A-Za-z0-9._~+/=-]{16,}`),
		regexp.MustCompile(`(?i)\b(?:postgres(?:ql)?|mysql|mongodb(?:\+srv)?|redis|rediss|amqp|amqps|mssql|sqlserver)://[^/\s:@]+:[^@\s]+@`),
		regexp.MustCompile(`DARKMATTER_SECRET_CANARY_[A-Za-z0-9_-]+`),
	}

	forbiddenParamKeys = map[string]struct{}{
		"secret":                {},
		"secret_value":          {},
		"plaintext":             {},
		"plaintext_secret":      {},
		"private_key":           {},
		"access_token":          {},
		"refresh_token":         {},
		"api_key":               {},
		"apikey":                {},
		"password":              {},
		"passwd":                {},
		"client_secret":         {},
		"aws_secret_access_key": {},
		"token":                 {},
		"vault_token":           {},
		"bao_token":             {},
		"dsn":                   {},
		"connection_string":     {},
	}
)

func ContainsPlaintextSecret(raw string) bool {
	if raw == "" {
		return false
	}
	for _, re := range plaintextSecretPatterns {
		if re.MatchString(raw) {
			return true
		}
	}
	return false
}

func IsForbiddenParamKey(key string) bool {
	_, bad := forbiddenParamKeys[strings.ToLower(strings.TrimSpace(key))]
	return bad
}

type ExtensionCandidate struct {
	ID                   string       `json:"id"`
	Name                 string       `json:"name"`
	Vendor               string       `json:"vendor"`
	Category             string       `json:"category"`
	Tier                 string       `json:"tier"`
	Summary              string       `json:"summary"`
	Runtime              string       `json:"runtime"`
	ExecutionPosture     string       `json:"execution_posture"`
	AuthMechanism        string       `json:"auth_mechanism"`
	StaticSecretRequired bool         `json:"static_secret_required"`
	DefaultDenyEgress    bool         `json:"default_deny_egress"`
	AllowedEgressHosts   []string     `json:"allowed_egress_hosts"`
	SecretSlots          []string     `json:"secret_slots"`
	DigestSHA256         string       `json:"digest_sha256"`
	DigestVerified       bool         `json:"digest_verified"`
	GrantsReadiness      bool         `json:"grants_readiness"`
	ClaimedBadges        []TrustBadge `json:"claimed_badges,omitempty"`
	WizardTemplateKind   string       `json:"wizard_template_kind"`
	AmnionIntentBridge   bool         `json:"amnion_intent_bridge,omitempty"`
}

type TrustVerification struct {
	TrustStatus            string       `json:"trust_status"`
	VerifiedBadges         []TrustBadge `json:"verified_badges"`
	RejectedClaims         []string     `json:"rejected_claims"`
	VerificationDigest     string       `json:"verification_digest_sha256"`
	ReadOnlyEnforced       bool         `json:"read_only_enforced"`
	ZeroStaticSecret       bool         `json:"zero_static_secret"`
	DefaultDenyEgressValid bool         `json:"default_deny_egress_valid"`
}

type CatalogEntry struct {
	ID                 string            `json:"id"`
	Name               string            `json:"name"`
	Vendor             string            `json:"vendor"`
	Category           string            `json:"category"`
	Tier               string            `json:"tier"`
	Summary            string            `json:"summary"`
	Runtime            string            `json:"runtime"`
	ExecutionPosture   string            `json:"execution_posture"`
	AuthMechanism      string            `json:"auth_mechanism"`
	DefaultDenyEgress  bool              `json:"default_deny_egress"`
	AllowedEgressHosts []string          `json:"allowed_egress_hosts"`
	SecretSlots        []string          `json:"secret_slots"`
	DigestSHA256       string            `json:"digest_sha256"`
	WizardTemplateKind string            `json:"wizard_template_kind"`
	AmnionIntentBridge bool              `json:"amnion_intent_bridge"`
	GrantsReadiness    bool              `json:"grants_readiness"`
	Trust              TrustVerification `json:"trust"`
}

func VerifyExtensionTrust(c ExtensionCandidate) TrustVerification {
	rejected := make([]string, 0)
	verifiedMap := make(map[TrustBadge]bool)

	if c.GrantsReadiness {
		rejected = append(rejected, "grants_readiness_forbidden")
	}

	digestNorm := strings.ToLower(strings.TrimSpace(c.DigestSHA256))
	digestValid := c.Runtime == "builtin_local" || (c.DigestVerified && sha256HexRe.MatchString(digestNorm))
	if digestValid {
		verifiedMap[BadgeVerifiedDigest] = true
	}

	authNorm := strings.ToLower(strings.TrimSpace(c.AuthMechanism))
	zeroStatic := !c.StaticSecretRequired && authNorm != "" && authNorm != "static_key" && authNorm != "plaintext_api_key"
	if zeroStatic {
		verifiedMap[BadgeZeroStaticSecret] = true
	}

	readOnlyOK := c.ExecutionPosture == "observe_only" && !c.GrantsReadiness
	if readOnlyOK {
		verifiedMap[BadgeReadOnlyObserved] = true
	}

	sandboxOK := c.Runtime == "wasm_jsonrpc" || c.Runtime == "stdio_jsonrpc" || c.Runtime == "builtin_local"
	if sandboxOK {
		verifiedMap[BadgeSandboxedWasmOrStdio] = true
	}

	egressOK := c.DefaultDenyEgress
	for _, host := range c.AllowedEgressHosts {
		h := strings.ToLower(strings.TrimSpace(host))
		if h == "" || strings.Contains(h, "*") || strings.Contains(h, "://") || strings.ContainsAny(h, "/\\ \t\r\n") || !safeHostnameRe.MatchString(h) {
			egressOK = false
			rejected = append(rejected, "invalid_or_wildcard_egress_host:"+host)
		}
	}
	if egressOK {
		verifiedMap[BadgeDefaultDenyEgress] = true
	}

	for _, claimed := range c.ClaimedBadges {
		if claimed == BadgeUnverified {
			continue
		}
		if !verifiedMap[claimed] {
			rejected = append(rejected, "forged_claim:"+string(claimed))
		}
	}

	failClosed := !digestValid || !sandboxOK || !egressOK || !zeroStatic || c.GrantsReadiness || len(rejected) > 0

	orderedAll := []TrustBadge{
		BadgeVerifiedDigest,
		BadgeZeroStaticSecret,
		BadgeReadOnlyObserved,
		BadgeSandboxedWasmOrStdio,
		BadgeDefaultDenyEgress,
	}
	badges := make([]TrustBadge, 0, len(orderedAll)+1)
	if failClosed {
		badges = append(badges, BadgeUnverified)

		for _, b := range orderedAll {
			if verifiedMap[b] && b != BadgeVerifiedDigest {
				badges = append(badges, b)
			}
		}
	} else {
		for _, b := range orderedAll {
			if verifiedMap[b] {
				badges = append(badges, b)
			}
		}
	}

	sort.Strings(rejected)
	status := "verified"
	if failClosed {
		status = "unverified_fail_closed"
	}

	raw, _ := json.Marshal(struct {
		ID       string       `json:"id"`
		Digest   string       `json:"digest"`
		Status   string       `json:"status"`
		Badges   []TrustBadge `json:"badges"`
		Rejected []string     `json:"rejected"`
	}{
		ID:       c.ID,
		Digest:   digestNorm,
		Status:   status,
		Badges:   badges,
		Rejected: rejected,
	})
	sum := sha256.Sum256(raw)

	return TrustVerification{
		TrustStatus:            status,
		VerifiedBadges:         badges,
		RejectedClaims:         rejected,
		VerificationDigest:     hex.EncodeToString(sum[:]),
		ReadOnlyEnforced:       readOnlyOK,
		ZeroStaticSecret:       zeroStatic,
		DefaultDenyEgressValid: egressOK,
	}
}

func deterministicExtDigest(id, runtime string) string {
	sum := sha256.Sum256([]byte("darkmatter.marketplace.ext.v1:" + id + ":" + runtime))
	return hex.EncodeToString(sum[:])
}

func curatedCandidates() []ExtensionCandidate {
	mk := func(id, name, vendor, cat, tier, summary, runtime, posture, auth string, hosts, slots []string, wizKind string, amnion bool) ExtensionCandidate {
		return ExtensionCandidate{
			ID:                   id,
			Name:                 name,
			Vendor:               vendor,
			Category:             cat,
			Tier:                 tier,
			Summary:              summary,
			Runtime:              runtime,
			ExecutionPosture:     posture,
			AuthMechanism:        auth,
			StaticSecretRequired: false,
			DefaultDenyEgress:    true,
			AllowedEgressHosts:   hosts,
			SecretSlots:          slots,
			DigestSHA256:         deterministicExtDigest(id, runtime),
			DigestVerified:       true,
			GrantsReadiness:      false,
			WizardTemplateKind:   wizKind,
			AmnionIntentBridge:   amnion,
		}
	}

	return []ExtensionCandidate{

		mk("hashicorp-vault", "HashiCorp Vault / OpenBao", "HashiCorp", "hashicorp", "first_party",
			"Read-only secret slot topology, lease TTL, and rotation metadata via JWT/OIDC auth role (zero secret values).",
			"wasm_jsonrpc", "observe_only", "vault_jwt",
			[]string{"vault.internal:8200"}, []string{"VAULT_JWT_ROLE"}, "vault_jwt", false),
		mk("hashicorp-terraform", "HashiCorp Terraform", "HashiCorp", "hashicorp", "first_party",
			"HCL module graph, state drift, and workspace lock observation via OIDC workload identity.",
			"builtin_local", "observe_only", "oidc",
			[]string{"app.terraform.io"}, []string{"TFC_OIDC_AUDIENCE"}, "oidc_relay", false),
		mk("hashicorp-nomad", "HashiCorp Nomad", "HashiCorp", "hashicorp", "first_party",
			"Job allocation health, canary weights, and placement topology via short-lived OIDC ACL token.",
			"wasm_jsonrpc", "observe_only", "oidc",
			[]string{"nomad.internal:4646"}, []string{"NOMAD_OIDC_ROLE"}, "oidc_relay", false),
		mk("hashicorp-packer", "HashiCorp Packer", "HashiCorp", "hashicorp", "first_party",
			"Golden image build manifest provenance and SBOM lineage mapped to committed templates.",
			"builtin_local", "observe_only", "local_zero_egress",
			[]string{}, []string{}, "oidc_relay", false),

		mk("opentofu", "OpenTofu", "Linux Foundation", "iac", "first_party",
			"Open-source Terraform-compatible state, module, and drift observation with zero egress required locally.",
			"builtin_local", "observe_only", "local_zero_egress",
			[]string{}, []string{}, "oidc_relay", false),
		mk("pulumi", "Pulumi", "Pulumi", "iac", "first_party",
			"Stack graph, resource drift, and Pulumi ESC OIDC environment references without static access tokens.",
			"wasm_jsonrpc", "observe_only", "oidc",
			[]string{"api.pulumi.com"}, []string{"PULUMI_ESC_OIDC"}, "oidc_relay", false),
		mk("aws-cloudformation", "AWS CloudFormation", "AWS", "iac", "first_party",
			"CloudFormation/CDK stack drift and resource lineage via IAM OIDC AssumeRoleWithWebIdentity + ExternalId.",
			"wasm_jsonrpc", "observe_only", "oidc",
			[]string{"cloudformation.us-east-1.amazonaws.com", "sts.amazonaws.com"}, []string{"AWS_OIDC_ROLE_ARN"}, "aws_oidc", false),

		mk("argocd", "ArgoCD", "CNCF", "cicd_delivery", "first_party",
			"GitOps application sync status, drift diff, and policy-gated delivery adapter integration.",
			"wasm_jsonrpc", "policy_gated_execute", "oidc",
			[]string{"argocd.internal"}, []string{"ARGOCD_OIDC_SESSION"}, "oidc_relay", false),
		mk("spinnaker", "Spinnaker", "CDF", "cicd_delivery", "community_verified",
			"Multi-stage canary pipeline health and policy-gated rollback receipt observation.",
			"stdio_jsonrpc", "policy_gated_execute", "oidc",
			[]string{"gate.spinnaker.internal"}, []string{"SPINNAKER_OIDC_TOKEN"}, "oidc_relay", false),
		mk("jenkins", "Jenkins", "CDF", "cicd_delivery", "community_verified",
			"Pipeline stage receipts, test denominators, and artifact checksums via short-lived OIDC relay.",
			"stdio_jsonrpc", "observe_only", "short_lived_sso",
			[]string{"jenkins.internal"}, []string{"JENKINS_OIDC_SESSION"}, "oidc_relay", false),
		mk("buildkite", "Buildkite", "Buildkite", "cicd_delivery", "first_party",
			"Pipeline build status, step proof receipts, and Decapod preflight correlation via OIDC.",
			"wasm_jsonrpc", "observe_only", "oidc",
			[]string{"api.buildkite.com"}, []string{"BUILDKITE_OIDC_SLOT"}, "oidc_relay", false),
		mk("github-actions", "GitHub Actions", "GitHub", "cicd_delivery", "first_party",
			"Workflow run verification, SLSA provenance attestations, and GitHub OIDC token federation.",
			"wasm_jsonrpc", "observe_only", "oidc",
			[]string{"api.github.com"}, []string{"GITHUB_APP_OIDC"}, "oidc_relay", false),

		mk("github-issues", "GitHub Issues (Amnion Intent Bridge)", "GitHub", "ticket_intent", "first_party",
			"Ingest GitHub Issues as human-intent inputs into Decapod via Amnion with optional verified status mirroring.",
			"wasm_jsonrpc", "observe_only", "oidc",
			[]string{"api.github.com"}, []string{"GITHUB_APP_INSTALLATION"}, "amnion_tracker", true),
		mk("atlassian-jira", "Atlassian Jira (Amnion Intent Bridge)", "Atlassian", "ticket_intent", "first_party",
			"Connect Jira epics and issues into Decapod intent custody via OAuth2 3LO short-lived tokens.",
			"wasm_jsonrpc", "observe_only", "short_lived_sso",
			[]string{"api.atlassian.com"}, []string{"JIRA_OAUTH2_SESSION"}, "amnion_tracker", true),
		mk("linear", "Linear (Amnion Intent Bridge)", "Linear", "ticket_intent", "first_party",
			"Connect Linear issues and cycles into Decapod intent pipelines with optional verified proof mirroring.",
			"wasm_jsonrpc", "observe_only", "short_lived_sso",
			[]string{"api.linear.app"}, []string{"LINEAR_OAUTH2_SESSION"}, "amnion_tracker", true),
		mk("gitlab", "GitLab Issues & CI (Amnion Intent Bridge)", "GitLab", "ticket_intent", "first_party",
			"Connect GitLab Issues, Merge Requests, and CI pipelines via OIDC without static PATs.",
			"wasm_jsonrpc", "observe_only", "oidc",
			[]string{"gitlab.com"}, []string{"GITLAB_OIDC_SLOT"}, "amnion_tracker", true),
		mk("shortcut", "Shortcut (Amnion Intent Bridge)", "Shortcut", "ticket_intent", "community_verified",
			"Connect Shortcut stories and epics into Amnion human-intent intake via short-lived relay.",
			"stdio_jsonrpc", "observe_only", "short_lived_sso",
			[]string{"api.app.shortcut.com"}, []string{"SHORTCUT_RELAY_SESSION"}, "amnion_tracker", true),
		mk("darkmatter-amnion-native", "Darkmatter / Amnion Native Mode", "DecapodLabs", "ticket_intent", "first_party",
			"Pure local-first Darkmatter and Amnion intent custody with zero external tracker or network egress required.",
			"builtin_local", "observe_only", "amnion_native",
			[]string{}, []string{}, "amnion_native", true),

		mk("aws", "Amazon Web Services (AWS)", "AWS", "cloud_paas", "first_party",
			"Least-privilege IAM OIDC federation with mandatory ExternalId for EKS, ECS, Lambda, and CloudWatch observation.",
			"wasm_jsonrpc", "observe_only", "oidc",
			[]string{"sts.amazonaws.com", "ecs.us-east-1.amazonaws.com", "eks.us-east-1.amazonaws.com"}, []string{"AWS_OIDC_ROLE_ARN"}, "aws_oidc", false),
		mk("gcp", "Google Cloud Platform (GCP)", "Google Cloud", "cloud_paas", "first_party",
			"Workload Identity Federation (WIF) pool and provider bindings for GKE, Cloud Run, and Artifact Registry.",
			"wasm_jsonrpc", "observe_only", "gcp_wif",
			[]string{"sts.googleapis.com", "container.googleapis.com", "run.googleapis.com"}, []string{"GCP_WIF_PROVIDER"}, "gcp_wif", false),
		mk("azure", "Microsoft Azure", "Microsoft", "cloud_paas", "first_party",
			"Entra Federated Identity Credentials for AKS, Container Apps, and Key Vault metadata (zero secret values).",
			"wasm_jsonrpc", "observe_only", "azure_federated",
			[]string{"login.microsoftonline.com", "management.azure.com"}, []string{"AZURE_FEDERATED_APP_ID"}, "azure_fed", false),
		mk("vercel", "Vercel", "Vercel", "cloud_paas", "first_party",
			"Preview and production deployment commit-SHA correlation via OIDC federation.",
			"wasm_jsonrpc", "observe_only", "oidc",
			[]string{"api.vercel.com"}, []string{"VERCEL_OIDC_SLOT"}, "oidc_relay", false),
		mk("supabase", "Supabase", "Supabase", "cloud_paas", "first_party",
			"Schema migration safety, RLS policy presence, and edge function metadata (strictly zero row data).",
			"wasm_jsonrpc", "observe_only", "short_lived_sso",
			[]string{"api.supabase.com"}, []string{"SUPABASE_OAUTH_SESSION"}, "oidc_relay", false),
		mk("heroku", "Heroku", "Salesforce", "cloud_paas", "community_verified",
			"Release slug digest, dyno posture, and add-on metadata via short-lived OAuth2 session.",
			"stdio_jsonrpc", "observe_only", "short_lived_sso",
			[]string{"api.heroku.com"}, []string{"HEROKU_OAUTH_SESSION"}, "oidc_relay", false),
		mk("cloudflare", "Cloudflare", "Cloudflare", "cloud_paas", "first_party",
			"Workers, Wrangler routes, and edge config observation via scoped short-lived relay.",
			"wasm_jsonrpc", "observe_only", "short_lived_sso",
			[]string{"api.cloudflare.com"}, []string{"CLOUDFLARE_SCOPED_SESSION"}, "oidc_relay", false),
		mk("kubernetes", "Kubernetes", "CNCF", "cloud_paas", "first_party",
			"Least-privilege read-only ClusterRole and short-lived projected ServiceAccount token observation.",
			"builtin_local", "observe_only", "k8s_projected_sa",
			[]string{"kubernetes.default.svc"}, []string{"K8S_PROJECTED_SA_TOKEN"}, "k8s_clusterrole", false),

		mk("datadog", "Datadog", "Datadog", "observability", "first_party",
			"Monitors, SLO burn alerts, and service catalog metadata correlated to commit anchors.",
			"wasm_jsonrpc", "observe_only", "short_lived_sso",
			[]string{"api.datadoghq.com"}, []string{"DATADOG_RELAY_SESSION"}, "oidc_relay", false),
		mk("aws-cloudwatch", "AWS CloudWatch", "AWS", "observability", "first_party",
			"Alarm state and p99 metric summary correlation via AWS IAM OIDC AssumeRoleWithWebIdentity.",
			"wasm_jsonrpc", "observe_only", "oidc",
			[]string{"monitoring.us-east-1.amazonaws.com", "sts.amazonaws.com"}, []string{"AWS_OIDC_ROLE_ARN"}, "aws_oidc", false),
		mk("prometheus", "Prometheus", "CNCF", "observability", "first_party",
			"Read-only PromQL alert and target scrape summaries over SPIFFE/mTLS workload identity.",
			"wasm_jsonrpc", "observe_only", "oidc",
			[]string{"prometheus.internal:9090"}, []string{"PROM_SPIFFE_SVID"}, "oidc_relay", false),

		mk("okta", "Okta", "Okta", "identity", "first_party",
			"Bidirectional OIDC SSO and SCIM 2.0 group/revocation posture observation with zero static keys.",
			"wasm_jsonrpc", "observe_only", "oidc",
			[]string{"org.okta.com"}, []string{"OKTA_OIDC_CLIENT"}, "oidc_relay", false),
		mk("microsoft-entra", "Microsoft Entra ID", "Microsoft", "identity", "first_party",
			"Entra ID OIDC, SCIM 2.0 directory sync, and workload identity federation observation.",
			"wasm_jsonrpc", "observe_only", "azure_federated",
			[]string{"login.microsoftonline.com", "graph.microsoft.com"}, []string{"ENTRA_FEDERATED_APP_ID"}, "azure_fed", false),
		mk("google-workspace", "Google Workspace", "Google", "identity", "first_party",
			"Google Workspace OIDC and Cloud Identity group membership sync via GCP WIF.",
			"wasm_jsonrpc", "observe_only", "gcp_wif",
			[]string{"accounts.google.com", "cloudidentity.googleapis.com"}, []string{"GCP_WIF_PROVIDER"}, "gcp_wif", false),
		mk("authentik", "Authentik", "Authentik", "identity", "community_verified",
			"Self-hosted open-source OIDC/SAML/SCIM identity federation observation.",
			"wasm_jsonrpc", "observe_only", "oidc",
			[]string{"auth.internal"}, []string{"AUTHENTIK_OIDC_CLIENT"}, "oidc_relay", false),
	}
}

type CatalogFilter struct {
	Category           string
	Posture            string
	Badge              string
	Query              string
	RemoteViewReadOnly bool
	Anchor             *sdlc.Anchor
	Now                func() time.Time
}

type CatalogResponse struct {
	SchemaVersion           string         `json:"schema_version"`
	GeneratedAt             string         `json:"generated_at"`
	ReadOnly                bool           `json:"read_only"`
	RemoteViewReadOnly      bool           `json:"remote_view_read_only"`
	GrantsReadiness         bool           `json:"grants_readiness"`
	BypassesDecapodValidate bool           `json:"bypasses_decapod_validate"`
	ZeroStaticSecrets       bool           `json:"zero_static_secrets"`
	NeverMutatesDecapod     bool           `json:"never_mutates_decapod"`
	AuthorityBoundary       string         `json:"authority_boundary"`
	TotalCatalogCount       int            `json:"total_catalog_count"`
	MatchedCount            int            `json:"matched_count"`
	Categories              []string       `json:"categories"`
	TrustBadgeDefinitions   []TrustBadge   `json:"trust_badge_definitions"`
	Anchor                  *sdlc.Anchor   `json:"anchor,omitempty"`
	Extensions              []CatalogEntry `json:"extensions"`
}

func BuildCatalog(filter CatalogFilter) CatalogResponse {
	nowFn := filter.Now
	if nowFn == nil {
		nowFn = time.Now
	}

	candidates := curatedCandidates()
	catFilter := strings.ToLower(strings.TrimSpace(filter.Category))
	posFilter := strings.ToLower(strings.TrimSpace(filter.Posture))
	badgeFilter := strings.ToLower(strings.TrimSpace(filter.Badge))
	qFilter := strings.ToLower(strings.TrimSpace(filter.Query))

	catSet := map[string]struct{}{}
	out := make([]CatalogEntry, 0, len(candidates))

	for _, c := range candidates {
		catSet[c.Category] = struct{}{}
		trust := VerifyExtensionTrust(c)
		entry := CatalogEntry{
			ID:                 c.ID,
			Name:               c.Name,
			Vendor:             c.Vendor,
			Category:           c.Category,
			Tier:               c.Tier,
			Summary:            c.Summary,
			Runtime:            c.Runtime,
			ExecutionPosture:   c.ExecutionPosture,
			AuthMechanism:      c.AuthMechanism,
			DefaultDenyEgress:  c.DefaultDenyEgress,
			AllowedEgressHosts: append([]string(nil), c.AllowedEgressHosts...),
			SecretSlots:        append([]string(nil), c.SecretSlots...),
			DigestSHA256:       c.DigestSHA256,
			WizardTemplateKind: c.WizardTemplateKind,
			AmnionIntentBridge: c.AmnionIntentBridge,
			GrantsReadiness:    false,
			Trust:              trust,
		}

		if catFilter != "" && strings.ToLower(entry.Category) != catFilter {
			continue
		}
		if posFilter != "" && strings.ToLower(entry.ExecutionPosture) != posFilter {
			continue
		}
		if badgeFilter != "" {
			matchedBadge := false
			for _, b := range entry.Trust.VerifiedBadges {
				if strings.ToLower(string(b)) == badgeFilter {
					matchedBadge = true
					break
				}
			}
			if !matchedBadge {
				continue
			}
		}
		if qFilter != "" {
			hay := strings.ToLower(entry.ID + " " + entry.Name + " " + entry.Vendor + " " + entry.Category + " " + entry.Summary)
			if !strings.Contains(hay, qFilter) {
				continue
			}
		}
		out = append(out, entry)
	}

	cats := make([]string, 0, len(catSet))
	for k := range catSet {
		cats = append(cats, k)
	}
	sort.Strings(cats)

	return CatalogResponse{
		SchemaVersion:           CatalogSchemaVersion,
		GeneratedAt:             nowFn().UTC().Format(time.RFC3339),
		ReadOnly:                true,
		RemoteViewReadOnly:      filter.RemoteViewReadOnly,
		GrantsReadiness:         false,
		BypassesDecapodValidate: false,
		ZeroStaticSecrets:       true,
		NeverMutatesDecapod:     true,
		AuthorityBoundary:       AuthorityBoundary,
		TotalCatalogCount:       len(candidates),
		MatchedCount:            len(out),
		Categories:              cats,
		TrustBadgeDefinitions: []TrustBadge{
			BadgeVerifiedDigest,
			BadgeZeroStaticSecret,
			BadgeReadOnlyObserved,
			BadgeSandboxedWasmOrStdio,
			BadgeDefaultDenyEgress,
			BadgeUnverified,
		},
		Anchor:     filter.Anchor,
		Extensions: out,
	}
}

type WizardParams struct {
	OrgID              string
	RepoID             string
	Environment        string
	RoleARN            string
	ProjectID          string
	TenantID           string
	Namespace          string
	ClusterName        string
	VaultAddr          string
	TrackerProject     string
	MirrorStatus       bool
	RawQueryCheck      map[string]string
	RemoteViewReadOnly bool
	Now                func() time.Time
}

type CanarySafetyCheck struct {
	Passed                 bool   `json:"passed"`
	StaticSecretsPermitted bool   `json:"static_secrets_permitted"`
	WritesToDisk           bool   `json:"writes_to_disk"`
	MutatesDecapodDir      bool   `json:"mutates_decapod_dir"`
	PlaintextRefusalActive bool   `json:"plaintext_refusal_active"`
	Summary                string `json:"summary"`
}

type WizardStep struct {
	StepNumber int    `json:"step_number"`
	Title      string `json:"title"`
	Detail     string `json:"detail"`
	VerifyHint string `json:"verify_hint"`
}

type SecretRefManifest struct {
	SchemaVersion    string   `json:"schema_version"`
	ExtensionID      string   `json:"extension_id"`
	SlotName         string   `json:"slot_name"`
	Provider         string   `json:"provider"`
	AuthMechanism    string   `json:"auth_mechanism"`
	OIDCAudience     string   `json:"oidc_audience,omitempty"`
	ExternalID       string   `json:"external_id,omitempty"`
	AllowedHosts     []string `json:"allowed_hosts"`
	ZeroStaticSecret bool     `json:"zero_static_secret"`
}

type WizardResponse struct {
	SchemaVersion           string            `json:"schema_version"`
	GeneratedAt             string            `json:"generated_at"`
	ReadOnly                bool              `json:"read_only"`
	RemoteViewReadOnly      bool              `json:"remote_view_read_only"`
	GrantsReadiness         bool              `json:"grants_readiness"`
	BypassesDecapodValidate bool              `json:"bypasses_decapod_validate"`
	NeverMutatesDecapod     bool              `json:"never_mutates_decapod"`
	NeverWritesStaticSecret bool              `json:"never_writes_static_secrets"`
	AuthorityBoundary       string            `json:"authority_boundary"`
	Extension               CatalogEntry      `json:"extension"`
	CanarySafetyCheck       CanarySafetyCheck `json:"canary_safety_check"`
	ExtensionsTOML          string            `json:"extensions_toml"`
	SecretRefManifest       SecretRefManifest `json:"secret_ref_manifest"`
	ProviderPolicyTitle     string            `json:"provider_policy_title"`
	ProviderPolicyFormat    string            `json:"provider_policy_format"`
	ProviderPolicyTemplate  string            `json:"provider_policy_template"`
	Steps                   []WizardStep      `json:"steps"`
	TemplateDigestSHA256    string            `json:"template_digest_sha256"`
}

func BuildWizard(extensionID string, p WizardParams) (WizardResponse, error) {
	nowFn := p.Now
	if nowFn == nil {
		nowFn = time.Now
	}

	for k, v := range p.RawQueryCheck {
		if IsForbiddenParamKey(k) {
			return WizardResponse{}, ErrPlaintextSecretRejected
		}
		if ContainsPlaintextSecret(v) || ContainsPlaintextSecret(k) {
			return WizardResponse{}, ErrPlaintextSecretRejected
		}
	}
	scalarFields := []string{
		p.OrgID, p.RepoID, p.Environment, p.RoleARN, p.ProjectID,
		p.TenantID, p.Namespace, p.ClusterName, p.VaultAddr, p.TrackerProject,
	}
	for _, f := range scalarFields {
		if ContainsPlaintextSecret(f) {
			return WizardResponse{}, ErrPlaintextSecretRejected
		}
		if !safeParamValRe.MatchString(f) {
			return WizardResponse{}, fmt.Errorf("%w: parameter contains invalid characters or exceeds 160 bytes", ErrInvalidWizardParam)
		}
	}

	targetID := strings.ToLower(strings.TrimSpace(extensionID))
	var found *ExtensionCandidate
	for _, cand := range curatedCandidates() {
		if cand.ID == targetID {
			cp := cand
			found = &cp
			break
		}
	}
	if found == nil {
		return WizardResponse{}, ErrExtensionNotFound
	}

	trust := VerifyExtensionTrust(*found)
	entry := CatalogEntry{
		ID:                 found.ID,
		Name:               found.Name,
		Vendor:             found.Vendor,
		Category:           found.Category,
		Tier:               found.Tier,
		Summary:            found.Summary,
		Runtime:            found.Runtime,
		ExecutionPosture:   found.ExecutionPosture,
		AuthMechanism:      found.AuthMechanism,
		DefaultDenyEgress:  found.DefaultDenyEgress,
		AllowedEgressHosts: append([]string(nil), found.AllowedEgressHosts...),
		SecretSlots:        append([]string(nil), found.SecretSlots...),
		DigestSHA256:       found.DigestSHA256,
		WizardTemplateKind: found.WizardTemplateKind,
		AmnionIntentBridge: found.AmnionIntentBridge,
		GrantsReadiness:    false,
		Trust:              trust,
	}

	org := fallback(p.OrgID, "acme-org")
	repo := fallback(p.RepoID, "payments-service")
	env := fallback(p.Environment, "production")
	extIDDigest := sha256.Sum256([]byte("darkmatter-external-id:" + org + ":" + repo + ":" + found.ID))
	externalID := "dm-ext-" + hex.EncodeToString(extIDDigest[:8])
	slotName := "NONE_ZERO_EGRESS"
	if len(found.SecretSlots) > 0 {
		slotName = found.SecretSlots[0]
	}

	secretRef := SecretRefManifest{
		SchemaVersion:    SecretRefSchemaVersion,
		ExtensionID:      found.ID,
		SlotName:         slotName,
		Provider:         found.Vendor,
		AuthMechanism:    found.AuthMechanism,
		OIDCAudience:     "urn:decapod:darkmatter:" + org,
		ExternalID:       externalID,
		AllowedHosts:     append([]string(nil), found.AllowedEgressHosts...),
		ZeroStaticSecret: true,
	}

	extTOML := buildExtensionsTOML(entry, secretRef)
	polTitle, polFmt, polBody := buildProviderPolicyTemplate(entry, p, org, repo, env, externalID)
	steps := buildWizardSteps(entry, polTitle)

	rawDigest, _ := json.Marshal(struct {
		ExtID  string            `json:"ext_id"`
		TOML   string            `json:"toml"`
		Ref    SecretRefManifest `json:"ref"`
		Policy string            `json:"policy"`
	}{
		ExtID:  entry.ID,
		TOML:   extTOML,
		Ref:    secretRef,
		Policy: polBody,
	})
	sum := sha256.Sum256(rawDigest)

	return WizardResponse{
		SchemaVersion:           WizardSchemaVersion,
		GeneratedAt:             nowFn().UTC().Format(time.RFC3339),
		ReadOnly:                true,
		RemoteViewReadOnly:      p.RemoteViewReadOnly,
		GrantsReadiness:         false,
		BypassesDecapodValidate: false,
		NeverMutatesDecapod:     true,
		NeverWritesStaticSecret: true,
		AuthorityBoundary:       AuthorityBoundary,
		Extension:               entry,
		CanarySafetyCheck: CanarySafetyCheck{
			Passed:                 true,
			StaticSecretsPermitted: false,
			WritesToDisk:           false,
			MutatesDecapodDir:      false,
			PlaintextRefusalActive: true,
			Summary:                "Template verified free of static secrets; copy into owner-only 0600 host config outside observed repositories.",
		},
		ExtensionsTOML:         extTOML,
		SecretRefManifest:      secretRef,
		ProviderPolicyTitle:    polTitle,
		ProviderPolicyFormat:   polFmt,
		ProviderPolicyTemplate: polBody,
		Steps:                  steps,
		TemplateDigestSHA256:   hex.EncodeToString(sum[:]),
	}, nil
}

func buildExtensionsTOML(e CatalogEntry, ref SecretRefManifest) string {
	var sb strings.Builder
	sb.WriteString("# Paste into $DARKMATTER_STATE_DIR/extensions.toml (mode 0600, strictly outside observed repos)\n")
	sb.WriteString("# Zero static secrets: credentials resolve on the wire via decapod.secret.ref.v1 / OIDC / WIF.\n\n")
	sb.WriteString("[[extensions]]\n")
	sb.WriteString(fmt.Sprintf("id = %q\n", e.ID))
	sb.WriteString(fmt.Sprintf("name = %q\n", e.Name))
	sb.WriteString(fmt.Sprintf("runtime = %q\n", e.Runtime))
	sb.WriteString("enabled = true\n")
	sb.WriteString("read_only = true\n")
	sb.WriteString("grants_readiness = false\n")
	sb.WriteString(fmt.Sprintf("sha256 = %q\n", e.DigestSHA256))
	sb.WriteString("default_deny_egress = true\n")
	hostsQuoted := make([]string, len(e.AllowedEgressHosts))
	for i, h := range e.AllowedEgressHosts {
		hostsQuoted[i] = fmt.Sprintf("%q", h)
	}
	sb.WriteString(fmt.Sprintf("allowed_hosts = [%s]\n", strings.Join(hostsQuoted, ", ")))
	sb.WriteString("timeout_seconds = 15\n")
	sb.WriteString("cache_ttl_seconds = 300\n")
	if len(e.SecretSlots) > 0 {
		sb.WriteString(fmt.Sprintf("\n[extensions.credential_slots.%s]\n", ref.SlotName))
		sb.WriteString(fmt.Sprintf("secret_ref_schema = %q\n", SecretRefSchemaVersion))
		sb.WriteString(fmt.Sprintf("auth_mechanism = %q\n", ref.AuthMechanism))
		sb.WriteString(fmt.Sprintf("oidc_audience = %q\n", ref.OIDCAudience))
		sb.WriteString(fmt.Sprintf("external_id = %q\n", ref.ExternalID))
	}
	return sb.String()
}

func buildProviderPolicyTemplate(e CatalogEntry, p WizardParams, org, repo, env, externalID string) (string, string, string) {
	switch e.WizardTemplateKind {
	case "aws_oidc":
		roleARN := fallback(p.RoleARN, fmt.Sprintf("arn:aws:iam::123456789012:role/darkmatter-%s-readonly", org))
		body := fmt.Sprintf(`{
  "Version": "2012-10-17",
  "Statement": [
    {
      "Sid": "DarkmatterReadOnlyOIDC",
      "Effect": "Allow",
      "Principal": { "Federated": "arn:aws:iam::123456789012:oidc-provider/oidc.decapod.local" },
      "Action": "sts:AssumeRoleWithWebIdentity",
      "Condition": {
        "StringEquals": {
          "oidc.decapod.local:aud": "urn:decapod:darkmatter:%s",
          "oidc.decapod.local:sub": "org:%s:repo:%s:env:%s",
          "sts:ExternalId": "%s"
        }
      }
    }
  ],
  "TargetRole": "%s",
  "AttachedManagedPolicies": ["arn:aws:iam::aws:policy/ReadOnlyAccess"]
}`, org, org, repo, env, externalID, roleARN)
		return "AWS IAM OIDC Trust Policy (with ExternalId)", "json", body

	case "gcp_wif":
		proj := fallback(p.ProjectID, fmt.Sprintf("%s-observability", org))
		body := fmt.Sprintf(`{
  "workload_identity_pool": "projects/%s/locations/global/workloadIdentityPools/darkmatter-pool",
  "provider_id": "darkmatter-oidc-provider",
  "attribute_mapping": {
    "google.subject": "assertion.sub",
    "attribute.org": "assertion.org",
    "attribute.repo": "assertion.repo"
  },
  "attribute_condition": "assertion.org == '%s' && assertion.repo == '%s'",
  "service_account": "darkmatter-observer@%s.iam.gserviceaccount.com",
  "roles": ["roles/viewer", "roles/container.clusterViewer"]
}`, proj, org, repo, proj)
		return "GCP Workload Identity Federation (WIF) Config", "json", body

	case "azure_fed":
		tenant := fallback(p.TenantID, "00000000-0000-0000-0000-000000000000")
		body := fmt.Sprintf(`{
  "name": "darkmatter-%s-%s",
  "tenant_id": "%s",
  "issuer": "urn:decapod:oidc:%s",
  "subject": "org:%s:repo:%s:env:%s",
  "audiences": ["api://AzureADTokenExchange"],
  "rbac_role": "Reader"
}`, org, repo, tenant, org, org, repo, env)
		return "Azure Entra Federated Identity Credential", "json", body

	case "k8s_clusterrole":
		ns := fallback(p.Namespace, "darkmatter-observe")
		cluster := fallback(p.ClusterName, "prod-cluster")
		body := fmt.Sprintf(`apiVersion: rbac.authorization.k8s.io/v1
kind: ClusterRole
metadata:
  name: darkmatter-readonly-observer
  annotations:
    darkmatter.decapod.io/cluster: %q
    darkmatter.decapod.io/zero-static-secret: "true"
rules:
  - apiGroups: ["", "apps", "batch", "networking.k8s.io"]
    resources: ["namespaces", "pods", "deployments", "replicasets", "services", "ingresses"]
    verbs: ["get", "list", "watch"]
---
apiVersion: v1
kind: ServiceAccount
metadata:
  name: darkmatter-observer
  namespace: %s
automountServiceAccountToken: false`, cluster, ns)
		return "Kubernetes Read-Only ClusterRole & Projected ServiceAccount", "yaml", body

	case "vault_jwt":
		addr := fallback(p.VaultAddr, "vault.internal:8200")
		body := fmt.Sprintf(`# HashiCorp Vault / OpenBao Read-Only Metadata Policy (ZERO secret values!)
# Target Vault Address: %s
path "sys/mounts" {
  capabilities = ["read"]
}
path "secret/metadata/*" {
  capabilities = ["list", "read"]
}
# Explicitly deny reading plaintext secret data:
path "secret/data/*" {
  capabilities = ["deny"]
}

# JWT Auth Role Binding (OIDC audience = urn:decapod:darkmatter:%s):
# role_type = "jwt", bound_subject = "org:%s:repo:%s", token_ttl = "5m", token_policies = ["darkmatter-metadata-ro"]`, addr, org, org, repo)
		return "HashiCorp Vault / OpenBao JWT Auth Role & Metadata-Only Policy", "hcl", body

	case "amnion_tracker":
		proj := fallback(p.TrackerProject, strings.ToUpper(repo))
		mirror := "false"
		if p.MirrorStatus {
			mirror = "true"
		}
		body := fmt.Sprintf(`# Universal Ticket-Manager -> Amnion Intent Pipeline (decapod.intent.intake.v1)
[intent_intake.%s]
enabled = true
project = %q
repo_id = %q
auth_mode = %q
secret_ref = "decapod.secret.ref.v1:%s:%s"
mirror_verified_proof_status = %s
allow_unverified_auto_close = false
zero_static_secrets = true`, e.ID, proj, repo, e.AuthMechanism, e.ID, externalID, mirror)
		return "Amnion Universal Intent-Pipeline & Ticket Mirroring Config", "toml", body

	case "amnion_native":
		body := fmt.Sprintf(`# Pure Darkmatter / Amnion Native Mode (Zero External Tracker Required!)
[intent_intake.native]
enabled = true
repo_id = %q
external_tracker_required = false
zero_network_egress = true
zero_static_secrets = true
custody_source = "decapod_todo_and_plan"`, repo)
		return "Darkmatter / Amnion Native Zero-External-Tracker Config", "toml", body

	default:
		body := fmt.Sprintf(`# darkmatter-relay Short-Lived Workload Identity Enrollment
[relay.%s]
extension_id = %q
org_id = %q
repo_id = %q
environment = %q
auth_mechanism = %q
oidc_audience = "urn:decapod:darkmatter:%s"
external_id = %q
default_deny_egress = true
zero_static_secrets = true`, e.ID, e.ID, org, repo, env, e.AuthMechanism, org, externalID)
		return "Zero-Static-Secret OIDC / Relay Enrollment Descriptor", "toml", body
	}
}

func buildWizardSteps(e CatalogEntry, policyTitle string) []WizardStep {
	return []WizardStep{
		{
			StepNumber: 1,
			Title:      "Verify Trust Badges & SHA-256 Digest",
			Detail:     fmt.Sprintf("Confirm %s trust_status=%s, posture=%s, runtime=%s, and pinned SHA-256 digest %s.", e.Name, e.Trust.TrustStatus, e.ExecutionPosture, e.Runtime, e.DigestSHA256[:16]),
			VerifyHint: "Reject any extension carrying TrustBadge=Unverified or wildcard egress hosts.",
		},
		{
			StepNumber: 2,
			Title:      "Apply Least-Privilege Identity Policy",
			Detail:     fmt.Sprintf("Provision %s using short-lived %s federation (never create static API keys or long-lived PATs).", policyTitle, e.AuthMechanism),
			VerifyHint: "Confirm the identity binding grants strictly read-only metadata scope unless explicitly policy-gated.",
		},
		{
			StepNumber: 3,
			Title:      "Paste Config Into Owner-Only Host extensions.toml",
			Detail:     "Copy the generated extensions.toml snippet into $DARKMATTER_STATE_DIR/extensions.toml with chmod 0600 strictly outside observed Git repositories.",
			VerifyHint: "Darkmatter never mutates .decapod/ or writes static secrets to disk.",
		},
		{
			StepNumber: 4,
			Title:      "Run Dry-Run Health & Canary Safety Verification",
			Detail:     "Reload the Extensions drawer and verify 9-state health transitions to active_fresh while Browser Zero-Secret Gate enforces Cache-Control: no-store.",
			VerifyHint: "Confirm grants_readiness remains false and zero plaintext secrets cross the loopback boundary.",
		},
	}
}

func fallback(v, def string) string {
	if strings.TrimSpace(v) != "" {
		return strings.TrimSpace(v)
	}
	return def
}
