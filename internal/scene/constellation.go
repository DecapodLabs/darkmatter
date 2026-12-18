package scene

import (
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/DecapodLabs/darkmatter/internal/snapshot"
)

func BuildValidationConstellation(sc Scene, now time.Time) snapshot.ValidationConstellation {
	if now.IsZero() {
		now = time.Now().UTC()
	} else {
		now = now.UTC()
	}

	headSHA := strings.TrimSpace(sc.Source.ObservedHeadSHA)
	freshness := sceneCoverageToFreshness(sc.Source.Coverage)
	if sc.Source.Mode == "fixture" {
		freshness = "fixture"
	}

	out := snapshot.ValidationConstellation{
		SchemaVersion:   snapshot.ValidationConstellationSchemaVersion,
		GeneratedAt:     sc.GeneratedAt,
		ReadOnly:        true,
		Repository:      sc.Source.RepositoryName,
		Branch:          sc.Source.Branch,
		ObservedHeadSHA: headSHA,
		SourceMode:      sc.Source.Mode,
		SourceFreshness: freshness,
		Watermark:       sc.Source.SnapshotID,
	}

	var (
		obligations   []SceneEntity
		claims        []SceneEntity
		proofEvents   []SceneEntity
		taskVerifs    []SceneEntity
		approvals     []SceneEntity
		decisions     []SceneEntity
		healthCaches  []SceneEntity
		witnesses     []SceneEntity
		tasksByID     = map[string]SceneEntity{}
		bindingsByTID = map[string]SceneEntity{}
		govEntity     *SceneEntity
	)

	for i := range sc.Entities {
		ent := sc.Entities[i]
		switch ent.Key.Kind {
		case "obligation":
			obligations = append(obligations, ent)
		case "claim":
			claims = append(claims, ent)
		case "proof_event":
			proofEvents = append(proofEvents, ent)
		case "task_verification":
			taskVerifs = append(taskVerifs, ent)
		case "approval":
			approvals = append(approvals, ent)
		case "decision":
			decisions = append(decisions, ent)
		case "health_cache":
			healthCaches = append(healthCaches, ent)
		case "action_witness":
			witnesses = append(witnesses, ent)
		case "task":
			tasksByID[ent.Key.ID] = ent
		case "authoring_binding":
			if tid := strField(ent.Fields, "task_id"); tid != "" {
				if prev, exists := bindingsByTID[tid]; !exists || prev.EpistemicState != "active" {
					bindingsByTID[tid] = ent
				}
			}
		case "governance_artifact":
			if ent.Key.ID == "governance.json" {
				cp := ent
				govEntity = &cp
			}
		}
	}

	contradictedCanon := map[string]string{}
	revokedCanon := map[string]string{}
	for _, f := range sc.Findings {
		switch f.Kind {
		case "contradictory_evidence":
			out.Contradictions = append(out.Contradictions, snapshot.ConstellationContradiction{
				ID:          f.FindingID,
				Kind:        "pass_vs_fail",
				SubjectID:   firstSliceVal(f.AffectedEntities),
				Summary:     f.Title + ": " + f.Detail,
				EvidenceIDs: slices.Clone(f.AffectedEntities),
			})
			for _, cid := range f.AffectedEntities {
				contradictedCanon[cid] = f.FindingID
			}
		case "stale_cache":
			if slices.Contains(strings.Split(strings.ToLower(f.Detail), " "), "disagrees") || strings.Contains(strings.ToLower(f.Detail), "disagrees") {
				out.Contradictions = append(out.Contradictions, snapshot.ConstellationContradiction{
					ID:          f.FindingID,
					Kind:        "stale_health_cache",
					SubjectID:   firstSliceVal(f.AffectedEntities),
					Summary:     f.Title + ": " + f.Detail,
					EvidenceIDs: slices.Clone(f.AffectedEntities),
				})
			}
		case "revoked_approval", "revoked_decision":
			for _, cid := range f.AffectedEntities {
				revokedCanon[cid] = firstSliceVal(f.EvidenceRefs)
			}
		case "truncated_collection":
			out.Disclosures = append(out.Disclosures, f.Title+": "+f.Detail)
		}
	}

	approvalsByScope := map[string][]SceneEntity{}
	for _, app := range approvals {
		scope := strField(app.Fields, "scope")
		approvalsByScope[scope] = append(approvalsByScope[scope], app)
		revoked := hasEpistemicFlag(app.EpistemicFlags, "revoked") || app.EpistemicState == "revoked"
		expired := hasEpistemicFlag(app.EpistemicFlags, "expired") || app.EpistemicState == "expired"
		verdict := snapshot.ApplicabilityUnrelated
		reason := "Pre-action human approval grants action admission only; never satisfies delivery proof."
		if revoked {
			verdict = snapshot.ApplicabilityStale
			reason = "Approval was revoked; grants neither admission nor delivery proof."
		} else if expired {
			verdict = snapshot.ApplicabilityStale
			reason = "Approval expired; preserved historically for audit only."
		}
		out.Separated.Approvals = append(out.Separated.Approvals, snapshot.SeparatedDomainRecord{
			ID:             app.Key.ID,
			RecordKind:     "approval",
			Title:          app.Label,
			TargetRef:      scope,
			RecordedStatus: app.EpistemicState,
			Applicability:  verdict,
			Reason:         reason,
			RecordedAt:     app.CreatedAt,
			SourceAnchor:   entitySourceAnchor(app),
			Revoked:        revoked,
		})
	}

	for _, cl := range claims {
		out.Separated.ClaimDefinitions = append(out.Separated.ClaimDefinitions, snapshot.SeparatedDomainRecord{
			ID:             cl.Key.ID,
			RecordKind:     "claim",
			Title:          cl.Label,
			TargetRef:      strField(cl.Fields, "provenance"),
			RecordedStatus: cl.EpistemicState,
			Applicability:  snapshot.ApplicabilityUnrelated,
			Reason:         "Claim definition declares a falsifiable assertion; requires independent proof_events or receipts.",
			RecordedAt:     cl.CreatedAt,
			SourceAnchor:   entitySourceAnchor(cl),
		})
	}

	for _, hc := range healthCaches {
		isStale := hc.Coverage == CoverageStale || hasEpistemicFlag(hc.EpistemicFlags, "stale_cache")
		isContra := hasEpistemicFlag(hc.EpistemicFlags, "contradictory")
		verdict := snapshot.ApplicabilityUnrelated
		reason := "Derived health_cache is non-authoritative and never substitutes for proof_events."
		if isContra {
			verdict = snapshot.ApplicabilityContradicted
			reason = "Derived health_cache disagrees with immutable proof_events; never overrides history."
		} else if isStale {
			verdict = snapshot.ApplicabilityStale
			reason = "Derived health_cache is stale relative to newer proof_events."
		}
		out.Separated.HealthCache = append(out.Separated.HealthCache, snapshot.SeparatedDomainRecord{
			ID:             hc.Key.ID,
			RecordKind:     "health_cache",
			Title:          hc.Label,
			TargetRef:      strField(hc.Fields, "claim_id"),
			RecordedStatus: strField(hc.Fields, "computed_state"),
			Applicability:  verdict,
			Reason:         reason,
			RecordedAt:     hc.UpdatedAt,
			SourceAnchor:   entitySourceAnchor(hc),
		})
	}

	proofEventsByClaim := map[string][]SceneEntity{}
	proofEventsByID := map[string]SceneEntity{}
	for _, pe := range proofEvents {
		cid := strField(pe.Fields, "claim_id")
		proofEventsByClaim[cid] = append(proofEventsByClaim[cid], pe)
		proofEventsByID[pe.Key.ID] = pe
		res := strField(pe.Fields, "result")
		app, _ := evaluateSceneProofEventApplicability(pe, headSHA, freshness, contradictedCanon[pe.CanonicalID] != "", true)
		out.Separated.ProofEvents = append(out.Separated.ProofEvents, snapshot.SeparatedDomainRecord{
			ID:             pe.Key.ID,
			RecordKind:     "proof_event",
			Title:          pe.Label,
			TargetRef:      cid,
			RecordedStatus: res,
			Applicability:  app,
			Reason:         "Immutable proof execution event recorded in proof_events.",
			CandidateSHA:   bindingCandidateSHA(pe.CandidateBinding),
			RecordedAt:     pe.CreatedAt,
			SourceAnchor:   entitySourceAnchor(pe),
		})
	}

	taskVerifByTID := map[string]SceneEntity{}
	for _, tv := range taskVerifs {
		taskVerifByTID[tv.Key.ID] = tv
		app, _ := evaluateSceneTaskVerifApplicability(tv, headSHA, freshness, now, contradictedCanon[tv.CanonicalID] != "")
		out.Separated.TaskVerifications = append(out.Separated.TaskVerifications, snapshot.SeparatedDomainRecord{
			ID:             tv.Key.ID,
			RecordKind:     "task_verification",
			Title:          tv.Label,
			TargetRef:      tv.Key.ID,
			RecordedStatus: strField(tv.Fields, "last_verified_status"),
			Applicability:  app,
			Reason:         "Operational task_verification record with verification_artifacts binding.",
			CandidateSHA:   bindingCandidateSHA(tv.CandidateBinding),
			RecordedAt:     tv.UpdatedAt,
			SourceAnchor:   entitySourceAnchor(tv),
		})
	}

	if govEntity != nil {
		app, _ := evaluateSceneGovernanceReceiptApplicability(*govEntity, headSHA, freshness)
		out.Separated.GovernanceReceipts = append(out.Separated.GovernanceReceipts, snapshot.SeparatedDomainRecord{
			ID:             firstNonEmptyStr(strField(govEntity.Fields, "receipt_id"), govEntity.Key.ID),
			RecordKind:     "governance_receipt",
			Title:          govEntity.Label,
			TargetRef:      sc.Source.RepositoryName,
			RecordedStatus: strField(govEntity.Fields, "validation_status"),
			Applicability:  app,
			Reason:         "Tracked .decapod/governance.json validation receipt.",
			CandidateSHA:   bindingCandidateSHA(govEntity.CandidateBinding),
			RecordedAt:     govEntity.UpdatedAt,
			SourceAnchor:   entitySourceAnchor(*govEntity),
		})
	}

	consumedProofEvents := map[string]bool{}
	consumedTaskVerifs := map[string]bool{}

	slices.SortFunc(obligations, func(a, b SceneEntity) int { return strings.Compare(a.Key.ID, b.Key.ID) })
	for _, obl := range obligations {
		intentRef := strField(obl.Fields, "intent_ref")
		riskTier := strField(obl.Fields, "risk_tier")
		reqProofsRaw := strField(obl.Fields, "required_proofs")
		reqProofs := parseRequiredProofsList(reqProofsRaw)

		grp := snapshot.ConstellationGroup{
			ID:             obl.Key.ID,
			GroupKind:      "obligation",
			Title:          obl.Label,
			IntentRef:      intentRef,
			RiskTier:       riskTier,
			Required:       true,
			RecordedStatus: obl.EpistemicState,
			Bindings:       []snapshot.ProofBinding{},
			SourceAnchor:   entitySourceAnchor(obl),
		}
		subj := snapshot.BindingSubject{
			Kind:           "obligation",
			ID:             obl.Key.ID,
			CanonicalID:    obl.CanonicalID,
			Label:          obl.Label,
			WorktreeBranch: sc.Source.Branch,
		}

		oblCommitRoot := bindingCandidateSHA(obl.CandidateBinding)

		for _, reqID := range reqProofs {
			crit := snapshot.BindingCriterion{
				ID:              obl.Key.ID + ":" + reqID,
				ObligationID:    obl.Key.ID,
				ObligationTitle: obl.Label,
				IntentRef:       intentRef,
				RiskTier:        riskTier,
				Kind:            "obligation",
				Required:        true,
				Description:     "Declared required proof: " + reqID,
			}

			var matchedEvents []SceneEntity
			if pe, ok := proofEventsByID[reqID]; ok {
				matchedEvents = append(matchedEvents, pe)
			}
			for _, pe := range proofEventsByClaim[reqID] {
				if !containsSceneEntityID(matchedEvents, pe.Key.ID) {
					matchedEvents = append(matchedEvents, pe)
				}
			}

			if len(matchedEvents) == 0 {

				if tv, ok := taskVerifByTID[reqID]; ok {
					consumedTaskVerifs[tv.Key.ID] = true
					grp.Bindings = append(grp.Bindings, buildSceneTaskVerifBinding(tv, crit, subj, tasksByID[tv.Key.ID], bindingsByTID[tv.Key.ID], headSHA, freshness, now, sc.ObservedAt, contradictedCanon[tv.CanonicalID]))
				} else {
					reason := fmt.Sprintf("Required proof %q declared on obligation %s has no canonical execution or receipt record.", reqID, obl.Key.ID)
					grp.Bindings = append(grp.Bindings, snapshot.ProofBinding{
						ID:        "binding:missing:" + obl.Key.ID + ":" + reqID,
						Subject:   subj,
						Criterion: crit,
						Candidate: snapshot.BindingCandidate{
							CandidateSHA:    oblCommitRoot,
							ObservedHeadSHA: headSHA,
							WorktreeRef:     sc.Source.Branch,
						},
						Evidence: snapshot.BindingEvidence{
							RecordKind:    "missing_evidence",
							CoverageScope: reqID,
							ObservedAt:    sc.ObservedAt,
							Freshness:     "missing",
						},
						Stage:               snapshot.StageRequired,
						Progression:         snapshot.BuildProgressionSteps(true, snapshot.StageRequired, snapshot.ApplicabilityMissingBinding, "unknown", "", reason),
						Applicability:       snapshot.ApplicabilityMissingBinding,
						ApplicabilityReason: reason,
						SourceAnchor:        entitySourceAnchor(obl),
					})
				}
			} else {
				for _, pe := range matchedEvents {
					consumedProofEvents[pe.Key.ID] = true
					grp.Bindings = append(grp.Bindings, buildSceneProofEventBinding(pe, crit, subj, headSHA, freshness, sc.ObservedAt, contradictedCanon[pe.CanonicalID], true))
				}
			}
		}

		for _, pe := range proofEventsByClaim[obl.Key.ID] {
			if consumedProofEvents[pe.Key.ID] {
				continue
			}
			consumedProofEvents[pe.Key.ID] = true
			crit := snapshot.BindingCriterion{
				ID:              obl.Key.ID,
				ObligationID:    obl.Key.ID,
				ObligationTitle: obl.Label,
				IntentRef:       intentRef,
				RiskTier:        riskTier,
				Kind:            "obligation",
				Required:        true,
			}
			grp.Bindings = append(grp.Bindings, buildSceneProofEventBinding(pe, crit, subj, headSHA, freshness, sc.ObservedAt, contradictedCanon[pe.CanonicalID], true))
		}

		if len(grp.Bindings) == 0 {
			reason := fmt.Sprintf("Obligation %s has no bound proof evidence for current HEAD %s.", obl.Key.ID, shortSHA(headSHA))
			if oblCommitRoot != "" && headSHA != "" && !strings.EqualFold(oblCommitRoot, headSHA) {
				reason = fmt.Sprintf("Obligation %s state_commit_root %s differs from observed HEAD %s and has no current proof binding.", obl.Key.ID, shortSHA(oblCommitRoot), shortSHA(headSHA))
			}
			crit := snapshot.BindingCriterion{
				ID:              obl.Key.ID,
				ObligationID:    obl.Key.ID,
				ObligationTitle: obl.Label,
				IntentRef:       intentRef,
				RiskTier:        riskTier,
				Kind:            "obligation",
				Required:        true,
			}
			grp.Bindings = append(grp.Bindings, snapshot.ProofBinding{
				ID:        "binding:missing:" + obl.Key.ID,
				Subject:   subj,
				Criterion: crit,
				Candidate: snapshot.BindingCandidate{
					CandidateSHA:    oblCommitRoot,
					ObservedHeadSHA: headSHA,
					WorktreeRef:     sc.Source.Branch,
				},
				Evidence: snapshot.BindingEvidence{
					RecordKind: "missing_evidence",
					ObservedAt: sc.ObservedAt,
					Freshness:  "missing",
				},
				Stage:               snapshot.StageRequired,
				Progression:         snapshot.BuildProgressionSteps(true, snapshot.StageRequired, snapshot.ApplicabilityMissingBinding, "unknown", "", reason),
				Applicability:       snapshot.ApplicabilityMissingBinding,
				ApplicabilityReason: reason,
				SourceAnchor:        entitySourceAnchor(obl),
			})
		}

		grp.Stages = buildSceneStages(obl.Key.ID, approvalsByScope[obl.Key.ID], decisions, witnesses, nil, grp.Bindings)
		finalizeSceneGroup(&grp)
		out.Groups = append(out.Groups, grp)
	}

	slices.SortFunc(claims, func(a, b SceneEntity) int { return strings.Compare(a.Key.ID, b.Key.ID) })
	for _, cl := range claims {
		prov := strField(cl.Fields, "provenance")
		grp := snapshot.ConstellationGroup{
			ID:             "claim:" + cl.Key.ID,
			GroupKind:      "claim",
			Title:          cl.Label,
			IntentRef:      prov,
			Required:       true,
			RecordedStatus: cl.EpistemicState,
			Bindings:       []snapshot.ProofBinding{},
			SourceAnchor:   entitySourceAnchor(cl),
		}
		subj := snapshot.BindingSubject{
			Kind:           "claim",
			ID:             cl.Key.ID,
			CanonicalID:    cl.CanonicalID,
			Label:          cl.Label,
			WorktreeBranch: sc.Source.Branch,
		}
		crit := snapshot.BindingCriterion{
			ID:          cl.Key.ID,
			ClaimID:     cl.Key.ID,
			IntentRef:   prov,
			Kind:        "claim",
			Required:    true,
			Description: cl.Label,
		}

		for _, pe := range proofEventsByClaim[cl.Key.ID] {
			if consumedProofEvents[pe.Key.ID] {
				continue
			}
			consumedProofEvents[pe.Key.ID] = true
			contraID := firstNonEmptyStr(contradictedCanon[pe.CanonicalID], contradictedCanon[cl.CanonicalID])
			grp.Bindings = append(grp.Bindings, buildSceneProofEventBinding(pe, crit, subj, headSHA, freshness, sc.ObservedAt, contraID, true))
		}

		if len(grp.Bindings) == 0 {
			reason := fmt.Sprintf("Claim %s has no proof_events in this observation; claim definitions and derived health_cache never establish proof.", cl.Key.ID)
			grp.Bindings = append(grp.Bindings, snapshot.ProofBinding{
				ID:        "binding:missing:claim:" + cl.Key.ID,
				Subject:   subj,
				Criterion: crit,
				Candidate: snapshot.BindingCandidate{ObservedHeadSHA: headSHA, WorktreeRef: sc.Source.Branch},
				Evidence: snapshot.BindingEvidence{
					EvidenceID:    cl.Key.ID,
					RecordKind:    "claim",
					Authority:     string(AuthorityAssertion),
					CoverageScope: prov,
					RecordedAt:    cl.CreatedAt,
					ObservedAt:    sc.ObservedAt,
					Freshness:     "missing",
				},
				Stage:               snapshot.StageRequired,
				Progression:         snapshot.BuildProgressionSteps(true, snapshot.StageRequired, snapshot.ApplicabilityMissingBinding, "unknown", entitySourceAnchor(cl), reason),
				Applicability:       snapshot.ApplicabilityMissingBinding,
				ApplicabilityReason: reason,
				NonProofReason:      "Claim definitions declare assertions and cannot self-certify.",
				SourceAnchor:        entitySourceAnchor(cl),
			})
		}

		var linkedTask *SceneEntity
		if t, ok := tasksByID[prov]; ok {
			cp := t
			linkedTask = &cp
		}
		grp.Stages = buildSceneStages(cl.Key.ID, approvalsByScope[cl.Key.ID], decisions, witnesses, linkedTask, grp.Bindings)
		finalizeSceneGroup(&grp)
		out.Groups = append(out.Groups, grp)
	}

	slices.SortFunc(taskVerifs, func(a, b SceneEntity) int { return strings.Compare(a.Key.ID, b.Key.ID) })
	for _, tv := range taskVerifs {
		if consumedTaskVerifs[tv.Key.ID] {
			continue
		}
		consumedTaskVerifs[tv.Key.ID] = true
		taskEnt, hasTask := tasksByID[tv.Key.ID]
		title := tv.Label
		intentRef := ""
		if hasTask {
			title = taskEnt.Label
			if taskEnt.TaskCustody != nil {
				intentRef = taskEnt.TaskCustody.IntentAnchor
			}
		}
		grp := snapshot.ConstellationGroup{
			ID:             "task:" + tv.Key.ID,
			GroupKind:      "task_subject",
			Title:          title,
			IntentRef:      intentRef,
			Required:       true,
			RecordedStatus: strField(tv.Fields, "last_verified_status"),
			Bindings:       []snapshot.ProofBinding{},
			SourceAnchor:   entitySourceAnchor(tv),
		}
		subj := snapshot.BindingSubject{
			Kind:           "task",
			ID:             tv.Key.ID,
			CanonicalID:    RecordKey{Kind: "task", RepoScope: tv.Key.RepoScope, ID: tv.Key.ID}.CanonicalID(),
			Label:          title,
			Component:      strField(taskEnt.Fields, "component"),
			WorktreeBranch: sc.Source.Branch,
		}
		if wt, ok := bindingsByTID[tv.Key.ID]; ok {
			subj.WorktreeID = wt.Key.ID
			subj.WorktreeBranch = firstNonEmptyStr(strField(wt.Fields, "branch"), wt.Label)
		}
		crit := snapshot.BindingCriterion{
			ID:          "verify:" + tv.Key.ID,
			IntentRef:   intentRef,
			Kind:        "task_verification",
			Required:    true,
			Description: tv.Subtitle,
		}
		grp.Bindings = append(grp.Bindings, buildSceneTaskVerifBinding(tv, crit, subj, taskEnt, bindingsByTID[tv.Key.ID], headSHA, freshness, now, sc.ObservedAt, contradictedCanon[tv.CanonicalID]))

		for _, plannedCmd := range parseRequiredProofsList(strField(tv.Fields, "proof_plan_raw")) {
			if snapshot.ClassifyStatusToken(strField(tv.Fields, "last_verified_status")) == "unknown" {
				planCrit := snapshot.BindingCriterion{
					ID:          "plan:" + tv.Key.ID + ":" + plannedCmd,
					IntentRef:   intentRef,
					Kind:        "proof_command",
					Required:    true,
					Description: "Planned verification check: " + plannedCmd,
				}
				reason := fmt.Sprintf("Planned check %q has no observed terminal execution result yet.", plannedCmd)
				grp.Bindings = append(grp.Bindings, snapshot.ProofBinding{
					ID:        "binding:planned:" + tv.Key.ID + ":" + plannedCmd,
					Subject:   subj,
					Criterion: planCrit,
					Candidate: snapshot.BindingCandidate{ObservedHeadSHA: headSHA, WorktreeRef: subj.WorktreeBranch},
					Evidence: snapshot.BindingEvidence{
						RecordKind:    "task_verification",
						Authority:     string(AuthorityArtifactRef),
						CoverageScope: plannedCmd,
						ObservedAt:    sc.ObservedAt,
						Freshness:     "unknown",
					},
					Stage:               snapshot.StagePlanned,
					Progression:         snapshot.BuildProgressionSteps(true, snapshot.StagePlanned, snapshot.ApplicabilityPending, "pending", entitySourceAnchor(tv), reason),
					Applicability:       snapshot.ApplicabilityPending,
					ApplicabilityReason: reason,
					SourceAnchor:        entitySourceAnchor(tv),
				})
			}
		}

		var taskPtr *SceneEntity
		if hasTask {
			cp := taskEnt
			taskPtr = &cp
		}
		grp.Stages = buildSceneStages(tv.Key.ID, approvalsByScope[tv.Key.ID], decisions, witnesses, taskPtr, grp.Bindings)
		finalizeSceneGroup(&grp)
		out.Groups = append(out.Groups, grp)
	}

	var contractCommands []map[string]any
	for _, art := range sc.NonDBArtifacts {
		if art.ArtifactID == "config.toml" && art.Metadata != nil {
			if rawList, ok := art.Metadata["proof_commands"].([]map[string]any); ok {
				contractCommands = rawList
			}
		}
	}
	if len(contractCommands) > 0 || govEntity != nil {
		grp := snapshot.ConstellationGroup{
			ID:           "repo_contract:pr-readiness",
			GroupKind:    "repo_contract",
			Title:        "Repository Proof Contract (.decapod/config.toml & governance.json)",
			Required:     true,
			Bindings:     []snapshot.ProofBinding{},
			SourceAnchor: "git:.decapod/governance.json",
		}
		subj := snapshot.BindingSubject{
			Kind:           "repository",
			ID:             sc.Source.RepositoryName,
			Label:          sc.Source.RepositoryName,
			WorktreeBranch: sc.Source.Branch,
		}
		if govEntity != nil {
			crit := snapshot.BindingCriterion{
				ID:          "governance.json:validation",
				Kind:        "proof_command",
				Required:    true,
				Description: "Tracked .decapod/governance.json validation receipt",
			}
			grp.Bindings = append(grp.Bindings, buildSceneGovernanceReceiptBinding(*govEntity, crit, subj, headSHA, freshness, sc.ObservedAt))
		}
		for _, cmd := range contractCommands {
			name := strField(cmd, "name")
			desc := strField(cmd, "description")
			req := true
			if b, ok := cmd["required"].(bool); ok {
				req = b
			}
			crit := snapshot.BindingCriterion{
				ID:          "config.toml:" + name,
				Kind:        "proof_command",
				Required:    req,
				Description: firstNonEmptyStr(desc, "Configured proof command "+name),
			}

			if govEntity != nil {
				app, reason := evaluateSceneGovernanceReceiptApplicability(*govEntity, headSHA, freshness)
				stage := snapshot.StageResult
				if app == snapshot.ApplicabilityApplicable {
					stage = snapshot.StageProofBinding
				} else if app == snapshot.ApplicabilityPending {
					stage = snapshot.StagePlanned
				}
				valStatus := strField(govEntity.Fields, "validation_status")
				candSHA := bindingCandidateSHA(govEntity.CandidateBinding)
				matches, _, hist := snapshot.CompareCandidateToHead(candSHA, headSHA)
				grp.Bindings = append(grp.Bindings, snapshot.ProofBinding{
					ID:        "binding:contract:" + name,
					Subject:   subj,
					Criterion: crit,
					Candidate: snapshot.BindingCandidate{
						CandidateSHA:    candSHA,
						TreeSHA:         strField(govEntity.Fields, "tree_sha"),
						BaseSHA:         strField(govEntity.Fields, "base_sha"),
						ObservedHeadSHA: headSHA,
						WorktreeRef:     sc.Source.Branch,
						MatchesHeadSHA:  matches,
						HistoricalHead:  hist,
					},
					Evidence: snapshot.BindingEvidence{
						EvidenceID:     firstNonEmptyStr(strField(govEntity.Fields, "receipt_id"), "governance.json"),
						RecordKind:     "governance_receipt",
						Authority:      string(AuthorityArtifactRef),
						Producer:       "decapod-validate",
						Surface:        name,
						Environment:    "repository_contract",
						AssuranceClass: "canonical_validation",
						CoverageScope:  name,
						ReceiptID:      strField(govEntity.Fields, "receipt_id"),
						ReceiptSource:  "git:.decapod/governance.json",
						RecordedStatus: valStatus,
						ObservedAt:     sc.ObservedAt,
						Freshness:      applicabilityToFreshness(app, hist),
						CanonicalBound: app == snapshot.ApplicabilityApplicable,
					},
					Stage:               stage,
					Progression:         snapshot.BuildProgressionSteps(req, stage, app, snapshot.ClassifyStatusToken(valStatus), "git:.decapod/governance.json", reason),
					Applicability:       app,
					ApplicabilityReason: reason,
					SourceAnchor:        "git:.decapod/config.toml#" + name,
				})
			} else {
				reason := fmt.Sprintf("Configured proof command %q has no tracked governance validation receipt for HEAD %s.", name, shortSHA(headSHA))
				grp.Bindings = append(grp.Bindings, snapshot.ProofBinding{
					ID:        "binding:contract:" + name,
					Subject:   subj,
					Criterion: crit,
					Candidate: snapshot.BindingCandidate{ObservedHeadSHA: headSHA, WorktreeRef: sc.Source.Branch},
					Evidence: snapshot.BindingEvidence{
						RecordKind:    "missing_evidence",
						Surface:       name,
						CoverageScope: name,
						ObservedAt:    sc.ObservedAt,
						Freshness:     "missing",
					},
					Stage:               snapshot.StageRequired,
					Progression:         snapshot.BuildProgressionSteps(req, snapshot.StageRequired, snapshot.ApplicabilityMissingBinding, "unknown", "git:.decapod/config.toml", reason),
					Applicability:       snapshot.ApplicabilityMissingBinding,
					ApplicabilityReason: reason,
					SourceAnchor:        "git:.decapod/config.toml#" + name,
				})
			}
		}
		grp.Stages = buildSceneStages(grp.ID, nil, decisions, witnesses, nil, grp.Bindings)
		finalizeSceneGroup(&grp)
		out.Groups = append(out.Groups, grp)
	}

	for _, pe := range proofEvents {
		if consumedProofEvents[pe.Key.ID] {
			continue
		}
		claimID := strField(pe.Fields, "claim_id")
		subj := snapshot.BindingSubject{Kind: "unknown", ID: claimID, Label: "Unlinked claim " + claimID, WorktreeBranch: sc.Source.Branch}
		crit := snapshot.BindingCriterion{ID: "unrelated:" + pe.Key.ID, Kind: "unlinked", Required: false, Description: "Proof event targets a claim absent from observed obligations/claims"}
		b := buildSceneProofEventBinding(pe, crit, subj, headSHA, freshness, sc.ObservedAt, contradictedCanon[pe.CanonicalID], false)
		out.Bindings = append(out.Bindings, b)
		out.Separated.UnrelatedChecks = append(out.Separated.UnrelatedChecks, snapshot.SeparatedDomainRecord{
			ID:             pe.Key.ID,
			RecordKind:     "proof_event",
			Title:          pe.Label,
			TargetRef:      claimID,
			RecordedStatus: strField(pe.Fields, "result"),
			Applicability:  b.Applicability,
			Reason:         b.ApplicabilityReason,
			CandidateSHA:   bindingCandidateSHA(pe.CandidateBinding),
			RecordedAt:     pe.CreatedAt,
			SourceAnchor:   b.SourceAnchor,
		})
	}

	for _, g := range out.Groups {
		out.Bindings = append(out.Bindings, g.Bindings...)
	}

	out.Summary = snapshot.ComputeConstellationSummary(&out)
	out.EnsureNonNilSlices()
	return out
}

