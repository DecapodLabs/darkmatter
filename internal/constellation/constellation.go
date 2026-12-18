package constellation

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"math"
	"sort"
	"strings"
	"time"

	"github.com/DecapodLabs/darkmatter/internal/manifold"
	"github.com/DecapodLabs/darkmatter/internal/sdlc"
	"github.com/DecapodLabs/darkmatter/internal/snapshot"
)

const (

	FleetConstellationSchemaVersion = "darkmatter.fleet_constellation.v1"

	ConvergenceMatrixSchemaVersion = "darkmatter.convergence_matrix.v1"

	FleetBlastRadiusSchemaVersion = "darkmatter.fleet_blast_radius.v1"

	NonAtomicFleetDisclosure = "Non-atomic company constellation: each repository is observed independently at its own (repo_id, commit_sha, hash_alg, branch, tag) watermark (atomic_global_snapshot=false). External overlays and convergence states are advisory read-only observations (grants_readiness=false) and never flatten unobserved or incompatible tiers."
)

type ConvergenceState string

const (
	ConvergenceAligned       ConvergenceState = "aligned"
	ConvergenceDriftedBehind ConvergenceState = "drifted_behind"
	ConvergenceIncompatible  ConvergenceState = "incompatible"
	ConvergenceUnverified    ConvergenceState = "unverified"
	ConvergenceUnobserved    ConvergenceState = "unobserved"
)

func ConvergenceRank(s ConvergenceState) int {
	switch s {
	case ConvergenceIncompatible:
		return 0
	case ConvergenceDriftedBehind:
		return 1
	case ConvergenceUnverified:
		return 2
	case ConvergenceUnobserved:
		return 3
	case ConvergenceAligned:
		return 4
	default:
		return 2
	}
}

func MinConvergenceTier(a, b ConvergenceState) ConvergenceState {
	if ConvergenceRank(a) <= ConvergenceRank(b) {
		return a
	}
	return b
}

type RepoObservationInput struct {
	RepoID       string
	Name         string
	OrgID        string
	RepoRoot     string
	Summary      *snapshot.RepositorySummary
	Anchor       sdlc.Anchor
	SDLCObs      *sdlc.AggregatedObservation
	ParitySource string

	ApplicableVerified *int
	ApplicableTotal    *int
	ValidationTier     string
	ActiveAgents       int
	ActiveLeases       int
	OpenTasks          int
	BlockedTasks       int
	Freshness          string
}

type BuildOptions struct {
	Repos              []RepoObservationInput
	Manifest           *GroupManifest
	GroupFilter        string
	ParitySurface      string
	RemoteViewReadOnly bool
	SingleRepoScoped   bool
	ScopeDisclosure    string
	Now                func() time.Time
}

type FleetGroupView struct {
	ID            string           `json:"id"`
	Name          string           `json:"name"`
	Kind          string           `json:"kind"`
	OrgID         string           `json:"org_id,omitempty"`
	Description   string           `json:"description,omitempty"`
	ReleaseTrain  string           `json:"release_train,omitempty"`
	RolloutStages []string         `json:"rollout_stages,omitempty"`
	RepoIDs       []string         `json:"repo_ids"`
	RibbonCount   int              `json:"ribbon_count"`
	CeilingState  ConvergenceState `json:"ceiling_state"`
	Source        string           `json:"source"`
}

type FleetRepoNode struct {
	RepoID             string           `json:"repo_id"`
	Name               string           `json:"name"`
	OrgID              string           `json:"org_id"`
	GroupIDs           []string         `json:"group_ids"`
	Role               string           `json:"role,omitempty"`
	Anchor             sdlc.Anchor      `json:"anchor"`
	ParitySource       string           `json:"parity_source"`
	Freshness          string           `json:"freshness"`
	ValidationTier     string           `json:"validation_tier"`
	ApplicableVerified *int             `json:"applicable_verified"`
	ApplicableTotal    *int             `json:"applicable_total"`
	IaCDriftState      string           `json:"iac_drift_state"`
	IaCLocationsCount  *int             `json:"iac_locations_count"`
	RuntimeAlertCount  *int             `json:"runtime_alert_count"`
	CBOMWeakCount      *int             `json:"cbom_weak_count"`
	BlindSpotCount     int              `json:"blind_spot_count"`
	BlindSpots         []string         `json:"blind_spots"`
	ActiveAgentCount   int              `json:"active_agent_count"`
	ActiveLeaseCount   int              `json:"active_lease_count"`
	OpenTasksCount     int              `json:"open_tasks_count"`
	BlockedTasksCount  int              `json:"blocked_tasks_count"`
	ConvergenceCeiling ConvergenceState `json:"convergence_ceiling"`
	GrantsReadiness    bool             `json:"grants_readiness"`
}

type CrossRepoRibbon struct {
	RibbonID           string                        `json:"ribbon_id"`
	GroupID            string                        `json:"group_id,omitempty"`
	FromRepoID         string                        `json:"from_repo_id"`
	ToRepoID           string                        `json:"to_repo_id"`
	Kind               string                        `json:"kind"`
	ContractName       string                        `json:"contract_name"`
	ConvergenceState   ConvergenceState              `json:"convergence_state"`
	DeclaredConstraint string                        `json:"declared_constraint,omitempty"`
	LockedVersion      string                        `json:"locked_version,omitempty"`
	TargetHeadVersion  string                        `json:"target_head_version,omitempty"`
	DriftSummary       string                        `json:"drift_summary,omitempty"`
	BoundaryComponent  string                        `json:"boundary_component,omitempty"`
	ConsumerProvenance *manifold.FusionProvenanceRef `json:"consumer_provenance,omitempty"`
	ProviderProvenance *manifold.FusionProvenanceRef `json:"provider_provenance,omitempty"`
	LockfileProvenance *manifold.FusionProvenanceRef `json:"lockfile_provenance,omitempty"`
	ProvenanceSource   string                        `json:"provenance_source"`
}

type MatrixColumn struct {
	ColumnID     string           `json:"column_id"`
	Label        string           `json:"label"`
	Category     string           `json:"category"`
	CeilingState ConvergenceState `json:"ceiling_state"`
}

type MatrixCell struct {
	ColumnID          string           `json:"column_id"`
	ConvergenceState  ConvergenceState `json:"convergence_state"`
	VersionOrTag      string           `json:"version_or_tag,omitempty"`
	ExpectedVersion   string           `json:"expected_version,omitempty"`
	ProvenanceFile    string           `json:"provenance_file,omitempty"`
	ProvenanceLine    int              `json:"provenance_line,omitempty"`
	BoundaryComponent string           `json:"boundary_component,omitempty"`
	Detail            string           `json:"detail,omitempty"`
	Unobserved        bool             `json:"unobserved"`
}

