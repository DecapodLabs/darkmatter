package connectors

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/DecapodLabs/darkmatter/internal/sdlc"
)

type awsCloudWatchConnector struct{}

func (c *awsCloudWatchConnector) ID() string          { return "aws_cloudwatch" }
func (c *awsCloudWatchConnector) DisplayName() string { return "AWS CloudWatch" }
func (c *awsCloudWatchConnector) Category() Category  { return CategoryObservability }
func (c *awsCloudWatchConnector) Capabilities() []string {
	return []string{"metric_alarms", "bounded_metrics", "slo_correlation"}
}
func (c *awsCloudWatchConnector) DefaultAllowedHosts() []string {
	return []string{"monitoring.*.amazonaws.com", "*.amazonaws.com"}
}
func (c *awsCloudWatchConnector) CredentialSlots() []string { return []string{"aws_auth"} }

func (c *awsCloudWatchConnector) Health(ctx context.Context, cfg ConnectorConfig, client *sdlc.EgressClient) ConnectorHealth {
	return standardHealthProbe(ctx, c, cfg, client, "/health", nil)
}

func (c *awsCloudWatchConnector) Observe(ctx context.Context, req ObserveRequest, client *sdlc.EgressClient) (sdlc.Observation, error) {
	return standardObserve(ctx, c, req, client, "/v1/alarms", nil)
}

func (c *awsCloudWatchConnector) ParsePayload(raw []byte, anchor sdlc.Anchor, _ map[string]string) (sdlc.Observation, error) {
	var doc struct {
		MetricAlarms []struct {
			AlarmName        string `json:"AlarmName"`
			AlarmArn         string `json:"AlarmArn"`
			StateValue       string `json:"StateValue"`
			StateReason      string `json:"StateReason"`
			MetricName       string `json:"MetricName"`
			Namespace        string `json:"Namespace"`
			Service          string `json:"Service"`
			RepoPath         string `json:"RepoPath"`
			CommitSHA        string `json:"CommitSha"`
			StateUpdatedAt   string `json:"StateUpdatedTimestamp"`
			Dimensions       []struct {
				Name  string `json:"Name"`
				Value string `json:"Value"`
			} `json:"Dimensions"`
		} `json:"MetricAlarms"`
		Metrics []struct {
			Name      string  `json:"MetricName"`
			Namespace string  `json:"Namespace"`
			Value     float64 `json:"Value"`
			Unit      string  `json:"Unit"`
			Service   string  `json:"Service"`
			CommitSHA string  `json:"CommitSha"`
		} `json:"Metrics"`
	}
	if err := json.Unmarshal(raw, &doc); err != nil {
		return sdlc.Observation{}, fmt.Errorf("parse aws_cloudwatch payload: %w", err)
	}

	obs := NewBaseObservation(c.ID(), anchor)
	for _, al := range doc.MetricAlarms {
		svc := al.Service
		sha := extractCommitSHA(al.CommitSHA)
		dims := map[string]string{
			"state":     al.StateValue,
			"metric":    al.MetricName,
			"namespace": al.Namespace,
		}
		for _, d := range al.Dimensions {
			if strings.EqualFold(d.Name, "ServiceName") || strings.EqualFold(d.Name, "FunctionName") {
				if svc == "" {
					svc = d.Value
				}
			}
			if strings.EqualFold(d.Name, "CommitSha") && sha == "" {
				sha = extractCommitSHA(d.Value)
			}
			dims["dim_"+strings.ToLower(d.Name)] = d.Value
		}
		comp := resolveComponent(al.RepoPath, svc, "observability/cloudwatch")
		sev := "info"
		switch strings.ToUpper(strings.TrimSpace(al.StateValue)) {
		case "ALARM":
			sev = "high"
		case "INSUFFICIENT_DATA":
			sev = "medium"
		}
		obs.TelemetrySignals = append(obs.TelemetrySignals, sdlc.TelemetrySignal{
			ID:          "cloudwatch:alarm:" + ScrubString(nonEmptyStr(al.AlarmArn, al.AlarmName)),
			Kind:        "alert",
			Category:    "cloudwatch_alarm",
			Severity:    sev,
			Path:        ScrubString(al.RepoPath),
			ComponentID: comp,
			Title:       fmt.Sprintf("CloudWatch %s [%s]", ScrubString(al.AlarmName), ScrubString(al.StateValue)),
			Summary:     ScrubString(al.StateReason),
			Attributes:  ScrubMap(dims),
			ObservedAt:  ScrubString(al.StateUpdatedAt),
			Anchor:      anchorWithCommit(anchor, sha, comp),
		})
	}
	for i, m := range doc.Metrics {
		sha := extractCommitSHA(m.CommitSHA)
		comp := resolveComponent("", m.Service, "observability/cloudwatch")
		obs.TelemetrySignals = append(obs.TelemetrySignals, sdlc.TelemetrySignal{
			ID:          fmt.Sprintf("cloudwatch:metric:%s:%d", ScrubString(m.Name), i),
			Kind:        "metric",
			Category:    "cloudwatch_metric",
			Severity:    "info",
			ComponentID: comp,
			Title:       fmt.Sprintf("CloudWatch metric %s/%s", ScrubString(m.Namespace), ScrubString(m.Name)),
			Summary:     fmt.Sprintf("%.4f %s", m.Value, ScrubString(m.Unit)),
			Attributes:  ScrubMap(map[string]string{"namespace": m.Namespace, "metric": m.Name, "unit": m.Unit}),
			Anchor:      anchorWithCommit(anchor, sha, comp),
		})
	}
	obs.HealthReason = fmt.Sprintf("Observed %d CloudWatch alarms/metrics (read-only).", len(obs.TelemetrySignals))
	return obs, nil
}