func evaluateSceneProofEventApplicability(pe SceneEntity, headSHA, freshness string, hasContra, inScope bool) (snapshot.ProofApplicability, string) {
	if !inScope {
		return snapshot.ApplicabilityUnrelated, "Proof event targets a claim outside observed obligations and claims; cannot certify unrelated obligations."
	}
	res := strField(pe.Fields, "result")
	tok := snapshot.ClassifyStatusToken(res)
	if hasContra || hasEpistemicFlag(pe.EpistemicFlags, "contradictory") {
		return snapshot.ApplicabilityContradicted, "Contradictory passing and failing proof_events recorded for the same claim."
	}
	switch tok {
	case "skipped":
		return snapshot.ApplicabilitySkipped, "Proof event was skipped; skipped checks cannot prove a claim."
	case "pending", "running":
		return snapshot.ApplicabilityPending, "Proof event is pending or currently running."
	case "failed":
		return snapshot.ApplicabilityContradicted, "Proof event failed and refutes the claim."
	case "stale", "revoked":
		return snapshot.ApplicabilityStale, "Proof event is stale or revoked."
	}
	candSHA := bindingCandidateSHA(pe.CandidateBinding)
	if tok == "passed" {
		if candSHA == "" {
			return snapshot.ApplicabilityMissingBinding, "proof_events row passed without immutable candidate SHA / receipt binding; canonical receipt readback required."
		}
		matches, known, _ := snapshot.CompareCandidateToHead(candSHA, headSHA)
		if !known || matches == nil {
			return snapshot.ApplicabilityMissingBinding, "Cannot canonically compare proof_event candidate SHA against observed HEAD."
		}
		if !*matches {
			return snapshot.ApplicabilityWrongCandidate, fmt.Sprintf("Passing proof_event is bound to candidate %s != observed HEAD %s.", shortSHA(candSHA), shortSHA(headSHA))
		}
		if freshness == "stale" {
			return snapshot.ApplicabilityStale, "Observation freshness is stale; refresh before trusting current proof."
		}
		return snapshot.ApplicabilityApplicable, fmt.Sprintf("Canonical proof_event passed and matches observed HEAD %s.", shortSHA(headSHA))
	}
	return snapshot.ApplicabilityMissingBinding, "Proof event has unrecognized or incomplete execution outcome."
}

