package manifold

import (
	"fmt"
	"sort"
	"strings"
)

const (
	SurgicalTopologySchemaVersion = "darkmatter.surgical_topology.v1"
	SurgicalMFASDefaultMaxK       = 4
	SurgicalMFASMaxAllowedK       = 4
	SurgicalMFASExactEdgeLimit    = 24

	MFASProofExactMinimal      = "exact_minimal"
	MFASProofBoundedUpperBound = "bounded_upper_bound_not_proven_minimal"
	MFASProofAcyclic           = "acyclic_zero_cut"
)

type StratumEdge struct {
	From     string `json:"from"`
	To       string `json:"to"`
	EdgeKind string `json:"edge_kind"`
	Weight   int    `json:"weight"`
}

type StratumGraph struct {
	Stratum  string
	Nodes    []string
	NodeByID map[string]CodebaseComponentNode
	Edges    []StratumEdge
	OutAdj   [][]int
	InAdj    [][]int
	UndirAdj [][]int
	IdxOf    map[string]int
}

type ArticulationPoint struct {
	ModuleID        string   `json:"module_id"`
	ExtraSplits     int      `json:"extra_splits"`
	UndirDegree     int      `json:"undir_degree"`
	BridgeCount     int      `json:"bridge_count"`
	CBDir           float64  `json:"cb_dir"`
	CBUndir         float64  `json:"cb_undir"`
	IncidentBridges []string `json:"incident_bridges,omitempty"`
}

type UndirectedBridge struct {
	From           string        `json:"from"`
	To             string        `json:"to"`
	DirectedEdges  []StratumEdge `json:"directed_edges"`
	ComponentSizes [2]int        `json:"component_sizes"`
}

type ArticulationAndBridgesResult struct {
	Stratum            string              `json:"stratum"`
	V                  int                 `json:"v"`
	EUndir             int                 `json:"e_undir"`
	ArticulationPoints []ArticulationPoint `json:"articulation_points"`
	Bridges            []UndirectedBridge  `json:"bridges"`
}

type SCCMFASResult struct {
	SCCIndex        int           `json:"scc_index"`
	Members         []string      `json:"members"`
	NodeCount       int           `json:"node_count"`
	InternalEdges   int           `json:"internal_edges"`
	CutSize         int           `json:"cut_size"`
	CutEdges        []StratumEdge `json:"cut_edges"`
	SolverProof     string        `json:"solver_proof"`
	ExactLowerBound int           `json:"exact_lower_bound,omitempty"`
	VerifiedAcyclic bool          `json:"verified_acyclic"`
}

type BoundedMFASResult struct {
	Stratum       string          `json:"stratum"`
	MaxK          int             `json:"max_k"`
	SCCCount      int             `json:"scc_count"`
	TotalCutEdges int             `json:"total_cut_edges"`
	AllExact      bool            `json:"all_exact"`
	SCCs          []SCCMFASResult `json:"sccs"`
}

type SurgicalTopologyResult struct {
	SchemaVersion      string                       `json:"schema_version"`
	Stratum            string                       `json:"stratum"`
	ArticulationResult ArticulationAndBridgesResult `json:"articulation_and_bridges"`
	MFASResult         BoundedMFASResult            `json:"mfas"`
}

