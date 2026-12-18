package manifold

import (
	"context"
	"math"
	"path"
	"regexp"
	"sort"
	"strings"
)

var (
	goImportLineRe       = regexp.MustCompile(`"([a-zA-Z0-9._/-]+)"`)
	rustUseCrateRe       = regexp.MustCompile(`\b(?:use\s+)?(?:crate|super)::([a-zA-Z0-9_]+)(?:::([a-zA-Z0-9_]+))?`)
	rustModDeclRe        = regexp.MustCompile(`(?m)^\s*(?:pub(?:\([^)]*\))?\s+)?mod\s+([a-zA-Z0-9_]+)\s*;`)
	cargoPkgDeclRe       = regexp.MustCompile(`(?m)^name\s*=\s*"([a-zA-Z0-9_-]+)"`)
	jsImportRe           = regexp.MustCompile(`(?m)^[ \t]*(?:(?:import|export)[ \t]+(?:[\w\s{},*$]+[ \t]+from[ \t]+)?|(?:(?:const|let|var)[ \t]+[\w$]+[ \t]*=[ \t]*)?require[ \t]*\([ \t]*)['"]([^'"\r\n]+)['"]`)
	pyImportRe           = regexp.MustCompile(`(?m)^\s*(?:from\s+([a-zA-Z0-9_.]+)\s+import|import\s+([a-zA-Z0-9_.]+))`)
	specPathCiteRe       = regexp.MustCompile("`([a-zA-Z0-9._-]+/[a-zA-Z0-9._/-]+)`")
	sqlTableDeclRe       = regexp.MustCompile(`(?i)create\s+table\s+(?:if\s+not\s+exists\s+)?(?:public\.)?([a-zA-Z0-9_]+)`)
	goModModuleLineRe    = regexp.MustCompile(`(?m)^module\s+(\S+)`)
	exportedSymbolDiffRe = regexp.MustCompile(`(?m)^[+-]\s*(?:pub(?:\([^)]*\))?\s+(?:async\s+)?(?:fn|struct|enum|trait|type|const|mod)\s+([A-Za-z_][A-Za-z0-9_]{3,})|(?:func\s+(?:\([^)]*\)\s+)?|type\s+)([A-Z][A-Za-z0-9_]{3,})|export\s+(?:async\s+)?(?:function|class|interface|type|const)\s+([A-Za-z_][A-Za-z0-9_]{3,})|(?i:create\s+(?:table|function)\s+(?:if\s+not\s+exists\s+)?(?:public\.)?)([A-Za-z_][A-Za-z0-9_]{4,}))`)
	infraPathCiteRe      = regexp.MustCompile(`\b((?:cmd|internal|pkg|src|web|portal|services|apps|supabase|scripts|tests)/[a-zA-Z0-9._/-]+)`)
	dockerfileCopyPathRe = regexp.MustCompile(`(?im)^\s*(?:COPY|ADD)\s+(?:--\S+\s+)*([^\s]+)`)
	wranglerEntryPathRe  = regexp.MustCompile(`(?m)^\s*main\s*=\s*["']([^"']+)["']`)
)

var stratumOrder = []string{
	"surface",
	"interface",
	"domain",
	"data",
	"governance",
	"verification",
}

