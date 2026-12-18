package manifold

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"sort"
	"strings"
	"time"
)

const (
	CounterfactualSchemaVersion        = "darkmatter.counterfactual.v1"
	CounterfactualMaxCutSetEdges       = 8
	CounterfactualEpistemicClass       = "hypothetical_structural_perturbation_copy"
	CounterfactualGovernanceAuthority  = "none"
	CounterfactualTopCBRedistribution  = 5
)

var (
	ErrInvalidCounterfactualOp     = errors.New("invalid counterfactual operation")
	ErrCounterfactualTargetMissing = errors.New("counterfactual target does not exist in observed stratum")
	ErrCounterfactualCutSetBounds  = errors.New("sever_cut_set requires between 1 and 8 unique observed edges")
)

type CounterfactualEdgeRef struct {
	From string `json:"from"`
	To   string `json:"to"`
}

type CounterfactualPerturbation struct {
	Op       string                  `json:"op"`
	From     string                  `json:"from,omitempty"`
	To       string                  `json:"to,omitempty"`
	ModuleID string                  `json:"module_id,omitempty"`
	Edges    []CounterfactualEdgeRef `json:"edges,omitempty"`
	Stratum  string                  `json:"stratum,omitempty"`
}

type CounterfactualEpistemicContract struct {
	EpistemicClass            string `json:"epistemic_class"`
	MutatesRepository         bool   `json:"mutates_repository"`
	ImpliesRuntimeCausality   bool   `json:"implies_runtime_causality"`
	ImpliesFailureProbability bool   `json:"implies_failure_probability"`
	GovernanceAuthority       string `json:"governance_authority"`
}

func DefaultCounterfactualEpistemicContract() CounterfactualEpistemicContract {
	return CounterfactualEpistemicContract{
		EpistemicClass:            CounterfactualEpistemicClass,
		MutatesRepository:         false,
		ImpliesRuntimeCausality:   false,
		ImpliesFailureProbability: false,
		GovernanceAuthority:       CounterfactualGovernanceAuthority,
	}
}

type CounterfactualGraphSnapshot struct {
	V                 int `json:"v"`
	EDir              int `json:"e_dir"`
	EUndir            int `json:"e_undir"`
	Beta0             int `json:"beta_0"`
	Beta1             int `json:"beta_1"`
	SCCCount          int `json:"scc_count"`
	SCCNodes          int `json:"scc_nodes"`
	SDPCount          int `json:"sdp_count"`
	ReachabilityPairs int `json:"reachability_pairs"`
}

type CBRedistributionEntry struct {
	ModuleID string  `json:"module_id"`
	Before   float64 `json:"before"`
	After    float64 `json:"after"`
	Delta    float64 `json:"delta"`
}

type CounterfactualSensitivityDelta struct {
	DeltaBeta0             int                     `json:"delta_beta_0"`
	ExtraComponentSplits   int                     `json:"extra_component_splits"`
	DeltaBeta1             int                     `json:"delta_beta_1"`
	DeltaSCCCount          int                     `json:"delta_scc_count"`
	DeltaSCCNodes          int                     `json:"delta_scc_nodes"`
	SCCCollapsedIDs        []string                `json:"scc_collapsed_ids"`
	SCCSplitDetected       bool                    `json:"scc_split_detected"`
	DeltaSDPNet            int                     `json:"delta_sdp_net"`
	SDPEliminated          []SDPViolation          `json:"sdp_eliminated"`
	SDPCreatedByCascade    []SDPViolation          `json:"sdp_created_by_cascade"`
	DeltaReachabilityPairs int                     `json:"delta_reachability_pairs"`
	CBDirRedistribution    []CBRedistributionEntry `json:"cb_dir_redistribution"`
}

