package scene

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/DecapodLabs/darkmatter/internal/localgit"
	"github.com/DecapodLabs/darkmatter/internal/snapshot"
	_ "modernc.org/sqlite"
)

const (
	DefaultCollectionLimit = 500
	DefaultEventLimit      = 500
)

type ReadOptions struct {
	RepoScope         string
	TenantScope       string
	AllowedRepoScopes []string
	ObservedHeadSHA   string
	ObservedAt        time.Time
	Limit             int
	EventLimit        int
	Offset            int
}

type AdapterV2 struct {
	RepoRoot string
	DBPath   string
}

func NewAdapterV2(repoRoot string) *AdapterV2 {
	absRoot, err := filepath.Abs(repoRoot)
	if err != nil {
		absRoot = repoRoot
	}
	return &AdapterV2{
		RepoRoot: absRoot,
		DBPath:   filepath.Join(absRoot, ".decapod", "data", "decapod.db"),
	}
}

func NewAdapterV2WithDBPath(repoRoot, dbPath string) *AdapterV2 {
	return &AdapterV2{
		RepoRoot: repoRoot,
		DBPath:   dbPath,
	}
}

func (a *AdapterV2) ReadScene(ctx context.Context, opts ReadOptions) (Scene, error) {
	now := opts.ObservedAt
	if now.IsZero() {
		now = time.Now().UTC()
	} else {
		now = now.UTC()
	}
	limit := opts.Limit
	if limit <= 0 {
		limit = DefaultCollectionLimit
	}
	eventLimit := opts.EventLimit
	if eventLimit <= 0 {
		eventLimit = DefaultEventLimit
	}
	offset := opts.Offset
	if offset < 0 {
		offset = 0
	}

	branch, gitHeadSHA := readGitHeadReadOnly(a.RepoRoot)
	headSHA := strings.TrimSpace(opts.ObservedHeadSHA)
	if headSHA == "" {
		headSHA = gitHeadSHA
	}

	headTreeSHA := localgit.ReadCommitTree(a.RepoRoot, headSHA)
	repoName := detectRepoName(a.RepoRoot)
	repoScope := strings.TrimSpace(opts.RepoScope)
	if repoScope == "" {
		repoScope = repoName
	}

	scene := Scene{
		SchemaVersion: SceneSchemaVersion,
		GeneratedAt:   now.Format(time.RFC3339),
		ObservedAt:    now.Format(time.RFC3339),
		LogicalContract: LogicalContractRef{
			Release:         LogicalContractRelease,
			ABIVersion:      LogicalContractABI,
			InventoryDigest: LogicalContractDigest,
			TableCount:      len(LogicalStorageTableInventory),
		},
		CoordinatePolicy: CoordinatePolicy{
			LayoutVersion:               LayoutVersion,
			CrossStreamSeqComparable:    false,
			CrossRepoAutoLinkForbidden:  true,
			CrossNamespaceLinkForbidden: true,
			WallClockAuthoritative:      false,
			NewGraphDBIntroduced:        false,
		},
		Source: ObservationSource{
			Mode:            "local_sqlite",
			RepoScope:       repoScope,
			TenantScope:     strings.TrimSpace(opts.TenantScope),
			RepositoryName:  repoName,
			Branch:          branch,
			ObservedHeadSHA: headSHA,
			ReadOnly:        true,
			Coverage:        CoverageObserved,
			ExcludedResources: []string{
				"<user_config_or_state>/cloud-sessions (machine-private auth credentials)",
				".decapod/data/workspace-leases/*.lock (machine-local ephemeral locks)",
				"<user_config_or_state>/cloud-custody (machine-private cloud worktree custody)",
				".decapod/data/.retired-jsonl/* (retired historical migration inputs)",
			},
		},
		Collections:       []CollectionCoverage{},
		EventStreams:      []EventStreamMeta{},
		Entities:          []SceneEntity{},
		Edges:             []SceneEdge{},
		Events:            []EventRecord{},
		Cycles:            []GraphCycle{},
		Findings:          []SceneFinding{},
		NonDBArtifacts:    []NonDBArtifact{},
		DerivedAggregates: []DerivedAggregate{},
	}

	fileInfo, err := os.Stat(a.DBPath)
	if err != nil {
		if os.IsNotExist(err) {
			scene.Source.Coverage = CoverageMissing
			scene.Source.Notice = fmt.Sprintf("SQLite database missing at %s", a.DBPath)
			return scene, nil
		}
		scene.Source.Coverage = CoverageDenied
		scene.Source.Notice = fmt.Sprintf("Unable to access SQLite database: %v", err)
		return scene, err
	}

	db, err := openReadOnlySQLite(a.DBPath)
	if err != nil {
		scene.Source.Coverage = CoverageDenied
		scene.Source.Notice = fmt.Sprintf("Failed read-only SQLite open: %v", err)
		return scene, err
	}
	defer db.Close()

	if _, err := db.ExecContext(ctx, `PRAGMA query_only = ON`); err != nil {
		scene.Source.Coverage = CoverageDenied
		scene.Source.Notice = "Failed to enforce PRAGMA query_only = ON"
		return scene, err
	}
	ctx = withSceneSchema(ctx, a.DBPath, fileInfo, db)

	tables, err := listTables(ctx, db)
	if err != nil {
		scene.Source.Coverage = CoveragePartial
		scene.Source.Notice = fmt.Sprintf("Unable to inspect SQLite schema: %v", err)
		return scene, err
	}

	dbTenant := ""
	if tables["repository_scope"] {
		var rKey, orgID, ownerName, rName string
		err := db.QueryRowContext(ctx, `
			SELECT COALESCE(repository_key,''), COALESCE(organization_id,''), COALESCE(owner_name,''), COALESCE(repository_name,'')
			FROM repository_scope LIMIT 1
		`).Scan(&rKey, &orgID, &ownerName, &rName)
		if err == nil {
			if strings.TrimSpace(rKey) != "" && strings.TrimSpace(opts.RepoScope) == "" {
				repoScope = strings.TrimSpace(rKey)
				scene.Source.RepoScope = repoScope
			}
			if strings.TrimSpace(rName) != "" {
				scene.Source.RepositoryName = strings.TrimSpace(rName)
			}
			if strings.TrimSpace(orgID) != "" {
				dbTenant = strings.TrimSpace(orgID)
			} else if strings.TrimSpace(ownerName) != "" {
				dbTenant = strings.TrimSpace(ownerName)
			}
		}
	}

	if deniedReason := checkTenantAndRepoIsolation(repoScope, dbTenant, opts); deniedReason != "" {
		scene.Source.Coverage = CoverageDenied
		scene.Source.Notice = deniedReason
		scene.Findings = append(scene.Findings, SceneFinding{
			FindingID: fmt.Sprintf("finding:%s:tenant_scope_denied", repoScope),
			RepoScope: repoScope,
			Kind:      "tenant_scope_denied",
			Severity:  "critical",
			Authority: AuthorityServiceMetadata,
			Title:     "Cross-tenant / unauthorized repository scope access denied",
			Detail:    deniedReason,
		})
		return scene, nil
	}

	entityIndex := map[string]int{}
	addEntity := func(e SceneEntity) {
		e.CanonicalID = e.Key.CanonicalID()
		if idx, exists := entityIndex[e.CanonicalID]; exists {
			scene.Entities[idx] = e
			return
		}
		entityIndex[e.CanonicalID] = len(scene.Entities)
		scene.Entities = append(scene.Entities, e)
	}
	getEntity := func(cid string) *SceneEntity {
		if idx, ok := entityIndex[cid]; ok {
			return &scene.Entities[idx]
		}
		return nil
	}

	truncatedTable := map[string]bool{}
	recordCollection := func(c CollectionCoverage) {
		scene.Collections = append(scene.Collections, c)
		if c.Coverage == CoveragePartial && scene.Source.Coverage == CoverageObserved {
			scene.Source.Coverage = CoveragePartial
		}
		if c.Truncated {
			truncatedTable[c.Table] = true
			if scene.Source.Coverage == CoverageObserved {
				scene.Source.Coverage = CoverageTruncated
			}
			scene.Findings = append(scene.Findings, SceneFinding{
				FindingID: fmt.Sprintf("finding:%s:truncated:%s", repoScope, c.Table),
				RepoScope: repoScope,
				Kind:      "truncated_collection",
				Severity:  "info",
				Authority: AuthorityServiceMetadata,
				Title:     fmt.Sprintf("Table %s truncated (%d of %d rows observed)", c.Table, c.ReturnedRows, c.TotalRows),
				Detail:    fmt.Sprintf("Bounded page returned %d rows at offset %d out of %d total rows; use next_cursor=%q to paginate.", c.ReturnedRows, c.Offset, c.TotalRows, c.NextCursor),
			})
		}
	}

	govInfo := a.readNonDBArtifacts(repoScope, headSHA, headTreeSHA, &scene, addEntity)

	revokedApprovals := map[string]string{}
	revokedDecisions := map[string]string{}
	releasedWorktrees := map[string]string{}
	commitEventsByTask := map[string]string{}
	if tables["events"] {
		a.readEventsPerStream(ctx, db, repoScope, eventLimit, offset, &scene, recordCollection, revokedApprovals, revokedDecisions, releasedWorktrees, commitEventsByTask)
	} else {
		recordCollection(CollectionCoverage{Table: "events", RepoScope: repoScope, Coverage: CoverageMissing})
	}

	claimIDs := map[string]bool{}
	if tables["claims"] {
		a.readClaims(ctx, db, repoScope, limit, offset, &scene, addEntity, recordCollection, claimIDs)
	} else {
		recordCollection(CollectionCoverage{Table: "claims", RepoScope: repoScope, Coverage: CoverageMissing})
	}

	proofStatsByClaim := map[string]*claimProofTracker{}
	if tables["proof_events"] {
		a.readProofEvents(ctx, db, repoScope, headSHA, limit, offset, &scene, addEntity, recordCollection, proofStatsByClaim)
	} else {
		recordCollection(CollectionCoverage{Table: "proof_events", RepoScope: repoScope, Coverage: CoverageMissing})
	}

	if tables["health_cache"] {
		a.readHealthCache(ctx, db, repoScope, limit, offset, &scene, addEntity, recordCollection, proofStatsByClaim, claimIDs, truncatedTable["claims"])
	} else {
		recordCollection(CollectionCoverage{Table: "health_cache", RepoScope: repoScope, Coverage: CoverageMissing})
	}

	taskMeta := map[string]taskSnapshotMeta{}
	if tables["tasks"] {
		a.readTasksAndRelations(ctx, db, tables, repoScope, limit, offset, &scene, addEntity, getEntity, recordCollection, taskMeta)
	} else {
		recordCollection(CollectionCoverage{Table: "tasks", RepoScope: repoScope, Coverage: CoverageMissing})
	}

	if tables["task_verification"] {
		a.readTaskVerification(ctx, db, repoScope, headSHA, headTreeSHA, govInfo, limit, offset, &scene, addEntity, getEntity, recordCollection, taskMeta, truncatedTable["tasks"])
	} else {
		recordCollection(CollectionCoverage{Table: "task_verification", RepoScope: repoScope, Coverage: CoverageMissing})
	}

	if tables["authoring_bindings"] {
		a.readAuthoringBindings(ctx, db, repoScope, limit, offset, &scene, addEntity, getEntity, recordCollection, taskMeta, releasedWorktrees, truncatedTable["tasks"])
	} else {
		recordCollection(CollectionCoverage{Table: "authoring_bindings", RepoScope: repoScope, Coverage: CoverageMissing})
	}

	sessionIDs := map[string]bool{}
	if tables["sessions"] {
		a.readDecisionSessions(ctx, db, repoScope, limit, offset, &scene, addEntity, recordCollection, sessionIDs)
	}
	if tables["decisions"] {
		a.readDecisions(ctx, db, repoScope, limit, offset, &scene, addEntity, recordCollection, sessionIDs, revokedDecisions, truncatedTable["sessions"])
	}

	if tables["approvals"] {
		a.readApprovals(ctx, db, repoScope, now, limit, offset, &scene, addEntity, recordCollection, revokedApprovals)
	}

	if tables["obligations"] {
		a.readObligations(ctx, db, tables, repoScope, headSHA, limit, offset, &scene, addEntity, recordCollection)
	}

	if tables["agents"] {
		a.readAgents(ctx, db, repoScope, limit, offset, &scene, addEntity, recordCollection)
	}
	if tables["risk_zones"] {
		a.readRiskZones(ctx, db, repoScope, limit, offset, &scene, addEntity, recordCollection)
	}
	if tables["nodes"] {
		a.readFederationNodes(ctx, db, tables, repoScope, limit, offset, &scene, addEntity, recordCollection)
	}
	if tables["knowledge"] {
		a.readKnowledge(ctx, db, repoScope, limit, offset, &scene, addEntity, recordCollection)
	}
	if tables["request_dedupe"] {
		a.readActionWitnesses(ctx, db, repoScope, limit, offset, &scene, addEntity, recordCollection)
	}

	a.reconcileLogicalTableInventory(ctx, db, tables, repoScope, &scene)

	a.annotateOrphanedEventSubjects(repoScope, &scene, entityIndex, truncatedTable, addEntity)

	DetectAndAnnotateCycles(&scene)

	AssignDeterministicLayout(&scene)
	ComputeDerivedAggregates(&scene)

	sortSceneDeterministically(&scene)
	scene.Source.SnapshotID = ComputeSnapshotID(scene)
	vc := BuildValidationConstellation(scene, now)
	scene.ValidationConstellation = &vc
	BuildSceneCapsuleCaptions(&scene)
	scene.IntentCoverage = BuildSceneIntentCoverage(scene)
	AttachEvolutionCapsules(&scene)
	ov := BuildCockpitOverview(scene)
	scene.CockpitOverview = &ov
	scene.EvolutionMap = BuildEvolutionMap(&scene)

	return scene, nil
}

func ComposeScenes(scenes []Scene, observedAt time.Time) Scene {
	if observedAt.IsZero() {
		observedAt = time.Now().UTC()
	} else {
		observedAt = observedAt.UTC()
	}
	out := Scene{
		SchemaVersion: SceneSchemaVersion,
		GeneratedAt:   observedAt.Format(time.RFC3339),
		ObservedAt:    observedAt.Format(time.RFC3339),
		LogicalContract: LogicalContractRef{
			Release:         LogicalContractRelease,
			ABIVersion:      LogicalContractABI,
			InventoryDigest: LogicalContractDigest,
			TableCount:      len(LogicalStorageTableInventory),
		},
		CoordinatePolicy: CoordinatePolicy{
			LayoutVersion:               LayoutVersion,
			CrossStreamSeqComparable:    false,
			CrossRepoAutoLinkForbidden:  true,
			CrossNamespaceLinkForbidden: true,
			WallClockAuthoritative:      false,
			NewGraphDBIntroduced:        false,
		},
		Source: ObservationSource{
			Mode:           "composed_multi_repo",
			RepoScope:      "multi_repo",
			RepositoryName: "composed",
			ReadOnly:       true,
			Coverage:       CoverageObserved,
			Notice:         "Independently versioned repositories composed strictly by (repo_scope, kind, id); cross-repository auto-linking is forbidden.",
		},
		Collections:       []CollectionCoverage{},
		EventStreams:      []EventStreamMeta{},
		Entities:          []SceneEntity{},
		Edges:             []SceneEdge{},
		Events:            []EventRecord{},
		Cycles:            []GraphCycle{},
		Findings:          []SceneFinding{},
		NonDBArtifacts:    []NonDBArtifact{},
		DerivedAggregates: []DerivedAggregate{},
	}

	for _, s := range scenes {
		if s.Source.Coverage == CoverageDenied {
			out.Source.Coverage = CoveragePartial
		} else if s.Source.Coverage == CoverageTruncated && out.Source.Coverage == CoverageObserved {
			out.Source.Coverage = CoverageTruncated
		}
		out.Collections = append(out.Collections, s.Collections...)
		out.EventStreams = append(out.EventStreams, s.EventStreams...)
		out.Entities = append(out.Entities, s.Entities...)
		out.Edges = append(out.Edges, s.Edges...)
		out.Events = append(out.Events, s.Events...)
		out.Cycles = append(out.Cycles, s.Cycles...)
		out.Findings = append(out.Findings, s.Findings...)
		out.NonDBArtifacts = append(out.NonDBArtifacts, s.NonDBArtifacts...)
	}

	AssignDeterministicLayout(&out)
	ComputeDerivedAggregates(&out)
	sortSceneDeterministically(&out)
	out.Source.SnapshotID = ComputeSnapshotID(out)
	vc := BuildValidationConstellation(out, observedAt)
	out.ValidationConstellation = &vc
	BuildSceneCapsuleCaptions(&out)
	out.IntentCoverage = BuildSceneIntentCoverage(out)
	AttachEvolutionCapsules(&out)
	ov := BuildCockpitOverview(out)
	out.CockpitOverview = &ov
	out.EvolutionMap = BuildEvolutionMap(&out)
	return out
}

func checkTenantAndRepoIsolation(repoScope, dbTenant string, opts ReadOptions) string {
	if len(opts.AllowedRepoScopes) > 0 {
		allowed := false
		for _, s := range opts.AllowedRepoScopes {
			if strings.EqualFold(strings.TrimSpace(s), strings.TrimSpace(repoScope)) {
				allowed = true
				break
			}
		}
		if !allowed {
			return fmt.Sprintf("Repository scope %q is outside authorized AllowedRepoScopes %v", repoScope, opts.AllowedRepoScopes)
		}
	}
	reqTenant := strings.TrimSpace(opts.TenantScope)
	if reqTenant != "" && dbTenant != "" && !strings.EqualFold(reqTenant, dbTenant) {
		return fmt.Sprintf("Tenant scope mismatch: request tenant %q denied access to repository tenant %q (repo_scope=%q)", reqTenant, dbTenant, repoScope)
	}
	return ""
}

type taskSnapshotMeta struct {
	ID              string
	Title           string
	Status          string
	Revision        int64
	LeaseGeneration int64
	AssignedTo      string
}

type claimProofTracker struct {
	ClaimID       string
	LatestTS      string
	LatestResult  string
	HasPass       bool
	HasFail       bool
	PassEventIDs  []string
	FailEventIDs  []string
	Contradictory bool
}

type governanceSummaryInfo struct {
	CandidateSHA     string
	TreeSHA          string
	BaseSHA          string
	PolicyRevision   string
	IntentRevision   string
	ValidationStatus string
	ReceiptID        string
	FailedTaskIDs    map[string]bool
}

