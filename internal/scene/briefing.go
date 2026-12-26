package scene

import (
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/DecapodLabs/darkmatter/internal/snapshot"
)

const ReturnToWorkBriefingSchemaVersion = "darkmatter.return_to_work_briefing.v1"

const (
	BriefingExecRunning = "running"
	BriefingExecIdle    = "idle"
	BriefingExecUnknown = "unknown"

	BriefingStateTypedExternalPrerequisite = "typed_external_prerequisite"
	BriefingStateWaitingForAuthority       = "waiting_for_authority"
	BriefingStateAgentReportedDone         = "agent_reported_done"
	BriefingStateIndependentlyQualified    = "independently_qualified"
	BriefingStatePublished                 = "published"
	BriefingStateAttemptedFailedChecks     = "attempted_failed_checks"
	BriefingStateStaleProof                = "stale_proof"
	BriefingStateChangedMaterialScope      = "changed_material_scope"
	BriefingStateUnresolvedObligations     = "unresolved_obligations"
	BriefingStateMissingCoverage           = "missing_coverage"
	BriefingStateGoverningSurfaceProposal  = "governing_surface_proposal"

	KnowledgeTierAcceptedPromoted    = "accepted_promoted"
	KnowledgeTierProvisionalAdvisory = "provisional_advisory"
	KnowledgeTierSuperseded          = "superseded"
)

// BriefingKnowledgeItem separates durable experiential knowledge tiers without
// conflating advisory or self-approved records with independently verified authority.
type BriefingKnowledgeItem struct {
	ID                  string `json:"id"`
	Title               string `json:"title"`
	Summary             string `json:"summary,omitempty"`
	EpistemicTier       string `json:"epistemic_tier"` // accepted_promoted | provisional_advisory | superseded
	Status              string `json:"status,omitempty"`
	RepoID              string `json:"repo_id,omitempty"`
	RevisionSHA         string `json:"revision_sha,omitempty"`
	Provenance          string `json:"provenance"`
	SourceRef           string `json:"source_ref,omitempty"`
	SupersedesID        string `json:"supersedes_id,omitempty"`
	ApprovedBy          string `json:"approved_by,omitempty"`
	Actor               string `json:"actor,omitempty"`
	GrantsAuthority     bool   `json:"grants_authority"`
	SelfApprovalDemoted bool   `json:"self_approval_demoted,omitempty"`
	DrilldownTarget     string `json:"drilldown_target,omitempty"`
}

type BriefingCursor struct {
	SinceSeq                *uint64 `json:"since_seq,omitempty"`
	SinceRevision           string  `json:"since_revision,omitempty"`
	BaselineRef             string  `json:"baseline_ref,omitempty"`
	WindowID                string  `json:"window_id,omitempty"`
	PinnedAt                string  `json:"pinned_at,omitempty"`
	IsObservationCursorOnly bool    `json:"is_observation_cursor_only"`
	GrantsAuthority         bool    `json:"grants_authority"`
}

type BriefingActorScope struct {
	Principal    string   `json:"principal,omitempty"`
	OrgID        string   `json:"org_id,omitempty"`
	AllowedRepos []string `json:"allowed_repos,omitempty"`
	Revoked      bool     `json:"revoked,omitempty"`
	EnforceScope bool     `json:"enforce_scope,omitempty"`
}

func (a BriefingActorScope) Allows(repoID, orgID, targetActor string) bool {
	if a.Revoked {
		return false
	}
	if !a.EnforceScope {
		return true
	}
	if strings.TrimSpace(orgID) != "" && strings.TrimSpace(a.OrgID) != "" &&
		!strings.EqualFold(strings.TrimSpace(orgID), strings.TrimSpace(a.OrgID)) {
		return false
	}
	if strings.TrimSpace(targetActor) != "" && strings.TrimSpace(a.Principal) != "" &&
		!strings.EqualFold(strings.TrimSpace(targetActor), strings.TrimSpace(a.Principal)) {
		return false
	}
	r := strings.TrimSpace(repoID)
	if r == "" {
		return false
	}
	for _, allowed := range a.AllowedRepos {
		if strings.EqualFold(strings.TrimSpace(allowed), r) {
			return true
		}
	}
	return false
}

// AmnionNotificationRecord represents an optional Amnion (#49) notification readback.
// Conversation summaries are explicitly rejected and never admitted into the briefing.
type AmnionNotificationRecord struct {
	NotificationID        string `json:"notification_id"`
	CanonicalKey          string `json:"canonical_key,omitempty"`
	RepoID                string `json:"repo_id"`
	OrgID                 string `json:"org_id,omitempty"`
	TargetActor           string `json:"target_actor,omitempty"`
	TaskID                string `json:"task_id,omitempty"`
	RevisionSHA           string `json:"revision_sha,omitempty"`
	Kind                  string `json:"kind"` // waiting_for_authority | typed_external_prerequisite | agent_reported_done | published | failed_check | stale_proof | conversation_summary
	PrerequisiteKind      string `json:"prerequisite_kind,omitempty"`
	ScopedTarget          string `json:"scoped_target,omitempty"`
	Title                 string `json:"title"`
	Summary               string `json:"summary"`
	SourceRef             string `json:"source_ref,omitempty"`
	RecordedAt            string `json:"recorded_at,omitempty"`
	IsConversationSummary bool   `json:"is_conversation_summary,omitempty"`
	IndependentlyVerified bool   `json:"independently_verified,omitempty"`
	ReceiptID             string `json:"receipt_id,omitempty"`
	PublishedRef          string `json:"published_ref,omitempty"`
}

// ClackWindowState represents optional Clack (#149) unattended window/stop semantics.
type ClackWindowState struct {
	WindowID        string `json:"window_id"`
	RepoID          string `json:"repo_id,omitempty"`
	OrgID           string `json:"org_id,omitempty"`
	Status          string `json:"status"` // running | idle | stopped | unknown
	StopReason      string `json:"stop_reason,omitempty"`
	StartedAt       string `json:"started_at,omitempty"`
	StoppedAt       string `json:"stopped_at,omitempty"`
	HostRestarted   bool   `json:"host_restarted,omitempty"`
	BudgetExhausted bool   `json:"budget_exhausted,omitempty"`
	CoverageNote    string `json:"coverage_note,omitempty"`
}

type BriefingResourceObservation struct {
	RepoID       string   `json:"repo_id"`
	OrgID        string   `json:"org_id,omitempty"`
	TaskID       string   `json:"task_id,omitempty"`
	RevisionSHA  string   `json:"revision_sha,omitempty"`
	Harness      string   `json:"harness,omitempty"`
	ElapsedMs    *int64   `json:"elapsed_ms,omitempty"`
	InputTokens  *int64   `json:"input_tokens,omitempty"`
	OutputTokens *int64   `json:"output_tokens,omitempty"`
	CostUSD      *float64 `json:"cost_usd,omitempty"`
	CostClass    string   `json:"cost_class,omitempty"` // included_subscription | local | metered_api | list_equivalent_estimate | unknown
	CostStatus   string   `json:"cost_status"`          // observed | estimated | unknown
	PeakRSSKB    *int64   `json:"peak_rss_kb,omitempty"`
	Provenance   string   `json:"provenance,omitempty"`
}

type BriefingInput struct {
	RepoID        string
	OrgID         string
	Cursor        BriefingCursor
	Actor         BriefingActorScope
	Scene         *Scene
	Snapshot      *snapshot.Snapshot
	Supervisory   *SupervisoryEnvelope
	Notifications []AmnionNotificationRecord
	WindowState   *ClackWindowState
	Resources     []BriefingResourceObservation
	Now           time.Time
}

type BriefingItem struct {
	ID                    string `json:"id"`
	State                 string `json:"state"`
	Title                 string `json:"title"`
	Summary               string `json:"summary"`
	RepoID                string `json:"repo_id,omitempty"`
	TaskID                string `json:"task_id,omitempty"`
	RevisionSHA           string `json:"revision_sha,omitempty"`
	BaselineRevision      string `json:"baseline_revision,omitempty"`
	CanonicalID           string `json:"canonical_id,omitempty"`
	SourceRef             string `json:"source_ref,omitempty"`
	PrerequisiteKind      string `json:"prerequisite_kind,omitempty"`
	ScopedTarget          string `json:"scoped_target,omitempty"`
	ReceiptID             string `json:"receipt_id,omitempty"`
	PublishedRef          string `json:"published_ref,omitempty"`
	RequiresActorDecision bool   `json:"requires_actor_decision"`
	NotificationKey       string `json:"notification_key,omitempty"`
	DuplicateCount        int    `json:"duplicate_count,omitempty"`
	Provenance            string `json:"provenance"`
	Freshness             string `json:"freshness,omitempty"`
	DrilldownTarget       string `json:"drilldown_target,omitempty"`
}

