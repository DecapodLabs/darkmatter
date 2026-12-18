package constellation

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/DecapodLabs/darkmatter/internal/sdlc"
)

func TestParseAndLoadGroupManifest_ValidationAndFailClosed(t *testing.T) {
	validJSON := `{
		"schema_version": "decapod.federation.group.v1",
		"company": "Acme Engineering",
		"org_id": "acme-org",
		"groups": [
			{
				"id": "payments-train",
				"name": "Payments Release Train",
				"kind": "release_train",
				"org_id": "acme-org",
				"release_train": "2026.12",
				"rollout_stages": ["canary", "prod"],
				"members": [
					{"repo_id": "ledger-core", "role": "kernel", "target_tag": "v2.1.0", "release_stage": "prod"},
					{"repo_id": "checkout-api", "role": "control_plane", "target_tag": "v1.9.0", "release_stage": "canary"}
				],
				"contract_edges": [
					{
						"from_repo_id": "checkout-api",
						"to_repo_id": "ledger-core",
						"kind": "contract",
						"contract_name": "ledger.settlement.v2",
						"locked_version": "v1.4.0",
						"expected_version": "v2.1.0",
						"boundary_component": "internal/settlement",
						"provenance_file": "go.mod",
						"provenance_line": 14
					}
				]
			}
		]
	}`

	dir := t.TempDir()
	p := filepath.Join(dir, "group.json")
	if err := os.WriteFile(p, []byte(validJSON), 0o600); err != nil {
		t.Fatalf("write manifest: %v", err)
	}
	m, err := LoadGroupManifestFile(p)
	if err != nil {
		t.Fatalf("LoadGroupManifestFile valid failed: %v", err)
	}
	if m.SchemaVersion != FederationGroupSchemaVersion || len(m.Groups) != 1 {
		t.Fatalf("unexpected manifest: %+v", m)
	}

	secretKey := "api" + "_key"
	secretJSON := `{"schema_version":"decapod.federation.group.v1","` + secretKey + `":"never-allowed","groups":[]}`
	if _, err := ParseGroupManifest([]byte(secretJSON)); !errors.Is(err, ErrSecretInGroupManifest) {
		t.Fatalf("expected ErrSecretInGroupManifest, got %v", err)
	}

	badSchema := `{"schema_version":"unknown.v9","groups":[]}`
	if _, err := ParseGroupManifest([]byte(badSchema)); !errors.Is(err, ErrInvalidGroupManifest) {
		t.Fatalf("expected ErrInvalidGroupManifest for bad schema, got %v", err)
	}

	badProv := `{"schema_version":"decapod.federation.group.v1","groups":[{"id":"g1","name":"G1","members":[{"repo_id":"a"}],"contract_edges":[{"from_repo_id":"a","to_repo_id":"b","kind":"contract","contract_name":"c","provenance_file":"../secret.txt"}]}]}`
	if _, err := ParseGroupManifest([]byte(badProv)); !errors.Is(err, ErrInvalidGroupManifest) {
		t.Fatalf("expected ErrInvalidGroupManifest for traversal provenance, got %v", err)
	}

	filtered := FilterGroupManifestByAllowedRepos(m, map[string]struct{}{"ledger-core": {}})
	if len(filtered.Groups) != 1 || len(filtered.Groups[0].Members) != 1 || filtered.Groups[0].Members[0].RepoID != "ledger-core" {
		t.Fatalf("expected only ledger-core in filtered group, got %+v", filtered.Groups)
	}
	if len(filtered.Groups[0].ContractEdges) != 0 {
		t.Fatalf("expected edge referencing unauthorized checkout-api to be stripped, got %+v", filtered.Groups[0].ContractEdges)
	}
}

