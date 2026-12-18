package snapshot

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"sort"
	"strconv"
	"strings"
	"time"
)

const (

	LiveActivitySchemaVersion = "darkmatter.live_activity.v1"

	DefaultActivityLimit = 50
	MaxActivityLimit     = 500
)

var (
	ErrInvalidCursor     = errors.New("invalid activity cursor")
	ErrInvalidTimeWindow = errors.New("since must not be after until")
	ErrInvalidKind       = errors.New("unsupported activity kind filter")
)

var ValidActivityKinds = map[string]bool{
	"all":                true,
	"objective":          true,
	"custody":            true,
	"handoff":            true,
	"consultation":       true,
	"blocked_transition": true,
	"validation":         true,
	"action_ledger":      true,
	"heartbeat":          true,
	"system":             true,
}

type ActivityQuery struct {
	Since      time.Time
	Until      time.Time
	FreezeAt   time.Time
	Cursor     string
	Limit      int
	Kinds      []string
	Agent      string
	SceneScope string
	Now        time.Time
}

type ActivityCursor struct {
	Mode          string
	UnixNS        int64
	Seq           int64
	EventIdentity string
}

type ActivitySource struct {
	SourceIdentity string `json:"source_identity"`
	SourceDigest   string `json:"source_digest"`
	Mode           string `json:"mode"`
	Repository     string `json:"repository"`
	CheckoutID     string `json:"checkout_id,omitempty"`
	SceneScope     string `json:"scene_scope,omitempty"`
	Branch         string `json:"branch,omitempty"`
	HeadSHA        string `json:"head_sha,omitempty"`
	Freshness      string `json:"freshness"`
	Watermark      string `json:"watermark"`
	ReadOnly       bool   `json:"read_only"`
	Notice         string `json:"notice,omitempty"`
}

type ActivityWindow struct {
	Since          string `json:"since,omitempty"`
	Until          string `json:"until,omitempty"`
	FreezeAt       string `json:"freeze_at,omitempty"`
	Frozen         bool   `json:"frozen"`
	EffectiveUntil string `json:"effective_until,omitempty"`
	Limit          int    `json:"limit"`
	TotalMatched   int    `json:"total_matched"`
	Returned       int    `json:"returned"`
	HasMore        bool   `json:"has_more"`
	Bounded        bool   `json:"bounded"`
	Cursor         string `json:"cursor,omitempty"`
	NextCursor     string `json:"next_cursor,omitempty"`
	ResumeCursor   string `json:"resume_cursor,omitempty"`
	SnapshotDigest string `json:"snapshot_digest"`
}

type ActivityFilters struct {
	Kinds    []string `json:"kinds"`
	Agent    string   `json:"agent,omitempty"`
	Since    string   `json:"since,omitempty"`
	Until    string   `json:"until,omitempty"`
	FreezeAt string   `json:"freeze_at,omitempty"`
	Cursor   string   `json:"cursor,omitempty"`
	Limit    int      `json:"limit"`
}

type ActivityFact struct {
	Category      string `json:"category"`
	Statement     string `json:"statement"`
	ProvenanceRef string `json:"provenance_ref"`
	RecordedAt    string `json:"recorded_at,omitempty"`
}

type ActivityHypothesis struct {
	Statement string `json:"statement"`
	Basis     string `json:"basis"`
	Notice    string `json:"notice"`
}

type AgentObjective struct {
	AgentID           string               `json:"agent_id"`
	SourceIdentity    string               `json:"source_identity"`
	PresenceStatus    string               `json:"presence_status"`
	TrustLevel        string               `json:"trust_level,omitempty"`
	ObjectiveStatus   string               `json:"objective_status"`
	Objective         string               `json:"objective"`
	ObjectiveTaskID   string               `json:"objective_task_id,omitempty"`
	IntentAnchor      string               `json:"intent_anchor,omitempty"`
	TaskStatus        string               `json:"task_status"`
	VerificationState string               `json:"verification_state,omitempty"`
	CustodyState      string               `json:"custody_state"`
	LeaseGeneration   int64                `json:"lease_generation,omitempty"`
	LeaseExpiresAt    string               `json:"lease_expires_at,omitempty"`
	WorktreeID        string               `json:"worktree_id,omitempty"`
	WorkspaceBranch   string               `json:"workspace_branch,omitempty"`
	LastSeenAt        string               `json:"last_seen_at,omitempty"`
	ObservedFacts     []ActivityFact       `json:"observed_facts"`
	Hypotheses        []ActivityHypothesis `json:"hypotheses"`
	ProvenanceRefs    []string             `json:"provenance_refs"`
	EpistemicNotice   string               `json:"epistemic_notice"`
}

type ActionLedgerDetail struct {
	ActionState     string `json:"action_state"`
	AdmissionState  string `json:"admission_state,omitempty"`
	EffectOutcome   string `json:"effect_outcome"`
	CausalParentID  string `json:"causal_parent_id,omitempty"`
	IdempotencyKey  string `json:"idempotency_key,omitempty"`
	CustodyIdentity string `json:"custody_identity,omitempty"`
	ReceiptRef      string `json:"receipt_ref,omitempty"`
	ReceiptVersion  string `json:"receipt_version,omitempty"`
	DelayedMS       int64  `json:"delayed_ms,omitempty"`
	Interrupted     bool   `json:"interrupted,omitempty"`
	OutOfOrder      bool   `json:"out_of_order,omitempty"`
	Duplicate       bool   `json:"duplicate,omitempty"`
	OutcomeNotice   string `json:"outcome_notice,omitempty"`
}

type ActivityEvent struct {
	EventIdentity   string              `json:"event_identity"`
	SourceIdentity  string              `json:"source_identity"`
	Origin          string              `json:"origin"`
	RecordID        string              `json:"record_id"`
	Stream          string              `json:"stream"`
	Seq             int64               `json:"seq"`
	RecordedAt      string              `json:"recorded_at"`
	ObservedAt      string              `json:"observed_at,omitempty"`
	ActivityKind    string              `json:"activity_kind"`
	EventType       string              `json:"event_type"`
	Tier            string              `json:"tier"`
	Actor           string              `json:"actor"`
	TargetAgent     string              `json:"target_agent,omitempty"`
	TaskID          string              `json:"task_id,omitempty"`
	ObjectiveRef    string              `json:"objective_ref,omitempty"`
	WorktreeID      string              `json:"worktree_id,omitempty"`
	WorkspaceBranch string              `json:"workspace_branch,omitempty"`
	Summary         string              `json:"summary"`
	FactClass       string              `json:"fact_class"`
	ObservedFacts   []string            `json:"observed_facts"`
	Hypotheses      []string            `json:"hypotheses"`
	ProvenanceRefs  []string            `json:"provenance_refs"`
	ActionLedger    *ActionLedgerDetail `json:"action_ledger,omitempty"`
	Anomalies       []string            `json:"anomalies"`
	SortUnixNS      int64               `json:"-"`
}

type PulseSignal struct {
	SignalID       string   `json:"signal_id"`
	Kind           string   `json:"kind"`
	Dimension      string   `json:"dimension"`
	Severity       string   `json:"severity"`
	Title          string   `json:"title"`
	Summary        string   `json:"summary"`
	TimeWindow     string   `json:"time_window"`
	Numerator      int      `json:"numerator"`
	Denominator    int      `json:"denominator"`
	ProvenanceRefs []string `json:"provenance_refs"`
	Uncertainty    string   `json:"uncertainty"`
}

type ActivityDimensions struct {
	ActivityEvents         int `json:"activity_events"`
	ActiveAgents           int `json:"active_agents"`
	UnknownObjectiveAgents int `json:"unknown_objective_agents"`
	CompletedTasks         int `json:"completed_tasks"`
	VerifiedTasks          int `json:"verified_tasks"`
	ClaimedUnverifiedTasks int `json:"claimed_unverified_tasks"`
	FailedProofs           int `json:"failed_proofs"`
	HumanAttentionCount    int `json:"human_attention_count"`
	ActionUnknownOutcomes  int `json:"action_unknown_outcomes"`
	ActionDeniedCount      int `json:"action_denied_count"`
	ActionCompletedCount   int `json:"action_completed_count"`
}

type ActivityCoverage struct {
	SampledRows         int                 `json:"sampled_rows"`
	OlderRowsUnchecked  bool                `json:"older_rows_unchecked"`
	GapCount            int                 `json:"gap_count"`
	Gaps                []EventSequenceGap  `json:"gaps"`
	DuplicateIDs        int                 `json:"duplicate_ids"`
	DuplicatePositions  int                 `json:"duplicate_positions"`
	OutOfOrderCount     int                 `json:"out_of_order_count"`
	DelayedCount        int                 `json:"delayed_count"`
	InterruptedCount    int                 `json:"interrupted_count"`
	UnknownOutcomeCount int                 `json:"unknown_outcome_count"`
	UnusableRows        int                 `json:"unusable_rows"`
	InvalidPayloads     int                 `json:"invalid_payloads"`
	StreamWindows       []EventStreamWindow `json:"stream_windows"`
}

type LiveActivityResponse struct {
	SchemaVersion string             `json:"schema_version"`
	GeneratedAt   string             `json:"generated_at"`
	ReadOnly      bool               `json:"read_only"`
	Source        ActivitySource     `json:"source"`
	Window        ActivityWindow     `json:"window"`
	Filters       ActivityFilters    `json:"filters"`
	Dimensions    ActivityDimensions `json:"dimensions"`
	Coverage      ActivityCoverage   `json:"coverage"`
	Objectives    []AgentObjective   `json:"objectives"`
	Signals       []PulseSignal      `json:"signals"`
	Events        []ActivityEvent    `json:"events"`
}

