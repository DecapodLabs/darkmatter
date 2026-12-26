package workstation

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"

	"github.com/DecapodLabs/darkmatter/internal/terminal"
)

const (
	WorkloadSchemaVersion             = "darkmatter.workload.v1"
	WorkloadObservationsSchemaVersion = "darkmatter.workload_observations.v1"

	DesiredRunning   = "running"
	DesiredStopped   = "stopped"
	DesiredCanceled  = "canceled"
	DesiredCancelled = "canceled" // compatibility alias normalized to canonical "canceled"

	ObservedPending     = "pending"
	ObservedStarting    = "starting"
	ObservedRunning     = "running"
	ObservedStopping    = "stopping"
	ObservedSucceeded   = "succeeded"
	ObservedFailed      = "failed"
	ObservedCanceled    = "canceled"
	ObservedInterrupted = "interrupted"
	ObservedOrphaned    = "orphaned"
	ObservedUnknown     = "unknown"
	ObservedUnsupported = "unsupported"

	// Legacy compatibility aliases retained for existing callers.
	ObservedReady      = "running"
	ObservedDegraded   = "degraded"
	ObservedExited     = "exited"
	ObservedTerminated = "canceled"
	ObservedOrphan     = "orphaned"

	ReadinessReady    = "ready"
	ReadinessNotReady = "not_ready"
	ReadinessUnknown  = "unknown"

	HealthHealthy   = "healthy"
	HealthDegraded  = "degraded"
	HealthUnhealthy = "unhealthy"
	HealthUnknown   = "unknown"

	RestartNever         = "never"
	RestartOnFailureSafe = "on_failure_safe_only"

	defaultMaxActiveWorkloads = 64
	defaultMaxTotalWorkloads  = 256
	maxWorkloadRetriesCap     = 5
	maxReplacedWorkersHistory = 16
	maxWorkloadStateBytes     = 1024 * 1024
)

var (
	ErrWorkloadNotFound           = errors.New("workload not found")
	ErrWorkloadIdentityConflict   = errors.New("workload identity conflict: existing workload belongs to a different repository or task")
	ErrWorkloadScopeMismatch      = errors.New("workload scope mismatch: requested repository does not match workload binding")
	ErrWorkloadCapacityExhausted  = errors.New("maximum concurrent active workloads reached")
	ErrWorkloadAuthorityDenied    = errors.New("workload authority revoked or expired")
	ErrWorkloadRulePaused         = errors.New("workload rule is paused; refusing start or retry")
	ErrWorkloadRetryBlocked       = errors.New("workload retry blocked by lifecycle policy")
	ErrWorkloadProcessIdentityBad = errors.New("refusing to signal process group: OS process identity could not be verified")
)

// ProcessIdentity records the exact OS process/process-group identity captured at
// launch or observation time so crash/restart reconciliation can verify orphan
// membership without ever signaling an unrelated or recycled host PID (#125).
type ProcessIdentity struct {
	PID         int    `json:"pid"`
	PGID        int    `json:"pgid"`
	StartTime   string `json:"start_time,omitempty"`
	CommandHint string `json:"command_hint,omitempty"`
	CapturedAt  string `json:"captured_at,omitempty"`
	BootID      string `json:"boot_id,omitempty"`
}

// OrphanProcessInfo reports verified surviving OS process-group state detected
// across a crash or restart.
type OrphanProcessInfo struct {
	RootPID            int    `json:"root_pid"`
	PGID               int    `json:"pgid"`
	RootAlive          bool   `json:"root_alive"`
	ProcessCount       int    `json:"process_count"`
	TotalRSSKB         int64  `json:"total_rss_kb"`
	StartTime          string `json:"start_time,omitempty"`
	CommandHint        string `json:"command_hint,omitempty"`
	VerifiedScopeMatch bool   `json:"verified_scope_match"`
	ReapEligible       bool   `json:"reap_eligible"`
	Detail             string `json:"detail,omitempty"`
}

// WorkloadResourceAccounting tracks measured process-tree and wall-time usage
// for a single local workload without fabricating unobserved metrics.
type WorkloadResourceAccounting struct {
	Measured          bool   `json:"measured"`
	RootPID           int    `json:"root_pid,omitempty"`
	PGID              int    `json:"pgid,omitempty"`
	ProcessCount      int    `json:"process_count"`
	CurrentRSSKB      int64  `json:"current_rss_kb"`
	PeakRSSKB         int64  `json:"peak_rss_kb"`
	WallDurationMs    int64  `json:"wall_duration_ms"`
	ScrollbackBytes   int    `json:"scrollback_bytes"`
	DroppedChunks     uint64 `json:"dropped_chunks"`
	ActiveSubscribers int    `json:"active_subscribers"`
	OrphanDescendants int    `json:"orphan_descendants"`
	SampledAt         string `json:"sampled_at,omitempty"`
}

type WorkloadSpec struct {
	WorkloadID              string           `json:"workload_id"`
	SessionID               string           `json:"session_id,omitempty"`
	RepoID                  string           `json:"repo_id"`
	CanonicalRepoRoot       string           `json:"canonical_repo_root,omitempty"`
	TaskID                  string           `json:"task_id,omitempty"`
	AttemptID               string           `json:"attempt_id,omitempty"`
	LogicalOccurrenceID     string           `json:"logical_occurrence_id,omitempty"`
	WorkerID                string           `json:"worker_id,omitempty"`
	RevisionSHA             string           `json:"revision_sha,omitempty"`
	Kind                    string           `json:"kind"` // local_human_shell | managed_agent | browser_surface | observation_sync
	AuthorityProfile        string           `json:"authority_profile"`
	AuthorityRef            string           `json:"authority_ref,omitempty"`
	AuthorityExpiresAt      string           `json:"authority_expires_at,omitempty"`
	RulePaused              bool             `json:"rule_paused,omitempty"`
	RequestedAdapter        string           `json:"requested_adapter,omitempty"`
	LayerDigest             string           `json:"layer_digest,omitempty"`
	ExternalEffectTargets   []string         `json:"external_effect_targets,omitempty"`
	DesiredState            string           `json:"desired_state"`
	RestartPolicy           string           `json:"restart_policy"`
	MaxRetries              int              `json:"max_retries"`
	DeadlineAt              string           `json:"deadline_at,omitempty"`
	AmbiguousExternalEffect bool             `json:"ambiguous_external_effect"`
	ReceiptRef              string           `json:"receipt_ref,omitempty"`
	Process                 *ProcessIdentity `json:"process,omitempty"`
}

type WorkloadStatus struct {
	SchemaVersion                 string                      `json:"schema_version"`
	Spec                          WorkloadSpec                `json:"spec"`
	ObservedState                 string                      `json:"observed_state"`
	Readiness                     string                      `json:"readiness"` // ready | not_ready | unknown
	Health                        string                      `json:"health"`    // healthy | degraded | unhealthy | unknown
	Attempt                       int                         `json:"attempt"`
	RetriesUsed                   int                         `json:"retries_used"`
	WorkerGeneration              int                         `json:"worker_generation"`
	ReplacedWorkers               []string                    `json:"replaced_workers,omitempty"`
	LastEventSeq                  uint64                      `json:"last_event_seq"`
	ExitCode                      *int                        `json:"exit_code,omitempty"`
	ExitReason                    string                      `json:"exit_reason,omitempty"`
	ExitCategory                  string                      `json:"exit_category,omitempty"`
	RetryAllowed                  bool                        `json:"retry_allowed"`
	RetryBlockedReason            string                      `json:"retry_blocked_reason,omitempty"`
	OrphanDetected                bool                        `json:"orphan_detected"`
	OrphanProcess                 *OrphanProcessInfo          `json:"orphan_process,omitempty"`
	AuthorityRevoked              bool                        `json:"authority_revoked"`
	AuthorityExpired              bool                        `json:"authority_expired,omitempty"`
	GrantsAuthority               bool                        `json:"grants_authority"`
	EstablishesVerifiedCompletion bool                        `json:"establishes_verified_completion"`
	LocalSchedulerCreated         bool                        `json:"local_scheduler_created"`
	LocalLeaseAuthorityCreated    bool                        `json:"local_lease_authority_created"`
	Admission                     *AdmissionDecision          `json:"admission,omitempty"`
	CleanupVerified               bool                        `json:"cleanup_verified,omitempty"`
	CleanupReport                 *AttemptCleanupReport       `json:"cleanup_report,omitempty"`
	ProcessIdentity               *ProcessIdentity            `json:"process_identity,omitempty"`
	ProcessTree                   *terminal.ProcessTreeSample `json:"process_tree,omitempty"`
	Resources                     WorkloadResourceAccounting  `json:"resources"`
	BootID                        string                      `json:"boot_id,omitempty"`
	ReconcileNote                 string                      `json:"reconcile_note,omitempty"`
	CreatedAt                     string                      `json:"created_at"`
	StartedAt                     string                      `json:"started_at,omitempty"`
	EndedAt                       string                      `json:"ended_at,omitempty"`
	UpdatedAt                     string                      `json:"updated_at"`
}

type LifecycleEvent struct {
	WorkloadID       string `json:"workload_id"`
	RepoID           string `json:"repo_id,omitempty"`
	Seq              uint64 `json:"seq"`
	WorkerID         string `json:"worker_id,omitempty"`
	WorkerGeneration int    `json:"worker_generation,omitempty"`
	ObservedState    string `json:"observed_state"`
	Readiness        string `json:"readiness,omitempty"`
	Health           string `json:"health,omitempty"`
	ExitCode         *int   `json:"exit_code,omitempty"`
	ExitReason       string `json:"exit_reason,omitempty"`
	RevisionSHA      string `json:"revision_sha,omitempty"`
	ReceiptRef       string `json:"receipt_ref,omitempty"`
	RulePaused       *bool  `json:"rule_paused,omitempty"`
}

type EventApplyResult struct {
	Applied bool           `json:"applied"`
	Reason  string         `json:"reason,omitempty"`
	Status  WorkloadStatus `json:"status"`
}

type RetryRequest struct {
	RepoID      string `json:"repo_id,omitempty"`
	SessionID   string `json:"session_id,omitempty"`
	AttemptID   string `json:"attempt_id,omitempty"`
	WorkerID    string `json:"worker_id,omitempty"`
	RevisionSHA string `json:"revision_sha,omitempty"`
	ReceiptRef  string `json:"receipt_ref,omitempty"`
}

type ReplaceWorkerRequest struct {
	RepoID       string `json:"repo_id,omitempty"`
	NewWorkerID  string `json:"new_worker_id"`
	NewSessionID string `json:"new_session_id,omitempty"`
	NewAttemptID string `json:"new_attempt_id,omitempty"`
	RevisionSHA  string `json:"revision_sha,omitempty"`
	ReceiptRef   string `json:"receipt_ref,omitempty"`
	Reason       string `json:"reason,omitempty"`
}

type ReapReport struct {
	WorkloadID        string         `json:"workload_id"`
	Reaped            bool           `json:"reaped"`
	Reason            string         `json:"reason"`
	OrphanDescendants int            `json:"orphan_descendants"`
	CleanupVerified   bool           `json:"cleanup_verified"`
	Status            WorkloadStatus `json:"status"`
}

type ReconcileSummary struct {
	Checked          int    `json:"checked"`
	Running          int    `json:"running"`
	Interrupted      int    `json:"interrupted"`
	Orphaned         int    `json:"orphaned"`
	DeadlineExceeded int    `json:"deadline_exceeded"`
	AuthorityExpired int    `json:"authority_expired"`
	Reaped           int    `json:"reaped"`
	BootID           string `json:"boot_id"`
	ReconciledAt     string `json:"reconciled_at"`
}

