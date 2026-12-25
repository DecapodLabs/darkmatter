package server

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/DecapodLabs/darkmatter/internal/snapshot"
	_ "modernc.org/sqlite"
)

type stubCrossHarnessObserver struct {
	obs CrossHarnessRawObservation
	err error
}

func (s *stubCrossHarnessObserver) ObserveCrossHarnessSessions(_ context.Context, _ CrossHarnessObserveRequest) (CrossHarnessRawObservation, error) {
	return s.obs, s.err
}

func TestCrossHarnessSessionsOptInTwoHarnessesAndVerificationSeparation(t *testing.T) {
	head := "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"
	other := "bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb"
	int64Ptr := func(v int64) *int64 { return &v }
	float64Ptr := func(v float64) *float64 { return &v }

	snap := snapshot.Snapshot{
		SchemaVersion: snapshot.SchemaVersion,
		Source: snapshot.Source{
			Mode:       "local_sqlite",
			Repository: "DecapodLabs/darkmatter",
			Freshness:  "live",
			ReadOnly:   true,
			HeadSHA:    head,
		},
		Tasks: []snapshot.Task{
			{ID: "T-verified", Title: "Verified task", Status: "done", VerificationState: "verified"},
			{ID: "T-unresolved", Title: "Unresolved checks task", Status: "in_progress", VerificationState: "unverified"},
		},
		Proofs: []snapshot.Proof{
			{ID: "proof_exact_1", TargetRef: "T-verified", Kind: "validate", Status: "verified", Applicability: "current_verified", CandidateSHA: head},
			{ID: "proof_pending_2", TargetRef: "T-unresolved", Kind: "validate", Status: "pending", Applicability: "pending", CandidateSHA: head},
		},
	}
	provider := &ownershipQualProvider{
		defaultRepo: "darkmatter",
		repos:       map[string]snapshot.Snapshot{"darkmatter": snap},
		roots:       map[string]string{"darkmatter": t.TempDir()},
	}

	obs := &stubCrossHarnessObserver{
		obs: CrossHarnessRawObservation{
			Sessions: []CrossHarnessRawSession{
				// Harness 1: Codex via Amnion projection (metered_api, exact candidate verified)
				{
					SessionID:        "sess_codex_1",
					Harness:          "codex",
					AdapterID:        "amnion.projection.v1",
					AdapterKind:      "amnion_projection",
					Provider:         "openai",
					Model:            "gpt-5.4",
					RepoID:           "darkmatter",
					TaskID:           "T-verified",
					ObservedRevision: head,
					Freshness:        "observed",
					StartedAt:        "2026-12-23T10:00:00Z",
					UpdatedAt:        "2026-12-23T10:05:00Z",
					CostBasis:        "metered_api",
					RawConversation:  "PRIVATE_RAW_CONVERSATION_MUST_NOT_LEAK",
					HiddenReasoning:  "PRIVATE_CHAIN_OF_THOUGHT_MUST_NOT_LEAK",
					Spans: []CrossHarnessRawSpan{
						{
							SpanID:          "cx_1",
							Kind:            "model_call",
							Title:           "Analyze candidate diff",
							StartedAt:       "2026-12-23T10:00:00Z",
							Seq:             1,
							Status:          "ok",
							DurationMs:      int64Ptr(1200),
							DurationQuality: "observed",
							InputTokens:     int64Ptr(5000),
							OutputTokens:    int64Ptr(400),
							CacheReadTokens: int64Ptr(2500),
							TokenQuality:    "observed",
							CostUSD:         float64Ptr(0.021),
							CostQuality:     "observed",
							CostBasis:       "metered_api",
							RawPrompt:       "PRIVATE_SPAN_PROMPT_MUST_NOT_LEAK",
							HiddenReasoning: "PRIVATE_SPAN_THOUGHT_MUST_NOT_LEAK",
						},
						{
							SpanID:                "cx_2",
							ParentSpanID:          "cx_1",
							Kind:                  "verified_outcome",
							Title:                 "Decapod validate passed",
							StartedAt:             "2026-12-23T10:04:50Z",
							Seq:                   2,
							Status:                "ok",
							DurationMs:            int64Ptr(4000),
							DurationQuality:       "observed",
							IndependentlyVerified: true,
							ProofRef:              "proof_exact_1",
						},
					},
				},
				// Harness 2: Claude Code via opt-in Pincher adapter (included_subscription, unresolved Decapod checks!)
				{
					SessionID:        "sess_claude_2",
					Harness:          "claude-code",
					AdapterID:        "pincher.observation.v1",
					AdapterKind:      "pincher_observation",
					Provider:         "anthropic",
					Model:            "claude-sonnet-4-6",
					RepoID:           "darkmatter",
					TaskID:           "T-unresolved",
					ObservedRevision: head,
					Freshness:        "observed",
					StartedAt:        "2026-12-23T10:06:00Z",
					UpdatedAt:        "2026-12-23T10:12:00Z",
					CostBasis:        "included_subscription",
					ExternalOnly:     true,
					Spans: []CrossHarnessRawSpan{
						{
							SpanID:          "cc_1",
							Kind:            "model_call",
							Title:           "Green trace with sk-ant-secret1234567890123456789012345 and <img src=x onerror=alert(1)>",
							StartedAt:       "2026-12-23T10:06:00Z",
							Seq:             1,
							Status:          "ok",
							DurationMs:      int64Ptr(2500),
							DurationQuality: "observed",
							InputTokens:     int64Ptr(9000),
							OutputTokens:    int64Ptr(900),
							TokenQuality:    "observed",
							CostUSD:         float64Ptr(0.042),
							CostQuality:     "estimated",
							CostBasis:       "list_equivalent_estimate",
						},
						// Duplicate span id must be deduplicated without doubling tokens/cost!
						{
							SpanID:          "cc_1",
							Kind:            "model_call",
							Title:           "Duplicate span",
							StartedAt:       "2026-12-23T10:06:00Z",
							Seq:             1,
							Status:          "ok",
							DurationMs:      int64Ptr(2500),
							DurationQuality: "observed",
							InputTokens:     int64Ptr(9000),
							OutputTokens:    int64Ptr(900),
							TokenQuality:    "observed",
							CostUSD:         float64Ptr(0.042),
							CostQuality:     "estimated",
							CostBasis:       "list_equivalent_estimate",
						},
						// Orphaned parent span (lost parent)
						{
							SpanID:       "cc_orphan",
							ParentSpanID: "cc_missing_parent",
							Kind:         "tool_call",
							Title:        "Orphaned tool invocation",
							StartedAt:    "2026-12-23T10:07:00Z",
							Seq:          2,
							Status:       "ok",
						},
						// Late arriving span (timestamp earlier than previous span)
						{
							SpanID:       "cc_late",
							ParentSpanID: "cc_1",
							Kind:         "retry",
							Title:        "Late retry event",
							StartedAt:    "2026-12-23T10:06:10Z",
							Seq:          3,
							Status:       "retry",
							Attempt:      2,
						},
						// Cyclic parent_span_id pair (cyc_a <-> cyc_b)
						{
							SpanID:       "cyc_a",
							ParentSpanID: "cyc_b",
							Kind:         "context_compaction",
							Title:        "Compaction cycle A",
							StartedAt:    "2026-12-23T10:08:00Z",
							Seq:          4,
							Status:       "ok",
						},
						{
							SpanID:       "cyc_b",
							ParentSpanID: "cyc_a",
							Kind:         "handoff",
							Title:        "Handoff cycle B",
							StartedAt:    "2026-12-23T10:09:00Z",
							Seq:          5,
							Status:       "ok",
						},
					},
				},
				// Unbound external session with unknown tokens/cost (must NEVER become 0!)
				{
					SessionID:    "sess_unbound_3",
					Harness:      "claude-code",
					AdapterID:    "pincher.observation.v1",
					AdapterKind:  "pincher_observation",
					Provider:     "anthropic",
					Model:        "claude-sonnet-4-6",
					Freshness:    "stale",
					Stale:        true,
					ExternalOnly: true,
					CostBasis:    "unknown",
					Spans: []CrossHarnessRawSpan{
						{
							SpanID:    "ub_1",
							Kind:      "tool_call",
							Title:     "Unbound exploratory run",
							StartedAt: "2026-12-23T09:00:00Z",
							Seq:       1,
							Status:    "ok",
						},
					},
				},
				// Revision mismatch session
				{
					SessionID:        "sess_mismatch_4",
					Harness:          "codex",
					AdapterID:        "pincher.observation.v1",
					AdapterKind:      "pincher_observation",
					Provider:         "openai",
					Model:            "gpt-5.4",
					RepoID:           "darkmatter",
					TaskID:           "T-verified",
					ObservedRevision: other,
					Freshness:        "observed",
					ExternalOnly:     true,
					CostBasis:        "local_compute",
					Spans: []CrossHarnessRawSpan{
						{
							SpanID:                "mm_1",
							Kind:                  "verified_outcome",
							Title:                 "Old revision claim",
							StartedAt:             "2026-12-23T08:00:00Z",
							Seq:                   1,
							Status:                "ok",
							IndependentlyVerified: true,
							ProofRef:              "proof_exact_1",
						},
					},
				},
			},
		},
	}

	h := NewHandler(Options{
		Provider:             provider,
		CrossHarnessObserver: obs,
		Version:              "5.2.10",
	})

	// 1. Default without opt_in=true excludes external-only observations.
	recNoOpt := httptest.NewRecorder()
	h.ServeHTTP(recNoOpt, localRequest(http.MethodGet, "/api/v1/sessions/cross-harness?repo=darkmatter", nil))
	if recNoOpt.Code != http.StatusOK {
		t.Fatalf("GET without opt_in = %d (%s)", recNoOpt.Code, recNoOpt.Body.String())
	}
	if recNoOpt.Header().Get("X-Darkmatter-Secret-Gate") != "enforced" {
		t.Fatalf("missing ZeroSecretGate header: %v", recNoOpt.Header())
	}
	var respNoOpt CrossHarnessResponse
	if err := json.Unmarshal(recNoOpt.Body.Bytes(), &respNoOpt); err != nil {
		t.Fatal(err)
	}
	if respNoOpt.OptInEnabled || !respNoOpt.OptInRequired {
		t.Fatalf("expected opt_in_enabled=false opt_in_required=true, got %+v", respNoOpt)
	}
	if len(respNoOpt.Sessions) != 1 || respNoOpt.Sessions[0].SessionID != "sess_codex_1" {
		t.Fatalf("expected only non-external Amnion session without opt_in, got %d sessions", len(respNoOpt.Sessions))
	}

	// 2. With opt_in=true, reconciles both harnesses and enforces all negative controls.
	recOpt := httptest.NewRecorder()
	h.ServeHTTP(recOpt, localRequest(http.MethodGet, "/api/v1/sessions/cross-harness?repo=darkmatter&opt_in=true&rev="+head, nil))
	if recOpt.Code != http.StatusOK {
		t.Fatalf("GET with opt_in=true = %d (%s)", recOpt.Code, recOpt.Body.String())
	}
	rawBody := recOpt.Body.String()
	for _, forbidden := range []string{
		"PRIVATE_RAW_CONVERSATION_MUST_NOT_LEAK",
		"PRIVATE_CHAIN_OF_THOUGHT_MUST_NOT_LEAK",
		"PRIVATE_SPAN_PROMPT_MUST_NOT_LEAK",
		"PRIVATE_SPAN_THOUGHT_MUST_NOT_LEAK",
		"sk-ant-secret1234567890123456789012345",
	} {
		if strings.Contains(rawBody, forbidden) {
			t.Fatalf("response leaked forbidden sensitive text %q", forbidden)
		}
	}

	var respOpt CrossHarnessResponse
	if err := json.Unmarshal(recOpt.Body.Bytes(), &respOpt); err != nil {
		t.Fatal(err)
	}
	if respOpt.SchemaVersion != CrossHarnessSchemaVersion || !respOpt.ReadOnly || respOpt.Invariants.GrantsAuthority || respOpt.Invariants.ActivityEqualsVerification {
		t.Fatalf("invalid invariants: %+v", respOpt.Invariants)
	}
	if len(respOpt.Sessions) != 4 {
		t.Fatalf("expected 4 sessions with opt_in=true, got %d", len(respOpt.Sessions))
	}

	byID := map[string]CrossHarnessSession{}
	for _, s := range respOpt.Sessions {
		byID[s.SessionID] = s
	}

	// Codex verified session
	s1 := byID["sess_codex_1"]
	if s1.Harness != "codex" || s1.Usage.CostBasis != "metered_api" || s1.Verification.DecapodVerificationStatus != "verified_exact_candidate" || !s1.Verification.ExactCandidateVerified {
		t.Fatalf("unexpected codex verified session: %+v", s1)
	}
	if !strings.HasPrefix(s1.StableRef, "dm-ref:v1:") {
		t.Fatalf("expected redacted stable ref, got %q", s1.StableRef)
	}

	// Claude session: deduplicated, orphaned parent, late span, cyclic ref broken, unresolved checks separate from green spans!
	s2 := byID["sess_claude_2"]
	if s2.Harness != "claude-code" || s2.Usage.CostBasis != "included_subscription" {
		t.Fatalf("unexpected claude harness/cost basis: %+v", s2.Usage)
	}
	if s2.DeduplicatedSpans != 1 || s2.OrphanedSpans != 1 || s2.LateSpans != 1 || s2.CyclicRefsBroken == 0 {
		t.Fatalf("expected dup=1 orphan=1 late=1 cyclic>=1, got dup=%d orphan=%d late=%d cyclic=%d",
			s2.DeduplicatedSpans, s2.OrphanedSpans, s2.LateSpans, s2.CyclicRefsBroken)
	}
	// Duplicate cc_1 must NOT double input tokens (must stay 9000, not 18000!).
	if s2.Usage.InputTokens.Value == nil || *s2.Usage.InputTokens.Value != 9000 {
		t.Fatalf("duplicate span inflated tokens: %+v", s2.Usage.InputTokens)
	}
	// Green trace with unresolved Decapod checks must NEVER be verified!
	if s2.Verification.ExactCandidateVerified || s2.Verification.DecapodVerificationStatus != "unresolved_checks" {
		t.Fatalf("unresolved checks must keep verification separate from activity: %+v", s2.Verification)
	}
	if len(s2.SourceGaps) == 0 || len(s2.Verification.AuthorityEvidenceGaps) == 0 {
		t.Fatalf("source_gaps and authority_evidence_gaps must both be populated separately")
	}

	// Unbound external stale session: unknown duration/tokens/cost must remain nil (NEVER 0!)
	s3 := byID["sess_unbound_3"]
	if s3.BindingState != "unbound_external" || s3.Freshness != "stale" || s3.Verification.ExactCandidateVerified {
		t.Fatalf("unexpected unbound session: %+v", s3)
	}
	if s3.Usage.DurationMs.Status != "unknown" || s3.Usage.DurationMs.Value != nil {
		t.Fatalf("unknown duration must have nil value, got %+v", s3.Usage.DurationMs)
	}
	if s3.Usage.InputTokens.Status != "unknown" || s3.Usage.InputTokens.Value != nil {
		t.Fatalf("unknown tokens must have nil value, got %+v", s3.Usage.InputTokens)
	}
	if s3.Usage.CostUSD.Status != "unknown" || s3.Usage.CostUSD.Value != nil {
		t.Fatalf("unknown cost must have nil value, got %+v", s3.Usage.CostUSD)
	}

	// Revision mismatch session: must NEVER inherit verified status even if span claims proof_exact_1!
	s4 := byID["sess_mismatch_4"]
	if s4.RevisionMatch != "mismatch" || s4.BindingState != "revision_mismatch" || s4.Verification.ExactCandidateVerified || s4.Verification.DecapodVerificationStatus != "stale_revision_mismatch" {
		t.Fatalf("revision mismatch must fail verification boundary: %+v", s4.Verification)
	}
	if s4.Spans[0].IndependentlyVerified {
		t.Fatalf("mismatched revision span must not be marked independently_verified")
	}

	// 3. POST mutation must be rejected read-only (405).
	recPost := httptest.NewRecorder()
	h.ServeHTTP(recPost, localRequest(http.MethodPost, "/api/v1/sessions/cross-harness", strings.NewReader(`{}`)))
	if recPost.Code != http.StatusMethodNotAllowed {
		t.Fatalf("POST /api/v1/sessions/cross-harness = %d, want 405", recPost.Code)
	}
}