type MatrixRow struct {
	RepoID             string           `json:"repo_id"`
	Name               string           `json:"name"`
	Anchor             sdlc.Anchor      `json:"anchor"`
	RowCeilingState    ConvergenceState `json:"row_ceiling_state"`
	UnobservedCount    int              `json:"unobserved_count"`
	ApplicableVerified *int             `json:"applicable_verified"`
	ApplicableTotal    *int             `json:"applicable_total"`
	Cells              []MatrixCell     `json:"cells"`
}

type ReleaseTrainMatrix struct {
	SchemaVersion        string           `json:"schema_version"`
	GeneratedAt          string           `json:"generated_at"`
	ReadOnly             bool             `json:"read_only"`
	GrantsReadiness      bool             `json:"grants_readiness"`
	AtomicGlobalSnapshot bool             `json:"atomic_global_snapshot"`
	Disclosure           string           `json:"disclosure"`
	GroupID              string           `json:"group_id,omitempty"`
	OverallCeilingState  ConvergenceState `json:"overall_ceiling_state"`
	Columns              []MatrixColumn   `json:"columns"`
	Rows                 []MatrixRow      `json:"rows"`
}

type FleetOverlayValue struct {
	RepoID     string   `json:"repo_id"`
	Value      *float64 `json:"value"`
	Status     string   `json:"status"`
	Label      string   `json:"label"`
	Denominator string  `json:"denominator,omitempty"`
}

type FleetOverlaySeries struct {
	OverlayID       string              `json:"overlay_id"`
	Label           string              `json:"label"`
	Description     string              `json:"description"`
	NullNeverZero   bool                `json:"null_never_zero"`
	GrantsReadiness bool                `json:"grants_readiness"`
	ObservedCount   int                 `json:"observed_count"`
	UnobservedCount int                 `json:"unobserved_count"`
	Values          []FleetOverlayValue `json:"values"`
}

type AgentFleetOverlayEntry struct {
	RepoID           string      `json:"repo_id"`
	Anchor           sdlc.Anchor `json:"anchor"`
	ActiveAgentCount int         `json:"active_agent_count"`
	ActiveLeaseCount int         `json:"active_lease_count"`
	OpenTasksCount   int         `json:"open_tasks_count"`
	BlockedTasks     int         `json:"blocked_tasks"`
	ValidationTier   string      `json:"validation_tier"`
}

type FleetSummary struct {
	GroupsTotal             int              `json:"groups_total"`
	ReposTotal              int              `json:"repos_total"`
	RibbonsTotal            int              `json:"ribbons_total"`
	AlignedRibbons          int              `json:"aligned_ribbons"`
	DriftedRibbons          int              `json:"drifted_ribbons"`
	IncompatibleRibbons     int              `json:"incompatible_ribbons"`
	UnverifiedRibbons       int              `json:"unverified_ribbons"`
	ReposWithVerifiedProofs int              `json:"repos_with_verified_proofs"`
	ReposUnobserved         int              `json:"repos_unobserved"`
	ActiveAgentsTotal       int              `json:"active_agents_total"`
	OverallCeilingState     ConvergenceState `json:"overall_ceiling_state"`
}

type FleetConstellationResponse struct {
	SchemaVersion        string                   `json:"schema_version"`
	GeneratedAt          string                   `json:"generated_at"`
	ReadOnly             bool                     `json:"read_only"`
	GrantsReadiness      bool                     `json:"grants_readiness"`
	AtomicGlobalSnapshot bool                     `json:"atomic_global_snapshot"`
	NonAtomicDisclosure  string                   `json:"non_atomic_disclosure"`
	ParitySurface        string                   `json:"parity_surface"`
	RemoteViewReadOnly   bool                     `json:"remote_view_read_only"`
	SingleRepoScoped     bool                     `json:"single_repo_scoped"`
	ScopeDisclosure      string                   `json:"scope_disclosure,omitempty"`
	ActiveGroupID        string                   `json:"active_group_id,omitempty"`
	Groups               []FleetGroupView         `json:"groups"`
	Repos                []FleetRepoNode          `json:"repos"`
	Ribbons              []CrossRepoRibbon        `json:"ribbons"`
	ReleaseTrainMatrix   ReleaseTrainMatrix       `json:"release_train_matrix"`
	FleetOverlays        []FleetOverlaySeries     `json:"fleet_overlays"`
	AgentFleetOverlay    []AgentFleetOverlayEntry `json:"agent_fleet_overlay"`
	Summary              FleetSummary             `json:"summary"`
	ComputeMs            float64                  `json:"compute_ms"`
}

type FleetBlastRadiusHop struct {
	RepoID            string           `json:"repo_id"`
	Direction         string           `json:"direction"`
	HopDistance       int              `json:"hop_distance"`
	ViaContract       string           `json:"via_contract"`
	ViaRibbonID       string           `json:"via_ribbon_id"`
	ConvergenceState  ConvergenceState `json:"convergence_state"`
	Anchor            sdlc.Anchor      `json:"anchor"`
	BoundaryComponent string           `json:"boundary_component,omitempty"`
}

type FleetBlastRadiusResponse struct {
	SchemaVersion        string                `json:"schema_version"`
	GeneratedAt          string                `json:"generated_at"`
	ReadOnly             bool                  `json:"read_only"`
	GrantsReadiness      bool                  `json:"grants_readiness"`
	AtomicGlobalSnapshot bool                  `json:"atomic_global_snapshot"`
	Disclosure           string                `json:"disclosure"`
	SeedRepoID           string                `json:"seed_repo_id"`
	SeedContract         string                `json:"seed_contract,omitempty"`
	SeedComponent        string                `json:"seed_component,omitempty"`
	SeedAnchor           sdlc.Anchor           `json:"seed_anchor"`
	AffectedRepos        []FleetBlastRadiusHop `json:"affected_repos"`
	TotalAffectedRepos   int                   `json:"total_affected_repos"`
	WorstConvergence     ConvergenceState      `json:"worst_convergence"`
}

