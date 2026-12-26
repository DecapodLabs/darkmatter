package server

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/DecapodLabs/darkmatter/internal/snapshot"
	"github.com/DecapodLabs/darkmatter/internal/workstation"
	_ "modernc.org/sqlite"
)

const (
	CrossHarnessSchemaVersion     = "darkmatter.cross_harness_sessions.v1"
	CrossHarnessRoutePath         = "/api/v1/sessions/cross-harness"
	defaultCrossHarnessSpanLimit  = 100
	maxCrossHarnessSpanLimit      = 500
	maxCrossHarnessObsFileBytes   = 8 * 1024 * 1024
	maxCrossHarnessSummaryLen     = 180
	maxCrossHarnessGapSpanIDs     = 16
	crossHarnessAuthorityBoundary = "read_only_observation_never_authorizes_work"
)

var (
	safeCrossHarnessFilterRe = regexp.MustCompile(`^[a-zA-Z0-9._:@/-]{1,128}$`)
	safeCrossHarnessRevRe    = regexp.MustCompile(`^[0-9a-fA-F]{7,64}$`)
	safeCrossHarnessQueryRe  = regexp.MustCompile(`^[^\x00-\x1f]{0,160}$`)
)

// CrossHarnessObservationSource provides optional host-side read-only
// cross-harness session observations (Pincher observation adapter + Amnion
// read-only projection) without requiring an always-on collector.
type CrossHarnessObservationSource interface {
	ObserveCrossHarnessSessions(ctx context.Context, req CrossHarnessObserveRequest) (CrossHarnessRawObservation, error)
}

type CrossHarnessObserveRequest struct {
	RepoID           string
	RepoRoot         string
	SelectedRevision string
	OptInExternal    bool
	RemoteView       bool
	Principal        RemoteViewPrincipal
}

type CrossHarnessRawObservation struct {
	Adapters   []CrossHarnessAdapterStatus
	Sessions   []CrossHarnessRawSession
	SourceGaps []CrossHarnessGap
	Notice     string
}

type CrossHarnessRawSession struct {
	SessionID         string                `json:"session_id,omitempty"`
	Harness           string                `json:"harness,omitempty"`
	AdapterID         string                `json:"adapter_id,omitempty"`
	AdapterKind       string                `json:"adapter_kind,omitempty"`
	Provider          string                `json:"provider,omitempty"`
	Model             string                `json:"model,omitempty"`
	RepoID            string                `json:"repo_id,omitempty"`
	AccountID         string                `json:"account_id,omitempty"`
	OrgID             string                `json:"org_id,omitempty"`
	TaskID            string                `json:"task_id,omitempty"`
	ObservedRevision  string                `json:"observed_revision,omitempty"`
	Freshness         string                `json:"freshness,omitempty"`
	StartedAt         string                `json:"started_at,omitempty"`
	UpdatedAt         string                `json:"updated_at,omitempty"`
	CostBasis         string                `json:"cost_basis,omitempty"`
	CostDisclosure    string                `json:"cost_disclosure,omitempty"`
	Spans             []CrossHarnessRawSpan `json:"spans,omitempty"`
	SourceGaps        []CrossHarnessGap     `json:"source_gaps,omitempty"`
	ExternalOnly      bool                  `json:"external_only,omitempty"`
	Offline           bool                  `json:"offline,omitempty"`
	Stale             bool                  `json:"stale,omitempty"`
	Partial           bool                  `json:"partial,omitempty"`
	RawConversation   string                `json:"raw_conversation,omitempty"`
	HiddenReasoning   string                `json:"hidden_reasoning,omitempty"`
	ExtraSensitiveMap map[string]any        `json:"extra_sensitive_map,omitempty"`
}

// hasLegacyPascalJSONKey performs a zero-allocation scan for JSON object keys
// beginning with an ASCII uppercase letter ("A".."Z" followed by ...":") so
// canonical snake_case payloads avoid a redundant second json.Unmarshal pass (#118).
func hasLegacyPascalJSONKey(data []byte) bool {
	for i := 0; i+3 < len(data); i++ {
		if data[i] != '"' {
			continue
		}
		c := data[i+1]
		if c < 'A' || c > 'Z' {
			continue
		}
		j := i + 2
		for j < len(data) && ((data[j] >= 'a' && data[j] <= 'z') || (data[j] >= 'A' && data[j] <= 'Z') || (data[j] >= '0' && data[j] <= '9') || data[j] == '_') {
			j++
		}
		if j < len(data) && data[j] == '"' {
			k := j + 1
			for k < len(data) && (data[k] == ' ' || data[k] == '\t' || data[k] == '\r' || data[k] == '\n') {
				k++
			}
			if k < len(data) && data[k] == ':' {
				return true
			}
		}
	}
	return false
}

// UnmarshalJSON decodes canonical snake_case Pincher/host observation payloads
// while remaining backwards-compatible with legacy PascalCase JSON keys.
func (s *CrossHarnessRawSession) UnmarshalJSON(data []byte) error {
	type canonical CrossHarnessRawSession
	var c canonical
	if err := json.Unmarshal(data, &c); err != nil {
		return err
	}
	if !hasLegacyPascalJSONKey(data) {
		*s = CrossHarnessRawSession(c)
		return nil
	}
	var legacy struct {
		SessionID         string            `json:"SessionID"`
		AdapterID         string            `json:"AdapterID"`
		AdapterKind       string            `json:"AdapterKind"`
		RepoID            string            `json:"RepoID"`
		AccountID         string            `json:"AccountID"`
		OrgID             string            `json:"OrgID"`
		TaskID            string            `json:"TaskID"`
		ObservedRevision  string            `json:"ObservedRevision"`
		StartedAt         string            `json:"StartedAt"`
		UpdatedAt         string            `json:"UpdatedAt"`
		CostBasis         string            `json:"CostBasis"`
		CostDisclosure    string            `json:"CostDisclosure"`
		SourceGaps        []CrossHarnessGap `json:"SourceGaps"`
		ExternalOnly      bool              `json:"ExternalOnly"`
		RawConversation   string            `json:"RawConversation"`
		HiddenReasoning   string            `json:"HiddenReasoning"`
		ExtraSensitiveMap map[string]any    `json:"ExtraSensitiveMap"`
	}
	_ = json.Unmarshal(data, &legacy)
	if c.SessionID == "" {
		c.SessionID = legacy.SessionID
	}
	if c.AdapterID == "" {
		c.AdapterID = legacy.AdapterID
	}
	if c.AdapterKind == "" {
		c.AdapterKind = legacy.AdapterKind
	}
	if c.RepoID == "" {
		c.RepoID = legacy.RepoID
	}
	if c.AccountID == "" {
		c.AccountID = legacy.AccountID
	}
	if c.OrgID == "" {
		c.OrgID = legacy.OrgID
	}
	if c.TaskID == "" {
		c.TaskID = legacy.TaskID
	}
	if c.ObservedRevision == "" {
		c.ObservedRevision = legacy.ObservedRevision
	}
	if c.StartedAt == "" {
		c.StartedAt = legacy.StartedAt
	}
	if c.UpdatedAt == "" {
		c.UpdatedAt = legacy.UpdatedAt
	}
	if c.CostBasis == "" {
		c.CostBasis = legacy.CostBasis
	}
	if c.CostDisclosure == "" {
		c.CostDisclosure = legacy.CostDisclosure
	}
	if len(c.SourceGaps) == 0 && len(legacy.SourceGaps) > 0 {
		c.SourceGaps = legacy.SourceGaps
	}
	if !c.ExternalOnly && legacy.ExternalOnly {
		c.ExternalOnly = true
	}
	if c.RawConversation == "" {
		c.RawConversation = legacy.RawConversation
	}
	if c.HiddenReasoning == "" {
		c.HiddenReasoning = legacy.HiddenReasoning
	}
	if len(c.ExtraSensitiveMap) == 0 && len(legacy.ExtraSensitiveMap) > 0 {
		c.ExtraSensitiveMap = legacy.ExtraSensitiveMap
	}
	*s = CrossHarnessRawSession(c)
	return nil
}

type CrossHarnessRawSpan struct {
	SpanID                string   `json:"span_id,omitempty"`
	ParentSpanID          string   `json:"parent_span_id,omitempty"`
	Kind                  string   `json:"kind,omitempty"`
	Title                 string   `json:"title,omitempty"`
	StartedAt             string   `json:"started_at,omitempty"`
	EndedAt               string   `json:"ended_at,omitempty"`
	Seq                   int64    `json:"seq,omitempty"`
	Status                string   `json:"status,omitempty"`
	DurationMs            *int64   `json:"duration_ms,omitempty"`
	DurationQuality       string   `json:"duration_quality,omitempty"`
	InputTokens           *int64   `json:"input_tokens,omitempty"`
	OutputTokens          *int64   `json:"output_tokens,omitempty"`
	CacheReadTokens       *int64   `json:"cache_read_tokens,omitempty"`
	CacheWriteTokens      *int64   `json:"cache_write_tokens,omitempty"`
	TokenQuality          string   `json:"token_quality,omitempty"`
	CostUSD               *float64 `json:"cost_usd,omitempty"`
	CostQuality           string   `json:"cost_quality,omitempty"`
	CostBasis             string   `json:"cost_basis,omitempty"`
	Harness               string   `json:"harness,omitempty"`
	Provider              string   `json:"provider,omitempty"`
	Model                 string   `json:"model,omitempty"`
	AdapterID             string   `json:"adapter_id,omitempty"`
	ToolName              string   `json:"tool_name,omitempty"`
	Attempt               int      `json:"attempt,omitempty"`
	LateArrival           bool     `json:"late_arrival,omitempty"`
	IndependentlyVerified bool     `json:"independently_verified,omitempty"`
	ProofRef              string   `json:"proof_ref,omitempty"`
	Provenance            string   `json:"provenance,omitempty"`
	RawPrompt             string   `json:"raw_prompt,omitempty"`
	HiddenReasoning       string   `json:"hidden_reasoning,omitempty"`
}

// UnmarshalJSON decodes canonical snake_case span fields while accepting
// legacy PascalCase JSON keys.
func (sp *CrossHarnessRawSpan) UnmarshalJSON(data []byte) error {
	type canonical CrossHarnessRawSpan
	var c canonical
	if err := json.Unmarshal(data, &c); err != nil {
		return err
	}
	if !hasLegacyPascalJSONKey(data) {
		*sp = CrossHarnessRawSpan(c)
		return nil
	}
	var legacy struct {
		SpanID                string   `json:"SpanID"`
		ParentSpanID          string   `json:"ParentSpanID"`
		StartedAt             string   `json:"StartedAt"`
		EndedAt               string   `json:"EndedAt"`
		DurationMs            *int64   `json:"DurationMs"`
		DurationQuality       string   `json:"DurationQuality"`
		InputTokens           *int64   `json:"InputTokens"`
		OutputTokens          *int64   `json:"OutputTokens"`
		CacheReadTokens       *int64   `json:"CacheReadTokens"`
		CacheWriteTokens      *int64   `json:"CacheWriteTokens"`
		TokenQuality          string   `json:"TokenQuality"`
		CostUSD               *float64 `json:"CostUSD"`
		CostQuality           string   `json:"CostQuality"`
		CostBasis             string   `json:"CostBasis"`
		AdapterID             string   `json:"AdapterID"`
		ToolName              string   `json:"ToolName"`
		LateArrival           bool     `json:"LateArrival"`
		IndependentlyVerified bool     `json:"IndependentlyVerified"`
		ProofRef              string   `json:"ProofRef"`
		RawPrompt             string   `json:"RawPrompt"`
		HiddenReasoning       string   `json:"HiddenReasoning"`
	}
	_ = json.Unmarshal(data, &legacy)
	if c.SpanID == "" {
		c.SpanID = legacy.SpanID
	}
	if c.ParentSpanID == "" {
		c.ParentSpanID = legacy.ParentSpanID
	}
	if c.StartedAt == "" {
		c.StartedAt = legacy.StartedAt
	}
	if c.EndedAt == "" {
		c.EndedAt = legacy.EndedAt
	}
	if c.DurationMs == nil {
		c.DurationMs = legacy.DurationMs
	}
	if c.DurationQuality == "" {
		c.DurationQuality = legacy.DurationQuality
	}
	if c.InputTokens == nil {
		c.InputTokens = legacy.InputTokens
	}
	if c.OutputTokens == nil {
		c.OutputTokens = legacy.OutputTokens
	}
	if c.CacheReadTokens == nil {
		c.CacheReadTokens = legacy.CacheReadTokens
	}
	if c.CacheWriteTokens == nil {
		c.CacheWriteTokens = legacy.CacheWriteTokens
	}
	if c.TokenQuality == "" {
		c.TokenQuality = legacy.TokenQuality
	}
	if c.CostUSD == nil {
		c.CostUSD = legacy.CostUSD
	}
	if c.CostQuality == "" {
		c.CostQuality = legacy.CostQuality
	}
	if c.CostBasis == "" {
		c.CostBasis = legacy.CostBasis
	}
	if c.AdapterID == "" {
		c.AdapterID = legacy.AdapterID
	}
	if c.ToolName == "" {
		c.ToolName = legacy.ToolName
	}
	if !c.LateArrival && legacy.LateArrival {
		c.LateArrival = true
	}
	if !c.IndependentlyVerified && legacy.IndependentlyVerified {
		c.IndependentlyVerified = true
	}
	if c.ProofRef == "" {
		c.ProofRef = legacy.ProofRef
	}
	if c.RawPrompt == "" {
		c.RawPrompt = legacy.RawPrompt
	}
	if c.HiddenReasoning == "" {
		c.HiddenReasoning = legacy.HiddenReasoning
	}
	*sp = CrossHarnessRawSpan(c)
	return nil
}

type CrossHarnessInvariants struct {
	ReadOnly                          bool `json:"read_only"`
	GrantsAuthority                   bool `json:"grants_authority"`
	ExternalObservationsAuthorizeWork bool `json:"external_observations_authorize_work"`
	RawConversationsOmitted           bool `json:"raw_conversations_omitted"`
	HiddenReasoningOmitted            bool `json:"hidden_reasoning_omitted"`
	IndividualScoringProhibited       bool `json:"individual_scoring_prohibited"`
	ImplicitUploadDisabled            bool `json:"implicit_upload_disabled"`
	ActivityEqualsVerification        bool `json:"activity_equals_verification"`
	ZeroSecretGate                    bool `json:"zero_secret_gate"`
	NoAlwaysOnCollector               bool `json:"no_always_on_collector"`
	NoManualSlashInitRequired         bool `json:"no_manual_slash_init_required"`
	MetadataOnlyDefault               bool `json:"metadata_only_default"`
	GrantsFileAccess                  bool `json:"grants_file_access"`
	GrantsTranscriptAccess            bool `json:"grants_transcript_access"`
	LocalZeroUnexpectedEgress         bool `json:"local_zero_unexpected_egress"`
}

