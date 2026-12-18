package connectors

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/DecapodLabs/darkmatter/internal/manifold"
	"github.com/DecapodLabs/darkmatter/internal/sdlc"
)

type awsConnector struct{}

func (c *awsConnector) ID() string          { return "aws" }
func (c *awsConnector) DisplayName() string { return "AWS Target Infrastructure" }
func (c *awsConnector) Category() Category  { return CategoryCloudInfra }
func (c *awsConnector) Capabilities() []string {
	return []string{"ecs_services", "lambda_functions", "cloudformation_stacks", "eks_clusters"}
}
func (c *awsConnector) DefaultAllowedHosts() []string {
	return []string{"*.amazonaws.com"}
}
func (c *awsConnector) CredentialSlots() []string { return []string{"aws_auth"} }

func (c *awsConnector) Health(ctx context.Context, cfg ConnectorConfig, client *sdlc.EgressClient) ConnectorHealth {
	return standardHealthProbe(ctx, c, cfg, client, "/health", nil)
}

func (c *awsConnector) Observe(ctx context.Context, req ObserveRequest, client *sdlc.EgressClient) (sdlc.Observation, error) {
	return standardObserve(ctx, c, req, client, "/v1/inventory", nil)
}

func (c *awsConnector) ParsePayload(raw []byte, anchor sdlc.Anchor, params map[string]string) (sdlc.Observation, error) {
	var doc struct {
		Region      string `json:"region"`
		AccountID   string `json:"account_id"`
		ECSServices []struct {
			ServiceArn   string            `json:"serviceArn"`
			ServiceName  string            `json:"serviceName"`
			ClusterArn   string            `json:"clusterArn"`
			Status       string            `json:"status"`
			DesiredCount int               `json:"desiredCount"`
			RunningCount int               `json:"runningCount"`
			Image        string            `json:"image"`
			ImageDigest  string            `json:"imageDigest"`
			CommitSHA    string            `json:"commitSha"`
			RepoPath     string            `json:"repoPath"`
			Tags         map[string]string `json:"tags"`
			Environment  map[string]any    `json:"environment"`
		} `json:"services"`
		LambdaFunctions []struct {
			FunctionName string            `json:"FunctionName"`
			FunctionArn  string            `json:"FunctionArn"`
			Runtime      string            `json:"Runtime"`
			CodeSha256   string            `json:"CodeSha256"`
			State        string            `json:"State"`
			RepoPath     string            `json:"RepoPath"`
			CommitSHA    string            `json:"CommitSha"`
			Tags         map[string]string `json:"Tags"`
			Environment  struct {
				Variables map[string]any `json:"Variables"`
			} `json:"Environment"`
		} `json:"Functions"`
		Stacks []struct {
			StackName   string            `json:"StackName"`
			StackId     string            `json:"StackId"`
			StackStatus string            `json:"StackStatus"`
			Template    string            `json:"TemplatePath"`
			CommitSHA   string            `json:"CommitSha"`
			Tags        map[string]string `json:"Tags"`
		} `json:"Stacks"`
		EKSClusters []struct {
			Name     string            `json:"name"`
			Arn      string            `json:"arn"`
			Status   string            `json:"status"`
			Version  string            `json:"version"`
			Endpoint string            `json:"endpoint"`
			Tags     map[string]string `json:"tags"`
		} `json:"clusters"`
	}
	if err := json.Unmarshal(raw, &doc); err != nil {
		return sdlc.Observation{}, fmt.Errorf("parse aws payload: %w", err)
	}

	obs := NewBaseObservation(c.ID(), anchor)
	region := ScrubString(nonEmptyStr(doc.Region, params["region"]))

	for _, svc := range doc.ECSServices {
		sha := extractCommitSHA(svc.CommitSHA, svc.Tags["git_sha"], svc.Tags["commit_sha"], svc.Image)
		comp := resolveComponent(svc.RepoPath, svc.ServiceName, "infra/aws")
		labels := ScrubMap(svc.Tags)
		if labels == nil {
			labels = map[string]string{}
		}
		if region != "" {
			labels["region"] = region
		}
		labels["desired_count"] = fmt.Sprintf("%d", svc.DesiredCount)
		labels["running_count"] = fmt.Sprintf("%d", svc.RunningCount)
		if envKeys := SafeKeyNames(svc.Environment); len(envKeys) > 0 {
			labels["env_keys"] = strings.Join(envKeys, ",")
		}
		obs.RuntimeDeployments = append(obs.RuntimeDeployments, sdlc.RuntimeDeployment{
			ID:          "aws:ecs:" + ScrubString(nonEmptyStr(svc.ServiceArn, svc.ServiceName)),
			Runtime:     "aws_ecs",
			Name:        ScrubString(svc.ServiceName),
			Context:     ScrubString(svc.ClusterArn),
			Image:       ScrubString(svc.Image),
			ImageDigest: ScrubString(svc.ImageDigest),
			State:       normalizeRuntimeState(svc.Status),
			ComponentID: comp,
			CommitSHA:   sha,
			Labels:      ScrubMap(labels),
			Anchor:      anchorWithCommit(anchor, sha, comp),
		})
	}

	for _, fn := range doc.LambdaFunctions {
		sha := extractCommitSHA(fn.CommitSHA, fn.Tags["git_sha"], fn.Tags["commit_sha"])
		comp := resolveComponent(fn.RepoPath, fn.FunctionName, "infra/aws")
		labels := ScrubMap(fn.Tags)
		if labels == nil {
			labels = map[string]string{}
		}
		if fn.Runtime != "" {
			labels["lambda_runtime"] = ScrubString(fn.Runtime)
		}
		if region != "" {
			labels["region"] = region
		}
		if envKeys := SafeKeyNames(fn.Environment.Variables); len(envKeys) > 0 {
			labels["env_keys"] = strings.Join(envKeys, ",")
		}
		obs.RuntimeDeployments = append(obs.RuntimeDeployments, sdlc.RuntimeDeployment{
			ID:          "aws:lambda:" + ScrubString(nonEmptyStr(fn.FunctionArn, fn.FunctionName)),
			Runtime:     "aws_lambda",
			Name:        ScrubString(fn.FunctionName),
			ImageDigest: ScrubString(fn.CodeSha256),
			State:       normalizeRuntimeState(nonEmptyStr(fn.State, "active")),
			ComponentID: comp,
			CommitSHA:   sha,
			Labels:      ScrubMap(labels),
			Anchor:      anchorWithCommit(anchor, sha, comp),
		})
	}

	for _, st := range doc.Stacks {
		sha := extractCommitSHA(st.CommitSHA, st.Tags["git_sha"], st.Tags["commit_sha"])
		pathHint := nonEmptyStr(st.Template, "cloudformation/"+st.StackName+".yaml")
		comp := manifold.ComponentIDForPath(pathHint)
		meta := ScrubMap(st.Tags)
		if meta == nil {
			meta = map[string]string{}
		}
		meta["stack_status"] = ScrubString(st.StackStatus)
		if region != "" {
			meta["region"] = region
		}
		obs.IaCLocations = append(obs.IaCLocations, sdlc.IaCLocation{
			ID:           "aws:cfn:" + ScrubString(nonEmptyStr(st.StackId, st.StackName)),
			Kind:         "cloudformation",
			Path:         ScrubString(pathHint),
			ComponentID:  comp,
			ResourceType: "AWS::CloudFormation::Stack",
			ResourceName: ScrubString(st.StackName),
			Provider:     "aws",
			RelationKind: "infra_provisions",
			Metadata:     ScrubMap(meta),
			Anchor:       anchorWithCommit(anchor, sha, comp),
		})
	}

	for _, cl := range doc.EKSClusters {
		comp := "infra/eks"
		labels := ScrubMap(cl.Tags)
		if labels == nil {
			labels = map[string]string{}
		}
		if cl.Version != "" {
			labels["k8s_version"] = ScrubString(cl.Version)
		}
		if region != "" {
			labels["region"] = region
		}
		obs.RuntimeDeployments = append(obs.RuntimeDeployments, sdlc.RuntimeDeployment{
			ID:          "aws:eks:" + ScrubString(nonEmptyStr(cl.Arn, cl.Name)),
			Runtime:     "aws_eks",
			Name:        ScrubString(cl.Name),
			State:       normalizeRuntimeState(cl.Status),
			ComponentID: comp,
			Labels:      ScrubMap(labels),
			Anchor:      anchorWithCommit(anchor, anchor.CommitSHA, comp),
		})
	}

	obs.HealthReason = fmt.Sprintf("Observed %d AWS deployments and %d CloudFormation stacks (read-only, env values stripped).",
		len(obs.RuntimeDeployments), len(obs.IaCLocations))
	return obs, nil
}

