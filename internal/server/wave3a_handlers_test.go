package server

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/DecapodLabs/darkmatter/internal/constellation"
	"github.com/DecapodLabs/darkmatter/internal/snapshot"
	"github.com/DecapodLabs/darkmatter/internal/sqliteadapter"
)

func runTestGitCmd(t *testing.T, dir string, args ...string) {
	t.Helper()
	cmd := exec.Command("git", append([]string{"-C", dir}, args...)...)
	cmd.Env = append(os.Environ(),
		"GIT_AUTHOR_NAME=Darkmatter Test",
		"GIT_AUTHOR_EMAIL=test@example.invalid",
		"GIT_COMMITTER_NAME=Darkmatter Test",
		"GIT_COMMITTER_EMAIL=test@example.invalid",
	)
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("git %v failed: %v\n%s", args, err, string(out))
	}
}

func createTempPRGitRepo(t *testing.T, breakingMigration bool, materialSpecUpdate bool) (repoDir string, baseSHA string, candSHA string) {
	t.Helper()
	repoDir = t.TempDir()
	runTestGitCmd(t, repoDir, "init", "-b", "main")

	writeF := func(rel, content string) {
		full := filepath.Join(repoDir, rel)
		if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			t.Fatalf("mkdir %s: %v", rel, err)
		}
		if err := os.WriteFile(full, []byte(content), 0o644); err != nil {
			t.Fatalf("write %s: %v", rel, err)
		}
	}

	writeF("go.mod", "module example.com/demo\n\ngo 1.24\n")
	writeF("internal/core/core.go", "package core\n\nfunc Ping() string { return \"ok\" }\n")
	writeF("internal/api/api.go", "package api\n\nimport \"example.com/demo/internal/core\"\n\nfunc Serve() string { return core.Ping() }\n")
	writeF("cmd/app/main.go", "package main\n\nimport \"example.com/demo/internal/api\"\n\nfunc main() { _ = api.Serve() }\n")
	writeF(".decapod/managed/specs/INTENT.md", "<!-- decapod-fingerprint: 1111 -->\n# Intent\nOriginal baseline intent prose.\n")
	writeF(".decapod/governance.json", `{"sections":{"trajectory":{"run_id":"run_base","inspected_files":["internal/core/core.go"],"modified_files":["internal/core/core.go"],"proof_status":"no_checks_run"}}}`)

	runTestGitCmd(t, repoDir, "add", "-A")
	runTestGitCmd(t, repoDir, "commit", "-m", "chore: initial baseline")
	outBase, _ := exec.Command("git", "-C", repoDir, "rev-parse", "HEAD").Output()
	baseSHA = strings.TrimSpace(string(outBase))

	runTestGitCmd(t, repoDir, "checkout", "-b", "agent/w3a/candidate")
	writeF("internal/core/core.go", "package core\n\nfunc Ping() string { return \"ok-v2\" }\n")
	writeF("infra/main.tf", "resource \"null_resource\" \"core\" {}\n")
	if breakingMigration {
		writeF("migrations/0002_drop_legacy.sql", "DROP TABLE legacy_sessions;\n")
	} else {
		writeF("migrations/0002_add_idx.sql", "CREATE INDEX CONCURRENTLY idx_sessions ON sessions(id);\n")
	}
	if materialSpecUpdate {
		writeF(".decapod/managed/specs/INTENT.md", "<!-- decapod-fingerprint: 2222 -->\n# Intent\nUpdated material intent describing Ping v2 behavior.\n")
	} else {

		writeF(".decapod/managed/specs/INTENT.md", "<!-- decapod-fingerprint: 2222 -->\n# Intent\nOriginal baseline intent prose.\n")
	}
	writeF(".decapod/governance.json", `{
		"sections": {
			"validation": {"status": "passed", "candidate_sha": "`+baseSHA+`", "receipt_id": "val_stale_base"},
			"trajectory": {
				"run_id": "run_cand_1",
				"inspected_files": ["internal/core/core.go"],
				"modified_files": ["internal/core/core.go", "infra/main.tf"],
				"proof_status": "partial",
				"unresolved_assumptions": ["confirm migration window"]
			}
		}
	}`)

	runTestGitCmd(t, repoDir, "add", "-A")
	runTestGitCmd(t, repoDir, "commit", "-m", "feat: candidate update")
	outCand, _ := exec.Command("git", "-C", repoDir, "rev-parse", "HEAD").Output()
	candSHA = strings.TrimSpace(string(outCand))
	return repoDir, baseSHA, candSHA
}

