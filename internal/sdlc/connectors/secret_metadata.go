package connectors

import (
	"context"
	"encoding/json"
	"fmt"
	"sort"
	"strings"

	"github.com/DecapodLabs/darkmatter/internal/sdlc"
)

type vaultConnector struct{}

func (c *vaultConnector) ID() string          { return "vault" }
func (c *vaultConnector) DisplayName() string { return "HashiCorp Vault / OpenBao (Metadata Only)" }
func (c *vaultConnector) Category() Category  { return CategorySecretMetadata }
func (c *vaultConnector) Capabilities() []string {
	return []string{"seal_health", "mounts_metadata", "lease_rotation_health", "zero_secret_values"}
}
func (c *vaultConnector) DefaultAllowedHosts() []string {
	return []string{"*.vault.hashicorp.cloud", "*.openbao.org"}
}
func (c *vaultConnector) CredentialSlots() []string { return []string{"vault_token"} }

func (c *vaultConnector) Health(ctx context.Context, cfg ConnectorConfig, client *sdlc.EgressClient) ConnectorHealth {
	return standardHealthProbe(ctx, c, cfg, client, "/v1/sys/health", nil)
}

func (c *vaultConnector) Observe(ctx context.Context, req ObserveRequest, client *sdlc.EgressClient) (sdlc.Observation, error) {
	return standardObserve(ctx, c, req, client, "/v1/sys/mounts", nil)
}

func (c *vaultConnector) ParsePayload(raw []byte, anchor sdlc.Anchor, _ map[string]string) (sdlc.Observation, error) {

	var doc struct {
		Initialized bool   `json:"initialized"`
		Sealed      bool   `json:"sealed"`
		Standby     bool   `json:"standby"`
		Version     string `json:"version"`
		ClusterName string `json:"cluster_name"`
		Mounts      map[string]struct {
			Type        string `json:"type"`
			Description string `json:"description"`
			Options     struct {
				Version string `json:"version"`
			} `json:"options"`
			Config struct {
				DefaultLeaseTTL int `json:"default_lease_ttl"`
				MaxLeaseTTL     int `json:"max_lease_ttl"`
			} `json:"config"`
		} `json:"mounts"`
		Leases []struct {
			Mount       string `json:"mount"`
			Renewable   bool   `json:"renewable"`
			TTLSeconds  int    `json:"ttl_seconds"`
			ExpireTime  string `json:"expire_time"`
			LastRotated string `json:"last_rotated"`
		} `json:"leases"`
	}
	if err := json.Unmarshal(raw, &doc); err != nil {
		return sdlc.Observation{}, fmt.Errorf("parse vault metadata payload: %w", err)
	}

	obs := NewBaseObservation(c.ID(), anchor)
	const comp = "infra/secrets"

	if doc.Version != "" || doc.ClusterName != "" || doc.Initialized || doc.Sealed {
		sev := "info"
		if doc.Sealed {
			sev = "high"
		}
		obs.TelemetrySignals = append(obs.TelemetrySignals, sdlc.TelemetrySignal{
			ID:          "vault:sys:health",
			Kind:        "secret_metadata",
			Category:    "vault_health",
			Severity:    sev,
			ComponentID: comp,
			Title:       fmt.Sprintf("Vault/OpenBao cluster %s health", ScrubString(nonEmptyStr(doc.ClusterName, "default"))),
			Summary:     fmt.Sprintf("initialized=%t sealed=%t standby=%t version=%s", doc.Initialized, doc.Sealed, doc.Standby, ScrubString(doc.Version)),
			Attributes: ScrubMap(map[string]string{
				"initialized": fmt.Sprintf("%t", doc.Initialized),
				"sealed":      fmt.Sprintf("%t", doc.Sealed),
				"standby":     fmt.Sprintf("%t", doc.Standby),
				"version":     doc.Version,
				"cluster":     doc.ClusterName,
			}),
			Anchor: anchorWithCommit(anchor, anchor.CommitSHA, comp),
		})
	}

	mountPaths := make([]string, 0, len(doc.Mounts))
	for mp := range doc.Mounts {
		mountPaths = append(mountPaths, mp)
	}
	sort.Strings(mountPaths)
	for _, mp := range mountPaths {
		m := doc.Mounts[mp]
		obs.TelemetrySignals = append(obs.TelemetrySignals, sdlc.TelemetrySignal{
			ID:          "vault:mount:" + ScrubString(strings.Trim(mp, "/")),
			Kind:        "secret_metadata",
			Category:    "secret_mount",
			Severity:    "info",
			ComponentID: comp,
			Title:       fmt.Sprintf("Vault mount %s (%s)", ScrubString(mp), ScrubString(m.Type)),
			Summary:     ScrubString(m.Description),
			Attributes: ScrubMap(map[string]string{
				"mount_path":        mp,
				"engine_type":       m.Type,
				"kv_version":        m.Options.Version,
				"default_lease_ttl": fmt.Sprintf("%d", m.Config.DefaultLeaseTTL),
				"max_lease_ttl":     fmt.Sprintf("%d", m.Config.MaxLeaseTTL),
			}),
			Anchor: anchorWithCommit(anchor, anchor.CommitSHA, comp),
		})
	}

	for i, lease := range doc.Leases {
		sev := "info"
		if lease.TTLSeconds > 0 && lease.TTLSeconds < 3600 {
			sev = "medium"
		}
		obs.TelemetrySignals = append(obs.TelemetrySignals, sdlc.TelemetrySignal{
			ID:          fmt.Sprintf("vault:lease:%s:%d", ScrubString(lease.Mount), i),
			Kind:        "secret_metadata",
			Category:    "lease_health",
			Severity:    sev,
			ComponentID: comp,
			Title:       fmt.Sprintf("Lease health for mount %s", ScrubString(lease.Mount)),
			Summary:     fmt.Sprintf("renewable=%t ttl_seconds=%d expire_time=%s", lease.Renewable, lease.TTLSeconds, ScrubString(lease.ExpireTime)),
			Attributes: ScrubMap(map[string]string{
				"mount":        lease.Mount,
				"renewable":    fmt.Sprintf("%t", lease.Renewable),
				"ttl_seconds":  fmt.Sprintf("%d", lease.TTLSeconds),
				"expire_time":  lease.ExpireTime,
				"last_rotated": lease.LastRotated,
			}),
			Anchor: anchorWithCommit(anchor, anchor.CommitSHA, comp),
		})
	}

	obs.HealthReason = fmt.Sprintf("Observed %d Vault/OpenBao metadata signals (zero secret values).", len(obs.TelemetrySignals))
	return obs, nil
}

