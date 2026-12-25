package workstation

import (
	"container/list"
	"sync"
	"sync/atomic"
	"time"
)

const (
	CacheSchemaVersion    = "darkmatter.bounded_cache.v1"
	EventBusSchemaVersion = "darkmatter.ephemeral_event_bus.v1"
)

// CacheStats reports bounded in-process cache behavior (#126).
type CacheStats struct {
	SchemaVersion string `json:"schema_version"`
	Backend       string `json:"backend"`
	Entries       int    `json:"entries"`
	MaxEntries    int    `json:"max_entries"`
	BytesUsed     int64  `json:"bytes_used"`
	MaxBytes      int64  `json:"max_bytes"`
	Hits          uint64 `json:"hits"`
	Misses        uint64 `json:"misses"`
	Evictions     uint64 `json:"evictions"`
	Invalidations uint64 `json:"invalidations"`
}

type cacheEntry struct {
	key         string
	principalID string
	repoID      string
	value       []byte
	expiresAt   time.Time
}

// BoundedCache is a principal- and repository-scoped, bounded-memory LRU+TTL
// in-process cache (#126). Cache hints NEVER confer governance authority and
// cache flush/outage never impairs correctness.
type BoundedCache struct {
	mu         sync.Mutex
	maxEntries int
	maxBytes   int64
	ttl        time.Duration
	bytesUsed  int64
	order      *list.List
	items      map[string]*list.Element
	now        func() time.Time

	hits          atomic.Uint64
	misses        atomic.Uint64
	evictions     atomic.Uint64
	invalidations atomic.Uint64
}

func NewBoundedCache(maxEntries int, maxBytes int64, ttl time.Duration) *BoundedCache {
	if maxEntries <= 0 {
		maxEntries = 128
	}
	if maxBytes <= 0 {
		maxBytes = 8 * 1024 * 1024
	}
	if ttl <= 0 {
		ttl = 30 * time.Second
	}
	return &BoundedCache{
		maxEntries: maxEntries,
		maxBytes:   maxBytes,
		ttl:        ttl,
		order:      list.New(),
		items:      make(map[string]*list.Element, maxEntries),
		now:        func() time.Time { return time.Now().UTC() },
	}
}

func scopedCacheKey(principalID, repoID, key string) string {
	return principalID + "\x00" + repoID + "\x00" + key
}

