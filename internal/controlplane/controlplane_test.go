package controlplane

import (
	"context"
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/DecapodLabs/darkmatter/internal/delivery"
	"github.com/DecapodLabs/darkmatter/internal/sdlc"
	"github.com/DecapodLabs/darkmatter/internal/sdlc/connectors"
	"github.com/DecapodLabs/darkmatter/internal/vaultbridge"
	"github.com/DecapodLabs/darkmatter/internal/warroom"
)

func TestControlPlane_ManifestAll12DomainsAndRoleIsolation(t *testing.T) {
	ctx := context.Background()
	repoDir := t.TempDir()
	decapodDir := filepath.Join(repoDir, ".decapod")
	if err := os.MkdirAll(decapodDir, 0o755); err != nil {
		t.Fatalf("mkdir .decapod: %v", err)
	}
	cfgTOML := `schema_version = "1.0.0"

[custody]
isolation = "worktree"

[repo]
product_name = "darkmatter-test"
backend = "local"
base_branch = "main"
container_workspaces = false

[repo.observation_publication]
enabled = true

[proof]
validation_buildkite_preflights = false

[[proof.commands]]
name = "build"

[[proof.commands]]
name = "go-test"

[proof.required_profile]
id = "repo.pr-readiness.v1"
`
	if err := os.WriteFile(filepath.Join(decapodDir, "config.toml"), []byte(cfgTOML), 0o600); err != nil {
		t.Fatalf("write config.toml: %v", err)
	}

	plane := delivery.NewPlane(delivery.PlaneOptions{})
	sdlcHost := sdlc.NewHost(sdlc.HostOptions{ExplicitConfig: &sdlc.HostConfig{}, DisableDiskCache: true})
	connReg := connectors.NewRegistry(connectors.RegistryOptions{})
	vBridge := vaultbridge.New(vaultbridge.Config{Enabled: false})
	wrStore := warroom.NewStore(nil)
	store := NewStore(StoreOptions{
		Now: func() time.Time { return time.Date(2026, 12, 16, 14, 0, 0, 0, time.UTC) },
	})

	baseInput := func(role Role, aal AALLevel, remote bool) BuildInput {
		return BuildInput{
			Caller: CallerContext{
				Principal:          "alice@example.invalid",
				Role:               role,
				AAL:                aal,
				OrgID:              "org-test",
				RepoID:             "darkmatter-test",
				Environment:        "prod",
				AllowedRepos:       []string{"darkmatter-test"},
				RemoteViewReadOnly: remote,
			},
			RepoRoot:          repoDir,
			SDLCHost:          sdlcHost,
			ConnectorRegistry: connReg,
			DeliveryPlane:     plane,
			VaultBridge:       vBridge,
			WarRoomStore:      wrStore,
			AmnionEnabled:     true,
		}
	}

	adminManifest := store.BuildManifest(ctx, baseInput(RoleOrgAdmin, AAL1, false))
	if adminManifest.SchemaVersion != ManifestSchemaVersion {
		t.Fatalf("unexpected schema_version: %s", adminManifest.SchemaVersion)
	}
	if adminManifest.DomainCount != 12 || len(adminManifest.Domains) != 12 || len(adminManifest.CapabilityMatrix) != 12 {
		t.Fatalf("expected 12 domains, got %d/%d/%d", adminManifest.DomainCount, len(adminManifest.Domains), len(adminManifest.CapabilityMatrix))
	}
	if adminManifest.RuntimeMode != "local_mode" || !adminManifest.AAL2StepUpRequired || adminManifest.GrantsReadiness || adminManifest.BypassesDecapodValidate || !adminManifest.ZeroRepoWrites {
		t.Fatalf("unexpected admin manifest invariants: %+v", adminManifest)
	}
	if adminManifest.HostedOnlyCount < 4 || adminManifest.LocalEffectiveCount < 6 {
		t.Fatalf("expected honest split between local_effective (%d) and hosted_only_unavailable (%d)", adminManifest.LocalEffectiveCount, adminManifest.HostedOnlyCount)
	}

	var reposDom *DomainProjection
	var orgDom *DomainProjection
	for i := range adminManifest.Domains {
		switch adminManifest.Domains[i].DomainID {
		case DomainReposEnrollment:
			reposDom = &adminManifest.Domains[i]
		case DomainOrgSeats:
			orgDom = &adminManifest.Domains[i]
		}
	}
	if reposDom == nil || reposDom.EffectiveConfig["local_config_toml_present"] != true || reposDom.EffectiveConfig["product_name"] != "darkmatter-test" {
		t.Fatalf("expected local .decapod/config.toml surfaced in repos_enrollment: %+v", reposDom)
	}
	if orgDom == nil || !orgDom.HostedOnlyUnavailable || orgDom.Availability != AvailabilityHostedOnlyUnavailable {
		t.Fatalf("expected org_seats tagged hosted_only_unavailable in local_mode: %+v", orgDom)
	}

	contribManifest := store.BuildManifest(ctx, baseInput(RoleContributor, AAL2, false))
	if contribManifest.Principal.Role != RoleContributor || contribManifest.Principal.CLIRole != "contributor" {
		t.Fatalf("unexpected contributor principal: %+v", contribManifest.Principal)
	}
	for _, d := range contribManifest.Domains {
		for _, act := range d.Actions {
			if !act.ContributorAllowed {
				t.Fatalf("domain %s exposed non-contributor action %s to contributor!", d.DomainID, act.ActionID)
			}
		}
		if d.DomainID == DomainOrgSeats {
			if _, leaked := d.EffectiveConfig["billing_portal_handoff"]; leaked {
				t.Fatalf("org_seats leaked billing_portal_handoff to contributor")
			}
			if !d.AdminFieldsRedacted {
				t.Fatalf("expected org_seats admin_fields_redacted=true for contributor")
			}
		}
		if d.DomainID == DomainInboundIAM {
			if _, leaked := d.EffectiveConfig["inbound_idps"]; leaked {
				t.Fatalf("inbound_iam leaked inbound_idps admin config to contributor")
			}
			if !d.AdminFieldsRedacted {
				t.Fatalf("expected inbound_iam admin_fields_redacted=true for contributor")
			}
		}
		if d.DomainID == DomainSDLCConnectors {
			if _, leaked := d.EffectiveConfig["webhook_slot_bindings"]; leaked {
				t.Fatalf("sdlc_connectors leaked webhook_slot_bindings to contributor")
			}
		}
	}

	for _, tc := range []struct {
		name   string
		role   Role
		remote bool
	}{
		{"overseer_local", RoleOverseer, false},
		{"remote_view_locked_even_if_admin_hint", RoleOrgAdmin, true},
	} {
		m := store.BuildManifest(ctx, baseInput(tc.role, AAL2, tc.remote))
		if !m.ReadOnly || m.Principal.Role != RoleOverseer || !m.Principal.ReadOnlyLocked {
			t.Fatalf("%s expected locked read-only overseer, got %+v", tc.name, m.Principal)
		}
		if tc.remote && !m.SourceFree {
			t.Fatalf("%s expected source_free=true in remote view", tc.name)
		}
		for _, d := range m.Domains {
			if !d.ReadOnly || len(d.Actions) != 0 {
				t.Fatalf("%s domain %s exposed actions or non-readonly: actions=%d ro=%v", tc.name, d.DomainID, len(d.Actions), d.ReadOnly)
			}
		}
	}

	raw, _ := json.Marshal(adminManifest)
	if strings.Contains(string(raw), "\u2014") {
		t.Fatalf("manifest JSON must not contain U+2014 em-dashes")
	}
}

