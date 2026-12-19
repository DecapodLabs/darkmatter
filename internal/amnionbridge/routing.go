package amnionbridge

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

// AgentRouteSlot describes a harness + model pair in a routing tier.
type AgentRouteSlot struct {
	Harness string `json:"harness"`
	Model   string `json:"model,omitempty"`
}

// AgentRoutingConfig captures maintainer-declared [agent.routing] defaults from .decapod/config.toml.
type AgentRoutingConfig struct {
	OrchestratorPolicy string         `json:"orchestrator_policy"`
	Primary            AgentRouteSlot `json:"primary"`
	Secondary          AgentRouteSlot `json:"secondary"`
	Tertiary           AgentRouteSlot `json:"tertiary"`
}

// LocalRouteOverride captures a user's local Darkmatter UI override for a repository.
type LocalRouteOverride struct {
	Harness   string `json:"harness,omitempty"`
	Model     string `json:"model,omitempty"`
	UpdatedAt string `json:"updated_at,omitempty"`
}

// HarnessOption enumerates an available canonical harness + its ToS-compliant CLI availability.
type HarnessOption struct {
	ID           string   `json:"id"`
	Label        string   `json:"label"`
	Models       []string `json:"models"`
	CLIBinary    string   `json:"cli_binary,omitempty"`
	Installed    bool     `json:"installed"`
	ToSCompliant bool     `json:"tos_compliant"`
}

// RoutingSnapshot is returned by GET/PUT /api/amnion/v1/routing.
type RoutingSnapshot struct {
	RepoID             string              `json:"repo_id"`
	OrchestratorPolicy string              `json:"orchestrator_policy"`
	RepoDefaults       AgentRoutingConfig  `json:"repo_defaults"`
	LocalOverride      *LocalRouteOverride `json:"local_override,omitempty"`
	Effective          AgentRouteSlot      `json:"effective"`
	EffectiveSource    string              `json:"effective_source"`
	AvailableHarnesses []HarnessOption     `json:"available_harnesses"`
}

// StashedIntent tracks a concise prompt -> ack -> (question) -> result lifecycle item
// persisted durably in the repo's Decapod database and correlated to Decapod todos (0 | 1 | N).
type StashedIntent struct {
	ID                string         `json:"id"`
	RepoID            string         `json:"repo_id"`
	ThreadIndex       int            `json:"thread_index"`
	ParentIntentID    string         `json:"parent_intent_id,omitempty"`
	TodoIDs           []string       `json:"todo_ids,omitempty"`
	TodoCardinality   string         `json:"todo_cardinality,omitempty"` // create_new | attach_existing | fan_out_many
	SpatialContext    map[string]any `json:"spatial_context,omitempty"`
	Prompt            string         `json:"prompt"`
	Source            string         `json:"source"`
	EffectiveRoute    AgentRouteSlot `json:"effective_route"`
	RouteSource       string         `json:"route_source"`
	State             string         `json:"state"` // ack | question | result | failed | offline
	Summary           string         `json:"summary"`
	Question          string         `json:"question,omitempty"`
	Result            string         `json:"result,omitempty"`
	AuthAction        string         `json:"auth_action,omitempty"` // login | api_key
	AuthProvider      string         `json:"auth_provider,omitempty"`
	AuthURL           string         `json:"auth_url,omitempty"`
	RunID             string         `json:"run_id,omitempty"`
	PersistenceTarget string         `json:"persistence_target,omitempty"` // decapod_db | local_fallback | memory_only
	DecapodConfigured bool           `json:"decapod_configured"`
	CreatedAt         string         `json:"created_at"`
	UpdatedAt         string         `json:"updated_at"`
}

// RecentIntentRef is included in every orchestration envelope so the primary agent
// can resolve natural follow-ups ("following up on 3 prompts ago...") purely by inference.
type RecentIntentRef struct {
	PromptsAgo int    `json:"prompts_ago"`
	ID         string `json:"id"`
	RepoID     string `json:"repo_id"`
	Prompt     string `json:"prompt"`
	State      string `json:"state"`
	Summary    string `json:"summary,omitempty"`
	RunID      string `json:"run_id,omitempty"`
	CreatedAt  string `json:"created_at"`
}

