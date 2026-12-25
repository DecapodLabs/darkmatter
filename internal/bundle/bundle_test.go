package bundle

import (
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func gzipBytes(t *testing.T, raw []byte) []byte {
	t.Helper()
	var buf bytes.Buffer
	gz := gzip.NewWriter(&buf)
	if _, err := gz.Write(raw); err != nil {
		t.Fatalf("gzip write: %v", err)
	}
	if err := gz.Close(); err != nil {
		t.Fatalf("gzip close: %v", err)
	}
	return buf.Bytes()
}

func sha256Hex(raw []byte) string {
	sum := sha256.Sum256(raw)
	return hex.EncodeToString(sum[:])
}

func makeSampleBundledOptions(t *testing.T, cacheRoot string) (Options, map[string][]byte) {
	t.Helper()
	rawBins := map[string][]byte{
		"pincher": []byte("#!/bin/sh\necho pincher-v0.4.0\n"),
		"amnion":  []byte("#!/bin/sh\necho amnion-v0.4.0\n"),
		"decapod": []byte("#!/bin/sh\necho decapod-v0.196.1\n"),
	}
	manifest := Manifest{
		SchemaVersion:     ManifestSchemaVersion,
		DarkmatterVersion: "3.2.0",
		TargetOS:          runtime.GOOS,
		TargetArch:        runtime.GOARCH,
		BuiltAt:           "2026-12-05T00:00:00Z",
		Components: map[string]ComponentSpec{
			"pincher": {
				Version:         "0.4.0",
				Commit:          "5849a33acef4c0bf02dc1f10c3292879abc6395e",
				SHA256:          sha256Hex(rawBins["pincher"]),
				License:         "MIT",
				Protocol:        "pincher.host.v1",
				EmbeddedDecapod: "0.185.0",
			},
			"amnion": {
				Version: "0.4.0",
				Commit:  "bf675d07d78d34e8ad1c79ef4891d43dd785775d",
				SHA256:  sha256Hex(rawBins["amnion"]),
				License: "MIT",
			},
			"decapod": {
				Version: "0.196.1",
				Commit:  "dc146e6e68cff77e53594638b972f7365a6f1b33",
				SHA256:  sha256Hex(rawBins["decapod"]),
				License: "MIT",
			},
		},
	}
	rawManifest, err := json.Marshal(manifest)
	if err != nil {
		t.Fatal(err)
	}
	payloads := map[string][]byte{
		"pincher": gzipBytes(t, rawBins["pincher"]),
		"amnion":  gzipBytes(t, rawBins["amnion"]),
		"decapod": gzipBytes(t, rawBins["decapod"]),
	}
	return Options{
		Bundled:        true,
		Manifest:       manifest,
		ManifestDigest: sha256Hex(rawManifest),
		Payloads:       payloads,
		Notices:        "Darkmatter Proprietary + MIT Components",
		CacheRoot:      cacheRoot,
		DevDir:         "/should/be/ignored/in/bundled/mode",
	}, rawBins
}

func TestBundledAtomicExtractionPermissionsTamperRecoveryAndUpgradePruning(t *testing.T) {
	cacheRoot := t.TempDir()

	staleDir := filepath.Join(cacheRoot, "3.1.0-deadbeef0000")
	if err := os.MkdirAll(staleDir, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(staleDir, "pincher"), []byte("old"), 0o500); err != nil {
		t.Fatal(err)
	}

	opts, rawBins := makeSampleBundledOptions(t, cacheRoot)
	mgr, err := NewManager(opts)
	if err != nil {
		t.Fatalf("NewManager: %v", err)
	}

	if mgr.devDir != "" {
		t.Fatalf("expected devDir to be ignored in bundled mode, got %q", mgr.devDir)
	}

	pincherPath, spec, err := mgr.VerifyAndResolve("pincher")
	if err != nil {
		t.Fatalf("VerifyAndResolve(pincher): %v", err)
	}
	if spec.Protocol != "pincher.host.v1" || spec.EmbeddedDecapod != "0.185.0" {
		t.Fatalf("unexpected spec: %+v", spec)
	}
	if !strings.HasPrefix(pincherPath, mgr.ActiveCacheDir()) {
		t.Fatalf("expected pincher in active cache dir %q, got %q", mgr.ActiveCacheDir(), pincherPath)
	}
	dirInfo, err := os.Stat(mgr.ActiveCacheDir())
	if err != nil || dirInfo.Mode().Perm() != 0o700 {
		t.Fatalf("expected active cache dir mode 0700, got %v (err=%v)", dirInfo.Mode().Perm(), err)
	}
	binInfo, err := os.Stat(pincherPath)
	if err != nil || binInfo.Mode().Perm() != 0o500 {
		t.Fatalf("expected extracted binary mode 0500, got %v (err=%v)", binInfo.Mode().Perm(), err)
	}
	if _, err := os.Stat(staleDir); !os.IsNotExist(err) {
		t.Fatalf("expected stale sibling cache dir %s to be pruned", staleDir)
	}

	if err := os.Chmod(pincherPath, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(pincherPath, []byte("TAMPERED_BINARY"), 0o600); err != nil {
		t.Fatal(err)
	}
	pincherPath2, _, err := mgr.VerifyAndResolve("pincher")
	if err != nil {
		t.Fatalf("expected automatic recovery from on-disk tamper, got error: %v", err)
	}
	recoveredBytes, err := os.ReadFile(pincherPath2)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(recoveredBytes, rawBins["pincher"]) {
		t.Fatalf("expected recovered clean pincher bytes, got %q", string(recoveredBytes))
	}

	st := mgr.Status()
	if !st.Bundled || st.Mode != "bundled" || !st.NoticesAvailable {
		t.Fatalf("unexpected bundle status: %+v", st)
	}
	for _, name := range []string{"pincher", "amnion", "decapod"} {
		cs := st.Components[name]
		if !cs.Available || !cs.Verified || cs.SHA256 != sha256Hex(rawBins[name]) {
			t.Fatalf("component %s not verified: %+v", name, cs)
		}
	}
}

func TestBundledFailsClosedOnEmbeddedHashMismatch(t *testing.T) {
	cacheRoot := t.TempDir()
	opts, _ := makeSampleBundledOptions(t, cacheRoot)

	opts.Payloads["pincher"] = gzipBytes(t, []byte("CORRUPTED_EMBEDDED_PAYLOAD"))

	mgr, err := NewManager(opts)
	if err != nil {
		t.Fatalf("NewManager: %v", err)
	}
	path, _, err := mgr.VerifyAndResolve("pincher")
	if err == nil {
		t.Fatalf("expected fail-closed error on SHA-256 mismatch, got path %q", path)
	}
	if !strings.Contains(err.Error(), "SHA-256 integrity mismatch") {
		t.Fatalf("expected integrity mismatch error, got: %v", err)
	}

	target := filepath.Join(mgr.ActiveCacheDir(), binaryFilename("pincher"))
	if _, statErr := os.Stat(target); !os.IsNotExist(statErr) {
		t.Fatalf("expected zero corrupt file left at %s", target)
	}
}

func TestManagerNeverSearchesPATH(t *testing.T) {

	fakePathDir := t.TempDir()
	for _, name := range []string{"pincher", "amnion", "decapod"} {
		p := filepath.Join(fakePathDir, name)
		if err := os.WriteFile(p, []byte("#!/bin/sh\necho fake-from-path\n"), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	t.Setenv("PATH", fakePathDir+string(os.PathListSeparator)+os.Getenv("PATH"))
	t.Setenv(DevComponentsEnvVar, "")

	mgr, err := DefaultManager()
	if err != nil {
		t.Fatalf("DefaultManager: %v", err)
	}
	for _, name := range []string{"pincher", "amnion", "decapod"} {
		if path, _, err := mgr.VerifyAndResolve(name); err == nil {
			t.Fatalf("Manager MUST NEVER search PATH, but resolved %s to %q", name, path)
		}
	}
}

func TestDevModeExplicitDirAndManifestVerification(t *testing.T) {
	devDir := t.TempDir()
	binBytes := []byte("#!/bin/sh\necho dev-pincher\n")
	binPath := filepath.Join(devDir, binaryFilename("pincher"))
	if err := os.WriteFile(binPath, binBytes, 0o755); err != nil {
		t.Fatal(err)
	}

	mgr, err := NewManager(Options{Bundled: false, DevDir: devDir})
	if err != nil {
		t.Fatalf("NewManager dev: %v", err)
	}
	resolved, spec, err := mgr.VerifyAndResolve("pincher")
	if err != nil {
		t.Fatalf("VerifyAndResolve dev pincher: %v", err)
	}
	if resolved != binPath || spec.SHA256 != sha256Hex(binBytes) {
		t.Fatalf("unexpected dev resolution: path=%q spec=%+v", resolved, spec)
	}

	badManifest := Manifest{
		SchemaVersion:     ManifestSchemaVersion,
		DarkmatterVersion: "3.2.0-dev",
		Components: map[string]ComponentSpec{
			"pincher": {
				Version: "0.4.0",
				SHA256:  strings.Repeat("a", 64),
			},
		},
	}
	raw, _ := json.Marshal(badManifest)
	if err := os.WriteFile(filepath.Join(devDir, "manifest.json"), raw, 0o600); err != nil {
		t.Fatal(err)
	}
	if _, _, err := mgr.VerifyAndResolve("pincher"); err == nil {
		t.Fatalf("expected fail-closed mismatch when dev manifest SHA-256 differs")
	}
}

func TestBundleStatusPlatformAvailabilityTruthAndNoFabricatedChecksums(t *testing.T) {

	unconfMgr, err := NewManager(Options{Bundled: false})
	if err != nil {
		t.Fatalf("NewManager unconfigured: %v", err)
	}
	unconf := unconfMgr.Status()
	if unconf.HostOS != runtime.GOOS || unconf.HostArch != runtime.GOARCH {
		t.Fatalf("expected host %s/%s, got %s/%s", runtime.GOOS, runtime.GOARCH, unconf.HostOS, unconf.HostArch)
	}
	if !unconf.ExternalAgentHandoff.QualifiedSeparately || unconf.ExternalAgentHandoff.AutoSubstitutePATH {
		t.Fatalf("external agent handoff must be qualified separately with zero PATH substitution: %+v", unconf.ExternalAgentHandoff)
	}
	if len(unconf.PlatformAvailability) != 4 {
		t.Fatalf("expected 4 documented platform entries, got %d", len(unconf.PlatformAvailability))
	}
	for _, entry := range unconf.PlatformAvailability {
		if entry.ChecksumsVerified || entry.BundledComponentsIncluded || entry.ManifestDigest != "" {
			t.Fatalf("unconfigured build fabricated verified platform state: %+v", entry)
		}
	}

	opts, _ := makeSampleBundledOptions(t, t.TempDir())
	bundledMgr, err := NewManager(opts)
	if err != nil {
		t.Fatalf("NewManager bundled: %v", err)
	}
	st := bundledMgr.Status()
	if !st.PlatformSupported {
		t.Fatalf("expected native bundled build to be platform_supported")
	}
	if !st.NoticesAvailable || st.NoticesSHA256 != sha256Hex([]byte(opts.Notices)) {
		t.Fatalf("unexpected notices digest: available=%v sha=%q", st.NoticesAvailable, st.NoticesSHA256)
	}
	verifiedCount := 0
	for _, entry := range st.PlatformAvailability {
		if entry.OS == runtime.GOOS && entry.Arch == runtime.GOARCH {
			verifiedCount++
			if entry.Status != "bundled_verified" || !entry.ChecksumsVerified || !entry.BundledComponentsIncluded || entry.ManifestDigest != st.ManifestDigest {
				t.Fatalf("expected active platform %s/%s to be bundled_verified, got %+v", runtime.GOOS, runtime.GOARCH, entry)
			}
		} else {
			if entry.ChecksumsVerified || entry.BundledComponentsIncluded || entry.ManifestDigest != "" {
				t.Fatalf("non-host platform %s/%s MUST NOT carry fabricated checksums: %+v", entry.OS, entry.Arch, entry)
			}
		}
	}
	if verifiedCount != 1 {
		t.Fatalf("expected exactly 1 verified host platform entry, got %d", verifiedCount)
	}
}

func TestBundledFailsClosedOnPlatformMismatch(t *testing.T) {
	opts, _ := makeSampleBundledOptions(t, t.TempDir())
	if runtime.GOOS == "linux" {
		opts.Manifest.TargetOS = "darwin"
	} else {
		opts.Manifest.TargetOS = "linux"
	}
	mgr, err := NewManager(opts)
	if err != nil {
		t.Fatalf("NewManager mismatched platform: %v", err)
	}
	if _, _, err := mgr.VerifyAndResolve("pincher"); err == nil || !strings.Contains(err.Error(), "does not match host") {
		t.Fatalf("expected fail-closed platform mismatch error, got %v", err)
	}
	st := mgr.Status()
	if st.PlatformSupported {
		t.Fatalf("expected PlatformSupported=false on mismatched platform")
	}
	for _, name := range ComponentNames() {
		cs := st.Components[name]
		if cs.Available || cs.Verified {
			t.Fatalf("mismatched platform component %s must be unavailable/unverified: %+v", name, cs)
		}
	}
	for _, entry := range st.PlatformAvailability {
		if entry.ChecksumsVerified || entry.ManifestDigest != "" {
			t.Fatalf("mismatched platform bundle must not claim verified checksums: %+v", entry)
		}
	}
}

func TestComponentNamesReturnsDefensiveCopy(t *testing.T) {
	first := ComponentNames()
	if len(first) != 3 || first[0] != "pincher" || first[1] != "amnion" || first[2] != "decapod" {
		t.Fatalf("unexpected canonical component order: %v", first)
	}
	first[0] = "tampered"
	second := ComponentNames()
	if second[0] != "pincher" {
		t.Fatalf("ComponentNames returned mutable internal slice: %v", second)
	}
}

func TestBundledAndDevEmbeddedMemoriaMetadata(t *testing.T) {
	cacheRoot := t.TempDir()
	opts, _ := makeSampleBundledOptions(t, cacheRoot)
	decSpec := opts.Manifest.Components["decapod"]
	decSpec.Version = "0.201.2"
	decSpec.EmbeddedMemoria = "0.2.0"
	opts.Manifest.Components["decapod"] = decSpec

	mgr, err := NewManager(opts)
	if err != nil {
		t.Fatalf("NewManager with embedded_memoria: %v", err)
	}
	_, resolvedSpec, err := mgr.VerifyAndResolve("decapod")
	if err != nil {
		t.Fatalf("VerifyAndResolve(decapod): %v", err)
	}
	if resolvedSpec.EmbeddedMemoria != "0.2.0" {
		t.Fatalf("VerifyAndResolve embedded_memoria = %q, want 0.2.0", resolvedSpec.EmbeddedMemoria)
	}

	st := mgr.Status()
	decStatus := st.Components["decapod"]
	if decStatus.EmbeddedMemoria != "0.2.0" {
		t.Fatalf("Status().Components[decapod].EmbeddedMemoria = %q, want 0.2.0", decStatus.EmbeddedMemoria)
	}
	rawJSON, err := json.Marshal(st)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(rawJSON), `"embedded_memoria":"0.2.0"`) {
		t.Fatalf("expected embedded_memoria in marshaled BundleStatus JSON, got: %s", string(rawJSON))
	}

	// Dev mode manifest.json also propagates embedded_memoria cleanly.
	devDir := t.TempDir()
	decBytes := []byte("#!/bin/sh\necho dev-decapod\n")
	if err := os.WriteFile(filepath.Join(devDir, binaryFilename("decapod")), decBytes, 0o755); err != nil {
		t.Fatal(err)
	}
	devManifest := Manifest{
		SchemaVersion:     ManifestSchemaVersion,
		DarkmatterVersion: "5.2.0-dev",
		Components: map[string]ComponentSpec{
			"decapod": {
				Version:         "0.201.2",
				Commit:          "f08c404346e0c3ca112fd5fff91ae60675886337",
				SHA256:          sha256Hex(decBytes),
				License:         "MIT",
				EmbeddedMemoria: "0.2.0",
			},
		},
	}
	devManifestRaw, _ := json.Marshal(devManifest)
	if err := os.WriteFile(filepath.Join(devDir, "manifest.json"), devManifestRaw, 0o600); err != nil {
		t.Fatal(err)
	}
	devMgr, err := NewManager(Options{Bundled: false, DevDir: devDir})
	if err != nil {
		t.Fatal(err)
	}
	_, devSpec, err := devMgr.VerifyAndResolve("decapod")
	if err != nil {
		t.Fatalf("dev VerifyAndResolve(decapod): %v", err)
	}
	if devSpec.EmbeddedMemoria != "0.2.0" {
		t.Fatalf("dev embedded_memoria = %q, want 0.2.0", devSpec.EmbeddedMemoria)
	}
}
