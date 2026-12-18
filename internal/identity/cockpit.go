package identity

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/DecapodLabs/darkmatter/internal/delivery"
	"github.com/DecapodLabs/darkmatter/internal/sdlc"
	"github.com/DecapodLabs/darkmatter/internal/sdlc/connectors"
	"github.com/DecapodLabs/darkmatter/internal/snapshot"
)

const (

	CockpitSchemaVersion = "darkmatter.identity_cockpit.v1"

	ManifestSchemaVersion = "decapod.identity.topology.v1"

	AuthorityBoundary = "Darkmatter Enterprise Identity Cockpit is strictly read-only (grants_readiness=false, zero_plaintext_credentials=true); raw tokens, SVID keys, and credentials are never returned, cross-tenant or unauthorized-repo principals are strictly excluded, and JIT approvals/revocations route exclusively through Decapod custody."

	maxIdentityManifestBytes = 1024 * 1024
)

type CockpitInput struct {
	RepoID               string
	RepoRoot             string
	Environment          string
	PrincipalFilter      string
	OUFilter             string
	Anchor               sdlc.Anchor
	Snapshot             *snapshot.Snapshot
	SDLCObs              *sdlc.AggregatedObservation
	DeliveryPlane        *delivery.Plane
	ViewerOrgID          string
	ViewerPrincipal      string
	AllowedRepos         []string
	RemoteViewReadOnly   bool
	RevokedSessionsCount int
	Fixture              bool
	Now                  func() time.Time
}

type InboundIdPSource struct {
	SourceID                   string `json:"source_id"`
	Provider                   string `json:"provider"`
	DisplayName                string `json:"display_name"`
	Protocols                  []string `json:"protocols"`
	OrgID                      string `json:"org_id"`
	SyncState                  string `json:"sync_state"`
	SCIMEnabled                bool   `json:"scim_enabled"`
	LastSyncAt                 string `json:"last_sync_at,omitempty"`
	InstantRevocationSupported bool   `json:"instant_revocation_supported"`
	RevokedPrincipalsCount     int    `json:"revoked_principals_count"`
}

type OutboundIdentityLease struct {
	LeaseID            string   `json:"lease_id"`
	PrincipalID        string   `json:"principal_id"`
	PrincipalKind      string   `json:"principal_kind"`
	OrgID              string   `json:"org_id"`
	Protocol           string   `json:"protocol"`
	Issuer             string   `json:"issuer"`
	SubjectURI         string   `json:"subject_uri"`
	Audience           string   `json:"audience,omitempty"`
	ScopedRepos        []string `json:"scoped_repos"`
	Environment        string   `json:"environment"`
	TTLSeconds         int64    `json:"ttl_seconds"`
	ExpiresAt          string   `json:"expires_at,omitempty"`
	Status             string   `json:"status"`
	TokenValuesOmitted bool     `json:"token_values_omitted"`
}

type FederationPosture struct {
	Status                string                  `json:"status"`
	InboundIdPs           []InboundIdPSource      `json:"inbound_idps"`
	OutboundLeases        []OutboundIdentityLease `json:"outbound_leases"`
	ActiveOutboundCount   int                     `json:"active_outbound_count"`
	RevokedOutboundCount  int                     `json:"revoked_outbound_count"`
	ZeroStaticCredentials bool                    `json:"zero_static_credentials"`
}

type DirectoryNode struct {
	NodeID       string                `json:"node_id"`
	ParentID     string                `json:"parent_id,omitempty"`
	Kind         string                `json:"kind"`
	Name         string                `json:"name"`
	OrgID        string                `json:"org_id"`
	RepoID       string                `json:"repo_id,omitempty"`
	Environment  string                `json:"environment,omitempty"`
	DeliveryMode delivery.DeliveryMode `json:"delivery_mode,omitempty"`
	MemberCount  int                   `json:"member_count"`
}

type PrincipalRecord struct {
	PrincipalID      string   `json:"principal_id"`
	DisplayName      string   `json:"display_name"`
	Kind             string   `json:"kind"`
	RuntimeFamily    string   `json:"runtime_family,omitempty"`
	OrgID            string   `json:"org_id"`
	OUPath           string   `json:"ou_path"`
	Teams            []string `json:"teams"`
	IdPSource        string   `json:"idp_source"`
	SCIMStatus       string   `json:"scim_status"`
	DelegatedBy      string   `json:"delegated_by,omitempty"`
	ActiveLeaseCount int      `json:"active_lease_count"`
	OverPrivileged   bool     `json:"over_privileged"`
	ScopedRepos      []string `json:"scoped_repos"`
}

type EffectivePermissionBinding struct {
	BindingID         string                `json:"binding_id"`
	PrincipalID       string                `json:"principal_id"`
	PrincipalKind     string                `json:"principal_kind"`
	Model             string                `json:"model"`
	RoleOrRelation    string                `json:"role_or_relation"`
	ConditionSummary  string                `json:"condition_summary,omitempty"`
	TargetRepoID      string                `json:"target_repo_id"`
	TargetEnvironment string                `json:"target_environment"`
	TargetResource    string                `json:"target_resource"`
	Capabilities      []string              `json:"capabilities"`
	DeliveryMode      delivery.DeliveryMode `json:"delivery_mode"`
	OverPrivileged    bool                  `json:"over_privileged"`
	BlastRadiusReason string                `json:"blast_radius_reason,omitempty"`
	Anchor            sdlc.Anchor           `json:"anchor"`
}

type DirectoryBlastRadius struct {
	Status                string                       `json:"status"`
	Nodes                 []DirectoryNode              `json:"nodes"`
	Principals            []PrincipalRecord            `json:"principals"`
	EffectivePermissions  []EffectivePermissionBinding `json:"effective_permissions"`
	HumanCount            int                          `json:"human_count"`
	NonHumanAgentCount    int                          `json:"non_human_agent_count"`
	CIWorkloadCount       int                          `json:"ci_workload_count"`
	OverPrivilegedCount   int                          `json:"over_privileged_count"`
	RevokedPrincipalCount int                          `json:"revoked_principal_count"`
}