type CounterfactualResult struct {
	SchemaVersion             string                         `json:"schema_version"`
	EpistemicClass            string                         `json:"epistemic_class"`
	MutatesRepository         bool                           `json:"mutates_repository"`
	ImpliesRuntimeCausality   bool                           `json:"implies_runtime_causality"`
	ImpliesFailureProbability bool                           `json:"implies_failure_probability"`
	GovernanceAuthority       string                         `json:"governance_authority"`
	Repository                string                         `json:"repository"`
	RepoScope                 string                         `json:"repo_scope"`
	Rev                       string                         `json:"rev"`
	TreeSHA                   string                         `json:"tree_sha"`
	Stratum                   string                         `json:"stratum"`
	Perturbation              CounterfactualPerturbation     `json:"perturbation"`
	PerturbationDigest        string                         `json:"perturbation_digest"`
	RemovedEdges              []StratumEdge                  `json:"removed_edges"`
	IsolatedModule            string                         `json:"isolated_module,omitempty"`
	Before                    CounterfactualGraphSnapshot    `json:"before"`
	After                     CounterfactualGraphSnapshot    `json:"after"`
	Delta                     CounterfactualSensitivityDelta `json:"delta"`
	AffectedModules           []string                       `json:"affected_modules"`
	FreedFromSCC              []string                       `json:"freed_from_scc"`
	CascadeSDPModules         []string                       `json:"cascade_sdp_modules"`
	RemainingSCCs             [][]string                     `json:"remaining_sccs"`
	ComputeMs                 float64                        `json:"compute_ms"`
}

type CodebaseCounterfactualOptions struct {
	RepoRoot      string
	Rev           string
	PinnedHeadSHA string
	Perturbation  CounterfactualPerturbation
}

func NormalizePerturbation(req CounterfactualPerturbation) (CounterfactualPerturbation, error) {
	op := strings.ToLower(strings.TrimSpace(req.Op))
	stratum := strings.ToLower(strings.TrimSpace(req.Stratum))
	if stratum == "" {
		stratum = "code_graph"
	}
	if stratum != "code_graph" && stratum != "full_graph" {
		return CounterfactualPerturbation{}, fmt.Errorf("%w: invalid stratum %q (must be code_graph or full_graph)", ErrInvalidCounterfactualOp, req.Stratum)
	}

	out := CounterfactualPerturbation{
		Op:      op,
		Stratum: stratum,
	}

	switch op {
	case "omit_edge":
		from := strings.TrimSpace(req.From)
		to := strings.TrimSpace(req.To)
		if from == "" || to == "" || from == to {
			return CounterfactualPerturbation{}, fmt.Errorf("%w: omit_edge requires distinct non-empty from and to modules", ErrInvalidCounterfactualOp)
		}
		out.From = from
		out.To = to
		return out, nil

	case "isolate_module":
		mod := strings.TrimSpace(req.ModuleID)
		if mod == "" {
			return CounterfactualPerturbation{}, fmt.Errorf("%w: isolate_module requires non-empty module_id", ErrInvalidCounterfactualOp)
		}
		out.ModuleID = mod
		return out, nil

	case "sever_cut_set":
		if len(req.Edges) < 1 || len(req.Edges) > CounterfactualMaxCutSetEdges {
			return CounterfactualPerturbation{}, fmt.Errorf("%w: got %d edges", ErrCounterfactualCutSetBounds, len(req.Edges))
		}
		seen := make(map[string]bool, len(req.Edges))
		normEdges := make([]CounterfactualEdgeRef, 0, len(req.Edges))
		for _, e := range req.Edges {
			f := strings.TrimSpace(e.From)
			t := strings.TrimSpace(e.To)
			if f == "" || t == "" || f == t {
				return CounterfactualPerturbation{}, fmt.Errorf("%w: sever_cut_set edges must have distinct non-empty endpoints", ErrInvalidCounterfactualOp)
			}
			k := f + "\x00" + t
			if seen[k] {
				return CounterfactualPerturbation{}, fmt.Errorf("%w: duplicate edge %s -> %s in sever_cut_set", ErrCounterfactualCutSetBounds, f, t)
			}
			seen[k] = true
			normEdges = append(normEdges, CounterfactualEdgeRef{From: f, To: t})
		}
		sort.Slice(normEdges, func(i, j int) bool {
			if normEdges[i].From != normEdges[j].From {
				return normEdges[i].From < normEdges[j].From
			}
			return normEdges[i].To < normEdges[j].To
		})
		out.Edges = normEdges
		return out, nil

	default:
		return CounterfactualPerturbation{}, fmt.Errorf("%w: unsupported operation %q (only strictly subtractive omit_edge, isolate_module, sever_cut_set are permitted)", ErrInvalidCounterfactualOp, req.Op)
	}
}