func buildSceneProofEventBinding(pe SceneEntity, crit snapshot.BindingCriterion, subj snapshot.BindingSubject, headSHA, freshness, observedAt, contraID string, inScope bool) snapshot.ProofBinding {
	res := strField(pe.Fields, "result")
	tok := snapshot.ClassifyStatusToken(res)
	surface := strField(pe.Fields, "surface")
	app, reason := evaluateSceneProofEventApplicability(pe, headSHA, freshness, contraID != "", inScope)
	candSHA := bindingCandidateSHA(pe.CandidateBinding)
	matches, _, hist := snapshot.CompareCandidateToHead(candSHA, headSHA)

	stage := snapshot.StageResult
	switch app {
	case snapshot.ApplicabilityApplicable:
		stage = snapshot.StageProofBinding
	case snapshot.ApplicabilityPending:
		if tok == "running" {
			stage = snapshot.StageRunning
		} else {
			stage = snapshot.StagePlanned
		}
	}
	var cids []string
	if contraID != "" {
		cids = []string{contraID}
	}
	nonProof := ""
	if app == snapshot.ApplicabilityUnrelated {
		nonProof = "Out-of-scope proof_event cannot prove an unrelated obligation."
	}
	anchor := entitySourceAnchor(pe)
	return snapshot.ProofBinding{
		ID:        "binding:" + crit.ID + ":" + pe.Key.ID,
		Subject:   subj,
		Criterion: crit,
		Candidate: snapshot.BindingCandidate{
			CandidateSHA:    candSHA,
			TreeSHA:         bindingTreeSHA(pe.CandidateBinding),
			BaseSHA:         bindingBaseSHA(pe.CandidateBinding),
			ObservedHeadSHA: headSHA,
			WorktreeRef:     subj.WorktreeBranch,
			MatchesHeadSHA:  matches,
			HistoricalHead:  hist,
		},
		Evidence: snapshot.BindingEvidence{
			EvidenceID:     pe.Key.ID,
			RecordKind:     "proof_event",
			Authority:      string(pe.Authority),
			Producer:       surface,
			Surface:        surface,
			Environment:    surface,
			AssuranceClass: surface,
			CoverageScope:  strField(pe.Fields, "claim_id"),
			ReceiptID:      bindingReceiptID(pe.CandidateBinding),
			ReceiptSource:  anchor,
			RecordedStatus: res,
			RecordedAt:     pe.CreatedAt,
			ObservedAt:     observedAt,
			Freshness:      applicabilityToFreshness(app, hist),
			CanonicalBound: app == snapshot.ApplicabilityApplicable,
		},
		Stage:               stage,
		Progression:         snapshot.BuildProgressionSteps(crit.Required, stage, app, tok, anchor, reason),
		Applicability:       app,
		ApplicabilityReason: reason,
		NonProofReason:      nonProof,
		ContradictionIDs:    cids,
		SourceAnchor:        anchor,
	}
}

