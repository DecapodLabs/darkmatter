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

type staticDeliveryProvider struct {
	snap snapshot.Snapshot
}

func (p *staticDeliveryProvider) Mode() string                         { return p.snap.Source.Mode }
func (p *staticDeliveryProvider) Watermark(ctx context.Context) string { return p.snap.Source.Watermark }
func (p *staticDeliveryProvider) ReadSnapshot(ctx context.Context) (snapshot.Snapshot, error) {
	return p.snap, nil
}

func TestDeliveryEndpointsReadOnlyAndFixtureContract(t *testing.T) {
	h := NewHandler(Options{Provider: &FixtureProvider{}})

	for _, path := range []string{"/api/v1/delivery", "/api/scene/v1/delivery"} {

		for _, method := range []string{http.MethodPost, http.MethodPut, http.MethodDelete, http.MethodPatch} {
			req := httptest.NewRequest(method, path, nil)
			req.Host = "127.0.0.1:3000"
			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, req)
			if rec.Code != http.StatusMethodNotAllowed {
				t.Fatalf("%s %s: expected 405, got %d", method, path, rec.Code)
			}
			if got := rec.Header().Get("Allow"); got != "GET, HEAD" {
				t.Fatalf("%s %s: expected Allow=GET, HEAD, got %q", method, path, got)
			}
		}

		req := httptest.NewRequest(http.MethodGet, path, nil)
		req.Host = "127.0.0.1:3000"
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("GET %s: expected 200, got %d (%s)", path, rec.Code, rec.Body.String())
		}
		if cc := rec.Header().Get("Cache-Control"); cc != "no-store" {
			t.Fatalf("GET %s: expected Cache-Control=no-store, got %q", path, cc)
		}
		var proj snapshot.ProspectiveDeliveryProjection
		if err := json.Unmarshal(rec.Body.Bytes(), &proj); err != nil {
			t.Fatalf("decode %s: %v", path, err)
		}
		if proj.SchemaVersion != snapshot.ProspectiveDeliverySchema {
			t.Fatalf("GET %s: expected schema %s, got %s", path, snapshot.ProspectiveDeliverySchema, proj.SchemaVersion)
		}
		if !proj.Observation.ReadOnly {
			t.Fatalf("GET %s: expected read_only=true", path)
		}
		if proj.DeliveryStatus != snapshot.DeliveryStatusPlanOnly {
			t.Fatalf("GET %s: expected fixture plan_only, got %s", path, proj.DeliveryStatus)
		}
		if proj.PublishedPR != nil {
			t.Fatalf("GET %s: fixture must never invent published_pr: %+v", path, proj.PublishedPR)
		}
		if proj.RecordedPRPlan == nil || proj.RecordedPRPlan.IsPublished {
			t.Fatalf("GET %s: recorded_pr_plan must be unpublished: %+v", path, proj.RecordedPRPlan)
		}
	}

	reqBad := httptest.NewRequest(http.MethodGet, "/api/v1/delivery?repo=bad/id", nil)
	reqBad.Host = "127.0.0.1:3000"
	recBad := httptest.NewRecorder()
	h.ServeHTTP(recBad, reqBad)
	if recBad.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 for invalid repo id, got %d", recBad.Code)
	}

	reqMissing := httptest.NewRequest(http.MethodGet, "/api/v1/delivery?repo=nonexistent-repo", nil)
	reqMissing.Host = "127.0.0.1:3000"
	recMissing := httptest.NewRecorder()
	h.ServeHTTP(recMissing, reqMissing)
	if recMissing.Code != http.StatusNotFound {
		t.Fatalf("expected 404 for unknown repo, got %d", recMissing.Code)
	}

	reqScene := httptest.NewRequest(http.MethodGet, "/api/scene/v1", nil)
	reqScene.Host = "127.0.0.1:3000"
	recScene := httptest.NewRecorder()
	h.ServeHTTP(recScene, reqScene)
	if recScene.Code != http.StatusOK {
		t.Fatalf("GET /api/scene/v1: expected 200, got %d", recScene.Code)
	}
	var sc scene.Scene
	if err := json.Unmarshal(recScene.Body.Bytes(), &sc); err != nil {
		t.Fatalf("decode scene: %v", err)
	}
	if sc.ProspectiveDelivery == nil || sc.ProspectiveDelivery.SchemaVersion != snapshot.ProspectiveDeliverySchema {
		t.Fatalf("expected prospective_delivery on /api/scene/v1, got %+v", sc.ProspectiveDelivery)
	}
}