type CrossHarnessAdapterStatus struct {
	AdapterID       string   `json:"adapter_id"`
	AdapterKind     string   `json:"adapter_kind"`
	Harnesses       []string `json:"harnesses"`
	Mode            string   `json:"mode"`
	Status          string   `json:"status"`
	ReadOnly        bool     `json:"read_only"`
	OptInRequired   bool     `json:"opt_in_required"`
	CollectionModel string   `json:"collection_model"`
	Disclosure      string   `json:"disclosure"`
}

type CrossHarnessIntMetric struct {
	Value       *int64 `json:"value"`
	Unit        string `json:"unit"`
	Status      string `json:"status"`
	Denominator string `json:"denominator"`
	Provenance  string `json:"provenance"`
}

type CrossHarnessFloatMetric struct {
	Value       *float64 `json:"value"`
	Unit        string   `json:"unit"`
	Status      string   `json:"status"`
	Denominator string   `json:"denominator"`
	Provenance  string   `json:"provenance"`
}

type CrossHarnessUsageSummary struct {
	DurationMs               CrossHarnessIntMetric   `json:"duration_ms"`
	InputTokens              CrossHarnessIntMetric   `json:"input_tokens"`
	OutputTokens             CrossHarnessIntMetric   `json:"output_tokens"`
	CacheReadTokens          CrossHarnessIntMetric   `json:"cache_read_tokens"`
	CacheWriteTokens         CrossHarnessIntMetric   `json:"cache_write_tokens"`
	CostUSD                  CrossHarnessFloatMetric `json:"cost_usd"`
	CostBasis                string                  `json:"cost_basis"`
	CostDisclosure           string                  `json:"cost_disclosure"`
	DuplicateCountsPrevented bool                    `json:"duplicate_counts_prevented"`
}

type CrossHarnessGap struct {
	Code     string   `json:"code"`
	Severity string   `json:"severity"`
	Summary  string   `json:"summary"`
	SpanIDs  []string `json:"span_ids,omitempty"`
}

type CrossHarnessCheckRef struct {
	CheckID      string `json:"check_id"`
	Label        string `json:"label"`
	Status       string `json:"status"`
	CandidateSHA string `json:"candidate_sha,omitempty"`
	Provenance   string `json:"provenance"`
}

type CrossHarnessProofRef struct {
	ProofID      string `json:"proof_id"`
	Status       string `json:"status"`
	CandidateSHA string `json:"candidate_sha,omitempty"`
	Freshness    string `json:"freshness"`
	Provenance   string `json:"provenance"`
}

type CrossHarnessVerificationBoundary struct {
	ActivityStatus                string                 `json:"activity_status"`
	DecapodVerificationStatus     string                 `json:"decapod_verification_status"`
	EligibleCandidateSHA          string                 `json:"eligible_candidate_sha,omitempty"`
	ExactCandidateVerified        bool                   `json:"exact_candidate_verified"`
	ActivityNeverProvesCompletion bool                   `json:"activity_never_proves_completion"`
	UnresolvedChecks              []CrossHarnessCheckRef `json:"unresolved_checks"`
	VerifiedProofs                []CrossHarnessProofRef `json:"verified_proofs"`
	AuthorityEvidenceGaps         []CrossHarnessGap      `json:"authority_evidence_gaps"`
	Explanation                   string                 `json:"explanation"`
}

type CrossHarnessUnrelatedReceipt struct {
	ProofID         string `json:"proof_id"`
	TargetRef       string `json:"target_ref,omitempty"`
	CandidateSHA    string `json:"candidate_sha,omitempty"`
	Status          string `json:"status"`
	ExclusionReason string `json:"exclusion_reason"`
	Provenance      string `json:"provenance"`
}

type CrossHarnessLateCorrection struct {
	RefID      string `json:"ref_id"`
	Source     string `json:"source"`
	Summary    string `json:"summary"`
	RecordedAt string `json:"recorded_at,omitempty"`
	Effect     string `json:"effect"`
}

type CrossHarnessAttemptSummary struct {
	Attempt          int                     `json:"attempt"`
	State            string                  `json:"state"`
	SpanCount        int                     `json:"span_count"`
	DurationMs       CrossHarnessIntMetric   `json:"duration_ms"`
	InputTokens      CrossHarnessIntMetric   `json:"input_tokens"`
	OutputTokens     CrossHarnessIntMetric   `json:"output_tokens"`
	CacheReadTokens  CrossHarnessIntMetric   `json:"cache_read_tokens"`
	CacheWriteTokens CrossHarnessIntMetric   `json:"cache_write_tokens"`
	CostUSD          CrossHarnessFloatMetric `json:"cost_usd"`
	QualifiedOutcome bool                    `json:"qualified_outcome"`
}

type CrossHarnessAggregateUsage struct {
	TotalAttempts           int  `json:"total_attempts"`
	FailedAttempts          int  `json:"failed_attempts"`
	RetryCount              int  `json:"retry_count"`
	DeduplicatedSpans       int  `json:"deduplicated_spans"`
	DoubleCountingPrevented bool `json:"double_counting_prevented"`
}

type CrossHarnessCostPerOutcome struct {
	Value             *float64 `json:"value"`
	Unit              string   `json:"unit"`
	Status            string   `json:"status"`
	Denominator       int      `json:"denominator"`
	DenominatorStatus string   `json:"denominator_status"`
	DisplayAllowed    bool     `json:"display_allowed"`
	SuppressionReason string   `json:"suppression_reason,omitempty"`
}

type CrossHarnessWorkProjection struct {
	RequestedState         string                       `json:"requested_state"`
	AcceptedState          string                       `json:"accepted_state"`
	ObservedActivityState  string                       `json:"observed_activity_state"`
	AttemptState           string                       `json:"attempt_state"`
	CompactionObserved     bool                         `json:"compaction_observed"`
	StalledObserved        bool                         `json:"stalled_observed"`
	LateCorrectionObserved bool                         `json:"late_correction_observed"`
	LateCorrections        []CrossHarnessLateCorrection `json:"late_corrections"`
	AuthorityNote          string                       `json:"authority_note"`
}

type CrossHarnessResourceProjection struct {
	ElapsedMs        CrossHarnessIntMetric        `json:"elapsed_ms"`
	InputTokens      CrossHarnessIntMetric        `json:"input_tokens"`
	OutputTokens     CrossHarnessIntMetric        `json:"output_tokens"`
	CacheReadTokens  CrossHarnessIntMetric        `json:"cache_read_tokens"`
	CacheWriteTokens CrossHarnessIntMetric        `json:"cache_write_tokens"`
	CostUSD          CrossHarnessFloatMetric      `json:"cost_usd"`
	CostClass        string                       `json:"cost_class"`
	CostDisclosure   string                       `json:"cost_disclosure"`
	Attempts         []CrossHarnessAttemptSummary `json:"attempts"`
	Aggregate        CrossHarnessAggregateUsage   `json:"aggregate"`
	CostPerOutcome   CrossHarnessCostPerOutcome   `json:"cost_per_outcome"`
}

type CrossHarnessCompletionProjection struct {
	Status               string                         `json:"status"`
	Qualified            bool                           `json:"qualified"`
	EligibleCandidateSHA string                         `json:"eligible_candidate_sha,omitempty"`
	ExactRevisionBound   bool                           `json:"exact_revision_bound"`
	UnrunChecks          []CrossHarnessCheckRef         `json:"unrun_checks"`
	UnresolvedPredicates []CrossHarnessCheckRef         `json:"unresolved_predicates"`
	UnrelatedReceipts    []CrossHarnessUnrelatedReceipt `json:"unrelated_receipts"`
	VerifiedProofs       []CrossHarnessProofRef         `json:"verified_proofs"`
	LateCorrections      []CrossHarnessLateCorrection   `json:"late_corrections"`
	Explanation          string                         `json:"explanation"`
}

type CrossHarnessPublishedProjection struct {
	Status       string `json:"status"`
	Published    bool   `json:"published"`
	PublishedRef string `json:"published_ref,omitempty"`
	CandidateSHA string `json:"candidate_sha,omitempty"`
	Explanation  string `json:"explanation"`
}

type CrossHarnessOutcomeProjection struct {
	RequestedAcceptedObservedWork    CrossHarnessWorkProjection       `json:"requested_accepted_observed_work"`
	ActualResourceConsumption        CrossHarnessResourceProjection   `json:"actual_resource_consumption"`
	IndependentlyQualifiedCompletion CrossHarnessCompletionProjection `json:"independently_qualified_completion"`
	PublishedOutcome                 CrossHarnessPublishedProjection  `json:"published_outcome"`
}

type CrossHarnessSpanWindow struct {
	Offset                 int  `json:"offset"`
	Limit                  int  `json:"limit"`
	Returned               int  `json:"returned"`
	Total                  int  `json:"total"`
	HasMore                bool `json:"has_more"`
	VirtualizedRecommended bool `json:"virtualized_recommended"`
}

type CrossHarnessSpan struct {
	SpanID                string                  `json:"span_id"`
	ParentSpanID          string                  `json:"parent_span_id,omitempty"`
	Kind                  string                  `json:"kind"`
	Title                 string                  `json:"title"`
	StartedAt             string                  `json:"started_at,omitempty"`
	EndedAt               string                  `json:"ended_at,omitempty"`
	Seq                   int64                   `json:"seq"`
	Status                string                  `json:"status"`
	DurationMs            CrossHarnessIntMetric   `json:"duration_ms"`
	InputTokens           CrossHarnessIntMetric   `json:"input_tokens"`
	OutputTokens          CrossHarnessIntMetric   `json:"output_tokens"`
	CacheReadTokens       CrossHarnessIntMetric   `json:"cache_read_tokens"`
	CacheWriteTokens      CrossHarnessIntMetric   `json:"cache_write_tokens"`
	CostUSD               CrossHarnessFloatMetric `json:"cost_usd"`
	CostBasis             string                  `json:"cost_basis"`
	Harness               string                  `json:"harness"`
	Provider              string                  `json:"provider"`
	Model                 string                  `json:"model"`
	AdapterID             string                  `json:"adapter_id"`
	ToolName              string                  `json:"tool_name,omitempty"`
	Attempt               int                     `json:"attempt,omitempty"`
	Depth                 int                     `json:"depth"`
	OrphanedParent        bool                    `json:"orphaned_parent,omitempty"`
	LateArrival           bool                    `json:"late_arrival,omitempty"`
	CycleBroken           bool                    `json:"cycle_broken,omitempty"`
	DuplicateCount        int                     `json:"duplicate_count,omitempty"`
	IndependentlyVerified bool                    `json:"independently_verified"`
	ActivityOnly          bool                    `json:"activity_only"`
	ProofRef              string                  `json:"proof_ref,omitempty"`
	StableRef             string                  `json:"stable_ref"`
}

type CrossHarnessSession struct {
	SessionID         string                           `json:"session_id"`
	StableRef         string                           `json:"stable_ref"`
	Harness           string                           `json:"harness"`
	AdapterID         string                           `json:"adapter_id"`
	AdapterKind       string                           `json:"adapter_kind"`
	Provider          string                           `json:"provider"`
	Model             string                           `json:"model"`
	RepoID            string                           `json:"repo_id,omitempty"`
	TaskID            string                           `json:"task_id,omitempty"`
	ObservedRevision  string                           `json:"observed_revision,omitempty"`
	SelectedRevision  string                           `json:"selected_revision,omitempty"`
	RevisionMatch     string                           `json:"revision_match"`
	BindingState      string                           `json:"binding_state"`
	Freshness         string                           `json:"freshness"`
	AuthorityBoundary string                           `json:"authority_boundary"`
	StartedAt         string                           `json:"started_at,omitempty"`
	UpdatedAt         string                           `json:"updated_at,omitempty"`
	Usage             CrossHarnessUsageSummary         `json:"usage"`
	Verification      CrossHarnessVerificationBoundary `json:"verification"`
	OutcomeProjection CrossHarnessOutcomeProjection    `json:"outcome_projection"`
	SourceGaps        []CrossHarnessGap                `json:"source_gaps"`
	SpanTotal         int                              `json:"span_total"`
	DeduplicatedSpans int                              `json:"deduplicated_spans"`
	OrphanedSpans     int                              `json:"orphaned_spans"`
	LateSpans         int                              `json:"late_spans"`
	CyclicRefsBroken  int                              `json:"cyclic_refs_broken"`
	SecretsRedacted   int                              `json:"secrets_redacted"`
	Window            CrossHarnessSpanWindow           `json:"window"`
	Spans             []CrossHarnessSpan               `json:"spans"`
}

type CrossHarnessResponse struct {
	SchemaVersion         string                      `json:"schema_version"`
	GeneratedAt           string                      `json:"generated_at"`
	ReadOnly              bool                        `json:"read_only"`
	OptInEnabled          bool                        `json:"opt_in_enabled"`
	OptInRequired         bool                        `json:"opt_in_required"`
	Repository            string                      `json:"repository"`
	SelectedRevision      string                      `json:"selected_revision,omitempty"`
	AuthorizationScope    string                      `json:"authorization_scope"`
	Invariants            CrossHarnessInvariants      `json:"invariants"`
	SupportedAdapters     []CrossHarnessAdapterStatus `json:"supported_adapters"`
	SourceGaps            []CrossHarnessGap           `json:"source_gaps"`
	AuthorityEvidenceGaps []CrossHarnessGap           `json:"authority_evidence_gaps"`
	TotalSessions         int                         `json:"total_sessions"`
	Sessions              []CrossHarnessSession       `json:"sessions"`
	Notice                string                      `json:"notice,omitempty"`
}

func defaultCrossHarnessInvariants() CrossHarnessInvariants {
	return CrossHarnessInvariants{
		ReadOnly:                          true,
		GrantsAuthority:                   false,
		ExternalObservationsAuthorizeWork: false,
		RawConversationsOmitted:           true,
		HiddenReasoningOmitted:            true,
		IndividualScoringProhibited:       true,
		ImplicitUploadDisabled:            true,
		ActivityEqualsVerification:        false,
		ZeroSecretGate:                    true,
		NoAlwaysOnCollector:               true,
		NoManualSlashInitRequired:         true,
		MetadataOnlyDefault:               true,
		GrantsFileAccess:                  false,
		GrantsTranscriptAccess:            false,
		LocalZeroUnexpectedEgress:         true,
	}
}

