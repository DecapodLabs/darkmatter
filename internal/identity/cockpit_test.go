package identity

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/DecapodLabs/darkmatter/internal/delivery"
	"github.com/DecapodLabs/darkmatter/internal/sdlc"
)

func TestBuildCockpit_FixtureBidirectionalDirectoryNHIJITAndTenantIsolation(t *testing.T) {
	now := time.Date(2026, 12, 15, 22, 45, 0, 0, time.UTC)

	resp := BuildCockpit(context.Background(), CockpitInput{
		RepoID:               "repo-alpha",
		Environment:          "prod",
		DeliveryPlane:        delivery.NewPlane(delivery.PlaneOptions{}),
		ViewerOrgID:          "org-acme",
		AllowedRepos:         []string{"repo-alpha"},
		RemoteViewReadOnly:   false,
		RevokedSessionsCount: 2,
		Fixture:              true,
		Now:                  func() time.Time { return now },
	})

	if resp.SchemaVersion != CockpitSchemaVersion || !resp.ReadOnly || resp.GrantsReadiness || !resp.ZeroPlaintextCredentials {
		t.Fatalf("unexpected cockpit header: %+v", resp)
	}
	if !resp.Federation.ZeroStaticCredentials || len(resp.Federation.InboundIdPs) < 2 || len(resp.Federation.OutboundLeases) < 2 {
		t.Fatalf("expected bidirectional federation inbound+outbound metadata, got %+v", resp.Federation)
	}
	for _, lease := range resp.Federation.OutboundLeases {
		if !lease.TokenValuesOmitted {
			t.Fatalf("outbound lease %s must set token_values_omitted=true", lease.LeaseID)
		}
		if lease.OrgID != "org-acme" {
			t.Fatalf("cross-tenant lease leaked: %+v", lease)
		}
	}

	models := map[string]bool{}
	for _, p := range resp.Directory.EffectivePermissions {
		models[p.Model] = true
		if p.TargetRepoID != "repo-alpha" {
			t.Fatalf("unauthorized repo permission leaked: %+v", p)
		}
	}
	for _, want := range []string{"RBAC", "ABAC", "ReBAC"} {
		if !models[want] {
			t.Fatalf("expected %s binding in directory blast radius, got %+v", want, models)
		}
	}
	if resp.Directory.OverPrivilegedCount < 1 || resp.Directory.RevokedPrincipalCount < 1 {
		t.Fatalf("expected revoked & over-privileged signals detected, got %+v", resp.Directory)
	}

	if len(resp.NHIAgents) < 1 || !resp.NHIAgents[0].ZeroStaticKeys {
		t.Fatalf("expected NHI agent binding with zero_static_keys=true, got %+v", resp.NHIAgents)
	}

	if len(resp.JITLedger.Records) < 1 || resp.JITLedger.KillSwitch.RevokedRemoteSessionsCount != 2 {
		t.Fatalf("unexpected JIT ledger: %+v", resp.JITLedger)
	}
	for _, r := range resp.JITLedger.Records {
		if r.CanApproveInDarkmatter {
			t.Fatalf("JIT record %s MUST never allow in-Darkmatter approval", r.RequestID)
		}
	}

	respOtherOrg := BuildCockpit(context.Background(), CockpitInput{
		RepoID:             "repo-alpha",
		ViewerOrgID:        "org-other",
		AllowedRepos:       []string{"repo-alpha"},
		RemoteViewReadOnly: true,
		Fixture:            true,
		Now:                func() time.Time { return now },
	})
	if !respOtherOrg.RemoteViewReadOnly || !respOtherOrg.PerViewerScoped || !respOtherOrg.JITLedger.RemoteViewReadOnly {
		t.Fatalf("expected remote_view_read_only=true and per_viewer_scoped=true")
	}
	bodyBytes, _ := json.Marshal(respOtherOrg)
	bodyStr := string(bodyBytes)
	for _, forbidden := range []string{"alice@acme.io", "bob-contractor@acme.io", "org-acme", "org-foreign-isolated"} {
		if strings.Contains(bodyStr, forbidden) {
			t.Fatalf("TENANT ISOLATION VIOLATION: org-other viewer received %q in %s", forbidden, bodyStr)
		}
	}
}

