package manifold

import (
	"bytes"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

const (
	// DiskCacheSchemaVersion versions the on-disk projection cache envelope format.
	DiskCacheSchemaVersion = "darkmatter.projection_cache.v1"

	diskCacheSubdirName       = "darkmatter-cache"
	diskCacheDefaultMaxItems  = 128
	diskCacheDefaultMaxBytes  = 64 * 1024 * 1024
	diskCacheMaxEntryRawBytes = 24 * 1024 * 1024
	diskCacheTouchInterval    = 5 * time.Minute
)

type diskCacheEnvelope struct {
	SchemaVersion string          `json:"schema_version"`
	Namespace     string          `json:"namespace"`
	Key           string          `json:"key"`
	CreatedAt     int64           `json:"created_at"`
	Payload       json.RawMessage `json:"payload"`
}

type diskCacheConfig struct {
	mu               sync.RWMutex
	userCacheDirFunc func() (string, error)
	maxItems         int
	maxBytes         int64
}

type gitIgnoreCacheEntry struct {
	fingerprint string
	ignored     bool
}

var (
	diskCacheEnabled atomic.Bool
	diskCacheCfg     = &diskCacheConfig{
		userCacheDirFunc: os.UserCacheDir,
		maxItems:         diskCacheDefaultMaxItems,
		maxBytes:         diskCacheDefaultMaxBytes,
	}
	diskCacheWriteMu     sync.Mutex
	diskCacheIgnoreMu    sync.RWMutex
	diskCacheIgnoreCache = make(map[string]gitIgnoreCacheEntry)
)

// SetDiskCacheEnabled enables or disables the persistent content-addressed disk
// projection cache. Disabled by default so --read-only, -export-projection,
// fixture replay, and unrelated tests guarantee zero disk writes.
func SetDiskCacheEnabled(enabled bool) {
	diskCacheEnabled.Store(enabled)
}

// DiskCacheEnabled reports whether the persistent disk projection cache is enabled.
func DiskCacheEnabled() bool {
	return diskCacheEnabled.Load()
}

// SetDiskCacheLimitsForTest overrides eviction limits and optional OS user cache
// resolver for deterministic testing and returns a restore callback.
func SetDiskCacheLimitsForTest(maxItems int, maxBytes int64, userCacheDirFn func() (string, error)) func() {
	diskCacheCfg.mu.Lock()
	prevItems := diskCacheCfg.maxItems
	prevBytes := diskCacheCfg.maxBytes
	prevFn := diskCacheCfg.userCacheDirFunc
	if maxItems > 0 {
		diskCacheCfg.maxItems = maxItems
	}
	if maxBytes > 0 {
		diskCacheCfg.maxBytes = maxBytes
	}
	if userCacheDirFn != nil {
		diskCacheCfg.userCacheDirFunc = userCacheDirFn
	}
	diskCacheCfg.mu.Unlock()
	return func() {
		diskCacheCfg.mu.Lock()
		diskCacheCfg.maxItems = prevItems
		diskCacheCfg.maxBytes = prevBytes
		diskCacheCfg.userCacheDirFunc = prevFn
		diskCacheCfg.mu.Unlock()
	}
}

func currentDiskCacheLimits() (int, int64, func() (string, error)) {
	diskCacheCfg.mu.RLock()
	items := diskCacheCfg.maxItems
	maxBytes := diskCacheCfg.maxBytes
	fn := diskCacheCfg.userCacheDirFunc
	diskCacheCfg.mu.RUnlock()
	if items <= 0 {
		items = diskCacheDefaultMaxItems
	}
	if maxBytes <= 0 {
		maxBytes = diskCacheDefaultMaxBytes
	}
	if fn == nil {
		fn = os.UserCacheDir
	}
	return items, maxBytes, fn
}

// ResolveDiskCacheDir selects the persistent cache directory for repoRoot:
//  1. If <repoRoot>/.decapod/data already exists as a confined real directory,
//     is ignored by Git (when <repoRoot> is a Git repository, guaranteeing zero
//     git status noise), and is writable, returns
//     <repoRoot>/.decapod/data/darkmatter-cache with location "repo_decapod_data".
//     It never creates .decapod/ or .decapod/data/.
//  2. Otherwise falls back to <os.UserCacheDir()>/darkmatter/projections/<sha256(absRoot)[:24]>
//     with location "user_cache".
func ResolveDiskCacheDir(repoRoot string) (dir string, location string, ok bool) {
	if !DiskCacheEnabled() {
		return "", "", false
	}
	return resolveDiskCacheDirUnchecked(repoRoot, true)
}

func gitIgnoreFingerprint(evalRoot string) string {
	candidates := []string{
		filepath.Join(evalRoot, ".gitignore"),
		filepath.Join(evalRoot, ".decapod", ".gitignore"),
		filepath.Join(evalRoot, ".decapod", "data", ".gitignore"),
		filepath.Join(evalRoot, ".git", "info", "exclude"),
		filepath.Join(evalRoot, ".git"),
	}
	var b strings.Builder
	for _, p := range candidates {
		info, err := os.Lstat(p)
		if err != nil {
			b.WriteString("0|")
			continue
		}
		fmt.Fprintf(&b, "1:%d:%d|", info.Size(), info.ModTime().UnixNano())
	}
	return b.String()
}

func isRepoCachePathGitIgnored(evalRoot string) bool {
	if _, err := os.Lstat(filepath.Join(evalRoot, ".git")); os.IsNotExist(err) {
		// Not a Git repository root; no git status noise is possible.
		return true
	}
	fp := gitIgnoreFingerprint(evalRoot)
	diskCacheIgnoreMu.RLock()
	if cached, ok := diskCacheIgnoreCache[evalRoot]; ok && cached.fingerprint == fp {
		diskCacheIgnoreMu.RUnlock()
		return cached.ignored
	}
	diskCacheIgnoreMu.RUnlock()

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	probeRel := filepath.ToSlash(filepath.Join(".decapod", "data", diskCacheSubdirName, "entry.json.gz"))
	cmd := exec.CommandContext(ctx, "git", "-C", evalRoot, "check-ignore", "-q", probeRel)
	cmd.Env = append(os.Environ(), "GIT_TERMINAL_PROMPT=0")
	ignored := cmd.Run() == nil

	diskCacheIgnoreMu.Lock()
	if len(diskCacheIgnoreCache) >= 256 {
		diskCacheIgnoreCache = make(map[string]gitIgnoreCacheEntry)
	}
	diskCacheIgnoreCache[evalRoot] = gitIgnoreCacheEntry{
		fingerprint: fp,
		ignored:     ignored,
	}
	diskCacheIgnoreMu.Unlock()
	return ignored
}

func existingRealDir(dir string) bool {
	info, err := os.Lstat(dir)
	return err == nil && info.IsDir() && info.Mode()&os.ModeSymlink == 0
}

func resolveDiskCacheDirUnchecked(repoRoot string, create bool) (string, string, bool) {
	trimmed := strings.TrimSpace(repoRoot)
	if trimmed == "" {
		return "", "", false
	}
	absRoot, err := filepath.Abs(trimmed)
	if err != nil {
		return "", "", false
	}
	evalRoot, err := filepath.EvalSymlinks(absRoot)
	if err != nil {
		evalRoot = absRoot
	}

	dataDir := filepath.Join(evalRoot, ".decapod", "data")
	if info, statErr := os.Lstat(dataDir); statErr == nil && info.IsDir() && info.Mode()&os.ModeSymlink == 0 {
		if evalData, eErr := filepath.EvalSymlinks(dataDir); eErr == nil {
			if rel, rErr := filepath.Rel(evalRoot, evalData); rErr == nil && filepath.IsLocal(rel) {
				if isRepoCachePathGitIgnored(evalRoot) {
					candidate := filepath.Join(evalData, diskCacheSubdirName)
					if !create {
						if existingRealDir(candidate) {
							return candidate, "repo_decapod_data", true
						}
					} else if isWritableCacheDir(candidate) {
						return candidate, "repo_decapod_data", true
					}
				}
			}
		}
	}

	_, _, userCacheFn := currentDiskCacheLimits()
	base, err := userCacheFn()
	if err != nil || strings.TrimSpace(base) == "" {
		return "", "", false
	}
	sum := sha256.Sum256([]byte(evalRoot))
	repoHash := hex.EncodeToString(sum[:12])
	fallback := filepath.Join(base, "darkmatter", "projections", repoHash)
	if !create {
		if existingRealDir(fallback) {
			return fallback, "user_cache", true
		}
		return "", "", false
	}
	if isWritableCacheDir(fallback) {
		return fallback, "user_cache", true
	}
	return "", "", false
}

func isWritableCacheDir(dir string) bool {
	if info, err := os.Lstat(dir); err == nil {
		if !info.IsDir() || info.Mode()&os.ModeSymlink != 0 {
			return false
		}
	} else if !os.IsNotExist(err) {
		return false
	}
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return false
	}
	probe, err := os.CreateTemp(dir, ".dm-probe-*")
	if err != nil {
		return false
	}
	name := probe.Name()
	_ = probe.Close()
	_ = os.Remove(name)
	return true
}