func parseCrossHarnessBool(raw string, def bool) (bool, bool) {
	s := strings.ToLower(strings.TrimSpace(raw))
	if s == "" {
		return def, true
	}
	switch s {
	case "1", "true", "yes":
		return true, true
	case "0", "false", "no":
		return false, true
	default:
		return false, false
	}
}

func serveCrossHarnessSessions(
	w http.ResponseWriter,
	r *http.Request,
	provider SnapshotProvider,
	observer CrossHarnessObservationSource,
	remoteViewActive bool,
	remotePrincipal RemoteViewPrincipal,
	perfCollector *workstation.PerformanceCollector,
) {
	w.Header().Set("Cache-Control", "no-store")
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		w.Header().Set("Allow", "GET, HEAD")
		writeJSONError(w, http.StatusMethodNotAllowed, "method_not_allowed", "Cross-harness session inspection is strictly read-only; use GET or HEAD.")
		return
	}

	q := r.URL.Query()
	repoID := strings.TrimSpace(q.Get("repo"))
	if repoID != "" && !safeRepoIDPattern.MatchString(repoID) {
		writeJSONError(w, http.StatusBadRequest, "invalid_repository_id", "Invalid repository identifier.")
		return
	}
	if remoteViewActive && repoID != "" && !isDefaultRepository(repoID) && !remotePrincipal.AllowsRepo(repoID) {
		writeJSONError(w, http.StatusForbidden, "repository_forbidden", "Requested repository is outside this token's authorized scope.")
		return
	}

	requestedAccount := strings.TrimSpace(q.Get("account"))
	if requestedAccount != "" {
		if !safePrincipalPattern.MatchString(requestedAccount) {
			writeJSONError(w, http.StatusBadRequest, "invalid_account", "Invalid account identifier.")
			return
		}
		if remoteViewActive && requestedAccount != remotePrincipal.OrgID && requestedAccount != remotePrincipal.Principal {
			writeJSONError(w, http.StatusForbidden, "account_forbidden", "Requested account does not match the authenticated principal scope.")
			return
		}
	}

	optInParam := strings.TrimSpace(q.Get("opt_in"))
	if optInParam == "" {
		optInParam = strings.TrimSpace(q.Get("consent"))
	}
	optInEnabled, optInOK := parseCrossHarnessBool(optInParam, false)
	if !optInOK {
		writeJSONError(w, http.StatusBadRequest, "invalid_opt_in", "opt_in/consent must be true or false.")
		return
	}

	selectedRev := strings.TrimSpace(q.Get("rev"))
	if selectedRev == "" {
		selectedRev = strings.TrimSpace(q.Get("revision"))
	}
	if selectedRev != "" && !safeCrossHarnessRevRe.MatchString(selectedRev) {
		writeJSONError(w, http.StatusBadRequest, "invalid_revision", "Revision must be 7 to 64 hexadecimal characters.")
		return
	}

	sessionFilter := strings.TrimSpace(q.Get("session_id"))
	if sessionFilter != "" && !safeCrossHarnessFilterRe.MatchString(sessionFilter) {
		writeJSONError(w, http.StatusBadRequest, "invalid_session_id", "Invalid session_id filter.")
		return
	}
	harnessFilter := strings.ToLower(strings.TrimSpace(q.Get("harness")))
	if harnessFilter != "" && !safeCrossHarnessFilterRe.MatchString(harnessFilter) {
		writeJSONError(w, http.StatusBadRequest, "invalid_harness", "Invalid harness filter.")
		return
	}
	providerFilter := strings.ToLower(strings.TrimSpace(q.Get("provider")))
	if providerFilter != "" && !safeCrossHarnessFilterRe.MatchString(providerFilter) {
		writeJSONError(w, http.StatusBadRequest, "invalid_provider", "Invalid provider filter.")
		return
	}
	modelFilter := strings.ToLower(strings.TrimSpace(q.Get("model")))
	if modelFilter != "" && !safeCrossHarnessFilterRe.MatchString(modelFilter) {
		writeJSONError(w, http.StatusBadRequest, "invalid_model", "Invalid model filter.")
		return
	}
	taskFilter := strings.TrimSpace(q.Get("task_id"))
	if taskFilter != "" && !safeCrossHarnessFilterRe.MatchString(taskFilter) {
		writeJSONError(w, http.StatusBadRequest, "invalid_task_id", "Invalid task_id filter.")
		return
	}
	searchQuery := strings.ToLower(strings.TrimSpace(q.Get("q")))
	if !safeCrossHarnessQueryRe.MatchString(searchQuery) {
		writeJSONError(w, http.StatusBadRequest, "invalid_query", "Invalid search query.")
		return
	}

	limit, limOK := parseSceneBoundedInt(q.Get("limit"), defaultCrossHarnessSpanLimit, 1, maxCrossHarnessSpanLimit)
	if !limOK {
		writeJSONError(w, http.StatusBadRequest, "invalid_limit", "limit must be an integer between 1 and 500.")
		return
	}
	offset := 0
	if rawOff := strings.TrimSpace(q.Get("offset")); rawOff != "" {
		v, err := strconv.Atoi(rawOff)
		if err != nil || v < 0 || v > 1000000 {
			writeJSONError(w, http.StatusBadRequest, "invalid_offset", "offset must be a non-negative integer.")
			return
		}
		offset = v
	}

	// Read authoritative Decapod snapshot (strictly principal-scoped when remoteViewActive).
	var snap snapshot.Snapshot
	resolvedRepoID := repoID
	repoRoot := ""

	switch {
	case provider == nil:
		snap = snapshot.DisconnectedSnapshot("unconnected", "No read-only repository provider is configured.")
	case provider.Mode() == "fixture":
		if !isDefaultRepository(repoID) {
			writeJSONError(w, http.StatusNotFound, "repository_not_found", "Requested repository was not discovered.")
			return
		}
		snap = snapshot.FixtureSnapshot()
		if resolvedRepoID == "" {
			resolvedRepoID = "default"
		}
	default:
		if mp, ok := provider.(MultiRepoProvider); ok {
			var found bool
			var err error
			snap, found, err = mp.ReadRepositorySnapshot(r.Context(), repoID)
			if !found {
				writeJSONError(w, http.StatusNotFound, "repository_not_found", "Requested repository was not discovered.")
				return
			}
			if err != nil && snap.SchemaVersion == "" {
				snap = snapshot.DisconnectedSnapshot(repoID, "Read-only snapshot temporarily unavailable.")
			}
		} else {
			if !isDefaultRepository(repoID) {
				writeJSONError(w, http.StatusNotFound, "repository_not_found", "Requested repository was not discovered.")
				return
			}
			var err error
			snap, err = provider.ReadSnapshot(r.Context())
			if err != nil && snap.SchemaVersion == "" {
				snap = snapshot.DisconnectedSnapshot("unconnected", "Read-only snapshot temporarily unavailable.")
			}
		}
		if mr, ok := provider.(ManifoldRepoResolver); ok {
			if root, found := mr.ResolveRepoRoot(repoID); found {
				repoRoot = root
			}
		}
	}

	if resolvedRepoID == "" || isDefaultRepository(resolvedRepoID) {
		if strings.TrimSpace(snap.Source.Repository) != "" {
			resolvedRepoID = strings.TrimSpace(snap.Source.Repository)
		} else {
			resolvedRepoID = "default"
		}
	}

	effectiveSelectedRev := selectedRev
	if effectiveSelectedRev == "" {
		effectiveSelectedRev = strings.TrimSpace(snap.Source.HeadSHA)
		if effectiveSelectedRev == "" && snap.CockpitOverview != nil {
			effectiveSelectedRev = strings.TrimSpace(snap.CockpitOverview.Observation.ObservedHeadSHA)
		}
	}

	rawObs := CrossHarnessRawObservation{}
	var obsErr error
	if observer != nil {
		rawObs, obsErr = observer.ObserveCrossHarnessSessions(r.Context(), CrossHarnessObserveRequest{
			RepoID:           resolvedRepoID,
			RepoRoot:         repoRoot,
			SelectedRevision: effectiveSelectedRev,
			OptInExternal:    optInEnabled,
			RemoteView:       remoteViewActive,
			Principal:        remotePrincipal,
		})
	} else if provider != nil && provider.Mode() == "fixture" {
		rawObs = buildFixtureCrossHarnessObservation(resolvedRepoID, effectiveSelectedRev, optInEnabled)
	} else {
		rawObs = collectLocalCrossHarnessObservation(r.Context(), resolvedRepoID, repoRoot, snap, optInEnabled)
	}

	topSourceGaps := append([]CrossHarnessGap{}, rawObs.SourceGaps...)
	topAuthGaps := []CrossHarnessGap{}
	if obsErr != nil {
		topSourceGaps = append(topSourceGaps, CrossHarnessGap{
			Code:     "adapter_observation_error",
			Severity: "warning",
			Summary:  "External harness observation adapter was unavailable; returning verified Decapod projection boundaries only.",
		})
	}
	if !optInEnabled {
		topSourceGaps = append(topSourceGaps, CrossHarnessGap{
			Code:     "external_observation_opt_in_disabled",
			Severity: "info",
			Summary:  "External host harness observation is opt-in and currently disabled; no always-on collector is running.",
		})
	}
	if strings.ToLower(strings.TrimSpace(snap.Source.Freshness)) != "live" && strings.ToLower(strings.TrimSpace(snap.Source.Freshness)) != "fixture" {
		topAuthGaps = append(topAuthGaps, CrossHarnessGap{
			Code:     "decapod_snapshot_not_live",
			Severity: "warning",
			Summary:  fmt.Sprintf("Decapod ledger freshness is %q; verification evidence cannot be promoted as current accepted truth.", nonEmptyOr(snap.Source.Freshness, "unknown")),
		})
	}

	adapters := rawObs.Adapters
	if len(adapters) == 0 {
		adapters = defaultCrossHarnessAdapters(optInEnabled)
	}

	// Build verified projections, enforcing server-side authorization, repo/account scope, and opt-in boundaries.
	sessions := make([]CrossHarnessSession, 0, len(rawObs.Sessions))
	for _, raw := range rawObs.Sessions {
		if raw.ExternalOnly && !optInEnabled {
			continue
		}
		rawRepo := strings.TrimSpace(raw.RepoID)
		if repoID != "" && !isDefaultRepository(repoID) && rawRepo != "" &&
			rawRepo != repoID && rawRepo != resolvedRepoID && rawRepo != strings.TrimSpace(snap.Source.Repository) {
			// Never leak observations explicitly bound to a foreign repository (#121/#130)
			continue
		}
		if remoteViewActive {
			// Fail-closed: remote view never discloses unbound external sessions,
			// foreign repositories, or foreign org/account observations.
			if rawRepo == "" || !remotePrincipal.AllowsRepo(rawRepo) {
				continue
			}
			if strings.TrimSpace(raw.OrgID) != "" && remotePrincipal.OrgID != "" && strings.TrimSpace(raw.OrgID) != remotePrincipal.OrgID {
				continue
			}
			if strings.TrimSpace(raw.AccountID) != "" && remotePrincipal.OrgID != "" &&
				strings.TrimSpace(raw.AccountID) != remotePrincipal.OrgID &&
				strings.TrimSpace(raw.AccountID) != remotePrincipal.Principal {
				continue
			}
		} else if requestedAccount != "" {
			rawAcct := strings.TrimSpace(raw.AccountID)
			rawOrg := strings.TrimSpace(raw.OrgID)
			if (rawAcct != "" && rawAcct != requestedAccount) || (rawOrg != "" && rawOrg != requestedAccount) {
				continue
			}
		}

		proj := projectCrossHarnessSession(raw, snap, resolvedRepoID, effectiveSelectedRev, limit, offset)

		if sessionFilter != "" && proj.SessionID != sessionFilter {
			continue
		}
		if harnessFilter != "" && strings.ToLower(proj.Harness) != harnessFilter {
			continue
		}
		if providerFilter != "" && strings.ToLower(proj.Provider) != providerFilter {
			continue
		}
		if modelFilter != "" && !strings.Contains(strings.ToLower(proj.Model), modelFilter) {
			continue
		}
		if taskFilter != "" && proj.TaskID != taskFilter {
			continue
		}
		if searchQuery != "" && !matchesCrossHarnessSearch(proj, searchQuery) {
			continue
		}
		sessions = append(sessions, proj)
	}

	sort.Slice(sessions, func(i, j int) bool {
		if sessions[i].UpdatedAt != sessions[j].UpdatedAt {
			return sessions[i].UpdatedAt > sessions[j].UpdatedAt
		}
		return sessions[i].SessionID < sessions[j].SessionID
	})

	authScope := "local_readonly"
	if remoteViewActive {
		authScope = "hosted_authorized"
	}

	resp := CrossHarnessResponse{
		SchemaVersion:         CrossHarnessSchemaVersion,
		GeneratedAt:           time.Now().UTC().Format(time.RFC3339),
		ReadOnly:              true,
		OptInEnabled:          optInEnabled,
		OptInRequired:         true,
		Repository:            resolvedRepoID,
		SelectedRevision:      effectiveSelectedRev,
		AuthorizationScope:    authScope,
		Invariants:            defaultCrossHarnessInvariants(),
		SupportedAdapters:     adapters,
		SourceGaps:            topSourceGaps,
		AuthorityEvidenceGaps: topAuthGaps,
		TotalSessions:         len(sessions),
		Sessions:              sessions,
		Notice:                rawObs.Notice,
	}

	if perfCollector != nil && perfCollector.Enabled() {
		var dedupTotal, lateTotal uint64
		for _, sess := range sessions {
			if sess.DeduplicatedSpans > 0 {
				dedupTotal += uint64(sess.DeduplicatedSpans)
			}
			if sess.LateSpans > 0 {
				lateTotal += uint64(sess.LateSpans)
			}
		}
		perfCollector.RecordDeduplicatedSpans(dedupTotal)
		perfCollector.RecordLateEvents(lateTotal)
	}

	if r.Method == http.MethodHead {
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		w.WriteHeader(http.StatusOK)
		return
	}
	writeJSON(w, http.StatusOK, resp)
}