func BuildStratumGraph(components []CodebaseComponentNode, edges []CodebaseDependencyEdge, stratum string) StratumGraph {
	st := strings.ToLower(strings.TrimSpace(stratum))
	if st != "full_graph" {
		st = "code_graph"
	}
	includeSpecRef := st == "full_graph"

	nodeByID := make(map[string]CodebaseComponentNode, len(components))
	ids := make([]string, 0, len(components))
	for _, c := range components {
		if strings.EqualFold(c.ChangeKind, "removed") {
			continue
		}
		if _, exists := nodeByID[c.ID]; !exists {
			nodeByID[c.ID] = c
			ids = append(ids, c.ID)
		}
	}
	sort.Strings(ids)
	n := len(ids)
	idxOf := make(map[string]int, n)
	for i, id := range ids {
		idxOf[id] = i
	}

	type pair struct{ u, v int }
	dirEdgeMap := make(map[pair]StratumEdge, len(edges))
	undirSeen := make(map[pair]bool, len(edges))
	outAdj := make([][]int, n)
	inAdj := make([][]int, n)
	undirAdj := make([][]int, n)

	for _, e := range edges {
		if strings.EqualFold(e.ChangeKind, "removed") {
			continue
		}
		if !includeSpecRef && e.EdgeKind != "import" {
			continue
		}
		u, uOK := idxOf[e.From]
		v, vOK := idxOf[e.To]
		if !uOK || !vOK || u == v {
			continue
		}
		w := e.Weight
		if w <= 0 {
			w = 1
		}
		pk := pair{u: u, v: v}
		if prev, exists := dirEdgeMap[pk]; exists {
			prev.Weight += w
			dirEdgeMap[pk] = prev
		} else {
			kind := strings.TrimSpace(e.EdgeKind)
			if kind == "" {
				kind = "import"
			}
			dirEdgeMap[pk] = StratumEdge{
				From:     ids[u],
				To:       ids[v],
				EdgeKind: kind,
				Weight:   w,
			}
			outAdj[u] = append(outAdj[u], v)
			inAdj[v] = append(inAdj[v], u)
		}
		a, b := u, v
		if a > b {
			a, b = b, a
		}
		upk := pair{u: a, v: b}
		if !undirSeen[upk] {
			undirSeen[upk] = true
			undirAdj[a] = append(undirAdj[a], b)
			undirAdj[b] = append(undirAdj[b], a)
		}
	}

	stratumEdges := make([]StratumEdge, 0, len(dirEdgeMap))
	for _, se := range dirEdgeMap {
		stratumEdges = append(stratumEdges, se)
	}
	sort.Slice(stratumEdges, func(i, j int) bool {
		if stratumEdges[i].From != stratumEdges[j].From {
			return stratumEdges[i].From < stratumEdges[j].From
		}
		return stratumEdges[i].To < stratumEdges[j].To
	})

	for i := 0; i < n; i++ {
		sort.Ints(outAdj[i])
		sort.Ints(inAdj[i])
		sort.Ints(undirAdj[i])
	}

	return StratumGraph{
		Stratum:  st,
		Nodes:    ids,
		NodeByID: nodeByID,
		Edges:    stratumEdges,
		OutAdj:   outAdj,
		InAdj:    inAdj,
		UndirAdj: undirAdj,
		IdxOf:    idxOf,
	}
}

func ComputeSurgicalTopology(components []CodebaseComponentNode, edges []CodebaseDependencyEdge, stratum string, maxK int) SurgicalTopologyResult {
	g := BuildStratumGraph(components, edges, stratum)
	return SurgicalTopologyResult{
		SchemaVersion:      SurgicalTopologySchemaVersion,
		Stratum:            g.Stratum,
		ArticulationResult: ComputeArticulationAndBridges(g),
		MFASResult:         ComputeBoundedMFAS(g, maxK),
	}
}

