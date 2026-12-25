package bundle

import (
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"sync"
)

const (

	ManifestSchemaVersion = "darkmatter.bundle.v1"

	DevComponentsEnvVar = "DARKMATTER_DEV_COMPONENTS_DIR"
)

var (
	validSHA256Re  = regexp.MustCompile(`^[0-9a-f]{64}$`)
	safeDirSlugRe  = regexp.MustCompile(`[^a-zA-Z0-9._-]+`)
	knownOrder     = []string{"pincher", "amnion", "decapod"}
	knownComponent = map[string]bool{
		"pincher": true,
		"amnion":  true,
		"decapod": true,
	}
)

type ComponentSpec struct {
	Version         string `json:"version"`
	Commit          string `json:"commit"`
	SHA256          string `json:"sha256"`
	License         string `json:"license"`
	Protocol        string `json:"protocol,omitempty"`
	EmbeddedDecapod string `json:"embedded_decapod,omitempty"`
	EmbeddedMemoria string `json:"embedded_memoria,omitempty"`
}

type Manifest struct {
	SchemaVersion     string                   `json:"schema_version"`
	DarkmatterVersion string                   `json:"darkmatter_version"`
	TargetOS          string                   `json:"target_os"`
	TargetArch        string                   `json:"target_arch"`
	BuiltAt           string                   `json:"built_at"`
	Components        map[string]ComponentSpec `json:"components"`
}

func (m Manifest) Validate() error {
	if m.SchemaVersion != ManifestSchemaVersion {
		return fmt.Errorf("unsupported bundle manifest schema_version %q (want %q)", m.SchemaVersion, ManifestSchemaVersion)
	}
	if strings.TrimSpace(m.DarkmatterVersion) == "" {
		return errors.New("bundle manifest missing darkmatter_version")
	}
	if len(m.Components) == 0 {
		return errors.New("bundle manifest has no components")
	}
	for _, name := range knownOrder {
		spec, ok := m.Components[name]
		if !ok {
			return fmt.Errorf("bundle manifest missing required component %q", name)
		}
		if strings.TrimSpace(spec.Version) == "" {
			return fmt.Errorf("bundle manifest component %q missing version", name)
		}
		if !validSHA256Re.MatchString(strings.ToLower(strings.TrimSpace(spec.SHA256))) {
			return fmt.Errorf("bundle manifest component %q has invalid sha256 %q", name, spec.SHA256)
		}
	}
	return nil
}

type ComponentStatus struct {
	Name            string `json:"name"`
	Available       bool   `json:"available"`
	Verified        bool   `json:"verified"`
	Version         string `json:"version,omitempty"`
	Commit          string `json:"commit,omitempty"`
	SHA256          string `json:"sha256,omitempty"`
	License         string `json:"license,omitempty"`
	Protocol        string `json:"protocol,omitempty"`
	EmbeddedDecapod string `json:"embedded_decapod,omitempty"`
	EmbeddedMemoria string `json:"embedded_memoria,omitempty"`
	Path            string `json:"path,omitempty"`
	Error           string `json:"error,omitempty"`
}

type PlatformAvailabilityEntry struct {
	OS                        string `json:"os"`
	Arch                      string `json:"arch"`
	Status                    string `json:"status"`
	BundledComponentsIncluded bool   `json:"bundled_components_included"`
	ChecksumsVerified         bool   `json:"checksums_verified"`
	ManifestDigest            string `json:"manifest_digest,omitempty"`
	Note                      string `json:"note"`
}

type ExternalAgentHandoffQualification struct {
	QualifiedSeparately bool   `json:"qualified_separately"`
	AutoSubstitutePATH  bool   `json:"auto_substitute_path"`
	Note                string `json:"note"`
}

