package manifold

import "sort"

func computeNetworkLayout(ids []string, edges []RelationshipEdge) map[string]NetworkPosition {
	neighbors := make(map[string]map[string]int, len(ids))
	for _, id := range ids {
		neighbors[id] = make(map[string]int)
	}
	for _, edge := range edges {
		from, to := neighbors[edge.From], neighbors[edge.To]
		if !edge.Recorded || edge.From == edge.To || from == nil || to == nil {
			continue
		}
		from[edge.To] += edge.EvidenceCount
		to[edge.From] += edge.EvidenceCount
	}

	roots := append([]string(nil), ids...)
	sort.Slice(roots, func(i, j int) bool {
		a, b := roots[i], roots[j]
		if len(neighbors[a]) != len(neighbors[b]) {
			return len(neighbors[a]) > len(neighbors[b])
		}
		return a < b
	})

	order := make([]string, 0, len(ids))
	seen := make(map[string]bool, len(ids))
	for _, root := range roots {
		if seen[root] {
			continue
		}
		start := len(order)
		order = append(order, root)
		seen[root] = true
		for next := start; next < len(order); next++ {
			links := neighbors[order[next]]
			unseen := make([]string, 0, len(links))
			for id := range links {
				if !seen[id] {
					unseen = append(unseen, id)
				}
			}
			sort.Slice(unseen, func(i, j int) bool {
				a, b := unseen[i], unseen[j]
				if links[a] != links[b] {
					return links[a] > links[b]
				}
				return a < b
			})
			for _, id := range unseen {
				seen[id] = true
				order = append(order, id)
			}
		}
	}

	const columns, stepX, stepY, layerGap = 8, 188, 100, 16
	layout := make(map[string]NetworkPosition, len(ids))
	y := 36
	for _, layer := range stratumOrder {
		slot := 0
		for rank, id := range order {
			if ClassifyLayer(id) != layer {
				continue
			}
			layout[id] = NetworkPosition{X: 48 + slot%columns*stepX, Y: y + slot/columns*stepY, Rank: rank}
			slot++
		}
		if slot != 0 {
			y += ((slot+columns-1)/columns)*stepY + layerGap
		}
	}
	return layout
}
