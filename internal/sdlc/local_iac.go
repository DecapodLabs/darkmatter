package sdlc

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os/exec"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/DecapodLabs/darkmatter/internal/localgit"
	"github.com/DecapodLabs/darkmatter/internal/manifold"
)

const (
	localIaCExtensionID   = "builtin.local_iac"
	maxIaCBlobsToInspect  = 400
	maxIaCBlobBytes       = 256 * 1024
	localGitTimeout       = 15 * time.Second
	maxCBOMFilesToInspect = 300
)

type LocalIaCScanner struct{}

func NewLocalIaCScanner() *LocalIaCScanner {
	return &LocalIaCScanner{}
}

func (s *LocalIaCScanner) ID() string   { return localIaCExtensionID }
func (s *LocalIaCScanner) Name() string { return "Local IaC, CI Workflow & CBOM Scanner" }
func (s *LocalIaCScanner) Capabilities() []string {
	return []string{"iac_locations", "ci_workflows", "cbom_inventory", "infra_correlation"}
}
func (s *LocalIaCScanner) ZeroEgress() bool       { return true }
func (s *LocalIaCScanner) Enabled(HostConfig) bool { return true }

func (s *LocalIaCScanner) Observe(ctx context.Context, target RepoTarget, anchor Anchor, _ *RepoHints, _ HostConfig) (Observation, error) {
	obs := Observation{
		SchemaVersion:     ObservationSchemaVersion,
		ExtensionID:       s.ID(),
		ExtensionKind:     RuntimeBuiltinLocal,
		ReadOnly:          true,
		GrantsReadiness:   false,
		AuthorityBoundary: AuthorityBoundary,
		ObservedAt:        time.Now().UTC().Format(time.RFC3339),
		Anchor:            anchor,
		Health:            HealthActiveFresh,
	}
	obs.EnsureNonNilSlices()

	gr := newSDLCGitRunner(target.RepoRoot)
	commitSHA := strings.TrimSpace(anchor.CommitSHA)
	if commitSHA == "" {
		resolved, err := gr.resolveHead(ctx)
		if err != nil {
			obs.Health = HealthUnconfigured
			obs.HealthReason = "Repository has no readable committed HEAD."
			return obs, nil
		}
		commitSHA = resolved
		obs.Anchor.CommitSHA = commitSHA
		obs.Anchor.Normalize("")
	}

	entries, err := gr.listTreeAtCommit(ctx, commitSHA)
	if err != nil {
		obs.Health = HealthDegraded
		obs.HealthReason = "Unable to enumerate committed Git tree."
		return obs, nil
	}

	compSet := make(map[string]bool, 64)
	for _, te := range entries {
		if isIgnoredVendorOrGen(te.Path) {
			continue
		}
		compSet[manifold.ComponentIDForPath(te.Path)] = true
	}

	var iacEntries []sdlcTreeEntry
	var cbomEntries []sdlcTreeEntry
	seenBlob := map[string]bool{}
	var specs []string

	for _, te := range entries {
		if te.Size <= 0 || te.Size > maxIaCBlobBytes || isIgnoredVendorOrGen(te.Path) {
			continue
		}
		if kind := classifyIaCPath(te.Path); kind != "" && len(iacEntries) < maxIaCBlobsToInspect {
			iacEntries = append(iacEntries, te)
			if !seenBlob[te.BlobSHA] {
				seenBlob[te.BlobSHA] = true
				specs = append(specs, te.BlobSHA)
			}
		}
		if isCBOMCandidatePath(te.Path) && len(cbomEntries) < maxCBOMFilesToInspect {
			cbomEntries = append(cbomEntries, te)
			if !seenBlob[te.BlobSHA] {
				seenBlob[te.BlobSHA] = true
				specs = append(specs, te.BlobSHA)
			}
		}
	}

	blobs, err := gr.batchReadObjects(ctx, specs)
	if err != nil {
		obs.Health = HealthDegraded
		obs.HealthReason = "Unable to read committed Git blobs."
		return obs, nil
	}

	for _, te := range iacEntries {
		raw := blobs[te.BlobSHA]
		if len(raw) == 0 {
			continue
		}
		locs := extractIaCLocationsFromBlob(te.Path, string(raw), obs.Anchor, compSet)
		for _, loc := range locs {
			if obs.EntityCount() >= MaxEntitiesPerObservation {
				obs.Truncated = true
				break
			}
			obs.IaCLocations = append(obs.IaCLocations, loc)
		}
	}

	for _, te := range cbomEntries {
		raw := blobs[te.BlobSHA]
		if len(raw) == 0 {
			continue
		}
		sigs := extractCBOMSignalsFromBlob(te.Path, string(raw), obs.Anchor)
		for _, sig := range sigs {
			if obs.EntityCount() >= MaxEntitiesPerObservation {
				obs.Truncated = true
				break
			}
			obs.TelemetrySignals = append(obs.TelemetrySignals, sig)
		}
	}

	obs.HealthReason = fmt.Sprintf("Scanned %d committed IaC/workflow files and %d CBOM candidates (zero egress).", len(iacEntries), len(cbomEntries))
	return obs, nil
}

type sdlcTreeEntry struct {
	Path    string
	BlobSHA string
	Size    int64
}

