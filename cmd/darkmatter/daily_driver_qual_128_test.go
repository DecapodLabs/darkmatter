package main

import (
	"bufio"
	"bytes"
	"database/sql"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/DecapodLabs/darkmatter/internal/server"
	_ "modernc.org/sqlite"
)

const qual128ChildEnv = "DARKMATTER_QUAL_128_CHILD_ARGS"

func TestDailyDriverBootToWorkQualification128(t *testing.T) {
	if rawArgs := os.Getenv(qual128ChildEnv); rawArgs != "" {
		var args []string
		if err := json.Unmarshal([]byte(rawArgs), &args); err != nil {
			fmt.Fprintf(os.Stderr, "qual128 child decode args: %v\n", err)
			os.Exit(2)
		}
		os.Exit(run(args))
	}

	// Build deterministic synthetic local repository with Git history, Decapod SQLite
	// custody tables, Amnion session row (Harness 1: codex), and snake_case Pincher
	// host observations (Harness 2: claude-code + unbound unknown-cost + revision mismatch).
	repoDir, c1, c2 := createDisposableQueryRepo(t)
	if err := os.WriteFile(filepath.Join(repoDir, ".gitignore"), []byte(".decapod/data/*\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	writeQueryGovernanceDB(t, repoDir, c2, "verified", "done")

	dbPath := filepath.Join(repoDir, ".decapod", "data", "decapod.db")
	db, err := sql.Open("sqlite", dbPath)
	if err != nil {
		t.Fatal(err)
	}
	_, err = db.Exec(`
		CREATE TABLE IF NOT EXISTS amnion_sessions (
			id TEXT PRIMARY KEY, repo_id TEXT, todo_ids_json TEXT, prompt TEXT,
			harness TEXT, model TEXT, state TEXT, run_id TEXT, created_at TEXT, updated_at TEXT
		);
		INSERT INTO amnion_sessions VALUES (
			'amn_qual_codex_1', '', '["todo_query_1"]', 'QUAL128_RAW_AMNION_PROMPT_SECRET',
			'codex', 'gpt-5.4', 'verified', 'run_qual_128', '2026-12-25T10:00:00Z', '2026-12-25T10:02:00Z'
		);
	`)
	if err != nil {
		db.Close()
		t.Fatal(err)
	}
	db.Close()

	syntheticGHToken := "ghp" + "_" + strings.Repeat("7", 36)
	pincherObs := fmt.Sprintf(`{
  "sessions": [
    {
      "session_id": "pincher_qual_claude_1",
      "harness": "claude-code",
      "adapter_id": "pincher.observation.v1",
      "adapter_kind": "pincher_observation",
      "provider": "anthropic",
      "model": "claude-sonnet-4-6",
      "repo_id": "querydemo",
      "task_id": "todo_query_1",
      "observed_revision": %q,
      "freshness": "observed",
      "started_at": "2026-12-25T10:03:00Z",
      "updated_at": "2026-12-25T10:05:00Z",
      "cost_basis": "included_subscription",
      "raw_conversation": "QUAL128_RAW_CONVERSATION_MUST_NEVER_LEAK",
      "hidden_reasoning": "QUAL128_HIDDEN_REASONING_MUST_NEVER_LEAK",
      "spans": [
        {
          "span_id": "q128_root",
          "kind": "model_call",
          "title": "Inspect boot-to-work boundary",
          "started_at": "2026-12-25T10:03:00Z",
          "seq": 1,
          "status": "ok",
          "duration_ms": 2100,
          "duration_quality": "observed",
          "input_tokens": 4100,
          "output_tokens": 620,
          "token_quality": "observed",
          "raw_prompt": "QUAL128_RAW_PROMPT_MUST_NEVER_LEAK"
        },
        {
          "span_id": "q128_child",
          "parent_span_id": "q128_root",
          "kind": "tool_call",
          "title": "Check secret scrubber %s",
          "started_at": "2026-12-25T10:03:05Z",
          "seq": 2,
          "status": "ok",
          "duration_ms": 900,
          "duration_quality": "observed",
          "tool_name": "go test"
        }
      ]
    },
    {
      "session_id": "pincher_qual_unknown_2",
      "harness": "claude-code",
      "provider": "anthropic",
      "model": "claude-sonnet-4-6",
      "freshness": "stale",
      "stale": true,
      "cost_basis": "unknown",
      "spans": [
        {
          "span_id": "q128_unk_1",
          "kind": "tool_call",
          "title": "Unbound exploratory check",
          "seq": 1,
          "status": "ok"
        }
      ]
    },
    {
      "session_id": "pincher_qual_mismatch_3",
      "harness": "codex",
      "provider": "openai",
      "model": "gpt-5.4",
      "repo_id": "querydemo",
      "task_id": "todo_query_1",
      "observed_revision": %q,
      "freshness": "observed",
      "cost_basis": "local_compute",
      "spans": [
        {
          "span_id": "q128_mm_1",
          "kind": "verified_outcome",
          "title": "Older commit verification claim",
          "seq": 1,
          "status": "ok",
          "independently_verified": true
        }
      ]
    }
  ]
}`, c2, syntheticGHToken, c1)
	if err := os.WriteFile(filepath.Join(repoDir, ".decapod", "data", "pincher-observations.json"), []byte(pincherObs), 0o600); err != nil {
		t.Fatal(err)
	}

	// Phase 1: Offline CLI & TUI zero-GUI path leaves checkout byte-for-byte unchanged.
	beforeHash := hashDirTree(t, repoDir)
	var queryOut, queryErr bytes.Buffer
	if code := runWithWriters([]string{"query", "--repo", repoDir, "--rev", c2, "--limit", "20"}, &queryOut, &queryErr); code != queryExitOK {
		t.Fatalf("offline CLI query exit=%d stderr=%s", code, queryErr.String())
	}
	var queryRes LocalQueryResult
	if err := json.Unmarshal(queryOut.Bytes(), &queryRes); err != nil {
		t.Fatalf("parse offline CLI query JSON: %v", err)
	}
	if !queryRes.ReadOnly || queryRes.Revision.SHA != c2 || queryRes.Evidence.Status != "complete" {
		t.Fatalf("unexpected offline CLI query result: %+v", queryRes)
	}

	var tuiOut, tuiErr bytes.Buffer
	if code := runWithWriters([]string{"tui", "--repo", repoDir, "--once", "--view", "proofs", "--width", "120", "--height", "36"}, &tuiOut, &tuiErr); code != 0 {
		t.Fatalf("offline TUI --once exit=%d stderr=%s", code, tuiErr.String())
	}
	if !strings.Contains(tuiOut.String(), "PROOFS") && !strings.Contains(tuiOut.String(), "Proofs") {
		t.Fatalf("offline TUI proofs frame missing expected heading: %q", tuiOut.String())
	}

	var projOut, projErr bytes.Buffer
	if code := runWithWriters([]string{"--export-projection", "--repo", repoDir, "--rev", c2}, &projOut, &projErr); code != 0 {
		t.Fatalf("offline --export-projection exit=%d stderr=%s", code, projErr.String())
	}
	if afterHash := hashDirTree(t, repoDir); afterHash != beforeHash {
		t.Fatalf("offline CLI/TUI inspection mutated repository bytes: before=%s after=%s", beforeHash, afterHash)
	}

	isolatedHome := t.TempDir()
	xdgConfig := filepath.Join(isolatedHome, ".config")
	if err := os.MkdirAll(xdgConfig, 0o700); err != nil {
		t.Fatal(err)
	}

	type spawnedServer struct {
		cmd    *exec.Cmd
		url    string
		addr   string
		bootMs float64
	}
	startChildServer := func(args []string) *spawnedServer {
		t.Helper()
		encoded, err := json.Marshal(args)
		if err != nil {
			t.Fatal(err)
		}
		t0 := time.Now()
		cmd := exec.Command(os.Args[0], "-test.run=^TestDailyDriverBootToWorkQualification128$")
		cmd.Env = append(os.Environ(),
			qual128ChildEnv+"="+string(encoded),
			"HOME="+isolatedHome,
			"XDG_CONFIG_HOME="+xdgConfig,
			"DARKMATTER_NO_DESKTOP=1",
			"DARKMATTER_DISABLE_HOST_BROWSER=1",
		)
		stdout, err := cmd.StdoutPipe()
		if err != nil {
			t.Fatal(err)
		}
		var stderrBuf bytes.Buffer
		cmd.Stderr = &stderrBuf
		if err := cmd.Start(); err != nil {
			t.Fatalf("start child darkmatter: %v", err)
		}
		urlCh := make(chan string, 1)
		go func() {
			sc := bufio.NewScanner(stdout)
			for sc.Scan() {
				line := strings.TrimSpace(sc.Text())
				if addr, ok := strings.CutPrefix(line, "URL:"); ok {
					urlCh <- strings.TrimSpace(addr)
					return
				}
			}
			close(urlCh)
		}()
		select {
		case baseURL, ok := <-urlCh:
			if !ok || baseURL == "" {
				_ = cmd.Process.Kill()
				_ = cmd.Wait()
				t.Fatalf("child darkmatter failed to announce URL (stderr=%s)", stderrBuf.String())
			}
			parsed, pErr := url.Parse(baseURL)
			if pErr != nil {
				_ = cmd.Process.Kill()
				_ = cmd.Wait()
				t.Fatalf("parse child URL %q: %v", baseURL, pErr)
			}
			return &spawnedServer{
				cmd:    cmd,
				url:    baseURL,
				addr:   parsed.Host,
				bootMs: float64(time.Since(t0).Microseconds()) / 1000.0,
			}
		case <-time.After(10 * time.Second):
			_ = cmd.Process.Kill()
			_ = cmd.Wait()
			t.Fatalf("timed out waiting for child darkmatter URL (stderr=%s)", stderrBuf.String())
			return nil
		}
	}

	stopChildServer := func(s *spawnedServer) {
		t.Helper()
		if s == nil || s.cmd == nil || s.cmd.Process == nil {
			return
		}
		_ = s.cmd.Process.Signal(syscall.SIGTERM)
		done := make(chan error, 1)
		go func() { done <- s.cmd.Wait() }()
		select {
		case err := <-done:
			if err != nil {
				t.Fatalf("child server shutdown returned error: %v", err)
			}
		case <-time.After(6 * time.Second):
			_ = s.cmd.Process.Kill()
			<-done
			t.Fatal("child server failed to exit cleanly on SIGTERM within 6s")
		}
		// Verify listening TCP socket is closed (zero orphan sockets).
		deadline := time.Now().Add(2 * time.Second)
		for time.Now().Before(deadline) {
			conn, err := net.DialTimeout("tcp", s.addr, 150*time.Millisecond)
			if err != nil {
				return
			}
			_ = conn.Close()
			time.Sleep(50 * time.Millisecond)
		}
		t.Fatalf("listening socket %s remained open after server shutdown", s.addr)
	}

	// Phase 2: Clean boot, repo/task/revision/proof drill-down, cross-harness #130, and Pro handoff.
	srv1 := startChildServer([]string{"--repo", repoDir, "--no-open", "--addr", "127.0.0.1:0"})
	srv1Stopped := false
	defer func() {
		if !srv1Stopped {
			stopChildServer(srv1)
		}
	}()

	httpGet := func(fullURL string, headers map[string]string) (int, http.Header, []byte) {
		t.Helper()
		req, err := http.NewRequest(http.MethodGet, fullURL, nil)
		if err != nil {
			t.Fatal(err)
		}
		for k, v := range headers {
			req.Header.Set(k, v)
		}
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatalf("GET %s: %v", fullURL, err)
		}
		defer resp.Body.Close()
		body, err := io.ReadAll(resp.Body)
		if err != nil {
			t.Fatal(err)
		}
		return resp.StatusCode, resp.Header, body
	}

	httpJSON := func(method, fullURL string, headers map[string]string, payload any) (int, []byte) {
		t.Helper()
		var bodyReader io.Reader
		if payload != nil {
			raw, err := json.Marshal(payload)
			if err != nil {
				t.Fatal(err)
			}
			bodyReader = bytes.NewReader(raw)
		}
		req, err := http.NewRequest(method, fullURL, bodyReader)
		if err != nil {
			t.Fatal(err)
		}
		if payload != nil {
			req.Header.Set("Content-Type", "application/json")
		}
		for k, v := range headers {
			req.Header.Set(k, v)
		}
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatalf("%s %s: %v", method, fullURL, err)
		}
		defer resp.Body.Close()
		b, err := io.ReadAll(resp.Body)
		if err != nil {
			t.Fatal(err)
		}
		return resp.StatusCode, b
	}

	if code, _, body := httpGet(srv1.url+"/api/v1/health", nil); code != http.StatusOK || !strings.Contains(string(body), `"status":"ok"`) {
		t.Fatalf("health check failed: code=%d body=%s", code, string(body))
	}
	if code, _, body := httpGet(srv1.url+"/api/codebase/v1/diff?sha="+c2, nil); code != http.StatusOK || !strings.Contains(string(body), "cmd/app/main.go") {
		t.Fatalf("revision diff drill-down failed: code=%d body=%s", code, string(body))
	}
	if code, _, _ := httpGet(srv1.url+"/api/scene/v1/return-to-work-briefing", nil); code != http.StatusOK {
		t.Fatalf("return-to-work briefing returned %d", code)
	}

	// Cross-harness opt-in OFF: external Pincher sessions MUST be excluded.
	codeOff, hdrOff, bodyOff := httpGet(srv1.url+"/api/v1/sessions/cross-harness?opt_in=false", nil)
	if codeOff != http.StatusOK || hdrOff.Get("X-Darkmatter-Secret-Gate") != "enforced" {
		t.Fatalf("cross-harness opt_in=false invalid: code=%d hdr=%v", codeOff, hdrOff)
	}
	var chOff server.CrossHarnessResponse
	if err := json.Unmarshal(bodyOff, &chOff); err != nil {
		t.Fatal(err)
	}
	if chOff.OptInEnabled || chOff.TotalSessions != 1 || chOff.Sessions[0].Harness != "codex" {
		t.Fatalf("expected only 1 Amnion codex session when opt_in=false, got %+v", chOff)
	}

	// Cross-harness opt-in ON: reconciles both harnesses, keeps unknown cost nil/"unknown",
	// preserves redacted dm-ref:v1:..., omits all secrets, and rejects revision mismatch!
	codeOn, _, bodyOn := httpGet(srv1.url+"/api/v1/sessions/cross-harness?opt_in=true&rev="+c2, nil)
	if codeOn != http.StatusOK {
		t.Fatalf("cross-harness opt_in=true failed: %d %s", codeOn, string(bodyOn))
	}
	rawOn := string(bodyOn)
	for _, secret := range []string{
		"QUAL128_RAW_AMNION_PROMPT_SECRET",
		"QUAL128_RAW_CONVERSATION_MUST_NEVER_LEAK",
		"QUAL128_HIDDEN_REASONING_MUST_NEVER_LEAK",
		"QUAL128_RAW_PROMPT_MUST_NEVER_LEAK",
		syntheticGHToken,
	} {
		if strings.Contains(rawOn, secret) {
			t.Fatalf("cross-harness response leaked secret %q", secret)
		}
	}
	var chOn server.CrossHarnessResponse
	if err := json.Unmarshal(bodyOn, &chOn); err != nil {
		t.Fatal(err)
	}
	if !chOn.ReadOnly || chOn.Invariants.GrantsAuthority || chOn.Invariants.ActivityEqualsVerification || !chOn.Invariants.NoAlwaysOnCollector {
		t.Fatalf("cross-harness invariants violated: %+v", chOn.Invariants)
	}
	if chOn.TotalSessions != 4 {
		t.Fatalf("expected 4 reconciled sessions (1 Amnion + 3 Pincher), got %d", chOn.TotalSessions)
	}
	byID := map[string]server.CrossHarnessSession{}
	for _, s := range chOn.Sessions {
		byID[s.SessionID] = s
	}
	claudeSess := byID["pincher_qual_claude_1"]
	if claudeSess.Harness != "claude-code" || claudeSess.TaskID != "todo_query_1" || claudeSess.RevisionMatch != "exact" || !strings.HasPrefix(claudeSess.StableRef, "dm-ref:v1:") {
		t.Fatalf("unexpected bound claude-code session: %+v", claudeSess)
	}
	if claudeSess.Usage.CostUSD.Value != nil || claudeSess.Usage.CostUSD.Status != "unknown" {
		t.Fatalf("unknown cost must remain nil/unknown, got %+v", claudeSess.Usage.CostUSD)
	}
	unkSess := byID["pincher_qual_unknown_2"]
	if unkSess.BindingState != "unbound_external" || unkSess.Freshness != "stale" || unkSess.Usage.DurationMs.Value != nil || unkSess.Usage.CostUSD.Value != nil {
		t.Fatalf("unbound unknown session violated unknown!=0 boundary: %+v", unkSess)
	}
	mmSess := byID["pincher_qual_mismatch_3"]
	if mmSess.RevisionMatch != "mismatch" || mmSess.Verification.ExactCandidateVerified {
		t.Fatalf("revision mismatch session must never verify: %+v", mmSess.Verification)
	}

	// Phase 3: Darkmatter Pro commercial handoff URL verification (ZERO live payments!)
	cloudCode, _, cloudBody := httpGet(srv1.url+"/api/v1/cloud/status", nil)
	if cloudCode != http.StatusOK {
		t.Fatalf("cloud status failed: %d %s", cloudCode, string(cloudBody))
	}
	var cloudResp map[string]any
	if err := json.Unmarshal(cloudBody, &cloudResp); err != nil {
		t.Fatal(err)
	}
	signupRaw, _ := cloudResp["signup_url"].(string)
	signupURL, err := url.Parse(signupRaw)
	if err != nil {
		t.Fatalf("invalid signup_url %q: %v", signupRaw, err)
	}
	if signupURL.Scheme != "https" || signupURL.Host != "decapodlabs.ai" ||
		signupURL.Query().Get("intent") != "onboard" ||
		signupURL.Query().Get("purchase_contract") != "darkmatter_pro" ||
		signupURL.Query().Get("source") != "desktop" {
		t.Fatalf("Darkmatter Pro commercial handoff contract mismatch: %q", signupRaw)
	}

	// Air-gap offline mode MUST block cloud routes 403 while keeping offline inspection working.
	airGapSrv := startChildServer([]string{"--repo", repoDir, "--air-gap", "--no-open", "--addr", "127.0.0.1:0"})
	if code, _, _ := httpGet(airGapSrv.url+"/api/v1/cloud/status", nil); code != http.StatusForbidden {
		stopChildServer(airGapSrv)
		t.Fatalf("air-gap /api/v1/cloud/status = %d, want 403", code)
	}
	if code, _, _ := httpGet(airGapSrv.url+"/api/v1/snapshot", nil); code != http.StatusOK {
		stopChildServer(airGapSrv)
		t.Fatalf("air-gap offline /api/v1/snapshot = %d, want 200", code)
	}
	stopChildServer(airGapSrv)

	// Phase 4: Real repo-scoped PTY, continuity journal, SIGTERM process-tree reaping, and restart recovery.
	sessCode, sessBody := httpJSON(http.MethodPost, srv1.url+"/api/v1/workstation/session", nil, nil)
	if sessCode != http.StatusOK {
		t.Fatalf("workstation session = %d %s", sessCode, string(sessBody))
	}
	var wsSess1 struct {
		Token string `json:"token"`
	}
	if err := json.Unmarshal(sessBody, &wsSess1); err != nil || wsSess1.Token == "" {
		t.Fatalf("invalid workstation session: %s", string(sessBody))
	}
	hdr1 := map[string]string{server.WorkstationTokenHeader: wsSess1.Token}

	// Resolve repo ID from /api/v1/repositories so terminal session binds cleanly.
	_, _, reposBody := httpGet(srv1.url+"/api/v1/repositories", nil)
	var reposResp struct {
		Repositories []struct {
			ID string `json:"id"`
		} `json:"repositories"`
	}
	if err := json.Unmarshal(reposBody, &reposResp); err != nil || len(reposResp.Repositories) == 0 {
		t.Fatalf("expected discovered repo, got %s", string(reposBody))
	}
	repoID := reposResp.Repositories[0].ID

	termCode, termBody := httpJSON(http.MethodPost, srv1.url+"/api/v1/terminal/sessions", hdr1, map[string]any{
		"repo_id": repoID,
		"command": "/bin/sh",
		"args":    []string{"-i"},
	})
	if termCode != http.StatusCreated {
		t.Fatalf("create PTY session = %d %s", termCode, string(termBody))
	}
	var createdTerm struct {
		Session struct {
			SessionID   string `json:"session_id"`
			RepoID      string `json:"repo_id"`
			Title       string `json:"title"`
			State       string `json:"state"`
			GrantsProof bool   `json:"grants_governed_proof"`
			PID         int    `json:"pid"`
			PGID        int    `json:"pgid"`
		} `json:"session"`
	}
	if err := json.Unmarshal(termBody, &createdTerm); err != nil {
		t.Fatal(err)
	}
	if createdTerm.Session.GrantsProof || createdTerm.Session.PID <= 0 || createdTerm.Session.PGID <= 0 {
		t.Fatalf("invalid PTY metadata: %+v", createdTerm.Session)
	}

	// Verify resource telemetry sees 1 active terminal session.
	resCode, _, resBody := httpGet(srv1.url+"/api/v1/workstation/resources", hdr1)
	if resCode != http.StatusOK || !strings.Contains(string(resBody), `"active_terminal_sessions":1`) {
		t.Fatalf("unexpected workstation resources: %d %s", resCode, string(resBody))
	}

	// Save continuity journal with split layout, active PTY, and secret query param on browser tab.
	canonRepo, err := filepath.EvalSymlinks(repoDir)
	if err != nil {
		canonRepo = repoDir
	}
	saveCode, saveBody := httpJSON(http.MethodPut, srv1.url+"/api/v1/workstation/journal", hdr1, map[string]any{
		"scope": map[string]any{
			"local_user_id":       "qual128",
			"account_id":          "local",
			"canonical_repo_root": canonRepo,
		},
		"selected_repo_id": repoID,
		"selected_revision": c2,
		"layout_mode":      "split-horizontal",
		"split_ratio":      0.5,
		"terminals": []map[string]any{{
			"session_id":        createdTerm.Session.SessionID,
			"title":             createdTerm.Session.Title,
			"repo_id":           createdTerm.Session.RepoID,
			"authority_profile": "trusted_local_human_shell",
			"saved_state":       "running",
		}},
		"browser_tabs": []map[string]any{{
			"tab_id": "tab_docs",
			"title":  "Docs",
			"url":    "https://decapodlabs.ai/docs/darkmatter/?token=stripme128",
		}},
	})
	if saveCode != http.StatusOK || !strings.Contains(string(saveBody), `"ok":true`) {
		t.Fatalf("save journal failed: %d %s", saveCode, string(saveBody))
	}

	// Live journal readback shows live_reattachable and stripped query token.
	jQuery := fmt.Sprintf("/api/v1/workstation/journal?user_id=qual128&account_id=local&repo_root=%s", url.QueryEscape(canonRepo))
	liveJCode, _, liveJBody := httpGet(srv1.url+jQuery, hdr1)
	if liveJCode != http.StatusOK || !strings.Contains(string(liveJBody), `"reconciled_state":"live_reattachable"`) || strings.Contains(string(liveJBody), "stripme128") {
		t.Fatalf("live journal readback invalid: %d %s", liveJCode, string(liveJBody))
	}

	// Explicit server shutdown while PTY is active MUST reap the entire PTY PGID (zero leaked children!).
	ptyPGID := createdTerm.Session.PGID
	stopChildServer(srv1)
	srv1Stopped = true

	reapDeadline := time.Now().Add(3 * time.Second)
	for {
		err := syscall.Kill(-ptyPGID, 0)
		if err == syscall.ESRCH {
			break
		}
		if time.Now().After(reapDeadline) {
			t.Fatalf("PTY process group %d survived darkmatter shutdown (kill -pgid err=%v)", ptyPGID, err)
		}
		time.Sleep(50 * time.Millisecond)
	}

	// Restart Server #2 on same isolated HOME: stale token rejected 401, journal restored truthfully as interrupted.
	srv2 := startChildServer([]string{"--repo", repoDir, "--no-open", "--addr", "127.0.0.1:0"})
	defer stopChildServer(srv2)

	staleCode, _, _ := httpGet(srv2.url+"/api/v1/terminal/sessions", hdr1)
	if staleCode != http.StatusUnauthorized {
		t.Fatalf("stale workstation token across restart = %d, want 401", staleCode)
	}
	sess2Code, sess2Body := httpJSON(http.MethodPost, srv2.url+"/api/v1/workstation/session", nil, nil)
	if sess2Code != http.StatusOK {
		t.Fatalf("restart workstation session = %d", sess2Code)
	}
	var wsSess2 struct {
		Token string `json:"token"`
	}
	_ = json.Unmarshal(sess2Body, &wsSess2)
	hdr2 := map[string]string{server.WorkstationTokenHeader: wsSess2.Token}
	restCode, _, restBody := httpGet(srv2.url+jQuery, hdr2)
	if restCode != http.StatusOK || !strings.Contains(string(restBody), `"reconciled_state":"interrupted"`) || !strings.Contains(string(restBody), `"implicit_rerun_blocked":true`) || strings.Contains(string(restBody), "stripme128") {
		t.Fatalf("post-restart journal reconciliation invalid: %d %s", restCode, string(restBody))
	}

	// Phase 5: Auth-expired & revoked-scope fail-closed remote-view denial and recovery.
	tokValid := "dm_qual128_valid_token_0123456789abcdef"
	tokExpired := "dm_qual128_expired_tok_0123456789abcdef"
	tokRevoked := "dm_qual128_revoked_tok_0123456789abcdef"
	auditLog := filepath.Join(t.TempDir(), "remote-audit.jsonl")
	rvCfg := server.RemoteViewConfig{
		SchemaVersion: server.RemoteViewSchemaVersion,
		Enabled:       true,
		OrgID:         "org-qual-128",
		AuditLogPath:  auditLog,
		Tokens: []server.RemoteViewTokenSpec{
			{
				TokenID:      "tok-valid-128",
				TokenSHA256:  server.HashRemoteViewToken(tokValid),
				Principal:    "qual@example.invalid",
				OrgID:        "org-qual-128",
				AllowedRepos: []string{repoID},
				ExpiresAt:    time.Now().UTC().Add(1 * time.Hour),
			},
			{
				TokenID:      "tok-expired-128",
				TokenSHA256:  server.HashRemoteViewToken(tokExpired),
				Principal:    "expired@example.invalid",
				OrgID:        "org-qual-128",
				AllowedRepos: []string{repoID},
				ExpiresAt:    time.Now().UTC().Add(-1 * time.Hour),
			},
			{
				TokenID:      "tok-revoked-128",
				TokenSHA256:  server.HashRemoteViewToken(tokRevoked),
				Principal:    "revoked@example.invalid",
				OrgID:        "org-qual-128",
				AllowedRepos: []string{repoID},
				ExpiresAt:    time.Now().UTC().Add(1 * time.Hour),
				Revoked:      true,
			},
		},
	}
	rvCfgPath := filepath.Join(t.TempDir(), "remote-view.json")
	rvRaw, err := json.Marshal(rvCfg)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(rvCfgPath, rvRaw, 0o600); err != nil {
		t.Fatal(err)
	}

	rvSrv := startChildServer([]string{"--repo", repoDir, "--remote-view-config", rvCfgPath, "--no-open", "--addr", "127.0.0.1:0"})
	defer stopChildServer(rvSrv)

	if code, _, _ := httpGet(rvSrv.url+"/api/v1/snapshot?repo="+repoID, nil); code != http.StatusUnauthorized {
		t.Fatalf("missing remote token = %d, want 401", code)
	}
	if code, _, _ := httpGet(rvSrv.url+"/api/v1/snapshot?repo="+repoID, map[string]string{"Authorization": "Bearer " + tokExpired}); code != http.StatusUnauthorized {
		t.Fatalf("expired remote token = %d, want 401", code)
	}
	if code, _, _ := httpGet(rvSrv.url+"/api/v1/snapshot?repo="+repoID, map[string]string{"Authorization": "Bearer " + tokRevoked}); code != http.StatusUnauthorized {
		t.Fatalf("revoked remote token = %d, want 401", code)
	}
	if code, _, _ := httpGet(rvSrv.url+"/api/v1/snapshot?repo=unauthorized-repo", map[string]string{"Authorization": "Bearer " + tokValid}); code != http.StatusForbidden {
		t.Fatalf("out-of-scope repo = %d, want 403", code)
	}
	if code, _ := httpJSON(http.MethodPost, rvSrv.url+"/api/v1/workstation/session", map[string]string{"Authorization": "Bearer " + tokValid}, nil); code != http.StatusForbidden && code != http.StatusMethodNotAllowed {
		t.Fatalf("remote-view POST workstation session = %d, want 403 or 405", code)
	}
	if code, _, _ := httpGet(rvSrv.url+"/api/v1/terminal/sessions", map[string]string{"Authorization": "Bearer " + tokValid}); code != http.StatusForbidden && code != http.StatusNotFound {
		t.Fatalf("remote-view GET terminal sessions = %d, want 403 or 404", code)
	}
	// Recovery with valid authorized token succeeds 200 OK.
	if code, _, _ := httpGet(rvSrv.url+"/api/v1/snapshot?repo="+repoID, map[string]string{"Authorization": "Bearer " + tokValid}); code != http.StatusOK {
		t.Fatalf("valid remote token recovery = %d, want 200", code)
	}
	auditBytes, err := os.ReadFile(auditLog)
	if err != nil {
		t.Fatalf("read remote audit log: %v", err)
	}
	auditText := string(auditBytes)
	if !strings.Contains(auditText, `"decision":"deny"`) || !strings.Contains(auditText, `"decision":"allow"`) {
		t.Fatalf("expected deny+allow entries in audit log, got: %s", auditText)
	}
	for _, rawTok := range []string{tokValid, tokExpired, tokRevoked} {
		if strings.Contains(auditText, rawTok) {
			t.Fatalf("remote audit log leaked raw bearer token")
		}
	}

	t.Logf("Daily-driver #128 qualification passed (boot_ms=%.2f, reaped_pty_pgid=%d)", srv1.bootMs, ptyPGID)
}
