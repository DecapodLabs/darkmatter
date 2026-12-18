package sqliteadapter

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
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
	defaultMaxEvents     = 200
	defaultMaxNodes      = 120
	defaultMaxTasks      = 500
	defaultMaxWorkspaces = 150
	defaultMaxAgents     = 150
	maxEventPayloadBytes = 32 * 1024
	staleThreshold       = 15 * time.Minute
	idleThreshold        = 5 * time.Minute
)

type Reader struct {
	RepoRoot string
	DBPath   string
	scoped   bool
}

func New(repoRoot string) *Reader {
	absRoot, err := filepath.Abs(expandHome(repoRoot))
	if err != nil {
		absRoot = repoRoot
	}
	return &Reader{
		RepoRoot: absRoot,
		DBPath:   filepath.Join(absRoot, ".decapod", "data", "decapod.db"),
		scoped:   true,
	}
}

func NewWithDBPath(repoRoot, dbPath string) *Reader {
	return &Reader{
		RepoRoot: repoRoot,
		DBPath:   dbPath,
	}
}

func (r *Reader) observationStorePath() (string, error) {
	if !r.scoped {
		return r.DBPath, nil
	}
	root, err := filepath.EvalSymlinks(r.RepoRoot)
	if err != nil {
		return "", err
	}
	path, err := filepath.EvalSymlinks(r.DBPath)
	if err != nil {
		return "", err
	}
	relative, err := filepath.Rel(root, path)
	if err != nil || !filepath.IsLocal(relative) {
		return "", errors.New("local SQLite store is outside the selected checkout")
	}
	for _, suffix := range []string{"-wal", "-shm", "-journal"} {
		info, err := os.Lstat(path + suffix)
		switch {
		case os.IsNotExist(err):
		case err != nil:
			return "", err
		case !info.Mode().IsRegular():
			return "", errors.New("local SQLite sidecar is not a regular file")
		}
	}
	return path, nil
}

func (r *Reader) Watermark(ctx context.Context) string {
	path, err := r.observationStorePath()
	if err != nil {
		return "disconnected"
	}
	info, err := os.Stat(path)
	if err != nil || !info.Mode().IsRegular() {
		return "disconnected"
	}
	walMtime := int64(0)
	walSize := int64(0)
	if wi, err := os.Stat(path + "-wal"); err == nil {
		walMtime = wi.ModTime().UnixNano()
		walSize = wi.Size()
	}
	storage := fmt.Sprintf("db:%d:%d:wal:%d:%d", info.ModTime().UnixNano(), info.Size(), walMtime, walSize)
	if _, head := localgit.ReadHead(r.RepoRoot); head != "" {
		return storage + ":head:" + head
	}
	return storage
}

func (r *Reader) localSourceState() (snapshot.LocalSourceState, string, os.FileInfo, error) {
	dir, err := os.Stat(r.RepoRoot)
	if os.IsNotExist(err) {
		return snapshot.LocalSourceMissing, "", nil, nil
	}
	if err != nil {
		return snapshot.LocalSourceInaccessible, "", nil, err
	}
	if !dir.IsDir() {
		return snapshot.LocalSourceNotDirectory, "", nil, nil
	}

	path, err := r.observationStorePath()
	if err == nil {
		var db os.FileInfo
		db, err = os.Stat(path)
		if err == nil {
			if db.Mode().IsRegular() {
				return snapshot.LocalSourceReady, path, db, nil
			}
			return snapshot.LocalSourceStoreUnreadable, "", nil, nil
		}
	}
	if !os.IsNotExist(err) {
		return snapshot.LocalSourceStoreUnreadable, "", nil, err
	}

	if _, err := os.Stat(filepath.Join(r.RepoRoot, ".decapod", "config.toml")); err == nil {
		return snapshot.LocalSourceConfigured, "", nil, nil
	} else if !os.IsNotExist(err) {
		return snapshot.LocalSourceInaccessible, "", nil, err
	}
	if _, err := os.Stat(filepath.Join(r.RepoRoot, ".git")); os.IsNotExist(err) {
		return snapshot.LocalSourceNotGit, "", nil, nil
	} else if err != nil {
		return snapshot.LocalSourceInaccessible, "", nil, err
	}
	return snapshot.LocalSourceWithoutStore, "", nil, nil
}

func HasExistingIntentStore(ctx context.Context, repoRoot string) bool {
	reader := New(repoRoot)
	state, path, _, err := reader.localSourceState()
	if err != nil || state != snapshot.LocalSourceReady {
		return false
	}
	db, err := openReadOnlySQLite(path)
	if err != nil {
		return false
	}
	defer db.Close()
	tables, err := listObservationTables(ctx, db)
	return err == nil && tables["tasks"]
}

func (r *Reader) ReadSnapshot(ctx context.Context) (snapshot.Snapshot, error) {
	branch, headCommit := localgit.ReadHead(r.RepoRoot)
	return r.readWithCheckoutAnchor(ctx, branch, headCommit)
}

