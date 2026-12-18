package scene

import (
	"fmt"
	"hash/fnv"
	"math"
	"sort"
	"strings"
)

const DerivedAggregateDisclaimer = "Derived spatial aggregate over observed entities; never independent source evidence or proof."

var stratumY = map[MorphogenesisStratum]float64{
	StratumSeed:         -105.0,
	StratumRoot:         -35.0,
	StratumGrowth:       35.0,
	StratumLivingObject: 105.0,
}

var stratumIdx = map[MorphogenesisStratum]int{
	StratumSeed:         0,
	StratumRoot:         1,
	StratumGrowth:       2,
	StratumLivingObject: 3,
}

func AssignDeterministicLayout(s *Scene) {
	if s == nil || len(s.Entities) == 0 {
		return
	}

	sort.Slice(s.Entities, func(i, j int) bool {
		if s.Entities[i].CanonicalID != s.Entities[j].CanonicalID {
			return s.Entities[i].CanonicalID < s.Entities[j].CanonicalID
		}
		return s.Entities[i].Key.ID < s.Entities[j].Key.ID
	})

	repoSet := map[string]struct{}{}
	for _, e := range s.Entities {
		repoSet[e.Key.RepoScope] = struct{}{}
	}
	repos := make([]string, 0, len(repoSet))
	for r := range repoSet {
		repos = append(repos, r)
	}
	sort.Strings(repos)
	repoIndex := map[string]int{}
	for i, r := range repos {
		repoIndex[r] = i
	}

	type bucketKey struct {
		repo    string
		stratum MorphogenesisStratum
	}
	buckets := map[bucketKey][]int{}
	for idx, e := range s.Entities {
		bk := bucketKey{repo: e.Key.RepoScope, stratum: e.Stratum}
		buckets[bk] = append(buckets[bk], idx)
	}

	repoCount := len(repos)
	for bk, indices := range buckets {
		sort.Slice(indices, func(a, b int) bool {
			ea, eb := s.Entities[indices[a]], s.Entities[indices[b]]
			if ea.Authority != eb.Authority {
				return ea.Authority < eb.Authority
			}
			if ea.Key.Kind != eb.Key.Kind {
				return ea.Key.Kind < eb.Key.Kind
			}
			return ea.CanonicalID < eb.CanonicalID
		})

		baseY, ok := stratumY[bk.stratum]
		if !ok {
			baseY = 0
		}
		sIdx := stratumIdx[bk.stratum]

		rIdx := repoIndex[bk.repo]
		repoOffsetX := 0.0
		if repoCount > 1 {
			span := 220.0
			repoOffsetX = (float64(rIdx) - float64(repoCount-1)/2.0) * span
		}

		n := len(indices)
		for pos, entityIdx := range indices {
			e := &s.Entities[entityIdx]
			ring := pos / 8
			slotInRing := pos % 8
			ringCount := 8
			if ring == (n-1)/8 {
				rem := n - ring*8
				if rem > 0 {
					ringCount = rem
				}
			}

			authorityOffset := authorityRadiusOffset(e.Authority, e.Coverage)
			radius := 44.0 + float64(ring)*32.0 + authorityOffset
			if radius > 195.0 {
				radius = 195.0
			}

			angleSeed := float64(sIdx)*0.37 + float64(hash32(e.Key.Kind)%17)*0.03
			angle := angleSeed + (2.0*math.Pi*float64(slotInRing))/float64(ringCount)

			x := clampFinite(repoOffsetX+radius*math.Cos(angle), -420.0, 420.0)
			z := clampFinite(radius*math.Sin(angle), -220.0, 220.0)

			jitterY := float64(hash32(e.CanonicalID)%17) - 8.0
			y := clampFinite(baseY+jitterY, -150.0, 150.0)

			nodeRadius := entityRadius(e)
			e.Coordinates = EntityCoordinates{
				LayoutVersion: LayoutVersion,
				X:             round3(x),
				Y:             round3(y),
				Z:             round3(z),
				Radius:        round3(nodeRadius),
				StratumIndex:  sIdx,
			}
		}
	}
}

