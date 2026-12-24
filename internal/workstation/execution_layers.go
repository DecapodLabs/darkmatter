package workstation

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"sync"
	"syscall"
	"time"
)

const (
	ExecutionLayerSchemaVersion = "darkmatter.execution_layer.v1"
	ColdWarmBenchSchemaVersion  = "darkmatter.cold_warm_benchmark.v1"
	defaultLayerTTL             = 1 * time.Hour
)

var (
	ErrIsolationBoundaryDenied      = errors.New("requested execution isolation boundary denied; refusing silent downgrade")
	ErrLayerStale                   = errors.New("immutable execution layer TTL expired (stale cache/template)")
	ErrLayerBaseRevisionMismatch    = errors.New("immutable execution layer base revision mismatch")
	ErrLayerToolVersionMismatch     = errors.New("immutable execution layer pinned tool versions mismatch")
	ErrLayerCorrupted               = errors.New("immutable execution layer digest integrity verification failed")
	ErrLayerForbiddenStateDetected  = errors.New("forbidden live credential, conversation, custody, or process state detected in immutable layer")
	ErrSharedExternalTargetConflict = errors.New("refusing unsafe concurrent execution on shared non-disposable external effect target")
)

// LayerSpec pins base revision, tool versions, content-addressed SHA-256 digest,
// and TTL/freshness for an immutable toolchain/workspace baseline (#127).
type LayerSpec struct {
	SchemaVersion string            `json:"schema_version"`
	LayerID       string            `json:"layer_id"`
	RepoID        string            `json:"repo_id"`
	BaseRevision  string            `json:"base_revision"`
	ToolVersions  map[string]string `json:"tool_versions"`
	Digest        string            `json:"digest"`
	CreatedAt     time.Time         `json:"created_at"`
	TTLSeconds    int64             `json:"ttl_seconds"`
	Immutable     bool              `json:"immutable"`
	BaselinePath  string            `json:"baseline_path"`
	SizeBytes     int64             `json:"size_bytes"`
	FileCount     int               `json:"file_count"`
}

type AttemptAuthorityScope struct {
	AttemptTokenID          string `json:"attempt_token_id"`
	ScopedRepoID            string `json:"scoped_repo_id"`
	ScopedRevision          string `json:"scoped_revision"`
	ScopedWorktreePath      string `json:"scoped_worktree_path"`
	IssuedAt                string `json:"issued_at"`
	ExpiresAt               string `json:"expires_at"`
	Revoked                 bool   `json:"revoked"`
	InheritedFromLayer      bool   `json:"inherited_from_layer"`
	InheritedCredentials    bool   `json:"inherited_credentials"`
	InheritedConversation   bool   `json:"inherited_conversation"`
	InheritedMutableCustody bool   `json:"inherited_mutable_custody"`
	InheritedProcessState   bool   `json:"inherited_process_state"`
}

type AttemptIsolationPolicy struct {
	AttemptID             string            `json:"attempt_id"`
	WorkloadID            string            `json:"workload_id,omitempty"`
	RepoID                string            `json:"repo_id"`
	RequestedAdapter      string            `json:"requested_adapter"`
	RequiredBaseRevision  string            `json:"required_base_revision"`
	RequiredToolVersions  map[string]string `json:"required_tool_versions,omitempty"`
	ExpectedLayerDigest   string            `json:"expected_layer_digest,omitempty"`
	LayerTTL              time.Duration     `json:"-"`
	ExternalEffectTargets []string          `json:"external_effect_targets,omitempty"`
	RequireFreshLayer     bool              `json:"require_fresh_layer,omitempty"`
}

type PreparedAttempt struct {
	SchemaVersion         string                `json:"schema_version"`
	AttemptID             string                `json:"attempt_id"`
	WorkloadID            string                `json:"workload_id,omitempty"`
	RepoID                string                `json:"repo_id"`
	BaseRevision          string                `json:"base_revision"`
	LayerDigest           string                `json:"layer_digest"`
	WarmHit               bool                  `json:"warm_hit"`
	WorktreePath          string                `json:"worktree_path"`
	MutableStateDir       string                `json:"mutable_state_dir"`
	Authority             AttemptAuthorityScope `json:"authority"`
	AdapterDecision       AdmissionDecision     `json:"adapter_decision"`
	ExternalTargets       []string              `json:"external_targets,omitempty"`
	PreparedAt            string                `json:"prepared_at"`
	LaunchDurationMs      float64               `json:"launch_duration_ms"`
	DiskLayerBytes        int64                 `json:"disk_layer_bytes"`
	DiskMutableDeltaBytes int64                 `json:"disk_mutable_delta_bytes"`
}

type AttemptCleanupReport struct {
	AttemptID        string   `json:"attempt_id"`
	CleanedAt        string   `json:"cleaned_at"`
	WorktreeRemoved  bool     `json:"worktree_removed"`
	TempStateRemoved bool     `json:"temp_state_removed"`
	TargetsReleased  bool     `json:"targets_released"`
	AuthorityRevoked bool     `json:"authority_revoked"`
	ResidualPaths    []string `json:"residual_paths"`
}

