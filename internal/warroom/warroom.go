package warroom

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/DecapodLabs/darkmatter/internal/delivery"
	"github.com/DecapodLabs/darkmatter/internal/lenses"
	"github.com/DecapodLabs/darkmatter/internal/sdlc"
)

const (

	SessionSchemaVersion = "darkmatter.warroom_session.v1"

	SessionsListSchemaVersion = "darkmatter.warroom_sessions.v1"

	EventSchemaVersion = "darkmatter.warroom_event.v1"

	PostmortemSchemaVersion = "decapod.postmortem.v1"

	AuthorityBoundary = "Darkmatter War-Room coordinates incident and architecture reviews strictly outside observed repositories (grants_readiness=false, bypasses_decapod_validate=false, zero_repo_writes=true). Local session updates require loopback + X-Amnion-Token and are forbidden in remote read-only view; postmortem exports compile zero-transcript evidence bundles for Decapod and Amnion."

	maxSessions          = 64
	maxEventsPerSession  = 512
	maxAnnotations       = 128
	maxParticipants      = 64
	maxHypotheses        = 64
	maxMitigations       = 64
	maxSummaryBytes      = 512
	maxTitleBytes        = 200
	maxPathBytes         = 320
	maxSubscribersPerSes = 32
)

var (

	ErrSessionNotFound = errors.New("warroom session not found")

	ErrSessionForbidden = errors.New("warroom session outside authorized scope")

	ErrSecretInputRejected = errors.New("plaintext secret detected and rejected fail-closed")

	ErrInvalidInput = errors.New("invalid warroom input")

	safeIDRe = regexp.MustCompile(`^[a-zA-Z0-9._:@/-]{1,128}$`)

	plaintextSecretPatterns = []*regexp.Regexp{
		regexp.MustCompile(`-----BEGIN [A-Z0-9 ]*PRIVATE KEY-----`),
		regexp.MustCompile(`\b(?:ghp|gho|ghu|ghs|ghr)_[A-Za-z0-9]{20,}\b`),
		regexp.MustCompile(`\bgithub_pat_[A-Za-z0-9_]{20,}\b`),
		regexp.MustCompile(`\b(?:AKIA|ASIA|AIDA|AROA)[0-9A-Z]{16}\b`),
		regexp.MustCompile(`\bsk-ant-[A-Za-z0-9_-]{20,}\b`),
		regexp.MustCompile(`\bsk-(?:proj-|live-|test-)?[A-Za-z0-9_-]{24,}\b`),
		regexp.MustCompile(`\b(?:sk|rk)_live_[A-Za-z0-9]{16,}\b`),
		regexp.MustCompile(`\bxox[baprs]-[A-Za-z0-9-]{10,}\b`),
		regexp.MustCompile(`\bAIza[0-9A-Za-z_-]{35}\b`),
		regexp.MustCompile(`\bhvs\.[A-Za-z0-9_-]{20,}\b`),
		regexp.MustCompile(`\beyJ[A-Za-z0-9_-]{10,}\.eyJ[A-Za-z0-9_-]{10,}\.[A-Za-z0-9_-]{10,}\b`),
		regexp.MustCompile(`(?i)\bBearer\s+[A-Za-z0-9._~+/=-]{16,}`),
		regexp.MustCompile(`(?i)\b(?:postgres(?:ql)?|mysql|mongodb(?:\+srv)?|redis|rediss|amqp|amqps|mssql|sqlserver)://[^/\s:@]+:[^@\s]+@`),
		regexp.MustCompile(`DARKMATTER_SECRET_CANARY_[A-Za-z0-9_-]+`),
	}
)

func ContainsPlaintextSecret(s string) (bool, string) {
	if s == "" {
		return false, ""
	}
	for _, re := range plaintextSecretPatterns {
		if re.MatchString(s) {
			return true, "secret_pattern_match"
		}
	}
	return false, ""
}

func rejectSecretsInStrings(vals ...string) error {
	for _, v := range vals {
		if found, _ := ContainsPlaintextSecret(v); found {
			return ErrSecretInputRejected
		}
	}
	return nil
}

type CameraFocus struct {
	Representation      string     `json:"representation"`
	TargetComponentID   string     `json:"target_component_id,omitempty"`
	TargetCommitSHA     string     `json:"target_commit_sha,omitempty"`
	SpacetimeCursor     int        `json:"spacetime_cursor"`
	CameraPos           [3]float64 `json:"camera_pos"`
	CameraTarget        [3]float64 `json:"camera_target"`
	SliceExpression     string     `json:"slice_expression,omitempty"`
	FollowMode          bool       `json:"follow_mode"`
	LeaderParticipantID string     `json:"leader_participant_id,omitempty"`
	UpdatedAt           string     `json:"updated_at"`
}

type Participant struct {
	ParticipantID string `json:"participant_id"`
	DisplayName   string `json:"display_name"`
	Kind          string `json:"kind"`
	RuntimeFamily string `json:"runtime_family,omitempty"`
	Role          string `json:"role"`
	Status        string `json:"status"`
	JoinedAt      string `json:"joined_at"`
	LastSeenAt    string `json:"last_seen_at"`
}

type CommitAnnotation struct {
	AnnotationID string      `json:"annotation_id"`
	AuthorID     string      `json:"author_id"`
	AuthorKind   string      `json:"author_kind"`
	Kind         string      `json:"kind"`
	Summary      string      `json:"summary"`
	Path         string      `json:"path,omitempty"`
	Line         int         `json:"line,omitempty"`
	ComponentID  string      `json:"component_id,omitempty"`
	Anchor       sdlc.Anchor `json:"anchor"`
	CreatedAt    string      `json:"created_at"`
}

type WarRoomHypothesis struct {
	HypothesisID          string                  `json:"hypothesis_id"`
	Rank                  int                     `json:"rank"`
	Status                string                  `json:"status"`
	Title                 string                  `json:"title"`
	ComponentID           string                  `json:"component_id,omitempty"`
	CandidateSHA          string                  `json:"candidate_sha,omitempty"`
	SupportingEvidence    []string                `json:"supporting_evidence"`
	ContradictingEvidence []string                `json:"contradicting_evidence"`
	CounterfactualReach   int                     `json:"counterfactual_reach"`
	PinnedBy              string                  `json:"pinned_by,omitempty"`
	RuledOut              bool                    `json:"ruled_out"`
	RuledOutReason        string                  `json:"ruled_out_reason,omitempty"`
	TraceChain            []lenses.BacktraceStage `json:"trace_chain"`
}

type MitigationItem struct {
	ItemID            string `json:"item_id"`
	Title             string `json:"title"`
	Kind              string `json:"kind"`
	Status            string `json:"status"`
	OwnerID           string `json:"owner_id,omitempty"`
	DeliveryReceiptID string `json:"delivery_receipt_id,omitempty"`
	EvidenceRef       string `json:"evidence_ref,omitempty"`
	RoutedVia         string `json:"routed_via"`
	GrantsReadiness   bool   `json:"grants_readiness"`
	UpdatedAt         string `json:"updated_at"`
}

type WarRoomEvent struct {
	Seq           uint64         `json:"seq"`
	EventID       string         `json:"event_id"`
	SchemaVersion string         `json:"schema_version"`
	SessionID     string         `json:"session_id"`
	Kind          string         `json:"kind"`
	ActorID       string         `json:"actor_id"`
	ActorKind     string         `json:"actor_kind"`
	Timestamp     string         `json:"timestamp"`
	Summary       string         `json:"summary"`
	Anchor        *sdlc.Anchor   `json:"anchor,omitempty"`
	Payload       map[string]any `json:"payload,omitempty"`
}

type RegressionClaimDraft struct {
	ClaimID   string      `json:"claim_id"`
	Statement string      `json:"statement"`
	Falsifier string      `json:"falsifier"`
	Anchor    sdlc.Anchor `json:"anchor"`
}

