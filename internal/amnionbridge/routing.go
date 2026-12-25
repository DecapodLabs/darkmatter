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
	"regexp"
	"strings"
	"sync"
	"time"
	"unicode/utf8"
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

// AuthorizedRepoSummary is a compact, read-only summary of an authorized repository in the estate inventory.
type AuthorizedRepoSummary struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

// StashedIntent tracks a concise submitted -> ack -> (question|blocked) -> result lifecycle item
// persisted durably in the repo's Decapod database (or local estate store) and correlated to Decapod todos (0 | 1 | N).
type StashedIntent struct {
	ID                string           `json:"id"`
	RepoID            string           `json:"repo_id"`
	SelectedRepo      bool             `json:"selected_repo"`
	ScopeGranularity  string           `json:"scope_granularity,omitempty"` // estate | org | repo | component | line | multi
	ThreadIndex       int              `json:"thread_index"`
	ParentIntentID    string           `json:"parent_intent_id,omitempty"`
	TodoIDs           []string         `json:"todo_ids,omitempty"`
	TodoCardinality   string           `json:"todo_cardinality,omitempty"` // create_new | attach_existing | fan_out_many
	SpatialContext    map[string]any   `json:"spatial_context,omitempty"`
	PinnedContext     []map[string]any `json:"pinned_context,omitempty"`
	SubmittedContext  map[string]any   `json:"submitted_context,omitempty"`
	Prompt            string           `json:"prompt"`
	Source            string           `json:"source"`
	EffectiveRoute    AgentRouteSlot   `json:"effective_route"`
	RouteSource       string           `json:"route_source"`
	State             string           `json:"state"`                  // submitted | ack | question | blocked | result | failed | offline
	OutcomeKind       string           `json:"outcome_kind,omitempty"` // inquiry | clarification | execution | blocked | denied | empty_inventory | disconnected
	ProofRefs         []string         `json:"proof_refs,omitempty"`
	Summary           string           `json:"summary"`
	Question          string           `json:"question,omitempty"`
	Result            string           `json:"result,omitempty"`
	AuthAction        string           `json:"auth_action,omitempty"` // login | api_key
	AuthProvider      string           `json:"auth_provider,omitempty"`
	AuthURL           string           `json:"auth_url,omitempty"`
	RunID             string           `json:"run_id,omitempty"`
	PersistenceTarget string           `json:"persistence_target,omitempty"` // decapod_db | local_fallback | memory_only
	DecapodConfigured bool             `json:"decapod_configured"`
	CreatedAt         string           `json:"created_at"`
	UpdatedAt         string           `json:"updated_at"`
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
	SchemaVersion          string                  `json:"schema_version"`
	UserPrompt             string                  `json:"user_prompt"`
	Source                 string                  `json:"source"`
	RepoID                 string                  `json:"repo_id"`
	SelectedRepo           bool                    `json:"selected_repo"`
	ScopeGranularity       string                  `json:"scope_granularity"`
	AuthorizedInventory    []AuthorizedRepoSummary `json:"authorized_inventory,omitempty"`
	ThreadIndex            int                     `json:"thread_index"`
	ParentIntentID         string                  `json:"parent_intent_id,omitempty"`
	TodoIDs                []string                `json:"todo_ids,omitempty"`
	TodoCardinality        string                  `json:"todo_cardinality"`
	SpatialContext         map[string]any          `json:"spatial_context,omitempty"`
	PinnedContext          []map[string]any        `json:"pinned_context,omitempty"`
	SubmittedContext       map[string]any          `json:"submitted_context,omitempty"`
	ActiveThreads          []map[string]any        `json:"active_threads,omitempty"`
	OrchestratorPolicy     string                  `json:"orchestrator_policy"`
	EffectiveRoute         AgentRouteSlot          `json:"effective_route"`
	RouteSource            string                  `json:"route_source"`
	FallbackChain          []AgentRouteSlot        `json:"fallback_chain"`
	AvailableHarnesses     []HarnessOption         `json:"available_harnesses"`
	RecentIntents          []RecentIntentRef       `json:"recent_intents"`
	OrchestrationDirective string                  `json:"orchestration_directive"`
}

