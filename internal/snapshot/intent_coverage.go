package snapshot

import (
	"fmt"
	"slices"
	"strings"
)

const IntentCoverageSchema = "darkmatter.intent_coverage.v1"

const (
	CoverageStateProven        = "proven"
	CoverageStateClaimedUnprov = "claimed_unproven"
	CoverageStateMissingImpl   = "missing_implementation"
	CoverageStateMissingProof  = "missing_proof"
	CoverageStateOverlapping   = "overlapping"
	CoverageStateContradicted  = "contradicted"
	CoverageStateOrphaned      = "orphaned"
	CoverageStateStale         = "stale"
	CoverageStateUnresolvedRef = "unresolved_reference"
)

var AllIntentCoverageStates = []string{
	CoverageStateContradicted,
	CoverageStateMissingImpl,
	CoverageStateUnresolvedRef,
	CoverageStateOrphaned,
	CoverageStateStale,
	CoverageStateClaimedUnprov,
	CoverageStateMissingProof,
	CoverageStateOverlapping,
	CoverageStateProven,
}

func IsValidIntentCoverageState(raw string) bool {
	s := strings.ToLower(strings.TrimSpace(raw))
	if s == "" || s == "all" || s == "unproven" {
		return true
	}
	return slices.Contains(AllIntentCoverageStates, s)
}

type IntentCoverageProjection struct {
	SchemaVersion    string                    `json:"schema_version"`
	ReadOnly         bool                      `json:"read_only"`
	Observation      IntentCoverageObservation `json:"observation"`
	IntentProvenance IntentProvenance          `json:"intent_provenance"`
	Summary          IntentCoverageSummary     `json:"summary"`
	Graph            IntentCoverageGraph       `json:"graph"`
	Obligations      []ObligationCoverageRow   `json:"obligations"`
	UnmappedEffects  UnmappedEffectsSummary    `json:"unmapped_effects"`
	Compression      *CompressionMetadata      `json:"compression,omitempty"`
}

type IntentCoverageObservation struct {
	Repository             string   `json:"repository"`
	CheckoutID             string   `json:"checkout_id,omitempty"`
	RepoScope              string   `json:"repo_scope,omitempty"`
	Branch                 string   `json:"branch,omitempty"`
	ObservedHead           string   `json:"observed_head,omitempty"`
	BaseSHA                string   `json:"base_sha,omitempty"`
	Watermark              string   `json:"watermark"`
	ObservedAt             string   `json:"observed_at"`
	Freshness              string   `json:"freshness"`
	Replayed               bool     `json:"replayed,omitempty"`
	SourceMode             string   `json:"source_mode,omitempty"`
	WindowBounded          bool     `json:"window_bounded"`
	IncompleteDenominators bool     `json:"incomplete_denominators"`
	Disclosures            []string `json:"disclosures"`
}

type IntentProvenance struct {
	OriginalIntent         string                `json:"original_intent,omitempty"`
	AcceptedIntent         string                `json:"accepted_intent,omitempty"`
	IntentRevision         string                `json:"intent_revision,omitempty"`
	SupersededIntents      []IntentRevisionRef   `json:"superseded_intents"`
	MaterialDecisions      []MaterialDecisionRef `json:"material_decisions"`
	ChangingConstraints    []ConstraintRef       `json:"changing_constraints"`
	OriginInferredFromTask bool                  `json:"origin_inferred_from_tasks"`
}

type IntentRevisionRef struct {
	ID           string `json:"id"`
	Title        string `json:"title"`
	Status       string `json:"status"`
	Revision     string `json:"revision,omitempty"`
	SupersededBy string `json:"superseded_by,omitempty"`
	Provenance   string `json:"provenance,omitempty"`
	UpdatedAt    string `json:"updated_at,omitempty"`
}

type MaterialDecisionRef struct {
	ID                  string   `json:"id"`
	Title               string   `json:"title"`
	Rationale           string   `json:"rationale,omitempty"`
	Status              string   `json:"status"`
	RecordedScope       string   `json:"recorded_scope,omitempty"`
	LinkedObligationIDs []string `json:"linked_obligation_ids"`
	Provenance          string   `json:"provenance,omitempty"`
	UpdatedAt           string   `json:"updated_at,omitempty"`
}

type ConstraintRef struct {
	ID         string `json:"id"`
	Title      string `json:"title"`
	Kind       string `json:"kind"`
	Status     string `json:"status"`
	Detail     string `json:"detail,omitempty"`
	Provenance string `json:"provenance,omitempty"`
	UpdatedAt  string `json:"updated_at,omitempty"`
}

type IntentCoverageSummary struct {
	TotalObligations         int      `json:"total_obligations"`
	RequiredObligations      int      `json:"required_obligations"`
	AdvisoryObligations      int      `json:"advisory_obligations"`
	ProvenObligations        int      `json:"proven_obligations"`
	UnprovenObligations      int      `json:"unproven_obligations"`
	ClaimedUnprovenCount     int      `json:"claimed_unproven_count"`
	MissingImplCount         int      `json:"missing_implementation_count"`
	MissingProofCount        int      `json:"missing_proof_count"`
	OverlappingCount         int      `json:"overlapping_count"`
	ContradictedCount        int      `json:"contradicted_count"`
	OrphanedCount            int      `json:"orphaned_count"`
	StaleCount               int      `json:"stale_count"`
	UnresolvedRefCount       int      `json:"unresolved_reference_count"`
	AuthoritativeRatio       *float64 `json:"authoritative_ratio"`
	RatioNumerator           int      `json:"ratio_numerator"`
	RatioDenominator         int      `json:"ratio_denominator"`
	DenominatorKnown         bool     `json:"denominator_known"`
	DenominatorStatus        string   `json:"denominator_status"`
	RatioBasis               string   `json:"ratio_basis"`
	UsesFileCounts           bool     `json:"uses_file_counts"`
	DuplicateReceiptsIgnored int      `json:"duplicate_receipts_ignored"`
	UnrelatedChecksIgnored   int      `json:"unrelated_checks_ignored"`
	UnsupportedCaptionsCount int      `json:"unsupported_captions_count"`
	CycleCount               int      `json:"cycle_count"`
	RootCount                int      `json:"root_count"`
}

type IntentCoverageGraph struct {
	Roots                []string              `json:"roots"`
	Nodes                []IntentCoverageNode  `json:"nodes"`
	Edges                []IntentCoverageEdge  `json:"edges"`
	Cycles               []IntentCoverageCycle `json:"cycles"`
	UnresolvedReferences []UnresolvedReference `json:"unresolved_references"`
}

type IntentCoverageNode struct {
	ID                  string   `json:"id"`
	CanonicalID         string   `json:"canonical_id"`
	Kind                string   `json:"kind"`
	Title               string   `json:"title"`
	EpistemicRole       string   `json:"epistemic_role"`
	RequirementLevel    string   `json:"requirement_level"`
	CoverageState       string   `json:"coverage_state,omitempty"`
	RecordedStatus      string   `json:"recorded_status,omitempty"`
	CandidateSHA        string   `json:"candidate_sha,omitempty"`
	MatchesObservedHead *bool    `json:"matches_observed_head,omitempty"`
	SourceRevision      string   `json:"source_revision,omitempty"`
	Provenance          string   `json:"provenance,omitempty"`
	UpdatedAt           string   `json:"updated_at,omitempty"`
	InCycle             bool     `json:"in_cycle,omitempty"`
	CycleIDs            []string `json:"cycle_ids,omitempty"`
}

type IntentCoverageEdge struct {
	ID            string `json:"id"`
	FromID        string `json:"from_id"`
	ToID          string `json:"to_id"`
	Kind          string `json:"kind"`
	RelationClass string `json:"relation_class"`
	Required      bool   `json:"required"`
	Resolved      bool   `json:"resolved"`
	InCycle       bool   `json:"in_cycle,omitempty"`
	CycleID       string `json:"cycle_id,omitempty"`
}

type IntentCoverageCycle struct {
	CycleID   string   `json:"cycle_id"`
	Domain    string   `json:"domain"`
	MemberIDs []string `json:"member_ids"`
	EdgeIDs   []string `json:"edge_ids"`
}

type UnresolvedReference struct {
	ID          string `json:"id"`
	FromID      string `json:"from_id"`
	TargetRef   string `json:"target_ref"`
	RefKind     string `json:"ref_kind"`
	Explanation string `json:"explanation"`
}

type ObligationCoverageRow struct {
	ID                       string                  `json:"id"`
	CanonicalID              string                  `json:"canonical_id"`
	Title                    string                  `json:"title"`
	Content                  string                  `json:"content,omitempty"`
	IntentRef                string                  `json:"intent_ref,omitempty"`
	RiskTier                 string                  `json:"risk_tier,omitempty"`
	RecordedStatus           string                  `json:"recorded_status"`
	UpdatedAt                string                  `json:"updated_at,omitempty"`
	OriginalIntentID         string                  `json:"original_intent_id,omitempty"`
	AcceptedIntentID         string                  `json:"accepted_intent_id,omitempty"`
	RequirementLevel         string                  `json:"requirement_level"`
	CoverageState            string                  `json:"coverage_state"`
	GapStates                []string                `json:"gap_states"`
	GapReasons               []string                `json:"gap_reasons"`
	NeverCompress            bool                    `json:"never_compress"`
	ImplementationObserved   bool                    `json:"implementation_observed"`
	ApplicableProofVerified  bool                    `json:"applicable_proof_verified"`
	StateCommitRoot          string                  `json:"state_commit_root,omitempty"`
	MatchesObservedHead      *bool                   `json:"matches_observed_head,omitempty"`
	LinkedDecisionIDs        []string                `json:"linked_decision_ids"`
	LinkedCapsuleIDs         []string                `json:"linked_capsule_ids"`
	LinkedTaskIDs            []string                `json:"linked_task_ids"`
	LinkedArtifacts          []CoverageArtifactRef   `json:"linked_artifacts"`
	RequiredChecks           []RequiredCheckCoverage `json:"required_checks"`
	Receipts                 []CoverageReceiptRef    `json:"receipts"`
	Captions                 []CoverageCaptionRef    `json:"captions"`
	OverlappingObligationIDs []string                `json:"overlapping_obligation_ids"`
	ContradictingIDs         []string                `json:"contradicting_ids"`
	DependencyIDs            []string                `json:"dependency_ids"`
	UnresolvedRefs           []string                `json:"unresolved_refs"`
	InCycle                  bool                    `json:"in_cycle,omitempty"`
	CycleIDs                 []string                `json:"cycle_ids,omitempty"`
}

