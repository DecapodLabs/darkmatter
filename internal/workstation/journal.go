package workstation

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/DecapodLabs/darkmatter/internal/terminal"
)

const (
	JournalSchemaVersionV1 = "darkmatter.workspace_journal.v1"
	JournalSchemaVersion   = "darkmatter.workspace_journal.v2"

	PrivacyModeStandard  = "standard"
	PrivacyModePrivate   = "private"
	PrivacyModeIncognito = "incognito"

	TranscriptRetentionNoneDefault  = "none_default"
	TranscriptRetentionOptInBounded = "opt_in_bounded"

	// Canonical post-interruption lifecycle reconciliation states (#120).
	LifecycleReattachedLiveExternal  = "reattached_live_external"
	LifecycleDetachedLive            = "detached_live"
	LifecycleProcessExited           = "process_exited"
	LifecycleUnknown                 = "unknown"
	LifecycleInterrupted             = "interrupted"
	LifecycleKilledAfterReboot       = "killed_after_reboot"
	LifecycleRecoverableGovernedTask = "recoverable_governed_task"
	LifecycleBrowserRestorable       = "restorable_metadata_only"

	maxJournalBytes            = 512 * 1024
	maxJournalTabs             = 16
	maxJournalPanesPerTab      = 4
	maxJournalTerminals        = 32
	maxJournalBrowserTabs      = 32
	maxJournalWorkloads        = 64
	maxJournalSeenEvents       = 64
	maxOptInTranscriptBytesCap = 16 * 1024
	defaultSleepWakeThreshold  = 15 * time.Minute
)

var (
	ErrJournalTemporaryDenied           = errors.New("workspace continuity journal is disabled for temporary or hosted guest sessions")
	ErrJournalScopeMismatch             = errors.New("workspace journal scope identity mismatch")
	ErrJournalPrivateModeDenied         = errors.New("workspace continuity journal persistence is disabled in private or incognito mode")
	ErrJournalInvalidPrivacyMode        = errors.New("invalid workspace privacy mode; expected standard, private, or incognito")
	ErrJournalTranscriptRetentionDenied = errors.New("raw terminal transcript persistence is disabled by default; explicit audited opt-in policy required")
	ErrJournalSecretRejected            = errors.New("workspace journal rejected secret-bearing payload")
	ErrJournalRepoDirStorageDenied      = errors.New("workspace journal storage directory must remain outside Git, Decapod, and Memoria stores")
)

type TranscriptRetentionConfig struct {
	Enabled        bool   `json:"enabled"`
	MaxBytesPerTab int    `json:"max_bytes_per_tab"`
	AuditRef       string `json:"audit_ref"`
}

type JournalScope struct {
	WorkspaceID       string `json:"workspace_id,omitempty"`
	PrincipalID       string `json:"principal_id,omitempty"`
	LocalUserID       string `json:"local_user_id"`
	AccountID         string `json:"account_id"`
	RepoID            string `json:"repo_id,omitempty"`
	CanonicalRepoRoot string `json:"canonical_repo_root"`
	PrivacyMode       string `json:"privacy_mode,omitempty"`
	TemporaryView     bool   `json:"temporary_view,omitempty"`
}

func NormalizePrivacyMode(raw string) (string, bool) {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "", PrivacyModeStandard:
		return PrivacyModeStandard, true
	case PrivacyModePrivate:
		return PrivacyModePrivate, true
	case PrivacyModeIncognito:
		return PrivacyModeIncognito, true
	default:
		return "", false
	}
}

func (s JournalScope) NormalizedPrivacyMode() (string, bool) {
	return NormalizePrivacyMode(s.PrivacyMode)
}

func (s JournalScope) IsPrivateOrIncognito() bool {
	m, ok := s.NormalizedPrivacyMode()
	return ok && (m == PrivacyModePrivate || m == PrivacyModeIncognito)
}

func (s JournalScope) CanonicalPrincipalID() string {
	if p := strings.TrimSpace(s.PrincipalID); p != "" {
		return p
	}
	u := strings.TrimSpace(s.LocalUserID)
	a := strings.TrimSpace(s.AccountID)
	if u == "" && a == "" {
		return ""
	}
	return fmt.Sprintf("local:%s|acct:%s", u, a)
}

func cleanCanonicalRepoRoot(raw string) string {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return ""
	}
	return filepath.Clean(trimmed)
}

func hasUnsafeRepoRoot(raw string) bool {
	if strings.ContainsRune(raw, '\x00') {
		return true
	}
	for _, seg := range strings.Split(filepath.ToSlash(raw), "/") {
		if seg == ".." {
			return true
		}
	}
	return false
}

func (s JournalScope) Valid() bool {
	if s.TemporaryView {
		return false
	}
	if _, ok := s.NormalizedPrivacyMode(); !ok {
		return false
	}
	if s.CanonicalPrincipalID() == "" {
		return false
	}
	root := strings.TrimSpace(s.CanonicalRepoRoot)
	if root == "" || hasUnsafeRepoRoot(root) {
		return false
	}
	return true
}

func lengthPrefixedKey(parts ...string) string {
	var b strings.Builder
	for _, p := range parts {
		fmt.Fprintf(&b, "%d:%s|", len(p), p)
	}
	return b.String()
}

func (s JournalScope) StorageKey() string {
	raw := lengthPrefixedKey(
		"principal="+s.CanonicalPrincipalID(),
		"user="+strings.TrimSpace(s.LocalUserID),
		"acct="+strings.TrimSpace(s.AccountID),
		"repo_root="+cleanCanonicalRepoRoot(s.CanonicalRepoRoot),
	)
	sum := sha256.Sum256([]byte(raw))
	return hex.EncodeToString(sum[:16])
}

func DeriveWorkspaceID(scope JournalScope, repoID string) string {
	if wid := strings.TrimSpace(scope.WorkspaceID); wid != "" {
		return sanitizeSingleLineText(wid, 96)
	}
	raw := lengthPrefixedKey(
		"principal="+scope.CanonicalPrincipalID(),
		"repo_id="+strings.TrimSpace(repoID),
		"repo_root="+cleanCanonicalRepoRoot(scope.CanonicalRepoRoot),
	)
	sum := sha256.Sum256([]byte(raw))
	return "ws_" + hex.EncodeToString(sum[:8])
}

type PersistedPaneMeta struct {
	PaneID            string  `json:"pane_id"`
	SurfaceKind       string  `json:"surface_kind"`
	Title             string  `json:"title"`
	RepoID            string  `json:"repo_id,omitempty"`
	Revision          string  `json:"revision,omitempty"`
	SliceID           string  `json:"slice_id,omitempty"`
	EpochID           string  `json:"epoch_id,omitempty"`
	ScrollTop         float64 `json:"scroll_top,omitempty"`
	TerminalSessionID string  `json:"terminal_session_id,omitempty"`
	BrowserURL        string  `json:"browser_url,omitempty"`
}

type PersistedWorkspaceTab struct {
	TabID        string              `json:"tab_id"`
	Title        string              `json:"title"`
	RepoID       string              `json:"repo_id,omitempty"`
	LayoutMode   string              `json:"layout_mode"`
	SplitRatio   float64             `json:"split_ratio"`
	ActivePaneID string              `json:"active_pane_id,omitempty"`
	Panes        []PersistedPaneMeta `json:"panes"`
}

type PersistedTerminalMeta struct {
	SessionID                      string           `json:"session_id"`
	Title                          string           `json:"title"`
	RepoID                         string           `json:"repo_id"`
	CanonicalCwd                   string           `json:"canonical_cwd"`
	AuthorityProfile               string           `json:"authority_profile"`
	TaskID                         string           `json:"task_id,omitempty"`
	ExternalSession                bool             `json:"external_session,omitempty"`
	ExternalHandle                 string           `json:"external_handle,omitempty"`
	Process                        *ProcessIdentity `json:"process,omitempty"`
	SavedState                     string           `json:"saved_state"`
	ReconciledState                string           `json:"reconciled_state,omitempty"`
	LifecycleStatus                string           `json:"lifecycle_status,omitempty"`
	ReconcileReason                string           `json:"reconcile_reason,omitempty"`
	UIAttached                     bool             `json:"ui_attached"`
	CanReattach                    bool             `json:"can_reattach"`
	ImplicitRerunBlocked           bool             `json:"implicit_rerun_blocked"`
	RequiresManualTaskVerification bool             `json:"requires_manual_task_verification,omitempty"`
	TranscriptStored               bool             `json:"transcript_stored"`
	TranscriptStripped             bool             `json:"transcript_stripped,omitempty"`
	RawTranscript                  string           `json:"raw_transcript,omitempty"`
	Scrollback                     string           `json:"scrollback,omitempty"`
	TranscriptPreview              string           `json:"transcript_preview,omitempty"`
}

type PersistedWorkloadMeta struct {
	WorkloadID                    string           `json:"workload_id"`
	SessionID                     string           `json:"session_id,omitempty"`
	RepoID                        string           `json:"repo_id"`
	TaskID                        string           `json:"task_id,omitempty"`
	AttemptID                     string           `json:"attempt_id,omitempty"`
	Kind                          string           `json:"kind"`
	AuthorityProfile              string           `json:"authority_profile,omitempty"`
	ExternalSession               bool             `json:"external_session,omitempty"`
	Process                       *ProcessIdentity `json:"process,omitempty"`
	SavedState                    string           `json:"saved_state"`
	ReconciledState               string           `json:"reconciled_state,omitempty"`
	LifecycleStatus               string           `json:"lifecycle_status,omitempty"`
	ReconcileReason               string           `json:"reconcile_reason,omitempty"`
	OrphanDetected                bool             `json:"orphan_detected,omitempty"`
	ImplicitRerunBlocked          bool             `json:"implicit_rerun_blocked"`
	GrantsAuthority               bool             `json:"grants_authority"`
	EstablishesVerifiedCompletion bool             `json:"establishes_verified_completion"`
}

type PersistedBrowserTab struct {
	TabID           string `json:"tab_id"`
	Title           string `json:"title"`
	URL             string `json:"url"`
	ReconciledState string `json:"reconciled_state,omitempty"`
	LifecycleStatus string `json:"lifecycle_status,omitempty"`
}

// PinnedBriefingCursor persists only the observation cursor coordinates across restart
// so Return-to-Work briefings anchor cleanly without duplicating event ledgers or granting authority (#139).
type PinnedBriefingCursor struct {
	SinceSeq        *uint64 `json:"since_seq,omitempty"`
	SinceRevision   string  `json:"since_revision,omitempty"`
	BaselineRef     string  `json:"baseline_ref,omitempty"`
	WindowID        string  `json:"window_id,omitempty"`
	PinnedAt        string  `json:"pinned_at,omitempty"`
	GrantsAuthority bool    `json:"grants_authority"`
}