type PostmortemTodoDraft struct {
	DraftID        string      `json:"draft_id"`
	Title          string      `json:"title"`
	Priority       string      `json:"priority"`
	Scope          string      `json:"scope"`
	Ref            string      `json:"ref"`
	HandoffPrompt  string      `json:"handoff_prompt"`
	ZeroTranscript bool        `json:"zero_transcript"`
	CanQueueLocal  bool        `json:"can_queue_local"`
	Anchor         sdlc.Anchor `json:"anchor"`
}

type PostmortemBundle struct {
	SchemaVersion            string                 `json:"schema_version"`
	BundleDigestSHA256       string                 `json:"bundle_digest_sha256"`
	CompiledAt               string                 `json:"compiled_at"`
	SessionID                string                 `json:"session_id"`
	Title                    string                 `json:"title"`
	Mode                     string                 `json:"mode"`
	Severity                 string                 `json:"severity"`
	RepoID                   string                 `json:"repo_id"`
	Anchor                   sdlc.Anchor            `json:"anchor"`
	ZeroTranscript           bool                   `json:"zero_transcript"`
	Blameless                bool                   `json:"blameless"`
	ZeroEmployeeSurveillance bool                   `json:"zero_employee_surveillance"`
	GrantsReadiness          bool                   `json:"grants_readiness"`
	BypassesDecapodValidate  bool                   `json:"bypasses_decapod_validate"`
	ZeroRepoWrites           bool                   `json:"zero_repo_writes"`
	AttributionVerdict       string                 `json:"attribution_verdict"`
	CauseUnknown             bool                   `json:"cause_unknown"`
	AbstentionReason         string                 `json:"abstention_reason,omitempty"`
	PinnedHypotheses         []WarRoomHypothesis    `json:"pinned_hypotheses"`
	RuledOutHypotheses       []WarRoomHypothesis    `json:"ruled_out_hypotheses"`
	Mitigations              []MitigationItem       `json:"mitigations"`
	Annotations              []CommitAnnotation     `json:"annotations"`
	LinkedDeliveryReceipts   []string               `json:"linked_delivery_receipts"`
	RegressionClaims         []RegressionClaimDraft `json:"regression_claims"`
	SpecInvariants           []string               `json:"spec_invariants"`
	AmnionTodoDrafts         []PostmortemTodoDraft  `json:"amnion_todo_drafts"`
}

type Session struct {
	SchemaVersion           string              `json:"schema_version"`
	SessionID               string              `json:"session_id"`
	Title                   string              `json:"title"`
	Mode                    string              `json:"mode"`
	Severity                string              `json:"severity"`
	Status                  string              `json:"status"`
	RepoID                  string              `json:"repo_id"`
	OrgID                   string              `json:"org_id"`
	Anchor                  sdlc.Anchor         `json:"anchor"`
	CreatedAt               string              `json:"created_at"`
	UpdatedAt               string              `json:"updated_at"`
	Camera                  CameraFocus         `json:"camera"`
	Participants            []Participant       `json:"participants"`
	Annotations             []CommitAnnotation  `json:"annotations"`
	AttributionVerdict      string              `json:"attribution_verdict"`
	CauseUnknown            bool                `json:"cause_unknown"`
	AbstentionReason        string              `json:"abstention_reason,omitempty"`
	Hypotheses              []WarRoomHypothesis `json:"hypotheses"`
	Mitigations             []MitigationItem    `json:"mitigations"`
	Timeline                []WarRoomEvent      `json:"timeline"`
	LatestSeq               uint64              `json:"latest_seq"`
	SinceSeq                uint64              `json:"since_seq,omitempty"`
	Postmortem              PostmortemBundle    `json:"postmortem"`
	ReadOnly                bool                `json:"read_only"`
	RemoteViewReadOnly      bool                `json:"remote_view_read_only"`
	CanMutateLocal          bool                `json:"can_mutate_local"`
	GrantsReadiness         bool                `json:"grants_readiness"`
	BypassesDecapodValidate bool                `json:"bypasses_decapod_validate"`
	ZeroRepoWrites          bool                `json:"zero_repo_writes"`
	ZeroChatBloat           bool                `json:"zero_chat_bloat"`
	AuthorityBoundary       string              `json:"authority_boundary"`
}

type SessionSummary struct {
	SessionID          string      `json:"session_id"`
	Title              string      `json:"title"`
	Mode               string      `json:"mode"`
	Severity           string      `json:"severity"`
	Status             string      `json:"status"`
	RepoID             string      `json:"repo_id"`
	OrgID              string      `json:"org_id"`
	Anchor             sdlc.Anchor `json:"anchor"`
	ParticipantsCount  int         `json:"participants_count"`
	AnnotationsCount   int         `json:"annotations_count"`
	HypothesesCount    int         `json:"hypotheses_count"`
	MitigationsCount   int         `json:"mitigations_count"`
	CauseUnknown       bool        `json:"cause_unknown"`
	AttributionVerdict string      `json:"attribution_verdict"`
	LatestSeq          uint64      `json:"latest_seq"`
	UpdatedAt          string      `json:"updated_at"`
}

type SessionsListResponse struct {
	SchemaVersion           string           `json:"schema_version"`
	GeneratedAt             string           `json:"generated_at"`
	ReadOnly                bool             `json:"read_only"`
	RemoteViewReadOnly      bool             `json:"remote_view_read_only"`
	CanMutateLocal          bool             `json:"can_mutate_local"`
	GrantsReadiness         bool             `json:"grants_readiness"`
	BypassesDecapodValidate bool             `json:"bypasses_decapod_validate"`
	ZeroRepoWrites          bool             `json:"zero_repo_writes"`
	AuthorityBoundary       string           `json:"authority_boundary"`
	Sessions                []SessionSummary `json:"sessions"`
}

type CreateSessionRequest struct {
	SessionID   string                           `json:"session_id,omitempty"`
	Title       string                           `json:"title"`
	Mode        string                           `json:"mode,omitempty"`
	Severity    string                           `json:"severity,omitempty"`
	RepoID      string                           `json:"repo_id,omitempty"`
	OrgID       string                           `json:"org_id,omitempty"`
	Anchor      sdlc.Anchor                      `json:"anchor"`
	ActorID     string                           `json:"actor_id,omitempty"`
	ActorName   string                           `json:"actor_name,omitempty"`
	ActorKind   string                           `json:"actor_kind,omitempty"`
	ActorRole   string                           `json:"actor_role,omitempty"`
	Camera      *CameraFocus                     `json:"camera,omitempty"`
	Inquisition *lenses.InquisitionCockpitResponse `json:"-"`
	Receipts    []delivery.DeliveryActionReceipt `json:"-"`
}

type AppendEventRequest struct {
	Kind              string         `json:"kind"`
	ActorID           string         `json:"actor_id,omitempty"`
	ActorName         string         `json:"actor_name,omitempty"`
	ActorKind         string         `json:"actor_kind,omitempty"`
	ActorRole         string         `json:"actor_role,omitempty"`
	Summary           string         `json:"summary,omitempty"`
	Camera            *CameraFocus   `json:"camera,omitempty"`
	AnnotationKind    string         `json:"annotation_kind,omitempty"`
	Path              string         `json:"path,omitempty"`
	Line              int            `json:"line,omitempty"`
	ComponentID       string         `json:"component_id,omitempty"`
	Anchor            *sdlc.Anchor   `json:"anchor,omitempty"`
	HypothesisID      string         `json:"hypothesis_id,omitempty"`
	HypothesisTitle   string         `json:"hypothesis_title,omitempty"`
	CandidateSHA      string         `json:"candidate_sha,omitempty"`
	Supporting        []string       `json:"supporting_evidence,omitempty"`
	Contradicting     []string       `json:"contradicting_evidence,omitempty"`
	RuledOutReason    string         `json:"ruled_out_reason,omitempty"`
	MitigationID      string         `json:"mitigation_id,omitempty"`
	MitigationTitle   string         `json:"mitigation_title,omitempty"`
	MitigationKind    string         `json:"mitigation_kind,omitempty"`
	MitigationStatus  string         `json:"mitigation_status,omitempty"`
	MitigationOwner   string         `json:"mitigation_owner,omitempty"`
	DeliveryReceiptID string         `json:"delivery_receipt_id,omitempty"`
	EvidenceRef       string         `json:"evidence_ref,omitempty"`
	PresenceStatus    string         `json:"presence_status,omitempty"`
	RuntimeFamily     string         `json:"runtime_family,omitempty"`
}