func ComputeArticulationAndBridges(g StratumGraph) ArticulationAndBridgesResult {
	n := len(g.Nodes)
	eUndir := 0
	for i := 0; i < n; i++ {
		eUndir += len(g.UndirAdj[i])
	}
	eUndir /= 2

	if n == 0 {
		return ArticulationAndBridgesResult{
			Stratum:            g.Stratum,
			V:                  0,
			EUndir:             0,
			ArticulationPoints: []ArticulationPoint{},
			Bridges:            []UndirectedBridge{},
		}
	}

	type pair struct{ a, b int }
	dirByUndir := make(map[pair][]StratumEdge, len(g.Edges))
	for _, e := range g.Edges {
		u := g.IdxOf[e.From]
		v := g.IdxOf[e.To]
		a, b := u, v
		if a > b {
			a, b = b, a
		}
		dirByUndir[pair{a: a, b: b}] = append(dirByUndir[pair{a: a, b: b}], e)
	}

	compOf := make([]int, n)
	for i := 0; i < n; i++ {
		compOf[i] = -1
	}
	compSizes := make([]int, 0)
	for i := 0; i < n; i++ {
		if compOf[i] >= 0 {
			continue
		}
		cid := len(compSizes)
		q := []int{i}
		compOf[i] = cid
		sz := 0
		for head := 0; head < len(q); head++ {
			cur := q[head]
			sz++
			for _, nb := range g.UndirAdj[cur] {
				if compOf[nb] < 0 {
					compOf[nb] = cid
					q = append(q, nb)
				}
			}
		}
		compSizes = append(compSizes, sz)
	}

	disc := make([]int, n)
	low := make([]int, n)
	parent := make([]int, n)
	subtreeSize := make([]int, n)
	extraSplits := make([]int, n)
	isArticulation := make([]bool, n)
	for i := 0; i < n; i++ {
		disc[i] = -1
		parent[i] = -1
	}
	timer := 0
	type bridgePair struct {
		u, v      int
		childSize int
		compTotal int
	}
	rawBridges := make([]bridgePair, 0)

	var dfs func(u int)
	dfs = func(u int) {
		disc[u] = timer
		low[u] = timer
		timer++
		subtreeSize[u] = 1
		children := 0

		for _, v := range g.UndirAdj[u] {
			if disc[v] == -1 {
				parent[v] = u
				children++
				dfs(v)
				subtreeSize[u] += subtreeSize[v]
				if low[v] < low[u] {
					low[u] = low[v]
				}
				if parent[u] != -1 && low[v] >= disc[u] {
					isArticulation[u] = true
					extraSplits[u]++
				}
				if low[v] > disc[u] {
					rawBridges = append(rawBridges, bridgePair{
						u:         u,
						v:         v,
						childSize: subtreeSize[v],
						compTotal: compSizes[compOf[u]],
					})
				}
			} else if v != parent[u] {
				if disc[v] < low[u] {
					low[u] = disc[v]
				}
			}
		}
		if parent[u] == -1 && children >= 2 {
			isArticulation[u] = true
			extraSplits[u] = children - 1
		}
	}

	for i := 0; i < n; i++ {
		if disc[i] == -1 {
			dfs(i)
		}
	}

	bridges := make([]UndirectedBridge, 0, len(rawBridges))
	bridgeIncident := make(map[int][]string)
	for _, bp := range rawBridges {
		a, b := bp.u, bp.v
		if a > b {
			a, b = b, a
		}
		szA := bp.childSize
		szB := bp.compTotal - bp.childSize
		if szA > szB {
			szA, szB = szB, szA
		}
		dirEdges := append([]StratumEdge(nil), dirByUndir[pair{a: a, b: b}]...)
		label := fmt.Sprintf("%s <-> %s", g.Nodes[a], g.Nodes[b])
		bridgeIncident[a] = append(bridgeIncident[a], label)
		bridgeIncident[b] = append(bridgeIncident[b], label)
		bridges = append(bridges, UndirectedBridge{
			From:           g.Nodes[a],
			To:             g.Nodes[b],
			DirectedEdges:  dirEdges,
			ComponentSizes: [2]int{szA, szB},
		})
	}
	sort.Slice(bridges, func(i, j int) bool {
		if bridges[i].From != bridges[j].From {
			return bridges[i].From < bridges[j].From
		}
		return bridges[i].To < bridges[j].To
	})

	cbDir := computeBrandesBetweenness(n, g.OutAdj, true)
	cbUndir := computeBrandesBetweenness(n, g.UndirAdj, false)

	aps := make([]ArticulationPoint, 0)
	for i := 0; i < n; i++ {
		if !isArticulation[i] {
			continue
		}
		inc := bridgeIncident[i]
		sort.Strings(inc)
		aps = append(aps, ArticulationPoint{
			ModuleID:        g.Nodes[i],
			ExtraSplits:     extraSplits[i],
			UndirDegree:     len(g.UndirAdj[i]),
			BridgeCount:     len(inc),
			CBDir:           round6(cbDir[i]),
			CBUndir:         round6(cbUndir[i]),
			IncidentBridges: inc,
		})
	}
	sort.Slice(aps, func(i, j int) bool {
		if aps[i].ExtraSplits != aps[j].ExtraSplits {
			return aps[i].ExtraSplits > aps[j].ExtraSplits
		}
		if aps[i].BridgeCount != aps[j].BridgeCount {
			return aps[i].BridgeCount > aps[j].BridgeCount
		}
		return aps[i].ModuleID < aps[j].ModuleID
	})

	return ArticulationAndBridgesResult{
		Stratum:            g.Stratum,
		V:                  n,
		EUndir:             eUndir,
		ArticulationPoints: aps,
		Bridges:            bridges,
	}
}

