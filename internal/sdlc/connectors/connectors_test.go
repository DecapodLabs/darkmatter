package connectors

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
	"testing"

	"github.com/DecapodLabs/darkmatter/internal/sdlc"
	"github.com/DecapodLabs/darkmatter/internal/vaultbridge"
)

const (
	testHeadSHA1   = "0123456789abcdef0123456789abcdef01234567"
	testOldSHA1    = "fedcba9876543210fedcba9876543210fedcba98"
	testHeadSHA256 = "0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef"
)

func buildSyntheticCanaries() (ghp, awsKey, vaultTok, dsn, canary string) {
	ghp = "ghp" + "_" + strings.Repeat("z", 36)
	awsKey = "AKIA" + "IOSFODNN7EXAMPLE"
	vaultTok = "hvs." + strings.Repeat("v", 24)
	dsn = "postgres://" + "dbadmin:" + "superpass99" + "@db.internal:5432/app"
	canary = "DARKMATTER_SECRET" + "_CANARY_W2A_99"
	return
}

func TestAll19ConnectorsRegisteredAndParsePayloadsWithZeroSecretLeak(t *testing.T) {
	reg := NewRegistry(RegistryOptions{})
	list := reg.List(context.Background(), nil)
	if list.Total != 19 || len(list.Connectors) != 19 {
		t.Fatalf("expected 19 first-party connectors, got %d (%v)", list.Total, reg.IDs())
	}
	if !list.ReadOnly || list.GrantsReadiness || !list.ZeroSecretValues {
		t.Fatalf("list violated read-only/zero-secret contract: %+v", list)
	}
	for _, d := range list.Connectors {
		if d.Enabled {
			t.Fatalf("connector %s must be disabled by default (zero implicit egress)", d.ID)
		}
		if d.Health != sdlc.HealthDisabled {
			t.Fatalf("connector %s default health=%s, want disabled", d.ID, d.Health)
		}
	}

	ghp, awsKey, vaultTok, dsn, canary := buildSyntheticCanaries()
	anchor := sdlc.Anchor{
		RepoID:    "demo-repo",
		CommitSHA: testHeadSHA1,
		HashAlg:   "sha1",
		Branch:    "main",
		Tag:       "v1.2.3",
	}

	fixtures := map[string]string{
		"aws": `{
			"region":"us-east-1",
			"services":[{"serviceArn":"arn:aws:ecs:us-east-1:123:service/api","serviceName":"api","status":"ACTIVE","desiredCount":2,"runningCount":2,"image":"ecr/api:` + testHeadSHA1 + `","repoPath":"internal/api/main.go","tags":{"env":"prod","secret_key":"` + awsKey + `"},"environment":{"DATABASE_URL":"` + dsn + `","PORT":"8080"}}],
			"Functions":[{"FunctionName":"worker","FunctionArn":"arn:aws:lambda:us-east-1:123:function:worker","Runtime":"provided.al2023","State":"Active","CommitSha":"` + testHeadSHA1 + `","Environment":{"Variables":{"API_KEY":"` + ghp + `"}}}],
			"Stacks":[{"StackName":"core-stack","StackId":"arn:aws:cloudformation:us-east-1:123:stack/core","StackStatus":"CREATE_COMPLETE","TemplatePath":"cloudformation/core.yaml","CommitSha":"` + testHeadSHA1 + `"}],
			"clusters":[{"name":"prod-eks","arn":"arn:aws:eks:us-east-1:123:cluster/prod","status":"ACTIVE","version":"1.31"}]
		}`,
		"gcp": `{
			"projectId":"dm-prod",
			"services":[{"name":"edge-api","location":"us-central1","image":"gcr.io/dm/edge:` + testHeadSHA1 + `","state":"READY","repoPath":"cmd/edge/main.go","env":{"DB_DSN":"` + dsn + `"}}],
			"clusters":[{"name":"gke-main","location":"us-central1","status":"RUNNING","currentMasterVersion":"1.30"}],
			"deployments":[{"id":"dm-1","name":"network","operationStatus":"DONE","configPath":"infra/gcp/net.yaml","commitSha":"` + testHeadSHA1 + `"}]
		}`,
		"azure": `{
			"subscriptionId":"sub-001",
			"containerApps":[{"id":"/subs/1/aca/web","name":"web-app","location":"eastus","image":"acr/web:` + testHeadSHA1 + `","provisioningState":"Succeeded","secrets":{"sql-conn":"` + dsn + `"}}],
			"managedClusters":[{"id":"/subs/1/aks/prod","name":"aks-prod","location":"eastus","kubernetesVersion":"1.30","provisioningState":"Succeeded"}],
			"deployments":[{"id":"/subs/1/dep/base","name":"base-arm","provisioningState":"Succeeded","templatePath":"infra/azure/main.json","commitSha":"` + testHeadSHA1 + `"}]
		}`,
		"vercel": `{
			"project":{"id":"prj_1","name":"portal","domains":["app.example.com"],"env":[{"key":"NEXT_PUBLIC_URL","value":"https://app.example.com"},{"key":"STRIPE_SECRET","value":"` + canary + `"}]},
			"deployments":[{"uid":"dpl_1","name":"portal","url":"portal.vercel.app","target":"production","readyState":"READY","gitSource":{"sha":"` + testHeadSHA1 + `","ref":"main"},"functions":["api/health"]}]
		}`,
		"supabase": `{
			"projects":[{"id":"sb_1","name":"service","region":"us-east-1","status":"ACTIVE_HEALTHY"}],
			"migrations":[{"version":"20261215","name":"add_hooks","applied":true}],
			"functions":[{"id":"fn_1","slug":"ingest","status":"ACTIVE","version":4,"commit_sha":"` + testHeadSHA1 + `"}],
			"secrets":[{"name":"JWT_SIGNING_KEY","value":"` + canary + `"}]
		}`,
		"heroku": `{
			"apps":[{"id":"hrk_1","name":"billing-api","region":"us","stack":"heroku-24","pipeline":"prod","stage":"production","state":"up","slug_commit":"` + testHeadSHA1 + `","release_version":42,"dynos":3,"addons":["heroku-postgresql"],"config_vars":{"DATABASE_URL":"` + dsn + `","LOG_LEVEL":"info"}}]
		}`,
		"cloudflare": `{
			"workers":[{"id":"wk_1","script":"edge-router","routes":["api.example.com/*"],"commit_sha":"` + testHeadSHA1 + `","entry_path":"workers/router/index.ts","secret_bindings":["SIGNING_KEY"]}],
			"pages_deployments":[{"id":"pg_1","project_name":"docs","environment":"production","url":"docs.pages.dev","latest_stage_status":"success","deployment_trigger":{"metadata":{"branch":"main","commit_hash":"` + testHeadSHA1 + `"}}}],
			"dns_records":[{"id":"dns_1","name":"api.example.com","type":"CNAME"}]
		}`,
		"kubernetes": `{
			"context":"prod-us-east",
			"deployments":[{"kind":"Deployment","metadata":{"name":"api","namespace":"prod","annotations":{"darkmatter.decapod.dev/commit-sha":"` + testHeadSHA1 + `","repo-path":"cmd/api/main.go"}},"spec":{"replicas":2,"image":"ghcr.io/org/api:` + testHeadSHA1 + `","env":[{"name":"DB_PASSWORD","value":"` + canary + `"}]},"status":{"readyReplicas":2,"phase":"Running"}}],
			"pods":[{"metadata":{"name":"api-pod-1","namespace":"prod","labels":{"app":"api","git-sha":"` + testHeadSHA1 + `"}},"spec":{"image":"ghcr.io/org/api:` + testHeadSHA1 + `"},"status":{"phase":"Running"}}],
			"argocd_applications":[{"metadata":{"name":"api-argo","namespace":"argocd"},"spec":{"source":{"path":"k8s/prod","targetRevision":"main"}},"status":{"sync":{"status":"Synced","revision":"` + testOldSHA1 + `"},"health":{"status":"Healthy"}}}],
			"items":[{"kind":"Secret","metadata":{"name":"prod-creds","namespace":"prod"},"data":{"token":"` + ghp + `"},"stringData":{"dsn":"` + dsn + `"}}]
		}`,
		"github_actions": `{
			"workflow_runs":[
				{"id":101,"name":"ci","path":".github/workflows/ci.yml","head_branch":"main","head_sha":"` + testHeadSHA1 + `","status":"completed","conclusion":"success","required":true},
				{"id":100,"name":"ci","path":".github/workflows/ci.yml","head_branch":"main","head_sha":"` + testOldSHA1 + `","status":"completed","conclusion":"success","required":true}
			]
		}`,
		"buildkite": `[
			{"id":"bk-1","number":12,"state":"passed","branch":"main","commit":"` + testHeadSHA1 + `","pipeline":{"slug":"core-ci","name":"Core CI"},"required":true},
			{"id":"bk-0","number":11,"state":"passed","branch":"main","commit":"` + testOldSHA1 + `","pipeline":{"slug":"core-ci","name":"Core CI"}}
		]`,
		"jenkins": `{
			"name":"deploy-pipeline",
			"builds":[{"number":77,"result":"SUCCESS","building":false,"duration":12500,"url":"https://ci.jenkins.io/job/deploy/77","actions":[{"lastBuiltRevision":{"SHA1":"` + testHeadSHA1 + `","branch":[{"name":"main"}]}}]}]
		}`,
		"spinnaker": `{
			"executions":[{"id":"sp-1","application":"payments","name":"prod-rollout","status":"SUCCEEDED","trigger":{"hash":"` + testHeadSHA1 + `","branch":"main"},"stages":[{"name":"canary","type":"kayenta","status":"SUCCEEDED"}]}]
		}`,
		"vault": `{
			"initialized":true,"sealed":false,"standby":false,"version":"2.1.0","cluster_name":"openbao-prod",
			"client_token":"` + vaultTok + `",
			"data":{"data":{"db_password":"` + canary + `"}},
			"mounts":{"secret/":{"type":"kv","description":"app secrets ` + canary + `","options":{"version":"2"},"config":{"default_lease_ttl":3600,"max_lease_ttl":86400}}},
			"leases":[{"mount":"database/","renewable":true,"ttl_seconds":1800,"expire_time":"2026-12-16T00:00:00Z","last_rotated":"2026-12-01T00:00:00Z"}]
		}`,
		"aws_secrets_manager": `{
			"SecretList":[{"ARN":"arn:aws:secretsmanager:us-east-1:123:secret:db","Name":"prod/db","KmsKeyId":"alias/prod-kms","RotationEnabled":true,"RotationIntervalDays":30,"LastRotatedDate":"2026-12-01","SecretString":"` + dsn + `","SecretBinary":"` + canary + `"}]
		}`,
		"gcp_secret_manager": `{
			"secrets":[{"name":"projects/p1/secrets/api-signing","replication":{"automatic":{}},"rotation":{"rotationPeriod":"2592000s","nextRotationTime":"2027-01-01T00:00:00Z"},"versionCount":3,"payload":{"data":"` + canary + `"}}]
		}`,
		"azure_key_vault": `{
			"value":[{"id":"https://dm.vault.azure.net/secrets/signing-key","contentType":"application/pkcs8","managed":false,"value":"` + canary + `","attributes":{"enabled":true,"created":1700000000,"updated":1700001000,"exp":1800000000,"recoveryLevel":"Recoverable+Purgeable"}}]
		}`,
		"aws_cloudwatch": `{
			"MetricAlarms":[{"AlarmName":"api-5xx-high","AlarmArn":"arn:aws:cloudwatch:us-east-1:123:alarm:api-5xx","StateValue":"ALARM","StateReason":"Threshold crossed ` + canary + `","MetricName":"5XXError","Namespace":"AWS/ALB","Service":"api","CommitSha":"` + testHeadSHA1 + `"}],
			"Metrics":[{"MetricName":"LatencyP99","Namespace":"Darkmatter","Value":42.5,"Unit":"Milliseconds","Service":"api","CommitSha":"` + testHeadSHA1 + `"}]
		}`,
		"datadog": `{
			"monitors":[{"id":99,"name":"api-latency","type":"metric alert","overall_state":"Alert","message":"High latency ` + ghp + `","tags":["service:api","git.commit.sha:` + testHeadSHA1 + `"]}],
			"slos":[{"id":"slo-1","name":"api-availability","target_threshold":99.9,"sli_value":99.85,"error_budget_remaining":15.2,"service":"api","commit_sha":"` + testHeadSHA1 + `"}]
		}`,
		"prometheus": `{
			"status":"success",
			"data":{
				"alerts":[{"labels":{"alertname":"HighErrorRate","service":"api","severity":"critical","commit_sha":"` + testHeadSHA1 + `","api_key":"` + ghp + `"},"annotations":{"summary":"5xx spike ` + canary + `"},"state":"firing","activeAt":"2026-12-15T20:00:00Z"}],
				"result":[{"metric":{"__name__":"http_requests_total","service":"api","commit_sha":"` + testHeadSHA1 + `"},"value":[1700000000,"1420"]}]
			}
		}`,
	}

	if len(fixtures) != 19 {
		t.Fatalf("test must cover all 19 connectors, got %d", len(fixtures))
	}

	secretNeedles := []string{ghp, awsKey, vaultTok, "superpass99", canary}

	for id, raw := range fixtures {
		t.Run(id, func(t *testing.T) {
			obs, err := reg.ObserveWithPayload(id, []byte(raw), anchor, nil)
			if err != nil {
				t.Fatalf("ObserveWithPayload(%s): %v", id, err)
			}
			if obs.SchemaVersion != sdlc.ObservationSchemaVersion {
				t.Fatalf("%s: schema_version=%q", id, obs.SchemaVersion)
			}
			if !obs.ReadOnly || obs.GrantsReadiness {
				t.Fatalf("%s: read_only=%t grants_readiness=%t", id, obs.ReadOnly, obs.GrantsReadiness)
			}
			if obs.EntityCount() == 0 {
				t.Fatalf("%s: expected >0 parsed entities", id)
			}
			encoded, err := json.Marshal(obs)
			if err != nil {
				t.Fatalf("%s: marshal: %v", id, err)
			}
			bodyStr := string(encoded)
			for _, needle := range secretNeedles {
				if strings.Contains(bodyStr, needle) {
					t.Fatalf("%s LEAKED synthetic secret needle %q in observation: %s", id, needle, bodyStr)
				}
			}

			if id == "github_actions" || id == "buildkite" {
				sawExact, sawStale := false, false
				for _, run := range obs.CIRuns {
					if run.BindingStatus == "exact_head" && run.Status == "passed" {
						sawExact = true
					}
					if run.BindingStatus == "stale_behind_head" && run.Status == "stale_behind_head" {
						sawStale = true
					}
				}
				if !sawExact || !sawStale {
					t.Fatalf("%s: expected both exact_head and stale_behind_head CI bindings, got %+v", id, obs.CIRuns)
				}
			}
		})
	}
}