type RawActivityEvent struct {
	Origin          string
	RecordID        string
	Stream          string
	Seq             int64
	RecordedAt      string
	ObservedAt      string
	EventType       string
	Tier            string
	Actor           string
	TargetAgent     string
	TaskID          string
	ObjectiveRef    string
	WorktreeID      string
	WorkspaceBranch string
	Summary         string
	ProvenanceRefs  []string
	ActionLedger    *ActionLedgerDetail
	Anomalies       []string
	Duplicate       bool
}

type LiveActivityInput struct {
	Source        Source
	Tasks         []Task
	Agents        []Agent
	Workspaces    []Workspace
	Proofs        []Proof
	Knowledge     []KnowledgeItem
	EventCoverage *EventCoverage
	RawEvents     []RawActivityEvent
}

func ComputeSourceIdentity(mode, repository, checkoutID string) (string, string) {
	normMode := strings.ToLower(strings.TrimSpace(mode))
	if normMode == "" {
		normMode = "unknown"
	}
	normRepo := strings.TrimSpace(repository)
	if normRepo == "" {
		normRepo = "unconnected"
	}
	normCheckout := strings.TrimSpace(checkoutID)
	canonical := fmt.Sprintf("mode=%s|repo=%s|checkout=%s", normMode, normRepo, normCheckout)
	sum := sha256.Sum256([]byte(canonical))
	hexDigest := hex.EncodeToString(sum[:])
	return "src:" + hexDigest[:16], "sha256:" + hexDigest
}

func ComputeEventIdentity(sourceIdentity, origin, stream string, seq int64, recordID string) string {
	normOrigin := strings.ToLower(strings.TrimSpace(origin))
	if normOrigin == "" {
		normOrigin = "events"
	}
	normStream := strings.TrimSpace(stream)
	normID := strings.TrimSpace(recordID)
	material := strings.Join([]string{
		strings.TrimSpace(sourceIdentity),
		normOrigin,
		normStream,
		strconv.FormatInt(seq, 10),
		normID,
	}, "\x00")
	sum := sha256.Sum256([]byte(material))
	return "evid:" + hex.EncodeToString(sum[:])[:24]
}

func EncodeActivityCursor(mode string, unixNS, seq int64, eventIdentity string) string {
	if mode != "after" {
		mode = "page"
	}
	if unixNS < 0 {
		unixNS = 0
	}
	if seq < 0 {
		seq = 0
	}
	return fmt.Sprintf("%s:v1:%d:%d:%s", mode, unixNS, seq, strings.TrimSpace(eventIdentity))
}

func DecodeActivityCursor(raw string) (ActivityCursor, error) {
	s := strings.TrimSpace(raw)
	if s == "" {
		return ActivityCursor{}, nil
	}
	if len(s) > 160 {
		return ActivityCursor{}, ErrInvalidCursor
	}
	parts := strings.SplitN(s, ":", 5)
	if len(parts) != 5 {
		return ActivityCursor{}, ErrInvalidCursor
	}
	mode := parts[0]
	if mode != "page" && mode != "after" {
		return ActivityCursor{}, ErrInvalidCursor
	}
	if parts[1] != "v1" {
		return ActivityCursor{}, ErrInvalidCursor
	}
	unixNS, err := strconv.ParseInt(parts[2], 10, 64)
	if err != nil || unixNS < 0 {
		return ActivityCursor{}, ErrInvalidCursor
	}
	seq, err := strconv.ParseInt(parts[3], 10, 64)
	if err != nil || seq < 0 {
		return ActivityCursor{}, ErrInvalidCursor
	}
	evID := parts[4]
	if !strings.HasPrefix(evID, "evid:") || len(evID) != len("evid:")+24 {
		return ActivityCursor{}, ErrInvalidCursor
	}
	for _, c := range evID[len("evid:"):] {
		if !((c >= '0' && c <= '9') || (c >= 'a' && c <= 'f')) {
			return ActivityCursor{}, ErrInvalidCursor
		}
	}
	return ActivityCursor{
		Mode:          mode,
		UnixNS:        unixNS,
		Seq:           seq,
		EventIdentity: evID,
	}, nil
}

func ParseActivityKinds(raw string) ([]string, error) {
	s := strings.TrimSpace(raw)
	if s == "" {
		return []string{}, nil
	}
	parts := strings.Split(s, ",")
	seen := make(map[string]bool, len(parts))
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		k := strings.ToLower(strings.TrimSpace(p))
		if k == "" {
			continue
		}
		if !ValidActivityKinds[k] {
			return nil, fmt.Errorf("%w: %q", ErrInvalidKind, k)
		}
		if k == "all" {
			return []string{}, nil
		}
		if !seen[k] {
			seen[k] = true
			out = append(out, k)
		}
	}
	sort.Strings(out)
	return out, nil
}

func ClassifyActivityKind(origin, stream, eventType string, action *ActionLedgerDetail) string {
	if action != nil || strings.EqualFold(origin, "request_dedupe") {
		return "action_ledger"
	}
	et := strings.ToLower(strings.TrimSpace(eventType))
	st := strings.ToLower(strings.TrimSpace(stream))
	orig := strings.ToLower(strings.TrimSpace(origin))

	if strings.HasPrefix(et, "action.") || strings.HasPrefix(et, "tool.") || strings.HasPrefix(et, "execution.") || st == "action_ledger" || st == "actions" {
		return "action_ledger"
	}
	if strings.Contains(et, "heartbeat") || et == "todo.lease" || et == "task.lease.renewed" {
		return "heartbeat"
	}
	if strings.Contains(et, "handoff") || strings.Contains(et, "reassign") || strings.Contains(et, "transfer") || strings.Contains(et, "reclaim") || strings.Contains(et, "yield") || strings.Contains(et, "supersed") {
		return "handoff"
	}
	if strings.Contains(et, "blocked") || strings.Contains(et, "unblock") || strings.Contains(et, "stall") {
		return "blocked_transition"
	}
	if orig == "proof_events" || orig == "task_verification" || orig == "approvals" ||
		st == "proof" || st == "validation" ||
		strings.HasPrefix(et, "proof.") || strings.HasPrefix(et, "validation.") || strings.HasPrefix(et, "verify.") ||
		strings.Contains(et, "validate") || strings.Contains(et, "approval") || strings.Contains(et, "checkpoint") {
		return "validation"
	}
	if orig == "decisions" ||
		st == "governance" || st == "knowledge" || st == "consultation" || st == "consultations" ||
		strings.Contains(et, "consult") || strings.Contains(et, "decision") || strings.Contains(et, "constitution") ||
		strings.Contains(et, "context.") || strings.Contains(et, "infer.") || strings.Contains(et, "capsule") ||
		strings.Contains(et, "obligation") || strings.Contains(et, "plan.") || strings.Contains(et, "session.") {
		return "consultation"
	}
	if st == "workspace_lifecycle" || strings.Contains(et, "lease") || strings.Contains(et, "custody") ||
		strings.Contains(et, "worktree") || strings.Contains(et, "workspace") || strings.Contains(et, "authoring.") {
		return "custody"
	}
	if strings.HasPrefix(et, "task.") || strings.HasPrefix(et, "todo.") || strings.Contains(et, "objective") || strings.Contains(et, "intent") {
		return "objective"
	}
	if strings.HasSuffix(et, ".init") || strings.HasPrefix(et, "effective_grant.") || st == "broker" || st == "system" {
		return "system"
	}
	return "objective"
}

func NormalizeActionLedgerDetail(in *ActionLedgerDetail) *ActionLedgerDetail {
	if in == nil {
		return nil
	}
	cp := *in
	cp.ActionState = normalizeActionState(cp.ActionState)
	cp.AdmissionState = strings.ToLower(strings.TrimSpace(cp.AdmissionState))
	cp.EffectOutcome = normalizeEffectOutcome(cp.EffectOutcome, cp.ActionState, cp.Interrupted)

	if cp.OutcomeNotice == "" {
		switch {
		case cp.ActionState == "denied" || cp.EffectOutcome == "denied":
			cp.OutcomeNotice = "Action was denied before effect execution."
		case cp.Interrupted && cp.EffectOutcome == "unknown":
			cp.OutcomeNotice = "Process interrupted or timed out; effect outcome remains unknown until independent readback."
		case cp.ActionState == "admitted" && cp.EffectOutcome != "completed" && cp.EffectOutcome != "failed":
			cp.OutcomeNotice = "Admission succeeded; effect execution is separate and has not reported a confirmed completion."
		case cp.ActionState == "started" && cp.EffectOutcome == "unknown":
			cp.OutcomeNotice = "Execution started without a confirmed terminal receipt; effect outcome is unknown."
		case cp.EffectOutcome == "unknown":
			cp.OutcomeNotice = "Recorded action has unknown effect outcome."
		}
	}
	return &cp
}

func normalizeActionState(raw string) string {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "proposed", "proposal", "requested":
		return "proposed"
	case "admitted", "allow", "allowed", "approved":
		return "admitted"
	case "denied", "deny", "rejected", "blocked":
		return "denied"
	case "started", "running", "in_progress", "executing":
		return "started"
	case "completed", "complete", "succeeded", "success", "ok", "done":
		return "completed"
	case "failed", "fail", "error":
		return "failed"
	default:
		return "unknown"
	}
}

