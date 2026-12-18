package server

import (
	"context"
	"net/http"
	"regexp"
	"strings"

	"github.com/DecapodLabs/darkmatter/internal/constellation"
	"github.com/DecapodLabs/darkmatter/internal/manifold"
	"github.com/DecapodLabs/darkmatter/internal/sdlc"
	"github.com/DecapodLabs/darkmatter/internal/snapshot"
)

var safeConstellationGroupRe = regexp.MustCompile(`^[a-zA-Z0-9._:-]{1,128}$`)

func isFleetConstellationQuery(r *http.Request) bool {
	if r == nil {
		return false
	}
	q := r.URL.Query()
	scope := strings.ToLower(strings.TrimSpace(q.Get("scope")))
	mode := strings.ToLower(strings.TrimSpace(q.Get("mode")))
	if scope == "company" || scope == "fleet" || scope == "group" ||
		mode == "company" || mode == "fleet" || mode == "group" {
		return true
	}
	if strings.TrimSpace(q.Get("group")) != "" || strings.TrimSpace(q.Get("repos")) != "" {
		return true
	}
	return false
}

func serveFleetConstellation(
	w http.ResponseWriter,
	r *http.Request,
	provider SnapshotProvider,
	sdlcHost *sdlc.Host,
	groupManifestPath string,
	remoteViewActive bool,
	remotePrincipal RemoteViewPrincipal,
) {
	fleet, status, code, msg := buildFleetConstellationForRequest(
		r, provider, sdlcHost, groupManifestPath, remoteViewActive, remotePrincipal,
	)
	if status != http.StatusOK {
		writeJSONError(w, status, code, msg)
		return
	}
	writeJSON(w, http.StatusOK, fleet)
}

func serveConvergenceMatrix(
	w http.ResponseWriter,
	r *http.Request,
	provider SnapshotProvider,
	sdlcHost *sdlc.Host,
	groupManifestPath string,
	remoteViewActive bool,
	remotePrincipal RemoteViewPrincipal,
) {
	fleet, status, code, msg := buildFleetConstellationForRequest(
		r, provider, sdlcHost, groupManifestPath, remoteViewActive, remotePrincipal,
	)
	if status != http.StatusOK {
		writeJSONError(w, status, code, msg)
		return
	}
	writeJSON(w, http.StatusOK, fleet.ReleaseTrainMatrix)
}

func serveFleetBlastRadius(
	w http.ResponseWriter,
	r *http.Request,
	provider SnapshotProvider,
	sdlcHost *sdlc.Host,
	groupManifestPath string,
	remoteViewActive bool,
	remotePrincipal RemoteViewPrincipal,
) {
	q := r.URL.Query()
	seedRepo := strings.TrimSpace(q.Get("repo"))
	seedContract := strings.TrimSpace(q.Get("contract"))
	seedComponent := strings.TrimSpace(q.Get("component"))
	if seedComponent != "" && !manifold.ValidateComponentParam(seedComponent) {
		writeJSONError(w, http.StatusBadRequest, "invalid_component", "Invalid component identifier.")
		return
	}
	if seedContract != "" && len(seedContract) > 160 {
		writeJSONError(w, http.StatusBadRequest, "invalid_contract", "Contract identifier exceeds length ceiling.")
		return
	}

	fleet, status, code, msg := buildFleetConstellationForRequest(
		r, provider, sdlcHost, groupManifestPath, remoteViewActive, remotePrincipal,
	)
	if status != http.StatusOK {
		writeJSONError(w, status, code, msg)
		return
	}

	if seedRepo == "" || isDefaultRepository(seedRepo) {
		if len(fleet.Repos) == 0 {
			writeJSONError(w, http.StatusNotFound, "repository_not_found", "No authorized repositories available for fleet blast radius.")
			return
		}
		seedRepo = fleet.Repos[0].RepoID
	}

	resp, found := constellation.ComputeFleetBlastRadius(fleet, seedRepo, seedContract, seedComponent)
	if !found {
		writeJSONError(w, http.StatusNotFound, "repository_not_found", "Seed repository was not found in authorized constellation scope.")
		return
	}
	writeJSON(w, http.StatusOK, resp)
}

