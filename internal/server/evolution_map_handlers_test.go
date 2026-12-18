package server

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/DecapodLabs/darkmatter/internal/scene"
	"github.com/DecapodLabs/darkmatter/internal/snapshot"
)

func TestEvolutionMapEndpointsReadOnlyAndValidated(t *testing.T) {
	handler := NewHandler(Options{
		Provider: &FixtureProvider{},
		Version:  "test-v4",
	})

	endpoints := []string{"/api/v1/evolution-map", "/api/scene/v1/evolution-map"}

	for _, ep := range endpoints {
		for _, method := range []string{http.MethodPost, http.MethodPut, http.MethodPatch, http.MethodDelete} {
			req := httptest.NewRequest(method, "http://127.0.0.1:3000"+ep, nil)
			rec := httptest.NewRecorder()
			handler.ServeHTTP(rec, req)
			if rec.Code != http.StatusMethodNotAllowed {
				t.Fatalf("%s %s: expected 405, got %d", method, ep, rec.Code)
			}
			if got := rec.Header().Get("Allow"); got != "GET, HEAD" {
				t.Fatalf("%s %s: expected Allow: GET, HEAD, got %q", method, ep, got)
			}
			if got := rec.Header().Get("Cache-Control"); got != "no-store" {
				t.Fatalf("%s %s: expected Cache-Control: no-store, got %q", method, ep, got)
			}
		}
	}

	for _, ep := range endpoints {
		headReq := httptest.NewRequest(http.MethodHead, "http://127.0.0.1:3000"+ep, nil)
		headRec := httptest.NewRecorder()
		handler.ServeHTTP(headRec, headReq)
		if headRec.Code != http.StatusOK {
			t.Fatalf("HEAD %s: expected 200, got %d", ep, headRec.Code)
		}
		if headRec.Header().Get("Cache-Control") != "no-store" {
			t.Fatalf("HEAD %s: missing Cache-Control: no-store", ep)
		}
		if headRec.Body.Len() != 0 {
			t.Fatalf("HEAD %s: expected empty body, got %d bytes", ep, headRec.Body.Len())
		}

		getReq := httptest.NewRequest(http.MethodGet, "http://127.0.0.1:3000"+ep, nil)
		getRec := httptest.NewRecorder()
		handler.ServeHTTP(getRec, getReq)
		if getRec.Code != http.StatusOK {
			t.Fatalf("GET %s: expected 200, got %d (%s)", ep, getRec.Code, getRec.Body.String())
		}
		if getRec.Header().Get("Cache-Control") != "no-store" {
			t.Fatalf("GET %s: missing Cache-Control: no-store", ep)
		}

		var em snapshot.EvolutionMapProjection
		if err := json.Unmarshal(getRec.Body.Bytes(), &em); err != nil {
			t.Fatalf("GET %s: invalid JSON: %v", ep, err)
		}
		if err := snapshot.ValidateEvolutionMap(&em); err != nil {
			t.Fatalf("GET %s: invalid evolution map invariants: %v", ep, err)
		}
		if len(em.Capsules) == 0 || len(em.Nodes) == 0 {
			t.Fatalf("GET %s: expected non-empty capsules and nodes, got capsules=%d nodes=%d",
				ep, len(em.Capsules), len(em.Nodes))
		}

		capID := em.Capsules[0].ID
		nodeID := em.Nodes[0].ID

		capReq := httptest.NewRequest(http.MethodGet, "http://127.0.0.1:3000"+ep+"?capsule="+capID+"&relation_kind=requirement,evidence", nil)
		capRec := httptest.NewRecorder()
		handler.ServeHTTP(capRec, capReq)
		if capRec.Code != http.StatusOK {
			t.Fatalf("GET %s with capsule filter: expected 200, got %d (%s)", ep, capRec.Code, capRec.Body.String())
		}
		var filtered snapshot.EvolutionMapProjection
		if err := json.Unmarshal(capRec.Body.Bytes(), &filtered); err != nil {
			t.Fatalf("GET %s filtered JSON decode failed: %v", ep, err)
		}
		if filtered.Filter == nil || !filtered.Filter.Applied || filtered.Filter.CapsuleID != capID {
			t.Fatalf("GET %s: expected filter metadata applied, got %+v", ep, filtered.Filter)
		}
		if len(filtered.Capsules) != 1 || filtered.Capsules[0].ID != capID {
			t.Fatalf("GET %s: expected single capsule %s, got %d", ep, capID, len(filtered.Capsules))
		}

		focusReq := httptest.NewRequest(http.MethodGet, "http://127.0.0.1:3000"+ep+"?focus="+nodeID, nil)
		focusRec := httptest.NewRecorder()
		handler.ServeHTTP(focusRec, focusReq)
		if focusRec.Code != http.StatusOK {
			t.Fatalf("GET %s with focus filter: expected 200, got %d (%s)", ep, focusRec.Code, focusRec.Body.String())
		}

		badCases := []struct {
			query  string
			status int
		}{
			{"?repo=bad/repo", http.StatusBadRequest},
			{"?repo=unknown-repo", http.StatusNotFound},
			{"?relation_kind=speculative", http.StatusBadRequest},
			{"?relation_kind=architecture,", http.StatusBadRequest},
			{"?capsule=capsule:nonexistent", http.StatusNotFound},
			{"?focus=node:nonexistent", http.StatusNotFound},
			{"?capsule=bad%00id", http.StatusBadRequest},
			{"?focus=bad%0aid", http.StatusBadRequest},
		}
		for _, tc := range badCases {
			bReq := httptest.NewRequest(http.MethodGet, "http://127.0.0.1:3000"+ep+tc.query, nil)
			bRec := httptest.NewRecorder()
			handler.ServeHTTP(bRec, bReq)
			if bRec.Code != tc.status {
				t.Fatalf("GET %s%s: expected %d, got %d (%s)", ep, tc.query, tc.status, bRec.Code, bRec.Body.String())
			}
			if bRec.Header().Get("Cache-Control") != "no-store" {
				t.Fatalf("GET %s%s: missing Cache-Control: no-store on error", ep, tc.query)
			}
		}
	}
}

