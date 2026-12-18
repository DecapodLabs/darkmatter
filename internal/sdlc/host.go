package sdlc

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/DecapodLabs/darkmatter/internal/localgit"
)

const (
	defaultCircuitFailureThreshold = 3
	defaultCircuitCooldown         = 30 * time.Second
	defaultRateLimitPerMin         = 60
	maxConcurrentExtensionCalls    = 4
)

type RepoTarget struct {
	RepoID   string
	RepoRoot string
}

type ObserveRequest struct {
	RepoID          string
	RepoRoot        string
	ExtensionID     string
	ComponentFilter string
	ForceRefresh    bool
}

type BuiltinExtension interface {
	ID() string
	Name() string
	Capabilities() []string
	ZeroEgress() bool
	Enabled(cfg HostConfig) bool
	Observe(ctx context.Context, target RepoTarget, anchor Anchor, hints *RepoHints, cfg HostConfig) (Observation, error)
}

type HostOptions struct {
	StateDir         string
	ExplicitConfig   *HostConfig
	ResolveSecret    SecretResolver
	DisableDiskCache bool
	Now              func() time.Time
	LocalRuntime     *LocalRuntimeIntrospector
	StdioExecutor    *StdioExecutor
}

type TestExtensionResult struct {
	SchemaVersion   string               `json:"schema_version"`
	ExtensionID     string               `json:"extension_id"`
	Runtime         RuntimeKind          `json:"runtime"`
	ReadOnly        bool                 `json:"read_only"`
	GrantsReadiness bool                 `json:"grants_readiness"`
	Health          HealthState          `json:"health"`
	Reason          string               `json:"reason,omitempty"`
	Descriptor      *ExtensionDescriptor `json:"descriptor,omitempty"`
	CheckedAt       string               `json:"checked_at"`
}

type Host struct {
	registry  *Registry
	builtins  []BuiltinExtension
	stdioExec *StdioExecutor
	wasmExec  *WASMExecutor
	cache     *observationCache
	sf        *singleflightGroup
	limiters  *rateLimiterMap
	breakers  *circuitBreakerMap
	nowFn     func() time.Time

	statusMu   sync.RWMutex
	lastStatus map[string]ExtensionStatus
}

func NewHost(opts HostOptions) *Host {
	nowFn := opts.Now
	if nowFn == nil {
		nowFn = time.Now
	}
	reg := NewRegistry(opts.StateDir, opts.ExplicitConfig)
	stdio := opts.StdioExecutor
	if stdio == nil {
		stdio = &StdioExecutor{ResolveSecret: opts.ResolveSecret}
	}
	localRT := opts.LocalRuntime
	if localRT == nil {
		localRT = NewLocalRuntimeIntrospector()
	}

	cacheDir := ""
	if !opts.DisableDiskCache && strings.TrimSpace(reg.StateDir()) != "" {
		cacheDir = filepath.Join(reg.StateDir(), "cache")
	}

	return &Host{
		registry: reg,
		builtins: []BuiltinExtension{
			NewLocalIaCScanner(),
			NewLocalReceiptReader(),
			localRT,
		},
		stdioExec:  stdio,
		wasmExec:   &WASMExecutor{},
		cache:      newObservationCache(cacheDir, MaxCacheEntries, nowFn),
		sf:         newSingleflightGroup(),
		limiters:   newRateLimiterMap(nowFn),
		breakers:   newCircuitBreakerMap(defaultCircuitFailureThreshold, defaultCircuitCooldown, nowFn),
		nowFn:      nowFn,
		lastStatus: map[string]ExtensionStatus{},
	}
}

func (h *Host) Registry() *Registry { return h.registry }

func ResolveAnchor(ctx context.Context, target RepoTarget) Anchor {
	branch, headSHA := localgit.ReadHead(target.RepoRoot)
	tag := readExactHeadTag(ctx, target.RepoRoot, headSHA)
	a := Anchor{
		RepoID:    target.RepoID,
		CommitSHA: headSHA,
		HashAlg:   DetectHashAlg(headSHA),
		Branch:    branch,
		Tag:       tag,
	}
	a.Normalize("")
	return a
}

