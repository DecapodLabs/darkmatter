package amnionbridge

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

type stubAutomationRepoResolver struct {
	roots map[string]string
}

func (s stubAutomationRepoResolver) ResolveRepoRoot(repoID string) (string, bool) {
	v, ok := s.roots[repoID]
	return v, ok
}

func (s stubAutomationRepoResolver) ListRepoRoots() []RepoTarget {
	out := make([]RepoTarget, 0, len(s.roots))
	for id, root := range s.roots {
		out = append(out, RepoTarget{ID: id, RepoRoot: root})
	}
	return out
}

func sampleAutomationRule(repoID string) AutomationRuleConfig {
	return AutomationRuleConfig{
		SchemaVersion:            AutomationRuleSchemaVersion,
		RuleID:                   "rule-gh-issues-optin",
		Version:                  2,
		EffectiveRevision:        "03065f23aa04fda358c802d15f75c8f092920ba8",
		Owner:                    "eng-lead",
		Enabled:                  true,
		LifecycleState:           "active",
		ExplicitAuthorizationRef: "authz:rule-optin-002",
		Source: AutomationSourceSpec{
			Kind:                  "github_issue",
			RepoID:                repoID,
			RepoSlug:              "DecapodLabs/example",
			EventType:             "issues.labeled",
			PollCadenceSeconds:    300,
			ETagOrCursorSupported: true,
			RateLimitBackoff:      true,
			NoIdlePerRepoWorker:   true,
			Filter: AutomationEventFilter{
				Labels:         []string{"decapod-opt-in"},
				OnlyOptInLabel: true,
			},
		},
		Schedule: &AutomationScheduleSpec{
			Timezone:                "UTC",
			CronOrInterval:          "every 5m",
			NextRunAt:               "2026-12-25T09:00:00Z",
			MissedRunPolicy:         "coalesce_latest",
			CoalescingWindowSeconds: 600,
		},
		Execution: AutomationExecutionPolicy{
			AllowedAgentProfile: "managed_agent_oci",
			Concurrency:         1,
			DeadlineSeconds:     900,
			ResourceLimits: AutomationResourceLimits{
				MaxCPUMillis: 2000,
				MaxMemoryMB:  2048,
				MaxDiskMB:    1024,
				MaxCostUSD:   2.5,
			},
			Retry: AutomationRetryPolicy{
				MaxRetries:            1,
				InitialBackoffSeconds: 30,
				MaxBackoffSeconds:     120,
				NoSilentReexecution:   true,
			},
			Escalation: AutomationEscalationPolicy{
				EscalateToOwner: "eng-lead",
				OnBlockerOnly:   true,
			},
		},
	}
}

