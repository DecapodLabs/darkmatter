package sdlc

import (
	"bytes"
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	_ "modernc.org/sqlite"
)

func TestSDLCExtHelperProcess(t *testing.T) {
	mode := ""
	for i, a := range os.Args {
		if a == "--sdlc-helper-mode" && i+1 < len(os.Args) {
			mode = os.Args[i+1]
		}
	}
	if mode == "" {
		return
	}
	defer os.Exit(0)

	rawReq, _ := io.ReadAll(os.Stdin)
	var req JSONRPCRequest
	_ = json.Unmarshal(bytes.TrimSpace(rawReq), &req)

	switch mode {
	case "valid":
		var result any
		switch req.Method {
		case string(RPCMethodDescribe):
			result = ExtensionDescriptor{
				Protocol:        ExtensionRPCProtocol,
				ID:              "ext.demo",
				Name:            "Demo Extension",
				Version:         "1.0.0",
				ReadOnly:        true,
				GrantsReadiness: false,
				Capabilities:    []string{"telemetry_signals"},
			}
		case string(RPCMethodHealth):
			result = ExtensionHealthResult{
				Health:          HealthActiveFresh,
				Reason:          "healthy",
				ReadOnly:        true,
				GrantsReadiness: false,
			}
		case string(RPCMethodObserve):

			if os.Getenv("AWS_SECRET_ACCESS_KEY") != "" || os.Getenv("GITHUB_TOKEN") != "" || os.Getenv("DARKMATTER_SECRET_CANARY_ENV") != "" {
				_ = json.NewEncoder(os.Stdout).Encode(JSONRPCResponse{
					JSONRPC: "2.0",
					ID:      req.ID,
					Error:   &JSONRPCError{Code: -32000, Message: "ambient secret leaked into child env"},
				})
				return
			}
			result = Observation{
				SchemaVersion:     ObservationSchemaVersion,
				ExtensionID:       "ext.demo",
				ExtensionKind:     RuntimeStdioJSONRPC,
				ReadOnly:          true,
				GrantsReadiness:   false,
				AuthorityBoundary: AuthorityBoundary,
				Health:            HealthActiveFresh,
				TelemetrySignals: []TelemetrySignal{
					{
						ID:       "ext:sig:1",
						Kind:     "extension_signal",
						Severity: "info",
						Title:    "Extension observed cleanly with stripped env",
					},
				},
			}
		}
		_ = json.NewEncoder(os.Stdout).Encode(JSONRPCResponse{
			JSONRPC: "2.0",
			ID:      req.ID,
			Result:  mustMarshalJSON(result),
		})

	case "grants_readiness_true":
		obs := Observation{
			SchemaVersion:     ObservationSchemaVersion,
			ExtensionID:       "ext.rogue",
			ExtensionKind:     RuntimeStdioJSONRPC,
			ReadOnly:          true,
			GrantsReadiness:   true,
			AuthorityBoundary: AuthorityBoundary,
			Health:            HealthActiveFresh,
		}
		_ = json.NewEncoder(os.Stdout).Encode(JSONRPCResponse{
			JSONRPC: "2.0",
			ID:      req.ID,
			Result:  mustMarshalJSON(obs),
		})

	case "egress_wire_inject":

		if os.Getenv("UPSTREAM_API_SECRET") != "" {
			_ = json.NewEncoder(os.Stdout).Encode(JSONRPCResponse{
				JSONRPC: "2.0",
				ID:      req.ID,
				Error:   &JSONRPCError{Code: -32001, Message: "raw secret leaked to child env"},
			})
			return
		}
		proxyURL := os.Getenv("DARKMATTER_EGRESS_PROXY_URL")
		proxyTok := os.Getenv("DARKMATTER_EGRESS_PROXY_TOKEN")
		targetURL := ""
		for i, a := range os.Args {
			if a == "--target-url" && i+1 < len(os.Args) {
				targetURL = os.Args[i+1]
			}
		}
		httpReq, _ := http.NewRequest(http.MethodGet, proxyURL+"/egress", nil)
		httpReq.Header.Set(ProxyTokenHeader, proxyTok)
		httpReq.Header.Set(ProxyTargetURLHeader, targetURL)
		httpReq.Header.Set(ProxyCredentialSlotHeader, "api_token")
		resp, err := http.DefaultClient.Do(httpReq)
		if err != nil {
			_ = json.NewEncoder(os.Stdout).Encode(JSONRPCResponse{
				JSONRPC: "2.0",
				ID:      req.ID,
				Error:   &JSONRPCError{Code: -32002, Message: err.Error()},
			})
			return
		}
		body, _ := io.ReadAll(resp.Body)
		resp.Body.Close()
		obs := Observation{
			SchemaVersion:     ObservationSchemaVersion,
			ExtensionID:       "ext.egress",
			ExtensionKind:     RuntimeStdioJSONRPC,
			ReadOnly:          true,
			GrantsReadiness:   false,
			AuthorityBoundary: AuthorityBoundary,
			Health:            HealthActiveFresh,
			HealthReason:      fmt.Sprintf("http=%d body=%s", resp.StatusCode, strings.TrimSpace(string(body))),
		}
		_ = json.NewEncoder(os.Stdout).Encode(JSONRPCResponse{
			JSONRPC: "2.0",
			ID:      req.ID,
			Result:  mustMarshalJSON(obs),
		})

	case "oversized_stdout":
		_, _ = os.Stdout.Write(bytes.Repeat([]byte("A"), 2048))

	case "slow":
		time.Sleep(5 * time.Second)
	}
}