type BundleStatus struct {
	SchemaVersion        string                            `json:"schema_version"`
	Mode                 string                            `json:"mode"`
	Bundled              bool                              `json:"bundled"`
	DarkmatterVersion    string                            `json:"darkmatter_version,omitempty"`
	ManifestDigest       string                            `json:"manifest_digest,omitempty"`
	HostOS               string                            `json:"host_os"`
	HostArch             string                            `json:"host_arch"`
	TargetOS             string                            `json:"target_os"`
	TargetArch           string                            `json:"target_arch"`
	PlatformSupported    bool                              `json:"platform_supported"`
	BuiltAt              string                            `json:"built_at,omitempty"`
	CacheDir             string                            `json:"cache_dir,omitempty"`
	DevDir               string                            `json:"dev_dir,omitempty"`
	NoticesAvailable     bool                              `json:"notices_available"`
	NoticesSHA256        string                            `json:"notices_sha256,omitempty"`
	PlatformAvailability []PlatformAvailabilityEntry       `json:"platform_availability"`
	ExternalAgentHandoff ExternalAgentHandoffQualification `json:"external_agent_handoff"`
	Components           map[string]ComponentStatus        `json:"components"`
}

type Options struct {
	Bundled        bool
	Manifest       Manifest
	ManifestDigest string
	Payloads       map[string][]byte
	Notices        string
	CacheRoot      string
	DevDir         string
}

type Manager struct {
	mu             sync.Mutex
	bundled        bool
	manifest       Manifest
	manifestDigest string
	payloads       map[string][]byte
	notices        string
	cacheRoot      string
	devDir         string
	prunedOnce     bool
}

func DefaultManager() (*Manager, error) {
	opts, err := defaultManagerOptions()
	if err != nil {
		return nil, err
	}
	return NewManager(opts)
}

func NewManager(opts Options) (*Manager, error) {
	cacheRoot := strings.TrimSpace(opts.CacheRoot)
	if cacheRoot == "" {
		base, err := os.UserCacheDir()
		if err != nil || strings.TrimSpace(base) == "" {
			base = os.TempDir()
		}
		cacheRoot = filepath.Join(base, "darkmatter", "components")
	}

	m := &Manager{
		bundled:   opts.Bundled,
		notices:   opts.Notices,
		cacheRoot: filepath.Clean(cacheRoot),
	}

	if opts.Bundled {

		if err := opts.Manifest.Validate(); err != nil {
			return nil, err
		}
		m.manifest = cloneManifest(opts.Manifest)
		digest := strings.ToLower(strings.TrimSpace(opts.ManifestDigest))
		if !validSHA256Re.MatchString(digest) {
			raw, err := json.Marshal(m.manifest)
			if err != nil {
				return nil, fmt.Errorf("marshal manifest for digest: %w", err)
			}
			sum := sha256.Sum256(raw)
			digest = hex.EncodeToString(sum[:])
		}
		m.manifestDigest = digest
		m.payloads = make(map[string][]byte, len(opts.Payloads))
		for k, v := range opts.Payloads {
			cp := make([]byte, len(v))
			copy(cp, v)
			m.payloads[k] = cp
		}
		return m, nil
	}

	if devDir := strings.TrimSpace(opts.DevDir); devDir != "" {
		abs, err := filepath.Abs(devDir)
		if err == nil {
			m.devDir = filepath.Clean(abs)
		}
	}
	return m, nil
}

func (m *Manager) IsBundled() bool {
	return m != nil && m.bundled
}

func (m *Manager) Notices() string {
	if m == nil {
		return ""
	}
	return m.notices
}

func (m *Manager) ActiveCacheDir() string {
	if m == nil || !m.bundled {
		return ""
	}
	verSlug := safeDirSlugRe.ReplaceAllString(strings.TrimSpace(m.manifest.DarkmatterVersion), "-")
	verSlug = strings.Trim(verSlug, "-.")
	if verSlug == "" {
		verSlug = "unknown"
	}
	short := m.manifestDigest
	if len(short) > 12 {
		short = short[:12]
	}
	return filepath.Join(m.cacheRoot, verSlug+"-"+short)
}

