package manifold

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"path"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
)

const (
	maxCachedWindows    = 16
	maxCachedAssemblies = 32
)

type Engine struct {
	mu    sync.RWMutex
	cache map[string]*windowCache
	order []string

	windowSF   SingleflightGroup[*windowCache]
	manifoldSF SingleflightGroup[ManifoldResponse]

	asmMu     sync.RWMutex
	inspCache map[string]*repoInspection
	inspOrder []string
	asmCache  map[string]AssemblyResponse
	asmOrder  []string
}

func NewEngine() *Engine {
	return &Engine{
		cache:     make(map[string]*windowCache),
		inspCache: make(map[string]*repoInspection),
		asmCache:  make(map[string]AssemblyResponse),
	}
}

type revSnapshot struct {
	Entries                []treeEntry
	CompFiles              map[string][]treeEntry
	CompLines              map[string]int
	CompMass               map[string]float64
	CompLang               map[string]string
	Edges                  []RelationshipEdge
	SpecCitations          map[string][]string
	Coverage               ExtractionCoverage
	RelationshipExtraction RelationshipExtraction
}

type windowCache struct {
	repoName      string
	repoDigest    string
	defaultBranch string
	defaultRef    string
	headSHA       string
	totalRevs     int
	nextCursor    string
	rawRevs       []rawRevision
	revisions     []RevisionNode
	revBySHA      map[string]int
	unionIDs      []string
	layout        map[string]territoryRect
	graphLayout   map[string]graphCoord
	spatialMeta   *SpatialGraphMeta
	birthRev      map[string]string
	lastChangeRev map[string]string
	transformCnt  map[string]int
	recentChurn   map[string]int
	semShiftRevs  map[string][]string
	semDriftScore map[string]float64
	contractHits  map[string]int
	correspond    []SemanticCorrespondence

	networkPositions    map[string]NetworkPosition
	relocationRevisions map[string]map[string]int

	snapMu    sync.RWMutex
	snapshots map[string]*revSnapshot
}

func clampLimit(limit int) int {
	if limit <= 0 {
		return DefaultRevisionLimit
	}
	if limit > MaxRevisionLimit {
		return MaxRevisionLimit
	}
	return limit
}

func shortSHA(sha string) string {
	if len(sha) > 8 {
		return sha[:8]
	}
	return sha
}

func (e *Engine) loadWindow(ctx context.Context, repoRoot, cursor string, limit int) (*windowCache, *gitRunner, error) {
	if strings.TrimSpace(repoRoot) == "" {
		return nil, nil, errors.New("repository root is required")
	}
	limit = clampLimit(limit)
	gr := newGitRunner(repoRoot)

	defaultBranch, defaultRef, headSHA, err := gr.detectDefaultBranch(ctx)
	if err != nil {
		return nil, gr, err
	}

	startRef := headSHA
	if strings.TrimSpace(cursor) != "" {
		if !ValidateRevParam(cursor) {
			return nil, gr, errors.New("invalid cursor revision")
		}
		if full, err := resolveHistoryPin(ctx, gr, cursor, headSHA); err == nil {
			startRef = full
		} else {
			return nil, gr, fmt.Errorf("cursor revision %q not found", cursor)
		}
	}

	cacheKey := fmt.Sprintf("%s|%s|%s|%d", gr.repoRoot, startRef, headSHA, limit)
	e.mu.RLock()
	if wc, ok := e.cache[cacheKey]; ok {
		e.mu.RUnlock()
		return wc, gr, nil
	}
	e.mu.RUnlock()

	wc, sfErr, _ := e.windowSF.Do(cacheKey, func() (*windowCache, error) {
		e.mu.RLock()
		if hit, ok := e.cache[cacheKey]; ok {
			e.mu.RUnlock()
			return hit, nil
		}
		e.mu.RUnlock()
		return e.buildWindowUncached(ctx, gr, defaultBranch, defaultRef, headSHA, startRef, limit, cacheKey)
	})
	if sfErr != nil {
		return nil, gr, sfErr
	}
	return wc, gr, nil
}

func (e *Engine) buildWindowUncached(ctx context.Context, gr *gitRunner, defaultBranch, defaultRef, headSHA, startRef string, limit int, cacheKey string) (*windowCache, error) {

	totalRevs := gr.countFirstParent(ctx, headSHA)
	rawRevs, err := gr.readFirstParentHistory(ctx, startRef, limit)
	if err != nil {
		return nil, err
	}
	if len(rawRevs) == 0 {
		return nil, errors.New("no accepted revisions found on default branch")
	}

	govSpecs := make([]string, 0, len(rawRevs))
	govModified := make([]bool, len(rawRevs))
	for i, r := range rawRevs {
		touchedGov := false
		for _, f := range r.Files {
			if f.Path == ".decapod/governance.json" {
				touchedGov = true
				break
			}
		}
		govModified[i] = touchedGov
		if touchedGov {
			govSpecs = append(govSpecs, r.SHA+":.decapod/governance.json")
		}
	}
	govBlobs, _ := gr.batchReadObjects(ctx, govSpecs)

	revisions := make([]RevisionNode, len(rawRevs))
	revBySHA := make(map[string]int, len(rawRevs)*2)
	unionSet := map[string]bool{}
	birthRev := map[string]string{}
	lastChangeRev := map[string]string{}
	transformCnt := map[string]int{}
	recentChurn := map[string]int{}
	relocationRevisions := map[string]map[string]int{}
	semShiftRevs := map[string][]string{}
	contractHits := map[string]int{}
	peakChurn := map[string]int{}

	recentCutoff := len(rawRevs) - maxInt(1, len(rawRevs)/4)

	for i, rr := range rawRevs {
		touchedSet := map[string]bool{}
		specsSet := map[string]bool{}
		compContractInRev := map[string]bool{}
		compChurnInRev := map[string]int{}

		for _, f := range rr.Files {
			cid := ComponentIDForPath(f.Path)
			unionSet[cid] = true
			touchedSet[cid] = true
			compChurnInRev[cid] += f.Insertions + f.Deletions
			if IsSpecFile(f.Path) {
				specsSet[path.Base(f.Path)] = true
			}
			if IsContractFile(f.Path) {
				compContractInRev[cid] = true
			}

			if f.Renamed && f.OldPath != "" {
				oldComp := ComponentIDForPath(f.OldPath)
				unionSet[oldComp] = true
				if oldComp != cid {
					if relocationRevisions[cid] == nil {
						relocationRevisions[cid] = map[string]int{}
					}
					if _, seen := relocationRevisions[cid][oldComp]; !seen {
						relocationRevisions[cid][oldComp] = i
					}
				}
			}
		}

		touched := sortedKeys(touchedSet)
		specsTouched := sortedKeys(specsSet)
		var gov *GovernanceSummary
		if govModified[i] {
			gov = parseGovernanceJSON(govBlobs[rr.SHA+":.decapod/governance.json"], rr.SHA)
		}

		for _, cid := range touched {
			if _, ok := birthRev[cid]; !ok {
				birthRev[cid] = shortSHA(rr.SHA)
			}
			lastChangeRev[cid] = shortSHA(rr.SHA)
			transformCnt[cid]++
			if i >= recentCutoff {
				recentChurn[cid]++
			}
			if compChurnInRev[cid] > peakChurn[cid] {
				peakChurn[cid] = compChurnInRev[cid]
			}

			if compContractInRev[cid] {
				contractHits[cid]++
				if len(specsTouched) > 0 || (gov != nil && len(gov.Boundaries) > 0) || compChurnInRev[cid] >= 120 {
					if len(semShiftRevs[cid]) < 8 {
						semShiftRevs[cid] = append(semShiftRevs[cid], shortSHA(rr.SHA))
					}
				}
			}
		}

		revisions[i] = RevisionNode{
			SHA:               rr.SHA,
			ShortSHA:          shortSHA(rr.SHA),
			Index:             i,
			Timestamp:         rr.Timestamp,
			Subject:           rr.Subject,
			PRNumber:          parsePRNumber(rr.Subject),
			Author:            rr.Author,
			FilesChanged:      len(rr.Files),
			Insertions:        rr.Insertions,
			Deletions:         rr.Deletions,
			TouchedComponents: touched,
			SpecsTouched:      specsTouched,
			GovernanceSummary: gov,
		}
		revBySHA[rr.SHA] = i
		revBySHA[shortSHA(rr.SHA)] = i
	}

	newestSHA := rawRevs[len(rawRevs)-1].SHA
	newestSnap, err := buildRevSnapshot(ctx, gr, newestSHA)
	if err != nil {
		return nil, err
	}
	peakMass := map[string]float64{}
	for cid, m := range newestSnap.CompMass {
		unionSet[cid] = true
		peakMass[cid] = m
		if _, ok := birthRev[cid]; !ok {
			birthRev[cid] = shortSHA(rawRevs[0].SHA)
		}
		if _, ok := lastChangeRev[cid]; !ok {
			lastChangeRev[cid] = shortSHA(rawRevs[0].SHA)
		}
	}
	for cid := range unionSet {
		if _, ok := peakMass[cid]; !ok {
			peakMass[cid] = math.Max(1.0, math.Log1p(float64(peakChurn[cid]+10)))
		}
	}

	unionIDs := sortedKeys(unionSet)
	layout := computeContinuousLayout(unionIDs, peakMass)

	semDriftScore := map[string]float64{}
	for _, cid := range unionIDs {
		tc := transformCnt[cid]
		if tc == 0 {
			semDriftScore[cid] = 0
			continue
		}
		shifts := len(semShiftRevs[cid])
		contractRatio := float64(contractHits[cid]) / float64(tc)
		score := math.Min(1.0, (float64(shifts)*0.22)+(contractRatio*0.35))
		semDriftScore[cid] = math.Round(score*100) / 100
	}

	nextCursor := ""
	if rawRevs[0].ParentSHA != "" {
		nextCursor = rawRevs[0].ParentSHA
	}

	graphLayout, spatialMeta := computeSpatialGraphLayout(unionIDs, newestSnap.Edges, peakMass)
	repoName := gr.detectRepoName(ctx)
	sum := sha256.Sum256([]byte(repoName))
	wc := &windowCache{
		repoName:      repoName,
		repoDigest:    hex.EncodeToString(sum[:8]),
		defaultBranch: defaultBranch,
		defaultRef:    defaultRef,
		headSHA:       headSHA,
		totalRevs:     totalRevs,
		nextCursor:    nextCursor,
		rawRevs:       rawRevs,
		revisions:     revisions,
		revBySHA:      revBySHA,
		unionIDs:      unionIDs,
		layout:        layout,
		graphLayout:   graphLayout,
		spatialMeta:   spatialMeta,
		birthRev:      birthRev,
		lastChangeRev: lastChangeRev,
		transformCnt:  transformCnt,
		recentChurn:   recentChurn,
		semShiftRevs:  semShiftRevs,
		semDriftScore: semDriftScore,
		contractHits:  contractHits,
		snapshots: map[string]*revSnapshot{
			newestSHA: newestSnap,
		},

		networkPositions:    computeNetworkLayout(unionIDs, newestSnap.Edges),
		relocationRevisions: relocationRevisions,
	}
	wc.correspond = ComputeSemanticCorrespondences(ctx, gr, wc)

	e.mu.Lock()
	if len(e.order) >= maxCachedWindows {
		evict := e.order[0]
		e.order = e.order[1:]
		delete(e.cache, evict)
	}
	e.cache[cacheKey] = wc
	e.order = append(e.order, cacheKey)
	e.mu.Unlock()

	return wc, nil
}