func ComputePerturbationDigest(repoScope, revSHA string, p CounterfactualPerturbation) string {
	payload := struct {
		RepoScope    string                     `json:"repo_scope"`
		Rev          string                     `json:"rev"`
		Perturbation CounterfactualPerturbation `json:"perturbation"`
	}{
		RepoScope:    strings.TrimSpace(repoScope),
		Rev:          strings.TrimSpace(revSHA),
		Perturbation: p,
	}
	raw, _ := json.Marshal(payload)
	sum := sha256.Sum256(raw)
	return hex.EncodeToString(sum[:])
}

func BuildCodebaseCounterfactual(ctx context.Context, opts CodebaseCounterfactualOptions) (CounterfactualResult, error) {
	if _, err := NormalizePerturbation(opts.Perturbation); err != nil {
		return CounterfactualResult{}, err
	}
	mesh, err := BuildCodebaseMesh(ctx, CodebaseMeshOptions{
		RepoRoot:      opts.RepoRoot,
		Rev:           opts.Rev,
		PinnedHeadSHA: opts.PinnedHeadSHA,
	})
	if err != nil {
		return CounterfactualResult{}, err
	}
	return EvaluateCounterfactual(mesh, opts.Perturbation)
}

func deepCloneComponentsAndEdges(components []CodebaseComponentNode, edges []CodebaseDependencyEdge) ([]CodebaseComponentNode, []CodebaseDependencyEdge) {
	cCopy := make([]CodebaseComponentNode, len(components))
	for i, c := range components {
		cp := c
		if len(c.Interfaces) > 0 {
			cp.Interfaces = append([]string(nil), c.Interfaces...)
		}
		if len(c.Files) > 0 {
			cp.Files = append([]string(nil), c.Files...)
		}
		if len(c.RelocatedFrom) > 0 {
			cp.RelocatedFrom = append([]string(nil), c.RelocatedFrom...)
		}
		cCopy[i] = cp
	}
	eCopy := make([]CodebaseDependencyEdge, len(edges))
	for i, e := range edges {
		ep := e
		if len(e.EvidenceRefs) > 0 {
			ep.EvidenceRefs = append([]string(nil), e.EvidenceRefs...)
		}
		eCopy[i] = ep
	}
	return cCopy, eCopy
}

func resolveObservedNodeID(g StratumGraph, raw string) string {
	s := strings.TrimSpace(raw)
	if _, ok := g.IdxOf[s]; ok {
		return s
	}
	for id, comp := range g.NodeByID {
		if comp.CanonicalID != "" && comp.CanonicalID == s {
			return id
		}
	}
	return ""
}