type BriefingCoverageGap struct {
	Code      string `json:"code"`
	Scope     string `json:"scope"`
	Severity  string `json:"severity"` // info | warning | error
	Summary   string `json:"summary"`
	SourceRef string `json:"source_ref,omitempty"`
}

type BriefingWindowSummary struct {
	WindowID        string `json:"window_id,omitempty"`
	ExecutionState  string `json:"execution_state"` // running | idle | unknown
	StopReason      string `json:"stop_reason,omitempty"`
	StartedAt       string `json:"started_at,omitempty"`
	StoppedAt       string `json:"stopped_at,omitempty"`
	HostRestarted   bool   `json:"host_restarted"`
	BudgetExhausted bool   `json:"budget_exhausted"`
	Source          string `json:"source"` // clack_149 | inferred_from_canonical_evidence | unavailable
}

type BriefingDedupSummary struct {
	RawNotifications              int `json:"raw_notifications"`
	DeduplicatedNotifications     int `json:"deduplicated_notifications"`
	DuplicatesSuppressed          int `json:"duplicates_suppressed"`
	ConversationSummariesRejected int `json:"conversation_summaries_rejected"`
}

type BriefingCounts struct {
	WaitingForAuthorityCount              int    `json:"waiting_for_authority_count"`
	TypedExternalPrerequisiteCount        int    `json:"typed_external_prerequisite_count"`
	ChangedMaterialScopeCount             int    `json:"changed_material_scope_count"`
	UnresolvedObligationsCount            int    `json:"unresolved_obligations_count"`
	AttemptedFailedChecksCount            int    `json:"attempted_failed_checks_count"`
	StaleProofCount                       int    `json:"stale_proof_count"`
	AgentReportedDoneCount                int    `json:"agent_reported_done_count"`
	IndependentlyQualifiedCount           int    `json:"independently_qualified_count"`
	PublishedCount                        int    `json:"published_count"`
	ActiveWorkCount                       int    `json:"active_work_count"`
	MissingCoverageCount                  int    `json:"missing_coverage_count"`
	ExperientialKnowledgeAcceptedCount    int    `json:"experiential_knowledge_accepted_count"`
	ExperientialKnowledgeProvisionalCount int    `json:"experiential_knowledge_provisional_count"`
	GoverningSurfaceProposalsCount        int    `json:"governing_surface_proposals_count"`
	RequiresActorAttentionCount           int    `json:"requires_actor_attention_count"`
	HasFalseCompletionSignals             bool   `json:"has_false_completion_signals"`
	Posture                               string `json:"posture"` // action_required | attention_exceptions | active_unattended | quiet_qualified | incomplete_coverage | revoked
}

type ReturnToWorkBriefing struct {
	SchemaVersion                  string                        `json:"schema_version"`
	GeneratedAt                    string                        `json:"generated_at"`
	ReadOnly                       bool                          `json:"read_only"`
	GrantsAuthority                bool                          `json:"grants_authority"`
	DerivedFromConversationSummary bool                          `json:"derived_from_conversation_summary"`
	MandatoryMorningRitual         bool                          `json:"mandatory_morning_ritual"`
	SmallChangesClaimedSafe        bool                          `json:"small_changes_claimed_safe"`
	GreenChecksProveCompletion     bool                          `json:"green_checks_prove_completion"`
	AccessState                    string                        `json:"access_state"` // authorized | revoked | unscoped_local
	Repository                     string                        `json:"repository,omitempty"`
	ObservedHeadSHA                string                        `json:"observed_head_sha,omitempty"`
	ExecutionState                 string                        `json:"execution_state"` // running | idle | unknown
	Cursor                         BriefingCursor                `json:"cursor"`
	WindowState                    BriefingWindowSummary         `json:"window_state"`
	Deduplication                  BriefingDedupSummary          `json:"deduplication"`
	Summary                        BriefingCounts                `json:"summary"`
	WaitingForAuthority            []BriefingItem                `json:"waiting_for_authority"`
	TypedExternalPrerequisites     []BriefingItem                `json:"typed_external_prerequisites"`
	ChangedMaterialScope           []BriefingItem                `json:"changed_material_scope"`
	UnresolvedObligations          []BriefingItem                `json:"unresolved_obligations"`
	AttemptedFailedChecks          []BriefingItem                `json:"attempted_failed_checks"`
	StaleProof                     []BriefingItem                `json:"stale_proof"`
	AgentReportedDone              []BriefingItem                `json:"agent_reported_done"`
	IndependentlyQualified         []BriefingItem                `json:"independently_qualified"`
	Published                      []BriefingItem                `json:"published"`
	ActiveWork                     []BriefingItem                `json:"active_work"`
	ExperientialKnowledge          []BriefingKnowledgeItem       `json:"experiential_knowledge"`
	GoverningSurfaceProposals      []BriefingItem                `json:"governing_surface_proposals"`
	MissingCoverage                []BriefingCoverageGap         `json:"missing_coverage"`
	Resources                      []BriefingResourceObservation `json:"resources"`
}

