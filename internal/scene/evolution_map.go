package scene

import (
	"crypto/sha256"
	"fmt"
	"slices"
	"strings"

	"github.com/DecapodLabs/darkmatter/internal/manifold"
	"github.com/DecapodLabs/darkmatter/internal/snapshot"
)

func BuildEvolutionMap(sc *Scene) *snapshot.EvolutionMapProjection {
	if sc == nil {
		return nil
	}

	freshness := mapCoverageToFreshness(sc.Source.Coverage)
	sceneStale := sc.Source.Coverage == CoverageStale || sc.Source.Coverage == CoveragePartial ||
		sc.Source.Coverage == CoverageTruncated || sc.Source.Coverage == CoverageMissing || sc.Source.Coverage == CoverageDenied

	baseline := deriveSceneBaseline(sc, sceneStale)

	m := &snapshot.EvolutionMapProjection{
		SchemaVersion: snapshot.EvolutionMapSchema,
		GeneratedAt:   sc.GeneratedAt,
		ReadOnly:      true,
		Observation: snapshot.CapsuleObservation{
			Repository:   sc.Source.RepositoryName,
			CheckoutID:   sc.Source.RepoScope,
			ObservedHead: sc.Source.ObservedHeadSHA,
			Watermark:    sc.Source.SnapshotID,
			ObservedAt:   sc.ObservedAt,
			Freshness:    freshness,
		},
		Baseline:               baseline,
		Capsules:               []snapshot.EvolutionMapCapsule{},
		Nodes:                  []snapshot.EvolutionMapNode{},
		Edges:                  []snapshot.EvolutionMapEdge{},
		VisibleRisks:           []snapshot.EvolutionMapRisk{},
		UncertaintyDisclosures: []snapshot.EvolutionMapUncertaintyDisclosure{},
		RejectedRelations:      []snapshot.EvolutionMapRejectedRelation{},
	}

	if baseline.Availability != "pinned" {
		m.UncertaintyDisclosures = append(m.UncertaintyDisclosures, snapshot.EvolutionMapUncertaintyDisclosure{
			ID:          "uncertainty:scene:baseline_unavailable",
			Kind:        "missing_baseline",
			Description: baseline.DriftSummary,
			AffectedIDs: []string{sc.Source.RepoScope},
		})
	}
	if sceneStale {
		m.UncertaintyDisclosures = append(m.UncertaintyDisclosures, snapshot.EvolutionMapUncertaintyDisclosure{
			ID:          "uncertainty:scene:coverage",
			Kind:        "stale_observation",
			Description: fmt.Sprintf("Scene observation coverage is %q; some workspace state may be stale or incomplete.", sc.Source.Coverage),
			AffectedIDs: []string{sc.Source.RepoScope},
		})
	}

	repoKey := sc.Source.RepositoryName
	if strings.TrimSpace(repoKey) == "" {
		repoKey = sc.Source.RepoScope
	}
	capsuleByIntent := map[string]*snapshot.EvolutionMapCapsule{}
	capsuleByID := map[string]*snapshot.EvolutionMapCapsule{}
	entityToCapsule := map[string]string{}

	tasks := make([]SceneEntity, 0)
	for _, e := range sc.Entities {
		if e.Key.Kind == "task" {
			tasks = append(tasks, e)
		}
	}
	slices.SortFunc(tasks, func(a, b SceneEntity) int { return strings.Compare(a.Key.ID, b.Key.ID) })

	for _, t := range tasks {
		intent := ""
		if t.TaskCustody != nil {
			intent = strings.TrimSpace(t.TaskCustody.IntentAnchor)
		}
		var cap *snapshot.EvolutionMapCapsule
		if intent != "" {
			cap = capsuleByIntent[intent]
		}
		if cap == nil {
			kind, anchor := "task", t.Key.ID
			if intent != "" {
				kind, anchor = "intent", intent
			}
			sum := sha256.Sum256([]byte(repoKey + "\x00" + kind + "\x00" + anchor))
			cid := fmt.Sprintf("capsule:%x", sum[:12])
			state := "observed"
			if sceneStale {
				state = "stale"
			}
			newCap := snapshot.EvolutionMapCapsule{
				ID:              cid,
				Title:           t.Label,
				IntentAnchor:    intent,
				State:           state,
				ProvenanceKind:  snapshot.ProvenanceRecordedGovernance,
				SourceAnchors:   []string{},
				EvidenceRefs:    []string{},
				Uncertainty:     snapshot.EvolutionMapUncertainty{Status: snapshot.UncertaintyGrounded},
				Freshness:       freshness,
				Stale:           sceneStale,
				NodeIDs:         []string{},
				Files:           []string{},
				Components:      []string{},
				TaskIDs:         []string{},
				SpecRefs:        []string{},
				ReceiptRefs:     []string{},
				Regressions:     []snapshot.EvolutionMapRisk{},
				OpenObligations: []snapshot.EvolutionMapRisk{},
				StaleEvidence:   []snapshot.EvolutionMapRisk{},
			}
			if intent != "" {
				newCap.Title = "Intent " + strings.TrimPrefix(intent, "intent:")
				newCap.SourceAnchors = append(newCap.SourceAnchors, "scene:intent:"+intent)
			}
			m.Capsules = append(m.Capsules, newCap)
			cap = &m.Capsules[len(m.Capsules)-1]
			capsuleByID[cid] = cap
			if intent != "" {
				capsuleByIntent[intent] = cap
			}
		}
		cap.TaskIDs = append(cap.TaskIDs, t.Key.ID)
		cap.SourceAnchors = append(cap.SourceAnchors, sceneProvenanceAnchor(t.Provenance, t.CanonicalID))
		cap.EvidenceRefs = append(cap.EvidenceRefs, t.Key.ID)
		entityToCapsule[t.CanonicalID] = cap.ID
	}

	for _, ed := range sc.Edges {
		if ed.Basis == BasisInferredRef || ed.Basis == BasisPotentialConsequence {
			continue
		}
		fromCap := entityToCapsule[ed.FromCanonicalID]
		toCap := entityToCapsule[ed.ToCanonicalID]
		if fromCap != "" && toCap == "" {
			entityToCapsule[ed.ToCanonicalID] = fromCap
		} else if toCap != "" && fromCap == "" {
			entityToCapsule[ed.FromCanonicalID] = toCap
		}
	}

	capsuleByID = make(map[string]*snapshot.EvolutionMapCapsule, len(m.Capsules))
	for i := range m.Capsules {
		capsuleByID[m.Capsules[i].ID] = &m.Capsules[i]
	}

	nodeAdded := map[string]bool{}
	for _, e := range sc.Entities {
		relKind, provKind := classifySceneEntity(e)
		anchor := sceneProvenanceAnchor(e.Provenance, e.CanonicalID)
		anchors := []string{}
		if anchor != "" && !e.Provenance.LegacyMissingProv {
			anchors = append(anchors, anchor)
		}
		if e.CandidateBinding != nil && e.CandidateBinding.CandidateSHA != "" {
			anchors = append(anchors, "git:commit:"+e.CandidateBinding.CandidateSHA)
		}
		if e.CandidateBinding != nil && e.CandidateBinding.ReceiptID != "" {
			anchors = append(anchors, "receipt:"+e.CandidateBinding.ReceiptID)
		}

		entStale := sceneStale || isSceneEntityStale(e)
		isReg := isSceneEntityRegression(e)
		isOpenObl := e.Key.Kind == "obligation" && isSceneOpenObligation(e.EpistemicState)

		unc := classifySceneEntityUncertainty(e, entStale)
		asserted := len(anchors) > 0 && snapshot.IsSupportedProvenanceKind(provKind)
		if !asserted {
			provKind = snapshot.ProvenanceUnverifiedClaim
			unc = snapshot.EvolutionMapUncertainty{
				Status:  snapshot.UncertaintyUnverifiedClaim,
				Reasons: []string{"scene entity lacks verified provenance anchor"},
			}
		}

		capID := entityToCapsule[e.CanonicalID]
		specRefs := extractStringSliceField(e.Fields, "spec_citations")
		if e.Key.Kind == "spec_doc" || e.Key.Kind == "living_spec" {
			if loc := strings.TrimSpace(e.Provenance.SourceLocation); loc != "" {
				specRefs = append(specRefs, loc)
			}
		}
		var receiptRefs []string
		if e.CandidateBinding != nil && e.CandidateBinding.ReceiptID != "" {
			receiptRefs = append(receiptRefs, e.CandidateBinding.ReceiptID)
		}
		if e.Key.Kind == "task_verification" || e.Key.Kind == "proof_event" {
			receiptRefs = append(receiptRefs, e.Key.ID)
		}

		node := snapshot.EvolutionMapNode{
			ID:               e.CanonicalID,
			CapsuleID:        capID,
			Kind:             e.Key.Kind,
			RelationKind:     relKind,
			Label:            nonEmptyStr(e.Label, e.Key.ID),
			Subtitle:         e.Subtitle,
			Status:           e.EpistemicState,
			AssertedAsFact:   asserted,
			ProvenanceKind:   provKind,
			SourceAnchors:    anchors,
			EvidenceRefs:     []string{e.Key.ID},
			SpecRefs:         specRefs,
			ReceiptRefs:      receiptRefs,
			Uncertainty:      unc,
			Freshness:        mapCoverageToFreshness(e.Coverage),
			Stale:            entStale,
			IsRegression:     isReg,
			IsOpenObligation: isOpenObl,
		}
		m.Nodes = append(m.Nodes, node)
		nodeAdded[node.ID] = true

		if cap := capsuleByID[capID]; cap != nil {
			cap.NodeIDs = append(cap.NodeIDs, node.ID)
			cap.SpecRefs = append(cap.SpecRefs, specRefs...)
			cap.ReceiptRefs = append(cap.ReceiptRefs, receiptRefs...)
			if e.Key.Kind == "source_component" {
				cap.Components = append(cap.Components, e.Key.ID)
				cap.Files = append(cap.Files, extractStringSliceField(e.Fields, "top_files")...)
			}
			if isReg {
				addSceneRisk(m, cap, snapshot.EvolutionMapRisk{
					ID:             "risk:scene:reg:" + e.CanonicalID,
					CapsuleID:      capID,
					Kind:           "regression",
					Severity:       "high",
					Title:          "Regression/failure: " + nonEmptyStr(e.Label, e.Key.ID),
					Detail:         fmt.Sprintf("%s (%s) reported state %q.", e.Key.Kind, e.Key.ID, e.EpistemicState),
					TargetNodeID:   e.CanonicalID,
					ProvenanceKind: provKind,
					SourceAnchors:  anchors,
					EvidenceRefs:   []string{e.Key.ID},
					Freshness:      node.Freshness,
					Stale:          entStale,
				})
			}
			if isOpenObl {
				addSceneRisk(m, cap, snapshot.EvolutionMapRisk{
					ID:             "risk:scene:obl:" + e.CanonicalID,
					CapsuleID:      capID,
					Kind:           "open_obligation",
					Severity:       "high",
					Title:          "Open obligation: " + nonEmptyStr(e.Label, e.Key.ID),
					Detail:         fmt.Sprintf("Obligation %s remains %q.", e.Key.ID, e.EpistemicState),
					TargetNodeID:   e.CanonicalID,
					ProvenanceKind: provKind,
					SourceAnchors:  anchors,
					EvidenceRefs:   []string{e.Key.ID},
					Freshness:      node.Freshness,
					Stale:          entStale,
				})
			}
			if entStale && (e.Key.Kind == "health_cache" || e.Key.Kind == "task_verification" || e.Key.Kind == "proof_event") {
				addSceneRisk(m, cap, snapshot.EvolutionMapRisk{
					ID:             "risk:scene:stale:" + e.CanonicalID,
					CapsuleID:      capID,
					Kind:           "stale_evidence",
					Severity:       "medium",
					Title:          "Stale evidence: " + nonEmptyStr(e.Label, e.Key.ID),
					Detail:         fmt.Sprintf("%s (%s) is stale or disagrees with current head/proofs.", e.Key.Kind, e.Key.ID),
					TargetNodeID:   e.CanonicalID,
					ProvenanceKind: provKind,
					SourceAnchors:  anchors,
					EvidenceRefs:   []string{e.Key.ID},
					Freshness:      "stale",
					Stale:          true,
				})
			}
		} else {

			if isOpenObl {
				addSceneRisk(m, nil, snapshot.EvolutionMapRisk{
					ID:             "risk:scene:obl:" + e.CanonicalID,
					Kind:           "open_obligation",
					Severity:       "high",
					Title:          "Open obligation: " + nonEmptyStr(e.Label, e.Key.ID),
					Detail:         fmt.Sprintf("Unlinked obligation %s remains %q.", e.Key.ID, e.EpistemicState),
					TargetNodeID:   e.CanonicalID,
					ProvenanceKind: provKind,
					SourceAnchors:  anchors,
					EvidenceRefs:   []string{e.Key.ID},
					Freshness:      node.Freshness,
					Stale:          entStale,
				})
			} else if entStale && (e.Key.Kind == "health_cache" || e.Key.Kind == "task_verification" || e.Key.Kind == "proof_event") {
				addSceneRisk(m, nil, snapshot.EvolutionMapRisk{
					ID:             "risk:scene:stale:" + e.CanonicalID,
					Kind:           "stale_evidence",
					Severity:       "medium",
					Title:          "Stale evidence: " + nonEmptyStr(e.Label, e.Key.ID),
					Detail:         fmt.Sprintf("Unlinked %s (%s) is stale.", e.Key.Kind, e.Key.ID),
					TargetNodeID:   e.CanonicalID,
					ProvenanceKind: provKind,
					SourceAnchors:  anchors,
					EvidenceRefs:   []string{e.Key.ID},
					Freshness:      "stale",
					Stale:          true,
				})
			}
		}
	}

	for _, ed := range sc.Edges {
		if !nodeAdded[ed.FromCanonicalID] || !nodeAdded[ed.ToCanonicalID] {
			continue
		}
		relKind := classifySceneEdgeKind(ed)
		capID := entityToCapsule[ed.FromCanonicalID]
		if capID == "" {
			capID = entityToCapsule[ed.ToCanonicalID]
		}

		isInferred := ed.Basis == BasisInferredRef || ed.Basis == BasisPotentialConsequence
		provKind := classifySceneEdgeProvenance(ed)
		anchors := make([]string, 0, len(ed.EvidenceRefs)+1)
		if !isInferred {
			anchors = append(anchors, fmt.Sprintf("scene:edge:%s:%s", ed.Basis, ed.EdgeID))
			for _, ref := range ed.EvidenceRefs {
				if strings.TrimSpace(ref) != "" {
					anchors = append(anchors, "evidence:"+strings.TrimSpace(ref))
				}
			}
		} else {
			provKind = snapshot.ProvenanceUnverifiedClaim
		}

		cand := snapshot.EvolutionMapEdge{
			ID:             ed.EdgeID,
			FromID:         ed.FromCanonicalID,
			ToID:           ed.ToCanonicalID,
			CapsuleID:      capID,
			RelationKind:   relKind,
			Label:          ed.EdgeKind,
			Directional:    true,
			ProvenanceKind: provKind,
			SourceAnchors:  anchors,
			EvidenceRefs:   ed.EvidenceRefs,
			Freshness:      freshness,
			Stale:          sceneStale,
		}
		evaluated, rej, keep := snapshot.EvaluateCandidateEdge(cand, true)
		if rej != nil {
			m.RejectedRelations = append(m.RejectedRelations, *rej)
		}
		if keep {
			m.Edges = append(m.Edges, evaluated)
		}
	}

	for _, f := range sc.Findings {
		if f.Kind == "truncated_collection" {
			m.UncertaintyDisclosures = append(m.UncertaintyDisclosures, snapshot.EvolutionMapUncertaintyDisclosure{
				ID:          "uncertainty:" + f.FindingID,
				Kind:        "stale_observation",
				Description: f.Title + ": " + f.Detail,
				AffectedIDs: f.AffectedEntities,
			})
			continue
		}
		riskKind := "regression"
		if strings.Contains(f.Kind, "stale") || strings.Contains(f.Kind, "mismatch") || strings.Contains(f.Kind, "cache") {
			riskKind = "stale_evidence"
		}
		sev := "medium"
		if f.Severity == "critical" {
			sev = "high"
		}
		target := ""
		var cap *snapshot.EvolutionMapCapsule
		if len(f.AffectedEntities) > 0 {
			target = f.AffectedEntities[0]
			if cid := entityToCapsule[target]; cid != "" {
				cap = capsuleByID[cid]
			}
		}
		addSceneRisk(m, cap, snapshot.EvolutionMapRisk{
			ID:             "risk:finding:" + f.FindingID,
			CapsuleID:      entityToCapsule[target],
			Kind:           riskKind,
			Severity:       sev,
			Title:          f.Title,
			Detail:         f.Detail,
			TargetNodeID:   target,
			ProvenanceKind: snapshot.ProvenanceRecordedGovernance,
			SourceAnchors:  []string{"scene:finding:" + f.FindingID},
			EvidenceRefs:   f.EvidenceRefs,
			Freshness:      freshness,
			Stale:          riskKind == "stale_evidence" || sceneStale,
		})
	}

	snapshot.FinalizeEvolutionMap(m)
	return m
}