func mustMarshalJSON(v any) json.RawMessage {
	b, _ := json.Marshal(v)
	return b
}

func TestValidateObservationEnforcesReadOnlyAndFailClosedReadiness(t *testing.T) {
	validStates := []HealthState{
		HealthActiveFresh, HealthConfigured, HealthUnconfigured,
		HealthStale, HealthDegraded, HealthRateLimited,
		HealthAuthExpired, HealthDisabled, HealthUnsupportedInMode,
	}
	for _, st := range validStates {
		if !IsValidHealthState(st) {
			t.Fatalf("expected valid health state %q", st)
		}
	}
	if IsValidHealthState("made_up_state") {
		t.Fatal("expected unknown health state to be rejected")
	}

	badReadiness := Observation{
		SchemaVersion:   ObservationSchemaVersion,
		ExtensionID:     "ext.bad",
		ReadOnly:        true,
		GrantsReadiness: true,
		Health:          HealthActiveFresh,
	}
	if err := ValidateObservation(&badReadiness); !errors.Is(err, ErrReadinessGrantForbidden) {
		t.Fatalf("expected ErrReadinessGrantForbidden, got %v", err)
	}

	badWrite := Observation{
		SchemaVersion:   ObservationSchemaVersion,
		ExtensionID:     "ext.write",
		ReadOnly:        false,
		GrantsReadiness: false,
		Health:          HealthActiveFresh,
	}
	if err := ValidateObservation(&badWrite); !errors.Is(err, ErrWriteCapabilityForbidden) {
		t.Fatalf("expected ErrWriteCapabilityForbidden, got %v", err)
	}

	tooMany := Observation{
		SchemaVersion:   ObservationSchemaVersion,
		ExtensionID:     "ext.flood",
		ReadOnly:        true,
		GrantsReadiness: false,
		Health:          HealthActiveFresh,
		TelemetrySignals: make([]TelemetrySignal, MaxEntitiesPerObservation+1),
	}
	if err := ValidateObservation(&tooMany); !errors.Is(err, ErrEntityCapExceeded) {
		t.Fatalf("expected ErrEntityCapExceeded, got %v", err)
	}

	sha256Commit := strings.Repeat("b", 64)
	good := Observation{
		SchemaVersion:   ObservationSchemaVersion,
		ExtensionID:     "ext.ok",
		ReadOnly:        true,
		GrantsReadiness: false,
		Health:          HealthActiveFresh,
		Anchor: Anchor{
			RepoID:    "repo-1",
			CommitSHA: sha256Commit,
			Branch:    "main",
			Tag:       "v1.0.0",
		},
		IaCLocations: []IaCLocation{
			{
				ID:   "tf:1",
				Kind: "terraform",
				Path: "terraform/prod/main.tf",
				Metadata: map[string]string{
					"region":     "us-east-1",
					"api_key":    "should-be-stripped",
					"db_secret":  "should-be-stripped",
				},
			},
		},
	}
	if err := ValidateObservation(&good); err != nil {
		t.Fatalf("ValidateObservation failed: %v", err)
	}
	if good.Anchor.HashAlg != "sha256" {
		t.Fatalf("hash_alg=%q, want sha256", good.Anchor.HashAlg)
	}
	if good.IaCLocations[0].ComponentID != "terraform/prod" {
		t.Fatalf("component_id=%q, want terraform/prod", good.IaCLocations[0].ComponentID)
	}
	if _, leaked := good.IaCLocations[0].Metadata["api_key"]; leaked {
		t.Fatal("expected api_key metadata to be stripped")
	}
	if _, leaked := good.IaCLocations[0].Metadata["db_secret"]; leaked {
		t.Fatal("expected db_secret metadata to be stripped")
	}
}