func TestAutomationPreviewAdverseControls139(t *testing.T) {
	allowed := map[string]bool{"repo-alpha": true}
	rule := sampleAutomationRule("repo-alpha")
	grantTrue := true
	grantFalse := false

	// 1. Valid opt-in event dry-run preview: ZERO dispatch, ZERO writes, ZERO cost, ZERO authority
	okRes := PreviewRuleEvaluation(AutomationPreviewRequest{
		Rule: rule,
		SampleEvent: AutomationSampleEvent{
			EventID:             "evt-100",
			RepoID:              "repo-alpha",
			EventType:           "issues.labeled",
			Labels:              []string{"decapod-opt-in"},
			PayloadSHA256:       "aaaa1111",
			ObservedGrantActive: &grantTrue,
		},
	}, allowed)
	if !okRes.DryRun || okRes.Dispatched || okRes.WritesPerformed != 0 || okRes.EstimatedCostUSD != 0 || okRes.GrantsAuthority {
		t.Fatalf("preview must perform zero dispatch/write/cost/authority: %+v", okRes)
	}
	if okRes.Decision != "would_emit_candidate_intent" || !okRes.WouldEmitIntent || okRes.LocalSchedulerCreated || okRes.LocalTaskStoreCreated {
		t.Fatalf("unexpected valid preview result: %+v", okRes)
	}

	// 2. Duplicate event (exact ID + payload) -> deduplicated, zero re-execution
	dupRes := PreviewRuleEvaluation(AutomationPreviewRequest{
		Rule: rule,
		SampleEvent: AutomationSampleEvent{
			EventID:               "evt-100",
			RepoID:                "repo-alpha",
			Labels:                []string{"decapod-opt-in"},
			PayloadSHA256:         "aaaa1111",
			PriorPayloadByEventID: map[string]string{"evt-100": "aaaa1111"},
			ObservedGrantActive:   &grantTrue,
		},
	}, allowed)
	if dupRes.Decision != "deduplicated_no_reexecution" || !dupRes.DedupApplied || dupRes.WouldEmitIntent || !dupRes.NoSilentReexecution {
		t.Fatalf("duplicate event must deduplicate cleanly without re-execution: %+v", dupRes)
	}

	// 3. Changed payload on same event_id -> flagged explicitly, never silently replayed
	chgRes := PreviewRuleEvaluation(AutomationPreviewRequest{
		Rule: rule,
		SampleEvent: AutomationSampleEvent{
			EventID:               "evt-100",
			RepoID:                "repo-alpha",
			Labels:                []string{"decapod-opt-in"},
			PayloadSHA256:         "bbbb2222",
			PriorPayloadByEventID: map[string]string{"evt-100": "aaaa1111"},
			ObservedGrantActive:   &grantTrue,
		},
	}, allowed)
	if chgRes.Decision != "changed_payload_requires_fresh_admission" || !chgRes.PayloadChanged || chgRes.WouldEmitIntent {
		t.Fatalf("changed payload must require fresh admission: %+v", chgRes)
	}

	// 4. Revoked grant -> blocked, rule inert
	revRes := PreviewRuleEvaluation(AutomationPreviewRequest{
		Rule: rule,
		SampleEvent: AutomationSampleEvent{
			EventID:             "evt-101",
			RepoID:              "repo-alpha",
			Labels:              []string{"decapod-opt-in"},
			ObservedGrantActive: &grantFalse,
		},
	}, allowed)
	if revRes.Decision != "blocked_revoked_grant" || revRes.WouldEmitIntent {
		t.Fatalf("revoked grant must block inertly: %+v", revRes)
	}

	// 5. Wrong repo -> rejected fail-closed
	wrongRepoRes := PreviewRuleEvaluation(AutomationPreviewRequest{
		Rule: rule,
		SampleEvent: AutomationSampleEvent{
			EventID:             "evt-102",
			RepoID:              "repo-beta",
			Labels:              []string{"decapod-opt-in"},
			ObservedGrantActive: &grantTrue,
		},
	}, allowed)
	if wrongRepoRes.Decision != "rejected_wrong_repo" || wrongRepoRes.WouldEmitIntent {
		t.Fatalf("wrong repo must reject fail-closed: %+v", wrongRepoRes)
	}

	// 6. Concurrent service contention -> deferred cleanly
	concRes := PreviewRuleEvaluation(AutomationPreviewRequest{
		Rule: rule,
		SampleEvent: AutomationSampleEvent{
			EventID:              "evt-103",
			RepoID:               "repo-alpha",
			Labels:               []string{"decapod-opt-in"},
			ActiveConcurrentRuns: 1,
			ObservedGrantActive:  &grantTrue,
		},
	}, allowed)
	if concRes.Decision != "deferred_concurrency_contention" || concRes.WouldEmitIntent {
		t.Fatalf("concurrent service contention must defer: %+v", concRes)
	}

	// 7. Failure with max_retries=0 -> no silent re-execution
	noRetryRule := rule
	noRetryRule.Execution.Retry.MaxRetries = 0
	failRes := PreviewRuleEvaluation(AutomationPreviewRequest{
		Rule: noRetryRule,
		SampleEvent: AutomationSampleEvent{
			EventID:             "evt-104",
			RepoID:              "repo-alpha",
			Labels:              []string{"decapod-opt-in"},
			PriorAttemptFailed:  true,
			ObservedGrantActive: &grantTrue,
		},
	}, allowed)
	if failRes.Decision != "blocked_prior_failure_no_silent_reexecution" || failRes.WouldEmitIntent {
		t.Fatalf("prior failure with zero retries must block silent re-execution: %+v", failRes)
	}

	// 8. Deliberate pause and cancel -> inert with zero silent re-execution
	for _, st := range []string{"paused", "cancelled"} {
		inactive := rule
		inactive.Enabled = false
		inactive.LifecycleState = st
		res := PreviewRuleEvaluation(AutomationPreviewRequest{
			Rule: inactive,
			SampleEvent: AutomationSampleEvent{
				EventID:             "evt-105",
				RepoID:              "repo-alpha",
				Labels:              []string{"decapod-opt-in"},
				ObservedGrantActive: &grantTrue,
			},
		}, allowed)
		if res.Decision != "inert_rule_"+st || res.WouldEmitIntent {
			t.Fatalf("deliberate %s rule must stay inert: %+v", st, res)
		}
	}

	// 9. UI closure vs host shutdown catch-up distinction
	uiClosedRes := PreviewRuleEvaluation(AutomationPreviewRequest{
		Rule: rule,
		SampleEvent: AutomationSampleEvent{
			EventID:                  "evt-106",
			RepoID:                   "repo-alpha",
			Labels:                   []string{"decapod-opt-in"},
			UIClosedDuringWindow:     true,
			HostShutdownDuringWindow: false,
			ObservedGrantActive:      &grantTrue,
		},
	}, allowed)
	if uiClosedRes.UIClosureImpact != "ui_closed_service_unaffected" || uiClosedRes.HostShutdownCatchUpMode != "" || !uiClosedRes.WouldEmitIntent {
		t.Fatalf("UI closure alone must not trigger shutdown catch-up: %+v", uiClosedRes)
	}

	hostOfflineRes := PreviewRuleEvaluation(AutomationPreviewRequest{
		Rule: rule,
		SampleEvent: AutomationSampleEvent{
			EventID:                  "evt-107",
			RepoID:                   "repo-alpha",
			Labels:                   []string{"decapod-opt-in"},
			HostShutdownDuringWindow: true,
			HostResumedAt:            "",
			ObservedGrantActive:      &grantTrue,
		},
	}, allowed)
	if hostOfflineRes.Decision != "deferred_host_offline" || hostOfflineRes.WouldEmitIntent {
		t.Fatalf("host offline without resume must defer catch-up: %+v", hostOfflineRes)
	}

	hostResumeRes := PreviewRuleEvaluation(AutomationPreviewRequest{
		Rule: rule,
		SampleEvent: AutomationSampleEvent{
			EventID:                  "evt-108",
			RepoID:                   "repo-alpha",
			Labels:                   []string{"decapod-opt-in"},
			HostShutdownDuringWindow: true,
			HostResumedAt:            "2026-12-25T08:00:00Z",
			ObservedGrantActive:      &grantTrue,
		},
	}, allowed)
	if hostResumeRes.HostShutdownCatchUpMode != "coalesce_latest_on_host_resume" || !hostResumeRes.WouldEmitIntent {
		t.Fatalf("host resume must qualify coalesced catch-up: %+v", hostResumeRes)
	}
}

