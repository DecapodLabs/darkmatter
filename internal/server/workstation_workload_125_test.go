package server

import (
	"bytes"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"os/exec"
	"path/filepath"
	"syscall"
	"testing"
	"time"

	"github.com/DecapodLabs/darkmatter/internal/terminal"
	"github.com/DecapodLabs/darkmatter/internal/workstation"
)

func TestWorkstationWorkloadIdentityLifecycleAndCrossRestartReconciliation125(t *testing.T) {
	repoDir := t.TempDir()
	statePath := filepath.Join(t.TempDir(), "workstation-workloads.json")
	now := time.Date(2026, 12, 25, 17, 0, 0, 0, time.UTC)
	boot := "boot-http-125"
	holdFIFO := filepath.Join(t.TempDir(), "hold.fifo")
	if err := syscall.Mkfifo(holdFIFO, 0o600); err != nil {
		t.Fatalf("mkfifo: %v", err)
	}
	holdTwoProcsCmd := `read _child < "$1" & read _parent < "$1"`
	holdOneProcCmd := `read _parent < "$1"`

	mgr1 := terminal.NewManager(terminal.ManagerOptions{
		Enabled:      true,
		RepoResolver: testTermResolver{"alpha": repoDir},
		DefaultShell: "/bin/sh",
	})
	defer mgr1.Close()

	rec1 := workstation.NewWorkloadReconciler().
		WithNowFunc(func() time.Time { return now }).
		WithBootIDFunc(func() string { return boot }).
		WithLimits(4, 16).
		WithStatePath(statePath)

	srv1 := httptest.NewServer(NewHandler(Options{
		Provider:           &FixtureProvider{},
		TerminalManager:    mgr1,
		WorkloadReconciler: rec1,
		Version:            "5.4.0-workload-125",
	}))
	defer srv1.Close()

	mintToken := func(baseURL string) string {
		t.Helper()
		resp, err := http.Post(baseURL+"/api/v1/workstation/session", "application/json", nil)
		if err != nil {
			t.Fatal(err)
		}
		defer resp.Body.Close()
		var body struct {
			Token string `json:"token"`
		}
		if err := json.NewDecoder(resp.Body).Decode(&body); err != nil || body.Token == "" {
			t.Fatalf("failed to mint workstation token: err=%v body=%+v", err, body)
		}
		return body.Token
	}

	doJSON := func(method, url, token string, payload any) (int, map[string]any) {
		t.Helper()
		var rdr *bytes.Reader
		if payload != nil {
			b, err := json.Marshal(payload)
			if err != nil {
				t.Fatal(err)
			}
			rdr = bytes.NewReader(b)
		} else {
			rdr = bytes.NewReader(nil)
		}
		req, err := http.NewRequest(method, url, rdr)
		if err != nil {
			t.Fatal(err)
		}
		if payload != nil {
			req.Header.Set("Content-Type", "application/json")
		}
		req.Header.Set(WorkstationTokenHeader, token)
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer resp.Body.Close()
		var out map[string]any
		_ = json.NewDecoder(resp.Body).Decode(&out)
		return resp.StatusCode, out
	}

	tok1 := mintToken(srv1.URL)

	// 1. Create live PTY session and register workload with deterministic identity
	stCode, termCreated := doJSON(http.MethodPost, srv1.URL+"/api/v1/terminal/sessions", tok1, map[string]any{
		"repo_id": "alpha",
		"command": "/bin/sh",
		"args":    []string{"-c", holdTwoProcsCmd, "_", holdFIFO},
	})
	if stCode != http.StatusCreated {
		t.Fatalf("expected 201 creating terminal, got %d %+v", stCode, termCreated)
	}
	sessMap := termCreated["session"].(map[string]any)
	sid := sessMap["session_id"].(string)
	livePGID := int(sessMap["pgid"].(float64))

	stCode, wlCreated := doJSON(http.MethodPost, srv1.URL+"/api/v1/workstation/workloads", tok1, map[string]any{
		"repo_id":               "alpha",
		"canonical_repo_root":   repoDir,
		"task_id":               "feat_125_http",
		"attempt_id":            "att-http-1",
		"logical_occurrence_id": "occ-125",
		"session_id":            sid,
		"worker_id":             "worker-alpha",
		"revision_sha":          "a92bc95b582925ed536deaf25c3360e960941958",
		"kind":                  "local_human_shell",
		"requested_adapter":     "host_process",
		"desired_state":         "running",
		"restart_policy":        "never",
	})
	if stCode != http.StatusCreated {
		t.Fatalf("expected 201 creating workload, got %d %+v", stCode, wlCreated)
	}
	wlObj := wlCreated["workload"].(map[string]any)
	wlSpec := wlObj["spec"].(map[string]any)
	wlID := wlSpec["workload_id"].(string)
	if wlID == "" || wlCreated["grants_authority"] != false || wlCreated["establishes_verified_complete"] != false {
		t.Fatalf("unexpected workload create payload: %+v", wlCreated)
	}

	// Repeated polls preserve stable identity (repo/task/attempt/occurrence/revision) and report running+ready
	for i := 0; i < 2; i++ {
		code, listResp := doJSON(http.MethodGet, srv1.URL+"/api/v1/workstation/workloads?repo=alpha", tok1, nil)
		if code != http.StatusOK || listResp["local_scheduler_created"] != false || listResp["local_lease_authority_created"] != false {
			t.Fatalf("poll %d unexpected status=%d body=%+v", i, code, listResp)
		}
		items := listResp["workloads"].([]any)
		if len(items) != 1 {
			t.Fatalf("expected 1 workload, got %d", len(items))
		}
		item := items[0].(map[string]any)
		sp := item["spec"].(map[string]any)
		if sp["workload_id"] != wlID || sp["repo_id"] != "alpha" || sp["task_id"] != "feat_125_http" || sp["attempt_id"] != "att-http-1" {
			t.Fatalf("identity drifted across poll %d: %+v", i, sp)
		}
		if item["observed_state"] != workstation.ObservedRunning || item["readiness"] != workstation.ReadinessReady {
			t.Fatalf("expected running+ready on poll %d, got %+v", i, item)
		}
	}

	// Explicit POST /cancel transitions to canceled and reaps full PGID (0 orphan descendants)
	code, cancelResp := doJSON(http.MethodPost, srv1.URL+"/api/v1/workstation/workloads/"+wlID+"/cancel", tok1, map[string]any{
		"repo_id": "alpha",
		"reason":  "explicit_http_cancel",
	})
	if code != http.StatusOK || cancelResp["cleanup_verified"] != true || int(cancelResp["orphan_descendants"].(float64)) != 0 {
		t.Fatalf("expected clean cancel with 0 orphans, got %d %+v", code, cancelResp)
	}
	if cancelResp["workload"].(map[string]any)["observed_state"] != workstation.ObservedCanceled {
		t.Fatalf("expected observed_state=canceled, got %+v", cancelResp)
	}
	if err := syscall.Kill(-livePGID, 0); !errors.Is(err, syscall.ESRCH) {
		t.Fatalf("expected canceled PTY PGID %d reaped to ESRCH, got %v", livePGID, err)
	}

	// 2. Bounded retry cap via HTTP POST /retry (1 allowed, 2nd returns 409 max_retries_exhausted)
	code, _ = doJSON(http.MethodPost, srv1.URL+"/api/v1/workstation/workloads", tok1, map[string]any{
		"workload_id":       "wl-http-retry",
		"repo_id":           "alpha",
		"task_id":           "task-retry-http",
		"kind":              "local_human_shell",
		"requested_adapter": "host_process",
		"restart_policy":    "on_failure_safe_only",
		"max_retries":       1,
	})
	if code != http.StatusCreated {
		t.Fatalf("register retry workload: got %d", code)
	}
	code, evRes := doJSON(http.MethodPost, srv1.URL+"/api/v1/workstation/workloads/wl-http-retry/events", tok1, map[string]any{
		"seq":            1,
		"observed_state": "failed",
		"exit_code":      1,
		"exit_reason":    "transient_io",
	})
	if code != http.StatusOK || evRes["applied"] != true {
		t.Fatalf("apply failed event: %d %+v", code, evRes)
	}
	code, retry1 := doJSON(http.MethodPost, srv1.URL+"/api/v1/workstation/workloads/wl-http-retry/retry", tok1, map[string]any{"repo_id": "alpha", "worker_id": "w2"})
	if code != http.StatusOK || int(retry1["workload"].(map[string]any)["retries_used"].(float64)) != 1 {
		t.Fatalf("expected 1st retry 200, got %d %+v", code, retry1)
	}
	_, _ = doJSON(http.MethodPost, srv1.URL+"/api/v1/workstation/workloads/wl-http-retry/events", tok1, map[string]any{
		"seq":               2,
		"worker_id":         "w2",
		"worker_generation": 2,
		"observed_state":    "failed",
		"exit_code":         1,
		"exit_reason":       "transient_io_2",
	})
	code, retry2 := doJSON(http.MethodPost, srv1.URL+"/api/v1/workstation/workloads/wl-http-retry/retry", tok1, map[string]any{"repo_id": "alpha"})
	if code != http.StatusConflict || retry2["error"] != "workload_retry_blocked" || retry2["retry_blocked_reason"] != "max_retries_exhausted" {
		t.Fatalf("expected 409 max_retries_exhausted on 2nd retry, got %d %+v", code, retry2)
	}

	// 3. Deadline expiry transitions to failed/deadline_exceeded on /reconcile
	code, _ = doJSON(http.MethodPost, srv1.URL+"/api/v1/workstation/workloads", tok1, map[string]any{
		"workload_id":       "wl-http-deadline",
		"repo_id":           "alpha",
		"kind":              "observation_sync",
		"requested_adapter": "host_process",
		"deadline_at":       now.Add(-5 * time.Second).Format(time.RFC3339),
	})
	if code != http.StatusCreated {
		t.Fatalf("register deadline workload: got %d", code)
	}
	code, recResp := doJSON(http.MethodPost, srv1.URL+"/api/v1/workstation/workloads/reconcile", tok1, nil)
	if code != http.StatusOK || int(recResp["reconciliation"].(map[string]any)["deadline_exceeded"].(float64)) < 1 {
		t.Fatalf("expected deadline_exceeded in reconcile report, got %d %+v", code, recResp)
	}
	code, dlGet := doJSON(http.MethodGet, srv1.URL+"/api/v1/workstation/workloads/wl-http-deadline", tok1, nil)
	if code != http.StatusOK || dlGet["workload"].(map[string]any)["observed_state"] != workstation.ObservedFailed || dlGet["workload"].(map[string]any)["exit_reason"] != "deadline_exceeded" {
		t.Fatalf("expected failed/deadline_exceeded, got %d %+v", code, dlGet)
	}

	// 4. Cross-restart HTTP reconciliation: vanished PID -> interrupted; surviving detached child PGID -> orphaned -> scoped reap (0 orphans, unrelated host process untouched!)
	orphanCmd := exec.Command("/bin/sh", "-c", holdTwoProcsCmd, "_", holdFIFO)
	orphanCmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
	if err := orphanCmd.Start(); err != nil {
		t.Fatalf("start orphan cmd: %v", err)
	}
	defer func() {
		if orphanCmd.Process != nil {
			_ = syscall.Kill(-orphanCmd.Process.Pid, syscall.SIGKILL)
			_ = orphanCmd.Wait()
		}
	}()
	orphanPID := orphanCmd.Process.Pid

	unrelatedCmd := exec.Command("/bin/sh", "-c", holdOneProcCmd, "_", holdFIFO)
	unrelatedCmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
	if err := unrelatedCmd.Start(); err != nil {
		t.Fatalf("start unrelated cmd: %v", err)
	}
	defer func() {
		if unrelatedCmd.Process != nil {
			_ = syscall.Kill(-unrelatedCmd.Process.Pid, syscall.SIGKILL)
			_ = unrelatedCmd.Wait()
		}
	}()
	unrelatedPID := unrelatedCmd.Process.Pid

	// Register vanished, real-orphan, and PID-reused workloads on srv1 before stopping srv1
	code, _ = doJSON(http.MethodPost, srv1.URL+"/api/v1/workstation/workloads", tok1, map[string]any{
		"workload_id":       "wl-http-vanished",
		"repo_id":           "alpha",
		"kind":              "local_human_shell",
		"requested_adapter": "host_process",
		"process":           map[string]any{"pid": 999992, "pgid": 999992, "start_time": "Thu Jan 01 00:00:01 2026", "boot_id": boot},
	})
	if code != http.StatusCreated {
		t.Fatalf("register vanished: %d", code)
	}
	_, _ = doJSON(http.MethodPost, srv1.URL+"/api/v1/workstation/workloads/wl-http-vanished/events", tok1, map[string]any{"seq": 1, "observed_state": "running"})

	code, _ = doJSON(http.MethodPost, srv1.URL+"/api/v1/workstation/workloads", tok1, map[string]any{
		"workload_id":       "wl-http-orphan",
		"repo_id":           "alpha",
		"kind":              "local_human_shell",
		"requested_adapter": "host_process",
		"process":           map[string]any{"pid": orphanPID, "pgid": orphanPID, "command_hint": "sh", "boot_id": boot},
	})
	if code != http.StatusCreated {
		t.Fatalf("register orphan: %d", code)
	}
	_, _ = doJSON(http.MethodPost, srv1.URL+"/api/v1/workstation/workloads/wl-http-orphan/events", tok1, map[string]any{"seq": 1, "observed_state": "running"})

	code, _ = doJSON(http.MethodPost, srv1.URL+"/api/v1/workstation/workloads", tok1, map[string]any{
		"workload_id":       "wl-http-pid-reused",
		"repo_id":           "alpha",
		"kind":              "local_human_shell",
		"requested_adapter": "host_process",
		"process":           map[string]any{"pid": unrelatedPID, "pgid": unrelatedPID, "start_time": "Mon Jan 01 00:00:01 2024", "command_hint": "sh", "boot_id": boot},
	})
	if code != http.StatusCreated {
		t.Fatalf("register pid-reused: %d", code)
	}
	_, _ = doJSON(http.MethodPost, srv1.URL+"/api/v1/workstation/workloads/wl-http-pid-reused/events", tok1, map[string]any{"seq": 1, "observed_state": "running"})

	// Capacity exhaustion (active limit=4; we currently have 3 active -> 4th succeeds, 5th returns 429!)
	code, _ = doJSON(http.MethodPost, srv1.URL+"/api/v1/workstation/workloads", tok1, map[string]any{
		"workload_id":       "wl-cap-4",
		"repo_id":           "alpha",
		"kind":              "local_human_shell",
		"requested_adapter": "host_process",
	})
	if code != http.StatusCreated {
		t.Fatalf("expected 4th active workload 201, got %d", code)
	}
	code, capErr := doJSON(http.MethodPost, srv1.URL+"/api/v1/workstation/workloads", tok1, map[string]any{
		"workload_id":       "wl-cap-5-overflow",
		"repo_id":           "alpha",
		"kind":              "local_human_shell",
		"requested_adapter": "host_process",
	})
	if code != http.StatusTooManyRequests || capErr["error"] != "workload_capacity_exhausted" {
		t.Fatalf("expected 429 workload_capacity_exhausted on overflow, got %d %+v", code, capErr)
	}

	// Simulate crash/restart: spin up fresh server reading the exact same persisted observation statePath!
	srv1.Close()

	rec2 := workstation.NewWorkloadReconciler().
		WithNowFunc(func() time.Time { return now.Add(30 * time.Second) }).
		WithBootIDFunc(func() string { return boot }).
		WithStatePath(statePath)
	srv2 := httptest.NewServer(NewHandler(Options{
		Provider:           &FixtureProvider{},
		WorkloadReconciler: rec2,
		Version:            "5.4.0-workload-125",
	}))
	defer srv2.Close()
	tok2 := mintToken(srv2.URL)

	// Immediately after startup, vanished PID is interrupted (never running) and verified orphan PGID is orphaned!
	code, vanGet := doJSON(http.MethodGet, srv2.URL+"/api/v1/workstation/workloads/wl-http-vanished", tok2, nil)
	if code != http.StatusOK || vanGet["workload"].(map[string]any)["observed_state"] != workstation.ObservedInterrupted {
		t.Fatalf("expected vanished PID reconciled to interrupted after restart, got %d %+v", code, vanGet)
	}
	code, orphGet := doJSON(http.MethodGet, srv2.URL+"/api/v1/workstation/workloads/wl-http-orphan", tok2, nil)
	if code != http.StatusOK || orphGet["workload"].(map[string]any)["observed_state"] != workstation.ObservedOrphaned || orphGet["workload"].(map[string]any)["orphan_detected"] != true {
		t.Fatalf("expected surviving child PGID reconciled to orphaned after restart, got %d %+v", code, orphGet)
	}

	// Resources endpoint reflects truthful workloads summary
	code, resGet := doJSON(http.MethodGet, srv2.URL+"/api/v1/workstation/resources", tok2, nil)
	if code != http.StatusOK || int(resGet["workloads"].(map[string]any)["orphaned"].(float64)) < 1 {
		t.Fatalf("expected resources.workloads.orphaned >= 1, got %d %+v", code, resGet)
	}

	// Wrong-repo reap returns 403; PID-reuse reap returns 409 without touching unrelatedPID; valid-repo reap kills orphanPGID cleanly!
	code, _ = doJSON(http.MethodPost, srv2.URL+"/api/v1/workstation/workloads/wl-http-orphan/reap", tok2, map[string]any{"repo_id": "wrong-repo"})
	if code != http.StatusForbidden {
		t.Fatalf("expected 403 on wrong-repo orphan reap, got %d", code)
	}
	code, badReap := doJSON(http.MethodPost, srv2.URL+"/api/v1/workstation/workloads/wl-http-pid-reused/reap", tok2, map[string]any{"repo_id": "alpha"})
	if code != http.StatusConflict || badReap["error"] != "process_identity_unverified" || badReap["reaped"] != false {
		t.Fatalf("expected 409 process_identity_unverified on PID reuse, got %d %+v", code, badReap)
	}
	code, okReap := doJSON(http.MethodPost, srv2.URL+"/api/v1/workstation/workloads/wl-http-orphan/reap", tok2, map[string]any{"repo_id": "alpha", "reason": "operator_cleanup"})
	if code != http.StatusOK || okReap["reaped"] != true || int(okReap["orphan_descendants"].(float64)) != 0 || okReap["cleanup_verified"] != true {
		t.Fatalf("expected 200 clean orphan reap, got %d %+v", code, okReap)
	}
	_ = orphanCmd.Wait()
	if err := syscall.Kill(-orphanPID, 0); !errors.Is(err, syscall.ESRCH) {
		t.Fatalf("expected orphan PGID %d reaped to ESRCH, got %v", orphanPID, err)
	}
	if err := syscall.Kill(unrelatedPID, 0); err != nil {
		t.Fatalf("unrelated host process %d MUST stay alive, got %v", unrelatedPID, err)
	}
}