func TestConnectorLiveHTTPSWireCredentialsPaginationSSRFAndHealthStates(t *testing.T) {
	_, _, _, _, canary := buildSyntheticCanaries()
	const expectedWireHeader = "Bearer live-wire-only-token-xyz123456"
	var sawAuthHeader atomic.Bool
	var sawMethod atomic.Value

	var srvURL string
	mux := http.NewServeMux()
	mux.HandleFunc("/rate_limit", func(w http.ResponseWriter, r *http.Request) {
		sawMethod.Store(r.Method)
		if r.Header.Get("Authorization") == expectedWireHeader {
			sawAuthHeader.Store(true)
		}
		if code := r.URL.Query().Get("code"); code != "" {
			switch code {
			case "401":
				w.WriteHeader(http.StatusUnauthorized)
				return
			case "403":
				w.WriteHeader(http.StatusForbidden)
				return
			case "429":
				w.WriteHeader(http.StatusTooManyRequests)
				return
			case "302":
				w.Header().Set("Location", "https://169.254.169.254/latest/meta-data/")
				w.WriteHeader(http.StatusFound)
				return
			}
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"rate":{"remaining":4999}}`))
	})
	mux.HandleFunc("/actions/runs", func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != expectedWireHeader {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		if r.URL.Query().Get("page") == "2" {
			_, _ = w.Write([]byte(`{"workflow_runs":[{"id":2,"name":"deploy","path":".github/workflows/deploy.yml","head_sha":"` + testHeadSHA256 + `","status":"completed","conclusion":"success"}]}`))
			return
		}
		if r.URL.Query().Get("evil_next") == "1" {
			w.Header().Set("Link", `<https://169.254.169.254/latest/meta-data/>; rel="next"`)
		} else {
			w.Header().Set("Link", `<`+srvURL+`/actions/runs?page=2>; rel="next"`)
		}
		_, _ = w.Write([]byte(`{"workflow_runs":[{"id":1,"name":"ci ` + canary + `","path":".github/workflows/ci.yml","head_sha":"` + testHeadSHA256 + `","status":"completed","conclusion":"success"}]}`))
	})

	tlsSrv := httptest.NewTLSServer(mux)
	defer tlsSrv.Close()
	srvURL = tlsSrv.URL

	reg := NewRegistry(RegistryOptions{
		UpstreamTransport:    tlsSrv.Client().Transport,
		AllowLoopbackForTest: true,
		ResolveSecret: func(slot sdlc.CredentialSlotConfig) (string, bool) {
			if slot.EnvVar == "TEST_GH_TOKEN" {
				return "live-wire-only-token-xyz123456", true
			}
			return "", false
		},
	})

	err := reg.Configure(ConnectorConfig{
		ID:           "github_actions",
		Enabled:      true,
		Endpoint:     srvURL,
		AllowedHosts: []string{"127.0.0.1"},
		MaxPages:     3,
		CredentialSlots: map[string]sdlc.CredentialSlotConfig{
			"github_token": {
				SlotName: "github_token",
				Header:   "Authorization",
				Prefix:   "Bearer ",
				EnvVar:   "TEST_GH_TOKEN",
				Hosts:    []string{"127.0.0.1"},
			},
		},
	})
	if err != nil {
		t.Fatalf("configure github_actions: %v", err)
	}

	anchor := sdlc.Anchor{RepoID: "darkmatter", CommitSHA: testHeadSHA256, HashAlg: "sha256", Branch: "main"}

	h, err := reg.Health(context.Background(), "github_actions", &anchor)
	if err != nil {
		t.Fatalf("health: %v", err)
	}
	if h.Health != sdlc.HealthActiveFresh || h.AuthStatus != vaultbridge.AuthStatusAuthenticatedSSO {
		t.Fatalf("expected active_fresh/authenticated_sso, got %s/%s (%s)", h.Health, h.AuthStatus, h.Reason)
	}
	if !sawAuthHeader.Load() || sawMethod.Load() != http.MethodGet {
		t.Fatalf("expected GET with wire-injected Authorization header, sawAuth=%t method=%v", sawAuthHeader.Load(), sawMethod.Load())
	}

	obs, err := reg.Observe(context.Background(), "github_actions", anchor, nil, "")
	if err != nil {
		t.Fatalf("observe: %v", err)
	}
	if len(obs.CIRuns) != 2 {
		t.Fatalf("expected 2 paginated CI runs, got %d", len(obs.CIRuns))
	}
	rawObs, _ := json.Marshal(obs)
	if strings.Contains(string(rawObs), canary) || strings.Contains(string(rawObs), "live-wire-only-token") {
		t.Fatalf("observation leaked canary or wire token: %s", string(rawObs))
	}

	cases := []struct {
		code       string
		wantHealth sdlc.HealthState
		wantAuth   vaultbridge.AuthStatus
	}{
		{"401", sdlc.HealthAuthExpired, vaultbridge.AuthStatusAuthExpired},
		{"403", sdlc.HealthDegraded, vaultbridge.AuthStatusPermissionDenied},
		{"429", sdlc.HealthRateLimited, vaultbridge.AuthStatusAuthenticatedSSO},
		{"302", sdlc.HealthDegraded, vaultbridge.AuthStatusPermissionDenied},
	}
	for _, tc := range cases {
		_ = reg.Configure(ConnectorConfig{
			ID:           "github_actions",
			Enabled:      true,
			Endpoint:     srvURL + "/rate_limit?code=" + tc.code,
			AllowedHosts: []string{"127.0.0.1"},
			CredentialSlots: map[string]sdlc.CredentialSlotConfig{
				"github_token": {SlotName: "github_token", Header: "Authorization", Prefix: "Bearer ", EnvVar: "TEST_GH_TOKEN"},
			},
		})
		res, err := reg.Health(context.Background(), "github_actions", &anchor)
		if err != nil {
			t.Fatalf("health(%s): %v", tc.code, err)
		}
		if res.Health != tc.wantHealth || res.AuthStatus != tc.wantAuth {
			t.Fatalf("code=%s: got health=%s auth=%s, want %s/%s (%s)", tc.code, res.Health, res.AuthStatus, tc.wantHealth, tc.wantAuth, res.Reason)
		}
	}

	_ = reg.Configure(ConnectorConfig{
		ID:           "github_actions",
		Enabled:      true,
		Endpoint:     srvURL + "/actions/runs?evil_next=1",
		AllowedHosts: []string{"127.0.0.1"},
		MaxPages:     3,
		CredentialSlots: map[string]sdlc.CredentialSlotConfig{
			"github_token": {SlotName: "github_token", Header: "Authorization", Prefix: "Bearer ", EnvVar: "TEST_GH_TOKEN"},
		},
	})
	evilObs, err := reg.Observe(context.Background(), "github_actions", anchor, nil, "")
	if err != nil {
		t.Fatalf("observe evil_next: %v", err)
	}
	if evilObs.Health != sdlc.HealthDegraded || !strings.Contains(strings.ToLower(evilObs.HealthReason), "ssrf") {
		t.Fatalf("expected degraded SSRF block on malicious pagination next link, got %s (%s)", evilObs.Health, evilObs.HealthReason)
	}
}

