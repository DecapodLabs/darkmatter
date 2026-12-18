package server

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"slices"
	"testing"

	"github.com/DecapodLabs/darkmatter/internal/scene"
	"github.com/DecapodLabs/darkmatter/internal/snapshot"
)

type staticSnapshotProvider struct {
	snap snapshot.Snapshot
}

func (p *staticSnapshotProvider) Mode() string                         { return "local_sqlite" }
func (p *staticSnapshotProvider) Watermark(ctx context.Context) string { return p.snap.Source.Watermark }
func (p *staticSnapshotProvider) ReadSnapshot(ctx context.Context) (snapshot.Snapshot, error) {
	return p.snap, nil
}

func TestIntentCoverageEndpoints_ReadOnlyVerbsHeadersAndValidation(t *testing.T) {
	handler := NewHandler(Options{Provider: &FixtureProvider{}})

	for _, path := range []string{"/api/v1/intent-coverage", "/api/scene/v1/intent-coverage"} {

		for _, method := range []string{http.MethodPost, http.MethodPut, http.MethodPatch, http.MethodDelete} {
			req := httptest.NewRequest(method, path, nil)
			req.Host = "127.0.0.1:7777"
			rec := httptest.NewRecorder()
			handler.ServeHTTP(rec, req)
			if rec.Code != http.StatusMethodNotAllowed {
				t.Fatalf("%s %s expected 405, got %d", method, path, rec.Code)
			}
			if allow := rec.Header().Get("Allow"); allow != "GET, HEAD" {
				t.Fatalf("%s %s expected Allow: GET, HEAD, got %q", method, path, allow)
			}
		}

		headReq := httptest.NewRequest(http.MethodHead, path, nil)
		headReq.Host = "127.0.0.1:7777"
		headRec := httptest.NewRecorder()
		handler.ServeHTTP(headRec, headReq)
		if headRec.Code != http.StatusOK {
			t.Fatalf("HEAD %s expected 200, got %d", path, headRec.Code)
		}
		if cc := headRec.Header().Get("Cache-Control"); cc != "no-store" {
			t.Fatalf("HEAD %s expected Cache-Control: no-store, got %q", path, cc)
		}
		if headRec.Body.Len() != 0 {
			t.Fatalf("HEAD %s expected empty body, got %d bytes", path, headRec.Body.Len())
		}

		getReq := httptest.NewRequest(http.MethodGet, path, nil)
		getReq.Host = "127.0.0.1:7777"
		getRec := httptest.NewRecorder()
		handler.ServeHTTP(getRec, getReq)
		if getRec.Code != http.StatusOK {
			t.Fatalf("GET %s expected 200, got %d (%s)", path, getRec.Code, getRec.Body.String())
		}
		if cc := getRec.Header().Get("Cache-Control"); cc != "no-store" {
			t.Fatalf("GET %s expected Cache-Control: no-store, got %q", path, cc)
		}
		var cov snapshot.IntentCoverageProjection
		if err := json.Unmarshal(getRec.Body.Bytes(), &cov); err != nil {
			t.Fatalf("GET %s invalid JSON: %v", path, err)
		}
		if cov.SchemaVersion != snapshot.IntentCoverageSchema || !cov.ReadOnly {
			t.Fatalf("GET %s unexpected schema/read_only: %q / %v", path, cov.SchemaVersion, cov.ReadOnly)
		}
		if cov.Summary.UsesFileCounts {
			t.Fatalf("GET %s UsesFileCounts must strictly be false", path)
		}

		for _, badQuery := range []string{
			"?state=bogus_state",
			"?max_rows=0",
			"?max_rows=9999",
			"?max_rows=notanint",
			"?obligation=bad..ref",
			"?repo=bad/repo!id",
		} {
			badReq := httptest.NewRequest(http.MethodGet, path+badQuery, nil)
			badReq.Host = "127.0.0.1:7777"
			badRec := httptest.NewRecorder()
			handler.ServeHTTP(badRec, badReq)
			if badRec.Code != http.StatusBadRequest {
				t.Fatalf("GET %s%s expected 400, got %d (%s)", path, badQuery, badRec.Code, badRec.Body.String())
			}
		}
	}
}