func defaultCrossHarnessAdapters(optInEnabled bool) []CrossHarnessAdapterStatus {
	extStatus := "opt_in_disabled"
	if optInEnabled {
		extStatus = "ready_readonly"
	}
	return []CrossHarnessAdapterStatus{
		{
			AdapterID:       "pincher.observation.v1",
			AdapterKind:     "pincher_observation",
			Harnesses:       []string{"claude-code", "codex", "antigravity", "pincher"},
			Mode:            "opt_in_host_read_only",
			Status:          extStatus,
			ReadOnly:        true,
			OptInRequired:   true,
			CollectionModel: "on_demand_readonly_no_collector",
			Disclosure:      "Reconciles supported host harness observations on demand without manual slash initialization or always-on background collection.",
		},
		{
			AdapterID:       "amnion.projection.v1",
			AdapterKind:     "amnion_projection",
			Harnesses:       []string{"antigravity", "claude-code", "codex", "pincher"},
			Mode:            "local_sqlite_read_only",
			Status:          "ready_readonly",
			ReadOnly:        true,
			OptInRequired:   false,
			CollectionModel: "existing_amnion_session_projection",
			Disclosure:      "Projects authorized Amnion session routing and todo bindings read-only while omitting raw conversation prompts and hidden reasoning.",
		},
		{
			AdapterID:       "decapod.ledger.v1",
			AdapterKind:     "decapod_ledger",
			Harnesses:       []string{"decapod"},
			Mode:            "authoritative_verification_read_only",
			Status:          "ready_readonly",
			ReadOnly:        true,
			OptInRequired:   false,
			CollectionModel: "existing_decapod_projection",
			Disclosure:      "Sole authority for verified proofs, unresolved checks, and exact eligible candidate SHA bindings.",
		},
	}
}

func matchesCrossHarnessSearch(s CrossHarnessSession, q string) bool {
	hay := strings.ToLower(strings.Join([]string{
		s.SessionID,
		s.StableRef,
		s.Harness,
		s.Provider,
		s.Model,
		s.RepoID,
		s.TaskID,
		s.ObservedRevision,
		s.BindingState,
		s.Verification.DecapodVerificationStatus,
	}, " "))
	if strings.Contains(hay, q) {
		return true
	}
	for _, sp := range s.Spans {
		if strings.Contains(strings.ToLower(sp.Title+" "+sp.Kind+" "+sp.ToolName+" "+sp.SpanID), q) {
			return true
		}
	}
	return false
}

func buildRedactedStableRef(repoID, sessionID, rev, spanID string) string {
	repoDigest := "unbound"
	if strings.TrimSpace(repoID) != "" {
		sum := sha256.Sum256([]byte("repo:" + strings.TrimSpace(repoID)))
		repoDigest = hex.EncodeToString(sum[:6])
	}
	sessClean := sanitizeStableRefSegment(sessionID, "session")
	revPart := "unbound"
	if len(strings.TrimSpace(rev)) >= 7 {
		r := strings.TrimSpace(rev)
		if len(r) > 12 {
			r = r[:12]
		}
		revPart = strings.ToLower(r)
	}
	base := fmt.Sprintf("dm-ref:v1:%s:%s@%s", repoDigest, sessClean, revPart)
	if strings.TrimSpace(spanID) != "" {
		base += "#" + sanitizeStableRefSegment(spanID, "span")
	}
	return base
}

func sanitizeStableRefSegment(raw, fallback string) string {
	var b strings.Builder
	for _, r := range strings.TrimSpace(raw) {
		if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') || r == '-' || r == '_' || r == '.' {
			b.WriteRune(r)
			if b.Len() >= 48 {
				break
			}
		}
	}
	if b.Len() == 0 {
		return fallback
	}
	return b.String()
}

func scrubCrossHarnessText(raw string) (string, int) {
	s := strings.TrimSpace(raw)
	if s == "" {
		return "", 0
	}
	redacted := 0
	if strings.IndexByte(s, 0x1b) >= 0 || strings.IndexByte(s, 0xc2) >= 0 || strings.ContainsAny(s, "\x90\x98\x9b\x9d\x9e\x9f") {
		if stripped := redactorANSIRe.ReplaceAllString(s, ""); stripped != s {
			s = stripped
			redacted++
		}
	}
	if strings.Contains(s, "-----BEGIN ") {
		if stripped := redactorPEMBlockRe.ReplaceAllString(s, "[redacted]"); stripped != s {
			s = stripped
			redacted++
		}
	}
	if strings.IndexByte(s, ':') >= 0 {
		if stripped := redactorHeaderRe.ReplaceAllString(s, "$1: [redacted]"); stripped != s {
			s = stripped
			redacted++
		}
	}
	if strings.IndexByte(s, '=') >= 0 {
		if stripped := redactorQueryRe.ReplaceAllString(s, "$1$2=[redacted]"); stripped != s {
			s = stripped
			redacted++
		}
	}
	for _, rule := range zeroSecretRules {
		if rule.mayMatchString(s) && rule.re.MatchString(s) {
			s = rule.re.ReplaceAllString(s, "[redacted]")
			redacted++
		}
	}
	if bytesContainsFoldASCII([]byte(s), "bearer") && bearerSecretRe.MatchString(s) {
		s = bearerSecretRe.ReplaceAllString(s, "[redacted]")
		redacted++
	}
	if strings.IndexByte(s, '=') >= 0 && queryTokenSecretRe.MatchString(s) {
		s = queryTokenSecretRe.ReplaceAllString(s, "[redacted]")
		redacted++
	}
	// Strip remaining C0/C1 control characters from hostile tool outputs / error logs (#121/#130)
	needsControlStrip := false
	for i := 0; i < len(s); i++ {
		c := s[i]
		if c < 0x20 || c >= 0x7f {
			needsControlStrip = true
			break
		}
	}
	if needsControlStrip {
		var clean strings.Builder
		clean.Grow(len(s))
		for _, r := range s {
			if r < 0x20 || r == 0x7f || (r >= 0x80 && r <= 0x9f) {
				if r == '\n' || r == '\r' || r == '\t' {
					clean.WriteByte(' ')
				}
				continue
			}
			clean.WriteRune(r)
		}
		s = strings.TrimSpace(clean.String())
	}
	if len(s) > maxCrossHarnessSummaryLen {
		s = s[:maxCrossHarnessSummaryLen]
	}
	return s, redacted
}

func normalizeSpanKind(raw string) string {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "model_call", "model", "llm", "inference", "completion":
		return "model_call"
	case "tool_call", "tool", "exec", "command":
		return "tool_call"
	case "child_run", "subagent", "subtask", "child":
		return "child_run"
	case "retry", "attempt_retry", "backoff":
		return "retry"
	case "waiting", "wait", "blocked_wait", "approval_wait":
		return "waiting"
	case "context_compaction", "compaction", "compact":
		return "context_compaction"
	case "handoff", "delegation_handoff", "transfer":
		return "handoff"
	case "verified_outcome", "verification", "proof":
		return "verified_outcome"
	default:
		return "tool_call"
	}
}

func normalizeMetricQuality(raw string, hasValue bool, sessionStale bool) string {
	if !hasValue {
		return "unknown"
	}
	if sessionStale {
		return "stale"
	}
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "observed", "exact", "measured":
		return "observed"
	case "estimated", "approx", "list_equivalent":
		return "estimated"
	case "stale", "cached_stale":
		return "stale"
	case "unknown", "missing":
		return "unknown"
	default:
		return "observed"
	}
}

func normalizeCostBasis(raw string) string {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "included", "included_subscription", "subscription":
		return "included_subscription"
	case "local", "local_compute":
		return "local_compute"
	case "metered", "metered_api", "api":
		return "metered_api"
	case "list_equivalent", "list_equivalent_estimate":
		return "list_equivalent_estimate"
	default:
		return "unknown"
	}
}

func normalizeCostClass(basis string) string {
	switch normalizeCostBasis(basis) {
	case "included_subscription":
		return "included_subscription"
	case "local_compute":
		return "local"
	case "metered_api":
		return "metered_api"
	case "list_equivalent_estimate":
		return "list_equivalent_estimate"
	default:
		return "unknown"
	}
}

func defaultCostDisclosure(basis string) string {
	switch basis {
	case "included_subscription":
		return "Included in subscription plan; no metered per-token spend assumed. Any list-equivalent estimate is shown separately."
	case "local_compute":
		return "Executed on local compute; no metered API spend assumed."
	case "metered_api":
		return "Metered API usage reported by host adapter; unknown spans are excluded rather than coerced to zero."
	case "list_equivalent_estimate":
		return "List-equivalent estimate only (not billed invoice spend)."
	default:
		return "Resource cost basis is unknown; Darkmatter never equates unknown cost with zero."
	}
}