func EnrichSnapshotEvolutionMapWithManifold(m *snapshot.EvolutionMapProjection, mf *manifold.ManifoldResponse) {
	if m == nil || mf == nil || len(mf.Components) == 0 {
		return
	}
	if m.Observation.Repository != "" && mf.Repository != "" &&
		!strings.EqualFold(m.Observation.Repository, mf.Repository) &&
		!strings.HasSuffix(strings.ToLower(m.Observation.Repository), "/"+strings.ToLower(mf.Repository)) {
		return
	}

	existingNode := make(map[string]int, len(m.Nodes))
	for i, n := range m.Nodes {
		existingNode[n.ID] = i
	}
	existingEdge := make(map[string]bool, len(m.Edges))
	for _, e := range m.Edges {
		existingEdge[e.ID] = true
	}

	capByComponent := map[string]*snapshot.EvolutionMapCapsule{}
	for i := range m.Capsules {
		for _, comp := range m.Capsules[i].Components {
			capByComponent[comp] = &m.Capsules[i]
		}
	}

	includedComps := map[string]string{}
	limit := min(len(mf.Components), 24)
	for _, comp := range mf.Components[:limit] {
		if !comp.PresentAtRev {
			continue
		}
		nodeID := "arch:component:" + comp.ID
		includedComps[comp.ID] = nodeID
		anchors := []string{fmt.Sprintf("git:component:%s@%s", comp.ID, nonEmptyStr(mf.SelectedRev, "HEAD"))}
		for _, f := range comp.TopFiles {
			if strings.TrimSpace(f) != "" {
				anchors = append(anchors, "git:file:"+strings.TrimSpace(f))
			}
		}
		cap := capByComponent[comp.ID]
		capID := ""
		if cap != nil {
			capID = cap.ID
			cap.Files = append(cap.Files, comp.TopFiles...)
			cap.SpecRefs = append(cap.SpecRefs, comp.SpecCitations...)
			cap.NodeIDs = append(cap.NodeIDs, nodeID)
		}
		if idx, exists := existingNode[nodeID]; exists {
			m.Nodes[idx].SourceAnchors = append(m.Nodes[idx].SourceAnchors, anchors...)
			m.Nodes[idx].SpecRefs = append(m.Nodes[idx].SpecRefs, comp.SpecCitations...)
			continue
		}
		m.Nodes = append(m.Nodes, snapshot.EvolutionMapNode{
			ID:             nodeID,
			CapsuleID:      capID,
			Kind:           "component",
			RelationKind:   snapshot.RelationArchitecture,
			Label:          nonEmptyStr(comp.Label, comp.ID),
			Subtitle:       fmt.Sprintf("%s · %s · %df", nonEmptyStr(comp.Layer, "domain"), nonEmptyStr(comp.Language, "mixed"), comp.FileCount),
			Status:         nonEmptyStr(comp.StatusAtRev, "observed"),
			AssertedAsFact: true,
			ProvenanceKind: snapshot.ProvenanceDirectSource,
			SourceAnchors:  anchors,
			EvidenceRefs:   []string{nonEmptyStr(mf.SelectedRev, "HEAD")},
			SpecRefs:       comp.SpecCitations,
			Uncertainty:    snapshot.EvolutionMapUncertainty{Status: snapshot.UncertaintyGrounded},
			Freshness:      m.Observation.Freshness,
			Stale:          m.Observation.Freshness == "stale",
		})
		existingNode[nodeID] = len(m.Nodes) - 1
	}

	for _, e := range mf.Edges {
		fromID, okF := includedComps[e.From]
		toID, okT := includedComps[e.To]
		if !okF || !okT || fromID == toID {
			continue
		}
		edgeID := fmt.Sprintf("edge:manifold:%s->%s:%s", e.From, e.To, nonEmptyStr(e.Kind, "dep"))
		if existingEdge[edgeID] {
			continue
		}
		capID := ""
		if cap := capByComponent[e.From]; cap != nil {
			capID = cap.ID
		} else if cap := capByComponent[e.To]; cap != nil {
			capID = cap.ID
		}
		provKind := snapshot.ProvenanceDirectSource
		anchors := []string{}
		if e.Recorded {
			anchors = append(anchors, fmt.Sprintf("git:edge:%s->%s@%s", e.From, e.To, nonEmptyStr(mf.SelectedRev, "HEAD")))
		} else {
			provKind = snapshot.ProvenanceUnverifiedClaim
		}
		cand := snapshot.EvolutionMapEdge{
			ID:             edgeID,
			FromID:         fromID,
			ToID:           toID,
			CapsuleID:      capID,
			RelationKind:   snapshot.RelationDependency,
			Label:          nonEmptyStr(e.Kind, "depends_on"),
			Directional:    true,
			ProvenanceKind: provKind,
			SourceAnchors:  anchors,
			EvidenceRefs:   []string{nonEmptyStr(mf.SelectedRev, "HEAD")},
			Freshness:      m.Observation.Freshness,
			Stale:          m.Observation.Freshness == "stale",
		}
		evaluated, rej, keep := snapshot.EvaluateCandidateEdge(cand, true)
		if rej != nil {
			m.RejectedRelations = append(m.RejectedRelations, *rej)
		}
		if keep {
			existingEdge[evaluated.ID] = true
			m.Edges = append(m.Edges, evaluated)
		}
	}

	snapshot.FinalizeEvolutionMap(m)
}