type ScopeFilter struct {
	RemoteViewReadOnly bool
	CanMutateLocal     bool
	ViewerOrgID        string
	AllowedRepos       []string
	RepoFilter         string
	SinceSeq           uint64
}

func (f ScopeFilter) allowsRepo(repoID, orgID string) bool {
	if !f.RemoteViewReadOnly {
		if strings.TrimSpace(f.RepoFilter) != "" && f.RepoFilter != "default" && repoID != f.RepoFilter {
			return false
		}
		return true
	}
	if strings.TrimSpace(f.ViewerOrgID) != "" && strings.TrimSpace(orgID) != "" && orgID != f.ViewerOrgID {
		return false
	}
	if strings.TrimSpace(f.RepoFilter) != "" && f.RepoFilter != "default" && repoID != f.RepoFilter {
		return false
	}
	if len(f.AllowedRepos) == 0 {
		return false
	}
	for _, r := range f.AllowedRepos {
		if r == repoID {
			return true
		}
	}
	return false
}

type Store struct {
	mu          sync.RWMutex
	nowFn       func() time.Time
	sessions    map[string]*Session
	order       []string
	subscribers map[string]map[chan WarRoomEvent]struct{}
}

func NewStore(nowFn func() time.Time) *Store {
	if nowFn == nil {
		nowFn = time.Now
	}
	return &Store{
		nowFn:       nowFn,
		sessions:    make(map[string]*Session),
		subscribers: make(map[string]map[chan WarRoomEvent]struct{}),
	}
}

func (s *Store) nowUTC() string {
	return s.nowFn().UTC().Format(time.RFC3339)
}

func normalizeMode(raw string) string {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "architecture_review", "arch_review", "review":
		return "architecture_review"
	default:
		return "incident"
	}
}

func normalizeSeverity(raw, mode string) string {
	switch strings.ToUpper(strings.TrimSpace(raw)) {
	case "P0", "P1", "P2":
		return strings.ToUpper(strings.TrimSpace(raw))
	case "REVIEW":
		return "review"
	default:
		if mode == "architecture_review" {
			return "review"
		}
		return "P1"
	}
}

func normalizeActorKind(raw string) string {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "agent", "autonomous_agent", "nhi":
		return "agent"
	default:
		return "human"
	}
}

func normalizeActorRole(raw, kind string) string {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "incident_commander", "sre", "engineer", "architect", "executive", "autonomous_agent":
		return strings.ToLower(strings.TrimSpace(raw))
	default:
		if kind == "agent" {
			return "autonomous_agent"
		}
		return "engineer"
	}
}

func normalizeAnnotationKind(raw string) string {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "observation", "risk_pin", "decision", "assumption_broken", "rollback_note":
		return strings.ToLower(strings.TrimSpace(raw))
	default:
		return "observation"
	}
}

func normalizeMitigationKind(raw string) string {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "rollback_canary", "reconcile_iac", "feature_flag", "verify_proof", "communicate", "custom":
		return strings.ToLower(strings.TrimSpace(raw))
	default:
		return "custom"
	}
}

func normalizeMitigationStatus(raw string) string {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "pending", "in_progress", "verified", "ruled_out":
		return strings.ToLower(strings.TrimSpace(raw))
	default:
		return "pending"
	}
}

func normalizePresenceStatus(raw string) string {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "active", "following", "idle":
		return strings.ToLower(strings.TrimSpace(raw))
	default:
		return "active"
	}
}

func normalizeRepresentation(raw string) string {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "mesh", "matrix", "spacetime", "field", "custody", "source":
		return strings.ToLower(strings.TrimSpace(raw))
	default:
		return "mesh"
	}
}

func shortDigest(parts ...string) string {
	h := sha256.New()
	for _, p := range parts {
		h.Write([]byte(p))
		h.Write([]byte{0})
	}
	return hex.EncodeToString(h.Sum(nil))
}

