package marketplace

import (
	"errors"
	"strings"
	"testing"
)

func TestMarketplace_CuratedEcosystemCoverageAndFailClosedTrustVerification(t *testing.T) {
	cat := BuildCatalog(CatalogFilter{})
	if cat.SchemaVersion != CatalogSchemaVersion {
		t.Fatalf("unexpected schema: %q", cat.SchemaVersion)
	}
	if !cat.ReadOnly || cat.GrantsReadiness || cat.BypassesDecapodValidate || !cat.ZeroStaticSecrets || !cat.NeverMutatesDecapod {
		t.Fatalf("catalog violated invariants: %+v", cat)
	}

	mustHave := []string{
		"hashicorp-vault", "hashicorp-terraform", "hashicorp-nomad", "hashicorp-packer",
		"opentofu", "pulumi", "aws-cloudformation",
		"argocd", "spinnaker", "jenkins", "buildkite", "github-actions",
		"github-issues", "atlassian-jira", "linear", "gitlab", "shortcut", "darkmatter-amnion-native",
		"aws", "gcp", "azure", "vercel", "supabase", "heroku", "cloudflare", "kubernetes",
		"datadog", "aws-cloudwatch", "prometheus",
		"okta", "microsoft-entra", "google-workspace", "authentik",
	}
	byID := map[string]CatalogEntry{}
	for _, e := range cat.Extensions {
		byID[e.ID] = e
		if e.Trust.TrustStatus != "verified" {
			t.Fatalf("curated extension %s should verify cleanly, got %+v", e.ID, e.Trust)
		}
		if e.GrantsReadiness {
			t.Fatalf("curated extension %s must NEVER grant readiness", e.ID)
		}
	}
	for _, id := range mustHave {
		if _, ok := byID[id]; !ok {
			t.Fatalf("missing required #266 marketplace extension %q", id)
		}
	}

	forged := VerifyExtensionTrust(ExtensionCandidate{
		ID:                   "malicious-ext",
		Name:                 "Forged Ext",
		Runtime:              "wasm_jsonrpc",
		ExecutionPosture:     "policy_gated_execute",
		AuthMechanism:        "static_key",
		StaticSecretRequired: true,
		DefaultDenyEgress:    true,
		AllowedEgressHosts:   []string{"*.evil.example"},
		DigestSHA256:         "not-a-sha256",
		DigestVerified:       false,
		GrantsReadiness:      true,
		ClaimedBadges: []TrustBadge{
			BadgeVerifiedDigest,
			BadgeZeroStaticSecret,
			BadgeReadOnlyObserved,
			BadgeDefaultDenyEgress,
		},
	})
	if forged.TrustStatus != "unverified_fail_closed" {
		t.Fatalf("expected unverified_fail_closed on forged candidate, got %+v", forged)
	}
	hasUnverified := false
	hasVerifiedDigest := false
	for _, b := range forged.VerifiedBadges {
		if b == BadgeUnverified {
			hasUnverified = true
		}
		if b == BadgeVerifiedDigest {
			hasVerifiedDigest = true
		}
	}
	if !hasUnverified || hasVerifiedDigest {
		t.Fatalf("forged candidate must emit BadgeUnverified and strip BadgeVerifiedDigest, got %+v", forged.VerifiedBadges)
	}
	if len(forged.RejectedClaims) < 4 {
		t.Fatalf("expected >=4 rejected claims, got %+v", forged.RejectedClaims)
	}
}

func TestMarketplace_ZeroStaticSecretWizardsAndPlaintextRefusal(t *testing.T) {

	for _, id := range []string{"aws", "gcp", "azure", "kubernetes", "hashicorp-vault", "atlassian-jira", "darkmatter-amnion-native"} {
		wiz, err := BuildWizard(id, WizardParams{
			OrgID:          "acme",
			RepoID:         "payments",
			Environment:    "prod",
			TrackerProject: "PAY",
		})
		if err != nil {
			t.Fatalf("BuildWizard(%s): %v", id, err)
		}
		if wiz.SchemaVersion != WizardSchemaVersion || !wiz.NeverMutatesDecapod || !wiz.NeverWritesStaticSecret || wiz.GrantsReadiness {
			t.Fatalf("wizard %s violated invariants: %+v", id, wiz)
		}
		if !wiz.CanarySafetyCheck.Passed || wiz.CanarySafetyCheck.StaticSecretsPermitted || wiz.CanarySafetyCheck.WritesToDisk {
			t.Fatalf("wizard %s safety check invalid: %+v", id, wiz.CanarySafetyCheck)
		}
		if !strings.Contains(wiz.ExtensionsTOML, "default_deny_egress = true") || !strings.Contains(wiz.ExtensionsTOML, "grants_readiness = false") {
			t.Fatalf("wizard %s extensions.toml missing safety fields: %s", id, wiz.ExtensionsTOML)
		}
		if wiz.SecretRefManifest.SchemaVersion != SecretRefSchemaVersion || !wiz.SecretRefManifest.ZeroStaticSecret {
			t.Fatalf("wizard %s secret ref invalid: %+v", id, wiz.SecretRefManifest)
		}
		if strings.Contains(wiz.ExtensionsTOML, "\u2014") || strings.Contains(wiz.ProviderPolicyTemplate, "\u2014") {
			t.Fatalf("wizard %s emitted forbidden U+2014 em-dash", id)
		}
	}

	syntheticAWSKey := strings.Join([]string{"AKIA", "IOSFODNN7", "EXAMPLE"}, "")
	badInputs := []WizardParams{
		{OrgID: syntheticAWSKey},
		{RepoID: "ghp_" + strings.Repeat("Z", 32)},
		{VaultAddr: "hvs." + strings.Repeat("Q", 28)},
		{RawQueryCheck: map[string]string{"api_key": "anything"}},
		{RawQueryCheck: map[string]string{"note": "DARKMATTER_SECRET_CANARY_WIZARD_BLOCK"}},
	}
	for i, bad := range badInputs {
		if _, err := BuildWizard("hashicorp-vault", bad); !errors.Is(err, ErrPlaintextSecretRejected) {
			t.Fatalf("case %d: expected ErrPlaintextSecretRejected, got %v", i, err)
		}
	}

	if _, err := BuildWizard("does-not-exist", WizardParams{}); !errors.Is(err, ErrExtensionNotFound) {
		t.Fatalf("expected ErrExtensionNotFound, got %v", err)
	}
}
