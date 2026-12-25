package amnionbridge

import (
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/DecapodLabs/darkmatter/internal/bundle"
)

type staticTestResolver struct {
	roots map[string]string
}

func (r staticTestResolver) ResolveRepoRoot(repoID string) (string, bool) {
	if repoID == "" {
		for _, v := range r.roots {
			return v, true
		}
		return "", false
	}
	v, ok := r.roots[repoID]
	return v, ok
}

func (r staticTestResolver) ListRepoRoots() []RepoTarget {
	out := make([]RepoTarget, 0, len(r.roots))
	for k, v := range r.roots {
		out = append(out, RepoTarget{ID: k, RepoRoot: v})
	}
	return out
}

func TestParseAgentRoutingTOML(t *testing.T) {
	raw := `
schema_version = "1.0.0"

[agent.routing]
orchestrator_policy = "primary_first" # always route to primary orchestrator

[agent.routing.primary]
harness = "claude"
model = "claude-opus-4-6"

[agent.routing.secondary]
harness = "antigravity"
model = "gemini-3-pro"

[agent.routing.tertiary]
harness = "codex"
model = "gpt-5.4"
`
	cfg := ParseAgentRoutingTOML(raw)
	if cfg.OrchestratorPolicy != "primary_first" {
		t.Fatalf("unexpected orchestrator_policy: %q", cfg.OrchestratorPolicy)
	}
	if cfg.Primary.Harness != "claude" || cfg.Primary.Model != "claude-opus-4-6" {
		t.Fatalf("unexpected primary: %+v", cfg.Primary)
	}
	if cfg.Secondary.Harness != "antigravity" || cfg.Secondary.Model != "gemini-3-pro" {
		t.Fatalf("unexpected secondary: %+v", cfg.Secondary)
	}
	if cfg.Tertiary.Harness != "codex" || cfg.Tertiary.Model != "gpt-5.4" {
		t.Fatalf("unexpected tertiary: %+v", cfg.Tertiary)
	}
}

