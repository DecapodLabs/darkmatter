package server

import (
	"bytes"
	"database/sql"
	"encoding/base64"
	"encoding/json"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/DecapodLabs/darkmatter/internal/snapshot"
	"github.com/DecapodLabs/darkmatter/internal/terminal"
	_ "modernc.org/sqlite"
)

func TestSecurityIsolation121_SessionEpochRotationRevocationAndWSTeardown(t *testing.T) {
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
		Version:         "5.5.0-sec-121",
	}))
	defer srv.Close()

	// Mint epoch 1 session
	resp1, err := http.Post(srv.URL+"/api/v1/workstation/session", "application/json", nil)
	if err != nil {
		t.Fatal(err)
	}
	var s1 struct {
		Token        string         `json:"token"`
		SessionID    string         `json:"session_id"`
		SessionEpoch uint64         `json:"session_epoch"`
		Capabilities map[string]any `json:"capabilities"`
	}
	_ = json.NewDecoder(resp1.Body).Decode(&s1)
	cookies1 := resp1.Cookies()
	resp1.Body.Close()
	if s1.Token == "" || s1.SessionEpoch != 1 || len(cookies1) == 0 {
		t.Fatalf("expected epoch 1 token + HttpOnly SameSite=Strict cookie, got epoch=%d cookies=%d", s1.SessionEpoch, len(cookies1))
	}
	if !cookies1[0].HttpOnly || cookies1[0].SameSite != http.SameSiteStrictMode {
		t.Fatalf("expected HttpOnly SameSite=Strict cookie, got %+v", cookies1[0])
	}
	if s1.Capabilities["surface_class_default"] != terminal.SurfaceClassHumanShell ||
		s1.Capabilities["governed_proof_capable"] != false ||
		s1.Capabilities["authority_class_default"] != terminal.AuthorityClassLocalHumanInteractive {
		t.Fatalf("expected explicit human_shell defaults in capabilities, got %+v", s1.Capabilities)
	}

	// Create PTY session and grab WS ticket under epoch 1
	crReq, _ := http.NewRequest(http.MethodPost, srv.URL+"/api/v1/terminal/sessions", bytes.NewBufferString(`{"repo_id":"alpha","command":"/bin/sh","args":["-i"]}`))
	crReq.Header.Set(WorkstationTokenHeader, s1.Token)
	crResp, err := http.DefaultClient.Do(crReq)
	if err != nil {
		t.Fatal(err)
	}
	var created struct {
		Session  terminal.SessionInfo `json:"session"`
		WSTicket string               `json:"ws_ticket"`
	}
	_ = json.NewDecoder(crResp.Body).Decode(&created)
	crResp.Body.Close()
	if crResp.StatusCode != http.StatusCreated {
		t.Fatalf("expected 201 terminal create, got %d", crResp.StatusCode)
	}

	// Mint a second WS ticket under epoch 1 to test stale-ticket rejection after rotation
	tReq, _ := http.NewRequest(http.MethodPost, srv.URL+"/api/v1/terminal/sessions/"+created.Session.SessionID+"/ticket", nil)
	tReq.Header.Set(WorkstationTokenHeader, s1.Token)
	tResp, err := http.DefaultClient.Do(tReq)
	if err != nil {
		t.Fatal(err)
	}
	var extraTicket struct {
		WSTicket string `json:"ws_ticket"`
	}
	_ = json.NewDecoder(tResp.Body).Decode(&extraTicket)
	tResp.Body.Close()

	// Connect live WebSocket under epoch 1
	addr := strings.TrimPrefix(srv.URL, "http://")
	conn, err := net.DialTimeout("tcp", addr, 2*time.Second)
	if err != nil {
		t.Fatalf("dial ws: %v", err)
	}
	defer conn.Close()
	_ = conn.SetDeadline(time.Now().Add(4 * time.Second))
	wsKey := base64.StdEncoding.EncodeToString([]byte("epoch1wskey12345"))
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
	hdrBuf := make([]byte, 512)
	n, err := conn.Read(hdrBuf)
	if err != nil || !strings.Contains(string(hdrBuf[:n]), "101 Switching Protocols") {
		t.Fatalf("expected 101 Switching Protocols, got %q err=%v", string(hdrBuf[:n]), err)
	}

	// Rotate session -> epoch 2; epoch 1 token, cookie, extraTicket, and live WS MUST all be revoked/closed!
	rotReq, _ := http.NewRequest(http.MethodPost, srv.URL+"/api/v1/workstation/session/rotate", nil)
	rotReq.Header.Set(WorkstationTokenHeader, s1.Token)
	rotResp, err := http.DefaultClient.Do(rotReq)
	if err != nil {
		t.Fatal(err)
	}
	var s2 struct {
		Token                string `json:"token"`
		SessionEpoch         uint64 `json:"session_epoch"`
		PreviousEpochRevoked bool   `json:"previous_epoch_revoked"`
	}
	_ = json.NewDecoder(rotResp.Body).Decode(&s2)
	rotResp.Body.Close()
	if rotResp.StatusCode != http.StatusOK || s2.SessionEpoch != 2 || s2.Token == s1.Token || !s2.PreviousEpochRevoked {
		t.Fatalf("rotation failed: status=%d body=%+v", rotResp.StatusCode, s2)
	}

	// 1. Live epoch-1 WS connection MUST be severed by server on rotation
	_ = conn.SetReadDeadline(time.Now().Add(2 * time.Second))
	drain := make([]byte, 256)
	closed := false
	for i := 0; i < 16; i++ {
		if _, rErr := conn.Read(drain); rErr != nil {
			closed = true
			break
		}
	}
	if !closed {
		t.Fatal("expected epoch-1 WebSocket connection to be forcibly closed upon session rotation")
	}

	// 2. Replaying rotated epoch-1 token MUST fail 401 workstation_session_revoked
	staleReq, _ := http.NewRequest(http.MethodGet, srv.URL+"/api/v1/workstation/resources", nil)
	staleReq.Header.Set(WorkstationTokenHeader, s1.Token)
	staleResp, err := http.DefaultClient.Do(staleReq)
	if err != nil {
		t.Fatal(err)
	}
	staleBody, _ := io.ReadAll(staleResp.Body)
	staleResp.Body.Close()
	if staleResp.StatusCode != http.StatusUnauthorized || !strings.Contains(string(staleBody), "workstation_session_revoked") {
		t.Fatalf("expected 401 workstation_session_revoked for rotated token, got %d %s", staleResp.StatusCode, string(staleBody))
	}

	// 3. Stale epoch-1 cookie paired with new epoch-2 token MUST fail 401 workstation_session_epoch_mismatch
	staleCookieReq, _ := http.NewRequest(http.MethodGet, srv.URL+"/api/v1/workstation/resources", nil)
	staleCookieReq.Header.Set(WorkstationTokenHeader, s2.Token)
	staleCookieReq.AddCookie(cookies1[0])
	staleCookieResp, err := http.DefaultClient.Do(staleCookieReq)
	if err != nil {
		t.Fatal(err)
	}
	staleCookieBody, _ := io.ReadAll(staleCookieResp.Body)
	staleCookieResp.Body.Close()
	if staleCookieResp.StatusCode != http.StatusUnauthorized || !strings.Contains(string(staleCookieBody), "workstation_session_epoch_mismatch") {
		t.Fatalf("expected 401 workstation_session_epoch_mismatch for stale cookie, got %d %s", staleCookieResp.StatusCode, string(staleCookieBody))
	}

	// 4. Stale epoch-1 WS ticket MUST fail 401 after rotation
	staleTicketReq, _ := http.NewRequest(http.MethodGet, srv.URL+"/api/v1/terminal/sessions/"+created.Session.SessionID+"/ws?ticket="+extraTicket.WSTicket, nil)
	staleTicketReq.Header.Set("Origin", srv.URL)
	staleTicketResp, err := http.DefaultClient.Do(staleTicketReq)
	if err != nil {
		t.Fatal(err)
	}
	staleTicketResp.Body.Close()
	if staleTicketResp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("expected 401 for pre-rotation WS ticket, got %d", staleTicketResp.StatusCode)
	}

	// 5. Explicit revoke (POST /session/revoke) permanently invalidates s2 even after a fresh session is minted!
	revReq, _ := http.NewRequest(http.MethodPost, srv.URL+"/api/v1/workstation/session/revoke", nil)
	revReq.Header.Set(WorkstationTokenHeader, s2.Token)
	revResp, err := http.DefaultClient.Do(revReq)
	if err != nil {
		t.Fatal(err)
	}
	revResp.Body.Close()
	if revResp.StatusCode != http.StatusOK {
		t.Fatalf("expected 200 on session revoke, got %d", revResp.StatusCode)
	}

	// Mint fresh epoch-4 session after revoke
	resp3, err := http.Post(srv.URL+"/api/v1/workstation/session", "application/json", nil)
	if err != nil {
		t.Fatal(err)
	}
	var s3 struct {
		Token        string `json:"token"`
		SessionEpoch uint64 `json:"session_epoch"`
	}
	_ = json.NewDecoder(resp3.Body).Decode(&s3)
	resp3.Body.Close()
	if s3.Token == "" || s3.Token == s2.Token || s3.Token == s1.Token || s3.SessionEpoch <= s2.SessionEpoch {
		t.Fatalf("expected fresh token and higher epoch after revoke, got %+v", s3)
	}

	// Replaying s2 MUST STILL fail 401 workstation_session_revoked!
	replayS2, _ := http.NewRequest(http.MethodGet, srv.URL+"/api/v1/workstation/resources", nil)
	replayS2.Header.Set(WorkstationTokenHeader, s2.Token)
	replayS2Resp, err := http.DefaultClient.Do(replayS2)
	if err != nil {
		t.Fatal(err)
	}
	replayS2Resp.Body.Close()
	if replayS2Resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("expected 401 replaying revoked token s2, got %d", replayS2Resp.StatusCode)
	}

	// Cleanup terminal session using s3
	delReq, _ := http.NewRequest(http.MethodDelete, srv.URL+"/api/v1/terminal/sessions/"+created.Session.SessionID, nil)
	delReq.Header.Set(WorkstationTokenHeader, s3.Token)
	delResp, err := http.DefaultClient.Do(delReq)
	if err != nil {
		t.Fatal(err)
	}
	delResp.Body.Close()
}

