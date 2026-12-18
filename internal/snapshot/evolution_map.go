package snapshot

import (
	"crypto/sha256"
	"errors"
	"fmt"
	"math"
	"slices"
	"strings"
)

const (

	EvolutionMapSchema = "darkmatter.evolution_map.v1"

	EvolutionMapLayoutVersion = "evolution_map.spatial.v1"
)

const (
	ProvenanceDirectSource       = "direct_source"
	ProvenanceRecordedGovernance = "recorded_governance"
	ProvenanceObservedReceipt    = "observed_receipt"
	ProvenanceUnverifiedClaim    = "unverified_claim"
)

const (
	RelationArchitecture = "architecture"
	RelationBehavior     = "behavior"
	RelationDependency   = "dependency"
	RelationOwnership    = "ownership"
	RelationRequirement  = "requirement"
	RelationEvidence     = "evidence"
)

const (
	UncertaintyGrounded        = "grounded"
	UncertaintyUncertain       = "uncertain"
	UncertaintyUnverifiedClaim = "unverified_claim"
	UncertaintyStale           = "stale"
)

var ValidEvolutionMapRelationKinds = []string{
	RelationArchitecture,
	RelationBehavior,
	RelationDependency,
	RelationOwnership,
	RelationRequirement,
	RelationEvidence,
}

func IsValidEvolutionMapRelationKind(kind string) bool {
	return slices.Contains(ValidEvolutionMapRelationKinds, strings.TrimSpace(strings.ToLower(kind)))
}

func IsSupportedProvenanceKind(provenanceKind string) bool {
	switch provenanceKind {
	case ProvenanceDirectSource, ProvenanceRecordedGovernance, ProvenanceObservedReceipt:
		return true
	default:
		return false
	}
}

type EvolutionMapProjection struct {
	SchemaVersion          string                              `json:"schema_version"`
	GeneratedAt            string                              `json:"generated_at"`
	ReadOnly               bool                                `json:"read_only"`
	Observation            CapsuleObservation                  `json:"observation"`
	Baseline               EvolutionMapBaseline                `json:"baseline"`
	Layout                 EvolutionMapLayout                  `json:"layout"`
	Filter                 *EvolutionMapFilterState            `json:"filter,omitempty"`
	Capsules               []EvolutionMapCapsule               `json:"capsules"`
	Nodes                  []EvolutionMapNode                  `json:"nodes"`
	Edges                  []EvolutionMapEdge                  `json:"edges"`
	VisibleRisks           []EvolutionMapRisk                  `json:"visible_risks"`
	UncertaintyDisclosures []EvolutionMapUncertaintyDisclosure `json:"uncertainty_disclosures"`
	RejectedRelations      []EvolutionMapRejectedRelation      `json:"rejected_relations"`
	TextEquivalent         EvolutionMapTextEquivalent          `json:"text_equivalent"`
	Summary                EvolutionMapSummary                 `json:"summary"`
}

type EvolutionMapBaseline struct {
	Ref               string   `json:"ref,omitempty"`
	Commit            string   `json:"commit,omitempty"`
	Availability      string   `json:"availability"`
	LiveHead          string   `json:"live_head,omitempty"`
	LiveBranch        string   `json:"live_branch,omitempty"`
	WorkspaceBranches []string `json:"workspace_branches"`
	BaselineDrift     bool     `json:"baseline_drift"`
	DriftSummary      string   `json:"drift_summary"`
}

type EvolutionMapLayout struct {
	Version         string  `json:"version"`
	Width           float64 `json:"width"`
	Height          float64 `json:"height"`
	Deterministic   bool    `json:"deterministic"`
	NodeCount       int     `json:"node_count"`
	EdgeCount       int     `json:"edge_count"`
	HiddenNodeCount int     `json:"hidden_node_count"`
	HiddenEdgeCount int     `json:"hidden_edge_count"`
	Truncated       bool    `json:"truncated"`
}

type EvolutionMapFilterState struct {
	CapsuleID     string   `json:"capsule_id,omitempty"`
	RelationKinds []string `json:"relation_kinds,omitempty"`
	FocusID       string   `json:"focus_id,omitempty"`
	Applied       bool     `json:"applied"`
}

type EvolutionMapUncertainty struct {
	Status          string   `json:"status"`
	Reasons         []string `json:"reasons,omitempty"`
	MissingEvidence []string `json:"missing_evidence,omitempty"`
}

type EvolutionMapRisk struct {
	ID             string   `json:"id"`
	CapsuleID      string   `json:"capsule_id,omitempty"`
	Kind           string   `json:"kind"`
	Severity       string   `json:"severity"`
	Title          string   `json:"title"`
	Detail         string   `json:"detail"`
	TargetNodeID   string   `json:"target_node_id,omitempty"`
	ProvenanceKind string   `json:"provenance_kind"`
	SourceAnchors  []string `json:"source_anchors"`
	EvidenceRefs   []string `json:"evidence_refs"`
	Freshness      string   `json:"freshness"`
	Stale          bool     `json:"stale"`
}

type EvolutionMapCapsule struct {
	ID                  string                  `json:"id"`
	Title               string                  `json:"title"`
	IntentAnchor        string                  `json:"intent_anchor,omitempty"`
	State               string                  `json:"state"`
	X                   float64                 `json:"x"`
	Y                   float64                 `json:"y"`
	Width               float64                 `json:"width"`
	Height              float64                 `json:"height"`
	ProvenanceKind      string                  `json:"provenance_kind"`
	SourceAnchors       []string                `json:"source_anchors"`
	EvidenceRefs        []string                `json:"evidence_refs"`
	Uncertainty         EvolutionMapUncertainty `json:"uncertainty"`
	Freshness           string                  `json:"freshness"`
	Stale               bool                    `json:"stale"`
	NodeIDs             []string                `json:"node_ids"`
	Files               []string                `json:"files"`
	Components          []string                `json:"components"`
	TaskIDs             []string                `json:"task_ids"`
	SpecRefs            []string                `json:"spec_refs"`
	ReceiptRefs         []string                `json:"receipt_refs"`
	Regressions         []EvolutionMapRisk      `json:"regressions"`
	OpenObligations     []EvolutionMapRisk      `json:"open_obligations"`
	StaleEvidence       []EvolutionMapRisk      `json:"stale_evidence"`
	RegressionCount     int                     `json:"regression_count"`
	OpenObligationCount int                     `json:"open_obligation_count"`
	StaleEvidenceCount  int                     `json:"stale_evidence_count"`
	UncertainCount      int                     `json:"uncertain_count"`
}

type EvolutionMapNode struct {
	ID               string                  `json:"id"`
	CapsuleID        string                  `json:"capsule_id,omitempty"`
	Kind             string                  `json:"kind"`
	RelationKind     string                  `json:"relation_kind"`
	Label            string                  `json:"label"`
	Subtitle         string                  `json:"subtitle,omitempty"`
	Status           string                  `json:"status,omitempty"`
	X                float64                 `json:"x"`
	Y                float64                 `json:"y"`
	Width            float64                 `json:"width"`
	Height           float64                 `json:"height"`
	AssertedAsFact   bool                    `json:"asserted_as_fact"`
	ProvenanceKind   string                  `json:"provenance_kind"`
	SourceAnchors    []string                `json:"source_anchors"`
	EvidenceRefs     []string                `json:"evidence_refs"`
	SpecRefs         []string                `json:"spec_refs,omitempty"`
	ReceiptRefs      []string                `json:"receipt_refs,omitempty"`
	Uncertainty      EvolutionMapUncertainty `json:"uncertainty"`
	Freshness        string                  `json:"freshness"`
	Stale            bool                    `json:"stale"`
	IsRegression     bool                    `json:"is_regression,omitempty"`
	IsOpenObligation bool                    `json:"is_open_obligation,omitempty"`
	Metadata         map[string]any          `json:"metadata,omitempty"`
}

type EvolutionMapEdge struct {
	ID             string                  `json:"id"`
	FromID         string                  `json:"from_id"`
	ToID           string                  `json:"to_id"`
	CapsuleID      string                  `json:"capsule_id,omitempty"`
	RelationKind   string                  `json:"relation_kind"`
	Label          string                  `json:"label"`
	Directional    bool                    `json:"directional"`
	AssertedAsFact bool                    `json:"asserted_as_fact"`
	ProvenanceKind string                  `json:"provenance_kind"`
	SourceAnchors  []string                `json:"source_anchors"`
	EvidenceRefs   []string                `json:"evidence_refs"`
	Uncertainty    EvolutionMapUncertainty `json:"uncertainty"`
	Freshness      string                  `json:"freshness"`
	Stale          bool                    `json:"stale"`
}

type EvolutionMapUncertaintyDisclosure struct {
	ID          string   `json:"id"`
	Kind        string   `json:"kind"`
	Description string   `json:"description"`
	AffectedIDs []string `json:"affected_ids"`
}

type EvolutionMapRejectedRelation struct {
	ID           string   `json:"id"`
	FromID       string   `json:"from_id"`
	ToID         string   `json:"to_id"`
	RelationKind string   `json:"relation_kind"`
	Reason       string   `json:"reason"`
	Disposition  string   `json:"disposition"`
	EvidenceRefs []string `json:"evidence_refs,omitempty"`
}

type EvolutionMapTextEquivalent struct {
	Summary          string   `json:"summary"`
	BaselineLine     string   `json:"baseline_line"`
	CapsuleSummaries []string `json:"capsule_summaries"`
	RiskLines        []string `json:"risk_lines"`
	EdgeLines        []string `json:"edge_lines"`
	UncertaintyLines []string `json:"uncertainty_lines"`
}

type EvolutionMapSummary struct {
	CapsuleCount          int            `json:"capsule_count"`
	NodeCount             int            `json:"node_count"`
	EdgeCount             int            `json:"edge_count"`
	AssertedFactEdges     int            `json:"asserted_fact_edges"`
	UnverifiedClaimEdges  int            `json:"unverified_claim_edges"`
	RejectedRelationCount int            `json:"rejected_relation_count"`
	RegressionCount       int            `json:"regression_count"`
	OpenObligationCount   int            `json:"open_obligation_count"`
	StaleEvidenceCount    int            `json:"stale_evidence_count"`
	UncertainNodeCount    int            `json:"uncertain_node_count"`
	EdgesByRelationKind   map[string]int `json:"edges_by_relation_kind"`
}

type EvolutionMapFilter struct {
	CapsuleID     string
	RelationKinds []string
	FocusID       string
}