type datadogConnector struct{}

func (c *datadogConnector) ID() string          { return "datadog" }
func (c *datadogConnector) DisplayName() string { return "Datadog" }
func (c *datadogConnector) Category() Category  { return CategoryObservability }
func (c *datadogConnector) Capabilities() []string {
	return []string{"monitors", "slos", "service_catalog", "commit_correlation"}
}
func (c *datadogConnector) DefaultAllowedHosts() []string {
	return []string{"api.datadoghq.com", "api.datadoghq.eu", "api.us5.datadoghq.com"}
}
func (c *datadogConnector) CredentialSlots() []string { return []string{"dd_api_key", "dd_app_key"} }

func (c *datadogConnector) Health(ctx context.Context, cfg ConnectorConfig, client *sdlc.EgressClient) ConnectorHealth {
	return standardHealthProbe(ctx, c, cfg, client, "/api/v1/validate", nil)
}

func (c *datadogConnector) Observe(ctx context.Context, req ObserveRequest, client *sdlc.EgressClient) (sdlc.Observation, error) {
	return standardObserve(ctx, c, req, client, "/api/v1/monitor", nil)
}

func (c *datadogConnector) ParsePayload(raw []byte, anchor sdlc.Anchor, _ map[string]string) (sdlc.Observation, error) {
	var doc struct {
		Monitors []struct {
			ID           int64    `json:"id"`
			Name         string   `json:"name"`
			Type         string   `json:"type"`
			OverallState string   `json:"overall_state"`
			Message      string   `json:"message"`
			Tags         []string `json:"tags"`
			Service      string   `json:"service"`
			CommitSHA    string   `json:"commit_sha"`
			RepoPath     string   `json:"repo_path"`
		} `json:"monitors"`
		SLOs []struct {
			ID           string  `json:"id"`
			Name         string  `json:"name"`
			Target       float64 `json:"target_threshold"`
			Current      float64 `json:"sli_value"`
			ErrorBudget  float64 `json:"error_budget_remaining"`
			Service      string  `json:"service"`
			CommitSHA    string  `json:"commit_sha"`
		} `json:"slos"`
	}
	if err := json.Unmarshal(raw, &doc); err != nil {
		return sdlc.Observation{}, fmt.Errorf("parse datadog payload: %w", err)
	}

	obs := NewBaseObservation(c.ID(), anchor)
	for _, mon := range doc.Monitors {
		svc := mon.Service
		sha := extractCommitSHA(mon.CommitSHA)
		for _, tag := range mon.Tags {
			if strings.HasPrefix(tag, "service:") && svc == "" {
				svc = strings.TrimPrefix(tag, "service:")
			}
			if (strings.HasPrefix(tag, "git.commit.sha:") || strings.HasPrefix(tag, "version:")) && sha == "" {
				parts := strings.SplitN(tag, ":", 2)
				if len(parts) == 2 {
					sha = extractCommitSHA(parts[1])
				}
			}
		}
		comp := resolveComponent(mon.RepoPath, svc, "observability/datadog")
		sev := "info"
		switch strings.ToLower(strings.TrimSpace(mon.OverallState)) {
		case "alert":
			sev = "high"
		case "warn":
			sev = "medium"
		}
		obs.TelemetrySignals = append(obs.TelemetrySignals, sdlc.TelemetrySignal{
			ID:          fmt.Sprintf("datadog:monitor:%d", mon.ID),
			Kind:        "alert",
			Category:    "datadog_monitor",
			Severity:    sev,
			Path:        ScrubString(mon.RepoPath),
			ComponentID: comp,
			Title:       fmt.Sprintf("Datadog Monitor %s [%s]", ScrubString(mon.Name), ScrubString(mon.OverallState)),
			Summary:     ScrubString(mon.Message),
			Attributes: ScrubMap(map[string]string{
				"monitor_type":  mon.Type,
				"overall_state": mon.OverallState,
				"service":       svc,
			}),
			Anchor: anchorWithCommit(anchor, sha, comp),
		})
	}
	for _, slo := range doc.SLOs {
		sha := extractCommitSHA(slo.CommitSHA)
		comp := resolveComponent("", slo.Service, "observability/datadog")
		sev := "info"
		if slo.Current > 0 && slo.Target > 0 && slo.Current < slo.Target {
			sev = "high"
		} else if slo.ErrorBudget > 0 && slo.ErrorBudget < 20 {
			sev = "medium"
		}
		obs.TelemetrySignals = append(obs.TelemetrySignals, sdlc.TelemetrySignal{
			ID:          "datadog:slo:" + ScrubString(nonEmptyStr(slo.ID, slo.Name)),
			Kind:        "slo_burn",
			Category:    "datadog_slo",
			Severity:    sev,
			ComponentID: comp,
			Title:       "Datadog SLO: " + ScrubString(slo.Name),
			Summary:     fmt.Sprintf("sli=%.3f%% target=%.3f%% budget_remaining=%.2f%%", slo.Current, slo.Target, slo.ErrorBudget),
			Attributes: ScrubMap(map[string]string{
				"service":                slo.Service,
				"sli_value":              fmt.Sprintf("%.3f", slo.Current),
				"target_threshold":       fmt.Sprintf("%.3f", slo.Target),
				"error_budget_remaining": fmt.Sprintf("%.2f", slo.ErrorBudget),
			}),
			Anchor: anchorWithCommit(anchor, sha, comp),
		})
	}
	obs.HealthReason = fmt.Sprintf("Observed %d Datadog monitors/SLOs (read-only).", len(obs.TelemetrySignals))
	return obs, nil
}

