package terminal

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"

	"github.com/creack/pty"
	_ "modernc.org/sqlite"
)

const (
	SessionSchemaVersion = "darkmatter.terminal_session.v1"

	AuthorityTrustedLocalHumanShell = "trusted_local_human_shell"
	AuthorityManagedAgentExecution  = "managed_agent_execution"

	SurfaceClassHumanShell        = "human_shell"
	SurfaceClassManagedAgentShell = "managed_agent_shell"

	AuthorityClassLocalHumanInteractive = "local_human_interactive"
	AuthorityClassDecapodGovernedAgent  = "decapod_governed_agent"

	StateRunning           = "running"
	StateExited            = "exited"
	StateTerminated        = "terminated"
	StateInterrupted       = "interrupted"
	StateKilledAfterReboot = "killed_after_reboot"
	StateUnknown           = "unknown"

	defaultMaxSessions       = 16
	defaultMaxExitedSessions = 16
	defaultScrollbackBytes   = 256 * 1024
	defaultSubscriberBufSize = 64
	minCols, maxCols         = 20, 500
	minRows, maxRows         = 5, 200
)

var (
	ErrTerminalDisabled         = errors.New("terminal execution is disabled in read-only, fixture, snapshot, or remote-view mode")
	ErrRepoForbidden            = errors.New("repository is not registered or authorized for local terminal execution")
	ErrInvalidWorkdir           = errors.New("working directory escapes canonical repository root or is unreadable")
	ErrSessionLimit             = errors.New("maximum concurrent terminal sessions reached")
	ErrSessionNotFound          = errors.New("terminal session not found")
	ErrInvalidAuthority         = errors.New("invalid or unauthorized terminal authority profile")
	ErrCustodyRequired          = errors.New("managed agent execution requires active Decapod session, claimed task, and isolated custody branch")
	ErrHumanShellProofForbidden = errors.New("ordinary human interactive shell cannot mint governed proof or claim Decapod execution admission")
	ErrSessionScopeMismatch     = errors.New("terminal session does not match requested repository or user profile")
)

type RepoResolver interface {
	ResolveRepoRoot(repoID string) (repoRoot string, found bool)
}

type CustodyCheckRequest struct {
	RepoID              string
	CanonicalRepoRoot   string
	TaskID              string
	CustodyBranch       string
	DecapodSessionID    string
	DecapodAdmissionRef string
}

type CustodyVerifier interface {
	VerifyManagedAgentCustody(req CustodyCheckRequest) error
}

type CreateRequest struct {
	RepoID               string   `json:"repo_id"`
	Cwd                  string   `json:"cwd,omitempty"`
	UserID               string   `json:"user_id,omitempty"`
	TaskID               string   `json:"task_id,omitempty"`
	CustodyBranch        string   `json:"custody_branch,omitempty"`
	AuthorityProfile     string   `json:"authority_profile,omitempty"`
	DecapodSessionID     string   `json:"decapod_session_id,omitempty"`
	DecapodAdmissionRef  string   `json:"decapod_admission_ref,omitempty"`
	ClaimsGovernedProof  bool     `json:"claims_governed_proof,omitempty"`
	GovernedProofCapable bool     `json:"governed_proof_capable,omitempty"`
	GrantsGovernedProof  bool     `json:"grants_governed_proof,omitempty"`
	Command              string   `json:"command,omitempty"`
	Args                 []string `json:"args,omitempty"`
	Cols                 uint16   `json:"cols,omitempty"`
	Rows                 uint16   `json:"rows,omitempty"`
	Title                string   `json:"title,omitempty"`
}

type ProcessTreeSample struct {
	RootPID      int   `json:"root_pid"`
	PGID         int   `json:"pgid"`
	ProcessCount int   `json:"process_count"`
	TotalRSSKB   int64 `json:"total_rss_kb"`
}