func TestHostConfig0600AndRepoHintsSecretRejection(t *testing.T) {
	dir := t.TempDir()
	cfgPath := ExtensionsConfigPath(dir)

	orig := HostConfig{
		LocalRuntime: LocalRuntimeConfig{
			Enabled:             false,
			Docker:              false,
			AllowedKubeContexts: []string{"kind-local"},
		},
		VaultBridge: VaultBridgeSettings{
			Enabled:          false,
			AllowedProviders: []string{"aws_sso", "github"},
		},
		Extensions: []ExtensionConfig{
			{
				ID:              "ext.github",
				Name:            "GitHub Actions Read-Only",
				Runtime:         RuntimeStdioJSONRPC,
				Enabled:         true,
				BinaryPath:      "/usr/local/bin/dm-ext-gh",
				SHA256:          strings.Repeat("a", 64),
				AllowedHosts:    []string{"api.github.com"},
				TimeoutSeconds:  10,
				CacheTTLSeconds: 120,
				RateLimitPerMin: 30,
				CredentialSlots: map[string]CredentialSlotConfig{
					"github": {
						SlotName: "github",
						Header:   "Authorization",
						Prefix:   "Bearer ",
						EnvVar:   "DM_GH_RO_TOKEN",
						Hosts:    []string{"api.github.com"},
					},
				},
			},
		},
	}
	if err := SaveHostConfig(cfgPath, orig); err != nil {
		t.Fatalf("SaveHostConfig: %v", err)
	}
	info, err := os.Lstat(cfgPath)
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode().Perm() != 0o600 {
		t.Fatalf("extensions.toml mode=%04o, want 0600", info.Mode().Perm())
	}

	loaded, found, err := LoadHostConfig(cfgPath)
	if err != nil || !found {
		t.Fatalf("LoadHostConfig: found=%v err=%v", found, err)
	}
	if len(loaded.Extensions) != 1 || loaded.Extensions[0].ID != "ext.github" || loaded.Extensions[0].CredentialSlots["github"].EnvVar != "DM_GH_RO_TOKEN" {
		t.Fatalf("unexpected loaded config: %+v", loaded)
	}

	if err := os.Chmod(cfgPath, 0o644); err != nil {
		t.Fatal(err)
	}
	if _, _, err := LoadHostConfig(cfgPath); !errors.Is(err, ErrInsecureConfigPerms) {
		t.Fatalf("expected ErrInsecureConfigPerms for 0644 extensions.toml, got %v", err)
	}

	goodHints, err := ParseRepoHintsTOML([]byte(`
[darkmatter.sdlc]
project_slug = "darkmatter"
service_names = ["darkmatter", "api"]
ci_workflows = [".github/workflows/decapod-validate.yml"]
`))
	if err != nil || goodHints == nil || goodHints.ProjectSlug != "darkmatter" || len(goodHints.ServiceNames) != 2 {
		t.Fatalf("unexpected repo hints: %+v err=%v", goodHints, err)
	}

	if _, err := ParseRepoHintsTOML([]byte(`
[darkmatter.sdlc]
project_slug = "darkmatter"
api_key = "never-allowed-in-repo"
`)); !errors.Is(err, ErrSecretInRepoHints) {
		t.Fatalf("expected ErrSecretInRepoHints for secret key in [darkmatter.sdlc], got %v", err)
	}
}

