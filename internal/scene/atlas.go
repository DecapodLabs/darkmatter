package scene

import (
	"fmt"
	"sort"
	"strings"
	"time"
)

const AtlasSchemaVersion = "darkmatter.agent_atlas.v1"

type AtlasScopeKind string

const (
	AtlasScopeRepository    AtlasScopeKind = "repository"
	AtlasScopeTask          AtlasScopeKind = "task"
	AtlasScopeAgent         AtlasScopeKind = "agent"
	AtlasScopeWorkspace     AtlasScopeKind = "workspace"
	AtlasScopeProspectivePR AtlasScopeKind = "prospective_pr"
)

func ParseAtlasScopeKind(raw string) (AtlasScopeKind, bool) {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "", "repository", "repo":
		return AtlasScopeRepository, true
	case "task":
		return AtlasScopeTask, true
	case "agent", "actor":
		return AtlasScopeAgent, true
	case "workspace", "worktree":
		return AtlasScopeWorkspace, true
	case "prospective_pr", "pr":
		return AtlasScopeProspectivePR, true
	default:
		return "", false
	}
}

type AtlasOptions struct {
	Scope              AtlasScopeKind
	ScopeID            string
	RetainIntentRefs   []string
	RetainEvidenceRefs []string
	Now                time.Time
}

type AtlasScopeSelection struct {
	Kind                 AtlasScopeKind `json:"kind"`
	ScopeID              string         `json:"scope_id,omitempty"`
	Label                string         `json:"label"`
	Matched              bool           `json:"matched"`
	RetainedIntentRefs   []string       `json:"retained_intent_refs"`
	RetainedEvidenceRefs []string       `json:"retained_evidence_refs"`
}

type AtlasScopeOption struct {
	ID         string `json:"id"`
	Label      string `json:"label"`
	Detail     string `json:"detail,omitempty"`
	StateClass string `json:"state_class,omitempty"`
}

type AtlasAvailableScopes struct {
	Tasks          []AtlasScopeOption `json:"tasks"`
	Agents         []AtlasScopeOption `json:"agents"`
	Workspaces     []AtlasScopeOption `json:"workspaces"`
	ProspectivePRs []AtlasScopeOption `json:"prospective_prs"`
}

type AtlasSourceProvenance struct {
	Mode            string        `json:"mode"`
	RepoScope       string        `json:"repo_scope"`
	TenantScope     string        `json:"tenant_scope,omitempty"`
	RepositoryName  string        `json:"repository_name"`
	Branch          string        `json:"branch,omitempty"`
	ObservedHeadSHA string        `json:"observed_head_sha,omitempty"`
	SnapshotID      string        `json:"snapshot_id,omitempty"`
	Freshness       CoverageState `json:"freshness"`
	ObservedAt      string        `json:"observed_at"`
	Notice          string        `json:"notice,omitempty"`
}

type AtlasSummary struct {
	TotalLanes               int  `json:"total_lanes"`
	AdmittedExclusiveLanes   int  `json:"admitted_exclusive_lanes"`
	ActiveWorktrees          int  `json:"active_worktrees"`
	ConcurrentAgents         int  `json:"concurrent_agents"`
	ConcurrentComponents     int  `json:"concurrent_components"`
	CustodyConflicts         int  `json:"custody_conflicts"`
	AdvisoryOverlaps         int  `json:"advisory_overlaps"`
	CleanSharedDependencies  int  `json:"clean_shared_dependencies"`
	OutdatedSessions         int  `json:"outdated_sessions"`
	AbandonedWorktrees       int  `json:"abandoned_worktrees"`
	DuplicateClaims          int  `json:"duplicate_claims"`
	ResourceContentions      int  `json:"resource_contentions"`
	HandoffEdges             int  `json:"handoff_edges"`
	ConsultationEdges        int  `json:"consultation_edges"`
	ConvergenceBlockers      int  `json:"convergence_blockers"`
	EvidenceReadyLanes       int  `json:"evidence_ready_lanes"`
	EvidenceIncompleteLanes  int  `json:"evidence_incomplete_lanes"`
	ProductivityInferred     bool `json:"productivity_inferred"`
}

type AtlasSurfaceClaim struct {
	ComponentID            string        `json:"component_id"`
	Label                  string        `json:"label"`
	Basis                  string        `json:"basis"`
	GrantsExclusiveCustody bool          `json:"grants_exclusive_custody"`
	Provenance             ProvenanceRef `json:"provenance"`
}

type AtlasParticipant struct {
	ActorID                string        `json:"actor_id"`
	Role                   string        `json:"role"`
	ClaimType              string        `json:"claim_type,omitempty"`
	GrantsExclusiveCustody bool          `json:"grants_exclusive_custody"`
	RecordedAt             string        `json:"recorded_at,omitempty"`
	Provenance             ProvenanceRef `json:"provenance"`
}

type AtlasAdmissionEffect struct {
	RecordID               string         `json:"record_id"`
	Kind                   string         `json:"kind"`
	Status                 string         `json:"status"`
	Actor                  string         `json:"actor,omitempty"`
	ResourceID             string         `json:"resource_id,omitempty"`
	CandidateSHA           string         `json:"candidate_sha,omitempty"`
	RecordedAt             string         `json:"recorded_at,omitempty"`
	Authority              AuthorityClass `json:"authority"`
	GrantsDeliveryProof    bool           `json:"grants_delivery_proof"`
	Provenance             ProvenanceRef  `json:"provenance"`
}

type AtlasEvidenceReadiness struct {
	Status          string   `json:"status"`
	VerifiedCount   int      `json:"verified_count"`
	StaleCount      int      `json:"stale_count"`
	FailedCount     int      `json:"failed_count"`
	MissingCount    int      `json:"missing_count"`
	CandidateSHA    string   `json:"candidate_sha,omitempty"`
	MatchesHeadSHA  *bool    `json:"matches_head_sha,omitempty"`
	ProofRefs       []string `json:"proof_refs"`
	Disclosure      string   `json:"disclosure"`
}

type AtlasWorktreeLane struct {
	LaneID                 string                 `json:"lane_id"`
	RecordKind             string                 `json:"record_kind"`
	RepoScope              string                 `json:"repo_scope"`
	WorkspaceID            string                 `json:"workspace_id,omitempty"`
	WorktreeID             string                 `json:"worktree_id,omitempty"`
	Branch                 string                 `json:"branch,omitempty"`
	ActorID                string                 `json:"actor_id,omitempty"`
	ActorTrustLevel        string                 `json:"actor_trust_level,omitempty"`
	ActorStatus            string                 `json:"actor_status,omitempty"`
	TaskID                 string                 `json:"task_id,omitempty"`
	TaskCanonicalID        string                 `json:"task_canonical_id,omitempty"`
	TaskTitle              string                 `json:"task_title,omitempty"`
	TaskStatus             string                 `json:"task_status,omitempty"`
	ActiveObjective        string                 `json:"active_objective,omitempty"`
	IntentAnchor           string                 `json:"intent_anchor,omitempty"`
	LeaseGeneration        *int64                 `json:"lease_generation,omitempty"`
	TaskLeaseGeneration    *int64                 `json:"task_lease_generation,omitempty"`
	LeaseLifecycle         string                 `json:"lease_lifecycle,omitempty"`
	LeaseExpiresAt         string                 `json:"lease_expires_at,omitempty"`
	CustodyState           string                 `json:"custody_state"`
	GrantsExclusiveCustody bool                   `json:"grants_exclusive_custody"`
	StateClass             string                 `json:"state_class"`
	OwnedSurfaces          []AtlasSurfaceClaim    `json:"owned_surfaces"`
	SecondaryParticipants  []AtlasParticipant     `json:"secondary_participants"`
	AdmissionEffects       []AtlasAdmissionEffect `json:"admission_effects"`
	EvidenceReadiness      AtlasEvidenceReadiness `json:"evidence_readiness"`
	HygieneMarkers         []string               `json:"hygiene_markers"`
	Provenance             ProvenanceRef          `json:"provenance"`
	Freshness              CoverageState          `json:"freshness"`
	SourceRevision         string                 `json:"source_revision,omitempty"`
	ObservedAt             string                 `json:"observed_at"`
	UpdatedAt              string                 `json:"updated_at,omitempty"`
	Uncertainty            []string               `json:"uncertainty,omitempty"`
}

type AtlasComponentOccupant struct {
	LaneID                 string `json:"lane_id"`
	ActorID                string `json:"actor_id,omitempty"`
	WorkspaceID            string `json:"workspace_id,omitempty"`
	Branch                 string `json:"branch,omitempty"`
	TaskID                 string `json:"task_id,omitempty"`
	LeaseGeneration        *int64 `json:"lease_generation,omitempty"`
	CustodyState           string `json:"custody_state"`
	GrantsExclusiveCustody bool   `json:"grants_exclusive_custody"`
	Basis                  string `json:"basis"`
	StateClass             string `json:"state_class"`
}

type AtlasComponentSurface struct {
	ComponentID           string                   `json:"component_id"`
	Label                 string                   `json:"label"`
	OverlapClassification string                   `json:"overlap_classification"`
	DistinctActors        int                      `json:"distinct_actors"`
	DistinctWorktrees     int                      `json:"distinct_worktrees"`
	Occupants             []AtlasComponentOccupant `json:"occupants"`
	Provenance            ProvenanceRef            `json:"provenance"`
	Disclosure            string                   `json:"disclosure"`
}

type AtlasDependencyRelation struct {
	RelationID        string            `json:"relation_id"`
	Kind              string            `json:"kind"`
	FromLaneID        string            `json:"from_lane_id,omitempty"`
	ToLaneID          string            `json:"to_lane_id,omitempty"`
	FromTaskID        string            `json:"from_task_id,omitempty"`
	ToTaskID          string            `json:"to_task_id,omitempty"`
	SharedTargetID    string            `json:"shared_target_id,omitempty"`
	SharedTargetKind  string            `json:"shared_target_kind,omitempty"`
	Basis             RelationshipBasis `json:"basis"`
	Authority         AuthorityClass    `json:"authority"`
	IsConflict        bool              `json:"is_conflict"`
	EnforcedExclusive bool              `json:"enforced_exclusive"`
	Summary           string            `json:"summary"`
	EvidenceRefs      []string          `json:"evidence_refs"`
	Provenance        ProvenanceRef     `json:"provenance"`
}

type AtlasResourceParticipant struct {
	TaskID                 string        `json:"task_id,omitempty"`
	ActorID                string        `json:"actor_id,omitempty"`
	WorkspaceID            string        `json:"workspace_id,omitempty"`
	Branch                 string        `json:"branch,omitempty"`
	LeaseGeneration        *int64        `json:"lease_generation,omitempty"`
	Disposition            string        `json:"disposition"`
	GrantsExclusiveCustody bool          `json:"grants_exclusive_custody"`
	RecordedAt             string        `json:"recorded_at,omitempty"`
	Reason                 string        `json:"reason,omitempty"`
	Provenance             ProvenanceRef `json:"provenance"`
}

type AtlasResourceTransfer struct {
	TransferID          string        `json:"transfer_id"`
	FromTaskID          string        `json:"from_task_id,omitempty"`
	ToTaskID            string        `json:"to_task_id,omitempty"`
	FromActorID         string        `json:"from_actor_id,omitempty"`
	ToActorID           string        `json:"to_actor_id,omitempty"`
	FromLeaseGeneration *int64        `json:"from_lease_generation,omitempty"`
	ToLeaseGeneration   *int64        `json:"to_lease_generation,omitempty"`
	Fenced              bool          `json:"fenced"`
	EventID             string        `json:"event_id,omitempty"`
	RecordedAt          string        `json:"recorded_at,omitempty"`
	Summary             string        `json:"summary"`
	Provenance          ProvenanceRef `json:"provenance"`
}

type AtlasResourceContention struct {
	ResourceID      string                     `json:"resource_id"`
	Label           string                     `json:"label"`
	ResourceKind    string                     `json:"resource_kind"`
	ReservationMode string                     `json:"reservation_mode"`
	ContentionState string                     `json:"contention_state"`
	CurrentHolder   *AtlasResourceParticipant  `json:"current_holder,omitempty"`
	Contenders      []AtlasResourceParticipant `json:"contenders"`
	Transfers       []AtlasResourceTransfer    `json:"transfers"`
	Provenance      ProvenanceRef              `json:"provenance"`
	Disclosure      string                     `json:"disclosure"`
}

type AtlasCoordinationEdge struct {
	EdgeID              string            `json:"edge_id"`
	Kind                string            `json:"kind"`
	FromID              string            `json:"from_id"`
	ToID                string            `json:"to_id"`
	FromKind            string            `json:"from_kind"`
	ToKind              string            `json:"to_kind"`
	FromActor           string            `json:"from_actor,omitempty"`
	ToActor             string            `json:"to_actor,omitempty"`
	LeaseGenerationFrom *int64            `json:"lease_generation_from,omitempty"`
	LeaseGenerationTo   *int64            `json:"lease_generation_to,omitempty"`
	Basis               RelationshipBasis `json:"basis"`
	Authority           AuthorityClass    `json:"authority"`
	RecordedAt          string            `json:"recorded_at,omitempty"`
	Summary             string            `json:"summary"`
	EvidenceRefs        []string          `json:"evidence_refs"`
	Provenance          ProvenanceRef     `json:"provenance"`
}

type AtlasConvergenceBlocker struct {
	BlockerID            string         `json:"blocker_id"`
	Kind                 string         `json:"kind"`
	Severity             string         `json:"severity"`
	ScopeKinds           []string       `json:"scope_kinds"`
	AffectedLaneIDs      []string       `json:"affected_lane_ids"`
	AffectedTaskIDs      []string       `json:"affected_task_ids"`
	AffectedActorIDs     []string       `json:"affected_actor_ids"`
	AffectedWorkspaceIDs []string       `json:"affected_workspace_ids"`
	FactSummary          string         `json:"fact_summary"`
	Authority            AuthorityClass `json:"authority"`
	EvidenceRefs         []string       `json:"evidence_refs"`
	Provenance           ProvenanceRef  `json:"provenance"`
}

type AtlasProspectivePR struct {
	PRID              string                 `json:"pr_id"`
	Branch            string                 `json:"branch,omitempty"`
	CandidateSHA      string                 `json:"candidate_sha,omitempty"`
	BaseSHA           string                 `json:"base_sha,omitempty"`
	StateClass        string                 `json:"state_class"`
	TaskIDs           []string               `json:"task_ids"`
	LaneIDs           []string               `json:"lane_ids"`
	IntentRefs        []string               `json:"intent_refs"`
	EvidenceReadiness AtlasEvidenceReadiness `json:"evidence_readiness"`
	BlockerIDs        []string               `json:"blocker_ids"`
	Provenance        ProvenanceRef          `json:"provenance"`
	Disclosure        string                 `json:"disclosure"`
}

type AtlasResponse struct {
	SchemaVersion       string                    `json:"schema_version"`
	GeneratedAt         string                    `json:"generated_at"`
	ObservedAt          string                    `json:"observed_at"`
	ReadOnly            bool                      `json:"read_only"`
	AuthorityBoundary   string                    `json:"authority_boundary"`
	Scope               AtlasScopeSelection       `json:"scope"`
	AvailableScopes     AtlasAvailableScopes      `json:"available_scopes"`
	Source              AtlasSourceProvenance     `json:"source"`
	Summary             AtlasSummary              `json:"summary"`
	Lanes               []AtlasWorktreeLane       `json:"lanes"`
	Components          []AtlasComponentSurface   `json:"components"`
	Dependencies        []AtlasDependencyRelation `json:"dependencies"`
	Resources           []AtlasResourceContention `json:"resources"`
	Edges               []AtlasCoordinationEdge   `json:"edges"`
	ConvergenceBlockers []AtlasConvergenceBlocker `json:"convergence_blockers"`
	ProspectivePRs      []AtlasProspectivePR      `json:"prospective_prs"`
	Unknowns            []UnknownDisclosure       `json:"unknowns"`
}

type atlasReleaseReceipt struct {
	eventID    string
	worktreeID string
	taskID     string
	branch     string
	actor      string
	leaseGen   int64
	ts         string
}