type WorkloadSummary struct {
	Total       int `json:"total"`
	Pending     int `json:"pending"`
	Starting    int `json:"starting"`
	Running     int `json:"running"`
	Stopping    int `json:"stopping"`
	Succeeded   int `json:"succeeded"`
	Failed      int `json:"failed"`
	Canceled    int `json:"canceled"`
	Interrupted int `json:"interrupted"`
	Orphaned    int `json:"orphaned"`
	Other       int `json:"other"`
}

type GroupInspection struct {
	Alive             bool
	VerifiedMatch     bool
	IdentityMismatch  bool
	RootAlive         bool
	ProcessCount      int
	TotalRSSKB        int64
	PIDs              []int
	ObservedStartTime string
	CommandHint       string
	Detail            string
}

// ProcessInspector abstracts OS process-group inspection and verified reaping
// so cross-restart orphan detection and PID-reuse guards can be tested both
// against live child PGIDs and deterministically in unit tests.
type ProcessInspector interface {
	CaptureProcess(pid, pgid int, bootID string) ProcessIdentity
	InspectGroup(id ProcessIdentity) GroupInspection
	ReapGroup(id ProcessIdentity) (reaped bool, remaining int, detail string, err error)
}

type osProcessInspector struct{}

func resolvePSBinary() string {
	for _, cand := range []string{"/bin/ps", "/usr/bin/ps"} {
		if fi, err := os.Stat(cand); err == nil && !fi.IsDir() {
			return cand
		}
	}
	if p, err := exec.LookPath("ps"); err == nil && p != "" {
		return p
	}
	return "/bin/ps"
}

func normalizePSField(raw []byte) string {
	return strings.Join(strings.Fields(string(raw)), " ")
}

func (osProcessInspector) CaptureProcess(pid, pgid int, bootID string) ProcessIdentity {
	id := ProcessIdentity{
		PID:        pid,
		PGID:       pgid,
		CapturedAt: time.Now().UTC().Format(time.RFC3339),
		BootID:     bootID,
	}
	if pid <= 1 {
		return id
	}
	psBin := resolvePSBinary()
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	if out, err := exec.CommandContext(ctx, psBin, "-p", strconv.Itoa(pid), "-o", "lstart=").Output(); err == nil {
		id.StartTime = normalizePSField(out)
	}
	if out, err := exec.CommandContext(ctx, psBin, "-p", strconv.Itoa(pid), "-o", "comm=").Output(); err == nil {
		id.CommandHint = filepath.Base(strings.TrimSpace(string(out)))
	}
	if id.PGID <= 0 {
		if g, err := syscall.Getpgid(pid); err == nil && g > 0 {
			id.PGID = g
		}
	}
	return id
}

func isUnsafeSelfOrSystemProcess(pid, pgid int) bool {
	selfPID := os.Getpid()
	selfPGID, _ := syscall.Getpgid(selfPID)
	if pgid <= 1 || pgid == selfPID || (selfPGID > 0 && pgid == selfPGID) {
		return true
	}
	if pid > 0 && (pid == 1 || pid == selfPID) {
		return true
	}
	return false
}

func parsePSLStart(raw string) (time.Time, bool) {
	s := strings.Join(strings.Fields(raw), " ")
	if s == "" {
		return time.Time{}, false
	}
	for _, layout := range []string{time.ANSIC, "Mon Jan 2 15:04:05 2006"} {
		if t, err := time.ParseInLocation(layout, s, time.Local); err == nil {
			return t, true
		}
	}
	return time.Time{}, false
}

func (osProcessInspector) InspectGroup(id ProcessIdentity) GroupInspection {
	if isUnsafeSelfOrSystemProcess(id.PID, id.PGID) {
		return GroupInspection{
			Alive:            false,
			IdentityMismatch: true,
			Detail:           "refused_unsafe_self_or_system_pgid",
		}
	}
	psBin := resolvePSBinary()
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	out, err := exec.CommandContext(ctx, psBin, "-axo", "pid=,pgid=,stat=,rss=,comm=").Output()
	if err != nil {
		return GroupInspection{
			Alive:  false,
			Detail: "ps_unavailable",
		}
	}

	type procRow struct {
		pid  int
		pgid int
		rss  int64
		comm string
	}
	var rootRow *procRow
	var groupRows []procRow
	for _, line := range strings.Split(string(out), "\n") {
		fields := strings.Fields(line)
		if len(fields) < 5 {
			continue
		}
		p, err1 := strconv.Atoi(fields[0])
		g, err2 := strconv.Atoi(fields[1])
		stat := fields[2]
		rss, err3 := strconv.ParseInt(fields[3], 10, 64)
		if err1 != nil || err2 != nil || err3 != nil {
			continue
		}
		// Zombie (Z) processes are already dead and awaiting parent waitpid(); never count as live.
		if strings.HasPrefix(stat, "Z") {
			continue
		}
		comm := filepath.Base(strings.Join(fields[4:], " "))
		row := procRow{pid: p, pgid: g, rss: rss, comm: comm}
		if id.PID > 0 && p == id.PID {
			rc := row
			rootRow = &rc
		}
		if g == id.PGID {
			groupRows = append(groupRows, row)
		}
	}

	// If recorded root PID is alive, verify exact PGID and lstart match to prevent PID reuse errors.
	if rootRow != nil {
		if rootRow.pgid != id.PGID {
			return GroupInspection{
				Alive:            false,
				IdentityMismatch: true,
				Detail:           "pid_reused_pgid_mismatch",
			}
		}
		curStart := ""
		if stOut, stErr := exec.CommandContext(ctx, psBin, "-p", strconv.Itoa(rootRow.pid), "-o", "lstart=").Output(); stErr == nil {
			curStart = normalizePSField(stOut)
		}
		if id.StartTime != "" && curStart != "" && curStart != id.StartTime {
			return GroupInspection{
				Alive:            false,
				IdentityMismatch: true,
				Detail:           "pid_reused_start_time_mismatch",
			}
		}
		if id.CommandHint != "" && rootRow.comm != "" && !strings.EqualFold(filepath.Base(id.CommandHint), filepath.Base(rootRow.comm)) {
			// Command name mismatch alongside missing start time is treated conservatively as PID reuse.
			if id.StartTime == "" {
				return GroupInspection{
					Alive:            false,
					IdentityMismatch: true,
					Detail:           "pid_reused_command_mismatch",
				}
			}
		}
		pids := make([]int, 0, len(groupRows))
		var totalRSS int64
		for _, r := range groupRows {
			pids = append(pids, r.pid)
			totalRSS += r.rss
		}
		return GroupInspection{
			Alive:             len(groupRows) > 0,
			VerifiedMatch:     len(groupRows) > 0,
			RootAlive:         true,
			ProcessCount:      len(groupRows),
			TotalRSSKB:        totalRSS,
			PIDs:              pids,
			ObservedStartTime: curStart,
			CommandHint:       rootRow.comm,
			Detail:            "verified_root_and_pgid_match",
		}
	}

	// Root PID is gone; check whether orphaned descendant processes remain in the recorded PGID.
	if len(groupRows) == 0 {
		return GroupInspection{
			Alive:        false,
			ProcessCount: 0,
			Detail:       "process_group_vanished",
		}
	}

	// Guard against PGID reuse by an older unrelated process group: every genuine descendant
	// in our workload's PGID must have started at or after the recorded workload leader start time.
	if leaderT, ok := parsePSLStart(id.StartTime); ok {
		for _, r := range groupRows {
			if stOut, stErr := exec.CommandContext(ctx, psBin, "-p", strconv.Itoa(r.pid), "-o", "lstart=").Output(); stErr == nil {
				if memberT, ok2 := parsePSLStart(string(stOut)); ok2 {
					if memberT.Before(leaderT.Add(-5 * time.Second)) {
						return GroupInspection{
							Alive:            false,
							IdentityMismatch: true,
							Detail:           "pgid_reused_older_process_not_signaled",
						}
					}
				}
			}
		}
	}

	pids := make([]int, 0, len(groupRows))
	var totalRSS int64
	for _, r := range groupRows {
		pids = append(pids, r.pid)
		totalRSS += r.rss
	}
	return GroupInspection{
		Alive:         true,
		VerifiedMatch: true,
		RootAlive:     false,
		ProcessCount:  len(groupRows),
		TotalRSSKB:    totalRSS,
		PIDs:          pids,
		CommandHint:   groupRows[0].comm,
		Detail:        "verified_orphan_descendants_in_pgid",
	}
}

func (o osProcessInspector) ReapGroup(id ProcessIdentity) (bool, int, string, error) {
	if isUnsafeSelfOrSystemProcess(id.PID, id.PGID) {
		return false, 0, "refused_unsafe_self_or_system_pgid", ErrWorkloadProcessIdentityBad
	}
	ins := o.InspectGroup(id)
	if ins.IdentityMismatch {
		return false, 0, ins.Detail, ErrWorkloadProcessIdentityBad
	}
	if !ins.Alive || ins.ProcessCount == 0 {
		return true, 0, "already_exited", nil
	}
	if !ins.VerifiedMatch {
		return false, ins.ProcessCount, "unverified_process_identity", ErrWorkloadProcessIdentityBad
	}

	_ = syscall.Kill(-id.PGID, syscall.SIGTERM)
	deadline := time.Now().Add(400 * time.Millisecond)
	for time.Now().Before(deadline) {
		if err := syscall.Kill(-id.PGID, 0); errors.Is(err, syscall.ESRCH) {
			return true, 0, "reaped_sigterm", nil
		}
		time.Sleep(25 * time.Millisecond)
		if check := o.InspectGroup(id); !check.Alive || check.ProcessCount == 0 {
			return true, 0, "reaped_sigterm", nil
		}
	}

	_ = syscall.Kill(-id.PGID, syscall.SIGKILL)
	killDeadline := time.Now().Add(500 * time.Millisecond)
	for time.Now().Before(killDeadline) {
		if err := syscall.Kill(-id.PGID, 0); errors.Is(err, syscall.ESRCH) {
			return true, 0, "reaped_sigkill", nil
		}
		time.Sleep(25 * time.Millisecond)
		if check := o.InspectGroup(id); !check.Alive || check.ProcessCount == 0 {
			return true, 0, "reaped_sigkill", nil
		}
	}

	after := o.InspectGroup(id)
	if !after.Alive || after.ProcessCount == 0 {
		return true, 0, "reaped_sigkill", nil
	}
	return false, after.ProcessCount, "reap_incomplete", fmt.Errorf("pgid %d retained %d process(es) after SIGKILL", id.PGID, after.ProcessCount)
}

type persistedWorkloadObservations struct {
	SchemaVersion                 string           `json:"schema_version"`
	SavedAt                       string           `json:"saved_at"`
	BootID                        string           `json:"boot_id"`
	GrantsAuthority               bool             `json:"grants_authority"`
	EstablishesVerifiedCompletion bool             `json:"establishes_verified_completion"`
	LocalSchedulerCreated         bool             `json:"local_scheduler_created"`
	LocalLeaseAuthorityCreated    bool             `json:"local_lease_authority_created"`
	Workloads                     []WorkloadStatus `json:"workloads"`
}

// DeriveWorkloadID computes a deterministic, stable workload identifier from
// repository, task, attempt, logical occurrence, session, and kind bindings (#125).
func DeriveWorkloadID(repoID, taskID, attemptID, occurrenceID, sessionID, kind string) string {
	raw := fmt.Sprintf("repo=%s\x00task=%s\x00attempt=%s\x00occ=%s\x00sess=%s\x00kind=%s",
		strings.TrimSpace(repoID),
		strings.TrimSpace(taskID),
		strings.TrimSpace(attemptID),
		strings.TrimSpace(occurrenceID),
		strings.TrimSpace(sessionID),
		strings.TrimSpace(kind),
	)
	sum := sha256.Sum256([]byte(raw))
	return "wl_" + hex.EncodeToString(sum[:8])
}