func EvaluateCandidateEdge(edge EvolutionMapEdge, downgradeUnverified bool) (EvolutionMapEdge, *EvolutionMapRejectedRelation, bool) {
	edge.SourceAnchors = sortedNonEmpty(edge.SourceAnchors)
	edge.EvidenceRefs = sortedNonEmpty(edge.EvidenceRefs)
	edge.Directional = true

	if !IsValidEvolutionMapRelationKind(edge.RelationKind) {
		rej := &EvolutionMapRejectedRelation{
			ID:           edge.ID,
			FromID:       edge.FromID,
			ToID:         edge.ToID,
			RelationKind: edge.RelationKind,
			Reason:       fmt.Sprintf("unsupported relation_kind %q", edge.RelationKind),
			Disposition:  "rejected",
			EvidenceRefs: edge.EvidenceRefs,
		}
		return EvolutionMapEdge{}, rej, false
	}

	missingAnchors := len(edge.SourceAnchors) == 0
	unsupportedProv := !IsSupportedProvenanceKind(edge.ProvenanceKind)
	if missingAnchors || unsupportedProv {
		reason := "missing explicit source_anchors for architectural/engineering relation"
		if !missingAnchors && unsupportedProv {
			reason = fmt.Sprintf("provenance_kind %q is not backed by direct_source, recorded_governance, or observed_receipt", edge.ProvenanceKind)
		}
		if !downgradeUnverified {
			rej := &EvolutionMapRejectedRelation{
				ID:           edge.ID,
				FromID:       edge.FromID,
				ToID:         edge.ToID,
				RelationKind: edge.RelationKind,
				Reason:       reason,
				Disposition:  "rejected",
				EvidenceRefs: edge.EvidenceRefs,
			}
			return EvolutionMapEdge{}, rej, false
		}
		edge.AssertedAsFact = false
		edge.ProvenanceKind = ProvenanceUnverifiedClaim
		edge.Uncertainty = EvolutionMapUncertainty{
			Status:  UncertaintyUnverifiedClaim,
			Reasons: sortedNonEmpty(append(edge.Uncertainty.Reasons, reason)),
			MissingEvidence: sortedNonEmpty(append(edge.Uncertainty.MissingEvidence,
				"explicit source_anchor or attested governance/receipt link required")),
		}
		rej := &EvolutionMapRejectedRelation{
			ID:           edge.ID,
			FromID:       edge.FromID,
			ToID:         edge.ToID,
			RelationKind: edge.RelationKind,
			Reason:       reason,
			Disposition:  "downgraded_unverified_claim",
			EvidenceRefs: edge.EvidenceRefs,
		}
		return edge, rej, true
	}

	edge.AssertedAsFact = true
	if edge.Uncertainty.Status == "" {
		if edge.Stale {
			edge.Uncertainty.Status = UncertaintyStale
		} else {
			edge.Uncertainty.Status = UncertaintyGrounded
		}
	}
	return edge, nil, true
}

func ValidateEvolutionMap(m *EvolutionMapProjection) error {
	if m == nil {
		return errors.New("evolution map is nil")
	}
	if m.SchemaVersion != EvolutionMapSchema {
		return fmt.Errorf("unexpected schema_version %q", m.SchemaVersion)
	}
	if !m.ReadOnly {
		return errors.New("evolution map must be strictly read_only")
	}
	for _, n := range m.Nodes {
		if n.AssertedAsFact {
			if len(n.SourceAnchors) == 0 {
				return fmt.Errorf("asserted fact node %q lacks source_anchors", n.ID)
			}
			if !IsSupportedProvenanceKind(n.ProvenanceKind) {
				return fmt.Errorf("asserted fact node %q has unsupported provenance_kind %q", n.ID, n.ProvenanceKind)
			}
		} else if n.ProvenanceKind != ProvenanceUnverifiedClaim {
			return fmt.Errorf("non-fact node %q must be marked unverified_claim, got %q", n.ID, n.ProvenanceKind)
		}
		if n.Uncertainty.Status == "" {
			return fmt.Errorf("node %q lacks uncertainty.status", n.ID)
		}
	}
	for _, e := range m.Edges {
		if e.AssertedAsFact {
			if len(e.SourceAnchors) == 0 {
				return fmt.Errorf("asserted fact edge %q lacks source_anchors", e.ID)
			}
			if !IsSupportedProvenanceKind(e.ProvenanceKind) {
				return fmt.Errorf("asserted fact edge %q has unsupported provenance_kind %q", e.ID, e.ProvenanceKind)
			}
		} else if e.ProvenanceKind != ProvenanceUnverifiedClaim {
			return fmt.Errorf("non-fact edge %q must be marked unverified_claim, got %q", e.ID, e.ProvenanceKind)
		}
		if e.Uncertainty.Status == "" {
			return fmt.Errorf("edge %q lacks uncertainty.status", e.ID)
		}
	}
	return nil
}