func TestRoutingEndpointsAndIntelligenceFirstDispatch(t *testing.T) {
	tmp := t.TempDir()
	repoDir := filepath.Join(tmp, "bible-within-reach")
	if err := os.MkdirAll(filepath.Join(repoDir, ".decapod"), 0o755); err != nil {
		t.Fatal(err)
	}
	cfgText := `
schema_version = "1.0.0"
[agent.routing]
orchestrator_policy = "primary_first"
[agent.routing.primary]
harness = "antigravity"
model = "gemini-3-pro"
[agent.routing.secondary]
harness = "claude"
model = "claude-sonnet-4-6"
`
	if err := os.WriteFile(filepath.Join(repoDir, ".decapod", "config.toml"), []byte(cfgText), 0o644); err != nil {
		t.Fatal(err)
	}

	overridePath := filepath.Join(tmp, "routing-overrides.json")
	bridge, err := New(Options{
		RepoResolver:        staticTestResolver{roots: map[string]string{"bible-within-reach": repoDir}},
		RoutingOverridePath: overridePath,
	})
	if err != nil {
		t.Fatal(err)
	}
	defer bridge.Close()

	// 1. GET /api/amnion/v1/routing reads .decapod/config.toml primary defaults
	req := httptest.NewRequest(http.MethodGet, "http://127.0.0.1:8080/api/amnion/v1/routing?repo=bible-within-reach", nil)
	req.Header.Set(SessionTokenHeader, bridge.sessionToken)
	rec := httptest.NewRecorder()
	bridge.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("GET routing status=%d body=%s", rec.Code, rec.Body.String())
	}
	var snap RoutingSnapshot
	if err := json.Unmarshal(rec.Body.Bytes(), &snap); err != nil {
		t.Fatal(err)
	}
	if snap.Effective.Harness != "antigravity" || snap.Effective.Model != "gemini-3-pro" || snap.EffectiveSource != "repo_config" {
		t.Fatalf("unexpected initial routing snapshot: %+v", snap)
	}

	// 2. PUT /api/amnion/v1/routing saves local override
	putBody, _ := json.Marshal(map[string]any{"repo": "bible-within-reach", "harness": "claude", "model": "claude-opus-4-6"})
	putReq := httptest.NewRequest(http.MethodPut, "http://127.0.0.1:8080/api/amnion/v1/routing", bytes.NewReader(putBody))
	putReq.Header.Set(SessionTokenHeader, bridge.sessionToken)
	putRec := httptest.NewRecorder()
	bridge.ServeHTTP(putRec, putReq)
	if putRec.Code != http.StatusOK {
		t.Fatalf("PUT routing status=%d body=%s", putRec.Code, putRec.Body.String())
	}
	var snapOv RoutingSnapshot
	if err := json.Unmarshal(putRec.Body.Bytes(), &snapOv); err != nil {
		t.Fatal(err)
	}
	if snapOv.Effective.Harness != "claude" || snapOv.Effective.Model != "claude-opus-4-6" || snapOv.EffectiveSource != "local_override" {
		t.Fatalf("unexpected override snapshot: %+v", snapOv)
	}

	// 3. POST /api/amnion/v1/dispatch #1 + #2 preserves raw prompt without keyword scraping and carries ordered recent_intents
	p1, _ := json.Marshal(map[string]any{
		"repo":   "bible-within-reach",
		"prompt": "knock out some of the backlog github issues. every file change must be a dedicated commit.",
		"source": "voice",
	})
	d1Req := httptest.NewRequest(http.MethodPost, "http://127.0.0.1:8080/api/amnion/v1/dispatch", bytes.NewReader(p1))
	d1Req.Header.Set(SessionTokenHeader, bridge.sessionToken)
	d1Rec := httptest.NewRecorder()
	bridge.ServeHTTP(d1Rec, d1Req)
	if d1Rec.Code != http.StatusAccepted {
		t.Fatalf("dispatch #1 status=%d body=%s", d1Rec.Code, d1Rec.Body.String())
	}

	p2, _ := json.Marshal(map[string]any{
		"repo":   "bible-within-reach",
		"prompt": "following up with 1 prompt ago, do that with antigravity",
		"source": "voice",
	})
	d2Req := httptest.NewRequest(http.MethodPost, "http://127.0.0.1:8080/api/amnion/v1/dispatch", bytes.NewReader(p2))
	d2Req.Header.Set(SessionTokenHeader, bridge.sessionToken)
	d2Rec := httptest.NewRecorder()
	bridge.ServeHTTP(d2Rec, d2Req)
	if d2Rec.Code != http.StatusAccepted {
		t.Fatalf("dispatch #2 status=%d body=%s", d2Rec.Code, d2Rec.Body.String())
	}
	var d2Resp struct {
		Status   string                `json:"status"`
		Intent   StashedIntent         `json:"intent"`
		Envelope OrchestrationEnvelope `json:"envelope"`
	}
	if err := json.Unmarshal(d2Rec.Body.Bytes(), &d2Resp); err != nil {
		t.Fatal(err)
	}
	if d2Resp.Status != "offline" || d2Resp.Intent.State != "offline" {
		t.Fatalf("expected honest offline status when Pincher bundle manager is absent, got %+v", d2Resp)
	}
	if d2Resp.Intent.PersistenceTarget != "decapod_db" || !d2Resp.Intent.DecapodConfigured {
		t.Fatalf("expected session persisted in decapod_db, got %+v", d2Resp.Intent)
	}
	for _, h := range d2Resp.Envelope.AvailableHarnesses {
		if !h.ToSCompliant {
			t.Fatalf("expected ToS-compliant harness %+v", h)
		}
		for _, m := range h.Models {
			if m == "o3" || m == "gpt-5.3-codex" {
				t.Fatalf("stale 2025 model %q must not appear in %+v", m, h)
			}
		}
	}
	// Verify ZERO keyword-scraping mutation of route: still goes to effective primary orchestrator with full available_harnesses + recent_intents!
	if d2Resp.Envelope.EffectiveRoute.Harness != "claude" {
		t.Fatalf("expected effective route preserved (zero keyword scraping), got %+v", d2Resp.Envelope.EffectiveRoute)
	}
	if len(d2Resp.Envelope.RecentIntents) != 1 || d2Resp.Envelope.RecentIntents[0].PromptsAgo != 1 {
		t.Fatalf("expected 1 recent intent ref (prompts_ago=1), got %+v", d2Resp.Envelope.RecentIntents)
	}

	// 4. GET /api/amnion/v1/stashed returns both stashed intents newest-first
	stReq := httptest.NewRequest(http.MethodGet, "http://127.0.0.1:8080/api/amnion/v1/stashed?repo=bible-within-reach", nil)
	stReq.Header.Set(SessionTokenHeader, bridge.sessionToken)
	stRec := httptest.NewRecorder()
	bridge.ServeHTTP(stRec, stReq)
	if stRec.Code != http.StatusOK {
		t.Fatalf("GET stashed status=%d body=%s", stRec.Code, stRec.Body.String())
	}
	var stResp struct {
		Items []StashedIntent `json:"items"`
	}
	if err := json.Unmarshal(stRec.Body.Bytes(), &stResp); err != nil {
		t.Fatal(err)
	}
	if len(stResp.Items) != 2 {
		t.Fatalf("expected 2 stashed intents, got %d", len(stResp.Items))
	}

	// 5. PUT reset=true restores repo .decapod/config.toml primary default
	rstBody, _ := json.Marshal(map[string]any{"repo": "bible-within-reach", "reset": true})
	rstReq := httptest.NewRequest(http.MethodPut, "http://127.0.0.1:8080/api/amnion/v1/routing", bytes.NewReader(rstBody))
	rstReq.Header.Set(SessionTokenHeader, bridge.sessionToken)
	rstRec := httptest.NewRecorder()
	bridge.ServeHTTP(rstRec, rstReq)
	if rstRec.Code != http.StatusOK {
		t.Fatalf("PUT reset status=%d body=%s", rstRec.Code, rstRec.Body.String())
	}
	var snapReset RoutingSnapshot
	if err := json.Unmarshal(rstRec.Body.Bytes(), &snapReset); err != nil {
		t.Fatal(err)
	}
	if snapReset.Effective.Harness != "antigravity" || snapReset.EffectiveSource != "repo_config" {
		t.Fatalf("expected reset to repo_config antigravity, got %+v", snapReset)
	}
}