type gcpConnector struct{}

func (c *gcpConnector) ID() string          { return "gcp" }
func (c *gcpConnector) DisplayName() string { return "GCP Target Infrastructure" }
func (c *gcpConnector) Category() Category  { return CategoryCloudInfra }
func (c *gcpConnector) Capabilities() []string {
	return []string{"cloud_run", "gke_clusters", "deployment_manager"}
}
func (c *gcpConnector) DefaultAllowedHosts() []string {
	return []string{"*.googleapis.com"}
}
func (c *gcpConnector) CredentialSlots() []string { return []string{"gcp_oauth"} }

func (c *gcpConnector) Health(ctx context.Context, cfg ConnectorConfig, client *sdlc.EgressClient) ConnectorHealth {
	return standardHealthProbe(ctx, c, cfg, client, "/v1/projects", nil)
}

func (c *gcpConnector) Observe(ctx context.Context, req ObserveRequest, client *sdlc.EgressClient) (sdlc.Observation, error) {
	return standardObserve(ctx, c, req, client, "/v2/inventory", nil)
}

func (c *gcpConnector) ParsePayload(raw []byte, anchor sdlc.Anchor, _ map[string]string) (sdlc.Observation, error) {
	var doc struct {
		ProjectID string `json:"projectId"`
		Services  []struct {
			Name        string            `json:"name"`
			URI         string            `json:"uri"`
			Location    string            `json:"location"`
			Image       string            `json:"image"`
			ImageDigest string            `json:"imageDigest"`
			State       string            `json:"state"`
			CommitSHA   string            `json:"commitSha"`
			RepoPath    string            `json:"repoPath"`
			Labels      map[string]string `json:"labels"`
			Env         map[string]any    `json:"env"`
		} `json:"services"`
		Clusters []struct {
			Name           string            `json:"name"`
			Location       string            `json:"location"`
			Status         string            `json:"status"`
			CurrentVersion string            `json:"currentMasterVersion"`
			ResourceLabels map[string]string `json:"resourceLabels"`
		} `json:"clusters"`
		Deployments []struct {
			ID          string `json:"id"`
			Name        string `json:"name"`
			Operation   string `json:"operationStatus"`
			ConfigPath  string `json:"configPath"`
			CommitSHA   string `json:"commitSha"`
			Environment string `json:"environment"`
		} `json:"deployments"`
	}
	if err := json.Unmarshal(raw, &doc); err != nil {
		return sdlc.Observation{}, fmt.Errorf("parse gcp payload: %w", err)
	}

	obs := NewBaseObservation(c.ID(), anchor)
	for _, svc := range doc.Services {
		sha := extractCommitSHA(svc.CommitSHA, svc.Labels["commit-sha"], svc.Labels["git_sha"], svc.Image)
		comp := resolveComponent(svc.RepoPath, svc.Name, "infra/gcp")
		labels := ScrubMap(svc.Labels)
		if labels == nil {
			labels = map[string]string{}
		}
		if doc.ProjectID != "" {
			labels["gcp_project"] = ScrubString(doc.ProjectID)
		}
		if svc.Location != "" {
			labels["location"] = ScrubString(svc.Location)
		}
		if keys := SafeKeyNames(svc.Env); len(keys) > 0 {
			labels["env_keys"] = strings.Join(keys, ",")
		}
		obs.RuntimeDeployments = append(obs.RuntimeDeployments, sdlc.RuntimeDeployment{
			ID:          "gcp:cloudrun:" + ScrubString(svc.Name),
			Runtime:     "gcp_cloud_run",
			Name:        ScrubString(svc.Name),
			Context:     ScrubString(nonEmptyStr(svc.Location, doc.ProjectID)),
			Image:       ScrubString(svc.Image),
			ImageDigest: ScrubString(svc.ImageDigest),
			State:       normalizeRuntimeState(nonEmptyStr(svc.State, "running")),
			ComponentID: comp,
			CommitSHA:   sha,
			Labels:      ScrubMap(labels),
			Anchor:      anchorWithCommit(anchor, sha, comp),
		})
	}
	for _, cl := range doc.Clusters {
		comp := "infra/gke"
		labels := ScrubMap(cl.ResourceLabels)
		if labels == nil {
			labels = map[string]string{}
		}
		if cl.CurrentVersion != "" {
			labels["gke_version"] = ScrubString(cl.CurrentVersion)
		}
		obs.RuntimeDeployments = append(obs.RuntimeDeployments, sdlc.RuntimeDeployment{
			ID:          "gcp:gke:" + ScrubString(cl.Name),
			Runtime:     "gcp_gke",
			Name:        ScrubString(cl.Name),
			Context:     ScrubString(cl.Location),
			State:       normalizeRuntimeState(cl.Status),
			ComponentID: comp,
			Labels:      ScrubMap(labels),
			Anchor:      anchorWithCommit(anchor, anchor.CommitSHA, comp),
		})
	}
	for _, dep := range doc.Deployments {
		sha := extractCommitSHA(dep.CommitSHA)
		pathHint := nonEmptyStr(dep.ConfigPath, "infra/gcp/"+dep.Name+".yaml")
		comp := manifold.ComponentIDForPath(pathHint)
		obs.IaCLocations = append(obs.IaCLocations, sdlc.IaCLocation{
			ID:           "gcp:dm:" + ScrubString(nonEmptyStr(dep.ID, dep.Name)),
			Kind:         "gcp_deployment",
			Path:         ScrubString(pathHint),
			ComponentID:  comp,
			ResourceType: "gcp.deployment_manager",
			ResourceName: ScrubString(dep.Name),
			Provider:     "gcp",
			Environment:  ScrubString(dep.Environment),
			RelationKind: "infra_provisions",
			Metadata:     ScrubMap(map[string]string{"status": dep.Operation, "project": doc.ProjectID}),
			Anchor:       anchorWithCommit(anchor, sha, comp),
		})
	}

	obs.HealthReason = fmt.Sprintf("Observed %d GCP workloads and %d deployments (read-only).",
		len(obs.RuntimeDeployments), len(obs.IaCLocations))
	return obs, nil
}