func (s *Snapshot) BuildEvolutionMap() *EvolutionMapProjection {
	s.EnsureNonNilSlices()
	if s.Capsules == nil {
		s.BuildEvolutionCapsules()
	}

	observedHead := s.Source.HeadCommit
	if observedHead == "" {
		observedHead = s.Source.HeadSHA
	}
	freshness := s.Source.Freshness
	if freshness == "" {
		freshness = "unknown"
	}
	obsFreshness := freshness
	if s.Source.Replayed && s.Source.CapturedFreshness != "" {
		obsFreshness = s.Source.CapturedFreshness
	}
	snapshotStale := freshness == "stale" || freshness == "degraded" || freshness == "disconnected" || s.Source.Replayed

	baseline := buildEvolutionMapBaseline(s, observedHead, snapshotStale)

	m := &EvolutionMapProjection{
		SchemaVersion: EvolutionMapSchema,
		GeneratedAt:   s.GeneratedAt,
		ReadOnly:      true,
		Observation: CapsuleObservation{
			Repository:   s.Source.Repository,
			CheckoutID:   s.Source.CheckoutID,
			ObservedHead: observedHead,
			Watermark:    s.Source.Watermark,
			ObservedAt:   s.GeneratedAt,
			Freshness:    obsFreshness,
		},
		Baseline:               baseline,
		Capsules:               []EvolutionMapCapsule{},
		Nodes:                  []EvolutionMapNode{},
		Edges:                  []EvolutionMapEdge{},
		VisibleRisks:           []EvolutionMapRisk{},
		UncertaintyDisclosures: []EvolutionMapUncertaintyDisclosure{},
		RejectedRelations:      []EvolutionMapRejectedRelation{},
	}

	if baseline.Availability != "pinned" {
		m.UncertaintyDisclosures = append(m.UncertaintyDisclosures, EvolutionMapUncertaintyDisclosure{
			ID:          "uncertainty:baseline_unavailable",
			Kind:        "missing_baseline",
			Description: baseline.DriftSummary,
			AffectedIDs: []string{s.Source.Repository},
		})
	}
	if snapshotStale {
		m.UncertaintyDisclosures = append(m.UncertaintyDisclosures, EvolutionMapUncertaintyDisclosure{
			ID:          "uncertainty:stale_observation",
			Kind:        "stale_observation",
			Description: fmt.Sprintf("Observation freshness is %q; workspace state may have advanced past recorded watermark %q.", freshness, s.Source.Watermark),
			AffectedIDs: []string{s.Source.Repository},
		})
	}

	tasksByID := make(map[string]Task, len(s.Tasks))
	for _, t := range s.Tasks {
		if t.ID != "" {
			tasksByID[t.ID] = t
		}
	}
	eventsByID := make(map[string]Event, len(s.Events))
	for _, ev := range s.Events {
		if ev.EventID != "" {
			eventsByID[ev.EventID] = ev
		}
	}
	proofsByID := make(map[string]Proof, len(s.Proofs))
	for _, p := range s.Proofs {
		if p.ID != "" {
			proofsByID[p.ID] = p
		}
	}
	knowledgeByID := make(map[string]KnowledgeItem, len(s.Knowledge))
	for _, k := range s.Knowledge {
		if k.ID != "" {
			knowledgeByID[k.ID] = k
		}
	}
	workspacesByID := make(map[string]Workspace, len(s.Workspaces))
	for _, w := range s.Workspaces {
		if w.ID != "" {
			workspacesByID[w.ID] = w
		}
	}
	agentsByTask := map[string][]Agent{}
	for _, a := range s.Agents {
		if a.CurrentTaskID != "" {
			agentsByTask[a.CurrentTaskID] = append(agentsByTask[a.CurrentTaskID], a)
		}
	}
	for k := range agentsByTask {
		slices.SortFunc(agentsByTask[k], func(a, b Agent) int { return strings.Compare(a.AgentID, b.AgentID) })
	}

	nodeIndex := map[string]int{}
	addNode := func(n EvolutionMapNode) {
		n.SourceAnchors = sortedNonEmpty(n.SourceAnchors)
		n.EvidenceRefs = sortedNonEmpty(n.EvidenceRefs)
		n.SpecRefs = sortedNonEmpty(n.SpecRefs)
		n.ReceiptRefs = sortedNonEmpty(n.ReceiptRefs)
		if n.Freshness == "" {
			n.Freshness = freshness
		}
		if len(n.SourceAnchors) == 0 || !IsSupportedProvenanceKind(n.ProvenanceKind) {
			n.AssertedAsFact = false
			n.ProvenanceKind = ProvenanceUnverifiedClaim
			n.Uncertainty = EvolutionMapUncertainty{
				Status:  UncertaintyUnverifiedClaim,
				Reasons: sortedNonEmpty(append(n.Uncertainty.Reasons, "node lacks explicit source anchor or supported provenance")),
			}
		} else {
			n.AssertedAsFact = true
			if n.Uncertainty.Status == "" {
				if n.Stale {
					n.Uncertainty.Status = UncertaintyStale
				} else {
					n.Uncertainty.Status = UncertaintyGrounded
				}
			}
		}
		if idx, exists := nodeIndex[n.ID]; exists {

			existing := &m.Nodes[idx]
			existing.SourceAnchors = sortedNonEmpty(append(existing.SourceAnchors, n.SourceAnchors...))
			existing.EvidenceRefs = sortedNonEmpty(append(existing.EvidenceRefs, n.EvidenceRefs...))
			existing.SpecRefs = sortedNonEmpty(append(existing.SpecRefs, n.SpecRefs...))
			existing.ReceiptRefs = sortedNonEmpty(append(existing.ReceiptRefs, n.ReceiptRefs...))
			existing.Stale = existing.Stale || n.Stale
			existing.IsRegression = existing.IsRegression || n.IsRegression
			existing.IsOpenObligation = existing.IsOpenObligation || n.IsOpenObligation
			return
		}
		nodeIndex[n.ID] = len(m.Nodes)
		m.Nodes = append(m.Nodes, n)
	}

	edgeSeen := map[string]bool{}
	addEdge := func(edge EvolutionMapEdge, downgradeUnverified bool) {
		if edge.ID == "" {
			edge.ID = deterministicMapID("edge", edge.FromID, edge.RelationKind, edge.ToID, edge.Label)
		}
		if edgeSeen[edge.ID] {
			return
		}
		if edge.Freshness == "" {
			edge.Freshness = freshness
		}
		evaluated, rejected, keep := EvaluateCandidateEdge(edge, downgradeUnverified)
		if rejected != nil {
			m.RejectedRelations = append(m.RejectedRelations, *rejected)
		}
		if !keep {
			return
		}
		edgeSeen[evaluated.ID] = true
		m.Edges = append(m.Edges, evaluated)
	}

	riskSeen := map[string]bool{}
	addRisk := func(cap *EvolutionMapCapsule, r EvolutionMapRisk) {
		if r.ID == "" {
			r.ID = deterministicMapID("risk", r.CapsuleID, r.Kind, r.TargetNodeID, r.Title)
		}
		r.SourceAnchors = sortedNonEmpty(r.SourceAnchors)
		r.EvidenceRefs = sortedNonEmpty(r.EvidenceRefs)
		if r.Freshness == "" {
			r.Freshness = freshness
		}
		if !riskSeen[r.ID] {
			riskSeen[r.ID] = true
			m.VisibleRisks = append(m.VisibleRisks, r)
		}
		if cap != nil {
			switch r.Kind {
			case "regression", "failed_proof", "blocked_task":
				if !slices.ContainsFunc(cap.Regressions, func(x EvolutionMapRisk) bool { return x.ID == r.ID }) {
					cap.Regressions = append(cap.Regressions, r)
				}
			case "open_obligation":
				if !slices.ContainsFunc(cap.OpenObligations, func(x EvolutionMapRisk) bool { return x.ID == r.ID }) {
					cap.OpenObligations = append(cap.OpenObligations, r)
				}
			case "stale_evidence":
				if !slices.ContainsFunc(cap.StaleEvidence, func(x EvolutionMapRisk) bool { return x.ID == r.ID }) {
					cap.StaleEvidence = append(cap.StaleEvidence, r)
				}
			}
		}
	}

	taskToCapsule := map[string]string{}
	capsulePtrByID := map[string]*EvolutionMapCapsule{}

	for _, c := range s.Capsules.Items {
		capStale := snapshotStale || c.State == "stale"
		capAnchors := make([]string, 0, len(c.TaskIDs)+1)
		if c.IntentAnchor != "" {
			capAnchors = append(capAnchors, "snapshot:intent:"+c.IntentAnchor)
		}
		for _, tid := range c.TaskIDs {
			capAnchors = append(capAnchors, "snapshot:task:"+tid)
			taskToCapsule[tid] = c.ID
		}
		capUncertainty := EvolutionMapUncertainty{Status: UncertaintyGrounded}
		if capStale {
			capUncertainty.Status = UncertaintyStale
			capUncertainty.Reasons = append(capUncertainty.Reasons, "capsule observation freshness is stale")
		} else if c.State == "evidence_pending" || len(c.ProofIDs) == 0 {
			capUncertainty.Status = UncertaintyUncertain
			capUncertainty.Reasons = append(capUncertainty.Reasons, "capsule has pending or unlinked verification evidence")
			capUncertainty.MissingEvidence = append(capUncertainty.MissingEvidence, "verified proof receipt covering current candidate")
		}

		emCap := EvolutionMapCapsule{
			ID:              c.ID,
			Title:           c.Title,
			IntentAnchor:    c.IntentAnchor,
			State:           c.State,
			ProvenanceKind:  ProvenanceRecordedGovernance,
			SourceAnchors:   sortedNonEmpty(capAnchors),
			EvidenceRefs:    sortedNonEmpty(append(slices.Clone(c.EventIDs), c.ProofIDs...)),
			Uncertainty:     capUncertainty,
			Freshness:       freshness,
			Stale:           capStale,
			NodeIDs:         []string{},
			Files:           []string{},
			Components:      slices.Clone(c.Components),
			TaskIDs:         slices.Clone(c.TaskIDs),
			SpecRefs:        []string{},
			ReceiptRefs:     []string{},
			Regressions:     []EvolutionMapRisk{},
			OpenObligations: []EvolutionMapRisk{},
			StaleEvidence:   []EvolutionMapRisk{},
		}
		m.Capsules = append(m.Capsules, emCap)
	}
	for i := range m.Capsules {
		capsulePtrByID[m.Capsules[i].ID] = &m.Capsules[i]
	}

	for _, c := range s.Capsules.Items {
		cap := capsulePtrByID[c.ID]

		if c.IntentAnchor != "" {
			intentNodeID := "req:intent:" + c.IntentAnchor
			intentTitle := c.Title
			intentStatus := "recorded"
			intentAnchors := []string{"snapshot:intent:" + c.IntentAnchor}
			if k, ok := knowledgeByID[c.IntentAnchor]; ok {
				if strings.TrimSpace(k.Title) != "" {
					intentTitle = k.Title
				}
				if k.Status != "" {
					intentStatus = k.Status
				}
				intentAnchors = append(intentAnchors, "snapshot:knowledge:"+k.ID)
				if k.Provenance != "" {
					intentAnchors = append(intentAnchors, "source:"+k.Provenance)
					if isSpecPath(k.Provenance) {
						cap.SpecRefs = append(cap.SpecRefs, k.Provenance)
					}
				}
			}
			addNode(EvolutionMapNode{
				ID:             intentNodeID,
				CapsuleID:      c.ID,
				Kind:           "intent",
				RelationKind:   RelationRequirement,
				Label:          intentTitle,
				Subtitle:       c.IntentAnchor,
				Status:         intentStatus,
				ProvenanceKind: ProvenanceRecordedGovernance,
				SourceAnchors:  intentAnchors,
				EvidenceRefs:   c.ProofIDs,
				SpecRefs:       cap.SpecRefs,
				Freshness:      freshness,
				Stale:          cap.Stale,
			})
			cap.NodeIDs = append(cap.NodeIDs, intentNodeID)
		}

		for _, oid := range c.ObligationIDs {
			obl, ok := knowledgeByID[oid]
			if !ok {
				continue
			}
			oblNodeID := "req:obligation:" + obl.ID
			oblOpen := isOpenObligationStatus(obl.Status)
			oblAnchors := []string{"snapshot:obligation:" + obl.ID}
			oblSpecs := []string{}
			if obl.Provenance != "" {
				oblAnchors = append(oblAnchors, "snapshot:provenance:"+obl.Provenance)
				if isSpecPath(obl.Provenance) {
					oblSpecs = append(oblSpecs, obl.Provenance)
					cap.SpecRefs = append(cap.SpecRefs, obl.Provenance)
				}
			}
			oblUnc := EvolutionMapUncertainty{Status: UncertaintyGrounded}
			if oblOpen {
				oblUnc.Status = UncertaintyUncertain
				oblUnc.Reasons = append(oblUnc.Reasons, fmt.Sprintf("obligation status is %q", nonEmptyOr(obl.Status, "open")))
				if obl.RequiredProofs != nil && len(*obl.RequiredProofs) > 0 {
					oblUnc.MissingEvidence = append(oblUnc.MissingEvidence, *obl.RequiredProofs...)
				} else {
					oblUnc.MissingEvidence = append(oblUnc.MissingEvidence, "verified obligation satisfaction receipt")
				}
			}
			addNode(EvolutionMapNode{
				ID:               oblNodeID,
				CapsuleID:        c.ID,
				Kind:             "obligation",
				RelationKind:     RelationRequirement,
				Label:            nonEmptyOr(obl.Title, obl.ID),
				Subtitle:         "obligation · " + nonEmptyOr(obl.Status, "open"),
				Status:           nonEmptyOr(obl.Status, "open"),
				ProvenanceKind:   ProvenanceRecordedGovernance,
				SourceAnchors:    oblAnchors,
				EvidenceRefs:     c.ProofIDs,
				SpecRefs:         oblSpecs,
				Uncertainty:      oblUnc,
				Freshness:        freshness,
				Stale:            cap.Stale,
				IsOpenObligation: oblOpen,
			})
			cap.NodeIDs = append(cap.NodeIDs, oblNodeID)
			if c.IntentAnchor != "" {
				addEdge(EvolutionMapEdge{
					FromID:         "req:intent:" + c.IntentAnchor,
					ToID:           oblNodeID,
					CapsuleID:      c.ID,
					RelationKind:   RelationRequirement,
					Label:          "requires",
					ProvenanceKind: ProvenanceRecordedGovernance,
					SourceAnchors:  oblAnchors,
					EvidenceRefs:   []string{obl.ID},
					Freshness:      freshness,
					Stale:          cap.Stale,
				}, false)
			}
			if oblOpen {
				addRisk(cap, EvolutionMapRisk{
					ID:             "risk:open_obligation:" + obl.ID,
					CapsuleID:      c.ID,
					Kind:           "open_obligation",
					Severity:       "high",
					Title:          "Open obligation: " + nonEmptyOr(obl.Title, obl.ID),
					Detail:         fmt.Sprintf("Obligation %s remains %s and is not satisfied by current verified evidence.", obl.ID, nonEmptyOr(obl.Status, "open")),
					TargetNodeID:   oblNodeID,
					ProvenanceKind: ProvenanceRecordedGovernance,
					SourceAnchors:  oblAnchors,
					EvidenceRefs:   []string{obl.ID},
					Freshness:      freshness,
					Stale:          cap.Stale,
				})
			}
		}

		for _, tid := range c.TaskIDs {
			task, ok := tasksByID[tid]
			if !ok {
				continue
			}
			taskNodeID := "beh:task:" + task.ID
			normStatus := NormalizeTaskStatus(task.Status)
			isBlocked := normStatus == "blocked"
			isRegressionTask := isRegressionTaskOrTags(task)
			taskStale := cap.Stale || task.LeaseState == "stale"

			taskUnc := EvolutionMapUncertainty{Status: UncertaintyGrounded}
			if taskStale {
				taskUnc.Status = UncertaintyStale
				if task.LeaseState == "stale" {
					taskUnc.Reasons = append(taskUnc.Reasons, "task lease is stale")
				}
				if cap.Stale {
					taskUnc.Reasons = append(taskUnc.Reasons, "snapshot observation is stale")
				}
			} else if (normStatus == "done" || normStatus == "closed") && task.VerificationState != "verified" {
				taskUnc.Status = UncertaintyUncertain
				taskUnc.Reasons = append(taskUnc.Reasons, "task marked done without verified proof receipt")
				taskUnc.MissingEvidence = append(taskUnc.MissingEvidence, "candidate-bound task_verification receipt")
			}

			taskAnchors := []string{"snapshot:task:" + task.ID}
			if task.Component != "" {
				taskAnchors = append(taskAnchors, "source:component:"+task.Component)
			}
			addNode(EvolutionMapNode{
				ID:             taskNodeID,
				CapsuleID:      c.ID,
				Kind:           "task",
				RelationKind:   RelationBehavior,
				Label:          nonEmptyOr(task.Title, task.ID),
				Subtitle:       fmt.Sprintf("%s · %s", normStatus, nonEmptyOr(task.VerificationState, "unverified")),
				Status:         normStatus,
				ProvenanceKind: ProvenanceRecordedGovernance,
				SourceAnchors:  taskAnchors,
				EvidenceRefs:   []string{task.ID},
				Uncertainty:    taskUnc,
				Freshness:      freshness,
				Stale:          taskStale,
				IsRegression:   isBlocked || isRegressionTask,
				Metadata: map[string]any{
					"task_id":            task.ID,
					"priority":           task.Priority,
					"verification_state": task.VerificationState,
					"lease_state":        task.LeaseState,
					"component":          task.Component,
				},
			})
			cap.NodeIDs = append(cap.NodeIDs, taskNodeID)

			if c.IntentAnchor != "" {
				addEdge(EvolutionMapEdge{
					FromID:         "req:intent:" + c.IntentAnchor,
					ToID:           taskNodeID,
					CapsuleID:      c.ID,
					RelationKind:   RelationRequirement,
					Label:          "realized_by",
					ProvenanceKind: ProvenanceRecordedGovernance,
					SourceAnchors:  []string{"snapshot:task:" + task.ID, "snapshot:intent:" + c.IntentAnchor},
					EvidenceRefs:   []string{task.ID},
					Freshness:      freshness,
					Stale:          taskStale,
				}, false)
			}

			if comp := strings.TrimSpace(task.Component); comp != "" {
				compNodeID := "arch:component:" + comp
				compAnchors := []string{"source:component:" + comp, "snapshot:task:" + task.ID}
				addNode(EvolutionMapNode{
					ID:             compNodeID,
					CapsuleID:      c.ID,
					Kind:           "component",
					RelationKind:   RelationArchitecture,
					Label:          comp,
					Subtitle:       "recorded source component",
					Status:         "anchored",
					ProvenanceKind: ProvenanceDirectSource,
					SourceAnchors:  compAnchors,
					EvidenceRefs:   []string{task.ID},
					Freshness:      freshness,
					Stale:          cap.Stale,
				})
				cap.NodeIDs = append(cap.NodeIDs, compNodeID)
				cap.Components = append(cap.Components, comp)
				if isLikelyFilePath(comp) {
					cap.Files = append(cap.Files, comp)
				}
				addEdge(EvolutionMapEdge{
					FromID:         taskNodeID,
					ToID:           compNodeID,
					CapsuleID:      c.ID,
					RelationKind:   RelationArchitecture,
					Label:          "modifies_component",
					ProvenanceKind: ProvenanceRecordedGovernance,
					SourceAnchors:  compAnchors,
					EvidenceRefs:   []string{task.ID},
					Freshness:      freshness,
					Stale:          taskStale,
				}, false)
			}

			ownerID := strings.TrimSpace(task.AssignedTo)
			if ownerID == "" {
				ownerID = strings.TrimSpace(task.Owner)
			}
			if ownerID != "" {
				agentNodeID := "own:agent:" + ownerID
				agentAnchors := []string{"snapshot:task:" + task.ID, "snapshot:agent:" + ownerID}
				addNode(EvolutionMapNode{
					ID:             agentNodeID,
					CapsuleID:      c.ID,
					Kind:           "agent",
					RelationKind:   RelationOwnership,
					Label:          ownerID,
					Subtitle:       "custody owner",
					Status:         nonEmptyOr(task.LeaseState, "recorded"),
					ProvenanceKind: ProvenanceRecordedGovernance,
					SourceAnchors:  agentAnchors,
					EvidenceRefs:   []string{task.ID},
					Freshness:      freshness,
					Stale:          task.LeaseState == "stale" || cap.Stale,
				})
				cap.NodeIDs = append(cap.NodeIDs, agentNodeID)
				addEdge(EvolutionMapEdge{
					FromID:         agentNodeID,
					ToID:           taskNodeID,
					CapsuleID:      c.ID,
					RelationKind:   RelationOwnership,
					Label:          "owns",
					ProvenanceKind: ProvenanceRecordedGovernance,
					SourceAnchors:  agentAnchors,
					EvidenceRefs:   []string{task.ID},
					Freshness:      freshness,
					Stale:          task.LeaseState == "stale" || cap.Stale,
				}, false)
			}
			for _, ag := range agentsByTask[task.ID] {
				if ag.AgentID == "" || ag.AgentID == ownerID {
					continue
				}
				agentNodeID := "own:agent:" + ag.AgentID
				agentStale := cap.Stale || ag.Status == "stale"
				agentAnchors := []string{"snapshot:agent:" + ag.AgentID, "snapshot:task:" + task.ID}
				addNode(EvolutionMapNode{
					ID:             agentNodeID,
					CapsuleID:      c.ID,
					Kind:           "agent",
					RelationKind:   RelationOwnership,
					Label:          ag.AgentID,
					Subtitle:       "agent · " + nonEmptyOr(ag.Status, "observed"),
					Status:         ag.Status,
					ProvenanceKind: ProvenanceRecordedGovernance,
					SourceAnchors:  agentAnchors,
					EvidenceRefs:   []string{task.ID},
					Freshness:      freshness,
					Stale:          agentStale,
				})
				cap.NodeIDs = append(cap.NodeIDs, agentNodeID)
				addEdge(EvolutionMapEdge{
					FromID:         agentNodeID,
					ToID:           taskNodeID,
					CapsuleID:      c.ID,
					RelationKind:   RelationOwnership,
					Label:          "active_on",
					ProvenanceKind: ProvenanceRecordedGovernance,
					SourceAnchors:  agentAnchors,
					EvidenceRefs:   []string{task.ID},
					Freshness:      freshness,
					Stale:          agentStale,
				}, false)
			}

			if isBlocked {
				addRisk(cap, EvolutionMapRisk{
					ID:             "risk:blocked_task:" + task.ID,
					CapsuleID:      c.ID,
					Kind:           "blocked_task",
					Severity:       "high",
					Title:          "Blocked task: " + nonEmptyOr(task.Title, task.ID),
					Detail:         fmt.Sprintf("Task %s is blocked and cannot silently merge into capsule completion.", task.ID),
					TargetNodeID:   taskNodeID,
					ProvenanceKind: ProvenanceRecordedGovernance,
					SourceAnchors:  taskAnchors,
					EvidenceRefs:   []string{task.ID},
					Freshness:      freshness,
					Stale:          taskStale,
				})
			}
			if isRegressionTask {
				addRisk(cap, EvolutionMapRisk{
					ID:             "risk:regression_task:" + task.ID,
					CapsuleID:      c.ID,
					Kind:           "regression",
					Severity:       "high",
					Title:          "Regression surfaced: " + nonEmptyOr(task.Title, task.ID),
					Detail:         fmt.Sprintf("Task %s carries explicit regression signal and remains independently visible.", task.ID),
					TargetNodeID:   taskNodeID,
					ProvenanceKind: ProvenanceRecordedGovernance,
					SourceAnchors:  taskAnchors,
					EvidenceRefs:   []string{task.ID},
					Freshness:      freshness,
					Stale:          taskStale,
				})
			}
			if task.LeaseState == "stale" {
				addRisk(cap, EvolutionMapRisk{
					ID:             "risk:stale_lease:" + task.ID,
					CapsuleID:      c.ID,
					Kind:           "stale_evidence",
					Severity:       "medium",
					Title:          "Stale lease on " + nonEmptyOr(task.Title, task.ID),
					Detail:         fmt.Sprintf("Task %s lease expired or became stale (lease_expires_at=%q).", task.ID, task.LeaseExpiresAt),
					TargetNodeID:   taskNodeID,
					ProvenanceKind: ProvenanceRecordedGovernance,
					SourceAnchors:  taskAnchors,
					EvidenceRefs:   []string{task.ID},
					Freshness:      "stale",
					Stale:          true,
				})
			}
		}

		for _, wid := range c.WorkspaceIDs {
			ws, ok := workspacesByID[wid]
			if !ok {
				continue
			}
			wsNodeID := "own:workspace:" + ws.ID
			wsAnchors := []string{"snapshot:workspace:" + ws.ID}
			if ws.Branch != "" {
				wsAnchors = append(wsAnchors, "git:branch:"+ws.Branch)
			}
			wsStale := cap.Stale || ws.CustodyState == "stale_lease" || ws.Status == "retired"
			addNode(EvolutionMapNode{
				ID:             wsNodeID,
				CapsuleID:      c.ID,
				Kind:           "workspace",
				RelationKind:   RelationOwnership,
				Label:          nonEmptyOr(ws.Branch, ws.ID),
				Subtitle:       fmt.Sprintf("workspace · %s", nonEmptyOr(ws.Status, "observed")),
				Status:         ws.Status,
				ProvenanceKind: ProvenanceRecordedGovernance,
				SourceAnchors:  wsAnchors,
				EvidenceRefs:   []string{ws.ID},
				Freshness:      freshness,
				Stale:          wsStale,
			})
			cap.NodeIDs = append(cap.NodeIDs, wsNodeID)
			if ws.TaskID != "" {
				addEdge(EvolutionMapEdge{
					FromID:         wsNodeID,
					ToID:           "beh:task:" + ws.TaskID,
					CapsuleID:      c.ID,
					RelationKind:   RelationOwnership,
					Label:          "executes_in",
					ProvenanceKind: ProvenanceRecordedGovernance,
					SourceAnchors:  append(wsAnchors, "snapshot:task:"+ws.TaskID),
					EvidenceRefs:   []string{ws.ID, ws.TaskID},
					Freshness:      freshness,
					Stale:          wsStale,
				}, false)
			}
		}

		for _, eid := range c.EventIDs {
			ev, ok := eventsByID[eid]
			if !ok {
				continue
			}
			files := extractEventSourceFiles(ev)
			for _, fpath := range files {
				cap.Files = append(cap.Files, fpath)
				if isSpecPath(fpath) {
					cap.SpecRefs = append(cap.SpecRefs, fpath)
				}
				fileNodeID := "arch:file:" + fpath
				fileAnchors := []string{"git:file:" + fpath, "snapshot:event:" + ev.EventID}
				addNode(EvolutionMapNode{
					ID:             fileNodeID,
					CapsuleID:      c.ID,
					Kind:           "file",
					RelationKind:   RelationArchitecture,
					Label:          fpath,
					Subtitle:       "source file touched in capsule",
					Status:         "modified",
					ProvenanceKind: ProvenanceDirectSource,
					SourceAnchors:  fileAnchors,
					EvidenceRefs:   []string{ev.EventID},
					Freshness:      freshness,
					Stale:          cap.Stale,
				})
				cap.NodeIDs = append(cap.NodeIDs, fileNodeID)
				if ev.TaskID != "" {
					addEdge(EvolutionMapEdge{
						FromID:         "beh:task:" + ev.TaskID,
						ToID:           fileNodeID,
						CapsuleID:      c.ID,
						RelationKind:   RelationArchitecture,
						Label:          "touches_file",
						ProvenanceKind: ProvenanceDirectSource,
						SourceAnchors:  fileAnchors,
						EvidenceRefs:   []string{ev.EventID, ev.TaskID},
						Freshness:      freshness,
						Stale:          cap.Stale,
					}, false)
				}
			}

			if isRegressionEvent(ev) {
				evNodeID := "beh:event:" + ev.EventID
				evAnchors := []string{"snapshot:event:" + ev.EventID}
				addNode(EvolutionMapNode{
					ID:             evNodeID,
					CapsuleID:      c.ID,
					Kind:           "event",
					RelationKind:   RelationBehavior,
					Label:          nonEmptyOr(ev.Summary, ev.Kind),
					Subtitle:       fmt.Sprintf("regression event · seq %d", ev.Seq),
					Status:         "regression",
					ProvenanceKind: ProvenanceObservedReceipt,
					SourceAnchors:  evAnchors,
					EvidenceRefs:   []string{ev.EventID},
					Freshness:      freshness,
					Stale:          cap.Stale,
					IsRegression:   true,
				})
				cap.NodeIDs = append(cap.NodeIDs, evNodeID)
				if ev.TaskID != "" {
					addEdge(EvolutionMapEdge{
						FromID:         "beh:task:" + ev.TaskID,
						ToID:           evNodeID,
						CapsuleID:      c.ID,
						RelationKind:   RelationBehavior,
						Label:          "surfaced_regression",
						ProvenanceKind: ProvenanceObservedReceipt,
						SourceAnchors:  append(evAnchors, "snapshot:task:"+ev.TaskID),
						EvidenceRefs:   []string{ev.EventID},
						Freshness:      freshness,
						Stale:          cap.Stale,
					}, false)
				}
				addRisk(cap, EvolutionMapRisk{
					ID:             "risk:regression_event:" + ev.EventID,
					CapsuleID:      c.ID,
					Kind:           "regression",
					Severity:       "high",
					Title:          "Regression: " + nonEmptyOr(ev.Summary, ev.Kind),
					Detail:         fmt.Sprintf("Recorded event %s (%s) surfaced a regression within capsule %s.", ev.EventID, ev.Kind, c.Title),
					TargetNodeID:   evNodeID,
					ProvenanceKind: ProvenanceObservedReceipt,
					SourceAnchors:  evAnchors,
					EvidenceRefs:   []string{ev.EventID},
					Freshness:      freshness,
					Stale:          cap.Stale,
				})
			}
		}

		for _, pid := range c.ProofIDs {
			proof, ok := proofsByID[pid]
			if !ok {
				continue
			}
			proofNodeID := "ev:proof:" + proof.ID
			proofAnchors := []string{"snapshot:proof:" + proof.ID}
			if proof.ReceiptID != "" {
				proofAnchors = append(proofAnchors, "receipt:"+proof.ReceiptID)
				cap.ReceiptRefs = append(cap.ReceiptRefs, proof.ReceiptID)
			} else {
				cap.ReceiptRefs = append(cap.ReceiptRefs, proof.ID)
			}
			if proof.CandidateSHA != "" {
				proofAnchors = append(proofAnchors, "git:commit:"+proof.CandidateSHA)
			}
			proofStale := cap.Stale || isStaleProof(proof, observedHead)
			proofFailed := strings.EqualFold(proof.Status, "failed") || strings.EqualFold(proof.Applicability, "failed")
			proofUnc := classifyProofUncertainty(proof, observedHead, proofStale)

			addNode(EvolutionMapNode{
				ID:             proofNodeID,
				CapsuleID:      c.ID,
				Kind:           "proof",
				RelationKind:   RelationEvidence,
				Label:          nonEmptyOr(proof.Summary, proof.ID),
				Subtitle:       fmt.Sprintf("%s · %s", nonEmptyOr(proof.Status, "unknown"), nonEmptyOr(proof.Applicability, proof.Kind)),
				Status:         proof.Status,
				ProvenanceKind: ProvenanceObservedReceipt,
				SourceAnchors:  proofAnchors,
				EvidenceRefs:   []string{proof.ID},
				ReceiptRefs:    sortedNonEmpty([]string{proof.ReceiptID, proof.ID}),
				Uncertainty:    proofUnc,
				Freshness:      proofFreshness(freshness, proofStale),
				Stale:          proofStale,
				IsRegression:   proofFailed,
				Metadata: map[string]any{
					"proof_id":                proof.ID,
					"kind":                    proof.Kind,
					"candidate_sha":           proof.CandidateSHA,
					"applicability":           proof.Applicability,
					"candidate_applicability": proof.CandidateApplicability,
					"receipt_id":              proof.ReceiptID,
				},
			})
			cap.NodeIDs = append(cap.NodeIDs, proofNodeID)

			targetNodeID := ""
			if _, ok := tasksByID[proof.TargetRef]; ok {
				targetNodeID = "beh:task:" + proof.TargetRef
			} else if proof.TargetRef == c.IntentAnchor && c.IntentAnchor != "" {
				targetNodeID = "req:intent:" + c.IntentAnchor
			} else if len(c.TaskIDs) > 0 {
				targetNodeID = "beh:task:" + c.TaskIDs[0]
			}
			if targetNodeID != "" {
				addEdge(EvolutionMapEdge{
					FromID:         proofNodeID,
					ToID:           targetNodeID,
					CapsuleID:      c.ID,
					RelationKind:   RelationEvidence,
					Label:          nonEmptyOr(proof.Status, "evidences"),
					ProvenanceKind: ProvenanceObservedReceipt,
					SourceAnchors:  proofAnchors,
					EvidenceRefs:   []string{proof.ID},
					Uncertainty:    proofUnc,
					Freshness:      proofFreshness(freshness, proofStale),
					Stale:          proofStale,
				}, false)
			}

			if proofFailed {
				addRisk(cap, EvolutionMapRisk{
					ID:             "risk:failed_proof:" + proof.ID,
					CapsuleID:      c.ID,
					Kind:           "failed_proof",
					Severity:       "high",
					Title:          "Failed proof: " + nonEmptyOr(proof.Summary, proof.ID),
					Detail:         fmt.Sprintf("Proof %s failed on target %s.", proof.ID, nonEmptyOr(proof.TargetRef, c.ID)),
					TargetNodeID:   proofNodeID,
					ProvenanceKind: ProvenanceObservedReceipt,
					SourceAnchors:  proofAnchors,
					EvidenceRefs:   []string{proof.ID},
					Freshness:      proofFreshness(freshness, proofStale),
					Stale:          proofStale,
				})
			}
			if proofStale {
				addRisk(cap, EvolutionMapRisk{
					ID:             "risk:stale_proof:" + proof.ID,
					CapsuleID:      c.ID,
					Kind:           "stale_evidence",
					Severity:       "medium",
					Title:          "Stale evidence: " + nonEmptyOr(proof.Summary, proof.ID),
					Detail:         fmt.Sprintf("Proof %s (%s) does not match current live head %s.", proof.ID, nonEmptyOr(proof.Applicability, proof.Status), evolutionMapShortSHA(observedHead)),
					TargetNodeID:   proofNodeID,
					ProvenanceKind: ProvenanceObservedReceipt,
					SourceAnchors:  proofAnchors,
					EvidenceRefs:   []string{proof.ID},
					Freshness:      "stale",
					Stale:          true,
				})
			}
		}
	}

	for _, t := range s.Tasks {
		for _, depID := range t.DependsOn {
			depID = strings.TrimSpace(depID)
			if depID == "" || depID == t.ID {
				continue
			}
			if _, ok := tasksByID[depID]; !ok {
				continue
			}
			capID := taskToCapsule[t.ID]
			addEdge(EvolutionMapEdge{
				FromID:         "beh:task:" + t.ID,
				ToID:           "beh:task:" + depID,
				CapsuleID:      capID,
				RelationKind:   RelationDependency,
				Label:          "depends_on",
				ProvenanceKind: ProvenanceRecordedGovernance,
				SourceAnchors:  []string{"snapshot:task:" + t.ID, "snapshot:task:" + depID},
				EvidenceRefs:   []string{t.ID, depID},
				Freshness:      freshness,
				Stale:          snapshotStale,
			}, false)
		}
	}

	for _, rel := range s.Relations {
		fromNode := resolveSnapshotRelationNodeID(rel.FromID, tasksByID, knowledgeByID)
		toNode := resolveSnapshotRelationNodeID(rel.ToID, tasksByID, knowledgeByID)
		if fromNode == "" || toNode == "" || fromNode == toNode {
			continue
		}
		if _, hasFrom := nodeIndex[fromNode]; !hasFrom {
			continue
		}
		if _, hasTo := nodeIndex[toNode]; !hasTo {
			continue
		}
		relKind := mapSnapshotRelationKind(rel.Kind)
		capID := taskToCapsule[rel.FromID]
		if capID == "" {
			capID = taskToCapsule[rel.ToID]
		}
		addEdge(EvolutionMapEdge{
			ID:             "edge:rel:" + nonEmptyOr(rel.ID, deterministicMapID("rel", fromNode, rel.Kind, toNode)),
			FromID:         fromNode,
			ToID:           toNode,
			CapsuleID:      capID,
			RelationKind:   relKind,
			Label:          nonEmptyOr(rel.Kind, "related_to"),
			ProvenanceKind: ProvenanceRecordedGovernance,
			SourceAnchors:  []string{"snapshot:relation:" + nonEmptyOr(rel.ID, rel.FromID+"->"+rel.ToID)},
			EvidenceRefs:   []string{rel.FromID, rel.ToID},
			Freshness:      freshness,
			Stale:          snapshotStale,
		}, false)
	}

	for _, k := range s.Knowledge {
		if k.Kind != "obligation" || !isOpenObligationStatus(k.Status) {
			continue
		}
		oblNodeID := "req:obligation:" + k.ID
		if _, exists := nodeIndex[oblNodeID]; exists {
			continue
		}
		oblAnchors := []string{"snapshot:obligation:" + k.ID}
		if k.Provenance != "" {
			oblAnchors = append(oblAnchors, "snapshot:provenance:"+k.Provenance)
		}
		addNode(EvolutionMapNode{
			ID:               oblNodeID,
			Kind:             "obligation",
			RelationKind:     RelationRequirement,
			Label:            nonEmptyOr(k.Title, k.ID),
			Subtitle:         "unlinked open obligation · " + nonEmptyOr(k.Status, "open"),
			Status:           nonEmptyOr(k.Status, "open"),
			ProvenanceKind:   ProvenanceRecordedGovernance,
			SourceAnchors:    oblAnchors,
			EvidenceRefs:     []string{k.ID},
			Uncertainty:      EvolutionMapUncertainty{Status: UncertaintyUncertain, Reasons: []string{"open obligation not bound to any active capsule"}},
			Freshness:        freshness,
			Stale:            snapshotStale,
			IsOpenObligation: true,
		})
		addRisk(nil, EvolutionMapRisk{
			ID:             "risk:open_obligation:" + k.ID,
			Kind:           "open_obligation",
			Severity:       "high",
			Title:          "Unlinked open obligation: " + nonEmptyOr(k.Title, k.ID),
			Detail:         fmt.Sprintf("Obligation %s (%s) is open outside capsule grouping and remains explicitly surfaced.", k.ID, nonEmptyOr(k.Status, "open")),
			TargetNodeID:   oblNodeID,
			ProvenanceKind: ProvenanceRecordedGovernance,
			SourceAnchors:  oblAnchors,
			EvidenceRefs:   []string{k.ID},
			Freshness:      freshness,
			Stale:          snapshotStale,
		})
	}

	for _, pid := range s.Capsules.UnclassifiedProofs {
		proof, ok := proofsByID[pid]
		if !ok {
			continue
		}
		proofFailed := strings.EqualFold(proof.Status, "failed") || strings.EqualFold(proof.Applicability, "failed")
		proofStale := snapshotStale || isStaleProof(proof, observedHead)
		if !proofFailed && !proofStale {
			continue
		}
		proofNodeID := "ev:proof:" + proof.ID
		proofAnchors := []string{"snapshot:proof:" + proof.ID}
		if proof.ReceiptID != "" {
			proofAnchors = append(proofAnchors, "receipt:"+proof.ReceiptID)
		}
		addNode(EvolutionMapNode{
			ID:             proofNodeID,
			Kind:           "proof",
			RelationKind:   RelationEvidence,
			Label:          nonEmptyOr(proof.Summary, proof.ID),
			Subtitle:       "unclassified proof · " + nonEmptyOr(proof.Status, "unknown"),
			Status:         proof.Status,
			ProvenanceKind: ProvenanceObservedReceipt,
			SourceAnchors:  proofAnchors,
			EvidenceRefs:   []string{proof.ID},
			ReceiptRefs:    sortedNonEmpty([]string{proof.ReceiptID, proof.ID}),
			Uncertainty:    classifyProofUncertainty(proof, observedHead, proofStale),
			Freshness:      proofFreshness(freshness, proofStale),
			Stale:          proofStale,
			IsRegression:   proofFailed,
		})
		if proofFailed {
			addRisk(nil, EvolutionMapRisk{
				ID:             "risk:failed_proof:" + proof.ID,
				Kind:           "failed_proof",
				Severity:       "high",
				Title:          "Unclassified failed proof: " + nonEmptyOr(proof.Summary, proof.ID),
				Detail:         fmt.Sprintf("Unclassified proof %s failed and remains surfaced outside capsule grouping.", proof.ID),
				TargetNodeID:   proofNodeID,
				ProvenanceKind: ProvenanceObservedReceipt,
				SourceAnchors:  proofAnchors,
				EvidenceRefs:   []string{proof.ID},
				Freshness:      proofFreshness(freshness, proofStale),
				Stale:          proofStale,
			})
		} else if proofStale {
			addRisk(nil, EvolutionMapRisk{
				ID:             "risk:stale_proof:" + proof.ID,
				Kind:           "stale_evidence",
				Severity:       "medium",
				Title:          "Unclassified stale proof: " + nonEmptyOr(proof.Summary, proof.ID),
				Detail:         fmt.Sprintf("Unclassified proof %s is stale relative to observed head %s.", proof.ID, evolutionMapShortSHA(observedHead)),
				TargetNodeID:   proofNodeID,
				ProvenanceKind: ProvenanceObservedReceipt,
				SourceAnchors:  proofAnchors,
				EvidenceRefs:   []string{proof.ID},
				Freshness:      "stale",
				Stale:          true,
			})
		}
	}

	FinalizeEvolutionMap(m)
	s.EvolutionMap = m
	return m
}