func (a *AdapterV2) readNonDBArtifacts(repoScope, headSHA, headTreeSHA string, scene *Scene, addEntity func(SceneEntity)) governanceSummaryInfo {
	info := governanceSummaryInfo{FailedTaskIDs: map[string]bool{}}
	if strings.TrimSpace(a.RepoRoot) == "" {
		return info
	}

	govPath := filepath.Join(a.RepoRoot, ".decapod", "governance.json")
	if raw, err := os.ReadFile(govPath); err == nil {
		var doc map[string]any
		if parseErr := json.Unmarshal(raw, &doc); parseErr != nil {
			if scene.Source.Coverage == CoverageObserved {
				scene.Source.Coverage = CoveragePartial
			}
			scene.NonDBArtifacts = append(scene.NonDBArtifacts, NonDBArtifact{
				ArtifactID: "governance.json",
				RepoScope:  repoScope,
				Path:       ".decapod/governance.json",
				Carrier:    "git_tracked_json",
				Authority:  AuthorityArtifactRef,
				Coverage:   CoveragePartial,
				Summary:    "Malformed .decapod/governance.json (persistence_failed)",
			})
			scene.Findings = append(scene.Findings, SceneFinding{
				FindingID: fmt.Sprintf("finding:%s:persistence_failed:governance.json", repoScope),
				RepoScope: repoScope,
				Kind:      "persistence_failed",
				Severity:  "critical",
				Authority: AuthorityArtifactRef,
				Title:     "Malformed .decapod/governance.json could not be parsed",
				Detail:    fmt.Sprintf("Read-only parse failed (%v); omitted governance receipts are disclosed explicitly instead of ignored.", parseErr),
			})
		} else {
			candSHA := deepFirstString(doc, "candidate_sha", "head_sha", "commit_sha")
			treeSHA := deepFirstString(doc, "tree_sha")
			baseSHA := deepFirstString(doc, "base_sha", "accepted_base_sha", "base_commit")
			policyRev := deepFirstString(doc, "policy_revision")
			intentRev := deepFirstString(doc, "intent_revision", "intent_id")
			valStatus := deepFirstString(doc, "validation_status", "status", "verdict")
			receiptID := deepFirstString(doc, "receipt_id", "validation_id")
			targetBase := ""

			if baseObj, ok := doc["baseline"].(map[string]any); ok {
				if baseSHA == "" {
					if v := firstStr(baseObj, "accepted_commit", "base_commit", "base_sha"); v != "" {
						baseSHA = v
					}
				}
			}
			if changeObj, ok := doc["change"].(map[string]any); ok {
				if baseSHA == "" {
					if v := firstStr(changeObj, "base_commit", "base_sha"); v != "" {
						baseSHA = v
					}
				}
				if v := firstStr(changeObj, "target_base"); v != "" {
					targetBase = v
				}
			}

			if valObj, ok := doc["validation"].(map[string]any); ok {
				if v := firstStr(valObj, "candidate_sha", "commit_sha"); v != "" {
					candSHA = v
				}
				if v := firstStr(valObj, "tree_sha"); v != "" {
					treeSHA = v
				}
				if v := firstStr(valObj, "base_sha"); v != "" {
					baseSHA = v
				}
				if v := firstStr(valObj, "policy_revision"); v != "" {
					policyRev = v
				}
				if v := firstStr(valObj, "target_base"); v != "" {
					targetBase = v
				}
				if v := firstStr(valObj, "status", "verdict", "result"); v != "" {
					valStatus = v
				}
				if v := firstStr(valObj, "receipt_id", "validation_id"); v != "" {
					receiptID = v
				}
				if taskID := firstStr(valObj, "task_id"); taskID != "" && isFailedToken(valStatus) {
					info.FailedTaskIDs[taskID] = true
				}
			}
			if targetBase == "" && baseSHA != "" {
				targetBase = "origin/main"
			}

			previewedCommit := candSHA
			previewedReceipt := receiptID
			if planObj, ok := doc["pr_plan"].(map[string]any); ok {
				if v := firstStr(planObj, "previewed_commit", "candidate_sha", "commit_sha"); v != "" {
					previewedCommit = v
				}
				if v := firstStr(planObj, "receipt_id", "validation_id"); v != "" {
					previewedReceipt = v
				}
			}
			publishedCommit := firstStr(doc, "published_commit", "published_sha")
			publishedReceipt := firstStr(doc, "published_receipt_id")
			if pubObj, ok := doc["published"].(map[string]any); ok {
				if v := firstStr(pubObj, "commit_sha", "published_commit", "candidate_sha"); v != "" {
					publishedCommit = v
				}
				if v := firstStr(pubObj, "receipt_id", "published_receipt_id", "validation_id"); v != "" {
					publishedReceipt = v
				}
			}

			info.CandidateSHA = candSHA
			info.TreeSHA = treeSHA
			info.BaseSHA = baseSHA
			info.PolicyRevision = policyRev
			info.IntentRevision = intentRev
			info.ValidationStatus = valStatus
			info.ReceiptID = receiptID

			key := RecordKey{Kind: "governance_artifact", RepoScope: repoScope, ID: "governance.json"}
			var binding *CandidateBinding
			var flags []string
			epState := "observed"
			if candSHA != "" || treeSHA != "" || receiptID != "" || policyRev != "" || baseSHA != "" {
				binding = &CandidateBinding{
					CandidateSHA:    candSHA,
					ObservedHeadSHA: headSHA,
					TreeSHA:         treeSHA,
					ObservedTreeSHA: headTreeSHA,
					BaseSHA:         baseSHA,
					PolicyRevision:  policyRev,
					IntentRevision:  intentRev,
					ReceiptID:       receiptID,
					BindingSource:   "governance.json",
				}
				if headSHA != "" && candSHA != "" {
					m := strings.EqualFold(candSHA, headSHA)
					binding.MatchesHeadSHA = &m
					if !m {
						flags = appendUniqueStr(flags, "candidate_sha_mismatch")
						epState = "stale"
						scene.Findings = append(scene.Findings, SceneFinding{
							FindingID:        fmt.Sprintf("finding:%s:candidate_mismatch:governance.json", repoScope),
							RepoScope:        repoScope,
							Kind:             "candidate_sha_mismatch",
							Severity:         "critical",
							Authority:        AuthorityArtifactRef,
							Title:            fmt.Sprintf("Governance journal candidate %s != observed HEAD %s", shortSHA(candSHA), shortSHA(headSHA)),
							Detail:           "Tracked .decapod/governance.json validation candidate_sha does not match currently observed Git HEAD; fails closed to stale rather than verified.",
							AffectedEntities: []string{key.CanonicalID()},
						})
					}
				}
				if headTreeSHA != "" && treeSHA != "" && !strings.EqualFold(treeSHA, headTreeSHA) {
					binding.TreeMismatch = true
					flags = append(flags, "tree_sha_mismatch")
					epState = "stale"
				}
				if snapshot.IsSyntheticReceiptID(receiptID) {
					binding.SyntheticReceipt = true
					flags = append(flags, "synthetic_receipt")
					epState = "denied"
				}
			}

			observedBaseSHA := ""
			if baseSHA != "" && targetBase != "" {
				observedBaseSHA = resolveObservedTargetBaseSHA(a.RepoRoot, targetBase)
				if observedBaseSHA != "" && !strings.EqualFold(baseSHA, observedBaseSHA) {
					flags = appendUniqueStr(flags, "baseline_moved")
					epState = "stale"
					scene.Findings = append(scene.Findings, SceneFinding{
						FindingID:        fmt.Sprintf("finding:%s:baseline_moved:governance.json", repoScope),
						RepoScope:        repoScope,
						Kind:             "baseline_moved",
						Severity:         "critical",
						Authority:        AuthorityArtifactRef,
						Title:            fmt.Sprintf("Accepted baseline %s moved ahead of validation base %s (observed %s)", targetBase, shortSHA(baseSHA), shortSHA(observedBaseSHA)),
						Detail:           "Observed target baseline ref has advanced past the base_sha recorded in .decapod/governance.json; prior validation is stale until revalidated against the current target.",
						AffectedEntities: []string{key.CanonicalID()},
					})
				}
			}

			commitDrifted := previewedCommit != "" && publishedCommit != "" && !strings.EqualFold(previewedCommit, publishedCommit)
			receiptDrifted := previewedReceipt != "" && publishedReceipt != "" && previewedReceipt != publishedReceipt
			if commitDrifted || receiptDrifted {
				flags = appendUniqueStr(flags, "pr_plan_drift")
				epState = "stale"
				var driftParts []string
				if commitDrifted {
					driftParts = append(driftParts, fmt.Sprintf("commit previewed=%s published=%s", shortSHA(previewedCommit), shortSHA(publishedCommit)))
				}
				if receiptDrifted {
					driftParts = append(driftParts, fmt.Sprintf("receipt previewed=%s published=%s", previewedReceipt, publishedReceipt))
				}
				scene.Findings = append(scene.Findings, SceneFinding{
					FindingID:        fmt.Sprintf("finding:%s:pr_plan_drift:governance.json", repoScope),
					RepoScope:        repoScope,
					Kind:             "pr_plan_drift",
					Severity:         "critical",
					Authority:        AuthorityArtifactRef,
					Title:            fmt.Sprintf("Previewed PR plan drifted from published artifacts (%s)", strings.Join(driftParts, "; ")),
					Detail:           "Recorded previewed PR plan commit or validation receipt differs from published commit/receipt in .decapod/governance.json; drift flagged without inventing status.",
					AffectedEntities: []string{key.CanonicalID()},
				})
			}

			if isFailedToken(valStatus) {
				epState = "failed"
				flags = appendUniqueStr(flags, "validation_failed")
			} else if isPassedToken(valStatus) && binding != nil && binding.MatchesHeadSHA != nil && *binding.MatchesHeadSHA && !binding.TreeMismatch && !binding.SyntheticReceipt && len(flags) == 0 {
				epState = "verified"
			}

			origIntent := ""
			accIntent := ""
			if sections, ok := doc["sections"].(map[string]any); ok {
				if traj, ok := sections["trajectory"].(map[string]any); ok {
					origIntent = firstStr(traj, "original_intent")
					accIntent = firstStr(traj, "derived_intent")
					if intentRev == "" {
						intentRev = firstStr(traj, "artifact_hash", "intent_id")
					}
				}
				if plan, ok := sections["plan"].(map[string]any); ok {
					if v := firstStr(plan, "intent"); v != "" {
						if accIntent == "" || strings.EqualFold(firstStr(plan, "state"), "approved") {
							accIntent = v
						}
					}
				}
			}
			if chg, ok := doc["change"].(map[string]any); ok && intentRev == "" {
				intentRev = firstStr(chg, "id")
			}

			artMeta := map[string]any{"validation_status": valStatus, "receipt_id": receiptID, "policy_revision": policyRev}
			if targetBase != "" {
				artMeta["target_base"] = targetBase
			}
			if observedBaseSHA != "" {
				artMeta["observed_base_sha"] = observedBaseSHA
			}
			if publishedCommit != "" {
				artMeta["published_commit"] = publishedCommit
			}
			if publishedReceipt != "" {
				artMeta["published_receipt_id"] = publishedReceipt
			}
			if origIntent != "" {
				artMeta["original_intent"] = origIntent
			}
			if accIntent != "" {
				artMeta["accepted_intent"] = accIntent
			}
			if intentRev != "" {
				artMeta["intent_revision"] = intentRev
			}

			art := NonDBArtifact{
				ArtifactID:   "governance.json",
				RepoScope:    repoScope,
				Path:         ".decapod/governance.json",
				Carrier:      "git_tracked_json",
				Authority:    AuthorityArtifactRef,
				Coverage:     CoverageObserved,
				CandidateSHA: candSHA,
				TreeSHA:      treeSHA,
				BaseSHA:      baseSHA,
				Summary:      fmt.Sprintf("PR governance journal (status=%s)", valStatus),
				Metadata:     artMeta,
			}
			if receiptID != "" {
				art.ValidationRefs = []string{receiptID}
			}
			scene.NonDBArtifacts = append(scene.NonDBArtifacts, art)

			fields := map[string]any{
				"candidate_sha":     candSHA,
				"tree_sha":          treeSHA,
				"base_sha":          baseSHA,
				"policy_revision":   policyRev,
				"intent_revision":   intentRev,
				"validation_status": valStatus,
				"receipt_id":        receiptID,
			}
			if targetBase != "" {
				fields["target_base"] = targetBase
			}
			if observedBaseSHA != "" {
				fields["observed_base_sha"] = observedBaseSHA
			}
			if previewedCommit != "" {
				fields["previewed_commit"] = previewedCommit
			}
			if publishedCommit != "" {
				fields["published_commit"] = publishedCommit
			}
			if publishedReceipt != "" {
				fields["published_receipt_id"] = publishedReceipt
			}
			if govPlan, govClaims, govTraj := extractGovernanceJournalSummary(doc); true {
				if govPlan != nil {
					fields["plan"] = govPlan
				}
				if len(govClaims) > 0 {
					fields["claims"] = govClaims
				}
				if govTraj != nil {
					fields["trajectory"] = govTraj
				}
			}
			addEntity(SceneEntity{
				Key:              key,
				Label:            ".decapod/governance.json",
				Subtitle:         fmt.Sprintf("receipt=%s status=%s", receiptID, valStatus),
				Stratum:          StratumLivingObject,
				Authority:        AuthorityArtifactRef,
				Coverage:         CoverageObserved,
				EpistemicState:   epState,
				EpistemicFlags:   flags,
				CandidateBinding: binding,
				Provenance: ProvenanceRef{
					Carrier:        "git_tracked_json",
					SourceLocation: ".decapod/governance.json",
					PrimaryKey:     "governance.json",
				},
				Fields: fields,
			})
		}
	} else if !os.IsNotExist(err) {
		if scene.Source.Coverage == CoverageObserved {
			scene.Source.Coverage = CoveragePartial
		}
		scene.Findings = append(scene.Findings, SceneFinding{
			FindingID: fmt.Sprintf("finding:%s:unreadable:governance.json", repoScope),
			RepoScope: repoScope,
			Kind:      "persistence_failed",
			Severity:  "critical",
			Authority: AuthorityArtifactRef,
			Title:     "Unable to read .decapod/governance.json",
			Detail:    err.Error(),
		})
	}

	cfgPath := filepath.Join(a.RepoRoot, ".decapod", "config.toml")
	if raw, err := os.ReadFile(cfgPath); err == nil {
		cfgText := string(raw)
		cfgMeta := map[string]any{}
		if cmds := parseConfigProofCommands(cfgText); len(cmds) > 0 {
			cfgMeta["proof_commands"] = cmds
		}
		if contract := parseConfigProofContract(cfgText); len(contract) > 0 {
			cfgMeta["proof_contract"] = contract
		}
		if len(cfgMeta) == 0 {
			cfgMeta = nil
		}
		scene.NonDBArtifacts = append(scene.NonDBArtifacts, NonDBArtifact{
			ArtifactID: "config.toml",
			RepoScope:  repoScope,
			Path:       ".decapod/config.toml",
			Carrier:    "git_tracked_toml",
			Authority:  AuthorityAuthoredInput,
			Coverage:   CoverageObserved,
			Summary:    fmt.Sprintf("Project configuration (%d bytes)", len(raw)),
			Metadata:   cfgMeta,
		})
		addEntity(SceneEntity{
			Key:            RecordKey{Kind: "governance_artifact", RepoScope: repoScope, ID: "config.toml"},
			Label:          ".decapod/config.toml",
			Subtitle:       "Human-editable policy configuration",
			Stratum:        StratumSeed,
			Authority:      AuthorityAuthoredInput,
			Coverage:       CoverageObserved,
			EpistemicState: "active",
			Provenance: ProvenanceRef{
				Carrier:        "git_tracked_toml",
				SourceLocation: ".decapod/config.toml",
				PrimaryKey:     "config.toml",
			},
			Fields: cfgMeta,
		})
	}

	overridePath := filepath.Join(a.RepoRoot, ".decapod", "OVERRIDE.md")
	if raw, err := os.ReadFile(overridePath); err == nil {
		scene.NonDBArtifacts = append(scene.NonDBArtifacts, NonDBArtifact{
			ArtifactID: "OVERRIDE.md",
			RepoScope:  repoScope,
			Path:       ".decapod/OVERRIDE.md",
			Carrier:    "git_tracked_markdown",
			Authority:  AuthorityAuthoredInput,
			Coverage:   CoverageObserved,
			Summary:    fmt.Sprintf("Project constitution overrides (%d bytes)", len(raw)),
		})
		addEntity(SceneEntity{
			Key:            RecordKey{Kind: "governance_artifact", RepoScope: repoScope, ID: "OVERRIDE.md"},
			Label:          ".decapod/OVERRIDE.md",
			Subtitle:       "Repo-local constitution override directives",
			Stratum:        StratumSeed,
			Authority:      AuthorityAuthoredInput,
			Coverage:       CoverageObserved,
			EpistemicState: "active",
			Provenance: ProvenanceRef{
				Carrier:        "git_tracked_markdown",
				SourceLocation: ".decapod/OVERRIDE.md",
				PrimaryKey:     "OVERRIDE.md",
			},
		})
	}

	manifestPath := filepath.Join(a.RepoRoot, ".decapod", "managed", ".manifest.json")
	manifestSpecHashes := map[string]struct {
		ContentHash  string
		TemplateHash string
		Fingerprint  string
	}{}
	manifestRepoFingerprint := ""
	if raw, err := os.ReadFile(manifestPath); err == nil {
		var mDoc struct {
			RepoSignalFingerprint string `json:"repo_signal_fingerprint"`
			Files                 []struct {
				Path         string `json:"path"`
				ContentHash  string `json:"content_hash"`
				TemplateHash string `json:"template_hash"`
				Fingerprint  string `json:"fingerprint"`
			} `json:"files"`
		}
		if json.Unmarshal(raw, &mDoc) == nil {
			manifestRepoFingerprint = strings.TrimSpace(mDoc.RepoSignalFingerprint)
			for _, f := range mDoc.Files {
				norm := filepath.ToSlash(strings.TrimSpace(f.Path))
				if norm != "" {
					manifestSpecHashes[norm] = struct {
						ContentHash  string
						TemplateHash string
						Fingerprint  string
					}{
						ContentHash:  strings.TrimSpace(f.ContentHash),
						TemplateHash: strings.TrimSpace(f.TemplateHash),
						Fingerprint:  strings.TrimSpace(f.Fingerprint),
					}
				}
			}
		}
		scene.NonDBArtifacts = append(scene.NonDBArtifacts, NonDBArtifact{
			ArtifactID: "managed/.manifest.json",
			RepoScope:  repoScope,
			Path:       ".decapod/managed/.manifest.json",
			Carrier:    "git_tracked_json",
			Authority:  AuthorityArtifactRef,
			Coverage:   CoverageObserved,
			Summary:    fmt.Sprintf("Managed projection manifest (%d bytes)", len(raw)),
		})
	}

	specDir := filepath.Join(a.RepoRoot, ".decapod", "managed", "specs")
	if entries, err := os.ReadDir(specDir); err == nil {
		sort.Slice(entries, func(i, j int) bool { return entries[i].Name() < entries[j].Name() })
		for _, ent := range entries {
			if ent.IsDir() || !strings.HasSuffix(ent.Name(), ".md") {
				continue
			}
			rel := filepath.ToSlash(filepath.Join(".decapod", "managed", "specs", ent.Name()))
			specFields := map[string]any{
				"path":                    rel,
				"repo_signal_fingerprint": manifestRepoFingerprint,
				"stale":                   false,
			}
			specEpState := "active"
			var specFlags []string
			if rawSpec, readErr := os.ReadFile(filepath.Join(specDir, ent.Name())); readErr == nil {
				sum := sha256.Sum256(rawSpec)
				matHash := hex.EncodeToString(sum[:])
				specFields["spec_material_hash"] = matHash
				if mh, ok := manifestSpecHashes[rel]; ok {
					specFields["manifest_content_hash"] = mh.ContentHash
					specFields["manifest_template_hash"] = mh.TemplateHash
					if mh.ContentHash != "" && !strings.EqualFold(matHash, mh.ContentHash) {
						specFields["stale"] = true
						specFields["staleness_reason"] = "spec_material_hash_differs_from_manifest"
						specEpState = "stale"
						specFlags = append(specFlags, "spec_stale")
					} else if mh.TemplateHash != "" && strings.EqualFold(matHash, mh.TemplateHash) {
						specFields["stale"] = true
						specFields["staleness_reason"] = "unauthored_template_spec"
						specEpState = "stale"
						specFlags = append(specFlags, "spec_template_only")
					}
				} else if len(manifestSpecHashes) > 0 {
					specFields["stale"] = true
					specFields["staleness_reason"] = "missing_from_specs_manifest"
					specEpState = "stale"
					specFlags = append(specFlags, "spec_untracked_manifest")
				}
			}
			scene.NonDBArtifacts = append(scene.NonDBArtifacts, NonDBArtifact{
				ArtifactID: "spec:" + ent.Name(),
				RepoScope:  repoScope,
				Path:       rel,
				Carrier:    "git_tracked_markdown",
				Authority:  AuthorityAuthoredInput,
				Coverage:   CoverageObserved,
				Summary:    "Living specification document",
				Metadata:   specFields,
			})
			addEntity(SceneEntity{
				Key:            RecordKey{Kind: "living_spec", RepoScope: repoScope, ID: ent.Name()},
				Label:          ent.Name(),
				Subtitle:       rel,
				Stratum:        StratumSeed,
				Authority:      AuthorityAuthoredInput,
				Coverage:       CoverageObserved,
				EpistemicState: specEpState,
				EpistemicFlags: specFlags,
				Provenance: ProvenanceRef{
					Carrier:        "git_tracked_markdown",
					SourceLocation: rel,
					PrimaryKey:     ent.Name(),
				},
				Fields: specFields,
			})
		}
	}

	return info
}

func (a *AdapterV2) readEventsPerStream(
	ctx context.Context,
	db *sql.DB,
	repoScope string,
	eventLimit, offset int,
	scene *Scene,
	recordCollection func(CollectionCoverage),
	revokedApprovals, revokedDecisions, releasedWorktrees, commitEventsByTask map[string]string,
) {
	type streamAgg struct {
		stream string
		count  int64
		minSeq int64
		maxSeq int64
		minRID int64
		maxRID int64
	}
	streamRows, err := db.QueryContext(ctx, `
		SELECT
			COALESCE(stream, ''),
			COUNT(*),
			COALESCE(MIN(seq), 0),
			COALESCE(MAX(seq), 0),
			COALESCE(MIN(rowid), 0),
			COALESCE(MAX(rowid), 0)
		FROM events
		GROUP BY stream
		ORDER BY stream ASC
	`)
	if err != nil {
		recordCollection(CollectionCoverage{Table: "events", RepoScope: repoScope, Coverage: CoveragePartial, Notice: err.Error()})
		return
	}
	var streams []streamAgg
	var totalAll int64
	var globalMinRowID, globalMaxRowID int64
	for streamRows.Next() {
		var sa streamAgg
		if streamRows.Scan(&sa.stream, &sa.count, &sa.minSeq, &sa.maxSeq, &sa.minRID, &sa.maxRID) == nil {
			streams = append(streams, sa)
			totalAll += sa.count
			if sa.minRID > 0 && (globalMinRowID == 0 || sa.minRID < globalMinRowID) {
				globalMinRowID = sa.minRID
			}
			if sa.maxRID > globalMaxRowID {
				globalMaxRowID = sa.maxRID
			}
		}
	}
	streamRows.Close()
	globalGapped := totalAll > 0 && (globalMaxRowID-globalMinRowID+1) > totalAll

	totalReturned := 0
	anyTruncated := false
	for _, sa := range streams {
		st := sa.stream
		count, minSeq, maxSeq, minRID, maxRID := sa.count, sa.minSeq, sa.maxSeq, sa.minRID, sa.maxRID

		var rows *sql.Rows
		if st == "" {
			rows, err = db.QueryContext(ctx, `
				SELECT
					COALESCE(event_id, ''),
					COALESCE(seq, 0),
					COALESCE(ts, ''),
					COALESCE(subject_kind, ''),
					COALESCE(subject_id, ''),
					COALESCE(event_type, ''),
					COALESCE(actor, ''),
					COALESCE(payload, '{}')
				FROM events
				WHERE stream IS NULL OR stream = ''
				ORDER BY seq ASC, event_id ASC
				LIMIT ? OFFSET ?
			`, eventLimit, offset)
		} else {
			rows, err = db.QueryContext(ctx, `
				SELECT
					COALESCE(event_id, ''),
					COALESCE(seq, 0),
					COALESCE(ts, ''),
					COALESCE(subject_kind, ''),
					COALESCE(subject_id, ''),
					COALESCE(event_type, ''),
					COALESCE(actor, ''),
					COALESCE(payload, '{}')
				FROM events
				WHERE stream = ?
				ORDER BY seq ASC, event_id ASC
				LIMIT ? OFFSET ?
			`, st, eventLimit, offset)
		}
		if err != nil {
			continue
		}

		returned := 0
		prevTS := ""
		prevSeq := int64(-1)
		outOfOrder := false
		for rows.Next() {
			var evID, tsRaw, subjKind, subjID, evType, actor, rawPayload string
			var seq int64
			if rows.Scan(&evID, &seq, &tsRaw, &subjKind, &subjID, &evType, &actor, &rawPayload) != nil {
				continue
			}
			normTS := normalizeTimestamp(tsRaw)
			clockSkew := false
			if prevSeq >= 0 && seq > prevSeq && prevTS != "" && normTS != "" && normTS < prevTS {
				clockSkew = true
				outOfOrder = true
			}
			if normTS != "" {
				prevTS = normTS
			}
			prevSeq = seq

			payload := parseJSONObject(rawPayload)
			storedPayload := compactEventPayload(payload, len(rawPayload))
			key := RecordKey{Kind: "event", RepoScope: repoScope, ID: evID}
			rec := EventRecord{
				Key:              key,
				CanonicalID:      key.CanonicalID(),
				RepoScope:        repoScope,
				Stream:           st,
				Seq:              seq,
				EventID:          evID,
				TS:               normTS,
				SubjectKind:      subjKind,
				SubjectID:        subjID,
				EventType:        evType,
				Actor:            actor,
				Authority:        AuthorityImmutableHistory,
				ClockSkewWarning: clockSkew,
				Payload:          storedPayload,
			}
			scene.Events = append(scene.Events, rec)
			returned++
			totalReturned++

			if clockSkew {
				scene.Findings = append(scene.Findings, SceneFinding{
					FindingID:    fmt.Sprintf("finding:%s:clock_skew:%s:%d", repoScope, st, seq),
					RepoScope:    repoScope,
					Kind:         "clock_skew_detected",
					Severity:     "warning",
					Authority:    AuthorityImmutableHistory,
					Title:        fmt.Sprintf("Out-of-order wall clock in stream %s at seq=%d", st, seq),
					Detail:       fmt.Sprintf("Event %s has seq=%d ordered strictly by stream sequence despite wall-clock timestamp %s < previous timestamp; wall clocks are observational only.", evID, seq, normTS),
					EvidenceRefs: []string{rec.CanonicalID},
				})
			}

			etLower := strings.ToLower(strings.TrimSpace(evType))
			switch {
			case etLower == "approval.revoked" || etLower == "policy.approval.revoked":
				target := subjID
				if target == "" {
					target = firstStr(payload, "approval_id", "id")
				}
				if target != "" {
					revokedApprovals[target] = evID
				}
			case etLower == "decision.revoked" || etLower == "decision.superseded":
				target := subjID
				if target == "" {
					target = firstStr(payload, "decision_id", "id")
				}
				if target != "" {
					revokedDecisions[target] = evID
				}
			case etLower == "workspace.authoring.release":
				target := subjID
				if target == "" {
					target = firstStr(payload, "worktree_id", "id")
				}
				if target != "" {
					releasedWorktrees[target] = evID
				}
			}
			if subjKind == "commit" && subjID != "" {
				if tid := firstStr(payload, "task_id", "todo_id"); tid != "" {
					commitEventsByTask[tid] = subjID
				}
			}
		}
		rows.Close()

		trunc := int64(offset+returned) < count
		if trunc {
			anyTruncated = true
		}
		cov := CoverageObserved
		nextCursor := ""
		if trunc {
			cov = CoverageTruncated
			nextCursor = fmt.Sprintf("stream:%s:offset:%d", st, offset+returned)
		}
		scene.EventStreams = append(scene.EventStreams, EventStreamMeta{
			RepoScope:        repoScope,
			Stream:           st,
			MinSeq:           minSeq,
			MaxSeq:           maxSeq,
			TotalEvents:      count,
			ReturnedEvents:   returned,
			Truncated:        trunc,
			NextCursor:       nextCursor,
			Coverage:         cov,
			OutOfOrderClocks: outOfOrder,
			GappedRowIDs:     globalGapped || (count > 0 && (maxRID-minRID+1) > count),
		})
	}

	cov := CoverageObserved
	nextCursor := ""
	if anyTruncated || int64(offset+totalReturned) < totalAll {
		cov = CoverageTruncated
		nextCursor = fmt.Sprintf("offset:%d", offset+totalReturned)
	}
	recordCollection(CollectionCoverage{
		Table:        "events",
		RepoScope:    repoScope,
		Coverage:     cov,
		TotalRows:    totalAll,
		ReturnedRows: totalReturned,
		Limit:        eventLimit,
		Offset:       offset,
		Truncated:    cov == CoverageTruncated,
		NextCursor:   nextCursor,
		Notice:       "Exact COUNT(*) used instead of MAX(rowid); events ordered strictly per-stream by (seq, event_id).",
	})
}