type sdlcGitRunner struct {
	repoRoot string
	paths    localgit.Paths
	scopeErr error
}

func newSDLCGitRunner(repoRoot string) *sdlcGitRunner {
	abs, err := filepath.Abs(repoRoot)
	if err != nil {
		abs = repoRoot
	}
	paths, scopeErr := localgit.Resolve(abs)
	return &sdlcGitRunner{repoRoot: abs, paths: paths, scopeErr: scopeErr}
}

func (g *sdlcGitRunner) command(ctx context.Context, args ...string) (*exec.Cmd, error) {
	if g.scopeErr != nil {
		return nil, g.scopeErr
	}
	fullArgs := []string{"--no-pager", "-C", g.repoRoot, "-c", "core.fsmonitor=false", "--git-dir=" + g.paths.GitDir}
	if !g.paths.Bare {
		fullArgs = append(fullArgs, "--work-tree="+g.repoRoot)
	}
	cmd := exec.CommandContext(ctx, "git", append(fullArgs, args...)...)
	env := slices.DeleteFunc(cmd.Environ(), func(entry string) bool {
		return strings.HasPrefix(entry, "GIT_")
	})
	cmd.Env = append(env,
		"GIT_TERMINAL_PROMPT=0",
		"GIT_OPTIONAL_LOCKS=0",
		"GIT_NO_LAZY_FETCH=1",
		"GIT_NO_REPLACE_OBJECTS=1",
		"GIT_ALLOW_PROTOCOL=",
		"GIT_COMMON_DIR="+g.paths.CommonDir,
		"LC_ALL=C",
	)
	return cmd, nil
}

func (g *sdlcGitRunner) run(ctx context.Context, args ...string) ([]byte, error) {
	tctx, cancel := context.WithTimeout(ctx, localGitTimeout)
	defer cancel()
	cmd, err := g.command(tctx, args...)
	if err != nil {
		return nil, err
	}
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		return nil, fmt.Errorf("git %s: %w", strings.Join(args, " "), err)
	}
	return stdout.Bytes(), nil
}

func (g *sdlcGitRunner) resolveHead(ctx context.Context) (string, error) {
	out, err := g.run(ctx, "rev-parse", "--verify", "HEAD^{commit}")
	if err != nil {
		return "", err
	}
	sha := strings.ToLower(strings.TrimSpace(string(out)))
	if DetectHashAlg(sha) == "" {
		return "", errors.New("resolved HEAD is not a valid commit SHA")
	}
	return sha, nil
}

func readExactHeadTag(ctx context.Context, repoRoot, headSHA string) string {
	if strings.TrimSpace(repoRoot) == "" || strings.TrimSpace(headSHA) == "" {
		return ""
	}
	gr := newSDLCGitRunner(repoRoot)
	out, err := gr.run(ctx, "tag", "--points-at", headSHA)
	if err != nil {
		return ""
	}
	var tags []string
	for _, ln := range strings.Split(string(out), "\n") {
		if t := strings.TrimSpace(ln); t != "" {
			tags = append(tags, t)
		}
	}
	if len(tags) == 0 {
		return ""
	}
	sort.Strings(tags)
	return tags[0]
}

func (g *sdlcGitRunner) listTreeAtCommit(ctx context.Context, sha string) ([]sdlcTreeEntry, error) {
	tctx, cancel := context.WithTimeout(ctx, localGitTimeout)
	defer cancel()
	cmd, err := g.command(tctx, "ls-tree", "-r", "-l", "-z", sha)
	if err != nil {
		return nil, err
	}
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return nil, err
	}
	if err := cmd.Start(); err != nil {
		return nil, err
	}
	scanner := bufio.NewScanner(stdout)
	scanner.Buffer(make([]byte, 0, 64*1024), 4*1024*1024)
	scanner.Split(func(data []byte, atEOF bool) (int, []byte, error) {
		if i := bytes.IndexByte(data, 0); i >= 0 {
			return i + 1, data[:i], nil
		}
		if atEOF && len(data) != 0 {
			return 0, nil, errors.New("incomplete ls-tree record")
		}
		return 0, nil, nil
	})
	var entries []sdlcTreeEntry
	for scanner.Scan() {
		line := scanner.Text()
		tab := strings.IndexByte(line, '\t')
		if tab == -1 {
			continue
		}
		meta := strings.Fields(line[:tab])
		if len(meta) < 4 || meta[1] != "blob" {
			continue
		}
		sz, err := strconv.ParseInt(meta[3], 10, 64)
		if err != nil || sz < 0 {
			continue
		}
		entries = append(entries, sdlcTreeEntry{
			BlobSHA: meta[2],
			Size:    sz,
			Path:    line[tab+1:],
		})
	}
	_ = cmd.Wait()
	return entries, scanner.Err()
}