func (s *Store) SeedDefaultSession(
	repoID, orgID string,
	anchor sdlc.Anchor,
	inq *lenses.InquisitionCockpitResponse,
	receipts []delivery.DeliveryActionReceipt,
	fixture bool,
) string {
	idRepo := strings.TrimSpace(repoID)
	if idRepo == "" {
		idRepo = "default"
	}
	org := strings.TrimSpace(orgID)
	if org == "" {
		org = "workspace"
	}
	sessionID := "wr_" + shortDigest("default-session", org, idRepo)[:12]

	s.mu.Lock()
	defer s.mu.Unlock()
	if existing, ok := s.sessions[sessionID]; ok {

		if anchor.CommitSHA != "" && existing.Anchor.CommitSHA == "" {
			anchor.Normalize("")
			existing.Anchor = anchor
		}
		return sessionID
	}

	now := s.nowUTC()
	anchor.RepoID = idRepo
	anchor.Normalize("")
	if fixture && anchor.CommitSHA == "" {
		anchor = sdlc.Anchor{
			RepoID:      idRepo,
			CommitSHA:   "5c8b2687567378e6e9ae02309d66317335411109",
			HashAlg:     "sha1",
			Branch:      "main",
			Tag:         "v5.2.0",
			ComponentID: "api/gateway",
		}
	}

	title := fmt.Sprintf("Incident & Architecture War-Room: %s", idRepo)
	mode := "incident"
	severity := "P1"
	if fixture {
		title = "P0 Checkout Latency & Rollback War-Room (Fixture)"
		severity = "P0"
	}

	ses := &Session{
		SchemaVersion: SessionSchemaVersion,
		SessionID:     sessionID,
		Title:         title,
		Mode:          mode,
		Severity:      severity,
		Status:        "active",
		RepoID:        idRepo,
		OrgID:         org,
		Anchor:        anchor,
		CreatedAt:     now,
		UpdatedAt:     now,
		Camera: CameraFocus{
			Representation:      "mesh",
			TargetComponentID:   anchor.ComponentID,
			TargetCommitSHA:     anchor.CommitSHA,
			SpacetimeCursor:     0,
			CameraPos:           [3]float64{0, 14.5, 28.0},
			CameraTarget:        [3]float64{0, 0, 0},
			FollowMode:          true,
			LeaderParticipantID: "ic-primary",
			UpdatedAt:           now,
		},
		Participants: []Participant{
			{
				ParticipantID: "ic-primary",
				DisplayName:   "Incident Commander",
				Kind:          "human",
				Role:          "incident_commander",
				Status:        "active",
				JoinedAt:      now,
				LastSeenAt:    now,
			},
		},
		Annotations:             []CommitAnnotation{},
		AttributionVerdict:      "CauseUnknown",
		CauseUnknown:            true,
		AbstentionReason:        "Awaiting corroborating commit, deploy, and runtime telemetry evidence.",
		Hypotheses:              []WarRoomHypothesis{},
		Mitigations:             []MitigationItem{},
		Timeline:                []WarRoomEvent{},
		ReadOnly:                true,
		GrantsReadiness:         false,
		BypassesDecapodValidate: false,
		ZeroRepoWrites:          true,
		ZeroChatBloat:           true,
		AuthorityBoundary:       AuthorityBoundary,
	}

	s.appendInternalEventLocked(ses, "session_created", "system", "system", now,
		fmt.Sprintf("War-Room session opened for %s at %s", idRepo, shortSHA(anchor.CommitSHA)), &anchor,
		map[string]any{"mode": mode, "severity": severity})

	if inq != nil {
		ses.AttributionVerdict = inq.IncidentBacktrace.AttributionVerdict
		ses.CauseUnknown = inq.IncidentBacktrace.CauseUnknown
		ses.AbstentionReason = inq.IncidentBacktrace.AbstentionReason
		for _, h := range inq.IncidentBacktrace.Hypotheses {
			if len(ses.Hypotheses) >= maxHypotheses {
				break
			}
			wh := WarRoomHypothesis{
				HypothesisID:          h.HypothesisID,
				Rank:                  h.Rank,
				Status:                h.Status,
				Title:                 h.Title,
				ComponentID:           h.ComponentID,
				CandidateSHA:          h.CandidateSHA,
				SupportingEvidence:    copyStrings(h.SupportingEvidence),
				ContradictingEvidence: copyStrings(h.ContradictingEvidence),
				CounterfactualReach:   h.CounterfactualReach,
				RuledOut:              h.Retracted,
				RuledOutReason:        h.RetractionReason,
				TraceChain:            append([]lenses.BacktraceStage(nil), h.TraceChain...),
			}
			if wh.RuledOut {
				wh.Status = "ruled_out"
			}
			ses.Hypotheses = append(ses.Hypotheses, wh)
		}
		for _, b := range inq.AgentFleet.Beacons {
			if len(ses.Participants) >= maxParticipants {
				break
			}
			ses.Participants = append(ses.Participants, Participant{
				ParticipantID: b.AgentID,
				DisplayName:   b.AgentID,
				Kind:          "agent",
				RuntimeFamily: b.RuntimeFamily,
				Role:          "autonomous_agent",
				Status:        "following",
				JoinedAt:      now,
				LastSeenAt:    now,
			})
		}
		if inq.IncidentBacktrace.FiringAlertsCount > 0 {
			s.appendInternalEventLocked(ses, "alert_ingested", "system", "system", now,
				fmt.Sprintf("Ingested %d firing alert(s); verdict=%s (cause_unknown=%t)",
					inq.IncidentBacktrace.FiringAlertsCount, ses.AttributionVerdict, ses.CauseUnknown),
				&anchor,
				map[string]any{"firing_alerts": inq.IncidentBacktrace.FiringAlertsCount, "cause_unknown": ses.CauseUnknown})
		}
	}

	if fixture {
		ses.Annotations = append(ses.Annotations, CommitAnnotation{
			AnnotationID: "ann_" + shortDigest(sessionID, "1")[:10],
			AuthorID:     "ic-primary",
			AuthorKind:   "human",
			Kind:         "risk_pin",
			Summary:      "Elevated p99 latency observed after canary shift; holding root cause as CauseUnknown until trace corroboration.",
			Path:         "internal/gateway/router.go",
			Line:         142,
			ComponentID:  anchor.ComponentID,
			Anchor:       anchor,
			CreatedAt:    now,
		})
		ses.Mitigations = append(ses.Mitigations,
			MitigationItem{
				ItemID:          "mit_rollback_canary",
				Title:           "Prepare policy-gated canary rollback via Delivery Execution Plane",
				Kind:            "rollback_canary",
				Status:          "in_progress",
				OwnerID:         "ic-primary",
				EvidenceRef:     "delivery:rollback_preview",
				RoutedVia:       "decapod.delivery.policy_gate",
				GrantsReadiness: false,
				UpdatedAt:       now,
			},
			MitigationItem{
				ItemID:          "mit_verify_proof",
				Title:           "Confirm exact-SHA validation receipts before advancing rollout",
				Kind:            "verify_proof",
				Status:          "pending",
				OwnerID:         "antigravity-ref",
				EvidenceRef:     "proof:candidate_bound",
				RoutedVia:       "decapod.validate",
				GrantsReadiness: false,
				UpdatedAt:       now,
			},
		)
	} else {
		ses.Mitigations = append(ses.Mitigations, MitigationItem{
			ItemID:          "mit_verify_proof",
			Title:           "Verify candidate-bound Decapod proofs at current HEAD",
			Kind:            "verify_proof",
			Status:          "pending",
			OwnerID:         "ic-primary",
			EvidenceRef:     "anchor:" + shortSHA(anchor.CommitSHA),
			RoutedVia:       "decapod.validate",
			GrantsReadiness: false,
			UpdatedAt:       now,
		})
	}

	for _, r := range receipts {
		if r.RepoID != "" && r.RepoID != idRepo {
			continue
		}
		s.appendInternalEventLocked(ses, "delivery_receipt_linked", "system", "system", now,
			fmt.Sprintf("Linked delivery receipt %s (%s on %s: %s)", r.ReceiptID, r.Action, r.Environment, r.Outcome),
			&anchor,
			map[string]any{"receipt_id": r.ReceiptID, "action": r.Action, "outcome": r.Outcome})
	}

	ses.Postmortem = CompilePostmortem(*ses, false)
	s.putSessionLocked(ses)
	return sessionID
}

func (s *Store) CreateSession(req CreateSessionRequest) (Session, error) {
	title := strings.TrimSpace(req.Title)
	if title == "" || len(title) > maxTitleBytes {
		return Session{}, fmt.Errorf("%w: title must be 1..%d bytes", ErrInvalidInput, maxTitleBytes)
	}
	if err := rejectSecretsInStrings(
		title, req.SessionID, req.RepoID, req.OrgID, req.ActorID, req.ActorName,
		req.Anchor.CommitSHA, req.Anchor.Branch, req.Anchor.Tag, req.Anchor.ComponentID,
	); err != nil {
		return Session{}, err
	}
	if req.Camera != nil {
		if err := rejectSecretsInStrings(req.Camera.TargetComponentID, req.Camera.TargetCommitSHA, req.Camera.SliceExpression, req.Camera.LeaderParticipantID); err != nil {
			return Session{}, err
		}
	}

	mode := normalizeMode(req.Mode)
	severity := normalizeSeverity(req.Severity, mode)
	repoID := strings.TrimSpace(req.RepoID)
	if repoID == "" {
		repoID = strings.TrimSpace(req.Anchor.RepoID)
	}
	if repoID == "" {
		repoID = "default"
	}
	if !safeIDRe.MatchString(repoID) {
		return Session{}, fmt.Errorf("%w: invalid repo_id", ErrInvalidInput)
	}
	orgID := strings.TrimSpace(req.OrgID)
	if orgID == "" {
		orgID = "workspace"
	}

	actorID := strings.TrimSpace(req.ActorID)
	if actorID == "" {
		actorID = "operator-local"
	}
	if !safeIDRe.MatchString(actorID) {
		return Session{}, fmt.Errorf("%w: invalid actor_id", ErrInvalidInput)
	}
	actorName := strings.TrimSpace(req.ActorName)
	if actorName == "" {
		actorName = actorID
	}
	actorKind := normalizeActorKind(req.ActorKind)
	actorRole := normalizeActorRole(req.ActorRole, actorKind)

	anchor := req.Anchor
	anchor.RepoID = repoID
	anchor.Normalize("")

	s.mu.Lock()
	defer s.mu.Unlock()

	now := s.nowUTC()
	sesID := strings.TrimSpace(req.SessionID)
	if sesID == "" {
		sesID = "wr_" + shortDigest(orgID, repoID, title, now, fmt.Sprintf("%d", len(s.sessions)))[:12]
	} else if !safeIDRe.MatchString(sesID) {
		return Session{}, fmt.Errorf("%w: invalid session_id", ErrInvalidInput)
	}
	if _, exists := s.sessions[sesID]; exists {
		return Session{}, fmt.Errorf("%w: session_id already exists", ErrInvalidInput)
	}

	cam := CameraFocus{
		Representation:      "mesh",
		TargetComponentID:   anchor.ComponentID,
		TargetCommitSHA:     anchor.CommitSHA,
		CameraPos:           [3]float64{0, 14.5, 28.0},
		CameraTarget:        [3]float64{0, 0, 0},
		FollowMode:          true,
		LeaderParticipantID: actorID,
		UpdatedAt:           now,
	}
	if req.Camera != nil {
		cam.Representation = normalizeRepresentation(req.Camera.Representation)
		if req.Camera.TargetComponentID != "" {
			cam.TargetComponentID = req.Camera.TargetComponentID
		}
		if req.Camera.TargetCommitSHA != "" {
			cam.TargetCommitSHA = req.Camera.TargetCommitSHA
		}
		cam.SpacetimeCursor = req.Camera.SpacetimeCursor
		cam.CameraPos = req.Camera.CameraPos
		cam.CameraTarget = req.Camera.CameraTarget
		cam.SliceExpression = req.Camera.SliceExpression
		cam.FollowMode = req.Camera.FollowMode
		if req.Camera.LeaderParticipantID != "" {
			cam.LeaderParticipantID = req.Camera.LeaderParticipantID
		}
	}

	ses := &Session{
		SchemaVersion: SessionSchemaVersion,
		SessionID:     sesID,
		Title:         title,
		Mode:          mode,
		Severity:      severity,
		Status:        "active",
		RepoID:        repoID,
		OrgID:         orgID,
		Anchor:        anchor,
		CreatedAt:     now,
		UpdatedAt:     now,
		Camera:        cam,
		Participants: []Participant{
			{
				ParticipantID: actorID,
				DisplayName:   actorName,
				Kind:          actorKind,
				Role:          actorRole,
				Status:        "active",
				JoinedAt:      now,
				LastSeenAt:    now,
			},
		},
		Annotations:             []CommitAnnotation{},
		AttributionVerdict:      "CauseUnknown",
		CauseUnknown:            true,
		AbstentionReason:        "New session starts with CauseUnknown humility until corroborated evidence is pinned.",
		Hypotheses:              []WarRoomHypothesis{},
		Mitigations:             []MitigationItem{},
		Timeline:                []WarRoomEvent{},
		ReadOnly:                false,
		CanMutateLocal:          true,
		GrantsReadiness:         false,
		BypassesDecapodValidate: false,
		ZeroRepoWrites:          true,
		ZeroChatBloat:           true,
		AuthorityBoundary:       AuthorityBoundary,
	}

	if req.Inquisition != nil {
		ses.AttributionVerdict = req.Inquisition.IncidentBacktrace.AttributionVerdict
		ses.CauseUnknown = req.Inquisition.IncidentBacktrace.CauseUnknown
		ses.AbstentionReason = req.Inquisition.IncidentBacktrace.AbstentionReason
		for _, h := range req.Inquisition.IncidentBacktrace.Hypotheses {
			if len(ses.Hypotheses) >= maxHypotheses {
				break
			}
			ses.Hypotheses = append(ses.Hypotheses, WarRoomHypothesis{
				HypothesisID:          h.HypothesisID,
				Rank:                  h.Rank,
				Status:                h.Status,
				Title:                 h.Title,
				ComponentID:           h.ComponentID,
				CandidateSHA:          h.CandidateSHA,
				SupportingEvidence:    copyStrings(h.SupportingEvidence),
				ContradictingEvidence: copyStrings(h.ContradictingEvidence),
				CounterfactualReach:   h.CounterfactualReach,
				RuledOut:              h.Retracted,
				RuledOutReason:        h.RetractionReason,
				TraceChain:            append([]lenses.BacktraceStage(nil), h.TraceChain...),
			})
		}
	}

	s.appendInternalEventLocked(ses, "session_created", actorID, actorKind, now,
		fmt.Sprintf("Opened %s War-Room (%s): %s", mode, severity, title), &anchor,
		map[string]any{"mode": mode, "severity": severity})

	ses.Postmortem = CompilePostmortem(*ses, true)
	s.putSessionLocked(ses)
	return cloneSession(*ses, false, true, 0), nil
}