func authorityRadiusOffset(auth AuthorityClass, cov CoverageState) float64 {
	if cov == CoverageMissing || cov == CoverageDenied {
		return 34.0
	}
	switch auth {
	case AuthorityAuthoritativeOperational:
		return 0.0
	case AuthorityImmutableHistory:
		return 8.0
	case AuthorityArtifactRef:
		return 14.0
	case AuthorityAuthoredInput:
		return 20.0
	case AuthorityAssertion:
		return 24.0
	case AuthorityAdvisoryKnowledge:
		return 30.0
	case AuthorityDerivedCache:
		return 38.0
	default:
		return 28.0
	}
}

func entityRadius(e *SceneEntity) float64 {
	base := 7.0
	switch e.Key.Kind {
	case "task", "obligation", "governance_artifact":
		base = 9.5
	case "authoring_binding", "agent", "decision_session", "decision":
		base = 8.0
	case "claim", "proof_event", "task_verification", "approval":
		base = 7.5
	case "health_cache", "federation_node", "knowledge":
		base = 6.5
	}
	if e.InCycle || len(e.EpistemicFlags) > 0 {
		base += 1.5
	}
	return base
}

func hash32(s string) uint32 {
	h := fnv.New32a()
	_, _ = h.Write([]byte(s))
	return h.Sum32()
}

func clampFinite(v, minV, maxV float64) float64 {
	if math.IsNaN(v) || math.IsInf(v, 0) {
		return 0
	}
	if v < minV {
		return minV
	}
	if v > maxV {
		return maxV
	}
	return v
}

func round3(v float64) float64 {
	return math.Round(v*1000.0) / 1000.0
}