type NHIAgentBinding struct {
	AgentID            string                `json:"agent_id"`
	RuntimeFamily      string                `json:"runtime_family"`
	DelegatingIdentity string                `json:"delegating_identity"`
	SubjectURI         string                `json:"subject_uri"`
	ScopedRepos        []string              `json:"scoped_repos"`
	WorktreeBranch     string                `json:"worktree_branch,omitempty"`
	LeaseExpiresAt     string                `json:"lease_expires_at,omitempty"`
	MaxDeliveryMode    delivery.DeliveryMode `json:"max_delivery_mode"`
	RevocationState    string                `json:"revocation_state"`
	ZeroStaticKeys     bool                  `json:"zero_static_keys"`
}

type JITElevationRecord struct {
	RequestID              string      `json:"request_id"`
	RequesterPrincipal     string      `json:"requester_principal"`
	PrincipalKind          string      `json:"principal_kind"`
	OrgID                  string      `json:"org_id"`
	TargetRepoID           string      `json:"target_repo_id"`
	TargetEnvironment      string      `json:"target_environment"`
	RequestedRole          string      `json:"requested_role"`
	Justification          string      `json:"justification"`
	TTLSeconds             int64       `json:"ttl_seconds"`
	RemainingSeconds       *int64      `json:"remaining_seconds"`
	AALPosture             string      `json:"aal_posture"`
	PeerApprover           string      `json:"peer_approver,omitempty"`
	Status                 string      `json:"status"`
	ExpiresAt              string      `json:"expires_at,omitempty"`
	ApprovalRouting        string      `json:"approval_routing"`
	CanApproveInDarkmatter bool        `json:"can_approve_in_darkmatter"`
	Anchor                 sdlc.Anchor `json:"anchor"`
}

type KillSwitchPosture struct {
	DeliveryKillSwitchActive   bool   `json:"delivery_kill_switch_active"`
	SCIMInstantRevokeReady     bool   `json:"scim_instant_revoke_ready"`
	FederationRevocationReady  bool   `json:"federation_revocation_ready"`
	RevokedRemoteSessionsCount int    `json:"revoked_remote_sessions_count"`
	ReadOnlyPreview            bool   `json:"read_only_preview"`
	CustodyRoute               string `json:"custody_route"`
}

type JITElevationLedger struct {
	Status             string               `json:"status"`
	PendingCount       int                  `json:"pending_count"`
	ActiveCount        int                  `json:"active_count"`
	ExpiredCount       int                  `json:"expired_count"`
	RevokedCount       int                  `json:"revoked_count"`
	RemoteViewReadOnly bool                 `json:"remote_view_read_only"`
	Records            []JITElevationRecord `json:"records"`
	KillSwitch         KillSwitchPosture    `json:"kill_switch"`
}

type IdentityManifest struct {
	SchemaVersion        string                       `json:"schema_version"`
	OrgID                string                       `json:"org_id"`
	InboundIdPs          []InboundIdPSource           `json:"inbound_idps,omitempty"`
	OutboundLeases       []OutboundIdentityLease      `json:"outbound_leases,omitempty"`
	DirectoryNodes       []DirectoryNode              `json:"directory_nodes,omitempty"`
	Principals           []PrincipalRecord            `json:"principals,omitempty"`
	EffectivePermissions []EffectivePermissionBinding `json:"effective_permissions,omitempty"`
	JITRecords           []JITElevationRecord         `json:"jit_records,omitempty"`
}

type CockpitResponse struct {
	SchemaVersion            string               `json:"schema_version"`
	GeneratedAt              string               `json:"generated_at"`
	ReadOnly                 bool                 `json:"read_only"`
	GrantsReadiness          bool                 `json:"grants_readiness"`
	ZeroPlaintextCredentials bool                 `json:"zero_plaintext_credentials"`
	RemoteViewReadOnly       bool                 `json:"remote_view_read_only"`
	PerViewerScoped          bool                 `json:"per_viewer_scoped"`
	ScopeDisclosure          string               `json:"scope_disclosure,omitempty"`
	AuthorityBoundary        string               `json:"authority_boundary"`
	OrgID                    string               `json:"org_id"`
	Repository               string               `json:"repository"`
	Anchor                   sdlc.Anchor          `json:"anchor"`
	Federation               FederationPosture    `json:"federation"`
	Directory                DirectoryBlastRadius `json:"directory"`
	NHIAgents                []NHIAgentBinding    `json:"nhi_agents"`
	JITLedger                JITElevationLedger   `json:"jit_ledger"`
	ComputeMs                float64              `json:"compute_ms"`
}

var (

	ErrInvalidManifest = errors.New("invalid identity topology manifest")
)

func LoadIdentityManifest(path string) (IdentityManifest, error) {
	cleaned := strings.TrimSpace(path)
	if cleaned == "" {
		return IdentityManifest{}, fmt.Errorf("%w: empty path", ErrInvalidManifest)
	}
	info, err := os.Lstat(cleaned)
	if err != nil {
		return IdentityManifest{}, err
	}
	if !info.Mode().IsRegular() {
		return IdentityManifest{}, fmt.Errorf("%w: manifest must be a regular file (no symlinks)", ErrInvalidManifest)
	}
	if info.Size() <= 0 || info.Size() > maxIdentityManifestBytes {
		return IdentityManifest{}, fmt.Errorf("%w: manifest size out of bounds", ErrInvalidManifest)
	}
	f, err := os.Open(cleaned)
	if err != nil {
		return IdentityManifest{}, err
	}
	defer f.Close()
	raw, err := io.ReadAll(io.LimitReader(f, maxIdentityManifestBytes+1))
	if err != nil || len(raw) > maxIdentityManifestBytes {
		return IdentityManifest{}, fmt.Errorf("%w: read failed or exceeded 1 MiB", ErrInvalidManifest)
	}

	var probe any
	if err := json.Unmarshal(raw, &probe); err != nil {
		return IdentityManifest{}, fmt.Errorf("%w: %v", ErrInvalidManifest, err)
	}
	if badKey, found := findSecretKeyInAny(probe); found {
		return IdentityManifest{}, fmt.Errorf("%w: forbidden secret-like key %q", ErrInvalidManifest, badKey)
	}

	var m IdentityManifest
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&m); err != nil {
		return IdentityManifest{}, fmt.Errorf("%w: %v", ErrInvalidManifest, err)
	}
	if m.SchemaVersion != ManifestSchemaVersion {
		return IdentityManifest{}, fmt.Errorf("%w: unsupported schema_version %q", ErrInvalidManifest, m.SchemaVersion)
	}
	return m, nil
}