func TestDeliveryEndpointServesAllSevenDriftStatesOverHTTP(t *testing.T) {
	const (
		baseA = "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"
		baseB = "bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb"
		head1 = "1111111111111111111111111111111111111111"
		head2 = "2222222222222222222222222222222222222222"
	)

	cases := []struct {
		name           string
		obs            *snapshot.DeliveryWorkspaceObservation
		wantStatus     string
		wantPublished  bool
		wantDriftFlags []string
	}{
		{
			name:       "no_pr",
			obs:        &snapshot.DeliveryWorkspaceObservation{AcceptedBaseSHA: baseA, RecordedBaseSHA: baseA, HeadSHA: head1},
			wantStatus: snapshot.DeliveryStatusNoPR,
		},
		{
			name: "plan_only",
			obs: &snapshot.DeliveryWorkspaceObservation{
				AcceptedBaseSHA: baseA, RecordedBaseSHA: baseA, HeadSHA: head1,
				RecordedPRPlan: &snapshot.RecordedPRPlan{Title: "Plan only", State: "APPROVED"},
			},
			wantStatus: snapshot.DeliveryStatusPlanOnly,
		},
		{
			name: "pr_opened",
			obs: &snapshot.DeliveryWorkspaceObservation{
				AcceptedBaseSHA: baseA, RecordedBaseSHA: baseA, HeadSHA: head1,
				RecordedPRPlan: &snapshot.RecordedPRPlan{Title: "Aligned", State: "APPROVED", PlannedScopePaths: []string{"internal/a.go"}},
				PublishedPR:    &snapshot.PublishedPR{Number: 42, State: "open", HeadSHA: head1, BaseSHA: baseA, IncludedFiles: []string{"internal/a.go"}},
				Validation:     &snapshot.DeliveryValidationState{Status: "passed", CandidateSHA: head1, BaseSHA: baseA},
			},
			wantStatus:    snapshot.DeliveryStatusPROpened,
			wantPublished: true,
		},
		{
			name: "head_changed_after_validation",
			obs: &snapshot.DeliveryWorkspaceObservation{
				AcceptedBaseSHA: baseA, RecordedBaseSHA: baseA, HeadSHA: head2,
				PublishedPR: &snapshot.PublishedPR{Number: 42, State: "open", HeadSHA: head2, BaseSHA: baseA},
				Validation:  &snapshot.DeliveryValidationState{Status: "passed", CandidateSHA: head1, BaseSHA: baseA},
			},
			wantStatus:     snapshot.DeliveryStatusHeadChangedAfterValidation,
			wantPublished:  true,
			wantDriftFlags: []string{snapshot.DeliveryStatusHeadChangedAfterValidation},
		},
		{
			name: "base_moved",
			obs: &snapshot.DeliveryWorkspaceObservation{
				AcceptedBaseSHA: baseB, RecordedBaseSHA: baseA, HeadSHA: head1,
				PublishedPR: &snapshot.PublishedPR{Number: 42, State: "open", HeadSHA: head1, BaseSHA: baseA},
				Validation:  &snapshot.DeliveryValidationState{Status: "passed", CandidateSHA: head1, BaseSHA: baseA},
			},
			wantStatus:     snapshot.DeliveryStatusBaseMoved,
			wantPublished:  true,
			wantDriftFlags: []string{snapshot.DeliveryStatusBaseMoved},
		},
		{
			name: "pr_superseded",
			obs: &snapshot.DeliveryWorkspaceObservation{
				AcceptedBaseSHA: baseA, RecordedBaseSHA: baseA, HeadSHA: head1,
				PublishedPR: &snapshot.PublishedPR{Number: 41, State: "superseded", HeadSHA: head1, BaseSHA: baseA, SupersededByPR: "#43"},
			},
			wantStatus:     snapshot.DeliveryStatusPRSuperseded,
			wantPublished:  true,
			wantDriftFlags: []string{snapshot.DeliveryStatusPRSuperseded},
		},
		{
			name: "scope_drift_with_uncommitted_omitted",
			obs: &snapshot.DeliveryWorkspaceObservation{
				AcceptedBaseSHA:  baseA,
				RecordedBaseSHA:  baseA,
				HeadSHA:          head1,
				RecordedPRPlan:   &snapshot.RecordedPRPlan{Title: "Scoped", State: "APPROVED", PlannedScopePaths: []string{"internal/a.go"}},
				PublishedPR:      &snapshot.PublishedPR{Number: 42, State: "open", HeadSHA: head1, BaseSHA: baseA, IncludedFiles: []string{"internal/a.go", "internal/unexpected.go"}},
				Validation:       &snapshot.DeliveryValidationState{Status: "passed", CandidateSHA: head1, BaseSHA: baseA},
				UncommittedFiles: []snapshot.DeliveryAuditFile{{Path: "web/uncommitted.js", Status: "unstaged"}},
			},
			wantStatus:     snapshot.DeliveryStatusScopeDrift,
			wantPublished:  true,
			wantDriftFlags: []string{snapshot.DeliveryStatusScopeDrift, snapshot.DriftFlagUncommittedWorkOmitted},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			snap := snapshot.FixtureSnapshot()
			snap.Source.Mode = "local_sqlite"
			snap.Source.Freshness = "live"
			snap.Source.HeadCommit = tc.obs.HeadSHA
			snap.Source.HeadSHA = tc.obs.HeadSHA[:12]
			for i := range snap.Proofs {
				if snap.Proofs[i].CandidateSHA != "" {
					snap.Proofs[i].CandidateSHA = tc.obs.HeadSHA
				}
				if snap.Proofs[i].BaseSHA != "" && tc.obs.RecordedBaseSHA != "" {
					snap.Proofs[i].BaseSHA = tc.obs.RecordedBaseSHA
				}
			}
			snap.BuildProspectiveDelivery(tc.obs)

			h := NewHandler(Options{Provider: &staticDeliveryProvider{snap: snap}})
			req := httptest.NewRequest(http.MethodGet, "/api/v1/delivery", nil)
			req.Host = "127.0.0.1:3000"
			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, req)
			if rec.Code != http.StatusOK {
				t.Fatalf("expected 200, got %d", rec.Code)
			}
			var got snapshot.ProspectiveDeliveryProjection
			if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
				t.Fatal(err)
			}
			if got.DeliveryStatus != tc.wantStatus {
				t.Fatalf("expected delivery_status=%s, got %s", tc.wantStatus, got.DeliveryStatus)
			}
			if (got.PublishedPR != nil) != tc.wantPublished {
				t.Fatalf("expected published_pr present=%v, got %+v", tc.wantPublished, got.PublishedPR)
			}
			for _, flag := range tc.wantDriftFlags {
				if !slices.Contains(got.DriftFlags, flag) {
					t.Fatalf("expected drift flag %q in %v", flag, got.DriftFlags)
				}
			}
		})
	}
}
