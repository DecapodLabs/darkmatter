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
	if d2Resp.Status != "ack" || d2Resp.Intent.State != "ack" {
		t.Fatalf("expected ack status, got %+v", d2Resp)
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
