package scene

import (
	"context"
	"database/sql"
	"encoding/json"
	"math/rand"
	"os"
	"path/filepath"
	"testing"
	"time"

	_ "modernc.org/sqlite"
)

func TestBuildAgentAtlas_ConcurrentComponentModificationKeptDistinct(t *testing.T) {
	now := time.Date(2026, 12, 10, 12, 0, 0, 0, time.UTC)
	atlas := FixtureAgentAtlas(Scene{}, AtlasOptions{Scope: AtlasScopeRepository, Now: now})

	if atlas.SchemaVersion != AtlasSchemaVersion || !atlas.ReadOnly {
		t.Fatalf("unexpected atlas header: schema=%q read_only=%v", atlas.SchemaVersion, atlas.ReadOnly)
	}
	if atlas.Summary.ProductivityInferred {
		t.Fatalf("productivity must never be inferred from presence or event volume")
	}

	var routerComp *AtlasComponentSurface
	for i := range atlas.Components {
		if atlas.Components[i].ComponentID == "internal/router" {
			routerComp = &atlas.Components[i]
			break
		}
	}
	if routerComp == nil {
		t.Fatalf("expected internal/router component surface in atlas")
	}
	if routerComp.OverlapClassification != "concurrent_component_overlap" {
		t.Fatalf("expected concurrent_component_overlap on internal/router, got %q", routerComp.OverlapClassification)
	}
	if routerComp.DistinctActors != 2 {
		t.Fatalf("expected 2 distinct actors on internal/router, got %d", routerComp.DistinctActors)
	}
	if routerComp.DistinctWorktrees < 2 {
		t.Fatalf("expected at least 2 distinct worktrees on internal/router, got %d", routerComp.DistinctWorktrees)
	}

	admittedByActor := map[string]AtlasComponentOccupant{}
	for _, occ := range routerComp.Occupants {
		if occ.GrantsExclusiveCustody {
			admittedByActor[occ.ActorID] = occ
		}
	}
	alpha, okA := admittedByActor["agent-alpha"]
	beta, okB := admittedByActor["agent-beta"]
	if !okA || !okB {
		t.Fatalf("expected both agent-alpha and agent-beta admitted on distinct tasks/worktrees, got %+v", routerComp.Occupants)
	}
	if alpha.WorkspaceID == beta.WorkspaceID || alpha.TaskID == beta.TaskID || alpha.LeaseGeneration == nil || beta.LeaseGeneration == nil || *alpha.LeaseGeneration == *beta.LeaseGeneration {
		t.Fatalf("concurrent lanes were not kept distinct: alpha=%+v beta=%+v", alpha, beta)
	}

	hasCleanShared := false
	hasAdvisoryOverlap := false
	hasCustodyConflict := false
	for _, dep := range atlas.Dependencies {
		switch dep.Kind {
		case "clean_shared_dependency":
			if dep.SharedTargetID == "T-base-schema" && !dep.IsConflict && !dep.EnforcedExclusive {
				hasCleanShared = true
			}
		case "advisory_overlap":
			if dep.SharedTargetID == "internal/router" && !dep.IsConflict && !dep.EnforcedExclusive {
				hasAdvisoryOverlap = true
			}
		case "custody_conflict":
			if dep.SharedTargetID == "T-dup-conflict" && dep.IsConflict && dep.EnforcedExclusive {
				hasCustodyConflict = true
			}
		}
	}
	if !hasCleanShared || !hasAdvisoryOverlap || !hasCustodyConflict {
		t.Fatalf("expected clean_shared=%v advisory_overlap=%v custody_conflict=%v; deps=%+v",
			hasCleanShared, hasAdvisoryOverlap, hasCustodyConflict, atlas.Dependencies)
	}
}