func TestSecurityIsolation121_HumanShellVsManagedAgentCustodyAndScopeIsolation(t *testing.T) {
	repoA := t.TempDir()
	repoB := t.TempDir()
	outside := t.TempDir()
	_ = os.Symlink(outside, filepath.Join(repoA, "escape-link"))

	// Create a real read-only Decapod custody SQLite DB inside repoA with one claimed task and one unclaimed task
	decapodData := filepath.Join(repoA, ".decapod", "data")
	if err := os.MkdirAll(decapodData, 0o755); err != nil {
		t.Fatal(err)
	}
	db, err := sql.Open("sqlite", filepath.Join(decapodData, "decapod.db"))
	if err != nil {
		t.Fatal(err)
	}
	_, err = db.Exec(`
		CREATE TABLE tasks (id TEXT PRIMARY KEY, title TEXT, status TEXT, assigned_to TEXT, owner TEXT);
		INSERT INTO tasks VALUES ('task_claimed_1', 'Governed task', 'open', 'agent-1', 'agent-1');
		INSERT INTO tasks VALUES ('task_unclaimed_2', 'Unclaimed task', 'open', '', '');
		INSERT INTO tasks VALUES ('task_done_3', 'Completed task', 'done', 'agent-1', 'agent-1');
	`)
	if err != nil {
		db.Close()
		t.Fatal(err)
	}
	db.Close()

	resolver := testTermResolver{"alpha": repoA, "beta": repoB}
	mgr := terminal.NewManager(terminal.ManagerOptions{
		Enabled:      true,
		RepoResolver: resolver,
		DefaultShell: "/bin/sh",
	})
	defer mgr.Close()

	srv := httptest.NewServer(NewHandler(Options{
		Provider:        &ownershipQualProvider{defaultRepo: "alpha", roots: map[string]string{"alpha": repoA, "beta": repoB}},
		TerminalManager: mgr,
		Version:         "5.5.0-sec-121",
	}))
	defer srv.Close()

	sResp, _ := http.Post(srv.URL+"/api/v1/workstation/session", "application/json", nil)
	var sess struct {
		Token string `json:"token"`
	}
	_ = json.NewDecoder(sResp.Body).Decode(&sess)
	sResp.Body.Close()

	postJSON := func(path, body string) (int, map[string]any) {
		req, _ := http.NewRequest(http.MethodPost, srv.URL+path, bytes.NewBufferString(body))
		req.Header.Set(WorkstationTokenHeader, sess.Token)
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer resp.Body.Close()
		var out map[string]any
		_ = json.NewDecoder(resp.Body).Decode(&out)
		return resp.StatusCode, out
	}

	// 1. Ordinary human shell MUST carry exact non-governed labels
	st, created := postJSON("/api/v1/terminal/sessions", `{"repo_id":"alpha","user_id":"alice","command":"/bin/sh","args":["-i"]}`)
	if st != http.StatusCreated {
		t.Fatalf("expected 201 human shell, got %d %+v", st, created)
	}
	si := created["session"].(map[string]any)
	if si["surface_class"] != terminal.SurfaceClassHumanShell ||
		si["governed_proof_capable"] != false ||
		si["authority_class"] != terminal.AuthorityClassLocalHumanInteractive ||
		si["grants_governed_proof"] != false ||
		si["decapod_custody_verified"] != false {
		t.Fatalf("human_shell missing required non-governed labels: %+v", si)
	}
	humanSID := si["session_id"].(string)

	// 2. Human shell attempting to mint governed proof or escalate to managed_agent MUST fail 403
	for _, body := range []string{
		`{"repo_id":"alpha","claims_governed_proof":true}`,
		`{"repo_id":"alpha","governed_proof_capable":true}`,
		`{"repo_id":"alpha","grants_governed_proof":true}`,
		`{"repo_id":"alpha","decapod_admission_ref":"forged_adm_1"}`,
	} {
		code, errPayload := postJSON("/api/v1/terminal/sessions", body)
		if code != http.StatusForbidden || errPayload["error"] != "human_shell_cannot_mint_governed_proof" {
			t.Fatalf("expected 403 human_shell_cannot_mint_governed_proof for %s, got %d %+v", body, code, errPayload)
		}
	}
	code, claimResp := postJSON("/api/v1/terminal/sessions/"+humanSID+"/claim-proof", `{"proof":"fake"}`)
	if code != http.StatusForbidden || claimResp["error"] != "human_shell_cannot_mint_governed_proof" {
		t.Fatalf("expected 403 on /claim-proof, got %d %+v", code, claimResp)
	}
	code, escResp := postJSON("/api/v1/workstation/workloads", `{"workload_id":"wl-esc-1","repo_id":"alpha","kind":"managed_agent","requested_adapter":"host_process","session_id":"`+humanSID+`","task_id":"task_claimed_1","authority_ref":"adm-1"}`)
	if code != http.StatusForbidden || escResp["error"] != "human_shell_cannot_escalate_to_managed_agent" {
		t.Fatalf("expected 403 human_shell_cannot_escalate_to_managed_agent, got %d %+v", code, escResp)
	}
	code, proofEscResp := postJSON("/api/v1/workstation/workloads", `{"workload_id":"wl-esc-2","repo_id":"alpha","kind":"local_human_shell","requested_adapter":"host_process","grants_authority":true}`)
	if code != http.StatusForbidden || proofEscResp["error"] != "governed_proof_escalation_denied" {
		t.Fatalf("expected 403 governed_proof_escalation_denied, got %d %+v", code, proofEscResp)
	}

	// 3. Wrong repo or wrong profile accessing humanSID MUST fail 403 session_scope_mismatch
	for _, q := range []string{"?repo=beta", "?user_id=bob"} {
		gReq, _ := http.NewRequest(http.MethodGet, srv.URL+"/api/v1/terminal/sessions/"+humanSID+q, nil)
		gReq.Header.Set(WorkstationTokenHeader, sess.Token)
		gResp, _ := http.DefaultClient.Do(gReq)
		gResp.Body.Close()
		if gResp.StatusCode != http.StatusForbidden {
			t.Fatalf("expected 403 session_scope_mismatch for GET %s, got %d", q, gResp.StatusCode)
		}
	}

	// 4. Managed agent execution without verified Decapod custody MUST fail 403
	for _, badManaged := range []string{
		`{"repo_id":"alpha","authority_profile":"managed_agent_execution","task_id":"task_claimed_1"}`,
		`{"repo_id":"alpha","authority_profile":"managed_agent_execution","task_id":"task_claimed_1","custody_branch":"main","decapod_session_id":"s1","decapod_admission_ref":"a1"}`,
		`{"repo_id":"alpha","authority_profile":"managed_agent_execution","task_id":"task_unclaimed_2","custody_branch":"agent/a1/task_unclaimed_2","decapod_session_id":"s1","decapod_admission_ref":"a1"}`,
		`{"repo_id":"alpha","authority_profile":"managed_agent_execution","task_id":"task_done_3","custody_branch":"agent/a1/task_done_3","decapod_session_id":"s1","decapod_admission_ref":"a1"}`,
		`{"repo_id":"beta","authority_profile":"managed_agent_execution","task_id":"task_claimed_1","custody_branch":"agent/a1/task_claimed_1","decapod_session_id":"s1","decapod_admission_ref":"a1"}`,
	} {
		code, mResp := postJSON("/api/v1/terminal/sessions", badManaged)
		if code != http.StatusForbidden {
			t.Fatalf("expected 403 decapod_custody_required for %s, got %d %+v", badManaged, code, mResp)
		}
	}

	// 5. Managed agent execution WITH real claimed Decapod task + isolated branch + session/admission succeeds cleanly (and still governed_proof_capable=false)
	code, okManaged := postJSON("/api/v1/terminal/sessions", `{"repo_id":"alpha","authority_profile":"managed_agent_execution","task_id":"task_claimed_1","custody_branch":"agent/agent-1/task_claimed_1","decapod_session_id":"ds_1","decapod_admission_ref":"adm_1","command":"/bin/sh","args":["-i"]}`)
	if code != http.StatusCreated {
		t.Fatalf("expected 201 for valid Decapod-custody managed_agent_execution, got %d %+v", code, okManaged)
	}
	msi := okManaged["session"].(map[string]any)
	if msi["surface_class"] != terminal.SurfaceClassManagedAgentShell ||
		msi["authority_class"] != terminal.AuthorityClassDecapodGovernedAgent ||
		msi["decapod_custody_verified"] != true ||
		msi["governed_proof_capable"] != false ||
		msi["grants_governed_proof"] != false {
		t.Fatalf("unexpected managed_agent session metadata: %+v", msi)
	}

	// 6. Symlink escape on journal and workload canonical_repo_root MUST fail closed 400/403
	escapeLink := filepath.Join(repoA, "escape-link")
	jReq, _ := http.NewRequest(http.MethodGet, srv.URL+"/api/v1/workstation/journal?user_id=alice&repo_root="+url.QueryEscape(escapeLink), nil)
	jReq.Header.Set(WorkstationTokenHeader, sess.Token)
	jResp, _ := http.DefaultClient.Do(jReq)
	jResp.Body.Close()
	if jResp.StatusCode != http.StatusForbidden {
		t.Fatalf("expected 403 repo_root_escape_denied for symlink journal repo_root, got %d", jResp.StatusCode)
	}
	code, wlEsc := postJSON("/api/v1/workstation/workloads", `{"workload_id":"wl-sym","repo_id":"alpha","canonical_repo_root":`+mustJSONString(escapeLink)+`,"kind":"local_human_shell","requested_adapter":"host_process"}`)
	if code != http.StatusForbidden || wlEsc["error"] != "repo_root_escape_denied" {
		t.Fatalf("expected 403 repo_root_escape_denied for symlink workload root, got %d %+v", code, wlEsc)
	}

	// Cleanup
	for _, id := range []string{humanSID, msi["session_id"].(string)} {
		dReq, _ := http.NewRequest(http.MethodDelete, srv.URL+"/api/v1/terminal/sessions/"+id, nil)
		dReq.Header.Set(WorkstationTokenHeader, sess.Token)
		dResp, _ := http.DefaultClient.Do(dReq)
		dResp.Body.Close()
	}
}

