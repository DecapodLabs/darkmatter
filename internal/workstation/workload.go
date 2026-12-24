package workstation

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/DecapodLabs/darkmatter/internal/terminal"
)

const (
	WorkloadSchemaVersion = "darkmatter.workload.v1"

	DesiredRunning   = "running"
	DesiredStopped   = "stopped"
	DesiredCancelled = "cancelled"

	ObservedPending     = "pending"
	ObservedRunning     = "running"
	ObservedReady       = "ready"
	ObservedDegraded    = "degraded"
	ObservedExited      = "exited"
	ObservedTerminated  = "terminated"
	ObservedFailed      = "failed"
	ObservedOrphan      = "orphan"
	ObservedUnknown     = "unknown"
	ObservedUnsupported = "unsupported"

	RestartNever           = "never"
	RestartOnFailureSafe   = "on_failure_safe_only"
)

type WorkloadSpec struct {
	WorkloadID              string `json:"workload_id"`
	SessionID               string `json:"session_id,omitempty"`
	RepoID                  string `json:"repo_id"`
	CanonicalRepoRoot       string `json:"canonical_repo_root,omitempty"`
	TaskID                  string `json:"task_id,omitempty"`
	AttemptID               string `json:"attempt_id,omitempty"`
	RevisionSHA             string `json:"revision_sha,omitempty"`
	Kind                    string   `json:"kind"` // local_human_shell | managed_agent | browser_surface | observation_sync
	AuthorityProfile        string   `json:"authority_profile"`
	RequestedAdapter        string   `json:"requested_adapter,omitempty"`
	LayerDigest             string   `json:"layer_digest,omitempty"`
	ExternalEffectTargets   []string `json:"external_effect_targets,omitempty"`
	DesiredState            string   `json:"desired_state"`
	RestartPolicy           string `json:"restart_policy"`
	MaxRetries              int    `json:"max_retries"`
	DeadlineAt              string `json:"deadline_at,omitempty"`
	AmbiguousExternalEffect bool   `json:"ambiguous_external_effect"`
	ReceiptRef              string `json:"receipt_ref,omitempty"`
}

type WorkloadStatus struct {
	SchemaVersion                 string                      `json:"schema_version"`
	Spec                          WorkloadSpec                `json:"spec"`
	ObservedState                 string                      `json:"observed_state"`
	Readiness                     string                      `json:"readiness"` // ready | not_ready | unknown
	Attempt                       int                         `json:"attempt"`
	LastEventSeq                  uint64                      `json:"last_event_seq"`
	ExitCode                      *int                        `json:"exit_code,omitempty"`
	ExitReason                    string                      `json:"exit_reason,omitempty"`
	RetryAllowed                  bool                        `json:"retry_allowed"`
	RetryBlockedReason            string                      `json:"retry_blocked_reason,omitempty"`
	OrphanDetected                bool                        `json:"orphan_detected"`
	AuthorityRevoked              bool                        `json:"authority_revoked"`
	GrantsAuthority               bool                        `json:"grants_authority"`
	EstablishesVerifiedCompletion bool                        `json:"establishes_verified_completion"`
	Admission                     *AdmissionDecision          `json:"admission,omitempty"`
	CleanupVerified               bool                        `json:"cleanup_verified,omitempty"`
	CleanupReport                 *AttemptCleanupReport       `json:"cleanup_report,omitempty"`
	ProcessTree                   *terminal.ProcessTreeSample `json:"process_tree,omitempty"`
	UpdatedAt                     string                      `json:"updated_at"`
}

type LifecycleEvent struct {
	WorkloadID    string `json:"workload_id"`
	Seq           uint64 `json:"seq"`
	ObservedState string `json:"observed_state"`
	Readiness     string `json:"readiness,omitempty"`
	ExitCode      *int   `json:"exit_code,omitempty"`
	ExitReason    string `json:"exit_reason,omitempty"`
	ReceiptRef    string `json:"receipt_ref,omitempty"`
}

// WorkloadReconciler maintains declarative desired vs observed workload state (#125)
// without introducing a second distributed scheduler, lease authority, or completion plane.
type WorkloadReconciler struct {
	mu        sync.RWMutex
	workloads map[string]*WorkloadStatus
	layers    *ExecutionLayerManager
	now       func() time.Time
}

func NewWorkloadReconciler() *WorkloadReconciler {
	return &WorkloadReconciler{
		workloads: make(map[string]*WorkloadStatus),
		now:       func() time.Time { return time.Now().UTC() },
	}
}

func (r *WorkloadReconciler) WithLayerManager(lm *ExecutionLayerManager) *WorkloadReconciler {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.layers = lm
	return r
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
	if cur, ok := r.workloads[spec.WorkloadID]; ok {
		dCopy := decision
		cur.Admission = &dCopy
		st = *cur
	}
	r.mu.Unlock()
	return st, nil
}

