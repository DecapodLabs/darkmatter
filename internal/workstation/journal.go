package workstation

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/DecapodLabs/darkmatter/internal/terminal"
)

const (
	JournalSchemaVersion = "darkmatter.workspace_journal.v1"
	maxJournalBytes      = 512 * 1024
)

var (
	ErrJournalTemporaryDenied = errors.New("workspace continuity journal is disabled for temporary or hosted guest sessions")
	ErrJournalScopeMismatch   = errors.New("workspace journal scope identity mismatch")
)

type JournalScope struct {
	LocalUserID       string `json:"local_user_id"`
	AccountID         string `json:"account_id"`
	CanonicalRepoRoot string `json:"canonical_repo_root"`
	TemporaryView     bool   `json:"temporary_view,omitempty"`
}

func (s JournalScope) Valid() bool {
	return !s.TemporaryView && strings.TrimSpace(s.LocalUserID) != "" && strings.TrimSpace(s.CanonicalRepoRoot) != ""
}

func (s JournalScope) StorageKey() string {
	raw := fmt.Sprintf("user=%s\x00acct=%s\x00repo=%s",
		strings.TrimSpace(s.LocalUserID),
		strings.TrimSpace(s.AccountID),
		strings.TrimSpace(s.CanonicalRepoRoot),
	)
	sum := sha256.Sum256([]byte(raw))
	return hex.EncodeToString(sum[:16])
}

type PersistedTerminalMeta struct {
	SessionID         string `json:"session_id"`
	Title             string `json:"title"`
	RepoID            string `json:"repo_id"`
	CanonicalCwd      string `json:"canonical_cwd"`
	AuthorityProfile  string `json:"authority_profile"`
	TaskID            string `json:"task_id,omitempty"`
	SavedState        string `json:"saved_state"`
	ReconciledState   string `json:"reconciled_state,omitempty"`
	ReconcileReason   string `json:"reconcile_reason,omitempty"`
	TranscriptStored  bool   `json:"transcript_stored"`
}

type PersistedBrowserTab struct {
	TabID string `json:"tab_id"`
	Title string `json:"title"`
	URL   string `json:"url"`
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
	SchemaVersion        string                  `json:"schema_version"`
	SavedAt              string                  `json:"saved_at"`
	BootID               string                  `json:"boot_id"`
	Scope                JournalScope            `json:"scope"`
	SelectedRepoID       string                  `json:"selected_repo_id"`
	SelectedRevision     string                  `json:"selected_revision,omitempty"`
	LayoutMode           string                  `json:"layout_mode"`
	SplitRatio           float64                 `json:"split_ratio"`
	FocusMode            bool                    `json:"focus_mode"`
	ActiveTabID          string                  `json:"active_tab_id,omitempty"`
	SearchQuery          string                  `json:"search_query,omitempty"`
	Camera               map[string]any          `json:"camera,omitempty"`
	Filters              map[string]any          `json:"filters,omitempty"`
	PinnedBriefingCursor *PinnedBriefingCursor   `json:"pinned_briefing_cursor,omitempty"`
	Terminals            []PersistedTerminalMeta `json:"terminals"`
	BrowserTabs          []PersistedBrowserTab   `json:"browser_tabs"`
	RestoredAfterBoot    bool                    `json:"restored_after_boot,omitempty"`
	ImplicitRerunBlock   bool                    `json:"implicit_rerun_blocked"`
	RestoreStatus        string                  `json:"restore_status,omitempty"`
}

type JournalStore struct {
	mu      sync.Mutex
	baseDir string
	bootID  func() string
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
		baseDir: dir,
		bootID:  DetectOSBootID,
	}
}

func (j *JournalStore) WithBootIDFunc(fn func() string) *JournalStore {
	j.mu.Lock()
	defer j.mu.Unlock()
	if fn != nil {
		j.bootID = fn
	}
	return j
}

func (j *JournalStore) filePath(scope JournalScope) string {
	return filepath.Join(j.baseDir, scope.StorageKey()+".json")
}