func (s *Store) AppendEvent(sessionID string, req AppendEventRequest) (Session, WarRoomEvent, error) {
	sid := strings.TrimSpace(sessionID)
	if sid == "" || !safeIDRe.MatchString(sid) {
		return Session{}, WarRoomEvent{}, fmt.Errorf("%w: invalid session_id", ErrInvalidInput)
	}
	kind := strings.ToLower(strings.TrimSpace(req.Kind))
	switch kind {
	case "camera_sync", "annotation_added", "hypothesis_pinned", "hypothesis_ruled_out",
		"mitigation_updated", "presence_updated", "postmortem_compiled":
	default:
		return Session{}, WarRoomEvent{}, fmt.Errorf("%w: unsupported event kind %q", ErrInvalidInput, req.Kind)
	}

	checkVals := []string{
		req.ActorID, req.ActorName, req.Summary, req.Path, req.ComponentID,
		req.HypothesisID, req.HypothesisTitle, req.CandidateSHA, req.RuledOutReason,
		req.MitigationID, req.MitigationTitle, req.MitigationOwner, req.DeliveryReceiptID,
		req.EvidenceRef, req.RuntimeFamily,
	}
	checkVals = append(checkVals, req.Supporting...)
	checkVals = append(checkVals, req.Contradicting...)
	if req.Camera != nil {
		checkVals = append(checkVals, req.Camera.TargetComponentID, req.Camera.TargetCommitSHA, req.Camera.SliceExpression, req.Camera.LeaderParticipantID)
	}
	if req.Anchor != nil {
		checkVals = append(checkVals, req.Anchor.RepoID, req.Anchor.CommitSHA, req.Anchor.Branch, req.Anchor.Tag, req.Anchor.ComponentID)
	}
	if err := rejectSecretsInStrings(checkVals...); err != nil {
		return Session{}, WarRoomEvent{}, err
	}
	if len(req.Summary) > maxSummaryBytes || len(req.Path) > maxPathBytes {
		return Session{}, WarRoomEvent{}, fmt.Errorf("%w: summary or path exceeds size limit", ErrInvalidInput)
	}

	actorID := strings.TrimSpace(req.ActorID)
	if actorID == "" {
		actorID = "operator-local"
	}
	actorKind := normalizeActorKind(req.ActorKind)
	actorRole := normalizeActorRole(req.ActorRole, actorKind)
	actorName := strings.TrimSpace(req.ActorName)
	if actorName == "" {
		actorName = actorID
	}

	s.mu.Lock()
	ses, ok := s.sessions[sid]
	if !ok {
		s.mu.Unlock()
		return Session{}, WarRoomEvent{}, ErrSessionNotFound
	}
	now := s.nowUTC()
	ses.UpdatedAt = now
	upsertParticipantLocked(ses, actorID, actorName, actorKind, req.RuntimeFamily, actorRole, normalizePresenceStatus(req.PresenceStatus), now)

	evAnchor := ses.Anchor
	if req.Anchor != nil {
		evAnchor = *req.Anchor
		if evAnchor.RepoID == "" {
			evAnchor.RepoID = ses.RepoID
		}
		evAnchor.Normalize(req.Path)
	}

	var summary string
	payload := map[string]any{}

	switch kind {
	case "camera_sync":
		if req.Camera == nil {
			s.mu.Unlock()
			return Session{}, WarRoomEvent{}, fmt.Errorf("%w: camera object required for camera_sync", ErrInvalidInput)
		}
		ses.Camera = CameraFocus{
			Representation:      normalizeRepresentation(req.Camera.Representation),
			TargetComponentID:   strings.TrimSpace(req.Camera.TargetComponentID),
			TargetCommitSHA:     strings.TrimSpace(req.Camera.TargetCommitSHA),
			SpacetimeCursor:     req.Camera.SpacetimeCursor,
			CameraPos:           req.Camera.CameraPos,
			CameraTarget:        req.Camera.CameraTarget,
			SliceExpression:     strings.TrimSpace(req.Camera.SliceExpression),
			FollowMode:          req.Camera.FollowMode,
			LeaderParticipantID: actorID,
			UpdatedAt:           now,
		}
		summary = strings.TrimSpace(req.Summary)
		if summary == "" {
			summary = fmt.Sprintf("Synced viewport to %s (component=%s, follow=%t)", ses.Camera.Representation, ses.Camera.TargetComponentID, ses.Camera.FollowMode)
		}
		payload["representation"] = ses.Camera.Representation
		payload["target_component_id"] = ses.Camera.TargetComponentID
		payload["follow_mode"] = ses.Camera.FollowMode

	case "annotation_added":
		annSummary := strings.TrimSpace(req.Summary)
		if annSummary == "" {
			s.mu.Unlock()
			return Session{}, WarRoomEvent{}, fmt.Errorf("%w: summary is required for annotation_added", ErrInvalidInput)
		}
		annKind := normalizeAnnotationKind(req.AnnotationKind)
		ann := CommitAnnotation{
			AnnotationID: "ann_" + shortDigest(sid, now, annSummary, fmt.Sprintf("%d", len(ses.Annotations)))[:10],
			AuthorID:     actorID,
			AuthorKind:   actorKind,
			Kind:         annKind,
			Summary:      annSummary,
			Path:         strings.TrimSpace(req.Path),
			Line:         req.Line,
			ComponentID:  strings.TrimSpace(req.ComponentID),
			Anchor:       evAnchor,
			CreatedAt:    now,
		}
		if len(ses.Annotations) >= maxAnnotations {
			ses.Annotations = append(ses.Annotations[1:], ann)
		} else {
			ses.Annotations = append(ses.Annotations, ann)
		}
		summary = fmt.Sprintf("[%s] %s", annKind, annSummary)
		payload["annotation_id"] = ann.AnnotationID
		payload["annotation_kind"] = annKind

	case "hypothesis_pinned":
		hTitle := strings.TrimSpace(req.HypothesisTitle)
		if hTitle == "" {
			hTitle = strings.TrimSpace(req.Summary)
		}
		if hTitle == "" {
			s.mu.Unlock()
			return Session{}, WarRoomEvent{}, fmt.Errorf("%w: hypothesis_title is required", ErrInvalidInput)
		}
		hid := strings.TrimSpace(req.HypothesisID)
		if hid == "" {
			hid = "hyp_" + shortDigest(sid, hTitle, fmt.Sprintf("%d", len(ses.Hypotheses)))[:10]
		}
		status := "cause_unknown"
		if len(req.Supporting) > 0 && len(req.Contradicting) == 0 {
			status = "ranked_hypothesis"
		}
		wh := WarRoomHypothesis{
			HypothesisID:          hid,
			Rank:                  len(ses.Hypotheses) + 1,
			Status:                status,
			Title:                 hTitle,
			ComponentID:           strings.TrimSpace(req.ComponentID),
			CandidateSHA:          strings.TrimSpace(req.CandidateSHA),
			SupportingEvidence:    copyStrings(req.Supporting),
			ContradictingEvidence: copyStrings(req.Contradicting),
			PinnedBy:              actorID,
			RuledOut:              false,
			TraceChain:            []lenses.BacktraceStage{},
		}
		updated := false
		for i := range ses.Hypotheses {
			if ses.Hypotheses[i].HypothesisID == hid {
				ses.Hypotheses[i].Title = wh.Title
				ses.Hypotheses[i].Status = wh.Status
				ses.Hypotheses[i].PinnedBy = actorID
				ses.Hypotheses[i].SupportingEvidence = wh.SupportingEvidence
				ses.Hypotheses[i].ContradictingEvidence = wh.ContradictingEvidence
				ses.Hypotheses[i].RuledOut = false
				updated = true
				break
			}
		}
		if !updated && len(ses.Hypotheses) < maxHypotheses {
			ses.Hypotheses = append(ses.Hypotheses, wh)
		}
		recomputeAttributionLocked(ses)
		summary = fmt.Sprintf("Pinned hypothesis %s: %s (verdict=%s)", hid, hTitle, ses.AttributionVerdict)
		payload["hypothesis_id"] = hid
		payload["attribution_verdict"] = ses.AttributionVerdict

	case "hypothesis_ruled_out":
		hid := strings.TrimSpace(req.HypothesisID)
		if hid == "" {
			s.mu.Unlock()
			return Session{}, WarRoomEvent{}, fmt.Errorf("%w: hypothesis_id is required", ErrInvalidInput)
		}
		reason := strings.TrimSpace(req.RuledOutReason)
		if reason == "" {
			reason = strings.TrimSpace(req.Summary)
		}
		if reason == "" {
			reason = "Ruled out during collaborative War-Room triage."
		}
		matched := false
		for i := range ses.Hypotheses {
			if ses.Hypotheses[i].HypothesisID == hid {
				ses.Hypotheses[i].RuledOut = true
				ses.Hypotheses[i].Status = "ruled_out"
				ses.Hypotheses[i].RuledOutReason = reason
				matched = true
				break
			}
		}
		if !matched {
			s.mu.Unlock()
			return Session{}, WarRoomEvent{}, fmt.Errorf("%w: hypothesis_id %q not found", ErrInvalidInput, hid)
		}
		recomputeAttributionLocked(ses)
		summary = fmt.Sprintf("Ruled out hypothesis %s: %s", hid, reason)
		payload["hypothesis_id"] = hid
		payload["cause_unknown"] = ses.CauseUnknown

	case "mitigation_updated":
		mTitle := strings.TrimSpace(req.MitigationTitle)
		if mTitle == "" {
			mTitle = strings.TrimSpace(req.Summary)
		}
		mid := strings.TrimSpace(req.MitigationID)
		if mid == "" && mTitle == "" {
			s.mu.Unlock()
			return Session{}, WarRoomEvent{}, fmt.Errorf("%w: mitigation_id or mitigation_title is required", ErrInvalidInput)
		}
		if mid == "" {
			mid = "mit_" + shortDigest(sid, mTitle, fmt.Sprintf("%d", len(ses.Mitigations)))[:10]
		}
		mStatus := normalizeMitigationStatus(req.MitigationStatus)
		mKind := normalizeMitigationKind(req.MitigationKind)
		owner := strings.TrimSpace(req.MitigationOwner)
		if owner == "" {
			owner = actorID
		}
		found := false
		for i := range ses.Mitigations {
			if ses.Mitigations[i].ItemID == mid {
				if mTitle != "" {
					ses.Mitigations[i].Title = mTitle
				}
				ses.Mitigations[i].Status = mStatus
				if req.MitigationKind != "" {
					ses.Mitigations[i].Kind = mKind
				}
				ses.Mitigations[i].OwnerID = owner
				if req.DeliveryReceiptID != "" {
					ses.Mitigations[i].DeliveryReceiptID = strings.TrimSpace(req.DeliveryReceiptID)
				}
				if req.EvidenceRef != "" {
					ses.Mitigations[i].EvidenceRef = strings.TrimSpace(req.EvidenceRef)
				}
				ses.Mitigations[i].GrantsReadiness = false
				ses.Mitigations[i].UpdatedAt = now
				found = true
				break
			}
		}
		if !found && len(ses.Mitigations) < maxMitigations {
			if mTitle == "" {
				mTitle = "Mitigation " + mid
			}
			ses.Mitigations = append(ses.Mitigations, MitigationItem{
				ItemID:            mid,
				Title:             mTitle,
				Kind:              mKind,
				Status:            mStatus,
				OwnerID:           owner,
				DeliveryReceiptID: strings.TrimSpace(req.DeliveryReceiptID),
				EvidenceRef:       strings.TrimSpace(req.EvidenceRef),
				RoutedVia:         "decapod.governed_mitigation",
				GrantsReadiness:   false,
				UpdatedAt:         now,
			})
		}
		summary = fmt.Sprintf("Mitigation %s marked %s", mid, mStatus)
		payload["mitigation_id"] = mid
		payload["status"] = mStatus

	case "presence_updated":
		st := normalizePresenceStatus(req.PresenceStatus)
		summary = fmt.Sprintf("Participant %s (%s) status=%s", actorID, actorKind, st)
		payload["participant_id"] = actorID
		payload["status"] = st

	case "postmortem_compiled":
		ses.Postmortem = CompilePostmortem(*ses, true)
		summary = fmt.Sprintf("Compiled zero-transcript decapod.postmortem.v1 bundle (digest=%s)", ses.Postmortem.BundleDigestSHA256[:12])
		payload["bundle_digest_sha256"] = ses.Postmortem.BundleDigestSHA256
	}

	ev := s.appendInternalEventLocked(ses, kind, actorID, actorKind, now, summary, &evAnchor, payload)
	ses.Postmortem = CompilePostmortem(*ses, true)

	var subs []chan WarRoomEvent
	for ch := range s.subscribers[sid] {
		subs = append(subs, ch)
	}
	outSes := cloneSession(*ses, false, true, 0)
	s.mu.Unlock()

	for _, ch := range subs {
		select {
		case ch <- ev:
		default:
		}
	}
	return outSes, ev, nil
}