// OrchestrationEnvelope carries raw user prose + structured context to the primary orchestrator
// with zero brittle keyword-scraping heuristics.
type OrchestrationEnvelope struct {
	SchemaVersion          string             `json:"schema_version"`
	UserPrompt             string             `json:"user_prompt"`
	Source                 string             `json:"source"`
	RepoID                 string             `json:"repo_id"`
	ThreadIndex            int                `json:"thread_index"`
	ParentIntentID         string             `json:"parent_intent_id,omitempty"`
	TodoIDs                []string           `json:"todo_ids,omitempty"`
	TodoCardinality        string             `json:"todo_cardinality"`
	SpatialContext         map[string]any     `json:"spatial_context,omitempty"`
	ActiveThreads          []map[string]any   `json:"active_threads,omitempty"`
	OrchestratorPolicy     string             `json:"orchestrator_policy"`
	EffectiveRoute         AgentRouteSlot     `json:"effective_route"`
	RouteSource            string             `json:"route_source"`
	FallbackChain          []AgentRouteSlot   `json:"fallback_chain"`
	AvailableHarnesses     []HarnessOption    `json:"available_harnesses"`
	RecentIntents          []RecentIntentRef  `json:"recent_intents"`
	OrchestrationDirective string             `json:"orchestration_directive"`
}

const (
	orchestrationEnvelopeSchema = "darkmatter.orchestration_envelope.v1"
	maxStashedIntents           = 32
	maxRecentLedgerItems        = 15
	primaryOrchestratorGuide    = "You are the primary orchestrator for this repository under Decapod governance. Rely on inference (never brittle keyword rules) to interpret the raw user_prompt, spatial_context, and thread_index (Thread 0 has visibility across all active_threads). Every prompt maps to 0 (create new Decapod todo(s)), 1 (attach to existing todo / threaded agent stream), or N (orchestrate across multiple todos/streams) inside the repo's Decapod database. Invoke official sanctioned harnesses using their latest models within Terms of Service. Respond concisely following the ack -> (question only if irreducibly ambiguous) -> result lifecycle."
)

func DefaultAgentRoutingConfig() AgentRoutingConfig {
	return AgentRoutingConfig{
		OrchestratorPolicy: "primary_first",
		Primary:            AgentRouteSlot{Harness: "antigravity", Model: "latest"},
		Secondary:          AgentRouteSlot{Harness: "claude", Model: "latest"},
		Tertiary:           AgentRouteSlot{Harness: "codex", Model: "latest"},
	}
}

func isCLIInstalled(bin string) bool {
	if strings.TrimSpace(bin) == "" {
		return false
	}
	_, err := exec.LookPath(bin)
	return err == nil
}

func DefaultAvailableHarnesses() []HarnessOption {
	return []HarnessOption{
		{ID: "antigravity", Label: "Antigravity", Models: []string{"latest"}, CLIBinary: "agy", Installed: isCLIInstalled("agy"), ToSCompliant: true},
		{ID: "claude", Label: "Claude Code", Models: []string{"latest"}, CLIBinary: "claude", Installed: isCLIInstalled("claude"), ToSCompliant: true},
		{ID: "codex", Label: "Codex", Models: []string{"latest"}, CLIBinary: "codex", Installed: isCLIInstalled("codex"), ToSCompliant: true},
		{ID: "pincher", Label: "Pincher Direct (NVIDIA NIM & OSS)", Models: []string{"latest", "nvidia/nemotron-ultra-253b", "deepseek-ai/deepseek-r1", "qwen/qwen3-coder-480b"}, CLIBinary: "pincher", Installed: isCLIInstalled("pincher"), ToSCompliant: true},
	}
}