type SessionInfo struct {
	SchemaVersion          string             `json:"schema_version"`
	SessionID              string             `json:"session_id"`
	Title                  string             `json:"title"`
	RepoID                 string             `json:"repo_id"`
	CanonicalRepoRoot      string             `json:"canonical_repo_root"`
	CanonicalCwd           string             `json:"canonical_cwd"`
	UserID                 string             `json:"user_id"`
	TaskID                 string             `json:"task_id,omitempty"`
	CustodyBranch          string             `json:"custody_branch,omitempty"`
	AuthorityProfile       string             `json:"authority_profile"`
	SurfaceClass           string             `json:"surface_class"`
	GovernedProofCapable   bool               `json:"governed_proof_capable"`
	AuthorityClass         string             `json:"authority_class"`
	GrantsProof            bool               `json:"grants_governed_proof"`
	DecapodCustodyVerified bool               `json:"decapod_custody_verified"`
	DecapodAdmissionRef    string             `json:"decapod_admission_ref,omitempty"`
	State                  string             `json:"state"`
	ExitCode          *int               `json:"exit_code,omitempty"`
	ExitReason        string             `json:"exit_reason,omitempty"`
	Cols              uint16             `json:"cols"`
	Rows              uint16             `json:"rows"`
	PID               int                `json:"pid"`
	PGID              int                `json:"pgid"`
	CreatedAt         string             `json:"created_at"`
	LastActivityAt    string             `json:"last_activity_at"`
	Subscribers       int                `json:"subscribers"`
	ScrollbackBytes   int                `json:"scrollback_bytes"`
	DroppedChunks     uint64             `json:"dropped_chunks"`
	Sanitizer         SanitizerStats     `json:"sanitizer"`
	ProcessTree       *ProcessTreeSample `json:"process_tree,omitempty"`
}

type ringBuffer struct {
	cap  int
	data []byte
}

func newRingBuffer(capacity int) *ringBuffer {
	if capacity <= 0 {
		capacity = defaultScrollbackBytes
	}
	return &ringBuffer{cap: capacity}
}

func (r *ringBuffer) Write(p []byte) {
	if len(p) == 0 {
		return
	}
	if len(p) >= r.cap {
		r.data = append(r.data[:0], p[len(p)-r.cap:]...)
		return
	}
	total := len(r.data) + len(p)
	if total > r.cap {
		drop := total - r.cap
		r.data = append(r.data[:0], r.data[drop:]...)
	}
	r.data = append(r.data, p...)
}

func (r *ringBuffer) Bytes() []byte {
	out := make([]byte, len(r.data))
	copy(out, r.data)
	return out
}

type Subscriber struct {
	id   uint64
	ch   chan []byte
	done chan struct{}
}

func (s *Subscriber) C() <-chan []byte    { return s.ch }
func (s *Subscriber) Done() <-chan struct{} { return s.done }

type Session struct {
	mu                sync.Mutex
	id                string
	title             string
	repoID            string
	canonicalRepoRoot string
	canonicalCwd      string
	userID            string
	taskID                 string
	custodyBranch          string
	authorityProfile       string
	surfaceClass           string
	authorityClass         string
	decapodCustodyVerified bool
	decapodAdmissionRef    string
	state                  string
	exitCode          *int
	exitReason        string
	cols              uint16
	rows              uint16
	pid               int
	pgid              int
	createdAt         time.Time
	lastActivityAt    time.Time
	endedAt           time.Time

	cmd           *exec.Cmd
	ptmx          *os.File
	sanitizer     *EscapeSanitizer
	scrollback    *ringBuffer
	nextSubID     uint64
	subscribers   map[uint64]*Subscriber
	droppedChunks uint64
	closedCh      chan struct{}
	closeOnce     sync.Once
	onEnded       func()
}

func (s *Session) Info(includeProcessTree bool) SessionInfo {
	s.mu.Lock()
	defer s.mu.Unlock()
	var exitCopy *int
	if s.exitCode != nil {
		v := *s.exitCode
		exitCopy = &v
	}
	info := SessionInfo{
		SchemaVersion:     SessionSchemaVersion,
		SessionID:         s.id,
		Title:             s.title,
		RepoID:            s.repoID,
		CanonicalRepoRoot: s.canonicalRepoRoot,
		CanonicalCwd:      s.canonicalCwd,
		UserID:            s.userID,
		TaskID:                 s.taskID,
		CustodyBranch:          s.custodyBranch,
		AuthorityProfile:       s.authorityProfile,
		SurfaceClass:           s.surfaceClass,
		GovernedProofCapable:   false, // Raw terminal PTY sessions can NEVER mint governed proof (#121)
		AuthorityClass:         s.authorityClass,
		GrantsProof:            false, // Terminal sessions NEVER independently mint governed proof (#115/#116/#121)
		DecapodCustodyVerified: s.decapodCustodyVerified,
		DecapodAdmissionRef:    s.decapodAdmissionRef,
		State:                  s.state,
		ExitCode:          exitCopy,
		ExitReason:        s.exitReason,
		Cols:              s.cols,
		Rows:              s.rows,
		PID:               s.pid,
		PGID:              s.pgid,
		CreatedAt:         s.createdAt.UTC().Format(time.RFC3339),
		LastActivityAt:    s.lastActivityAt.UTC().Format(time.RFC3339),
		Subscribers:       len(s.subscribers),
		ScrollbackBytes:   len(s.scrollback.data),
		DroppedChunks:     s.droppedChunks,
		Sanitizer:         s.sanitizer.Stats(),
	}
	if includeProcessTree && s.state == StateRunning && s.pgid > 0 {
		sample := sampleProcessGroup(s.pid, s.pgid)
		info.ProcessTree = &sample
	}
	return info
}

