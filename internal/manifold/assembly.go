package manifold

import (
	"bufio"
	"bytes"
	"context"
	"fmt"
	"math"
	"path"
	"regexp"
	"sort"
	"strings"
	"sync"
	"time"
)

const NonAtomicAssemblyNote = "Independently versioned repositories: each member is observed at its own accepted default-branch HEAD. This assembly is NOT a globally atomic cross-repository snapshot."

var (
	cargoPkgNameRe   = regexp.MustCompile(`(?m)^name\s*=\s*"([^"]+)"`)
	cargoPkgVerRe    = regexp.MustCompile(`(?m)^version\s*=\s*"([^"]+)"`)
	cargoDepInlineRe = regexp.MustCompile(`(?m)^([a-zA-Z0-9_-]+)\s*=\s*(?:"([^"]+)"|\{([^}]+)\})`)
	cargoFieldPkgRe  = regexp.MustCompile(`package\s*=\s*"([^"]+)"`)
	cargoFieldVerRe  = regexp.MustCompile(`(?:version|tag|branch)\s*=\s*"([^"]+)"`)
	sqlRPCDefRe      = regexp.MustCompile(`(?i)create\s+(?:or\s+replace\s+)?function\s+[a-zA-Z_][a-zA-Z0-9_]*\.([a-zA-Z0-9_]+_v[0-9]+)`)
)

var (
	knownCrossRepoCrates = []string{"dactyl-db", "decapod", "pincher", "amnion"}
	rpcReferenceRE = regexp.MustCompile(`(?:[.](?:rpc|call_rpc|invoke_rpc)[(][[:space:]]*|/rpc/|[[:space:]]rpc[[:space:]]*[:=][[:space:]]*)["']?([a-zA-Z][a-zA-Z0-9_]*_[a-zA-Z0-9_]+_v[0-9]+)\b`)
	knownProjectionSchemas = []string{
		"darkmatter.snapshot.v1",
		"darkmatter.manifold.v1",
		"darkmatter.structural_projection.v1",
		"manifold.overview.v1",
		"pincher.host.v1",
	}
)

type repoInspection struct {
	target        AssemblyRepoTarget
	repoName      string
	defaultBranch string
	defaultRef    string
	headSHA       string
	headTS        string
	primaryLang   string
	compCount     int
	edgeCount     int
	keySubsystems []string

	cargoPkgName string
	cargoPkgVer  string
	cargoDeps    map[string]string
	cargoLocked  map[string]string

	rpcProvided   map[string]string
	rpcConsumed   map[string]string
	edgeProvided  map[string]string
	edgeConsumed  map[string]string
	projProvided  map[string]string
	projConsumed  map[string]string
}