func (g *sdlcGitRunner) batchReadObjects(ctx context.Context, specs []string) (map[string][]byte, error) {
	result := make(map[string][]byte, len(specs))
	if len(specs) == 0 {
		return result, nil
	}
	tctx, cancel := context.WithTimeout(ctx, localGitTimeout)
	defer cancel()
	cmd, err := g.command(tctx, "cat-file", "--batch")
	if err != nil {
		return nil, err
	}
	var inBuf bytes.Buffer
	for _, s := range specs {
		inBuf.WriteString(s)
		inBuf.WriteByte('\n')
	}
	cmd.Stdin = &inBuf
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return nil, err
	}
	if err := cmd.Start(); err != nil {
		return nil, err
	}
	br := bufio.NewReaderSize(stdout, 128*1024)
	for _, spec := range specs {
		hdr, err := br.ReadString('\n')
		if err != nil {
			break
		}
		hdr = strings.TrimRight(hdr, "\r\n")
		if strings.HasSuffix(hdr, " missing") {
			continue
		}
		fields := strings.Fields(hdr)
		if len(fields) < 3 {
			continue
		}
		size, err := strconv.ParseInt(fields[2], 10, 64)
		if err != nil || size < 0 {
			continue
		}
		if size > maxIaCBlobBytes {
			if _, err := io.CopyN(io.Discard, br, size+1); err != nil {
				break
			}
			continue
		}
		buf := make([]byte, size)
		if _, err := io.ReadFull(br, buf); err != nil {
			break
		}
		_, _ = br.ReadByte()
		result[spec] = buf
	}
	_ = cmd.Wait()
	return result, nil
}

func isIgnoredVendorOrGen(p string) bool {
	low := strings.ToLower(p)
	return strings.Contains(low, "node_modules/") ||
		strings.Contains(low, "/vendor/") || strings.HasPrefix(low, "vendor/") ||
		strings.Contains(low, "/target/") || strings.HasPrefix(low, "target/") ||
		strings.Contains(low, "/dist/") || strings.HasPrefix(low, "dist/") ||
		strings.HasPrefix(low, ".decapod/data/") || strings.HasPrefix(low, ".decapod/workspaces/")
}

func classifyIaCPath(p string) string {
	low := strings.ToLower(p)
	base := path.Base(low)
	ext := path.Ext(low)

	switch {
	case ext == ".tf":
		return "terraform"
	case ext == ".tofu":
		return "opentofu"
	case base == "pulumi.yaml" || base == "pulumi.yml" || (strings.HasPrefix(base, "pulumi.") && (ext == ".yaml" || ext == ".yml")):
		return "pulumi"
	case base == "chart.yaml" || base == "chart.yml" || (strings.Contains(low, "helm/") && (ext == ".yaml" || ext == ".yml")):
		return "helm"
	case base == "kustomization.yaml" || base == "kustomization.yml":
		return "kustomize"
	case base == "dockerfile" || strings.HasPrefix(base, "dockerfile.") || ext == ".dockerfile":
		return "docker"
	case strings.HasPrefix(base, "docker-compose") && (ext == ".yml" || ext == ".yaml") ||
		(base == "compose.yml" || base == "compose.yaml"):
		return "docker_compose"
	case base == "cdk.json":
		return "cdk"
	case strings.HasPrefix(low, ".github/workflows/") && (ext == ".yml" || ext == ".yaml"):
		return "github_actions"
	case strings.HasPrefix(low, ".buildkite/") && (ext == ".yml" || ext == ".yaml"):
		return "buildkite"
	case base == ".gitlab-ci.yml" || base == ".gitlab-ci.yaml":
		return "gitlab_ci"
	case ext == ".sql" && (strings.Contains(low, "migration") || strings.HasPrefix(low, "migrations/") || strings.HasPrefix(low, "db/") || strings.HasPrefix(low, "supabase/")):
		return "sql_migration"
	case base == "wrangler.toml" || base == "wrangler.jsonc" || base == "wrangler.json":
		return "edge_wrangler"
	case base == "vercel.json":
		return "edge_vercel"
	case base == "fly.toml":
		return "edge_fly"
	case strings.HasPrefix(low, "supabase/") && (base == "config.toml" || strings.Contains(low, "/functions/")):
		return "supabase"
	case (ext == ".yaml" || ext == ".yml" || ext == ".json") &&
		(strings.Contains(low, "k8s/") || strings.Contains(low, "kubernetes/") || strings.Contains(low, "deploy/") ||
			strings.Contains(low, "manifests/") || strings.Contains(low, "cloudformation/") || strings.Contains(low, "infra/")):
		return "manifest_probe"
	default:
		return ""
	}
}