// BuildReturnToWorkBriefing composes a compact, inspectable return-to-work briefing
// anchored to a pinned prior cursor from canonical Decapod/Darkmatter evidence, optional
// Amnion (#49) notifications, and optional Clack (#149) window/stop state (#139).
// It filters by user/principal scope BEFORE aggregating and never trusts conversation
// summaries or unverified agent completion reports as qualified completion.
func BuildReturnToWorkBriefing(in BriefingInput) ReturnToWorkBriefing {
	now := in.Now
	if now.IsZero() {
		now = time.Now().UTC()
	}

	cursor := in.Cursor
	cursor.IsObservationCursorOnly = true
	cursor.GrantsAuthority = false
	cursor.SinceRevision = strings.TrimSpace(cursor.SinceRevision)
	cursor.BaselineRef = strings.TrimSpace(cursor.BaselineRef)
	cursor.WindowID = strings.TrimSpace(cursor.WindowID)

	out := ReturnToWorkBriefing{
		SchemaVersion:                  ReturnToWorkBriefingSchemaVersion,
		GeneratedAt:                    now.UTC().Format(time.RFC3339),
		ReadOnly:                       true,
		GrantsAuthority:                false,
		DerivedFromConversationSummary: false,
		MandatoryMorningRitual:         false,
		SmallChangesClaimedSafe:        false,
		GreenChecksProveCompletion:     false,
		ExecutionState:                 BriefingExecUnknown,
		Cursor:                         cursor,
		WindowState: BriefingWindowSummary{
			WindowID:       cursor.WindowID,
			ExecutionState: BriefingExecUnknown,
			Source:         "unavailable",
		},
		WaitingForAuthority:        []BriefingItem{},
		TypedExternalPrerequisites: []BriefingItem{},
		ChangedMaterialScope:       []BriefingItem{},
		UnresolvedObligations:      []BriefingItem{},
		AttemptedFailedChecks:      []BriefingItem{},
		StaleProof:                 []BriefingItem{},
		AgentReportedDone:          []BriefingItem{},
		IndependentlyQualified:     []BriefingItem{},
		Published:                  []BriefingItem{},
		ActiveWork:                 []BriefingItem{},
		ExperientialKnowledge:      []BriefingKnowledgeItem{},
		GoverningSurfaceProposals:  []BriefingItem{},
		MissingCoverage:            []BriefingCoverageGap{},
		Resources:                  []BriefingResourceObservation{},
	}

	// 1. Fail-closed immediately for revoked principal: zero leakage of IDs, counts, or resources.
	if in.Actor.Revoked {
		out.AccessState = "revoked"
		out.ExecutionState = BriefingExecUnknown
		out.MissingCoverage = append(out.MissingCoverage, BriefingCoverageGap{
			Code:     "principal_revoked_access_denied",
			Scope:    "principal",
			Severity: "error",
			Summary:  "Principal authorization is revoked; all repository and notification evidence withheld fail-closed.",
		})
		finalizeBriefingCounts(&out)
		return out
	}
	if in.Actor.EnforceScope {
		out.AccessState = "authorized"
	} else {
		out.AccessState = "unscoped_local"
	}

	repoID := strings.TrimSpace(in.RepoID)
	orgID := strings.TrimSpace(in.OrgID)
	if repoID == "" && in.Snapshot != nil {
		repoID = strings.TrimSpace(in.Snapshot.Source.Repository)
	}
	if repoID == "" && in.Scene != nil {
		repoID = strings.TrimSpace(in.Scene.Source.RepositoryName)
		if repoID == "" {
			repoID = strings.TrimSpace(in.Scene.Source.RepoScope)
		}
	}
	if orgID == "" && in.Scene != nil {
		orgID = strings.TrimSpace(in.Scene.Source.TenantScope)
	}

	primaryAllowed := in.Actor.Allows(repoID, orgID, "")
	if primaryAllowed {
		out.Repository = repoID
	}

	observedHead := ""
	if primaryAllowed {
		if in.Snapshot != nil {
			observedHead = strings.TrimSpace(in.Snapshot.Source.HeadCommit)
			if observedHead == "" {
				observedHead = strings.TrimSpace(in.Snapshot.Source.HeadSHA)
			}
		}
		if observedHead == "" && in.Scene != nil {
			observedHead = strings.TrimSpace(in.Scene.Source.ObservedHeadSHA)
		}
		out.ObservedHeadSHA = observedHead
	}

	// Track deduplication of items across sources by canonical key.
	bucketIdx := map[string]int{}
	addUnique := func(bucket *[]BriefingItem, key string, item BriefingItem) {
		normKey := strings.ToLower(strings.TrimSpace(key))
		if normKey == "" {
			normKey = strings.ToLower(item.State + "|" + item.RepoID + "|" + item.TaskID + "|" + item.ID)
		}
		if idx, exists := bucketIdx[item.State+"::"+normKey]; exists {
			(*bucket)[idx].DuplicateCount++
			return
		}
		bucketIdx[item.State+"::"+normKey] = len(*bucket)
		*bucket = append(*bucket, item)
	}

	// 2. Principal-filtered Clack (#149) window/stop state.
	if in.WindowState != nil {
		winRepo := strings.TrimSpace(in.WindowState.RepoID)
		if winRepo == "" {
			winRepo = repoID
		}
		winOrg := strings.TrimSpace(in.WindowState.OrgID)
		if winOrg == "" {
			winOrg = orgID
		}
		if in.Actor.Allows(winRepo, winOrg, "") {
			execState := normalizeBriefingExecState(in.WindowState.Status)
			out.WindowState = BriefingWindowSummary{
				WindowID:        nonEmptyBriefing(in.WindowState.WindowID, cursor.WindowID),
				ExecutionState:  execState,
				StopReason:      strings.TrimSpace(in.WindowState.StopReason),
				StartedAt:       strings.TrimSpace(in.WindowState.StartedAt),
				StoppedAt:       strings.TrimSpace(in.WindowState.StoppedAt),
				HostRestarted:   in.WindowState.HostRestarted,
				BudgetExhausted: in.WindowState.BudgetExhausted,
				Source:          "clack_149",
			}
			if in.WindowState.BudgetExhausted {
				out.MissingCoverage = append(out.MissingCoverage, BriefingCoverageGap{
					Code:      "unattended_window_budget_exhausted",
					Scope:     "window",
					Severity:  "warning",
					Summary:   "Authorized unattended execution window stopped due to configured resource or time budget.",
					SourceRef: "clack:window/" + out.WindowState.WindowID,
				})
			}
			if strings.TrimSpace(in.WindowState.CoverageNote) != "" {
				out.MissingCoverage = append(out.MissingCoverage, BriefingCoverageGap{
					Code:      "clack_window_coverage_note",
					Scope:     "window",
					Severity:  "info",
					Summary:   strings.TrimSpace(in.WindowState.CoverageNote),
					SourceRef: "clack:window/" + out.WindowState.WindowID,
				})
			}
		}
	}

	// 3. Principal-filtered canonical Snapshot evidence (tasks, proofs, obligations, delivery, coverage).
	hasLiveEvidence := false
	hasActiveRunningWork := false
	if primaryAllowed && in.Snapshot != nil {
		snap := in.Snapshot
		freshness := strings.ToLower(strings.TrimSpace(snap.Source.Freshness))
		if freshness == "live" || freshness == "fixture" {
			hasLiveEvidence = true
		} else {
			out.MissingCoverage = append(out.MissingCoverage, BriefingCoverageGap{
				Code:      "snapshot_not_live",
				Scope:     "snapshot",
				Severity:  "warning",
				Summary:   fmt.Sprintf("Canonical snapshot freshness is %q; missing or stale observations cannot certify completion.", nonEmptyBriefing(freshness, "unknown")),
				SourceRef: "sqlite:snapshot",
			})
		}

		if cursor.SinceRevision != "" && observedHead != "" && !shasMatchPrefix(cursor.SinceRevision, observedHead) {
			addUnique(&out.ChangedMaterialScope, "head-drift::"+repoID+"::"+cursor.SinceRevision+"::"+observedHead, BriefingItem{
				ID:               "scope:head-revision-changed",
				State:            BriefingStateChangedMaterialScope,
				Title:            "Repository HEAD advanced since pinned cursor revision",
				Summary:          fmt.Sprintf("Observed HEAD %s differs from pinned cursor revision %s.", shortBriefingSHA(observedHead), shortBriefingSHA(cursor.SinceRevision)),
				RepoID:           repoID,
				RevisionSHA:      observedHead,
				BaselineRevision: cursor.SinceRevision,
				SourceRef:        "git:HEAD",
				Provenance:       "canonical_snapshot",
				Freshness:        freshness,
				DrilldownTarget:  "source:" + observedHead,
			})
		}

		// Index proofs by target_ref so we NEVER promote claimed-only done tasks to independently_qualified!
		verifiedProofByTarget := map[string]snapshot.Proof{}
		for _, p := range snap.Proofs {
			statusLow := strings.ToLower(strings.TrimSpace(p.Status))
			recLow := strings.ToLower(strings.TrimSpace(p.RecordedStatus))
			appLow := strings.ToLower(strings.TrimSpace(p.Applicability))
			kindLow := strings.ToLower(strings.TrimSpace(p.Kind))

			isNonProof := kindLow == "approval" || kindLow == "claim" || kindLow == "health_cache" ||
				appLow == "approval_only" || appLow == "claim_only" || appLow == "health_cache_only"
			isCandidateMismatch := p.CandidateSHA != "" && observedHead != "" && !shasMatchPrefix(p.CandidateSHA, observedHead)
			isStale := statusLow == "stale" || appLow == "stale" || appLow == "historical_stale_head" ||
				appLow == "wrong_candidate" || isCandidateMismatch
			isFailed := statusLow == "failed" || statusLow == "denied" || statusLow == "rejected" ||
				statusLow == "contradictory" || p.Revoked || appLow == "contradicted"

			switch {
			case isFailed:
				addUnique(&out.AttemptedFailedChecks, "proof-fail::"+p.ID, BriefingItem{
					ID:              p.ID,
					State:           BriefingStateAttemptedFailedChecks,
					Title:           nonEmptyBriefing(p.Summary, "Failed check: "+p.ID),
					Summary:         fmt.Sprintf("Proof %s (%s) recorded status %q for target %s.", p.ID, p.Kind, nonEmptyBriefing(p.Status, p.RecordedStatus), nonEmptyBriefing(p.TargetRef, "unscoped")),
					RepoID:          repoID,
					TaskID:          p.TargetRef,
					RevisionSHA:     p.CandidateSHA,
					SourceRef:       "sqlite:proofs/" + p.ID,
					ReceiptID:       p.ReceiptID,
					Provenance:      "canonical_snapshot",
					Freshness:       freshness,
					DrilldownTarget: "proof:" + p.ID,
				})
			case isStale:
				addUnique(&out.StaleProof, "proof-stale::"+p.ID, BriefingItem{
					ID:               p.ID,
					State:            BriefingStateStaleProof,
					Title:            nonEmptyBriefing(p.Summary, "Stale proof: "+p.ID),
					Summary:          fmt.Sprintf("Proof %s targets candidate %s vs observed HEAD %s (never promoted to verified completion).", p.ID, shortBriefingSHA(p.CandidateSHA), shortBriefingSHA(observedHead)),
					RepoID:           repoID,
					TaskID:           p.TargetRef,
					RevisionSHA:      p.CandidateSHA,
					BaselineRevision: observedHead,
					SourceRef:        "sqlite:proofs/" + p.ID,
					ReceiptID:        p.ReceiptID,
					Provenance:       "canonical_snapshot",
					Freshness:        "stale",
					DrilldownTarget:  "proof:" + p.ID,
				})
			case !isNonProof && p.IsCurrentVerified() && !isCandidateMismatch:
				if p.TargetRef != "" {
					verifiedProofByTarget[p.TargetRef] = p
				}
				addUnique(&out.IndependentlyQualified, "proof-verified::"+p.ID, BriefingItem{
					ID:              p.ID,
					State:           BriefingStateIndependentlyQualified,
					Title:           nonEmptyBriefing(p.Summary, "Verified proof: "+p.ID),
					Summary:         fmt.Sprintf("Independently qualified canonical proof bound to exact candidate %s.", shortBriefingSHA(nonEmptyBriefing(p.CandidateSHA, observedHead))),
					RepoID:          repoID,
					TaskID:          p.TargetRef,
					RevisionSHA:     nonEmptyBriefing(p.CandidateSHA, observedHead),
					SourceRef:       "sqlite:proofs/" + p.ID,
					ReceiptID:       p.ReceiptID,
					Provenance:      "canonical_snapshot",
					Freshness:       freshness,
					DrilldownTarget: "proof:" + p.ID,
				})
			case recLow == "passed" || statusLow == "passed":
				// Green check WITHOUT independent exact-candidate verification MUST NOT become independently_qualified!
				addUnique(&out.AgentReportedDone, "green-unqualified::"+p.ID, BriefingItem{
					ID:              p.ID,
					State:           BriefingStateAgentReportedDone,
					Title:           nonEmptyBriefing(p.Summary, "Green check without independent qualification: "+p.ID),
					Summary:         fmt.Sprintf("Check %s reported %q without exact-candidate canonical qualification; kept separate from verified completion.", p.ID, nonEmptyBriefing(p.RecordedStatus, p.Status)),
					RepoID:          repoID,
					TaskID:          p.TargetRef,
					RevisionSHA:     p.CandidateSHA,
					SourceRef:       "sqlite:proofs/" + p.ID,
					Provenance:      "canonical_snapshot",
					Freshness:       freshness,
					DrilldownTarget: "proof:" + p.ID,
				})
			}
		}

		// Classify tasks truthfully
		for _, t := range snap.Tasks {
			normSt := snapshot.NormalizeTaskStatus(t.Status)
			verLow := strings.ToLower(strings.TrimSpace(t.VerificationState))
			switch normSt {
			case "in_progress":
				hasActiveRunningWork = true
				addUnique(&out.ActiveWork, "task-run::"+t.ID, BriefingItem{
					ID:              t.ID,
					State:           BriefingExecRunning,
					Title:           t.Title,
					Summary:         fmt.Sprintf("Task %s is in_progress (lease=%s, assigned=%s).", t.ID, nonEmptyBriefing(t.LeaseState, "none"), nonEmptyBriefing(t.AssignedTo, "unassigned")),
					RepoID:          repoID,
					TaskID:          t.ID,
					RevisionSHA:     observedHead,
					SourceRef:       "sqlite:tasks/" + t.ID,
					Provenance:      "canonical_snapshot",
					Freshness:       freshness,
					DrilldownTarget: "task:" + t.ID,
				})
			case "blocked":
				addUnique(&out.AttemptedFailedChecks, "task-blocked::"+t.ID, BriefingItem{
					ID:                    t.ID,
					State:                 BriefingStateAttemptedFailedChecks,
					Title:                 t.Title,
					Summary:               fmt.Sprintf("Task %s is blocked (depends_on=%s).", t.ID, strings.Join(t.DependsOn, ",")),
					RepoID:                repoID,
					TaskID:                t.ID,
					RevisionSHA:           observedHead,
					SourceRef:             "sqlite:tasks/" + t.ID,
					RequiresActorDecision: false,
					Provenance:            "canonical_snapshot",
					Freshness:             freshness,
					DrilldownTarget:       "task:" + t.ID,
				})
			case "done":
				if p, hasVerifiedProof := verifiedProofByTarget[t.ID]; hasVerifiedProof && verLow == "verified" {
					addUnique(&out.IndependentlyQualified, "task-verified::"+t.ID, BriefingItem{
						ID:              t.ID,
						State:           BriefingStateIndependentlyQualified,
						Title:           t.Title,
						Summary:         fmt.Sprintf("Task %s is independently qualified by canonical proof %s at %s.", t.ID, p.ID, shortBriefingSHA(nonEmptyBriefing(p.CandidateSHA, observedHead))),
						RepoID:          repoID,
						TaskID:          t.ID,
						RevisionSHA:     nonEmptyBriefing(p.CandidateSHA, observedHead),
						SourceRef:       "sqlite:tasks/" + t.ID,
						ReceiptID:       p.ReceiptID,
						Provenance:      "canonical_snapshot",
						Freshness:       freshness,
						DrilldownTarget: "task:" + t.ID,
					})
				} else {
					// False-completion control: agent-reported done WITHOUT current verified proof!
					addUnique(&out.AgentReportedDone, "task-claimed-done::"+t.ID, BriefingItem{
						ID:              t.ID,
						State:           BriefingStateAgentReportedDone,
						Title:           t.Title,
						Summary:         fmt.Sprintf("Task %s is marked done (%s) without independently qualified current proof; never treated as verified completion.", t.ID, nonEmptyBriefing(verLow, "unverified")),
						RepoID:          repoID,
						TaskID:          t.ID,
						RevisionSHA:     observedHead,
						SourceRef:       "sqlite:tasks/" + t.ID,
						Provenance:      "canonical_snapshot",
						Freshness:       freshness,
						DrilldownTarget: "task:" + t.ID,
					})
				}
			}
		}

		// Open / unresolved obligations and experiential knowledge tiers from snapshot knowledge
		seenKnowledgeIDs := map[string]bool{}
		for _, k := range snap.Knowledge {
			if strings.EqualFold(k.Kind, "obligation") {
				stLow := strings.ToLower(strings.TrimSpace(k.Status))
				if stLow == "" || stLow == "open" || stLow == "pending" || stLow == "unmet" || stLow == "stale" || stLow == "invalidated" || stLow == "blocked" {
					addUnique(&out.UnresolvedObligations, "obl::"+k.ID, BriefingItem{
						ID:                    k.ID,
						State:                 BriefingStateUnresolvedObligations,
						Title:                 k.Title,
						Summary:               fmt.Sprintf("Obligation %s remains %s (%s).", k.ID, nonEmptyBriefing(k.Status, "open"), k.Provenance),
						RepoID:                repoID,
						RevisionSHA:           observedHead,
						SourceRef:             "sqlite:obligations/" + k.ID,
						RequiresActorDecision: stLow == "blocked",
						Provenance:            "canonical_snapshot",
						Freshness:             freshness,
						DrilldownTarget:       "obligation:" + k.ID,
					})
				}
				continue
			}
			if strings.EqualFold(k.Kind, "knowledge") || strings.EqualFold(k.Kind, "decision") {
				kid := strings.TrimSpace(k.ID)
				if kid == "" || seenKnowledgeIDs[kid] {
					continue
				}
				seenKnowledgeIDs[kid] = true
				tier, selfDemoted := classifySnapshotKnowledgeTier(k.Kind, k.Status)
				out.ExperientialKnowledge = append(out.ExperientialKnowledge, BriefingKnowledgeItem{
					ID:                  kid,
					Title:               nonEmptyBriefing(k.Title, kid),
					Summary:             strings.TrimSpace(k.Content),
					EpistemicTier:       tier,
					Status:              nonEmptyBriefing(k.Status, "active"),
					RepoID:              repoID,
					RevisionSHA:         observedHead,
					Provenance:          nonEmptyBriefing(k.Provenance, "canonical_snapshot"),
					SourceRef:           fmt.Sprintf("sqlite:%s/%s", strings.ToLower(strings.TrimSpace(k.Kind)), kid),
					GrantsAuthority:     false,
					SelfApprovalDemoted: selfDemoted,
					DrilldownTarget:     strings.ToLower(strings.TrimSpace(k.Kind)) + ":" + kid,
				})
			}
		}

		// Published readback from ProspectiveDelivery (strictly separate from independently_qualified)
		if pd := snap.ProspectiveDelivery; pd != nil && pd.PublishedPR != nil && strings.TrimSpace(pd.PublishedPR.State) != "" {
			pub := pd.PublishedPR
			pubID := fmt.Sprintf("pr:%d", pub.Number)
			if pub.Number == 0 {
				pubID = "pr:" + nonEmptyBriefing(pub.HeadRef, "published")
			}
			addUnique(&out.Published, "pub::"+pubID, BriefingItem{
				ID:               pubID,
				State:            BriefingStatePublished,
				Title:            nonEmptyBriefing(pub.Title, fmt.Sprintf("Published PR %s (%s)", pubID, pub.State)),
				Summary:          fmt.Sprintf("Observed publication readback %s (%s -> %s) at %s.", pubID, pub.HeadRef, pub.BaseRef, shortBriefingSHA(pub.HeadSHA)),
				RepoID:           repoID,
				RevisionSHA:      pub.HeadSHA,
				BaselineRevision: pub.BaseSHA,
				SourceRef:        "delivery:published_pr/" + pubID,
				PublishedRef:     nonEmptyBriefing(pub.URL, pubID),
				Provenance:       "canonical_delivery_readback",
				Freshness:        pd.Observation.Freshness,
				DrilldownTarget:  "delivery:" + pubID,
			})
		}

		// Active agents signal
		for _, ag := range snap.Agents {
			if strings.EqualFold(ag.Status, "active") {
				hasActiveRunningWork = true
			}
		}

		// Event coverage gaps
		if snap.EventCoverage != nil && snap.EventCoverage.HasUnresolvedHistory() {
			out.MissingCoverage = append(out.MissingCoverage, BriefingCoverageGap{
				Code:      "event_history_gaps",
				Scope:     "events",
				Severity:  "warning",
				Summary:   fmt.Sprintf("Event log audit reported gaps=%d duplicate_ids=%d unusable=%d.", snap.EventCoverage.GapCount, snap.EventCoverage.DuplicateIDs, snap.EventCoverage.UnusableRows),
				SourceRef: "sqlite:events",
			})
		}
		if snap.Window != nil && snap.Window.Bounded {
			out.MissingCoverage = append(out.MissingCoverage, BriefingCoverageGap{
				Code:      "bounded_event_window",
				Scope:     "events",
				Severity:  "info",
				Summary:   fmt.Sprintf("Event window bounded to %d of %d observed events (seq %d..%d).", snap.Window.ObservedEvents, snap.Window.TotalEvents, snap.Window.MinSeq, snap.Window.MaxSeq),
				SourceRef: "sqlite:events",
			})
		}
	}

	// 4. Principal-filtered Decapod Supervisory Reentry Projection (#2589)
	if primaryAllowed && in.Supervisory != nil {
		sup := in.Supervisory
		if sup.Availability != "available" && sup.Availability != "fixture" {
			out.MissingCoverage = append(out.MissingCoverage, BriefingCoverageGap{
				Code:      "supervisory_projection_" + nonEmptyBriefing(sup.Availability, "unavailable"),
				Scope:     "supervisory",
				Severity:  "warning",
				Summary:   nonEmptyBriefing(sup.Notice, "Decapod supervisory reentry projection unavailable."),
				SourceRef: "decapod:observe.supervisory",
			})
		} else {
			proj := sup.Projection
			if proj.Baseline.Completeness == HistoryPartial || proj.Baseline.Completeness == HistoryUnavailable {
				out.MissingCoverage = append(out.MissingCoverage, BriefingCoverageGap{
					Code:      "supervisory_history_" + string(proj.Baseline.Completeness),
					Scope:     "supervisory",
					Severity:  "warning",
					Summary:   fmt.Sprintf("Supervisory baseline history is %s.", proj.Baseline.Completeness),
					SourceRef: "decapod:observe.supervisory",
				})
			}
			for _, dep := range proj.ActionableHumanDependencies {
				if !dep.AdmissibleDependency {
					continue
				}
				depItem := BriefingItem{
					ID:                    dep.DependencyID,
					State:                 BriefingStateWaitingForAuthority,
					Title:                 dep.DecisionQuestion,
					Summary:               dep.WhyAgentCannotSettle,
					RepoID:                repoID,
					TaskID:                dep.SubjectID,
					RevisionSHA:           nonEmptyBriefing(dep.SubjectRevision, observedHead),
					ScopedTarget:          dep.Scope,
					SourceRef:             "decapod:dependency/" + dep.DependencyID,
					RequiresActorDecision: true,
					Provenance:            "decapod_supervisory",
					Freshness:             dep.Freshness,
					DrilldownTarget:       dep.SubjectKind + ":" + dep.SubjectID,
				}
				addUnique(&out.WaitingForAuthority, "dep::"+dep.DependencyID, depItem)
				if isGoverningSurfaceReference(dep.Scope, dep.SubjectKind, dep.DecisionQuestion, dep.WhyAgentCannotSettle) {
					govItem := depItem
					govItem.State = BriefingStateGoverningSurfaceProposal
					addUnique(&out.GoverningSurfaceProposals, "gov-dep::"+dep.DependencyID, govItem)
				}
			}
			for _, dec := range proj.MaterialDecisions {
				if dec.Disposition == DispositionRequiresHuman {
					addUnique(&out.WaitingForAuthority, "dec-human::"+dec.DecisionID, BriefingItem{
						ID:                    dec.DecisionID,
						State:                 BriefingStateWaitingForAuthority,
						Title:                 dec.AcceptedDecision,
						Summary:               nonEmptyBriefing(dec.StatedRationale, "Material decision requires human authority."),
						RepoID:                repoID,
						RevisionSHA:           nonEmptyBriefing(dec.RevisionOrSeq, observedHead),
						SourceRef:             "decapod:decision/" + dec.DecisionID,
						RequiresActorDecision: true,
						Provenance:            "decapod_supervisory",
						DrilldownTarget:       "decision:" + dec.DecisionID,
					})
				} else {
					addUnique(&out.ChangedMaterialScope, "dec::"+dec.DecisionID, BriefingItem{
						ID:              dec.DecisionID,
						State:           BriefingStateChangedMaterialScope,
						Title:           dec.AcceptedDecision,
						Summary:         fmt.Sprintf("Material decision (%s, %s) by %s.", dec.DecisionClass, dec.Disposition, dec.Actor),
						RepoID:          repoID,
						RevisionSHA:     nonEmptyBriefing(dec.RevisionOrSeq, observedHead),
						SourceRef:       "decapod:decision/" + dec.DecisionID,
						Provenance:      "decapod_supervisory",
						DrilldownTarget: "decision:" + dec.DecisionID,
					})
				}
			}
			if proj.IntentConstraintDelta.IntentChanged != nil && *proj.IntentConstraintDelta.IntentChanged {
				addUnique(&out.ChangedMaterialScope, "intent-changed::"+proj.IntentConstraintDelta.IntentID, BriefingItem{
					ID:               nonEmptyBriefing(proj.IntentConstraintDelta.IntentID, "intent:changed"),
					State:            BriefingStateChangedMaterialScope,
					Title:            "Intent or accepted constraints changed since baseline",
					Summary:          proj.IntentConstraintDelta.CurrentRefinedIntent,
					RepoID:           repoID,
					RevisionSHA:      proj.IntentConstraintDelta.CurrentInstructionRevision,
					BaselineRevision: proj.IntentConstraintDelta.BaselineInstructionRevision,
					SourceRef:        "decapod:intent/" + proj.IntentConstraintDelta.IntentID,
					Provenance:       "decapod_supervisory",
				})
			}
			for _, ob := range proj.IntentConstraintDelta.ObligationsDelta {
				if ob.ChangeKind == ObligationUnchanged && strings.EqualFold(ob.Status, "met") && ob.EvidenceApplicability == ProofProven {
					continue
				}
				addUnique(&out.UnresolvedObligations, "obl::"+ob.ObligationID, BriefingItem{
					ID:              ob.ObligationID,
					State:           BriefingStateUnresolvedObligations,
					Title:           fmt.Sprintf("Obligation %s (%s)", ob.ObligationID, ob.ChangeKind),
					Summary:         fmt.Sprintf("Status=%s risk=%s evidence=%s.", ob.Status, ob.RiskTier, ob.EvidenceApplicability),
					RepoID:          repoID,
					RevisionSHA:     observedHead,
					SourceRef:       ob.SourceRef,
					Provenance:      "decapod_supervisory",
					DrilldownTarget: "obligation:" + ob.ObligationID,
				})
			}
			for _, pc := range proj.AssumptionProofDelta.ProofChanges {
				if pc.CurrentApplicability == ProofFailed {
					addUnique(&out.AttemptedFailedChecks, "sup-proof-fail::"+pc.SubjectID+"::"+pc.EvidenceRef, BriefingItem{
						ID:              nonEmptyBriefing(pc.ClaimID, pc.SubjectID),
						State:           BriefingStateAttemptedFailedChecks,
						Title:           "Proof failed: " + pc.SubjectID,
						Summary:         pc.Reason,
						RepoID:          repoID,
						TaskID:          pc.SubjectID,
						RevisionSHA:     pc.BoundCommit,
						SourceRef:       pc.EvidenceRef,
						Provenance:      "decapod_supervisory",
						DrilldownTarget: pc.SubjectKind + ":" + pc.SubjectID,
					})
				} else if pc.InvalidatedOrStale || pc.CurrentApplicability == ProofStale {
					addUnique(&out.StaleProof, "sup-proof-stale::"+pc.SubjectID+"::"+pc.EvidenceRef, BriefingItem{
						ID:               nonEmptyBriefing(pc.ClaimID, pc.SubjectID),
						State:            BriefingStateStaleProof,
						Title:            "Stale or invalidated proof: " + pc.SubjectID,
						Summary:          pc.Reason,
						RepoID:           repoID,
						TaskID:           pc.SubjectID,
						RevisionSHA:      pc.BoundCommit,
						BaselineRevision: pc.CurrentHead,
						SourceRef:        pc.EvidenceRef,
						Provenance:       "decapod_supervisory",
						Freshness:        "stale",
						DrilldownTarget:  pc.SubjectKind + ":" + pc.SubjectID,
					})
				}
			}
			for _, unk := range proj.EpistemicSummary.Unknowns {
				out.MissingCoverage = append(out.MissingCoverage, BriefingCoverageGap{
					Code:      nonEmptyBriefing(unk.Code, "supervisory_unknown"),
					Scope:     "supervisory",
					Severity:  "warning",
					Summary:   unk.Summary,
					SourceRef: unk.SourceRef,
				})
			}
		}
	}

	// 5. Principal-filtered Scene coverage / collection truncation disclosures & knowledge entities
	if primaryAllowed && in.Scene != nil {
		seenSceneKnowledge := map[string]int{}
		for i, existing := range out.ExperientialKnowledge {
			seenSceneKnowledge[existing.ID] = i
		}
		for _, ent := range in.Scene.Entities {
			if !strings.EqualFold(ent.Key.Kind, "knowledge") {
				continue
			}
			kid := strings.TrimSpace(ent.Key.ID)
			if kid == "" {
				continue
			}
			approvedBy := briefingFieldString(ent.Fields, "approved_by")
			actor := briefingFieldString(ent.Fields, "actor")
			supersedesID := briefingFieldString(ent.Fields, "supersedes_id")
			rawStatus := briefingFieldString(ent.Fields, "status")
			tier, selfDemoted := classifySceneKnowledgeTier(ent.EpistemicState, rawStatus, approvedBy, actor)
			item := BriefingKnowledgeItem{
				ID:                  kid,
				Title:               nonEmptyBriefing(ent.Label, kid),
				Summary:             briefingFieldString(ent.Fields, "content"),
				EpistemicTier:       tier,
				Status:              nonEmptyBriefing(rawStatus, ent.EpistemicState),
				RepoID:              repoID,
				RevisionSHA:         observedHead,
				Provenance:          nonEmptyBriefing(briefingFieldString(ent.Fields, "provenance"), ent.Provenance.SourceLocation),
				SourceRef:           "scene:knowledge/" + kid,
				SupersedesID:        supersedesID,
				ApprovedBy:          approvedBy,
				Actor:               actor,
				GrantsAuthority:     false,
				SelfApprovalDemoted: selfDemoted,
				DrilldownTarget:     "knowledge:" + kid,
			}
			if idx, ok := seenSceneKnowledge[kid]; ok {
				out.ExperientialKnowledge[idx] = item
			} else {
				seenSceneKnowledge[kid] = len(out.ExperientialKnowledge)
				out.ExperientialKnowledge = append(out.ExperientialKnowledge, item)
			}
		}
		if in.Scene.Source.Coverage != CoverageObserved && in.Scene.Source.Coverage != "" {
			out.MissingCoverage = append(out.MissingCoverage, BriefingCoverageGap{
				Code:      "scene_coverage_" + string(in.Scene.Source.Coverage),
				Scope:     "scene",
				Severity:  "warning",
				Summary:   nonEmptyBriefing(in.Scene.Source.Notice, fmt.Sprintf("Scene observation coverage is %s.", in.Scene.Source.Coverage)),
				SourceRef: "scene:source",
			})
		}
		for _, col := range in.Scene.Collections {
			if col.Truncated || col.Coverage == CoveragePartial || col.Coverage == CoverageMissing || col.Coverage == CoverageDenied {
				out.MissingCoverage = append(out.MissingCoverage, BriefingCoverageGap{
					Code:      "collection_" + col.Table + "_" + string(col.Coverage),
					Scope:     "scene:" + col.Table,
					Severity:  "info",
					Summary:   fmt.Sprintf("Table %s coverage=%s (returned %d of %d rows).", col.Table, col.Coverage, col.ReturnedRows, col.TotalRows),
					SourceRef: "scene:collection/" + col.Table,
				})
			}
		}
	}

	// 6. Principal-filtered Amnion (#49) notifications with canonical key deduplication
	//    and strict conversation-summary rejection.
	seenNotifKeys := map[string]bool{}
	for _, n := range in.Notifications {
		// Filter by principal scope BEFORE aggregating or counting!
		nRepo := strings.TrimSpace(n.RepoID)
		if nRepo == "" {
			nRepo = repoID
		}
		nOrg := strings.TrimSpace(n.OrgID)
		if nOrg == "" {
			nOrg = orgID
		}
		if !in.Actor.Allows(nRepo, nOrg, n.TargetActor) {
			continue
		}

		out.Deduplication.RawNotifications++
		kindLow := strings.ToLower(strings.TrimSpace(n.Kind))
		if n.IsConversationSummary || kindLow == "conversation_summary" || kindLow == "chat_summary" || kindLow == "transcript_summary" {
			out.Deduplication.ConversationSummariesRejected++
			continue
		}

		canonKey := strings.TrimSpace(n.CanonicalKey)
		if canonKey == "" {
			canonKey = fmt.Sprintf("%s|%s|%s|%s|%s",
				strings.ToLower(nRepo),
				strings.ToLower(strings.TrimSpace(n.TaskID)),
				kindLow,
				strings.ToLower(strings.TrimSpace(n.RevisionSHA)),
				strings.ToLower(strings.TrimSpace(n.ScopedTarget)),
			)
		}
		normKey := strings.ToLower(canonKey)
		isDup := seenNotifKeys[normKey]
		if isDup {
			out.Deduplication.DuplicatesSuppressed++
		} else {
			seenNotifKeys[normKey] = true
			out.Deduplication.DeduplicatedNotifications++
		}

		item := BriefingItem{
			ID:               nonEmptyBriefing(n.NotificationID, canonKey),
			Title:            n.Title,
			Summary:          n.Summary,
			RepoID:           nRepo,
			TaskID:           n.TaskID,
			RevisionSHA:      n.RevisionSHA,
			SourceRef:        nonEmptyBriefing(n.SourceRef, "amnion:notification/"+n.NotificationID),
			PrerequisiteKind: n.PrerequisiteKind,
			ScopedTarget:     n.ScopedTarget,
			ReceiptID:        n.ReceiptID,
			PublishedRef:     n.PublishedRef,
			NotificationKey:  canonKey,
			DuplicateCount:   1,
			Provenance:       "amnion_49_notification",
			DrilldownTarget:  nonEmptyBriefing("task:"+n.TaskID, "notification:"+n.NotificationID),
		}

		switch kindLow {
		case "governing_surface_proposal", "policy_transition_proposal", "verifier_transition_proposal":
			item.State = BriefingStateGoverningSurfaceProposal
			item.RequiresActorDecision = true
			addUnique(&out.GoverningSurfaceProposals, normKey, item)
		case "waiting_for_authority", "authority_required", "human_decision":
			item.State = BriefingStateWaitingForAuthority
			item.RequiresActorDecision = true
			addUnique(&out.WaitingForAuthority, normKey, item)
			if isGoverningSurfaceReference(n.ScopedTarget, n.PrerequisiteKind, n.Title, n.Summary) {
				govItem := item
				govItem.State = BriefingStateGoverningSurfaceProposal
				addUnique(&out.GoverningSurfaceProposals, "gov::"+normKey, govItem)
			}
		case "typed_external_prerequisite", "external_prerequisite", "external_blocker":
			item.State = BriefingStateTypedExternalPrerequisite
			item.RequiresActorDecision = true
			addUnique(&out.TypedExternalPrerequisites, normKey, item)
		case "changed_material_scope", "scope_drift":
			item.State = BriefingStateChangedMaterialScope
			addUnique(&out.ChangedMaterialScope, normKey, item)
		case "unresolved_obligation", "unresolved_obligations":
			item.State = BriefingStateUnresolvedObligations
			addUnique(&out.UnresolvedObligations, normKey, item)
		case "failed_check", "attempted_failed_checks", "validation_failed":
			item.State = BriefingStateAttemptedFailedChecks
			addUnique(&out.AttemptedFailedChecks, normKey, item)
		case "stale_proof", "proof_stale":
			item.State = BriefingStateStaleProof
			item.Freshness = "stale"
			addUnique(&out.StaleProof, normKey, item)
		case "independently_qualified":
			// False-completion guard: notification claiming qualification MUST carry canonical receipt & match HEAD!
			revMatches := observedHead == "" || n.RevisionSHA == "" || shasMatchPrefix(n.RevisionSHA, observedHead)
			if n.IndependentlyVerified && strings.TrimSpace(n.ReceiptID) != "" && revMatches {
				item.State = BriefingStateIndependentlyQualified
				addUnique(&out.IndependentlyQualified, normKey, item)
			} else {
				item.State = BriefingStateAgentReportedDone
				item.Summary = nonEmptyBriefing(item.Summary, "Notification claimed qualification without exact-candidate verified receipt; demoted to agent_reported_done.")
				addUnique(&out.AgentReportedDone, normKey, item)
			}
		case "published":
			item.State = BriefingStatePublished
			addUnique(&out.Published, normKey, item)
		case "agent_reported_done", "claimed_done", "green_check":
			item.State = BriefingStateAgentReportedDone
			addUnique(&out.AgentReportedDone, normKey, item)
		default:
			item.State = BriefingExecUnknown
			addUnique(&out.ActiveWork, normKey, item)
		}
	}

	// 7. Principal-filtered resource observations (keep nil metrics nil/unknown, never 0!)
	for _, r := range in.Resources {
		rRepo := strings.TrimSpace(r.RepoID)
		if rRepo == "" {
			rRepo = repoID
		}
		rOrg := strings.TrimSpace(r.OrgID)
		if rOrg == "" {
			rOrg = orgID
		}
		if !in.Actor.Allows(rRepo, rOrg, "") {
			continue
		}
		clean := r
		clean.RepoID = rRepo
		if strings.TrimSpace(clean.CostStatus) == "" {
			if clean.CostUSD == nil {
				clean.CostStatus = "unknown"
			} else {
				clean.CostStatus = "observed"
			}
		}
		if strings.TrimSpace(clean.CostClass) == "" {
			clean.CostClass = "unknown"
		}
		out.Resources = append(out.Resources, clean)
	}

	// 8. Honest execution state (running | idle | unknown)
	if out.WindowState.Source == "clack_149" {
		out.ExecutionState = out.WindowState.ExecutionState
	} else if primaryAllowed && hasLiveEvidence {
		if hasActiveRunningWork {
			out.ExecutionState = BriefingExecRunning
		} else {
			out.ExecutionState = BriefingExecIdle
		}
		out.WindowState.ExecutionState = out.ExecutionState
		out.WindowState.Source = "inferred_from_canonical_evidence"
	} else {
		out.ExecutionState = BriefingExecUnknown
		out.WindowState.ExecutionState = BriefingExecUnknown
	}

	if in.WindowState == nil && primaryAllowed {
		out.MissingCoverage = append(out.MissingCoverage, BriefingCoverageGap{
			Code:      "clack_window_state_unavailable",
			Scope:     "window",
			Severity:  "info",
			Summary:   "Clack (#149) unattended window/stop telemetry not attached; execution state reflects canonical repository observations only.",
			SourceRef: "clack:window",
		})
	}
	if !primaryAllowed && in.Actor.EnforceScope {
		out.MissingCoverage = append(out.MissingCoverage, BriefingCoverageGap{
			Code:     "repository_outside_principal_scope",
			Scope:    "principal",
			Severity: "warning",
			Summary:  "Requested repository is outside the authenticated principal scope; out-of-scope records were excluded prior to aggregation.",
		})
	}

	// Deterministic ordering for reproducible JSON / CLI / TUI output
	sortBriefingItems(out.WaitingForAuthority)
	sortBriefingItems(out.TypedExternalPrerequisites)
	sortBriefingItems(out.ChangedMaterialScope)
	sortBriefingItems(out.UnresolvedObligations)
	sortBriefingItems(out.AttemptedFailedChecks)
	sortBriefingItems(out.StaleProof)
	sortBriefingItems(out.AgentReportedDone)
	sortBriefingItems(out.IndependentlyQualified)
	sortBriefingItems(out.Published)
	sortBriefingItems(out.ActiveWork)
	sortBriefingItems(out.GoverningSurfaceProposals)
	sort.Slice(out.ExperientialKnowledge, func(i, j int) bool {
		if out.ExperientialKnowledge[i].EpistemicTier != out.ExperientialKnowledge[j].EpistemicTier {
			return out.ExperientialKnowledge[i].EpistemicTier < out.ExperientialKnowledge[j].EpistemicTier
		}
		return out.ExperientialKnowledge[i].ID < out.ExperientialKnowledge[j].ID
	})
	sort.Slice(out.MissingCoverage, func(i, j int) bool {
		if out.MissingCoverage[i].Code != out.MissingCoverage[j].Code {
			return out.MissingCoverage[i].Code < out.MissingCoverage[j].Code
		}
		return out.MissingCoverage[i].Scope < out.MissingCoverage[j].Scope
	})
	sort.Slice(out.Resources, func(i, j int) bool {
		if out.Resources[i].RepoID != out.Resources[j].RepoID {
			return out.Resources[i].RepoID < out.Resources[j].RepoID
		}
		return out.Resources[i].TaskID < out.Resources[j].TaskID
	})

	finalizeBriefingCounts(&out)
	return out
}