func (e *Engine) BuildAssembly(ctx context.Context, opts AssemblyOptions) (AssemblyResponse, error) {
	t0 := time.Now()

	allowedSet := map[string]bool{}
	enforceAllow := len(opts.AllowedRepos) > 0
	for _, id := range opts.AllowedRepos {
		if s := strings.TrimSpace(id); s != "" {
			allowedSet[strings.ToLower(s)] = true
		}
	}

	var authorizedTargets []AssemblyRepoTarget
	seenRoot := map[string]bool{}
	for _, tgt := range opts.Targets {
		if strings.TrimSpace(tgt.RepoRoot) == "" || seenRoot[tgt.RepoRoot] {
			continue
		}
		if enforceAllow && !allowedSet[strings.ToLower(tgt.ID)] {
			continue
		}
		seenRoot[tgt.RepoRoot] = true
		authorizedTargets = append(authorizedTargets, tgt)
	}
	sort.Slice(authorizedTargets, func(i, j int) bool {
		return authorizedTargets[i].ID < authorizedTargets[j].ID
	})

	inspectedSlots := make([]*repoInspection, len(authorizedTargets))
	var wg sync.WaitGroup
	for idx, tgt := range authorizedTargets {
		wg.Add(1)
		go func(i int, target AssemblyRepoTarget) {
			defer wg.Done()
			ri, err := e.inspectRepoCached(ctx, target)
			if err != nil {
				return
			}
			inspectedSlots[i] = ri
		}(idx, tgt)
	}
	wg.Wait()

	inspected := make([]*repoInspection, 0, len(authorizedTargets))
	keyParts := make([]string, 0, len(authorizedTargets))
	for _, ri := range inspectedSlots {
		if ri != nil {
			inspected = append(inspected, ri)
			keyParts = append(keyParts, ri.target.ID+"|"+ri.target.RepoRoot+"|"+ri.headSHA)
		}
	}
	asmKey := strings.Join(keyParts, ";")
	if e != nil && asmKey != "" {
		e.asmMu.RLock()
		if cached, ok := e.asmCache[asmKey]; ok {
			e.asmMu.RUnlock()
			cached.ComputeMs = math.Round(float64(time.Since(t0).Microseconds())/10.0) / 100.0
			return cached, nil
		}
		e.asmMu.RUnlock()
	}

	crateProvider := map[string]*repoInspection{}
	rpcProvider := map[string]*repoInspection{}
	edgeProvider := map[string]*repoInspection{}
	projProvider := map[string]*repoInspection{}

	for _, ri := range inspected {
		if ri.cargoPkgName != "" {
			crateProvider[ri.cargoPkgName] = ri
		}
		for rpc := range ri.rpcProvided {
			rpcProvider[rpc] = ri
		}
		for fn := range ri.edgeProvided {
			edgeProvider[fn] = ri
		}
		for sch := range ri.projProvided {
			projProvider[sch] = ri
		}
	}

	stubMap := map[string]AssemblyMember{}
	ensureStub := func(stubID, label, note string) string {
		if _, ok := stubMap[stubID]; !ok {
			stubMap[stubID] = AssemblyMember{
				RepoID:         stubID,
				Repository:     label,
				Status:         "external_or_unauthorized",
				ComponentCount: 0,
				EdgeCount:      0,
				BoundaryNote:   note,
			}
		}
		return stubID
	}

	var contracts []AssemblyContractEdge
	seenEdge := map[string]bool{}
	addContract := func(ed AssemblyContractEdge) {
		if ed.FromRepo == "" || ed.ToRepo == "" || ed.FromRepo == ed.ToRepo {
			return
		}
		if seenEdge[ed.ID] {
			return
		}
		seenEdge[ed.ID] = true
		contracts = append(contracts, ed)
	}

	for _, consumer := range inspected {
		for _, crateName := range knownCrossRepoCrates {
			decl, hasDecl := consumer.cargoDeps[crateName]
			resolved, hasLock := consumer.cargoLocked[crateName]
			if !hasDecl && !hasLock {
				continue
			}
			if consumer.cargoPkgName == crateName {
				continue
			}
			if prov, ok := crateProvider[crateName]; ok && prov.target.ID != consumer.target.ID {
				drift := prov.cargoPkgVer != "" && resolved != "" && prov.cargoPkgVer != resolved
				addContract(AssemblyContractEdge{
					ID:                 fmt.Sprintf("cargo:%s->%s:%s", consumer.target.ID, prov.target.ID, crateName),
					FromRepo:           consumer.target.ID,
					ToRepo:             prov.target.ID,
					Kind:               "cargo_dependency",
					ContractName:       crateName,
					Recorded:           true,
					DeclaredConstraint: decl,
					ResolvedVersion:    resolved,
					TargetHeadVersion:  prov.cargoPkgVer,
					VersionDrift:       drift,
					TargetAuthorized:   true,
					ConsumerEvidence:   nonEmptySlice(ifStr(hasDecl, "Cargo.toml"), ifStr(hasLock, "Cargo.lock")),
					ProviderEvidence:   []string{"Cargo.toml (" + crateName + " " + prov.cargoPkgVer + ")"},
				})
			} else {
				stubID := ensureStub("external:"+crateName, "external/"+crateName, "Referenced crate provider is outside the authorized repository set; internal topology is hidden.")
				addContract(AssemblyContractEdge{
					ID:                 fmt.Sprintf("cargo:%s->%s:%s", consumer.target.ID, stubID, crateName),
					FromRepo:           consumer.target.ID,
					ToRepo:             stubID,
					Kind:               "cargo_dependency",
					ContractName:       crateName,
					Recorded:           true,
					DeclaredConstraint: decl,
					ResolvedVersion:    resolved,
					TargetAuthorized:   false,
					ConsumerEvidence:   nonEmptySlice(ifStr(hasDecl, "Cargo.toml"), ifStr(hasLock, "Cargo.lock")),
				})
			}
		}
	}

	for _, consumer := range inspected {
		byProv := map[string][]string{}
		byProvConsFiles := map[string][]string{}
		byProvFiles := map[string][]string{}
		var unauthRPCs []string
		var unauthFiles []string

		for _, rpc := range sortedKeysStrMap(consumer.rpcConsumed) {
			cFile := consumer.rpcConsumed[rpc]
			if _, selfProvides := consumer.rpcProvided[rpc]; selfProvides {
				continue
			}
			if prov, ok := rpcProvider[rpc]; ok && prov.target.ID != consumer.target.ID {
				pid := prov.target.ID
				byProv[pid] = append(byProv[pid], rpc)
				byProvConsFiles[pid] = appendUniqueStr(byProvConsFiles[pid], cFile)
				byProvFiles[pid] = appendUniqueStr(byProvFiles[pid], prov.rpcProvided[rpc])
			} else {
				unauthRPCs = append(unauthRPCs, rpc)
				unauthFiles = appendUniqueStr(unauthFiles, cFile)
			}
		}

		for _, pid := range sortedKeysSliceMap(byProv) {
			rpcs := byProv[pid]
			addContract(AssemblyContractEdge{
				ID:               fmt.Sprintf("rpc:%s->%s", consumer.target.ID, pid),
				FromRepo:         consumer.target.ID,
				ToRepo:           pid,
				Kind:             "rpc_contract",
				ContractName:     strings.Join(rpcs[:minInt(4, len(rpcs))], ", "),
				Recorded:         true,
				TargetAuthorized: true,
				ConsumerEvidence: capSlice(byProvConsFiles[pid], 4),
				ProviderEvidence: capSlice(byProvFiles[pid], 4),
			})
		}
		if len(unauthRPCs) > 0 {
			stubID := ensureStub("external:rpc-provider", "external/rpc-provider", "Referenced PostgreSQL RPC provider is outside the authorized repository set; internal topology is hidden.")
			addContract(AssemblyContractEdge{
				ID:               fmt.Sprintf("rpc:%s->%s", consumer.target.ID, stubID),
				FromRepo:         consumer.target.ID,
				ToRepo:           stubID,
				Kind:             "rpc_contract",
				ContractName:     strings.Join(unauthRPCs[:minInt(4, len(unauthRPCs))], ", "),
				Recorded:         true,
				TargetAuthorized: false,
				ConsumerEvidence: capSlice(unauthFiles, 4),
			})
		}
	}

	for _, consumer := range inspected {
		byProv := map[string][]string{}
		byProvCons := map[string][]string{}
		byProvFiles := map[string][]string{}
		for _, fn := range sortedKeysStrMap(consumer.edgeConsumed) {
			if _, self := consumer.edgeProvided[fn]; self {
				continue
			}
			if prov, ok := edgeProvider[fn]; ok && prov.target.ID != consumer.target.ID {
				pid := prov.target.ID
				byProv[pid] = append(byProv[pid], "/functions/v1/"+fn)
				byProvCons[pid] = appendUniqueStr(byProvCons[pid], consumer.edgeConsumed[fn])
				byProvFiles[pid] = appendUniqueStr(byProvFiles[pid], prov.edgeProvided[fn])
			}
		}
		for _, pid := range sortedKeysSliceMap(byProv) {
			addContract(AssemblyContractEdge{
				ID:               fmt.Sprintf("edge:%s->%s", consumer.target.ID, pid),
				FromRepo:         consumer.target.ID,
				ToRepo:           pid,
				Kind:             "edge_http_contract",
				ContractName:     strings.Join(byProv[pid], ", "),
				Recorded:         true,
				TargetAuthorized: true,
				ConsumerEvidence: capSlice(byProvCons[pid], 4),
				ProviderEvidence: capSlice(byProvFiles[pid], 4),
			})
		}
	}

	for _, consumer := range inspected {
		byProv := map[string][]string{}
		byProvCons := map[string][]string{}
		byProvFiles := map[string][]string{}
		var unauthSchemas []string
		var unauthFiles []string
		for _, sch := range sortedKeysStrMap(consumer.projConsumed) {
			if _, self := consumer.projProvided[sch]; self {
				continue
			}
			if prov, ok := projProvider[sch]; ok && prov.target.ID != consumer.target.ID {
				pid := prov.target.ID
				byProv[pid] = append(byProv[pid], sch)
				byProvCons[pid] = appendUniqueStr(byProvCons[pid], consumer.projConsumed[sch])
				byProvFiles[pid] = appendUniqueStr(byProvFiles[pid], prov.projProvided[sch])
			} else {
				unauthSchemas = append(unauthSchemas, sch)
				unauthFiles = appendUniqueStr(unauthFiles, consumer.projConsumed[sch])
			}
		}
		for _, pid := range sortedKeysSliceMap(byProv) {
			addContract(AssemblyContractEdge{
				ID:               fmt.Sprintf("proj:%s->%s", consumer.target.ID, pid),
				FromRepo:         consumer.target.ID,
				ToRepo:           pid,
				Kind:             "projection_contract",
				ContractName:     strings.Join(byProv[pid], ", "),
				Recorded:         true,
				TargetAuthorized: true,
				ConsumerEvidence: capSlice(byProvCons[pid], 4),
				ProviderEvidence: capSlice(byProvFiles[pid], 4),
			})
		}
		if len(unauthSchemas) > 0 {
			stubID := ensureStub("external:projection-schema", "external/darkmatter-contract", "Referenced projection schema owner is outside the authorized repository set; internal topology is hidden.")
			addContract(AssemblyContractEdge{
				ID:               fmt.Sprintf("proj:%s->%s", consumer.target.ID, stubID),
				FromRepo:         consumer.target.ID,
				ToRepo:           stubID,
				Kind:             "projection_contract",
				ContractName:     strings.Join(unauthSchemas, ", "),
				Recorded:         true,
				TargetAuthorized: false,
				ConsumerEvidence: capSlice(unauthFiles, 4),
			})
		}
	}

	members := make([]AssemblyMember, 0, len(inspected)+len(stubMap))
	for _, ri := range inspected {
		members = append(members, AssemblyMember{
			RepoID:         ri.target.ID,
			Repository:     ri.repoName,
			Status:         "authorized",
			DefaultBranch:  ri.defaultBranch,
			HeadSHA:        ri.headSHA,
			ShortSHA:       shortSHA(ri.headSHA),
			HeadTimestamp:  ri.headTS,
			PrimaryLang:    ri.primaryLang,
			ComponentCount: ri.compCount,
			EdgeCount:      ri.edgeCount,
			KeySubsystems:  ri.keySubsystems,
		})
	}
	stubKeys := make([]string, 0, len(stubMap))
	for k := range stubMap {
		stubKeys = append(stubKeys, k)
	}
	sort.Strings(stubKeys)
	for _, k := range stubKeys {
		members = append(members, stubMap[k])
	}

	layoutAssemblyMembers(members)
	sort.Slice(contracts, func(i, j int) bool {
		return contracts[i].ID < contracts[j].ID
	})
	if contracts == nil {
		contracts = []AssemblyContractEdge{}
	}

	resp := AssemblyResponse{
		SchemaVersion:        AssemblySchemaVersion,
		GeneratedAt:          time.Now().UTC().Format(time.RFC3339),
		ReadOnly:             true,
		AtomicGlobalSnapshot: false,
		SnapshotBoundaryNote: NonAtomicAssemblyNote,
		ObservedRevisionSet:  members,
		CrossRepoContracts:   contracts,
		ComputeMs:            math.Round(float64(time.Since(t0).Microseconds())/10.0) / 100.0,
	}
	if e != nil && asmKey != "" {
		e.asmMu.Lock()
		if e.asmCache == nil {
			e.asmCache = make(map[string]AssemblyResponse)
		}
		if _, exists := e.asmCache[asmKey]; !exists {
			if len(e.asmOrder) >= maxCachedAssemblies {
				evict := e.asmOrder[0]
				e.asmOrder = e.asmOrder[1:]
				delete(e.asmCache, evict)
			}
			e.asmOrder = append(e.asmOrder, asmKey)
		}
		e.asmCache[asmKey] = resp
		e.asmMu.Unlock()
	}
	return resp, nil
}

