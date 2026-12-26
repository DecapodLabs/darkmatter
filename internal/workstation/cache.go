package workstation

import (
	"container/list"
	"crypto/sha256"
	"errors"
	"strconv"
	"sync"
	"sync/atomic"
	"time"
)

const (
	CacheSchemaVersion          = "darkmatter.bounded_cache.v1"
	EventBusSchemaVersion       = "darkmatter.ephemeral_event_bus.v1"
	HintReconcilerSchemaVersion = "darkmatter.transient_hint_reconciler.v1"

	defaultCacheMaxEntries     = 128
	defaultCacheMaxBytes       = 8 * 1024 * 1024
	defaultCacheTTL            = 30 * time.Second
	defaultEventBusBuffer      = 64
	defaultMaxEventSubscribers = 256
	defaultMaxRetainedEvents   = 256
	defaultMaxSeenEventIDs     = 256
)

var (
	// ErrAuthoritativeFetcherRequired is returned when a hint reconciler lacks
	// an authoritative backing read function.
	ErrAuthoritativeFetcherRequired = errors.New("authoritative store fetcher required for reconciliation")
)

// CacheStats reports bounded in-process cache behavior and explicit non-authority
// invariants (#126).
type CacheStats struct {
	SchemaVersion                string `json:"schema_version"`
	Backend                      string `json:"backend"`
	Enabled                      bool   `json:"enabled"`
	Entries                      int    `json:"entries"`
	MaxEntries                   int    `json:"max_entries"`
	BytesUsed                    int64  `json:"bytes_used"`
	MaxBytes                     int64  `json:"max_bytes"`
	TTLSeconds                   int64  `json:"ttl_seconds"`
	Hits                         uint64 `json:"hits"`
	Misses                       uint64 `json:"misses"`
	Evictions                    uint64 `json:"evictions"`
	TTLExpirations               uint64 `json:"ttl_expirations"`
	Invalidations                uint64 `json:"invalidations"`
	Corruptions                  uint64 `json:"corruptions"`
	OversizedRejects             uint64 `json:"oversized_rejects"`
	StaleGenerationRejects       uint64 `json:"stale_generation_rejects"`
	Bypasses                     uint64 `json:"bypasses"`
	RevokedPrincipals            int    `json:"revoked_principals"`
	CacheIsAuthoritative         bool   `json:"cache_is_authoritative"`
	CacheOutageBlocksCorrectness bool   `json:"cache_outage_blocks_correctness"`
	NoDuplicatedGovernanceStore  bool   `json:"no_duplicated_governance_store"`
}

type cacheEntry struct {
	key         string
	principalID string
	repoID      string
	value       []byte
	digest      [32]byte
	expiresAt   time.Time
}

type principalCacheState struct {
	generation uint64
	revoked    bool
}

// BoundedCache is a principal- and repository-scoped, bounded-memory LRU+TTL
// in-process cache (#126). Cache hints NEVER confer governance authority and
// cache disable, flush, corruption, or outage never impairs correctness.
type BoundedCache struct {
	mu         sync.Mutex
	maxEntries int
	maxBytes   int64
	ttl        time.Duration
	bytesUsed  int64
	order      *list.List
	items      map[string]*list.Element
	principals map[string]principalCacheState
	now        func() time.Time

	enabled                atomic.Bool
	hits                   atomic.Uint64
	misses                 atomic.Uint64
	evictions              atomic.Uint64
	ttlExpirations         atomic.Uint64
	invalidations          atomic.Uint64
	corruptions            atomic.Uint64
	oversizedRejects       atomic.Uint64
	staleGenerationRejects atomic.Uint64
	bypasses               atomic.Uint64
}

func NewBoundedCache(maxEntries int, maxBytes int64, ttl time.Duration) *BoundedCache {
	if maxEntries <= 0 {
		maxEntries = defaultCacheMaxEntries
	}
	if maxBytes <= 0 {
		maxBytes = defaultCacheMaxBytes
	}
	if ttl <= 0 {
		ttl = defaultCacheTTL
	}
	c := &BoundedCache{
		maxEntries: maxEntries,
		maxBytes:   maxBytes,
		ttl:        ttl,
		order:      list.New(),
		items:      make(map[string]*list.Element, maxEntries),
		principals: make(map[string]principalCacheState),
		now:        func() time.Time { return time.Now().UTC() },
	}
	c.enabled.Store(true)
	return c
}

// scopedCacheKey uses length-prefixed encoding so arbitrary bytes (including NUL
// delimiters) inside principalID, repoID, or key can never collide across scopes.
func scopedCacheKey(principalID, repoID, key string) string {
	return strconv.Itoa(len(principalID)) + ":" + principalID + "|" +
		strconv.Itoa(len(repoID)) + ":" + repoID + "|" +
		strconv.Itoa(len(key)) + ":" + key
}

