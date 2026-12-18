package manifold

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"math"
	"path"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"sync"
	"time"
)

const (
	CrossRepoFusionSchemaVersion = "darkmatter.cross_repo_fusion.v1"
	CrossRepoNonAtomicDisclosure = "Non-atomic cross-repository fusion: each repository is observed independently at its own accepted commit watermark (atomic_global_snapshot=false). Cross-repository edges require committed manifest or verified non-test/non-spec/non-scanner DDL/RPC provenance."
	maxFusionRepos               = 16
	maxFusionConcurrency         = 4
	maxFusionSourceFilesPerRepo  = 400
	maxFusionBlobBytes           = 256 * 1024
)

type RepoPackageIdentity struct {
	Ecosystem    string `json:"ecosystem"`
	Name         string `json:"name"`
	Version      string `json:"version,omitempty"`
	ManifestPath string `json:"manifest_path"`
	Line         int    `json:"line"`
}

type RepoWatermark struct {
	RepoID          string                `json:"repo_id"`
	Name            string                `json:"name"`
	Branch          string                `json:"branch"`
	HeadSHA         string                `json:"head_sha"`
	HeadShortSHA    string                `json:"head_short_sha"`
	TreeSHA         string                `json:"tree_sha"`
	CommitTimestamp string                `json:"commit_timestamp"`
	ManifestSHA256  string                `json:"manifest_sha256"`
	Status          string                `json:"status"`
	Packages        []RepoPackageIdentity `json:"packages,omitempty"`
	FailureReason   string                `json:"failure_reason,omitempty"`
}

type FusionProvenanceRef struct {
	RepoID  string `json:"repo_id"`
	HeadSHA string `json:"head_sha"`
	File    string `json:"file"`
	Line    int    `json:"line"`
	Snippet string `json:"snippet,omitempty"`
}

type FusionEdge struct {
	EdgeID             string              `json:"edge_id"`
	FromRepoID         string              `json:"from_repo_id"`
	ToRepoID           string              `json:"to_repo_id"`
	Kind               string              `json:"kind"`
	ContractName       string              `json:"contract_name"`
	DeclaredConstraint string              `json:"declared_constraint,omitempty"`
	LockedVersion      string              `json:"locked_version,omitempty"`
	TargetHeadVersion  string              `json:"target_head_version,omitempty"`
	VersionDrift       bool                `json:"version_drift"`
	DriftSummary       string              `json:"drift_summary,omitempty"`
	ConsumerProvenance FusionProvenanceRef `json:"consumer_provenance"`
	ProviderProvenance FusionProvenanceRef `json:"provider_provenance"`
	LockfileProvenance *FusionProvenanceRef `json:"lockfile_provenance,omitempty"`
}

type CrossRepoFusionResponse struct {
	SchemaVersion        string          `json:"schema_version"`
	GeneratedAt          string          `json:"generated_at"`
	ReadOnly             bool            `json:"read_only"`
	AtomicGlobalSnapshot bool            `json:"atomic_global_snapshot"`
	Watermarks           []RepoWatermark `json:"watermarks"`
	Edges                []FusionEdge    `json:"edges"`
	DriftCount           int             `json:"drift_count"`
	ExcludedPatterns     []string        `json:"excluded_patterns"`
	Disclosure           string          `json:"disclosure"`
	ComputeMs            float64         `json:"compute_ms"`
}

type FusionRepoInput struct {
	RepoID   string
	Name     string
	RepoRoot string
}

var (
	reFusionCargoSection   = regexp.MustCompile(`^\s*\[([^\]]+)\]\s*$`)
	reFusionCargoName      = regexp.MustCompile(`^\s*name\s*=\s*"([^"]+)"`)
	reFusionCargoVersion   = regexp.MustCompile(`^\s*version\s*=\s*"([^"]+)"`)
	reFusionCargoDepLine   = regexp.MustCompile(`^\s*([A-Za-z0-9_-]+)\s*=\s*(.+)$`)
	reFusionCargoInlineVer = regexp.MustCompile(`version\s*=\s*"([^"]+)"`)
	reFusionCargoInlinePkg = regexp.MustCompile(`package\s*=\s*"([^"]+)"`)
	reFusionGoReqWithVer   = regexp.MustCompile(`^\s*(?:require\s+)?([^\s/]+/[^\s]+)\s+(v[^\s]+)`)
	reFusionSQLFuncDef     = regexp.MustCompile(`(?i)\bcreate\s+(?:or\s+replace\s+)?function\s+(?:[a-zA-Z0-9_]+\.)?([a-zA-Z0-9_]+_v[0-9]+)\s*\(`)
	reFusionRPCCall        = regexp.MustCompile(`(?i)(?:\.rpc\s*\(\s*["']|\/rpc\/|(?:select|call)\s+(?:[a-zA-Z0-9_]+\.)?)([a-zA-Z0-9_]+_v[0-9]+)`)
)