func TestScopedPrerequisiteResolutionRejections139(t *testing.T) {
	now := time.Date(2026, 12, 25, 10, 0, 0, 0, time.UTC)
	spec := ScopedPrerequisiteSpec{
		PrerequisiteID:      "prereq-creds-01",
		Kind:                "external_credentials",
		RepoID:              "repo-alpha",
		TaskID:              "task-139",
		ExpectedRevisionSHA: "03065f23aa04",
		Scope:               "github:disposable-pr-target",
		ExpiresAt:           now.Add(15 * time.Minute),
		SeenReplyIDs:        []string{"reply-old-001"},
	}

	// Exact valid match resolves ONLY scoped prerequisite, zero blanket/execution/verification authority
	okDec := EvaluateScopedPrerequisiteResolution(spec, PrerequisiteResolutionRequest{
		ReplyID:        "reply-002",
		PrerequisiteID: "prereq-creds-01",
		RepoID:         "repo-alpha",
		TaskID:         "task-139",
		RevisionSHA:    "03065f23aa04",
		Scope:          "github:disposable-pr-target",
		Actor:          "human-owner",
	}, now)
	if !okDec.Accepted || !okDec.ResolvedScopeOnly || okDec.GrantsBlanketAuthority || okDec.GrantsExecutionAuthority || okDec.GrantsVerificationAuthority {
		t.Fatalf("valid scoped prerequisite must resolve exact scope only with zero authority minting: %+v", okDec)
	}

	// Wrong prerequisite ID
	wrongID := EvaluateScopedPrerequisiteResolution(spec, PrerequisiteResolutionRequest{
		ReplyID: "reply-003", PrerequisiteID: "prereq-other", RepoID: "repo-alpha", TaskID: "task-139",
		RevisionSHA: "03065f23aa04", Scope: "github:disposable-pr-target", Actor: "human-owner",
	}, now)
	if wrongID.Accepted || wrongID.Code != "rejected_wrong_prerequisite" {
		t.Fatalf("expected rejected_wrong_prerequisite, got %+v", wrongID)
	}

	// Duplicate reply ID
	dupReply := EvaluateScopedPrerequisiteResolution(spec, PrerequisiteResolutionRequest{
		ReplyID: "reply-old-001", PrerequisiteID: "prereq-creds-01", RepoID: "repo-alpha", TaskID: "task-139",
		RevisionSHA: "03065f23aa04", Scope: "github:disposable-pr-target", Actor: "human-owner",
	}, now)
	if dupReply.Accepted || dupReply.Code != "rejected_duplicate_reply" {
		t.Fatalf("expected rejected_duplicate_reply, got %+v", dupReply)
	}

	// Stale/expired prerequisite
	stale := EvaluateScopedPrerequisiteResolution(spec, PrerequisiteResolutionRequest{
		ReplyID: "reply-004", PrerequisiteID: "prereq-creds-01", RepoID: "repo-alpha", TaskID: "task-139",
		RevisionSHA: "03065f23aa04", Scope: "github:disposable-pr-target", Actor: "human-owner",
	}, now.Add(30*time.Minute))
	if stale.Accepted || stale.Code != "rejected_stale_prerequisite" {
		t.Fatalf("expected rejected_stale_prerequisite, got %+v", stale)
	}

	// Scope drift
	scopeDrift := EvaluateScopedPrerequisiteResolution(spec, PrerequisiteResolutionRequest{
		ReplyID: "reply-005", PrerequisiteID: "prereq-creds-01", RepoID: "repo-alpha", TaskID: "task-139",
		RevisionSHA: "03065f23aa04", Scope: "github:production-main", Actor: "human-owner",
	}, now)
	if scopeDrift.Accepted || scopeDrift.Code != "rejected_scope_drift" {
		t.Fatalf("expected rejected_scope_drift, got %+v", scopeDrift)
	}

	// Revision drift
	revDrift := EvaluateScopedPrerequisiteResolution(spec, PrerequisiteResolutionRequest{
		ReplyID: "reply-006", PrerequisiteID: "prereq-creds-01", RepoID: "repo-alpha", TaskID: "task-139",
		RevisionSHA: "deadbeef9999", Scope: "github:disposable-pr-target", Actor: "human-owner",
	}, now)
	if revDrift.Accepted || revDrift.Code != "rejected_revision_drift" {
		t.Fatalf("expected rejected_revision_drift, got %+v", revDrift)
	}

	// Attempt to claim blanket or verification authority
	blanket := EvaluateScopedPrerequisiteResolution(spec, PrerequisiteResolutionRequest{
		ReplyID: "reply-007", PrerequisiteID: "prereq-creds-01", RepoID: "repo-alpha", TaskID: "task-139",
		RevisionSHA: "03065f23aa04", Scope: "github:disposable-pr-target", Actor: "human-owner",
		RequestVerificationAuthority: true,
	}, now)
	if blanket.Accepted || blanket.Code != "rejected_blanket_authority_forbidden" {
		t.Fatalf("expected rejected_blanket_authority_forbidden, got %+v", blanket)
	}
}