type CoverageArtifactRef struct {
	ID           string `json:"id"`
	Kind         string `json:"kind"`
	Label        string `json:"label"`
	Status       string `json:"status,omitempty"`
	Branch       string `json:"branch,omitempty"`
	CandidateSHA string `json:"candidate_sha,omitempty"`
	Provenance   string `json:"provenance,omitempty"`
	Observed     bool   `json:"observed"`
}

type RequiredCheckCoverage struct {
	Name                     string   `json:"name"`
	Required                 bool     `json:"required"`
	Status                   string   `json:"status"`
	ClaimPresent             bool     `json:"claim_present"`
	ApplicablePassCount      int      `json:"applicable_pass_count"`
	ApplicableFailCount      int      `json:"applicable_fail_count"`
	DeduplicatedReceiptCount int      `json:"deduplicated_receipt_count"`
	RawReceiptCount          int      `json:"raw_receipt_count"`
	ReceiptIDs               []string `json:"receipt_ids"`
	CandidateSHA             string   `json:"candidate_sha,omitempty"`
	MatchesObservedHead      *bool    `json:"matches_observed_head,omitempty"`
	Explanation              string   `json:"explanation"`
}

type CoverageReceiptRef struct {
	ID                     string `json:"id"`
	Kind                   string `json:"kind"`
	RelationClass          string `json:"relation_class"`
	TargetRef              string `json:"target_ref"`
	Status                 string `json:"status"`
	RecordedStatus         string `json:"recorded_status,omitempty"`
	CandidateSHA           string `json:"candidate_sha,omitempty"`
	CandidateApplicability string `json:"candidate_applicability,omitempty"`
	CanonicalBound         bool   `json:"canonical_bound"`
	Applicable             bool   `json:"applicable"`
	MatchesObservedHead    *bool  `json:"matches_observed_head,omitempty"`
	Summary                string `json:"summary,omitempty"`
	AssuranceClass         string `json:"assurance_class,omitempty"`
	RecordedAt             string `json:"recorded_at,omitempty"`
	Reason                 string `json:"reason"`
}

type CoverageCaptionRef struct {
	SourceKind           string `json:"source_kind"`
	SourceID             string `json:"source_id"`
	Text                 string `json:"text"`
	ClaimsCompletion     bool   `json:"claims_completion"`
	SupportedByReceipt   bool   `json:"supported_by_receipt"`
	VerifiedClaimAllowed bool   `json:"verified_claim_allowed"`
	SupportingReceiptIDs []string `json:"supporting_receipt_ids"`
	Notice               string `json:"notice"`
}

type UnmappedEffectsSummary struct {
	UnclassifiedTaskIDs     []string `json:"unclassified_task_ids"`
	UnclassifiedArtifactIDs []string `json:"unclassified_artifact_ids"`
	UnclassifiedProofIDs    []string `json:"unclassified_proof_ids"`
	UnclassifiedEventIDs    []string `json:"unclassified_event_ids"`
}

type CompressionMetadata struct {
	Compressed                   bool     `json:"compressed"`
	MaxRows                      int      `json:"max_rows"`
	OmittedProvenCount           int      `json:"omitted_proven_count"`
	OmittedProvenIDs             []string `json:"omitted_proven_ids"`
	MissingRequirementsPreserved bool     `json:"missing_requirements_preserved"`
}

