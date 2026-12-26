package workstation

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/DecapodLabs/darkmatter/internal/tui"
	"github.com/DecapodLabs/darkmatter/web"
)

type keyboardQual119Scenario struct {
	ID            string `json:"id"`
	Category      string `json:"category"`
	Status        string `json:"status"`
	Enforcement   string `json:"enforcement"`
	MeasuredProof string `json:"measured_proof"`
}

type keyboardQual119Residual struct {
	ID     string `json:"id"`
	Status string `json:"status"`
	Detail string `json:"detail"`
}

type keyboardQual119Report struct {
	SchemaVersion                  string                    `json:"schema_version"`
	CommandSystemSchema            string                    `json:"command_system_schema"`
	Issue                          string                    `json:"issue"`
	SyntheticOnly                  bool                      `json:"synthetic_only"`
	AllAutomatedScenariosPassed    bool                      `json:"all_automated_scenarios_passed"`
	SingleGlobalListenerVerified   bool                      `json:"single_global_listener_verified"`
	FocusSafetyRegressionPassed    bool                      `json:"focus_safety_regression_passed"`
	SharedFrontendAllowlistUntouch bool                      `json:"shared_frontend_allowlist_untouched"`
	Scenarios                      []keyboardQual119Scenario `json:"scenarios"`
	HonestResidualUnverified       []keyboardQual119Residual `json:"honest_residual_unverified"`
}

