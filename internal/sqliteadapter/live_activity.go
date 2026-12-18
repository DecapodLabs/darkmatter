package sqliteadapter

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/DecapodLabs/darkmatter/internal/localgit"
	"github.com/DecapodLabs/darkmatter/internal/snapshot"
)

const (
	defaultMaxActivityEvents   = 600
	defaultMaxActivityReceipts = 250
)

func (r *Reader) ReadLiveActivity(ctx context.Context, query snapshot.ActivityQuery) (snapshot.LiveActivityResponse, error) {
	branch, headCommit := localgit.ReadHead(r.RepoRoot)
	headTreeSHA := localgit.ReadCommitTree(r.RepoRoot, headCommit)
	checkoutID := canonicalCheckoutID(r.RepoRoot)
	repoName := detectRepoName(r.RepoRoot)
	headSHA := headCommit[:min(len(headCommit), 12)]

	disconnected := func(state snapshot.LocalSourceState, notice string, err error) (snapshot.LiveActivityResponse, error) {
		snap := snapshot.DisconnectedSnapshot(repoName, notice)
		snap.Source.LocalState = state
		snap.Source.CheckoutID = checkoutID
		snap.Source.Branch = branch
		snap.Source.HeadSHA = headSHA
		snap.Source.HeadCommit = headCommit
		resp, buildErr := snapshot.BuildLiveActivityFromSnapshot(snap, query)
		if buildErr != nil {
			return snapshot.LiveActivityResponse{}, buildErr
		}
		return resp, err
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
		return disconnected(state, notices[state], err)
	}

	db, err := openReadOnlySQLite(path)
	if err != nil {
		return disconnected(snapshot.LocalSourceStoreUnreadable, "Failed to open the local Decapod store in read-only mode.", err)
	}
	defer db.Close()

	read, err := beginSQLiteObservation(ctx, db)
	if err != nil {
		return disconnected(snapshot.LocalSourceStoreUnreadable, "Unable to start a read-only SQLite observation.", err)
	}
	defer read.close()
	tx := read.tx

	tables, err := listObservationTables(ctx, tx)
	if err != nil {
		return disconnected(snapshot.LocalSourceStoreUnreadable, "Unable to read the local Decapod store schema.", err)
	}
	hasRequestDedupe, err := tableExists(ctx, tx, "request_dedupe")
	if err != nil {
		return disconnected(snapshot.LocalSourceStoreUnreadable, "Unable to inspect action ledger table availability.", err)
	}
	if len(tables) == 0 && !hasRequestDedupe {
		return disconnected(snapshot.LocalSourceStoreUnsupported, "The local SQLite store contains no supported observation tables.", nil)
	}

	now := query.Now.UTC()
	if !query.FreezeAt.IsZero() {
		now = query.FreezeAt.UTC()
	} else if now.IsZero() {
		now = time.Now().UTC()
	}

	src := snapshot.Source{
		Mode:       "local_sqlite",
		Repository: repoName,
		CheckoutID: checkoutID,
		Branch:     branch,
		HeadSHA:    headSHA,
		HeadCommit: headCommit,
		Freshness:  "live",
		ReadOnly:   true,
		LocalState: snapshot.LocalSourceReady,
	}

	var degraded []string

	tasks, _, taskErr := readTasks(ctx, tx, tables, nil)
	if taskErr != nil && !errors.Is(taskErr, errTaskSampleBounded) {
		degraded = append(degraded, "tasks")
	}

	rawEvents, snapEvents, evCoverage, latestSeq, observedHB, err := readActivityEvents(ctx, tx, tables)
	if err != nil {
		degraded = append(degraded, "events")
	}

	workspaces, err := readWorkspaces(ctx, tx, tables, snapEvents, now)
	if err != nil {
		degraded = append(degraded, "workspaces")
	}

	govInfo, _ := readLocalGovernanceContext(r.RepoRoot)
	obsCtx := buildProofObservationContext(headCommit, headTreeSHA, repoName, now, govInfo, tasks, workspaces, nil)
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

	agents, err := readAgents(ctx, tx, tables, now, tasks, workspaces, observedHB)
	if err != nil {
		degraded = append(degraded, "agents")
	}

	proofs, err := readProofs(ctx, tx, tables, obsCtx)
	if err != nil {
		degraded = append(degraded, "proofs")
	}

	knowledgeItems, _, err := readKnowledgeAndOrgGraph(ctx, tx, tables)
	if err != nil {
		degraded = append(degraded, "knowledge")
	}

	if hasRequestDedupe {
		receipts, rErr := readActionLedgerReceipts(ctx, tx)
		if rErr != nil {
			degraded = append(degraded, "action_ledger")
		} else {
			rawEvents = append(rawEvents, receipts...)
		}
	}

	existingIDs := make(map[string]bool, len(rawEvents))
	for _, ev := range rawEvents {
		existingIDs[ev.RecordID] = true
	}
	for _, p := range proofs {
		if p.RecordedAt == "" || existingIDs[p.ID] {
			continue
		}
		rawEvents = append(rawEvents, snapshot.RawActivityEvent{
			Origin:     activityProofOrigin(p.Kind),
			RecordID:   p.ID,
			Stream:     "proof",
			Seq:        0,
			RecordedAt: p.RecordedAt,
			ObservedAt: p.ObservedAt,
			EventType:  "proof." + p.Status,
			Tier:       "milestone",
			Actor:      "decapod",
			TaskID:     p.TargetRef,
			Summary:    fmt.Sprintf("%s (%s): %s", p.Kind, p.Status, p.Summary),
		})
	}
	for _, k := range knowledgeItems {
		if k.Kind != "decision" || k.UpdatedAt == "" || existingIDs[k.ID] {
			continue
		}
		actor := strings.TrimPrefix(k.Provenance, "actor:")
		if actor == "" || actor == k.Provenance {
			actor = "decapod"
		}
		rawEvents = append(rawEvents, snapshot.RawActivityEvent{
			Origin:     "decisions",
			RecordID:   k.ID,
			Stream:     "governance",
			Seq:        0,
			RecordedAt: k.UpdatedAt,
			EventType:  "decision.recorded",
			Tier:       "milestone",
			Actor:      actor,
			Summary:    k.Title,
		})
	}

	watermark, changed, err := read.finish(ctx, r, file)
	if err != nil {
		return disconnected(snapshot.LocalSourceStoreUnreadable, "Unable to finish the read-only SQLite observation.", err)
	}
	if canonicalCheckoutID(r.RepoRoot) != checkoutID {
		return disconnected(snapshot.LocalSourceStoreUnreadable, "The selected checkout changed while reading. Refresh to observe a stable checkout.", nil)
	}
	if currentBranch, currentCommit := localgit.ReadHead(r.RepoRoot); currentBranch != branch || currentCommit != headCommit {
		return disconnected(snapshot.LocalSourceStoreUnreadable, "Checkout HEAD changed while reading. Refresh to observe a stable revision.", nil)
	}
	src.Watermark = watermark
	if changed {
		src.Freshness = "stale"
		src.Notice = "Repository storage changed during this read. Refresh to observe its latest committed state."
	}
	if latestSeq > 0 {
		src.Watermark = eventWatermark(latestSeq, src.Watermark)
	}
	if len(degraded) > 0 {
		src.Freshness = "degraded"
		src.Notice = strings.TrimSpace(src.Notice + " Partial read-only activity projection. Incomplete sections: " + strings.Join(degraded, ", ") + ".")
	}
	if errors.Is(taskErr, errTaskSampleBounded) {
		src.Freshness = "degraded"
		src.Notice = strings.TrimSpace(src.Notice + fmt.Sprintf(" Task sample capped at %d rows.", defaultMaxTasks))
	}
	if evCoverage != nil && evCoverage.HasUnresolvedHistory() {
		src.Freshness = "degraded"
		src.Notice = strings.TrimSpace(src.Notice + " Event history has unresolved gaps or duplicate records.")
	}

	return snapshot.BuildLiveActivity(snapshot.LiveActivityInput{
		Source:        src,
		Tasks:         tasks,
		Agents:        agents,
		Workspaces:    workspaces,
		Proofs:        proofs,
		Knowledge:     knowledgeItems,
		EventCoverage: evCoverage,
		RawEvents:     rawEvents,
	}, query)
}