func evaluateSceneTaskVerifApplicability(tv SceneEntity, headSHA, freshness string, now time.Time, hasContra bool) (snapshot.ProofApplicability, string) {
	status := strField(tv.Fields, "last_verified_status")
	tok := snapshot.ClassifyStatusToken(status)
	if hasContra || hasEpistemicFlag(tv.EpistemicFlags, "contradictory") || tv.EpistemicState == "contradictory" {
		return snapshot.ApplicabilityContradicted, "task_verification contradicts tracked .decapod/governance.json validation failure."
	}
	switch tok {
	case "skipped":
		return snapshot.ApplicabilitySkipped, "Task verification was skipped; cannot certify task completion."
	case "pending", "running":
		return snapshot.ApplicabilityPending, "Task verification is pending or running."
	case "failed":
		return snapshot.ApplicabilityContradicted, "Task verification recorded a failing status."
	}
	if tv.CandidateBinding != nil {
		if tv.CandidateBinding.RevisionMismatch || tv.CandidateBinding.LeaseMismatch || hasEpistemicFlag(tv.EpistemicFlags, "mismatched_fence") {
			return snapshot.ApplicabilityStale, "Task verification revision or lease generation fence no longer matches authoritative task state."
		}
	}
	if tok == "passed" {
		candSHA := bindingCandidateSHA(tv.CandidateBinding)
		if candSHA == "" || hasEpistemicFlag(tv.EpistemicFlags, "unbound_candidate") {
			return snapshot.ApplicabilityMissingBinding, "Task verification passed without candidate_sha in verification_artifacts."
		}
		matches, known, _ := snapshot.CompareCandidateToHead(candSHA, headSHA)
		if !known || matches == nil {
			if tv.CandidateBinding != nil && tv.CandidateBinding.MatchesHeadSHA != nil && !*tv.CandidateBinding.MatchesHeadSHA {
				return snapshot.ApplicabilityWrongCandidate, fmt.Sprintf("Task verification bound to candidate %s != observed HEAD %s.", shortSHA(candSHA), shortSHA(headSHA))
			}
			return snapshot.ApplicabilityMissingBinding, "Cannot canonically compare verification candidate SHA against observed HEAD."
		}
		if !*matches {
			return snapshot.ApplicabilityWrongCandidate, fmt.Sprintf("Task verification passed on candidate %s, not observed HEAD %s; wrong-SHA green check rejected as current proof.", shortSHA(candSHA), shortSHA(headSHA))
		}

		if days, ok := int64Field(tv.Fields, "verification_policy_days"); ok && days > 0 && tv.UpdatedAt != "" {
			if parsed, err := time.Parse(time.RFC3339, tv.UpdatedAt); err == nil {
				if parsed.Add(time.Duration(days) * 24 * time.Hour).Before(now) {
					return snapshot.ApplicabilityStale, fmt.Sprintf("Task verification exceeded %d-day verification policy freshness window.", days)
				}
			}
		}
		if freshness == "stale" {
			return snapshot.ApplicabilityStale, "Observation freshness is stale."
		}
		return snapshot.ApplicabilityApplicable, fmt.Sprintf("Task verification artifact canonically matches HEAD %s and current custody fence.", shortSHA(headSHA))
	}
	return snapshot.ApplicabilityMissingBinding, "Task verification has no terminal passing verdict."
}