func (s *Snapshot) BuildIntentCoverage() {
	s.EnsureNonNilSlices()
	if s.Capsules == nil {
		s.BuildEvolutionCapsules()
	}

	observedHead := strings.TrimSpace(s.Source.HeadCommit)
	if observedHead == "" {
		observedHead = strings.TrimSpace(s.Source.HeadSHA)
	}
	baseSHA := ""
	if s.Source.FixtureBaseline != nil {
		baseSHA = strings.TrimSpace(s.Source.FixtureBaseline.Commit)
	}
	freshness := strings.TrimSpace(s.Source.Freshness)
	if s.Source.Replayed && strings.TrimSpace(s.Source.CapturedFreshness) != "" {
		freshness = strings.TrimSpace(s.Source.CapturedFreshness)
	}
	if freshness == "" {
		freshness = "unknown"
	}

	windowBounded := s.Window != nil && s.Window.Bounded
	if s.EventCoverage != nil && (s.EventCoverage.OlderRowsUnchecked || s.EventCoverage.HasUnresolvedHistory()) {
		windowBounded = true
	}

	var disclosures []string
	if windowBounded {
		disclosures = append(disclosures, "Observed event window is bounded; denominator completeness may omit records outside the sampled window.")
	}
	if s.Source.Replayed {
		disclosures = append(disclosures, "Historical replayed snapshot; recorded statuses do not establish current candidate proof.")
	}
	if s.Source.Freshness == "stale" || s.Source.Freshness == "degraded" {
		disclosures = append(disclosures, "Observation freshness is "+s.Source.Freshness+"; proof currency cannot be assumed.")
	}

	proj := &IntentCoverageProjection{
		SchemaVersion: IntentCoverageSchema,
		ReadOnly:      true,
		Observation: IntentCoverageObservation{
			Repository:    s.Source.Repository,
			CheckoutID:    s.Source.CheckoutID,
			RepoScope:     s.Source.Repository,
			Branch:        s.Source.Branch,
			ObservedHead:  observedHead,
			BaseSHA:       baseSHA,
			Watermark:     s.Source.Watermark,
			ObservedAt:    s.GeneratedAt,
			Freshness:     freshness,
			Replayed:      s.Source.Replayed,
			SourceMode:    s.Source.Mode,
			WindowBounded: windowBounded,
			Disclosures:   disclosures,
		},
		IntentProvenance: IntentProvenance{
			SupersededIntents:      []IntentRevisionRef{},
			MaterialDecisions:      []MaterialDecisionRef{},
			ChangingConstraints:    []ConstraintRef{},
			OriginInferredFromTask: false,
		},
		Graph: IntentCoverageGraph{
			Roots:                []string{},
			Nodes:                []IntentCoverageNode{},
			Edges:                []IntentCoverageEdge{},
			Cycles:               []IntentCoverageCycle{},
			UnresolvedReferences: []UnresolvedReference{},
		},
		Obligations: []ObligationCoverageRow{},
		UnmappedEffects: UnmappedEffectsSummary{
			UnclassifiedTaskIDs:     []string{},
			UnclassifiedArtifactIDs: []string{},
			UnclassifiedProofIDs:    []string{},
			UnclassifiedEventIDs:    []string{},
		},
	}

	tasksByID := make(map[string]*Task, len(s.Tasks))
	tasksByIntent := map[string][]*Task{}
	for i := range s.Tasks {
		t := &s.Tasks[i]
		if t.ID == "" {
			continue
		}
		tasksByID[t.ID] = t
		if anchor := strings.TrimSpace(t.IntentAnchor); anchor != "" {
			tasksByIntent[anchor] = append(tasksByIntent[anchor], t)
		}
	}

	wsByTask := map[string][]*Workspace{}
	wsByID := make(map[string]*Workspace, len(s.Workspaces))
	for i := range s.Workspaces {
		w := &s.Workspaces[i]
		if w.ID != "" {
			wsByID[w.ID] = w
		}
		if w.TaskID != "" {
			wsByTask[w.TaskID] = append(wsByTask[w.TaskID], w)
		}
	}

	eventsByTask := map[string][]*Event{}
	for i := range s.Events {
		ev := &s.Events[i]
		if ev.TaskID != "" {
			eventsByTask[ev.TaskID] = append(eventsByTask[ev.TaskID], ev)
		}
	}

	capsulesByID := map[string]*EvolutionCapsule{}
	capsulesByObligation := map[string][]*EvolutionCapsule{}
	capsulesByIntent := map[string][]*EvolutionCapsule{}
	capsulesByTask := map[string][]*EvolutionCapsule{}
	if s.Capsules != nil {
		capsulesByID = make(map[string]*EvolutionCapsule, len(s.Capsules.Items))
		for i := range s.Capsules.Items {
			capItem := &s.Capsules.Items[i]
			capsulesByID[capItem.ID] = capItem
			if capItem.IntentAnchor != "" {
				capsulesByIntent[capItem.IntentAnchor] = append(capsulesByIntent[capItem.IntentAnchor], capItem)
			}
			for _, oid := range capItem.ObligationIDs {
				capsulesByObligation[oid] = append(capsulesByObligation[oid], capItem)
			}
			for _, tid := range capItem.TaskIDs {
				capsulesByTask[tid] = append(capsulesByTask[tid], capItem)
			}
		}
	}

	knowledgeByID := make(map[string]*KnowledgeItem, len(s.Knowledge))
	obligationCounts := map[string]int{}
	var obligationItems []*KnowledgeItem
	intentsByID := map[string]*KnowledgeItem{}
	decisionsByID := map[string]*KnowledgeItem{}
	for i := range s.Knowledge {
		k := &s.Knowledge[i]
		if k.ID == "" {
			continue
		}
		knowledgeByID[k.ID] = k
		switch k.Kind {
		case "obligation":
			obligationCounts[k.ID]++
			if obligationCounts[k.ID] == 1 {
				obligationItems = append(obligationItems, k)
			}
		case "intent", "commitment":
			intentsByID[k.ID] = k
			st := strings.ToLower(strings.TrimSpace(k.Status))
			switch st {
			case "superseded", "replaced", "archived":
				proj.IntentProvenance.SupersededIntents = append(proj.IntentProvenance.SupersededIntents, IntentRevisionRef{
					ID:         k.ID,
					Title:      k.Title,
					Status:     st,
					Provenance: k.Provenance,
					UpdatedAt:  k.UpdatedAt,
				})
			case "original", "initial", "proposed":
				if proj.IntentProvenance.OriginalIntent == "" {
					proj.IntentProvenance.OriginalIntent = k.Title
				}
			default:
				if proj.IntentProvenance.AcceptedIntent == "" {
					proj.IntentProvenance.AcceptedIntent = k.Title
				}
				if proj.IntentProvenance.OriginalIntent == "" && st != "accepted" {
					proj.IntentProvenance.OriginalIntent = k.Title
				}
			}
		case "decision":
			decisionsByID[k.ID] = k
			proj.IntentProvenance.MaterialDecisions = append(proj.IntentProvenance.MaterialDecisions, MaterialDecisionRef{
				ID:                  k.ID,
				Title:               k.Title,
				Rationale:           k.Content,
				Status:              normalizeDecisionStatus(k.Status),
				RecordedScope:       k.Provenance,
				LinkedObligationIDs: []string{},
				Provenance:          k.Provenance,
				UpdatedAt:           k.UpdatedAt,
			})
		case "risk_zone":
			proj.IntentProvenance.ChangingConstraints = append(proj.IntentProvenance.ChangingConstraints, ConstraintRef{
				ID:         k.ID,
				Title:      k.Title,
				Kind:       "risk_zone",
				Status:     k.Status,
				Detail:     k.Content,
				Provenance: k.Provenance,
				UpdatedAt:  k.UpdatedAt,
			})
		}
	}

	proofsByID := make(map[string][]*Proof, len(s.Proofs))
	claimsByName := map[string][]*Proof{}
	proofsByTarget := make(map[string][]*Proof, len(s.Proofs))
	conflictingProofIDs := map[string]bool{}
	for i := range s.Proofs {
		p := &s.Proofs[i]
		if p.ID != "" {
			for _, prev := range proofsByID[p.ID] {
				if prev.Status != p.Status || prev.RecordedStatus != p.RecordedStatus ||
					prev.TargetRef != p.TargetRef || prev.CandidateSHA != p.CandidateSHA ||
					prev.Kind != p.Kind {
					conflictingProofIDs[p.ID] = true
				}
			}
			proofsByID[p.ID] = append(proofsByID[p.ID], p)
		}
		if p.Kind == "claim" {
			name := strings.TrimPrefix(p.ID, "claim:")
			claimsByName[name] = append(claimsByName[name], p)
			if p.ID != "" && p.ID != name {
				claimsByName[p.ID] = append(claimsByName[p.ID], p)
			}
		}
		if p.TargetRef != "" {
			proofsByTarget[p.TargetRef] = append(proofsByTarget[p.TargetRef], p)
		}
	}

	outRels := map[string][]RelationEdge{}
	inRels := map[string][]RelationEdge{}
	for _, r := range s.Relations {
		if r.FromID == "" || r.ToID == "" {
			continue
		}
		outRels[r.FromID] = append(outRels[r.FromID], r)
		inRels[r.ToID] = append(inRels[r.ToID], r)
	}

	nodeMap := map[string]IntentCoverageNode{}
	addNode := func(n IntentCoverageNode) {
		if n.ID == "" {
			return
		}
		if n.CanonicalID == "" {
			n.CanonicalID = n.Kind + "::" + n.ID
		}
		if _, exists := nodeMap[n.ID]; !exists {
			nodeMap[n.ID] = n
		}
	}
	edgeSeen := map[string]bool{}
	addEdge := func(e IntentCoverageEdge) {
		if e.FromID == "" || e.ToID == "" {
			return
		}
		key := e.FromID + "|" + e.ToID + "|" + e.Kind
		if edgeSeen[key] {
			return
		}
		edgeSeen[key] = true
		if e.ID == "" {
			e.ID = fmt.Sprintf("edge:%s:%s:%s", e.Kind, e.FromID, e.ToID)
		}
		proj.Graph.Edges = append(proj.Graph.Edges, e)
	}

	for _, k := range intentsByID {
		role := "accepted"
		st := strings.ToLower(strings.TrimSpace(k.Status))
		if st == "proposed" || st == "original" || st == "draft" {
			role = "proposal"
		}
		addNode(IntentCoverageNode{
			ID:               k.ID,
			CanonicalID:      "intent::" + k.ID,
			Kind:             "intent",
			Title:            fallbackNonEmpty(k.Title, k.ID),
			EpistemicRole:    role,
			RequirementLevel: "required",
			RecordedStatus:   k.Status,
			Provenance:       k.Provenance,
			UpdatedAt:        k.UpdatedAt,
		})
	}
	for _, d := range decisionsByID {
		st := normalizeDecisionStatus(d.Status)
		role := "accepted"
		if st == "proposed" {
			role = "proposal"
		}
		addNode(IntentCoverageNode{
			ID:               d.ID,
			CanonicalID:      "decision::" + d.ID,
			Kind:             "decision",
			Title:            fallbackNonEmpty(d.Title, d.ID),
			EpistemicRole:    role,
			RequirementLevel: "advisory",
			RecordedStatus:   st,
			Provenance:       d.Provenance,
			UpdatedAt:        d.UpdatedAt,
		})
	}

	slices.SortFunc(obligationItems, func(a, b *KnowledgeItem) int {
		return strings.Compare(a.ID, b.ID)
	})

	mappedTasks := map[string]bool{}
	mappedArtifacts := map[string]bool{}
	mappedProofs := map[string]bool{}
	mappedEvents := map[string]bool{}

	decisionLinks := map[string][]string{}
	rows := make([]ObligationCoverageRow, 0, len(obligationItems))
	var totalDupReceiptsIgnored int
	var totalUnsupportedCaptions int

	staleSource := s.Source.Freshness == "stale" || s.Source.Freshness == "degraded" || s.Source.Replayed

	for _, obl := range obligationItems {
		intentRef := strings.TrimSpace(obl.Provenance)
		riskTier := extractRiskTier(obl.Title)
		reqLevel := classifyRequirementLevel(riskTier, obl.Status, obl.Title)

		row := ObligationCoverageRow{
			ID:                       obl.ID,
			CanonicalID:              "obligation::" + obl.ID,
			Title:                    fallbackNonEmpty(obl.Title, obl.ID),
			Content:                  obl.Content,
			IntentRef:                intentRef,
			RiskTier:                 riskTier,
			RecordedStatus:           fallbackNonEmpty(strings.TrimSpace(obl.Status), "unknown"),
			UpdatedAt:                obl.UpdatedAt,
			RequirementLevel:         reqLevel,
			GapStates:                []string{},
			GapReasons:               []string{},
			LinkedDecisionIDs:        []string{},
			LinkedCapsuleIDs:         []string{},
			LinkedTaskIDs:            []string{},
			LinkedArtifacts:          []CoverageArtifactRef{},
			RequiredChecks:           []RequiredCheckCoverage{},
			Receipts:                 []CoverageReceiptRef{},
			Captions:                 []CoverageCaptionRef{},
			OverlappingObligationIDs: []string{},
			ContradictingIDs:         []string{},
			DependencyIDs:            []string{},
			UnresolvedRefs:           []string{},
		}

		gapSet := map[string]bool{}
		addGap := func(state, reason string) {
			if !gapSet[state] {
				gapSet[state] = true
				row.GapStates = append(row.GapStates, state)
			}
			if reason != "" && !slices.Contains(row.GapReasons, reason) {
				row.GapReasons = append(row.GapReasons, reason)
			}
		}

		if obligationCounts[obl.ID] > 1 {
			addGap(CoverageStateUnresolvedRef, fmt.Sprintf("Multiple obligation records share ID %s.", obl.ID))
			row.UnresolvedRefs = appendUniqueString(row.UnresolvedRefs, obl.ID)
			proj.Graph.UnresolvedReferences = append(proj.Graph.UnresolvedReferences, UnresolvedReference{
				ID:          "unres:ambig:" + obl.ID,
				FromID:      obl.ID,
				TargetRef:   obl.ID,
				RefKind:     "ambiguous_id",
				Explanation: "Multiple obligation records share this identifier.",
			})
		}

		hasResolvedIntent := false
		if intentRef != "" {
			if intentItem, ok := intentsByID[intentRef]; ok {
				hasResolvedIntent = true
				st := strings.ToLower(strings.TrimSpace(intentItem.Status))
				if st == "original" || st == "initial" || st == "proposed" {
					row.OriginalIntentID = intentItem.ID
				} else {
					row.AcceptedIntentID = intentItem.ID
				}
				if st == "superseded" || st == "replaced" {
					addGap(CoverageStateStale, fmt.Sprintf("Originating intent %s has been superseded.", intentItem.ID))
				}
				addEdge(IntentCoverageEdge{
					FromID:        intentItem.ID,
					ToID:          obl.ID,
					Kind:          "originates_obligation",
					RelationClass: "recorded_link",
					Required:      reqLevel == "required",
					Resolved:      true,
				})
			} else if _, hasTasks := tasksByIntent[intentRef]; hasTasks {
				hasResolvedIntent = true

				addNode(IntentCoverageNode{
					ID:               intentRef,
					CanonicalID:      "intent::" + intentRef,
					Kind:             "intent",
					Title:            intentRef,
					EpistemicRole:    "accepted",
					RequirementLevel: "required",
					RecordedStatus:   "referenced",
					Provenance:       "obligation.intent_ref",
				})
				row.AcceptedIntentID = intentRef
				addEdge(IntentCoverageEdge{
					FromID:        intentRef,
					ToID:          obl.ID,
					Kind:          "originates_obligation",
					RelationClass: "recorded_link",
					Required:      reqLevel == "required",
					Resolved:      true,
				})
			} else if _, hasCaps := capsulesByIntent[intentRef]; hasCaps {
				hasResolvedIntent = true
				addNode(IntentCoverageNode{
					ID:               intentRef,
					CanonicalID:      "intent::" + intentRef,
					Kind:             "intent",
					Title:            intentRef,
					EpistemicRole:    "accepted",
					RequirementLevel: "required",
					RecordedStatus:   "referenced",
					Provenance:       "obligation.intent_ref",
				})
				row.AcceptedIntentID = intentRef
				addEdge(IntentCoverageEdge{
					FromID:        intentRef,
					ToID:          obl.ID,
					Kind:          "originates_obligation",
					RelationClass: "recorded_link",
					Required:      reqLevel == "required",
					Resolved:      true,
				})
			}
		}

		linkedTasks := map[string]*Task{}
		linkedCapsules := map[string]*EvolutionCapsule{}
		resolvedRelationCount := 0

		for _, capItem := range capsulesByObligation[obl.ID] {
			linkedCapsules[capItem.ID] = capItem
		}
		if intentRef != "" {
			for _, capItem := range capsulesByIntent[intentRef] {
				linkedCapsules[capItem.ID] = capItem
			}
			for _, t := range tasksByIntent[intentRef] {
				linkedTasks[t.ID] = t
			}
		}

		processEdge := func(otherID, kind, direction string) {
			kNorm := strings.ToLower(strings.TrimSpace(kind))
			fromID, toID := obl.ID, otherID
			if direction == "in" {
				fromID, toID = otherID, obl.ID
			}

			_, isTask := tasksByID[otherID]
			_, isCap := capsulesByID[otherID]
			kItem, isKnow := knowledgeByID[otherID]
			_, isProof := proofsByID[otherID]
			_, isWS := wsByID[otherID]
			resolved := isTask || isCap || isKnow || isProof || isWS

			if !resolved {
				row.UnresolvedRefs = appendUniqueString(row.UnresolvedRefs, otherID)
				addGap(CoverageStateUnresolvedRef, fmt.Sprintf("Relation (%s) references unobserved target %s.", kind, otherID))
				unresNodeID := "unresolved:" + otherID
				addNode(IntentCoverageNode{
					ID:               unresNodeID,
					CanonicalID:      "unresolved_reference::" + otherID,
					Kind:             "unresolved_reference",
					Title:            otherID,
					EpistemicRole:    "unresolved",
					RequirementLevel: "unknown",
					CoverageState:    CoverageStateUnresolvedRef,
					Provenance:       "relation:" + kind,
				})
				addEdge(IntentCoverageEdge{
					FromID:        obl.ID,
					ToID:          unresNodeID,
					Kind:          "unresolved_target",
					RelationClass: "unresolved",
					Required:      reqLevel == "required",
					Resolved:      false,
				})
				proj.Graph.UnresolvedReferences = append(proj.Graph.UnresolvedReferences, UnresolvedReference{
					ID:          fmt.Sprintf("unres:edge:%s:%s:%s", obl.ID, kind, otherID),
					FromID:      obl.ID,
					TargetRef:   otherID,
					RefKind:     "obligation_edge",
					Explanation: fmt.Sprintf("Recorded %s relation points to unobserved record %s.", kind, otherID),
				})
				return
			}

			resolvedRelationCount++
			if isTask {
				linkedTasks[otherID] = tasksByID[otherID]
				for _, c := range capsulesByTask[otherID] {
					linkedCapsules[c.ID] = c
				}
			}
			if isCap {
				linkedCapsules[otherID] = capsulesByID[otherID]
			}
			if isKnow {
				switch kItem.Kind {
				case "decision":
					row.LinkedDecisionIDs = appendUniqueString(row.LinkedDecisionIDs, kItem.ID)
					decisionLinks[kItem.ID] = appendUniqueString(decisionLinks[kItem.ID], obl.ID)
					addEdge(IntentCoverageEdge{
						FromID:        obl.ID,
						ToID:          kItem.ID,
						Kind:          "governed_by_decision",
						RelationClass: "recorded_link",
						Required:      false,
						Resolved:      true,
					})
					dst := normalizeDecisionStatus(kItem.Status)
					if dst == "revoked" {
						row.ContradictingIDs = appendUniqueString(row.ContradictingIDs, kItem.ID)
						addGap(CoverageStateContradicted, fmt.Sprintf("Governing decision %s has been revoked.", kItem.ID))
					} else if dst == "superseded" {
						addGap(CoverageStateStale, fmt.Sprintf("Governing decision %s has been superseded.", kItem.ID))
					}
				case "obligation":
					switch {
					case strings.Contains(kNorm, "contradict") || strings.Contains(kNorm, "conflict"):
						row.ContradictingIDs = appendUniqueString(row.ContradictingIDs, kItem.ID)
						addGap(CoverageStateContradicted, fmt.Sprintf("Explicit contradiction recorded with obligation %s.", kItem.ID))
						addEdge(IntentCoverageEdge{
							FromID:        fromID,
							ToID:          toID,
							Kind:          "obligation_contradicts",
							RelationClass: "recorded_link",
							Required:      true,
							Resolved:      true,
						})
					case strings.Contains(kNorm, "overlap") || strings.Contains(kNorm, "duplicate"):
						row.OverlappingObligationIDs = appendUniqueString(row.OverlappingObligationIDs, kItem.ID)
						addGap(CoverageStateOverlapping, fmt.Sprintf("Explicit overlap recorded with obligation %s.", kItem.ID))
						addEdge(IntentCoverageEdge{
							FromID:        fromID,
							ToID:          toID,
							Kind:          "obligation_overlaps",
							RelationClass: "recorded_link",
							Required:      false,
							Resolved:      true,
						})
					default:
						if direction == "out" {
							row.DependencyIDs = appendUniqueString(row.DependencyIDs, kItem.ID)
						}
						addEdge(IntentCoverageEdge{
							FromID:        fromID,
							ToID:          toID,
							Kind:          "obligation_" + fallbackNonEmpty(kNorm, "depends_on"),
							RelationClass: "recorded_link",
							Required:      reqLevel == "required",
							Resolved:      true,
						})
					}
				case "intent", "commitment":
					hasResolvedIntent = true
					st := strings.ToLower(strings.TrimSpace(kItem.Status))
					if st == "original" || st == "initial" || st == "proposed" {
						row.OriginalIntentID = kItem.ID
					} else if row.AcceptedIntentID == "" {
						row.AcceptedIntentID = kItem.ID
					}
					addEdge(IntentCoverageEdge{
						FromID:        kItem.ID,
						ToID:          obl.ID,
						Kind:          "originates_obligation",
						RelationClass: "recorded_link",
						Required:      reqLevel == "required",
						Resolved:      true,
					})
				}
			}
		}

		for _, r := range outRels[obl.ID] {
			processEdge(r.ToID, r.Kind, "out")
		}
		for _, r := range inRels[obl.ID] {
			if r.FromID != obl.ID {
				processEdge(r.FromID, r.Kind, "in")
			}
		}

		for _, capItem := range linkedCapsules {
			row.LinkedCapsuleIDs = appendUniqueString(row.LinkedCapsuleIDs, capItem.ID)
			addNode(IntentCoverageNode{
				ID:               capItem.ID,
				CanonicalID:      "capsule::" + capItem.ID,
				Kind:             "capsule",
				Title:            fallbackNonEmpty(capItem.Title, capItem.ID),
				EpistemicRole:    "observed",
				RequirementLevel: "required",
				RecordedStatus:   capItem.State,
				Provenance:       "evolution_capsules",
			})
			addEdge(IntentCoverageEdge{
				FromID:        obl.ID,
				ToID:          capItem.ID,
				Kind:          "maps_to_capsule",
				RelationClass: "observed",
				Required:      reqLevel == "required",
				Resolved:      true,
			})
			for _, tid := range capItem.TaskIDs {
				if t, ok := tasksByID[tid]; ok {
					linkedTasks[tid] = t
				}
			}
			for _, comp := range capItem.Components {
				artID := "component:" + comp
				mappedArtifacts[artID] = true
				row.LinkedArtifacts = appendUniqueArtifact(row.LinkedArtifacts, CoverageArtifactRef{
					ID:         artID,
					Kind:       "component",
					Label:      comp,
					Status:     "observed",
					Provenance: capItem.ID,
					Observed:   true,
				})
				addNode(IntentCoverageNode{
					ID:               artID,
					CanonicalID:      "artifact::" + artID,
					Kind:             "artifact",
					Title:            comp,
					EpistemicRole:    "observed",
					RequirementLevel: "advisory",
					RecordedStatus:   "observed",
					Provenance:       capItem.ID,
				})
				addEdge(IntentCoverageEdge{
					FromID:        capItem.ID,
					ToID:          artID,
					Kind:          "produces_artifact",
					RelationClass: "observed",
					Required:      false,
					Resolved:      true,
				})
			}
		}

		implementationObserved := false
		hasClaimedDoneTask := false
		sortedTaskIDs := make([]string, 0, len(linkedTasks))
		for tid := range linkedTasks {
			sortedTaskIDs = append(sortedTaskIDs, tid)
		}
		slices.Sort(sortedTaskIDs)

		for _, tid := range sortedTaskIDs {
			t := linkedTasks[tid]
			mappedTasks[tid] = true
			row.LinkedTaskIDs = appendUniqueString(row.LinkedTaskIDs, tid)
			normStatus := NormalizeTaskStatus(t.Status)
			taskRole := "proposal"
			if normStatus == "in_progress" || normStatus == "done" || normStatus == "closed" {
				implementationObserved = true
				taskRole = "observed"
			}
			if (normStatus == "done" || normStatus == "closed") && t.VerificationState != "verified" {
				hasClaimedDoneTask = true
			}
			addNode(IntentCoverageNode{
				ID:               t.ID,
				CanonicalID:      "task::" + t.ID,
				Kind:             "task",
				Title:            fallbackNonEmpty(t.Title, t.ID),
				EpistemicRole:    taskRole,
				RequirementLevel: "required",
				RecordedStatus:   t.Status,
				Provenance:       "tasks",
				UpdatedAt:        t.UpdatedAt,
			})
			parentNode := obl.ID
			if len(capsulesByTask[tid]) > 0 {
				parentNode = capsulesByTask[tid][0].ID
			}
			addEdge(IntentCoverageEdge{
				FromID:        parentNode,
				ToID:          t.ID,
				Kind:          "implemented_by_task",
				RelationClass: taskRole,
				Required:      reqLevel == "required",
				Resolved:      true,
			})

			if t.Component != "" {
				artID := "component:" + t.Component
				mappedArtifacts[artID] = true
				if normStatus != "open" {
					row.LinkedArtifacts = appendUniqueArtifact(row.LinkedArtifacts, CoverageArtifactRef{
						ID:         artID,
						Kind:       "component",
						Label:      t.Component,
						Status:     normStatus,
						Provenance: "task:" + t.ID,
						Observed:   true,
					})
				}
			}

			for _, w := range wsByTask[tid] {
				mappedArtifacts[w.ID] = true
				implementationObserved = true
				row.LinkedArtifacts = appendUniqueArtifact(row.LinkedArtifacts, CoverageArtifactRef{
					ID:         w.ID,
					Kind:       "workspace",
					Label:      fallbackNonEmpty(w.Branch, w.ID),
					Status:     w.Status,
					Branch:     w.Branch,
					Provenance: "authoring_bindings",
					Observed:   true,
				})
				addNode(IntentCoverageNode{
					ID:               w.ID,
					CanonicalID:      "workspace::" + w.ID,
					Kind:             "workspace",
					Title:            fallbackNonEmpty(w.Branch, w.ID),
					EpistemicRole:    "observed",
					RequirementLevel: "advisory",
					RecordedStatus:   w.Status,
					Provenance:       "authoring_bindings",
					UpdatedAt:        w.UpdatedAt,
				})
				addEdge(IntentCoverageEdge{
					FromID:        t.ID,
					ToID:          w.ID,
					Kind:          "produces_artifact",
					RelationClass: "observed",
					Required:      false,
					Resolved:      true,
				})
			}

			for _, ev := range eventsByTask[tid] {
				mappedEvents[ev.EventID] = true
			}
		}

		if len(row.LinkedArtifacts) > 0 {
			implementationObserved = true
		}
		row.ImplementationObserved = implementationObserved

		if !hasResolvedIntent && len(row.LinkedCapsuleIDs) == 0 && len(row.LinkedTaskIDs) == 0 && resolvedRelationCount == 0 {
			addGap(CoverageStateOrphaned, "Obligation has no resolved originating intent, linked capsule, task, or recorded relationship.")
		}

		if !implementationObserved {
			addGap(CoverageStateMissingImpl, "No observed implementation (in-progress/completed task, workspace, or artifact) is linked to this obligation.")
		}

		allRequiredChecksProven := false
		hasAnyQualifyingReceipt := false
		var qualifyingReceiptIDs []string
		receiptSeen := map[string]bool{}

		recordReceipt := func(p *Proof, applicable bool, reason string) CoverageReceiptRef {
			mappedProofs[p.ID] = true
			relClass := proofRelationClass(*p)
			var matchesHead *bool
			cand := strings.TrimSpace(p.CandidateSHA)
			if cand != "" && observedHead != "" && p.CandidateApplicability != "unknown" {
				m := strings.EqualFold(cand, observedHead)
				matchesHead = &m
			}
			ref := CoverageReceiptRef{
				ID:                     p.ID,
				Kind:                   p.Kind,
				RelationClass:          relClass,
				TargetRef:              p.TargetRef,
				Status:                 p.Status,
				RecordedStatus:         p.RecordedStatus,
				CandidateSHA:           cand,
				CandidateApplicability: p.CandidateApplicability,
				CanonicalBound:         p.CanonicalBound,
				Applicable:             applicable,
				MatchesObservedHead:    matchesHead,
				Summary:                p.Summary,
				AssuranceClass:         p.AssuranceClass,
				RecordedAt:             p.RecordedAt,
				Reason:                 reason,
			}
			if !receiptSeen[p.ID+"|"+p.Status+"|"+cand] {
				receiptSeen[p.ID+"|"+p.Status+"|"+cand] = true
				row.Receipts = append(row.Receipts, ref)
			}
			nodeKind := "receipt"
			if p.Kind == "claim" {
				nodeKind = "claim"
			} else if p.Kind == "proof_event" {
				nodeKind = "check"
			}
			addNode(IntentCoverageNode{
				ID:                  p.ID,
				CanonicalID:         nodeKind + "::" + p.ID,
				Kind:                nodeKind,
				Title:               fallbackNonEmpty(p.Summary, p.ID),
				EpistemicRole:       relClass,
				RequirementLevel:    "required",
				RecordedStatus:      fallbackNonEmpty(p.RecordedStatus, p.Status),
				CandidateSHA:        cand,
				MatchesObservedHead: matchesHead,
				Provenance:          p.Kind,
				UpdatedAt:           p.RecordedAt,
			})
			return ref
		}

		if obl.RequiredProofs == nil {

			addGap(CoverageStateMissingProof, "Declared required_proofs list is unavailable for this obligation.")
		} else if len(*obl.RequiredProofs) > 0 {
			reqNames := dedupeNonEmptyStrings(*obl.RequiredProofs)
			provenCheckCount := 0

			for _, reqName := range reqNames {
				bareName := strings.TrimPrefix(reqName, "claim:")
				claims := append([]*Proof{}, claimsByName[reqName]...)
				if bareName != reqName {
					for _, c := range claimsByName[bareName] {
						if !slices.ContainsFunc(claims, func(x *Proof) bool { return x.ID == c.ID && x.Summary == c.Summary }) {
							claims = append(claims, c)
						}
					}
				}
				events := append([]*Proof{}, proofsByTarget[reqName]...)
				if bareName != reqName {
					events = append(events, proofsByTarget[bareName]...)
				} else {
					events = append(events, proofsByTarget["claim:"+bareName]...)
				}
				if direct, ok := proofsByID[reqName]; ok {
					for _, dp := range direct {
						if dp.Kind != "claim" {
							events = append(events, dp)
						}
					}
				}

				rc := RequiredCheckCoverage{
					Name:         reqName,
					Required:     true,
					ClaimPresent: len(claims) > 0,
					ReceiptIDs:   []string{},
				}

				claimAmbiguous := len(claims) > 1
				for _, c := range claims {
					mappedProofs[c.ID] = true
					recordReceipt(c, false, "Recorded claim assertion only; independent check execution receipt required.")
					addEdge(IntentCoverageEdge{
						FromID:        obl.ID,
						ToID:          c.ID,
						Kind:          "requires_claim",
						RelationClass: "asserted",
						Required:      true,
						Resolved:      true,
					})
				}

				uniqueEvents := map[string]*Proof{}
				rawCount := 0
				hasPass := false
				hasFail := false
				hasStale := false
				hasUnknownBinding := false
				hasConflict := claimAmbiguous
				var bestPassSHA string

				for _, ev := range events {
					rawCount++
					if conflictingProofIDs[ev.ID] {
						hasConflict = true
					}
					dedupeKey := ev.ID + "|" + ev.TargetRef + "|" + ev.Status + "|" + ev.CandidateSHA
					if _, dup := uniqueEvents[dedupeKey]; dup {
						totalDupReceiptsIgnored++
						continue
					}
					uniqueEvents[dedupeKey] = ev
				}
				rc.RawReceiptCount = rawCount
				rc.DeduplicatedReceiptCount = len(uniqueEvents)

				evKeys := make([]string, 0, len(uniqueEvents))
				for k := range uniqueEvents {
					evKeys = append(evKeys, k)
				}
				slices.Sort(evKeys)

				for _, k := range evKeys {
					ev := uniqueEvents[k]
					if ev.Kind == "approval" || ev.Kind == "claim" {
						recordReceipt(ev, false, "Approval or claim record does not satisfy independent verification receipt.")
						continue
					}
					verdict, applicable, reason := evaluateProofApplicability(*ev, observedHead, staleSource)
					recordReceipt(ev, applicable, reason)
					rc.ReceiptIDs = appendUniqueString(rc.ReceiptIDs, ev.ID)

					fromID := obl.ID
					if len(claims) == 1 {
						fromID = claims[0].ID
					}
					addEdge(IntentCoverageEdge{
						FromID:        fromID,
						ToID:          ev.ID,
						Kind:          "evidenced_by_receipt",
						RelationClass: proofRelationClass(*ev),
						Required:      true,
						Resolved:      true,
					})

					switch verdict {
					case "pass_applicable":
						hasPass = true
						rc.ApplicablePassCount++
						bestPassSHA = ev.CandidateSHA
						hasAnyQualifyingReceipt = true
						qualifyingReceiptIDs = appendUniqueString(qualifyingReceiptIDs, ev.ID)
					case "fail":
						hasFail = true
						rc.ApplicableFailCount++
					case "stale":
						hasStale = true
					case "unknown_binding":
						hasUnknownBinding = true
					}
				}

				if bestPassSHA != "" {
					rc.CandidateSHA = bestPassSHA
					if observedHead != "" {
						m := strings.EqualFold(bestPassSHA, observedHead)
						rc.MatchesObservedHead = &m
					}
				}

				switch {
				case hasConflict || (hasPass && hasFail):
					rc.Status = CoverageStateContradicted
					rc.Explanation = "Contradictory or ambiguous proof records exist for required check " + reqName + "."
					row.ContradictingIDs = appendUniqueString(row.ContradictingIDs, reqName)
					addGap(CoverageStateContradicted, rc.Explanation)
				case len(claims) == 0 && len(uniqueEvents) == 0:
					rc.Status = CoverageStateUnresolvedRef
					rc.Explanation = "Required proof reference " + reqName + " is unresolved in this snapshot."
					row.UnresolvedRefs = appendUniqueString(row.UnresolvedRefs, reqName)
					addGap(CoverageStateUnresolvedRef, rc.Explanation)
					addGap(CoverageStateMissingProof, rc.Explanation)
					unresID := "unresolved:proof:" + reqName
					addNode(IntentCoverageNode{
						ID:               unresID,
						CanonicalID:      "unresolved_reference::" + reqName,
						Kind:             "unresolved_reference",
						Title:            reqName,
						EpistemicRole:    "unresolved",
						RequirementLevel: "required",
						CoverageState:    CoverageStateUnresolvedRef,
						Provenance:       "obligation.required_proofs",
					})
					addEdge(IntentCoverageEdge{
						FromID:        obl.ID,
						ToID:          unresID,
						Kind:          "requires_claim",
						RelationClass: "unresolved",
						Required:      true,
						Resolved:      false,
					})
					proj.Graph.UnresolvedReferences = append(proj.Graph.UnresolvedReferences, UnresolvedReference{
						ID:          fmt.Sprintf("unres:reqproof:%s:%s", obl.ID, reqName),
						FromID:      obl.ID,
						TargetRef:   reqName,
						RefKind:     "required_proof",
						Explanation: rc.Explanation,
					})
				case hasFail:
					rc.Status = "failed"
					rc.Explanation = "Required check " + reqName + " recorded a failing verdict."
					addGap(CoverageStateContradicted, rc.Explanation)
				case hasPass && !staleSource:
					rc.Status = CoverageStateProven
					rc.Explanation = fmt.Sprintf("Verified by %d applicable candidate-bound receipt(s).", rc.ApplicablePassCount)
					provenCheckCount++
				case hasStale || (hasPass && staleSource):
					rc.Status = CoverageStateStale
					rc.Explanation = "Recorded passing evidence for " + reqName + " targets a different candidate or stale observation."
					addGap(CoverageStateStale, rc.Explanation)
				case hasUnknownBinding:
					rc.Status = CoverageStateMissingProof
					rc.Explanation = "Check execution for " + reqName + " lacks candidate SHA applicability binding."
					addGap(CoverageStateMissingProof, rc.Explanation)
				default:
					rc.Status = CoverageStateMissingProof
					rc.Explanation = "No passing verification execution receipt recorded for " + reqName + "."
					addGap(CoverageStateMissingProof, rc.Explanation)
				}

				row.RequiredChecks = append(row.RequiredChecks, rc)
			}

			if provenCheckCount == len(reqNames) && len(reqNames) > 0 {
				allRequiredChecksProven = true
			}
		} else {

			candidateProofs := append([]*Proof{}, proofsByTarget[obl.ID]...)
			for _, tid := range sortedTaskIDs {
				candidateProofs = append(candidateProofs, proofsByTarget[tid]...)
			}
			uniqueDirect := map[string]*Proof{}
			for _, p := range candidateProofs {
				k := p.ID + "|" + p.TargetRef + "|" + p.Status + "|" + p.CandidateSHA
				if _, dup := uniqueDirect[k]; dup {
					totalDupReceiptsIgnored++
					continue
				}
				uniqueDirect[k] = p
			}
			hasPass := false
			hasFail := false
			hasStale := false
			for _, p := range uniqueDirect {
				if p.Kind == "approval" || p.Kind == "claim" {
					recordReceipt(p, false, "Approval or claim record does not prove an obligation without execution receipts.")
					continue
				}
				if conflictingProofIDs[p.ID] {
					hasFail = true
					hasPass = true
				}
				verdict, applicable, reason := evaluateProofApplicability(*p, observedHead, staleSource)
				recordReceipt(p, applicable, reason)
				addEdge(IntentCoverageEdge{
					FromID:        obl.ID,
					ToID:          p.ID,
					Kind:          "evidenced_by_receipt",
					RelationClass: proofRelationClass(*p),
					Required:      true,
					Resolved:      true,
				})
				switch verdict {
				case "pass_applicable":
					hasPass = true
					hasAnyQualifyingReceipt = true
					qualifyingReceiptIDs = appendUniqueString(qualifyingReceiptIDs, p.ID)
				case "fail":
					hasFail = true
				case "stale":
					hasStale = true
				}
			}
			switch {
			case hasPass && hasFail:
				addGap(CoverageStateContradicted, "Contradictory passing and failing receipts recorded for linked work.")
			case hasFail:
				addGap(CoverageStateContradicted, "Failing verification receipt recorded for linked work.")
			case hasPass && !staleSource:
				allRequiredChecksProven = true
			case hasStale || (hasPass && staleSource):
				addGap(CoverageStateStale, "Linked verification receipt is stale or targets a different candidate.")
			default:
				addGap(CoverageStateMissingProof, "No applicable candidate-bound verification receipt exists for this obligation.")
			}
		}

		if staleSource {
			addGap(CoverageStateStale, "Snapshot observation freshness is "+s.Source.Freshness+"; historical evidence cannot be treated as current proof.")
		}

		for _, capID := range row.LinkedCapsuleIDs {
			capItem := capsulesByID[capID]
			for _, capText := range capItem.RecordedCaptions {
				supported := hasAnyQualifyingReceipt && allRequiredChecksProven && !staleSource
				claimsComp := captionClaimsCompletion(capText)
				notice := "Supported by qualifying applicable receipts."
				if !supported {
					notice = "Caption unsupported by qualifying receipts; cannot appear verified."
					totalUnsupportedCaptions++
					if claimsComp {
						addGap(CoverageStateClaimedUnprov, fmt.Sprintf("Capsule caption %q claims completion without qualifying receipts.", capText))
					}
				}
				row.Captions = append(row.Captions, CoverageCaptionRef{
					SourceKind:           "capsule",
					SourceID:             capID,
					Text:                 capText,
					ClaimsCompletion:     claimsComp,
					SupportedByReceipt:   supported,
					VerifiedClaimAllowed: supported,
					SupportingReceiptIDs: slices.Clone(qualifyingReceiptIDs),
					Notice:               notice,
				})
			}
		}
		if captionClaimsCompletion(obl.Title) || captionClaimsCompletion(obl.Content) {
			supported := hasAnyQualifyingReceipt && allRequiredChecksProven && !staleSource
			if !supported {
				totalUnsupportedCaptions++
				row.Captions = append(row.Captions, CoverageCaptionRef{
					SourceKind:           "obligation",
					SourceID:             obl.ID,
					Text:                 obl.Title,
					ClaimsCompletion:     true,
					SupportedByReceipt:   false,
					VerifiedClaimAllowed: false,
					SupportingReceiptIDs: []string{},
					Notice:               "Obligation text claims verification/completion without qualifying applicable receipts.",
				})
				addGap(CoverageStateClaimedUnprov, "Obligation caption claims completion without qualifying receipts.")
			}
		}

		if isClaimedCompleteStatus(obl.Status) && (!allRequiredChecksProven || !implementationObserved || staleSource) {
			addGap(CoverageStateClaimedUnprov, fmt.Sprintf("Obligation recorded status is %q without complete applicable proof and observed implementation.", obl.Status))
		}
		if hasClaimedDoneTask && !allRequiredChecksProven {
			addGap(CoverageStateClaimedUnprov, "Linked task is marked done/closed without verified applicable proof.")
		}

		row.ApplicableProofVerified = allRequiredChecksProven && hasAnyQualifyingReceipt && !staleSource && !gapSet[CoverageStateContradicted]

		rows = append(rows, row)
	}

	for i := 0; i < len(rows); i++ {
		for j := i + 1; j < len(rows); j++ {
			a, b := &rows[i], &rows[j]
			if obligationsOverlap(*a, *b) {
				a.OverlappingObligationIDs = appendUniqueString(a.OverlappingObligationIDs, b.ID)
				b.OverlappingObligationIDs = appendUniqueString(b.OverlappingObligationIDs, a.ID)
				if !slices.Contains(a.GapStates, CoverageStateOverlapping) {
					a.GapStates = append(a.GapStates, CoverageStateOverlapping)
					a.GapReasons = append(a.GapReasons, fmt.Sprintf("Overlaps with obligation %s on shared intent/scope.", b.ID))
				}
				if !slices.Contains(b.GapStates, CoverageStateOverlapping) {
					b.GapStates = append(b.GapStates, CoverageStateOverlapping)
					b.GapReasons = append(b.GapReasons, fmt.Sprintf("Overlaps with obligation %s on shared intent/scope.", a.ID))
				}
				addEdge(IntentCoverageEdge{
					FromID:        a.ID,
					ToID:          b.ID,
					Kind:          "obligation_overlaps",
					RelationClass: "observed",
					Required:      false,
					Resolved:      true,
				})
			}
		}
	}

	for i := range rows {
		r := &rows[i]
		r.CoverageState = choosePrimaryCoverageState(r.GapStates, r.ImplementationObserved, r.ApplicableProofVerified)
		r.NeverCompress = r.CoverageState != CoverageStateProven || len(r.GapStates) > 0

		epRole := "accepted"
		if r.CoverageState == CoverageStateProven {
			epRole = "witnessed"
		} else if r.CoverageState == CoverageStateClaimedUnprov {
			epRole = "asserted"
		}
		addNode(IntentCoverageNode{
			ID:               r.ID,
			CanonicalID:      r.CanonicalID,
			Kind:             "obligation",
			Title:            r.Title,
			EpistemicRole:    epRole,
			RequirementLevel: r.RequirementLevel,
			CoverageState:    r.CoverageState,
			RecordedStatus:   r.RecordedStatus,
			Provenance:       r.IntentRef,
			UpdatedAt:        r.UpdatedAt,
		})
	}

	for i := range proj.IntentProvenance.MaterialDecisions {
		d := &proj.IntentProvenance.MaterialDecisions[i]
		if linked := decisionLinks[d.ID]; len(linked) > 0 {
			slices.Sort(linked)
			d.LinkedObligationIDs = linked
		}
	}

	unrelatedPassingChecks := 0
	for _, t := range s.Tasks {
		if t.ID != "" && !mappedTasks[t.ID] {
			proj.UnmappedEffects.UnclassifiedTaskIDs = appendUniqueString(proj.UnmappedEffects.UnclassifiedTaskIDs, t.ID)
		}
	}
	for _, w := range s.Workspaces {
		if w.ID != "" && !mappedArtifacts[w.ID] {
			proj.UnmappedEffects.UnclassifiedArtifactIDs = appendUniqueString(proj.UnmappedEffects.UnclassifiedArtifactIDs, w.ID)
		}
	}
	for _, p := range s.Proofs {
		if p.ID != "" && !mappedProofs[p.ID] {
			proj.UnmappedEffects.UnclassifiedProofIDs = appendUniqueString(proj.UnmappedEffects.UnclassifiedProofIDs, p.ID)
			if isPassingToken(p.Status) || isPassingToken(p.RecordedStatus) {
				unrelatedPassingChecks++
			}
		}
	}
	for _, ev := range s.Events {
		if ev.EventID != "" && !mappedEvents[ev.EventID] {
			proj.UnmappedEffects.UnclassifiedEventIDs = appendUniqueString(proj.UnmappedEffects.UnclassifiedEventIDs, ev.EventID)
		}
	}

	proj.Obligations = rows
	for _, n := range nodeMap {
		proj.Graph.Nodes = append(proj.Graph.Nodes, n)
	}
	proj.Summary.DuplicateReceiptsIgnored = totalDupReceiptsIgnored
	proj.Summary.UnrelatedChecksIgnored = unrelatedPassingChecks
	proj.Summary.UnsupportedCaptionsCount = totalUnsupportedCaptions

	FinalizeIntentCoverage(proj)
	s.IntentCoverage = proj
}