func buildFleetConstellationForRequest(
	r *http.Request,
	provider SnapshotProvider,
	sdlcHost *sdlc.Host,
	groupManifestPath string,
	remoteViewActive bool,
	remotePrincipal RemoteViewPrincipal,
) (constellation.FleetConstellationResponse, int, string, string) {
	q := r.URL.Query()
	groupFilter := strings.TrimSpace(q.Get("group"))
	if groupFilter != "" && !safeConstellationGroupRe.MatchString(groupFilter) {
		return constellation.FleetConstellationResponse{}, http.StatusBadRequest, "invalid_group_id", "Invalid repository group identifier."
	}

	var requestedRepos map[string]bool
	if rawRepos := strings.TrimSpace(q.Get("repos")); rawRepos != "" {
		requestedRepos = map[string]bool{}
		for part := range strings.SplitSeq(rawRepos, ",") {
			id := strings.TrimSpace(part)
			if id == "" {
				continue
			}
			if !safeRepoIDPattern.MatchString(id) {
				return constellation.FleetConstellationResponse{}, http.StatusBadRequest, "invalid_repository_id", "Invalid repository identifier in repos parameter."
			}
			if remoteViewActive && !remotePrincipal.AllowsRepo(id) {
				return constellation.FleetConstellationResponse{}, http.StatusForbidden, "repository_forbidden", "Requested repository is outside this token's authorized scope."
			}
			requestedRepos[id] = true
		}
	}

	singleRepoScoped := remoteViewActive && len(remotePrincipal.AllowedRepos) == 1
	scopeDisclosure := ""
	if singleRepoScoped {
		scopeDisclosure = "Remote view token is locked to 1 authorized repository; cross-repo constellation peers outside token scope are excluded."
	}

	var allowedSet map[string]struct{}
	if remoteViewActive {
		allowedSet = make(map[string]struct{}, len(remotePrincipal.AllowedRepos))
		for _, id := range remotePrincipal.AllowedRepos {
			allowedSet[id] = struct{}{}
		}
	}

	if provider != nil && provider.Mode() == "fixture" {
		return buildFixtureFleetConstellation(groupFilter, requestedRepos, remoteViewActive, singleRepoScoped, allowedSet, scopeDisclosure)
	}

	summaries, _ := collectRepositorySummaries(r.Context(), provider)
	summaryByID := make(map[string]snapshot.RepositorySummary, len(summaries))
	for _, s := range summaries {
		summaryByID[s.ID] = s
	}

	var repoTargets []manifold.AssemblyRepoTarget
	if mr, ok := provider.(ManifoldRepoResolver); ok {
		repoTargets = mr.ListRepoRoots()
	}

	var manifestPtr *constellation.GroupManifest
	if strings.TrimSpace(groupManifestPath) != "" {
		if loaded, err := constellation.LoadGroupManifestFile(groupManifestPath); err == nil {
			if remoteViewActive {
				filtered := constellation.FilterGroupManifestByAllowedRepos(loaded, allowedSet)
				manifestPtr = &filtered
			} else {
				manifestPtr = &loaded
			}
		}
	} else {
		for _, rt := range repoTargets {
			if discovered, found, err := constellation.DiscoverRepoGroupManifest(rt.RepoRoot); err == nil && found {
				if remoteViewActive {
					filtered := constellation.FilterGroupManifestByAllowedRepos(discovered, allowedSet)
					manifestPtr = &filtered
				} else {
					manifestPtr = &discovered
				}
				break
			}
		}
	}

	if remoteViewActive && groupFilter != "" {
		groupAuthorized := false
		if manifestPtr != nil {
			for _, g := range manifestPtr.Groups {
				if g.ID == groupFilter && len(g.Members) > 0 {
					groupAuthorized = true
					break
				}
			}
		}
		if !groupAuthorized {
			return constellation.FleetConstellationResponse{}, http.StatusForbidden, "repository_forbidden", "Requested group is outside this token's authorized repository scope."
		}
	}

	inputs := make([]constellation.RepoObservationInput, 0, max(len(repoTargets), len(summaries)))
	seen := make(map[string]bool)

	addRepoInput := func(repoID, repoRoot string, sum *snapshot.RepositorySummary) {
		id := strings.TrimSpace(repoID)
		if id == "" || seen[id] {
			return
		}
		if remoteViewActive && !remotePrincipal.AllowsRepo(id) {
			return
		}
		if len(requestedRepos) > 0 && !requestedRepos[id] {
			return
		}
		seen[id] = true

		name := id
		orgID := "workspace"
		if sum != nil && strings.TrimSpace(sum.Name) != "" {
			name = sum.Name
		}
		if remoteViewActive && strings.TrimSpace(remotePrincipal.OrgID) != "" {
			orgID = remotePrincipal.OrgID
		}

		anchor := sdlc.Anchor{RepoID: id}
		var sdlcObs *sdlc.AggregatedObservation
		if strings.TrimSpace(repoRoot) != "" {
			anchor = sdlc.ResolveAnchor(r.Context(), sdlc.RepoTarget{RepoID: id, RepoRoot: repoRoot})
			if sdlcHost != nil {
				if agg, err := sdlcHost.Observe(r.Context(), sdlc.ObserveRequest{
					RepoID:   id,
					RepoRoot: repoRoot,
				}); err == nil {
					aggCopy := agg
					sdlcObs = &aggCopy
				}
			}
		}

		var appVer, appTot *int
		valTier := ""
		if sum != nil {
			if sum.ProofsApplicableCount > 0 {
				ver := sum.ProofsCurrentVerifiedCount
				tot := sum.ProofsApplicableCount
				appVer = &ver
				appTot = &tot
			} else if sum.TasksVerifiedDone > 0 || sum.TasksClaimedDone > 0 || sum.ProofsFailedCount > 0 {
				ver := sum.TasksVerifiedDone
				tot := sum.TasksVerifiedDone + sum.TasksClaimedDone + sum.ProofsFailedCount
				if tot > 0 {
					appVer = &ver
					appTot = &tot
				}
			}
		}
		if sdlcObs != nil && (sdlcObs.Summary.ExactHeadReceipts > 0 || sdlcObs.Summary.StaleBehindHeadCount > 0) {
			if sdlcObs.Summary.ExactHeadReceipts > 0 {
				valTier = "verified_current"
			} else {
				valTier = "stale_behind_head"
			}
		}

		paritySource := "local_zero_egress"
		if remoteViewActive {
			paritySource = "hosted_cloud"
		}

		inputs = append(inputs, constellation.RepoObservationInput{
			RepoID:             id,
			Name:               name,
			OrgID:              orgID,
			RepoRoot:           repoRoot,
			Summary:            sum,
			Anchor:             anchor,
			SDLCObs:            sdlcObs,
			ParitySource:       paritySource,
			ApplicableVerified: appVer,
			ApplicableTotal:    appTot,
			ValidationTier:     valTier,
		})
	}

	for _, rt := range repoTargets {
		var sumPtr *snapshot.RepositorySummary
		if s, ok := summaryByID[rt.ID]; ok {
			sCopy := s
			sumPtr = &sCopy
		}
		addRepoInput(rt.ID, rt.RepoRoot, sumPtr)
	}
	for _, s := range summaries {
		sCopy := s
		addRepoInput(s.ID, "", &sCopy)
	}

	paritySurface := "local_zero_egress"
	if remoteViewActive {
		paritySurface = "hosted_cloud"
	}

	resp := constellation.BuildFleetConstellation(r.Context(), constellation.BuildOptions{
		Repos:              inputs,
		Manifest:           manifestPtr,
		GroupFilter:        groupFilter,
		ParitySurface:      paritySurface,
		RemoteViewReadOnly: remoteViewActive,
		SingleRepoScoped:   singleRepoScoped,
		ScopeDisclosure:    scopeDisclosure,
	})
	return resp, http.StatusOK, "", ""
}