func normalizeEffectOutcome(rawOutcome, actionState string, interrupted bool) string {
	norm := strings.ToLower(strings.TrimSpace(rawOutcome))

	if actionState == "proposed" || actionState == "admitted" {
		if norm == "denied" {
			return "denied"
		}
		if interrupted || norm == "unknown" || norm == "timeout" || norm == "timed_out" || norm == "interrupted" {
			return "unknown"
		}
		return "unknown"
	}
	if actionState == "denied" {
		return "denied"
	}
	if interrupted && norm != "completed" && norm != "failed" && norm != "denied" {
		return "unknown"
	}
	switch norm {
	case "completed", "complete", "succeeded", "success", "ok":
		if actionState == "completed" {
			return "completed"
		}
		return "unknown"
	case "failed", "fail", "error":
		return "failed"
	case "denied", "rejected":
		return "denied"
	case "pending", "running", "in_progress":
		if interrupted {
			return "unknown"
		}
		return "pending"
	case "unknown", "timeout", "timed_out", "interrupted", "unresolved":
		return "unknown"
	default:
		switch actionState {
		case "completed":
			return "completed"
		case "failed":
			return "failed"
		case "denied":
			return "denied"
		case "started":
			if interrupted {
				return "unknown"
			}
			return "pending"
		default:
			return "unknown"
		}
	}
}

func BuildLiveActivity(input LiveActivityInput, query ActivityQuery) (LiveActivityResponse, error) {
	if !query.Since.IsZero() && !query.Until.IsZero() && query.Since.After(query.Until) {
		return LiveActivityResponse{}, ErrInvalidTimeWindow
	}
	limit := query.Limit
	if limit <= 0 {
		limit = DefaultActivityLimit
	}
	if limit > MaxActivityLimit {
		limit = MaxActivityLimit
	}
	decodedCursor, err := DecodeActivityCursor(query.Cursor)
	if err != nil {
		return LiveActivityResponse{}, err
	}
	kindSet := make(map[string]bool, len(query.Kinds))
	cleanKinds := make([]string, 0, len(query.Kinds))
	for _, k := range query.Kinds {
		nk := strings.ToLower(strings.TrimSpace(k))
		if nk == "" || nk == "all" {
			continue
		}
		if !ValidActivityKinds[nk] {
			return LiveActivityResponse{}, fmt.Errorf("%w: %q", ErrInvalidKind, k)
		}
		if !kindSet[nk] {
			kindSet[nk] = true
			cleanKinds = append(cleanKinds, nk)
		}
	}
	sort.Strings(cleanKinds)

	frozen := !query.FreezeAt.IsZero()
	effectiveUntil := query.Until.UTC()
	if frozen {
		freezeUTC := query.FreezeAt.UTC()
		if effectiveUntil.IsZero() || freezeUTC.Before(effectiveUntil) {
			effectiveUntil = freezeUTC
		}
	}
	refNow := query.Now.UTC()
	if frozen {
		refNow = effectiveUntil
	} else if refNow.IsZero() {
		refNow = time.Now().UTC()
	}

	sourceID, sourceDigest := ComputeSourceIdentity(input.Source.Mode, input.Source.Repository, input.Source.CheckoutID)
	agentFilter := strings.ToLower(strings.TrimSpace(query.Agent))

	tasks := filterTasksForFreeze(input.Tasks, effectiveUntil, frozen)
	workspaces := filterWorkspacesForFreeze(input.Workspaces, effectiveUntil, frozen)
	proofs := filterProofsForFreeze(input.Proofs, effectiveUntil, frozen)
	knowledge := filterKnowledgeForFreeze(input.Knowledge, effectiveUntil, frozen)

	taskByID := make(map[string]Task, len(tasks))
	for _, t := range tasks {
		taskByID[t.ID] = t
	}
	wsByTask := make(map[string]Workspace, len(workspaces))
	for _, w := range workspaces {
		if w.TaskID != "" {
			if existing, ok := wsByTask[w.TaskID]; !ok || (existing.Status != "active" && w.Status == "active") {
				wsByTask[w.TaskID] = w
			}
		}
	}

	canonicalEvents := make([]ActivityEvent, 0, len(input.RawEvents))
	seenIdentities := make(map[string]int, len(input.RawEvents))

	for _, raw := range input.RawEvents {
		recTS, recUnixNS := parseNormalizedTS(raw.RecordedAt)
		if frozen && !effectiveUntil.IsZero() && recUnixNS > 0 && recUnixNS > effectiveUntil.UnixNano() {
			continue
		}

		origin := strings.ToLower(strings.TrimSpace(raw.Origin))
		if origin == "" {
			origin = "events"
		}
		stream := strings.TrimSpace(raw.Stream)
		if stream == "" {
			stream = origin
		}
		recordID := strings.TrimSpace(raw.RecordID)
		if recordID == "" {
			recordID = fmt.Sprintf("%s:%d:%d", stream, raw.Seq, recUnixNS)
		}

		evID := ComputeEventIdentity(sourceID, origin, stream, raw.Seq, recordID)
		seenIdentities[evID]++
		isDup := raw.Duplicate || seenIdentities[evID] > 1

		action := NormalizeActionLedgerDetail(raw.ActionLedger)
		if action != nil && isDup {
			action.Duplicate = true
		}

		kind := ClassifyActivityKind(origin, stream, raw.EventType, action)
		tier := strings.TrimSpace(raw.Tier)
		if tier == "" {
			switch kind {
			case "heartbeat":
				tier = "heartbeat"
			case "system":
				tier = "system"
			default:
				tier = "milestone"
			}
		}

		actor := strings.TrimSpace(raw.Actor)
		if actor == "" {
			actor = "unknown"
		}
		objectiveRef := strings.TrimSpace(raw.ObjectiveRef)
		if objectiveRef == "" && raw.TaskID != "" {
			if t, ok := taskByID[raw.TaskID]; ok {
				if strings.TrimSpace(t.Title) != "" {
					objectiveRef = t.Title
				} else if strings.TrimSpace(t.IntentAnchor) != "" {
					objectiveRef = t.IntentAnchor
				}
			}
		}
		worktreeID := strings.TrimSpace(raw.WorktreeID)
		branch := strings.TrimSpace(raw.WorkspaceBranch)
		if (worktreeID == "" || branch == "") && raw.TaskID != "" {
			if w, ok := wsByTask[raw.TaskID]; ok {
				if worktreeID == "" {
					worktreeID = w.ID
				}
				if branch == "" {
					branch = w.Branch
				}
			}
		}

		anomalies := append([]string{}, raw.Anomalies...)
		if isDup {
			anomalies = appendUniqueStr(anomalies, "duplicate_event")
		}
		if action != nil {
			if action.OutOfOrder {
				anomalies = appendUniqueStr(anomalies, "out_of_order_delivery")
			}
			if action.DelayedMS > 0 {
				anomalies = appendUniqueStr(anomalies, "delayed_result")
			}
			if action.Interrupted {
				anomalies = appendUniqueStr(anomalies, "interrupted_process")
			}
			if (action.ActionState == "admitted" || action.ActionState == "started") && action.EffectOutcome == "unknown" {
				anomalies = appendUniqueStr(anomalies, "admission_without_effect")
			}
			if action.EffectOutcome == "unknown" {
				anomalies = appendUniqueStr(anomalies, "effect_outcome_unknown")
			}
		}

		provRefs := make([]string, 0, 4)
		provRefs = appendUniqueStr(provRefs, fmt.Sprintf("%s:%s", origin, recordID))
		if raw.TaskID != "" {
			provRefs = appendUniqueStr(provRefs, "task:"+raw.TaskID)
		}
		if action != nil && action.ReceiptRef != "" {
			provRefs = appendUniqueStr(provRefs, "receipt:"+action.ReceiptRef)
		}
		for _, p := range raw.ProvenanceRefs {
			provRefs = appendUniqueStr(provRefs, p)
		}

		facts := []string{}
		if raw.Summary != "" {
			facts = append(facts, raw.Summary)
		}
		if action != nil {
			facts = append(facts, fmt.Sprintf("action_state=%s effect_outcome=%s", action.ActionState, action.EffectOutcome))
			if action.CausalParentID != "" {
				facts = append(facts, "causal_parent="+action.CausalParentID)
			}
			if action.IdempotencyKey != "" {
				facts = append(facts, "idempotency_key="+action.IdempotencyKey)
			}
		}

		if seenIdentities[evID] > 1 {
			for i := range canonicalEvents {
				if canonicalEvents[i].EventIdentity == evID {
					canonicalEvents[i].Anomalies = appendUniqueStr(canonicalEvents[i].Anomalies, "duplicate_event")
					if canonicalEvents[i].ActionLedger != nil {
						canonicalEvents[i].ActionLedger.Duplicate = true
					}
					break
				}
			}
			continue
		}

		summary := strings.TrimSpace(raw.Summary)
		if summary == "" {
			summary = raw.EventType
		}
		if summary == "" {
			summary = kind + " event"
		}

		factClass := "observed_fact"
		if origin == "claims" {
			factClass = "recorded_assertion"
		}

		canonicalEvents = append(canonicalEvents, ActivityEvent{
			EventIdentity:   evID,
			SourceIdentity:  sourceID,
			Origin:          origin,
			RecordID:        recordID,
			Stream:          stream,
			Seq:             raw.Seq,
			RecordedAt:      recTS,
			ObservedAt:      normalizeRFC3339OrEmpty(raw.ObservedAt),
			ActivityKind:    kind,
			EventType:       strings.TrimSpace(raw.EventType),
			Tier:            tier,
			Actor:           actor,
			TargetAgent:     strings.TrimSpace(raw.TargetAgent),
			TaskID:          strings.TrimSpace(raw.TaskID),
			ObjectiveRef:    objectiveRef,
			WorktreeID:      worktreeID,
			WorkspaceBranch: branch,
			Summary:         summary,
			FactClass:       factClass,
			ObservedFacts:   facts,
			Hypotheses:      []string{},
			ProvenanceRefs:  provRefs,
			ActionLedger:    action,
			Anomalies:       anomalies,
			SortUnixNS:      recUnixNS,
		})
	}

	coverage := auditCanonicalActivityEvents(canonicalEvents, input.EventCoverage)

	sortActivityEventsDesc(canonicalEvents)

	filtered := make([]ActivityEvent, 0, len(canonicalEvents))
	for _, ev := range canonicalEvents {
		if !query.Since.IsZero() && ev.SortUnixNS > 0 && ev.SortUnixNS < query.Since.UTC().UnixNano() {
			continue
		}
		if !effectiveUntil.IsZero() && ev.SortUnixNS > 0 && ev.SortUnixNS > effectiveUntil.UnixNano() {
			continue
		}
		if len(kindSet) > 0 && !kindSet[ev.ActivityKind] {
			continue
		}
		if agentFilter != "" {
			if !strings.EqualFold(ev.Actor, agentFilter) && !strings.EqualFold(ev.TargetAgent, agentFilter) {
				continue
			}
		}
		filtered = append(filtered, ev)
	}

	var resumeCursor string
	if len(filtered) > 0 {
		head := filtered[0]
		resumeCursor = EncodeActivityCursor("after", head.SortUnixNS, head.Seq, head.EventIdentity)
	}

	pagedPool := filtered
	if decodedCursor.Mode == "page" {
		seek := make([]ActivityEvent, 0, len(filtered))
		for _, ev := range filtered {
			if compareEventToCursor(ev, decodedCursor) < 0 {
				seek = append(seek, ev)
			}
		}
		pagedPool = seek
	} else if decodedCursor.Mode == "after" {
		seek := make([]ActivityEvent, 0, len(filtered))
		for _, ev := range filtered {
			if compareEventToCursor(ev, decodedCursor) > 0 {
				seek = append(seek, ev)
			}
		}
		pagedPool = seek
	}

	totalMatched := len(filtered)
	hasMore := len(pagedPool) > limit
	returned := pagedPool
	if hasMore {
		returned = pagedPool[:limit]
	}

	var nextCursor string
	if hasMore && len(returned) > 0 {
		last := returned[len(returned)-1]
		nextCursor = EncodeActivityCursor("page", last.SortUnixNS, last.Seq, last.EventIdentity)
	}

	objectives := buildAgentObjectives(sourceID, input.Agents, tasks, workspaces, canonicalEvents, agentFilter, refNow)

	dims := computeActivityDimensions(objectives, tasks, proofs, knowledge, filtered)

	windowLabel := formatWindowLabel(query.Since, effectiveUntil, frozen)
	signals := buildPulseSignals(windowLabel, tasks, workspaces, proofs, knowledge, filtered, coverage)

	snapshotDigest := computeLiveActivityDigest(sourceID, objectives, returned, signals, effectiveUntil, frozen)

	generatedAt := refNow.Format(time.RFC3339)
	watermark := input.Source.Watermark
	if frozen {
		watermark = "frozen:" + effectiveUntil.Format(time.RFC3339) + ":" + snapshotDigest[len("sha256:"):len("sha256:")+16]
	}

	resp := LiveActivityResponse{
		SchemaVersion: LiveActivitySchemaVersion,
		GeneratedAt:   generatedAt,
		ReadOnly:      true,
		Source: ActivitySource{
			SourceIdentity: sourceID,
			SourceDigest:   sourceDigest,
			Mode:           input.Source.Mode,
			Repository:     input.Source.Repository,
			CheckoutID:     input.Source.CheckoutID,
			SceneScope:     strings.TrimSpace(query.SceneScope),
			Branch:         input.Source.Branch,
			HeadSHA:        input.Source.HeadSHA,
			Freshness:      input.Source.Freshness,
			Watermark:      watermark,
			ReadOnly:       true,
			Notice:         input.Source.Notice,
		},
		Window: ActivityWindow{
			Since:          formatTimeOrEmpty(query.Since),
			Until:          formatTimeOrEmpty(query.Until),
			FreezeAt:       formatTimeOrEmpty(query.FreezeAt),
			Frozen:         frozen,
			EffectiveUntil: formatTimeOrEmpty(effectiveUntil),
			Limit:          limit,
			TotalMatched:   totalMatched,
			Returned:       len(returned),
			HasMore:        hasMore,
			Bounded:        hasMore || coverage.OlderRowsUnchecked,
			Cursor:         strings.TrimSpace(query.Cursor),
			NextCursor:     nextCursor,
			ResumeCursor:   resumeCursor,
			SnapshotDigest: snapshotDigest,
		},
		Filters: ActivityFilters{
			Kinds:    cleanKinds,
			Agent:    strings.TrimSpace(query.Agent),
			Since:    formatTimeOrEmpty(query.Since),
			Until:    formatTimeOrEmpty(query.Until),
			FreezeAt: formatTimeOrEmpty(query.FreezeAt),
			Cursor:   strings.TrimSpace(query.Cursor),
			Limit:    limit,
		},
		Dimensions: dims,
		Coverage:   coverage,
		Objectives: objectives,
		Signals:    signals,
		Events:     returned,
	}
	return resp, nil
}