const (
	orchestrationEnvelopeSchema = "darkmatter.orchestration_envelope.v1"
	maxStashedIntents           = 32
	maxRecentLedgerItems        = 15
	maxPincherErrorSummaryRunes = 240
	primaryOrchestratorGuide    = "You are the primary orchestrator under Decapod governance. Rely on inference (never brittle keyword rules) to interpret user_prompt, scope_granularity (estate | org | repo | component | line | multi), authorized_inventory, spatial_context, pinned_context, and thread_index (Thread 0 orchestrates across the estate and all active_threads). When selected_repo is false (All Workspaces), resolve candidate repositories strictly from authorized_inventory without inventing an arbitrary default repo; clarify only material ambiguity; fail closed on unauthorized scope. Distinguish read-only inquiry, new governed Decapod todo(s), steering existing todo(s), and coordinating multiple concurrent workstreams. Spatial focus is never authorization; recheck canonical Decapod admission before effects. Invoke official sanctioned harnesses using their latest models within Terms of Service. Respond concisely following the submitted -> ack -> (question|blocked) -> result-with-proof lifecycle."
)

var (
	retiredDeadNIMModels = map[string]bool{
		"nvidia/nemotron-ultra-253b":      true,
		"deepseek-ai/deepseek-r1":         true,
		"qwen/qwen3-coder-480b":           true,
		"meta/llama-3.3-70b-instruct":     true,
		"qwen/qwen2.5-coder-32b-instruct": true,
	}

	pemPrivateKeyBlockRe = regexp.MustCompile(`(?is)-----BEGIN [A-Z0-9 ]*PRIVATE KEY-----.*?-----END [A-Z0-9 ]*PRIVATE KEY-----`)
	pemPrivateKeyLineRe  = regexp.MustCompile(`(?i)-----BEGIN [A-Z0-9 ]*PRIVATE KEY-----`)
)

func isRetiredDeadNIMModel(model string) bool {
	return retiredDeadNIMModels[strings.ToLower(strings.TrimSpace(model))]
}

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
		{ID: "pincher", Label: "Pincher Direct (NVIDIA NIM & OSS)", Models: []string{"latest", "nvidia/nemotron-3-ultra-550b-a55b", "mistralai/mistral-large-4-1t-a52b", "qwen/qwen4-35b-a3b"}, CLIBinary: "pincher", Installed: isCLIInstalled("pincher"), ToSCompliant: true},
	}
}

func (b *Bridge) isBundledPincherVerified() bool {
	if b == nil || b.opts.BundleManager == nil {
		return false
	}
	_, _, err := b.opts.BundleManager.VerifyAndResolve("pincher")
	return err == nil
}

func (b *Bridge) availableHarnesses() []HarnessOption {
	harnesses := DefaultAvailableHarnesses()
	if b.isBundledPincherVerified() {
		for i := range harnesses {
			if harnesses[i].ID == "pincher" {
				harnesses[i].Installed = true
			}
		}
	}
	return harnesses
}

func (b *Bridge) liveConfiguredPincherModel() string {
	if b == nil {
		return ""
	}
	b.mu.Lock()
	child := b.child
	if child != nil {
		select {
		case <-child.done:
			child = nil
		default:
		}
	}
	b.mu.Unlock()
	if child == nil {
		return ""
	}
	ctx, cancel := context.WithTimeout(context.Background(), 500*time.Millisecond)
	defer cancel()
	raw, err := b.fetchRedactedProvider(ctx, child)
	if err != nil {
		return ""
	}
	fields, ok := raw.(map[string]any)
	if !ok {
		return ""
	}
	if configured, _ := fields["configured"].(bool); !configured {
		return ""
	}
	model, _ := fields["model"].(string)
	model = strings.TrimSpace(model)
	if model == "" || isRetiredDeadNIMModel(model) {
		return ""
	}
	return model
}