func TestCrossHarnessRemoteAuthWrongAccountRepoRevokedAndZeroSecretGate(t *testing.T) {
	now := time.Date(2026, 12, 23, 12, 0, 0, 0, time.UTC)
	var mu sync.RWMutex
	clock := func() time.Time {
		mu.RLock()
		defer mu.RUnlock()
		return now
	}

	head := "cccccccccccccccccccccccccccccccccccccccc"
	provider := &ownershipQualProvider{
		defaultRepo: "repo-beta",
		repos: map[string]snapshot.Snapshot{
			"repo-alpha": {
				SchemaVersion: snapshot.SchemaVersion,
				Source:        snapshot.Source{Mode: "local_sqlite", Repository: "repo-alpha", Freshness: "live", ReadOnly: true, HeadSHA: head},
			},
			"repo-beta": {
				SchemaVersion: snapshot.SchemaVersion,
				Source:        snapshot.Source{Mode: "local_sqlite", Repository: "repo-beta", Freshness: "live", ReadOnly: true, HeadSHA: head},
			},
		},
		roots: map[string]string{
			"repo-alpha": t.TempDir(),
			"repo-beta":  t.TempDir(),
		},
	}

	obs := &stubCrossHarnessObserver{
		obs: CrossHarnessRawObservation{
			Sessions: []CrossHarnessRawSession{
				{
					SessionID:        "alpha_sess",
					Harness:          "codex",
					RepoID:           "repo-alpha",
					OrgID:            "org-alpha",
					AccountID:        "alice@alpha.io",
					ObservedRevision: head,
					Freshness:        "observed",
					Spans:            []CrossHarnessRawSpan{{SpanID: "a1", Kind: "model_call", Title: "Alpha safe span", Seq: 1}},
				},
				{
					SessionID:        "beta_secret_sess",
					Harness:          "claude-code",
					RepoID:           "repo-beta",
					OrgID:            "org-beta",
					AccountID:        "bob@beta.io",
					ObservedRevision: head,
					Freshness:        "observed",
					Spans:            []CrossHarnessRawSpan{{SpanID: "b1", Kind: "model_call", Title: "BETA_CONFIDENTIAL_130", Seq: 1}},
				},
				{
					SessionID:    "unbound_local_sess",
					Harness:      "claude-code",
					Freshness:    "observed",
					ExternalOnly: true,
					Spans:        []CrossHarnessRawSpan{{SpanID: "u1", Kind: "tool_call", Title: "UNBOUND_LOCAL_PRIVATE_130", Seq: 1}},
				},
			},
		},
	}

	tokAlice := "dm_ch130_alice_token_1111222233334444"
	auth, err := NewRemoteViewAuthorizer(RemoteViewConfig{
		SchemaVersion: RemoteViewSchemaVersion,
		Enabled:       true,
		AllowedHosts:  []string{"viewer.acme.internal"},
		Now:           clock,
		Tokens: []RemoteViewTokenSpec{
			{
				TokenID:      "tok-alice-130",
				TokenSHA256:  HashRemoteViewToken(tokAlice),
				Principal:    "alice@alpha.io",
				OrgID:        "org-alpha",
				AllowedRepos: []string{"repo-alpha"},
				ExpiresAt:    now.Add(1 * time.Hour),
			},
		},
	})
	if err != nil {
		t.Fatal(err)
	}

	h := NewHandler(Options{
		Provider:             provider,
		RemoteView:           auth,
		CrossHarnessObserver: obs,
		SecretGateCanaries:   []string{"CUSTOM_ZERO_SECRET_CANARY_130"},
	})

	reqAs := func(path, token string) *http.Request {
		r := httptest.NewRequest(http.MethodGet, "http://viewer.acme.internal"+path, nil)
		r.Host = "viewer.acme.internal"
		if token != "" {
			r.Header.Set("Authorization", "Bearer "+token)
		}
		return r
	}

	// Authorized Alice gets ONLY repo-alpha; zero leakage of repo-beta or unbound local sessions!
	recOK := httptest.NewRecorder()
	h.ServeHTTP(recOK, reqAs("/api/v1/sessions/cross-harness?repo=repo-alpha&opt_in=true", tokAlice))
	if recOK.Code != http.StatusOK {
		t.Fatalf("authorized request = %d (%s)", recOK.Code, recOK.Body.String())
	}
	if strings.Contains(recOK.Body.String(), "BETA_CONFIDENTIAL_130") || strings.Contains(recOK.Body.String(), "UNBOUND_LOCAL_PRIVATE_130") {
		t.Fatalf("remote view leaked unauthorized or unbound session: %s", recOK.Body.String())
	}

	// Wrong repository fails closed 403!
	recWrongRepo := httptest.NewRecorder()
	h.ServeHTTP(recWrongRepo, reqAs("/api/v1/sessions/cross-harness?repo=repo-beta&opt_in=true", tokAlice))
	if recWrongRepo.Code != http.StatusForbidden {
		t.Fatalf("wrong repo = %d, want 403", recWrongRepo.Code)
	}

	// Wrong account fails closed 403!
	recWrongAcct := httptest.NewRecorder()
	h.ServeHTTP(recWrongAcct, reqAs("/api/v1/sessions/cross-harness?repo=repo-alpha&account=org-beta&opt_in=true", tokAlice))
	if recWrongAcct.Code != http.StatusForbidden {
		t.Fatalf("wrong account = %d, want 403", recWrongAcct.Code)
	}

	// Live revocation fails closed 401!
	auth.RevokeToken("tok-alice-130")
	recRevoked := httptest.NewRecorder()
	h.ServeHTTP(recRevoked, reqAs("/api/v1/sessions/cross-harness?repo=repo-alpha&opt_in=true", tokAlice))
	if recRevoked.Code != http.StatusUnauthorized {
		t.Fatalf("revoked token = %d, want 401", recRevoked.Code)
	}

	// ZeroSecretGate fail-closed verification: if a custom canary slips through, gate blocks 500 secret_guard_blocked!
	obsCanary := &stubCrossHarnessObserver{
		obs: CrossHarnessRawObservation{
			Sessions: []CrossHarnessRawSession{
				{
					SessionID: "canary_sess",
					Harness:   "codex",
					RepoID:    "repo-alpha",
					Spans:     []CrossHarnessRawSpan{{SpanID: "c1", Kind: "tool_call", Title: "Leak CUSTOM_ZERO_SECRET_CANARY_130", Seq: 1}},
				},
			},
		},
	}
	hCanary := NewHandler(Options{
		Provider:             provider,
		CrossHarnessObserver: obsCanary,
		SecretGateCanaries:   []string{"CUSTOM_ZERO_SECRET_CANARY_130"},
	})
	recBlocked := httptest.NewRecorder()
	hCanary.ServeHTTP(recBlocked, localRequest(http.MethodGet, "/api/v1/sessions/cross-harness?repo=repo-alpha&opt_in=true", nil))
	if recBlocked.Code != http.StatusInternalServerError || recBlocked.Header().Get("X-Darkmatter-Secret-Gate") != "blocked" {
		t.Fatalf("ZeroSecretGate must block canary with 500 blocked, got %d hdr=%v body=%s", recBlocked.Code, recBlocked.Header(), recBlocked.Body.String())
	}
	if strings.Contains(recBlocked.Body.String(), "CUSTOM_ZERO_SECRET_CANARY_130") {
		t.Fatal("blocked ZeroSecretGate response echoed canary")
	}
}