func ComponentIDForPath(filePath string) string {
	trimmed := strings.Trim(strings.TrimSpace(filePath), "\"")
	clean := strings.TrimPrefix(path.Clean(strings.ReplaceAll(trimmed, "\\", "/")), "./")
	if clean == "" || clean == "." {
		return "repo/root"
	}
	parts := strings.Split(clean, "/")
	if len(parts) == 1 {
		return "repo/root"
	}

	top := parts[0]
	second := parts[1]

	switch top {
	case ".decapod":
		if len(parts) >= 3 && second == "managed" && parts[2] == "specs" {
			return ".decapod/managed/specs"
		}
		return ".decapod/governance"
	case ".github":
		return ".github/workflows"
	case ".buildkite":
		return ".buildkite/pipelines"
	case "terraform", "opentofu", "tofu", "infra", "infrastructure", "k8s", "kubernetes", "helm", "charts", "kustomize", "pulumi", "cdk", "cloudformation", "docker":
		if len(parts) >= 3 && !strings.Contains(second, ".") {
			return top + "/" + second
		}
		return top
	case "supabase":
		if len(parts) >= 4 && second == "functions" {
			return "supabase/functions/" + parts[2]
		}
		if len(parts) >= 3 {
			return "supabase/" + second
		}
		return "supabase/config"
	case "portal":
		if len(parts) >= 4 && second == "app" {
			return "portal/app/" + parts[2]
		}
		if len(parts) >= 3 && second == "app" {
			return "portal/app"
		}
		return "portal"
	case "internal", "pkg", "cmd", "api", "bindings", "Sources":
		if len(parts) >= 4 && (parts[2] == "schema" || parts[2] == "migrations" || parts[2] == "sql") {
			return top + "/" + second + "/" + parts[2]
		}
		if len(parts) >= 3 {
			return top + "/" + second
		}
		return top
	case "src":

		if len(parts) >= 4 {

			if parts[2] == "core" && len(parts) == 4 && strings.HasSuffix(parts[3], ".rs") {
				if sub := classifyRustCoreSubsystem(parts[3]); sub != "" {
					return "src/" + second + "/core/" + sub
				}
			}
			return "src/" + second + "/" + parts[2]
		}

		if len(parts) == 3 {
			return "src/" + second
		}

		if len(parts) == 2 && strings.HasSuffix(second, ".rs") {
			stem := strings.TrimSuffix(second, ".rs")
			if stem != "" && stem != "lib" && stem != "main" && stem != "mod" {
				return "src/" + stem
			}
		}

		return "src/core"
	case "tests", "Tests":
		if len(parts) >= 3 && !strings.Contains(second, ".") {
			return strings.ToLower(top) + "/" + second
		}
		return "tests"
	case "migrations", "contracts", "web", "packaging", "cloudflare", "deploy", "scripts", "tools", "linux":
		return top
	case "docs":
		if len(parts) >= 3 && !strings.Contains(second, ".") {
			return "docs/" + second
		}
		return "docs"
	default:
		if len(parts) >= 3 && !strings.Contains(second, ".") {
			return top + "/" + second
		}
		return top
	}
}

func classifyRustCoreSubsystem(filename string) string {
	base := strings.TrimSuffix(strings.ToLower(filename), ".rs")
	switch {
	case base == "backend" || base == "storage" || base == "db" || strings.HasPrefix(base, "db_") || strings.Contains(base, "sqlite") || strings.Contains(base, "store"):
		return "storage"
	case strings.HasPrefix(base, "dactyl"):
		return "dactyl"
	case strings.HasPrefix(base, "cloud_"):
		return "cloud"
	case base == "workspace" || base == "broker" || base == "group_broker" || strings.HasPrefix(base, "custody") || base == "authoring" || strings.Contains(base, "confinement"):
		return "custody"
	case strings.HasPrefix(base, "derived_release"):
		return "release"
	case strings.Contains(base, "authority") || base == "auth" || base == "action_admission" || base == "effective_grant" || base == "assurance" || base == "completion_evidence":
		return "authority"
	case strings.HasPrefix(base, "context_") || strings.HasPrefix(base, "capsule_") || strings.HasPrefix(base, "constitution_"):
		return "context"
	default:
		return ""
	}
}

func extractModifiedExportedSymbols(patchText string) []string {
	if patchText == "" {
		return nil
	}
	seen := map[string]bool{}
	var syms []string
	for _, m := range exportedSymbolDiffRe.FindAllStringSubmatch(patchText, 80) {
		for i := 1; i < len(m); i++ {
			if s := strings.TrimSpace(m[i]); s != "" && !seen[s] && !isGenericSymbol(s) {
				seen[s] = true
				syms = append(syms, s)
				if len(syms) >= 32 {
					sort.Strings(syms)
					return syms
				}
			}
		}
	}
	sort.Strings(syms)
	return syms
}

func isGenericSymbol(s string) bool {
	switch strings.ToLower(s) {
	case "main", "init", "test", "new", "default", "error", "string", "close", "open", "read", "write", "start", "stop", "name", "type", "status", "result", "config", "options":
		return true
	default:
		return false
	}
}