func (wc *windowCache) getRevSnapshot(ctx context.Context, gr *gitRunner, sha string) (*revSnapshot, error) {
	wc.snapMu.RLock()
	if s, ok := wc.snapshots[sha]; ok {
		wc.snapMu.RUnlock()
		return s, nil
	}
	wc.snapMu.RUnlock()

	s, err := buildRevSnapshot(ctx, gr, sha)
	if err != nil {
		return nil, err
	}
	wc.snapMu.Lock()
	wc.snapshots[sha] = s
	wc.snapMu.Unlock()
	return s, nil
}

func buildRevSnapshot(ctx context.Context, gr *gitRunner, sha string) (*revSnapshot, error) {
	entries, err := gr.listTreeAtCommit(ctx, sha)
	if err != nil {
		return nil, err
	}
	compFiles := map[string][]treeEntry{}
	compBytes := map[string]int64{}
	compLangCnt := map[string]map[string]int{}
	compSet := map[string]bool{}

	for _, e := range entries {
		cid := ComponentIDForPath(e.Path)
		compSet[cid] = true
		compFiles[cid] = append(compFiles[cid], e)
		compBytes[cid] += e.Size
		lang := DetectLanguage(e.Path)
		if compLangCnt[cid] == nil {
			compLangCnt[cid] = map[string]int{}
		}
		compLangCnt[cid][lang]++
	}

	compLines := make(map[string]int, len(compSet))
	compMass := make(map[string]float64, len(compSet))
	compLang := make(map[string]string, len(compSet))
	for cid := range compSet {

		approxLines := int(compBytes[cid] / 38)
		if approxLines < len(compFiles[cid]) {
			approxLines = len(compFiles[cid])
		}
		compLines[cid] = approxLines
		compMass[cid] = math.Round((math.Log1p(float64(approxLines))+math.Log1p(float64(len(compFiles[cid]))*4))*100) / 100
		compLang[cid] = dominantLang(compLangCnt[cid])
	}

	edges, specCites, cov, coverage := extractRecordedEdges(ctx, gr, sha, entries, compSet)
	return &revSnapshot{
		Entries:                entries,
		CompFiles:              compFiles,
		CompLines:              compLines,
		CompMass:               compMass,
		CompLang:               compLang,
		Edges:                  edges,
		SpecCitations:          specCites,
		Coverage:               cov,
		RelationshipExtraction: coverage,
	}, nil
}

func dominantLang(counts map[string]int) string {
	best := "other"
	bestN := -1
	for lang, n := range counts {
		if n > bestN || (n == bestN && lang < best) {
			best = lang
			bestN = n
		}
	}
	return best
}

func (wc *windowCache) resolveRevIndex(rev string) (int, error) {
	r := strings.TrimSpace(rev)
	if r == "" || strings.EqualFold(r, "HEAD") {
		return len(wc.revisions) - 1, nil
	}
	if idx, ok := wc.revBySHA[r]; ok {
		return idx, nil
	}

	for i, node := range wc.revisions {
		if strings.HasPrefix(node.SHA, r) {
			return i, nil
		}
	}
	return -1, fmt.Errorf("revision %q not found in observed canonical window", rev)
}

func (e *Engine) BuildManifold(ctx context.Context, opts ManifoldOptions) (ManifoldResponse, error) {
	t0 := time.Now()
	if !ValidateRevParam(opts.Rev) || !ValidateRevParam(opts.CompareRev) || !ValidateRevParam(opts.Cursor) {
		return ManifoldResponse{}, errors.New("invalid revision parameter")
	}
	if !ValidateComponentParam(opts.IsolateComponent) {
		return ManifoldResponse{}, errors.New("invalid isolate component parameter")
	}

	limit := clampLimit(opts.Limit)
	gr := newGitRunner(opts.RepoRoot)
	_, _, detectedHead, headErr := gr.detectDefaultBranch(ctx)

	revKey := strings.TrimSpace(opts.Rev)
	if revKey == "" || strings.EqualFold(revKey, "HEAD") {
		revKey = "HEAD"
	}
	sfKey := fmt.Sprintf("%s|%s|%s|%s|%s|%d|%s",
		gr.repoRoot, detectedHead, revKey, strings.TrimSpace(opts.CompareRev), strings.TrimSpace(opts.Cursor), limit, strings.TrimSpace(opts.IsolateComponent))
	diskKey := ""
	if headErr == nil && detectedHead != "" && strings.TrimSpace(opts.IsolateComponent) == "" {
		diskKey = fmt.Sprintf("schema=%s|ext=%s|head=%s|rev=%s|cmp=%s|cur=%s|lim=%d",
			ManifoldSchemaVersion, CodebaseExtractorVersion, detectedHead, revKey, strings.TrimSpace(opts.CompareRev), strings.TrimSpace(opts.Cursor), limit)
		var diskResp ManifoldResponse
		if GetDiskCacheJSON(opts.RepoRoot, "manifold", diskKey, &diskResp) && diskResp.SchemaVersion == ManifoldSchemaVersion {
			diskResp.ComputeMs = math.Round(float64(time.Since(t0).Microseconds())/10.0) / 100.0
			return diskResp, nil
		}
	}

	resp, err, _ := e.manifoldSF.Do(sfKey, func() (ManifoldResponse, error) {
		if diskKey != "" {
			var diskResp ManifoldResponse
			if GetDiskCacheJSON(opts.RepoRoot, "manifold", diskKey, &diskResp) && diskResp.SchemaVersion == ManifoldSchemaVersion {
				return diskResp, nil
			}
		}
		built, bErr := e.buildManifoldUncached(ctx, opts, t0)
		if bErr != nil {
			return ManifoldResponse{}, bErr
		}
		if diskKey != "" {
			_ = PutDiskCacheJSON(opts.RepoRoot, "manifold", diskKey, built)
		}
		return built, nil
	})
	if err != nil {
		return ManifoldResponse{}, err
	}
	resp.ComputeMs = math.Round(float64(time.Since(t0).Microseconds())/10.0) / 100.0
	return resp, nil
}