func FinalizeIntentCoverage(proj *IntentCoverageProjection) {
	if proj == nil {
		return
	}
	proj.SchemaVersion = IntentCoverageSchema
	proj.ReadOnly = true

	if proj.Observation.Disclosures == nil {
		proj.Observation.Disclosures = []string{}
	}
	if proj.IntentProvenance.SupersededIntents == nil {
		proj.IntentProvenance.SupersededIntents = []IntentRevisionRef{}
	}
	if proj.IntentProvenance.MaterialDecisions == nil {
		proj.IntentProvenance.MaterialDecisions = []MaterialDecisionRef{}
	}
	if proj.IntentProvenance.ChangingConstraints == nil {
		proj.IntentProvenance.ChangingConstraints = []ConstraintRef{}
	}
	if proj.Graph.Nodes == nil {
		proj.Graph.Nodes = []IntentCoverageNode{}
	}
	if proj.Graph.Edges == nil {
		proj.Graph.Edges = []IntentCoverageEdge{}
	}
	if proj.Graph.UnresolvedReferences == nil {
		proj.Graph.UnresolvedReferences = []UnresolvedReference{}
	}
	if proj.Obligations == nil {
		proj.Obligations = []ObligationCoverageRow{}
	}

	slices.SortFunc(proj.Graph.Nodes, func(a, b IntentCoverageNode) int {
		if a.Kind != b.Kind {
			return strings.Compare(a.Kind, b.Kind)
		}
		return strings.Compare(a.ID, b.ID)
	})
	slices.SortFunc(proj.Graph.Edges, func(a, b IntentCoverageEdge) int {
		if a.FromID != b.FromID {
			return strings.Compare(a.FromID, b.FromID)
		}
		if a.ToID != b.ToID {
			return strings.Compare(a.ToID, b.ToID)
		}
		return strings.Compare(a.Kind, b.Kind)
	})

	detectCoverageCycles(proj)

	computeCoverageRoots(proj)

	stateOrder := map[string]int{}
	for idx, st := range AllIntentCoverageStates {
		stateOrder[st] = idx
	}
	slices.SortFunc(proj.Obligations, func(a, b ObligationCoverageRow) int {
		ra, rb := stateOrder[a.CoverageState], stateOrder[b.CoverageState]
		if ra != rb {
			return ra - rb
		}
		return strings.Compare(a.ID, b.ID)
	})

	sum := IntentCoverageSummary{
		RatioBasis:               "authoritative_obligations_and_applicable_proof_verdicts",
		UsesFileCounts:           false,
		DuplicateReceiptsIgnored: proj.Summary.DuplicateReceiptsIgnored,
		UnrelatedChecksIgnored:   proj.Summary.UnrelatedChecksIgnored,
		UnsupportedCaptionsCount: proj.Summary.UnsupportedCaptionsCount,
		CycleCount:               len(proj.Graph.Cycles),
		RootCount:                len(proj.Graph.Roots),
	}

	for _, obl := range proj.Obligations {
		sum.TotalObligations++
		isRequired := obl.RequirementLevel != "advisory"
		if isRequired {
			sum.RequiredObligations++
		} else {
			sum.AdvisoryObligations++
		}
		if obl.CoverageState == CoverageStateProven {
			if isRequired {
				sum.ProvenObligations++
			}
		} else {
			if isRequired {
				sum.UnprovenObligations++
			}
		}

		countGap := func(st string) bool {
			return obl.CoverageState == st || slices.Contains(obl.GapStates, st)
		}
		if countGap(CoverageStateClaimedUnprov) {
			sum.ClaimedUnprovenCount++
		}
		if countGap(CoverageStateMissingImpl) {
			sum.MissingImplCount++
		}
		if countGap(CoverageStateMissingProof) {
			sum.MissingProofCount++
		}
		if countGap(CoverageStateOverlapping) {
			sum.OverlappingCount++
		}
		if countGap(CoverageStateContradicted) {
			sum.ContradictedCount++
		}
		if countGap(CoverageStateOrphaned) {
			sum.OrphanedCount++
		}
		if countGap(CoverageStateStale) {
			sum.StaleCount++
		}
		if countGap(CoverageStateUnresolvedRef) {
			sum.UnresolvedRefCount++
		}
	}

	sum.RatioNumerator = sum.ProvenObligations
	sum.RatioDenominator = sum.RequiredObligations

	if proj.Observation.IncompleteDenominators || proj.Observation.WindowBounded {
		sum.DenominatorKnown = false
		sum.DenominatorStatus = "incomplete_window"
		sum.AuthoritativeRatio = nil
		proj.Observation.IncompleteDenominators = true
	} else if sum.RequiredObligations == 0 {
		sum.DenominatorKnown = false
		sum.DenominatorStatus = "zero_obligations"
		sum.AuthoritativeRatio = nil
	} else {
		sum.DenominatorKnown = true
		sum.DenominatorStatus = "exact"
		ratio := float64(sum.ProvenObligations) / float64(sum.RequiredObligations)
		sum.AuthoritativeRatio = &ratio
	}

	proj.Summary = sum

	slices.Sort(proj.UnmappedEffects.UnclassifiedTaskIDs)
	slices.Sort(proj.UnmappedEffects.UnclassifiedArtifactIDs)
	slices.Sort(proj.UnmappedEffects.UnclassifiedProofIDs)
	slices.Sort(proj.UnmappedEffects.UnclassifiedEventIDs)
	slices.SortFunc(proj.Graph.UnresolvedReferences, func(a, b UnresolvedReference) int {
		return strings.Compare(a.ID, b.ID)
	})
}

