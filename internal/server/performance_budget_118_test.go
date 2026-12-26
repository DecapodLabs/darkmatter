package server

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/DecapodLabs/darkmatter/internal/snapshot"
	"github.com/DecapodLabs/darkmatter/internal/sqliteadapter"
	"github.com/DecapodLabs/darkmatter/internal/terminal"
	"github.com/DecapodLabs/darkmatter/internal/workstation"
)

func TestWorkstationPerformanceEndpointOptInZeroSecretAndSecurityIsolation118(t *testing.T) {
	root, cleanup := initTestGitDecapodRepo(t, "repo-perf-118")
	defer cleanup()

	prov := &SQLiteProvider{Reader: sqliteadapter.New(root)}
	canary := "DARKMATTER_SECRET_CANARY_PERF118"
	handler := NewHandler(Options{
		Provider:           prov,
		SecretGateCanaries: []string{canary},
		Version:            "5.4.0-perf-118",
	})
	srv := httptest.NewServer(handler)
	defer srv.Close()

	// 1. Missing auth token -> 401
	unauthResp, err := http.Get(srv.URL + "/api/v1/workstation/performance")
	if err != nil {
		t.Fatal(err)
	}
	unauthResp.Body.Close()
	if unauthResp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("expected 401 without workstation token, got %d", unauthResp.StatusCode)
	}

	// Mint local session token
	sessResp, err := http.Post(srv.URL+"/api/v1/workstation/session", "application/json", nil)
	if err != nil {
		t.Fatal(err)
	}
	var sess struct {
		Token string `json:"token"`
	}
	_ = json.NewDecoder(sessResp.Body).Decode(&sess)
	sessResp.Body.Close()
	if sess.Token == "" {
		t.Fatal("missing workstation token")
	}

	// 2. Cross-origin CSRF attempt -> 403
	csrfReq, _ := http.NewRequest(http.MethodGet, srv.URL+"/api/v1/workstation/performance", nil)
	csrfReq.Header.Set(WorkstationTokenHeader, sess.Token)
	csrfReq.Header.Set("Origin", "https://attacker.example")
	csrfResp, err := http.DefaultClient.Do(csrfReq)
	if err != nil {
		t.Fatal(err)
	}
	csrfResp.Body.Close()
	if csrfResp.StatusCode != http.StatusForbidden {
		t.Fatalf("expected 403 for cross-origin performance request, got %d", csrfResp.StatusCode)
	}

	// 3. Export blocked fail-closed until opt-in enabled (403)
	expBlockedReq, _ := http.NewRequest(http.MethodGet, srv.URL+"/api/v1/workstation/performance?export=1", nil)
	expBlockedReq.Header.Set(WorkstationTokenHeader, sess.Token)
	expBlockedResp, err := http.DefaultClient.Do(expBlockedReq)
	if err != nil {
		t.Fatal(err)
	}
	expBlockedResp.Body.Close()
	if expBlockedResp.StatusCode != http.StatusForbidden {
		t.Fatalf("expected 403 on ?export=1 before opt-in, got %d", expBlockedResp.StatusCode)
	}

	// 4. Enable opt-in via POST, exercise real routes, export sanitized JSON behind ZeroSecretGate
	enableReq, _ := http.NewRequest(http.MethodPost, srv.URL+"/api/v1/workstation/performance", bytes.NewBufferString(`{"enabled":true}`))
	enableReq.Header.Set(WorkstationTokenHeader, sess.Token)
	enableResp, err := http.DefaultClient.Do(enableReq)
	if err != nil {
		t.Fatal(err)
	}
	enableResp.Body.Close()
	if enableResp.StatusCode != http.StatusOK {
		t.Fatalf("expected 200 enabling perf opt-in, got %d", enableResp.StatusCode)
	}

	for _, ep := range []string{"/api/v1/repositories", "/api/v1/snapshot", "/api/scene/v1", "/api/v1/events/page?limit=20"} {
		r, err := http.Get(srv.URL + ep)
		if err != nil {
			t.Fatalf("GET %s: %v", ep, err)
		}
		_, _ = io.Copy(io.Discard, r.Body)
		r.Body.Close()
		if r.StatusCode != http.StatusOK {
			t.Fatalf("GET %s expected 200, got %d", ep, r.StatusCode)
		}
	}

	expReq, _ := http.NewRequest(http.MethodGet, srv.URL+"/api/v1/workstation/performance?export=1", nil)
	expReq.Header.Set(WorkstationTokenHeader, sess.Token)
	expResp, err := http.DefaultClient.Do(expReq)
	if err != nil {
		t.Fatal(err)
	}
	expBytes, _ := io.ReadAll(expResp.Body)
	expResp.Body.Close()
	if expResp.StatusCode != http.StatusOK {
		t.Fatalf("expected 200 exporting opted-in performance JSON, got %d: %s", expResp.StatusCode, string(expBytes))
	}
	if expResp.Header.Get("X-Darkmatter-Secret-Gate") != "enforced" {
		t.Fatalf("expected ZeroSecretGate enforced header, got %q", expResp.Header.Get("X-Darkmatter-Secret-Gate"))
	}
	if !strings.Contains(expResp.Header.Get("Content-Disposition"), "darkmatter-performance-export.json") {
		t.Fatalf("missing attachment filename header: %q", expResp.Header.Get("Content-Disposition"))
	}

	var exported workstation.PerformanceExport
	if err := json.Unmarshal(expBytes, &exported); err != nil {
		t.Fatalf("invalid exported perf JSON: %v", err)
	}
	if exported.SchemaVersion != workstation.PerformanceExportSchemaVersion || !exported.OptInEnabled || exported.TelemetryUpload {
		t.Fatalf("unexpected exported envelope: %+v", exported)
	}
	for _, cat := range []string{"repositories", "snapshot", "scene", "event_page"} {
		if exported.Latencies[cat].Count < 1 {
			t.Fatalf("expected >=1 latency sample for %q, got %+v", cat, exported.Latencies)
		}
	}
	expText := string(expBytes)
	for _, secret := range []string{root, sess.Token, canary, "/Users/", "/home/", "\u2014"} {
		if secret != "" && strings.Contains(expText, secret) {
			t.Fatalf("performance export leaked forbidden string %q", secret)
		}
	}

	// 5. Explicit --read-only mode blocks /api/v1/workstation/performance (403)
	roSrv := httptest.NewServer(NewHandler(Options{
		Provider:  prov,
		ReadOnly:  true,
		PerfOptIn: true,
	}))
	defer roSrv.Close()
	roSessResp, _ := http.Post(roSrv.URL+"/api/v1/workstation/session", "application/json", nil)
	var roSess struct{ Token string `json:"token"` }
	_ = json.NewDecoder(roSessResp.Body).Decode(&roSess)
	roSessResp.Body.Close()
	roReq, _ := http.NewRequest(http.MethodGet, roSrv.URL+"/api/v1/workstation/performance", nil)
	roReq.Header.Set(WorkstationTokenHeader, roSess.Token)
	roResp, err := http.DefaultClient.Do(roReq)
	if err != nil {
		t.Fatal(err)
	}
	roResp.Body.Close()
	if roResp.StatusCode != http.StatusForbidden {
		t.Fatalf("expected 403 in --read-only mode, got %d", roResp.StatusCode)
	}

	// 6. Remote-view mode blocks /api/v1/workstation/performance (403)
	rawTok := "dm_perf118_remote_token_0123456789abcdef"
	tokSum := sha256.Sum256([]byte(rawTok))
	rvAuth, err := NewRemoteViewAuthorizer(RemoteViewConfig{
		SchemaVersion: RemoteViewSchemaVersion,
		Enabled:       true,
		OrgID:         "org-perf-118",
		Tokens: []RemoteViewTokenSpec{{
			TokenID:      "tok-perf-118",
			TokenSHA256:  hex.EncodeToString(tokSum[:]),
			Principal:    "perf@example.invalid",
			OrgID:        "org-perf-118",
			AllowedRepos: []string{"default"},
			ExpiresAt:    time.Now().UTC().Add(time.Hour),
		}},
	})
	if err != nil {
		t.Fatalf("NewRemoteViewAuthorizer: %v", err)
	}
	rvSrv := httptest.NewServer(NewHandler(Options{
		Provider:   prov,
		RemoteView: rvAuth,
		PerfOptIn:  true,
	}))
	defer rvSrv.Close()
	rvReq, _ := http.NewRequest(http.MethodGet, rvSrv.URL+"/api/v1/workstation/performance", nil)
	rvReq.Header.Set("Authorization", "Bearer "+rawTok)
	rvResp, err := http.DefaultClient.Do(rvReq)
	if err != nil {
		t.Fatal(err)
	}
	rvResp.Body.Close()
	if rvResp.StatusCode != http.StatusForbidden {
		t.Fatalf("expected 403 in remote-view mode, got %d", rvResp.StatusCode)
	}
}