func (r *Reader) readWithCheckoutAnchor(ctx context.Context, branch, headCommit string) (snapshot.Snapshot, error) {
	checkoutID := canonicalCheckoutID(r.RepoRoot)
	repoName := detectRepoName(r.RepoRoot)
	headSHA := headCommit[:min(len(headCommit), 12)]
	disconnected := func(state snapshot.LocalSourceState, notice string) snapshot.Snapshot {
		snap := snapshot.DisconnectedSnapshot(repoName, notice)
		snap.Source.LocalState = state
		snap.Source.CheckoutID = checkoutID
		snap.Source.Branch = branch
		snap.Source.HeadSHA = headSHA
		snap.Source.HeadCommit = headCommit
		return snap
	}

	state, path, file, err := r.localSourceState()
	if state != snapshot.LocalSourceReady {
		notices := map[snapshot.LocalSourceState]string{
			snapshot.LocalSourceMissing:         "The selected repository directory is missing.",
			snapshot.LocalSourceNotDirectory:    "Select a repository directory.",
			snapshot.LocalSourceInaccessible:    "The selected directory or its local configuration is inaccessible.",
			snapshot.LocalSourceNotGit:          "No Git checkout or local Decapod store was found in the selected directory.",
			snapshot.LocalSourceWithoutStore:    "This checkout has no local Decapod store.",
			snapshot.LocalSourceConfigured:      "Decapod configuration is present. This cockpit found no local store for it.",
			snapshot.LocalSourceStoreUnreadable: "The local Decapod store cannot be read.",
		}
		return disconnected(state, notices[state]), err
	}

	db, err := openReadOnlySQLite(path)
	if err != nil {
		return disconnected(snapshot.LocalSourceStoreUnreadable, "Failed to open the local Decapod store in read-only mode."), err
	}
	defer db.Close()

	read, err := beginSQLiteObservation(ctx, db)
	if err != nil {
		return disconnected(snapshot.LocalSourceStoreUnreadable, "Unable to start a read-only SQLite snapshot."), err
	}
	defer read.close()
	tx := read.tx
	ctx = withSQLiteSchema(ctx, path, file, tx)

	tables, err := listObservationTables(ctx, tx)
	if err != nil {
		return disconnected(snapshot.LocalSourceStoreUnreadable, "Unable to read the local Decapod store's schema."), err
	}
	if len(tables) == 0 {
		return disconnected(snapshot.LocalSourceStoreUnsupported, "The local SQLite store contains no supported observation tables."), nil
	}

	now := time.Now().UTC()
	headTreeSHA := localgit.ReadCommitTree(r.RepoRoot, headCommit)
	snap := snapshot.Snapshot{
		SchemaVersion: snapshot.SchemaVersion,
		GeneratedAt:   now.Format(time.RFC3339),
		Source: snapshot.Source{
			Mode:        "local_sqlite",
			Repository:  repoName,
			CheckoutID:  checkoutID,
			Branch:      branch,
			HeadSHA:     headSHA,
			HeadCommit:  headCommit,
			HeadTreeSHA: headTreeSHA,
			Freshness:   "live",
			ReadOnly:    true,
			LocalState:  snapshot.LocalSourceReady,
		},
	}

	var degraded []string

	govInfo, govErr := readLocalGovernanceContext(r.RepoRoot)
	if govErr != nil {
		degraded = append(degraded, "governance.json")
	}

	eventRead, err := readEvents(ctx, tx, tables)
	if err != nil {
		degraded = append(degraded, "events")
	} else {
		snap.Events = eventRead.events
		snap.EventCoverage = eventRead.coverage
		snap.Summary.ActivityBuckets = eventRead.activityBuckets
	}

	workspaces, err := readWorkspaces(ctx, tx, tables, eventRead.events, now)
	snap.Workspaces = workspaces
	if err != nil {
		degraded = append(degraded, "workspaces")
	}

	revokedApprovals := extractRevokedApprovals(eventRead.events)
	deliveryHints := extractDeliveryEventHints(eventRead.events)

	for i := range snap.Events {
		snap.Events[i].Payload = nil
	}

	tasks, taskRels, taskErr := readTasks(ctx, tx, tables, nil)
	snap.Relations = append(snap.Relations, taskRels...)
	if taskErr != nil && taskErr != errTaskSampleBounded {
		degraded = append(degraded, "task records or relationships")
	}

	obsCtx := buildProofObservationContext(headCommit, headTreeSHA, repoName, now, govInfo, tasks, workspaces, revokedApprovals)

	verMap, err := readTaskVerificationMap(ctx, tx, tables, obsCtx)
	if err != nil {
		degraded = append(degraded, "task verification")
	}
	for i := range tasks {
		if rec, ok := verMap[tasks[i].ID]; ok {
			tasks[i].RecordedVerificationStatus = rec.recorded
			tasks[i].VerificationState = rec.state
		} else {
			tasks[i].VerificationState = "unverified"
		}
	}
	snap.Tasks = tasks

	agents, err := readAgents(ctx, tx, tables, now, snap.Tasks, workspaces, eventRead.observedHeartbeat)
	if err != nil {
		degraded = append(degraded, "agents")
	} else {
		snap.Agents = agents
	}

	proofs, err := readProofs(ctx, tx, tables, obsCtx)
	if err != nil {
		degraded = append(degraded, "proofs")
	}
	snap.Proofs = proofs

	knowledgeItems, orgRels, err := readKnowledgeAndOrgGraph(ctx, tx, tables)
	snap.Knowledge = knowledgeItems
	snap.Relations = append(snap.Relations, orgRels...)
	if err != nil {
		degraded = append(degraded, "knowledge or obligation relationships")
	}

	exactTasksCount := 0
	if errors.Is(taskErr, errTaskSampleBounded) {
		_ = tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM tasks`).Scan(&exactTasksCount)
	}

	watermark, changed, err := read.finish(ctx, r, file)
	if err != nil {
		return snapshot.DisconnectedSnapshot(repoName, "Unable to finish the read-only SQLite snapshot."), err
	}
	if canonicalCheckoutID(r.RepoRoot) != checkoutID {
		return snapshot.DisconnectedSnapshot(repoName, "The selected checkout changed while reading. Refresh to observe a stable checkout."), nil
	}
	if currentBranch, currentCommit := localgit.ReadHead(r.RepoRoot); currentBranch != branch || currentCommit != headCommit {
		return snapshot.DisconnectedSnapshot(repoName, "Checkout HEAD changed while reading. Refresh to observe a stable revision."), nil
	}
	snap.Source.Watermark = watermark
	if changed {
		snap.Source.Freshness = "stale"
		snap.Source.Notice = "Repository storage changed during this read. Refresh to observe its latest committed state. "
	}
	if eventRead.latestSeq > 0 {
		snap.Source.Watermark = eventWatermark(eventRead.latestSeq, snap.Source.Watermark)
	}
	if len(degraded) > 0 {
		snap.Source.Freshness = "degraded"
		snap.Source.Notice += " Partial read-only projection. Incomplete sections: " + strings.Join(degraded, ", ") + "."
	}
	if errors.Is(taskErr, errTaskSampleBounded) {
		snap.Source.Freshness = "degraded"
		snap.Summary.TasksSampleBounded = true
		if exactTasksCount > 0 {
			snap.Summary.TasksTotalExact = exactTasksCount
			snap.Source.Notice += fmt.Sprintf(" The task sample is capped at %d of %d rows.", defaultMaxTasks, exactTasksCount)
		} else {
			snap.Source.Notice += fmt.Sprintf(" The task sample is capped at %d rows.", defaultMaxTasks)
		}
	}
	if snap.EventCoverage != nil && snap.EventCoverage.HasUnresolvedHistory() {
		snap.Source.Freshness = "degraded"
		snap.Source.Notice += " Event history has unresolved gaps or unusable records. See Pulse for the sampled coverage."
	}
	snap.Source.Notice = strings.TrimSpace(snap.Source.Notice)

	snap.Summary.EventCountIsLowerBound = eventRead.coverage != nil && eventRead.coverage.OlderRowsUnchecked
	snap.RecomputeSummary(eventRead.total)
	if obs := observeDeliveryWorkspace(ctx, r.RepoRoot, branch, headCommit, deliveryHints); obs != nil {
		snap.BuildProspectiveDelivery(obs)
	}
	return snap, nil
}

func eventWatermark(seq int64, storage string) string {
	watermark := "seq:" + strconv.FormatInt(seq, 10)
	if storage != "" {
		watermark += ":" + storage
	}
	return watermark
}

func (r *Reader) ReadQuickSummary(ctx context.Context, id, label string) snapshot.RepositorySummary {
	name, canonicalKey, canonicalProven := detectRepoIdentity(r.RepoRoot)
	if strings.TrimSpace(label) == "" {
		label = name
	}
	if strings.TrimSpace(id) == "" {
		id = filepath.Base(r.RepoRoot)
	}
	sum := snapshot.RepositorySummary{
		ID:                      id,
		Name:                    name,
		Label:                   label,
		CanonicalKey:            canonicalKey,
		CanonicalIdentityProven: canonicalProven,
		CheckoutName:            filepath.Base(r.RepoRoot),
		CheckoutPathHint:        checkoutPathHint(r.RepoRoot),
		Mode:                    "local_sqlite",
		Freshness:               "disconnected",
		Watermark:               "disconnected",
	}
	state, path, file, _ := r.localSourceState()
	if state != snapshot.LocalSourceReady {
		dims := snapshot.ClassifyRepositoryDimensions(sum)
		sum.Dimensions = &dims
		sum.Posture = snapshot.ClassifyRepositoryPosture(sum)
		return sum
	}
	db, err := openReadOnlySQLite(path)
	if err != nil {
		dims := snapshot.ClassifyRepositoryDimensions(sum)
		sum.Dimensions = &dims
		sum.Posture = snapshot.ClassifyRepositoryPosture(sum)
		return sum
	}
	defer db.Close()
	read, err := beginSQLiteObservation(ctx, db)
	if err != nil {
		dims := snapshot.ClassifyRepositoryDimensions(sum)
		sum.Dimensions = &dims
		sum.Posture = snapshot.ClassifyRepositoryPosture(sum)
		return sum
	}
	defer read.close()
	tx := read.tx
	ctx = withSQLiteSchema(ctx, path, file, tx)
	tables, err := listObservationTables(ctx, tx)
	if err != nil || len(tables) == 0 {
		dims := snapshot.ClassifyRepositoryDimensions(sum)
		sum.Dimensions = &dims
		sum.Posture = snapshot.ClassifyRepositoryPosture(sum)
		return sum
	}
	sum.Freshness = "live"

	now := time.Now().UTC()
	_, headCommit := localgit.ReadHead(r.RepoRoot)
	headTreeSHA := localgit.ReadCommitTree(r.RepoRoot, headCommit)
	prov := snapshot.AggregateProvenance{}
	seenDegraded := map[string]bool{}
	markDegraded := func(reason string) {
		sum.Freshness = "degraded"
		if reason != "" && !seenDegraded[reason] {
			seenDegraded[reason] = true
			prov.DegradedReasons = append(prov.DegradedReasons, reason)
		}
	}

	var tvCols map[string]bool
	var tvColsErr error
	if tables["task_verification"] {
		tvCols, tvColsErr = tableColumns(ctx, tx, "task_verification")
		if tvColsErr != nil {
			markDegraded("task_verification_schema_unreadable")
		}
	}

	if !tables["tasks"] {
		markDegraded("tasks_table_missing")
	} else {
		govInfo, govErr := readLocalGovernanceContext(r.RepoRoot)
		if govErr != nil {
			markDegraded("governance_context_unreadable")
		}
		obsCtx := buildProofObservationContext(headCommit, headTreeSHA, name, now, govInfo, nil, nil, nil)
		verMapDegraded := false
		if tables["task_verification"] {
			if _, verErr := readTaskVerificationMap(ctx, tx, tables, obsCtx); verErr != nil {
				verMapDegraded = true
				markDegraded("task_verification_capped_or_unreadable")
			}
		}
		cols, colErr := tableColumns(ctx, tx, "tasks")
		if colErr != nil {
			markDegraded("tasks_schema_unreadable")
		} else {
			statusCol := "''"
			if cols["status"] {
				statusCol = "COALESCE(t.status,'')"
			}
			leaseCol := "''"
			if cols["lease_expires_at"] {
				leaseCol = "COALESCE(t.lease_expires_at,'')"
			}
			lifecycleCol := "''"
			if cols["lease_lifecycle"] {
				lifecycleCol = "COALESCE(t.lease_lifecycle,'')"
			}
			verifiedExpr := "0"
			var queryArgs []any
			if tables["task_verification"] && tvColsErr == nil {
				candCol := firstCandidateColName(tvCols)
				if cols["id"] && tvCols["todo_id"] && tvCols["last_verified_status"] && candCol != "" && headCommit != "" {
					verifiedExpr = `CASE WHEN EXISTS (
						SELECT 1 FROM task_verification tv
						WHERE tv.todo_id = t.id
						  AND LOWER(TRIM(COALESCE(tv.last_verified_status,''))) IN ('pass','passed','verified','ok')
						  AND LOWER(TRIM(COALESCE(tv.` + candCol + `,''))) = LOWER(?)
					) THEN 1 ELSE 0 END`
					queryArgs = append(queryArgs, headCommit)
				} else if !tvCols["todo_id"] || !tvCols["last_verified_status"] {
					markDegraded("task_verification_columns_missing")
				}
			}
			taskQuery := `SELECT ` + statusCol + `, ` + leaseCol + `, ` + lifecycleCol + `, ` + verifiedExpr + `, COUNT(*) FROM tasks t GROUP BY 1, 2, 3, 4`
			if rows, qErr := tx.QueryContext(ctx, taskQuery, queryArgs...); qErr == nil {
				now := time.Now().UTC()
				scanFailed := false
				for rows.Next() {
					var st, leaseExp, lc string
					var verifiedFlag, cnt int
					if err := rows.Scan(&st, &leaseExp, &lc, &verifiedFlag, &cnt); err != nil {
						scanFailed = true
						markDegraded("tasks_scan_failed")
						continue
					}
					ns := snapshot.NormalizeTaskStatus(st)
					if ns == "unknown" {
						markDegraded("unknown_task_status")
						continue
					}
					normLease := normalizeTimestamp(leaseExp)
					activeLease := hasActiveLease(normLease, now)
					if ns != "done" && ns != "closed" {
						if activeLease {
							sum.TasksActiveLeased += cnt
						} else if normLease != "" {
							sum.TasksStaleLeased += cnt
						}
						if ns == "open" && (activeLease || (strings.EqualFold(lc, "claimed") && normLease == "")) {
							ns = "in_progress"
						}
					}
					switch ns {
					case "open":
						sum.TasksOpen += cnt
					case "in_progress":
						sum.TasksInProgress += cnt
					case "blocked":
						sum.TasksBlocked += cnt
					case "done", "closed":
						sum.TasksDone += cnt
						if verifiedFlag == 1 {
							sum.TasksVerifiedDone += cnt
						} else {
							sum.TasksClaimedDone += cnt
						}
					}
				}
				if rows.Err() != nil {
					scanFailed = true
					markDegraded("tasks_rows_failed")
				}
				rows.Close()
				if !scanFailed && !verMapDegraded {
					prov.TasksExact = true
				}
			} else {
				markDegraded("tasks_query_failed")
			}
		}
	}

	openObligations := 0
	if !tables["obligations"] {
		prov.ObligationsExact = true
	} else {
		oblCols, colErr := tableColumns(ctx, tx, "obligations")
		if colErr != nil {
			markDegraded("obligations_schema_unreadable")
		} else {
			oblQuery := `SELECT COUNT(*) FROM obligations`
			if oblCols["status"] {
				oblQuery = `SELECT COUNT(*) FROM obligations WHERE LOWER(TRIM(COALESCE(status,'open'))) = 'open'`
			}
			if err := tx.QueryRowContext(ctx, oblQuery).Scan(&openObligations); err != nil {
				markDegraded("obligations_query_failed")
			} else {
				prov.ObligationsExact = true
			}
		}
	}

	commitmentNodes := 0
	if !tables["nodes"] {
		prov.CommitmentsExact = true
	} else {
		nodeCols, colErr := tableColumns(ctx, tx, "nodes")
		if colErr != nil {
			markDegraded("nodes_schema_unreadable")
		} else if nodeCols["node_type"] {
			if err := tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM nodes WHERE LOWER(TRIM(COALESCE(node_type,''))) IN ('commitment','decision')`).Scan(&commitmentNodes); err != nil {
				markDegraded("nodes_query_failed")
			} else {
				prov.CommitmentsExact = true
			}
		} else {
			prov.CommitmentsExact = true
		}
	}

	failedProofs := 0
	failedProofsOK := true
	if tables["proof_events"] {
		peCols, colErr := tableColumns(ctx, tx, "proof_events")
		if colErr != nil {
			failedProofsOK = false
			markDegraded("proof_events_schema_unreadable")
		} else if peCols["result"] {
			var cnt int
			if err := tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM proof_events WHERE LOWER(TRIM(COALESCE(result,''))) IN ('failed','fail','error','rejected','denied')`).Scan(&cnt); err != nil {
				failedProofsOK = false
				markDegraded("proof_events_query_failed")
			} else {
				failedProofs += cnt
				prov.FailedProofSources = append(prov.FailedProofSources, "proof_events.result")
			}
		}
	}
	if tables["task_verification"] {
		if tvColsErr != nil {
			failedProofsOK = false
		} else if tvCols["last_verified_status"] {
			var cnt int
			if err := tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM task_verification WHERE LOWER(TRIM(COALESCE(last_verified_status,''))) IN ('failed','fail','error','rejected','denied')`).Scan(&cnt); err != nil {
				failedProofsOK = false
				markDegraded("task_verification_failed_proof_query_failed")
			} else {
				failedProofs += cnt
				prov.FailedProofSources = append(prov.FailedProofSources, "task_verification.last_verified_status")
			}
		}
	}
	if tables["claims"] {
		claimCols, colErr := tableColumns(ctx, tx, "claims")
		if colErr != nil {
			failedProofsOK = false
			markDegraded("claims_schema_unreadable")
		} else if claimCols["status"] {
			var cnt int
			if err := tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM claims WHERE LOWER(TRIM(COALESCE(status,''))) IN ('failed','fail','error','rejected','denied')`).Scan(&cnt); err != nil {
				failedProofsOK = false
				markDegraded("claims_query_failed")
			} else {
				failedProofs += cnt
				prov.FailedProofSources = append(prov.FailedProofSources, "claims.status")
			}
		}
	}
	prov.FailedProofsExact = failedProofsOK

	govInfoProof, govErrProof := readLocalGovernanceContext(r.RepoRoot)
	if govErrProof != nil {
		markDegraded("governance_context_unreadable")
	}
	proofObsCtx := buildProofObservationContext(headCommit, headTreeSHA, name, now, govInfoProof, nil, nil, nil)
	proofTables := map[string]bool{
		"proof_events":      tables["proof_events"],
		"task_verification": tables["task_verification"],
		"health_cache":      tables["health_cache"],
	}
	if proofs, proofErr := readProofs(ctx, tx, proofTables, proofObsCtx); proofErr != nil {
		prov.FailedProofsExact = false
		markDegraded("proof_read_degraded")
	} else {
		for _, p := range proofs {
			if p.IsNonProofRecord() {
				continue
			}
			if p.IsApplicableProof() {
				sum.ProofsApplicableCount++
			} else {
				sum.ProofsUnknownBindingCount++
			}
			switch {
			case p.IsCurrentVerified():
				sum.ProofsCurrentVerifiedCount++
			case p.Status == "contradictory" || p.Applicability == "contradictory" || p.Disposition == "contradictory":
				sum.ProofsContradictoryCount++
			case p.Status == "failed" || p.Status == "denied" || p.Status == "persistence_failed" ||
				p.Applicability == "failed" || p.Applicability == "denied" || p.Applicability == "persistence_failed" || p.Applicability == "synthetic_receipt":
				sum.ProofsFailedCount++
			case p.Status == "stale" || p.Applicability == "historical_stale_head" || p.Applicability == "custody_retired" ||
				strings.HasPrefix(p.Applicability, "mismatched_"):
				sum.ProofsStaleCount++
			}
		}
	}
	if sum.ProofsContradictoryCount > 0 {
		failedProofs += sum.ProofsContradictoryCount
	}

	sum.GravityMass = sum.TasksOpen + sum.TasksInProgress + sum.TasksBlocked + openObligations + commitmentNodes
	humanDecisions := sum.TasksBlocked + openObligations
	humanAtt := humanDecisions + failedProofs
	extraAtt := 0
	if sum.TasksClaimedDone > 0 {
		extraAtt++
	}
	if sum.TasksStaleLeased > 0 {
		extraAtt++
	}
	sum.HumanAttentionCount = humanAtt
	sum.AttentionCount = humanAtt + extraAtt
	sum.AttentionBreakdown = &snapshot.AttentionBreakdown{
		HumanDecisions:    humanDecisions,
		BlockedTasks:      sum.TasksBlocked,
		OpenObligations:   openObligations,
		FailedProofs:      failedProofs,
		StaleLeases:       sum.TasksStaleLeased,
		ClaimedUnverified: sum.TasksClaimedDone,
	}
	sum.GravityMassIsLowerBound = !prov.TasksExact || !prov.ObligationsExact || !prov.CommitmentsExact
	sum.AttentionCountIsLowerBound = !prov.TasksExact || !prov.ObligationsExact || !prov.FailedProofsExact
	if sum.GravityMassIsLowerBound || sum.AttentionCountIsLowerBound {
		sum.Freshness = "degraded"
	}

	var maxSeq int64
	if tables["events"] {
		if err := tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM (SELECT 1 FROM events LIMIT ?)`, eventCountProbeLimit).Scan(&sum.EventCount); err != nil {
			markDegraded("events_count_failed")
		}
		sum.EventCountIsLowerBound = sum.EventCount == eventCountProbeLimit
		prov.EventsBounded = sum.EventCountIsLowerBound
		cols, err := tableColumns(ctx, tx, "events")
		if err != nil {
			markDegraded("events_schema_unreadable")
		} else if maxSeq, err = latestEventSequence(ctx, tx, cols); err != nil {
			markDegraded("events_seq_query_failed")
		}
	}

	if !tables["agents"] {
		prov.AgentsExact = true
	} else {
		cols, err := tableColumns(ctx, tx, "agents")
		if err != nil {
			markDegraded("agents_schema_unreadable")
		} else {
			statusCol := "'active'"
			if cols["status"] {
				statusCol = "COALESCE(status,'active')"
			}
			lastSeenCol := "''"
			if cols["last_seen"] {
				lastSeenCol = "COALESCE(last_seen,'')"
			}
			updatedCol := "''"
			if cols["updated_at"] {
				updatedCol = "COALESCE(updated_at,'')"
			}
			if rows, err := tx.QueryContext(ctx, `SELECT `+statusCol+`, `+lastSeenCol+`, `+updatedCol+`, COUNT(*) FROM agents GROUP BY 1, 2, 3`); err == nil {
				now := time.Now().UTC()
				scanFailed := false
				for rows.Next() {
					var st, ls, up string
					var cnt int
					if rows.Scan(&st, &ls, &up, &cnt) == nil {
						seen := normalizeTimestamp(ls)
						if seen == "" {
							seen = normalizeTimestamp(up)
						}
						if computeAgentPresence(st, seen, "", now) == "active" {
							sum.ActiveAgents += cnt
						}
					} else {
						scanFailed = true
						markDegraded("agents_scan_failed")
					}
				}
				if rows.Err() != nil {
					scanFailed = true
					markDegraded("agents_rows_failed")
				}
				rows.Close()
				if !scanFailed {
					prov.AgentsExact = true
				}
			} else {
				markDegraded("agents_query_failed")
			}
		}
	}
	watermark, changed, err := read.finish(ctx, r, file)
	if err != nil {
		disc := snapshot.RepositorySummary{ID: id, Name: name, Label: label, CanonicalKey: canonicalKey, CanonicalIdentityProven: canonicalProven, CheckoutName: filepath.Base(r.RepoRoot), CheckoutPathHint: checkoutPathHint(r.RepoRoot), Mode: "local_sqlite", Freshness: "disconnected"}
		dims := snapshot.ClassifyRepositoryDimensions(disc)
		disc.Dimensions = &dims
		disc.Posture = snapshot.ClassifyRepositoryPosture(disc)
		return disc
	}
	sum.Watermark = watermark
	if changed {
		if sum.Freshness == "live" {
			sum.Freshness = "stale"
		}
	}
	if maxSeq > 0 {
		sum.Watermark = eventWatermark(maxSeq, sum.Watermark)
	}
	sum.AggregateProvenance = &prov
	dims := snapshot.ClassifyRepositoryDimensions(sum)
	sum.Dimensions = &dims
	sum.Posture = snapshot.ClassifyRepositoryPosture(sum)
	return sum
}