func findSecretKeyInAny(v any) (string, bool) {
	switch cur := v.(type) {
	case map[string]any:
		for k, val := range cur {
			low := strings.ToLower(strings.TrimSpace(k))
			switch low {
			case "secret", "secret_value", "plaintext", "private_key", "access_token", "refresh_token",
				"id_token", "api_key", "password", "client_secret", "raw_token", "bearer_token", "svid_key":
				return low, true
			}
			if bad, found := findSecretKeyInAny(val); found {
				return bad, true
			}
		}
	case []any:
		for _, it := range cur {
			if bad, found := findSecretKeyInAny(it); found {
				return bad, true
			}
		}
	}
	return "", false
}

func BuildCockpit(ctx context.Context, in CockpitInput) CockpitResponse {
	started := time.Now()
	_ = ctx
	nowFn := in.Now
	if nowFn == nil {
		nowFn = time.Now
	}
	nowUTC := nowFn().UTC()
	nowISO := nowUTC.Format(time.RFC3339)

	anchor := in.Anchor
	if strings.TrimSpace(anchor.RepoID) == "" {
		anchor.RepoID = strings.TrimSpace(in.RepoID)
	}
	anchor.Normalize("")

	env := strings.ToLower(strings.TrimSpace(in.Environment))
	if env == "" {
		env = "prod"
	}

	allowedRepoSet := map[string]bool{}
	for _, r := range in.AllowedRepos {
		if t := strings.TrimSpace(r); t != "" {
			allowedRepoSet[t] = true
		}
	}
	repoScoped := in.RemoteViewReadOnly || len(in.AllowedRepos) > 0
	if anchor.RepoID != "" && !repoScoped {
		allowedRepoSet[anchor.RepoID] = true
	}

	repoAllowed := func(repoID string) bool {
		if !repoScoped {
			return true
		}
		if strings.TrimSpace(repoID) == "" {
			return true
		}
		return allowedRepoSet[strings.TrimSpace(repoID)]
	}
	orgAllowed := func(orgID string) bool {
		if strings.TrimSpace(in.ViewerOrgID) == "" {
			return true
		}
		return strings.TrimSpace(orgID) == "" || strings.EqualFold(strings.TrimSpace(orgID), strings.TrimSpace(in.ViewerOrgID))
	}

	if in.Fixture {
		return buildFixtureCockpit(in, anchor, env, nowUTC, nowISO, started, repoScoped, repoAllowed, orgAllowed)
	}

	orgID := strings.TrimSpace(in.ViewerOrgID)
	if orgID == "" {
		orgID = "workspace"
	}

	var manifest *IdentityManifest
	if strings.TrimSpace(in.RepoRoot) != "" {
		mPath := filepath.Join(in.RepoRoot, ".decapod", "identity.topology.json")
		if loaded, err := LoadIdentityManifest(mPath); err == nil {
			if orgAllowed(loaded.OrgID) {
				manifest = &loaded
				if loaded.OrgID != "" && !in.RemoteViewReadOnly {
					orgID = loaded.OrgID
				}
			}
		}
	}

	effMode := delivery.ModeObserveOnly
	killSwitch := false
	var allowedOps, allowedRoles []string
	if in.DeliveryPlane != nil {
		pol := in.DeliveryPlane.GetPolicy(anchor.RepoID, env)
		effMode = pol.EffectiveMode
		killSwitch = pol.Policy.KillSwitchActive
		allowedOps = pol.Policy.AllowedOperators
		allowedRoles = pol.Policy.AllowedRoles
	}

	inbound := []InboundIdPSource{}
	outbound := []OutboundIdentityLease{}
	nodes := []DirectoryNode{}
	principals := []PrincipalRecord{}
	perms := []EffectivePermissionBinding{}
	jitRecords := []JITElevationRecord{}

	if manifest != nil {
		for _, idp := range manifest.InboundIdPs {
			if orgAllowed(idp.OrgID) {
				inbound = append(inbound, idp)
			}
		}
		for _, lease := range manifest.OutboundLeases {
			if !orgAllowed(lease.OrgID) {
				continue
			}
			scoped := filterRepos(lease.ScopedRepos, repoAllowed)
			if repoScoped && len(lease.ScopedRepos) > 0 && len(scoped) == 0 {
				continue
			}
			lease.ScopedRepos = scoped
			lease.TokenValuesOmitted = true
			outbound = append(outbound, lease)
		}
		for _, n := range manifest.DirectoryNodes {
			if !orgAllowed(n.OrgID) || !repoAllowed(n.RepoID) {
				continue
			}
			nodes = append(nodes, n)
		}
		for _, p := range manifest.Principals {
			if !orgAllowed(p.OrgID) {
				continue
			}
			scoped := filterRepos(p.ScopedRepos, repoAllowed)
			if repoScoped && len(p.ScopedRepos) > 0 && len(scoped) == 0 {
				continue
			}
			p.ScopedRepos = scoped
			principals = append(principals, p)
		}
		for _, b := range manifest.EffectivePermissions {
			if !repoAllowed(b.TargetRepoID) {
				continue
			}
			if b.Anchor.RepoID == "" {
				b.Anchor = anchor
			}
			perms = append(perms, b)
		}
		for _, j := range manifest.JITRecords {
			if !orgAllowed(j.OrgID) || !repoAllowed(j.TargetRepoID) {
				continue
			}
			j.ApprovalRouting = "decapod_custody_only"
			j.CanApproveInDarkmatter = false
			if j.Anchor.RepoID == "" {
				j.Anchor = anchor
			}
			jitRecords = append(jitRecords, j)
		}
	}

	if len(nodes) == 0 && anchor.RepoID != "" {
		nodes = append(nodes,
			DirectoryNode{NodeID: "org:" + orgID, Kind: "org", Name: orgID, OrgID: orgID, MemberCount: 1},
			DirectoryNode{NodeID: "repo:" + anchor.RepoID, ParentID: "org:" + orgID, Kind: "repo", Name: anchor.RepoID, OrgID: orgID, RepoID: anchor.RepoID, MemberCount: 1},
			DirectoryNode{NodeID: "env:" + anchor.RepoID + ":" + env, ParentID: "repo:" + anchor.RepoID, Kind: "environment", Name: env, OrgID: orgID, RepoID: anchor.RepoID, Environment: env, DeliveryMode: effMode, MemberCount: 1},
		)
	}

	seenPrincipal := map[string]bool{}
	for _, p := range principals {
		seenPrincipal[p.PrincipalID] = true
	}

	if in.RemoteViewReadOnly && strings.TrimSpace(in.ViewerPrincipal) != "" && !seenPrincipal[in.ViewerPrincipal] {
		vp := connectors.ScrubString(in.ViewerPrincipal)
		seenPrincipal[vp] = true
		principals = append(principals, PrincipalRecord{
			PrincipalID:      vp,
			DisplayName:      vp,
			Kind:             "human",
			OrgID:            orgID,
			OUPath:           "/" + orgID + "/remote-viewers",
			Teams:            []string{"remote-read-only"},
			IdPSource:        "remote_view_token",
			SCIMStatus:       "active",
			ActiveLeaseCount: 1,
			OverPrivileged:   false,
			ScopedRepos:      sortedUniqueStrings(in.AllowedRepos),
		})
		perms = append(perms, EffectivePermissionBinding{
			BindingID:         "perm:rv:" + vp + ":" + anchor.RepoID,
			PrincipalID:       vp,
			PrincipalKind:     "human",
			Model:             "ReBAC",
			RoleOrRelation:    "remote_read_only_viewer",
			ConditionSummary:  "strictly GET/HEAD; mutations disabled",
			TargetRepoID:      anchor.RepoID,
			TargetEnvironment: env,
			TargetResource:    "repo",
			Capabilities:      []string{"observe"},
			DeliveryMode:      delivery.ModeObserveOnly,
			OverPrivileged:    false,
			Anchor:            anchor,
		})
	}

	nhiAgents := make([]NHIAgentBinding, 0, 8)
	wsByOwner := map[string]snapshot.Workspace{}
	if in.Snapshot != nil {
		for _, ws := range in.Snapshot.Workspaces {
			if ws.Owner != "" {
				wsByOwner[ws.Owner] = ws
			}
		}
		for _, ag := range in.Snapshot.Agents {
			aid := connectors.ScrubString(ag.AgentID)
			if aid == "" {
				continue
			}
			ws := wsByOwner[ag.AgentID]
			revState := "active"
			if ag.Status == "stale" {
				revState = "expired"
			}
			subjURI := fmt.Sprintf("spiffe://%s.internal/repo/%s/agent/%s", sanitizeSPIFFESeg(orgID), sanitizeSPIFFESeg(anchor.RepoID), sanitizeSPIFFESeg(aid))
			nhiAgents = append(nhiAgents, NHIAgentBinding{
				AgentID:            aid,
				RuntimeFamily:      detectRuntimeFamily(aid),
				DelegatingIdentity: nonEmptyStr(ws.ReleaseActor, "decapod-session-custody"),
				SubjectURI:         subjURI,
				ScopedRepos:        []string{anchor.RepoID},
				WorktreeBranch:     nonEmptyStr(ag.WorkspaceBranch, ws.Branch),
				LeaseExpiresAt:     nonEmptyStr(ag.LeaseExpiresAt, ws.LeaseExpiresAt),
				MaxDeliveryMode:    effMode,
				RevocationState:    revState,
				ZeroStaticKeys:     true,
			})
			if !seenPrincipal[aid] {
				seenPrincipal[aid] = true
				principals = append(principals, PrincipalRecord{
					PrincipalID:      aid,
					DisplayName:      aid,
					Kind:             "non_human_agent",
					RuntimeFamily:    detectRuntimeFamily(aid),
					OrgID:            orgID,
					OUPath:           "/" + orgID + "/nhi-agents",
					Teams:            []string{"autonomous-fleet"},
					IdPSource:        "decapod_session_lease",
					SCIMStatus:       "active",
					DelegatedBy:      "decapod-session-custody",
					ActiveLeaseCount: 1,
					OverPrivileged:   effMode == delivery.ModeAutonomousHookDelivery,
					ScopedRepos:      []string{anchor.RepoID},
				})
			}
			perms = append(perms, EffectivePermissionBinding{
				BindingID:         "perm:nhi:" + aid + ":" + anchor.RepoID,
				PrincipalID:       aid,
				PrincipalKind:     "non_human_agent",
				Model:             "ABAC",
				RoleOrRelation:    "leased_worktree_agent",
				ConditionSummary:  "bound to isolated worktree lease; commit-anchored validation required",
				TargetRepoID:      anchor.RepoID,
				TargetEnvironment: env,
				TargetResource:    "repo",
				Capabilities:      []string{"observe"},
				DeliveryMode:      effMode,
				OverPrivileged:    false,
				Anchor:            anchor,
			})
		}
	}

	for _, op := range allowedOps {
		cleanOp := connectors.ScrubString(op)
		if cleanOp == "" {
			continue
		}
		if !seenPrincipal[cleanOp] {
			seenPrincipal[cleanOp] = true
			principals = append(principals, PrincipalRecord{
				PrincipalID:    cleanOp,
				DisplayName:    cleanOp,
				Kind:           "human",
				OrgID:          orgID,
				OUPath:         "/" + orgID + "/delivery-operators",
				Teams:          allowedRoles,
				IdPSource:      "delivery_policy",
				SCIMStatus:     "unobserved",
				OverPrivileged: len(allowedRoles) == 0 && effMode != delivery.ModeObserveOnly,
				ScopedRepos:    []string{anchor.RepoID},
			})
		}
		caps := []string{"observe"}
		if effMode == delivery.ModeOperatorGovernedExecute {
			caps = append(caps, "delivery_execute")
		}
		perms = append(perms, EffectivePermissionBinding{
			BindingID:         "perm:delivery:" + cleanOp + ":" + env,
			PrincipalID:       cleanOp,
			PrincipalKind:     "human",
			Model:             "RBAC",
			RoleOrRelation:    nonEmptyStr(strings.Join(allowedRoles, ","), "delivery_operator"),
			TargetRepoID:      anchor.RepoID,
			TargetEnvironment: env,
			TargetResource:    "delivery_plane",
			Capabilities:      caps,
			DeliveryMode:      effMode,
			OverPrivileged:    len(allowedRoles) == 0 && effMode != delivery.ModeObserveOnly,
			Anchor:            anchor,
		})
	}

	principals, perms, jitRecords, nhiAgents = applyIdentityFilters(
		strings.TrimSpace(in.PrincipalFilter),
		strings.TrimSpace(in.OUFilter),
		principals, perms, jitRecords, nhiAgents,
	)

	return assembleCockpitResponse(
		in, anchor, orgID, nowISO, started,
		inbound, outbound, nodes, principals, perms, nhiAgents, jitRecords, killSwitch,
	)
}