func BuildAgentAtlas(sc Scene, opts AtlasOptions) (AtlasResponse, error) {
	scopeKind := opts.Scope
	if scopeKind == "" {
		scopeKind = AtlasScopeRepository
	}
	if _, ok := ParseAtlasScopeKind(string(scopeKind)); !ok {
		return AtlasResponse{}, fmt.Errorf("invalid atlas scope %q", scopeKind)
	}
	scopeID := strings.TrimSpace(opts.ScopeID)

	now := opts.Now
	if now.IsZero() {
		if parsed, err := time.Parse(time.RFC3339, strings.TrimSpace(sc.ObservedAt)); err == nil {
			now = parsed.UTC()
		} else {
			now = time.Now().UTC()
		}
	} else {
		now = now.UTC()
	}

	repoScope := strings.TrimSpace(sc.Source.RepoScope)
	if repoScope == "" {
		repoScope = "default"
	}
	headSHA := strings.TrimSpace(sc.Source.ObservedHeadSHA)
	obsAt := sc.ObservedAt
	if obsAt == "" {
		obsAt = now.Format(time.RFC3339)
	}
	freshness := sc.Source.FreshnessOrCoverage()

	tasksByID := map[string]SceneEntity{}
	agentsByID := map[string]SceneEntity{}
	bindingsByID := map[string]SceneEntity{}
	verByTaskID := map[string]SceneEntity{}
	claimsByID := map[string]SceneEntity{}
	proofEventsByClaim := map[string][]SceneEntity{}
	healthCacheByClaim := map[string]SceneEntity{}
	approvals := []SceneEntity{}
	witnesses := []SceneEntity{}
	sessions := []SceneEntity{}
	decisionsByID := map[string]SceneEntity{}
	riskZones := []SceneEntity{}
	obligations := []SceneEntity{}
	sourceComponents := map[string]SceneEntity{}
	var govArtifact *SceneEntity

	for _, e := range sc.Entities {
		switch e.Key.Kind {
		case "task":
			if e.Coverage != CoverageMissing {
				tasksByID[e.Key.ID] = e
			}
		case "agent":
			agentsByID[e.Key.ID] = e
		case "authoring_binding":
			bindingsByID[e.Key.ID] = e
		case "task_verification":
			verByTaskID[e.Key.ID] = e
		case "claim":
			claimsByID[e.Key.ID] = e
		case "proof_event":
			if cid := firstStr(e.Fields, "claim_id"); cid != "" {
				proofEventsByClaim[cid] = append(proofEventsByClaim[cid], e)
			}
		case "health_cache":
			if cid := firstStr(e.Fields, "claim_id"); cid != "" {
				healthCacheByClaim[cid] = e
			}
		case "approval":
			approvals = append(approvals, e)
		case "action_witness":
			witnesses = append(witnesses, e)
		case "decision_session":
			sessions = append(sessions, e)
		case "decision":
			decisionsByID[e.Key.ID] = e
		case "risk_zone":
			riskZones = append(riskZones, e)
		case "obligation":
			obligations = append(obligations, e)
		case "source_component":
			sourceComponents[e.Key.ID] = e
		case "governance_artifact":
			if e.Key.ID == "governance.json" {
				cp := e
				govArtifact = &cp
			}
		}
	}

	sortEntitiesByID := func(list []SceneEntity) {
		sort.Slice(list, func(i, j int) bool { return list[i].CanonicalID < list[j].CanonicalID })
	}
	sortEntitiesByID(approvals)
	sortEntitiesByID(witnesses)
	sortEntitiesByID(sessions)
	sortEntitiesByID(riskZones)
	sortEntitiesByID(obligations)

	releaseByWorktree := map[string][]atlasReleaseReceipt{}
	var allReleases []atlasReleaseReceipt
	var consultationEvents []EventRecord
	var handoffEvents []EventRecord
	var resourceEvents []EventRecord

	sortedEvents := append([]EventRecord(nil), sc.Events...)
	sort.Slice(sortedEvents, func(i, j int) bool {
		if sortedEvents[i].Stream != sortedEvents[j].Stream {
			return sortedEvents[i].Stream < sortedEvents[j].Stream
		}
		if sortedEvents[i].Seq != sortedEvents[j].Seq {
			return sortedEvents[i].Seq < sortedEvents[j].Seq
		}
		return sortedEvents[i].EventID < sortedEvents[j].EventID
	})

	for _, ev := range sortedEvents {
		et := strings.ToLower(strings.TrimSpace(ev.EventType))
		payload := unwrapEventPayload(ev.Payload)
		switch {
		case ev.Stream == "workspace_lifecycle" && (et == "authoring.release" || et == "workspace.authoring.release"):
			wt := firstStr(payload, "worktree_id")
			if wt == "" && strings.EqualFold(ev.SubjectKind, "worktree") {
				wt = ev.SubjectID
			}
			tid := firstStr(payload, "task_id", "todo_id")
			if tid == "" && (strings.EqualFold(ev.SubjectKind, "task") || strings.EqualFold(ev.SubjectKind, "todo")) {
				tid = ev.SubjectID
			}
			lg, _ := firstInt64(payload, "lease_generation")
			if wt != "" {
				rec := atlasReleaseReceipt{
					eventID:    ev.EventID,
					worktreeID: wt,
					taskID:     tid,
					branch:     firstStr(payload, "branch"),
					actor:      ev.Actor,
					leaseGen:   lg,
					ts:         ev.TS,
				}
				releaseByWorktree[wt] = append(releaseByWorktree[wt], rec)
				allReleases = append(allReleases, rec)
			}
		case strings.Contains(et, "handoff") || strings.Contains(et, "reclaimed") || strings.Contains(et, "transfer"):
			handoffEvents = append(handoffEvents, ev)
		case strings.Contains(et, "consult") || et == "context.resolve" || et == "context.consulted" || et == "decision.consulted":
			consultationEvents = append(consultationEvents, ev)
		}
		if firstStr(payload, "resource_id", "resource", "exclusive_resource", "capability") != "" ||
			strings.HasPrefix(et, "resource.") || strings.HasPrefix(et, "capability.") {
			resourceEvents = append(resourceEvents, ev)
		}
	}

	effectsByTask := map[string][]AtlasAdmissionEffect{}
	effectsByWorktree := map[string][]AtlasAdmissionEffect{}
	witnessComponentsByTask := map[string][]string{}
	for _, w := range witnesses {
		effKind := classifyWitnessKind(w.Key.ID)
		tid := firstStr(w.Fields, "task_id", "todo_id")
		wt := firstStr(w.Fields, "worktree_id")
		actor := firstStr(w.Fields, "actor", "agent_id")
		resID := firstStr(w.Fields, "resource_id", "resource", "exclusive_resource", "capability")
		candSHA := firstStr(w.Fields, "candidate_sha", "commit_sha")
		status := firstStr(w.Fields, "admission_status", "decision", "status")
		if status == "" {
			status = w.EpistemicState
		}
		eff := AtlasAdmissionEffect{
			RecordID:            w.Key.ID,
			Kind:                effKind,
			Status:              strings.ToLower(strings.TrimSpace(status)),
			Actor:               actor,
			ResourceID:          resID,
			CandidateSHA:        candSHA,
			RecordedAt:          w.CreatedAt,
			Authority:           w.Authority,
			GrantsDeliveryProof: false,
			Provenance:          w.Provenance,
		}
		if tid != "" {
			effectsByTask[tid] = append(effectsByTask[tid], eff)
			if comp := firstStr(w.Fields, "component", "surface"); comp != "" {
				witnessComponentsByTask[tid] = appendUniqueStr(witnessComponentsByTask[tid], comp)
			}
		}
		if wt != "" {
			effectsByWorktree[wt] = append(effectsByWorktree[wt], eff)
		}
	}
	for _, ap := range approvals {
		scope := firstStr(ap.Fields, "scope")
		eff := AtlasAdmissionEffect{
			RecordID:            ap.Key.ID,
			Kind:                "approval",
			Status:              ap.EpistemicState,
			Actor:               firstStr(ap.Fields, "actor"),
			ResourceID:          scope,
			RecordedAt:          ap.CreatedAt,
			Authority:           ap.Authority,
			GrantsDeliveryProof: false,
			Provenance:          ap.Provenance,
		}
		if scope != "" {
			if _, ok := tasksByID[scope]; ok {
				effectsByTask[scope] = append(effectsByTask[scope], eff)
			}
		}
	}

	evidenceByTask := map[string]AtlasEvidenceReadiness{}
	taskIDsSorted := make([]string, 0, len(tasksByID))
	for tid := range tasksByID {
		taskIDsSorted = append(taskIDsSorted, tid)
	}
	sort.Strings(taskIDsSorted)
	for _, tid := range taskIDsSorted {
		t := tasksByID[tid]
		evidenceByTask[tid] = computeTaskEvidenceReadiness(t, verByTaskID[tid], claimsByID, proofEventsByClaim, healthCacheByClaim, govArtifact, headSHA)
	}

	bindingIDsSorted := make([]string, 0, len(bindingsByID))
	for bid := range bindingsByID {
		bindingIDsSorted = append(bindingIDsSorted, bid)
	}
	sort.Strings(bindingIDsSorted)

	candidateActiveBindingsByTask := map[string][]string{}
	bindingReleasedAtGen := func(wtID string, gen int64) (atlasReleaseReceipt, bool) {
		for _, r := range releaseByWorktree[wtID] {
			if r.leaseGen == 0 || gen == 0 || r.leaseGen == gen {
				return r, true
			}
		}
		return atlasReleaseReceipt{}, false
	}

	for _, bid := range bindingIDsSorted {
		b := bindingsByID[bid]
		tid := firstStr(b.Fields, "task_id")
		agentID := firstStr(b.Fields, "agent_id")
		branch := firstStr(b.Fields, "branch")
		var lg int64
		if b.LeaseGeneration != nil {
			lg = *b.LeaseGeneration
		}
		if _, rel := bindingReleasedAtGen(bid, lg); rel || b.EpistemicState == "retired" {
			continue
		}
		task, hasTask := tasksByID[tid]
		if !hasTask || task.TaskCustody == nil {
			continue
		}
		tc := task.TaskCustody
		var tGen int64
		if task.LeaseGeneration != nil {
			tGen = *task.LeaseGeneration
		}
		tStatus := strings.ToLower(strings.TrimSpace(firstStr(task.Fields, "status")))
		if tStatus == "" {
			tStatus = strings.ToLower(strings.TrimSpace(task.EpistemicState))
		}
		if isTerminalTaskStatus(tStatus) || tc.LeaseLifecycle == "released" || tc.LeaseLifecycle == "yielded" {
			continue
		}
		if isActiveLeaseLifecycle(tc.LeaseLifecycle) &&
			tc.PrimaryCustody != "" && agentID == tc.PrimaryCustody &&
			lg > 0 && tGen > 0 && lg == tGen &&
			branch != "" && !isLeaseExpired(tc.LeaseLifecycle, tc.LeaseExpiresAt, now) {
			candidateActiveBindingsByTask[tid] = append(candidateActiveBindingsByTask[tid], bid)
		}
	}

	var lanes []AtlasWorktreeLane
	var blockers []AtlasConvergenceBlocker
	var dependencies []AtlasDependencyRelation
	var coordEdges []AtlasCoordinationEdge
	var unknowns []UnknownDisclosure

	lanesByTask := map[string][]AtlasWorktreeLane{}
	boundTaskIDs := map[string]bool{}
	activeActors := map[string]bool{}
	seenAgentsInLanes := map[string]bool{}

	addBlocker := func(b AtlasConvergenceBlocker) {
		if b.ScopeKinds == nil {
			b.ScopeKinds = []string{"repository"}
		}
		if b.AffectedLaneIDs == nil {
			b.AffectedLaneIDs = []string{}
		}
		if b.AffectedTaskIDs == nil {
			b.AffectedTaskIDs = []string{}
		}
		if b.AffectedActorIDs == nil {
			b.AffectedActorIDs = []string{}
		}
		if b.AffectedWorkspaceIDs == nil {
			b.AffectedWorkspaceIDs = []string{}
		}
		if b.EvidenceRefs == nil {
			b.EvidenceRefs = []string{}
		}
		blockers = append(blockers, b)
	}

	for _, bid := range bindingIDsSorted {
		b := bindingsByID[bid]
		tid := firstStr(b.Fields, "task_id")
		agentID := firstStr(b.Fields, "agent_id")
		branch := firstStr(b.Fields, "branch")
		var lg int64
		if b.LeaseGeneration != nil {
			lg = *b.LeaseGeneration
		}
		lgPtr := int64PtrIfPositive(lg)
		laneID := fmt.Sprintf("%s::lane::%s::%s::g%d", repoScope, bid, fallbackStr(agentID, "unbound"), lg)

		lane := AtlasWorktreeLane{
			LaneID:                 laneID,
			RecordKind:             "authoring_binding",
			RepoScope:              repoScope,
			WorkspaceID:            bid,
			WorktreeID:             bid,
			Branch:                 branch,
			ActorID:                agentID,
			TaskID:                 tid,
			LeaseGeneration:        lgPtr,
			CustodyState:           "unconfirmed_custody",
			GrantsExclusiveCustody: false,
			StateClass:             "unknown",
			OwnedSurfaces:          []AtlasSurfaceClaim{},
			SecondaryParticipants:  []AtlasParticipant{},
			AdmissionEffects:       []AtlasAdmissionEffect{},
			EvidenceReadiness: AtlasEvidenceReadiness{
				Status:     "missing_evidence",
				ProofRefs:  []string{},
				Disclosure: "No task-bound verification artifact observed for this worktree.",
			},
			HygieneMarkers: []string{},
			Provenance:     b.Provenance,
			Freshness:      freshness,
			SourceRevision: headSHA,
			ObservedAt:     obsAt,
			UpdatedAt:      b.UpdatedAt,
		}

		if ag, ok := agentsByID[agentID]; ok {
			lane.ActorTrustLevel = firstStr(ag.Fields, "trust_level")
			lane.ActorStatus = firstStr(ag.Fields, "status")
			seenAgentsInLanes[agentID] = true
		} else if agentID != "" {
			seenAgentsInLanes[agentID] = true
		}

		lane.AdmissionEffects = append(lane.AdmissionEffects, effectsByWorktree[bid]...)

		relReceipt, wasReleased := bindingReleasedAtGen(bid, lg)
		task, hasTask := tasksByID[tid]

		if hasTask {
			boundTaskIDs[tid] = true
			lane.TaskCanonicalID = task.CanonicalID
			lane.TaskTitle = task.Label
			lane.ActiveObjective = task.Label
			tStatus := strings.ToLower(strings.TrimSpace(firstStr(task.Fields, "status")))
			if tStatus == "" {
				tStatus = strings.ToLower(strings.TrimSpace(task.EpistemicState))
			}
			lane.TaskStatus = tStatus
			lane.EvidenceReadiness = evidenceByTask[tid]
			lane.AdmissionEffects = mergeAdmissionEffects(lane.AdmissionEffects, effectsByTask[tid])

			var tGen int64
			if task.LeaseGeneration != nil {
				tGen = *task.LeaseGeneration
			}
			lane.TaskLeaseGeneration = int64PtrIfPositive(tGen)

			if tc := task.TaskCustody; tc != nil {
				lane.IntentAnchor = tc.IntentAnchor
				lane.LeaseLifecycle = tc.LeaseLifecycle
				lane.LeaseExpiresAt = tc.LeaseExpiresAt

				if tc.AuthoredOwner != "" && tc.AuthoredOwner != tc.PrimaryCustody {
					lane.SecondaryParticipants = append(lane.SecondaryParticipants, AtlasParticipant{
						ActorID:                tc.AuthoredOwner,
						Role:                   "authored_owner_advisory",
						GrantsExclusiveCustody: false,
						Provenance:             task.Provenance,
					})
				}
				primaryOwnerRows := 0
				for _, so := range tc.SecondaryOwners {
					if strings.EqualFold(so.ClaimType, "primary") {
						primaryOwnerRows++
					}
					lane.SecondaryParticipants = append(lane.SecondaryParticipants, AtlasParticipant{
						ActorID:                so.AgentID,
						Role:                   "secondary_owner",
						ClaimType:              so.ClaimType,
						GrantsExclusiveCustody: false,
						RecordedAt:             so.ClaimedAt,
						Provenance: ProvenanceRef{
							Carrier:        "sqlite_table",
							SourceLocation: "task_owners",
							PrimaryKey:     so.OwnerRowID,
						},
					})
				}
				if primaryOwnerRows > 1 {
					lane.HygieneMarkers = appendUniqueStr(lane.HygieneMarkers, "duplicate_claim")
					addBlocker(AtlasConvergenceBlocker{
						BlockerID:            fmt.Sprintf("blocker:%s:dup_task_owners:%s", repoScope, tid),
						Kind:                 "duplicate_claim",
						Severity:             "critical",
						ScopeKinds:           []string{"repository", "task", "workspace"},
						AffectedLaneIDs:      []string{laneID},
						AffectedTaskIDs:      []string{tid},
						AffectedActorIDs:     nonEmptyStrings(agentID),
						AffectedWorkspaceIDs: []string{bid},
						FactSummary:          fmt.Sprintf("Task %s has %d primary rows recorded in task_owners; secondary table rows never establish exclusive custody.", tid, primaryOwnerRows),
						Authority:            AuthorityAuthoritativeOperational,
						EvidenceRefs:         []string{task.CanonicalID},
						Provenance:           task.Provenance,
					})
				}

				switch {
				case wasReleased || b.EpistemicState == "retired":
					lane.CustodyState = "retired_released"
					lane.StateClass = "historical"
					if relReceipt.actor != "" {
						lane.SecondaryParticipants = append(lane.SecondaryParticipants, AtlasParticipant{
							ActorID:                relReceipt.actor,
							Role:                   "release_actor",
							GrantsExclusiveCustody: false,
							RecordedAt:             relReceipt.ts,
							Provenance: ProvenanceRef{
								Carrier:        "sqlite_table",
								SourceLocation: "events",
								PrimaryKey:     relReceipt.eventID,
							},
						})
					}
				case isTerminalTaskStatus(tStatus) || tc.LeaseLifecycle == "released" || tc.LeaseLifecycle == "yielded":
					lane.CustodyState = "abandoned_worktree"
					lane.StateClass = "historical"
					lane.HygieneMarkers = appendUniqueStr(lane.HygieneMarkers, "abandoned_worktree")
					addBlocker(AtlasConvergenceBlocker{
						BlockerID:            fmt.Sprintf("blocker:%s:abandoned:%s", repoScope, bid),
						Kind:                 "abandoned_worktree",
						Severity:             "warning",
						ScopeKinds:           []string{"repository", "task", "agent", "workspace"},
						AffectedLaneIDs:      []string{laneID},
						AffectedTaskIDs:      []string{tid},
						AffectedActorIDs:     nonEmptyStrings(agentID),
						AffectedWorkspaceIDs: []string{bid},
						FactSummary:          fmt.Sprintf("Worktree %s remains bound to terminal/released task %s (%s) with no recorded authoring.release receipt.", bid, tid, fallbackStr(tc.LeaseLifecycle, tStatus)),
						Authority:            AuthorityAuthoritativeOperational,
						EvidenceRefs:         []string{b.CanonicalID, task.CanonicalID},
						Provenance:           b.Provenance,
					})
				case (agentID != "" && tc.PrimaryCustody != "" && agentID != tc.PrimaryCustody) || (lg > 0 && tGen > 0 && lg != tGen):
					lane.CustodyState = "superseded_fence"
					lane.StateClass = "historical"
					lane.HygieneMarkers = appendUniqueStr(lane.HygieneMarkers, "superseded_fence")
					addBlocker(AtlasConvergenceBlocker{
						BlockerID:            fmt.Sprintf("blocker:%s:superseded:%s", repoScope, bid),
						Kind:                 "custody_conflict",
						Severity:             "critical",
						ScopeKinds:           []string{"repository", "task", "agent", "workspace", "prospective_pr"},
						AffectedLaneIDs:      []string{laneID},
						AffectedTaskIDs:      []string{tid},
						AffectedActorIDs:     nonEmptyStrings(agentID, tc.PrimaryCustody),
						AffectedWorkspaceIDs: []string{bid},
						FactSummary:          fmt.Sprintf("Worktree %s (actor=%s lease_generation=%d) does not match current task %s fence (assigned_to=%s lease_generation=%d).", bid, agentID, lg, tid, tc.PrimaryCustody, tGen),
						Authority:            AuthorityAuthoritativeOperational,
						EvidenceRefs:         []string{b.CanonicalID, task.CanonicalID},
						Provenance:           b.Provenance,
					})
				case tc.PrimaryCustody == "" && len(tc.SecondaryOwners) > 0:
					lane.CustodyState = "unbound_secondary_only"
					lane.StateClass = "proposed"
					lane.HygieneMarkers = appendUniqueStr(lane.HygieneMarkers, "secondary_only_no_primary")
					lane.Uncertainty = appendUniqueStr(lane.Uncertainty, "Task has secondary task_owners rows but empty tasks.assigned_to; exclusive custody is not established.")
				case isLeaseExpired(tc.LeaseLifecycle, tc.LeaseExpiresAt, now):
					lane.CustodyState = "expired_custody"
					lane.StateClass = "historical"
					lane.HygieneMarkers = appendUniqueStr(lane.HygieneMarkers, "expired_custody")
					if strings.EqualFold(lane.ActorStatus, "stale") || strings.EqualFold(lane.ActorStatus, "idle") || strings.EqualFold(lane.ActorStatus, "offline") {
						lane.HygieneMarkers = appendUniqueStr(lane.HygieneMarkers, "abandoned_worktree")
					}
					addBlocker(AtlasConvergenceBlocker{
						BlockerID:            fmt.Sprintf("blocker:%s:expired:%s", repoScope, bid),
						Kind:                 "expired_custody",
						Severity:             "warning",
						ScopeKinds:           []string{"repository", "task", "agent", "workspace", "prospective_pr"},
						AffectedLaneIDs:      []string{laneID},
						AffectedTaskIDs:      []string{tid},
						AffectedActorIDs:     nonEmptyStrings(agentID),
						AffectedWorkspaceIDs: []string{bid},
						FactSummary:          fmt.Sprintf("Lease for worktree %s on task %s is expired (lifecycle=%s expires_at=%s).", bid, tid, tc.LeaseLifecycle, tc.LeaseExpiresAt),
						Authority:            AuthorityAuthoritativeOperational,
						EvidenceRefs:         []string{b.CanonicalID, task.CanonicalID},
						Provenance:           b.Provenance,
					})
				case len(candidateActiveBindingsByTask[tid]) > 1 && containsString(candidateActiveBindingsByTask[tid], bid):
					lane.CustodyState = "conflicting_bindings"
					lane.StateClass = "live"
					lane.HygieneMarkers = appendUniqueStr(lane.HygieneMarkers, "conflicting_bindings")
					lane.HygieneMarkers = appendUniqueStr(lane.HygieneMarkers, "duplicate_claim")
				case isActiveLeaseLifecycle(tc.LeaseLifecycle) &&
					tc.PrimaryCustody != "" && agentID == tc.PrimaryCustody &&
					lg > 0 && tGen > 0 && lg == tGen && branch != "" &&
					tc.LeaseExpiresAt != "" && !isLeaseExpired(tc.LeaseLifecycle, tc.LeaseExpiresAt, now):
					lane.CustodyState = "admitted_current_holder"
					lane.GrantsExclusiveCustody = true
					lane.StateClass = "live"
					activeActors[agentID] = true
				default:
					lane.CustodyState = "unconfirmed_custody"
					lane.StateClass = "unknown"
					if tc.LeaseExpiresAt == "" {
						lane.Uncertainty = appendUniqueStr(lane.Uncertainty, "Task lease_expires_at is missing or unparseable; active exclusive custody cannot be confirmed.")
					}
					if lg <= 0 || tGen <= 0 || tc.LeaseLifecycle == "" {
						lane.Uncertainty = appendUniqueStr(lane.Uncertainty, "Binding or task is missing lease_generation or lease_lifecycle; failing closed to unconfirmed_custody.")
					}
				}
			}

			if comp := strings.TrimSpace(firstStr(task.Fields, "component")); comp != "" {
				lane.OwnedSurfaces = append(lane.OwnedSurfaces, AtlasSurfaceClaim{
					ComponentID:            comp,
					Label:                  comp,
					Basis:                  "recorded_task_component",
					GrantsExclusiveCustody: lane.GrantsExclusiveCustody,
					Provenance:             task.Provenance,
				})
			}
			for _, wComp := range witnessComponentsByTask[tid] {
				if !hasSurfaceClaim(lane.OwnedSurfaces, wComp) {
					lane.OwnedSurfaces = append(lane.OwnedSurfaces, AtlasSurfaceClaim{
						ComponentID:            wComp,
						Label:                  wComp,
						Basis:                  "witnessed_effect",
						GrantsExclusiveCustody: lane.GrantsExclusiveCustody,
						Provenance: ProvenanceRef{
							Carrier:        "sqlite_table",
							SourceLocation: "request_dedupe",
							PrimaryKey:     tid,
						},
					})
				}
			}

			if lane.StateClass == "live" || lane.StateClass == "proposed" {
				switch lane.EvidenceReadiness.Status {
				case "missing_evidence":
					lane.HygieneMarkers = appendUniqueStr(lane.HygieneMarkers, "missing_evidence")
					addBlocker(AtlasConvergenceBlocker{
						BlockerID:            fmt.Sprintf("blocker:%s:missing_ev:%s", repoScope, tid),
						Kind:                 "missing_evidence",
						Severity:             "warning",
						ScopeKinds:           []string{"repository", "task", "agent", "workspace", "prospective_pr"},
						AffectedLaneIDs:      []string{laneID},
						AffectedTaskIDs:      []string{tid},
						AffectedActorIDs:     nonEmptyStrings(agentID),
						AffectedWorkspaceIDs: []string{bid},
						FactSummary:          fmt.Sprintf("Task %s in worktree %s has no candidate-bound verification record.", tid, bid),
						Authority:            AuthorityArtifactRef,
						EvidenceRefs:         []string{task.CanonicalID},
						Provenance:           task.Provenance,
					})
				case "stale_candidate":
					lane.HygieneMarkers = appendUniqueStr(lane.HygieneMarkers, "candidate_sha_mismatch")
					addBlocker(AtlasConvergenceBlocker{
						BlockerID:            fmt.Sprintf("blocker:%s:stale_ev:%s", repoScope, tid),
						Kind:                 "stale_evidence",
						Severity:             "critical",
						ScopeKinds:           []string{"repository", "task", "agent", "workspace", "prospective_pr"},
						AffectedLaneIDs:      []string{laneID},
						AffectedTaskIDs:      []string{tid},
						AffectedActorIDs:     nonEmptyStrings(agentID),
						AffectedWorkspaceIDs: []string{bid},
						FactSummary:          fmt.Sprintf("Verification artifact for task %s is bound to candidate %s instead of observed HEAD %s.", tid, shortSHA(lane.EvidenceReadiness.CandidateSHA), shortSHA(headSHA)),
						Authority:            AuthorityArtifactRef,
						EvidenceRefs:         lane.EvidenceReadiness.ProofRefs,
						Provenance:           task.Provenance,
					})
				case "failed_or_contradictory":
					addBlocker(AtlasConvergenceBlocker{
						BlockerID:            fmt.Sprintf("blocker:%s:contradictory_ev:%s", repoScope, tid),
						Kind:                 "contradictory_evidence",
						Severity:             "critical",
						ScopeKinds:           []string{"repository", "task", "agent", "workspace", "prospective_pr"},
						AffectedLaneIDs:      []string{laneID},
						AffectedTaskIDs:      []string{tid},
						AffectedActorIDs:     nonEmptyStrings(agentID),
						AffectedWorkspaceIDs: []string{bid},
						FactSummary:          fmt.Sprintf("Task %s has failed or contradictory verification evidence recorded.", tid),
						Authority:            AuthorityArtifactRef,
						EvidenceRefs:         lane.EvidenceReadiness.ProofRefs,
						Provenance:           task.Provenance,
					})
				}
			}
		} else {

			lane.CustodyState = "abandoned_worktree"
			lane.StateClass = "historical"
			lane.HygieneMarkers = appendUniqueStr(lane.HygieneMarkers, "abandoned_worktree")
			lane.HygieneMarkers = appendUniqueStr(lane.HygieneMarkers, "orphaned_task_ref")
			lane.Uncertainty = appendUniqueStr(lane.Uncertainty, fmt.Sprintf("Task %q referenced by authoring_binding %q was not found in tasks table.", tid, bid))
			addBlocker(AtlasConvergenceBlocker{
				BlockerID:            fmt.Sprintf("blocker:%s:abandoned_orphan:%s", repoScope, bid),
				Kind:                 "abandoned_worktree",
				Severity:             "warning",
				ScopeKinds:           []string{"repository", "agent", "workspace"},
				AffectedLaneIDs:      []string{laneID},
				AffectedTaskIDs:      nonEmptyStrings(tid),
				AffectedActorIDs:     nonEmptyStrings(agentID),
				AffectedWorkspaceIDs: []string{bid},
				FactSummary:          fmt.Sprintf("Worktree %s references missing task %s; preserved as abandoned without inferring active custody.", bid, tid),
				Authority:            AuthorityAuthoritativeOperational,
				EvidenceRefs:         []string{b.CanonicalID},
				Provenance:           b.Provenance,
			})
		}

		lanes = append(lanes, lane)
		if tid != "" {
			lanesByTask[tid] = append(lanesByTask[tid], lane)
		}
	}

	conflictTaskIDs := make([]string, 0, len(candidateActiveBindingsByTask))
	for tid, bids := range candidateActiveBindingsByTask {
		if len(bids) > 1 {
			conflictTaskIDs = append(conflictTaskIDs, tid)
		}
	}
	sort.Strings(conflictTaskIDs)
	for _, tid := range conflictTaskIDs {
		bids := candidateActiveBindingsByTask[tid]
		sort.Strings(bids)
		affectedLanes := []string{}
		affectedActors := []string{}
		for _, l := range lanesByTask[tid] {
			if containsString(bids, l.WorkspaceID) {
				affectedLanes = append(affectedLanes, l.LaneID)
				if l.ActorID != "" {
					affectedActors = appendUniqueStr(affectedActors, l.ActorID)
				}
			}
		}
		addBlocker(AtlasConvergenceBlocker{
			BlockerID:            fmt.Sprintf("blocker:%s:conflicting_bindings:%s", repoScope, tid),
			Kind:                 "duplicate_claim",
			Severity:             "critical",
			ScopeKinds:           []string{"repository", "task", "agent", "workspace", "prospective_pr"},
			AffectedLaneIDs:      affectedLanes,
			AffectedTaskIDs:      []string{tid},
			AffectedActorIDs:     affectedActors,
			AffectedWorkspaceIDs: bids,
			FactSummary:          fmt.Sprintf("Task %s has %d concurrent matching authoring_bindings (%s); exclusive custody fails closed until reconciled.", tid, len(bids), strings.Join(bids, ", ")),
			Authority:            AuthorityAuthoritativeOperational,
			EvidenceRefs:         []string{RecordKey{Kind: "task", RepoScope: repoScope, ID: tid}.CanonicalID()},
			Provenance:           tasksByID[tid].Provenance,
		})
		for i := 0; i < len(affectedLanes); i++ {
			for j := i + 1; j < len(affectedLanes); j++ {
				dependencies = append(dependencies, AtlasDependencyRelation{
					RelationID:        fmt.Sprintf("conflict:bindings:%s:%d:%d", tid, i, j),
					Kind:              "custody_conflict",
					FromLaneID:        affectedLanes[i],
					ToLaneID:          affectedLanes[j],
					FromTaskID:        tid,
					ToTaskID:          tid,
					SharedTargetID:    tid,
					SharedTargetKind:  "task",
					Basis:             BasisValidatedRef,
					Authority:         AuthorityAuthoritativeOperational,
					IsConflict:        true,
					EnforcedExclusive: true,
					Summary:           fmt.Sprintf("Conflicting active worktree bindings on task %s.", tid),
					EvidenceRefs:      []string{RecordKey{Kind: "task", RepoScope: repoScope, ID: tid}.CanonicalID()},
					Provenance:        tasksByID[tid].Provenance,
				})
			}
		}
	}

	for _, tid := range taskIDsSorted {
		if boundTaskIDs[tid] {
			continue
		}
		t := tasksByID[tid]
		tc := t.TaskCustody
		tStatus := strings.ToLower(strings.TrimSpace(firstStr(t.Fields, "status")))
		if tStatus == "" {
			tStatus = strings.ToLower(strings.TrimSpace(t.EpistemicState))
		}
		actorID := ""
		if tc != nil {
			actorID = tc.PrimaryCustody
		}
		var tGen int64
		if t.LeaseGeneration != nil {
			tGen = *t.LeaseGeneration
		}
		laneID := fmt.Sprintf("%s::task_lane::%s::%s::g%d", repoScope, tid, fallbackStr(actorID, "unclaimed"), tGen)

		custodyState := "unconfirmed_custody"
		stateClass := "proposed"
		var markers []string
		var uncertainty []string
		var secParticipants []AtlasParticipant

		if tc != nil {
			if tc.AuthoredOwner != "" && tc.AuthoredOwner != tc.PrimaryCustody {
				secParticipants = append(secParticipants, AtlasParticipant{
					ActorID:                tc.AuthoredOwner,
					Role:                   "authored_owner_advisory",
					GrantsExclusiveCustody: false,
					Provenance:             t.Provenance,
				})
			}
			for _, so := range tc.SecondaryOwners {
				secParticipants = append(secParticipants, AtlasParticipant{
					ActorID:                so.AgentID,
					Role:                   "secondary_owner",
					ClaimType:              so.ClaimType,
					GrantsExclusiveCustody: false,
					RecordedAt:             so.ClaimedAt,
					Provenance: ProvenanceRef{
						Carrier:        "sqlite_table",
						SourceLocation: "task_owners",
						PrimaryKey:     so.OwnerRowID,
					},
				})
			}
			switch {
			case isTerminalTaskStatus(tStatus):
				custodyState = "retired_released"
				stateClass = "accepted"
			case tc.PrimaryCustody == "" && len(tc.SecondaryOwners) > 0:
				custodyState = "unbound_secondary_only"
				markers = appendUniqueStr(markers, "secondary_only_no_primary")
				uncertainty = appendUniqueStr(uncertainty, "Only secondary task_owners exist; tasks.assigned_to is empty and confers no exclusive custody.")
			case tc.PrimaryCustody == "" && tc.AuthoredOwner != "":
				custodyState = "advisory_metadata_only"
				uncertainty = appendUniqueStr(uncertainty, "Only advisory tasks.owner is populated; tasks.assigned_to is empty and confers no exclusive custody.")
			case isLeaseExpired(tc.LeaseLifecycle, tc.LeaseExpiresAt, now):
				custodyState = "expired_custody"
				stateClass = "historical"
				markers = appendUniqueStr(markers, "expired_custody")
			default:
				custodyState = "unconfirmed_custody"
				uncertainty = appendUniqueStr(uncertainty, "No authoring_binding worktree row observed for this task.")
			}
		}

		surfaces := []AtlasSurfaceClaim{}
		if comp := strings.TrimSpace(firstStr(t.Fields, "component")); comp != "" {
			surfaces = append(surfaces, AtlasSurfaceClaim{
				ComponentID:            comp,
				Label:                  comp,
				Basis:                  "recorded_task_component",
				GrantsExclusiveCustody: false,
				Provenance:             t.Provenance,
			})
		}

		lane := AtlasWorktreeLane{
			LaneID:                 laneID,
			RecordKind:             "task_custody_only",
			RepoScope:              repoScope,
			ActorID:                actorID,
			TaskID:                 tid,
			TaskCanonicalID:        t.CanonicalID,
			TaskTitle:              t.Label,
			TaskStatus:             tStatus,
			ActiveObjective:        t.Label,
			TaskLeaseGeneration:    int64PtrIfPositive(tGen),
			CustodyState:           custodyState,
			GrantsExclusiveCustody: false,
			StateClass:             stateClass,
			OwnedSurfaces:          surfaces,
			SecondaryParticipants:  secParticipants,
			AdmissionEffects:       nonNilEffects(effectsByTask[tid]),
			EvidenceReadiness:      evidenceByTask[tid],
			HygieneMarkers:         nonNilStrings(markers),
			Provenance:             t.Provenance,
			Freshness:              freshness,
			SourceRevision:         headSHA,
			ObservedAt:             obsAt,
			UpdatedAt:              t.UpdatedAt,
			Uncertainty:            uncertainty,
		}
		if tc != nil {
			lane.IntentAnchor = tc.IntentAnchor
			lane.LeaseLifecycle = tc.LeaseLifecycle
			lane.LeaseExpiresAt = tc.LeaseExpiresAt
		}
		if ag, ok := agentsByID[actorID]; ok {
			lane.ActorTrustLevel = firstStr(ag.Fields, "trust_level")
			lane.ActorStatus = firstStr(ag.Fields, "status")
			seenAgentsInLanes[actorID] = true
		}
		lanes = append(lanes, lane)
		lanesByTask[tid] = append(lanesByTask[tid], lane)
	}

	revokedSessionIDs := map[string]string{}
	for _, d := range decisionsByID {
		if d.EpistemicState == "revoked" {
			if sid := firstStr(d.Fields, "session_id"); sid != "" {
				revokedSessionIDs[sid] = d.Key.ID
			}
		}
	}
	for _, s := range sessions {
		sStatus := strings.ToLower(strings.TrimSpace(firstStr(s.Fields, "status")))
		if sStatus == "" {
			sStatus = strings.ToLower(strings.TrimSpace(s.EpistemicState))
		}
		actor := firstStr(s.Fields, "actor")
		laneID := fmt.Sprintf("%s::session::%s", repoScope, s.Key.ID)
		var markers []string
		isOutdated := sStatus == "expired" || sStatus == "stale" || sStatus == "outdated" || sStatus == "superseded" || sStatus == "abandoned"
		if !isOutdated && revokedSessionIDs[s.Key.ID] != "" {
			isOutdated = true
		}
		if !isOutdated && s.UpdatedAt != "" && sStatus != "closed" && sStatus != "completed" {
			if ts, err := time.Parse(time.RFC3339, s.UpdatedAt); err == nil && now.Sub(ts) > 24*time.Hour {
				isOutdated = true
			}
		}
		stateClass := "historical"
		if sStatus == "active" && !isOutdated {
			stateClass = "proposed"
		}
		if isOutdated {
			markers = appendUniqueStr(markers, "outdated_session")
			addBlocker(AtlasConvergenceBlocker{
				BlockerID:        fmt.Sprintf("blocker:%s:outdated_session:%s", repoScope, s.Key.ID),
				Kind:             "outdated_session",
				Severity:         "info",
				ScopeKinds:       []string{"repository", "agent"},
				AffectedLaneIDs:  []string{laneID},
				AffectedActorIDs: nonEmptyStrings(actor),
				FactSummary:      fmt.Sprintf("Decision session %s (actor=%s status=%s) is outdated or superseded; decision sessions never confer worktree custody.", s.Key.ID, actor, sStatus),
				Authority:        AuthorityImmutableHistory,
				EvidenceRefs:     []string{s.CanonicalID},
				Provenance:       s.Provenance,
			})
		}
		lanes = append(lanes, AtlasWorktreeLane{
			LaneID:                 laneID,
			RecordKind:             "decision_session",
			RepoScope:              repoScope,
			ActorID:                actor,
			ActiveObjective:        s.Label,
			CustodyState:           "session_only_non_custodial",
			GrantsExclusiveCustody: false,
			StateClass:             stateClass,
			OwnedSurfaces:          []AtlasSurfaceClaim{},
			SecondaryParticipants:  []AtlasParticipant{},
			AdmissionEffects:       []AtlasAdmissionEffect{},
			EvidenceReadiness: AtlasEvidenceReadiness{
				Status:     "unknown",
				ProofRefs:  []string{},
				Disclosure: "Decision session record is immutable consultation history and does not establish code verification or worktree custody.",
			},
			HygieneMarkers: nonNilStrings(markers),
			Provenance:     s.Provenance,
			Freshness:      freshness,
			SourceRevision: headSHA,
			ObservedAt:     obsAt,
			UpdatedAt:      s.UpdatedAt,
		})
		if actor != "" {
			seenAgentsInLanes[actor] = true
		}
	}

	for _, rel := range allReleases {
		relLaneID := fmt.Sprintf("%s::release::%s", repoScope, rel.eventID)
		relLane := AtlasWorktreeLane{
			LaneID:                 relLaneID,
			RecordKind:             "release_receipt",
			RepoScope:              repoScope,
			WorkspaceID:            "release:" + rel.eventID,
			WorktreeID:             rel.worktreeID,
			Branch:                 rel.branch,
			ActorID:                "",
			TaskID:                 rel.taskID,
			LeaseGeneration:        int64PtrIfPositive(rel.leaseGen),
			CustodyState:           "retired_released",
			GrantsExclusiveCustody: false,
			StateClass:             "historical",
			OwnedSurfaces:          []AtlasSurfaceClaim{},
			SecondaryParticipants: []AtlasParticipant{
				{
					ActorID:                rel.actor,
					Role:                   "release_actor",
					GrantsExclusiveCustody: false,
					RecordedAt:             rel.ts,
					Provenance: ProvenanceRef{
						Carrier:        "sqlite_table",
						SourceLocation: "events",
						PrimaryKey:     rel.eventID,
					},
				},
			},
			AdmissionEffects: []AtlasAdmissionEffect{},
			EvidenceReadiness: AtlasEvidenceReadiness{
				Status:     "unknown",
				ProofRefs:  []string{},
				Disclosure: "Historical authoring.release receipt; confers zero current custody.",
			},
			HygieneMarkers: []string{},
			Provenance: ProvenanceRef{
				Carrier:        "sqlite_table",
				SourceLocation: "events",
				PrimaryKey:     rel.eventID,
			},
			Freshness:      freshness,
			SourceRevision: headSHA,
			ObservedAt:     obsAt,
			UpdatedAt:      rel.ts,
		}
		lanes = append(lanes, relLane)
		if rel.taskID != "" {
			lanesByTask[rel.taskID] = append(lanesByTask[rel.taskID], relLane)
		}
	}

	agentIDsSorted := make([]string, 0, len(agentsByID))
	for aid := range agentsByID {
		agentIDsSorted = append(agentIDsSorted, aid)
	}
	sort.Strings(agentIDsSorted)
	for _, aid := range agentIDsSorted {
		if seenAgentsInLanes[aid] {
			continue
		}
		ag := agentsByID[aid]
		agStatus := strings.ToLower(strings.TrimSpace(firstStr(ag.Fields, "status")))
		var markers []string
		if agStatus == "stale" || agStatus == "expired" || agStatus == "offline" {
			markers = appendUniqueStr(markers, "outdated_session")
		}
		lanes = append(lanes, AtlasWorktreeLane{
			LaneID:                 fmt.Sprintf("%s::agent_meta::%s", repoScope, aid),
			RecordKind:             "advisory_agent",
			RepoScope:              repoScope,
			ActorID:                aid,
			ActorTrustLevel:        firstStr(ag.Fields, "trust_level"),
			ActorStatus:            agStatus,
			CustodyState:           "advisory_metadata_only",
			GrantsExclusiveCustody: false,
			StateClass:             "unknown",
			OwnedSurfaces:          []AtlasSurfaceClaim{},
			SecondaryParticipants: []AtlasParticipant{
				{
					ActorID:                aid,
					Role:                   "advisory_agent_metadata",
					GrantsExclusiveCustody: false,
					Provenance:             ag.Provenance,
				},
			},
			AdmissionEffects: []AtlasAdmissionEffect{},
			EvidenceReadiness: AtlasEvidenceReadiness{
				Status:     "unknown",
				ProofRefs:  []string{},
				Disclosure: "Advisory agent registration metadata without a scoped task or worktree custody lease.",
			},
			HygieneMarkers: nonNilStrings(markers),
			Provenance:     ag.Provenance,
			Freshness:      freshness,
			SourceRevision: headSHA,
			ObservedAt:     obsAt,
			UpdatedAt:      ag.UpdatedAt,
			Uncertainty:    []string{"Registered agent metadata does not confer worktree or task custody."},
		})
	}

	componentsMap := map[string]*AtlasComponentSurface{}
	ensureComp := func(compID, label string, prov ProvenanceRef) *AtlasComponentSurface {
		if existing, ok := componentsMap[compID]; ok {
			return existing
		}
		cs := &AtlasComponentSurface{
			ComponentID: compID,
			Label:       fallbackStr(label, compID),
			Occupants:   []AtlasComponentOccupant{},
			Provenance:  prov,
		}
		componentsMap[compID] = cs
		return cs
	}

	scIDs := make([]string, 0, len(sourceComponents))
	for cid := range sourceComponents {
		scIDs = append(scIDs, cid)
	}
	sort.Strings(scIDs)
	for _, cid := range scIDs {
		se := sourceComponents[cid]
		cs := ensureComp(cid, se.Label, se.Provenance)
		cs.OverlapClassification = "unclaimed_surface"
		cs.Disclosure = "Observed source component present in repository; file presence alone confers zero custody or lock authority."
	}

	for _, lane := range lanes {
		for _, surf := range lane.OwnedSurfaces {
			cs := ensureComp(surf.ComponentID, surf.Label, surf.Provenance)
			cs.Occupants = append(cs.Occupants, AtlasComponentOccupant{
				LaneID:                 lane.LaneID,
				ActorID:                lane.ActorID,
				WorkspaceID:            lane.WorkspaceID,
				Branch:                 lane.Branch,
				TaskID:                 lane.TaskID,
				LeaseGeneration:        lane.LeaseGeneration,
				CustodyState:           lane.CustodyState,
				GrantsExclusiveCustody: surf.GrantsExclusiveCustody,
				Basis:                  surf.Basis,
				StateClass:             lane.StateClass,
			})
		}
	}

	var components []AtlasComponentSurface
	compKeys := make([]string, 0, len(componentsMap))
	for k := range componentsMap {
		compKeys = append(compKeys, k)
	}
	sort.Strings(compKeys)

	for _, k := range compKeys {
		cs := componentsMap[k]
		sort.Slice(cs.Occupants, func(i, j int) bool { return cs.Occupants[i].LaneID < cs.Occupants[j].LaneID })

		actorSet := map[string]bool{}
		wtSet := map[string]bool{}
		liveTasks := map[string][]AtlasComponentOccupant{}
		hasConflict := false
		admittedCount := 0
		for _, occ := range cs.Occupants {
			if occ.ActorID != "" {
				actorSet[occ.ActorID] = true
			}
			if occ.WorkspaceID != "" {
				wtSet[occ.WorkspaceID] = true
			}
			if occ.CustodyState == "conflicting_bindings" || occ.CustodyState == "duplicate_claim" {
				hasConflict = true
			}
			if occ.GrantsExclusiveCustody {
				admittedCount++
			}
			if occ.StateClass == "live" || occ.StateClass == "proposed" {
				liveTasks[occ.TaskID] = append(liveTasks[occ.TaskID], occ)
			}
		}
		cs.DistinctActors = len(actorSet)
		cs.DistinctWorktrees = len(wtSet)

		switch {
		case len(cs.Occupants) == 0:
			cs.OverlapClassification = "unclaimed_surface"
			cs.Disclosure = "Observed source component present in repository; file presence alone confers zero custody or lock authority."
		case hasConflict:
			cs.OverlapClassification = "custody_conflict"
			cs.Disclosure = "Conflicting custody bindings observed on this component; distinct worktree lanes are preserved without choosing a winner."
		case len(liveTasks) > 1:
			cs.OverlapClassification = "concurrent_component_overlap"
			cs.Disclosure = fmt.Sprintf("%d distinct concurrent tasks/lanes reference component %s; each agent, worktree, and lease generation remains separate (advisory surface overlap, not an inferred lock).", len(liveTasks), cs.ComponentID)

			tkeys := make([]string, 0, len(liveTasks))
			for tid := range liveTasks {
				tkeys = append(tkeys, tid)
			}
			sort.Strings(tkeys)
			for i := 0; i < len(tkeys); i++ {
				for j := i + 1; j < len(tkeys); j++ {
					aOcc := liveTasks[tkeys[i]][0]
					bOcc := liveTasks[tkeys[j]][0]
					dependencies = append(dependencies, AtlasDependencyRelation{
						RelationID:        fmt.Sprintf("advisory_overlap:%s:%s:%s", cs.ComponentID, tkeys[i], tkeys[j]),
						Kind:              "advisory_overlap",
						FromLaneID:        aOcc.LaneID,
						ToLaneID:          bOcc.LaneID,
						FromTaskID:        tkeys[i],
						ToTaskID:          tkeys[j],
						SharedTargetID:    cs.ComponentID,
						SharedTargetKind:  "component",
						Basis:             BasisRecordedAssertion,
						Authority:         AuthorityAuthoritativeOperational,
						IsConflict:        false,
						EnforcedExclusive: false,
						Summary:           fmt.Sprintf("Concurrent tasks %s (%s) and %s (%s) both target component %s without an enforced exclusive reservation.", tkeys[i], aOcc.ActorID, tkeys[j], bOcc.ActorID, cs.ComponentID),
						EvidenceRefs:      []string{cs.Provenance.SourceLocation + ":" + cs.ComponentID},
						Provenance:        cs.Provenance,
					})
				}
			}
		case admittedCount == 1:
			cs.OverlapClassification = "disjoint_single_holder"
			cs.Disclosure = "Single admitted exclusive worktree holder observed for this component."
		default:
			cs.OverlapClassification = "advisory_overlap_only"
			cs.Disclosure = "Only advisory, secondary, historical, or unconfirmed lanes reference this component; no exclusive holder established."
		}
		components = append(components, *cs)
	}

	dependentsByUpstream := map[string][]string{}
	for _, edge := range sc.Edges {
		switch edge.EdgeKind {
		case "depends_on_resolved":
			fromTID := edge.FromKey.ID
			toTID := edge.ToKey.ID
			if fromTID != "" && toTID != "" {
				dependentsByUpstream[toTID] = appendUniqueStr(dependentsByUpstream[toTID], fromTID)
			}
		case "depends_on_authored_unresolved":
			fromTID := edge.FromKey.ID
			toTID := edge.ToKey.ID
			fromLaneID := primaryLaneIDForTask(lanesByTask[fromTID])
			dependencies = append(dependencies, AtlasDependencyRelation{
				RelationID:        fmt.Sprintf("unresolved_dep:%s:%s", fromTID, toTID),
				Kind:              "unresolved_dependency",
				FromLaneID:        fromLaneID,
				FromTaskID:        fromTID,
				ToTaskID:          toTID,
				SharedTargetID:    toTID,
				SharedTargetKind:  "task",
				Basis:             BasisRecordedAssertion,
				Authority:         AuthorityAuthoredInput,
				IsConflict:        false,
				EnforcedExclusive: false,
				Summary:           fmt.Sprintf("Task %s declares unresolved authored dependency %s.", fromTID, toTID),
				EvidenceRefs:      []string{edge.EdgeID},
				Provenance:        tasksByID[fromTID].Provenance,
			})
			addBlocker(AtlasConvergenceBlocker{
				BlockerID:       fmt.Sprintf("blocker:%s:unresolved_dep:%s:%s", repoScope, fromTID, toTID),
				Kind:            "unresolved_dependency",
				Severity:        "warning",
				ScopeKinds:      []string{"repository", "task", "prospective_pr"},
				AffectedLaneIDs: nonEmptyStrings(fromLaneID),
				AffectedTaskIDs: []string{fromTID},
				FactSummary:     fmt.Sprintf("Task %s references unresolved authored dependency %s not present in task_dependencies.", fromTID, toTID),
				Authority:       AuthorityAuthoredInput,
				EvidenceRefs:    []string{edge.EdgeID},
				Provenance:      tasksByID[fromTID].Provenance,
			})
		}
	}

	upstreamIDs := make([]string, 0, len(dependentsByUpstream))
	for upID := range dependentsByUpstream {
		upstreamIDs = append(upstreamIDs, upID)
	}
	sort.Strings(upstreamIDs)
	for _, upID := range upstreamIDs {
		deps := dependentsByUpstream[upID]
		sort.Strings(deps)
		if len(deps) >= 2 {

			for i := 0; i < len(deps); i++ {
				for j := i + 1; j < len(deps); j++ {
					dependencies = append(dependencies, AtlasDependencyRelation{
						RelationID:        fmt.Sprintf("shared_dep:%s:%s:%s", upID, deps[i], deps[j]),
						Kind:              "clean_shared_dependency",
						FromLaneID:        primaryLaneIDForTask(lanesByTask[deps[i]]),
						ToLaneID:          primaryLaneIDForTask(lanesByTask[deps[j]]),
						FromTaskID:        deps[i],
						ToTaskID:          deps[j],
						SharedTargetID:    upID,
						SharedTargetKind:  "task",
						Basis:             BasisExplicitFK,
						Authority:         AuthorityAuthoritativeOperational,
						IsConflict:        false,
						EnforcedExclusive: false,
						Summary:           fmt.Sprintf("Tasks %s and %s share resolved upstream dependency %s without custody conflict.", deps[i], deps[j], upID),
						EvidenceRefs:      []string{RecordKey{Kind: "task", RepoScope: repoScope, ID: upID}.CanonicalID()},
						Provenance: ProvenanceRef{
							Carrier:        "sqlite_table",
							SourceLocation: "task_dependencies",
							PrimaryKey:     upID,
						},
					})
				}
			}
		} else if len(deps) == 1 {
			dependencies = append(dependencies, AtlasDependencyRelation{
				RelationID:        fmt.Sprintf("dep:%s:%s", deps[0], upID),
				Kind:              "clean_shared_dependency",
				FromLaneID:        primaryLaneIDForTask(lanesByTask[deps[0]]),
				ToLaneID:          primaryLaneIDForTask(lanesByTask[upID]),
				FromTaskID:        deps[0],
				ToTaskID:          upID,
				SharedTargetID:    upID,
				SharedTargetKind:  "task",
				Basis:             BasisExplicitFK,
				Authority:         AuthorityAuthoritativeOperational,
				IsConflict:        false,
				EnforcedExclusive: false,
				Summary:           fmt.Sprintf("Task %s cleanly depends on resolved upstream task %s.", deps[0], upID),
				EvidenceRefs:      []string{RecordKey{Kind: "task", RepoScope: repoScope, ID: upID}.CanonicalID()},
				Provenance: ProvenanceRef{
					Carrier:        "sqlite_table",
					SourceLocation: "task_dependencies",
					PrimaryKey:     upID,
				},
			})
		}
	}

	resources, resourceBlockers, resourceTransfersAsEdges := buildResourceContention(repoScope, witnesses, resourceEvents, riskZones, tasksByID, lanesByTask, now)
	blockers = append(blockers, resourceBlockers...)
	coordEdges = append(coordEdges, resourceTransfersAsEdges...)

	coordEdges = append(coordEdges, buildCoordinationEdges(repoScope, lanesByTask, allReleases, handoffEvents, consultationEvents, decisionsByID)...)

	prospectivePRs := buildProspectivePRs(repoScope, headSHA, lanes, blockers, govArtifact)

	unknowns = collectAtlasUnknowns(sc, lanes)

	sort.Slice(lanes, func(i, j int) bool { return lanes[i].LaneID < lanes[j].LaneID })
	sort.Slice(components, func(i, j int) bool { return components[i].ComponentID < components[j].ComponentID })
	sort.Slice(dependencies, func(i, j int) bool { return dependencies[i].RelationID < dependencies[j].RelationID })
	sort.Slice(resources, func(i, j int) bool { return resources[i].ResourceID < resources[j].ResourceID })
	sort.Slice(coordEdges, func(i, j int) bool { return coordEdges[i].EdgeID < coordEdges[j].EdgeID })
	sort.Slice(blockers, func(i, j int) bool { return blockers[i].BlockerID < blockers[j].BlockerID })
	sort.Slice(prospectivePRs, func(i, j int) bool { return prospectivePRs[i].PRID < prospectivePRs[j].PRID })
	sort.Slice(unknowns, func(i, j int) bool { return unknowns[i].UnknownID < unknowns[j].UnknownID })

	availableScopes := buildAvailableScopes(lanes, tasksByID, agentsByID, prospectivePRs)

	filteredLanes, filteredComps, filteredDeps, filteredRes, filteredEdges, filteredBlockers, filteredPRs, scopeLabel, matched := applyAtlasScopeFilter(
		scopeKind, scopeID, sc.Source.RepositoryName,
		lanes, components, dependencies, resources, coordEdges, blockers, prospectivePRs,
	)

	retainedIntents := collectRetainedIntents(opts.RetainIntentRefs, filteredLanes, filteredPRs, obligations)
	retainedEvidence := collectRetainedEvidence(opts.RetainEvidenceRefs, filteredLanes, filteredPRs, filteredBlockers, govArtifact)

	summary := computeAtlasSummary(filteredLanes, filteredComps, filteredDeps, filteredRes, filteredEdges, filteredBlockers)

	return AtlasResponse{
		SchemaVersion:     AtlasSchemaVersion,
		GeneratedAt:       now.Format(time.RFC3339),
		ObservedAt:        obsAt,
		ReadOnly:          true,
		AuthorityBoundary: "decapod_sole_authority_read_only_projection",
		Scope: AtlasScopeSelection{
			Kind:                 scopeKind,
			ScopeID:              scopeID,
			Label:                scopeLabel,
			Matched:              matched,
			RetainedIntentRefs:   retainedIntents,
			RetainedEvidenceRefs: retainedEvidence,
		},
		AvailableScopes: availableScopes,
		Source: AtlasSourceProvenance{
			Mode:            sc.Source.Mode,
			RepoScope:       repoScope,
			TenantScope:     sc.Source.TenantScope,
			RepositoryName:  sc.Source.RepositoryName,
			Branch:          sc.Source.Branch,
			ObservedHeadSHA: headSHA,
			SnapshotID:      sc.Source.SnapshotID,
			Freshness:       freshness,
			ObservedAt:      obsAt,
			Notice:          sc.Source.Notice,
		},
		Summary:             summary,
		Lanes:               filteredLanes,
		Components:          filteredComps,
		Dependencies:        filteredDeps,
		Resources:           filteredRes,
		Edges:               filteredEdges,
		ConvergenceBlockers: filteredBlockers,
		ProspectivePRs:      filteredPRs,
		Unknowns:            unknowns,
	}, nil
}