type WorkspaceJournalSnapshot struct {
	SchemaVersion             string                  `json:"schema_version"`
	MigratedFromSchema        string                  `json:"migrated_from_schema,omitempty"`
	WorkspaceID               string                  `json:"workspace_id"`
	PrincipalID               string                  `json:"principal_id"`
	RepoID                    string                  `json:"repo_id"`
	CanonicalRepoRoot         string                  `json:"canonical_repo_root"`
	Revision                  string                  `json:"revision,omitempty"`
	SavedAt                   string                  `json:"saved_at"`
	BootID                    string                  `json:"boot_id"`
	SessionEpoch              uint64                  `json:"session_epoch,omitempty"`
	CheckpointSeq             uint64                  `json:"checkpoint_seq"`
	LastLifecycleSeq          uint64                  `json:"last_lifecycle_seq,omitempty"`
	SeenEventIDs              []string                `json:"seen_event_ids,omitempty"`
	PrivacyMode               string                  `json:"privacy_mode"`
	PersistRawTranscripts     bool                    `json:"persist_raw_transcripts"`
	TranscriptRetentionPolicy string                  `json:"transcript_retention_policy"`
	TranscriptOptInAuditRef   string                  `json:"transcript_opt_in_audit_ref,omitempty"`
	ChecksumSHA256            string                  `json:"checksum_sha256,omitempty"`
	Scope                     JournalScope            `json:"scope"`
	SelectedRepoID            string                  `json:"selected_repo_id"`
	SelectedRevision          string                  `json:"selected_revision,omitempty"`
	LayoutMode                string                  `json:"layout_mode"`
	SplitRatio                float64                 `json:"split_ratio"`
	FocusMode                 bool                    `json:"focus_mode"`
	ActiveTabID               string                  `json:"active_tab_id,omitempty"`
	SearchQuery               string                  `json:"search_query,omitempty"`
	Camera                    map[string]any          `json:"camera,omitempty"`
	Filters                   map[string]any          `json:"filters,omitempty"`
	Panes                     []PersistedWorkspaceTab `json:"panes,omitempty"`
	PinnedBriefingCursor      *PinnedBriefingCursor   `json:"pinned_briefing_cursor,omitempty"`
	Terminals                 []PersistedTerminalMeta `json:"terminals"`
	Workloads                 []PersistedWorkloadMeta `json:"workloads,omitempty"`
	BrowserTabs               []PersistedBrowserTab   `json:"browser_tabs"`
	DroppedBrowserTabs        int                     `json:"dropped_browser_tabs,omitempty"`
	DroppedBrowserTabReasons  []string                `json:"dropped_browser_tab_reasons,omitempty"`
	RejectedSecretFields      []string                `json:"rejected_secret_fields,omitempty"`
	SecretsRejectedCount      int                     `json:"secrets_rejected_count,omitempty"`
	RestoredAfterBoot         bool                    `json:"restored_after_boot,omitempty"`
	ClockJumpDetected         bool                    `json:"clock_jump_detected,omitempty"`
	ClockJumpSeconds          int64                   `json:"clock_jump_seconds,omitempty"`
	ReconcileTrigger          string                  `json:"reconcile_trigger,omitempty"`
	ImplicitRerunBlock        bool                    `json:"implicit_rerun_blocked"`
	Persisted                 bool                    `json:"persisted"`
	RestoreStatus             string                  `json:"restore_status,omitempty"`
	Diagnostics               []string                `json:"diagnostics,omitempty"`
}

type ReconcileOptions struct {
	TerminalManager    *terminal.Manager
	WorkloadReconciler *WorkloadReconciler
	URLPolicy          URLPolicyOptions
	Trigger            string // relaunch | sleep_wake | disconnect_reconnect | manual
	ClockJumpHintMs    int64
}

type JournalLifecycleEvent struct {
	EventID    string `json:"event_id,omitempty"`
	Seq        uint64 `json:"seq"`
	TargetKind string `json:"target_kind"` // terminal | workload | browser
	TargetID   string `json:"target_id"`
	State      string `json:"state"`
	Reason     string `json:"reason,omitempty"`
	BootID     string `json:"boot_id,omitempty"`
	OccurredAt string `json:"occurred_at,omitempty"`
}

type JournalEventResult struct {
	Applied  bool                     `json:"applied"`
	Reason   string                   `json:"reason,omitempty"`
	Snapshot WorkspaceJournalSnapshot `json:"snapshot"`
}

type JournalStore struct {
	mu                  sync.Mutex
	baseDir             string
	bootID              func() string
	now                 func() time.Time
	inspector           ProcessInspector
	urlPolicyOpts       URLPolicyOptions
	transcriptRetention TranscriptRetentionConfig
	redactSecretText    func(string) string
	scanSecretBytes     func([]byte) (bool, string)
	writeFailureHook    func(tmpPath string) error
	sleepWakeThreshold  time.Duration
}

func NewJournalStore(baseDir string) *JournalStore {
	dir := strings.TrimSpace(baseDir)
	if dir == "" {
		if cfg, err := os.UserConfigDir(); err == nil && cfg != "" {
			dir = filepath.Join(cfg, "darkmatter", "workstation-journal")
		} else {
			dir = filepath.Join(os.TempDir(), "darkmatter-workstation-journal")
		}
	}
	return &JournalStore{
		baseDir:            dir,
		bootID:             DetectOSBootID,
		now:                func() time.Time { return time.Now().UTC() },
		inspector:          osProcessInspector{},
		sleepWakeThreshold: defaultSleepWakeThreshold,
	}
}

func (j *JournalStore) BaseDir() string {
	j.mu.Lock()
	defer j.mu.Unlock()
	return j.baseDir
}

func (j *JournalStore) WithBootIDFunc(fn func() string) *JournalStore {
	j.mu.Lock()
	defer j.mu.Unlock()
	if fn != nil {
		j.bootID = fn
	}
	return j
}

func (j *JournalStore) WithNowFunc(fn func() time.Time) *JournalStore {
	j.mu.Lock()
	defer j.mu.Unlock()
	if fn != nil {
		j.now = fn
	}
	return j
}

func (j *JournalStore) WithProcessInspector(pi ProcessInspector) *JournalStore {
	j.mu.Lock()
	defer j.mu.Unlock()
	if pi != nil {
		j.inspector = pi
	}
	return j
}

func (j *JournalStore) WithURLPolicyOptions(opts URLPolicyOptions) *JournalStore {
	j.mu.Lock()
	defer j.mu.Unlock()
	j.urlPolicyOpts = opts
	return j
}

func (j *JournalStore) WithSecretHooks(redact func(string) string, scan func([]byte) (bool, string)) *JournalStore {
	j.mu.Lock()
	defer j.mu.Unlock()
	j.redactSecretText = redact
	j.scanSecretBytes = scan
	return j
}

func (j *JournalStore) WithTranscriptRetentionPolicy(cfg TranscriptRetentionConfig) *JournalStore {
	j.mu.Lock()
	defer j.mu.Unlock()
	if cfg.Enabled && strings.TrimSpace(cfg.AuditRef) != "" {
		maxBytes := cfg.MaxBytesPerTab
		if maxBytes <= 0 || maxBytes > maxOptInTranscriptBytesCap {
			maxBytes = maxOptInTranscriptBytesCap
		}
		j.transcriptRetention = TranscriptRetentionConfig{
			Enabled:        true,
			MaxBytesPerTab: maxBytes,
			AuditRef:       sanitizeSingleLineText(cfg.AuditRef, 128),
		}
	} else {
		j.transcriptRetention = TranscriptRetentionConfig{}
	}
	return j
}

func (j *JournalStore) WithWriteFailureHook(fn func(tmpPath string) error) *JournalStore {
	j.mu.Lock()
	defer j.mu.Unlock()
	j.writeFailureHook = fn
	return j
}

func (j *JournalStore) filePath(scope JournalScope) string {
	return filepath.Join(j.baseDir, scope.StorageKey()+".json")
}

func isForbiddenJournalStorageDir(dir string) bool {
	clean := filepath.ToSlash(filepath.Clean(strings.TrimSpace(dir)))
	base := filepath.Base(clean)
	if base == ".git" || base == ".decapod" {
		return true
	}
	for _, marker := range []string{"/.git/", "/.decapod/data", "/.decapod/memoria", "/.decapod/managed"} {
		if strings.Contains(clean, marker) {
			return true
		}
	}
	return false
}

func (j *JournalStore) redactText(raw string) string {
	cleaned := defaultJournalRedactText(raw)
	j.mu.Lock()
	fn := j.redactSecretText
	j.mu.Unlock()
	if fn != nil {
		cleaned = fn(cleaned)
	}
	return cleaned
}

func (j *JournalStore) scanSecrets(data []byte) (bool, string) {
	if blocked, reason := defaultJournalScanSecretBytes(data); blocked {
		return true, reason
	}
	j.mu.Lock()
	fn := j.scanSecretBytes
	j.mu.Unlock()
	if fn != nil {
		return fn(data)
	}
	return false, ""
}

func (j *JournalStore) currentNow() time.Time {
	j.mu.Lock()
	fn := j.now
	j.mu.Unlock()
	if fn != nil {
		return fn().UTC()
	}
	return time.Now().UTC()
}

func (j *JournalStore) currentInspector() ProcessInspector {
	j.mu.Lock()
	pi := j.inspector
	j.mu.Unlock()
	if pi != nil {
		return pi
	}
	return osProcessInspector{}
}

func (j *JournalStore) currentURLPolicy() URLPolicyOptions {
	j.mu.Lock()
	opts := j.urlPolicyOpts
	j.mu.Unlock()
	return opts
}

func (j *JournalStore) currentTranscriptPolicy() TranscriptRetentionConfig {
	j.mu.Lock()
	cfg := j.transcriptRetention
	j.mu.Unlock()
	return cfg
}