// Save atomically persists a sanitized, versioned local workspace checkpoint (#120).
// Never stores raw terminal transcripts by default, never persists temporary hosted views,
// and strips unsafe/private URLs or credentials.
func (j *JournalStore) Save(snap WorkspaceJournalSnapshot) (WorkspaceJournalSnapshot, error) {
	if snap.Scope.TemporaryView {
		return WorkspaceJournalSnapshot{}, ErrJournalTemporaryDenied
	}
	if !snap.Scope.Valid() {
		return WorkspaceJournalSnapshot{}, ErrJournalScopeMismatch
	}

	clean := snap
	clean.SchemaVersion = JournalSchemaVersion
	clean.SavedAt = time.Now().UTC().Format(time.RFC3339)
	clean.BootID = j.currentBootID()
	clean.ImplicitRerunBlock = true
	clean.RestoreStatus = "saved"

	// Sanitize terminal metadata (zero raw terminal transcript persistence by default)
	sanitizedTerms := make([]PersistedTerminalMeta, 0, len(snap.Terminals))
	for _, t := range snap.Terminals {
		t.TranscriptStored = false
		t.ReconciledState = ""
		t.ReconcileReason = ""
		if strings.TrimSpace(t.SessionID) != "" {
			sanitizedTerms = append(sanitizedTerms, t)
		}
	}
	clean.Terminals = sanitizedTerms

	// Sanitize browser tabs (https-only, strip query tokens/secrets and credentials)
	sanitizedTabs := make([]PersistedBrowserTab, 0, len(snap.BrowserTabs))
	for _, bt := range snap.BrowserTabs {
		safeURL := sanitizeRestorableBrowserURL(bt.URL)
		if safeURL == "" {
			continue
		}
		sanitizedTabs = append(sanitizedTabs, PersistedBrowserTab{
			TabID: bt.TabID,
			Title: bt.Title,
			URL:   safeURL,
		})
	}
	clean.BrowserTabs = sanitizedTabs
	clean.PinnedBriefingCursor = sanitizePinnedBriefingCursor(snap.PinnedBriefingCursor)

	data, err := json.MarshalIndent(clean, "", "  ")
	if err != nil {
		return WorkspaceJournalSnapshot{}, err
	}
	if len(data) > maxJournalBytes {
		return WorkspaceJournalSnapshot{}, errors.New("workspace journal exceeds 512 KiB safety cap")
	}

	j.mu.Lock()
	defer j.mu.Unlock()

	if err := os.MkdirAll(j.baseDir, 0o700); err != nil {
		return WorkspaceJournalSnapshot{}, err
	}
	target := j.filePath(clean.Scope)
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
	if err := os.Rename(tmpName, target); err != nil {
		return WorkspaceJournalSnapshot{}, err
	}
	cleanupTmp = false
	return clean, nil
}