func (s *Session) Subscribe() (*Subscriber, []byte) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.nextSubID++
	sub := &Subscriber{
		id:   s.nextSubID,
		ch:   make(chan []byte, defaultSubscriberBufSize),
		done: s.closedCh,
	}
	s.subscribers[sub.id] = sub
	history := s.scrollback.Bytes()
	return sub, history
}

func (s *Session) Unsubscribe(sub *Subscriber) {
	if sub == nil {
		return
	}
	s.mu.Lock()
	delete(s.subscribers, sub.id)
	s.mu.Unlock()
}

func (s *Session) WriteInput(data []byte) error {
	if len(data) == 0 {
		return nil
	}
	if s.sanitizer != nil {
		data, _ = s.sanitizer.SanitizeBracketedPasteInput(data)
		if len(data) == 0 {
			return nil
		}
	}
	s.mu.Lock()
	ptmx := s.ptmx
	running := s.state == StateRunning
	if running {
		s.lastActivityAt = time.Now().UTC()
	}
	s.mu.Unlock()
	if !running || ptmx == nil {
		return errors.New("terminal session is not running")
	}
	_, err := ptmx.Write(data)
	return err
}

func (s *Session) WritePaste(raw string, bracketed bool) (int, error) {
	if raw == "" {
		return 0, nil
	}
	var payload []byte
	var stripped int
	if s.sanitizer != nil {
		payload, stripped = s.sanitizer.WrapSanitizedPaste(raw, bracketed)
	} else {
		payload = []byte(raw)
	}
	if len(payload) == 0 {
		return stripped, nil
	}
	s.mu.Lock()
	ptmx := s.ptmx
	running := s.state == StateRunning
	if running {
		s.lastActivityAt = time.Now().UTC()
	}
	s.mu.Unlock()
	if !running || ptmx == nil {
		return stripped, errors.New("terminal session is not running")
	}
	_, err := ptmx.Write(payload)
	return stripped, err
}

func (s *Session) Resize(cols, rows uint16) error {
	c := clampUint16(cols, minCols, maxCols)
	r := clampUint16(rows, minRows, maxRows)
	s.mu.Lock()
	ptmx := s.ptmx
	running := s.state == StateRunning
	s.cols = c
	s.rows = r
	s.mu.Unlock()
	if !running || ptmx == nil {
		return nil
	}
	return pty.Setsize(ptmx, &pty.Winsize{Cols: c, Rows: r})
}

func (s *Session) Terminate(reason string) error {
	s.mu.Lock()
	pgid := s.pgid
	pid := s.pid
	ptmx := s.ptmx
	wasRunning := s.state == StateRunning
	if wasRunning {
		s.state = StateTerminated
		if reason == "" {
			reason = "user_terminated"
		}
		s.exitReason = SanitizeDiagnosticText(reason, 96)
	}
	s.mu.Unlock()

	if pgid > 0 {
		_ = syscall.Kill(-pgid, syscall.SIGTERM)
	} else if pid > 0 {
		_ = syscall.Kill(pid, syscall.SIGTERM)
	}

	// Wait briefly for graceful exit, then reap the entire process group to prevent orphans (#116/#124)
	select {
	case <-s.closedCh:
	case <-time.After(400 * time.Millisecond):
		if pgid > 0 {
			_ = syscall.Kill(-pgid, syscall.SIGKILL)
		} else if pid > 0 {
			_ = syscall.Kill(pid, syscall.SIGKILL)
		}
		if ptmx != nil {
			_ = ptmx.Close()
		}
		select {
		case <-s.closedCh:
		case <-time.After(400 * time.Millisecond):
		}
	}
	return nil
}