func (h *Host) Status(ctx context.Context, target RepoTarget) HostStatusResponse {
	var anchorPtr *Anchor
	if strings.TrimSpace(target.RepoRoot) != "" {
		a := ResolveAnchor(ctx, target)
		anchorPtr = &a
	}
	cfg := h.registry.hostConfig
	statuses := make([]ExtensionStatus, 0, len(h.builtins)+len(cfg.Extensions))

	for _, b := range h.builtins {
		st := h.statusForBuiltin(b, cfg)
		statuses = append(statuses, st)
	}
	for _, ext := range cfg.Extensions {
		st := h.statusForTier2(ext)
		statuses = append(statuses, st)
	}
	sort.Slice(statuses, func(i, j int) bool { return statuses[i].ID < statuses[j].ID })

	return HostStatusResponse{
		SchemaVersion:     StatusSchemaVersion,
		ReadOnly:          true,
		GrantsReadiness:   false,
		AuthorityBoundary: AuthorityBoundary,
		ZeroSecretGate:    true,
		ObservedAt:        h.nowFn().UTC().Format(time.RFC3339),
		Repository:        target.RepoID,
		Anchor:            anchorPtr,
		LocalRuntimeOptIn: cfg.LocalRuntime.Enabled,
		ConfigLoaded:      h.registry.ConfigLoaded(),
		ConfigError:       h.registry.ConfigError(),
		Extensions:        statuses,
	}
}

func (h *Host) Observe(ctx context.Context, req ObserveRequest) (AggregatedObservation, error) {
	target := RepoTarget{RepoID: strings.TrimSpace(req.RepoID), RepoRoot: strings.TrimSpace(req.RepoRoot)}
	anchor := ResolveAnchor(ctx, target)
	hints, hintsErr := LoadRepoHints(target.RepoRoot)
	if hintsErr != nil {

		hints = nil
	}

	cfg := h.registry.hostConfig
	filterExt := strings.TrimSpace(req.ExtensionID)

	type task struct {
		id      string
		builtin BuiltinExtension
		tier2   *ExtensionConfig
	}
	var tasks []task
	for _, b := range h.builtins {
		if filterExt != "" && b.ID() != filterExt {
			continue
		}
		tasks = append(tasks, task{id: b.ID(), builtin: b})
	}
	for i := range cfg.Extensions {
		ext := cfg.Extensions[i]
		if filterExt != "" && ext.ID != filterExt {
			continue
		}
		extCopy := ext
		tasks = append(tasks, task{id: ext.ID, tier2: &extCopy})
	}
	if filterExt != "" && len(tasks) == 0 {
		return AggregatedObservation{}, fmt.Errorf("%w: %s", ErrExtensionNotFound, filterExt)
	}

	sem := make(chan struct{}, maxConcurrentExtensionCalls)
	var mu sync.Mutex
	var statuses []ExtensionStatus
	var observations []Observation
	var wg sync.WaitGroup

	for _, t := range tasks {
		wg.Add(1)
		go func(tk task) {
			defer wg.Done()
			select {
			case sem <- struct{}{}:
				defer func() { <-sem }()
			case <-ctx.Done():
				return
			}
			var st ExtensionStatus
			var obs *Observation
			if tk.builtin != nil {
				st, obs = h.runBuiltin(ctx, tk.builtin, target, anchor, hints, cfg, req.ForceRefresh)
			} else if tk.tier2 != nil {
				st, obs = h.runTier2(ctx, *tk.tier2, target, anchor, hints, req.ForceRefresh)
			}
			mu.Lock()
			statuses = append(statuses, st)
			if obs != nil {
				observations = append(observations, *obs)
			}
			mu.Unlock()
		}(t)
	}
	wg.Wait()

	if hintsErr != nil {
		statuses = append(statuses, ExtensionStatus{
			ID:              "repo_hints",
			Name:            "Repository Mapping Hints",
			Runtime:         RuntimeBuiltinLocal,
			Enabled:         true,
			ReadOnly:        true,
			GrantsReadiness: false,
			Health:          HealthDegraded,
			Reason:          "Ignored [darkmatter.sdlc] hints: " + hintsErr.Error(),
			ZeroEgress:      true,
		})
	}

	return CorrelateAndAggregate(anchor, statuses, observations, hints, req.ComponentFilter), nil
}

