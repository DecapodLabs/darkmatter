package connectors

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/DecapodLabs/darkmatter/internal/manifold"
	"github.com/DecapodLabs/darkmatter/internal/sdlc"
)

type githubActionsConnector struct{}

func (c *githubActionsConnector) ID() string          { return "github_actions" }
func (c *githubActionsConnector) DisplayName() string { return "GitHub Actions" }
func (c *githubActionsConnector) Category() Category  { return CategoryCIPipeline }
func (c *githubActionsConnector) Capabilities() []string {
	return []string{"workflow_runs", "sha_binding_55", "required_checks"}
}
func (c *githubActionsConnector) DefaultAllowedHosts() []string { return []string{"api.github.com"} }
func (c *githubActionsConnector) CredentialSlots() []string     { return []string{"github_token"} }

func (c *githubActionsConnector) Health(ctx context.Context, cfg ConnectorConfig, client *sdlc.EgressClient) ConnectorHealth {
	return standardHealthProbe(ctx, c, cfg, client, "/rate_limit", map[string]string{"X-GitHub-Api-Version": "2022-11-28"})
}

func (c *githubActionsConnector) Observe(ctx context.Context, req ObserveRequest, client *sdlc.EgressClient) (sdlc.Observation, error) {
	return standardObserve(ctx, c, req, client, "/actions/runs", map[string]string{"X-GitHub-Api-Version": "2022-11-28"})
}

func (c *githubActionsConnector) ParsePayload(raw []byte, anchor sdlc.Anchor, _ map[string]string) (sdlc.Observation, error) {
	var doc struct {
		WorkflowRuns []struct {
			ID         int64  `json:"id"`
			Name       string `json:"name"`
			Path       string `json:"path"`
			HeadBranch string `json:"head_branch"`
			HeadSHA    string `json:"head_sha"`
			Status     string `json:"status"`
			Conclusion string `json:"conclusion"`
			HTMLURL    string `json:"html_url"`
			CreatedAt  string `json:"created_at"`
			UpdatedAt  string `json:"updated_at"`
			Required   bool   `json:"required"`
		} `json:"workflow_runs"`
	}
	if err := json.Unmarshal(raw, &doc); err != nil {
		return sdlc.Observation{}, fmt.Errorf("parse github_actions payload: %w", err)
	}

	obs := NewBaseObservation(c.ID(), anchor)
	headSHA := strings.ToLower(strings.TrimSpace(anchor.CommitSHA))

	for _, run := range doc.WorkflowRuns {
		rec := nonEmptyStr(run.Conclusion, run.Status)
		candSHA := extractCommitSHA(run.HeadSHA)
		st, bind := sdlc.BindReceiptToHead(rec, candSHA, headSHA)
		wfPath := nonEmptyStr(run.Path, ".github/workflows/"+run.Name+".yml")
		comp := manifold.ComponentIDForPath(wfPath)
		runAnchor := anchorWithCommit(anchor, candSHA, comp)
		if run.HeadBranch != "" {
			runAnchor.Branch = ScrubString(run.HeadBranch)
		}
		obs.CIRuns = append(obs.CIRuns, sdlc.CIRunObservation{
			ID:              fmt.Sprintf("github_actions:run:%d", run.ID),
			Provider:        "github_actions",
			Pipeline:        ScrubString(nonEmptyStr(run.Name, wfPath)),
			RunID:           fmt.Sprintf("%d", run.ID),
			Status:          st,
			RecordedStatus:  ScrubString(rec),
			BindingStatus:   bind,
			CandidateSHA:    candSHA,
			ObservedHeadSHA: headSHA,
			ComponentID:     comp,
			URL:             ScrubString(run.HTMLURL),
			StartedAt:       ScrubString(run.CreatedAt),
			CompletedAt:     ScrubString(run.UpdatedAt),
			Summary:         fmt.Sprintf("GitHub Actions %s=%s (%s)", ScrubString(run.Name), ScrubString(rec), bind),
			Required:        run.Required,
			Anchor:          runAnchor,
		})
	}
	obs.HealthReason = fmt.Sprintf("Observed %d GitHub Actions workflow runs (read-only, SHA-bound).", len(obs.CIRuns))
	return obs, nil
}