func deriveSceneBaseline(sc *Scene, stale bool) snapshot.EvolutionMapBaseline {
	branches := []string{}
	for _, e := range sc.Entities {
		if e.Key.Kind == "authoring_binding" {
			if b, ok := e.Fields["branch"].(string); ok && strings.TrimSpace(b) != "" {
				branches = append(branches, strings.TrimSpace(b))
			}
		}
	}
	slices.Sort(branches)
	branches = slices.Compact(branches)

	b := snapshot.EvolutionMapBaseline{
		Availability:      "unavailable",
		LiveHead:          sc.Source.ObservedHeadSHA,
		LiveBranch:        sc.Source.Branch,
		WorkspaceBranches: branches,
	}

	for _, art := range sc.NonDBArtifacts {
		if strings.TrimSpace(art.BaseSHA) != "" {
			b.Ref = art.Path
			b.Commit = strings.TrimSpace(art.BaseSHA)
			b.Availability = "pinned"
			b.BaselineDrift = sc.Source.ObservedHeadSHA != "" && sc.Source.ObservedHeadSHA != b.Commit
			if b.BaselineDrift {
				b.DriftSummary = fmt.Sprintf("Pinned baseline %s (%s) differs from live head %s across %d workspaces.",
					art.Path, shortRev(b.Commit), shortRev(sc.Source.ObservedHeadSHA), len(branches))
			} else {
				b.DriftSummary = fmt.Sprintf("Pinned baseline %s (%s) matches observed head %s.",
					art.Path, shortRev(b.Commit), shortRev(sc.Source.ObservedHeadSHA))
			}
			return b
		}
	}

	if stale {
		b.DriftSummary = fmt.Sprintf("Pinned baseline unavailable in scene; observation coverage is %s.", sc.Source.Coverage)
	} else {
		b.DriftSummary = fmt.Sprintf("Pinned baseline unavailable; observing live head %s (%d active workspaces).",
			shortRev(sc.Source.ObservedHeadSHA), len(branches))
	}
	return b
}