func (p IntentCoverageProjection) Filter(stateFilter, obligationID string) IntentCoverageProjection {
	sf := strings.ToLower(strings.TrimSpace(stateFilter))
	oid := strings.TrimSpace(obligationID)
	if (sf == "" || sf == "all") && oid == "" {
		return p
	}
	out := p
	filtered := make([]ObligationCoverageRow, 0, len(p.Obligations))
	for _, row := range p.Obligations {
		if oid != "" && row.ID != oid {
			continue
		}
		if sf != "" && sf != "all" {
			if sf == "unproven" {
				if row.CoverageState == CoverageStateProven {
					continue
				}
			} else if row.CoverageState != sf && !slices.Contains(row.GapStates, sf) {
				continue
			}
		}
		filtered = append(filtered, row)
	}
	out.Obligations = filtered
	return out
}

func (p IntentCoverageProjection) Compress(maxRows int) IntentCoverageProjection {
	if maxRows <= 0 {
		return p
	}
	out := p
	var mustKeep []ObligationCoverageRow
	var provenRows []ObligationCoverageRow
	for _, row := range p.Obligations {
		if row.NeverCompress || row.CoverageState != CoverageStateProven || len(row.GapStates) > 0 {
			mustKeep = append(mustKeep, row)
		} else {
			provenRows = append(provenRows, row)
		}
	}

	remainingProvenSlots := maxRows - len(mustKeep)
	if remainingProvenSlots < 0 {
		remainingProvenSlots = 0
	}

	kept := make([]ObligationCoverageRow, 0, len(mustKeep)+min(len(provenRows), remainingProvenSlots))
	kept = append(kept, mustKeep...)
	var omittedIDs []string
	if len(provenRows) <= remainingProvenSlots {
		kept = append(kept, provenRows...)
	} else {
		kept = append(kept, provenRows[:remainingProvenSlots]...)
		for _, omitted := range provenRows[remainingProvenSlots:] {
			omittedIDs = append(omittedIDs, omitted.ID)
		}
	}

	out.Obligations = kept
	out.Compression = &CompressionMetadata{
		Compressed:                   len(omittedIDs) > 0,
		MaxRows:                      maxRows,
		OmittedProvenCount:           len(omittedIDs),
		OmittedProvenIDs:             omittedIDs,
		MissingRequirementsPreserved: true,
	}
	if out.Compression.OmittedProvenIDs == nil {
		out.Compression.OmittedProvenIDs = []string{}
	}
	return out
}