func (e *Engine) inspectRepoCached(ctx context.Context, tgt AssemblyRepoTarget) (*repoInspection, error) {
	gr := newGitRunner(tgt.RepoRoot)
	dispBranch, defRef, headSHA, err := gr.detectDefaultBranch(ctx)
	if err != nil {
		return nil, err
	}
	cacheKey := tgt.ID + "|" + tgt.RepoRoot + "|" + dispBranch + "|" + headSHA
	if e != nil {
		e.asmMu.RLock()
		if cached, ok := e.inspCache[cacheKey]; ok {
			e.asmMu.RUnlock()
			return cached, nil
		}
		e.asmMu.RUnlock()
	}
	ri, err := inspectRepoForAssemblyAt(ctx, gr, tgt, dispBranch, defRef, headSHA)
	if err != nil {
		return nil, err
	}
	if e != nil {
		e.asmMu.Lock()
		if e.inspCache == nil {
			e.inspCache = make(map[string]*repoInspection)
		}
		if _, exists := e.inspCache[cacheKey]; !exists {
			if len(e.inspOrder) >= maxCachedAssemblies {
				evict := e.inspOrder[0]
				e.inspOrder = e.inspOrder[1:]
				delete(e.inspCache, evict)
			}
			e.inspOrder = append(e.inspOrder, cacheKey)
		}
		e.inspCache[cacheKey] = ri
		e.asmMu.Unlock()
	}
	return ri, nil
}