func (s ObservationSource) FreshnessOrCoverage() CoverageState {
	if s.Coverage != "" {
		return s.Coverage
	}
	return CoverageObserved
}

func computeTaskEvidenceReadiness(
	task SceneEntity,
	ver SceneEntity,
	claimsByID map[string]SceneEntity,
	proofEventsByClaim map[string][]SceneEntity,
	healthCacheByClaim map[string]SceneEntity,
	govArtifact *SceneEntity,
	headSHA string,
) AtlasEvidenceReadiness {
	res := AtlasEvidenceReadiness{
		Status:    "missing_evidence",
		ProofRefs: []string{},
	}

	hasVer := ver.CanonicalID != ""
	if hasVer {
		res.ProofRefs = appendUniqueStr(res.ProofRefs, ver.CanonicalID)
		if ver.CandidateBinding != nil {
			res.CandidateSHA = ver.CandidateBinding.CandidateSHA
			res.MatchesHeadSHA = ver.CandidateBinding.MatchesHeadSHA
		}
		switch ver.EpistemicState {
		case "verified":
			res.Status = "verified_current"
			res.VerifiedCount++
			res.Disclosure = "Candidate-bound verification artifact matches observed HEAD."
		case "stale", "mismatched_fence":
			res.Status = "stale_candidate"
			res.StaleCount++
			res.Disclosure = "Recorded verification artifact targets a prior candidate or lease/revision fence."
		case "failed", "contradictory":
			res.Status = "failed_or_contradictory"
			res.FailedCount++
			res.Disclosure = "Verification artifact recorded failure or contradiction with governance receipt."
		default:
			res.Status = "claimed_unverified"
			res.MissingCount++
			res.Disclosure = "Verification record exists without current candidate-bound proof."
		}
	}

	claimKeys := make([]string, 0, len(claimsByID))
	for cid := range claimsByID {
		claimKeys = append(claimKeys, cid)
	}
	sort.Strings(claimKeys)
	for _, cid := range claimKeys {
		cl := claimsByID[cid]
		subj := firstStr(cl.Fields, "subject")
		if subj != task.Key.ID && cid != task.Key.ID {
			continue
		}
		res.ProofRefs = appendUniqueStr(res.ProofRefs, cl.CanonicalID)
		if cl.EpistemicState == "contradictory" {
			res.Status = "failed_or_contradictory"
			res.FailedCount++
			res.Disclosure = "Contradictory pass and fail proof events recorded for linked claim."
		}
		for _, pe := range proofEventsByClaim[cid] {
			res.ProofRefs = appendUniqueStr(res.ProofRefs, pe.CanonicalID)
			if pe.EpistemicState == "failed" {
				res.Status = "failed_or_contradictory"
				res.FailedCount++
			}
		}
		if _, hasCache := healthCacheByClaim[cid]; hasCache && !hasVer && len(proofEventsByClaim[cid]) == 0 {
			res.Disclosure = "Only derived health_cache observed; derived caches never establish delivery proof."
		}
	}

	if !hasVer && len(res.ProofRefs) == 0 {
		if govArtifact != nil && govArtifact.CandidateBinding != nil && govArtifact.CandidateBinding.CandidateSHA != "" {
			res.CandidateSHA = govArtifact.CandidateBinding.CandidateSHA
			res.MatchesHeadSHA = govArtifact.CandidateBinding.MatchesHeadSHA
		}
		res.MissingCount = 1
		if res.Disclosure == "" {
			if headSHA != "" {
				res.Disclosure = fmt.Sprintf("No candidate-bound task_verification observed for HEAD %s.", shortSHA(headSHA))
			} else {
				res.Disclosure = "No candidate-bound task_verification observed."
			}
		}
	}
	return res
}