type azureConnector struct{}

func (c *azureConnector) ID() string          { return "azure" }
func (c *azureConnector) DisplayName() string { return "Azure Target Infrastructure" }
func (c *azureConnector) Category() Category  { return CategoryCloudInfra }
func (c *azureConnector) Capabilities() []string {
	return []string{"container_apps", "aks_clusters", "arm_deployments"}
}
func (c *azureConnector) DefaultAllowedHosts() []string {
	return []string{"management.azure.com"}
}
func (c *azureConnector) CredentialSlots() []string { return []string{"azure_arm_token"} }

func (c *azureConnector) Health(ctx context.Context, cfg ConnectorConfig, client *sdlc.EgressClient) ConnectorHealth {
	return standardHealthProbe(ctx, c, cfg, client, "/subscriptions?api-version=2022-12-01", nil)
}

func (c *azureConnector) Observe(ctx context.Context, req ObserveRequest, client *sdlc.EgressClient) (sdlc.Observation, error) {
	return standardObserve(ctx, c, req, client, "/v1/resources", nil)
}

func (c *azureConnector) ParsePayload(raw []byte, anchor sdlc.Anchor, _ map[string]string) (sdlc.Observation, error) {
	var doc struct {
		SubscriptionID string `json:"subscriptionId"`
		ContainerApps  []struct {
			ID         string            `json:"id"`
			Name       string            `json:"name"`
			Location   string            `json:"location"`
			Image      string            `json:"image"`
			State      string            `json:"provisioningState"`
			CommitSHA  string            `json:"commitSha"`
			RepoPath   string            `json:"repoPath"`
			Tags       map[string]string `json:"tags"`
			EnvSecrets map[string]any    `json:"secrets"`
		} `json:"containerApps"`
		AKSClusters []struct {
			ID         string            `json:"id"`
			Name       string            `json:"name"`
			Location   string            `json:"location"`
			K8sVersion string            `json:"kubernetesVersion"`
			State      string            `json:"provisioningState"`
			Tags       map[string]string `json:"tags"`
		} `json:"managedClusters"`
		ARMDeployments []struct {
			ID           string `json:"id"`
			Name         string `json:"name"`
			State        string `json:"provisioningState"`
			TemplatePath string `json:"templatePath"`
			CommitSHA    string `json:"commitSha"`
		} `json:"deployments"`
	}
	if err := json.Unmarshal(raw, &doc); err != nil {
		return sdlc.Observation{}, fmt.Errorf("parse azure payload: %w", err)
	}

	obs := NewBaseObservation(c.ID(), anchor)
	for _, app := range doc.ContainerApps {
		sha := extractCommitSHA(app.CommitSHA, app.Tags["commit_sha"], app.Tags["git_sha"], app.Image)
		comp := resolveComponent(app.RepoPath, app.Name, "infra/azure")
		labels := ScrubMap(app.Tags)
		if labels == nil {
			labels = map[string]string{}
		}
		if app.Location != "" {
			labels["location"] = ScrubString(app.Location)
		}
		if keys := SafeKeyNames(app.EnvSecrets); len(keys) > 0 {
			labels["secret_ref_names"] = strings.Join(keys, ",")
		}
		obs.RuntimeDeployments = append(obs.RuntimeDeployments, sdlc.RuntimeDeployment{
			ID:          "azure:aca:" + ScrubString(nonEmptyStr(app.ID, app.Name)),
			Runtime:     "azure_container_apps",
			Name:        ScrubString(app.Name),
			Context:     ScrubString(app.Location),
			Image:       ScrubString(app.Image),
			State:       normalizeRuntimeState(app.State),
			ComponentID: comp,
			CommitSHA:   sha,
			Labels:      ScrubMap(labels),
			Anchor:      anchorWithCommit(anchor, sha, comp),
		})
	}
	for _, aks := range doc.AKSClusters {
		comp := "infra/aks"
		labels := ScrubMap(aks.Tags)
		if labels == nil {
			labels = map[string]string{}
		}
		if aks.K8sVersion != "" {
			labels["k8s_version"] = ScrubString(aks.K8sVersion)
		}
		obs.RuntimeDeployments = append(obs.RuntimeDeployments, sdlc.RuntimeDeployment{
			ID:          "azure:aks:" + ScrubString(nonEmptyStr(aks.ID, aks.Name)),
			Runtime:     "azure_aks",
			Name:        ScrubString(aks.Name),
			Context:     ScrubString(aks.Location),
			State:       normalizeRuntimeState(aks.State),
			ComponentID: comp,
			Labels:      ScrubMap(labels),
			Anchor:      anchorWithCommit(anchor, anchor.CommitSHA, comp),
		})
	}
	for _, dep := range doc.ARMDeployments {
		sha := extractCommitSHA(dep.CommitSHA)
		pathHint := nonEmptyStr(dep.TemplatePath, "infra/azure/"+dep.Name+".json")
		comp := manifold.ComponentIDForPath(pathHint)
		obs.IaCLocations = append(obs.IaCLocations, sdlc.IaCLocation{
			ID:           "azure:arm:" + ScrubString(nonEmptyStr(dep.ID, dep.Name)),
			Kind:         "arm",
			Path:         ScrubString(pathHint),
			ComponentID:  comp,
			ResourceType: "Microsoft.Resources/deployments",
			ResourceName: ScrubString(dep.Name),
			Provider:     "azure",
			RelationKind: "infra_provisions",
			Metadata:     ScrubMap(map[string]string{"state": dep.State, "subscription": doc.SubscriptionID}),
			Anchor:       anchorWithCommit(anchor, sha, comp),
		})
	}
	obs.HealthReason = fmt.Sprintf("Observed %d Azure workloads and %d ARM deployments (read-only).",
		len(obs.RuntimeDeployments), len(obs.IaCLocations))
	return obs, nil
}