func BuildLiveActivityFromSnapshot(snap Snapshot, query ActivityQuery) (LiveActivityResponse, error) {
	snap.EnsureNonNilSlices()
	raw := make([]RawActivityEvent, 0, len(snap.Events)+len(snap.Proofs))
	for _, ev := range snap.Events {
		var action *ActionLedgerDetail
		if ev.Payload != nil {
			action = extractActionLedgerFromMap(ev.Payload, ev.EventID, ev.Actor)
		}
		if action == nil && (strings.HasPrefix(strings.ToLower(ev.Kind), "action.") || strings.HasPrefix(strings.ToLower(ev.Kind), "tool.")) {
			action = NormalizeActionLedgerDetail(&ActionLedgerDetail{
				ActionState:     inferActionStateFromEventType(ev.Kind),
				CustodyIdentity: ev.Actor,
				ReceiptRef:      ev.EventID,
			})
		}
		raw = append(raw, RawActivityEvent{
			Origin:       "events",
			RecordID:     ev.EventID,
			Stream:       ev.Stream,
			Seq:          ev.Seq,
			RecordedAt:   ev.TS,
			EventType:    ev.Kind,
			Tier:         ev.Tier,
			Actor:        ev.Actor,
			TaskID:       ev.TaskID,
			Summary:      ev.Summary,
			ActionLedger: action,
		})
	}
	for _, p := range snap.Proofs {
		raw = append(raw, RawActivityEvent{
			Origin:     proofOrigin(p.Kind),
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
	return BuildLiveActivity(LiveActivityInput{
		Source:        snap.Source,
		Tasks:         snap.Tasks,
		Agents:        snap.Agents,
		Workspaces:    snap.Workspaces,
		Proofs:        snap.Proofs,
		Knowledge:     snap.Knowledge,
		EventCoverage: snap.EventCoverage,
		RawEvents:     raw,
	}, query)
}

func FixtureLiveActivity(query ActivityQuery) LiveActivityResponse {
	baseTime := time.Date(2026, 12, 11, 5, 0, 0, 0, time.UTC)
	ts := func(delta time.Duration) string {
		return baseTime.Add(delta).Format(time.RFC3339)
	}
	snap := FixtureSnapshot()
	snap.GeneratedAt = baseTime.Format(time.RFC3339)

	for i := range snap.Tasks {
		snap.Tasks[i].CreatedAt = ts(-time.Duration(6-i) * time.Hour)
		snap.Tasks[i].UpdatedAt = ts(-time.Duration(30-i*4) * time.Minute)
		if snap.Tasks[i].LeaseState == "active" {
			snap.Tasks[i].LeaseExpiresAt = ts(30 * time.Minute)
		} else if snap.Tasks[i].LeaseState == "stale" {
			snap.Tasks[i].LeaseExpiresAt = ts(-10 * time.Minute)
		}
	}

	for i := range snap.Agents {
		snap.Agents[i].LastSeenAt = ts(-time.Duration(i+1) * time.Minute)
		if snap.Agents[i].AgentID == "agent-atlas" {
			snap.Agents[i].Status = "active"
			snap.Agents[i].CurrentTaskID = ""
			snap.Agents[i].CurrentTaskTitle = ""
			snap.Agents[i].LeaseExpiresAt = ""
		}
	}

	snap.Agents = append(snap.Agents, Agent{
		AgentID:          "agent-nova",
		Status:           "active",
		CurrentTaskID:    "",
		CurrentTaskTitle: "",
		WorkspaceBranch:  "",
		LastSeenAt:       ts(-30 * time.Second),
		TrustLevel:       "basic",
	})

	raw := []RawActivityEvent{
		{
			Origin:          "events",
			RecordID:        "evt_fix_4201",
			Stream:          "governance",
			Seq:             4201,
			RecordedAt:      ts(-18 * time.Minute),
			EventType:       "consultation.decision_recorded",
			Tier:            "milestone",
			Actor:           "agent-vega",
			TaskID:          "feat_01dm_migr02",
			WorktreeID:      "ws_vega_migr02",
			WorkspaceBranch: "agent/agent-vega/feat_01dm_migr02-cross-shard",
			Summary:         "Consulted Decapod constitution core/DECAPOD and recorded write-fence decision",
			ProvenanceRefs:  []string{"decision:dec_01dm_control_plane"},
		},
		{
			Origin:          "events",
			RecordID:        "evt_fix_4202",
			Stream:          "work",
			Seq:             4202,
			RecordedAt:      ts(-15 * time.Minute),
			EventType:       "task.handoff",
			Tier:            "milestone",
			Actor:           "agent-atlas",
			TargetAgent:     "agent-vega",
			TaskID:          "feat_01dm_migr02",
			WorktreeID:      "ws_vega_migr02",
			WorkspaceBranch: "agent/agent-vega/feat_01dm_migr02-cross-shard",
			Summary:         "Handed off migration write-fence custody from agent-atlas to agent-vega",
		},
		{
			Origin:          "events",
			RecordID:        "evt_fix_4203",
			Stream:          "work",
			Seq:             4203,
			RecordedAt:      ts(-12 * time.Minute),
			EventType:       "task.blocked",
			Tier:            "milestone",
			Actor:           "agent-orion",
			TaskID:          "code_01dm_reconc04",
			WorktreeID:      "ws_orion_reconc04",
			WorkspaceBranch: "agent/agent-orion/code_01dm_reconc04-policy-envelope",
			Summary:         "Task blocked awaiting migration write-fence dependency feat_01dm_migr02",
		},
		{
			Origin:          "request_dedupe",
			RecordID:        "action_admission_decision:act_denied_01",
			Stream:          "action_ledger",
			Seq:             1,
			RecordedAt:      ts(-10 * time.Minute),
			EventType:       "action.denied",
			Tier:            "milestone",
			Actor:           "agent-orion",
			TaskID:          "code_01dm_reconc04",
			Summary:         "Denied force-push action on protected risk zone schema_immutability",
			ActionLedger: &ActionLedgerDetail{
				ActionState:     "denied",
				AdmissionState:  "denied",
				EffectOutcome:   "denied",
				CausalParentID:  "evt_fix_4203",
				IdempotencyKey:  "idem-orion-force-push-01",
				CustodyIdentity: "agent-orion@ws_orion_reconc04:gen1",
				ReceiptRef:      "rcpt_dactyl_denied_01",
				ReceiptVersion:  "dactyl.action_receipt.v1",
			},
		},
		{
			Origin:          "request_dedupe",
			RecordID:        "action_execution_witness:act_completed_02",
			Stream:          "action_ledger",
			Seq:             2,
			RecordedAt:      ts(-7 * time.Minute),
			EventType:       "action.completed",
			Tier:            "milestone",
			Actor:           "agent-vega",
			TaskID:          "feat_01dm_migr02",
			Summary:         "Completed read-only PG17 migration dry-run witness with verified receipt",
			ActionLedger: &ActionLedgerDetail{
				ActionState:     "completed",
				AdmissionState:  "admitted",
				EffectOutcome:   "completed",
				CausalParentID:  "evt_fix_4202",
				IdempotencyKey:  "idem-vega-pg17-dryrun-02",
				CustodyIdentity: "agent-vega@ws_vega_migr02:gen3",
				ReceiptRef:      "rcpt_dactyl_completed_02",
				ReceiptVersion:  "dactyl.action_receipt.v1",
			},
		},
		{
			Origin:          "request_dedupe",
			RecordID:        "action_reconcile_receipt:act_timeout_03",
			Stream:          "action_ledger",
			Seq:             3,
			RecordedAt:      ts(-5 * time.Minute),
			EventType:       "action.admitted",
			Tier:            "milestone",
			Actor:           "agent-lyra",
			TaskID:          "perf_01dm_pool03",
			Summary:         "Admitted benchmark dispatch timed out before terminal witness; effect outcome unknown",
			ActionLedger: &ActionLedgerDetail{
				ActionState:     "admitted",
				AdmissionState:  "admitted",
				EffectOutcome:   "unknown",
				CausalParentID:  "evt_fix_4202",
				IdempotencyKey:  "idem-lyra-pool-dispatch-03",
				CustodyIdentity: "agent-lyra@ws_lyra_pool03:gen1",
				ReceiptRef:      "rcpt_dactyl_timeout_03",
				ReceiptVersion:  "dactyl.action_receipt.v1",
				DelayedMS:       14500,
				Interrupted:     true,
			},
		},
		{

			Origin:          "request_dedupe",
			RecordID:        "action_execution_witness:act_ooo_04",
			Stream:          "action_ledger",
			Seq:             4,
			RecordedAt:      ts(-8 * time.Minute),
			ObservedAt:      ts(-3 * time.Minute),
			EventType:       "action.completed",
			Tier:            "milestone",
			Actor:           "agent-vega",
			TaskID:          "feat_01dm_migr02",
			Summary:         "Delayed out-of-order witness receipt arrived after subsequent ledger entry",
			ActionLedger: &ActionLedgerDetail{
				ActionState:     "completed",
				AdmissionState:  "admitted",
				EffectOutcome:   "completed",
				CausalParentID:  "action_execution_witness:act_completed_02",
				IdempotencyKey:  "idem-vega-ooo-04",
				CustodyIdentity: "agent-vega@ws_vega_migr02:gen3",
				ReceiptRef:      "rcpt_dactyl_ooo_04",
				ReceiptVersion:  "dactyl.action_receipt.v1",
				DelayedMS:       4200,
				OutOfOrder:      true,
			},
		},
		{
			Origin:          "events",
			RecordID:        "evt_fix_4208",
			Stream:          "proof",
			Seq:             4208,
			RecordedAt:      ts(-2 * time.Minute),
			EventType:       "proof.verified",
			Tier:            "milestone",
			Actor:           "agent-vega",
			TaskID:          "feat_01dm_migr02",
			WorktreeID:      "ws_vega_migr02",
			WorkspaceBranch: "agent/agent-vega/feat_01dm_migr02-cross-shard",
			Summary:         "3-instance PG17 -race proof passed: cutover and rollback verified with 0 lost writes",
		},
		{
			Origin:     "events",
			RecordID:   "evt_fix_4209",
			Stream:     "work",
			Seq:        4209,
			RecordedAt: ts(-30 * time.Second),
			EventType:  "agent.heartbeat",
			Tier:       "heartbeat",
			Actor:      "agent-nova",
			Summary:    "Observed liveness heartbeat from agent-nova (no recorded task/objective)",
		},
	}

	q := query
	if q.Now.IsZero() {
		q.Now = baseTime
	}
	resp, _ := BuildLiveActivity(LiveActivityInput{
		Source:        snap.Source,
		Tasks:         snap.Tasks,
		Agents:        snap.Agents,
		Workspaces:    snap.Workspaces,
		Proofs:        snap.Proofs,
		Knowledge:     snap.Knowledge,
		EventCoverage: snap.EventCoverage,
		RawEvents:     raw,
	}, q)
	return resp
}

func auditCanonicalActivityEvents(events []ActivityEvent, baseCov *EventCoverage) ActivityCoverage {
	cov := ActivityCoverage{
		Gaps:          []EventSequenceGap{},
		StreamWindows: []EventStreamWindow{},
	}
	if baseCov != nil {
		cov.SampledRows = baseCov.SampledRows
		cov.OlderRowsUnchecked = baseCov.OlderRowsUnchecked
		cov.GapCount = baseCov.GapCount
		if len(baseCov.Gaps) > 0 {
			cov.Gaps = append(cov.Gaps, baseCov.Gaps...)
		}
		cov.DuplicateIDs = baseCov.DuplicateIDs
		cov.DuplicatePositions = baseCov.DuplicatePositions
		cov.UnusableRows = baseCov.UnusableRows
		cov.InvalidPayloads = baseCov.InvalidPayloads
		if len(baseCov.StreamWindows) > 0 {
			cov.StreamWindows = append(cov.StreamWindows, baseCov.StreamWindows...)
		}
	}
	if cov.SampledRows < len(events) {
		cov.SampledRows = len(events)
	}

	type idxRef struct {
		idx int
	}
	byStream := make(map[string][]idxRef)
	for i := range events {
		if events[i].Seq > 0 && events[i].Stream != "" {
			key := events[i].Origin + ":" + events[i].Stream
			byStream[key] = append(byStream[key], idxRef{idx: i})
		}
	}

	streamKeys := make([]string, 0, len(byStream))
	for k := range byStream {
		streamKeys = append(streamKeys, k)
	}
	sort.Strings(streamKeys)

	existingGapKey := make(map[string]bool)
	for _, g := range cov.Gaps {
		existingGapKey[fmt.Sprintf("%s:%d:%d", g.Stream, g.First, g.Last)] = true
	}

	for _, sk := range streamKeys {
		refs := byStream[sk]
		sort.Slice(refs, func(i, j int) bool {
			a, b := events[refs[i].idx], events[refs[j].idx]
			if a.Seq != b.Seq {
				return a.Seq < b.Seq
			}
			return a.EventIdentity < b.EventIdentity
		})
		for i := 1; i < len(refs); i++ {
			prev := &events[refs[i-1].idx]
			curr := &events[refs[i].idx]
			if curr.Seq == prev.Seq {
				curr.Anomalies = appendUniqueStr(curr.Anomalies, "duplicate_position")
				cov.DuplicatePositions++
			} else if curr.Seq-prev.Seq > 1 {
				curr.Anomalies = appendUniqueStr(curr.Anomalies, "sequence_gap_before")
				gk := fmt.Sprintf("%s:%d:%d", curr.Stream, prev.Seq+1, curr.Seq-1)
				if !existingGapKey[gk] {
					existingGapKey[gk] = true
					cov.GapCount++
					if len(cov.Gaps) < 24 {
						cov.Gaps = append(cov.Gaps, EventSequenceGap{
							Stream: curr.Stream,
							First:  prev.Seq + 1,
							Last:   curr.Seq - 1,
						})
					}
				}
			}
			if prev.SortUnixNS > 0 && curr.SortUnixNS > 0 && curr.SortUnixNS < prev.SortUnixNS {
				curr.Anomalies = appendUniqueStr(curr.Anomalies, "out_of_order_delivery")
				if curr.ActionLedger != nil {
					curr.ActionLedger.OutOfOrder = true
				}
			}
		}
	}

	for i := range events {
		if events[i].Anomalies == nil {
			events[i].Anomalies = []string{}
		}
		sort.Strings(events[i].Anomalies)
		for _, a := range events[i].Anomalies {
			switch a {
			case "out_of_order_delivery":
				cov.OutOfOrderCount++
			case "delayed_result":
				cov.DelayedCount++
			case "interrupted_process":
				cov.InterruptedCount++
			case "effect_outcome_unknown":
				cov.UnknownOutcomeCount++
			case "duplicate_event":
				cov.DuplicateIDs++
			}
		}
	}
	return cov
}

func buildAgentObjectives(
	sourceID string,
	agents []Agent,
	tasks []Task,
	workspaces []Workspace,
	events []ActivityEvent,
	agentFilter string,
	now time.Time,
) []AgentObjective {
	taskByID := make(map[string]Task, len(tasks))
	tasksByAgent := make(map[string][]Task)
	for _, t := range tasks {
		taskByID[t.ID] = t
		aid := strings.TrimSpace(t.AssignedTo)
		if aid == "" {
			aid = strings.TrimSpace(t.Owner)
		}
		if aid != "" {
			tasksByAgent[aid] = append(tasksByAgent[aid], t)
		}
	}
	wsByAgent := make(map[string][]Workspace)
	for _, w := range workspaces {
		if owner := strings.TrimSpace(w.Owner); owner != "" {
			wsByAgent[owner] = append(wsByAgent[owner], w)
		}
	}
	lastEventByAgent := make(map[string]ActivityEvent)
	for _, ev := range events {
		if ev.Actor != "" && ev.Actor != "decapod" && ev.Actor != "unknown" && ev.Actor != "system" {
			if _, ok := lastEventByAgent[ev.Actor]; !ok {
				lastEventByAgent[ev.Actor] = ev
			}
		}
	}

	agentMap := make(map[string]Agent, len(agents))
	allIDs := make([]string, 0, len(agents))
	seenID := make(map[string]bool)
	addID := func(id string) {
		id = strings.TrimSpace(id)
		if id == "" || id == "decapod" || id == "unknown" || id == "system" {
			return
		}
		if !seenID[id] {
			seenID[id] = true
			allIDs = append(allIDs, id)
		}
	}
	for _, a := range agents {
		addID(a.AgentID)
		agentMap[a.AgentID] = a
	}
	for aid := range tasksByAgent {
		addID(aid)
	}
	for aid := range wsByAgent {
		addID(aid)
	}
	for aid := range lastEventByAgent {
		addID(aid)
	}

	sort.Strings(allIDs)
	out := make([]AgentObjective, 0, len(allIDs))

	for _, aid := range allIDs {
		if agentFilter != "" && !strings.EqualFold(aid, agentFilter) {
			continue
		}
		ag := agentMap[aid]
		presence := strings.TrimSpace(ag.Status)
		if presence == "" {
			presence = "unknown"
		}

		var selectedTask *Task
		if ag.CurrentTaskID != "" {
			if t, ok := taskByID[ag.CurrentTaskID]; ok {
				cp := t
				selectedTask = &cp
			}
		}
		if selectedTask == nil {
			cands := tasksByAgent[aid]
			sort.Slice(cands, func(i, j int) bool {
				ri, rj := taskObjectiveRank(cands[i].Status), taskObjectiveRank(cands[j].Status)
				if ri != rj {
					return ri < rj
				}
				if cands[i].UpdatedAt != cands[j].UpdatedAt {
					return cands[i].UpdatedAt > cands[j].UpdatedAt
				}
				return cands[i].ID < cands[j].ID
			})
			for _, c := range cands {
				st := NormalizeTaskStatus(c.Status)
				if st == "in_progress" || st == "blocked" || c.LeaseState == "active" {
					cp := c
					selectedTask = &cp
					break
				}
			}
		}

		var selectedWS *Workspace
		for _, w := range wsByAgent[aid] {
			if w.RecordKind == "session" {
				continue
			}
			if selectedTask != nil && w.TaskID == selectedTask.ID && w.Status == "active" {
				cp := w
				selectedWS = &cp
				break
			}
			if selectedWS == nil || (selectedWS.Status != "active" && w.Status == "active") {
				cp := w
				selectedWS = &cp
			}
		}

		obj := AgentObjective{
			AgentID:         aid,
			SourceIdentity:  sourceID,
			PresenceStatus:  presence,
			TrustLevel:      ag.TrustLevel,
			ObjectiveStatus: "unknown",
			Objective:       "unknown",
			TaskStatus:      "unknown",
			CustodyState:    "unclaimed",
			WorkspaceBranch: ag.WorkspaceBranch,
			LastSeenAt:      ag.LastSeenAt,
			LeaseExpiresAt:  ag.LeaseExpiresAt,
			ObservedFacts:   []ActivityFact{},
			Hypotheses:      []ActivityHypothesis{},
			ProvenanceRefs:  []string{"agent:" + aid},
			EpistemicNotice: "No explicit task or objective is recorded for this agent; internal thought is not observable.",
		}

		if selectedTask != nil {
			title := strings.TrimSpace(selectedTask.Title)
			anchor := strings.TrimSpace(selectedTask.IntentAnchor)
			if title != "" || anchor != "" {
				obj.ObjectiveStatus = "recorded"
				if title != "" {
					obj.Objective = title
				} else {
					obj.Objective = anchor
				}
				obj.ObjectiveTaskID = selectedTask.ID
				obj.IntentAnchor = anchor
				obj.TaskStatus = NormalizeTaskStatus(selectedTask.Status)
				obj.VerificationState = selectedTask.VerificationState
				obj.LeaseGeneration = int64(selectedTask.LeaseGeneration)
				if selectedTask.LeaseExpiresAt != "" {
					obj.LeaseExpiresAt = selectedTask.LeaseExpiresAt
				}
				obj.EpistemicNotice = "Objective observed from recorded Decapod task; internal agent thought is not observed."
				obj.ProvenanceRefs = appendUniqueStr(obj.ProvenanceRefs, "task:"+selectedTask.ID)
				obj.ObservedFacts = append(obj.ObservedFacts, ActivityFact{
					Category:      "recorded_objective",
					Statement:     fmt.Sprintf("Task %s (%s): %s", selectedTask.ID, obj.TaskStatus, obj.Objective),
					ProvenanceRef: "task:" + selectedTask.ID,
					RecordedAt:    selectedTask.UpdatedAt,
				})
				switch selectedTask.LeaseState {
				case "active":
					obj.CustodyState = "active_lease"
				case "stale":
					obj.CustodyState = "stale_lease"
				}
			}
		} else if strings.TrimSpace(ag.CurrentTaskTitle) != "" && strings.TrimSpace(ag.CurrentTaskID) != "" {
			obj.ObjectiveStatus = "recorded"
			obj.Objective = strings.TrimSpace(ag.CurrentTaskTitle)
			obj.ObjectiveTaskID = strings.TrimSpace(ag.CurrentTaskID)
			obj.TaskStatus = "in_progress"
			obj.EpistemicNotice = "Objective observed from recorded agent task binding; internal agent thought is not observed."
			obj.ProvenanceRefs = appendUniqueStr(obj.ProvenanceRefs, "task:"+obj.ObjectiveTaskID)
			obj.ObservedFacts = append(obj.ObservedFacts, ActivityFact{
				Category:      "recorded_objective",
				Statement:     fmt.Sprintf("Task %s: %s", obj.ObjectiveTaskID, obj.Objective),
				ProvenanceRef: "task:" + obj.ObjectiveTaskID,
				RecordedAt:    ag.LastSeenAt,
			})
		}

		if selectedWS != nil {
			obj.WorktreeID = selectedWS.ID
			if selectedWS.Branch != "" {
				obj.WorkspaceBranch = selectedWS.Branch
			}
			if selectedWS.LeaseGeneration > 0 {
				obj.LeaseGeneration = selectedWS.LeaseGeneration
			}
			if selectedWS.CustodyState == "conflicting_bindings" {
				obj.CustodyState = "conflicting_bindings"
			} else if selectedWS.Status == "active" {
				obj.CustodyState = "active_lease"
			} else if selectedWS.Status == "retired" && obj.CustodyState == "unclaimed" {
				obj.CustodyState = "retired"
			}
			obj.ProvenanceRefs = appendUniqueStr(obj.ProvenanceRefs, "workspace:"+selectedWS.ID)
			obj.ObservedFacts = append(obj.ObservedFacts, ActivityFact{
				Category:      "worktree_custody",
				Statement:     fmt.Sprintf("Worktree %s on branch %s (custody=%s)", selectedWS.ID, obj.WorkspaceBranch, obj.CustodyState),
				ProvenanceRef: "workspace:" + selectedWS.ID,
				RecordedAt:    selectedWS.UpdatedAt,
			})
		}

		if ev, ok := lastEventByAgent[aid]; ok {
			if obj.LastSeenAt == "" || ev.RecordedAt > obj.LastSeenAt {
				obj.LastSeenAt = ev.RecordedAt
			}
			obj.ProvenanceRefs = appendUniqueStr(obj.ProvenanceRefs, ev.EventIdentity)
			obj.ObservedFacts = append(obj.ObservedFacts, ActivityFact{
				Category:      "latest_observed_event",
				Statement:     fmt.Sprintf("%s: %s", ev.EventType, ev.Summary),
				ProvenanceRef: ev.EventIdentity,
				RecordedAt:    ev.RecordedAt,
			})
		}

		if obj.LastSeenAt != "" && obj.PresenceStatus == "unknown" {
			if t, err := time.Parse(time.RFC3339, obj.LastSeenAt); err == nil {
				age := now.Sub(t)
				if age < 0 {
					age = 0
				}
				switch {
				case age <= 5*time.Minute:
					obj.PresenceStatus = "active"
				case age <= 15*time.Minute:
					obj.PresenceStatus = "idle"
				default:
					obj.PresenceStatus = "stale"
				}
			}
		}
		out = append(out, obj)
	}

	sort.Slice(out, func(i, j int) bool {
		pi, pj := presenceRank(out[i].PresenceStatus), presenceRank(out[j].PresenceStatus)
		if pi != pj {
			return pi < pj
		}
		return out[i].AgentID < out[j].AgentID
	})
	return out
}

func computeActivityDimensions(
	objectives []AgentObjective,
	tasks []Task,
	proofs []Proof,
	knowledge []KnowledgeItem,
	events []ActivityEvent,
) ActivityDimensions {
	d := ActivityDimensions{
		ActivityEvents: len(events),
	}
	for _, o := range objectives {
		if o.PresenceStatus == "active" {
			d.ActiveAgents++
		}
		if o.ObjectiveStatus == "unknown" {
			d.UnknownObjectiveAgents++
		}
	}
	for _, t := range tasks {
		st := NormalizeTaskStatus(t.Status)
		if st == "done" || st == "closed" {
			d.CompletedTasks++
			if t.VerificationState == "verified" {
				d.VerifiedTasks++
			} else {
				d.ClaimedUnverifiedTasks++
			}
		}
		if st == "blocked" {
			d.HumanAttentionCount++
		}
	}
	for _, p := range proofs {
		if p.Status == "failed" {
			d.FailedProofs++
			d.HumanAttentionCount++
		}
	}
	for _, k := range knowledge {
		if k.Kind == "obligation" && strings.EqualFold(k.Status, "open") {
			d.HumanAttentionCount++
		}
	}
	for _, ev := range events {
		if ev.ActionLedger != nil {
			switch ev.ActionLedger.EffectOutcome {
			case "unknown":
				d.ActionUnknownOutcomes++
			case "denied":
				d.ActionDeniedCount++
			case "completed":
				d.ActionCompletedCount++
			}
		}
	}
	return d
}

func buildPulseSignals(
	windowLabel string,
	tasks []Task,
	workspaces []Workspace,
	proofs []Proof,
	knowledge []KnowledgeItem,
	events []ActivityEvent,
	cov ActivityCoverage,
) []PulseSignal {
	signals := []PulseSignal{}

	failedRefs := []string{}
	checkTotal := 0
	for _, p := range proofs {
		checkTotal++
		if p.Status == "failed" {
			failedRefs = appendUniqueStr(failedRefs, p.ID)
		}
	}
	for _, ev := range events {
		if ev.ActionLedger != nil {
			checkTotal++
			if ev.ActionLedger.EffectOutcome == "failed" || ev.ActionLedger.EffectOutcome == "denied" {
				failedRefs = appendUniqueStr(failedRefs, ev.EventIdentity)
			}
		}
	}
	if len(failedRefs) > 0 {
		signals = append(signals, PulseSignal{
			SignalID:       "sig:failed_checks",
			Kind:           "recurring_failed_checks",
			Dimension:      "assurance",
			Severity:       "high",
			Title:          fmt.Sprintf("%d failed or denied check/action records", len(failedRefs)),
			Summary:        "Observed failed proofs or denied/failed tool actions within the active time window.",
			TimeWindow:     windowLabel,
			Numerator:      len(failedRefs),
			Denominator:    max(checkTotal, len(failedRefs)),
			ProvenanceRefs: capSlice(failedRefs, 12),
			Uncertainty:    coverageUncertaintyNote(cov),
		})
	}

	unverifiedRefs := []string{}
	completedCount := 0
	for _, t := range tasks {
		st := NormalizeTaskStatus(t.Status)
		if st == "done" || st == "closed" {
			completedCount++
			if t.VerificationState != "verified" {
				unverifiedRefs = appendUniqueStr(unverifiedRefs, "task:"+t.ID)
			}
		}
	}
	for _, p := range proofs {
		if p.Status == "stale" {
			unverifiedRefs = appendUniqueStr(unverifiedRefs, "proof:"+p.ID)
		}
	}
	if len(unverifiedRefs) > 0 {
		signals = append(signals, PulseSignal{
			SignalID:       "sig:stale_or_missing_proof",
			Kind:           "stale_or_missing_proof",
			Dimension:      "assurance",
			Severity:       "medium",
			Title:          fmt.Sprintf("%d completed tasks or proofs lack current verified binding", len(unverifiedRefs)),
			Summary:        "Completed tasks without current-head proof or historical stale proof records remain explicitly unverified.",
			TimeWindow:     windowLabel,
			Numerator:      len(unverifiedRefs),
			Denominator:    max(completedCount+len(proofs), len(unverifiedRefs)),
			ProvenanceRefs: capSlice(unverifiedRefs, 12),
			Uncertainty:    "Evaluated strictly against observed candidate bindings; unbound records stay unverified.",
		})
	}

	handoffRefs := []string{}
	for _, ev := range events {
		if ev.ActivityKind == "handoff" {
			handoffRefs = appendUniqueStr(handoffRefs, ev.EventIdentity)
		}
	}
	for _, w := range workspaces {
		if w.CustodyState == "conflicting_bindings" || w.CustodyState == "superseded" {
			handoffRefs = appendUniqueStr(handoffRefs, "workspace:"+w.ID)
		}
	}
	if len(handoffRefs) > 0 {
		signals = append(signals, PulseSignal{
			SignalID:       "sig:contention_or_handoff",
			Kind:           "contention_or_handoff",
			Dimension:      "activity",
			Severity:       "medium",
			Title:          fmt.Sprintf("%d custody handoffs or binding contentions", len(handoffRefs)),
			Summary:        "Observed explicit task handoffs, superseded bindings, or conflicting worktree custody.",
			TimeWindow:     windowLabel,
			Numerator:      len(handoffRefs),
			Denominator:    max(len(workspaces)+len(events), len(handoffRefs)),
			ProvenanceRefs: capSlice(handoffRefs, 12),
			Uncertainty:    "Derived only from explicit handoff events and custody records; temporal proximity is never treated as causality.",
		})
	}

	decisionRefs := []string{}
	for _, t := range tasks {
		if NormalizeTaskStatus(t.Status) == "blocked" {
			decisionRefs = appendUniqueStr(decisionRefs, "task:"+t.ID)
		}
	}
	for _, k := range knowledge {
		if k.Kind == "obligation" && strings.EqualFold(k.Status, "open") {
			decisionRefs = appendUniqueStr(decisionRefs, "obligation:"+k.ID)
		}
	}
	if len(decisionRefs) > 0 {
		signals = append(signals, PulseSignal{
			SignalID:       "sig:unresolved_decisions",
			Kind:           "unresolved_decisions",
			Dimension:      "human_attention",
			Severity:       "high",
			Title:          fmt.Sprintf("%d blocked tasks or open obligations require attention", len(decisionRefs)),
			Summary:        "Blocked tasks and open governance obligations tracked separately from raw activity volume.",
			TimeWindow:     windowLabel,
			Numerator:      len(decisionRefs),
			Denominator:    max(len(tasks)+len(knowledge), len(decisionRefs)),
			ProvenanceRefs: capSlice(decisionRefs, 12),
			Uncertainty:    "Reflects recorded task/obligation state at observation time.",
		})
	}

	unknownActionRefs := []string{}
	totalActions := 0
	for _, ev := range events {
		if ev.ActionLedger != nil {
			totalActions++
			if ev.ActionLedger.EffectOutcome == "unknown" || ev.ActionLedger.Interrupted {
				unknownActionRefs = appendUniqueStr(unknownActionRefs, ev.EventIdentity)
			}
		}
	}
	if len(unknownActionRefs) > 0 {
		signals = append(signals, PulseSignal{
			SignalID:       "sig:action_outcome_unknown",
			Kind:           "action_outcome_unknown",
			Dimension:      "assurance",
			Severity:       "high",
			Title:          fmt.Sprintf("%d action ledger records have unknown or interrupted effect outcomes", len(unknownActionRefs)),
			Summary:        "Admission or execution start without confirmed terminal receipt never implies a completed effect.",
			TimeWindow:     windowLabel,
			Numerator:      len(unknownActionRefs),
			Denominator:    max(totalActions, len(unknownActionRefs)),
			ProvenanceRefs: capSlice(unknownActionRefs, 12),
			Uncertainty:    "Requires independent readback or reconcile receipt to resolve.",
		})
	}

	anomalyCount := cov.GapCount + cov.DuplicateIDs + cov.DuplicatePositions + cov.OutOfOrderCount
	if anomalyCount > 0 {
		gapRefs := []string{}
		for _, g := range cov.Gaps {
			gapRefs = appendUniqueStr(gapRefs, fmt.Sprintf("gap:%s:%d-%d", g.Stream, g.First, g.Last))
		}
		for _, ev := range events {
			if len(ev.Anomalies) > 0 {
				gapRefs = appendUniqueStr(gapRefs, ev.EventIdentity)
			}
		}
		signals = append(signals, PulseSignal{
			SignalID:       "sig:event_history_gap",
			Kind:           "event_history_gap",
			Dimension:      "assurance",
			Severity:       "medium",
			Title:          fmt.Sprintf("%d chronology anomalies (gaps=%d, duplicates=%d, out_of_order=%d)", anomalyCount, cov.GapCount, cov.DuplicateIDs+cov.DuplicatePositions, cov.OutOfOrderCount),
			Summary:        "Sequence gaps, duplicate deliveries, or out-of-order timestamps detected and preserved without invented states.",
			TimeWindow:     windowLabel,
			Numerator:      anomalyCount,
			Denominator:    max(cov.SampledRows, anomalyCount),
			ProvenanceRefs: capSlice(gapRefs, 12),
			Uncertainty:    coverageUncertaintyNote(cov),
		})
	}

	return signals
}

func computeLiveActivityDigest(
	sourceID string,
	objectives []AgentObjective,
	events []ActivityEvent,
	signals []PulseSignal,
	effectiveUntil time.Time,
	frozen bool,
) string {
	payload := struct {
		SourceID       string           `json:"source_id"`
		Frozen         bool             `json:"frozen"`
		EffectiveUntil string           `json:"effective_until,omitempty"`
		Objectives     []AgentObjective `json:"objectives"`
		Events         []ActivityEvent  `json:"events"`
		Signals        []PulseSignal    `json:"signals"`
	}{
		SourceID:       sourceID,
		Frozen:         frozen,
		EffectiveUntil: formatTimeOrEmpty(effectiveUntil),
		Objectives:     objectives,
		Events:         events,
		Signals:        signals,
	}
	raw, _ := json.Marshal(payload)
	sum := sha256.Sum256(raw)
	return "sha256:" + hex.EncodeToString(sum[:])
}

func sortActivityEventsDesc(events []ActivityEvent) {
	sort.Slice(events, func(i, j int) bool {
		if events[i].SortUnixNS != events[j].SortUnixNS {
			return events[i].SortUnixNS > events[j].SortUnixNS
		}
		if events[i].Seq != events[j].Seq {
			return events[i].Seq > events[j].Seq
		}
		return events[i].EventIdentity > events[j].EventIdentity
	})
}

func compareEventToCursor(ev ActivityEvent, cur ActivityCursor) int {
	if ev.SortUnixNS != cur.UnixNS {
		if ev.SortUnixNS > cur.UnixNS {
			return 1
		}
		return -1
	}
	if ev.Seq != cur.Seq {
		if ev.Seq > cur.Seq {
			return 1
		}
		return -1
	}
	if ev.EventIdentity != cur.EventIdentity {
		if ev.EventIdentity > cur.EventIdentity {
			return 1
		}
		return -1
	}
	return 0
}

func filterTasksForFreeze(tasks []Task, cutoff time.Time, frozen bool) []Task {
	if !frozen || cutoff.IsZero() {
		return tasks
	}
	cutNS := cutoff.UnixNano()
	out := make([]Task, 0, len(tasks))
	for _, t := range tasks {
		if _, ns := parseNormalizedTS(t.CreatedAt); ns > 0 && ns > cutNS {
			continue
		}
		out = append(out, t)
	}
	return out
}

func filterWorkspacesForFreeze(workspaces []Workspace, cutoff time.Time, frozen bool) []Workspace {
	if !frozen || cutoff.IsZero() {
		return workspaces
	}
	cutNS := cutoff.UnixNano()
	out := make([]Workspace, 0, len(workspaces))
	for _, w := range workspaces {
		if _, ns := parseNormalizedTS(w.UpdatedAt); ns > 0 && ns > cutNS {
			continue
		}
		out = append(out, w)
	}
	return out
}

func filterProofsForFreeze(proofs []Proof, cutoff time.Time, frozen bool) []Proof {
	if !frozen || cutoff.IsZero() {
		return proofs
	}
	cutNS := cutoff.UnixNano()
	out := make([]Proof, 0, len(proofs))
	for _, p := range proofs {
		if _, ns := parseNormalizedTS(p.RecordedAt); ns > 0 && ns > cutNS {
			continue
		}
		out = append(out, p)
	}
	return out
}

func filterKnowledgeForFreeze(items []KnowledgeItem, cutoff time.Time, frozen bool) []KnowledgeItem {
	if !frozen || cutoff.IsZero() {
		return items
	}
	cutNS := cutoff.UnixNano()
	out := make([]KnowledgeItem, 0, len(items))
	for _, k := range items {
		if _, ns := parseNormalizedTS(k.UpdatedAt); ns > 0 && ns > cutNS {
			continue
		}
		out = append(out, k)
	}
	return out
}

func parseNormalizedTS(raw string) (string, int64) {
	s := strings.TrimSpace(raw)
	if s == "" {
		return "", 0
	}
	if strings.HasSuffix(s, "Z") {
		num := strings.TrimSuffix(s, "Z")
		if secs, err := strconv.ParseInt(num, 10, 64); err == nil && secs > 1_000_000_000 {
			t := time.Unix(secs, 0).UTC()
			return t.Format(time.RFC3339), t.UnixNano()
		}
	}
	if secs, err := strconv.ParseInt(s, 10, 64); err == nil && secs > 1_000_000_000 {
		t := time.Unix(secs, 0).UTC()
		return t.Format(time.RFC3339), t.UnixNano()
	}
	for _, layout := range []string{time.RFC3339Nano, time.RFC3339, "2006-01-02 15:04:05"} {
		if t, err := time.Parse(layout, s); err == nil {
			u := t.UTC()
			if u.Nanosecond() != 0 {
				return u.Format(time.RFC3339Nano), u.UnixNano()
			}
			return u.Format(time.RFC3339), u.UnixNano()
		}
	}
	return s, 0
}

func normalizeRFC3339OrEmpty(raw string) string {
	norm, _ := parseNormalizedTS(raw)
	return norm
}

func formatTimeOrEmpty(t time.Time) string {
	if t.IsZero() {
		return ""
	}
	u := t.UTC()
	if u.Nanosecond() != 0 {
		return u.Format(time.RFC3339Nano)
	}
	return u.Format(time.RFC3339)
}

func formatWindowLabel(since, until time.Time, frozen bool) string {
	s := formatTimeOrEmpty(since)
	u := formatTimeOrEmpty(until)
	switch {
	case frozen && s != "":
		return fmt.Sprintf("frozen %s .. %s", s, u)
	case frozen:
		return fmt.Sprintf("frozen <= %s", u)
	case s != "" && u != "":
		return fmt.Sprintf("%s .. %s", s, u)
	case s != "":
		return fmt.Sprintf(">= %s", s)
	case u != "":
		return fmt.Sprintf("<= %s", u)
	default:
		return "observed_window"
	}
}

func coverageUncertaintyNote(cov ActivityCoverage) string {
	if cov.OlderRowsUnchecked {
		return fmt.Sprintf("Sampled %d rows; older rows outside sample window are unchecked.", cov.SampledRows)
	}
	return fmt.Sprintf("Observed across %d sampled rows.", cov.SampledRows)
}

func taskObjectiveRank(st string) int {
	switch NormalizeTaskStatus(st) {
	case "in_progress":
		return 0
	case "blocked":
		return 1
	case "open":
		return 2
	default:
		return 3
	}
}

func presenceRank(st string) int {
	switch st {
	case "active":
		return 0
	case "idle":
		return 1
	case "stale":
		return 2
	default:
		return 3
	}
}

func proofOrigin(kind string) string {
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

func inferActionStateFromEventType(evType string) string {
	et := strings.ToLower(strings.TrimSpace(evType))
	switch {
	case strings.Contains(et, "denied") || strings.Contains(et, "reject"):
		return "denied"
	case strings.Contains(et, "completed") || strings.Contains(et, "succeeded"):
		return "completed"
	case strings.Contains(et, "failed") || strings.Contains(et, "error"):
		return "failed"
	case strings.Contains(et, "started"):
		return "started"
	case strings.Contains(et, "admitted"):
		return "admitted"
	case strings.Contains(et, "proposed"):
		return "proposed"
	default:
		return "unknown"
	}
}

func extractActionLedgerFromMap(m map[string]any, fallbackReceipt, fallbackActor string) *ActionLedgerDetail {
	if len(m) == 0 {
		return nil
	}
	state := mapFirstString(m, "action_state", "decision", "witness_state", "execution_state")
	outcome := mapFirstString(m, "effect_outcome", "outcome", "result_state")
	parent := mapFirstString(m, "causal_parent_id", "parent_event_id", "parent_request_id", "causal_parent")
	idem := mapFirstString(m, "idempotency_key", "request_idempotency_key")
	receipt := mapFirstString(m, "receipt_ref", "receipt_id", "immutable_receipt_ref")
	if state == "" && outcome == "" && parent == "" && idem == "" && receipt == "" {
		return nil
	}
	if receipt == "" {
		receipt = fallbackReceipt
	}
	custody := mapFirstString(m, "custody_identity", "custody_ref", "actor")
	if custody == "" {
		custody = fallbackActor
	}
	var delayedMS int64
	if v, ok := m["delayed_ms"].(float64); ok && v > 0 {
		delayedMS = int64(v)
	} else if v, ok := m["delay_ms"].(float64); ok && v > 0 {
		delayedMS = int64(v)
	}
	interrupted, _ := m["interrupted"].(bool)
	if timedOut, _ := m["timed_out"].(bool); timedOut {
		interrupted = true
	}
	outOfOrder, _ := m["out_of_order"].(bool)
	if deliveredOOO, _ := m["delivered_out_of_order"].(bool); deliveredOOO {
		outOfOrder = true
	}
	return NormalizeActionLedgerDetail(&ActionLedgerDetail{
		ActionState:     state,
		AdmissionState:  mapFirstString(m, "admission_state", "admission"),
		EffectOutcome:   outcome,
		CausalParentID:  parent,
		IdempotencyKey:  idem,
		CustodyIdentity: custody,
		ReceiptRef:      receipt,
		ReceiptVersion:  mapFirstString(m, "receipt_version", "schema_version"),
		DelayedMS:       delayedMS,
		Interrupted:     interrupted,
		OutOfOrder:      outOfOrder,
	})
}

func mapFirstString(m map[string]any, keys ...string) string {
	for _, k := range keys {
		if v, ok := m[k]; ok {
			if s, ok := v.(string); ok && strings.TrimSpace(s) != "" {
				return strings.TrimSpace(s)
			}
		}
	}
	return ""
}

func appendUniqueStr(slice []string, item string) []string {
	item = strings.TrimSpace(item)
	if item == "" {
		return slice
	}
	for _, existing := range slice {
		if existing == item {
			return slice
		}
	}
	return append(slice, item)
}

func capSlice(in []string, maxLen int) []string {
	if len(in) <= maxLen {
		return in
	}
	return in[:maxLen]
}