func TestBuildAgentAtlas_StrictCustodyTruthfulness_NeverInfersFromNonAuthoritativeSources(t *testing.T) {
	now := time.Date(2026, 12, 10, 12, 0, 0, 0, time.UTC)
	atlas := FixtureAgentAtlas(Scene{}, AtlasOptions{Scope: AtlasScopeRepository, Now: now})

	var unclaimed *AtlasComponentSurface
	for i := range atlas.Components {
		if atlas.Components[i].ComponentID == "internal/unclaimed-pkg" {
			unclaimed = &atlas.Components[i]
			break
		}
	}
	if unclaimed == nil || unclaimed.OverlapClassification != "unclaimed_surface" || len(unclaimed.Occupants) != 0 {
		t.Fatalf("file presence must remain unclaimed_surface with zero occupants: %+v", unclaimed)
	}

	seenSecondaryOnly := false
	seenSessionOnly := false
	seenAdvisoryAgent := false
	seenSuperseded := false
	seenExpired := false
	seenAbandoned := false
	seenConflicting := 0

	for _, lane := range atlas.Lanes {
		switch lane.CustodyState {
		case "unbound_secondary_only":
			seenSecondaryOnly = true
			if lane.GrantsExclusiveCustody {
				t.Fatalf("secondary-only task must never grant exclusive custody: %+v", lane)
			}
			for _, p := range lane.SecondaryParticipants {
				if p.GrantsExclusiveCustody {
					t.Fatalf("secondary participant must never grant exclusive custody: %+v", p)
				}
			}
		case "session_only_non_custodial":
			seenSessionOnly = true
			if lane.GrantsExclusiveCustody || lane.WorkspaceID != "" {
				t.Fatalf("decision_session must never confer worktree custody: %+v", lane)
			}
		case "advisory_metadata_only":
			seenAdvisoryAgent = true
			if lane.GrantsExclusiveCustody {
				t.Fatalf("advisory agent metadata must never confer exclusive custody: %+v", lane)
			}
		case "superseded_fence":
			seenSuperseded = true
			if lane.GrantsExclusiveCustody {
				t.Fatalf("superseded fence binding must never confer exclusive custody: %+v", lane)
			}
		case "expired_custody":
			seenExpired = true
			if lane.GrantsExclusiveCustody {
				t.Fatalf("expired custody must never confer exclusive custody: %+v", lane)
			}
		case "abandoned_worktree":
			seenAbandoned = true
			if lane.GrantsExclusiveCustody {
				t.Fatalf("abandoned worktree must never confer exclusive custody: %+v", lane)
			}
		case "conflicting_bindings":
			seenConflicting++
			if lane.GrantsExclusiveCustody {
				t.Fatalf("conflicting duplicate bindings must fail closed without exclusive custody: %+v", lane)
			}
		}
	}

	if !seenSecondaryOnly || !seenSessionOnly || !seenAdvisoryAgent || !seenSuperseded || !seenExpired || !seenAbandoned || seenConflicting != 2 {
		t.Fatalf("missing expected custody states: secondary=%v session=%v advisory=%v superseded=%v expired=%v abandoned=%v conflicting=%d",
			seenSecondaryOnly, seenSessionOnly, seenAdvisoryAgent, seenSuperseded, seenExpired, seenAbandoned, seenConflicting)
	}

	lg1 := int64(1)
	legacyScene := Scene{
		SchemaVersion: SceneSchemaVersion,
		ObservedAt:    now.Format(time.RFC3339),
		Source:        ObservationSource{Mode: "local_sqlite", RepoScope: "legacy", RepositoryName: "legacy", ReadOnly: true, Coverage: CoverageObserved},
		Entities: []SceneEntity{
			{
				Key:             RecordKey{Kind: "task", RepoScope: "legacy", ID: "T-legacy"},
				CanonicalID:     "legacy::task::T-legacy",
				Label:           "Legacy task",
				EpistemicState:  "in_progress",
				LeaseGeneration: &lg1,
				TaskCustody:     &TaskCustodyDetails{PrimaryCustody: "agent-old", LeaseLifecycle: "claimed", LeaseExpiresAt: ""},
				Provenance:      ProvenanceRef{Carrier: "sqlite_table", SourceLocation: "tasks", PrimaryKey: "T-legacy"},
				Fields:          map[string]any{"status": "in_progress"},
			},
			{
				Key:             RecordKey{Kind: "authoring_binding", RepoScope: "legacy", ID: "wt-legacy"},
				CanonicalID:     "legacy::authoring_binding::wt-legacy",
				Label:           "agent/old/legacy",
				EpistemicState:  "active",
				LeaseGeneration: &lg1,
				Provenance:      ProvenanceRef{Carrier: "sqlite_table", SourceLocation: "authoring_bindings", PrimaryKey: "wt-legacy"},
				Fields:          map[string]any{"task_id": "T-legacy", "agent_id": "agent-old", "branch": "agent/old/legacy"},
			},
		},
	}
	legacyAtlas, err := BuildAgentAtlas(legacyScene, AtlasOptions{Now: now})
	if err != nil {
		t.Fatalf("BuildAgentAtlas legacy: %v", err)
	}
	if len(legacyAtlas.Lanes) != 1 || legacyAtlas.Lanes[0].CustodyState != "unconfirmed_custody" || legacyAtlas.Lanes[0].GrantsExclusiveCustody {
		t.Fatalf("legacy binding without lease_expires_at must fail closed to unconfirmed_custody: %+v", legacyAtlas.Lanes)
	}
}