func TestWorkbenchPR_RealGitBlastRadiusSpecDiffProofsAndZeroSecretGate(t *testing.T) {

	repoDir, baseSHA, candSHA := createTempPRGitRepo(t, true, false)
	h := NewHandler(Options{Provider: &SQLiteProvider{Reader: sqliteadapter.New(repoDir)}})

	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/api/v1/workbench/pr?base="+baseSHA+"&candidate="+candSHA+"&disposition=Approve", nil)
	req.Host = "127.0.0.1:3000"
	h.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("GET /api/v1/workbench/pr expected 200, got %d (%s)", rec.Code, rec.Body.String())
	}
	if rec.Header().Get("X-Darkmatter-Secret-Gate") != "enforced" {
		t.Fatalf("expected X-Darkmatter-Secret-Gate=enforced, got %q", rec.Header().Get("X-Darkmatter-Secret-Gate"))
	}
	if rec.Header().Get("Cache-Control") != "no-store" {
		t.Fatalf("expected Cache-Control=no-store, got %q", rec.Header().Get("Cache-Control"))
	}

	var resp WorkbenchPRResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatalf("decode workbench response: %v", err)
	}
	if resp.SchemaVersion != WorkbenchPRSchemaVersion || !resp.ReadOnly || resp.GrantsReadiness {
		t.Fatalf("unexpected workbench envelope: %+v", resp)
	}
	if resp.CandidateAnchor.CommitSHA != candSHA || resp.BaseAnchor.CommitSHA != baseSHA {
		t.Fatalf("anchor mismatch: cand=%s base=%s", resp.CandidateAnchor.CommitSHA, resp.BaseAnchor.CommitSHA)
	}
	if resp.CandidateAnchor.HashAlg != "sha1" || resp.CandidateAnchor.Branch != "agent/w3a/candidate" {
		t.Fatalf("unexpected candidate anchor metadata: %+v", resp.CandidateAnchor)
	}

	foundCore := false
	for _, c := range resp.BlastRadius.TouchedComponents {
		if c == "internal/core" {
			foundCore = true
		}
	}
	if !foundCore {
		t.Fatalf("expected internal/core in touched_components, got %v", resp.BlastRadius.TouchedComponents)
	}
	if len(resp.BlastRadius.AffectedMigrations) != 1 || resp.BlastRadius.AffectedMigrations[0].Classification != "breaking_wire_or_lock" {
		t.Fatalf("expected breaking_wire_or_lock migration classification, got %+v", resp.BlastRadius.AffectedMigrations)
	}
	if len(resp.BlastRadius.TrajectoryCoverage.ModifiedWithoutInspection) != 1 || resp.BlastRadius.TrajectoryCoverage.ModifiedWithoutInspection[0] != "infra/main.tf" {
		t.Fatalf("expected infra/main.tf flagged modified_without_inspection, got %+v", resp.BlastRadius.TrajectoryCoverage)
	}

	if resp.LivingSpecs.MaterialChanged || !resp.LivingSpecs.FingerprintOnlyRisk {
		t.Fatalf("expected fingerprint-only spec risk detected (material_changed=false), got %+v", resp.LivingSpecs)
	}

	if resp.ReviewDisposition.BypassesDecapodValidate || resp.ReviewDisposition.GrantsReadiness || !resp.ReviewDisposition.ReadOnlyPreview {
		t.Fatalf("review disposition violated read-only/validation invariants: %+v", resp.ReviewDisposition)
	}
	if !strings.HasPrefix(resp.ReviewDisposition.BindingDigestSHA256, "sha256:") || len(resp.ReviewDisposition.BindingDigestSHA256) != 71 {
		t.Fatalf("expected sha256 binding digest, got %q", resp.ReviewDisposition.BindingDigestSHA256)
	}
	if resp.ReviewDisposition.CanSubmitViaAmnion {
		t.Fatalf("Approve must remain blocked when stale/blockers exist")
	}

	repoDir2, base2, cand2 := createTempPRGitRepo(t, false, true)
	h2 := NewHandler(Options{Provider: &SQLiteProvider{Reader: sqliteadapter.New(repoDir2)}})
	rec2 := httptest.NewRecorder()
	req2 := httptest.NewRequest(http.MethodGet, "/api/v1/workbench/pr?base="+base2+"&candidate="+cand2+"&disposition=RequestRevision", nil)
	req2.Host = "127.0.0.1:3000"
	h2.ServeHTTP(rec2, req2)
	var resp2 WorkbenchPRResponse
	if err := json.Unmarshal(rec2.Body.Bytes(), &resp2); err != nil {
		t.Fatalf("decode resp2: %v", err)
	}
	if !resp2.LivingSpecs.MaterialChanged || resp2.LivingSpecs.FingerprintOnlyRisk {
		t.Fatalf("expected material spec change detected, got %+v", resp2.LivingSpecs)
	}
	if len(resp2.BlastRadius.AffectedMigrations) != 1 || resp2.BlastRadius.AffectedMigrations[0].Classification != "additive_safe" {
		t.Fatalf("expected additive_safe migration, got %+v", resp2.BlastRadius.AffectedMigrations)
	}

	recPost := httptest.NewRecorder()
	reqPost := httptest.NewRequest(http.MethodPost, "/api/v1/workbench/pr", nil)
	reqPost.Host = "127.0.0.1:3000"
	h.ServeHTTP(recPost, reqPost)
	if recPost.Code != http.StatusMethodNotAllowed {
		t.Fatalf("POST /api/v1/workbench/pr expected 405, got %d", recPost.Code)
	}

	recBadDisp := httptest.NewRecorder()
	reqBadDisp := httptest.NewRequest(http.MethodGet, "/api/v1/workbench/pr?disposition=ForceMerge", nil)
	reqBadDisp.Host = "127.0.0.1:3000"
	h.ServeHTTP(recBadDisp, reqBadDisp)
	if recBadDisp.Code != http.StatusBadRequest {
		t.Fatalf("invalid disposition expected 400, got %d", recBadDisp.Code)
	}

	recHead := httptest.NewRecorder()
	reqHead := httptest.NewRequest(http.MethodHead, "/api/v1/workbench/pr", nil)
	reqHead.Host = "127.0.0.1:3000"
	h.ServeHTTP(recHead, reqHead)
	if recHead.Code != http.StatusOK || recHead.Header().Get("X-Darkmatter-Secret-Gate") != "enforced" {
		t.Fatalf("HEAD /api/v1/workbench/pr expected 200+enforced, got %d hdr=%q", recHead.Code, recHead.Header().Get("X-Darkmatter-Secret-Gate"))
	}
}

