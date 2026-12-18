package manifold

import (
	"bytes"
	"context"
	"fmt"
	"path"
	"regexp"
	"sort"
	"strings"
	"sync"
	"time"
)

const (
	CodebaseComponentDetailSchemaVersion = "darkmatter.codebase_component_detail.v1"
	CodebaseSymbolExtractorVersion       = "codebase.symbols.v1"

	maxComponentDetailCacheEntries = 128
	maxComponentDetailFiles        = 80
	maxSymbolsPerFile              = 64
	maxSymbolEdgesPerComponent     = 240
	maxFileEdgesPerComponent       = 240
)

type CodebaseSymbolNode struct {
	ID            string `json:"id"`
	Name          string `json:"name"`
	Kind          string `json:"kind"`
	Visibility    string `json:"visibility"`
	FilePath      string `json:"file_path"`
	Line          int    `json:"line"`
	SignatureHint string `json:"signature_hint,omitempty"`
	OwnerType     string `json:"owner_type,omitempty"`
}

type CodebaseFileDetail struct {
	FilePath         string               `json:"file_path"`
	BaseName         string               `json:"base_name"`
	CommittedBytes   int64                `json:"committed_bytes"`
	Language         string               `json:"language"`
	LineCount        int                  `json:"line_count"`
	Supported        bool                 `json:"supported"`
	Symbols          []CodebaseSymbolNode `json:"symbols"`
	TruncatedSymbols int                  `json:"truncated_symbols,omitempty"`
}

type CodebaseFileEdge struct {
	EdgeID      string `json:"edge_id"`
	FromFile    string `json:"from_file"`
	ToFile      string `json:"to_file"`
	Kind        string `json:"kind"`
	Basis       string `json:"basis"`
	EvidenceRef string `json:"evidence_ref"`
}

type CodebaseSymbolEdge struct {
	EdgeID       string `json:"edge_id"`
	FromSymbolID string `json:"from_symbol_id"`
	ToSymbolID   string `json:"to_symbol_id"`
	FromFile     string `json:"from_file"`
	ToFile       string `json:"to_file"`
	Kind         string `json:"kind"`
	Basis        string `json:"basis"`
	EvidenceRef  string `json:"evidence_ref"`
}

type CodebaseComponentDetailCoverage struct {
	TotalComponentFiles    int      `json:"total_component_files"`
	AnalyzedFiles          int      `json:"analyzed_files"`
	ExcludedBinaryFiles    int      `json:"excluded_binary_files"`
	ExcludedGeneratedFiles int      `json:"excluded_generated_files"`
	TruncatedFiles         int      `json:"truncated_files,omitempty"`
	SupportedLanguages     []string `json:"supported_languages"`
	UnsupportedFiles       []string `json:"unsupported_files,omitempty"`
	Disclosure             string   `json:"disclosure"`
}

type CodebaseComponentDetailResponse struct {
	Inventory bool   `json:"inventory,omitempty"`
	NextPath  string `json:"next_path,omitempty"`
	After     string `json:"after,omitempty"`

	SchemaVersion    string                          `json:"schema_version"`
	ExtractorVersion string                          `json:"extractor_version"`
	ReadOnly         bool                            `json:"read_only"`
	Repository       string                          `json:"repository"`
	RepoScope        string                          `json:"repo_scope"`
	ComponentID      string                          `json:"component_id"`
	ComponentName    string                          `json:"component_name"`
	Revision         CodebaseRevisionMeta            `json:"revision"`
	Files            []CodebaseFileDetail            `json:"files"`
	FileEdges        []CodebaseFileEdge              `json:"file_edges"`
	SymbolEdges      []CodebaseSymbolEdge            `json:"symbol_edges"`
	TotalSymbols     int                             `json:"total_symbols"`
	Coverage         CodebaseComponentDetailCoverage `json:"coverage"`
	CacheHit         bool                            `json:"cache_hit"`
	ComputeMs        float64                         `json:"compute_ms"`
}

type ComponentDetailOptions struct {
	Inventory     bool
	After         string
	ExactPath     string
	RepoRoot      string
	Rev           string
	ComponentID   string
	PinnedHeadSHA string
}

type cachedComponentDetail struct {
	Files        []CodebaseFileDetail
	FileEdges    []CodebaseFileEdge
	SymbolEdges  []CodebaseSymbolEdge
	TotalSymbols int
	Coverage     CodebaseComponentDetailCoverage
}