func classifySceneEntity(e SceneEntity) (string, string) {
	switch e.Key.Kind {
	case "source_component":
		return snapshot.RelationArchitecture, snapshot.ProvenanceDirectSource
	case "spec_doc", "living_spec", "governance_artifact", "obligation", "decision", "decision_session", "intent", "commitment", "risk_zone":
		return snapshot.RelationRequirement, snapshot.ProvenanceRecordedGovernance
	case "agent", "authoring_binding", "task_owner":
		return snapshot.RelationOwnership, snapshot.ProvenanceRecordedGovernance
	case "task_verification", "proof_event", "approval", "action_witness", "health_cache", "claim":
		return snapshot.RelationEvidence, snapshot.ProvenanceObservedReceipt
	default:
		return snapshot.RelationBehavior, snapshot.ProvenanceRecordedGovernance
	}
}

func classifySceneEdgeKind(ed SceneEdge) string {
	switch ed.EdgeKind {
	case "source_depends_on", "depends_on", "blocks", "obligation_depends_on", "node_edge":
		return snapshot.RelationDependency
	case "owns", "assigned_to", "secondary_owner", "bound_to_workspace", "executes_in":
		return snapshot.RelationOwnership
	case "verifies", "evidences", "proves", "caches_health", "approves", "witnesses":
		return snapshot.RelationEvidence
	case "satisfies", "requires", "governs", "decides", "cites_spec":
		return snapshot.RelationRequirement
	case "touches_component", "modifies_component", "spec_links_component":
		return snapshot.RelationArchitecture
	default:
		return snapshot.RelationBehavior
	}
}