func (b *Bridge) normalizeRoutingSlotModel(harness, model string) string {
	trimmed := strings.TrimSpace(model)
	if !isRetiredDeadNIMModel(trimmed) {
		return trimmed
	}
	if strings.EqualFold(strings.TrimSpace(harness), "pincher") || strings.TrimSpace(harness) == "" {
		if live := b.liveConfiguredPincherModel(); live != "" {
			return live
		}
	}
	return "latest"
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
			s.items[i].UpdatedAt = time.Now().UTC().Format(time.RFC3339)
			fn(&s.items[i])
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
	repoCfg.Primary.Model = b.normalizeRoutingSlotModel(repoCfg.Primary.Harness, repoCfg.Primary.Model)
	repoCfg.Secondary.Model = b.normalizeRoutingSlotModel(repoCfg.Secondary.Harness, repoCfg.Secondary.Model)
	repoCfg.Tertiary.Model = b.normalizeRoutingSlotModel(repoCfg.Tertiary.Harness, repoCfg.Tertiary.Model)

	b.routingMu.Lock()
	overrides := b.readRoutingOverrides()
	b.routingMu.Unlock()

	var local *LocalRouteOverride
	effective := repoCfg.Primary
	source := "repo_config"
	if ov, ok := overrides[repoID]; ok && strings.TrimSpace(ov.Harness) != "" {
		copyOv := ov
		copyOv.Harness = strings.TrimSpace(copyOv.Harness)
		copyOv.Model = b.normalizeRoutingSlotModel(copyOv.Harness, copyOv.Model)
		local = &copyOv
		effective = AgentRouteSlot{Harness: copyOv.Harness, Model: copyOv.Model}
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
		AvailableHarnesses: b.availableHarnesses(),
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
	model = b.normalizeRoutingSlotModel(harness, model)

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
	rawRepo = strings.TrimSpace(rawRepo)
	// Treat empty repo or legacy "workspace" sentinel as unselected estate-level intent (All Workspaces).
	// Never invent an arbitrary default repo or reject estate-level intent (#76 / #942).
	selectedRepo := rawRepo != "" && !strings.EqualFold(rawRepo, "workspace")
	var repoID, canonRoot string
	if selectedRepo {
		var status int
		var code, msg string
		repoID, canonRoot, status, code, msg = b.resolveAllowedRepo(rawRepo)
		if status != http.StatusOK {
			writeJSONError(w, status, code, msg)
			return
		}
	}

	var authorizedInventory []AuthorizedRepoSummary
	if b.opts.RepoResolver != nil {
		for _, target := range b.opts.RepoResolver.ListRepoRoots() {
			id := strings.TrimSpace(target.ID)
			if id == "" {
				id = filepath.Base(target.RepoRoot)
			}
			authorizedInventory = append(authorizedInventory, AuthorizedRepoSummary{
				ID:   id,
				Name: filepath.Base(target.RepoRoot),
			})
		}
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
	var pinnedCtx []map[string]any
	if rawPinned, ok := body["pinned_context"].([]any); ok {
		for _, v := range rawPinned {
			if m, ok := v.(map[string]any); ok && len(m) > 0 {
				pinnedCtx = append(pinnedCtx, m)
			}
		}
	}
	submittedCtx := spatialCtx
	if sc, ok := body["submitted_context"].(map[string]any); ok && len(sc) > 0 {
		submittedCtx = sc
	}
	scopeGranularity, _ := body["scope_granularity"].(string)
	scopeGranularity = strings.TrimSpace(strings.ToLower(scopeGranularity))
	switch scopeGranularity {
	case "estate", "org", "repo", "component", "line", "multi":
	default:
		if len(pinnedCtx) > 1 {
			scopeGranularity = "multi"
		} else if !selectedRepo {
			if spatialCtx != nil {
				if org, _ := spatialCtx["org"].(string); strings.TrimSpace(org) != "" {
					scopeGranularity = "org"
				}
			}
			if scopeGranularity == "" {
				scopeGranularity = "estate"
			}
		} else if spatialCtx != nil {
			if _, hasLine := spatialCtx["line"]; hasLine {
				scopeGranularity = "line"
			} else if _, hasComp := spatialCtx["component"]; hasComp {
				scopeGranularity = "component"
			} else {
				scopeGranularity = "repo"
			}
		} else {
			scopeGranularity = "repo"
		}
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
			effective.Model = b.normalizeRoutingSlotModel(effective.Harness, explicitModel)
		}
		routeSource = "explicit_request"
	}

	recentRefs := b.stashed.recentRefs(repoID, maxRecentLedgerItems)
	envelope := OrchestrationEnvelope{
		SchemaVersion:       orchestrationEnvelopeSchema,
		UserPrompt:          prompt,
		Source:              source,
		RepoID:              repoID,
		SelectedRepo:        selectedRepo,
		ScopeGranularity:    scopeGranularity,
		AuthorizedInventory: authorizedInventory,
		ThreadIndex:         threadIndex,
		ParentIntentID:      parentIntentID,
		TodoIDs:             todoIDs,
		TodoCardinality:     todoCardinality,
		SpatialContext:      spatialCtx,
		PinnedContext:       pinnedCtx,
		SubmittedContext:    submittedCtx,
		ActiveThreads:       activeThreads,
		OrchestratorPolicy:  snap.OrchestratorPolicy,
		EffectiveRoute:      effective,
		RouteSource:         routeSource,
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
	emptyInventory := !selectedRepo && b.opts.RepoResolver != nil && len(authorizedInventory) == 0
	pincherReady := b.opts.BundleManager != nil && !emptyInventory
	initState := "submitted"
	outcomeKind := "execution"
	initSummary := fmt.Sprintf("Submitted · awaiting orchestrator acknowledgment (%s)", routeLabel)
	if emptyInventory {
		initState = "offline"
		outcomeKind = "empty_inventory"
		initSummary = "No authorized repositories in inventory · Open or import a repository to enable execution"
	} else if !pincherReady {
		initState = "offline"
		outcomeKind = "disconnected"
		initSummary = fmt.Sprintf("Saved locally · Pincher offline (%s)", routeLabel)
	}
	item := StashedIntent{
		ID:               "intent_" + tok,
		RepoID:           repoID,
		SelectedRepo:     selectedRepo,
		ScopeGranularity: scopeGranularity,
		ThreadIndex:      threadIndex,
		ParentIntentID:   parentIntentID,
		TodoIDs:          todoIDs,
		TodoCardinality:  todoCardinality,
		SpatialContext:   spatialCtx,
		PinnedContext:    pinnedCtx,
		SubmittedContext: submittedCtx,
		Prompt:           prompt,
		Source:           source,
		EffectiveRoute:   effective,
		RouteSource:      routeSource,
		State:            initState,
		OutcomeKind:      outcomeKind,
		Summary:          initSummary,
		CreatedAt:        nowStr,
		UpdatedAt:        nowStr,
	}
	target, decapodCfg := b.upsertAmnionSession(canonRoot, item)
	item.PersistenceTarget = target
	item.DecapodConfigured = decapodCfg
	if target == "decapod_db" && !pincherReady && !emptyInventory {
		item.Summary = fmt.Sprintf("Saved in Decapod DB · Pincher offline (%s)", routeLabel)
		b.upsertAmnionSession(canonRoot, item)
	}
	b.stashed.add(item)

	// Forward asynchronously to bundled Pincher when available (both repo-scoped and estate-scoped!)
	// so the UI receives an honest "submitted" receipt and transitions to "ack" / "question" / "blocked" / "result"
	// only upon real orchestrator response.
	if pincherReady {
		go b.forwardEnvelopeToPincher(item.ID, canonRoot, envelope)
	}

	writeJSON(w, http.StatusAccepted, map[string]any{
		"status":               initState,
		"outcome_kind":         outcomeKind,
		"selected_repo":        selectedRepo,
		"scope_granularity":    scopeGranularity,
		"authorized_inventory": authorizedInventory,
		"intent":               item,
		"envelope":             envelope,
		"pincher_connected":    pincherReady,
		"persistence_target":   target,
		"decapod_configured":   decapodCfg,
	})
}

func redactPincherErrorText(raw string) string {
	s := strings.TrimSpace(raw)
	if s == "" {
		return ""
	}
	s = pemPrivateKeyBlockRe.ReplaceAllString(s, "[REDACTED]")
	s = pemPrivateKeyLineRe.ReplaceAllString(s, "[REDACTED]")
	s = scrubCLIErrorText(s)
	s = strings.Join(strings.Fields(s), " ")
	if utf8.RuneCountInString(s) > maxPincherErrorSummaryRunes {
		runes := []rune(s)
		s = strings.TrimSpace(string(runes[:maxPincherErrorSummaryRunes])) + "..."
	}
	return s
}

func extractPincherErrorReason(parsed map[string]any, rawBody []byte) string {
	var errCode, errMsg string
	if parsed != nil {
		if m, ok := parsed["message"].(string); ok {
			errMsg = strings.TrimSpace(m)
		}
		if errMsg == "" {
			for _, key := range []string{"detail", "reason", "error_message"} {
				if v, ok := parsed[key].(string); ok && strings.TrimSpace(v) != "" {
					errMsg = strings.TrimSpace(v)
					break
				}
			}
		}
		switch rawErr := parsed["error"].(type) {
		case string:
			errCode = strings.TrimSpace(rawErr)
		case map[string]any:
			if m, ok := rawErr["message"].(string); ok && strings.TrimSpace(m) != "" && errMsg == "" {
				errMsg = strings.TrimSpace(m)
			}
			if c, ok := rawErr["code"].(string); ok && strings.TrimSpace(c) != "" {
				errCode = strings.TrimSpace(c)
			}
		}
	}
	if errMsg != "" {
		return redactPincherErrorText(errMsg)
	}
	if errCode != "" {
		return redactPincherErrorText(errCode)
	}
	plain := strings.TrimSpace(string(rawBody))
	if plain != "" {
		low := strings.ToLower(plain)
		if !strings.HasPrefix(low, "<!doctype") && !strings.HasPrefix(low, "<html") {
			return redactPincherErrorText(plain)
		}
	}
	return ""
}

func (b *Bridge) forwardEnvelopeToPincher(intentID, canonRoot string, env OrchestrationEnvelope) {
	ctx, cancel := context.WithTimeout(context.Background(), b.opts.RequestTimeout)
	defer cancel()
	child, err := b.ensurePincherRunning(ctx)
	if err != nil {
		b.stashed.update(intentID, func(it *StashedIntent) {
			it.State = "offline"
			it.OutcomeKind = "disconnected"
			it.Summary = "Orchestrator runtime unavailable"
			b.upsertAmnionSession(canonRoot, *it)
		})
		return
	}
	payload := map[string]any{
		"repo":                   canonRoot,
		"selected_repo":          env.SelectedRepo,
		"scope_granularity":      env.ScopeGranularity,
		"authorized_inventory":   env.AuthorizedInventory,
		"prompt":                 env.UserPrompt,
		"orchestration_envelope": env,
	}
	raw, _ := json.Marshal(payload)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, child.baseURL+"/v1/intents", bytes.NewReader(raw))
	if err != nil {
		b.stashed.update(intentID, func(it *StashedIntent) {
			it.State = "failed"
			it.OutcomeKind = "disconnected"
			it.Summary = "Dispatch failed: invalid orchestrator request"
			b.upsertAmnionSession(canonRoot, *it)
		})
		return
	}
	req.Header.Set("Authorization", "Bearer "+child.bearerToken)
	req.Header.Set("Accept", "application/json")
	req.Header.Set("Content-Type", "application/json")
	resp, err := b.httpClient.Do(req)
	if err != nil {
		b.stashed.update(intentID, func(it *StashedIntent) {
			it.State = "failed"
			it.OutcomeKind = "disconnected"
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
		respState, _ := parsed["state"].(string)
		respOutcome, _ := parsed["outcome_kind"].(string)
		blockedFlag, _ := parsed["blocked"].(bool)
		var returnedTodos []string
		if rawTodos, ok := parsed["todo_ids"].([]any); ok {
			for _, v := range rawTodos {
				if s, ok := v.(string); ok && strings.TrimSpace(s) != "" {
					returnedTodos = append(returnedTodos, strings.TrimSpace(s))
				}
			}
		}
		var proofRefs []string
		if rawProofs, ok := parsed["proof_refs"].([]any); ok {
			for _, v := range rawProofs {
				if s, ok := v.(string); ok && strings.TrimSpace(s) != "" {
					proofRefs = append(proofRefs, strings.TrimSpace(s))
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
				if len(proofRefs) > 0 {
					it.ProofRefs = proofRefs
				}
				if strings.TrimSpace(respOutcome) != "" {
					it.OutcomeKind = strings.TrimSpace(respOutcome)
				}
				if strings.TrimSpace(question) != "" || respState == "question" {
					it.State = "question"
					it.OutcomeKind = "clarification"
					it.Question = strings.TrimSpace(question)
					if it.Question == "" {
						it.Question = strings.TrimSpace(summary)
					}
					it.Summary = "Needs your input"
				} else if blockedFlag || respState == "blocked" {
					it.State = "blocked"
					if it.OutcomeKind == "" || it.OutcomeKind == "execution" {
						it.OutcomeKind = "blocked"
					}
					if strings.TrimSpace(summary) != "" {
						it.Summary = strings.TrimSpace(summary)
					} else {
						it.Summary = "Blocked · governance or authorization required"
					}
				} else if strings.TrimSpace(summary) != "" && (respState == "result" || respState == "completed" || len(proofRefs) > 0 || respOutcome == "inquiry") {
					it.State = "result"
					it.Result = strings.TrimSpace(summary)
					it.Summary = strings.TrimSpace(summary)
				} else {
					it.State = "ack"
					if strings.TrimSpace(summary) != "" {
						it.Summary = strings.TrimSpace(summary)
					} else {
						it.Summary = fmt.Sprintf("Acknowledged by orchestrator (%s)", it.EffectiveRoute.Harness)
					}
				}
				b.upsertAmnionSession(canonRoot, *it)
			})
			return
		}
	}
	if resp.StatusCode >= 200 && resp.StatusCode < 300 {
		b.stashed.update(intentID, func(it *StashedIntent) {
			it.State = "ack"
			it.Summary = fmt.Sprintf("Acknowledged by orchestrator (%s)", it.EffectiveRoute.Harness)
			b.upsertAmnionSession(canonRoot, *it)
		})
		return
	}
	if resp.StatusCode == http.StatusUnauthorized || resp.StatusCode == http.StatusForbidden {
		authURL, _ := parsed["login_url"].(string)
		providerName, _ := parsed["provider"].(string)
		errCode, _ := parsed["error"].(string)
		errMsg, _ := parsed["message"].(string)
		redactedReason := extractPincherErrorReason(parsed, respBytes)
		if resp.StatusCode == http.StatusForbidden && strings.TrimSpace(authURL) == "" && strings.TrimSpace(providerName) == "" {
			b.stashed.update(intentID, func(it *StashedIntent) {
				it.State = "blocked"
				it.OutcomeKind = "denied"
				if cleanMsg := redactPincherErrorText(errMsg); cleanMsg != "" {
					it.Summary = cleanMsg
				} else if cleanCode := redactPincherErrorText(errCode); cleanCode != "" {
					it.Summary = fmt.Sprintf("Denied (%s)", cleanCode)
				} else if redactedReason != "" {
					it.Summary = redactedReason
				} else {
					it.Summary = "Access denied by governance policy"
				}
				b.upsertAmnionSession(canonRoot, *it)
			})
			return
		}
		if providerName == "" {
			providerName = env.EffectiveRoute.Harness
		}
		action := "api_key"
		if strings.TrimSpace(authURL) != "" {
			action = "login"
		}
		b.stashed.update(intentID, func(it *StashedIntent) {
			it.State = "question"
			it.OutcomeKind = "blocked"
			it.AuthAction = action
			it.AuthProvider = providerName
			it.AuthURL = strings.TrimSpace(authURL)
			if action == "login" {
				it.Question = fmt.Sprintf("Sign in to %s to continue this task.", providerName)
			} else {
				it.Question = fmt.Sprintf("Enter your %s API key to continue this task.", providerName)
			}
			if redactedReason != "" {
				it.Summary = fmt.Sprintf("Auth required: %s", redactedReason)
			} else {
				it.Summary = "Auth required"
			}
			b.upsertAmnionSession(canonRoot, *it)
		})
		return
	}
	if resp.StatusCode >= 400 {
		reason := extractPincherErrorReason(parsed, respBytes)
		b.stashed.update(intentID, func(it *StashedIntent) {
			it.State = "failed"
			if reason != "" {
				it.Summary = fmt.Sprintf("Dispatch failed (%d): %s", resp.StatusCode, reason)
			} else {
				it.Summary = fmt.Sprintf("Dispatch failed (%d)", resp.StatusCode)
			}
			b.upsertAmnionSession(canonRoot, *it)
		})
	}
}