func finalizeBriefingCounts(out *ReturnToWorkBriefing) {
	acceptedKnow := 0
	provisionalKnow := 0
	for _, k := range out.ExperientialKnowledge {
		switch k.EpistemicTier {
		case KnowledgeTierAcceptedPromoted:
			acceptedKnow++
		case KnowledgeTierProvisionalAdvisory:
			provisionalKnow++
		}
	}
	c := BriefingCounts{
		WaitingForAuthorityCount:              len(out.WaitingForAuthority),
		TypedExternalPrerequisiteCount:        len(out.TypedExternalPrerequisites),
		ChangedMaterialScopeCount:             len(out.ChangedMaterialScope),
		UnresolvedObligationsCount:            len(out.UnresolvedObligations),
		AttemptedFailedChecksCount:            len(out.AttemptedFailedChecks),
		StaleProofCount:                       len(out.StaleProof),
		AgentReportedDoneCount:                len(out.AgentReportedDone),
		IndependentlyQualifiedCount:           len(out.IndependentlyQualified),
		PublishedCount:                        len(out.Published),
		ActiveWorkCount:                       len(out.ActiveWork),
		ExperientialKnowledgeAcceptedCount:    acceptedKnow,
		ExperientialKnowledgeProvisionalCount: provisionalKnow,
		GoverningSurfaceProposalsCount:        len(out.GoverningSurfaceProposals),
		MissingCoverageCount:                  len(out.MissingCoverage),
		HasFalseCompletionSignals:             len(out.AgentReportedDone) > 0 || len(out.StaleProof) > 0,
	}
	c.RequiresActorAttentionCount = c.WaitingForAuthorityCount + c.TypedExternalPrerequisiteCount + c.GoverningSurfaceProposalsCount

	switch {
	case out.AccessState == "revoked":
		c.Posture = "revoked"
	case c.RequiresActorAttentionCount > 0:
		c.Posture = "action_required"
	case c.AttemptedFailedChecksCount > 0 || c.UnresolvedObligationsCount > 0 || c.StaleProofCount > 0 || c.AgentReportedDoneCount > 0 || c.ChangedMaterialScopeCount > 0:
		c.Posture = "attention_exceptions"
	case out.ExecutionState == BriefingExecRunning:
		c.Posture = "active_unattended"
	case c.MissingCoverageCount > 0 && c.IndependentlyQualifiedCount == 0 && c.PublishedCount == 0:
		c.Posture = "incomplete_coverage"
	default:
		c.Posture = "quiet_qualified"
	}
	out.Summary = c
}