func BuildFleetConstellation(ctx context.Context, opts BuildOptions) FleetConstellationResponse {
	started := time.Now()
	nowFn := opts.Now
	if nowFn == nil {
		nowFn = time.Now
	}
	nowISO := nowFn().UTC().Format(time.RFC3339)

	parity := strings.TrimSpace(opts.ParitySurface)
	if parity == "" {
		parity = "local_zero_egress"
	}

	repoInputs := make([]RepoObservationInput, 0, len(opts.Repos))
	seenRepo := make(map[string]struct{}, len(opts.Repos))
	for _, r := range opts.Repos {
		rid := strings.TrimSpace(r.RepoID)
		if rid == "" {
			continue
		}
		if _, dup := seenRepo[rid]; dup {
			continue
		}
		seenRepo[rid] = struct{}{}
		r.RepoID = rid
		if strings.TrimSpace(r.Name) == "" {
			r.Name = rid
		}
		if strings.TrimSpace(r.OrgID) == "" {
			r.OrgID = "workspace"
		}
		if strings.TrimSpace(r.ParitySource) == "" {
			r.ParitySource = parity
		}
		r.Anchor.RepoID = rid
		r.Anchor.Normalize("")
		repoInputs = append(repoInputs, r)
	}
	sort.Slice(repoInputs, func(i, j int) bool {
		return repoInputs[i].RepoID < repoInputs[j].RepoID
	})

	fusionTargets := make([]manifold.FusionRepoInput, 0, len(repoInputs))
	for _, r := range repoInputs {
		if strings.TrimSpace(r.RepoRoot) != "" {
			fusionTargets = append(fusionTargets, manifold.FusionRepoInput{
				RepoID:   r.RepoID,
				Name:     r.Name,
				RepoRoot: r.RepoRoot,
			})
		}
	}
	var fusionResp manifold.CrossRepoFusionResponse
	if len(fusionTargets) >= 2 && !opts.SingleRepoScoped {
		if resp, err := manifold.BuildCrossRepoFusion(ctx, fusionTargets); err == nil {
			fusionResp = resp
		}
	}
	watermarkByRepo := make(map[string]manifold.RepoWatermark, len(fusionResp.Watermarks))
	for _, wm := range fusionResp.Watermarks {
		watermarkByRepo[wm.RepoID] = wm
	}

	repoNodesByID := make(map[string]*FleetRepoNode, len(repoInputs))
	repoNodes := make([]FleetRepoNode, 0, len(repoInputs))
	for _, in := range repoInputs {
		anchor := in.Anchor
		if wm, ok := watermarkByRepo[in.RepoID]; ok && wm.Status == "observed" {
			if anchor.CommitSHA == "" && wm.HeadSHA != "" {
				anchor.CommitSHA = wm.HeadSHA
			}
			if anchor.Branch == "" && wm.Branch != "" {
				anchor.Branch = wm.Branch
			}
		}
		anchor.Normalize("")

		valTier := strings.TrimSpace(in.ValidationTier)
		appVer := cloneIntPtr(in.ApplicableVerified)
		appTot := cloneIntPtr(in.ApplicableTotal)
		activeAgents := in.ActiveAgents
		activeLeases := in.ActiveLeases
		openTasks := in.OpenTasks
		blockedTasks := in.BlockedTasks
		freshness := strings.TrimSpace(in.Freshness)

		if in.Summary != nil {
			if freshness == "" {
				freshness = strings.TrimSpace(in.Summary.Freshness)
			}
			if activeAgents == 0 {
				activeAgents = in.Summary.ActiveAgents
			}
			if activeLeases == 0 {
				activeLeases = in.Summary.TasksActiveLeased
			}
			if openTasks == 0 {
				openTasks = in.Summary.TasksOpen
			}
			if blockedTasks == 0 {
				blockedTasks = in.Summary.TasksBlocked
			}
			if appTot == nil && in.Summary.ProofsApplicableCount > 0 {
				ver := in.Summary.ProofsCurrentVerifiedCount
				tot := in.Summary.ProofsApplicableCount
				appVer = &ver
				appTot = &tot
			}
			if valTier == "" {
				switch {
				case in.Summary.ProofsContradictoryCount > 0:
					valTier = "contradicted"
				case in.Summary.ProofsFailedCount > 0:
					valTier = "failed"
				case in.Summary.ProofsStaleCount > 0:
					valTier = "stale_behind_head"
				case in.Summary.Dimensions != nil:
					switch in.Summary.Dimensions.Assurance {
					case "verified":
						valTier = "verified_current"
					case "mixed", "claimed_only":
						valTier = "stale_behind_head"
					default:
						valTier = "unobserved"
					}
				default:
					valTier = "unobserved"
				}
			}
		}
		if valTier == "" {
			valTier = "unobserved"
		}
		if freshness == "" {
			freshness = "unobserved"
		}

		var iacCount *int
		var alertCount *int
		var cbomWeak *int
		iacDrift := "unobserved"
		if in.SDLCObs != nil {
			cIaC := len(in.SDLCObs.IaCLocations)
			iacCount = &cIaC
			if cIaC > 0 || len(in.SDLCObs.RuntimeDeployments) > 0 {
				iacDrift = "aligned"
				for _, rt := range in.SDLCObs.RuntimeDeployments {
					rtSHA := strings.ToLower(strings.TrimSpace(rt.CommitSHA))
					if rtSHA != "" && anchor.CommitSHA != "" && rtSHA != anchor.CommitSHA {
						iacDrift = "drifted_behind"
						break
					}
				}
			}
			alerts := 0
			for _, sig := range in.SDLCObs.TelemetrySignals {
				if sig.Kind == "latency" || sig.Kind == "error_rate" || sig.Kind == "slo_burn" || sig.Severity == "critical" || sig.Severity == "high" {
					alerts++
				}
			}
			alertCount = &alerts
			weak := in.SDLCObs.Summary.WeakCryptoFindings
			cbomWeak = &weak
		}

		blindSpots := make([]string, 0, 5)
		if anchor.CommitSHA == "" {
			blindSpots = append(blindSpots, "missing_commit_anchor")
		}
		if appVer == nil || appTot == nil || *appTot == 0 {
			blindSpots = append(blindSpots, "unobserved_proof_denominator")
		}
		if iacCount == nil {
			blindSpots = append(blindSpots, "unobserved_iac_surface")
		}
		if alertCount == nil {
			blindSpots = append(blindSpots, "unobserved_runtime_alerts")
		}
		if cbomWeak == nil {
			blindSpots = append(blindSpots, "unobserved_cbom_posture")
		}

		node := FleetRepoNode{
			RepoID:             in.RepoID,
			Name:               in.Name,
			OrgID:              in.OrgID,
			GroupIDs:           []string{},
			Anchor:             anchor,
			ParitySource:       in.ParitySource,
			Freshness:          freshness,
			ValidationTier:     valTier,
			ApplicableVerified: appVer,
			ApplicableTotal:    appTot,
			IaCDriftState:      iacDrift,
			IaCLocationsCount:  iacCount,
			RuntimeAlertCount:  alertCount,
			CBOMWeakCount:      cbomWeak,
			BlindSpotCount:     len(blindSpots),
			BlindSpots:         blindSpots,
			ActiveAgentCount:   activeAgents,
			ActiveLeaseCount:   activeLeases,
			OpenTasksCount:     openTasks,
			BlockedTasksCount:  blockedTasks,
			ConvergenceCeiling: validationTierToConvergence(valTier),
			GrantsReadiness:    false,
		}
		repoNodes = append(repoNodes, node)
	}
	for i := range repoNodes {
		repoNodesByID[repoNodes[i].RepoID] = &repoNodes[i]
	}

	groups := make([]FleetGroupView, 0)
	ribbons := make([]CrossRepoRibbon, 0)
	seenRibbonKey := make(map[string]struct{})
	memberByGroupRepo := make(map[string]GroupRepoMember)

	activeGroup := strings.TrimSpace(opts.GroupFilter)

	if opts.Manifest != nil && len(opts.Manifest.Groups) > 0 {
		for _, g := range opts.Manifest.Groups {
			if activeGroup != "" && g.ID != activeGroup {
				continue
			}
			memberIDs := make([]string, 0, len(g.Members))
			for _, mem := range g.Members {
				if node, ok := repoNodesByID[mem.RepoID]; ok {
					memberIDs = append(memberIDs, mem.RepoID)
					node.GroupIDs = appendUniqueStr(node.GroupIDs, g.ID)
					if node.Role == "" && mem.Role != "" {
						node.Role = mem.Role
					}
					if node.Anchor.Tag == "" && mem.TargetTag != "" {
						node.Anchor.Tag = mem.TargetTag
					}
					memberByGroupRepo[g.ID+"::"+mem.RepoID] = mem
				}
			}
			if len(memberIDs) == 0 {
				continue
			}
			sort.Strings(memberIDs)
			gRibbons := 0
			gCeiling := ConvergenceAligned
			for _, id := range memberIDs {
				gCeiling = MinConvergenceTier(gCeiling, repoNodesByID[id].ConvergenceCeiling)
			}
			if !opts.SingleRepoScoped {
				for _, edge := range g.ContractEdges {
					fromNode, okFrom := repoNodesByID[edge.FromRepoID]
					toNode, okTo := repoNodesByID[edge.ToRepoID]
					if !okFrom || !okTo {
						continue
					}
					state := classifyDeclaredEdgeConvergence(edge, fromNode, toNode)
					rID := strings.TrimSpace(edge.ID)
					if rID == "" {
						rID = stableRibbonID("manifest", g.ID, edge.FromRepoID, edge.ToRepoID, edge.Kind, edge.ContractName)
					}
					key := edge.FromRepoID + "|" + edge.ToRepoID + "|" + edge.Kind + "|" + edge.ContractName
					if _, dup := seenRibbonKey[key]; dup {
						continue
					}
					seenRibbonKey[key] = struct{}{}
					var consProv *manifold.FusionProvenanceRef
					if edge.ProvenanceFile != "" {
						consProv = &manifold.FusionProvenanceRef{
							RepoID:  edge.FromRepoID,
							HeadSHA: fromNode.Anchor.CommitSHA,
							File:    edge.ProvenanceFile,
							Line:    edge.ProvenanceLine,
						}
					}
					ribbons = append(ribbons, CrossRepoRibbon{
						RibbonID:           rID,
						GroupID:            g.ID,
						FromRepoID:         edge.FromRepoID,
						ToRepoID:           edge.ToRepoID,
						Kind:               edge.Kind,
						ContractName:       edge.ContractName,
						ConvergenceState:   state,
						DeclaredConstraint: edge.DeclaredConstraint,
						LockedVersion:      edge.LockedVersion,
						TargetHeadVersion:  edge.ExpectedVersion,
						DriftSummary:       describeRibbonDrift(state, edge.ContractName, edge.LockedVersion, edge.ExpectedVersion),
						BoundaryComponent:  edge.BoundaryComponent,
						ConsumerProvenance: consProv,
						ProvenanceSource:   "federation_manifest",
					})
					gRibbons++
					gCeiling = MinConvergenceTier(gCeiling, state)
				}
			}
			groups = append(groups, FleetGroupView{
				ID:            g.ID,
				Name:          g.Name,
				Kind:          g.Kind,
				OrgID:         g.OrgID,
				Description:   g.Description,
				ReleaseTrain:  g.ReleaseTrain,
				RolloutStages: append([]string(nil), g.RolloutStages...),
				RepoIDs:       memberIDs,
				RibbonCount:   gRibbons,
				CeilingState:  gCeiling,
				Source:        "manifest",
			})
		}
	}

	if len(groups) == 0 && len(repoNodes) > 0 && activeGroup == "" {
		byOrg := map[string][]string{}
		for _, n := range repoNodes {
			org := n.OrgID
			if org == "" {
				org = "workspace"
			}
			byOrg[org] = append(byOrg[org], n.RepoID)
		}
		orgKeys := make([]string, 0, len(byOrg))
		for k := range byOrg {
			orgKeys = append(orgKeys, k)
		}
		sort.Strings(orgKeys)
		for _, org := range orgKeys {
			ids := byOrg[org]
			sort.Strings(ids)
			gid := "org:" + org
			ceiling := ConvergenceAligned
			for _, id := range ids {
				repoNodesByID[id].GroupIDs = appendUniqueStr(repoNodesByID[id].GroupIDs, gid)
				ceiling = MinConvergenceTier(ceiling, repoNodesByID[id].ConvergenceCeiling)
			}
			groups = append(groups, FleetGroupView{
				ID:           gid,
				Name:         org,
				Kind:         "business_unit",
				OrgID:        org,
				RepoIDs:      ids,
				CeilingState: ceiling,
				Source:       "auto_discovered",
			})
		}
	}

	activeRepoSet := make(map[string]struct{}, len(repoNodes))
	if activeGroup != "" {
		for _, g := range groups {
			for _, id := range g.RepoIDs {
				activeRepoSet[id] = struct{}{}
			}
		}
		filteredNodes := make([]FleetRepoNode, 0, len(activeRepoSet))
		for _, n := range repoNodes {
			if _, ok := activeRepoSet[n.RepoID]; ok {
				filteredNodes = append(filteredNodes, n)
			}
		}
		repoNodes = filteredNodes
		repoNodesByID = make(map[string]*FleetRepoNode, len(repoNodes))
		for i := range repoNodes {
			repoNodesByID[repoNodes[i].RepoID] = &repoNodes[i]
		}
	} else {
		for _, n := range repoNodes {
			activeRepoSet[n.RepoID] = struct{}{}
		}
	}

	if !opts.SingleRepoScoped {
		for _, fe := range fusionResp.Edges {
			if _, okFrom := activeRepoSet[fe.FromRepoID]; !okFrom {
				continue
			}
			if _, okTo := activeRepoSet[fe.ToRepoID]; !okTo {
				continue
			}
			key := fe.FromRepoID + "|" + fe.ToRepoID + "|" + fe.Kind + "|" + fe.ContractName
			if _, dup := seenRibbonKey[key]; dup {
				continue
			}
			seenRibbonKey[key] = struct{}{}
			state := classifyFusionEdgeConvergence(fe)
			cons := fe.ConsumerProvenance
			prov := fe.ProviderProvenance
			boundaryComp := ""
			if cons.File != "" {
				boundaryComp = manifold.ComponentIDForPath(cons.File)
			}
			ribbons = append(ribbons, CrossRepoRibbon{
				RibbonID:           fe.EdgeID,
				FromRepoID:         fe.FromRepoID,
				ToRepoID:           fe.ToRepoID,
				Kind:               fe.Kind,
				ContractName:       fe.ContractName,
				ConvergenceState:   state,
				DeclaredConstraint: fe.DeclaredConstraint,
				LockedVersion:      fe.LockedVersion,
				TargetHeadVersion:  fe.TargetHeadVersion,
				DriftSummary:       fe.DriftSummary,
				BoundaryComponent:  boundaryComp,
				ConsumerProvenance: &cons,
				ProviderProvenance: &prov,
				LockfileProvenance: fe.LockfileProvenance,
				ProvenanceSource:   "git_fusion",
			})
		}
	}

	sort.Slice(ribbons, func(i, j int) bool {
		if ribbons[i].FromRepoID != ribbons[j].FromRepoID {
			return ribbons[i].FromRepoID < ribbons[j].FromRepoID
		}
		if ribbons[i].ToRepoID != ribbons[j].ToRepoID {
			return ribbons[i].ToRepoID < ribbons[j].ToRepoID
		}
		return ribbons[i].ContractName < ribbons[j].ContractName
	})

	for _, r := range ribbons {
		if fn, ok := repoNodesByID[r.FromRepoID]; ok {
			fn.ConvergenceCeiling = MinConvergenceTier(fn.ConvergenceCeiling, r.ConvergenceState)
		}
		if tn, ok := repoNodesByID[r.ToRepoID]; ok {
			tn.ConvergenceCeiling = MinConvergenceTier(tn.ConvergenceCeiling, r.ConvergenceState)
		}
	}

	for gi := range groups {
		gSet := make(map[string]struct{}, len(groups[gi].RepoIDs))
		for _, id := range groups[gi].RepoIDs {
			gSet[id] = struct{}{}
		}
		cnt := 0
		ceil := ConvergenceAligned
		for _, id := range groups[gi].RepoIDs {
			if n, ok := repoNodesByID[id]; ok {
				ceil = MinConvergenceTier(ceil, n.ConvergenceCeiling)
			}
		}
		for _, r := range ribbons {
			_, fOK := gSet[r.FromRepoID]
			_, tOK := gSet[r.ToRepoID]
			if fOK && tOK {
				cnt++
				ceil = MinConvergenceTier(ceil, r.ConvergenceState)
			}
		}
		groups[gi].RibbonCount = cnt
		groups[gi].CeilingState = ceil
	}

	matrix := buildReleaseTrainMatrix(nowISO, activeGroup, repoNodes, ribbons, memberByGroupRepo, groups)
	overlays := buildFleetOverlays(repoNodes)
	agentFleet := make([]AgentFleetOverlayEntry, 0, len(repoNodes))
	summary := FleetSummary{
		GroupsTotal:         len(groups),
		ReposTotal:          len(repoNodes),
		RibbonsTotal:        len(ribbons),
		OverallCeilingState: matrix.OverallCeilingState,
	}
	for _, n := range repoNodes {
		agentFleet = append(agentFleet, AgentFleetOverlayEntry{
			RepoID:           n.RepoID,
			Anchor:           n.Anchor,
			ActiveAgentCount: n.ActiveAgentCount,
			ActiveLeaseCount: n.ActiveLeaseCount,
			OpenTasksCount:   n.OpenTasksCount,
			BlockedTasks:     n.BlockedTasksCount,
			ValidationTier:   n.ValidationTier,
		})
		summary.ActiveAgentsTotal += n.ActiveAgentCount
		if n.ValidationTier == "verified_current" {
			summary.ReposWithVerifiedProofs++
		}
		if n.ValidationTier == "unobserved" {
			summary.ReposUnobserved++
		}
	}
	for _, r := range ribbons {
		switch r.ConvergenceState {
		case ConvergenceAligned:
			summary.AlignedRibbons++
		case ConvergenceDriftedBehind:
			summary.DriftedRibbons++
		case ConvergenceIncompatible:
			summary.IncompatibleRibbons++
		default:
			summary.UnverifiedRibbons++
		}
	}

	return FleetConstellationResponse{
		SchemaVersion:        FleetConstellationSchemaVersion,
		GeneratedAt:          nowISO,
		ReadOnly:             true,
		GrantsReadiness:      false,
		AtomicGlobalSnapshot: false,
		NonAtomicDisclosure:  NonAtomicFleetDisclosure,
		ParitySurface:        parity,
		RemoteViewReadOnly:   opts.RemoteViewReadOnly,
		SingleRepoScoped:     opts.SingleRepoScoped,
		ScopeDisclosure:      strings.TrimSpace(opts.ScopeDisclosure),
		ActiveGroupID:        activeGroup,
		Groups:               groups,
		Repos:                repoNodes,
		Ribbons:              ribbons,
		ReleaseTrainMatrix:   matrix,
		FleetOverlays:        overlays,
		AgentFleetOverlay:    agentFleet,
		Summary:              summary,
		ComputeMs:            math.Round(float64(time.Since(started).Microseconds())/10.0) / 100.0,
	}
}