func (a *AdapterV2) readClaims(
	ctx context.Context,
	db *sql.DB,
	repoScope string,
	limit, offset int,
	scene *Scene,
	addEntity func(SceneEntity),
	recordCollection func(CollectionCoverage),
	claimIDs map[string]bool,
) {
	var total int64
	_ = db.QueryRowContext(ctx, `SELECT COUNT(*) FROM claims`).Scan(&total)

	rows, err := db.QueryContext(ctx, `
		SELECT COALESCE(id,''), COALESCE(subject,''), COALESCE(kind,''), COALESCE(provenance,''), COALESCE(created_at,'')
		FROM claims
		ORDER BY id ASC
		LIMIT ? OFFSET ?
	`, limit, offset)
	if err != nil {
		recordCollection(CollectionCoverage{Table: "claims", RepoScope: repoScope, Coverage: CoveragePartial, TotalRows: total, Notice: err.Error()})
		return
	}
	defer rows.Close()

	returned := 0
	for rows.Next() {
		var id, subject, kind, prov, createdAt string
		if rows.Scan(&id, &subject, &kind, &prov, &createdAt) != nil {
			continue
		}
		returned++
		claimIDs[id] = true
		key := RecordKey{Kind: "claim", RepoScope: repoScope, ID: id}
		var flags []string
		missingProv := strings.TrimSpace(prov) == ""
		epState := "active"
		if missingProv {
			flags = append(flags, "missing_provenance")
			epState = "missing_provenance"
		}
		addEntity(SceneEntity{
			Key:            key,
			Label:          fallbackStr(subject, id),
			Subtitle:       fmt.Sprintf("claim kind=%s", kind),
			Stratum:        StratumSeed,
			Authority:      AuthorityAssertion,
			Coverage:       CoverageObserved,
			EpistemicState: epState,
			EpistemicFlags: flags,
			CreatedAt:      normalizeTimestamp(createdAt),
			Provenance: ProvenanceRef{
				Carrier:           "sqlite_table",
				SourceLocation:    "claims",
				PrimaryKey:        id,
				LegacyMissingProv: missingProv,
			},
			Fields: map[string]any{
				"subject":    subject,
				"kind":       kind,
				"provenance": prov,
			},
		})
		if missingProv {
			scene.Findings = append(scene.Findings, SceneFinding{
				FindingID:        fmt.Sprintf("finding:%s:missing_provenance:claim:%s", repoScope, id),
				RepoScope:        repoScope,
				Kind:             "missing_legacy_provenance",
				Severity:         "warning",
				Authority:        AuthorityAssertion,
				Title:            fmt.Sprintf("Legacy claim %s is missing provenance", id),
				Detail:           "Preserved verbatim with missing_provenance flag; provenance is never silently fabricated.",
				AffectedEntities: []string{key.CanonicalID()},
			})
		}
	}

	recordCollection(buildCollectionCoverage("claims", repoScope, total, returned, limit, offset))
}

func (a *AdapterV2) readProofEvents(
	ctx context.Context,
	db *sql.DB,
	repoScope, headSHA string,
	limit, offset int,
	scene *Scene,
	addEntity func(SceneEntity),
	recordCollection func(CollectionCoverage),
	trackers map[string]*claimProofTracker,
) {
	var total int64
	_ = db.QueryRowContext(ctx, `SELECT COUNT(*) FROM proof_events`).Scan(&total)

	rows, err := db.QueryContext(ctx, `
		SELECT COALESCE(event_id,''), COALESCE(claim_id,''), COALESCE(ts,''), COALESCE(surface,''), COALESCE(result,''), COALESCE(sla_seconds, 0)
		FROM proof_events
		ORDER BY ts ASC, event_id ASC
		LIMIT ? OFFSET ?
	`, limit, offset)
	if err != nil {
		recordCollection(CollectionCoverage{Table: "proof_events", RepoScope: repoScope, Coverage: CoveragePartial, TotalRows: total, Notice: err.Error()})
		return
	}
	defer rows.Close()

	returned := 0
	scanErrors := 0
	for rows.Next() {
		var eventID, claimID, tsRaw, surface, result string
		var slaSeconds int64
		if rows.Scan(&eventID, &claimID, &tsRaw, &surface, &result, &slaSeconds) != nil {
			scanErrors++
			continue
		}
		returned++
		ts := normalizeTimestamp(tsRaw)
		key := RecordKey{Kind: "proof_event", RepoScope: repoScope, ID: eventID}

		epState := normalizeProofToken(result)
		var flags []string
		disposition := epState
		if epState == "verified" {
			epState = "recorded_pass_unbound"
			disposition = "unknown_binding"
			flags = append(flags, "unbound_candidate")
		}

		tr, ok := trackers[claimID]
		if !ok {
			tr = &claimProofTracker{ClaimID: claimID}
			trackers[claimID] = tr
		}
		if ts >= tr.LatestTS {
			tr.LatestTS = ts
			tr.LatestResult = result
		}
		if isPassedToken(result) {
			tr.HasPass = true
			tr.PassEventIDs = append(tr.PassEventIDs, key.CanonicalID())
		} else if isFailedToken(result) {
			tr.HasFail = true
			tr.FailEventIDs = append(tr.FailEventIDs, key.CanonicalID())
		}

		addEntity(SceneEntity{
			Key:            key,
			Label:          fmt.Sprintf("%s (%s)", surface, result),
			Subtitle:       fmt.Sprintf("claim=%s", claimID),
			Stratum:        StratumLivingObject,
			Authority:      AuthorityImmutableHistory,
			Coverage:       CoverageObserved,
			EpistemicState: epState,
			EpistemicFlags: flags,
			CandidateBinding: &CandidateBinding{
				ObservedHeadSHA: headSHA,
				BindingSource:   "none",
				Disposition:     disposition,
			},
			CreatedAt: ts,
			Provenance: ProvenanceRef{
				Carrier:        "sqlite_table",
				SourceLocation: "proof_events",
				PrimaryKey:     eventID,
			},
			Fields: map[string]any{
				"claim_id":    claimID,
				"surface":     surface,
				"result":      result,
				"sla_seconds": slaSeconds,
			},
		})

		if claimID != "" {
			claimKey := RecordKey{Kind: "claim", RepoScope: repoScope, ID: claimID}
			scene.Edges = append(scene.Edges, SceneEdge{
				EdgeID:          fmt.Sprintf("fk:proof_event:%s:claim:%s", eventID, claimID),
				FromCanonicalID: key.CanonicalID(),
				ToCanonicalID:   claimKey.CanonicalID(),
				FromKey:         key,
				ToKey:           claimKey,
				EdgeKind:        "proves_claim",
				Basis:           BasisExplicitFK,
				Authority:       AuthorityImmutableHistory,
				Resolved:        true,
			})
		}
	}

	claimKeys := make([]string, 0, len(trackers))
	for cid := range trackers {
		claimKeys = append(claimKeys, cid)
	}
	sort.Strings(claimKeys)
	for _, cid := range claimKeys {
		tr := trackers[cid]
		if tr.HasPass && tr.HasFail {
			tr.Contradictory = true
			affected := append([]string{RecordKey{Kind: "claim", RepoScope: repoScope, ID: cid}.CanonicalID()}, tr.PassEventIDs...)
			affected = append(affected, tr.FailEventIDs...)

			for i := range scene.Entities {
				for _, aff := range affected {
					if scene.Entities[i].CanonicalID == aff {
						scene.Entities[i].EpistemicFlags = appendUniqueStr(scene.Entities[i].EpistemicFlags, "contradictory")
						if scene.Entities[i].Key.Kind == "claim" || scene.Entities[i].Key.Kind == "proof_event" || scene.Entities[i].EpistemicState == "verified" {
							scene.Entities[i].EpistemicState = "contradictory"
						}
					}
				}
			}
			scene.Findings = append(scene.Findings, SceneFinding{
				FindingID:        fmt.Sprintf("finding:%s:contradictory_proof:%s", repoScope, cid),
				RepoScope:        repoScope,
				Kind:             "contradictory_evidence",
				Severity:         "critical",
				Authority:        AuthorityImmutableHistory,
				Title:            fmt.Sprintf("Contradictory proof events for claim %s", cid),
				Detail:           fmt.Sprintf("Both passing (%d) and failing (%d) proof events exist for claim %s; contradiction preserved without collapsing to green.", len(tr.PassEventIDs), len(tr.FailEventIDs), cid),
				AffectedEntities: affected,
			})
		}
	}

	cov := buildCollectionCoverage("proof_events", repoScope, total, returned, limit, offset)
	if scanErrors > 0 || rows.Err() != nil {
		cov.Coverage = CoveragePartial
		cov.Notice = fmt.Sprintf("Failed to decode %d proof_events row(s).", scanErrors)
	}
	recordCollection(cov)
}

func (a *AdapterV2) readHealthCache(
	ctx context.Context,
	db *sql.DB,
	repoScope string,
	limit, offset int,
	scene *Scene,
	addEntity func(SceneEntity),
	recordCollection func(CollectionCoverage),
	trackers map[string]*claimProofTracker,
	claimIDs map[string]bool,
	claimsTruncated bool,
) {
	var total int64
	_ = db.QueryRowContext(ctx, `SELECT COUNT(*) FROM health_cache`).Scan(&total)

	rows, err := db.QueryContext(ctx, `
		SELECT COALESCE(claim_id,''), COALESCE(computed_state,''), COALESCE(reason,''), COALESCE(updated_at,'')
		FROM health_cache
		ORDER BY claim_id ASC
		LIMIT ? OFFSET ?
	`, limit, offset)
	if err != nil {
		recordCollection(CollectionCoverage{Table: "health_cache", RepoScope: repoScope, Coverage: CoveragePartial, TotalRows: total, Notice: err.Error()})
		return
	}
	defer rows.Close()

	returned := 0
	for rows.Next() {
		var claimID, state, reason, updatedRaw string
		if rows.Scan(&claimID, &state, &reason, &updatedRaw) != nil {
			continue
		}
		returned++
		updatedAt := normalizeTimestamp(updatedRaw)
		key := RecordKey{Kind: "health_cache", RepoScope: repoScope, ID: claimID}
		cov := CoverageObserved
		epState := "derived"
		flags := []string{"derived_non_authoritative"}

		if tr, ok := trackers[claimID]; ok {
			staleByTime := tr.LatestTS != "" && updatedAt != "" && updatedAt < tr.LatestTS
			disagrees := (isPassedToken(state) && isFailedToken(tr.LatestResult)) || (isFailedToken(state) && isPassedToken(tr.LatestResult))
			if staleByTime || disagrees || tr.Contradictory {
				cov = CoverageStale
				epState = "stale"
				flags = appendUniqueStr(flags, "stale_cache")
				if disagrees {
					flags = appendUniqueStr(flags, "contradictory")
				}
				scene.Findings = append(scene.Findings, SceneFinding{
					FindingID:        fmt.Sprintf("finding:%s:stale_cache:%s", repoScope, claimID),
					RepoScope:        repoScope,
					Kind:             "stale_cache",
					Severity:         "warning",
					Authority:        AuthorityDerivedCache,
					Title:            fmt.Sprintf("Stale derived health_cache for claim %s", claimID),
					Detail:           fmt.Sprintf("health_cache computed_state=%q (updated=%s) is stale or disagrees with latest proof_event result=%q (ts=%s); derived cache never overrides proof history.", state, updatedAt, tr.LatestResult, tr.LatestTS),
					AffectedEntities: []string{key.CanonicalID(), RecordKey{Kind: "claim", RepoScope: repoScope, ID: claimID}.CanonicalID()},
				})
			}
		}

		addEntity(SceneEntity{
			Key:            key,
			Label:          fmt.Sprintf("health_cache[%s]: %s", claimID, state),
			Subtitle:       reason,
			Stratum:        StratumLivingObject,
			Authority:      AuthorityDerivedCache,
			Coverage:       cov,
			EpistemicState: epState,
			EpistemicFlags: flags,
			UpdatedAt:      updatedAt,
			Provenance: ProvenanceRef{
				Carrier:        "sqlite_table",
				SourceLocation: "health_cache",
				PrimaryKey:     claimID,
			},
			Fields: map[string]any{
				"claim_id":       claimID,
				"computed_state": state,
				"reason":         reason,
			},
		})

		claimKey := RecordKey{Kind: "claim", RepoScope: repoScope, ID: claimID}
		resolved := claimIDs[claimID] || claimsTruncated
		scene.Edges = append(scene.Edges, SceneEdge{
			EdgeID:          fmt.Sprintf("fk:health_cache:%s:claim:%s", claimID, claimID),
			FromCanonicalID: key.CanonicalID(),
			ToCanonicalID:   claimKey.CanonicalID(),
			FromKey:         key,
			ToKey:           claimKey,
			EdgeKind:        "caches_claim_health",
			Basis:           BasisExplicitFK,
			Authority:       AuthorityDerivedCache,
			Resolved:        resolved,
		})
	}

	recordCollection(buildCollectionCoverage("health_cache", repoScope, total, returned, limit, offset))
}