func inspectRepoForAssemblyAt(ctx context.Context, gr *gitRunner, tgt AssemblyRepoTarget, dispBranch, defRef, headSHA string) (*repoInspection, error) {
	headTS := ""
	if out, err := gr.run(ctx, "show", "-s", "--format=%cI", headSHA); err == nil {
		headTS = strings.TrimSpace(string(out))
	}
	entries, err := gr.listTreeAtCommit(ctx, headSHA)
	if err != nil {
		return nil, err
	}

	compFiles := map[string]int{}
	langCounts := map[string]int{}
	edgeProvided := map[string]string{}
	hasCargoToml := false
	hasCargoLock := false

	for _, e := range entries {
		cid := ComponentIDForPath(e.Path)
		compFiles[cid]++
		l := DetectLanguage(e.Path)
		if l != "other" && l != "markdown" && l != "config" {
			langCounts[l]++
		}
		if e.Path == "Cargo.toml" {
			hasCargoToml = true
		}
		if e.Path == "Cargo.lock" {
			hasCargoLock = true
		}
		if strings.HasPrefix(e.Path, "supabase/functions/") {
			parts := strings.Split(e.Path, "/")
			if len(parts) >= 4 && !strings.HasPrefix(parts[2], "_") {
				edgeProvided[parts[2]] = "supabase/functions/" + parts[2]
			}
		}
	}

	type compRank struct {
		id string
		n  int
	}
	ranks := make([]compRank, 0, len(compFiles))
	for id, n := range compFiles {
		ranks = append(ranks, compRank{id: id, n: n})
	}
	sort.Slice(ranks, func(i, j int) bool {
		if ranks[i].n != ranks[j].n {
			return ranks[i].n > ranks[j].n
		}
		return ranks[i].id < ranks[j].id
	})
	keySubs := make([]string, 0, minInt(5, len(ranks)))
	for i := 0; i < len(ranks) && i < 5; i++ {
		keySubs = append(keySubs, ranks[i].id)
	}

	compSet := make(map[string]bool, len(compFiles))
	for cid := range compFiles {
		compSet[cid] = true
	}
	edges, _, _, _ := extractRecordedEdges(ctx, gr, headSHA, entries, compSet)

	ri := &repoInspection{
		target:        tgt,
		repoName:      gr.detectRepoName(ctx),
		defaultBranch: dispBranch,
		defaultRef:    defRef,
		headSHA:       headSHA,
		headTS:        headTS,
		primaryLang:   dominantLang(langCounts),
		compCount:     len(compFiles),
		edgeCount:     len(edges),
		keySubsystems: keySubs,
		cargoDeps:     map[string]string{},
		cargoLocked:   map[string]string{},
		rpcProvided:   map[string]string{},
		rpcConsumed:   map[string]string{},
		edgeProvided:  edgeProvided,
		edgeConsumed:  map[string]string{},
		projProvided:  map[string]string{},
		projConsumed:  map[string]string{},
	}

	var batchSpecs []string
	if hasCargoToml {
		batchSpecs = append(batchSpecs, headSHA+":Cargo.toml")
	}
	if hasCargoLock {
		batchSpecs = append(batchSpecs, headSHA+":Cargo.lock")
	}
	if len(batchSpecs) > 0 {
		blobs, _ := gr.batchReadObjects(ctx, batchSpecs)
		if rawToml, ok := blobs[headSHA+":Cargo.toml"]; ok {
			parseCargoToml(string(rawToml), ri)
		}
		if rawLock, ok := blobs[headSHA+":Cargo.lock"]; ok {
			parseCargoLock(string(rawLock), ri)
		}
	}

	scanAssemblyGitGrep(ctx, gr, headSHA, ri)

	return ri, nil
}