func (h *Host) Refresh(ctx context.Context, req ObserveRequest) (AggregatedObservation, error) {
	h.cache.invalidate(req.RepoID, req.ExtensionID)
	req.ForceRefresh = true
	return h.Observe(ctx, req)
}

func (h *Host) TestExtension(ctx context.Context, target RepoTarget, extID string) (TestExtensionResult, error) {
	id := strings.TrimSpace(extID)
	nowStr := h.nowFn().UTC().Format(time.RFC3339)

	for _, b := range h.builtins {
		if b.ID() == id {
			cfg := h.registry.hostConfig
			enabled := b.Enabled(cfg)
			health := HealthActiveFresh
			reason := "Built-in zero-egress scanner ready."
			if !enabled {
				health = HealthDisabled
				reason = "Opt-in local runtime introspector is disabled by default."
			}
			return TestExtensionResult{
				SchemaVersion:   StatusSchemaVersion,
				ExtensionID:     b.ID(),
				Runtime:         RuntimeBuiltinLocal,
				ReadOnly:        true,
				GrantsReadiness: false,
				Health:          health,
				Reason:          reason,
				Descriptor: &ExtensionDescriptor{
					Protocol:        ExtensionRPCProtocol,
					ID:              b.ID(),
					Name:            b.Name(),
					Version:         "builtin-v1",
					ReadOnly:        true,
					GrantsReadiness: false,
					Capabilities:    b.Capabilities(),
				},
				CheckedAt: nowStr,
			}, nil
		}
	}

	ext, ok := h.registry.FindTier2(id)
	if !ok {
		return TestExtensionResult{}, fmt.Errorf("%w: %s", ErrExtensionNotFound, id)
	}
	if !ext.Enabled {
		return TestExtensionResult{
			SchemaVersion:   StatusSchemaVersion,
			ExtensionID:     ext.ID,
			Runtime:         ext.Runtime,
			ReadOnly:        true,
			GrantsReadiness: false,
			Health:          HealthDisabled,
			Reason:          "Extension is disabled in host extensions.toml.",
			CheckedAt:       nowStr,
		}, nil
	}
	if ext.Runtime == RuntimeWASMJSONRPC {
		hr, err := h.wasmExec.Health(ctx, ext)
		if err != nil {
			return TestExtensionResult{
				SchemaVersion:   StatusSchemaVersion,
				ExtensionID:     ext.ID,
				Runtime:         ext.Runtime,
				ReadOnly:        true,
				GrantsReadiness: false,
				Health:          HealthDegraded,
				Reason:          err.Error(),
				CheckedAt:       nowStr,
			}, nil
		}
		return TestExtensionResult{
			SchemaVersion:   StatusSchemaVersion,
			ExtensionID:     ext.ID,
			Runtime:         ext.Runtime,
			ReadOnly:        true,
			GrantsReadiness: false,
			Health:          hr.Health,
			Reason:          hr.Reason,
			CheckedAt:       nowStr,
		}, nil
	}

	desc, err := h.stdioExec.Describe(ctx, ext)
	if err != nil {
		return TestExtensionResult{
			SchemaVersion:   StatusSchemaVersion,
			ExtensionID:     ext.ID,
			Runtime:         ext.Runtime,
			ReadOnly:        true,
			GrantsReadiness: false,
			Health:          HealthDegraded,
			Reason:          err.Error(),
			CheckedAt:       nowStr,
		}, nil
	}
	hr, hErr := h.stdioExec.Health(ctx, ext)
	if hErr != nil {
		return TestExtensionResult{
			SchemaVersion:   StatusSchemaVersion,
			ExtensionID:     ext.ID,
			Runtime:         ext.Runtime,
			ReadOnly:        true,
			GrantsReadiness: false,
			Health:          HealthDegraded,
			Reason:          hErr.Error(),
			Descriptor:      &desc,
			CheckedAt:       nowStr,
		}, nil
	}
	return TestExtensionResult{
		SchemaVersion:   StatusSchemaVersion,
		ExtensionID:     ext.ID,
		Runtime:         ext.Runtime,
		ReadOnly:        true,
		GrantsReadiness: false,
		Health:          hr.Health,
		Reason:          hr.Reason,
		Descriptor:      &desc,
		CheckedAt:       nowStr,
	}, nil
}

