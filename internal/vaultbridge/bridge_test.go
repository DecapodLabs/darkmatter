package vaultbridge

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"sync"
	"testing"
)

func TestVaultBridgeDisabledByDefaultMakesZeroCalls(t *testing.T) {
	bridge := New(Config{
		Enabled: false,
		LookPath: func(string) (string, error) {
			t.Fatal("LookPath must not be called when VaultBridge is disabled")
			return "", nil
		},
		RunCommand: func(context.Context, string, ...string) ([]byte, []byte, error) {
			t.Fatal("RunCommand must not be called when VaultBridge is disabled")
			return nil, nil, nil
		},
	})

	st := bridge.Status(context.Background(), false)
	if st.Enabled || !st.ReadOnly || !st.InMemoryOnly || !st.ZeroDiskWrites || len(st.Providers) != 0 {
		t.Fatalf("unexpected disabled bridge status: %+v", st)
	}
}

func TestVaultBridgeHonestAuthStatusesAndZeroSecretExposure(t *testing.T) {
	secretVaultID := "hvs" + ".CAESIFakeVaultTokenMustNeverAppearInMetadata12345"
	secretAccessor := "accessor-secret-xyz-999"

	bridge := New(Config{
		Enabled:          true,
		AllowedProviders: []string{"aws_sso", "gcloud", "azure", "github", "vercel", "kubectl", "openbao"},
		LookPath: func(bin string) (string, error) {
			if bin == "vercel" {
				return "", errors.New("not found")
			}
			return "/usr/local/bin/" + bin, nil
		},
		LookupEnv: func(k string) (string, bool) {
			if k == "BAO_ADDR" {
				return "https://openbao.internal:8200", true
			}
			return "", false
		},
		RunCommand: func(_ context.Context, name string, args ...string) ([]byte, []byte, error) {
			switch name {
			case "aws":
				return []byte(`{"Account":"123456789012","Arn":"arn:aws:sts::123456789012:assumed-role/ReadOnly/alex"}`), nil, nil
			case "gcloud":
				return nil, []byte("ERROR: (gcloud) Re-authentication required: token has expired"), errors.New("exit 1")
			case "az":
				return nil, []byte("ERROR: AccessDenied (403 Forbidden)"), errors.New("exit 1")
			case "gh":
				return []byte("github.com\n  ✓ Logged in to github.com account example-maintainer (keyring)\n"), nil, nil
			case "kubectl":
				return nil, []byte("error: current-context is not set"), errors.New("exit 1")
			case "bao":
				return []byte(`{"data":{"id":"` + secretVaultID + `","accessor":"` + secretAccessor + `","display_name":"oidc-alex","policies":["read-only"],"renewable":true}}`), nil, nil
			default:
				return nil, nil, errors.New("unexpected")
			}
		},
	})

	st := bridge.Status(context.Background(), true)
	if !st.Enabled || !st.InMemoryOnly || !st.ZeroDiskWrites {
		t.Fatalf("unexpected status flags: %+v", st)
	}

	byID := map[string]ProviderMetadata{}
	for _, p := range st.Providers {
		if !IsValidAuthStatus(p.AuthStatus) {
			t.Fatalf("invalid auth_status %q for %s", p.AuthStatus, p.Provider)
		}
		byID[p.Provider] = p
	}

	if byID["aws_sso"].AuthStatus != AuthStatusAuthenticatedSSO || byID["aws_sso"].AccountID != "123456789012" {
		t.Fatalf("aws_sso=%+v", byID["aws_sso"])
	}
	if byID["gcloud"].AuthStatus != AuthStatusAuthExpired {
		t.Fatalf("gcloud=%+v, want auth_expired", byID["gcloud"])
	}
	if byID["azure"].AuthStatus != AuthStatusPermissionDenied {
		t.Fatalf("azure=%+v, want permission_denied", byID["azure"])
	}
	if byID["vercel"].AuthStatus != AuthStatusCLIMissing {
		t.Fatalf("vercel=%+v, want cli_missing", byID["vercel"])
	}
	if byID["kubectl"].AuthStatus != AuthStatusUnconfigured {
		t.Fatalf("kubectl=%+v, want unconfigured", byID["kubectl"])
	}
	if byID["github"].AuthStatus != AuthStatusAuthenticatedSSO || byID["github"].Principal != "example-maintainer" {
		t.Fatalf("github=%+v", byID["github"])
	}
	if byID["openbao"].AuthStatus != AuthStatusAuthenticatedSSO || byID["openbao"].Principal != "oidc-alex" {
		t.Fatalf("openbao=%+v", byID["openbao"])
	}

	raw, err := json.Marshal(st)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(raw), secretVaultID) || strings.Contains(string(raw), secretAccessor) {
		t.Fatalf("plaintext secret leaked in VaultBridge response: %s", string(raw))
	}

	var wg sync.WaitGroup
	for i := 0; i < 6; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			_ = bridge.Status(context.Background(), false)
			if i == 3 {
				bridge.Clear()
			}
		}(i)
	}
	wg.Wait()
}