func parseCargoToml(raw string, ri *repoInspection) {

	pkgIdx := strings.Index(raw, "[package]")
	if pkgIdx != -1 {
		rest := raw[pkgIdx+len("[package]"):]
		if nextSec := strings.Index(rest, "\n["); nextSec != -1 {
			rest = rest[:nextSec]
		}
		if m := cargoPkgNameRe.FindStringSubmatch(rest); len(m) == 2 {
			ri.cargoPkgName = m[1]
		}
		if m := cargoPkgVerRe.FindStringSubmatch(rest); len(m) == 2 {
			ri.cargoPkgVer = m[1]
		}
	}

	depIdx := strings.Index(raw, "[dependencies]")
	if depIdx != -1 {
		rest := raw[depIdx+len("[dependencies]"):]
		if nextSec := strings.Index(rest, "\n["); nextSec != -1 {
			rest = rest[:nextSec]
		}
		for _, m := range cargoDepInlineRe.FindAllStringSubmatch(rest, 120) {
			depKey := m[1]
			ver := m[2]
			if ver == "" && m[3] != "" {
				body := m[3]
				if pm := cargoFieldPkgRe.FindStringSubmatch(body); len(pm) == 2 {
					depKey = pm[1]
				}
				if vm := cargoFieldVerRe.FindStringSubmatch(body); len(vm) == 2 {
					ver = vm[1]
				} else if strings.Contains(body, "git") || strings.Contains(body, "path") {
					ver = "git/path"
				}
			}
			if depKey != "" && ver != "" {
				ri.cargoDeps[depKey] = ver
			}
		}
	}
}