func (a *AdapterV2) readTasksAndRelations(
	ctx context.Context,
	db *sql.DB,
	tables map[string]bool,
	repoScope string,
	limit, offset int,
	scene *Scene,
	addEntity func(SceneEntity),
	getEntity func(string) *SceneEntity,
	recordCollection func(CollectionCoverage),
	taskMeta map[string]taskSnapshotMeta,
) {

	resolvedDepsByTask := map[string][]string{}
	resolvedDepSet := map[string]map[string]bool{}
	if tables["task_dependencies"] {
		var depTotal int64
		_ = db.QueryRowContext(ctx, `SELECT COUNT(*) FROM task_dependencies`).Scan(&depTotal)
		if rows, err := db.QueryContext(ctx, `SELECT COALESCE(id,''), COALESCE(task_id,''), COALESCE(depends_on_task_id,'') FROM task_dependencies ORDER BY id ASC LIMIT ? OFFSET ?`, limit, offset); err == nil {
			depRet := 0
			for rows.Next() {
				var id, tid, depID string
				if rows.Scan(&id, &tid, &depID) == nil {
					depRet++
					resolvedDepsByTask[tid] = appendUniqueStr(resolvedDepsByTask[tid], depID)
					if resolvedDepSet[tid] == nil {
						resolvedDepSet[tid] = map[string]bool{}
					}
					resolvedDepSet[tid][depID] = true
					fromKey := RecordKey{Kind: "task", RepoScope: repoScope, ID: tid}
					toKey := RecordKey{Kind: "task", RepoScope: repoScope, ID: depID}
					scene.Edges = append(scene.Edges, SceneEdge{
						EdgeID:          fmt.Sprintf("fk:task_dep:%s", id),
						FromCanonicalID: fromKey.CanonicalID(),
						ToCanonicalID:   toKey.CanonicalID(),
						FromKey:         fromKey,
						ToKey:           toKey,
						EdgeKind:        "depends_on_resolved",
						Basis:           BasisExplicitFK,
						Authority:       AuthorityAuthoritativeOperational,
						Resolved:        true,
					})
				}
			}
			rows.Close()
			recordCollection(buildCollectionCoverage("task_dependencies", repoScope, depTotal, depRet, limit, offset))
		}
	}

	ownersByTask := map[string][]TaskOwnerRef{}
	if tables["task_owners"] {
		var ownTotal int64
		_ = db.QueryRowContext(ctx, `SELECT COUNT(*) FROM task_owners`).Scan(&ownTotal)
		if rows, err := db.QueryContext(ctx, `SELECT COALESCE(id,''), COALESCE(task_id,''), COALESCE(agent_id,''), COALESCE(claimed_at,''), COALESCE(claim_type,'secondary') FROM task_owners ORDER BY id ASC LIMIT ? OFFSET ?`, limit, offset); err == nil {
			ownRet := 0
			for rows.Next() {
				var id, tid, aid, claimedAt, claimType string
				if rows.Scan(&id, &tid, &aid, &claimedAt, &claimType) == nil {
					ownRet++
					ct := strings.TrimSpace(claimType)
					if ct == "" {
						ct = "secondary"
					}
					ownersByTask[tid] = append(ownersByTask[tid], TaskOwnerRef{
						OwnerRowID: id,
						AgentID:    aid,
						ClaimType:  ct,
						ClaimedAt:  normalizeTimestamp(claimedAt),
					})
					taskKey := RecordKey{Kind: "task", RepoScope: repoScope, ID: tid}
					agentKey := RecordKey{Kind: "agent", RepoScope: repoScope, ID: aid}
					edgeKind := "secondary_owner_of"
					if strings.EqualFold(ct, "primary") {
						edgeKind = "recorded_primary_owner_row"
					}
					scene.Edges = append(scene.Edges, SceneEdge{
						EdgeID:          fmt.Sprintf("fk:task_owner:%s", id),
						FromCanonicalID: agentKey.CanonicalID(),
						ToCanonicalID:   taskKey.CanonicalID(),
						FromKey:         agentKey,
						ToKey:           taskKey,
						EdgeKind:        edgeKind,
						Basis:           BasisExplicitFK,
						Authority:       AuthorityAuthoritativeOperational,
						Resolved:        true,
						Metadata:        map[string]any{"claim_type": ct, "grants_primary_custody": false},
					})
				}
			}
			rows.Close()
			recordCollection(buildCollectionCoverage("task_owners", repoScope, ownTotal, ownRet, limit, offset))
		}
	}

	var total int64
	_ = db.QueryRowContext(ctx, `SELECT COUNT(*) FROM tasks`).Scan(&total)
	cols, err := tableColumns(ctx, db, "tasks")
	if err != nil {
		recordCollection(CollectionCoverage{Table: "tasks", RepoScope: repoScope, Coverage: CoveragePartial, TotalRows: total, Notice: err.Error()})
		return
	}

	query := fmt.Sprintf(`
		SELECT
			COALESCE(id,''), %s, %s, %s, %s,
			%s, %s, %s, %s, %s,
			%s, %s, %s, %s, %s,
			%s, %s
		FROM tasks
		ORDER BY id ASC
		LIMIT ? OFFSET ?
	`,
		colOrDefault(cols, "title", "''"),
		colOrDefault(cols, "description", "''"),
		colOrDefault(cols, "status", "'open'"),
		colOrDefault(cols, "priority", "'medium'"),
		colOrDefault(cols, "owner", "''"),
		colOrDefault(cols, "assigned_to", "''"),
		colOrDefault(cols, "depends_on", "''"),
		colOrDefault(cols, "parent_task_id", "''"),
		colOrDefault(cols, "component", "''"),
		colOrDefault(cols, "lease_expires_at", "''"),
		colOrDefault(cols, "lease_generation", "0"),
		colOrDefault(cols, "lease_lifecycle", "''"),
		colOrDefault(cols, "intent_anchor", "''"),
		colOrDefault(cols, "revision", "0"),
		colOrDefault(cols, "created_at", "''"),
		colOrDefault(cols, "updated_at", "''"),
	)

	rows, err := db.QueryContext(ctx, query, limit, offset)
	if err != nil {
		recordCollection(CollectionCoverage{Table: "tasks", RepoScope: repoScope, Coverage: CoveragePartial, TotalRows: total, Notice: err.Error()})
		return
	}
	defer rows.Close()

	returned := 0
	type unresolvedDep struct {
		fromKey  RecordKey
		targetID string
	}
	var unresolvedDeps []unresolvedDep

	for rows.Next() {
		var id, title, desc, status, priority, owner, assignedTo, rawDeps, parentID, component string
		var leaseExp, leaseLifecycle, intentAnchor, createdAt, updatedAt string
		var leaseGen, revision int64
		if rows.Scan(
			&id, &title, &desc, &status, &priority,
			&owner, &assignedTo, &rawDeps, &parentID, &component,
			&leaseExp, &leaseGen, &leaseLifecycle, &intentAnchor, &revision,
			&createdAt, &updatedAt,
		) != nil {
			continue
		}
		returned++
		primaryCustody := strings.TrimSpace(assignedTo)
		authoredOwner := strings.TrimSpace(owner)
		secOwners := ownersByTask[id]
		resolvedDeps := resolvedDepsByTask[id]

		var unresolvedForTask []string
		for _, depID := range splitCSV(rawDeps) {
			if resolvedDepSet[id] != nil && resolvedDepSet[id][depID] {
				continue
			}
			unresolvedForTask = appendUniqueStr(unresolvedForTask, depID)
		}

		key := RecordKey{Kind: "task", RepoScope: repoScope, ID: id}
		var flags []string
		if len(unresolvedForTask) > 0 {
			flags = appendUniqueStr(flags, "has_unresolved_dependency")
			for _, targetID := range unresolvedForTask {
				unresolvedDeps = append(unresolvedDeps, unresolvedDep{fromKey: key, targetID: targetID})
			}
		}

		hasSecondaryOnly := primaryCustody == "" && len(secOwners) > 0
		if hasSecondaryOnly {
			flags = appendUniqueStr(flags, "secondary_owners_no_primary_custody")
			scene.Findings = append(scene.Findings, SceneFinding{
				FindingID:        fmt.Sprintf("finding:%s:secondary_owner:%s", repoScope, id),
				RepoScope:        repoScope,
				Kind:             "secondary_owner_not_primary",
				Severity:         "info",
				Authority:        AuthorityAuthoritativeOperational,
				Title:            fmt.Sprintf("Task %s has secondary owner(s) without primary custody", id),
				Detail:           "Secondary rows in task_owners are preserved separately and never promoted into primary custody (tasks.assigned_to remains empty).",
				AffectedEntities: []string{key.CanonicalID()},
			})
		}

		revCopy := revision
		lgCopy := leaseGen
		taskMeta[id] = taskSnapshotMeta{
			ID:              id,
			Title:           title,
			Status:          status,
			Revision:        revision,
			LeaseGeneration: leaseGen,
			AssignedTo:      primaryCustody,
		}

		addEntity(SceneEntity{
			Key:             key,
			Label:           fallbackStr(title, id),
			Subtitle:        fmt.Sprintf("status=%s rev=%d lease_gen=%d", status, revision, leaseGen),
			Stratum:         StratumGrowth,
			Authority:       AuthorityAuthoritativeOperational,
			Coverage:        CoverageObserved,
			EpistemicState:  strings.ToLower(strings.TrimSpace(status)),
			EpistemicFlags:  flags,
			Revision:        &revCopy,
			LeaseGeneration: &lgCopy,
			CreatedAt:       normalizeTimestamp(createdAt),
			UpdatedAt:       normalizeTimestamp(updatedAt),
			TaskCustody: &TaskCustodyDetails{
				PrimaryCustody:                 primaryCustody,
				AuthoredOwner:                  authoredOwner,
				SecondaryOwners:                secOwners,
				ResolvedDependencies:           resolvedDeps,
				UnresolvedAuthoredDependencies: unresolvedForTask,
				LeaseLifecycle:                 leaseLifecycle,
				LeaseExpiresAt:                 normalizeTimestamp(leaseExp),
				IntentAnchor:                   intentAnchor,
			},
			Provenance: ProvenanceRef{
				Carrier:        "sqlite_table",
				SourceLocation: "tasks",
				PrimaryKey:     id,
			},
			Fields: map[string]any{
				"description":     desc,
				"status":          status,
				"priority":        priority,
				"component":       component,
				"primary_custody": primaryCustody,
				"authored_owner":  authoredOwner,
			},
		})

		if strings.TrimSpace(parentID) != "" {
			parentKey := RecordKey{Kind: "task", RepoScope: repoScope, ID: strings.TrimSpace(parentID)}
			scene.Edges = append(scene.Edges, SceneEdge{
				EdgeID:          fmt.Sprintf("assert:task_parent:%s:%s", parentKey.ID, id),
				FromCanonicalID: parentKey.CanonicalID(),
				ToCanonicalID:   key.CanonicalID(),
				FromKey:         parentKey,
				ToKey:           key,
				EdgeKind:        "parent_of",
				Basis:           BasisRecordedAssertion,
				Authority:       AuthorityAuthoredInput,
				Resolved:        true,
			})
		}

		if primaryCustody != "" {
			agentKey := RecordKey{Kind: "agent", RepoScope: repoScope, ID: primaryCustody}
			scene.Edges = append(scene.Edges, SceneEdge{
				EdgeID:          fmt.Sprintf("custody:primary:%s:%s", primaryCustody, id),
				FromCanonicalID: agentKey.CanonicalID(),
				ToCanonicalID:   key.CanonicalID(),
				FromKey:         agentKey,
				ToKey:           key,
				EdgeKind:        "primary_custody",
				Basis:           BasisValidatedRef,
				Authority:       AuthorityAuthoritativeOperational,
				Resolved:        true,
			})
		}
	}

	for _, ud := range unresolvedDeps {
		targetKey := RecordKey{Kind: "task", RepoScope: repoScope, ID: ud.targetID}
		if getEntity(targetKey.CanonicalID()) == nil {
			addEntity(SceneEntity{
				Key:            targetKey,
				Label:          fmt.Sprintf("[unresolved] %s", ud.targetID),
				Subtitle:       "Authored depends_on target not present in tasks/task_dependencies",
				Stratum:        StratumGrowth,
				Authority:      AuthorityAssertion,
				Coverage:       CoverageMissing,
				EpistemicState: "unresolved",
				EpistemicFlags: []string{"unresolved"},
				Provenance: ProvenanceRef{
					Carrier:        "missing_target",
					SourceLocation: "tasks.depends_on",
					PrimaryKey:     ud.targetID,
				},
			})
		}
		edgeID := fmt.Sprintf("assert:depends_on_unresolved:%s:%s", ud.fromKey.ID, ud.targetID)
		scene.Edges = append(scene.Edges, SceneEdge{
			EdgeID:          edgeID,
			FromCanonicalID: ud.fromKey.CanonicalID(),
			ToCanonicalID:   targetKey.CanonicalID(),
			FromKey:         ud.fromKey,
			ToKey:           targetKey,
			EdgeKind:        "depends_on_authored_unresolved",
			Basis:           BasisRecordedAssertion,
			Authority:       AuthorityAuthoredInput,
			Resolved:        false,
			EpistemicFlags:  []string{"unresolved"},
		})
		scene.Findings = append(scene.Findings, SceneFinding{
			FindingID:        fmt.Sprintf("finding:%s:unresolved_dep:%s:%s", repoScope, ud.fromKey.ID, ud.targetID),
			RepoScope:        repoScope,
			Kind:             "unresolved_dependency",
			Severity:         "warning",
			Authority:        AuthorityAuthoredInput,
			Title:            fmt.Sprintf("Task %s has unresolved authored dependency %s", ud.fromKey.ID, ud.targetID),
			Detail:           "Preserved separately from resolved task_dependencies FK edges; target task does not exist in resolved dependency table.",
			AffectedEntities: []string{ud.fromKey.CanonicalID(), targetKey.CanonicalID()},
			AffectedEdges:    []string{edgeID},
		})
	}

	recordCollection(buildCollectionCoverage("tasks", repoScope, total, returned, limit, offset))
}

func (a *AdapterV2) readTaskVerification(
	ctx context.Context,
	db *sql.DB,
	repoScope, headSHA, headTreeSHA string,
	govInfo governanceSummaryInfo,
	limit, offset int,
	scene *Scene,
	addEntity func(SceneEntity),
	getEntity func(string) *SceneEntity,
	recordCollection func(CollectionCoverage),
	taskMeta map[string]taskSnapshotMeta,
	tasksTruncated bool,
) {
	var total int64
	_ = db.QueryRowContext(ctx, `SELECT COUNT(*) FROM task_verification`).Scan(&total)

	rows, err := db.QueryContext(ctx, `
		SELECT
			COALESCE(todo_id,''),
			COALESCE(proof_plan,'[]'),
			COALESCE(verification_artifacts,'[]'),
			COALESCE(last_verified_at,''),
			COALESCE(last_verified_status,''),
			COALESCE(last_verified_notes,''),
			COALESCE(verification_policy_days, 0),
			COALESCE(updated_at,'')
		FROM task_verification
		ORDER BY todo_id ASC
		LIMIT ? OFFSET ?
	`, limit, offset)
	if err != nil {
		recordCollection(CollectionCoverage{Table: "task_verification", RepoScope: repoScope, Coverage: CoveragePartial, TotalRows: total, Notice: err.Error()})
		return
	}
	defer rows.Close()

	returned := 0
	scanErrors := 0
	for rows.Next() {
		var tid, proofPlan, verArtifactsRaw, lastAt, lastStatus, notes, updatedAt string
		var policyDays int64
		if rows.Scan(&tid, &proofPlan, &verArtifactsRaw, &lastAt, &lastStatus, &notes, &policyDays, &updatedAt) != nil {
			scanErrors++
			continue
		}
		returned++

		binding, parseErr := extractCandidateBindingFromArtifacts(verArtifactsRaw, headSHA, headTreeSHA)
		key := RecordKey{Kind: "task_verification", RepoScope: repoScope, ID: tid}
		var flags []string
		epState := "claimed_unverified"
		binding.Disposition = "unknown_binding"

		if parseErr != nil {
			epState = "persistence_failed"
			binding.Disposition = "persistence_failed"
			flags = appendUniqueStr(flags, "persistence_failed")
			scene.Findings = append(scene.Findings, SceneFinding{
				FindingID:        fmt.Sprintf("finding:%s:persistence_failed:verify:%s", repoScope, tid),
				RepoScope:        repoScope,
				Kind:             "persistence_failed",
				Severity:         "critical",
				Authority:        AuthorityArtifactRef,
				Title:            fmt.Sprintf("Task verification %s has malformed verification_artifacts JSON", tid),
				Detail:           fmt.Sprintf("Malformed verification_artifacts JSON (%v); fails closed to persistence_failed.", parseErr),
				AffectedEntities: []string{key.CanonicalID(), RecordKey{Kind: "task", RepoScope: repoScope, ID: tid}.CanonicalID()},
			})
		} else if isFailedToken(lastStatus) {
			epState = "failed"
			binding.Disposition = "failed"
		} else if strings.EqualFold(strings.TrimSpace(lastStatus), "denied") {
			epState = "denied"
			binding.Disposition = "denied"
		} else if isPassedToken(lastStatus) {
			if binding.CandidateSHA == "" {
				epState = "claimed_unverified"
				binding.Disposition = "unknown_binding"
				flags = appendUniqueStr(flags, "unbound_candidate")
			} else if binding.MatchesHeadSHA != nil && !*binding.MatchesHeadSHA {
				epState = "stale"
				binding.Disposition = "historical_stale_head"
				flags = appendUniqueStr(flags, "candidate_sha_mismatch")
				scene.Findings = append(scene.Findings, SceneFinding{
					FindingID:        fmt.Sprintf("finding:%s:candidate_mismatch:verify:%s", repoScope, tid),
					RepoScope:        repoScope,
					Kind:             "candidate_sha_mismatch",
					Severity:         "critical",
					Authority:        AuthorityArtifactRef,
					Title:            fmt.Sprintf("Task verification %s bound to stale candidate %s != HEAD %s", tid, binding.CandidateSHA, headSHA),
					Detail:           "Verification artifact candidate_sha does not match currently observed HEAD; fails closed to stale rather than verified.",
					AffectedEntities: []string{key.CanonicalID(), RecordKey{Kind: "task", RepoScope: repoScope, ID: tid}.CanonicalID()},
				})
			} else if binding.MatchesHeadSHA != nil && *binding.MatchesHeadSHA {
				epState = "verified"
				binding.Disposition = "current_verified"
			}
		}

		if snapshot.IsSyntheticReceiptID(binding.ReceiptID) {
			binding.SyntheticReceipt = true
			epState = "denied"
			binding.Disposition = "synthetic_receipt"
			flags = appendUniqueStr(flags, "synthetic_receipt")
			scene.Findings = append(scene.Findings, SceneFinding{
				FindingID:        fmt.Sprintf("finding:%s:synthetic_receipt:verify:%s", repoScope, tid),
				RepoScope:        repoScope,
				Kind:             "synthetic_receipt",
				Severity:         "critical",
				Authority:        AuthorityArtifactRef,
				Title:            fmt.Sprintf("Task verification %s carries synthetic receipt %q", tid, binding.ReceiptID),
				Detail:           "Synthetic or placeholder receipt identifiers cannot certify current candidate verification.",
				AffectedEntities: []string{key.CanonicalID(), RecordKey{Kind: "task", RepoScope: repoScope, ID: tid}.CanonicalID()},
			})
		}

		if binding.TreeSHA != "" && headTreeSHA != "" && !strings.EqualFold(binding.TreeSHA, headTreeSHA) {
			binding.TreeMismatch = true
			if epState == "verified" {
				epState = "stale"
			}
			binding.Disposition = "mismatched_tree"
			flags = appendUniqueStr(flags, "tree_sha_mismatch")
			scene.Findings = append(scene.Findings, SceneFinding{
				FindingID:        fmt.Sprintf("finding:%s:tree_mismatch:verify:%s", repoScope, tid),
				RepoScope:        repoScope,
				Kind:             "tree_sha_mismatch",
				Severity:         "critical",
				Authority:        AuthorityArtifactRef,
				Title:            fmt.Sprintf("Task verification %s tree_sha %s != observed tree %s", tid, shortSHA(binding.TreeSHA), shortSHA(headTreeSHA)),
				Detail:           "Verification artifact tree_sha does not match observed checkout tree; fails closed.",
				AffectedEntities: []string{key.CanonicalID(), RecordKey{Kind: "task", RepoScope: repoScope, ID: tid}.CanonicalID()},
			})
		}
		if binding.BaseSHA != "" && govInfo.BaseSHA != "" && !strings.EqualFold(binding.BaseSHA, govInfo.BaseSHA) {
			binding.BaseMismatch = true
			if epState == "verified" {
				epState = "stale"
			}
			binding.Disposition = "mismatched_base"
			flags = appendUniqueStr(flags, "base_sha_mismatch")
			scene.Findings = append(scene.Findings, SceneFinding{
				FindingID:        fmt.Sprintf("finding:%s:base_mismatch:verify:%s", repoScope, tid),
				RepoScope:        repoScope,
				Kind:             "base_sha_mismatch",
				Severity:         "critical",
				Authority:        AuthorityArtifactRef,
				Title:            fmt.Sprintf("Task verification %s base_sha %s != accepted base %s", tid, shortSHA(binding.BaseSHA), shortSHA(govInfo.BaseSHA)),
				Detail:           "Verification artifact targets a different base revision than current governance baseline; fails closed.",
				AffectedEntities: []string{key.CanonicalID(), RecordKey{Kind: "task", RepoScope: repoScope, ID: tid}.CanonicalID()},
			})
		}
		if binding.PolicyRevision != "" && govInfo.PolicyRevision != "" && binding.PolicyRevision != govInfo.PolicyRevision {
			binding.PolicyMismatch = true
			if epState == "verified" {
				epState = "stale"
			}
			binding.Disposition = "mismatched_policy"
			flags = appendUniqueStr(flags, "policy_revision_mismatch")
			scene.Findings = append(scene.Findings, SceneFinding{
				FindingID:        fmt.Sprintf("finding:%s:policy_mismatch:verify:%s", repoScope, tid),
				RepoScope:        repoScope,
				Kind:             "policy_revision_mismatch",
				Severity:         "critical",
				Authority:        AuthorityArtifactRef,
				Title:            fmt.Sprintf("Task verification %s policy_revision %s != current policy %s", tid, binding.PolicyRevision, govInfo.PolicyRevision),
				Detail:           "Verification artifact was produced under a different policy revision; fails closed.",
				AffectedEntities: []string{key.CanonicalID(), RecordKey{Kind: "task", RepoScope: repoScope, ID: tid}.CanonicalID()},
			})
		}
		if binding.RepoScope != "" && !strings.EqualFold(binding.RepoScope, repoScope) {
			binding.RepoMismatch = true
			if epState == "verified" {
				epState = "stale"
			}
			binding.Disposition = "mismatched_repo"
			flags = appendUniqueStr(flags, "repo_scope_mismatch")
			scene.Findings = append(scene.Findings, SceneFinding{
				FindingID:        fmt.Sprintf("finding:%s:repo_mismatch:verify:%s", repoScope, tid),
				RepoScope:        repoScope,
				Kind:             "repo_scope_mismatch",
				Severity:         "critical",
				Authority:        AuthorityArtifactRef,
				Title:            fmt.Sprintf("Task verification %s targets repo %q != observed repo %q", tid, binding.RepoScope, repoScope),
				Detail:           "Cross-repository verification artifact cannot certify the current repository.",
				AffectedEntities: []string{key.CanonicalID(), RecordKey{Kind: "task", RepoScope: repoScope, ID: tid}.CanonicalID()},
			})
		}
		if binding.TaskID != "" && binding.TaskID != tid {
			binding.TaskMismatch = true
			if epState == "verified" {
				epState = "stale"
			}
			binding.Disposition = "mismatched_task"
			flags = appendUniqueStr(flags, "task_mismatch")
			scene.Findings = append(scene.Findings, SceneFinding{
				FindingID:        fmt.Sprintf("finding:%s:task_mismatch:verify:%s", repoScope, tid),
				RepoScope:        repoScope,
				Kind:             "task_mismatch",
				Severity:         "critical",
				Authority:        AuthorityArtifactRef,
				Title:            fmt.Sprintf("Task verification %s embeds artifact for different task %q", tid, binding.TaskID),
				Detail:           "Verification artifact bound to another task fails closed.",
				AffectedEntities: []string{key.CanonicalID(), RecordKey{Kind: "task", RepoScope: repoScope, ID: tid}.CanonicalID()},
			})
		}
		if snapshot.IsRetiredCustody(binding.CustodyState) {
			binding.CustodyRetired = true
			if epState == "verified" {
				epState = "stale"
			}
			binding.Disposition = "custody_retired"
			flags = appendUniqueStr(flags, "custody_retired")
			scene.Findings = append(scene.Findings, SceneFinding{
				FindingID:        fmt.Sprintf("finding:%s:custody_retired:verify:%s", repoScope, tid),
				RepoScope:        repoScope,
				Kind:             "custody_retired",
				Severity:         "warning",
				Authority:        AuthorityArtifactRef,
				Title:            fmt.Sprintf("Task verification %s has retired/expired custody (%s)", tid, binding.CustodyState),
				Detail:           "Historical evidence survives custody retirement without granting current authority.",
				AffectedEntities: []string{key.CanonicalID(), RecordKey{Kind: "task", RepoScope: repoScope, ID: tid}.CanonicalID()},
			})
		}

		if tm, ok := taskMeta[tid]; ok {
			if binding.TaskRevision != nil && *binding.TaskRevision != tm.Revision {
				binding.RevisionMismatch = true
				epState = "mismatched_fence"
				binding.Disposition = "mismatched_task"
				flags = appendUniqueStr(flags, "mismatched_fence")
				flags = appendUniqueStr(flags, "task_revision_mismatch")
				scene.Findings = append(scene.Findings, SceneFinding{
					FindingID:        fmt.Sprintf("finding:%s:revision_mismatch:verify:%s", repoScope, tid),
					RepoScope:        repoScope,
					Kind:             "task_revision_mismatch",
					Severity:         "critical",
					Authority:        AuthorityAuthoritativeOperational,
					Title:            fmt.Sprintf("Verification artifact for %s targets revision %d != current task revision %d", tid, *binding.TaskRevision, tm.Revision),
					Detail:           "Stale verification artifact from prior task CAS revision cannot certify the mutated task.",
					AffectedEntities: []string{key.CanonicalID(), RecordKey{Kind: "task", RepoScope: repoScope, ID: tid}.CanonicalID()},
				})
			}
			if binding.LeaseGeneration != nil && *binding.LeaseGeneration != tm.LeaseGeneration {
				binding.LeaseMismatch = true
				epState = "mismatched_fence"
				binding.Disposition = "custody_retired"
				flags = appendUniqueStr(flags, "mismatched_fence")
				flags = appendUniqueStr(flags, "lease_fence_mismatch")
				scene.Findings = append(scene.Findings, SceneFinding{
					FindingID:        fmt.Sprintf("finding:%s:lease_mismatch:verify:%s", repoScope, tid),
					RepoScope:        repoScope,
					Kind:             "lease_fence_mismatch",
					Severity:         "critical",
					Authority:        AuthorityAuthoritativeOperational,
					Title:            fmt.Sprintf("Verification artifact for %s targets lease_generation %d != task lease_generation %d", tid, *binding.LeaseGeneration, tm.LeaseGeneration),
					Detail:           "Lease generation fencing epoch mismatch fails closed.",
					AffectedEntities: []string{key.CanonicalID(), RecordKey{Kind: "task", RepoScope: repoScope, ID: tid}.CanonicalID()},
				})
			}
		} else if !tasksTruncated {
			flags = appendUniqueStr(flags, "orphaned")
		}

		if govInfo.FailedTaskIDs[tid] && isPassedToken(lastStatus) {
			epState = "contradictory"
			binding.Disposition = "contradictory"
			flags = appendUniqueStr(flags, "contradictory")
			scene.Findings = append(scene.Findings, SceneFinding{
				FindingID:        fmt.Sprintf("finding:%s:contradictory_verify:%s", repoScope, tid),
				RepoScope:        repoScope,
				Kind:             "contradictory_evidence",
				Severity:         "critical",
				Authority:        AuthorityArtifactRef,
				Title:            fmt.Sprintf("Task verification %s claims passed while governance.json validation failed", tid),
				Detail:           "Operational task_verification projection contradicts tracked .decapod/governance.json receipt; never collapsed to green.",
				AffectedEntities: []string{key.CanonicalID(), RecordKey{Kind: "governance_artifact", RepoScope: repoScope, ID: "governance.json"}.CanonicalID()},
			})
		}

		addEntity(SceneEntity{
			Key:              key,
			Label:            fmt.Sprintf("verify:%s (%s)", tid, epState),
			Subtitle:         fallbackStr(notes, fmt.Sprintf("last_verified_status=%s", lastStatus)),
			Stratum:          StratumLivingObject,
			Authority:        AuthorityArtifactRef,
			Coverage:         CoverageObserved,
			EpistemicState:   epState,
			EpistemicFlags:   flags,
			CandidateBinding: &binding,
			UpdatedAt:        normalizeTimestamp(fallbackStr(lastAt, updatedAt)),
			Provenance: ProvenanceRef{
				Carrier:        "sqlite_table",
				SourceLocation: "task_verification",
				PrimaryKey:     tid,
			},
			Fields: map[string]any{
				"todo_id":                  tid,
				"last_verified_status":     lastStatus,
				"verification_policy_days": policyDays,
				"proof_plan_raw":           proofPlan,
			},
		})

		taskKey := RecordKey{Kind: "task", RepoScope: repoScope, ID: tid}
		scene.Edges = append(scene.Edges, SceneEdge{
			EdgeID:          fmt.Sprintf("fk:task_verification:%s", tid),
			FromCanonicalID: key.CanonicalID(),
			ToCanonicalID:   taskKey.CanonicalID(),
			FromKey:         key,
			ToKey:           taskKey,
			EdgeKind:        "verifies_task",
			Basis:           BasisExplicitFK,
			Authority:       AuthorityArtifactRef,
			Resolved:        getEntity(taskKey.CanonicalID()) != nil || tasksTruncated,
			EpistemicFlags:  flags,
		})
	}

	cov := buildCollectionCoverage("task_verification", repoScope, total, returned, limit, offset)
	if scanErrors > 0 || rows.Err() != nil {
		cov.Coverage = CoveragePartial
		cov.Notice = fmt.Sprintf("Failed to decode %d task_verification row(s).", scanErrors)
	}
	recordCollection(cov)
}