func FinalizeEvolutionMap(m *EvolutionMapProjection) {
	if m == nil {
		return
	}
	m.ReadOnly = true
	if m.SchemaVersion == "" {
		m.SchemaVersion = EvolutionMapSchema
	}
	if m.Capsules == nil {
		m.Capsules = []EvolutionMapCapsule{}
	}
	if m.Nodes == nil {
		m.Nodes = []EvolutionMapNode{}
	}
	if m.Edges == nil {
		m.Edges = []EvolutionMapEdge{}
	}
	if m.VisibleRisks == nil {
		m.VisibleRisks = []EvolutionMapRisk{}
	}
	if m.UncertaintyDisclosures == nil {
		m.UncertaintyDisclosures = []EvolutionMapUncertaintyDisclosure{}
	}
	if m.RejectedRelations == nil {
		m.RejectedRelations = []EvolutionMapRejectedRelation{}
	}

	nodeByID := make(map[string]EvolutionMapNode, len(m.Nodes))
	for _, n := range m.Nodes {
		nodeByID[n.ID] = n
	}

	for i := range m.Capsules {
		cap := &m.Capsules[i]
		cap.SourceAnchors = sortedNonEmpty(cap.SourceAnchors)
		cap.EvidenceRefs = sortedNonEmpty(cap.EvidenceRefs)
		cap.NodeIDs = sortedNonEmpty(cap.NodeIDs)
		cap.Files = sortedNonEmpty(cap.Files)
		cap.Components = sortedNonEmpty(cap.Components)
		cap.TaskIDs = sortedNonEmpty(cap.TaskIDs)
		cap.SpecRefs = sortedNonEmpty(cap.SpecRefs)
		cap.ReceiptRefs = sortedNonEmpty(cap.ReceiptRefs)
		sortRisks(cap.Regressions)
		sortRisks(cap.OpenObligations)
		sortRisks(cap.StaleEvidence)
		cap.RegressionCount = len(cap.Regressions)
		cap.OpenObligationCount = len(cap.OpenObligations)
		cap.StaleEvidenceCount = len(cap.StaleEvidence)

		uncCount := 0
		for _, nid := range cap.NodeIDs {
			if n, ok := nodeByID[nid]; ok {
				if n.Uncertainty.Status != UncertaintyGrounded || n.Stale {
					uncCount++
				}
			}
		}
		cap.UncertainCount = uncCount
	}

	slices.SortFunc(m.Capsules, func(a, b EvolutionMapCapsule) int {
		aRisk := a.RegressionCount*10 + a.OpenObligationCount*5 + a.StaleEvidenceCount
		bRisk := b.RegressionCount*10 + b.OpenObligationCount*5 + b.StaleEvidenceCount
		if aRisk != bRisk {
			return bRisk - aRisk
		}
		return strings.Compare(a.ID, b.ID)
	})

	slices.SortFunc(m.Nodes, func(a, b EvolutionMapNode) int {
		if a.CapsuleID != b.CapsuleID {
			return strings.Compare(a.CapsuleID, b.CapsuleID)
		}
		if a.RelationKind != b.RelationKind {
			return strings.Compare(a.RelationKind, b.RelationKind)
		}
		return strings.Compare(a.ID, b.ID)
	})

	slices.SortFunc(m.Edges, func(a, b EvolutionMapEdge) int {
		if a.RelationKind != b.RelationKind {
			return strings.Compare(a.RelationKind, b.RelationKind)
		}
		if a.FromID != b.FromID {
			return strings.Compare(a.FromID, b.FromID)
		}
		if a.ToID != b.ToID {
			return strings.Compare(a.ToID, b.ToID)
		}
		return strings.Compare(a.ID, b.ID)
	})

	sortRisks(m.VisibleRisks)
	slices.SortFunc(m.UncertaintyDisclosures, func(a, b EvolutionMapUncertaintyDisclosure) int {
		return strings.Compare(a.ID, b.ID)
	})
	slices.SortFunc(m.RejectedRelations, func(a, b EvolutionMapRejectedRelation) int {
		return strings.Compare(a.ID, b.ID)
	})

	computeEvolutionMapLayout(m)
	computeEvolutionMapSummaryAndText(m)
}