var (
	tfResourceRe    = regexp.MustCompile(`(?m)^\s*resource\s+"([^"]+)"\s+"([^"]+)"`)
	tfModuleRe      = regexp.MustCompile(`(?m)^\s*module\s+"([^"]+)"`)
	tfProviderRe    = regexp.MustCompile(`(?m)^\s*provider\s+"([^"]+)"`)
	tfDataRe        = regexp.MustCompile(`(?m)^\s*data\s+"([^"]+)"\s+"([^"]+)"`)
	tfSourcePathRe  = regexp.MustCompile(`(?m)^\s*source\s*=\s*"(\.\.?/[^"]+)"`)
	dockerFromRe    = regexp.MustCompile(`(?im)^\s*FROM\s+(?:--platform=\S+\s+)?([^\s]+)`)
	dockerCopyRe    = regexp.MustCompile(`(?im)^\s*(?:COPY|ADD)\s+(?:--\S+\s+)*([^\s]+)`)
	k8sAPIVersionRe = regexp.MustCompile(`(?m)^\s*apiVersion:\s*([^\s#]+)`)
	k8sKindRe       = regexp.MustCompile(`(?m)^\s*kind:\s*([A-Za-z0-9_-]+)`)
	k8sMetaNameRe   = regexp.MustCompile(`(?m)^\s+name:\s*["']?([a-zA-Z0-9._-]+)["']?`)
	cfnHeaderRe     = regexp.MustCompile(`AWSTemplateFormatVersion`)
	cfnResTypeRe    = regexp.MustCompile(`(?m)^\s*Type:\s*["']?(AWS::[A-Za-z0-9:]+)["']?`)
	sqlDDLRe        = regexp.MustCompile(`(?im)^\s*CREATE\s+(?:OR\s+REPLACE\s+)?(TABLE|VIEW|INDEX|FUNCTION|TRIGGER|POLICY)\s+(?:IF\s+NOT\s+EXISTS\s+)?(?:public\.)?([a-zA-Z0-9_."]+)`)
	yamlNameRe      = regexp.MustCompile(`(?m)^name:\s*["']?([^"'\n#]+)["']?`)
	yamlRuntimeRe   = regexp.MustCompile(`(?m)^runtime:\s*["']?([^"'\n#]+)["']?`)
	yamlJobsBlockRe = regexp.MustCompile(`(?m)^  ([a-zA-Z0-9_-]+):\s*$`)
	repoPathRefRe   = regexp.MustCompile(`\b((?:cmd|internal|pkg|src|web|portal|services|apps|supabase|scripts|tests)/[a-zA-Z0-9._/-]+)`)
	wranglerMainRe  = regexp.MustCompile(`(?m)^\s*main\s*=\s*["']([^"']+)["']`)
	wranglerNameRe  = regexp.MustCompile(`(?m)^\s*name\s*=\s*["']([^"']+)["']`)
	flyAppRe        = regexp.MustCompile(`(?m)^\s*app\s*=\s*["']([^"']+)["']`)
	composeBuildRe  = regexp.MustCompile(`(?m)^\s*(?:context|build):\s*["']?(\.?\.?/[a-zA-Z0-9._/-]+|[a-zA-Z0-9._/-]+)["']?`)
	composeSvcRe    = regexp.MustCompile(`(?m)^  ([a-zA-Z0-9._-]+):\s*$`)
)

