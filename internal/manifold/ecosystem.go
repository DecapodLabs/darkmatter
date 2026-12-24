package manifold

import (
	"context"
	"encoding/json"
	"fmt"
	"math"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/DecapodLabs/darkmatter/internal/snapshot"
)

const (
	CodebaseEcosystemSchemaVersion = "darkmatter.codebase_ecosystem.v1"
	maxEcosystemCacheEntries       = 32
	maxEcosystemConcurrency        = 4
)

type EcosystemRegionSilhouette struct {
	ID          string     `json:"id"`
	Label       string     `json:"label"`
	Layer       string     `json:"layer"`
	Centroid    [3]float64 `json:"centroid"`
	Radius      float64    `json:"radius"`
	ModuleCount int        `json:"module_count"`
	SourceBytes int64      `json:"source_bytes"`
}

type EcosystemRepoNode struct {
	RepoID              string                      `json:"repo_id"`
	Name                string                      `json:"name"`
	RepoScope           string                      `json:"repo_scope"`
	HeadSHA             string                      `json:"head_sha"`
	HeadShortSHA        string                      `json:"head_short_sha"`
	Branch              string                      `json:"branch"`
	ModuleCount         int                         `json:"module_count"`
	EdgeCount           int                         `json:"edge_count"`
	FileCount           int                         `json:"file_count"`
	TotalBytes          int64                       `json:"total_bytes"`
	GovernedCommitCount int                         `json:"governed_commit_count"`
	GovernancePosture   string                      `json:"governance_posture"`
	Languages           []string                    `json:"languages"`
	RegionSilhouettes   []EcosystemRegionSilhouette `json:"region_silhouettes"`
	CoverageNote        string                      `json:"coverage_note"`
}

type EcosystemCrossRepoEdge struct {
	EdgeID       string `json:"edge_id"`
	FromRepoID   string `json:"from_repo_id"`
	ToRepoID     string `json:"to_repo_id"`
	Basis        string `json:"basis"`
	ManifestPath string `json:"manifest_path"`
	PackageName  string `json:"package_name"`
	EvidenceRef  string `json:"evidence_ref"`
}

type CodebaseEcosystemResponse struct {
	SchemaVersion  string                    `json:"schema_version"`
	GeneratedAt    string                    `json:"generated_at"`
	ReadOnly       bool                      `json:"read_only"`
	Repositories   []EcosystemRepoNode       `json:"repositories"`
	CrossRepoEdges []EcosystemCrossRepoEdge  `json:"cross_repo_edges"`
	Disclosure     string                    `json:"disclosure"`
	ComputeMs      float64                   `json:"compute_ms"`
	Discovery      *snapshot.DiscoveryReport `json:"discovery,omitempty"`
}

type EcosystemRepoInput struct {
	RepoID            string
	Name              string
	RepoRoot          string
	GovernancePosture string
}

type ecosystemManifestInfo struct {
	goModule      string
	goRequires    []manifestDepRef
	cargoPackage  string
	cargoDepRefs  []manifestDepRef
}

type manifestDepRef struct {
	name         string
	manifestPath string
	line         int
}

type ecosystemCacheEntry struct {
	node     EcosystemRepoNode
	manifest ecosystemManifestInfo
	usedAt   time.Time
}

var (
	ecosystemCacheMu sync.Mutex
	ecosystemCache   = map[string]ecosystemCacheEntry{}
)

func getCachedEcosystemEntry(key string) (ecosystemCacheEntry, bool) {
	ecosystemCacheMu.Lock()
	defer ecosystemCacheMu.Unlock()
	ent, ok := ecosystemCache[key]
	if ok {
		ent.usedAt = time.Now()
		ecosystemCache[key] = ent
	}
	return ent, ok
}

func putCachedEcosystemEntry(key string, ent ecosystemCacheEntry) {
	ecosystemCacheMu.Lock()
	defer ecosystemCacheMu.Unlock()
	ent.usedAt = time.Now()
	ecosystemCache[key] = ent
	if len(ecosystemCache) <= maxEcosystemCacheEntries {
		return
	}
	var oldestKey string
	var oldestAt time.Time
	for k, v := range ecosystemCache {
		if oldestKey == "" || v.usedAt.Before(oldestAt) {
			oldestKey = k
			oldestAt = v.usedAt
		}
	}
	if oldestKey != "" {
		delete(ecosystemCache, oldestKey)
	}
}