type vercelConnector struct{}

func (c *vercelConnector) ID() string          { return "vercel" }
func (c *vercelConnector) DisplayName() string { return "Vercel" }
func (c *vercelConnector) Category() Category  { return CategoryCloudInfra }
func (c *vercelConnector) Capabilities() []string {
	return []string{"projects", "deployments", "functions", "domains", "env_key_names"}
}
func (c *vercelConnector) DefaultAllowedHosts() []string { return []string{"api.vercel.com"} }
func (c *vercelConnector) CredentialSlots() []string     { return []string{"vercel_token"} }

func (c *vercelConnector) Health(ctx context.Context, cfg ConnectorConfig, client *sdlc.EgressClient) ConnectorHealth {
	return standardHealthProbe(ctx, c, cfg, client, "/v2/user", nil)
}

func (c *vercelConnector) Observe(ctx context.Context, req ObserveRequest, client *sdlc.EgressClient) (sdlc.Observation, error) {
	return standardObserve(ctx, c, req, client, "/v6/deployments", nil)
}

func (c *vercelConnector) ParsePayload(raw []byte, anchor sdlc.Anchor, _ map[string]string) (sdlc.Observation, error) {
	var doc struct {
		Project struct {
			ID      string   `json:"id"`
			Name    string   `json:"name"`
			Domains []string `json:"domains"`
			Env     []struct {
				Key    string   `json:"key"`
				Target []string `json:"target"`

			} `json:"env"`
		} `json:"project"`
		Deployments []struct {
			UID       string            `json:"uid"`
			Name      string            `json:"name"`
			URL       string            `json:"url"`
			Target    string            `json:"target"`
			State     string            `json:"state"`
			ReadySt   string            `json:"readyState"`
			Meta      map[string]string `json:"meta"`
			GitSource struct {
				SHA string `json:"sha"`
				Ref string `json:"ref"`
			} `json:"gitSource"`
			Functions []string `json:"functions"`
		} `json:"deployments"`
	}
	if err := json.Unmarshal(raw, &doc); err != nil {
		return sdlc.Observation{}, fmt.Errorf("parse vercel payload: %w", err)
	}

	obs := NewBaseObservation(c.ID(), anchor)
	var envKeys []string
	for _, e := range doc.Project.Env {
		if k := strings.TrimSpace(e.Key); k != "" && !ContainsSecretPattern(k) {
			envKeys = append(envKeys, k)
		}
	}

	if doc.Project.Name != "" {
		meta := map[string]string{
			"domains": strings.Join(doc.Project.Domains, ","),
		}
		if len(envKeys) > 0 {
			meta["env_keys"] = strings.Join(envKeys, ",")
		}
		obs.IaCLocations = append(obs.IaCLocations, sdlc.IaCLocation{
			ID:           "vercel:project:" + ScrubString(nonEmptyStr(doc.Project.ID, doc.Project.Name)),
			Kind:         "edge_vercel",
			Path:         "vercel.json",
			ComponentID:  manifold.ComponentIDForPath("vercel.json"),
			ResourceType: "vercel.project",
			ResourceName: ScrubString(doc.Project.Name),
			Provider:     "vercel",
			RelationKind: "infra_provisions",
			Metadata:     ScrubMap(meta),
			Anchor:       anchor,
		})
	}

	for _, d := range doc.Deployments {
		sha := extractCommitSHA(d.GitSource.SHA, d.Meta["githubCommitSha"], d.Meta["gitlabCommitSha"], d.Meta["commitSha"])
		comp := resolveComponent(d.Meta["rootDirectory"], d.Name, "web/vercel")
		labels := map[string]string{
			"target": nonEmptyStr(d.Target, "preview"),
			"url":    ScrubString(d.URL),
		}
		if len(d.Functions) > 0 {
			labels["functions_count"] = fmt.Sprintf("%d", len(d.Functions))
		}
		if len(envKeys) > 0 {
			labels["env_keys"] = strings.Join(envKeys, ",")
		}
		depAnchor := anchorWithCommit(anchor, sha, comp)
		if d.GitSource.Ref != "" {
			depAnchor.Branch = ScrubString(d.GitSource.Ref)
		}
		obs.RuntimeDeployments = append(obs.RuntimeDeployments, sdlc.RuntimeDeployment{
			ID:          "vercel:dep:" + ScrubString(nonEmptyStr(d.UID, d.Name)),
			Runtime:     "vercel",
			Name:        ScrubString(d.Name),
			Context:     ScrubString(nonEmptyStr(d.Target, "preview")),
			State:       normalizeRuntimeState(nonEmptyStr(d.ReadySt, d.State)),
			ComponentID: comp,
			CommitSHA:   sha,
			Labels:      ScrubMap(labels),
			Anchor:      depAnchor,
		})
	}

	obs.HealthReason = fmt.Sprintf("Observed %d Vercel deployments (read-only, env values stripped).", len(obs.RuntimeDeployments))
	return obs, nil
}