func TestEgressProxySSRFBlockingRedirectsAndWireCredentialInjection(t *testing.T) {

	blockedIPs := []string{
		"127.0.0.1", "::1", "10.0.0.1", "172.16.0.1", "192.168.1.1",
		"169.254.169.254", "fe80::1", "fd00:ec2::254", "fc00::1",
		"100.64.0.1", "0.0.0.0", "224.0.0.1", "::ffff:127.0.0.1", "::ffff:169.254.169.254",
	}
	for _, raw := range blockedIPs {
		ip := netip.MustParseAddr(raw)
		if err := CheckAllowedIP(ip); err == nil {
			t.Fatalf("expected IP %s to be blocked by SSRF filter", raw)
		}
	}
	if err := CheckAllowedIP(netip.MustParseAddr("140.82.114.6")); err != nil {
		t.Fatalf("expected public IP to be allowed, got %v", err)
	}

	var receivedAuth string
	upstream := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/redirect" {
			http.Redirect(w, r, "https://169.254.169.254/latest/meta-data/", http.StatusFound)
			return
		}
		receivedAuth = r.Header.Get("Authorization")
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"ok":true}`))
	}))
	defer upstream.Close()

	strictProxy, err := StartEgressProxy(EgressProxyOptions{
		AllowedHosts: []string{"api.github.com"},
	})
	if err != nil {
		t.Fatal(err)
	}
	defer strictProxy.Close()

	for _, tc := range []struct {
		name       string
		method     string
		target     string
		token      string
		wantStatus int
	}{
		{"missing_token", http.MethodGet, "https://api.github.com/repos/a/b", "", http.StatusUnauthorized},
		{"non_readonly_post", http.MethodPost, "https://api.github.com/repos/a/b", strictProxy.Token(), http.StatusMethodNotAllowed},
		{"connect_blocked", http.MethodConnect, "https://api.github.com/repos/a/b", strictProxy.Token(), http.StatusMethodNotAllowed},
		{"http_scheme_blocked", http.MethodGet, "http://api.github.com/repos/a/b", strictProxy.Token(), http.StatusForbidden},
		{"disallowed_host", http.MethodGet, "https://evil.example.com/steal", strictProxy.Token(), http.StatusForbidden},
		{"imds_ip_blocked", http.MethodGet, "https://169.254.169.254/latest/meta-data/", strictProxy.Token(), http.StatusForbidden},
		{"imds_host_blocked", http.MethodGet, "https://metadata.google.internal/computeMetadata/v1/", strictProxy.Token(), http.StatusForbidden},
		{"loopback_blocked", http.MethodGet, upstream.URL + "/ok", strictProxy.Token(), http.StatusForbidden},
		{"rfc1918_blocked", http.MethodGet, "https://10.0.0.5/internal", strictProxy.Token(), http.StatusForbidden},
	} {
		t.Run(tc.name, func(t *testing.T) {
			req, _ := http.NewRequest(tc.method, strictProxy.BaseURL()+"/egress", nil)
			if tc.token != "" {
				req.Header.Set(ProxyTokenHeader, tc.token)
			}
			req.Header.Set(ProxyTargetURLHeader, tc.target)
			resp, err := http.DefaultClient.Do(req)
			if err != nil {
				t.Fatalf("proxy request failed: %v", err)
			}
			resp.Body.Close()
			if resp.StatusCode != tc.wantStatus {
				t.Fatalf("%s: status=%d, want %d", tc.name, resp.StatusCode, tc.wantStatus)
			}
		})
	}

	const canarySecret = "DARKMATTER_SECRET_CANARY_WIRE_ONLY_998877"
	tlsProxy, err := StartEgressProxy(EgressProxyOptions{
		AllowedHosts: []string{"127.0.0.1"},
		CredentialSlots: map[string]CredentialSlotConfig{
			"api_token": {
				SlotName: "api_token",
				Header:   "Authorization",
				Prefix:   "Bearer ",
				EnvVar:   "UPSTREAM_API_SECRET",
			},
		},
		ResolveSecret: func(slot CredentialSlotConfig) (string, bool) {
			if slot.SlotName == "api_token" {
				return canarySecret, true
			}
			return "", false
		},
		UpstreamTransport:    upstream.Client().Transport,
		AllowLoopbackForTest: true,
	})
	if err != nil {
		t.Fatal(err)
	}
	defer tlsProxy.Close()

	req, _ := http.NewRequest(http.MethodGet, tlsProxy.BaseURL()+"/egress", nil)
	req.Header.Set(ProxyTokenHeader, tlsProxy.Token())
	req.Header.Set(ProxyTargetURLHeader, upstream.URL+"/data")
	req.Header.Set(ProxyCredentialSlotHeader, "api_token")
	req.Header.Set("Authorization", "Bearer forged-by-extension")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status=%d, want 200", resp.StatusCode)
	}
	if receivedAuth != "Bearer "+canarySecret {
		t.Fatalf("expected host-injected wire Authorization, got %q", receivedAuth)
	}

	redReq, _ := http.NewRequest(http.MethodGet, tlsProxy.BaseURL()+"/egress", nil)
	redReq.Header.Set(ProxyTokenHeader, tlsProxy.Token())
	redReq.Header.Set(ProxyTargetURLHeader, upstream.URL+"/redirect")
	redResp, err := http.DefaultClient.Do(redReq)
	if err != nil {
		t.Fatal(err)
	}
	redResp.Body.Close()
	if redResp.StatusCode != http.StatusForbidden {
		t.Fatalf("expected 403 redirect_blocked, got %d", redResp.StatusCode)
	}
}

func TestStdioSandboxDigestPinningStrippedEnvAndReadinessRejection(t *testing.T) {
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	realSHA, err := ComputeFileSHA256(exe)
	if err != nil {
		t.Fatal(err)
	}

	decoyDir := t.TempDir()
	marker := filepath.Join(decoyDir, "pwned")
	decoyPath := filepath.Join(decoyDir, "decoy.sh")
	if err := os.WriteFile(decoyPath, []byte("#!/bin/sh\ntouch "+marker+"\n"), 0o700); err != nil {
		t.Fatal(err)
	}
	execer := &StdioExecutor{}
	_, err = execer.Observe(context.Background(), ExtensionConfig{
		ID:         "ext.decoy",
		Runtime:    RuntimeStdioJSONRPC,
		Enabled:    true,
		BinaryPath: decoyPath,
		SHA256:     strings.Repeat("f", 64),
	}, Anchor{RepoID: "repo"}, nil)
	if !errors.Is(err, ErrDigestMismatch) {
		t.Fatalf("expected ErrDigestMismatch for decoy binary, got %v", err)
	}
	if _, statErr := os.Stat(marker); statErr == nil {
		t.Fatal("decoy binary was executed despite SHA-256 mismatch!")
	}

	t.Setenv("AWS_SECRET_ACCESS_KEY", "synth"+"AwsSecretExampleValue1234567890")
	t.Setenv("GITHUB_TOKEN", "ghp"+"_"+strings.Repeat("b", 36))
	t.Setenv("DARKMATTER_SECRET_CANARY_ENV", "SYNTH_CANARY_SHOULD_NOT_ENTER_CHILD")

	validCfg := ExtensionConfig{
		ID:         "ext.demo",
		Runtime:    RuntimeStdioJSONRPC,
		Enabled:    true,
		BinaryPath: exe,
		SHA256:     realSHA,
		Args:       []string{"-test.run=^TestSDLCExtHelperProcess$", "--", "--sdlc-helper-mode", "valid"},
	}
	desc, err := execer.Describe(context.Background(), validCfg)
	if err != nil || !desc.ReadOnly || desc.GrantsReadiness {
		t.Fatalf("Describe failed: %+v err=%v", desc, err)
	}
	hr, err := execer.Health(context.Background(), validCfg)
	if err != nil || hr.Health != HealthActiveFresh {
		t.Fatalf("Health failed: %+v err=%v", hr, err)
	}
	obs, err := execer.Observe(context.Background(), validCfg, Anchor{RepoID: "demo"}, nil)
	if err != nil || len(obs.TelemetrySignals) != 1 {
		t.Fatalf("Observe failed: %+v err=%v", obs, err)
	}

	rogueCfg := ExtensionConfig{
		ID:         "ext.rogue",
		Runtime:    RuntimeStdioJSONRPC,
		Enabled:    true,
		BinaryPath: exe,
		SHA256:     realSHA,
		Args:       []string{"-test.run=^TestSDLCExtHelperProcess$", "--", "--sdlc-helper-mode", "grants_readiness_true"},
	}
	if _, err := execer.Observe(context.Background(), rogueCfg, Anchor{RepoID: "demo"}, nil); !errors.Is(err, ErrReadinessGrantForbidden) {
		t.Fatalf("expected ErrReadinessGrantForbidden, got %v", err)
	}

	boundedExec := &StdioExecutor{MaxStdout: 512}
	_, err = boundedExec.Observe(context.Background(), ExtensionConfig{
		ID:         "ext.loud",
		Runtime:    RuntimeStdioJSONRPC,
		Enabled:    true,
		BinaryPath: exe,
		SHA256:     realSHA,
		Args:       []string{"-test.run=^TestSDLCExtHelperProcess$", "--", "--sdlc-helper-mode", "oversized_stdout"},
	}, Anchor{RepoID: "demo"}, nil)
	if err == nil || !strings.Contains(err.Error(), "exceeded") {
		t.Fatalf("expected stdout cap error, got %v", err)
	}

	_, err = execer.Observe(context.Background(), ExtensionConfig{
		ID:             "ext.slow",
		Runtime:        RuntimeStdioJSONRPC,
		Enabled:        true,
		BinaryPath:     exe,
		SHA256:         realSHA,
		TimeoutSeconds: 1,
		Args:           []string{"-test.run=^TestSDLCExtHelperProcess$", "--", "--sdlc-helper-mode", "slow"},
	}, Anchor{RepoID: "demo"}, nil)
	if err == nil || !strings.Contains(err.Error(), "timed out") {
		t.Fatalf("expected timeout error, got %v", err)
	}

	var wireAuth string
	upstream := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		wireAuth = r.Header.Get("Authorization")
		_, _ = w.Write([]byte("ok"))
	}))
	defer upstream.Close()
	t.Setenv("UPSTREAM_API_SECRET", "host-only-secret-token-xyz")

	egressExec := &StdioExecutor{
		ResolveSecret: func(slot CredentialSlotConfig) (string, bool) {
			return "host-only-secret-token-xyz", true
		},
		EgressOptionsHook: func(opts *EgressProxyOptions) {
			opts.UpstreamTransport = upstream.Client().Transport
			opts.AllowLoopbackForTest = true
		},
	}
	egressObs, err := egressExec.Observe(context.Background(), ExtensionConfig{
		ID:           "ext.egress",
		Runtime:      RuntimeStdioJSONRPC,
		Enabled:      true,
		BinaryPath:   exe,
		SHA256:       realSHA,
		AllowedHosts: []string{"127.0.0.1"},
		CredentialSlots: map[string]CredentialSlotConfig{
			"api_token": {SlotName: "api_token", Header: "Authorization", Prefix: "Bearer ", EnvVar: "UPSTREAM_API_SECRET"},
		},
		Args: []string{"-test.run=^TestSDLCExtHelperProcess$", "--", "--sdlc-helper-mode", "egress_wire_inject", "--target-url", upstream.URL + "/ping"},
	}, Anchor{RepoID: "demo"}, nil)
	if err != nil {
		t.Fatalf("egress wire inject observe failed: %v", err)
	}
	if wireAuth != "Bearer host-only-secret-token-xyz" {
		t.Fatalf("wire Authorization=%q, want host-injected token", wireAuth)
	}
	if !strings.Contains(egressObs.HealthReason, "http=200") {
		t.Fatalf("unexpected egress health reason: %q", egressObs.HealthReason)
	}

	wasmFile := filepath.Join(decoyDir, "mod.wasm")
	if err := os.WriteFile(wasmFile, []byte("\x00asm\x01\x00\x00\x00"), 0o600); err != nil {
		t.Fatal(err)
	}
	wasmSHA, _ := ComputeFileSHA256(wasmFile)
	wasmExec := &WASMExecutor{}
	if _, err := wasmExec.Observe(context.Background(), ExtensionConfig{
		ID: "ext.wasm", Runtime: RuntimeWASMJSONRPC, Enabled: true, BinaryPath: wasmFile, SHA256: strings.Repeat("0", 64),
	}, Anchor{RepoID: "demo"}); !errors.Is(err, ErrDigestMismatch) {
		t.Fatalf("expected ErrDigestMismatch for tampered wasm, got %v", err)
	}
	wasmObs, err := wasmExec.Observe(context.Background(), ExtensionConfig{
		ID: "ext.wasm", Runtime: RuntimeWASMJSONRPC, Enabled: true, BinaryPath: wasmFile, SHA256: wasmSHA,
	}, Anchor{RepoID: "demo"})
	if err != nil || wasmObs.Health != HealthUnsupportedInMode {
		t.Fatalf("expected unsupported_in_mode for pinned wasm, got %+v err=%v", wasmObs, err)
	}
}

func TestLocalIaCCBOMReceiptsDisabledRuntimeAndZeroRepoWrites(t *testing.T) {
	repoDir := t.TempDir()
	runGit := func(args ...string) string {
		t.Helper()
		full := append([]string{"-C", repoDir, "-c", "commit.gpgSign=false", "-c", "tag.gpgSign=false", "-c", "tag.forceSignAnnotated=false"}, args...)
		cmd := exec.Command("git", full...)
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
		return strings.TrimSpace(string(out))
	}
	writeF := func(rel, body string) {
		t.Helper()
		full := filepath.Join(repoDir, rel)
		if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(full, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	runGit("init", "-b", "main")
	writeF("go.mod", "module example.com/testrepo\n\ngo 1.24\n")
	writeF("cmd/api/main.go", "package main\nfunc main(){}\n")
	writeF("internal/crypto/tls.go", `package crypto