func (s *Session) readLoop() {
	buf := make([]byte, 16*1024)
	for {
		n, err := s.ptmx.Read(buf)
		if n > 0 {
			clean := s.sanitizer.Sanitize(buf[:n])
			if len(clean) > 0 {
				s.mu.Lock()
				s.lastActivityAt = time.Now().UTC()
				s.scrollback.Write(clean)
				for _, sub := range s.subscribers {
					chunk := make([]byte, len(clean))
					copy(chunk, clean)
					select {
					case sub.ch <- chunk:
					default:
						// Output backpressure: drop oldest frame so slow UI never stalls shell (#116)
						select {
						case <-sub.ch:
						default:
						}
						select {
						case sub.ch <- chunk:
						default:
						}
						s.droppedChunks++
					}
				}
				s.mu.Unlock()
			}
		}
		if err != nil {
			if !errors.Is(err, io.EOF) {
				// PTY master returns EIO on Linux/macOS when slave exits
			}
			break
		}
	}

	waitErr := s.cmd.Wait()
	code := 0
	reason := "exited_normally"
	if waitErr != nil {
		var exitErr *exec.ExitError
		if errors.As(waitErr, &exitErr) {
			code = exitErr.ExitCode()
			reason = fmt.Sprintf("exit_status_%d", code)
		} else {
			code = -1
			reason = "process_wait_error"
		}
	}

	// Ensure no lingering background orphans remain in the session PGID
	if s.pgid > 0 {
		_ = syscall.Kill(-s.pgid, syscall.SIGKILL)
	}
	if s.ptmx != nil {
		_ = s.ptmx.Close()
	}

	s.mu.Lock()
	if s.state == StateRunning {
		s.state = StateExited
		s.exitReason = reason
	}
	s.exitCode = &code
	now := time.Now().UTC()
	s.lastActivityAt = now
	if s.endedAt.IsZero() {
		s.endedAt = now
	}
	onEnded := s.onEnded
	s.mu.Unlock()

	s.closeOnce.Do(func() {
		close(s.closedCh)
	})
	if onEnded != nil {
		onEnded()
	}
}

func (s *Session) releaseInactiveScrollback() int64 {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.state == StateRunning || s.scrollback == nil {
		return 0
	}
	freed := int64(len(s.scrollback.data))
	s.scrollback.data = nil
	return freed
}

type ManagerResourceSnapshot struct {
	ActiveSessions         int    `json:"active_sessions"`
	MaxSessions            int    `json:"max_sessions"`
	ExitedRetainedSessions int    `json:"exited_retained_sessions"`
	MaxExitedSessions      int    `json:"max_exited_sessions"`
	TotalSubscribers       int    `json:"total_subscribers"`
	TotalScrollbackBytes   int64  `json:"total_scrollback_bytes"`
	TotalDroppedChunks     uint64 `json:"total_dropped_chunks"`
	ActiveProcessCount     int    `json:"active_process_count"`
	ActiveTotalRSSKB       int64  `json:"active_total_rss_kb"`
}

type ManagerOptions struct {
	Enabled           bool
	RepoResolver      RepoResolver
	CustodyVerifier   CustodyVerifier
	MaxSessions       int
	MaxExitedSessions int
	ScrollbackSize    int
	DefaultShell      string
}

type Manager struct {
	mu                sync.RWMutex
	enabled           bool
	resolver          RepoResolver
	custodyVerifier   CustodyVerifier
	maxSessions       int
	maxExitedSessions int
	scrollbackSize    int
	defaultShell      string
	sessions          map[string]*Session
	closed            bool
}

func NewManager(opts ManagerOptions) *Manager {
	maxS := opts.MaxSessions
	if maxS <= 0 {
		maxS = defaultMaxSessions
	}
	maxExited := opts.MaxExitedSessions
	if maxExited <= 0 {
		maxExited = defaultMaxExitedSessions
	}
	scroll := opts.ScrollbackSize
	if scroll <= 0 {
		scroll = defaultScrollbackBytes
	}
	shell := strings.TrimSpace(opts.DefaultShell)
	if shell == "" {
		shell = resolveSafeDefaultShell()
	}
	return &Manager{
		enabled:           opts.Enabled,
		resolver:          opts.RepoResolver,
		custodyVerifier:   opts.CustodyVerifier,
		maxSessions:       maxS,
		maxExitedSessions: maxExited,
		scrollbackSize:    scroll,
		defaultShell:      shell,
		sessions:          make(map[string]*Session),
	}
}

func (m *Manager) Enabled() bool {
	if m == nil {
		return false
	}
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.enabled && !m.closed
}