type buildkiteConnector struct{}

func (c *buildkiteConnector) ID() string          { return "buildkite" }
func (c *buildkiteConnector) DisplayName() string { return "Buildkite" }
func (c *buildkiteConnector) Category() Category  { return CategoryCIPipeline }
func (c *buildkiteConnector) Capabilities() []string {
	return []string{"builds", "jobs", "sha_binding_55"}
}
func (c *buildkiteConnector) DefaultAllowedHosts() []string { return []string{"api.buildkite.com"} }
func (c *buildkiteConnector) CredentialSlots() []string     { return []string{"buildkite_token"} }

func (c *buildkiteConnector) Health(ctx context.Context, cfg ConnectorConfig, client *sdlc.EgressClient) ConnectorHealth {
	return standardHealthProbe(ctx, c, cfg, client, "/v2/user", nil)
}

func (c *buildkiteConnector) Observe(ctx context.Context, req ObserveRequest, client *sdlc.EgressClient) (sdlc.Observation, error) {
	return standardObserve(ctx, c, req, client, "/v2/builds", nil)
}

func (c *buildkiteConnector) ParsePayload(raw []byte, anchor sdlc.Anchor, _ map[string]string) (sdlc.Observation, error) {
	type bkBuild struct {
		ID         string `json:"id"`
		Number     int    `json:"number"`
		State      string `json:"state"`
		Branch     string `json:"branch"`
		Commit     string `json:"commit"`
		WebURL     string `json:"web_url"`
		StartedAt  string `json:"started_at"`
		FinishedAt string `json:"finished_at"`
		Pipeline   struct {
			Slug string `json:"slug"`
			Name string `json:"name"`
		} `json:"pipeline"`
		Required bool `json:"required"`
	}
	var builds []bkBuild
	if err := json.Unmarshal(raw, &builds); err != nil {
		var wrapped struct {
			Builds []bkBuild `json:"builds"`
		}
		if wErr := json.Unmarshal(raw, &wrapped); wErr != nil {
			return sdlc.Observation{}, fmt.Errorf("parse buildkite payload: %w", err)
		}
		builds = wrapped.Builds
	}

	obs := NewBaseObservation(c.ID(), anchor)
	headSHA := strings.ToLower(strings.TrimSpace(anchor.CommitSHA))
	comp := manifold.ComponentIDForPath(".buildkite/pipeline.yml")

	for _, b := range builds {
		candSHA := extractCommitSHA(b.Commit)
		st, bind := sdlc.BindReceiptToHead(b.State, candSHA, headSHA)
		pipe := ScrubString(nonEmptyStr(b.Pipeline.Slug, nonEmptyStr(b.Pipeline.Name, "buildkite")))
		runAnchor := anchorWithCommit(anchor, candSHA, comp)
		if b.Branch != "" {
			runAnchor.Branch = ScrubString(b.Branch)
		}
		obs.CIRuns = append(obs.CIRuns, sdlc.CIRunObservation{
			ID:              fmt.Sprintf("buildkite:%s:%d", pipe, b.Number),
			Provider:        "buildkite",
			Pipeline:        pipe,
			RunID:           ScrubString(nonEmptyStr(b.ID, fmt.Sprintf("%d", b.Number))),
			Status:          st,
			RecordedStatus:  ScrubString(b.State),
			BindingStatus:   bind,
			CandidateSHA:    candSHA,
			ObservedHeadSHA: headSHA,
			ComponentID:     comp,
			URL:             ScrubString(b.WebURL),
			StartedAt:       ScrubString(b.StartedAt),
			CompletedAt:     ScrubString(b.FinishedAt),
			Summary:         fmt.Sprintf("Buildkite %s #%d=%s (%s)", pipe, b.Number, ScrubString(b.State), bind),
			Required:        b.Required,
			Anchor:          runAnchor,
		})
	}
	obs.HealthReason = fmt.Sprintf("Observed %d Buildkite builds (read-only, SHA-bound).", len(obs.CIRuns))
	return obs, nil
}

