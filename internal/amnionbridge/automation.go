package amnionbridge

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"sort"
	"strings"
	"time"
)

const (
	AutomationProxySchemaVersion        = "darkmatter.amnion_automation_proxy.v1"
	AutomationRuleSchemaVersion         = "darkmatter.automation_rule.v1"
	AutomationPreviewSchemaVersion      = "darkmatter.automation_preview.v1"
	AutomationOccurrenceSchemaVersion   = "darkmatter.automation_occurrence.v1"
	PrerequisiteResolutionSchemaVersion = "darkmatter.scoped_prerequisite_resolution.v1"

	minPollCadenceSeconds = 60
	maxPollCadenceSeconds = 86400
	maxRuleConcurrency    = 16
	maxRuleRetries        = 5
)

var (
	safeRuleIDRe         = regexp.MustCompile(`^[a-zA-Z0-9._:-]{1,128}$`)
	safeEffectiveRevRe   = regexp.MustCompile(`^[a-zA-Z0-9._/@~^-]{4,128}$`)
	safePrerequisiteIDRe = regexp.MustCompile(`^[a-zA-Z0-9._:-]{1,160}$`)
)

type AutomationEventFilter struct {
	Labels         []string `json:"labels,omitempty"`
	Assignee       string   `json:"assignee,omitempty"`
	BranchPattern  string   `json:"branch_pattern,omitempty"`
	OnlyOptInLabel bool     `json:"only_opt_in_label"`
}

type AutomationSourceSpec struct {
	Kind                  string                `json:"kind"` // github_issue | recurring_schedule | synthetic_ci_incident
	RepoID                string                `json:"repo_id"`
	RepoSlug              string                `json:"repo_slug,omitempty"`
	EventType             string                `json:"event_type"`
	Filter                AutomationEventFilter `json:"filter"`
	PollCadenceSeconds    int                   `json:"poll_cadence_seconds,omitempty"`
	ETagOrCursorSupported bool                  `json:"etag_or_cursor_supported"`
	RateLimitBackoff      bool                  `json:"rate_limit_backoff"`
	NoIdlePerRepoWorker   bool                  `json:"no_idle_per_repo_worker"`
}

type AutomationScheduleSpec struct {
	Timezone                string `json:"timezone"`
	CronOrInterval          string `json:"cron_or_interval"`
	NextRunAt               string `json:"next_run_at,omitempty"`
	MissedRunPolicy         string `json:"missed_run_policy"` // skip | coalesce_latest | catch_up_on_host_resume
	CoalescingWindowSeconds int    `json:"coalescing_window_seconds,omitempty"`
}

type AutomationResourceLimits struct {
	MaxCPUMillis int     `json:"max_cpu_millis,omitempty"`
	MaxMemoryMB  int     `json:"max_memory_mb,omitempty"`
	MaxDiskMB    int     `json:"max_disk_mb,omitempty"`
	MaxCostUSD   float64 `json:"max_cost_usd,omitempty"`
}

type AutomationRetryPolicy struct {
	MaxRetries            int  `json:"max_retries"`
	InitialBackoffSeconds int  `json:"initial_backoff_seconds,omitempty"`
	MaxBackoffSeconds     int  `json:"max_backoff_seconds,omitempty"`
	NoSilentReexecution   bool `json:"no_silent_reexecution"`
}

type AutomationEscalationPolicy struct {
	EscalateToOwner string `json:"escalate_to_owner,omitempty"`
	OnBlockerOnly   bool   `json:"on_blocker_only"`
}

type AutomationExecutionPolicy struct {
	AllowedAgentProfile string                     `json:"allowed_agent_profile"`
	Concurrency         int                        `json:"concurrency"`
	DeadlineSeconds     int                        `json:"deadline_seconds"`
	ResourceLimits      AutomationResourceLimits   `json:"resource_limits"`
	Retry               AutomationRetryPolicy      `json:"retry"`
	Escalation          AutomationEscalationPolicy `json:"escalation"`
}

// AutomationRuleConfig is the versioned, scoped rule schema validated by Darkmatter's
// thin fail-closed automation control proxy (#139). Darkmatter never schedules or stores
// durable tasks locally; Clack (#149) and Amnion (#49) own persistent wake/intake.
type AutomationRuleConfig struct {
	SchemaVersion            string                    `json:"schema_version"`
	RuleID                   string                    `json:"rule_id"`
	Version                  int                       `json:"version"`
	EffectiveRevision        string                    `json:"effective_revision"`
	Owner                    string                    `json:"owner"`
	Enabled                  bool                      `json:"enabled"`
	LifecycleState           string                    `json:"lifecycle_state"` // active | paused | disabled | cancelled | revoked
	ExplicitAuthorizationRef string                    `json:"explicit_authorization_ref,omitempty"`
	Source                   AutomationSourceSpec      `json:"source"`
	Schedule                 *AutomationScheduleSpec   `json:"schedule,omitempty"`
	Execution                AutomationExecutionPolicy `json:"execution"`
}

type AutomationSampleEvent struct {
	EventID                 string            `json:"event_id"`
	RepoID                  string            `json:"repo_id"`
	RepoSlug                string            `json:"repo_slug,omitempty"`
	EventType               string            `json:"event_type"`
	PayloadSHA256           string            `json:"payload_sha256,omitempty"`
	PayloadSummary          string            `json:"payload_summary,omitempty"`
	Labels                  []string          `json:"labels,omitempty"`
	Assignee                string            `json:"assignee,omitempty"`
	OccurredAt              string            `json:"occurred_at,omitempty"`
	ObservedGrantActive     *bool             `json:"observed_grant_active,omitempty"`
	PriorEventIDs           []string          `json:"prior_event_ids,omitempty"`
	PriorPayloadByEventID   map[string]string `json:"prior_payload_by_event_id,omitempty"`
	ActiveConcurrentRuns    int               `json:"active_concurrent_runs,omitempty"`
	HostShutdownDuringWindow bool             `json:"host_shutdown_during_window,omitempty"`
	HostResumedAt           string            `json:"host_resumed_at,omitempty"`
	UIClosedDuringWindow    bool              `json:"ui_closed_during_window,omitempty"`
	PriorAttemptFailed      bool              `json:"prior_attempt_failed,omitempty"`
}