func normalizeDesiredState(raw string) string {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "", DesiredRunning:
		return DesiredRunning
	case DesiredStopped:
		return DesiredStopped
	case DesiredCanceled, "cancelled":
		return DesiredCanceled
	default:
		return strings.ToLower(strings.TrimSpace(raw))
	}
}

func normalizeObservedState(raw string) string {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "":
		return ""
	case ObservedPending:
		return ObservedPending
	case ObservedStarting:
		return ObservedStarting
	case ObservedRunning, "ready":
		return ObservedRunning
	case ObservedStopping:
		return ObservedStopping
	case ObservedSucceeded:
		return ObservedSucceeded
	case ObservedFailed:
		return ObservedFailed
	case ObservedCanceled, "cancelled", "terminated":
		return ObservedCanceled
	case ObservedInterrupted:
		return ObservedInterrupted
	case ObservedOrphaned, "orphan":
		return ObservedOrphaned
	case ObservedDegraded:
		return ObservedDegraded
	case ObservedExited:
		return ObservedExited
	case ObservedUnsupported:
		return ObservedUnsupported
	case ObservedUnknown:
		return ObservedUnknown
	default:
		return strings.ToLower(strings.TrimSpace(raw))
	}
}

func isActiveObservedState(state string) bool {
	switch normalizeObservedState(state) {
	case ObservedPending, ObservedStarting, ObservedRunning, ObservedStopping:
		return true
	default:
		return false
	}
}

func isTerminalObservedState(state string) bool {
	switch normalizeObservedState(state) {
	case ObservedSucceeded, ObservedFailed, ObservedCanceled, ObservedInterrupted, ObservedUnsupported:
		return true
	default:
		return false
	}
}

func isRetryableObservedState(state string) bool {
	switch normalizeObservedState(state) {
	case ObservedFailed, ObservedInterrupted, ObservedExited:
		return true
	default:
		return false
	}
}

// WorkloadReconciler maintains declarative desired vs observed workload state (#125)
// without introducing a second distributed scheduler, lease authority, or completion plane.
type WorkloadReconciler struct {
	mu               sync.RWMutex
	workloads        map[string]*WorkloadStatus
	layers           *ExecutionLayerManager
	inspector        ProcessInspector
	statePath        string
	bootID           func() string
	now              func() time.Time
	maxActive        int
	maxTotal         int
	persistMu        sync.Mutex
	lastReconcileSum ReconcileSummary
}

func NewWorkloadReconciler() *WorkloadReconciler {
	return &WorkloadReconciler{
		workloads: make(map[string]*WorkloadStatus),
		inspector: osProcessInspector{},
		bootID:    DetectOSBootID,
		now:       func() time.Time { return time.Now().UTC() },
		maxActive: defaultMaxActiveWorkloads,
		maxTotal:  defaultMaxTotalWorkloads,
	}
}

func (r *WorkloadReconciler) WithLayerManager(lm *ExecutionLayerManager) *WorkloadReconciler {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.layers = lm
	return r
}

func (r *WorkloadReconciler) WithNowFunc(fn func() time.Time) *WorkloadReconciler {
	r.mu.Lock()
	defer r.mu.Unlock()
	if fn != nil {
		r.now = fn
	}
	return r
}

func (r *WorkloadReconciler) WithBootIDFunc(fn func() string) *WorkloadReconciler {
	r.mu.Lock()
	defer r.mu.Unlock()
	if fn != nil {
		r.bootID = fn
	}
	return r
}

func (r *WorkloadReconciler) WithProcessInspector(pi ProcessInspector) *WorkloadReconciler {
	r.mu.Lock()
	defer r.mu.Unlock()
	if pi != nil {
		r.inspector = pi
	}
	return r
}

func (r *WorkloadReconciler) WithLimits(maxActive, maxTotal int) *WorkloadReconciler {
	r.mu.Lock()
	defer r.mu.Unlock()
	if maxActive > 0 {
		r.maxActive = maxActive
	}
	if maxTotal > 0 {
		r.maxTotal = maxTotal
	}
	if r.maxTotal < r.maxActive {
		r.maxTotal = r.maxActive
	}
	return r
}

// DefaultWorkloadStatePath resolves the per-user local runtime observation index path
// used for crash/restart orphan reconciliation. Never resides inside a Git repository.
func DefaultWorkloadStatePath() string {
	if cfg, err := os.UserConfigDir(); err == nil && strings.TrimSpace(cfg) != "" {
		return filepath.Join(cfg, "darkmatter", "workstation-workloads.json")
	}
	return filepath.Join(os.TempDir(), "darkmatter-workstation-workloads.json")
}

// WithStatePath enables atomic 0600 local observation persistence for crash/restart
// orphan reconciliation. Strictly an observation index (never a scheduler or lease store).
func (r *WorkloadReconciler) WithStatePath(path string) *WorkloadReconciler {
	r.mu.Lock()
	r.statePath = strings.TrimSpace(path)
	r.mu.Unlock()
	if strings.TrimSpace(path) != "" {
		_ = r.LoadPersistedObservations()
	}
	return r
}

func (r *WorkloadReconciler) currentBootID() string {
	r.mu.RLock()
	fn := r.bootID
	r.mu.RUnlock()
	if fn != nil {
		return fn()
	}
	return DetectOSBootID()
}

func (r *WorkloadReconciler) currentInspector() ProcessInspector {
	r.mu.RLock()
	pi := r.inspector
	r.mu.RUnlock()
	if pi != nil {
		return pi
	}
	return osProcessInspector{}
}

func (r *WorkloadReconciler) nowUTC() time.Time {
	r.mu.RLock()
	fn := r.now
	r.mu.RUnlock()
	if fn != nil {
		return fn().UTC()
	}
	return time.Now().UTC()
}

// LoadPersistedObservations loads previously recorded local workload observations from disk
// so startup reconciliation can truthfully classify vanished processes as interrupted and
// surviving verified process groups as orphaned.
func (r *WorkloadReconciler) LoadPersistedObservations() error {
	r.mu.RLock()
	statePath := r.statePath
	r.mu.RUnlock()
	if statePath == "" {
		return nil
	}

	raw, err := os.ReadFile(statePath)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return err
	}
	var doc persistedWorkloadObservations
	if err := json.Unmarshal(raw, &doc); err != nil {
		return err
	}
	if doc.SchemaVersion != WorkloadObservationsSchemaVersion {
		return fmt.Errorf("unsupported workload observations schema %q", doc.SchemaVersion)
	}

	r.mu.Lock()
	defer r.mu.Unlock()
	for _, item := range doc.Workloads {
		wid := strings.TrimSpace(item.Spec.WorkloadID)
		if wid == "" {
			continue
		}
		if _, exists := r.workloads[wid]; exists {
			continue
		}
		cp := cloneWorkloadStatus(item)
		cp.SchemaVersion = WorkloadSchemaVersion
		cp.GrantsAuthority = false
		cp.EstablishesVerifiedCompletion = false
		cp.LocalSchedulerCreated = false
		cp.LocalLeaseAuthorityCreated = false
		if cp.BootID == "" {
			cp.BootID = doc.BootID
		}
		if cp.WorkerGeneration <= 0 {
			cp.WorkerGeneration = 1
		}
		if cp.Attempt <= 0 {
			cp.Attempt = 1
		}
		r.workloads[wid] = &cp
	}
	r.pruneOverflowLocked()
	return nil
}

func (r *WorkloadReconciler) persistObservations() {
	r.mu.RLock()
	statePath := r.statePath
	if statePath == "" {
		r.mu.RUnlock()
		return
	}
	list := r.listLocked()
	bootID := ""
	if r.bootID != nil {
		bootID = r.bootID()
	}
	nowStr := r.now().UTC().Format(time.RFC3339)
	r.mu.RUnlock()

	doc := persistedWorkloadObservations{
		SchemaVersion:                 WorkloadObservationsSchemaVersion,
		SavedAt:                       nowStr,
		BootID:                        bootID,
		GrantsAuthority:               false,
		EstablishesVerifiedCompletion: false,
		LocalSchedulerCreated:         false,
		LocalLeaseAuthorityCreated:    false,
		Workloads:                     list,
	}
	data, err := json.MarshalIndent(doc, "", "  ")
	if err != nil || len(data) > maxWorkloadStateBytes {
		return
	}

	r.persistMu.Lock()
	defer r.persistMu.Unlock()
	dir := filepath.Dir(statePath)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return
	}
	tmp, err := os.CreateTemp(dir, ".workloads-*.tmp")
	if err != nil {
		return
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
		return
	}
	if _, err := tmp.Write(data); err != nil {
		_ = tmp.Close()
		return
	}
	if err := tmp.Sync(); err != nil {
		_ = tmp.Close()
		return
	}
	if err := tmp.Close(); err != nil {
		return
	}
	if err := os.Rename(tmpName, statePath); err != nil {
		return
	}
	cleanupTmp = false
}

func cloneWorkloadStatus(st WorkloadStatus) WorkloadStatus {
	out := st
	if st.Spec.ExternalEffectTargets != nil {
		out.Spec.ExternalEffectTargets = append([]string(nil), st.Spec.ExternalEffectTargets...)
	}
	if st.Spec.Process != nil {
		p := *st.Spec.Process
		out.Spec.Process = &p
	}
	if st.ReplacedWorkers != nil {
		out.ReplacedWorkers = append([]string(nil), st.ReplacedWorkers...)
	}
	if st.ExitCode != nil {
		c := *st.ExitCode
		out.ExitCode = &c
	}
	if st.OrphanProcess != nil {
		op := *st.OrphanProcess
		out.OrphanProcess = &op
	}
	if st.Admission != nil {
		a := *st.Admission
		out.Admission = &a
	}
	if st.CleanupReport != nil {
		cr := *st.CleanupReport
		if cr.ResidualPaths != nil {
			cr.ResidualPaths = append([]string(nil), cr.ResidualPaths...)
		}
		out.CleanupReport = &cr
	}
	if st.ProcessIdentity != nil {
		pi := *st.ProcessIdentity
		out.ProcessIdentity = &pi
	}
	if st.ProcessTree != nil {
		pt := *st.ProcessTree
		out.ProcessTree = &pt
	}
	return out
}

func (r *WorkloadReconciler) RegisterWithAdmission(spec WorkloadSpec, decision AdmissionDecision) (WorkloadStatus, error) {
	if !decision.Admitted || decision.FallbackOccurred {
		return WorkloadStatus{}, fmt.Errorf("%w: %s", ErrIsolationBoundaryDenied, decision.Reason)
	}
	st, err := r.Register(spec)
	if err != nil {
		return WorkloadStatus{}, err
	}
	r.mu.Lock()
	if cur, ok := r.workloads[st.Spec.WorkloadID]; ok {
		dCopy := decision
		cur.Admission = &dCopy
		st = cloneWorkloadStatus(*cur)
	}
	r.mu.Unlock()
	r.persistObservations()
	return st, nil
}