// Save atomically persists a sanitized, versioned local workspace checkpoint (#120).
// Enforces private/incognito zero-write isolation, temporary-view denial, canonical
// repo/principal identity binding, default zero raw terminal transcript persistence,
// secret redaction + zero-secret verification, URL policy enforcement, SHA-256
// integrity checksum, and atomic temp -> fsync -> rename 0600 checkpoint durability.
func (j *JournalStore) Save(snap WorkspaceJournalSnapshot) (WorkspaceJournalSnapshot, error) {
	if snap.Scope.TemporaryView {
		return WorkspaceJournalSnapshot{}, ErrJournalTemporaryDenied
	}

	// Resolve and validate privacy mode from both top-level and scope (strictest wins).
	scopeMode, okScope := NormalizePrivacyMode(snap.Scope.PrivacyMode)
	topMode, okTop := NormalizePrivacyMode(snap.PrivacyMode)
	if !okScope || !okTop {
		return WorkspaceJournalSnapshot{}, ErrJournalInvalidPrivacyMode
	}
	effectiveMode := PrivacyModeStandard
	if scopeMode == PrivacyModeIncognito || topMode == PrivacyModeIncognito {
		effectiveMode = PrivacyModeIncognito
	} else if scopeMode == PrivacyModePrivate || topMode == PrivacyModePrivate {
		effectiveMode = PrivacyModePrivate
	}
	if effectiveMode == PrivacyModePrivate || effectiveMode == PrivacyModeIncognito {
		// Guaranteed zero bytes written to disk in private/incognito mode (#120).
		return WorkspaceJournalSnapshot{}, ErrJournalPrivateModeDenied
	}

	if !snap.Scope.Valid() {
		return WorkspaceJournalSnapshot{}, ErrJournalScopeMismatch
	}
	if isForbiddenJournalStorageDir(j.BaseDir()) {
		return WorkspaceJournalSnapshot{}, ErrJournalRepoDirStorageDenied
	}

	// Enforce explicit repo identity consistency (never cross-contaminate repos with same basename).
	repoID := strings.TrimSpace(snap.RepoID)
	selRepoID := strings.TrimSpace(snap.SelectedRepoID)
	scopeRepoID := strings.TrimSpace(snap.Scope.RepoID)
	if repoID == "" {
		repoID = selRepoID
	}
	if repoID == "" {
		repoID = scopeRepoID
	}
	if selRepoID != "" && repoID != "" && selRepoID != repoID {
		return WorkspaceJournalSnapshot{}, fmt.Errorf("%w: repo_id %q disagrees with selected_repo_id %q", ErrJournalScopeMismatch, repoID, selRepoID)
	}
	if scopeRepoID != "" && repoID != "" && scopeRepoID != repoID {
		return WorkspaceJournalSnapshot{}, fmt.Errorf("%w: scope.repo_id %q disagrees with repo_id %q", ErrJournalScopeMismatch, scopeRepoID, repoID)
	}
	if selRepoID == "" {
		selRepoID = repoID
	}

	// Enforce default zero raw terminal transcript persistence unless explicit bounded audited opt-in is configured.
	retPolicy := j.currentTranscriptPolicy()
	if snap.PersistRawTranscripts && !retPolicy.Enabled {
		return WorkspaceJournalSnapshot{}, ErrJournalTranscriptRetentionDenied
	}
	if strings.EqualFold(strings.TrimSpace(snap.TranscriptRetentionPolicy), TranscriptRetentionOptInBounded) && !retPolicy.Enabled {
		return WorkspaceJournalSnapshot{}, ErrJournalTranscriptRetentionDenied
	}

	canonRoot := cleanCanonicalRepoRoot(snap.Scope.CanonicalRepoRoot)
	normScope := JournalScope{
		WorkspaceID:       strings.TrimSpace(snap.Scope.WorkspaceID),
		PrincipalID:       snap.Scope.CanonicalPrincipalID(),
		LocalUserID:       strings.TrimSpace(snap.Scope.LocalUserID),
		AccountID:         strings.TrimSpace(snap.Scope.AccountID),
		RepoID:            repoID,
		CanonicalRepoRoot: canonRoot,
		PrivacyMode:       PrivacyModeStandard,
		TemporaryView:     false,
	}
	workspaceID := strings.TrimSpace(snap.WorkspaceID)
	if workspaceID == "" {
		workspaceID = DeriveWorkspaceID(normScope, repoID)
	} else {
		workspaceID = sanitizeSingleLineText(workspaceID, 96)
	}
	normScope.WorkspaceID = workspaceID

	revision := strings.TrimSpace(snap.Revision)
	if revision == "" {
		revision = strings.TrimSpace(snap.SelectedRevision)
	}
	revision = sanitizeSingleLineText(j.redactText(revision), 128)

	urlOpts := j.currentURLPolicy()

	var rejectedSecretFields []string
	rejectedSet := make(map[string]struct{})
	addRejectedField := func(name string) {
		k := strings.ToLower(strings.TrimSpace(name))
		if k == "" {
			return
		}
		if _, exists := rejectedSet[k]; !exists {
			rejectedSet[k] = struct{}{}
			rejectedSecretFields = append(rejectedSecretFields, k)
		}
	}

	cleanCamera, camRej := j.sanitizeArbitraryMap(snap.Camera, "camera")
	for _, f := range camRej {
		addRejectedField(f)
	}
	cleanFilters, fltRej := j.sanitizeArbitraryMap(snap.Filters, "filters")
	for _, f := range fltRej {
		addRejectedField(f)
	}

	cleanSearch := sanitizeSingleLineText(j.redactText(snap.SearchQuery), 256)
	if cleanSearch != strings.TrimSpace(snap.SearchQuery) && containsSecretLikeContent(snap.SearchQuery) {
		addRejectedField("search_query")
	}

	// Sanitize panes/tabs layout metadata.
	cleanPanes := sanitizePersistedTabs(snap.Panes, urlOpts, j.redactText)

	// Sanitize terminal metadata (zero raw terminal transcript persistence by default).
	sanitizedTerms := make([]PersistedTerminalMeta, 0, minInt(len(snap.Terminals), maxJournalTerminals))
	for _, t := range snap.Terminals {
		if len(sanitizedTerms) >= maxJournalTerminals {
			break
		}
		sid := sanitizeSingleLineText(t.SessionID, 96)
		if sid == "" {
			continue
		}
		rawInputTranscript := t.TranscriptPreview
		if strings.TrimSpace(rawInputTranscript) == "" {
			rawInputTranscript = t.RawTranscript
		}
		if strings.TrimSpace(rawInputTranscript) == "" {
			rawInputTranscript = t.Scrollback
		}
		hadRawTranscript := strings.TrimSpace(rawInputTranscript) != ""
		t.SessionID = sid
		t.Title = sanitizeSingleLineText(j.redactText(t.Title), 128)
		t.RepoID = sanitizeSingleLineText(t.RepoID, 128)
		if t.RepoID == "" {
			t.RepoID = repoID
		}
		t.CanonicalCwd = cleanCanonicalRepoRoot(t.CanonicalCwd)
		if hasUnsafeRepoRoot(t.CanonicalCwd) {
			t.CanonicalCwd = canonRoot
		}
		t.AuthorityProfile = sanitizeSingleLineText(t.AuthorityProfile, 64)
		t.TaskID = sanitizeSingleLineText(t.TaskID, 96)
		t.ExternalHandle = sanitizeSingleLineText(j.redactText(t.ExternalHandle), 128)
		t.SavedState = sanitizeSingleLineText(t.SavedState, 48)
		t.ReconciledState = ""
		t.LifecycleStatus = ""
		t.ReconcileReason = ""
		t.UIAttached = false
		t.CanReattach = false
		t.ImplicitRerunBlocked = true
		t.RawTranscript = ""
		t.Scrollback = ""
		if retPolicy.Enabled && snap.PersistRawTranscripts {
			redactedPreview := j.redactText(rawInputTranscript)
			if len(redactedPreview) > retPolicy.MaxBytesPerTab {
				redactedPreview = redactedPreview[len(redactedPreview)-retPolicy.MaxBytesPerTab:]
			}
			t.TranscriptPreview = redactedPreview
			t.TranscriptStored = len(redactedPreview) > 0
			t.TranscriptStripped = false
		} else {
			t.TranscriptPreview = ""
			t.TranscriptStored = false
			t.TranscriptStripped = hadRawTranscript
		}
		if t.Process != nil {
			p := *t.Process
			p.CommandHint = sanitizeSingleLineText(j.redactText(p.CommandHint), 64)
			p.StartTime = sanitizeSingleLineText(p.StartTime, 64)
			p.BootID = sanitizeSingleLineText(p.BootID, 96)
			t.Process = &p
		}
		sanitizedTerms = append(sanitizedTerms, t)
	}

	// Sanitize governed agent workload metadata (observation-only, never authority).
	sanitizedWorkloads := make([]PersistedWorkloadMeta, 0, minInt(len(snap.Workloads), maxJournalWorkloads))
	for _, wl := range snap.Workloads {
		if len(sanitizedWorkloads) >= maxJournalWorkloads {
			break
		}
		wid := sanitizeSingleLineText(wl.WorkloadID, 96)
		if wid == "" {
			continue
		}
		wl.WorkloadID = wid
		wl.SessionID = sanitizeSingleLineText(wl.SessionID, 96)
		wl.RepoID = sanitizeSingleLineText(wl.RepoID, 128)
		if wl.RepoID == "" {
			wl.RepoID = repoID
		}
		wl.TaskID = sanitizeSingleLineText(wl.TaskID, 96)
		wl.AttemptID = sanitizeSingleLineText(wl.AttemptID, 64)
		wl.Kind = sanitizeSingleLineText(wl.Kind, 48)
		wl.AuthorityProfile = sanitizeSingleLineText(wl.AuthorityProfile, 64)
		wl.SavedState = sanitizeSingleLineText(wl.SavedState, 48)
		wl.ReconciledState = ""
		wl.LifecycleStatus = ""
		wl.ReconcileReason = ""
		wl.ImplicitRerunBlocked = true
		wl.GrantsAuthority = false
		wl.EstablishesVerifiedCompletion = false
		if wl.Process != nil {
			p := *wl.Process
			p.CommandHint = sanitizeSingleLineText(j.redactText(p.CommandHint), 64)
			p.StartTime = sanitizeSingleLineText(p.StartTime, 64)
			p.BootID = sanitizeSingleLineText(p.BootID, 96)
			wl.Process = &p
		}
		sanitizedWorkloads = append(sanitizedWorkloads, wl)
	}

	// Sanitize browser tabs through #121 URL policy (https-only, no private/SSRF/loopback/auth-handoff, query/fragment stripped).
	sanitizedTabs, droppedTabs, droppedReasons := sanitizeBrowserTabList(snap.BrowserTabs, urlOpts, j.redactText)

	sort.Strings(rejectedSecretFields)

	clean := WorkspaceJournalSnapshot{
		SchemaVersion:             JournalSchemaVersion,
		WorkspaceID:               workspaceID,
		PrincipalID:               normScope.PrincipalID,
		RepoID:                    repoID,
		CanonicalRepoRoot:         canonRoot,
		Revision:                  revision,
		SavedAt:                   j.currentNow().Format(time.RFC3339),
		BootID:                    j.currentBootID(),
		SessionEpoch:              snap.SessionEpoch,
		CheckpointSeq:             snap.CheckpointSeq,
		LastLifecycleSeq:          snap.LastLifecycleSeq,
		SeenEventIDs:              clampSeenEventIDs(snap.SeenEventIDs),
		PrivacyMode:               PrivacyModeStandard,
		PersistRawTranscripts:     retPolicy.Enabled && snap.PersistRawTranscripts,
		TranscriptRetentionPolicy: TranscriptRetentionNoneDefault,
		Scope:                     normScope,
		SelectedRepoID:            selRepoID,
		SelectedRevision:          revision,
		LayoutMode:                sanitizeLayoutMode(snap.LayoutMode),
		SplitRatio:                clampSplitRatio(snap.SplitRatio),
		FocusMode:                 snap.FocusMode,
		ActiveTabID:               sanitizeSingleLineText(snap.ActiveTabID, 96),
		SearchQuery:               cleanSearch,
		Camera:                    cleanCamera,
		Filters:                   cleanFilters,
		Panes:                     cleanPanes,
		PinnedBriefingCursor:      sanitizePinnedBriefingCursor(snap.PinnedBriefingCursor),
		Terminals:                 sanitizedTerms,
		Workloads:                 sanitizedWorkloads,
		BrowserTabs:               sanitizedTabs,
		DroppedBrowserTabs:        droppedTabs,
		DroppedBrowserTabReasons:  droppedReasons,
		RejectedSecretFields:      rejectedSecretFields,
		SecretsRejectedCount:      len(rejectedSecretFields),
		ImplicitRerunBlock:        true,
		Persisted:                 true,
		RestoreStatus:             "saved",
	}
	if clean.PersistRawTranscripts {
		clean.TranscriptRetentionPolicy = TranscriptRetentionOptInBounded
		clean.TranscriptOptInAuditRef = retPolicy.AuditRef
	}

	j.mu.Lock()
	defer j.mu.Unlock()

	target := j.filePath(clean.Scope)
	if clean.CheckpointSeq == 0 {
		if prevSeq := readExistingCheckpointSeq(target); prevSeq > 0 {
			clean.CheckpointSeq = prevSeq + 1
		} else {
			clean.CheckpointSeq = 1
		}
	}

	// Normalize JSON value types before computing checksum so read-back checksum is bit-for-bit identical.
	clean.Camera = normalizeJSONMap(clean.Camera)
	clean.Filters = normalizeJSONMap(clean.Filters)
	clean.ChecksumSHA256 = computeJournalChecksum(clean)

	data, err := json.MarshalIndent(clean, "", "  ")
	if err != nil {
		return WorkspaceJournalSnapshot{}, err
	}
	if len(data) > maxJournalBytes {
		return WorkspaceJournalSnapshot{}, errors.New("workspace journal exceeds 512 KiB safety cap")
	}

	// Final fail-closed ZeroSecretGate scan before touching disk (#120/#121).
	if blocked, reason := j.scanSecretsLocked(data); blocked {
		return WorkspaceJournalSnapshot{}, fmt.Errorf("%w: %s", ErrJournalSecretRejected, reason)
	}

	if err := os.MkdirAll(j.baseDir, 0o700); err != nil {
		return WorkspaceJournalSnapshot{}, err
	}
	tmp, err := os.CreateTemp(j.baseDir, ".journal-*.tmp")
	if err != nil {
		return WorkspaceJournalSnapshot{}, err
	}
	tmpName := tmp.Name()
	cleanupTmp := true
	defer func() {
		if cleanupTmp {
			_ = os.Remove(tmpName)
		}
	}()

	if err := tmp.Chmod(0o600); err != nil {
		_ = tmp.Close()
		return WorkspaceJournalSnapshot{}, err
	}
	if _, err := tmp.Write(data); err != nil {
		_ = tmp.Close()
		return WorkspaceJournalSnapshot{}, err
	}
	if err := tmp.Sync(); err != nil {
		_ = tmp.Close()
		return WorkspaceJournalSnapshot{}, err
	}
	if err := tmp.Close(); err != nil {
		return WorkspaceJournalSnapshot{}, err
	}
	if j.writeFailureHook != nil {
		if hookErr := j.writeFailureHook(tmpName); hookErr != nil {
			// Intentionally leave or clean based on hook; caller simulates crash mid-save before rename.
			cleanupTmp = false
			return WorkspaceJournalSnapshot{}, hookErr
		}
	}
	if err := os.Rename(tmpName, target); err != nil {
		return WorkspaceJournalSnapshot{}, err
	}
	cleanupTmp = false
	syncParentDir(j.baseDir)
	return clean, nil
}