func TestControlPlane_MutationsRoleAAL2SecretRefusalAndHashChain(t *testing.T) {
	ctx := context.Background()
	repoDir := t.TempDir()
	plane := delivery.NewPlane(delivery.PlaneOptions{})
	store := NewStore(StoreOptions{
		Now: func() time.Time { return time.Date(2026, 12, 16, 14, 10, 0, 0, time.UTC) },
	})

	mkIn := func(role Role, aal AALLevel, remote bool) BuildInput {
		return BuildInput{
			Caller: CallerContext{
				Principal:          "operator@example.invalid",
				Role:               role,
				AAL:                aal,
				OrgID:              "org-sec",
				RepoID:             "repo-alpha",
				Environment:        "prod",
				AllowedRepos:       []string{"repo-alpha"},
				RemoteViewReadOnly: remote,
			},
			RepoRoot:      repoDir,
			DeliveryPlane: plane,
		}
	}

	if _, pe := store.ExecuteMutation(ctx, DomainDeliveryPolicy, mkIn(RoleOverseer, AAL2, false), MutationRequest{
		Action: "toggle_kill_switch",
	}); pe == nil || pe.HTTPStatus != http.StatusForbidden || pe.Code != ErrCodeControlPlaneReadOnly {
		t.Fatalf("overseer expected 403 CONTROL_PLANE_READ_ONLY, got %+v", pe)
	}

	if _, pe := store.ExecuteMutation(ctx, DomainDeliveryPolicy, mkIn(RoleOrgAdmin, AAL2, true), MutationRequest{
		Action: "toggle_kill_switch",
	}); pe == nil || pe.HTTPStatus != http.StatusForbidden || pe.Code != ErrCodeControlPlaneReadOnly {
		t.Fatalf("remote view expected 403 CONTROL_PLANE_READ_ONLY, got %+v", pe)
	}

	if _, pe := store.ExecuteMutation(ctx, DomainOrgSeats, mkIn(RoleContributor, AAL2, false), MutationRequest{
		Action: "manage_seat_allocation",
		Parameters: map[string]any{
			"principal":   "bob@example.invalid",
			"target_role": "org_admin",
		},
	}); pe == nil || pe.HTTPStatus != http.StatusForbidden || pe.Code != ErrCodeOrgAdminRequired || pe.Receipt == nil {
		t.Fatalf("contributor admin mutation expected 403 ORG_ADMIN_REQUIRED + receipt, got %+v", pe)
	}

	contribRes, pe := store.ExecuteMutation(ctx, DomainInboundIAM, mkIn(RoleContributor, AAL1, false), MutationRequest{
		Action: "request_jit_elevation",
		Parameters: map[string]any{
			"target_environment": "staging",
			"requested_role":     "operator_execute",
			"ttl_minutes":        20,
		},
	})
	if pe != nil {
		t.Fatalf("contributor JIT request unexpected error: %+v", pe)
	}
	if contribRes.GrantsReadiness || contribRes.BypassesDecapodValidate || !contribRes.ZeroRepoWrites || contribRes.MutatesDecapodDir {
		t.Fatalf("contributor mutation violated safety invariants: %+v", contribRes)
	}

	if _, pe := store.ExecuteMutation(ctx, DomainDeliveryPolicy, mkIn(RoleOrgAdmin, AAL1, false), MutationRequest{
		Action: "toggle_kill_switch",
		Parameters: map[string]any{
			"kill_switch_active": true,
		},
	}); pe == nil || pe.HTTPStatus != http.StatusForbidden || pe.Code != ErrCodeAAL2StepUpRequired || !pe.StepUpRequired {
		t.Fatalf("org_admin aal1 expected 403 AAL2_STEP_UP_REQUIRED, got %+v", pe)
	}

	secretCases := []struct {
		name   string
		params map[string]any
		secret string
	}{
		{
			name:   "aws_access_key",
			secret: strings.Join([]string{"AKIA", "IOSFODNN7", "EXAMPLE"}, ""),
			params: map[string]any{"role_ref": strings.Join([]string{"AKIA", "IOSFODNN7", "EXAMPLE"}, "")},
		},
		{
			name:   "pem_private_key",
			secret: "-----BEGIN " + "PRIVATE KEY-----\nabc123",
			params: map[string]any{"issuer_uri": "-----BEGIN " + "PRIVATE KEY-----\nabc123"},
		},
		{
			name:   "postgres_dsn",
			secret: "postgres://admin:" + "supersecretpass@db.internal:5432/app",
			params: map[string]any{"target_ref": "postgres://admin:" + "supersecretpass@db.internal:5432/app"},
		},
		{
			name:   "forbidden_field_name",
			secret: "my-raw-webhook-val",
			params: map[string]any{"client_secret": "my-raw-webhook-val"},
		},
	}
	for _, sc := range secretCases {
		_, pe := store.ExecuteMutation(ctx, DomainSDLCConnectors, mkIn(RoleOrgAdmin, AAL2, false), MutationRequest{
			Action:     "manage_webhook_slot",
			Parameters: sc.params,
		})
		if pe == nil || pe.HTTPStatus != http.StatusBadRequest || pe.Code != ErrCodePlaintextSecretForbidden {
			t.Fatalf("%s expected 400 PLAINTEXT_SECRET_FORBIDDEN, got %+v", sc.name, pe)
		}
		if strings.Contains(pe.Message, sc.secret) {
			t.Fatalf("%s echoed secret value in error message!", sc.name)
		}
	}

	resPol, pe := store.ExecuteMutation(ctx, DomainDeliveryPolicy, mkIn(RoleOrgAdmin, AAL2, false), MutationRequest{
		Action: "update_delivery_policy",
		Parameters: map[string]any{
			"mode":             "operator_governed_execute",
			"environment":      "prod",
			"allowed_adapters": []any{"github_actions"},
		},
	})
	if pe != nil {
		t.Fatalf("org_admin aal2 update_delivery_policy failed: %+v", pe)
	}
	if plane.GetPolicy("repo-alpha", "prod").EffectiveMode != delivery.ModeOperatorGovernedExecute {
		t.Fatalf("expected delivery plane updated in memory")
	}

	resKS, pe := store.ExecuteMutation(ctx, DomainDeliveryPolicy, mkIn(RoleOrgAdmin, AAL2, false), MutationRequest{
		Action: "toggle_kill_switch",
		Reason: "emergency freeze",
		Parameters: map[string]any{
			"kill_switch_active": true,
			"environment":        "prod",
		},
	})
	if pe != nil {
		t.Fatalf("org_admin aal2 toggle_kill_switch failed: %+v", pe)
	}
	if plane.GetPolicy("repo-alpha", "prod").EffectiveMode != delivery.ModeObserveOnly {
		t.Fatalf("kill-switch must fail-closed back to observe_only")
	}
	if resKS.Receipt.PrevReceiptSHA256 != resPol.Receipt.ReceiptSHA256 {
		t.Fatalf("receipt hash chain broken between consecutive mutations")
	}

	if !store.VerifyReceiptChain() {
		t.Fatalf("VerifyReceiptChain failed")
	}
	entries, err := os.ReadDir(repoDir)
	if err != nil || len(entries) != 0 {
		t.Fatalf("expected zero disk writes in repoDir, got entries=%v err=%v", entries, err)
	}
}