func TestCrossHarness25kActiveSliceAndLocalAmnionPincherReconciliationAndArtAsset(t *testing.T) {
	// 1. 25,000-event active slice pagination
	spans := make([]CrossHarnessRawSpan, 25000)
	dur := int64(12)
	tok := int64(10)
	for i := 0; i < 25000; i++ {
		parent := ""
		if i > 0 && i%5 != 0 {
			parent = fmt.Sprintf("sp_%05d", (i/5)*5)
		}
		spans[i] = CrossHarnessRawSpan{
			SpanID:          fmt.Sprintf("sp_%05d", i),
			ParentSpanID:    parent,
			Kind:            "tool_call",
			Title:           fmt.Sprintf("Synthetic 25k event %d", i),
			StartedAt:       "2026-12-23T10:00:00Z",
			Seq:             int64(i + 1),
			Status:          "ok",
			DurationMs:      &dur,
			DurationQuality: "observed",
			InputTokens:     &tok,
			TokenQuality:    "observed",
		}
	}
	obs25k := &stubCrossHarnessObserver{
		obs: CrossHarnessRawObservation{
			Sessions: []CrossHarnessRawSession{
				{
					SessionID:    "sess_25k",
					Harness:      "codex",
					RepoID:       "default",
					CostBasis:    "included_subscription",
					ExternalOnly: true,
					Spans:        spans,
				},
			},
		},
	}
	h := NewHandler(Options{Provider: &FixtureProvider{}, CrossHarnessObserver: obs25k})
	start25k := time.Now()
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, localRequest(http.MethodGet, "/api/v1/sessions/cross-harness?opt_in=true&limit=60&offset=12000", nil))
	elapsed25k := time.Since(start25k)
	if rec.Code != http.StatusOK {
		t.Fatalf("25k slice GET = %d (%s)", rec.Code, rec.Body.String())
	}
	t.Logf("25,000-event active slice Go projection+slice completed in %v", elapsed25k)
	if elapsed25k > 2*time.Second {
		t.Fatalf("25,000-event slice exceeded budget: %v > 2s", elapsed25k)
	}
	var resp CrossHarnessResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatal(err)
	}
	if len(resp.Sessions) != 1 || resp.Sessions[0].SpanTotal != 25000 || resp.Sessions[0].Window.Returned != 60 || resp.Sessions[0].Window.Offset != 12000 || !resp.Sessions[0].Window.VirtualizedRecommended {
		t.Fatalf("unexpected 25k window: %+v", resp.Sessions)
	}

	// 2. Local SQLite Amnion + Pincher JSON read-only reconciliation (raw prompt omitted)
	repoRoot := t.TempDir()
	dataDir := filepath.Join(repoRoot, ".decapod", "data")
	if err := os.MkdirAll(dataDir, 0o755); err != nil {
		t.Fatal(err)
	}
	db, err := sql.Open("sqlite", filepath.Join(dataDir, "decapod.db"))
	if err != nil {
		t.Fatal(err)
	}
	_, err = db.Exec(`
		CREATE TABLE amnion_sessions (
			id TEXT PRIMARY KEY, repo_id TEXT, todo_ids_json TEXT, prompt TEXT,
			harness TEXT, model TEXT, state TEXT, run_id TEXT, created_at TEXT, updated_at TEXT
		);
		INSERT INTO amnion_sessions VALUES ('amn_local_1', 'darkmatter', '["T-1"]', 'SECRET_RAW_PROMPT_NEVER_EMIT', 'antigravity', 'latest', 'ack', 'run_1', '2026-12-23T11:00:00Z', '2026-12-23T11:01:00Z');
	`)
	if err != nil {
		db.Close()
		t.Fatal(err)
	}
	db.Close()

	pincherJSON := `{"sessions":[{"SessionID":"pincher_local_1","Harness":"claude-code","Provider":"anthropic","Model":"claude-sonnet-4-6","RepoID":"darkmatter","CostBasis":"included_subscription","Spans":[{"SpanID":"p1","Kind":"model_call","Title":"Pincher read-only observation","Seq":1}]}]}`
	if err := os.WriteFile(filepath.Join(dataDir, "pincher-observations.json"), []byte(pincherJSON), 0o600); err != nil {
		t.Fatal(err)
	}

	localProvider := &ownershipQualProvider{
		defaultRepo: "darkmatter",
		repos: map[string]snapshot.Snapshot{
			"darkmatter": {
				SchemaVersion: snapshot.SchemaVersion,
				Source:        snapshot.Source{Mode: "local_sqlite", Repository: "darkmatter", Freshness: "live", ReadOnly: true},
			},
		},
		roots: map[string]string{"darkmatter": repoRoot},
	}
	hLocal := NewHandler(Options{Provider: localProvider})
	recLocal := httptest.NewRecorder()
	hLocal.ServeHTTP(recLocal, localRequest(http.MethodGet, "/api/v1/sessions/cross-harness?repo=darkmatter&opt_in=true", nil))
	if recLocal.Code != http.StatusOK {
		t.Fatalf("local reconciliation = %d (%s)", recLocal.Code, recLocal.Body.String())
	}
	if strings.Contains(recLocal.Body.String(), "SECRET_RAW_PROMPT_NEVER_EMIT") {
		t.Fatal("local Amnion projection leaked raw prompt text")
	}
	var localResp CrossHarnessResponse
	if err := json.Unmarshal(recLocal.Body.Bytes(), &localResp); err != nil {
		t.Fatal(err)
	}
	if localResp.TotalSessions != 2 {
		t.Fatalf("expected 2 reconciled sessions (Amnion + Pincher), got %d", localResp.TotalSessions)
	}

	// 3. Embedded obsidian fluted relief plate asset served with strict CSP & image/jpeg
	recArt := httptest.NewRecorder()
	h.ServeHTTP(recArt, localRequest(http.MethodGet, "/assets/obsidian-fluted-plate.jpg", nil))
	if recArt.Code != http.StatusOK || recArt.Header().Get("Content-Type") != "image/jpeg" || recArt.Header().Get("Content-Security-Policy") != StrictCSP {
		t.Fatalf("embedded obsidian plate response invalid: code=%d ct=%q csp=%q", recArt.Code, recArt.Header().Get("Content-Type"), recArt.Header().Get("Content-Security-Policy"))
	}
	if recArt.Body.Len() < 4096 || recArt.Body.Len() > 120*1024 {
		t.Fatalf("embedded obsidian plate size out of featherweight bounds: %d bytes", recArt.Body.Len())
	}
}