type AutomationPreviewRequest struct {
	Rule        AutomationRuleConfig  `json:"rule"`
	SampleEvent AutomationSampleEvent `json:"sample_event"`
}

type AutomationPreviewResult struct {
	SchemaVersion           string   `json:"schema_version"`
	DryRun                  bool     `json:"dry_run"`
	Dispatched              bool     `json:"dispatched"`
	WritesPerformed         int      `json:"writes_performed"`
	EstimatedCostUSD        float64  `json:"estimated_cost_usd"`
	GrantsAuthority         bool     `json:"grants_authority"`
	LocalSchedulerCreated   bool     `json:"local_scheduler_created"`
	LocalTaskStoreCreated   bool     `json:"local_task_store_created"`
	RuleID                  string   `json:"rule_id"`
	RuleVersion             int      `json:"rule_version"`
	EventID                 string   `json:"event_id"`
	Decision                string   `json:"decision"`
	WouldEmitIntent         bool     `json:"would_emit_intent"`
	DedupApplied            bool     `json:"dedup_applied"`
	PayloadChanged          bool     `json:"payload_changed"`
	NoSilentReexecution     bool     `json:"no_silent_reexecution"`
	HostShutdownCatchUpMode string   `json:"host_shutdown_catch_up_mode,omitempty"`
	UIClosureImpact         string   `json:"ui_closure_impact,omitempty"`
	Reasons                 []string `json:"reasons"`
}

type AutomationControlRequest struct {
	RuleID                   string `json:"rule_id"`
	RepoID                   string `json:"repo_id"`
	Action                   string `json:"action"` // enable | pause | resume | cancel
	ExpectedVersion          int    `json:"expected_version"`
	EffectiveRevision        string `json:"effective_revision"`
	ExplicitAuthorizationRef string `json:"explicit_authorization_ref,omitempty"`
	Actor                    string `json:"actor"`
	Reason                   string `json:"reason,omitempty"`
}

type OccurrenceTimestamp struct {
	At       string `json:"at,omitempty"`
	Timezone string `json:"timezone,omitempty"`
	Status   string `json:"status"` // scheduled | paused | unknown | unsupported
}

type OccurrenceObservation struct {
	ObservedAt   string `json:"observed_at,omitempty"`
	SourceKind   string `json:"source_kind,omitempty"`
	ETagOrCursor string `json:"etag_or_cursor,omitempty"`
	EventID      string `json:"event_id,omitempty"`
	Status       string `json:"status"` // observed | idle | offline | unsupported | unknown
}

type OccurrenceStageRef struct {
	ID            string `json:"id,omitempty"`
	Status        string `json:"status"`
	RevisionSHA   string `json:"revision_sha,omitempty"`
	RecordedAt    string `json:"recorded_at,omitempty"`
	GrantsControl bool   `json:"grants_authority"`
}

type OccurrenceRunRef struct {
	RunID                 string `json:"run_id,omitempty"`
	Attempt               int    `json:"attempt,omitempty"`
	State                 string `json:"state"` // running | exited | failed | cancelled | idle | unknown
	AgentProfile          string `json:"agent_profile,omitempty"`
	StartedAt             string `json:"started_at,omitempty"`
	EndedAt               string `json:"ended_at,omitempty"`
	ProvesVerification    bool   `json:"proves_verification"`
}

type OccurrenceBlockerRef struct {
	Present          bool   `json:"present"`
	Kind             string `json:"kind,omitempty"` // typed_external_prerequisite | waiting_for_authority | revoked_grant | concurrency_contention | failure
	PrerequisiteID   string `json:"prerequisite_id,omitempty"`
	Summary          string `json:"summary,omitempty"`
	RequiredRevision string `json:"required_revision,omitempty"`
}

type OccurrenceVerificationRef struct {
	Status          string `json:"status"` // verified | failed | stale | pending | unverified | unknown
	ReceiptID       string `json:"receipt_id,omitempty"`
	CandidateSHA    string `json:"candidate_sha,omitempty"`
	ExactMatch      bool   `json:"exact_match"`
	VerifiedAt      string `json:"verified_at,omitempty"`
	IndependentOnly bool   `json:"independent_only"`
}

type OccurrencePublicationRef struct {
	Status       string `json:"status"` // published | pending | blocked | not_requested | unknown
	TargetRef    string `json:"target_ref,omitempty"`
	CandidateSHA string `json:"candidate_sha,omitempty"`
	PublishedAt  string `json:"published_at,omitempty"`
}

type OccurrenceDedupState struct {
	DuplicateEventsSuppressed int  `json:"duplicate_events_suppressed"`
	ChangedPayloadEvents      int  `json:"changed_payload_events"`
	NoSilentReexecution       bool `json:"no_silent_reexecution"`
}

type MissedOccurrenceRecord struct {
	ScheduledAt string `json:"scheduled_at"`
	Cause       string `json:"cause"` // host_shutdown | rule_paused | rate_limited | revoked_grant
	Disposition string `json:"disposition"` // skipped | coalesced | caught_up_after_host_resume | pending_host_resume
}

type UIClosedVsHostShutdownState struct {
	UIClosedIntervals                 int  `json:"ui_closed_intervals"`
	HostShutdownIntervals             int  `json:"host_shutdown_intervals"`
	UIClosureTriggersCatchUp          bool `json:"ui_closure_triggers_catch_up"`
	CatchUpAppliesOnlyAfterHostResume bool `json:"catch_up_applies_only_after_host_resume"`
}

type OccurrenceResourceUse struct {
	ElapsedMs    *int64   `json:"elapsed_ms,omitempty"`
	InputTokens  *int64   `json:"input_tokens,omitempty"`
	OutputTokens *int64   `json:"output_tokens,omitempty"`
	CostUSD      *float64 `json:"cost_usd,omitempty"`
	Status       string   `json:"status"` // observed | estimated | unknown
}