func (m *Manager) VerifyAndResolve(component string) (string, ComponentSpec, error) {
	if m == nil {
		return "", ComponentSpec{}, errors.New("bundle manager is nil")
	}
	name := strings.ToLower(strings.TrimSpace(component))
	if !knownComponent[name] {
		return "", ComponentSpec{}, fmt.Errorf("unknown component %q", component)
	}

	m.mu.Lock()
	defer m.mu.Unlock()

	if m.bundled {
		return m.verifyAndResolveBundledLocked(name)
	}
	return m.verifyAndResolveDevLocked(name)
}

func (m *Manager) verifyAndResolveBundledLocked(name string) (string, ComponentSpec, error) {
	if (m.manifest.TargetOS != "" && m.manifest.TargetOS != runtime.GOOS) ||
		(m.manifest.TargetArch != "" && m.manifest.TargetArch != runtime.GOARCH) {
		return "", ComponentSpec{}, fmt.Errorf(
			"bundled component %q targets %s/%s which does not match host %s/%s",
			name, m.manifest.TargetOS, m.manifest.TargetArch, runtime.GOOS, runtime.GOARCH,
		)
	}
	spec, ok := m.manifest.Components[name]
	if !ok {
		return "", ComponentSpec{}, fmt.Errorf("component %q missing from bundle manifest", name)
	}
	wantSHA := strings.ToLower(strings.TrimSpace(spec.SHA256))
	if !validSHA256Re.MatchString(wantSHA) {
		return "", ComponentSpec{}, fmt.Errorf("component %q has invalid manifest sha256", name)
	}

	activeDir := m.ActiveCacheDir()
	if err := os.MkdirAll(m.cacheRoot, 0o700); err != nil {
		return "", ComponentSpec{}, fmt.Errorf("create component cache root: %w", err)
	}
	if err := os.Chmod(m.cacheRoot, 0o700); err != nil {
		return "", ComponentSpec{}, fmt.Errorf("chmod component cache root: %w", err)
	}
	if err := os.MkdirAll(activeDir, 0o700); err != nil {
		return "", ComponentSpec{}, fmt.Errorf("create active bundle directory: %w", err)
	}
	if err := os.Chmod(activeDir, 0o700); err != nil {
		return "", ComponentSpec{}, fmt.Errorf("chmod active bundle directory: %w", err)
	}

	if !m.prunedOnce {
		_ = pruneSiblingDirs(m.cacheRoot, filepath.Base(activeDir))
		m.prunedOnce = true
	}

	targetPath := filepath.Join(activeDir, binaryFilename(name))

	if match, err := verifyRegularFileSHA256(targetPath, wantSHA); err == nil && match {
		_ = os.Chmod(targetPath, 0o500)
		return targetPath, spec, nil
	}

	gzBytes, ok := m.payloads[name]
	if !ok || len(gzBytes) == 0 {
		return "", ComponentSpec{}, fmt.Errorf("embedded payload missing for component %q", name)
	}
	if err := atomicExtractGzipVerified(activeDir, targetPath, gzBytes, wantSHA); err != nil {
		return "", ComponentSpec{}, fmt.Errorf("extract component %q: %w", name, err)
	}

	match, err := verifyRegularFileSHA256(targetPath, wantSHA)
	if err != nil || !match {
		_ = os.Remove(targetPath)
		return "", ComponentSpec{}, fmt.Errorf("post-extract SHA-256 verification failed for %q", name)
	}
	return targetPath, spec, nil
}