func detectCoverageCycles(proj *IntentCoverageProjection) {
	adj := map[string][]int{}
	nodeSet := map[string]bool{}
	for _, n := range proj.Graph.Nodes {
		nodeSet[n.ID] = true
	}
	for i, e := range proj.Graph.Edges {
		if !e.Resolved || e.Kind == "obligation_overlaps" {
			continue
		}
		adj[e.FromID] = append(adj[e.FromID], i)
		nodeSet[e.FromID] = true
		nodeSet[e.ToID] = true
	}

	nodes := make([]string, 0, len(nodeSet))
	for id := range nodeSet {
		nodes = append(nodes, id)
	}
	slices.Sort(nodes)

	index := 0
	indices := map[string]int{}
	lowlink := map[string]int{}
	onStack := map[string]bool{}
	var stack []string
	var sccs [][]string

	var strongConnect func(v string)
	strongConnect = func(v string) {
		index++
		indices[v] = index
		lowlink[v] = index
		stack = append(stack, v)
		onStack[v] = true

		for _, edgeIdx := range adj[v] {
			w := proj.Graph.Edges[edgeIdx].ToID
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
			slices.Sort(comp)
			if len(comp) > 1 {
				sccs = append(sccs, comp)
			} else if len(comp) == 1 {

				u := comp[0]
				for _, edgeIdx := range adj[u] {
					if proj.Graph.Edges[edgeIdx].ToID == u {
						sccs = append(sccs, comp)
						break
					}
				}
			}
		}
	}

	for _, id := range nodes {
		if indices[id] == 0 {
			strongConnect(id)
		}
	}

	slices.SortFunc(sccs, func(a, b []string) int {
		return strings.Compare(a[0], b[0])
	})

	nodeCycles := map[string][]string{}
	proj.Graph.Cycles = make([]IntentCoverageCycle, 0, len(sccs))
	for idx, comp := range sccs {
		cid := fmt.Sprintf("cycle:%02d:%s", idx+1, comp[0])
		memberSet := map[string]bool{}
		for _, m := range comp {
			memberSet[m] = true
			nodeCycles[m] = append(nodeCycles[m], cid)
		}
		var edgeIDs []string
		for i := range proj.Graph.Edges {
			e := &proj.Graph.Edges[i]
			if memberSet[e.FromID] && memberSet[e.ToID] && e.Resolved {
				e.InCycle = true
				e.CycleID = cid
				edgeIDs = append(edgeIDs, e.ID)
			}
		}
		proj.Graph.Cycles = append(proj.Graph.Cycles, IntentCoverageCycle{
			CycleID:   cid,
			Domain:    "intent_obligation_network",
			MemberIDs: comp,
			EdgeIDs:   edgeIDs,
		})
	}

	for i := range proj.Graph.Nodes {
		if cids := nodeCycles[proj.Graph.Nodes[i].ID]; len(cids) > 0 {
			proj.Graph.Nodes[i].InCycle = true
			proj.Graph.Nodes[i].CycleIDs = cids
		}
	}
	for i := range proj.Obligations {
		if cids := nodeCycles[proj.Obligations[i].ID]; len(cids) > 0 {
			proj.Obligations[i].InCycle = true
			proj.Obligations[i].CycleIDs = cids
		}
	}
}