func (j *JournalStore) scanSecretsLocked(data []byte) (bool, string) {
	if blocked, reason := defaultJournalScanSecretBytes(data); blocked {
		return true, reason
	}
	if j.scanSecretBytes != nil {
		return j.scanSecretBytes(data)
	}
	return false, ""
}

// LoadAndReconcile restores a scoped workspace snapshot and truthfully reconciles
// every terminal/agent/browser surface against live PTYs, OS process identity,
// and the current OS boot ID (#120). Never emits synthetic "running" status.
func (j *JournalStore) LoadAndReconcile(scope JournalScope, termMgr *terminal.Manager) (WorkspaceJournalSnapshot, string, error) {
	return j.LoadAndReconcileWithOptions(scope, ReconcileOptions{
		TerminalManager: termMgr,
		URLPolicy:       j.currentURLPolicy(),
		Trigger:         "relaunch",
	})
}

func (j *JournalStore) LoadAndReconcileWithOptions(scope JournalScope, opts ReconcileOptions) (WorkspaceJournalSnapshot, string, error) {
	if scope.TemporaryView {
		return WorkspaceJournalSnapshot{}, "temporary_denied", ErrJournalTemporaryDenied
	}
	mode, okMode := scope.NormalizedPrivacyMode()
	if !okMode {
		return WorkspaceJournalSnapshot{}, "invalid_privacy_mode", ErrJournalInvalidPrivacyMode
	}
	if mode == PrivacyModePrivate || mode == PrivacyModeIncognito {
		// Private/incognito sessions NEVER read or restore persisted metadata from disk (#120).
		return emptyEphemeralSnapshot(scope, mode, "private_mode_ephemeral", "private_or_incognito_persistence_disabled"), "private_mode_ephemeral", nil
	}
	if !scope.Valid() {
		return WorkspaceJournalSnapshot{}, "invalid_scope", ErrJournalScopeMismatch
	}

	normScope := scope
	normScope.CanonicalRepoRoot = cleanCanonicalRepoRoot(scope.CanonicalRepoRoot)
	normScope.PrincipalID = scope.CanonicalPrincipalID()
	normScope.PrivacyMode = PrivacyModeStandard

	j.mu.Lock()
	filePath := j.filePath(normScope)
	fi, statErr := os.Stat(filePath)
	var raw []byte
	var err error
	if statErr == nil {
		if fi.Size() > maxJournalBytes {
			j.mu.Unlock()
			return emptyRecoveredSnapshot(normScope, "corrupted_recovered_clean", "journal_file_exceeds_safety_cap"), "corrupted", nil
		}
		raw, err = os.ReadFile(filePath)
	} else {
		err = statErr
	}
	j.mu.Unlock()
	if err != nil {
		if os.IsNotExist(err) {
			return emptyRecoveredSnapshot(normScope, "empty", ""), "empty", nil
		}
		return WorkspaceJournalSnapshot{}, "unreadable", err
	}

	var rawMap map[string]any
	if err := json.Unmarshal(raw, &rawMap); err != nil {
		return emptyRecoveredSnapshot(normScope, "corrupted_recovered_clean", "corrupted_json_recovered_clean"), "corrupted", nil
	}

	var snap WorkspaceJournalSnapshot
	if err := json.Unmarshal(raw, &snap); err != nil {
		return emptyRecoveredSnapshot(normScope, "corrupted_recovered_clean", "corrupted_json_recovered_clean"), "corrupted", nil
	}

	var diagnostics []string
	migratedFromV1 := false

	switch snap.SchemaVersion {
	case JournalSchemaVersion:
		expected := computeJournalChecksum(snap)
		if snap.ChecksumSHA256 == "" || snap.ChecksumSHA256 != expected {
			return emptyRecoveredSnapshot(normScope, "checksum_mismatch_recovered_clean", "sha256_integrity_check_failed"), "checksum_mismatch", nil
		}
	case JournalSchemaVersionV1:
		// Deterministic legacy v1 -> v2 schema migration with full re-validation (#120).
		migratedFromV1 = true
		snap.MigratedFromSchema = JournalSchemaVersionV1
		snap.SchemaVersion = JournalSchemaVersion
		if snap.PrincipalID == "" {
			snap.PrincipalID = snap.Scope.CanonicalPrincipalID()
		}
		if snap.Scope.PrincipalID == "" {
			snap.Scope.PrincipalID = snap.PrincipalID
		}
		if snap.CanonicalRepoRoot == "" {
			snap.CanonicalRepoRoot = cleanCanonicalRepoRoot(snap.Scope.CanonicalRepoRoot)
		}
		if snap.RepoID == "" {
			snap.RepoID = strings.TrimSpace(snap.SelectedRepoID)
		}
		if snap.Revision == "" {
			snap.Revision = strings.TrimSpace(snap.SelectedRevision)
		}
		if snap.WorkspaceID == "" {
			snap.WorkspaceID = DeriveWorkspaceID(snap.Scope, snap.RepoID)
		}
		snap.PrivacyMode = PrivacyModeStandard
		snap.PersistRawTranscripts = false
		snap.TranscriptRetentionPolicy = TranscriptRetentionNoneDefault
		diagnostics = append(diagnostics, "migrated_from_schema:darkmatter.workspace_journal.v1")
	default:
		return emptyRecoveredSnapshot(
			normScope,
			"schema_unsupported_reset",
			fmt.Sprintf("unsupported_schema_version:%s", sanitizeSingleLineText(snap.SchemaVersion, 64)),
		), "schema_unsupported", nil
	}

	// Enforce exact canonical identity match (principal + local_user + account + canonical_repo_root + repo_id).
	snapCanonRoot := cleanCanonicalRepoRoot(snap.Scope.CanonicalRepoRoot)
	snapPrincipal := snap.Scope.CanonicalPrincipalID()
	if snapPrincipal == "" {
		snapPrincipal = strings.TrimSpace(snap.PrincipalID)
	}
	if snap.Scope.LocalUserID != normScope.LocalUserID ||
		snap.Scope.AccountID != normScope.AccountID ||
		snapPrincipal != normScope.PrincipalID ||
		snapCanonRoot != normScope.CanonicalRepoRoot {
		return WorkspaceJournalSnapshot{}, "scope_mismatch", ErrJournalScopeMismatch
	}
	if reqRepo := strings.TrimSpace(normScope.RepoID); reqRepo != "" {
		savedRepo := strings.TrimSpace(snap.RepoID)
		if savedRepo == "" {
			savedRepo = strings.TrimSpace(snap.SelectedRepoID)
		}
		if savedRepo != "" && savedRepo != reqRepo {
			return WorkspaceJournalSnapshot{}, "scope_mismatch", fmt.Errorf("%w: repo_id mismatch %q vs %q", ErrJournalScopeMismatch, savedRepo, reqRepo)
		}
	}

	// Reject any secret-bearing fields present on disk (e.g. legacy v1 or unexpected top-level secret fields).
	var rejectedSecrets []string
	rejectedSet := make(map[string]struct{})
	addRejected := func(k string) {
		low := strings.ToLower(strings.TrimSpace(k))
		if low == "" {
			return
		}
		if _, exists := rejectedSet[low]; !exists {
			rejectedSet[low] = struct{}{}
			rejectedSecrets = append(rejectedSecrets, low)
		}
	}
	for _, existing := range snap.RejectedSecretFields {
		addRejected(existing)
	}
	for k := range rawMap {
		if isForbiddenSecretKey(k) {
			addRejected(k)
		}
	}
	cleanCam, camRej := j.sanitizeArbitraryMap(snap.Camera, "camera")
	snap.Camera = cleanCam
	for _, f := range camRej {
		addRejected(f)
	}
	cleanFlt, fltRej := j.sanitizeArbitraryMap(snap.Filters, "filters")
	snap.Filters = cleanFlt
	for _, f := range fltRej {
		addRejected(f)
	}
	if containsSecretLikeContent(snap.SearchQuery) {
		addRejected("search_query")
	}
	snap.SearchQuery = sanitizeSingleLineText(j.redactText(snap.SearchQuery), 256)

	// Re-evaluate browser tabs and panes through #121 URL policy on restore (defense-in-depth).
	urlOpts := opts.URLPolicy
	if urlOpts.DarkmatterLoopbackPort == 0 && len(urlOpts.AllowedLocalPreviewPorts) == 0 {
		urlOpts = j.currentURLPolicy()
	}
	snap.Panes = sanitizePersistedTabs(snap.Panes, urlOpts, j.redactText)
	restoredTabs, droppedNow, droppedReasonsNow := sanitizeBrowserTabList(snap.BrowserTabs, urlOpts, j.redactText)
	for i := range restoredTabs {
		restoredTabs[i].ReconciledState = LifecycleBrowserRestorable
		restoredTabs[i].LifecycleStatus = LifecycleBrowserRestorable
	}
	snap.BrowserTabs = restoredTabs
	if droppedNow > 0 {
		snap.DroppedBrowserTabs += droppedNow
		snap.DroppedBrowserTabReasons = appendUniqueStrings(snap.DroppedBrowserTabReasons, droppedReasonsNow...)
		diagnostics = append(diagnostics, fmt.Sprintf("dropped_disallowed_browser_tabs:%d", droppedNow))
	}

	// Detect OS reboot (boot_id mismatch) and sleep/wake clock jumps.
	now := j.currentNow()
	nowBoot := j.currentBootID()
	rebooted := snap.BootID != "" && nowBoot != "" && snap.BootID != nowBoot
	snap.RestoredAfterBoot = rebooted
	snap.ImplicitRerunBlock = true
	snap.Persisted = true
	snap.PrivacyMode = PrivacyModeStandard

	trigger := strings.TrimSpace(opts.Trigger)
	if trigger == "" {
		trigger = "relaunch"
	}
	snap.ReconcileTrigger = trigger

	var clockJumpSec int64
	if opts.ClockJumpHintMs > 0 {
		clockJumpSec = opts.ClockJumpHintMs / 1000
	}
	if savedT, parseErr := time.Parse(time.RFC3339, snap.SavedAt); parseErr == nil {
		if gap := now.Sub(savedT); gap >= j.sleepWakeThreshold {
			gapSec := int64(gap.Seconds())
			if gapSec > clockJumpSec {
				clockJumpSec = gapSec
			}
		}
	}
	if !rebooted && (clockJumpSec > 0 || trigger == "sleep_wake") {
		snap.ClockJumpDetected = true
		snap.ClockJumpSeconds = clockJumpSec
		diagnostics = append(diagnostics, fmt.Sprintf("sleep_wake_reconciled:%ds", clockJumpSec))
	}

	inspector := j.currentInspector()
	retPolicy := j.currentTranscriptPolicy()
	if !retPolicy.Enabled {
		snap.PersistRawTranscripts = false
		snap.TranscriptRetentionPolicy = TranscriptRetentionNoneDefault
		snap.TranscriptOptInAuditRef = ""
	}

	// Truthfully reconcile terminal tabs (NEVER emit synthetic "running", NEVER implicitly re-execute).
	reconciledTerms := make([]PersistedTerminalMeta, 0, len(snap.Terminals))
	for _, tm := range snap.Terminals {
		if strings.TrimSpace(tm.RawTranscript) != "" || strings.TrimSpace(tm.Scrollback) != "" {
			tm.TranscriptStripped = true
			addRejected("terminal.raw_transcript")
		}
		tm.RawTranscript = ""
		tm.Scrollback = ""
		if !retPolicy.Enabled || !snap.PersistRawTranscripts {
			tm.TranscriptPreview = ""
			tm.TranscriptStored = false
		} else {
			tm.TranscriptPreview = j.redactText(tm.TranscriptPreview)
		}
		tm.Title = sanitizeSingleLineText(j.redactText(tm.Title), 128)
		tm.ExternalHandle = sanitizeSingleLineText(j.redactText(tm.ExternalHandle), 128)
		tm.ImplicitRerunBlocked = true
		tm.UIAttached = false
		tm.CanReattach = false
		tm.RequiresManualTaskVerification = false

		reconcileTerminalMeta(&tm, rebooted, snap.ClockJumpDetected, opts.TerminalManager, inspector)
		reconciledTerms = append(reconciledTerms, tm)
	}
	snap.Terminals = reconciledTerms

	// Truthfully reconcile governed agent workloads (NEVER emit synthetic "running", NEVER grant authority).
	reconciledWorkloads := make([]PersistedWorkloadMeta, 0, len(snap.Workloads))
	for _, wl := range snap.Workloads {
		wl.ImplicitRerunBlocked = true
		wl.GrantsAuthority = false
		wl.EstablishesVerifiedCompletion = false
		reconcilePersistedWorkloadMeta(&wl, rebooted, opts.WorkloadReconciler, opts.TerminalManager, inspector)
		reconciledWorkloads = append(reconciledWorkloads, wl)
	}
	snap.Workloads = reconciledWorkloads

	sort.Strings(rejectedSecrets)
	snap.RejectedSecretFields = rejectedSecrets
	snap.SecretsRejectedCount = len(rejectedSecrets)
	if len(rejectedSecrets) > 0 {
		diagnostics = append(diagnostics, fmt.Sprintf("rejected_secret_fields:%d", len(rejectedSecrets)))
	}

	snap.PinnedBriefingCursor = sanitizePinnedBriefingCursor(snap.PinnedBriefingCursor)
	snap.Diagnostics = appendUniqueStrings(snap.Diagnostics, diagnostics...)
	if migratedFromV1 {
		snap.RestoreStatus = "restored_migrated_v1"
	} else {
		snap.RestoreStatus = "restored"
	}
	if checkBytes, mErr := json.Marshal(snap); mErr == nil {
		if blocked, reason := j.scanSecrets(checkBytes); blocked {
			return emptyRecoveredSnapshot(normScope, "secret_rejected_recovered_clean", "secret_rejected_on_restore:"+reason), "secret_rejected", fmt.Errorf("%w: %s", ErrJournalSecretRejected, reason)
		}
	}
	return snap, "restored", nil
}