type sqliteQueries interface {
	QueryContext(context.Context, string, ...any) (*sql.Rows, error)
	QueryRowContext(context.Context, string, ...any) *sql.Row
}

type sqliteObservation struct {
	conn        *sql.Conn
	tx          *sql.Tx
	dataVersion int64
}

func beginSQLiteObservation(ctx context.Context, db *sql.DB) (*sqliteObservation, error) {
	conn, err := db.Conn(ctx)
	if err != nil {
		return nil, err
	}
	read := &sqliteObservation{conn: conn}
	var queryOnly int
	if err := conn.QueryRowContext(ctx, `PRAGMA query_only`).Scan(&queryOnly); err != nil {
		conn.Close()
		return nil, err
	}
	if queryOnly != 1 {
		conn.Close()
		return nil, errors.New("SQLite connection is not in query-only mode")
	}
	if err := conn.QueryRowContext(ctx, `PRAGMA data_version`).Scan(&read.dataVersion); err != nil {
		conn.Close()
		return nil, err
	}
	read.tx, err = conn.BeginTx(ctx, &sql.TxOptions{ReadOnly: true})
	if err != nil {
		conn.Close()
		return nil, err
	}
	return read, nil
}

func (read *sqliteObservation) close() {
	read.tx.Rollback()
	read.conn.Close()
}

func (read *sqliteObservation) finish(ctx context.Context, reader *Reader, original os.FileInfo) (watermark string, changed bool, err error) {
	if err := read.tx.Commit(); err != nil {
		return "", false, err
	}
	watermark = reader.Watermark(ctx)
	state, _, file, _ := reader.localSourceState()
	var version int64
	if err := read.conn.QueryRowContext(ctx, `PRAGMA data_version`).Scan(&version); err != nil {
		return "", false, err
	}

	if watermark == "disconnected" || state != snapshot.LocalSourceReady || !os.SameFile(original, file) || version != read.dataVersion {
		return "", true, nil
	}
	return watermark, false, nil
}