func assembleCockpitResponse(
	in CockpitInput,
	anchor sdlc.Anchor,
	orgID, nowISO string,
	started time.Time,
	inbound []InboundIdPSource,
	outbound []OutboundIdentityLease,
	nodes []DirectoryNode,
	principals []PrincipalRecord,
	perms []EffectivePermissionBinding,
	nhiAgents []NHIAgentBinding,
	jitRecords []JITElevationRecord,
	deliveryKillSwitch bool,
) CockpitResponse {
	sort.Slice(inbound, func(i, j int) bool { return inbound[i].SourceID < inbound[j].SourceID })
	sort.Slice(outbound, func(i, j int) bool { return outbound[i].LeaseID < outbound[j].LeaseID })
	sort.Slice(nodes, func(i, j int) bool { return nodes[i].NodeID < nodes[j].NodeID })
	sort.Slice(principals, func(i, j int) bool { return principals[i].PrincipalID < principals[j].PrincipalID })
	sort.Slice(perms, func(i, j int) bool { return perms[i].BindingID < perms[j].BindingID })
	sort.Slice(nhiAgents, func(i, j int) bool { return nhiAgents[i].AgentID < nhiAgents[j].AgentID })
	sort.Slice(jitRecords, func(i, j int) bool { return jitRecords[i].RequestID < jitRecords[j].RequestID })

	activeOut, revokedOut := 0, 0
	for _, o := range outbound {
		if o.Status == "active" || o.Status == "expiring_soon" {
			activeOut++
		} else if o.Status == "revoked" {
			revokedOut++
		}
	}
	fedStatus := "unobserved"
	if len(inbound) > 0 && len(outbound) > 0 {
		fedStatus = "observed"
	} else if len(inbound) > 0 || len(outbound) > 0 {
		fedStatus = "partial_unobserved"
	}

	humans, nhis, ciWorkloads, overPriv, revokedP := 0, 0, 0, 0, 0
	for _, p := range principals {
		switch p.Kind {
		case "human":
			humans++
		case "non_human_agent":
			nhis++
		case "ci_workload":
			ciWorkloads++
		}
		if p.OverPrivileged {
			overPriv++
		}
		if p.SCIMStatus == "revoked" {
			revokedP++
		}
	}
	dirStatus := "unobserved"
	if len(nodes) > 0 || len(principals) > 0 || len(perms) > 0 {
		dirStatus = "observed"
	}

	jitPend, jitAct, jitExp, jitRev := 0, 0, 0, 0
	for _, j := range jitRecords {
		switch j.Status {
		case "pending_peer":
			jitPend++
		case "active":
			jitAct++
		case "expired":
			jitExp++
		case "revoked":
			jitRev++
		}
	}
	jitStatus := "unobserved"
	if len(jitRecords) > 0 {
		jitStatus = "observed"
	}

	scimReady := false
	for _, idp := range inbound {
		if idp.SCIMEnabled && idp.InstantRevocationSupported {
			scimReady = true
			break
		}
	}

	scopeDisc := ""
	if in.RemoteViewReadOnly {
		scopeDisc = fmt.Sprintf("Per-viewer remote authorization enforced for org %q (%d authorized repo(s)); cross-tenant and unauthorized-repo principals are excluded and JIT actions are strictly read-only.", orgID, len(in.AllowedRepos))
	}

	return CockpitResponse{
		SchemaVersion:            CockpitSchemaVersion,
		GeneratedAt:              nowISO,
		ReadOnly:                 true,
		GrantsReadiness:          false,
		ZeroPlaintextCredentials: true,
		RemoteViewReadOnly:       in.RemoteViewReadOnly,
		PerViewerScoped:          in.RemoteViewReadOnly,
		ScopeDisclosure:          scopeDisc,
		AuthorityBoundary:        AuthorityBoundary,
		OrgID:                    orgID,
		Repository:               nonEmptyStr(anchor.RepoID, in.RepoID),
		Anchor:                   anchor,
		Federation: FederationPosture{
			Status:                fedStatus,
			InboundIdPs:           inbound,
			OutboundLeases:        outbound,
			ActiveOutboundCount:   activeOut,
			RevokedOutboundCount:  revokedOut,
			ZeroStaticCredentials: true,
		},
		Directory: DirectoryBlastRadius{
			Status:                dirStatus,
			Nodes:                 nodes,
			Principals:            principals,
			EffectivePermissions:  perms,
			HumanCount:            humans,
			NonHumanAgentCount:    nhis,
			CIWorkloadCount:       ciWorkloads,
			OverPrivilegedCount:   overPriv,
			RevokedPrincipalCount: revokedP,
		},
		NHIAgents: nhiAgents,
		JITLedger: JITElevationLedger{
			Status:             jitStatus,
			PendingCount:       jitPend,
			ActiveCount:        jitAct,
			ExpiredCount:       jitExp,
			RevokedCount:       jitRev,
			RemoteViewReadOnly: in.RemoteViewReadOnly,
			Records:            jitRecords,
			KillSwitch: KillSwitchPosture{
				DeliveryKillSwitchActive:   deliveryKillSwitch,
				SCIMInstantRevokeReady:     scimReady,
				FederationRevocationReady:  len(outbound) > 0 || scimReady,
				RevokedRemoteSessionsCount: in.RevokedSessionsCount,
				ReadOnlyPreview:            true,
				CustodyRoute:               "propodus_decapod_custody",
			},
		},
		ComputeMs: float64(time.Since(started).Microseconds()) / 1000.0,
	}
}