func BuildCodebaseEcosystem(ctx context.Context, targets []EcosystemRepoInput) (CodebaseEcosystemResponse, error) {
	t0 := time.Now()
	if len(targets) == 0 {
		return CodebaseEcosystemResponse{
			SchemaVersion:  CodebaseEcosystemSchemaVersion,
			GeneratedAt:    time.Now().UTC().Format(time.RFC3339),
			ReadOnly:       true,
			Repositories:   []EcosystemRepoNode{},
			CrossRepoEdges: []EcosystemCrossRepoEdge{},
			Disclosure:     "No local repositories discovered.",
			ComputeMs:      float64(time.Since(t0).Microseconds()) / 1000.0,
		}, nil
	}

	limit := len(targets)
	if limit > 16 {
		limit = 16
	}
	bounded := targets[:limit]

	type repoResult struct {
		ok       bool
		node     EcosystemRepoNode
		manifest ecosystemManifestInfo
	}
	results := make([]repoResult, len(bounded))
	sem := make(chan struct{}, maxEcosystemConcurrency)
	var wg sync.WaitGroup

	for i, target := range bounded {
		if ctx.Err() != nil {
			break
		}
		sem <- struct{}{}
		wg.Add(1)
		go func(idx int, tgt EcosystemRepoInput) {
			defer wg.Done()
			defer func() { <-sem }()
			node, man, ok := summarizeEcosystemRepo(ctx, tgt)
			if ok {
				results[idx] = repoResult{ok: true, node: node, manifest: man}
			}
		}(i, target)
	}
	wg.Wait()

	repos := make([]EcosystemRepoNode, 0, len(bounded))
	manifestsByRepo := make(map[string]ecosystemManifestInfo, len(bounded))
	for _, r := range results {
		if !r.ok {
			continue
		}
		repos = append(repos, r.node)
		manifestsByRepo[r.node.RepoID] = r.manifest
	}

	sort.Slice(repos, func(i, j int) bool {
		if repos[i].Name != repos[j].Name {
			return strings.ToLower(repos[i].Name) < strings.ToLower(repos[j].Name)
		}
		return repos[i].RepoID < repos[j].RepoID
	})

	crossEdges := detectVerifiedCrossRepoEdges(repos, manifestsByRepo)

	disclosure := fmt.Sprintf(
		"Bounded HEAD structural summary across %d discovered local repositories. Cross-repository references are recorded only from committed Cargo.toml or go.mod manifests; independent repositories remain cleanly separated.",
		len(repos),
	)
	if len(crossEdges) == 0 {
		disclosure = fmt.Sprintf(
			"Bounded HEAD structural summary across %d discovered local repositories. Zero observed manifest dependencies between these repositories; each repository sits independently in negative space.",
			len(repos),
		)
	}

	return CodebaseEcosystemResponse{
		SchemaVersion:  CodebaseEcosystemSchemaVersion,
		GeneratedAt:    time.Now().UTC().Format(time.RFC3339),
		ReadOnly:       true,
		Repositories:   repos,
		CrossRepoEdges: crossEdges,
		Disclosure:     disclosure,
		ComputeMs:      float64(time.Since(t0).Microseconds()) / 1000.0,
	}, nil
}

func summarizeEcosystemRepo(ctx context.Context, tgt EcosystemRepoInput) (EcosystemRepoNode, ecosystemManifestInfo, bool) {
	if strings.TrimSpace(tgt.RepoRoot) == "" {
		return EcosystemRepoNode{}, ecosystemManifestInfo{}, false
	}
	gr := newGitRunner(tgt.RepoRoot)
	headOut, err := gr.run(ctx, "rev-parse", "--verify", "HEAD^{commit}")
	if err != nil {
		return EcosystemRepoNode{}, ecosystemManifestInfo{}, false
	}
	headSHA := strings.TrimSpace(string(headOut))
	if headSHA == "" {
		return EcosystemRepoNode{}, ecosystemManifestInfo{}, false
	}
	cacheKey := tgt.RepoRoot + "|" + headSHA + "|" + tgt.RepoID
	if cached, ok := getCachedEcosystemEntry(cacheKey); ok {
		node := cached.node
		if tgt.GovernancePosture != "" {
			node.GovernancePosture = tgt.GovernancePosture
		}
		if tgt.Name != "" {
			node.Name = tgt.Name
		}
		return node, cached.manifest, true
	}

	mesh, err := BuildCodebaseMesh(ctx, CodebaseMeshOptions{
		RepoRoot:      tgt.RepoRoot,
		Rev:           "HEAD",
		PinnedHeadSHA: headSHA,
	})
	if err != nil {
		return EcosystemRepoNode{}, ecosystemManifestInfo{}, false
	}

	var totalFiles int
	var totalBytes int64
	langSet := map[string]bool{}
	for _, c := range mesh.Components {
		totalFiles += c.FileCount
		totalBytes += c.SourceBytes
		if c.Language != "" && c.Language != "other" {
			langSet[c.Language] = true
		}
	}
	langs := sortedKeys(langSet)
	if langs == nil {
		langs = []string{}
	}

	name := strings.TrimSpace(tgt.Name)
	if name == "" {
		name = filepath.Base(tgt.RepoRoot)
	}
	posture := strings.TrimSpace(tgt.GovernancePosture)
	if posture == "" {
		posture = "observed"
	}

	silhouettes := buildRegionSilhouettes(mesh.Components)
	node := EcosystemRepoNode{
		RepoID:              tgt.RepoID,
		Name:                name,
		RepoScope:           mesh.RepoScope,
		HeadSHA:             mesh.Revision.SHA,
		HeadShortSHA:        mesh.Revision.ShortSHA,
		Branch:              mesh.DefaultBranch,
		ModuleCount:         len(mesh.Components),
		EdgeCount:           len(mesh.Edges),
		FileCount:           totalFiles,
		TotalBytes:          totalBytes,
		GovernedCommitCount: mesh.Anchor.GovernedCommitCount,
		GovernancePosture:   posture,
		Languages:           langs,
		RegionSilhouettes:   silhouettes,
		CoverageNote:        mesh.Coverage.Disclosure,
	}

	manifest := readCommittedRepoManifests(ctx, gr, headSHA)
	putCachedEcosystemEntry(cacheKey, ecosystemCacheEntry{node: node, manifest: manifest})
	return node, manifest, true
}