func ComputeBoundedMFAS(g StratumGraph, maxK int) BoundedMFASResult {
	if maxK <= 0 {
		maxK = SurgicalMFASDefaultMaxK
	}
	if maxK > SurgicalMFASMaxAllowedK {
		maxK = SurgicalMFASMaxAllowedK
	}

	sccs, _ := computeTarjanSCCs(len(g.Nodes), g.OutAdj, g.Nodes)
	if len(sccs) == 0 {
		return BoundedMFASResult{
			Stratum:       g.Stratum,
			MaxK:          maxK,
			SCCCount:      0,
			TotalCutEdges: 0,
			AllExact:      true,
			SCCs:          []SCCMFASResult{},
		}
	}

	results := make([]SCCMFASResult, 0, len(sccs))
	totalCut := 0
	allExact := true

	for sccIdx, members := range sccs {
		localIdx := make(map[string]int, len(members))
		for i, id := range members {
			localIdx[id] = i
		}
		type localEdge struct {
			u, v int
			edge StratumEdge
		}
		internal := make([]localEdge, 0)
		for _, e := range g.Edges {
			u, uOK := localIdx[e.From]
			v, vOK := localIdx[e.To]
			if uOK && vOK && u != v {
				internal = append(internal, localEdge{u: u, v: v, edge: e})
			}
		}
		sort.Slice(internal, func(i, j int) bool {
			if internal[i].u != internal[j].u {
				return internal[i].u < internal[j].u
			}
			return internal[i].v < internal[j].v
		})

		m := len(internal)
		kNodes := len(members)

		edgeU := make([]int, m)
		edgeV := make([]int, m)
		for i, le := range internal {
			edgeU[i] = le.u
			edgeV[i] = le.v
		}

		var chosenIdx []int
		proof := MFASProofBoundedUpperBound
		lowerBound := 0

		if m == 0 {
			proof = MFASProofAcyclic
			chosenIdx = nil
		} else if m <= SurgicalMFASExactEdgeLimit {
			foundExact := false
			limitK := maxK
			if limitK > m {
				limitK = m
			}
			for k := 1; k <= limitK; k++ {
				if sol, ok := findExactMFASOfSize(kNodes, edgeU, edgeV, k); ok {
					chosenIdx = sol
					proof = MFASProofExactMinimal
					lowerBound = k
					foundExact = true
					break
				}
			}
			if !foundExact {
				lowerBound = limitK + 1
				chosenIdx = computeGreedyELSFeedbackArcSet(kNodes, edgeU, edgeV)
				proof = MFASProofBoundedUpperBound
				allExact = false
			}
		} else {
			chosenIdx = computeGreedyELSFeedbackArcSet(kNodes, edgeU, edgeV)
			proof = MFASProofBoundedUpperBound
			allExact = false
		}

		sort.Ints(chosenIdx)
		cutEdges := make([]StratumEdge, 0, len(chosenIdx))
		removedMask := make([]bool, m)
		for _, idx := range chosenIdx {
			removedMask[idx] = true
			cutEdges = append(cutEdges, internal[idx].edge)
		}
		verifiedAcyclic := isInducedDAG(kNodes, edgeU, edgeV, removedMask)

		results = append(results, SCCMFASResult{
			SCCIndex:        sccIdx,
			Members:         append([]string(nil), members...),
			NodeCount:       kNodes,
			InternalEdges:   m,
			CutSize:         len(cutEdges),
			CutEdges:        cutEdges,
			SolverProof:     proof,
			ExactLowerBound: lowerBound,
			VerifiedAcyclic: verifiedAcyclic,
		})
		totalCut += len(cutEdges)
	}

	return BoundedMFASResult{
		Stratum:       g.Stratum,
		MaxK:          maxK,
		SCCCount:      len(results),
		TotalCutEdges: totalCut,
		AllExact:      allExact,
		SCCs:          results,
	}
}