func computeCoverageRoots(proj *IntentCoverageProjection) {
	inDegree := map[string]int{}
	eligible := map[string]bool{}
	for _, n := range proj.Graph.Nodes {
		if n.Kind == "intent" || n.Kind == "obligation" {
			eligible[n.ID] = true
		}
	}
	for _, e := range proj.Graph.Edges {
		if !e.Resolved || e.Kind == "obligation_overlaps" {
			continue
		}
		if eligible[e.FromID] && eligible[e.ToID] && e.FromID != e.ToID {
			inDegree[e.ToID]++
		}
	}
	var roots []string
	for id := range eligible {
		if inDegree[id] == 0 {
			roots = append(roots, id)
		}
	}

	for _, cyc := range proj.Graph.Cycles {
		memberSet := map[string]bool{}
		for _, m := range cyc.MemberIDs {
			memberSet[m] = true
		}
		hasExternalIn := false
		for _, e := range proj.Graph.Edges {
			if e.Resolved && memberSet[e.ToID] && !memberSet[e.FromID] && eligible[e.FromID] {
				hasExternalIn = true
				break
			}
		}
		if !hasExternalIn && len(cyc.MemberIDs) > 0 && eligible[cyc.MemberIDs[0]] {
			roots = appendUniqueString(roots, cyc.MemberIDs[0])
		}
	}
	slices.Sort(roots)
	if roots == nil {
		roots = []string{}
	}
	proj.Graph.Roots = roots
}