func TestLoadIdentityManifest_FailClosedSecretsAndSymlinkRejection(t *testing.T) {

	tmp := t.TempDir()
	decapodDir := filepath.Join(tmp, ".decapod")
	if err := os.MkdirAll(decapodDir, 0o755); err != nil {
		t.Fatalf("mkdir .decapod: %v", err)
	}
	manifestJSON := `{
		"schema_version": "decapod.identity.topology.v1",
		"org_id": "org-alpha",
		"inbound_idps": [{"source_id":"idp:okta","provider":"okta","display_name":"Okta","protocols":["OIDC","SCIM 2.0"],"org_id":"org-alpha","sync_state":"synced","scim_enabled":true,"instant_revocation_supported":true}],
		"principals": [
			{"principal_id":"dana@alpha.invalid","display_name":"Dana","kind":"human","org_id":"org-alpha","ou_path":"/org-alpha/eng","teams":["core"],"idp_source":"okta","scim_status":"active","scoped_repos":["repo-1"]},
			{"principal_id":"eve@beta.invalid","display_name":"Eve","kind":"human","org_id":"org-beta","ou_path":"/org-beta/eng","teams":["core"],"idp_source":"okta","scim_status":"active","scoped_repos":["repo-2"]}
		],
		"effective_permissions": [
			{"binding_id":"p1","principal_id":"dana@alpha.invalid","principal_kind":"human","model":"ReBAC","role_or_relation":"maintainer","target_repo_id":"repo-1","target_environment":"prod","target_resource":"repo","capabilities":["observe"],"delivery_mode":"observe_only"},
			{"binding_id":"p2","principal_id":"eve@beta.invalid","principal_kind":"human","model":"RBAC","role_or_relation":"admin","target_repo_id":"repo-2","target_environment":"prod","target_resource":"repo","capabilities":["observe"],"delivery_mode":"observe_only"}
		]
	}`
	manifestPath := filepath.Join(decapodDir, "identity.topology.json")
	if err := os.WriteFile(manifestPath, []byte(manifestJSON), 0o644); err != nil {
		t.Fatalf("write manifest: %v", err)
	}

	resp := BuildCockpit(context.Background(), CockpitInput{
		RepoID:             "repo-1",
		RepoRoot:           tmp,
		Anchor:             sdlc.Anchor{RepoID: "repo-1", CommitSHA: strings.Repeat("b", 40), HashAlg: "sha1", Branch: "main"},
		ViewerOrgID:        "org-alpha",
		AllowedRepos:       []string{"repo-1"},
		RemoteViewReadOnly: true,
	})
	if len(resp.Directory.Principals) != 1 || resp.Directory.Principals[0].PrincipalID != "dana@alpha.invalid" {
		t.Fatalf("expected only dana@alpha.invalid in scoped cockpit, got %+v", resp.Directory.Principals)
	}
	if len(resp.Directory.EffectivePermissions) != 1 || resp.Directory.EffectivePermissions[0].TargetRepoID != "repo-1" {
		t.Fatalf("expected only repo-1 permissions in scoped cockpit, got %+v", resp.Directory.EffectivePermissions)
	}

	badJSON := `{"schema_version":"decapod.identity.topology.v1","org_id":"org-alpha","raw_` + `token":"must_reject"}`
	if err := os.WriteFile(manifestPath, []byte(badJSON), 0o644); err != nil {
		t.Fatalf("write bad manifest: %v", err)
	}
	if _, err := LoadIdentityManifest(manifestPath); err == nil {
		t.Fatalf("expected LoadIdentityManifest to fail closed on forbidden secret key")
	}

	secretTarget := filepath.Join(tmp, "external_target.json")
	_ = os.WriteFile(secretTarget, []byte(`{"schema_version":"decapod.identity.topology.v1"}`), 0o644)
	_ = os.Remove(manifestPath)
	if err := os.Symlink(secretTarget, manifestPath); err != nil {
		t.Fatalf("symlink: %v", err)
	}
	if _, err := LoadIdentityManifest(manifestPath); err == nil {
		t.Fatalf("expected LoadIdentityManifest to reject symlinks fail-closed")
	}
}