func (r *WorkloadReconciler) Register(spec WorkloadSpec) (WorkloadStatus, error) {
	if strings.TrimSpace(spec.WorkloadID) == "" || strings.TrimSpace(spec.RepoID) == "" {
		return WorkloadStatus{}, errors.New("workload_id and repo_id are required")
	}
	if spec.DesiredState == "" {
		spec.DesiredState = DesiredRunning
	}
	if spec.RestartPolicy == "" {
		spec.RestartPolicy = RestartNever
	}
	if spec.MaxRetries < 0 {
		spec.MaxRetries = 0
	}
	if spec.MaxRetries > 5 {
		spec.MaxRetries = 5 // bounded retries (#115/#125)
	}

	r.mu.Lock()
	defer r.mu.Unlock()
	st := &WorkloadStatus{
		SchemaVersion:                 WorkloadSchemaVersion,
		Spec:                          spec,
		ObservedState:                 ObservedPending,
		Readiness:                     "not_ready",
		Attempt:                       1,
		GrantsAuthority:               false, // Hard governance invariant: workload state NEVER grants authority
		EstablishesVerifiedCompletion: false, // Hard governance invariant: workload state NEVER proves completion
		UpdatedAt:                     r.now().Format(time.RFC3339),
	}
	r.workloads[spec.WorkloadID] = st
	return *st, nil
}

// ApplyEvent applies a lifecycle observation with monotonic sequence guard so duplicate
// or out-of-order events never regress newer workload state (#125).
func (r *WorkloadReconciler) ApplyEvent(ev LifecycleEvent) (WorkloadStatus, bool) {
	r.mu.Lock()
	defer r.mu.Unlock()
	st, ok := r.workloads[ev.WorkloadID]
	if !ok {
		return WorkloadStatus{}, false
	}
	if ev.Seq > 0 && ev.Seq <= st.LastEventSeq {
		return *st, false // ignore duplicate or out-of-order stale event
	}
	if ev.Seq > 0 {
		st.LastEventSeq = ev.Seq
	}
	if ev.ObservedState != "" {
		st.ObservedState = ev.ObservedState
	}
	if ev.Readiness != "" {
		st.Readiness = ev.Readiness
	}
	if ev.ExitCode != nil {
		c := *ev.ExitCode
		st.ExitCode = &c
	}
	if ev.ExitReason != "" {
		st.ExitReason = ev.ExitReason
	}
	if ev.ReceiptRef != "" {
		st.Spec.ReceiptRef = ev.ReceiptRef
	}
	st.UpdatedAt = r.now().Format(time.RFC3339)
	return *st, true
}

func (r *WorkloadReconciler) RequestCancel(workloadID, reason string, termMgr *terminal.Manager) (WorkloadStatus, bool) {
	r.mu.Lock()
	st, ok := r.workloads[workloadID]
	if !ok {
		r.mu.Unlock()
		return WorkloadStatus{}, false
	}
	st.Spec.DesiredState = DesiredCancelled
	st.ExitReason = reason
	st.RetryAllowed = false
	st.RetryBlockedReason = "explicitly_cancelled"
	sid := st.Spec.SessionID
	attID := st.Spec.AttemptID
	layerMgr := r.layers
	r.mu.Unlock()

	if sid != "" && termMgr != nil {
		_ = termMgr.Terminate(sid, reason)
	}
	var cleanRep *AttemptCleanupReport
	cleanupVerified := false
	if attID != "" && layerMgr != nil {
		rep, _ := layerMgr.CleanupAttempt(context.Background(), attID)
		cleanRep = &rep
		cleanupVerified = rep.WorktreeRemoved && rep.TempStateRemoved && rep.TargetsReleased && rep.AuthorityRevoked && len(rep.ResidualPaths) == 0
	} else {
		cleanupVerified = true
	}

	r.mu.Lock()
	defer r.mu.Unlock()
	st.ObservedState = ObservedTerminated
	st.Readiness = "not_ready"
	st.CleanupVerified = cleanupVerified
	st.CleanupReport = cleanRep
	st.UpdatedAt = r.now().Format(time.RFC3339)
	return *st, true
}