type ExecutionLayerDiagnostics struct {
	SchemaVersion      string   `json:"schema_version"`
	ActiveLayers       int      `json:"active_layers"`
	ActiveAttempts     int      `json:"active_attempts"`
	LockedTargets      int      `json:"locked_external_targets"`
	AdmissionPolicy    string   `json:"admission_policy"`
	WarmReuseProhibits []string `json:"warm_reuse_prohibits"`
}

type activeAttemptRecord struct {
	attempt  PreparedAttempt
	repoRoot string
}

// ExecutionLayerManager manages content-addressed immutable baseline layers and
// fresh per-attempt mutable worktrees + scoped authority without ever cloning
// live credentials, agent conversations, mutable custody, running process state,
// or unsafe shared external targets (#127).
type ExecutionLayerManager struct {
	mu           sync.Mutex
	baseDir      string
	now          func() time.Time
	layers       map[string]*LayerSpec          // key: repoID|baseRevision|toolHash
	attempts     map[string]*activeAttemptRecord // key: attemptID
	targetOwners map[string]string              // non-disposable external target -> attemptID
}

func NewExecutionLayerManager(baseDir string) *ExecutionLayerManager {
	dir := strings.TrimSpace(baseDir)
	if dir == "" {
		dir = filepath.Join(os.TempDir(), "darkmatter-execution-layers")
	}
	return &ExecutionLayerManager{
		baseDir:      dir,
		now:          func() time.Time { return time.Now().UTC() },
		layers:       make(map[string]*LayerSpec),
		attempts:     make(map[string]*activeAttemptRecord),
		targetOwners: make(map[string]string),
	}
}

func (m *ExecutionLayerManager) WithNowFunc(fn func() time.Time) *ExecutionLayerManager {
	m.mu.Lock()
	defer m.mu.Unlock()
	if fn != nil {
		m.now = fn
	}
	return m
}

func (m *ExecutionLayerManager) Diagnostics() ExecutionLayerDiagnostics {
	m.mu.Lock()
	defer m.mu.Unlock()
	return ExecutionLayerDiagnostics{
		SchemaVersion:   ExecutionLayerSchemaVersion,
		ActiveLayers:    len(m.layers),
		ActiveAttempts:  len(m.attempts),
		LockedTargets:   len(m.targetOwners),
		AdmissionPolicy: "fail_closed_no_downgrade",
		WarmReuseProhibits: []string{
			"live_credentials_and_secrets",
			"agent_conversations",
			"mutable_decapod_custody",
			"running_process_state",
			"shared_non_disposable_external_effect_targets",
		},
	}
}

func layerLookupKey(repoID, baseRevision string, toolVersions map[string]string) string {
	return strings.TrimSpace(repoID) + "|" + strings.TrimSpace(baseRevision) + "|" + canonicalToolVersionsHash(toolVersions)
}