func buildSceneTaskVerifBinding(tv SceneEntity, crit snapshot.BindingCriterion, subj snapshot.BindingSubject, taskEnt, wtEnt SceneEntity, headSHA, freshness string, now time.Time, observedAt, contraID string) snapshot.ProofBinding {
	status := strField(tv.Fields, "last_verified_status")
	tok := snapshot.ClassifyStatusToken(status)
	app, reason := evaluateSceneTaskVerifApplicability(tv, headSHA, freshness, now, contraID != "")
	candSHA := bindingCandidateSHA(tv.CandidateBinding)
	matches, _, hist := snapshot.CompareCandidateToHead(candSHA, headSHA)
	if tv.CandidateBinding != nil && tv.CandidateBinding.MatchesHeadSHA != nil && !*tv.CandidateBinding.MatchesHeadSHA {
		f := false
		matches = &f
		hist = true
	}

	stage := snapshot.StageResult
	if app == snapshot.ApplicabilityApplicable {
		stage = snapshot.StageProofBinding
	} else if app == snapshot.ApplicabilityPending {
		if tok == "running" {
			stage = snapshot.StageRunning
		} else {
			stage = snapshot.StagePlanned
		}
	}

	var policyDays int64
	policyExpired := false
	if days, ok := int64Field(tv.Fields, "verification_policy_days"); ok && days > 0 {
		policyDays = days
		if tv.UpdatedAt != "" {
			if parsed, err := time.Parse(time.RFC3339, tv.UpdatedAt); err == nil && parsed.Add(time.Duration(days)*24*time.Hour).Before(now) {
				policyExpired = true
			}
		}
	}
	var taskRev, leaseGen *int64
	var revMismatch, leaseMismatch bool
	if tv.CandidateBinding != nil {
		taskRev = tv.CandidateBinding.TaskRevision
		leaseGen = tv.CandidateBinding.LeaseGeneration
		revMismatch = tv.CandidateBinding.RevisionMismatch
		leaseMismatch = tv.CandidateBinding.LeaseMismatch
	}
	custodyAgent := ""
	custodyState := ""
	if taskEnt.TaskCustody != nil {
		custodyAgent = taskEnt.TaskCustody.PrimaryCustody
		custodyState = taskEnt.TaskCustody.LeaseLifecycle
	}
	if wtEnt.Key.ID != "" {
		if custodyAgent == "" {
			custodyAgent = strField(wtEnt.Fields, "agent_id")
		}
		if custodyState == "" {
			custodyState = wtEnt.EpistemicState
		}
	}

	var cids []string
	if contraID != "" {
		cids = []string{contraID}
	}
	anchor := entitySourceAnchor(tv)
	return snapshot.ProofBinding{
		ID:        "binding:" + crit.ID + ":" + tv.Key.ID,
		Subject:   subj,
		Criterion: crit,
		Candidate: snapshot.BindingCandidate{
			CandidateSHA:    candSHA,
			TreeSHA:         bindingTreeSHA(tv.CandidateBinding),
			BaseSHA:         bindingBaseSHA(tv.CandidateBinding),
			ObservedHeadSHA: headSHA,
			WorktreeRef:     subj.WorktreeBranch,
			MatchesHeadSHA:  matches,
			HistoricalHead:  hist,
		},
		PolicyCustody: snapshot.BindingPolicyCustody{
			CustodyAgent:            custodyAgent,
			CustodyState:            custodyState,
			TaskRevision:            taskRev,
			ObservedTaskRevision:    taskEnt.Revision,
			LeaseGeneration:         leaseGen,
			ObservedLeaseGeneration: taskEnt.LeaseGeneration,
			RevisionMismatch:        revMismatch,
			LeaseMismatch:           leaseMismatch,
			PolicyWindowDays:        policyDays,
			PolicyExpired:           policyExpired,
		},
		Evidence: snapshot.BindingEvidence{
			EvidenceID:     "verify:" + tv.Key.ID,
			RecordKind:     "task_verification",
			Authority:      string(tv.Authority),
			Producer:       "task_verification",
			Surface:        "verification_artifacts",
			Environment:    "decapod-kernel",
			AssuranceClass: "task_verification",
			CoverageScope:  tv.Key.ID,
			ReceiptID:      bindingReceiptID(tv.CandidateBinding),
			ReceiptSource:  anchor,
			RecordedStatus: status,
			RecordedAt:     tv.UpdatedAt,
			ObservedAt:     observedAt,
			Freshness:      applicabilityToFreshness(app, hist),
			CanonicalBound: app == snapshot.ApplicabilityApplicable,
		},
		Stage:               stage,
		Progression:         snapshot.BuildProgressionSteps(crit.Required, stage, app, tok, anchor, reason),
		Applicability:       app,
		ApplicabilityReason: reason,
		ContradictionIDs:    cids,
		SourceAnchor:        anchor,
	}
}