func buildResourceContention(
	repoScope string,
	witnesses []SceneEntity,
	resourceEvents []EventRecord,
	riskZones []SceneEntity,
	tasksByID map[string]SceneEntity,
	lanesByTask map[string][]AtlasWorktreeLane,
	now time.Time,
) ([]AtlasResourceContention, []AtlasConvergenceBlocker, []AtlasCoordinationEdge) {
	type resState struct {
		item        AtlasResourceContention
		admitted    []AtlasResourceParticipant
		contenders  []AtlasResourceParticipant
		transfers   []AtlasResourceTransfer
		hasEnforced bool
	}
	byRes := map[string]*resState{}
	ensureRes := func(id, label, kind, mode string, prov ProvenanceRef) *resState {
		if r, ok := byRes[id]; ok {
			if mode == "enforced_exclusive_reservation" {
				r.item.ReservationMode = mode
				r.hasEnforced = true
			}
			return r
		}
		if mode == "" {
			mode = "enforced_exclusive_reservation"
		}
		rs := &resState{
			item: AtlasResourceContention{
				ResourceID:      id,
				Label:           fallbackStr(label, id),
				ResourceKind:    fallbackStr(kind, "exclusive_resource"),
				ReservationMode: mode,
				Contenders:      []AtlasResourceParticipant{},
				Transfers:       []AtlasResourceTransfer{},
				Provenance:      prov,
			},
			hasEnforced: mode == "enforced_exclusive_reservation",
		}
		byRes[id] = rs
		return rs
	}

	for _, rz := range riskZones {
		name := firstStr(rz.Fields, "zone_name")
		rs := ensureRes(rz.Key.ID, fallbackStr(name, rz.Label), "risk_zone", "enforced_exclusive_reservation", rz.Provenance)
		rs.item.Disclosure = fmt.Sprintf("Enforced risk zone (required_trust=%s, requires_approval=%v).", firstStr(rz.Fields, "required_trust_level"), rz.Fields["requires_approval"])
	}

	for _, w := range witnesses {
		resID := firstStr(w.Fields, "resource_id", "resource", "exclusive_resource", "capability")
		if resID == "" {
			continue
		}
		resKind := firstStr(w.Fields, "resource_kind")
		if resKind == "" {
			resKind = "exclusive_resource"
		}
		mode := "enforced_exclusive_reservation"
		if strings.EqualFold(firstStr(w.Fields, "reservation_mode", "mode"), "advisory") ||
			strings.EqualFold(firstStr(w.Fields, "reservation_mode", "mode"), "declared_advisory_overlap") {
			mode = "declared_advisory_overlap"
		}
		rs := ensureRes(resID, firstStr(w.Fields, "resource_label", "resource_id"), resKind, mode, w.Provenance)

		tid := firstStr(w.Fields, "task_id", "todo_id")
		actor := firstStr(w.Fields, "actor", "agent_id")
		wtID := firstStr(w.Fields, "worktree_id")
		branch := firstStr(w.Fields, "branch")
		lg, _ := firstInt64(w.Fields, "lease_generation")
		status := strings.ToLower(strings.TrimSpace(firstStr(w.Fields, "admission_status", "decision", "status")))
		if status == "" {
			status = strings.ToLower(strings.TrimSpace(w.EpistemicState))
		}
		reason := firstStr(w.Fields, "reason", "detail", "summary")

		participant := AtlasResourceParticipant{
			TaskID:          tid,
			ActorID:         actor,
			WorkspaceID:     wtID,
			Branch:          branch,
			LeaseGeneration: int64PtrIfPositive(lg),
			RecordedAt:      w.CreatedAt,
			Reason:          reason,
			Provenance:      w.Provenance,
		}

		expiredOrStranded := false
		if task, ok := tasksByID[tid]; ok && task.TaskCustody != nil {
			if isLeaseExpired(task.TaskCustody.LeaseLifecycle, task.TaskCustody.LeaseExpiresAt, now) {
				expiredOrStranded = true
			}
			if task.LeaseGeneration != nil && lg > 0 && *task.LeaseGeneration != lg {
				participant.Disposition = "superseded"
				participant.GrantsExclusiveCustody = false
				rs.contenders = append(rs.contenders, participant)
				continue
			}
		}

		switch status {
		case "admitted", "granted", "holder", "active_holder", "ok", "succeeded":
			if mode == "declared_advisory_overlap" {
				participant.Disposition = "advisory_observer"
				participant.GrantsExclusiveCustody = false
				rs.contenders = append(rs.contenders, participant)
			} else if expiredOrStranded {
				participant.Disposition = "expired_custody"
				participant.GrantsExclusiveCustody = false
				rs.contenders = append(rs.contenders, participant)
			} else {
				participant.Disposition = "admitted_current_holder"
				participant.GrantsExclusiveCustody = true
				rs.admitted = append(rs.admitted, participant)
			}
		case "denied", "rejected", "blocked":
			participant.Disposition = "denied"
			participant.GrantsExclusiveCustody = false
			rs.contenders = append(rs.contenders, participant)
		case "waiting", "queued", "pending":
			participant.Disposition = "waiting"
			participant.GrantsExclusiveCustody = false
			rs.contenders = append(rs.contenders, participant)
		case "expired", "expired_custody":
			participant.Disposition = "expired_custody"
			participant.GrantsExclusiveCustody = false
			rs.contenders = append(rs.contenders, participant)
		case "stranded", "stranded_session":
			participant.Disposition = "stranded_session"
			participant.GrantsExclusiveCustody = false
			rs.contenders = append(rs.contenders, participant)
		case "superseded":
			participant.Disposition = "superseded"
			participant.GrantsExclusiveCustody = false
			rs.contenders = append(rs.contenders, participant)
		default:
			participant.Disposition = "advisory_observer"
			participant.GrantsExclusiveCustody = false
			rs.contenders = append(rs.contenders, participant)
		}
	}

	for _, ev := range resourceEvents {
		payload := unwrapEventPayload(ev.Payload)
		resID := firstStr(payload, "resource_id", "resource", "exclusive_resource", "capability")
		if resID == "" {
			continue
		}
		mode := "enforced_exclusive_reservation"
		if strings.EqualFold(firstStr(payload, "reservation_mode", "mode"), "advisory") ||
			strings.EqualFold(firstStr(payload, "reservation_mode", "mode"), "declared_advisory_overlap") {
			mode = "declared_advisory_overlap"
		}
		prov := ProvenanceRef{
			Carrier:        "sqlite_table",
			SourceLocation: fmt.Sprintf("events[%s:%d]", ev.Stream, ev.Seq),
			PrimaryKey:     ev.EventID,
		}
		rs := ensureRes(resID, firstStr(payload, "resource_label", "resource_id"), firstStr(payload, "resource_kind"), mode, prov)
		et := strings.ToLower(strings.TrimSpace(ev.EventType))

		if strings.Contains(et, "handoff") || strings.Contains(et, "transfer") || strings.Contains(et, "reclaimed") {
			fromGen, _ := firstInt64(payload, "from_lease_generation", "previous_lease_generation")
			toGen, _ := firstInt64(payload, "to_lease_generation", "lease_generation", "new_lease_generation")
			fromActor := firstStr(payload, "from_actor", "previous_actor", "from_agent_id")
			toActor := firstStr(payload, "to_actor", "new_actor", "to_agent_id", "agent_id")
			if toActor == "" {
				toActor = ev.Actor
			}
			fromTask := firstStr(payload, "from_task_id", "previous_task_id")
			toTask := firstStr(payload, "to_task_id", "task_id", "new_task_id")
			fenced := fromGen > 0 && toGen > fromGen
			rs.transfers = append(rs.transfers, AtlasResourceTransfer{
				TransferID:          fmt.Sprintf("transfer:%s:%s", resID, ev.EventID),
				FromTaskID:          fromTask,
				ToTaskID:            toTask,
				FromActorID:         fromActor,
				ToActorID:           toActor,
				FromLeaseGeneration: int64PtrIfPositive(fromGen),
				ToLeaseGeneration:   int64PtrIfPositive(toGen),
				Fenced:              fenced,
				EventID:             ev.EventID,
				RecordedAt:          ev.TS,
				Summary:             fmt.Sprintf("Resource %s transferred from %s (gen %d) to %s (gen %d).", resID, fallbackStr(fromActor, "unknown"), fromGen, fallbackStr(toActor, "unknown"), toGen),
				Provenance:          prov,
			})
		} else if strings.Contains(et, "denied") || strings.Contains(et, "waiting") || strings.Contains(et, "stranded") || strings.Contains(et, "expired") {
			disp := "waiting"
			if strings.Contains(et, "denied") {
				disp = "denied"
			} else if strings.Contains(et, "stranded") {
				disp = "stranded_session"
			} else if strings.Contains(et, "expired") {
				disp = "expired_custody"
			}
			lg, _ := firstInt64(payload, "lease_generation")
			rs.contenders = append(rs.contenders, AtlasResourceParticipant{
				TaskID:                 firstStr(payload, "task_id", "todo_id"),
				ActorID:                fallbackStr(firstStr(payload, "actor", "agent_id"), ev.Actor),
				WorkspaceID:            firstStr(payload, "worktree_id"),
				Branch:                 firstStr(payload, "branch"),
				LeaseGeneration:        int64PtrIfPositive(lg),
				Disposition:            disp,
				GrantsExclusiveCustody: false,
				RecordedAt:             ev.TS,
				Reason:                 firstStr(payload, "reason", "detail"),
				Provenance:             prov,
			})
		}
	}

	var out []AtlasResourceContention
	var blockers []AtlasConvergenceBlocker
	var edges []AtlasCoordinationEdge

	resKeys := make([]string, 0, len(byRes))
	for k := range byRes {
		resKeys = append(resKeys, k)
	}
	sort.Strings(resKeys)

	for _, k := range resKeys {
		rs := byRes[k]

		latestTransferGen := int64(0)
		for _, tr := range rs.transfers {
			if tr.ToLeaseGeneration != nil && *tr.ToLeaseGeneration > latestTransferGen {
				latestTransferGen = *tr.ToLeaseGeneration
			}
			edges = append(edges, AtlasCoordinationEdge{
				EdgeID:              "edge:" + tr.TransferID,
				Kind:                "fenced_handoff",
				FromID:              fallbackStr(tr.FromTaskID, tr.FromActorID),
				ToID:                fallbackStr(tr.ToTaskID, tr.ToActorID),
				FromKind:            "task",
				ToKind:              "task",
				FromActor:           tr.FromActorID,
				ToActor:             tr.ToActorID,
				LeaseGenerationFrom: tr.FromLeaseGeneration,
				LeaseGenerationTo:   tr.ToLeaseGeneration,
				Basis:               BasisWitnessedEffect,
				Authority:           AuthorityImmutableHistory,
				RecordedAt:          tr.RecordedAt,
				Summary:             tr.Summary,
				EvidenceRefs:        nonEmptyStrings(tr.EventID),
				Provenance:          tr.Provenance,
			})
		}

		var activeHolders []AtlasResourceParticipant
		for _, adm := range rs.admitted {
			gen := int64(0)
			if adm.LeaseGeneration != nil {
				gen = *adm.LeaseGeneration
			}
			if latestTransferGen > 0 && gen > 0 && gen < latestTransferGen {
				adm.Disposition = "superseded"
				adm.GrantsExclusiveCustody = false
				rs.contenders = append(rs.contenders, adm)
			} else {
				activeHolders = append(activeHolders, adm)
			}
		}

		sort.Slice(rs.contenders, func(i, j int) bool {
			if rs.contenders[i].TaskID != rs.contenders[j].TaskID {
				return rs.contenders[i].TaskID < rs.contenders[j].TaskID
			}
			if rs.contenders[i].ActorID != rs.contenders[j].ActorID {
				return rs.contenders[i].ActorID < rs.contenders[j].ActorID
			}
			return rs.contenders[i].Disposition < rs.contenders[j].Disposition
		})
		sort.Slice(rs.transfers, func(i, j int) bool { return rs.transfers[i].TransferID < rs.transfers[j].TransferID })

		rs.item.Contenders = rs.contenders
		rs.item.Transfers = rs.transfers

		hasDeniedOrWaiting := false
		hasExpiredOrStranded := false
		affectedTasks := []string{}
		affectedActors := []string{}
		affectedWorkspaces := []string{}
		for _, c := range rs.contenders {
			if c.Disposition == "denied" || c.Disposition == "waiting" {
				hasDeniedOrWaiting = true
			}
			if c.Disposition == "expired_custody" || c.Disposition == "stranded_session" {
				hasExpiredOrStranded = true
			}
			if c.TaskID != "" {
				affectedTasks = appendUniqueStr(affectedTasks, c.TaskID)
			}
			if c.ActorID != "" {
				affectedActors = appendUniqueStr(affectedActors, c.ActorID)
			}
			if c.WorkspaceID != "" {
				affectedWorkspaces = appendUniqueStr(affectedWorkspaces, c.WorkspaceID)
			}
		}
		for _, h := range activeHolders {
			if h.TaskID != "" {
				affectedTasks = appendUniqueStr(affectedTasks, h.TaskID)
			}
			if h.ActorID != "" {
				affectedActors = appendUniqueStr(affectedActors, h.ActorID)
			}
			if h.WorkspaceID != "" {
				affectedWorkspaces = appendUniqueStr(affectedWorkspaces, h.WorkspaceID)
			}
		}

		switch {
		case rs.item.ReservationMode == "declared_advisory_overlap":
			rs.item.ContentionState = "advisory_overlap_only"
			if rs.item.Disclosure == "" {
				rs.item.Disclosure = "Declared advisory overlap only; no enforced exclusive reservation or lock authority."
			}
		case len(activeHolders) > 1:

			rs.item.ContentionState = "contended_conflict"
			for _, h := range activeHolders {
				h.GrantsExclusiveCustody = false
				rs.item.Contenders = append(rs.item.Contenders, h)
			}
			rs.item.Disclosure = fmt.Sprintf("%d simultaneous admitted holders observed for exclusive resource %s; custody conflict preserved.", len(activeHolders), rs.item.ResourceID)
			blockers = append(blockers, AtlasConvergenceBlocker{
				BlockerID:            fmt.Sprintf("blocker:%s:res_conflict:%s", repoScope, rs.item.ResourceID),
				Kind:                 "resource_contention",
				Severity:             "critical",
				ScopeKinds:           []string{"repository", "task", "agent", "workspace", "prospective_pr"},
				AffectedLaneIDs:      laneIDsForTasks(lanesByTask, affectedTasks),
				AffectedTaskIDs:      affectedTasks,
				AffectedActorIDs:     affectedActors,
				AffectedWorkspaceIDs: affectedWorkspaces,
				FactSummary:          rs.item.Disclosure,
				Authority:            AuthorityImmutableHistory,
				EvidenceRefs:         []string{rs.item.Provenance.SourceLocation + ":" + rs.item.ResourceID},
				Provenance:           rs.item.Provenance,
			})
		case len(activeHolders) == 1:
			holder := activeHolders[0]
			rs.item.CurrentHolder = &holder
			if hasDeniedOrWaiting {
				rs.item.ContentionState = "contended_admitted_and_waiting"
				rs.item.Disclosure = fmt.Sprintf("Exclusive resource %s held by %s (task=%s); contending task(s) denied or waiting per Decapod admission projection.", rs.item.ResourceID, holder.ActorID, holder.TaskID)
				blockers = append(blockers, AtlasConvergenceBlocker{
					BlockerID:            fmt.Sprintf("blocker:%s:res_contended:%s", repoScope, rs.item.ResourceID),
					Kind:                 "resource_contention",
					Severity:             "warning",
					ScopeKinds:           []string{"repository", "task", "agent", "workspace", "prospective_pr"},
					AffectedLaneIDs:      laneIDsForTasks(lanesByTask, affectedTasks),
					AffectedTaskIDs:      affectedTasks,
					AffectedActorIDs:     affectedActors,
					AffectedWorkspaceIDs: affectedWorkspaces,
					FactSummary:          rs.item.Disclosure,
					Authority:            AuthorityImmutableHistory,
					EvidenceRefs:         []string{holder.Provenance.PrimaryKey},
					Provenance:           rs.item.Provenance,
				})
			} else if len(rs.transfers) > 0 {
				rs.item.ContentionState = "fenced_handoff_completed"
				rs.item.Disclosure = fmt.Sprintf("Exclusive resource %s transferred via fenced handoff to %s (task=%s).", rs.item.ResourceID, holder.ActorID, holder.TaskID)
			} else {
				rs.item.ContentionState = "uncontested"
				if rs.item.Disclosure == "" {
					rs.item.Disclosure = fmt.Sprintf("Exclusive resource %s held by admitted holder %s (task=%s).", rs.item.ResourceID, holder.ActorID, holder.TaskID)
				}
			}
		case hasExpiredOrStranded:
			rs.item.ContentionState = "expired_stranded"
			rs.item.Disclosure = fmt.Sprintf("Exclusive resource %s has expired custody or stranded session records and no current admitted holder.", rs.item.ResourceID)
			blockers = append(blockers, AtlasConvergenceBlocker{
				BlockerID:            fmt.Sprintf("blocker:%s:res_stranded:%s", repoScope, rs.item.ResourceID),
				Kind:                 "expired_custody",
				Severity:             "warning",
				ScopeKinds:           []string{"repository", "task", "agent", "workspace"},
				AffectedLaneIDs:      laneIDsForTasks(lanesByTask, affectedTasks),
				AffectedTaskIDs:      affectedTasks,
				AffectedActorIDs:     affectedActors,
				AffectedWorkspaceIDs: affectedWorkspaces,
				FactSummary:          rs.item.Disclosure,
				Authority:            AuthorityImmutableHistory,
				EvidenceRefs:         []string{rs.item.Provenance.PrimaryKey},
				Provenance:           rs.item.Provenance,
			})
		default:
			rs.item.ContentionState = "uncontested"
			if rs.item.Disclosure == "" {
				rs.item.Disclosure = "Declared resource observed with no active contention."
			}
		}

		out = append(out, rs.item)
	}

	return out, blockers, edges
}

