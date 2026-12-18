package snapshot

import (
	"fmt"
	"slices"
	"strings"
)

const EvolutionCapsuleSchema = "darkmatter.evolution_capsules.v1"

type EvolutionCapsuleProjection struct {
	SchemaVersion        string                   `json:"schema_version"`
	ContractVersion      string                   `json:"contract_version,omitempty"`
	ClusteringVersion    string                   `json:"clustering_version"`
	ClusteringDigest     string                   `json:"clustering_digest"`
	Observation          CapsuleObservation       `json:"observation"`
	Items                []EvolutionCapsule       `json:"items"`
	CoverageIndicator    CapsuleCoverageIndicator `json:"coverage_indicator"`
	UnclassifiedCount    int                      `json:"unclassified_count"`
	UnclassifiedActivity UnclassifiedActivity     `json:"unclassified_activity"`
	UnclassifiedEvents   []string                 `json:"unclassified_event_ids"`
	UnclassifiedProofs   []string                 `json:"unclassified_proof_ids"`
	UnclassifiedCaption  *CapsuleCaption          `json:"unclassified_caption,omitempty"`
	UngroupedFiles       []string                 `json:"ungrouped_files"`
	UngroupedEvents      []string                 `json:"ungrouped_events"`
	Anomalies            []ClusteringAnomaly      `json:"anomalies"`
}

type CapsuleObservation struct {
	Repository     string `json:"repository"`
	CheckoutID     string `json:"checkout_id,omitempty"`
	ObservedHead   string `json:"observed_head,omitempty"`
	BaselineRef    string `json:"baseline_ref,omitempty"`
	BaselineCommit string `json:"baseline_commit,omitempty"`
	BaselineTree   string `json:"baseline_tree,omitempty"`
	Watermark      string `json:"watermark"`
	ObservedAt     string `json:"observed_at"`
	Freshness      string `json:"freshness"`
}

type EvolutionCapsule struct {
	ID                string                           `json:"id"`
	CapsuleID         string                           `json:"capsule_id"`
	Title             string                           `json:"title"`
	Caption           *CapsuleCaption                  `json:"caption,omitempty"`
	ClaimCaption      string                           `json:"claim_caption,omitempty"`
	CaptionAuthority  string                           `json:"caption_authority"`
	IntentAnchor      string                           `json:"intent_anchor,omitempty"`
	RecordedCaptions  []string                         `json:"recorded_captions,omitempty"`
	CaptionClaims     []CaptionClaim                   `json:"caption_claims,omitempty"`
	State             string                           `json:"state"`
	CoverageIndicator string                           `json:"coverage_indicator"`
	GroupingBasis     []string                         `json:"grouping_basis"`
	SupportingAnchors []SupportingAnchor               `json:"supporting_anchors"`
	AffectedBehavior  []string                         `json:"affected_behavior,omitempty"`
	TaskIDs           []string                         `json:"task_ids"`
	EventIDs          []string                         `json:"event_ids,omitempty"`
	ProofIDs          []string                         `json:"proof_ids,omitempty"`
	ObligationIDs     []string                         `json:"obligation_ids,omitempty"`
	WorkspaceIDs      []string                         `json:"workspace_ids,omitempty"`
	Components        []string                         `json:"components,omitempty"`
	Contracts         []string                         `json:"contracts,omitempty"`
	Files             []string                         `json:"files,omitempty"`
	Symbols           []string                         `json:"symbols,omitempty"`
	SemanticAnomalies []ClusteringAnomaly              `json:"semantic_anomalies,omitempty"`
	Contradictions    []ClusteringCaptionContradiction `json:"contradictions,omitempty"`
	UnknownEffects    []UnknownEffectRecord            `json:"unknown_effects,omitempty"`
	CompletedTasks    int                              `json:"completed_tasks"`
	ClosedTasks       int                              `json:"closed_tasks"`
	BlockedTasks      int                              `json:"blocked_tasks"`
	Contract          *EvolutionCapsuleContract        `json:"contract,omitempty"`
}

type capsuleBuildState struct {
	capsule             *EvolutionCapsule
	verifiedProofs      int
	hasFailedOrStalePrf bool
	hasUnmetObligation  bool
	basisSet            map[string]bool
}

func (s *Snapshot) BuildEvolutionCapsules() {
	s.BuildEvolutionCapsulesWithOptions(CapsuleBuildOptions{})
}