func TestConstellationEndpoints_BackwardCompatFleetMatrixBlastRadiusAndRemoteScoping(t *testing.T) {

	hFix := NewHandler(Options{Provider: &FixtureProvider{}})
	recDefault := httptest.NewRecorder()
	reqDefault := httptest.NewRequest(http.MethodGet, "/api/v1/constellation", nil)
	reqDefault.Host = "127.0.0.1:3000"
	hFix.ServeHTTP(recDefault, reqDefault)
	if recDefault.Code != http.StatusOK || recDefault.Header().Get("X-Darkmatter-Secret-Gate") != "enforced" {
		t.Fatalf("default /api/v1/constellation expected 200+enforced, got %d", recDefault.Code)
	}
	var vc snapshot.ValidationConstellation
	if err := json.Unmarshal(recDefault.Body.Bytes(), &vc); err != nil || vc.SchemaVersion != snapshot.ValidationConstellationSchemaVersion {
		t.Fatalf("default /api/v1/constellation must preserve Issue #19 schema, got %+v err=%v", vc.SchemaVersion, err)
	}

	for _, ep := range []string{"/api/v1/constellation?scope=company", "/api/v1/constellation/fleet"} {
		rec := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodGet, ep, nil)
		req.Host = "127.0.0.1:3000"
		hFix.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK || rec.Header().Get("X-Darkmatter-Secret-Gate") != "enforced" {
			t.Fatalf("GET %s expected 200+enforced, got %d", ep, rec.Code)
		}
		var fleet constellation.FleetConstellationResponse
		if err := json.Unmarshal(rec.Body.Bytes(), &fleet); err != nil {
			t.Fatalf("decode %s: %v", ep, err)
		}
		if fleet.SchemaVersion != constellation.FleetConstellationSchemaVersion || fleet.AtomicGlobalSnapshot || fleet.GrantsReadiness {
			t.Fatalf("unexpected fleet header from %s: %+v", ep, fleet)
		}
		if len(fleet.Repos) != 3 || len(fleet.Ribbons) != 2 || len(fleet.FleetOverlays) != 5 {
			t.Fatalf("expected 3 repos, 2 ribbons, 5 fleet overlays from %s, got %d/%d/%d", ep, len(fleet.Repos), len(fleet.Ribbons), len(fleet.FleetOverlays))
		}
	}

	recMat := httptest.NewRecorder()
	reqMat := httptest.NewRequest(http.MethodGet, "/api/v1/constellation/matrix", nil)
	reqMat.Host = "127.0.0.1:3000"
	hFix.ServeHTTP(recMat, reqMat)
	if recMat.Code != http.StatusOK || recMat.Header().Get("X-Darkmatter-Secret-Gate") != "enforced" {
		t.Fatalf("GET /api/v1/constellation/matrix expected 200+enforced, got %d", recMat.Code)
	}
	var mat constellation.ReleaseTrainMatrix
	if err := json.Unmarshal(recMat.Body.Bytes(), &mat); err != nil || mat.SchemaVersion != constellation.ConvergenceMatrixSchemaVersion || mat.AtomicGlobalSnapshot {
		t.Fatalf("unexpected matrix payload: %+v err=%v", mat, err)
	}

	recBR := httptest.NewRecorder()
	reqBR := httptest.NewRequest(http.MethodGet, "/api/v1/constellation/blast-radius?repo=control-kernel", nil)
	reqBR.Host = "127.0.0.1:3000"
	hFix.ServeHTTP(recBR, reqBR)
	if recBR.Code != http.StatusOK || recBR.Header().Get("X-Darkmatter-Secret-Gate") != "enforced" {
		t.Fatalf("GET /api/v1/constellation/blast-radius expected 200+enforced, got %d", recBR.Code)
	}
	var br constellation.FleetBlastRadiusResponse
	if err := json.Unmarshal(recBR.Body.Bytes(), &br); err != nil || br.SchemaVersion != constellation.FleetBlastRadiusSchemaVersion || br.TotalAffectedRepos < 1 {
		t.Fatalf("unexpected blast radius: %+v err=%v", br, err)
	}

	rawToken := strings.Join([]string{"dm", "rv", "wave3a", "single", "repo", "fixture", "123456"}, "_")
	rvAuth, err := NewRemoteViewAuthorizer(RemoteViewConfig{
		SchemaVersion: RemoteViewSchemaVersion,
		Enabled:       true,
		OrgID:         "org-acme",
		AllowedHosts:  []string{"darkmatter.acme.internal"},
		Tokens: []RemoteViewTokenSpec{
			{
				TokenID:      "tok-w3a-1",
				Token:        rawToken,
				Principal:    "alice@acme.io",
				OrgID:        "org-acme",
				AllowedRepos: []string{"default"},
				ExpiresAt:    time.Now().UTC().Add(1 * time.Hour),
			},
		},
	})
	if err != nil {
		t.Fatalf("NewRemoteViewAuthorizer: %v", err)
	}
	hRV := NewHandler(Options{
		Provider:   &FixtureProvider{},
		RemoteView: rvAuth,
	})

	recRVFleet := httptest.NewRecorder()
	reqRVFleet := httptest.NewRequest(http.MethodGet, "/api/v1/constellation/fleet", nil)
	reqRVFleet.Host = "darkmatter.acme.internal"
	reqRVFleet.Header.Set("Authorization", "Bearer "+rawToken)
	hRV.ServeHTTP(recRVFleet, reqRVFleet)
	if recRVFleet.Code != http.StatusOK {
		t.Fatalf("remote single-repo constellation expected 200, got %d (%s)", recRVFleet.Code, recRVFleet.Body.String())
	}
	var rvFleet constellation.FleetConstellationResponse
	if err := json.Unmarshal(recRVFleet.Body.Bytes(), &rvFleet); err != nil {
		t.Fatalf("decode remote fleet: %v", err)
	}
	if !rvFleet.RemoteViewReadOnly || !rvFleet.SingleRepoScoped {
		t.Fatalf("expected remote_view_read_only=true and single_repo_scoped=true, got %+v", rvFleet)
	}
	if len(rvFleet.Repos) != 1 || rvFleet.Repos[0].RepoID != "default" || len(rvFleet.Ribbons) != 0 {
		t.Fatalf("single-repo remote view leaked peer repos or ribbons: repos=%+v ribbons=%+v", rvFleet.Repos, rvFleet.Ribbons)
	}
	if strings.Contains(recRVFleet.Body.String(), "control-kernel") || strings.Contains(recRVFleet.Body.String(), "edge-gateway") {
		t.Fatalf("single-repo remote response body leaked unauthorized repo names: %s", recRVFleet.Body.String())
	}

	recRVForb := httptest.NewRecorder()
	reqRVForb := httptest.NewRequest(http.MethodGet, "/api/v1/constellation/fleet?repos=default,control-kernel", nil)
	reqRVForb.Host = "darkmatter.acme.internal"
	reqRVForb.Header.Set("Authorization", "Bearer "+rawToken)
	hRV.ServeHTTP(recRVForb, reqRVForb)
	if recRVForb.Code != http.StatusForbidden {
		t.Fatalf("unauthorized peer repo expected 403, got %d", recRVForb.Code)
	}

	recRVWB := httptest.NewRecorder()
	reqRVWB := httptest.NewRequest(http.MethodGet, "/api/v1/workbench/pr", nil)
	reqRVWB.Host = "darkmatter.acme.internal"
	reqRVWB.Header.Set("Authorization", "Bearer "+rawToken)
	hRV.ServeHTTP(recRVWB, reqRVWB)
	if recRVWB.Code != http.StatusOK {
		t.Fatalf("remote workbench expected 200, got %d (%s)", recRVWB.Code, recRVWB.Body.String())
	}
	var rvWB WorkbenchPRResponse
	if err := json.Unmarshal(recRVWB.Body.Bytes(), &rvWB); err != nil {
		t.Fatalf("decode remote workbench: %v", err)
	}
	if !rvWB.RemoteViewReadOnly || !rvWB.ReviewDisposition.RemoteViewReadOnly || rvWB.ReviewDisposition.CanSubmitViaAmnion {
		t.Fatalf("remote workbench must enforce strict read-only preview: %+v", rvWB.ReviewDisposition)
	}
}