func (m *Manager) Create(req CreateRequest) (*Session, error) {
	if !m.Enabled() {
		return nil, ErrTerminalDisabled
	}
	repoID := strings.TrimSpace(req.RepoID)
	if repoID == "" {
		return nil, ErrRepoForbidden
	}
	if m.resolver == nil {
		return nil, ErrRepoForbidden
	}
	rawRoot, ok := m.resolver.ResolveRepoRoot(repoID)
	if !ok || strings.TrimSpace(rawRoot) == "" {
		return nil, ErrRepoForbidden
	}
	canonRoot, err := canonicalDir(rawRoot)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrInvalidWorkdir, err)
	}
	canonCwd, err := resolveScopedWorkdir(canonRoot, req.Cwd)
	if err != nil {
		return nil, err
	}

	profile := strings.TrimSpace(req.AuthorityProfile)
	if profile == "" {
		profile = AuthorityTrustedLocalHumanShell
	}
	if profile != AuthorityTrustedLocalHumanShell && profile != AuthorityManagedAgentExecution {
		return nil, ErrInvalidAuthority
	}

	surfaceClass := SurfaceClassHumanShell
	authorityClass := AuthorityClassLocalHumanInteractive
	decapodCustodyVerified := false
	admissionRef := strings.TrimSpace(req.DecapodAdmissionRef)

	if profile == AuthorityTrustedLocalHumanShell {
		if req.ClaimsGovernedProof || req.GovernedProofCapable || req.GrantsGovernedProof || admissionRef != "" {
			return nil, ErrHumanShellProofForbidden
		}
	} else {
		surfaceClass = SurfaceClassManagedAgentShell
		authorityClass = AuthorityClassDecapodGovernedAgent
		if req.ClaimsGovernedProof || req.GovernedProofCapable || req.GrantsGovernedProof {
			return nil, fmt.Errorf("%w: interactive PTY cannot independently mint governed proof", ErrInvalidAuthority)
		}
		if strings.TrimSpace(req.TaskID) == "" {
			return nil, fmt.Errorf("%w: managed_agent_execution requires an explicit Decapod task_id", ErrInvalidAuthority)
		}
		checkReq := CustodyCheckRequest{
			RepoID:              repoID,
			CanonicalRepoRoot:   canonRoot,
			TaskID:              strings.TrimSpace(req.TaskID),
			CustodyBranch:       strings.TrimSpace(req.CustodyBranch),
			DecapodSessionID:    strings.TrimSpace(req.DecapodSessionID),
			DecapodAdmissionRef: admissionRef,
		}
		if m.custodyVerifier != nil {
			if err := m.custodyVerifier.VerifyManagedAgentCustody(checkReq); err != nil {
				return nil, fmt.Errorf("%w: %v", ErrCustodyRequired, err)
			}
		} else {
			if err := verifyLocalDecapodCustody(checkReq); err != nil {
				return nil, fmt.Errorf("%w: %v", ErrCustodyRequired, err)
			}
		}
		decapodCustodyVerified = true
	}

	m.mu.Lock()
	if m.closed {
		m.mu.Unlock()
		return nil, ErrTerminalDisabled
	}
	runningCount := 0
	for _, s := range m.sessions {
		if s.Info(false).State == StateRunning {
			runningCount++
		}
	}
	if runningCount >= m.maxSessions {
		m.mu.Unlock()
		return nil, ErrSessionLimit
	}
	m.mu.Unlock()

	cols := clampUint16(req.Cols, minCols, maxCols)
	if req.Cols == 0 {
		cols = 120
	}
	rows := clampUint16(req.Rows, minRows, maxRows)
	if req.Rows == 0 {
		rows = 32
	}

	cmdPath := strings.TrimSpace(req.Command)
	args := req.Args
	if cmdPath == "" {
		cmdPath = m.defaultShell
		if len(args) == 0 {
			args = []string{"-l"}
		}
	}
	resolvedBin, err := exec.LookPath(cmdPath)
	if err != nil {
		return nil, fmt.Errorf("terminal command unavailable: %w", err)
	}

	cmd := exec.Command(resolvedBin, args...)
	cmd.Dir = canonCwd
	cmd.Env = buildSanitizedTerminalEnv(repoID, canonRoot, profile, surfaceClass, authorityClass, req.TaskID)

	ptmx, err := pty.StartWithAttrs(cmd, &pty.Winsize{Cols: cols, Rows: rows}, &syscall.SysProcAttr{
		Setsid:  true,
		Setctty: true,
	})
	if err != nil {
		return nil, fmt.Errorf("start pty: %w", err)
	}

	pid := cmd.Process.Pid
	pgid, pgErr := syscall.Getpgid(pid)
	if pgErr != nil || pgid <= 0 {
		pgid = pid
	}

	now := time.Now().UTC()
	sid := newSessionID()
	title := SanitizeDiagnosticText(req.Title, 128)
	if title == "" {
		title = SanitizeDiagnosticText(filepath.Base(canonRoot)+" · "+filepath.Base(resolvedBin), 128)
	}
	userID := strings.TrimSpace(req.UserID)
	if userID == "" {
		userID = "local"
	}

	sess := &Session{
		id:                     sid,
		title:                  title,
		repoID:                 repoID,
		canonicalRepoRoot:      canonRoot,
		canonicalCwd:           canonCwd,
		userID:                 userID,
		taskID:                 strings.TrimSpace(req.TaskID),
		custodyBranch:          strings.TrimSpace(req.CustodyBranch),
		authorityProfile:       profile,
		surfaceClass:           surfaceClass,
		authorityClass:         authorityClass,
		decapodCustodyVerified: decapodCustodyVerified,
		decapodAdmissionRef:    SanitizeDiagnosticText(admissionRef, 128),
		state:                  StateRunning,
		cols:              cols,
		rows:              rows,
		pid:               pid,
		pgid:              pgid,
		createdAt:         now,
		lastActivityAt:    now,
		cmd:               cmd,
		ptmx:              ptmx,
		sanitizer:         NewEscapeSanitizer(),
		scrollback:        newRingBuffer(m.scrollbackSize),
		subscribers:       make(map[uint64]*Subscriber),
		closedCh:          make(chan struct{}),
		onEnded: func() {
			m.pruneExited(m.maxExitedSessions)
		},
	}

	m.mu.Lock()
	m.sessions[sid] = sess
	m.pruneExitedLocked(m.maxExitedSessions)
	m.mu.Unlock()

	go sess.readLoop()
	return sess, nil
}