var fusionExcludedPatterns = []string{
	".decapod/managed/specs/*",
	".decapod/*",
	"docs/*",
	"*.md",
	"*_test.*",
	"*.test.*",
	"*.spec.*",
	"tests/*",
	"internal/manifold/assembly.go",
	"internal/manifold/fusion.go",
	"internal/manifold/ecosystem.go",
}

func IsFusionExcludedSourcePath(relPath string) bool {
	p := strings.ToLower(strings.TrimPrefix(filepath.ToSlash(strings.TrimSpace(relPath)), "./"))
	if p == "" {
		return true
	}
	if strings.HasPrefix(p, ".decapod/") || strings.Contains(p, "/.decapod/") {
		return true
	}
	if strings.HasPrefix(p, "docs/") || strings.HasSuffix(p, ".md") {
		return true
	}
	if strings.HasPrefix(p, "tests/") || strings.HasPrefix(p, "test/") ||
		strings.Contains(p, "/tests/") || strings.Contains(p, "/__tests__/") ||
		strings.Contains(p, "/testdata/") || strings.Contains(p, "/fixtures/") {
		return true
	}
	base := path.Base(p)
	if strings.Contains(base, "_test.") || strings.Contains(base, ".test.") || strings.Contains(base, ".spec.") {
		return true
	}

	if p == "internal/manifold/assembly.go" ||
		p == "internal/manifold/fusion.go" ||
		p == "internal/manifold/ecosystem.go" ||
		strings.HasSuffix(base, "_scanner.go") ||
		strings.HasSuffix(base, "_scanner.rs") {
		return true
	}
	return false
}

type fusionDepDeclaration struct {
	ecosystem    string
	packageName  string
	constraint   string
	manifestPath string
	line         int
	snippet      string
}

type fusionLockEntry struct {
	version string
	file    string
	line    int
}

type fusionRPCRef struct {
	name    string
	file    string
	line    int
	snippet string
}

type fusionRepoDetail struct {
	watermark    RepoWatermark
	deps         []fusionDepDeclaration
	cargoLocked  map[string]fusionLockEntry
	goSumLocked  map[string]fusionLockEntry
	rpcProvided  map[string]fusionRPCRef
	rpcConsumed  map[string]fusionRPCRef
}