func FilterEvolutionMap(src *EvolutionMapProjection, filter EvolutionMapFilter) (*EvolutionMapProjection, bool, bool) {
	if src == nil {
		return nil, false, false
	}
	capsuleID := strings.TrimSpace(filter.CapsuleID)
	focusID := strings.TrimSpace(filter.FocusID)
	relSet := map[string]bool{}
	cleanRels := make([]string, 0, len(filter.RelationKinds))
	for _, rk := range filter.RelationKinds {
		rk = strings.TrimSpace(strings.ToLower(rk))
		if IsValidEvolutionMapRelationKind(rk) && !relSet[rk] {
			relSet[rk] = true
			cleanRels = append(cleanRels, rk)
		}
	}
	slices.Sort(cleanRels)

	capsuleFound := true
	if capsuleID != "" {
		capsuleFound = slices.ContainsFunc(src.Capsules, func(c EvolutionMapCapsule) bool { return c.ID == capsuleID })
		if !capsuleFound {
			return nil, false, true
		}
	}

	if focusID != "" {
		isNode := slices.ContainsFunc(src.Nodes, func(n EvolutionMapNode) bool { return n.ID == focusID })
		isCap := slices.ContainsFunc(src.Capsules, func(c EvolutionMapCapsule) bool { return c.ID == focusID })
		if !isNode && !isCap {
			return nil, true, false
		}
	}

	applied := capsuleID != "" || focusID != "" || len(cleanRels) > 0
	if !applied {
		cp := cloneEvolutionMap(src)
		cp.Filter = &EvolutionMapFilterState{Applied: false}
		return cp, true, true
	}

	out := cloneEvolutionMap(src)
	out.Filter = &EvolutionMapFilterState{
		CapsuleID:     capsuleID,
		RelationKinds: cleanRels,
		FocusID:       focusID,
		Applied:       true,
	}

	allowedCaps := map[string]bool{}
	if capsuleID != "" {
		allowedCaps[capsuleID] = true
	} else {
		for _, c := range src.Capsules {
			allowedCaps[c.ID] = true
		}
	}

	focusKeepNodes := map[string]bool{}
	if focusID != "" {
		if slices.ContainsFunc(src.Capsules, func(c EvolutionMapCapsule) bool { return c.ID == focusID }) {
			allowedCaps = map[string]bool{focusID: true}
			for _, n := range src.Nodes {
				if n.CapsuleID == focusID {
					focusKeepNodes[n.ID] = true
				}
			}
		} else {
			focusKeepNodes[focusID] = true
			for _, e := range src.Edges {
				if e.FromID == focusID {
					focusKeepNodes[e.ToID] = true
				}
				if e.ToID == focusID {
					focusKeepNodes[e.FromID] = true
				}
			}
			for _, n := range src.Nodes {
				if focusKeepNodes[n.ID] && n.CapsuleID != "" {
					allowedCaps[n.CapsuleID] = true
				}
			}
		}
	}

	filteredCaps := make([]EvolutionMapCapsule, 0, len(src.Capsules))
	for _, c := range src.Capsules {
		if allowedCaps[c.ID] {
			filteredCaps = append(filteredCaps, c)
		}
	}

	keptNodeIDs := map[string]bool{}
	filteredNodes := make([]EvolutionMapNode, 0, len(src.Nodes))
	for _, n := range src.Nodes {
		if capsuleID != "" && n.CapsuleID != capsuleID {
			continue
		}
		if focusID != "" && !focusKeepNodes[n.ID] {
			continue
		}
		if len(relSet) > 0 && !relSet[n.RelationKind] && !n.IsRegression && !n.IsOpenObligation {
			continue
		}
		keptNodeIDs[n.ID] = true
		filteredNodes = append(filteredNodes, n)
	}

	filteredEdges := make([]EvolutionMapEdge, 0, len(src.Edges))
	for _, e := range src.Edges {
		if !keptNodeIDs[e.FromID] || !keptNodeIDs[e.ToID] {
			continue
		}
		if len(relSet) > 0 && !relSet[e.RelationKind] {
			continue
		}
		filteredEdges = append(filteredEdges, e)
	}

	filteredRisks := make([]EvolutionMapRisk, 0, len(src.VisibleRisks))
	for _, r := range src.VisibleRisks {
		if capsuleID != "" && r.CapsuleID != capsuleID {
			continue
		}
		if focusID != "" && r.CapsuleID != "" && !allowedCaps[r.CapsuleID] && !keptNodeIDs[r.TargetNodeID] {
			continue
		}
		filteredRisks = append(filteredRisks, r)
	}

	out.Capsules = filteredCaps
	out.Nodes = filteredNodes
	out.Edges = filteredEdges
	out.VisibleRisks = filteredRisks
	FinalizeEvolutionMap(out)
	out.Layout.HiddenNodeCount = max(0, len(src.Nodes)-len(out.Nodes))
	out.Layout.HiddenEdgeCount = max(0, len(src.Edges)-len(out.Edges))
	out.Layout.Truncated = out.Layout.HiddenNodeCount > 0 || out.Layout.HiddenEdgeCount > 0
	return out, true, true
}