func (s *Store) ListSessions(filter ScopeFilter) SessionsListResponse {
	s.mu.RLock()
	defer s.mu.RUnlock()

	summaries := make([]SessionSummary, 0, len(s.order))
	for _, id := range s.order {
		ses, ok := s.sessions[id]
		if !ok {
			continue
		}
		if !filter.allowsRepo(ses.RepoID, ses.OrgID) {
			continue
		}
		summaries = append(summaries, SessionSummary{
			SessionID:          ses.SessionID,
			Title:              ses.Title,
			Mode:               ses.Mode,
			Severity:           ses.Severity,
			Status:             ses.Status,
			RepoID:             ses.RepoID,
			OrgID:              ses.OrgID,
			Anchor:             ses.Anchor,
			ParticipantsCount:  len(ses.Participants),
			AnnotationsCount:   len(ses.Annotations),
			HypothesesCount:    len(ses.Hypotheses),
			MitigationsCount:   len(ses.Mitigations),
			CauseUnknown:       ses.CauseUnknown,
			AttributionVerdict: ses.AttributionVerdict,
			LatestSeq:          ses.LatestSeq,
			UpdatedAt:          ses.UpdatedAt,
		})
	}
	sort.Slice(summaries, func(i, j int) bool {
		if summaries[i].UpdatedAt != summaries[j].UpdatedAt {
			return summaries[i].UpdatedAt > summaries[j].UpdatedAt
		}
		return summaries[i].SessionID < summaries[j].SessionID
	})

	return SessionsListResponse{
		SchemaVersion:           SessionsListSchemaVersion,
		GeneratedAt:             s.nowUTC(),
		ReadOnly:                filter.RemoteViewReadOnly || !filter.CanMutateLocal,
		RemoteViewReadOnly:      filter.RemoteViewReadOnly,
		CanMutateLocal:          !filter.RemoteViewReadOnly && filter.CanMutateLocal,
		GrantsReadiness:         false,
		BypassesDecapodValidate: false,
		ZeroRepoWrites:          true,
		AuthorityBoundary:       AuthorityBoundary,
		Sessions:                summaries,
	}
}