func (a *AdapterV2) readAuthoringBindings(
	ctx context.Context,
	db *sql.DB,
	repoScope string,
	limit, offset int,
	scene *Scene,
	addEntity func(SceneEntity),
	getEntity func(string) *SceneEntity,
	recordCollection func(CollectionCoverage),
	taskMeta map[string]taskSnapshotMeta,
	releasedWorktrees map[string]string,
	tasksTruncated bool,
) {
	var total int64
	_ = db.QueryRowContext(ctx, `SELECT COUNT(*) FROM authoring_bindings`).Scan(&total)
	cols, err := tableColumns(ctx, db, "authoring_bindings")
	if err != nil {
		recordCollection(CollectionCoverage{Table: "authoring_bindings", RepoScope: repoScope, Coverage: CoveragePartial, TotalRows: total, Notice: err.Error()})
		return
	}
	query := fmt.Sprintf(`
		SELECT COALESCE(worktree_id,''), COALESCE(task_id,''), COALESCE(agent_id,''), COALESCE(lease_generation,0),
		       COALESCE(branch,''), COALESCE(repository_id,''), COALESCE(updated_at,''), %s, %s
		FROM authoring_bindings
		ORDER BY worktree_id ASC
		LIMIT ? OFFSET ?
	`, colOrDefault(cols, "ownership_kind", "'decapod_managed'"), colOrDefault(cols, "external_ref", "''"))

	rows, err := db.QueryContext(ctx, query, limit, offset)
	if err != nil {
		recordCollection(CollectionCoverage{Table: "authoring_bindings", RepoScope: repoScope, Coverage: CoveragePartial, TotalRows: total, Notice: err.Error()})
		return
	}
	defer rows.Close()

	returned := 0
	for rows.Next() {
		var wtID, taskID, agentID, branch, repoID, updatedAt, ownershipKind, extRef string
		var leaseGen int64
		if rows.Scan(&wtID, &taskID, &agentID, &leaseGen, &branch, &repoID, &updatedAt, &ownershipKind, &extRef) != nil {
			continue
		}
		returned++
		key := RecordKey{Kind: "authoring_binding", RepoScope: repoScope, ID: wtID}
		var flags []string
		epState := "active"
		if _, released := releasedWorktrees[wtID]; released {
			epState = "retired"
		}

		lgCopy := leaseGen
		binding := &CandidateBinding{
			LeaseGeneration: &lgCopy,
			BindingSource:   "authoring_bindings",
		}

		taskKey := RecordKey{Kind: "task", RepoScope: repoScope, ID: taskID}
		resolvedTask := true
		if tm, ok := taskMeta[taskID]; ok {
			if tm.LeaseGeneration != leaseGen {
				binding.LeaseMismatch = true
				epState = "mismatched_fence"
				flags = appendUniqueStr(flags, "mismatched_fence")
				flags = appendUniqueStr(flags, "lease_fence_mismatch")
				scene.Findings = append(scene.Findings, SceneFinding{
					FindingID:        fmt.Sprintf("finding:%s:lease_mismatch:binding:%s", repoScope, wtID),
					RepoScope:        repoScope,
					Kind:             "lease_fence_mismatch",
					Severity:         "critical",
					Authority:        AuthorityAuthoritativeOperational,
					Title:            fmt.Sprintf("Authoring binding %s lease_generation=%d != task %s lease_generation=%d", wtID, leaseGen, taskID, tm.LeaseGeneration),
					Detail:           "Stale worktree custody fence detected; mismatch preserved explicitly.",
					AffectedEntities: []string{key.CanonicalID(), taskKey.CanonicalID()},
				})
			}
		} else if taskID != "" && !tasksTruncated {
			resolvedTask = false
			flags = appendUniqueStr(flags, "orphaned")
			if getEntity(taskKey.CanonicalID()) == nil {
				addEntity(SceneEntity{
					Key:            taskKey,
					Label:          fmt.Sprintf("[orphaned] %s", taskID),
					Subtitle:       "Referenced by authoring_bindings but absent from tasks",
					Stratum:        StratumGrowth,
					Authority:      AuthorityAuthoritativeOperational,
					Coverage:       CoverageMissing,
					EpistemicState: "orphaned",
					EpistemicFlags: []string{"orphaned"},
					Provenance: ProvenanceRef{
						Carrier:        "missing_target",
						SourceLocation: "authoring_bindings.task_id",
						PrimaryKey:     taskID,
					},
				})
			}
			scene.Findings = append(scene.Findings, SceneFinding{
				FindingID:        fmt.Sprintf("finding:%s:orphan:binding:%s", repoScope, wtID),
				RepoScope:        repoScope,
				Kind:             "orphaned_reference",
				Severity:         "warning",
				Authority:        AuthorityAuthoritativeOperational,
				Title:            fmt.Sprintf("Authoring binding %s references missing task %s", wtID, taskID),
				Detail:           "Historical or orphaned binding preserved without fabricating active task custody.",
				AffectedEntities: []string{key.CanonicalID(), taskKey.CanonicalID()},
			})
		}

		addEntity(SceneEntity{
			Key:              key,
			Label:            fallbackStr(branch, wtID),
			Subtitle:         fmt.Sprintf("worktree=%s agent=%s lease_gen=%d", wtID, agentID, leaseGen),
			Stratum:          StratumGrowth,
			Authority:        AuthorityAuthoritativeOperational,
			Coverage:         CoverageObserved,
			EpistemicState:   epState,
			EpistemicFlags:   flags,
			LeaseGeneration:  &lgCopy,
			CandidateBinding: binding,
			UpdatedAt:        normalizeTimestamp(updatedAt),
			Provenance: ProvenanceRef{
				Carrier:        "sqlite_table",
				SourceLocation: "authoring_bindings",
				PrimaryKey:     wtID,
			},
			Fields: map[string]any{
				"task_id":        taskID,
				"agent_id":       agentID,
				"branch":         branch,
				"repository_id":  repoID,
				"ownership_kind": ownershipKind,
				"external_ref":   extRef,
			},
		})

		if taskID != "" {
			scene.Edges = append(scene.Edges, SceneEdge{
				EdgeID:          fmt.Sprintf("valref:binding_task:%s:%s", wtID, taskID),
				FromCanonicalID: key.CanonicalID(),
				ToCanonicalID:   taskKey.CanonicalID(),
				FromKey:         key,
				ToKey:           taskKey,
				EdgeKind:        "binds_task_custody",
				Basis:           BasisValidatedRef,
				Authority:       AuthorityAuthoritativeOperational,
				Resolved:        resolvedTask,
				EpistemicFlags:  flags,
			})
		}
	}

	recordCollection(buildCollectionCoverage("authoring_bindings", repoScope, total, returned, limit, offset))
}

func (a *AdapterV2) readDecisionSessions(
	ctx context.Context,
	db *sql.DB,
	repoScope string,
	limit, offset int,
	scene *Scene,
	addEntity func(SceneEntity),
	recordCollection func(CollectionCoverage),
	sessionIDs map[string]bool,
) {
	var total int64
	_ = db.QueryRowContext(ctx, `SELECT COUNT(*) FROM sessions`).Scan(&total)
	rows, err := db.QueryContext(ctx, `
		SELECT COALESCE(id,''), COALESCE(tree_id,''), COALESCE(title,''), COALESCE(status,''), COALESCE(actor,''), COALESCE(created_at,''), COALESCE(updated_at,'')
		FROM sessions
		ORDER BY id ASC
		LIMIT ? OFFSET ?
	`, limit, offset)
	if err != nil {
		recordCollection(CollectionCoverage{Table: "sessions", RepoScope: repoScope, Coverage: CoveragePartial, TotalRows: total, Notice: err.Error()})
		return
	}
	defer rows.Close()

	returned := 0
	for rows.Next() {
		var id, treeID, title, status, actor, createdAt, updatedAt string
		if rows.Scan(&id, &treeID, &title, &status, &actor, &createdAt, &updatedAt) != nil {
			continue
		}
		returned++
		sessionIDs[id] = true

		key := RecordKey{Kind: "decision_session", RepoScope: repoScope, ID: id}
		addEntity(SceneEntity{
			Key:            key,
			Label:          fallbackStr(title, id),
			Subtitle:       fmt.Sprintf("decision_session tree=%s actor=%s", treeID, actor),
			Stratum:        StratumRoot,
			Authority:      AuthorityImmutableHistory,
			Coverage:       CoverageObserved,
			EpistemicState: strings.ToLower(strings.TrimSpace(fallbackStr(status, "recorded"))),
			CreatedAt:      normalizeTimestamp(createdAt),
			UpdatedAt:      normalizeTimestamp(updatedAt),
			Provenance: ProvenanceRef{
				Carrier:        "sqlite_table",
				SourceLocation: "sessions",
				PrimaryKey:     id,
			},
			Fields: map[string]any{
				"tree_id":       treeID,
				"actor":         actor,
				"status":        status,
				"is_workspace":  false,
				"disjoint_from": "authoring_bindings and cloud-sessions",
			},
		})
	}
	recordCollection(buildCollectionCoverage("sessions", repoScope, total, returned, limit, offset))
}

func (a *AdapterV2) readDecisions(
	ctx context.Context,
	db *sql.DB,
	repoScope string,
	limit, offset int,
	scene *Scene,
	addEntity func(SceneEntity),
	recordCollection func(CollectionCoverage),
	sessionIDs map[string]bool,
	revokedDecisions map[string]string,
	sessionsTruncated bool,
) {
	var total int64
	_ = db.QueryRowContext(ctx, `SELECT COUNT(*) FROM decisions`).Scan(&total)
	rows, err := db.QueryContext(ctx, `
		SELECT COALESCE(id,''), COALESCE(session_id,''), COALESCE(question_text,''), COALESCE(chosen_label,''),
		       COALESCE(rationale,''), COALESCE(user_note,''), COALESCE(federation_node_id,''), COALESCE(actor,''), COALESCE(created_at,'')
		FROM decisions
		ORDER BY id ASC
		LIMIT ? OFFSET ?
	`, limit, offset)
	if err != nil {
		recordCollection(CollectionCoverage{Table: "decisions", RepoScope: repoScope, Coverage: CoveragePartial, TotalRows: total, Notice: err.Error()})
		return
	}
	defer rows.Close()

	returned := 0
	for rows.Next() {
		var id, sessID, qText, chosen, rationale, userNote, fedNodeID, actor, createdAt string
		if rows.Scan(&id, &sessID, &qText, &chosen, &rationale, &userNote, &fedNodeID, &actor, &createdAt) != nil {
			continue
		}
		returned++
		key := RecordKey{Kind: "decision", RepoScope: repoScope, ID: id}
		epState := "recorded"
		var flags []string
		if revEv, revoked := revokedDecisions[id]; revoked {
			epState = "revoked"
			flags = appendUniqueStr(flags, "revoked")
			scene.Findings = append(scene.Findings, SceneFinding{
				FindingID:        fmt.Sprintf("finding:%s:revoked_decision:%s", repoScope, id),
				RepoScope:        repoScope,
				Kind:             "revoked_decision",
				Severity:         "warning",
				Authority:        AuthorityImmutableHistory,
				Title:            fmt.Sprintf("Decision %s was revoked/superseded by event %s", id, revEv),
				Detail:           "Historical decision preserved verbatim with revoked epistemic state; does not confer current authorization.",
				AffectedEntities: []string{key.CanonicalID()},
				EvidenceRefs:     []string{RecordKey{Kind: "event", RepoScope: repoScope, ID: revEv}.CanonicalID()},
			})
		}

		addEntity(SceneEntity{
			Key:            key,
			Label:          fallbackStr(qText, id),
			Subtitle:       fmt.Sprintf("chosen=%s actor=%s", chosen, actor),
			Stratum:        StratumRoot,
			Authority:      AuthorityImmutableHistory,
			Coverage:       CoverageObserved,
			EpistemicState: epState,
			EpistemicFlags: flags,
			CreatedAt:      normalizeTimestamp(createdAt),
			Provenance: ProvenanceRef{
				Carrier:        "sqlite_table",
				SourceLocation: "decisions",
				PrimaryKey:     id,
			},
			Fields: map[string]any{
				"session_id":         sessID,
				"chosen_label":       chosen,
				"rationale":          rationale,
				"user_note":          userNote,
				"federation_node_id": fedNodeID,
				"actor":              actor,
			},
		})

		if sessID != "" {
			sessKey := RecordKey{Kind: "decision_session", RepoScope: repoScope, ID: sessID}
			scene.Edges = append(scene.Edges, SceneEdge{
				EdgeID:          fmt.Sprintf("fk:decision_session:%s:%s", id, sessID),
				FromCanonicalID: key.CanonicalID(),
				ToCanonicalID:   sessKey.CanonicalID(),
				FromKey:         key,
				ToKey:           sessKey,
				EdgeKind:        "belongs_to_decision_session",
				Basis:           BasisExplicitFK,
				Authority:       AuthorityImmutableHistory,
				Resolved:        sessionIDs[sessID] || sessionsTruncated,
			})
		}
		if fedNodeID != "" {
			nodeKey := RecordKey{Kind: "federation_node", RepoScope: repoScope, ID: fedNodeID}
			scene.Edges = append(scene.Edges, SceneEdge{
				EdgeID:          fmt.Sprintf("adv:decision_node:%s:%s", id, fedNodeID),
				FromCanonicalID: key.CanonicalID(),
				ToCanonicalID:   nodeKey.CanonicalID(),
				FromKey:         key,
				ToKey:           nodeKey,
				EdgeKind:        "references_advisory_node",
				Basis:           BasisInferredRef,
				Authority:       AuthorityAdvisoryKnowledge,
				Resolved:        true,
			})
		}
	}
	recordCollection(buildCollectionCoverage("decisions", repoScope, total, returned, limit, offset))
}

func (a *AdapterV2) readApprovals(
	ctx context.Context,
	db *sql.DB,
	repoScope string,
	now time.Time,
	limit, offset int,
	scene *Scene,
	addEntity func(SceneEntity),
	recordCollection func(CollectionCoverage),
	revokedApprovals map[string]string,
) {
	var total int64
	_ = db.QueryRowContext(ctx, `SELECT COUNT(*) FROM approvals`).Scan(&total)
	rows, err := db.QueryContext(ctx, `
		SELECT COALESCE(approval_id,''), COALESCE(action_fingerprint,''), COALESCE(actor,''), COALESCE(ts,''), COALESCE(scope,''), COALESCE(expires_at,'')
		FROM approvals
		ORDER BY approval_id ASC
		LIMIT ? OFFSET ?
	`, limit, offset)
	if err != nil {
		recordCollection(CollectionCoverage{Table: "approvals", RepoScope: repoScope, Coverage: CoveragePartial, TotalRows: total, Notice: err.Error()})
		return
	}
	defer rows.Close()

	returned := 0
	for rows.Next() {
		var id, fp, actor, tsRaw, scope, expRaw string
		if rows.Scan(&id, &fp, &actor, &tsRaw, &scope, &expRaw) != nil {
			continue
		}
		returned++
		key := RecordKey{Kind: "approval", RepoScope: repoScope, ID: id}
		expTS := normalizeTimestamp(expRaw)
		epState := "approved_action_only"
		flags := []string{"approval_not_delivery_proof"}

		if revEv, revoked := revokedApprovals[id]; revoked {
			epState = "revoked"
			flags = appendUniqueStr(flags, "revoked")
			scene.Findings = append(scene.Findings, SceneFinding{
				FindingID:        fmt.Sprintf("finding:%s:revoked_approval:%s", repoScope, id),
				RepoScope:        repoScope,
				Kind:             "revoked_approval",
				Severity:         "critical",
				Authority:        AuthorityAuthoritativeOperational,
				Title:            fmt.Sprintf("Approval %s was revoked by event %s", id, revEv),
				Detail:           "Revoked approval preserved historically; never grants active approval or proof.",
				AffectedEntities: []string{key.CanonicalID()},
				EvidenceRefs:     []string{RecordKey{Kind: "event", RepoScope: repoScope, ID: revEv}.CanonicalID()},
			})
		} else if expTS != "" {
			if parsed, err := time.Parse(time.RFC3339, expTS); err == nil && parsed.Before(now) {
				epState = "expired"
				flags = appendUniqueStr(flags, "expired")
				scene.Findings = append(scene.Findings, SceneFinding{
					FindingID:        fmt.Sprintf("finding:%s:expired_approval:%s", repoScope, id),
					RepoScope:        repoScope,
					Kind:             "expired_approval",
					Severity:         "warning",
					Authority:        AuthorityAuthoritativeOperational,
					Title:            fmt.Sprintf("Approval %s expired at %s", id, expTS),
					Detail:           "Expired approval preserved for audit; does not authorize current actions.",
					AffectedEntities: []string{key.CanonicalID()},
				})
			}
		}

		addEntity(SceneEntity{
			Key:            key,
			Label:          fmt.Sprintf("Approval by %s", actor),
			Subtitle:       fmt.Sprintf("scope=%s fp=%s", scope, fp),
			Stratum:        StratumLivingObject,
			Authority:      AuthorityAuthoritativeOperational,
			Coverage:       CoverageObserved,
			EpistemicState: epState,
			EpistemicFlags: flags,
			CreatedAt:      normalizeTimestamp(tsRaw),
			Provenance: ProvenanceRef{
				Carrier:        "sqlite_table",
				SourceLocation: "approvals",
				PrimaryKey:     id,
			},
			Fields: map[string]any{
				"action_fingerprint": fp,
				"actor":              actor,
				"scope":              scope,
				"expires_at":         expTS,
			},
		})
	}
	recordCollection(buildCollectionCoverage("approvals", repoScope, total, returned, limit, offset))
}

func (a *AdapterV2) readObligations(
	ctx context.Context,
	db *sql.DB,
	tables map[string]bool,
	repoScope, headSHA string,
	limit, offset int,
	scene *Scene,
	addEntity func(SceneEntity),
	recordCollection func(CollectionCoverage),
) {
	var total int64
	_ = db.QueryRowContext(ctx, `SELECT COUNT(*) FROM obligations`).Scan(&total)
	rows, err := db.QueryContext(ctx, `
		SELECT COALESCE(id,''), COALESCE(intent_ref,''), COALESCE(risk_tier,''), COALESCE(required_proofs,'[]'),
		       COALESCE(state_commit_root,''), COALESCE(status,'open'), COALESCE(created_at,''), COALESCE(updated_at,'')
		FROM obligations
		ORDER BY id ASC
		LIMIT ? OFFSET ?
	`, limit, offset)
	if err != nil {
		recordCollection(CollectionCoverage{Table: "obligations", RepoScope: repoScope, Coverage: CoveragePartial, TotalRows: total, Notice: err.Error()})
		return
	}
	defer rows.Close()

	returned := 0
	for rows.Next() {
		var id, intentRef, riskTier, reqProofs, commitRoot, status, createdAt, updatedAt string
		if rows.Scan(&id, &intentRef, &riskTier, &reqProofs, &commitRoot, &status, &createdAt, &updatedAt) != nil {
			continue
		}
		returned++
		key := RecordKey{Kind: "obligation", RepoScope: repoScope, ID: id}
		var binding *CandidateBinding
		var flags []string
		if strings.TrimSpace(commitRoot) != "" {
			binding = &CandidateBinding{
				CandidateSHA:  strings.TrimSpace(commitRoot),
				BindingSource: "obligation.state_commit_root",
			}
			if headSHA != "" {
				m := strings.EqualFold(strings.TrimSpace(commitRoot), headSHA)
				binding.MatchesHeadSHA = &m
				if !m {
					flags = appendUniqueStr(flags, "candidate_sha_mismatch")
				}
			}
		}
		addEntity(SceneEntity{
			Key:              key,
			Label:            fmt.Sprintf("[%s] %s", riskTier, fallbackStr(intentRef, id)),
			Subtitle:         fmt.Sprintf("status=%s commit=%s", status, shortSHA(commitRoot)),
			Stratum:          StratumRoot,
			Authority:        AuthorityAuthoritativeOperational,
			Coverage:         CoverageObserved,
			EpistemicState:   strings.ToLower(strings.TrimSpace(status)),
			EpistemicFlags:   flags,
			CandidateBinding: binding,
			CreatedAt:        normalizeTimestamp(createdAt),
			UpdatedAt:        normalizeTimestamp(updatedAt),
			Provenance: ProvenanceRef{
				Carrier:        "sqlite_table",
				SourceLocation: "obligations",
				PrimaryKey:     id,
			},
			Fields: map[string]any{
				"intent_ref":        intentRef,
				"risk_tier":         riskTier,
				"required_proofs":   reqProofs,
				"state_commit_root": commitRoot,
			},
		})
	}
	recordCollection(buildCollectionCoverage("obligations", repoScope, total, returned, limit, offset))

	if tables["obligation_edges"] {
		var eTotal int64
		_ = db.QueryRowContext(ctx, `SELECT COUNT(*) FROM obligation_edges`).Scan(&eTotal)
		if eRows, err := db.QueryContext(ctx, `SELECT COALESCE(edge_id,''), COALESCE(from_id,''), COALESCE(to_id,''), COALESCE(kind,'depends_on') FROM obligation_edges ORDER BY edge_id ASC LIMIT ? OFFSET ?`, limit, offset); err == nil {
			eRet := 0
			for eRows.Next() {
				var eid, fromID, toID, kind string
				if eRows.Scan(&eid, &fromID, &toID, &kind) == nil {
					eRet++
					fk := RecordKey{Kind: "obligation", RepoScope: repoScope, ID: fromID}
					tk := RecordKey{Kind: "obligation", RepoScope: repoScope, ID: toID}
					scene.Edges = append(scene.Edges, SceneEdge{
						EdgeID:          fmt.Sprintf("fk:obligation_edge:%s", eid),
						FromCanonicalID: fk.CanonicalID(),
						ToCanonicalID:   tk.CanonicalID(),
						FromKey:         fk,
						ToKey:           tk,
						EdgeKind:        "obligation_" + kind,
						Basis:           BasisExplicitFK,
						Authority:       AuthorityAuthoritativeOperational,
						Resolved:        true,
					})
				}
			}
			eRows.Close()
			recordCollection(buildCollectionCoverage("obligation_edges", repoScope, eTotal, eRet, limit, offset))
		}
	}
}