func BuildCrossRepoFusion(ctx context.Context, targets []FusionRepoInput) (CrossRepoFusionResponse, error) {
	t0 := time.Now()
	if len(targets) == 0 {
		return CrossRepoFusionResponse{
			SchemaVersion:        CrossRepoFusionSchemaVersion,
			GeneratedAt:          time.Now().UTC().Format(time.RFC3339),
			ReadOnly:             true,
			AtomicGlobalSnapshot: false,
			Watermarks:           []RepoWatermark{},
			Edges:                []FusionEdge{},
			DriftCount:           0,
			ExcludedPatterns:     append([]string(nil), fusionExcludedPatterns...),
			Disclosure:           CrossRepoNonAtomicDisclosure,
			ComputeMs:            math.Round(float64(time.Since(t0).Microseconds())/10.0) / 100.0,
		}, nil
	}

	dedup := make([]FusionRepoInput, 0, len(targets))
	seenRoot := make(map[string]bool, len(targets))
	for _, tgt := range targets {
		root := strings.TrimSpace(tgt.RepoRoot)
		if root == "" || seenRoot[root] {
			continue
		}
		seenRoot[root] = true
		dedup = append(dedup, tgt)
		if len(dedup) >= maxFusionRepos {
			break
		}
	}

	details := make([]fusionRepoDetail, len(dedup))
	sem := make(chan struct{}, maxFusionConcurrency)
	var wg sync.WaitGroup
	for i, tgt := range dedup {
		if ctx.Err() != nil {
			break
		}
		sem <- struct{}{}
		wg.Add(1)
		go func(idx int, input FusionRepoInput) {
			defer wg.Done()
			defer func() { <-sem }()
			details[idx] = inspectRepoForFusion(ctx, input)
		}(i, tgt)
	}
	wg.Wait()

	sort.Slice(details, func(i, j int) bool {
		if details[i].watermark.RepoID != details[j].watermark.RepoID {
			return details[i].watermark.RepoID < details[j].watermark.RepoID
		}
		return details[i].watermark.Name < details[j].watermark.Name
	})

	watermarks := make([]RepoWatermark, 0, len(details))
	cargoProvider := make(map[string]struct {
		repo fusionRepoDetail
		pkg  RepoPackageIdentity
	})
	goProvider := make(map[string]struct {
		repo fusionRepoDetail
		pkg  RepoPackageIdentity
	})
	npmProvider := make(map[string]struct {
		repo fusionRepoDetail
		pkg  RepoPackageIdentity
	})
	rpcProvider := make(map[string]struct {
		repo fusionRepoDetail
		ref  fusionRPCRef
	})

	for _, d := range details {
		watermarks = append(watermarks, d.watermark)
		if d.watermark.Status != "observed" {
			continue
		}
		for _, pkg := range d.watermark.Packages {
			key := strings.ToLower(strings.TrimSpace(pkg.Name))
			switch pkg.Ecosystem {
			case "cargo":
				if _, exists := cargoProvider[key]; !exists {
					cargoProvider[key] = struct {
						repo fusionRepoDetail
						pkg  RepoPackageIdentity
					}{repo: d, pkg: pkg}
				}
			case "go":
				if _, exists := goProvider[key]; !exists {
					goProvider[key] = struct {
						repo fusionRepoDetail
						pkg  RepoPackageIdentity
					}{repo: d, pkg: pkg}
				}
			case "npm":
				if _, exists := npmProvider[key]; !exists {
					npmProvider[key] = struct {
						repo fusionRepoDetail
						pkg  RepoPackageIdentity
					}{repo: d, pkg: pkg}
				}
			}
		}
		for rpcName, ref := range d.rpcProvided {
			if _, exists := rpcProvider[rpcName]; !exists {
				rpcProvider[rpcName] = struct {
					repo fusionRepoDetail
					ref  fusionRPCRef
				}{repo: d, ref: ref}
			}
		}
	}

	edges := make([]FusionEdge, 0)
	seenEdge := make(map[string]bool)
	driftCount := 0

	for _, consumer := range details {
		if consumer.watermark.Status != "observed" {
			continue
		}

		for _, dep := range consumer.deps {
			key := strings.ToLower(strings.TrimSpace(dep.packageName))
			switch dep.ecosystem {
			case "cargo":
				prov, ok := cargoProvider[key]
				if !ok || prov.repo.watermark.RepoID == consumer.watermark.RepoID {
					continue
				}
				edgeID := fmt.Sprintf("cargo:%s->%s:%s", consumer.watermark.RepoID, prov.repo.watermark.RepoID, dep.packageName)
				if seenEdge[edgeID] {
					continue
				}
				seenEdge[edgeID] = true
				var lockedVer string
				var lockProv *FusionProvenanceRef
				if le, hasLock := consumer.cargoLocked[key]; hasLock {
					lockedVer = le.version
					lockProv = &FusionProvenanceRef{
						RepoID:  consumer.watermark.RepoID,
						HeadSHA: consumer.watermark.HeadSHA,
						File:    le.file,
						Line:    le.line,
					}
				}
				drift, driftSummary := evaluateVersionDrift(dep.packageName, dep.constraint, lockedVer, prov.pkg.Version)
				if drift {
					driftCount++
				}
				edges = append(edges, FusionEdge{
					EdgeID:             edgeID,
					FromRepoID:         consumer.watermark.RepoID,
					ToRepoID:           prov.repo.watermark.RepoID,
					Kind:               "cargo_manifest",
					ContractName:       dep.packageName,
					DeclaredConstraint: dep.constraint,
					LockedVersion:      lockedVer,
					TargetHeadVersion:  prov.pkg.Version,
					VersionDrift:       drift,
					DriftSummary:       driftSummary,
					ConsumerProvenance: FusionProvenanceRef{
						RepoID:  consumer.watermark.RepoID,
						HeadSHA: consumer.watermark.HeadSHA,
						File:    dep.manifestPath,
						Line:    dep.line,
						Snippet: dep.snippet,
					},
					ProviderProvenance: FusionProvenanceRef{
						RepoID:  prov.repo.watermark.RepoID,
						HeadSHA: prov.repo.watermark.HeadSHA,
						File:    prov.pkg.ManifestPath,
						Line:    prov.pkg.Line,
						Snippet: fmt.Sprintf("%s = %q", prov.pkg.Name, prov.pkg.Version),
					},
					LockfileProvenance: lockProv,
				})

			case "go":
				prov, ok := goProvider[key]
				if !ok || prov.repo.watermark.RepoID == consumer.watermark.RepoID {
					continue
				}
				edgeID := fmt.Sprintf("go:%s->%s:%s", consumer.watermark.RepoID, prov.repo.watermark.RepoID, dep.packageName)
				if seenEdge[edgeID] {
					continue
				}
				seenEdge[edgeID] = true
				var lockedVer string
				var lockProv *FusionProvenanceRef
				if le, hasLock := consumer.goSumLocked[key]; hasLock {
					lockedVer = le.version
					lockProv = &FusionProvenanceRef{
						RepoID:  consumer.watermark.RepoID,
						HeadSHA: consumer.watermark.HeadSHA,
						File:    le.file,
						Line:    le.line,
					}
				}
				drift, driftSummary := evaluateVersionDrift(dep.packageName, dep.constraint, lockedVer, prov.pkg.Version)
				if drift {
					driftCount++
				}
				edges = append(edges, FusionEdge{
					EdgeID:             edgeID,
					FromRepoID:         consumer.watermark.RepoID,
					ToRepoID:           prov.repo.watermark.RepoID,
					Kind:               "go_module",
					ContractName:       dep.packageName,
					DeclaredConstraint: dep.constraint,
					LockedVersion:      lockedVer,
					TargetHeadVersion:  prov.pkg.Version,
					VersionDrift:       drift,
					DriftSummary:       driftSummary,
					ConsumerProvenance: FusionProvenanceRef{
						RepoID:  consumer.watermark.RepoID,
						HeadSHA: consumer.watermark.HeadSHA,
						File:    dep.manifestPath,
						Line:    dep.line,
						Snippet: dep.snippet,
					},
					ProviderProvenance: FusionProvenanceRef{
						RepoID:  prov.repo.watermark.RepoID,
						HeadSHA: prov.repo.watermark.HeadSHA,
						File:    prov.pkg.ManifestPath,
						Line:    prov.pkg.Line,
					},
					LockfileProvenance: lockProv,
				})

			case "npm":
				prov, ok := npmProvider[key]
				if !ok || prov.repo.watermark.RepoID == consumer.watermark.RepoID {
					continue
				}
				edgeID := fmt.Sprintf("npm:%s->%s:%s", consumer.watermark.RepoID, prov.repo.watermark.RepoID, dep.packageName)
				if seenEdge[edgeID] {
					continue
				}
				seenEdge[edgeID] = true
				drift, driftSummary := evaluateVersionDrift(dep.packageName, dep.constraint, "", prov.pkg.Version)
				if drift {
					driftCount++
				}
				edges = append(edges, FusionEdge{
					EdgeID:             edgeID,
					FromRepoID:         consumer.watermark.RepoID,
					ToRepoID:           prov.repo.watermark.RepoID,
					Kind:               "npm_manifest",
					ContractName:       dep.packageName,
					DeclaredConstraint: dep.constraint,
					TargetHeadVersion:  prov.pkg.Version,
					VersionDrift:       drift,
					DriftSummary:       driftSummary,
					ConsumerProvenance: FusionProvenanceRef{
						RepoID:  consumer.watermark.RepoID,
						HeadSHA: consumer.watermark.HeadSHA,
						File:    dep.manifestPath,
						Line:    dep.line,
						Snippet: dep.snippet,
					},
					ProviderProvenance: FusionProvenanceRef{
						RepoID:  prov.repo.watermark.RepoID,
						HeadSHA: prov.repo.watermark.HeadSHA,
						File:    prov.pkg.ManifestPath,
						Line:    prov.pkg.Line,
					},
				})
			}
		}

		rpcNames := make([]string, 0, len(consumer.rpcConsumed))
		for name := range consumer.rpcConsumed {
			rpcNames = append(rpcNames, name)
		}
		sort.Strings(rpcNames)
		for _, rpcName := range rpcNames {
			if _, selfProv := consumer.rpcProvided[rpcName]; selfProv {
				continue
			}
			prov, ok := rpcProvider[rpcName]
			if !ok || prov.repo.watermark.RepoID == consumer.watermark.RepoID {
				continue
			}
			edgeID := fmt.Sprintf("rpc:%s->%s:%s", consumer.watermark.RepoID, prov.repo.watermark.RepoID, rpcName)
			if seenEdge[edgeID] {
				continue
			}
			seenEdge[edgeID] = true
			cref := consumer.rpcConsumed[rpcName]
			edges = append(edges, FusionEdge{
				EdgeID:       edgeID,
				FromRepoID:   consumer.watermark.RepoID,
				ToRepoID:     prov.repo.watermark.RepoID,
				Kind:         "verified_sql_rpc",
				ContractName: rpcName,
				ConsumerProvenance: FusionProvenanceRef{
					RepoID:  consumer.watermark.RepoID,
					HeadSHA: consumer.watermark.HeadSHA,
					File:    cref.file,
					Line:    cref.line,
					Snippet: cref.snippet,
				},
				ProviderProvenance: FusionProvenanceRef{
					RepoID:  prov.repo.watermark.RepoID,
					HeadSHA: prov.repo.watermark.HeadSHA,
					File:    prov.ref.file,
					Line:    prov.ref.line,
					Snippet: prov.ref.snippet,
				},
			})
		}
	}

	sort.Slice(edges, func(i, j int) bool {
		if edges[i].FromRepoID != edges[j].FromRepoID {
			return edges[i].FromRepoID < edges[j].FromRepoID
		}
		if edges[i].ToRepoID != edges[j].ToRepoID {
			return edges[i].ToRepoID < edges[j].ToRepoID
		}
		return edges[i].EdgeID < edges[j].EdgeID
	})

	return CrossRepoFusionResponse{
		SchemaVersion:        CrossRepoFusionSchemaVersion,
		GeneratedAt:          time.Now().UTC().Format(time.RFC3339),
		ReadOnly:             true,
		AtomicGlobalSnapshot: false,
		Watermarks:           watermarks,
		Edges:                edges,
		DriftCount:           driftCount,
		ExcludedPatterns:     append([]string(nil), fusionExcludedPatterns...),
		Disclosure:           CrossRepoNonAtomicDisclosure,
		ComputeMs:            math.Round(float64(time.Since(t0).Microseconds())/10.0) / 100.0,
	}, nil
}