func TestBuildFleetConstellation_TruthfulnessCeilingsNullNeverZeroAndBlastRadius(t *testing.T) {
	intPtr := func(v int) *int { return &v }
	sha256Commit := "1234567890abcdef1234567890abcdef1234567890abcdef1234567890abcdef"
	sha1CommitA := "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"
	sha1CommitB := "bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb"

	manifest := GroupManifest{
		SchemaVersion: FederationGroupSchemaVersion,
		Company:       "Acme Stack",
		OrgID:         "acme",
		Groups: []GroupDefinition{
			{
				ID:            "payments",
				Name:          "Payments Stack",
				Kind:          "release_train",
				OrgID:         "acme",
				ReleaseTrain:  "2026.12",
				RolloutStages: []string{"canary", "prod"},
				Members: []GroupRepoMember{
					{RepoID: "repo-kernel", Name: "repo-kernel", Role: "kernel", TargetTag: "v2.0.0", ReleaseStage: "prod"},
					{RepoID: "repo-gateway", Name: "repo-gateway", Role: "control_plane", TargetTag: "v1.4.0", ReleaseStage: "canary"},
					{RepoID: "repo-edge", Name: "repo-edge", Role: "surface", TargetTag: "v1.0.0", ReleaseStage: "canary"},
				},
				ContractEdges: []GroupContractEdge{
					{
						FromRepoID:        "repo-gateway",
						ToRepoID:          "repo-kernel",
						Kind:              "contract",
						ContractName:      "kernel.api",
						LockedVersion:     "v1.9.0",
						ExpectedVersion:   "v2.0.0",
						BoundaryComponent: "internal/gw",
						ProvenanceFile:    "go.mod",
						ProvenanceLine:    8,
					},
					{
						FromRepoID:        "repo-edge",
						ToRepoID:          "repo-gateway",
						Kind:              "runtime",
						ContractName:      "gateway.rpc",
						LockedVersion:     "v1.4.0",
						ExpectedVersion:   "v1.4.0",
						BoundaryComponent: "internal/edge",
					},
				},
			},
		},
	}

	fleet := BuildFleetConstellation(context.Background(), BuildOptions{
		Manifest:      &manifest,
		ParitySurface: "local_zero_egress",
		Now:           func() time.Time { return time.Date(2026, 12, 15, 22, 0, 0, 0, time.UTC) },
		Repos: []RepoObservationInput{
			{
				RepoID:             "repo-kernel",
				Name:               "repo-kernel",
				OrgID:              "acme",
				Anchor:             sdlc.Anchor{RepoID: "repo-kernel", CommitSHA: sha256Commit, Branch: "main", Tag: "v2.0.0"},
				ApplicableVerified: intPtr(10),
				ApplicableTotal:    intPtr(10),
				ValidationTier:     "verified_current",
				ActiveAgents:       2,
				ActiveLeases:       2,
				OpenTasks:          1,
				Freshness:          "live",
				SDLCObs: &sdlc.AggregatedObservation{
					IaCLocations: []sdlc.IaCLocation{{ID: "i1", Kind: "terraform", Path: "infra/main.tf", ComponentID: "infra"}},
				},
			},
			{
				RepoID:             "repo-gateway",
				Name:               "repo-gateway",
				OrgID:              "acme",
				Anchor:             sdlc.Anchor{RepoID: "repo-gateway", CommitSHA: sha1CommitA, Branch: "release/1.4", Tag: "v1.4.0"},
				ApplicableVerified: intPtr(4),
				ApplicableTotal:    intPtr(5),
				ValidationTier:     "stale_behind_head",
				ActiveAgents:       1,
				ActiveLeases:       1,
				OpenTasks:          3,
				Freshness:          "stale",
			},
			{
				RepoID:             "repo-edge",
				Name:               "repo-edge",
				OrgID:              "acme",
				Anchor:             sdlc.Anchor{RepoID: "repo-edge", CommitSHA: sha1CommitB, Branch: "main", Tag: "v1.0.0"},
				ApplicableVerified: nil,
				ApplicableTotal:    nil,
				ValidationTier:     "unobserved",
				ActiveAgents:       0,
				OpenTasks:          2,
				Freshness:          "unobserved",
			},
		},
	})

	if fleet.SchemaVersion != FleetConstellationSchemaVersion {
		t.Fatalf("unexpected schema: %s", fleet.SchemaVersion)
	}
	if !fleet.ReadOnly || fleet.GrantsReadiness || fleet.AtomicGlobalSnapshot {
		t.Fatalf("invariant violation: read_only=%v grants_readiness=%v atomic_global_snapshot=%v", fleet.ReadOnly, fleet.GrantsReadiness, fleet.AtomicGlobalSnapshot)
	}

	byID := map[string]FleetRepoNode{}
	for _, r := range fleet.Repos {
		byID[r.RepoID] = r
	}
	if byID["repo-kernel"].Anchor.HashAlg != "sha256" {
		t.Fatalf("expected sha256 for 64-hex commit, got %q", byID["repo-kernel"].Anchor.HashAlg)
	}
	if byID["repo-gateway"].Anchor.HashAlg != "sha1" {
		t.Fatalf("expected sha1 for 40-hex commit, got %q", byID["repo-gateway"].Anchor.HashAlg)
	}

	if fleet.Summary.IncompatibleRibbons != 1 || fleet.Summary.AlignedRibbons != 1 {
		t.Fatalf("expected 1 incompatible + 1 aligned ribbon, got %+v", fleet.Summary)
	}
	if fleet.ReleaseTrainMatrix.OverallCeilingState != ConvergenceIncompatible {
		t.Fatalf("expected Release-Train overall ceiling to preserve incompatible, got %s", fleet.ReleaseTrainMatrix.OverallCeilingState)
	}

	valOverlay := fleet.FleetOverlays[0]
	if !valOverlay.NullNeverZero || valOverlay.UnobservedCount != 1 {
		t.Fatalf("expected null_never_zero with 1 unobserved repo, got %+v", valOverlay)
	}
	for _, v := range valOverlay.Values {
		if v.RepoID == "repo-edge" && (v.Value != nil || v.Status != "unobserved") {
			t.Fatalf("unobserved repo-edge must preserve nil value (null_never_zero), got %+v", v)
		}
	}

	br, found := ComputeFleetBlastRadius(fleet, "repo-kernel", "", "")
	if !found {
		t.Fatalf("expected repo-kernel blast radius to resolve")
	}
	if br.SchemaVersion != FleetBlastRadiusSchemaVersion || br.AtomicGlobalSnapshot || br.GrantsReadiness {
		t.Fatalf("unexpected blast radius header: %+v", br)
	}
	if br.TotalAffectedRepos != 2 {
		t.Fatalf("expected 2 downstream repos (repo-gateway hop 1, repo-edge hop 2), got %+v", br.AffectedRepos)
	}
	if br.WorstConvergence != ConvergenceIncompatible {
		t.Fatalf("expected worst convergence incompatible, got %s", br.WorstConvergence)
	}
}