func (r *WorkloadReconciler) Register(spec WorkloadSpec) (WorkloadStatus, error) {
	spec.RepoID = strings.TrimSpace(spec.RepoID)
	if spec.RepoID == "" {
		return WorkloadStatus{}, errors.New("repo_id is required")
	}
	spec.CanonicalRepoRoot = strings.TrimSpace(spec.CanonicalRepoRoot)
	spec.TaskID = strings.TrimSpace(spec.TaskID)
	spec.AttemptID = strings.TrimSpace(spec.AttemptID)
	spec.LogicalOccurrenceID = strings.TrimSpace(spec.LogicalOccurrenceID)
	spec.SessionID = strings.TrimSpace(spec.SessionID)
	spec.WorkerID = strings.TrimSpace(spec.WorkerID)
	spec.RevisionSHA = strings.TrimSpace(spec.RevisionSHA)
	spec.WorkloadID = strings.TrimSpace(spec.WorkloadID)
	if spec.WorkloadID == "" {
		spec.WorkloadID = DeriveWorkloadID(spec.RepoID, spec.TaskID, spec.AttemptID, spec.LogicalOccurrenceID, spec.SessionID, spec.Kind)
	}
	if spec.AttemptID == "" {
		spec.AttemptID = "att-1"
	}
	spec.DesiredState = normalizeDesiredState(spec.DesiredState)
	if spec.RestartPolicy == "" {
		spec.RestartPolicy = RestartNever
	}
	if spec.MaxRetries < 0 {
		spec.MaxRetries = 0
	}
	if spec.MaxRetries > maxWorkloadRetriesCap {
		spec.MaxRetries = maxWorkloadRetriesCap // bounded retries (#115/#125)
	}
	if spec.DeadlineAt != "" {
		if _, err := time.Parse(time.RFC3339, spec.DeadlineAt); err != nil {
			return WorkloadStatus{}, fmt.Errorf("invalid deadline_at (RFC3339 required): %w", err)
		}
	}
	now := r.nowUTC()
	if spec.AuthorityExpiresAt != "" {
		exp, err := time.Parse(time.RFC3339, spec.AuthorityExpiresAt)
		if err != nil {
			return WorkloadStatus{}, fmt.Errorf("invalid authority_expires_at (RFC3339 required): %w", err)
		}
		if !now.Before(exp) {
			return WorkloadStatus{}, fmt.Errorf("%w: authority expired at %s", ErrWorkloadAuthorityDenied, spec.AuthorityExpiresAt)
		}
	}
	if spec.RulePaused && spec.DesiredState == DesiredRunning {
		return WorkloadStatus{}, ErrWorkloadRulePaused
	}

	bootID := r.currentBootID()
	nowStr := now.Format(time.RFC3339)

	r.mu.Lock()
	if existing, ok := r.workloads[spec.WorkloadID]; ok {
		// Enforce immutable repository / task identity binding (wrong-repo hijack prevention).
		if existing.Spec.RepoID != spec.RepoID {
			r.mu.Unlock()
			return WorkloadStatus{}, fmt.Errorf("%w: workload %s bound to repo %q, got %q", ErrWorkloadIdentityConflict, spec.WorkloadID, existing.Spec.RepoID, spec.RepoID)
		}
		if existing.Spec.CanonicalRepoRoot != "" && spec.CanonicalRepoRoot != "" && existing.Spec.CanonicalRepoRoot != spec.CanonicalRepoRoot {
			r.mu.Unlock()
			return WorkloadStatus{}, fmt.Errorf("%w: canonical repo root mismatch", ErrWorkloadIdentityConflict)
		}
		if existing.Spec.TaskID != "" && spec.TaskID != "" && existing.Spec.TaskID != spec.TaskID {
			r.mu.Unlock()
			return WorkloadStatus{}, fmt.Errorf("%w: workload %s bound to task %q, got %q", ErrWorkloadIdentityConflict, spec.WorkloadID, existing.Spec.TaskID, spec.TaskID)
		}
		if existing.AuthorityRevoked || existing.AuthorityExpired {
			r.mu.Unlock()
			return WorkloadStatus{}, ErrWorkloadAuthorityDenied
		}
		// Idempotent re-registration preserves stable identity, attempt history, and event seq.
		if spec.SessionID != "" {
			existing.Spec.SessionID = spec.SessionID
		}
		if spec.ReceiptRef != "" {
			existing.Spec.ReceiptRef = spec.ReceiptRef
		}
		if spec.RevisionSHA != "" {
			existing.Spec.RevisionSHA = spec.RevisionSHA
		}
		if spec.Process != nil {
			p := *spec.Process
			if p.BootID == "" {
				p.BootID = bootID
			}
			existing.ProcessIdentity = &p
			existing.Spec.Process = &p
		}
		existing.UpdatedAt = nowStr
		out := cloneWorkloadStatus(*existing)
		r.mu.Unlock()
		r.persistObservations()
		return out, nil
	}

	// Enforce bounded active workload capacity (resource exhaustion protection).
	activeCount := 0
	for _, cur := range r.workloads {
		if isActiveObservedState(cur.ObservedState) {
			activeCount++
		}
	}
	if activeCount >= r.maxActive {
		r.mu.Unlock()
		return WorkloadStatus{}, fmt.Errorf("%w (limit=%d)", ErrWorkloadCapacityExhausted, r.maxActive)
	}

	obsState := ObservedPending
	startedAt := ""
	if spec.SessionID != "" || (spec.Process != nil && spec.Process.PID > 0) {
		obsState = ObservedStarting
		startedAt = nowStr
	}

	var procID *ProcessIdentity
	if spec.Process != nil && (spec.Process.PID > 0 || spec.Process.PGID > 0) {
		p := *spec.Process
		if p.BootID == "" {
			p.BootID = bootID
		}
		if p.CapturedAt == "" {
			p.CapturedAt = nowStr
		}
		procID = &p
	}

	st := &WorkloadStatus{
		SchemaVersion:                 WorkloadSchemaVersion,
		Spec:                          spec,
		ObservedState:                 obsState,
		Readiness:                     ReadinessNotReady,
		Health:                        HealthUnknown,
		Attempt:                       1,
		RetriesUsed:                   0,
		WorkerGeneration:              1,
		GrantsAuthority:               false, // Hard governance invariant: workload state NEVER grants authority
		EstablishesVerifiedCompletion: false, // Hard governance invariant: workload state NEVER proves completion
		LocalSchedulerCreated:         false, // Hard invariant: no second scheduler in Darkmatter
		LocalLeaseAuthorityCreated:    false, // Hard invariant: no second lease store in Darkmatter
		ProcessIdentity:               procID,
		BootID:                        bootID,
		CreatedAt:                     nowStr,
		StartedAt:                     startedAt,
		UpdatedAt:                     nowStr,
	}
	r.workloads[spec.WorkloadID] = st
	r.pruneOverflowLocked()
	out := cloneWorkloadStatus(*st)
	r.mu.Unlock()
	r.persistObservations()
	return out, nil
}

// BindSessionProcess captures verified OS process identity (PID, PGID, lstart, comm)
// from a live terminal session so crash/restart reconciliation can verify orphan ownership.
func (r *WorkloadReconciler) BindSessionProcess(workloadID string, termMgr *terminal.Manager) (WorkloadStatus, bool) {
	if termMgr == nil {
		return WorkloadStatus{}, false
	}
	r.mu.RLock()
	st, ok := r.workloads[workloadID]
	if !ok {
		r.mu.RUnlock()
		return WorkloadStatus{}, false
	}
	sid := st.Spec.SessionID
	r.mu.RUnlock()
	if sid == "" {
		return WorkloadStatus{}, false
	}
	sess, found := termMgr.Get(sid)
	if !found {
		return WorkloadStatus{}, false
	}
	info := sess.Info(true)
	bootID := r.currentBootID()
	pi := r.currentInspector().CaptureProcess(info.PID, info.PGID, bootID)
	now := r.nowUTC()

	r.mu.Lock()
	st, ok = r.workloads[workloadID]
	if !ok {
		r.mu.Unlock()
		return WorkloadStatus{}, false
	}
	st.ProcessIdentity = &pi
	st.Spec.Process = &pi
	st.BootID = bootID
	if st.StartedAt == "" {
		st.StartedAt = now.Format(time.RFC3339)
	}
	applyLiveSessionAccountingLocked(st, info, now)
	out := cloneWorkloadStatus(*st)
	r.mu.Unlock()
	r.persistObservations()
	return out, true
}

func (r *WorkloadReconciler) Get(workloadID string) (WorkloadStatus, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	st, ok := r.workloads[strings.TrimSpace(workloadID)]
	if !ok {
		return WorkloadStatus{}, false
	}
	return cloneWorkloadStatus(*st), true
}

// ApplyEvent applies a lifecycle observation with monotonic sequence guard, repository
// binding check, and worker-generation fencing so duplicate, out-of-order, wrong-repo,
// or stale replaced-worker events never regress newer workload state (#125).
func (r *WorkloadReconciler) ApplyEvent(ev LifecycleEvent) (WorkloadStatus, bool) {
	res := r.ApplyEventDetailed(ev)
	return res.Status, res.Applied
}

func (r *WorkloadReconciler) ApplyEventDetailed(ev LifecycleEvent) EventApplyResult {
	now := r.nowUTC()
	nowStr := now.Format(time.RFC3339)

	r.mu.Lock()
	st, ok := r.workloads[strings.TrimSpace(ev.WorkloadID)]
	if !ok {
		r.mu.Unlock()
		return EventApplyResult{Applied: false, Reason: "workload_not_found"}
	}
	if repo := strings.TrimSpace(ev.RepoID); repo != "" && repo != st.Spec.RepoID {
		out := cloneWorkloadStatus(*st)
		r.mu.Unlock()
		return EventApplyResult{Applied: false, Reason: "wrong_repository", Status: out}
	}
	if ev.WorkerGeneration > 0 && ev.WorkerGeneration < st.WorkerGeneration {
		out := cloneWorkloadStatus(*st)
		r.mu.Unlock()
		return EventApplyResult{Applied: false, Reason: "stale_worker_generation", Status: out}
	}
	if wid := strings.TrimSpace(ev.WorkerID); wid != "" {
		for _, old := range st.ReplacedWorkers {
			if old == wid {
				out := cloneWorkloadStatus(*st)
				r.mu.Unlock()
				return EventApplyResult{Applied: false, Reason: "replaced_worker_fenced", Status: out}
			}
		}
		if st.Spec.WorkerID != "" && st.Spec.WorkerID != wid && ev.WorkerGeneration <= st.WorkerGeneration {
			out := cloneWorkloadStatus(*st)
			r.mu.Unlock()
			return EventApplyResult{Applied: false, Reason: "worker_id_mismatch", Status: out}
		}
	}
	if ev.Seq > 0 && ev.Seq <= st.LastEventSeq {
		out := cloneWorkloadStatus(*st)
		r.mu.Unlock()
		return EventApplyResult{Applied: false, Reason: "stale_or_duplicate_sequence", Status: out}
	}

	nextState := normalizeObservedState(ev.ObservedState)
	if (st.AuthorityRevoked || st.AuthorityExpired || st.Spec.DesiredState == DesiredCanceled) && isActiveObservedState(nextState) {
		out := cloneWorkloadStatus(*st)
		r.mu.Unlock()
		return EventApplyResult{Applied: false, Reason: "terminal_or_revoked_workload_cannot_resume_via_event", Status: out}
	}

	if ev.Seq > 0 {
		st.LastEventSeq = ev.Seq
	}
	if ev.RulePaused != nil {
		st.Spec.RulePaused = *ev.RulePaused
	}
	if nextState != "" {
		st.ObservedState = nextState
		switch nextState {
		case ObservedStarting:
			if st.StartedAt == "" {
				st.StartedAt = nowStr
			}
			if ev.Readiness == "" {
				st.Readiness = ReadinessNotReady
			}
		case ObservedRunning:
			if st.StartedAt == "" {
				st.StartedAt = nowStr
			}
			if ev.Readiness == "" {
				st.Readiness = ReadinessReady
			}
			if ev.Health == "" {
				st.Health = HealthHealthy
			}
		case ObservedStopping:
			st.Readiness = ReadinessNotReady
		case ObservedSucceeded:
			st.Readiness = ReadinessNotReady
			st.EndedAt = nowStr
			if st.ExitCategory == "" {
				st.ExitCategory = "completed"
			}
		case ObservedFailed:
			st.Readiness = ReadinessNotReady
			st.Health = HealthUnhealthy
			st.EndedAt = nowStr
			if st.ExitCategory == "" {
				st.ExitCategory = "failed"
			}
		case ObservedCanceled:
			st.Readiness = ReadinessNotReady
			st.EndedAt = nowStr
			if st.ExitCategory == "" {
				st.ExitCategory = "canceled"
			}
		case ObservedInterrupted:
			st.Readiness = ReadinessNotReady
			st.Health = HealthUnknown
			st.EndedAt = nowStr
			st.ExitCategory = "interrupted"
		case ObservedOrphaned:
			st.Readiness = ReadinessNotReady
			st.Health = HealthDegraded
			st.OrphanDetected = true
			st.ExitCategory = "orphaned"
		}
	}
	if ev.Readiness != "" {
		st.Readiness = ev.Readiness
	}
	if ev.Health != "" {
		st.Health = ev.Health
	}
	if ev.ExitCode != nil {
		c := *ev.ExitCode
		st.ExitCode = &c
	}
	if ev.ExitReason != "" {
		st.ExitReason = ev.ExitReason
	}
	if ev.RevisionSHA != "" {
		st.Spec.RevisionSHA = ev.RevisionSHA
	}
	if ev.ReceiptRef != "" {
		st.Spec.ReceiptRef = ev.ReceiptRef
	}
	st.GrantsAuthority = false
	st.EstablishesVerifiedCompletion = false
	st.LocalSchedulerCreated = false
	st.LocalLeaseAuthorityCreated = false
	evaluateRetryEligibilityLocked(st, now)
	updateWallDurationLocked(st, now)
	st.UpdatedAt = nowStr
	out := cloneWorkloadStatus(*st)
	r.mu.Unlock()
	r.persistObservations()
	return EventApplyResult{Applied: true, Status: out}
}