type awsSecretsManagerConnector struct{}

func (c *awsSecretsManagerConnector) ID() string          { return "aws_secrets_manager" }
func (c *awsSecretsManagerConnector) DisplayName() string { return "AWS Secrets Manager (Metadata Only)" }
func (c *awsSecretsManagerConnector) Category() Category  { return CategorySecretMetadata }
func (c *awsSecretsManagerConnector) Capabilities() []string {
	return []string{"secret_inventory", "rotation_health", "kms_binding", "zero_secret_values"}
}
func (c *awsSecretsManagerConnector) DefaultAllowedHosts() []string {
	return []string{"secretsmanager.*.amazonaws.com", "*.amazonaws.com"}
}
func (c *awsSecretsManagerConnector) CredentialSlots() []string { return []string{"aws_auth"} }

func (c *awsSecretsManagerConnector) Health(ctx context.Context, cfg ConnectorConfig, client *sdlc.EgressClient) ConnectorHealth {
	return standardHealthProbe(ctx, c, cfg, client, "/health", nil)
}

func (c *awsSecretsManagerConnector) Observe(ctx context.Context, req ObserveRequest, client *sdlc.EgressClient) (sdlc.Observation, error) {
	return standardObserve(ctx, c, req, client, "/secrets/metadata", nil)
}