func evaluateSceneGovernanceReceiptApplicability(gov SceneEntity, headSHA, freshness string) (snapshot.ProofApplicability, string) {
	status := strField(gov.Fields, "validation_status")
	tok := snapshot.ClassifyStatusToken(status)
	switch tok {
	case "failed":
		return snapshot.ApplicabilityContradicted, "Tracked .decapod/governance.json validation receipt failed."
	case "skipped":
		return snapshot.ApplicabilitySkipped, "Tracked governance validation was skipped."
	case "pending", "running":
		return snapshot.ApplicabilityPending, "Tracked governance validation is pending or running."
	}
	candSHA := bindingCandidateSHA(gov.CandidateBinding)
	if tok == "passed" {
		if candSHA == "" {
			return snapshot.ApplicabilityMissingBinding, "governance.json validation passed without candidate_sha."
		}
		matches, known, _ := snapshot.CompareCandidateToHead(candSHA, headSHA)
		if !known || matches == nil {
			if gov.CandidateBinding != nil && gov.CandidateBinding.MatchesHeadSHA != nil && !*gov.CandidateBinding.MatchesHeadSHA {
				return snapshot.ApplicabilityWrongCandidate, fmt.Sprintf("governance.json receipt bound to candidate %s != observed HEAD %s.", shortSHA(candSHA), shortSHA(headSHA))
			}
			return snapshot.ApplicabilityMissingBinding, "Cannot compare governance.json candidate SHA against observed HEAD."
		}
		if !*matches {
			return snapshot.ApplicabilityWrongCandidate, fmt.Sprintf("governance.json receipt bound to candidate %s != observed HEAD %s.", shortSHA(candSHA), shortSHA(headSHA))
		}
		if freshness == "stale" {
			return snapshot.ApplicabilityStale, "Observation freshness is stale."
		}
		return snapshot.ApplicabilityApplicable, fmt.Sprintf("Canonical governance.json receipt matches observed HEAD %s.", shortSHA(headSHA))
	}
	return snapshot.ApplicabilityMissingBinding, "No terminal passing validation receipt in .decapod/governance.json."
}