func FixtureReturnToWorkBriefing(fixScene Scene, fixSnap snapshot.Snapshot, cursor BriefingCursor) ReturnToWorkBriefing {
	sup := FixtureSupervisoryEnvelope(fixScene)
	if cursor.BaselineRef == "" {
		cursor.BaselineRef = "fixture-baseline-11112222"
	}
	if cursor.WindowID == "" {
		cursor.WindowID = "win-fixture-overnight-01"
	}
	elapsed := int64(1840)
	inTok := int64(14200)
	outTok := int64(3100)
	peakRSS := int64(98304)
	return BuildReturnToWorkBriefing(BriefingInput{
		RepoID:      fixSnap.Source.Repository,
		Cursor:      cursor,
		Scene:       &fixScene,
		Snapshot:    &fixSnap,
		Supervisory: &sup,
		WindowState: &ClackWindowState{
			WindowID:      cursor.WindowID,
			RepoID:        fixSnap.Source.Repository,
			Status:        "idle",
			StopReason:    "awaiting_scoped_authority",
			HostRestarted: false,
		},
		Notifications: []AmnionNotificationRecord{
			{
				NotificationID:   "notif-fix-prereq-1",
				CanonicalKey:     "fixture|prereq|disposable-target-creds",
				RepoID:           fixSnap.Source.Repository,
				TaskID:           "T-scene",
				RevisionSHA:      fixScene.Source.ObservedHeadSHA,
				Kind:             "typed_external_prerequisite",
				PrerequisiteKind: "external_credentials",
				ScopedTarget:     "github:disposable-pr-target",
				Title:            "Disposable target repository token required",
				Summary:          "Provide scoped disposable target token to continue publication (never grants blanket authority).",
			},
			{
				NotificationID:   "notif-fix-prereq-1-dup",
				CanonicalKey:     "fixture|prereq|disposable-target-creds",
				RepoID:           fixSnap.Source.Repository,
				TaskID:           "T-scene",
				RevisionSHA:      fixScene.Source.ObservedHeadSHA,
				Kind:             "typed_external_prerequisite",
				PrerequisiteKind: "external_credentials",
				ScopedTarget:     "github:disposable-pr-target",
				Title:            "Disposable target repository token required",
				Summary:          "Duplicate notification after restart should collapse cleanly.",
			},
		},
		Resources: []BriefingResourceObservation{
			{
				RepoID:       fixSnap.Source.Repository,
				TaskID:       "T-scene",
				RevisionSHA:  fixScene.Source.ObservedHeadSHA,
				Harness:      "pincher",
				ElapsedMs:    &elapsed,
				InputTokens:  &inTok,
				OutputTokens: &outTok,
				CostClass:    "local",
				CostStatus:   "unknown",
				PeakRSSKB:    &peakRSS,
				Provenance:   "fixture_cross_harness_summary",
			},
		},
		Now: time.Date(2026, 12, 24, 12, 0, 0, 0, time.UTC),
	})
}