func (c *awsSecretsManagerConnector) ParsePayload(raw []byte, anchor sdlc.Anchor, _ map[string]string) (sdlc.Observation, error) {

	var doc struct {
		SecretList []struct {
			ARN                     string `json:"ARN"`
			Name                    string `json:"Name"`
			KmsKeyId                string `json:"KmsKeyId"`
			RotationEnabled         bool   `json:"RotationEnabled"`
			LastRotatedDate         string `json:"LastRotatedDate"`
			LastChangedDate         string `json:"LastChangedDate"`
			NextRotationDate        string `json:"NextRotationDate"`
			RotationIntervalDays    int    `json:"RotationIntervalDays"`
			PrimaryRegion           string `json:"PrimaryRegion"`
			OwningService           string `json:"OwningService"`
			RotationOverdue         bool   `json:"RotationOverdue"`
			Tags                    []struct {
				Key   string `json:"Key"`
				Value string `json:"Value"`
			} `json:"Tags"`
		} `json:"SecretList"`
	}
	if err := json.Unmarshal(raw, &doc); err != nil {
		return sdlc.Observation{}, fmt.Errorf("parse aws_secrets_manager payload: %w", err)
	}

	obs := NewBaseObservation(c.ID(), anchor)
	const comp = "infra/secrets"

	for _, sec := range doc.SecretList {
		sev := "info"
		if sec.RotationOverdue {
			sev = "high"
		} else if !sec.RotationEnabled {
			sev = "medium"
		}
		attrs := map[string]string{
			"name":             sec.Name,
			"arn":              sec.ARN,
			"kms_key_id":       sec.KmsKeyId,
			"rotation_enabled": fmt.Sprintf("%t", sec.RotationEnabled),
			"last_rotated":     sec.LastRotatedDate,
			"last_changed":     sec.LastChangedDate,
			"next_rotation":    sec.NextRotationDate,
			"region":           sec.PrimaryRegion,
			"owning_service":   sec.OwningService,
		}
		if sec.RotationIntervalDays > 0 {
			attrs["rotation_days"] = fmt.Sprintf("%d", sec.RotationIntervalDays)
		}
		obs.TelemetrySignals = append(obs.TelemetrySignals, sdlc.TelemetrySignal{
			ID:          "aws_sm:meta:" + ScrubString(nonEmptyStr(sec.Name, sec.ARN)),
			Kind:        "secret_metadata",
			Category:    "rotation_health",
			Severity:    sev,
			ComponentID: comp,
			Title:       "AWS Secret metadata: " + ScrubString(sec.Name),
			Summary:     fmt.Sprintf("rotation_enabled=%t overdue=%t kms=%s", sec.RotationEnabled, sec.RotationOverdue, ScrubString(nonEmptyStr(sec.KmsKeyId, "default"))),
			Attributes:  ScrubMap(attrs),
			Anchor:      anchorWithCommit(anchor, anchor.CommitSHA, comp),
		})
	}
	obs.HealthReason = fmt.Sprintf("Observed %d AWS Secrets Manager metadata records (zero secret values).", len(obs.TelemetrySignals))
	return obs, nil
}

type gcpSecretManagerConnector struct{}

func (c *gcpSecretManagerConnector) ID() string          { return "gcp_secret_manager" }
func (c *gcpSecretManagerConnector) DisplayName() string { return "GCP Secret Manager (Metadata Only)" }
func (c *gcpSecretManagerConnector) Category() Category  { return CategorySecretMetadata }
func (c *gcpSecretManagerConnector) Capabilities() []string {
	return []string{"secret_inventory", "replication_policy", "rotation_health", "zero_secret_values"}
}
func (c *gcpSecretManagerConnector) DefaultAllowedHosts() []string {
	return []string{"secretmanager.googleapis.com"}
}
func (c *gcpSecretManagerConnector) CredentialSlots() []string { return []string{"gcp_oauth"} }

func (c *gcpSecretManagerConnector) Health(ctx context.Context, cfg ConnectorConfig, client *sdlc.EgressClient) ConnectorHealth {
	return standardHealthProbe(ctx, c, cfg, client, "/v1/projects/health", nil)
}

func (c *gcpSecretManagerConnector) Observe(ctx context.Context, req ObserveRequest, client *sdlc.EgressClient) (sdlc.Observation, error) {
	return standardObserve(ctx, c, req, client, "/v1/secrets", nil)
}

func (c *gcpSecretManagerConnector) ParsePayload(raw []byte, anchor sdlc.Anchor, _ map[string]string) (sdlc.Observation, error) {

	var doc struct {
		Secrets []struct {
			Name        string            `json:"name"`
			CreateTime  string            `json:"createTime"`
			ExpireTime  string            `json:"expireTime"`
			Labels      map[string]string `json:"labels"`
			Replication struct {
				Automatic   *struct{} `json:"automatic"`
				UserManaged *struct {
					Replicas []struct {
						Location string `json:"location"`
					} `json:"replicas"`
				} `json:"userManaged"`
			} `json:"replication"`
			Rotation struct {
				NextRotationTime string `json:"nextRotationTime"`
				RotationPeriod   string `json:"rotationPeriod"`
			} `json:"rotation"`
			VersionCount int `json:"versionCount"`
		} `json:"secrets"`
	}
	if err := json.Unmarshal(raw, &doc); err != nil {
		return sdlc.Observation{}, fmt.Errorf("parse gcp_secret_manager payload: %w", err)
	}

	obs := NewBaseObservation(c.ID(), anchor)
	const comp = "infra/secrets"

	for _, sec := range doc.Secrets {
		repMode := "automatic"
		if sec.Replication.UserManaged != nil {
			repMode = fmt.Sprintf("user_managed(%d)", len(sec.Replication.UserManaged.Replicas))
		}
		sev := "info"
		if sec.Rotation.RotationPeriod == "" {
			sev = "low"
		}
		attrs := map[string]string{
			"name":               sec.Name,
			"replication":        repMode,
			"rotation_period":    sec.Rotation.RotationPeriod,
			"next_rotation_time": sec.Rotation.NextRotationTime,
			"expire_time":        sec.ExpireTime,
			"version_count":      fmt.Sprintf("%d", sec.VersionCount),
		}
		obs.TelemetrySignals = append(obs.TelemetrySignals, sdlc.TelemetrySignal{
			ID:          "gcp_sm:meta:" + ScrubString(sec.Name),
			Kind:        "secret_metadata",
			Category:    "rotation_health",
			Severity:    sev,
			ComponentID: comp,
			Title:       "GCP Secret metadata: " + ScrubString(sec.Name),
			Summary:     fmt.Sprintf("replication=%s rotation=%s versions=%d", repMode, ScrubString(nonEmptyStr(sec.Rotation.RotationPeriod, "unconfigured")), sec.VersionCount),
			Attributes:  ScrubMap(attrs),
			Anchor:      anchorWithCommit(anchor, anchor.CommitSHA, comp),
		})
	}
	obs.HealthReason = fmt.Sprintf("Observed %d GCP Secret Manager metadata records (zero secret values).", len(obs.TelemetrySignals))
	return obs, nil
}