func (e *Engine) buildManifoldUncached(ctx context.Context, opts ManifoldOptions, t0 time.Time) (ManifoldResponse, error) {
	wc, gr, err := e.loadWindow(ctx, opts.RepoRoot, opts.Cursor, opts.Limit)
	if err != nil {
		return ManifoldResponse{}, err
	}

	selIdx, err := wc.resolveRevIndex(opts.Rev)
	if err != nil {
		return ManifoldResponse{}, err
	}
	selRev := wc.revisions[selIdx]

	selSnap, err := wc.getRevSnapshot(ctx, gr, selRev.SHA)
	if err != nil {
		return ManifoldResponse{}, err
	}

	var cmpIdx = -1
	var cmpSnap *revSnapshot
	var compareOut *RevisionCompare
	if strings.TrimSpace(opts.CompareRev) != "" {
		cmpIdx, err = wc.resolveRevIndex(opts.CompareRev)
		if err != nil {
			return ManifoldResponse{}, err
		}
		cmpSnap, err = wc.getRevSnapshot(ctx, gr, wc.revisions[cmpIdx].SHA)
		if err != nil {
			return ManifoldResponse{}, err
		}
		compareOut = computeRevisionCompare(wc, cmpIdx, selIdx, cmpSnap, selSnap)
	}

	var prevSnap *revSnapshot
	if cmpSnap != nil {
		prevSnap = cmpSnap
	} else if selIdx > 0 {
		wc.snapMu.RLock()
		prevSnap = wc.snapshots[wc.revisions[selIdx-1].SHA]
		wc.snapMu.RUnlock()
	}

	collision := computeCollision(ctx, gr, wc, selIdx, cmpIdx, selSnap, prevSnap)

	epicenterSet := map[string]bool{}
	for _, oc := range collision.ObservedChanges {
		epicenterSet[oc.ComponentID] = true
	}
	potSet := map[string]bool{}
	for _, pr := range collision.PotentialRamifications {
		potSet[pr.ComponentID] = true
	}
	empSet := map[string]bool{}
	for _, ec := range collision.EmpiricallyEstablishedConsequences {
		empSet[ec.ComponentID] = true
	}
	addedSet := map[string]bool{}
	removedSet := map[string]bool{}
	if compareOut != nil {
		for _, id := range compareOut.AddedComponents {
			addedSet[id] = true
		}
		for _, id := range compareOut.RemovedComponents {
			removedSet[id] = true
		}
	}

	inDeg := map[string]int{}
	outDeg := map[string]int{}
	for _, ed := range selSnap.Edges {
		outDeg[ed.From]++
		inDeg[ed.To]++
	}
	cycleSet := map[string]bool{}
	if wc.spatialMeta != nil {
		for _, cyc := range wc.spatialMeta.Cycles {
			for _, id := range cyc {
				cycleSet[id] = true
			}
		}
	}

	components := make([]ComponentNode, 0, len(wc.unionIDs))
	nRevs := float64(maxInt(1, len(wc.revisions)))
	recentSpan := float64(maxInt(1, len(wc.revisions)/4))
	establishedMoves := map[[2]string]bool{}
	for _, record := range wc.correspond {
		if index, found := wc.revBySHA[record.RevisionSHA]; !found || index > selIdx ||
			record.Status != "established" || record.Kind != "relocation" ||
			len(record.PredecessorComponents) != 1 || len(record.SuccessorComponents) != 1 {
			continue
		}
		establishedMoves[[2]string{record.PredecessorComponents[0], record.SuccessorComponents[0]}] = true
	}

	for _, cid := range wc.unionIDs {
		rect := wc.layout[cid]
		gpos := wc.graphLayout[cid]
		position := wc.networkPositions[cid]
		var predecessors []string
		for predecessor, firstIndex := range wc.relocationRevisions[cid] {
			if firstIndex <= selIdx {
				predecessors = append(predecessors, predecessor)
			}
		}
		sort.Strings(predecessors)
		identityPreserved := len(predecessors) == 1 && establishedMoves[[2]string{predecessors[0], cid}]
		files := selSnap.CompFiles[cid]
		present := len(files) > 0
		status := "unchanged"
		switch {
		case !present && removedSet[cid]:
			status = "removed"
		case !present:
			status = "ghost"
		case addedSet[cid]:
			status = "added"
		case epicenterSet[cid]:
			status = "epicenter"
		case empSet[cid]:
			status = "downstream_empirical"
		case potSet[cid]:
			status = "downstream_potential"
		}

		tc := wc.transformCnt[cid]
		stability := math.Round(math.Max(0, 1.0-(float64(tc)/nRevs))*100) / 100
		heat := math.Round(math.Min(1.0, float64(wc.recentChurn[cid])/recentSpan)*100) / 100

		topFiles := make([]string, 0, minInt(6, len(files)))
		for i := 0; i < len(files) && i < 6; i++ {
			topFiles = append(topFiles, files[i].Path)
		}

		lang := selSnap.CompLang[cid]
		if lang == "" {
			lang = "other"
		}
		layer := ClassifyLayer(cid)

		components = append(components, ComponentNode{
			ID:                     cid,
			Label:                  ComponentLabel(cid),
			Layer:                  layer,
			NodeKind:               ClassifyNodeKind(cid, layer, files),
			Language:               lang,
			PresentAtRev:           present,
			StatusAtRev:            status,
			FileCount:              len(files),
			ApproxLines:            selSnap.CompLines[cid],
			Mass:                   selSnap.CompMass[cid],
			StabilityScore:         stability,
			ChurnHeat:              heat,
			BirthRev:               wc.birthRev[cid],
			LastChangedRev:         wc.lastChangeRev[cid],
			TransformCount:         tc,
			X:                      rect.X,
			Y:                      rect.Y,
			W:                      rect.W,
			H:                      rect.H,
			CentroidX:              rect.CentroidX,
			CentroidY:              rect.CentroidY,
			GraphX:                 gpos.X,
			GraphY:                 gpos.Y,
			ClusterID:              gpos.ClusterID,
			InDegree:               inDeg[cid],
			OutDegree:              outDeg[cid],
			InCycle:                cycleSet[cid],
			SpecCitations:          selSnap.SpecCitations[cid],
			TopFiles:               topFiles,
			RelocatedFrom:          predecessors,
			IdentityPreserved:      identityPreserved,
			SemanticDriftScore:     wc.semDriftScore[cid],
			SemanticShiftRevisions: wc.semShiftRevs[cid],

			NetworkPosition: &position,
		})
	}

	edges := selSnap.Edges
	if edges == nil {
		edges = []RelationshipEdge{}
	}

	iso := strings.TrimSpace(opts.IsolateComponent)
	if iso != "" {
		keep := map[string]bool{iso: true}
		var isoEdges []RelationshipEdge
		for _, ed := range edges {
			if ed.From == iso || ed.To == iso {
				keep[ed.From] = true
				keep[ed.To] = true
				isoEdges = append(isoEdges, ed)
			}
		}
		var isoComps []ComponentNode
		for _, c := range components {
			if keep[c.ID] {
				isoComps = append(isoComps, c)
			}
		}
		components = isoComps
		if isoEdges == nil {
			isoEdges = []RelationshipEdge{}
		}
		edges = isoEdges
	}

	cov := selSnap.Coverage
	if wc.spatialMeta != nil {
		cov.CycleCount = len(wc.spatialMeta.Cycles)
	}
	emerging := ReadEmergingWorkspaces(ctx, opts.RepoRoot)
	signals := ComputeManifoldSignals(components, edges, wc.spatialMeta, &cov, emerging)
	coverage := selSnap.RelationshipExtraction
	resp := ManifoldResponse{
		SchemaVersion:     ManifoldSchemaVersion,
		GeneratedAt:       time.Now().UTC().Format(time.RFC3339),
		ReadOnly:          true,
		Repository:        wc.repoName,
		DefaultBranch:     wc.defaultBranch,
		SelectedRev:       selRev.SHA,
		IsolatedComponent: iso,
		Window: TimelineWindow{
			ObservedRevisions: len(wc.revisions),
			TotalRevisions:    maxInt(wc.totalRevs, len(wc.revisions)),
			OldestSHA:         wc.revisions[0].SHA,
			NewestSHA:         wc.revisions[len(wc.revisions)-1].SHA,
			NextCursor:        wc.nextCursor,
			Bounded:           wc.totalRevs > len(wc.revisions),
		},
		Revisions:       wc.revisions,
		Components:      components,
		Edges:           edges,
		Collision:       collision,
		Compare:         compareOut,
		Correspondences: wc.correspond,
		Extraction:      &cov,
		SpatialGraph:    wc.spatialMeta,
		Emerging:        emerging,
		Signals:         signals,
		ComputeMs:       math.Round(float64(time.Since(t0).Microseconds())/10.0) / 100.0,

		RelationshipExtraction: &coverage,
		NetworkLayoutRevision:  wc.revisions[len(wc.revisions)-1].SHA,
	}
	if cmpIdx >= 0 {
		resp.CompareRev = wc.revisions[cmpIdx].SHA
	}
	return resp, nil
}