func ComputeFleetBlastRadius(fleet FleetConstellationResponse, seedRepoID, seedContract, seedComponent string) (FleetBlastRadiusResponse, bool) {
	seedID := strings.TrimSpace(seedRepoID)
	contractFilter := strings.ToLower(strings.TrimSpace(seedContract))
	compFilter := strings.TrimSpace(seedComponent)

	repoByID := make(map[string]FleetRepoNode, len(fleet.Repos))
	for _, r := range fleet.Repos {
		repoByID[r.RepoID] = r
	}
	seedNode, ok := repoByID[seedID]
	if !ok {
		return FleetBlastRadiusResponse{}, false
	}

	consumersOf := map[string][]CrossRepoRibbon{}
	providersOf := map[string][]CrossRepoRibbon{}
	for _, rib := range fleet.Ribbons {
		if contractFilter != "" && !strings.Contains(strings.ToLower(rib.ContractName), contractFilter) {
			continue
		}
		if compFilter != "" && rib.BoundaryComponent != "" && rib.BoundaryComponent != compFilter {
			continue
		}
		consumersOf[rib.ToRepoID] = append(consumersOf[rib.ToRepoID], rib)
		providersOf[rib.FromRepoID] = append(providersOf[rib.FromRepoID], rib)
	}

	type queueItem struct {
		repoID string
		dist   int
	}
	hops := make([]FleetBlastRadiusHop, 0)
	worst := seedNode.ConvergenceCeiling

	visitedDown := map[string]bool{seedID: true}
	qDown := []queueItem{{repoID: seedID, dist: 0}}
	for len(qDown) > 0 {
		cur := qDown[0]
		qDown = qDown[1:]
		if cur.dist >= 4 {
			continue
		}
		for _, rib := range consumersOf[cur.repoID] {
			if visitedDown[rib.FromRepoID] {
				continue
			}
			visitedDown[rib.FromRepoID] = true
			targetNode := repoByID[rib.FromRepoID]
			hops = append(hops, FleetBlastRadiusHop{
				RepoID:            rib.FromRepoID,
				Direction:         "downstream_consumer",
				HopDistance:       cur.dist + 1,
				ViaContract:       rib.ContractName,
				ViaRibbonID:       rib.RibbonID,
				ConvergenceState:  rib.ConvergenceState,
				Anchor:            targetNode.Anchor,
				BoundaryComponent: rib.BoundaryComponent,
			})
			worst = MinConvergenceTier(worst, rib.ConvergenceState)
			qDown = append(qDown, queueItem{repoID: rib.FromRepoID, dist: cur.dist + 1})
		}
	}

	visitedUp := map[string]bool{seedID: true}
	for _, rib := range providersOf[seedID] {
		if visitedUp[rib.ToRepoID] {
			continue
		}
		visitedUp[rib.ToRepoID] = true
		targetNode := repoByID[rib.ToRepoID]
		hops = append(hops, FleetBlastRadiusHop{
			RepoID:            rib.ToRepoID,
			Direction:         "upstream_provider",
			HopDistance:       1,
			ViaContract:       rib.ContractName,
			ViaRibbonID:       rib.RibbonID,
			ConvergenceState:  rib.ConvergenceState,
			Anchor:            targetNode.Anchor,
			BoundaryComponent: rib.BoundaryComponent,
		})
		worst = MinConvergenceTier(worst, rib.ConvergenceState)
	}

	sort.Slice(hops, func(i, j int) bool {
		if hops[i].Direction != hops[j].Direction {
			return hops[i].Direction < hops[j].Direction
		}
		if hops[i].HopDistance != hops[j].HopDistance {
			return hops[i].HopDistance < hops[j].HopDistance
		}
		return hops[i].RepoID < hops[j].RepoID
	})

	return FleetBlastRadiusResponse{
		SchemaVersion:        FleetBlastRadiusSchemaVersion,
		GeneratedAt:          fleet.GeneratedAt,
		ReadOnly:             true,
		GrantsReadiness:      false,
		AtomicGlobalSnapshot: false,
		Disclosure:           NonAtomicFleetDisclosure,
		SeedRepoID:           seedID,
		SeedContract:         strings.TrimSpace(seedContract),
		SeedComponent:        compFilter,
		SeedAnchor:           seedNode.Anchor,
		AffectedRepos:        hops,
		TotalAffectedRepos:   len(hops),
		WorstConvergence:     worst,
	}, true
}