func normalizeBriefingExecState(raw string) string {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "running", "active", "in_progress":
		return BriefingExecRunning
	case "idle", "stopped", "paused", "completed_window":
		return BriefingExecIdle
	default:
		return BriefingExecUnknown
	}
}

func sortBriefingItems(items []BriefingItem) {
	sort.Slice(items, func(i, j int) bool {
		if items[i].RequiresActorDecision != items[j].RequiresActorDecision {
			return items[i].RequiresActorDecision
		}
		if items[i].RepoID != items[j].RepoID {
			return items[i].RepoID < items[j].RepoID
		}
		if items[i].TaskID != items[j].TaskID {
			return items[i].TaskID < items[j].TaskID
		}
		return items[i].ID < items[j].ID
	})
}

func classifySnapshotKnowledgeTier(kind, status string) (string, bool) {
	st := strings.ToLower(strings.TrimSpace(status))
	switch st {
	case "superseded", "retracted", "archived", "deprecated":
		return KnowledgeTierSuperseded, false
	case "accepted", "promoted", "verified":
		if strings.EqualFold(strings.TrimSpace(kind), "decision") {
			return KnowledgeTierAcceptedPromoted, false
		}
		return KnowledgeTierProvisionalAdvisory, false
	default:
		return KnowledgeTierProvisionalAdvisory, false
	}
}