func inspectRepoForFusion(ctx context.Context, input FusionRepoInput) fusionRepoDetail {
	repoID := strings.TrimSpace(input.RepoID)
	name := strings.TrimSpace(input.Name)
	if name == "" {
		name = filepath.Base(input.RepoRoot)
	}
	if repoID == "" {
		repoID = name
	}

	detail := fusionRepoDetail{
		watermark: RepoWatermark{
			RepoID: repoID,
			Name:   name,
			Status: "unavailable",
		},
		cargoLocked: make(map[string]fusionLockEntry),
		goSumLocked: make(map[string]fusionLockEntry),
		rpcProvided: make(map[string]fusionRPCRef),
		rpcConsumed: make(map[string]fusionRPCRef),
	}

	gr := newGitRunner(input.RepoRoot)
	metaOut, err := gr.run(ctx, "show", "-s", "--format=%H%n%T%n%cI", "HEAD")
	if err != nil {
		detail.watermark.FailureReason = "unable to read committed HEAD metadata"
		return detail
	}
	metaLines := strings.Split(strings.TrimSpace(string(metaOut)), "\n")
	if len(metaLines) < 3 {
		detail.watermark.FailureReason = "incomplete commit watermark metadata"
		return detail
	}
	headSHA := strings.TrimSpace(metaLines[0])
	treeSHA := strings.TrimSpace(metaLines[1])
	commitTS := strings.TrimSpace(metaLines[2])

	branch := "HEAD"
	if brOut, bErr := gr.run(ctx, "symbolic-ref", "--short", "HEAD"); bErr == nil {
		if b := strings.TrimSpace(string(brOut)); b != "" {
			branch = b
		}
	}
	shortSHA := headSHA
	if len(shortSHA) > 10 {
		shortSHA = shortSHA[:10]
	}

	detail.watermark.Branch = branch
	detail.watermark.HeadSHA = headSHA
	detail.watermark.HeadShortSHA = shortSHA
	detail.watermark.TreeSHA = treeSHA
	detail.watermark.CommitTimestamp = commitTS
	detail.watermark.Status = "observed"

	treeOut, err := gr.run(ctx, "ls-tree", "-r", "--name-only", headSHA)
	if err != nil {
		return detail
	}
	allPaths := strings.Split(strings.TrimSpace(string(treeOut)), "\n")

	manifestPaths := make([]string, 0, 8)
	sqlFiles := make([]string, 0, 32)
	codeFiles := make([]string, 0, 128)

	for _, rawP := range allPaths {
		p := strings.TrimSpace(rawP)
		if p == "" {
			continue
		}
		base := path.Base(p)
		switch base {
		case "Cargo.toml", "Cargo.lock", "go.mod", "go.sum", "package.json":
			if !strings.Contains(p, "node_modules/") && !strings.Contains(p, "vendor/") && !strings.HasPrefix(p, ".decapod/") {
				manifestPaths = append(manifestPaths, p)
			}
		}

		if IsFusionExcludedSourcePath(p) {
			continue
		}
		lower := strings.ToLower(p)
		if strings.HasSuffix(lower, ".sql") {
			sqlFiles = append(sqlFiles, p)
		} else if strings.HasSuffix(lower, ".go") || strings.HasSuffix(lower, ".rs") || strings.HasSuffix(lower, ".ts") || strings.HasSuffix(lower, ".js") {
			if len(codeFiles) < maxFusionSourceFilesPerRepo {
				codeFiles = append(codeFiles, p)
			}
		}
	}

	sort.Strings(manifestPaths)
	manifestHash := sha256.New()

	if len(manifestPaths) > 0 {
		specs := make([]string, len(manifestPaths))
		for i, mp := range manifestPaths {
			specs[i] = headSHA + ":" + mp
		}
		blobs, err := gr.batchReadObjects(ctx, specs)
		if err == nil {
			for _, mp := range manifestPaths {
				raw := blobs[headSHA+":"+mp]
				if len(raw) == 0 {
					continue
				}
				manifestHash.Write([]byte(mp))
				manifestHash.Write([]byte{0})
				manifestHash.Write(raw)
				manifestHash.Write([]byte{0})

				base := path.Base(mp)
				text := string(raw)
				switch base {
				case "Cargo.toml":
					parseFusionCargoToml(mp, text, &detail)
				case "Cargo.lock":
					parseFusionCargoLock(mp, text, &detail)
				case "go.mod":
					parseFusionGoMod(mp, text, &detail)
				case "go.sum":
					parseFusionGoSum(mp, text, &detail)
				case "package.json":
					parseFusionPackageJSON(mp, text, &detail)
				}
			}
		}
	}
	detail.watermark.ManifestSHA256 = hex.EncodeToString(manifestHash.Sum(nil))

	if len(sqlFiles) > 0 {
		specs := make([]string, len(sqlFiles))
		for i, sf := range sqlFiles {
			specs[i] = headSHA + ":" + sf
		}
		if blobs, err := gr.batchReadObjects(ctx, specs); err == nil {
			for _, sf := range sqlFiles {
				raw := blobs[headSHA+":"+sf]
				if len(raw) == 0 || len(raw) > maxFusionBlobBytes {
					continue
				}
				lines := strings.Split(string(raw), "\n")
				for idx, line := range lines {
					if m := reFusionSQLFuncDef.FindStringSubmatch(line); len(m) == 2 {
						rpcName := strings.ToLower(strings.TrimSpace(m[1]))
						if _, exists := detail.rpcProvided[rpcName]; !exists {
							detail.rpcProvided[rpcName] = fusionRPCRef{
								name:    rpcName,
								file:    sf,
								line:    idx + 1,
								snippet: strings.TrimSpace(line),
							}
						}
					}
				}
			}
		}
	}

	if len(codeFiles) > 0 {
		specs := make([]string, len(codeFiles))
		for i, cf := range codeFiles {
			specs[i] = headSHA + ":" + cf
		}
		if blobs, err := gr.batchReadObjects(ctx, specs); err == nil {
			for _, cf := range codeFiles {
				raw := blobs[headSHA+":"+cf]
				if len(raw) == 0 || len(raw) > maxFusionBlobBytes {
					continue
				}
				lines := strings.Split(string(raw), "\n")
				for idx, line := range lines {
					trimmed := strings.TrimSpace(line)
					if trimmed == "" || strings.HasPrefix(trimmed, "//") || strings.HasPrefix(trimmed, "#") || strings.HasPrefix(trimmed, "/*") {
						continue
					}
					if m := reFusionRPCCall.FindStringSubmatch(trimmed); len(m) == 2 {
						rpcName := strings.ToLower(strings.TrimSpace(m[1]))
						if _, exists := detail.rpcConsumed[rpcName]; !exists {
							detail.rpcConsumed[rpcName] = fusionRPCRef{
								name:    rpcName,
								file:    cf,
								line:    idx + 1,
								snippet: truncateSnippet(trimmed, 120),
							}
						}
					}
				}
			}
		}
	}

	return detail
}