type stallingControlProvider struct {
	inner     SnapshotProvider
	mu        sync.Mutex
	stallCh   chan struct{}
	enteredCh chan struct{}
}

func (p *stallingControlProvider) Mode() string { return p.inner.Mode() }
func (p *stallingControlProvider) Watermark(ctx context.Context) string {
	return p.inner.Watermark(ctx)
}
func (p *stallingControlProvider) ReadSnapshot(ctx context.Context) (snapshot.Snapshot, error) {
	p.mu.Lock()
	ch := p.stallCh
	ent := p.enteredCh
	p.mu.Unlock()
	if ch != nil {
		if ent != nil {
			select {
			case ent <- struct{}{}:
			default:
			}
		}
		select {
		case <-ch:
		case <-ctx.Done():
			return snapshot.Snapshot{}, ctx.Err()
		}
	}
	return p.inner.ReadSnapshot(ctx)
}

func TestBackpressureAndStalledSourceNeverAlterProofOrPrivilege118(t *testing.T) {
	root, cleanup := initTestGitDecapodRepo(t, "repo-backpressure-118")
	defer cleanup()

	baseProv := &SQLiteProvider{Reader: sqliteadapter.New(root)}
	stallProv := &stallingControlProvider{inner: baseProv}
	perfCol := workstation.NewPerformanceCollector(true)

	srv := httptest.NewServer(NewHandler(Options{
		Provider:                    stallProv,
		MaxConcurrentSnapshots:      1,
		SnapshotBackpressureTimeout: 40 * time.Millisecond,
		PerformanceCollector:        perfCol,
		Version:                     "5.4.0-backpressure-118",
	}))
	defer srv.Close()

	// Capture clean baseline snapshot and proof counts.
	baseResp, err := http.Get(srv.URL + "/api/v1/snapshot")
	if err != nil {
		t.Fatal(err)
	}
	var baseSnap snapshot.Snapshot
	_ = json.NewDecoder(baseResp.Body).Decode(&baseSnap)
	baseResp.Body.Close()
	if baseResp.StatusCode != http.StatusOK || !baseSnap.Source.ReadOnly {
		t.Fatalf("baseline snapshot unexpected: status=%d read_only=%v", baseResp.StatusCode, baseSnap.Source.ReadOnly)
	}

	// Engage deliberate stall on the single concurrency slot.
	releaseStall := make(chan struct{})
	entered := make(chan struct{}, 2)
	stallProv.mu.Lock()
	stallProv.stallCh = releaseStall
	stallProv.enteredCh = entered
	stallProv.mu.Unlock()

	holderDone := make(chan int, 1)
	go func() {
		r, err := http.Get(srv.URL + "/api/v1/snapshot")
		if err != nil {
			holderDone <- 0
			return
		}
		_, _ = io.Copy(io.Discard, r.Body)
		r.Body.Close()
		holderDone <- r.StatusCode
	}()

	select {
	case <-entered:
	case <-time.After(2 * time.Second):
		t.Fatal("stalled holder did not enter provider")
	}

	// Concurrent snapshot request must hit 503 snapshot_backpressure cleanly without deadlock.
	bpResp, err := http.Get(srv.URL + "/api/v1/snapshot")
	if err != nil {
		t.Fatal(err)
	}
	bpBody, _ := io.ReadAll(bpResp.Body)
	bpResp.Body.Close()
	if bpResp.StatusCode != http.StatusServiceUnavailable || !strings.Contains(string(bpBody), "snapshot_backpressure") {
		t.Fatalf("expected 503 snapshot_backpressure under stall, got status=%d body=%s", bpResp.StatusCode, string(bpBody))
	}

	// Unrelated health and security checks remain responsive & fail-closed under backpressure.
	hResp, err := http.Get(srv.URL + "/api/v1/health")
	if err != nil {
		t.Fatal(err)
	}
	hResp.Body.Close()
	if hResp.StatusCode != http.StatusOK {
		t.Fatalf("health must stay responsive under snapshot backpressure, got %d", hResp.StatusCode)
	}
	unauthBP, _ := http.Get(srv.URL + "/api/v1/workstation/performance")
	unauthBP.Body.Close()
	if unauthBP.StatusCode != http.StatusUnauthorized {
		t.Fatalf("privilege isolation must remain 401 under backpressure, got %d", unauthBP.StatusCode)
	}

	// Release stall -> holder completes and subsequent snapshot recovers identically to baseline!
	stallProv.mu.Lock()
	stallProv.stallCh = nil
	stallProv.enteredCh = nil
	stallProv.mu.Unlock()
	close(releaseStall)

	if holderCode := <-holderDone; holderCode != http.StatusOK {
		t.Fatalf("expected released holder to return 200, got %d", holderCode)
	}

	recResp, err := http.Get(srv.URL + "/api/v1/snapshot")
	if err != nil {
		t.Fatal(err)
	}
	var recSnap snapshot.Snapshot
	_ = json.NewDecoder(recResp.Body).Decode(&recSnap)
	recResp.Body.Close()
	if recResp.StatusCode != http.StatusOK {
		t.Fatalf("expected 200 after stall recovery, got %d", recResp.StatusCode)
	}
	if recSnap.Source.ReadOnly != baseSnap.Source.ReadOnly ||
		recSnap.Summary.TasksTotal != baseSnap.Summary.TasksTotal ||
		recSnap.Summary.TasksVerifiedDone != baseSnap.Summary.TasksVerifiedDone ||
		len(recSnap.Proofs) != len(baseSnap.Proofs) {
		t.Fatalf("proof or read_only posture altered across backpressure! base=%+v rec=%+v", baseSnap.Summary, recSnap.Summary)
	}

	// Confirm performance telemetry recorded backpressure_rejects >= 1 and strict invariants.
	sessResp, _ := http.Post(srv.URL+"/api/v1/workstation/session", "application/json", nil)
	var sess struct{ Token string `json:"token"` }
	_ = json.NewDecoder(sessResp.Body).Decode(&sess)
	sessResp.Body.Close()
	pReq, _ := http.NewRequest(http.MethodGet, srv.URL+"/api/v1/workstation/performance?export=1", nil)
	pReq.Header.Set(WorkstationTokenHeader, sess.Token)
	pResp, err := http.DefaultClient.Do(pReq)
	if err != nil {
		t.Fatal(err)
	}
	var exp workstation.PerformanceExport
	_ = json.NewDecoder(pResp.Body).Decode(&exp)
	pResp.Body.Close()
	if exp.EventsAndBackpressure.BackpressureRejects < 1 {
		t.Fatalf("expected backpressure_rejects >= 1, got %+v", exp.EventsAndBackpressure)
	}
	if exp.SecurityAndProof.ProofStatusAlteredUnderBackpressure || exp.SecurityAndProof.PrivilegeAlteredUnderBackpressure {
		t.Fatalf("backpressure invariants violated: %+v", exp.SecurityAndProof)
	}
}