func TestBuildAgentAtlas_AdversarialResourceContentionAndFencedHandoff(t *testing.T) {
	now := time.Date(2026, 12, 10, 12, 0, 0, 0, time.UTC)
	atlas := FixtureAgentAtlas(Scene{}, AtlasOptions{Scope: AtlasScopeRepository, Now: now})

	var signingRes *AtlasResourceContention
	for i := range atlas.Resources {
		if atlas.Resources[i].ResourceID == "res:release-signing-key" {
			signingRes = &atlas.Resources[i]
			break
		}
	}
	if signingRes == nil {
		t.Fatalf("expected res:release-signing-key in atlas resources")
	}
	if signingRes.ReservationMode != "enforced_exclusive_reservation" {
		t.Fatalf("expected enforced_exclusive_reservation, got %q", signingRes.ReservationMode)
	}
	if signingRes.ContentionState != "contended_admitted_and_waiting" {
		t.Fatalf("expected contended_admitted_and_waiting, got %q", signingRes.ContentionState)
	}
	if signingRes.CurrentHolder == nil || signingRes.CurrentHolder.ActorID != "agent-alpha" || signingRes.CurrentHolder.TaskID != "T-router-auth" || !signingRes.CurrentHolder.GrantsExclusiveCustody {
		t.Fatalf("expected agent-alpha / T-router-auth as admitted current holder, got %+v", signingRes.CurrentHolder)
	}

	foundDeniedBeta := false
	foundStranded := false
	for _, c := range signingRes.Contenders {
		if c.GrantsExclusiveCustody {
			t.Fatalf("contender must never hold GrantsExclusiveCustody: %+v", c)
		}
		if c.TaskID == "T-router-cache" && c.ActorID == "agent-beta" && c.Disposition == "denied" {
			foundDeniedBeta = true
		}
		if c.TaskID == "T-expired-lease" && c.ActorID == "agent-stranded" && c.Disposition == "stranded_session" {
			foundStranded = true
		}
	}
	if !foundDeniedBeta || !foundStranded {
		t.Fatalf("expected denied beta (%v) and stranded session (%v); contenders=%+v", foundDeniedBeta, foundStranded, signingRes.Contenders)
	}

	if len(signingRes.Transfers) != 1 || !signingRes.Transfers[0].Fenced || signingRes.Transfers[0].FromActorID != "agent-stranded" || signingRes.Transfers[0].ToActorID != "agent-alpha" {
		t.Fatalf("expected fenced handoff transfer gen 1 -> gen 2 from agent-stranded to agent-alpha, got %+v", signingRes.Transfers)
	}

	hasHandoff := false
	hasConsult := false
	for _, e := range atlas.Edges {
		if e.Kind == "fenced_handoff" {
			hasHandoff = true
		}
		if e.Kind == "consultation" && e.FromActor == "agent-beta" && e.ToActor == "agent-alpha" {
			hasConsult = true
		}
	}
	if !hasHandoff || !hasConsult {
		t.Fatalf("expected handoff=%v and consultation=%v edges; edges=%+v", hasHandoff, hasConsult, atlas.Edges)
	}

	advScene := Scene{
		SchemaVersion: SceneSchemaVersion,
		ObservedAt:    now.Format(time.RFC3339),
		Source:        ObservationSource{Mode: "local_sqlite", RepoScope: "adv", RepositoryName: "adv", ReadOnly: true, Coverage: CoverageObserved},
		Entities: []SceneEntity{
			{
				Key:            RecordKey{Kind: "action_witness", RepoScope: "adv", ID: "action_admission_decision:adv-1"},
				CanonicalID:    "adv::action_witness::action_admission_decision:adv-1",
				EpistemicState: "admitted",
				Provenance:     ProvenanceRef{Carrier: "sqlite_table", SourceLocation: "request_dedupe", PrimaryKey: "action_admission_decision:adv-1"},
				Fields: map[string]any{
					"resource_id":      "res:shared-docs",
					"reservation_mode": "declared_advisory_overlap",
					"admission_status": "admitted",
					"task_id":          "T-1",
					"actor":            "agent-1",
				},
			},
		},
	}
	advAtlas, err := BuildAgentAtlas(advScene, AtlasOptions{Now: now})
	if err != nil {
		t.Fatalf("BuildAgentAtlas advisory resource: %v", err)
	}
	if len(advAtlas.Resources) != 1 || advAtlas.Resources[0].CurrentHolder != nil || advAtlas.Resources[0].ContentionState != "advisory_overlap_only" {
		t.Fatalf("advisory overlap must never assign exclusive CurrentHolder: %+v", advAtlas.Resources)
	}
}