func (m *Manager) Get(sessionID string) (*Session, bool) {
	if m == nil {
		return nil, false
	}
	m.mu.RLock()
	defer m.mu.RUnlock()
	s, ok := m.sessions[strings.TrimSpace(sessionID)]
	return s, ok
}

func (m *Manager) List(repoID string, includeProcessTree bool) []SessionInfo {
	if m == nil {
		return nil
	}
	filter := strings.TrimSpace(repoID)
	m.mu.RLock()
	items := make([]*Session, 0, len(m.sessions))
	for _, s := range m.sessions {
		items = append(items, s)
	}
	m.mu.RUnlock()

	out := make([]SessionInfo, 0, len(items))
	for _, s := range items {
		info := s.Info(includeProcessTree)
		if filter != "" && info.RepoID != filter {
			continue
		}
		out = append(out, info)
	}
	return out
}

func (m *Manager) Terminate(sessionID, reason string) error {
	sess, ok := m.Get(sessionID)
	if !ok {
		return ErrSessionNotFound
	}
	return sess.Terminate(reason)
}

func (m *Manager) ActiveCount() int {
	if m == nil {
		return 0
	}
	m.mu.RLock()
	defer m.mu.RUnlock()
	n := 0
	for _, s := range m.sessions {
		if s.Info(false).State == StateRunning {
			n++
		}
	}
	return n
}

