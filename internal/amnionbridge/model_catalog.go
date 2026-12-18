package amnionbridge

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"regexp"
	"strings"
	"time"
)

const (
	modelCatalogSchema   = "pincher.model_catalog.v1"
	maxModelCatalogBytes = 1 << 20
	maxCatalogModels     = 512
)

var providerRevisionPattern = regexp.MustCompile(`^cfg_[a-f0-9]{16}$`)

type providerIdentity struct {
	Revision  string
	Name      string
	Egress    string
	BaseURL   string
	HasAPIKey bool
}

func (b *Bridge) modelCatalogProvider(ctx context.Context, child *childRuntime) (providerIdentity, error) {
	raw, err := b.fetchRedactedProvider(ctx, child)
	if err != nil {
		return providerIdentity{}, err
	}
	fields, _ := raw.(map[string]any)
	revision, _ := fields["config_revision"].(string)
	name, _ := fields["provider_name"].(string)
	if name == "" {
		name, _ = fields["provider"].(string)
	}
	scope, _ := fields["egress_scope"].(string)
	baseURL, _ := fields["base_url"].(string)
	hasKey, explicitKey := fields["has_api_key"].(bool)
	if !explicitKey {
		source, _ := fields["key_source"].(string)
		configured, _ := fields["configured"].(bool)
		hasKey = configured && source != "none" && source != "fixture" && source != "local:ollama"
	}
	return providerIdentity{Revision: revision, Name: name, Egress: scope, BaseURL: baseURL, HasAPIKey: hasKey}, nil
}

func (identity providerIdentity) changesEndpoint(provider, baseURL string) bool {
	return (provider != "" && provider != identity.Name) ||
		(baseURL != "" && strings.TrimRight(baseURL, "/") != strings.TrimRight(identity.BaseURL, "/"))
}

type modelCatalogFailure struct {
	Kind      string `json:"kind"`
	Retryable bool   `json:"retryable"`
}

type catalogModel struct {
	ID               string   `json:"id"`
	DisplayLabel     string   `json:"display_label"`
	Provider         string   `json:"provider"`
	EgressScope      string   `json:"egress_scope"`
	ReasoningMode    string   `json:"reasoning_mode"`
	SupportedEfforts []string `json:"supported_efforts"`
	Availability     string   `json:"availability"`
}

type modelCatalog struct {
	SchemaVersion         string               `json:"schema_version"`
	ConfigRevision        string               `json:"config_revision"`
	Provider              string               `json:"provider"`
	EgressScope           string               `json:"egress_scope"`
	ManualOverrideAllowed bool                 `json:"manual_override_allowed"`
	Freshness             string               `json:"observed_freshness"`
	ObservedAt            time.Time            `json:"observed_at"`
	Models                []catalogModel       `json:"models"`
	Error                 *modelCatalogFailure `json:"error,omitempty"`
}

func (b *Bridge) handleGetModels(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 30*time.Second)
	defer cancel()
	child, err := b.ensurePincherRunning(ctx)
	if err != nil {
		writeJSONError(w, http.StatusServiceUnavailable, "runtime_unavailable", "The local Pincher runtime is unavailable.")
		return
	}

	b.providerMu.Lock()
	defer b.providerMu.Unlock()
	identity, err := b.modelCatalogProvider(ctx, child)
	if err != nil {
		writeJSONError(w, http.StatusBadGateway, "provider_unavailable", "The provider configuration is unavailable.")
		return
	}
	if !providerRevisionPattern.MatchString(identity.Revision) {
		writeJSONError(w, http.StatusNotImplemented, "model_catalog_unsupported", "This Pincher release does not report a model catalog.")
		return
	}
	catalog, err := b.fetchModelCatalog(ctx, child)
	if err != nil {
		writeJSONError(w, http.StatusBadGateway, "model_catalog_unavailable", "The configured provider's model catalog is unavailable.")
		return
	}
	current, err := b.modelCatalogProvider(ctx, child)
	if err != nil || current != identity || catalog.Provider != identity.Name || catalog.EgressScope != identity.Egress {
		writeJSONError(w, http.StatusConflict, "provider_configuration_changed", "The provider configuration changed. Refresh the model catalog.")
		return
	}
	catalog.ConfigRevision = current.Revision
	if catalog.Models == nil {
		catalog.Models = []catalogModel{}
	}
	writeJSON(w, http.StatusOK, catalog)
}

func (b *Bridge) fetchModelCatalog(ctx context.Context, child *childRuntime) (modelCatalog, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, child.baseURL+"/v1/models", nil)
	if err != nil {
		return modelCatalog{}, err
	}
	req.Header.Set("Authorization", "Bearer "+child.bearerToken)
	req.Header.Set("Accept", "application/json")
	resp, err := b.httpClient.Do(req)
	if err != nil {
		return modelCatalog{}, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return modelCatalog{}, fmt.Errorf("model catalog returned HTTP %d", resp.StatusCode)
	}
	data, err := io.ReadAll(io.LimitReader(resp.Body, maxModelCatalogBytes+1))
	if err != nil {
		return modelCatalog{}, err
	}
	var catalog modelCatalog
	if len(data) > maxModelCatalogBytes || json.Unmarshal(data, &catalog) != nil ||
		catalog.SchemaVersion != modelCatalogSchema || len(catalog.Models) > maxCatalogModels {
		return modelCatalog{}, fmt.Errorf("invalid Pincher model catalog")
	}
	return catalog, nil
}
