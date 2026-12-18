package scene

import (
	"fmt"
	"sort"
	"strings"
	"time"
)

func BuildInterventionPreview(s Scene, req InterventionRequest, generatedAt time.Time) InterventionPreview {
	if generatedAt.IsZero() {
		generatedAt = time.Now().UTC()
	} else {
		generatedAt = generatedAt.UTC()
	}

	proposed := strings.TrimSpace(req.ProposedIntent)
	if proposed == "" {
		proposed = "inspect"
	}

	preview := InterventionPreview{
		SchemaVersion:          PreviewSchemaVersion,
		GeneratedAt:            generatedAt.Format(time.RFC3339),
		ReadOnly:               true,
		SelectionIsContextOnly: true,
		MutatingActionExecuted: false,
		ZeroCLICommands:        true,
		ProposedIntent:         proposed,
		Scope: InterventionScope{
			RepoScope:       s.Source.RepoScope,
			TenantScope:     s.Source.TenantScope,
			RepositoryName:  s.Source.RepositoryName,
			Branch:          s.Source.Branch,
			ObservedHeadSHA: s.Source.ObservedHeadSHA,
			Freshness:       s.Source.Coverage,
			ObservedAt:      s.ObservedAt,
		},
		ApplicableAuthority: ApplicableAuthority{
			SelectionIsContextOnly: true,
			AuthorizedToPreview:    false,
			FreshIntentRequired:    true,
			GovernedExecutionPath:  "authenticated_pincher_amnion_governed_intent",
		},
		KnownConsequences:       []ConsequenceItem{},
		ConditionalConsequences: []ConsequenceItem{},
		Alternatives:            []InterventionOption{},
		Uncertainty:             []UnknownDisclosure{},
		EvidenceRefs:            []string{},
	}

	if s.Source.Coverage == CoverageDenied || s.Source.Coverage == CoverageMissing {
		preview.ApplicableAuthority.DenialReason = fmt.Sprintf("Scene observation is %s; intervention preview refused.", s.Source.Coverage)
		preview.Notice = preview.ApplicableAuthority.DenialReason
		preview.Uncertainty = append(preview.Uncertainty, UnknownDisclosure{
			UnknownID:   "unknown:scene_unavailable",
			Kind:        "tenant_denied",
			Coverage:    s.Source.Coverage,
			Description: preview.ApplicableAuthority.DenialReason,
		})
		return preview
	}

	if reqTenant := strings.TrimSpace(req.TenantScope); reqTenant != "" && s.Source.TenantScope != "" && !strings.EqualFold(reqTenant, s.Source.TenantScope) {
		preview.ApplicableAuthority.DenialReason = fmt.Sprintf("Tenant scope %q is not authorized for repository tenant %q.", reqTenant, s.Source.TenantScope)
		preview.Notice = preview.ApplicableAuthority.DenialReason
		preview.Uncertainty = append(preview.Uncertainty, UnknownDisclosure{
			UnknownID:   "unknown:tenant_denied",
			Kind:        "tenant_denied",
			Coverage:    CoverageDenied,
			Description: preview.ApplicableAuthority.DenialReason,
		})
		return preview
	}
	if len(req.AllowedRepos) > 0 {
		allowed := false
		for _, r := range req.AllowedRepos {
			if strings.EqualFold(strings.TrimSpace(r), strings.TrimSpace(s.Source.RepoScope)) {
				allowed = true
				break
			}
		}
		if !allowed {
			preview.ApplicableAuthority.DenialReason = fmt.Sprintf("Repository scope %q is outside authorized preview scope.", s.Source.RepoScope)
			preview.Notice = preview.ApplicableAuthority.DenialReason
			preview.Uncertainty = append(preview.Uncertainty, UnknownDisclosure{
				UnknownID:   "unknown:repo_scope_denied",
				Kind:        "scope_mismatch",
				Coverage:    CoverageDenied,
				Description: preview.ApplicableAuthority.DenialReason,
			})
			return preview
		}
	}
	if reqRepo := strings.TrimSpace(req.RepoScope); reqRepo != "" && !strings.EqualFold(reqRepo, strings.TrimSpace(s.Source.RepoScope)) {
		preview.ApplicableAuthority.DenialReason = fmt.Sprintf("Requested subject repo_scope %q does not match active scene repo_scope %q.", reqRepo, s.Source.RepoScope)
		preview.Notice = preview.ApplicableAuthority.DenialReason
		preview.Uncertainty = append(preview.Uncertainty, UnknownDisclosure{
			UnknownID:   "unknown:subject_repo_mismatch",
			Kind:        "scope_mismatch",
			Coverage:    CoverageDenied,
			Description: preview.ApplicableAuthority.DenialReason,
		})
		return preview
	}

	targetCID := strings.TrimSpace(req.CanonicalID)
	if targetCID == "" && strings.TrimSpace(req.EntityKind) != "" && strings.TrimSpace(req.EntityID) != "" {
		rs := strings.TrimSpace(req.RepoScope)
		if rs == "" {
			rs = s.Source.RepoScope
		}
		targetCID = RecordKey{Kind: req.EntityKind, RepoScope: rs, ID: req.EntityID}.CanonicalID()
	}

	var subjectEntity *SceneEntity
	for i := range s.Entities {
		e := &s.Entities[i]
		if targetCID != "" && e.CanonicalID == targetCID {

			if strings.TrimSpace(req.EntityKind) != "" && !strings.EqualFold(req.EntityKind, e.Key.Kind) {
				break
			}
			if strings.TrimSpace(req.EntityID) != "" && req.EntityID != e.Key.ID {
				break
			}
			subjectEntity = e
			break
		}
	}

	if subjectEntity == nil {
		preview.ApplicableAuthority.DenialReason = "Requested typed subject was not found in the authorized observation scope."
		preview.Notice = preview.ApplicableAuthority.DenialReason
		preview.Uncertainty = append(preview.Uncertainty, UnknownDisclosure{
			UnknownID:   "unknown:subject_not_found",
			Kind:        "missing_baseline",
			Coverage:    CoverageMissing,
			Description: "No matching record exists in the current authorized observation for the supplied typed subject reference.",
		})
		return preview
	}

	ref := subjectRefForEntity(s, *subjectEntity)
	preview.SubjectFound = true
	preview.Subject = ref
	preview.ApplicableAuthority.SubjectAuthority = subjectEntity.Authority
	preview.ApplicableAuthority.AuthorizedToPreview = true
	preview.EvidenceRefs = appendUniqueStr(preview.EvidenceRefs, subjectEntity.CanonicalID)

	expectedRev := strings.TrimSpace(req.ExpectedRevision)
	if expectedRev == "" || strings.EqualFold(expectedRev, ref.Revision) || strings.EqualFold(expectedRev, s.Source.ObservedHeadSHA) {
		preview.RevisionMatched = true
	} else {
		preview.RevisionMatched = false
		preview.Uncertainty = append(preview.Uncertainty, UnknownDisclosure{
			UnknownID:   "unknown:expected_revision_drift",
			Kind:        "revision_drift",
			Coverage:    CoverageStale,
			Description: fmt.Sprintf("Selected revision %q no longer matches currently observed revision %q; refresh before initiating governed intent.", expectedRev, ref.Revision),
			AffectedIDs: []string{subjectEntity.CanonicalID},
		})
	}

	var dependentIDs []string
	var dependencyIDs []string
	for _, ed := range s.Edges {
		if ed.ToCanonicalID == subjectEntity.CanonicalID {
			dependentIDs = appendUniqueStr(dependentIDs, ed.FromCanonicalID)
			preview.EvidenceRefs = appendUniqueStr(preview.EvidenceRefs, ed.EdgeID)
		}
		if ed.FromCanonicalID == subjectEntity.CanonicalID {
			dependencyIDs = appendUniqueStr(dependencyIDs, ed.ToCanonicalID)
			preview.EvidenceRefs = appendUniqueStr(preview.EvidenceRefs, ed.EdgeID)
		}
	}
	sort.Strings(dependentIDs)
	sort.Strings(dependencyIDs)

	preview.KnownConsequences = append(preview.KnownConsequences, ConsequenceItem{
		Kind:        "known",
		Basis:       BasisValidatedRef,
		Summary:     fmt.Sprintf("Previewing %s %q is strictly read-only and leaves repository state, leases, and proofs unchanged.", subjectEntity.Key.Kind, subjectEntity.Label),
		AffectedIDs: []string{subjectEntity.CanonicalID},
	})
	if subjectEntity.TaskCustody != nil && subjectEntity.TaskCustody.PrimaryCustody != "" {
		preview.KnownConsequences = append(preview.KnownConsequences, ConsequenceItem{
			Kind:        "known",
			Basis:       BasisValidatedRef,
			Summary:     fmt.Sprintf("Primary custody is currently held by %q (lease_generation=%s); any custody change requires a fresh governed intent bound to this revision.", subjectEntity.TaskCustody.PrimaryCustody, fmtInt64Ptr(subjectEntity.LeaseGeneration)),
			AffectedIDs: []string{subjectEntity.CanonicalID},
		})
	}
	if subjectEntity.Authority == AuthorityDerivedCache || subjectEntity.Authority == AuthorityAdvisoryKnowledge {
		preview.KnownConsequences = append(preview.KnownConsequences, ConsequenceItem{
			Kind:        "known",
			Basis:       BasisInferredRef,
			Summary:     fmt.Sprintf("Record authority is %s (non-authoritative); supervisory action should target the underlying authoritative source record rather than a derived cache or advisory note.", subjectEntity.Authority),
			AffectedIDs: []string{subjectEntity.CanonicalID},
		})
	}

	if len(dependentIDs) > 0 {
		preview.ConditionalConsequences = append(preview.ConditionalConsequences, ConsequenceItem{
			Kind:        "conditional",
			Basis:       BasisPotentialConsequence,
			Summary:     fmt.Sprintf("If a governed change modifies or pauses %s, %d connected dependent record(s) may require re-evaluation or re-verification.", subjectEntity.Key.ID, len(dependentIDs)),
			AffectedIDs: dependentIDs,
			Condition:   "Applies only if a fresh governed intent modifies this subject.",
		})
	}
	if len(dependencyIDs) > 0 {
		preview.ConditionalConsequences = append(preview.ConditionalConsequences, ConsequenceItem{
			Kind:        "conditional",
			Basis:       BasisPotentialConsequence,
			Summary:     fmt.Sprintf("Subject references %d upstream dependency or provenance record(s) whose revision bounds govern proof validity.", len(dependencyIDs)),
			AffectedIDs: dependencyIDs,
			Condition:   "Upstream changes may invalidate candidate-bound proof receipts.",
		})
	}
	if subjectEntity.InCycle {
		preview.ConditionalConsequences = append(preview.ConditionalConsequences, ConsequenceItem{
			Kind:        "conditional",
			Basis:       BasisPotentialConsequence,
			Summary:     fmt.Sprintf("Subject participates in %d preserved graph cycle(s); resolving ordering requires breaking or clarifying the cycle intentionally.", len(subjectEntity.CycleIDs)),
			AffectedIDs: subjectEntity.CycleIDs,
			Condition:   "Cycle members are mutually dependent.",
		})
	}

	if s.Source.Coverage == CoverageTruncated || s.Source.Coverage == CoveragePartial || s.Source.Coverage == CoverageStale {
		preview.Uncertainty = append(preview.Uncertainty, UnknownDisclosure{
			UnknownID:   "unknown:source_freshness",
			Kind:        "partial_observation",
			Coverage:    s.Source.Coverage,
			Description: fmt.Sprintf("Underlying observation has coverage=%s; additional connected records may exist outside returned pages.", s.Source.Coverage),
			AffectedIDs: []string{subjectEntity.CanonicalID},
		})
	}
	if subjectEntity.Coverage == CoverageMissing || subjectEntity.Coverage == CoverageStale {
		preview.Uncertainty = append(preview.Uncertainty, UnknownDisclosure{
			UnknownID:   "unknown:subject_coverage",
			Kind:        "orphaned_reference",
			Coverage:    subjectEntity.Coverage,
			Description: fmt.Sprintf("Selected subject has coverage=%s and epistemic_state=%s; live operational record may be retired or stale.", subjectEntity.Coverage, subjectEntity.EpistemicState),
			AffectedIDs: []string{subjectEntity.CanonicalID},
		})
	}
	for _, f := range s.Findings {
		if containsStr(f.AffectedEntities, subjectEntity.CanonicalID) {
			preview.EvidenceRefs = appendUniqueStr(preview.EvidenceRefs, f.FindingID)
			preview.Uncertainty = append(preview.Uncertainty, UnknownDisclosure{
				UnknownID:   "unknown:finding:" + f.FindingID,
				Kind:        f.Kind,
				Coverage:    CoveragePartial,
				Description: f.Title,
				AffectedIDs: f.AffectedEntities,
			})
		}
	}

	var matchedKernelDep *ActionableHumanDependency
	if req.KernelSupervisory != nil {
		for i := range req.KernelSupervisory.ActionableHumanDependencies {
			dep := &req.KernelSupervisory.ActionableHumanDependencies[i]
			depKind := strings.ToLower(strings.TrimSpace(dep.SubjectKind))
			if depKind == "todo" {
				depKind = "task"
			}
			if depKind == strings.ToLower(subjectEntity.Key.Kind) && strings.TrimSpace(dep.SubjectID) == subjectEntity.Key.ID {
				cp := *dep
				matchedKernelDep = &cp
				preview.KernelHumanDependency = matchedKernelDep
				for _, evRef := range dep.EvidenceRefs {
					preview.EvidenceRefs = appendUniqueStr(preview.EvidenceRefs, evRef)
				}
				for _, oc := range dep.OptionsAndConsequences {
					basis := BasisPotentialConsequence
					if oc.EpistemicClass == EpistemicObservedRecordedFact {
						basis = BasisValidatedRef
					}
					preview.ConditionalConsequences = append(preview.ConditionalConsequences, ConsequenceItem{
						Kind:      "conditional",
						Basis:     basis,
						Summary:   fmt.Sprintf("Kernel option %q: %s", oc.Option, oc.KnownConsequence),
						Condition: "Reported directly by Decapod observe.supervisory.",
					})
				}
				break
			}
		}
	}

	isQuiet := !isEntityActionable(*subjectEntity) && preview.RevisionMatched && matchedKernelDep == nil
	preview.Alternatives = buildInterventionOptions(*subjectEntity, isQuiet, matchedKernelDep)

	if matchedKernelDep != nil {
		preview.Notice = fmt.Sprintf("Kernel surfaced an admissible human dependency (%s): %s. Permitted continuation: %s", matchedKernelDep.Class, matchedKernelDep.DecisionQuestion, matchedKernelDep.PermittedContinuation)
	} else if isQuiet {
		preview.Notice = "Selected subject shows no structural exception markers or kernel human dependencies; autonomous continuation is equally clear and requires no supervisory interruption."
	} else {
		preview.Notice = "Selected subject carries structural exception or staleness markers; review consequences and choose either autonomous continuation or a fresh governed intent via the authenticated Pincher/Amnion surface."
	}

	sort.Strings(preview.EvidenceRefs)
	return preview
}