func (h *Host) runBuiltin(ctx context.Context, b BuiltinExtension, target RepoTarget, anchor Anchor, hints *RepoHints, cfg HostConfig, force bool) (ExtensionStatus, *Observation) {
	base := h.statusForBuiltin(b, cfg)
	if !b.Enabled(cfg) {
		base.Health = HealthDisabled
		base.Reason = "Disabled by default (enable [local_runtime] in extensions.toml to opt in)."
		h.recordStatus(base)
		return base, nil
	}
	if strings.TrimSpace(target.RepoRoot) == "" {
		base.Health = HealthUnconfigured
		base.Reason = "No local repository checkout resolved."
		h.recordStatus(base)
		return base, nil
	}

	hintsDigest := ""
	if hints != nil {
		hintsDigest = hints.Digest
	}
	cacheKey := buildObservationCacheKey(target.RepoID, anchor.CommitSHA, b.ID(), hintsDigest)
	if !force {
		if entry, fresh, found := h.cache.get(cacheKey); found && fresh {
			obs := entry.Observation
			obs.CacheHit = true
			base.Health = obs.Health
			base.Reason = obs.HealthReason
			base.LastObservedAt = obs.ObservedAt
			base.CacheHit = true
			h.recordStatus(base)
			return base, &obs
		}
	}

	val, err := h.sf.do(cacheKey, func() (any, error) {
		obs, oErr := b.Observe(ctx, target, anchor, hints, cfg)
		if oErr != nil {
			return nil, oErr
		}
		if vErr := ValidateObservation(&obs); vErr != nil {
			return nil, vErr
		}
		h.cache.put(cacheKey, target.RepoID, b.ID(), obs, DefaultCacheTTL)
		return obs, nil
	})
	if err != nil {
		base.Health = HealthDegraded
		base.Reason = sanitizeErrorString(err.Error())
		if entry, _, found := h.cache.get(cacheKey); found {
			obs := entry.Observation
			obs.Health = HealthStale
			obs.HealthReason = "Serving stale cached observation after error: " + base.Reason
			obs.CacheHit = true
			base.Health = HealthStale
			h.recordStatus(base)
			return base, &obs
		}
		h.recordStatus(base)
		return base, nil
	}

	obs := val.(Observation)
	base.Health = obs.Health
	base.Reason = obs.HealthReason
	base.LastObservedAt = obs.ObservedAt
	base.CacheHit = false
	h.recordStatus(base)
	return base, &obs
}