func TestDecapodDBSessionPersistenceAndTodoCorrelation(t *testing.T) {
	tmp := t.TempDir()
	repoDir := filepath.Join(tmp, "decapod-repo")
	if err := os.MkdirAll(filepath.Join(repoDir, ".decapod"), 0o755); err != nil {
		t.Fatal(err)
	}
	overrideFile := filepath.Join(tmp, "overrides.json")

	newTestBridge := func() *Bridge {
		b, err := New(Options{
			RepoResolver:        staticTestResolver{roots: map[string]string{"decapod-repo": repoDir}},
			RoutingOverridePath: overrideFile,
		})
		if err != nil {
			t.Fatal(err)
		}
		return b
	}

	b1 := newTestBridge()
	defer b1.Close()

	// Dispatch voice session correlated to 2 Decapod todos (fan_out_many) on Thread 0 with spatial context
	body, _ := json.Marshal(map[string]any{
		"repo":            "decapod-repo",
		"prompt":          "Coordinate auth refactor across these two todos",
		"source":          "voice",
		"thread_index":    0,
		"todo_ids":        []string{"feat_01aaa", "feat_01bbb"},
		"spatial_context": map[string]any{"org": "DecapodLabs", "repo": "DecapodLabs/darkmatter", "component": "auth"},
	})
	req := httptest.NewRequest(http.MethodPost, "http://127.0.0.1:8080/api/amnion/v1/dispatch", bytes.NewReader(body))
	req.Header.Set(SessionTokenHeader, b1.sessionToken)
	rec := httptest.NewRecorder()
	b1.ServeHTTP(rec, req)
	if rec.Code != http.StatusAccepted {
		t.Fatalf("dispatch status=%d body=%s", rec.Code, rec.Body.String())
	}

	// Verify .decapod/data/decapod.db was written and a BRAND NEW Bridge hydrates the persisted session!
	if _, err := os.Stat(filepath.Join(repoDir, ".decapod", "data", "decapod.db")); err != nil {
		t.Fatalf("expected decapod.db to exist: %v", err)
	}
	b2 := newTestBridge()
	defer b2.Close()

	stReq := httptest.NewRequest(http.MethodGet, "http://127.0.0.1:8080/api/amnion/v1/stashed?repo=decapod-repo", nil)
	stReq.Header.Set(SessionTokenHeader, b2.sessionToken)
	stRec := httptest.NewRecorder()
	b2.ServeHTTP(stRec, stReq)
	if stRec.Code != http.StatusOK {
		t.Fatalf("GET stashed status=%d body=%s", stRec.Code, stRec.Body.String())
	}
	var stResp struct {
		Items             []StashedIntent `json:"items"`
		PersistenceTarget string          `json:"persistence_target"`
		DecapodConfigured bool            `json:"decapod_configured"`
	}
	if err := json.Unmarshal(stRec.Body.Bytes(), &stResp); err != nil {
		t.Fatal(err)
	}
	if stResp.PersistenceTarget != "decapod_db" || !stResp.DecapodConfigured {
		t.Fatalf("expected decapod_db persistence, got %+v", stResp)
	}
	if len(stResp.Items) != 1 {
		t.Fatalf("expected 1 persisted session hydrated on fresh bridge, got %d", len(stResp.Items))
	}
	got := stResp.Items[0]
	if got.TodoCardinality != "fan_out_many" || len(got.TodoIDs) != 2 || got.TodoIDs[0] != "feat_01aaa" {
		t.Fatalf("expected correlated todo_ids + fan_out_many, got %+v", got)
	}
	if got.SpatialContext["component"] != "auth" {
		t.Fatalf("expected spatial_context persisted, got %+v", got.SpatialContext)
	}
}

