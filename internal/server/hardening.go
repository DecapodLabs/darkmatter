package server

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"strings"
	"sync"

	"github.com/DecapodLabs/darkmatter/internal/localgit"
	"github.com/DecapodLabs/darkmatter/internal/scene"
)

const (
	defaultMaxSSEStreams          = 64
	maxSSECursorBytes             = 128
	maxSceneCacheEntries          = 16
	maxGovTrajectoryCacheEntries  = 32
	maxSubprocessOutputBytes      = 2 * 1024 * 1024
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

type sceneObservationCache struct {
	mu      sync.RWMutex
	maxSize int
	order   []string
	entries map[string]scene.Scene
}

func newSceneObservationCache(maxSize int) *sceneObservationCache {
	if maxSize <= 0 {
		maxSize = maxSceneCacheEntries
	}
	return &sceneObservationCache{
		maxSize: maxSize,
		entries: make(map[string]scene.Scene, maxSize),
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

func isCacheableScene(sc scene.Scene) bool {
	if sc.SchemaVersion != scene.SceneSchemaVersion {
		return false
	}
	return sc.Source.Coverage == scene.CoverageObserved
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
	for _, rel := range []string{".decapod/governance.json", ".git/HEAD", ".git/index"} {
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