func extractIaCLocationsFromBlob(filePath, src string, baseAnchor Anchor, compSet map[string]bool) []IaCLocation {
	kind := classifyIaCPath(filePath)
	compID := manifold.ComponentIDForPath(filePath)
	mkAnchor := func() Anchor {
		a := baseAnchor
		a.ComponentID = compID
		a.Normalize(filePath)
		return a
	}

	var out []IaCLocation
	switch kind {
	case "terraform", "opentofu":
		targets := findReferencedComponents(filePath, src, compSet)
		for _, m := range tfSourcePathRe.FindAllStringSubmatch(src, 16) {
			resolved := path.Clean(path.Join(path.Dir(filePath), m[1]))
			if c := manifold.ComponentIDForPath(resolved + "/main.tf"); compSet[c] && c != compID {
				targets = appendUniqueStr(targets, c)
			}
		}
		for _, m := range tfResourceRe.FindAllStringSubmatchIndex(src, 64) {
			resType := src[m[2]:m[3]]
			resName := src[m[4]:m[5]]
			provider := strings.SplitN(resType, "_", 2)[0]
			out = append(out, IaCLocation{
				ID:               fmt.Sprintf("%s:%s:%s.%s", kind, filePath, resType, resName),
				Kind:             kind,
				Path:             filePath,
				ComponentID:      compID,
				ResourceType:     resType,
				ResourceName:     resName,
				Provider:         provider,
				TargetComponents: targets,
				RelationKind:     "infra_provisions",
				Line:             lineOfOffset(src, m[0]),
				Anchor:           mkAnchor(),
			})
		}
		for _, m := range tfModuleRe.FindAllStringSubmatchIndex(src, 32) {
			modName := src[m[2]:m[3]]
			out = append(out, IaCLocation{
				ID:               fmt.Sprintf("%s:%s:module.%s", kind, filePath, modName),
				Kind:             kind,
				Path:             filePath,
				ComponentID:      compID,
				ResourceType:     "module",
				ResourceName:     modName,
				TargetComponents: targets,
				RelationKind:     "infra_provisions",
				Line:             lineOfOffset(src, m[0]),
				Anchor:           mkAnchor(),
			})
		}
		for _, m := range tfProviderRe.FindAllStringSubmatchIndex(src, 16) {
			prov := src[m[2]:m[3]]
			out = append(out, IaCLocation{
				ID:           fmt.Sprintf("%s:%s:provider.%s", kind, filePath, prov),
				Kind:         kind,
				Path:         filePath,
				ComponentID:  compID,
				ResourceType: "provider",
				ResourceName: prov,
				Provider:     prov,
				RelationKind: "infra_provisions",
				Line:         lineOfOffset(src, m[0]),
				Anchor:       mkAnchor(),
			})
		}
		for _, m := range tfDataRe.FindAllStringSubmatchIndex(src, 32) {
			resType := src[m[2]:m[3]]
			resName := src[m[4]:m[5]]
			out = append(out, IaCLocation{
				ID:           fmt.Sprintf("%s:%s:data.%s.%s", kind, filePath, resType, resName),
				Kind:         kind,
				Path:         filePath,
				ComponentID:  compID,
				ResourceType: "data." + resType,
				ResourceName: resName,
				Provider:     strings.SplitN(resType, "_", 2)[0],
				RelationKind: "infra_provisions",
				Line:         lineOfOffset(src, m[0]),
				Anchor:       mkAnchor(),
			})
		}
		if len(out) == 0 {
			out = append(out, IaCLocation{
				ID:           fmt.Sprintf("%s:%s", kind, filePath),
				Kind:         kind,
				Path:         filePath,
				ComponentID:  compID,
				ResourceType: "hcl_file",
				ResourceName: path.Base(filePath),
				RelationKind: "infra_provisions",
				Anchor:       mkAnchor(),
			})
		}

	case "pulumi":
		name := matchGroup1(yamlNameRe, src)
		rt := matchGroup1(yamlRuntimeRe, src)
		meta := map[string]string{}
		if rt != "" {
			meta["runtime"] = rt
		}
		out = append(out, IaCLocation{
			ID:               "pulumi:" + filePath,
			Kind:             "pulumi",
			Path:             filePath,
			ComponentID:      compID,
			ResourceType:     "pulumi_project",
			ResourceName:     nonEmptyStr(name, path.Base(filePath)),
			Provider:         "pulumi",
			TargetComponents: findReferencedComponents(filePath, src, compSet),
			RelationKind:     "infra_provisions",
			Metadata:         meta,
			Anchor:           mkAnchor(),
		})

	case "helm", "kustomize":
		name := matchGroup1(yamlNameRe, src)
		out = append(out, IaCLocation{
			ID:               kind + ":" + filePath,
			Kind:             kind,
			Path:             filePath,
			ComponentID:      compID,
			ResourceType:     kind + "_manifest",
			ResourceName:     nonEmptyStr(name, path.Base(filePath)),
			Provider:         "kubernetes",
			TargetComponents: findReferencedComponents(filePath, src, compSet),
			RelationKind:     "infra_provisions",
			Anchor:           mkAnchor(),
		})

	case "docker":
		targets := findReferencedComponents(filePath, src, compSet)
		for _, m := range dockerCopyRe.FindAllStringSubmatch(src, 32) {
			p := strings.TrimPrefix(strings.Trim(m[1], "\"'"), "./")
			if p != "" && p != "." {
				if c := manifold.ComponentIDForPath(p); compSet[c] && c != compID {
					targets = appendUniqueStr(targets, c)
				}
			}
		}
		var baseImages []string
		for _, m := range dockerFromRe.FindAllStringSubmatch(src, 8) {
			baseImages = append(baseImages, m[1])
		}
		meta := map[string]string{}
		if len(baseImages) > 0 {
			meta["base_images"] = strings.Join(baseImages, ",")
		}
		out = append(out, IaCLocation{
			ID:               "docker:" + filePath,
			Kind:             "docker",
			Path:             filePath,
			ComponentID:      compID,
			ResourceType:     "dockerfile",
			ResourceName:     path.Base(filePath),
			Provider:         "docker",
			TargetComponents: targets,
			RelationKind:     "infra_provisions",
			Metadata:         meta,
			Anchor:           mkAnchor(),
		})

	case "docker_compose":
		targets := findReferencedComponents(filePath, src, compSet)
		for _, m := range composeBuildRe.FindAllStringSubmatch(src, 24) {
			resolved := path.Clean(path.Join(path.Dir(filePath), m[1]))
			if c := manifold.ComponentIDForPath(resolved + "/Dockerfile"); compSet[c] && c != compID {
				targets = appendUniqueStr(targets, c)
			}
		}
		var svcs []string
		if idx := strings.Index(src, "services:"); idx >= 0 {
			for _, m := range composeSvcRe.FindAllStringSubmatch(src[idx:], 24) {
				svcs = append(svcs, m[1])
			}
		}
		if len(svcs) == 0 {
			svcs = []string{path.Base(filePath)}
		}
		for _, svc := range svcs {
			out = append(out, IaCLocation{
				ID:               fmt.Sprintf("docker_compose:%s:%s", filePath, svc),
				Kind:             "docker_compose",
				Path:             filePath,
				ComponentID:      compID,
				ResourceType:     "compose_service",
				ResourceName:     svc,
				Provider:         "docker",
				TargetComponents: targets,
				RelationKind:     "infra_provisions",
				Anchor:           mkAnchor(),
			})
		}

	case "cdk":
		out = append(out, IaCLocation{
			ID:               "cdk:" + filePath,
			Kind:             "cdk",
			Path:             filePath,
			ComponentID:      compID,
			ResourceType:     "cdk_app",
			ResourceName:     path.Base(filePath),
			Provider:         "aws_cdk",
			TargetComponents: findReferencedComponents(filePath, src, compSet),
			RelationKind:     "infra_provisions",
			Anchor:           mkAnchor(),
		})

	case "github_actions", "buildkite", "gitlab_ci":
		wfName := nonEmptyStr(matchGroup1(yamlNameRe, src), path.Base(filePath))
		targets := findReferencedComponents(filePath, src, compSet)

		var jobs []string
		if idx := strings.Index(src, "\njobs:"); idx >= 0 {
			for _, m := range yamlJobsBlockRe.FindAllStringSubmatch(src[idx:], 16) {
				jobs = append(jobs, m[1])
			}
		}
		meta := map[string]string{}
		if len(jobs) > 0 {
			meta["jobs"] = strings.Join(jobs, ",")
		}
		out = append(out, IaCLocation{
			ID:               fmt.Sprintf("%s:%s", kind, filePath),
			Kind:             kind,
			Path:             filePath,
			ComponentID:      compID,
			ResourceType:     "ci_workflow",
			ResourceName:     wfName,
			Provider:         kind,
			TargetComponents: targets,
			RelationKind:     "ci_validates",
			Metadata:         meta,
			Anchor:           mkAnchor(),
		})

	case "sql_migration":
		for _, m := range sqlDDLRe.FindAllStringSubmatchIndex(src, 32) {
			objType := strings.ToLower(src[m[2]:m[3]])
			objName := strings.Trim(src[m[4]:m[5]], "\"")
			out = append(out, IaCLocation{
				ID:           fmt.Sprintf("sql:%s:%s.%s", filePath, objType, objName),
				Kind:         "sql_migration",
				Path:         filePath,
				ComponentID:  compID,
				ResourceType: "sql_" + objType,
				ResourceName: objName,
				Provider:     "sql",
				RelationKind: "infra_provisions",
				Line:         lineOfOffset(src, m[0]),
				Anchor:       mkAnchor(),
			})
		}
		if len(out) == 0 {
			out = append(out, IaCLocation{
				ID:           "sql:" + filePath,
				Kind:         "sql_migration",
				Path:         filePath,
				ComponentID:  compID,
				ResourceType: "sql_migration_file",
				ResourceName: path.Base(filePath),
				Provider:     "sql",
				RelationKind: "infra_provisions",
				Anchor:       mkAnchor(),
			})
		}

	case "edge_wrangler":
		name := nonEmptyStr(matchGroup1(wranglerNameRe, src), path.Base(filePath))
		targets := findReferencedComponents(filePath, src, compSet)
		if mainPath := matchGroup1(wranglerMainRe, src); mainPath != "" {
			resolved := path.Clean(path.Join(path.Dir(filePath), mainPath))
			if c := manifold.ComponentIDForPath(resolved); compSet[c] && c != compID {
				targets = appendUniqueStr(targets, c)
			}
		}
		out = append(out, IaCLocation{
			ID:               "wrangler:" + filePath,
			Kind:             "edge_wrangler",
			Path:             filePath,
			ComponentID:      compID,
			ResourceType:     "cloudflare_worker",
			ResourceName:     name,
			Provider:         "cloudflare",
			TargetComponents: targets,
			RelationKind:     "infra_provisions",
			Anchor:           mkAnchor(),
		})

	case "edge_vercel":
		targets := findReferencedComponents(filePath, src, compSet)
		var parsed map[string]any
		meta := map[string]string{}
		if json.Unmarshal([]byte(src), &parsed) == nil {
			if fw, ok := parsed["framework"].(string); ok && fw != "" {
				meta["framework"] = fw
			}
		}
		out = append(out, IaCLocation{
			ID:               "vercel:" + filePath,
			Kind:             "edge_vercel",
			Path:             filePath,
			ComponentID:      compID,
			ResourceType:     "vercel_config",
			ResourceName:     path.Base(filePath),
			Provider:         "vercel",
			TargetComponents: targets,
			RelationKind:     "infra_provisions",
			Metadata:         meta,
			Anchor:           mkAnchor(),
		})

	case "edge_fly":
		app := nonEmptyStr(matchGroup1(flyAppRe, src), path.Base(filePath))
		out = append(out, IaCLocation{
			ID:               "fly:" + filePath,
			Kind:             "edge_fly",
			Path:             filePath,
			ComponentID:      compID,
			ResourceType:     "fly_app",
			ResourceName:     app,
			Provider:         "fly",
			TargetComponents: findReferencedComponents(filePath, src, compSet),
			RelationKind:     "infra_provisions",
			Anchor:           mkAnchor(),
		})

	case "supabase":
		out = append(out, IaCLocation{
			ID:               "supabase:" + filePath,
			Kind:             "supabase",
			Path:             filePath,
			ComponentID:      compID,
			ResourceType:     "supabase_resource",
			ResourceName:     path.Base(filePath),
			Provider:         "supabase",
			TargetComponents: findReferencedComponents(filePath, src, compSet),
			RelationKind:     "infra_provisions",
			Anchor:           mkAnchor(),
		})

	case "manifest_probe":

		if k8sAPIVersionRe.MatchString(src) && k8sKindRe.MatchString(src) {
			docs := strings.Split(src, "\n---")
			for idx, doc := range docs {
				k := matchGroup1(k8sKindRe, doc)
				if k == "" {
					continue
				}
				name := nonEmptyStr(matchGroup1(k8sMetaNameRe, doc), fmt.Sprintf("%s-%d", strings.ToLower(k), idx))
				meta := map[string]string{}
				if av := matchGroup1(k8sAPIVersionRe, doc); av != "" {
					meta["api_version"] = av
				}
				if strings.EqualFold(k, "Secret") {

					meta["data_redacted"] = "true"
				}
				out = append(out, IaCLocation{
					ID:               fmt.Sprintf("k8s:%s:%s/%s", filePath, k, name),
					Kind:             "kubernetes",
					Path:             filePath,
					ComponentID:      compID,
					ResourceType:     k,
					ResourceName:     name,
					Provider:         "kubernetes",
					TargetComponents: findReferencedComponents(filePath, doc, compSet),
					RelationKind:     "infra_provisions",
					Metadata:         meta,
					Anchor:           mkAnchor(),
				})
			}
		} else if cfnHeaderRe.MatchString(src) || cfnResTypeRe.MatchString(src) {
			matches := cfnResTypeRe.FindAllStringSubmatchIndex(src, 32)
			for i, m := range matches {
				rt := src[m[2]:m[3]]
				out = append(out, IaCLocation{
					ID:           fmt.Sprintf("cfn:%s:%d:%s", filePath, i, rt),
					Kind:         "cloudformation",
					Path:         filePath,
					ComponentID:  compID,
					ResourceType: rt,
					ResourceName: fmt.Sprintf("%s#%d", path.Base(filePath), i+1),
					Provider:     "aws",
					RelationKind: "infra_provisions",
					Line:         lineOfOffset(src, m[0]),
					Anchor:       mkAnchor(),
				})
			}
		}
	}

	return out
}