func parseFusionCargoToml(manifestPath, text string, detail *fusionRepoDetail) {
	section := ""
	pkgName := ""
	pkgNameLine := 0
	pkgVer := ""
	lines := strings.Split(text, "\n")

	for idx, raw := range lines {
		lineNo := idx + 1
		line := strings.TrimSpace(strings.Split(raw, "#")[0])
		if line == "" {
			continue
		}
		if m := reFusionCargoSection.FindStringSubmatch(line); len(m) == 2 {
			section = strings.ToLower(strings.TrimSpace(m[1]))
			continue
		}
		if section == "package" {
			if pkgName == "" {
				if m := reFusionCargoName.FindStringSubmatch(line); len(m) == 2 {
					pkgName = strings.TrimSpace(m[1])
					pkgNameLine = lineNo
				}
			}
			if pkgVer == "" {
				if m := reFusionCargoVersion.FindStringSubmatch(line); len(m) == 2 {
					pkgVer = strings.TrimSpace(m[1])
				}
			}
			continue
		}
		if section == "dependencies" || section == "workspace.dependencies" || section == "dev-dependencies" || section == "build-dependencies" {
			if m := reFusionCargoDepLine.FindStringSubmatch(line); len(m) == 3 {
				depKey := strings.TrimSpace(m[1])
				rhs := strings.TrimSpace(m[2])
				targetPkg := depKey
				constraint := ""
				if strings.HasPrefix(rhs, `"`) {
					parts := strings.Split(rhs, `"`)
					if len(parts) >= 2 {
						constraint = strings.TrimSpace(parts[1])
					}
				} else if strings.HasPrefix(rhs, "{") {
					if pm := reFusionCargoInlinePkg.FindStringSubmatch(rhs); len(pm) == 2 {
						targetPkg = strings.TrimSpace(pm[1])
					}
					if vm := reFusionCargoInlineVer.FindStringSubmatch(rhs); len(vm) == 2 {
						constraint = strings.TrimSpace(vm[1])
					}
				}
				if targetPkg != "" {
					detail.deps = append(detail.deps, fusionDepDeclaration{
						ecosystem:    "cargo",
						packageName:  targetPkg,
						constraint:   constraint,
						manifestPath: manifestPath,
						line:         lineNo,
						snippet:      truncateSnippet(line, 120),
					})
				}
			}
		}
	}

	if pkgName != "" {
		detail.watermark.Packages = append(detail.watermark.Packages, RepoPackageIdentity{
			Ecosystem:    "cargo",
			Name:         pkgName,
			Version:      pkgVer,
			ManifestPath: manifestPath,
			Line:         pkgNameLine,
		})
	}
}