func DetectAndAnnotateCycles(s *Scene) {
	if s == nil || len(s.Edges) == 0 {
		return
	}

	entityByCID := make(map[string]*SceneEntity, len(s.Entities))
	for i := range s.Entities {
		entityByCID[s.Entities[i].CanonicalID] = &s.Entities[i]
	}

	type domainKey struct {
		repo   string
		domain string
	}
	edgeIndicesByDomain := map[domainKey][]int{}
	for idx, ed := range s.Edges {
		dom := edgeCycleDomain(ed.EdgeKind)
		if dom == "" {
			continue
		}

		if ed.FromKey.RepoScope != ed.ToKey.RepoScope {
			continue
		}
		dk := domainKey{repo: ed.FromKey.RepoScope, domain: dom}
		edgeIndicesByDomain[dk] = append(edgeIndicesByDomain[dk], idx)
	}

	dkeys := make([]domainKey, 0, len(edgeIndicesByDomain))
	for dk := range edgeIndicesByDomain {
		dkeys = append(dkeys, dk)
	}
	sort.Slice(dkeys, func(i, j int) bool {
		if dkeys[i].repo != dkeys[j].repo {
			return dkeys[i].repo < dkeys[j].repo
		}
		return dkeys[i].domain < dkeys[j].domain
	})

	cycleSeq := 0
	for _, dk := range dkeys {
		eIdxs := edgeIndicesByDomain[dk]
		adj := map[string][]string{}
		nodesSet := map[string]struct{}{}
		selfLoop := map[string]bool{}
		for _, ei := range eIdxs {
			ed := s.Edges[ei]
			nodesSet[ed.FromCanonicalID] = struct{}{}
			nodesSet[ed.ToCanonicalID] = struct{}{}
			adj[ed.FromCanonicalID] = append(adj[ed.FromCanonicalID], ed.ToCanonicalID)
			if ed.FromCanonicalID == ed.ToCanonicalID {
				selfLoop[ed.FromCanonicalID] = true
			}
		}
		for k := range adj {
			sort.Strings(adj[k])
		}
		nodes := make([]string, 0, len(nodesSet))
		for n := range nodesSet {
			nodes = append(nodes, n)
		}
		sort.Strings(nodes)

		sccs := tarjanSCC(nodes, adj)
		for _, scc := range sccs {
			if len(scc) == 1 && !selfLoop[scc[0]] {
				continue
			}
			sort.Strings(scc)
			cycleSeq++
			cycleID := fmt.Sprintf("cycle:%s:%s:%03d", dk.repo, dk.domain, cycleSeq)
			memberSet := map[string]bool{}
			for _, m := range scc {
				memberSet[m] = true
			}

			var cycleEdgeIDs []string
			cycleAuth := AuthorityAdvisoryKnowledge
			for _, ei := range eIdxs {
				ed := &s.Edges[ei]
				if memberSet[ed.FromCanonicalID] && memberSet[ed.ToCanonicalID] {
					ed.InCycle = true
					ed.CycleID = cycleID
					ed.EpistemicFlags = appendUniqueStr(ed.EpistemicFlags, "cycle")
					cycleEdgeIDs = append(cycleEdgeIDs, ed.EdgeID)
					if ed.Authority == AuthorityAuthoritativeOperational {
						cycleAuth = AuthorityAuthoritativeOperational
					}
				}
			}
			sort.Strings(cycleEdgeIDs)

			for _, cid := range scc {
				if ent, ok := entityByCID[cid]; ok {
					ent.InCycle = true
					ent.CycleIDs = appendUniqueStr(ent.CycleIDs, cycleID)
					ent.EpistemicFlags = appendUniqueStr(ent.EpistemicFlags, "in_cycle")
				}
			}

			s.Cycles = append(s.Cycles, GraphCycle{
				CycleID:            cycleID,
				RepoScope:          dk.repo,
				Domain:             dk.domain,
				Authority:          cycleAuth,
				MemberCanonicalIDs: scc,
				EdgeIDs:            cycleEdgeIDs,
			})

			sev := "warning"
			if dk.domain == "task_dependency" || dk.domain == "obligation_edge" {
				sev = "critical"
			}
			s.Findings = append(s.Findings, SceneFinding{
				FindingID:        "finding:" + cycleID,
				RepoScope:        dk.repo,
				Kind:             "cycle_detected",
				Severity:         sev,
				Authority:        cycleAuth,
				Title:            fmt.Sprintf("Graph cycle preserved in %s (%d nodes)", dk.domain, len(scc)),
				Detail:           fmt.Sprintf("Strongly connected cycle detected across %s; preserved intact without collapsing to a synthetic tree.", strings.Join(scc, " -> ")),
				AffectedEntities: scc,
				AffectedEdges:    cycleEdgeIDs,
			})
		}
	}
}

func edgeCycleDomain(edgeKind string) string {
	switch edgeKind {
	case "depends_on_resolved", "depends_on_authored_unresolved":
		return "task_dependency"
	case "obligation_depends_on", "obligation_blocks", "obligation_edge":
		return "obligation_edge"
	case "node_edge", "relates_to", "supports", "contradicts", "supersedes_node":
		return "node_edge"
	case "supersedes_knowledge":
		return "knowledge_supersession"
	default:
		if strings.HasPrefix(edgeKind, "obligation_") {
			return "obligation_edge"
		}
		if strings.HasPrefix(edgeKind, "node_edge:") {
			return "node_edge"
		}
		return ""
	}
}