type supabaseConnector struct{}

func (c *supabaseConnector) ID() string          { return "supabase" }
func (c *supabaseConnector) DisplayName() string { return "Supabase" }
func (c *supabaseConnector) Category() Category  { return CategoryCloudInfra }
func (c *supabaseConnector) Capabilities() []string {
	return []string{"projects", "applied_migrations", "edge_functions", "secret_key_names"}
}
func (c *supabaseConnector) DefaultAllowedHosts() []string { return []string{"api.supabase.com"} }
func (c *supabaseConnector) CredentialSlots() []string     { return []string{"supabase_token"} }

func (c *supabaseConnector) Health(ctx context.Context, cfg ConnectorConfig, client *sdlc.EgressClient) ConnectorHealth {
	return standardHealthProbe(ctx, c, cfg, client, "/v1/projects", nil)
}

func (c *supabaseConnector) Observe(ctx context.Context, req ObserveRequest, client *sdlc.EgressClient) (sdlc.Observation, error) {
	return standardObserve(ctx, c, req, client, "/v1/projects", nil)
}

func (c *supabaseConnector) ParsePayload(raw []byte, anchor sdlc.Anchor, _ map[string]string) (sdlc.Observation, error) {
	var doc struct {
		Projects []struct {
			ID     string `json:"id"`
			Name   string `json:"name"`
			Region string `json:"region"`
			Status string `json:"status"`
		} `json:"projects"`
		Migrations []struct {
			Version string `json:"version"`
			Name    string `json:"name"`
			Applied bool   `json:"applied"`
		} `json:"migrations"`
		Functions []struct {
			ID        string `json:"id"`
			Slug      string `json:"slug"`
			Status    string `json:"status"`
			Version   int    `json:"version"`
			CommitSHA string `json:"commit_sha"`
		} `json:"functions"`
		Secrets []struct {
			Name string `json:"name"`

		} `json:"secrets"`
	}
	if err := json.Unmarshal(raw, &doc); err != nil {
		return sdlc.Observation{}, fmt.Errorf("parse supabase payload: %w", err)
	}

	obs := NewBaseObservation(c.ID(), anchor)
	var secretNames []string
	for _, s := range doc.Secrets {
		if n := strings.TrimSpace(s.Name); n != "" && !ContainsSecretPattern(n) {
			secretNames = append(secretNames, n)
		}
	}

	for _, proj := range doc.Projects {
		meta := map[string]string{"region": proj.Region, "status": proj.Status}
		if len(secretNames) > 0 {
			meta["secret_key_names"] = strings.Join(secretNames, ",")
		}
		obs.IaCLocations = append(obs.IaCLocations, sdlc.IaCLocation{
			ID:           "supabase:project:" + ScrubString(nonEmptyStr(proj.ID, proj.Name)),
			Kind:         "supabase",
			Path:         "supabase/config.toml",
			ComponentID:  manifold.ComponentIDForPath("supabase/config.toml"),
			ResourceType: "supabase.project",
			ResourceName: ScrubString(proj.Name),
			Provider:     "supabase",
			RelationKind: "infra_provisions",
			Metadata:     ScrubMap(meta),
			Anchor:       anchor,
		})
	}
	for _, mig := range doc.Migrations {
		p := fmt.Sprintf("supabase/migrations/%s_%s.sql", ScrubString(mig.Version), ScrubString(mig.Name))
		comp := manifold.ComponentIDForPath(p)
		obs.IaCLocations = append(obs.IaCLocations, sdlc.IaCLocation{
			ID:           "supabase:migration:" + ScrubString(mig.Version),
			Kind:         "sql_migration",
			Path:         p,
			ComponentID:  comp,
			ResourceType: "supabase.migration",
			ResourceName: ScrubString(nonEmptyStr(mig.Name, mig.Version)),
			Provider:     "supabase",
			RelationKind: "infra_provisions",
			Metadata:     ScrubMap(map[string]string{"version": mig.Version, "applied": fmt.Sprintf("%t", mig.Applied)}),
			Anchor:       anchorWithCommit(anchor, anchor.CommitSHA, comp),
		})
	}
	for _, fn := range doc.Functions {
		sha := extractCommitSHA(fn.CommitSHA)
		p := "supabase/functions/" + ScrubString(fn.Slug) + "/index.ts"
		comp := manifold.ComponentIDForPath(p)
		obs.RuntimeDeployments = append(obs.RuntimeDeployments, sdlc.RuntimeDeployment{
			ID:          "supabase:fn:" + ScrubString(nonEmptyStr(fn.ID, fn.Slug)),
			Runtime:     "supabase_edge",
			Name:        ScrubString(fn.Slug),
			State:       normalizeRuntimeState(nonEmptyStr(fn.Status, "active")),
			ComponentID: comp,
			CommitSHA:   sha,
			Labels:      ScrubMap(map[string]string{"version": fmt.Sprintf("%d", fn.Version)}),
			Anchor:      anchorWithCommit(anchor, sha, comp),
		})
	}

	obs.HealthReason = fmt.Sprintf("Observed %d Supabase projects, %d migrations, %d edge functions (secret values stripped).",
		len(doc.Projects), len(doc.Migrations), len(doc.Functions))
	return obs, nil
}

type herokuConnector struct{}

func (c *herokuConnector) ID() string          { return "heroku" }
func (c *herokuConnector) DisplayName() string { return "Heroku" }
func (c *herokuConnector) Category() Category  { return CategoryCloudInfra }
func (c *herokuConnector) Capabilities() []string {
	return []string{"pipelines", "apps", "dynos", "releases", "addons", "config_var_keys"}
}
func (c *herokuConnector) DefaultAllowedHosts() []string { return []string{"api.heroku.com"} }
func (c *herokuConnector) CredentialSlots() []string     { return []string{"heroku_token"} }

func (c *herokuConnector) Health(ctx context.Context, cfg ConnectorConfig, client *sdlc.EgressClient) ConnectorHealth {
	return standardHealthProbe(ctx, c, cfg, client, "/account", map[string]string{"Accept": "application/vnd.heroku+json; version=3"})
}