var (
	componentDetailCacheMu  sync.RWMutex
	componentDetailCache    = map[string]*cachedComponentDetail{}
	componentDetailCacheOrd []string

	goFuncDeclRe = regexp.MustCompile(`^func\s+(?:\(\s*[A-Za-z_][A-Za-z0-9_]*\s+\*?([A-Za-z_][A-Za-z0-9_]*)(?:\[[^\]]+\])?\s*\)\s+)?([A-Za-z_][A-Za-z0-9_]*)\s*(\([^)]*\).*)?$`)
	goTypeDeclRe = regexp.MustCompile(`^type\s+([A-Za-z_][A-Za-z0-9_]*)(?:\[[^\]]+\])?\s+(struct|interface|\S+)`)
	goConstVarRe = regexp.MustCompile(`^(?:const|var)\s+([A-Z][A-Za-z0-9_]{2,})\b`)

	rustFnDeclRe     = regexp.MustCompile(`^\s*(pub(?:\([^)]*\))?\s+)?(?:const\s+)?(?:unsafe\s+)?(?:async\s+)?fn\s+([A-Za-z_][A-Za-z0-9_]*)`)
	rustTypeDeclRe   = regexp.MustCompile(`^\s*(pub(?:\([^)]*\))?\s+)?(struct|trait|enum|type|mod)\s+([A-Za-z_][A-Za-z0-9_]*)`)
	rustConstDeclRe  = regexp.MustCompile(`^\s*(pub(?:\([^)]*\))?\s+)?(?:const|static)\s+([A-Z][A-Za-z0-9_]{2,})\s*:`)
	rustMacroDeclRe  = regexp.MustCompile(`^\s*macro_rules!\s+([A-Za-z_][A-Za-z0-9_]*)`)
	rustImplForRe    = regexp.MustCompile(`^\s*(?:unsafe\s+)?impl(?:<[^>]*>)?\s+([A-Za-z_][A-Za-z0-9_:]*)(?:<[^>]*>)?\s+for\s+([A-Za-z_][A-Za-z0-9_:]*)`)
	rustImplInherent = regexp.MustCompile(`^\s*(?:unsafe\s+)?impl(?:<[^>]*>)?\s+([A-Za-z_][A-Za-z0-9_]*)(?:<[^>]*>)?\s*(?:where|\{)`)
	rustUseLocalRe   = regexp.MustCompile(`^\s*(?:pub\s+)?use\s+(?:self|super|crate)(?:::[A-Za-z0-9_]+)*::([A-Za-z0-9_]+)`)

	jsFuncDeclRe  = regexp.MustCompile(`^\s*(export\s+(?:default\s+)?)?(?:async\s+)?function\s+([A-Za-z_$][A-Za-z0-9_$]*)`)
	jsClassDeclRe = regexp.MustCompile(`^\s*(export\s+(?:default\s+)?)?(?:abstract\s+)?class\s+([A-Za-z_$][A-Za-z0-9_$]*)(?:\s+extends\s+([A-Za-z_$][A-Za-z0-9_$]*))?(?:\s+implements\s+([A-Za-z_$][A-Za-z0-9_$,\s]*))?`)
	jsIfaceTypeRe = regexp.MustCompile(`^\s*(export\s+)?(interface|type)\s+([A-Za-z_$][A-Za-z0-9_$]*)(?:\s+extends\s+([A-Za-z_$][A-Za-z0-9_$,\s]*))?`)
	jsExportConst = regexp.MustCompile(`^\s*export\s+(const|let|var)\s+([A-Za-z_$][A-Za-z0-9_$]*)`)

	pyDefDeclRe   = regexp.MustCompile(`^(\s*)(?:async\s+)?def\s+([A-Za-z_][A-Za-z0-9_]*)\s*(\([^)]*\))?`)
	pyClassDeclRe = regexp.MustCompile(`^(\s*)class\s+([A-Za-z_][A-Za-z0-9_]*)(?:\(([^)]*)\))?\s*:`)
	pyRelImportRe = regexp.MustCompile(`^\s*from\s+\.+([A-Za-z0-9_.]*)\s+import\s+([A-Za-z0-9_,\s]+)`)

	mdHeadingRe = regexp.MustCompile(`^(#{1,3})\s+(.+?)\s*#*\s*$`)
	mdRelLinkRe = regexp.MustCompile(`\]\(([^)#:]+\.(?:md|go|rs|ts|tsx|js|mjs|py))(?:#[^)]*)?\)`)

	identTokenRe = regexp.MustCompile(`\b[A-Za-z_][A-Za-z0-9_]{2,}\b`)
)

func resetComponentDetailCache() {
	componentDetailCacheMu.Lock()
	componentDetailCache = map[string]*cachedComponentDetail{}
	componentDetailCacheOrd = nil
	componentDetailCacheMu.Unlock()
}

func getCachedComponentDetail(key string) (*cachedComponentDetail, bool) {
	componentDetailCacheMu.RLock()
	defer componentDetailCacheMu.RUnlock()
	v, ok := componentDetailCache[key]
	return v, ok
}

func putCachedComponentDetail(key string, val *cachedComponentDetail) {
	componentDetailCacheMu.Lock()
	defer componentDetailCacheMu.Unlock()
	if _, exists := componentDetailCache[key]; !exists {
		if len(componentDetailCacheOrd) >= maxComponentDetailCacheEntries {
			evict := componentDetailCacheOrd[0]
			componentDetailCacheOrd = componentDetailCacheOrd[1:]
			delete(componentDetailCache, evict)
		}
		componentDetailCacheOrd = append(componentDetailCacheOrd, key)
	}
	componentDetailCache[key] = val
}

func isSymbolSupportedLang(lang string) bool {
	switch lang {
	case "go", "rust", "javascript", "typescript", "python", "markdown":
		return true
	default:
		return false
	}
}

func cleanSignatureHint(line string, maxLen int) string {
	s := strings.TrimSpace(line)
	if idx := strings.Index(s, "{"); idx > 0 {
		s = strings.TrimSpace(s[:idx])
	}
	s = strings.Join(strings.Fields(s), " ")
	if len(s) > maxLen {
		return s[:maxLen-1] + "..."
	}
	return s
}

func makeSymbolID(filePath, kind, name string, line int) string {
	return fmt.Sprintf("%s::%s::%s:%d", filePath, kind, name, line)
}