func TestControlPlane_AgentEffectiveConfigAndHostedDelegation(t *testing.T) {
	ctx := context.Background()
	delegatedCalls := 0
	store := NewStore(StoreOptions{
		HostedDelegator: func(_ context.Context, domain DomainID, caller CallerContext, req MutationRequest) (string, error) {
			delegatedCalls++
			return "delegated " + string(domain) + "/" + req.Action + " for " + caller.OrgID, nil
		},
	})
	plane := delivery.NewPlane(delivery.PlaneOptions{})

	in := BuildInput{
		Caller: CallerContext{
			Principal:       "agent-runner-1",
			PrincipalKind:   "NonHumanAgent",
			Role:            RoleOrgAdmin,
			AAL:             AAL2,
			OrgID:           "org-hosted",
			RepoID:          "darkmatter",
			Environment:     "prod",
			AllowedRepos:    []string{"darkmatter"},
			HostedConnected: true,
		},
		DeliveryPlane: plane,
	}

	cfg := store.BuildAgentEffectiveConfig(ctx, in)
	if cfg.SchemaVersion != AgentEffectiveConfigSchemaVersion || !cfg.ReadOnly || !cfg.ZeroStaticKeys || !cfg.ZeroPlaintextSecrets || cfg.GrantsReadiness || cfg.BypassesDecapodValidate {
		t.Fatalf("unexpected agent effective config invariants: %+v", cfg)
	}
	if cfg.BackendMode != "remote" || cfg.Principal.CLIRole != "admin" {
		t.Fatalf("unexpected hosted agent config: backend=%s cli_role=%s", cfg.BackendMode, cfg.Principal.CLIRole)
	}
	if cfg.CLISnippets["config_effective"] != "decapod config effective --format json" || cfg.CLISnippets["auth_whoami"] != "decapod auth whoami --format json" {
		t.Fatalf("unexpected CLI snippets: %+v", cfg.CLISnippets)
	}

	res, pe := store.ExecuteMutation(ctx, DomainInboundIAM, in, MutationRequest{
		Action: "configure_inbound_idp",
		Parameters: map[string]any{
			"provider":     "okta",
			"protocol":     "OIDC",
			"issuer_uri":   "https://idp.example.invalid",
			"scim_enabled": true,
		},
	})
	if pe != nil {
		t.Fatalf("hosted delegation failed: %+v", pe)
	}
	if delegatedCalls != 1 || res.DelegationMode != "hosted_propodus_aal2" || res.HostedOnlyUnavailable || res.HostedSyncStatus != "delegated" {
		t.Fatalf("unexpected hosted delegation result: calls=%d res=%+v", delegatedCalls, res)
	}
	if !store.VerifyReceiptChain() {
		t.Fatalf("receipt chain invalid after hosted delegation")
	}
}