func projectCrossHarnessSession(
	raw CrossHarnessRawSession,
	snap snapshot.Snapshot,
	defaultRepoID string,
	selectedRev string,
	limit int,
	offset int,
) CrossHarnessSession {
	secretsRedacted := 0
	if strings.TrimSpace(raw.RawConversation) != "" {
		secretsRedacted++
	}
	if strings.TrimSpace(raw.HiddenReasoning) != "" {
		secretsRedacted++
	}
	if len(raw.ExtraSensitiveMap) > 0 {
		secretsRedacted += len(raw.ExtraSensitiveMap)
	}

	sessionID := sanitizeStableRefSegment(raw.SessionID, "session_unknown")
	harness := nonEmptyOr(strings.ToLower(strings.TrimSpace(raw.Harness)), "unknown")
	adapterID := nonEmptyOr(strings.TrimSpace(raw.AdapterID), "pincher.observation.v1")
	adapterKind := nonEmptyOr(strings.TrimSpace(raw.AdapterKind), "pincher_observation")
	providerName := nonEmptyOr(strings.TrimSpace(raw.Provider), "unknown")
	modelName := nonEmptyOr(strings.TrimSpace(raw.Model), "unknown")
	repoID := strings.TrimSpace(raw.RepoID)
	taskID := strings.TrimSpace(raw.TaskID)
	obsRev := strings.TrimSpace(raw.ObservedRevision)

	// Determine revision & binding state explicitly (never silently rebind!)
	revMatch := "unknown"
	if obsRev != "" && selectedRev != "" {
		if strings.EqualFold(obsRev, selectedRev) {
			revMatch = "exact"
		} else {
			revMatch = "mismatch"
		}
	}

	bindingState := "bound_verified"
	if repoID == "" || (taskID == "" && obsRev == "") {
		bindingState = "unbound_external"
	} else if revMatch == "mismatch" {
		bindingState = "revision_mismatch"
	}

	freshness := strings.ToLower(strings.TrimSpace(raw.Freshness))
	if raw.Offline {
		freshness = "offline"
	} else if raw.Stale {
		freshness = "stale"
	} else if raw.Partial && freshness == "" {
		freshness = "partial"
	}
	if freshness == "" {
		freshness = "observed"
	}
	sessionStale := freshness == "stale" || freshness == "offline"

	sourceGaps := append([]CrossHarnessGap{}, raw.SourceGaps...)
	if bindingState == "unbound_external" {
		sourceGaps = append(sourceGaps, CrossHarnessGap{
			Code:     "unbound_external_session",
			Severity: "warning",
			Summary:  "External harness session has no verified Decapod repository/task/revision binding.",
		})
	}
	if revMatch == "mismatch" {
		sourceGaps = append(sourceGaps, CrossHarnessGap{
			Code:     "revision_mismatch",
			Severity: "warning",
			Summary:  fmt.Sprintf("Session observed revision %s does not match selected revision %s.", crossHarnessShortSHA(obsRev), crossHarnessShortSHA(selectedRev)),
		})
	}
	if raw.Offline {
		sourceGaps = append(sourceGaps, CrossHarnessGap{
			Code:     "source_offline",
			Severity: "warning",
			Summary:  "External observation source is offline; cached/partial data cannot represent current state.",
		})
	} else if raw.Stale {
		sourceGaps = append(sourceGaps, CrossHarnessGap{
			Code:     "source_stale",
			Severity: "warning",
			Summary:  "External observation source is stale; durations and counts are marked stale.",
		})
	}

	// Deduplicate spans by span_id deterministically using a single flat contiguous
	// index slice (avoiding per-span heap pointer allocations on 25,000+ spans, #118).
	type spanAcc struct {
		sid      string
		rawIdx   int
		dupCount int
	}
	seenIdx := make(map[string]int, len(raw.Spans))
	dedup := make([]spanAcc, 0, len(raw.Spans))
	totalDuplicates := 0
	dupIDs := []string{}

	for idx := range raw.Spans {
		sid := strings.TrimSpace(raw.Spans[idx].SpanID)
		if sid == "" {
			sid = fmt.Sprintf("span_%06d", idx+1)
		}
		if existingIdx, ok := seenIdx[sid]; ok {
			dedup[existingIdx].dupCount++
			totalDuplicates++
			if len(dupIDs) < maxCrossHarnessGapSpanIDs {
				dupIDs = append(dupIDs, sid)
			}
			continue
		}
		seenIdx[sid] = len(dedup)
		dedup = append(dedup, spanAcc{sid: sid, rawIdx: idx})
	}
	if totalDuplicates > 0 {
		sourceGaps = append(sourceGaps, CrossHarnessGap{
			Code:     "duplicate_spans_deduplicated",
			Severity: "info",
			Summary:  fmt.Sprintf("Deduplicated %d duplicate span record(s) to prevent inflated event, token, or cost totals.", totalDuplicates),
			SpanIDs:  dupIDs,
		})
	}

	// Build canonical Decapod verification lookup for exact candidate matching.
	eligibleSHA := selectedRev
	if eligibleSHA == "" {
		eligibleSHA = strings.TrimSpace(snap.Source.HeadSHA)
	}
	verifiedProofByID := map[string]snapshot.Proof{}
	verifiedProofs := []CrossHarnessProofRef{}
	unresolvedChecks := []CrossHarnessCheckRef{}
	unrunChecks := []CrossHarnessCheckRef{}
	unrelatedReceipts := []CrossHarnessUnrelatedReceipt{}
	lateCorrections := []CrossHarnessLateCorrection{}
	publishedRef := ""
	publishedCandSHA := ""
	authGaps := []CrossHarnessGap{}
	snapLive := strings.ToLower(strings.TrimSpace(snap.Source.Freshness)) == "live" || strings.ToLower(strings.TrimSpace(snap.Source.Freshness)) == "fixture"

	for _, p := range snap.Proofs {
		if p.IsNonProofRecord() {
			continue
		}
		targetRef := strings.TrimSpace(p.TargetRef)
		st := strings.ToLower(strings.TrimSpace(p.Status))
		kindLow := strings.ToLower(strings.TrimSpace(p.Kind))
		app := strings.ToLower(strings.TrimSpace(p.Applicability))
		candApp := strings.ToLower(strings.TrimSpace(p.CandidateApplicability))
		cand := strings.TrimSpace(p.CandidateSHA)

		if taskID != "" && targetRef != "" && targetRef != taskID {
			unrelatedReceipts = append(unrelatedReceipts, CrossHarnessUnrelatedReceipt{
				ProofID:         p.ID,
				TargetRef:       targetRef,
				CandidateSHA:    cand,
				Status:          nonEmptyOr(st, "unknown"),
				ExclusionReason: "wrong_scope",
				Provenance:      "decapod.proof:" + p.ID,
			})
			continue
		}

		// Late correction / retraction record
		if st == "retracted" || st == "superseded" || st == "late_correction" || app == "late_correction" || kindLow == "late_correction" {
			lateCorrections = append(lateCorrections, CrossHarnessLateCorrection{
				RefID:      p.ID,
				Source:     "decapod.proof:" + p.ID,
				Summary:    fmt.Sprintf("Late correction on %s (%s)", nonEmptyOr(p.Kind, p.ID), nonEmptyOr(st, app)),
				RecordedAt: strings.TrimSpace(p.RecordedAt),
				Effect:     nonEmptyOr(st, "corrected"),
			})
			if st == "retracted" || st == "superseded" {
				unresolvedChecks = append(unresolvedChecks, CrossHarnessCheckRef{
					CheckID:      p.ID,
					Label:        nonEmptyOr(p.Kind, p.ID),
					Status:       st,
					CandidateSHA: cand,
					Provenance:   "decapod.proof:" + p.ID,
				})
				continue
			}
		}

		// Wrong candidate revision receipt: never satisfies pinned candidate!
		if eligibleSHA != "" && cand != "" && !strings.EqualFold(cand, eligibleSHA) {
			unrelatedReceipts = append(unrelatedReceipts, CrossHarnessUnrelatedReceipt{
				ProofID:         p.ID,
				TargetRef:       targetRef,
				CandidateSHA:    cand,
				Status:          nonEmptyOr(st, "unknown"),
				ExclusionReason: "wrong_revision",
				Provenance:      "decapod.proof:" + p.ID,
			})
			continue
		}

		// Missing revision binding on a pinned candidate: never satisfies exact candidate!
		if eligibleSHA != "" && cand == "" && (st == "verified" || st == "pass" || st == "passed" || st == "ok" || st == "published") {
			unrelatedReceipts = append(unrelatedReceipts, CrossHarnessUnrelatedReceipt{
				ProofID:         p.ID,
				TargetRef:       targetRef,
				CandidateSHA:    "",
				Status:          nonEmptyOr(st, "unknown"),
				ExclusionReason: "missing_revision_binding",
				Provenance:      "decapod.proof:" + p.ID,
			})
			continue
		}

		// Unrun check: explicitly surface as no_checks_run / unknown (never pass!).
		if st == "not_run" || st == "unrun" || st == "no_checks_run" || st == "unknown" || app == "not_run" {
			chk := CrossHarnessCheckRef{
				CheckID:      p.ID,
				Label:        nonEmptyOr(p.Kind, p.ID),
				Status:       "no_checks_run",
				CandidateSHA: cand,
				Provenance:   "decapod.proof:" + p.ID,
			}
			unrunChecks = append(unrunChecks, chk)
			unresolvedChecks = append(unresolvedChecks, chk)
			continue
		}

		candMatches := eligibleSHA == "" || (cand != "" && strings.EqualFold(cand, eligibleSHA))
		isPublishedRec := (kindLow == "published" || kindLow == "publication" || kindLow == "merge" || st == "published") &&
			snapLive && !p.Revoked && candMatches &&
			candApp != "stale" && candApp != "historical_stale_head" && candApp != "wrong_candidate" &&
			app != "stale" && app != "historical_stale_head" && app != "custody_retired" && app != "wrong_candidate" && !strings.HasPrefix(app, "mismatched_")
		if isPublishedRec {
			publishedRef = p.ID
			publishedCandSHA = cand
			continue
		}

		isCurrentValid := snapLive &&
			!p.Revoked &&
			(st == "verified" || st == "pass" || st == "passed" || st == "ok") &&
			candApp != "stale" && candApp != "historical_stale_head" && candApp != "wrong_candidate" &&
			app != "stale" && app != "historical_stale_head" && app != "custody_retired" && app != "wrong_candidate" && !strings.HasPrefix(app, "mismatched_") &&
			candMatches
		if isCurrentValid {
			verifiedProofByID[p.ID] = p
			verifiedProofs = append(verifiedProofs, CrossHarnessProofRef{
				ProofID:      p.ID,
				Status:       "verified",
				CandidateSHA: cand,
				Freshness:    nonEmptyOr(p.Applicability, "current"),
				Provenance:   "decapod.proof:" + p.ID,
			})
		} else {
			unresolvedChecks = append(unresolvedChecks, CrossHarnessCheckRef{
				CheckID:      p.ID,
				Label:        nonEmptyOr(p.Kind, p.ID),
				Status:       nonEmptyOr(st, "unresolved"),
				CandidateSHA: cand,
				Provenance:   "decapod.proof:" + p.ID,
			})
		}
	}
	var matchedTask *snapshot.Task
	if taskID != "" {
		for i := range snap.Tasks {
			t := &snap.Tasks[i]
			if t.ID != taskID {
				continue
			}
			matchedTask = t
			if t.VerificationState != "verified" && len(verifiedProofs) == 0 {
				unresolvedChecks = append(unresolvedChecks, CrossHarnessCheckRef{
					CheckID:      "task:" + t.ID + ":verification",
					Label:        "Task verification gate (" + t.ID + ")",
					Status:       nonEmptyOr(t.VerificationState, "unverified"),
					CandidateSHA: eligibleSHA,
					Provenance:   "decapod.task:" + t.ID,
				})
			}
		}
	}

	// Detect orphaned parents, cycles, and late arrivals across ALL deduplicated spans
	// using dense integer index arrays (zero secondary string maps for 25,000+ spans, #118).
	const (
		childFlagDur uint8 = 1 << iota
		childFlagTok
		childFlagCost
	)
	const (
		spanFlagCycleBroken uint8 = 1 << iota
		spanFlagOrphaned
	)
	nDedup := len(dedup)
	parentIdx := make([]int, nDedup)
	childFlags := make([]uint8, nDedup)
	spanFlags := make([]uint8, nDedup)
	for i := range dedup {
		rawSp := &raw.Spans[dedup[i].rawIdx]
		p := strings.TrimSpace(rawSp.ParentSpanID)
		if p == "" {
			parentIdx[i] = -1
			continue
		}
		pIdx, exists := seenIdx[p]
		if !exists {
			parentIdx[i] = -2 // missing/orphaned parent sentinel
			continue
		}
		parentIdx[i] = pIdx
		if rawSp.DurationMs != nil {
			childFlags[pIdx] |= childFlagDur
		}
		if rawSp.InputTokens != nil || rawSp.OutputTokens != nil || rawSp.CacheReadTokens != nil || rawSp.CacheWriteTokens != nil {
			childFlags[pIdx] |= childFlagTok
		}
		if rawSp.CostUSD != nil {
			childFlags[pIdx] |= childFlagCost
		}
	}

	// Cycle-safe depth resolver (O(N) dense integer memo, safe for 25,000+ spans without recursion).
	depthMemo := make([]int, nDedup)
	for i := range depthMemo {
		depthMemo[i] = -1
	}
	visitStamp := make([]int, nDedup)
	visitPos := make([]int, nDedup)
	curStamp := 0
	var pathBuf []int

	orphanCount := 0
	cycleCount := 0
	orphanIDs := []string{}
	cycleIDs := []string{}
	lateIDs := []string{}

	resolveDepth := func(startIdx int) int {
		if d := depthMemo[startIdx]; d >= 0 {
			return d
		}
		curStamp++
		pathBuf = pathBuf[:0]
		cur := startIdx
		for {
			if d := depthMemo[cur]; d >= 0 {
				for i := len(pathBuf) - 1; i >= 0; i-- {
					d++
					depthMemo[pathBuf[i]] = d
				}
				return depthMemo[startIdx]
			}
			if visitStamp[cur] == curStamp {
				// Cycle detected! Break cycle cleanly at cur.
				idx := visitPos[cur]
				if spanFlags[cur]&spanFlagCycleBroken == 0 {
					spanFlags[cur] |= spanFlagCycleBroken
					cycleCount++
					if len(cycleIDs) < maxCrossHarnessGapSpanIDs {
						cycleIDs = append(cycleIDs, dedup[cur].sid)
					}
				}
				for j := idx; j < len(pathBuf); j++ {
					depthMemo[pathBuf[j]] = j - idx
				}
				base := 0
				for j := idx - 1; j >= 0; j-- {
					base++
					depthMemo[pathBuf[j]] = base
				}
				return depthMemo[startIdx]
			}
			visitStamp[cur] = curStamp
			visitPos[cur] = len(pathBuf)
			pathBuf = append(pathBuf, cur)
			p := parentIdx[cur]
			if p == -1 {
				d := 0
				for i := len(pathBuf) - 1; i >= 0; i-- {
					depthMemo[pathBuf[i]] = d
					d++
				}
				return depthMemo[startIdx]
			}
			if p == -2 {
				if spanFlags[cur]&spanFlagOrphaned == 0 {
					spanFlags[cur] |= spanFlagOrphaned
					orphanCount++
					if len(orphanIDs) < maxCrossHarnessGapSpanIDs {
						orphanIDs = append(orphanIDs, dedup[cur].sid)
					}
				}
				d := 0
				for i := len(pathBuf) - 1; i >= 0; i-- {
					depthMemo[pathBuf[i]] = d
					d++
				}
				return depthMemo[startIdx]
			}
			cur = p
		}
	}

	// Build normalized span slice (windowed for O(window) formatting/regex work on 25k+ spans).
	totalSpans := nDedup
	start := offset
	if start > totalSpans {
		start = totalSpans
	}
	end := start + limit
	if end > totalSpans {
		end = totalSpans
	}
	windowSpans := make([]CrossHarnessSpan, 0, end-start)
	sessionBaseRef := buildRedactedStableRef(nonEmptyOr(repoID, defaultRepoID), sessionID, obsRev, "")
	var maxPrevTS time.Time
	var lastParsedTSRaw string
	var lastParsedTS time.Time
	var lastParsedTSOK bool
	hasRetries := false
	hasWaiting := false
	hasActive := false
	hasCompaction := false
	hasStalled := false
	hasGreenCommand := false
	retryCount := 0

	type attemptAcc struct {
		attempt         int
		spanCount       int
		hasFailed       bool
		hasRetry        bool
		hasActive       bool
		hasCompleted    bool
		durSum          int64
		durCnt          int
		durEst          bool
		inTokSum        int64
		inTokCnt        int
		outTokSum       int64
		outTokCnt       int
		cacheReadSum    int64
		cacheReadCnt    int
		cacheWriteSum   int64
		cacheWriteCnt   int
		tokEst          bool
		costSum         float64
		costCnt         int
		costEst         bool
		qualifiedVerify bool
	}
	attemptMap := map[int]*attemptAcc{}
	attemptOrder := []int{}
	getAttemptAcc := func(att int) *attemptAcc {
		if a, ok := attemptMap[att]; ok {
			return a
		}
		a := &attemptAcc{attempt: att}
		attemptMap[att] = a
		attemptOrder = append(attemptOrder, att)
		return a
	}

	// Metric accumulators: leaf-only token/cost summation avoids double-counting parent rollups.
	var (
		durObservedSum, durEstimatedSum int64
		durObservedCnt, durEstimatedCnt int
		durUnknownCnt                   int

		inTokSum, outTokSum, cacheReadSum, cacheWriteSum int64
		inTokCnt, outTokCnt, cacheReadCnt, cacheWriteCnt int
		tokEstimated                                     bool

		costSum       float64
		costCnt       int
		costEstimated bool
	)

	sessionCostBasis := normalizeCostBasis(raw.CostBasis)
	for spanIdx := range dedup {
		inWindow := spanIdx >= start && spanIdx < end
		acc := &dedup[spanIdx]
		sid := acc.sid
		sp := &raw.Spans[acc.rawIdx]
		depth := resolveDepth(spanIdx)
		kind := normalizeSpanKind(sp.Kind)

		if strings.TrimSpace(sp.RawPrompt) != "" {
			secretsRedacted++
		}
		if strings.TrimSpace(sp.HiddenReasoning) != "" {
			secretsRedacted++
		}

		late := sp.LateArrival
		rawTS := strings.TrimSpace(sp.StartedAt)
		if rawTS != "" {
			var t time.Time
			var okTS bool
			if rawTS == lastParsedTSRaw {
				t = lastParsedTS
				okTS = lastParsedTSOK
			} else {
				var pErr error
				t, pErr = time.Parse(time.RFC3339Nano, rawTS)
				okTS = pErr == nil
				lastParsedTSRaw = rawTS
				lastParsedTS = t
				lastParsedTSOK = okTS
			}
			if okTS {
				if !maxPrevTS.IsZero() && t.Before(maxPrevTS) {
					late = true
				} else if t.After(maxPrevTS) {
					maxPrevTS = t
				}
			}
		}
		cleanTitle := ""
		cleanTool := ""
		if inWindow || late {
			var titleRedacted, toolRedacted int
			cleanTitle, titleRedacted = scrubCrossHarnessText(nonEmptyOr(sp.Title, kind+" "+sid))
			secretsRedacted += titleRedacted
			if inWindow {
				cleanTool, toolRedacted = scrubCrossHarnessText(sp.ToolName)
				secretsRedacted += toolRedacted
			}
		}
		if late && len(lateIDs) < maxCrossHarnessGapSpanIDs {
			lateIDs = append(lateIDs, sid)
		}
		if late {
			lateCorrections = append(lateCorrections, CrossHarnessLateCorrection{
				RefID:      sid,
				Source:     nonEmptyOr(sp.Provenance, adapterID),
				Summary:    cleanTitle,
				RecordedAt: rawTS,
				Effect:     "late_span_observed",
			})
		}

		cFlags := childFlags[spanIdx]
		durQual := normalizeMetricQuality(sp.DurationQuality, sp.DurationMs != nil, sessionStale)
		var durVal *int64
		countDur := cFlags&childFlagDur == 0
		if sp.DurationMs != nil && durQual != "unknown" {
			v := *sp.DurationMs
			if v < 0 {
				v = 0
			}
			durVal = &v
			if countDur {
				if durQual == "estimated" {
					durEstimatedSum += v
					durEstimatedCnt++
				} else {
					durObservedSum += v
					durObservedCnt++
				}
			}
		} else if countDur {
			durUnknownCnt++
		}

		countTok := cFlags&childFlagTok == 0
		inQual := normalizeMetricQuality(sp.TokenQuality, sp.InputTokens != nil, sessionStale)
		var inVal *int64
		if sp.InputTokens != nil && inQual != "unknown" {
			v := *sp.InputTokens
			inVal = &v
			if countTok {
				inTokSum += v
				inTokCnt++
				if inQual == "estimated" {
					tokEstimated = true
				}
			}
		}
		outQual := normalizeMetricQuality(sp.TokenQuality, sp.OutputTokens != nil, sessionStale)
		var outVal *int64
		if sp.OutputTokens != nil && outQual != "unknown" {
			v := *sp.OutputTokens
			outVal = &v
			if countTok {
				outTokSum += v
				outTokCnt++
				if outQual == "estimated" {
					tokEstimated = true
				}
			}
		}
		crQual := normalizeMetricQuality(sp.TokenQuality, sp.CacheReadTokens != nil, sessionStale)
		var crVal *int64
		if sp.CacheReadTokens != nil && crQual != "unknown" {
			v := *sp.CacheReadTokens
			crVal = &v
			if countTok {
				cacheReadSum += v
				cacheReadCnt++
			}
		}
		cwQual := normalizeMetricQuality(sp.TokenQuality, sp.CacheWriteTokens != nil, sessionStale)
		var cwVal *int64
		if sp.CacheWriteTokens != nil && cwQual != "unknown" {
			v := *sp.CacheWriteTokens
			cwVal = &v
			if countTok {
				cacheWriteSum += v
				cacheWriteCnt++
			}
		}

		spCostBasis := normalizeCostBasis(sp.CostBasis)
		if spCostBasis == "unknown" {
			spCostBasis = sessionCostBasis
		}
		costQual := normalizeMetricQuality(sp.CostQuality, sp.CostUSD != nil, sessionStale)
		var costVal *float64
		countCost := cFlags&childFlagCost == 0
		if sp.CostUSD != nil && costQual != "unknown" {
			v := *sp.CostUSD
			costVal = &v
			if countCost {
				costSum += v
				costCnt++
				if costQual == "estimated" || spCostBasis == "list_equivalent_estimate" {
					costEstimated = true
				}
			}
		}

		// Independent verification requires an actual canonical Decapod proof for the exact candidate!
		verifiedSpan := false
		if kind == "verified_outcome" && strings.TrimSpace(sp.ProofRef) != "" && revMatch != "mismatch" && bindingState == "bound_verified" {
			if _, ok := verifiedProofByID[strings.TrimSpace(sp.ProofRef)]; ok {
				verifiedSpan = true
			}
		}

		st := strings.ToLower(strings.TrimSpace(sp.Status))
		if st == "" {
			st = "ok"
		}
		if sessionStale && st == "ok" {
			st = "stale"
		}
		if kind == "retry" || st == "retry" {
			hasRetries = true
			retryCount++
		}
		if kind == "waiting" || st == "waiting" {
			hasWaiting = true
		}
		if kind == "context_compaction" {
			hasCompaction = true
		}
		if st == "stalled" || st == "blocked" {
			hasStalled = true
		}
		if st == "running" || st == "active" {
			hasActive = true
		}
		if (kind == "tool_call" || kind == "model_call" || kind == "child_run") && (st == "ok" || st == "pass" || st == "passed" || st == "completed") {
			hasGreenCommand = true
		}

		// Accumulate compact per-attempt usage without double-counting parent rollups or duplicates.
		attNum := sp.Attempt
		if attNum <= 0 {
			attNum = 1
		}
		aAcc := getAttemptAcc(attNum)
		aAcc.spanCount++
		switch st {
		case "fail", "failed", "error":
			aAcc.hasFailed = true
		case "retry":
			aAcc.hasRetry = true
		case "running", "active":
			aAcc.hasActive = true
		case "ok", "pass", "passed", "completed":
			aAcc.hasCompleted = true
		}
		if kind == "retry" {
			aAcc.hasRetry = true
		}
		if verifiedSpan {
			aAcc.qualifiedVerify = true
		}
		if countDur && durVal != nil {
			aAcc.durSum += *durVal
			aAcc.durCnt++
			if durQual == "estimated" {
				aAcc.durEst = true
			}
		}
		if countTok {
			if inVal != nil {
				aAcc.inTokSum += *inVal
				aAcc.inTokCnt++
				if inQual == "estimated" {
					aAcc.tokEst = true
				}
			}
			if outVal != nil {
				aAcc.outTokSum += *outVal
				aAcc.outTokCnt++
				if outQual == "estimated" {
					aAcc.tokEst = true
				}
			}
			if crVal != nil {
				aAcc.cacheReadSum += *crVal
				aAcc.cacheReadCnt++
			}
			if cwVal != nil {
				aAcc.cacheWriteSum += *cwVal
				aAcc.cacheWriteCnt++
			}
		}
		if countCost && costVal != nil {
			aAcc.costSum += *costVal
			aAcc.costCnt++
			if costQual == "estimated" || spCostBasis == "list_equivalent_estimate" {
				aAcc.costEst = true
			}
		}

		if !inWindow {
			continue
		}

		parentOut := strings.TrimSpace(sp.ParentSpanID)
		if spanFlags[spanIdx]&spanFlagCycleBroken != 0 {
			parentOut = ""
		}

		windowSpans = append(windowSpans, CrossHarnessSpan{
			SpanID:       sid,
			ParentSpanID: parentOut,
			Kind:         kind,
			Title:        cleanTitle,
			StartedAt:    strings.TrimSpace(sp.StartedAt),
			EndedAt:      strings.TrimSpace(sp.EndedAt),
			Seq:          sp.Seq,
			Status:       st,
			DurationMs: CrossHarnessIntMetric{
				Value:       durVal,
				Unit:        "ms",
				Status:      durQual,
				Denominator: "1 span",
				Provenance:  nonEmptyOr(sp.Provenance, adapterID),
			},
			InputTokens: CrossHarnessIntMetric{
				Value:       inVal,
				Unit:        "tokens",
				Status:      inQual,
				Denominator: "1 span",
				Provenance:  nonEmptyOr(sp.Provenance, adapterID),
			},
			OutputTokens: CrossHarnessIntMetric{
				Value:       outVal,
				Unit:        "tokens",
				Status:      outQual,
				Denominator: "1 span",
				Provenance:  nonEmptyOr(sp.Provenance, adapterID),
			},
			CacheReadTokens: CrossHarnessIntMetric{
				Value:       crVal,
				Unit:        "tokens",
				Status:      crQual,
				Denominator: "1 span",
				Provenance:  nonEmptyOr(sp.Provenance, adapterID),
			},
			CacheWriteTokens: CrossHarnessIntMetric{
				Value:       cwVal,
				Unit:        "tokens",
				Status:      cwQual,
				Denominator: "1 span",
				Provenance:  nonEmptyOr(sp.Provenance, adapterID),
			},
			CostUSD: CrossHarnessFloatMetric{
				Value:       costVal,
				Unit:        "usd",
				Status:      costQual,
				Denominator: spCostBasis,
				Provenance:  nonEmptyOr(sp.Provenance, adapterID),
			},
			CostBasis:             spCostBasis,
			Harness:               nonEmptyOr(strings.ToLower(strings.TrimSpace(sp.Harness)), harness),
			Provider:              nonEmptyOr(strings.TrimSpace(sp.Provider), providerName),
			Model:                 nonEmptyOr(strings.TrimSpace(sp.Model), modelName),
			AdapterID:             nonEmptyOr(strings.TrimSpace(sp.AdapterID), adapterID),
			ToolName:              cleanTool,
			Attempt:               sp.Attempt,
			Depth:                 depth,
			OrphanedParent:        spanFlags[spanIdx]&spanFlagOrphaned != 0,
			LateArrival:           late,
			CycleBroken:           spanFlags[spanIdx]&spanFlagCycleBroken != 0,
			DuplicateCount:        acc.dupCount,
			IndependentlyVerified: verifiedSpan,
			ActivityOnly:          !verifiedSpan,
			ProofRef:              strings.TrimSpace(sp.ProofRef),
			StableRef:             sessionBaseRef + "#" + sanitizeStableRefSegment(sid, "span"),
		})
	}

	if len(orphanIDs) > 0 {
		sourceGaps = append(sourceGaps, CrossHarnessGap{
			Code:     "lost_or_orphaned_spans",
			Severity: "warning",
			Summary:  fmt.Sprintf("%d span(s) reference a missing/lost parent span.", orphanCount),
			SpanIDs:  orphanIDs,
		})
	}
	if len(lateIDs) > 0 {
		sourceGaps = append(sourceGaps, CrossHarnessGap{
			Code:     "late_spans",
			Severity: "info",
			Summary:  fmt.Sprintf("%d span(s) arrived out of chronological order.", len(lateIDs)),
			SpanIDs:  lateIDs,
		})
	}
	if len(cycleIDs) > 0 {
		sourceGaps = append(sourceGaps, CrossHarnessGap{
			Code:     "cyclic_span_refs_broken",
			Severity: "warning",
			Summary:  fmt.Sprintf("Broke %d cyclic parent_span_id reference(s) to preserve finite causal inspection.", cycleCount),
			SpanIDs:  cycleIDs,
		})
	}
	if secretsRedacted > 0 {
		sourceGaps = append(sourceGaps, CrossHarnessGap{
			Code:     "sensitive_content_omitted",
			Severity: "info",
			Summary:  "Raw conversations, hidden reasoning, or credential-like tokens were omitted before projection.",
		})
	}

	// Build honest usage summary (NEVER blend observed+estimated silently, NEVER equate unknown with 0!).
	mkIntMetric := func(sum int64, cnt int, est bool, unit, denom, prov string) CrossHarnessIntMetric {
		if cnt == 0 {
			return CrossHarnessIntMetric{Value: nil, Unit: unit, Status: "unknown", Denominator: denom, Provenance: "not_observed"}
		}
		v := sum
		st := "observed"
		if sessionStale {
			st = "stale"
		} else if est {
			st = "estimated"
		}
		return CrossHarnessIntMetric{Value: &v, Unit: unit, Status: st, Denominator: denom, Provenance: prov}
	}

	durMetric := CrossHarnessIntMetric{Value: nil, Unit: "ms", Status: "unknown", Denominator: fmt.Sprintf("0/%d spans", totalSpans), Provenance: "not_observed"}
	if durObservedCnt > 0 && durEstimatedCnt == 0 {
		v := durObservedSum
		st := "observed"
		if sessionStale {
			st = "stale"
		}
		durMetric = CrossHarnessIntMetric{Value: &v, Unit: "ms", Status: st, Denominator: fmt.Sprintf("%d leaf span(s), %d unknown", durObservedCnt, durUnknownCnt), Provenance: adapterID}
	} else if durObservedCnt > 0 || durEstimatedCnt > 0 {
		v := durObservedSum + durEstimatedSum
		st := "estimated"
		if sessionStale {
			st = "stale"
		}
		durMetric = CrossHarnessIntMetric{Value: &v, Unit: "ms", Status: st, Denominator: fmt.Sprintf("%d observed + %d estimated leaf span(s)", durObservedCnt, durEstimatedCnt), Provenance: adapterID}
	}

	costMetric := CrossHarnessFloatMetric{Value: nil, Unit: "usd", Status: "unknown", Denominator: sessionCostBasis, Provenance: "not_observed"}
	if costCnt > 0 {
		v := float64(int64(costSum*100000+0.5)) / 100000.0
		st := "observed"
		if sessionStale {
			st = "stale"
		} else if costEstimated || sessionCostBasis == "list_equivalent_estimate" {
			st = "estimated"
		}
		costMetric = CrossHarnessFloatMetric{Value: &v, Unit: "usd", Status: st, Denominator: fmt.Sprintf("%d leaf span(s) (%s)", costCnt, sessionCostBasis), Provenance: adapterID}
	}

	// Strictly separate execution activity status from Decapod verification authority!
	activityStatus := "spans_completed"
	if totalSpans == 0 {
		activityStatus = "no_activity_observed"
	} else if sessionStale {
		activityStatus = "stale_observation"
	} else if hasStalled {
		activityStatus = "stalled"
	} else if hasActive {
		activityStatus = "active"
	} else if hasWaiting {
		activityStatus = "waiting"
	} else if hasRetries {
		activityStatus = "retries_observed"
	} else if hasCompaction {
		activityStatus = "compaction_observed"
	}

	verStatus := "unverified_activity_only"
	exactVerified := false
	explanation := "Execution activity was observed, but no canonical Decapod verification receipt binds this session to the exact eligible candidate."

	if bindingState == "unbound_external" {
		verStatus = "unverified_activity_only"
		authGaps = append(authGaps, CrossHarnessGap{
			Code:     "no_decapod_candidate_binding",
			Severity: "warning",
			Summary:  "Unbound external session cannot establish verification or admission authority in Decapod.",
		})
	} else if revMatch == "mismatch" {
		verStatus = "stale_revision_mismatch"
		authGaps = append(authGaps, CrossHarnessGap{
			Code:     "candidate_revision_mismatch",
			Severity: "warning",
			Summary:  "Observed session revision differs from selected candidate revision; historical trace cannot verify current candidate.",
		})
		explanation = "Session belongs to a different revision than the selected candidate; activity is not valid verification for the active candidate."
	} else if !snapLive {
		verStatus = "unknown"
		authGaps = append(authGaps, CrossHarnessGap{
			Code:     "verification_authority_stale",
			Severity: "warning",
			Summary:  "Decapod verification authority is stale or disconnected; verification status remains unknown.",
		})
		explanation = "Decapod ledger is not live; verification cannot be claimed from cached or external activity."
	} else if len(unresolvedChecks) > 0 {
		hasFailed := false
		hasOtherNonUnrun := false
		for _, chk := range unresolvedChecks {
			if chk.Status == "fail" || chk.Status == "failed" || chk.Status == "error" {
				hasFailed = true
				break
			}
			if chk.Status != "no_checks_run" && !strings.HasPrefix(chk.CheckID, "task:") {
				hasOtherNonUnrun = true
			}
		}
		if hasFailed {
			verStatus = "failed_checks"
			explanation = "One or more required Decapod verification checks failed for the candidate; green execution spans do not override failed checks."
		} else if len(unrunChecks) > 0 && !hasOtherNonUnrun {
			verStatus = "no_checks_run"
			explanation = "Required Decapod verification checks have not been run; unrun checks remain unknown and never pass."
		} else {
			verStatus = "unresolved_checks"
			explanation = "Decapod verification checks remain unresolved for the exact eligible candidate; execution activity is not completion."
		}
		authGaps = append(authGaps, CrossHarnessGap{
			Code:     "unresolved_decapod_checks",
			Severity: "warning",
			Summary:  fmt.Sprintf("%d Decapod check(s) remain unresolved for candidate %s.", len(unresolvedChecks), crossHarnessShortSHA(eligibleSHA)),
		})
	} else if len(verifiedProofs) > 0 && bindingState == "bound_verified" && revMatch != "mismatch" {
		verStatus = "verified_exact_candidate"
		exactVerified = true
		explanation = "Independently verified by canonical Decapod proof bound to the exact eligible candidate revision (separate from execution activity)."
	} else {
		authGaps = append(authGaps, CrossHarnessGap{
			Code:     "missing_canonical_proof",
			Severity: "info",
			Summary:  "No canonical Decapod proof receipt is linked to this session yet.",
		})
	}

	// Build 4-column Outcome, Resource & Proof Projection.
	sort.Ints(attemptOrder)
	attempts := make([]CrossHarnessAttemptSummary, 0, len(attemptOrder))
	failedAttempts := 0
	latestAttemptState := "unknown"
	for _, attNum := range attemptOrder {
		a := attemptMap[attNum]
		aState := "unknown"
		if a.hasFailed {
			aState = "failed"
			failedAttempts++
		} else if a.hasActive {
			aState = "active"
		} else if a.hasRetry {
			aState = "retry"
		} else if a.hasCompleted {
			aState = "completed"
		}
		latestAttemptState = aState
		aCostMetric := CrossHarnessFloatMetric{Value: nil, Unit: "usd", Status: "unknown", Denominator: sessionCostBasis, Provenance: "not_observed"}
		if a.costCnt > 0 {
			cv := float64(int64(a.costSum*100000+0.5)) / 100000.0
			cst := "observed"
			if sessionStale {
				cst = "stale"
			} else if a.costEst || sessionCostBasis == "list_equivalent_estimate" {
				cst = "estimated"
			}
			aCostMetric = CrossHarnessFloatMetric{Value: &cv, Unit: "usd", Status: cst, Denominator: fmt.Sprintf("attempt %d (%s)", attNum, sessionCostBasis), Provenance: adapterID}
		}
		attempts = append(attempts, CrossHarnessAttemptSummary{
			Attempt:          attNum,
			State:            aState,
			SpanCount:        a.spanCount,
			DurationMs:       mkIntMetric(a.durSum, a.durCnt, a.durEst, "ms", fmt.Sprintf("attempt %d", attNum), adapterID),
			InputTokens:      mkIntMetric(a.inTokSum, a.inTokCnt, a.tokEst, "tokens", fmt.Sprintf("attempt %d", attNum), adapterID),
			OutputTokens:     mkIntMetric(a.outTokSum, a.outTokCnt, a.tokEst, "tokens", fmt.Sprintf("attempt %d", attNum), adapterID),
			CacheReadTokens:  mkIntMetric(a.cacheReadSum, a.cacheReadCnt, a.tokEst, "tokens", fmt.Sprintf("attempt %d", attNum), adapterID),
			CacheWriteTokens: mkIntMetric(a.cacheWriteSum, a.cacheWriteCnt, a.tokEst, "tokens", fmt.Sprintf("attempt %d", attNum), adapterID),
			CostUSD:          aCostMetric,
			QualifiedOutcome: exactVerified && a.qualifiedVerify && !a.hasFailed,
		})
	}

	costClass := normalizeCostClass(sessionCostBasis)
	qualifiedOutcomeCount := 0
	if exactVerified {
		qualifiedOutcomeCount = 1
	}
	costPerOutcome := CrossHarnessCostPerOutcome{
		Value:             nil,
		Unit:              "usd_per_outcome",
		Status:            "unknown",
		Denominator:       qualifiedOutcomeCount,
		DenominatorStatus: "unknown",
		DisplayAllowed:    false,
	}
	switch {
	case qualifiedOutcomeCount == 0:
		costPerOutcome.SuppressionReason = "Denominator is unknown/zero: no independently qualified outcome exists for this candidate."
	case costMetric.Value == nil || costMetric.Status == "unknown":
		costPerOutcome.DenominatorStatus = "observed"
		costPerOutcome.SuppressionReason = "Resource cost is unknown; unknown cost is never coerced to zero."
	case costClass == "included_subscription" || costClass == "local" || costClass == "unknown":
		costPerOutcome.DenominatorStatus = "observed"
		costPerOutcome.SuppressionReason = fmt.Sprintf("Cost class %q does not represent metered per-outcome spend.", costClass)
	default:
		v := float64(int64((*costMetric.Value/float64(qualifiedOutcomeCount))*100000+0.5)) / 100000.0
		costPerOutcome.Value = &v
		costPerOutcome.Status = costMetric.Status
		costPerOutcome.DenominatorStatus = "observed"
		costPerOutcome.DisplayAllowed = true
	}

	requestedState := "untracked_external"
	acceptedState := "unaccepted"
	if matchedTask != nil {
		requestedState = nonEmptyOr(strings.ToLower(strings.TrimSpace(matchedTask.Status)), "requested")
		acceptedState = "accepted"
	} else if taskID != "" && bindingState != "unbound_external" {
		requestedState = "requested"
		acceptedState = "unknown"
	}

	completionStatus := verStatus
	if exactVerified {
		completionStatus = "qualified"
	} else if hasGreenCommand && len(unresolvedChecks) > 0 && verStatus == "unresolved_checks" {
		completionStatus = "unqualified_green_activity_unmet_predicate"
	}

	pubOutcome := CrossHarnessPublishedProjection{
		Status:       "unpublished",
		Published:    false,
		CandidateSHA: eligibleSHA,
		Explanation:  "Candidate has no canonical publication receipt bound to the exact revision.",
	}
	if !snapLive || bindingState == "unbound_external" {
		pubOutcome.Status = "unknown"
		pubOutcome.Explanation = "Publication status is unknown because the session is unbound or the Decapod snapshot is not live."
	} else if exactVerified && publishedRef != "" {
		pubOutcome.Status = "published"
		pubOutcome.Published = true
		pubOutcome.PublishedRef = publishedRef
		pubOutcome.CandidateSHA = nonEmptyOr(publishedCandSHA, eligibleSHA)
		pubOutcome.Explanation = "Published outcome bound to independently qualified exact candidate revision."
	} else if !exactVerified && publishedRef != "" {
		pubOutcome.Status = "unpublished"
		pubOutcome.Explanation = "Publication receipt cannot promote an unqualified candidate to published."
	}

	usageSummary := CrossHarnessUsageSummary{
		DurationMs:               durMetric,
		InputTokens:              mkIntMetric(inTokSum, inTokCnt, tokEstimated, "tokens", fmt.Sprintf("%d leaf span(s)", inTokCnt), adapterID),
		OutputTokens:             mkIntMetric(outTokSum, outTokCnt, tokEstimated, "tokens", fmt.Sprintf("%d leaf span(s)", outTokCnt), adapterID),
		CacheReadTokens:          mkIntMetric(cacheReadSum, cacheReadCnt, tokEstimated, "tokens", fmt.Sprintf("%d leaf span(s)", cacheReadCnt), adapterID),
		CacheWriteTokens:         mkIntMetric(cacheWriteSum, cacheWriteCnt, tokEstimated, "tokens", fmt.Sprintf("%d leaf span(s)", cacheWriteCnt), adapterID),
		CostUSD:                  costMetric,
		CostBasis:                sessionCostBasis,
		CostDisclosure:           nonEmptyOr(raw.CostDisclosure, defaultCostDisclosure(sessionCostBasis)),
		DuplicateCountsPrevented: true,
	}

	outcomeProj := CrossHarnessOutcomeProjection{
		RequestedAcceptedObservedWork: CrossHarnessWorkProjection{
			RequestedState:         requestedState,
			AcceptedState:          acceptedState,
			ObservedActivityState:  activityStatus,
			AttemptState:           latestAttemptState,
			CompactionObserved:     hasCompaction,
			StalledObserved:        hasStalled,
			LateCorrectionObserved: len(lateCorrections) > 0,
			LateCorrections:        lateCorrections,
			AuthorityNote:          "Activity and authorization are distinct from independent proof; read-only external observations never authorize work.",
		},
		ActualResourceConsumption: CrossHarnessResourceProjection{
			ElapsedMs:        usageSummary.DurationMs,
			InputTokens:      usageSummary.InputTokens,
			OutputTokens:     usageSummary.OutputTokens,
			CacheReadTokens:  usageSummary.CacheReadTokens,
			CacheWriteTokens: usageSummary.CacheWriteTokens,
			CostUSD:          usageSummary.CostUSD,
			CostClass:        costClass,
			CostDisclosure:   usageSummary.CostDisclosure,
			Attempts:         attempts,
			Aggregate: CrossHarnessAggregateUsage{
				TotalAttempts:           len(attempts),
				FailedAttempts:          failedAttempts,
				RetryCount:              retryCount,
				DeduplicatedSpans:       totalDuplicates,
				DoubleCountingPrevented: true,
			},
			CostPerOutcome: costPerOutcome,
		},
		IndependentlyQualifiedCompletion: CrossHarnessCompletionProjection{
			Status:               completionStatus,
			Qualified:            exactVerified,
			EligibleCandidateSHA: eligibleSHA,
			ExactRevisionBound:   bindingState == "bound_verified" && revMatch == "exact",
			UnrunChecks:          unrunChecks,
			UnresolvedPredicates: unresolvedChecks,
			UnrelatedReceipts:    unrelatedReceipts,
			VerifiedProofs:       verifiedProofs,
			LateCorrections:      lateCorrections,
			Explanation:          explanation,
		},
		PublishedOutcome: pubOutcome,
	}

	return CrossHarnessSession{
		SessionID:         sessionID,
		StableRef:         sessionBaseRef,
		Harness:           harness,
		AdapterID:         adapterID,
		AdapterKind:       adapterKind,
		Provider:          providerName,
		Model:             modelName,
		RepoID:            repoID,
		TaskID:            taskID,
		ObservedRevision:  obsRev,
		SelectedRevision:  selectedRev,
		RevisionMatch:     revMatch,
		BindingState:      bindingState,
		Freshness:         freshness,
		AuthorityBoundary: crossHarnessAuthorityBoundary,
		StartedAt:         strings.TrimSpace(raw.StartedAt),
		UpdatedAt:         strings.TrimSpace(raw.UpdatedAt),
		Usage: usageSummary,
		Verification: CrossHarnessVerificationBoundary{
			ActivityStatus:                activityStatus,
			DecapodVerificationStatus:     verStatus,
			EligibleCandidateSHA:          eligibleSHA,
			ExactCandidateVerified:        exactVerified,
			ActivityNeverProvesCompletion: true,
			UnresolvedChecks:              unresolvedChecks,
			VerifiedProofs:                verifiedProofs,
			AuthorityEvidenceGaps:         authGaps,
			Explanation:                   explanation,
		},
		OutcomeProjection: outcomeProj,
		SourceGaps:        sourceGaps,
		SpanTotal:         totalSpans,
		DeduplicatedSpans: totalDuplicates,
		OrphanedSpans:     orphanCount,
		LateSpans:         len(lateIDs),
		CyclicRefsBroken:  cycleCount,
		SecretsRedacted:   secretsRedacted,
		Window: CrossHarnessSpanWindow{
			Offset:                 start,
			Limit:                  limit,
			Returned:               len(windowSpans),
			Total:                  totalSpans,
			HasMore:                end < totalSpans,
			VirtualizedRecommended: totalSpans > 100,
		},
		Spans: windowSpans,
	}
}

