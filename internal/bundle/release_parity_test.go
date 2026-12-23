package bundle

import (
	"os"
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
		"Darkmatter.app",
		"LICENSE",
		"THIRD_PARTY_NOTICES.md",
		"release-manifest.json",
		"darkmatter.release.v1",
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
}
