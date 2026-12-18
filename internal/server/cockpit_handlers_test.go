package server

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"github.com/DecapodLabs/darkmatter/internal/manifold"
	"github.com/DecapodLabs/darkmatter/internal/scene"
	"github.com/DecapodLabs/darkmatter/internal/snapshot"
)

type localGovCockpitProvider struct {
	repoRoot string
	snap     snapshot.Snapshot
}

func (p *localGovCockpitProvider) Mode() string                         { return "local_sqlite" }
func (p *localGovCockpitProvider) Watermark(ctx context.Context) string { return p.snap.Source.Watermark }
func (p *localGovCockpitProvider) ReadSnapshot(ctx context.Context) (snapshot.Snapshot, error) {
	return p.snap, nil
}
func (p *localGovCockpitProvider) ResolveRepoRoot(repoID string) (string, bool) {
	if !isDefaultRepository(repoID) {
		return "", false
	}
	return p.repoRoot, true
}
func (p *localGovCockpitProvider) ListRepoRoots() []manifold.AssemblyRepoTarget {
	return []manifold.AssemblyRepoTarget{{ID: "default", RepoRoot: p.repoRoot}}
}

func TestCockpitEndpointsReadOnlyVerbsHeadersAndValidation(t *testing.T) {
	h := NewHandler(Options{Provider: &FixtureProvider{}})

	endpoints := []string{"/api/v1/cockpit", "/api/scene/v1/cockpit"}
	for _, ep := range endpoints {

		req := httptest.NewRequest(http.MethodGet, "http://127.0.0.1:8080"+ep, nil)
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("GET %s expected 200, got %d (%s)", ep, rec.Code, rec.Body.String())
		}
		if cc := rec.Header().Get("Cache-Control"); cc != "no-store" {
			t.Fatalf("GET %s expected Cache-Control: no-store, got %q", ep, cc)
		}
		var ov snapshot.CockpitOverview
		if err := json.Unmarshal(rec.Body.Bytes(), &ov); err != nil {
			t.Fatalf("GET %s unmarshal error: %v", ep, err)
		}
		if ov.SchemaVersion != snapshot.CockpitOverviewSchemaVersion || !ov.ReadOnly {
			t.Fatalf("GET %s unexpected envelope: schema=%q read_only=%v", ep, ov.SchemaVersion, ov.ReadOnly)
		}

		headReq := httptest.NewRequest(http.MethodHead, "http://127.0.0.1:8080"+ep, nil)
		headRec := httptest.NewRecorder()
		h.ServeHTTP(headRec, headReq)
		if headRec.Code != http.StatusOK {
			t.Fatalf("HEAD %s expected 200, got %d", ep, headRec.Code)
		}
		if cc := headRec.Header().Get("Cache-Control"); cc != "no-store" {
			t.Fatalf("HEAD %s expected Cache-Control: no-store, got %q", ep, cc)
		}
		if headRec.Body.Len() != 0 {
			t.Fatalf("HEAD %s expected empty body, got %d bytes", ep, headRec.Body.Len())
		}

		for _, method := range []string{http.MethodPost, http.MethodPut, http.MethodPatch, http.MethodDelete} {
			mReq := httptest.NewRequest(method, "http://127.0.0.1:8080"+ep, nil)
			mRec := httptest.NewRecorder()
			h.ServeHTTP(mRec, mReq)
			if mRec.Code != http.StatusMethodNotAllowed {
				t.Fatalf("%s %s expected 405, got %d", method, ep, mRec.Code)
			}
			if allow := mRec.Header().Get("Allow"); allow != "GET, HEAD" {
				t.Fatalf("%s %s expected Allow: GET, HEAD, got %q", method, ep, allow)
			}
		}

		badReq := httptest.NewRequest(http.MethodGet, "http://127.0.0.1:8080"+ep+"?repo=bad/repo", nil)
		badRec := httptest.NewRecorder()
		h.ServeHTTP(badRec, badReq)
		if badRec.Code != http.StatusBadRequest {
			t.Fatalf("GET %s?repo=bad/repo expected 400, got %d", ep, badRec.Code)
		}

		missReq := httptest.NewRequest(http.MethodGet, "http://127.0.0.1:8080"+ep+"?repo=unknown-repo", nil)
		missRec := httptest.NewRecorder()
		h.ServeHTTP(missRec, missReq)
		if missRec.Code != http.StatusNotFound {
			t.Fatalf("GET %s?repo=unknown-repo expected 404, got %d", ep, missRec.Code)
		}
	}
}

