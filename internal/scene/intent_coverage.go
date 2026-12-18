package scene

import (
	"encoding/json"
	"fmt"
	"slices"
	"strings"

	"github.com/DecapodLabs/darkmatter/internal/snapshot"
)

func BuildSceneIntentCoverage(s Scene) *snapshot.IntentCoverageProjection {
	observedHead := strings.TrimSpace(s.Source.ObservedHeadSHA)
	baseSHA := ""
	var disclosures []string
	windowBounded := false
	incompleteDenominators := false

	for _, col := range s.Collections {
		if col.Truncated || col.Coverage == CoverageTruncated {
			windowBounded = true
			if col.Table == "obligations" || col.Table == "obligation_edges" ||
				col.Table == "proof_events" || col.Table == "claims" ||
				col.Table == "task_verification" || col.Table == "tasks" {
				incompleteDenominators = true
			}
			disclosures = append(disclosures, fmt.Sprintf("Table %s truncated (%d of %d rows observed).", col.Table, col.ReturnedRows, col.TotalRows))
		}
	}

	staleSource := s.Source.Coverage == CoverageStale || s.Source.Coverage == CoveragePartial
	if s.Source.Coverage == CoverageDenied {
		incompleteDenominators = true
		disclosures = append(disclosures, "Scene observation denied: "+s.Source.Notice)
	} else if s.Source.Coverage == CoverageMissing {
		incompleteDenominators = true
		disclosures = append(disclosures, "Scene SQLite database missing: "+s.Source.Notice)
	} else if staleSource {
		disclosures = append(disclosures, fmt.Sprintf("Scene observation coverage is %s; proof freshness cannot be assumed.", s.Source.Coverage))
	}

	freshness := string(s.Source.Coverage)
	if s.Source.Coverage == CoverageObserved {
		freshness = "live"
	}
	if s.Source.Mode == "fixture" {
		freshness = "fixture"
	}

	proj := &snapshot.IntentCoverageProjection{
		SchemaVersion: snapshot.IntentCoverageSchema,
		ReadOnly:      true,
		Observation: snapshot.IntentCoverageObservation{
			Repository:             s.Source.RepositoryName,
			RepoScope:              s.Source.RepoScope,
			Branch:                 s.Source.Branch,
			ObservedHead:           observedHead,
			BaseSHA:                baseSHA,
			Watermark:              s.Source.SnapshotID,
			ObservedAt:             s.ObservedAt,
			Freshness:              freshness,
			SourceMode:             s.Source.Mode,
			WindowBounded:          windowBounded,
			IncompleteDenominators: incompleteDenominators,
			Disclosures:            disclosures,
		},
		IntentProvenance: snapshot.IntentProvenance{
			SupersededIntents:      []snapshot.IntentRevisionRef{},
			MaterialDecisions:      []snapshot.MaterialDecisionRef{},
			ChangingConstraints:    []snapshot.ConstraintRef{},
			OriginInferredFromTask: false,
		},
		Graph: snapshot.IntentCoverageGraph{
			Roots:                []string{},
			Nodes:                []snapshot.IntentCoverageNode{},
			Edges:                []snapshot.IntentCoverageEdge{},
			Cycles:               []snapshot.IntentCoverageCycle{},
			UnresolvedReferences: []snapshot.UnresolvedReference{},
		},
		Obligations: []snapshot.ObligationCoverageRow{},
		UnmappedEffects: snapshot.UnmappedEffectsSummary{
			UnclassifiedTaskIDs:     []string{},
			UnclassifiedArtifactIDs: []string{},
			UnclassifiedProofIDs:    []string{},
			UnclassifiedEventIDs:    []string{},
		},
	}

	for _, art := range s.NonDBArtifacts {
		if art.ArtifactID == "governance.json" {
			if art.BaseSHA != "" {
				proj.Observation.BaseSHA = art.BaseSHA
			}
			if art.Metadata != nil {
				if v, ok := art.Metadata["original_intent"].(string); ok && strings.TrimSpace(v) != "" {
					proj.IntentProvenance.OriginalIntent = strings.TrimSpace(v)
				}
				if v, ok := art.Metadata["accepted_intent"].(string); ok && strings.TrimSpace(v) != "" {
					proj.IntentProvenance.AcceptedIntent = strings.TrimSpace(v)
				}
				if v, ok := art.Metadata["intent_revision"].(string); ok && strings.TrimSpace(v) != "" {
					proj.IntentProvenance.IntentRevision = strings.TrimSpace(v)
				}
			}
		}
	}

	byCanonical := map[string]SceneEntity{}
	obligations := []SceneEntity{}
	tasksByID := map[string]SceneEntity{}
	tasksByIntent := map[string][]SceneEntity{}
	claimsByID := map[string]SceneEntity{}
	proofEventsByClaim := map[string][]SceneEntity{}
	healthByClaim := map[string]SceneEntity{}
	taskVerByTask := map[string][]SceneEntity{}
	bindingsByTask := map[string][]SceneEntity{}
	witnessesByTask := map[string][]SceneEntity{}
	decisionsByID := map[string]SceneEntity{}
	approvals := []SceneEntity{}
	intentsByID := map[string]SceneEntity{}

	for _, e := range s.Entities {
		byCanonical[e.CanonicalID] = e
		switch e.Key.Kind {
		case "obligation":
			obligations = append(obligations, e)
		case "task":
			tasksByID[e.Key.ID] = e
			if e.TaskCustody != nil && strings.TrimSpace(e.TaskCustody.IntentAnchor) != "" {
				anchor := strings.TrimSpace(e.TaskCustody.IntentAnchor)
				tasksByIntent[anchor] = append(tasksByIntent[anchor], e)
			}
		case "claim":
			claimsByID[e.Key.ID] = e
		case "proof_event":
			if cid := fieldStr(e.Fields, "claim_id"); cid != "" {
				proofEventsByClaim[cid] = append(proofEventsByClaim[cid], e)
			}
		case "health_cache":
			if cid := fieldStr(e.Fields, "claim_id"); cid != "" {
				healthByClaim[cid] = e
			} else if e.Key.ID != "" {
				healthByClaim[e.Key.ID] = e
			}
		case "task_verification":
			tid := fieldStr(e.Fields, "todo_id")
			if tid == "" {
				tid = e.Key.ID
			}
			taskVerByTask[tid] = append(taskVerByTask[tid], e)
		case "authoring_binding":
			if tid := fieldStr(e.Fields, "task_id"); tid != "" {
				bindingsByTask[tid] = append(bindingsByTask[tid], e)
			}
		case "action_witness":
			if tid := fieldStr(e.Fields, "task_id"); tid != "" {
				witnessesByTask[tid] = append(witnessesByTask[tid], e)
			} else if tid := fieldStr(e.Fields, "todo_id"); tid != "" {
				witnessesByTask[tid] = append(witnessesByTask[tid], e)
			}
		case "decision":
			decisionsByID[e.Key.ID] = e
			st := normalizeSceneDecisionStatus(e.EpistemicState, e.EpistemicFlags)
			proj.IntentProvenance.MaterialDecisions = append(proj.IntentProvenance.MaterialDecisions, snapshot.MaterialDecisionRef{
				ID:                  e.Key.ID,
				Title:               e.Label,
				Rationale:           fieldStr(e.Fields, "rationale"),
				Status:              st,
				RecordedScope:       e.Subtitle,
				LinkedObligationIDs: []string{},
				Provenance:          e.Provenance.SourceLocation,
				UpdatedAt:           firstNonEmptyScene(e.UpdatedAt, e.CreatedAt),
			})
		case "risk_zone":
			proj.IntentProvenance.ChangingConstraints = append(proj.IntentProvenance.ChangingConstraints, snapshot.ConstraintRef{
				ID:         e.Key.ID,
				Title:      e.Label,
				Kind:       "risk_zone",
				Status:     e.EpistemicState,
				Detail:     fieldStr(e.Fields, "description"),
				Provenance: e.Provenance.SourceLocation,
				UpdatedAt:  firstNonEmptyScene(e.UpdatedAt, e.CreatedAt),
			})
		case "living_spec":
			if strings.EqualFold(e.Key.ID, "INTENT.md") {
				intentsByID[e.Key.ID] = e
			}
		case "approval":
			approvals = append(approvals, e)
		}
	}

	outEdges := map[string][]SceneEdge{}
	inEdges := map[string][]SceneEdge{}
	for _, ed := range s.Edges {
		outEdges[ed.FromCanonicalID] = append(outEdges[ed.FromCanonicalID], ed)
		inEdges[ed.ToCanonicalID] = append(inEdges[ed.ToCanonicalID], ed)
	}

	nodeMap := map[string]snapshot.IntentCoverageNode{}
	addNode := func(n snapshot.IntentCoverageNode) {
		if n.ID == "" {
			return
		}
		if _, exists := nodeMap[n.ID]; !exists {
			nodeMap[n.ID] = n
		}
	}
	edgeSeen := map[string]bool{}
	addEdge := func(e snapshot.IntentCoverageEdge) {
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

	for _, d := range decisionsByID {
		addNode(snapshot.IntentCoverageNode{
			ID:               d.Key.ID,
			CanonicalID:      d.CanonicalID,
			Kind:             "decision",
			Title:            d.Label,
			EpistemicRole:    "accepted",
			RequirementLevel: "advisory",
			RecordedStatus:   normalizeSceneDecisionStatus(d.EpistemicState, d.EpistemicFlags),
			Provenance:       d.Provenance.SourceLocation,
			UpdatedAt:        firstNonEmptyScene(d.UpdatedAt, d.CreatedAt),
		})
	}

	slices.SortFunc(obligations, func(a, b SceneEntity) int {
		return strings.Compare(a.Key.ID, b.Key.ID)
	})

	mappedTasks := map[string]bool{}
	mappedArtifacts := map[string]bool{}
	mappedProofs := map[string]bool{}
	decisionLinks := map[string][]string{}
	rows := make([]snapshot.ObligationCoverageRow, 0, len(obligations))
	dupReceiptsIgnored := 0

	for _, obl := range obligations {
		intentRef := strings.TrimSpace(fieldStr(obl.Fields, "intent_ref"))
		riskTier := strings.TrimSpace(fieldStr(obl.Fields, "risk_tier"))
		commitRoot := strings.TrimSpace(fieldStr(obl.Fields, "state_commit_root"))
		if commitRoot == "" && obl.CandidateBinding != nil {
			commitRoot = strings.TrimSpace(obl.CandidateBinding.CandidateSHA)
		}
		reqLevel := "required"
		if strings.Contains(strings.ToLower(riskTier+" "+obl.Label), "advisory") ||
			strings.Contains(strings.ToLower(riskTier+" "+obl.Label), "optional") {
			reqLevel = "advisory"
		}

		var matchesHead *bool
		if obl.CandidateBinding != nil && obl.CandidateBinding.MatchesHeadSHA != nil {
			m := *obl.CandidateBinding.MatchesHeadSHA
			matchesHead = &m
		} else if commitRoot != "" && observedHead != "" {
			m := strings.EqualFold(commitRoot, observedHead)
			matchesHead = &m
		}

		row := snapshot.ObligationCoverageRow{
			ID:                       obl.Key.ID,
			CanonicalID:              obl.CanonicalID,
			Title:                    obl.Label,
			Content:                  obl.Subtitle,
			IntentRef:                intentRef,
			RiskTier:                 riskTier,
			RecordedStatus:           firstNonEmptyScene(obl.EpistemicState, "unknown"),
			UpdatedAt:                firstNonEmptyScene(obl.UpdatedAt, obl.CreatedAt),
			RequirementLevel:         reqLevel,
			StateCommitRoot:          commitRoot,
			MatchesObservedHead:      matchesHead,
			GapStates:                []string{},
			GapReasons:               []string{},
			LinkedDecisionIDs:        []string{},
			LinkedCapsuleIDs:         []string{},
			LinkedTaskIDs:            []string{},
			LinkedArtifacts:          []snapshot.CoverageArtifactRef{},
			RequiredChecks:           []snapshot.RequiredCheckCoverage{},
			Receipts:                 []snapshot.CoverageReceiptRef{},
			Captions:                 []snapshot.CoverageCaptionRef{},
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

		if matchesHead != nil && !*matchesHead {
			addGap(snapshot.CoverageStateStale, fmt.Sprintf("Obligation state_commit_root %s does not match observed HEAD %s.", shortSHA(commitRoot), shortSHA(observedHead)))
		}
		if slices.Contains(obl.EpistemicFlags, "candidate_sha_mismatch") {
			addGap(snapshot.CoverageStateStale, "Obligation carries candidate_sha_mismatch flag against observed HEAD.")
		}

		hasResolvedIntent := false
		linkedTasks := map[string]SceneEntity{}
		if intentRef != "" {
			if matchedTasks, ok := tasksByIntent[intentRef]; ok && len(matchedTasks) > 0 {
				hasResolvedIntent = true
				row.AcceptedIntentID = intentRef
				addNode(snapshot.IntentCoverageNode{
					ID:               intentRef,
					CanonicalID:      "intent::" + intentRef,
					Kind:             "intent",
					Title:            intentRef,
					EpistemicRole:    "accepted",
					RequirementLevel: "required",
					RecordedStatus:   "referenced",
					Provenance:       "obligations.intent_ref",
				})
				addEdge(snapshot.IntentCoverageEdge{
					FromID:        intentRef,
					ToID:          obl.Key.ID,
					Kind:          "originates_obligation",
					RelationClass: "recorded_link",
					Required:      reqLevel == "required",
					Resolved:      true,
				})
				for _, t := range matchedTasks {
					linkedTasks[t.Key.ID] = t
				}
			}
		}

		resolvedEdgeCount := 0
		handleEdge := func(ed SceneEdge, direction string) {
			targetCID := ed.ToCanonicalID
			targetKey := ed.ToKey
			fromID, toID := obl.Key.ID, targetKey.ID
			if direction == "in" {
				targetCID = ed.FromCanonicalID
				targetKey = ed.FromKey
				fromID, toID = targetKey.ID, obl.Key.ID
			}
			targetEnt, exists := byCanonical[targetCID]
			if !exists || !ed.Resolved {
				row.UnresolvedRefs = appendUniqueSceneStr(row.UnresolvedRefs, targetKey.ID)
				addGap(snapshot.CoverageStateUnresolvedRef, fmt.Sprintf("Edge %s references unobserved entity %s.", ed.EdgeKind, targetKey.ID))
				unresID := "unresolved:" + targetKey.ID
				addNode(snapshot.IntentCoverageNode{
					ID:               unresID,
					CanonicalID:      "unresolved_reference::" + targetKey.ID,
					Kind:             "unresolved_reference",
					Title:            targetKey.ID,
					EpistemicRole:    "unresolved",
					RequirementLevel: "unknown",
					CoverageState:    snapshot.CoverageStateUnresolvedRef,
					Provenance:       ed.EdgeKind,
				})
				addEdge(snapshot.IntentCoverageEdge{
					FromID:        obl.Key.ID,
					ToID:          unresID,
					Kind:          "unresolved_target",
					RelationClass: "unresolved",
					Required:      reqLevel == "required",
					Resolved:      false,
				})
				proj.Graph.UnresolvedReferences = append(proj.Graph.UnresolvedReferences, snapshot.UnresolvedReference{
					ID:          fmt.Sprintf("unres:scene:%s:%s:%s", obl.Key.ID, ed.EdgeKind, targetKey.ID),
					FromID:      obl.Key.ID,
					TargetRef:   targetKey.ID,
					RefKind:     "obligation_edge",
					Explanation: fmt.Sprintf("Recorded scene edge %s targets missing entity %s.", ed.EdgeKind, targetKey.ID),
				})
				return
			}
			resolvedEdgeCount++
			kNorm := strings.ToLower(ed.EdgeKind)
			switch targetEnt.Key.Kind {
			case "task":
				linkedTasks[targetEnt.Key.ID] = targetEnt
			case "decision":
				row.LinkedDecisionIDs = appendUniqueSceneStr(row.LinkedDecisionIDs, targetEnt.Key.ID)
				decisionLinks[targetEnt.Key.ID] = appendUniqueSceneStr(decisionLinks[targetEnt.Key.ID], obl.Key.ID)
				addEdge(snapshot.IntentCoverageEdge{
					FromID:        obl.Key.ID,
					ToID:          targetEnt.Key.ID,
					Kind:          "governed_by_decision",
					RelationClass: "recorded_link",
					Required:      false,
					Resolved:      true,
				})
				dst := normalizeSceneDecisionStatus(targetEnt.EpistemicState, targetEnt.EpistemicFlags)
				if dst == "revoked" {
					row.ContradictingIDs = appendUniqueSceneStr(row.ContradictingIDs, targetEnt.Key.ID)
					addGap(snapshot.CoverageStateContradicted, fmt.Sprintf("Governing decision %s has been revoked.", targetEnt.Key.ID))
				} else if dst == "superseded" {
					addGap(snapshot.CoverageStateStale, fmt.Sprintf("Governing decision %s has been superseded.", targetEnt.Key.ID))
				}
			case "obligation":
				if strings.Contains(kNorm, "contradict") || strings.Contains(kNorm, "conflict") {
					row.ContradictingIDs = appendUniqueSceneStr(row.ContradictingIDs, targetEnt.Key.ID)
					addGap(snapshot.CoverageStateContradicted, fmt.Sprintf("Explicit contradiction recorded with obligation %s.", targetEnt.Key.ID))
					addEdge(snapshot.IntentCoverageEdge{
						FromID:        fromID,
						ToID:          toID,
						Kind:          "obligation_contradicts",
						RelationClass: "recorded_link",
						Required:      true,
						Resolved:      true,
					})
				} else if strings.Contains(kNorm, "overlap") || strings.Contains(kNorm, "duplicate") {
					row.OverlappingObligationIDs = appendUniqueSceneStr(row.OverlappingObligationIDs, targetEnt.Key.ID)
					addGap(snapshot.CoverageStateOverlapping, fmt.Sprintf("Explicit overlap recorded with obligation %s.", targetEnt.Key.ID))
					addEdge(snapshot.IntentCoverageEdge{
						FromID:        fromID,
						ToID:          toID,
						Kind:          "obligation_overlaps",
						RelationClass: "recorded_link",
						Required:      false,
						Resolved:      true,
					})
				} else {
					if direction == "out" {
						row.DependencyIDs = appendUniqueSceneStr(row.DependencyIDs, targetEnt.Key.ID)
					}
					addEdge(snapshot.IntentCoverageEdge{
						FromID:        fromID,
						ToID:          toID,
						Kind:          ed.EdgeKind,
						RelationClass: "recorded_link",
						Required:      reqLevel == "required",
						Resolved:      true,
					})
				}
			}
		}

		for _, ed := range outEdges[obl.CanonicalID] {
			handleEdge(ed, "out")
		}
		for _, ed := range inEdges[obl.CanonicalID] {
			if ed.FromCanonicalID != obl.CanonicalID {
				handleEdge(ed, "in")
			}
		}

		implementationObserved := false
		sortedTaskIDs := make([]string, 0, len(linkedTasks))
		for tid := range linkedTasks {
			sortedTaskIDs = append(sortedTaskIDs, tid)
		}
		slices.Sort(sortedTaskIDs)

		for _, tid := range sortedTaskIDs {
			t := linkedTasks[tid]
			mappedTasks[tid] = true
			row.LinkedTaskIDs = appendUniqueSceneStr(row.LinkedTaskIDs, tid)
			st := snapshot.NormalizeTaskStatus(t.EpistemicState)
			taskRole := "proposal"
			if st == "in_progress" || st == "done" || st == "closed" {
				implementationObserved = true
				taskRole = "observed"
			}
			if t.TaskCustody != nil && len(t.TaskCustody.UnresolvedAuthoredDependencies) > 0 {
				for _, udep := range t.TaskCustody.UnresolvedAuthoredDependencies {
					row.UnresolvedRefs = appendUniqueSceneStr(row.UnresolvedRefs, udep)
					addGap(snapshot.CoverageStateUnresolvedRef, fmt.Sprintf("Linked task %s has unresolved authored dependency %s.", tid, udep))
				}
			}
			addNode(snapshot.IntentCoverageNode{
				ID:               t.Key.ID,
				CanonicalID:      t.CanonicalID,
				Kind:             "task",
				Title:            t.Label,
				EpistemicRole:    taskRole,
				RequirementLevel: "required",
				RecordedStatus:   t.EpistemicState,
				Provenance:       t.Provenance.SourceLocation,
				UpdatedAt:        t.UpdatedAt,
			})
			addEdge(snapshot.IntentCoverageEdge{
				FromID:        obl.Key.ID,
				ToID:          t.Key.ID,
				Kind:          "implemented_by_task",
				RelationClass: taskRole,
				Required:      reqLevel == "required",
				Resolved:      true,
			})
			for _, b := range bindingsByTask[tid] {
				mappedArtifacts[b.Key.ID] = true
				implementationObserved = true
				row.LinkedArtifacts = append(row.LinkedArtifacts, snapshot.CoverageArtifactRef{
					ID:         b.Key.ID,
					Kind:       "workspace",
					Label:      b.Label,
					Status:     b.EpistemicState,
					Branch:     fieldStr(b.Fields, "branch"),
					Provenance: "authoring_bindings",
					Observed:   true,
				})
				addNode(snapshot.IntentCoverageNode{
					ID:               b.Key.ID,
					CanonicalID:      b.CanonicalID,
					Kind:             "workspace",
					Title:            b.Label,
					EpistemicRole:    "observed",
					RequirementLevel: "advisory",
					RecordedStatus:   b.EpistemicState,
					Provenance:       "authoring_bindings",
					UpdatedAt:        b.UpdatedAt,
				})
				addEdge(snapshot.IntentCoverageEdge{
					FromID:        t.Key.ID,
					ToID:          b.Key.ID,
					Kind:          "produces_artifact",
					RelationClass: "observed",
					Required:      false,
					Resolved:      true,
				})
			}
			for _, w := range witnessesByTask[tid] {
				mappedArtifacts[w.Key.ID] = true
				implementationObserved = true
				row.LinkedArtifacts = append(row.LinkedArtifacts, snapshot.CoverageArtifactRef{
					ID:         w.Key.ID,
					Kind:       "action_witness",
					Label:      w.Label,
					Status:     w.EpistemicState,
					Provenance: "request_dedupe",
					Observed:   true,
				})
			}
		}

		row.ImplementationObserved = implementationObserved
		if !hasResolvedIntent && len(row.LinkedTaskIDs) == 0 && resolvedEdgeCount == 0 {
			addGap(snapshot.CoverageStateOrphaned, "Obligation has no resolved intent, linked task, or recorded relationship.")
		}
		if !implementationObserved {
			addGap(snapshot.CoverageStateMissingImpl, "No observed implementation (active/completed task, authoring binding, or witness) linked to obligation.")
		}

		reqProofs, hasDecl := parseSceneRequiredProofs(obl.Fields["required_proofs"])
		allRequiredChecksProven := false
		hasAnyQualifyingReceipt := false

		if !hasDecl {
			addGap(snapshot.CoverageStateMissingProof, "Declared required_proofs unavailable for obligation.")
		} else if len(reqProofs) > 0 {
			provenChecks := 0
			for _, reqName := range reqProofs {
				bareName := strings.TrimPrefix(reqName, "claim:")
				claimEnt, hasClaim := claimsByID[bareName]
				if !hasClaim {
					claimEnt, hasClaim = claimsByID[reqName]
				}
				pEvents := append([]SceneEntity{}, proofEventsByClaim[bareName]...)
				if bareName != reqName {
					pEvents = append(pEvents, proofEventsByClaim[reqName]...)
				}

				rc := snapshot.RequiredCheckCoverage{
					Name:         reqName,
					Required:     true,
					ClaimPresent: hasClaim,
					ReceiptIDs:   []string{},
				}
				if hasClaim {
					mappedProofs[claimEnt.Key.ID] = true
					addNode(snapshot.IntentCoverageNode{
						ID:               claimEnt.Key.ID,
						CanonicalID:      claimEnt.CanonicalID,
						Kind:             "claim",
						Title:            claimEnt.Label,
						EpistemicRole:    "asserted",
						RequirementLevel: "required",
						RecordedStatus:   claimEnt.EpistemicState,
						Provenance:       "claims",
						UpdatedAt:        claimEnt.CreatedAt,
					})
					addEdge(snapshot.IntentCoverageEdge{
						FromID:        obl.Key.ID,
						ToID:          claimEnt.Key.ID,
						Kind:          "requires_claim",
						RelationClass: "asserted",
						Required:      true,
						Resolved:      true,
					})
					if slices.Contains(claimEnt.EpistemicFlags, "contradictory") || claimEnt.EpistemicState == "contradictory" {
						row.ContradictingIDs = appendUniqueSceneStr(row.ContradictingIDs, claimEnt.Key.ID)
						addGap(snapshot.CoverageStateContradicted, fmt.Sprintf("Required claim %s has contradictory proof history.", claimEnt.Key.ID))
					}
					if hc, hasHC := healthByClaim[claimEnt.Key.ID]; hasHC {
						if slices.Contains(hc.EpistemicFlags, "stale_cache") || hc.Coverage == CoverageStale {
							addGap(snapshot.CoverageStateStale, fmt.Sprintf("Derived health_cache for claim %s is stale.", claimEnt.Key.ID))
						}
						if slices.Contains(hc.EpistemicFlags, "contradictory") {
							addGap(snapshot.CoverageStateContradicted, fmt.Sprintf("Derived health_cache disagrees with proof_events for claim %s.", claimEnt.Key.ID))
						}
					}
				}

				seenEv := map[string]bool{}
				hasPass := false
				hasFail := false
				hasStale := false
				hasUnknown := false
				for _, pe := range pEvents {
					mappedProofs[pe.Key.ID] = true
					rc.RawReceiptCount++
					dk := pe.Key.ID + "|" + pe.EpistemicState
					if seenEv[dk] {
						dupReceiptsIgnored++
						continue
					}
					seenEv[dk] = true
					rc.DeduplicatedReceiptCount++
					rc.ReceiptIDs = appendUniqueSceneStr(rc.ReceiptIDs, pe.Key.ID)

					res := fieldStr(pe.Fields, "result")
					cand := ""
					var mh *bool
					if pe.CandidateBinding != nil {
						cand = pe.CandidateBinding.CandidateSHA
						mh = pe.CandidateBinding.MatchesHeadSHA
					}
					applicable := false
					reason := "Proof event lacks candidate SHA binding."
					if isFailedToken(res) || isFailedToken(pe.EpistemicState) {
						hasFail = true
						applicable = true
						rc.ApplicableFailCount++
						reason = "Proof event recorded failure."
					} else if isPassedToken(res) || isPassedToken(pe.EpistemicState) {
						if mh != nil && *mh && !staleSource {
							hasPass = true
							applicable = true
							rc.ApplicablePassCount++
							rc.CandidateSHA = cand
							rc.MatchesObservedHead = mh
							hasAnyQualifyingReceipt = true
							reason = "Candidate-bound passing proof event matches observed HEAD."
						} else if mh != nil && !*mh {
							hasStale = true
							reason = "Passing proof event targets a different candidate SHA."
						} else {
							hasUnknown = true
							reason = "Passing proof event lacks verified candidate SHA binding."
						}
					}

					row.Receipts = append(row.Receipts, snapshot.CoverageReceiptRef{
						ID:                  pe.Key.ID,
						Kind:                "proof_event",
						RelationClass:       "observed",
						TargetRef:           bareName,
						Status:              pe.EpistemicState,
						RecordedStatus:      res,
						CandidateSHA:        cand,
						CanonicalBound:      mh != nil && *mh,
						Applicable:          applicable,
						MatchesObservedHead: mh,
						Summary:             pe.Label,
						RecordedAt:          pe.CreatedAt,
						Reason:              reason,
					})
					addNode(snapshot.IntentCoverageNode{
						ID:                  pe.Key.ID,
						CanonicalID:         pe.CanonicalID,
						Kind:                "check",
						Title:               pe.Label,
						EpistemicRole:       "observed",
						RequirementLevel:    "required",
						RecordedStatus:      firstNonEmptyScene(res, pe.EpistemicState),
						CandidateSHA:        cand,
						MatchesObservedHead: mh,
						Provenance:          "proof_events",
						UpdatedAt:           pe.CreatedAt,
					})
					fromID := obl.Key.ID
					if hasClaim {
						fromID = claimEnt.Key.ID
					}
					addEdge(snapshot.IntentCoverageEdge{
						FromID:        fromID,
						ToID:          pe.Key.ID,
						Kind:          "evidenced_by_receipt",
						RelationClass: "observed",
						Required:      true,
						Resolved:      true,
					})
				}

				switch {
				case hasPass && hasFail || (hasClaim && slices.Contains(claimEnt.EpistemicFlags, "contradictory")):
					rc.Status = snapshot.CoverageStateContradicted
					rc.Explanation = "Contradictory proof events recorded for " + reqName + "."
					addGap(snapshot.CoverageStateContradicted, rc.Explanation)
				case !hasClaim && len(pEvents) == 0:
					rc.Status = snapshot.CoverageStateUnresolvedRef
					rc.Explanation = "Required proof reference " + reqName + " not observed in scene."
					row.UnresolvedRefs = appendUniqueSceneStr(row.UnresolvedRefs, reqName)
					addGap(snapshot.CoverageStateUnresolvedRef, rc.Explanation)
					addGap(snapshot.CoverageStateMissingProof, rc.Explanation)
					proj.Graph.UnresolvedReferences = append(proj.Graph.UnresolvedReferences, snapshot.UnresolvedReference{
						ID:          fmt.Sprintf("unres:scene_proof:%s:%s", obl.Key.ID, reqName),
						FromID:      obl.Key.ID,
						TargetRef:   reqName,
						RefKind:     "required_proof",
						Explanation: rc.Explanation,
					})
				case hasFail:
					rc.Status = "failed"
					rc.Explanation = "Required proof check failed for " + reqName + "."
					addGap(snapshot.CoverageStateContradicted, rc.Explanation)
				case hasPass && !staleSource:
					rc.Status = snapshot.CoverageStateProven
					rc.Explanation = "Verified by candidate-bound passing proof event."
					provenChecks++
				case hasStale:
					rc.Status = snapshot.CoverageStateStale
					rc.Explanation = "Proof event targets a stale candidate SHA."
					addGap(snapshot.CoverageStateStale, rc.Explanation)
				case hasUnknown:
					rc.Status = snapshot.CoverageStateMissingProof
					rc.Explanation = "Passing proof event lacks candidate SHA applicability binding."
					addGap(snapshot.CoverageStateMissingProof, rc.Explanation)
				default:
					rc.Status = snapshot.CoverageStateMissingProof
					rc.Explanation = "No passing verification receipt recorded for " + reqName + "."
					addGap(snapshot.CoverageStateMissingProof, rc.Explanation)
				}
				row.RequiredChecks = append(row.RequiredChecks, rc)
			}
			if provenChecks == len(reqProofs) {
				allRequiredChecksProven = true
			}
		} else {

			hasPass := false
			hasFail := false
			hasStale := false
			for _, tid := range sortedTaskIDs {
				for _, tv := range taskVerByTask[tid] {
					mappedProofs[tv.Key.ID] = true
					cand := ""
					var mh *bool
					revMismatch := false
					leaseMismatch := false
					if tv.CandidateBinding != nil {
						cand = tv.CandidateBinding.CandidateSHA
						mh = tv.CandidateBinding.MatchesHeadSHA
						revMismatch = tv.CandidateBinding.RevisionMismatch
						leaseMismatch = tv.CandidateBinding.LeaseMismatch
					}
					st := strings.ToLower(tv.EpistemicState)
					applicable := false
					reason := "Task verification lacks current candidate match."
					if isFailedToken(st) {
						hasFail = true
						applicable = true
						reason = "Task verification failed."
					} else if isPassedToken(st) {
						if mh != nil && *mh && !revMismatch && !leaseMismatch && !staleSource {
							hasPass = true
							applicable = true
							hasAnyQualifyingReceipt = true
							reason = "Candidate-bound task verification passed for current HEAD."
						} else if (mh != nil && !*mh) || revMismatch || leaseMismatch {
							hasStale = true
							reason = "Task verification targets stale candidate, revision, or lease."
						}
					}
					row.Receipts = append(row.Receipts, snapshot.CoverageReceiptRef{
						ID:                  tv.Key.ID,
						Kind:                "task_verification",
						RelationClass:       "witnessed",
						TargetRef:           tid,
						Status:              tv.EpistemicState,
						CandidateSHA:        cand,
						CanonicalBound:      mh != nil && *mh,
						Applicable:          applicable,
						MatchesObservedHead: mh,
						Summary:             tv.Label,
						RecordedAt:          tv.UpdatedAt,
						Reason:              reason,
					})
					addNode(snapshot.IntentCoverageNode{
						ID:                  tv.Key.ID,
						CanonicalID:         tv.CanonicalID,
						Kind:                "receipt",
						Title:               tv.Label,
						EpistemicRole:       "witnessed",
						RequirementLevel:    "required",
						RecordedStatus:      tv.EpistemicState,
						CandidateSHA:        cand,
						MatchesObservedHead: mh,
						Provenance:          "task_verification",
						UpdatedAt:           tv.UpdatedAt,
					})
					addEdge(snapshot.IntentCoverageEdge{
						FromID:        tid,
						ToID:          tv.Key.ID,
						Kind:          "evidenced_by_receipt",
						RelationClass: "witnessed",
						Required:      true,
						Resolved:      true,
					})
				}
			}
			switch {
			case hasFail:
				addGap(snapshot.CoverageStateContradicted, "Linked task verification failed.")
			case hasPass && !staleSource:
				allRequiredChecksProven = true
			case hasStale:
				addGap(snapshot.CoverageStateStale, "Linked task verification is stale.")
			default:
				addGap(snapshot.CoverageStateMissingProof, "No applicable candidate-bound verification receipt exists.")
			}
		}

		for _, ap := range approvals {
			if fieldStr(ap.Fields, "scope") == obl.Key.ID || fieldStr(ap.Fields, "scope") == intentRef {
				mappedProofs[ap.Key.ID] = true
				row.Receipts = append(row.Receipts, snapshot.CoverageReceiptRef{
					ID:            ap.Key.ID,
					Kind:          "approval",
					RelationClass: "approval_only",
					TargetRef:     fieldStr(ap.Fields, "scope"),
					Status:        ap.EpistemicState,
					Applicable:    false,
					Summary:       ap.Label,
					RecordedAt:    ap.CreatedAt,
					Reason:        "Action approval receipt does not satisfy delivery verification proof.",
				})
			}
		}

		if staleSource {
			addGap(snapshot.CoverageStateStale, "Scene observation is not live.")
		}
		if isSceneClaimedComplete(obl.EpistemicState) && (!allRequiredChecksProven || !implementationObserved || staleSource) {
			addGap(snapshot.CoverageStateClaimedUnprov, fmt.Sprintf("Obligation status is %q without qualifying current proof and observed implementation.", obl.EpistemicState))
		}

		row.ApplicableProofVerified = allRequiredChecksProven && hasAnyQualifyingReceipt && !staleSource && !gapSet[snapshot.CoverageStateContradicted]
		rows = append(rows, row)
	}

	for i := 0; i < len(rows); i++ {
		for j := i + 1; j < len(rows); j++ {
			a, b := &rows[i], &rows[j]
			if a.IntentRef != "" && a.IntentRef == b.IntentRef && (sceneSliceIntersects(a.LinkedTaskIDs, b.LinkedTaskIDs) || sceneCheckNamesIntersect(a.RequiredChecks, b.RequiredChecks)) {
				a.OverlappingObligationIDs = appendUniqueSceneStr(a.OverlappingObligationIDs, b.ID)
				b.OverlappingObligationIDs = appendUniqueSceneStr(b.OverlappingObligationIDs, a.ID)
				if !slices.Contains(a.GapStates, snapshot.CoverageStateOverlapping) {
					a.GapStates = append(a.GapStates, snapshot.CoverageStateOverlapping)
					a.GapReasons = append(a.GapReasons, fmt.Sprintf("Overlaps with obligation %s on shared intent/scope.", b.ID))
				}
				if !slices.Contains(b.GapStates, snapshot.CoverageStateOverlapping) {
					b.GapStates = append(b.GapStates, snapshot.CoverageStateOverlapping)
					b.GapReasons = append(b.GapReasons, fmt.Sprintf("Overlaps with obligation %s on shared intent/scope.", a.ID))
				}
				addEdge(snapshot.IntentCoverageEdge{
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
		r.CoverageState = chooseScenePrimaryState(r.GapStates, r.ImplementationObserved, r.ApplicableProofVerified)
		r.NeverCompress = r.CoverageState != snapshot.CoverageStateProven || len(r.GapStates) > 0
		role := "accepted"
		if r.CoverageState == snapshot.CoverageStateProven {
			role = "witnessed"
		} else if r.CoverageState == snapshot.CoverageStateClaimedUnprov {
			role = "asserted"
		}
		addNode(snapshot.IntentCoverageNode{
			ID:                  r.ID,
			CanonicalID:         r.CanonicalID,
			Kind:                "obligation",
			Title:               r.Title,
			EpistemicRole:       role,
			RequirementLevel:    r.RequirementLevel,
			CoverageState:       r.CoverageState,
			RecordedStatus:      r.RecordedStatus,
			CandidateSHA:        r.StateCommitRoot,
			MatchesObservedHead: r.MatchesObservedHead,
			Provenance:          r.IntentRef,
			UpdatedAt:           r.UpdatedAt,
		})
	}

	for i := range proj.IntentProvenance.MaterialDecisions {
		d := &proj.IntentProvenance.MaterialDecisions[i]
		if linked := decisionLinks[d.ID]; len(linked) > 0 {
			slices.Sort(linked)
			d.LinkedObligationIDs = linked
		}
	}

	unrelatedChecks := 0
	for tid := range tasksByID {
		if !mappedTasks[tid] {
			proj.UnmappedEffects.UnclassifiedTaskIDs = append(proj.UnmappedEffects.UnclassifiedTaskIDs, tid)
		}
	}
	for _, e := range s.Entities {
		switch e.Key.Kind {
		case "authoring_binding", "action_witness":
			if !mappedArtifacts[e.Key.ID] {
				proj.UnmappedEffects.UnclassifiedArtifactIDs = append(proj.UnmappedEffects.UnclassifiedArtifactIDs, e.Key.ID)
			}
		case "proof_event", "task_verification":
			if !mappedProofs[e.Key.ID] {
				proj.UnmappedEffects.UnclassifiedProofIDs = append(proj.UnmappedEffects.UnclassifiedProofIDs, e.Key.ID)
				if isPassedToken(e.EpistemicState) || isPassedToken(fieldStr(e.Fields, "result")) {
					unrelatedChecks++
				}
			}
		}
	}

	proj.Obligations = rows
	for _, n := range nodeMap {
		proj.Graph.Nodes = append(proj.Graph.Nodes, n)
	}
	proj.Summary.DuplicateReceiptsIgnored = dupReceiptsIgnored
	proj.Summary.UnrelatedChecksIgnored = unrelatedChecks

	snapshot.FinalizeIntentCoverage(proj)
	return proj
}

func parseSceneRequiredProofs(raw any) ([]string, bool) {
	switch v := raw.(type) {
	case nil:
		return nil, false
	case []string:
		return v, true
	case string:
		trimmed := strings.TrimSpace(v)
		if trimmed == "" {
			return nil, false
		}
		var out []string
		if json.Unmarshal([]byte(trimmed), &out) == nil && out != nil {
			clean := make([]string, 0, len(out))
			for _, item := range out {
				if s := strings.TrimSpace(item); s != "" && !slices.Contains(clean, s) {
					clean = append(clean, s)
				}
			}
			return clean, true
		}
		return nil, false
	default:
		return nil, false
	}
}

func fieldStr(m map[string]any, key string) string {
	if m == nil {
		return ""
	}
	if v, ok := m[key].(string); ok {
		return strings.TrimSpace(v)
	}
	return ""
}

func firstNonEmptyScene(a, b string) string {
	if strings.TrimSpace(a) != "" {
		return strings.TrimSpace(a)
	}
	return strings.TrimSpace(b)
}

func normalizeSceneDecisionStatus(state string, flags []string) string {
	if slices.Contains(flags, "revoked") {
		return "revoked"
	}
	switch strings.ToLower(strings.TrimSpace(state)) {
	case "revoked", "rejected":
		return "revoked"
	case "superseded", "replaced":
		return "superseded"
	case "proposed", "draft":
		return "proposed"
	case "accepted", "active", "approved":
		return "accepted"
	default:
		return "recorded"
	}
}

func isSceneClaimedComplete(raw string) bool {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "met", "verified", "satisfied", "done", "closed", "pass", "passed":
		return true
	default:
		return false
	}
}

func chooseScenePrimaryState(gaps []string, implObserved, proofVerified bool) string {
	for _, st := range snapshot.AllIntentCoverageStates {
		if st == snapshot.CoverageStateProven {
			continue
		}
		if slices.Contains(gaps, st) {
			return st
		}
	}
	if implObserved && proofVerified {
		return snapshot.CoverageStateProven
	}
	if !implObserved {
		return snapshot.CoverageStateMissingImpl
	}
	return snapshot.CoverageStateMissingProof
}

func appendUniqueSceneStr(list []string, v string) []string {
	v = strings.TrimSpace(v)
	if v == "" || slices.Contains(list, v) {
		return list
	}
	return append(list, v)
}

func sceneSliceIntersects(a, b []string) bool {
	for _, x := range a {
		if slices.Contains(b, x) {
			return true
		}
	}
	return false
}

func sceneCheckNamesIntersect(a, b []snapshot.RequiredCheckCoverage) bool {
	for _, x := range a {
		for _, y := range b {
			if x.Name != "" && x.Name == y.Name {
				return true
			}
		}
	}
	return false
}