func crossHarnessShortSHA(sha string) string {
	s := strings.TrimSpace(sha)
	if len(s) > 12 {
		return s[:12]
	}
	if s == "" {
		return "unknown"
	}
	return s
}

func collectLocalCrossHarnessObservation(
	ctx context.Context,
	repoID string,
	repoRoot string,
	snap snapshot.Snapshot,
	optInExternal bool,
) CrossHarnessRawObservation {
	out := CrossHarnessRawObservation{
		Adapters: defaultCrossHarnessAdapters(optInExternal),
	}

	// 1. Read-only Amnion session projection from existing .decapod/data/decapod.db (never mutating, never emitting raw prompts).
	if strings.TrimSpace(repoRoot) != "" {
		dbPath := filepath.Join(repoRoot, ".decapod", "data", "decapod.db")
		if amnSessions, err := readAmnionSessionsReadOnly(ctx, dbPath, repoID, snap.Source.HeadSHA); err == nil {
			out.Sessions = append(out.Sessions, amnSessions...)
		}

		// 2. Opt-in Pincher portable host observation file (if present, read-only, zero background collector).
		if optInExternal {
			pincherPath := filepath.Join(repoRoot, ".decapod", "data", "pincher-observations.json")
			if pincherSessions, gaps := readPincherObservationsReadOnly(pincherPath); len(pincherSessions) > 0 || len(gaps) > 0 {
				out.Sessions = append(out.Sessions, pincherSessions...)
				out.SourceGaps = append(out.SourceGaps, gaps...)
			}
		}
	}

	// 3. Reconcile Decapod ledger events into a read-only fallback session if no Amnion/Pincher session exists yet.
	if len(out.Sessions) == 0 && len(snap.Events) > 0 {
		out.Sessions = append(out.Sessions, buildDecapodLedgerSession(repoID, snap))
	}

	return out
}