func computeEvolutionMapLayout(m *EvolutionMapProjection) {
	const (
		marginX      = 36.0
		marginY      = 36.0
		capsuleGapY  = 40.0
		nodeW        = 190.0
		nodeH        = 54.0
		laneGapX     = 220.0
		nodeGapY     = 70.0
		capHeaderH   = 64.0
		capPadX      = 24.0
		capPadBottom = 26.0
	)

	laneOrder := map[string]int{
		RelationRequirement:  0,
		RelationArchitecture: 1,
		RelationBehavior:     2,
		RelationDependency:   2,
		RelationOwnership:    3,
		RelationEvidence:     4,
	}

	nodesByCap := map[string][]int{}
	orphanNodes := []int{}
	for i, n := range m.Nodes {
		if n.CapsuleID != "" {
			nodesByCap[n.CapsuleID] = append(nodesByCap[n.CapsuleID], i)
		} else {
			orphanNodes = append(orphanNodes, i)
		}
	}

	curY := marginY
	maxWidth := 960.0

	for i := range m.Capsules {
		cap := &m.Capsules[i]
		idxs := nodesByCap[cap.ID]
		laneBuckets := make([][]int, 5)
		for _, idx := range idxs {
			lane := laneOrder[m.Nodes[idx].RelationKind]
			laneBuckets[lane] = append(laneBuckets[lane], idx)
		}

		maxRows := 1
		activeLanes := 0
		for l := range laneBuckets {
			if len(laneBuckets[l]) > maxRows {
				maxRows = len(laneBuckets[l])
			}
			if len(laneBuckets[l]) > 0 {
				activeLanes++
			}
		}
		if activeLanes < 3 {
			activeLanes = 3
		}

		capW := math.Max(740.0, capPadX*2+float64(len(laneBuckets))*laneGapX-20.0)
		capH := capHeaderH + float64(maxRows)*nodeGapY + capPadBottom
		cap.X = marginX
		cap.Y = curY
		cap.Width = capW
		cap.Height = capH

		for l, bucket := range laneBuckets {
			for row, idx := range bucket {
				m.Nodes[idx].X = cap.X + capPadX + float64(l)*laneGapX
				m.Nodes[idx].Y = cap.Y + capHeaderH + float64(row)*nodeGapY
				m.Nodes[idx].Width = nodeW
				m.Nodes[idx].Height = nodeH
			}
		}

		if cap.X+cap.Width+marginX > maxWidth {
			maxWidth = cap.X + cap.Width + marginX
		}
		curY += capH + capsuleGapY
	}

	if len(orphanNodes) > 0 {
		for k, idx := range orphanNodes {
			col := k % 4
			row := k / 4
			m.Nodes[idx].X = marginX + float64(col)*laneGapX
			m.Nodes[idx].Y = curY + float64(row)*nodeGapY
			m.Nodes[idx].Width = nodeW
			m.Nodes[idx].Height = nodeH
		}
		rows := (len(orphanNodes) + 3) / 4
		curY += float64(rows)*nodeGapY + marginY
	}

	if curY < 380.0 {
		curY = 380.0
	}

	m.Layout = EvolutionMapLayout{
		Version:         EvolutionMapLayoutVersion,
		Width:           maxWidth,
		Height:          curY,
		Deterministic:   true,
		NodeCount:       len(m.Nodes),
		EdgeCount:       len(m.Edges),
		HiddenNodeCount: m.Layout.HiddenNodeCount,
		HiddenEdgeCount: m.Layout.HiddenEdgeCount,
		Truncated:       m.Layout.Truncated,
	}
}