func BuildCodebaseComponentDetail(ctx context.Context, opts ComponentDetailOptions) (CodebaseComponentDetailResponse, error) {
	t0 := time.Now()
	compID := strings.TrimSpace(opts.ComponentID)
	if compID == "" || !ValidateComponentParam(compID) {
		return CodebaseComponentDetailResponse{}, fmt.Errorf("invalid component id")
	}

	sp, err := loadCommitSpine(ctx, opts.RepoRoot, opts.PinnedHeadSHA)
	if err != nil {
		return CodebaseComponentDetailResponse{}, err
	}
	gr := newGitRunner(opts.RepoRoot)

	targetCommit := sp.AllCommits[len(sp.AllCommits)-1]
	r := strings.TrimSpace(opts.Rev)
	if r != "" && !strings.EqualFold(r, "HEAD") {
		if strings.EqualFold(r, "genesis") || strings.EqualFold(r, "anchor") {
			targetCommit = sp.AllCommits[0]
		} else if idx, ok := sp.IndexBySHA[r]; ok {
			targetCommit = sp.AllCommits[idx]
		} else {
			r, err := resolveHistoryPin(ctx, gr, r, sp.PinnedHeadSHA)
			if err != nil {
				return CodebaseComponentDetailResponse{}, err
			}
			metaOut, mErr := gr.run(ctx, "show", "-s", "--pretty=format:%H\x1f%T\x1f%P\x1f%cI\x1f%an\x1f%s", r)
			if mErr != nil {
				return CodebaseComponentDetailResponse{}, mErr
			}
			parts := strings.SplitN(strings.TrimSpace(string(metaOut)), "\x1f", 6)
			if len(parts) < 6 {
				return CodebaseComponentDetailResponse{}, fmt.Errorf("unable to parse commit metadata for %s", r)
			}
			sha := strings.TrimSpace(parts[0])
			if idx, ok := sp.IndexBySHA[sha]; ok {
				targetCommit = sp.AllCommits[idx]
			} else {
				parent := ""
				if pf := strings.Fields(parts[2]); len(pf) > 0 {
					parent = pf[0]
				}
				subj := strings.TrimSpace(parts[5])
				targetCommit = CodebaseCommitEntry{
					Index:     -1,
					SHA:       sha,
					ShortSHA:  shortSHA(sha),
					TreeSHA:   strings.TrimSpace(parts[1]),
					ParentSHA: parent,
					Timestamp: strings.TrimSpace(parts[3]),
					Author:    strings.TrimSpace(parts[4]),
					Subject:   subj,
					PRNumber:  parsePRNumber(subj),
				}
			}
		}
	}

	revMeta := CodebaseRevisionMeta{
		SHA:                targetCommit.SHA,
		ShortSHA:           targetCommit.ShortSHA,
		TreeSHA:            targetCommit.TreeSHA,
		ParentSHA:          targetCommit.ParentSHA,
		Timestamp:          targetCommit.Timestamp,
		Author:             targetCommit.Author,
		Subject:            targetCommit.Subject,
		PRNumber:           targetCommit.PRNumber,
		Index:              targetCommit.Index,
		GovernedCount:      len(sp.AllCommits),
		IsGenesis:          targetCommit.SHA == sp.Anchor.AnchorSHA,
		IsHead:             targetCommit.SHA == sp.PinnedHeadSHA,
		HistoricalReadOnly: targetCommit.SHA != sp.PinnedHeadSHA,
	}

	cacheKey := sp.RepoRoot + "|" + targetCommit.TreeSHA + "|" + compID + "|" + CodebaseSymbolExtractorVersion
	if hit, ok := getCachedComponentDetail(cacheKey); ok && !opts.Inventory {
		return CodebaseComponentDetailResponse{
			SchemaVersion:    CodebaseComponentDetailSchemaVersion,
			ExtractorVersion: CodebaseSymbolExtractorVersion,
			ReadOnly:         true,
			Repository:       sp.RepoName,
			RepoScope:        sp.RepoName,
			ComponentID:      compID,
			ComponentName:    ComponentLabel(compID),
			Revision:         revMeta,
			Files:            hit.Files,
			FileEdges:        hit.FileEdges,
			SymbolEdges:      hit.SymbolEdges,
			TotalSymbols:     hit.TotalSymbols,
			Coverage:         hit.Coverage,
			CacheHit:         true,
			ComputeMs:        float64(time.Since(t0).Microseconds()) / 1000.0,
		}, nil
	}

	entries, err := gr.listTreeAtCommit(ctx, targetCommit.SHA)
	if err != nil {
		return CodebaseComponentDetailResponse{}, err
	}

	var compEntries []treeEntry
	exclBinary := 0
	exclGen := 0
	totalCompFiles := 0

	for _, te := range entries {
		if isExcludedVendorPath(te.Path) {
			continue
		}
		if ComponentIDForPath(te.Path) != compID {
			continue
		}
		totalCompFiles++
		if isExcludedGeneratedPath(te.Path) {
			exclGen++
			continue
		}
		if isLikelyBinaryExt(te.Path) {
			exclBinary++
			continue
		}
		compEntries = append(compEntries, te)
	}

	if opts.Inventory {
		sort.Slice(compEntries, func(i, j int) bool { return compEntries[i].Path < compEntries[j].Path })
		page := CodebaseComponentDetailResponse{SchemaVersion: CodebaseComponentDetailSchemaVersion, Inventory: true, After: opts.After, ReadOnly: true, Repository: sp.RepoName, RepoScope: sp.RepoName, ComponentID: compID, Revision: revMeta, Files: []CodebaseFileDetail{}, Coverage: CodebaseComponentDetailCoverage{TotalComponentFiles: totalCompFiles, ExcludedBinaryFiles: exclBinary, ExcludedGeneratedFiles: exclGen, Disclosure: "Committed file inventory only. Generated and binary paths excluded."}}
		for _, te := range compEntries {
			if te.Path <= opts.After || (opts.ExactPath != "" && te.Path != opts.ExactPath) {
				continue
			}
			if len(page.Files) == 128 {
				page.NextPath = page.Files[len(page.Files)-1].FilePath
				break
			}
			page.Files = append(page.Files, CodebaseFileDetail{FilePath: te.Path})
		}
		return page, nil
	}

	sort.Slice(compEntries, func(i, j int) bool {
		if compEntries[i].Size != compEntries[j].Size {
			return compEntries[i].Size > compEntries[j].Size
		}
		return compEntries[i].Path < compEntries[j].Path
	})

	eligible := compEntries
	truncatedFiles := 0
	if len(compEntries) > maxComponentDetailFiles {
		truncatedFiles = len(compEntries) - maxComponentDetailFiles
		compEntries = compEntries[:maxComponentDetailFiles]
	}

	sort.Slice(compEntries, func(i, j int) bool {
		return compEntries[i].Path < compEntries[j].Path
	})

	specs := make([]string, 0, len(compEntries))
	for _, te := range compEntries {
		lang := DetectLanguage(te.Path)
		if isSymbolSupportedLang(lang) {
			specs = append(specs, targetCommit.SHA+":"+te.Path)
		}
	}

	var blobs map[string][]byte
	if len(specs) > 0 {
		blobs, err = gr.batchReadObjects(ctx, specs)
		if err != nil {
			return CodebaseComponentDetailResponse{}, err
		}
	} else {
		blobs = map[string][]byte{}
	}

	computed := extractComponentDetailFromBlobs(targetCommit.SHA, compEntries, eligible, blobs, totalCompFiles, exclBinary, exclGen, truncatedFiles)
	putCachedComponentDetail(cacheKey, computed)

	return CodebaseComponentDetailResponse{
		SchemaVersion:    CodebaseComponentDetailSchemaVersion,
		ExtractorVersion: CodebaseSymbolExtractorVersion,
		ReadOnly:         true,
		Repository:       sp.RepoName,
		RepoScope:        sp.RepoName,
		ComponentID:      compID,
		ComponentName:    ComponentLabel(compID),
		Revision:         revMeta,
		Files:            computed.Files,
		FileEdges:        computed.FileEdges,
		SymbolEdges:      computed.SymbolEdges,
		TotalSymbols:     computed.TotalSymbols,
		Coverage:         computed.Coverage,
		CacheHit:         false,
		ComputeMs:        float64(time.Since(t0).Microseconds()) / 1000.0,
	}, nil
}