func (a *AdapterV2) readAgents(
	ctx context.Context,
	db *sql.DB,
	repoScope string,
	limit, offset int,
	scene *Scene,
	addEntity func(SceneEntity),
	recordCollection func(CollectionCoverage),
) {
	var total int64
	_ = db.QueryRowContext(ctx, `SELECT COUNT(*) FROM agents`).Scan(&total)
	rows, err := db.QueryContext(ctx, `
		SELECT COALESCE(agent_id,''), COALESCE(trust_level,'basic'), COALESCE(status,'active'), COALESCE(last_seen,''), COALESCE(updated_at,'')
		FROM agents
		ORDER BY agent_id ASC
		LIMIT ? OFFSET ?
	`, limit, offset)
	if err != nil {
		recordCollection(CollectionCoverage{Table: "agents", RepoScope: repoScope, Coverage: CoveragePartial, TotalRows: total, Notice: err.Error()})
		return
	}
	defer rows.Close()
	returned := 0
	for rows.Next() {
		var id, trust, status, lastSeen, updatedAt string
		if rows.Scan(&id, &trust, &status, &lastSeen, &updatedAt) != nil {
			continue
		}
		returned++
		addEntity(SceneEntity{
			Key:            RecordKey{Kind: "agent", RepoScope: repoScope, ID: id},
			Label:          id,
			Subtitle:       fmt.Sprintf("trust=%s status=%s", trust, status),
			Stratum:        StratumGrowth,
			Authority:      AuthorityAuthoritativeOperational,
			Coverage:       CoverageObserved,
			EpistemicState: strings.ToLower(strings.TrimSpace(status)),
			UpdatedAt:      normalizeTimestamp(fallbackStr(lastSeen, updatedAt)),
			Provenance: ProvenanceRef{
				Carrier:        "sqlite_table",
				SourceLocation: "agents",
				PrimaryKey:     id,
			},
			Fields: map[string]any{"trust_level": trust, "status": status, "last_seen": normalizeTimestamp(lastSeen)},
		})
	}
	recordCollection(buildCollectionCoverage("agents", repoScope, total, returned, limit, offset))
}

func (a *AdapterV2) readRiskZones(
	ctx context.Context,
	db *sql.DB,
	repoScope string,
	limit, offset int,
	scene *Scene,
	addEntity func(SceneEntity),
	recordCollection func(CollectionCoverage),
) {
	var total int64
	_ = db.QueryRowContext(ctx, `SELECT COUNT(*) FROM risk_zones`).Scan(&total)
	rows, err := db.QueryContext(ctx, `
		SELECT COALESCE(id,''), COALESCE(zone_name,''), COALESCE(description,''), COALESCE(required_trust_level,'basic'), COALESCE(requires_approval,0), COALESCE(created_at,'')
		FROM risk_zones
		ORDER BY id ASC
		LIMIT ? OFFSET ?
	`, limit, offset)
	if err != nil {
		return
	}
	defer rows.Close()
	returned := 0
	for rows.Next() {
		var id, name, desc, trust, createdAt string
		var reqApp int
		if rows.Scan(&id, &name, &desc, &trust, &reqApp, &createdAt) != nil {
			continue
		}
		returned++
		addEntity(SceneEntity{
			Key:            RecordKey{Kind: "risk_zone", RepoScope: repoScope, ID: id},
			Label:          fallbackStr(name, id),
			Subtitle:       fmt.Sprintf("trust=%s approval=%v", trust, reqApp != 0),
			Stratum:        StratumSeed,
			Authority:      AuthorityAuthoritativeOperational,
			Coverage:       CoverageObserved,
			EpistemicState: "enforced",
			CreatedAt:      normalizeTimestamp(createdAt),
			Provenance: ProvenanceRef{
				Carrier:        "sqlite_table",
				SourceLocation: "risk_zones",
				PrimaryKey:     id,
			},
			Fields: map[string]any{"zone_name": name, "description": desc, "required_trust_level": trust, "requires_approval": reqApp != 0},
		})
	}
	recordCollection(buildCollectionCoverage("risk_zones", repoScope, total, returned, limit, offset))
}

func (a *AdapterV2) readFederationNodes(
	ctx context.Context,
	db *sql.DB,
	tables map[string]bool,
	repoScope string,
	limit, offset int,
	scene *Scene,
	addEntity func(SceneEntity),
	recordCollection func(CollectionCoverage),
) {
	var total int64
	_ = db.QueryRowContext(ctx, `SELECT COUNT(*) FROM nodes`).Scan(&total)
	rows, err := db.QueryContext(ctx, `
		SELECT COALESCE(id,''), COALESCE(node_type,'knowledge'), COALESCE(status,'active'), COALESCE(title,''), COALESCE(body,''), COALESCE(effective_from,''), COALESCE(effective_to,''), COALESCE(updated_at,'')
		FROM nodes
		ORDER BY id ASC
		LIMIT ? OFFSET ?
	`, limit, offset)
	if err != nil {
		return
	}
	defer rows.Close()
	returned := 0
	for rows.Next() {
		var id, ntype, status, title, body, effFrom, effTo, updatedAt string
		if rows.Scan(&id, &ntype, &status, &title, &body, &effFrom, &effTo, &updatedAt) != nil {
			continue
		}
		returned++
		addEntity(SceneEntity{
			Key:            RecordKey{Kind: "federation_node", RepoScope: repoScope, ID: id},
			Label:          fallbackStr(title, id),
			Subtitle:       fmt.Sprintf("advisory node_type=%s", ntype),
			Stratum:        StratumRoot,
			Authority:      AuthorityAdvisoryKnowledge,
			Coverage:       CoverageObserved,
			EpistemicState: "advisory",
			EpistemicFlags: []string{"advisory_non_authoritative"},
			UpdatedAt:      normalizeTimestamp(updatedAt),
			Provenance: ProvenanceRef{
				Carrier:        "sqlite_table",
				SourceLocation: "nodes",
				PrimaryKey:     id,
			},
			Fields: map[string]any{
				"node_type":      ntype,
				"status":         status,
				"body":           body,
				"effective_from": effFrom,
				"effective_to":   effTo,
			},
		})
	}
	recordCollection(buildCollectionCoverage("nodes", repoScope, total, returned, limit, offset))

	if tables["node_edges"] {
		var eTotal int64
		_ = db.QueryRowContext(ctx, `SELECT COUNT(*) FROM node_edges`).Scan(&eTotal)
		if eRows, err := db.QueryContext(ctx, `SELECT COALESCE(id,''), COALESCE(source_id,''), COALESCE(target_id,''), COALESCE(edge_type,'relates_to') FROM node_edges ORDER BY id ASC LIMIT ? OFFSET ?`, limit, offset); err == nil {
			eRet := 0
			for eRows.Next() {
				var eid, src, dst, etype string
				if eRows.Scan(&eid, &src, &dst, &etype) == nil {
					eRet++
					fk := RecordKey{Kind: "federation_node", RepoScope: repoScope, ID: src}
					tk := RecordKey{Kind: "federation_node", RepoScope: repoScope, ID: dst}
					scene.Edges = append(scene.Edges, SceneEdge{
						EdgeID:          fmt.Sprintf("adv:node_edge:%s", eid),
						FromCanonicalID: fk.CanonicalID(),
						ToCanonicalID:   tk.CanonicalID(),
						FromKey:         fk,
						ToKey:           tk,
						EdgeKind:        "node_edge:" + etype,
						Basis:           BasisInferredRef,
						Authority:       AuthorityAdvisoryKnowledge,
						Resolved:        true,
					})
				}
			}
			eRows.Close()
			recordCollection(buildCollectionCoverage("node_edges", repoScope, eTotal, eRet, limit, offset))
		}
	}
}

func (a *AdapterV2) readKnowledge(
	ctx context.Context,
	db *sql.DB,
	repoScope string,
	limit, offset int,
	scene *Scene,
	addEntity func(SceneEntity),
	recordCollection func(CollectionCoverage),
) {
	var total int64
	_ = db.QueryRowContext(ctx, `SELECT COUNT(*) FROM knowledge`).Scan(&total)
	cols, err := tableColumns(ctx, db, "knowledge")
	if err != nil {
		return
	}
	type knowledgePromotionMeta struct {
		approvedBy string
		actor      string
	}
	promotions := map[string]knowledgePromotionMeta{}
	if promoCols, pErr := tableColumns(ctx, db, "knowledge_promotions"); pErr == nil && len(promoCols) > 0 {
		pQuery := fmt.Sprintf(`
			SELECT %s, %s, %s
			FROM knowledge_promotions
		`, colOrDefault(promoCols, "source_entry_id", "''"), colOrDefault(promoCols, "approved_by", "''"), colOrDefault(promoCols, "actor", "''"))
		if pRows, qErr := db.QueryContext(ctx, pQuery); qErr == nil {
			for pRows.Next() {
				var srcID, approvedBy, actor string
				if pRows.Scan(&srcID, &approvedBy, &actor) == nil {
					srcID = strings.TrimSpace(srcID)
					if srcID != "" {
						promotions[srcID] = knowledgePromotionMeta{
							approvedBy: strings.TrimSpace(approvedBy),
							actor:      strings.TrimSpace(actor),
						}
					}
				}
			}
			_ = pRows.Close()
		}
	}

	query := fmt.Sprintf(`
		SELECT COALESCE(id,''), COALESCE(title,''), COALESCE(content,''), COALESCE(provenance,''), %s, %s, %s, COALESCE(created_at,'')
		FROM knowledge
		ORDER BY id ASC
		LIMIT ? OFFSET ?
	`, colOrDefault(cols, "claim_id", "''"), colOrDefault(cols, "status", "'active'"), colOrDefault(cols, "supersedes_id", "''"))
	rows, err := db.QueryContext(ctx, query, limit, offset)
	if err != nil {
		return
	}
	defer rows.Close()
	returned := 0
	for rows.Next() {
		var id, title, content, prov, claimID, status, supersedesID, createdAt string
		if rows.Scan(&id, &title, &content, &prov, &claimID, &status, &supersedesID, &createdAt) != nil {
			continue
		}
		returned++
		key := RecordKey{Kind: "knowledge", RepoScope: repoScope, ID: id}
		statusLow := strings.ToLower(strings.TrimSpace(status))
		promo := promotions[strings.TrimSpace(id)]
		selfApproved := promo.approvedBy != "" && promo.actor != "" && strings.EqualFold(promo.approvedBy, promo.actor)
		separateAuth := promo.approvedBy != "" && (promo.actor == "" || !strings.EqualFold(promo.approvedBy, promo.actor))

		epState := "provisional"
		flags := []string{"advisory_non_authoritative"}
		switch {
		case statusLow == "superseded" || statusLow == "retracted" || statusLow == "archived" || statusLow == "deprecated":
			epState = "superseded"
			flags = appendUniqueStr(flags, "superseded_knowledge")
		case selfApproved:
			epState = "provisional"
			flags = appendUniqueStr(flags, "self_approval_demoted")
		case separateAuth:
			epState = "promoted"
			flags = appendUniqueStr(flags, "independently_promoted_knowledge")
		case statusLow == "promoted" || statusLow == "accepted" || statusLow == "verified":
			epState = "provisional"
			flags = appendUniqueStr(flags, "promotion_authorization_unverified")
		}
		missingProv := strings.TrimSpace(prov) == ""
		if missingProv {
			flags = appendUniqueStr(flags, "missing_provenance")
		}
		addEntity(SceneEntity{
			Key:            key,
			Label:          fallbackStr(title, id),
			Subtitle:       fmt.Sprintf("knowledge status=%s tier=%s", status, epState),
			Stratum:        StratumRoot,
			Authority:      AuthorityAdvisoryKnowledge,
			Coverage:       CoverageObserved,
			EpistemicState: epState,
			EpistemicFlags: flags,
			CreatedAt:      normalizeTimestamp(createdAt),
			Provenance: ProvenanceRef{
				Carrier:           "sqlite_table",
				SourceLocation:    "knowledge",
				PrimaryKey:        id,
				LegacyMissingProv: missingProv,
			},
			Fields: map[string]any{
				"content":               content,
				"provenance":            prov,
				"claim_id":              claimID,
				"status":                status,
				"supersedes_id":         supersedesID,
				"approved_by":           promo.approvedBy,
				"actor":                 promo.actor,
				"self_approval_demoted": selfApproved,
			},
		})
		if strings.TrimSpace(supersedesID) != "" {
			tk := RecordKey{Kind: "knowledge", RepoScope: repoScope, ID: strings.TrimSpace(supersedesID)}
			scene.Edges = append(scene.Edges, SceneEdge{
				EdgeID:          fmt.Sprintf("adv:knowledge_supersedes:%s:%s", id, tk.ID),
				FromCanonicalID: key.CanonicalID(),
				ToCanonicalID:   tk.CanonicalID(),
				FromKey:         key,
				ToKey:           tk,
				EdgeKind:        "supersedes_knowledge",
				Basis:           BasisInferredRef,
				Authority:       AuthorityAdvisoryKnowledge,
				Resolved:        true,
			})
		}
	}
	recordCollection(buildCollectionCoverage("knowledge", repoScope, total, returned, limit, offset))
}

func (a *AdapterV2) readActionWitnesses(
	ctx context.Context,
	db *sql.DB,
	repoScope string,
	limit, offset int,
	scene *Scene,
	addEntity func(SceneEntity),
	recordCollection func(CollectionCoverage),
) {
	var total int64
	_ = db.QueryRowContext(ctx, `
		SELECT COUNT(*) FROM request_dedupe
		WHERE request_id LIKE 'action_execution_witness:%'
		   OR request_id LIKE 'action_admission_decision:%'
		   OR request_id LIKE 'action_reconcile_receipt:%'
		   OR request_id LIKE 'request_dedupe:%'
		   OR request_id LIKE 'ack:%'
		   OR request_id LIKE 'dedupe:%'
	`).Scan(&total)
	if total == 0 {
		recordCollection(buildCollectionCoverage("request_dedupe", repoScope, 0, 0, limit, offset))
		return
	}
	rows, err := db.QueryContext(ctx, `
		SELECT COALESCE(request_id,''), COALESCE(status,''), COALESCE(result_envelope,'{}'), COALESCE(created_at,'')
		FROM request_dedupe
		WHERE request_id LIKE 'action_execution_witness:%'
		   OR request_id LIKE 'action_admission_decision:%'
		   OR request_id LIKE 'action_reconcile_receipt:%'
		   OR request_id LIKE 'request_dedupe:%'
		   OR request_id LIKE 'ack:%'
		   OR request_id LIKE 'dedupe:%'
		ORDER BY request_id ASC
		LIMIT ? OFFSET ?
	`, limit, offset)
	if err != nil {
		return
	}
	defer rows.Close()
	returned := 0
	for rows.Next() {
		var reqID, status, envRaw, createdAt string
		if rows.Scan(&reqID, &status, &envRaw, &createdAt) != nil {
			continue
		}
		returned++
		env := parseJSONObject(envRaw)
		if env == nil {
			env = map[string]any{}
		}
		isWitnessPrefix := strings.HasPrefix(reqID, "action_execution_witness:") ||
			strings.HasPrefix(reqID, "action_admission_decision:") ||
			strings.HasPrefix(reqID, "action_reconcile_receipt:")
		explicitAckOnly, _ := env["acknowledgement_only"].(bool)
		explicitDedupeFlag, _ := env["is_request_dedupe"].(bool)
		recKind := strings.ToLower(strings.TrimSpace(firstStr(env, "record_kind", "kind")))
		authTag := strings.ToLower(strings.TrimSpace(firstStr(env, "witness_authority")))
		isRequestDedupe := !isWitnessPrefix || explicitAckOnly || explicitDedupeFlag ||
			recKind == "request_dedupe" || recKind == "acknowledgement" ||
			authTag == "request_dedupe_acknowledgement"

		if isRequestDedupe {
			env["witness_authority"] = "request_dedupe_acknowledgement"
			env["is_request_dedupe"] = true
			env["acknowledgement_only"] = true
			key := RecordKey{Kind: "request_dedupe", RepoScope: repoScope, ID: reqID}
			addEntity(SceneEntity{
				Key:            key,
				Label:          reqID,
				Subtitle:       fmt.Sprintf("request_dedupe acknowledgement status=%s (not an action witness)", status),
				Stratum:        StratumGrowth,
				Authority:      AuthorityImmutableHistory,
				Coverage:       CoverageObserved,
				EpistemicState: strings.ToLower(strings.TrimSpace(status)),
				CreatedAt:      normalizeTimestamp(createdAt),
				Provenance: ProvenanceRef{
					Carrier:        "sqlite_table",
					SourceLocation: "request_dedupe",
					PrimaryKey:     reqID,
				},
				Fields: env,
			})
			continue
		}

		env["witness_authority"] = "authorized_action_witness"
		env["is_request_dedupe"] = false
		env["acknowledgement_only"] = false
		key := RecordKey{Kind: "action_witness", RepoScope: repoScope, ID: reqID}
		addEntity(SceneEntity{
			Key:            key,
			Label:          reqID,
			Subtitle:       fmt.Sprintf("witness status=%s", status),
			Stratum:        StratumGrowth,
			Authority:      AuthorityImmutableHistory,
			Coverage:       CoverageObserved,
			EpistemicState: strings.ToLower(strings.TrimSpace(status)),
			CreatedAt:      normalizeTimestamp(createdAt),
			Provenance: ProvenanceRef{
				Carrier:        "sqlite_table",
				SourceLocation: "request_dedupe",
				PrimaryKey:     reqID,
			},
			Fields: env,
		})
		if tid := firstStr(env, "task_id", "todo_id"); tid != "" {
			tk := RecordKey{Kind: "task", RepoScope: repoScope, ID: tid}
			scene.Edges = append(scene.Edges, SceneEdge{
				EdgeID:          fmt.Sprintf("witness:%s:task:%s", reqID, tid),
				FromCanonicalID: key.CanonicalID(),
				ToCanonicalID:   tk.CanonicalID(),
				FromKey:         key,
				ToKey:           tk,
				EdgeKind:        "witnessed_effect_on_task",
				Basis:           BasisWitnessedEffect,
				Authority:       AuthorityImmutableHistory,
				Resolved:        true,
			})
		}
	}
	recordCollection(buildCollectionCoverage("request_dedupe", repoScope, total, returned, limit, offset))
}

func (a *AdapterV2) annotateOrphanedEventSubjects(
	repoScope string,
	scene *Scene,
	entityIndex map[string]int,
	truncatedTable map[string]bool,
	addEntity func(SceneEntity),
) {
	subjectTableMap := map[string]struct {
		kind  string
		table string
	}{
		"task":              {kind: "task", table: "tasks"},
		"todo":              {kind: "task", table: "tasks"},
		"worktree":          {kind: "authoring_binding", table: "authoring_bindings"},
		"authoring_binding": {kind: "authoring_binding", table: "authoring_bindings"},
		"decision":          {kind: "decision", table: "decisions"},
		"approval":          {kind: "approval", table: "approvals"},
		"claim":             {kind: "claim", table: "claims"},
	}

	reportedOrphan := map[string]bool{}
	for i := range scene.Events {
		ev := &scene.Events[i]
		if ev.SubjectKind == "" || ev.SubjectID == "" {
			continue
		}
		mapped, ok := subjectTableMap[strings.ToLower(ev.SubjectKind)]
		if !ok || truncatedTable[mapped.table] {
			continue
		}
		targetKey := RecordKey{Kind: mapped.kind, RepoScope: repoScope, ID: ev.SubjectID}
		if _, exists := entityIndex[targetKey.CanonicalID()]; exists {
			continue
		}
		ev.OrphanedSubject = true
		if !reportedOrphan[targetKey.CanonicalID()] {
			reportedOrphan[targetKey.CanonicalID()] = true
			addEntity(SceneEntity{
				Key:            targetKey,
				Label:          fmt.Sprintf("[orphaned %s] %s", mapped.kind, ev.SubjectID),
				Subtitle:       fmt.Sprintf("Referenced historically by event %s (stream=%s seq=%d)", ev.EventID, ev.Stream, ev.Seq),
				Stratum:        StratumGrowth,
				Authority:      AuthorityImmutableHistory,
				Coverage:       CoverageMissing,
				EpistemicState: "orphaned",
				EpistemicFlags: []string{"orphaned"},
				Provenance: ProvenanceRef{
					Carrier:        "missing_target",
					SourceLocation: fmt.Sprintf("events[%s:%d]", ev.Stream, ev.Seq),
					PrimaryKey:     ev.SubjectID,
				},
			})
			scene.Findings = append(scene.Findings, SceneFinding{
				FindingID:        fmt.Sprintf("finding:%s:orphan_event_subj:%s:%s", repoScope, mapped.kind, ev.SubjectID),
				RepoScope:        repoScope,
				Kind:             "orphaned_reference",
				Severity:         "info",
				Authority:        AuthorityImmutableHistory,
				Title:            fmt.Sprintf("Historical event %s references retired/missing %s %s", ev.EventID, mapped.kind, ev.SubjectID),
				Detail:           "Orphaned historical reference preserved without fabricating active live state.",
				AffectedEntities: []string{targetKey.CanonicalID()},
				EvidenceRefs:     []string{ev.CanonicalID},
			})
		}
	}
}