func tableExists(ctx context.Context, db sqliteQueries, name string) (bool, error) {
	var found string
	err := db.QueryRowContext(ctx, `SELECT name FROM sqlite_master WHERE type = 'table' AND name = ? LIMIT 1`, name).Scan(&found)
	if errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	return found == name, nil
}

func readActivityEvents(
	ctx context.Context,
	tx *sql.Tx,
	tables map[string]bool,
) ([]snapshot.RawActivityEvent, []snapshot.Event, *snapshot.EventCoverage, int64, map[string]string, error) {
	if !tables["events"] {
		return nil, nil, nil, 0, map[string]string{}, nil
	}
	audit, err := auditEventTail(ctx, tx)
	if err != nil {
		return nil, nil, nil, 0, nil, err
	}
	cols, err := tableColumns(ctx, tx, "events")
	if err != nil {
		return nil, nil, nil, 0, nil, err
	}

	payloadExpr := fmt.Sprintf("CAST(substr(CAST(COALESCE(%s, '{}') AS BLOB), 1, %d) AS TEXT)",
		colOrDefault(cols, "payload", "'{}'"), maxEventPayloadBytes+1)
	query := fmt.Sprintf(`
		SELECT %s, %s, %s, %s, %s, %s, %s, %s, %s
		FROM events
		ORDER BY rowid DESC
		LIMIT ?
	`,
		colOrDefault(cols, "event_id", "''"),
		colOrDefault(cols, "seq", "0"),
		colOrDefault(cols, "ts", "''"),
		colOrDefault(cols, "stream", "''"),
		colOrDefault(cols, "subject_kind", "''"),
		colOrDefault(cols, "subject_id", "''"),
		colOrDefault(cols, "event_type", "''"),
		colOrDefault(cols, "actor", "'decapod'"),
		payloadExpr,
	)

	rows, err := tx.QueryContext(ctx, query, defaultMaxActivityEvents)
	if err != nil {
		return nil, nil, nil, 0, nil, err
	}
	defer rows.Close()

	var rawList []snapshot.RawActivityEvent
	var snapList []snapshot.Event
	observedHB := map[string]string{}
	invalidPayloads := map[string]bool{}

	for rows.Next() {
		var ev snapshot.Event
		var subjKind, subjID, rawPayload string
		if err := rows.Scan(
			&ev.EventID, &ev.Seq, &ev.TS, &ev.Stream,
			&subjKind, &subjID, &ev.Kind, &ev.Actor, &rawPayload,
		); err != nil {
			return nil, nil, nil, 0, nil, err
		}
		if strings.TrimSpace(ev.EventID) == "" || strings.TrimSpace(ev.Stream) == "" || ev.Seq <= 0 {
			continue
		}
		ev.TS = normalizeTimestamp(ev.TS)
		ev.Tier = ClassifyEventTier(ev.Stream, ev.Kind)
		ev.Payload = parseBoundedPayload(rawPayload)
		if ev.Payload == nil {
			invalidPayloads[ev.EventID] = true
			continue
		}
		nested := ev.Payload
		if inner, ok := ev.Payload["payload"].(map[string]any); ok {
			nested = inner
		}

		if subjKind == "task" || subjKind == "todo" {
			ev.TaskID = subjID
		}
		if ev.TaskID == "" {
			if tid := firstString(nested, "task_id", "todo_id"); tid != "" {
				ev.TaskID = tid
			} else if tid := firstString(ev.Payload, "task_id", "todo_id"); tid != "" {
				ev.TaskID = tid
			}
		}
		if caller := firstString(ev.Payload, "caller_agent_id", "agent_id", "assigned_to"); caller != "" && (ev.Actor == "" || ev.Actor == "decapod") {
			ev.Actor = caller
		} else if caller := firstString(nested, "caller_agent_id", "agent_id", "assigned_to"); caller != "" && (ev.Actor == "" || ev.Actor == "decapod") {
			ev.Actor = caller
		}
		if ev.Tier == "heartbeat" && ev.Actor != "" && ev.TS != "" {
			if prev, ok := observedHB[ev.Actor]; !ok || ev.TS > prev {
				observedHB[ev.Actor] = ev.TS
			}
		}
		ev.Summary = summarizeEvent(ev, subjKind, subjID)

		var anomalies []string
		isDup := audit.duplicateIDs[ev.EventID]
		if isDup {
			anomalies = append(anomalies, "duplicate_event")
		}
		if audit.duplicatePositions[eventPosition{stream: ev.Stream, seq: ev.Seq}] {
			anomalies = append(anomalies, "duplicate_position")
		}

		targetAgent := firstString(nested, "target_agent", "to_agent", "handoff_to", "new_assignee", "assignee")
		if targetAgent == "" {
			targetAgent = firstString(ev.Payload, "target_agent", "to_agent", "handoff_to", "new_assignee")
		}
		worktreeID := firstString(nested, "worktree_id")
		if worktreeID == "" {
			worktreeID = firstString(ev.Payload, "worktree_id")
		}
		branch := firstString(nested, "branch", "workspace_branch")
		if branch == "" {
			branch = firstString(ev.Payload, "branch", "workspace_branch")
		}
		objectiveRef := firstString(nested, "objective", "intent_anchor", "title")
		if objectiveRef == "" {
			objectiveRef = firstString(ev.Payload, "objective", "intent_anchor")
		}
		observedAt := normalizeTimestamp(firstString(ev.Payload, "observed_at", "received_at"))
		if observedAt == "" {
			observedAt = normalizeTimestamp(firstString(nested, "observed_at", "received_at"))
		}

		action := extractSQLiteActionLedger(ev.Payload, nested, ev.Kind, ev.EventID, ev.Actor)

		rawList = append(rawList, snapshot.RawActivityEvent{
			Origin:          "events",
			RecordID:        ev.EventID,
			Stream:          ev.Stream,
			Seq:             ev.Seq,
			RecordedAt:      ev.TS,
			ObservedAt:      observedAt,
			EventType:       ev.Kind,
			Tier:            ev.Tier,
			Actor:           ev.Actor,
			TargetAgent:     targetAgent,
			TaskID:          ev.TaskID,
			ObjectiveRef:    objectiveRef,
			WorktreeID:      worktreeID,
			WorkspaceBranch: branch,
			Summary:         ev.Summary,
			ActionLedger:    action,
			Anomalies:       anomalies,
			Duplicate:       isDup,
		})
		if audit.accepts(ev) {
			snapList = append(snapList, ev)
		}
	}
	if err := rows.Err(); err != nil {
		return nil, nil, nil, 0, nil, err
	}
	audit.coverage.InvalidPayloads = len(invalidPayloads)
	return rawList, snapList, &audit.coverage, audit.latestSeq, observedHB, nil
}

