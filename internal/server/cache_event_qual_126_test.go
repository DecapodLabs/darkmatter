package server

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"runtime"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/DecapodLabs/darkmatter/internal/scene"
	"github.com/DecapodLabs/darkmatter/internal/sqliteadapter"
)

func TestServerCacheLRUWireCapAndOutageFallback126(t *testing.T) {
	sc := newSceneObservationCache(2, false)
	mkScene := func(id string) scene.Scene {
		return scene.Scene{
			SchemaVersion: scene.SceneSchemaVersion,
			Source: scene.ObservationSource{
				Coverage:   scene.CoverageObserved,
				SnapshotID: "snap-" + id,
			},
		}
	}

	// Deterministic LRU: insert k1, k2; touch k1 so k2 becomes LRU; insert k3 -> k2 evicted, k1 preserved!
	sc.put("k1", mkScene("1"))
	sc.put("k2", mkScene("2"))
	if _, ok := sc.get("k1"); !ok {
		t.Fatal("expected k1 hit")
	}
	sc.put("k3", mkScene("3"))
	if _, ok := sc.get("k2"); ok {
		t.Fatal("expected LRU entry k2 to be evicted before recently accessed k1")
	}
	if _, ok := sc.get("k1"); !ok {
		t.Fatal("expected recently accessed k1 to remain cached")
	}

	// Wire byte cap enforcement
	sc.maxWireBytes = 1024
	sc.putWire("w1", sceneWireBytes{rawJSON: bytes.Repeat([]byte("a"), 600)})
	sc.putWire("w2", sceneWireBytes{rawJSON: bytes.Repeat([]byte("b"), 600)})
	stats := sc.Stats()
	if stats.WireBytes > stats.MaxWireBytes || stats.WireEvictions == 0 {
		t.Fatalf("expected wire byte cap eviction, got %+v", stats)
	}
	if stats.EvictionPolicy != "lru" || stats.CacheIsAuthoritative || stats.CacheOutageBlocksCorrectness {
		t.Fatalf("invalid SceneCacheStats contract: %+v", stats)
	}

	// Disabling cache degrades cleanly to misses
	sc.SetEnabled(false)
	if _, ok := sc.get("k1"); ok {
		t.Fatal("disabled scene cache must miss")
	}
	if _, ok := sc.getWire("w2"); ok {
		t.Fatal("disabled wire cache must miss")
	}

	// Governance trajectory cache LRU + non-authority invariants
	gt := newGovTrajectoryObservationCache(2)
	gt.put("g1", scene.GovernanceTrajectoryResponse{SchemaVersion: "v1"})
	gt.put("g2", scene.GovernanceTrajectoryResponse{SchemaVersion: "v2"})
	if _, ok := gt.get("g1"); !ok {
		t.Fatal("expected g1 hit")
	}
	gt.put("g3", scene.GovernanceTrajectoryResponse{SchemaVersion: "v3"})
	if _, ok := gt.get("g2"); ok {
		t.Fatal("expected LRU entry g2 evicted")
	}
	gtStats := gt.Stats()
	if gtStats.EvictionPolicy != "lru" || gtStats.CacheIsAuthoritative || gtStats.CacheOutageBlocksCorrectness || gtStats.Evictions != 1 {
		t.Fatalf("invalid GovTrajectoryCacheStats contract: %+v", gtStats)
	}
}