func (m *Manager) verifyAndResolveDevLocked(name string) (string, ComponentSpec, error) {
	if m.devDir == "" {
		return "", ComponentSpec{}, fmt.Errorf("component %q unavailable in unbundled dev build (set %s to a local directory containing component binaries; PATH is never searched)", name, DevComponentsEnvVar)
	}

	var devManifest *Manifest
	manifestPath := filepath.Join(m.devDir, "manifest.json")
	if raw, err := os.ReadFile(manifestPath); err == nil {
		var parsed Manifest
		if err := json.Unmarshal(raw, &parsed); err != nil {
			return "", ComponentSpec{}, fmt.Errorf("parse dev manifest %s: %w", manifestPath, err)
		}
		devManifest = &parsed
	}

	candidate := filepath.Join(m.devDir, binaryFilename(name))
	rel, err := filepath.Rel(m.devDir, candidate)
	if err != nil || strings.HasPrefix(rel, "..") || filepath.IsAbs(rel) {
		return "", ComponentSpec{}, fmt.Errorf("invalid dev binary path for %q", name)
	}

	info, err := os.Stat(candidate)
	if err != nil {
		return "", ComponentSpec{}, fmt.Errorf("dev component %q not found in %s: %w", name, m.devDir, err)
	}
	if info.IsDir() {
		return "", ComponentSpec{}, fmt.Errorf("dev component %q path is a directory", name)
	}
	if runtime.GOOS != "windows" && info.Mode().Perm()&0o111 == 0 {
		return "", ComponentSpec{}, fmt.Errorf("dev component %q is not executable: %s", name, candidate)
	}

	actualSHA, err := fileSHA256(candidate)
	if err != nil {
		return "", ComponentSpec{}, fmt.Errorf("hash dev component %q: %w", name, err)
	}

	spec := ComponentSpec{
		Version: "dev",
		Commit:  "local",
		SHA256:  actualSHA,
		License: "MIT",
	}
	if devManifest != nil {
		if ms, ok := devManifest.Components[name]; ok {
			spec = ms
			if want := strings.ToLower(strings.TrimSpace(ms.SHA256)); want != "" {
				if !validSHA256Re.MatchString(want) || actualSHA != want {
					return "", ComponentSpec{}, fmt.Errorf("dev component %q SHA-256 mismatch: got %s, manifest expects %s", name, actualSHA, want)
				}
			} else {
				spec.SHA256 = actualSHA
			}
		}
	}
	return candidate, spec, nil
}