func (r *WorkloadReconciler) RequestCancel(workloadID, reason string, termMgr *terminal.Manager) (WorkloadStatus, bool) {
	st, err := r.CancelScoped(workloadID, "", reason, termMgr)
	if err != nil {
		return WorkloadStatus{}, false
	}
	return st, true
}

// CancelScoped transitions a workload through stopping -> canceled, enforces optional
// repo scope validation, terminates live PTY or verified orphan PGID, confirms zero
// surviving descendants, and verifies execution-layer attempt cleanup (#125).
func (r *WorkloadReconciler) CancelScoped(workloadID, expectedRepoID, reason string, termMgr *terminal.Manager) (WorkloadStatus, error) {
	reason = strings.TrimSpace(reason)
	if reason == "" {
		reason = "user_canceled"
	}

	r.mu.Lock()
	st, ok := r.workloads[strings.TrimSpace(workloadID)]
	if !ok {
		r.mu.Unlock()
		return WorkloadStatus{}, ErrWorkloadNotFound
	}
	if exp := strings.TrimSpace(expectedRepoID); exp != "" && exp != st.Spec.RepoID {
		r.mu.Unlock()
		return WorkloadStatus{}, fmt.Errorf("%w: workload bound to %q, got %q", ErrWorkloadScopeMismatch, st.Spec.RepoID, exp)
	}
	st.Spec.DesiredState = DesiredCanceled
	st.ObservedState = ObservedStopping
	st.Readiness = ReadinessNotReady
	st.ExitReason = reason
	st.ExitCategory = "canceled"
	st.RetryAllowed = false
	st.RetryBlockedReason = "explicitly_canceled"
	sid := st.Spec.SessionID
	attID := st.Spec.AttemptID
	layerMgr := r.layers
	var procCopy *ProcessIdentity
	if st.ProcessIdentity != nil {
		p := *st.ProcessIdentity
		procCopy = &p
	}
	r.mu.Unlock()

	orphanRemaining := r.terminateAndVerifyZeroOrphans(sid, procCopy, reason, termMgr)

	var cleanRep *AttemptCleanupReport
	cleanupVerified := orphanRemaining == 0
	if attID != "" && layerMgr != nil {
		rep, existed := layerMgr.CleanupAttempt(context.Background(), attID)
		if existed {
			cleanRep = &rep
			cleanupVerified = cleanupVerified && rep.WorktreeRemoved && rep.TempStateRemoved && rep.TargetsReleased && rep.AuthorityRevoked && len(rep.ResidualPaths) == 0
		}
	}

	endNow := r.nowUTC()
	r.mu.Lock()
	st, ok = r.workloads[strings.TrimSpace(workloadID)]
	if !ok {
		r.mu.Unlock()
		return WorkloadStatus{}, ErrWorkloadNotFound
	}
	st.ObservedState = ObservedCanceled
	st.Readiness = ReadinessNotReady
	st.Health = HealthUnknown
	st.OrphanDetected = orphanRemaining > 0
	if orphanRemaining == 0 {
		st.OrphanProcess = nil
	}
	st.Resources.OrphanDescendants = orphanRemaining
	st.Resources.ProcessCount = orphanRemaining
	st.CleanupVerified = cleanupVerified
	st.CleanupReport = cleanRep
	st.EndedAt = endNow.Format(time.RFC3339)
	updateWallDurationLocked(st, endNow)
	st.UpdatedAt = endNow.Format(time.RFC3339)
	out := cloneWorkloadStatus(*st)
	r.mu.Unlock()
	r.persistObservations()
	return out, nil
}

func (r *WorkloadReconciler) RevokeAuthority(workloadID string, termMgr *terminal.Manager) (WorkloadStatus, bool) {
	r.mu.Lock()
	st, ok := r.workloads[strings.TrimSpace(workloadID)]
	if !ok {
		r.mu.Unlock()
		return WorkloadStatus{}, false
	}
	st.AuthorityRevoked = true
	st.Spec.DesiredState = DesiredStopped
	st.ObservedState = ObservedStopping
	st.Readiness = ReadinessNotReady
	st.RetryAllowed = false
	st.RetryBlockedReason = "authority_revoked"
	st.ExitReason = "authority_revoked"
	st.ExitCategory = "authority_revoked"
	sid := st.Spec.SessionID
	attID := st.Spec.AttemptID
	layerMgr := r.layers
	var procCopy *ProcessIdentity
	if st.ProcessIdentity != nil {
		p := *st.ProcessIdentity
		procCopy = &p
	}
	r.mu.Unlock()

	orphanRemaining := r.terminateAndVerifyZeroOrphans(sid, procCopy, "authority_revoked", termMgr)

	var cleanRep *AttemptCleanupReport
	cleanupVerified := orphanRemaining == 0
	if attID != "" && layerMgr != nil {
		rep, existed := layerMgr.CleanupAttempt(context.Background(), attID)
		if existed {
			cleanRep = &rep
			cleanupVerified = cleanupVerified && rep.WorktreeRemoved && rep.TempStateRemoved && rep.TargetsReleased && rep.AuthorityRevoked && len(rep.ResidualPaths) == 0
		}
	}

	endNow := r.nowUTC()
	r.mu.Lock()
	st, ok = r.workloads[strings.TrimSpace(workloadID)]
	if !ok {
		r.mu.Unlock()
		return WorkloadStatus{}, false
	}
	st.ObservedState = ObservedCanceled
	st.Readiness = ReadinessNotReady
	st.Health = HealthUnhealthy
	st.OrphanDetected = orphanRemaining > 0
	if orphanRemaining == 0 {
		st.OrphanProcess = nil
	}
	st.Resources.OrphanDescendants = orphanRemaining
	st.Resources.ProcessCount = orphanRemaining
	st.CleanupVerified = cleanupVerified
	st.CleanupReport = cleanRep
	st.EndedAt = endNow.Format(time.RFC3339)
	updateWallDurationLocked(st, endNow)
	st.UpdatedAt = endNow.Format(time.RFC3339)
	out := cloneWorkloadStatus(*st)
	r.mu.Unlock()
	r.persistObservations()
	return out, true
}

// RequestRetry executes an explicit, opt-in bounded retry transition strictly obeying
// restart_policy, max_retries budget, authority validity, rule pause, deadline, and
// ambiguous external effect guards. Never allows silent infinite restart loops (#125).
func (r *WorkloadReconciler) RequestRetry(workloadID string, req RetryRequest, termMgr *terminal.Manager) (WorkloadStatus, error) {
	now := r.nowUTC()
	nowStr := now.Format(time.RFC3339)

	r.mu.Lock()
	st, ok := r.workloads[strings.TrimSpace(workloadID)]
	if !ok {
		r.mu.Unlock()
		return WorkloadStatus{}, ErrWorkloadNotFound
	}
	if repo := strings.TrimSpace(req.RepoID); repo != "" && repo != st.Spec.RepoID {
		r.mu.Unlock()
		return cloneWorkloadStatus(*st), fmt.Errorf("%w: expected repo %q, got %q", ErrWorkloadScopeMismatch, st.Spec.RepoID, repo)
	}
	evaluateAuthorityExpiryLocked(st, now)
	evaluateRetryEligibilityLocked(st, now)
	if !st.RetryAllowed {
		reason := st.RetryBlockedReason
		if reason == "" {
			reason = "workload_not_in_retryable_failure_state"
		}
		out := cloneWorkloadStatus(*st)
		r.mu.Unlock()
		return out, fmt.Errorf("%w: %s", ErrWorkloadRetryBlocked, reason)
	}

	st.RetriesUsed++
	st.Attempt++
	st.WorkerGeneration++
	if st.Spec.WorkerID != "" && req.WorkerID != "" && req.WorkerID != st.Spec.WorkerID {
		appendReplacedWorkerLocked(st, st.Spec.WorkerID)
	}
	if strings.TrimSpace(req.WorkerID) != "" {
		st.Spec.WorkerID = strings.TrimSpace(req.WorkerID)
	}
	if strings.TrimSpace(req.AttemptID) != "" {
		st.Spec.AttemptID = strings.TrimSpace(req.AttemptID)
	} else {
		st.Spec.AttemptID = fmt.Sprintf("att-%d", st.Attempt)
	}
	if strings.TrimSpace(req.SessionID) != "" {
		st.Spec.SessionID = strings.TrimSpace(req.SessionID)
	}
	if strings.TrimSpace(req.RevisionSHA) != "" {
		st.Spec.RevisionSHA = strings.TrimSpace(req.RevisionSHA)
	}
	if strings.TrimSpace(req.ReceiptRef) != "" {
		st.Spec.ReceiptRef = strings.TrimSpace(req.ReceiptRef)
	}
	st.ObservedState = ObservedStarting
	st.Readiness = ReadinessNotReady
	st.Health = HealthUnknown
	st.ExitCode = nil
	st.ExitReason = ""
	st.ExitCategory = ""
	st.OrphanDetected = false
	st.OrphanProcess = nil
	st.EndedAt = ""
	st.StartedAt = nowStr
	st.RetryAllowed = false
	st.RetryBlockedReason = ""
	st.ReconcileNote = fmt.Sprintf("explicit_retry_attempt_%d_of_%d", st.RetriesUsed, st.Spec.MaxRetries)
	st.UpdatedAt = nowStr
	sid := st.Spec.SessionID
	out := cloneWorkloadStatus(*st)
	r.mu.Unlock()

	if sid != "" && termMgr != nil {
		if bound, ok := r.BindSessionProcess(workloadID, termMgr); ok {
			out = bound
		}
	}
	r.persistObservations()
	return out, nil
}