func TestDispatchEstateLevelWithoutLoadedRepo942(t *testing.T) {
	tmp := t.TempDir()
	alphaDir := filepath.Join(tmp, "alpha")
	betaDir := filepath.Join(tmp, "beta")
	for _, dir := range []string{alphaDir, betaDir} {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	overrideFile := filepath.Join(tmp, "overrides.json")

	// 1. All Workspaces (no selected repo, both "" and legacy "workspace") with authorized inventory & disconnected Pincher
	b, err := New(Options{
		RepoResolver:        staticTestResolver{roots: map[string]string{"alpha": alphaDir, "beta": betaDir}},
		RoutingOverridePath: overrideFile,
	})
	if err != nil {
		t.Fatal(err)
	}
	defer b.Close()

	for _, repoVal := range []string{"", "workspace"} {
		body, _ := json.Marshal(map[string]any{
			"repo":   repoVal,
			"prompt": "Audit auth boundaries across alpha and beta",
			"source": "voice",
		})
		req := httptest.NewRequest(http.MethodPost, "http://127.0.0.1:8080/api/amnion/v1/dispatch", bytes.NewReader(body))
		req.Header.Set(SessionTokenHeader, b.sessionToken)
		rec := httptest.NewRecorder()
		b.ServeHTTP(rec, req)
		if rec.Code != http.StatusAccepted {
			t.Fatalf("estate dispatch (repo=%q) expected 202, got %d body=%s", repoVal, rec.Code, rec.Body.String())
		}
		var resp struct {
			Status              string                  `json:"status"`
			OutcomeKind         string                  `json:"outcome_kind"`
			SelectedRepo        bool                    `json:"selected_repo"`
			ScopeGranularity    string                  `json:"scope_granularity"`
			AuthorizedInventory []AuthorizedRepoSummary `json:"authorized_inventory"`
			PincherConnected    bool                    `json:"pincher_connected"`
			Envelope            OrchestrationEnvelope   `json:"envelope"`
		}
		if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
			t.Fatal(err)
		}
		if resp.SelectedRepo {
			t.Fatalf("expected selected_repo=false for repo=%q", repoVal)
		}
		if resp.ScopeGranularity != "estate" {
			t.Fatalf("expected scope_granularity=estate, got %q", resp.ScopeGranularity)
		}
		if len(resp.AuthorizedInventory) != 2 {
			t.Fatalf("expected 2 authorized repos in inventory, got %d", len(resp.AuthorizedInventory))
		}
		if resp.Status != "offline" || resp.OutcomeKind != "disconnected" || resp.PincherConnected {
			t.Fatalf("expected honest offline/disconnected without Pincher, got %+v", resp)
		}
		if resp.Envelope.RepoID != "" || resp.Envelope.SelectedRepo {
			t.Fatalf("must never invent an arbitrary default repo, got envelope.repo_id=%q selected=%v", resp.Envelope.RepoID, resp.Envelope.SelectedRepo)
		}
	}

	// 2. Empty inventory is explicitly distinguished from disconnected bridge
	bEmpty, err := New(Options{
		RepoResolver:        staticTestResolver{roots: map[string]string{}},
		RoutingOverridePath: overrideFile,
	})
	if err != nil {
		t.Fatal(err)
	}
	defer bEmpty.Close()

	emptyBody, _ := json.Marshal(map[string]any{
		"repo":   "",
		"prompt": "Help me get started",
		"source": "text",
	})
	emptyReq := httptest.NewRequest(http.MethodPost, "http://127.0.0.1:8080/api/amnion/v1/dispatch", bytes.NewReader(emptyBody))
	emptyReq.Header.Set(SessionTokenHeader, bEmpty.sessionToken)
	emptyRec := httptest.NewRecorder()
	bEmpty.ServeHTTP(emptyRec, emptyReq)
	if emptyRec.Code != http.StatusAccepted {
		t.Fatalf("empty inventory expected 202, got %d", emptyRec.Code)
	}
	var emptyResp struct {
		Status      string `json:"status"`
		OutcomeKind string `json:"outcome_kind"`
	}
	if err := json.Unmarshal(emptyRec.Body.Bytes(), &emptyResp); err != nil {
		t.Fatal(err)
	}
	if emptyResp.Status != "offline" || emptyResp.OutcomeKind != "empty_inventory" {
		t.Fatalf("expected offline/empty_inventory, got %+v", emptyResp)
	}

	// 3. Unauthorized explicit repo fails closed
	unauthBody, _ := json.Marshal(map[string]any{
		"repo":   "unauthorized-secret-repo",
		"prompt": "Inspect secret repo",
		"source": "text",
	})
	unauthReq := httptest.NewRequest(http.MethodPost, "http://127.0.0.1:8080/api/amnion/v1/dispatch", bytes.NewReader(unauthBody))
	unauthReq.Header.Set(SessionTokenHeader, b.sessionToken)
	unauthRec := httptest.NewRecorder()
	b.ServeHTTP(unauthRec, unauthReq)
	if unauthRec.Code != http.StatusNotFound && unauthRec.Code != http.StatusForbidden {
		t.Fatalf("unauthorized repo must fail closed (403/404), got %d body=%s", unauthRec.Code, unauthRec.Body.String())
	}
}

