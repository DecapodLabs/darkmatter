package server

import (
	"bytes"
	"encoding/json"
	"io/fs"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/DecapodLabs/darkmatter/internal/delivery"
	"github.com/DecapodLabs/darkmatter/internal/sdlc"
	"github.com/DecapodLabs/darkmatter/internal/sdlc/connectors"
	"github.com/DecapodLabs/darkmatter/internal/sqliteadapter"
)

func createRichDiscoveryTestRepo(t *testing.T, name string, withDecapod bool) string {
	t.Helper()
	dir := filepath.Join(t.TempDir(), name)

	writeFile := func(rel, content string) {
		t.Helper()
		full := filepath.Join(dir, rel)
		if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(full, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	writeFile("go.mod", "module example.invalid/"+name+"\n\ngo 1.24\n")
	writeFile("cmd/app/main.go", "package main\nimport \"crypto/md5\"\nfunc main() { _ = md5.New() }\n")
	writeFile("internal/service/crypto.go", "package service\nimport \"crypto/sha256\"\nfunc Hash() { _ = sha256.New() }\n")
	writeFile("infra/terraform/main.tf", "resource \"aws_s3_bucket\" \"assets\" {\n  bucket = \"demo-assets\"\n}\n")
	writeFile("deploy/k8s/deployment.yaml", "apiVersion: apps/v1\nkind: Deployment\nmetadata:\n  name: api-svc\n  namespace: prod\nspec:\n  replicas: 2\n")
	writeFile("Dockerfile", "FROM golang:1.24-alpine AS builder\nWORKDIR /app\nCOPY . .\n")
	writeFile(".github/workflows/ci.yml", "name: CI\non: [push]\njobs:\n  test:\n    runs-on: ubuntu-latest\n    steps:\n      - run: go test ./...\n")
	writeFile("db/migrations/0001_init.sql", "CREATE TABLE users (id TEXT PRIMARY KEY);\n")
	writeFile(".env.example", "DATABASE_URL=postgres://user:placeholder_never_emit_this_value@localhost:5432/app\nGITHUB_TOKEN=placeholder_secret_never_leak_9981\n")

	if withDecapod {
		writeFile(".decapod/config.toml", "[project]\nname = \""+name+"\"\n\n[proof.repository_contract]\nrequired_profile_id = \"local\"\n")
		writeFile(".decapod/governance.json", `{"schema_version":"1.0","sections":{"plan":{"title":"Init Plan","state":"APPROVED","intent":"Verify repo"}}}`)
		writeFile(".decapod/managed/specs/INTENT.md", "# Intent\n\nGoverned repository intent.\n")
	}

	run := func(args ...string) {
		t.Helper()
		full := append([]string{"-C", dir, "-c", "commit.gpgSign=false", "-c", "tag.gpgSign=false"}, args...)
		cmd := exec.Command("git", full...)
		cmd.Env = append(os.Environ(),
			"GIT_AUTHOR_NAME=Darkmatter Test",
			"GIT_AUTHOR_EMAIL=test@example.invalid",
			"GIT_COMMITTER_NAME=Darkmatter Test",
			"GIT_COMMITTER_EMAIL=test@example.invalid",
		)
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, string(out))
		}
	}
	run("init", "-b", "main")
	run("add", ".")
	run("commit", "-m", "initial discovery tree")
	return dir
}

func snapshotRepoTree(t *testing.T, root string) map[string]time.Time {
	t.Helper()
	snap := make(map[string]time.Time)
	err := filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(root, p)
		if err != nil {
			return err
		}
		if rel == ".git" || strings.HasPrefix(rel, ".git"+string(filepath.Separator)) {
			return nil
		}
		info, err := d.Info()
		if err != nil {
			return err
		}
		snap[rel] = info.ModTime().UTC()
		return nil
	})
	if err != nil {
		t.Fatalf("walk %s: %v", root, err)
	}
	return snap
}