func (s *Snapshot) BuildEvolutionCapsulesWithOptions(opts CapsuleBuildOptions) {
	observedHead := s.Source.HeadCommit
	if observedHead == "" {
		observedHead = s.Source.HeadSHA
	}
	freshness := s.Source.Freshness
	if s.Source.Replayed && s.Source.CapturedFreshness != "" {
		freshness = s.Source.CapturedFreshness
	}
	doc := &EvolutionCapsuleProjection{
		SchemaVersion:     EvolutionCapsuleSchema,
		ContractVersion:   EvolutionCapsuleContractSchema,
		ClusteringVersion: CapsuleClusteringVersion,
		ClusteringDigest:  ComputeClusteringDigest(s),
		Observation: CapsuleObservation{
			Repository:   s.Source.Repository,
			CheckoutID:   s.Source.CheckoutID,
			ObservedHead: observedHead,
			Watermark:    s.Source.Watermark,
			ObservedAt:   s.GeneratedAt,
			Freshness:    freshness,
		},
		Items:              []EvolutionCapsule{},
		UnclassifiedEvents: []string{},
		UnclassifiedProofs: []string{},
		UngroupedFiles:     []string{},
		UngroupedEvents:    []string{},
		Anomalies:          []ClusteringAnomaly{},
	}

	byTask := make(map[string]*capsuleBuildState, len(s.Tasks))
	byIntent := map[string]*capsuleBuildState{}
	byObligation := map[string]*capsuleBuildState{}
	byProof := map[string]*capsuleBuildState{}
	byID := map[string]*capsuleBuildState{}
	var states []*capsuleBuildState

	addBasis := func(st *capsuleBuildState, basis string) {
		if basis == "" {
			return
		}
		if st.basisSet == nil {
			st.basisSet = map[string]bool{}
		}
		st.basisSet[basis] = true
	}

	addAnchor := func(st *capsuleBuildState, kind, ref, authority, basis string) {
		if ref == "" {
			return
		}
		st.capsule.SupportingAnchors = append(st.capsule.SupportingAnchors, SupportingAnchor{
			Kind:      kind,
			Ref:       ref,
			Authority: authority,
			Basis:     basis,
		})
	}

	addAnomaly := func(st *capsuleBuildState, kind, severity, subjectRef, relatedRef, detail, authority string) {
		capID := ""
		if st != nil {
			capID = st.capsule.ID
		}
		anom := ClusteringAnomaly{
			ID:         canonicalAnomalyID(kind, capID, subjectRef, relatedRef, detail),
			Kind:       kind,
			Severity:   severity,
			CapsuleID:  capID,
			SubjectRef: subjectRef,
			RelatedRef: relatedRef,
			Detail:     detail,
			Authority:  authority,
		}
		if st != nil {
			st.capsule.SemanticAnomalies = append(st.capsule.SemanticAnomalies, anom)
		}
		doc.Anomalies = append(doc.Anomalies, anom)
	}

	newCapsuleState := func(title, intentAnchor, anchorKind, anchorRef, basis string) *capsuleBuildState {
		id := canonicalCapsuleID(s.Source.Repository, anchorKind, anchorRef)
		cap := &EvolutionCapsule{
			ID:                id,
			CapsuleID:         id,
			Title:             title,
			CaptionAuthority:  CaptionAuthorityUntrusted,
			IntentAnchor:      intentAnchor,
			State:             "proposed",
			TaskIDs:           []string{},
			GroupingBasis:     []string{},
			SupportingAnchors: []SupportingAnchor{},
		}
		st := &capsuleBuildState{
			capsule:  cap,
			basisSet: map[string]bool{},
		}
		addBasis(st, basis)
		addAnchor(st, anchorKind, anchorRef, "recorded_anchor", basis)
		byID[id] = st
		states = append(states, st)
		return st
	}

	sourceTasks := make([]*Task, len(s.Tasks))
	for i := range s.Tasks {
		sourceTasks[i] = &s.Tasks[i]
	}
	slices.SortFunc(sourceTasks, func(a, b *Task) int { return strings.Compare(a.ID, b.ID) })
	knownEntities := make(map[string]bool, len(s.Tasks)+len(s.Proofs)+len(s.Workspaces)+len(s.Knowledge))
	for _, task := range sourceTasks {
		if task.ID == "" || byTask[task.ID] != nil {
			continue
		}
		knownEntities[task.ID] = true
		intent := task.IntentAnchor
		if intent != "" {
			knownEntities[intent] = true
		}
		var st *capsuleBuildState
		if intent != "" {
			st = byIntent[intent]
		}
		if st == nil {
			kind, anchor, basis := "task", task.ID, "explicit_task_anchor"
			if intent != "" {
				kind, anchor, basis = "intent", intent, "explicit_intent_anchor"
			}
			st = newCapsuleState(task.Title, intent, kind, anchor, basis)
			if intent != "" {
				byIntent[intent] = st
			}
		}
		byTask[task.ID] = st
		st.capsule.TaskIDs = append(st.capsule.TaskIDs, task.ID)
		addAnchor(st, "task", task.ID, "recorded_anchor", "explicit_task_anchor")
		if task.Component != "" {
			knownEntities[task.Component] = true
			st.capsule.Components = append(st.capsule.Components, task.Component)
			addBasis(st, "contract_component_boundary")
			addAnchor(st, "component", task.Component, "recorded_anchor", "contract_component_boundary")
		}
		switch NormalizeTaskStatus(task.Status) {
		case "done":
			st.capsule.CompletedTasks++
		case "closed":
			st.capsule.ClosedTasks++
		case "blocked":
			st.capsule.BlockedTasks++
		case "open", "unknown":
			continue
		}
		st.capsule.State = "observed"
	}

	var unclassifiedWorkspaces []string
	sourceWorkspaces := slices.Clone(s.Workspaces)
	slices.SortFunc(sourceWorkspaces, func(a, b Workspace) int {
		if c := strings.Compare(a.ID, b.ID); c != 0 {
			return c
		}
		return strings.Compare(a.TaskID, b.TaskID)
	})
	for _, workspace := range sourceWorkspaces {
		if workspace.ID != "" {
			knownEntities[workspace.ID] = true
		}
		if st := byTask[workspace.TaskID]; st != nil {
			st.capsule.WorkspaceIDs = append(st.capsule.WorkspaceIDs, workspace.ID)
			st.capsule.State = "observed"
			addAnchor(st, "workspace", workspace.ID, "observed_evidence", "explicit_task_anchor")
		} else if workspace.ID != "" {
			unclassifiedWorkspaces = append(unclassifiedWorkspaces, workspace.ID)
		}
	}

	intentTitles := map[string][]string{}
	recordedIntentKnowledge := map[string]KnowledgeItem{}
	var unclassifiedObligations []string
	sourceKnowledge := slices.Clone(s.Knowledge)
	slices.SortFunc(sourceKnowledge, compareKnowledgeItems)
	for _, item := range sourceKnowledge {
		if item.ID != "" {
			knownEntities[item.ID] = true
		}
		switch item.Kind {
		case "obligation":
			st := byIntent[item.Provenance]
			if st == nil {
				st = byTask[item.Provenance]
			}
			if st != nil {
				st.capsule.ObligationIDs = append(st.capsule.ObligationIDs, item.ID)
				byObligation[item.ID] = st
				addBasis(st, "acceptance_obligation_link")
				addAnchor(st, "obligation", item.ID, "recorded_anchor", "acceptance_obligation_link")
				if isUnmetObligation(item) {
					st.hasUnmetObligation = true
				}
			} else if item.ID != "" {
				unclassifiedObligations = append(unclassifiedObligations, item.ID)
			}
		case "intent", "commitment":
			recordedIntentKnowledge[item.ID] = item
			if title := strings.TrimSpace(item.Title); title != "" && byIntent[item.ID] != nil {
				intentTitles[item.ID] = append(intentTitles[item.ID], title)
				st := byIntent[item.ID]
				st.capsule.CaptionClaims = append(st.capsule.CaptionClaims, CaptionClaim{
					Text:               title,
					Source:             "recorded_" + item.Kind,
					Authority:          CaptionAuthorityUntrusted,
					UpgradedConfidence: false,
				})
			}
		case "caption", "model_caption", "agent_caption", "summary":
			st := byIntent[item.Provenance]
			if st == nil {
				st = byTask[item.Provenance]
			}
			if st != nil {
				text := strings.TrimSpace(item.Title)
				if text == "" {
					text = strings.TrimSpace(item.Content)
				}
				if text != "" {
					st.capsule.CaptionClaims = append(st.capsule.CaptionClaims, CaptionClaim{
						Text:               text,
						Source:             item.Kind,
						Authority:          CaptionAuthorityUntrusted,
						ClaimedStatus:      strings.TrimSpace(item.Status),
						UpgradedConfidence: false,
					})
				}
			}
		}
	}

	sourceProofs := make([]*Proof, len(s.Proofs))
	for i := range s.Proofs {
		sourceProofs[i] = &s.Proofs[i]
	}
	slices.SortFunc(sourceProofs, func(a, b *Proof) int {
		if c := strings.Compare(a.ID, b.ID); c != 0 {
			return c
		}
		if c := strings.Compare(a.TargetRef, b.TargetRef); c != 0 {
			return c
		}
		return strings.Compare(a.Kind, b.Kind)
	})
	for _, proof := range sourceProofs {
		if proof.ID != "" {
			knownEntities[proof.ID] = true
		}
		taskGroup, intentGroup := byTask[proof.TargetRef], byIntent[proof.TargetRef]
		if proof.Kind == "approval" {
			doc.UnclassifiedProofs = append(doc.UnclassifiedProofs, proof.ID)
			continue
		}
		if taskGroup != nil && intentGroup != nil && taskGroup != intentGroup {
			doc.UnclassifiedProofs = append(doc.UnclassifiedProofs, proof.ID)
			addAnomaly(nil, AnomalyAmbiguousProofTarget, "medium", proof.ID, proof.TargetRef,
				fmt.Sprintf("proof target %q matches both task and intent capsules unambiguously; kept unclassified", proof.TargetRef),
				"unresolved_evidence")
			continue
		}
		st := taskGroup
		if st == nil {
			st = intentGroup
		}
		if st == nil {
			st = byObligation[proof.TargetRef]
		}
		if st == nil {
			doc.UnclassifiedProofs = append(doc.UnclassifiedProofs, proof.ID)
			continue
		}
		st.capsule.ProofIDs = append(st.capsule.ProofIDs, proof.ID)
		byProof[proof.ID] = st
		addBasis(st, "proof_linkage")
		addAnchor(st, "proof", proof.ID, "observed_evidence", "proof_linkage")
		if isCanonicalVerifiedProof(*proof) {
			st.verifiedProofs++
		}
		if isFailedOrStaleProof(*proof) {
			st.hasFailedOrStalePrf = true
		}
	}

	allObservedFiles := map[string]bool{}
	groupedFilesSet := map[string]bool{}
	ungroupedFilesSet := map[string]bool{}
	var unclassifiedUnknownEffects []UnknownEffectRecord

	sourceEvents := make([]*Event, len(s.Events))
	for i := range s.Events {
		sourceEvents[i] = &s.Events[i]
	}
	slices.SortFunc(sourceEvents, func(a, b *Event) int {
		if c := strings.Compare(a.EventID, b.EventID); c != 0 {
			return c
		}
		if a.Seq < b.Seq {
			return -1
		}
		if a.Seq > b.Seq {
			return 1
		}
		return 0
	})
	for _, event := range sourceEvents {
		st := byTask[event.TaskID]
		if st != nil {
			st.capsule.EventIDs = append(st.capsule.EventIDs, event.EventID)
			st.capsule.State = "observed"
		} else {
			doc.UnclassifiedEvents = append(doc.UnclassifiedEvents, event.EventID)
		}

		if st != nil {
			for _, key := range []string{"model_caption", "generated_caption", "agent_caption", "caption"} {
				for _, text := range extractPayloadStrings(event.Payload, key) {
					claimedStatus := ""
					if statuses := extractPayloadStrings(event.Payload, "caption_claimed_status", "claimed_status"); len(statuses) > 0 {
						claimedStatus = statuses[0]
					}
					st.capsule.CaptionClaims = append(st.capsule.CaptionClaims, CaptionClaim{
						Text:               text,
						Source:             "event:" + key,
						Authority:          CaptionAuthorityUntrusted,
						ClaimedStatus:      claimedStatus,
						UpgradedConfidence: false,
					})
				}
			}
		}

		effectVals := extractPayloadStrings(event.Payload, "effect", "unknown_effect")
		hasUnknownEventEffect := strings.Contains(strings.ToLower(event.Kind), "unknown_effect") || extractPayloadBool(event.Payload, "unknown_effect")
		effectLabel := ""
		for _, v := range effectVals {
			if isUnknownEffectValue(v, "") {
				hasUnknownEventEffect = true
				effectLabel = v
				break
			}
		}
		if hasUnknownEventEffect {
			if effectLabel == "" {
				effectLabel = "unknown_effect"
			}
			detail := strings.TrimSpace(event.Summary)
			if detail == "" {
				detail = "event reported an unknown or unclassified effect"
			}
			rec := UnknownEffectRecord{
				SourceKind: "event",
				SourceRef:  event.EventID,
				Effect:     effectLabel,
				Detail:     detail,
			}
			if st != nil {
				rec.CapsuleID = st.capsule.ID
				st.capsule.UnknownEffects = append(st.capsule.UnknownEffects, rec)
				addAnomaly(st, AnomalyUnknownEffect, "medium", event.EventID, effectLabel, detail, "unresolved_evidence")
			} else {
				unclassifiedUnknownEffects = append(unclassifiedUnknownEffects, rec)
				addAnomaly(nil, AnomalyUnknownEffect, "medium", event.EventID, effectLabel, detail, "unresolved_evidence")
			}
		}

		payloadFiles := extractPayloadStrings(event.Payload, "file", "file_path", "path", "files")
		payloadSymbols := extractPayloadStrings(event.Payload, "symbol", "symbols")
		for _, fp := range payloadFiles {
			allObservedFiles[fp] = true
			knownEntities[fp] = true
			if st != nil {
				st.capsule.Files = append(st.capsule.Files, fp)
				groupedFilesSet[fp] = true
				addBasis(st, "observed_file_symbol_relation")
				addAnchor(st, "file", fp, "observed_evidence", "observed_file_symbol_relation")
			} else {
				ungroupedFilesSet[fp] = true
			}
		}
		if st != nil {
			for _, sym := range payloadSymbols {
				knownEntities[sym] = true
				st.capsule.Symbols = append(st.capsule.Symbols, sym)
				addBasis(st, "observed_file_symbol_relation")
				addAnchor(st, "symbol", sym, "observed_evidence", "observed_file_symbol_relation")
			}
		}
	}

	componentOwners := map[string][]*capsuleBuildState{}
	for _, st := range states {
		for _, comp := range sortedCapsuleRefs(slices.Clone(st.capsule.Components)) {
			componentOwners[comp] = append(componentOwners[comp], st)
		}
	}
	uniqueComponentOwner := map[string]*capsuleBuildState{}
	for comp, owners := range componentOwners {
		if len(owners) == 1 {
			uniqueComponentOwner[comp] = owners[0]
		}
	}

	sourceRelations := slices.Clone(s.Relations)
	slices.SortFunc(sourceRelations, compareRelationEdges)

	fileRelationTargets := map[string][]*capsuleBuildState{}
	for _, rel := range sourceRelations {
		if isExplicitContradictionEdge(rel.Kind) {
			continue
		}
		switch strings.ToLower(strings.TrimSpace(rel.Kind)) {
		case "touches_file", "modifies_file", "defines_symbol", "implements_contract", "satisfies_obligation", "verifies", "belongs_to_component", "semantic_link":
			fromSt := resolveAnchorCapsule(rel.FromID, byTask, byIntent, byObligation, byProof)
			toSt := resolveAnchorCapsule(rel.ToID, byTask, byIntent, byObligation, byProof)
			if fromSt != nil && toSt == nil && rel.ToID != "" {
				fileRelationTargets[rel.ToID] = append(fileRelationTargets[rel.ToID], fromSt)
			} else if toSt != nil && fromSt == nil && rel.FromID != "" {
				fileRelationTargets[rel.FromID] = append(fileRelationTargets[rel.FromID], toSt)
			}
		}
	}

	sourceChanges := slices.Clone(s.ObservedChanges)
	slices.SortFunc(sourceChanges, compareObservedFileChanges)
	fileOwner := map[string]*capsuleBuildState{}
	symbolOwners := map[string][]*capsuleBuildState{}
	contractOwners := map[string][]*capsuleBuildState{}

	for _, ch := range sourceChanges {
		if ch.Path != "" {
			allObservedFiles[ch.Path] = true
			knownEntities[ch.Path] = true
		}
		if ch.Component != "" {
			knownEntities[ch.Component] = true
		}
		if ch.Contract != "" {
			knownEntities[ch.Contract] = true
		}
		for _, sym := range ch.Symbols {
			if sym != "" {
				knownEntities[sym] = true
			}
		}
		if ch.IntentAnchor != "" && byIntent[ch.IntentAnchor] == nil {
			if k, ok := recordedIntentKnowledge[ch.IntentAnchor]; ok {
				title := strings.TrimSpace(k.Title)
				if title == "" {
					title = "Intent " + strings.TrimPrefix(ch.IntentAnchor, "intent:")
				}
				st := newCapsuleState(title, ch.IntentAnchor, "intent", ch.IntentAnchor, "explicit_intent_anchor")
				st.capsule.State = "observed"
				byIntent[ch.IntentAnchor] = st
				if strings.TrimSpace(k.Title) != "" {
					intentTitles[ch.IntentAnchor] = append(intentTitles[ch.IntentAnchor], strings.TrimSpace(k.Title))
					st.capsule.CaptionClaims = append(st.capsule.CaptionClaims, CaptionClaim{
						Text:               strings.TrimSpace(k.Title),
						Source:             "recorded_" + k.Kind,
						Authority:          CaptionAuthorityUntrusted,
						UpgradedConfidence: false,
					})
				}
			}
		}
	}

	type fileObservationGroup struct {
		path               string
		changes            []ObservedFileChange
		explicitCandidates map[string]*capsuleBuildState
		explicitBases      map[string]bool
		danglingAnchors    map[string]bool
		components         map[string]bool
		contracts          map[string]bool
	}
	fileGroups := map[string]*fileObservationGroup{}
	var orderedPaths []string

	for _, ch := range sourceChanges {
		path := strings.TrimSpace(ch.Path)
		if path == "" {
			continue
		}
		fg := fileGroups[path]
		if fg == nil {
			fg = &fileObservationGroup{
				path:               path,
				explicitCandidates: map[string]*capsuleBuildState{},
				explicitBases:      map[string]bool{},
				danglingAnchors:    map[string]bool{},
				components:         map[string]bool{},
				contracts:          map[string]bool{},
			}
			fileGroups[path] = fg
			orderedPaths = append(orderedPaths, path)
		}
		fg.changes = append(fg.changes, ch)
		if ch.Component != "" {
			fg.components[ch.Component] = true
		}
		if ch.Contract != "" {
			fg.contracts[ch.Contract] = true
		}

		checkAnchor := func(anchorVal, anchorKind, basis string, lookup map[string]*capsuleBuildState) {
			if anchorVal == "" {
				return
			}
			if target := lookup[anchorVal]; target != nil {
				fg.explicitCandidates[target.capsule.ID] = target
				fg.explicitBases[basis] = true
			} else {
				fg.danglingAnchors[anchorKind+":"+anchorVal] = true
			}
		}

		checkAnchor(ch.TaskID, "task", "explicit_task_anchor", byTask)
		checkAnchor(ch.IntentAnchor, "intent", "explicit_intent_anchor", byIntent)
		checkAnchor(ch.ObligationID, "obligation", "acceptance_obligation_link", byObligation)
		checkAnchor(ch.ProofID, "proof", "proof_linkage", byProof)

		for _, relTarget := range fileRelationTargets[path] {
			fg.explicitCandidates[relTarget.capsule.ID] = relTarget
			fg.explicitBases["observed_file_symbol_relation"] = true
		}
		for _, sym := range ch.Symbols {
			for _, relTarget := range fileRelationTargets[sym] {
				fg.explicitCandidates[relTarget.capsule.ID] = relTarget
				fg.explicitBases["observed_file_symbol_relation"] = true
			}
		}
	}
	slices.Sort(orderedPaths)

	matchedByPath := map[string]*capsuleBuildState{}
	conflictedPath := map[string]bool{}
	for _, path := range orderedPaths {
		fg := fileGroups[path]
		if len(fg.explicitCandidates) > 1 {
			ids := make([]string, 0, len(fg.explicitCandidates))
			for cid := range fg.explicitCandidates {
				ids = append(ids, cid)
			}
			slices.Sort(ids)
			detail := fmt.Sprintf("observed file %q references conflicting capsule anchors (%s); preserved as ungrouped", path, strings.Join(ids, ", "))
			for _, cid := range ids {
				addAnomaly(fg.explicitCandidates[cid], AnomalyFalseSemanticRelation, "high", path, cid, detail, "observed_contradiction")
			}
			conflictedPath[path] = true
			delete(groupedFilesSet, path)
			ungroupedFilesSet[path] = true
			continue
		}
		if len(fg.explicitCandidates) == 1 {
			var matched *capsuleBuildState
			for _, st := range fg.explicitCandidates {
				matched = st
			}
			matchedByPath[path] = matched
			for basis := range fg.explicitBases {
				addBasis(matched, basis)
			}
			addBasis(matched, "observed_file_symbol_relation")
			for ctr := range fg.contracts {
				contractOwners[ctr] = append(contractOwners[ctr], matched)
			}
		} else if len(fg.danglingAnchors) > 0 {
			dangling := sortedMapKeys(fg.danglingAnchors)
			addAnomaly(nil, AnomalyFalseSemanticRelation, "medium", path, strings.Join(dangling, ","),
				fmt.Sprintf("observed file %q references unobserved anchor(s): %s; preserved as ungrouped", path, strings.Join(dangling, ", ")),
				"unresolved_evidence")
			conflictedPath[path] = true
			delete(groupedFilesSet, path)
			ungroupedFilesSet[path] = true
		}
	}

	uniqueContractOwner := map[string]*capsuleBuildState{}
	for ctr, owners := range contractOwners {
		dedup := uniqueCapsuleStates(owners)
		if len(dedup) == 1 {
			uniqueContractOwner[ctr] = dedup[0]
		}
	}

	for _, path := range orderedPaths {
		fg := fileGroups[path]
		matched := matchedByPath[path]
		if matched == nil && !conflictedPath[path] {
			boundaryCandidates := map[string]*capsuleBuildState{}
			for ctr := range fg.contracts {
				if owner := uniqueContractOwner[ctr]; owner != nil {
					boundaryCandidates[owner.capsule.ID] = owner
				}
			}
			if len(boundaryCandidates) == 0 {
				for comp := range fg.components {
					if owner := uniqueComponentOwner[comp]; owner != nil {
						boundaryCandidates[owner.capsule.ID] = owner
					}
				}
			}
			if len(boundaryCandidates) == 1 {
				for _, owner := range boundaryCandidates {
					matched = owner
				}
				matchedByPath[path] = matched
				addBasis(matched, "contract_component_boundary")
				addBasis(matched, "observed_file_symbol_relation")
			} else if len(boundaryCandidates) > 1 {
				ids := make([]string, 0, len(boundaryCandidates))
				for cid := range boundaryCandidates {
					ids = append(ids, cid)
				}
				slices.Sort(ids)
				detail := fmt.Sprintf("observed file %q matches multiple boundary capsules (%s); preserved as ungrouped", path, strings.Join(ids, ", "))
				for _, cid := range ids {
					addAnomaly(boundaryCandidates[cid], AnomalyAmbiguousFileLinkage, "medium", path, cid, detail, "unresolved_evidence")
				}
				ungroupedFilesSet[path] = true
			} else {
				ungroupedFilesSet[path] = true
			}
		}

		if matched != nil {
			matched.capsule.Files = append(matched.capsule.Files, path)
			matched.capsule.State = "observed"
			groupedFilesSet[path] = true
			delete(ungroupedFilesSet, path)
			fileOwner[path] = matched
			addAnchor(matched, "file", path, "observed_evidence", "observed_file_symbol_relation")
		}

		for _, ch := range fg.changes {
			if matched != nil {
				if ch.Component != "" {
					matched.capsule.Components = append(matched.capsule.Components, ch.Component)
					addBasis(matched, "contract_component_boundary")
					addAnchor(matched, "component", ch.Component, "recorded_anchor", "contract_component_boundary")
				}
				if ch.Contract != "" {
					matched.capsule.Contracts = append(matched.capsule.Contracts, ch.Contract)
					contractOwners[ch.Contract] = append(contractOwners[ch.Contract], matched)
					addBasis(matched, "contract_component_boundary")
					addAnchor(matched, "contract", ch.Contract, "recorded_anchor", "contract_component_boundary")
				}
				for _, sym := range sortedCapsuleRefs(slices.Clone(ch.Symbols)) {
					if sym == "" {
						continue
					}
					matched.capsule.Symbols = append(matched.capsule.Symbols, sym)
					symbolOwners[sym] = append(symbolOwners[sym], matched)
					addAnchor(matched, "symbol", sym, "observed_evidence", "observed_file_symbol_relation")
				}
			}

			if isUnknownEffectValue(ch.Effect, ch.ChangeKind) {
				eff := strings.TrimSpace(ch.Effect)
				if eff == "" {
					eff = "unknown"
				}
				detail := fmt.Sprintf("observed change on %q has %s effect", path, eff)
				rec := UnknownEffectRecord{
					SourceKind: "file_change",
					SourceRef:  path,
					Path:       path,
					Effect:     eff,
					Detail:     detail,
				}
				if matched != nil {
					rec.CapsuleID = matched.capsule.ID
					matched.capsule.UnknownEffects = append(matched.capsule.UnknownEffects, rec)
					addAnomaly(matched, AnomalyUnknownEffect, "medium", path, eff, detail, "unresolved_evidence")
				} else {
					unclassifiedUnknownEffects = append(unclassifiedUnknownEffects, rec)
					addAnomaly(nil, AnomalyUnknownEffect, "medium", path, eff, detail, "unresolved_evidence")
				}
			}

			if captionText := strings.TrimSpace(ch.Caption); captionText != "" {
				src := strings.TrimSpace(ch.CaptionSource)
				if src == "" {
					src = "file_change"
				}
				claim := CaptionClaim{
					Text:               captionText,
					Source:             src,
					Authority:          CaptionAuthorityUntrusted,
					ClaimedStatus:      strings.TrimSpace(ch.CaptionClaimedStatus),
					UpgradedConfidence: false,
				}
				if matched != nil {
					matched.capsule.CaptionClaims = append(matched.capsule.CaptionClaims, claim)
				} else if isOptimisticVerificationClaim(claim) {
					addAnomaly(nil, AnomalyUntrustedCaptionConfidence, "high", path, src,
						fmt.Sprintf("untrusted caption on ungrouped file %q claims verification/completion without supporting proof", path),
						CaptionAuthorityUntrusted)
				}
			}
		}
	}

	for fp := range groupedFilesSet {
		delete(ungroupedFilesSet, fp)
	}

	uniqueSymbolOwner := map[string]*capsuleBuildState{}
	for sym, owners := range symbolOwners {
		dedup := uniqueCapsuleStates(owners)
		if len(dedup) == 1 {
			uniqueSymbolOwner[sym] = dedup[0]
		}
	}
	for ctr, owners := range contractOwners {
		dedup := uniqueCapsuleStates(owners)
		if len(dedup) == 1 {
			uniqueContractOwner[ctr] = dedup[0]
		} else {
			delete(uniqueContractOwner, ctr)
		}
	}

	resolveEntityCapsule := func(id string) *capsuleBuildState {
		if st := resolveAnchorCapsule(id, byTask, byIntent, byObligation, byProof); st != nil {
			return st
		}
		if st := fileOwner[id]; st != nil {
			return st
		}
		if st := uniqueSymbolOwner[id]; st != nil {
			return st
		}
		if st := uniqueContractOwner[id]; st != nil {
			return st
		}
		if st := uniqueComponentOwner[id]; st != nil {
			return st
		}
		return nil
	}

	for _, rel := range sourceRelations {
		if rel.FromID == "" && rel.ToID == "" {
			continue
		}
		if !isSemanticRelationKind(rel.Kind) {
			continue
		}
		fromKnown := knownEntities[rel.FromID]
		toKnown := knownEntities[rel.ToID]
		fromSt := resolveEntityCapsule(rel.FromID)
		toSt := resolveEntityCapsule(rel.ToID)

		if isExplicitContradictionEdge(rel.Kind) {
			detail := fmt.Sprintf("recorded contradiction relation (%s) between %q and %q", rel.Kind, rel.FromID, rel.ToID)
			if fromSt != nil {
				addAnomaly(fromSt, AnomalyFalseSemanticRelation, "high", rel.FromID, rel.ToID, detail, "observed_contradiction")
			}
			if toSt != nil && toSt != fromSt {
				addAnomaly(toSt, AnomalyFalseSemanticRelation, "high", rel.FromID, rel.ToID, detail, "observed_contradiction")
			}
			if fromSt == nil && toSt == nil {
				addAnomaly(nil, AnomalyFalseSemanticRelation, "high", rel.FromID, rel.ToID, detail, "observed_contradiction")
			}
			continue
		}

		if !fromKnown || !toKnown {
			detail := fmt.Sprintf("false semantic relation (%s) references unobserved entity (%q -> %q)", rel.Kind, rel.FromID, rel.ToID)
			targetSt := fromSt
			if targetSt == nil {
				targetSt = toSt
			}
			addAnomaly(targetSt, AnomalyFalseSemanticRelation, "medium", rel.FromID, rel.ToID, detail, "observed_contradiction")
			continue
		}

		if fromSt != nil && toSt != nil && fromSt != toSt {
			detail := fmt.Sprintf("false semantic relation (%s) links %q and %q across distinct capsules (%s vs %s)",
				rel.Kind, rel.FromID, rel.ToID, fromSt.capsule.ID, toSt.capsule.ID)
			addAnomaly(fromSt, AnomalyFalseSemanticRelation, "high", rel.FromID, rel.ToID, detail, "observed_contradiction")
			addAnomaly(toSt, AnomalyFalseSemanticRelation, "high", rel.FromID, rel.ToID, detail, "observed_contradiction")
		}
	}

	totalContradictions := 0
	totalUnknownEffects := len(unclassifiedUnknownEffects)
	groupedTasks := 0
	groupedEvents := 0
	groupedProofs := 0

	captionIdx := newCaptionSnapshotIndex(s, doc.Observation)
	for _, st := range states {
		capsule := st.capsule
		titles := sortedCapsuleRefs(intentTitles[capsule.IntentAnchor])
		if len(titles) == 1 {
			capsule.Title = titles[0]
			capsule.ClaimCaption = titles[0]
		} else if len(titles) > 1 || len(capsule.TaskIDs) > 1 {
			capsule.Title = "Intent " + strings.TrimPrefix(capsule.IntentAnchor, "intent:")
			capsule.RecordedCaptions = titles
		} else if capsule.Title == "" && len(capsule.TaskIDs) > 0 {
			capsule.Title = capsule.TaskIDs[0]
		}

		if len(capsule.TaskIDs) > 0 {
			if capsule.ClosedTasks == len(capsule.TaskIDs) {
				capsule.State = "closed"
			} else if capsule.CompletedTasks+capsule.ClosedTasks == len(capsule.TaskIDs) {
				capsule.State = "evidence_pending"
			}
		}
		if s.Source.Freshness == "stale" {
			capsule.State = "stale"
		}

		capsule.CaptionClaims = sortCaptionClaims(capsule.CaptionClaims)
		distinctTexts := map[string]bool{}
		distinctSources := map[string]bool{}
		for _, claim := range capsule.CaptionClaims {
			distinctTexts[claim.Text] = true
			distinctSources[claim.Source] = true
		}
		if len(distinctTexts) > 1 {
			captions := sortedMapKeys(distinctTexts)
			sources := sortedMapKeys(distinctSources)
			reason := "conflicting untrusted captions recorded for the same capsule"
			capsule.Contradictions = append(capsule.Contradictions, ClusteringCaptionContradiction{
				CapsuleID:    capsule.ID,
				IntentAnchor: capsule.IntentAnchor,
				Captions:     captions,
				Sources:      sources,
				Reason:       reason,
			})
			addAnomaly(st, AnomalyContradictoryCaption, "medium", capsule.ID, capsule.IntentAnchor,
				fmt.Sprintf("%d differing untrusted captions recorded (%s)", len(captions), strings.Join(captions, " | ")),
				CaptionAuthorityUntrusted)
		} else if capsule.ClaimCaption == "" && len(capsule.CaptionClaims) == 1 {
			capsule.ClaimCaption = capsule.CaptionClaims[0].Text
		}

		capsuleCanonicallyVerified := st.verifiedProofs > 0 &&
			!st.hasFailedOrStalePrf &&
			!st.hasUnmetObligation &&
			capsule.BlockedTasks == 0 &&
			len(capsule.UnknownEffects) == 0 &&
			s.Source.Freshness != "stale" &&
			s.Source.Freshness != "degraded"

		for _, claim := range capsule.CaptionClaims {
			if isOptimisticVerificationClaim(claim) && !capsuleCanonicallyVerified {
				detail := fmt.Sprintf("untrusted %s caption asserts verification/completion (%q) without canonical supporting proof; confidence not upgraded",
					claim.Source, claim.Text)
				addAnomaly(st, AnomalyUntrustedCaptionConfidence, "high", capsule.ID, claim.Source, detail, CaptionAuthorityUntrusted)
				capsule.Contradictions = append(capsule.Contradictions, ClusteringCaptionContradiction{
					CapsuleID:    capsule.ID,
					IntentAnchor: capsule.IntentAnchor,
					Captions:     []string{claim.Text},
					Sources:      []string{claim.Source},
					Reason:       "untrusted caption contradicts observed verification state",
				})
			}
		}

		capsule.Components = sortedCapsuleRefs(capsule.Components)
		capsule.Contracts = sortedCapsuleRefs(capsule.Contracts)
		capsule.Files = sortedCapsuleRefs(capsule.Files)
		capsule.Symbols = sortedCapsuleRefs(capsule.Symbols)
		capsule.EventIDs = sortedCapsuleRefs(capsule.EventIDs)
		capsule.ProofIDs = sortedCapsuleRefs(capsule.ProofIDs)
		capsule.ObligationIDs = sortedCapsuleRefs(capsule.ObligationIDs)
		capsule.WorkspaceIDs = sortedCapsuleRefs(capsule.WorkspaceIDs)
		capsule.TaskIDs = sortedCapsuleRefs(capsule.TaskIDs)
		capsule.GroupingBasis = sortedMapKeys(st.basisSet)
		if capsule.GroupingBasis == nil {
			capsule.GroupingBasis = []string{}
		}
		capsule.SupportingAnchors = sortSupportingAnchors(capsule.SupportingAnchors)
		capsule.SemanticAnomalies = sortAnomalies(capsule.SemanticAnomalies)
		if len(capsule.SemanticAnomalies) == 0 {
			capsule.SemanticAnomalies = nil
		}
		capsule.Contradictions = sortContradictions(capsule.Contradictions)
		capsule.UnknownEffects = sortUnknownEffects(capsule.UnknownEffects)

		var affected []string
		affected = append(affected, capsule.Contracts...)
		affected = append(affected, capsule.Components...)
		affected = append(affected, capsule.Symbols...)
		capsule.AffectedBehavior = sortedCapsuleRefs(affected)

		switch {
		case s.Source.Freshness == "stale" || s.Source.Freshness == "degraded":
			capsule.CoverageIndicator = CapsuleCoverageStale
		case capsuleCanonicallyVerified && len(capsule.SemanticAnomalies) == 0 && len(capsule.Contradictions) == 0:
			capsule.CoverageIndicator = CapsuleCoverageVerified
		case len(capsule.ProofIDs) > 0 || len(capsule.ObligationIDs) > 0:
			capsule.CoverageIndicator = CapsuleCoverageEvidenceWithGaps
		default:
			capsule.CoverageIndicator = CapsuleCoverageClaimsOnly
		}

		groupedTasks += len(capsule.TaskIDs)
		groupedEvents += len(capsule.EventIDs)
		groupedProofs += len(capsule.ProofIDs)
		totalContradictions += len(capsule.Contradictions)
		totalUnknownEffects += len(capsule.UnknownEffects)
		capsule.Caption = buildCapsuleCaption(*capsule, captionIdx)
	}

	groups := make([]*EvolutionCapsule, 0, len(states))
	for _, st := range states {
		groups = append(groups, st.capsule)
	}
	var prevContracts map[string]*EvolutionCapsuleContract
	var prevBaseline CapsuleBaseline
	if opts.Previous != nil {
		prevContracts = make(map[string]*EvolutionCapsuleContract, len(opts.Previous.Items))
		for _, prev := range opts.Previous.Items {
			if prev.Contract != nil {
				prevContracts[prev.ID] = prev.Contract
			}
		}
		prevBaseline = CapsuleBaseline{
			Ref:     opts.Previous.Observation.BaselineRef,
			Commit:  opts.Previous.Observation.BaselineCommit,
			TreeSHA: opts.Previous.Observation.BaselineTree,
		}
	}
	baseRef, baseCommit, baseTree, contracts := buildEvolutionCapsuleContracts(s, groups, opts, prevContracts, prevBaseline, captionIdx)
	doc.Observation.BaselineRef = baseRef
	doc.Observation.BaselineCommit = baseCommit
	doc.Observation.BaselineTree = baseTree

	for _, capsule := range groups {
		capsule.Contract = contracts[capsule.ID]
		doc.Items = append(doc.Items, *capsule)
	}

	slices.SortFunc(doc.Items, func(a, b EvolutionCapsule) int {

		if a.BlockedTasks != b.BlockedTasks {
			return b.BlockedTasks - a.BlockedTasks
		}
		return strings.Compare(a.ID, b.ID)
	})

	doc.UnclassifiedEvents = sortedCapsuleRefs(doc.UnclassifiedEvents)
	doc.UnclassifiedProofs = sortedCapsuleRefs(doc.UnclassifiedProofs)
	doc.UnclassifiedCaption = buildUnclassifiedCaption(doc, captionIdx)
	doc.UngroupedFiles = sortedMapKeys(ungroupedFilesSet)
	if doc.UngroupedFiles == nil {
		doc.UngroupedFiles = []string{}
	}
	doc.UngroupedEvents = slices.Clone(doc.UnclassifiedEvents)
	unclassifiedObligations = sortedCapsuleRefs(unclassifiedObligations)
	unclassifiedWorkspaces = sortedCapsuleRefs(unclassifiedWorkspaces)
	unclassifiedUnknownEffects = sortUnknownEffects(unclassifiedUnknownEffects)
	doc.Anomalies = sortAnomalies(doc.Anomalies)

	doc.UnclassifiedActivity = UnclassifiedActivity{
		EventIDs:        slices.Clone(doc.UnclassifiedEvents),
		ProofIDs:        slices.Clone(doc.UnclassifiedProofs),
		UngroupedFiles:  slices.Clone(doc.UngroupedFiles),
		UngroupedEvents: slices.Clone(doc.UngroupedEvents),
		ObligationIDs:   unclassifiedObligations,
		WorkspaceIDs:    unclassifiedWorkspaces,
		UnknownEffects:  unclassifiedUnknownEffects,
	}
	doc.UnclassifiedActivity.TotalCount = len(doc.UnclassifiedEvents) +
		len(doc.UnclassifiedProofs) +
		len(doc.UngroupedFiles) +
		len(unclassifiedObligations) +
		len(unclassifiedWorkspaces) +
		len(unclassifiedUnknownEffects)
	doc.UnclassifiedCount = doc.UnclassifiedActivity.TotalCount

	coverageStatus := "partial"
	switch {
	case len(s.Tasks) == 0 && len(allObservedFiles) == 0 && len(s.Events) == 0 && len(s.Proofs) == 0:
		coverageStatus = "empty"
	case len(doc.Items) == 0 && doc.UnclassifiedCount > 0:
		coverageStatus = "unclassified_only"
	case doc.UnclassifiedCount == 0 && len(doc.Anomalies) == 0 && totalUnknownEffects == 0:
		coverageStatus = "full"
	}

	doc.CoverageIndicator = CapsuleCoverageIndicator{
		Status:              coverageStatus,
		GroupedTasks:        groupedTasks,
		TotalTasks:          len(s.Tasks),
		GroupedFiles:        len(groupedFilesSet),
		UngroupedFiles:      len(doc.UngroupedFiles),
		TotalFiles:          len(allObservedFiles),
		GroupedEvents:       groupedEvents,
		UnclassifiedEvents:  len(doc.UnclassifiedEvents),
		GroupedProofs:       groupedProofs,
		UnclassifiedProofs:  len(doc.UnclassifiedProofs),
		AnomaliesTotal:      len(doc.Anomalies),
		UnknownEffectsTotal: totalUnknownEffects,
		ContradictionsTotal: totalContradictions,
	}

	s.Capsules = doc
}

func resolveAnchorCapsule(id string, byTask, byIntent, byObligation, byProof map[string]*capsuleBuildState) *capsuleBuildState {
	if id == "" {
		return nil
	}
	taskSt, intentSt := byTask[id], byIntent[id]
	if taskSt != nil && intentSt != nil && taskSt != intentSt {
		return nil
	}
	if taskSt != nil {
		return taskSt
	}
	if intentSt != nil {
		return intentSt
	}
	if oblSt := byObligation[id]; oblSt != nil {
		return oblSt
	}
	return byProof[id]
}

func uniqueCapsuleStates(list []*capsuleBuildState) []*capsuleBuildState {
	seen := map[string]bool{}
	out := make([]*capsuleBuildState, 0, len(list))
	for _, st := range list {
		if st == nil || seen[st.capsule.ID] {
			continue
		}
		seen[st.capsule.ID] = true
		out = append(out, st)
	}
	return out
}

func sortedCapsuleRefs(ids []string) []string {
	slices.Sort(ids)
	return slices.Compact(ids)
}
