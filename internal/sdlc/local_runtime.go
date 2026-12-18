package sdlc

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"github.com/DecapodLabs/darkmatter/internal/manifold"
)

const (
	localRuntimeExtensionID = "builtin.local_runtime"
	maxRuntimeResponseBytes = 2 * 1024 * 1024
	localRuntimeTimeout     = 5 * time.Second
)

var safeKubeContextRe = regexp.MustCompile(`^[a-zA-Z0-9._:@/-]{1,128}$`)

type RuntimeCommandRunner func(ctx context.Context, name string, args ...string) ([]byte, error)

type LocalRuntimeIntrospector struct {
	RunCommand   RuntimeCommandRunner
	DockerClient func(socketPath string) *http.Client
}

func NewLocalRuntimeIntrospector() *LocalRuntimeIntrospector {
	return &LocalRuntimeIntrospector{}
}

func (l *LocalRuntimeIntrospector) ID() string   { return localRuntimeExtensionID }
func (l *LocalRuntimeIntrospector) Name() string { return "Opt-In Local Runtime Introspector" }
func (l *LocalRuntimeIntrospector) Capabilities() []string {
	return []string{"docker_readonly", "apple_container_readonly", "kubectl_allowlisted_readonly"}
}
func (l *LocalRuntimeIntrospector) ZeroEgress() bool { return true }

func (l *LocalRuntimeIntrospector) Enabled(cfg HostConfig) bool {
	return cfg.LocalRuntime.Enabled
}

func (l *LocalRuntimeIntrospector) Observe(ctx context.Context, target RepoTarget, anchor Anchor, hints *RepoHints, cfg HostConfig) (Observation, error) {
	obs := Observation{
		SchemaVersion:     ObservationSchemaVersion,
		ExtensionID:       l.ID(),
		ExtensionKind:     RuntimeBuiltinLocal,
		ReadOnly:          true,
		GrantsReadiness:   false,
		AuthorityBoundary: AuthorityBoundary,
		ObservedAt:        time.Now().UTC().Format(time.RFC3339),
		Anchor:            anchor,
		Health:            HealthDisabled,
	}
	obs.EnsureNonNilSlices()

	if !cfg.LocalRuntime.Enabled {
		obs.Health = HealthDisabled
		obs.HealthReason = "Local runtime introspection is disabled by default."
		return obs, nil
	}

	rtCfg := cfg.LocalRuntime
	var notes []string
	probed := 0
	succeeded := 0

	if rtCfg.Docker {
		probed++
		sock := strings.TrimSpace(rtCfg.DockerSocket)
		if sock == "" {
			sock = "/var/run/docker.sock"
		}
		deps, err := l.observeDocker(ctx, sock, target, anchor, hints)
		if err != nil {
			notes = append(notes, "docker: unavailable")
		} else {
			succeeded++
			obs.RuntimeDeployments = append(obs.RuntimeDeployments, deps...)
		}
	}

	if rtCfg.AppleContainer {
		probed++
		deps, err := l.observeAppleContainer(ctx, target, anchor, hints)
		if err != nil {
			notes = append(notes, "apple_container: unavailable")
		} else {
			succeeded++
			obs.RuntimeDeployments = append(obs.RuntimeDeployments, deps...)
		}
	}

	if rtCfg.Kubectl {
		if len(rtCfg.AllowedKubeContexts) == 0 {
			notes = append(notes, "kubectl: no allowed_kube_contexts configured (fail-closed)")
		} else {
			for _, rawCtx := range rtCfg.AllowedKubeContexts {
				kctx := strings.TrimSpace(rawCtx)
				if !safeKubeContextRe.MatchString(kctx) || strings.HasPrefix(kctx, "-") {
					notes = append(notes, "kubectl: skipped invalid context name")
					continue
				}
				probed++
				deps, err := l.observeKubectlContext(ctx, kctx, target, anchor, hints)
				if err != nil {
					notes = append(notes, fmt.Sprintf("kubectl[%s]: unavailable", kctx))
				} else {
					succeeded++
					obs.RuntimeDeployments = append(obs.RuntimeDeployments, deps...)
				}
			}
		}
	}

	if len(obs.RuntimeDeployments) > MaxEntitiesPerObservation {
		obs.RuntimeDeployments = obs.RuntimeDeployments[:MaxEntitiesPerObservation]
		obs.Truncated = true
	}

	switch {
	case probed == 0:
		obs.Health = HealthUnconfigured
		obs.HealthReason = nonEmptyStr(strings.Join(notes, "; "), "Local runtime enabled but no providers (docker/apple_container/kubectl) selected.")
	case succeeded == 0:
		obs.Health = HealthDegraded
		obs.HealthReason = strings.Join(notes, "; ")
	case len(notes) > 0:
		obs.Health = HealthActiveFresh
		obs.HealthReason = fmt.Sprintf("Observed %d local runtime units (%s).", len(obs.RuntimeDeployments), strings.Join(notes, "; "))
	default:
		obs.Health = HealthActiveFresh
		obs.HealthReason = fmt.Sprintf("Observed %d local runtime units (read-only).", len(obs.RuntimeDeployments))
	}
	return obs, nil
}