type AutomationOccurrenceReadback struct {
	SchemaVersion           string                      `json:"schema_version"`
	RuleID                  string                      `json:"rule_id"`
	RepoID                  string                      `json:"repo_id"`
	Availability            string                      `json:"availability"` // available | unsupported | unavailable | offline | unknown
	GrantsAuthority         bool                        `json:"grants_authority"`
	LocalSchedulerCreated   bool                        `json:"local_scheduler_created"`
	LocalTaskStoreCreated   bool                        `json:"local_task_store_created"`
	NextDue                 *OccurrenceTimestamp        `json:"next_due,omitempty"`
	LastObservation         *OccurrenceObservation      `json:"last_observation,omitempty"`
	CandidateIntent         *OccurrenceStageRef         `json:"candidate_intent,omitempty"`
	AdmittedTask            *OccurrenceStageRef         `json:"admitted_task,omitempty"`
	ActualRun               *OccurrenceRunRef           `json:"actual_run,omitempty"`
	GenuineBlocker          *OccurrenceBlockerRef       `json:"genuine_blocker,omitempty"`
	IndependentVerification *OccurrenceVerificationRef  `json:"independent_verification,omitempty"`
	PublicationReadback     *OccurrencePublicationRef   `json:"publication_readback,omitempty"`
	Dedup                   OccurrenceDedupState        `json:"dedup"`
	MissedOccurrences       []MissedOccurrenceRecord    `json:"missed_occurrences"`
	UIClosedVsHostShutdown  UIClosedVsHostShutdownState `json:"ui_closed_vs_host_shutdown"`
	ResourceUse             *OccurrenceResourceUse      `json:"resource_use,omitempty"`
	Notice                  string                      `json:"notice,omitempty"`
}

type ScopedPrerequisiteSpec struct {
	PrerequisiteID      string    `json:"prerequisite_id"`
	Kind                string    `json:"kind"` // external_credentials | external_service_access | external_approval_token | target_repository_access
	RepoID              string    `json:"repo_id"`
	TaskID              string    `json:"task_id"`
	ExpectedRevisionSHA string    `json:"expected_revision_sha"`
	Scope               string    `json:"scope"`
	ExpiresAt           time.Time `json:"expires_at"`
	AlreadyResolved     bool      `json:"already_resolved,omitempty"`
	SeenReplyIDs        []string  `json:"seen_reply_ids,omitempty"`
}

type PrerequisiteResolutionRequest struct {
	ReplyID                      string `json:"reply_id"`
	PrerequisiteID               string `json:"prerequisite_id"`
	RepoID                       string `json:"repo_id"`
	TaskID                       string `json:"task_id"`
	RevisionSHA                  string `json:"revision_sha"`
	Scope                        string `json:"scope"`
	Actor                        string `json:"actor"`
	ResolutionNote               string `json:"resolution_note,omitempty"`
	RequestBlanketAuthority      bool   `json:"request_blanket_authority,omitempty"`
	RequestVerificationAuthority bool   `json:"request_verification_authority,omitempty"`
}

type PrerequisiteResolutionDecision struct {
	SchemaVersion               string `json:"schema_version"`
	Accepted                    bool   `json:"accepted"`
	Code                        string `json:"code"`
	Reason                      string `json:"reason"`
	PrerequisiteID              string `json:"prerequisite_id"`
	ReplyID                     string `json:"reply_id,omitempty"`
	ResolvedScopeOnly           bool   `json:"resolved_scope_only"`
	GrantsExecutionAuthority    bool   `json:"grants_execution_authority"`
	GrantsVerificationAuthority bool   `json:"grants_verification_authority"`
	GrantsBlanketAuthority      bool   `json:"grants_blanket_authority"`
}