type pendingSymEdge struct {
	fromSymID   string
	fromFile    string
	targetName  string
	kind        string
	basis       string
	evidenceRef string
}

type pendingFileEdge struct {
	fromFile    string
	toFile      string
	kind        string
	evidenceRef string
}

func extractComponentDetailFromBlobs(
	commitSHA string,
	compEntries, eligible []treeEntry,
	blobs map[string][]byte,
	totalCompFiles, exclBinary, exclGen, truncatedFiles int,
) *cachedComponentDetail {
	files := make([]CodebaseFileDetail, 0, len(compEntries))

	fileSet := make(map[string]bool, len(eligible))
	fileByStem := make(map[string][]string, len(eligible))
	for _, te := range eligible {
		fileSet[te.Path] = true
		base := path.Base(te.Path)
		stem := strings.TrimSuffix(base, path.Ext(base))
		fileByStem[stem] = append(fileByStem[stem], te.Path)
	}

	supportedLangSet := map[string]bool{}
	var unsupportedFiles []string
	var pendingSymEdges []pendingSymEdge
	var pendingFileEdges []pendingFileEdge
	rawTextByFile := map[string][]string{}

	for _, te := range compEntries {
		lang := DetectLanguage(te.Path)
		supported := isSymbolSupportedLang(lang)
		detail := CodebaseFileDetail{
			FilePath:       te.Path,
			BaseName:       path.Base(te.Path),
			CommittedBytes: te.Size,
			Language:       lang,
			Supported:      supported,
			Symbols:        []CodebaseSymbolNode{},
		}
		if !supported {
			unsupportedFiles = append(unsupportedFiles, te.Path)
			files = append(files, detail)
			continue
		}

		raw := blobs[commitSHA+":"+te.Path]

		if len(raw) > 0 && bytes.IndexByte(raw[:minInt(len(raw), 4096)], 0) >= 0 {
			exclBinary++
			delete(fileSet, te.Path)
			continue
		}
		supportedLangSet[lang] = true
		text := strings.ReplaceAll(string(raw), "\r\n", "\n")
		lines := strings.Split(text, "\n")
		detail.LineCount = len(lines)
		rawTextByFile[te.Path] = lines

		var syms []CodebaseSymbolNode
		switch lang {
		case "go":
			syms, pendingSymEdges = extractGoSymbols(te.Path, lines, pendingSymEdges)
		case "rust":
			syms, pendingSymEdges, pendingFileEdges = extractRustSymbols(te.Path, lines, fileSet, fileByStem, pendingSymEdges, pendingFileEdges)
		case "javascript", "typescript":
			syms, pendingSymEdges, pendingFileEdges = extractJSTSSymbols(te.Path, lines, fileSet, pendingSymEdges, pendingFileEdges)
		case "python":
			syms, pendingSymEdges, pendingFileEdges = extractPythonSymbols(te.Path, lines, fileSet, fileByStem, pendingSymEdges, pendingFileEdges)
		case "markdown":
			syms, pendingFileEdges = extractMarkdownSymbols(te.Path, lines, fileSet, pendingFileEdges)
		}

		if len(syms) > maxSymbolsPerFile {

			sort.SliceStable(syms, func(i, j int) bool {
				pi := symbolRank(syms[i])
				pj := symbolRank(syms[j])
				if pi != pj {
					return pi > pj
				}
				return syms[i].Line < syms[j].Line
			})
			detail.TruncatedSymbols = len(syms) - maxSymbolsPerFile
			syms = syms[:maxSymbolsPerFile]
			sort.Slice(syms, func(i, j int) bool {
				if syms[i].Line != syms[j].Line {
					return syms[i].Line < syms[j].Line
				}
				return syms[i].Name < syms[j].Name
			})
		}
		detail.Symbols = syms
		files = append(files, detail)
	}

	symbolByName := map[string]CodebaseSymbolNode{}
	symbolFileByID := map[string]string{}
	totalSymbols := 0
	for _, f := range files {
		totalSymbols += len(f.Symbols)
		for _, s := range f.Symbols {
			symbolFileByID[s.ID] = f.FilePath
			prev, exists := symbolByName[s.Name]
			if !exists || symbolRank(s) > symbolRank(prev) || (symbolRank(s) == symbolRank(prev) && s.ID < prev.ID) {
				symbolByName[s.Name] = s
			}
		}
	}

	symEdgeSeen := map[string]bool{}
	var symbolEdges []CodebaseSymbolEdge
	fileEdgeSeen := map[string]bool{}
	var fileEdges []CodebaseFileEdge

	addFileEdge := func(fromFile, toFile, kind, evRef string) {
		if fromFile == "" || toFile == "" || fromFile == toFile || !fileSet[fromFile] || !fileSet[toFile] {
			return
		}
		if len(fileEdges) >= maxFileEdgesPerComponent {
			return
		}
		eid := fmt.Sprintf("f:%s->%s:%s", fromFile, toFile, kind)
		if fileEdgeSeen[eid] {
			return
		}
		fileEdgeSeen[eid] = true
		fileEdges = append(fileEdges, CodebaseFileEdge{
			EdgeID:      eid,
			FromFile:    fromFile,
			ToFile:      toFile,
			Kind:        kind,
			Basis:       "static_import_or_type_ref",
			EvidenceRef: evRef,
		})
	}

	addSymbolEdge := func(fromID, toID, fromFile, toFile, kind, basis, evRef string) {
		if fromID == "" || toID == "" || fromID == toID {
			return
		}
		if len(symbolEdges) >= maxSymbolEdgesPerComponent {
			return
		}
		eid := fmt.Sprintf("s:%s->%s:%s", fromID, toID, kind)
		if symEdgeSeen[eid] {
			return
		}
		symEdgeSeen[eid] = true
		symbolEdges = append(symbolEdges, CodebaseSymbolEdge{
			EdgeID:       eid,
			FromSymbolID: fromID,
			ToSymbolID:   toID,
			FromFile:     fromFile,
			ToFile:       toFile,
			Kind:         kind,
			Basis:        basis,
			EvidenceRef:  evRef,
		})
	}

	for _, pe := range pendingFileEdges {
		addFileEdge(pe.fromFile, pe.toFile, pe.kind, pe.evidenceRef)
	}

	for _, se := range pendingSymEdges {
		target, ok := symbolByName[se.targetName]
		if !ok || target.ID == se.fromSymID {
			continue
		}
		addSymbolEdge(se.fromSymID, target.ID, se.fromFile, target.FilePath, se.kind, se.basis, se.evidenceRef)
		if se.fromFile != target.FilePath {
			addFileEdge(se.fromFile, target.FilePath, "static_type_ref", se.evidenceRef)
		}
	}

	typeSymbols := map[string]CodebaseSymbolNode{}
	for name, sym := range symbolByName {
		if len(name) < 4 || isGenericSymbol(name) {
			continue
		}
		if sym.Kind == "struct" || sym.Kind == "interface" || sym.Kind == "trait" || sym.Kind == "enum" || sym.Kind == "class" || sym.Kind == "type" {
			typeSymbols[name] = sym
		}
	}

	for _, f := range files {
		if !f.Supported || f.Language == "markdown" {
			continue
		}
		lines := rawTextByFile[f.FilePath]

		for _, sym := range f.Symbols {
			if sym.Line < 1 || sym.Line > len(lines) {
				continue
			}
			sigLine := lines[sym.Line-1]
			evRef := fmt.Sprintf("%s:%d", f.FilePath, sym.Line)
			for _, tok := range identTokenRe.FindAllString(sigLine, -1) {
				if tok == sym.Name || tok == sym.OwnerType {
					continue
				}
				if target, ok := typeSymbols[tok]; ok && target.ID != sym.ID {
					addSymbolEdge(sym.ID, target.ID, f.FilePath, target.FilePath, "type_ref", "static_import_or_type_ref", evRef)
					if f.FilePath != target.FilePath {
						addFileEdge(f.FilePath, target.FilePath, "static_type_ref", evRef)
					}
				}
			}
		}

		for idx, ln := range lines {
			trimmed := strings.TrimSpace(ln)
			if trimmed == "" || strings.HasPrefix(trimmed, "//") || strings.HasPrefix(trimmed, "#") || strings.HasPrefix(trimmed, "/*") || strings.HasPrefix(trimmed, "*") {
				continue
			}
			for _, tok := range identTokenRe.FindAllString(trimmed, -1) {
				target, ok := typeSymbols[tok]
				if !ok || target.FilePath == f.FilePath {
					continue
				}
				addFileEdge(f.FilePath, target.FilePath, "static_type_ref", fmt.Sprintf("%s:%d", f.FilePath, idx+1))
			}
		}
	}

	sort.Slice(fileEdges, func(i, j int) bool { return fileEdges[i].EdgeID < fileEdges[j].EdgeID })
	sort.Slice(symbolEdges, func(i, j int) bool { return symbolEdges[i].EdgeID < symbolEdges[j].EdgeID })
	sort.Strings(unsupportedFiles)
	supportedLangs := sortedKeys(supportedLangSet)

	disclosure := fmt.Sprintf(
		"Static syntax declarations and static import/type references extracted strictly from committed Git tree blobs (%d files, %d symbols). Dynamic runtime call graphs are never fabricated.",
		len(files),
		totalSymbols,
	)
	if len(unsupportedFiles) > 0 || exclBinary > 0 || exclGen > 0 || truncatedFiles > 0 {
		disclosure += fmt.Sprintf(
			" Excluded: %d binary, %d generated; %d unsupported text files; %d truncated.",
			exclBinary, exclGen, len(unsupportedFiles), truncatedFiles,
		)
	}

	return &cachedComponentDetail{
		Files:        files,
		FileEdges:    fileEdges,
		SymbolEdges:  symbolEdges,
		TotalSymbols: totalSymbols,
		Coverage: CodebaseComponentDetailCoverage{
			TotalComponentFiles:    totalCompFiles,
			AnalyzedFiles:          len(files) - len(unsupportedFiles),
			ExcludedBinaryFiles:    exclBinary,
			ExcludedGeneratedFiles: exclGen,
			TruncatedFiles:         truncatedFiles,
			SupportedLanguages:     supportedLangs,
			UnsupportedFiles:       unsupportedFiles,
			Disclosure:             disclosure,
		},
	}
}

