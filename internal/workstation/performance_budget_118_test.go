package workstation

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
)

func TestPerformanceCollectorZeroOverheadAndPrivacySafeExport118(t *testing.T) {
	col := NewPerformanceCollector(false)
	if col.Enabled() {
		t.Fatal("expected PerformanceCollector disabled by default")
	}

	// Disabled fast path must execute with zero heap allocations and record zero samples.
	allocs := testing.AllocsPerRun(100, func() {
		col.RecordOperation("snapshot", 12*time.Millisecond)
		col.RecordOperation("/secret/path/user/repo", 5*time.Millisecond)
	})
	if allocs != 0 {
		t.Fatalf("expected 0 allocs/op when performance collector disabled, got %.2f", allocs)
	}

	snapDisabled := col.Snapshot(ResourceSnapshotInput{Goroutines: runtime.NumGoroutine()})
	if snapDisabled.OptInEnabled {
		t.Fatal("expected opt_in_enabled=false when disabled")
	}
	if len(snapDisabled.Latencies) != 0 {
		t.Fatalf("expected 0 recorded latencies when disabled, got %+v", snapDisabled.Latencies)
	}
	if _, err := SanitizePerformanceExport(snapDisabled, nil, nil); !errors.Is(err, ErrPerformanceOptInRequired) {
		t.Fatalf("expected ErrPerformanceOptInRequired when disabled, got %v", err)
	}

	// Enable local opt-in instrumentation and record > maxPerfSamplesPerCategory samples.
	col.SetEnabled(true)
	for i := 1; i <= 300; i++ {
		col.RecordOperation("snapshot", time.Duration(i)*100*time.Microsecond)
	}
	// Arbitrary path-like categories must fold to "other" so paths never become map keys.
	col.RecordOperation("/Users/alice/private/repo?token=ghp_12345678901234567890", 4*time.Millisecond)
	col.RecordBackpressureReject()
	col.RecordSampledObservation(12)
	col.RecordCoalescedEvents(7)
	col.RecordDroppedEvents(3)
	col.RecordLateEvents(2)
	col.RecordDeduplicatedSpans(15)
	col.RecordStalledSourceDegradation()
	col.UpdateDiskFootprint(1024 * 100)
	col.UpdateDiskFootprint(1024 * 140)

	rss := int64(32 * 1024 * 1024)
	fds := 14
	snap := col.Snapshot(ResourceSnapshotInput{
		RSSBytes:               &rss,
		HeapAllocBytes:         8 * 1024 * 1024,
		HeapInuseBytes:         12 * 1024 * 1024,
		Goroutines:             runtime.NumGoroutine(),
		OpenFDs:                &fds,
		ActiveChildProcesses:   1,
		ActiveTerminalSessions: 1,
		HotCache:               CacheStats{Hits: 40, Misses: 5, Evictions: 2},
		EventBus:               EventBusStats{Dropped: 4, RetentionEvictions: 1},
		SceneCacheEntries:      3,
		SSEActiveStreams:       1,
		SnapshotInflight:       0,
	})

	if !snap.OptInEnabled || !snap.LocalOnly || snap.TelemetryUpload {
		t.Fatalf("unexpected local opt-in header flags: %+v", snap)
	}
	if snap.ResidentCollectorSpawned || snap.DuplicateCacheCreated {
		t.Fatalf("must never spawn resident collector or duplicate cache: %+v", snap)
	}
	if snap.Latencies["snapshot"].Count != maxPerfSamplesPerCategory {
		t.Fatalf("expected bounded ring size %d, got %d", maxPerfSamplesPerCategory, snap.Latencies["snapshot"].Count)
	}
	if _, leaked := snap.Latencies["/Users/alice/private/repo?token=ghp_12345678901234567890"]; leaked {
		t.Fatal("raw category leaked into latency map keys")
	}
	if snap.Latencies["other"].Count != 1 {
		t.Fatalf("expected unknown category folded to 'other', got %+v", snap.Latencies["other"])
	}
	if snap.Resources.DiskDeltaBytes != 40*1024 {
		t.Fatalf("expected disk_delta_bytes=40960, got %d", snap.Resources.DiskDeltaBytes)
	}
	if snap.EventsAndBackpressure.DroppedEvents != 7 || snap.EventsAndBackpressure.BackpressureRejects != 1 || snap.EventsAndBackpressure.DeduplicatedSpans != 15 {
		t.Fatalf("unexpected flow metrics: %+v", snap.EventsAndBackpressure)
	}
	if snap.SecurityAndProof.ProofStatusAlteredUnderBackpressure || snap.SecurityAndProof.PrivilegeAlteredUnderBackpressure || snap.SecurityAndProof.SecurityIsolationAlteredUnderBackpressure {
		t.Fatalf("security/proof invariants under backpressure violated: %+v", snap.SecurityAndProof)
	}

	raw, err := SanitizePerformanceExport(snap, nil, func(b []byte) (bool, string) { return false, "" })
	if err != nil {
		t.Fatalf("SanitizePerformanceExport failed: %v", err)
	}
	text := string(raw)
	for _, forbidden := range []string{"/Users/", "/home/", "ghp_", "alice", "\u2014"} {
		if strings.Contains(text, forbidden) {
			t.Fatalf("sanitized performance export leaked forbidden token %q: %s", forbidden, text)
		}
	}

	// Fail-closed verification: secret gate block or redaction diff must refuse export.
	if _, err := SanitizePerformanceExport(snap, nil, func([]byte) (bool, string) { return true, "canary_match" }); !errors.Is(err, ErrPerformanceExportSecretBlocked) {
		t.Fatalf("expected ErrPerformanceExportSecretBlocked on scanFn trigger, got %v", err)
	}
	if _, err := SanitizePerformanceExport(snap, func(s string) string { return s + "[REDACTED]" }, nil); !errors.Is(err, ErrPerformanceExportSecretBlocked) {
		t.Fatalf("expected ErrPerformanceExportSecretBlocked on redact diff, got %v", err)
	}

	// Reset clears samples and counters cleanly.
	col.Reset()
	afterReset := col.Snapshot(ResourceSnapshotInput{})
	if len(afterReset.Latencies) != 0 || afterReset.EventsAndBackpressure.BackpressureRejects != 0 {
		t.Fatalf("expected clean state after Reset, got %+v", afterReset)
	}
}