func (h *Host) runTier2(ctx context.Context, ext ExtensionConfig, target RepoTarget, anchor Anchor, hints *RepoHints, force bool) (ExtensionStatus, *Observation) {
	base := h.statusForTier2(ext)
	if !ext.Enabled {
		base.Health = HealthDisabled
		base.Reason = "Disabled in host extensions.toml."
		h.recordStatus(base)
		return base, nil
	}
	if hints != nil && len(hints.AllowedExtensions) > 0 && !containsString(hints.AllowedExtensions, ext.ID) {
		base.Health = HealthDisabled
		base.Reason = "Extension not listed in repository [darkmatter.sdlc].allowed_extensions."
		h.recordStatus(base)
		return base, nil
	}

	hintsDigest := ""
	if hints != nil {
		hintsDigest = hints.Digest
	}
	cacheKey := buildObservationCacheKey(target.RepoID, anchor.CommitSHA, ext.ID, hintsDigest)

	if !force {
		if entry, fresh, found := h.cache.get(cacheKey); found && fresh {
			obs := entry.Observation
			obs.CacheHit = true
			base.Health = obs.Health
			base.Reason = obs.HealthReason
			base.LastObservedAt = obs.ObservedAt
			base.CacheHit = true
			h.recordStatus(base)
			return base, &obs
		}
	}

	if !h.breakers.allow(ext.ID) {
		base.Health = HealthDegraded
		base.CircuitState = "open"
		base.Reason = "Circuit breaker open after consecutive failures."
		if entry, _, found := h.cache.get(cacheKey); found {
			obs := entry.Observation
			obs.Health = HealthStale
			obs.CacheHit = true
			h.recordStatus(base)
			return base, &obs
		}
		h.recordStatus(base)
		return base, nil
	}

	rpm := ext.RateLimitPerMin
	if rpm <= 0 {
		rpm = defaultRateLimitPerMin
	}
	if !h.limiters.allow(ext.ID, rpm) {
		base.Health = HealthRateLimited
		base.Reason = fmt.Sprintf("Rate limit exceeded (%d/min).", rpm)
		if entry, _, found := h.cache.get(cacheKey); found {
			obs := entry.Observation
			obs.Health = HealthStale
			obs.CacheHit = true
			h.recordStatus(base)
			return base, &obs
		}
		h.recordStatus(base)
		return base, nil
	}

	val, err := h.sf.do(cacheKey, func() (any, error) {
		var obs Observation
		var oErr error
		switch ext.Runtime {
		case RuntimeWASMJSONRPC:
			obs, oErr = h.wasmExec.Observe(ctx, ext, anchor)
		default:
			obs, oErr = h.stdioExec.Observe(ctx, ext, anchor, hints)
		}
		if oErr != nil {
			return nil, oErr
		}
		if vErr := ValidateObservation(&obs); vErr != nil {
			return nil, vErr
		}
		h.cache.put(cacheKey, target.RepoID, ext.ID, obs, ext.CacheTTL())
		return obs, nil
	})
	if err != nil {
		h.breakers.recordFailure(ext.ID)
		base.CircuitState = h.breakers.state(ext.ID)
		if errors.Is(err, ErrReadinessGrantForbidden) || errors.Is(err, ErrWriteCapabilityForbidden) || errors.Is(err, ErrDigestMismatch) {
			base.Health = HealthDegraded
		} else if strings.Contains(strings.ToLower(err.Error()), "auth") || strings.Contains(strings.ToLower(err.Error()), "unauthorized") {
			base.Health = HealthAuthExpired
		} else {
			base.Health = HealthDegraded
		}
		base.Reason = sanitizeErrorString(err.Error())
		h.recordStatus(base)
		return base, nil
	}

	h.breakers.recordSuccess(ext.ID)
	obs := val.(Observation)
	base.Health = obs.Health
	base.Reason = obs.HealthReason
	base.LastObservedAt = obs.ObservedAt
	base.CircuitState = h.breakers.state(ext.ID)
	h.recordStatus(base)
	return base, &obs
}

func (h *Host) statusForBuiltin(b BuiltinExtension, cfg HostConfig) ExtensionStatus {
	enabled := b.Enabled(cfg)
	st := ExtensionStatus{
		ID:               b.ID(),
		Name:             b.Name(),
		Runtime:          RuntimeBuiltinLocal,
		Enabled:          enabled,
		ReadOnly:         true,
		GrantsReadiness:  false,
		Health:           HealthConfigured,
		Capabilities:     append([]string(nil), b.Capabilities()...),
		ZeroEgress:       b.ZeroEgress(),
		SupportsRefresh:  true,
		SupportsSelfTest: true,
	}
	if !enabled {
		st.Health = HealthDisabled
		st.Reason = "Disabled by default; opt-in required."
	}
	h.statusMu.RLock()
	if prev, ok := h.lastStatus[b.ID()]; ok && prev.Enabled == enabled {
		st.Health = prev.Health
		st.Reason = prev.Reason
		st.LastObservedAt = prev.LastObservedAt
		st.CacheHit = prev.CacheHit
	}
	h.statusMu.RUnlock()
	return st
}