func buildReleaseTrainMatrix(
	nowISO string,
	groupID string,
	repos []FleetRepoNode,
	ribbons []CrossRepoRibbon,
	memberByGroupRepo map[string]GroupRepoMember,
	groups []FleetGroupView,
) ReleaseTrainMatrix {

	colMap := map[string]MatrixColumn{
		"release_anchor": {
			ColumnID:     "release_anchor",
			Label:        "Release Tag / Branch",
			Category:     "release_tag",
			CeilingState: ConvergenceAligned,
		},
		"validation_proof": {
			ColumnID:     "validation_proof",
			Label:        "Validation Proof",
			Category:     "rollout_stage",
			CeilingState: ConvergenceAligned,
		},
		"iac_posture": {
			ColumnID:     "iac_posture",
			Label:        "IaC & Deploy Drift",
			Category:     "iac_module",
			CeilingState: ConvergenceAligned,
		},
	}
	colOrder := []string{"release_anchor", "validation_proof", "iac_posture"}

	contractRibbons := map[string][]CrossRepoRibbon{}
	for _, r := range ribbons {
		cid := "contract:" + r.ContractName
		if _, exists := colMap[cid]; !exists {
			colMap[cid] = MatrixColumn{
				ColumnID:     cid,
				Label:        r.ContractName,
				Category:     "contract",
				CeilingState: ConvergenceAligned,
			}
			colOrder = append(colOrder, cid)
		}
		contractRibbons[cid] = append(contractRibbons[cid], r)
	}

	for _, g := range groups {
		for _, stage := range g.RolloutStages {
			st := strings.TrimSpace(stage)
			if st == "" {
				continue
			}
			cid := "stage:" + strings.ToLower(st)
			if _, exists := colMap[cid]; !exists {
				colMap[cid] = MatrixColumn{
					ColumnID:     cid,
					Label:        "Stage: " + st,
					Category:     "rollout_stage",
					CeilingState: ConvergenceAligned,
				}
				colOrder = append(colOrder, cid)
			}
		}
	}

	rows := make([]MatrixRow, 0, len(repos))
	overallCeiling := ConvergenceAligned
	if len(repos) == 0 {
		overallCeiling = ConvergenceUnobserved
	}

	for _, repo := range repos {
		cells := make([]MatrixCell, 0, len(colOrder))
		rowCeiling := ConvergenceAligned
		unobsCount := 0

		for _, cid := range colOrder {
			var cell MatrixCell
			switch {
			case cid == "release_anchor":
				label := repo.Anchor.Tag
				if label == "" {
					label = repo.Anchor.Branch
				}
				state := ConvergenceAligned
				unobs := false
				if repo.Anchor.CommitSHA == "" {
					state = ConvergenceUnobserved
					unobs = true
				}
				cell = MatrixCell{
					ColumnID:         cid,
					ConvergenceState: state,
					VersionOrTag:     label,
					Detail:           shortSHA(repo.Anchor.CommitSHA),
					Unobserved:       unobs,
				}
			case cid == "validation_proof":
				state := validationTierToConvergence(repo.ValidationTier)
				unobs := state == ConvergenceUnobserved
				denom := "unobserved"
				if repo.ApplicableVerified != nil && repo.ApplicableTotal != nil {
					denom = fmt.Sprintf("%d/%d", *repo.ApplicableVerified, *repo.ApplicableTotal)
				}
				cell = MatrixCell{
					ColumnID:         cid,
					ConvergenceState: state,
					VersionOrTag:     denom,
					Detail:           repo.ValidationTier,
					Unobserved:       unobs,
				}
			case cid == "iac_posture":
				state := ConvergenceUnobserved
				unobs := true
				detail := "unobserved"
				if repo.IaCLocationsCount != nil {
					unobs = false
					if repo.IaCDriftState == "drifted_behind" {
						state = ConvergenceDriftedBehind
					} else {
						state = ConvergenceAligned
					}
					detail = fmt.Sprintf("%d resources (%s)", *repo.IaCLocationsCount, repo.IaCDriftState)
				}
				cell = MatrixCell{
					ColumnID:         cid,
					ConvergenceState: state,
					VersionOrTag:     repo.IaCDriftState,
					Detail:           detail,
					Unobserved:       unobs,
				}
			case strings.HasPrefix(cid, "contract:"):
				rList := contractRibbons[cid]
				matched := false
				state := ConvergenceUnobserved
				ver := ""
				exp := ""
				provFile := ""
				provLine := 0
				bComp := ""
				detail := "not participating"
				for _, r := range rList {
					if r.FromRepoID == repo.RepoID || r.ToRepoID == repo.RepoID {
						if !matched {
							state = r.ConvergenceState
							matched = true
						} else {
							state = MinConvergenceTier(state, r.ConvergenceState)
						}
						if r.FromRepoID == repo.RepoID {
							ver = firstNonEmpty(r.LockedVersion, r.DeclaredConstraint, "consumer")
							exp = r.TargetHeadVersion
							bComp = r.BoundaryComponent
							if r.ConsumerProvenance != nil {
								provFile = r.ConsumerProvenance.File
								provLine = r.ConsumerProvenance.Line
							}
							detail = firstNonEmpty(r.DriftSummary, string(r.ConvergenceState))
						} else {
							ver = firstNonEmpty(r.TargetHeadVersion, "provider")
							if r.ProviderProvenance != nil {
								provFile = r.ProviderProvenance.File
								provLine = r.ProviderProvenance.Line
							}
							detail = "provider"
						}
					}
				}
				cell = MatrixCell{
					ColumnID:          cid,
					ConvergenceState:  state,
					VersionOrTag:      ver,
					ExpectedVersion:   exp,
					ProvenanceFile:    provFile,
					ProvenanceLine:    provLine,
					BoundaryComponent: bComp,
					Detail:            detail,
					Unobserved:        !matched || state == ConvergenceUnobserved,
				}
			default:

				stageName := strings.TrimPrefix(cid, "stage:")
				matchedStage := ""
				for _, gid := range repo.GroupIDs {
					if mem, ok := memberByGroupRepo[gid+"::"+repo.RepoID]; ok && strings.TrimSpace(mem.ReleaseStage) != "" {
						matchedStage = strings.TrimSpace(mem.ReleaseStage)
						break
					}
				}
				if matchedStage == "" {
					cell = MatrixCell{
						ColumnID:         cid,
						ConvergenceState: ConvergenceUnobserved,
						Detail:           "stage unobserved",
						Unobserved:       true,
					}
				} else if strings.EqualFold(matchedStage, stageName) {
					st := validationTierToConvergence(repo.ValidationTier)
					cell = MatrixCell{
						ColumnID:         cid,
						ConvergenceState: st,
						VersionOrTag:     matchedStage,
						Detail:           "current rollout stage",
						Unobserved:       st == ConvergenceUnobserved,
					}
				} else {
					cell = MatrixCell{
						ColumnID:         cid,
						ConvergenceState: ConvergenceUnverified,
						VersionOrTag:     matchedStage,
						Detail:           "at stage " + matchedStage,
						Unobserved:       false,
					}
				}
			}

			if cell.Unobserved {
				unobsCount++
			}

			if !(strings.HasPrefix(cid, "contract:") && cell.Detail == "not participating") {
				rowCeiling = MinConvergenceTier(rowCeiling, cell.ConvergenceState)
				col := colMap[cid]
				col.CeilingState = MinConvergenceTier(col.CeilingState, cell.ConvergenceState)
				colMap[cid] = col
			}
			cells = append(cells, cell)
		}

		overallCeiling = MinConvergenceTier(overallCeiling, rowCeiling)
		rows = append(rows, MatrixRow{
			RepoID:             repo.RepoID,
			Name:               repo.Name,
			Anchor:             repo.Anchor,
			RowCeilingState:    rowCeiling,
			UnobservedCount:    unobsCount,
			ApplicableVerified: cloneIntPtr(repo.ApplicableVerified),
			ApplicableTotal:    cloneIntPtr(repo.ApplicableTotal),
			Cells:              cells,
		})
	}

	cols := make([]MatrixColumn, 0, len(colOrder))
	for _, cid := range colOrder {
		cols = append(cols, colMap[cid])
	}

	return ReleaseTrainMatrix{
		SchemaVersion:        ConvergenceMatrixSchemaVersion,
		GeneratedAt:          nowISO,
		ReadOnly:             true,
		GrantsReadiness:      false,
		AtomicGlobalSnapshot: false,
		Disclosure:           NonAtomicFleetDisclosure,
		GroupID:              groupID,
		OverallCeilingState:  overallCeiling,
		Columns:              cols,
		Rows:                 rows,
	}
}