func TestCrossHarnessPinnedTaskSixAdverseControls(t *testing.T) {
	head := "1111111111111111111111111111111111111111"
	wrongRev := "2222222222222222222222222222222222222222"
	int64Ptr := func(v int64) *int64 { return &v }
	float64Ptr := func(v float64) *float64 { return &v }

	queryPinned := func(t *testing.T, proofs []snapshot.Proof, spans []CrossHarnessRawSpan, taskStatus, taskVerState, costBasis string) CrossHarnessSession {
		t.Helper()
		snap := snapshot.Snapshot{
			SchemaVersion: snapshot.SchemaVersion,
			Source: snapshot.Source{
				Mode:       "local_sqlite",
				Repository: "DecapodLabs/darkmatter",
				Freshness:  "live",
				ReadOnly:   true,
				HeadSHA:    head,
			},
			Tasks: []snapshot.Task{
				{ID: "T-pin-130", Title: "Pinned qualification task", Status: taskStatus, VerificationState: taskVerState},
			},
			Proofs: proofs,
		}
		provider := &ownershipQualProvider{
			defaultRepo: "darkmatter",
			repos:       map[string]snapshot.Snapshot{"darkmatter": snap},
			roots:       map[string]string{"darkmatter": t.TempDir()},
		}
		obs := &stubCrossHarnessObserver{
			obs: CrossHarnessRawObservation{
				Sessions: []CrossHarnessRawSession{
					{
						SessionID:        "sess_pinned_130",
						Harness:          "codex",
						AdapterID:        "amnion.projection.v1",
						AdapterKind:      "amnion_projection",
						Provider:         "openai",
						Model:            "gpt-5.4",
						RepoID:           "darkmatter",
						TaskID:           "T-pin-130",
						ObservedRevision: head,
						Freshness:        "observed",
						StartedAt:        "2026-12-24T10:00:00Z",
						UpdatedAt:        "2026-12-24T10:15:00Z",
						CostBasis:        costBasis,
						Spans:            spans,
					},
				},
			},
		}
		h := NewHandler(Options{Provider: provider, CrossHarnessObserver: obs})
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, localRequest(http.MethodGet, "/api/v1/sessions/cross-harness?repo=darkmatter&opt_in=true&rev="+head, nil))
		if rec.Code != http.StatusOK {
			t.Fatalf("GET cross-harness = %d (%s)", rec.Code, rec.Body.String())
		}
		var resp CrossHarnessResponse
		if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
			t.Fatal(err)
		}
		if len(resp.Sessions) != 1 {
			t.Fatalf("expected 1 pinned session, got %d", len(resp.Sessions))
		}
		return resp.Sessions[0]
	}

	// Control 1: Green command with an unmet required predicate -> MUST NOT show complete/admitted.
	s1 := queryPinned(t,
		[]snapshot.Proof{
			{ID: "pred_unmet", TargetRef: "T-pin-130", Kind: "required_gate", Status: "pending", Applicability: "pending", CandidateSHA: head},
		},
		[]CrossHarnessRawSpan{
			{SpanID: "cmd_green", Kind: "tool_call", Title: "go test ./...", StartedAt: "2026-12-24T10:01:00Z", Seq: 1, Status: "ok", Attempt: 1, DurationMs: int64Ptr(1800), DurationQuality: "observed"},
		},
		"in_progress", "unverified", "metered_api",
	)
	if s1.Verification.ExactCandidateVerified || s1.OutcomeProjection.IndependentlyQualifiedCompletion.Qualified {
		t.Fatalf("Control 1 failed: green command with unmet predicate must NOT be qualified: %+v", s1.OutcomeProjection.IndependentlyQualifiedCompletion)
	}
	if s1.OutcomeProjection.IndependentlyQualifiedCompletion.Status != "unqualified_green_activity_unmet_predicate" {
		t.Fatalf("Control 1 expected unqualified_green_activity_unmet_predicate, got %q", s1.OutcomeProjection.IndependentlyQualifiedCompletion.Status)
	}
	if s1.OutcomeProjection.ActualResourceConsumption.CostPerOutcome.DisplayAllowed || s1.OutcomeProjection.ActualResourceConsumption.CostPerOutcome.Value != nil {
		t.Fatalf("Control 1 failed: cost_per_outcome must be suppressed when denominator is 0/unknown: %+v", s1.OutcomeProjection.ActualResourceConsumption.CostPerOutcome)
	}
	if s1.OutcomeProjection.PublishedOutcome.Published {
		t.Fatalf("Control 1 failed: unqualified candidate must not be published")
	}

	// Control 2: Unrun check -> unknown / no_checks_run, NEVER pass.
	s2 := queryPinned(t,
		[]snapshot.Proof{
			{ID: "chk_unrun", TargetRef: "T-pin-130", Kind: "decapod.validate", Status: "not_run", Applicability: "not_run", CandidateSHA: head},
		},
		[]CrossHarnessRawSpan{
			{SpanID: "sp_unrun", Kind: "model_call", Title: "Draft patch", StartedAt: "2026-12-24T10:02:00Z", Seq: 1, Status: "ok", Attempt: 1},
		},
		"in_progress", "unverified", "unknown",
	)
	if s2.Verification.ExactCandidateVerified || s2.OutcomeProjection.IndependentlyQualifiedCompletion.Qualified {
		t.Fatalf("Control 2 failed: unrun check must never qualify")
	}
	if s2.OutcomeProjection.IndependentlyQualifiedCompletion.Status != "no_checks_run" || len(s2.OutcomeProjection.IndependentlyQualifiedCompletion.UnrunChecks) != 1 {
		t.Fatalf("Control 2 failed: expected status=no_checks_run with 1 unrun check, got %+v", s2.OutcomeProjection.IndependentlyQualifiedCompletion)
	}

	// Control 3: Valid unrelated receipt (wrong revision AND wrong scope) -> MUST NOT satisfy pinned task.
	s3 := queryPinned(t,
		[]snapshot.Proof{
			{ID: "proof_wrong_rev", TargetRef: "T-pin-130", Kind: "decapod.validate", Status: "verified", Applicability: "current_verified", CandidateSHA: wrongRev},
			{ID: "proof_wrong_scope", TargetRef: "T-other-task", Kind: "decapod.validate", Status: "verified", Applicability: "current_verified", CandidateSHA: head},
		},
		[]CrossHarnessRawSpan{
			{SpanID: "sp_unrel", Kind: "verified_outcome", Title: "Attempted reuse of old proof", StartedAt: "2026-12-24T10:03:00Z", Seq: 1, Status: "ok", Attempt: 1, ProofRef: "proof_wrong_rev"},
		},
		"in_progress", "unverified", "local",
	)
	if s3.Verification.ExactCandidateVerified || s3.OutcomeProjection.IndependentlyQualifiedCompletion.Qualified {
		t.Fatalf("Control 3 failed: unrelated receipts must NEVER satisfy pinned task")
	}
	if len(s3.OutcomeProjection.IndependentlyQualifiedCompletion.UnrelatedReceipts) != 2 {
		t.Fatalf("Control 3 failed: expected 2 unrelated receipts, got %+v", s3.OutcomeProjection.IndependentlyQualifiedCompletion.UnrelatedReceipts)
	}
	if s3.OutcomeProjection.ActualResourceConsumption.CostClass != "local" {
		t.Fatalf("Control 3 failed: expected cost_class=local, got %q", s3.OutcomeProjection.ActualResourceConsumption.CostClass)
	}

	// Control 4: Failed attempt with real resource usage + retry + duplicate retry span -> counted without double-counting retries!
	s4 := queryPinned(t,
		[]snapshot.Proof{
			{ID: "pred_pending_4", TargetRef: "T-pin-130", Kind: "decapod.validate", Status: "pending", Applicability: "pending", CandidateSHA: head},
		},
		[]CrossHarnessRawSpan{
			{SpanID: "att1_fail", Kind: "tool_call", Title: "Attempt 1 build failed", StartedAt: "2026-12-24T10:04:00Z", Seq: 1, Status: "failed", Attempt: 1, DurationMs: int64Ptr(3100), DurationQuality: "observed", InputTokens: int64Ptr(4200), OutputTokens: int64Ptr(600), TokenQuality: "observed", CostUSD: float64Ptr(0.018), CostQuality: "observed", CostBasis: "metered_api"},
			{SpanID: "att2_retry", Kind: "retry", Title: "Attempt 2 retry build", StartedAt: "2026-12-24T10:05:00Z", Seq: 2, Status: "ok", Attempt: 2, DurationMs: int64Ptr(2900), DurationQuality: "observed", InputTokens: int64Ptr(5100), OutputTokens: int64Ptr(700), TokenQuality: "observed", CostUSD: float64Ptr(0.022), CostQuality: "observed", CostBasis: "metered_api"},
			// Duplicate of att2_retry must NOT double-count retry usage!
			{SpanID: "att2_retry", Kind: "retry", Title: "Attempt 2 retry build (dup)", StartedAt: "2026-12-24T10:05:00Z", Seq: 2, Status: "ok", Attempt: 2, DurationMs: int64Ptr(2900), DurationQuality: "observed", InputTokens: int64Ptr(5100), OutputTokens: int64Ptr(700), TokenQuality: "observed", CostUSD: float64Ptr(0.022), CostQuality: "observed", CostBasis: "metered_api"},
		},
		"in_progress", "unverified", "metered_api",
	)
	res4 := s4.OutcomeProjection.ActualResourceConsumption
	if len(res4.Attempts) != 2 || res4.Aggregate.TotalAttempts != 2 || res4.Aggregate.FailedAttempts != 1 || res4.Aggregate.DeduplicatedSpans != 1 {
		t.Fatalf("Control 4 failed: unexpected attempt/aggregate summary: %+v", res4)
	}
	if res4.Attempts[0].State != "failed" || res4.Attempts[0].QualifiedOutcome {
		t.Fatalf("Control 4 failed: attempt 1 must be failed and not qualified: %+v", res4.Attempts[0])
	}
	if res4.InputTokens.Value == nil || *res4.InputTokens.Value != 9300 {
		t.Fatalf("Control 4 failed: expected aggregate input tokens 9300 (4200+5100 without double-counting), got %+v", res4.InputTokens)
	}
	if res4.ElapsedMs.Value == nil || *res4.ElapsedMs.Value != 6000 {
		t.Fatalf("Control 4 failed: expected aggregate elapsed_ms 6000, got %+v", res4.ElapsedMs)
	}
	if res4.CostPerOutcome.DisplayAllowed || res4.CostPerOutcome.Value != nil {
		t.Fatalf("Control 4 failed: cost_per_outcome must be suppressed when qualified outcome denominator is 0")
	}

	// Control 5: Late correction (late-arriving span + retracted proof) -> surfaced cleanly and prevents false qualification.
	s5 := queryPinned(t,
		[]snapshot.Proof{
			{ID: "proof_retracted", TargetRef: "T-pin-130", Kind: "decapod.validate", Status: "retracted", Applicability: "late_correction", CandidateSHA: head, RecordedAt: "2026-12-24T10:08:00Z"},
		},
		[]CrossHarnessRawSpan{
			{SpanID: "sp_late_1", Kind: "model_call", Title: "Initial step", StartedAt: "2026-12-24T10:07:00Z", Seq: 1, Status: "ok", Attempt: 1},
			{SpanID: "sp_late_2", Kind: "tool_call", Title: "Late correction span", StartedAt: "2026-12-24T10:06:30Z", Seq: 2, Status: "ok", Attempt: 1, LateArrival: true},
		},
		"in_progress", "unverified", "metered_api",
	)
	if !s5.OutcomeProjection.RequestedAcceptedObservedWork.LateCorrectionObserved || len(s5.OutcomeProjection.IndependentlyQualifiedCompletion.LateCorrections) < 2 {
		t.Fatalf("Control 5 failed: expected late corrections recorded, got %+v", s5.OutcomeProjection.IndependentlyQualifiedCompletion.LateCorrections)
	}
	if s5.OutcomeProjection.IndependentlyQualifiedCompletion.Qualified {
		t.Fatalf("Control 5 failed: retracted proof must not remain qualified")
	}

	// Control 6: Successful independent outcome bound to exact revision/scope (even alongside an unrelated receipt!)
	// plus distinct published_outcome column.
	s6Unpub := queryPinned(t,
		[]snapshot.Proof{
			{ID: "proof_exact_ok", TargetRef: "T-pin-130", Kind: "decapod.validate", Status: "verified", Applicability: "current_verified", CandidateSHA: head},
			{ID: "proof_other_rev_ignored", TargetRef: "T-pin-130", Kind: "decapod.validate", Status: "verified", Applicability: "current_verified", CandidateSHA: wrongRev},
		},
		[]CrossHarnessRawSpan{
			{SpanID: "att1_fail_6", Kind: "tool_call", Title: "Attempt 1 failed", StartedAt: "2026-12-24T10:09:00Z", Seq: 1, Status: "failed", Attempt: 1, DurationMs: int64Ptr(1000), DurationQuality: "observed", CostUSD: float64Ptr(0.015), CostQuality: "observed", CostBasis: "metered_api"},
			{SpanID: "att2_verify_6", Kind: "verified_outcome", Title: "Independent Decapod validate", StartedAt: "2026-12-24T10:10:00Z", Seq: 2, Status: "ok", Attempt: 2, DurationMs: int64Ptr(2000), DurationQuality: "observed", CostUSD: float64Ptr(0.025), CostQuality: "observed", CostBasis: "metered_api", ProofRef: "proof_exact_ok"},
		},
		"done", "verified", "metered_api",
	)
	if !s6Unpub.Verification.ExactCandidateVerified || !s6Unpub.OutcomeProjection.IndependentlyQualifiedCompletion.Qualified {
		t.Fatalf("Control 6 failed: exact-revision independent proof must qualify: %+v", s6Unpub.OutcomeProjection.IndependentlyQualifiedCompletion)
	}
	if len(s6Unpub.OutcomeProjection.IndependentlyQualifiedCompletion.UnrelatedReceipts) != 1 {
		t.Fatalf("Control 6 failed: unrelated receipt should still be surfaced separately: %+v", s6Unpub.OutcomeProjection.IndependentlyQualifiedCompletion.UnrelatedReceipts)
	}
	if s6Unpub.OutcomeProjection.PublishedOutcome.Published || s6Unpub.OutcomeProjection.PublishedOutcome.Status != "unpublished" {
		t.Fatalf("Control 6 failed: qualified-only candidate must remain unpublished until publication receipt exists: %+v", s6Unpub.OutcomeProjection.PublishedOutcome)
	}
	if !s6Unpub.OutcomeProjection.ActualResourceConsumption.CostPerOutcome.DisplayAllowed || s6Unpub.OutcomeProjection.ActualResourceConsumption.CostPerOutcome.Value == nil || *s6Unpub.OutcomeProjection.ActualResourceConsumption.CostPerOutcome.Value != 0.04 {
		t.Fatalf("Control 6 failed: expected metered cost_per_outcome=0.04 across both attempts (0.015+0.025)/1, got %+v", s6Unpub.OutcomeProjection.ActualResourceConsumption.CostPerOutcome)
	}

	// Control 6b: With canonical publication receipt bound to exact revision -> published_outcome.published == true.
	s6Pub := queryPinned(t,
		[]snapshot.Proof{
			{ID: "proof_exact_ok", TargetRef: "T-pin-130", Kind: "decapod.validate", Status: "verified", Applicability: "current_verified", CandidateSHA: head},
			{ID: "pub_exact_ok", TargetRef: "T-pin-130", Kind: "published", Status: "published", Applicability: "current_verified", CandidateSHA: head},
		},
		[]CrossHarnessRawSpan{
			{SpanID: "att2_verify_6b", Kind: "verified_outcome", Title: "Independent Decapod validate", StartedAt: "2026-12-24T10:10:00Z", Seq: 1, Status: "ok", Attempt: 1, ProofRef: "proof_exact_ok"},
		},
		"done", "verified", "included_subscription",
	)
	if !s6Pub.OutcomeProjection.PublishedOutcome.Published || s6Pub.OutcomeProjection.PublishedOutcome.PublishedRef != "pub_exact_ok" {
		t.Fatalf("Control 6b failed: expected published outcome with ref pub_exact_ok, got %+v", s6Pub.OutcomeProjection.PublishedOutcome)
	}
	if s6Pub.OutcomeProjection.ActualResourceConsumption.CostPerOutcome.DisplayAllowed {
		t.Fatalf("Control 6b failed: included_subscription must never display metered cost_per_outcome: %+v", s6Pub.OutcomeProjection.ActualResourceConsumption.CostPerOutcome)
	}
}