func isInducedDAG(n int, edgeU, edgeV []int, removed []bool) bool {
	inDeg := make([]int, n)
	adj := make([][]int, n)
	for i := range edgeU {
		if removed[i] {
			continue
		}
		adj[edgeU[i]] = append(adj[edgeU[i]], edgeV[i])
		inDeg[edgeV[i]]++
	}
	queue := make([]int, 0, n)
	for i := 0; i < n; i++ {
		if inDeg[i] == 0 {
			queue = append(queue, i)
		}
	}
	visited := 0
	for head := 0; head < len(queue); head++ {
		u := queue[head]
		visited++
		for _, v := range adj[u] {
			inDeg[v]--
			if inDeg[v] == 0 {
				queue = append(queue, v)
			}
		}
	}
	return visited == n
}

func findShortestCycleEdges(n int, edgeU, edgeV []int, removed []bool) []int {
	type adjEdge struct {
		to  int
		idx int
	}
	adj := make([][]adjEdge, n)
	for i := range edgeU {
		if removed[i] {
			continue
		}
		adj[edgeU[i]] = append(adj[edgeU[i]], adjEdge{to: edgeV[i], idx: i})
	}

	var bestCycle []int
	parentNode := make([]int, n)
	parentEdge := make([]int, n)
	dist := make([]int, n)

	for start := 0; start < n; start++ {
		if len(adj[start]) == 0 {
			continue
		}
		for i := 0; i < n; i++ {
			dist[i] = -1
			parentNode[i] = -1
			parentEdge[i] = -1
		}
		q := make([]int, 0, n)

		for _, ae := range adj[start] {
			if dist[ae.to] == -1 {
				dist[ae.to] = 1
				parentNode[ae.to] = start
				parentEdge[ae.to] = ae.idx
				q = append(q, ae.to)
			}
		}
		for head := 0; head < len(q); head++ {
			u := q[head]
			if len(bestCycle) > 0 && dist[u] >= len(bestCycle) {
				break
			}
			for _, ae := range adj[u] {
				if ae.to == start {
					cycleLen := dist[u] + 1
					if len(bestCycle) == 0 || cycleLen < len(bestCycle) {
						cyc := make([]int, 0, cycleLen)
						cyc = append(cyc, ae.idx)
						cur := u
						for cur != start && cur != -1 {
							cyc = append(cyc, parentEdge[cur])
							cur = parentNode[cur]
						}
						sort.Ints(cyc)
						bestCycle = cyc
					}
					break
				}
				if dist[ae.to] == -1 {
					dist[ae.to] = dist[u] + 1
					parentNode[ae.to] = u
					parentEdge[ae.to] = ae.idx
					q = append(q, ae.to)
				}
			}
		}
		if len(bestCycle) == 2 {

			return bestCycle
		}
	}
	return bestCycle
}