func TestPerformanceBudgetQualificationArtifactContract118(t *testing.T) {
	jsonPath := filepath.Join("..", "..", "docs", "qualification", "performance-budget-118.json")
	mdPath := filepath.Join("..", "..", "docs", "qualification", "performance-budget-118.md")

	rawJSON, err := os.ReadFile(jsonPath)
	if err != nil {
		t.Fatalf("missing performance qualification JSON artifact %s: %v", jsonPath, err)
	}
	rawMD, err := os.ReadFile(mdPath)
	if err != nil {
		t.Fatalf("missing performance qualification Markdown artifact %s: %v", mdPath, err)
	}

	home, _ := os.UserHomeDir()
	for label, body := range map[string]string{"json": string(rawJSON), "md": string(rawMD)} {
		if home != "" && strings.Contains(body, home) {
			t.Fatalf("%s artifact leaked host home path", label)
		}
		if perfHomePathRe.MatchString(body) {
			t.Fatalf("%s artifact leaked absolute user home path", label)
		}
		if strings.Contains(body, "\u2014") {
			t.Fatalf("%s artifact contains disallowed U+2014 em-dash", label)
		}
		low := strings.ToLower(body)
		for _, banned := range []string{"propodus", "stripe_secret", "sk_live_", "ghp_"} {
			if strings.Contains(low, banned) {
				t.Fatalf("%s artifact contains forbidden token %q", label, banned)
			}
		}
	}

	var doc struct {
		SchemaVersion            string `json:"schema_version"`
		SyntheticOnly            bool   `json:"synthetic_only"`
		RealBuiltBinary          bool   `json:"real_built_binary"`
		RealHeadlessChromeCDP    bool   `json:"real_headless_chrome_cdp"`
		SimulatedRenderingOnly   bool   `json:"simulated_rendering_only"`
		TelemetryUpload          bool   `json:"telemetry_upload"`
		ResidentCollectorSpawned bool   `json:"resident_collector_spawned"`
		DuplicateCacheCreated    bool   `json:"duplicate_cache_created"`
		Invariants               struct {
			ProofStatusAlteredUnderBackpressure       bool `json:"proof_status_altered_under_backpressure"`
			PrivilegeAlteredUnderBackpressure         bool `json:"privilege_altered_under_backpressure"`
			SecurityIsolationAlteredUnderBackpressure bool `json:"security_isolation_altered_under_backpressure"`
			NoFabricatedZeros                         bool `json:"no_fabricated_zeros"`
			NoExtrapolatedCapacity                    bool `json:"no_extrapolated_capacity"`
		} `json:"invariants"`
		StagedScaleEnvelope []struct {
			Stage     string `json:"stage"`
			RepoCount int    `json:"repo_count"`
			Status    string `json:"status"`
		} `json:"staged_scale_envelope"`
		CrossHarness130Comparison struct {
			TotalSpans             int  `json:"total_spans"`
			ActiveWindowLimit      int  `json:"active_window_limit"`
			NoAlwaysOnCollector    bool `json:"no_always_on_collector"`
			NoFabricatedZeros      bool `json:"no_fabricated_zeros"`
			KnownSourceCoverageCnt int  `json:"known_source_coverage_count"`
		} `json:"cross_harness_130_comparison"`
		UnverifiedOrHardwareOnly []struct {
			ID     string `json:"id"`
			Status string `json:"status"`
		} `json:"unverified_or_hardware_only"`
	}
	if err := json.Unmarshal(rawJSON, &doc); err != nil {
		t.Fatalf("invalid qualification JSON: %v", err)
	}
	if doc.SchemaVersion != "darkmatter.performance_budget_qualification.v1" {
		t.Fatalf("unexpected schema_version %q", doc.SchemaVersion)
	}
	if !doc.SyntheticOnly || !doc.RealBuiltBinary || !doc.RealHeadlessChromeCDP || doc.SimulatedRenderingOnly {
		t.Fatalf("expected real built binary + real Chrome CDP synthetic run, got %+v", doc)
	}
	if doc.TelemetryUpload || doc.ResidentCollectorSpawned || doc.DuplicateCacheCreated {
		t.Fatalf("forbidden daemon/cache/telemetry flag true: %+v", doc)
	}
	if doc.Invariants.ProofStatusAlteredUnderBackpressure || doc.Invariants.PrivilegeAlteredUnderBackpressure || doc.Invariants.SecurityIsolationAlteredUnderBackpressure {
		t.Fatalf("backpressure invariants violated: %+v", doc.Invariants)
	}
	if !doc.Invariants.NoFabricatedZeros || !doc.Invariants.NoExtrapolatedCapacity {
		t.Fatalf("honesty invariants missing: %+v", doc.Invariants)
	}
	seenRepos := map[int]bool{}
	for _, st := range doc.StagedScaleEnvelope {
		seenRepos[st.RepoCount] = true
	}
	for _, want := range []int{1, 10, 550, 4000} {
		if !seenRepos[want] {
			t.Fatalf("missing staged capacity envelope tier for %d repos", want)
		}
	}
	if doc.CrossHarness130Comparison.TotalSpans < 25000 || !doc.CrossHarness130Comparison.NoAlwaysOnCollector || !doc.CrossHarness130Comparison.NoFabricatedZeros || doc.CrossHarness130Comparison.KnownSourceCoverageCnt < 1 {
		t.Fatalf("incomplete #130 comparison block: %+v", doc.CrossHarness130Comparison)
	}
	foundGUIOnly := false
	for _, item := range doc.UnverifiedOrHardwareOnly {
		if item.ID == "native_macos_gpu_metal_powermetrics" && item.Status == "UNVERIFIED_GUI_ONLY" {
			foundGUIOnly = true
		}
	}
	if !foundGUIOnly {
		t.Fatalf("expected explicit UNVERIFIED_GUI_ONLY record for native_macos_gpu_metal_powermetrics, got %+v", doc.UnverifiedOrHardwareOnly)
	}
}