func (m *Manager) Status() BundleStatus {
	st := BundleStatus{
		SchemaVersion: ManifestSchemaVersion,
		HostOS:        runtime.GOOS,
		HostArch:      runtime.GOARCH,
		TargetOS:      runtime.GOOS,
		TargetArch:    runtime.GOARCH,
		ExternalAgentHandoff: ExternalAgentHandoffQualification{
			QualifiedSeparately: true,
			AutoSubstitutePATH:  false,
			Note:                "External agent CLIs are qualified separately from bundled components and are never auto-discovered or substituted from ambient PATH.",
		},
		Components: make(map[string]ComponentStatus, len(knownOrder)),
	}
	if m == nil {
		st.Mode = "unconfigured"
		st.PlatformSupported = isSupportedPlatform(st.HostOS, st.HostArch)
		st.PlatformAvailability = buildPlatformAvailability(false, st.TargetOS, st.TargetArch, false, "")
		return st
	}

	st.Bundled = m.bundled
	st.NoticesAvailable = strings.TrimSpace(m.notices) != ""
	if st.NoticesAvailable {
		sum := sha256.Sum256([]byte(m.notices))
		st.NoticesSHA256 = hex.EncodeToString(sum[:])
	}
	if m.bundled {
		st.Mode = "bundled"
		st.DarkmatterVersion = m.manifest.DarkmatterVersion
		st.ManifestDigest = m.manifestDigest
		if m.manifest.TargetOS != "" {
			st.TargetOS = m.manifest.TargetOS
		}
		if m.manifest.TargetArch != "" {
			st.TargetArch = m.manifest.TargetArch
		}
		st.BuiltAt = m.manifest.BuiltAt
		st.CacheDir = m.ActiveCacheDir()
	} else if m.devDir != "" {
		st.Mode = "dev"
		st.DevDir = m.devDir
	} else {
		st.Mode = "unconfigured"
	}

	allVerified := true
	for _, name := range knownOrder {
		path, spec, err := m.VerifyAndResolve(name)
		cs := ComponentStatus{
			Name:            name,
			Version:         spec.Version,
			Commit:          spec.Commit,
			SHA256:          spec.SHA256,
			License:         spec.License,
			Protocol:        spec.Protocol,
			EmbeddedDecapod: spec.EmbeddedDecapod,
			EmbeddedMemoria: spec.EmbeddedMemoria,
		}
		if err != nil {
			allVerified = false
			if m.bundled {
				if ms, ok := m.manifest.Components[name]; ok {
					cs.Version = ms.Version
					cs.Commit = ms.Commit
					cs.SHA256 = ms.SHA256
					cs.License = ms.License
					cs.Protocol = ms.Protocol
					cs.EmbeddedDecapod = ms.EmbeddedDecapod
					cs.EmbeddedMemoria = ms.EmbeddedMemoria
				}
			}
			cs.Available = false
			cs.Verified = false
			cs.Error = err.Error()
		} else {
			cs.Available = true
			cs.Verified = true
			cs.Path = path
		}
		st.Components[name] = cs
	}

	nativeMatch := st.TargetOS == runtime.GOOS && st.TargetArch == runtime.GOARCH
	st.PlatformSupported = nativeMatch && isSupportedPlatform(st.TargetOS, st.TargetArch)
	st.PlatformAvailability = buildPlatformAvailability(
		m.bundled,
		st.TargetOS,
		st.TargetArch,
		nativeMatch && allVerified,
		st.ManifestDigest,
	)

	return st
}

func isSupportedPlatform(goos, goarch string) bool {
	switch goos + "/" + goarch {
	case "darwin/arm64", "darwin/amd64", "linux/amd64", "linux/arm64":
		return true
	default:
		return false
	}
}

func buildPlatformAvailability(bundled bool, targetOS, targetArch string, verifiedOnHost bool, manifestDigest string) []PlatformAvailabilityEntry {
	platforms := []struct{ os, arch string }{
		{os: "darwin", arch: "arm64"},
		{os: "darwin", arch: "amd64"},
		{os: "linux", arch: "amd64"},
		{os: "linux", arch: "arm64"},
	}
	out := make([]PlatformAvailabilityEntry, 0, len(platforms))
	for _, p := range platforms {
		entry := PlatformAvailabilityEntry{
			OS:   p.os,
			Arch: p.arch,
		}
		if bundled && verifiedOnHost && targetOS == p.os && targetArch == p.arch {
			entry.Status = "bundled_verified"
			entry.BundledComponentsIncluded = true
			entry.ChecksumsVerified = true
			entry.ManifestDigest = manifestDigest
			entry.Note = "Verified bundled runtime embedded and integrity-checked for this exact host platform."
		} else if p.os == "darwin" && p.arch == "arm64" {
			entry.Status = "release_pipeline_supported"
			entry.BundledComponentsIncluded = false
			entry.ChecksumsVerified = false
			entry.Note = "Tag release workflow builds and verifies Apple Silicon bundles; checksums are published only from verified release artifacts."
		} else {
			entry.Status = "unverified_local_build_only"
			entry.BundledComponentsIncluded = false
			entry.ChecksumsVerified = false
			entry.Note = "Reproducible local build supported via scripts/build-release.sh with pinned component binaries; no unverified platform checksums are published."
		}
		out = append(out, entry)
	}
	return out
}

func ComponentNames() []string {
	out := make([]string, len(knownOrder))
	copy(out, knownOrder)
	return out
}

func binaryFilename(name string) string {
	if runtime.GOOS == "windows" {
		return name + ".exe"
	}
	return name
}