func TestCrossHarness25kDisabledVsEnabledAndConcurrentPTY118(t *testing.T) {
	root, cleanup := initTestGitDecapodRepo(t, "repo-ch25k-pty-118")
	defer cleanup()

	// Seed a canonical snake_case 25,000-span pincher-observations.json with duplicates,
	// a late-arrival span, unknown cost, and secret canary to exercise the optimized decoder.
	const uniqueSpans = 25000
	spans := make([]map[string]any, 0, uniqueSpans+4)
	for i := 0; i < uniqueSpans; i++ {
		ts := "2026-12-25T10:00:00Z"
		if i == 12005 {
			ts = "2026-12-25T09:59:00Z" // deliberate late arrival
		}
		sp := map[string]any{
			"span_id":          fmt.Sprintf("sp_%05d", i),
			"kind":             "tool_call",
			"title":            fmt.Sprintf("Step %05d", i),
			"started_at":       ts,
			"seq":              i + 1,
			"status":           "ok",
			"duration_ms":      10,
			"duration_quality": "observed",
			"input_tokens":     25,
			"token_quality":    "observed",
		}
		if i > 0 && i%8 != 0 {
			sp["parent_span_id"] = fmt.Sprintf("sp_%05d", (i/8)*8)
		}
		if i == 12000 {
			sp["raw_prompt"] = "PERF118_RAW_PROMPT_SECRET"
		}
		spans = append(spans, sp)
	}
	// Append 4 duplicate spans to test deterministic deduplication.
	for i := 0; i < 4; i++ {
		spans = append(spans, spans[i])
	}
	pincherPayload := map[string]any{
		"sessions": []map[string]any{{
			"session_id":       "pincher_25k_perf118",
			"harness":          "claude-code",
			"adapter_id":       "pincher.observation.v1",
			"adapter_kind":     "pincher_observation",
			"provider":         "anthropic",
			"model":            "claude-sonnet-4-6",
			"repo_id":          "alpha",
			"freshness":        "observed",
			"cost_basis":       "unknown",
			"raw_conversation": "PERF118_CONVERSATION_SECRET",
			"spans":            spans,
		}},
	}
	rawJSON, err := json.Marshal(pincherPayload)
	if err != nil {
		t.Fatal(err)
	}
	if len(rawJSON) > maxCrossHarnessObsFileBytes {
		t.Fatalf("synthetic 25k pincher fixture exceeded 8 MiB bound: %d bytes", len(rawJSON))
	}
	if err := os.WriteFile(filepath.Join(root, ".decapod", "data", "pincher-observations.json"), rawJSON, 0o600); err != nil {
		t.Fatal(err)
	}

	// Verify legacy PascalCase JSON decoding still works cleanly alongside snake_case fast path.
	var legacySp CrossHarnessRawSpan
	if err := json.Unmarshal([]byte(`{"SpanID":"sp_legacy","ParentSpanID":"sp_root","DurationMs":42,"LateArrival":true}`), &legacySp); err != nil {
		t.Fatalf("legacy PascalCase unmarshal failed: %v", err)
	}
	if legacySp.SpanID != "sp_legacy" || legacySp.ParentSpanID != "sp_root" || legacySp.DurationMs == nil || *legacySp.DurationMs != 42 || !legacySp.LateArrival {
		t.Fatalf("legacy PascalCase fields lost: %+v", legacySp)
	}

	mgr := terminal.NewManager(terminal.ManagerOptions{
		Enabled:      true,
		RepoResolver: testTermResolver{"alpha": root},
		DefaultShell: "/bin/sh",
		MaxSessions:  4,
	})
	defer mgr.Close()

	discovered, err := sqliteadapter.FromPaths([]string{root})
	if err != nil {
		t.Fatal(err)
	}
	discovered[0].ID = "alpha"
	mp := &MultiSQLiteProvider{Repos: discovered, DefaultRepo: "alpha"}

	srv := httptest.NewServer(NewHandler(Options{
		Provider:        mp,
		TerminalManager: mgr,
		PerfOptIn:       true,
		Version:         "5.4.0-ch25k-118",
	}))
	defer srv.Close()

	sessResp, _ := http.Post(srv.URL+"/api/v1/workstation/session", "application/json", nil)
	var sess struct{ Token string `json:"token"` }
	_ = json.NewDecoder(sessResp.Body).Decode(&sess)
	sessResp.Body.Close()

	// Start concurrent real creack/pty emitting continuous output while running #130 comparisons.
	createReq, _ := http.NewRequest(http.MethodPost, srv.URL+"/api/v1/terminal/sessions", bytes.NewBufferString(`{"repo_id":"alpha","command":"/bin/sh","args":["-c","i=0; while [ $i -lt 40 ]; do printf 'pty-line-%03d\\n' $i; i=$((i+1)); sleep 0.01; done"]}`))
	createReq.Header.Set(WorkstationTokenHeader, sess.Token)
	createResp, err := http.DefaultClient.Do(createReq)
	if err != nil {
		t.Fatal(err)
	}
	var created struct{ Session terminal.SessionInfo `json:"session"` }
	_ = json.NewDecoder(createResp.Body).Decode(&created)
	createResp.Body.Close()
	if createResp.StatusCode != http.StatusCreated {
		t.Fatalf("expected 201 spawning concurrent PTY, got %d", createResp.StatusCode)
	}

	baseGoroutines := runtime.NumGoroutine()

	// Disabled (#130 opt_in=false): external 25k session must NOT load.
	offResp, err := http.Get(srv.URL + "/api/v1/sessions/cross-harness?repo=alpha&opt_in=false")
	if err != nil {
		t.Fatal(err)
	}
	var offBody CrossHarnessResponse
	_ = json.NewDecoder(offResp.Body).Decode(&offBody)
	offResp.Body.Close()
	if offResp.StatusCode != http.StatusOK || offBody.OptInEnabled || !offBody.Invariants.NoAlwaysOnCollector {
		t.Fatalf("unexpected opt_in=false response: status=%d body=%+v", offResp.StatusCode, offBody)
	}
	for _, s := range offBody.Sessions {
		if s.SessionID == "pincher_25k_perf118" {
			t.Fatal("opt_in=false must not surface external Pincher 25k session")
		}
	}

	// Enabled (#130 opt_in=true, bounded 60-span active slice): dedup + late arrival + unknown cost + zero secrets!
	onResp, err := http.Get(srv.URL + "/api/v1/sessions/cross-harness?repo=alpha&opt_in=true&limit=60&offset=12000")
	if err != nil {
		t.Fatal(err)
	}
	onRaw, _ := io.ReadAll(onResp.Body)
	onResp.Body.Close()
	if onResp.StatusCode != http.StatusOK {
		t.Fatalf("expected 200 on opt_in=true 25k slice, got %d", onResp.StatusCode)
	}
	if strings.Contains(string(onRaw), "PERF118_RAW_PROMPT_SECRET") || strings.Contains(string(onRaw), "PERF118_CONVERSATION_SECRET") {
		t.Fatal("cross-harness 25k response leaked raw secret")
	}
	var onBody CrossHarnessResponse
	if err := json.Unmarshal(onRaw, &onBody); err != nil {
		t.Fatalf("decode cross-harness 25k response: %v", err)
	}
	var found25k *CrossHarnessSession
	for i := range onBody.Sessions {
		if onBody.Sessions[i].SessionID == "pincher_25k_perf118" {
			found25k = &onBody.Sessions[i]
			break
		}
	}
	if found25k == nil {
		t.Fatalf("expected pincher_25k_perf118 session when opt_in=true, got %+v", onBody.Sessions)
	}
	if found25k.SpanTotal != uniqueSpans || found25k.DeduplicatedSpans != 4 || found25k.LateSpans < 1 || found25k.Window.Returned != 60 || !found25k.Window.VirtualizedRecommended {
		t.Fatalf("unexpected 25k cross-harness slice metrics: total=%d dedup=%d late=%d window=%+v",
			found25k.SpanTotal, found25k.DeduplicatedSpans, found25k.LateSpans, found25k.Window)
	}
	if found25k.Usage.CostUSD.Value != nil || found25k.Usage.CostUSD.Status != "unknown" {
		t.Fatalf("unknown cost must remain nil/unknown (no fabricated zeros), got %+v", found25k.Usage.CostUSD)
	}

	// Verify watermark-cached /api/v1/repositories and explicit reclaim flush.
	for i := 0; i < 3; i++ {
		r, err := http.Get(srv.URL + "/api/v1/repositories")
		if err != nil {
			t.Fatal(err)
		}
		_, _ = io.Copy(io.Discard, r.Body)
		r.Body.Close()
		if r.StatusCode != http.StatusOK {
			t.Fatalf("GET /api/v1/repositories status=%d", r.StatusCode)
		}
	}
	reclaimReq, _ := http.NewRequest(http.MethodPost, srv.URL+"/api/v1/workstation/resources", nil)
	reclaimReq.Header.Set(WorkstationTokenHeader, sess.Token)
	reclaimResp, err := http.DefaultClient.Do(reclaimReq)
	if err != nil {
		t.Fatal(err)
	}
	var recBody map[string]any
	_ = json.NewDecoder(reclaimResp.Body).Decode(&recBody)
	reclaimResp.Body.Close()
	if rep, ok := recBody["reclaim_report"].(map[string]any); !ok || int(rep["repo_summary_entries_freed"].(float64)) < 1 {
		t.Fatalf("expected repo_summary_entries_freed >= 1 on reclaim, got %+v", recBody["reclaim_report"])
	}

	// Verify performance export recorded cross_harness latencies, dedup, and late spans.
	perfReq, _ := http.NewRequest(http.MethodGet, srv.URL+"/api/v1/workstation/performance?export=1", nil)
	perfReq.Header.Set(WorkstationTokenHeader, sess.Token)
	perfResp, err := http.DefaultClient.Do(perfReq)
	if err != nil {
		t.Fatal(err)
	}
	var perfExp workstation.PerformanceExport
	_ = json.NewDecoder(perfResp.Body).Decode(&perfExp)
	perfResp.Body.Close()
	if perfExp.Latencies["cross_harness"].Count < 2 || perfExp.EventsAndBackpressure.DeduplicatedSpans < 4 || perfExp.EventsAndBackpressure.LateEvents < 1 {
		t.Fatalf("expected recorded cross-harness metrics in perf export, got %+v", perfExp)
	}

	// Clean up PTY and confirm zero goroutine leak.
	delReq, _ := http.NewRequest(http.MethodDelete, srv.URL+"/api/v1/terminal/sessions/"+created.Session.SessionID, nil)
	delReq.Header.Set(WorkstationTokenHeader, sess.Token)
	delResp, _ := http.DefaultClient.Do(delReq)
	if delResp != nil {
		delResp.Body.Close()
	}
	time.Sleep(120 * time.Millisecond)
	runtime.GC()
	if delta := runtime.NumGoroutine() - baseGoroutines; delta > 4 {
		t.Fatalf("goroutine leak after concurrent PTY + 25k cross-harness run: delta=%d", delta)
	}
}