type prometheusConnector struct{}

func (c *prometheusConnector) ID() string          { return "prometheus" }
func (c *prometheusConnector) DisplayName() string { return "Prometheus & Alertmanager" }
func (c *prometheusConnector) Category() Category  { return CategoryObservability }
func (c *prometheusConnector) Capabilities() []string {
	return []string{"firing_alerts", "promql_vectors", "slo_correlation"}
}
func (c *prometheusConnector) DefaultAllowedHosts() []string {
	return []string{"*.prometheus.io", "*.grafana.net"}
}
func (c *prometheusConnector) CredentialSlots() []string { return []string{"prometheus_token"} }

func (c *prometheusConnector) Health(ctx context.Context, cfg ConnectorConfig, client *sdlc.EgressClient) ConnectorHealth {
	return standardHealthProbe(ctx, c, cfg, client, "/-/ready", nil)
}

func (c *prometheusConnector) Observe(ctx context.Context, req ObserveRequest, client *sdlc.EgressClient) (sdlc.Observation, error) {
	return standardObserve(ctx, c, req, client, "/api/v1/alerts", nil)
}

func (c *prometheusConnector) ParsePayload(raw []byte, anchor sdlc.Anchor, _ map[string]string) (sdlc.Observation, error) {
	var doc struct {
		Status string `json:"status"`
		Data   struct {
			Alerts []struct {
				Labels      map[string]string `json:"labels"`
				Annotations map[string]string `json:"annotations"`
				State       string            `json:"state"`
				ActiveAt    string            `json:"activeAt"`
				Value       string            `json:"value"`
			} `json:"alerts"`
			Result []struct {
				Metric map[string]string `json:"metric"`
				Value  []any             `json:"value"`
			} `json:"result"`
		} `json:"data"`
	}
	if err := json.Unmarshal(raw, &doc); err != nil {
		return sdlc.Observation{}, fmt.Errorf("parse prometheus payload: %w", err)
	}

	obs := NewBaseObservation(c.ID(), anchor)
	for i, al := range doc.Data.Alerts {
		alertName := nonEmptyStr(al.Labels["alertname"], fmt.Sprintf("alert-%d", i))
		svc := nonEmptyStr(al.Labels["service"], al.Labels["job"])
		sha := extractCommitSHA(al.Labels["commit_sha"], al.Labels["git_sha"], al.Annotations["commit_sha"])
		comp := resolveComponent(al.Labels["repo_path"], svc, "observability/prometheus")
		sev := normalizeSeverity(al.Labels["severity"], al.State)
		attrs := ScrubMap(al.Labels)
		if attrs == nil {
			attrs = map[string]string{}
		}
		attrs["state"] = ScrubString(al.State)
		obs.TelemetrySignals = append(obs.TelemetrySignals, sdlc.TelemetrySignal{
			ID:          fmt.Sprintf("prometheus:alert:%s:%d", ScrubString(alertName), i),
			Kind:        "alert",
			Category:    "prometheus_alert",
			Severity:    sev,
			Path:        ScrubString(al.Labels["repo_path"]),
			ComponentID: comp,
			Title:       fmt.Sprintf("Prometheus %s [%s]", ScrubString(alertName), ScrubString(al.State)),
			Summary:     ScrubString(nonEmptyStr(al.Annotations["summary"], al.Annotations["description"])),
			Attributes:  ScrubMap(attrs),
			ObservedAt:  ScrubString(al.ActiveAt),
			Anchor:      anchorWithCommit(anchor, sha, comp),
		})
	}
	for i, vec := range doc.Data.Result {
		name := nonEmptyStr(vec.Metric["__name__"], fmt.Sprintf("series-%d", i))
		svc := nonEmptyStr(vec.Metric["service"], vec.Metric["job"])
		sha := extractCommitSHA(vec.Metric["commit_sha"], vec.Metric["git_sha"])
		comp := resolveComponent(vec.Metric["repo_path"], svc, "observability/prometheus")
		valStr := ""
		if len(vec.Value) >= 2 {
			valStr = fmt.Sprintf("%v", vec.Value[1])
		}
		obs.TelemetrySignals = append(obs.TelemetrySignals, sdlc.TelemetrySignal{
			ID:          fmt.Sprintf("prometheus:vector:%s:%d", ScrubString(name), i),
			Kind:        "metric",
			Category:    "promql_vector",
			Severity:    "info",
			ComponentID: comp,
			Title:       "PromQL signal: " + ScrubString(name),
			Summary:     "value=" + ScrubString(valStr),
			Attributes:  ScrubMap(vec.Metric),
			Anchor:      anchorWithCommit(anchor, sha, comp),
		})
	}
	obs.HealthReason = fmt.Sprintf("Observed %d Prometheus alerts/metrics (read-only).", len(obs.TelemetrySignals))
	return obs, nil
}

func normalizeSeverity(labelSev, state string) string {
	switch strings.ToLower(strings.TrimSpace(labelSev)) {
	case "critical", "page", "p0":
		return "critical"
	case "high", "error", "p1":
		return "high"
	case "warning", "warn", "medium", "p2":
		return "medium"
	case "low", "info":
		return "low"
	}
	if strings.EqualFold(strings.TrimSpace(state), "firing") {
		return "high"
	}
	if strings.EqualFold(strings.TrimSpace(state), "pending") {
		return "medium"
	}
	return "info"
}