type jenkinsConnector struct{}

func (c *jenkinsConnector) ID() string          { return "jenkins" }
func (c *jenkinsConnector) DisplayName() string { return "Jenkins" }
func (c *jenkinsConnector) Category() Category  { return CategoryCIPipeline }
func (c *jenkinsConnector) Capabilities() []string {
	return []string{"jobs", "builds", "sha_binding_55"}
}
func (c *jenkinsConnector) DefaultAllowedHosts() []string { return []string{"*.jenkins.io"} }
func (c *jenkinsConnector) CredentialSlots() []string     { return []string{"jenkins_token"} }

func (c *jenkinsConnector) Health(ctx context.Context, cfg ConnectorConfig, client *sdlc.EgressClient) ConnectorHealth {
	return standardHealthProbe(ctx, c, cfg, client, "/api/json?tree=mode,nodeName", nil)
}

func (c *jenkinsConnector) Observe(ctx context.Context, req ObserveRequest, client *sdlc.EgressClient) (sdlc.Observation, error) {
	return standardObserve(ctx, c, req, client, "/api/json?tree=jobs[name,url,builds[number,result,building,duration,url,actions[lastBuiltRevision[SHA1,branch[name]]]]]", nil)
}

func (c *jenkinsConnector) ParsePayload(raw []byte, anchor sdlc.Anchor, _ map[string]string) (sdlc.Observation, error) {
	var doc struct {
		JobName string `json:"name"`
		Builds  []struct {
			Number   int    `json:"number"`
			Result   string `json:"result"`
			Building bool   `json:"building"`
			Duration int64  `json:"duration"`
			URL      string `json:"url"`
			Commit   string `json:"commit_sha"`
			Branch   string `json:"branch"`
			Actions  []struct {
				LastBuiltRevision struct {
					SHA1   string `json:"SHA1"`
					Branch []struct {
						Name string `json:"name"`
					} `json:"branch"`
				} `json:"lastBuiltRevision"`
			} `json:"actions"`
		} `json:"builds"`
	}
	if err := json.Unmarshal(raw, &doc); err != nil {
		return sdlc.Observation{}, fmt.Errorf("parse jenkins payload: %w", err)
	}

	obs := NewBaseObservation(c.ID(), anchor)
	headSHA := strings.ToLower(strings.TrimSpace(anchor.CommitSHA))
	pipe := ScrubString(nonEmptyStr(doc.JobName, "jenkins-job"))
	comp := manifold.ComponentIDForPath("Jenkinsfile")

	for _, b := range doc.Builds {
		sha := b.Commit
		branch := b.Branch
		for _, act := range b.Actions {
			if sha == "" && act.LastBuiltRevision.SHA1 != "" {
				sha = act.LastBuiltRevision.SHA1
			}
			if branch == "" && len(act.LastBuiltRevision.Branch) > 0 {
				branch = act.LastBuiltRevision.Branch[0].Name
			}
		}
		candSHA := extractCommitSHA(sha)
		rec := b.Result
		if b.Building && rec == "" {
			rec = "running"
		}
		st, bind := sdlc.BindReceiptToHead(rec, candSHA, headSHA)
		runAnchor := anchorWithCommit(anchor, candSHA, comp)
		if branch != "" {
			runAnchor.Branch = ScrubString(branch)
		}
		obs.CIRuns = append(obs.CIRuns, sdlc.CIRunObservation{
			ID:              fmt.Sprintf("jenkins:%s:%d", pipe, b.Number),
			Provider:        "jenkins",
			Pipeline:        pipe,
			RunID:           fmt.Sprintf("%d", b.Number),
			Status:          st,
			RecordedStatus:  ScrubString(rec),
			BindingStatus:   bind,
			CandidateSHA:    candSHA,
			ObservedHeadSHA: headSHA,
			ComponentID:     comp,
			URL:             ScrubString(b.URL),
			DurationMs:      b.Duration,
			Summary:         fmt.Sprintf("Jenkins %s #%d=%s (%s)", pipe, b.Number, ScrubString(rec), bind),
			Anchor:          runAnchor,
		})
	}
	obs.HealthReason = fmt.Sprintf("Observed %d Jenkins builds (read-only, SHA-bound).", len(obs.CIRuns))
	return obs, nil
}