func classifySceneKnowledgeTier(epistemicState, rawStatus, approvedBy, actor string) (string, bool) {
	st := strings.ToLower(strings.TrimSpace(rawStatus))
	ep := strings.ToLower(strings.TrimSpace(epistemicState))
	if ep == "superseded" || st == "superseded" || st == "retracted" || st == "archived" || st == "deprecated" {
		return KnowledgeTierSuperseded, false
	}
	app := strings.TrimSpace(approvedBy)
	act := strings.TrimSpace(actor)
	if app != "" && act != "" && strings.EqualFold(app, act) {
		return KnowledgeTierProvisionalAdvisory, true
	}
	if app != "" && (act == "" || !strings.EqualFold(app, act)) {
		return KnowledgeTierAcceptedPromoted, false
	}
	if ep == "promoted" {
		return KnowledgeTierAcceptedPromoted, false
	}
	return KnowledgeTierProvisionalAdvisory, false
}

func briefingFieldString(fields map[string]any, key string) string {
	if fields == nil {
		return ""
	}
	if v, ok := fields[key]; ok {
		if s, ok := v.(string); ok {
			return strings.TrimSpace(s)
		}
	}
	return ""
}

func isGoverningSurfaceReference(values ...string) bool {
	for _, raw := range values {
		low := strings.ToLower(strings.TrimSpace(raw))
		if low == "" {
			continue
		}
		for _, marker := range []string{
			".decapod/config.toml",
			".decapod/override.md",
			".github/workflows/",
			"agents.md",
			"gemini.md",
			"claude.md",
			"codex.md",
			"policy_transition",
			"governing_surface",
			"verifier_rollback",
			"proof_contract",
			"repository_contract",
		} {
			if strings.Contains(low, marker) {
				return true
			}
		}
	}
	return false
}

func shasMatchPrefix(a, b string) bool {
	sa := strings.ToLower(strings.TrimSpace(a))
	sb := strings.ToLower(strings.TrimSpace(b))
	if sa == "" || sb == "" {
		return false
	}
	if sa == sb {
		return true
	}
	if len(sa) >= 7 && strings.HasPrefix(sb, sa) {
		return true
	}
	if len(sb) >= 7 && strings.HasPrefix(sa, sb) {
		return true
	}
	return false
}

func shortBriefingSHA(s string) string {
	trimmed := strings.TrimSpace(s)
	if trimmed == "" {
		return "unknown"
	}
	if len(trimmed) > 12 {
		return trimmed[:12]
	}
	return trimmed
}

func nonEmptyBriefing(vals ...string) string {
	for _, v := range vals {
		if strings.TrimSpace(v) != "" {
			return strings.TrimSpace(v)
		}
	}
	return ""
}