func extractCandidateBindingFromArtifacts(rawJSON, headSHA, headTreeSHA string) (CandidateBinding, error) {
	b := CandidateBinding{
		ObservedHeadSHA: headSHA,
		ObservedTreeSHA: headTreeSHA,
		BindingSource:   "none",
	}
	trimmed := strings.TrimSpace(rawJSON)
	if trimmed == "" || trimmed == "[]" || trimmed == "{}" {
		return b, nil
	}
	var parsed any
	if err := json.Unmarshal([]byte(trimmed), &parsed); err != nil {
		return b, err
	}

	var objs []map[string]any
	switch v := parsed.(type) {
	case map[string]any:
		objs = append(objs, v)
	case []any:
		for _, item := range v {
			if m, ok := item.(map[string]any); ok {
				objs = append(objs, m)
			}
		}
	}

	for _, m := range objs {
		if v := firstStr(m, "candidate_sha", "commit_sha", "git_sha", "head_sha"); v != "" {
			b.CandidateSHA = v
			b.BindingSource = "task_verification.verification_artifacts"
		}
		if v := firstStr(m, "tree_sha"); v != "" {
			b.TreeSHA = v
		}
		if v := firstStr(m, "base_sha", "accepted_base_sha"); v != "" {
			b.BaseSHA = v
		}
		if v := firstStr(m, "policy_revision"); v != "" {
			b.PolicyRevision = v
		}
		if v := firstStr(m, "intent_revision"); v != "" {
			b.IntentRevision = v
		}
		if v := firstStr(m, "obligation_revision"); v != "" {
			b.ObligationRevision = v
		}
		if v := firstStr(m, "custody_grant_id", "grant_id"); v != "" {
			b.CustodyGrantID = v
		}
		if v := firstStr(m, "custody_state"); v != "" {
			b.CustodyState = strings.ToLower(strings.TrimSpace(v))
		}
		if v := firstStr(m, "repo_scope", "repository", "repo"); v != "" {
			b.RepoScope = v
		}
		if v := firstStr(m, "task_id", "todo_id"); v != "" {
			b.TaskID = v
		}
		if v := firstStr(m, "receipt_id", "validation_id", "attestation_id"); v != "" {
			b.ReceiptID = v
		}
		if rev, ok := firstInt64(m, "task_revision", "revision"); ok {
			r := rev
			b.TaskRevision = &r
		}
		if lg, ok := firstInt64(m, "lease_generation"); ok {
			l := lg
			b.LeaseGeneration = &l
		}
	}

	if b.CandidateSHA != "" && headSHA != "" {
		m := strings.EqualFold(b.CandidateSHA, headSHA)
		b.MatchesHeadSHA = &m
	}
	return b, nil
}

func buildCollectionCoverage(table, repoScope string, total int64, returned, limit, offset int) CollectionCoverage {
	trunc := int64(offset+returned) < total
	cov := CoverageObserved
	nextCursor := ""
	if trunc {
		cov = CoverageTruncated
		nextCursor = fmt.Sprintf("offset:%d", offset+returned)
	}
	return CollectionCoverage{
		Table:        table,
		RepoScope:    repoScope,
		Coverage:     cov,
		TotalRows:    total,
		ReturnedRows: returned,
		Limit:        limit,
		Offset:       offset,
		Truncated:    trunc,
		NextCursor:   nextCursor,
	}
}

func sortSceneDeterministically(scene *Scene) {
	sort.Slice(scene.Collections, func(i, j int) bool {
		if scene.Collections[i].RepoScope != scene.Collections[j].RepoScope {
			return scene.Collections[i].RepoScope < scene.Collections[j].RepoScope
		}
		return scene.Collections[i].Table < scene.Collections[j].Table
	})
	sort.Slice(scene.EventStreams, func(i, j int) bool {
		if scene.EventStreams[i].RepoScope != scene.EventStreams[j].RepoScope {
			return scene.EventStreams[i].RepoScope < scene.EventStreams[j].RepoScope
		}
		return scene.EventStreams[i].Stream < scene.EventStreams[j].Stream
	})
	sort.Slice(scene.Edges, func(i, j int) bool {
		return scene.Edges[i].EdgeID < scene.Edges[j].EdgeID
	})
	sort.Slice(scene.Findings, func(i, j int) bool {
		return scene.Findings[i].FindingID < scene.Findings[j].FindingID
	})
	sort.Slice(scene.Cycles, func(i, j int) bool {
		return scene.Cycles[i].CycleID < scene.Cycles[j].CycleID
	})
	sort.Slice(scene.NonDBArtifacts, func(i, j int) bool {
		if scene.NonDBArtifacts[i].RepoScope != scene.NonDBArtifacts[j].RepoScope {
			return scene.NonDBArtifacts[i].RepoScope < scene.NonDBArtifacts[j].RepoScope
		}
		return scene.NonDBArtifacts[i].ArtifactID < scene.NonDBArtifacts[j].ArtifactID
	})

	sort.Slice(scene.Events, func(i, j int) bool {
		if scene.Events[i].RepoScope != scene.Events[j].RepoScope {
			return scene.Events[i].RepoScope < scene.Events[j].RepoScope
		}
		if scene.Events[i].Stream != scene.Events[j].Stream {
			return scene.Events[i].Stream < scene.Events[j].Stream
		}
		if scene.Events[i].Seq != scene.Events[j].Seq {
			return scene.Events[i].Seq < scene.Events[j].Seq
		}
		return scene.Events[i].EventID < scene.Events[j].EventID
	})
}

func openReadOnlySQLite(dbPath string) (*sql.DB, error) {
	u := url.URL{Scheme: "file", Path: filepath.ToSlash(dbPath)}
	q := url.Values{}
	q.Set("mode", "ro")
	q.Add("_pragma", "query_only(1)")
	q.Add("_pragma", "busy_timeout(2000)")
	q.Add("_pragma", "temp_store(MEMORY)")
	q.Add("_pragma", "mmap_size(33554432)")
	u.RawQuery = q.Encode()
	db, err := sql.Open("sqlite", u.String())
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(1)
	db.SetMaxIdleConns(1)
	return db, nil
}