func ClassifyLayer(compID string) string {
	low := strings.ToLower(compID)
	switch {
	case strings.HasPrefix(low, ".decapod"), low == "repo/root", strings.Contains(low, "constitution"), strings.Contains(low, "plan_governance"), strings.HasPrefix(low, "docs"):
		return "governance"
	case strings.HasPrefix(low, "tests"), strings.HasPrefix(low, ".github"), strings.HasPrefix(low, ".buildkite"), strings.HasPrefix(low, ".circleci"), strings.HasPrefix(low, ".gitlab"), strings.Contains(low, "eval"), strings.Contains(low, "verify"), strings.Contains(low, "smoke"), strings.Contains(low, "healthcheck"), strings.Contains(low, "conformance"):
		return "verification"
	case strings.HasPrefix(low, "migrations"), strings.Contains(low, "schema"), strings.Contains(low, "sqlite"), strings.Contains(low, "database"), strings.Contains(low, "store"), strings.HasPrefix(low, "supabase/operations"), strings.HasPrefix(low, "supabase/config"):
		return "data"
	case strings.HasPrefix(low, "contracts"), strings.HasPrefix(low, "api"), strings.HasPrefix(low, "supabase/functions"), strings.Contains(low, "http"), strings.Contains(low, "server"), strings.Contains(low, "rpc"), strings.Contains(low, "connector"), strings.Contains(low, "snapshot"), strings.HasPrefix(low, "bindings"), strings.Contains(low, "adapter"):
		return "interface"
	case strings.HasPrefix(low, "web"), strings.HasPrefix(low, "portal"), strings.HasPrefix(low, "cmd/"), strings.HasPrefix(low, "packaging"), strings.HasPrefix(low, "cloudflare"), strings.HasPrefix(low, "deploy"),
		strings.HasPrefix(low, "terraform"), strings.HasPrefix(low, "opentofu"), strings.HasPrefix(low, "tofu"),
		strings.HasPrefix(low, "infra"), strings.HasPrefix(low, "k8s"), strings.HasPrefix(low, "kubernetes"),
		strings.HasPrefix(low, "helm"), strings.HasPrefix(low, "charts"), strings.HasPrefix(low, "kustomize"),
		strings.HasPrefix(low, "pulumi"), strings.HasPrefix(low, "cdk"), strings.HasPrefix(low, "cloudformation"),
		strings.HasPrefix(low, "docker"), strings.Contains(low, "cli"):
		return "surface"
	default:
		return "domain"
	}
}

func ComponentLabel(compID string) string {
	switch compID {
	case "repo/root":
		return "Repository Root"
	case ".decapod/managed/specs":
		return "Living Specs"
	case ".decapod/governance":
		return "Governance Control"
	case ".github/workflows":
		return "CI Workflows"
	case ".buildkite/pipelines":
		return "Buildkite Pipelines"
	default:
		return compID
	}
}

func DetectLanguage(filePath string) string {
	base := strings.ToLower(path.Base(filePath))
	if base == "dockerfile" || strings.HasPrefix(base, "dockerfile.") {
		return "docker"
	}
	ext := strings.ToLower(path.Ext(filePath))
	switch ext {
	case ".go":
		return "go"
	case ".rs":
		return "rust"
	case ".ts", ".tsx":
		return "typescript"
	case ".js", ".mjs", ".cjs", ".jsx":
		return "javascript"
	case ".sql":
		return "sql"
	case ".swift":
		return "swift"
	case ".py":
		return "python"
	case ".css":
		return "css"
	case ".html":
		return "html"
	case ".md":
		return "markdown"
	case ".tf", ".tofu", ".hcl":
		return "hcl"
	case ".dockerfile":
		return "docker"
	case ".json", ".toml", ".yaml", ".yml":
		return "config"
	default:
		return "other"
	}
}