func readActionLedgerReceipts(ctx context.Context, tx *sql.Tx) ([]snapshot.RawActivityEvent, error) {
	cols, err := tableColumns(ctx, tx, "request_dedupe")
	if err != nil {
		return nil, err
	}
	query := fmt.Sprintf(`
		SELECT %s, %s, %s, %s, rowid
		FROM request_dedupe
		WHERE request_id LIKE 'action_execution_witness:%%'
		   OR request_id LIKE 'action_admission_decision:%%'
		   OR request_id LIKE 'action_reconcile_receipt:%%'
		ORDER BY rowid DESC
		LIMIT ?
	`,
		colOrDefault(cols, "request_id", "''"),
		colOrDefault(cols, "status", "''"),
		colOrDefault(cols, "result_envelope", "'{}'"),
		colOrDefault(cols, "created_at", "''"),
	)
	rows, err := tx.QueryContext(ctx, query, defaultMaxActivityReceipts)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []snapshot.RawActivityEvent
	for rows.Next() {
		var reqID, status, envRaw, createdAt string
		var rowID int64
		if err := rows.Scan(&reqID, &status, &envRaw, &createdAt, &rowID); err != nil {
			return nil, err
		}
		if strings.TrimSpace(reqID) == "" {
			continue
		}
		env := parseBoundedPayload(envRaw)
		if env == nil {
			env = map[string]any{}
		}
		recordedAt := normalizeTimestamp(firstString(env, "recorded_at", "ts", "created_at"))
		if recordedAt == "" {
			recordedAt = normalizeTimestamp(createdAt)
		}
		observedAt := normalizeTimestamp(firstString(env, "observed_at", "received_at"))
		actor := firstString(env, "actor", "agent_id", "caller_agent_id", "worker_id")
		if actor == "" {
			actor = "decapod"
		}
		taskID := firstString(env, "task_id", "todo_id")
		seq := rowID
		if sv, ok := env["seq"].(float64); ok && sv > 0 {
			seq = int64(sv)
		}
		actionState := firstString(env, "action_state", "decision", "witness_state", "execution_state")
		if actionState == "" {
			actionState = inferReceiptActionState(reqID, status)
		}
		admissionState := firstString(env, "admission_state", "admission")
		if admissionState == "" && strings.HasPrefix(reqID, "action_admission_decision:") {
			admissionState = strings.ToLower(strings.TrimSpace(actionState))
		}
		effectOutcome := firstString(env, "effect_outcome", "outcome", "result_state")
		if effectOutcome == "" {
			effectOutcome = strings.ToLower(strings.TrimSpace(status))
		}
		var delayedMS int64
		if v, ok := env["delayed_ms"].(float64); ok && v > 0 {
			delayedMS = int64(v)
		} else if v, ok := env["delay_ms"].(float64); ok && v > 0 {
			delayedMS = int64(v)
		}
		interrupted, _ := env["interrupted"].(bool)
		if timedOut, _ := env["timed_out"].(bool); timedOut {
			interrupted = true
		}
		if strings.Contains(strings.ToLower(status), "timeout") || strings.Contains(strings.ToLower(effectOutcome), "timeout") {
			interrupted = true
		}
		outOfOrder, _ := env["out_of_order"].(bool)
		if deliveredOOO, _ := env["delivered_out_of_order"].(bool); deliveredOOO {
			outOfOrder = true
		}

		custodyID := firstString(env, "custody_identity", "custody_ref")
		if custodyID == "" {
			custodyID = actor
		}
		receiptRef := firstString(env, "receipt_ref", "receipt_id", "immutable_receipt_ref")
		if receiptRef == "" {
			receiptRef = reqID
		}
		ledger := snapshot.NormalizeActionLedgerDetail(&snapshot.ActionLedgerDetail{
			ActionState:     actionState,
			AdmissionState:  admissionState,
			EffectOutcome:   effectOutcome,
			CausalParentID:  firstString(env, "causal_parent_id", "parent_event_id", "parent_request_id", "causal_parent"),
			IdempotencyKey:  firstString(env, "idempotency_key", "request_idempotency_key"),
			CustodyIdentity: custodyID,
			ReceiptRef:      receiptRef,
			ReceiptVersion:  firstString(env, "receipt_version", "schema_version"),
			DelayedMS:       delayedMS,
			Interrupted:     interrupted,
			OutOfOrder:      outOfOrder,
		})

		summary := firstString(env, "summary", "reason", "message", "tool_name")
		if summary == "" {
			summary = fmt.Sprintf("Action %s (state=%s, effect_outcome=%s)", reqID, ledger.ActionState, ledger.EffectOutcome)
		}

		out = append(out, snapshot.RawActivityEvent{
			Origin:          "request_dedupe",
			RecordID:        reqID,
			Stream:          "action_ledger",
			Seq:             seq,
			RecordedAt:      recordedAt,
			ObservedAt:      observedAt,
			EventType:       "action." + ledger.ActionState,
			Tier:            "milestone",
			Actor:           actor,
			TaskID:          taskID,
			WorktreeID:      firstString(env, "worktree_id"),
			WorkspaceBranch: firstString(env, "branch", "workspace_branch"),
			Summary:         truncate(summary, 220),
			ActionLedger:    ledger,
		})
	}
	return out, rows.Err()
}