func canonicalToolVersionsHash(tools map[string]string) string {
	keys := make([]string, 0, len(tools))
	for k := range tools {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	h := sha256.New()
	for _, k := range keys {
		h.Write([]byte(strings.TrimSpace(k)))
		h.Write([]byte("="))
		h.Write([]byte(strings.TrimSpace(tools[k])))
		h.Write([]byte("\n"))
	}
	return hex.EncodeToString(h.Sum(nil))[:16]
}

// ValidateLayer verifies base revision match, pinned tool versions, freshness TTL,
// absence of forbidden live state, and content-addressed SHA-256 digest integrity.
func (m *ExecutionLayerManager) ValidateLayer(spec LayerSpec, requiredBaseRev string, requiredTools map[string]string) error {
	now := m.now()
	if strings.TrimSpace(requiredBaseRev) != "" && !strings.EqualFold(strings.TrimSpace(spec.BaseRevision), strings.TrimSpace(requiredBaseRev)) {
		return fmt.Errorf("%w: layer=%s required=%s", ErrLayerBaseRevisionMismatch, spec.BaseRevision, requiredBaseRev)
	}
	if len(requiredTools) > 0 && canonicalToolVersionsHash(spec.ToolVersions) != canonicalToolVersionsHash(requiredTools) {
		return ErrLayerToolVersionMismatch
	}
	ttl := time.Duration(spec.TTLSeconds) * time.Second
	if ttl <= 0 {
		ttl = defaultLayerTTL
	}
	if now.Sub(spec.CreatedAt) > ttl {
		return fmt.Errorf("%w: age=%s ttl=%s", ErrLayerStale, now.Sub(spec.CreatedAt), ttl)
	}
	digest, _, _, err := computeImmutableLayerDigest(spec.BaselinePath, spec.BaseRevision, spec.ToolVersions)
	if err != nil {
		return fmt.Errorf("%w: %v", ErrLayerCorrupted, err)
	}
	if digest != spec.Digest {
		return fmt.Errorf("%w: expected=%s observed=%s", ErrLayerCorrupted, spec.Digest, digest)
	}
	return nil
}

// EnsureImmutableLayer materializes (or validates an existing warm) content-addressed
// immutable baseline layer strictly from committed Git tree contents at baseRevision,
// stripping/refusing any forbidden live credentials, conversations, mutable custody, or PID files.
func (m *ExecutionLayerManager) EnsureImmutableLayer(
	ctx context.Context,
	repoRoot string,
	repoID string,
	baseRevision string,
	toolVersions map[string]string,
	ttl time.Duration,
) (LayerSpec, bool, error) {
	if strings.TrimSpace(repoID) == "" || strings.TrimSpace(baseRevision) == "" {
		return LayerSpec{}, false, errors.New("repo_id and base_revision are required")
	}
	if ttl <= 0 {
		ttl = defaultLayerTTL
	}
	toolsCopy := copyStringMap(toolVersions)
	key := layerLookupKey(repoID, baseRevision, toolsCopy)

	m.mu.Lock()
	existing, hasExisting := m.layers[key]
	m.mu.Unlock()

	if hasExisting {
		if err := m.ValidateLayer(*existing, baseRevision, toolsCopy); err != nil {
			// Surface integrity/staleness errors explicitly to caller (fail-closed, never silently reuse corrupted/stale cache!)
			return LayerSpec{}, false, err
		}
		return *existing, true, nil
	}

	// Build a fresh content-addressed immutable baseline strictly from clean git archive at baseRevision.
	layersDir := filepath.Join(m.baseDir, "layers")
	if err := os.MkdirAll(layersDir, 0o700); err != nil {
		return LayerSpec{}, false, err
	}
	stagingDir, err := os.MkdirTemp(layersDir, "stage-*")
	if err != nil {
		return LayerSpec{}, false, err
	}
	cleanupStage := true
	defer func() {
		if cleanupStage {
			_ = makeTreeWritable(stagingDir)
			_ = os.RemoveAll(stagingDir)
		}
	}()

	if err := extractCleanGitTree(ctx, repoRoot, baseRevision, stagingDir); err != nil {
		return LayerSpec{}, false, err
	}

	// Refuse/strip any forbidden live credentials, conversations, mutable .decapod custody, or PID/socket files!
	if err := sanitizeAndVerifyNoForbiddenLayerState(stagingDir); err != nil {
		return LayerSpec{}, false, err
	}

	// Write pinned toolchain manifest into immutable baseline
	manifestBytes, _ := json.Marshal(map[string]any{
		"base_revision": baseRevision,
		"tool_versions": toolsCopy,
	})
	if err := os.WriteFile(filepath.Join(stagingDir, ".darkmatter-layer-pins.json"), manifestBytes, 0o444); err != nil {
		return LayerSpec{}, false, err
	}

	digest, sizeBytes, fileCount, err := computeImmutableLayerDigest(stagingDir, baseRevision, toolsCopy)
	if err != nil {
		return LayerSpec{}, false, err
	}
	shortHex := strings.TrimPrefix(digest, "sha256:")
	if len(shortHex) > 24 {
		shortHex = shortHex[:24]
	}
	finalDir := filepath.Join(layersDir, "layer-"+shortHex)

	// Mark baseline read-only to enforce immutability across warm reuses
	_ = makeTreeReadOnly(stagingDir)

	m.mu.Lock()
	defer m.mu.Unlock()
	if _, statErr := os.Stat(finalDir); statErr == nil {
		_ = makeTreeWritable(finalDir)
		_ = os.RemoveAll(finalDir)
	}
	if err := os.Rename(stagingDir, finalDir); err != nil {
		return LayerSpec{}, false, err
	}
	cleanupStage = false

	spec := &LayerSpec{
		SchemaVersion: ExecutionLayerSchemaVersion,
		LayerID:       "layer-" + shortHex,
		RepoID:        repoID,
		BaseRevision:  baseRevision,
		ToolVersions:  toolsCopy,
		Digest:        digest,
		CreatedAt:     m.now(),
		TTLSeconds:    int64(ttl.Seconds()),
		Immutable:     true,
		BaselinePath:  finalDir,
		SizeBytes:     sizeBytes,
		FileCount:     fileCount,
	}
	m.layers[key] = spec
	return *spec, false, nil
}

// PrepareAttempt enforces adapter admission, non-shared external target locking,
// immutable layer verification, fresh per-attempt mutable worktree allocation,
// and fresh per-attempt scoped authority minting (#127).
func (m *ExecutionLayerManager) PrepareAttempt(
	ctx context.Context,
	repoRoot string,
	policy AttemptIsolationPolicy,
	inv RuntimeAdapterInventory,
) (PreparedAttempt, error) {
	start := time.Now()
	if strings.TrimSpace(policy.AttemptID) == "" {
		policy.AttemptID = "att_" + randomHexSmall(8)
	}
	if strings.TrimSpace(policy.RepoID) == "" || strings.TrimSpace(policy.RequiredBaseRevision) == "" {
		return PreparedAttempt{}, errors.New("repo_id and required_base_revision are required")
	}

	// 1. Fail-closed isolation admission — ZERO silent downgrade!
	reqAdapter := strings.TrimSpace(policy.RequestedAdapter)
	if reqAdapter == "" {
		reqAdapter = AdapterHostProcess
	}
	decision := EvaluateAdapterAdmission(reqAdapter, inv)
	if !decision.Admitted || decision.FallbackOccurred {
		return PreparedAttempt{AdapterDecision: decision}, fmt.Errorf("%w: %s", ErrIsolationBoundaryDenied, decision.Reason)
	}

	// 2. Enforce exclusive external effect target locking (refuse unsafe concurrent execution on shared external targets!)
	lockedTargets, err := m.acquireExternalTargets(policy.AttemptID, policy.ExternalEffectTargets)
	if err != nil {
		return PreparedAttempt{AdapterDecision: decision}, err
	}
	releaseTargetsOnErr := true
	defer func() {
		if releaseTargetsOnErr {
			m.releaseExternalTargets(policy.AttemptID)
		}
	}()

	// 3. Validate or build content-addressed immutable baseline layer
	ttl := policy.LayerTTL
	if ttl <= 0 {
		ttl = defaultLayerTTL
	}
	var layer LayerSpec
	var warmHit bool
	if policy.ExpectedLayerDigest != "" {
		// Caller pinned an existing warm layer digest; validate strictly against revision, tools, TTL, and SHA-256!
		m.mu.Lock()
		var matched *LayerSpec
		for _, cand := range m.layers {
			if cand.Digest == policy.ExpectedLayerDigest {
				cp := *cand
				matched = &cp
				break
			}
		}
		m.mu.Unlock()
		if matched == nil {
			return PreparedAttempt{AdapterDecision: decision}, fmt.Errorf("%w: pinned layer digest %s not found", ErrLayerCorrupted, policy.ExpectedLayerDigest)
		}
		if err := m.ValidateLayer(*matched, policy.RequiredBaseRevision, policy.RequiredToolVersions); err != nil {
			return PreparedAttempt{AdapterDecision: decision}, err
		}
		layer = *matched
		warmHit = true
	} else {
		layer, warmHit, err = m.EnsureImmutableLayer(ctx, repoRoot, policy.RepoID, policy.RequiredBaseRevision, policy.RequiredToolVersions, ttl)
		if err != nil {
			return PreparedAttempt{AdapterDecision: decision}, err
		}
	}

	// 4. Allocate fresh per-attempt mutable worktree & fresh empty mutable state directory
	attemptsDir := filepath.Join(m.baseDir, "attempts", policy.AttemptID)
	wtPath := filepath.Join(attemptsDir, "worktree")
	stateDir := filepath.Join(attemptsDir, "state")
	if err := os.MkdirAll(stateDir, 0o700); err != nil {
		return PreparedAttempt{}, err
	}
	cleanupDirsOnErr := true
	defer func() {
		if cleanupDirsOnErr {
			_ = removeGitWorktree(ctx, repoRoot, wtPath)
			_ = os.RemoveAll(attemptsDir)
		}
	}()

	cmd := exec.CommandContext(ctx, "git", "-C", repoRoot, "worktree", "add", "--detach", wtPath, policy.RequiredBaseRevision)
	if out, wtErr := cmd.CombinedOutput(); wtErr != nil {
		return PreparedAttempt{}, fmt.Errorf("allocate fresh attempt worktree: %v (%s)", wtErr, strings.TrimSpace(string(out)))
	}

	// Verify fresh worktree contains zero inherited credentials, conversations, or mutable .decapod/data custody
	if err := verifyAttemptIsolationHygiene(wtPath, stateDir); err != nil {
		return PreparedAttempt{}, err
	}

	// 5. Mint fresh per-attempt scoped authority (NEVER inherited from layer or prior attempt!)
	now := m.now()
	auth := AttemptAuthorityScope{
		AttemptTokenID:          "att_tok_" + randomHexSmall(12),
		ScopedRepoID:            policy.RepoID,
		ScopedRevision:          policy.RequiredBaseRevision,
		ScopedWorktreePath:      wtPath,
		IssuedAt:                now.Format(time.RFC3339),
		ExpiresAt:               now.Add(30 * time.Minute).Format(time.RFC3339),
		Revoked:                 false,
		InheritedFromLayer:      false,
		InheritedCredentials:    false,
		InheritedConversation:   false,
		InheritedMutableCustody: false,
		InheritedProcessState:   false,
	}

	deltaBytes := directorySizeBytes(wtPath) + directorySizeBytes(stateDir)
	elapsedMs := float64(time.Since(start).Microseconds()) / 1000.0

	prepared := PreparedAttempt{
		SchemaVersion:         ExecutionLayerSchemaVersion,
		AttemptID:             policy.AttemptID,
		WorkloadID:            policy.WorkloadID,
		RepoID:                policy.RepoID,
		BaseRevision:          policy.RequiredBaseRevision,
		LayerDigest:           layer.Digest,
		WarmHit:               warmHit,
		WorktreePath:          wtPath,
		MutableStateDir:       stateDir,
		Authority:             auth,
		AdapterDecision:       decision,
		ExternalTargets:       lockedTargets,
		PreparedAt:            now.Format(time.RFC3339),
		LaunchDurationMs:      elapsedMs,
		DiskLayerBytes:        layer.SizeBytes,
		DiskMutableDeltaBytes: deltaBytes,
	}

	m.mu.Lock()
	m.attempts[policy.AttemptID] = &activeAttemptRecord{attempt: prepared, repoRoot: repoRoot}
	m.mu.Unlock()

	releaseTargetsOnErr = false
	cleanupDirsOnErr = false
	return prepared, nil
}

// CleanupAttempt deterministically removes per-attempt worktree and mutable state,
// revokes attempt authority, releases external target locks, and verifies zero residuals (#127).
func (m *ExecutionLayerManager) CleanupAttempt(ctx context.Context, attemptID string) (AttemptCleanupReport, bool) {
	m.mu.Lock()
	rec, ok := m.attempts[attemptID]
	if ok {
		rec.attempt.Authority.Revoked = true
		delete(m.attempts, attemptID)
	}
	for target, owner := range m.targetOwners {
		if owner == attemptID {
			delete(m.targetOwners, target)
		}
	}
	m.mu.Unlock()

	report := AttemptCleanupReport{
		AttemptID:        attemptID,
		CleanedAt:        m.now().Format(time.RFC3339),
		TargetsReleased:  true,
		AuthorityRevoked: true,
		ResidualPaths:    []string{},
	}
	if !ok {
		report.WorktreeRemoved = true
		report.TempStateRemoved = true
		return report, false
	}

	_ = removeGitWorktree(ctx, rec.repoRoot, rec.attempt.WorktreePath)
	attemptRoot := filepath.Dir(rec.attempt.WorktreePath)
	_ = makeTreeWritable(attemptRoot)
	_ = os.RemoveAll(attemptRoot)

	if _, err := os.Stat(rec.attempt.WorktreePath); os.IsNotExist(err) {
		report.WorktreeRemoved = true
	} else {
		report.ResidualPaths = append(report.ResidualPaths, rec.attempt.WorktreePath)
	}
	if _, err := os.Stat(rec.attempt.MutableStateDir); os.IsNotExist(err) {
		report.TempStateRemoved = true
	} else {
		report.ResidualPaths = append(report.ResidualPaths, rec.attempt.MutableStateDir)
	}
	return report, true
}

func (m *ExecutionLayerManager) acquireExternalTargets(attemptID string, targets []string) ([]string, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	acquired := make([]string, 0, len(targets))
	for _, raw := range targets {
		t := strings.TrimSpace(raw)
		if t == "" {
			continue
		}
		// Explicitly disposable targets (prefixed disposable:) do not contend across attempts.
		if strings.HasPrefix(strings.ToLower(t), "disposable:") {
			acquired = append(acquired, t)
			continue
		}
		if owner, busy := m.targetOwners[t]; busy && owner != attemptID {
			return nil, fmt.Errorf("%w: target=%q already held by attempt=%q", ErrSharedExternalTargetConflict, t, owner)
		}
	}
	for _, raw := range targets {
		t := strings.TrimSpace(raw)
		if t == "" || strings.HasPrefix(strings.ToLower(t), "disposable:") {
			continue
		}
		m.targetOwners[t] = attemptID
		acquired = append(acquired, t)
	}
	sort.Strings(acquired)
	return acquired, nil
}

func (m *ExecutionLayerManager) releaseExternalTargets(attemptID string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	for target, owner := range m.targetOwners {
		if owner == attemptID {
			delete(m.targetOwners, target)
		}
	}
}

type ColdWarmSample struct {
	Mode                         string  `json:"mode"` // cold | warm
	Iteration                    int     `json:"iteration"`
	LaunchMs                     float64 `json:"launch_ms"`
	TimeToFirstQualifiedActionMs float64 `json:"time_to_first_qualified_action_ms"`
	DiskLayerBytes               int64   `json:"disk_layer_bytes"`
	DiskMutableDeltaBytes        int64   `json:"disk_mutable_delta_bytes"`
	CPUMs                        float64 `json:"cpu_ms"`
	PeakRSSKB                    int64   `json:"peak_rss_kb"`
	CleanupVerified              bool    `json:"cleanup_verified"`
}

type ColdWarmBenchmarkReport struct {
	SchemaVersion                    string           `json:"schema_version"`
	MeasuredAt                       string           `json:"measured_at"`
	HostOS                           string           `json:"host_os"`
	HostArch                         string           `json:"host_arch"`
	IterationsPerMode                int              `json:"iterations_per_mode"`
	ColdLaunchMs                     float64          `json:"cold_launch_ms"`
	WarmLaunchMs                     float64          `json:"warm_launch_ms"`
	ColdTimeToFirstQualifiedActionMs float64          `json:"cold_time_to_first_qualified_action_ms"`
	WarmTimeToFirstQualifiedActionMs float64          `json:"warm_time_to_first_qualified_action_ms"`
	DiskLayerBytes                   int64            `json:"disk_layer_bytes"`
	DiskMutableDeltaBytes            int64            `json:"disk_mutable_delta_bytes"`
	ColdCPUMs                        float64          `json:"cold_cpu_ms"`
	WarmCPUMs                        float64          `json:"warm_cpu_ms"`
	PeakRSSKB                        int64            `json:"peak_rss_kb"`
	MacOSLinuxVMNote                 string           `json:"macos_linux_vm_note"`
	Samples                          []ColdWarmSample `json:"samples"`
}

// RunColdVsWarmBenchmark executes real local temp git/worktree cold and warm attempts
// and captures actual launch latency, disk usage, CPU time, peak RSS, and time to first
// qualified action (#127).
func RunColdVsWarmBenchmark(ctx context.Context, repoRoot, repoID, baseRevision string, iterations int) (ColdWarmBenchmarkReport, error) {
	if iterations < 1 {
		iterations = 3
	}
	inv := RuntimeAdapterInventory{
		SchemaVersion: RuntimeAdaptersSchemaVersion,
		HostOS:        runtime.GOOS,
		HostArch:      runtime.GOARCH,
		Adapters: []RuntimeAdapterProfile{
			{ID: AdapterHostProcess, Available: true, Supported: true, Status: "ready"},
		},
	}
	tools := map[string]string{"go": runtime.Version(), "git": "local"}

	samples := make([]ColdWarmSample, 0, iterations*2)
	var coldLaunchSum, warmLaunchSum float64
	var coldTTFASum, warmTTFASum float64
	var coldCPUSum, warmCPUSum float64
	var lastLayerBytes, lastDeltaBytes, maxRSSKB int64

	runQualifiedAction := func(wtPath string) error {
		out, err := exec.CommandContext(ctx, "git", "-C", wtPath, "rev-parse", "HEAD").Output()
		if err != nil {
			return err
		}
		if strings.TrimSpace(string(out)) != strings.TrimSpace(baseRevision) {
			return fmt.Errorf("qualified action HEAD mismatch: got %q want %q", strings.TrimSpace(string(out)), baseRevision)
		}
		return nil
	}

	// Cold iterations (fresh ExecutionLayerManager per iteration -> cold immutable layer build + worktree + qualified action)
	for i := 1; i <= iterations; i++ {
		coldRoot, err := os.MkdirTemp("", "dm-bench-cold-*")
		if err != nil {
			return ColdWarmBenchmarkReport{}, err
		}
		mgr := NewExecutionLayerManager(coldRoot)
		cpuBefore, _ := sampleProcessCPUAndRSS()
		t0 := time.Now()
		att, err := mgr.PrepareAttempt(ctx, repoRoot, AttemptIsolationPolicy{
			AttemptID:            fmt.Sprintf("cold-%d", i),
			RepoID:               repoID,
			RequestedAdapter:     AdapterHostProcess,
			RequiredBaseRevision: baseRevision,
			RequiredToolVersions: tools,
		}, inv)
		if err != nil {
			_ = os.RemoveAll(coldRoot)
			return ColdWarmBenchmarkReport{}, err
		}
		if err := runQualifiedAction(att.WorktreePath); err != nil {
			_, _ = mgr.CleanupAttempt(ctx, att.AttemptID)
			_ = os.RemoveAll(coldRoot)
			return ColdWarmBenchmarkReport{}, err
		}
		ttfaMs := float64(time.Since(t0).Microseconds()) / 1000.0
		cpuAfter, rssKB := sampleProcessCPUAndRSS()
		cpuDelta := cpuAfter - cpuBefore
		if cpuDelta < 0 {
			cpuDelta = 0
		}
		rep, _ := mgr.CleanupAttempt(ctx, att.AttemptID)
		_ = makeTreeWritable(coldRoot)
		_ = os.RemoveAll(coldRoot)

		coldLaunchSum += att.LaunchDurationMs
		coldTTFASum += ttfaMs
		coldCPUSum += cpuDelta
		lastLayerBytes = att.DiskLayerBytes
		lastDeltaBytes = att.DiskMutableDeltaBytes
		if rssKB > maxRSSKB {
			maxRSSKB = rssKB
		}
		samples = append(samples, ColdWarmSample{
			Mode:                         "cold",
			Iteration:                    i,
			LaunchMs:                     att.LaunchDurationMs,
			TimeToFirstQualifiedActionMs: ttfaMs,
			DiskLayerBytes:               att.DiskLayerBytes,
			DiskMutableDeltaBytes:        att.DiskMutableDeltaBytes,
			CPUMs:                        cpuDelta,
			PeakRSSKB:                    rssKB,
			CleanupVerified:              rep.WorktreeRemoved && rep.TempStateRemoved && len(rep.ResidualPaths) == 0,
		})
	}

	// Warm iterations (single warm immutable layer reused across fresh worktrees + fresh authority)
	warmRoot, err := os.MkdirTemp("", "dm-bench-warm-*")
	if err != nil {
		return ColdWarmBenchmarkReport{}, err
	}
	defer func() {
		_ = makeTreeWritable(warmRoot)
		_ = os.RemoveAll(warmRoot)
	}()
	warmMgr := NewExecutionLayerManager(warmRoot)
	layer, _, err := warmMgr.EnsureImmutableLayer(ctx, repoRoot, repoID, baseRevision, tools, time.Hour)
	if err != nil {
		return ColdWarmBenchmarkReport{}, err
	}
	for i := 1; i <= iterations; i++ {
		cpuBefore, _ := sampleProcessCPUAndRSS()
		t0 := time.Now()
		att, err := warmMgr.PrepareAttempt(ctx, repoRoot, AttemptIsolationPolicy{
			AttemptID:            fmt.Sprintf("warm-%d", i),
			RepoID:               repoID,
			RequestedAdapter:     AdapterHostProcess,
			RequiredBaseRevision: baseRevision,
			RequiredToolVersions: tools,
			ExpectedLayerDigest:  layer.Digest,
		}, inv)
		if err != nil {
			return ColdWarmBenchmarkReport{}, err
		}
		if err := runQualifiedAction(att.WorktreePath); err != nil {
			_, _ = warmMgr.CleanupAttempt(ctx, att.AttemptID)
			return ColdWarmBenchmarkReport{}, err
		}
		ttfaMs := float64(time.Since(t0).Microseconds()) / 1000.0
		cpuAfter, rssKB := sampleProcessCPUAndRSS()
		cpuDelta := cpuAfter - cpuBefore
		if cpuDelta < 0 {
			cpuDelta = 0
		}
		rep, _ := warmMgr.CleanupAttempt(ctx, att.AttemptID)

		warmLaunchSum += att.LaunchDurationMs
		warmTTFASum += ttfaMs
		warmCPUSum += cpuDelta
		if rssKB > maxRSSKB {
			maxRSSKB = rssKB
		}
		samples = append(samples, ColdWarmSample{
			Mode:                         "warm",
			Iteration:                    i,
			LaunchMs:                     att.LaunchDurationMs,
			TimeToFirstQualifiedActionMs: ttfaMs,
			DiskLayerBytes:               att.DiskLayerBytes,
			DiskMutableDeltaBytes:        att.DiskMutableDeltaBytes,
			CPUMs:                        cpuDelta,
			PeakRSSKB:                    rssKB,
			CleanupVerified:              rep.WorktreeRemoved && rep.TempStateRemoved && len(rep.ResidualPaths) == 0,
		})
	}

	vmNote := "Native Linux host: OCI namespaces do not require an intermediate Linux VM."
	if runtime.GOOS == "darwin" {
		vmNote = "Measured on macOS (" + runtime.GOARCH + "): host_process worktree measurements incur zero VM tax; oci_confined on macOS requires a Linux VM (Lima/Podman/Docker Desktop) whose boot latency and guest RAM are accounted for separately."
	}

	n := float64(iterations)
	return ColdWarmBenchmarkReport{
		SchemaVersion:                    ColdWarmBenchSchemaVersion,
		MeasuredAt:                       time.Now().UTC().Format(time.RFC3339),
		HostOS:                           runtime.GOOS,
		HostArch:                         runtime.GOARCH,
		IterationsPerMode:                iterations,
		ColdLaunchMs:                     coldLaunchSum / n,
		WarmLaunchMs:                     warmLaunchSum / n,
		ColdTimeToFirstQualifiedActionMs: coldTTFASum / n,
		WarmTimeToFirstQualifiedActionMs: warmTTFASum / n,
		DiskLayerBytes:                   lastLayerBytes,
		DiskMutableDeltaBytes:            lastDeltaBytes,
		ColdCPUMs:                        coldCPUSum / n,
		WarmCPUMs:                        warmCPUSum / n,
		PeakRSSKB:                        maxRSSKB,
		MacOSLinuxVMNote:                 vmNote,
		Samples:                          samples,
	}, nil
}

func extractCleanGitTree(ctx context.Context, repoRoot, rev, destDir string) error {
	// Export committed files via git ls-tree + git cat-file/show without external tar dependency.
	listCmd := exec.CommandContext(ctx, "git", "-C", repoRoot, "ls-tree", "-r", "-z", "--name-only", rev)
	out, err := listCmd.Output()
	if err != nil {
		return fmt.Errorf("git ls-tree %s: %w", rev, err)
	}
	entries := strings.Split(string(out), "\x00")
	for _, rel := range entries {
		if rel == "" {
			continue
		}
		if isForbiddenLayerPath(rel) {
			continue
		}
		showCmd := exec.CommandContext(ctx, "git", "-C", repoRoot, "show", rev+":"+rel)
		blob, showErr := showCmd.Output()
		if showErr != nil {
			return fmt.Errorf("git show %s:%s: %w", rev, rel, showErr)
		}
		target := filepath.Join(destDir, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
			return err
		}
		if err := os.WriteFile(target, blob, 0o644); err != nil {
			return err
		}
	}
	return nil
}

func isForbiddenLayerPath(relPath string) bool {
	norm := strings.ToLower(filepath.ToSlash(strings.TrimSpace(relPath)))
	base := filepath.Base(norm)
	if strings.HasPrefix(norm, ".decapod/data/") ||
		strings.HasPrefix(norm, ".decapod/workspaces/") ||
		strings.HasPrefix(norm, ".decapod/sessions/") ||
		strings.HasPrefix(norm, "conversations/") ||
		strings.HasPrefix(norm, "transcripts/") ||
		norm == ".decapod/governance.json" {
		return true
	}
	switch {
	case base == ".env" || strings.HasPrefix(base, ".env."):
		return true
	case base == "cloud-account.json" || base == "credentials.json" || base == "id_rsa" || base == "id_ed25519":
		return true
	case strings.HasSuffix(base, ".pem") || strings.HasSuffix(base, ".key") || strings.HasSuffix(base, ".pid") || strings.HasSuffix(base, ".sock"):
		return true
	}
	return false
}

func sanitizeAndVerifyNoForbiddenLayerState(root string) error {
	return filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, rErr := filepath.Rel(root, p)
		if rErr != nil || rel == "." {
			return nil
		}
		if isForbiddenLayerPath(rel) {
			return fmt.Errorf("%w: %s", ErrLayerForbiddenStateDetected, rel)
		}
		return nil
	})
}