func buildSceneGovernanceReceiptBinding(gov SceneEntity, crit snapshot.BindingCriterion, subj snapshot.BindingSubject, headSHA, freshness, observedAt string) snapshot.ProofBinding {
	status := strField(gov.Fields, "validation_status")
	tok := snapshot.ClassifyStatusToken(status)
	app, reason := evaluateSceneGovernanceReceiptApplicability(gov, headSHA, freshness)
	candSHA := bindingCandidateSHA(gov.CandidateBinding)
	matches, _, hist := snapshot.CompareCandidateToHead(candSHA, headSHA)
	stage := snapshot.StageResult
	if app == snapshot.ApplicabilityApplicable {
		stage = snapshot.StageProofBinding
	} else if app == snapshot.ApplicabilityPending {
		stage = snapshot.StagePlanned
	}
	anchor := entitySourceAnchor(gov)
	return snapshot.ProofBinding{
		ID:        "binding:governance:" + firstNonEmptyStr(strField(gov.Fields, "receipt_id"), "receipt"),
		Subject:   subj,
		Criterion: crit,
		Candidate: snapshot.BindingCandidate{
			CandidateSHA:    candSHA,
			TreeSHA:         strField(gov.Fields, "tree_sha"),
			BaseSHA:         strField(gov.Fields, "base_sha"),
			ObservedHeadSHA: headSHA,
			WorktreeRef:     subj.WorktreeBranch,
			MatchesHeadSHA:  matches,
			HistoricalHead:  hist,
		},
		Evidence: snapshot.BindingEvidence{
			EvidenceID:     firstNonEmptyStr(strField(gov.Fields, "receipt_id"), "governance.json"),
			RecordKind:     "governance_receipt",
			Authority:      string(gov.Authority),
			Producer:       "decapod-validate",
			Surface:        "governance.json",
			Environment:    "decapod-kernel",
			AssuranceClass: "canonical_validation",
			CoverageScope:  "repository",
			ReceiptID:      strField(gov.Fields, "receipt_id"),
			ReceiptSource:  anchor,
			RecordedStatus: status,
			RecordedAt:     gov.UpdatedAt,
			ObservedAt:     observedAt,
			Freshness:      applicabilityToFreshness(app, hist),
			CanonicalBound: app == snapshot.ApplicabilityApplicable,
		},
		Stage:               stage,
		Progression:         snapshot.BuildProgressionSteps(crit.Required, stage, app, tok, anchor, reason),
		Applicability:       app,
		ApplicabilityReason: reason,
		SourceAnchor:        anchor,
	}
}