func sanitizeCacheNamespace(ns string) string {
	ns = strings.TrimSpace(strings.ToLower(ns))
	if ns == "" {
		return "default"
	}
	var b strings.Builder
	for _, r := range ns {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') || r == '_' || r == '-' {
			b.WriteRune(r)
		}
	}
	if b.Len() == 0 {
		return "default"
	}
	return b.String()
}

func diskCacheEntryPath(cacheDir, namespace, key string) string {
	ns := sanitizeCacheNamespace(namespace)
	sum := sha256.Sum256([]byte(DiskCacheSchemaVersion + "\x00" + ns + "\x00" + key))
	return filepath.Join(cacheDir, ns, hex.EncodeToString(sum[:20])+".json.gz")
}

// GetDiskCacheJSON loads a content-addressed JSON projection from disk when the
// disk cache is enabled. Returns false on miss, corruption, or schema mismatch.
func GetDiskCacheJSON(repoRoot, namespace, key string, dst any) bool {
	raw, ok := GetDiskCacheRawJSON(repoRoot, namespace, key)
	if !ok || len(raw) == 0 {
		return false
	}
	if err := json.Unmarshal(raw, dst); err != nil {
		return false
	}
	return true
}

// GetDiskCacheRawJSON returns the raw JSON payload bytes cached under (namespace, key).
func GetDiskCacheRawJSON(repoRoot, namespace, key string) ([]byte, bool) {
	if !DiskCacheEnabled() || strings.TrimSpace(key) == "" {
		return nil, false
	}
	cacheDir, _, ok := resolveDiskCacheDirUnchecked(repoRoot, false)
	if !ok {
		return nil, false
	}
	ns := sanitizeCacheNamespace(namespace)
	entryPath := diskCacheEntryPath(cacheDir, ns, key)

	info, err := os.Lstat(entryPath)
	if err != nil || !info.Mode().IsRegular() || info.Size() <= 0 || info.Size() > diskCacheMaxEntryRawBytes {
		return nil, false
	}
	f, err := os.Open(entryPath)
	if err != nil {
		return nil, false
	}
	defer f.Close()

	gz, err := gzip.NewReader(f)
	if err != nil {
		return nil, false
	}
	defer gz.Close()

	raw, err := io.ReadAll(io.LimitReader(gz, diskCacheMaxEntryRawBytes+1))
	if err != nil || len(raw) > diskCacheMaxEntryRawBytes {
		return nil, false
	}

	var env diskCacheEnvelope
	if err := json.Unmarshal(raw, &env); err != nil {
		return nil, false
	}
	if env.SchemaVersion != DiskCacheSchemaVersion || env.Namespace != ns || env.Key != key || len(env.Payload) == 0 {
		return nil, false
	}

	if time.Since(info.ModTime()) > diskCacheTouchInterval {
		now := time.Now()
		_ = os.Chtimes(entryPath, now, now)
	}
	return []byte(env.Payload), true
}