func makeTestBundledManagerForRouting(t *testing.T, corruptPincher bool) *bundle.Manager {
	t.Helper()
	rawBins := map[string][]byte{
		"pincher": []byte("#!/bin/sh\necho bundled-pincher\n"),
		"amnion":  []byte("#!/bin/sh\necho bundled-amnion\n"),
		"decapod": []byte("#!/bin/sh\necho bundled-decapod\n"),
	}
	gzipRaw := func(raw []byte) []byte {
		var buf bytes.Buffer
		gz := gzip.NewWriter(&buf)
		if _, err := gz.Write(raw); err != nil {
			t.Fatal(err)
		}
		if err := gz.Close(); err != nil {
			t.Fatal(err)
		}
		return buf.Bytes()
	}
	hexSHA := func(raw []byte) string {
		s := sha256.Sum256(raw)
		return hex.EncodeToString(s[:])
	}
	manifest := bundle.Manifest{
		SchemaVersion:     bundle.ManifestSchemaVersion,
		DarkmatterVersion: "5.2.0",
		TargetOS:          runtime.GOOS,
		TargetArch:        runtime.GOARCH,
		BuiltAt:           "2026-12-24T00:00:00Z",
		Components: map[string]bundle.ComponentSpec{
			"pincher": {
				Version:         "0.5.0",
				Commit:          "f3ca0e3479a1492189364f5e26f2d8d30a8e23b0",
				SHA256:          hexSHA(rawBins["pincher"]),
				License:         "MIT",
				Protocol:        "pincher.host.v1",
				EmbeddedDecapod: "0.201.2",
			},
			"amnion": {
				Version: "0.4.1",
				Commit:  "31fe12adf4152125f826808122aa54b341bc3aa4",
				SHA256:  hexSHA(rawBins["amnion"]),
				License: "MIT",
			},
			"decapod": {
				Version:         "0.201.2",
				Commit:          "f08c404346e0c3ca112fd5fff91ae60675886337",
				SHA256:          hexSHA(rawBins["decapod"]),
				License:         "MIT",
				EmbeddedMemoria: "0.2.0",
			},
		},
	}
	payloads := map[string][]byte{
		"pincher": gzipRaw(rawBins["pincher"]),
		"amnion":  gzipRaw(rawBins["amnion"]),
		"decapod": gzipRaw(rawBins["decapod"]),
	}
	if corruptPincher {
		payloads["pincher"] = gzipRaw([]byte("CORRUPTED_PINCHER"))
	}
	mgr, err := bundle.NewManager(bundle.Options{
		Bundled:   true,
		Manifest:  manifest,
		Payloads:  payloads,
		CacheRoot: t.TempDir(),
	})
	if err != nil {
		t.Fatal(err)
	}
	return mgr
}

func TestBundledVerifiedPincherReportsInstalledEvenWithoutPATH(t *testing.T) {
	// Ensure pincher is NOT on ambient PATH so exec.LookPath("pincher") is guaranteed false.
	t.Setenv("PATH", t.TempDir())

	tmp := t.TempDir()
	repoDir := filepath.Join(tmp, "repo-a")
	if err := os.MkdirAll(filepath.Join(repoDir, ".decapod"), 0o755); err != nil {
		t.Fatal(err)
	}
	resolver := staticTestResolver{roots: map[string]string{"repo-a": repoDir}}

	findPincher := func(t *testing.T, harnesses []HarnessOption) HarnessOption {
		t.Helper()
		for _, h := range harnesses {
			if h.ID == "pincher" {
				return h
			}
		}
		t.Fatalf("pincher harness missing from %+v", harnesses)
		return HarnessOption{}
	}

	// 1. Without BundleManager and without PATH binary -> installed: false.
	bNoBundle, err := New(Options{
		RepoResolver:        resolver,
		RoutingOverridePath: filepath.Join(tmp, "ov1.json"),
	})
	if err != nil {
		t.Fatal(err)
	}
	defer bNoBundle.Close()
	snapNoBundle := bNoBundle.resolveRoutingSnapshot("repo-a", repoDir)
	if findPincher(t, snapNoBundle.AvailableHarnesses).Installed {
		t.Fatalf("expected pincher installed=false without BundleManager or PATH binary")
	}

	// 2. With verified bundled Pincher and empty PATH -> installed: true on GET /routing!
	bBundled, err := New(Options{
		BundleManager:       makeTestBundledManagerForRouting(t, false),
		RepoResolver:        resolver,
		RoutingOverridePath: filepath.Join(tmp, "ov2.json"),
	})
	if err != nil {
		t.Fatal(err)
	}
	defer bBundled.Close()

	req := httptest.NewRequest(http.MethodGet, "http://127.0.0.1:8080/api/amnion/v1/routing?repo=repo-a", nil)
	req.Header.Set(SessionTokenHeader, bBundled.sessionToken)
	rec := httptest.NewRecorder()
	bBundled.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("GET routing status=%d body=%s", rec.Code, rec.Body.String())
	}
	var snapBundled RoutingSnapshot
	if err := json.Unmarshal(rec.Body.Bytes(), &snapBundled); err != nil {
		t.Fatal(err)
	}
	if !findPincher(t, snapBundled.AvailableHarnesses).Installed {
		t.Fatalf("expected pincher installed=true when bundled verified Pincher is available, got %+v", snapBundled.AvailableHarnesses)
	}

	// 3. Negative control: corrupt bundled Pincher payload fails SHA-256 verification -> installed: false.
	bCorrupt, err := New(Options{
		BundleManager:       makeTestBundledManagerForRouting(t, true),
		RepoResolver:        resolver,
		RoutingOverridePath: filepath.Join(tmp, "ov3.json"),
	})
	if err != nil {
		t.Fatal(err)
	}
	defer bCorrupt.Close()
	snapCorrupt := bCorrupt.resolveRoutingSnapshot("repo-a", repoDir)
	if findPincher(t, snapCorrupt.AvailableHarnesses).Installed {
		t.Fatalf("expected pincher installed=false when bundled payload fails SHA-256 verification")
	}
}

