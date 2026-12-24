package workstation

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

type stubAdapterProber struct {
	goos     string
	goarch   string
	paths    map[string]string
	env      map[string]string
	cmdOuts  map[string][]byte
	cmdErrs  map[string]error
}

func (s stubAdapterProber) GOOS() string   { return s.goos }
func (s stubAdapterProber) GOARCH() string { return s.goarch }
func (s stubAdapterProber) Getenv(k string) string {
	return s.env[k]
}
func (s stubAdapterProber) LookPath(file string) (string, error) {
	if p, ok := s.paths[file]; ok && p != "" {
		return p, nil
	}
	return "", errors.New("not found")
}
func (s stubAdapterProber) RunCommand(_ context.Context, name string, args ...string) ([]byte, error) {
	key := filepath.Base(name) + " " + strings.Join(args, " ")
	if err, ok := s.cmdErrs[key]; ok {
		return s.cmdOuts[key], err
	}
	if out, ok := s.cmdOuts[key]; ok {
		return out, nil
	}
	return nil, errors.New("unmocked command: " + key)
}

func createTempExecutionGitRepo(t *testing.T) (repoDir, rev1, rev2 string) {
	t.Helper()
	repoDir = t.TempDir()
	runGit := func(args ...string) string {
		t.Helper()
		cmd := exec.Command("git", append([]string{"-c", "commit.gpgsign=false"}, args...)...)
		cmd.Dir = repoDir
		cmd.Env = append(os.Environ(),
			"GIT_AUTHOR_NAME=Layer Test",
			"GIT_AUTHOR_EMAIL=layer@example.invalid",
			"GIT_COMMITTER_NAME=Layer Test",
			"GIT_COMMITTER_EMAIL=layer@example.invalid",
			"GIT_AUTHOR_DATE=2026-12-24T12:00:00Z",
			"GIT_COMMITTER_DATE=2026-12-24T12:00:00Z",
		)
		out, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, string(out))
		}
		return strings.TrimSpace(string(out))
	}
	write := func(rel, content string) {
		t.Helper()
		full := filepath.Join(repoDir, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(full, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	runGit("init", "-b", "main")
	write("go.mod", "module example.invalid/layerbench\n\ngo 1.24\n")
	write("internal/pkg/lib.go", "package pkg\n\nfunc Version() string { return \"v1\" }\n")
	// Add several fixture files to measure realistic immutable layer bytes
	for i := 0; i < 16; i++ {
		write(fmt.Sprintf("internal/fixture/mod_%02d.go", i), fmt.Sprintf("package fixture\n\nconst Mod%02d = %q\n", i, strings.Repeat("x", 2048)))
	}
	// Plant forbidden live files in working dir (untracked) to verify immutable layer & fresh worktree NEVER clone them!
	write(".env", "API_KEY=DARKMATTER_SECRET_CANARY_NEVER_CLONE\n")
	write(".decapod/data/decapod.db", "fake-mutable-custody-db")
	write("conversations/agent_chat.jsonl", `{"role":"user","text":"private conversation"}`)

	runGit("add", "go.mod", "internal/")
	runGit("commit", "-m", "base revision v1")
	rev1 = runGit("rev-parse", "HEAD")

	write("internal/pkg/lib.go", "package pkg\n\nfunc Version() string { return \"v2\" }\n")
	runGit("add", "internal/pkg/lib.go")
	runGit("commit", "-m", "advance base revision v2")
	rev2 = runGit("rev-parse", "HEAD")
	return repoDir, rev1, rev2
}

func TestRuntimeAdapterLiveProbesMacOSHonestyAndNoDowngrade127(t *testing.T) {
	// 1. macOS with podman binary installed but Linux VM stopped -> unavailable, macOS VM accounted, zero downgrade
	invStopped := InventoryRuntimeAdaptersWithProber(context.Background(), stubAdapterProber{
		goos:   "darwin",
		goarch: "arm64",
		paths:  map[string]string{"git": "/usr/bin/git", "podman": "/opt/homebrew/bin/podman"},
		cmdErrs: map[string]error{
			"podman info --format {{json .}}": errors.New("cannot connect to Podman machine"),
		},
	})
	var oci RuntimeAdapterProfile
	var k8s RuntimeAdapterProfile
	for _, a := range invStopped.Adapters {
		if a.ID == AdapterOCIConfined {
			oci = a
		}
		if a.ID == AdapterRemoteK8s {
			k8s = a
		}
	}
	if oci.Available || oci.Status != "unavailable" || !oci.RequiresLinuxVMOnMacOS || !oci.LinuxVMAccounted || oci.ProbeStatus != "binary_present_daemon_stopped" {
		t.Fatalf("expected honest macOS stopped OCI VM probe, got %+v", oci)
	}
	if k8s.Available || k8s.AutoClusterProvision || k8s.Status != "unsupported_unconfigured" {
		t.Fatalf("expected unconfigured remote k8s with zero auto-provisioning, got %+v", k8s)
	}

	// Denied isolation boundary MUST NEVER silently fall back to host_process
	dec := EvaluateAdapterAdmission(AdapterOCIConfined, invStopped)
	if dec.Admitted || dec.FallbackOccurred || dec.SelectedAdapter != "" {
		t.Fatalf("denied oci_confined must fail closed without downgrade: %+v", dec)
	}

	// 2. macOS with live rootless Podman machine + explicitly authorized remote K8s
	invLive := InventoryRuntimeAdaptersWithProber(context.Background(), stubAdapterProber{
		goos:   "darwin",
		goarch: "arm64",
		paths:  map[string]string{"git": "/usr/bin/git", "podman": "/opt/homebrew/bin/podman", "kubectl": "/opt/homebrew/bin/kubectl"},
		env: map[string]string{
			"DARKMATTER_AUTHORIZED_REMOTE_K8S_CONTEXT":    "prod-readonly-ctx",
			"DARKMATTER_AUTHORIZED_REMOTE_K8S_NAMESPACE":  "agents-ns",
			"DARKMATTER_AUTHORIZED_REMOTE_K8S_AUTHORIZED": "true",
		},
		cmdOuts: map[string][]byte{
			"podman info --format {{json .}}":                                             []byte(`{"host":{"security":{"rootless":true},"os":"linux"}}`),
			"kubectl --context prod-readonly-ctx auth can-i create pods -n agents-ns":     []byte("yes\n"),
		},
	})
	decOCI := EvaluateAdapterAdmission(AdapterOCIConfined, invLive)
	decK8s := EvaluateAdapterAdmission(AdapterRemoteK8s, invLive)
	if !decOCI.Admitted || decOCI.SelectedAdapter != AdapterOCIConfined || !decK8s.Admitted || decK8s.SelectedAdapter != AdapterRemoteK8s {
		t.Fatalf("expected live OCI and authorized K8s admission, got oci=%+v k8s=%+v", decOCI, decK8s)
	}
}

func TestExecutionLayersNegativeControlsIsolationAndCleanup127(t *testing.T) {
	ctx := context.Background()
	repoDir, rev1, rev2 := createTempExecutionGitRepo(t)
	now := time.Date(2026, 12, 24, 10, 0, 0, 0, time.UTC)

	mgr := NewExecutionLayerManager(t.TempDir()).WithNowFunc(func() time.Time { return now })
	inv := RuntimeAdapterInventory{
		SchemaVersion: RuntimeAdaptersSchemaVersion,
		HostOS:        "darwin",
		HostArch:      "arm64",
		Adapters: []RuntimeAdapterProfile{
			{ID: AdapterHostProcess, Available: true, Supported: true, Status: "ready"},
			{ID: AdapterOCIConfined, Available: false, Supported: true, Status: "unavailable"},
		},
	}
	tools := map[string]string{"go": "go1.24", "git": "2.48"}

	// 1. Cold launch builds immutable layer + fresh worktree + fresh authority (never inherits .env / custody / conversations!)
	att1, err := mgr.PrepareAttempt(ctx, repoDir, AttemptIsolationPolicy{
		AttemptID:             "att-1",
		WorkloadID:            "wl-1",
		RepoID:                "repo-bench",
		RequestedAdapter:      AdapterHostProcess,
		RequiredBaseRevision:  rev1,
		RequiredToolVersions:  tools,
		LayerTTL:              30 * time.Minute,
		ExternalEffectTargets: []string{"db:staging-shared"},
	}, inv)
	if err != nil {
		t.Fatalf("cold PrepareAttempt: %v", err)
	}
	if att1.WarmHit || att1.Authority.InheritedFromLayer || att1.Authority.InheritedCredentials ||
		att1.Authority.InheritedConversation || att1.Authority.InheritedMutableCustody || att1.Authority.InheritedProcessState {
		t.Fatalf("cold attempt invariants violated: %+v", att1)
	}
	for _, forbidden := range []string{".env", ".decapod/data/decapod.db", "conversations/agent_chat.jsonl"} {
		if _, err := os.Stat(filepath.Join(att1.WorktreePath, filepath.FromSlash(forbidden))); err == nil {
			t.Fatalf("fresh attempt worktree MUST NOT inherit %s", forbidden)
		}
	}

	// 2. Shared non-disposable external target conflict MUST refuse concurrent execution!
	if _, err := mgr.PrepareAttempt(ctx, repoDir, AttemptIsolationPolicy{
		AttemptID:             "att-conflict",
		RepoID:                "repo-bench",
		RequestedAdapter:      AdapterHostProcess,
		RequiredBaseRevision:  rev1,
		RequiredToolVersions:  tools,
		ExpectedLayerDigest:   att1.LayerDigest,
		ExternalEffectTargets: []string{"db:staging-shared"},
	}, inv); !errors.Is(err, ErrSharedExternalTargetConflict) {
		t.Fatalf("expected ErrSharedExternalTargetConflict, got %v", err)
	}

	// 3. Warm launch with distinct disposable target succeeds with fresh worktree & fresh authority token!
	att2, err := mgr.PrepareAttempt(ctx, repoDir, AttemptIsolationPolicy{
		AttemptID:             "att-2",
		RepoID:                "repo-bench",
		RequestedAdapter:      AdapterHostProcess,
		RequiredBaseRevision:  rev1,
		RequiredToolVersions:  tools,
		ExpectedLayerDigest:   att1.LayerDigest,
		ExternalEffectTargets: []string{"disposable:fixture-2"},
	}, inv)
	if err != nil {
		t.Fatalf("warm PrepareAttempt: %v", err)
	}
	if !att2.WarmHit || att2.WorktreePath == att1.WorktreePath || att2.Authority.AttemptTokenID == att1.Authority.AttemptTokenID {
		t.Fatalf("warm reuse must allocate fresh worktree and fresh authority token: att1=%+v att2=%+v", att1, att2)
	}

	// 4. Negative Control — Denied isolation boundary (oci_confined unavailable -> ZERO downgrade to host_process)
	if _, err := mgr.PrepareAttempt(ctx, repoDir, AttemptIsolationPolicy{
		AttemptID:            "att-denied-iso",
		RepoID:               "repo-bench",
		RequestedAdapter:     AdapterOCIConfined,
		RequiredBaseRevision: rev1,
		RequiredToolVersions: tools,
	}, inv); !errors.Is(err, ErrIsolationBoundaryDenied) {
		t.Fatalf("expected ErrIsolationBoundaryDenied, got %v", err)
	}

	// 5. Negative Control — Changed base revision against pinned warm layer fails closed!
	if _, err := mgr.PrepareAttempt(ctx, repoDir, AttemptIsolationPolicy{
		AttemptID:            "att-rev-changed",
		RepoID:               "repo-bench",
		RequestedAdapter:     AdapterHostProcess,
		RequiredBaseRevision: rev2,
		RequiredToolVersions: tools,
		ExpectedLayerDigest:  att1.LayerDigest,
	}, inv); !errors.Is(err, ErrLayerBaseRevisionMismatch) {
		t.Fatalf("expected ErrLayerBaseRevisionMismatch, got %v", err)
	}

	// 6. Negative Control — Stale cache/template (advance clock past TTL) fails closed!
	now = now.Add(2 * time.Hour)
	if _, err := mgr.PrepareAttempt(ctx, repoDir, AttemptIsolationPolicy{
		AttemptID:            "att-stale",
		RepoID:               "repo-bench",
		RequestedAdapter:     AdapterHostProcess,
		RequiredBaseRevision: rev1,
		RequiredToolVersions: tools,
		ExpectedLayerDigest:  att1.LayerDigest,
	}, inv); !errors.Is(err, ErrLayerStale) {
		t.Fatalf("expected ErrLayerStale, got %v", err)
	}
	// Restore clock for corruption test
	now = time.Date(2026, 12, 24, 10, 5, 0, 0, time.UTC)

	// 7. Negative Control — Corrupted layer digest fails closed!
	layerKey := layerLookupKey("repo-bench", rev1, tools)
	corruptTarget := filepath.Join(mgr.layers[layerKey].BaselinePath, "go.mod")
	_ = makeTreeWritable(mgr.layers[layerKey].BaselinePath)
	if err := os.WriteFile(corruptTarget, []byte("module tampered\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := mgr.PrepareAttempt(ctx, repoDir, AttemptIsolationPolicy{
		AttemptID:            "att-corrupt",
		RepoID:               "repo-bench",
		RequestedAdapter:     AdapterHostProcess,
		RequiredBaseRevision: rev1,
		RequiredToolVersions: tools,
		ExpectedLayerDigest:  att1.LayerDigest,
	}, inv); !errors.Is(err, ErrLayerCorrupted) {
		t.Fatalf("expected ErrLayerCorrupted, got %v", err)
	}

	// 8. Negative Control — Post-cancellation cleanup removes worktree, temp state, and unlocks target!
	rep1, existed := mgr.CleanupAttempt(ctx, "att-1")
	if !existed || !rep1.WorktreeRemoved || !rep1.TempStateRemoved || !rep1.TargetsReleased || !rep1.AuthorityRevoked || len(rep1.ResidualPaths) != 0 {
		t.Fatalf("cleanup verification failed: %+v", rep1)
	}
	if _, err := os.Stat(att1.WorktreePath); !os.IsNotExist(err) {
		t.Fatalf("worktree path still exists after cleanup: %s", att1.WorktreePath)
	}
	_, _ = mgr.CleanupAttempt(ctx, "att-2")
}

func TestColdVsWarmEmpiricalMeasurementHarness127(t *testing.T) {
	repoDir, rev1, _ := createTempExecutionGitRepo(t)
	report, err := RunColdVsWarmBenchmark(context.Background(), repoDir, "repo-bench", rev1, 3)
	if err != nil {
		t.Fatalf("RunColdVsWarmBenchmark: %v", err)
	}
	if report.SchemaVersion != ColdWarmBenchSchemaVersion || len(report.Samples) != 6 {
		t.Fatalf("unexpected benchmark report: %+v", report)
	}
	if report.ColdLaunchMs <= 0 || report.WarmLaunchMs <= 0 || report.DiskLayerBytes <= 0 || report.DiskMutableDeltaBytes <= 0 {
		t.Fatalf("expected positive real measurements, got %+v", report)
	}
	if report.ColdTimeToFirstQualifiedActionMs < report.ColdLaunchMs || report.WarmTimeToFirstQualifiedActionMs < report.WarmLaunchMs {
		t.Fatalf("TTFA must be >= launch latency: %+v", report)
	}
	for _, s := range report.Samples {
		if !s.CleanupVerified {
			t.Fatalf("sample %+v failed post-attempt cleanup verification", s)
		}
	}
	t.Logf("EMPIRICAL_127 host=%s/%s cold_launch_ms=%.2f warm_launch_ms=%.2f cold_ttfa_ms=%.2f warm_ttfa_ms=%.2f disk_layer_bytes=%d disk_mutable_delta_bytes=%d cold_cpu_ms=%.2f warm_cpu_ms=%.2f peak_rss_kb=%d",
		report.HostOS, report.HostArch, report.ColdLaunchMs, report.WarmLaunchMs,
		report.ColdTimeToFirstQualifiedActionMs, report.WarmTimeToFirstQualifiedActionMs,
		report.DiskLayerBytes, report.DiskMutableDeltaBytes, report.ColdCPUMs, report.WarmCPUMs, report.PeakRSSKB)
}