func ValidateAutomationRule(rule AutomationRuleConfig, allowedRepoIDs map[string]bool) error {
	if rule.SchemaVersion != "" && rule.SchemaVersion != AutomationRuleSchemaVersion {
		return fmt.Errorf("unsupported schema_version %q (expected %s)", rule.SchemaVersion, AutomationRuleSchemaVersion)
	}
	if !safeRuleIDRe.MatchString(strings.TrimSpace(rule.RuleID)) {
		return errors.New("rule_id must match ^[a-zA-Z0-9._:-]{1,128}$")
	}
	if rule.Version < 1 {
		return errors.New("version must be >= 1")
	}
	if !safeEffectiveRevRe.MatchString(strings.TrimSpace(rule.EffectiveRevision)) {
		return errors.New("effective_revision is required and must be a valid revision identifier")
	}
	if strings.TrimSpace(rule.Owner) == "" {
		return errors.New("owner is required")
	}
	switch strings.ToLower(strings.TrimSpace(rule.LifecycleState)) {
	case "active", "paused", "disabled", "cancelled", "revoked":
	case "":
		if rule.Enabled {
			return errors.New("lifecycle_state is required when enabled=true")
		}
	default:
		return fmt.Errorf("invalid lifecycle_state %q", rule.LifecycleState)
	}
	if (rule.Enabled || strings.EqualFold(strings.TrimSpace(rule.LifecycleState), "active")) &&
		strings.TrimSpace(rule.ExplicitAuthorizationRef) == "" {
		return errors.New("explicit_authorization_ref is required to activate or enable a rule")
	}
	if strings.EqualFold(strings.TrimSpace(rule.LifecycleState), "revoked") && rule.Enabled {
		return errors.New("revoked rule cannot be enabled")
	}

	repoID := strings.TrimSpace(rule.Source.RepoID)
	if !safeRepoIDRe.MatchString(repoID) {
		return errors.New("source.repo_id is invalid")
	}
	if allowedRepoIDs != nil && !allowedRepoIDs[repoID] {
		return fmt.Errorf("source.repo_id %q is outside allowed repositories", repoID)
	}

	sourceKind := strings.ToLower(strings.TrimSpace(rule.Source.Kind))
	switch sourceKind {
	case "github_issue":
		if rule.Source.PollCadenceSeconds < minPollCadenceSeconds || rule.Source.PollCadenceSeconds > maxPollCadenceSeconds {
			return fmt.Errorf("github_issue poll_cadence_seconds must be between %d and %d", minPollCadenceSeconds, maxPollCadenceSeconds)
		}
		if !rule.Source.Filter.OnlyOptInLabel && len(rule.Source.Filter.Labels) == 0 && strings.TrimSpace(rule.Source.Filter.Assignee) == "" {
			return errors.New("github_issue source requires explicit opt-in label or assignee filter")
		}
	case "recurring_schedule":
		if rule.Schedule == nil {
			return errors.New("recurring_schedule requires schedule configuration")
		}
	case "synthetic_ci_incident":
		if strings.TrimSpace(rule.Source.EventType) == "" {
			return errors.New("synthetic_ci_incident requires source.event_type")
		}
	default:
		return fmt.Errorf("unsupported source.kind %q (supported: github_issue, recurring_schedule, synthetic_ci_incident)", rule.Source.Kind)
	}

	if rule.Schedule != nil {
		tz := strings.TrimSpace(rule.Schedule.Timezone)
		if tz == "" {
			return errors.New("schedule.timezone is required")
		}
		if _, err := time.LoadLocation(tz); err != nil {
			return fmt.Errorf("invalid schedule.timezone %q: %w", tz, err)
		}
		if strings.TrimSpace(rule.Schedule.CronOrInterval) == "" {
			return errors.New("schedule.cron_or_interval is required")
		}
		switch strings.ToLower(strings.TrimSpace(rule.Schedule.MissedRunPolicy)) {
		case "skip", "coalesce_latest", "catch_up_on_host_resume":
		default:
			return fmt.Errorf("invalid schedule.missed_run_policy %q", rule.Schedule.MissedRunPolicy)
		}
		if rule.Schedule.CoalescingWindowSeconds < 0 || rule.Schedule.CoalescingWindowSeconds > maxPollCadenceSeconds {
			return errors.New("schedule.coalescing_window_seconds out of bounds")
		}
	}

	if strings.TrimSpace(rule.Execution.AllowedAgentProfile) == "" {
		return errors.New("execution.allowed_agent_profile is required")
	}
	if rule.Execution.Concurrency < 1 || rule.Execution.Concurrency > maxRuleConcurrency {
		return fmt.Errorf("execution.concurrency must be between 1 and %d", maxRuleConcurrency)
	}
	if rule.Execution.DeadlineSeconds < 10 || rule.Execution.DeadlineSeconds > 86400 {
		return errors.New("execution.deadline_seconds must be between 10 and 86400")
	}
	if rule.Execution.Retry.MaxRetries < 0 || rule.Execution.Retry.MaxRetries > maxRuleRetries {
		return fmt.Errorf("execution.retry.max_retries must be between 0 and %d", maxRuleRetries)
	}
	if rule.Execution.ResourceLimits.MaxCostUSD < 0 || rule.Execution.ResourceLimits.MaxCPUMillis < 0 ||
		rule.Execution.ResourceLimits.MaxMemoryMB < 0 || rule.Execution.ResourceLimits.MaxDiskMB < 0 {
		return errors.New("execution.resource_limits must be non-negative")
	}
	return nil
}