func tarjanSCC(nodes []string, adj map[string][]string) [][]string {
	index := 0
	indices := map[string]int{}
	lowlink := map[string]int{}
	onStack := map[string]bool{}
	var stack []string
	var result [][]string

	var strongConnect func(v string)
	strongConnect = func(v string) {
		indices[v] = index
		lowlink[v] = index
		index++
		stack = append(stack, v)
		onStack[v] = true

		for _, w := range adj[v] {
			if _, visited := indices[w]; !visited {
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
			var comp []string
			for {
				w := stack[len(stack)-1]
				stack = stack[:len(stack)-1]
				onStack[w] = false
				comp = append(comp, w)
				if w == v {
					break
				}
			}
			result = append(result, comp)
		}
	}

	for _, n := range nodes {
		if _, visited := indices[n]; !visited {
			strongConnect(n)
		}
	}
	return result
}

func ComputeDerivedAggregates(s *Scene) {
	if s == nil || len(s.Entities) == 0 {
		return
	}

	type aggKey struct {
		repo       string
		resolution string
		groupKey   string
		stratum    MorphogenesisStratum
	}
	groups := map[aggKey][]*SceneEntity{}

	for i := range s.Entities {
		e := &s.Entities[i]

		k1 := aggKey{repo: e.Key.RepoScope, resolution: "stratum", groupKey: string(e.Stratum), stratum: e.Stratum}
		groups[k1] = append(groups[k1], e)

		k2 := aggKey{repo: e.Key.RepoScope, resolution: "kind", groupKey: string(e.Stratum) + "/" + e.Key.Kind, stratum: e.Stratum}
		groups[k2] = append(groups[k2], e)

		k3 := aggKey{repo: e.Key.RepoScope, resolution: "authority", groupKey: string(e.Stratum) + "/" + string(e.Authority), stratum: e.Stratum}
		groups[k3] = append(groups[k3], e)
	}

	keys := make([]aggKey, 0, len(groups))
	for k := range groups {
		keys = append(keys, k)
	}
	sort.Slice(keys, func(i, j int) bool {
		if keys[i].repo != keys[j].repo {
			return keys[i].repo < keys[j].repo
		}
		if keys[i].resolution != keys[j].resolution {
			return keys[i].resolution < keys[j].resolution
		}
		return keys[i].groupKey < keys[j].groupKey
	})

	out := make([]DerivedAggregate, 0, len(keys))
	for _, k := range keys {
		members := groups[k]
		minX, minY, minZ := math.MaxFloat64, math.MaxFloat64, math.MaxFloat64
		maxX, maxY, maxZ := -math.MaxFloat64, -math.MaxFloat64, -math.MaxFloat64
		memberIDs := make([]string, 0, len(members))
		anomalies := 0
		for _, m := range members {
			memberIDs = append(memberIDs, m.CanonicalID)
			if len(m.EpistemicFlags) > 0 || m.InCycle || m.Coverage == CoverageMissing || m.Coverage == CoverageStale || m.Coverage == CoverageDenied {
				anomalies++
			}
			r := m.Coordinates.Radius + 6.0
			if m.Coordinates.X-r < minX {
				minX = m.Coordinates.X - r
			}
			if m.Coordinates.Y-r < minY {
				minY = m.Coordinates.Y - r
			}
			if m.Coordinates.Z-r < minZ {
				minZ = m.Coordinates.Z - r
			}
			if m.Coordinates.X+r > maxX {
				maxX = m.Coordinates.X + r
			}
			if m.Coordinates.Y+r > maxY {
				maxY = m.Coordinates.Y + r
			}
			if m.Coordinates.Z+r > maxZ {
				maxZ = m.Coordinates.Z + r
			}
		}
		sort.Strings(memberIDs)
		out = append(out, DerivedAggregate{
			AggregateID:        fmt.Sprintf("agg:%s:%s:%s", k.repo, k.resolution, k.groupKey),
			RepoScope:          k.repo,
			Resolution:         k.resolution,
			GroupKey:           k.groupKey,
			Label:              fmt.Sprintf("Derived %s aggregate [%s] (%d records)", k.resolution, k.groupKey, len(members)),
			Stratum:            k.stratum,
			Authority:          AuthorityDerivedCache,
			IsDerivedAggregate: true,
			Disclaimer:         DerivedAggregateDisclaimer,
			MemberCount:        len(members),
			MemberCanonicalIDs: memberIDs,
			AnomalyCount:       anomalies,
			BoundsMin:          [3]float64{round3(minX), round3(minY), round3(minZ)},
			BoundsMax:          [3]float64{round3(maxX), round3(maxY), round3(maxZ)},
			Center:             [3]float64{round3((minX + maxX) / 2.0), round3((minY + maxY) / 2.0), round3((minZ + maxZ) / 2.0)},
		})
	}
	s.DerivedAggregates = out
}

func appendUniqueStr(slice []string, item string) []string {
	for _, existing := range slice {
		if existing == item {
			return slice
		}
	}
	return append(slice, item)
}