type dockerContainerSummary struct {
	ID      string            `json:"Id"`
	Names   []string          `json:"Names"`
	Image   string            `json:"Image"`
	ImageID string            `json:"ImageID"`
	State   string            `json:"State"`
	Status  string            `json:"Status"`
	Ports   []dockerPortEntry `json:"Ports"`
	Labels  map[string]string `json:"Labels"`
}

type dockerPortEntry struct {
	PrivatePort int    `json:"PrivatePort"`
	PublicPort  int    `json:"PublicPort"`
	Type        string `json:"Type"`
}

func (l *LocalRuntimeIntrospector) observeDocker(ctx context.Context, socketPath string, target RepoTarget, anchor Anchor, hints *RepoHints) ([]RuntimeDeployment, error) {
	client := l.dockerHTTPClient(socketPath)
	reqCtx, cancel := context.WithTimeout(ctx, localRuntimeTimeout)
	defer cancel()

	req, err := http.NewRequestWithContext(reqCtx, http.MethodGet, "http://docker/containers/json?all=1", nil)
	if err != nil {
		return nil, err
	}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("docker returned HTTP %d", resp.StatusCode)
	}
	raw, err := io.ReadAll(io.LimitReader(resp.Body, maxRuntimeResponseBytes+1))
	if err != nil || len(raw) > maxRuntimeResponseBytes {
		return nil, errors.New("docker response invalid or oversized")
	}
	var containers []dockerContainerSummary
	if err := json.Unmarshal(raw, &containers); err != nil {
		return nil, err
	}

	nowStr := time.Now().UTC().Format(time.RFC3339)
	out := make([]RuntimeDeployment, 0, len(containers))
	for _, c := range containers {
		name := shortContainerID(c.ID)
		if len(c.Names) > 0 && strings.TrimSpace(c.Names[0]) != "" {
			name = strings.TrimPrefix(strings.TrimSpace(c.Names[0]), "/")
		}
		safeLabels := pickSafeRuntimeLabels(c.Labels)
		commitSHA := firstNonEmptyLabel(c.Labels, "org.opencontainers.image.revision", "git.commit", "com.decapod.commit_sha")
		compID := correlateRuntimeToComponent(name, c.Image, c.Labels, target, hints)
		var ports []string
		for _, p := range c.Ports {
			if p.PublicPort > 0 {
				ports = append(ports, fmt.Sprintf("%d->%d/%s", p.PublicPort, p.PrivatePort, nonEmptyStr(p.Type, "tcp")))
			} else if p.PrivatePort > 0 {
				ports = append(ports, fmt.Sprintf("%d/%s", p.PrivatePort, nonEmptyStr(p.Type, "tcp")))
			}
		}
		depAnchor := anchor
		depAnchor.ComponentID = compID
		if DetectHashAlg(commitSHA) != "" {
			depAnchor.CommitSHA = strings.ToLower(commitSHA)
			depAnchor.HashAlg = DetectHashAlg(commitSHA)
		}
		out = append(out, RuntimeDeployment{
			ID:          "docker:" + shortContainerID(c.ID),
			Runtime:     "docker",
			Name:        name,
			Image:       c.Image,
			ImageDigest: c.ImageID,
			State:       normalizeRuntimeState(c.State),
			ComponentID: compID,
			CommitSHA:   strings.ToLower(commitSHA),
			Ports:       ports,
			Labels:      safeLabels,
			ObservedAt:  nowStr,
			Anchor:      depAnchor,
		})
	}
	return out, nil
}

func (l *LocalRuntimeIntrospector) dockerHTTPClient(socketPath string) *http.Client {
	if l.DockerClient != nil {
		return l.DockerClient(socketPath)
	}
	dialer := &net.Dialer{Timeout: 2 * time.Second}
	return &http.Client{
		Timeout: localRuntimeTimeout,
		Transport: &http.Transport{
			DialContext: func(ctx context.Context, _, _ string) (net.Conn, error) {
				return dialer.DialContext(ctx, "unix", socketPath)
			},
		},
	}
}