func symbolRank(s CodebaseSymbolNode) int {
	r := 0
	if s.Visibility == "public" || s.Visibility == "exported" {
		r += 10
	}
	switch s.Kind {
	case "trait", "interface":
		r += 8
	case "struct", "class", "enum":
		r += 7
	case "type", "mod":
		r += 5
	case "func":
		r += 4
	case "method":
		r += 3
	case "heading":
		r += 4
	default:
		r += 1
	}
	return r
}

func isExportedGoIdent(name string) bool {
	if name == "" {
		return false
	}
	c := name[0]
	return c >= 'A' && c <= 'Z'
}

func extractGoSymbols(filePath string, lines []string, pending []pendingSymEdge) ([]CodebaseSymbolNode, []pendingSymEdge) {
	var syms []CodebaseSymbolNode
	inBlockComment := false
	for i, raw := range lines {
		lineNum := i + 1
		t := strings.TrimSpace(raw)
		if inBlockComment {
			if strings.Contains(t, "*/") {
				inBlockComment = false
			}
			continue
		}
		if strings.HasPrefix(t, "/*") {
			if !strings.Contains(t, "*/") {
				inBlockComment = true
			}
			continue
		}
		if t == "" || strings.HasPrefix(t, "//") {
			continue
		}

		if m := goTypeDeclRe.FindStringSubmatch(t); len(m) >= 3 {
			name := m[1]
			rawKind := m[2]
			kind := "type"
			if rawKind == "struct" {
				kind = "struct"
			} else if rawKind == "interface" {
				kind = "interface"
			}
			vis := "internal"
			if isExportedGoIdent(name) {
				vis = "exported"
			}
			syms = append(syms, CodebaseSymbolNode{
				ID:            makeSymbolID(filePath, kind, name, lineNum),
				Name:          name,
				Kind:          kind,
				Visibility:    vis,
				FilePath:      filePath,
				Line:          lineNum,
				SignatureHint: cleanSignatureHint(t, 88),
			})
			continue
		}

		if m := goFuncDeclRe.FindStringSubmatch(t); len(m) >= 3 {
			recv := strings.TrimSpace(m[1])
			name := m[2]
			kind := "func"
			if recv != "" {
				kind = "method"
			}
			vis := "internal"
			if isExportedGoIdent(name) {
				vis = "exported"
			}
			id := makeSymbolID(filePath, kind, name, lineNum)
			syms = append(syms, CodebaseSymbolNode{
				ID:            id,
				Name:          name,
				Kind:          kind,
				Visibility:    vis,
				FilePath:      filePath,
				Line:          lineNum,
				SignatureHint: cleanSignatureHint(t, 88),
				OwnerType:     recv,
			})
			if recv != "" {
				pending = append(pending, pendingSymEdge{
					fromSymID:   id,
					fromFile:    filePath,
					targetName:  recv,
					kind:        "method_of",
					basis:       "static_syntax_declaration",
					evidenceRef: fmt.Sprintf("%s:%d", filePath, lineNum),
				})
			}
			continue
		}

		if m := goConstVarRe.FindStringSubmatch(t); len(m) >= 2 {
			name := m[1]
			syms = append(syms, CodebaseSymbolNode{
				ID:            makeSymbolID(filePath, "const", name, lineNum),
				Name:          name,
				Kind:          "const",
				Visibility:    "exported",
				FilePath:      filePath,
				Line:          lineNum,
				SignatureHint: cleanSignatureHint(t, 88),
			})
		}
	}
	return syms, pending
}