func buildInterventionOptions(e SceneEntity, isQuiet bool, kernelDep *ActionableHumanDependency) []InterventionOption {
	autonomousSummary := "Take no supervisory intervention and allow autonomous execution and scheduled verification gates to proceed under existing intent boundaries."
	if kernelDep != nil && strings.TrimSpace(kernelDep.PermittedContinuation) != "" {
		autonomousSummary = "Take no immediate supervisory action. Kernel-permitted continuation: " + strings.TrimSpace(kernelDep.PermittedContinuation)
	}
	opts := []InterventionOption{
		{
			OptionID:             "autonomous_continuation",
			Label:                "Autonomous Continuation (No Action)",
			IsAutonomousNoAction: true,
			RecommendedWhenQuiet: isQuiet,
			RequiresFreshIntent:  false,
			Summary:              autonomousSummary,
			ExpectedEffects: []string{
				"Zero interruption to active agent custody or running validation loops.",
				"Preserves current observation as read-only context without claiming approval.",
			},
			GovernancePath: "none_required_read_only_observation",
		},
		{
			OptionID:             "request_reverification",
			Label:                "Request Fresh Candidate Verification",
			IsAutonomousNoAction: false,
			RecommendedWhenQuiet: false,
			RequiresFreshIntent:  true,
			Summary:              "Initiate a fresh governed verification request bound to the current candidate revision through the authenticated Pincher/Amnion surface.",
			ExpectedEffects: []string{
				"Evaluates required proof checks against the exact current repository HEAD.",
				"Replaces stale or mismatched proof status only when fresh evidence passes.",
			},
			GovernancePath: "authenticated_pincher_amnion_governed_intent",
		},
		{
			OptionID:             "clarify_intent_boundary",
			Label:                "Clarify Intent or Scope Boundary",
			IsAutonomousNoAction: false,
			RecommendedWhenQuiet: false,
			RequiresFreshIntent:  true,
			Summary:              "Submit a typed clarification or scope refinement to the active governed workstream without manual command entry.",
			ExpectedEffects: []string{
				"Records a traceable intent refinement in repository governance state.",
				"Keeps downstream obligations and living specifications aligned with updated expectations.",
			},
			GovernancePath: "authenticated_pincher_amnion_governed_intent",
		},
	}

	if e.Key.Kind == "task" || e.Key.Kind == "authoring_binding" {
		opts = append(opts, InterventionOption{
			OptionID:             "reconcile_custody_fence",
			Label:                "Reconcile Custody or Lease Fence",
			IsAutonomousNoAction: false,
			RecommendedWhenQuiet: false,
			RequiresFreshIntent:  true,
			Summary:              "Request governed reconciliation of worktree custody or mismatched lease generation through the authenticated Pincher/Amnion control plane.",
			ExpectedEffects: []string{
				"Aligns worktree lease fencing epoch with authoritative task custody.",
				"Prevents stale or orphaned authoring bindings from submitting unverified changes.",
			},
			GovernancePath: "authenticated_pincher_amnion_governed_intent",
		})
	}
	return opts
}

func containsStr(list []string, target string) bool {
	for _, s := range list {
		if s == target {
			return true
		}
	}
	return false
}