func verifyAttemptIsolationHygiene(wtPath, stateDir string) error {
	for _, forbiddenRel := range []string{
		".decapod/data/decapod.db",
		".decapod/data/witnesses.db",
		".decapod/data/workspace-leases",
	} {
		if _, err := os.Stat(filepath.Join(wtPath, filepath.FromSlash(forbiddenRel))); err == nil {
			return fmt.Errorf("%w: worktree inherited %s", ErrLayerForbiddenStateDetected, forbiddenRel)
		}
	}
	entries, err := os.ReadDir(stateDir)
	if err != nil || len(entries) != 0 {
		return fmt.Errorf("%w: attempt mutable state dir must start empty", ErrLayerForbiddenStateDetected)
	}
	return nil
}

func computeImmutableLayerDigest(root, baseRevision string, toolVersions map[string]string) (string, int64, int, error) {
	info, err := os.Stat(root)
	if err != nil || !info.IsDir() {
		return "", 0, 0, errors.New("layer baseline directory missing")
	}
	var relFiles []string
	err = filepath.WalkDir(root, func(p string, d fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if d.IsDir() {
			return nil
		}
		rel, rErr := filepath.Rel(root, p)
		if rErr != nil {
			return rErr
		}
		if isForbiddenLayerPath(rel) {
			return fmt.Errorf("%w: %s", ErrLayerForbiddenStateDetected, rel)
		}
		relFiles = append(relFiles, filepath.ToSlash(rel))
		return nil
	})
	if err != nil {
		return "", 0, 0, err
	}
	sort.Strings(relFiles)

	h := sha256.New()
	h.Write([]byte("base=" + strings.TrimSpace(baseRevision) + "\n"))
	h.Write([]byte("tools=" + canonicalToolVersionsHash(toolVersions) + "\n"))
	var totalBytes int64
	for _, rel := range relFiles {
		raw, rErr := os.ReadFile(filepath.Join(root, filepath.FromSlash(rel)))
		if rErr != nil {
			return "", 0, 0, rErr
		}
		totalBytes += int64(len(raw))
		h.Write([]byte("F:" + rel + "\x00"))
		h.Write(raw)
		h.Write([]byte{0})
	}
	return "sha256:" + hex.EncodeToString(h.Sum(nil)), totalBytes, len(relFiles), nil
}