func classifySceneEdgeProvenance(ed SceneEdge) string {
	if ed.EdgeKind == "source_depends_on" {
		return snapshot.ProvenanceDirectSource
	}
	if ed.Authority == AuthorityArtifactRef || ed.Authority == AuthorityImmutableHistory || ed.Basis == BasisWitnessedEffect {
		return snapshot.ProvenanceObservedReceipt
	}
	return snapshot.ProvenanceRecordedGovernance
}

func sceneProvenanceAnchor(p ProvenanceRef, fallbackID string) string {
	if p.Carrier != "" && p.SourceLocation != "" {
		if p.PrimaryKey != "" {
			return fmt.Sprintf("%s:%s:%s", p.Carrier, p.SourceLocation, p.PrimaryKey)
		}
		return fmt.Sprintf("%s:%s", p.Carrier, p.SourceLocation)
	}
	if fallbackID != "" {
		return "scene:entity:" + fallbackID
	}
	return ""
}

func isSceneEntityStale(e SceneEntity) bool {
	if e.Coverage == CoverageStale {
		return true
	}
	if e.CandidateBinding != nil && (e.CandidateBinding.RevisionMismatch || e.CandidateBinding.LeaseMismatch ||
		(e.CandidateBinding.MatchesHeadSHA != nil && !*e.CandidateBinding.MatchesHeadSHA)) {
		return true
	}
	for _, fl := range e.EpistemicFlags {
		low := strings.ToLower(fl)
		if strings.Contains(low, "stale") || strings.Contains(low, "mismatch") || strings.Contains(low, "expired") {
			return true
		}
	}
	return strings.Contains(strings.ToLower(e.EpistemicState), "stale")
}