func (c *herokuConnector) Observe(ctx context.Context, req ObserveRequest, client *sdlc.EgressClient) (sdlc.Observation, error) {
	return standardObserve(ctx, c, req, client, "/apps", map[string]string{"Accept": "application/vnd.heroku+json; version=3"})
}

func (c *herokuConnector) ParsePayload(raw []byte, anchor sdlc.Anchor, _ map[string]string) (sdlc.Observation, error) {
	var doc struct {
		Apps []struct {
			ID         string         `json:"id"`
			Name       string         `json:"name"`
			Region     string         `json:"region"`
			Stack      string         `json:"stack"`
			Pipeline   string         `json:"pipeline"`
			Stage      string         `json:"stage"`
			State      string         `json:"state"`
			SlugCommit string         `json:"slug_commit"`
			ReleaseVer int            `json:"release_version"`
			Dynos      int            `json:"dynos"`
			Addons     []string       `json:"addons"`
			ConfigVars map[string]any `json:"config_vars"`
		} `json:"apps"`
	}
	if err := json.Unmarshal(raw, &doc); err != nil {
		return sdlc.Observation{}, fmt.Errorf("parse heroku payload: %w", err)
	}

	obs := NewBaseObservation(c.ID(), anchor)
	for _, app := range doc.Apps {
		sha := extractCommitSHA(app.SlugCommit)
		comp := resolveComponent("", app.Name, "infra/heroku")
		labels := map[string]string{
			"region":          app.Region,
			"stack":           app.Stack,
			"pipeline":        app.Pipeline,
			"stage":           app.Stage,
			"release_version": fmt.Sprintf("%d", app.ReleaseVer),
			"dyno_count":      fmt.Sprintf("%d", app.Dynos),
		}
		if len(app.Addons) > 0 {
			labels["addons"] = strings.Join(app.Addons, ",")
		}
		if keys := SafeKeyNames(app.ConfigVars); len(keys) > 0 {
			labels["config_var_keys"] = strings.Join(keys, ",")
		}
		obs.RuntimeDeployments = append(obs.RuntimeDeployments, sdlc.RuntimeDeployment{
			ID:          "heroku:app:" + ScrubString(nonEmptyStr(app.ID, app.Name)),
			Runtime:     "heroku",
			Name:        ScrubString(app.Name),
			Context:     ScrubString(nonEmptyStr(app.Pipeline, app.Stage)),
			State:       normalizeRuntimeState(nonEmptyStr(app.State, "running")),
			ComponentID: comp,
			CommitSHA:   sha,
			Labels:      ScrubMap(labels),
			Anchor:      anchorWithCommit(anchor, sha, comp),
		})
	}
	obs.HealthReason = fmt.Sprintf("Observed %d Heroku apps (config var values stripped).", len(obs.RuntimeDeployments))
	return obs, nil
}

type cloudflareConnector struct{}

func (c *cloudflareConnector) ID() string          { return "cloudflare" }
func (c *cloudflareConnector) DisplayName() string { return "Cloudflare" }
func (c *cloudflareConnector) Category() Category  { return CategoryCloudInfra }
func (c *cloudflareConnector) Capabilities() []string {
	return []string{"workers", "pages", "dns_routes", "d1_r2_kv_metadata", "secret_binding_names"}
}
func (c *cloudflareConnector) DefaultAllowedHosts() []string { return []string{"api.cloudflare.com"} }
func (c *cloudflareConnector) CredentialSlots() []string     { return []string{"cloudflare_token"} }

func (c *cloudflareConnector) Health(ctx context.Context, cfg ConnectorConfig, client *sdlc.EgressClient) ConnectorHealth {
	return standardHealthProbe(ctx, c, cfg, client, "/client/v4/user/tokens/verify", nil)
}

func (c *cloudflareConnector) Observe(ctx context.Context, req ObserveRequest, client *sdlc.EgressClient) (sdlc.Observation, error) {
	return standardObserve(ctx, c, req, client, "/client/v4/accounts/inventory", nil)
}