func tableColumns(ctx context.Context, db sqliteQueries, table string) (map[string]bool, error) {
	schema := schemaFromContext(ctx)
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
		var cid int
		var name, ctype string
		var notnull, pk int
		var dflt sql.NullString
		if err := rows.Scan(&cid, &name, &ctype, &notnull, &dflt, &pk); err != nil {
			return nil, err
		}
		cols[strings.ToLower(name)] = true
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

func openReadOnlySQLite(dbPath string) (*sql.DB, error) {
	u := url.URL{
		Scheme: "file",
		Path:   filepath.ToSlash(dbPath),
	}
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

func listObservationTables(ctx context.Context, db sqliteQueries) (map[string]bool, error) {
	schema := schemaFromContext(ctx)
	if schema != nil {
		if cached := schema.getTables(); cached != nil {
			return cached, nil
		}
	}
	rows, err := db.QueryContext(ctx, `
		SELECT name FROM sqlite_master WHERE type = 'table' AND name IN (
			'tasks', 'task_dependencies', 'task_tags', 'task_owners', 'task_verification',
			'events', 'agents', 'authoring_bindings', 'sessions',
			'claims', 'proof_events', 'approvals', 'health_cache',
			'knowledge', 'decisions', 'obligations', 'obligation_edges', 'risk_zones',
			'nodes', 'node_edges', 'reflexes', 'summaries'
		)
	`)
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

func scanSQLiteRows(ctx context.Context, db sqliteQueries, statement string, scan func(*sql.Rows) error, args ...any) error {
	rows, err := db.QueryContext(ctx, statement, args...)
	if err != nil {
		return err
	}
	defer rows.Close()
	var scanErr error
	for rows.Next() {
		if err := scan(rows); err != nil && scanErr == nil {
			scanErr = err
		}
	}
	return errors.Join(scanErr, rows.Err())
}

type localGovernanceContext struct {
	BaseSHA        string
	PolicyRevision string
	IntentRevision string
	FailedTaskIDs  map[string]bool
}

func readLocalGovernanceContext(repoRoot string) (localGovernanceContext, error) {
	ctx := localGovernanceContext{FailedTaskIDs: map[string]bool{}}
	if strings.TrimSpace(repoRoot) == "" {
		return ctx, nil
	}
	govPath := filepath.Join(repoRoot, ".decapod", "governance.json")
	info, err := os.Lstat(govPath)
	if os.IsNotExist(err) {
		return ctx, nil
	}
	if err != nil {
		return ctx, fmt.Errorf("governance.json stat: %w", err)
	}
	if !info.Mode().IsRegular() || info.Size() > 2*1024*1024 {
		return ctx, errors.New("governance.json is not a bounded regular file")
	}
	raw, err := os.ReadFile(govPath)
	if err != nil {
		return ctx, fmt.Errorf("governance.json read: %w", err)
	}
	var doc map[string]any
	if err := json.Unmarshal(raw, &doc); err != nil {
		return ctx, fmt.Errorf("governance.json parse: %w", err)
	}
	extractFromMap := func(m map[string]any) {
		if m == nil {
			return
		}
		if v := firstString(m, "base_sha", "accepted_base_sha", "base_commit"); v != "" && ctx.BaseSHA == "" {
			ctx.BaseSHA = v
		}
		if v := firstString(m, "policy_revision"); v != "" && ctx.PolicyRevision == "" {
			ctx.PolicyRevision = v
		}
		if v := firstString(m, "intent_revision", "intent_id"); v != "" && ctx.IntentRevision == "" {
			ctx.IntentRevision = v
		}
	}
	extractFromMap(doc)
	if changeObj, ok := doc["change"].(map[string]any); ok {
		extractFromMap(changeObj)
	}
	if valObj, ok := doc["validation"].(map[string]any); ok {
		extractFromMap(valObj)
		status := strings.ToLower(strings.TrimSpace(firstString(valObj, "status", "verdict", "result")))
		taskID := firstString(valObj, "task_id", "todo_id")
		if taskID != "" && isFailedVerificationStatus(status) {
			ctx.FailedTaskIDs[taskID] = true
		}
	}
	if secObj, ok := doc["sections"].(map[string]any); ok {
		if valObj, ok := secObj["validation"].(map[string]any); ok {
			extractFromMap(valObj)
			status := strings.ToLower(strings.TrimSpace(firstString(valObj, "status", "verdict", "result")))
			taskID := firstString(valObj, "task_id", "todo_id")
			if taskID != "" && isFailedVerificationStatus(status) {
				ctx.FailedTaskIDs[taskID] = true
			}
		}
	}
	return ctx, nil
}

func extractRevokedApprovals(events []snapshot.Event) map[string]string {
	revoked := map[string]string{}
	for _, ev := range events {
		et := strings.ToLower(strings.TrimSpace(ev.Kind))
		if et != "approval.revoked" && et != "policy.approval.revoked" {
			continue
		}
		target := firstString(ev.Payload, "approval_id", "id")
		if target == "" {
			target = ev.TaskID
		}
		if target != "" {
			revoked[target] = ev.EventID
		}
	}
	return revoked
}

type taskCustodySnapshot struct {
	Revision        int
	LeaseGeneration int
	LeaseState      string
	Status          string
}

type proofObservationContext struct {
	HeadCommit       string
	HeadTreeSHA      string
	RepoScope        string
	Now              time.Time
	ObservedAt       string
	Gov              localGovernanceContext
	TasksByID        map[string]taskCustodySnapshot
	CustodyByTask    map[string]string
	RevokedApprovals map[string]string
}

func buildProofObservationContext(
	headCommit, headTreeSHA, repoScope string,
	now time.Time,
	gov localGovernanceContext,
	tasks []snapshot.Task,
	workspaces []snapshot.Workspace,
	revokedApprovals map[string]string,
) proofObservationContext {
	tasksByID := make(map[string]taskCustodySnapshot, len(tasks))
	for _, t := range tasks {
		tasksByID[t.ID] = taskCustodySnapshot{
			Revision:        t.Revision,
			LeaseGeneration: t.LeaseGeneration,
			LeaseState:      t.LeaseState,
			Status:          t.Status,
		}
	}
	custodyByTask := map[string]string{}

	for _, w := range workspaces {
		if w.TaskID == "" {
			continue
		}
		switch w.CustodyState {
		case "matching_lease":
			custodyByTask[w.TaskID] = "active"
		case "expired", "released", "retired", "superseded":
			if custodyByTask[w.TaskID] != "active" {
				custodyByTask[w.TaskID] = w.CustodyState
			}
		}
	}
	if revokedApprovals == nil {
		revokedApprovals = map[string]string{}
	}
	if gov.FailedTaskIDs == nil {
		gov.FailedTaskIDs = map[string]bool{}
	}
	return proofObservationContext{
		HeadCommit:       strings.TrimSpace(headCommit),
		HeadTreeSHA:      strings.TrimSpace(headTreeSHA),
		RepoScope:        strings.TrimSpace(repoScope),
		Now:              now,
		ObservedAt:       now.UTC().Format(time.RFC3339),
		Gov:              gov,
		TasksByID:        tasksByID,
		CustodyByTask:    custodyByTask,
		RevokedApprovals: revokedApprovals,
	}
}

type verificationArtifactMeta struct {
	CandidateSHA       string
	TreeSHA            string
	BaseSHA            string
	ReceiptID          string
	PolicyRevision     string
	IntentRevision     string
	ObligationRevision string
	CustodyGrantID     string
	CustodyState       string
	RepoScope          string
	TaskID             string
	AcceptanceState    string
	PublicationState   string
	TaskRevision       *int64
	LeaseGeneration    *int64
	ParseError         bool
}

func parseVerificationArtifactMeta(rawJSON string) verificationArtifactMeta {
	var meta verificationArtifactMeta
	trimmed := strings.TrimSpace(rawJSON)
	if trimmed == "" || trimmed == "[]" || trimmed == "{}" {
		return meta
	}
	var parsed any
	if err := json.Unmarshal([]byte(trimmed), &parsed); err != nil {
		meta.ParseError = true
		return meta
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
	parseInt64 := func(m map[string]any, keys ...string) (int64, bool) {
		for _, k := range keys {
			if raw, ok := m[k]; ok {
				switch n := raw.(type) {
				case float64:
					return int64(n), true
				case int64:
					return n, true
				case int:
					return int64(n), true
				case string:
					if v, err := strconv.ParseInt(strings.TrimSpace(n), 10, 64); err == nil {
						return v, true
					}
				}
			}
		}
		return 0, false
	}
	for _, m := range objs {
		if v := firstString(m, "candidate_sha", "commit_sha", "git_sha", "head_sha"); v != "" {
			meta.CandidateSHA = v
		}
		if v := firstString(m, "tree_sha"); v != "" {
			meta.TreeSHA = v
		}
		if v := firstString(m, "base_sha", "accepted_base_sha"); v != "" {
			meta.BaseSHA = v
		}
		if v := firstString(m, "receipt_id", "validation_id", "attestation_id"); v != "" {
			meta.ReceiptID = v
		}
		if v := firstString(m, "policy_revision"); v != "" {
			meta.PolicyRevision = v
		}
		if v := firstString(m, "intent_revision"); v != "" {
			meta.IntentRevision = v
		}
		if v := firstString(m, "obligation_revision"); v != "" {
			meta.ObligationRevision = v
		}
		if v := firstString(m, "custody_grant_id", "grant_id"); v != "" {
			meta.CustodyGrantID = v
		}
		if v := firstString(m, "custody_state"); v != "" {
			meta.CustodyState = strings.ToLower(strings.TrimSpace(v))
		}
		if v := firstString(m, "repo_scope", "repository", "repo"); v != "" {
			meta.RepoScope = v
		}
		if v := firstString(m, "task_id", "todo_id"); v != "" {
			meta.TaskID = v
		}
		if v := firstString(m, "acceptance_state"); v != "" {
			meta.AcceptanceState = v
		}
		if v := firstString(m, "publication_state"); v != "" {
			meta.PublicationState = v
		}
		if rev, ok := parseInt64(m, "task_revision", "revision"); ok {
			r := rev
			meta.TaskRevision = &r
		}
		if lg, ok := parseInt64(m, "lease_generation"); ok {
			l := lg
			meta.LeaseGeneration = &l
		}
	}
	return meta
}

type taskVerificationRecord struct {
	state    string
	recorded string
	proof    snapshot.Proof
}

func firstCandidateColName(cols map[string]bool) string {
	for _, c := range []string{"candidate_sha", "commit_sha", "head_sha"} {
		if cols[c] {
			return c
		}
	}
	return ""
}

func firstCandidateCol(cols map[string]bool) string {
	if c := firstCandidateColName(cols); c != "" {
		return "COALESCE(" + c + ", '')"
	}
	return "''"
}

func isPassingVerificationStatus(raw string) bool {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "pass", "passed", "verified", "ok":
		return true
	default:
		return false
	}
}

func isFailedVerificationStatus(raw string) bool {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "fail", "failed", "error", "rejected", "denied", "contradictory", "persistence_failed":
		return true
	default:
		return false
	}
}

func evaluateTaskVerificationProof(tid, recordedStatus, recordedAt, summary string, meta verificationArtifactMeta, obsCtx proofObservationContext) (string, snapshot.Proof) {
	recorded := truncate(strings.TrimSpace(recordedStatus), 64)
	p := snapshot.Proof{
		ID:                 "verify:" + tid,
		Kind:               "task_verification",
		RecordedStatus:     recorded,
		CandidateSHA:       strings.TrimSpace(meta.CandidateSHA),
		ObservationHeadSHA: obsCtx.HeadCommit,
		TreeSHA:            strings.TrimSpace(meta.TreeSHA),
		BaseSHA:            strings.TrimSpace(meta.BaseSHA),
		PolicyRevision:     strings.TrimSpace(meta.PolicyRevision),
		IntentRevision:     strings.TrimSpace(meta.IntentRevision),
		ObligationRevision: strings.TrimSpace(meta.ObligationRevision),
		CustodyGrantID:     strings.TrimSpace(meta.CustodyGrantID),
		CustodyState:       strings.TrimSpace(meta.CustodyState),
		TaskRevision:       meta.TaskRevision,
		LeaseGeneration:    meta.LeaseGeneration,
		RepoScope:          strings.TrimSpace(meta.RepoScope),
		ReceiptID:          strings.TrimSpace(meta.ReceiptID),
		AcceptanceState:    strings.TrimSpace(meta.AcceptanceState),
		PublicationState:   strings.TrimSpace(meta.PublicationState),
		CanonicalSource:    "sqlite:task_verification",
		TargetRef:          tid,
		Summary:            summary,
		RecordedAt:         recordedAt,
		ObservedAt:         obsCtx.ObservedAt,
		AssuranceClass:     "task_verification",
	}

	if p.CustodyState == "" {
		if cs, ok := obsCtx.CustodyByTask[tid]; ok {

			if snapshot.IsRetiredCustody(cs) && (p.CustodyGrantID != "" || p.LeaseGeneration != nil) {
				p.CustodyState = cs
			} else if cs == "active" {
				p.CustodyState = "active"
			}
		}
	}

	if meta.ParseError {
		p.Status = "persistence_failed"
		p.Applicability = "persistence_failed"
		p.CandidateApplicability = "persistence_failed"
		p.Disposition = "persistence_failed"
		p.CanonicalBound = false
		return "persistence_failed", p
	}

	if meta.TaskID != "" && meta.TaskID != tid {
		p.Status = "stale"
		p.Applicability = "mismatched_task"
		p.CandidateApplicability = "mismatched_task"
		p.Disposition = "stale"
		p.CanonicalBound = false
		return "stale", p
	}

	if obsCtx.Gov.FailedTaskIDs[tid] && isPassingVerificationStatus(recorded) {
		p.Status = "contradictory"
		p.Applicability = "contradictory"
		p.CandidateApplicability = "contradictory"
		p.Disposition = "contradictory"
		p.CanonicalBound = false
		return "contradictory", p
	}

	if tm, ok := obsCtx.TasksByID[tid]; ok {
		if p.TaskRevision != nil && int(*p.TaskRevision) != tm.Revision {
			p.Status = "stale"
			p.Applicability = "mismatched_task"
			p.CandidateApplicability = "mismatched_task"
			p.Disposition = "stale"
			p.CanonicalBound = false
			return "stale", p
		}
		if p.LeaseGeneration != nil && int(*p.LeaseGeneration) != tm.LeaseGeneration {
			if p.CustodyState == "" {
				p.CustodyState = "superseded"
			}
			p.Status = "stale"
			p.Applicability = "custody_retired"
			p.CandidateApplicability = "custody_retired"
			p.Disposition = "stale"
			p.CanonicalBound = false
			return "stale", p
		}
		if tm.LeaseState == "stale" && p.CustodyGrantID != "" && p.CustodyState == "" {
			p.CustodyState = "expired"
		}
	}

	p = snapshot.NormalizeProofRecord(p, obsCtx.HeadCommit, obsCtx.HeadTreeSHA, obsCtx.Gov.BaseSHA, obsCtx.Gov.PolicyRevision, obsCtx.RepoScope)
	switch {
	case p.IsCurrentVerified():
		return "verified", p
	case p.Status == "failed" || p.Status == "denied" || p.Status == "contradictory" || p.Status == "persistence_failed" || p.Status == "partial" || p.Status == "unsupported":
		return p.Status, p
	case p.Applicability == "synthetic_receipt":
		return "denied", p
	case p.Status == "stale":
		return "stale", p
	default:
		return normalizeVerificationState(recorded), p
	}
}

const maxTaskVerificationRows = 2000

var errTaskVerificationBounded = errors.New("task_verification rows exceed the observation limit")

func readTaskVerificationMap(ctx context.Context, db sqliteQueries, tables map[string]bool, obsCtx proofObservationContext) (map[string]taskVerificationRecord, error) {
	if !tables["task_verification"] {
		return map[string]taskVerificationRecord{}, nil
	}
	out := make(map[string]taskVerificationRecord, 256)
	cols, err := tableColumns(ctx, db, "task_verification")
	if err != nil {
		return out, err
	}
	candExpr := firstCandidateCol(cols)
	query := fmt.Sprintf(`
		SELECT
			todo_id,
			COALESCE(last_verified_status, ''),
			%s, %s, %s, %s, %s,
			%s, %s, %s, %s, %s,
			%s
		FROM task_verification
		ORDER BY todo_id ASC
		LIMIT ?
	`,
		candExpr,
		colOrDefault(cols, "verification_artifacts", "'[]'"),
		colOrDefault(cols, "tree_sha", "''"),
		colOrDefault(cols, "base_sha", "''"),
		colOrDefault(cols, "receipt_id", "''"),
		colOrDefault(cols, "policy_revision", "''"),
		colOrDefault(cols, "intent_revision", "''"),
		colOrDefault(cols, "obligation_revision", "''"),
		colOrDefault(cols, "repo_scope", "''"),
		colOrDefault(cols, "custody_grant_id", "''"),
		colOrDefault(cols, "custody_state", "''"),
	)
	rows, err := db.QueryContext(ctx, query, maxTaskVerificationRows+1)
	if err != nil {
		return out, err
	}
	defer rows.Close()

	var readErr error
	observed := 0
	for rows.Next() {
		observed++
		if observed > maxTaskVerificationRows {
			readErr = errors.Join(readErr, errTaskVerificationBounded)
			break
		}
		var id, status, candSHA, artifactsRaw, treeSHA, baseSHA, receiptID string
		var policyRev, intentRev, obligRev, repoScope, grantID, custodyState string
		if err := rows.Scan(
			&id, &status, &candSHA, &artifactsRaw, &treeSHA, &baseSHA, &receiptID,
			&policyRev, &intentRev, &obligRev, &repoScope, &grantID, &custodyState,
		); err != nil {
			readErr = errors.Join(readErr, err)
			continue
		}
		meta := parseVerificationArtifactMeta(artifactsRaw)
		if strings.TrimSpace(candSHA) != "" {
			meta.CandidateSHA = strings.TrimSpace(candSHA)
		}
		if strings.TrimSpace(treeSHA) != "" {
			meta.TreeSHA = strings.TrimSpace(treeSHA)
		}
		if strings.TrimSpace(baseSHA) != "" {
			meta.BaseSHA = strings.TrimSpace(baseSHA)
		}
		if strings.TrimSpace(receiptID) != "" {
			meta.ReceiptID = strings.TrimSpace(receiptID)
		}
		if strings.TrimSpace(policyRev) != "" {
			meta.PolicyRevision = strings.TrimSpace(policyRev)
		}
		if strings.TrimSpace(intentRev) != "" {
			meta.IntentRevision = strings.TrimSpace(intentRev)
		}
		if strings.TrimSpace(obligRev) != "" {
			meta.ObligationRevision = strings.TrimSpace(obligRev)
		}
		if strings.TrimSpace(repoScope) != "" {
			meta.RepoScope = strings.TrimSpace(repoScope)
		}
		if strings.TrimSpace(grantID) != "" {
			meta.CustodyGrantID = strings.TrimSpace(grantID)
		}
		if strings.TrimSpace(custodyState) != "" {
			meta.CustodyState = strings.TrimSpace(custodyState)
		}
		state, proof := evaluateTaskVerificationProof(id, status, "", "Task verification record for "+id, meta, obsCtx)
		out[id] = taskVerificationRecord{
			state:    state,
			recorded: truncate(strings.TrimSpace(status), 64),
			proof:    proof,
		}
	}
	return out, errors.Join(readErr, rows.Err())
}

type verificationArtifactMetadata struct {
	CandidateSHA    string
	TreeSHA         string
	BaseSHA         string
	ReceiptID       string
	PolicyRevision  string
	Producer        string
	Environment     string
	CoverageScope   string
	TaskRevision    *int64
	LeaseGeneration *int64
}

func parseVerificationArtifactMetadata(raw string) verificationArtifactMetadata {
	var meta verificationArtifactMetadata
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" || trimmed == "[]" || trimmed == "{}" {
		return meta
	}
	var items []any
	if err := json.Unmarshal([]byte(trimmed), &items); err != nil {
		var single map[string]any
		if json.Unmarshal([]byte(trimmed), &single) == nil && single != nil {
			items = []any{single}
		}
	}
	for _, it := range items {
		m, ok := it.(map[string]any)
		if !ok {
			continue
		}
		if meta.CandidateSHA == "" {
			meta.CandidateSHA = firstString(m, "candidate_sha", "commit_sha", "head_sha")
		}
		if meta.TreeSHA == "" {
			meta.TreeSHA = firstString(m, "tree_sha")
		}
		if meta.BaseSHA == "" {
			meta.BaseSHA = firstString(m, "base_sha", "accepted_base_sha")
		}
		if meta.ReceiptID == "" {
			meta.ReceiptID = firstString(m, "receipt_id", "validation_id")
		}
		if meta.PolicyRevision == "" {
			meta.PolicyRevision = firstString(m, "policy_revision", "policy_digest")
		}
		if meta.Producer == "" {
			meta.Producer = firstString(m, "producer", "verifier", "runner")
		}
		if meta.Environment == "" {
			meta.Environment = firstString(m, "environment", "surface", "platform")
		}
		if meta.CoverageScope == "" {
			meta.CoverageScope = firstString(m, "coverage_scope", "scope")
		}
		if meta.TaskRevision == nil {
			if v, ok := firstInt64(m, "task_revision", "revision"); ok {
				meta.TaskRevision = &v
			}
		}
		if meta.LeaseGeneration == nil {
			if v, ok := firstInt64(m, "lease_generation"); ok {
				meta.LeaseGeneration = &v
			}
		}
	}
	return meta
}

func firstInt64(m map[string]any, keys ...string) (int64, bool) {
	for _, k := range keys {
		raw, ok := m[k]
		if !ok || raw == nil {
			continue
		}
		switch v := raw.(type) {
		case float64:
			return int64(v), true
		case int64:
			return v, true
		case int:
			return int64(v), true
		case string:
			if n, err := strconv.ParseInt(strings.TrimSpace(v), 10, 64); err == nil {
				return n, true
			}
		}
	}
	return 0, false
}

func normalizeVerificationState(raw string) string {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "pass", "passed", "verified", "ok", "claimed":
		return "claimed_unverified"
	case "fail", "failed", "error", "rejected":
		return "failed"
	case "denied", "forbidden":
		return "denied"
	case "contradictory", "conflict":
		return "contradictory"
	case "persistence_failed", "storage_error":
		return "persistence_failed"
	case "partial", "incomplete":
		return "partial"
	case "unsupported":
		return "unsupported"
	default:
		return "unverified"
	}
}