func TestEgressClientBlocksSSRFNonGETAndUnallowlistedHostsAndSupportsWave1Proxy(t *testing.T) {

	client := sdlc.NewEgressClient(sdlc.EgressProxyOptions{
		AllowedHosts: []string{"api.github.com"},
	})

	for _, m := range []string{http.MethodPost, http.MethodPut, http.MethodPatch, http.MethodDelete} {
		if _, err := client.DoReadOnly(context.Background(), m, "https://api.github.com/repos", "", nil); !errors.Is(err, sdlc.ErrMethodNotAllowed) {
			t.Fatalf("method %s expected ErrMethodNotAllowed, got %v", m, err)
		}
	}

	deniedURLs := []string{
		"http://api.github.com/repos",
		"https://user:pass@api.github.com/repos",
		"https://169.254.169.254/latest/meta-data/",
		"https://127.0.0.1:8443/secret",
		"https://10.0.0.1/internal",
		"https://metadata.google.internal/computeMetadata/v1/",
		"https://evil.example.com/exfil",
	}
	for _, raw := range deniedURLs {
		if _, err := client.DoReadOnly(context.Background(), http.MethodGet, raw, "", nil); err == nil {
			t.Fatalf("expected SSRF/egress denial for %q", raw)
		}
	}

	tlsSrv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer proxied-secret-999" {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"workflow_runs":[{"id":9,"name":"proxied","path":".github/workflows/ci.yml","head_sha":"` + testHeadSHA1 + `","status":"completed","conclusion":"success"}]}`))
	}))
	defer tlsSrv.Close()

	proxy, err := sdlc.StartEgressProxy(sdlc.EgressProxyOptions{
		AllowedHosts:         []string{"127.0.0.1"},
		UpstreamTransport:    tlsSrv.Client().Transport,
		AllowLoopbackForTest: true,
		CredentialSlots: map[string]sdlc.CredentialSlotConfig{
			"github_token": {SlotName: "github_token", Header: "Authorization", Prefix: "Bearer ", EnvVar: "PROXY_GH"},
		},
		ResolveSecret: func(slot sdlc.CredentialSlotConfig) (string, bool) {
			if slot.EnvVar == "PROXY_GH" {
				return "proxied-secret-999", true
			}
			return "", false
		},
	})
	if err != nil {
		t.Fatalf("StartEgressProxy: %v", err)
	}
	defer proxy.Close()

	reg := NewRegistry(RegistryOptions{EgressProxy: proxy})
	_ = reg.Configure(ConnectorConfig{
		ID:           "github_actions",
		Enabled:      true,
		Endpoint:     tlsSrv.URL,
		AllowedHosts: []string{"127.0.0.1"},
	})
	obs, err := reg.Observe(context.Background(), "github_actions", sdlc.Anchor{RepoID: "repo-p", CommitSHA: testHeadSHA1}, nil, "")
	if err != nil {
		t.Fatalf("proxied observe: %v", err)
	}
	if obs.Health != sdlc.HealthActiveFresh || len(obs.CIRuns) != 1 {
		t.Fatalf("expected 1 proxied CI run active_fresh, got health=%s runs=%d (%s)", obs.Health, len(obs.CIRuns), obs.HealthReason)
	}

	if err := reg.Configure(ConnectorConfig{ID: "aws", Params: map[string]string{"api_key": "nope"}}); !errors.Is(err, sdlc.ErrSecretInRepoHints) {
		t.Fatalf("expected ErrSecretInRepoHints for secret param key, got %v", err)
	}
}

func TestConnectorRegistryConcurrentRaceSafety(t *testing.T) {
	reg := NewRegistry(RegistryOptions{})
	anchor := sdlc.Anchor{RepoID: "race-repo", CommitSHA: testHeadSHA1}
	var wg sync.WaitGroup
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_ = reg.List(context.Background(), &anchor)
			_, _ = reg.Health(context.Background(), "aws", &anchor)
			_, _ = reg.Observe(context.Background(), "kubernetes", anchor, nil, "")
			_, _ = reg.ObserveWithPayload("prometheus", []byte(`{"status":"success","data":{"alerts":[]}}`), anchor, nil)
		}()
	}
	wg.Wait()
}