func buildRegionSilhouettes(components []CodebaseComponentNode) []EcosystemRegionSilhouette {
	if len(components) == 0 {
		return []EcosystemRegionSilhouette{
			{
				ID:          "root",
				Label:       "root",
				Layer:       "domain",
				Centroid:    [3]float64{0, 0, 0},
				Radius:      0.42,
				ModuleCount: 0,
				SourceBytes: 0,
			},
		}
	}
	type bucket struct {
		id         string
		label      string
		layerCount map[string]int
		modules    int
		bytes      int64
	}
	groups := map[string]*bucket{}
	for _, c := range components {
		key := regionPrefixForComponent(c.ID)
		b := groups[key]
		if b == nil {
			b = &bucket{id: key, label: key, layerCount: map[string]int{}}
			groups[key] = b
		}
		b.modules++
		b.bytes += c.SourceBytes
		layer := c.Layer
		if layer == "" {
			layer = "domain"
		}
		b.layerCount[layer]++
	}

	list := make([]*bucket, 0, len(groups))
	for _, b := range groups {
		list = append(list, b)
	}
	sort.Slice(list, func(i, j int) bool {
		if list[i].modules != list[j].modules {
			return list[i].modules > list[j].modules
		}
		if list[i].bytes != list[j].bytes {
			return list[i].bytes > list[j].bytes
		}
		return list[i].id < list[j].id
	})
	if len(list) > 7 {
		list = list[:7]
	}

	var maxBytes int64 = 1
	for _, b := range list {
		if b.bytes > maxBytes {
			maxBytes = b.bytes
		}
	}

	out := make([]EcosystemRegionSilhouette, 0, len(list))
	goldenAngle := math.Pi * (3.0 - math.Sqrt(5.0))
	for i, b := range list {
		dominantLayer := "domain"
		bestCount := -1
		for _, lk := range sortedKeysInt(b.layerCount) {
			if b.layerCount[lk] > bestCount {
				bestCount = b.layerCount[lk]
				dominantLayer = lk
			}
		}
		byteRatio := math.Log1p(float64(b.bytes)) / math.Log1p(float64(maxBytes))
		rad := 0.24 + 0.26*byteRatio + math.Min(0.14, float64(b.modules)*0.015)

		var cx, cy, cz float64
		if i == 0 && len(list) > 2 {

			cx, cy, cz = 0.0, 0.06, 0.0
		} else {
			ang := float64(i)*goldenAngle + 0.42
			orbitR := 0.56 + 0.22*math.Sqrt(float64(i))
			yBias := 0.0
			switch dominantLayer {
			case "governance", "data":
				yBias = -0.22
			case "surface", "verification":
				yBias = 0.24
			default:
				yBias = math.Sin(ang*1.7) * 0.16
			}
			cx = math.Cos(ang) * orbitR
			cy = yBias
			cz = math.Sin(ang) * orbitR
		}
		out = append(out, EcosystemRegionSilhouette{
			ID:          b.id,
			Label:       b.label,
			Layer:       dominantLayer,
			Centroid:    [3]float64{round3(cx), round3(cy), round3(cz)},
			Radius:      round3(rad),
			ModuleCount: b.modules,
			SourceBytes: b.bytes,
		})
	}
	return out
}