var errTaskSampleBounded = errors.New("task rows exceed the observation limit")

func readTasks(ctx context.Context, db sqliteQueries, tables map[string]bool, verMap map[string]taskVerificationRecord) ([]snapshot.Task, []snapshot.RelationEdge, error) {
	if !tables["tasks"] {
		return nil, nil, errors.New("tasks table unavailable")
	}

	var readErr error
	readAuxiliary := func(table, query string, scan func(*sql.Rows) error) {
		if tables[table] {
			if err := scanSQLiteRows(ctx, db, query, scan); err != nil {
				readErr = errors.Join(readErr, fmt.Errorf("%s: %w", table, err))
			}
		}
	}
	depMap := map[string][]string{}
	blocksMap := map[string][]string{}
	var rels []snapshot.RelationEdge
	readAuxiliary("task_dependencies", `SELECT id, task_id, depends_on_task_id FROM task_dependencies LIMIT 1000`, func(row *sql.Rows) error {
		var id, taskID, dependencyID string
		if err := row.Scan(&id, &taskID, &dependencyID); err != nil {
			return err
		}
		depMap[taskID] = appendUnique(depMap[taskID], dependencyID)
		blocksMap[dependencyID] = appendUnique(blocksMap[dependencyID], taskID)
		rels = append(rels, snapshot.RelationEdge{ID: "tdep:" + id, FromID: taskID, ToID: dependencyID, Kind: "depends_on"})
		return nil
	})

	tagMap := map[string][]string{}
	readAuxiliary("task_tags", `SELECT task_id, tag FROM task_tags LIMIT 2000`, func(row *sql.Rows) error {
		var taskID, tag string
		if err := row.Scan(&taskID, &tag); err != nil {
			return err
		}
		tagMap[taskID] = appendUnique(tagMap[taskID], strings.TrimSpace(tag))
		return nil
	})

	ownerMap := map[string]string{}
	readAuxiliary("task_owners", `SELECT task_id, agent_id FROM task_owners ORDER BY claimed_at DESC LIMIT 1000`, func(row *sql.Rows) error {
		var taskID, agentID string
		if err := row.Scan(&taskID, &agentID); err != nil {
			return err
		}
		if _, exists := ownerMap[taskID]; !exists && strings.TrimSpace(agentID) != "" {
			ownerMap[taskID] = strings.TrimSpace(agentID)
		}
		return nil
	})

	cols, err := tableColumns(ctx, db, "tasks")
	if err != nil {
		return nil, nil, err
	}
	orderExpr := "rowid DESC"
	if cols["updated_at"] {
		orderExpr = "updated_at DESC"
	}
	query := fmt.Sprintf(`
		SELECT
			id,
			%s, %s, %s, %s,
			%s, %s, %s, %s, %s,
			%s, %s, %s, %s,
			%s, %s, %s, %s, %s,
			%s
		FROM tasks
		ORDER BY %s
		LIMIT ?
	`,
		colOrDefault(cols, "title", "''"),
		colOrDefault(cols, "description", "''"),
		colOrDefault(cols, "status", "''"),
		colOrDefault(cols, "priority", "'medium'"),
		colOrDefault(cols, "owner", "''"),
		colOrDefault(cols, "assigned_to", "''"),
		colOrDefault(cols, "tags", "''"),
		colOrDefault(cols, "depends_on", "''"),
		colOrDefault(cols, "blocks", "''"),
		colOrDefault(cols, "parent_task_id", "''"),
		colOrDefault(cols, "component", "''"),
		colOrDefault(cols, "lease_expires_at", "''"),
		colOrDefault(cols, "lease_generation", "0"),
		colOrDefault(cols, "intent_anchor", "''"),
		colOrDefault(cols, "revision", "0"),
		colOrDefault(cols, "created_at", "''"),
		colOrDefault(cols, "updated_at", "''"),
		colOrDefault(cols, "completed_at", "''"),
		colOrDefault(cols, "lease_lifecycle", "''"),
		orderExpr,
	)
	rows, err := db.QueryContext(ctx, query, defaultMaxTasks+1)
	if err != nil {
		return nil, nil, err
	}
	defer rows.Close()

	var out []snapshot.Task
	now := time.Now().UTC()
	rowsObserved := 0
	invalidRows := false
	bounded := false
	for rows.Next() {
		rowsObserved++
		if rowsObserved > defaultMaxTasks {
			bounded = true
			break
		}
		var t snapshot.Task
		var rawTags, rawDeps, rawBlocks, leaseLifecycle string
		if err := rows.Scan(
			&t.ID, &t.Title, &t.Description, &t.Status, &t.Priority,
			&t.Owner, &t.AssignedTo, &rawTags, &rawDeps, &rawBlocks,
			&t.ParentTaskID, &t.Component, &t.LeaseExpiresAt, &t.LeaseGeneration,
			&t.IntentAnchor, &t.Revision, &t.CreatedAt, &t.UpdatedAt, &t.CompletedAt,
			&leaseLifecycle,
		); err != nil || strings.TrimSpace(t.ID) == "" {
			invalidRows = true
			continue
		}

		t.Priority = snapshot.NormalizePriority(t.Priority)
		t.CreatedAt = normalizeTimestamp(t.CreatedAt)
		t.UpdatedAt = normalizeTimestamp(t.UpdatedAt)
		t.CompletedAt = normalizeTimestamp(t.CompletedAt)
		t.LeaseExpiresAt = normalizeTimestamp(t.LeaseExpiresAt)

		if t.Owner == "" {
			if o, ok := ownerMap[t.ID]; ok {
				t.Owner = o
			}
		}
		if t.AssignedTo == "" && t.Owner != "" {
			t.AssignedTo = t.Owner
		}

		normStatus := snapshot.NormalizeTaskStatus(t.Status)
		if normStatus == "unknown" {
			invalidRows = true
		}
		activeLease := hasActiveLease(t.LeaseExpiresAt, now)
		if normStatus != "done" && normStatus != "closed" && normStatus != "unknown" {
			switch {
			case activeLease:
				t.LeaseState = "active"
			case t.LeaseExpiresAt != "":
				t.LeaseState = "stale"
			default:
				t.LeaseState = "none"
			}
			if normStatus == "open" && (activeLease || (strings.EqualFold(leaseLifecycle, "claimed") && t.LeaseExpiresAt == "")) {
				normStatus = "in_progress"
			}
		} else {
			t.LeaseState = "none"
		}
		t.Status = normStatus

		if rec, ok := verMap[t.ID]; ok {
			t.RecordedVerificationStatus = rec.recorded
			t.VerificationState = rec.state
		} else {
			t.VerificationState = "unverified"
		}

		if t.ParentTaskID != "" {
			rels = append(rels, snapshot.RelationEdge{
				ID:     "parent:" + t.ParentTaskID + ":" + t.ID,
				FromID: t.ParentTaskID,
				ToID:   t.ID,
				Kind:   "parent_of",
			})
		}

		t.Tags = mergeCSVAndSlice(rawTags, tagMap[t.ID])
		t.DependsOn = mergeCSVAndSlice(rawDeps, depMap[t.ID])
		t.Blocks = mergeCSVAndSlice(rawBlocks, blocksMap[t.ID])

		out = append(out, t)
	}
	if invalidRows {
		readErr = errors.Join(readErr, errors.New("one or more task records could not be fully decoded"))
	}
	if err := rows.Err(); err != nil {
		readErr = errors.Join(readErr, err)
	}
	if bounded {
		if readErr == nil {
			return out, rels, errTaskSampleBounded
		}
		readErr = errors.Join(readErr, errTaskSampleBounded)
	}
	return out, rels, readErr
}

func ClassifyEventTier(stream, eventType string) string {
	et := strings.ToLower(strings.TrimSpace(eventType))
	st := strings.ToLower(strings.TrimSpace(stream))

	switch et {
	case "todo.heartbeat", "agent.heartbeat", "task.lease_heartbeat", "task.lease.renewed", "todo.lease":
		return "heartbeat"
	}
	if strings.Contains(et, "heartbeat") {
		return "heartbeat"
	}

	if strings.HasSuffix(et, ".init") ||
		strings.HasPrefix(et, "effective_grant.") ||
		et == "policy.zone.get" ||
		et == "policy.trust.get" ||
		et == "todo.list" ||
		et == "todo.get" ||
		et == "federation.graph.export" ||
		et == "federation.index.build" ||
		et == "federation.find_by_source" ||
		(st == "broker" && (strings.HasSuffix(et, ".get") || strings.HasSuffix(et, ".list") || strings.HasSuffix(et, ".status"))) {
		return "system"
	}

	return "milestone"
}

func latestEventSequence(ctx context.Context, db sqliteQueries, cols map[string]bool) (int64, error) {
	var seq int64
	if !cols["seq"] {
		return seq, nil
	}
	err := db.QueryRowContext(ctx, `SELECT COALESCE((SELECT seq FROM events ORDER BY rowid DESC LIMIT 1), 0)`).Scan(&seq)
	return seq, err
}

type eventProjection struct {
	events            []snapshot.Event
	coverage          *snapshot.EventCoverage
	total             int
	latestSeq         int64
	activityBuckets   []int
	observedHeartbeat map[string]string
}