func buildFixtureFleetConstellation(
	groupFilter string,
	requestedRepos map[string]bool,
	remoteViewActive bool,
	singleRepoScoped bool,
	allowedSet map[string]struct{},
	scopeDisclosure string,
) (constellation.FleetConstellationResponse, int, string, string) {
	intPtr := func(v int) *int { return &v }
	manifest := constellation.GroupManifest{
		SchemaVersion: constellation.FederationGroupSchemaVersion,
		Company:       "Fixture Engineering Stack",
		OrgID:         "fixture-org",
		Groups: []constellation.GroupDefinition{
			{
				ID:            "core-platform",
				Name:          "Core Governance & Control Plane",
				Kind:          "platform",
				OrgID:         "fixture-org",
				ReleaseTrain:  "train-2026.12",
				RolloutStages: []string{"canary", "staging", "prod"},
				Members: []constellation.GroupRepoMember{
					{RepoID: "default", Name: "darkmatter", Role: "surface", TargetTag: "v5.2.0", ReleaseStage: "prod"},
					{RepoID: "control-kernel", Name: "control-kernel", Role: "kernel", TargetTag: "v0.193.0", ReleaseStage: "prod"},
					{RepoID: "edge-gateway", Name: "edge-gateway", Role: "control_plane", TargetTag: "v1.4.2", ReleaseStage: "staging"},
				},
				ContractEdges: []constellation.GroupContractEdge{
					{
						FromRepoID:         "default",
						ToRepoID:           "control-kernel",
						Kind:               "contract",
						ContractName:       "governance.receipt.v1",
						DeclaredConstraint: "^0.193.0",
						LockedVersion:      "v0.193.0",
						ExpectedVersion:    "v0.193.0",
						BoundaryComponent:  "internal/server",
						ProvenanceFile:     ".decapod/config.toml",
						ProvenanceLine:     1,
					},
					{
						FromRepoID:         "edge-gateway",
						ToRepoID:           "control-kernel",
						Kind:               "artifact",
						ContractName:       "projection.bundle.v1",
						DeclaredConstraint: "^0.193.0",
						LockedVersion:      "v0.191.0",
						ExpectedVersion:    "v0.193.0",
						BoundaryComponent:  "internal/gateway",
						ProvenanceFile:     "go.mod",
						ProvenanceLine:     12,
					},
				},
			},
		},
	}

	allRepos := []constellation.RepoObservationInput{
		{
			RepoID: "default",
			Name:   "darkmatter",
			OrgID:  "fixture-org",
			Anchor: sdlc.Anchor{
				RepoID:    "default",
				CommitSHA: "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa",
				HashAlg:   "sha1",
				Branch:    "main",
				Tag:       "v5.2.0",
			},
			ParitySource:       "fixture",
			ApplicableVerified: intPtr(6),
			ApplicableTotal:    intPtr(6),
			ValidationTier:     "verified_current",
			ActiveAgents:       1,
			ActiveLeases:       1,
			OpenTasks:          2,
			Freshness:          "fixture",
			SDLCObs: &sdlc.AggregatedObservation{
				IaCLocations:       []sdlc.IaCLocation{{ID: "iac_1", Kind: "github_actions", Path: ".github/workflows/ci.yml", ComponentID: ".github/workflows"}},
				RuntimeDeployments: []sdlc.RuntimeDeployment{{ID: "rt_1", Name: "observatory", CommitSHA: "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa", State: "running"}},
			},
		},
		{
			RepoID: "control-kernel",
			Name:   "control-kernel",
			OrgID:  "fixture-org",
			Anchor: sdlc.Anchor{
				RepoID:    "control-kernel",
				CommitSHA: "bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb",
				HashAlg:   "sha1",
				Branch:    "main",
				Tag:       "v0.193.0",
			},
			ParitySource:       "fixture",
			ApplicableVerified: intPtr(12),
			ApplicableTotal:    intPtr(12),
			ValidationTier:     "verified_current",
			ActiveAgents:       2,
			ActiveLeases:       2,
			OpenTasks:          3,
			Freshness:          "fixture",
			SDLCObs: &sdlc.AggregatedObservation{
				IaCLocations: []sdlc.IaCLocation{{ID: "iac_k1", Kind: "terraform", Path: "infra/kernel.tf", ComponentID: "infra"}},
			},
		},
		{
			RepoID: "edge-gateway",
			Name:   "edge-gateway",
			OrgID:  "fixture-org",
			Anchor: sdlc.Anchor{
				RepoID:    "edge-gateway",
				CommitSHA: "cccccccccccccccccccccccccccccccccccccccc",
				HashAlg:   "sha1",
				Branch:    "release/1.4",
				Tag:       "v1.4.2",
			},
			ParitySource:       "fixture",
			ApplicableVerified: nil,
			ApplicableTotal:    nil,
			ValidationTier:     "unobserved",
			ActiveAgents:       1,
			ActiveLeases:       1,
			OpenTasks:          4,
			BlockedTasks:       1,
			Freshness:          "stale",
		},
	}

	filteredRepos := make([]constellation.RepoObservationInput, 0, len(allRepos))
	for _, r := range allRepos {
		if remoteViewActive {
			if _, ok := allowedSet[r.RepoID]; !ok {
				continue
			}
		}
		if len(requestedRepos) > 0 && !requestedRepos[r.RepoID] {
			continue
		}
		filteredRepos = append(filteredRepos, r)
	}
	if remoteViewActive {
		manifest = constellation.FilterGroupManifestByAllowedRepos(manifest, allowedSet)
		if groupFilter != "" && len(manifest.Groups) == 0 {
			return constellation.FleetConstellationResponse{}, http.StatusForbidden, "repository_forbidden", "Requested group is outside this token's authorized repository scope."
		}
	}

	resp := constellation.BuildFleetConstellation(context.Background(), constellation.BuildOptions{
		Repos:              filteredRepos,
		Manifest:           &manifest,
		GroupFilter:        groupFilter,
		ParitySurface:      "fixture",
		RemoteViewReadOnly: remoteViewActive,
		SingleRepoScoped:   singleRepoScoped,
		ScopeDisclosure:    scopeDisclosure,
	})
	return resp, http.StatusOK, "", ""
}