func regionPrefixForComponent(compID string) string {
	parts := strings.Split(strings.Trim(compID, "/"), "/")
	if len(parts) == 0 || parts[0] == "" {
		return "root"
	}
	if (parts[0] == "src" || parts[0] == "internal" || parts[0] == "crates" || parts[0] == "pkg" || parts[0] == "cmd") && len(parts) >= 2 {
		return parts[0] + "/" + parts[1]
	}
	return parts[0]
}

func sortedKeysInt(m map[string]int) []string {
	ks := make([]string, 0, len(m))
	for k := range m {
		ks = append(ks, k)
	}
	sort.Strings(ks)
	return ks
}

func round3(v float64) float64 {
	return math.Round(v*1000) / 1000
}

var (
	reGoModuleLine = regexp.MustCompile(`^\s*module\s+([^\s]+)`)
	reGoReqSingle  = regexp.MustCompile(`^\s*require\s+([^\s(]+)\s+([^\s]+)`)
	reGoReqBlock   = regexp.MustCompile(`^\s*([^\s/]+/[^\s]+)\s+v[^\s]+`)
	reCargoName    = regexp.MustCompile(`^\s*name\s*=\s*"([^"]+)"`)
	reCargoDep     = regexp.MustCompile(`^\s*([A-Za-z0-9_-]+)\s*=`)
)

func readCommittedRepoManifests(ctx context.Context, gr *gitRunner, headSHA string) ecosystemManifestInfo {
	var info ecosystemManifestInfo
	blobs, err := gr.batchReadObjects(ctx, []string{
		headSHA + ":go.mod",
		headSHA + ":Cargo.toml",
	})
	if err != nil {
		return info
	}
	if raw := blobs[headSHA+":go.mod"]; len(raw) > 0 {
		parseGoModManifest(string(raw), &info)
	}
	if raw := blobs[headSHA+":Cargo.toml"]; len(raw) > 0 {
		parseCargoTomlManifest(string(raw), &info)
	}
	return info
}

func parseGoModManifest(text string, info *ecosystemManifestInfo) {
	inReqBlock := false
	lines := strings.Split(text, "\n")
	for idx, raw := range lines {
		line := strings.TrimSpace(strings.Split(raw, "//")[0])
		if line == "" {
			continue
		}
		if info.goModule == "" {
			if m := reGoModuleLine.FindStringSubmatch(line); len(m) == 2 {
				info.goModule = strings.TrimSpace(m[1])
				continue
			}
		}
		if strings.HasPrefix(line, "require (") || line == "require(" {
			inReqBlock = true
			continue
		}
		if inReqBlock {
			if line == ")" {
				inReqBlock = false
				continue
			}
			if m := reGoReqBlock.FindStringSubmatch(line); len(m) == 2 {
				info.goRequires = append(info.goRequires, manifestDepRef{
					name:         strings.TrimSpace(m[1]),
					manifestPath: "go.mod",
					line:         idx + 1,
				})
			}
			continue
		}
		if m := reGoReqSingle.FindStringSubmatch(line); len(m) >= 2 {
			info.goRequires = append(info.goRequires, manifestDepRef{
				name:         strings.TrimSpace(m[1]),
				manifestPath: "go.mod",
				line:         idx + 1,
			})
		}
	}
}

func parseCargoTomlManifest(text string, info *ecosystemManifestInfo) {
	section := ""
	lines := strings.Split(text, "\n")
	for idx, raw := range lines {
		line := strings.TrimSpace(strings.Split(raw, "#")[0])
		if line == "" {
			continue
		}
		if strings.HasPrefix(line, "[") && strings.HasSuffix(line, "]") {
			section = strings.ToLower(strings.TrimSpace(line[1 : len(line)-1]))
			continue
		}
		if section == "package" && info.cargoPackage == "" {
			if m := reCargoName.FindStringSubmatch(line); len(m) == 2 {
				info.cargoPackage = strings.TrimSpace(m[1])
			}
			continue
		}
		if section == "dependencies" || section == "workspace.dependencies" || section == "dev-dependencies" || section == "build-dependencies" {
			if m := reCargoDep.FindStringSubmatch(line); len(m) == 2 {
				depName := strings.TrimSpace(m[1])
				if depName != "" {
					info.cargoDepRefs = append(info.cargoDepRefs, manifestDepRef{
						name:         depName,
						manifestPath: "Cargo.toml",
						line:         idx + 1,
					})
				}
			}
		}
	}
}