func extractRustSymbols(
	filePath string,
	lines []string,
	fileSet map[string]bool,
	fileByStem map[string][]string,
	pendingSym []pendingSymEdge,
	pendingFile []pendingFileEdge,
) ([]CodebaseSymbolNode, []pendingSymEdge, []pendingFileEdge) {
	var syms []CodebaseSymbolNode
	curImplTarget := ""
	implBraceDepth := 0
	braceDepth := 0
	inBlockComment := false

	for i, raw := range lines {
		lineNum := i + 1
		t := strings.TrimSpace(raw)
		if inBlockComment {
			if strings.Contains(t, "*/") {
				inBlockComment = false
			}
			continue
		}
		if strings.HasPrefix(t, "/*") {
			if !strings.Contains(t, "*/") {
				inBlockComment = true
			}
			continue
		}
		if t == "" || strings.HasPrefix(t, "//") {
			continue
		}

		evRef := fmt.Sprintf("%s:%d", filePath, lineNum)

		if m := rustImplForRe.FindStringSubmatch(raw); len(m) >= 3 {
			traitParts := strings.Split(m[1], "::")
			targetParts := strings.Split(m[2], "::")
			traitName := traitParts[len(traitParts)-1]
			targetName := targetParts[len(targetParts)-1]
			curImplTarget = targetName
			implBraceDepth = braceDepth

			pendingSym = append(pendingSym, pendingSymEdge{
				fromSymID:   "__impl_lookup__:" + targetName,
				fromFile:    filePath,
				targetName:  traitName,
				kind:        "implements",
				basis:       "static_syntax_declaration",
				evidenceRef: evRef,
			})
		} else if m := rustImplInherent.FindStringSubmatch(raw); len(m) >= 2 {
			curImplTarget = m[1]
			implBraceDepth = braceDepth
		}

		if m := rustUseLocalRe.FindStringSubmatch(raw); len(m) >= 2 {
			stem := m[1]
			for _, cand := range fileByStem[stem] {
				if cand != filePath && fileSet[cand] {
					pendingFile = append(pendingFile, pendingFileEdge{
						fromFile:    filePath,
						toFile:      cand,
						kind:        "static_import",
						evidenceRef: evRef,
					})
				}
			}
		}

		if m := rustTypeDeclRe.FindStringSubmatch(raw); len(m) >= 4 {
			vis := "private"
			if strings.TrimSpace(m[1]) != "" {
				vis = "public"
			}
			kind := m[2]
			name := m[3]
			id := makeSymbolID(filePath, kind, name, lineNum)
			syms = append(syms, CodebaseSymbolNode{
				ID:            id,
				Name:          name,
				Kind:          kind,
				Visibility:    vis,
				FilePath:      filePath,
				Line:          lineNum,
				SignatureHint: cleanSignatureHint(t, 88),
			})
			if kind == "mod" {
				for _, cand := range fileByStem[name] {
					if cand != filePath && fileSet[cand] {
						pendingFile = append(pendingFile, pendingFileEdge{
							fromFile:    filePath,
							toFile:      cand,
							kind:        "static_import",
							evidenceRef: evRef,
						})
					}
				}
			}
		} else if m := rustFnDeclRe.FindStringSubmatch(raw); len(m) >= 3 {
			vis := "private"
			if strings.TrimSpace(m[1]) != "" {
				vis = "public"
			}
			name := m[2]
			kind := "func"
			owner := ""
			if curImplTarget != "" && braceDepth > implBraceDepth {
				kind = "method"
				owner = curImplTarget
			}
			id := makeSymbolID(filePath, kind, name, lineNum)
			syms = append(syms, CodebaseSymbolNode{
				ID:            id,
				Name:          name,
				Kind:          kind,
				Visibility:    vis,
				FilePath:      filePath,
				Line:          lineNum,
				SignatureHint: cleanSignatureHint(t, 88),
				OwnerType:     owner,
			})
			if owner != "" {
				pendingSym = append(pendingSym, pendingSymEdge{
					fromSymID:   id,
					fromFile:    filePath,
					targetName:  owner,
					kind:        "method_of",
					basis:       "static_syntax_declaration",
					evidenceRef: evRef,
				})
			}
		} else if m := rustConstDeclRe.FindStringSubmatch(raw); len(m) >= 3 {
			vis := "private"
			if strings.TrimSpace(m[1]) != "" {
				vis = "public"
			}
			name := m[2]
			syms = append(syms, CodebaseSymbolNode{
				ID:            makeSymbolID(filePath, "const", name, lineNum),
				Name:          name,
				Kind:          "const",
				Visibility:    vis,
				FilePath:      filePath,
				Line:          lineNum,
				SignatureHint: cleanSignatureHint(t, 88),
			})
		} else if m := rustMacroDeclRe.FindStringSubmatch(raw); len(m) >= 2 {
			name := m[1]
			syms = append(syms, CodebaseSymbolNode{
				ID:            makeSymbolID(filePath, "macro", name, lineNum),
				Name:          name,
				Kind:          "macro",
				Visibility:    "public",
				FilePath:      filePath,
				Line:          lineNum,
				SignatureHint: cleanSignatureHint(t, 88),
			})
		}

		braceDepth += strings.Count(t, "{") - strings.Count(t, "}")
		if braceDepth < 0 {
			braceDepth = 0
		}
		if curImplTarget != "" && braceDepth <= implBraceDepth && strings.Contains(t, "}") {
			curImplTarget = ""
		}
	}

	localTypeIDs := map[string]string{}
	for _, s := range syms {
		if s.Kind == "struct" || s.Kind == "enum" || s.Kind == "type" {
			localTypeIDs[s.Name] = s.ID
		}
	}
	resolved := make([]pendingSymEdge, 0, len(pendingSym))
	for _, pe := range pendingSym {
		if strings.HasPrefix(pe.fromSymID, "__impl_lookup__:") {
			tName := strings.TrimPrefix(pe.fromSymID, "__impl_lookup__:")
			if tid, ok := localTypeIDs[tName]; ok {
				pe.fromSymID = tid
				resolved = append(resolved, pe)
			}
			continue
		}
		resolved = append(resolved, pe)
	}
	return syms, resolved, pendingFile
}