func reconcileTerminalMeta(
	tm *PersistedTerminalMeta,
	rebooted bool,
	clockJump bool,
	termMgr *terminal.Manager,
	inspector ProcessInspector,
) {
	// 1. OS reboot always invalidates prior processes: NEVER claim running, NEVER signal PIDs.
	if rebooted {
		if tm.SavedState == terminal.StateExited || tm.SavedState == terminal.StateTerminated || tm.SavedState == LifecycleProcessExited {
			tm.ReconciledState = LifecycleProcessExited
			tm.LifecycleStatus = LifecycleProcessExited
			tm.ReconcileReason = "previously_ended_before_reboot"
			return
		}
		tm.ReconciledState = LifecycleKilledAfterReboot
		tm.LifecycleStatus = LifecycleKilledAfterReboot
		tm.ReconcileReason = "os_boot_id_changed_no_implicit_rerun"
		if tm.TaskID != "" && tm.AuthorityProfile == terminal.AuthorityManagedAgentExecution {
			tm.RequiresManualTaskVerification = true
		}
		return
	}

	// 2. Check live in-process PTY handle in terminal.Manager.
	if termMgr != nil {
		if live, ok := termMgr.Get(tm.SessionID); ok {
			info := live.Info(false)
			if info.State == terminal.StateRunning {
				tm.CanReattach = true
				tm.UIAttached = info.Subscribers > 0
				if tm.ExternalSession {
					tm.ReconciledState = LifecycleReattachedLiveExternal
					tm.LifecycleStatus = LifecycleReattachedLiveExternal
					tm.ReconcileReason = "matching_live_external_session"
				} else {
					// Preserve backward-compatible "live_reattachable" while explicitly distinguishing UI detachment (#120/#128).
					tm.ReconciledState = "live_reattachable"
					if info.Subscribers > 0 {
						tm.LifecycleStatus = LifecycleReattachedLiveExternal
						tm.ReconcileReason = "matching_live_pty_session_attached"
					} else {
						tm.LifecycleStatus = LifecycleDetachedLive
						tm.ReconcileReason = "matching_live_pty_session"
					}
				}
				return
			}
			if info.State == terminal.StateExited || info.State == terminal.StateTerminated {
				tm.ReconciledState = LifecycleProcessExited
				tm.LifecycleStatus = LifecycleProcessExited
				tm.ReconcileReason = info.ExitReason
				if tm.ReconcileReason == "" {
					tm.ReconcileReason = "live_pty_exited"
				}
				return
			}
			tm.ReconciledState = info.State
			tm.LifecycleStatus = mapTerminalStateToLifecycle(info.State)
			tm.ReconcileReason = info.ExitReason
			return
		}
	}

	// 3. Same boot, no live handle in termMgr: verify recorded OS PID/PGID/lstart via #125 ProcessInspector.
	if tm.Process != nil && tm.Process.PGID > 1 && inspector != nil {
		ins := inspector.InspectGroup(*tm.Process)
		if ins.Alive && ins.VerifiedMatch {
			tm.CanReattach = tm.ExternalSession
			if tm.ExternalSession || tm.ExternalHandle != "" {
				tm.ReconciledState = LifecycleReattachedLiveExternal
				tm.LifecycleStatus = LifecycleReattachedLiveExternal
				tm.ReconcileReason = "verified_live_external_process_identity"
			} else {
				tm.ReconciledState = LifecycleDetachedLive
				tm.LifecycleStatus = LifecycleDetachedLive
				tm.ReconcileReason = "verified_live_detached_process_group"
			}
			return
		}
		if ins.IdentityMismatch {
			// OS recycled the PID to an unrelated process -> truthfully interrupted (NEVER running!).
			tm.ReconciledState = LifecycleInterrupted
			tm.LifecycleStatus = LifecycleInterrupted
			tm.ReconcileReason = "pid_reused_unrelated_process"
			return
		}
	}

	// 4. Process absent on same boot: distinguish governed task, exited, interrupted, and unknown.
	switch {
	case tm.TaskID != "" && tm.AuthorityProfile == terminal.AuthorityManagedAgentExecution:
		tm.ReconciledState = LifecycleRecoverableGovernedTask
		tm.LifecycleStatus = LifecycleRecoverableGovernedTask
		tm.RequiresManualTaskVerification = true
		tm.ReconcileReason = "local_pty_absent_verify_decapod_task_before_resuming"
	case tm.SavedState == terminal.StateExited || tm.SavedState == terminal.StateTerminated || tm.SavedState == LifecycleProcessExited:
		tm.ReconciledState = LifecycleProcessExited
		tm.LifecycleStatus = LifecycleProcessExited
		tm.ReconcileReason = "previously_ended"
	case tm.SavedState == terminal.StateRunning:
		tm.ReconciledState = LifecycleInterrupted
		tm.LifecycleStatus = LifecycleInterrupted
		if clockJump {
			tm.ReconcileReason = "process_not_running_after_sleep_wake"
		} else {
			tm.ReconcileReason = "process_not_running_after_relaunch"
		}
	default:
		tm.ReconciledState = LifecycleUnknown
		tm.LifecycleStatus = LifecycleUnknown
		if clockJump {
			tm.ReconcileReason = "clock_jump_unverified_process_state"
		} else {
			tm.ReconcileReason = "no_live_process_observed"
		}
	}
}