func isSceneEntityRegression(e SceneEntity) bool {
	low := strings.ToLower(e.EpistemicState)
	if strings.Contains(low, "failed") || strings.Contains(low, "blocked") || strings.Contains(low, "revoked") || strings.Contains(low, "regression") {
		return true
	}
	for _, fl := range e.EpistemicFlags {
		flLow := strings.ToLower(fl)
		if strings.Contains(flLow, "failed") || strings.Contains(flLow, "revoked") || strings.Contains(flLow, "regression") {
			return true
		}
	}
	return false
}

func isSceneOpenObligation(state string) bool {
	switch strings.ToLower(strings.TrimSpace(state)) {
	case "satisfied", "verified", "closed", "resolved", "waived":
		return false
	default:
		return true
	}
}

func classifySceneEntityUncertainty(e SceneEntity, stale bool) snapshot.EvolutionMapUncertainty {
	if stale {
		return snapshot.EvolutionMapUncertainty{
			Status:  snapshot.UncertaintyStale,
			Reasons: []string{"entity is stale, expired, or mismatched against current head/revision"},
		}
	}
	if e.Coverage != CoverageObserved && e.Coverage != "" {
		return snapshot.EvolutionMapUncertainty{
			Status:  snapshot.UncertaintyUncertain,
			Reasons: []string{fmt.Sprintf("entity coverage is %q", e.Coverage)},
		}
	}
	return snapshot.EvolutionMapUncertainty{Status: snapshot.UncertaintyGrounded}
}