// ParseRepoAgentRouting reads optional [agent.routing] tables from <repoRoot>/.decapod/config.toml
// and merges them on top of sensible defaults.
func ParseRepoAgentRouting(repoRoot string) AgentRoutingConfig {
	cfg := DefaultAgentRoutingConfig()
	if strings.TrimSpace(repoRoot) == "" {
		return cfg
	}
	raw, err := os.ReadFile(filepath.Join(repoRoot, ".decapod", "config.toml"))
	if err != nil {
		return cfg
	}
	return ParseAgentRoutingTOML(string(raw))
}

// ParseAgentRoutingTOML parses [agent.routing], [agent.routing.primary], [agent.routing.secondary],
// and [agent.routing.tertiary] from a TOML string while preserving sensible defaults.
func ParseAgentRoutingTOML(tomlText string) AgentRoutingConfig {
	cfg := DefaultAgentRoutingConfig()
	section := ""
	scanner := bufio.NewScanner(strings.NewReader(tomlText))
	for scanner.Scan() {
		line := stripTOMLComment(scanner.Text())
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		if strings.HasPrefix(line, "[") && strings.HasSuffix(line, "]") {
			section = strings.TrimSpace(line[1 : len(line)-1])
			continue
		}
		eq := strings.IndexByte(line, '=')
		if eq <= 0 {
			continue
		}
		key := strings.TrimSpace(line[:eq])
		val := unquoteTOMLValue(strings.TrimSpace(line[eq+1:]))
		if val == "" {
			continue
		}
		switch section {
		case "agent.routing":
			if key == "orchestrator_policy" && (val == "primary_first" || val == "explicit_only") {
				cfg.OrchestratorPolicy = val
			}
		case "agent.routing.primary":
			if key == "harness" {
				cfg.Primary.Harness = val
			} else if key == "model" {
				cfg.Primary.Model = val
			}
		case "agent.routing.secondary":
			if key == "harness" {
				cfg.Secondary.Harness = val
			} else if key == "model" {
				cfg.Secondary.Model = val
			}
		case "agent.routing.tertiary":
			if key == "harness" {
				cfg.Tertiary.Harness = val
			} else if key == "model" {
				cfg.Tertiary.Model = val
			}
		}
	}
	return cfg
}

func stripTOMLComment(line string) string {
	inSingle := false
	inDouble := false
	escaped := false
	for i := 0; i < len(line); i++ {
		ch := line[i]
		if escaped {
			escaped = false
			continue
		}
		if ch == '\\' && inDouble {
			escaped = true
			continue
		}
		if ch == '"' && !inSingle {
			inDouble = !inDouble
		} else if ch == '\'' && !inDouble {
			inSingle = !inSingle
		} else if ch == '#' && !inSingle && !inDouble {
			return line[:i]
		}
	}
	return line
}

func unquoteTOMLValue(val string) string {
	if len(val) >= 2 {
		if (val[0] == '"' && val[len(val)-1] == '"') || (val[0] == '\'' && val[len(val)-1] == '\'') {
			return strings.TrimSpace(val[1 : len(val)-1])
		}
	}
	return strings.TrimSpace(val)
}

type stashedStore struct {
	mu    sync.Mutex
	items []StashedIntent
}

func (s *stashedStore) add(item StashedIntent) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.items = append([]StashedIntent{item}, s.items...)
	if len(s.items) > maxStashedIntents {
		s.items = s.items[:maxStashedIntents]
	}
}

func (s *stashedStore) update(id string, fn func(*StashedIntent)) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for i := range s.items {
		if s.items[i].ID == id {
			fn(&s.items[i])
			s.items[i].UpdatedAt = time.Now().UTC().Format(time.RFC3339)
			return
		}
	}
}

func (s *stashedStore) list(repoID string) []StashedIntent {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := make([]StashedIntent, 0, len(s.items))
	for _, it := range s.items {
		if repoID != "" && it.RepoID != repoID {
			continue
		}
		out = append(out, it)
	}
	return out
}