// PreviewRuleEvaluation performs a zero-dispatch, zero-write, zero-cost dry-run evaluation
// of a representative event against a versioned rule (#139).
func PreviewRuleEvaluation(req AutomationPreviewRequest, allowedRepoIDs map[string]bool) AutomationPreviewResult {
	res := AutomationPreviewResult{
		SchemaVersion:         AutomationPreviewSchemaVersion,
		DryRun:                true,
		Dispatched:            false,
		WritesPerformed:       0,
		EstimatedCostUSD:      0,
		GrantsAuthority:       false,
		LocalSchedulerCreated: false,
		LocalTaskStoreCreated: false,
		RuleID:                strings.TrimSpace(req.Rule.RuleID),
		RuleVersion:           req.Rule.Version,
		EventID:               strings.TrimSpace(req.SampleEvent.EventID),
		NoSilentReexecution:   true,
		Reasons:               []string{},
	}

	if err := ValidateAutomationRule(req.Rule, allowedRepoIDs); err != nil {
		res.Decision = "rejected_invalid_rule"
		res.Reasons = append(res.Reasons, err.Error())
		return res
	}

	ev := req.SampleEvent
	if strings.TrimSpace(ev.EventID) == "" {
		res.Decision = "rejected_missing_event_id"
		res.Reasons = append(res.Reasons, "sample_event.event_id is required for deterministic dedup preview")
		return res
	}

	if strings.TrimSpace(ev.RepoID) != strings.TrimSpace(req.Rule.Source.RepoID) {
		res.Decision = "rejected_wrong_repo"
		res.Reasons = append(res.Reasons, fmt.Sprintf("event repo %q does not match rule repo %q", ev.RepoID, req.Rule.Source.RepoID))
		return res
	}
	if allowedRepoIDs != nil && !allowedRepoIDs[strings.TrimSpace(ev.RepoID)] {
		res.Decision = "rejected_wrong_repo"
		res.Reasons = append(res.Reasons, fmt.Sprintf("event repo %q is outside authorized repository scope", ev.RepoID))
		return res
	}

	// Distinguish UI closure from host shutdown cleanly (#139)
	if ev.UIClosedDuringWindow && !ev.HostShutdownDuringWindow {
		res.UIClosureImpact = "ui_closed_service_unaffected"
		res.Reasons = append(res.Reasons, "UI closure does not pause Clack/Amnion intake or trigger synthetic catch-up.")
	}
	if ev.HostShutdownDuringWindow {
		policy := "skip"
		if req.Rule.Schedule != nil && strings.TrimSpace(req.Rule.Schedule.MissedRunPolicy) != "" {
			policy = strings.ToLower(strings.TrimSpace(req.Rule.Schedule.MissedRunPolicy))
		}
		if strings.TrimSpace(ev.HostResumedAt) == "" {
			res.HostShutdownCatchUpMode = "host_still_offline_no_catchup"
			res.Decision = "deferred_host_offline"
			res.Reasons = append(res.Reasons, "Host shutdown interval has not resumed; catch-up qualifies only when host resumes.")
			return res
		}
		switch policy {
		case "skip":
			res.HostShutdownCatchUpMode = "skipped_per_policy"
			res.Decision = "skipped_missed_during_host_shutdown"
			res.Reasons = append(res.Reasons, "Host resumed after shutdown; missed occurrence skipped per missed_run_policy=skip.")
			return res
		case "coalesce_latest":
			res.HostShutdownCatchUpMode = "coalesce_latest_on_host_resume"
			res.Reasons = append(res.Reasons, "Host resumed after shutdown; missed intervals coalesced to latest occurrence.")
		case "catch_up_on_host_resume":
			res.HostShutdownCatchUpMode = "catch_up_on_host_resume"
			res.Reasons = append(res.Reasons, "Host resumed after shutdown; bounded catch-up permitted under kernel admission.")
		}
	}

	state := strings.ToLower(strings.TrimSpace(req.Rule.LifecycleState))
	if state == "revoked" || (ev.ObservedGrantActive != nil && !*ev.ObservedGrantActive) {
		res.Decision = "blocked_revoked_grant"
		res.Reasons = append(res.Reasons, "Rule or upstream authorization grant is revoked; rule stays inert with zero execution.")
		return res
	}
	if !req.Rule.Enabled || state == "paused" || state == "cancelled" || state == "disabled" {
		if state == "" {
			state = "disabled"
		}
		res.Decision = "inert_rule_" + state
		res.Reasons = append(res.Reasons, fmt.Sprintf("Rule is %s; deliberate pause/cancel/disable prevents any silent execution.", state))
		return res
	}

	// Failure without changed input must never silently re-execute
	if ev.PriorAttemptFailed && req.Rule.Execution.Retry.MaxRetries == 0 {
		res.Decision = "blocked_prior_failure_no_silent_reexecution"
		res.Reasons = append(res.Reasons, "Prior attempt failed and max_retries=0; refusing silent re-execution.")
		return res
	}

	// Deduplication & changed-payload detection
	payloadHash := strings.TrimSpace(ev.PayloadSHA256)
	if payloadHash == "" && ev.PayloadSummary != "" {
		sum := sha256.Sum256([]byte(ev.PayloadSummary))
		payloadHash = hex.EncodeToString(sum[:])
	}
	if priorHash, hadPriorHash := ev.PriorPayloadByEventID[ev.EventID]; hadPriorHash {
		if priorHash == payloadHash {
			res.DedupApplied = true
			res.Decision = "deduplicated_no_reexecution"
			res.Reasons = append(res.Reasons, "Exact event_id and payload digest already observed; suppressed without re-execution.")
			return res
		}
		res.PayloadChanged = true
		res.Decision = "changed_payload_requires_fresh_admission"
		res.Reasons = append(res.Reasons, "Same event_id arrived with modified payload digest; requires fresh kernel admission rather than silent replay.")
		return res
	}
	for _, seen := range ev.PriorEventIDs {
		if strings.TrimSpace(seen) == ev.EventID {
			res.DedupApplied = true
			res.Decision = "deduplicated_no_reexecution"
			res.Reasons = append(res.Reasons, "Event ID already observed; deduplicated with zero silent re-execution.")
			return res
		}
	}

	// Filter match for github_issue sources
	if strings.EqualFold(req.Rule.Source.Kind, "github_issue") {
		if len(req.Rule.Source.Filter.Labels) > 0 {
			matchedLabel := false
			evLabelSet := make(map[string]bool, len(ev.Labels))
			for _, l := range ev.Labels {
				evLabelSet[strings.ToLower(strings.TrimSpace(l))] = true
			}
			for _, reqLabel := range req.Rule.Source.Filter.Labels {
				if evLabelSet[strings.ToLower(strings.TrimSpace(reqLabel))] {
					matchedLabel = true
					break
				}
			}
			if !matchedLabel {
				res.Decision = "filtered_out_label_mismatch"
				res.Reasons = append(res.Reasons, "Event labels do not satisfy rule opt-in label filter.")
				return res
			}
		}
		if wantAssignee := strings.TrimSpace(req.Rule.Source.Filter.Assignee); wantAssignee != "" &&
			!strings.EqualFold(wantAssignee, strings.TrimSpace(ev.Assignee)) {
			res.Decision = "filtered_out_assignee_mismatch"
			res.Reasons = append(res.Reasons, "Event assignee does not match rule filter.")
			return res
		}
	}

	// Concurrent service contention
	if ev.ActiveConcurrentRuns >= req.Rule.Execution.Concurrency {
		res.Decision = "deferred_concurrency_contention"
		res.Reasons = append(res.Reasons, fmt.Sprintf("Active concurrent runs (%d) reached rule concurrency cap (%d); deferring cleanly.", ev.ActiveConcurrentRuns, req.Rule.Execution.Concurrency))
		return res
	}

	res.Decision = "would_emit_candidate_intent"
	res.WouldEmitIntent = true
	res.Reasons = append(res.Reasons, "Dry-run matched rule filters; upstream Amnion/Clack would submit a candidate intent under current Decapod kernel admission without implicit authority.")
	return res
}

func ValidateAutomationControl(req AutomationControlRequest, allowedRepoIDs map[string]bool) error {
	if !safeRuleIDRe.MatchString(strings.TrimSpace(req.RuleID)) {
		return errors.New("invalid rule_id")
	}
	repoID := strings.TrimSpace(req.RepoID)
	if !safeRepoIDRe.MatchString(repoID) {
		return errors.New("invalid repo_id")
	}
	if allowedRepoIDs != nil && !allowedRepoIDs[repoID] {
		return fmt.Errorf("repo_id %q is outside authorized repository scope", repoID)
	}
	action := strings.ToLower(strings.TrimSpace(req.Action))
	switch action {
	case "enable", "pause", "resume", "cancel":
	default:
		return fmt.Errorf("unsupported control action %q (use enable|pause|resume|cancel)", req.Action)
	}
	if req.ExpectedVersion < 1 {
		return errors.New("expected_version must be >= 1 for optimistic concurrency")
	}
	if strings.TrimSpace(req.Actor) == "" {
		return errors.New("actor is required")
	}
	if (action == "enable" || action == "resume") && strings.TrimSpace(req.ExplicitAuthorizationRef) == "" {
		return errors.New("explicit_authorization_ref is required for enable/resume")
	}
	return nil
}

