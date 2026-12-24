package server

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/DecapodLabs/darkmatter/internal/manifold"
	"github.com/DecapodLabs/darkmatter/internal/sdlc"
	"github.com/DecapodLabs/darkmatter/internal/sdlc/connectors"
	"github.com/DecapodLabs/darkmatter/internal/vaultbridge"
)

type sourceDiagEnvelope struct {
	Error         string               `json:"error"`
	Message       string               `json:"message"`
	CorrelationID string               `json:"correlation_id"`
	Diagnostic    sourceReadDiagnostic `json:"diagnostic"`
}

func decodeSourceDiagError(t *testing.T, rec *httptest.ResponseRecorder) sourceDiagEnvelope {
	t.Helper()
	var env sourceDiagEnvelope
	if err := json.Unmarshal(rec.Body.Bytes(), &env); err != nil {
		t.Fatalf("decode diagnostic error (%d): %v body=%s", rec.Code, err, rec.Body.String())
	}
	if env.CorrelationID == "" || env.Diagnostic.CorrelationID == "" {
		t.Fatalf("expected correlation_id in error body, got %+v", env)
	}
	if hdr := rec.Header().Get("X-Darkmatter-Correlation-Id"); hdr != env.CorrelationID {
		t.Fatalf("header X-Darkmatter-Correlation-Id=%q != body correlation_id=%q", hdr, env.CorrelationID)
	}
	return env
}