// ReplaceWorker hands off an active workload to a replacement worker/session while
// terminating the prior worker's session/PGID and fencing stale events from the old worker.
func (r *WorkloadReconciler) ReplaceWorker(workloadID string, req ReplaceWorkerRequest, termMgr *terminal.Manager) (WorkloadStatus, error) {
	newWorker := strings.TrimSpace(req.NewWorkerID)
	if newWorker == "" {
		return WorkloadStatus{}, errors.New("new_worker_id is required")
	}
	now := r.nowUTC()
	nowStr := now.Format(time.RFC3339)

	r.mu.Lock()
	st, ok := r.workloads[strings.TrimSpace(workloadID)]
	if !ok {
		r.mu.Unlock()
		return WorkloadStatus{}, ErrWorkloadNotFound
	}
	if repo := strings.TrimSpace(req.RepoID); repo != "" && repo != st.Spec.RepoID {
		r.mu.Unlock()
		return cloneWorkloadStatus(*st), fmt.Errorf("%w: workload bound to %q, got %q", ErrWorkloadScopeMismatch, st.Spec.RepoID, repo)
	}
	evaluateAuthorityExpiryLocked(st, now)
	if st.AuthorityRevoked || st.AuthorityExpired {
		r.mu.Unlock()
		return cloneWorkloadStatus(*st), ErrWorkloadAuthorityDenied
	}
	if st.Spec.RulePaused {
		r.mu.Unlock()
		return cloneWorkloadStatus(*st), ErrWorkloadRulePaused
	}
	if st.Spec.DesiredState != DesiredRunning {
		r.mu.Unlock()
		return cloneWorkloadStatus(*st), errors.New("cannot replace worker when desired_state is not running")
	}

	oldSession := st.Spec.SessionID
	oldAttempt := st.Spec.AttemptID
	oldWorker := st.Spec.WorkerID
	layerMgr := r.layers
	var oldProc *ProcessIdentity
	if st.ProcessIdentity != nil {
		p := *st.ProcessIdentity
		oldProc = &p
	}
	r.mu.Unlock()

	reason := strings.TrimSpace(req.Reason)
	if reason == "" {
		reason = "worker_replaced"
	}
	if oldSession != "" || oldProc != nil {
		_ = r.terminateAndVerifyZeroOrphans(oldSession, oldProc, reason, termMgr)
	}
	if oldAttempt != "" && layerMgr != nil {
		_, _ = layerMgr.CleanupAttempt(context.Background(), oldAttempt)
	}

	r.mu.Lock()
	st, ok = r.workloads[strings.TrimSpace(workloadID)]
	if !ok {
		r.mu.Unlock()
		return WorkloadStatus{}, ErrWorkloadNotFound
	}
	if oldWorker != "" && oldWorker != newWorker {
		appendReplacedWorkerLocked(st, oldWorker)
	}
	st.WorkerGeneration++
	st.Spec.WorkerID = newWorker
	if strings.TrimSpace(req.NewSessionID) != "" {
		st.Spec.SessionID = strings.TrimSpace(req.NewSessionID)
	} else {
		st.Spec.SessionID = ""
	}
	if strings.TrimSpace(req.NewAttemptID) != "" {
		st.Spec.AttemptID = strings.TrimSpace(req.NewAttemptID)
	}
	if strings.TrimSpace(req.RevisionSHA) != "" {
		st.Spec.RevisionSHA = strings.TrimSpace(req.RevisionSHA)
	}
	if strings.TrimSpace(req.ReceiptRef) != "" {
		st.Spec.ReceiptRef = strings.TrimSpace(req.ReceiptRef)
	}
	st.ProcessIdentity = nil
	st.Spec.Process = nil
	st.OrphanDetected = false
	st.OrphanProcess = nil
	st.ObservedState = ObservedStarting
	st.Readiness = ReadinessNotReady
	st.Health = HealthUnknown
	st.ExitCode = nil
	st.ExitReason = ""
	st.ExitCategory = ""
	st.ReconcileNote = fmt.Sprintf("worker_replaced_gen_%d", st.WorkerGeneration)
	st.UpdatedAt = nowStr
	newSID := st.Spec.SessionID
	out := cloneWorkloadStatus(*st)
	r.mu.Unlock()

	if newSID != "" && termMgr != nil {
		if bound, ok := r.BindSessionProcess(workloadID, termMgr); ok {
			out = bound
		}
	}
	r.persistObservations()
	return out, nil
}

// ReapOrphan explicitly reaps a verified orphaned process group belonging to a
// tracked workload under explicit repository scope. Refuses to signal if process
// identity verification fails (e.g., OS PID reuse or reboot) (#125).
func (r *WorkloadReconciler) ReapOrphan(workloadID, expectedRepoID, reason string) (ReapReport, error) {
	reason = strings.TrimSpace(reason)
	if reason == "" {
		reason = "orphan_reaped"
	}
	now := r.nowUTC()
	curBoot := r.currentBootID()

	r.mu.Lock()
	st, ok := r.workloads[strings.TrimSpace(workloadID)]
	if !ok {
		r.mu.Unlock()
		return ReapReport{}, ErrWorkloadNotFound
	}
	if exp := strings.TrimSpace(expectedRepoID); exp != "" && exp != st.Spec.RepoID {
		out := cloneWorkloadStatus(*st)
		r.mu.Unlock()
		return ReapReport{WorkloadID: workloadID, Reaped: false, Reason: "wrong_repository", Status: out},
			fmt.Errorf("%w: workload bound to %q, got %q", ErrWorkloadScopeMismatch, st.Spec.RepoID, exp)
	}
	if st.BootID != "" && curBoot != "" && st.BootID != curBoot {
		st.ObservedState = ObservedInterrupted
		st.OrphanDetected = false
		st.OrphanProcess = nil
		st.ExitReason = "killed_after_reboot"
		st.ExitCategory = "interrupted"
		st.ReconcileNote = "os_boot_id_changed_refused_to_signal"
		st.UpdatedAt = now.Format(time.RFC3339)
		out := cloneWorkloadStatus(*st)
		r.mu.Unlock()
		r.persistObservations()
		return ReapReport{WorkloadID: workloadID, Reaped: false, Reason: "os_boot_id_changed_refused_to_signal", Status: out}, ErrWorkloadProcessIdentityBad
	}
	var procCopy *ProcessIdentity
	if st.ProcessIdentity != nil {
		p := *st.ProcessIdentity
		procCopy = &p
	}
	attID := st.Spec.AttemptID
	layerMgr := r.layers
	r.mu.Unlock()

	if procCopy == nil || procCopy.PGID <= 1 {
		stCur, _ := r.Get(workloadID)
		return ReapReport{WorkloadID: workloadID, Reaped: false, Reason: "no_recorded_process_group", Status: stCur}, ErrWorkloadProcessIdentityBad
	}

	reaped, remaining, detail, err := r.currentInspector().ReapGroup(*procCopy)
	if errors.Is(err, ErrWorkloadProcessIdentityBad) {
		// Identity mismatch (PID reuse): NEVER signal, truthfully transition to interrupted!
		r.mu.Lock()
		if st, ok := r.workloads[strings.TrimSpace(workloadID)]; ok {
			st.ObservedState = ObservedInterrupted
			st.Readiness = ReadinessNotReady
			st.Health = HealthUnknown
			st.OrphanDetected = false
			st.OrphanProcess = nil
			st.ExitReason = "pid_reused_unrelated_process_not_signaled"
			st.ExitCategory = "interrupted"
			st.ReconcileNote = detail
			st.EndedAt = now.Format(time.RFC3339)
			st.UpdatedAt = now.Format(time.RFC3339)
			out := cloneWorkloadStatus(*st)
			r.mu.Unlock()
			r.persistObservations()
			return ReapReport{WorkloadID: workloadID, Reaped: false, Reason: detail, OrphanDescendants: 0, Status: out}, err
		}
		r.mu.Unlock()
		return ReapReport{WorkloadID: workloadID, Reaped: false, Reason: detail}, err
	}

	var cleanRep *AttemptCleanupReport
	cleanupVerified := reaped && remaining == 0
	if attID != "" && layerMgr != nil {
		rep, existed := layerMgr.CleanupAttempt(context.Background(), attID)
		if existed {
			cleanRep = &rep
			cleanupVerified = cleanupVerified && rep.WorktreeRemoved && rep.TempStateRemoved && rep.TargetsReleased && rep.AuthorityRevoked && len(rep.ResidualPaths) == 0
		}
	}

	endNow := r.nowUTC()
	r.mu.Lock()
	st, ok = r.workloads[strings.TrimSpace(workloadID)]
	if !ok {
		r.mu.Unlock()
		return ReapReport{}, ErrWorkloadNotFound
	}
	st.Spec.DesiredState = DesiredCanceled
	st.ObservedState = ObservedCanceled
	st.Readiness = ReadinessNotReady
	st.Health = HealthUnknown
	st.OrphanDetected = remaining > 0
	if remaining == 0 {
		st.OrphanProcess = nil
	}
	st.Resources.OrphanDescendants = remaining
	st.Resources.ProcessCount = remaining
	st.CleanupVerified = cleanupVerified
	st.CleanupReport = cleanRep
	st.ExitReason = reason
	st.ExitCategory = "orphaned_reaped"
	st.RetryAllowed = false
	st.RetryBlockedReason = "orphan_reaped"
	st.ReconcileNote = detail
	st.EndedAt = endNow.Format(time.RFC3339)
	updateWallDurationLocked(st, endNow)
	st.UpdatedAt = endNow.Format(time.RFC3339)
	out := cloneWorkloadStatus(*st)
	r.mu.Unlock()
	r.persistObservations()
	return ReapReport{
		WorkloadID:        workloadID,
		Reaped:            reaped,
		Reason:            detail,
		OrphanDescendants: remaining,
		CleanupVerified:   cleanupVerified,
		Status:            out,
	}, err
}

// Reconcile compares desired vs observed state against live PTY sessions, OS process
// groups (cross-restart orphan / vanished-PID detection), deadlines, authority expiry,
// restart policy, and ambiguous external effects (#125).
func (r *WorkloadReconciler) Reconcile(termMgr *terminal.Manager) []WorkloadStatus {
	list, _ := r.ReconcileDetailed(termMgr)
	return list
}