func reconcilePersistedWorkloadMeta(
	wl *PersistedWorkloadMeta,
	rebooted bool,
	wlRec *WorkloadReconciler,
	termMgr *terminal.Manager,
	inspector ProcessInspector,
) {
	if rebooted {
		if wl.SavedState == ObservedSucceeded || wl.SavedState == ObservedFailed || wl.SavedState == ObservedCanceled || wl.SavedState == LifecycleProcessExited {
			wl.ReconciledState = LifecycleProcessExited
			wl.LifecycleStatus = LifecycleProcessExited
			wl.ReconcileReason = "previously_ended_before_reboot"
			return
		}
		wl.ReconciledState = LifecycleKilledAfterReboot
		wl.LifecycleStatus = LifecycleKilledAfterReboot
		wl.ReconcileReason = "os_boot_id_changed_no_implicit_rerun"
		return
	}

	if wlRec != nil {
		if live, ok := wlRec.Get(wl.WorkloadID); ok {
			switch live.ObservedState {
			case ObservedRunning:
				if wl.ExternalSession {
					wl.ReconciledState = LifecycleReattachedLiveExternal
					wl.LifecycleStatus = LifecycleReattachedLiveExternal
					wl.ReconcileReason = "verified_live_external_workload"
				} else {
					wl.ReconciledState = LifecycleDetachedLive
					wl.LifecycleStatus = LifecycleDetachedLive
					wl.ReconcileReason = "verified_live_supervisor_workload"
				}
				return
			case ObservedOrphaned:
				wl.OrphanDetected = true
				wl.ReconciledState = LifecycleDetachedLive
				wl.LifecycleStatus = LifecycleDetachedLive
				wl.ReconcileReason = "verified_orphaned_process_group"
				return
			case ObservedSucceeded, ObservedFailed, ObservedCanceled, ObservedExited:
				wl.ReconciledState = LifecycleProcessExited
				wl.LifecycleStatus = LifecycleProcessExited
				wl.ReconcileReason = live.ExitReason
				if wl.ReconcileReason == "" {
					wl.ReconcileReason = "workload_ended"
				}
				return
			case ObservedInterrupted:
				if wl.TaskID != "" && wl.AuthorityProfile == terminal.AuthorityManagedAgentExecution {
					wl.ReconciledState = LifecycleRecoverableGovernedTask
					wl.LifecycleStatus = LifecycleRecoverableGovernedTask
					wl.ReconcileReason = "governed_task_interrupted_verify_decapod_before_resume"
					return
				}
				wl.ReconciledState = LifecycleInterrupted
				wl.LifecycleStatus = LifecycleInterrupted
				wl.ReconcileReason = live.ExitReason
				return
			}
		}
	}

	if wl.SessionID != "" && termMgr != nil {
		if sess, ok := termMgr.Get(wl.SessionID); ok {
			info := sess.Info(false)
			if info.State == terminal.StateRunning {
				wl.ReconciledState = LifecycleDetachedLive
				wl.LifecycleStatus = LifecycleDetachedLive
				wl.ReconcileReason = "matching_live_pty_session"
				return
			}
			wl.ReconciledState = LifecycleProcessExited
			wl.LifecycleStatus = LifecycleProcessExited
			wl.ReconcileReason = info.ExitReason
			return
		}
	}

	if wl.Process != nil && wl.Process.PGID > 1 && inspector != nil {
		ins := inspector.InspectGroup(*wl.Process)
		if ins.Alive && ins.VerifiedMatch {
			if wl.ExternalSession {
				wl.ReconciledState = LifecycleReattachedLiveExternal
				wl.LifecycleStatus = LifecycleReattachedLiveExternal
				wl.ReconcileReason = "verified_live_external_process_identity"
			} else {
				wl.OrphanDetected = true
				wl.ReconciledState = LifecycleDetachedLive
				wl.LifecycleStatus = LifecycleDetachedLive
				wl.ReconcileReason = "verified_live_detached_process_group"
			}
			return
		}
		if ins.IdentityMismatch {
			wl.ReconciledState = LifecycleInterrupted
			wl.LifecycleStatus = LifecycleInterrupted
			wl.ReconcileReason = "pid_reused_unrelated_process"
			return
		}
	}

	switch {
	case wl.TaskID != "" && (wl.AuthorityProfile == terminal.AuthorityManagedAgentExecution || wl.Kind == "managed_agent"):
		wl.ReconciledState = LifecycleRecoverableGovernedTask
		wl.LifecycleStatus = LifecycleRecoverableGovernedTask
		wl.ReconcileReason = "local_workload_absent_verify_decapod_task_before_resuming"
	case wl.SavedState == ObservedSucceeded || wl.SavedState == ObservedFailed || wl.SavedState == ObservedCanceled || wl.SavedState == LifecycleProcessExited:
		wl.ReconciledState = LifecycleProcessExited
		wl.LifecycleStatus = LifecycleProcessExited
		wl.ReconcileReason = "previously_ended"
	case wl.SavedState == ObservedRunning || wl.SavedState == ObservedStarting:
		wl.ReconciledState = LifecycleInterrupted
		wl.LifecycleStatus = LifecycleInterrupted
		wl.ReconcileReason = "workload_not_running_after_relaunch"
	default:
		wl.ReconciledState = LifecycleUnknown
		wl.LifecycleStatus = LifecycleUnknown
		wl.ReconcileReason = "no_live_workload_observed"
	}
}

func mapTerminalStateToLifecycle(st string) string {
	switch strings.ToLower(strings.TrimSpace(st)) {
	case terminal.StateExited, terminal.StateTerminated, LifecycleProcessExited:
		return LifecycleProcessExited
	case terminal.StateKilledAfterReboot:
		return LifecycleKilledAfterReboot
	case terminal.StateInterrupted:
		return LifecycleInterrupted
	case LifecycleReattachedLiveExternal:
		return LifecycleReattachedLiveExternal
	case LifecycleDetachedLive:
		return LifecycleDetachedLive
	case LifecycleRecoverableGovernedTask:
		return LifecycleRecoverableGovernedTask
	default:
		return LifecycleUnknown
	}
}

// ApplyLifecycleEvent applies an idempotent, sequence-guarded lifecycle event to a
// persisted workspace journal. Duplicate event IDs, out-of-order sequences, stale boot
// IDs, or attempts to emit synthetic "running" over dead sessions are safely rejected (#120).
func (j *JournalStore) ApplyLifecycleEvent(scope JournalScope, ev JournalLifecycleEvent) (JournalEventResult, error) {
	if scope.TemporaryView {
		return JournalEventResult{}, ErrJournalTemporaryDenied
	}
	mode, okMode := scope.NormalizedPrivacyMode()
	if !okMode {
		return JournalEventResult{}, ErrJournalInvalidPrivacyMode
	}
	if mode == PrivacyModePrivate || mode == PrivacyModeIncognito {
		return JournalEventResult{}, ErrJournalPrivateModeDenied
	}
	if !scope.Valid() {
		return JournalEventResult{}, ErrJournalScopeMismatch
	}

	snap, status, err := j.LoadAndReconcileWithOptions(scope, ReconcileOptions{Trigger: "event_apply"})
	if err != nil {
		return JournalEventResult{}, err
	}
	if status != "restored" {
		return JournalEventResult{Applied: false, Reason: "journal_" + status, Snapshot: snap}, nil
	}

	evID := sanitizeSingleLineText(ev.EventID, 96)
	if evID != "" {
		for _, seen := range snap.SeenEventIDs {
			if seen == evID {
				return JournalEventResult{Applied: false, Reason: "duplicate_event_id", Snapshot: snap}, nil
			}
		}
	}
	if ev.Seq > 0 && ev.Seq <= snap.LastLifecycleSeq {
		return JournalEventResult{Applied: false, Reason: "stale_or_out_of_order_seq", Snapshot: snap}, nil
	}
	if ev.BootID != "" && snap.BootID != "" && ev.BootID != snap.BootID {
		return JournalEventResult{Applied: false, Reason: "stale_boot_id", Snapshot: snap}, nil
	}

	reqState := strings.ToLower(strings.TrimSpace(ev.State))
	if reqState == "running" {
		// Never accept synthetic unverified "running" transitions via lifecycle events (#120).
		return JournalEventResult{Applied: false, Reason: "synthetic_running_forbidden", Snapshot: snap}, nil
	}

	targetID := strings.TrimSpace(ev.TargetID)
	appliedTarget := false
	switch strings.ToLower(strings.TrimSpace(ev.TargetKind)) {
	case "terminal":
		for i := range snap.Terminals {
			if snap.Terminals[i].SessionID == targetID {
				if snap.Terminals[i].SavedState == LifecycleKilledAfterReboot && reqState != LifecycleKilledAfterReboot {
					return JournalEventResult{Applied: false, Reason: "cannot_regress_post_reboot_state", Snapshot: snap}, nil
				}
				snap.Terminals[i].SavedState = mapTerminalStateToLifecycle(reqState)
				snap.Terminals[i].ReconcileReason = sanitizeSingleLineText(j.redactText(ev.Reason), 128)
				appliedTarget = true
				break
			}
		}
	case "workload":
		for i := range snap.Workloads {
			if snap.Workloads[i].WorkloadID == targetID {
				if snap.Workloads[i].SavedState == LifecycleKilledAfterReboot && reqState != LifecycleKilledAfterReboot {
					return JournalEventResult{Applied: false, Reason: "cannot_regress_post_reboot_state", Snapshot: snap}, nil
				}
				snap.Workloads[i].SavedState = mapTerminalStateToLifecycle(reqState)
				snap.Workloads[i].ReconcileReason = sanitizeSingleLineText(j.redactText(ev.Reason), 128)
				appliedTarget = true
				break
			}
		}
	case "browser":
		for i := range snap.BrowserTabs {
			if snap.BrowserTabs[i].TabID == targetID {
				if reqState == "closed" || reqState == "removed" {
					snap.BrowserTabs = append(snap.BrowserTabs[:i], snap.BrowserTabs[i+1:]...)
				}
				appliedTarget = true
				break
			}
		}
	default:
		return JournalEventResult{Applied: false, Reason: "unsupported_target_kind", Snapshot: snap}, nil
	}

	if !appliedTarget {
		return JournalEventResult{Applied: false, Reason: "target_not_found", Snapshot: snap}, nil
	}

	if ev.Seq > snap.LastLifecycleSeq {
		snap.LastLifecycleSeq = ev.Seq
	}
	if evID != "" {
		snap.SeenEventIDs = clampSeenEventIDs(append(snap.SeenEventIDs, evID))
	}
	snap.CheckpointSeq++

	saved, err := j.Save(snap)
	if err != nil {
		return JournalEventResult{}, err
	}
	return JournalEventResult{Applied: true, Reason: "applied", Snapshot: saved}, nil
}