func parseCargoLock(raw string, ri *repoInspection) {
	blocks := strings.Split(raw, "[[package]]")
	for _, blk := range blocks[1:] {
		nm := cargoPkgNameRe.FindStringSubmatch(blk)
		vm := cargoPkgVerRe.FindStringSubmatch(blk)
		if len(nm) == 2 && len(vm) == 2 {
			ri.cargoLocked[nm[1]] = vm[1]
		}
	}
}

func scanAssemblyGitGrep(ctx context.Context, gr *gitRunner, headSHA string, ri *repoInspection) {

	if out, err := gr.run(ctx, "grep", "-n", "-E", `CREATE (OR REPLACE )?FUNCTION [a-zA-Z_][a-zA-Z0-9_]*\.[a-zA-Z0-9_]+_v[0-9]+`, headSHA, "--", "*.sql"); err == nil {
		sc := bufio.NewScanner(bytes.NewReader(out))
		for sc.Scan() {
			line := sc.Text()
			filePath := grepLineFile(line, headSHA)
			if m := sqlRPCDefRe.FindStringSubmatch(line); len(m) == 2 {
				rpc := strings.ToLower(m[1])
				if _, ok := ri.rpcProvided[rpc]; !ok {
					ri.rpcProvided[rpc] = filePath
				}
			}
		}
	}

	rpcPat := `[a-zA-Z][a-zA-Z0-9_]*_[a-zA-Z0-9_]+_v[0-9]+`
	if out, err := gr.run(ctx, "grep", "-n", "-E", rpcPat, headSHA, "--", "*.rs", "*.go", "*.ts", "*.js", "*.mjs"); err == nil {
		sc := bufio.NewScanner(bytes.NewReader(out))
		for sc.Scan() {
			line := sc.Text()
			filePath := grepLineFile(line, headSHA)
			if strings.HasSuffix(filePath, "_test.go") {
				continue
			}
			for _, match := range rpcReferenceRE.FindAllStringSubmatch(line, -1) {
				rpc := strings.ToLower(match[1])
				if _, ok := ri.rpcConsumed[rpc]; !ok {
					ri.rpcConsumed[rpc] = filePath
				}
			}
		}
	}

	if out, err := gr.run(ctx, "grep", "-n", "-E", `functions/v1/[a-zA-Z0-9_-]+|decapod-onboarding`, headSHA, "--", "*.rs", "*.go", "*.ts", "*.js", "*.mjs"); err == nil {
		fnRe := regexp.MustCompile(`functions/v1/([a-zA-Z0-9_-]+)`)
		sc := bufio.NewScanner(bytes.NewReader(out))
		for sc.Scan() {
			line := sc.Text()
			filePath := grepLineFile(line, headSHA)
			if strings.HasPrefix(filePath, "supabase/functions/") {
				continue
			}
			if m := fnRe.FindStringSubmatch(line); len(m) == 2 {
				if _, ok := ri.edgeConsumed[m[1]]; !ok {
					ri.edgeConsumed[m[1]] = filePath
				}
			} else if strings.Contains(line, "decapod-onboarding") {
				if _, ok := ri.edgeConsumed["decapod-onboarding"]; !ok {
					ri.edgeConsumed["decapod-onboarding"] = filePath
				}
			}
		}
	}

	projPat := strings.Join(knownProjectionSchemas, "|")
	isDarkmatterRepo := strings.EqualFold(path.Base(ri.repoName), "darkmatter") || strings.EqualFold(ri.target.ID, "darkmatter")
	isPincherRepo := strings.EqualFold(path.Base(ri.repoName), "pincher") || strings.EqualFold(ri.target.ID, "pincher")
	if out, err := gr.run(ctx, "grep", "-n", "-E", projPat, headSHA, "--", "*.go", "*.js", "*.mjs", "*.ts", "*.rs"); err == nil {
		sc := bufio.NewScanner(bytes.NewReader(out))
		for sc.Scan() {
			line := sc.Text()
			filePath := grepLineFile(line, headSHA)
			if strings.HasSuffix(filePath, "_test.go") || strings.HasSuffix(filePath, ".test.mjs") {
				continue
			}
			for _, sch := range knownProjectionSchemas {
				if strings.Contains(line, sch) {
					isOwner := (sch == "pincher.host.v1" && isPincherRepo) || (sch != "pincher.host.v1" && isDarkmatterRepo)
					if isOwner {
						if _, ok := ri.projProvided[sch]; !ok {
							ri.projProvided[sch] = filePath
						}
					} else {
						if _, ok := ri.projConsumed[sch]; !ok {
							ri.projConsumed[sch] = filePath
						}
					}
				}
			}
		}
	}
}