func readEvents(ctx context.Context, tx *sql.Tx, tables map[string]bool) (eventProjection, error) {
	if !tables["events"] {
		return eventProjection{}, nil
	}
	audit, err := auditEventTail(ctx, tx)
	if err != nil {
		return eventProjection{}, err
	}
	projection := eventProjection{
		coverage:          &audit.coverage,
		total:             audit.coverage.SampledRows,
		latestSeq:         audit.latestSeq,
		activityBuckets:   snapshot.ComputeActivityBuckets(audit.timestamps, 16),
		observedHeartbeat: make(map[string]string),
	}
	if audit.coverage.OlderRowsUnchecked {
		projection.total = eventCountProbeLimit
	}
	cols, err := tableColumns(ctx, tx, "events")
	if err != nil {
		return eventProjection{}, err
	}

	payload := fmt.Sprintf("CAST(substr(CAST(COALESCE(%s, '{}') AS BLOB), 1, %d) AS TEXT)",
		colOrDefault(cols, "payload", "'{}'"), maxEventPayloadBytes+1)
	evCols := fmt.Sprintf("%s, %s, %s, %s, %s, %s, %s, %s, %s",
		colOrDefault(cols, "event_id", "''"),
		colOrDefault(cols, "seq", "0"),
		colOrDefault(cols, "ts", "''"),
		colOrDefault(cols, "stream", "''"),
		colOrDefault(cols, "subject_kind", "''"),
		colOrDefault(cols, "subject_id", "''"),
		colOrDefault(cols, "event_type", "''"),
		colOrDefault(cols, "actor", "'decapod'"),
		payload,
	)

	invalidPayloadIDs := make(map[string]bool)
	scanRows := func(query string, limit int) ([]snapshot.Event, error) {
		rows, err := tx.QueryContext(ctx, query, limit)
		if err != nil {
			return nil, err
		}
		defer rows.Close()
		var list []snapshot.Event
		for rows.Next() {
			var ev snapshot.Event
			var subjKind, subjID, rawPayload string
			if err := rows.Scan(
				&ev.EventID, &ev.Seq, &ev.TS, &ev.Stream,
				&subjKind, &subjID, &ev.Kind, &ev.Actor, &rawPayload,
			); err != nil {
				return nil, err
			}
			if !audit.accepts(ev) {
				continue
			}
			ev.TS = normalizeTimestamp(ev.TS)
			ev.Tier = ClassifyEventTier(ev.Stream, ev.Kind)
			ev.Payload = parseBoundedPayload(rawPayload)
			if ev.Payload == nil {
				invalidPayloadIDs[ev.EventID] = true
				continue
			}
			if subjKind == "task" || subjKind == "todo" {
				ev.TaskID = subjID
			}
			if ev.TaskID == "" {
				if tid := firstString(ev.Payload, "task_id", "todo_id", "id"); strings.Contains(tid, "_") {
					ev.TaskID = tid
				}
			}
			if caller := firstString(ev.Payload, "caller_agent_id", "agent_id", "assigned_to"); caller != "" && (ev.Actor == "" || ev.Actor == "decapod") {
				ev.Actor = caller
			}
			if ev.Tier == "heartbeat" && ev.Actor != "" && ev.TS != "" {
				if prev, ok := projection.observedHeartbeat[ev.Actor]; !ok || ev.TS > prev {
					projection.observedHeartbeat[ev.Actor] = ev.TS
				}
			}
			ev.Summary = summarizeEvent(ev, subjKind, subjID)
			list = append(list, ev)
		}
		return list, rows.Err()
	}

	milestoneQuery := fmt.Sprintf(`
		SELECT %s FROM events
		WHERE rowid IN (
			SELECT rowid FROM (
				SELECT rowid, %s AS et FROM events ORDER BY rowid DESC LIMIT 25000
			)
			WHERE et NOT LIKE '%%.init'
			  AND et NOT LIKE 'effective_grant.%%'
			  AND et NOT IN (
				'policy.zone.get', 'policy.trust.get', 'todo.list', 'todo.get',
				'federation.graph.export', 'federation.index.build', 'federation.find_by_source'
			  )
			ORDER BY rowid DESC
			LIMIT ?
		)
		ORDER BY rowid DESC
	`, evCols, colOrDefault(cols, "event_type", "''"))

	milestones, err := scanRows(milestoneQuery, defaultMaxEvents)
	if err != nil {
		return eventProjection{}, err
	}

	diagQuery := fmt.Sprintf(`SELECT %s FROM events ORDER BY rowid DESC LIMIT ?`, evCols)
	diagEvents, err := scanRows(diagQuery, 30)
	if err != nil {
		return eventProjection{}, err
	}

	seenID := map[string]bool{}
	out := make([]snapshot.Event, 0, len(milestones)+len(diagEvents))
	for _, ev := range milestones {
		if !seenID[ev.EventID] {
			seenID[ev.EventID] = true
			out = append(out, ev)
		}
	}
	for _, ev := range diagEvents {
		if !seenID[ev.EventID] {
			seenID[ev.EventID] = true
			out = append(out, ev)
		}
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Seq != out[j].Seq {
			return out[i].Seq > out[j].Seq
		}
		return out[i].TS > out[j].TS
	})
	projection.events = out
	projection.coverage.InvalidPayloads = len(invalidPayloadIDs)
	return projection, nil
}

func readAgents(ctx context.Context, db sqliteQueries, tables map[string]bool, now time.Time, tasks []snapshot.Task, workspaces []snapshot.Workspace, observedHeartbeat map[string]string) ([]snapshot.Agent, error) {
	activeTaskByAgent := map[string]snapshot.Task{}
	for _, t := range tasks {
		aid := t.AssignedTo
		if aid == "" {
			aid = t.Owner
		}
		if aid == "" {
			continue
		}
		if t.Status == "in_progress" || t.Status == "blocked" || hasActiveLease(t.LeaseExpiresAt, now) {
			if _, exists := activeTaskByAgent[aid]; !exists {
				activeTaskByAgent[aid] = t
			}
		}
	}

	matchingBindings := make(map[string]snapshot.Workspace)
	for _, workspace := range workspaces {
		if workspace.CustodyState == "matching_lease" {
			matchingBindings[workspace.TaskID] = workspace
		}
	}
	observedBranch := func(taskID, agentID string) string {
		if workspace := matchingBindings[taskID]; workspace.Owner == agentID {
			return workspace.Branch
		}
		return ""
	}

	byID := map[string]snapshot.Agent{}
	if tables["agents"] {
		rows, err := db.QueryContext(ctx, `
			SELECT
				COALESCE(agent_id, ''),
				COALESCE(trust_level, 'basic'),
				COALESCE(last_seen, ''),
				COALESCE(status, 'active'),
				COALESCE(updated_at, '')
			FROM agents
			ORDER BY updated_at DESC
			LIMIT ?
		`, defaultMaxAgents)
		if err != nil {
			return nil, err
		}
		defer rows.Close()
		for rows.Next() {
			var aid, trust, lastSeen, rawStatus, updatedAt string
			if err := rows.Scan(&aid, &trust, &lastSeen, &rawStatus, &updatedAt); err != nil {
				return nil, err
			}
			if strings.TrimSpace(aid) == "" {
				continue
			}
			seen := normalizeTimestamp(lastSeen)
			if seen == "" {
				seen = normalizeTimestamp(updatedAt)
			}
			if hb, ok := observedHeartbeat[aid]; ok && hb > seen {
				seen = hb
			}
			a := snapshot.Agent{
				AgentID:    aid,
				TrustLevel: trust,
				LastSeenAt: seen,
				Status:     computeAgentPresence(rawStatus, seen, "", now),
			}
			if t, ok := activeTaskByAgent[aid]; ok {
				a.WorkspaceBranch = observedBranch(t.ID, aid)
				a.CurrentTaskID = t.ID
				a.CurrentTaskTitle = t.Title
				a.LeaseExpiresAt = t.LeaseExpiresAt
				a.Status = computeAgentPresence(rawStatus, seen, t.LeaseExpiresAt, now)
			}
			byID[aid] = a
		}
		if err := rows.Err(); err != nil {
			return nil, err
		}
	}

	for aid, t := range activeTaskByAgent {
		if _, exists := byID[aid]; !exists {
			byID[aid] = snapshot.Agent{
				AgentID:          aid,
				Status:           computeAgentPresence("active", t.UpdatedAt, t.LeaseExpiresAt, now),
				CurrentTaskID:    t.ID,
				CurrentTaskTitle: t.Title,
				WorkspaceBranch:  observedBranch(t.ID, aid),
				LastSeenAt:       t.UpdatedAt,
				LeaseExpiresAt:   t.LeaseExpiresAt,
			}
		}
	}

	out := make([]snapshot.Agent, 0, len(byID))
	for _, a := range byID {
		out = append(out, a)
	}
	statusRank := func(st string) int {
		switch st {
		case "active":
			return 0
		case "idle":
			return 1
		default:
			return 2
		}
	}
	sort.Slice(out, func(i, j int) bool {
		ri, rj := statusRank(out[i].Status), statusRank(out[j].Status)
		if ri != rj {
			return ri < rj
		}
		if out[i].LastSeenAt != out[j].LastSeenAt {
			return out[i].LastSeenAt > out[j].LastSeenAt
		}
		return out[i].AgentID < out[j].AgentID
	})
	return out, nil
}

