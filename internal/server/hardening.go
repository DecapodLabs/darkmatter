package server

import (
	"bytes"
	"compress/gzip"
	"container/list"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"strings"
	"sync"
	"sync/atomic"

	"github.com/DecapodLabs/darkmatter/internal/localgit"
	"github.com/DecapodLabs/darkmatter/internal/manifold"
	"github.com/DecapodLabs/darkmatter/internal/scene"
)

const (
	defaultMaxSSEStreams         = 64
	maxSSECursorBytes            = 128
	maxSceneCacheEntries         = 16
	maxSceneWireCacheBytes       = 16 * 1024 * 1024
	maxGovTrajectoryCacheEntries = 32
	maxSubprocessOutputBytes     = 2 * 1024 * 1024
	sceneWirePayloadVersion      = "scene_wire.v3"
	gzipMinResponseBytes         = 2048
)

func hasUnsafeRequestPath(r *http.Request) bool {
	if r == nil || r.URL == nil {
		return true
	}
	uriPath := r.RequestURI
	if idx := strings.IndexByte(uriPath, '?'); idx >= 0 {
		uriPath = uriPath[:idx]
	}
	candidates := []string{r.URL.Path, r.URL.RawPath, uriPath}
	for _, raw := range candidates {
		if raw == "" {
			continue
		}
		if containsTraversalOrControl(raw) {
			return true
		}

		if decoded, err := url.PathUnescape(raw); err == nil {
			if containsTraversalOrControl(decoded) {
				return true
			}
			if decoded2, err2 := url.PathUnescape(decoded); err2 == nil && containsTraversalOrControl(decoded2) {
				return true
			}
		}
	}
	return false
}

func containsTraversalOrControl(s string) bool {
	lower := strings.ToLower(s)
	if strings.Contains(lower, "..") ||
		strings.Contains(lower, "%2e%2e") ||
		strings.Contains(lower, ".%2e") ||
		strings.Contains(lower, "%2e.") ||
		strings.Contains(lower, "%5c") ||
		strings.Contains(lower, "%00") ||
		strings.ContainsRune(s, '\\') ||
		strings.ContainsRune(s, '\x00') {
		return true
	}
	for i := 0; i < len(s); i++ {
		if s[i] < 0x20 || s[i] == 0x7f {
			return true
		}
	}
	return false
}

func validateSSECursorHeader(raw string) bool {
	if raw == "" {
		return true
	}
	if len(raw) > maxSSECursorBytes {
		return false
	}
	for i := 0; i < len(raw); i++ {
		c := raw[i]
		if c <= 0x20 || c >= 0x7f {
			return false
		}
	}
	return true
}

type sseLimiter struct {
	slots chan struct{}
}

func newSSELimiter(maxStreams int) *sseLimiter {
	if maxStreams <= 0 {
		maxStreams = defaultMaxSSEStreams
	}
	return &sseLimiter{slots: make(chan struct{}, maxStreams)}
}

func (l *sseLimiter) acquire() bool {
	if l == nil {
		return true
	}
	select {
	case l.slots <- struct{}{}:
		return true
	default:
		return false
	}
}

func (l *sseLimiter) release() {
	if l == nil {
		return
	}
	select {
	case <-l.slots:
	default:
	}
}

type sceneReadResult struct {
	repoRoot string
	scene    scene.Scene
	status   int
	errCode  string
	errMsg   string
}

type sceneWireBytes struct {
	rawJSON []byte
	gzJSON  []byte
}

type sceneCacheEntry struct {
	key   string
	scene scene.Scene
}

type sceneWireCacheEntry struct {
	key   string
	wire  sceneWireBytes
	bytes int64
}

type sceneObservationCache struct {
	mu           sync.Mutex
	maxSize      int
	maxWireBytes int64
	diskCache    bool
	order        *list.List
	entries      map[string]*list.Element
	wireOrder    *list.List
	wireCache    map[string]*list.Element
	wireBytes    int64
	readSF       manifold.SingleflightGroup[sceneReadResult]
	wireSF       manifold.SingleflightGroup[sceneWireBytes]

	enabled       atomic.Bool
	hits          atomic.Uint64
	misses        atomic.Uint64
	evictions     atomic.Uint64
	wireHits      atomic.Uint64
	wireMisses    atomic.Uint64
	wireEvictions atomic.Uint64
}