func removeGitWorktree(ctx context.Context, repoRoot, wtPath string) error {
	if strings.TrimSpace(wtPath) == "" {
		return nil
	}
	if strings.TrimSpace(repoRoot) != "" {
		_ = exec.CommandContext(ctx, "git", "-C", repoRoot, "worktree", "remove", "--force", wtPath).Run()
		_ = exec.CommandContext(ctx, "git", "-C", repoRoot, "worktree", "prune").Run()
	}
	return os.RemoveAll(wtPath)
}

func directorySizeBytes(root string) int64 {
	var total int64
	_ = filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return nil
		}
		if info, sErr := d.Info(); sErr == nil {
			total += info.Size()
		}
		return nil
	})
	return total
}

func makeTreeReadOnly(root string) error {
	var dirs []string
	_ = filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		if d.IsDir() {
			dirs = append(dirs, p)
		} else {
			_ = os.Chmod(p, 0o444)
		}
		return nil
	})
	for i := len(dirs) - 1; i >= 0; i-- {
		_ = os.Chmod(dirs[i], 0o555)
	}
	return nil
}

func makeTreeWritable(root string) error {
	_ = filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		if d.IsDir() {
			_ = os.Chmod(p, 0o700)
		} else {
			_ = os.Chmod(p, 0o600)
		}
		return nil
	})
	return nil
}

func copyStringMap(in map[string]string) map[string]string {
	out := make(map[string]string, len(in))
	for k, v := range in {
		out[k] = v
	}
	return out
}

func randomHexSmall(n int) string {
	b := make([]byte, n)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}

func sampleProcessCPUAndRSS() (cpuMs float64, peakRSSKB int64) {
	var ru syscall.Rusage
	if err := syscall.Getrusage(syscall.RUSAGE_SELF, &ru); err != nil {
		return 0, 0
	}
	userMs := float64(ru.Utime.Sec)*1000.0 + float64(ru.Utime.Usec)/1000.0
	sysMs := float64(ru.Stime.Sec)*1000.0 + float64(ru.Stime.Usec)/1000.0
	rss := int64(ru.Maxrss)
	if runtime.GOOS == "darwin" {
		// On macOS, Rusage.Maxrss is reported in bytes; normalize to KiB.
		rss = rss / 1024
	}
	return userMs + sysMs, rss
}