func listTables(ctx context.Context, db *sql.DB) (map[string]bool, error) {
	schema := sceneSchemaFromContext(ctx)
	if schema != nil {
		if cached := schema.getTables(); cached != nil {
			return cached, nil
		}
	}
	rows, err := db.QueryContext(ctx, `SELECT name FROM sqlite_master WHERE type='table'`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[string]bool{}
	for rows.Next() {
		var name string
		if err := rows.Scan(&name); err != nil {
			return nil, err
		}
		out[name] = true
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	if schema != nil {
		schema.setTables(out)
	}
	return out, nil
}

func tableColumns(ctx context.Context, db *sql.DB, table string) (map[string]bool, error) {
	schema := sceneSchemaFromContext(ctx)
	if schema != nil {
		if cached, ok := schema.getColumns(table); ok {
			return cached, nil
		}
	}
	rows, err := db.QueryContext(ctx, `PRAGMA table_info(`+table+`)`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	cols := map[string]bool{}
	for rows.Next() {
		var cid, notnull, pk int
		var name, ctype string
		var dflt sql.NullString
		if rows.Scan(&cid, &name, &ctype, &notnull, &dflt, &pk) == nil {
			cols[strings.ToLower(name)] = true
		}
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	if schema != nil {
		schema.setColumns(table, cols)
	}
	return cols, nil
}

func colOrDefault(cols map[string]bool, col, fallback string) string {
	if cols[strings.ToLower(col)] {
		return fmt.Sprintf("COALESCE(%s, %s)", col, fallback)
	}
	return fallback
}

func detectRepoName(repoRoot string) string {
	if strings.TrimSpace(repoRoot) == "" {
		return "local-repo"
	}
	base := filepath.Base(repoRoot)
	if base == "" || base == "." || base == string(filepath.Separator) {
		return "local-repo"
	}
	return base
}

func resolveObservedTargetBaseSHA(repoRoot, targetBase string) string {
	targetBase = strings.TrimSpace(targetBase)
	if strings.TrimSpace(repoRoot) == "" || targetBase == "" {
		return ""
	}
	if strings.HasPrefix(targetBase, "refs/") {
		return localgit.ReadRef(repoRoot, targetBase)
	}
	if strings.Contains(targetBase, "/") {
		if sha := localgit.ReadRef(repoRoot, "refs/remotes/"+targetBase); sha != "" {
			return sha
		}
		return localgit.ReadRef(repoRoot, "refs/heads/"+targetBase)
	}
	if sha := localgit.ReadRef(repoRoot, "refs/remotes/origin/"+targetBase); sha != "" {
		return sha
	}
	return localgit.ReadRef(repoRoot, "refs/heads/"+targetBase)
}

func readGitHeadReadOnly(repoRoot string) (string, string) {
	if strings.TrimSpace(repoRoot) == "" {
		return "", ""
	}
	gitDir := filepath.Join(repoRoot, ".git")
	if info, err := os.Stat(gitDir); err == nil && !info.IsDir() {
		if raw, err := os.ReadFile(gitDir); err == nil {
			line := strings.TrimSpace(string(raw))
			if strings.HasPrefix(line, "gitdir:") {
				target := strings.TrimSpace(strings.TrimPrefix(line, "gitdir:"))
				if !filepath.IsAbs(target) {
					target = filepath.Join(repoRoot, target)
				}
				gitDir = target
			}
		}
	}
	headBytes, err := os.ReadFile(filepath.Join(gitDir, "HEAD"))
	if err != nil {
		return "", ""
	}
	headStr := strings.TrimSpace(string(headBytes))
	if strings.HasPrefix(headStr, "ref:") {
		refPath := strings.TrimSpace(strings.TrimPrefix(headStr, "ref:"))
		branch := strings.TrimPrefix(refPath, "refs/heads/")
		if shaBytes, err := os.ReadFile(filepath.Join(gitDir, refPath)); err == nil {
			return branch, strings.TrimSpace(string(shaBytes))
		}
		return branch, ""
	}
	return "detached", headStr
}

func isASCIIDigits(s string) bool {
	if len(s) == 0 {
		return false
	}
	for i := 0; i < len(s); i++ {
		if s[i] < '0' || s[i] > '9' {
			return false
		}
	}
	return true
}

func isCanonicalRFC3339UTC(s string) bool {
	if len(s) != 20 || s[4] != '-' || s[7] != '-' || s[10] != 'T' || s[13] != ':' || s[16] != ':' || s[19] != 'Z' {
		return false
	}
	for _, idx := range [...]int{0, 1, 2, 3, 5, 6, 8, 9, 11, 12, 14, 15, 17, 18} {
		if s[idx] < '0' || s[idx] > '9' {
			return false
		}
	}
	month := (s[5]-'0')*10 + (s[6] - '0')
	day := (s[8]-'0')*10 + (s[9] - '0')
	hour := (s[11]-'0')*10 + (s[12] - '0')
	minute := (s[14]-'0')*10 + (s[15] - '0')
	sec := (s[17]-'0')*10 + (s[18] - '0')
	return month >= 1 && month <= 12 && day >= 1 && day <= 31 && hour <= 23 && minute <= 59 && sec <= 59
}

func normalizeTimestamp(raw string) string {
	s := strings.TrimSpace(raw)
	if s == "" {
		return ""
	}
	if isCanonicalRFC3339UTC(s) {
		return s
	}
	if strings.HasSuffix(s, "Z") {
		num := s[:len(s)-1]
		if isASCIIDigits(num) {
			if secs, err := strconv.ParseInt(num, 10, 64); err == nil && secs > 1_000_000_000 {
				return time.Unix(secs, 0).UTC().Format(time.RFC3339)
			}
		}
	} else if isASCIIDigits(s) {
		if secs, err := strconv.ParseInt(s, 10, 64); err == nil && secs > 1_000_000_000 {
			return time.Unix(secs, 0).UTC().Format(time.RFC3339)
		}
	}
	for _, layout := range [...]string{time.RFC3339Nano, time.RFC3339, "2006-01-02 15:04:05"} {
		if t, err := time.Parse(layout, s); err == nil {
			return t.UTC().Format(time.RFC3339)
		}
	}
	return s
}

func parseJSONObject(raw string) map[string]any {
	out := map[string]any{}
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" || trimmed == "{}" {
		return out
	}
	if err := json.Unmarshal([]byte(trimmed), &out); err != nil {
		return map[string]any{"raw": trimmed}
	}
	return out
}

const (
	maxInlineEventPayloadBytes   = 1024
	maxCompactEventScalarLen     = 160
	maxCompactEventSummaryFields = 14
)

var eventPayloadSummaryKeys = []string{
	"id",
	"task_id",
	"todo_id",
	"status",
	"verdict",
	"result",
	"candidate_sha",
	"commit_sha",
	"tree_sha",
	"base_sha",
	"receipt_id",
	"branch",
	"agent_id",
	"approval_id",
	"decision_id",
	"worktree_id",
	"kind",
	"scope",
	"summary",
	"title",
	"reason",
	"error",
	"code",
	"gate",
	"surface",
}

func compactEventPayload(payload map[string]any, rawLen int) map[string]any {
	if len(payload) == 0 || rawLen <= maxInlineEventPayloadBytes {
		return payload
	}
	compact := make(map[string]any, 16)
	added := 0
	putScalar := func(k string, v any) bool {
		if added >= maxCompactEventSummaryFields {
			return false
		}
		switch val := v.(type) {
		case string:
			s := strings.TrimSpace(val)
			if s == "" {
				return false
			}
			if len(s) > maxCompactEventScalarLen {
				s = s[:maxCompactEventScalarLen] + "..."
			}
			compact[k] = s
			added++
			return true
		case bool, float64, int, int64, uint64:
			compact[k] = val
			added++
			return true
		default:
			return false
		}
	}
	for _, k := range eventPayloadSummaryKeys {
		if v, ok := payload[k]; ok {
			putScalar(k, v)
		}
	}
	if added < maxCompactEventSummaryFields {
		keys := make([]string, 0, len(payload))
		for k := range payload {
			if _, exists := compact[k]; !exists {
				keys = append(keys, k)
			}
		}
		sort.Strings(keys)
		for _, k := range keys {
			if !putScalar(k, payload[k]) && added >= maxCompactEventSummaryFields {
				break
			}
		}
	}
	compact["_payload_truncated"] = true
	compact["_original_bytes"] = rawLen
	return compact
}

func firstStr(m map[string]any, keys ...string) string {
	for _, k := range keys {
		if v, ok := m[k]; ok {
			if s, ok := v.(string); ok && strings.TrimSpace(s) != "" {
				return strings.TrimSpace(s)
			}
		}
	}
	return ""
}

func deepFirstString(m map[string]any, keys ...string) string {
	if s := firstStr(m, keys...); s != "" {
		return s
	}
	for _, v := range m {
		if sub, ok := v.(map[string]any); ok {
			if s := firstStr(sub, keys...); s != "" {
				return s
			}
		}
	}
	return ""
}

func firstInt64(m map[string]any, keys ...string) (int64, bool) {
	for _, k := range keys {
		if v, ok := m[k]; ok {
			switch n := v.(type) {
			case float64:
				return int64(n), true
			case int64:
				return n, true
			case int:
				return int64(n), true
			case string:
				if parsed, err := strconv.ParseInt(strings.TrimSpace(n), 10, 64); err == nil {
					return parsed, true
				}
			}
		}
	}
	return 0, false
}

func splitCSV(csv string) []string {
	var out []string
	for _, p := range strings.Split(csv, ",") {
		t := strings.TrimSpace(p)
		if t != "" {
			out = append(out, t)
		}
	}
	return out
}

func fallbackStr(a, b string) string {
	if strings.TrimSpace(a) != "" {
		return strings.TrimSpace(a)
	}
	return strings.TrimSpace(b)
}

func shortSHA(sha string) string {
	s := strings.TrimSpace(sha)
	if len(s) > 8 {
		return s[:8]
	}
	return s
}

func isPassedToken(raw string) bool {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "pass", "passed", "verified", "ok", "healthy", "met":
		return true
	}
	return false
}

func isFailedToken(raw string) bool {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "fail", "failed", "error", "unhealthy", "rejected":
		return true
	}
	return false
}

func normalizeProofToken(raw string) string {
	if isPassedToken(raw) {
		return "verified"
	}
	if isFailedToken(raw) {
		return "failed"
	}
	s := strings.ToLower(strings.TrimSpace(raw))
	if s == "" {
		return "unknown"
	}
	return s
}

func (a *AdapterV2) reconcileLogicalTableInventory(
	ctx context.Context,
	db *sql.DB,
	presentTables map[string]bool,
	repoScope string,
	scene *Scene,
) {
	recorded := make(map[string]bool, len(scene.Collections))
	for _, c := range scene.Collections {
		recorded[c.Table] = true
	}

	for _, spec := range LogicalStorageTableInventory {
		if recorded[spec.Table] {
			continue
		}
		if spec.Mode == "excluded_sensitive" {
			scene.Collections = append(scene.Collections, CollectionCoverage{
				Table:     spec.Table,
				RepoScope: repoScope,
				Coverage:  CoverageExcluded,
				Notice:    spec.Description,
			})
			recorded[spec.Table] = true
			continue
		}
		if !presentTables[spec.Table] {
			scene.Collections = append(scene.Collections, CollectionCoverage{
				Table:     spec.Table,
				RepoScope: repoScope,
				Coverage:  CoverageMissing,
				Notice:    fmt.Sprintf("Logical contract table %q absent in observed SQLite schema (%s).", spec.Table, spec.Description),
			})
			recorded[spec.Table] = true
			continue
		}

		var total int64
		if err := db.QueryRowContext(ctx, `SELECT COUNT(*) FROM "`+spec.Table+`"`).Scan(&total); err != nil {
			scene.Collections = append(scene.Collections, CollectionCoverage{
				Table:     spec.Table,
				RepoScope: repoScope,
				Coverage:  CoveragePartial,
				Notice:    fmt.Sprintf("Unable to count %s: %v", spec.Table, err),
			})
		} else {
			scene.Collections = append(scene.Collections, CollectionCoverage{
				Table:        spec.Table,
				RepoScope:    repoScope,
				Coverage:     CoverageObserved,
				TotalRows:    total,
				ReturnedRows: 0,
				Notice:       fmt.Sprintf("Metadata-observed contract table (%s).", spec.Description),
			})
		}
		recorded[spec.Table] = true
	}
}

func ComputeSnapshotID(s Scene) string {
	h := sha256.New()
	_, _ = fmt.Fprintf(h, "repo=%s|head=%s|cov=%s|ent=%d|edg=%d|ev=%d\n",
		s.Source.RepoScope, s.Source.ObservedHeadSHA, s.Source.Coverage,
		len(s.Entities), len(s.Edges), len(s.Events))
	for _, st := range s.EventStreams {
		_, _ = fmt.Fprintf(h, "stream=%s:%d:%d:%d\n", st.Stream, st.MinSeq, st.MaxSeq, st.TotalEvents)
	}
	for _, e := range s.Entities {
		rev := int64(0)
		if e.Revision != nil {
			rev = *e.Revision
		}
		lg := int64(0)
		if e.LeaseGeneration != nil {
			lg = *e.LeaseGeneration
		}
		cand := ""
		if e.CandidateBinding != nil {
			cand = e.CandidateBinding.CandidateSHA
		}
		_, _ = fmt.Fprintf(h, "e=%s|%s|%s|%d|%d|%s|%s\n",
			e.CanonicalID, e.EpistemicState, e.Coverage, rev, lg, cand, strings.Join(e.EpistemicFlags, ","))
	}
	return "snap_" + hex.EncodeToString(h.Sum(nil))[:16]
}

func BuildSubjectRef(s Scene, canonicalID string) (SubjectRef, bool) {
	target := strings.TrimSpace(canonicalID)
	for _, e := range s.Entities {
		if e.CanonicalID == target {
			return subjectRefForEntity(s, e), true
		}
	}
	return SubjectRef{}, false
}

func subjectRefForEntity(s Scene, e SceneEntity) SubjectRef {
	rev := s.Source.ObservedHeadSHA
	if e.CandidateBinding != nil && strings.TrimSpace(e.CandidateBinding.CandidateSHA) != "" {
		rev = e.CandidateBinding.CandidateSHA
	} else if e.Revision != nil {
		if rev != "" {
			rev = fmt.Sprintf("%s@rev:%d", shortSHA(rev), *e.Revision)
		} else {
			rev = fmt.Sprintf("rev:%d", *e.Revision)
		}
	}
	if rev == "" {
		rev = s.Source.SnapshotID
	}
	freshness := e.Coverage
	if s.Source.Coverage == CoverageTruncated || s.Source.Coverage == CoveragePartial || s.Source.Coverage == CoverageStale {
		if freshness == CoverageObserved {
			freshness = s.Source.Coverage
		}
	}
	return SubjectRef{
		RepoScope:     e.Key.RepoScope,
		TenantScope:   s.Source.TenantScope,
		EntityKind:    e.Key.Kind,
		EntityID:      e.Key.ID,
		CanonicalID:   e.CanonicalID,
		Revision:      rev,
		Provenance:    e.Provenance,
		Freshness:     freshness,
		ObservedAt:    s.ObservedAt,
		Authority:     e.Authority,
		SelectionOnly: true,
	}
}

func FixtureScene() Scene {
	obsAt := "2026-12-09T00:00:00Z"
	repo := "DecapodLabs/darkmatter-fixture"
	headSHA := "9999aaaa00001111"
	rev3 := int64(3)
	rev5 := int64(5)
	lg1 := int64(1)
	lg3 := int64(3)
	matchTrue := true
	matchFalse := false

	entities := []SceneEntity{
		{
			Key:            RecordKey{Kind: "living_spec", RepoScope: repo, ID: "INTENT.md"},
			Label:          "INTENT.md",
			Subtitle:       ".decapod/managed/specs/INTENT.md",
			Stratum:        StratumSeed,
			Authority:      AuthorityAuthoredInput,
			Coverage:       CoverageObserved,
			EpistemicState: "active",
			Provenance:     ProvenanceRef{Carrier: "git_tracked_markdown", SourceLocation: ".decapod/managed/specs/INTENT.md", PrimaryKey: "INTENT.md"},
		},
		{
			Key:            RecordKey{Kind: "claim", RepoScope: repo, ID: "C-auth-boundary"},
			Label:          "Loopback and token boundary enforced",
			Subtitle:       "claim kind=security",
			Stratum:        StratumSeed,
			Authority:      AuthorityAssertion,
			Coverage:       CoverageObserved,
			EpistemicState: "contradictory",
			EpistemicFlags: []string{"contradictory"},
			Provenance:     ProvenanceRef{Carrier: "sqlite_table", SourceLocation: "claims", PrimaryKey: "C-auth-boundary"},
		},
		{
			Key:            RecordKey{Kind: "risk_zone", RepoScope: repo, ID: "RZ-release"},
			Label:          "Release & Signing Surface",
			Subtitle:       "trust=high approval=true",
			Stratum:        StratumSeed,
			Authority:      AuthorityAuthoritativeOperational,
			Coverage:       CoverageObserved,
			EpistemicState: "enforced",
			Provenance:     ProvenanceRef{Carrier: "sqlite_table", SourceLocation: "risk_zones", PrimaryKey: "RZ-release"},
		},
		{
			Key:              RecordKey{Kind: "obligation", RepoScope: repo, ID: "OB-58"},
			Label:            "[high] Schema-native scene projection",
			Subtitle:         "status=open commit=9999aaaa",
			Stratum:          StratumRoot,
			Authority:        AuthorityAuthoritativeOperational,
			Coverage:         CoverageObserved,
			EpistemicState:   "open",
			CandidateBinding: &CandidateBinding{CandidateSHA: headSHA, BindingSource: "obligation.state_commit_root", MatchesHeadSHA: &matchTrue},
			Provenance:       ProvenanceRef{Carrier: "sqlite_table", SourceLocation: "obligations", PrimaryKey: "OB-58"},
		},
		{
			Key:            RecordKey{Kind: "decision_session", RepoScope: repo, ID: "S-arch-1"},
			Label:          "Morphogenesis Architecture Review",
			Subtitle:       "decision_session tree=arch-v4 actor=human-lead",
			Stratum:        StratumRoot,
			Authority:      AuthorityImmutableHistory,
			Coverage:       CoverageObserved,
			EpistemicState: "active",
			Provenance:     ProvenanceRef{Carrier: "sqlite_table", SourceLocation: "sessions", PrimaryKey: "S-arch-1"},
			Fields:         map[string]any{"is_workspace": false},
		},
		{
			Key:            RecordKey{Kind: "decision", RepoScope: repo, ID: "DEC-zero-cdn"},
			Label:          "Zero-CDN browser bundle policy",
			Subtitle:       "chosen=Zero-CDN actor=human-lead",
			Stratum:        StratumRoot,
			Authority:      AuthorityImmutableHistory,
			Coverage:       CoverageObserved,
			EpistemicState: "recorded",
			Provenance:     ProvenanceRef{Carrier: "sqlite_table", SourceLocation: "decisions", PrimaryKey: "DEC-zero-cdn"},
			Fields:         map[string]any{"rationale": "Local-first deterministic specimens must run offline with strict CSP."},
		},
		{
			Key:             RecordKey{Kind: "task", RepoScope: repo, ID: "T-scene"},
			Label:           "Implement darkmatter.scene.v1 engine",
			Subtitle:        "status=in_progress rev=5 lease_gen=3",
			Stratum:         StratumGrowth,
			Authority:       AuthorityAuthoritativeOperational,
			Coverage:        CoverageObserved,
			EpistemicState:  "in_progress",
			Revision:        &rev5,
			LeaseGeneration: &lg3,
			TaskCustody: &TaskCustodyDetails{
				PrimaryCustody:       "agent-morphogenesis",
				AuthoredOwner:        "core-team",
				ResolvedDependencies: []string{"T-reentry"},
			},
			Provenance: ProvenanceRef{Carrier: "sqlite_table", SourceLocation: "tasks", PrimaryKey: "T-scene"},
		},
		{
			Key:             RecordKey{Kind: "task", RepoScope: repo, ID: "T-reentry"},
			Label:           "Build supervisory re-entry diff",
			Subtitle:        "status=in_progress rev=3 lease_gen=1",
			Stratum:         StratumGrowth,
			Authority:       AuthorityAuthoritativeOperational,
			Coverage:        CoverageObserved,
			EpistemicState:  "in_progress",
			Revision:        &rev3,
			LeaseGeneration: &lg1,
			TaskCustody: &TaskCustodyDetails{
				PrimaryCustody:       "agent-reentry",
				ResolvedDependencies: []string{"T-scene"},
			},
			Provenance: ProvenanceRef{Carrier: "sqlite_table", SourceLocation: "tasks", PrimaryKey: "T-reentry"},
		},
		{
			Key:              RecordKey{Kind: "authoring_binding", RepoScope: repo, ID: "WT-stale-1"},
			Label:            "agent/morphogenesis/stale-lease",
			Subtitle:         "worktree=WT-stale-1 agent=agent-morphogenesis lease_gen=1",
			Stratum:          StratumGrowth,
			Authority:        AuthorityAuthoritativeOperational,
			Coverage:         CoverageObserved,
			EpistemicState:   "mismatched_fence",
			EpistemicFlags:   []string{"mismatched_fence", "lease_fence_mismatch"},
			LeaseGeneration:  &lg1,
			CandidateBinding: &CandidateBinding{LeaseGeneration: &lg1, BindingSource: "authoring_bindings", LeaseMismatch: true},
			Provenance:       ProvenanceRef{Carrier: "sqlite_table", SourceLocation: "authoring_bindings", PrimaryKey: "WT-stale-1"},
		},
		{
			Key:            RecordKey{Kind: "task_verification", RepoScope: repo, ID: "T-scene"},
			Label:          "verify:T-scene (stale)",
			Subtitle:       "Candidate bound to prior SHA 11112222",
			Stratum:        StratumLivingObject,
			Authority:      AuthorityArtifactRef,
			Coverage:       CoverageObserved,
			EpistemicState: "stale",
			EpistemicFlags: []string{"candidate_sha_mismatch"},
			CandidateBinding: &CandidateBinding{
				CandidateSHA:   "1111222233334444",
				BindingSource:  "task_verification.verification_artifacts",
				MatchesHeadSHA: &matchFalse,
			},
			Provenance: ProvenanceRef{Carrier: "sqlite_table", SourceLocation: "task_verification", PrimaryKey: "T-scene"},
		},
		{
			Key:            RecordKey{Kind: "health_cache", RepoScope: repo, ID: "C-auth-boundary"},
			Label:          "health_cache[C-auth-boundary]: healthy",
			Subtitle:       "Stale derived cache contradicting latest proof_event",
			Stratum:        StratumLivingObject,
			Authority:      AuthorityDerivedCache,
			Coverage:       CoverageStale,
			EpistemicState: "stale",
			EpistemicFlags: []string{"derived_non_authoritative", "stale_cache", "contradictory"},
			Provenance:     ProvenanceRef{Carrier: "sqlite_table", SourceLocation: "health_cache", PrimaryKey: "C-auth-boundary"},
		},
	}

	for i := range entities {
		entities[i].CanonicalID = entities[i].Key.CanonicalID()
	}

	kTaskA := RecordKey{Kind: "task", RepoScope: repo, ID: "T-scene"}
	kTaskB := RecordKey{Kind: "task", RepoScope: repo, ID: "T-reentry"}
	kWT := RecordKey{Kind: "authoring_binding", RepoScope: repo, ID: "WT-stale-1"}
	kVer := RecordKey{Kind: "task_verification", RepoScope: repo, ID: "T-scene"}
	kDec := RecordKey{Kind: "decision", RepoScope: repo, ID: "DEC-zero-cdn"}
	kSess := RecordKey{Kind: "decision_session", RepoScope: repo, ID: "S-arch-1"}

	edges := []SceneEdge{
		{
			EdgeID: "fk:task_dep:fixture-1", FromCanonicalID: kTaskA.CanonicalID(), ToCanonicalID: kTaskB.CanonicalID(),
			FromKey: kTaskA, ToKey: kTaskB, EdgeKind: "depends_on_resolved", Basis: BasisExplicitFK, Authority: AuthorityAuthoritativeOperational, Resolved: true,
		},
		{
			EdgeID: "fk:task_dep:fixture-2", FromCanonicalID: kTaskB.CanonicalID(), ToCanonicalID: kTaskA.CanonicalID(),
			FromKey: kTaskB, ToKey: kTaskA, EdgeKind: "depends_on_resolved", Basis: BasisExplicitFK, Authority: AuthorityAuthoritativeOperational, Resolved: true,
		},
		{
			EdgeID: "valref:binding_task:WT-stale-1:T-scene", FromCanonicalID: kWT.CanonicalID(), ToCanonicalID: kTaskA.CanonicalID(),
			FromKey: kWT, ToKey: kTaskA, EdgeKind: "binds_task_custody", Basis: BasisValidatedRef, Authority: AuthorityAuthoritativeOperational, Resolved: true,
			EpistemicFlags: []string{"mismatched_fence", "lease_fence_mismatch"},
		},
		{
			EdgeID: "fk:task_verification:T-scene", FromCanonicalID: kVer.CanonicalID(), ToCanonicalID: kTaskA.CanonicalID(),
			FromKey: kVer, ToKey: kTaskA, EdgeKind: "verifies_task", Basis: BasisExplicitFK, Authority: AuthorityArtifactRef, Resolved: true,
			EpistemicFlags: []string{"candidate_sha_mismatch"},
		},
		{
			EdgeID: "fk:decision_session:DEC-zero-cdn:S-arch-1", FromCanonicalID: kDec.CanonicalID(), ToCanonicalID: kSess.CanonicalID(),
			FromKey: kDec, ToKey: kSess, EdgeKind: "belongs_to_decision_session", Basis: BasisExplicitFK, Authority: AuthorityImmutableHistory, Resolved: true,
		},
	}

	events := []EventRecord{
		{
			Key: RecordKey{Kind: "event", RepoScope: repo, ID: "ev-todo-1"}, CanonicalID: repo + "::event::ev-todo-1",
			RepoScope: repo, Stream: "todo", Seq: 1, EventID: "ev-todo-1", TS: "2026-12-08T10:00:00Z",
			SubjectKind: "task", SubjectID: "T-scene", EventType: "task.created", Actor: "agent-morphogenesis", Authority: AuthorityImmutableHistory,
		},
		{
			Key: RecordKey{Kind: "event", RepoScope: repo, ID: "ev-todo-2"}, CanonicalID: repo + "::event::ev-todo-2",
			RepoScope: repo, Stream: "todo", Seq: 2, EventID: "ev-todo-2", TS: "2026-12-08T09:55:00Z",
			SubjectKind: "task", SubjectID: "T-scene", EventType: "task.claimed", Actor: "agent-morphogenesis", Authority: AuthorityImmutableHistory, ClockSkewWarning: true,
		},
		{
			Key: RecordKey{Kind: "event", RepoScope: repo, ID: "ev-ver-1"}, CanonicalID: repo + "::event::ev-ver-1",
			RepoScope: repo, Stream: "verification", Seq: 1, EventID: "ev-ver-1", TS: "2026-12-08T11:00:00Z",
			SubjectKind: "task", SubjectID: "T-scene", EventType: "verify.recorded", Actor: "ci-runner", Authority: AuthorityImmutableHistory,
		},
	}

	s := Scene{
		SchemaVersion: SceneSchemaVersion,
		GeneratedAt:   obsAt,
		ObservedAt:    obsAt,
		LogicalContract: LogicalContractRef{
			Release:         LogicalContractRelease,
			ABIVersion:      LogicalContractABI,
			InventoryDigest: LogicalContractDigest,
			TableCount:      len(LogicalStorageTableInventory),
		},
		CoordinatePolicy: CoordinatePolicy{
			LayoutVersion:               LayoutVersion,
			CrossStreamSeqComparable:    false,
			CrossRepoAutoLinkForbidden:  true,
			CrossNamespaceLinkForbidden: true,
			WallClockAuthoritative:      false,
			NewGraphDBIntroduced:        false,
		},
		Source: ObservationSource{
			Mode:            "fixture",
			RepoScope:       repo,
			RepositoryName:  "darkmatter-fixture",
			Branch:          "main",
			ObservedHeadSHA: headSHA,
			ReadOnly:        true,
			Coverage:        CoverageObserved,
			Notice:          "FIXTURE: built-in deterministic darkmatter.scene.v1 demonstration specimen.",
		},
		Collections: []CollectionCoverage{
			{Table: "tasks", RepoScope: repo, Coverage: CoverageObserved, TotalRows: 2, ReturnedRows: 2, Limit: DefaultCollectionLimit},
			{Table: "events", RepoScope: repo, Coverage: CoverageObserved, TotalRows: 3, ReturnedRows: 3, Limit: DefaultEventLimit},
		},
		EventStreams: []EventStreamMeta{
			{RepoScope: repo, Stream: "todo", MinSeq: 1, MaxSeq: 2, TotalEvents: 2, ReturnedEvents: 2, Coverage: CoverageObserved, OutOfOrderClocks: true},
			{RepoScope: repo, Stream: "verification", MinSeq: 1, MaxSeq: 1, TotalEvents: 1, ReturnedEvents: 1, Coverage: CoverageObserved},
		},
		Entities: entities,
		Edges:    edges,
		Events:   events,
		Cycles:   []GraphCycle{},
		Findings: []SceneFinding{
			{
				FindingID: "finding:fixture:candidate_mismatch", RepoScope: repo, Kind: "candidate_sha_mismatch",
				Severity: "critical", Authority: AuthorityArtifactRef,
				Title:            "Task verification T-scene bound to stale candidate 11112222 != HEAD 9999aaaa",
				Detail:           "Fixture demonstration of candidate-bound proof applicability.",
				AffectedEntities: []string{kVer.CanonicalID(), kTaskA.CanonicalID()},
			},
			{
				FindingID: "finding:fixture:lease_mismatch", RepoScope: repo, Kind: "lease_fence_mismatch",
				Severity: "critical", Authority: AuthorityAuthoritativeOperational,
				Title:            "Authoring binding WT-stale-1 lease_generation=1 != task T-scene lease_generation=3",
				Detail:           "Fixture demonstration of stale lease fence detection.",
				AffectedEntities: []string{kWT.CanonicalID(), kTaskA.CanonicalID()},
			},
		},
		NonDBArtifacts: []NonDBArtifact{
			{ArtifactID: "spec:INTENT.md", RepoScope: repo, Path: ".decapod/managed/specs/INTENT.md", Carrier: "git_tracked_markdown", Authority: AuthorityAuthoredInput, Coverage: CoverageObserved, Summary: "Living specification fixture"},
		},
		DerivedAggregates: []DerivedAggregate{},
	}

	DetectAndAnnotateCycles(&s)
	AssignDeterministicLayout(&s)
	ComputeDerivedAggregates(&s)
	sortSceneDeterministically(&s)
	s.Source.SnapshotID = ComputeSnapshotID(s)
	fixTime, _ := time.Parse(time.RFC3339, obsAt)
	vc := BuildValidationConstellation(s, fixTime)
	s.ValidationConstellation = &vc
	BuildSceneCapsuleCaptions(&s)
	s.IntentCoverage = BuildSceneIntentCoverage(s)
	AttachEvolutionCapsules(&s)
	ov := BuildCockpitOverview(s)
	s.CockpitOverview = &ov
	s.EvolutionMap = BuildEvolutionMap(&s)
	return s
}

func parseConfigProofCommands(raw string) []map[string]any {
	var out []map[string]any
	var cur map[string]any
	inProofCmd := false
	flush := func() {
		if cur != nil && strField(cur, "name") != "" {
			out = append(out, cur)
		}
		cur = nil
	}
	for _, line := range strings.Split(raw, "\n") {
		trimmed := strings.TrimSpace(line)
		if trimmed == "" || strings.HasPrefix(trimmed, "#") {
			continue
		}
		if strings.HasPrefix(trimmed, "[") {
			flush()
			inProofCmd = trimmed == "[[proof.commands]]"
			if inProofCmd {
				cur = map[string]any{"required": true}
			}
			continue
		}
		if !inProofCmd || cur == nil {
			continue
		}
		k, v, ok := strings.Cut(trimmed, "=")
		if !ok {
			continue
		}
		key := strings.TrimSpace(k)
		val := strings.TrimSpace(v)
		switch key {
		case "name", "command", "description":
			cur[key] = strings.Trim(val, `"'`)
		case "required":
			cur[key] = strings.EqualFold(val, "true")
		}
	}
	flush()
	return out
}

func parseConfigProofContract(raw string) map[string]any {
	section := ""
	requiredProfile := ""
	reviewedDigest := ""
	sourceCoverageCount := 0
	for _, line := range strings.Split(raw, "\n") {
		trimmed := strings.TrimSpace(line)
		if trimmed == "" || strings.HasPrefix(trimmed, "#") {
			continue
		}
		if strings.HasPrefix(trimmed, "[") {
			section = trimmed
			if section == "[[proof.repository_contract.source_coverage]]" {
				sourceCoverageCount++
			}
			continue
		}
		k, v, ok := strings.Cut(trimmed, "=")
		if !ok {
			continue
		}
		key := strings.TrimSpace(k)
		val := strings.Trim(strings.TrimSpace(v), `"'`)
		switch {
		case section == "[proof.required_profile]" && key == "id":
			requiredProfile = val
		case section == "[proof.repository_contract]" && key == "reviewed_commands_digest":
			reviewedDigest = val
		}
	}
	if requiredProfile == "" && reviewedDigest == "" && sourceCoverageCount == 0 {
		return nil
	}
	return map[string]any{
		"required_profile_id":      requiredProfile,
		"reviewed_commands_digest": reviewedDigest,
		"source_coverage_count":    sourceCoverageCount,
	}
}

func extractGovernanceJournalSummary(doc map[string]any) (plan map[string]any, claims []map[string]any, trajectory map[string]any) {
	if doc == nil {
		return nil, nil, nil
	}
	toStringList := func(v any, maxItems int) []string {
		arr, ok := v.([]any)
		if !ok || len(arr) == 0 {
			return nil
		}
		out := make([]string, 0, min(len(arr), maxItems))
		for _, item := range arr {
			if s, ok := item.(string); ok {
				if clean := strings.TrimSpace(s); clean != "" {
					out = append(out, clean)
					if len(out) >= maxItems {
						break
					}
				}
			}
		}
		return out
	}

	if sections, ok := doc["sections"].(map[string]any); ok {
		if p, ok := sections["plan"].(map[string]any); ok {
			plan = map[string]any{
				"title":           firstStr(p, "title"),
				"state":           firstStr(p, "state"),
				"intent":          firstStr(p, "intent"),
				"todo_ids":        toStringList(p["todo_ids"], 16),
				"proof_hooks":     toStringList(p["proof_hooks"], 16),
				"unknowns":        toStringList(p["unknowns"], 16),
				"contradictions":  toStringList(p["unresolved_contradictions"], 16),
				"human_questions": toStringList(p["human_questions"], 16),
				"updated_at":      firstStr(p, "updated_at"),
			}
		}
		if t, ok := sections["trajectory"].(map[string]any); ok {
			checks := []map[string]any{}
			if rawChecks, ok := t["checks"].([]any); ok {
				for _, item := range rawChecks {
					if m, ok := item.(map[string]any); ok {
						checks = append(checks, map[string]any{
							"name":   firstStr(m, "name", "check"),
							"status": firstStr(m, "status", "result"),
						})
					} else if s, ok := item.(string); ok && strings.TrimSpace(s) != "" {
						checks = append(checks, map[string]any{"name": strings.TrimSpace(s), "status": "recorded"})
					}
					if len(checks) >= 24 {
						break
					}
				}
			}
			loops := []map[string]any{}
			if rawLoops, ok := t["loops"].([]any); ok {
				for _, item := range rawLoops {
					if m, ok := item.(map[string]any); ok {
						loops = append(loops, map[string]any{
							"loop_id":   firstStr(m, "loop_id", "id"),
							"loop_type": firstStr(m, "loop_type", "type"),
							"attempt":   m["attempt"],
							"status":    firstStr(m, "status", "grader_result"),
						})
					}
					if len(loops) >= 16 {
						break
					}
				}
			}
			trajectory = map[string]any{
				"run_id":                 firstStr(t, "run_id"),
				"task_id":                firstStr(t, "task_id"),
				"original_intent":        firstStr(t, "original_intent"),
				"derived_intent":         firstStr(t, "derived_intent"),
				"proof_status":           firstStr(t, "proof_status"),
				"current_phase":          firstStr(t, "current_phase"),
				"inspected_files":        toStringList(t["inspected_files"], 48),
				"modified_files":         toStringList(t["modified_files"], 48),
				"checks":                 checks,
				"loops":                  loops,
				"unresolved_assumptions": toStringList(t["unresolved_assumptions"], 16),
				"shortcut_risk_signals":  toStringList(t["shortcut_risk_signals"], 16),
			}
		}
		if arts, ok := sections["artifacts"].(map[string]any); ok {
			if rawClaims, ok := arts["claims"].([]any); ok {
				for _, item := range rawClaims {
					m, ok := item.(map[string]any)
					if !ok {
						continue
					}
					claims = append(claims, map[string]any{
						"id":         firstStr(m, "id", "claim_id"),
						"statement":  firstStr(m, "statement", "claim"),
						"falsifier":  firstStr(m, "falsifier"),
						"status":     firstStr(m, "status"),
						"proof_refs": toStringList(m["proof_refs"], 8),
						"source":     "governance.artifacts",
					})
					if len(claims) >= 64 {
						break
					}
				}
			}
		}
	}
	if base, ok := doc["baseline"].(map[string]any); ok && len(claims) < 64 {
		if unres, ok := base["unresolved"].(map[string]any); ok {
			keys := make([]string, 0, len(unres))
			for k := range unres {
				if strings.HasPrefix(k, "claim:") {
					keys = append(keys, k)
				}
			}
			sort.Strings(keys)
			for _, k := range keys {
				if len(claims) >= 64 {
					break
				}
				if m, ok := unres[k].(map[string]any); ok {
					claims = append(claims, map[string]any{
						"id":         k,
						"statement":  firstStr(m, "statement", "claim"),
						"falsifier":  firstStr(m, "falsifier"),
						"status":     firstStr(m, "status"),
						"proof_refs": toStringList(m["proof_refs"], 8),
						"source":     "governance.baseline_unresolved",
					})
				}
			}
		}
	}
	return plan, claims, trajectory
}