func TestLiveNIMModelsAndRetiredOverrideNormalization(t *testing.T) {
	retiredModels := []string{
		"nvidia/nemotron-ultra-253b",
		"deepseek-ai/deepseek-r1",
		"qwen/qwen3-coder-480b",
		"meta/llama-3.3-70b-instruct",
		"qwen/qwen2.5-coder-32b-instruct",
	}
	wantActive := []string{
		"latest",
		"nvidia/nemotron-3-ultra-550b-a55b",
		"mistralai/mistral-large-4-1t-a52b",
		"qwen/qwen4-35b-a3b",
	}

	// 1. Verify DefaultAvailableHarnesses carries live active NIM models and zero retired IDs.
	var pincherOpt *HarnessOption
	for _, h := range DefaultAvailableHarnesses() {
		if h.ID == "pincher" {
			cp := h
			pincherOpt = &cp
			break
		}
	}
	if pincherOpt == nil {
		t.Fatal("missing pincher harness in DefaultAvailableHarnesses")
	}
	if len(pincherOpt.Models) != len(wantActive) {
		t.Fatalf("unexpected pincher models: got %v want %v", pincherOpt.Models, wantActive)
	}
	for i, want := range wantActive {
		if pincherOpt.Models[i] != want {
			t.Fatalf("pincher models[%d] = %q, want %q", i, pincherOpt.Models[i], want)
		}
	}
	for _, dead := range retiredModels {
		for _, m := range pincherOpt.Models {
			if strings.EqualFold(m, dead) {
				t.Fatalf("retired dead NIM model %q must not appear in DefaultAvailableHarnesses", dead)
			}
		}
	}

	tmp := t.TempDir()
	repoDir := filepath.Join(tmp, "nim-repo")
	if err := os.MkdirAll(filepath.Join(repoDir, ".decapod"), 0o755); err != nil {
		t.Fatal(err)
	}
	overridePath := filepath.Join(tmp, "routing-overrides.json")
	b, err := New(Options{
		RepoResolver:        staticTestResolver{roots: map[string]string{"nim-repo": repoDir}},
		RoutingOverridePath: overridePath,
	})
	if err != nil {
		t.Fatal(err)
	}
	defer b.Close()

	// 2. Saved local overrides referencing any retired dead NIM model normalize cleanly to "latest" when offline.
	for _, dead := range retiredModels {
		rawOv, _ := json.Marshal(map[string]LocalRouteOverride{
			"nim-repo": {Harness: "pincher", Model: dead, UpdatedAt: "2026-12-24T00:00:00Z"},
		})
		if err := os.WriteFile(overridePath, rawOv, 0o600); err != nil {
			t.Fatal(err)
		}
		snap := b.resolveRoutingSnapshot("nim-repo", repoDir)
		if snap.Effective.Model != "latest" {
			t.Fatalf("retired override %q expected effective.model=latest, got %q", dead, snap.Effective.Model)
		}
		if snap.LocalOverride == nil || snap.LocalOverride.Model != "latest" {
			t.Fatalf("retired override %q expected local_override.model=latest, got %+v", dead, snap.LocalOverride)
		}
	}

	// 3. PUT /api/amnion/v1/routing with a retired model normalizes before persisting.
	putBody, _ := json.Marshal(map[string]any{"repo": "nim-repo", "harness": "pincher", "model": "nvidia/nemotron-ultra-253b"})
	putReq := httptest.NewRequest(http.MethodPut, "http://127.0.0.1:8080/api/amnion/v1/routing", bytes.NewReader(putBody))
	putReq.Header.Set(SessionTokenHeader, b.sessionToken)
	putRec := httptest.NewRecorder()
	b.ServeHTTP(putRec, putReq)
	if putRec.Code != http.StatusOK {
		t.Fatalf("PUT routing status=%d body=%s", putRec.Code, putRec.Body.String())
	}
	var putSnap RoutingSnapshot
	if err := json.Unmarshal(putRec.Body.Bytes(), &putSnap); err != nil {
		t.Fatal(err)
	}
	if putSnap.Effective.Model != "latest" {
		t.Fatalf("PUT retired model expected latest, got %q", putSnap.Effective.Model)
	}

	// 3b. Explicit retired dead NIM model on POST /api/amnion/v1/dispatch also normalizes to "latest".
	dispBody, _ := json.Marshal(map[string]any{
		"repo":    "nim-repo",
		"prompt":  "Audit module dependencies",
		"harness": "pincher",
		"model":   "qwen/qwen3-coder-480b",
	})
	dispReq := httptest.NewRequest(http.MethodPost, "http://127.0.0.1:8080/api/amnion/v1/dispatch", bytes.NewReader(dispBody))
	dispReq.Header.Set(SessionTokenHeader, b.sessionToken)
	dispRec := httptest.NewRecorder()
	b.ServeHTTP(dispRec, dispReq)
	if dispRec.Code != http.StatusAccepted {
		t.Fatalf("POST dispatch retired model status=%d body=%s", dispRec.Code, dispRec.Body.String())
	}
	var dispSnap struct {
		Envelope OrchestrationEnvelope `json:"envelope"`
	}
	if err := json.Unmarshal(dispRec.Body.Bytes(), &dispSnap); err != nil {
		t.Fatal(err)
	}
	if dispSnap.Envelope.EffectiveRoute.Model != "latest" {
		t.Fatalf("POST dispatch explicit retired model expected latest, got %q", dispSnap.Envelope.EffectiveRoute.Model)
	}

	// 4. When live Pincher reports a configured active provider model, retired override falls back to it.
	const bearer = "test-live-pincher-token-0123456789abcdef"
	liveModel := "nvidia/nemotron-3-ultra-550b-a55b"
	liveSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/v1/provider" {
			writeJSON(w, http.StatusOK, map[string]any{
				"configured":  true,
				"provider":    "nvidia_nim",
				"model":       liveModel,
				"has_api_key": true,
			})
			return
		}
		http.NotFound(w, r)
	}))
	defer liveSrv.Close()

	b.mu.Lock()
	b.child = &childRuntime{
		baseURL:     liveSrv.URL,
		bearerToken: bearer,
		done:        make(chan struct{}),
	}
	b.mu.Unlock()

	rawDead, _ := json.Marshal(map[string]LocalRouteOverride{
		"nim-repo": {Harness: "pincher", Model: "deepseek-ai/deepseek-r1"},
	})
	if err := os.WriteFile(overridePath, rawDead, 0o600); err != nil {
		t.Fatal(err)
	}
	snapLive := b.resolveRoutingSnapshot("nim-repo", repoDir)
	if snapLive.Effective.Model != liveModel {
		t.Fatalf("expected retired override to normalize to live configured provider model %q, got %q", liveModel, snapLive.Effective.Model)
	}

	// 5. If the live provider itself reports a retired model, still fall back to "latest".
	liveModel = "meta/llama-3.3-70b-instruct"
	snapDeadProvider := b.resolveRoutingSnapshot("nim-repo", repoDir)
	if snapDeadProvider.Effective.Model != "latest" {
		t.Fatalf("expected retired live provider model to normalize to latest, got %q", snapDeadProvider.Effective.Model)
	}

	// Prevent Bridge.Close from calling stopChild on nil cmd.
	b.mu.Lock()
	b.child = nil
	b.mu.Unlock()
}