func parseFusionCargoLock(lockPath, text string, detail *fusionRepoDetail) {
	lines := strings.Split(text, "\n")
	inPkg := false
	curName := ""
	curLine := 0
	for idx, raw := range lines {
		lineNo := idx + 1
		line := strings.TrimSpace(raw)
		if line == "[[package]]" {
			inPkg = true
			curName = ""
			curLine = lineNo
			continue
		}
		if !inPkg {
			continue
		}
		if strings.HasPrefix(line, "[") {
			inPkg = false
			continue
		}
		if curName == "" {
			if m := reFusionCargoName.FindStringSubmatch(line); len(m) == 2 {
				curName = strings.ToLower(strings.TrimSpace(m[1]))
				curLine = lineNo
			}
			continue
		}
		if m := reFusionCargoVersion.FindStringSubmatch(line); len(m) == 2 {
			ver := strings.TrimSpace(m[1])
			if curName != "" && ver != "" {
				if _, exists := detail.cargoLocked[curName]; !exists {
					detail.cargoLocked[curName] = fusionLockEntry{
						version: ver,
						file:    lockPath,
						line:    curLine,
					}
				}
			}
			inPkg = false
		}
	}
}

func parseFusionGoMod(manifestPath, text string, detail *fusionRepoDetail) {
	lines := strings.Split(text, "\n")
	inReqBlock := false
	for idx, raw := range lines {
		lineNo := idx + 1
		line := strings.TrimSpace(strings.Split(raw, "//")[0])
		if line == "" {
			continue
		}
		if m := reGoModuleLine.FindStringSubmatch(line); len(m) == 2 {
			detail.watermark.Packages = append(detail.watermark.Packages, RepoPackageIdentity{
				Ecosystem:    "go",
				Name:         strings.TrimSpace(m[1]),
				ManifestPath: manifestPath,
				Line:         lineNo,
			})
			continue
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
			if m := reFusionGoReqWithVer.FindStringSubmatch(line); len(m) == 3 {
				detail.deps = append(detail.deps, fusionDepDeclaration{
					ecosystem:    "go",
					packageName:  strings.TrimSpace(m[1]),
					constraint:   strings.TrimSpace(m[2]),
					manifestPath: manifestPath,
					line:         lineNo,
					snippet:      truncateSnippet(line, 120),
				})
			}
			continue
		}
		if strings.HasPrefix(line, "require ") {
			if m := reFusionGoReqWithVer.FindStringSubmatch(line); len(m) == 3 {
				detail.deps = append(detail.deps, fusionDepDeclaration{
					ecosystem:    "go",
					packageName:  strings.TrimSpace(m[1]),
					constraint:   strings.TrimSpace(m[2]),
					manifestPath: manifestPath,
					line:         lineNo,
					snippet:      truncateSnippet(line, 120),
				})
			}
		}
	}
}