func (c *cloudflareConnector) ParsePayload(raw []byte, anchor sdlc.Anchor, _ map[string]string) (sdlc.Observation, error) {
	var doc struct {
		Workers []struct {
			ID            string   `json:"id"`
			Script        string   `json:"script"`
			Routes        []string `json:"routes"`
			CommitSHA     string   `json:"commit_sha"`
			EntryPath     string   `json:"entry_path"`
			SecretBinding []string `json:"secret_bindings"`
		} `json:"workers"`
		Pages []struct {
			ID                string `json:"id"`
			ProjectName       string `json:"project_name"`
			Environment       string `json:"environment"`
			URL               string `json:"url"`
			StageStatus       string `json:"latest_stage_status"`
			DeploymentTrigger struct {
				Metadata struct {
					Branch     string `json:"branch"`
					CommitHash string `json:"commit_hash"`
				} `json:"metadata"`
			} `json:"deployment_trigger"`
		} `json:"pages_deployments"`
		DNSRecords []struct {
			ID   string `json:"id"`
			Name string `json:"name"`
			Type string `json:"type"`
		} `json:"dns_records"`
	}
	if err := json.Unmarshal(raw, &doc); err != nil {
		return sdlc.Observation{}, fmt.Errorf("parse cloudflare payload: %w", err)
	}

	obs := NewBaseObservation(c.ID(), anchor)
	for _, wk := range doc.Workers {
		sha := extractCommitSHA(wk.CommitSHA)
		comp := resolveComponent(nonEmptyStr(wk.EntryPath, "wrangler.toml"), wk.Script, "infra/cloudflare")
		labels := map[string]string{}
		if len(wk.Routes) > 0 {
			labels["routes"] = strings.Join(wk.Routes, ",")
		}
		if len(wk.SecretBinding) > 0 {
			labels["secret_bindings"] = strings.Join(wk.SecretBinding, ",")
		}
		obs.RuntimeDeployments = append(obs.RuntimeDeployments, sdlc.RuntimeDeployment{
			ID:          "cloudflare:worker:" + ScrubString(nonEmptyStr(wk.ID, wk.Script)),
			Runtime:     "cloudflare_workers",
			Name:        ScrubString(nonEmptyStr(wk.Script, wk.ID)),
			State:       "running",
			ComponentID: comp,
			CommitSHA:   sha,
			Labels:      ScrubMap(labels),
			Anchor:      anchorWithCommit(anchor, sha, comp),
		})
	}
	for _, pg := range doc.Pages {
		sha := extractCommitSHA(pg.DeploymentTrigger.Metadata.CommitHash)
		comp := resolveComponent("", pg.ProjectName, "web/cloudflare-pages")
		depAnchor := anchorWithCommit(anchor, sha, comp)
		if pg.DeploymentTrigger.Metadata.Branch != "" {
			depAnchor.Branch = ScrubString(pg.DeploymentTrigger.Metadata.Branch)
		}
		obs.RuntimeDeployments = append(obs.RuntimeDeployments, sdlc.RuntimeDeployment{
			ID:          "cloudflare:pages:" + ScrubString(nonEmptyStr(pg.ID, pg.ProjectName)),
			Runtime:     "cloudflare_pages",
			Name:        ScrubString(pg.ProjectName),
			Context:     ScrubString(pg.Environment),
			State:       normalizeRuntimeState(nonEmptyStr(pg.StageStatus, "running")),
			ComponentID: comp,
			CommitSHA:   sha,
			Labels:      ScrubMap(map[string]string{"url": pg.URL, "environment": pg.Environment}),
			Anchor:      depAnchor,
		})
	}
	for _, rec := range doc.DNSRecords {
		obs.IaCLocations = append(obs.IaCLocations, sdlc.IaCLocation{
			ID:           "cloudflare:dns:" + ScrubString(nonEmptyStr(rec.ID, rec.Name)),
			Kind:         "edge_wrangler",
			Path:         "wrangler.toml",
			ComponentID:  manifold.ComponentIDForPath("wrangler.toml"),
			ResourceType: "cloudflare.dns." + ScrubString(rec.Type),
			ResourceName: ScrubString(rec.Name),
			Provider:     "cloudflare",
			RelationKind: "infra_provisions",
			Anchor:       anchor,
		})
	}
	obs.HealthReason = fmt.Sprintf("Observed %d Cloudflare Workers/Pages deployments and %d DNS records (read-only).",
		len(obs.RuntimeDeployments), len(obs.IaCLocations))
	return obs, nil
}

type kubernetesConnector struct{}

func (c *kubernetesConnector) ID() string          { return "kubernetes" }
func (c *kubernetesConnector) DisplayName() string { return "Kubernetes & ArgoCD Read-Only" }
func (c *kubernetesConnector) Category() Category  { return CategoryCloudInfra }
func (c *kubernetesConnector) Capabilities() []string {
	return []string{"deployments", "pods", "argocd_applications", "deployed_sha_drift"}
}
func (c *kubernetesConnector) DefaultAllowedHosts() []string {
	return []string{"kubernetes.default.svc", "*.eks.amazonaws.com", "*.azmk8s.io", "*.gke.io"}
}
func (c *kubernetesConnector) CredentialSlots() []string { return []string{"k8s_bearer"} }

func (c *kubernetesConnector) Health(ctx context.Context, cfg ConnectorConfig, client *sdlc.EgressClient) ConnectorHealth {
	return standardHealthProbe(ctx, c, cfg, client, "/version", nil)
}

func (c *kubernetesConnector) Observe(ctx context.Context, req ObserveRequest, client *sdlc.EgressClient) (sdlc.Observation, error) {
	return standardObserve(ctx, c, req, client, "/apis/apps/v1/deployments", nil)
}