// LoadAndReconcile restores a scoped workspace snapshot and truthfully reconciles
// every terminal/agent session against live PTYs and the current OS boot ID (#120).
// Never fakes "running" for a dead process after crash or OS reboot.
func (j *JournalStore) LoadAndReconcile(scope JournalScope, termMgr *terminal.Manager) (WorkspaceJournalSnapshot, string, error) {
	if scope.TemporaryView {
		return WorkspaceJournalSnapshot{}, "temporary_denied", ErrJournalTemporaryDenied
	}
	if !scope.Valid() {
		return WorkspaceJournalSnapshot{}, "invalid_scope", ErrJournalScopeMismatch
	}

	j.mu.Lock()
	raw, err := os.ReadFile(j.filePath(scope))
	j.mu.Unlock()
	if err != nil {
		if os.IsNotExist(err) {
			return WorkspaceJournalSnapshot{
				SchemaVersion:      JournalSchemaVersion,
				Scope:              scope,
				ImplicitRerunBlock: true,
				RestoreStatus:      "empty",
				Terminals:          []PersistedTerminalMeta{},
				BrowserTabs:        []PersistedBrowserTab{},
			}, "empty", nil
		}
		return WorkspaceJournalSnapshot{}, "unreadable", err
	}

	var snap WorkspaceJournalSnapshot
	if err := json.Unmarshal(raw, &snap); err != nil {
		return WorkspaceJournalSnapshot{
			SchemaVersion:      JournalSchemaVersion,
			Scope:              scope,
			ImplicitRerunBlock: true,
			RestoreStatus:      "corrupted_recovered_clean",
			Terminals:          []PersistedTerminalMeta{},
			BrowserTabs:        []PersistedBrowserTab{},
		}, "corrupted", nil
	}

	if snap.SchemaVersion != JournalSchemaVersion {
		return WorkspaceJournalSnapshot{
			SchemaVersion:      JournalSchemaVersion,
			Scope:              scope,
			ImplicitRerunBlock: true,
			RestoreStatus:      "schema_unsupported_reset",
			Terminals:          []PersistedTerminalMeta{},
			BrowserTabs:        []PersistedBrowserTab{},
		}, "schema_unsupported", nil
	}

	// Enforce exact scope identity match (prevents cross-account or same-name-repo leakage!)
	if snap.Scope.LocalUserID != scope.LocalUserID ||
		snap.Scope.AccountID != scope.AccountID ||
		snap.Scope.CanonicalRepoRoot != scope.CanonicalRepoRoot {
		return WorkspaceJournalSnapshot{}, "scope_mismatch", ErrJournalScopeMismatch
	}

	nowBoot := j.currentBootID()
	rebooted := snap.BootID != "" && nowBoot != "" && snap.BootID != nowBoot
	snap.RestoredAfterBoot = rebooted
	snap.ImplicitRerunBlock = true

	reconciledTerms := make([]PersistedTerminalMeta, 0, len(snap.Terminals))
	for _, tm := range snap.Terminals {
		tm.TranscriptStored = false
		if termMgr != nil {
			if live, ok := termMgr.Get(tm.SessionID); ok {
				info := live.Info(false)
				if info.State == terminal.StateRunning {
					tm.ReconciledState = "live_reattachable"
					tm.ReconcileReason = "matching_live_pty_session"
				} else {
					tm.ReconciledState = info.State
					tm.ReconcileReason = info.ExitReason
				}
				reconciledTerms = append(reconciledTerms, tm)
				continue
			}
		}
		switch {
		case rebooted:
			tm.ReconciledState = terminal.StateKilledAfterReboot
			tm.ReconcileReason = "os_boot_id_changed_no_implicit_rerun"
		case tm.TaskID != "" && tm.AuthorityProfile == terminal.AuthorityManagedAgentExecution:
			tm.ReconciledState = "recoverable_governed_task"
			tm.ReconcileReason = "local_pty_absent_verify_decapod_task_before_resuming"
		case tm.SavedState == terminal.StateExited || tm.SavedState == terminal.StateTerminated:
			tm.ReconciledState = tm.SavedState
			tm.ReconcileReason = "previously_ended"
		case tm.SavedState == terminal.StateRunning:
			tm.ReconciledState = terminal.StateInterrupted
			tm.ReconcileReason = "process_not_running_after_relaunch"
		default:
			tm.ReconciledState = terminal.StateUnknown
			tm.ReconcileReason = "no_live_process_observed"
		}
		reconciledTerms = append(reconciledTerms, tm)
	}
	snap.Terminals = reconciledTerms
	snap.PinnedBriefingCursor = sanitizePinnedBriefingCursor(snap.PinnedBriefingCursor)
	snap.RestoreStatus = "restored"
	return snap, "restored", nil
}

func sanitizePinnedBriefingCursor(cur *PinnedBriefingCursor) *PinnedBriefingCursor {
	if cur == nil {
		return nil
	}
	clip := func(s string, max int) string {
		t := strings.TrimSpace(s)
		if len(t) > max {
			return t[:max]
		}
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
	j.mu.Lock()
	defer j.mu.Unlock()
	err := os.Remove(j.filePath(scope))
	if os.IsNotExist(err) {
		return nil
	}
	return err
}

func (j *JournalStore) ClearAll() error {
	j.mu.Lock()
	defer j.mu.Unlock()
	entries, err := os.ReadDir(j.baseDir)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return err
	}
	for _, ent := range entries {
		if strings.HasSuffix(ent.Name(), ".json") {
			_ = os.Remove(filepath.Join(j.baseDir, ent.Name()))
		}
	}
	return nil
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
	bootIDOnce  sync.Once
	cachedBoot  string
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
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return ""
	}
	u, err := url.Parse(trimmed)
	if err != nil || !strings.EqualFold(u.Scheme, "https") || u.User != nil {
		return ""
	}
	host := strings.ToLower(u.Hostname())
	if host == "" || host == "localhost" || host == "127.0.0.1" || host == "::1" {
		return ""
	}
	// Strip query/fragment from persisted browser metadata to avoid storing OAuth/session tokens (#120)
	u.RawQuery = ""
	u.Fragment = ""
	return u.String()
}