type appleContainerEntry struct {
	ID            string `json:"id"`
	Status        string `json:"status"`
	Configuration struct {
		ID    string `json:"id"`
		Image struct {
			Reference string `json:"reference"`
			Digest    string `json:"digest"`
		} `json:"image"`
		Labels map[string]string `json:"labels"`
	} `json:"configuration"`
}

func (l *LocalRuntimeIntrospector) observeAppleContainer(ctx context.Context, target RepoTarget, anchor Anchor, hints *RepoHints) ([]RuntimeDeployment, error) {
	raw, err := l.runCmd(ctx, "container", "list", "--format", "json")
	if err != nil {
		return nil, err
	}
	var items []appleContainerEntry
	if err := json.Unmarshal(bytes.TrimSpace(raw), &items); err != nil {
		return nil, err
	}
	nowStr := time.Now().UTC().Format(time.RFC3339)
	out := make([]RuntimeDeployment, 0, len(items))
	for _, item := range items {
		id := nonEmptyStr(item.ID, item.Configuration.ID)
		if id == "" {
			continue
		}
		safeLabels := pickSafeRuntimeLabels(item.Configuration.Labels)
		commitSHA := firstNonEmptyLabel(item.Configuration.Labels, "org.opencontainers.image.revision", "git.commit")
		compID := correlateRuntimeToComponent(id, item.Configuration.Image.Reference, item.Configuration.Labels, target, hints)
		depAnchor := anchor
		depAnchor.ComponentID = compID
		if DetectHashAlg(commitSHA) != "" {
			depAnchor.CommitSHA = strings.ToLower(commitSHA)
			depAnchor.HashAlg = DetectHashAlg(commitSHA)
		}
		out = append(out, RuntimeDeployment{
			ID:          "apple_container:" + id,
			Runtime:     "apple_container",
			Name:        id,
			Image:       item.Configuration.Image.Reference,
			ImageDigest: item.Configuration.Image.Digest,
			State:       normalizeRuntimeState(item.Status),
			ComponentID: compID,
			CommitSHA:   strings.ToLower(commitSHA),
			Labels:      safeLabels,
			ObservedAt:  nowStr,
			Anchor:      depAnchor,
		})
	}
	return out, nil
}

type kubePodList struct {
	Items []struct {
		Metadata struct {
			Name        string            `json:"name"`
			Namespace   string            `json:"namespace"`
			Labels      map[string]string `json:"labels"`
			Annotations map[string]string `json:"annotations"`
		} `json:"metadata"`
		Spec struct {
			Containers []struct {
				Name  string `json:"name"`
				Image string `json:"image"`
			} `json:"containers"`
		} `json:"spec"`
		Status struct {
			Phase             string `json:"phase"`
			ContainerStatuses []struct {
				ImageID string `json:"imageID"`
			} `json:"containerStatuses"`
		} `json:"status"`
	} `json:"items"`
}

func (l *LocalRuntimeIntrospector) observeKubectlContext(ctx context.Context, kubeCtx string, target RepoTarget, anchor Anchor, hints *RepoHints) ([]RuntimeDeployment, error) {

	raw, err := l.runCmd(ctx, "kubectl", "--context", kubeCtx, "get", "pods", "--all-namespaces", "--request-timeout=5s", "-o", "json")
	if err != nil {
		return nil, err
	}
	var list kubePodList
	if err := json.Unmarshal(bytes.TrimSpace(raw), &list); err != nil {
		return nil, err
	}
	nowStr := time.Now().UTC().Format(time.RFC3339)
	out := make([]RuntimeDeployment, 0, len(list.Items))
	for _, pod := range list.Items {
		img := ""
		if len(pod.Spec.Containers) > 0 {
			img = pod.Spec.Containers[0].Image
		}
		digest := ""
		if len(pod.Status.ContainerStatuses) > 0 {
			digest = pod.Status.ContainerStatuses[0].ImageID
		}
		safeLabels := pickSafeRuntimeLabels(pod.Metadata.Labels)
		commitSHA := firstNonEmptyLabel(pod.Metadata.Annotations, "org.opencontainers.image.revision", "git.commit")
		if commitSHA == "" {
			commitSHA = firstNonEmptyLabel(pod.Metadata.Labels, "org.opencontainers.image.revision", "git.commit")
		}
		compID := correlateRuntimeToComponent(pod.Metadata.Name, img, pod.Metadata.Labels, target, hints)
		depAnchor := anchor
		depAnchor.ComponentID = compID
		if DetectHashAlg(commitSHA) != "" {
			depAnchor.CommitSHA = strings.ToLower(commitSHA)
			depAnchor.HashAlg = DetectHashAlg(commitSHA)
		}
		out = append(out, RuntimeDeployment{
			ID:          fmt.Sprintf("k8s:%s:%s/%s", kubeCtx, pod.Metadata.Namespace, pod.Metadata.Name),
			Runtime:     "kubernetes",
			Name:        pod.Metadata.Name,
			Namespace:   pod.Metadata.Namespace,
			Context:     kubeCtx,
			Image:       img,
			ImageDigest: digest,
			State:       normalizeRuntimeState(pod.Status.Phase),
			ComponentID: compID,
			CommitSHA:   strings.ToLower(commitSHA),
			Labels:      safeLabels,
			ObservedAt:  nowStr,
			Anchor:      depAnchor,
		})
	}
	return out, nil
}