func buildSceneStages(
	subjectID string,
	approvals []SceneEntity,
	decisions []SceneEntity,
	witnesses []SceneEntity,
	task *SceneEntity,
	bindings []snapshot.ProofBinding,
) snapshot.DecisionEffectProofStages {
	admission := snapshot.StageEvidenceSummary{State: "missing", Summary: "No pre-action approval or decision observed."}
	if len(approvals) > 0 {
		var ids []string
		revoked := false
		for _, a := range approvals {
			ids = append(ids, a.Key.ID)
			if a.EpistemicState == "revoked" || hasEpistemicFlag(a.EpistemicFlags, "revoked") {
				revoked = true
			}
		}
		admission.RecordIDs = ids
		admission.SourceRef = entitySourceAnchor(approvals[0])
		if revoked {
			admission.State = "revoked"
			admission.Summary = "Approval was revoked; does not authorize current action."
		} else {
			admission.State = "observed"
			admission.Summary = fmt.Sprintf("%d action approval(s) recorded (admission only, not delivery proof).", len(ids))
		}
	} else if len(decisions) > 0 {
		admission.State = "observed"
		admission.RecordIDs = []string{decisions[0].Key.ID}
		admission.SourceRef = entitySourceAnchor(decisions[0])
		admission.Summary = fmt.Sprintf("%d architectural decision(s) recorded.", len(decisions))
	}

	effect := snapshot.StageEvidenceSummary{State: "missing", Summary: "No terminal effect receipt observed."}
	for _, w := range witnesses {
		if strField(w.Fields, "subject_id") == subjectID || w.Key.ID == subjectID {
			effect.State = "observed"
			effect.RecordIDs = append(effect.RecordIDs, w.Key.ID)
			effect.SourceRef = entitySourceAnchor(w)
			effect.Summary = fmt.Sprintf("Action witness %s recorded (%s).", w.Key.ID, w.EpistemicState)
		}
	}
	if effect.State == "missing" && task != nil {
		effect.RecordIDs = []string{task.Key.ID}
		effect.SourceRef = entitySourceAnchor(*task)
		if task.TaskCustody != nil {
			effect.Custody = task.TaskCustody.PrimaryCustody
		}
		switch snapshot.NormalizeTaskStatus(task.EpistemicState) {
		case "done", "closed":
			effect.State = "observed"
			effect.Summary = fmt.Sprintf("Task %s reports terminal status %q (awaits independent proof).", task.Key.ID, task.EpistemicState)
		case "blocked":
			effect.State = "denied"
			effect.Summary = fmt.Sprintf("Task %s is blocked.", task.Key.ID)
		case "in_progress":
			effect.State = "pending"
			effect.Summary = fmt.Sprintf("Task %s is in progress.", task.Key.ID)
		}
	} else if effect.State == "missing" && len(approvals) > 0 {
		effect.Summary = "Permitted action has no effect receipt; not complete."
	}

	verification := snapshot.StageEvidenceSummary{State: "missing", Summary: "No verification execution recorded."}
	var verIDs []string
	hasPass, hasFail, hasSkip, hasPending := false, false, false, false
	for _, b := range bindings {
		if b.Evidence.RecordKind == "missing_evidence" || b.Evidence.RecordKind == "claim" {
			continue
		}
		verIDs = append(verIDs, b.Evidence.EvidenceID)
		switch snapshot.ClassifyStatusToken(b.Evidence.RecordedStatus) {
		case "passed":
			hasPass = true
		case "failed":
			hasFail = true
		case "skipped":
			hasSkip = true
		case "pending", "running":
			hasPending = true
		}
	}
	if len(verIDs) > 0 {
		verification.RecordIDs = verIDs
		switch {
		case hasPass && hasFail:
			verification.State = "contradicted"
			verification.Summary = "Conflicting pass and fail verification assertions exist."
		case hasFail:
			verification.State = "contradicted"
			verification.Summary = "Verification execution failed."
		case hasPass:
			verification.State = "observed"
			verification.Summary = fmt.Sprintf("%d passing verification assertion(s) observed.", len(verIDs))
		case hasSkip:
			verification.State = "stale"
			verification.Summary = "Verification check was skipped."
		case hasPending:
			verification.State = "pending"
			verification.Summary = "Verification check is pending or running."
		default:
			verification.State = "observed"
			verification.Summary = fmt.Sprintf("%d verification record(s) observed.", len(verIDs))
		}
	}

	indProof := snapshot.StageEvidenceSummary{State: "missing", Summary: "No canonically bound current proof for observed HEAD."}
	var appIDs []string
	hasHist, hasContra, hasStale := false, false, false
	for _, b := range bindings {
		switch b.Applicability {
		case snapshot.ApplicabilityApplicable:
			appIDs = append(appIDs, b.Evidence.EvidenceID)
			if indProof.SourceRef == "" {
				indProof.SourceRef = b.Evidence.ReceiptSource
			}
		case snapshot.ApplicabilityWrongCandidate:
			hasHist = true
		case snapshot.ApplicabilityContradicted:
			hasContra = true
		case snapshot.ApplicabilityStale:
			hasStale = true
		}
	}
	switch {
	case hasContra:
		indProof.State = "contradicted"
		indProof.Summary = "Contradicted or failing evidence blocks independent current proof."
	case len(appIDs) > 0 && snapshot.ConservativeGroupApplicability(bindings) == snapshot.ApplicabilityApplicable:
		indProof.State = "verified_current"
		indProof.RecordIDs = appIDs
		indProof.Summary = fmt.Sprintf("%d canonically bound proof receipt(s) match observed HEAD.", len(appIDs))
	case hasHist:
		indProof.State = "historical"
		indProof.Summary = "Historical proof exists for a prior candidate SHA; current HEAD remains unproven."
	case hasStale:
		indProof.State = "stale"
		indProof.Summary = "Recorded proof is stale, expired, or fence-mismatched."
	}

	return snapshot.DecisionEffectProofStages{
		Admission:        admission,
		Effect:           effect,
		Verification:     verification,
		IndependentProof: indProof,
	}
}

func finalizeSceneGroup(g *snapshot.ConstellationGroup) {
	reqCount, optCount, appCount := 0, 0, 0
	for _, b := range g.Bindings {
		if b.Criterion.Required {
			reqCount++
		} else {
			optCount++
		}
		if b.Applicability == snapshot.ApplicabilityApplicable {
			appCount++
		}
	}
	g.RequiredChecksCount = reqCount
	g.OptionalChecksCount = optCount
	g.ApplicableCount = appCount
	g.ConservativeState = snapshot.ConservativeGroupApplicability(g.Bindings)
}

func sceneCoverageToFreshness(c CoverageState) string {
	switch c {
	case CoverageObserved:
		return "live"
	case CoverageStale:
		return "stale"
	case CoveragePartial, CoverageTruncated:
		return "degraded"
	default:
		return "disconnected"
	}
}

func applicabilityToFreshness(app snapshot.ProofApplicability, hist bool) string {
	switch {
	case app == snapshot.ApplicabilityApplicable:
		return "current"
	case app == snapshot.ApplicabilityWrongCandidate || hist:
		return "historical"
	case app == snapshot.ApplicabilityStale:
		return "stale"
	case app == snapshot.ApplicabilityMissingBinding:
		return "missing"
	default:
		return "unknown"
	}
}

func entitySourceAnchor(e SceneEntity) string {
	if e.Provenance.SourceLocation != "" {
		prefix := "sqlite:"
		if strings.HasPrefix(e.Provenance.Carrier, "git_") {
			prefix = "git:"
		}
		if e.Provenance.PrimaryKey != "" && e.Provenance.PrimaryKey != e.Provenance.SourceLocation {
			return prefix + e.Provenance.SourceLocation + "/" + e.Provenance.PrimaryKey
		}
		return prefix + e.Provenance.SourceLocation
	}
	return e.CanonicalID
}

func parseRequiredProofsList(raw string) []string {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" || trimmed == "[]" {
		return nil
	}
	var out []string
	if err := json.Unmarshal([]byte(trimmed), &out); err == nil {
		var clean []string
		for _, s := range out {
			if t := strings.TrimSpace(s); t != "" {
				clean = append(clean, t)
			}
		}
		return clean
	}
	return nil
}

func strField(fields map[string]any, key string) string {
	if fields == nil {
		return ""
	}
	if v, ok := fields[key]; ok && v != nil {
		return strings.TrimSpace(fmt.Sprint(v))
	}
	return ""
}

func int64Field(fields map[string]any, key string) (int64, bool) {
	if fields == nil {
		return 0, false
	}
	raw, ok := fields[key]
	if !ok || raw == nil {
		return 0, false
	}
	switch v := raw.(type) {
	case int64:
		return v, true
	case int:
		return int64(v), true
	case float64:
		return int64(v), true
	}
	return 0, false
}

func hasEpistemicFlag(flags []string, target string) bool {
	for _, f := range flags {
		if f == target {
			return true
		}
	}
	return false
}

func containsSceneEntityID(list []SceneEntity, id string) bool {
	for _, e := range list {
		if e.Key.ID == id {
			return true
		}
	}
	return false
}

func bindingCandidateSHA(b *CandidateBinding) string {
	if b == nil {
		return ""
	}
	return strings.TrimSpace(b.CandidateSHA)
}

func bindingTreeSHA(b *CandidateBinding) string {
	if b == nil {
		return ""
	}
	return strings.TrimSpace(b.TreeSHA)
}

func bindingBaseSHA(b *CandidateBinding) string {
	if b == nil {
		return ""
	}
	return strings.TrimSpace(b.BaseSHA)
}

func bindingReceiptID(b *CandidateBinding) string {
	if b == nil {
		return ""
	}
	return strings.TrimSpace(b.ReceiptID)
}

func firstSliceVal(list []string) string {
	if len(list) == 0 {
		return ""
	}
	return list[0]
}

func firstNonEmptyStr(vals ...string) string {
	for _, v := range vals {
		if s := strings.TrimSpace(v); s != "" {
			return s
		}
	}
	return ""
}