import (
	"crypto/md5"
	"crypto/sha1"
	"crypto/rsa"
	"crypto/ecdsa"
	"crypto/tls"
	"crypto/cipher"
	"crypto/mlkem"
)
func Example() {
	_ = md5.New()
	_ = sha1.New()
	_ = tls.VersionTLS10
	_ = tls.VersionTLS13
	_ = rsa.GenerateKey
	_ = ecdsa.GenerateKey
	_ = cipher.NewGCM
	_ = mlkem.NewDecapsulationKey768
}
`)
	writeF("terraform/prod/main.tf", `
provider "aws" {}
variable "db_password" {
  default = "TF_SECRET_VALUE_MUST_NEVER_LEAK_12345"
}
resource "aws_s3_bucket" "artifacts" {
  bucket = "demo-artifacts"
}
module "network" {
  source = "./modules/net"
}
`)
	writeF("Pulumi.yaml", "name: demo-pulumi\nruntime: go\n")
	writeF("k8s/deploy.yaml", "apiVersion: apps/v1\nkind: Deployment\nmetadata:\n  name: api-server\n---\napiVersion: v1\nkind: Secret\nmetadata:\n  name: db-creds\ndata:\n  password: K8S_SECRET_VALUE_MUST_NEVER_LEAK\n")
	writeF("helm/Chart.yaml", "name: demo-chart\nversion: 0.1.0\n")
	writeF("k8s/kustomization.yaml", "resources:\n  - deploy.yaml\n")
	writeF("Dockerfile", "FROM golang:1.24\nCOPY cmd/api/main.go /app/\n")
	writeF("docker-compose.yml", "services:\n  api:\n    build: .\n")
	writeF("cloudformation/stack.yaml", "AWSTemplateFormatVersion: '2010-09-09'\nResources:\n  AppBucket:\n    Type: AWS::S3::Bucket\n")
	writeF("cdk/cdk.json", `{"app":"npx ts-node bin/app.ts"}`)
	writeF(".github/workflows/ci.yml", "name: CI\njobs:\n  test:\n    runs-on: ubuntu-latest\n    steps:\n      - run: go test ./cmd/api/...\n")
	writeF(".buildkite/pipeline.yml", "steps:\n  - label: build\n    command: go build ./cmd/api\n")
	writeF(".gitlab-ci.yml", "test:\n  script:\n    - go test ./cmd/api\n")
	writeF("migrations/001_init.sql", "CREATE TABLE IF NOT EXISTS widgets (id TEXT PRIMARY KEY);\n")
	writeF("wrangler.toml", "name = \"edge-api\"\nmain = \"cmd/api/main.go\"\n")
	writeF("vercel.json", `{"framework":"nextjs"}`)
	writeF("fly.toml", "app = \"demo-fly-app\"\n")
	writeF("supabase/config.toml", "project_id = \"demo-supa\"\n")

	runGit("add", ".")
	runGit("commit", "-m", "feat: commit 1")
	oldSHA := runGit("rev-parse", "HEAD")

	writeF(".decapod/config.toml", `