func evaluateProofApplicability(p Proof, observedHead string, staleSource bool) (verdict string, applicable bool, reason string) {
	if p.Kind == "approval" {
		return "non_proof", false, "Action approval receipt is distinct from delivery verification proof."
	}
	if p.Kind == "claim" {
		return "non_proof", false, "Recorded claim assertion requires independent verification receipt."
	}
	st := strings.ToLower(strings.TrimSpace(p.Status))
	rec := strings.ToLower(strings.TrimSpace(p.RecordedStatus))
	app := strings.ToLower(strings.TrimSpace(p.Applicability))
	candApp := strings.ToLower(strings.TrimSpace(p.CandidateApplicability))
	cand := strings.TrimSpace(p.CandidateSHA)

	if isFailingToken(st) || isFailingToken(rec) || app == "failed" {
		return "fail", true, "Verification check recorded a failure."
	}
	if st == "stale" || app == "historical_stale_head" || candApp == "historical_stale_head" {
		return "stale", false, "Verification receipt targets a historical candidate commit."
	}
	if candApp == "unknown" || app == "unknown_binding" || app == "health_cache_only" || app == "claim_only" || app == "approval_only" {
		return "unknown_binding", false, "Candidate applicability is unknown or non-authoritative."
	}
	if isPassingToken(st) || isPassingToken(rec) {
		if cand == "" {
			return "unknown_binding", false, "Passing record lacks candidate SHA binding."
		}
		if observedHead != "" && !strings.EqualFold(cand, observedHead) {
			return "stale", false, fmt.Sprintf("Passing receipt candidate %s does not match observed HEAD %s.", shortID(cand), shortID(observedHead))
		}
		if staleSource {
			return "stale", false, "Passing receipt observed in stale or replayed snapshot."
		}
		return "pass_applicable", true, "Candidate-bound passing verification receipt matches observed HEAD."
	}
	return "pending", false, "Verification check has not recorded a passing verdict."
}

func proofRelationClass(p Proof) string {
	switch p.Kind {
	case "claim":
		return "asserted"
	case "approval":
		return "approval_only"
	case "health_cache":
		return "derived_cache"
	default:
		if isPassingToken(p.Status) && p.CandidateSHA != "" && p.CandidateApplicability != "unknown" {
			return "witnessed"
		}
		return "observed"
	}
}

func choosePrimaryCoverageState(gaps []string, implObserved, proofVerified bool) string {
	for _, st := range AllIntentCoverageStates {
		if st == CoverageStateProven {
			continue
		}
		if slices.Contains(gaps, st) {
			return st
		}
	}
	if implObserved && proofVerified {
		return CoverageStateProven
	}
	if !implObserved {
		return CoverageStateMissingImpl
	}
	return CoverageStateMissingProof
}

func obligationsOverlap(a, b ObligationCoverageRow) bool {
	if a.ID == b.ID {
		return false
	}
	if a.IntentRef != "" && a.IntentRef == b.IntentRef {

		if slicesIntersect(checkNames(a.RequiredChecks), checkNames(b.RequiredChecks)) {
			return true
		}
		if slicesIntersect(a.LinkedTaskIDs, b.LinkedTaskIDs) {
			return true
		}
		if slicesIntersect(a.LinkedCapsuleIDs, b.LinkedCapsuleIDs) {
			return true
		}
	}
	return false
}

func checkNames(list []RequiredCheckCoverage) []string {
	out := make([]string, 0, len(list))
	for _, c := range list {
		if c.Name != "" {
			out = append(out, c.Name)
		}
	}
	return out
}

func slicesIntersect(a, b []string) bool {
	if len(a) == 0 || len(b) == 0 {
		return false
	}
	set := make(map[string]bool, len(a))
	for _, v := range a {
		set[v] = true
	}
	for _, v := range b {
		if set[v] {
			return true
		}
	}
	return false
}

func extractRiskTier(title string) string {
	t := strings.TrimSpace(title)
	if strings.HasPrefix(t, "[") {
		if end := strings.Index(t, "]"); end > 1 {
			return strings.ToLower(strings.TrimSpace(t[1:end]))
		}
	}
	return ""
}

func classifyRequirementLevel(riskTier, status, title string) string {
	joined := strings.ToLower(riskTier + " " + status + " " + title)
	if strings.Contains(joined, "advisory") || strings.Contains(joined, "optional") || strings.Contains(joined, "informational") {
		return "advisory"
	}
	return "required"
}

func normalizeDecisionStatus(raw string) string {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "accepted", "active", "enforced", "approved":
		return "accepted"
	case "revoked", "rejected", "denied":
		return "revoked"
	case "superseded", "replaced", "archived":
		return "superseded"
	case "proposed", "draft", "pending":
		return "proposed"
	default:
		return "recorded"
	}
}

func isClaimedCompleteStatus(raw string) bool {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "met", "verified", "satisfied", "done", "closed", "pass", "passed", "complete", "completed":
		return true
	default:
		return false
	}
}

func isPassingToken(raw string) bool {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "pass", "passed", "verified", "ok", "met", "satisfied":
		return true
	default:
		return false
	}
}

func isFailingToken(raw string) bool {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "fail", "failed", "error", "denied", "rejected", "invalid", "contradicted", "contradictory":
		return true
	default:
		return false
	}
}

func captionClaimsCompletion(text string) bool {
	lower := strings.ToLower(strings.TrimSpace(text))
	if lower == "" {
		return false
	}
	for _, token := range []string{"verified", "proven", "all checks passed", "fully tested", "complete and verified", "100% covered", "ready to ship"} {
		if strings.Contains(lower, token) {
			return true
		}
	}
	return false
}

func appendUniqueString(list []string, v string) []string {
	v = strings.TrimSpace(v)
	if v == "" || slices.Contains(list, v) {
		return list
	}
	return append(list, v)
}

func appendUniqueArtifact(list []CoverageArtifactRef, a CoverageArtifactRef) []CoverageArtifactRef {
	for _, existing := range list {
		if existing.ID == a.ID && existing.Kind == a.Kind {
			return list
		}
	}
	return append(list, a)
}

func dedupeNonEmptyStrings(in []string) []string {
	out := make([]string, 0, len(in))
	for _, v := range in {
		v = strings.TrimSpace(v)
		if v != "" && !slices.Contains(out, v) {
			out = append(out, v)
		}
	}
	return out
}

func fallbackNonEmpty(a, b string) string {
	if strings.TrimSpace(a) != "" {
		return strings.TrimSpace(a)
	}
	return strings.TrimSpace(b)
}

func shortID(s string) string {
	if len(s) <= 12 {
		return s
	}
	return s[:12]
}