func applyIdentityFilters(
	principalFilter, ouFilter string,
	principals []PrincipalRecord,
	perms []EffectivePermissionBinding,
	jits []JITElevationRecord,
	nhis []NHIAgentBinding,
) ([]PrincipalRecord, []EffectivePermissionBinding, []JITElevationRecord, []NHIAgentBinding) {
	lp := strings.ToLower(principalFilter)
	lo := strings.ToLower(ouFilter)
	if lp == "" && lo == "" {
		return principals, perms, jits, nhis
	}
	matchedPrincipals := map[string]bool{}
	fPrins := make([]PrincipalRecord, 0, len(principals))
	for _, p := range principals {
		if lp != "" && !strings.Contains(strings.ToLower(p.PrincipalID), lp) && !strings.Contains(strings.ToLower(p.DisplayName), lp) {
			continue
		}
		if lo != "" && !strings.Contains(strings.ToLower(p.OUPath), lo) {
			continue
		}
		matchedPrincipals[p.PrincipalID] = true
		fPrins = append(fPrins, p)
	}
	fPerms := make([]EffectivePermissionBinding, 0, len(perms))
	for _, b := range perms {
		if matchedPrincipals[b.PrincipalID] || (lp != "" && strings.Contains(strings.ToLower(b.PrincipalID), lp)) {
			fPerms = append(fPerms, b)
		}
	}
	fJits := make([]JITElevationRecord, 0, len(jits))
	for _, j := range jits {
		if matchedPrincipals[j.RequesterPrincipal] || (lp != "" && strings.Contains(strings.ToLower(j.RequesterPrincipal), lp)) {
			fJits = append(fJits, j)
		}
	}
	fNHIs := make([]NHIAgentBinding, 0, len(nhis))
	for _, n := range nhis {
		if matchedPrincipals[n.AgentID] || (lp != "" && strings.Contains(strings.ToLower(n.AgentID), lp)) {
			fNHIs = append(fNHIs, n)
		}
	}
	return fPrins, fPerms, fJits, fNHIs
}