func (m *Manager) pruneExited(keep int) (int, int64) {
	if m == nil {
		return 0, 0
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.pruneExitedLocked(keep)
}

func (m *Manager) pruneExitedLocked(keep int) (int, int64) {
	if keep < 0 {
		keep = 0
	}
	type exitedItem struct {
		id      string
		sess    *Session
		endedAt time.Time
	}
	var exited []exitedItem
	for id, s := range m.sessions {
		s.mu.Lock()
		running := s.state == StateRunning
		ts := s.endedAt
		if ts.IsZero() {
			ts = s.lastActivityAt
		}
		s.mu.Unlock()
		if !running {
			exited = append(exited, exitedItem{id: id, sess: s, endedAt: ts})
		}
	}
	if len(exited) <= keep {
		return 0, 0
	}
	sort.Slice(exited, func(i, j int) bool {
		if exited[i].endedAt.Equal(exited[j].endedAt) {
			return exited[i].id < exited[j].id
		}
		return exited[i].endedAt.Before(exited[j].endedAt)
	})
	toRemove := len(exited) - keep
	var freed int64
	for i := 0; i < toRemove; i++ {
		freed += exited[i].sess.releaseInactiveScrollback()
		delete(m.sessions, exited[i].id)
	}
	return toRemove, freed
}

// ReclaimExited prunes exited/terminated sessions down to keep and releases
// their scrollback buffers while strictly preserving all running user sessions (#124).
func (m *Manager) ReclaimExited(keep int) (removed int, bytesFreed int64) {
	if m == nil {
		return 0, 0
	}
	m.mu.Lock()
	removed, bytesFreed = m.pruneExitedLocked(keep)
	remaining := make([]*Session, 0, len(m.sessions))
	for _, s := range m.sessions {
		remaining = append(remaining, s)
	}
	m.mu.Unlock()
	for _, s := range remaining {
		bytesFreed += s.releaseInactiveScrollback()
	}
	return removed, bytesFreed
}

// ResourceSnapshot returns truthful measured session, scrollback, subscriber,
// and active process-group counts across the single shared terminal supervisor (#124).
func (m *Manager) ResourceSnapshot(includeProcessTree bool) ManagerResourceSnapshot {
	if m == nil {
		return ManagerResourceSnapshot{}
	}
	m.mu.RLock()
	items := make([]*Session, 0, len(m.sessions))
	for _, s := range m.sessions {
		items = append(items, s)
	}
	snap := ManagerResourceSnapshot{
		MaxSessions:       m.maxSessions,
		MaxExitedSessions: m.maxExitedSessions,
	}
	m.mu.RUnlock()

	for _, s := range items {
		info := s.Info(includeProcessTree)
		snap.TotalSubscribers += info.Subscribers
		snap.TotalScrollbackBytes += int64(info.ScrollbackBytes)
		snap.TotalDroppedChunks += info.DroppedChunks
		if info.State == StateRunning {
			snap.ActiveSessions++
			if info.ProcessTree != nil {
				snap.ActiveProcessCount += info.ProcessTree.ProcessCount
				snap.ActiveTotalRSSKB += info.ProcessTree.TotalRSSKB
			} else {
				snap.ActiveProcessCount++
			}
		} else {
			snap.ExitedRetainedSessions++
		}
	}
	return snap
}

func (m *Manager) Close() error {
	if m == nil {
		return nil
	}
	m.mu.Lock()
	if m.closed {
		m.mu.Unlock()
		return nil
	}
	m.closed = true
	all := make([]*Session, 0, len(m.sessions))
	for _, s := range m.sessions {
		all = append(all, s)
	}
	m.mu.Unlock()

	for _, s := range all {
		_ = s.Terminate("server_shutdown")
	}
	return nil
}

func resolveSafeDefaultShell() string {
	for _, cand := range []string{os.Getenv("SHELL"), "/bin/zsh", "/bin/bash", "/bin/sh"} {
		c := strings.TrimSpace(cand)
		if c == "" {
			continue
		}
		if fi, err := os.Stat(c); err == nil && !fi.IsDir() && (fi.Mode()&0o111) != 0 {
			return c
		}
	}
	return "/bin/sh"
}

func canonicalDir(path string) (string, error) {
	abs, err := filepath.Abs(strings.TrimSpace(path))
	if err != nil {
		return "", err
	}
	eval, err := filepath.EvalSymlinks(abs)
	if err != nil {
		return "", err
	}
	fi, err := os.Stat(eval)
	if err != nil || !fi.IsDir() {
		return "", errors.New("not a readable directory")
	}
	return eval, nil
}

func resolveScopedWorkdir(canonRoot, requested string) (string, error) {
	req := strings.TrimSpace(requested)
	if req == "" || req == "." {
		return canonRoot, nil
	}
	if strings.ContainsRune(req, '\x00') {
		return "", ErrInvalidWorkdir
	}
	candidate := req
	if !filepath.IsAbs(candidate) {
		candidate = filepath.Join(canonRoot, candidate)
	}
	canonCand, err := canonicalDir(candidate)
	if err != nil {
		return "", fmt.Errorf("%w: %v", ErrInvalidWorkdir, err)
	}
	rel, err := filepath.Rel(canonRoot, canonCand)
	if err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return "", ErrInvalidWorkdir
	}
	return canonCand, nil
}

func buildSanitizedTerminalEnv(repoID, canonRoot, profile, surfaceClass, authorityClass, taskID string) []string {
	var env []string
	hasLocale := false
	for _, kv := range os.Environ() {
		idx := strings.IndexByte(kv, '=')
		if idx <= 0 {
			continue
		}
		k := strings.ToUpper(kv[:idx])
		// Strip sensitive Darkmatter/Decapod internal session/bridge tokens from child shell env (#121)
		if strings.HasPrefix(k, "DARKMATTER_SESSION") ||
			strings.HasPrefix(k, "DARKMATTER_WORKSTATION_TOKEN") ||
			strings.HasPrefix(k, "DARKMATTER_AMNION_TOKEN") ||
			strings.HasPrefix(k, "DARKMATTER_REMOTE_VIEW_") ||
			k == "DECAPOD_SESSION_PASSWORD" {
			continue
		}
		if k == "LANG" || k == "LC_ALL" || k == "LC_CTYPE" {
			if strings.TrimSpace(kv[idx+1:]) != "" {
				hasLocale = true
			}
		}
		env = append(env, kv)
	}
	if !hasLocale {
		// Ensure UTF-8 interactive shell behavior when launched from GUI launchd or minimal env (#116/#123)
		env = append(env, "LANG=en_US.UTF-8", "LC_CTYPE=UTF-8")
	}
	env = append(env,
		"TERM=xterm-256color",
		"COLORTERM=truecolor",
		"DARKMATTER_TERMINAL=1",
		"DARKMATTER_REPO_ID="+repoID,
		"DARKMATTER_REPO_ROOT="+canonRoot,
		"DARKMATTER_AUTHORITY_PROFILE="+profile,
		"DARKMATTER_SURFACE_CLASS="+surfaceClass,
		"DARKMATTER_AUTHORITY_CLASS="+authorityClass,
		"DARKMATTER_GOVERNED_PROOF_CAPABLE=0",
		"DARKMATTER_GRANTS_GOVERNED_PROOF=0",
	)
	if taskID != "" {
		env = append(env, "DARKMATTER_TASK_ID="+taskID)
	}
	return env
}