func extractSQLiteActionLedger(outer, nested map[string]any, eventType, eventID, actor string) *snapshot.ActionLedgerDetail {
	et := strings.ToLower(strings.TrimSpace(eventType))
	isAction := strings.HasPrefix(et, "action.") || strings.HasPrefix(et, "tool.") || strings.HasPrefix(et, "execution.")
	state := firstString(nested, "action_state", "decision", "witness_state", "execution_state")
	if state == "" {
		state = firstString(outer, "action_state", "decision", "witness_state", "execution_state")
	}
	outcome := firstString(nested, "effect_outcome", "outcome", "result_state")
	if outcome == "" {
		outcome = firstString(outer, "effect_outcome", "outcome", "result_state")
	}
	parent := firstString(nested, "causal_parent_id", "parent_event_id", "parent_request_id", "causal_parent")
	if parent == "" {
		parent = firstString(outer, "causal_parent_id", "parent_event_id", "parent_request_id", "causal_parent")
	}
	idem := firstString(nested, "idempotency_key", "request_idempotency_key")
	if idem == "" {
		idem = firstString(outer, "idempotency_key", "request_idempotency_key")
	}
	receipt := firstString(nested, "receipt_ref", "receipt_id", "immutable_receipt_ref")
	if receipt == "" {
		receipt = firstString(outer, "receipt_ref", "receipt_id", "immutable_receipt_ref")
	}
	if !isAction && state == "" && outcome == "" && parent == "" && idem == "" && receipt == "" {
		return nil
	}
	if state == "" {
		state = inferReceiptActionState(eventType, outcome)
	}
	if receipt == "" {
		receipt = eventID
	}
	custody := firstString(nested, "custody_identity", "custody_ref")
	if custody == "" {
		custody = firstString(outer, "custody_identity", "custody_ref")
	}
	if custody == "" {
		custody = actor
	}
	var delayedMS int64
	for _, m := range []map[string]any{nested, outer} {
		if v, ok := m["delayed_ms"].(float64); ok && v > 0 {
			delayedMS = int64(v)
			break
		}
		if v, ok := m["delay_ms"].(float64); ok && v > 0 {
			delayedMS = int64(v)
			break
		}
	}
	interrupted := boolField(nested, "interrupted") || boolField(outer, "interrupted") ||
		boolField(nested, "timed_out") || boolField(outer, "timed_out")
	outOfOrder := boolField(nested, "out_of_order") || boolField(outer, "out_of_order") ||
		boolField(nested, "delivered_out_of_order") || boolField(outer, "delivered_out_of_order")
	admission := firstString(nested, "admission_state", "admission")
	if admission == "" {
		admission = firstString(outer, "admission_state", "admission")
	}
	version := firstString(nested, "receipt_version", "schema_version")
	if version == "" {
		version = firstString(outer, "receipt_version", "schema_version")
	}
	return snapshot.NormalizeActionLedgerDetail(&snapshot.ActionLedgerDetail{
		ActionState:     state,
		AdmissionState:  admission,
		EffectOutcome:   outcome,
		CausalParentID:  parent,
		IdempotencyKey:  idem,
		CustodyIdentity: custody,
		ReceiptRef:      receipt,
		ReceiptVersion:  version,
		DelayedMS:       delayedMS,
		Interrupted:     interrupted,
		OutOfOrder:      outOfOrder,
	})
}