func buildFixtureCockpit(
	in CockpitInput,
	anchor sdlc.Anchor,
	env string,
	nowUTC time.Time,
	nowISO string,
	started time.Time,
	repoScoped bool,
	repoAllowed func(string) bool,
	orgAllowed func(string) bool,
) CockpitResponse {
	orgID := "org-acme"
	viewerOrg := nonEmptyStr(in.ViewerOrgID, orgID)
	if anchor.CommitSHA == "" {
		anchor.CommitSHA = "22222222bbbbbbbb22222222bbbbbbbb22222222"
		anchor.HashAlg = "sha1"
		anchor.Branch = "main"
		anchor.Tag = "v5.2.0-fixture"
	}
	defaultRepo := nonEmptyStr(anchor.RepoID, "default")
	remActive := int64(1420)

	allInbound := []InboundIdPSource{
		{
			SourceID:                   "idp:okta:workforce",
			Provider:                   "okta",
			DisplayName:                "Okta Workforce SSO + SCIM 2.0",
			Protocols:                  []string{"OIDC", "SAML 2.0", "SCIM 2.0"},
			OrgID:                      orgID,
			SyncState:                  "synced",
			SCIMEnabled:                true,
			LastSyncAt:                 nowUTC.Add(-2 * time.Minute).Format(time.RFC3339),
			InstantRevocationSupported: true,
			RevokedPrincipalsCount:     1,
		},
		{
			SourceID:                   "idp:entra:ad",
			Provider:                   "entra_id",
			DisplayName:                "Microsoft Entra ID / Active Directory",
			Protocols:                  []string{"OIDC", "SCIM 2.0"},
			OrgID:                      orgID,
			SyncState:                  "synced",
			SCIMEnabled:                true,
			LastSyncAt:                 nowUTC.Add(-4 * time.Minute).Format(time.RFC3339),
			InstantRevocationSupported: true,
			RevokedPrincipalsCount:     0,
		},
		{
			SourceID:                   "idp:foreign:other-tenant",
			Provider:                   "okta",
			DisplayName:                "Foreign Tenant Directory (must never leak in remote view)",
			Protocols:                  []string{"OIDC"},
			OrgID:                      "org-foreign-isolated",
			SyncState:                  "synced",
			SCIMEnabled:                true,
			InstantRevocationSupported: true,
		},
	}

	allOutbound := []OutboundIdentityLease{
		{
			LeaseID:            "lease:spiffe:antigravity-w3b",
			PrincipalID:        "antigravity-darkmatter-w3b",
			PrincipalKind:      "non_human_agent",
			OrgID:              orgID,
			Protocol:           "SPIFFE/SVID",
			Issuer:             "spiffe://acme.internal",
			SubjectURI:         "spiffe://acme.internal/ns/eng/agent/antigravity-w3b",
			Audience:           "decapod-custody",
			ScopedRepos:        []string{defaultRepo},
			Environment:        env,
			TTLSeconds:         3600,
			ExpiresAt:          nowUTC.Add(40 * time.Minute).Format(time.RFC3339),
			Status:             "active",
			TokenValuesOmitted: true,
		},
		{
			LeaseID:            "lease:oidc:alice-release",
			PrincipalID:        "alice@acme.io",
			PrincipalKind:      "human",
			OrgID:              orgID,
			Protocol:           "OIDC",
			Issuer:             "idp.acme.internal",
			SubjectURI:         "oidc:alice@acme.io",
			Audience:           "delivery-plane",
			ScopedRepos:        []string{defaultRepo, "control-kernel"},
			Environment:        env,
			TTLSeconds:         1800,
			ExpiresAt:          nowUTC.Add(24 * time.Minute).Format(time.RFC3339),
			Status:             "active",
			TokenValuesOmitted: true,
		},
		{
			LeaseID:            "lease:x509:ci-builder-restricted",
			PrincipalID:        "ci-builder@acme.internal",
			PrincipalKind:      "ci_workload",
			OrgID:              orgID,
			Protocol:           "X.509",
			Issuer:             "ca.acme.internal",
			SubjectURI:         "spiffe://acme.internal/ns/ci/sa/builder",
			ScopedRepos:        []string{"restricted-billing-repo"},
			Environment:        "prod",
			TTLSeconds:         900,
			ExpiresAt:          nowUTC.Add(10 * time.Minute).Format(time.RFC3339),
			Status:             "active",
			TokenValuesOmitted: true,
		},
	}

	allNodes := []DirectoryNode{
		{NodeID: "org:" + orgID, Kind: "org", Name: orgID, OrgID: orgID, MemberCount: 3},
		{NodeID: "ou:platform", ParentID: "org:" + orgID, Kind: "ou", Name: "OU / Platform Engineering", OrgID: orgID, MemberCount: 2},
		{NodeID: "team:security-sre", ParentID: "ou:platform", Kind: "team", Name: "Team / Security & SRE", OrgID: orgID, MemberCount: 2},
		{NodeID: "group:core", ParentID: "team:security-sre", Kind: "repo_group", Name: "Repo Group / Core Platform", OrgID: orgID, MemberCount: 2},
		{NodeID: "repo:" + defaultRepo, ParentID: "group:core", Kind: "repo", Name: defaultRepo, OrgID: orgID, RepoID: defaultRepo, MemberCount: 2},
		{NodeID: "env:" + defaultRepo + ":" + env, ParentID: "repo:" + defaultRepo, Kind: "environment", Name: env, OrgID: orgID, RepoID: defaultRepo, Environment: env, DeliveryMode: delivery.ModeObserveOnly, MemberCount: 2},
		{NodeID: "target:" + defaultRepo + ":vault", ParentID: "env:" + defaultRepo + ":" + env, Kind: "cloud_secret_target", Name: "Vault / SIGNING_KEY_SLOT (Metadata Only)", OrgID: orgID, RepoID: defaultRepo, Environment: env, MemberCount: 1},
		{NodeID: "repo:restricted-billing-repo", ParentID: "group:core", Kind: "repo", Name: "restricted-billing-repo", OrgID: orgID, RepoID: "restricted-billing-repo", MemberCount: 1},
	}

	allPrincipals := []PrincipalRecord{
		{
			PrincipalID:      "alice@acme.io",
			DisplayName:      "Alice Chen (Staff Security Engineer)",
			Kind:             "human",
			OrgID:            orgID,
			OUPath:           "/" + orgID + "/platform/security-sre",
			Teams:            []string{"security-sre"},
			IdPSource:        "okta",
			SCIMStatus:       "active",
			ActiveLeaseCount: 1,
			OverPrivileged:   false,
			ScopedRepos:      []string{defaultRepo},
		},
		{
			PrincipalID:      "antigravity-darkmatter-w3b",
			DisplayName:      "Antigravity Autonomous Agent (NHI)",
			Kind:             "non_human_agent",
			RuntimeFamily:    "antigravity",
			OrgID:            orgID,
			OUPath:           "/" + orgID + "/platform/nhi-agents",
			Teams:            []string{"autonomous-fleet"},
			IdPSource:        "spiffe_workload_broker",
			SCIMStatus:       "active",
			DelegatedBy:      "alice@acme.io",
			ActiveLeaseCount: 1,
			OverPrivileged:   false,
			ScopedRepos:      []string{defaultRepo},
		},
		{
			PrincipalID:      "bob-contractor@acme.io",
			DisplayName:      "Bob Former Contractor",
			Kind:             "human",
			OrgID:            orgID,
			OUPath:           "/" + orgID + "/contractors",
			Teams:            []string{"legacy-ops"},
			IdPSource:        "okta",
			SCIMStatus:       "revoked",
			ActiveLeaseCount: 0,
			OverPrivileged:   true,
			ScopedRepos:      []string{defaultRepo},
		},
		{
			PrincipalID:      "restricted-auditor@foreign.invalid",
			DisplayName:      "Restricted Foreign Principal",
			Kind:             "human",
			OrgID:            "org-foreign-isolated",
			OUPath:           "/org-foreign-isolated/finance",
			Teams:            []string{"foreign-finance"},
			IdPSource:        "okta",
			SCIMStatus:       "active",
			ScopedRepos:      []string{"restricted-billing-repo"},
		},
	}

	allPerms := []EffectivePermissionBinding{
		{
			BindingID:         "perm:rebac:alice:" + defaultRepo,
			PrincipalID:       "alice@acme.io",
			PrincipalKind:     "human",
			Model:             "ReBAC",
			RoleOrRelation:    "repo_security_approver",
			ConditionSummary:  "AAL2 verified + peer approval for JIT elevation",
			TargetRepoID:      defaultRepo,
			TargetEnvironment: env,
			TargetResource:    "delivery_plane",
			Capabilities:      []string{"observe", "approve"},
			DeliveryMode:      delivery.ModeObserveOnly,
			OverPrivileged:    false,
			Anchor:            anchor,
		},
		{
			BindingID:         "perm:abac:nhi:" + defaultRepo,
			PrincipalID:       "antigravity-darkmatter-w3b",
			PrincipalKind:     "non_human_agent",
			Model:             "ABAC",
			RoleOrRelation:    "worktree_scoped_engineer",
			ConditionSummary:  "SPIFFE SVID TTL<=3600s; strictly observe_only in prod",
			TargetRepoID:      defaultRepo,
			TargetEnvironment: env,
			TargetResource:    "repo",
			Capabilities:      []string{"observe"},
			DeliveryMode:      delivery.ModeObserveOnly,
			OverPrivileged:    false,
			Anchor:            anchor,
		},
		{
			BindingID:         "perm:rbac:bob:overpriv",
			PrincipalID:       "bob-contractor@acme.io",
			PrincipalKind:     "human",
			Model:             "RBAC",
			RoleOrRelation:    "legacy_wildcard_admin",
			ConditionSummary:  "SCIM revoked; stale static role binding flagged for removal",
			TargetRepoID:      defaultRepo,
			TargetEnvironment: env,
			TargetResource:    "secret_slot:SIGNING_KEY_SLOT",
			Capabilities:      []string{"observe", "delivery_execute"},
			DeliveryMode:      delivery.ModeObserveOnly,
			OverPrivileged:    true,
			BlastRadiusReason: "Revoked principal still referenced by legacy RBAC role mapping.",
			Anchor:            anchor,
		},
		{
			BindingID:         "perm:rbac:restricted:billing",
			PrincipalID:       "restricted-auditor@foreign.invalid",
			PrincipalKind:     "human",
			Model:             "RBAC",
			RoleOrRelation:    "billing_admin",
			TargetRepoID:      "restricted-billing-repo",
			TargetEnvironment: "prod",
			TargetResource:    "repo",
			Capabilities:      []string{"observe"},
			DeliveryMode:      delivery.ModeObserveOnly,
			Anchor:            sdlc.Anchor{RepoID: "restricted-billing-repo"},
		},
	}

	allNHIs := []NHIAgentBinding{
		{
			AgentID:            "antigravity-darkmatter-w3b",
			RuntimeFamily:      "antigravity",
			DelegatingIdentity: "alice@acme.io",
			SubjectURI:         "spiffe://acme.internal/ns/eng/agent/antigravity-w3b",
			ScopedRepos:        []string{defaultRepo},
			WorktreeBranch:     "agent/antigravity-darkmatter-w3b/lenses",
			LeaseExpiresAt:     nowUTC.Add(40 * time.Minute).Format(time.RFC3339),
			MaxDeliveryMode:    delivery.ModeObserveOnly,
			RevocationState:    "active",
			ZeroStaticKeys:     true,
		},
	}

	allJITs := []JITElevationRecord{
		{
			RequestID:              "jit_req_001",
			RequesterPrincipal:     "alice@acme.io",
			PrincipalKind:          "human",
			OrgID:                  orgID,
			TargetRepoID:           defaultRepo,
			TargetEnvironment:      env,
			RequestedRole:          "operator_governed_rollback",
			Justification:          "Time-boxed canary rollback verification window",
			TTLSeconds:             1800,
			RemainingSeconds:       &remActive,
			AALPosture:             "AAL2",
			PeerApprover:           "sec-lead@acme.io",
			Status:                 "active",
			ExpiresAt:              nowUTC.Add(time.Duration(remActive) * time.Second).Format(time.RFC3339),
			ApprovalRouting:        "decapod_custody_only",
			CanApproveInDarkmatter: false,
			Anchor:                 anchor,
		},
		{
			RequestID:              "jit_req_002",
			RequesterPrincipal:     "antigravity-darkmatter-w3b",
			PrincipalKind:          "non_human_agent",
			OrgID:                  orgID,
			TargetRepoID:           defaultRepo,
			TargetEnvironment:      "staging",
			RequestedRole:          "staging_verify_readback",
			Justification:          "Read-only post-deploy readback witness check",
			TTLSeconds:             900,
			RemainingSeconds:       nil,
			AALPosture:             "AAL2",
			Status:                 "pending_peer",
			ApprovalRouting:        "decapod_custody_only",
			CanApproveInDarkmatter: false,
			Anchor:                 anchor,
		},
		{
			RequestID:              "jit_req_foreign_999",
			RequesterPrincipal:     "restricted-auditor@foreign.invalid",
			PrincipalKind:          "human",
			OrgID:                  "org-foreign-isolated",
			TargetRepoID:           "restricted-billing-repo",
			TargetEnvironment:      "prod",
			RequestedRole:          "break_glass_billing",
			Justification:          "Foreign tenant request (must be hidden in remote view)",
			TTLSeconds:             600,
			AALPosture:             "AAL2",
			Status:                 "pending_peer",
			ApprovalRouting:        "decapod_custody_only",
			CanApproveInDarkmatter: false,
			Anchor:                 sdlc.Anchor{RepoID: "restricted-billing-repo"},
		},
	}

	inbound := make([]InboundIdPSource, 0, len(allInbound))
	for _, x := range allInbound {
		if orgAllowed(x.OrgID) {
			inbound = append(inbound, x)
		}
	}
	outbound := make([]OutboundIdentityLease, 0, len(allOutbound))
	for _, x := range allOutbound {
		if !orgAllowed(x.OrgID) {
			continue
		}
		scoped := filterRepos(x.ScopedRepos, repoAllowed)
		if repoScoped && len(scoped) == 0 {
			continue
		}
		x.ScopedRepos = scoped
		outbound = append(outbound, x)
	}
	nodes := make([]DirectoryNode, 0, len(allNodes))
	for _, x := range allNodes {
		if orgAllowed(x.OrgID) && repoAllowed(x.RepoID) {
			nodes = append(nodes, x)
		}
	}
	principals := make([]PrincipalRecord, 0, len(allPrincipals))
	principalOrg := map[string]string{}
	for _, x := range allPrincipals {
		principalOrg[x.PrincipalID] = x.OrgID
		if !orgAllowed(x.OrgID) {
			continue
		}
		scoped := filterRepos(x.ScopedRepos, repoAllowed)
		if repoScoped && len(scoped) == 0 {
			continue
		}
		x.ScopedRepos = scoped
		principals = append(principals, x)
	}
	perms := make([]EffectivePermissionBinding, 0, len(allPerms))
	for _, x := range allPerms {
		if orgAllowed(principalOrg[x.PrincipalID]) && repoAllowed(x.TargetRepoID) {
			perms = append(perms, x)
		}
	}
	nhis := make([]NHIAgentBinding, 0, len(allNHIs))
	for _, x := range allNHIs {
		if !orgAllowed(orgID) {
			continue
		}
		scoped := filterRepos(x.ScopedRepos, repoAllowed)
		if repoScoped && len(scoped) == 0 {
			continue
		}
		x.ScopedRepos = scoped
		nhis = append(nhis, x)
	}
	jits := make([]JITElevationRecord, 0, len(allJITs))
	for _, x := range allJITs {
		if orgAllowed(x.OrgID) && repoAllowed(x.TargetRepoID) {
			jits = append(jits, x)
		}
	}

	principals, perms, jits, nhis = applyIdentityFilters(
		strings.TrimSpace(in.PrincipalFilter),
		strings.TrimSpace(in.OUFilter),
		principals, perms, jits, nhis,
	)

	return assembleCockpitResponse(
		in, anchor, viewerOrg, nowISO, started,
		inbound, outbound, nodes, principals, perms, nhis, jits, false,
	)
}