func grepLineFile(line, headSHA string) string {
	trimmed := strings.TrimPrefix(line, headSHA+":")
	if idx := strings.IndexByte(trimmed, ':'); idx != -1 {
		return trimmed[:idx]
	}
	return trimmed
}

func layoutAssemblyMembers(members []AssemblyMember) {
	if len(members) == 0 {
		return
	}
	const (
		cardW = 310.0
		cardH = 144.0
		gapX  = 240.0
		gapY  = 160.0
		padX  = 60.0
		padY  = 56.0
	)

	var authIdx, stubIdx []int
	for i := range members {
		if members[i].Status == "authorized" {
			authIdx = append(authIdx, i)
		} else {
			stubIdx = append(stubIdx, i)
		}
	}
	cols := 2
	if len(authIdx) >= 5 {
		cols = 3
	}
	maxY := padY
	for k, idx := range authIdx {
		c := k % cols
		r := k / cols
		x := padX + float64(c)*(cardW+gapX)
		y := padY + float64(r)*(cardH+gapY)
		members[idx].X = x
		members[idx].Y = y
		members[idx].W = cardW
		members[idx].H = cardH
		members[idx].CentroidX = x + cardW/2
		members[idx].CentroidY = y + cardH/2
		if y+cardH > maxY {
			maxY = y + cardH
		}
	}
	stubY := maxY + 90.0
	for k, idx := range stubIdx {
		x := padX + float64(k)*(cardW+gapX)
		members[idx].X = x
		members[idx].Y = stubY
		members[idx].W = cardW
		members[idx].H = 116.0
		members[idx].CentroidX = x + cardW/2
		members[idx].CentroidY = stubY + 58.0
	}
}

func sortedKeysStrMap(m map[string]string) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

func appendUniqueStr(list []string, v string) []string {
	if v == "" {
		return list
	}
	for _, x := range list {
		if x == v {
			return list
		}
	}
	return append(list, v)
}

func capSlice(list []string, max int) []string {
	if len(list) <= max {
		return list
	}
	return list[:max]
}

func ifStr(cond bool, val string) string {
	if cond {
		return val
	}
	return ""
}

func nonEmptySlice(vals ...string) []string {
	var out []string
	for _, v := range vals {
		if v != "" {
			out = append(out, v)
		}
	}
	return out
}
