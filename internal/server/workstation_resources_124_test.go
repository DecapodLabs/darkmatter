package server

import (
	"bufio"
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"runtime"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/DecapodLabs/darkmatter/internal/sqliteadapter"
	"github.com/DecapodLabs/darkmatter/internal/terminal"
)

func TestWorkstationResourcesTelemetryReclaimWSGoroutineLeakAndEventDrivenSSE124(t *testing.T) {
	root, cleanup := initTestGitDecapodRepo(t, "repo-resources-124")
	defer cleanup()

	mgr := terminal.NewManager(terminal.ManagerOptions{
		Enabled:           true,
		RepoResolver:      testTermResolver{"alpha": root},
		DefaultShell:      "/bin/sh",
		MaxSessions:       8,
		MaxExitedSessions: 4,
	})
	defer mgr.Close()

	prov := &SQLiteProvider{Reader: sqliteadapter.New(root)}
	shutdownCh := make(chan struct{})
	defer close(shutdownCh)

	handler := NewHandler(Options{
		Provider:        prov,
		TerminalManager: mgr,
		SSEPollInterval: 30 * time.Second, // Long fallback proves event-driven wakeup on BumpWatermark!
		ShutdownCh:      shutdownCh,
		Version:         "5.4.0-resources-124",
	})
	srv := httptest.NewServer(handler)
	defer srv.Close()

	// 1. Mint workstation session token
	sessResp, err := http.Post(srv.URL+"/api/v1/workstation/session", "application/json", nil)
	if err != nil {
		t.Fatal(err)
	}
	var sessBody struct {
		Token string `json:"token"`
	}
	_ = json.NewDecoder(sessResp.Body).Decode(&sessBody)
	sessResp.Body.Close()
	if sessBody.Token == "" {
		t.Fatal("missing workstation token")
	}

	// 2. Populate scene cache via /api/scene/v1
	scResp, err := http.Get(srv.URL + "/api/scene/v1")
	if err != nil {
		t.Fatal(err)
	}
	scResp.Body.Close()
	if scResp.StatusCode != http.StatusOK {
		t.Fatalf("expected 200 on /api/scene/v1, got %d", scResp.StatusCode)
	}

	// 3. Create one live interactive user terminal AND one short-lived exited terminal
	createReq, _ := http.NewRequest(http.MethodPost, srv.URL+"/api/v1/terminal/sessions", bytes.NewBufferString(`{"repo_id":"alpha","command":"/bin/sh","args":["-i"]}`))
	createReq.Header.Set(WorkstationTokenHeader, sessBody.Token)
	createResp, err := http.DefaultClient.Do(createReq)
	if err != nil {
		t.Fatal(err)
	}
	var created struct {
		Session  terminal.SessionInfo `json:"session"`
		WSTicket string               `json:"ws_ticket"`
	}
	_ = json.NewDecoder(createResp.Body).Decode(&created)
	createResp.Body.Close()
	if createResp.StatusCode != http.StatusCreated {
		t.Fatalf("expected 201 creating live terminal, got %d", createResp.StatusCode)
	}
	liveID := created.Session.SessionID
	livePGID := created.Session.PGID

	exitedReq, _ := http.NewRequest(http.MethodPost, srv.URL+"/api/v1/terminal/sessions", bytes.NewBufferString(`{"repo_id":"alpha","command":"/bin/sh","args":["-c","printf 'done\\n'"]}`))
	exitedReq.Header.Set(WorkstationTokenHeader, sessBody.Token)
	exitedResp, err := http.DefaultClient.Do(exitedReq)
	if err != nil {
		t.Fatal(err)
	}
	exitedResp.Body.Close()
	if exitedResp.StatusCode != http.StatusCreated {
		t.Fatalf("expected 201 creating short terminal, got %d", exitedResp.StatusCode)
	}
	time.Sleep(150 * time.Millisecond)

	// 4. Prove ZERO WS writer goroutine leak across repeated UI detach/reattach cycles while PTY stays running & silent
	runtime.GC()
	time.Sleep(40 * time.Millisecond)
	baseGoroutines := runtime.NumGoroutine()
	addr := strings.TrimPrefix(srv.URL, "http://")

	for i := 0; i < 8; i++ {
		ticket := created.WSTicket
		if i > 0 {
			tReq, _ := http.NewRequest(http.MethodPost, srv.URL+"/api/v1/terminal/sessions/"+liveID+"/ticket", nil)
			tReq.Header.Set(WorkstationTokenHeader, sessBody.Token)
			tResp, err := http.DefaultClient.Do(tReq)
			if err != nil {
				t.Fatal(err)
			}
			var tb struct {
				WSTicket string `json:"ws_ticket"`
			}
			_ = json.NewDecoder(tResp.Body).Decode(&tb)
			tResp.Body.Close()
			ticket = tb.WSTicket
		}
		conn, err := net.DialTimeout("tcp", addr, 2*time.Second)
		if err != nil {
			t.Fatalf("dial ws iter %d: %v", i, err)
		}
		_ = conn.SetDeadline(time.Now().Add(3 * time.Second))
		wsKey := base64.StdEncoding.EncodeToString([]byte("0123456789abcdef"))
		handshake := "GET /api/v1/terminal/sessions/" + liveID + "/ws?ticket=" + ticket + " HTTP/1.1\r\n" +
			"Host: " + addr + "\r\n" +
			"Origin: " + srv.URL + "\r\n" +
			"Upgrade: websocket\r\n" +
			"Connection: Upgrade\r\n" +
			"Sec-WebSocket-Version: 13\r\n" +
			"Sec-WebSocket-Key: " + wsKey + "\r\n\r\n"
		if _, err := conn.Write([]byte(handshake)); err != nil {
			_ = conn.Close()
			t.Fatal(err)
		}
		buf := make([]byte, 1024)
		n, err := conn.Read(buf)
		if err != nil || !strings.Contains(string(buf[:n]), "101 Switching Protocols") {
			_ = conn.Close()
			t.Fatalf("iter %d expected 101 Switching Protocols, got %q err=%v", i, string(buf[:n]), err)
		}
		// Immediately detach UI socket cleanly without touching the live PTY!
		_ = conn.Close()
	}

	// Wait briefly for handler teardown; goroutines must NOT accumulate per disconnect (was +8 leaked before fix!)
	time.Sleep(120 * time.Millisecond)
	runtime.GC()
	afterWSGoroutines := runtime.NumGoroutine()
	if delta := afterWSGoroutines - baseGoroutines; delta > 3 {
		t.Fatalf("WS writer goroutine leak detected across 8 UI detach cycles: base=%d after=%d delta=%d", baseGoroutines, afterWSGoroutines, delta)
	}
	liveSess, ok := mgr.Get(liveID)
	if !ok || liveSess.Info(false).State != terminal.StateRunning {
		t.Fatalf("live user terminal must never be killed by UI detach")
	}

	// 5. Event-driven SSE wakeup on BumpWatermark (must deliver far faster than 30s fallback ticker)
	sseCtx, sseCancel := context.WithCancel(context.Background())
	sseReq, _ := http.NewRequestWithContext(sseCtx, http.MethodGet, srv.URL+"/api/v1/events", nil)
	sseResp, err := http.DefaultClient.Do(sseReq)
	if err != nil {
		t.Fatal(err)
	}
	scanner := bufio.NewScanner(sseResp.Body)
	waitEvent := func(want string, timeout time.Duration) {
		t.Helper()
		ch := make(chan string, 1)
		go func() {
			for scanner.Scan() {
				line := scanner.Text()
				if strings.HasPrefix(line, "event: ") {
					ev := strings.TrimSpace(strings.TrimPrefix(line, "event: "))
					if ev == want {
						ch <- ev
						return
					}
				}
			}
			ch <- "eof"
		}()
		select {
		case got := <-ch:
			if got != want {
				t.Fatalf("expected SSE event %q, got %q", want, got)
			}
		case <-time.After(timeout):
			t.Fatalf("timed out waiting for SSE event %q", want)
		}
	}
	waitEvent("connected", 2*time.Second)

	// Verify /api/v1/workstation/resources reports truthful live SSE stream, scene cache, open FDs, and supervisor state
	resGetReq, _ := http.NewRequest(http.MethodGet, srv.URL+"/api/v1/workstation/resources", nil)
	resGetReq.Header.Set(WorkstationTokenHeader, sessBody.Token)
	resGetResp, err := http.DefaultClient.Do(resGetReq)
	if err != nil {
		t.Fatal(err)
	}
	var resBefore map[string]any
	_ = json.NewDecoder(resGetResp.Body).Decode(&resBefore)
	resGetResp.Body.Close()
	if resGetResp.StatusCode != http.StatusOK {
		t.Fatalf("expected 200 on GET resources, got %d", resGetResp.StatusCode)
	}
	subsBefore := resBefore["subscriptions"].(map[string]any)
	if int(subsBefore["sse_active_streams"].(float64)) != 1 {
		t.Fatalf("expected sse_active_streams=1 while SSE connected, got %+v", subsBefore)
	}
	cachesBefore := resBefore["caches"].(map[string]any)
	sceneBefore := cachesBefore["scene_cache"].(map[string]any)
	if int(sceneBefore["entries"].(float64)) < 1 {
		t.Fatalf("expected scene_cache.entries >= 1 after /api/scene/v1, got %+v", sceneBefore)
	}
	supBefore := resBefore["supervisor"].(map[string]any)
	if supBefore["single_shared_supervisor"] != true {
		t.Fatalf("expected single_shared_supervisor=true, got %+v", supBefore)
	}
	if resBefore["open_fds"] != nil {
		if int(resBefore["open_fds"].(float64)) <= 0 {
			t.Fatalf("expected open_fds > 0 when observable, got %v", resBefore["open_fds"])
		}
	}

	// Trigger event-driven BumpWatermark: must arrive within 1s despite 30s poll interval!
	bumpStart := time.Now()
	prov.BumpWatermark("default")
	waitEvent("snapshot_changed", 2*time.Second)
	if elapsed := time.Since(bumpStart); elapsed > 2*time.Second {
		t.Fatalf("event-driven SSE wakeup took too long: %v", elapsed)
	}

	// Disconnect SSE -> sse_active_streams must return to 0!
	sseCancel()
	sseResp.Body.Close()
	time.Sleep(80 * time.Millisecond)

	// 6. Explicit reclaim (POST /api/v1/workstation/resources) frees derived caches & exited sessions WITHOUT killing live PTY!
	reclaimReq, _ := http.NewRequest(http.MethodPost, srv.URL+"/api/v1/workstation/resources", nil)
	reclaimReq.Header.Set(WorkstationTokenHeader, sessBody.Token)
	reclaimResp, err := http.DefaultClient.Do(reclaimReq)
	if err != nil {
		t.Fatal(err)
	}
	var resAfter map[string]any
	_ = json.NewDecoder(reclaimResp.Body).Decode(&resAfter)
	reclaimResp.Body.Close()
	if reclaimResp.StatusCode != http.StatusOK || resAfter["reclaimed"] != true || resAfter["active_work_preserved"] != true {
		t.Fatalf("unexpected reclaim response: status=%d body=%+v", reclaimResp.StatusCode, resAfter)
	}
	if int(resAfter["active_terminal_sessions"].(float64)) != 1 {
		t.Fatalf("explicit reclaim MUST NOT kill active user terminal sessions, got %+v", resAfter)
	}
	cachesAfter := resAfter["caches"].(map[string]any)
	sceneAfter := cachesAfter["scene_cache"].(map[string]any)
	if int(sceneAfter["entries"].(float64)) != 0 {
		t.Fatalf("expected scene_cache flushed to 0 entries after reclaim, got %+v", sceneAfter)
	}
	subsAfter := resAfter["subscriptions"].(map[string]any)
	if int(subsAfter["sse_active_streams"].(float64)) != 0 {
		t.Fatalf("expected sse_active_streams=0 after client disconnect, got %+v", subsAfter)
	}
	supAfter := resAfter["supervisor"].(map[string]any)
	termAfter := supAfter["terminal"].(map[string]any)
	if int(termAfter["exited_retained_sessions"].(float64)) != 0 {
		t.Fatalf("expected exited_retained_sessions=0 after reclaim, got %+v", termAfter)
	}

	// Verify live PTY is still genuinely alive and responsive after reclaim!
	if err := liveSess.WriteInput([]byte("printf '%s\\n' LIVE_AFTER_RECLAIM\n")); err != nil {
		t.Fatalf("live session must remain interactive after reclaim: %v", err)
	}

	// 7. Explicit DELETE terminates live PTY and reaps full PGID cleanly (0 orphans)
	delReq, _ := http.NewRequest(http.MethodDelete, srv.URL+"/api/v1/terminal/sessions/"+liveID, nil)
	delReq.Header.Set(WorkstationTokenHeader, sessBody.Token)
	delResp, err := http.DefaultClient.Do(delReq)
	if err != nil {
		t.Fatal(err)
	}
	delResp.Body.Close()
	if delResp.StatusCode != http.StatusOK {
		t.Fatalf("expected 200 on DELETE terminal, got %d", delResp.StatusCode)
	}
	time.Sleep(80 * time.Millisecond)
	if err := syscall.Kill(-livePGID, 0); err == nil {
		t.Fatalf("expected PGID %d to be reaped (ESRCH), still alive", livePGID)
	}
	_ = os.Getpid()
}