func TestForwardEnvelopeToPincherPersistsErrorsAndRedactsSecrets(t *testing.T) {
	tmp := t.TempDir()
	repoDir := filepath.Join(tmp, "err-repo")
	if err := os.MkdirAll(filepath.Join(repoDir, ".decapod"), 0o755); err != nil {
		t.Fatal(err)
	}
	overridePath := filepath.Join(tmp, "overrides.json")
	mgr := makeTestBundledManagerForRouting(t, false)
	resolver := staticTestResolver{roots: map[string]string{"err-repo": repoDir}}

	var nextStatus int
	var nextPayload map[string]any
	mockPincher := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/v1/intents" {
			writeJSON(w, nextStatus, nextPayload)
			return
		}
		http.NotFound(w, r)
	}))
	defer mockPincher.Close()

	dispatchAndWait := func(t *testing.T, prompt string, status int, payload map[string]any) (StashedIntent, StashedIntent) {
		t.Helper()
		nextStatus = status
		nextPayload = payload

		b, err := New(Options{
			BundleManager:       mgr,
			RepoResolver:        resolver,
			RoutingOverridePath: overridePath,
			RequestTimeout:      5 * time.Second,
		})
		if err != nil {
			t.Fatal(err)
		}
		b.mu.Lock()
		b.child = &childRuntime{
			baseURL:     mockPincher.URL,
			bearerToken: "test-pincher-token-0123456789abcdef0123456789abcdef",
			done:        make(chan struct{}),
		}
		b.mu.Unlock()
		defer func() {
			b.mu.Lock()
			b.child = nil
			b.mu.Unlock()
			_ = b.Close()
		}()

		body, _ := json.Marshal(map[string]any{
			"repo":   "err-repo",
			"prompt": prompt,
			"source": "text",
		})
		req := httptest.NewRequest(http.MethodPost, "http://127.0.0.1:8080/api/amnion/v1/dispatch", bytes.NewReader(body))
		req.Header.Set(SessionTokenHeader, b.sessionToken)
		rec := httptest.NewRecorder()
		b.ServeHTTP(rec, req)
		if rec.Code != http.StatusAccepted {
			t.Fatalf("dispatch status=%d body=%s", rec.Code, rec.Body.String())
		}
		var dispResp struct {
			Intent StashedIntent `json:"intent"`
		}
		if err := json.Unmarshal(rec.Body.Bytes(), &dispResp); err != nil {
			t.Fatal(err)
		}
		intentID := dispResp.Intent.ID

		// Poll until async forwardEnvelopeToPincher completes and transitions out of "submitted".
		deadline := time.Now().Add(3 * time.Second)
		var memItem StashedIntent
		for time.Now().Before(deadline) {
			for _, it := range b.stashed.list("err-repo") {
				if it.ID == intentID && it.State != "submitted" {
					memItem = it
					break
				}
			}
			if memItem.ID != "" {
				break
			}
			time.Sleep(15 * time.Millisecond)
		}
		if memItem.ID == "" {
			t.Fatalf("intent %s remained stuck in submitted state", intentID)
		}

		// Hydrate from a brand-new Bridge reading SQLite to prove durable persistence (never stuck in SQLite).
		bFresh, err := New(Options{
			RepoResolver:        resolver,
			RoutingOverridePath: overridePath,
		})
		if err != nil {
			t.Fatal(err)
		}
		defer bFresh.Close()

		var persistedItem StashedIntent
		for _, it := range bFresh.loadPersistedAmnionSessions(repoDir, "err-repo", 32) {
			if it.ID == intentID {
				persistedItem = it
				break
			}
		}
		if persistedItem.ID == "" {
			t.Fatalf("intent %s missing from persisted SQLite amnion_sessions", intentID)
		}
		return memItem, persistedItem
	}

	// Case 1: HTTP 500 with error/message containing secret API key + Bearer token.
	mem500, db500 := dispatchAndWait(t, "trigger 500", http.StatusInternalServerError, map[string]any{
		"error":   "provider_error",
		"message": "NIM upstream 404 for key nvapi-SECRETKEY999999999 with Bearer tok_secret_abc123",
	})
	for label, it := range map[string]StashedIntent{"memory": mem500, "sqlite": db500} {
		if it.State != "failed" {
			t.Fatalf("%s 500 state = %q, want failed", label, it.State)
		}
		if !strings.HasPrefix(it.Summary, "Dispatch failed (500): ") || !strings.Contains(it.Summary, "NIM upstream 404") {
			t.Fatalf("%s 500 summary missing extracted reason: %q", label, it.Summary)
		}
		if strings.Contains(it.Summary, "nvapi-SECRETKEY999999999") || strings.Contains(it.Summary, "tok_secret_abc123") {
			t.Fatalf("%s 500 summary leaked secret: %q", label, it.Summary)
		}
		if !strings.Contains(it.Summary, "[REDACTED]") {
			t.Fatalf("%s 500 summary expected [REDACTED] marker: %q", label, it.Summary)
		}
	}

	// Case 2: HTTP 422 with only parsed["error"] field (no "message").
	mem422, db422 := dispatchAndWait(t, "trigger 422", http.StatusUnprocessableEntity, map[string]any{
		"error": "model_not_available",
	})
	for label, it := range map[string]StashedIntent{"memory": mem422, "sqlite": db422} {
		if it.State != "failed" || it.Summary != "Dispatch failed (422): model_not_available" {
			t.Fatalf("%s 422 unexpected state=%q summary=%q", label, it.State, it.Summary)
		}
	}

	// Case 3: HTTP 401 auth challenge must persist question/auth_action/redacted summary to SQLite!
	mem401, db401 := dispatchAndWait(t, "trigger 401", http.StatusUnauthorized, map[string]any{
		"provider": "nvidia_nim",
		"message":  "Invalid key sk-ant-secretvalue1234567890",
	})
	for label, it := range map[string]StashedIntent{"memory": mem401, "sqlite": db401} {
		if it.State != "question" || it.AuthAction != "api_key" || it.AuthProvider != "nvidia_nim" {
			t.Fatalf("%s 401 unexpected item: %+v", label, it)
		}
		if !strings.HasPrefix(it.Summary, "Auth required") {
			t.Fatalf("%s 401 summary = %q, want Auth required prefix", label, it.Summary)
		}
		if strings.Contains(it.Summary, "sk-ant-secretvalue1234567890") {
			t.Fatalf("%s 401 summary leaked secret: %q", label, it.Summary)
		}
	}

	// Case 4: HTTP 403 governance denial without login_url/provider persists blocked/denied + redacts secrets.
	mem403, db403 := dispatchAndWait(t, "trigger 403", http.StatusForbidden, map[string]any{
		"error":   "policy_denied",
		"message": "Denied request api_key=nvapi-FORBIDDENKEY12345",
	})
	for label, it := range map[string]StashedIntent{"memory": mem403, "sqlite": db403} {
		if it.State != "blocked" {
			t.Fatalf("%s 403 state = %q, want blocked", label, it.State)
		}
		if strings.Contains(it.Summary, "nvapi-FORBIDDENKEY12345") {
			t.Fatalf("%s 403 summary leaked secret: %q", label, it.Summary)
		}
	}
}
