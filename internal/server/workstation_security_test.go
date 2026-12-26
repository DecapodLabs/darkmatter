package server

import (
	"bytes"
	"crypto/rand"
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/DecapodLabs/darkmatter/internal/terminal"
)

type testTermResolver map[string]string

func (r testTermResolver) ResolveRepoRoot(id string) (string, bool) {
	v, ok := r[id]
	return v, ok
}

func TestWorkstationSecurityIsolation121(t *testing.T) {
	repoDir := t.TempDir()
	outsideDir := t.TempDir()
	_ = os.Symlink(outsideDir, filepath.Join(repoDir, "outside-link"))

	// 1. Read-only / fixture server MUST reject terminal creation fail-closed
	roHandler := NewHandler(Options{
		Provider: &FixtureProvider{},
		Version:  "5.3.0-sec-test",
	})
	roSrv := httptest.NewServer(roHandler)
	defer roSrv.Close()

	roSessResp, err := http.Post(roSrv.URL+"/api/v1/workstation/session", "application/json", nil)
	if err != nil {
		t.Fatal(err)
	}
	var roSessBody struct {
		Token        string         `json:"token"`
		Capabilities map[string]any `json:"capabilities"`
	}
	_ = json.NewDecoder(roSessResp.Body).Decode(&roSessBody)
	roSessResp.Body.Close()
	if roSessBody.Capabilities["terminal_enabled"] != false {
		t.Fatalf("read-only fixture server must advertise terminal_enabled=false, got %+v", roSessBody.Capabilities)
	}

	roCreateReq, _ := http.NewRequest(http.MethodPost, roSrv.URL+"/api/v1/terminal/sessions", bytes.NewBufferString(`{"repo_id":"default"}`))
	roCreateReq.Header.Set(WorkstationTokenHeader, roSessBody.Token)
	roCreateResp, err := http.DefaultClient.Do(roCreateReq)
	if err != nil {
		t.Fatal(err)
	}
	roCreateResp.Body.Close()
	if roCreateResp.StatusCode != http.StatusForbidden {
		t.Fatalf("expected 403 terminal_disabled on fixture server, got %d", roCreateResp.StatusCode)
	}

	// 2. Live local server with terminal enabled: test CSRF, cross-origin WS, missing token, symlink escape, and OSC 52 filtering
	mgr := terminal.NewManager(terminal.ManagerOptions{
		Enabled:      true,
		RepoResolver: testTermResolver{"alpha": repoDir},
		DefaultShell: "/bin/sh",
	})
	defer mgr.Close()

	srv := httptest.NewServer(NewHandler(Options{
		Provider:        &FixtureProvider{},
		TerminalManager: mgr,
		Version:         "5.3.0-sec-test",
	}))
	defer srv.Close()

	// Cross-origin session fetch MUST be rejected 403
	evilSessReq, _ := http.NewRequest(http.MethodPost, srv.URL+"/api/v1/workstation/session", nil)
	evilSessReq.Header.Set("Origin", "https://evil.example")
	evilSessResp, err := http.DefaultClient.Do(evilSessReq)
	if err != nil {
		t.Fatal(err)
	}
	evilSessResp.Body.Close()
	if evilSessResp.StatusCode != http.StatusForbidden {
		t.Fatalf("cross-origin workstation session must return 403, got %d", evilSessResp.StatusCode)
	}

	// Cross-site Sec-Fetch-Site MUST be rejected 403
	csReq, _ := http.NewRequest(http.MethodPost, srv.URL+"/api/v1/workstation/session", nil)
	csReq.Header.Set("Sec-Fetch-Site", "cross-site")
	csResp, err := http.DefaultClient.Do(csReq)
	if err != nil {
		t.Fatal(err)
	}
	csResp.Body.Close()
	if csResp.StatusCode != http.StatusForbidden {
		t.Fatalf("cross-site Sec-Fetch-Site must return 403, got %d", csResp.StatusCode)
	}

	// Valid loopback session mint
	okSessResp, err := http.Post(srv.URL+"/api/v1/workstation/session", "application/json", nil)
	if err != nil {
		t.Fatal(err)
	}
	var sessBody struct {
		Token string `json:"token"`
	}
	_ = json.NewDecoder(okSessResp.Body).Decode(&sessBody)
	okSessResp.Body.Close()
	if len(sessBody.Token) < 32 {
		t.Fatalf("expected strong cryptographic workstation token, got len=%d", len(sessBody.Token))
	}

	// Unauthenticated terminal creation MUST fail 401
	unauthResp, err := http.Post(srv.URL+"/api/v1/terminal/sessions", "application/json", bytes.NewBufferString(`{"repo_id":"alpha"}`))
	if err != nil {
		t.Fatal(err)
	}
	unauthResp.Body.Close()
	if unauthResp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("expected 401 without workstation token, got %d", unauthResp.StatusCode)
	}

	// Symlink escape and wrong repo MUST fail closed
	for _, body := range []string{
		`{"repo_id":"unregistered"}`,
		`{"repo_id":"alpha","cwd":"../../etc"}`,
		`{"repo_id":"alpha","cwd":"outside-link"}`,
		`{"repo_id":"alpha","authority_profile":"managed_agent_execution"}`,
	} {
		req, _ := http.NewRequest(http.MethodPost, srv.URL+"/api/v1/terminal/sessions", bytes.NewBufferString(body))
		req.Header.Set(WorkstationTokenHeader, sessBody.Token)
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		resp.Body.Close()
		if resp.StatusCode != http.StatusForbidden && resp.StatusCode != http.StatusBadRequest {
			t.Fatalf("expected 400/403 for malicious create %s, got %d", body, resp.StatusCode)
		}
	}

	// Legitimate repo-scoped PTY creation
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
	if createResp.StatusCode != http.StatusCreated || created.Session.SessionID == "" || created.WSTicket == "" {
		t.Fatalf("expected 201 created PTY session, got status=%d body=%+v", createResp.StatusCode, created)
	}
	if created.Session.GrantsProof {
		t.Fatal("human shell session must never report grants_governed_proof=true")
	}

	// Cross-origin WebSocket upgrade MUST be denied 403 even with valid ticket!
	evilWSReq, _ := http.NewRequest(http.MethodGet, srv.URL+"/api/v1/terminal/sessions/"+created.Session.SessionID+"/ws?ticket="+created.WSTicket, nil)
	evilWSReq.Header.Set("Origin", "https://attacker.example")
	evilWSReq.Header.Set("Upgrade", "websocket")
	evilWSReq.Header.Set("Connection", "Upgrade")
	evilWSReq.Header.Set("Sec-WebSocket-Version", "13")
	evilWSReq.Header.Set("Sec-WebSocket-Key", "dGhlIHNhbXBsZSBub25jZQ==")
	evilWSResp, err := http.DefaultClient.Do(evilWSReq)
	if err != nil {
		t.Fatal(err)
	}
	evilWSResp.Body.Close()
	if evilWSResp.StatusCode != http.StatusForbidden {
		t.Fatalf("cross-origin WebSocket upgrade MUST be rejected 403, got %d", evilWSResp.StatusCode)
	}

	// Legitimate same-origin loopback WebSocket upgrade works, streams PTY I/O, and strips OSC 52!
	addr := strings.TrimPrefix(srv.URL, "http://")
	conn, err := net.DialTimeout("tcp", addr, 2*time.Second)
	if err != nil {
		t.Fatalf("dial ws: %v", err)
	}
	defer conn.Close()
	_ = conn.SetDeadline(time.Now().Add(4 * time.Second))

	wsKey := base64.StdEncoding.EncodeToString([]byte("0123456789abcdef"))
	handshake := "GET /api/v1/terminal/sessions/" + created.Session.SessionID + "/ws?ticket=" + created.WSTicket + " HTTP/1.1\r\n" +
		"Host: " + addr + "\r\n" +
		"Origin: " + srv.URL + "\r\n" +
		"Upgrade: websocket\r\n" +
		"Connection: Upgrade\r\n" +
		"Sec-WebSocket-Version: 13\r\n" +
		"Sec-WebSocket-Key: " + wsKey + "\r\n\r\n"
	if _, err := conn.Write([]byte(handshake)); err != nil {
		t.Fatal(err)
	}
	respBuf := make([]byte, 1024)
	n, err := conn.Read(respBuf)
	if err != nil || !strings.Contains(string(respBuf[:n]), "101 Switching Protocols") {
		t.Fatalf("expected 101 Switching Protocols, got %q err=%v", string(respBuf[:n]), err)
	}

	// Send masked WebSocket text frame injecting OSC 52 + safe marker
	cmdPayload := `{"type":"input","data":"printf '\\033]52;c;cHduZWQ=\\007%s_%s\\n' WS OK\n"}`
	writeMaskedClientWS(t, conn, 0x1, []byte(cmdPayload))

	var received bytes.Buffer
	for !strings.Contains(received.String(), "WS_OK") {
		frame := readServerWSFrame(t, conn)
		received.Write(frame)
	}
	if strings.Contains(received.String(), "\x1b]52;") {
		t.Fatalf("raw OSC 52 escape leaked over WebSocket: %q", received.String())
	}
	sessRef, ok := mgr.Get(created.Session.SessionID)
	if !ok || sessRef.Info(false).Sanitizer.BlockedOSC52 < 1 {
		t.Fatalf("expected server-side EscapeSanitizer to block OSC 52, got stats=%+v", sessRef.Info(false).Sanitizer)
	}

	// Single-use ticket replay MUST fail 401!
	replayReq, _ := http.NewRequest(http.MethodGet, srv.URL+"/api/v1/terminal/sessions/"+created.Session.SessionID+"/ws?ticket="+created.WSTicket, nil)
	replayReq.Header.Set("Origin", srv.URL)
	replayResp, err := http.DefaultClient.Do(replayReq)
	if err != nil {
		t.Fatal(err)
	}
	replayResp.Body.Close()
	if replayResp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("replayed WS ticket must fail 401, got %d", replayResp.StatusCode)
	}

	// Explicit DELETE terminates session cleanly
	delReq, _ := http.NewRequest(http.MethodDelete, srv.URL+"/api/v1/terminal/sessions/"+created.Session.SessionID, nil)
	delReq.Header.Set(WorkstationTokenHeader, sessBody.Token)
	delResp, err := http.DefaultClient.Do(delReq)
	if err != nil {
		t.Fatal(err)
	}
	delResp.Body.Close()
	if delResp.StatusCode != http.StatusOK {
		t.Fatalf("expected 200 on DELETE terminal session, got %d", delResp.StatusCode)
	}

	// Verify every workstation static asset serves strict non-empty MIME types + StrictCSP
	for path, wantPrefix := range map[string]string{
		"/morphogenesis/workstation_perf.js":     "application/javascript",
		"/morphogenesis/workstation_shell.js":    "application/javascript",
		"/morphogenesis/workstation_commands.js": "application/javascript",
		"/morphogenesis/terminal_surface.js":     "application/javascript",
		"/morphogenesis/browser_surface.js":      "application/javascript",
		"/vendor/xterm/xterm.mjs":                "application/javascript",
		"/vendor/xterm/addon-fit.mjs":            "application/javascript",
		"/vendor/xterm/xterm.css":                "text/css",
	} {
		r, err := http.Get(srv.URL + path)
		if err != nil {
			t.Fatalf("GET %s: %v", path, err)
		}
		r.Body.Close()
		if r.StatusCode != http.StatusOK || !strings.HasPrefix(r.Header.Get("Content-Type"), wantPrefix) {
			t.Fatalf("GET %s status=%d content-type=%q (want %s)", path, r.StatusCode, r.Header.Get("Content-Type"), wantPrefix)
		}
		if r.Header.Get("Content-Security-Policy") != StrictCSP {
			t.Fatalf("GET %s missing StrictCSP", path)
		}
	}

	// Verify /api/v1/workstation/{resources,runtime-adapters,workloads,friction} require token and obey boundaries
	for _, ep := range []string{
		"/api/v1/workstation/resources",
		"/api/v1/workstation/runtime-adapters",
		"/api/v1/workstation/workloads",
		"/api/v1/workstation/friction",
	} {
		unauth, err := http.Get(srv.URL + ep)
		if err != nil {
			t.Fatal(err)
		}
		unauth.Body.Close()
		if unauth.StatusCode != http.StatusUnauthorized {
			t.Fatalf("GET %s without token must return 401, got %d", ep, unauth.StatusCode)
		}
		authedReq, _ := http.NewRequest(http.MethodGet, srv.URL+ep, nil)
		authedReq.Header.Set(WorkstationTokenHeader, sessBody.Token)
		authed, err := http.DefaultClient.Do(authedReq)
		if err != nil {
			t.Fatal(err)
		}
		authed.Body.Close()
		if authed.StatusCode != http.StatusOK {
			t.Fatalf("GET %s with token must return 200, got %d", ep, authed.StatusCode)
		}
	}

	// Verify #127 runtime-adapters returns layer_diagnostics and workloads enforce fail-closed adapter admission + cleanup verification
	raReq, _ := http.NewRequest(http.MethodGet, srv.URL+"/api/v1/workstation/runtime-adapters", nil)
	raReq.Header.Set(WorkstationTokenHeader, sessBody.Token)
	raResp, err := http.DefaultClient.Do(raReq)
	if err != nil {
		t.Fatal(err)
	}
	var raPayload map[string]any
	_ = json.NewDecoder(raResp.Body).Decode(&raPayload)
	raResp.Body.Close()
	if raPayload["admission_policy"] != "fail_closed_no_downgrade" || raPayload["layer_diagnostics"] == nil {
		t.Fatalf("expected runtime-adapters layer_diagnostics and fail_closed_no_downgrade, got %+v", raPayload)
	}

	// Requesting unconfigured authorized_remote_k8s MUST fail closed 403 with zero fallback
	deniedWLReq, _ := http.NewRequest(http.MethodPost, srv.URL+"/api/v1/workstation/workloads",
		bytes.NewBufferString(`{"workload_id":"wl-k8s-denied","repo_id":"alpha","kind":"managed_agent","requested_adapter":"authorized_remote_k8s"}`))
	deniedWLReq.Header.Set(WorkstationTokenHeader, sessBody.Token)
	deniedWLResp, err := http.DefaultClient.Do(deniedWLReq)
	if err != nil {
		t.Fatal(err)
	}
	var deniedWLBody map[string]any
	_ = json.NewDecoder(deniedWLResp.Body).Decode(&deniedWLBody)
	deniedWLResp.Body.Close()
	if deniedWLResp.StatusCode != http.StatusForbidden || deniedWLBody["error"] != "isolation_boundary_denied" || deniedWLBody["fallback_occurred"] != false {
		t.Fatalf("unavailable stronger adapter must fail closed 403 without downgrade, got status=%d body=%+v", deniedWLResp.StatusCode, deniedWLBody)
	}

	// Admitted host_process workload registers cleanly and DELETE verifies deterministic cleanup
	okWLReq, _ := http.NewRequest(http.MethodPost, srv.URL+"/api/v1/workstation/workloads",
		bytes.NewBufferString(`{"workload_id":"wl-host-ok","repo_id":"alpha","kind":"local_human_shell","requested_adapter":"host_process"}`))
	okWLReq.Header.Set(WorkstationTokenHeader, sessBody.Token)
	okWLResp, err := http.DefaultClient.Do(okWLReq)
	if err != nil {
		t.Fatal(err)
	}
	okWLResp.Body.Close()
	if okWLResp.StatusCode != http.StatusCreated {
		t.Fatalf("expected 201 for admitted host_process workload, got %d", okWLResp.StatusCode)
	}
	cancelWLReq, _ := http.NewRequest(http.MethodDelete, srv.URL+"/api/v1/workstation/workloads/wl-host-ok", nil)
	cancelWLReq.Header.Set(WorkstationTokenHeader, sessBody.Token)
	cancelWLResp, err := http.DefaultClient.Do(cancelWLReq)
	if err != nil {
		t.Fatal(err)
	}
	var cancelWLBody map[string]any
	_ = json.NewDecoder(cancelWLResp.Body).Decode(&cancelWLBody)
	cancelWLResp.Body.Close()
	if cancelWLResp.StatusCode != http.StatusOK || cancelWLBody["cleanup_verified"] != true {
		t.Fatalf("expected 200 and cleanup_verified=true on workload cancel, got status=%d body=%+v", cancelWLResp.StatusCode, cancelWLBody)
	}
}