func findExactMFASOfSize(n int, edgeU, edgeV []int, k int) ([]int, bool) {
	m := len(edgeU)
	removed := make([]bool, m)
	var best []int
	cur := make([]int, 0, k)

	lexLess := func(a, b []int) bool {
		for i := 0; i < len(a) && i < len(b); i++ {
			if a[i] != b[i] {
				return a[i] < b[i]
			}
		}
		return len(a) < len(b)
	}

	var search func(remK int)
	search = func(remK int) {
		cyc := findShortestCycleEdges(n, edgeU, edgeV, removed)
		if len(cyc) == 0 {
			cand := append([]int(nil), cur...)
			sort.Ints(cand)
			if len(best) == 0 || len(cand) < len(best) || (len(cand) == len(best) && lexLess(cand, best)) {
				best = cand
			}
			return
		}
		if remK == 0 {
			return
		}

		for _, eIdx := range cyc {
			removed[eIdx] = true
			cur = append(cur, eIdx)
			search(remK - 1)
			cur = cur[:len(cur)-1]
			removed[eIdx] = false
		}
	}

	search(k)
	if len(best) == 0 {
		return nil, false
	}
	return best, true
}

func computeGreedyELSFeedbackArcSet(n int, edgeU, edgeV []int) []int {
	active := make([]bool, n)
	for i := 0; i < n; i++ {
		active[i] = true
	}
	remaining := n
	s1 := make([]int, 0, n)
	s2 := make([]int, 0, n)

	inDeg := make([]int, n)
	outDeg := make([]int, n)
	for i := range edgeU {
		outDeg[edgeU[i]]++
		inDeg[edgeV[i]]++
	}

	removeNode := func(v int) {
		active[v] = false
		remaining--
		for i := range edgeU {
			if edgeU[i] == v && active[edgeV[i]] {
				inDeg[edgeV[i]]--
			} else if edgeV[i] == v && active[edgeU[i]] {
				outDeg[edgeU[i]]--
			}
		}
	}

	for remaining > 0 {
		progressed := true
		for progressed && remaining > 0 {
			progressed = false
			for v := 0; v < n; v++ {
				if active[v] && outDeg[v] == 0 {
					s2 = append(s2, v)
					removeNode(v)
					progressed = true
				}
			}
		}
		progressed = true
		for progressed && remaining > 0 {
			progressed = false
			for v := 0; v < n; v++ {
				if active[v] && inDeg[v] == 0 {
					s1 = append(s1, v)
					removeNode(v)
					progressed = true
				}
			}
		}
		if remaining > 0 {
			bestV := -1
			bestDelta := -1 << 30
			for v := 0; v < n; v++ {
				if !active[v] {
					continue
				}
				delta := outDeg[v] - inDeg[v]
				if bestV == -1 || delta > bestDelta {
					bestV = v
					bestDelta = delta
				}
			}
			if bestV >= 0 {
				s1 = append(s1, bestV)
				removeNode(bestV)
			}
		}
	}

	order := make([]int, 0, n)
	order = append(order, s1...)
	for i := len(s2) - 1; i >= 0; i-- {
		order = append(order, s2[i])
	}
	pos := make([]int, n)
	for i, v := range order {
		pos[v] = i
	}

	m := len(edgeU)
	removed := make([]bool, m)
	cut := make([]int, 0)
	for i := range edgeU {
		if pos[edgeU[i]] > pos[edgeV[i]] {
			removed[i] = true
			cut = append(cut, i)
		}
	}

	minimal := make([]int, 0, len(cut))
	for _, idx := range cut {
		removed[idx] = false
		if isInducedDAG(n, edgeU, edgeV, removed) {
			continue
		}
		removed[idx] = true
		minimal = append(minimal, idx)
	}
	sort.Ints(minimal)
	return minimal
}