func isInfraOrWorkflowEdgeFile(filePath string) (kind string, ok bool) {
	low := strings.ToLower(filePath)
	base := path.Base(low)
	ext := path.Ext(low)
	switch {
	case strings.HasPrefix(low, ".github/workflows/") && (ext == ".yml" || ext == ".yaml"),
		strings.HasPrefix(low, ".buildkite/") && (ext == ".yml" || ext == ".yaml"),
		base == ".gitlab-ci.yml" || base == ".gitlab-ci.yaml":
		return "ci_validates", true
	case ext == ".tf" || ext == ".tofu",
		base == "dockerfile" || strings.HasPrefix(base, "dockerfile.") || ext == ".dockerfile",
		strings.HasPrefix(base, "docker-compose") && (ext == ".yml" || ext == ".yaml"),
		base == "compose.yml" || base == "compose.yaml",
		base == "wrangler.toml" || base == "vercel.json" || base == "fly.toml" || base == "pulumi.yaml" || base == "pulumi.yml",
		base == "chart.yaml" || base == "kustomization.yaml" || base == "cdk.json":
		return "infra_provisions", true
	default:
		return "", false
	}
}

func IsContractFile(filePath string) bool {
	low := strings.ToLower(filePath)
	base := path.Base(low)
	if strings.HasSuffix(low, ".sql") || strings.HasSuffix(low, ".proto") {
		return true
	}
	if strings.HasPrefix(low, ".decapod/managed/specs/") || strings.HasPrefix(low, "contracts/") || strings.Contains(low, "/contracts/") {
		return true
	}
	for _, kw := range []string{"contract", "schema", "snapshot", "interface", "types.go", "openapi", "migrate.go", "universal-model"} {
		if strings.Contains(base, kw) {
			return true
		}
	}
	return false
}

func IsSpecFile(filePath string) bool {
	return strings.HasPrefix(filePath, ".decapod/managed/specs/") && strings.HasSuffix(strings.ToLower(filePath), ".md")
}