func buildCoordinationEdges(
	repoScope string,
	lanesByTask map[string][]AtlasWorktreeLane,
	releases []atlasReleaseReceipt,
	handoffEvents []EventRecord,
	consultationEvents []EventRecord,
	decisionsByID map[string]SceneEntity,
) []AtlasCoordinationEdge {
	var edges []AtlasCoordinationEdge
	seen := map[string]bool{}
	addEdge := func(e AtlasCoordinationEdge) {
		if seen[e.EdgeID] {
			return
		}
		seen[e.EdgeID] = true
		if e.EvidenceRefs == nil {
			e.EvidenceRefs = []string{}
		}
		edges = append(edges, e)
	}

	taskIDs := make([]string, 0, len(lanesByTask))
	for tid := range lanesByTask {
		taskIDs = append(taskIDs, tid)
	}
	sort.Strings(taskIDs)
	for _, tid := range taskIDs {
		tLanes := lanesByTask[tid]
		var current *AtlasWorktreeLane
		for i := range tLanes {
			if tLanes[i].CustodyState == "admitted_current_holder" {
				current = &tLanes[i]
				break
			}
		}
		if current == nil {
			continue
		}
		for _, prior := range tLanes {
			if prior.LaneID == current.LaneID {
				continue
			}
			if prior.CustodyState == "superseded_fence" || prior.CustodyState == "retired_released" {
				kind := "custody_supersession"
				if prior.LeaseGeneration != nil && current.LeaseGeneration != nil && *current.LeaseGeneration > *prior.LeaseGeneration {
					kind = "fenced_handoff"
				}
				addEdge(AtlasCoordinationEdge{
					EdgeID:              fmt.Sprintf("coord:%s:%s:%s", kind, prior.LaneID, current.LaneID),
					Kind:                kind,
					FromID:              prior.LaneID,
					ToID:                current.LaneID,
					FromKind:            "lane",
					ToKind:              "lane",
					FromActor:           prior.ActorID,
					ToActor:             current.ActorID,
					LeaseGenerationFrom: prior.LeaseGeneration,
					LeaseGenerationTo:   current.LeaseGeneration,
					Basis:               BasisValidatedRef,
					Authority:           AuthorityAuthoritativeOperational,
					RecordedAt:          current.UpdatedAt,
					Summary:             fmt.Sprintf("Task %s custody transitioned from %s (worktree=%s) to %s (worktree=%s).", tid, prior.ActorID, prior.WorkspaceID, current.ActorID, current.WorkspaceID),
					EvidenceRefs:        []string{prior.Provenance.PrimaryKey, current.Provenance.PrimaryKey},
					Provenance:          current.Provenance,
				})
			}
		}
	}

	for _, ev := range handoffEvents {
		payload := unwrapEventPayload(ev.Payload)
		if firstStr(payload, "resource_id", "resource", "exclusive_resource", "capability") != "" {
			continue
		}
		fromActor := firstStr(payload, "from_actor", "previous_actor", "from_agent_id")
		toActor := fallbackStr(firstStr(payload, "to_actor", "new_actor", "to_agent_id", "agent_id"), ev.Actor)
		tid := fallbackStr(firstStr(payload, "task_id", "todo_id"), ev.SubjectID)
		fromGen, _ := firstInt64(payload, "from_lease_generation", "previous_lease_generation")
		toGen, _ := firstInt64(payload, "to_lease_generation", "lease_generation")
		addEdge(AtlasCoordinationEdge{
			EdgeID:              fmt.Sprintf("coord:handoff_ev:%s", ev.EventID),
			Kind:                "fenced_handoff",
			FromID:              fallbackStr(fromActor, tid),
			ToID:                fallbackStr(toActor, tid),
			FromKind:            "agent",
			ToKind:              "agent",
			FromActor:           fromActor,
			ToActor:             toActor,
			LeaseGenerationFrom: int64PtrIfPositive(fromGen),
			LeaseGenerationTo:   int64PtrIfPositive(toGen),
			Basis:               BasisWitnessedEffect,
			Authority:           AuthorityImmutableHistory,
			RecordedAt:          ev.TS,
			Summary:             fmt.Sprintf("Recorded %s event on %s from %s to %s.", ev.EventType, fallbackStr(tid, ev.SubjectID), fallbackStr(fromActor, "prior_holder"), fallbackStr(toActor, "next_holder")),
			EvidenceRefs:        []string{ev.CanonicalID},
			Provenance: ProvenanceRef{
				Carrier:        "sqlite_table",
				SourceLocation: fmt.Sprintf("events[%s:%d]", ev.Stream, ev.Seq),
				PrimaryKey:     ev.EventID,
			},
		})
	}

	for _, ev := range consultationEvents {
		payload := unwrapEventPayload(ev.Payload)
		target := fallbackStr(firstStr(payload, "target_id", "target", "topic", "decision_id", "task_id"), ev.SubjectID)
		actor := fallbackStr(firstStr(payload, "actor", "agent_id"), ev.Actor)
		consultedActor := firstStr(payload, "consulted_actor", "peer_actor", "reviewer")
		addEdge(AtlasCoordinationEdge{
			EdgeID:       fmt.Sprintf("coord:consult:%s", ev.EventID),
			Kind:         "consultation",
			FromID:       fallbackStr(actor, ev.EventID),
			ToID:         fallbackStr(consultedActor, target),
			FromKind:     "agent",
			ToKind:       fallbackStr(ev.SubjectKind, "context"),
			FromActor:    actor,
			ToActor:      consultedActor,
			Basis:        BasisWitnessedEffect,
			Authority:    AuthorityImmutableHistory,
			RecordedAt:   ev.TS,
			Summary:      fmt.Sprintf("Agent %s recorded %s against %s.", fallbackStr(actor, "unknown"), ev.EventType, fallbackStr(target, "context")),
			EvidenceRefs: []string{ev.CanonicalID},
			Provenance: ProvenanceRef{
				Carrier:        "sqlite_table",
				SourceLocation: fmt.Sprintf("events[%s:%d]", ev.Stream, ev.Seq),
				PrimaryKey:     ev.EventID,
			},
		})
	}

	decIDs := make([]string, 0, len(decisionsByID))
	for did := range decisionsByID {
		decIDs = append(decIDs, did)
	}
	sort.Strings(decIDs)
	for _, did := range decIDs {
		d := decisionsByID[did]
		sessID := firstStr(d.Fields, "session_id")
		actor := firstStr(d.Fields, "actor")
		if sessID != "" {
			addEdge(AtlasCoordinationEdge{
				EdgeID:       fmt.Sprintf("coord:decision_ref:%s:%s", did, sessID),
				Kind:         "decision_reference",
				FromID:       did,
				ToID:         fmt.Sprintf("%s::session::%s", repoScope, sessID),
				FromKind:     "decision",
				ToKind:       "decision_session",
				FromActor:    actor,
				Basis:        BasisExplicitFK,
				Authority:    AuthorityImmutableHistory,
				RecordedAt:   d.CreatedAt,
				Summary:      fmt.Sprintf("Decision %s (%s) recorded in decision session %s.", did, d.EpistemicState, sessID),
				EvidenceRefs: []string{d.CanonicalID},
				Provenance:   d.Provenance,
			})
		}
	}

	_ = releases

	return edges
}