func (r *WorkloadReconciler) ReconcileDetailed(termMgr *terminal.Manager) ([]WorkloadStatus, ReconcileSummary) {
	now := r.nowUTC()
	nowStr := now.Format(time.RFC3339)
	curBoot := r.currentBootID()
	inspector := r.currentInspector()

	r.mu.RLock()
	ids := make([]string, 0, len(r.workloads))
	for id := range r.workloads {
		ids = append(ids, id)
	}
	r.mu.RUnlock()
	sort.Strings(ids)

	summary := ReconcileSummary{
		Checked:      len(ids),
		BootID:       curBoot,
		ReconciledAt: nowStr,
	}

	for _, id := range ids {
		r.mu.RLock()
		st, ok := r.workloads[id]
		if !ok {
			r.mu.RUnlock()
			continue
		}
		sid := st.Spec.SessionID
		desired := st.Spec.DesiredState
		deadlineStr := st.Spec.DeadlineAt
		authExpStr := st.Spec.AuthorityExpiresAt
		attID := st.Spec.AttemptID
		obsState := st.ObservedState
		bootID := st.BootID
		var procCopy *ProcessIdentity
		if st.ProcessIdentity != nil {
			p := *st.ProcessIdentity
			procCopy = &p
		}
		layerMgr := r.layers
		r.mu.RUnlock()

		// 1. Enforce authority expiry fail-closed while workload is active or orphaned.
		if authExpStr != "" && !isTerminalObservedState(obsState) {
			if exp, err := time.Parse(time.RFC3339, authExpStr); err == nil && !now.Before(exp) {
				orphanRem := r.terminateAndVerifyZeroOrphans(sid, procCopy, "authority_expired", termMgr)
				var cleanRep *AttemptCleanupReport
				cleanupVerified := orphanRem == 0
				if attID != "" && layerMgr != nil {
					if rep, existed := layerMgr.CleanupAttempt(context.Background(), attID); existed {
						cleanRep = &rep
						cleanupVerified = cleanupVerified && rep.WorktreeRemoved && rep.TempStateRemoved && rep.TargetsReleased && rep.AuthorityRevoked && len(rep.ResidualPaths) == 0
					}
				}
				r.mu.Lock()
				if cur, exists := r.workloads[id]; exists {
					cur.AuthorityExpired = true
					cur.Spec.DesiredState = DesiredStopped
					cur.ObservedState = ObservedCanceled
					cur.Readiness = ReadinessNotReady
					cur.Health = HealthUnhealthy
					cur.ExitReason = "authority_expired"
					cur.ExitCategory = "authority_expired"
					cur.RetryAllowed = false
					cur.RetryBlockedReason = "authority_expired"
					cur.OrphanDetected = orphanRem > 0
					if orphanRem == 0 {
						cur.OrphanProcess = nil
					}
					cur.Resources.OrphanDescendants = orphanRem
					cur.Resources.ProcessCount = orphanRem
					cur.CleanupVerified = cleanupVerified
					cur.CleanupReport = cleanRep
					cur.EndedAt = nowStr
					updateWallDurationLocked(cur, now)
					cur.UpdatedAt = nowStr
				}
				r.mu.Unlock()
				summary.AuthorityExpired++
				continue
			}
		}

		// 2. Enforce bounded deadline -> transitions to failed/timeout with 0 orphan descendants.
		if deadlineStr != "" && desired == DesiredRunning && !isTerminalObservedState(obsState) {
			if dl, err := time.Parse(time.RFC3339, deadlineStr); err == nil && now.After(dl) {
				orphanRem := r.terminateAndVerifyZeroOrphans(sid, procCopy, "deadline_exceeded", termMgr)
				var cleanRep *AttemptCleanupReport
				cleanupVerified := orphanRem == 0
				if attID != "" && layerMgr != nil {
					if rep, existed := layerMgr.CleanupAttempt(context.Background(), attID); existed {
						cleanRep = &rep
						cleanupVerified = cleanupVerified && rep.WorktreeRemoved && rep.TempStateRemoved && rep.TargetsReleased && rep.AuthorityRevoked && len(rep.ResidualPaths) == 0
					}
				}
				r.mu.Lock()
				if cur, exists := r.workloads[id]; exists {
					cur.ObservedState = ObservedFailed
					cur.Readiness = ReadinessNotReady
					cur.Health = HealthUnhealthy
					cur.ExitReason = "deadline_exceeded"
					cur.ExitCategory = "timeout"
					cur.RetryAllowed = false
					cur.RetryBlockedReason = "deadline_exceeded"
					cur.OrphanDetected = orphanRem > 0
					if orphanRem == 0 {
						cur.OrphanProcess = nil
					}
					cur.Resources.OrphanDescendants = orphanRem
					cur.Resources.ProcessCount = orphanRem
					cur.CleanupVerified = cleanupVerified
					cur.CleanupReport = cleanRep
					cur.EndedAt = nowStr
					updateWallDurationLocked(cur, now)
					cur.UpdatedAt = nowStr
				}
				r.mu.Unlock()
				summary.DeadlineExceeded++
				continue
			}
		}

		// 3. Sync with live attached PTY session if present in this server's terminal.Manager.
		var liveInfo *terminal.SessionInfo
		if sid != "" && termMgr != nil {
			if sess, ok := termMgr.Get(sid); ok {
				info := sess.Info(true)
				liveInfo = &info
			}
		}

		if liveInfo != nil {
			// Capture verified OS process identity once for crash/restart durability.
			var capturedPI *ProcessIdentity
			if liveInfo.State == terminal.StateRunning && liveInfo.PID > 0 && (procCopy == nil || procCopy.PID != liveInfo.PID) {
				pi := inspector.CaptureProcess(liveInfo.PID, liveInfo.PGID, curBoot)
				capturedPI = &pi
			}

			needReapLive := false
			r.mu.Lock()
			cur, exists := r.workloads[id]
			if !exists {
				r.mu.Unlock()
				continue
			}
			cur.GrantsAuthority = false
			cur.EstablishesVerifiedCompletion = false
			cur.LocalSchedulerCreated = false
			cur.LocalLeaseAuthorityCreated = false
			if capturedPI != nil {
				cur.ProcessIdentity = capturedPI
				cur.Spec.Process = capturedPI
				cur.BootID = curBoot
			}
			applyLiveSessionAccountingLocked(cur, *liveInfo, now)

			if liveInfo.State == terminal.StateRunning {
				if cur.Spec.DesiredState != DesiredRunning || cur.AuthorityRevoked || cur.AuthorityExpired {
					cur.OrphanDetected = true
					cur.ObservedState = ObservedStopping
					needReapLive = true
				} else {
					cur.ObservedState = ObservedRunning
					cur.Readiness = ReadinessReady
					cur.Health = HealthHealthy
					cur.OrphanDetected = false
					cur.OrphanProcess = nil
					if cur.StartedAt == "" {
						cur.StartedAt = nowStr
					}
					summary.Running++
				}
			} else {
				cur.Readiness = ReadinessNotReady
				cur.ExitCode = liveInfo.ExitCode
				if liveInfo.ExitReason != "" {
					cur.ExitReason = liveInfo.ExitReason
				}
				switch liveInfo.State {
				case terminal.StateExited:
					if liveInfo.ExitCode != nil && *liveInfo.ExitCode == 0 {
						cur.ObservedState = ObservedSucceeded
						cur.Health = HealthUnknown
						cur.ExitCategory = "completed"
					} else {
						cur.ObservedState = ObservedFailed
						cur.Health = HealthUnhealthy
						cur.ExitCategory = "nonzero_exit"
					}
				case terminal.StateTerminated:
					cur.ObservedState = ObservedCanceled
					cur.Health = HealthUnknown
					cur.ExitCategory = "canceled"
				case terminal.StateInterrupted, terminal.StateKilledAfterReboot:
					cur.ObservedState = ObservedInterrupted
					cur.Health = HealthUnknown
					cur.ExitCategory = "interrupted"
				default:
					cur.ObservedState = normalizeObservedState(liveInfo.State)
				}
				if cur.EndedAt == "" {
					cur.EndedAt = nowStr
				}
			}
			evaluateRetryEligibilityLocked(cur, now)
			updateWallDurationLocked(cur, now)
			cur.UpdatedAt = nowStr
			r.mu.Unlock()

			if needReapLive {
				orphanRem := r.terminateAndVerifyZeroOrphans(sid, capturedPI, "orphan_reaped_by_reconciler", termMgr)
				r.mu.Lock()
				if cur, exists := r.workloads[id]; exists {
					cur.ObservedState = ObservedCanceled
					cur.ExitReason = "orphan_reaped"
					cur.ExitCategory = "orphaned_reaped"
					cur.Readiness = ReadinessNotReady
					cur.Health = HealthUnknown
					cur.OrphanDetected = orphanRem > 0
					cur.OrphanProcess = nil
					cur.Resources.OrphanDescendants = orphanRem
					cur.Resources.ProcessCount = orphanRem
					cur.CleanupVerified = orphanRem == 0
					cur.EndedAt = nowStr
					updateWallDurationLocked(cur, now)
					cur.UpdatedAt = nowStr
				}
				r.mu.Unlock()
				summary.Reaped++
			}
			continue
		}

		// 4. Cross-restart / detached process reconciliation when no live termMgr session is attached.
		if isActiveObservedState(obsState) || obsState == ObservedOrphaned {
			rebooted := bootID != "" && curBoot != "" && bootID != curBoot
			if rebooted {
				r.mu.Lock()
				if cur, exists := r.workloads[id]; exists {
					cur.ObservedState = ObservedInterrupted
					cur.Readiness = ReadinessNotReady
					cur.Health = HealthUnknown
					cur.OrphanDetected = false
					cur.OrphanProcess = nil
					cur.Resources.ProcessCount = 0
					cur.Resources.OrphanDescendants = 0
					cur.ExitReason = "killed_after_reboot"
					cur.ExitCategory = "interrupted"
					cur.ReconcileNote = "os_boot_id_changed_no_implicit_rerun"
					cur.EndedAt = nowStr
					evaluateRetryEligibilityLocked(cur, now)
					updateWallDurationLocked(cur, now)
					cur.UpdatedAt = nowStr
				}
				r.mu.Unlock()
				summary.Interrupted++
				continue
			}

			if procCopy != nil && procCopy.PGID > 0 {
				ins := inspector.InspectGroup(*procCopy)
				r.mu.Lock()
				if cur, exists := r.workloads[id]; exists {
					cur.GrantsAuthority = false
					cur.EstablishesVerifiedCompletion = false
					cur.LocalSchedulerCreated = false
					cur.LocalLeaseAuthorityCreated = false
					if ins.Alive && ins.VerifiedMatch {
						// Verified surviving process group detached from live supervisor -> truthfully orphaned!
						cur.ObservedState = ObservedOrphaned
						cur.Readiness = ReadinessNotReady
						cur.Health = HealthDegraded
						cur.OrphanDetected = true
						cur.OrphanProcess = &OrphanProcessInfo{
							RootPID:            procCopy.PID,
							PGID:               procCopy.PGID,
							RootAlive:          ins.RootAlive,
							ProcessCount:       ins.ProcessCount,
							TotalRSSKB:         ins.TotalRSSKB,
							StartTime:          ins.ObservedStartTime,
							CommandHint:        ins.CommandHint,
							VerifiedScopeMatch: true,
							ReapEligible:       true,
							Detail:             ins.Detail,
						}
						cur.ProcessTree = &terminal.ProcessTreeSample{
							RootPID:      procCopy.PID,
							PGID:         procCopy.PGID,
							ProcessCount: ins.ProcessCount,
							TotalRSSKB:   ins.TotalRSSKB,
						}
						cur.Resources.Measured = true
						cur.Resources.RootPID = procCopy.PID
						cur.Resources.PGID = procCopy.PGID
						cur.Resources.ProcessCount = ins.ProcessCount
						cur.Resources.CurrentRSSKB = ins.TotalRSSKB
						if ins.TotalRSSKB > cur.Resources.PeakRSSKB {
							cur.Resources.PeakRSSKB = ins.TotalRSSKB
						}
						cur.Resources.OrphanDescendants = ins.ProcessCount
						cur.Resources.SampledAt = nowStr
						cur.ExitReason = "orphan_process_group_detected_after_restart"
						cur.ExitCategory = "orphaned"
						cur.ReconcileNote = ins.Detail
						cur.RetryAllowed = false
						cur.RetryBlockedReason = "active_orphan_must_be_reaped_first"
						summary.Orphaned++
					} else {
						// Process/PGID vanished or PID was recycled by an unrelated process -> truthfully interrupted!
						cur.ObservedState = ObservedInterrupted
						cur.Readiness = ReadinessNotReady
						cur.Health = HealthUnknown
						cur.OrphanDetected = false
						cur.OrphanProcess = nil
						cur.Resources.ProcessCount = 0
						cur.Resources.OrphanDescendants = 0
						if ins.IdentityMismatch {
							cur.ExitReason = "pid_reused_unrelated_process_not_signaled"
						} else {
							cur.ExitReason = "process_vanished_after_restart"
						}
						cur.ExitCategory = "interrupted"
						cur.ReconcileNote = ins.Detail
						if cur.EndedAt == "" {
							cur.EndedAt = nowStr
						}
						evaluateRetryEligibilityLocked(cur, now)
						summary.Interrupted++
					}
					updateWallDurationLocked(cur, now)
					cur.UpdatedAt = nowStr
				}
				r.mu.Unlock()
				continue
			}

			// Bound session disappeared without a surviving recorded PGID -> interrupted (never running).
			if sid != "" && (obsState == ObservedRunning || obsState == ObservedStarting || obsState == ObservedStopping) {
				r.mu.Lock()
				if cur, exists := r.workloads[id]; exists {
					cur.ObservedState = ObservedInterrupted
					cur.Readiness = ReadinessNotReady
					cur.Health = HealthUnknown
					cur.OrphanDetected = false
					cur.OrphanProcess = nil
					cur.ExitReason = "session_missing_from_supervisor"
					cur.ExitCategory = "interrupted"
					cur.ReconcileNote = "detached_session_not_present_in_live_supervisor"
					if cur.EndedAt == "" {
						cur.EndedAt = nowStr
					}
					evaluateRetryEligibilityLocked(cur, now)
					updateWallDurationLocked(cur, now)
					cur.UpdatedAt = nowStr
				}
				r.mu.Unlock()
				summary.Interrupted++
				continue
			}
		}

		// 5. Re-evaluate retry policy and governance invariants for remaining records.
		r.mu.Lock()
		if cur, exists := r.workloads[id]; exists {
			cur.GrantsAuthority = false
			cur.EstablishesVerifiedCompletion = false
			cur.LocalSchedulerCreated = false
			cur.LocalLeaseAuthorityCreated = false
			evaluateRetryEligibilityLocked(cur, now)
			updateWallDurationLocked(cur, now)
			cur.UpdatedAt = nowStr
			if cur.ObservedState == ObservedRunning {
				summary.Running++
			}
		}
		r.mu.Unlock()
	}

	r.mu.Lock()
	r.lastReconcileSum = summary
	list := r.listLocked()
	r.mu.Unlock()
	r.persistObservations()
	return list, summary
}