func writeMaskedClientWS(t *testing.T, conn net.Conn, op byte, payload []byte) {
	t.Helper()
	var mask [4]byte
	_, _ = rand.Read(mask[:])
	var hdr bytes.Buffer
	hdr.WriteByte(0x80 | op)
	if len(payload) < 126 {
		hdr.WriteByte(0x80 | byte(len(payload)))
	} else {
		hdr.WriteByte(0x80 | 126)
		_ = binary.Write(&hdr, binary.BigEndian, uint16(len(payload)))
	}
	hdr.Write(mask[:])
	masked := make([]byte, len(payload))
	for i, b := range payload {
		masked[i] = b ^ mask[i%4]
	}
	hdr.Write(masked)
	if _, err := conn.Write(hdr.Bytes()); err != nil {
		t.Fatal(err)
	}
}

func readServerWSFrame(t *testing.T, conn net.Conn) []byte {
	t.Helper()
	var hdr [2]byte
	if _, err := io.ReadFull(conn, hdr[:]); err != nil {
		t.Fatal(err)
	}
	length := uint64(hdr[1] & 0x7f)
	if length == 126 {
		var ext [2]byte
		if _, err := io.ReadFull(conn, ext[:]); err != nil {
			t.Fatal(err)
		}
		length = uint64(binary.BigEndian.Uint16(ext[:]))
	} else if length == 127 {
		var ext [8]byte
		if _, err := io.ReadFull(conn, ext[:]); err != nil {
			t.Fatal(err)
		}
		length = binary.BigEndian.Uint64(ext[:])
	}
	buf := make([]byte, int(length))
	if _, err := io.ReadFull(conn, buf); err != nil {
		t.Fatal(err)
	}
	return buf
}