func TestCrossHarnessLocalPincherSnakeCaseJSONAndUnknownCostRedaction(t *testing.T) {
	head := "3333333333333333333333333333333333333333"
	repoRoot := t.TempDir()
	dataDir := filepath.Join(repoRoot, ".decapod", "data")
	if err := os.MkdirAll(dataDir, 0o755); err != nil {
		t.Fatal(err)
	}

	// Real-world Pincher host observation JSON uses canonical snake_case keys.
	// Verify every multi-word field decodes faithfully, unknown cost stays nil/"unknown",
	// causal parent/child spans retain hierarchy, and raw conversation/reasoning/prompt are
	// redacted and counted in secrets_redacted without leaking.
	syntheticGHToken := "ghp" + "_" + strings.Repeat("1", 36)
	snakeJSON := fmt.Sprintf(`{
  "sessions": [
    {
      "session_id": "pincher_snake_01",
      "harness": "claude-code",
      "adapter_id": "pincher.observation.v1",
      "adapter_kind": "pincher_observation",
      "provider": "anthropic",
      "model": "claude-sonnet-4-6",
      "repo_id": "darkmatter",
      "task_id": "T-128",
      "observed_revision": %q,
      "freshness": "observed",
      "started_at": "2026-12-25T10:00:00Z",
      "updated_at": "2026-12-25T10:03:00Z",
      "cost_basis": "included_subscription",
      "raw_conversation": "SNAKE_RAW_CONV_SECRET_DO_NOT_LEAK",
      "hidden_reasoning": "SNAKE_HIDDEN_THOUGHT_DO_NOT_LEAK",
      "spans": [
        {
          "span_id": "sp_root",
          "kind": "model_call",
          "title": "Inspect boot-to-work boundary",
          "started_at": "2026-12-25T10:00:00Z",
          "ended_at": "2026-12-25T10:00:04Z",
          "seq": 1,
          "status": "ok",
          "duration_ms": 4000,
          "duration_quality": "observed",
          "input_tokens": 3200,
          "output_tokens": 510,
          "cache_read_tokens": 1200,
          "token_quality": "observed",
          "tool_name": "plan",
          "raw_prompt": "SNAKE_SPAN_PROMPT_DO_NOT_LEAK"
        },
        {
          "span_id": "sp_child",
          "parent_span_id": "sp_root",
          "kind": "tool_call",
          "title": "Run qualification probe with token %s",
          "started_at": "2026-12-25T10:00:05Z",
          "seq": 2,
          "status": "ok",
          "duration_ms": 1500,
          "duration_quality": "observed",
          "tool_name": "go test",
          "proof_ref": "proof_128_ok"
        }
      ]
    },
    {
      "session_id": "pincher_unknown_cost_02",
      "harness": "codex",
      "provider": "openai",
      "model": "gpt-5.4",
      "freshness": "stale",
      "stale": true,
      "cost_basis": "unknown",
      "spans": [
        {
          "span_id": "unk_1",
          "kind": "tool_call",
          "title": "Unbound exploratory check",
          "seq": 1,
          "status": "ok"
        }
      ]
    }
  ]
}`, head, syntheticGHToken)

	if err := os.WriteFile(filepath.Join(dataDir, "pincher-observations.json"), []byte(snakeJSON), 0o600); err != nil {
		t.Fatal(err)
	}

	provider := &ownershipQualProvider{
		defaultRepo: "darkmatter",
		repos: map[string]snapshot.Snapshot{
			"darkmatter": {
				SchemaVersion: snapshot.SchemaVersion,
				Source: snapshot.Source{
					Mode:       "local_sqlite",
					Repository: "darkmatter",
					Freshness:  "live",
					ReadOnly:   true,
					HeadSHA:    head,
				},
				Tasks: []snapshot.Task{
					{ID: "T-128", Title: "Boot-to-work qualification", Status: "done", VerificationState: "verified"},
				},
				Proofs: []snapshot.Proof{
					{ID: "proof_128_ok", TargetRef: "T-128", Kind: "decapod.validate", Status: "verified", Applicability: "current_verified", CandidateSHA: head},
				},
			},
		},
		roots: map[string]string{"darkmatter": repoRoot},
	}

	h := NewHandler(Options{Provider: provider})

	// 1. Without opt_in=true, external snake_case Pincher sessions MUST NOT be returned.
	recOff := httptest.NewRecorder()
	h.ServeHTTP(recOff, localRequest(http.MethodGet, "/api/v1/sessions/cross-harness?repo=darkmatter", nil))
	if recOff.Code != http.StatusOK {
		t.Fatalf("GET opt_in=false = %d (%s)", recOff.Code, recOff.Body.String())
	}
	var respOff CrossHarnessResponse
	if err := json.Unmarshal(recOff.Body.Bytes(), &respOff); err != nil {
		t.Fatal(err)
	}
	if respOff.OptInEnabled || respOff.TotalSessions != 0 {
		t.Fatalf("expected 0 sessions with opt_in=false, got opt_in=%v total=%d", respOff.OptInEnabled, respOff.TotalSessions)
	}

	// 2. With opt_in=true, both snake_case Pincher sessions decode completely and redact all secrets.
	recOn := httptest.NewRecorder()
	h.ServeHTTP(recOn, localRequest(http.MethodGet, "/api/v1/sessions/cross-harness?repo=darkmatter&opt_in=true&rev="+head, nil))
	if recOn.Code != http.StatusOK {
		t.Fatalf("GET opt_in=true = %d (%s)", recOn.Code, recOn.Body.String())
	}
	body := recOn.Body.String()
	for _, secret := range []string{
		"SNAKE_RAW_CONV_SECRET_DO_NOT_LEAK",
		"SNAKE_HIDDEN_THOUGHT_DO_NOT_LEAK",
		"SNAKE_SPAN_PROMPT_DO_NOT_LEAK",
		syntheticGHToken,
	} {
		if strings.Contains(body, secret) {
			t.Fatalf("snake_case pincher observation leaked secret %q", secret)
		}
	}

	var respOn CrossHarnessResponse
	if err := json.Unmarshal(recOn.Body.Bytes(), &respOn); err != nil {
		t.Fatal(err)
	}
	if respOn.TotalSessions != 2 {
		t.Fatalf("expected 2 snake_case sessions, got %d", respOn.TotalSessions)
	}
	byID := map[string]CrossHarnessSession{}
	for _, s := range respOn.Sessions {
		byID[s.SessionID] = s
	}

	bound, ok := byID["pincher_snake_01"]
	if !ok {
		t.Fatalf("pincher_snake_01 session_id lost during snake_case unmarshal: %+v", respOn.Sessions)
	}
	if bound.TaskID != "T-128" || bound.ObservedRevision != head || bound.RevisionMatch != "exact" || bound.BindingState != "bound_verified" {
		t.Fatalf("snake_case binding metadata lost: task=%q obsRev=%q revMatch=%q binding=%q", bound.TaskID, bound.ObservedRevision, bound.RevisionMatch, bound.BindingState)
	}
	if bound.Usage.CostBasis != "included_subscription" {
		t.Fatalf("expected cost_basis=included_subscription, got %q", bound.Usage.CostBasis)
	}
	if bound.Usage.InputTokens.Value == nil || *bound.Usage.InputTokens.Value != 3200 {
		t.Fatalf("expected input_tokens=3200, got %+v", bound.Usage.InputTokens)
	}
	if bound.Usage.DurationMs.Value == nil || *bound.Usage.DurationMs.Value != 1500 {
		t.Fatalf("expected leaf-only duration_ms=1500 without double-counting parent rollup, got %+v", bound.Usage.DurationMs)
	}
	if len(bound.Spans) != 2 || bound.Spans[0].DurationMs.Value == nil || *bound.Spans[0].DurationMs.Value != 4000 || bound.Spans[1].DurationMs.Value == nil || *bound.Spans[1].DurationMs.Value != 1500 {
		t.Fatalf("expected parent duration 4000 and child duration 1500 preserved on spans, got %+v", bound.Spans)
	}
	if bound.Usage.CostUSD.Value != nil || bound.Usage.CostUSD.Status != "unknown" {
		t.Fatalf("expected unknown cost_usd (nil), got %+v", bound.Usage.CostUSD)
	}
	if bound.SecretsRedacted < 4 {
		t.Fatalf("expected secrets_redacted >= 4 (raw_conversation + hidden_reasoning + raw_prompt + ghp token), got %d", bound.SecretsRedacted)
	}
	if !strings.HasPrefix(bound.StableRef, "dm-ref:v1:") {
		t.Fatalf("expected redacted stable_ref, got %q", bound.StableRef)
	}
	if len(bound.Spans) != 2 || bound.Spans[1].SpanID != "sp_child" || bound.Spans[1].ParentSpanID != "sp_root" || bound.Spans[1].Depth != 1 {
		t.Fatalf("expected causal parent/child depth=1 on sp_child, got %+v", bound.Spans)
	}

	unk, ok := byID["pincher_unknown_cost_02"]
	if !ok {
		t.Fatalf("pincher_unknown_cost_02 missing: %+v", respOn.Sessions)
	}
	if unk.BindingState != "unbound_external" || unk.Freshness != "stale" || unk.Usage.CostUSD.Value != nil || unk.Usage.CostUSD.Status != "unknown" || unk.Usage.DurationMs.Value != nil {
		t.Fatalf("unknown/stale session must keep nil values and unbound_external state: %+v", unk)
	}
}