func TestDiscoveryIlluminateZeroWriteZeroSecretAndRemoteView(t *testing.T) {
	uninitRepo := createRichDiscoveryTestRepo(t, "uninit-repo", false)
	initRepo := createRichDiscoveryTestRepo(t, "init-repo", true)

	beforeUninit := snapshotRepoTree(t, uninitRepo)

	provider := &MultiSQLiteProvider{
		Repos: []sqliteadapter.DiscoveredRepo{
			{ID: "uninit-repo", Name: "uninit-repo", RepoRoot: uninitRepo, Reader: sqliteadapter.New(uninitRepo)},
			{ID: "init-repo", Name: "init-repo", RepoRoot: initRepo, Reader: sqliteadapter.New(initRepo)},
		},
		DefaultRepo: "uninit-repo",
	}

	connReg := connectors.NewRegistry(connectors.RegistryOptions{})
	dlvPlane := delivery.NewPlane(delivery.PlaneOptions{})

	localHandler := NewHandler(Options{
		Provider:          provider,
		ConnectorRegistry: connReg,
		DeliveryPlane:     dlvPlane,
	})

	req := httptest.NewRequest(http.MethodGet, "http://127.0.0.1:3000/api/v1/discovery/illuminate?repo=uninit-repo", nil)
	rr := httptest.NewRecorder()
	localHandler.ServeHTTP(rr, req)
	if rr.Code != http.StatusOK {
		t.Fatalf("GET /api/v1/discovery/illuminate: status=%d body=%s", rr.Code, rr.Body.String())
	}
	if rr.Header().Get("Cache-Control") != "no-store" || rr.Header().Get("X-Darkmatter-Secret-Gate") != "enforced" {
		t.Fatalf("missing ZeroSecretGate headers: %v", rr.Header())
	}

	rawBody := rr.Body.String()
	if strings.Contains(rawBody, "placeholder_never_emit_this_value") || strings.Contains(rawBody, "placeholder_secret_never_leak_9981") {
		t.Fatalf("discovery payload leaked secret values from .env.example: %s", rawBody)
	}

	var resp DiscoveryIlluminationResponse
	if err := json.Unmarshal(rr.Body.Bytes(), &resp); err != nil {
		t.Fatalf("unmarshal discovery response: %v", err)
	}
	if resp.SchemaVersion != DiscoveryIlluminationSchemaVersion {
		t.Fatalf("schema_version=%q want %q", resp.SchemaVersion, DiscoveryIlluminationSchemaVersion)
	}
	if !resp.ReadOnly || resp.GrantsReadiness || !resp.ZeroEgress || !resp.ZeroYAMLRequired || resp.RemoteViewReadOnly {
		t.Fatalf("unexpected authority flags: read_only=%t grants=%t zero_egress=%t zero_yaml=%t remote=%t",
			resp.ReadOnly, resp.GrantsReadiness, resp.ZeroEgress, resp.ZeroYAMLRequired, resp.RemoteViewReadOnly)
	}
	if resp.TotalCommittedFiles < 7 {
		t.Fatalf("expected >=7 committed files, got %d", resp.TotalCommittedFiles)
	}
	if len(resp.Languages) == 0 || resp.Languages[0].Language == "" {
		t.Fatalf("expected detected languages, got %+v", resp.Languages)
	}
	if len(resp.IaCStacks) == 0 {
		t.Fatalf("expected detected IaC/CI stacks, got empty")
	}
	if resp.CIPipelines.WorkflowCount < 1 {
		t.Fatalf("expected >=1 CI workflow, got %+v", resp.CIPipelines)
	}
	if resp.MigrationCount < 1 {
		t.Fatalf("expected >=1 SQL migration, got %d", resp.MigrationCount)
	}
	if resp.DecapodGovernance.Initialized {
		t.Fatalf("uninit-repo must report DecapodGovernance.Initialized=false, got %+v", resp.DecapodGovernance)
	}
	if strings.TrimSpace(resp.DecapodGovernance.CLIHandoff) == "" {
		t.Fatalf("uninit-repo must provide non-empty CLIHandoff guidance")
	}
	if len(resp.RecommendedConnectors) == 0 {
		t.Fatalf("expected progressive opt-in connector recommendations for Terraform/K8s/GitHub Actions")
	}
	for _, rc := range resp.RecommendedConnectors {
		if rc.GrantsReadiness || !rc.ZeroSecretValues {
			t.Fatalf("connector recommendation violated safety contract: %+v", rc)
		}
		if !rc.Configured && rc.Health == sdlc.HealthActiveFresh {
			t.Fatalf("unconfigured connector %s must NEVER report fake-green active_fresh status", rc.ConnectorID)
		}
	}
	if resp.DeliveryPolicy.EffectiveMode != delivery.ModeObserveOnly || resp.DeliveryPolicy.MutationsAllowed {
		t.Fatalf("expected default observe_only delivery policy, got %+v", resp.DeliveryPolicy)
	}

	afterUninit := snapshotRepoTree(t, uninitRepo)
	if len(beforeUninit) != len(afterUninit) {
		t.Fatalf("discovery mutated file count in uninit-repo: before=%d after=%d", len(beforeUninit), len(afterUninit))
	}
	for rel, mt := range beforeUninit {
		if afterMT, ok := afterUninit[rel]; !ok || !afterMT.Equal(mt) {
			t.Fatalf("discovery modified %s mtime: before=%v after=%v", rel, mt, afterMT)
		}
	}
	gitStatus := exec.Command("git", "-C", uninitRepo, "status", "--porcelain")
	if out, err := gitStatus.CombinedOutput(); err != nil || strings.TrimSpace(string(out)) != "" {
		t.Fatalf("uninit-repo dirty after discovery: err=%v out=%q", err, string(out))
	}

	initReq := httptest.NewRequest(http.MethodGet, "http://127.0.0.1:3000/api/v1/discovery/illuminate?repo=init-repo", nil)
	initRR := httptest.NewRecorder()
	localHandler.ServeHTTP(initRR, initReq)
	if initRR.Code != http.StatusOK {
		t.Fatalf("GET init-repo: status=%d body=%s", initRR.Code, initRR.Body.String())
	}
	var initResp DiscoveryIlluminationResponse
	if err := json.Unmarshal(initRR.Body.Bytes(), &initResp); err != nil {
		t.Fatalf("unmarshal init-repo response: %v", err)
	}
	if !initResp.DecapodGovernance.Initialized || !initResp.DecapodGovernance.HasConfigToml || !initResp.DecapodGovernance.HasGovernanceJSON || initResp.DecapodGovernance.SpecCount < 1 {
		t.Fatalf("expected initialized Decapod governance posture, got %+v", initResp.DecapodGovernance)
	}

	headReq := httptest.NewRequest(http.MethodHead, "http://127.0.0.1:3000/api/v1/discovery/illuminate?repo=uninit-repo", nil)
	headRR := httptest.NewRecorder()
	localHandler.ServeHTTP(headRR, headReq)
	if headRR.Code != http.StatusOK {
		t.Fatalf("HEAD /api/v1/discovery/illuminate: got %d, want 200", headRR.Code)
	}
	postReq := httptest.NewRequest(http.MethodPost, "http://127.0.0.1:3000/api/v1/discovery/illuminate?repo=uninit-repo", bytes.NewReader([]byte(`{}`)))
	postRR := httptest.NewRecorder()
	localHandler.ServeHTTP(postRR, postReq)
	if postRR.Code != http.StatusMethodNotAllowed {
		t.Fatalf("POST /api/v1/discovery/illuminate: got %d, want 405", postRR.Code)
	}

	canaryHandler := NewHandler(Options{
		Provider:           provider,
		ConnectorRegistry:  connReg,
		DeliveryPlane:      dlvPlane,
		SecretGateCanaries: []string{"darkmatter.discovery_illumination.v1"},
	})
	canReq := httptest.NewRequest(http.MethodGet, "http://127.0.0.1:3000/api/v1/discovery/illuminate?repo=uninit-repo", nil)
	canRR := httptest.NewRecorder()
	canaryHandler.ServeHTTP(canRR, canReq)
	if canRR.Code != http.StatusInternalServerError || !strings.Contains(canRR.Body.String(), SecretGuardBlockedCode) {
		t.Fatalf("ZeroSecretGate canary expected 500 secret_guard_blocked, got %d (%s)", canRR.Code, canRR.Body.String())
	}
	if canRR.Header().Get("X-Darkmatter-Secret-Gate") != "blocked" || canRR.Header().Get("Cache-Control") != "no-store" {
		t.Fatalf("ZeroSecretGate blocked headers invalid: %v", canRR.Header())
	}

	const remoteToken = "remote-view-token-discovery-w2b-7788"
	rvAuth, err := NewRemoteViewAuthorizer(RemoteViewConfig{
		SchemaVersion: RemoteViewSchemaVersion,
		Enabled:       true,
		OrgID:         "org-w2b",
		AllowedHosts:  []string{"dm.example.com"},
		Tokens: []RemoteViewTokenSpec{
			{
				TokenID:      "tok-w2b",
				Token:        remoteToken,
				Principal:    "reviewer@w2b",
				OrgID:        "org-w2b",
				AllowedRepos: []string{"uninit-repo"},
				ExpiresAt:    time.Now().UTC().Add(time.Hour),
			},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	remoteHandler := NewHandler(Options{
		Provider:          provider,
		ConnectorRegistry: connReg,
		DeliveryPlane:     dlvPlane,
		RemoteView:        rvAuth,
	})

	rvAllowReq := httptest.NewRequest(http.MethodGet, "https://dm.example.com/api/v1/discovery/illuminate?repo=uninit-repo", nil)
	rvAllowReq.Header.Set("Authorization", "Bearer "+remoteToken)
	rvAllowRR := httptest.NewRecorder()
	remoteHandler.ServeHTTP(rvAllowRR, rvAllowReq)
	if rvAllowRR.Code != http.StatusOK {
		t.Fatalf("remote view authorized discovery expected 200, got %d (%s)", rvAllowRR.Code, rvAllowRR.Body.String())
	}
	var rvResp DiscoveryIlluminationResponse
	if err := json.Unmarshal(rvAllowRR.Body.Bytes(), &rvResp); err != nil {
		t.Fatal(err)
	}
	if !rvResp.RemoteViewReadOnly || rvResp.DeliveryPolicy.MutationsAllowed || rvResp.DeliveryPolicy.HooksAllowed {
		t.Fatalf("remote view response must enforce read-only delivery framing: %+v", rvResp)
	}

	rvDenyReq := httptest.NewRequest(http.MethodGet, "https://dm.example.com/api/v1/discovery/illuminate?repo=init-repo", nil)
	rvDenyReq.Header.Set("Authorization", "Bearer "+remoteToken)
	rvDenyRR := httptest.NewRecorder()
	remoteHandler.ServeHTTP(rvDenyRR, rvDenyReq)
	if rvDenyRR.Code != http.StatusForbidden {
		t.Fatalf("remote view out-of-scope repo expected 403, got %d (%s)", rvDenyRR.Code, rvDenyRR.Body.String())
	}

	rvPostReq := httptest.NewRequest(http.MethodPost, "https://dm.example.com/api/v1/discovery/illuminate?repo=uninit-repo", bytes.NewReader([]byte(`{}`)))
	rvPostReq.Header.Set("Authorization", "Bearer "+remoteToken)
	rvPostRR := httptest.NewRecorder()
	remoteHandler.ServeHTTP(rvPostRR, rvPostReq)
	if rvPostRR.Code != http.StatusMethodNotAllowed && rvPostRR.Code != http.StatusForbidden {
		t.Fatalf("remote view POST discovery expected 405/403, got %d", rvPostRR.Code)
	}

	fixHandler := NewHandler(Options{
		Provider:          &FixtureProvider{},
		ConnectorRegistry: connReg,
		DeliveryPlane:     dlvPlane,
	})
	fixReq := httptest.NewRequest(http.MethodGet, "http://127.0.0.1:3000/api/v1/discovery/illuminate", nil)
	fixRR := httptest.NewRecorder()
	fixHandler.ServeHTTP(fixRR, fixReq)
	if fixRR.Code != http.StatusOK {
		t.Fatalf("fixture discovery expected 200, got %d (%s)", fixRR.Code, fixRR.Body.String())
	}
	var fixResp DiscoveryIlluminationResponse
	if err := json.Unmarshal(fixRR.Body.Bytes(), &fixResp); err != nil {
		t.Fatal(err)
	}
	if fixResp.GrantsReadiness || !fixResp.ZeroYAMLRequired {
		t.Fatalf("fixture discovery violated authority flags: %+v", fixResp)
	}

	for _, q := range []string{"subject=governance.json", "canonical_id=governance.json"} {
		tReq := httptest.NewRequest(http.MethodGet, "http://127.0.0.1:3000/api/governance/v1/trajectory?repo=init-repo&"+q, nil)
		tRR := httptest.NewRecorder()
		localHandler.ServeHTTP(tRR, tReq)
		if tRR.Code == http.StatusBadRequest {
			t.Fatalf("GET /api/governance/v1/trajectory?%s unexpectedly rejected parameter (400): %s", q, tRR.Body.String())
		}
	}
}