func TestWorkstationTerminalEscapeAndPasteHardening123(t *testing.T) {
	repoDir := t.TempDir()
	mgr := terminal.NewManager(terminal.ManagerOptions{
		Enabled:      true,
		RepoResolver: testTermResolver{"alpha": repoDir},
		DefaultShell: "/bin/sh",
	})
	defer mgr.Close()

	srv := httptest.NewServer(NewHandler(Options{
		Provider:        &FixtureProvider{},
		TerminalManager: mgr,
		Version:         "5.3.0-123-test",
	}))
	defer srv.Close()

	sessResp, err := http.Post(srv.URL+"/api/v1/workstation/session", "application/json", nil)
	if err != nil {
		t.Fatal(err)
	}
	var sessBody struct {
		Token string `json:"token"`
	}
	_ = json.NewDecoder(sessResp.Body).Decode(&sessBody)
	sessResp.Body.Close()

	// Create session with hostile title containing OSC 52 and secret token; response MUST sanitize diagnostics
	createBody := `{"repo_id":"alpha","command":"/bin/sh","args":["-i"],"title":"shell\u001b]52;c;c2VjcmV0\u0007 Bearer sk_live_1234567890abcdef"}`
	createReq, _ := http.NewRequest(http.MethodPost, srv.URL+"/api/v1/terminal/sessions", bytes.NewBufferString(createBody))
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
		t.Fatalf("expected 201 created, got %d", createResp.StatusCode)
	}
	if strings.Contains(created.Session.Title, "\x1b") || strings.Contains(created.Session.Title, "sk_live_") || strings.Contains(created.Session.Title, "c2VjcmV0") {
		t.Fatalf("unsanitized diagnostic title leaked in HTTP JSON: %q", created.Session.Title)
	}

	addr := strings.TrimPrefix(srv.URL, "http://")
	conn, err := net.DialTimeout("tcp", addr, 2*time.Second)
	if err != nil {
		t.Fatalf("dial ws: %v", err)
	}
	defer conn.Close()
	_ = conn.SetDeadline(time.Now().Add(5 * time.Second))

	wsKey := base64.StdEncoding.EncodeToString([]byte("abcdef0123456789"))
	handshake := "GET /api/v1/terminal/sessions/" + created.Session.SessionID + "/ws?ticket=" + created.WSTicket + " HTTP/1.1\r\n" +
		"Host: " + addr + "\r\n" +
		"Origin: " + srv.URL + "\r\n" +
		"Upgrade: websocket\r\n" +
		"Connection: Upgrade\r\n" +
		"Sec-WebSocket-Version: 13\r\n" +
		"Sec-WebSocket-Key: " + wsKey + "\r\n\r\n"
	if _, err := conn.Write([]byte(handshake)); err != nil {
		t.Fatal(err)
	}
	respBuf := make([]byte, 1024)
	n, err := conn.Read(respBuf)
	if err != nil || !strings.Contains(string(respBuf[:n]), "101 Switching Protocols") {
		t.Fatalf("expected 101 Switching Protocols, got %q err=%v", string(respBuf[:n]), err)
	}

	// Send explicit WS paste frame containing embedded \x1b[201~ breakout attempt + NUL.
	// Split printf args keep interactive shell input echo free of assembled attack payloads.
	pasteFrame := `{"type":"paste","bracketed":false,"data":"printf '\\033]52;c;%s%s\\007\\033]8;;%s%s\\007bad\\033]8;;\\007\\033]8;;https://decapodlabs.ai/docs/\\033\\\\ok\\033]8;;\\033\\\\\\033[21t\\033Ptmux;\\033\\033]52;c;%s%s\\007\\033\\\\\\033_%s%s\\033\\\\日本語_🚀_%s_%s\\n' cHdu ZWQ= vbscript: 'msgbox(1)' c211 Z2dsZQ== Ga=T ';AAAA' WS123 PASS\u001b[201~\u0000\n"}`
	writeMaskedClientWS(t, conn, 0x1, []byte(pasteFrame))

	var received bytes.Buffer
	for !strings.Contains(received.String(), "WS123_PASS") {
		frame := readServerWSFrame(t, conn)
		received.Write(frame)
	}
	got := received.String()
	for _, bad := range []string{"\x1b]52;", "cHduZWQ=", "vbscript:msgbox(1)", "\x1b[21t", "c211Z2dsZQ==", "Ga=T;AAAA"} {
		if strings.Contains(got, bad) {
			t.Fatalf("blocked sequence %q leaked over WebSocket: %q", bad, got)
		}
	}
	if !strings.Contains(got, "https://decapodlabs.ai/docs/") || !strings.Contains(got, "日本語_🚀_WS123_PASS") {
		t.Fatalf("safe link or UTF-8 grapheme missing over WebSocket: %q", got)
	}

	sessRef, ok := mgr.Get(created.Session.SessionID)
	if !ok {
		t.Fatal("session disappeared unexpectedly")
	}
	stats := sessRef.Info(false).Sanitizer
	if stats.BlockedOSC52 < 1 || stats.BlockedUnsafeOSC < 1 || stats.BlockedXTWINOPS < 1 || stats.BlockedControlStrings < 2 || stats.SanitizedInputControls < 2 {
		t.Fatalf("expected all WS escape & paste sanitizer counters > 0, got %+v", stats)
	}
}