func filterRepos(in []string, allowed func(string) bool) []string {
	out := make([]string, 0, len(in))
	for _, r := range in {
		if allowed(r) {
			out = append(out, r)
		}
	}
	return sortedUniqueStrings(out)
}

func sortedUniqueStrings(in []string) []string {
	seen := map[string]bool{}
	out := make([]string, 0, len(in))
	for _, s := range in {
		t := strings.TrimSpace(s)
		if t != "" && !seen[t] {
			seen[t] = true
			out = append(out, t)
		}
	}
	sort.Strings(out)
	return out
}

func nonEmptyStr(v, fallback string) string {
	if t := strings.TrimSpace(v); t != "" {
		return t
	}
	return fallback
}

func sanitizeSPIFFESeg(s string) string {
	var b strings.Builder
	for _, r := range strings.ToLower(strings.TrimSpace(s)) {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') || r == '-' || r == '_' || r == '.' {
			b.WriteRune(r)
		} else {
			b.WriteByte('-')
		}
	}
	res := strings.Trim(b.String(), "-")
	if res == "" {
		return "default"
	}
	return res
}

func detectRuntimeFamily(agentID string) string {
	low := strings.ToLower(agentID)
	switch {
	case strings.Contains(low, "claude"):
		return "claude_code"
	case strings.Contains(low, "codex"):
		return "codex"
	case strings.Contains(low, "antigravity") || strings.Contains(low, "gemini"):
		return "antigravity"
	case strings.Contains(low, "cursor"):
		return "cursor"
	case strings.Contains(low, "pincher") || strings.Contains(low, "amnion"):
		return "pincher"
	case strings.Contains(low, "ci") || strings.Contains(low, "bot"):
		return "ci_bot"
	default:
		return "unknown"
	}
}