func (s *Store) GetSession(sessionID string, filter ScopeFilter) (Session, error) {
	sid := strings.TrimSpace(sessionID)
	s.mu.RLock()
	defer s.mu.RUnlock()
	ses, ok := s.sessions[sid]
	if !ok {
		return Session{}, ErrSessionNotFound
	}
	if !filter.allowsRepo(ses.RepoID, ses.OrgID) {
		return Session{}, ErrSessionForbidden
	}
	return cloneSession(*ses, filter.RemoteViewReadOnly, !filter.RemoteViewReadOnly && filter.CanMutateLocal, filter.SinceSeq), nil
}

func (s *Store) Subscribe(sessionID string) (<-chan WarRoomEvent, func(), error) {
	sid := strings.TrimSpace(sessionID)
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.sessions[sid]; !ok {
		return nil, nil, ErrSessionNotFound
	}
	if s.subscribers[sid] == nil {
		s.subscribers[sid] = make(map[chan WarRoomEvent]struct{})
	}
	if len(s.subscribers[sid]) >= maxSubscribersPerSes {
		return nil, nil, fmt.Errorf("%w: subscriber limit reached", ErrInvalidInput)
	}
	ch := make(chan WarRoomEvent, 32)
	s.subscribers[sid][ch] = struct{}{}
	cancel := func() {
		s.mu.Lock()
		if m := s.subscribers[sid]; m != nil {
			delete(m, ch)
		}
		s.mu.Unlock()
	}
	return ch, cancel, nil
}

func CompilePostmortem(ses Session, canQueueLocal bool) PostmortemBundle {
	pinned := make([]WarRoomHypothesis, 0)
	ruledOut := make([]WarRoomHypothesis, 0)
	for _, h := range ses.Hypotheses {
		if h.RuledOut || h.Status == "ruled_out" || h.Status == "retracted" {
			ruledOut = append(ruledOut, h)
		} else {
			pinned = append(pinned, h)
		}
	}

	receiptSet := make(map[string]struct{})
	for _, m := range ses.Mitigations {
		if strings.TrimSpace(m.DeliveryReceiptID) != "" {
			receiptSet[strings.TrimSpace(m.DeliveryReceiptID)] = struct{}{}
		}
	}
	for _, ev := range ses.Timeline {
		if ev.Kind == "delivery_receipt_linked" && ev.Payload != nil {
			if rid, ok := ev.Payload["receipt_id"].(string); ok && strings.TrimSpace(rid) != "" {
				receiptSet[strings.TrimSpace(rid)] = struct{}{}
			}
		}
	}
	receipts := make([]string, 0, len(receiptSet))
	for rid := range receiptSet {
		receipts = append(receipts, rid)
	}
	sort.Strings(receipts)

	claims := make([]RegressionClaimDraft, 0)
	specInvariants := make([]string, 0)
	todos := make([]PostmortemTodoDraft, 0)

	for i, ann := range ses.Annotations {
		if ann.Kind == "assumption_broken" || ann.Kind == "risk_pin" || ann.Kind == "decision" {
			claims = append(claims, RegressionClaimDraft{
				ClaimID:   fmt.Sprintf("claim_pm_%s_%02d", ses.SessionID, i+1),
				Statement: fmt.Sprintf("Prevent recurrence of %s in %s: %s", ann.Kind, nonEmpty(ann.ComponentID, ses.RepoID), ann.Summary),
				Falsifier: fmt.Sprintf("Fails if automated verification or production telemetry reproduces %s at %s.", ann.AnnotationID, nonEmpty(ann.Path, ses.RepoID)),
				Anchor:    ann.Anchor,
			})
			specInvariants = append(specInvariants,
				fmt.Sprintf("[%s @ %s] %s", nonEmpty(ann.ComponentID, ses.RepoID), shortSHA(ann.Anchor.CommitSHA), ann.Summary))
		}
	}
	if len(claims) == 0 {
		claims = append(claims, RegressionClaimDraft{
			ClaimID:   fmt.Sprintf("claim_pm_%s_baseline", ses.SessionID),
			Statement: fmt.Sprintf("Establish corroborated root-cause evidence and proof coverage for %s (%s).", ses.Title, ses.RepoID),
			Falsifier: "Fails if incident causal evidence remains unobserved or candidate proofs fail validation.",
			Anchor:    ses.Anchor,
		})
	}
	if len(specInvariants) == 0 {
		specInvariants = append(specInvariants,
			fmt.Sprintf("Preserve CauseUnknown abstention and exact (%s, %s) proof anchoring until verification succeeds.", ses.RepoID, shortSHA(ses.Anchor.CommitSHA)))
	}

	for _, m := range ses.Mitigations {
		if m.Status == "ruled_out" {
			continue
		}
		prio := "high"
		if ses.Severity == "P2" || ses.Severity == "review" {
			prio = "medium"
		}
		todos = append(todos, PostmortemTodoDraft{
			DraftID:        "pm_todo_" + m.ItemID,
			Title:          fmt.Sprintf("[Postmortem %s] %s", ses.Severity, m.Title),
			Priority:       prio,
			Scope:          nonEmpty(ses.Anchor.ComponentID, ses.RepoID),
			Ref:            fmt.Sprintf("postmortem:%s:%s", ses.SessionID, m.ItemID),
			HandoffPrompt:  fmt.Sprintf("Execute postmortem follow-up %s for %s at %s with fresh Decapod verification evidence.", m.ItemID, ses.RepoID, shortSHA(ses.Anchor.CommitSHA)),
			ZeroTranscript: true,
			CanQueueLocal:  canQueueLocal,
			Anchor:         ses.Anchor,
		})
	}

	bundle := PostmortemBundle{
		SchemaVersion:            PostmortemSchemaVersion,
		CompiledAt:               ses.UpdatedAt,
		SessionID:                ses.SessionID,
		Title:                    ses.Title,
		Mode:                     ses.Mode,
		Severity:                 ses.Severity,
		RepoID:                   ses.RepoID,
		Anchor:                   ses.Anchor,
		ZeroTranscript:           true,
		Blameless:                true,
		ZeroEmployeeSurveillance: true,
		GrantsReadiness:          false,
		BypassesDecapodValidate:  false,
		ZeroRepoWrites:           true,
		AttributionVerdict:       ses.AttributionVerdict,
		CauseUnknown:             ses.CauseUnknown,
		AbstentionReason:         ses.AbstentionReason,
		PinnedHypotheses:         pinned,
		RuledOutHypotheses:       ruledOut,
		Mitigations:              append([]MitigationItem(nil), ses.Mitigations...),
		Annotations:              append([]CommitAnnotation(nil), ses.Annotations...),
		LinkedDeliveryReceipts:   receipts,
		RegressionClaims:         claims,
		SpecInvariants:           specInvariants,
		AmnionTodoDrafts:         todos,
	}

	raw, _ := json.Marshal(struct {
		SchemaVersion string                 `json:"schema_version"`
		SessionID     string                 `json:"session_id"`
		Anchor        sdlc.Anchor            `json:"anchor"`
		Verdict       string                 `json:"verdict"`
		CauseUnknown  bool                   `json:"cause_unknown"`
		Pinned        []WarRoomHypothesis    `json:"pinned"`
		RuledOut      []WarRoomHypothesis    `json:"ruled_out"`
		Mitigations   []MitigationItem       `json:"mitigations"`
		Annotations   []CommitAnnotation     `json:"annotations"`
		Receipts      []string               `json:"receipts"`
		Claims        []RegressionClaimDraft `json:"claims"`
	}{
		SchemaVersion: bundle.SchemaVersion,
		SessionID:     bundle.SessionID,
		Anchor:        bundle.Anchor,
		Verdict:       bundle.AttributionVerdict,
		CauseUnknown:  bundle.CauseUnknown,
		Pinned:        bundle.PinnedHypotheses,
		RuledOut:      bundle.RuledOutHypotheses,
		Mitigations:   bundle.Mitigations,
		Annotations:   bundle.Annotations,
		Receipts:      bundle.LinkedDeliveryReceipts,
		Claims:        bundle.RegressionClaims,
	})
	sum := sha256.Sum256(raw)
	bundle.BundleDigestSHA256 = hex.EncodeToString(sum[:])
	return bundle
}