func (c *kubernetesConnector) ParsePayload(raw []byte, anchor sdlc.Anchor, _ map[string]string) (sdlc.Observation, error) {
	var doc struct {
		Context     string `json:"context"`
		Deployments []struct {
			Kind     string `json:"kind"`
			Metadata struct {
				Name        string            `json:"name"`
				Namespace   string            `json:"namespace"`
				Labels      map[string]string `json:"labels"`
				Annotations map[string]string `json:"annotations"`
			} `json:"metadata"`
			Spec struct {
				Replicas int    `json:"replicas"`
				Image    string `json:"image"`
				RepoPath string `json:"repoPath"`

				Env []struct {
					Name string `json:"name"`
				} `json:"env"`
			} `json:"spec"`
			Status struct {
				ReadyReplicas int    `json:"readyReplicas"`
				Phase         string `json:"phase"`
			} `json:"status"`
		} `json:"deployments"`
		Pods []struct {
			Metadata struct {
				Name      string            `json:"name"`
				Namespace string            `json:"namespace"`
				Labels    map[string]string `json:"labels"`
			} `json:"metadata"`
			Spec struct {
				Image string `json:"image"`
			} `json:"spec"`
			Status struct {
				Phase string `json:"phase"`
			} `json:"status"`
		} `json:"pods"`
		ArgoApps []struct {
			Metadata struct {
				Name      string `json:"name"`
				Namespace string `json:"namespace"`
			} `json:"metadata"`
			Spec struct {
				Source struct {
					Path           string `json:"path"`
					TargetRevision string `json:"targetRevision"`
				} `json:"source"`
			} `json:"spec"`
			Status struct {
				Sync struct {
					Status   string `json:"status"`
					Revision string `json:"revision"`
				} `json:"sync"`
				Health struct {
					Status string `json:"status"`
				} `json:"health"`
			} `json:"status"`
		} `json:"argocd_applications"`

		Items []struct {
			Kind     string `json:"kind"`
			Metadata struct {
				Name      string            `json:"name"`
				Namespace string            `json:"namespace"`
				Labels    map[string]string `json:"labels"`
			} `json:"metadata"`
		} `json:"items"`
	}
	if err := json.Unmarshal(raw, &doc); err != nil {
		return sdlc.Observation{}, fmt.Errorf("parse kubernetes payload: %w", err)
	}

	obs := NewBaseObservation(c.ID(), anchor)
	headSHA := strings.ToLower(strings.TrimSpace(anchor.CommitSHA))

	for _, d := range doc.Deployments {
		if strings.EqualFold(d.Kind, "Secret") {
			continue
		}
		sha := extractCommitSHA(
			d.Metadata.Annotations["darkmatter.decapod.dev/commit-sha"],
			d.Metadata.Labels["git-sha"],
			d.Metadata.Labels["commit_sha"],
			d.Spec.Image,
		)
		comp := resolveComponent(nonEmptyStr(d.Spec.RepoPath, d.Metadata.Annotations["repo-path"]), d.Metadata.Name, "k8s/"+nonEmptyStr(d.Metadata.Namespace, "default"))
		labels := ScrubMap(d.Metadata.Labels)
		if labels == nil {
			labels = map[string]string{}
		}
		labels["ready_replicas"] = fmt.Sprintf("%d/%d", d.Status.ReadyReplicas, d.Spec.Replicas)
		if len(d.Spec.Env) > 0 {
			names := make([]string, 0, len(d.Spec.Env))
			for _, e := range d.Spec.Env {
				if n := strings.TrimSpace(e.Name); n != "" && !ContainsSecretPattern(n) {
					names = append(names, n)
				}
			}
			if len(names) > 0 {
				labels["env_keys"] = strings.Join(names, ",")
			}
		}
		if headSHA != "" && sha != "" && sha != headSHA {
			labels["sha_drift"] = "behind_head"
		}
		state := normalizeRuntimeState(d.Status.Phase)
		if d.Spec.Replicas > 0 && d.Status.ReadyReplicas == d.Spec.Replicas {
			state = "running"
		} else if d.Spec.Replicas > 0 && d.Status.ReadyReplicas < d.Spec.Replicas {
			state = "degraded"
		}
		obs.RuntimeDeployments = append(obs.RuntimeDeployments, sdlc.RuntimeDeployment{
			ID:          fmt.Sprintf("k8s:deploy:%s/%s", ScrubString(d.Metadata.Namespace), ScrubString(d.Metadata.Name)),
			Runtime:     "kubernetes",
			Name:        ScrubString(d.Metadata.Name),
			Namespace:   ScrubString(d.Metadata.Namespace),
			Context:     ScrubString(doc.Context),
			Image:       ScrubString(d.Spec.Image),
			State:       state,
			ComponentID: comp,
			CommitSHA:   sha,
			Labels:      ScrubMap(labels),
			Anchor:      anchorWithCommit(anchor, sha, comp),
		})
	}

	for _, p := range doc.Pods {
		sha := extractCommitSHA(p.Metadata.Labels["git-sha"], p.Metadata.Labels["commit_sha"], p.Spec.Image)
		comp := resolveComponent("", p.Metadata.Labels["app"], "k8s/"+nonEmptyStr(p.Metadata.Namespace, "default"))
		obs.RuntimeDeployments = append(obs.RuntimeDeployments, sdlc.RuntimeDeployment{
			ID:          fmt.Sprintf("k8s:pod:%s/%s", ScrubString(p.Metadata.Namespace), ScrubString(p.Metadata.Name)),
			Runtime:     "kubernetes",
			Name:        ScrubString(p.Metadata.Name),
			Namespace:   ScrubString(p.Metadata.Namespace),
			Context:     ScrubString(doc.Context),
			Image:       ScrubString(p.Spec.Image),
			State:       normalizeRuntimeState(p.Status.Phase),
			ComponentID: comp,
			CommitSHA:   sha,
			Labels:      ScrubMap(p.Metadata.Labels),
			Anchor:      anchorWithCommit(anchor, sha, comp),
		})
	}

	for _, app := range doc.ArgoApps {
		sha := extractCommitSHA(app.Status.Sync.Revision)
		comp := resolveComponent(app.Spec.Source.Path, app.Metadata.Name, "k8s/argocd")
		labels := map[string]string{
			"argocd_sync":   app.Status.Sync.Status,
			"argocd_health": app.Status.Health.Status,
			"target_rev":    app.Spec.Source.TargetRevision,
		}
		if headSHA != "" && sha != "" && sha != headSHA {
			labels["sha_drift"] = "behind_head"
		}
		obs.RuntimeDeployments = append(obs.RuntimeDeployments, sdlc.RuntimeDeployment{
			ID:          fmt.Sprintf("k8s:argocd:%s/%s", ScrubString(app.Metadata.Namespace), ScrubString(app.Metadata.Name)),
			Runtime:     "argocd",
			Name:        ScrubString(app.Metadata.Name),
			Namespace:   ScrubString(app.Metadata.Namespace),
			Context:     ScrubString(doc.Context),
			State:       normalizeRuntimeState(nonEmptyStr(app.Status.Health.Status, app.Status.Sync.Status)),
			ComponentID: comp,
			CommitSHA:   sha,
			Labels:      ScrubMap(labels),
			Anchor:      anchorWithCommit(anchor, sha, comp),
		})
	}

	skippedSecrets := 0
	for _, it := range doc.Items {
		if strings.EqualFold(it.Kind, "Secret") {
			skippedSecrets++
		}
	}
	if skippedSecrets > 0 {
		obs.TelemetrySignals = append(obs.TelemetrySignals, sdlc.TelemetrySignal{
			ID:          "k8s:secret_exclusion_audit",
			Kind:        "secret_policy_guard",
			Severity:    "info",
			ComponentID: "k8s/rbac",
			Title:       "v1/Secret payloads excluded by Darkmatter read-only guard",
			Summary:     fmt.Sprintf("Excluded %d v1/Secret objects (zero secret data read or retained).", skippedSecrets),
			Anchor:      anchor,
		})
	}

	obs.HealthReason = fmt.Sprintf("Observed %d Kubernetes/ArgoCD workloads (v1/Secret data strictly excluded).", len(obs.RuntimeDeployments))
	return obs, nil
}

func anchorWithCommit(base sdlc.Anchor, sha, comp string) sdlc.Anchor {
	a := base
	if sha != "" {
		a.CommitSHA = sha
		a.HashAlg = sdlc.DetectHashAlg(sha)
	}
	if comp != "" {
		a.ComponentID = comp
	}
	a.Normalize("")
	return a
}

func normalizeRuntimeState(raw string) string {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "running", "active", "ready", "healthy", "succeeded", "synced", "up", "live", "success":
		return "running"
	case "degraded", "failed", "error", "outofsync", "crashloopbackoff", "unhealthy", "updating":
		return "degraded"
	case "paused", "suspended", "pending", "progressing", "building", "queued":
		return "paused"
	case "exited", "stopped", "terminated", "inactive", "canceled", "cancelled":
		return "exited"
	default:
		return "unknown"
	}
}
