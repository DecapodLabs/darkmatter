package bundle

import (
	"archive/tar"
	"compress/gzip"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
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

func TestRuntimeFreshnessContractAndUpstreamLatestGate(t *testing.T) {
	root := filepath.Join("..", "..")
	freshnessPath := filepath.Join(root, "scripts", "check-runtime-freshness.sh")
	buildPath := filepath.Join(root, "scripts", "build-release.sh")

	freshRaw, err := os.ReadFile(freshnessPath)
	if err != nil {
		t.Fatalf("read scripts/check-runtime-freshness.sh: %v", err)
	}
	freshScript := string(freshRaw)
	for _, needle := range []string{
		"--allow-embedded-decapod-skew",
		"--check-upstream-latest",
		"--memoria-version",
		"--decapod-embedded-memoria-version",
		"MEMORIA_VERSION",
		"embedded_memoria",
		"DecapodLabs/decapod",
		"DecapodLabs/pincher",
		"DecapodLabs/amnion",
		"DecapodLabs/memoria",
		"darkmatter.runtime_freshness.v1",
	} {
		if !strings.Contains(freshScript, needle) {
			t.Errorf("scripts/check-runtime-freshness.sh missing required contract snippet %q", needle)
		}
	}

	buildRaw, err := os.ReadFile(buildPath)
	if err != nil {
		t.Fatalf("read scripts/build-release.sh: %v", err)
	}
	buildScript := string(buildRaw)
	for _, needle := range []string{
		"MEMORIA_VERSION",
		"--decapod-embedded-memoria-version",
		"--allow-embedded-decapod-skew",
		"--check-upstream-latest",
		`"embedded_memoria"`,
	} {
		if !strings.Contains(buildScript, needle) {
			t.Errorf("scripts/build-release.sh missing required runtime freshness snippet %q", needle)
		}
	}

	// Execute live scripts when host bash/python3 are available (under hermetic decapod validate PATH, pure-Go checks above already ran).
	bashBin, bashErr := exec.LookPath("bash")
	pyBin, pyErr := exec.LookPath("python3")
	if bashErr != nil || pyErr != nil {
		_ = bashBin
		_ = pyBin
		return
	}

	runFreshness := func(args ...string) (map[string]any, int) {
		t.Helper()
		cmd := exec.Command(bashBin, append([]string{freshnessPath}, args...)...)
		out, err := cmd.CombinedOutput()
		code := 0
		if err != nil {
			if ee, ok := err.(*exec.ExitError); ok {
				code = ee.ExitCode()
			} else {
				t.Fatalf("run check-runtime-freshness.sh: %v\n%s", err, string(out))
			}
		}
		var doc map[string]any
		if uErr := json.Unmarshal(out, &doc); uErr != nil {
			t.Fatalf("decode freshness JSON (exit=%d): %v\n%s", code, uErr, string(out))
		}
		return doc, code
	}

	baseArgs := []string{
		"--pincher-version", "0.5.0",
		"--pincher-commit", "f3ca0e3479a1492189364f5e26f2d8d30a8e23b0",
		"--amnion-version", "0.4.1",
		"--amnion-commit", "31fe12adf4152125f826808122aa54b341bc3aa4",
		"--decapod-version", "0.201.2",
		"--decapod-commit", "f08c404346e0c3ca112fd5fff91ae60675886337",
		"--memoria-version", "0.2.0",
	}

	// 1. Embedded Decapod skew MUST fail closed by default.
	skewDoc, skewCode := runFreshness(append(append([]string(nil), baseArgs...), "--pincher-embedded-decapod-version", "0.185.0")...)
	if skewCode != 2 || skewDoc["status"] != "blocked" {
		t.Fatalf("expected exit=2 blocked on embedded_decapod skew, got exit=%d doc=%+v", skewCode, skewDoc)
	}

	// 2. Opt-in --allow-embedded-decapod-skew allows explicit local debugging.
	allowDoc, allowCode := runFreshness(append(append([]string(nil), baseArgs...), "--pincher-embedded-decapod-version", "0.185.0", "--allow-embedded-decapod-skew")...)
	if allowCode != 0 || allowDoc["status"] != "ok" {
		t.Fatalf("expected exit=0 ok with --allow-embedded-decapod-skew, got exit=%d doc=%+v", allowCode, allowDoc)
	}

	// 3. Matching embedded_decapod + valid MEMORIA_VERSION passes cleanly without skew override.
	okArgs := append(append([]string(nil), baseArgs...), "--pincher-embedded-decapod-version", "0.201.2")
	okDoc, okCode := runFreshness(okArgs...)
	if okCode != 0 || okDoc["status"] != "ok" {
		t.Fatalf("expected exit=0 ok for aligned pins, got exit=%d doc=%+v", okCode, okDoc)
	}
	comps, _ := okDoc["components"].(map[string]any)
	decComp, _ := comps["decapod"].(map[string]any)
	memComp, _ := comps["memoria"].(map[string]any)
	if decComp["embedded_memoria"] != "0.2.0" || memComp["version"] != "0.2.0" || memComp["shipped_via"] != "decapod" {
		t.Fatalf("unexpected memoria tracking in freshness payload: decapod=%+v memoria=%+v", decComp, memComp)
	}

	// 4. Invalid MEMORIA_VERSION fails closed.
	badMemDoc, badMemCode := runFreshness(
		"--pincher-version", "0.5.0",
		"--pincher-commit", "f3ca0e3479a1492189364f5e26f2d8d30a8e23b0",
		"--pincher-embedded-decapod-version", "0.201.2",
		"--amnion-version", "0.4.1",
		"--amnion-commit", "31fe12adf4152125f826808122aa54b341bc3aa4",
		"--decapod-version", "0.201.2",
		"--decapod-commit", "f08c404346e0c3ca112fd5fff91ae60675886337",
		"--memoria-version", "latest",
	)
	if badMemCode != 2 || badMemDoc["status"] != "blocked" {
		t.Fatalf("expected exit=2 blocked for non-semver MEMORIA_VERSION, got exit=%d doc=%+v", badMemCode, badMemDoc)
	}

	// 5. Hermetic --check-upstream-latest against mock GitHub Releases API.
	latestTags := map[string]string{
		"/repos/DecapodLabs/decapod/releases/latest": "v0.201.2",
		"/repos/DecapodLabs/pincher/releases/latest": "v0.5.0",
		"/repos/DecapodLabs/amnion/releases/latest":  "v0.4.1",
		"/repos/DecapodLabs/memoria/releases/latest": "v0.2.0",
	}
	failUpstream := false
	mockGitHub := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if failUpstream {
			http.Error(w, "upstream failure", http.StatusInternalServerError)
			return
		}
		tag, ok := latestTags[r.URL.Path]
		if !ok {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{"tag_name": tag})
	}))
	defer mockGitHub.Close()

	// 5a. All 4 pins at latest -> exit 0.
	upOKDoc, upOKCode := runFreshness(append(append([]string(nil), okArgs...), "--check-upstream-latest", "--upstream-api-base", mockGitHub.URL)...)
	if upOKCode != 0 || upOKDoc["status"] != "ok" || upOKDoc["upstream_latest_checked"] != true {
		t.Fatalf("expected exit=0 ok when all pins match upstream latest, got exit=%d doc=%+v", upOKCode, upOKDoc)
	}

	// 5b. Older pinned Memoria (0.2.0 < 0.3.0) -> fail closed exit 2.
	latestTags["/repos/DecapodLabs/memoria/releases/latest"] = "v0.3.0"
	upStaleDoc, upStaleCode := runFreshness(append(append([]string(nil), okArgs...), "--check-upstream-latest", "--upstream-api-base", mockGitHub.URL)...)
	if upStaleCode != 2 || upStaleDoc["status"] != "blocked" {
		t.Fatalf("expected exit=2 blocked when memoria pin is older than upstream latest, got exit=%d doc=%+v", upStaleCode, upStaleDoc)
	}
	latestTags["/repos/DecapodLabs/memoria/releases/latest"] = "v0.2.0"

	// 5c. Upstream API HTTP 500 -> fail closed exit 2.
	failUpstream = true
	upErrDoc, upErrCode := runFreshness(append(append([]string(nil), okArgs...), "--check-upstream-latest", "--upstream-api-base", mockGitHub.URL)...)
	if upErrCode != 2 || upErrDoc["status"] != "blocked" {
		t.Fatalf("expected exit=2 blocked on upstream API failure, got exit=%d doc=%+v", upErrCode, upErrDoc)
	}
	failUpstream = false

	// 5d. scripts/build-release.sh --check-freshness propagates --check-upstream-latest and --decapod-embedded-memoria-version.
	cmd := exec.Command(bashBin, buildPath,
		"--check-freshness",
		"--pincher-embedded-decapod-version", "0.201.2",
		"--decapod-embedded-memoria-version", "0.2.0",
		"--check-upstream-latest",
		"--upstream-api-base", mockGitHub.URL,
	)
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("build-release.sh --check-freshness --check-upstream-latest failed: %v\n%s", err, string(out))
	}
}