func verifyLocalDecapodCustody(req CustodyCheckRequest) error {
	if strings.TrimSpace(req.TaskID) == "" {
		return errors.New("missing Decapod task_id")
	}
	if strings.TrimSpace(req.DecapodSessionID) == "" {
		return errors.New("missing active Decapod session_id")
	}
	if strings.TrimSpace(req.DecapodAdmissionRef) == "" {
		return errors.New("missing Decapod admission_ref")
	}
	branch := strings.TrimSpace(req.CustodyBranch)
	if branch == "" {
		return errors.New("missing isolated custody_branch")
	}
	lowBranch := strings.ToLower(branch)
	if lowBranch == "main" || lowBranch == "master" || lowBranch == "head" ||
		lowBranch == "refs/heads/main" || lowBranch == "refs/heads/master" {
		return errors.New("managed agent execution forbidden on protected branch")
	}

	// Verify .decapod/data/decapod.db exists inside the canonical repo root (no symlink escape)
	decapodDir := filepath.Join(req.CanonicalRepoRoot, ".decapod")
	dataDir := filepath.Join(decapodDir, "data")
	dbPath := filepath.Join(dataDir, "decapod.db")
	for _, p := range []string{decapodDir, dataDir, dbPath} {
		fi, err := os.Lstat(p)
		if err != nil {
			return fmt.Errorf("Decapod custody store unavailable (%s)", filepath.Base(p))
		}
		if fi.Mode()&os.ModeSymlink != 0 {
			return errors.New("refusing symlinked Decapod custody store")
		}
	}
	canonDB, err := filepath.EvalSymlinks(dbPath)
	if err != nil {
		return errors.New("cannot resolve Decapod custody database")
	}
	rel, err := filepath.Rel(req.CanonicalRepoRoot, canonDB)
	if err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return errors.New("Decapod custody database escapes canonical repository root")
	}

	db, err := sql.Open("sqlite", "file:"+canonDB+"?mode=ro&_pragma=busy_timeout(1500)")
	if err != nil {
		return errors.New("unable to open Decapod custody store read-only")
	}
	defer db.Close()

	var status, assignedTo, owner string
	rowErr := db.QueryRow(`SELECT COALESCE(status,''), COALESCE(assigned_to,''), COALESCE(owner,'') FROM tasks WHERE id = ?`, req.TaskID).
		Scan(&status, &assignedTo, &owner)
	if rowErr != nil {
		return errors.New("Decapod task not found in repository custody store")
	}
	lowStatus := strings.ToLower(strings.TrimSpace(status))
	if lowStatus == "done" || lowStatus == "closed" || lowStatus == "canceled" || lowStatus == "cancelled" {
		return errors.New("Decapod task is not active")
	}
	if strings.TrimSpace(assignedTo) == "" && strings.TrimSpace(owner) == "" {
		return errors.New("Decapod task has no active custody claim")
	}
	return nil
}

func clampUint16(v, lo, hi uint16) uint16 {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}

func newSessionID() string {
	var raw [12]byte
	_, _ = rand.Read(raw[:])
	return "pty_" + hex.EncodeToString(raw[:])
}

func sampleProcessGroup(rootPID, pgid int) ProcessTreeSample {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	out, err := exec.CommandContext(ctx, "/bin/ps", "-axo", "pid=,pgid=,rss=").Output()
	if err != nil {
		return ProcessTreeSample{RootPID: rootPID, PGID: pgid}
	}
	sample := ProcessTreeSample{RootPID: rootPID, PGID: pgid}
	for _, line := range strings.Split(string(out), "\n") {
		fields := strings.Fields(line)
		if len(fields) < 3 {
			continue
		}
		g, err1 := strconv.Atoi(fields[1])
		rss, err2 := strconv.ParseInt(fields[2], 10, 64)
		if err1 != nil || err2 != nil {
			continue
		}
		if g == pgid {
			sample.ProcessCount++
			sample.TotalRSSKB += rss
		}
	}
	return sample
}
