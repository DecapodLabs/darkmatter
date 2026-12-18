package manifold

import (
	"context"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

func ClassifyNodeKind(compID, layer string, files []treeEntry) string {
	low := strings.ToLower(compID)
	switch {
	case layer == "governance":
		return "governance"
	case layer == "verification":
		return "verification"
	case layer == "data":
		return "storage"
	case strings.Contains(low, "contract") || strings.Contains(low, "protocol") || strings.Contains(low, "schema") || strings.Contains(low, "snapshot"):
		return "contract"
	case layer == "interface":
		return "interface"
	case layer == "surface":
		return "surface"
	}
	contractCount := 0
	for _, f := range files {
		if IsContractFile(f.Path) {
			contractCount++
		}
	}
	if len(files) > 0 && contractCount*2 >= len(files) {
		return "contract"
	}
	return "component"
}

type graphCoord struct {
	X, Y      float64
	ClusterID string
}

func computeSpatialGraphLayout(unionIDs []string, edges []RelationshipEdge, peakMass map[string]float64) (map[string]graphCoord, *SpatialGraphMeta) {
	idSet := make(map[string]bool, len(unionIDs))
	for _, id := range unionIDs {
		idSet[id] = true
	}

	outAdj := make(map[string][]string, len(unionIDs))
	inAdj := make(map[string][]string, len(unionIDs))
	deg := make(map[string]int, len(unionIDs))

	seenPair := map[string]bool{}
	for _, e := range edges {
		if !idSet[e.From] || !idSet[e.To] || e.From == e.To {
			continue
		}
		key := e.From + "\x00" + e.To
		if seenPair[key] {
			continue
		}
		seenPair[key] = true
		outAdj[e.From] = append(outAdj[e.From], e.To)
		inAdj[e.To] = append(inAdj[e.To], e.From)
		deg[e.From]++
		deg[e.To]++
	}
	for k := range outAdj {
		sort.Strings(outAdj[k])
	}
	for k := range inAdj {
		sort.Strings(inAdj[k])
	}

	cycles := detectCycles(unionIDs, outAdj)
	inCycleSet := map[string]bool{}
	for _, cyc := range cycles {
		for _, id := range cyc {
			inCycleSet[id] = true
		}
	}

	var connected, isolated []string
	for _, id := range unionIDs {
		if deg[id] > 0 {
			connected = append(connected, id)
		} else {
			isolated = append(isolated, id)
		}
	}
	sort.Strings(connected)
	sort.Strings(isolated)

	stratumRank := map[string]int{
		"surface":      0,
		"interface":    1,
		"domain":       2,
		"data":         3,
		"governance":   4,
		"verification": 0,
	}

	rank := make(map[string]int, len(connected))
	for _, id := range connected {
		r := stratumRank[ClassifyLayer(id)]

		if len(inAdj[id]) == 0 && len(outAdj[id]) > 0 {
			if r > 0 {
				r--
			}
		} else if len(outAdj[id]) == 0 && len(inAdj[id]) > 0 {
			if r < 4 {
				r++
			}
		}
		rank[id] = r
	}

	for pass := 0; pass < 3; pass++ {
		nextRank := make(map[string]int, len(connected))
		for _, id := range connected {
			cur := rank[id]
			if !inCycleSet[id] && len(inAdj[id]) > 0 {
				maxPred := -1
				for _, p := range inAdj[id] {
					if rank[p] > maxPred {
						maxPred = rank[p]
					}
				}
				if maxPred >= 0 && cur <= maxPred && maxPred < 5 {
					cur = maxPred + 1
				}
			}
			if cur > 5 {
				cur = 5
			}
			nextRank[id] = cur
		}
		rank = nextRank
	}

	cols := make([][]string, 6)
	for _, id := range connected {
		c := rank[id]
		if c < 0 {
			c = 0
		}
		if c >= len(cols) {
			c = len(cols) - 1
		}
		cols[c] = append(cols[c], id)
	}
	for c := range cols {
		sort.Slice(cols[c], func(i, j int) bool {
			di, dj := deg[cols[c][i]], deg[cols[c][j]]
			if di != dj {
				return di > dj
			}
			return cols[c][i] < cols[c][j]
		})
	}

	posInCol := map[string]float64{}
	updatePositions := func() {
		for _, col := range cols {
			for idx, id := range col {
				posInCol[id] = float64(idx)
			}
		}
	}
	updatePositions()
	for pass := 0; pass < 2; pass++ {
		for c := 1; c < len(cols); c++ {
			col := cols[c]
			if len(col) <= 1 {
				continue
			}
			bary := make(map[string]float64, len(col))
			for i, id := range col {
				sum := 0.0
				cnt := 0.0
				for _, p := range inAdj[id] {
					if rank[p] < c {
						sum += posInCol[p]
						cnt++
					}
				}
				if cnt > 0 {
					bary[id] = sum / cnt
				} else {
					bary[id] = float64(i)
				}
			}
			sort.SliceStable(col, func(i, j int) bool {
				if math.Abs(bary[col[i]]-bary[col[j]]) > 0.01 {
					return bary[col[i]] < bary[col[j]]
				}
				return col[i] < col[j]
			})
			cols[c] = col
			updatePositions()
		}
	}

	const (
		marginX    = 96.0
		marginY    = 84.0
		colGapX    = 255.0
		rowGapY    = 92.0
		maxPerCol  = 8
		subColGapX = 195.0
	)

	coords := make(map[string]graphCoord, len(unionIDs))
	clusters := make([]SpatialCluster, 0, 8)
	curX := marginX
	maxY := 520.0

	colLabels := []string{"Entry & Verification", "Interfaces & Contracts", "Core Domain", "Data & State", "Governance & Specs", "Foundations"}
	colLayers := []string{"surface", "interface", "domain", "data", "governance", "governance"}

	for c, col := range cols {
		if len(col) == 0 {
			continue
		}
		numSubCols := (len(col) + maxPerCol - 1) / maxPerCol
		clusterMinX := curX - 42
		clusterMinY := marginY - 38
		clusterMaxX := curX + 42
		clusterMaxY := marginY + 38

		for idx, id := range col {
			sub := idx / maxPerCol
			row := idx % maxPerCol
			x := curX + float64(sub)*subColGapX

			if row%2 == 1 && len(col) > 3 {
				x += 18
			}
			y := marginY + float64(row)*rowGapY
			cid := fmt.Sprintf("rank-%d", c)
			coords[id] = graphCoord{
				X:         math.Round(x*10) / 10,
				Y:         math.Round(y*10) / 10,
				ClusterID: cid,
			}
			if x+88 > clusterMaxX {
				clusterMaxX = x + 88
			}
			if y+46 > clusterMaxY {
				clusterMaxY = y + 46
			}
			if y+96 > maxY {
				maxY = y + 96
			}
		}

		clusters = append(clusters, SpatialCluster{
			ID:         fmt.Sprintf("rank-%d", c),
			Label:      colLabels[c],
			Layer:      colLayers[c],
			Components: append([]string(nil), col...),
			X:          math.Round(clusterMinX*10) / 10,
			Y:          math.Round(clusterMinY*10) / 10,
			W:          math.Round((clusterMaxX-clusterMinX)*10) / 10,
			H:          math.Round((clusterMaxY-clusterMinY)*10) / 10,
		})

		curX += float64(numSubCols-1)*subColGapX + colGapX
	}

	canvasW := math.Max(1280.0, curX+96.0)
	canvasH := math.Max(680.0, maxY+40.0)

	if len(isolated) > 0 {
		isoStartY := marginY
		if len(connected) > 0 {
			isoStartY = maxY + 42.0
		}
		perRow := 5
		if len(isolated) <= 8 {
			perRow = 4
		}
		isoColStep := 228.0
		isoRowStep := 86.0
		clusterMinX := marginX - 42
		clusterMinY := isoStartY - 38
		clusterMaxX := marginX + 120
		clusterMaxY := isoStartY + 44

		for idx, id := range isolated {
			colIdx := idx % perRow
			rowIdx := idx / perRow
			x := marginX + float64(colIdx)*isoColStep
			y := isoStartY + float64(rowIdx)*isoRowStep
			coords[id] = graphCoord{
				X:         math.Round(x*10) / 10,
				Y:         math.Round(y*10) / 10,
				ClusterID: "isolated",
			}
			if x+100 > clusterMaxX {
				clusterMaxX = x + 100
			}
			if y+46 > clusterMaxY {
				clusterMaxY = y + 46
			}
			if x+140 > canvasW {
				canvasW = x + 140
			}
			if y+96 > canvasH {
				canvasH = y + 96
			}
		}

		label := "Independent Components (0 recorded links)"
		if len(connected) == 0 {
			label = "Repository Components (no cross-component links recorded)"
		}
		clusters = append(clusters, SpatialCluster{
			ID:         "isolated",
			Label:      label,
			Layer:      "domain",
			Components: append([]string(nil), isolated...),
			X:          math.Round(clusterMinX*10) / 10,
			Y:          math.Round(clusterMinY*10) / 10,
			W:          math.Round((clusterMaxX-clusterMinX)*10) / 10,
			H:          math.Round((clusterMaxY-clusterMinY)*10) / 10,
		})
	}

	matrixOrder := make([]string, 0, len(unionIDs))
	for _, col := range cols {
		matrixOrder = append(matrixOrder, col...)
	}
	matrixOrder = append(matrixOrder, isolated...)

	return coords, &SpatialGraphMeta{
		CanvasW:     math.Round(canvasW),
		CanvasH:     math.Round(canvasH),
		Clusters:    clusters,
		Cycles:      cycles,
		MatrixOrder: matrixOrder,
	}
}

func detectCycles(nodes []string, adj map[string][]string) [][]string {
	index := 0
	indices := make(map[string]int, len(nodes))
	lowlink := make(map[string]int, len(nodes))
	onStack := make(map[string]bool, len(nodes))
	var stack []string
	var cycles [][]string

	var strongConnect func(v string)
	strongConnect = func(v string) {
		index++
		indices[v] = index
		lowlink[v] = index
		stack = append(stack, v)
		onStack[v] = true

		for _, w := range adj[v] {
			if indices[w] == 0 {
				strongConnect(w)
				if lowlink[w] < lowlink[v] {
					lowlink[v] = lowlink[w]
				}
			} else if onStack[w] {
				if indices[w] < lowlink[v] {
					lowlink[v] = indices[w]
				}
			}
		}

		if lowlink[v] == indices[v] {
			var scc []string
			for {
				w := stack[len(stack)-1]
				stack = stack[:len(stack)-1]
				onStack[w] = false
				scc = append(scc, w)
				if w == v {
					break
				}
			}
			if len(scc) >= 2 {
				sort.Strings(scc)
				cycles = append(cycles, scc)
			}
		}
	}

	sorted := append([]string(nil), nodes...)
	sort.Strings(sorted)
	for _, v := range sorted {
		if indices[v] == 0 {
			strongConnect(v)
		}
	}
	sort.Slice(cycles, func(i, j int) bool {
		return cycles[i][0] < cycles[j][0]
	})
	return cycles
}

func ReadEmergingWorkspaces(ctx context.Context, repoRoot string) *EmergingOverlay {
	out := &EmergingOverlay{
		Workspaces:        []EmergingWorkspace{},
		TouchedComponents: map[string][]string{},
		Disclaimer:        "Observed in-flight workspace changes; not yet accepted on the canonical branch.",
	}
	wsRoot := filepath.Join(repoRoot, ".decapod", "workspaces")
	entries, err := os.ReadDir(wsRoot)
	if err != nil {
		return out
	}

	compWorkspaces := map[string]map[string]bool{}
	const maxWorktrees = 16
	inspected := 0

	for _, ent := range entries {
		if !ent.IsDir() || strings.HasPrefix(ent.Name(), ".") {
			continue
		}
		if inspected >= maxWorktrees {
			break
		}
		wtPath := filepath.Join(wsRoot, ent.Name())
		if _, err := os.Stat(filepath.Join(wtPath, ".git")); err != nil {
			continue
		}
		inspected++

		wtGR := newGitRunner(wtPath)
		brBytes, err := wtGR.run(ctx, "branch", "--show-current")
		if err != nil {
			continue
		}
		branch := strings.TrimSpace(string(brBytes))
		if branch == "" {
			branch = ent.Name()
		}

		stBytes, _ := wtGR.run(ctx, "status", "--porcelain", "--untracked-files=normal")

		compSet := map[string]bool{}
		var samples []string
		modCount := 0
		for _, line := range strings.Split(string(stBytes), "\n") {
			if len(line) < 4 {
				continue
			}
			p := strings.TrimSpace(line[3:])
			if idx := strings.Index(p, " -> "); idx >= 0 {
				p = strings.TrimSpace(p[idx+4:])
			}
			if p == "" || strings.HasPrefix(p, ".decapod/data/") || strings.HasPrefix(p, ".decapod/workspaces/") {
				continue
			}
			modCount++
			cid := ComponentIDForPath(p)
			compSet[cid] = true
			if len(samples) < 6 {
				samples = append(samples, p)
			}
		}

		if diffBytes, err := wtGR.run(ctx, "diff", "--name-only", "origin/HEAD...HEAD"); err == nil && len(diffBytes) > 0 {
			for _, p := range strings.Split(strings.TrimSpace(string(diffBytes)), "\n") {
				p = strings.TrimSpace(p)
				if p == "" || strings.HasPrefix(p, ".decapod/data/") {
					continue
				}
				modCount++
				cid := ComponentIDForPath(p)
				compSet[cid] = true
				if len(samples) < 6 {
					samples = append(samples, p)
				}
			}
		}

		if modCount == 0 {
			continue
		}
		var touched []string
		for cid := range compSet {
			touched = append(touched, cid)
			if compWorkspaces[cid] == nil {
				compWorkspaces[cid] = map[string]bool{}
			}
			compWorkspaces[cid][branch] = true
		}
		sort.Strings(touched)
		out.Workspaces = append(out.Workspaces, EmergingWorkspace{
			Name:              ent.Name(),
			Branch:            branch,
			ModifiedFiles:     modCount,
			TouchedComponents: touched,
			SamplePaths:       samples,
		})
	}

	for cid, wsMap := range compWorkspaces {
		var list []string
		for b := range wsMap {
			list = append(list, b)
		}
		sort.Strings(list)
		out.TouchedComponents[cid] = list
		if len(list) >= 2 {
			out.ConflictingComponents = append(out.ConflictingComponents, ComponentConflict{
				ComponentID: cid,
				Workspaces:  list,
			})
		}
	}
	sort.Slice(out.ConflictingComponents, func(i, j int) bool {
		return out.ConflictingComponents[i].ComponentID < out.ConflictingComponents[j].ComponentID
	})
	return out
}

func ComputeManifoldSignals(components []ComponentNode, edges []RelationshipEdge, sg *SpatialGraphMeta, cov *ExtractionCoverage, emerging *EmergingOverlay) []EngineeringSignal {
	var sigs []EngineeringSignal

	if sg != nil && len(sg.Cycles) > 0 {
		var comps []string
		for _, cyc := range sg.Cycles {
			comps = append(comps, cyc...)
		}
		sigs = append(sigs, EngineeringSignal{
			ID:         "sig:dependency_cycles",
			Kind:       "dependency_cycle",
			Severity:   "medium",
			Title:      fmt.Sprintf("%d recorded dependency cycle(s)", len(sg.Cycles)),
			Detail:     "Circular static references detected across components via Tarjan SCC analysis.",
			Count:      len(sg.Cycles),
			Components: comps,
		})
	}

	var hubs []string
	for _, c := range components {
		if c.PresentAtRev && c.InDegree >= 6 {
			hubs = append(hubs, c.ID)
		}
	}
	if len(hubs) > 0 {
		sigs = append(sigs, EngineeringSignal{
			ID:         "sig:architectural_coupling",
			Kind:       "architectural_coupling",
			Severity:   "info",
			Title:      fmt.Sprintf("%d high fan-in coupling hub(s)", len(hubs)),
			Detail:     "Components with 6+ recorded dependents; changes carry broad downstream blast radius.",
			Count:      len(hubs),
			Components: hubs,
		})
	}

	if emerging != nil && len(emerging.ConflictingComponents) > 0 {
		var comps []string
		for _, cc := range emerging.ConflictingComponents {
			comps = append(comps, cc.ComponentID)
		}
		sigs = append(sigs, EngineeringSignal{
			ID:         "sig:conflicting_workspaces",
			Kind:       "conflicting_workspaces",
			Severity:   "high",
			Title:      fmt.Sprintf("%d component(s) touched by multiple active workspaces", len(emerging.ConflictingComponents)),
			Detail:     "Concurrent governed worktrees are modifying overlapping architectural components.",
			Count:      len(emerging.ConflictingComponents),
			Components: comps,
		})
	}

	if cov != nil && (cov.EdgeStatus == "unsupported_extraction" || cov.EdgeStatus == "none_recorded") {
		sigs = append(sigs, EngineeringSignal{
			ID:       "sig:extraction_disclosure",
			Kind:     "extraction_limited",
			Severity: "info",
			Title:    "Sparse recorded relationship graph",
			Detail:   cov.Disclosure,
			Count:    cov.RecordedEdgeCount,
		})
	}

	return sigs
}