func verifyRegularFileSHA256(path, wantHex string) (bool, error) {
	info, err := os.Lstat(path)
	if err != nil {
		return false, err
	}
	if !info.Mode().IsRegular() {
		return false, errors.New("target is not a regular file")
	}
	got, err := fileSHA256(path)
	if err != nil {
		return false, err
	}
	return got == wantHex, nil
}

func fileSHA256(path string) (string, error) {
	f, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer f.Close()
	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return "", err
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}

func atomicExtractGzipVerified(dir, targetPath string, gzBytes []byte, wantSHA string) error {
	gz, err := gzip.NewReader(bytes.NewReader(gzBytes))
	if err != nil {
		return fmt.Errorf("open gzip stream: %w", err)
	}
	defer gz.Close()

	tmp, err := os.CreateTemp(dir, ".extract-*")
	if err != nil {
		return fmt.Errorf("create temp file: %w", err)
	}
	tmpPath := tmp.Name()
	cleanup := func() {
		_ = tmp.Close()
		_ = os.Remove(tmpPath)
	}

	if err := tmp.Chmod(0o600); err != nil {
		cleanup()
		return fmt.Errorf("chmod temp file: %w", err)
	}

	hasher := sha256.New()
	if _, err := io.Copy(io.MultiWriter(tmp, hasher), gz); err != nil {
		cleanup()
		return fmt.Errorf("decompress payload: %w", err)
	}
	if err := gz.Close(); err != nil {
		cleanup()
		return fmt.Errorf("finalize gzip stream: %w", err)
	}
	if err := tmp.Sync(); err != nil {
		cleanup()
		return fmt.Errorf("sync temp file: %w", err)
	}

	gotSHA := hex.EncodeToString(hasher.Sum(nil))
	if gotSHA != wantSHA {
		cleanup()
		return fmt.Errorf("SHA-256 integrity mismatch: extracted %s, manifest expects %s", gotSHA, wantSHA)
	}

	if err := tmp.Chmod(0o500); err != nil {
		cleanup()
		return fmt.Errorf("chmod 0500 temp file: %w", err)
	}
	if err := tmp.Close(); err != nil {
		_ = os.Remove(tmpPath)
		return fmt.Errorf("close temp file: %w", err)
	}

	if info, err := os.Lstat(targetPath); err == nil {
		if info.Mode()&os.ModeSymlink != 0 || !info.Mode().IsRegular() {
			_ = os.Remove(targetPath)
		} else {
			_ = os.Chmod(targetPath, 0o600)
		}
	}

	if err := os.Rename(tmpPath, targetPath); err != nil {
		_ = os.Remove(tmpPath)
		return fmt.Errorf("atomic rename into cache: %w", err)
	}
	return nil
}

func pruneSiblingDirs(cacheRoot, keepName string) error {
	entries, err := os.ReadDir(cacheRoot)
	if err != nil {
		return err
	}
	for _, entry := range entries {
		name := entry.Name()
		if name == "" || name == keepName || strings.HasPrefix(name, ".") {
			continue
		}
		if !entry.IsDir() {
			continue
		}
		full := filepath.Join(cacheRoot, name)

		info, err := os.Lstat(full)
		if err != nil || !info.IsDir() || info.Mode()&os.ModeSymlink != 0 {
			continue
		}

		_ = filepath.WalkDir(full, func(p string, d os.DirEntry, walkErr error) error {
			if walkErr != nil {
				return nil
			}
			if d.IsDir() {
				_ = os.Chmod(p, 0o700)
			} else {
				_ = os.Chmod(p, 0o600)
			}
			return nil
		})
		_ = os.RemoveAll(full)
	}
	return nil
}

func cloneManifest(in Manifest) Manifest {
	out := in
	out.Components = make(map[string]ComponentSpec, len(in.Components))
	for k, v := range in.Components {
		out.Components[k] = v
	}
	return out
}