func (r *WorkloadReconciler) RevokeAuthority(workloadID string, termMgr *terminal.Manager) (WorkloadStatus, bool) {
	r.mu.Lock()
	st, ok := r.workloads[workloadID]
	if !ok {
		r.mu.Unlock()
		return WorkloadStatus{}, false
	}
	st.AuthorityRevoked = true
	st.Spec.DesiredState = DesiredStopped
	st.RetryAllowed = false
	st.RetryBlockedReason = "authority_revoked"
	st.ExitReason = "authority_revoked"
	sid := st.Spec.SessionID
	attID := st.Spec.AttemptID
	layerMgr := r.layers
	r.mu.Unlock()

	if sid != "" && termMgr != nil {
		_ = termMgr.Terminate(sid, "authority_revoked")
	}
	var cleanRep *AttemptCleanupReport
	cleanupVerified := false
	if attID != "" && layerMgr != nil {
		rep, _ := layerMgr.CleanupAttempt(context.Background(), attID)
		cleanRep = &rep
		cleanupVerified = rep.WorktreeRemoved && rep.TempStateRemoved && rep.TargetsReleased && rep.AuthorityRevoked && len(rep.ResidualPaths) == 0
	} else {
		cleanupVerified = true
	}

	r.mu.Lock()
	defer r.mu.Unlock()
	st.ObservedState = ObservedTerminated
	st.Readiness = "not_ready"
	st.CleanupVerified = cleanupVerified
	st.CleanupReport = cleanRep
	st.UpdatedAt = r.now().Format(time.RFC3339)
	return *st, true
}

// Reconcile compares desired vs observed state against live PTY sessions, deadlines,
// restart policy, ambiguous external effects, and orphan detection (#125).
func (r *WorkloadReconciler) Reconcile(termMgr *terminal.Manager) []WorkloadStatus {
	now := r.now()

	r.mu.Lock()
	ids := make([]string, 0, len(r.workloads))
	for id := range r.workloads {
		ids = append(ids, id)
	}
	r.mu.Unlock()

	for _, id := range ids {
		r.mu.Lock()
		st := r.workloads[id]
		sid := st.Spec.SessionID
		desired := st.Spec.DesiredState
		deadlineStr := st.Spec.DeadlineAt
		r.mu.Unlock()

		// Enforce bounded deadline
		if deadlineStr != "" && desired == DesiredRunning {
			if dl, err := time.Parse(time.RFC3339, deadlineStr); err == nil && now.After(dl) {
				_, _ = r.RequestCancel(id, "deadline_exceeded", termMgr)
				continue
			}
		}

		// Sync with actual PTY session if bound
		var liveInfo *terminal.SessionInfo
		if sid != "" && termMgr != nil {
			if sess, ok := termMgr.Get(sid); ok {
				info := sess.Info(true)
				liveInfo = &info
			}
		}

		r.mu.Lock()
		st = r.workloads[id]
		st.GrantsAuthority = false
		st.EstablishesVerifiedCompletion = false

		if liveInfo != nil {
			st.ProcessTree = liveInfo.ProcessTree
			if liveInfo.State == terminal.StateRunning {
				if st.Spec.DesiredState != DesiredRunning || st.AuthorityRevoked {
					st.OrphanDetected = true
					st.ObservedState = ObservedOrphan
					r.mu.Unlock()
					_ = termMgr.Terminate(sid, "orphan_reaped_by_reconciler")
					r.mu.Lock()
					st.ObservedState = ObservedTerminated
					st.ExitReason = "orphan_reaped"
					st.Readiness = "not_ready"
					st.OrphanDetected = false
				} else {
					st.ObservedState = ObservedReady
					st.Readiness = "ready"
					st.OrphanDetected = false
				}
			} else {
				st.ObservedState = liveInfo.State
				st.Readiness = "not_ready"
				st.ExitCode = liveInfo.ExitCode
				if liveInfo.ExitReason != "" {
					st.ExitReason = liveInfo.ExitReason
				}
			}
		} else if sid != "" && st.ObservedState == ObservedRunning {
			st.ObservedState = ObservedUnknown
			st.Readiness = "not_ready"
			st.ExitReason = "session_missing_from_supervisor"
		}

		// Evaluate retry eligibility: NEVER blindly retry ambiguous external effects or revoked authority!
		if st.ObservedState == ObservedFailed || st.ObservedState == ObservedExited {
			switch {
			case st.AuthorityRevoked:
				st.RetryAllowed = false
				st.RetryBlockedReason = "authority_revoked"
			case st.Spec.DesiredState != DesiredRunning:
				st.RetryAllowed = false
				st.RetryBlockedReason = "desired_not_running"
			case st.Spec.AmbiguousExternalEffect:
				st.RetryAllowed = false
				st.RetryBlockedReason = "ambiguous_external_effect_never_auto_retry"
			case st.Spec.RestartPolicy != RestartOnFailureSafe:
				st.RetryAllowed = false
				st.RetryBlockedReason = "restart_policy_never"
			case st.Attempt > st.Spec.MaxRetries:
				st.RetryAllowed = false
				st.RetryBlockedReason = "max_retries_exhausted"
			default:
				st.RetryAllowed = true
				st.RetryBlockedReason = ""
			}
		}
		st.UpdatedAt = now.Format(time.RFC3339)
		r.mu.Unlock()
	}

	return r.List()
}

func (r *WorkloadReconciler) List() []WorkloadStatus {
	r.mu.RLock()
	defer r.mu.RUnlock()
	out := make([]WorkloadStatus, 0, len(r.workloads))
	for _, st := range r.workloads {
		out = append(out, *st)
	}
	return out
}