func TestSecurityIsolation121_ReadOnlyHostedEscalationAndBrowserPolicyEndpoint(t *testing.T) {
	// 1. Local --read-only server MUST return 403 on PTY, workloads, journal write, resources, runtime-adapters
	roSrv := httptest.NewServer(NewHandler(Options{
		Provider: &FixtureProvider{},
		ReadOnly: true,
		Version:  "5.5.0-ro-121",
	}))
	defer roSrv.Close()

	sResp, _ := http.Post(roSrv.URL+"/api/v1/workstation/session", "application/json", nil)
	var sess struct {
		Token string `json:"token"`
	}
	_ = json.NewDecoder(sResp.Body).Decode(&sess)
	sResp.Body.Close()

	for _, tc := range []struct {
		method string
		path   string
		body   string
	}{
		{http.MethodPost, "/api/v1/terminal/sessions", `{"repo_id":"alpha"}`},
		{http.MethodGet, "/api/v1/terminal/sessions", ""},
		{http.MethodGet, "/api/v1/workstation/resources", ""},
		{http.MethodPost, "/api/v1/workstation/resources", ""},
		{http.MethodGet, "/api/v1/workstation/runtime-adapters", ""},
		{http.MethodGet, "/api/v1/workstation/workloads", ""},
		{http.MethodPost, "/api/v1/workstation/workloads", `{"workload_id":"w1","repo_id":"alpha","kind":"local_human_shell","requested_adapter":"host_process"}`},
		{http.MethodPut, "/api/v1/workstation/journal", `{"scope":{"local_user_id":"u1","canonical_repo_root":"/tmp"}}`},
	} {
		req, _ := http.NewRequest(tc.method, roSrv.URL+tc.path, bytes.NewBufferString(tc.body))
		req.Header.Set(WorkstationTokenHeader, sess.Token)
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		resp.Body.Close()
		if resp.StatusCode != http.StatusForbidden {
			t.Fatalf("--read-only %s %s expected 403, got %d", tc.method, tc.path, resp.StatusCode)
		}
	}

	// 2. Hosted / RemoteView authenticated client MUST receive 403 on ALL terminal & workstation routes (GET and POST!)
	remoteTok := "dm_rv_isolation_121_token_abcdef0123456789"
	rvAuth, err := NewRemoteViewAuthorizer(RemoteViewConfig{
		SchemaVersion: RemoteViewSchemaVersion,
		Enabled:       true,
		OrgID:         "org-alpha",
		AllowedHosts:  []string{"127.0.0.1"},
		Tokens: []RemoteViewTokenSpec{
			{
				TokenID:      "tok-121",
				Token:        remoteTok,
				Principal:    "observer@org-alpha.invalid",
				OrgID:        "org-alpha",
				AllowedRepos: []string{"alpha"},
				ExpiresAt:    time.Now().Add(time.Hour),
			},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	rvSrv := httptest.NewServer(NewHandler(Options{
		Provider:   &FixtureProvider{},
		RemoteView: rvAuth,
		Version:    "5.5.0-rv-121",
	}))
	defer rvSrv.Close()

	for _, tc := range []struct {
		method string
		path   string
	}{
		{http.MethodPost, "/api/v1/workstation/session"},
		{http.MethodPost, "/api/v1/terminal/sessions"},
		{http.MethodGet, "/api/v1/terminal/sessions"},
		{http.MethodGet, "/api/v1/terminal/sessions/pty_1/ws"},
		{http.MethodGet, "/api/v1/workstation/resources"},
		{http.MethodPost, "/api/v1/workstation/resources"},
		{http.MethodGet, "/api/v1/workstation/runtime-adapters"},
		{http.MethodGet, "/api/v1/workstation/workloads"},
		{http.MethodPost, "/api/v1/workstation/workloads"},
		{http.MethodGet, "/api/v1/workstation/journal"},
		{http.MethodPost, "/api/v1/workstation/browser/evaluate-url"},
	} {
		req, _ := http.NewRequest(tc.method, rvSrv.URL+tc.path, nil)
		req.Header.Set("Authorization", "Bearer "+remoteTok)
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		resp.Body.Close()
		if resp.StatusCode != http.StatusForbidden {
			t.Fatalf("hosted/remote %s %s expected 403 Forbidden, got %d", tc.method, tc.path, resp.StatusCode)
		}
	}

	// 3. Server-side browser URL policy endpoint blocks SSRF/schemes/redirects/popups/downloads & carries ZeroSecretGate
	for _, body := range []string{
		`{"mode":"navigate","url":"file:///etc/passwd"}`,
		`{"mode":"navigate","url":"javascript:alert(1)"}`,
		`{"mode":"navigate","url":"data:text/html,<h1>x</h1>"}`,
		`{"mode":"navigate","url":"http://169.254.169.254/latest/meta-data/"}`,
		`{"mode":"navigate","url":"https://10.0.0.1/"}`,
		`{"mode":"navigate","url":"https://192.168.1.1/"}`,
		`{"mode":"navigate","url":"https://172.16.0.1/"}`,
		`{"mode":"navigate","url":"https://foo.local/"}`,
		`{"mode":"redirect","from_url":"https://decapodlabs.ai/","url":"http://127.0.0.1:8080/"}`,
		`{"mode":"popup","url":"https://decapodlabs.ai/docs/","user_gesture":false}`,
		`{"mode":"download","url":"https://decapodlabs.ai/docs/","content_disposition":"attachment; filename=x.dmg"}`,
	} {
		req, _ := http.NewRequest(http.MethodPost, roSrv.URL+"/api/v1/workstation/browser/evaluate-url", bytes.NewBufferString(body))
		req.Header.Set(WorkstationTokenHeader, sess.Token)
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		resp.Body.Close()
		if resp.StatusCode != http.StatusForbidden {
			t.Fatalf("expected 403 browser_navigation_denied for %s, got %d", body, resp.StatusCode)
		}
		if resp.Header.Get("X-Darkmatter-Secret-Gate") != "enforced" {
			t.Fatalf("expected X-Darkmatter-Secret-Gate: enforced on evaluate-url")
		}
	}
	okEvalReq, _ := http.NewRequest(http.MethodPost, roSrv.URL+"/api/v1/workstation/browser/evaluate-url",
		bytes.NewBufferString(`{"mode":"navigate","url":"https://decapodlabs.ai/docs/darkmatter/"}`))
	okEvalReq.Header.Set(WorkstationTokenHeader, sess.Token)
	okEvalResp, err := http.DefaultClient.Do(okEvalReq)
	if err != nil {
		t.Fatal(err)
	}
	okEvalResp.Body.Close()
	if okEvalResp.StatusCode != http.StatusOK {
		t.Fatalf("expected 200 for safe public HTTPS docs URL, got %d", okEvalResp.StatusCode)
	}
}

func TestSecurityIsolation121_SecretsRedactionAndCrossHarness130NegativeControls(t *testing.T) {
	// 1. Verify centralized RedactSecretText and NewRedactingWriter scrub every secret class
	syntheticStripeLive := "sk_" + "live_" + "1234567890abcdef1234"
	syntheticStripeTest := "sk_" + "test_" + "abcdef1234567890abcd"
	syntheticWhsec := "whsec_" + "1234567890abcdef123456"
	syntheticGH := "ghp_" + strings.Repeat("a", 36)
	syntheticSupa := "sbp_" + strings.Repeat("b", 28)
	syntheticSupaSec := "sb_" + "secret_" + "1234567890abcdef1234"
	syntheticNIM := "nvapi-" + "1234567890abcdef1234"
	syntheticJWT := "eyJhbGciOiJIUzI1NiJ9.eyJzdWIiOiIxMjM0NTY3ODkwIn0.abcdef1234567890"
	syntheticPEM := "-----BEGIN PRIVATE KEY-----\nMIIEvQIBADANBgkqhkiG9w0BAQE\n-----END PRIVATE KEY-----"

	rawLog := strings.Join([]string{
		"Authorization: Bearer super_secret_bearer_token_987654321",
		"Cookie: dm_ws_epoch=1.deadbeef; session=secret123",
		"X-Darkmatter-Workstation-Token: deadbeefcafebabe1234567890",
		"url=http://127.0.0.1:3000/ws?token=query_secret_987654&ticket=ws_ticket_secret_98765",
		syntheticStripeLive, syntheticStripeTest, syntheticWhsec,
		syntheticGH, syntheticSupa, syntheticSupaSec, syntheticNIM, syntheticJWT, syntheticPEM,
		"\x1b]52;c;cHduZWQ=\x07",
	}, "\n")

	var logBuf bytes.Buffer
	rw := NewRedactingWriter(&logBuf)
	if _, err := rw.Write([]byte(rawLog + "\n")); err != nil {
		t.Fatal(err)
	}
	redacted := logBuf.String()
	for _, needle := range []string{
		"super_secret_bearer_token_987654321",
		"deadbeefcafebabe1234567890",
		"query_secret_987654",
		"ws_ticket_secret_98765",
		syntheticStripeLive, syntheticStripeTest, syntheticWhsec,
		syntheticGH, syntheticSupa, syntheticSupaSec, syntheticNIM, syntheticJWT,
		"MIIEvQIBADANBgkqhkiG9w0BAQE",
		"\x1b]52;",
	} {
		if strings.Contains(redacted, needle) {
			t.Fatalf("secret %q survived RedactSecretText/NewRedactingWriter: %s", needle, redacted)
		}
	}

	// 2. #130 Cross-Harness Isolation Negative Controls:
	// malicious observations/spans/tool outputs/error logs, external-origin injection,
	// wrong repo/account, consent withdrawal, cache/export zero leakage, source-side redaction,
	// metadata-only defaults, zero operation/file/transcript authority, local zero unexpected egress!
	head := "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"
	snap := snapshot.Snapshot{
		SchemaVersion: snapshot.SchemaVersion,
		Source: snapshot.Source{
			Mode:       "local_sqlite",
			Repository: "DecapodLabs/darkmatter",
			Freshness:  "live",
			ReadOnly:   true,
			HeadSHA:    head,
		},
	}
	prov := &ownershipQualProvider{
		defaultRepo: "alpha",
		repos:       map[string]snapshot.Snapshot{"alpha": snap, "beta": snap},
		roots:       map[string]string{"alpha": t.TempDir(), "beta": t.TempDir()},
	}
	obs := &stubCrossHarnessObserver{
		obs: CrossHarnessRawObservation{
			Sessions: []CrossHarnessRawSession{
				{
					SessionID:        "sess_malicious_130",
					Harness:          "claude-code",
					AdapterID:        "pincher.observation.v1",
					AdapterKind:      "pincher_observation",
					Provider:         "anthropic",
					Model:            "claude-sonnet-4-6",
					RepoID:           "alpha",
					AccountID:        "org-alpha",
					OrgID:            "org-alpha",
					ObservedRevision: head,
					Freshness:        "observed",
					ExternalOnly:     true,
					RawConversation:  "PRIVATE_TRANSCRIPT_MUST_NEVER_APPEAR",
					HiddenReasoning:  "PRIVATE_COT_MUST_NEVER_APPEAR",
					ExtraSensitiveMap: map[string]any{
						"secret_cookie": "Cookie: sid=evil123",
					},
					Spans: []CrossHarnessRawSpan{
						{
							SpanID:          "sp_hostile_1",
							Kind:            "tool_call",
							Title:           "\x1b]52;c;cHduZWQ=\x07<script>alert(1)</script> err " + syntheticSupa + " " + syntheticStripeLive + " ?token=leaked_query_12345",
							ToolName:        "exec " + syntheticGH + " " + syntheticWhsec,
							RawPrompt:       "RAW_PROMPT_MUST_NEVER_APPEAR",
							HiddenReasoning: "SPAN_HIDDEN_REASONING_MUST_NEVER_APPEAR",
							StartedAt:       "2026-12-25T10:00:00Z",
							Seq:             1,
							Status:          "error",
						},
					},
				},
				{
					SessionID:        "sess_foreign_repo_beta",
					Harness:          "codex",
					AdapterID:        "pincher.observation.v1",
					AdapterKind:      "pincher_observation",
					RepoID:           "beta",
					AccountID:        "org-beta",
					OrgID:            "org-beta",
					ObservedRevision: head,
					ExternalOnly:     true,
				},
			},
		},
	}

	hLocal := NewHandler(Options{
		Provider:             prov,
		CrossHarnessObserver: obs,
		Version:              "5.5.0-sec-121",
	})
	localSrv := httptest.NewServer(hLocal)
	defer localSrv.Close()

	// 2a. External-origin injection against #130 MUST be rejected 403
	evilOriginReq, _ := http.NewRequest(http.MethodGet, localSrv.URL+"/api/v1/sessions/cross-harness?repo=alpha&opt_in=true", nil)
	evilOriginReq.Header.Set("Origin", "https://attacker.example")
	evilOriginResp, _ := http.DefaultClient.Do(evilOriginReq)
	evilOriginResp.Body.Close()
	if evilOriginResp.StatusCode != http.StatusForbidden {
		t.Fatalf("expected 403 on cross-origin #130 request, got %d", evilOriginResp.StatusCode)
	}

	// 2b. Opt-in=true returns scrubbed metadata-only payload behind ZeroSecretGate with zero raw transcripts/secrets/ANSI
	optInResp, err := http.Get(localSrv.URL + "/api/v1/sessions/cross-harness?repo=alpha&opt_in=true")
	if err != nil {
		t.Fatal(err)
	}
	optInBytes, _ := io.ReadAll(optInResp.Body)
	optInResp.Body.Close()
	if optInResp.StatusCode != http.StatusOK {
		t.Fatalf("expected 200 on opt_in=true #130, got %d: %s", optInResp.StatusCode, string(optInBytes))
	}
	if optInResp.Header.Get("X-Darkmatter-Secret-Gate") != "enforced" {
		t.Fatalf("expected X-Darkmatter-Secret-Gate: enforced on #130")
	}
	if optInResp.Header.Get("Cache-Control") != "no-store" {
		t.Fatalf("expected Cache-Control: no-store on #130, got %q", optInResp.Header.Get("Cache-Control"))
	}
	rawBodyStr := string(optInBytes)
	for _, forbidden := range []string{
		"PRIVATE_TRANSCRIPT_MUST_NEVER_APPEAR",
		"PRIVATE_COT_MUST_NEVER_APPEAR",
		"RAW_PROMPT_MUST_NEVER_APPEAR",
		"SPAN_HIDDEN_REASONING_MUST_NEVER_APPEAR",
		syntheticSupa, syntheticStripeLive, syntheticGH, syntheticWhsec,
		"leaked_query_12345",
		"\x1b]52;",
		"cHduZWQ=",
		"sess_foreign_repo_beta",
	} {
		if strings.Contains(rawBodyStr, forbidden) {
			t.Fatalf("#130 response leaked forbidden string %q", forbidden)
		}
	}
	var chResp CrossHarnessResponse
	if err := json.Unmarshal(optInBytes, &chResp); err != nil {
		t.Fatal(err)
	}
	if !chResp.Invariants.MetadataOnlyDefault ||
		chResp.Invariants.GrantsAuthority ||
		chResp.Invariants.ExternalObservationsAuthorizeWork ||
		chResp.Invariants.GrantsFileAccess ||
		chResp.Invariants.GrantsTranscriptAccess ||
		!chResp.Invariants.ImplicitUploadDisabled ||
		!chResp.Invariants.LocalZeroUnexpectedEgress {
		t.Fatalf("#130 invariants violated: %+v", chResp.Invariants)
	}
	if len(chResp.Sessions) != 1 || chResp.Sessions[0].SecretsRedacted < 1 {
		t.Fatalf("expected 1 scrubbed alpha session with secrets_redacted>=1, got %+v", chResp.Sessions)
	}
	if !strings.HasPrefix(chResp.Sessions[0].StableRef, "dm-ref:v1:") {
		t.Fatalf("expected redacted stable_ref export, got %q", chResp.Sessions[0].StableRef)
	}

	// 2c. Consent withdrawal (opt_in=false immediately after opt_in=true) MUST return zero external sessions and zero cache leakage!
	withdrawnResp, err := http.Get(localSrv.URL + "/api/v1/sessions/cross-harness?repo=alpha&opt_in=false")
	if err != nil {
		t.Fatal(err)
	}
	withdrawnBytes, _ := io.ReadAll(withdrawnResp.Body)
	withdrawnResp.Body.Close()
	if withdrawnResp.StatusCode != http.StatusOK {
		t.Fatalf("expected 200 on opt_in=false consent withdrawal, got %d", withdrawnResp.StatusCode)
	}
	if strings.Contains(string(withdrawnBytes), "sess_malicious_130") {
		t.Fatalf("consent withdrawal leaked previously observed external session: %s", string(withdrawnBytes))
	}
	var chWithdrawn CrossHarnessResponse
	_ = json.Unmarshal(withdrawnBytes, &chWithdrawn)
	if chWithdrawn.OptInEnabled || chWithdrawn.TotalSessions != 0 {
		t.Fatalf("expected 0 sessions after consent withdrawal, got opt_in=%v total=%d", chWithdrawn.OptInEnabled, chWithdrawn.TotalSessions)
	}
}

func mustJSONString(s string) string {
	b, _ := json.Marshal(s)
	return string(b)
}