// SetEnabled toggles cache availability. Disabling the cache degrades every read
// cleanly to a miss/bypass so callers recompute from authoritative stores.
func (c *BoundedCache) SetEnabled(enabled bool) {
	if c == nil {
		return
	}
	c.enabled.Store(enabled)
}

// Enabled reports whether the in-process cache is currently accepting hits/writes.
func (c *BoundedCache) Enabled() bool {
	return c != nil && c.enabled.Load()
}

// PrincipalGeneration returns the monotonic invalidation/revocation generation
// for principalID, used with PutIfGeneration to prevent in-flight race repopulation.
func (c *BoundedCache) PrincipalGeneration(principalID string) uint64 {
	if c == nil || principalID == "" {
		return 0
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.principals[principalID].generation
}

// IsPrincipalRevoked reports whether principalID is currently revoked in this cache.
func (c *BoundedCache) IsPrincipalRevoked(principalID string) bool {
	if c == nil || principalID == "" {
		return false
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.principals[principalID].revoked
}

func (c *BoundedCache) Get(principalID, repoID, key string) ([]byte, bool) {
	if c == nil {
		return nil, false
	}
	if !c.enabled.Load() {
		c.bypasses.Add(1)
		c.misses.Add(1)
		return nil, false
	}
	if principalID == "" || key == "" {
		c.misses.Add(1)
		return nil, false
	}

	sk := scopedCacheKey(principalID, repoID, key)
	c.mu.Lock()
	defer c.mu.Unlock()

	if c.principals[principalID].revoked {
		c.misses.Add(1)
		return nil, false
	}
	elem, ok := c.items[sk]
	if !ok {
		c.misses.Add(1)
		return nil, false
	}
	ent := elem.Value.(*cacheEntry)
	if ent.principalID != principalID || ent.repoID != repoID {
		c.removeElementLocked(elem)
		c.corruptions.Add(1)
		c.misses.Add(1)
		return nil, false
	}
	if c.now().After(ent.expiresAt) {
		c.removeElementLocked(elem)
		c.ttlExpirations.Add(1)
		c.misses.Add(1)
		return nil, false
	}
	if sha256.Sum256(ent.value) != ent.digest {
		c.removeElementLocked(elem)
		c.corruptions.Add(1)
		c.misses.Add(1)
		return nil, false
	}
	c.order.MoveToFront(elem)
	c.hits.Add(1)
	cp := make([]byte, len(ent.value))
	copy(cp, ent.value)
	return cp, true
}

func (c *BoundedCache) Put(principalID, repoID, key string, val []byte) bool {
	if c == nil {
		return false
	}
	if !c.enabled.Load() {
		c.bypasses.Add(1)
		return false
	}
	if principalID == "" || key == "" {
		return false
	}
	if int64(len(val)) > c.maxBytes {
		c.oversizedRejects.Add(1)
		return false
	}

	sk := scopedCacheKey(principalID, repoID, key)
	cp := make([]byte, len(val))
	copy(cp, val)
	digest := sha256.Sum256(cp)

	c.mu.Lock()
	defer c.mu.Unlock()

	if c.principals[principalID].revoked {
		c.staleGenerationRejects.Add(1)
		return false
	}
	return c.putLocked(sk, principalID, repoID, cp, digest)
}

// PutIfGeneration stores val only if principalID is not revoked and its
// invalidation generation still equals expectedGen, closing in-flight revocation
// repopulation races (#126).
func (c *BoundedCache) PutIfGeneration(principalID, repoID, key string, expectedGen uint64, val []byte) bool {
	if c == nil {
		return false
	}
	if !c.enabled.Load() {
		c.bypasses.Add(1)
		return false
	}
	if principalID == "" || key == "" {
		return false
	}
	if int64(len(val)) > c.maxBytes {
		c.oversizedRejects.Add(1)
		return false
	}

	sk := scopedCacheKey(principalID, repoID, key)
	cp := make([]byte, len(val))
	copy(cp, val)
	digest := sha256.Sum256(cp)

	c.mu.Lock()
	defer c.mu.Unlock()

	st := c.principals[principalID]
	if st.revoked || st.generation != expectedGen {
		c.staleGenerationRejects.Add(1)
		return false
	}
	return c.putLocked(sk, principalID, repoID, cp, digest)
}

func (c *BoundedCache) putLocked(sk, principalID, repoID string, cp []byte, digest [32]byte) bool {
	now := c.now()
	if existing, ok := c.items[sk]; ok {
		c.removeElementLocked(existing)
	}
	for (len(c.items) >= c.maxEntries || c.bytesUsed+int64(len(cp)) > c.maxBytes) && c.order.Len() > 0 {
		back := c.order.Back()
		ent := back.Value.(*cacheEntry)
		expired := now.After(ent.expiresAt)
		c.removeElementLocked(back)
		if expired {
			c.ttlExpirations.Add(1)
		} else {
			c.evictions.Add(1)
		}
	}

	ent := &cacheEntry{
		key:         sk,
		principalID: principalID,
		repoID:      repoID,
		value:       cp,
		digest:      digest,
		expiresAt:   now.Add(c.ttl),
	}
	elem := c.order.PushFront(ent)
	c.items[sk] = elem
	c.bytesUsed += int64(len(cp))
	return true
}

// GetOrCompute implements cache-aside read with automatic cold-start fallback to
// the authoritative store when the cache is nil, disabled, flushed, expired, or
// corrupted. Cache outage or corruption never blocks correctness (#126).
func (c *BoundedCache) GetOrCompute(principalID, repoID, key string, compute func() ([]byte, error)) ([]byte, bool, error) {
	if compute == nil {
		return nil, false, ErrAuthoritativeFetcherRequired
	}
	if c != nil {
		if hit, ok := c.Get(principalID, repoID, key); ok {
			return hit, true, nil
		}
	}
	gen := c.PrincipalGeneration(principalID)
	val, err := compute()
	if err != nil {
		return nil, false, err
	}
	if c != nil {
		_ = c.PutIfGeneration(principalID, repoID, key, gen, val)
	}
	cp := make([]byte, len(val))
	copy(cp, val)
	return cp, false, nil
}

// PruneExpired removes all expired entries and returns the number evicted.
func (c *BoundedCache) PruneExpired() int {
	if c == nil {
		return 0
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	now := c.now()
	removed := 0
	for elem := c.order.Front(); elem != nil; {
		next := elem.Next()
		ent := elem.Value.(*cacheEntry)
		if now.After(ent.expiresAt) {
			c.removeElementLocked(elem)
			removed++
		}
		elem = next
	}
	if removed > 0 {
		c.ttlExpirations.Add(uint64(removed))
	}
	return removed
}

// InvalidatePrincipal removes all entries scoped to principalID and advances
// its invalidation generation so stale in-flight writes cannot repopulate cache.
func (c *BoundedCache) InvalidatePrincipal(principalID string) int {
	if c == nil || principalID == "" {
		return 0
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	st := c.principals[principalID]
	st.generation++
	c.principals[principalID] = st

	removed := 0
	for elem := c.order.Front(); elem != nil; {
		next := elem.Next()
		ent := elem.Value.(*cacheEntry)
		if ent.principalID == principalID {
			c.removeElementLocked(elem)
			removed++
		}
		elem = next
	}
	c.invalidations.Add(uint64(removed))
	return removed
}

// RevokePrincipal immediately evicts all entries for principalID, advances its
// generation, and blocks further cached hits/writes until RestorePrincipal is called.
func (c *BoundedCache) RevokePrincipal(principalID string) int {
	if c == nil || principalID == "" {
		return 0
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	st := c.principals[principalID]
	st.generation++
	st.revoked = true
	c.principals[principalID] = st

	removed := 0
	for elem := c.order.Front(); elem != nil; {
		next := elem.Next()
		ent := elem.Value.(*cacheEntry)
		if ent.principalID == principalID {
			c.removeElementLocked(elem)
			removed++
		}
		elem = next
	}
	c.invalidations.Add(uint64(removed))
	return removed
}

// RestorePrincipal clears the revoked flag for principalID and advances its
// generation so only freshly computed post-restore values can populate the cache.
func (c *BoundedCache) RestorePrincipal(principalID string) {
	if c == nil || principalID == "" {
		return
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	st := c.principals[principalID]
	st.generation++
	st.revoked = false
	c.principals[principalID] = st
}

func (c *BoundedCache) InvalidateRepo(repoID string) int {
	if c == nil {
		return 0
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	removed := 0
	for elem := c.order.Front(); elem != nil; {
		next := elem.Next()
		ent := elem.Value.(*cacheEntry)
		if ent.repoID == repoID {
			c.removeElementLocked(elem)
			removed++
		}
		elem = next
	}
	c.invalidations.Add(uint64(removed))
	return removed
}

func (c *BoundedCache) Flush() {
	_, _ = c.Reclaim()
}

// Reclaim flushes all derived cache entries and returns the exact count and
// byte footprint reclaimed (#124/#126).
func (c *BoundedCache) Reclaim() (entries int, bytesFreed int64) {
	if c == nil {
		return 0, 0
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	entries = len(c.items)
	bytesFreed = c.bytesUsed
	c.order.Init()
	c.items = make(map[string]*list.Element, c.maxEntries)
	c.bytesUsed = 0
	// Advance every tracked principal generation so in-flight reads captured before
	// flush cannot repopulate stale snapshots.
	for pid, st := range c.principals {
		st.generation++
		c.principals[pid] = st
	}
	c.invalidations.Add(uint64(entries))
	return entries, bytesFreed
}

func (c *BoundedCache) Stats() CacheStats {
	if c == nil {
		return CacheStats{
			SchemaVersion:                CacheSchemaVersion,
			Backend:                      "disabled",
			Enabled:                      false,
			CacheIsAuthoritative:         false,
			CacheOutageBlocksCorrectness: false,
			NoDuplicatedGovernanceStore:  true,
		}
	}
	c.mu.Lock()
	entries := len(c.items)
	used := c.bytesUsed
	revokedCount := 0
	for _, st := range c.principals {
		if st.revoked {
			revokedCount++
		}
	}
	c.mu.Unlock()
	return CacheStats{
		SchemaVersion:                CacheSchemaVersion,
		Backend:                      "in_process_bounded_lru_ttl",
		Enabled:                      c.enabled.Load(),
		Entries:                      entries,
		MaxEntries:                   c.maxEntries,
		BytesUsed:                    used,
		MaxBytes:                     c.maxBytes,
		TTLSeconds:                   int64(c.ttl / time.Second),
		Hits:                         c.hits.Load(),
		Misses:                       c.misses.Load(),
		Evictions:                    c.evictions.Load(),
		TTLExpirations:               c.ttlExpirations.Load(),
		Invalidations:                c.invalidations.Load(),
		Corruptions:                  c.corruptions.Load(),
		OversizedRejects:             c.oversizedRejects.Load(),
		StaleGenerationRejects:       c.staleGenerationRejects.Load(),
		Bypasses:                     c.bypasses.Load(),
		RevokedPrincipals:            revokedCount,
		CacheIsAuthoritative:         false,
		CacheOutageBlocksCorrectness: false,
		NoDuplicatedGovernanceStore:  true,
	}
}

func (c *BoundedCache) removeElementLocked(elem *list.Element) {
	ent := elem.Value.(*cacheEntry)
	c.order.Remove(elem)
	delete(c.items, ent.key)
	c.bytesUsed -= int64(len(ent.value))
	if c.bytesUsed < 0 {
		c.bytesUsed = 0
	}
}

// corruptEntryForTest mutates stored payload bytes in place without updating the
// stored SHA-256 digest so package tests can verify integrity detection and
// authoritative fallback without leaking test-only APIs publicly.
func (c *BoundedCache) corruptEntryForTest(principalID, repoID, key string) bool {
	sk := scopedCacheKey(principalID, repoID, key)
	c.mu.Lock()
	defer c.mu.Unlock()
	elem, ok := c.items[sk]
	if !ok {
		return false
	}
	ent := elem.Value.(*cacheEntry)
	if len(ent.value) == 0 {
		ent.value = []byte{0xff}
	} else {
		ent.value[0] ^= 0xff
	}
	return true
}

// EphemeralEvent is a non-authoritative transient notification (#126).
// Subscribers must treat it strictly as a hint and reconcile authoritative state
// from SQLite / Decapod / Memoria rather than assuming delivery guarantees.
type EphemeralEvent struct {
	Seq         uint64 `json:"seq"`
	EventID     string `json:"event_id,omitempty"`
	PrincipalID string `json:"principal_id,omitempty"`
	Topic       string `json:"topic"`
	RepoID      string `json:"repo_id"`
	Payload     string `json:"payload"`
	Watermark   string `json:"watermark,omitempty"`
	Version     uint64 `json:"version,omitempty"`
	PublishedAt string `json:"published_at,omitempty"`
}

type eventSubscriber struct {
	id          uint64
	principalID string
	repoID      string
	ch          chan EphemeralEvent
}

// EphemeralEventBus fans out transient notifications with bounded per-subscriber
// queues, bounded subscriber capacity, and bounded stream retention (never
// blocking producers and never substituting for durable Decapod/SQLite state).
type EphemeralEventBus struct {
	mu             sync.Mutex
	seq            uint64
	nextID         uint64
	bufSize        int
	maxSubscribers int
	maxRetained    int
	flushed        bool
	subs           map[uint64]*eventSubscriber
	retained       []EphemeralEvent

	enabled             atomic.Bool
	dropped             atomic.Uint64
	rejectedSubscribers atomic.Uint64
	retentionEvictions  atomic.Uint64
	outageDrops         atomic.Uint64
}

func NewEphemeralEventBus(bufSize int) *EphemeralEventBus {
	return NewEphemeralEventBusWithLimits(bufSize, defaultMaxEventSubscribers, defaultMaxRetainedEvents)
}

func NewEphemeralEventBusWithLimits(bufSize, maxSubscribers, maxRetained int) *EphemeralEventBus {
	if bufSize <= 0 {
		bufSize = defaultEventBusBuffer
	}
	if maxSubscribers <= 0 {
		maxSubscribers = defaultMaxEventSubscribers
	}
	if maxRetained <= 0 {
		maxRetained = defaultMaxRetainedEvents
	}
	b := &EphemeralEventBus{
		bufSize:        bufSize,
		maxSubscribers: maxSubscribers,
		maxRetained:    maxRetained,
		subs:           make(map[uint64]*eventSubscriber),
		retained:       make([]EphemeralEvent, 0, min(maxRetained, 64)),
	}
	b.enabled.Store(true)
	return b
}

// SetEnabled toggles transient notification fan-out. Disabling simulates a bus
// outage; publishers never block and catch-up queries explicitly require
// authoritative resync.
func (b *EphemeralEventBus) SetEnabled(enabled bool) {
	if b == nil {
		return
	}
	b.enabled.Store(enabled)
}

func (b *EphemeralEventBus) Enabled() bool {
	return b != nil && b.enabled.Load()
}

func (b *EphemeralEventBus) Subscribe() (uint64, <-chan EphemeralEvent) {
	id, ch, ok := b.SubscribeScoped("", "")
	if !ok {
		closed := make(chan EphemeralEvent)
		close(closed)
		return 0, closed
	}
	return id, ch
}

// SubscribeScoped registers a bounded subscriber optionally restricted to a
// specific principalID and/or repoID. Fails closed with ok=false when the
// subscriber ceiling is reached so bursts cannot exhaust goroutines or memory.
func (b *EphemeralEventBus) SubscribeScoped(principalID, repoID string) (uint64, <-chan EphemeralEvent, bool) {
	if b == nil {
		return 0, nil, false
	}
	b.mu.Lock()
	defer b.mu.Unlock()
	if len(b.subs) >= b.maxSubscribers {
		b.rejectedSubscribers.Add(1)
		return 0, nil, false
	}
	b.nextID++
	id := b.nextID
	ch := make(chan EphemeralEvent, b.bufSize)
	b.subs[id] = &eventSubscriber{
		id:          id,
		principalID: principalID,
		repoID:      repoID,
		ch:          ch,
	}
	return id, ch, true
}

func (b *EphemeralEventBus) Unsubscribe(id uint64) {
	if b == nil || id == 0 {
		return
	}
	b.mu.Lock()
	defer b.mu.Unlock()
	if sub, ok := b.subs[id]; ok {
		delete(b.subs, id)
		close(sub.ch)
	}
}

func (b *EphemeralEventBus) Publish(topic, repoID, payload string) uint64 {
	return b.PublishEvent(EphemeralEvent{
		Topic:   topic,
		RepoID:  repoID,
		Payload: payload,
	})
}

func (b *EphemeralEventBus) PublishScoped(principalID, topic, repoID, payload string, version uint64, watermark string) uint64 {
	return b.PublishEvent(EphemeralEvent{
		PrincipalID: principalID,
		Topic:       topic,
		RepoID:      repoID,
		Payload:     payload,
		Version:     version,
		Watermark:   watermark,
	})
}

func (b *EphemeralEventBus) PublishEvent(ev EphemeralEvent) uint64 {
	if b == nil {
		return 0
	}
	if !b.enabled.Load() {
		b.outageDrops.Add(1)
		return 0
	}
	b.mu.Lock()
	b.seq++
	ev.Seq = b.seq
	if ev.PublishedAt == "" {
		ev.PublishedAt = time.Now().UTC().Format(time.RFC3339Nano)
	}

	// Enforce strict bounded stream retention.
	if len(b.retained) >= b.maxRetained {
		copy(b.retained, b.retained[1:])
		b.retained[len(b.retained)-1] = ev
		b.retentionEvictions.Add(1)
	} else {
		b.retained = append(b.retained, ev)
	}

	for _, sub := range b.subs {
		// Enforce principal boundary: principal-scoped events NEVER fan out to
		// other principals or unscoped subscribers.
		if ev.PrincipalID != "" && sub.principalID != ev.PrincipalID {
			continue
		}
		if sub.repoID != "" && ev.RepoID != "" && sub.repoID != ev.RepoID {
			continue
		}
		select {
		case sub.ch <- ev:
		default:
			evictedOld := false
			select {
			case <-sub.ch:
				evictedOld = true
			default:
			}
			select {
			case sub.ch <- ev:
				if evictedOld {
					b.dropped.Add(1)
				}
			default:
				b.dropped.Add(1)
			}
		}
	}
	seq := b.seq
	b.mu.Unlock()
	return seq
}

// EventsSince returns bounded retained transient events strictly after afterSeq
// visible to principalID. When retention overflow, flush, cold restart, or bus
// outage means events may have been lost, resyncRequired is true so callers
// reconcile against authoritative SQLite/Decapod state.
func (b *EphemeralEventBus) EventsSince(principalID string, afterSeq uint64) (events []EphemeralEvent, resyncRequired bool) {
	if b == nil || !b.enabled.Load() {
		return nil, true
	}
	b.mu.Lock()
	defer b.mu.Unlock()

	if afterSeq > b.seq {
		// Cold restart / sequence epoch reset.
		return nil, true
	}
	if afterSeq == b.seq {
		return nil, false
	}
	if len(b.retained) == 0 {
		return nil, true
	}
	if b.flushed && afterSeq < b.retained[0].Seq {
		resyncRequired = true
	}
	if afterSeq+1 < b.retained[0].Seq {
		resyncRequired = true
	}

	out := make([]EphemeralEvent, 0, len(b.retained))
	for _, ev := range b.retained {
		if ev.Seq <= afterSeq {
			continue
		}
		if ev.PrincipalID != "" && ev.PrincipalID != principalID {
			continue
		}
		out = append(out, ev)
	}
	return out, resyncRequired
}

// InvalidatePrincipal purges retained events belonging to principalID and
// closes/unsubscribes any active subscribers bound to that principal.
func (b *EphemeralEventBus) InvalidatePrincipal(principalID string) (purgedEvents int, closedSubs int) {
	if b == nil || principalID == "" {
		return 0, 0
	}
	b.mu.Lock()
	defer b.mu.Unlock()

	kept := b.retained[:0]
	for _, ev := range b.retained {
		if ev.PrincipalID == principalID {
			purgedEvents++
			continue
		}
		kept = append(kept, ev)
	}
	b.retained = kept

	for id, sub := range b.subs {
		if sub.principalID == principalID {
			delete(b.subs, id)
			close(sub.ch)
			closedSubs++
		}
	}
	return purgedEvents, closedSubs
}

// Flush clears retained transient notifications so subsequent reconnects must
// resync from authoritative stores.
func (b *EphemeralEventBus) Flush() int {
	if b == nil {
		return 0
	}
	b.mu.Lock()
	defer b.mu.Unlock()
	cleared := len(b.retained)
	b.retained = b.retained[:0]
	b.flushed = true
	return cleared
}

func (b *EphemeralEventBus) DroppedCount() uint64 {
	if b == nil {
		return 0
	}
	return b.dropped.Load()
}

// EventBusStats reports truthful measured queue depth, stream retention, and
// non-authority invariants (#124/#126).
type EventBusStats struct {
	SchemaVersion           string `json:"schema_version"`
	Enabled                 bool   `json:"enabled"`
	Subscribers             int    `json:"subscribers"`
	MaxSubscribers          int    `json:"max_subscribers"`
	RejectedSubscribers     uint64 `json:"rejected_subscribers"`
	BufferCapacity          int    `json:"buffer_capacity"`
	TotalQueued             int    `json:"total_queued"`
	MaxSubscriberQueueDepth int    `json:"max_subscriber_queue_depth"`
	Retained                int    `json:"retained"`
	MaxRetained             int    `json:"max_retained"`
	RetentionEvictions      uint64 `json:"retention_evictions"`
	Published               uint64 `json:"published"`
	Dropped                 uint64 `json:"dropped"`
	OutageDrops             uint64 `json:"outage_drops"`
	EventsAreAuthoritative  bool   `json:"events_are_authoritative"`
	DeliveryGuaranteed      bool   `json:"delivery_guaranteed"`
	OutageBlocksCorrectness bool   `json:"outage_blocks_correctness"`
}

func (b *EphemeralEventBus) Stats() EventBusStats {
	if b == nil {
		return EventBusStats{
			SchemaVersion:           EventBusSchemaVersion,
			Enabled:                 false,
			EventsAreAuthoritative:  false,
			DeliveryGuaranteed:      false,
			OutageBlocksCorrectness: false,
		}
	}
	b.mu.Lock()
	subs := len(b.subs)
	maxSubs := b.maxSubscribers
	capPerSub := b.bufSize
	retained := len(b.retained)
	maxRetained := b.maxRetained
	totalQueued := 0
	maxDepth := 0
	for _, sub := range b.subs {
		depth := len(sub.ch)
		totalQueued += depth
		if depth > maxDepth {
			maxDepth = depth
		}
	}
	pub := b.seq
	b.mu.Unlock()
	return EventBusStats{
		SchemaVersion:           EventBusSchemaVersion,
		Enabled:                 b.enabled.Load(),
		Subscribers:             subs,
		MaxSubscribers:          maxSubs,
		RejectedSubscribers:     b.rejectedSubscribers.Load(),
		BufferCapacity:          capPerSub,
		TotalQueued:             totalQueued,
		MaxSubscriberQueueDepth: maxDepth,
		Retained:                retained,
		MaxRetained:             maxRetained,
		RetentionEvictions:      b.retentionEvictions.Load(),
		Published:               pub,
		Dropped:                 b.dropped.Load(),
		OutageDrops:             b.outageDrops.Load(),
		EventsAreAuthoritative:  false,
		DeliveryGuaranteed:      false,
		OutageBlocksCorrectness: false,
	}
}

// AuthoritativeStateSnapshot represents durable state read directly from
// authoritative SQLite / Decapod / Memoria storage rather than a transient hint.
type AuthoritativeStateSnapshot struct {
	RepoID    string `json:"repo_id"`
	Version   uint64 `json:"version"`
	Watermark string `json:"watermark"`
	Digest    string `json:"digest"`
	Payload   []byte `json:"payload,omitempty"`
}

// HintReconcileOutcome summarizes how a transient notification was processed.
type HintReconcileOutcome struct {
	Applied                   bool                       `json:"applied"`
	Reason                    string                     `json:"reason"`
	ResyncedFromAuthoritative bool                       `json:"resynced_from_authoritative"`
	Current                   AuthoritativeStateSnapshot `json:"current"`
}

// HintReconcilerStats exposes truthful monotonic reconciliation counters (#126).
type HintReconcilerStats struct {
	SchemaVersion           string `json:"schema_version"`
	AppliedHints            uint64 `json:"applied_hints"`
	DroppedDuplicates       uint64 `json:"dropped_duplicates"`
	RejectedOutOfOrder      uint64 `json:"rejected_out_of_order"`
	AuthoritativeResyncs    uint64 `json:"authoritative_resyncs"`
	OutageFallbacks         uint64 `json:"outage_fallbacks"`
	PrincipalRejects        uint64 `json:"principal_rejects"`
	HintsAreAuthoritative   bool   `json:"hints_are_authoritative"`
	OutageBlocksCorrectness bool   `json:"outage_blocks_correctness"`
}

type seenEventRing struct {
	max   int
	order []string
	set   map[string]struct{}
}

func newSeenEventRing(max int) *seenEventRing {
	if max <= 0 {
		max = defaultMaxSeenEventIDs
	}
	return &seenEventRing{
		max:   max,
		order: make([]string, 0, min(max, 64)),
		set:   make(map[string]struct{}, min(max, 64)),
	}
}

func (r *seenEventRing) contains(id string) bool {
	_, ok := r.set[id]
	return ok
}

func (r *seenEventRing) add(id string) {
	if id == "" {
		return
	}
	if _, exists := r.set[id]; exists {
		return
	}
	if len(r.order) >= r.max {
		oldest := r.order[0]
		delete(r.set, oldest)
		copy(r.order, r.order[1:])
		r.order[len(r.order)-1] = id
	} else {
		r.order = append(r.order, id)
	}
	r.set[id] = struct{}{}
}

// TransientHintReconciler reconciles unreliable ephemeral notifications (which
// may be dropped, duplicated, or out of order) against an authoritative backing
// store. Transient hints NEVER mutate state directly; they only trigger bounded
// monotonic reconciliation from the authoritative reader (#126).
type TransientHintReconciler struct {
	mu                 sync.Mutex
	principalID        string
	fetchAuthoritative func(repoID string) (AuthoritativeStateSnapshot, error)
	observed           map[string]AuthoritativeStateSnapshot
	lastSeq            map[string]uint64
	seenIDs            map[string]*seenEventRing

	appliedHints         atomic.Uint64
	droppedDuplicates    atomic.Uint64
	rejectedOutOfOrder   atomic.Uint64
	authoritativeResyncs atomic.Uint64
	outageFallbacks      atomic.Uint64
	principalRejects     atomic.Uint64
}

func NewTransientHintReconciler(principalID string, fetchAuthoritative func(repoID string) (AuthoritativeStateSnapshot, error)) *TransientHintReconciler {
	return &TransientHintReconciler{
		principalID:        principalID,
		fetchAuthoritative: fetchAuthoritative,
		observed:           make(map[string]AuthoritativeStateSnapshot),
		lastSeq:            make(map[string]uint64),
		seenIDs:            make(map[string]*seenEventRing),
	}
}

// HandleHint evaluates a transient EphemeralEvent without trusting its payload
// as authoritative truth. Duplicate or out-of-order hints are rejected without
// regressing state; newer versions or detected sequence gaps trigger an
// authoritative read and monotonic convergence.
func (r *TransientHintReconciler) HandleHint(ev EphemeralEvent) (HintReconcileOutcome, error) {
	if r == nil || r.fetchAuthoritative == nil {
		return HintReconcileOutcome{}, ErrAuthoritativeFetcherRequired
	}
	if ev.PrincipalID != "" && ev.PrincipalID != r.principalID {
		r.principalRejects.Add(1)
		return HintReconcileOutcome{Applied: false, Reason: "principal_mismatch"}, nil
	}
	repoID := ev.RepoID
	if repoID == "" {
		repoID = "default"
	}

	r.mu.Lock()
	cur, hasCur := r.observed[repoID]
	ring := r.seenIDs[repoID]
	if ring == nil {
		ring = newSeenEventRing(defaultMaxSeenEventIDs)
		r.seenIDs[repoID] = ring
	}
	if ev.EventID != "" && ring.contains(ev.EventID) {
		r.mu.Unlock()
		r.droppedDuplicates.Add(1)
		return HintReconcileOutcome{Applied: false, Reason: "duplicate_event_id", Current: cloneSnapshot(cur)}, nil
	}
	prevSeq := r.lastSeq[repoID]
	seqGap := prevSeq > 0 && ev.Seq > 0 && ev.Seq > prevSeq+1

	if hasCur && ev.Version > 0 {
		if ev.Version < cur.Version {
			if ev.EventID != "" {
				ring.add(ev.EventID)
			}
			r.mu.Unlock()
			r.rejectedOutOfOrder.Add(1)
			return HintReconcileOutcome{Applied: false, Reason: "stale_out_of_order", Current: cloneSnapshot(cur)}, nil
		}
		if ev.Version == cur.Version && !seqGap {
			if ev.EventID != "" {
				ring.add(ev.EventID)
			}
			r.mu.Unlock()
			r.droppedDuplicates.Add(1)
			return HintReconcileOutcome{Applied: false, Reason: "duplicate_version", Current: cloneSnapshot(cur)}, nil
		}
	}
	if ev.EventID != "" {
		ring.add(ev.EventID)
	}
	if ev.Seq > prevSeq {
		r.lastSeq[repoID] = ev.Seq
	}
	r.mu.Unlock()

	auth, err := r.fetchAuthoritative(repoID)
	if err != nil {
		return HintReconcileOutcome{Applied: false, Reason: "authoritative_fetch_error", Current: cloneSnapshot(cur)}, err
	}
	r.authoritativeResyncs.Add(1)

	r.mu.Lock()
	defer r.mu.Unlock()
	latest, exists := r.observed[repoID]
	if exists && auth.Version < latest.Version {
		r.rejectedOutOfOrder.Add(1)
		return HintReconcileOutcome{
			Applied:                   false,
			Reason:                    "authoritative_older_than_observed",
			ResyncedFromAuthoritative: true,
			Current:                   cloneSnapshot(latest),
		}, nil
	}
	r.observed[repoID] = cloneSnapshot(auth)
	r.appliedHints.Add(1)
	reason := "converged_from_authoritative"
	if seqGap {
		reason = "gap_resynced_from_authoritative"
	}
	return HintReconcileOutcome{
		Applied:                   true,
		Reason:                    reason,
		ResyncedFromAuthoritative: true,
		Current:                   cloneSnapshot(auth),
	}, nil
}

// ResyncAuthoritative reconciles directly against the authoritative backing
// store after cold restart, cache flush, bus outage, or retention overflow.
func (r *TransientHintReconciler) ResyncAuthoritative(repoID, reason string) (AuthoritativeStateSnapshot, error) {
	if r == nil || r.fetchAuthoritative == nil {
		return AuthoritativeStateSnapshot{}, ErrAuthoritativeFetcherRequired
	}
	if repoID == "" {
		repoID = "default"
	}
	auth, err := r.fetchAuthoritative(repoID)
	if err != nil {
		return AuthoritativeStateSnapshot{}, err
	}
	r.authoritativeResyncs.Add(1)
	if reason == "cache_outage" || reason == "bus_outage" || reason == "cold_restart" || reason == "cache_flush" || reason == "retention_overflow" {
		r.outageFallbacks.Add(1)
	}

	r.mu.Lock()
	defer r.mu.Unlock()
	if cur, ok := r.observed[repoID]; ok && auth.Version < cur.Version {
		r.rejectedOutOfOrder.Add(1)
		return cloneSnapshot(cur), nil
	}
	r.observed[repoID] = cloneSnapshot(auth)
	return cloneSnapshot(auth), nil
}

func (r *TransientHintReconciler) Current(repoID string) (AuthoritativeStateSnapshot, bool) {
	if r == nil {
		return AuthoritativeStateSnapshot{}, false
	}
	if repoID == "" {
		repoID = "default"
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	cur, ok := r.observed[repoID]
	if !ok {
		return AuthoritativeStateSnapshot{}, false
	}
	return cloneSnapshot(cur), true
}

func (r *TransientHintReconciler) Stats() HintReconcilerStats {
	if r == nil {
		return HintReconcilerStats{
			SchemaVersion:           HintReconcilerSchemaVersion,
			HintsAreAuthoritative:   false,
			OutageBlocksCorrectness: false,
		}
	}
	return HintReconcilerStats{
		SchemaVersion:           HintReconcilerSchemaVersion,
		AppliedHints:            r.appliedHints.Load(),
		DroppedDuplicates:       r.droppedDuplicates.Load(),
		RejectedOutOfOrder:      r.rejectedOutOfOrder.Load(),
		AuthoritativeResyncs:    r.authoritativeResyncs.Load(),
		OutageFallbacks:         r.outageFallbacks.Load(),
		PrincipalRejects:        r.principalRejects.Load(),
		HintsAreAuthoritative:   false,
		OutageBlocksCorrectness: false,
	}
}

func cloneSnapshot(in AuthoritativeStateSnapshot) AuthoritativeStateSnapshot {
	out := in
	if len(in.Payload) > 0 {
		out.Payload = make([]byte, len(in.Payload))
		copy(out.Payload, in.Payload)
	}
	return out
}