func findReferencedComponents(fromPath, src string, compSet map[string]bool) []string {
	fromComp := manifold.ComponentIDForPath(fromPath)
	var out []string
	for _, m := range repoPathRefRe.FindAllStringSubmatch(src, 48) {
		cited := strings.TrimRight(m[1], "/.,:;)'\"")
		cand := manifold.ComponentIDForPath(cited)
		if !compSet[cand] && cited != "" {
			cand = manifold.ComponentIDForPath(cited + "/file")
		}
		if cand != "" && cand != fromComp && compSet[cand] {
			out = appendUniqueStr(out, cand)
		}
	}
	sort.Strings(out)
	return out
}

func appendUniqueStr(list []string, v string) []string {
	for _, item := range list {
		if item == v {
			return list
		}
	}
	return append(list, v)
}

func matchGroup1(re *regexp.Regexp, src string) string {
	m := re.FindStringSubmatch(src)
	if len(m) >= 2 {
		return strings.TrimSpace(m[1])
	}
	return ""
}

func nonEmptyStr(a, b string) string {
	if strings.TrimSpace(a) != "" {
		return strings.TrimSpace(a)
	}
	return b
}

func lineOfOffset(src string, offset int) int {
	if offset <= 0 {
		return 1
	}
	if offset > len(src) {
		offset = len(src)
	}
	return strings.Count(src[:offset], "\n") + 1
}