func buildFleetOverlays(repos []FleetRepoNode) []FleetOverlaySeries {
	mkFloat := func(v float64) *float64 {
		c := math.Round(v*1000.0) / 1000.0
		return &c
	}

	overlays := []FleetOverlaySeries{
		{
			OverlayID:       "validation_readiness",
			Label:           "Validation / CI Readiness",
			Description:     "Candidate-bound Decapod proof denominator ratio (null when unobserved; never fabricates 0% or 100%).",
			NullNeverZero:   true,
			GrantsReadiness: false,
		},
		{
			OverlayID:       "iac_deploy_drift",
			Label:           "IaC & Deploy Drift",
			Description:     "Committed IaC vs live runtime commit alignment (null when unobserved).",
			NullNeverZero:   true,
			GrantsReadiness: false,
		},
		{
			OverlayID:       "runtime_alert_heat",
			Label:           "Runtime / Alert Heat",
			Description:     "Active runtime error/SLO/critical alert signal count (null when unobserved).",
			NullNeverZero:   true,
			GrantsReadiness: false,
		},
		{
			OverlayID:       "secret_cbom_hygiene",
			Label:           "Secret-Rotation & CBOM Hygiene",
			Description:     "Weak cryptographic algorithm & TLS findings count (metadata-only; zero secret values; null when unobserved).",
			NullNeverZero:   true,
			GrantsReadiness: false,
		},
		{
			OverlayID:       "blind_spot_null_never_zero",
			Label:           "Blind-Spot Overlay (null_never_zero)",
			Description:     "Explicit count of unobserved telemetry/proof/anchor dimensions per repository.",
			NullNeverZero:   true,
			GrantsReadiness: false,
		},
	}

	for _, repo := range repos {

		if repo.ApplicableVerified != nil && repo.ApplicableTotal != nil && *repo.ApplicableTotal > 0 {
			ratio := float64(*repo.ApplicableVerified) / float64(*repo.ApplicableTotal)
			st := "observed"
			if repo.ValidationTier == "stale_behind_head" {
				st = "stale"
			} else if repo.ValidationTier == "failed" || repo.ValidationTier == "contradicted" {
				st = "degraded"
			}
			overlays[0].ObservedCount++
			overlays[0].Values = append(overlays[0].Values, FleetOverlayValue{
				RepoID:      repo.RepoID,
				Value:       mkFloat(ratio),
				Status:      st,
				Label:       fmt.Sprintf("%d/%d (%s)", *repo.ApplicableVerified, *repo.ApplicableTotal, repo.ValidationTier),
				Denominator: fmt.Sprintf("%d/%d", *repo.ApplicableVerified, *repo.ApplicableTotal),
			})
		} else {
			overlays[0].UnobservedCount++
			overlays[0].Values = append(overlays[0].Values, FleetOverlayValue{
				RepoID: repo.RepoID,
				Value:  nil,
				Status: "unobserved",
				Label:  "unobserved",
			})
		}

		if repo.IaCLocationsCount != nil {
			val := 0.0
			st := "observed"
			if repo.IaCDriftState == "drifted_behind" {
				val = 1.0
				st = "stale"
			}
			overlays[1].ObservedCount++
			overlays[1].Values = append(overlays[1].Values, FleetOverlayValue{
				RepoID: repo.RepoID,
				Value:  mkFloat(val),
				Status: st,
				Label:  fmt.Sprintf("%s (%d IaC)", repo.IaCDriftState, *repo.IaCLocationsCount),
			})
		} else {
			overlays[1].UnobservedCount++
			overlays[1].Values = append(overlays[1].Values, FleetOverlayValue{
				RepoID: repo.RepoID,
				Value:  nil,
				Status: "unobserved",
				Label:  "unobserved",
			})
		}

		if repo.RuntimeAlertCount != nil {
			st := "observed"
			if *repo.RuntimeAlertCount > 0 {
				st = "degraded"
			}
			overlays[2].ObservedCount++
			overlays[2].Values = append(overlays[2].Values, FleetOverlayValue{
				RepoID: repo.RepoID,
				Value:  mkFloat(float64(*repo.RuntimeAlertCount)),
				Status: st,
				Label:  fmt.Sprintf("%d alerts", *repo.RuntimeAlertCount),
			})
		} else {
			overlays[2].UnobservedCount++
			overlays[2].Values = append(overlays[2].Values, FleetOverlayValue{
				RepoID: repo.RepoID,
				Value:  nil,
				Status: "unobserved",
				Label:  "unobserved",
			})
		}

		if repo.CBOMWeakCount != nil {
			st := "observed"
			if *repo.CBOMWeakCount > 0 {
				st = "degraded"
			}
			overlays[3].ObservedCount++
			overlays[3].Values = append(overlays[3].Values, FleetOverlayValue{
				RepoID: repo.RepoID,
				Value:  mkFloat(float64(*repo.CBOMWeakCount)),
				Status: st,
				Label:  fmt.Sprintf("%d weak crypto", *repo.CBOMWeakCount),
			})
		} else {
			overlays[3].UnobservedCount++
			overlays[3].Values = append(overlays[3].Values, FleetOverlayValue{
				RepoID: repo.RepoID,
				Value:  nil,
				Status: "unobserved",
				Label:  "unobserved",
			})
		}

		overlays[4].ObservedCount++
		bsStatus := "observed"
		if repo.BlindSpotCount > 0 {
			bsStatus = "degraded"
		}
		overlays[4].Values = append(overlays[4].Values, FleetOverlayValue{
			RepoID: repo.RepoID,
			Value:  mkFloat(float64(repo.BlindSpotCount)),
			Status: bsStatus,
			Label:  fmt.Sprintf("%d blind spots", repo.BlindSpotCount),
		})
	}
	return overlays
}