func computeEvolutionMapSummaryAndText(m *EvolutionMapProjection) {
	edgesByKind := map[string]int{
		RelationArchitecture: 0,
		RelationBehavior:     0,
		RelationDependency:   0,
		RelationOwnership:    0,
		RelationRequirement:  0,
		RelationEvidence:     0,
	}
	assertedEdges := 0
	unverifiedEdges := 0
	for _, e := range m.Edges {
		edgesByKind[e.RelationKind]++
		if e.AssertedAsFact {
			assertedEdges++
		} else {
			unverifiedEdges++
		}
	}

	uncertainNodes := 0
	for _, n := range m.Nodes {
		if n.Uncertainty.Status != UncertaintyGrounded || n.Stale {
			uncertainNodes++
		}
	}

	regCount := 0
	openOblCount := 0
	staleEvCount := 0
	for _, r := range m.VisibleRisks {
		switch r.Kind {
		case "regression", "failed_proof", "blocked_task":
			regCount++
		case "open_obligation":
			openOblCount++
		case "stale_evidence":
			staleEvCount++
		}
	}

	m.Summary = EvolutionMapSummary{
		CapsuleCount:          len(m.Capsules),
		NodeCount:             len(m.Nodes),
		EdgeCount:             len(m.Edges),
		AssertedFactEdges:     assertedEdges,
		UnverifiedClaimEdges:  unverifiedEdges,
		RejectedRelationCount: len(m.RejectedRelations),
		RegressionCount:       regCount,
		OpenObligationCount:   openOblCount,
		StaleEvidenceCount:    staleEvCount,
		UncertainNodeCount:    uncertainNodes,
		EdgesByRelationKind:   edgesByKind,
	}

	capsuleLines := make([]string, 0, len(m.Capsules))
	for _, c := range m.Capsules {
		parts := []string{
			fmt.Sprintf("Capsule %s (%s): state=%s", c.Title, c.ID, c.State),
			fmt.Sprintf("%d tasks", len(c.TaskIDs)),
			fmt.Sprintf("%d files", len(c.Files)),
			fmt.Sprintf("%d components", len(c.Components)),
		}
		if c.RegressionCount > 0 {
			parts = append(parts, fmt.Sprintf("%d regressions visible", c.RegressionCount))
		}
		if c.OpenObligationCount > 0 {
			parts = append(parts, fmt.Sprintf("%d open obligations", c.OpenObligationCount))
		}
		if c.StaleEvidenceCount > 0 {
			parts = append(parts, fmt.Sprintf("%d stale evidence", c.StaleEvidenceCount))
		}
		if c.Stale {
			parts = append(parts, "STALE")
		}
		capsuleLines = append(capsuleLines, strings.Join(parts, "; "))
	}

	riskLines := make([]string, 0, len(m.VisibleRisks))
	for _, r := range m.VisibleRisks {
		staleTag := ""
		if r.Stale {
			staleTag = " [stale]"
		}
		riskLines = append(riskLines, fmt.Sprintf("[%s/%s]%s %s (anchors: %s)",
			r.Kind, r.Severity, staleTag, r.Title, strings.Join(r.SourceAnchors, ", ")))
	}

	nodeLabels := make(map[string]string, len(m.Nodes))
	for _, n := range m.Nodes {
		nodeLabels[n.ID] = n.Label
	}
	edgeLines := make([]string, 0, len(m.Edges))
	for _, e := range m.Edges {
		fromLabel := nonEmptyOr(nodeLabels[e.FromID], e.FromID)
		toLabel := nonEmptyOr(nodeLabels[e.ToID], e.ToID)
		factLabel := e.ProvenanceKind
		if !e.AssertedAsFact {
			factLabel = "unverified_claim (not asserted as fact)"
		}
		edgeLines = append(edgeLines, fmt.Sprintf("%s --[%s:%s | %s]--> %s (anchors: %s)",
			fromLabel, e.RelationKind, e.Label, factLabel, toLabel, strings.Join(e.SourceAnchors, ", ")))
	}

	uncLines := make([]string, 0, len(m.UncertaintyDisclosures)+len(m.RejectedRelations))
	for _, u := range m.UncertaintyDisclosures {
		uncLines = append(uncLines, fmt.Sprintf("[%s] %s", u.Kind, u.Description))
	}
	for _, rej := range m.RejectedRelations {
		uncLines = append(uncLines, fmt.Sprintf("[%s] %s -> %s (%s): %s",
			rej.Disposition, rej.FromID, rej.ToID, rej.RelationKind, rej.Reason))
	}

	m.TextEquivalent = EvolutionMapTextEquivalent{
		Summary: fmt.Sprintf(
			"Evolution Map for %s: %d capsules, %d grounded nodes, %d edges (%d asserted facts, %d unverified claims), %d regressions, %d open obligations, %d stale evidence records.",
			nonEmptyOr(m.Observation.Repository, "repository"),
			m.Summary.CapsuleCount,
			m.Summary.NodeCount,
			m.Summary.EdgeCount,
			m.Summary.AssertedFactEdges,
			m.Summary.UnverifiedClaimEdges,
			m.Summary.RegressionCount,
			m.Summary.OpenObligationCount,
			m.Summary.StaleEvidenceCount,
		),
		BaselineLine:     m.Baseline.DriftSummary,
		CapsuleSummaries: capsuleLines,
		RiskLines:        riskLines,
		EdgeLines:        edgeLines,
		UncertaintyLines: uncLines,
	}
}

