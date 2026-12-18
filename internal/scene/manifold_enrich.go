package scene

import (
	"fmt"
	"sort"
	"strings"

	"github.com/DecapodLabs/darkmatter/internal/manifold"
)

const (
	maxEnrichedSourceComponents = 28
	maxEnrichedSourceEdges      = 64
)

func EnrichWithManifold(sc *Scene, m *manifold.ManifoldResponse) {
	if sc == nil || m == nil || len(m.Components) == 0 {
		return
	}
	repoScope := strings.TrimSpace(sc.Source.RepoScope)
	if repoScope == "" {
		repoScope = "default"
	}

	if sc.Source.Branch == "" && strings.TrimSpace(m.DefaultBranch) != "" {
		sc.Source.Branch = strings.TrimSpace(m.DefaultBranch)
	}
	if sc.Source.ObservedHeadSHA == "" && strings.TrimSpace(m.SelectedRev) != "" {
		sc.Source.ObservedHeadSHA = strings.TrimSpace(m.SelectedRev)
	}

	existingCIDs := make(map[string]bool, len(sc.Entities))
	specByPath := make(map[string]SceneEntity)
	governanceEntities := make([]SceneEntity, 0, len(sc.Entities))
	for _, e := range sc.Entities {
		existingCIDs[e.CanonicalID] = true
		if e.Key.RepoScope != repoScope {
			continue
		}
		if e.Key.Kind == "spec_doc" || e.Key.Kind == "living_spec" || e.Key.Kind == "governance_artifact" {
			loc := strings.ToLower(strings.TrimSpace(e.Provenance.SourceLocation))
			if loc != "" {
				specByPath[loc] = e
			}
			idLower := strings.ToLower(strings.TrimSpace(e.Key.ID))
			if idLower != "" {
				specByPath[idLower] = e
			}
		}
		if e.Key.Kind == "task" || e.Key.Kind == "obligation" || e.Key.Kind == "authoring_binding" {
			governanceEntities = append(governanceEntities, e)
		}
	}

	present := make([]manifold.ComponentNode, 0, len(m.Components))
	for _, c := range m.Components {
		if !c.PresentAtRev {
			continue
		}
		present = append(present, c)
	}
	if len(present) == 0 {
		return
	}

	sort.Slice(present, func(i, j int) bool {
		pi := sourceComponentPriority(present[i])
		pj := sourceComponentPriority(present[j])
		if pi != pj {
			return pi > pj
		}
		if present[i].Mass != present[j].Mass {
			return present[i].Mass > present[j].Mass
		}
		if present[i].FileCount != present[j].FileCount {
			return present[i].FileCount > present[j].FileCount
		}
		return present[i].ID < present[j].ID
	})

	truncated := len(present) > maxEnrichedSourceComponents
	if truncated {
		present = present[:maxEnrichedSourceComponents]
	}

	includedByID := make(map[string]SceneEntity, len(present))
	existingEdges := make(map[string]bool, len(sc.Edges))
	for _, ed := range sc.Edges {
		existingEdges[ed.EdgeID] = true
	}

	for _, comp := range present {
		key := RecordKey{
			Kind:      "source_component",
			RepoScope: repoScope,
			ID:        comp.ID,
		}
		cid := key.CanonicalID()
		if existingCIDs[cid] {
			continue
		}
		existingCIDs[cid] = true

		label := strings.TrimSpace(comp.Label)
		if label == "" {
			label = comp.ID
		}
		lang := strings.TrimSpace(comp.Language)
		if lang == "" {
			lang = "mixed"
		}
		layer := strings.TrimSpace(comp.Layer)
		if layer == "" {
			layer = "domain"
		}
		subtitle := fmt.Sprintf("%s · %s · %df", layer, lang, comp.FileCount)

		epState := strings.TrimSpace(comp.StatusAtRev)
		if epState == "" {
			epState = "observed_git_tree"
		}
		var flags []string
		if comp.InCycle {
			flags = append(flags, "source_dependency_cycle")
		}
		if epState == "epicenter" {
			flags = append(flags, "recent_epicenter")
		}

		ent := SceneEntity{
			Key:            key,
			CanonicalID:    cid,
			Label:          label,
			Subtitle:       subtitle,
			Stratum:        StratumLivingObject,
			Authority:      AuthorityArtifactRef,
			Coverage:       CoverageObserved,
			EpistemicState: epState,
			EpistemicFlags: flags,
			Provenance: ProvenanceRef{
				Carrier:        "git_tracked_source",
				SourceLocation: comp.ID,
				PrimaryKey:     m.SelectedRev,
			},
			InCycle: comp.InCycle,
			Fields: map[string]any{
				"component_id":        comp.ID,
				"layer":               layer,
				"node_kind":           comp.NodeKind,
				"language":            lang,
				"file_count":          comp.FileCount,
				"approx_lines":        comp.ApproxLines,
				"mass":                round3(comp.Mass),
				"stability_score":     round3(comp.StabilityScore),
				"churn_heat":          round3(comp.ChurnHeat),
				"in_degree":           comp.InDegree,
				"out_degree":          comp.OutDegree,
				"in_cycle":            comp.InCycle,
				"status_at_rev":       epState,
				"selected_rev":        m.SelectedRev,
				"default_branch":      m.DefaultBranch,
				"top_files":           comp.TopFiles,
				"spec_citations":      comp.SpecCitations,
				"proof_applicability": "git_tree_observation_only",
			},
		}
		sc.Entities = append(sc.Entities, ent)
		includedByID[comp.ID] = ent
	}

	type scoredEdge struct {
		edge   manifold.RelationshipEdge
		weight float64
	}
	candidates := make([]scoredEdge, 0, len(m.Edges))
	for _, e := range m.Edges {
		if e.From == "" || e.To == "" || e.From == e.To {
			continue
		}
		if _, ok := includedByID[e.From]; !ok {
			continue
		}
		if _, ok := includedByID[e.To]; !ok {
			continue
		}
		w := float64(e.EvidenceCount)
		if w <= 0 {
			w = 1
		}
		if e.Recorded {
			w += 5
		}
		if e.Kind == "import" || e.Kind == "contract" || e.Kind == "schema" || e.Kind == "governance_boundary" {
			w += 5
		}
		candidates = append(candidates, scoredEdge{edge: e, weight: w})
	}
	sort.Slice(candidates, func(i, j int) bool {
		if candidates[i].weight != candidates[j].weight {
			return candidates[i].weight > candidates[j].weight
		}
		if candidates[i].edge.From != candidates[j].edge.From {
			return candidates[i].edge.From < candidates[j].edge.From
		}
		return candidates[i].edge.To < candidates[j].edge.To
	})
	if len(candidates) > maxEnrichedSourceEdges {
		candidates = candidates[:maxEnrichedSourceEdges]
	}

	for _, item := range candidates {
		e := item.edge
		fromEnt := includedByID[e.From]
		toEnt := includedByID[e.To]
		edgeID := fmt.Sprintf("edge:%s:source_depends_on:%s->%s", repoScope, e.From, e.To)
		if existingEdges[edgeID] {
			continue
		}
		existingEdges[edgeID] = true
		basis := BasisValidatedRef
		if !e.Recorded {
			basis = BasisInferredRef
		}
		inCycle := fromEnt.InCycle && toEnt.InCycle
		var flags []string
		if inCycle {
			flags = append(flags, "cycle")
		}
		sc.Edges = append(sc.Edges, SceneEdge{
			EdgeID:          edgeID,
			FromCanonicalID: fromEnt.CanonicalID,
			ToCanonicalID:   toEnt.CanonicalID,
			FromKey:         fromEnt.Key,
			ToKey:           toEnt.Key,
			EdgeKind:        "source_depends_on",
			Basis:           basis,
			Authority:       AuthorityArtifactRef,
			Resolved:        true,
			InCycle:         inCycle,
			EpistemicFlags:  flags,
			EvidenceRefs:    e.EvidenceSample,
			Metadata: map[string]any{
				"manifold_edge_kind": e.Kind,
				"evidence_count":     e.EvidenceCount,
				"recorded":           e.Recorded,
			},
		})
	}

	for _, comp := range present {
		compEnt, ok := includedByID[comp.ID]
		if !ok {
			continue
		}
		for _, cite := range comp.SpecCitations {
			cLower := strings.ToLower(strings.TrimSpace(cite))
			if cLower == "" {
				continue
			}
			var matchedSpec *SceneEntity
			for loc, specEnt := range specByPath {
				if loc == cLower || strings.HasSuffix(loc, "/"+cLower) || strings.Contains(loc, cLower) {
					cp := specEnt
					matchedSpec = &cp
					break
				}
			}
			if matchedSpec == nil {
				continue
			}
			edgeID := fmt.Sprintf("edge:%s:spec_governs_component:%s->%s", repoScope, matchedSpec.Key.ID, comp.ID)
			if existingEdges[edgeID] {
				continue
			}
			existingEdges[edgeID] = true
			sc.Edges = append(sc.Edges, SceneEdge{
				EdgeID:          edgeID,
				FromCanonicalID: matchedSpec.CanonicalID,
				ToCanonicalID:   compEnt.CanonicalID,
				FromKey:         matchedSpec.Key,
				ToKey:           compEnt.Key,
				EdgeKind:        "spec_governs_component",
				Basis:           BasisValidatedRef,
				Authority:       AuthorityAuthoredInput,
				Resolved:        true,
				EvidenceRefs:    []string{cite},
			})
		}
	}

	if len(governanceEntities) > 0 {
		compTokens := make([]struct {
			id    string
			token string
			ent   SceneEntity
		}, 0, len(present))
		for _, comp := range present {
			ent, ok := includedByID[comp.ID]
			if !ok {
				continue
			}
			tok := strings.ToLower(strings.TrimSpace(comp.ID))
			if len(tok) >= 4 {
				compTokens = append(compTokens, struct {
					id    string
					token string
					ent   SceneEntity
				}{id: comp.ID, token: tok, ent: ent})
			}
		}

		inferredAdded := 0
		for _, gEnt := range governanceEntities {
			if inferredAdded >= 36 {
				break
			}
			haystack := strings.ToLower(gEnt.Label + " " + gEnt.Subtitle)
			if pathVal, ok := gEnt.Fields["worktree_path"].(string); ok {
				haystack += " " + strings.ToLower(pathVal)
			}
			if compVal, ok := gEnt.Fields["component"].(string); ok {
				haystack += " " + strings.ToLower(compVal)
			}
			for _, ct := range compTokens {
				if inferredAdded >= 36 {
					break
				}
				baseSeg := ct.token
				if idx := strings.LastIndex(baseSeg, "/"); idx >= 0 && len(baseSeg[idx+1:]) >= 4 {
					baseSeg = baseSeg[idx+1:]
				}
				if strings.Contains(haystack, ct.token) || (len(baseSeg) >= 5 && strings.Contains(haystack, baseSeg)) {
					edgeID := fmt.Sprintf("edge:%s:touches_component:%s->%s", repoScope, gEnt.Key.ID, ct.id)
					if existingEdges[edgeID] {
						continue
					}
					existingEdges[edgeID] = true
					sc.Edges = append(sc.Edges, SceneEdge{
						EdgeID:          edgeID,
						FromCanonicalID: gEnt.CanonicalID,
						ToCanonicalID:   ct.ent.CanonicalID,
						FromKey:         gEnt.Key,
						ToKey:           ct.ent.Key,
						EdgeKind:        "touches_component",
						Basis:           BasisInferredRef,
						Authority:       AuthorityDerivedCache,
						Resolved:        true,
					})
					inferredAdded++
				}
			}
		}
	}

	covState := CoverageObserved
	notice := fmt.Sprintf("Observed %d accepted Git source components at %s.", len(present), shortRev(m.SelectedRev))
	if truncated {
		covState = CoverageTruncated
		notice = fmt.Sprintf("Showing top %d of %d accepted Git source components at %s (bounded by mass and activity).", len(present), len(m.Components), shortRev(m.SelectedRev))
	}
	sc.Collections = append(sc.Collections, CollectionCoverage{
		Table:        "git_source_components",
		RepoScope:    repoScope,
		Coverage:     covState,
		TotalRows:    int64(len(m.Components)),
		ReturnedRows: len(present),
		Limit:        maxEnrichedSourceComponents,
		Offset:       0,
		Truncated:    truncated,
		Notice:       notice,
	})

	AssignDeterministicLayout(sc)
	ComputeDerivedAggregates(sc)
	sc.EvolutionMap = BuildEvolutionMap(sc)
}

func sourceComponentPriority(c manifold.ComponentNode) int {
	score := 0
	switch c.StatusAtRev {
	case "epicenter":
		score += 40
	case "added":
		score += 30
	case "downstream_empirical":
		score += 20
	case "downstream_potential":
		score += 12
	}
	if len(c.SpecCitations) > 0 {
		score += 15
	}
	if c.InCycle {
		score += 10
	}
	switch c.Layer {
	case "domain", "interface", "governance":
		score += 8
	case "data", "surface":
		score += 5
	case "verification":
		score += 3
	}
	return score
}

func shortRev(rev string) string {
	rev = strings.TrimSpace(rev)
	if len(rev) > 8 {
		return rev[:8]
	}
	if rev == "" {
		return "HEAD"
	}
	return rev
}