func validationTierToConvergence(tier string) ConvergenceState {
	switch strings.ToLower(strings.TrimSpace(tier)) {
	case "verified_current":
		return ConvergenceAligned
	case "stale_behind_head":
		return ConvergenceDriftedBehind
	case "failed", "contradicted":
		return ConvergenceIncompatible
	case "unobserved", "":
		return ConvergenceUnobserved
	default:
		return ConvergenceUnverified
	}
}

func classifyDeclaredEdgeConvergence(edge GroupContractEdge, fromNode, toNode *FleetRepoNode) ConvergenceState {
	locked := strings.TrimSpace(edge.LockedVersion)
	expected := strings.TrimSpace(edge.ExpectedVersion)
	if expected == "" && toNode != nil {
		expected = strings.TrimSpace(toNode.Anchor.Tag)
	}
	if locked == "" && expected == "" {
		if fromNode != nil && toNode != nil && fromNode.Anchor.CommitSHA != "" && toNode.Anchor.CommitSHA != "" {
			return ConvergenceUnverified
		}
		return ConvergenceUnobserved
	}
	if locked == "" || expected == "" {
		return ConvergenceUnverified
	}
	if strings.EqualFold(locked, expected) {
		return ConvergenceAligned
	}
	if majorVersion(locked) != "" && majorVersion(expected) != "" && majorVersion(locked) != majorVersion(expected) {
		return ConvergenceIncompatible
	}
	return ConvergenceDriftedBehind
}