func TestSnapshotAndSceneAttachEvolutionMap(t *testing.T) {
	handler := NewHandler(Options{
		Provider: &FixtureProvider{},
		Version:  "test-v4",
	})

	snapReq := httptest.NewRequest(http.MethodGet, "http://127.0.0.1:3000/api/v1/snapshot", nil)
	snapRec := httptest.NewRecorder()
	handler.ServeHTTP(snapRec, snapReq)
	if snapRec.Code != http.StatusOK {
		t.Fatalf("GET /api/v1/snapshot: expected 200, got %d", snapRec.Code)
	}
	var snap snapshot.Snapshot
	if err := json.Unmarshal(snapRec.Body.Bytes(), &snap); err != nil {
		t.Fatalf("snapshot decode error: %v", err)
	}
	if snap.EvolutionMap == nil || snap.EvolutionMap.SchemaVersion != snapshot.EvolutionMapSchema {
		t.Fatalf("expected snapshot.evolution_map attached, got %+v", snap.EvolutionMap)
	}
	if err := snapshot.ValidateEvolutionMap(snap.EvolutionMap); err != nil {
		t.Fatalf("snapshot.evolution_map failed validation: %v", err)
	}

	sceneReq := httptest.NewRequest(http.MethodGet, "http://127.0.0.1:3000/api/scene/v1", nil)
	sceneRec := httptest.NewRecorder()
	handler.ServeHTTP(sceneRec, sceneReq)
	if sceneRec.Code != http.StatusOK {
		t.Fatalf("GET /api/scene/v1: expected 200, got %d", sceneRec.Code)
	}
	var sc scene.Scene
	if err := json.Unmarshal(sceneRec.Body.Bytes(), &sc); err != nil {
		t.Fatalf("scene decode error: %v", err)
	}
	if sc.EvolutionMap == nil || sc.EvolutionMap.SchemaVersion != snapshot.EvolutionMapSchema {
		t.Fatalf("expected scene.evolution_map attached, got %+v", sc.EvolutionMap)
	}
	if err := snapshot.ValidateEvolutionMap(sc.EvolutionMap); err != nil {
		t.Fatalf("scene.evolution_map failed validation: %v", err)
	}
}