func mapCoverageToFreshness(c CoverageState) string {
	switch c {
	case CoverageObserved:
		return "live"
	case CoverageStale:
		return "stale"
	case CoveragePartial, CoverageTruncated:
		return "degraded"
	case CoverageMissing, CoverageDenied, CoverageUnsupported, CoverageExcluded:
		return "disconnected"
	default:
		return "unknown"
	}
}

func extractStringSliceField(fields map[string]any, key string) []string {
	if len(fields) == 0 {
		return nil
	}
	switch v := fields[key].(type) {
	case []string:
		return slices.Clone(v)
	case []any:
		out := make([]string, 0, len(v))
		for _, item := range v {
			if s, ok := item.(string); ok && strings.TrimSpace(s) != "" {
				out = append(out, strings.TrimSpace(s))
			}
		}
		return out
	default:
		return nil
	}
}

func addSceneRisk(m *snapshot.EvolutionMapProjection, cap *snapshot.EvolutionMapCapsule, r snapshot.EvolutionMapRisk) {
	if !slices.ContainsFunc(m.VisibleRisks, func(x snapshot.EvolutionMapRisk) bool { return x.ID == r.ID }) {
		m.VisibleRisks = append(m.VisibleRisks, r)
	}
	if cap != nil {
		switch r.Kind {
		case "regression", "failed_proof", "blocked_task":
			if !slices.ContainsFunc(cap.Regressions, func(x snapshot.EvolutionMapRisk) bool { return x.ID == r.ID }) {
				cap.Regressions = append(cap.Regressions, r)
			}
		case "open_obligation":
			if !slices.ContainsFunc(cap.OpenObligations, func(x snapshot.EvolutionMapRisk) bool { return x.ID == r.ID }) {
				cap.OpenObligations = append(cap.OpenObligations, r)
			}
		case "stale_evidence":
			if !slices.ContainsFunc(cap.StaleEvidence, func(x snapshot.EvolutionMapRisk) bool { return x.ID == r.ID }) {
				cap.StaleEvidence = append(cap.StaleEvidence, r)
			}
		}
	}
}

func nonEmptyStr(val, fallback string) string {
	if s := strings.TrimSpace(val); s != "" {
		return s
	}
	return fallback
}