func (h *Host) statusForTier2(ext ExtensionConfig) ExtensionStatus {
	slotNames := make([]string, 0, len(ext.CredentialSlots))
	for k := range ext.CredentialSlots {
		slotNames = append(slotNames, k)
	}
	sort.Strings(slotNames)

	health := HealthConfigured
	reason := ""
	if !ext.Enabled {
		health = HealthDisabled
		reason = "Disabled in host extensions.toml."
	} else if ext.Runtime == RuntimeWASMJSONRPC {
		health = HealthUnsupportedInMode
		reason = "WASM runtime unavailable in pure-stdlib offline build."
	}

	st := ExtensionStatus{
		ID:               ext.ID,
		Name:             ext.Name,
		Runtime:          ext.Runtime,
		Enabled:          ext.Enabled,
		ReadOnly:         true,
		GrantsReadiness:  false,
		Health:           health,
		Reason:           reason,
		DigestPinned:     sha256HexRe.MatchString(ext.SHA256),
		AllowedHosts:     append([]string(nil), ext.AllowedHosts...),
		Capabilities:     append([]string(nil), ext.Capabilities...),
		CircuitState:     h.breakers.state(ext.ID),
		RateLimitPerMin:  ext.RateLimitPerMin,
		ZeroEgress:       len(ext.AllowedHosts) == 0,
		CredentialSlots:  slotNames,
		SupportsRefresh:  true,
		SupportsSelfTest: true,
	}
	h.statusMu.RLock()
	if prev, ok := h.lastStatus[ext.ID]; ok && prev.Enabled == ext.Enabled {
		st.Health = prev.Health
		st.Reason = prev.Reason
		st.LastObservedAt = prev.LastObservedAt
		st.CacheHit = prev.CacheHit
	}
	h.statusMu.RUnlock()
	return st
}

func (h *Host) recordStatus(st ExtensionStatus) {
	h.statusMu.Lock()
	h.lastStatus[st.ID] = st
	h.statusMu.Unlock()
}

func containsString(list []string, target string) bool {
	for _, s := range list {
		if s == target {
			return true
		}
	}
	return false
}

type cachedObservation struct {
	Key         string      `json:"key"`
	RepoID      string      `json:"repo_id"`
	ExtensionID string      `json:"extension_id"`
	ExpiresAt   time.Time   `json:"expires_at"`
	Observation Observation `json:"observation"`
}

type observationCache struct {
	mu      sync.RWMutex
	dir     string
	maxSize int
	order   []string
	entries map[string]cachedObservation
	nowFn   func() time.Time
}

func newObservationCache(dir string, maxSize int, nowFn func() time.Time) *observationCache {
	if maxSize <= 0 {
		maxSize = MaxCacheEntries
	}
	return &observationCache{
		dir:     strings.TrimSpace(dir),
		maxSize: maxSize,
		entries: make(map[string]cachedObservation, maxSize),
		nowFn:   nowFn,
	}
}

func buildObservationCacheKey(repoID, commitSHA, extID, hintsDigest string) string {
	raw := fmt.Sprintf("%s\x00%s\x00%s\x00%s\x00%s", ObservationSchemaVersion, repoID, commitSHA, extID, hintsDigest)
	sum := sha256.Sum256([]byte(raw))
	return hex.EncodeToString(sum[:24])
}