func buildEvolutionMapBaseline(s *Snapshot, observedHead string, stale bool) EvolutionMapBaseline {
	branches := make([]string, 0, len(s.Workspaces))
	for _, w := range s.Workspaces {
		if b := strings.TrimSpace(w.Branch); b != "" {
			branches = append(branches, b)
		}
	}
	branches = sortedNonEmpty(branches)

	b := EvolutionMapBaseline{
		Availability:      "unavailable",
		LiveHead:          observedHead,
		LiveBranch:        s.Source.Branch,
		WorkspaceBranches: branches,
	}

	if s.Source.FixtureBaseline != nil && s.Source.FixtureBaseline.Commit != "" {
		b.Ref = s.Source.FixtureBaseline.Ref
		b.Commit = s.Source.FixtureBaseline.Commit
		b.Availability = "pinned"
		b.BaselineDrift = observedHead != "" && observedHead != b.Commit
		if b.BaselineDrift {
			b.DriftSummary = fmt.Sprintf("Pinned baseline %s (%s) differs from live head %s (%d workspace branches).",
				nonEmptyOr(b.Ref, "baseline"), evolutionMapShortSHA(b.Commit), evolutionMapShortSHA(observedHead), len(branches))
		} else {
			b.DriftSummary = fmt.Sprintf("Pinned baseline %s (%s) matches observed head %s.",
				nonEmptyOr(b.Ref, "baseline"), evolutionMapShortSHA(b.Commit), evolutionMapShortSHA(observedHead))
		}
		return b
	}

	var baseSHAs []string
	for _, p := range s.Proofs {
		if sha := strings.TrimSpace(p.BaseSHA); sha != "" {
			baseSHAs = append(baseSHAs, sha)
		}
	}
	baseSHAs = sortedNonEmpty(baseSHAs)
	if len(baseSHAs) == 1 {
		b.Ref = "recorded_proof_base"
		b.Commit = baseSHAs[0]
		b.Availability = "pinned"
		b.BaselineDrift = observedHead != "" && observedHead != b.Commit
		if b.BaselineDrift {
			b.DriftSummary = fmt.Sprintf("Recorded baseline %s differs from live head %s (%d active workspace branches).",
				evolutionMapShortSHA(b.Commit), evolutionMapShortSHA(observedHead), len(branches))
		} else {
			b.DriftSummary = fmt.Sprintf("Recorded baseline %s aligns with observed head %s.",
				evolutionMapShortSHA(b.Commit), evolutionMapShortSHA(observedHead))
		}
		return b
	}

	if stale {
		b.DriftSummary = fmt.Sprintf("Pinned comparison baseline is unavailable; live head %s observation is stale.", evolutionMapShortSHA(observedHead))
	} else if observedHead != "" {
		b.DriftSummary = fmt.Sprintf("Pinned comparison baseline is unavailable; observing live head %s across %d workspace branches.", evolutionMapShortSHA(observedHead), len(branches))
	} else {
		b.DriftSummary = "Pinned comparison baseline and live head commit are unavailable in this snapshot."
	}
	return b
}

func extractEventSourceFiles(ev Event) []string {
	if len(ev.Payload) == 0 {
		return nil
	}
	var out []string
	for _, key := range []string{"file", "path", "source_file", "target_path"} {
		if v, ok := ev.Payload[key].(string); ok {
			if p := strings.TrimSpace(v); p != "" {
				out = append(out, p)
			}
		}
	}
	for _, key := range []string{"files", "paths", "changed_files", "modified_files", "source_files"} {
		switch raw := ev.Payload[key].(type) {
		case []string:
			for _, item := range raw {
				if p := strings.TrimSpace(item); p != "" {
					out = append(out, p)
				}
			}
		case []any:
			for _, item := range raw {
				if s, ok := item.(string); ok {
					if p := strings.TrimSpace(s); p != "" {
						out = append(out, p)
					}
				}
			}
		}
	}
	return sortedNonEmpty(out)
}

func isRegressionTaskOrTags(task Task) bool {
	for _, tag := range task.Tags {
		lower := strings.ToLower(strings.TrimSpace(tag))
		if lower == "regression" || lower == "bug" || lower == "broken" {
			return true
		}
	}
	return strings.Contains(strings.ToLower(task.Title), "regression")
}

func isRegressionEvent(ev Event) bool {
	kind := strings.ToLower(strings.TrimSpace(ev.Kind))
	summary := strings.ToLower(strings.TrimSpace(ev.Summary))
	return strings.Contains(kind, "regression") || strings.Contains(kind, "failure") ||
		strings.Contains(kind, "failed") || strings.Contains(summary, "regression")
}

func isOpenObligationStatus(status string) bool {
	switch strings.ToLower(strings.TrimSpace(status)) {
	case "satisfied", "verified", "closed", "resolved", "waived":
		return false
	default:
		return true
	}
}

func isStaleProof(p Proof, observedHead string) bool {
	if strings.EqualFold(p.Status, "stale") {
		return true
	}
	switch strings.ToLower(strings.TrimSpace(p.Applicability)) {
	case "historical_stale_head", "stale", "health_cache_only":
		return true
	}
	if observedHead != "" && p.CandidateSHA != "" && !strings.EqualFold(p.CandidateSHA, observedHead) {
		return true
	}
	return false
}

func classifyProofUncertainty(p Proof, observedHead string, stale bool) EvolutionMapUncertainty {
	if stale {
		return EvolutionMapUncertainty{
			Status:  UncertaintyStale,
			Reasons: []string{fmt.Sprintf("proof candidate %s does not match current head %s or is marked stale", evolutionMapShortSHA(p.CandidateSHA), evolutionMapShortSHA(observedHead))},
		}
	}
	if strings.EqualFold(p.CandidateApplicability, "unknown") || strings.EqualFold(p.Applicability, "unknown_binding") || strings.EqualFold(p.Applicability, "claim_only") {
		return EvolutionMapUncertainty{
			Status:          UncertaintyUncertain,
			Reasons:         []string{"candidate binding applicability is unknown or claim-only"},
			MissingEvidence: []string{"canonical candidate-bound verification receipt"},
		}
	}
	if strings.EqualFold(p.Status, "unverified") || strings.EqualFold(p.Status, "pending") {
		return EvolutionMapUncertainty{
			Status:          UncertaintyUncertain,
			Reasons:         []string{fmt.Sprintf("proof status is %q", p.Status)},
			MissingEvidence: []string{"completed verification check"},
		}
	}
	return EvolutionMapUncertainty{Status: UncertaintyGrounded}
}

func proofFreshness(base string, stale bool) string {
	if stale {
		return "stale"
	}
	return base
}

func resolveSnapshotRelationNodeID(id string, tasks map[string]Task, knowledge map[string]KnowledgeItem) string {
	if _, ok := tasks[id]; ok {
		return "beh:task:" + id
	}
	if k, ok := knowledge[id]; ok {
		if k.Kind == "obligation" {
			return "req:obligation:" + id
		}
		if k.Kind == "intent" || k.Kind == "commitment" {
			return "req:intent:" + id
		}
	}
	return ""
}

func mapSnapshotRelationKind(kind string) string {
	lower := strings.ToLower(strings.TrimSpace(kind))
	switch {
	case strings.Contains(lower, "own"), strings.Contains(lower, "assign"), strings.Contains(lower, "custod"):
		return RelationOwnership
	case strings.Contains(lower, "proof"), strings.Contains(lower, "verify"), strings.Contains(lower, "evid"), strings.Contains(lower, "receipt"):
		return RelationEvidence
	case strings.Contains(lower, "oblig"), strings.Contains(lower, "intent"), strings.Contains(lower, "req"), strings.Contains(lower, "spec"):
		return RelationRequirement
	case strings.Contains(lower, "arch"), strings.Contains(lower, "comp"), strings.Contains(lower, "file"), strings.Contains(lower, "module"):
		return RelationArchitecture
	case strings.Contains(lower, "behav"), strings.Contains(lower, "regress"):
		return RelationBehavior
	default:
		return RelationDependency
	}
}

func isSpecPath(p string) bool {
	lower := strings.ToLower(strings.TrimSpace(p))
	return strings.Contains(lower, "specs/") || strings.HasSuffix(lower, ".md")
}

func isLikelyFilePath(p string) bool {
	return strings.Contains(p, "/") && strings.Contains(p, ".")
}

func deterministicMapID(prefix string, parts ...string) string {
	sum := sha256.Sum256([]byte(strings.Join(parts, "\x00")))
	return fmt.Sprintf("%s:%x", prefix, sum[:8])
}

func sortedNonEmpty(items []string) []string {
	out := make([]string, 0, len(items))
	for _, s := range items {
		if trimmed := strings.TrimSpace(s); trimmed != "" {
			out = append(out, trimmed)
		}
	}
	slices.Sort(out)
	return slices.Compact(out)
}

func sortRisks(risks []EvolutionMapRisk) {
	sevRank := map[string]int{"high": 0, "medium": 1, "low": 2}
	slices.SortFunc(risks, func(a, b EvolutionMapRisk) int {
		if sevRank[a.Severity] != sevRank[b.Severity] {
			return sevRank[a.Severity] - sevRank[b.Severity]
		}
		if a.Kind != b.Kind {
			return strings.Compare(a.Kind, b.Kind)
		}
		return strings.Compare(a.ID, b.ID)
	})
}

func nonEmptyOr(val, fallback string) string {
	if s := strings.TrimSpace(val); s != "" {
		return s
	}
	return fallback
}

func evolutionMapShortSHA(sha string) string {
	s := strings.TrimSpace(sha)
	if len(s) > 12 {
		return s[:12]
	}
	if s == "" {
		return "unknown"
	}
	return s
}

func cloneEvolutionMap(src *EvolutionMapProjection) *EvolutionMapProjection {
	cp := *src
	cp.Baseline.WorkspaceBranches = slices.Clone(src.Baseline.WorkspaceBranches)
	cp.Capsules = slices.Clone(src.Capsules)
	for i := range cp.Capsules {
		cp.Capsules[i].SourceAnchors = slices.Clone(src.Capsules[i].SourceAnchors)
		cp.Capsules[i].EvidenceRefs = slices.Clone(src.Capsules[i].EvidenceRefs)
		cp.Capsules[i].NodeIDs = slices.Clone(src.Capsules[i].NodeIDs)
		cp.Capsules[i].Files = slices.Clone(src.Capsules[i].Files)
		cp.Capsules[i].Components = slices.Clone(src.Capsules[i].Components)
		cp.Capsules[i].TaskIDs = slices.Clone(src.Capsules[i].TaskIDs)
		cp.Capsules[i].SpecRefs = slices.Clone(src.Capsules[i].SpecRefs)
		cp.Capsules[i].ReceiptRefs = slices.Clone(src.Capsules[i].ReceiptRefs)
		cp.Capsules[i].Regressions = slices.Clone(src.Capsules[i].Regressions)
		cp.Capsules[i].OpenObligations = slices.Clone(src.Capsules[i].OpenObligations)
		cp.Capsules[i].StaleEvidence = slices.Clone(src.Capsules[i].StaleEvidence)
	}
	cp.Nodes = slices.Clone(src.Nodes)
	cp.Edges = slices.Clone(src.Edges)
	cp.VisibleRisks = slices.Clone(src.VisibleRisks)
	cp.UncertaintyDisclosures = slices.Clone(src.UncertaintyDisclosures)
	cp.RejectedRelations = slices.Clone(src.RejectedRelations)
	return &cp
}