func TestSnapshotAndSceneEndpointsAttachCockpitOverview(t *testing.T) {
	h := NewHandler(Options{Provider: &FixtureProvider{}})

	snapReq := httptest.NewRequest(http.MethodGet, "http://127.0.0.1:8080/api/v1/snapshot", nil)
	snapRec := httptest.NewRecorder()
	h.ServeHTTP(snapRec, snapReq)
	if snapRec.Code != http.StatusOK {
		t.Fatalf("GET /api/v1/snapshot expected 200, got %d", snapRec.Code)
	}
	var snap snapshot.Snapshot
	if err := json.Unmarshal(snapRec.Body.Bytes(), &snap); err != nil {
		t.Fatalf("unmarshal snapshot: %v", err)
	}
	if snap.CockpitOverview == nil || snap.CockpitOverview.SchemaVersion != snapshot.CockpitOverviewSchemaVersion {
		t.Fatalf("expected attached cockpit_overview on /api/v1/snapshot, got %+v", snap.CockpitOverview)
	}

	sceneReq := httptest.NewRequest(http.MethodGet, "http://127.0.0.1:8080/api/scene/v1", nil)
	sceneRec := httptest.NewRecorder()
	h.ServeHTTP(sceneRec, sceneReq)
	if sceneRec.Code != http.StatusOK {
		t.Fatalf("GET /api/scene/v1 expected 200, got %d", sceneRec.Code)
	}
	var sc scene.Scene
	if err := json.Unmarshal(sceneRec.Body.Bytes(), &sc); err != nil {
		t.Fatalf("unmarshal scene: %v", err)
	}
	if sc.CockpitOverview == nil || sc.CockpitOverview.SchemaVersion != snapshot.CockpitOverviewSchemaVersion {
		t.Fatalf("expected attached cockpit_overview on /api/scene/v1, got %+v", sc.CockpitOverview)
	}
}

func TestCockpitV1EnrichesWithLocalGovernanceVerdictReadOnly(t *testing.T) {
	tmp := t.TempDir()
	decapodDir := filepath.Join(tmp, ".decapod")
	if err := os.MkdirAll(decapodDir, 0o755); err != nil {
		t.Fatalf("mkdir .decapod: %v", err)
	}
	const headSHA = "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"
	const baseSHA = "1111111111111111111111111111111111111111"
	govJSON := `{
		"schema_version": "1.0.0",
		"change": {"base_commit": "` + baseSHA + `", "target_base": "origin/main"},
		"validation": {
			"candidate_sha": "` + headSHA + `",
			"tree_sha": "tree999",
			"base_sha": "` + baseSHA + `",
			"status": "failed",
			"receipt_id": "rcpt_fail_42"
		}
	}`
	if err := os.WriteFile(filepath.Join(decapodDir, "governance.json"), []byte(govJSON), 0o644); err != nil {
		t.Fatalf("write governance.json: %v", err)
	}

	snap := snapshot.Snapshot{
		SchemaVersion: snapshot.SchemaVersion,
		GeneratedAt:   "2026-12-11T06:00:00Z",
		Source: snapshot.Source{
			Mode:       "local_sqlite",
			Repository: "DecapodLabs/darkmatter",
			Branch:     "agent/antigravity-dm-3/cockpit",
			HeadSHA:    headSHA[:12],
			HeadCommit: headSHA,
			Freshness:  "live",
			Watermark:  "wm-77",
			ReadOnly:   true,
		},
		Tasks: []snapshot.Task{
			{ID: "t-1", Title: "Cockpit task", Status: "done", VerificationState: "verified"},
		},
		Proofs: []snapshot.Proof{
			{ID: "p-1", Kind: "task_verification", Status: "verified", CandidateSHA: headSHA, TargetRef: "t-1"},
		},
	}
	snap.RecomputeSummary(0)

	h := NewHandler(Options{Provider: &localGovCockpitProvider{repoRoot: tmp, snap: snap}})
	req := httptest.NewRequest(http.MethodGet, "http://127.0.0.1:8080/api/v1/cockpit", nil)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d (%s)", rec.Code, rec.Body.String())
	}

	var ov snapshot.CockpitOverview
	if err := json.Unmarshal(rec.Body.Bytes(), &ov); err != nil {
		t.Fatalf("unmarshal cockpit: %v", err)
	}
	if ov.PRReadiness.Verdict != "failed" || ov.PRReadiness.GovernedVerdictSource != "governance.json" || ov.PRReadiness.GovernedVerdictRaw != "failed" {
		t.Fatalf("expected governance.json failed verdict to override ready, got %+v", ov.PRReadiness)
	}
	if ov.PRReadiness.RecordedHead.ReceiptID != "rcpt_fail_42" || ov.PRReadiness.RecordedHead.BaseRef != "origin/main" || ov.PRReadiness.RecordedHead.BaseSHA != baseSHA {
		t.Fatalf("expected recorded head identity from governance.json, got %+v", ov.PRReadiness.RecordedHead)
	}
}