func (c *observationCache) get(key string) (cachedObservation, bool, bool) {
	if c == nil || key == "" {
		return cachedObservation{}, false, false
	}
	now := c.nowFn().UTC()
	c.mu.RLock()
	entry, ok := c.entries[key]
	c.mu.RUnlock()
	if ok {
		return entry, now.Before(entry.ExpiresAt), true
	}
	if c.dir == "" {
		return cachedObservation{}, false, false
	}
	diskEntry, dOK := c.readDisk(key)
	if !dOK {
		return cachedObservation{}, false, false
	}
	c.mu.Lock()
	c.insertMemLocked(key, diskEntry)
	c.mu.Unlock()
	return diskEntry, now.Before(diskEntry.ExpiresAt), true
}

func (c *observationCache) put(key, repoID, extID string, obs Observation, ttl time.Duration) {
	if c == nil || key == "" {
		return
	}
	if ttl <= 0 {
		ttl = DefaultCacheTTL
	}
	entry := cachedObservation{
		Key:         key,
		RepoID:      repoID,
		ExtensionID: extID,
		ExpiresAt:   c.nowFn().UTC().Add(ttl),
		Observation: obs,
	}
	c.mu.Lock()
	c.insertMemLocked(key, entry)
	c.mu.Unlock()

	if c.dir != "" {
		_ = c.writeDisk(key, entry)
	}
}

func (c *observationCache) insertMemLocked(key string, entry cachedObservation) {
	if _, exists := c.entries[key]; !exists {
		if len(c.order) >= c.maxSize {
			evict := c.order[0]
			c.order = c.order[1:]
			delete(c.entries, evict)
		}
		c.order = append(c.order, key)
	}
	c.entries[key] = entry
}

func (c *observationCache) invalidate(repoID, extID string) {
	if c == nil {
		return
	}
	repoID = strings.TrimSpace(repoID)
	extID = strings.TrimSpace(extID)
	c.mu.Lock()
	var evictedKeys []string
	kept := make([]string, 0, len(c.order))
	for _, k := range c.order {
		e := c.entries[k]
		matchRepo := repoID == "" || e.RepoID == repoID
		matchExt := extID == "" || e.ExtensionID == extID
		if matchRepo && matchExt {
			delete(c.entries, k)
			evictedKeys = append(evictedKeys, k)
		} else {
			kept = append(kept, k)
		}
	}
	c.order = kept
	c.mu.Unlock()

	if c.dir != "" {
		for _, k := range evictedKeys {
			_ = os.Remove(filepath.Join(c.dir, k+".json"))
		}
	}
}