func readAmnionSessionsReadOnly(ctx context.Context, dbPath, repoID, headSHA string) ([]CrossHarnessRawSession, error) {
	st, err := os.Stat(dbPath)
	if err != nil || !st.Mode().IsRegular() {
		return nil, err
	}
	dsn := "file:" + filepath.ToSlash(dbPath) + "?mode=ro&_pragma=busy_timeout(200)"
	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, err
	}
	defer db.Close()

	rows, err := db.QueryContext(ctx, `
		SELECT id, repo_id, todo_ids_json, harness, model, state, run_id, created_at, updated_at
		FROM amnion_sessions
		ORDER BY updated_at DESC
		LIMIT 32
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []CrossHarnessRawSession
	for rows.Next() {
		var id, sRepo, todoJSON, harness, model, state, runID, createdAt, updatedAt string
		if err := rows.Scan(&id, &sRepo, &todoJSON, &harness, &model, &state, &runID, &createdAt, &updatedAt); err != nil {
			continue
		}
		var todoIDs []string
		_ = json.Unmarshal([]byte(todoJSON), &todoIDs)
		taskID := ""
		if len(todoIDs) > 0 {
			taskID = todoIDs[0]
		}
		if strings.TrimSpace(sRepo) == "" {
			sRepo = repoID
		}
		out = append(out, CrossHarnessRawSession{
			SessionID:        id,
			Harness:          nonEmptyOr(harness, "antigravity"),
			AdapterID:        "amnion.projection.v1",
			AdapterKind:      "amnion_projection",
			Provider:         inferProviderFromHarness(harness),
			Model:            nonEmptyOr(model, "latest"),
			RepoID:           sRepo,
			TaskID:           taskID,
			ObservedRevision: headSHA,
			Freshness:        "observed",
			StartedAt:        createdAt,
			UpdatedAt:        updatedAt,
			CostBasis:        "unknown",
			Spans: []CrossHarnessRawSpan{
				{
					SpanID:     id + ":dispatch",
					Kind:       "handoff",
					Title:      "Amnion session route (" + nonEmptyOr(state, "recorded") + ")",
					StartedAt:  createdAt,
					EndedAt:    updatedAt,
					Seq:        1,
					Status:     "ok",
					Harness:    nonEmptyOr(harness, "antigravity"),
					Model:      nonEmptyOr(model, "latest"),
					AdapterID:  "amnion.projection.v1",
					Provenance: "amnion_sessions:" + id,
				},
			},
		})
	}
	return out, nil
}

type cachedPincherObs struct {
	mtimeNano int64
	size      int64
	sessions  []CrossHarnessRawSession
	gaps      []CrossHarnessGap
}

var (
	pincherObsCacheMu sync.RWMutex
	pincherObsCache   = map[string]cachedPincherObs{}
)

const maxPincherObsCacheEntries = 4

// flushPincherObservationCache releases parsed host observation cache entries
// on explicit workstation resource reclaim (#118/#124/#126).
func flushPincherObservationCache() int {
	pincherObsCacheMu.Lock()
	n := len(pincherObsCache)
	pincherObsCache = map[string]cachedPincherObs{}
	pincherObsCacheMu.Unlock()
	return n
}

func readPincherObservationsReadOnly(path string) ([]CrossHarnessRawSession, []CrossHarnessGap) {
	info, err := os.Stat(path)
	if err != nil || !info.Mode().IsRegular() {
		return nil, nil
	}
	if info.Size() > maxCrossHarnessObsFileBytes {
		return nil, []CrossHarnessGap{{
			Code:     "pincher_observation_cap_exceeded",
			Severity: "warning",
			Summary:  "Local Pincher observation file exceeded the 8 MiB read-only bound.",
		}}
	}
	mtimeNano := info.ModTime().UnixNano()
	size := info.Size()
	pincherObsCacheMu.RLock()
	if cached, ok := pincherObsCache[path]; ok && cached.mtimeNano == mtimeNano && cached.size == size {
		pincherObsCacheMu.RUnlock()
		return append([]CrossHarnessRawSession(nil), cached.sessions...), append([]CrossHarnessGap(nil), cached.gaps...)
	}
	pincherObsCacheMu.RUnlock()

	f, err := os.Open(path)
	if err != nil {
		return nil, nil
	}
	defer f.Close()
	raw, err := io.ReadAll(io.LimitReader(f, maxCrossHarnessObsFileBytes+1))
	if err != nil || len(raw) > maxCrossHarnessObsFileBytes {
		return nil, nil
	}
	var payload struct {
		Sessions []CrossHarnessRawSession `json:"sessions"`
	}
	if err := json.Unmarshal(raw, &payload); err != nil {
		return nil, []CrossHarnessGap{{
			Code:     "pincher_observation_malformed",
			Severity: "warning",
			Summary:  "Local Pincher observation JSON was malformed and ignored safely.",
		}}
	}
	for i := range payload.Sessions {
		payload.Sessions[i].ExternalOnly = true
		if payload.Sessions[i].AdapterID == "" {
			payload.Sessions[i].AdapterID = "pincher.observation.v1"
		}
		if payload.Sessions[i].AdapterKind == "" {
			payload.Sessions[i].AdapterKind = "pincher_observation"
		}
	}
	pincherObsCacheMu.Lock()
	if len(pincherObsCache) >= maxPincherObsCacheEntries {
		pincherObsCache = map[string]cachedPincherObs{}
	}
	pincherObsCache[path] = cachedPincherObs{
		mtimeNano: mtimeNano,
		size:      size,
		sessions:  payload.Sessions,
	}
	pincherObsCacheMu.Unlock()
	return append([]CrossHarnessRawSession(nil), payload.Sessions...), nil
}

func buildDecapodLedgerSession(repoID string, snap snapshot.Snapshot) CrossHarnessRawSession {
	spans := make([]CrossHarnessRawSpan, 0, len(snap.Events))
	firstTS, lastTS := "", ""
	taskID := ""
	for i, ev := range snap.Events {
		if firstTS == "" && ev.TS != "" {
			firstTS = ev.TS
		}
		if ev.TS != "" {
			lastTS = ev.TS
		}
		if taskID == "" && ev.TaskID != "" {
			taskID = ev.TaskID
		}
		kind := "tool_call"
		low := strings.ToLower(ev.Kind)
		switch {
		case strings.Contains(low, "proof") || strings.Contains(low, "validate"):
			kind = "verified_outcome"
		case strings.Contains(low, "retry"):
			kind = "retry"
		case strings.Contains(low, "wait") || strings.Contains(low, "approval"):
			kind = "waiting"
		case strings.Contains(low, "handoff") || strings.Contains(low, "claim"):
			kind = "handoff"
		}
		spans = append(spans, CrossHarnessRawSpan{
			SpanID:     nonEmptyOr(ev.EventID, fmt.Sprintf("evt_%06d", i+1)),
			Kind:       kind,
			Title:      nonEmptyOr(ev.Summary, ev.Kind),
			StartedAt:  ev.TS,
			Seq:        ev.Seq,
			Status:     "ok",
			Harness:    "decapod",
			Provider:   "local",
			Model:      "unknown",
			AdapterID:  "decapod.ledger.v1",
			Provenance: "decapod.event:" + ev.EventID,
		})
	}
	return CrossHarnessRawSession{
		SessionID:        "decapod-ledger-" + sanitizeStableRefSegment(repoID, "repo"),
		Harness:          "decapod",
		AdapterID:        "decapod.ledger.v1",
		AdapterKind:      "decapod_ledger",
		Provider:         "local",
		Model:            "unknown",
		RepoID:           repoID,
		TaskID:           taskID,
		ObservedRevision: snap.Source.HeadSHA,
		Freshness:        nonEmptyOr(snap.Source.Freshness, "observed"),
		StartedAt:        firstTS,
		UpdatedAt:        lastTS,
		CostBasis:        "local_compute",
		Spans:            spans,
	}
}

func inferProviderFromHarness(harness string) string {
	switch strings.ToLower(strings.TrimSpace(harness)) {
	case "claude", "claude-code":
		return "anthropic"
	case "codex":
		return "openai"
	case "antigravity", "gemini":
		return "google"
	case "pincher":
		return "local_or_nim"
	default:
		return "unknown"
	}
}

func buildFixtureCrossHarnessObservation(repoID, selectedRev string, optInExternal bool) CrossHarnessRawObservation {
	int64Ptr := func(v int64) *int64 { return &v }
	float64Ptr := func(v float64) *float64 { return &v }

	rev := selectedRev
	if rev == "" {
		rev = "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"
	}

	sessions := []CrossHarnessRawSession{
		// Harness 1: Codex via Amnion read-only projection (metered API, exact candidate)
		{
			SessionID:        "sess_codex_fixture_01",
			Harness:          "codex",
			AdapterID:        "amnion.projection.v1",
			AdapterKind:      "amnion_projection",
			Provider:         "openai",
			Model:            "gpt-5.4",
			RepoID:           repoID,
			TaskID:           "T-101",
			ObservedRevision: rev,
			Freshness:        "observed",
			StartedAt:        "2026-12-23T10:00:00Z",
			UpdatedAt:        "2026-12-23T10:04:12Z",
			CostBasis:        "metered_api",
			Spans: []CrossHarnessRawSpan{
				{
					SpanID:          "sp_cx_root",
					Kind:            "model_call",
					Title:           "Plan verification boundary diff",
					StartedAt:       "2026-12-23T10:00:00Z",
					EndedAt:         "2026-12-23T10:00:04Z",
					Seq:             1,
					Status:          "ok",
					DurationMs:      int64Ptr(4000),
					DurationQuality: "observed",
					InputTokens:     int64Ptr(6200),
					OutputTokens:    int64Ptr(840),
					CacheReadTokens: int64Ptr(4100),
					TokenQuality:    "observed",
					CostUSD:         float64Ptr(0.0312),
					CostQuality:     "observed",
					CostBasis:       "metered_api",
					ToolName:        "plan",
					Provenance:      "amnion.projection.v1",
				},
				{
					SpanID:          "sp_cx_tool",
					ParentSpanID:    "sp_cx_root",
					Kind:            "tool_call",
					Title:           "Run targeted go test suite",
					StartedAt:       "2026-12-23T10:00:05Z",
					EndedAt:         "2026-12-23T10:01:20Z",
					Seq:             2,
					Status:          "ok",
					DurationMs:      int64Ptr(75000),
					DurationQuality: "observed",
					ToolName:        "go test",
					Provenance:      "amnion.projection.v1",
				},
				{
					SpanID:          "sp_cx_wait",
					ParentSpanID:    "sp_cx_root",
					Kind:            "waiting",
					Title:           "Waiting for canonical Decapod check",
					StartedAt:       "2026-12-23T10:01:21Z",
					EndedAt:         "2026-12-23T10:02:00Z",
					Seq:             3,
					Status:          "waiting",
					DurationMs:      int64Ptr(39000),
					DurationQuality: "observed",
					Provenance:      "amnion.projection.v1",
				},
			},
		},
	}

	if optInExternal {
		// Harness 2: Claude Code via opt-in Pincher observation adapter (included subscription + list-equivalent estimate)
		sessions = append(sessions, CrossHarnessRawSession{
			SessionID:        "sess_claude_fixture_02",
			Harness:          "claude-code",
			AdapterID:        "pincher.observation.v1",
			AdapterKind:      "pincher_observation",
			Provider:         "anthropic",
			Model:            "claude-sonnet-4-6",
			RepoID:           repoID,
			TaskID:           "T-102",
			ObservedRevision: rev,
			Freshness:        "observed",
			StartedAt:        "2026-12-23T10:05:00Z",
			UpdatedAt:        "2026-12-23T10:12:30Z",
			CostBasis:        "included_subscription",
			CostDisclosure:   "Included subscription session; list-equivalent cost estimate shown separately and never billed as metered spend.",
			ExternalOnly:     true,
			Spans: []CrossHarnessRawSpan{
				{
					SpanID:           "sp_cc_root",
					Kind:             "model_call",
					Title:            "Inspect cross-harness causal graph",
					StartedAt:        "2026-12-23T10:05:00Z",
					EndedAt:          "2026-12-23T10:05:03Z",
					Seq:              1,
					Status:           "ok",
					DurationMs:       int64Ptr(3100),
					DurationQuality:  "observed",
					InputTokens:      int64Ptr(11800),
					OutputTokens:     int64Ptr(1250),
					CacheReadTokens:  int64Ptr(8400),
					CacheWriteTokens: int64Ptr(1200),
					TokenQuality:     "observed",
					CostUSD:          float64Ptr(0.0485),
					CostQuality:      "estimated",
					CostBasis:        "list_equivalent_estimate",
					Provenance:       "pincher.observation.v1",
				},
				{
					SpanID:          "sp_cc_child",
					ParentSpanID:    "sp_cc_root",
					Kind:            "child_run",
					Title:           "Subagent negative-control fixture check",
					StartedAt:       "2026-12-23T10:05:05Z",
					EndedAt:         "2026-12-23T10:06:15Z",
					Seq:             2,
					Status:          "ok",
					DurationMs:      int64Ptr(70000),
					DurationQuality: "observed",
					Provenance:      "pincher.observation.v1",
				},
				{
					SpanID:          "sp_cc_retry",
					ParentSpanID:    "sp_cc_child",
					Kind:            "retry",
					Title:           "Retry flaky network read (attempt 2)",
					StartedAt:       "2026-12-23T10:06:16Z",
					EndedAt:         "2026-12-23T10:06:24Z",
					Seq:             3,
					Status:          "retry",
					Attempt:         2,
					DurationMs:      int64Ptr(8000),
					DurationQuality: "estimated",
					Provenance:      "pincher.observation.v1",
				},
				{
					SpanID:          "sp_cc_compact",
					ParentSpanID:    "sp_cc_root",
					Kind:            "context_compaction",
					Title:           "Context window compaction checkpoint",
					StartedAt:       "2026-12-23T10:08:00Z",
					EndedAt:         "2026-12-23T10:08:02Z",
					Seq:             4,
					Status:          "ok",
					DurationMs:      int64Ptr(2000),
					DurationQuality: "observed",
					Provenance:      "pincher.observation.v1",
				},
				{
					SpanID:       "sp_cc_handoff",
					ParentSpanID: "sp_cc_root",
					Kind:         "handoff",
					Title:        "Handoff candidate to Decapod validate",
					StartedAt:    "2026-12-23T10:12:00Z",
					EndedAt:      "2026-12-23T10:12:30Z",
					Seq:          5,
					Status:       "ok",
					Provenance:   "pincher.observation.v1",
				},
			},
		})
	}

	return CrossHarnessRawObservation{
		Adapters: defaultCrossHarnessAdapters(optInExternal),
		Sessions: sessions,
		Notice:   "Fixture cross-harness execution preview (read-only; activity never proves Decapod verification).",
	}
}