func (s *Store) putSessionLocked(ses *Session) {
	if _, exists := s.sessions[ses.SessionID]; !exists {
		if len(s.order) >= maxSessions {
			oldest := s.order[0]
			s.order = s.order[1:]
			delete(s.sessions, oldest)
			delete(s.subscribers, oldest)
		}
		s.order = append(s.order, ses.SessionID)
	}
	s.sessions[ses.SessionID] = ses
}

func (s *Store) appendInternalEventLocked(
	ses *Session,
	kind, actorID, actorKind, ts, summary string,
	anchor *sdlc.Anchor,
	payload map[string]any,
) WarRoomEvent {
	ses.LatestSeq++
	ev := WarRoomEvent{
		Seq:           ses.LatestSeq,
		EventID:       fmt.Sprintf("wre_%d_%s", ses.LatestSeq, shortDigest(ses.SessionID, kind, summary, ts)[:8]),
		SchemaVersion: EventSchemaVersion,
		SessionID:     ses.SessionID,
		Kind:          kind,
		ActorID:       actorID,
		ActorKind:     actorKind,
		Timestamp:     ts,
		Summary:       summary,
		Payload:       payload,
	}
	if anchor != nil {
		cp := *anchor
		ev.Anchor = &cp
	}
	if len(ses.Timeline) >= maxEventsPerSession {
		ses.Timeline = append(ses.Timeline[1:], ev)
	} else {
		ses.Timeline = append(ses.Timeline, ev)
	}
	return ev
}

func upsertParticipantLocked(ses *Session, id, name, kind, runtimeFamily, role, status, now string) {
	for i := range ses.Participants {
		if ses.Participants[i].ParticipantID == id {
			ses.Participants[i].Status = status
			ses.Participants[i].LastSeenAt = now
			if name != "" {
				ses.Participants[i].DisplayName = name
			}
			if runtimeFamily != "" {
				ses.Participants[i].RuntimeFamily = runtimeFamily
			}
			return
		}
	}
	if len(ses.Participants) >= maxParticipants {
		return
	}
	ses.Participants = append(ses.Participants, Participant{
		ParticipantID: id,
		DisplayName:   name,
		Kind:          kind,
		RuntimeFamily: runtimeFamily,
		Role:          role,
		Status:        status,
		JoinedAt:      now,
		LastSeenAt:    now,
	})
}

func recomputeAttributionLocked(ses *Session) {
	hasCorroborated := false
	hasContradiction := false
	for _, h := range ses.Hypotheses {
		if h.RuledOut || h.Status == "ruled_out" || h.Status == "retracted" {
			continue
		}
		if len(h.ContradictingEvidence) > 0 {
			hasContradiction = true
		}
		if h.Status == "ranked_hypothesis" && len(h.SupportingEvidence) > 0 && len(h.ContradictingEvidence) == 0 {
			hasCorroborated = true
		}
	}
	if hasCorroborated && !hasContradiction {
		ses.AttributionVerdict = "RankedHypothesis"
		ses.CauseUnknown = false
		ses.AbstentionReason = ""
		return
	}
	ses.AttributionVerdict = "CauseUnknown"
	ses.CauseUnknown = true
	if hasContradiction {
		ses.AbstentionReason = "Active competing hypotheses contain contradicting evidence; abstaining as CauseUnknown."
	} else {
		ses.AbstentionReason = "No uncontradicted hypothesis has sufficient corroborating evidence; abstaining as CauseUnknown."
	}
}

func cloneSession(ses Session, remoteReadOnly, canMutate bool, sinceSeq uint64) Session {
	cp := ses
	cp.ReadOnly = remoteReadOnly || !canMutate
	cp.RemoteViewReadOnly = remoteReadOnly
	cp.CanMutateLocal = !remoteReadOnly && canMutate
	cp.GrantsReadiness = false
	cp.BypassesDecapodValidate = false
	cp.ZeroRepoWrites = true
	cp.SinceSeq = sinceSeq
	cp.Participants = append([]Participant(nil), ses.Participants...)
	cp.Annotations = append([]CommitAnnotation(nil), ses.Annotations...)
	cp.Hypotheses = append([]WarRoomHypothesis(nil), ses.Hypotheses...)
	cp.Mitigations = append([]MitigationItem(nil), ses.Mitigations...)
	if sinceSeq > 0 {
		filtered := make([]WarRoomEvent, 0)
		for _, ev := range ses.Timeline {
			if ev.Seq > sinceSeq {
				filtered = append(filtered, ev)
			}
		}
		cp.Timeline = filtered
	} else {
		cp.Timeline = append([]WarRoomEvent(nil), ses.Timeline...)
	}
	cp.Postmortem = CompilePostmortem(ses, !remoteReadOnly && canMutate)
	return cp
}

func copyStrings(in []string) []string {
	if len(in) == 0 {
		return []string{}
	}
	out := make([]string, len(in))
	copy(out, in)
	return out
}

func shortSHA(sha string) string {
	s := strings.TrimSpace(sha)
	if len(s) > 12 {
		return s[:12]
	}
	if s == "" {
		return "unobserved"
	}
	return s
}

func nonEmpty(v, fallback string) string {
	if strings.TrimSpace(v) != "" {
		return strings.TrimSpace(v)
	}
	return fallback
}