func (l *LocalRuntimeIntrospector) runCmd(ctx context.Context, name string, args ...string) ([]byte, error) {
	if l.RunCommand != nil {
		return l.RunCommand(ctx, name, args...)
	}
	runCtx, cancel := context.WithTimeout(ctx, localRuntimeTimeout)
	defer cancel()
	cmd := exec.CommandContext(runCtx, name, args...)
	stdout := &limitedBytesBuffer{max: maxRuntimeResponseBytes + 1}
	cmd.Stdout = stdout
	cmd.Stderr = io.Discard
	if err := cmd.Run(); err != nil {
		return nil, err
	}
	data := stdout.buf.Bytes()
	if len(data) > maxRuntimeResponseBytes {
		return nil, errors.New("runtime CLI output exceeded cap")
	}
	return data, nil
}

var allowedRuntimeLabelKeys = map[string]bool{
	"app":                                   true,
	"app.kubernetes.io/name":                true,
	"app.kubernetes.io/component":           true,
	"app.kubernetes.io/part-of":             true,
	"app.kubernetes.io/version":             true,
	"com.docker.compose.project":            true,
	"com.docker.compose.service":            true,
	"org.opencontainers.image.revision":     true,
	"org.opencontainers.image.source":       true,
	"org.opencontainers.image.version":      true,
	"org.opencontainers.image.title":        true,
	"git.commit":                            true,
	"com.decapod.component":                 true,
	"com.decapod.commit_sha":                true,
}

func pickSafeRuntimeLabels(in map[string]string) map[string]string {
	if len(in) == 0 {
		return nil
	}
	out := map[string]string{}
	for k, v := range in {
		if !allowedRuntimeLabelKeys[strings.ToLower(k)] || isSecretLikeKey(k) {
			continue
		}
		clean := strings.TrimSpace(v)
		if len(clean) > 160 {
			clean = clean[:160]
		}
		if clean != "" {
			out[k] = clean
		}
	}
	if len(out) == 0 {
		return nil
	}
	return out
}

func firstNonEmptyLabel(labels map[string]string, keys ...string) string {
	for _, k := range keys {
		if v := strings.TrimSpace(labels[k]); v != "" {
			return v
		}
	}
	return ""
}

func correlateRuntimeToComponent(name, image string, labels map[string]string, target RepoTarget, hints *RepoHints) string {
	if explicit := strings.TrimSpace(labels["com.decapod.component"]); explicit != "" {
		return explicit
	}
	if workDir := strings.TrimSpace(labels["com.docker.compose.project.working_dir"]); workDir != "" && target.RepoRoot != "" {
		if rel, err := filepath.Rel(target.RepoRoot, workDir); err == nil && filepath.IsLocal(rel) && rel != "." {
			return manifold.ComponentIDForPath(filepath.ToSlash(rel) + "/Dockerfile")
		}
	}
	if comp := strings.TrimSpace(labels["app.kubernetes.io/component"]); comp != "" {
		return "runtime/" + comp
	}
	if svc := strings.TrimSpace(labels["com.docker.compose.service"]); svc != "" {
		return "cmd/" + svc
	}
	if hints != nil {
		lowName := strings.ToLower(name + " " + image)
		for _, svc := range hints.ServiceNames {
			if svc != "" && strings.Contains(lowName, strings.ToLower(svc)) {
				return "cmd/" + svc
			}
		}
	}
	return ""
}

func normalizeRuntimeState(raw string) string {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "running", "active", "up":
		return "running"
	case "exited", "stopped", "succeeded", "completed":
		return "exited"
	case "paused", "pending", "creating":
		return "paused"
	case "failed", "crashloopbackoff", "degraded", "dead", "restarting":
		return "degraded"
	default:
		return "unknown"
	}
}

func shortContainerID(id string) string {
	id = strings.TrimSpace(id)
	if len(id) > 12 {
		return id[:12]
	}
	return id
}