func TestSourceDiagnostics135_LocalAndHostedReplayMatrix(t *testing.T) {
	manifold.ResetCodebaseCaches()
	manifold.ResetWorkspaceInspectCaches()

	dir := filepath.Join(t.TempDir(), "repo-alpha")
	runCapsulesHandlerTestGit(t, filepath.Dir(dir), "init", "-b", "main", dir)
	fixtureSource := "package core\n\n// PinMarker marks line 3.\nfunc PinMarker() string { return \"exact-line-4\" }\n"
	writeServerTestFile(t, filepath.Join(dir, "internal/core/pin.go"), fixtureSource)
	runCapsulesHandlerTestGit(t, dir, "add", ".")
	runCapsulesHandlerTestGit(t, dir, "commit", "-m", "initial commit")
	parentSHA := runCapsulesHandlerTestGit(t, dir, "rev-parse", "HEAD")

	fixtureSourceV2 := "package core\n\n// PinMarker marks line 3.\nfunc PinMarker() string { return \"exact-line-4-v2\" }\nfunc SecondLine() int { return 5 }\n"
	writeServerTestFile(t, filepath.Join(dir, "internal/core/pin.go"), fixtureSourceV2)
	runCapsulesHandlerTestGit(t, dir, "add", ".")
	runCapsulesHandlerTestGit(t, dir, "commit", "-m", "update pin")
	headSHA := runCapsulesHandlerTestGit(t, dir, "rev-parse", "HEAD")

	prov := &workspaceInspectLiveTestProvider{repoRoot: dir}
	localHandler := NewHandler(Options{Provider: prov, Version: "5.2.11-test"})

	// 1. Valid 200 (local): file source, line identity, tree listing, revision comparison, and correlation header.
	req := localRequest(http.MethodGet, "/api/codebase/v1/source?path=internal/core/pin.go&rev="+headSHA+"&line=4", nil)
	req.Header.Set("X-Darkmatter-Correlation-Id", "corr-135-valid-200")
	rec := httptest.NewRecorder()
	localHandler.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("valid 200 source failed: %d %s", rec.Code, rec.Body.String())
	}
	if got := rec.Header().Get("X-Darkmatter-Correlation-Id"); got != "corr-135-valid-200" {
		t.Fatalf("expected echoed correlation ID, got %q", got)
	}
	var srcResp manifold.WorkspaceSourceResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &srcResp); err != nil {
		t.Fatalf("decode source response: %v", err)
	}
	if srcResp.Revision != headSHA || srcResp.FocusLine != 4 || srcResp.StartLine != 1 {
		t.Fatalf("unexpected source identity: rev=%s focus=%d start=%d", srcResp.Revision, srcResp.FocusLine, srcResp.StartLine)
	}
	lines := strings.Split(srcResp.Content, "\n")
	if len(lines) < 4 || !strings.Contains(lines[3], "exact-line-4-v2") {
		t.Fatalf("line 4 mismatch: %q", srcResp.Content)
	}

	// Valid tree listing at headSHA
	rec = httptest.NewRecorder()
	localHandler.ServeHTTP(rec, localRequest(http.MethodGet, "/api/codebase/v1/git/tree?rev="+headSHA+"&path=internal/core", nil))
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "pin.go") {
		t.Fatalf("valid 200 tree failed: %d %s", rec.Code, rec.Body.String())
	}

	// Valid revision comparison
	rec = httptest.NewRecorder()
	localHandler.ServeHTTP(rec, localRequest(http.MethodGet, "/api/codebase/v1/diff?sha="+headSHA+"&parent="+parentSHA, nil))
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "exact-line-4-v2") {
		t.Fatalf("valid 200 diff failed: %d %s", rec.Code, rec.Body.String())
	}

	// 2. Missing revision (404 not_found, non-retryable, redacted diagnostic)
	missingSHA := "deadbeefdeadbeefdeadbeefdeadbeefdeadbeef"
	rec = httptest.NewRecorder()
	localHandler.ServeHTTP(rec, localRequest(http.MethodGet, "/api/codebase/v1/source?path=internal/core/pin.go&rev="+missingSHA, nil))
	if rec.Code != http.StatusNotFound {
		t.Fatalf("missing rev expected 404, got %d: %s", rec.Code, rec.Body.String())
	}
	env := decodeSourceDiagError(t, rec)
	if env.Diagnostic.Classification != sourceClassNotFound || env.Diagnostic.Retryable || env.Diagnostic.RequestClass != "source_file" || env.Diagnostic.HTTPStatus != 404 {
		t.Fatalf("unexpected missing rev diagnostic: %+v", env.Diagnostic)
	}

	// 3. 404/422: missing file (404 not_found) and semantic 422 (tree on blob path + diff with non-parent SHA)
	rec = httptest.NewRecorder()
	localHandler.ServeHTTP(rec, localRequest(http.MethodGet, "/api/codebase/v1/git/tree?rev="+headSHA+"&path=internal/core/pin.go", nil))
	if rec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("tree on blob path expected 422, got %d: %s", rec.Code, rec.Body.String())
	}
	env422Tree := decodeSourceDiagError(t, rec)
	if env422Tree.Diagnostic.Classification != sourceClassInvalidInput || env422Tree.Diagnostic.Retryable || env422Tree.Diagnostic.RequestClass != "source_tree" || env422Tree.Diagnostic.HTTPStatus != 422 {
		t.Fatalf("unexpected 422 tree diagnostic: %+v", env422Tree.Diagnostic)
	}

	rec = httptest.NewRecorder()
	localHandler.ServeHTTP(rec, localRequest(http.MethodGet, "/api/codebase/v1/diff?sha="+headSHA+"&parent="+missingSHA, nil))
	if rec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("diff with non-parent SHA expected 422, got %d: %s", rec.Code, rec.Body.String())
	}
	env422Diff := decodeSourceDiagError(t, rec)
	if env422Diff.Diagnostic.Classification != sourceClassInvalidInput || env422Diff.Diagnostic.Retryable || env422Diff.Diagnostic.RequestClass != "revision_compare" || env422Diff.Diagnostic.HTTPStatus != 422 {
		t.Fatalf("unexpected 422 diff diagnostic: %+v", env422Diff.Diagnostic)
	}

	// 4. Timeout (context.DeadlineExceeded -> 504 unavailable, retryable=true)
	timeoutCtx, cancel := context.WithDeadline(context.Background(), time.Now().Add(-time.Second))
	defer cancel()
	timeoutReq := localRequest(http.MethodGet, "/api/codebase/v1/source?path=internal/core/pin.go&rev="+headSHA, nil).WithContext(timeoutCtx)
	rec = httptest.NewRecorder()
	localHandler.ServeHTTP(rec, timeoutReq)
	if rec.Code != http.StatusGatewayTimeout {
		t.Fatalf("timeout source expected 504, got %d: %s", rec.Code, rec.Body.String())
	}
	envTimeout := decodeSourceDiagError(t, rec)
	if envTimeout.Diagnostic.Classification != sourceClassUnavailable || !envTimeout.Diagnostic.Retryable || envTimeout.Diagnostic.HTTPStatus != 504 {
		t.Fatalf("unexpected timeout diagnostic: %+v", envTimeout.Diagnostic)
	}

	// 5. Actions / upstream 404, 422, 429, 401, 403, timeout classification (no false AuthStatusUnconfigured)
	for _, tc := range []struct {
		name       string
		status     int
		err        error
		wantHealth sdlc.HealthState
		wantAuth   vaultbridge.AuthStatus
	}{
		{"actions_404_not_auth", http.StatusNotFound, nil, sdlc.HealthDegraded, vaultbridge.AuthStatusAuthenticatedSSO},
		{"actions_422_not_auth", http.StatusUnprocessableEntity, nil, sdlc.HealthDegraded, vaultbridge.AuthStatusAuthenticatedSSO},
		{"actions_429_rate_limit", http.StatusTooManyRequests, nil, sdlc.HealthRateLimited, vaultbridge.AuthStatusAuthenticatedSSO},
		{"actions_401_revoked", http.StatusUnauthorized, nil, sdlc.HealthAuthExpired, vaultbridge.AuthStatusAuthExpired},
		{"actions_403_denied", http.StatusForbidden, nil, sdlc.HealthDegraded, vaultbridge.AuthStatusPermissionDenied},
		{"actions_timeout", 0, context.DeadlineExceeded, sdlc.HealthDegraded, vaultbridge.AuthStatusAuthenticatedSSO},
	} {
		hs, as, _ := connectors.ClassifyUpstreamError(tc.status, tc.err)
		if hs != tc.wantHealth || as != tc.wantAuth {
			t.Fatalf("%s: ClassifyUpstreamError(%d, %v) = (%q, %q), want (%q, %q)", tc.name, tc.status, tc.err, hs, as, tc.wantHealth, tc.wantAuth)
		}
	}

	// 6. Hosted / remote-view revoked access (401/403): existence_redacted=true, zero private repo/ref/path leak!
	rvAuth, err := NewRemoteViewAuthorizer(RemoteViewConfig{
		SchemaVersion: RemoteViewSchemaVersion,
		Enabled:       true,
		AllowedHosts:  []string{"hosted.darkmatter.invalid"},
		Tokens: []RemoteViewTokenSpec{
			{
				TokenID:      "tok-alpha",
				TokenSHA256:  HashRemoteViewToken("dmrv_secret_alpha_135_valid"),
				OrgID:        "org-demo",
				Principal:    "alice",
				AllowedRepos: []string{"default"},
				ExpiresAt:    time.Now().Add(time.Hour),
			},
		},
	})
	if err != nil {
		t.Fatalf("NewRemoteViewAuthorizer: %v", err)
	}
	hostedHandler := NewHandler(Options{
		Provider:   prov,
		Version:    "5.2.11-test",
		RemoteView: rvAuth,
	})

	// Hosted 200 (authorized repo)
	hReq := httptest.NewRequest(http.MethodGet, "/api/codebase/v1/source?path=internal/core/pin.go&rev="+headSHA+"&line=4", nil)
	hReq.Host = "hosted.darkmatter.invalid"
	hReq.RemoteAddr = "198.51.100.10:50000"
	hReq.Header.Set("Authorization", "Bearer dmrv_secret_alpha_135_valid")
	rec = httptest.NewRecorder()
	hostedHandler.ServeHTTP(rec, hReq)
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "exact-line-4-v2") {
		t.Fatalf("hosted valid 200 source failed: %d %s", rec.Code, rec.Body.String())
	}

	// Hosted 401 (revoked/invalid token)
	hReq401 := httptest.NewRequest(http.MethodGet, "/api/codebase/v1/source?repo=private-secret-repo&path=secrets/plan.go&rev="+headSHA, nil)
	hReq401.Host = "hosted.darkmatter.invalid"
	hReq401.RemoteAddr = "198.51.100.10:50001"
	hReq401.Header.Set("Authorization", "Bearer dmrv_revoked_token")
	rec = httptest.NewRecorder()
	hostedHandler.ServeHTTP(rec, hReq401)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("hosted 401 expected, got %d: %s", rec.Code, rec.Body.String())
	}
	env401 := decodeSourceDiagError(t, rec)
	if env401.Diagnostic.Classification != sourceClassInaccessible || !env401.Diagnostic.ExistenceRedacted || env401.Diagnostic.Retryable {
		t.Fatalf("unexpected hosted 401 diagnostic: %+v", env401.Diagnostic)
	}
	if strings.Contains(rec.Body.String(), "private-secret-repo") || strings.Contains(rec.Body.String(), "secrets/plan.go") {
		t.Fatalf("hosted 401 leaked private repo/path: %s", rec.Body.String())
	}

	// Hosted 403 (out-of-scope private repo)
	hReq403 := httptest.NewRequest(http.MethodGet, "/api/codebase/v1/source?repo=private-other-repo&path=internal/secret.go&rev="+headSHA, nil)
	hReq403.Host = "hosted.darkmatter.invalid"
	hReq403.RemoteAddr = "198.51.100.10:50002"
	hReq403.Header.Set("Authorization", "Bearer dmrv_secret_alpha_135_valid")
	rec = httptest.NewRecorder()
	hostedHandler.ServeHTTP(rec, hReq403)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("hosted 403 expected, got %d: %s", rec.Code, rec.Body.String())
	}
	env403 := decodeSourceDiagError(t, rec)
	if env403.Diagnostic.Classification != sourceClassInaccessible || !env403.Diagnostic.ExistenceRedacted || env403.Diagnostic.Retryable {
		t.Fatalf("unexpected hosted 403 diagnostic: %+v", env403.Diagnostic)
	}
	if strings.Contains(rec.Body.String(), "private-other-repo") || strings.Contains(rec.Body.String(), "internal/secret.go") {
		t.Fatalf("hosted 403 leaked private repo/path: %s", rec.Body.String())
	}
}