func parseFusionGoSum(sumPath, text string, detail *fusionRepoDetail) {
	lines := strings.Split(text, "\n")
	for idx, raw := range lines {
		fields := strings.Fields(raw)
		if len(fields) < 2 {
			continue
		}
		mod := strings.ToLower(strings.TrimSpace(fields[0]))
		ver := strings.TrimSuffix(strings.TrimSpace(fields[1]), "/go.mod")
		if mod != "" && ver != "" {
			if _, exists := detail.goSumLocked[mod]; !exists {
				detail.goSumLocked[mod] = fusionLockEntry{
					version: ver,
					file:    sumPath,
					line:    idx + 1,
				}
			}
		}
	}
}

func parseFusionPackageJSON(manifestPath, text string, detail *fusionRepoDetail) {
	var parsed struct {
		Name             string            `json:"name"`
		Version          string            `json:"version"`
		Dependencies     map[string]string `json:"dependencies"`
		DevDependencies  map[string]string `json:"devDependencies"`
		PeerDependencies map[string]string `json:"peerDependencies"`
	}
	if err := json.Unmarshal([]byte(text), &parsed); err != nil {
		return
	}
	lines := strings.Split(text, "\n")
	findLine := func(key string) int {
		needle := `"` + key + `"`
		for i, l := range lines {
			if strings.Contains(l, needle) {
				return i + 1
			}
		}
		return 1
	}
	if strings.TrimSpace(parsed.Name) != "" {
		detail.watermark.Packages = append(detail.watermark.Packages, RepoPackageIdentity{
			Ecosystem:    "npm",
			Name:         strings.TrimSpace(parsed.Name),
			Version:      strings.TrimSpace(parsed.Version),
			ManifestPath: manifestPath,
			Line:         findLine("name"),
		})
	}
	addDeps := func(m map[string]string) {
		keys := make([]string, 0, len(m))
		for k := range m {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		for _, k := range keys {
			ln := findLine(k)
			detail.deps = append(detail.deps, fusionDepDeclaration{
				ecosystem:    "npm",
				packageName:  k,
				constraint:   strings.TrimSpace(m[k]),
				manifestPath: manifestPath,
				line:         ln,
				snippet:      fmt.Sprintf(`"%s": "%s"`, k, strings.TrimSpace(m[k])),
			})
		}
	}
	addDeps(parsed.Dependencies)
	addDeps(parsed.DevDependencies)
	addDeps(parsed.PeerDependencies)
}

func evaluateVersionDrift(pkgName, declaredConstraint, lockedVersion, targetHeadVersion string) (bool, string) {
	target := strings.TrimSpace(targetHeadVersion)
	if target == "" {
		return false, ""
	}
	locked := strings.TrimSpace(lockedVersion)
	decl := strings.TrimSpace(declaredConstraint)
	cleanDecl := strings.TrimLeft(decl, "=^~<> ")

	if locked != "" && locked != target {
		return true, fmt.Sprintf("%s pinned/locked at %s (declared %s) while target HEAD is %s", pkgName, locked, nonEmptyOrDefault(decl, locked), target)
	}
	if cleanDecl != "" && cleanDecl != target {
		return true, fmt.Sprintf("%s declared as %s while target HEAD is %s", pkgName, decl, target)
	}
	return false, ""
}

func nonEmptyOrDefault(v, fallback string) string {
	if strings.TrimSpace(v) != "" {
		return v
	}
	return fallback
}

func truncateSnippet(s string, maxLen int) string {
	if len(s) <= maxLen {
		return s
	}
	return s[:maxLen-3] + "..."
}