func buildProspectivePRs(
	repoScope, headSHA string,
	lanes []AtlasWorktreeLane,
	blockers []AtlasConvergenceBlocker,
	govArtifact *SceneEntity,
) []AtlasProspectivePR {
	byBranch := map[string]*AtlasProspectivePR{}
	ensurePR := func(prID, branch, candSHA, baseSHA, stateClass string, prov ProvenanceRef) *AtlasProspectivePR {
		if existing, ok := byBranch[prID]; ok {
			return existing
		}
		pr := &AtlasProspectivePR{
			PRID:         prID,
			Branch:       branch,
			CandidateSHA: candSHA,
			BaseSHA:      baseSHA,
			StateClass:   stateClass,
			TaskIDs:      []string{},
			LaneIDs:      []string{},
			IntentRefs:   []string{},
			BlockerIDs:   []string{},
			EvidenceReadiness: AtlasEvidenceReadiness{
				Status:     "missing_evidence",
				ProofRefs:  []string{},
				Disclosure: "Prospective PR candidate readiness derived strictly from observed task and governance artifacts.",
			},
			Provenance: prov,
		}
		byBranch[prID] = pr
		return pr
	}

	for _, lane := range lanes {
		if lane.RecordKind != "authoring_binding" || lane.Branch == "" {
			continue
		}
		if lane.StateClass == "historical" && lane.CustodyState == "retired_released" {
			continue
		}
		prID := "pr:" + lane.Branch
		candSHA := lane.EvidenceReadiness.CandidateSHA
		if candSHA == "" && govArtifact != nil && govArtifact.CandidateBinding != nil {
			candSHA = govArtifact.CandidateBinding.CandidateSHA
		}
		baseSHA := ""
		if govArtifact != nil && govArtifact.CandidateBinding != nil {
			baseSHA = govArtifact.CandidateBinding.BaseSHA
		}
		pr := ensurePR(prID, lane.Branch, candSHA, baseSHA, "proposed", lane.Provenance)
		pr.LaneIDs = appendUniqueStr(pr.LaneIDs, lane.LaneID)
		if lane.TaskID != "" {
			pr.TaskIDs = appendUniqueStr(pr.TaskIDs, lane.TaskID)
		}
		if lane.IntentAnchor != "" {
			pr.IntentRefs = appendUniqueStr(pr.IntentRefs, lane.IntentAnchor)
		}
		pr.EvidenceReadiness = mergeEvidenceReadiness(pr.EvidenceReadiness, lane.EvidenceReadiness)
	}

	if govArtifact != nil && govArtifact.CandidateBinding != nil && govArtifact.CandidateBinding.CandidateSHA != "" && len(byBranch) == 0 {
		prID := "pr:candidate:" + shortSHA(govArtifact.CandidateBinding.CandidateSHA)
		pr := ensurePR(prID, "", govArtifact.CandidateBinding.CandidateSHA, govArtifact.CandidateBinding.BaseSHA, "proposed", govArtifact.Provenance)
		pr.EvidenceReadiness.CandidateSHA = govArtifact.CandidateBinding.CandidateSHA
		pr.EvidenceReadiness.MatchesHeadSHA = govArtifact.CandidateBinding.MatchesHeadSHA
		pr.EvidenceReadiness.ProofRefs = appendUniqueStr(pr.EvidenceReadiness.ProofRefs, govArtifact.CanonicalID)
		if govArtifact.EpistemicState == "verified" {
			pr.EvidenceReadiness.Status = "verified_current"
			pr.EvidenceReadiness.VerifiedCount = 1
		} else if govArtifact.EpistemicState == "failed" {
			pr.EvidenceReadiness.Status = "failed_or_contradictory"
			pr.EvidenceReadiness.FailedCount = 1
		} else if govArtifact.EpistemicState == "stale" {
			pr.EvidenceReadiness.Status = "stale_candidate"
			pr.EvidenceReadiness.StaleCount = 1
		}
	}

	for _, pr := range byBranch {
		for _, bl := range blockers {
			if intersectsStrings(pr.LaneIDs, bl.AffectedLaneIDs) || intersectsStrings(pr.TaskIDs, bl.AffectedTaskIDs) {
				pr.BlockerIDs = appendUniqueStr(pr.BlockerIDs, bl.BlockerID)
			}
		}
		sort.Strings(pr.TaskIDs)
		sort.Strings(pr.LaneIDs)
		sort.Strings(pr.IntentRefs)
		sort.Strings(pr.BlockerIDs)
		if len(pr.BlockerIDs) > 0 {
			pr.Disclosure = fmt.Sprintf("Proposed branch %s has %d observed convergence blocker(s); remains proposed (not accepted).", fallbackStr(pr.Branch, pr.PRID), len(pr.BlockerIDs))
		} else if pr.EvidenceReadiness.Status == "verified_current" {
			pr.Disclosure = fmt.Sprintf("Proposed branch %s carries verified candidate evidence matching HEAD %s; publication still requires Decapod validation.", fallbackStr(pr.Branch, pr.PRID), shortSHA(headSHA))
		} else {
			pr.Disclosure = fmt.Sprintf("Proposed branch %s is not yet verified for HEAD %s.", fallbackStr(pr.Branch, pr.PRID), shortSHA(headSHA))
		}
	}

	out := make([]AtlasProspectivePR, 0, len(byBranch))
	for _, pr := range byBranch {
		out = append(out, *pr)
	}
	return out
}

func collectAtlasUnknowns(sc Scene, lanes []AtlasWorktreeLane) []UnknownDisclosure {
	var out []UnknownDisclosure
	for _, col := range sc.Collections {
		if col.Truncated {
			out = append(out, UnknownDisclosure{
				UnknownID:   fmt.Sprintf("unknown:truncated:%s", col.Table),
				Kind:        "truncated_table",
				Coverage:    CoverageTruncated,
				Description: fmt.Sprintf("Table %s returned %d of %d rows; unreturned rows may affect concurrent overlap or custody counts.", col.Table, col.ReturnedRows, col.TotalRows),
			})
		} else if col.Coverage == CoverageMissing && (col.Table == "authoring_bindings" || col.Table == "tasks" || col.Table == "task_verification") {
			out = append(out, UnknownDisclosure{
				UnknownID:   fmt.Sprintf("unknown:missing:%s", col.Table),
				Kind:        "partial_observation",
				Coverage:    CoverageMissing,
				Description: fmt.Sprintf("Required custody/verification table %s is absent from the observed SQLite database.", col.Table),
			})
		}
	}
	for _, l := range lanes {
		for idx, u := range l.Uncertainty {
			out = append(out, UnknownDisclosure{
				UnknownID:   fmt.Sprintf("unknown:lane:%s:%d", l.LaneID, idx),
				Kind:        "partial_observation",
				Coverage:    CoveragePartial,
				Description: u,
				AffectedIDs: []string{l.LaneID},
			})
		}
	}
	return out
}

func buildAvailableScopes(
	lanes []AtlasWorktreeLane,
	tasksByID map[string]SceneEntity,
	agentsByID map[string]SceneEntity,
	prs []AtlasProspectivePR,
) AtlasAvailableScopes {
	out := AtlasAvailableScopes{
		Tasks:          []AtlasScopeOption{},
		Agents:         []AtlasScopeOption{},
		Workspaces:     []AtlasScopeOption{},
		ProspectivePRs: []AtlasScopeOption{},
	}

	taskSeen := map[string]bool{}
	agentSeen := map[string]bool{}
	wsSeen := map[string]bool{}

	for tid, t := range tasksByID {
		taskSeen[tid] = true
		out.Tasks = append(out.Tasks, AtlasScopeOption{
			ID:         tid,
			Label:      fallbackStr(t.Label, tid),
			Detail:     t.Subtitle,
			StateClass: taskStateClass(t.EpistemicState),
		})
	}
	for aid, a := range agentsByID {
		agentSeen[aid] = true
		out.Agents = append(out.Agents, AtlasScopeOption{
			ID:         aid,
			Label:      aid,
			Detail:     a.Subtitle,
			StateClass: "live",
		})
	}
	for _, l := range lanes {
		if l.TaskID != "" && !taskSeen[l.TaskID] {
			taskSeen[l.TaskID] = true
			out.Tasks = append(out.Tasks, AtlasScopeOption{
				ID:         l.TaskID,
				Label:      fallbackStr(l.TaskTitle, l.TaskID),
				Detail:     l.CustodyState,
				StateClass: l.StateClass,
			})
		}
		if l.ActorID != "" && !agentSeen[l.ActorID] {
			agentSeen[l.ActorID] = true
			out.Agents = append(out.Agents, AtlasScopeOption{
				ID:         l.ActorID,
				Label:      l.ActorID,
				Detail:     l.CustodyState,
				StateClass: l.StateClass,
			})
		}
		if l.WorkspaceID != "" && !wsSeen[l.WorkspaceID] {
			wsSeen[l.WorkspaceID] = true
			out.Workspaces = append(out.Workspaces, AtlasScopeOption{
				ID:         l.WorkspaceID,
				Label:      fallbackStr(l.Branch, l.WorkspaceID),
				Detail:     fmt.Sprintf("%s (%s)", l.ActorID, l.CustodyState),
				StateClass: l.StateClass,
			})
		}
	}
	for _, pr := range prs {
		out.ProspectivePRs = append(out.ProspectivePRs, AtlasScopeOption{
			ID:         pr.PRID,
			Label:      fallbackStr(pr.Branch, pr.PRID),
			Detail:     pr.EvidenceReadiness.Status,
			StateClass: pr.StateClass,
		})
	}

	sortOpts := func(opts []AtlasScopeOption) {
		sort.Slice(opts, func(i, j int) bool { return opts[i].ID < opts[j].ID })
	}
	sortOpts(out.Tasks)
	sortOpts(out.Agents)
	sortOpts(out.Workspaces)
	sortOpts(out.ProspectivePRs)
	return out
}