func TestMultiSQLiteQuickSummaryCacheWatermarkInvalidation118(t *testing.T) {
	root, cleanup := initTestGitDecapodRepo(t, "repo-qcache-118")
	defer cleanup()

	discovered, err := sqliteadapter.FromPaths([]string{root})
	if err != nil || len(discovered) != 1 {
		t.Fatalf("FromPaths failed: %v", err)
	}
	mp := &MultiSQLiteProvider{Repos: discovered, DefaultRepo: discovered[0].ID}

	ctx := context.Background()
	first, _, err := mp.ListRepositoriesWithDiscovery(ctx)
	if err != nil || len(first) != 1 {
		t.Fatalf("first ListRepositoriesWithDiscovery failed: len=%d err=%v", len(first), err)
	}

	// Second call hits the bounded watermark-verified quick summary cache.
	second, _, err := mp.ListRepositoriesWithDiscovery(ctx)
	if err != nil || len(second) != 1 || second[0].TasksOpen != first[0].TasksOpen || second[0].TasksDone != first[0].TasksDone || second[0].EventCount != first[0].EventCount {
		t.Fatalf("warm cached summary mismatch: first=%+v second=%+v err=%v", first, second, err)
	}

	// BumpWatermark advances mutation epoch so subsequent call bypasses stale cache entry.
	mp.BumpWatermark(discovered[0].ID)
	third, _, err := mp.ListRepositoriesWithDiscovery(ctx)
	if err != nil || len(third) != 1 {
		t.Fatalf("post-bump summary read failed: %v", err)
	}

	// FlushQuickSummaryCache empties the bounded map cleanly.
	freed := mp.FlushQuickSummaryCache()
	if freed < 1 {
		t.Fatalf("expected FlushQuickSummaryCache to free >= 1 entry, got %d", freed)
	}
	if freedAgain := mp.FlushQuickSummaryCache(); freedAgain != 0 {
		t.Fatalf("expected 0 entries after flush, got %d", freedAgain)
	}
}