func emptyEphemeralSnapshot(scope JournalScope, mode, restoreStatus, diag string) WorkspaceJournalSnapshot {
	snap := WorkspaceJournalSnapshot{
		SchemaVersion:             JournalSchemaVersion,
		WorkspaceID:               DeriveWorkspaceID(scope, scope.RepoID),
		PrincipalID:               scope.CanonicalPrincipalID(),
		RepoID:                    strings.TrimSpace(scope.RepoID),
		CanonicalRepoRoot:         cleanCanonicalRepoRoot(scope.CanonicalRepoRoot),
		PrivacyMode:               mode,
		PersistRawTranscripts:     false,
		TranscriptRetentionPolicy: TranscriptRetentionNoneDefault,
		Scope:                     scope,
		ImplicitRerunBlock:        true,
		Persisted:                 false,
		RestoreStatus:             restoreStatus,
		Terminals:                 []PersistedTerminalMeta{},
		Workloads:                 []PersistedWorkloadMeta{},
		BrowserTabs:               []PersistedBrowserTab{},
		Panes:                     []PersistedWorkspaceTab{},
	}
	if diag != "" {
		snap.Diagnostics = []string{diag}
	}
	return snap
}

func emptyRecoveredSnapshot(scope JournalScope, restoreStatus, diag string) WorkspaceJournalSnapshot {
	return emptyEphemeralSnapshot(scope, PrivacyModeStandard, restoreStatus, diag)
}

func sanitizePinnedBriefingCursor(cur *PinnedBriefingCursor) *PinnedBriefingCursor {
	if cur == nil {
		return nil
	}
	clip := func(s string, max int) string {
		t := sanitizeSingleLineText(defaultJournalRedactText(s), max)
		return t
	}
	out := &PinnedBriefingCursor{
		SinceRevision:   clip(cur.SinceRevision, 128),
		BaselineRef:     clip(cur.BaselineRef, 128),
		WindowID:        clip(cur.WindowID, 128),
		PinnedAt:        clip(cur.PinnedAt, 64),
		GrantsAuthority: false,
	}
	if cur.SinceSeq != nil {
		v := *cur.SinceSeq
		out.SinceSeq = &v
	}
	if out.SinceSeq == nil && out.SinceRevision == "" && out.BaselineRef == "" && out.WindowID == "" {
		return nil
	}
	return out
}

func (j *JournalStore) ResetScope(scope JournalScope) error {
	if !scope.Valid() {
		return nil
	}
	norm := scope
	norm.CanonicalRepoRoot = cleanCanonicalRepoRoot(scope.CanonicalRepoRoot)
	norm.PrincipalID = scope.CanonicalPrincipalID()
	j.mu.Lock()
	defer j.mu.Unlock()
	err := os.Remove(j.filePath(norm))
	if os.IsNotExist(err) {
		return nil
	}
	return err
}

func (j *JournalStore) ClearAll() error {
	_, err := j.ClearAllCount()
	return err
}

func (j *JournalStore) ClearAllCount() (int, error) {
	j.mu.Lock()
	defer j.mu.Unlock()
	entries, err := os.ReadDir(j.baseDir)
	if err != nil {
		if os.IsNotExist(err) {
			return 0, nil
		}
		return 0, err
	}
	removed := 0
	for _, ent := range entries {
		name := ent.Name()
		if strings.HasSuffix(name, ".json") || (strings.HasPrefix(name, ".journal-") && strings.HasSuffix(name, ".tmp")) {
			if os.Remove(filepath.Join(j.baseDir, name)) == nil && strings.HasSuffix(name, ".json") {
				removed++
			}
		}
	}
	return removed, nil
}

func (j *JournalStore) currentBootID() string {
	j.mu.Lock()
	fn := j.bootID
	j.mu.Unlock()
	if fn != nil {
		return fn()
	}
	return DetectOSBootID()
}

var (
	bootIDOnce sync.Once
	cachedBoot string
)

// DetectOSBootID returns a stable identifier for the current OS boot session on macOS/Linux.
func DetectOSBootID() string {
	bootIDOnce.Do(func() {
		if raw, err := os.ReadFile("/proc/sys/kernel/random/boot_id"); err == nil {
			if s := strings.TrimSpace(string(raw)); s != "" {
				cachedBoot = "linux:" + s
				return
			}
		}
		if out, err := exec.Command("/usr/sbin/sysctl", "-n", "kern.boottime").Output(); err == nil {
			if s := strings.TrimSpace(string(out)); s != "" {
				sum := sha256.Sum256([]byte(s))
				cachedBoot = "darwin:" + hex.EncodeToString(sum[:12])
				return
			}
		}
		cachedBoot = fmt.Sprintf("pid:%d", os.Getpid())
	})
	return cachedBoot
}

func sanitizeRestorableBrowserURL(raw string) string {
	safe, _ := sanitizeRestorableBrowserURLWithOptions(raw, URLPolicyOptions{})
	return safe
}

func sanitizeRestorableBrowserURLWithOptions(raw string, opts URLPolicyOptions) (string, string) {
	dec := EvaluateExternalURL(raw, opts)
	if !dec.Allowed || dec.NormalizedURL == "" {
		reason := dec.Reason
		if reason == "" {
			reason = "url_policy_denied"
		}
		return "", reason
	}
	if dec.Action == URLActionOpenExternal {
		// Auth/checkout handoff URLs are never persisted or auto-restored in workspace tabs (#120/#121).
		return "", "auth_or_checkout_not_restored"
	}
	u, err := url.Parse(dec.NormalizedURL)
	if err != nil || !strings.EqualFold(u.Scheme, "https") || u.User != nil {
		return "", "non_https_or_credentials_denied"
	}
	// Strip query/fragment from persisted browser metadata to avoid storing OAuth/session tokens (#120/#121).
	u.RawQuery = ""
	u.Fragment = ""
	return u.String(), ""
}

func sanitizeBrowserTabList(tabs []PersistedBrowserTab, opts URLPolicyOptions, redact func(string) string) ([]PersistedBrowserTab, int, []string) {
	out := make([]PersistedBrowserTab, 0, minInt(len(tabs), maxJournalBrowserTabs))
	dropped := 0
	var reasons []string
	for _, bt := range tabs {
		if len(out) >= maxJournalBrowserTabs {
			break
		}
		safeURL, dropReason := sanitizeRestorableBrowserURLWithOptions(bt.URL, opts)
		if safeURL == "" {
			dropped++
			if dropReason != "" {
				reasons = appendUniqueStrings(reasons, dropReason)
			}
			continue
		}
		title := bt.Title
		if redact != nil {
			title = redact(title)
		}
		out = append(out, PersistedBrowserTab{
			TabID: sanitizeSingleLineText(bt.TabID, 96),
			Title: sanitizeSingleLineText(title, 128),
			URL:   safeURL,
		})
	}
	return out, dropped, reasons
}

func sanitizePersistedTabs(tabs []PersistedWorkspaceTab, opts URLPolicyOptions, redact func(string) string) []PersistedWorkspaceTab {
	if len(tabs) == 0 {
		return nil
	}
	validSurface := map[string]bool{
		"mesh": true, "matrix": true, "spacetime": true, "field": true,
		"governance": true, "source": true, "terminal": true, "browser": true,
	}
	out := make([]PersistedWorkspaceTab, 0, minInt(len(tabs), maxJournalTabs))
	for _, tab := range tabs {
		if len(out) >= maxJournalTabs {
			break
		}
		tabID := sanitizeSingleLineText(tab.TabID, 96)
		if tabID == "" {
			continue
		}
		panes := make([]PersistedPaneMeta, 0, minInt(len(tab.Panes), maxJournalPanesPerTab))
		for _, p := range tab.Panes {
			if len(panes) >= maxJournalPanesPerTab {
				break
			}
			pid := sanitizeSingleLineText(p.PaneID, 96)
			if pid == "" {
				continue
			}
			kind := strings.ToLower(strings.TrimSpace(p.SurfaceKind))
			if !validSurface[kind] {
				kind = "mesh"
			}
			title := p.Title
			if redact != nil {
				title = redact(title)
			}
			safeURL := ""
			if strings.TrimSpace(p.BrowserURL) != "" {
				safeURL, _ = sanitizeRestorableBrowserURLWithOptions(p.BrowserURL, opts)
			}
			panes = append(panes, PersistedPaneMeta{
				PaneID:            pid,
				SurfaceKind:       kind,
				Title:             sanitizeSingleLineText(title, 128),
				RepoID:            sanitizeSingleLineText(p.RepoID, 128),
				Revision:          sanitizeSingleLineText(p.Revision, 128),
				SliceID:           sanitizeSingleLineText(p.SliceID, 96),
				EpochID:           sanitizeSingleLineText(p.EpochID, 96),
				ScrollTop:         p.ScrollTop,
				TerminalSessionID: sanitizeSingleLineText(p.TerminalSessionID, 96),
				BrowserURL:        safeURL,
			})
		}
		tabTitle := tab.Title
		if redact != nil {
			tabTitle = redact(tabTitle)
		}
		out = append(out, PersistedWorkspaceTab{
			TabID:        tabID,
			Title:        sanitizeSingleLineText(tabTitle, 128),
			RepoID:       sanitizeSingleLineText(tab.RepoID, 128),
			LayoutMode:   sanitizeLayoutMode(tab.LayoutMode),
			SplitRatio:   clampSplitRatio(tab.SplitRatio),
			ActivePaneID: sanitizeSingleLineText(tab.ActivePaneID, 96),
			Panes:        panes,
		})
	}
	return out
}

func computeJournalChecksum(snap WorkspaceJournalSnapshot) string {
	cp := snap
	cp.ChecksumSHA256 = ""
	raw, err := json.Marshal(cp)
	if err != nil {
		return ""
	}
	sum := sha256.Sum256(raw)
	return "sha256:" + hex.EncodeToString(sum[:])
}

func readExistingCheckpointSeq(path string) uint64 {
	raw, err := os.ReadFile(path)
	if err != nil || len(raw) > maxJournalBytes {
		return 0
	}
	var hdr struct {
		CheckpointSeq uint64 `json:"checkpoint_seq"`
	}
	if json.Unmarshal(raw, &hdr) != nil {
		return 0
	}
	return hdr.CheckpointSeq
}

func syncParentDir(dir string) {
	d, err := os.Open(dir)
	if err != nil {
		return
	}
	_ = d.Sync()
	_ = d.Close()
}

func clampSplitRatio(r float64) float64 {
	if r == 0 {
		return 0.5
	}
	if r < 0.15 {
		return 0.15
	}
	if r > 0.85 {
		return 0.85
	}
	return r
}

func sanitizeLayoutMode(raw string) string {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "single", "split-horizontal", "split-vertical", "stack":
		return strings.ToLower(strings.TrimSpace(raw))
	default:
		return "single"
	}
}

func clampSeenEventIDs(ids []string) []string {
	if len(ids) == 0 {
		return nil
	}
	out := make([]string, 0, minInt(len(ids), maxJournalSeenEvents))
	seen := make(map[string]struct{}, len(ids))
	for _, raw := range ids {
		s := sanitizeSingleLineText(raw, 96)
		if s == "" {
			continue
		}
		if _, dup := seen[s]; dup {
			continue
		}
		seen[s] = struct{}{}
		out = append(out, s)
	}
	if len(out) > maxJournalSeenEvents {
		out = out[len(out)-maxJournalSeenEvents:]
	}
	return out
}