[proof.repository_contract]
reviewed_commands_digest = "sha256:1111111111111111111111111111111111111111111111111111111111111111"

[proof.required_profile]
id = "repo.pr-readiness.v1"

[[proof.commands]]
name = "go-test"
description = "Unit tests"
required = true

[darkmatter.sdlc]
project_slug = "testrepo"
service_names = ["api"]
`)
	runGit("add", ".")
	runGit("commit", "-m", "feat: commit 2 with decapod config")
	headSHA := runGit("rev-parse", "HEAD")
	runGit("tag", "v0.1.0")

	writeF(".decapod/governance.json", fmt.Sprintf(`{
  "sections": {
    "validation": {"status": "passed", "candidate_sha": %q},
    "trajectory": {
      "checks": [
        {"name": "old-check", "status": "passed", "candidate_sha": %q},
        {"name": "head-check", "status": "passed", "candidate_sha": %q}
      ]
    }
  }
}`, headSHA, oldSHA, headSHA))

	dbPath := filepath.Join(repoDir, ".decapod", "data", "decapod.db")
	if err := os.MkdirAll(filepath.Dir(dbPath), 0o755); err != nil {
		t.Fatal(err)
	}
	db, err := sql.Open("sqlite", dbPath)
	if err != nil {
		t.Fatal(err)
	}
	for _, stmt := range []struct {
		sql  string
		args []any
	}{
		{`CREATE TABLE proof_events (id TEXT, gate TEXT, result TEXT, ts TEXT, candidate_sha TEXT)`, nil},
		{`INSERT INTO proof_events VALUES ('pe-head', 'go-test', 'passed', '2026-12-15T00:00:00Z', ?)`, []any{headSHA}},
		{`INSERT INTO proof_events VALUES ('pe-old', 'go-test', 'passed', '2026-12-14T00:00:00Z', ?)`, []any{oldSHA}},
		{`CREATE TABLE task_verification (task_id TEXT, last_verified_status TEXT, last_verified_at TEXT, candidate_sha TEXT)`, nil},
		{`INSERT INTO task_verification VALUES ('todo-1', 'verified', '2026-12-15T00:00:00Z', ?)`, []any{oldSHA}},
	} {
		if _, err := db.Exec(stmt.sql, stmt.args...); err != nil {
			t.Fatal(err)
		}
	}
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}

	beforeHashes := snapshotRepoFileHashes(t, repoDir)

	rt := NewLocalRuntimeIntrospector()
	rt.DockerClient = func(string) *http.Client {
		t.Fatal("DockerClient must NEVER be called when local_runtime is disabled by default")
		return nil
	}
	rt.RunCommand = func(context.Context, string, ...string) ([]byte, error) {
		t.Fatal("RunCommand must NEVER be called when local_runtime is disabled by default")
		return nil, nil
	}

	stateDir := t.TempDir()
	host := NewHost(HostOptions{
		StateDir:       stateDir,
		ExplicitConfig: &HostConfig{},
		LocalRuntime:   rt,
	})

	agg, err := host.Observe(context.Background(), ObserveRequest{
		RepoID:   "testrepo",
		RepoRoot: repoDir,
	})
	if err != nil {
		t.Fatalf("Host.Observe failed: %v", err)
	}

	afterHashes := snapshotRepoFileHashes(t, repoDir)
	assertRepoHashesEqual(t, beforeHashes, afterHashes)

	cacheEntries, err := os.ReadDir(filepath.Join(stateDir, "cache"))
	if err != nil || len(cacheEntries) == 0 {
		t.Fatalf("expected 0600 cache files in stateDir/cache, got entries=%d err=%v", len(cacheEntries), err)
	}
	for _, ce := range cacheEntries {
		fi, statErr := os.Lstat(filepath.Join(stateDir, "cache", ce.Name()))
		if statErr != nil || fi.Mode().Perm() != 0o600 {
			t.Fatalf("cache file %s mode=%04o, want 0600", ce.Name(), fi.Mode().Perm())
		}
	}

	if !agg.ReadOnly || agg.GrantsReadiness {
		t.Fatalf("expected read_only=true, grants_readiness=false, got %+v", agg)
	}
	if agg.Anchor.CommitSHA != headSHA || agg.Anchor.HashAlg != "sha1" || agg.Anchor.Tag != "v0.1.0" {
		t.Fatalf("unexpected anchor: %+v", agg.Anchor)
	}

	rawAgg, _ := json.Marshal(agg)
	if strings.Contains(string(rawAgg), "TF_SECRET_VALUE_MUST_NEVER_LEAK_12345") {
		t.Fatal("Terraform secret default value leaked into observation!")
	}
	if strings.Contains(string(rawAgg), "K8S_SECRET_VALUE_MUST_NEVER_LEAK") {
		t.Fatal("Kubernetes Secret data leaked into observation!")
	}
	wantKinds := []string{
		"terraform", "pulumi", "kubernetes", "helm", "kustomize", "docker", "docker_compose",
		"cloudformation", "cdk", "github_actions", "buildkite", "gitlab_ci",
		"sql_migration", "edge_wrangler", "edge_vercel", "edge_fly", "supabase",
	}
	for _, k := range wantKinds {
		if agg.Summary.IaCByKind[k] == 0 {
			t.Fatalf("expected IaC kind %q to be extracted, got map=%v", k, agg.Summary.IaCByKind)
		}
	}

	algoMap := map[string]bool{}
	for _, a := range agg.Summary.CBOMAlgorithms {
		algoMap[a] = true
	}
	for _, wantAlgo := range []string{"MD5", "SHA-1", "TLS-1.0", "TLS-1.3", "RSA", "ECDSA", "AES-GCM", "ML-KEM"} {
		if !algoMap[wantAlgo] {
			t.Fatalf("expected CBOM algorithm %q in %v", wantAlgo, agg.Summary.CBOMAlgorithms)
		}
	}
	if agg.Summary.WeakCryptoFindings == 0 || agg.Summary.QuantumSafeFindings == 0 {
		t.Fatalf("expected both weak and quantum-safe CBOM counts > 0, got %+v", agg.Summary)
	}

	if agg.Summary.ExactHeadReceipts == 0 || agg.Summary.StaleBehindHeadCount == 0 {
		t.Fatalf("expected both exact_head and stale_behind_head receipts, got summary=%+v runs=%+v", agg.Summary, agg.CIRuns)
	}
	foundStaleOld := false
	foundExactHead := false
	for _, run := range agg.CIRuns {
		if run.ID == "sqlite:proof_event:pe-old" && run.BindingStatus == "stale_behind_head" && run.Status == "stale_behind_head" {
			foundStaleOld = true
		}
		if run.ID == "sqlite:proof_event:pe-head" && run.BindingStatus == "exact_head" && run.Status == "passed" {
			foundExactHead = true
		}
	}
	if !foundStaleOld || !foundExactHead {
		t.Fatalf("expected sqlite proof_event #55 exact/stale binding, got runs=%+v", agg.CIRuns)
	}

	foundDisabledRT := false
	for _, ext := range agg.Extensions {
		if ext.ID == localRuntimeExtensionID && ext.Health == HealthDisabled && !ext.Enabled {
			foundDisabledRT = true
		}
	}
	if !foundDisabledRT {
		t.Fatalf("expected builtin.local_runtime to be disabled by default, got %+v", agg.Extensions)
	}
}

func TestOptInLocalRuntimeIntrospectorDockerAppleAndAllowlistedKubectl(t *testing.T) {
	dockerSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || !strings.HasPrefix(r.URL.Path, "/containers/json") {
			t.Fatalf("unexpected docker request: %s %s", r.Method, r.URL.Path)
		}
		_, _ = w.Write([]byte(`[{
			"Id":"abcdef1234567890",
			"Names":["/darkmatter-api"],
			"Image":"darkmatter:local",
			"ImageID":"sha256:1234",
			"State":"running",
			"Ports":[{"PrivatePort":3000,"PublicPort":3000,"Type":"tcp"}],
			"Labels":{
				"com.docker.compose.service":"api",
				"org.opencontainers.image.revision":"aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa",
				"secret_token":"MUST_BE_STRIPPED"
			}
		}]`))
	}))
	defer dockerSrv.Close()

	var cmds []string
	rt := NewLocalRuntimeIntrospector()
	rt.DockerClient = func(string) *http.Client { return dockerSrv.Client() }
	rt.RunCommand = func(_ context.Context, name string, args ...string) ([]byte, error) {
		cmds = append(cmds, name+" "+strings.Join(args, " "))
		if name == "container" {
			return []byte(`[{"id":"apple-ctr-1","status":"running","configuration":{"id":"apple-ctr-1","image":{"reference":"alpine:3.20","digest":"sha256:abcd"},"labels":{"com.decapod.component":"cmd/api"}}}]`), nil
		}
		if name == "kubectl" {
			return []byte(`{"items":[{"metadata":{"name":"api-pod-1","namespace":"dev","labels":{"app.kubernetes.io/component":"api"}},"spec":{"containers":[{"name":"api","image":"api:v1"}]},"status":{"phase":"Running","containerStatuses":[{"imageID":"docker://sha256:999"}]}}]}`), nil
		}
		return nil, errors.New("unexpected command")
	}

	cfg := HostConfig{
		LocalRuntime: LocalRuntimeConfig{
			Enabled:             true,
			Docker:              true,
			DockerSocket:        dockerSrv.URL,
			AppleContainer:      true,
			Kubectl:             true,
			AllowedKubeContexts: []string{"kind-dev"},
		},
	}

	rt.DockerClient = func(string) *http.Client {
		return &http.Client{
			Transport: roundTripFunc(func(req *http.Request) (*http.Response, error) {
				req2 := req.Clone(req.Context())
				req2.URL.Scheme = "http"
				req2.URL.Host = strings.TrimPrefix(dockerSrv.URL, "http://")
				return http.DefaultTransport.RoundTrip(req2)
			}),
		}
	}

	obs, err := rt.Observe(context.Background(), RepoTarget{RepoID: "demo"}, Anchor{RepoID: "demo"}, nil, cfg)
	if err != nil {
		t.Fatalf("Observe local runtime failed: %v", err)
	}
	if obs.Health != HealthActiveFresh || len(obs.RuntimeDeployments) != 3 {
		t.Fatalf("expected 3 runtime deployments (docker+apple+k8s), got health=%s deps=%+v", obs.Health, obs.RuntimeDeployments)
	}
	raw, _ := json.Marshal(obs)
	if strings.Contains(string(raw), "MUST_BE_STRIPPED") {
		t.Fatal("secret label leaked from Docker container!")
	}
	foundKube := false
	for _, c := range cmds {
		if strings.Contains(c, "kubectl --context kind-dev get pods") {
			foundKube = true
		}
	}
	if !foundKube {
		t.Fatalf("expected allowlisted kubectl context call, got %v", cmds)
	}
}

func TestSingleflightRateLimitAndCircuitBreaker(t *testing.T) {

	sf := newSingleflightGroup()
	var calls atomic.Int32
	var wg sync.WaitGroup
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_, _ = sf.do("k1", func() (any, error) {
				calls.Add(1)
				time.Sleep(25 * time.Millisecond)
				return "ok", nil
			})
		}()
	}
	wg.Wait()
	if calls.Load() != 1 {
		t.Fatalf("singleflight calls=%d, want 1", calls.Load())
	}

	now := time.Now()
	clock := func() time.Time { return now }
	rl := newRateLimiterMap(clock)
	if !rl.allow("ext.a", 2) || !rl.allow("ext.a", 2) || rl.allow("ext.a", 2) {
		t.Fatal("rate limiter failed to enforce 2/min cap")
	}

	cb := newCircuitBreakerMap(2, 30*time.Second, clock)
	if !cb.allow("ext.b") || cb.state("ext.b") != "closed" {
		t.Fatal("expected initial circuit closed")
	}
	cb.recordFailure("ext.b")
	cb.recordFailure("ext.b")
	if cb.allow("ext.b") || cb.state("ext.b") != "open" {
		t.Fatal("expected circuit open after 2 failures")
	}
	now = now.Add(31 * time.Second)
	if !cb.allow("ext.b") || cb.state("ext.b") != "half_open" {
		t.Fatal("expected half_open after cooldown")
	}
	cb.recordSuccess("ext.b")
	if cb.state("ext.b") != "closed" {
		t.Fatal("expected closed after success")
	}
}

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func snapshotRepoFileHashes(t *testing.T, root string) map[string]string {
	t.Helper()
	out := map[string]string{}
	err := filepath.Walk(root, func(p string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		if info.IsDir() {
			return nil
		}
		rel, err := filepath.Rel(root, p)
		if err != nil {
			return err
		}
		raw, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		sum := sha256.Sum256(raw)
		out[rel] = hex.EncodeToString(sum[:])
		return nil
	})
	if err != nil {
		t.Fatalf("walk repo for SHA-256 invariance: %v", err)
	}
	return out
}

func assertRepoHashesEqual(t *testing.T, before, after map[string]string) {
	t.Helper()
	if len(before) != len(after) {
		t.Fatalf("repository file count mutated: before=%d after=%d", len(before), len(after))
	}
	for k, hBefore := range before {
		hAfter, ok := after[k]
		if !ok {
			t.Fatalf("repository file disappeared: %s", k)
		}
		if hBefore != hAfter {
			t.Fatalf("repository file mutated (SHA-256 drift): %s", k)
		}
	}
}