func computeCollision(
	ctx context.Context,
	gr *gitRunner,
	wc *windowCache,
	selIdx int,
	cmpIdx int,
	selSnap *revSnapshot,
	prevSnap *revSnapshot,
) *CollisionAnalysis {
	selRev := wc.revisions[selIdx]
	ca := &CollisionAnalysis{
		EpicenterRev:                       selRev.SHA,
		ObservedChanges:                    []ObservedChange{},
		RecordedRelationships:              []RelationshipEdge{},
		PotentialRamifications:             []PotentialRamification{},
		EmpiricallyEstablishedConsequences: []EmpiricalConsequence{},
	}

	startIdx := selIdx
	endIdx := selIdx
	if cmpIdx >= 0 && cmpIdx != selIdx {
		lo, hi := cmpIdx, selIdx
		if lo > hi {
			lo, hi = hi, lo
		}
		ca.CompareFromRev = wc.revisions[lo].SHA
		startIdx = lo + 1
		endIdx = hi
	}

	type obsAgg struct {
		files     int
		added     int
		removed   int
		renamed   int
		ins       int
		del       int
		contracts []string
		samples   []string
		seenC     map[string]bool
		seenS     map[string]bool
	}
	obsMap := map[string]*obsAgg{}
	epicenterFiles := []string{}
	epicenterContractFiles := []string{}
	epicenterClaimIDs := map[string]bool{}
	epicenterPRs := map[int]bool{}
	epicenterSHAs := map[string]bool{}
	relocatedPaths := map[string]string{}
	shortSHACounts := make(map[string]int, len(wc.revisions))
	for _, revision := range wc.revisions {
		shortSHACounts[revision.ShortSHA]++
	}

	for idx := startIdx; idx <= endIdx; idx++ {
		rr := wc.rawRevs[idx]
		rn := wc.revisions[idx]
		if rn.PRNumber > 0 {
			epicenterPRs[rn.PRNumber] = true
		}
		epicenterSHAs[rn.SHA] = true
		if shortSHACounts[rn.ShortSHA] == 1 {
			epicenterSHAs[rn.ShortSHA] = true
		}
		if rn.GovernanceSummary != nil {
			for _, cid := range rn.GovernanceSummary.ClaimIDs {
				epicenterClaimIDs[cid] = true
			}
		}
		for _, f := range rr.Files {
			cid := ComponentIDForPath(f.Path)
			a, ok := obsMap[cid]
			if !ok {
				a = &obsAgg{seenC: map[string]bool{}, seenS: map[string]bool{}}
				obsMap[cid] = a
			}
			a.files++
			a.ins += f.Insertions
			a.del += f.Deletions
			if f.Insertions > 0 && f.Deletions == 0 && !f.Renamed {
				a.added++
			}
			if f.Deletions > 0 && f.Insertions == 0 && !f.Renamed {
				a.removed++
			}
			if f.Renamed && f.OldPath != "" {
				a.renamed++
				relocatedPaths[f.OldPath] = f.Path
				ca.Relocations = append(ca.Relocations, FileRelocation{
					FromPath:      f.OldPath,
					ToPath:        f.Path,
					FromComponent: ComponentIDForPath(f.OldPath),
					ToComponent:   cid,
				})
			}
			if IsContractFile(f.Path) {
				if !a.seenC[f.Path] && len(a.contracts) < 8 {
					a.seenC[f.Path] = true
					a.contracts = append(a.contracts, f.Path)
				}
				epicenterContractFiles = append(epicenterContractFiles, f.Path)
			}
			if !a.seenS[f.Path] && len(a.samples) < 8 {
				a.seenS[f.Path] = true
				a.samples = append(a.samples, f.Path)
			}
			if len(epicenterFiles) < 24 {
				epicenterFiles = append(epicenterFiles, f.Path)
			}
		}
	}

	intentText := ""
	if selRev.GovernanceSummary != nil {
		intentText = firstNonEmpty(selRev.GovernanceSummary.DerivedIntent, selRev.GovernanceSummary.OriginalIntent)
	}
	epicenterSet := map[string]bool{}
	for _, cid := range sortedKeysObs(obsMap) {
		a := obsMap[cid]
		epicenterSet[cid] = true
		ca.ObservedChanges = append(ca.ObservedChanges, ObservedChange{
			ComponentID:        cid,
			Layer:              ClassifyLayer(cid),
			FilesChanged:       a.files,
			FilesAdded:         a.added,
			FilesRemoved:       a.removed,
			FilesRenamed:       a.renamed,
			Insertions:         a.ins,
			Deletions:          a.del,
			ContractFilesHit:   a.contracts,
			ChangedFilesSample: a.samples,
			GovernanceIntent:   intentText,
		})
	}

	if prevSnap != nil {
		addedEdges, removedEdges := diffEdges(prevSnap.Edges, selSnap.Edges)
		ca.EdgesAdded = addedEdges
		ca.EdgesRemoved = removedEdges
	}

	incomingByTarget := map[string][]RelationshipEdge{}
	for _, ed := range selSnap.Edges {
		incomingByTarget[ed.To] = append(incomingByTarget[ed.To], ed)
		if epicenterSet[ed.From] || epicenterSet[ed.To] {
			ca.RecordedRelationships = append(ca.RecordedRelationships, ed)
		}
	}

	type bfsState struct {
		comp      string
		depth     int
		path      []string
		edgeKinds []string
		origin    string
	}
	queue := make([]bfsState, 0, len(epicenterSet))
	visited := map[string]bool{}
	for _, cid := range sortedKeys(epicenterSet) {
		visited[cid] = true
		queue = append(queue, bfsState{comp: cid, depth: 0, path: []string{cid}, origin: cid})
	}

	potMap := map[string]*PotentialRamification{}
	potOrigin := map[string]string{}
	for len(queue) > 0 {
		cur := queue[0]
		queue = queue[1:]
		if cur.depth >= 3 {
			continue
		}
		for _, ed := range incomingByTarget[cur.comp] {
			dep := ed.From
			if visited[dep] {
				continue
			}
			visited[dep] = true
			nextPath := append(append([]string(nil), cur.path...), dep)
			nextKinds := append(append([]string(nil), cur.edgeKinds...), ed.Kind)
			pr := &PotentialRamification{
				ComponentID: dep,
				Depth:       cur.depth + 1,
				Path:        nextPath,
				EdgeKinds:   nextKinds,
				Basis:       "recorded_dependency_propagation",
				Empirical:   false,
			}
			potMap[dep] = pr
			potOrigin[dep] = cur.origin
			queue = append(queue, bfsState{
				comp:      dep,
				depth:     cur.depth + 1,
				path:      nextPath,
				edgeKinds: nextKinds,
				origin:    cur.origin,
			})
		}
	}

	var epicenterSymbols []string
	if endIdx < len(wc.revisions)-1 && (len(potMap) > 0 || len(relocatedPaths) > 0) {
		patchPaths := epicenterContractFiles
		if len(patchPaths) == 0 {
			patchPaths = epicenterFiles
		}
		if len(patchPaths) > 8 {
			patchPaths = patchPaths[:8]
		}
		epicenterPatch := gr.readBoundedPatch(ctx, selRev.SHA, patchPaths)
		epicenterSymbols = extractModifiedExportedSymbols(epicenterPatch)
	}

	subEnd := minInt(len(wc.revisions), endIdx+26)
	empSeen := map[string]bool{}

	for j := endIdx + 1; j < subEnd; j++ {
		subRev := wc.revisions[j]
		subRaw := wc.rawRevs[j]

		subFilesByComp := map[string][]string{}
		subModifiedGov := false
		for _, f := range subRaw.Files {
			if f.Path == ".decapod/governance.json" {
				subModifiedGov = true
			}
			cid := ComponentIDForPath(f.Path)
			subFilesByComp[cid] = append(subFilesByComp[cid], f.Path)
		}

		govWitnessDetail := findGovernanceOrPRWitness(subRev, subModifiedGov, epicenterPRs, epicenterSHAs, epicenterClaimIDs)

		for compID, pr := range potMap {
			touchedFiles := subFilesByComp[compID]
			if len(touchedFiles) == 0 {
				continue
			}

			witnessKind := ""
			witnessDetail := ""

			if govWitnessDetail != "" {
				witnessKind = "governance_or_pr_reference"
				witnessDetail = govWitnessDetail
			} else if len(relocatedPaths) > 0 || len(epicenterSymbols) > 0 || compID == ".decapod/managed/specs" {

				subPatch := gr.readBoundedPatch(ctx, subRev.SHA, touchedFiles)
				if subPatch != "" {
					if rk, rd := findRenameWitness(subPatch, relocatedPaths); rk != "" {
						witnessKind = rk
						witnessDetail = rd
					} else if sk, sd := findSymbolWitness(subPatch, epicenterSymbols); sk != "" {
						witnessKind = sk
						witnessDetail = sd
					} else if compID == ".decapod/managed/specs" {
						if spk, spd := findSpecPathWitness(subPatch, epicenterFiles); spk != "" {
							witnessKind = spk
							witnessDetail = spd
						}
					}
				}
			}

			sampleFiles := touchedFiles
			if len(sampleFiles) > 5 {
				sampleFiles = sampleFiles[:5]
			}

			if witnessKind != "" {

				dedup := subRev.SHA + "|" + compID
				if !empSeen[dedup] {
					empSeen[dedup] = true
					ca.EmpiricallyEstablishedConsequences = append(ca.EmpiricallyEstablishedConsequences, EmpiricalConsequence{
						SubsequentSHA:     subRev.SHA,
						SubsequentShort:   subRev.ShortSHA,
						SubsequentPR:      subRev.PRNumber,
						SubsequentSubject: subRev.Subject,
						SubsequentTS:      subRev.Timestamp,
						EpicenterID:       potOrigin[compID],
						ComponentID:       compID,
						Depth:             pr.Depth,
						WitnessKind:       witnessKind,
						WitnessDetail:     witnessDetail,
						LinkBasis:         strings.Join(pr.Path, " -> ") + " [" + strings.Join(pr.EdgeKinds, ", ") + "]",
						EvidenceFiles:     sampleFiles,
					})
				}
			} else {

				if len(pr.CorroboratingSubsequentTouch) < 6 {
					pr.CorroboratingSubsequentTouch = append(pr.CorroboratingSubsequentTouch, CorroboratingTouch{
						SubsequentSHA:     subRev.SHA,
						SubsequentShort:   subRev.ShortSHA,
						SubsequentPR:      subRev.PRNumber,
						SubsequentSubject: subRev.Subject,
						SubsequentTS:      subRev.Timestamp,
						CausalityProven:   false,
						Note:              NonCausalSubsequentTouchNote,
						FilesSample:       sampleFiles,
					})
				}
			}
		}
	}

	pots := make([]PotentialRamification, 0, len(potMap))
	for _, pr := range potMap {
		pots = append(pots, *pr)
	}
	sort.Slice(pots, func(i, j int) bool {
		if pots[i].Depth != pots[j].Depth {
			return pots[i].Depth < pots[j].Depth
		}
		return pots[i].ComponentID < pots[j].ComponentID
	})
	ca.PotentialRamifications = pots
	return ca
}