func (s *stashedStore) recentRefs(repoID string, limit int) []RecentIntentRef {
	items := s.list(repoID)
	if limit > 0 && len(items) > limit {
		items = items[:limit]
	}
	refs := make([]RecentIntentRef, 0, len(items))
	for i, it := range items {
		refs = append(refs, RecentIntentRef{
			PromptsAgo: i + 1,
			ID:         it.ID,
			RepoID:     it.RepoID,
			Prompt:     it.Prompt,
			State:      it.State,
			Summary:    it.Summary,
			RunID:      it.RunID,
			CreatedAt:  it.CreatedAt,
		})
	}
	return refs
}

func (b *Bridge) routingOverrideFilePath() string {
	if strings.TrimSpace(b.opts.RoutingOverridePath) != "" {
		return b.opts.RoutingOverridePath
	}
	cfgDir, err := os.UserConfigDir()
	if err != nil || strings.TrimSpace(cfgDir) == "" {
		return ""
	}
	return filepath.Join(cfgDir, "darkmatter", "routing-overrides.json")
}

func (b *Bridge) readRoutingOverrides() map[string]LocalRouteOverride {
	out := map[string]LocalRouteOverride{}
	p := b.routingOverrideFilePath()
	if p == "" {
		return out
	}
	raw, err := os.ReadFile(p)
	if err != nil {
		return out
	}
	_ = json.Unmarshal(raw, &out)
	return out
}