type spinnakerConnector struct{}

func (c *spinnakerConnector) ID() string          { return "spinnaker" }
func (c *spinnakerConnector) DisplayName() string { return "Spinnaker" }
func (c *spinnakerConnector) Category() Category  { return CategoryCIPipeline }
func (c *spinnakerConnector) Capabilities() []string {
	return []string{"pipelines", "executions", "stage_status", "sha_binding_55"}
}
func (c *spinnakerConnector) DefaultAllowedHosts() []string { return []string{"*.spinnaker.io"} }
func (c *spinnakerConnector) CredentialSlots() []string     { return []string{"spinnaker_token"} }

func (c *spinnakerConnector) Health(ctx context.Context, cfg ConnectorConfig, client *sdlc.EgressClient) ConnectorHealth {
	return standardHealthProbe(ctx, c, cfg, client, "/health", nil)
}

func (c *spinnakerConnector) Observe(ctx context.Context, req ObserveRequest, client *sdlc.EgressClient) (sdlc.Observation, error) {
	return standardObserve(ctx, c, req, client, "/applications/executions", nil)
}

func (c *spinnakerConnector) ParsePayload(raw []byte, anchor sdlc.Anchor, _ map[string]string) (sdlc.Observation, error) {
	type spinExec struct {
		ID          string `json:"id"`
		Application string `json:"application"`
		Name        string `json:"name"`
		Status      string `json:"status"`
		Trigger     struct {
			Hash   string `json:"hash"`
			Branch string `json:"branch"`
		} `json:"trigger"`
		Stages []struct {
			Name   string `json:"name"`
			Type   string `json:"type"`
			Status string `json:"status"`
		} `json:"stages"`
	}
	var execs []spinExec
	if err := json.Unmarshal(raw, &execs); err != nil {
		var wrapped struct {
			Executions []spinExec `json:"executions"`
		}
		if wErr := json.Unmarshal(raw, &wrapped); wErr != nil {
			return sdlc.Observation{}, fmt.Errorf("parse spinnaker payload: %w", err)
		}
		execs = wrapped.Executions
	}

	obs := NewBaseObservation(c.ID(), anchor)
	headSHA := strings.ToLower(strings.TrimSpace(anchor.CommitSHA))

	for _, ex := range execs {
		candSHA := extractCommitSHA(ex.Trigger.Hash)
		st, bind := sdlc.BindReceiptToHead(ex.Status, candSHA, headSHA)
		comp := resolveComponent("", ex.Application, "infra/spinnaker")
		runAnchor := anchorWithCommit(anchor, candSHA, comp)
		if ex.Trigger.Branch != "" {
			runAnchor.Branch = ScrubString(ex.Trigger.Branch)
		}
		obs.CIRuns = append(obs.CIRuns, sdlc.CIRunObservation{
			ID:              "spinnaker:exec:" + ScrubString(nonEmptyStr(ex.ID, ex.Name)),
			Provider:        "spinnaker",
			Pipeline:        ScrubString(nonEmptyStr(ex.Name, ex.Application)),
			Job:             ScrubString(ex.Application),
			RunID:           ScrubString(ex.ID),
			Status:          st,
			RecordedStatus:  ScrubString(ex.Status),
			BindingStatus:   bind,
			CandidateSHA:    candSHA,
			ObservedHeadSHA: headSHA,
			ComponentID:     comp,
			Summary:         fmt.Sprintf("Spinnaker %s/%s=%s (%d stages, %s)", ScrubString(ex.Application), ScrubString(ex.Name), ScrubString(ex.Status), len(ex.Stages), bind),
			Anchor:          runAnchor,
		})
	}
	obs.HealthReason = fmt.Sprintf("Observed %d Spinnaker pipeline executions (read-only, SHA-bound).", len(obs.CIRuns))
	return obs, nil
}