func findGovernanceOrPRWitness(subRev RevisionNode, subModifiedGov bool, epicenterPRs map[int]bool, epicenterSHAs map[string]bool, epicenterClaims map[string]bool) string {
	corpus := subRev.Subject
	if subModifiedGov && subRev.GovernanceSummary != nil {
		corpus += " " + subRev.GovernanceSummary.OriginalIntent + " " + subRev.GovernanceSummary.DerivedIntent + " " +
			strings.Join(subRev.GovernanceSummary.Boundaries, " ") + " " +
			strings.Join(subRev.GovernanceSummary.Assumptions, " ") + " " +
			strings.Join(subRev.GovernanceSummary.ClaimIDs, " ")
	}
	low := strings.ToLower(corpus)
	prs := make([]int, 0, len(epicenterPRs))
	for pr := range epicenterPRs {
		prs = append(prs, pr)
	}
	sort.Ints(prs)
	for _, pr := range prs {
		needle := fmt.Sprintf("#%d", pr)
		if containsDelimitedToken(low, needle, isReferenceChar) {
			return "explicit reference to PR " + needle + " in subsequent accepted commit/governance"
		}
	}
	for _, sha := range sortedKeys(epicenterSHAs) {
		if len(sha) >= 7 && containsDelimitedToken(low, strings.ToLower(sha), isReferenceChar) {
			return "explicit reference to commit " + sha + " in subsequent accepted commit/governance"
		}
	}
	for _, cid := range sortedKeys(epicenterClaims) {
		if len(cid) >= 6 && containsDelimitedToken(low, strings.ToLower(cid), isReferenceChar) {
			return "explicit reference to governance claim '" + cid + "'"
		}
	}
	return ""
}

func findRenameWitness(subPatch string, relocatedPaths map[string]string) (string, string) {
	for oldP, newP := range relocatedPaths {
		oldBase := strings.TrimSuffix(path.Base(oldP), path.Ext(oldP))
		newBase := strings.TrimSuffix(path.Base(newP), path.Ext(newP))
		if strings.Contains(subPatch, newP) || strings.Contains(subPatch, oldP) {
			return "renamed_path_adaptation", fmt.Sprintf("subsequent diff explicitly references relocated path %s -> %s", oldP, newP)
		}
		if len(newBase) >= 5 && newBase != oldBase && strings.Contains(subPatch, newBase) && strings.Contains(subPatch, oldBase) {
			return "renamed_path_adaptation", fmt.Sprintf("subsequent diff adapts renamed module %s -> %s", oldBase, newBase)
		}
	}
	return "", ""
}

func findSymbolWitness(subPatch string, epicenterSymbols []string) (string, string) {
	for _, sym := range epicenterSymbols {
		if len(sym) >= 5 && containsIdentToken(subPatch, sym) {
			return "symbol_or_contract_adaptation", fmt.Sprintf("subsequent diff explicitly adapts exported symbol/contract `%s` modified in epicenter", sym)
		}
	}
	return "", ""
}

func findSpecPathWitness(subPatch string, epicenterFiles []string) (string, string) {
	for _, f := range epicenterFiles {
		if strings.Contains(subPatch, f) {
			return "spec_reference", fmt.Sprintf("living spec diff explicitly cites epicenter path `%s`", f)
		}
	}
	return "", ""
}

func isReferenceChar(b byte) bool {
	return isIdentChar(b) || b == '-' || b == ':' || b == '#'
}

func containsIdentToken(text, ident string) bool {
	return containsDelimitedToken(text, ident, isIdentChar)
}

func containsDelimitedToken(text, ident string, isTokenChar func(byte) bool) bool {
	if ident == "" {
		return false
	}
	offset := 0
	for {
		idx := strings.Index(text[offset:], ident)
		if idx == -1 {
			return false
		}
		pos := offset + idx
		end := pos + len(ident)
		leftOK := pos == 0 || !isTokenChar(text[pos-1])
		rightOK := end == len(text) || !isTokenChar(text[end])
		if leftOK && rightOK {
			return true
		}
		offset = pos + 1
	}
}

func isIdentChar(b byte) bool {
	return (b >= 'a' && b <= 'z') || (b >= 'A' && b <= 'Z') || (b >= '0' && b <= '9') || b == '_'
}

func diffEdges(before, after []RelationshipEdge) (added []RelationshipEdge, removed []RelationshipEdge) {
	bMap := make(map[string]RelationshipEdge, len(before))
	aMap := make(map[string]RelationshipEdge, len(after))
	for _, ed := range before {
		bMap[ed.ID] = ed
	}
	for _, ed := range after {
		aMap[ed.ID] = ed
		if _, ok := bMap[ed.ID]; !ok {
			added = append(added, ed)
		}
	}
	for _, ed := range before {
		if _, ok := aMap[ed.ID]; !ok {
			removed = append(removed, ed)
		}
	}
	return added, removed
}