func TestAutomationProxyHTTPFailClosedAndTokenAuth139(t *testing.T) {
	repoDir := t.TempDir()
	bridge, err := New(Options{
		RepoResolver: stubAutomationRepoResolver{roots: map[string]string{"repo-alpha": repoDir}},
	})
	if err != nil {
		t.Fatalf("New bridge: %v", err)
	}
	defer bridge.Close()

	// Missing X-Amnion-Token MUST fail 401
	unauthRec := httptest.NewRecorder()
	unauthReq := httptest.NewRequest(http.MethodGet, "http://127.0.0.1:3000/api/amnion/v1/automation/rules?repo=repo-alpha", nil)
	unauthReq.Host = "127.0.0.1:3000"
	bridge.ServeHTTP(unauthRec, unauthReq)
	if unauthRec.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 without X-Amnion-Token, got %d", unauthRec.Code)
	}

	// Dry-run preview works cleanly with valid token and performs zero dispatch/writes
	previewBody, _ := json.Marshal(AutomationPreviewRequest{
		Rule: sampleAutomationRule("repo-alpha"),
		SampleEvent: AutomationSampleEvent{
			EventID: "evt-http-1",
			RepoID:  "repo-alpha",
			Labels:  []string{"decapod-opt-in"},
		},
	})
	prevRec := httptest.NewRecorder()
	prevReq := httptest.NewRequest(http.MethodPost, "http://127.0.0.1:3000/api/amnion/v1/automation/preview", bytes.NewReader(previewBody))
	prevReq.Host = "127.0.0.1:3000"
	prevReq.Header.Set(SessionTokenHeader, bridge.sessionToken)
	bridge.ServeHTTP(prevRec, prevReq)
	if prevRec.Code != http.StatusOK {
		t.Fatalf("preview expected 200, got %d: %s", prevRec.Code, prevRec.Body.String())
	}
	var prevRes AutomationPreviewResult
	if err := json.Unmarshal(prevRec.Body.Bytes(), &prevRes); err != nil {
		t.Fatal(err)
	}
	if !prevRes.DryRun || prevRes.Dispatched || prevRes.Decision != "would_emit_candidate_intent" {
		t.Fatalf("unexpected HTTP preview response: %+v", prevRes)
	}

	// Upstream Pincher absent -> rules/occurrences/pause fail closed cleanly (503 unavailable, zero local scheduler)
	for _, tc := range []struct {
		method string
		path   string
		body   string
	}{
		{http.MethodGet, "/api/amnion/v1/automation/rules?repo=repo-alpha", ""},
		{http.MethodGet, "/api/amnion/v1/automation/occurrences?repo=repo-alpha", ""},
		{http.MethodPost, "/api/amnion/v1/automation/rules/rule-1/pause", `{"repo_id":"repo-alpha","expected_version":1,"actor":"eng-lead","reason":"maintenance"}`},
	} {
		rec := httptest.NewRecorder()
		req := httptest.NewRequest(tc.method, "http://127.0.0.1:3000"+tc.path, strings.NewReader(tc.body))
		req.Host = "127.0.0.1:3000"
		req.Header.Set(SessionTokenHeader, bridge.sessionToken)
		bridge.ServeHTTP(rec, req)
		if rec.Code != http.StatusServiceUnavailable {
			t.Fatalf("%s %s expected 503 unavailable when Pincher absent, got %d: %s", tc.method, tc.path, rec.Code, rec.Body.String())
		}
		var body map[string]any
		if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
			t.Fatal(err)
		}
		if body["status"] != "unavailable" || body["local_scheduler_created"] != false || body["local_task_store_created"] != false || body["grants_authority"] != false {
			t.Fatalf("fail-closed invariants violated on %s: %+v", tc.path, body)
		}
	}

	// Mock upstream returning 404 (unsupported endpoint) -> proxy reports 501 unsupported cleanly
	mockUpstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasPrefix(r.URL.Path, "/v1/automation/occurrences") {
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"schema_version":"darkmatter.automation_occurrence.v1","rule_id":"rule-1","repo_id":"repo-alpha","availability":"available","grants_authority":true,"actual_run":{"run_id":"run-1","state":"exited","proves_verification":true},"independent_verification":{"status":"unverified"}}`))
			return
		}
		w.WriteHeader(http.StatusNotFound)
	}))
	defer mockUpstream.Close()

	bridge.child = &childRuntime{
		baseURL:     mockUpstream.URL,
		bearerToken: "test-bearer",
		done:        make(chan struct{}),
	}

	unsupRec := httptest.NewRecorder()
	unsupReq := httptest.NewRequest(http.MethodGet, "http://127.0.0.1:3000/api/amnion/v1/automation/rules?repo=repo-alpha", nil)
	unsupReq.Host = "127.0.0.1:3000"
	unsupReq.Header.Set(SessionTokenHeader, bridge.sessionToken)
	bridge.ServeHTTP(unsupRec, unsupReq)
	if unsupRec.Code != http.StatusNotImplemented {
		t.Fatalf("expected 501 unsupported when upstream lacks route, got %d: %s", unsupRec.Code, unsupRec.Body.String())
	}

	// Mock upstream returning occurrence with forged grants_authority/proves_verification -> normalized fail-closed
	occRec := httptest.NewRecorder()
	occReq := httptest.NewRequest(http.MethodGet, "http://127.0.0.1:3000/api/amnion/v1/automation/occurrences?repo=repo-alpha", nil)
	occReq.Host = "127.0.0.1:3000"
	occReq.Header.Set(SessionTokenHeader, bridge.sessionToken)
	bridge.ServeHTTP(occRec, occReq)
	if occRec.Code != http.StatusOK {
		t.Fatalf("occurrences expected 200, got %d: %s", occRec.Code, occRec.Body.String())
	}
	var occObj map[string]any
	if err := json.Unmarshal(occRec.Body.Bytes(), &occObj); err != nil {
		t.Fatal(err)
	}
	if occObj["grants_authority"] != false {
		t.Fatalf("normalized occurrence must force grants_authority=false: %+v", occObj)
	}
	if runObj, _ := occObj["actual_run"].(map[string]any); runObj["proves_verification"] != false {
		t.Fatalf("actual_run must force proves_verification=false: %+v", occObj)
	}
}