func (c *BoundedCache) Get(principalID, repoID, key string) ([]byte, bool) {
	sk := scopedCacheKey(principalID, repoID, key)
	c.mu.Lock()
	defer c.mu.Unlock()

	elem, ok := c.items[sk]
	if !ok {
		c.misses.Add(1)
		return nil, false
	}
	ent := elem.Value.(*cacheEntry)
	if c.now().After(ent.expiresAt) {
		c.removeElementLocked(elem)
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
	if int64(len(val)) > c.maxBytes {
		return false
	}
	sk := scopedCacheKey(principalID, repoID, key)
	cp := make([]byte, len(val))
	copy(cp, val)

	c.mu.Lock()
	defer c.mu.Unlock()

	if existing, ok := c.items[sk]; ok {
		c.removeElementLocked(existing)
	}
	for (len(c.items) >= c.maxEntries || c.bytesUsed+int64(len(cp)) > c.maxBytes) && c.order.Len() > 0 {
		c.removeElementLocked(c.order.Back())
		c.evictions.Add(1)
	}

	ent := &cacheEntry{
		key:         sk,
		principalID: principalID,
		repoID:      repoID,
		value:       cp,
		expiresAt:   c.now().Add(c.ttl),
	}
	elem := c.order.PushFront(ent)
	c.items[sk] = elem
	c.bytesUsed += int64(len(cp))
	return true
}

func (c *BoundedCache) InvalidatePrincipal(principalID string) int {
	c.mu.Lock()
	defer c.mu.Unlock()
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

func (c *BoundedCache) InvalidateRepo(repoID string) int {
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
// byte footprint reclaimed (#124).
func (c *BoundedCache) Reclaim() (entries int, bytesFreed int64) {
	c.mu.Lock()
	defer c.mu.Unlock()
	entries = len(c.items)
	bytesFreed = c.bytesUsed
	c.order.Init()
	c.items = make(map[string]*list.Element, c.maxEntries)
	c.bytesUsed = 0
	c.invalidations.Add(uint64(entries))
	return entries, bytesFreed
}

func (c *BoundedCache) Stats() CacheStats {
	c.mu.Lock()
	entries := len(c.items)
	used := c.bytesUsed
	c.mu.Unlock()
	return CacheStats{
		SchemaVersion: CacheSchemaVersion,
		Backend:       "in_process_bounded_lru_ttl",
		Entries:       entries,
		MaxEntries:    c.maxEntries,
		BytesUsed:     used,
		MaxBytes:      c.maxBytes,
		Hits:          c.hits.Load(),
		Misses:        c.misses.Load(),
		Evictions:     c.evictions.Load(),
		Invalidations: c.invalidations.Load(),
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

// EphemeralEvent is a non-authoritative transient notification (#126).
type EphemeralEvent struct {
	Seq     uint64 `json:"seq"`
	Topic   string `json:"topic"`
	RepoID  string `json:"repo_id"`
	Payload string `json:"payload"`
}

// EphemeralEventBus fans out transient notifications with bounded per-subscriber queues
// (never blocking producers and never substituting for durable Decapod/SQLite state).
type EphemeralEventBus struct {
	mu      sync.Mutex
	seq     uint64
	nextID  uint64
	bufSize int
	subs    map[uint64]chan EphemeralEvent
	dropped atomic.Uint64
}

func NewEphemeralEventBus(bufSize int) *EphemeralEventBus {
	if bufSize <= 0 {
		bufSize = 64
	}
	return &EphemeralEventBus{
		bufSize: bufSize,
		subs:    make(map[uint64]chan EphemeralEvent),
	}
}

func (b *EphemeralEventBus) Subscribe() (uint64, <-chan EphemeralEvent) {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.nextID++
	ch := make(chan EphemeralEvent, b.bufSize)
	b.subs[b.nextID] = ch
	return b.nextID, ch
}

func (b *EphemeralEventBus) Unsubscribe(id uint64) {
	b.mu.Lock()
	defer b.mu.Unlock()
	if ch, ok := b.subs[id]; ok {
		delete(b.subs, id)
		close(ch)
	}
}

func (b *EphemeralEventBus) Publish(topic, repoID, payload string) uint64 {
	b.mu.Lock()
	b.seq++
	ev := EphemeralEvent{Seq: b.seq, Topic: topic, RepoID: repoID, Payload: payload}
	for _, ch := range b.subs {
		select {
		case ch <- ev:
		default:
			select {
			case <-ch:
			default:
			}
			select {
			case ch <- ev:
			default:
			}
			b.dropped.Add(1)
		}
	}
	seq := b.seq
	b.mu.Unlock()
	return seq
}

func (b *EphemeralEventBus) DroppedCount() uint64 {
	return b.dropped.Load()
}

// EventBusStats reports truthful measured queue depth and drop telemetry (#124/#126).
type EventBusStats struct {
	SchemaVersion           string `json:"schema_version"`
	Subscribers             int    `json:"subscribers"`
	BufferCapacity          int    `json:"buffer_capacity"`
	TotalQueued             int    `json:"total_queued"`
	MaxSubscriberQueueDepth int    `json:"max_subscriber_queue_depth"`
	Published               uint64 `json:"published"`
	Dropped                 uint64 `json:"dropped"`
}

func (b *EphemeralEventBus) Stats() EventBusStats {
	if b == nil {
		return EventBusStats{SchemaVersion: EventBusSchemaVersion}
	}
	b.mu.Lock()
	subs := len(b.subs)
	capPerSub := b.bufSize
	totalQueued := 0
	maxDepth := 0
	for _, ch := range b.subs {
		depth := len(ch)
		totalQueued += depth
		if depth > maxDepth {
			maxDepth = depth
		}
	}
	pub := b.seq
	b.mu.Unlock()
	return EventBusStats{
		SchemaVersion:           EventBusSchemaVersion,
		Subscribers:             subs,
		BufferCapacity:          capPerSub,
		TotalQueued:             totalQueued,
		MaxSubscriberQueueDepth: maxDepth,
		Published:               pub,
		Dropped:                 b.dropped.Load(),
	}
}