func computeRevisionCompare(wc *windowCache, fromIdx, toIdx int, fromSnap, toSnap *revSnapshot) *RevisionCompare {
	lo, hi := fromIdx, toIdx
	loSnap, hiSnap := fromSnap, toSnap
	if lo > hi {
		lo, hi = hi, lo
		loSnap, hiSnap = hiSnap, loSnap
	}

	touchedInSpan := map[string]bool{}
	var intentLog []IntentLogEntry
	for i := lo + 1; i <= hi; i++ {
		rn := wc.revisions[i]
		for _, cid := range rn.TouchedComponents {
			touchedInSpan[cid] = true
		}
		entry := IntentLogEntry{
			SHA:       rn.SHA,
			ShortSHA:  rn.ShortSHA,
			PRNumber:  rn.PRNumber,
			Timestamp: rn.Timestamp,
			Subject:   rn.Subject,
		}
		if rn.GovernanceSummary != nil {
			entry.DerivedIntent = firstNonEmpty(rn.GovernanceSummary.DerivedIntent, rn.GovernanceSummary.OriginalIntent)
			entry.ProofStatus = rn.GovernanceSummary.ProofStatus
		}
		intentLog = append(intentLog, entry)
	}

	var added, reshaped, bedrock, removed []string
	var fromMass, toMass float64
	for _, cid := range wc.unionIDs {
		inFrom := len(loSnap.CompFiles[cid]) > 0
		inTo := len(hiSnap.CompFiles[cid]) > 0
		fromMass += loSnap.CompMass[cid]
		toMass += hiSnap.CompMass[cid]
		switch {
		case !inFrom && inTo:
			added = append(added, cid)
		case inFrom && !inTo:
			removed = append(removed, cid)
		case inFrom && inTo && touchedInSpan[cid]:
			reshaped = append(reshaped, cid)
		case inFrom && inTo:
			bedrock = append(bedrock, cid)
		}
	}
	newEdges, brokenEdges := diffEdges(loSnap.Edges, hiSnap.Edges)
	if added == nil {
		added = []string{}
	}
	if reshaped == nil {
		reshaped = []string{}
	}
	if bedrock == nil {
		bedrock = []string{}
	}
	if removed == nil {
		removed = []string{}
	}
	if newEdges == nil {
		newEdges = []RelationshipEdge{}
	}
	if brokenEdges == nil {
		brokenEdges = []RelationshipEdge{}
	}
	if intentLog == nil {
		intentLog = []IntentLogEntry{}
	}

	return &RevisionCompare{
		FromRev:                    wc.revisions[lo].SHA,
		ToRev:                      wc.revisions[hi].SHA,
		RevisionsBetween:           hi - lo,
		AddedComponents:            added,
		ReshapedComponents:         reshaped,
		UnchangedBedrockComponents: bedrock,
		RemovedComponents:          removed,
		NewEdges:                   newEdges,
		BrokenEdges:                brokenEdges,
		CumulativeIntentLog:        intentLog,
		NetMassDelta:               math.Round((toMass-fromMass)*100) / 100,
	}
}

func (e *Engine) BuildLineage(ctx context.Context, opts LineageOptions) (ComponentLineageResponse, error) {
	if strings.TrimSpace(opts.ComponentID) == "" || !ValidateComponentParam(opts.ComponentID) {
		return ComponentLineageResponse{}, errors.New("valid component ID is required")
	}
	mf, err := e.BuildManifold(ctx, ManifoldOptions{
		RepoID:   opts.RepoID,
		RepoRoot: opts.RepoRoot,
		Rev:      opts.Rev,
		Cursor:   opts.Cursor,
		Limit:    opts.Limit,
	})
	if err != nil {
		return ComponentLineageResponse{}, err
	}
	wc, gr, err := e.loadWindow(ctx, opts.RepoRoot, opts.Cursor, opts.Limit)
	if err != nil {
		return ComponentLineageResponse{}, err
	}
	if wc.revisions[len(wc.revisions)-1].SHA != mf.Window.NewestSHA {
		wc, gr, err = e.loadWindow(ctx, opts.RepoRoot, mf.Window.NewestSHA, opts.Limit)
		if err != nil {
			return ComponentLineageResponse{}, err
		}
	}
	return buildLineageFromManifold(ctx, gr, wc, mf, opts.ComponentID, nil)
}

func buildLineageFromManifold(
	ctx context.Context,
	gr *gitRunner,
	wc *windowCache,
	mf ManifoldResponse,
	componentID string,
	collisionCache map[int]*CollisionAnalysis,
) (ComponentLineageResponse, error) {
	var comp ComponentNode
	found := false
	for _, c := range mf.Components {
		if c.ID == componentID {
			comp = c
			found = true
			break
		}
	}
	if !found {
		return ComponentLineageResponse{}, fmt.Errorf("component %q not found in observed manifold", componentID)
	}
	selectedIndex, err := wc.resolveRevIndex(mf.SelectedRev)
	if err != nil {
		return ComponentLineageResponse{}, err
	}

	var trajectory []MassPoint
	var keyRevs []RevisionNode
	var cumLines int
	for i, rr := range wc.rawRevs[:selectedIndex+1] {
		ins, del := 0, 0
		hit := false
		for _, f := range rr.Files {
			if ComponentIDForPath(f.Path) == comp.ID {
				hit = true
				ins += f.Insertions
				del += f.Deletions
			} else if f.Renamed && f.OldPath != "" && ComponentIDForPath(f.OldPath) == comp.ID {
				hit = true
			}
		}
		if hit {
			cumLines = maxInt(0, cumLines+ins-del)
			rn := wc.revisions[i]
			trajectory = append(trajectory, MassPoint{
				SHA:         rn.SHA,
				ShortSHA:    rn.ShortSHA,
				Index:       rn.Index,
				Timestamp:   rn.Timestamp,
				Insertions:  ins,
				Deletions:   del,
				CumulativeM: math.Round(math.Log1p(float64(cumLines+1))*100) / 100,
			})
			keyRevs = append(keyRevs, rn)
		}
	}

	var upstream, downstream []RelationshipEdge
	for _, ed := range mf.Edges {
		if ed.From == comp.ID {
			upstream = append(upstream, ed)
		}
		if ed.To == comp.ID {
			downstream = append(downstream, ed)
		}
	}

	var originated, absorbed []EmpiricalConsequence
	startCheck := maxInt(0, len(keyRevs)-8)
	for _, kr := range keyRevs[startCheck:] {
		idx := kr.Index
		if idx >= selectedIndex {
			continue
		}
		var col *CollisionAnalysis
		if cached, ok := collisionCache[idx]; ok {
			col = cached
		} else {
			snap, snapErr := wc.getRevSnapshot(ctx, gr, kr.SHA)
			if snapErr != nil {
				return ComponentLineageResponse{}, snapErr
			}
			col = computeCollision(ctx, gr, wc, idx, -1, snap, nil)
			if collisionCache != nil {
				collisionCache[idx] = col
			}
		}
		for _, ec := range col.EmpiricallyEstablishedConsequences {
			witnessIndex, ok := wc.revBySHA[ec.SubsequentSHA]
			if !ok || witnessIndex > selectedIndex {
				continue
			}
			if ec.EpicenterID == comp.ID && len(originated) < 16 {
				originated = append(originated, ec)
			}
			if ec.ComponentID == comp.ID && len(absorbed) < 16 {
				absorbed = append(absorbed, ec)
			}
		}
	}

	if trajectory == nil {
		trajectory = []MassPoint{}
	}
	if keyRevs == nil {
		keyRevs = []RevisionNode{}
	}
	if upstream == nil {
		upstream = []RelationshipEdge{}
	}
	if downstream == nil {
		downstream = []RelationshipEdge{}
	}
	if originated == nil {
		originated = []EmpiricalConsequence{}
	}
	if absorbed == nil {
		absorbed = []EmpiricalConsequence{}
	}

	role := fmt.Sprintf("%s-layer %s subsystem (%d files, %d upstream dependencies, %d downstream dependents)",
		comp.Layer, comp.Language, comp.FileCount, len(upstream), len(downstream))
	specSum := ""
	if len(comp.SpecCitations) > 0 {
		specSum = "Cited by living specs: " + strings.Join(comp.SpecCitations, ", ")
	}

	return ComponentLineageResponse{
		SchemaVersion:     ManifoldSchemaVersion,
		GeneratedAt:       time.Now().UTC().Format(time.RFC3339),
		ReadOnly:          true,
		Repository:        mf.Repository,
		SelectedRev:       mf.SelectedRev,
		Window:            mf.Window,
		Component:         comp,
		ArchitecturalRole: role,
		SpecSummary:       specSum,
		TotalTransforms:   len(keyRevs),
		MassTrajectory:    trajectory,
		KeyRevisions:      keyRevs,
		UpstreamDeps:      upstream,
		DownstreamDeps:    downstream,
		OriginatedWaves:   originated,
		AbsorbedWaves:     absorbed,
	}, nil
}