func readProofs(ctx context.Context, db sqliteQueries, tables map[string]bool, obsCtx proofObservationContext) ([]snapshot.Proof, error) {
	var out []snapshot.Proof
	var readErr error
	readBounded := func(table, query string, maxRows int, scan func(*sql.Rows) error) {
		if !tables[table] {
			return
		}
		rows, err := db.QueryContext(ctx, query, maxRows+1)
		if err != nil {
			readErr = errors.Join(readErr, fmt.Errorf("%s: %w", table, err))
			return
		}
		defer rows.Close()
		var scanErr error
		count := 0
		for rows.Next() {
			count++
			if count > maxRows {
				readErr = errors.Join(readErr, fmt.Errorf("%s: rows exceed observation limit %d", table, maxRows))
				break
			}
			if err := scan(rows); err != nil {
				scanErr = errors.Join(scanErr, err)
			}
		}
		if err := errors.Join(scanErr, rows.Err()); err != nil {
			readErr = errors.Join(readErr, fmt.Errorf("%s: %w", table, err))
		}
	}

	type healthCacheEntry struct {
		state     string
		updatedAt string
	}
	healthByClaim := map[string]healthCacheEntry{}
	if tables["health_cache"] {
		hcCols, err := tableColumns(ctx, db, "health_cache")
		if err != nil {
			readErr = errors.Join(readErr, fmt.Errorf("health_cache: %w", err))
		} else {
			hcQuery := fmt.Sprintf(`SELECT claim_id, COALESCE(computed_state, ''), %s FROM health_cache LIMIT ?`,
				colOrDefault(hcCols, "updated_at", "''"))
			readBounded("health_cache", hcQuery, 500, func(rows *sql.Rows) error {
				var cid, state, updatedAt string
				if err := rows.Scan(&cid, &state, &updatedAt); err != nil {
					return err
				}
				healthByClaim[cid] = healthCacheEntry{
					state:     strings.TrimSpace(state),
					updatedAt: normalizeTimestamp(updatedAt),
				}
				return nil
			})
		}
	}

	type claimProofSummary struct {
		hasPass      bool
		hasFail      bool
		latestTS     string
		latestResult string
		proofIndices []int
	}
	claimProofs := map[string]*claimProofSummary{}

	if tables["proof_events"] {
		columns, err := tableColumns(ctx, db, "proof_events")
		if err != nil {
			readErr = errors.Join(readErr, fmt.Errorf("proof_events: %w", err))
		} else {
			candExpr := firstCandidateCol(columns)
			treeExpr := colOrDefault(columns, "tree_sha", "''")
			baseExpr := colOrDefault(columns, "base_sha", "''")
			receiptExpr := colOrDefault(columns, "receipt_id", "''")
			query := fmt.Sprintf(`
				SELECT
					event_id, claim_id, COALESCE(ts, ''), COALESCE(surface, ''), COALESCE(result, ''),
					%s, %s, %s, %s, %s,
					%s, %s, %s, %s, %s,
					%s, %s
				FROM proof_events ORDER BY ts DESC LIMIT ?
			`,
				candExpr,
				treeExpr,
				baseExpr,
				receiptExpr,
				colOrDefault(columns, "policy_revision", "''"),
				colOrDefault(columns, "intent_revision", "''"),
				colOrDefault(columns, "obligation_revision", "''"),
				colOrDefault(columns, "custody_grant_id", "''"),
				colOrDefault(columns, "custody_state", "''"),
				colOrDefault(columns, "repo_scope", "''"),
				colOrDefault(columns, "acceptance_state", "''"),
				colOrDefault(columns, "publication_state", "''"),
			)
			readBounded("proof_events", query, 150, func(rows *sql.Rows) error {
				var id, claimID, ts, surface, result, candSHA string
				var treeSHA, baseSHA, receiptID, policyRev, intentRev, obligRev string
				var grantID, custodyState, repoScope, accState, pubState string
				if err := rows.Scan(
					&id, &claimID, &ts, &surface, &result,
					&candSHA, &treeSHA, &baseSHA, &receiptID, &policyRev,
					&intentRev, &obligRev, &grantID, &custodyState, &repoScope,
					&accState, &pubState,
				); err != nil {
					return err
				}
				normTS := normalizeTimestamp(ts)
				p := snapshot.NormalizeProofRecord(snapshot.Proof{
					ID:                 id,
					Kind:               "proof_event",
					RecordedStatus:     truncate(strings.TrimSpace(result), 64),
					CandidateSHA:       strings.TrimSpace(candSHA),
					ObservationHeadSHA: obsCtx.HeadCommit,
					TreeSHA:            strings.TrimSpace(treeSHA),
					BaseSHA:            strings.TrimSpace(baseSHA),
					PolicyRevision:     strings.TrimSpace(policyRev),
					IntentRevision:     strings.TrimSpace(intentRev),
					ObligationRevision: strings.TrimSpace(obligRev),
					CustodyGrantID:     strings.TrimSpace(grantID),
					CustodyState:       strings.TrimSpace(custodyState),
					RepoScope:          strings.TrimSpace(repoScope),
					ReceiptID:          strings.TrimSpace(receiptID),
					ReceiptSource:      "sqlite:proof_events/" + id,
					Producer:           surface,
					Environment:        surface,
					CoverageScope:      claimID,
					AcceptanceState:    strings.TrimSpace(accState),
					PublicationState:   strings.TrimSpace(pubState),
					CanonicalSource:    "sqlite:proof_events",
					TargetRef:          claimID,
					Summary:            fmt.Sprintf("%s (%s)", surface, result),
					RecordedAt:         normTS,
					ObservedAt:         obsCtx.ObservedAt,
					AssuranceClass:     surface,
				}, obsCtx.HeadCommit, obsCtx.HeadTreeSHA, obsCtx.Gov.BaseSHA, obsCtx.Gov.PolicyRevision, obsCtx.RepoScope)
				idx := len(out)
				out = append(out, p)

				if claimID != "" {
					st := claimProofs[claimID]
					if st == nil {
						st = &claimProofSummary{}
						claimProofs[claimID] = st
					}
					st.proofIndices = append(st.proofIndices, idx)
					if normTS >= st.latestTS {
						st.latestTS = normTS
						st.latestResult = result
					}
					if isPassingVerificationStatus(result) {
						st.hasPass = true
					} else if isFailedVerificationStatus(result) {
						st.hasFail = true
					}
				}
				return nil
			})
		}
	}

	for _, st := range claimProofs {
		if st.hasPass && st.hasFail {
			for _, idx := range st.proofIndices {
				out[idx].Status = "contradictory"
				out[idx].Applicability = "contradictory"
				out[idx].CandidateApplicability = "contradictory"
				out[idx].Disposition = "contradictory"
				out[idx].CanonicalBound = false
			}
		}
	}

	if tables["claims"] {
		claimCols, err := tableColumns(ctx, db, "claims")
		if err != nil {
			readErr = errors.Join(readErr, fmt.Errorf("claims: %w", err))
		} else {
			claimQuery := fmt.Sprintf(`
				SELECT id, %s, %s, %s, %s
				FROM claims ORDER BY %s LIMIT ?
			`,
				colOrDefault(claimCols, "subject", "''"),
				colOrDefault(claimCols, "kind", "''"),
				colOrDefault(claimCols, "provenance", "''"),
				colOrDefault(claimCols, "created_at", "''"),
				func() string {
					if claimCols["created_at"] {
						return "created_at DESC"
					}
					return "rowid DESC"
				}(),
			)
			readBounded("claims", claimQuery, 150, func(rows *sql.Rows) error {
				var id, subject, kind, provenance, ts string
				if err := rows.Scan(&id, &subject, &kind, &provenance, &ts); err != nil {
					return err
				}
				hc := healthByClaim[id]
				app := "claim_only"
				disp := "claim_only"
				status := "unverified"
				if hc.state != "" {
					app = "health_cache_only"
					disp = "health_cache_only"
					if st, ok := claimProofs[id]; ok {
						disagrees := (isPassingVerificationStatus(hc.state) && isFailedVerificationStatus(st.latestResult)) ||
							(isFailedVerificationStatus(hc.state) && isPassingVerificationStatus(st.latestResult))
						staleTime := st.latestTS != "" && hc.updatedAt != "" && hc.updatedAt < st.latestTS
						if disagrees || (st.hasPass && st.hasFail) {
							disp = "contradictory"
							status = "contradictory"
						} else if staleTime {
							disp = "stale"
							status = "stale"
						}
					}
				}
				p := snapshot.NormalizeProofRecord(snapshot.Proof{
					ID:                     "claim:" + id,
					Kind:                   "claim",
					Status:                 status,
					RecordedStatus:         truncate(hc.state, 64),
					ObservationHeadSHA:     obsCtx.HeadCommit,
					CandidateApplicability: "unknown",
					Applicability:          app,
					Disposition:            disp,
					CanonicalSource:        "sqlite:claims",
					ReceiptSource:          "sqlite:claims/" + id,
					CoverageScope:          provenance,
					HealthCacheState:       strings.TrimSpace(hc.state),
					CanonicalBound:         false,
					TargetRef:              provenance,
					Summary:                subject,
					RecordedAt:             normalizeTimestamp(ts),
					ObservedAt:             obsCtx.ObservedAt,
					AssuranceClass:         kind,
				}, obsCtx.HeadCommit, obsCtx.HeadTreeSHA, obsCtx.Gov.BaseSHA, obsCtx.Gov.PolicyRevision, obsCtx.RepoScope)
				out = append(out, p)
				return nil
			})
		}
	}

	if tables["task_verification"] {
		columns, err := tableColumns(ctx, db, "task_verification")
		if err != nil {
			readErr = errors.Join(readErr, fmt.Errorf("task_verification: %w", err))
		} else {
			timestamp := colOrDefault(columns, "last_verified_at", colOrDefault(columns, "updated_at", "''"))
			candExpr := firstCandidateCol(columns)
			artExpr := colOrDefault(columns, "verification_artifacts", "'[]'")
			query := fmt.Sprintf(`
				SELECT
					todo_id, COALESCE(last_verified_status, ''), %s AS recorded_at, %s,
					%s, %s, %s, %s, %s,
					%s, %s, %s, %s, %s,
					%s
				FROM task_verification
				ORDER BY recorded_at DESC, todo_id LIMIT ?
			`,
				timestamp,
				colOrDefault(columns, "last_verified_notes", "''"),
				candExpr,
				artExpr,
				colOrDefault(columns, "tree_sha", "''"),
				colOrDefault(columns, "base_sha", "''"),
				colOrDefault(columns, "receipt_id", "''"),
				colOrDefault(columns, "policy_revision", "''"),
				colOrDefault(columns, "intent_revision", "''"),
				colOrDefault(columns, "obligation_revision", "''"),
				colOrDefault(columns, "repo_scope", "''"),
				colOrDefault(columns, "custody_grant_id", "''"),
				colOrDefault(columns, "custody_state", "''"),
			)
			readBounded("task_verification", query, 150, func(rows *sql.Rows) error {
				var tid, status, ts, notes, candSHA, artifactsRaw string
				var treeSHA, baseSHA, receiptID, policyRev, intentRev, obligRev, repoScope, grantID, custodyState string
				if err := rows.Scan(
					&tid, &status, &ts, &notes,
					&candSHA, &artifactsRaw, &treeSHA, &baseSHA, &receiptID,
					&policyRev, &intentRev, &obligRev, &repoScope, &grantID,
					&custodyState,
				); err != nil {
					return err
				}
				constMeta := parseVerificationArtifactMetadata(artifactsRaw)
				if strings.TrimSpace(candSHA) == "" {
					candSHA = constMeta.CandidateSHA
				}
				summary := strings.TrimSpace(notes)
				if summary == "" {
					summary = "Task verification record for " + tid
				}
				meta := parseVerificationArtifactMeta(artifactsRaw)
				if strings.TrimSpace(candSHA) != "" {
					meta.CandidateSHA = strings.TrimSpace(candSHA)
				}
				if strings.TrimSpace(treeSHA) != "" {
					meta.TreeSHA = strings.TrimSpace(treeSHA)
				} else if meta.TreeSHA == "" {
					meta.TreeSHA = constMeta.TreeSHA
				}
				if strings.TrimSpace(baseSHA) != "" {
					meta.BaseSHA = strings.TrimSpace(baseSHA)
				} else if meta.BaseSHA == "" {
					meta.BaseSHA = constMeta.BaseSHA
				}
				if strings.TrimSpace(receiptID) != "" {
					meta.ReceiptID = strings.TrimSpace(receiptID)
				} else if meta.ReceiptID == "" {
					meta.ReceiptID = constMeta.ReceiptID
				}
				if strings.TrimSpace(policyRev) != "" {
					meta.PolicyRevision = strings.TrimSpace(policyRev)
				} else if meta.PolicyRevision == "" {
					meta.PolicyRevision = constMeta.PolicyRevision
				}
				if strings.TrimSpace(intentRev) != "" {
					meta.IntentRevision = strings.TrimSpace(intentRev)
				}
				if strings.TrimSpace(obligRev) != "" {
					meta.ObligationRevision = strings.TrimSpace(obligRev)
				}
				if strings.TrimSpace(repoScope) != "" {
					meta.RepoScope = strings.TrimSpace(repoScope)
				}
				if strings.TrimSpace(grantID) != "" {
					meta.CustodyGrantID = strings.TrimSpace(grantID)
				}
				if strings.TrimSpace(custodyState) != "" {
					meta.CustodyState = strings.TrimSpace(custodyState)
				}
				if meta.TaskRevision == nil && constMeta.TaskRevision != nil {
					meta.TaskRevision = constMeta.TaskRevision
				}
				if meta.LeaseGeneration == nil && constMeta.LeaseGeneration != nil {
					meta.LeaseGeneration = constMeta.LeaseGeneration
				}
				_, proof := evaluateTaskVerificationProof(tid, status, normalizeTimestamp(ts), truncate(summary, 220), meta, obsCtx)
				proof.ReceiptSource = "sqlite:task_verification/" + tid
				if constMeta.Producer != "" {
					proof.Producer = constMeta.Producer
				}
				if constMeta.Environment != "" {
					proof.Environment = constMeta.Environment
				}
				if constMeta.CoverageScope != "" {
					proof.CoverageScope = constMeta.CoverageScope
				}
				out = append(out, proof)
				return nil
			})
		}
	}

	if tables["approvals"] {
		appCols, err := tableColumns(ctx, db, "approvals")
		if err != nil {
			readErr = errors.Join(readErr, fmt.Errorf("approvals: %w", err))
		} else {
			appQuery := fmt.Sprintf(`
				SELECT approval_id, action_fingerprint, actor, COALESCE(ts, ''), COALESCE(scope, ''), %s
				FROM approvals ORDER BY ts DESC LIMIT ?
			`, colOrDefault(appCols, "expires_at", "''"))
			readBounded("approvals", appQuery, 100, func(rows *sql.Rows) error {
				var id, fingerprint, actor, ts, scope, expiresRaw string
				if err := rows.Scan(&id, &fingerprint, &actor, &ts, &scope, &expiresRaw); err != nil {
					return err
				}
				status := "unverified"
				custodyState := "active"
				acceptance := "accepted"
				if _, revoked := obsCtx.RevokedApprovals[id]; revoked {
					status = "denied"
					custodyState = "revoked"
					acceptance = "rejected"
				} else if expTS := normalizeTimestamp(expiresRaw); expTS != "" {
					if parsed, err := time.Parse(time.RFC3339, expTS); err == nil && !parsed.After(obsCtx.Now) {
						status = "stale"
						custodyState = "expired"
						acceptance = "rejected"
					}
				}
				p := snapshot.NormalizeProofRecord(snapshot.Proof{
					ID:                     "approval:" + id,
					Kind:                   "approval",
					Status:                 status,
					RecordedStatus:         "approved",
					ObservationHeadSHA:     obsCtx.HeadCommit,
					CandidateApplicability: "unknown",
					Applicability:          "approval_only",
					Disposition:            "approval_only",
					CustodyGrantID:         id,
					CustodyState:           custodyState,
					AcceptanceState:        acceptance,
					PublicationState:       "not_published",
					CanonicalSource:        "sqlite:approvals",
					ReceiptSource:          "sqlite:approvals/" + id,
					Producer:               actor,
					CoverageScope:          scope,
					CanonicalBound:         false,
					TargetRef:              scope,
					Summary:                fmt.Sprintf("Approved by %s (%s)", actor, truncate(fingerprint, 48)),
					RecordedAt:             normalizeTimestamp(ts),
					ObservedAt:             obsCtx.ObservedAt,
					AssuranceClass:         "human_approval",
				}, obsCtx.HeadCommit, obsCtx.HeadTreeSHA, obsCtx.Gov.BaseSHA, obsCtx.Gov.PolicyRevision, obsCtx.RepoScope)
				out = append(out, p)
				return nil
			})
		}
	}

	return out, readErr
}

func observedRequiredProofs(raw string) *[]string {
	var refs []string
	if len(raw) > 32768 || json.Unmarshal([]byte(raw), &refs) != nil || refs == nil || len(refs) > 150 {
		return nil
	}
	for _, ref := range refs {
		if strings.TrimSpace(ref) == "" || len(ref) > 512 {
			return nil
		}
	}
	return &refs
}