func inferReceiptActionState(idOrType, status string) string {
	s := strings.ToLower(strings.TrimSpace(status))
	t := strings.ToLower(strings.TrimSpace(idOrType))
	switch {
	case strings.Contains(s, "denied") || strings.Contains(s, "reject") || strings.Contains(t, "denied"):
		return "denied"
	case strings.Contains(s, "completed") || strings.Contains(s, "success") || strings.Contains(s, "ok") || strings.Contains(t, "completed"):
		return "completed"
	case strings.Contains(s, "failed") || strings.Contains(s, "error") || strings.Contains(t, "failed"):
		return "failed"
	case strings.Contains(s, "started") || strings.Contains(s, "running") || strings.Contains(t, "started"):
		return "started"
	case strings.Contains(s, "admitted") || strings.Contains(s, "allow") || strings.HasPrefix(t, "action_admission_decision:"):
		return "admitted"
	case strings.Contains(s, "proposed") || strings.Contains(t, "proposed"):
		return "proposed"
	default:
		return "unknown"
	}
}

func boolField(m map[string]any, key string) bool {
	if m == nil {
		return false
	}
	v, ok := m[key].(bool)
	return ok && v
}

func activityProofOrigin(kind string) string {
	switch strings.ToLower(strings.TrimSpace(kind)) {
	case "task_verification":
		return "task_verification"
	case "approval":
		return "approvals"
	case "claim":
		return "claims"
	default:
		return "proof_events"
	}
}