// PutDiskCacheJSON atomically persists a JSON-serializable projection to disk
// and enforces bounded LRU entry/byte limits.
func PutDiskCacheJSON(repoRoot, namespace, key string, val any) error {
	if !DiskCacheEnabled() || strings.TrimSpace(key) == "" {
		return nil
	}
	payload, err := json.Marshal(val)
	if err != nil {
		return err
	}
	return PutDiskCacheRawJSON(repoRoot, namespace, key, payload)
}

// PutDiskCacheRawJSON atomically persists pre-marshaled JSON bytes to disk and
// enforces bounded LRU entry/byte limits.
func PutDiskCacheRawJSON(repoRoot, namespace, key string, payload []byte) error {
	if !DiskCacheEnabled() || strings.TrimSpace(key) == "" || len(payload) == 0 {
		return nil
	}
	if len(payload) > diskCacheMaxEntryRawBytes {
		return errors.New("projection cache entry exceeds size limit")
	}
	cacheDir, _, ok := resolveDiskCacheDirUnchecked(repoRoot, true)
	if !ok {
		return nil
	}
	ns := sanitizeCacheNamespace(namespace)
	entryPath := diskCacheEntryPath(cacheDir, ns, key)
	nsDir := filepath.Dir(entryPath)

	env := diskCacheEnvelope{
		SchemaVersion: DiskCacheSchemaVersion,
		Namespace:     ns,
		Key:           key,
		CreatedAt:     time.Now().UTC().Unix(),
		Payload:       json.RawMessage(payload),
	}
	envBytes, err := json.Marshal(env)
	if err != nil || len(envBytes) > diskCacheMaxEntryRawBytes {
		return err
	}

	var gzBuf bytes.Buffer
	gz, err := gzip.NewWriterLevel(&gzBuf, gzip.BestSpeed)
	if err != nil {
		return err
	}
	if _, err := gz.Write(envBytes); err != nil {
		_ = gz.Close()
		return err
	}
	if err := gz.Close(); err != nil {
		return err
	}

	diskCacheWriteMu.Lock()
	defer diskCacheWriteMu.Unlock()

	if err := os.MkdirAll(nsDir, 0o700); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(nsDir, ".dm-cache-*.tmp")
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
	if _, err := tmp.Write(gzBuf.Bytes()); err != nil {
		_ = tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	if err := os.Chmod(tmpPath, 0o600); err != nil {
		return err
	}
	if err := os.Rename(tmpPath, entryPath); err != nil {
		return err
	}
	cleanup = false

	evictDiskCacheLRULocked(cacheDir)
	return nil
}

func evictDiskCacheLRULocked(cacheDir string) {
	maxItems, maxBytes, _ := currentDiskCacheLimits()
	type cacheFile struct {
		path    string
		size    int64
		modTime time.Time
	}
	var files []cacheFile
	var totalBytes int64

	nsEntries, err := os.ReadDir(cacheDir)
	if err != nil {
		return
	}
	for _, nsEnt := range nsEntries {
		if !nsEnt.IsDir() {
			continue
		}
		nsPath := filepath.Join(cacheDir, nsEnt.Name())
		entries, rErr := os.ReadDir(nsPath)
		if rErr != nil {
			continue
		}
		for _, ent := range entries {
			if ent.IsDir() || !strings.HasSuffix(ent.Name(), ".json.gz") {
				continue
			}
			info, iErr := ent.Info()
			if iErr != nil || !info.Mode().IsRegular() {
				continue
			}
			files = append(files, cacheFile{
				path:    filepath.Join(nsPath, ent.Name()),
				size:    info.Size(),
				modTime: info.ModTime(),
			})
			totalBytes += info.Size()
		}
	}

	if len(files) <= maxItems && totalBytes <= maxBytes {
		return
	}

	sort.Slice(files, func(i, j int) bool {
		if files[i].modTime.Equal(files[j].modTime) {
			return files[i].path < files[j].path
		}
		return files[i].modTime.Before(files[j].modTime)
	})

	remaining := len(files)
	for _, f := range files {
		if remaining <= maxItems && totalBytes <= maxBytes {
			break
		}
		if os.Remove(f.path) == nil {
			remaining--
			totalBytes -= f.size
		}
	}
}