func (c *observationCache) writeDisk(key string, entry cachedObservation) error {
	raw, err := json.Marshal(entry)
	if err != nil || len(raw) > MaxCacheFileBytes {
		return err
	}
	if err := os.MkdirAll(c.dir, 0o700); err != nil {
		return err
	}
	_ = os.Chmod(c.dir, 0o700)
	tmp, err := os.CreateTemp(c.dir, ".sdlc-cache-*.tmp")
	if err != nil {
		return err
	}
	tmpPath := tmp.Name()
	cleanup := true
	defer func() {
		if cleanup {
			_ = os.Remove(tmpPath)
		}
	}()
	if _, err := tmp.Write(raw); err != nil {
		_ = tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	if err := os.Chmod(tmpPath, 0o600); err != nil {
		return err
	}
	if err := os.Rename(tmpPath, filepath.Join(c.dir, key+".json")); err != nil {
		return err
	}
	cleanup = false
	return nil
}

func (c *observationCache) readDisk(key string) (cachedObservation, bool) {
	path := filepath.Join(c.dir, key+".json")
	info, err := os.Lstat(path)
	if err != nil || !info.Mode().IsRegular() || info.Size() > MaxCacheFileBytes || info.Mode().Perm()&0o077 != 0 {
		return cachedObservation{}, false
	}
	f, err := os.Open(path)
	if err != nil {
		return cachedObservation{}, false
	}
	defer f.Close()
	raw, err := io.ReadAll(io.LimitReader(f, MaxCacheFileBytes+1))
	if err != nil || len(raw) > MaxCacheFileBytes {
		return cachedObservation{}, false
	}
	var entry cachedObservation
	if err := json.Unmarshal(raw, &entry); err != nil {
		return cachedObservation{}, false
	}
	if err := ValidateObservation(&entry.Observation); err != nil {
		return cachedObservation{}, false
	}
	return entry, true
}

type sfCall struct {
	wg  sync.WaitGroup
	val any
	err error
}

type singleflightGroup struct {
	mu    sync.Mutex
	calls map[string]*sfCall
}

func newSingleflightGroup() *singleflightGroup {
	return &singleflightGroup{calls: map[string]*sfCall{}}
}

func (g *singleflightGroup) do(key string, fn func() (any, error)) (any, error) {
	g.mu.Lock()
	if c, ok := g.calls[key]; ok {
		g.mu.Unlock()
		c.wg.Wait()
		return c.val, c.err
	}
	c := &sfCall{}
	c.wg.Add(1)
	g.calls[key] = c
	g.mu.Unlock()

	defer func() {
		c.wg.Done()
		g.mu.Lock()
		delete(g.calls, key)
		g.mu.Unlock()
	}()

	c.val, c.err = fn()
	return c.val, c.err
}

type rateLimiterMap struct {
	mu      sync.Mutex
	windows map[string][]time.Time
	nowFn   func() time.Time
}

func newRateLimiterMap(nowFn func() time.Time) *rateLimiterMap {
	return &rateLimiterMap{windows: map[string][]time.Time{}, nowFn: nowFn}
}

func (r *rateLimiterMap) allow(extID string, limitPerMin int) bool {
	if limitPerMin <= 0 {
		return true
	}
	now := r.nowFn()
	cutoff := now.Add(-time.Minute)

	r.mu.Lock()
	defer r.mu.Unlock()
	stamps := r.windows[extID]
	kept := stamps[:0]
	for _, ts := range stamps {
		if ts.After(cutoff) {
			kept = append(kept, ts)
		}
	}
	if len(kept) >= limitPerMin {
		r.windows[extID] = kept
		return false
	}
	kept = append(kept, now)
	r.windows[extID] = kept
	return true
}

type breakerState struct {
	failures  int
	openUntil time.Time
}

type circuitBreakerMap struct {
	mu        sync.Mutex
	threshold int
	cooldown  time.Duration
	states    map[string]*breakerState
	nowFn     func() time.Time
}

func newCircuitBreakerMap(threshold int, cooldown time.Duration, nowFn func() time.Time) *circuitBreakerMap {
	if threshold <= 0 {
		threshold = defaultCircuitFailureThreshold
	}
	if cooldown <= 0 {
		cooldown = defaultCircuitCooldown
	}
	return &circuitBreakerMap{
		threshold: threshold,
		cooldown:  cooldown,
		states:    map[string]*breakerState{},
		nowFn:     nowFn,
	}
}

func (cb *circuitBreakerMap) allow(extID string) bool {
	now := cb.nowFn()
	cb.mu.Lock()
	defer cb.mu.Unlock()
	st := cb.states[extID]
	if st == nil || st.openUntil.IsZero() {
		return true
	}
	return !now.Before(st.openUntil)
}

func (cb *circuitBreakerMap) recordSuccess(extID string) {
	cb.mu.Lock()
	defer cb.mu.Unlock()
	delete(cb.states, extID)
}

func (cb *circuitBreakerMap) recordFailure(extID string) {
	now := cb.nowFn()
	cb.mu.Lock()
	defer cb.mu.Unlock()
	st := cb.states[extID]
	if st == nil {
		st = &breakerState{}
		cb.states[extID] = st
	}
	st.failures++
	if st.failures >= cb.threshold {
		st.openUntil = now.Add(cb.cooldown)
	}
}

func (cb *circuitBreakerMap) state(extID string) string {
	now := cb.nowFn()
	cb.mu.Lock()
	defer cb.mu.Unlock()
	st := cb.states[extID]
	if st == nil || st.failures == 0 {
		return "closed"
	}
	if !st.openUntil.IsZero() {
		if now.Before(st.openUntil) {
			return "open"
		}
		return "half_open"
	}
	return "closed"
}