func TestKeyboardCommandQualification119ArtifactsAndInvariants(t *testing.T) {
	repoRoot := filepath.Clean(filepath.Join("..", ".."))

	// 1. Verify repeatable qualification artifacts exist, parse cleanly, and contain zero private leakage.
	jsonPath := filepath.Join(repoRoot, "docs", "qualification", "keyboard-119.json")
	mdPath := filepath.Join(repoRoot, "docs", "qualification", "keyboard-119.md")

	rawJSON, err := os.ReadFile(jsonPath)
	if err != nil {
		t.Fatalf("read %s: %v", jsonPath, err)
	}
	rawMD, err := os.ReadFile(mdPath)
	if err != nil {
		t.Fatalf("read %s: %v", mdPath, err)
	}

	var report keyboardQual119Report
	if err := json.Unmarshal(rawJSON, &report); err != nil {
		t.Fatalf("unmarshal keyboard-119.json: %v", err)
	}

	if report.SchemaVersion != "darkmatter.keyboard_command_qualification.v1" {
		t.Fatalf("unexpected schema_version: %q", report.SchemaVersion)
	}
	if report.Issue != "DecapodLabs/darkmatter#119" {
		t.Fatalf("unexpected issue: %q", report.Issue)
	}
	if !report.SyntheticOnly {
		t.Fatalf("qualification receipt must declare synthetic_only=true")
	}
	if !report.AllAutomatedScenariosPassed {
		t.Fatalf("all_automated_scenarios_passed must be true")
	}
	if !report.SingleGlobalListenerVerified {
		t.Fatalf("single_global_listener_verified must be true")
	}
	if !report.FocusSafetyRegressionPassed {
		t.Fatalf("focus_safety_regression_passed must be true")
	}
	if !report.SharedFrontendAllowlistUntouch {
		t.Fatalf("shared_frontend_allowlist_untouched must be true")
	}
	if len(report.Scenarios) < 8 {
		t.Fatalf("expected at least 8 automated scenarios, got %d", len(report.Scenarios))
	}
	seenIDs := map[string]bool{}
	for _, s := range report.Scenarios {
		if s.Status != "PASS" {
			t.Fatalf("scenario %s status=%q, want PASS", s.ID, s.Status)
		}
		seenIDs[s.ID] = true
	}
	for _, req := range []string{
		"scen_1_command_registry_palette_and_remap_collisions",
		"scen_3_target_hints_200_overlap_prefix_free_authorized_only",
		"scen_4_backtick_literal_input_ime_layouts_flight_and_os_shortcuts",
		"scen_7_single_global_listener_authority",
		"scen_8_focus_safety_across_agent_sessions_popovers_and_voice_ptt",
	} {
		if !seenIDs[req] {
			t.Fatalf("missing required qualification scenario %q", req)
		}
	}

	hasManualAT := false
	for _, res := range report.HonestResidualUnverified {
		if res.Status == "UNVERIFIED_MANUAL_AT" && strings.TrimSpace(res.Detail) != "" {
			hasManualAT = true
		}
	}
	if !hasManualAT {
		t.Fatalf("qualification report must honestly mark physical AT/VoiceOver manual check as UNVERIFIED_MANUAL_AT")
	}

	// Ensure markdown receipt matches schema and zero private commercial tokens leaked
	combined := strings.ToLower(string(rawJSON) + "\n" + string(rawMD))
	for _, forbidden := range []string{"propodus", "stripe", "supabase", "cloudflare", "/users/"} {
		if strings.Contains(combined, forbidden) {
			t.Fatalf("qualification artifacts must not contain private token %q", forbidden)
		}
	}
	if !strings.Contains(string(rawMD), "darkmatter.keyboard_command_qualification.v1") || !strings.Contains(string(rawMD), "UNVERIFIED_MANUAL_AT") {
		t.Fatalf("keyboard-119.md missing schema or UNVERIFIED_MANUAL_AT disclosure")
	}

	// 2. Verify embedded web/morphogenesis/workstation_commands.js has zero raw HTML / script-eval sinks.
	cmdBytes, err := web.Assets.ReadFile("morphogenesis/workstation_commands.js")
	if err != nil {
		t.Fatalf("embedded morphogenesis/workstation_commands.js missing: %v", err)
	}
	cmdSrc := string(cmdBytes)
	for _, sink := range []string{"innerHTML", "outerHTML", "insertAdjacentHTML", "document.write(", "eval(", "new Function(", "\u2014"} {
		if strings.Contains(cmdSrc, sink) {
			t.Fatalf("workstation_commands.js must not contain unsafe sink or em-dash %q", sink)
		}
	}
	for _, requiredSymbol := range []string{
		"verifyPrefixFreeHints",
		"classifyKeyboardEvent",
		"attachGlobalKeyboardAuthority",
		"authorizeSessionInput",
		"switchAttention",
		"confirmFocusHandoff",
		"startVoicePushToTalk",
		"renderCommandPaletteOverlay",
		"renderContextKeyGuideOverlay",
		"renderFocusRecipientStatusPill",
	} {
		if !strings.Contains(cmdSrc, requiredSymbol) {
			t.Fatalf("workstation_commands.js missing required #119 symbol %q", requiredSymbol)
		}
	}

	// 3. Verify IsolatedBrowserManager in macOS host NEVER injects keyboard-hijacking scripts into untrusted pages.
	swiftPath := filepath.Join(repoRoot, "desktop", "macos", "DarkmatterApp.swift")
	swiftBytes, err := os.ReadFile(swiftPath)
	if err != nil {
		t.Fatalf("read DarkmatterApp.swift: %v", err)
	}
	swiftSrc := string(swiftBytes)
	isoStart := strings.Index(swiftSrc, "final class IsolatedBrowserManager")
	isoEnd := strings.Index(swiftSrc, "final class WorkspaceWindow")
	if isoStart < 0 || isoEnd <= isoStart {
		t.Fatalf("unable to locate IsolatedBrowserManager section in DarkmatterApp.swift")
	}
	isoSection := swiftSrc[isoStart:isoEnd]
	for _, forbidden := range []string{"addUserScript", "evaluateJavaScript"} {
		if strings.Contains(isoSection, forbidden) {
			t.Fatalf("IsolatedBrowserManager must not inject keyboard listeners into untrusted pages (%q found)", forbidden)
		}
	}

	// 4. Verify Go TUI shares Vim movement keybindings (j/k/h/l, g/G) consistently with #119.
	cases := []struct {
		in   string
		want tui.Key
	}{
		{"j", tui.KeyDown},
		{"k", tui.KeyUp},
		{"h", tui.KeyPrevView},
		{"l", tui.KeyNextView},
		{"g", tui.KeyTop},
		{"G", tui.KeyBottom},
	}
	for _, tc := range cases {
		got, n := tui.ParseKey([]byte(tc.in))
		if n != 1 || got != tc.want {
			t.Fatalf("tui.ParseKey(%q) = (%v, %d), want (%v, 1)", tc.in, got, n, tc.want)
		}
	}
}
