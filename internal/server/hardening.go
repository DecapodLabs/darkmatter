package server

import (
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"strings"
	"sync"

	"github.com/DecapodLabs/darkmatter/internal/localgit"
	"github.com/DecapodLabs/darkmatter/internal/manifold"
	"github.com/DecapodLabs/darkmatter/internal/scene"
)

const (
	defaultMaxSSEStreams         = 64
	maxSSECursorBytes            = 128
	maxSceneCacheEntries         = 16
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

type sceneObservationCache struct {
	mu        sync.RWMutex
	maxSize   int
	diskCache bool
	order     []string
	entries   map[string]scene.Scene
	wireOrder []string
	wireCache map[string]sceneWireBytes
	readSF    manifold.SingleflightGroup[sceneReadResult]
	wireSF    manifold.SingleflightGroup[sceneWireBytes]
}

func newSceneObservationCache(maxSize int, enableDiskCache bool) *sceneObservationCache {
	if maxSize <= 0 {
		maxSize = maxSceneCacheEntries
	}
	return &sceneObservationCache{
		maxSize:   maxSize,
		diskCache: enableDiskCache,
		entries:   make(map[string]scene.Scene, maxSize),
		wireCache: make(map[string]sceneWireBytes, maxSize),
	}
}

func (c *sceneObservationCache) get(key string) (scene.Scene, bool) {
	if c == nil || key == "" {
		return scene.Scene{}, false
	}
	c.mu.RLock()
	sc, ok := c.entries[key]
	c.mu.RUnlock()
	return sc, ok
}

func (c *sceneObservationCache) put(key string, sc scene.Scene) {
	if c == nil || key == "" || !isCacheableScene(sc) {
		return
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if _, exists := c.entries[key]; !exists {
		if len(c.order) >= c.maxSize {
			oldest := c.order[0]
			c.order = c.order[1:]
			delete(c.entries, oldest)
		}
		c.order = append(c.order, key)
	}
	c.entries[key] = sc
}

func (c *sceneObservationCache) getWire(key string) (sceneWireBytes, bool) {
	if c == nil || key == "" {
		return sceneWireBytes{}, false
	}
	c.mu.RLock()
	w, ok := c.wireCache[key]
	c.mu.RUnlock()
	return w, ok
}

func (c *sceneObservationCache) putWire(key string, w sceneWireBytes) {
	if c == nil || key == "" || len(w.rawJSON) == 0 {
		return
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if _, exists := c.wireCache[key]; !exists {
		if len(c.wireOrder) >= c.maxSize {
			oldest := c.wireOrder[0]
			c.wireOrder = c.wireOrder[1:]
			delete(c.wireCache, oldest)
		}
		c.wireOrder = append(c.wireOrder, key)
	}
	c.wireCache[key] = w
}

func (c *sceneObservationCache) diskEnabled() bool {
	return c != nil && c.diskCache && manifold.DiskCacheEnabled()
}

type SceneCacheStats struct {
	Entries     int   `json:"entries"`
	MaxEntries  int   `json:"max_entries"`
	WireEntries int   `json:"wire_entries"`
	WireBytes   int64 `json:"wire_bytes"`
}

func (c *sceneObservationCache) Stats() SceneCacheStats {
	if c == nil {
		return SceneCacheStats{}
	}
	c.mu.RLock()
	defer c.mu.RUnlock()
	var wireBytes int64
	for _, w := range c.wireCache {
		wireBytes += int64(len(w.rawJSON) + len(w.gzJSON))
	}
	return SceneCacheStats{
		Entries:     len(c.entries),
		MaxEntries:  c.maxSize,
		WireEntries: len(c.wireCache),
		WireBytes:   wireBytes,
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
	for _, w := range c.wireCache {
		wireBytes += int64(len(w.rawJSON) + len(w.gzJSON))
	}
	c.order = nil
	c.entries = make(map[string]scene.Scene, c.maxSize)
	c.wireOrder = nil
	c.wireCache = make(map[string]sceneWireBytes, c.maxSize)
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

type govTrajectoryObservationCache struct {
	mu      sync.RWMutex
	maxSize int
	order   []string
	entries map[string]scene.GovernanceTrajectoryResponse
}

func newGovTrajectoryObservationCache(maxSize int) *govTrajectoryObservationCache {
	if maxSize <= 0 {
		maxSize = maxGovTrajectoryCacheEntries
	}
	return &govTrajectoryObservationCache{
		maxSize: maxSize,
		entries: make(map[string]scene.GovernanceTrajectoryResponse, maxSize),
	}
}

func (c *govTrajectoryObservationCache) get(key string) (scene.GovernanceTrajectoryResponse, bool) {
	if c == nil || key == "" {
		return scene.GovernanceTrajectoryResponse{}, false
	}
	c.mu.RLock()
	resp, ok := c.entries[key]
	c.mu.RUnlock()
	return resp, ok
}

func (c *govTrajectoryObservationCache) put(key string, resp scene.GovernanceTrajectoryResponse) {
	if c == nil || key == "" {
		return
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if _, exists := c.entries[key]; !exists {
		if len(c.order) >= c.maxSize {
			oldest := c.order[0]
			c.order = c.order[1:]
			delete(c.entries, oldest)
		}
		c.order = append(c.order, key)
	}
	c.entries[key] = resp
}

type GovTrajectoryCacheStats struct {
	Entries    int `json:"entries"`
	MaxEntries int `json:"max_entries"`
}

func (c *govTrajectoryObservationCache) Stats() GovTrajectoryCacheStats {
	if c == nil {
		return GovTrajectoryCacheStats{}
	}
	c.mu.RLock()
	defer c.mu.RUnlock()
	return GovTrajectoryCacheStats{
		Entries:    len(c.entries),
		MaxEntries: c.maxSize,
	}
}

func (c *govTrajectoryObservationCache) Flush() int {
	if c == nil {
		return 0
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	n := len(c.entries)
	c.order = nil
	c.entries = make(map[string]scene.GovernanceTrajectoryResponse, c.maxSize)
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