func detectVerifiedCrossRepoEdges(repos []EcosystemRepoNode, manifests map[string]ecosystemManifestInfo) []EcosystemCrossRepoEdge {
	goModToRepo := map[string]string{}
	cargoPkgToRepo := map[string]string{}
	for _, r := range repos {
		m := manifests[r.RepoID]
		if m.goModule != "" {
			goModToRepo[strings.ToLower(m.goModule)] = r.RepoID
		}
		if m.cargoPackage != "" {
			cargoPkgToRepo[strings.ToLower(m.cargoPackage)] = r.RepoID
		}
	}

	seen := map[string]bool{}
	edges := []EcosystemCrossRepoEdge{}
	for _, r := range repos {
		m := manifests[r.RepoID]
		for _, req := range m.goRequires {
			targetID, ok := goModToRepo[strings.ToLower(req.name)]
			if !ok || targetID == r.RepoID {
				continue
			}
			eid := fmt.Sprintf("eco:%s->%s:go_mod:%s", r.RepoID, targetID, req.name)
			if seen[eid] {
				continue
			}
			seen[eid] = true
			edges = append(edges, EcosystemCrossRepoEdge{
				EdgeID:       eid,
				FromRepoID:   r.RepoID,
				ToRepoID:     targetID,
				Basis:        "verified_go_mod_require",
				ManifestPath: req.manifestPath,
				PackageName:  req.name,
				EvidenceRef:  fmt.Sprintf("%s:%d", req.manifestPath, req.line),
			})
		}
		for _, dep := range m.cargoDepRefs {
			targetID, ok := cargoPkgToRepo[strings.ToLower(dep.name)]
			if !ok || targetID == r.RepoID {
				continue
			}
			eid := fmt.Sprintf("eco:%s->%s:cargo_toml:%s", r.RepoID, targetID, dep.name)
			if seen[eid] {
				continue
			}
			seen[eid] = true
			edges = append(edges, EcosystemCrossRepoEdge{
				EdgeID:       eid,
				FromRepoID:   r.RepoID,
				ToRepoID:     targetID,
				Basis:        "verified_cargo_toml_dep",
				ManifestPath: dep.manifestPath,
				PackageName:  dep.name,
				EvidenceRef:  fmt.Sprintf("%s:%d", dep.manifestPath, dep.line),
			})
		}
	}
	sort.Slice(edges, func(i, j int) bool { return edges[i].EdgeID < edges[j].EdgeID })
	return edges
}

func extractRevisionBoundGovernanceExtras(govRaw []byte) (linkedTasks []string, linkedSpecs []string, govComponents []string) {
	if len(govRaw) == 0 {
		return nil, nil, nil
	}
	var doc map[string]any
	if err := json.Unmarshal(govRaw, &doc); err != nil {
		return nil, nil, nil
	}
	taskSet := map[string]bool{}
	specSet := map[string]bool{}
	compSet := map[string]bool{}
	addTask := func(s string) {
		s = strings.TrimSpace(s)
		if s != "" && !taskSet[s] && len(taskSet) < 12 {
			taskSet[s] = true
		}
	}
	addPath := func(p string) {
		p = strings.TrimSpace(p)
		if p == "" {
			return
		}
		if strings.HasPrefix(p, ".decapod/managed/specs/") {
			specSet[p] = true
			return
		}
		if !strings.HasPrefix(p, ".decapod/") {
			compSet[ComponentIDForPath(p)] = true
		}
	}

	if tid := strVal(doc["task_id"]); tid != "" {
		addTask(tid)
	}
	if sections, ok := doc["sections"].(map[string]any); ok {
		if plan, ok := sections["plan"].(map[string]any); ok {
			addTask(strVal(plan["task_id"]))
			for _, t := range toStringSlice(plan["linked_tasks"]) {
				addTask(t)
			}
			for _, p := range toStringSlice(plan["scope"]) {
				addPath(p)
			}
		}
		if traj, ok := sections["trajectory"].(map[string]any); ok {
			addTask(strVal(traj["task_id"]))
			for _, p := range toStringSlice(traj["modified_files"]) {
				addPath(p)
			}
			for _, p := range toStringSlice(traj["inspected_files"]) {
				addPath(p)
			}
		}
	}
	if trajs, ok := doc["trajectories"].(map[string]any); ok {
		for _, v := range trajs {
			if tm, ok := v.(map[string]any); ok {
				addTask(strVal(tm["task_id"]))
				for _, p := range toStringSlice(tm["modified_files"]) {
					addPath(p)
				}
			}
		}
	}
	return sortedKeys(taskSet), sortedKeys(specSet), sortedKeys(compSet)
}