func TestServerResourcesAuthorityInvariantsColdRecomputeAndSSEResync126(t *testing.T) {
	root, cleanup := initTestGitDecapodRepo(t, "repo-cache-qual-126")
	defer cleanup()

	prov := &SQLiteProvider{Reader: sqliteadapter.New(root)}
	shutdownCh := make(chan struct{})
	defer close(shutdownCh)

	handler := NewHandler(Options{
		Provider:        prov,
		SSEPollInterval: 30 * time.Second,
		ShutdownCh:      shutdownCh,
		Version:         "5.4.0-cache-qual-126",
	})
	srv := httptest.NewServer(handler)
	defer srv.Close()

	// Mint local workstation session token
	sessResp, err := http.Post(srv.URL+"/api/v1/workstation/session", "application/json", nil)
	if err != nil {
		t.Fatal(err)
	}
	var sessBody struct {
		Token string `json:"token"`
	}
	_ = json.NewDecoder(sessResp.Body).Decode(&sessBody)
	sessResp.Body.Close()

	// 1. Read authoritative /api/scene/v1 (cold -> populates scene cache)
	readSceneBody := func() []byte {
		t.Helper()
		resp, err := http.Get(srv.URL + "/api/scene/v1")
		if err != nil {
			t.Fatalf("GET /api/scene/v1: %v", err)
		}
		defer resp.Body.Close()
		if resp.StatusCode != http.StatusOK {
			t.Fatalf("expected 200, got %d", resp.StatusCode)
		}
		raw, err := io.ReadAll(resp.Body)
		if err != nil {
			t.Fatalf("read scene body: %v", err)
		}
		return raw
	}
	sceneBeforeFlush := readSceneBody()

	// 2. Verify /api/v1/workstation/resources exposes explicit #126 non-authority contracts
	resReq, _ := http.NewRequest(http.MethodGet, srv.URL+"/api/v1/workstation/resources", nil)
	resReq.Header.Set(WorkstationTokenHeader, sessBody.Token)
	resResp, err := http.DefaultClient.Do(resReq)
	if err != nil {
		t.Fatal(err)
	}
	var resBody map[string]any
	_ = json.NewDecoder(resResp.Body).Decode(&resBody)
	resResp.Body.Close()
	if resResp.StatusCode != http.StatusOK {
		t.Fatalf("GET resources status=%d", resResp.StatusCode)
	}
	caches := resBody["caches"].(map[string]any)
	if caches["cache_is_authoritative"] != false || caches["cache_outage_blocks_correctness"] != false || caches["no_duplicated_governance_store"] != true {
		t.Fatalf("missing or wrong caches non-authority flags: %+v", caches)
	}
	hotCache := caches["hot_cache"].(map[string]any)
	if hotCache["cache_is_authoritative"] != false || hotCache["cache_outage_blocks_correctness"] != false {
		t.Fatalf("wrong hot_cache authority invariants: %+v", hotCache)
	}
	sceneCache := caches["scene_cache"].(map[string]any)
	if sceneCache["eviction_policy"] != "lru" || sceneCache["cache_is_authoritative"] != false || sceneCache["cache_outage_blocks_correctness"] != false {
		t.Fatalf("wrong scene_cache invariants: %+v", sceneCache)
	}
	subs := resBody["subscriptions"].(map[string]any)
	evBus := subs["event_bus"].(map[string]any)
	if evBus["events_are_authoritative"] != false || evBus["delivery_guaranteed"] != false || evBus["outage_blocks_correctness"] != false {
		t.Fatalf("wrong event_bus invariants: %+v", evBus)
	}

	// 3. Explicit cache flush (POST /api/v1/workstation/resources) -> cold recompute matches authoritative scene identically
	reclaimReq, _ := http.NewRequest(http.MethodPost, srv.URL+"/api/v1/workstation/resources", nil)
	reclaimReq.Header.Set(WorkstationTokenHeader, sessBody.Token)
	reclaimResp, err := http.DefaultClient.Do(reclaimReq)
	if err != nil {
		t.Fatal(err)
	}
	var reclaimBody map[string]any
	_ = json.NewDecoder(reclaimResp.Body).Decode(&reclaimBody)
	reclaimResp.Body.Close()
	if reclaimResp.StatusCode != http.StatusOK {
		t.Fatalf("POST resources status=%d", reclaimResp.StatusCode)
	}
	if _, hasKey := reclaimBody["reclaim_report"].(map[string]any)["event_bus_retained_freed"]; !hasKey {
		t.Fatalf("expected event_bus_retained_freed in reclaim_report: %+v", reclaimBody["reclaim_report"])
	}
	sceneAfterFlush := readSceneBody()
	normalizeScene := func(raw []byte) []byte {
		t.Helper()
		var doc map[string]any
		if err := json.Unmarshal(raw, &doc); err != nil {
			t.Fatalf("unmarshal scene map: %v", err)
		}
		isRFC3339 := func(s string) bool {
			if s == "" {
				return false
			}
			_, err := time.Parse(time.RFC3339, s)
			return err == nil
		}
		var stripObservationClock func(v any) any
		stripObservationClock = func(v any) any {
			switch x := v.(type) {
			case map[string]any:
				for k, val := range x {
					if s, ok := val.(string); ok && (k == "generated_at" || k == "observed_at" || k == "snapshot_age_basis") && isRFC3339(s) {
						x[k] = ""
					} else {
						x[k] = stripObservationClock(val)
					}
				}
				return x
			case []any:
				for i, item := range x {
					x[i] = stripObservationClock(item)
				}
				return x
			case string:
				if idx := strings.Index(x, "observed_at="); idx >= 0 {
					rest := x[idx+len("observed_at="):]
					end := strings.IndexAny(rest, " ,;\"'")
					ts := rest
					if end >= 0 {
						ts = rest[:end]
					}
					if isRFC3339(ts) {
						return strings.ReplaceAll(x, "observed_at="+ts, "observed_at=<obs>")
					}
				}
				return x
			default:
				return v
			}
		}
		norm, err := json.Marshal(stripObservationClock(doc))
		if err != nil {
			t.Fatalf("marshal normalized scene: %v", err)
		}
		return norm
	}
	beforeNorm := normalizeScene(sceneBeforeFlush)
	afterNorm := normalizeScene(sceneAfterFlush)
	if !bytes.Equal(beforeNorm, afterNorm) {
		minLen := len(beforeNorm)
		if len(afterNorm) < minLen {
			minLen = len(afterNorm)
		}
		diffIdx := minLen
		for i := 0; i < minLen; i++ {
			if beforeNorm[i] != afterNorm[i] {
				diffIdx = i
				break
			}
		}
		lo := diffIdx - 80
		if lo < 0 {
			lo = 0
		}
		hiB := diffIdx + 120
		if hiB > len(beforeNorm) {
			hiB = len(beforeNorm)
		}
		hiA := diffIdx + 120
		if hiA > len(afterNorm) {
			hiA = len(afterNorm)
		}
		t.Fatalf("cold recompute after full cache flush must equal pre-flush authoritative scene semantically (diff at %d):\nBEFORE: %s\nAFTER:  %s", diffIdx, string(beforeNorm[lo:hiB]), string(afterNorm[lo:hiA]))
	}

	// 4. SSE superseded cursor (simulating cold restart / lost pubsub events) emits explicit cursor_reset resync_required=true
	sseCtx, sseCancel := context.WithCancel(context.Background())
	sseReq, _ := http.NewRequestWithContext(sseCtx, http.MethodGet, srv.URL+"/api/v1/events", nil)
	sseReq.Header.Set("Last-Event-ID", strings.Repeat("a", 64)) // stale cursor from prior process epoch
	sseResp, err := http.DefaultClient.Do(sseReq)
	if err != nil {
		t.Fatal(err)
	}
	scanner := bufio.NewScanner(sseResp.Body)
	sawCursorReset := false
	sawResyncRequired := false
	readCh := make(chan struct{})
	go func() {
		defer close(readCh)
		for scanner.Scan() {
			line := scanner.Text()
			if line == "event: cursor_reset" {
				sawCursorReset = true
			}
			if strings.HasPrefix(line, "data: ") && strings.Contains(line, `"resync_required":true`) {
				sawResyncRequired = true
			}
			if sawCursorReset && sawResyncRequired {
				return
			}
		}
	}()
	select {
	case <-readCh:
	case <-time.After(3 * time.Second):
		sseCancel()
		sseResp.Body.Close()
		t.Fatalf("timed out waiting for cursor_reset on stale Last-Event-ID (sawReset=%v sawResync=%v)", sawCursorReset, sawResyncRequired)
	}
	sseCancel()
	sseResp.Body.Close()

	// 5. Multi-subscriber WatermarkNotifier burst converges all subscribers without deadlock or goroutine leak
	runtime.GC()
	time.Sleep(30 * time.Millisecond)
	baseGoroutines := runtime.NumGoroutine()

	const subCount = 6
	var subWG sync.WaitGroup
	converged := make(chan string, subCount)
	ready := make(chan struct{}, subCount)
	cancels := make([]context.CancelFunc, subCount)

	for i := 0; i < subCount; i++ {
		cCtx, cancel := context.WithCancel(context.Background())
		cancels[i] = cancel
		subWG.Add(1)
		go func() {
			defer subWG.Done()
			req, _ := http.NewRequestWithContext(cCtx, http.MethodGet, srv.URL+"/api/v1/events", nil)
			resp, err := http.DefaultClient.Do(req)
			if err != nil {
				return
			}
			defer resp.Body.Close()
			sc := bufio.NewScanner(resp.Body)
			signaled := false
			for sc.Scan() {
				line := sc.Text()
				if !signaled && line == "event: connected" {
					signaled = true
					ready <- struct{}{}
				}
				if strings.HasPrefix(line, "data: ") && strings.Contains(line, ":m5") {
					var payload struct {
						Watermark string `json:"watermark"`
					}
					if json.Unmarshal([]byte(strings.TrimPrefix(line, "data: ")), &payload) == nil && strings.HasSuffix(payload.Watermark, ":m5") {
						converged <- payload.Watermark
						return
					}
				}
			}
		}()
	}
	for i := 0; i < subCount; i++ {
		select {
		case <-ready:
		case <-time.After(3 * time.Second):
			t.Fatalf("subscriber %d failed to connect", i)
		}
	}
	// Burst 5 watermark bumps rapidly; subscribers may coalesce intermediate wakes and MUST converge to :m5!
	for i := 0; i < 5; i++ {
		prov.BumpWatermark("default")
	}
	var firstWM string
	for i := 0; i < subCount; i++ {
		select {
		case wm := <-converged:
			if firstWM == "" {
				firstWM = wm
			} else if wm != firstWM {
				t.Fatalf("subscriber watermark divergence: %q vs %q", wm, firstWM)
			}
		case <-time.After(3 * time.Second):
			t.Fatalf("timed out waiting for subscriber %d to converge to :m5", i)
		}
	}
	for _, cancel := range cancels {
		cancel()
	}
	subWG.Wait()
	time.Sleep(80 * time.Millisecond)
	runtime.GC()
	if delta := runtime.NumGoroutine() - baseGoroutines; delta > 4 {
		t.Fatalf("SSE multi-subscriber goroutine leak: base=%d delta=%d", baseGoroutines, delta)
	}
}