func EvaluateCounterfactual(mesh CodebaseMeshResponse, rawReq CounterfactualPerturbation) (CounterfactualResult, error) {
	t0 := time.Now()
	req, err := NormalizePerturbation(rawReq)
	if err != nil {
		return CounterfactualResult{}, err
	}

	clonedComps, clonedEdges := deepCloneComponentsAndEdges(mesh.Components, mesh.Edges)

	includeSpecRef := req.Stratum == "full_graph"
	beforeGraph := BuildStratumGraph(clonedComps, clonedEdges, req.Stratum)
	beforeMetrics := computeStratumMetrics(clonedComps, clonedEdges, req.Stratum, includeSpecRef)

	type dirPair struct{ from, to string }
	observedDirEdge := make(map[dirPair]StratumEdge, len(beforeGraph.Edges))
	for _, e := range beforeGraph.Edges {
		observedDirEdge[dirPair{from: e.From, to: e.To}] = e
	}

	removeSet := make(map[dirPair]bool)
	removedEdges := make([]StratumEdge, 0)
	isolatedModule := ""

	switch req.Op {
	case "omit_edge":
		fromID := resolveObservedNodeID(beforeGraph, req.From)
		toID := resolveObservedNodeID(beforeGraph, req.To)
		if fromID == "" || toID == "" {
			return CounterfactualResult{}, fmt.Errorf("%w: edge %s -> %s endpoints not present in %s", ErrCounterfactualTargetMissing, req.From, req.To, req.Stratum)
		}
		se, ok := observedDirEdge[dirPair{from: fromID, to: toID}]
		if !ok {
			return CounterfactualResult{}, fmt.Errorf("%w: edge %s -> %s does not exist in %s", ErrCounterfactualTargetMissing, fromID, toID, req.Stratum)
		}
		req.From = fromID
		req.To = toID
		removeSet[dirPair{from: fromID, to: toID}] = true
		removedEdges = append(removedEdges, se)

	case "isolate_module":
		modID := resolveObservedNodeID(beforeGraph, req.ModuleID)
		if modID == "" {
			return CounterfactualResult{}, fmt.Errorf("%w: module %q does not exist in %s", ErrCounterfactualTargetMissing, req.ModuleID, req.Stratum)
		}
		req.ModuleID = modID
		isolatedModule = modID
		for _, se := range beforeGraph.Edges {
			if se.From == modID || se.To == modID {
				removeSet[dirPair{from: se.From, to: se.To}] = true
				removedEdges = append(removedEdges, se)
			}
		}

	case "sever_cut_set":
		resolvedEdges := make([]CounterfactualEdgeRef, 0, len(req.Edges))
		seenResolved := make(map[dirPair]bool, len(req.Edges))
		for _, er := range req.Edges {
			fromID := resolveObservedNodeID(beforeGraph, er.From)
			toID := resolveObservedNodeID(beforeGraph, er.To)
			if fromID == "" || toID == "" {
				return CounterfactualResult{}, fmt.Errorf("%w: cut edge %s -> %s endpoints not present in %s", ErrCounterfactualTargetMissing, er.From, er.To, req.Stratum)
			}
			pk := dirPair{from: fromID, to: toID}
			se, ok := observedDirEdge[pk]
			if !ok {
				return CounterfactualResult{}, fmt.Errorf("%w: cut edge %s -> %s does not exist in %s", ErrCounterfactualTargetMissing, fromID, toID, req.Stratum)
			}
			if seenResolved[pk] {
				return CounterfactualResult{}, fmt.Errorf("%w: duplicate resolved edge %s -> %s", ErrCounterfactualCutSetBounds, fromID, toID)
			}
			seenResolved[pk] = true
			removeSet[pk] = true
			removedEdges = append(removedEdges, se)
			resolvedEdges = append(resolvedEdges, CounterfactualEdgeRef{From: fromID, To: toID})
		}
		sort.Slice(resolvedEdges, func(i, j int) bool {
			if resolvedEdges[i].From != resolvedEdges[j].From {
				return resolvedEdges[i].From < resolvedEdges[j].From
			}
			return resolvedEdges[i].To < resolvedEdges[j].To
		})
		req.Edges = resolvedEdges
	}

	sort.Slice(removedEdges, func(i, j int) bool {
		if removedEdges[i].From != removedEdges[j].From {
			return removedEdges[i].From < removedEdges[j].From
		}
		return removedEdges[i].To < removedEdges[j].To
	})

	perturbedEdges := make([]CodebaseDependencyEdge, 0, len(clonedEdges))
	for _, e := range clonedEdges {
		if strings.EqualFold(e.ChangeKind, "removed") {
			continue
		}
		if !includeSpecRef && e.EdgeKind != "import" {
			continue
		}
		if removeSet[dirPair{from: e.From, to: e.To}] {
			continue
		}
		perturbedEdges = append(perturbedEdges, e)
	}

	afterGraph := BuildStratumGraph(clonedComps, perturbedEdges, req.Stratum)
	afterMetrics := computeStratumMetrics(clonedComps, perturbedEdges, req.Stratum, includeSpecRef)

	beforeReach := computeDirectedReachabilityPairs(len(beforeGraph.Nodes), beforeGraph.OutAdj)
	afterReach := computeDirectedReachabilityPairs(len(afterGraph.Nodes), afterGraph.OutAdj)

	beforeSCCNodes := countSCCNodes(beforeMetrics.SCCs)
	afterSCCNodes := countSCCNodes(afterMetrics.SCCs)

	deltaBeta0 := afterMetrics.Beta0 - beforeMetrics.Beta0
	extraSplits := deltaBeta0
	if isolatedModule != "" {

		if len(removedEdges) > 0 {
			extraSplits = deltaBeta0 - 1
		} else {
			extraSplits = 0
		}
	}
	if extraSplits < 0 {
		extraSplits = 0
	}

	beforeInSCC := make(map[string]bool, beforeSCCNodes)
	for _, scc := range beforeMetrics.SCCs {
		for _, id := range scc {
			beforeInSCC[id] = true
		}
	}
	afterSCCIndex := make(map[string]int, afterSCCNodes)
	for idx, scc := range afterMetrics.SCCs {
		for _, id := range scc {
			afterSCCIndex[id] = idx
		}
	}
	sccCollapsed := make([]string, 0)
	for id := range beforeInSCC {
		if _, stillIn := afterSCCIndex[id]; !stillIn {
			sccCollapsed = append(sccCollapsed, id)
		}
	}
	sort.Strings(sccCollapsed)

	sccSplitDetected := len(afterMetrics.SCCs) > len(beforeMetrics.SCCs)
	if !sccSplitDetected {
		for _, oldSCC := range beforeMetrics.SCCs {
			distinctNew := make(map[int]bool)
			for _, id := range oldSCC {
				if newIdx, ok := afterSCCIndex[id]; ok {
					distinctNew[newIdx] = true
				}
			}
			if len(distinctNew) >= 2 {
				sccSplitDetected = true
				break
			}
		}
	}

	beforeSDPMap := make(map[dirPair]SDPViolation, len(beforeMetrics.SDPViolations))
	for _, v := range beforeMetrics.SDPViolations {
		beforeSDPMap[dirPair{from: v.From, to: v.To}] = v
	}
	afterSDPMap := make(map[dirPair]SDPViolation, len(afterMetrics.SDPViolations))
	for _, v := range afterMetrics.SDPViolations {
		afterSDPMap[dirPair{from: v.From, to: v.To}] = v
	}
	sdpEliminated := make([]SDPViolation, 0)
	for k, v := range beforeSDPMap {
		if _, still := afterSDPMap[k]; !still {
			sdpEliminated = append(sdpEliminated, v)
		}
	}
	sdpCreated := make([]SDPViolation, 0)
	for k, v := range afterSDPMap {
		if _, existed := beforeSDPMap[k]; !existed {
			sdpCreated = append(sdpCreated, v)
		}
	}
	sortSDPViolations(sdpEliminated)
	sortSDPViolations(sdpCreated)

	beforeCB := make(map[string]float64, len(beforeMetrics.Modules))
	for _, m := range beforeMetrics.Modules {
		beforeCB[m.ID] = m.CBDir
	}
	redist := make([]CBRedistributionEntry, 0, len(afterMetrics.Modules))
	for _, m := range afterMetrics.Modules {
		bVal := beforeCB[m.ID]
		delta := round6(m.CBDir - bVal)
		if math.Abs(delta) > 1e-9 {
			redist = append(redist, CBRedistributionEntry{
				ModuleID: m.ID,
				Before:   round6(bVal),
				After:    round6(m.CBDir),
				Delta:    delta,
			})
		}
	}
	sort.Slice(redist, func(i, j int) bool {
		ai := math.Abs(redist[i].Delta)
		aj := math.Abs(redist[j].Delta)
		if ai != aj {
			return ai > aj
		}
		return redist[i].ModuleID < redist[j].ModuleID
	})
	if len(redist) > CounterfactualTopCBRedistribution {
		redist = redist[:CounterfactualTopCBRedistribution]
	}

	affectedSet := make(map[string]bool)
	if isolatedModule != "" {
		affectedSet[isolatedModule] = true
	}
	for _, e := range removedEdges {
		affectedSet[e.From] = true
		affectedSet[e.To] = true
	}
	for _, id := range sccCollapsed {
		affectedSet[id] = true
	}
	cascadeSet := make(map[string]bool)
	for _, v := range sdpCreated {
		cascadeSet[v.From] = true
		cascadeSet[v.To] = true
		affectedSet[v.From] = true
		affectedSet[v.To] = true
	}
	for _, v := range sdpEliminated {
		affectedSet[v.From] = true
		affectedSet[v.To] = true
	}
	for _, r := range redist {
		affectedSet[r.ModuleID] = true
	}

	affectedModules := sortedBoolKeys(affectedSet)
	cascadeSDPModules := sortedBoolKeys(cascadeSet)
	remainingSCCs := make([][]string, len(afterMetrics.SCCs))
	for i, scc := range afterMetrics.SCCs {
		remainingSCCs[i] = append([]string(nil), scc...)
	}

	contract := DefaultCounterfactualEpistemicContract()
	digest := ComputePerturbationDigest(mesh.RepoScope, mesh.Revision.SHA, req)

	return CounterfactualResult{
		SchemaVersion:             CounterfactualSchemaVersion,
		EpistemicClass:            contract.EpistemicClass,
		MutatesRepository:         contract.MutatesRepository,
		ImpliesRuntimeCausality:   contract.ImpliesRuntimeCausality,
		ImpliesFailureProbability: contract.ImpliesFailureProbability,
		GovernanceAuthority:       contract.GovernanceAuthority,
		Repository:                mesh.Repository,
		RepoScope:                 mesh.RepoScope,
		Rev:                       mesh.Revision.SHA,
		TreeSHA:                   mesh.Revision.TreeSHA,
		Stratum:                   req.Stratum,
		Perturbation:              req,
		PerturbationDigest:        digest,
		RemovedEdges:              removedEdges,
		IsolatedModule:            isolatedModule,
		Before: CounterfactualGraphSnapshot{
			V:                 beforeMetrics.V,
			EDir:              beforeMetrics.EDir,
			EUndir:            beforeMetrics.EUndir,
			Beta0:             beforeMetrics.Beta0,
			Beta1:             beforeMetrics.Beta1,
			SCCCount:          len(beforeMetrics.SCCs),
			SCCNodes:          beforeSCCNodes,
			SDPCount:          len(beforeMetrics.SDPViolations),
			ReachabilityPairs: beforeReach,
		},
		After: CounterfactualGraphSnapshot{
			V:                 afterMetrics.V,
			EDir:              afterMetrics.EDir,
			EUndir:            afterMetrics.EUndir,
			Beta0:             afterMetrics.Beta0,
			Beta1:             afterMetrics.Beta1,
			SCCCount:          len(afterMetrics.SCCs),
			SCCNodes:          afterSCCNodes,
			SDPCount:          len(afterMetrics.SDPViolations),
			ReachabilityPairs: afterReach,
		},
		Delta: CounterfactualSensitivityDelta{
			DeltaBeta0:             deltaBeta0,
			ExtraComponentSplits:   extraSplits,
			DeltaBeta1:             afterMetrics.Beta1 - beforeMetrics.Beta1,
			DeltaSCCCount:          len(afterMetrics.SCCs) - len(beforeMetrics.SCCs),
			DeltaSCCNodes:          afterSCCNodes - beforeSCCNodes,
			SCCCollapsedIDs:        sccCollapsed,
			SCCSplitDetected:       sccSplitDetected,
			DeltaSDPNet:            len(afterMetrics.SDPViolations) - len(beforeMetrics.SDPViolations),
			SDPEliminated:          sdpEliminated,
			SDPCreatedByCascade:    sdpCreated,
			DeltaReachabilityPairs: afterReach - beforeReach,
			CBDirRedistribution:    redist,
		},
		AffectedModules:   affectedModules,
		FreedFromSCC:      append([]string(nil), sccCollapsed...),
		CascadeSDPModules: cascadeSDPModules,
		RemainingSCCs:     remainingSCCs,
		ComputeMs:         math.Round(float64(time.Since(t0).Microseconds())/10.0) / 100.0,
	}, nil
}

func computeDirectedReachabilityPairs(n int, outAdj [][]int) int {
	if n <= 1 {
		return 0
	}
	total := 0
	visited := make([]int, n)
	queue := make([]int, 0, n)
	for s := 0; s < n; s++ {
		mark := s + 1
		visited[s] = mark
		queue = queue[:0]
		queue = append(queue, s)
		for head := 0; head < len(queue); head++ {
			u := queue[head]
			for _, v := range outAdj[u] {
				if visited[v] != mark {
					visited[v] = mark
					total++
					queue = append(queue, v)
				}
			}
		}
	}
	return total
}

func countSCCNodes(sccs [][]string) int {
	total := 0
	for _, scc := range sccs {
		total += len(scc)
	}
	return total
}

func sortSDPViolations(list []SDPViolation) {
	sort.Slice(list, func(i, j int) bool {
		if list[i].DeltaI != list[j].DeltaI {
			return list[i].DeltaI > list[j].DeltaI
		}
		if list[i].From != list[j].From {
			return list[i].From < list[j].From
		}
		return list[i].To < list[j].To
	})
}

func sortedBoolKeys(m map[string]bool) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}