// EvaluateScopedPrerequisiteResolution enforces that a human action resolves ONLY
// the exact scoped prerequisite and NEVER confers blanket execution or verification authority (#139).
func EvaluateScopedPrerequisiteResolution(spec ScopedPrerequisiteSpec, req PrerequisiteResolutionRequest, now time.Time) PrerequisiteResolutionDecision {
	if now.IsZero() {
		now = time.Now().UTC()
	}
	out := PrerequisiteResolutionDecision{
		SchemaVersion:               PrerequisiteResolutionSchemaVersion,
		Accepted:                    false,
		PrerequisiteID:              strings.TrimSpace(req.PrerequisiteID),
		ReplyID:                     strings.TrimSpace(req.ReplyID),
		ResolvedScopeOnly:           false,
		GrantsExecutionAuthority:    false,
		GrantsVerificationAuthority: false,
		GrantsBlanketAuthority:      false,
	}

	if !safePrerequisiteIDRe.MatchString(strings.TrimSpace(req.PrerequisiteID)) || strings.TrimSpace(req.ReplyID) == "" || strings.TrimSpace(req.Actor) == "" {
		out.Code = "rejected_invalid_request"
		out.Reason = "prerequisite_id, reply_id, and actor are required."
		return out
	}
	if req.RequestBlanketAuthority || req.RequestVerificationAuthority {
		out.Code = "rejected_blanket_authority_forbidden"
		out.Reason = "A prerequisite reply resolves only the exact scoped prerequisite and never grants blanket execution or verification authority."
		return out
	}
	if strings.TrimSpace(req.PrerequisiteID) != strings.TrimSpace(spec.PrerequisiteID) {
		out.Code = "rejected_wrong_prerequisite"
		out.Reason = "Reply targets a different prerequisite_id than the active scoped blocker."
		return out
	}
	if spec.AlreadyResolved {
		out.Code = "rejected_duplicate_reply"
		out.Reason = "Prerequisite was already resolved; duplicate reply rejected."
		return out
	}
	for _, seen := range spec.SeenReplyIDs {
		if strings.TrimSpace(seen) == strings.TrimSpace(req.ReplyID) {
			out.Code = "rejected_duplicate_reply"
			out.Reason = "Duplicate reply_id was already processed."
			return out
		}
	}
	if !spec.ExpiresAt.IsZero() && !now.Before(spec.ExpiresAt) {
		out.Code = "rejected_stale_prerequisite"
		out.Reason = "Scoped prerequisite has expired; refresh current canonical state before responding."
		return out
	}
	if strings.TrimSpace(req.RepoID) != strings.TrimSpace(spec.RepoID) ||
		strings.TrimSpace(req.TaskID) != strings.TrimSpace(spec.TaskID) ||
		strings.TrimSpace(req.Scope) != strings.TrimSpace(spec.Scope) {
		out.Code = "rejected_scope_drift"
		out.Reason = "Reply repo, task, or scope does not match the active scoped prerequisite."
		return out
	}
	if strings.TrimSpace(spec.ExpectedRevisionSHA) != "" &&
		!strings.EqualFold(strings.TrimSpace(req.RevisionSHA), strings.TrimSpace(spec.ExpectedRevisionSHA)) {
		out.Code = "rejected_revision_drift"
		out.Reason = fmt.Sprintf("Reply revision %q drifted from expected revision %q.", req.RevisionSHA, spec.ExpectedRevisionSHA)
		return out
	}

	out.Accepted = true
	out.Code = "resolved_scoped_prerequisite"
	out.Reason = "Exact scoped prerequisite satisfied without conferring execution, verification, or blanket authority."
	out.ResolvedScopeOnly = true
	return out
}

// NormalizeAutomationOccurrenceJSON enforces separated occurrence readback fields and
// ensures upstream payloads cannot grant implicit authority or promote run completion to verification.
func NormalizeAutomationOccurrenceJSON(raw []byte) []byte {
	var parsed map[string]any
	if err := json.Unmarshal(raw, &parsed); err != nil || parsed == nil {
		return raw
	}
	parsed["grants_authority"] = false
	parsed["local_scheduler_created"] = false
	parsed["local_task_store_created"] = false
	if items, ok := parsed["occurrences"].([]any); ok {
		for _, it := range items {
			if m, ok := it.(map[string]any); ok {
				normalizeSingleOccurrenceMap(m)
			}
		}
	} else {
		normalizeSingleOccurrenceMap(parsed)
	}
	out, err := json.Marshal(parsed)
	if err != nil {
		return raw
	}
	return out
}

func normalizeSingleOccurrenceMap(m map[string]any) {
	m["grants_authority"] = false
	m["local_scheduler_created"] = false
	m["local_task_store_created"] = false
	if run, ok := m["actual_run"].(map[string]any); ok {
		run["proves_verification"] = false
	}
	if ci, ok := m["candidate_intent"].(map[string]any); ok {
		ci["grants_authority"] = false
	}
	if at, ok := m["admitted_task"].(map[string]any); ok {
		at["grants_authority"] = false
	}
	if iv, ok := m["independent_verification"].(map[string]any); ok {
		iv["independent_only"] = true
	}
	if dedup, ok := m["dedup"].(map[string]any); ok {
		dedup["no_silent_reexecution"] = true
	}
	if ui, ok := m["ui_closed_vs_host_shutdown"].(map[string]any); ok {
		ui["ui_closure_triggers_catch_up"] = false
		ui["catch_up_applies_only_after_host_resume"] = true
	}
}

func (b *Bridge) allowedRepoIDSet() map[string]bool {
	if b == nil || b.opts.RepoResolver == nil {
		return nil
	}
	targets := b.opts.RepoResolver.ListRepoRoots()
	set := make(map[string]bool, len(targets)+1)
	for _, t := range targets {
		if strings.TrimSpace(t.ID) != "" {
			set[strings.TrimSpace(t.ID)] = true
		}
	}
	return set
}

func (b *Bridge) writeAutomationFailClosed(w http.ResponseWriter, statusCode int, availability, code, message string) {
	writeJSON(w, statusCode, map[string]any{
		"schema_version":           AutomationProxySchemaVersion,
		"available":                false,
		"status":                   availability, // unsupported | unavailable
		"error":                    code,
		"message":                  message,
		"grants_authority":         false,
		"local_scheduler_created":  false,
		"local_task_store_created": false,
		"rules":                    []any{},
		"occurrences":              []any{},
	})
}

