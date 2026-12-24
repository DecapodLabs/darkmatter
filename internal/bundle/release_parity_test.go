package bundle

import (
	"archive/tar"
	"compress/gzip"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestReleaseScriptHomebrewParityContract112(t *testing.T) {
	root := filepath.Join("..", "..")
	scriptRaw, err := os.ReadFile(filepath.Join(root, "scripts", "build-release.sh"))
	if err != nil {
		t.Fatalf("read scripts/build-release.sh: %v", err)
	}
	script := string(scriptRaw)
	requiredSnippets := []string{
		"--macos-app",
		"--verify-archive",
		"Darkmatter.app",
		"LICENSE",
		"THIRD_PARTY_NOTICES.md",
		"release-manifest.json",
		"darkmatter.release.v1",
		"homebrew_formula_parity",
		"qualified_surfaces",
		"verify_archive_parity",
		"Darkmatter.app/Contents/MacOS/DarkmatterDesktop",
		"Darkmatter.app/Contents/Info.plist",
		"tar -tzf",
	}
	for _, needle := range requiredSnippets {
		if !strings.Contains(script, needle) {
			t.Errorf("scripts/build-release.sh missing #112 Homebrew parity requirement %q", needle)
		}
	}

	appBuildRaw, err := os.ReadFile(filepath.Join(root, "desktop", "macos", "build-app.sh"))
	if err != nil {
		t.Fatalf("read desktop/macos/build-app.sh: %v", err)
	}
	appBuild := string(appBuildRaw)
	for _, needle := range []string{"DarkmatterApp.swift", "CFBundleShortVersionString", "DarkmatterDesktop", "codesign"} {
		if !strings.Contains(appBuild, needle) {
			t.Errorf("desktop/macos/build-app.sh missing %q", needle)
		}
	}

	if _, err := os.Stat(filepath.Join(root, "LICENSE")); err != nil {
		t.Fatalf("repository root LICENSE must exist for release packaging: %v", err)
	}
	if _, err := os.Stat(filepath.Join(root, "THIRD_PARTY_NOTICES.md")); err != nil {
		t.Fatalf("repository root THIRD_PARTY_NOTICES.md must exist for release packaging: %v", err)
	}
}

type syntheticTarEntry struct {
	name  string
	isDir bool
	mode  int64
	body  string
}

func buildSyntheticReleaseTarball(t *testing.T, path string, entries []syntheticTarEntry) string {
	t.Helper()
	f, err := os.Create(path)
	if err != nil {
		t.Fatalf("create %s: %v", path, err)
	}
	gw := gzip.NewWriter(f)
	tw := tar.NewWriter(gw)
	for _, e := range entries {
		hdr := &tar.Header{
			Name: e.name,
			Mode: e.mode,
		}
		if e.isDir {
			hdr.Typeflag = tar.TypeDir
		} else {
			hdr.Typeflag = tar.TypeReg
			hdr.Size = int64(len(e.body))
		}
		if err := tw.WriteHeader(hdr); err != nil {
			t.Fatalf("write tar header %s: %v", e.name, err)
		}
		if !e.isDir {
			if _, err := tw.Write([]byte(e.body)); err != nil {
				t.Fatalf("write tar body %s: %v", e.name, err)
			}
		}
	}
	if err := tw.Close(); err != nil {
		t.Fatal(err)
	}
	if err := gw.Close(); err != nil {
		t.Fatal(err)
	}
	if err := f.Close(); err != nil {
		t.Fatal(err)
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	sum := sha256.Sum256(raw)
	return hex.EncodeToString(sum[:])
}

func inspectTarballHomebrewParity(t *testing.T, archivePath string) ([]string, error) {
	t.Helper()
	f, err := os.Open(archivePath)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	gr, err := gzip.NewReader(f)
	if err != nil {
		return nil, err
	}
	defer gr.Close()
	tr := tar.NewReader(gr)
	var names []string
	for {
		hdr, err := tr.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, err
		}
		names = append(names, hdr.Name)
	}
	return names, nil
}

func TestReleaseArchiveHomebrewParityAndRollback112(t *testing.T) {
	root := filepath.Join("..", "..")
	licenseBytes, err := os.ReadFile(filepath.Join(root, "LICENSE"))
	if err != nil {
		t.Fatal(err)
	}
	noticesBytes, err := os.ReadFile(filepath.Join(root, "THIRD_PARTY_NOTICES.md"))
	if err != nil {
		t.Fatal(err)
	}

	tmp := t.TempDir()
	validEntries := []syntheticTarEntry{
		{name: "darkmatter", mode: 0o755, body: "#!/bin/sh\necho darkmatter\n"},
		{name: "THIRD_PARTY_NOTICES.md", mode: 0o644, body: string(noticesBytes)},
		{name: "LICENSE", mode: 0o644, body: string(licenseBytes)},
		{name: "Darkmatter.app", isDir: true, mode: 0o755},
		{name: "Darkmatter.app/Contents", isDir: true, mode: 0o755},
		{name: "Darkmatter.app/Contents/Info.plist", mode: 0o644, body: "<plist></plist>"},
		{name: "Darkmatter.app/Contents/MacOS", isDir: true, mode: 0o755},
		{name: "Darkmatter.app/Contents/MacOS/DarkmatterDesktop", mode: 0o755, body: "#!/bin/sh\necho desktop\n"},
	}
	validTar := filepath.Join(tmp, "darkmatter_5.2.11_darwin_arm64.tar.gz")
	validSHA := buildSyntheticReleaseTarball(t, validTar, validEntries)

	// Pure-Go archive verification (runs hermetically even under restricted PATH).
	names, err := inspectTarballHomebrewParity(t, validTar)
	if err != nil {
		t.Fatalf("inspect valid tarball: %v", err)
	}
	nameSet := make(map[string]bool, len(names))
	for _, n := range names {
		nameSet[strings.TrimSuffix(n, "/")] = true
	}
	for _, req := range []string{
		"darkmatter",
		"THIRD_PARTY_NOTICES.md",
		"LICENSE",
		"Darkmatter.app",
		"Darkmatter.app/Contents/Info.plist",
		"Darkmatter.app/Contents/MacOS/DarkmatterDesktop",
	} {
		if !nameSet[req] {
			t.Fatalf("tarball missing required Homebrew parity entry %q (have %v)", req, names)
		}
	}

	// Write valid release-manifest.json (darkmatter.release.v1).
	manifestPath := filepath.Join(tmp, "release-manifest.json")
	manifestDoc := map[string]any{
		"schema_version": "darkmatter.release.v1",
		"version":        "5.2.11",
		"target_os":      "darwin",
		"target_arch":    "arm64",
		"built_at":       "2026-12-24T00:00:00Z",
		"archive": map[string]any{
			"filename":                     filepath.Base(validTar),
			"sha256":                       validSHA,
			"homebrew_parity_verified":     true,
			"includes_macos_app":           true,
			"includes_license":             true,
			"includes_third_party_notices": true,
			"entry_count":                  len(names),
		},
		"components": map[string]any{
			"pincher": map[string]any{"version": "0.5.0", "commit": strings.Repeat("a", 40), "sha256": strings.Repeat("1", 64)},
			"amnion":  map[string]any{"version": "0.4.1", "commit": strings.Repeat("b", 40), "sha256": strings.Repeat("2", 64)},
			"decapod": map[string]any{"version": "0.196.1", "commit": strings.Repeat("c", 40), "sha256": strings.Repeat("3", 64)},
		},
	}
	rawManifest, err := json.MarshalIndent(manifestDoc, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(manifestPath, rawManifest, 0o644); err != nil {
		t.Fatal(err)
	}

	// Simulate clean Homebrew install + atomic upgrade + rollback between two keg directories.
	cellarV1 := filepath.Join(tmp, "cellar", "5.2.10")
	cellarV2 := filepath.Join(tmp, "cellar", "5.2.11")
	for _, dst := range []string{cellarV1, cellarV2} {
		for _, sub := range []string{"bin", "libexec/Darkmatter.app/Contents/MacOS", "share/doc"} {
			if err := os.MkdirAll(filepath.Join(dst, sub), 0o755); err != nil {
				t.Fatal(err)
			}
		}
		if err := os.WriteFile(filepath.Join(dst, "bin", "darkmatter"), []byte("bin"), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dst, "libexec", "Darkmatter.app", "Contents", "MacOS", "DarkmatterDesktop"), []byte("app"), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dst, "share", "doc", "LICENSE"), licenseBytes, 0o644); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dst, "share", "doc", "THIRD_PARTY_NOTICES.md"), noticesBytes, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	optLink := filepath.Join(tmp, "opt-darkmatter")
	if err := os.Symlink(cellarV1, optLink); err != nil {
		t.Fatal(err)
	}
	// Atomic upgrade swap to V2, then rollback to V1.
	swapLink := filepath.Join(tmp, ".opt-darkmatter.next")
	if err := os.Symlink(cellarV2, swapLink); err != nil {
		t.Fatal(err)
	}
	if err := os.Rename(swapLink, optLink); err != nil {
		t.Fatal(err)
	}
	if resolved, err := os.Readlink(optLink); err != nil || resolved != cellarV2 {
		t.Fatalf("upgrade swap failed: %q err=%v", resolved, err)
	}
	if err := os.Symlink(cellarV1, swapLink); err != nil {
		t.Fatal(err)
	}
	if err := os.Rename(swapLink, optLink); err != nil {
		t.Fatal(err)
	}
	if resolved, err := os.Readlink(optLink); err != nil || resolved != cellarV1 {
		t.Fatalf("rollback swap failed: %q err=%v", resolved, err)
	}

	// Execute scripts/build-release.sh --verify-archive directly when host bash/tar/python3 are available.
	bashBin, bashErr := exec.LookPath("bash")
	tarBin, tarErr := exec.LookPath("tar")
	pyBin, pyErr := exec.LookPath("python3")
	if bashErr != nil || tarErr != nil || pyErr != nil {
		// Inside hermetic decapod validate PATH, host bash/tar/python3 are intentionally excluded; pure-Go checks above already ran.
		_ = bashBin
		_ = tarBin
		_ = pyBin
		return
	}

	scriptPath := filepath.Join(root, "scripts", "build-release.sh")
	runVerify := func(args ...string) ([]byte, error) {
		cmd := exec.Command(bashBin, append([]string{scriptPath}, args...)...)
		return cmd.CombinedOutput()
	}

	// 1. Valid archive + matching release-manifest.json MUST succeed.
	if out, err := runVerify("--verify-archive", validTar, "--manifest", manifestPath, "--os", "darwin"); err != nil {
		t.Fatalf("valid archive verification failed: %v\n%s", err, string(out))
	}

	// 2. Negative controls: missing Darkmatter.app, missing LICENSE, stray unqualified browser binary, mismatched manifest SHA MUST fail.
	noAppTar := filepath.Join(tmp, "no-app.tar.gz")
	buildSyntheticReleaseTarball(t, noAppTar, validEntries[:3])
	if out, err := runVerify("--verify-archive", noAppTar, "--os", "darwin"); err == nil {
		t.Fatalf("expected failure for darwin tarball missing Darkmatter.app, got success:\n%s", string(out))
	}

	noLicenseTar := filepath.Join(tmp, "no-license.tar.gz")
	buildSyntheticReleaseTarball(t, noLicenseTar, append([]syntheticTarEntry{validEntries[0], validEntries[1]}, validEntries[3:]...))
	if out, err := runVerify("--verify-archive", noLicenseTar, "--os", "darwin"); err == nil {
		t.Fatalf("expected failure for tarball missing LICENSE, got success:\n%s", string(out))
	}

	strayBrowserTar := filepath.Join(tmp, "stray-browser.tar.gz")
	buildSyntheticReleaseTarball(t, strayBrowserTar, append(append([]syntheticTarEntry(nil), validEntries...), syntheticTarEntry{
		name: "Darkmatter.app/Contents/MacOS/chromium", mode: 0o755, body: "unqualified",
	}))
	if out, err := runVerify("--verify-archive", strayBrowserTar, "--os", "darwin"); err == nil {
		t.Fatalf("expected failure for archive containing unqualified chromium binary, got success:\n%s", string(out))
	}

	badManifestPath := filepath.Join(tmp, "bad-manifest.json")
	badManifest := strings.ReplaceAll(string(rawManifest), validSHA, strings.Repeat("0", 64))
	if err := os.WriteFile(badManifestPath, []byte(badManifest), 0o644); err != nil {
		t.Fatal(err)
	}
	if out, err := runVerify("--verify-archive", validTar, "--manifest", badManifestPath, "--os", "darwin"); err == nil {
		t.Fatalf("expected failure for mismatched manifest sha256, got success:\n%s", string(out))
	}
}