func newSceneObservationCache(maxSize int, enableDiskCache bool) *sceneObservationCache {
	if maxSize <= 0 {
		maxSize = maxSceneCacheEntries
	}
	c := &sceneObservationCache{
		maxSize:      maxSize,
		maxWireBytes: maxSceneWireCacheBytes,
		diskCache:    enableDiskCache,
		order:        list.New(),
		entries:      make(map[string]*list.Element, maxSize),
		wireOrder:    list.New(),
		wireCache:    make(map[string]*list.Element, maxSize),
	}
	c.enabled.Store(true)
	return c
}

func (c *sceneObservationCache) SetEnabled(enabled bool) {
	if c == nil {
		return
	}
	c.enabled.Store(enabled)
}

func (c *sceneObservationCache) Enabled() bool {
	return c != nil && c.enabled.Load()
}

func (c *sceneObservationCache) get(key string) (scene.Scene, bool) {
	if c == nil || key == "" || !c.enabled.Load() {
		if c != nil {
			c.misses.Add(1)
		}
		return scene.Scene{}, false
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	elem, ok := c.entries[key]
	if !ok {
		c.misses.Add(1)
		return scene.Scene{}, false
	}
	c.order.MoveToFront(elem)
	c.hits.Add(1)
	return elem.Value.(*sceneCacheEntry).scene, true
}

func (c *sceneObservationCache) put(key string, sc scene.Scene) {
	if c == nil || key == "" || !c.enabled.Load() || !isCacheableScene(sc) {
		return
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if elem, exists := c.entries[key]; exists {
		elem.Value.(*sceneCacheEntry).scene = sc
		c.order.MoveToFront(elem)
		return
	}
	for len(c.entries) >= c.maxSize && c.order.Len() > 0 {
		back := c.order.Back()
		c.order.Remove(back)
		delete(c.entries, back.Value.(*sceneCacheEntry).key)
		c.evictions.Add(1)
	}
	elem := c.order.PushFront(&sceneCacheEntry{key: key, scene: sc})
	c.entries[key] = elem
}

func (c *sceneObservationCache) getWire(key string) (sceneWireBytes, bool) {
	if c == nil || key == "" || !c.enabled.Load() {
		if c != nil {
			c.wireMisses.Add(1)
		}
		return sceneWireBytes{}, false
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	elem, ok := c.wireCache[key]
	if !ok {
		c.wireMisses.Add(1)
		return sceneWireBytes{}, false
	}
	c.wireOrder.MoveToFront(elem)
	c.wireHits.Add(1)
	return elem.Value.(*sceneWireCacheEntry).wire, true
}

func (c *sceneObservationCache) putWire(key string, w sceneWireBytes) {
	if c == nil || key == "" || !c.enabled.Load() || len(w.rawJSON) == 0 {
		return
	}
	entryBytes := int64(len(w.rawJSON) + len(w.gzJSON))
	if c.maxWireBytes > 0 && entryBytes > c.maxWireBytes {
		return
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if elem, exists := c.wireCache[key]; exists {
		old := elem.Value.(*sceneWireCacheEntry)
		c.wireBytes -= old.bytes
		c.wireOrder.Remove(elem)
		delete(c.wireCache, key)
	}
	for (len(c.wireCache) >= c.maxSize || (c.maxWireBytes > 0 && c.wireBytes+entryBytes > c.maxWireBytes)) && c.wireOrder.Len() > 0 {
		back := c.wireOrder.Back()
		old := back.Value.(*sceneWireCacheEntry)
		c.wireOrder.Remove(back)
		delete(c.wireCache, old.key)
		c.wireBytes -= old.bytes
		if c.wireBytes < 0 {
			c.wireBytes = 0
		}
		c.wireEvictions.Add(1)
	}
	elem := c.wireOrder.PushFront(&sceneWireCacheEntry{key: key, wire: w, bytes: entryBytes})
	c.wireCache[key] = elem
	c.wireBytes += entryBytes
}

func (c *sceneObservationCache) diskEnabled() bool {
	return c != nil && c.enabled.Load() && c.diskCache && manifold.DiskCacheEnabled()
}

type SceneCacheStats struct {
	Enabled                      bool   `json:"enabled"`
	EvictionPolicy               string `json:"eviction_policy"`
	Entries                      int    `json:"entries"`
	MaxEntries                   int    `json:"max_entries"`
	WireEntries                  int    `json:"wire_entries"`
	WireBytes                    int64  `json:"wire_bytes"`
	MaxWireBytes                 int64  `json:"max_wire_bytes"`
	Hits                         uint64 `json:"hits"`
	Misses                       uint64 `json:"misses"`
	Evictions                    uint64 `json:"evictions"`
	WireHits                     uint64 `json:"wire_hits"`
	WireMisses                   uint64 `json:"wire_misses"`
	WireEvictions                uint64 `json:"wire_evictions"`
	CacheIsAuthoritative         bool   `json:"cache_is_authoritative"`
	CacheOutageBlocksCorrectness bool   `json:"cache_outage_blocks_correctness"`
}

func (c *sceneObservationCache) Stats() SceneCacheStats {
	if c == nil {
		return SceneCacheStats{
			Enabled:                      false,
			EvictionPolicy:               "lru",
			CacheIsAuthoritative:         false,
			CacheOutageBlocksCorrectness: false,
		}
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	return SceneCacheStats{
		Enabled:                      c.enabled.Load(),
		EvictionPolicy:               "lru",
		Entries:                      len(c.entries),
		MaxEntries:                   c.maxSize,
		WireEntries:                  len(c.wireCache),
		WireBytes:                    c.wireBytes,
		MaxWireBytes:                 c.maxWireBytes,
		Hits:                         c.hits.Load(),
		Misses:                       c.misses.Load(),
		Evictions:                    c.evictions.Load(),
		WireHits:                     c.wireHits.Load(),
		WireMisses:                   c.wireMisses.Load(),
		WireEvictions:                c.wireEvictions.Load(),
		CacheIsAuthoritative:         false,
		CacheOutageBlocksCorrectness: false,
	}
}

func (c *sceneObservationCache) Flush() (entries int, wireEntries int, wireBytes int64) {
	if c == nil {
		return 0, 0, 0
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	entries = len(c.entries)
	wireEntries = len(c.wireCache)
	wireBytes = c.wireBytes
	c.order.Init()
	c.entries = make(map[string]*list.Element, c.maxSize)
	c.wireOrder.Init()
	c.wireCache = make(map[string]*list.Element, c.maxSize)
	c.wireBytes = 0
	return entries, wireEntries, wireBytes
}

func isCacheableScene(sc scene.Scene) bool {
	if sc.SchemaVersion != scene.SceneSchemaVersion {
		return false
	}
	return sc.Source.Coverage == scene.CoverageObserved || sc.Source.Coverage == scene.CoverageTruncated
}

var gzipWriterPool = sync.Pool{
	New: func() any {
		w, _ := gzip.NewWriterLevel(nil, gzip.BestSpeed)
		return w
	},
}

func acceptsGzip(r *http.Request) bool {
	if r == nil || r.Method == http.MethodHead {
		return false
	}
	ae := strings.ToLower(r.Header.Get("Accept-Encoding"))
	return strings.Contains(ae, "gzip")
}

func compressGzipBytes(raw []byte) []byte {
	if len(raw) < gzipMinResponseBytes {
		return nil
	}
	var buf bytes.Buffer
	gw := gzipWriterPool.Get().(*gzip.Writer)
	gw.Reset(&buf)
	_, err1 := gw.Write(raw)
	err2 := gw.Close()
	gw.Reset(nil)
	gzipWriterPool.Put(gw)
	if err1 != nil || err2 != nil {
		return nil
	}
	return buf.Bytes()
}

func writePreEncodedJSON(w http.ResponseWriter, r *http.Request, status int, rawJSON, gzJSON []byte) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	if r != nil && r.Method == http.MethodHead {
		w.WriteHeader(status)
		return
	}
	if acceptsGzip(r) && len(rawJSON) >= gzipMinResponseBytes {
		if len(gzJSON) == 0 {
			gzJSON = compressGzipBytes(rawJSON)
		}
		if len(gzJSON) > 0 && len(gzJSON) < len(rawJSON) {
			w.Header().Set("Content-Encoding", "gzip")
			w.Header().Add("Vary", "Accept-Encoding")
			w.WriteHeader(status)
			_, _ = w.Write(gzJSON)
			return
		}
	}
	w.WriteHeader(status)
	_, _ = w.Write(rawJSON)
}

func writeJSONForRequest(w http.ResponseWriter, r *http.Request, status int, payload any) {
	if !acceptsGzip(r) {
		writeJSON(w, status, payload)
		return
	}
	raw, err := json.Marshal(payload)
	if err != nil {
		writeJSON(w, status, payload)
		return
	}
	raw = append(raw, '\n')
	writePreEncodedJSON(w, r, status, raw, nil)
}

type govTrajCacheEntry struct {
	key  string
	resp scene.GovernanceTrajectoryResponse
}

type govTrajectoryObservationCache struct {
	mu      sync.Mutex
	maxSize int
	order   *list.List
	entries map[string]*list.Element

	enabled   atomic.Bool
	hits      atomic.Uint64
	misses    atomic.Uint64
	evictions atomic.Uint64
}

func newGovTrajectoryObservationCache(maxSize int) *govTrajectoryObservationCache {
	if maxSize <= 0 {
		maxSize = maxGovTrajectoryCacheEntries
	}
	c := &govTrajectoryObservationCache{
		maxSize: maxSize,
		order:   list.New(),
		entries: make(map[string]*list.Element, maxSize),
	}
	c.enabled.Store(true)
	return c
}

func (c *govTrajectoryObservationCache) SetEnabled(enabled bool) {
	if c == nil {
		return
	}
	c.enabled.Store(enabled)
}

func (c *govTrajectoryObservationCache) Enabled() bool {
	return c != nil && c.enabled.Load()
}

func (c *govTrajectoryObservationCache) get(key string) (scene.GovernanceTrajectoryResponse, bool) {
	if c == nil || key == "" || !c.enabled.Load() {
		if c != nil {
			c.misses.Add(1)
		}
		return scene.GovernanceTrajectoryResponse{}, false
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	elem, ok := c.entries[key]
	if !ok {
		c.misses.Add(1)
		return scene.GovernanceTrajectoryResponse{}, false
	}
	c.order.MoveToFront(elem)
	c.hits.Add(1)
	return elem.Value.(*govTrajCacheEntry).resp, true
}

func (c *govTrajectoryObservationCache) put(key string, resp scene.GovernanceTrajectoryResponse) {
	if c == nil || key == "" || !c.enabled.Load() {
		return
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if elem, exists := c.entries[key]; exists {
		elem.Value.(*govTrajCacheEntry).resp = resp
		c.order.MoveToFront(elem)
		return
	}
	for len(c.entries) >= c.maxSize && c.order.Len() > 0 {
		back := c.order.Back()
		c.order.Remove(back)
		delete(c.entries, back.Value.(*govTrajCacheEntry).key)
		c.evictions.Add(1)
	}
	elem := c.order.PushFront(&govTrajCacheEntry{key: key, resp: resp})
	c.entries[key] = elem
}

type GovTrajectoryCacheStats struct {
	Enabled                      bool   `json:"enabled"`
	EvictionPolicy               string `json:"eviction_policy"`
	Entries                      int    `json:"entries"`
	MaxEntries                   int    `json:"max_entries"`
	Hits                         uint64 `json:"hits"`
	Misses                       uint64 `json:"misses"`
	Evictions                    uint64 `json:"evictions"`
	CacheIsAuthoritative         bool   `json:"cache_is_authoritative"`
	CacheOutageBlocksCorrectness bool   `json:"cache_outage_blocks_correctness"`
}

func (c *govTrajectoryObservationCache) Stats() GovTrajectoryCacheStats {
	if c == nil {
		return GovTrajectoryCacheStats{
			Enabled:                      false,
			EvictionPolicy:               "lru",
			CacheIsAuthoritative:         false,
			CacheOutageBlocksCorrectness: false,
		}
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	return GovTrajectoryCacheStats{
		Enabled:                      c.enabled.Load(),
		EvictionPolicy:               "lru",
		Entries:                      len(c.entries),
		MaxEntries:                   c.maxSize,
		Hits:                         c.hits.Load(),
		Misses:                       c.misses.Load(),
		Evictions:                    c.evictions.Load(),
		CacheIsAuthoritative:         false,
		CacheOutageBlocksCorrectness: false,
	}
}

func (c *govTrajectoryObservationCache) Flush() int {
	if c == nil {
		return 0
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	n := len(c.entries)
	c.order.Init()
	c.entries = make(map[string]*list.Element, c.maxSize)
	return n
}

func buildSceneCacheKey(repoID, repoRoot, watermark, tenant string, limit, eventLimit, offset int, includeSource bool) string {
	branch, headSHA := localgit.ReadHead(repoRoot)
	worktreeFP := computeWorktreeSnapshotFingerprint(repoRoot)
	raw := fmt.Sprintf(
		"repo=%s\x00root=%s\x00schema=%s\x00wm=%s\x00head=%s@%s\x00wt=%s\x00tenant=%s\x00lim=%d\x00evlim=%d\x00off=%d\x00src=%t",
		repoID, repoRoot, scene.SceneSchemaVersion, watermark, branch, headSHA, worktreeFP, tenant, limit, eventLimit, offset, includeSource,
	)
	sum := sha256.Sum256([]byte(raw))
	return hex.EncodeToString(sum[:])
}

func buildGovTrajectoryCacheKey(repoID, repoRoot, watermark, subject string) string {
	branch, headSHA := localgit.ReadHead(repoRoot)
	worktreeFP := computeWorktreeSnapshotFingerprint(repoRoot)
	raw := fmt.Sprintf(
		"repo=%s\x00root=%s\x00schema=%s\x00wm=%s\x00head=%s@%s\x00wt=%s\x00subject=%s",
		repoID, repoRoot, scene.SceneSchemaVersion, watermark, branch, headSHA, worktreeFP, subject,
	)
	sum := sha256.Sum256([]byte(raw))
	return hex.EncodeToString(sum[:])
}

func computeWorktreeSnapshotFingerprint(repoRoot string) string {
	if strings.TrimSpace(repoRoot) == "" {
		return "no-root"
	}
	root, err := os.OpenRoot(repoRoot)
	if err != nil {
		return "unreadable-root"
	}
	defer root.Close()

	var b strings.Builder
	for _, rel := range []string{
		".decapod/governance.json",
		".decapod/data/decapod.db",
		".decapod/data/decapod.db-wal",
		".git/HEAD",
		".git/index",
	} {
		info, err := root.Lstat(rel)
		if err != nil {
			b.WriteString(rel)
			b.WriteString(":missing;")
			continue
		}
		if !info.Mode().IsRegular() {
			b.WriteString(rel)
			b.WriteString(":nonregular;")
			continue
		}
		fmt.Fprintf(&b, "%s:%d:%d;", rel, info.Size(), info.ModTime().UnixNano())
	}
	sum := sha256.Sum256([]byte(b.String()))
	return hex.EncodeToString(sum[:16])
}

func sanitizePortalURL(raw, fallback string) string {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return fallback
	}
	u, err := url.Parse(trimmed)
	if err != nil || !strings.EqualFold(u.Scheme, "https") || u.User != nil {
		return fallback
	}
	host := strings.ToLower(u.Hostname())
	if host == "decapodlabs.ai" ||
		strings.HasSuffix(host, ".decapodlabs.ai") ||
		host == "billing.stripe.com" ||
		host == "checkout.stripe.com" {
		return trimmed
	}
	return fallback
}

type cappedBuffer struct {
	buf bytes.Buffer
	max int
}

func (c *cappedBuffer) Write(p []byte) (int, error) {
	if c.max <= 0 {
		return len(p), nil
	}
	remaining := c.max - c.buf.Len()
	if remaining > 0 {
		if len(p) > remaining {
			_, _ = c.buf.Write(p[:remaining])
		} else {
			_, _ = c.buf.Write(p)
		}
	}
	return len(p), nil
}

func (c *cappedBuffer) Bytes() []byte {
	return c.buf.Bytes()
}