func extractRecordedEdges(ctx context.Context, gr *gitRunner, revSHA string, entries []treeEntry, compSet map[string]bool) ([]RelationshipEdge, map[string][]string, ExtractionCoverage, RelationshipExtraction) {

	const maxFilesToInspect = 320
	var toRead []treeEntry
	var goModSpec string
	var cargoTomlSpec string
	langSupportedSeen := map[string]bool{}
	langUnsupportedSeen := map[string]bool{}
	var coverage RelationshipExtraction
	dependencyInputPartial := false

	for _, e := range entries {
		lang := DetectLanguage(e.Path)
		if strings.HasSuffix(e.Path, "/go.mod") && !strings.Contains(e.Path, "vendor/") && !strings.Contains(e.Path, "node_modules/") && !strings.Contains(e.Path, "/dist/") {
			dependencyInputPartial = true
		}
		_, isInfraOrCI := isInfraOrWorkflowEdgeFile(e.Path)
		supported := e.Path == "go.mod" || e.Path == "Cargo.toml" || lang == "go" || lang == "rust" || lang == "typescript" ||
			lang == "javascript" || lang == "python" || lang == "sql" || IsSpecFile(e.Path) || isInfraOrCI
		if !supported || e.Size <= 0 || strings.Contains(e.Path, "node_modules/") ||
			strings.Contains(e.Path, "vendor/") || strings.Contains(e.Path, "/dist/") {
			if lang != "" && !supported {
				langUnsupportedSeen[lang] = true
			}
			coverage.ExcludedFiles++
			continue
		}
		if e.Size > 256*1024 {
			coverage.OversizeFiles++
			continue
		}
		if e.Path == "go.mod" {
			goModSpec = e.BlobSHA
			toRead = append(toRead, e)
			continue
		}
		if e.Path == "Cargo.toml" {
			cargoTomlSpec = e.BlobSHA
			toRead = append(toRead, e)
			continue
		}
		if IsSpecFile(e.Path) {
			langSupportedSeen["specs"] = true
		} else if lang != "" {
			langSupportedSeen[lang] = true
		}
		toRead = append(toRead, e)
	}
	coverage.EligibleFiles = len(toRead)

	if len(toRead) > maxFilesToInspect {
		sort.SliceStable(toRead, func(i, j int) bool {
			pi := fileInspectPriority(toRead[i].Path)
			pj := fileInspectPriority(toRead[j].Path)
			if pi != pj {
				return pi < pj
			}
			return toRead[i].Path < toRead[j].Path
		})
		toRead = toRead[:maxFilesToInspect]
	}

	cov := ExtractionCoverage{
		TotalFiles:  len(entries),
		ParsedFiles: len(toRead),
	}
	for l := range langSupportedSeen {
		cov.SupportedLanguages = append(cov.SupportedLanguages, l)
	}
	sort.Strings(cov.SupportedLanguages)
	for l := range langUnsupportedSeen {
		cov.UnsupportedLanguages = append(cov.UnsupportedLanguages, l)
	}
	sort.Strings(cov.UnsupportedLanguages)
	coverage.SelectedFiles = len(toRead)

	specs := make([]string, 0, len(toRead))
	for _, e := range toRead {
		specs = append(specs, e.BlobSHA)
	}
	blobs, err := gr.batchReadObjects(ctx, specs)
	if err != nil {
		cov.EdgeStatus = "unavailable"
		cov.Disclosure = "Git blob read failed; static relationships unavailable."
		return nil, map[string][]string{}, cov, coverage
	}
	for _, entry := range toRead {
		if _, found := blobs[entry.BlobSHA]; found {
			coverage.ExaminedFiles++
		}
	}
	coverage.Available = coverage.ExaminedFiles > 0 || coverage.SelectedFiles == 0

	goModule := ""
	if goModSpec != "" {
		if raw, ok := blobs[goModSpec]; ok {
			if m := goModModuleLineRe.FindSubmatch(raw); len(m) == 2 {
				goModule = strings.TrimSpace(string(m[1]))
			}
		}
	}

	rustPkgIdent := ""
	if cargoTomlSpec != "" {
		if raw, ok := blobs[cargoTomlSpec]; ok {
			if m := cargoPkgDeclRe.FindSubmatch(raw); len(m) == 2 {
				rustPkgIdent = strings.ReplaceAll(strings.TrimSpace(string(m[1])), "-", "_")
			}
		}
	}
	var rustPkgUseRe *regexp.Regexp
	if rustPkgIdent != "" {
		rustPkgUseRe = regexp.MustCompile(`\b(?:use\s+)?` + regexp.QuoteMeta(rustPkgIdent) + `::([a-zA-Z0-9_]+)(?:::([a-zA-Z0-9_]+))?`)
	}

	rustModToComp := map[string]string{}
	pyModToComp := map[string]string{}
	for cid := range compSet {
		parts := strings.Split(cid, "/")
		last := parts[len(parts)-1]
		if strings.HasPrefix(cid, "src/") {
			rustModToComp[last] = cid
		}
		if last != "" && last != "root" && last != "specs" && last != "governance" {
			pyModToComp[last] = cid
		}
	}

	dependencyMatches := func(pattern *regexp.Regexp, source string, limit int) [][]string {
		matches := pattern.FindAllStringSubmatch(source, limit+1)
		if len(matches) > limit {
			dependencyInputPartial = true
			return matches[:limit]
		}
		return matches
	}
	sqlTableOwner := map[string]string{}
	for _, e := range toRead {
		if DetectLanguage(e.Path) != "sql" {
			continue
		}
		raw := blobs[e.BlobSHA]
		if len(raw) == 0 {
			continue
		}
		ownerComp := ComponentIDForPath(e.Path)
		for _, m := range dependencyMatches(sqlTableDeclRe, string(raw), 40) {
			if len(m) == 2 {
				tbl := strings.ToLower(m[1])
				if len(tbl) >= 5 {
					sqlTableOwner[tbl] = ownerComp
				}
			}
		}
	}

	type edgeKey struct{ from, to, kind string }
	type edgeAgg struct {
		count   int
		samples []string
		seenS   map[string]bool
	}
	aggMap := map[edgeKey]*edgeAgg{}
	specCitations := map[string][]string{}
	specCiteSeen := map[string]map[string]bool{}

	addEdge := func(from, to, kind, evidence string) {
		if from == "" || to == "" || from == to || !compSet[from] || !compSet[to] {
			return
		}
		k := edgeKey{from: from, to: to, kind: kind}
		a, ok := aggMap[k]
		if !ok {
			a = &edgeAgg{seenS: map[string]bool{}}
			aggMap[k] = a
		}
		a.count++
		if evidence != "" && !a.seenS[evidence] && len(a.samples) < 4 {
			a.seenS[evidence] = true
			a.samples = append(a.samples, evidence)
		}
	}

	addSpecCite := func(compID, specFile string) {
		if !compSet[compID] {
			return
		}
		if specCiteSeen[compID] == nil {
			specCiteSeen[compID] = map[string]bool{}
		}
		base := path.Base(specFile)
		if !specCiteSeen[compID][base] {
			specCiteSeen[compID][base] = true
			specCitations[compID] = append(specCitations[compID], base)
		}
	}

	for _, e := range toRead {
		raw := blobs[e.BlobSHA]
		if len(raw) == 0 {
			continue
		}
		src := string(raw)
		fromComp := ComponentIDForPath(e.Path)
		lang := DetectLanguage(e.Path)

		switch {
		case IsSpecFile(e.Path):
			for _, m := range specPathCiteRe.FindAllStringSubmatch(src, 120) {
				if len(m) == 2 {
					citedPath := strings.Trim(m[1], "./")
					target := ComponentIDForPath(citedPath)
					if target != fromComp && compSet[target] {
						addEdge(fromComp, target, "spec_ref", path.Base(e.Path)+" -> "+citedPath)
						addSpecCite(target, e.Path)
					}
				}
			}

		case lang == "go" && goModule == "":
			dependencyInputPartial = true
		case lang == "go":
			prefix := goModule + "/"
			for _, m := range dependencyMatches(goImportLineRe, src, 80) {
				if len(m) == 2 && strings.HasPrefix(m[1], prefix) {
					relPkg := strings.TrimPrefix(m[1], prefix)
					target := ComponentIDForPath(relPkg + "/pkg.go")
					if target != fromComp && compSet[target] {
						kind := classifyImportEdgeKind(target)
						addEdge(fromComp, target, kind, e.Path)
					}
				}
			}

		case lang == "rust":

			cratePrefix := "src"
			if pparts := strings.Split(e.Path, "/"); len(pparts) >= 3 && pparts[0] == "src" && !strings.HasSuffix(pparts[1], ".rs") {
				cratePrefix = "src/" + pparts[1]
			}
			resolveRustTarget := func(mod1, mod2 string) string {
				if mod1 == "core" && mod2 != "" {
					cand := ComponentIDForPath(cratePrefix + "/core/" + mod2 + ".rs")
					if compSet[cand] {
						return cand
					}
				}
				if mod2 != "" && compSet[cratePrefix+"/"+mod1+"/"+mod2] {
					return cratePrefix + "/" + mod1 + "/" + mod2
				}
				if mod2 != "" && compSet["src/"+mod1+"/"+mod2] {
					return "src/" + mod1 + "/" + mod2
				}
				if compSet[cratePrefix+"/"+mod1] {
					return cratePrefix + "/" + mod1
				}
				if compSet["src/"+mod1] {
					return "src/" + mod1
				}
				if cid, ok := rustModToComp[mod1]; ok {
					return cid
				}
				return ""
			}
			for _, m := range dependencyMatches(rustUseCrateRe, src, 80) {
				if len(m) >= 2 {
					mod2 := ""
					if len(m) >= 3 {
						mod2 = m[2]
					}
					if target := resolveRustTarget(m[1], mod2); target != "" && target != fromComp {
						addEdge(fromComp, target, classifyImportEdgeKind(target), e.Path)
					}
				}
			}
			for _, m := range dependencyMatches(rustModDeclRe, src, 40) {
				if len(m) == 2 {
					if target := resolveRustTarget(m[1], ""); target != "" && target != fromComp {
						addEdge(fromComp, target, classifyImportEdgeKind(target), e.Path)
					}
				}
			}
			if rustPkgUseRe != nil {
				for _, m := range dependencyMatches(rustPkgUseRe, src, 80) {
					if len(m) >= 2 {
						mod2 := ""
						if len(m) >= 3 {
							mod2 = m[2]
						}
						target := resolveRustTarget(m[1], mod2)
						if target == "" && compSet["src/core"] {
							target = "src/core"
						}
						if target != "" && target != fromComp {
							addEdge(fromComp, target, classifyImportEdgeKind(target), e.Path)
						}
					}
				}
			}

		case lang == "python":
			for _, m := range dependencyMatches(pyImportRe, src, 80) {
				rawMod := m[1]
				if rawMod == "" {
					rawMod = m[2]
				}
				rawMod = strings.TrimLeft(rawMod, ".")
				if rawMod == "" {
					continue
				}
				seg := strings.Split(rawMod, ".")[0]
				if target, ok := pyModToComp[seg]; ok && target != fromComp {
					addEdge(fromComp, target, classifyImportEdgeKind(target), e.Path)
				}
			}

		case lang == "javascript" || lang == "typescript":
			dir := path.Dir(e.Path)
			for _, m := range dependencyMatches(jsImportRe, src, 80) {
				if len(m) == 2 {
					imp := m[1]
					if strings.HasPrefix(imp, ".") {
						resolved := path.Clean(path.Join(dir, imp))
						target := ComponentIDForPath(resolved)
						if target != fromComp && compSet[target] {
							addEdge(fromComp, target, classifyImportEdgeKind(target), e.Path)
						}
					}
				}
			}
		}

		if lang == "go" || lang == "rust" || lang == "typescript" || lang == "javascript" {
			if len(sqlTableOwner) > 200 {
				dependencyInputPartial = true
			} else if len(sqlTableOwner) > 0 {
				lowSrc := strings.ToLower(src)
				for tbl, ownerComp := range sqlTableOwner {
					if ownerComp == fromComp {
						continue
					}
					if strings.Contains(lowSrc, "from "+tbl) || strings.Contains(lowSrc, "into "+tbl) || strings.Contains(lowSrc, "update "+tbl) || strings.Contains(lowSrc, `"`+tbl+`"`) {
						addEdge(fromComp, ownerComp, "schema", e.Path+" ("+tbl+")")
					}
				}
			}
		}

		if relKind, ok := isInfraOrWorkflowEdgeFile(e.Path); ok {
			for _, m := range infraPathCiteRe.FindAllStringSubmatch(src, 48) {
				cited := strings.TrimRight(m[1], "/.,:;)'\"")
				target := ComponentIDForPath(cited)
				if !compSet[target] && cited != "" {
					target = ComponentIDForPath(cited + "/file")
				}
				if target != "" && target != fromComp && compSet[target] {
					addEdge(fromComp, target, relKind, e.Path)
				}
			}
			if lang == "docker" {
				for _, m := range dockerfileCopyPathRe.FindAllStringSubmatch(src, 24) {
					p := strings.TrimPrefix(strings.Trim(m[1], "\"'"), "./")
					if p != "" && p != "." {
						target := ComponentIDForPath(p)
						if target != "" && target != fromComp && compSet[target] {
							addEdge(fromComp, target, "infra_provisions", e.Path)
						}
					}
				}
			}
			if strings.EqualFold(path.Base(e.Path), "wrangler.toml") {
				if m := wranglerEntryPathRe.FindStringSubmatch(src); len(m) == 2 {
					resolved := path.Clean(path.Join(path.Dir(e.Path), m[1]))
					target := ComponentIDForPath(resolved)
					if target != "" && target != fromComp && compSet[target] {
						addEdge(fromComp, target, "infra_provisions", e.Path)
					}
				}
			}
		}
	}

	edges := make([]RelationshipEdge, 0, len(aggMap))
	for k, a := range aggMap {
		sort.Strings(a.samples)
		edges = append(edges, RelationshipEdge{
			ID:             k.from + "->" + k.to + ":" + k.kind,
			From:           k.from,
			To:             k.to,
			Kind:           k.kind,
			Recorded:       true,
			EvidenceCount:  a.count,
			EvidenceSample: a.samples,
		})
	}
	sort.Slice(edges, func(i, j int) bool {
		if edges[i].From != edges[j].From {
			return edges[i].From < edges[j].From
		}
		if edges[i].To != edges[j].To {
			return edges[i].To < edges[j].To
		}
		return edges[i].Kind < edges[j].Kind
	})
	for k := range specCitations {
		sort.Strings(specCitations[k])
	}
	cov.DependencyInputPartial = dependencyInputPartial
	cov.RecordedEdgeCount = len(edges)
	switch {
	case len(edges) > 0:
		cov.EdgeStatus = "recorded"
		cov.Disclosure = ""
	case cov.ParsedFiles == 0 || (len(cov.SupportedLanguages) == 0 && len(cov.UnsupportedLanguages) > 0):
		cov.EdgeStatus = "unsupported_extraction"
		cov.Disclosure = "No supported code-import languages found (" + strings.Join(cov.UnsupportedLanguages, ", ") + "); components shown without fabricated edges."
	default:
		cov.EdgeStatus = "none_recorded"
		cov.Disclosure = "Parsed " + itoa(cov.ParsedFiles) + " source/spec files; 0 cross-component static relationships recorded."
	}
	coverage.RecordedEdges = len(edges)
	return edges, specCitations, cov, coverage
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	neg := n < 0
	if neg {
		n = -n
	}
	var buf [20]byte
	i := len(buf)
	for n > 0 {
		i--
		buf[i] = byte('0' + n%10)
		n /= 10
	}
	if neg {
		i--
		buf[i] = '-'
	}
	return string(buf[i:])
}