func classifyFusionEdgeConvergence(fe manifold.FusionEdge) ConvergenceState {
	if !fe.VersionDrift {
		if fe.LockedVersion == "" && fe.TargetHeadVersion == "" && fe.Kind != "verified_sql_rpc" {
			return ConvergenceUnverified
		}
		return ConvergenceAligned
	}
	if majorVersion(fe.LockedVersion) != "" && majorVersion(fe.TargetHeadVersion) != "" &&
		majorVersion(fe.LockedVersion) != majorVersion(fe.TargetHeadVersion) {
		return ConvergenceIncompatible
	}
	return ConvergenceDriftedBehind
}

func majorVersion(v string) string {
	s := strings.TrimPrefix(strings.TrimSpace(v), "v")
	if s == "" {
		return ""
	}
	dot := strings.IndexByte(s, '.')
	if dot <= 0 {
		return ""
	}
	maj := s[:dot]
	for _, r := range maj {
		if r < '0' || r > '9' {
			return ""
		}
	}
	return maj
}

func describeRibbonDrift(state ConvergenceState, contract, locked, expected string) string {
	switch state {
	case ConvergenceAligned:
		if locked != "" {
			return fmt.Sprintf("%s aligned at %s", contract, locked)
		}
		return contract + " aligned"
	case ConvergenceIncompatible:
		return fmt.Sprintf("%s major version mismatch (locked %s vs target %s)", contract, locked, expected)
	case ConvergenceDriftedBehind:
		return fmt.Sprintf("%s drifted behind target (locked %s vs target %s)", contract, locked, expected)
	case ConvergenceUnobserved:
		return contract + " version provenance unobserved"
	default:
		return contract + " contract edge unverified"
	}
}

func stableRibbonID(parts ...string) string {
	h := sha256.Sum256([]byte(strings.Join(parts, "|")))
	return "rib_" + hex.EncodeToString(h[:8])
}

func shortSHA(sha string) string {
	s := strings.TrimSpace(sha)
	if len(s) > 8 {
		return s[:8]
	}
	return s
}

func cloneIntPtr(p *int) *int {
	if p == nil {
		return nil
	}
	v := *p
	return &v
}

func appendUniqueStr(slice []string, item string) []string {
	for _, s := range slice {
		if s == item {
			return slice
		}
	}
	return append(slice, item)
}

func firstNonEmpty(vals ...string) string {
	for _, v := range vals {
		if t := strings.TrimSpace(v); t != "" {
			return t
		}
	}
	return ""
}