func (e *Engine) BuildProjection(ctx context.Context, opts ProjectionOptions) (any, int, error) {
	unit := strings.ToLower(strings.TrimSpace(opts.Unit))
	if unit == "" {
		unit = "overview"
	}
	switch unit {
	case "overview":
		return e.buildOverviewProjection(ctx, opts)
	case "delta":
		return e.buildDeltaProjection(ctx, opts)
	case "component":
		return e.buildComponentDetailProjection(ctx, opts)
	default:
		return nil, 0, fmt.Errorf("unsupported projection unit %q (expected overview | delta | component)", unit)
	}
}

func (e *Engine) buildOverviewProjection(ctx context.Context, opts ProjectionOptions) (OverviewProjectionV1, int, error) {
	mf, err := e.BuildManifold(ctx, ManifoldOptions{
		RepoID:   opts.RepoID,
		RepoRoot: opts.RepoRoot,
		Cursor:   opts.Cursor,
		Limit:    opts.Limit,
	})
	if err != nil {
		return OverviewProjectionV1{}, 0, err
	}
	wc, gr, err := e.loadWindow(ctx, opts.RepoRoot, opts.Cursor, opts.Limit)
	if err != nil {
		return OverviewProjectionV1{}, 0, err
	}
	treeSHA, _ := resolveGitObjectHex(ctx, gr, mf.SelectedRev+"^{tree}")
	return buildOverviewProjectionFromManifold(wc, mf, treeSHA)
}

func buildOverviewProjectionFromManifold(wc *windowCache, mf ManifoldResponse, treeSHA string) (OverviewProjectionV1, int, error) {

	pComps := make([]ProjectionComponent, 0, len(mf.Components))
	for _, c := range mf.Components {
		pComps = append(pComps, toProjComp(c))
	}
	pEdges := make([]ProjectionEdge, 0, len(mf.Edges))
	for _, ed := range mf.Edges {
		pEdges = append(pEdges, ProjectionEdge{
			From: ed.From, To: ed.To, Kind: ed.Kind, Recorded: ed.Recorded, EvidenceCount: ed.EvidenceCount,
		})
	}
	pRevs := make([]ProjectionRevisionSummary, 0, len(mf.Revisions))
	for _, r := range mf.Revisions {
		pRevs = append(pRevs, toProjRev(r))
	}

	epochs := extractMilestoneEpochs(mf.Revisions, 8)

	proj := OverviewProjectionV1{
		SchemaVersion:   OverviewProjectionSchema,
		Unit:            "overview",
		GeneratedAt:     mf.GeneratedAt,
		ReadOnly:        true,
		RepoDigest:      wc.repoDigest,
		DefaultBranch:   mf.DefaultBranch,
		HeadSHA:         shortSHA(wc.headSHA),
		Window:          mf.Window,
		MilestoneEpochs: epochs,
		Components:      pComps,
		Edges:           pEdges,
		Revisions:       pRevs,

		RelationshipExtraction: mf.RelationshipExtraction,
	}

	proj.DependencyCoverage = overviewDependencyCoverage(mf, &proj, treeSHA)
	raw, err := boundOverviewRecords(&proj)
	if err != nil {
		return OverviewProjectionV1{}, 0, err
	}
	proj.NetworkLayoutRevision = mf.NetworkLayoutRevision
	for i := range pComps {
		pComps[i].NetworkPosition = mf.Components[i].NetworkPosition
	}
	if withNetwork, _ := json.Marshal(proj); len(withNetwork)+32 <= MaxProjectionUnitBytes {
		raw = withNetwork
	} else {
		proj.NetworkLayoutRevision = ""
		for i := range pComps {
			pComps[i].NetworkPosition = nil
		}
	}
	proj.ByteSize = len(raw)
	return proj, len(raw), nil
}

func (e *Engine) buildDeltaProjection(ctx context.Context, opts ProjectionOptions) (RevisionDeltaProjectionV1, int, error) {
	mf, err := e.BuildManifold(ctx, ManifoldOptions{
		RepoID:     opts.RepoID,
		RepoRoot:   opts.RepoRoot,
		Rev:        opts.Rev,
		CompareRev: opts.CompareRev,
		Cursor:     opts.Cursor,
		Limit:      opts.Limit,
	})
	if err != nil {
		return RevisionDeltaProjectionV1{}, 0, err
	}
	wc, _, err := e.loadWindow(ctx, opts.RepoRoot, opts.Cursor, opts.Limit)
	if err != nil {
		return RevisionDeltaProjectionV1{}, 0, err
	}
	return buildDeltaProjectionFromManifold(wc, mf, opts.Rev)
}

func buildDeltaProjectionFromManifold(wc *windowCache, mf ManifoldResponse, rev string) (RevisionDeltaProjectionV1, int, error) {
	idx, err := wc.resolveRevIndex(rev)
	if err != nil {
		return RevisionDeltaProjectionV1{}, 0, err
	}

	proj := RevisionDeltaProjectionV1{
		SchemaVersion: DeltaProjectionSchema,
		Unit:          "delta",
		GeneratedAt:   mf.GeneratedAt,
		ReadOnly:      true,
		RepoDigest:    wc.repoDigest,
		SelectedRev:   mf.SelectedRev,
		CompareRev:    mf.CompareRev,
		Revision:      wc.revisions[idx],
		Collision:     mf.Collision,
		Compare:       mf.Compare,
	}
	raw, _ := json.Marshal(proj)
	if len(raw) > MaxProjectionUnitBytes && proj.Compare != nil && len(proj.Compare.CumulativeIntentLog) > 20 {
		proj.Compare.CumulativeIntentLog = proj.Compare.CumulativeIntentLog[len(proj.Compare.CumulativeIntentLog)-20:]
		raw, _ = json.Marshal(proj)
	}
	proj.ByteSize = len(raw)
	return proj, len(raw), nil
}

func (e *Engine) buildComponentDetailProjection(ctx context.Context, opts ProjectionOptions) (ComponentDetailProjectionV1, int, error) {
	if strings.TrimSpace(opts.ComponentID) == "" {
		return ComponentDetailProjectionV1{}, 0, errors.New("component parameter is required for unit=component projection")
	}
	lin, err := e.BuildLineage(ctx, LineageOptions{
		RepoID:      opts.RepoID,
		RepoRoot:    opts.RepoRoot,
		ComponentID: opts.ComponentID,
		Cursor:      opts.Rev,
		Limit:       opts.Limit,
	})
	if err != nil {
		return ComponentDetailProjectionV1{}, 0, err
	}
	wc, gr, err := e.loadWindow(ctx, opts.RepoRoot, opts.Rev, opts.Limit)
	if err != nil {
		return ComponentDetailProjectionV1{}, 0, err
	}
	headSnap, err := wc.getRevSnapshot(ctx, gr, wc.revisions[len(wc.revisions)-1].SHA)
	if err != nil {
		return ComponentDetailProjectionV1{}, 0, err
	}
	return buildComponentDetailFromLineage(wc, headSnap, lin, opts.Cursor)
}