func classifyImportEdgeKind(targetComp string) string {
	layer := ClassifyLayer(targetComp)
	switch layer {
	case "data":
		return "schema"
	case "interface":
		return "contract"
	case "governance":
		return "governance_boundary"
	default:
		return "import"
	}
}

func fileInspectPriority(p string) int {
	if p == "go.mod" || p == "Cargo.toml" || IsSpecFile(p) {
		return 0
	}
	if IsContractFile(p) {
		return 1
	}
	if strings.HasSuffix(p, "_test.go") || strings.HasPrefix(p, "tests/") {
		return 4
	}
	return 2
}

type territoryRect struct {
	X, Y, W, H           float64
	CentroidX, CentroidY float64
}

func computeContinuousLayout(unionIDs []string, peakMass map[string]float64) map[string]territoryRect {
	const (
		canvasW   = 1600.0
		padX      = 48.0
		padY      = 36.0
		bandGap   = 20.0
		cardGapX  = 16.0
		cardGapY  = 14.0
		minCardW  = 188.0
		maxCardW  = 290.0
		baseCardH = 88.0
	)

	byStratum := map[string][]string{}
	for _, cid := range unionIDs {
		layer := ClassifyLayer(cid)
		byStratum[layer] = append(byStratum[layer], cid)
	}
	for layer := range byStratum {
		sort.Strings(byStratum[layer])
	}

	out := make(map[string]territoryRect, len(unionIDs))
	usableW := canvasW - 2*padX
	curY := padY

	for _, layer := range stratumOrder {
		ids := byStratum[layer]
		if len(ids) == 0 {
			continue
		}

		widths := make([]float64, len(ids))
		heights := make([]float64, len(ids))
		for i, cid := range ids {
			m := peakMass[cid]
			if m < 1 {
				m = 1
			}
			norm := math.Min(1.0, math.Log1p(m)/math.Log1p(80.0))
			widths[i] = math.Round(minCardW + norm*(maxCardW-minCardW))
			heights[i] = math.Round(baseCardH + norm*24.0)
		}

		rowX := padX
		rowMaxH := 0.0
		for i, cid := range ids {
			w := widths[i]
			h := heights[i]
			if rowX > padX && rowX+w > padX+usableW {
				curY += rowMaxH + cardGapY
				rowX = padX
				rowMaxH = 0
			}
			out[cid] = territoryRect{
				X:         rowX,
				Y:         curY,
				W:         w,
				H:         h,
				CentroidX: math.Round((rowX+w/2)*10) / 10,
				CentroidY: math.Round((curY+h/2)*10) / 10,
			}
			rowX += w + cardGapX
			if h > rowMaxH {
				rowMaxH = h
			}
		}
		curY += rowMaxH + bandGap
	}

	return out
}