func (r *WorkloadReconciler) terminateAndVerifyZeroOrphans(sid string, proc *ProcessIdentity, reason string, termMgr *terminal.Manager) int {
	var pgid int
	var pid int
	if sid != "" && termMgr != nil {
		if sess, ok := termMgr.Get(sid); ok {
			info := sess.Info(false)
			pid = info.PID
			pgid = info.PGID
			_ = termMgr.Terminate(sid, reason)
		}
	}
	if proc != nil {
		if pgid <= 0 {
			pgid = proc.PGID
		}
		if pid <= 0 {
			pid = proc.PID
		}
	}
	if pgid <= 1 {
		return 0
	}
	// If we had a live session, confirm the PGID is fully reaped; if any descendant survived,
	// reap only after verified identity check.
	if proc != nil && proc.PGID == pgid {
		_, remaining, _, err := r.currentInspector().ReapGroup(*proc)
		if errors.Is(err, ErrWorkloadProcessIdentityBad) {
			return 0
		}
		return remaining
	}
	if isUnsafeSelfOrSystemProcess(pid, pgid) {
		return 0
	}
	if err := syscall.Kill(-pgid, 0); errors.Is(err, syscall.ESRCH) {
		return 0
	}
	// Session just terminated via termMgr; verify PGID drains cleanly.
	deadline := time.Now().Add(300 * time.Millisecond)
	for time.Now().Before(deadline) {
		if err := syscall.Kill(-pgid, 0); errors.Is(err, syscall.ESRCH) {
			return 0
		}
		time.Sleep(20 * time.Millisecond)
	}
	ins := r.currentInspector().InspectGroup(ProcessIdentity{PID: pid, PGID: pgid})
	if ins.IdentityMismatch || !ins.Alive {
		return 0
	}
	return ins.ProcessCount
}

func applyLiveSessionAccountingLocked(st *WorkloadStatus, info terminal.SessionInfo, now time.Time) {
	st.ProcessTree = info.ProcessTree
	st.Resources.Measured = true
	st.Resources.RootPID = info.PID
	st.Resources.PGID = info.PGID
	st.Resources.ScrollbackBytes = info.ScrollbackBytes
	st.Resources.DroppedChunks = info.DroppedChunks
	st.Resources.ActiveSubscribers = info.Subscribers
	st.Resources.SampledAt = now.Format(time.RFC3339)
	if info.ProcessTree != nil {
		st.Resources.ProcessCount = info.ProcessTree.ProcessCount
		st.Resources.CurrentRSSKB = info.ProcessTree.TotalRSSKB
		if info.ProcessTree.TotalRSSKB > st.Resources.PeakRSSKB {
			st.Resources.PeakRSSKB = info.ProcessTree.TotalRSSKB
		}
	} else if info.State == terminal.StateRunning {
		st.Resources.ProcessCount = 1
	} else {
		st.Resources.ProcessCount = 0
		st.Resources.CurrentRSSKB = 0
	}
}

func updateWallDurationLocked(st *WorkloadStatus, now time.Time) {
	if st.StartedAt == "" {
		return
	}
	startT, err := time.Parse(time.RFC3339, st.StartedAt)
	if err != nil {
		return
	}
	endT := now
	if st.EndedAt != "" {
		if parsedEnd, err2 := time.Parse(time.RFC3339, st.EndedAt); err2 == nil {
			endT = parsedEnd
		}
	}
	if d := endT.Sub(startT).Milliseconds(); d >= 0 {
		st.Resources.WallDurationMs = d
	}
}

func evaluateAuthorityExpiryLocked(st *WorkloadStatus, now time.Time) {
	if st.Spec.AuthorityExpiresAt == "" {
		return
	}
	if exp, err := time.Parse(time.RFC3339, st.Spec.AuthorityExpiresAt); err == nil && !now.Before(exp) {
		st.AuthorityExpired = true
	}
}

func evaluateRetryEligibilityLocked(st *WorkloadStatus, now time.Time) {
	if !isRetryableObservedState(st.ObservedState) {
		if st.ObservedState == ObservedOrphaned {
			st.RetryAllowed = false
			st.RetryBlockedReason = "active_orphan_must_be_reaped_first"
		} else if st.ObservedState == ObservedCanceled && st.RetryBlockedReason == "" {
			st.RetryAllowed = false
			st.RetryBlockedReason = "explicitly_canceled"
		} else if st.ObservedState == ObservedSucceeded {
			st.RetryAllowed = false
			st.RetryBlockedReason = "already_succeeded"
		}
		return
	}

	deadlinePassed := false
	if st.Spec.DeadlineAt != "" {
		if dl, err := time.Parse(time.RFC3339, st.Spec.DeadlineAt); err == nil && now.After(dl) {
			deadlinePassed = true
		}
	}

	switch {
	case st.AuthorityRevoked:
		st.RetryAllowed = false
		st.RetryBlockedReason = "authority_revoked"
	case st.AuthorityExpired:
		st.RetryAllowed = false
		st.RetryBlockedReason = "authority_expired"
	case st.Spec.RulePaused:
		st.RetryAllowed = false
		st.RetryBlockedReason = "rule_paused"
	case st.Spec.DesiredState != DesiredRunning:
		st.RetryAllowed = false
		st.RetryBlockedReason = "desired_not_running"
	case st.ExitReason == "deadline_exceeded" || deadlinePassed:
		st.RetryAllowed = false
		st.RetryBlockedReason = "deadline_exceeded"
	case st.Spec.AmbiguousExternalEffect:
		st.RetryAllowed = false
		st.RetryBlockedReason = "ambiguous_external_effect_never_auto_retry"
	case st.Spec.RestartPolicy != RestartOnFailureSafe:
		st.RetryAllowed = false
		st.RetryBlockedReason = "restart_policy_never"
	case st.RetriesUsed >= st.Spec.MaxRetries || st.Attempt > st.Spec.MaxRetries:
		st.RetryAllowed = false
		st.RetryBlockedReason = "max_retries_exhausted"
	default:
		st.RetryAllowed = true
		st.RetryBlockedReason = ""
	}
}

func appendReplacedWorkerLocked(st *WorkloadStatus, workerID string) {
	if workerID == "" {
		return
	}
	for _, existing := range st.ReplacedWorkers {
		if existing == workerID {
			return
		}
	}
	st.ReplacedWorkers = append(st.ReplacedWorkers, workerID)
	if len(st.ReplacedWorkers) > maxReplacedWorkersHistory {
		st.ReplacedWorkers = st.ReplacedWorkers[len(st.ReplacedWorkers)-maxReplacedWorkersHistory:]
	}
}

func (r *WorkloadReconciler) pruneOverflowLocked() {
	if len(r.workloads) <= r.maxTotal {
		return
	}
	type evictCand struct {
		id        string
		updatedAt string
	}
	var cands []evictCand
	for id, st := range r.workloads {
		if isTerminalObservedState(st.ObservedState) && !st.OrphanDetected {
			cands = append(cands, evictCand{id: id, updatedAt: st.UpdatedAt})
		}
	}
	sort.Slice(cands, func(i, j int) bool {
		if cands[i].updatedAt == cands[j].updatedAt {
			return cands[i].id < cands[j].id
		}
		return cands[i].updatedAt < cands[j].updatedAt
	})
	excess := len(r.workloads) - r.maxTotal
	for i := 0; i < len(cands) && excess > 0; i++ {
		delete(r.workloads, cands[i].id)
		excess--
	}
}

func (r *WorkloadReconciler) listLocked() []WorkloadStatus {
	ids := make([]string, 0, len(r.workloads))
	for id := range r.workloads {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	out := make([]WorkloadStatus, 0, len(ids))
	for _, id := range ids {
		out = append(out, cloneWorkloadStatus(*r.workloads[id]))
	}
	return out
}

func (r *WorkloadReconciler) List() []WorkloadStatus {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return r.listLocked()
}

func (r *WorkloadReconciler) ListByRepo(repoID string) []WorkloadStatus {
	filter := strings.TrimSpace(repoID)
	all := r.List()
	if filter == "" {
		return all
	}
	out := make([]WorkloadStatus, 0, len(all))
	for _, st := range all {
		if st.Spec.RepoID == filter {
			out = append(out, st)
		}
	}
	return out
}

func SummarizeWorkloads(list []WorkloadStatus) WorkloadSummary {
	s := WorkloadSummary{Total: len(list)}
	for _, w := range list {
		switch normalizeObservedState(w.ObservedState) {
		case ObservedPending:
			s.Pending++
		case ObservedStarting:
			s.Starting++
		case ObservedRunning:
			s.Running++
		case ObservedStopping:
			s.Stopping++
		case ObservedSucceeded:
			s.Succeeded++
		case ObservedFailed:
			s.Failed++
		case ObservedCanceled:
			s.Canceled++
		case ObservedInterrupted:
			s.Interrupted++
		case ObservedOrphaned:
			s.Orphaned++
		default:
			s.Other++
		}
	}
	return s
}

func (r *WorkloadReconciler) Summary() WorkloadSummary {
	return SummarizeWorkloads(r.List())
}