func applyAtlasScopeFilter(
	kind AtlasScopeKind,
	scopeID, repoName string,
	lanes []AtlasWorktreeLane,
	components []AtlasComponentSurface,
	deps []AtlasDependencyRelation,
	resources []AtlasResourceContention,
	edges []AtlasCoordinationEdge,
	blockers []AtlasConvergenceBlocker,
	prs []AtlasProspectivePR,
) ([]AtlasWorktreeLane, []AtlasComponentSurface, []AtlasDependencyRelation, []AtlasResourceContention, []AtlasCoordinationEdge, []AtlasConvergenceBlocker, []AtlasProspectivePR, string, bool) {
	if kind == AtlasScopeRepository || scopeID == "" {
		lbl := fallbackStr(repoName, "repository")
		if kind != AtlasScopeRepository && scopeID == "" {
			lbl = string(kind) + " (all)"
		}
		return nonNilLanes(lanes), nonNilComponents(components), nonNilDeps(deps), nonNilResources(resources), nonNilEdges(edges), nonNilBlockers(blockers), nonNilPRs(prs), lbl, true
	}

	fLanes := []AtlasWorktreeLane{}
	fComps := []AtlasComponentSurface{}
	fDeps := []AtlasDependencyRelation{}
	fRes := []AtlasResourceContention{}
	fEdges := []AtlasCoordinationEdge{}
	fBlockers := []AtlasConvergenceBlocker{}
	fPRs := []AtlasProspectivePR{}

	matchedLaneIDs := map[string]bool{}
	matchedTaskIDs := map[string]bool{}
	matchedActors := map[string]bool{}
	matchedWorkspaces := map[string]bool{}
	matched := false
	label := scopeID

	switch kind {
	case AtlasScopeTask:
		for _, l := range lanes {
			if l.TaskID == scopeID || l.TaskCanonicalID == scopeID {
				fLanes = append(fLanes, l)
				matchedLaneIDs[l.LaneID] = true
				matchedTaskIDs[l.TaskID] = true
				if l.ActorID != "" {
					matchedActors[l.ActorID] = true
				}
				if l.WorkspaceID != "" {
					matchedWorkspaces[l.WorkspaceID] = true
				}
				if l.TaskTitle != "" {
					label = l.TaskTitle
				}
				matched = true
			}
		}
	case AtlasScopeAgent:
		for _, l := range lanes {
			hit := l.ActorID == scopeID
			if !hit {
				for _, p := range l.SecondaryParticipants {
					if p.ActorID == scopeID {
						hit = true
						break
					}
				}
			}
			if hit {
				fLanes = append(fLanes, l)
				matchedLaneIDs[l.LaneID] = true
				if l.TaskID != "" {
					matchedTaskIDs[l.TaskID] = true
				}
				matchedActors[scopeID] = true
				if l.WorkspaceID != "" {
					matchedWorkspaces[l.WorkspaceID] = true
				}
				matched = true
			}
		}
	case AtlasScopeWorkspace:
		for _, l := range lanes {
			if l.WorkspaceID == scopeID || l.WorktreeID == scopeID || l.Branch == scopeID || l.LaneID == scopeID {
				fLanes = append(fLanes, l)
				matchedLaneIDs[l.LaneID] = true
				if l.TaskID != "" {
					matchedTaskIDs[l.TaskID] = true
				}
				if l.ActorID != "" {
					matchedActors[l.ActorID] = true
				}
				if l.WorkspaceID != "" {
					matchedWorkspaces[l.WorkspaceID] = true
				}
				if l.Branch != "" {
					label = l.Branch
				}
				matched = true
			}
		}
	case AtlasScopeProspectivePR:
		for _, pr := range prs {
			if pr.PRID == scopeID || pr.Branch == scopeID || (pr.CandidateSHA != "" && strings.EqualFold(pr.CandidateSHA, scopeID)) {
				fPRs = append(fPRs, pr)
				for _, lid := range pr.LaneIDs {
					matchedLaneIDs[lid] = true
				}
				for _, tid := range pr.TaskIDs {
					matchedTaskIDs[tid] = true
				}
				if pr.Branch != "" {
					label = pr.Branch
				}
				matched = true
			}
		}
		for _, l := range lanes {
			if matchedLaneIDs[l.LaneID] || (l.TaskID != "" && matchedTaskIDs[l.TaskID]) {
				fLanes = append(fLanes, l)
				if l.ActorID != "" {
					matchedActors[l.ActorID] = true
				}
				if l.WorkspaceID != "" {
					matchedWorkspaces[l.WorkspaceID] = true
				}
			}
		}
	}

	for _, c := range components {
		keep := false
		for _, occ := range c.Occupants {
			if matchedLaneIDs[occ.LaneID] || matchedTaskIDs[occ.TaskID] || (kind == AtlasScopeAgent && occ.ActorID == scopeID) || matchedWorkspaces[occ.WorkspaceID] {
				keep = true
				break
			}
		}
		if keep {
			fComps = append(fComps, c)
		}
	}

	for _, d := range deps {
		if matchedLaneIDs[d.FromLaneID] || matchedLaneIDs[d.ToLaneID] || matchedTaskIDs[d.FromTaskID] || matchedTaskIDs[d.ToTaskID] || matchedTaskIDs[d.SharedTargetID] {
			fDeps = append(fDeps, d)
		}
	}

	for _, r := range resources {
		keep := false
		if r.CurrentHolder != nil {
			h := r.CurrentHolder
			if matchedTaskIDs[h.TaskID] || (kind == AtlasScopeAgent && h.ActorID == scopeID) || matchedWorkspaces[h.WorkspaceID] {
				keep = true
			}
		}
		if !keep {
			for _, c := range r.Contenders {
				if matchedTaskIDs[c.TaskID] || (kind == AtlasScopeAgent && c.ActorID == scopeID) || matchedWorkspaces[c.WorkspaceID] {
					keep = true
					break
				}
			}
		}
		if !keep {
			for _, tr := range r.Transfers {
				if matchedTaskIDs[tr.FromTaskID] || matchedTaskIDs[tr.ToTaskID] || (kind == AtlasScopeAgent && (tr.FromActorID == scopeID || tr.ToActorID == scopeID)) {
					keep = true
					break
				}
			}
		}
		if keep {
			fRes = append(fRes, r)
			matched = true
		}
	}

	for _, e := range edges {
		if matchedLaneIDs[e.FromID] || matchedLaneIDs[e.ToID] || matchedTaskIDs[e.FromID] || matchedTaskIDs[e.ToID] ||
			(kind == AtlasScopeAgent && (e.FromActor == scopeID || e.ToActor == scopeID)) {
			fEdges = append(fEdges, e)
			matched = true
		}
	}

	for _, b := range blockers {
		if intersectsMap(b.AffectedLaneIDs, matchedLaneIDs) || intersectsMap(b.AffectedTaskIDs, matchedTaskIDs) ||
			(kind == AtlasScopeAgent && containsString(b.AffectedActorIDs, scopeID)) ||
			intersectsMap(b.AffectedWorkspaceIDs, matchedWorkspaces) {
			fBlockers = append(fBlockers, b)
		}
	}

	if kind != AtlasScopeProspectivePR {
		for _, pr := range prs {
			if intersectsMap(pr.LaneIDs, matchedLaneIDs) || intersectsMap(pr.TaskIDs, matchedTaskIDs) {
				fPRs = append(fPRs, pr)
			}
		}
	}

	return fLanes, fComps, fDeps, fRes, fEdges, fBlockers, fPRs, label, matched
}

func collectRetainedIntents(existing []string, lanes []AtlasWorktreeLane, prs []AtlasProspectivePR, obligations []SceneEntity) []string {
	out := []string{}
	for _, ref := range existing {
		if s := strings.TrimSpace(ref); s != "" {
			out = appendUniqueStr(out, s)
		}
	}
	for _, l := range lanes {
		if l.IntentAnchor != "" {
			out = appendUniqueStr(out, l.IntentAnchor)
		}
	}
	for _, pr := range prs {
		for _, ref := range pr.IntentRefs {
			out = appendUniqueStr(out, ref)
		}
	}
	if len(out) == 0 {
		for _, ob := range obligations {
			if ref := firstStr(ob.Fields, "intent_ref"); ref != "" {
				out = appendUniqueStr(out, ref)
			}
		}
	}
	sort.Strings(out)
	return out
}

func collectRetainedEvidence(existing []string, lanes []AtlasWorktreeLane, prs []AtlasProspectivePR, blockers []AtlasConvergenceBlocker, govArtifact *SceneEntity) []string {
	out := []string{}
	for _, ref := range existing {
		if s := strings.TrimSpace(ref); s != "" {
			out = appendUniqueStr(out, s)
		}
	}
	for _, l := range lanes {
		for _, ref := range l.EvidenceReadiness.ProofRefs {
			out = appendUniqueStr(out, ref)
		}
	}
	for _, pr := range prs {
		for _, ref := range pr.EvidenceReadiness.ProofRefs {
			out = appendUniqueStr(out, ref)
		}
	}
	if len(out) == 0 && govArtifact != nil {
		out = appendUniqueStr(out, govArtifact.CanonicalID)
	}
	_ = blockers
	sort.Strings(out)
	return out
}

func computeAtlasSummary(
	lanes []AtlasWorktreeLane,
	components []AtlasComponentSurface,
	deps []AtlasDependencyRelation,
	resources []AtlasResourceContention,
	edges []AtlasCoordinationEdge,
	blockers []AtlasConvergenceBlocker,
) AtlasSummary {
	sum := AtlasSummary{
		TotalLanes:           len(lanes),
		ConvergenceBlockers:  len(blockers),
		ProductivityInferred: false,
	}
	actorSet := map[string]bool{}
	for _, l := range lanes {
		if l.GrantsExclusiveCustody {
			sum.AdmittedExclusiveLanes++
		}
		if l.RecordKind == "authoring_binding" && l.StateClass == "live" {
			sum.ActiveWorktrees++
		}
		if l.ActorID != "" && (l.StateClass == "live" || l.StateClass == "proposed") {
			actorSet[l.ActorID] = true
		}
		if containsString(l.HygieneMarkers, "outdated_session") {
			sum.OutdatedSessions++
		}
		if containsString(l.HygieneMarkers, "abandoned_worktree") {
			sum.AbandonedWorktrees++
		}
		if containsString(l.HygieneMarkers, "duplicate_claim") {
			sum.DuplicateClaims++
		}
		if l.RecordKind == "authoring_binding" || l.RecordKind == "task_custody_only" {
			if l.EvidenceReadiness.Status == "verified_current" {
				sum.EvidenceReadyLanes++
			} else {
				sum.EvidenceIncompleteLanes++
			}
		}
	}
	sum.ConcurrentAgents = len(actorSet)

	for _, c := range components {
		if c.OverlapClassification == "concurrent_component_overlap" || c.OverlapClassification == "custody_conflict" {
			sum.ConcurrentComponents++
		}
	}
	for _, d := range deps {
		switch d.Kind {
		case "custody_conflict", "duplicate_claim_overlap":
			sum.CustodyConflicts++
		case "advisory_overlap":
			sum.AdvisoryOverlaps++
		case "clean_shared_dependency":
			sum.CleanSharedDependencies++
		}
	}
	for _, r := range resources {
		if r.ContentionState == "contended_admitted_and_waiting" || r.ContentionState == "contended_conflict" || r.ContentionState == "expired_stranded" {
			sum.ResourceContentions++
		}
	}
	for _, e := range edges {
		switch e.Kind {
		case "fenced_handoff", "custody_supersession":
			sum.HandoffEdges++
		case "consultation":
			sum.ConsultationEdges++
		}
	}
	return sum
}

