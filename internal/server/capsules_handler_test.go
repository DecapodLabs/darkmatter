package server

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/DecapodLabs/darkmatter/internal/scene"
	"github.com/DecapodLabs/darkmatter/internal/snapshot"
)

func TestReadOnlyCapsulesSnapshotAndSceneContractEndpoints(t *testing.T) {
	handler := NewHandler(Options{
		Provider: &FixtureProvider{},
		Version:  "test-dm-15",
	})

	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "http://127.0.0.1:4177/api/v1/capsules", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("GET /api/v1/capsules status=%d, want 200 (body=%s)", rec.Code, rec.Body.String())
	}
	if got := rec.Header().Get("Cache-Control"); got != "no-store" {
		t.Fatalf("Cache-Control=%q, want no-store", got)
	}
	var proj snapshot.EvolutionCapsuleProjection
	if err := json.Unmarshal(rec.Body.Bytes(), &proj); err != nil {
		t.Fatalf("decode /api/v1/capsules: %v", err)
	}
	if proj.SchemaVersion != snapshot.EvolutionCapsuleSchema || proj.ContractVersion != snapshot.EvolutionCapsuleContractSchema {
		t.Fatalf("unexpected schema/contract versions: %q / %q", proj.SchemaVersion, proj.ContractVersion)
	}
	if len(proj.Items) == 0 {
		t.Fatal("expected fixture capsules to be non-empty")
	}
	for _, item := range proj.Items {
		if item.Contract == nil {
			t.Fatalf("capsule %s missing contract", item.ID)
		}
		if errs := snapshot.ValidateCapsuleLabelTraces(*item.Contract); len(errs) > 0 {
			t.Fatalf("capsule %s label trace errors: %s", item.ID, strings.Join(errs, "; "))
		}
	}

	headRec := httptest.NewRecorder()
	handler.ServeHTTP(headRec, httptest.NewRequest(http.MethodHead, "http://127.0.0.1:4177/api/v1/capsules", nil))
	if headRec.Code != http.StatusOK {
		t.Fatalf("HEAD /api/v1/capsules status=%d, want 200", headRec.Code)
	}
	if ct := headRec.Header().Get("Content-Type"); !strings.HasPrefix(ct, "application/json") {
		t.Fatalf("HEAD /api/v1/capsules Content-Type=%q, want application/json*", ct)
	}
	if cc := headRec.Header().Get("Cache-Control"); cc != "no-store" {
		t.Fatalf("HEAD /api/v1/capsules Cache-Control=%q, want no-store", cc)
	}

	for _, path := range []string{"/api/v1/capsules", "/api/v1/snapshot", "/api/scene/v1"} {
		for _, method := range []string{http.MethodPost, http.MethodPut, http.MethodPatch, http.MethodDelete} {
			mRec := httptest.NewRecorder()
			handler.ServeHTTP(mRec, httptest.NewRequest(method, "http://127.0.0.1:4177"+path, strings.NewReader("{}")))
			if mRec.Code != http.StatusMethodNotAllowed {
				t.Fatalf("%s %s status=%d, want 405", method, path, mRec.Code)
			}
			if allow := mRec.Header().Get("Allow"); allow != "GET, HEAD" {
				t.Fatalf("%s %s Allow=%q, want GET, HEAD", method, path, allow)
			}
		}
	}

	badRec := httptest.NewRecorder()
	handler.ServeHTTP(badRec, httptest.NewRequest(http.MethodGet, "http://127.0.0.1:4177/api/v1/capsules?repo=../../etc/passwd", nil))
	if badRec.Code != http.StatusBadRequest {
		t.Fatalf("invalid repo status=%d, want 400", badRec.Code)
	}

	snapRec := httptest.NewRecorder()
	handler.ServeHTTP(snapRec, httptest.NewRequest(http.MethodGet, "http://127.0.0.1:4177/api/v1/snapshot", nil))
	if snapRec.Code != http.StatusOK {
		t.Fatalf("GET /api/v1/snapshot status=%d, want 200", snapRec.Code)
	}
	var snap snapshot.Snapshot
	if err := json.Unmarshal(snapRec.Body.Bytes(), &snap); err != nil {
		t.Fatalf("decode /api/v1/snapshot: %v", err)
	}
	if snap.Capsules == nil || snap.Capsules.ContractVersion != snapshot.EvolutionCapsuleContractSchema {
		t.Fatalf("snapshot missing capsule contract_version: %+v", snap.Capsules)
	}

	sceneRec := httptest.NewRecorder()
	handler.ServeHTTP(sceneRec, httptest.NewRequest(http.MethodGet, "http://127.0.0.1:4177/api/scene/v1", nil))
	if sceneRec.Code != http.StatusOK {
		t.Fatalf("GET /api/scene/v1 status=%d, want 200", sceneRec.Code)
	}
	var sc scene.Scene
	if err := json.Unmarshal(sceneRec.Body.Bytes(), &sc); err != nil {
		t.Fatalf("decode /api/scene/v1: %v", err)
	}
	if sc.EvolutionCapsules == nil || sc.EvolutionCapsules.ContractVersion != snapshot.EvolutionCapsuleContractSchema {
		t.Fatalf("scene missing capsule contract_version: %+v", sc.EvolutionCapsules)
	}
	for _, item := range sc.EvolutionCapsules.Items {
		if item.Contract == nil {
			t.Fatalf("scene capsule %s missing contract", item.ID)
		}
		if errs := snapshot.ValidateCapsuleLabelTraces(*item.Contract); len(errs) > 0 {
			t.Fatalf("scene capsule %s label trace errors: %s", item.ID, strings.Join(errs, "; "))
		}
	}
}