func readKnowledgeAndOrgGraph(ctx context.Context, db sqliteQueries, tables map[string]bool) ([]snapshot.KnowledgeItem, []snapshot.RelationEdge, error) {
	var items []snapshot.KnowledgeItem
	var rels []snapshot.RelationEdge
	var readErr error
	read := func(table, query string, scan func(*sql.Rows) error, args ...any) {
		if tables[table] {
			if err := scanSQLiteRows(ctx, db, query, scan, args...); err != nil {
				readErr = errors.Join(readErr, fmt.Errorf("%s: %w", table, err))
			}
		}
	}

	read("knowledge", `
		SELECT id, COALESCE(title,''), COALESCE(content,''), COALESCE(provenance,''), COALESCE(status,'active'), COALESCE(updated_at, created_at, '')
		FROM knowledge
		ORDER BY created_at DESC
		LIMIT 150
	`, func(rows *sql.Rows) error {
		var k snapshot.KnowledgeItem
		if err := rows.Scan(&k.ID, &k.Title, &k.Content, &k.Provenance, &k.Status, &k.UpdatedAt); err != nil {
			return err
		}
		k.Kind = "knowledge"
		k.UpdatedAt = normalizeTimestamp(k.UpdatedAt)
		items = append(items, k)
		return nil
	})

	read("decisions", `
		SELECT id, COALESCE(question_text,''), COALESCE(chosen_label,''), COALESCE(rationale,''), COALESCE(actor,'decapod'), COALESCE(created_at,'')
		FROM decisions
		ORDER BY created_at DESC
		LIMIT 150
	`, func(rows *sql.Rows) error {
		var id, q, label, rationale, actor, ts string
		if err := rows.Scan(&id, &q, &label, &rationale, &actor, &ts); err != nil {
			return err
		}
		content := label
		if strings.TrimSpace(rationale) != "" {
			content = label + " — " + rationale
		}
		items = append(items, snapshot.KnowledgeItem{
			ID:         id,
			Kind:       "decision",
			Title:      q,
			Content:    content,
			Provenance: "actor:" + actor,
			Status:     "accepted",
			UpdatedAt:  normalizeTimestamp(ts),
		})
		return nil
	})

	read("obligations", `
		SELECT id, COALESCE(intent_ref,''), COALESCE(risk_tier,''),
		       CASE WHEN length(required_proofs) <= 32768 THEN required_proofs ELSE '' END,
		       COALESCE(status,''), COALESCE(updated_at, created_at, '')
		FROM obligations
		ORDER BY updated_at DESC, id
		LIMIT 150
	`, func(rows *sql.Rows) error {
		var id, intentRef, riskTier, reqProofs, status, ts string
		if err := rows.Scan(&id, &intentRef, &riskTier, &reqProofs, &status, &ts); err != nil {
			return err
		}
		refs := observedRequiredProofs(reqProofs)
		content := "Required proof references unavailable"
		if refs != nil {
			content = "Required proofs: " + reqProofs
		}
		items = append(items, snapshot.KnowledgeItem{
			ID:             id,
			Kind:           "obligation",
			Title:          fmt.Sprintf("[%s] %s", riskTier, intentRef),
			Content:        content,
			Provenance:     intentRef,
			Status:         status,
			UpdatedAt:      normalizeTimestamp(ts),
			RequiredProofs: refs,
		})
		return nil
	})

	read("obligation_edges", `SELECT edge_id, from_id, to_id, COALESCE(kind,'depends_on')
		FROM obligation_edges ORDER BY from_id, to_id, edge_id LIMIT 500`, func(rows *sql.Rows) error {
		var id, fromID, toID, kind string
		if err := rows.Scan(&id, &fromID, &toID, &kind); err != nil {
			return err
		}
		rels = append(rels, snapshot.RelationEdge{ID: "obledge:" + id, FromID: fromID, ToID: toID, Kind: kind})
		return nil
	})

	read("risk_zones", `
		SELECT id, COALESCE(zone_name,''), COALESCE(description,''), COALESCE(required_trust_level,'basic'), COALESCE(requires_approval,0), COALESCE(created_at,'')
		FROM risk_zones
		ORDER BY zone_name ASC
		LIMIT 100
	`, func(rows *sql.Rows) error {
		var id, name, desc, trust string
		var reqApp bool
		var ts string
		if err := rows.Scan(&id, &name, &desc, &trust, &reqApp, &ts); err != nil {
			return err
		}
		items = append(items, snapshot.KnowledgeItem{
			ID:         id,
			Kind:       "risk_zone",
			Title:      name,
			Content:    fmt.Sprintf("%s (trust=%s, approval_required=%t)", desc, trust, reqApp),
			Provenance: "risk_zone:" + name,
			Status:     trust,
			UpdatedAt:  normalizeTimestamp(ts),
		})
		return nil
	})

	read("nodes", `
		SELECT id, COALESCE(node_type,'knowledge'), COALESCE(title,''), COALESCE(body,''), COALESCE(actor,'decapod'), COALESCE(status,'active'), COALESCE(updated_at, created_at, '')
		FROM nodes
		ORDER BY updated_at DESC
		LIMIT ?
	`, func(rows *sql.Rows) error {
		var id, ntype, title, body, actor, status, ts string
		if err := rows.Scan(&id, &ntype, &title, &body, &actor, &status, &ts); err != nil {
			return err
		}
		kind := "knowledge"
		switch strings.ToLower(strings.TrimSpace(ntype)) {
		case "commitment":
			kind = "commitment"
		case "decision":
			kind = "decision"
		case "observation":
			kind = "observation"
		case "obligation":
			kind = "obligation"
		case "risk", "risk_zone":
			kind = "risk_zone"
		}
		items = append(items, snapshot.KnowledgeItem{
			ID:         id,
			Kind:       kind,
			Title:      title,
			Content:    truncate(body, 600),
			Provenance: fmt.Sprintf("node:%s/%s", ntype, actor),
			Status:     status,
			UpdatedAt:  normalizeTimestamp(ts),
		})
		return nil
	}, defaultMaxNodes)

	read("node_edges", `SELECT id, source_id, target_id, COALESCE(edge_type,'relates_to') FROM node_edges LIMIT 500`, func(rows *sql.Rows) error {
		var id, src, dst, kind string
		if err := rows.Scan(&id, &src, &dst, &kind); err != nil {
			return err
		}
		rels = append(rels, snapshot.RelationEdge{ID: "nedge:" + id, FromID: src, ToID: dst, Kind: kind})
		return nil
	})

	read("reflexes", `
		SELECT id, COALESCE(name,''), COALESCE(description,''), COALESCE(trigger_type,''), COALESCE(status,'active'), COALESCE(updated_at, created_at, '')
		FROM reflexes
		ORDER BY name ASC
		LIMIT 100
	`, func(rows *sql.Rows) error {
		var id, name, desc, trig, status, ts string
		if err := rows.Scan(&id, &name, &desc, &trig, &status, &ts); err != nil {
			return err
		}
		items = append(items, snapshot.KnowledgeItem{
			ID:         "reflex:" + id,
			Kind:       "reflex",
			Title:      name,
			Content:    fmt.Sprintf("Trigger: %s — %s", trig, desc),
			Provenance: "reflex:" + trig,
			Status:     status,
			UpdatedAt:  normalizeTimestamp(ts),
		})
		return nil
	})

	read("summaries", `
		SELECT summary_hash, COALESCE(scope,'repo'), COALESCE(summary_text,''), COALESCE(ts,'')
		FROM summaries
		ORDER BY ts DESC
		LIMIT 50
	`, func(rows *sql.Rows) error {
		var hash, scope, text, ts string
		if err := rows.Scan(&hash, &scope, &text, &ts); err != nil {
			return err
		}
		items = append(items, snapshot.KnowledgeItem{
			ID:         "summary:" + truncate(hash, 16),
			Kind:       "summary",
			Title:      "Context Summary (" + scope + ")",
			Content:    truncate(text, 600),
			Provenance: "summary:" + truncate(hash, 16),
			Status:     "recorded",
			UpdatedAt:  normalizeTimestamp(ts),
		})
		return nil
	})

	return items, rels, readErr
}

func detectRepoName(repoRoot string) string {
	name, _, _ := detectRepoIdentity(repoRoot)
	return name
}

func detectRepoIdentity(repoRoot string) (name string, canonicalKey string, proven bool) {
	if raw := localgit.ReadCheckoutConfig(repoRoot); raw != nil {
		for _, line := range strings.Split(string(raw), "\n") {
			trimmed := strings.TrimSpace(line)
			if strings.HasPrefix(trimmed, "url = ") {
				u := strings.TrimSpace(strings.TrimPrefix(trimmed, "url = "))
				u = strings.TrimSuffix(u, ".git")
				if idx := strings.LastIndex(u, ":"); idx != -1 && strings.HasPrefix(u, "git@") {
					host := strings.TrimPrefix(u[:idx], "git@")
					repoPath := strings.TrimPrefix(u[idx+1:], "/")
					if repoPath != "" {
						key := strings.ToLower(strings.TrimSpace(repoPath))
						if host != "" {
							key = strings.ToLower(strings.TrimSpace(host)) + "/" + key
						}
						return repoPath, key, true
					}
				}
				if parsed, err := url.Parse(u); err == nil && parsed.Path != "" {
					repoPath := strings.TrimPrefix(parsed.Path, "/")
					if repoPath != "" {
						key := strings.ToLower(strings.TrimSpace(repoPath))
						if parsed.Host != "" {
							key = strings.ToLower(strings.TrimSpace(parsed.Host)) + "/" + key
						}
						return repoPath, key, true
					}
				}
			}
		}
	}
	base := filepath.Base(repoRoot)
	if base == "" || base == "." || base == string(filepath.Separator) {
		return "local-repo", "", false
	}
	return base, "", false
}

func checkoutPathHint(repoRoot string) string {
	cleaned := filepath.Clean(repoRoot)
	if resolved, err := filepath.EvalSymlinks(cleaned); err == nil && resolved != "" {
		cleaned = resolved
	}
	base := filepath.Base(cleaned)
	parent := filepath.Base(filepath.Dir(cleaned))
	if parent != "" && parent != "." && parent != string(filepath.Separator) && parent != base {
		return parent + "/" + base
	}
	return base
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

func hasActiveLease(leaseRFC3339 string, now time.Time) bool {
	if leaseRFC3339 == "" {
		return false
	}
	t, err := time.Parse(time.RFC3339, leaseRFC3339)
	if err != nil {
		return false
	}
	return t.After(now)
}

func computeAgentPresence(rawStatus, lastSeen, leaseExpires string, now time.Time) string {
	if hasActiveLease(leaseExpires, now) {
		return "active"
	}
	if lastSeen != "" {
		if t, err := time.Parse(time.RFC3339, lastSeen); err == nil {
			age := now.Sub(t)
			if age < 0 {
				age = 0
			}
			if age <= idleThreshold {
				return "active"
			}
			if age <= staleThreshold {
				return "idle"
			}
			return "stale"
		}
	}
	switch strings.ToLower(strings.TrimSpace(rawStatus)) {
	case "active":
		return "idle"
	default:
		return "stale"
	}
}

func parseBoundedPayload(raw string) map[string]any {
	out := map[string]any{}
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" || len(raw) > maxEventPayloadBytes {
		return out
	}
	if err := json.Unmarshal([]byte(trimmed), &out); err != nil {
		return nil
	}
	if out == nil {
		return map[string]any{}
	}
	return out
}

func summarizeEvent(ev snapshot.Event, subjKind, subjID string) string {
	if msg := firstString(ev.Payload, "summary", "message", "title", "reason"); msg != "" {
		return truncate(msg, 220)
	}
	label := ev.Kind
	if label == "" {
		label = ev.Stream + ".event"
	}
	if subjID != "" {
		return fmt.Sprintf("%s on %s %s", label, subjKind, subjID)
	}
	if ev.TaskID != "" {
		return fmt.Sprintf("%s (%s)", label, ev.TaskID)
	}
	return label
}

func firstString(m map[string]any, keys ...string) string {
	for _, k := range keys {
		if v, ok := m[k]; ok {
			if s, ok := v.(string); ok && strings.TrimSpace(s) != "" {
				return strings.TrimSpace(s)
			}
		}
	}
	return ""
}

func mergeCSVAndSlice(csv string, extra []string) []string {
	out := []string{}
	for _, part := range strings.Split(csv, ",") {
		p := strings.TrimSpace(part)
		if p != "" {
			out = appendUnique(out, p)
		}
	}
	for _, e := range extra {
		p := strings.TrimSpace(e)
		if p != "" {
			out = appendUnique(out, p)
		}
	}
	return out
}

func appendUnique(slice []string, item string) []string {
	for _, existing := range slice {
		if existing == item {
			return slice
		}
	}
	return append(slice, item)
}

func truncate(s string, maxLen int) string {
	if len(s) <= maxLen {
		return s
	}
	return s[:maxLen-1] + "…"
}