func FixtureAgentAtlas(base Scene, opts AtlasOptions) AtlasResponse {
	now := opts.Now
	if now.IsZero() {
		now = time.Date(2026, 12, 10, 12, 0, 0, 0, time.UTC)
	}
	futureExp := now.Add(2 * time.Hour).Format(time.RFC3339)
	pastExp := now.Add(-2 * time.Hour).Format(time.RFC3339)
	headSHA := "9999aaaa00001111222233334444555566667777"
	repo := "darkmatter-fixture"
	rev2 := int64(2)
	rev4 := int64(4)
	gen1 := int64(1)
	gen2 := int64(2)
	gen3 := int64(3)
	matchTrue := true
	matchFalse := false

	fix := Scene{
		SchemaVersion: SceneSchemaVersion,
		GeneratedAt:   now.Format(time.RFC3339),
		ObservedAt:    now.Format(time.RFC3339),
		Source: ObservationSource{
			Mode:            "fixture",
			RepoScope:       repo,
			RepositoryName:  "darkmatter-fixture",
			Branch:          "main",
			ObservedHeadSHA: headSHA,
			ReadOnly:        true,
			Coverage:        CoverageObserved,
			Notice:          "FIXTURE: deterministic adversarial Agent & Worktree Atlas scenario.",
		},
		Entities: []SceneEntity{

			{
				Key:             RecordKey{Kind: "task", RepoScope: repo, ID: "T-base-schema"},
				Label:           "Canonical storage schema contract",
				Stratum:         StratumGrowth,
				Authority:       AuthorityAuthoritativeOperational,
				Coverage:        CoverageObserved,
				EpistemicState:  "done",
				Revision:        &rev2,
				LeaseGeneration: &gen1,
				TaskCustody:     &TaskCustodyDetails{PrimaryCustody: "agent-foundation", LeaseLifecycle: "released", IntentAnchor: "intent:atlas-core"},
				Provenance:      ProvenanceRef{Carrier: "sqlite_table", SourceLocation: "tasks", PrimaryKey: "T-base-schema"},
				Fields:          map[string]any{"status": "done", "component": "internal/schema"},
			},

			{
				Key:             RecordKey{Kind: "task", RepoScope: repo, ID: "T-router-auth"},
				Label:           "Enforce loopback auth on router",
				Stratum:         StratumGrowth,
				Authority:       AuthorityAuthoritativeOperational,
				Coverage:        CoverageObserved,
				EpistemicState:  "in_progress",
				Revision:        &rev4,
				LeaseGeneration: &gen2,
				TaskCustody: &TaskCustodyDetails{
					PrimaryCustody:       "agent-alpha",
					AuthoredOwner:        "advisory-lead",
					SecondaryOwners:      []TaskOwnerRef{{OwnerRowID: "own-1", AgentID: "agent-observer", ClaimType: "secondary"}},
					ResolvedDependencies: []string{"T-base-schema"},
					LeaseLifecycle:       "claimed",
					LeaseExpiresAt:       futureExp,
					IntentAnchor:         "intent:atlas-auth",
				},
				Provenance: ProvenanceRef{Carrier: "sqlite_table", SourceLocation: "tasks", PrimaryKey: "T-router-auth"},
				Fields:     map[string]any{"status": "in_progress", "component": "internal/router"},
			},
			{
				Key:             RecordKey{Kind: "task", RepoScope: repo, ID: "T-router-cache"},
				Label:           "Add no-store cache headers to router",
				Stratum:         StratumGrowth,
				Authority:       AuthorityAuthoritativeOperational,
				Coverage:        CoverageObserved,
				EpistemicState:  "in_progress",
				Revision:        &rev2,
				LeaseGeneration: &gen3,
				TaskCustody: &TaskCustodyDetails{
					PrimaryCustody:       "agent-beta",
					ResolvedDependencies: []string{"T-base-schema"},
					LeaseLifecycle:       "reclaimed",
					LeaseExpiresAt:       futureExp,
					IntentAnchor:         "intent:atlas-cache",
				},
				Provenance: ProvenanceRef{Carrier: "sqlite_table", SourceLocation: "tasks", PrimaryKey: "T-router-cache"},
				Fields:     map[string]any{"status": "in_progress", "component": "internal/router"},
			},

			{
				Key:             RecordKey{Kind: "task", RepoScope: repo, ID: "T-dup-conflict"},
				Label:           "Reconcile conflicting custody bindings",
				Stratum:         StratumGrowth,
				Authority:       AuthorityAuthoritativeOperational,
				Coverage:        CoverageObserved,
				EpistemicState:  "in_progress",
				Revision:        &rev2,
				LeaseGeneration: &gen2,
				TaskCustody: &TaskCustodyDetails{
					PrimaryCustody: "agent-gamma",
					LeaseLifecycle: "extended",
					LeaseExpiresAt: futureExp,
					IntentAnchor:   "intent:atlas-conflict",
				},
				Provenance: ProvenanceRef{Carrier: "sqlite_table", SourceLocation: "tasks", PrimaryKey: "T-dup-conflict"},
				Fields:     map[string]any{"status": "in_progress", "component": "internal/custody"},
			},

			{
				Key:             RecordKey{Kind: "task", RepoScope: repo, ID: "T-expired-lease"},
				Label:           "Stranded migration checkpoint",
				Stratum:         StratumGrowth,
				Authority:       AuthorityAuthoritativeOperational,
				Coverage:        CoverageObserved,
				EpistemicState:  "in_progress",
				Revision:        &rev2,
				LeaseGeneration: &gen1,
				TaskCustody: &TaskCustodyDetails{
					PrimaryCustody: "agent-stranded",
					LeaseLifecycle: "expired",
					LeaseExpiresAt: pastExp,
					IntentAnchor:   "intent:atlas-migration",
				},
				Provenance: ProvenanceRef{Carrier: "sqlite_table", SourceLocation: "tasks", PrimaryKey: "T-expired-lease"},
				Fields:     map[string]any{"status": "in_progress", "component": "internal/migration"},
			},

			{
				Key:             RecordKey{Kind: "task", RepoScope: repo, ID: "T-secondary-only"},
				Label:           "Unassigned task with secondary observer",
				Stratum:         StratumGrowth,
				Authority:       AuthorityAuthoritativeOperational,
				Coverage:        CoverageObserved,
				EpistemicState:  "open",
				Revision:        &rev2,
				LeaseGeneration: &gen1,
				TaskCustody: &TaskCustodyDetails{
					PrimaryCustody:  "",
					AuthoredOwner:   "advisory-architect",
					SecondaryOwners: []TaskOwnerRef{{OwnerRowID: "own-2", AgentID: "agent-observer", ClaimType: "secondary"}},
					IntentAnchor:    "intent:atlas-unclaimed",
				},
				Provenance: ProvenanceRef{Carrier: "sqlite_table", SourceLocation: "tasks", PrimaryKey: "T-secondary-only"},
				Fields:     map[string]any{"status": "open", "component": "internal/docs"},
			},

			{
				Key:             RecordKey{Kind: "authoring_binding", RepoScope: repo, ID: "wt-alpha-router"},
				Label:           "agent/agent-alpha/T-router-auth",
				Stratum:         StratumGrowth,
				Authority:       AuthorityAuthoritativeOperational,
				Coverage:        CoverageObserved,
				EpistemicState:  "active",
				LeaseGeneration: &gen2,
				Provenance:      ProvenanceRef{Carrier: "sqlite_table", SourceLocation: "authoring_bindings", PrimaryKey: "wt-alpha-router"},
				Fields:          map[string]any{"task_id": "T-router-auth", "agent_id": "agent-alpha", "branch": "agent/agent-alpha/T-router-auth"},
			},
			{
				Key:             RecordKey{Kind: "authoring_binding", RepoScope: repo, ID: "wt-beta-router"},
				Label:           "agent/agent-beta/T-router-cache",
				Stratum:         StratumGrowth,
				Authority:       AuthorityAuthoritativeOperational,
				Coverage:        CoverageObserved,
				EpistemicState:  "active",
				LeaseGeneration: &gen3,
				Provenance:      ProvenanceRef{Carrier: "sqlite_table", SourceLocation: "authoring_bindings", PrimaryKey: "wt-beta-router"},
				Fields:          map[string]any{"task_id": "T-router-cache", "agent_id": "agent-beta", "branch": "agent/agent-beta/T-router-cache"},
			},
			{
				Key:             RecordKey{Kind: "authoring_binding", RepoScope: repo, ID: "wt-prior-cache"},
				Label:           "agent/agent-alpha/T-router-cache-prior",
				Stratum:         StratumGrowth,
				Authority:       AuthorityAuthoritativeOperational,
				Coverage:        CoverageObserved,
				EpistemicState:  "mismatched_fence",
				LeaseGeneration: &gen1,
				Provenance:      ProvenanceRef{Carrier: "sqlite_table", SourceLocation: "authoring_bindings", PrimaryKey: "wt-prior-cache"},
				Fields:          map[string]any{"task_id": "T-router-cache", "agent_id": "agent-alpha", "branch": "agent/agent-alpha/T-router-cache-prior"},
			},
			{
				Key:             RecordKey{Kind: "authoring_binding", RepoScope: repo, ID: "wt-dup-a"},
				Label:           "agent/agent-gamma/dup-a",
				Stratum:         StratumGrowth,
				Authority:       AuthorityAuthoritativeOperational,
				Coverage:        CoverageObserved,
				EpistemicState:  "active",
				LeaseGeneration: &gen2,
				Provenance:      ProvenanceRef{Carrier: "sqlite_table", SourceLocation: "authoring_bindings", PrimaryKey: "wt-dup-a"},
				Fields:          map[string]any{"task_id": "T-dup-conflict", "agent_id": "agent-gamma", "branch": "agent/agent-gamma/dup-a"},
			},
			{
				Key:             RecordKey{Kind: "authoring_binding", RepoScope: repo, ID: "wt-dup-b"},
				Label:           "agent/agent-gamma/dup-b",
				Stratum:         StratumGrowth,
				Authority:       AuthorityAuthoritativeOperational,
				Coverage:        CoverageObserved,
				EpistemicState:  "active",
				LeaseGeneration: &gen2,
				Provenance:      ProvenanceRef{Carrier: "sqlite_table", SourceLocation: "authoring_bindings", PrimaryKey: "wt-dup-b"},
				Fields:          map[string]any{"task_id": "T-dup-conflict", "agent_id": "agent-gamma", "branch": "agent/agent-gamma/dup-b"},
			},
			{
				Key:             RecordKey{Kind: "authoring_binding", RepoScope: repo, ID: "wt-expired"},
				Label:           "agent/agent-stranded/migration",
				Stratum:         StratumGrowth,
				Authority:       AuthorityAuthoritativeOperational,
				Coverage:        CoverageObserved,
				EpistemicState:  "active",
				LeaseGeneration: &gen1,
				Provenance:      ProvenanceRef{Carrier: "sqlite_table", SourceLocation: "authoring_bindings", PrimaryKey: "wt-expired"},
				Fields:          map[string]any{"task_id": "T-expired-lease", "agent_id": "agent-stranded", "branch": "agent/agent-stranded/migration"},
			},
			{
				Key:             RecordKey{Kind: "authoring_binding", RepoScope: repo, ID: "wt-abandoned-done"},
				Label:           "agent/agent-foundation/done-leftover",
				Stratum:         StratumGrowth,
				Authority:       AuthorityAuthoritativeOperational,
				Coverage:        CoverageObserved,
				EpistemicState:  "active",
				LeaseGeneration: &gen1,
				Provenance:      ProvenanceRef{Carrier: "sqlite_table", SourceLocation: "authoring_bindings", PrimaryKey: "wt-abandoned-done"},
				Fields:          map[string]any{"task_id": "T-base-schema", "agent_id": "agent-foundation", "branch": "agent/agent-foundation/done-leftover"},
			},

			{
				Key:            RecordKey{Kind: "decision_session", RepoScope: repo, ID: "sess-outdated-1"},
				Label:          "Prior routing decision session",
				Stratum:        StratumRoot,
				Authority:      AuthorityImmutableHistory,
				Coverage:       CoverageObserved,
				EpistemicState: "expired",
				UpdatedAt:      pastExp,
				Provenance:     ProvenanceRef{Carrier: "sqlite_table", SourceLocation: "sessions", PrimaryKey: "sess-outdated-1"},
				Fields:         map[string]any{"status": "expired", "actor": "agent-alpha", "is_workspace": false},
			},

			{
				Key:            RecordKey{Kind: "agent", RepoScope: repo, ID: "agent-advisory-only"},
				Label:          "agent-advisory-only",
				Stratum:        StratumGrowth,
				Authority:      AuthorityAuthoritativeOperational,
				Coverage:       CoverageObserved,
				EpistemicState: "idle",
				Provenance:     ProvenanceRef{Carrier: "sqlite_table", SourceLocation: "agents", PrimaryKey: "agent-advisory-only"},
				Fields:         map[string]any{"trust_level": "basic", "status": "idle"},
			},
			{
				Key:            RecordKey{Kind: "agent", RepoScope: repo, ID: "agent-stranded"},
				Label:          "agent-stranded",
				Stratum:        StratumGrowth,
				Authority:      AuthorityAuthoritativeOperational,
				Coverage:       CoverageObserved,
				EpistemicState: "stale",
				Provenance:     ProvenanceRef{Carrier: "sqlite_table", SourceLocation: "agents", PrimaryKey: "agent-stranded"},
				Fields:         map[string]any{"trust_level": "basic", "status": "stale"},
			},

			{
				Key:              RecordKey{Kind: "task_verification", RepoScope: repo, ID: "T-router-auth"},
				Label:            "verify:T-router-auth (verified)",
				Stratum:          StratumLivingObject,
				Authority:        AuthorityArtifactRef,
				Coverage:         CoverageObserved,
				EpistemicState:   "verified",
				CandidateBinding: &CandidateBinding{CandidateSHA: headSHA, BindingSource: "task_verification.verification_artifacts", MatchesHeadSHA: &matchTrue},
				Provenance:       ProvenanceRef{Carrier: "sqlite_table", SourceLocation: "task_verification", PrimaryKey: "T-router-auth"},
			},
			{
				Key:              RecordKey{Kind: "task_verification", RepoScope: repo, ID: "T-router-cache"},
				Label:            "verify:T-router-cache (stale)",
				Stratum:          StratumLivingObject,
				Authority:        AuthorityArtifactRef,
				Coverage:         CoverageObserved,
				EpistemicState:   "stale",
				CandidateBinding: &CandidateBinding{CandidateSHA: "1111222233334444555566667777888899990000", BindingSource: "task_verification.verification_artifacts", MatchesHeadSHA: &matchFalse},
				Provenance:       ProvenanceRef{Carrier: "sqlite_table", SourceLocation: "task_verification", PrimaryKey: "T-router-cache"},
			},

			{
				Key:            RecordKey{Kind: "action_witness", RepoScope: repo, ID: "action_admission_decision:res-1-alpha"},
				Label:          "action_admission_decision:res-1-alpha",
				Stratum:        StratumGrowth,
				Authority:      AuthorityImmutableHistory,
				Coverage:       CoverageObserved,
				EpistemicState: "admitted",
				CreatedAt:      now.Add(-10 * time.Minute).Format(time.RFC3339),
				Provenance:     ProvenanceRef{Carrier: "sqlite_table", SourceLocation: "request_dedupe", PrimaryKey: "action_admission_decision:res-1-alpha"},
				Fields: map[string]any{
					"resource_id":      "res:release-signing-key",
					"resource_kind":    "exclusive_resource",
					"reservation_mode": "enforced_exclusive_reservation",
					"admission_status": "admitted",
					"task_id":          "T-router-auth",
					"actor":            "agent-alpha",
					"worktree_id":      "wt-alpha-router",
					"branch":           "agent/agent-alpha/T-router-auth",
					"lease_generation": float64(2),
				},
			},
			{
				Key:            RecordKey{Kind: "action_witness", RepoScope: repo, ID: "action_admission_decision:res-1-beta"},
				Label:          "action_admission_decision:res-1-beta",
				Stratum:        StratumGrowth,
				Authority:      AuthorityImmutableHistory,
				Coverage:       CoverageObserved,
				EpistemicState: "denied",
				CreatedAt:      now.Add(-5 * time.Minute).Format(time.RFC3339),
				Provenance:     ProvenanceRef{Carrier: "sqlite_table", SourceLocation: "request_dedupe", PrimaryKey: "action_admission_decision:res-1-beta"},
				Fields: map[string]any{
					"resource_id":      "res:release-signing-key",
					"resource_kind":    "exclusive_resource",
					"reservation_mode": "enforced_exclusive_reservation",
					"admission_status": "denied",
					"task_id":          "T-router-cache",
					"actor":            "agent-beta",
					"worktree_id":      "wt-beta-router",
					"branch":           "agent/agent-beta/T-router-cache",
					"lease_generation": float64(3),
					"reason":           "Exclusive reservation currently held by T-router-auth (lease_generation=2).",
				},
			},
			{
				Key:            RecordKey{Kind: "action_witness", RepoScope: repo, ID: "action_admission_decision:res-1-stranded"},
				Label:          "action_admission_decision:res-1-stranded",
				Stratum:        StratumGrowth,
				Authority:      AuthorityImmutableHistory,
				Coverage:       CoverageObserved,
				EpistemicState: "stranded_session",
				CreatedAt:      pastExp,
				Provenance:     ProvenanceRef{Carrier: "sqlite_table", SourceLocation: "request_dedupe", PrimaryKey: "action_admission_decision:res-1-stranded"},
				Fields: map[string]any{
					"resource_id":      "res:release-signing-key",
					"resource_kind":    "exclusive_resource",
					"reservation_mode": "enforced_exclusive_reservation",
					"admission_status": "stranded_session",
					"task_id":          "T-expired-lease",
					"actor":            "agent-stranded",
					"worktree_id":      "wt-expired",
					"lease_generation": float64(1),
					"reason":           "Prior holder lease expired and session stranded.",
				},
			},

			{
				Key:            RecordKey{Kind: "source_component", RepoScope: repo, ID: "internal/unclaimed-pkg"},
				Label:          "internal/unclaimed-pkg",
				Stratum:        StratumGrowth,
				Authority:      AuthorityArtifactRef,
				Coverage:       CoverageObserved,
				EpistemicState: "observed",
				Provenance:     ProvenanceRef{Carrier: "derived_projection", SourceLocation: "git_tree", PrimaryKey: "internal/unclaimed-pkg"},
			},
		},
		Edges: []SceneEdge{
			{
				EdgeID:          "fk:task_dep:auth-base",
				FromCanonicalID: RecordKey{Kind: "task", RepoScope: repo, ID: "T-router-auth"}.CanonicalID(),
				ToCanonicalID:   RecordKey{Kind: "task", RepoScope: repo, ID: "T-base-schema"}.CanonicalID(),
				FromKey:         RecordKey{Kind: "task", RepoScope: repo, ID: "T-router-auth"},
				ToKey:           RecordKey{Kind: "task", RepoScope: repo, ID: "T-base-schema"},
				EdgeKind:        "depends_on_resolved",
				Basis:           BasisExplicitFK,
				Authority:       AuthorityAuthoritativeOperational,
				Resolved:        true,
			},
			{
				EdgeID:          "fk:task_dep:cache-base",
				FromCanonicalID: RecordKey{Kind: "task", RepoScope: repo, ID: "T-router-cache"}.CanonicalID(),
				ToCanonicalID:   RecordKey{Kind: "task", RepoScope: repo, ID: "T-base-schema"}.CanonicalID(),
				FromKey:         RecordKey{Kind: "task", RepoScope: repo, ID: "T-router-cache"},
				ToKey:           RecordKey{Kind: "task", RepoScope: repo, ID: "T-base-schema"},
				EdgeKind:        "depends_on_resolved",
				Basis:           BasisExplicitFK,
				Authority:       AuthorityAuthoritativeOperational,
				Resolved:        true,
			},
		},
		Events: []EventRecord{
			{
				Key:         RecordKey{Kind: "event", RepoScope: repo, ID: "ev-res-handoff-1"},
				CanonicalID: RecordKey{Kind: "event", RepoScope: repo, ID: "ev-res-handoff-1"}.CanonicalID(),
				RepoScope:   repo,
				Stream:      "workspace_lifecycle",
				Seq:         1,
				EventID:     "ev-res-handoff-1",
				TS:          now.Add(-15 * time.Minute).Format(time.RFC3339),
				SubjectKind: "resource",
				SubjectID:   "res:release-signing-key",
				EventType:   "resource.handoff",
				Actor:       "agent-alpha",
				Authority:   AuthorityImmutableHistory,
				Payload: map[string]any{
					"resource_id":           "res:release-signing-key",
					"from_actor":            "agent-stranded",
					"to_actor":              "agent-alpha",
					"from_task_id":          "T-expired-lease",
					"to_task_id":            "T-router-auth",
					"from_lease_generation": float64(1),
					"to_lease_generation":   float64(2),
				},
			},
			{
				Key:         RecordKey{Kind: "event", RepoScope: repo, ID: "ev-consult-1"},
				CanonicalID: RecordKey{Kind: "event", RepoScope: repo, ID: "ev-consult-1"}.CanonicalID(),
				RepoScope:   repo,
				Stream:      "context",
				Seq:         1,
				EventID:     "ev-consult-1",
				TS:          now.Add(-8 * time.Minute).Format(time.RFC3339),
				SubjectKind: "decision",
				SubjectID:   "T-router-auth",
				EventType:   "context.consulted",
				Actor:       "agent-beta",
				Authority:   AuthorityImmutableHistory,
				Payload: map[string]any{
					"actor":           "agent-beta",
					"consulted_actor": "agent-alpha",
					"target_id":       "T-router-auth",
				},
			},
		},
	}

	for i := range fix.Entities {
		fix.Entities[i].CanonicalID = fix.Entities[i].Key.CanonicalID()
	}
	if base.Source.TenantScope != "" {
		fix.Source.TenantScope = base.Source.TenantScope
	}
	fix.Source.SnapshotID = ComputeSnapshotID(fix)

	resp, _ := BuildAgentAtlas(fix, opts)
	return resp
}

func unwrapEventPayload(payload map[string]any) map[string]any {
	if payload == nil {
		return map[string]any{}
	}
	if nested, ok := payload["payload"].(map[string]any); ok {
		return nested
	}
	return payload
}

func classifyWitnessKind(reqID string) string {
	switch {
	case strings.HasPrefix(reqID, "action_admission_decision:"):
		return "action_admission_decision"
	case strings.HasPrefix(reqID, "action_reconcile_receipt:"):
		return "action_reconcile_receipt"
	default:
		return "action_execution_witness"
	}
}

func isTerminalTaskStatus(status string) bool {
	s := strings.ToLower(strings.TrimSpace(status))
	return s == "done" || s == "closed" || s == "completed" || s == "cancelled"
}

func isActiveLeaseLifecycle(lifecycle string) bool {
	switch strings.ToLower(strings.TrimSpace(lifecycle)) {
	case "claimed", "extended", "reclaimed":
		return true
	default:
		return false
	}
}

func isLeaseExpired(lifecycle, expiresAt string, now time.Time) bool {
	if strings.EqualFold(strings.TrimSpace(lifecycle), "expired") {
		return true
	}
	if strings.TrimSpace(expiresAt) == "" {
		return false
	}
	parsed, err := time.Parse(time.RFC3339, normalizeTimestamp(expiresAt))
	if err != nil {
		return false
	}
	return !parsed.After(now)
}

func int64PtrIfPositive(v int64) *int64 {
	if v <= 0 {
		return nil
	}
	cp := v
	return &cp
}

func hasSurfaceClaim(list []AtlasSurfaceClaim, compID string) bool {
	for _, s := range list {
		if s.ComponentID == compID {
			return true
		}
	}
	return false
}

func mergeAdmissionEffects(a, b []AtlasAdmissionEffect) []AtlasAdmissionEffect {
	seen := map[string]bool{}
	out := make([]AtlasAdmissionEffect, 0, len(a)+len(b))
	for _, item := range a {
		if !seen[item.RecordID] {
			seen[item.RecordID] = true
			out = append(out, item)
		}
	}
	for _, item := range b {
		if !seen[item.RecordID] {
			seen[item.RecordID] = true
			out = append(out, item)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].RecordID < out[j].RecordID })
	return out
}

func mergeEvidenceReadiness(a, b AtlasEvidenceReadiness) AtlasEvidenceReadiness {
	out := a
	out.VerifiedCount += b.VerifiedCount
	out.StaleCount += b.StaleCount
	out.FailedCount += b.FailedCount
	out.MissingCount += b.MissingCount
	for _, ref := range b.ProofRefs {
		out.ProofRefs = appendUniqueStr(out.ProofRefs, ref)
	}
	if out.CandidateSHA == "" {
		out.CandidateSHA = b.CandidateSHA
		out.MatchesHeadSHA = b.MatchesHeadSHA
	}
	switch {
	case out.FailedCount > 0 || b.Status == "failed_or_contradictory":
		out.Status = "failed_or_contradictory"
	case out.StaleCount > 0 || b.Status == "stale_candidate":
		out.Status = "stale_candidate"
	case out.VerifiedCount > 0 && out.MissingCount == 0 && b.Status == "verified_current":
		out.Status = "verified_current"
	case out.VerifiedCount > 0 || b.Status == "claimed_unverified":
		out.Status = "claimed_unverified"
	default:
		out.Status = "missing_evidence"
	}
	return out
}

func primaryLaneIDForTask(lanes []AtlasWorktreeLane) string {
	for _, l := range lanes {
		if l.GrantsExclusiveCustody {
			return l.LaneID
		}
	}
	if len(lanes) > 0 {
		return lanes[0].LaneID
	}
	return ""
}

func laneIDsForTasks(lanesByTask map[string][]AtlasWorktreeLane, taskIDs []string) []string {
	out := []string{}
	for _, tid := range taskIDs {
		for _, l := range lanesByTask[tid] {
			out = appendUniqueStr(out, l.LaneID)
		}
	}
	sort.Strings(out)
	return out
}

func taskStateClass(status string) string {
	switch strings.ToLower(strings.TrimSpace(status)) {
	case "done", "closed":
		return "accepted"
	case "in_progress", "blocked":
		return "live"
	default:
		return "proposed"
	}
}

func containsString(list []string, target string) bool {
	for _, s := range list {
		if s == target {
			return true
		}
	}
	return false
}

func nonEmptyStrings(vals ...string) []string {
	out := []string{}
	for _, v := range vals {
		if s := strings.TrimSpace(v); s != "" {
			out = appendUniqueStr(out, s)
		}
	}
	return out
}

func intersectsStrings(a, b []string) bool {
	for _, x := range a {
		for _, y := range b {
			if x == y {
				return true
			}
		}
	}
	return false
}

func intersectsMap(list []string, m map[string]bool) bool {
	for _, x := range list {
		if m[x] {
			return true
		}
	}
	return false
}

func nonNilStrings(s []string) []string {
	if s == nil {
		return []string{}
	}
	return s
}

func nonNilEffects(s []AtlasAdmissionEffect) []AtlasAdmissionEffect {
	if s == nil {
		return []AtlasAdmissionEffect{}
	}
	return s
}

func nonNilLanes(s []AtlasWorktreeLane) []AtlasWorktreeLane {
	if s == nil {
		return []AtlasWorktreeLane{}
	}
	return s
}

func nonNilComponents(s []AtlasComponentSurface) []AtlasComponentSurface {
	if s == nil {
		return []AtlasComponentSurface{}
	}
	return s
}

func nonNilDeps(s []AtlasDependencyRelation) []AtlasDependencyRelation {
	if s == nil {
		return []AtlasDependencyRelation{}
	}
	return s
}

func nonNilResources(s []AtlasResourceContention) []AtlasResourceContention {
	if s == nil {
		return []AtlasResourceContention{}
	}
	return s
}

func nonNilEdges(s []AtlasCoordinationEdge) []AtlasCoordinationEdge {
	if s == nil {
		return []AtlasCoordinationEdge{}
	}
	return s
}

func nonNilBlockers(s []AtlasConvergenceBlocker) []AtlasConvergenceBlocker {
	if s == nil {
		return []AtlasConvergenceBlocker{}
	}
	return s
}

func nonNilPRs(s []AtlasProspectivePR) []AtlasProspectivePR {
	if s == nil {
		return []AtlasProspectivePR{}
	}
	return s
}