func appendUniqueStrings(dst []string, items ...string) []string {
	seen := make(map[string]struct{}, len(dst))
	for _, x := range dst {
		seen[x] = struct{}{}
	}
	for _, it := range items {
		t := strings.TrimSpace(it)
		if t == "" {
			continue
		}
		if _, ok := seen[t]; !ok {
			seen[t] = struct{}{}
			dst = append(dst, t)
		}
	}
	return dst
}

func minInt(a, b int) int {
	if a < b {
		return a
	}
	return b
}

func sanitizeSingleLineText(raw string, maxLen int) string {
	s := journalANSIRe.ReplaceAllString(raw, "")
	var b strings.Builder
	b.Grow(len(s))
	prevSpace := false
	for _, r := range s {
		if r == '\r' || r == '\n' || r == '\t' || r == ' ' {
			if b.Len() > 0 && !prevSpace {
				b.WriteByte(' ')
				prevSpace = true
			}
			continue
		}
		if r < 0x20 || r == 0x7f || (r >= 0x80 && r <= 0x9f) {
			continue
		}
		b.WriteRune(r)
		prevSpace = false
	}
	out := strings.TrimSpace(b.String())
	if maxLen > 0 && len(out) > maxLen {
		return out[:maxLen]
	}
	return out
}

var (
	journalANSIRe      = regexp.MustCompile(`(?:\x1b(?:\][^\x07\x1b\r\n]*(?:\x07|\x1b\\)?|\[[0-?]*[ -/]*[@-~]?|[P_^X][^\x1b\r\n]*(?:\x1b\\)?|[@-Z\\-_])|(?:\xc2)?\x9d[^\x07\x9c\r\n]*(?:\x9c|\x07)?|(?:\xc2)?\x9b[0-?]*[ -/]*[@-~]?|(?:\xc2)?[\x90\x98\x9e\x9f][^\x9c\r\n]*(?:\x9c)?)`)
	journalPEMBlockRe  = regexp.MustCompile(`(?s)-----BEGIN [A-Z0-9 ]*PRIVATE KEY-----.*?-----END [A-Z0-9 ]*PRIVATE KEY-----`)
	journalHeaderRe    = regexp.MustCompile(`(?i)\b(authorization|cookie|set-cookie|x-darkmatter-workstation-token|x-amnion-token|x-api-key)\s*:\s*[^\r\n]+`)
	journalQueryRe     = regexp.MustCompile(`(?i)(?:[?&;\s]|^)(token|access_token|refresh_token|ticket|api_key|apikey|secret|session_token|workstation_token|password)=([^&\s;"']+)`)
	journalBearerRe    = regexp.MustCompile(`(?i)\bBearer\s+[A-Za-z0-9._~+/=-]{8,}`)
	journalSecretRules = []*regexp.Regexp{
		regexp.MustCompile(`-----BEGIN [A-Z0-9 ]*PRIVATE KEY-----`),
		regexp.MustCompile(`\b(?:ghp|gho|ghu|ghs|ghr)_[A-Za-z0-9]{20,}\b`),
		regexp.MustCompile(`\bgithub_pat_[A-Za-z0-9_]{20,}\b`),
		regexp.MustCompile(`\b(?:AKIA|ASIA|AIDA|AROA)[0-9A-Z]{16}\b`),
		regexp.MustCompile(`\bsk-ant-[A-Za-z0-9_-]{20,}\b`),
		regexp.MustCompile(`\bsk-(?:proj-|live-|test-)?[A-Za-z0-9_-]{24,}\b`),
		regexp.MustCompile(`\b(?:sk|rk)_(?:live|test)_[A-Za-z0-9]{16,}\b`),
		regexp.MustCompile(`\bwhsec_[A-Za-z0-9]{16,}\b`),
		regexp.MustCompile(`\bsbp_[A-Za-z0-9]{20,}\b`),
		regexp.MustCompile(`\bsb_secret_[A-Za-z0-9_-]{16,}\b`),
		regexp.MustCompile(`\bnvapi-[A-Za-z0-9_-]{16,}\b`),
		regexp.MustCompile(`\bxox[baprs]-[A-Za-z0-9-]{10,}\b`),
		regexp.MustCompile(`\bAIza[0-9A-Za-z_-]{35}\b`),
		regexp.MustCompile(`\bhvs\.[A-Za-z0-9_-]{20,}\b`),
		regexp.MustCompile(`\beyJ[A-Za-z0-9_-]{10,}\.eyJ[A-Za-z0-9_-]{10,}\.[A-Za-z0-9_-]{10,}\b`),
		regexp.MustCompile(`(?i)\b(?:postgres(?:ql)?|mysql|mongodb(?:\+srv)?|redis|rediss|amqp|amqps|mssql|sqlserver)://[^/\s:@]+:[^@\s]+@`),
		regexp.MustCompile(`(?i)\barn:aws[a-z0-9-]*:kms:[^\s"']+`),
		regexp.MustCompile(`DARKMATTER_SECRET_CANARY_[A-Za-z0-9_-]+`),
	}
	journalForbiddenSecretKeys = map[string]struct{}{
		"secret":                {},
		"secret_value":          {},
		"plaintext":             {},
		"plaintext_secret":      {},
		"private_key":           {},
		"kms_key_ref":           {},
		"kms_arn":               {},
		"signing_secret":        {},
		"access_token":          {},
		"refresh_token":         {},
		"id_token":              {},
		"auth_token":            {},
		"token":                 {},
		"tokens":                {},
		"api_key":               {},
		"apikey":                {},
		"password":              {},
		"passwd":                {},
		"dsn":                   {},
		"connection_string":     {},
		"client_secret":         {},
		"aws_secret_access_key": {},
		"aws_session_token":     {},
		"bearer_token":          {},
		"authorization":         {},
		"cookie":                {},
		"cookies":               {},
		"set_cookie":            {},
		"credentials":           {},
		"raw_token":             {},
		"session_token":         {},
		"workstation_token":     {},
		"vault_token":           {},
		"bao_token":             {},
	}
)

func isForbiddenSecretKey(k string) bool {
	_, bad := journalForbiddenSecretKeys[strings.ToLower(strings.TrimSpace(k))]
	return bad
}

func containsSecretLikeContent(raw string) bool {
	if raw == "" {
		return false
	}
	if journalPEMBlockRe.MatchString(raw) || journalHeaderRe.MatchString(raw) || journalQueryRe.MatchString(raw) || journalBearerRe.MatchString(raw) {
		return true
	}
	for _, re := range journalSecretRules {
		if re.MatchString(raw) {
			return true
		}
	}
	return false
}

func defaultJournalRedactText(raw string) string {
	if raw == "" {
		return ""
	}
	s := journalANSIRe.ReplaceAllString(raw, "")
	if strings.Contains(s, "-----BEGIN ") {
		s = journalPEMBlockRe.ReplaceAllString(s, "[REDACTED_PRIVATE_KEY]")
	}
	if strings.IndexByte(s, ':') >= 0 {
		s = journalHeaderRe.ReplaceAllString(s, "[REDACTED_HEADER]")
	}
	if strings.IndexByte(s, '=') >= 0 {
		s = journalQueryRe.ReplaceAllString(s, " [REDACTED_PARAM]")
	}
	s = journalBearerRe.ReplaceAllString(s, "[REDACTED_BEARER]")
	for _, re := range journalSecretRules {
		s = re.ReplaceAllString(s, "[REDACTED]")
	}
	return s
}

func defaultJournalScanSecretBytes(b []byte) (bool, string) {
	if len(b) == 0 {
		return false, ""
	}
	if journalPEMBlockRe.Match(b) || journalHeaderRe.Match(b) || journalBearerRe.Match(b) {
		return true, "secret_pattern_match"
	}
	for _, re := range journalSecretRules {
		if re.Match(b) {
			return true, "secret_pattern_match"
		}
	}
	trimmed := bytes.TrimSpace(b)
	if len(trimmed) > 0 && (trimmed[0] == '{' || trimmed[0] == '[') {
		var parsed any
		if json.Unmarshal(trimmed, &parsed) == nil {
			if badKey, found := findForbiddenJournalSecretField(parsed); found {
				return true, "forbidden_secret_field:" + badKey
			}
		}
	}
	return false, ""
}

func findForbiddenJournalSecretField(v any) (string, bool) {
	switch cur := v.(type) {
	case map[string]any:
		for k, val := range cur {
			if isForbiddenSecretKey(k) {
				if val != nil {
					if s, ok := val.(string); !ok || strings.TrimSpace(s) != "" {
						return strings.ToLower(strings.TrimSpace(k)), true
					}
				}
			}
			if bad, found := findForbiddenJournalSecretField(val); found {
				return bad, true
			}
		}
	case []any:
		for _, item := range cur {
			if bad, found := findForbiddenJournalSecretField(item); found {
				return bad, true
			}
		}
	}
	return "", false
}

func (j *JournalStore) sanitizeArbitraryMap(in map[string]any, prefix string) (map[string]any, []string) {
	if len(in) == 0 {
		return nil, nil
	}
	out := make(map[string]any, len(in))
	var rejected []string
	for k, v := range in {
		cleanKey := sanitizeSingleLineText(k, 64)
		if cleanKey == "" {
			continue
		}
		fieldPath := cleanKey
		if prefix != "" {
			fieldPath = prefix + "." + cleanKey
		}
		if isForbiddenSecretKey(cleanKey) {
			rejected = append(rejected, fieldPath)
			continue
		}
		sv, subRej := j.sanitizeArbitraryValue(v, fieldPath, 0)
		rejected = append(rejected, subRej...)
		if sv != nil {
			out[cleanKey] = sv
		}
	}
	if len(out) == 0 {
		return nil, rejected
	}
	return out, rejected
}

func (j *JournalStore) sanitizeArbitraryValue(v any, fieldPath string, depth int) (any, []string) {
	if depth > 4 || v == nil {
		return nil, nil
	}
	switch val := v.(type) {
	case string:
		var rej []string
		if containsSecretLikeContent(val) {
			rej = append(rej, fieldPath)
		}
		red := sanitizeSingleLineText(j.redactText(val), 256)
		if red != sanitizeSingleLineText(val, 256) && len(rej) == 0 {
			rej = append(rej, fieldPath)
		}
		return red, rej
	case bool, float64, float32, int, int64, int32, uint, uint64, uint32:
		return val, nil
	case map[string]any:
		return j.sanitizeArbitraryMap(val, fieldPath)
	case []any:
		limit := minInt(len(val), 64)
		out := make([]any, 0, limit)
		var rej []string
		for i := 0; i < limit; i++ {
			item, subRej := j.sanitizeArbitraryValue(val[i], fieldPath, depth+1)
			rej = append(rej, subRej...)
			if item != nil {
				out = append(out, item)
			}
		}
		return out, rej
	default:
		return nil, nil
	}
}

func normalizeJSONMap(m map[string]any) map[string]any {
	if len(m) == 0 {
		return nil
	}
	raw, err := json.Marshal(m)
	if err != nil {
		return m
	}
	var out map[string]any
	if err := json.Unmarshal(raw, &out); err != nil {
		return m
	}
	return out
}