func (b *Bridge) writeRoutingOverrides(overrides map[string]LocalRouteOverride) error {
	p := b.routingOverrideFilePath()
	if p == "" {
		return nil
	}
	if err := os.MkdirAll(filepath.Dir(p), 0o700); err != nil {
		return err
	}
	raw, err := json.MarshalIndent(overrides, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(p, append(raw, '\n'), 0o600)
}

func (b *Bridge) resolveRoutingSnapshot(repoID, repoRoot string) RoutingSnapshot {
	repoCfg := ParseRepoAgentRouting(repoRoot)
	b.routingMu.Lock()
	overrides := b.readRoutingOverrides()
	b.routingMu.Unlock()

	var local *LocalRouteOverride
	effective := repoCfg.Primary
	source := "repo_config"
	if ov, ok := overrides[repoID]; ok && strings.TrimSpace(ov.Harness) != "" {
		copyOv := ov
		local = &copyOv
		effective = AgentRouteSlot{Harness: strings.TrimSpace(ov.Harness), Model: strings.TrimSpace(ov.Model)}
		source = "local_override"
	} else if repoRoot == "" {
		source = "default"
	}

	return RoutingSnapshot{
		RepoID:             repoID,
		OrchestratorPolicy: repoCfg.OrchestratorPolicy,
		RepoDefaults:       repoCfg,
		LocalOverride:      local,
		Effective:          effective,
		EffectiveSource:    source,
		AvailableHarnesses: DefaultAvailableHarnesses(),
	}
}

func (b *Bridge) handleGetRouting(w http.ResponseWriter, r *http.Request) {
	rawRepo := strings.TrimSpace(r.URL.Query().Get("repo"))
	repoID, canonRoot, status, code, msg := b.resolveAllowedRepo(rawRepo)
	if rawRepo != "" && status != http.StatusOK {
		writeJSONError(w, status, code, msg)
		return
	}
	snap := b.resolveRoutingSnapshot(repoID, canonRoot)
	writeJSON(w, http.StatusOK, snap)
}

func (b *Bridge) handlePutRouting(w http.ResponseWriter, r *http.Request) {
	body, err := readJSONObject(r.Body)
	if err != nil {
		writeJSONError(w, http.StatusBadRequest, "invalid_json", err.Error())
		return
	}
	rawRepo, _ := body["repo"].(string)
	repoID, canonRoot, status, code, msg := b.resolveAllowedRepo(rawRepo)
	if status != http.StatusOK {
		writeJSONError(w, status, code, msg)
		return
	}
	resetFlag, _ := body["reset"].(bool)
	harness, _ := body["harness"].(string)
	model, _ := body["model"].(string)
	harness = strings.TrimSpace(strings.ToLower(harness))
	model = strings.TrimSpace(model)

	b.routingMu.Lock()
	overrides := b.readRoutingOverrides()
	if resetFlag || harness == "" {
		delete(overrides, repoID)
	} else {
		overrides[repoID] = LocalRouteOverride{
			Harness:   harness,
			Model:     model,
			UpdatedAt: time.Now().UTC().Format(time.RFC3339),
		}
	}
	writeErr := b.writeRoutingOverrides(overrides)
	b.routingMu.Unlock()
	if writeErr != nil {
		writeJSONError(w, http.StatusInternalServerError, "override_persist_failed", "Could not persist local routing override.")
		return
	}
	writeJSON(w, http.StatusOK, b.resolveRoutingSnapshot(repoID, canonRoot))
}

func (b *Bridge) handleListStashed(w http.ResponseWriter, r *http.Request) {
	rawRepo := strings.TrimSpace(r.URL.Query().Get("repo"))
	repoID := ""
	canonRoot := ""
	if rawRepo != "" {
		resolved, root, status, code, msg := b.resolveAllowedRepo(rawRepo)
		if status != http.StatusOK {
			writeJSONError(w, status, code, msg)
			return
		}
		repoID = resolved
		canonRoot = root
	}
	memItems := b.stashed.list(repoID)
	persisted := b.loadPersistedAmnionSessions(canonRoot, repoID, maxStashedIntents)
	seen := make(map[string]bool, len(memItems)+len(persisted))
	merged := make([]StashedIntent, 0, len(memItems)+len(persisted))
	for _, it := range memItems {
		seen[it.ID] = true
		merged = append(merged, it)
	}
	for _, it := range persisted {
		if !seen[it.ID] {
			seen[it.ID] = true
			merged = append(merged, it)
		}
	}
	if len(merged) > maxStashedIntents {
		merged = merged[:maxStashedIntents]
	}
	_, persistenceTarget, decapodConfigured := b.resolveSessionDBPath(canonRoot)
	writeJSON(w, http.StatusOK, map[string]any{
		"items":              merged,
		"persistence_target": persistenceTarget,
		"decapod_configured": decapodConfigured,
		"pincher_connected":  b.opts.BundleManager != nil,
	})
}

func (b *Bridge) handleDispatch(w http.ResponseWriter, r *http.Request) {
	body, err := readJSONObject(r.Body)
	if err != nil {
		writeJSONError(w, http.StatusBadRequest, "invalid_json", err.Error())
		return
	}
	prompt, _ := body["prompt"].(string)
	prompt = strings.TrimSpace(prompt)
	if prompt == "" {
		writeJSONError(w, http.StatusBadRequest, "empty_prompt", "Provide a prompt to dispatch.")
		return
	}
	rawRepo, _ := body["repo"].(string)
	repoID, canonRoot, status, code, msg := b.resolveAllowedRepo(rawRepo)
	if rawRepo != "" && status != http.StatusOK {
		writeJSONError(w, status, code, msg)
		return
	}
	source, _ := body["source"].(string)
	if source != "voice" {
		source = "text"
	}
	threadIndex := 0
	if ti, ok := body["thread_index"].(float64); ok && ti >= 0 {
		threadIndex = int(ti)
	}
	parentIntentID, _ := body["parent_intent_id"].(string)
	parentIntentID = strings.TrimSpace(parentIntentID)
	var todoIDs []string
	if rawTodos, ok := body["todo_ids"].([]any); ok {
		for _, v := range rawTodos {
			if s, ok := v.(string); ok && strings.TrimSpace(s) != "" {
				todoIDs = append(todoIDs, strings.TrimSpace(s))
			}
		}
	}
	todoCardinality := inferTodoCardinality(todoIDs)
	var spatialCtx map[string]any
	if sc, ok := body["spatial_context"].(map[string]any); ok && len(sc) > 0 {
		spatialCtx = sc
	}
	var activeThreads []map[string]any
	if rawAT, ok := body["active_threads"].([]any); ok {
		for _, v := range rawAT {
			if m, ok := v.(map[string]any); ok {
				activeThreads = append(activeThreads, m)
			}
		}
	}

	snap := b.resolveRoutingSnapshot(repoID, canonRoot)
	effective := snap.Effective
	routeSource := snap.EffectiveSource
	if explicitHarness, _ := body["harness"].(string); strings.TrimSpace(explicitHarness) != "" {
		effective.Harness = strings.TrimSpace(strings.ToLower(explicitHarness))
		if explicitModel, _ := body["model"].(string); strings.TrimSpace(explicitModel) != "" {
			effective.Model = strings.TrimSpace(explicitModel)
		}
		routeSource = "explicit_request"
	}

	recentRefs := b.stashed.recentRefs(repoID, maxRecentLedgerItems)
	envelope := OrchestrationEnvelope{
		SchemaVersion:      orchestrationEnvelopeSchema,
		UserPrompt:         prompt,
		Source:             source,
		RepoID:             repoID,
		ThreadIndex:        threadIndex,
		ParentIntentID:     parentIntentID,
		TodoIDs:            todoIDs,
		TodoCardinality:    todoCardinality,
		SpatialContext:     spatialCtx,
		ActiveThreads:      activeThreads,
		OrchestratorPolicy: snap.OrchestratorPolicy,
		EffectiveRoute:     effective,
		RouteSource:        routeSource,
		FallbackChain: []AgentRouteSlot{
			snap.RepoDefaults.Primary,
			snap.RepoDefaults.Secondary,
			snap.RepoDefaults.Tertiary,
		},
		AvailableHarnesses:     snap.AvailableHarnesses,
		RecentIntents:          recentRefs,
		OrchestrationDirective: primaryOrchestratorGuide,
	}

	tok, _ := randomHexToken(8)
	nowStr := time.Now().UTC().Format(time.RFC3339)
	routeLabel := effective.Harness
	if effective.Model != "" {
		routeLabel = fmt.Sprintf("%s · %s", effective.Harness, effective.Model)
	}
	pincherReady := b.opts.BundleManager != nil && canonRoot != ""
	initState := "ack"
	initSummary := fmt.Sprintf("Ack · routed to %s", routeLabel)
	if !pincherReady {
		initState = "offline"
		initSummary = fmt.Sprintf("Saved locally · Pincher offline (%s)", routeLabel)
	}
	item := StashedIntent{
		ID:              "intent_" + tok,
		RepoID:          repoID,
		ThreadIndex:     threadIndex,
		ParentIntentID:  parentIntentID,
		TodoIDs:         todoIDs,
		TodoCardinality: todoCardinality,
		SpatialContext:  spatialCtx,
		Prompt:          prompt,
		Source:          source,
		EffectiveRoute:  effective,
		RouteSource:     routeSource,
		State:           initState,
		Summary:         initSummary,
		CreatedAt:       nowStr,
		UpdatedAt:       nowStr,
	}
	target, decapodCfg := b.upsertAmnionSession(canonRoot, item)
	item.PersistenceTarget = target
	item.DecapodConfigured = decapodCfg
	if target == "decapod_db" && !pincherReady {
		item.Summary = fmt.Sprintf("Saved in Decapod DB · Pincher offline (%s)", routeLabel)
		b.upsertAmnionSession(canonRoot, item)
	}
	b.stashed.add(item)

	// Forward asynchronously to bundled Pincher when available so the UI receives an immediate ack
	// and stashed card lifecycle transitions to question/result without blocking the user.
	if pincherReady {
		go b.forwardEnvelopeToPincher(item.ID, canonRoot, envelope)
	}

	writeJSON(w, http.StatusAccepted, map[string]any{
		"status":             initState,
		"intent":             item,
		"envelope":           envelope,
		"pincher_connected":  pincherReady,
		"persistence_target": target,
		"decapod_configured": decapodCfg,
	})
}

func (b *Bridge) forwardEnvelopeToPincher(intentID, canonRoot string, env OrchestrationEnvelope) {
	ctx, cancel := context.WithTimeout(context.Background(), b.opts.RequestTimeout)
	defer cancel()
	child, err := b.ensurePincherRunning(ctx)
	if err != nil {
		return
	}
	payload := map[string]any{
		"repo":                   canonRoot,
		"prompt":                 env.UserPrompt,
		"orchestration_envelope": env,
	}
	raw, _ := json.Marshal(payload)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, child.baseURL+"/v1/intents", bytes.NewReader(raw))
	if err != nil {
		return
	}
	req.Header.Set("Authorization", "Bearer "+child.bearerToken)
	req.Header.Set("Accept", "application/json")
	req.Header.Set("Content-Type", "application/json")
	resp, err := b.httpClient.Do(req)
	if err != nil {
		b.stashed.update(intentID, func(it *StashedIntent) {
			it.State = "failed"
			it.Summary = "Orchestrator unreachable"
			b.upsertAmnionSession(canonRoot, *it)
		})
		return
	}
	defer resp.Body.Close()
	respBytes, _ := io.ReadAll(io.LimitReader(resp.Body, 2*1024*1024))
	var parsed map[string]any
	if json.Unmarshal(respBytes, &parsed) == nil && parsed != nil {
		runID, _ := parsed["run_id"].(string)
		question, _ := parsed["question"].(string)
		summary, _ := parsed["summary"].(string)
		var returnedTodos []string
		if rawTodos, ok := parsed["todo_ids"].([]any); ok {
			for _, v := range rawTodos {
				if s, ok := v.(string); ok && strings.TrimSpace(s) != "" {
					returnedTodos = append(returnedTodos, strings.TrimSpace(s))
				}
			}
		}
		if resp.StatusCode >= 200 && resp.StatusCode < 300 {
			b.stashed.update(intentID, func(it *StashedIntent) {
				if runID != "" {
					it.RunID = runID
				}
				if len(returnedTodos) > 0 {
					it.TodoIDs = returnedTodos
					it.TodoCardinality = inferTodoCardinality(returnedTodos)
				}
				if strings.TrimSpace(question) != "" {
					it.State = "question"
					it.Question = strings.TrimSpace(question)
					it.Summary = "Needs your input"
				} else if strings.TrimSpace(summary) != "" {
					it.State = "result"
					it.Result = strings.TrimSpace(summary)
					it.Summary = strings.TrimSpace(summary)
				}
				b.upsertAmnionSession(canonRoot, *it)
			})
			return
		}
	}
	if resp.StatusCode == http.StatusUnauthorized || resp.StatusCode == http.StatusForbidden {
		authURL, _ := parsed["login_url"].(string)
		providerName, _ := parsed["provider"].(string)
		if providerName == "" {
			providerName = env.EffectiveRoute.Harness
		}
		action := "api_key"
		if strings.TrimSpace(authURL) != "" {
			action = "login"
		}
		b.stashed.update(intentID, func(it *StashedIntent) {
			it.State = "question"
			it.AuthAction = action
			it.AuthProvider = providerName
			it.AuthURL = strings.TrimSpace(authURL)
			if action == "login" {
				it.Question = fmt.Sprintf("Sign in to %s to continue this task.", providerName)
			} else {
				it.Question = fmt.Sprintf("Enter your %s API key to continue this task.", providerName)
			}
			it.Summary = "Auth required"
		})
		return
	}
	if resp.StatusCode >= 400 {
		b.stashed.update(intentID, func(it *StashedIntent) {
			it.State = "failed"
			it.Summary = fmt.Sprintf("Dispatch failed (%d)", resp.StatusCode)
		})
	}
}