func TestBuildAgentAtlas_OutdatedSessionsAbandonedWorktreesDuplicateClaimsAndBlockers(t *testing.T) {
	now := time.Date(2026, 12, 10, 12, 0, 0, 0, time.UTC)
	atlas := FixtureAgentAtlas(Scene{}, AtlasOptions{Scope: AtlasScopeRepository, Now: now})

	blockerKinds := map[string]int{}
	for _, b := range atlas.ConvergenceBlockers {
		blockerKinds[b.Kind]++
	}
	for _, want := range []string{"outdated_session", "abandoned_worktree", "duplicate_claim", "expired_custody", "resource_contention", "stale_evidence"} {
		if blockerKinds[want] == 0 {
			t.Fatalf("expected convergence blocker kind %q, got counts=%+v", want, blockerKinds)
		}
	}

	if atlas.Summary.OutdatedSessions == 0 || atlas.Summary.AbandonedWorktrees == 0 || atlas.Summary.DuplicateClaims == 0 {
		t.Fatalf("expected non-zero hygiene summary counts, got %+v", atlas.Summary)
	}

	cacheScene := Scene{
		SchemaVersion: SceneSchemaVersion,
		ObservedAt:    now.Format(time.RFC3339),
		Source:        ObservationSource{Mode: "local_sqlite", RepoScope: "hc", RepositoryName: "hc", ReadOnly: true, Coverage: CoverageObserved},
		Entities: []SceneEntity{
			{
				Key:            RecordKey{Kind: "task", RepoScope: "hc", ID: "T-cache"},
				CanonicalID:    "hc::task::T-cache",
				Label:          "Task with cache only",
				EpistemicState: "in_progress",
				TaskCustody:    &TaskCustodyDetails{PrimaryCustody: "agent-a"},
				Provenance:     ProvenanceRef{Carrier: "sqlite_table", SourceLocation: "tasks", PrimaryKey: "T-cache"},
				Fields:         map[string]any{"status": "in_progress"},
			},
			{
				Key:            RecordKey{Kind: "claim", RepoScope: "hc", ID: "C-1"},
				CanonicalID:    "hc::claim::C-1",
				EpistemicState: "recorded",
				Provenance:     ProvenanceRef{Carrier: "sqlite_table", SourceLocation: "claims", PrimaryKey: "C-1"},
				Fields:         map[string]any{"subject": "T-cache"},
			},
			{
				Key:            RecordKey{Kind: "health_cache", RepoScope: "hc", ID: "C-1"},
				CanonicalID:    "hc::health_cache::C-1",
				Authority:      AuthorityDerivedCache,
				EpistemicState: "derived",
				Provenance:     ProvenanceRef{Carrier: "sqlite_table", SourceLocation: "health_cache", PrimaryKey: "C-1"},
				Fields:         map[string]any{"claim_id": "C-1", "computed_state": "healthy"},
			},
		},
	}
	hcAtlas, err := BuildAgentAtlas(cacheScene, AtlasOptions{Now: now})
	if err != nil {
		t.Fatalf("BuildAgentAtlas health_cache: %v", err)
	}
	if len(hcAtlas.Lanes) != 1 || hcAtlas.Lanes[0].EvidenceReadiness.Status == "verified_current" {
		t.Fatalf("derived health_cache must never grant verified_current: %+v", hcAtlas.Lanes)
	}
}