func TestIntentCoverageEndpoints_AttachedToSnapshotAndSceneAndCompressionSurvival(t *testing.T) {
	head := "eeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeee"
	reqC1 := []string{"c1"}
	reqC2 := []string{"c2"}
	reqMissing := []string{"c_missing"}
	snap := snapshot.Snapshot{
		SchemaVersion: snapshot.SchemaVersion,
		GeneratedAt:   "2026-12-11T00:00:00Z",
		Source: snapshot.Source{
			Mode:       "local_sqlite",
			Repository: "DecapodLabs/darkmatter",
			HeadSHA:    head[:12],
			HeadCommit: head,
			Freshness:  "live",
			Watermark:  "seq:20",
			ReadOnly:   true,
		},
		Tasks: []snapshot.Task{
			{ID: "t1", Status: "done", VerificationState: "verified", IntentAnchor: "intent:1"},
			{ID: "t2", Status: "done", VerificationState: "verified", IntentAnchor: "intent:2"},
		},
		Proofs: []snapshot.Proof{
			{ID: "claim:c1", Kind: "claim"},
			{ID: "p1", Kind: "proof_event", Status: "verified", CandidateSHA: head, CandidateApplicability: "current_verified", TargetRef: "c1"},
			{ID: "claim:c2", Kind: "claim"},
			{ID: "p2", Kind: "proof_event", Status: "verified", CandidateSHA: head, CandidateApplicability: "current_verified", TargetRef: "c2"},
		},
		Knowledge: []snapshot.KnowledgeItem{
			{ID: "obl_1", Kind: "obligation", Title: "Proven 1", Provenance: "intent:1", Status: "met", RequiredProofs: &reqC1},
			{ID: "obl_2", Kind: "obligation", Title: "Proven 2", Provenance: "intent:2", Status: "met", RequiredProofs: &reqC2},
			{ID: "obl_missing", Kind: "obligation", Title: "Unimplemented requirement", Provenance: "intent:missing", Status: "open", RequiredProofs: &reqMissing},
		},
	}
	snap.RecomputeSummary(0)

	handler := NewHandler(Options{Provider: &staticSnapshotProvider{snap: snap}})

	snapReq := httptest.NewRequest(http.MethodGet, "/api/v1/snapshot", nil)
	snapReq.Host = "127.0.0.1:7777"
	snapRec := httptest.NewRecorder()
	handler.ServeHTTP(snapRec, snapReq)
	if snapRec.Code != http.StatusOK {
		t.Fatalf("GET /api/v1/snapshot expected 200, got %d", snapRec.Code)
	}
	var gotSnap snapshot.Snapshot
	if err := json.Unmarshal(snapRec.Body.Bytes(), &gotSnap); err != nil {
		t.Fatalf("unmarshal snapshot: %v", err)
	}
	if gotSnap.IntentCoverage == nil || gotSnap.IntentCoverage.SchemaVersion != snapshot.IntentCoverageSchema {
		t.Fatalf("expected intent_coverage attached to /api/v1/snapshot")
	}

	compReq := httptest.NewRequest(http.MethodGet, "/api/v1/intent-coverage?max_rows=1", nil)
	compReq.Host = "127.0.0.1:7777"
	compRec := httptest.NewRecorder()
	handler.ServeHTTP(compRec, compReq)
	if compRec.Code != http.StatusOK {
		t.Fatalf("GET /api/v1/intent-coverage?max_rows=1 expected 200, got %d", compRec.Code)
	}
	var cov snapshot.IntentCoverageProjection
	if err := json.Unmarshal(compRec.Body.Bytes(), &cov); err != nil {
		t.Fatalf("unmarshal coverage: %v", err)
	}
	if cov.Compression == nil || !cov.Compression.Compressed || !cov.Compression.MissingRequirementsPreserved {
		t.Fatalf("expected compression metadata with MissingRequirementsPreserved=true: %+v", cov.Compression)
	}
	ids := make([]string, 0, len(cov.Obligations))
	for _, o := range cov.Obligations {
		ids = append(ids, o.ID)
	}
	if !slices.Contains(ids, "obl_missing") {
		t.Fatalf("missing requirement must survive ?max_rows=1 compression; got %v", ids)
	}

	fixHandler := NewHandler(Options{Provider: &FixtureProvider{}})
	scReq := httptest.NewRequest(http.MethodGet, "/api/scene/v1", nil)
	scReq.Host = "127.0.0.1:7777"
	scRec := httptest.NewRecorder()
	fixHandler.ServeHTTP(scRec, scReq)
	if scRec.Code != http.StatusOK {
		t.Fatalf("GET /api/scene/v1 expected 200, got %d", scRec.Code)
	}
	var gotScene scene.Scene
	if err := json.Unmarshal(scRec.Body.Bytes(), &gotScene); err != nil {
		t.Fatalf("unmarshal scene: %v", err)
	}
	if gotScene.IntentCoverage == nil || gotScene.IntentCoverage.SchemaVersion != snapshot.IntentCoverageSchema {
		t.Fatalf("expected intent_coverage attached to /api/scene/v1")
	}
}