func TestPerspectivePermalinkSanitization_RoundTripAndFailClosedSecrets(t *testing.T) {
	gate := NewZeroSecretGate([]string{"DARKMATTER_SECRET_CANARY_TEST_998877"})
	h := NewHandler(Options{
		Provider:           &FixtureProvider{},
		SecretGateCanaries: []string{"DARKMATTER_SECRET_CANARY_TEST_998877"},
	})

	validRaw := "#dm=v%3D1%26role%3Dsre_oncall%26scale%3Drepo%26repr%3Dmesh%26overlays%3Dalerts%2Cruntime%26repo%3Ddarkmatter%26rev%3DHEAD%26branch%3Dmain%26workbench%3D1"
	parsed, err := SanitizePerspectivePermalink(validRaw, gate)
	if err != nil {
		t.Fatalf("SanitizePerspectivePermalink valid failed: %v", err)
	}
	if parsed.Role != "sre_oncall" || parsed.Repr != "mesh" || !parsed.Workbench || !parsed.SecretFree || len(parsed.Overlays) != 2 {
		t.Fatalf("unexpected parsed permalink: %+v", parsed)
	}

	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/api/v1/perspectives/validate?permalink="+strings.ReplaceAll(validRaw, "#", "%23"), nil)
	req.Host = "127.0.0.1:3000"
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK || rec.Header().Get("X-Darkmatter-Secret-Gate") != "enforced" {
		t.Fatalf("GET /api/v1/perspectives/validate expected 200+enforced, got %d (%s)", rec.Code, rec.Body.String())
	}

	synthOpenAI := "sk" + "-proj-" + strings.Repeat("ab", 18)
	synthGitHub := "ghp" + "_" + strings.Repeat("1234567890", 3) + "abcdef"
	adversarial := []string{
		"",
		"role=engineer&" + "tok" + "en=" + "synthetic_fixture_val_123456",
		"role=engineer&" + "api_" + "key=" + synthOpenAI,
		"role=engineer&focus=" + synthGitHub,
		"role=engineer&branch=DARKMATTER_SECRET_CANARY_TEST_998877",
		"role=engineer&unknown_param=evil",
		"role=admin_root",
		"role=engineer&focus=../etc/passwd",
		"role=engineer&overlays=evil_overlay",
		"role=engineer&focus=" + strings.Repeat("a", 2100),
		"role=engineer\nfocus=bad",
	}
	for _, bad := range adversarial {
		if _, err := SanitizePerspectivePermalink(bad, gate); err == nil {
			t.Fatalf("expected adversarial permalink %q to fail closed", bad)
		}
	}
}