func TestBuildAgentAtlas_ScopeSwitchingAndRetainedContext(t *testing.T) {
	now := time.Date(2026, 12, 10, 12, 0, 0, 0, time.UTC)

	repoAtlas := FixtureAgentAtlas(Scene{}, AtlasOptions{Scope: AtlasScopeRepository, Now: now})
	if repoAtlas.Scope.Kind != AtlasScopeRepository || !repoAtlas.Scope.Matched {
		t.Fatalf("unexpected repository scope: %+v", repoAtlas.Scope)
	}
	if len(repoAtlas.AvailableScopes.Tasks) == 0 || len(repoAtlas.AvailableScopes.Agents) == 0 ||
		len(repoAtlas.AvailableScopes.Workspaces) == 0 || len(repoAtlas.AvailableScopes.ProspectivePRs) == 0 {
		t.Fatalf("available_scopes must populate all 4 target lists: %+v", repoAtlas.AvailableScopes)
	}

	taskAtlas := FixtureAgentAtlas(Scene{}, AtlasOptions{
		Scope:              AtlasScopeTask,
		ScopeID:            "T-router-auth",
		RetainIntentRefs:   []string{"intent:carried-origin"},
		RetainEvidenceRefs: []string{"darkmatter-fixture::task_verification::T-router-auth"},
		Now:                now,
	})
	if taskAtlas.Scope.Kind != AtlasScopeTask || !taskAtlas.Scope.Matched || len(taskAtlas.Lanes) != 1 || taskAtlas.Lanes[0].TaskID != "T-router-auth" {
		t.Fatalf("unexpected task scope filtering: scope=%+v lanes=%+v", taskAtlas.Scope, taskAtlas.Lanes)
	}
	if !containsString(taskAtlas.Scope.RetainedIntentRefs, "intent:carried-origin") || !containsString(taskAtlas.Scope.RetainedIntentRefs, "intent:atlas-auth") {
		t.Fatalf("task scope lost retained or active intent refs: %+v", taskAtlas.Scope.RetainedIntentRefs)
	}
	if !containsString(taskAtlas.Scope.RetainedEvidenceRefs, "darkmatter-fixture::task_verification::T-router-auth") {
		t.Fatalf("task scope lost retained evidence refs: %+v", taskAtlas.Scope.RetainedEvidenceRefs)
	}

	if len(taskAtlas.AvailableScopes.Workspaces) != len(repoAtlas.AvailableScopes.Workspaces) {
		t.Fatalf("available_scopes shrank during task scope switch")
	}

	agentAtlas := FixtureAgentAtlas(Scene{}, AtlasOptions{
		Scope:              AtlasScopeAgent,
		ScopeID:            "agent-beta",
		RetainIntentRefs:   taskAtlas.Scope.RetainedIntentRefs,
		RetainEvidenceRefs: taskAtlas.Scope.RetainedEvidenceRefs,
		Now:                now,
	})
	if !agentAtlas.Scope.Matched || len(agentAtlas.Lanes) != 1 || agentAtlas.Lanes[0].ActorID != "agent-beta" {
		t.Fatalf("unexpected agent scope: scope=%+v lanes=%+v", agentAtlas.Scope, agentAtlas.Lanes)
	}
	if !containsString(agentAtlas.Scope.RetainedIntentRefs, "intent:atlas-auth") || !containsString(agentAtlas.Scope.RetainedIntentRefs, "intent:atlas-cache") {
		t.Fatalf("agent scope did not retain prior intent context alongside new scope: %+v", agentAtlas.Scope.RetainedIntentRefs)
	}

	wsAtlas := FixtureAgentAtlas(Scene{}, AtlasOptions{
		Scope:              AtlasScopeWorkspace,
		ScopeID:            "wt-alpha-router",
		RetainIntentRefs:   agentAtlas.Scope.RetainedIntentRefs,
		RetainEvidenceRefs: agentAtlas.Scope.RetainedEvidenceRefs,
		Now:                now,
	})
	if !wsAtlas.Scope.Matched || len(wsAtlas.Lanes) != 1 || wsAtlas.Lanes[0].WorkspaceID != "wt-alpha-router" {
		t.Fatalf("unexpected workspace scope: scope=%+v lanes=%+v", wsAtlas.Scope, wsAtlas.Lanes)
	}

	prAtlas := FixtureAgentAtlas(Scene{}, AtlasOptions{
		Scope:              AtlasScopeProspectivePR,
		ScopeID:            "pr:agent/agent-alpha/T-router-auth",
		RetainIntentRefs:   wsAtlas.Scope.RetainedIntentRefs,
		RetainEvidenceRefs: wsAtlas.Scope.RetainedEvidenceRefs,
		Now:                now,
	})
	if !prAtlas.Scope.Matched || len(prAtlas.ProspectivePRs) != 1 || prAtlas.ProspectivePRs[0].StateClass != "proposed" {
		t.Fatalf("unexpected prospective_pr scope: scope=%+v prs=%+v", prAtlas.Scope, prAtlas.ProspectivePRs)
	}

	if _, err := BuildAgentAtlas(Scene{}, AtlasOptions{Scope: AtlasScopeKind("invalid_scope")}); err == nil {
		t.Fatalf("expected error for invalid atlas scope")
	}
}