func (b *Bridge) proxyAutomationUpstream(w http.ResponseWriter, r *http.Request, method, upstreamPath string, query url.Values, body []byte, transform func([]byte) []byte) {
	child, err := b.ensurePincherRunning(r.Context())
	if err != nil {
		b.writeAutomationFailClosed(w, http.StatusServiceUnavailable, "unavailable", "automation_upstream_unavailable", "Upstream Amnion/Clack automation runtime is unavailable; Darkmatter does not run a local fallback scheduler.")
		return
	}

	targetURL := child.baseURL + upstreamPath
	if len(query) > 0 {
		targetURL += "?" + query.Encode()
	}
	var bodyReader io.Reader
	if body != nil {
		bodyReader = strings.NewReader(string(body))
	}
	upReq, err := http.NewRequestWithContext(r.Context(), method, targetURL, bodyReader)
	if err != nil {
		b.writeAutomationFailClosed(w, http.StatusInternalServerError, "unavailable", "automation_proxy_error", "Unable to prepare upstream automation request.")
		return
	}
	upReq.Header.Set("Authorization", "Bearer "+child.bearerToken)
	upReq.Header.Set("Accept", "application/json")
	if body != nil {
		upReq.Header.Set("Content-Type", "application/json")
	}

	upResp, err := b.httpClient.Do(upReq)
	if err != nil {
		b.writeAutomationFailClosed(w, http.StatusServiceUnavailable, "unavailable", "automation_upstream_unreachable", "Upstream Amnion/Clack automation endpoint did not respond; failing closed.")
		return
	}
	defer upResp.Body.Close()

	if upResp.StatusCode == http.StatusNotFound || upResp.StatusCode == http.StatusMethodNotAllowed || upResp.StatusCode == http.StatusNotImplemented {
		b.writeAutomationFailClosed(w, http.StatusNotImplemented, "unsupported", "automation_endpoint_unsupported", "Installed upstream Pincher/Amnion runtime does not expose this automation contract; upgrade upstream rather than adding a local scheduler.")
		return
	}

	raw, err := io.ReadAll(io.LimitReader(upResp.Body, 4<<20))
	if err != nil {
		b.writeAutomationFailClosed(w, http.StatusBadGateway, "unavailable", "automation_upstream_read_error", "Failed reading upstream automation response.")
		return
	}
	if transform != nil && upResp.StatusCode >= 200 && upResp.StatusCode < 300 {
		raw = transform(raw)
	}
	ct := upResp.Header.Get("Content-Type")
	if ct == "" {
		ct = "application/json; charset=utf-8"
	}
	w.Header().Set("Content-Type", ct)
	w.WriteHeader(upResp.StatusCode)
	_, _ = w.Write(raw)
}