type cbomRule struct {
	id          string
	kind        string
	category    string
	algorithm   string
	tlsVersion  string
	severity    string
	quantumSafe *bool
	re          *regexp.Regexp
	title       string
}

func boolPtr(b bool) *bool { return &b }

var cbomRules = []cbomRule{

	{id: "md5", kind: "crypto_weakness", category: "hash", algorithm: "MD5", severity: "high", quantumSafe: boolPtr(false), re: regexp.MustCompile(`(?i)\b(?:crypto/md5|md5\.New|md5\.Sum|hashlib\.md5|MD5\s*\()`), title: "Deprecated MD5 hash usage"},
	{id: "sha1", kind: "crypto_weakness", category: "hash", algorithm: "SHA-1", severity: "medium", quantumSafe: boolPtr(false), re: regexp.MustCompile(`(?i)\b(?:crypto/sha1|sha1\.New|sha1\.Sum|hashlib\.sha1|SHA1WithRSA)`), title: "Legacy SHA-1 cryptographic usage"},
	{id: "rc4", kind: "crypto_weakness", category: "cipher", algorithm: "RC4", severity: "high", quantumSafe: boolPtr(false), re: regexp.MustCompile(`(?i)\b(?:crypto/rc4|rc4\.NewCipher|TLS_RSA_WITH_RC4)`), title: "Broken RC4 stream cipher usage"},
	{id: "des", kind: "crypto_weakness", category: "cipher", algorithm: "DES/3DES", severity: "high", quantumSafe: boolPtr(false), re: regexp.MustCompile(`(?i)\b(?:crypto/des|des\.NewCipher|des\.NewTripleDESCipher|3DES_EDE)`), title: "Deprecated DES/3DES cipher usage"},

	{id: "tls10", kind: "tls_policy", category: "tls", algorithm: "TLS-1.0", tlsVersion: "1.0", severity: "high", quantumSafe: boolPtr(false), re: regexp.MustCompile(`\b(?:VersionTLS10|TLSv1\.0|TLS_1_0)\b`), title: "Deprecated TLS 1.0 protocol configuration"},
	{id: "tls11", kind: "tls_policy", category: "tls", algorithm: "TLS-1.1", tlsVersion: "1.1", severity: "high", quantumSafe: boolPtr(false), re: regexp.MustCompile(`\b(?:VersionTLS11|TLSv1\.1|TLS_1_1)\b`), title: "Deprecated TLS 1.1 protocol configuration"},

	{id: "tls12", kind: "tls_policy", category: "tls", algorithm: "TLS-1.2", tlsVersion: "1.2", severity: "info", re: regexp.MustCompile(`\b(?:VersionTLS12|TLSv1\.2|TLS_1_2)\b`), title: "TLS 1.2 protocol configuration"},
	{id: "tls13", kind: "tls_policy", category: "tls", algorithm: "TLS-1.3", tlsVersion: "1.3", severity: "info", re: regexp.MustCompile(`\b(?:VersionTLS13|TLSv1\.3|TLS_1_3)\b`), title: "TLS 1.3 protocol configuration"},

	{id: "rsa", kind: "cbom_algorithm", category: "asymmetric", algorithm: "RSA", severity: "low", quantumSafe: boolPtr(false), re: regexp.MustCompile(`\b(?:crypto/rsa|rsa\.GenerateKey|rsa\.Sign|RSASSA|RSA_PSS|RSA_OAEP)\b`), title: "Classical RSA asymmetric cryptography"},
	{id: "ecdsa", kind: "cbom_algorithm", category: "asymmetric", algorithm: "ECDSA", severity: "low", quantumSafe: boolPtr(false), re: regexp.MustCompile(`\b(?:crypto/ecdsa|ecdsa\.GenerateKey|ecdsa\.Sign|ECDSAWithSHA|elliptic\.P256|elliptic\.P384)\b`), title: "Classical ECDSA asymmetric cryptography"},
	{id: "ed25519", kind: "cbom_algorithm", category: "asymmetric", algorithm: "Ed25519", severity: "info", quantumSafe: boolPtr(false), re: regexp.MustCompile(`\b(?:crypto/ed25519|ed25519\.GenerateKey|ed25519\.Sign|ed25519_dalek)\b`), title: "Ed25519 signature algorithm"},

	{id: "aes_gcm", kind: "cbom_algorithm", category: "symmetric", algorithm: "AES-GCM", severity: "info", quantumSafe: boolPtr(true), re: regexp.MustCompile(`\b(?:cipher\.NewGCM|AES-256-GCM|AES-128-GCM|aes_gcm)\b`), title: "AES-GCM authenticated encryption"},
	{id: "chacha20", kind: "cbom_algorithm", category: "symmetric", algorithm: "ChaCha20-Poly1305", severity: "info", quantumSafe: boolPtr(true), re: regexp.MustCompile(`(?i)\b(?:chacha20poly1305|ChaCha20-Poly1305)\b`), title: "ChaCha20-Poly1305 AEAD cipher"},
	{id: "sha256", kind: "cbom_algorithm", category: "hash", algorithm: "SHA-256", severity: "info", quantumSafe: boolPtr(true), re: regexp.MustCompile(`\b(?:crypto/sha256|sha256\.Sum256|sha256\.New|SHA-256)\b`), title: "SHA-256 cryptographic hash"},
	{id: "argon2", kind: "cbom_algorithm", category: "kdf", algorithm: "Argon2", severity: "info", quantumSafe: boolPtr(true), re: regexp.MustCompile(`(?i)\b(?:argon2\.IDKey|argon2id)\b`), title: "Argon2 key derivation"},

	{id: "mlkem", kind: "cbom_algorithm", category: "pqc_kem", algorithm: "ML-KEM", severity: "info", quantumSafe: boolPtr(true), re: regexp.MustCompile(`(?i)\b(?:crypto/mlkem|ML-KEM-768|ML-KEM-1024|X25519MLKEM768|Kyber768|Kyber1024)\b`), title: "Post-Quantum ML-KEM / Kyber key encapsulation"},
	{id: "mldsa", kind: "cbom_algorithm", category: "pqc_sig", algorithm: "ML-DSA", severity: "info", quantumSafe: boolPtr(true), re: regexp.MustCompile(`(?i)\b(?:ML-DSA-65|ML-DSA-87|Dilithium3|Dilithium5|SLH-DSA|SPHINCS)\b`), title: "Post-Quantum ML-DSA / SLH-DSA signature"},
}