func TestBuildAgentAtlas_PermutationDeterminismAndSQLiteEndToEnd(t *testing.T) {
	root := filepath.Join(t.TempDir(), "atlas-sqlite-repo")
	dbPath := filepath.Join(root, ".decapod", "data", "decapod.db")
	if err := os.MkdirAll(filepath.Dir(dbPath), 0o755); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	db, err := sql.Open("sqlite", dbPath)
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}
	defer db.Close()

	now := time.Date(2026, 12, 10, 12, 0, 0, 0, time.UTC)
	future := now.Add(time.Hour).Format(time.RFC3339)
	past := now.Add(-time.Hour).Format(time.RFC3339)

	ddl := `
	CREATE TABLE tasks (
		id TEXT PRIMARY KEY, title TEXT, description TEXT, status TEXT, priority TEXT,
		owner TEXT, assigned_to TEXT, depends_on TEXT, parent_task_id TEXT, component TEXT,
		lease_expires_at TEXT, lease_generation INTEGER, lease_lifecycle TEXT, intent_anchor TEXT,
		revision INTEGER, created_at TEXT, updated_at TEXT
	);
	CREATE TABLE task_dependencies (id TEXT PRIMARY KEY, task_id TEXT, depends_on_task_id TEXT);
	CREATE TABLE task_owners (id TEXT PRIMARY KEY, task_id TEXT, agent_id TEXT, claimed_at TEXT, claim_type TEXT);
	CREATE TABLE authoring_bindings (
		worktree_id TEXT PRIMARY KEY, task_id TEXT, agent_id TEXT, lease_generation INTEGER,
		branch TEXT, repository_id TEXT, updated_at TEXT
	);
	CREATE TABLE agents (agent_id TEXT PRIMARY KEY, trust_level TEXT, status TEXT, last_seen TEXT, updated_at TEXT);
	CREATE TABLE events (
		event_id TEXT PRIMARY KEY, ts TEXT, seq INTEGER, stream TEXT, subject_kind TEXT,
		subject_id TEXT, event_type TEXT, payload TEXT, actor TEXT
	);
	CREATE TABLE sessions (id TEXT PRIMARY KEY, tree_id TEXT, title TEXT, status TEXT, actor TEXT, created_at TEXT, updated_at TEXT);
	CREATE TABLE request_dedupe (request_id TEXT PRIMARY KEY, status TEXT, result_envelope TEXT, created_at TEXT);

	INSERT INTO tasks VALUES
		('T0','Shared base','','done','high','','agent-base','','','internal/core','',1,'released','intent:base',1,?,?),
		('T1','Alpha router work','','in_progress','high','advisory-lead','agent-alpha','','','internal/router',?,2,'claimed','intent:r1',2,?,?),
		('T2','Beta router work','','in_progress','high','','agent-beta','','','internal/router',?,3,'reclaimed','intent:r2',2,?,?);
	INSERT INTO task_dependencies VALUES ('d1','T1','T0'), ('d2','T2','T0');
	INSERT INTO task_owners VALUES ('o1','T1','agent-secondary',?,'secondary');
	INSERT INTO authoring_bindings VALUES
		('wt-1','T1','agent-alpha',2,'agent/alpha/T1','atlas-sqlite-repo',?),
		('wt-2','T2','agent-beta',3,'agent/beta/T2','atlas-sqlite-repo',?);
	INSERT INTO agents VALUES
		('agent-alpha','high','active',?,?),
		('agent-beta','high','active',?,?),
		('agent-secondary','basic','idle',?,?);
	INSERT INTO events VALUES
		('ev-rel-1',?,1,'workspace_lifecycle','task','T2','authoring.release','{"payload":{"worktree_id":"wt-2","branch":"agent/old/T2","lease_generation":1}}','operator'),
		('ev-consult-1',?,1,'context','task','T1','context.consulted','{"actor":"agent-beta","consulted_actor":"agent-alpha","target_id":"T1"}','agent-beta');
	INSERT INTO sessions VALUES ('sess-1','tree-1','Old decision session','expired','agent-alpha',?,?);
	INSERT INTO request_dedupe VALUES
		('action_admission_decision:r1','admitted','{"resource_id":"res:deploy-slot","admission_status":"admitted","task_id":"T1","actor":"agent-alpha","worktree_id":"wt-1","lease_generation":2}',?),
		('action_admission_decision:r2','waiting','{"resource_id":"res:deploy-slot","admission_status":"waiting","task_id":"T2","actor":"agent-beta","worktree_id":"wt-2","lease_generation":3}',?);
	`
	if _, err := db.Exec(ddl, past, past, future, past, past, future, past, past, past, past, past, past, past, past, past, past, past, past, past, past, past, past, past); err != nil {
		t.Fatalf("exec ddl: %v", err)
	}

	sc, err := NewAdapterV2(root).ReadScene(context.Background(), ReadOptions{ObservedAt: now})
	if err != nil {
		t.Fatalf("ReadScene: %v", err)
	}

	baseline, err := BuildAgentAtlas(sc, AtlasOptions{Now: now})
	if err != nil {
		t.Fatalf("BuildAgentAtlas baseline: %v", err)
	}
	baseBytes, err := json.Marshal(baseline)
	if err != nil {
		t.Fatalf("marshal baseline: %v", err)
	}

	if baseline.Summary.AdmittedExclusiveLanes != 2 || baseline.Summary.ConcurrentComponents != 1 || baseline.Summary.CleanSharedDependencies != 1 || baseline.Summary.ResourceContentions != 1 {
		t.Fatalf("unexpected SQLite end-to-end summary: %+v", baseline.Summary)
	}

	rng := rand.New(rand.NewSource(21))
	for iter := 0; iter < 5; iter++ {
		shuffled := sc
		shuffled.Entities = append([]SceneEntity(nil), sc.Entities...)
		shuffled.Edges = append([]SceneEdge(nil), sc.Edges...)
		shuffled.Events = append([]EventRecord(nil), sc.Events...)
		rng.Shuffle(len(shuffled.Entities), func(i, j int) { shuffled.Entities[i], shuffled.Entities[j] = shuffled.Entities[j], shuffled.Entities[i] })
		rng.Shuffle(len(shuffled.Edges), func(i, j int) { shuffled.Edges[i], shuffled.Edges[j] = shuffled.Edges[j], shuffled.Edges[i] })
		rng.Shuffle(len(shuffled.Events), func(i, j int) { shuffled.Events[i], shuffled.Events[j] = shuffled.Events[j], shuffled.Events[i] })

		got, err := BuildAgentAtlas(shuffled, AtlasOptions{Now: now})
		if err != nil {
			t.Fatalf("BuildAgentAtlas iter %d: %v", iter, err)
		}
		gotBytes, _ := json.Marshal(got)
		if string(gotBytes) != string(baseBytes) {
			t.Fatalf("atlas output differed after input permutation %d", iter)
		}
	}
}