func (b *Bridge) handleAutomationRoute(w http.ResponseWriter, r *http.Request, subpath string) {
	tail := strings.TrimPrefix(subpath, "/automation")
	if tail == "" || tail == "/" {
		writeJSONError(w, http.StatusNotFound, "not_found", "Automation proxy route not found.")
		return
	}

	switch {
	case tail == "/rules":
		if r.Method == http.MethodGet {
			repoID := strings.TrimSpace(r.URL.Query().Get("repo"))
			q := url.Values{}
			if repoID != "" {
				_, canonRoot, status, code, msg := b.resolveAllowedRepo(repoID)
				if status != http.StatusOK {
					writeJSONError(w, status, code, msg)
					return
				}
				q.Set("repo", canonRoot)
				q.Set("repo_id", repoID)
			}
			b.proxyAutomationUpstream(w, r, http.MethodGet, "/v1/automation/rules", q, nil, nil)
			return
		}
		if r.Method == http.MethodPost {
			raw, err := io.ReadAll(io.LimitReader(r.Body, maxRequestBodyBytes+1))
			if err != nil || len(raw) > maxRequestBodyBytes {
				writeJSONError(w, http.StatusBadRequest, "invalid_request_body", "Unable to read automation rule payload.")
				return
			}
			var rule AutomationRuleConfig
			if err := json.Unmarshal(raw, &rule); err != nil {
				writeJSONError(w, http.StatusBadRequest, "invalid_json", "Invalid automation rule JSON.")
				return
			}
			if rule.SchemaVersion == "" {
				rule.SchemaVersion = AutomationRuleSchemaVersion
			}
			_, canonRoot, status, code, msg := b.resolveAllowedRepo(rule.Source.RepoID)
			if status != http.StatusOK {
				writeJSONError(w, status, code, msg)
				return
			}
			if err := ValidateAutomationRule(rule, b.allowedRepoIDSet()); err != nil {
				writeJSONError(w, http.StatusBadRequest, "invalid_automation_rule", err.Error())
				return
			}
			forwardPayload, _ := json.Marshal(map[string]any{
				"rule":      rule,
				"repo_root": canonRoot,
			})
			b.proxyAutomationUpstream(w, r, http.MethodPost, "/v1/automation/rules", nil, forwardPayload, nil)
			return
		}
		w.Header().Set("Allow", "GET, POST")
		writeJSONError(w, http.StatusMethodNotAllowed, "method_not_allowed", "Use GET or POST for /api/amnion/v1/automation/rules.")
		return

	case tail == "/preview":
		if r.Method != http.MethodPost {
			w.Header().Set("Allow", "POST")
			writeJSONError(w, http.StatusMethodNotAllowed, "method_not_allowed", "Use POST for /api/amnion/v1/automation/preview.")
			return
		}
		raw, err := io.ReadAll(io.LimitReader(r.Body, maxRequestBodyBytes+1))
		if err != nil || len(raw) > maxRequestBodyBytes {
			writeJSONError(w, http.StatusBadRequest, "invalid_request_body", "Unable to read preview payload.")
			return
		}
		var req AutomationPreviewRequest
		if err := json.Unmarshal(raw, &req); err != nil {
			writeJSONError(w, http.StatusBadRequest, "invalid_json", "Invalid automation preview JSON.")
			return
		}
		if req.Rule.SchemaVersion == "" {
			req.Rule.SchemaVersion = AutomationRuleSchemaVersion
		}
		res := PreviewRuleEvaluation(req, b.allowedRepoIDSet())
		writeJSON(w, http.StatusOK, res)
		return

	case tail == "/occurrences":
		if r.Method != http.MethodGet {
			w.Header().Set("Allow", "GET")
			writeJSONError(w, http.StatusMethodNotAllowed, "method_not_allowed", "Use GET for /api/amnion/v1/automation/occurrences.")
			return
		}
		repoID := strings.TrimSpace(r.URL.Query().Get("repo"))
		q := url.Values{}
		if repoID != "" {
			_, canonRoot, status, code, msg := b.resolveAllowedRepo(repoID)
			if status != http.StatusOK {
				writeJSONError(w, status, code, msg)
				return
			}
			q.Set("repo", canonRoot)
			q.Set("repo_id", repoID)
		}
		if rid := strings.TrimSpace(r.URL.Query().Get("rule_id")); rid != "" {
			if !safeRuleIDRe.MatchString(rid) {
				writeJSONError(w, http.StatusBadRequest, "invalid_rule_id", "Invalid rule_id filter.")
				return
			}
			q.Set("rule_id", rid)
		}
		b.proxyAutomationUpstream(w, r, http.MethodGet, "/v1/automation/occurrences", q, nil, NormalizeAutomationOccurrenceJSON)
		return

	case tail == "/prerequisites/resolve":
		if r.Method != http.MethodPost {
			w.Header().Set("Allow", "POST")
			writeJSONError(w, http.StatusMethodNotAllowed, "method_not_allowed", "Use POST for /api/amnion/v1/automation/prerequisites/resolve.")
			return
		}
		raw, err := io.ReadAll(io.LimitReader(r.Body, maxRequestBodyBytes+1))
		if err != nil || len(raw) > maxRequestBodyBytes {
			writeJSONError(w, http.StatusBadRequest, "invalid_request_body", "Unable to read prerequisite resolution payload.")
			return
		}
		var payload struct {
			Spec    *ScopedPrerequisiteSpec       `json:"spec,omitempty"`
			Request PrerequisiteResolutionRequest `json:"request"`
		}
		if err := json.Unmarshal(raw, &payload); err != nil {
			writeJSONError(w, http.StatusBadRequest, "invalid_json", "Invalid prerequisite resolution JSON.")
			return
		}
		req := payload.Request
		if req.RequestBlanketAuthority || req.RequestVerificationAuthority {
			writeJSONError(w, http.StatusForbidden, "rejected_blanket_authority_forbidden", "Prerequisite resolution never confers blanket execution or verification authority.")
			return
		}
		_, canonRoot, status, code, msg := b.resolveAllowedRepo(req.RepoID)
		if status != http.StatusOK {
			writeJSONError(w, status, code, msg)
			return
		}
		if payload.Spec != nil {
			dec := EvaluateScopedPrerequisiteResolution(*payload.Spec, req, time.Now().UTC())
			if !dec.Accepted {
				codeHTTP := http.StatusConflict
				if dec.Code == "rejected_invalid_request" {
					codeHTTP = http.StatusBadRequest
				} else if dec.Code == "rejected_stale_prerequisite" {
					codeHTTP = http.StatusGone
				}
				writeJSON(w, codeHTTP, dec)
				return
			}
		} else if !safePrerequisiteIDRe.MatchString(strings.TrimSpace(req.PrerequisiteID)) || strings.TrimSpace(req.ReplyID) == "" || strings.TrimSpace(req.Actor) == "" {
			writeJSONError(w, http.StatusBadRequest, "rejected_invalid_request", "prerequisite_id, reply_id, and actor are required.")
			return
		}
		forwardPayload, _ := json.Marshal(map[string]any{
			"request":   req,
			"repo_root": canonRoot,
		})
		b.proxyAutomationUpstream(w, r, http.MethodPost, "/v1/automation/prerequisites/resolve", nil, forwardPayload, nil)
		return

	case strings.HasPrefix(tail, "/rules/"):
		rest := strings.TrimPrefix(tail, "/rules/")
		parts := strings.Split(strings.Trim(rest, "/"), "/")
		if len(parts) != 2 || !safeRuleIDRe.MatchString(parts[0]) {
			writeJSONError(w, http.StatusNotFound, "not_found", "Unknown automation rule route.")
			return
		}
		if r.Method != http.MethodPost {
			w.Header().Set("Allow", "POST")
			writeJSONError(w, http.StatusMethodNotAllowed, "method_not_allowed", "Use POST for automation rule lifecycle controls.")
			return
		}
		ruleID, action := parts[0], strings.ToLower(parts[1])
		raw, err := io.ReadAll(io.LimitReader(r.Body, maxRequestBodyBytes+1))
		if err != nil || len(raw) > maxRequestBodyBytes {
			writeJSONError(w, http.StatusBadRequest, "invalid_request_body", "Unable to read automation control payload.")
			return
		}
		var ctrl AutomationControlRequest
		if len(strings.TrimSpace(string(raw))) > 0 {
			if err := json.Unmarshal(raw, &ctrl); err != nil {
				writeJSONError(w, http.StatusBadRequest, "invalid_json", "Invalid automation control JSON.")
				return
			}
		}
		ctrl.RuleID = ruleID
		ctrl.Action = action
		_, canonRoot, status, code, msg := b.resolveAllowedRepo(ctrl.RepoID)
		if status != http.StatusOK {
			writeJSONError(w, status, code, msg)
			return
		}
		if err := ValidateAutomationControl(ctrl, b.allowedRepoIDSet()); err != nil {
			writeJSONError(w, http.StatusBadRequest, "invalid_automation_control", err.Error())
			return
		}
		forwardPayload, _ := json.Marshal(map[string]any{
			"control":   ctrl,
			"repo_root": canonRoot,
		})
		b.proxyAutomationUpstream(w, r, http.MethodPost, "/v1/automation/rules/"+url.PathEscape(ruleID)+"/"+action, nil, forwardPayload, nil)
		return
	}

	writeJSONError(w, http.StatusNotFound, "not_found", "Automation proxy route not found.")
}

func sortedRuleKeys(m map[string]bool) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}