func isCBOMCandidatePath(p string) bool {
	ext := strings.ToLower(path.Ext(p))
	switch ext {
	case ".go", ".rs", ".ts", ".tsx", ".js", ".mjs", ".py", ".tf", ".tofu", ".yaml", ".yml", ".toml", ".conf":
		return true
	default:
		return false
	}
}

func extractCBOMSignalsFromBlob(filePath, src string, baseAnchor Anchor) []TelemetrySignal {

	compID := manifold.ComponentIDForPath(filePath)
	a := baseAnchor
	a.ComponentID = compID
	a.Normalize(filePath)

	var out []TelemetrySignal
	for _, rule := range cbomRules {
		loc := rule.re.FindStringIndex(src)
		if loc == nil {
			continue
		}
		line := lineOfOffset(src, loc[0])
		out = append(out, TelemetrySignal{
			ID:          fmt.Sprintf("cbom:%s:%s:%d", rule.id, filePath, line),
			Kind:        rule.kind,
			Category:    rule.category,
			Severity:    rule.severity,
			Algorithm:   rule.algorithm,
			QuantumSafe: rule.quantumSafe,
			TLSVersion:  rule.tlsVersion,
			Path:        filePath,
			Line:        line,
			ComponentID: compID,
			Title:       rule.title,
			Summary:     fmt.Sprintf("%s detected in %s:%d", rule.algorithm, filePath, line),
			Anchor:      a,
		})
	}
	return out
}