func buildComponentDetailFromLineage(
	wc *windowCache,
	headSnap *revSnapshot,
	lin ComponentLineageResponse,
	cursor string,
) (ComponentDetailProjectionV1, int, error) {

	files := headSnap.CompFiles[lin.Component.ID]
	subMods := make([]string, 0, minInt(24, len(files)))
	contracts := []string{}
	for _, f := range files {
		if len(subMods) < 24 {
			subMods = append(subMods, path.Base(f.Path))
		}
		if IsContractFile(f.Path) && len(contracts) < 16 {
			contracts = append(contracts, f.Path)
		}
	}

	page := 0
	if cursor != "" {
		if p, err := strconv.Atoi(cursor); err == nil && p >= 0 {
			page = p
		}
	}
	const pageSize = 20
	start := page * pageSize
	if start > len(lin.KeyRevisions) {
		start = len(lin.KeyRevisions)
	}
	end := minInt(len(lin.KeyRevisions), start+pageSize)
	pageRevs := make([]ProjectionRevisionSummary, 0, end-start)
	for _, r := range lin.KeyRevisions[start:end] {
		pageRevs = append(pageRevs, toProjRev(r))
	}
	nextCursor := ""
	if end < len(lin.KeyRevisions) {
		nextCursor = strconv.Itoa(page + 1)
	}

	up := make([]ProjectionEdge, 0, len(lin.UpstreamDeps))
	for _, ed := range lin.UpstreamDeps {
		up = append(up, ProjectionEdge{From: ed.From, To: ed.To, Kind: ed.Kind, Recorded: ed.Recorded, EvidenceCount: ed.EvidenceCount})
	}
	down := make([]ProjectionEdge, 0, len(lin.DownstreamDeps))
	for _, ed := range lin.DownstreamDeps {
		down = append(down, ProjectionEdge{From: ed.From, To: ed.To, Kind: ed.Kind, Recorded: ed.Recorded, EvidenceCount: ed.EvidenceCount})
	}

	proj := ComponentDetailProjectionV1{
		SchemaVersion:     ComponentDetailSchema,
		Unit:              "component",
		GeneratedAt:       lin.GeneratedAt,
		ReadOnly:          true,
		RepoDigest:        wc.repoDigest,
		Component:         toProjComp(lin.Component),
		ArchitecturalRole: lin.ArchitecturalRole,
		SpecCitations:     lin.Component.SpecCitations,
		SubModules:        subMods,
		ExportedContracts: contracts,
		UpstreamEdges:     up,
		DownstreamEdges:   down,
		TotalTransforms:   lin.TotalTransforms,
		LineagePage:       pageRevs,
		NextCursor:        nextCursor,
		OriginatedWaves:   lin.OriginatedWaves,
		AbsorbedWaves:     lin.AbsorbedWaves,
	}
	raw, _ := json.Marshal(proj)
	proj.ByteSize = len(raw)
	return proj, len(raw), nil
}

func toProjComp(c ComponentNode) ProjectionComponent {
	sum := sha256.Sum256([]byte(c.ID))
	return ProjectionComponent{
		ID:             c.ID,
		Slug:           "cmp_" + hex.EncodeToString(sum[:5]),
		Layer:          c.Layer,
		Language:       c.Language,
		FileCount:      c.FileCount,
		Mass:           c.Mass,
		StabilityScore: c.StabilityScore,
		ChurnHeat:      c.ChurnHeat,
		TransformCount: c.TransformCount,
		X:              c.X,
		Y:              c.Y,
		W:              c.W,
		H:              c.H,
	}
}

func toProjRev(r RevisionNode) ProjectionRevisionSummary {
	out := ProjectionRevisionSummary{
		ShortSHA:          r.ShortSHA,
		Index:             r.Index,
		Timestamp:         r.Timestamp,
		PRNumber:          r.PRNumber,
		FilesChanged:      r.FilesChanged,
		Insertions:        r.Insertions,
		Deletions:         r.Deletions,
		TouchedComponents: r.TouchedComponents,
	}
	if r.GovernanceSummary != nil {
		out.ProofStatus = r.GovernanceSummary.ProofStatus
		out.ClaimsCount = r.GovernanceSummary.ClaimsCount
		out.RecordedChecks = r.GovernanceSummary.RecordedChecks
		out.RecordedClaims = r.GovernanceSummary.RecordedClaims
		out.DerivedIntent = truncateStr(firstNonEmpty(r.GovernanceSummary.DerivedIntent, r.GovernanceSummary.OriginalIntent), 160)
	}
	return out
}

func extractMilestoneEpochs(revs []RevisionNode, maxEpochs int) []MilestoneEpoch {
	type scored struct {
		rev   RevisionNode
		score int
	}
	list := make([]scored, 0, len(revs))
	for _, r := range revs {
		sc := len(r.TouchedComponents)*15 + len(r.SpecsTouched)*25 + minInt(100, (r.Insertions+r.Deletions)/25)
		list = append(list, scored{rev: r, score: sc})
	}
	sort.Slice(list, func(i, j int) bool {
		if list[i].score != list[j].score {
			return list[i].score > list[j].score
		}
		return list[i].rev.Index > list[j].rev.Index
	})
	if len(list) > maxEpochs {
		list = list[:maxEpochs]
	}
	sort.Slice(list, func(i, j int) bool {
		return list[i].rev.Index < list[j].rev.Index
	})
	out := make([]MilestoneEpoch, 0, len(list))
	for _, item := range list {
		r := item.rev
		out = append(out, MilestoneEpoch{
			ShortSHA:          r.ShortSHA,
			Timestamp:         r.Timestamp,
			PRNumber:          r.PRNumber,
			Label:             truncateStr(r.Subject, 96),
			ComponentsTouched: len(r.TouchedComponents),
			ChurnLines:        r.Insertions + r.Deletions,
			SpecsTouched:      r.SpecsTouched,
		})
	}
	return out
}

func sortedKeys(m map[string]bool) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

func sortedKeysObs[T any](m map[string]T) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

func minInt(a, b int) int {
	if a < b {
		return a
	}
	return b
}

func maxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}

func isProjectionDependency(edge ProjectionEdge) bool {
	if !edge.Recorded {
		return false
	}
	switch edge.Kind {
	case "import", "contract", "schema", "governance_boundary":
		return true
	default:
		return false
	}
}

func projectionDependencyCount(edges []ProjectionEdge) int {
	count := 0
	for _, edge := range edges {
		if isProjectionDependency(edge) {
			count++
		}
	}
	return count
}

func overviewDependencyCoverage(mf ManifoldResponse, proj *OverviewProjectionV1, treeSHA string) *ProjectionDependencyCoverage {
	count := projectionDependencyCount(proj.Edges)
	result := &ProjectionDependencyCoverage{
		SchemaVersion:     "darkmatter.dependency_coverage.v1",
		CommitSHA:         mf.SelectedRev,
		TreeSHA:           treeSHA,
		Status:            "unavailable",
		RecordedEdgeCount: count,
		EmittedEdgeCount:  count,
	}
	source := mf.RelationshipExtraction
	if !full40HexPattern.MatchString(mf.SelectedRev) || !full40HexPattern.MatchString(treeSHA) ||
		mf.Extraction == nil || source == nil || !source.Available {
		return result
	}
	ids := make(map[string]bool, len(proj.Components))
	for _, component := range proj.Components {
		if _, exists := ids[component.ID]; component.ID == "" || exists {
			return result
		}
		ids[component.ID] = component.FileCount > 0
	}
	for _, edge := range proj.Edges {
		if !edge.Recorded || edge.Kind == "spec_ref" {
			continue
		}
		if !isProjectionDependency(edge) || !ids[edge.From] || !ids[edge.To] {
			return result
		}
	}
	if source.SelectedFiles < source.EligibleFiles || source.ExaminedFiles < source.SelectedFiles ||
		source.OversizeFiles > 0 || mf.Extraction.DependencyInputPartial || source.RecordedEdges != len(proj.Edges) {
		result.Status = "partial"
		return result
	}
	for _, language := range mf.Extraction.SupportedLanguages {
		switch language {
		case "go", "rust", "typescript", "javascript", "python", "sql":
			result.Status = "none_recorded"
			if count > 0 {
				result.Status = "recorded"
			}
			return result
		}
	}
	result.Status = "unsupported"
	return result
}

// Reserve room for byte_size, which is added after measuring the encoded unit.
func boundOverviewRecords(proj *OverviewProjectionV1) ([]byte, error) {
	const budget = MaxProjectionUnitBytes - 32
	raw, err := json.Marshal(proj)
	for err == nil && len(raw) > budget && len(proj.Revisions) > 10 {
		proj.Revisions = proj.Revisions[len(proj.Revisions)/4:]
		raw, err = json.Marshal(proj)
	}
	for err == nil && len(raw) > budget && len(proj.Edges) > 32 {
		proj.Edges = proj.Edges[:len(proj.Edges)/2]
		coverage := proj.DependencyCoverage
		coverage.EmittedEdgeCount = projectionDependencyCount(proj.Edges)
		if coverage.Status == "recorded" && coverage.EmittedEdgeCount < coverage.RecordedEdgeCount {
			coverage.Status = "partial"
		}
		raw, err = json.Marshal(proj)
	}
	if err != nil {
		return nil, fmt.Errorf("encode overview projection: %w", err)
	}
	if len(raw) > budget {
		return nil, fmt.Errorf("overview projection exceeds %d-byte unit ceiling", MaxProjectionUnitBytes)
	}
	return raw, nil
}