func resolveJSRelativeImport(fromFile, spec string, fileSet map[string]bool) string {
	baseDir := path.Dir(fromFile)
	joined := path.Clean(path.Join(baseDir, spec))
	candidates := []string{
		joined,
		joined + ".js",
		joined + ".mjs",
		joined + ".ts",
		joined + ".tsx",
		joined + ".jsx",
		joined + "/index.js",
		joined + "/index.ts",
	}
	for _, c := range candidates {
		if fileSet[c] {
			return c
		}
	}
	return ""
}

func extractJSTSSymbols(
	filePath string,
	lines []string,
	fileSet map[string]bool,
	pendingSym []pendingSymEdge,
	pendingFile []pendingFileEdge,
) ([]CodebaseSymbolNode, []pendingSymEdge, []pendingFileEdge) {
	var syms []CodebaseSymbolNode
	inBlockComment := false
	for i, raw := range lines {
		lineNum := i + 1
		t := strings.TrimSpace(raw)
		if inBlockComment {
			if strings.Contains(t, "*/") {
				inBlockComment = false
			}
			continue
		}
		if strings.HasPrefix(t, "/*") {
			if !strings.Contains(t, "*/") {
				inBlockComment = true
			}
			continue
		}
		if t == "" || strings.HasPrefix(t, "//") {
			continue
		}
		evRef := fmt.Sprintf("%s:%d", filePath, lineNum)

		for _, im := range jsImportRe.FindAllStringSubmatch(raw, -1) {
			if len(im) >= 2 && (strings.HasPrefix(im[1], "./") || strings.HasPrefix(im[1], "../")) {
				if target := resolveJSRelativeImport(filePath, im[1], fileSet); target != "" {
					pendingFile = append(pendingFile, pendingFileEdge{
						fromFile:    filePath,
						toFile:      target,
						kind:        "static_import",
						evidenceRef: evRef,
					})
				}
			}
		}

		if m := jsClassDeclRe.FindStringSubmatch(raw); len(m) >= 3 {
			vis := "internal"
			if strings.TrimSpace(m[1]) != "" {
				vis = "exported"
			}
			name := m[2]
			id := makeSymbolID(filePath, "class", name, lineNum)
			syms = append(syms, CodebaseSymbolNode{
				ID:            id,
				Name:          name,
				Kind:          "class",
				Visibility:    vis,
				FilePath:      filePath,
				Line:          lineNum,
				SignatureHint: cleanSignatureHint(t, 88),
			})
			if ext := strings.TrimSpace(m[3]); ext != "" {
				pendingSym = append(pendingSym, pendingSymEdge{
					fromSymID:   id,
					fromFile:    filePath,
					targetName:  ext,
					kind:        "extends",
					basis:       "static_syntax_declaration",
					evidenceRef: evRef,
				})
			}
			if impls := strings.TrimSpace(m[4]); impls != "" {
				for _, part := range strings.Split(impls, ",") {
					iface := strings.TrimSpace(part)
					if iface != "" {
						pendingSym = append(pendingSym, pendingSymEdge{
							fromSymID:   id,
							fromFile:    filePath,
							targetName:  iface,
							kind:        "implements",
							basis:       "static_syntax_declaration",
							evidenceRef: evRef,
						})
					}
				}
			}
			continue
		}

		if m := jsIfaceTypeRe.FindStringSubmatch(raw); len(m) >= 4 {
			vis := "internal"
			if strings.TrimSpace(m[1]) != "" {
				vis = "exported"
			}
			kind := m[2]
			name := m[3]
			id := makeSymbolID(filePath, kind, name, lineNum)
			syms = append(syms, CodebaseSymbolNode{
				ID:            id,
				Name:          name,
				Kind:          kind,
				Visibility:    vis,
				FilePath:      filePath,
				Line:          lineNum,
				SignatureHint: cleanSignatureHint(t, 88),
			})
			if ext := strings.TrimSpace(m[4]); ext != "" {
				for _, part := range strings.Split(ext, ",") {
					base := strings.TrimSpace(part)
					if base != "" {
						pendingSym = append(pendingSym, pendingSymEdge{
							fromSymID:   id,
							fromFile:    filePath,
							targetName:  base,
							kind:        "extends",
							basis:       "static_syntax_declaration",
							evidenceRef: evRef,
						})
					}
				}
			}
			continue
		}

		if m := jsFuncDeclRe.FindStringSubmatch(raw); len(m) >= 3 {
			vis := "internal"
			if strings.TrimSpace(m[1]) != "" {
				vis = "exported"
			}
			name := m[2]
			syms = append(syms, CodebaseSymbolNode{
				ID:            makeSymbolID(filePath, "func", name, lineNum),
				Name:          name,
				Kind:          "func",
				Visibility:    vis,
				FilePath:      filePath,
				Line:          lineNum,
				SignatureHint: cleanSignatureHint(t, 88),
			})
			continue
		}

		if m := jsExportConst.FindStringSubmatch(raw); len(m) >= 3 {
			name := m[2]
			syms = append(syms, CodebaseSymbolNode{
				ID:            makeSymbolID(filePath, "const", name, lineNum),
				Name:          name,
				Kind:          "const",
				Visibility:    "exported",
				FilePath:      filePath,
				Line:          lineNum,
				SignatureHint: cleanSignatureHint(t, 88),
			})
		}
	}
	return syms, pendingSym, pendingFile
}