type azureKeyVaultConnector struct{}

func (c *azureKeyVaultConnector) ID() string          { return "azure_key_vault" }
func (c *azureKeyVaultConnector) DisplayName() string { return "Azure Key Vault (Metadata Only)" }
func (c *azureKeyVaultConnector) Category() Category  { return CategorySecretMetadata }
func (c *azureKeyVaultConnector) Capabilities() []string {
	return []string{"secret_properties", "expiry_health", "recovery_policy", "zero_secret_values"}
}
func (c *azureKeyVaultConnector) DefaultAllowedHosts() []string { return []string{"*.vault.azure.net"} }
func (c *azureKeyVaultConnector) CredentialSlots() []string     { return []string{"azure_kv_token"} }

func (c *azureKeyVaultConnector) Health(ctx context.Context, cfg ConnectorConfig, client *sdlc.EgressClient) ConnectorHealth {
	return standardHealthProbe(ctx, c, cfg, client, "/secrets?maxresults=1&api-version=7.4", nil)
}

func (c *azureKeyVaultConnector) Observe(ctx context.Context, req ObserveRequest, client *sdlc.EgressClient) (sdlc.Observation, error) {
	return standardObserve(ctx, c, req, client, "/secrets?api-version=7.4", nil)
}

func (c *azureKeyVaultConnector) ParsePayload(raw []byte, anchor sdlc.Anchor, _ map[string]string) (sdlc.Observation, error) {

	var doc struct {
		Value []struct {
			ID          string            `json:"id"`
			ContentType string            `json:"contentType"`
			Managed     bool              `json:"managed"`
			Tags        map[string]string `json:"tags"`
			Attributes  struct {
				Enabled       bool   `json:"enabled"`
				Created       int64  `json:"created"`
				Updated       int64  `json:"updated"`
				Expires       int64  `json:"exp"`
				NotBefore     int64  `json:"nbf"`
				RecoveryLevel string `json:"recoveryLevel"`
			} `json:"attributes"`
		} `json:"value"`
	}
	if err := json.Unmarshal(raw, &doc); err != nil {
		return sdlc.Observation{}, fmt.Errorf("parse azure_key_vault payload: %w", err)
	}

	obs := NewBaseObservation(c.ID(), anchor)
	const comp = "infra/secrets"

	for _, item := range doc.Value {
		sev := "info"
		if !item.Attributes.Enabled {
			sev = "low"
		}
		attrs := map[string]string{
			"id":             item.ID,
			"enabled":        fmt.Sprintf("%t", item.Attributes.Enabled),
			"managed":        fmt.Sprintf("%t", item.Managed),
			"content_type":   item.ContentType,
			"recovery_level": item.Attributes.RecoveryLevel,
			"updated_epoch":  fmt.Sprintf("%d", item.Attributes.Updated),
		}
		if item.Attributes.Expires > 0 {
			attrs["expires_epoch"] = fmt.Sprintf("%d", item.Attributes.Expires)
		}
		obs.TelemetrySignals = append(obs.TelemetrySignals, sdlc.TelemetrySignal{
			ID:          "azure_kv:meta:" + ScrubString(item.ID),
			Kind:        "secret_metadata",
			Category:    "key_vault_properties",
			Severity:    sev,
			ComponentID: comp,
			Title:       "Azure Key Vault property: " + ScrubString(item.ID),
			Summary:     fmt.Sprintf("enabled=%t recovery=%s managed=%t", item.Attributes.Enabled, ScrubString(item.Attributes.RecoveryLevel), item.Managed),
			Attributes:  ScrubMap(attrs),
			Anchor:      anchorWithCommit(anchor, anchor.CommitSHA, comp),
		})
	}
	obs.HealthReason = fmt.Sprintf("Observed %d Azure Key Vault property records (zero secret values).", len(obs.TelemetrySignals))
	return obs, nil
}
