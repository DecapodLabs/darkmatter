package amnionbridge

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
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