func extractPythonSymbols(
	filePath string,
	lines []string,
	fileSet map[string]bool,
	fileByStem map[string][]string,
	pendingSym []pendingSymEdge,
	pendingFile []pendingFileEdge,
) ([]CodebaseSymbolNode, []pendingSymEdge, []pendingFileEdge) {
	var syms []CodebaseSymbolNode
	curClass := ""
	curClassIndent := -1

	for i, raw := range lines {
		lineNum := i + 1
		t := strings.TrimSpace(raw)
		if t == "" || strings.HasPrefix(t, "#") {
			continue
		}
		evRef := fmt.Sprintf("%s:%d", filePath, lineNum)

		if m := pyRelImportRe.FindStringSubmatch(raw); len(m) >= 3 {
			mod := strings.TrimSpace(m[1])
			if mod != "" {
				parts := strings.Split(mod, ".")
				stem := parts[len(parts)-1]
				for _, cand := range fileByStem[stem] {
					if cand != filePath && fileSet[cand] {
						pendingFile = append(pendingFile, pendingFileEdge{
							fromFile:    filePath,
							toFile:      cand,
							kind:        "static_import",
							evidenceRef: evRef,
						})
					}
				}
			}
		}

		if m := pyClassDeclRe.FindStringSubmatch(raw); len(m) >= 3 {
			indent := len(m[1])
			name := m[2]
			curClass = name
			curClassIndent = indent
			vis := "public"
			if strings.HasPrefix(name, "_") {
				vis = "private"
			}
			id := makeSymbolID(filePath, "class", name, lineNum)
			syms = append(syms, CodebaseSymbolNode{
				ID:            id,
				Name:          name,
				Kind:          "class",
				Visibility:    vis,
				FilePath:      filePath,
				Line:          lineNum,
				SignatureHint: cleanSignatureHint(t, 88),
			})
			if bases := strings.TrimSpace(m[3]); bases != "" {
				for _, b := range strings.Split(bases, ",") {
					baseName := strings.TrimSpace(b)
					if baseName != "" && baseName != "object" {
						pendingSym = append(pendingSym, pendingSymEdge{
							fromSymID:   id,
							fromFile:    filePath,
							targetName:  baseName,
							kind:        "extends",
							basis:       "static_syntax_declaration",
							evidenceRef: evRef,
						})
					}
				}
			}
			continue
		}

		if m := pyDefDeclRe.FindStringSubmatch(raw); len(m) >= 3 {
			indent := len(m[1])
			name := m[2]
			if indent <= curClassIndent {
				curClass = ""
				curClassIndent = -1
			}
			vis := "public"
			if strings.HasPrefix(name, "_") {
				vis = "private"
			}
			kind := "func"
			owner := ""
			if curClass != "" && indent > curClassIndent {
				kind = "method"
				owner = curClass
			}
			id := makeSymbolID(filePath, kind, name, lineNum)
			syms = append(syms, CodebaseSymbolNode{
				ID:            id,
				Name:          name,
				Kind:          kind,
				Visibility:    vis,
				FilePath:      filePath,
				Line:          lineNum,
				SignatureHint: cleanSignatureHint(t, 88),
				OwnerType:     owner,
			})
			if owner != "" {
				pendingSym = append(pendingSym, pendingSymEdge{
					fromSymID:   id,
					fromFile:    filePath,
					targetName:  owner,
					kind:        "method_of",
					basis:       "static_syntax_declaration",
					evidenceRef: evRef,
				})
			}
		}
	}
	return syms, pendingSym, pendingFile
}

func extractMarkdownSymbols(
	filePath string,
	lines []string,
	fileSet map[string]bool,
	pendingFile []pendingFileEdge,
) ([]CodebaseSymbolNode, []pendingFileEdge) {
	var syms []CodebaseSymbolNode
	inFence := false
	baseDir := path.Dir(filePath)
	for i, raw := range lines {
		lineNum := i + 1
		t := strings.TrimSpace(raw)
		if strings.HasPrefix(t, "```") || strings.HasPrefix(t, "~~~") {
			inFence = !inFence
			continue
		}
		if inFence {
			continue
		}
		evRef := fmt.Sprintf("%s:%d", filePath, lineNum)

		if m := mdHeadingRe.FindStringSubmatch(t); len(m) >= 3 {
			title := strings.TrimSpace(m[2])
			if title != "" {
				syms = append(syms, CodebaseSymbolNode{
					ID:            makeSymbolID(filePath, "heading", title, lineNum),
					Name:          title,
					Kind:          "heading",
					Visibility:    "public",
					FilePath:      filePath,
					Line:          lineNum,
					SignatureHint: cleanSignatureHint(m[1]+" "+title, 88),
				})
			}
		}

		for _, lm := range mdRelLinkRe.FindAllStringSubmatch(raw, -1) {
			if len(lm) >= 2 {
				cand := path.Clean(path.Join(baseDir, lm[1]))
				if fileSet[cand] && cand != filePath {
					pendingFile = append(pendingFile, pendingFileEdge{
						fromFile:    filePath,
						toFile:      cand,
						kind:        "spec_ref",
						evidenceRef: evRef,
					})
				}
			}
		}
	}
	return syms, pendingFile
}
