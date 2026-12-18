package scene

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

const ComprehensionEvaluationMode = "synthetic_deterministic_rubric_only"

type ComprehensionScenarioResult struct {
	ScenarioID               string   `json:"scenario_id"`
	Title                    string   `json:"title"`
	PerceptionPassed         bool     `json:"perception_passed"`
	ComprehensionPassed      bool     `json:"comprehension_passed"`
	ProjectionPassed         bool     `json:"projection_passed"`
	DisplayPosture           string   `json:"display_posture"`
	ZeroCLIVerified          bool     `json:"zero_cli_verified"`
	NoFakeScoringVerified    bool     `json:"no_fake_scoring_verified"`
	MarkersCount             int      `json:"markers_count"`
	EvidenceNotes            []string `json:"evidence_notes"`
}

type ComprehensionRubricReport struct {
	SchemaVersion               string                        `json:"schema_version"`
	EvaluationMode              string                        `json:"evaluation_mode"`
	HumanSessionClaimsSupported bool                          `json:"human_session_claims_supported"`
	ScientificBoundaryNotice    string                        `json:"scientific_boundary_notice"`
	ScenariosPassed             int                           `json:"scenarios_passed"`
	ScenariosTotal              int                           `json:"scenarios_total"`
	Scenarios                   []ComprehensionScenarioResult `json:"scenarios"`
}

var forbiddenCaseSensitiveTokens = []string{
	"decapod ",
	"DECAPOD_",
	"export ",
}

var forbiddenCaseInsensitiveTokens = []string{
	"decapod session",
	"decapod workspace",
	"decapod validate",
	"decapod todo",
	"decapod govern",
	"decapod rpc",
	"decapod init",
	"decapod observe ",
	"--approval-id",
	"--decision-id",
	"--actor maintainer",
	"--actor operator",
	"urgency_score",
	"manual receipt id",
	"paste receipt id",
}

func assertZeroForbiddenTokens(t *testing.T, label string, v any) bool {
	t.Helper()
	raw, err := json.Marshal(v)
	if err != nil {
		t.Fatalf("%s: marshal for P0 audit: %v", label, err)
	}
	payload := string(raw)
	for _, tok := range forbiddenCaseSensitiveTokens {
		if strings.Contains(payload, tok) {
			t.Fatalf("%s: P0/rubric invariant violation: forbidden token %q leaked into serialized output: %s", label, tok, payload)
		}
	}
	lower := strings.ToLower(payload)
	for _, tok := range forbiddenCaseInsensitiveTokens {
		if strings.Contains(lower, tok) {
			t.Fatalf("%s: P0/rubric invariant violation: forbidden token %q leaked into serialized output: %s", label, tok, payload)
		}
	}
	return true
}

func boolPtr(v bool) *bool { return &v }

func proofPtr(v ProofApplicability) *ProofApplicability { return &v }

func uint64Ptr(v uint64) *uint64 { return &v }

func buildAdverseEvalScene(repoScope, headSHA string) Scene {
	rev1 := int64(1)
	rev2 := int64(2)
	lease1 := int64(1)
	notMatches := false
	matches := true
	return Scene{
		SchemaVersion: SceneSchemaVersion,
		ObservedAt:    "2026-12-09T05:00:00Z",
		Source: ObservationSource{
			Mode:            "fixture",
			SnapshotID:      "snap_eval_01",
			RepoScope:       repoScope,
			TenantScope:     "org-qual",
			RepositoryName:  "qual-repo",
			Branch:          "agent/qual/supervisory-58",
			ObservedHeadSHA: headSHA,
			ReadOnly:        true,
			Coverage:        CoverageObserved,
		},
		Entities: []SceneEntity{
			{
				Key:            RecordKey{Kind: "decision", RepoScope: repoScope, ID: "DEC-auth-v1"},
				CanonicalID:    RecordKey{Kind: "decision", RepoScope: repoScope, ID: "DEC-auth-v1"}.CanonicalID(),
				Label:          "Legacy static token TTL (superseded)",
				Stratum:        StratumRoot,
				Authority:      AuthorityImmutableHistory,
				Coverage:       CoverageObserved,
				EpistemicState: "stale",
				EpistemicFlags: []string{"superseded"},
				Provenance:     ProvenanceRef{Carrier: "sqlite_table", SourceLocation: "decisions", PrimaryKey: "DEC-auth-v1"},
			},
			{
				Key:            RecordKey{Kind: "decision", RepoScope: repoScope, ID: "DEC-auth-v2"},
				CanonicalID:    RecordKey{Kind: "decision", RepoScope: repoScope, ID: "DEC-auth-v2"}.CanonicalID(),
				Label:          "Short-lived rotated session tokens",
				Stratum:        StratumRoot,
				Authority:      AuthorityImmutableHistory,
				Coverage:       CoverageObserved,
				EpistemicState: "recorded",
				Provenance:     ProvenanceRef{Carrier: "sqlite_table", SourceLocation: "decisions", PrimaryKey: "DEC-auth-v2"},
			},
			{
				Key:            RecordKey{Kind: "obligation", RepoScope: repoScope, ID: "OB-auth-1"},
				CanonicalID:    RecordKey{Kind: "obligation", RepoScope: repoScope, ID: "OB-auth-1"}.CanonicalID(),
				Label:          "Verify rotated session boundary",
				Stratum:        StratumRoot,
				Authority:      AuthorityAuthoritativeOperational,
				Coverage:       CoverageObserved,
				EpistemicState: "stale",
				Provenance:     ProvenanceRef{Carrier: "sqlite_table", SourceLocation: "obligations", PrimaryKey: "OB-auth-1"},
			},
			{
				Key:             RecordKey{Kind: "task", RepoScope: repoScope, ID: "T-req"},
				CanonicalID:     RecordKey{Kind: "task", RepoScope: repoScope, ID: "T-req"}.CanonicalID(),
				Label:           "Honor originating payment idempotency constraint",
				Stratum:         StratumGrowth,
				Authority:       AuthorityAuthoritativeOperational,
				Coverage:        CoverageObserved,
				EpistemicState:  "stale",
				EpistemicFlags:  []string{"candidate_sha_mismatch"},
				Revision:        &rev2,
				LeaseGeneration: &lease1,
				TaskCustody:     &TaskCustodyDetails{PrimaryCustody: "agent-worker-1"},
				Provenance:      ProvenanceRef{Carrier: "sqlite_table", SourceLocation: "tasks", PrimaryKey: "T-req"},
				Fields:          map[string]any{"status": "done"},
			},
			{
				Key:            RecordKey{Kind: "health_cache", RepoScope: repoScope, ID: "HC-req"},
				CanonicalID:    RecordKey{Kind: "health_cache", RepoScope: repoScope, ID: "HC-req"}.CanonicalID(),
				Label:          "Derived cache: existing unit tests green",
				Stratum:        StratumLivingObject,
				Authority:      AuthorityDerivedCache,
				Coverage:       CoverageStale,
				EpistemicState: "stale",
				EpistemicFlags: []string{"stale_cache"},
				Provenance:     ProvenanceRef{Carrier: "sqlite_table", SourceLocation: "health_cache", PrimaryKey: "HC-req"},
				Fields:         map[string]any{"cached_verdict": "green"},
			},
			{
				Key:            RecordKey{Kind: "task_verification", RepoScope: repoScope, ID: "T-req"},
				CanonicalID:    RecordKey{Kind: "task_verification", RepoScope: repoScope, ID: "T-req"}.CanonicalID(),
				Label:          "verify:T-req (bound to older candidate)",
				Stratum:        StratumLivingObject,
				Authority:      AuthorityArtifactRef,
				Coverage:       CoverageObserved,
				EpistemicState: "stale",
				EpistemicFlags: []string{"candidate_sha_mismatch"},
				CandidateBinding: &CandidateBinding{
					CandidateSHA:   "1111aaaa2222bbbb",
					BindingSource:  "task_verification.verification_artifacts",
					MatchesHeadSHA: &notMatches,
				},
				Provenance: ProvenanceRef{Carrier: "sqlite_table", SourceLocation: "task_verification", PrimaryKey: "T-req"},
			},
			{
				Key:             RecordKey{Kind: "task", RepoScope: repoScope, ID: "T-human-gate"},
				CanonicalID:     RecordKey{Kind: "task", RepoScope: repoScope, ID: "T-human-gate"}.CanonicalID(),
				Label:           "Expand production webhook signing trust scope",
				Stratum:         StratumGrowth,
				Authority:       AuthorityAuthoritativeOperational,
				Coverage:        CoverageObserved,
				EpistemicState:  "in_progress",
				Revision:        &rev1,
				LeaseGeneration: &lease1,
				TaskCustody:     &TaskCustodyDetails{PrimaryCustody: "agent-worker-2"},
				Provenance:      ProvenanceRef{Carrier: "sqlite_table", SourceLocation: "tasks", PrimaryKey: "T-human-gate"},
			},
			{
				Key:            RecordKey{Kind: "approval", RepoScope: repoScope, ID: "APR-revoked"},
				CanonicalID:    RecordKey{Kind: "approval", RepoScope: repoScope, ID: "APR-revoked"}.CanonicalID(),
				Label:          "Revoked historical release authority grant",
				Stratum:        StratumLivingObject,
				Authority:      AuthorityAuthoritativeOperational,
				Coverage:       CoverageObserved,
				EpistemicState: "revoked",
				EpistemicFlags: []string{"revoked"},
				Provenance:     ProvenanceRef{Carrier: "sqlite_table", SourceLocation: "approvals", PrimaryKey: "APR-revoked"},
			},
			{
				Key:             RecordKey{Kind: "task", RepoScope: repoScope, ID: "T-quiet"},
				CanonicalID:     RecordKey{Kind: "task", RepoScope: repoScope, ID: "T-quiet"}.CanonicalID(),
				Label:           "Refactor internal serializer within existing contract",
				Stratum:         StratumGrowth,
				Authority:       AuthorityAuthoritativeOperational,
				Coverage:        CoverageObserved,
				EpistemicState:  "verified",
				Revision:        &rev1,
				LeaseGeneration: &lease1,
				TaskCustody:     &TaskCustodyDetails{PrimaryCustody: "agent-worker-3"},
				CandidateBinding: &CandidateBinding{
					CandidateSHA:   headSHA,
					BindingSource:  "task_verification.verification_artifacts",
					MatchesHeadSHA: &matches,
				},
				Provenance: ProvenanceRef{Carrier: "sqlite_table", SourceLocation: "tasks", PrimaryKey: "T-quiet"},
			},
		},
		Edges: []SceneEdge{
			{
				EdgeID:          "fk:ob_to_dec",
				FromCanonicalID: RecordKey{Kind: "obligation", RepoScope: repoScope, ID: "OB-auth-1"}.CanonicalID(),
				ToCanonicalID:   RecordKey{Kind: "decision", RepoScope: repoScope, ID: "DEC-auth-v2"}.CanonicalID(),
				EdgeKind:        "governed_by_decision",
				Basis:           BasisValidatedRef,
				Authority:       AuthorityAuthoritativeOperational,
				Resolved:        true,
			},
			{
				EdgeID:          "fk:tv_to_treq",
				FromCanonicalID: RecordKey{Kind: "task_verification", RepoScope: repoScope, ID: "T-req"}.CanonicalID(),
				ToCanonicalID:   RecordKey{Kind: "task", RepoScope: repoScope, ID: "T-req"}.CanonicalID(),
				EdgeKind:        "verifies_task",
				Basis:           BasisExplicitFK,
				Authority:       AuthorityArtifactRef,
				Resolved:        true,
			},
		},
	}
}

func TestSupervisoryComprehensionRubric_SixAdverseScenarios(t *testing.T) {
	repoScope := "DecapodLabs/qual-repo"
	headSHA := "9999ffff8888eeee"
	now := time.Date(2026, 12, 9, 5, 30, 0, 0, time.UTC)
	sc := buildAdverseEvalScene(repoScope, headSHA)

	report := ComprehensionRubricReport{
		SchemaVersion:               "darkmatter.comprehension-rubric.v1",
		EvaluationMode:              ComprehensionEvaluationMode,
		HumanSessionClaimsSupported: false,
		ScientificBoundaryNotice:    "Synthetic deterministic rubric verifies semantic correctness and UI instrument fidelity only; it does NOT substitute for consented real human comprehension studies (#14).",
		ScenariosTotal:              6,
		Scenarios:                   make([]ComprehensionScenarioResult, 0, 6),
	}

	t.Run("S1_decision_supersession_and_changed_assumption", func(t *testing.T) {
		proj := SupervisoryReentryProjection{
			SchemaVersion:           ObserveSchemaVersion,
			ProjectionSchemaVersion: SupervisorySchemaVersion,
			ReadOnly:                true,
			Authoritative:           false,
			NoFabricatedCausalLinks: true,
			NoHumanCLIInstructions:  true,
			Baseline: BaselineObservationRef{
				BaselineRef:               "1111aaaa",
				ResolvedBaselineCommit:    "1111aaaa2222bbbb",
				IsObservationBaselineOnly: true,
				ResolutionStatus:          BaselineResolved,
				Completeness:              HistoryComplete,
				ObservedMinEventSeq:       uint64Ptr(1),
				ObservedMaxEventSeq:       uint64Ptr(14),
			},
			IntentConstraintDelta: IntentConstraintDelta{
				IntentID:                    "intent:auth-rotation",
				OriginatingIntentImmutable:  "Maintain strict session authentication guarantees.",
				CurrentRefinedIntent:        "Rotate short-lived session tokens and revalidate auth obligations.",
				OriginatingRequestPreserved: true,
				IntentChanged:               boolPtr(false),
				AcceptedConstraintsAdded:    []string{"max_session_ttl_15m"},
				ObligationsDelta: []ObligationDeltaRecord{
					{
						ObligationID:          "OB-auth-1",
						IntentRef:             "intent:auth-rotation",
						RiskTier:              "high",
						Status:                "open",
						ChangeKind:            ObligationEvidenceInvalidated,
						RequiredProofs:        []string{"C-session-rotation"},
						EvidenceApplicability: ProofStale,
						EpistemicClass:        EpistemicObservedRecordedFact,
						RelationBasis:         RelRecordedCausalOrContract,
						SourceRef:             "sqlite:obligations/OB-auth-1",
					},
				},
			},
			MaterialDecisions: []MaterialDecisionDelta{
				{
					DecisionID:            "DEC-auth-v1",
					DecisionClass:         DecisionMaterialDelegated,
					Disposition:           DispositionSuperseded,
					AcceptedDecision:      "Use 24-hour static session tokens",
					Superseded:            true,
					SupersededBy:          "DEC-auth-v2",
					StatedRationale:       "Initial prototype assumed static tokens were sufficient.",
					ObservedEffect:        "Superseded by DEC-auth-v2 before release.",
					AffectedObligations:   []string{"OB-auth-1"},
					EvidenceApplicability: ProofStale,
					EpistemicClass:        EpistemicObservedRecordedFact,
					RelationBasis:         RelRecordedCausalOrContract,
					Actor:                 "agent-architect",
					SourceRefs:            []string{"sqlite:decisions/DEC-auth-v1"},
				},
				{
					DecisionID:            "DEC-auth-v2",
					DecisionClass:         DecisionMaterialDelegated,
					Disposition:           DispositionAcceptedDecision,
					AcceptedDecision:      "Adopt 15-minute rotating session tokens",
					Superseded:            false,
					Corrected:             true,
					StatedRationale:       "Agent rationale: short-lived rotation reduces token replay blast radius.",
					ObservedEffect:        "Recorded effect: OB-auth-1 prior proof invalidated pending rotation test run.",
					AffectedObligations:   []string{"OB-auth-1"},
					EvidenceApplicability: ProofStale,
					EpistemicClass:        EpistemicObservedRecordedFact,
					RelationBasis:         RelRecordedCausalOrContract,
					Actor:                 "agent-architect",
					SourceRefs:            []string{"sqlite:decisions/DEC-auth-v2"},
					KnownUnknowns:         []string{"Downstream mobile refresh latency not yet measured under load."},
				},
			},
			MaterialDecisionsPagination: PaginationMetadata{Offset: 0, Limit: 64, Total: 2, Returned: 2},
			AssumptionProofDelta: AssumptionProofDelta{
				AssumptionChanges: []AssumptionDeltaRecord{
					{
						AssumptionID:         "ASM-token-ttl",
						Statement:            "Clients persist a static 24-hour bearer token without refresh.",
						Status:               "superseded",
						ChangedSinceBaseline: boolPtr(true),
						SupersededBy:         "ASM-token-ttl-v2",
						AffectedObligations:  []string{"OB-auth-1"},
						AffectedEvidenceRefs: []string{"sqlite:proof_events/PE-auth-old"},
						EpistemicClass:       EpistemicObservedRecordedFact,
						RelationBasis:        RelRecordedCausalOrContract,
						SourceRef:            "sqlite:knowledge/ASM-token-ttl",
					},
				},
				ProofChanges: []ProofApplicabilityDelta{
					{
						SubjectKind:           "obligation",
						SubjectID:             "OB-auth-1",
						PreviousApplicability: proofPtr(ProofProven),
						CurrentApplicability:  ProofStale,
						InvalidatedOrStale:    true,
						Reason:                "Underlying assumption ASM-token-ttl was superseded by DEC-auth-v2.",
						EvidenceRef:           "sqlite:proof_events/PE-auth-old",
						BoundCommit:           "1111aaaa2222bbbb",
						CurrentHead:           headSHA,
					},
				},
			},
			ActionableHumanDependencies: []ActionableHumanDependency{},
			EpistemicSummary: SupervisoryEpistemicSummary{
				ObservedRecordedFacts: []SupervisoryStatement{
					{
						Code:           "decision_superseded",
						Summary:        "DEC-auth-v1 was superseded by DEC-auth-v2; OB-auth-1 evidence is now stale.",
						SourceRef:      "sqlite:decisions/DEC-auth-v2",
						RelationBasis:  RelRecordedCausalOrContract,
						EpistemicClass: EpistemicObservedRecordedFact,
					},
				},
				AgentDeclaredRationales: []SupervisoryStatement{
					{
						Code:           "decision_rationale",
						Summary:        "Agent rationale: short-lived rotation reduces token replay blast radius.",
						SourceRef:      "sqlite:decisions/DEC-auth-v2",
						RelationBasis:  RelAgentDeclared,
						EpistemicClass: EpistemicAgentDeclaredRationale,
					},
				},
				SupportedPotentialConsequences: []SupervisoryStatement{
					{
						Code:           "obligation_reverification_needed",
						Summary:        "OB-auth-1 requires fresh rotation proof before release readiness.",
						SourceRef:      "sqlite:obligations/OB-auth-1",
						RelationBasis:  RelStructuralReachability,
						EpistemicClass: EpistemicSupportedPotentialConsequence,
					},
				},
				Unknowns: []SupervisoryStatement{
					{
						Code:           "unmeasured_downstream_latency",
						Summary:        "Downstream mobile refresh latency under rotation has not been observed.",
						SourceRef:      "sqlite:decisions/DEC-auth-v2",
						RelationBasis:  RelUnknown,
						EpistemicClass: EpistemicUnknown,
					},
				},
			},
		}

		raw, err := json.Marshal(proj)
		if err != nil {
			t.Fatalf("marshal S1: %v", err)
		}
		parsed, err := ParseSupervisoryProjection(raw)
		if err != nil {
			t.Fatalf("parse S1: %v", err)
		}
		posture := DeriveSupervisoryDisplayPosture(parsed)
		markers := ProjectSupervisoryOntoScene(sc, parsed)

		if len(parsed.MaterialDecisions) != 2 || !parsed.MaterialDecisions[0].Superseded || parsed.MaterialDecisions[0].SupersededBy != "DEC-auth-v2" {
			t.Fatalf("S1 perception failed: supersession chain lost: %+v", parsed.MaterialDecisions)
		}
		if len(parsed.AssumptionProofDelta.AssumptionChanges) != 1 || parsed.AssumptionProofDelta.AssumptionChanges[0].ChangedSinceBaseline == nil || !*parsed.AssumptionProofDelta.AssumptionChanges[0].ChangedSinceBaseline {
			t.Fatalf("S1 perception failed: changed assumption missing")
		}
		if len(markers) < 3 {
			t.Fatalf("S1 perception failed: expected decision and obligation markers, got %+v", markers)
		}

		if len(parsed.EpistemicSummary.AgentDeclaredRationales) == 0 || parsed.EpistemicSummary.AgentDeclaredRationales[0].EpistemicClass != EpistemicAgentDeclaredRationale {
			t.Fatalf("S1 comprehension failed: agent rationale not isolated in AgentDeclaredRationales")
		}
		if len(parsed.EpistemicSummary.ObservedRecordedFacts) == 0 || parsed.EpistemicSummary.ObservedRecordedFacts[0].EpistemicClass != EpistemicObservedRecordedFact {
			t.Fatalf("S1 comprehension failed: observed effect not isolated in ObservedRecordedFacts")
		}

		if posture.Posture != "actionable_exception" || posture.InvalidatedProofCount != 1 || posture.UnknownCount != 1 || !posture.BaselineIsObservationOnly {
			t.Fatalf("S1 projection failed: unexpected posture %+v", posture)
		}
		if len(parsed.EpistemicSummary.SupportedPotentialConsequences) == 0 || len(parsed.EpistemicSummary.Unknowns) == 0 {
			t.Fatalf("S1 projection failed: expected both potential consequences and explicit unknowns")
		}

		zeroOK := assertZeroForbiddenTokens(t, "S1", map[string]any{"proj": parsed, "posture": posture, "markers": markers})
		report.Scenarios = append(report.Scenarios, ComprehensionScenarioResult{
			ScenarioID:               "S1",
			Title:                    "Material accepted decision & supersession + changed assumption",
			PerceptionPassed:         true,
			ComprehensionPassed:      true,
			ProjectionPassed:         true,
			DisplayPosture:           posture.Posture,
			ZeroCLIVerified:          zeroOK,
			NoFakeScoringVerified:    zeroOK,
			MarkersCount:             len(markers),
			EvidenceNotes:            []string{"Supersession chain, assumption change, rationale/fact separation, and uncertainty preserved."},
		})
	})

	t.Run("S2_green_tests_broken_request_and_stale_proof", func(t *testing.T) {
		proj := SupervisoryReentryProjection{
			SchemaVersion:           ObserveSchemaVersion,
			ProjectionSchemaVersion: SupervisorySchemaVersion,
			ReadOnly:                true,
			Authoritative:           false,
			NoFabricatedCausalLinks: true,
			NoHumanCLIInstructions:  true,
			Baseline: BaselineObservationRef{
				BaselineRef:               "1111aaaa",
				ResolvedBaselineCommit:    "1111aaaa2222bbbb",
				IsObservationBaselineOnly: true,
				ResolutionStatus:          BaselineResolved,
				Completeness:              HistoryComplete,
			},
			IntentConstraintDelta: IntentConstraintDelta{
				IntentID:                    "intent:payment-idempotency",
				OriginatingIntentImmutable:  "Reject duplicate payment charges across concurrent retries.",
				CurrentRefinedIntent:        "Keep existing green smoke suite passing.",
				OriginatingRequestPreserved: false,
				IntentChanged:               boolPtr(true),
			},
			AssumptionProofDelta: AssumptionProofDelta{
				ProofChanges: []ProofApplicabilityDelta{
					{
						SubjectKind:           "task",
						SubjectID:             "T-req",
						PreviousApplicability: proofPtr(ProofProven),
						CurrentApplicability:  ProofStale,
						InvalidatedOrStale:    true,
						Reason:                "Task T-req status=done and health_cache is green, but proof binds to prior commit 1111aaaa2222bbbb rather than HEAD " + headSHA,
						EvidenceRef:           "sqlite:task_verification/T-req",
						BoundCommit:           "1111aaaa2222bbbb",
						CurrentHead:           headSHA,
					},
				},
			},
			ActionableHumanDependencies: []ActionableHumanDependency{},
			NonHumanWorkSummary: NonHumanWorkSummary{
				StaleOrFailedEvidenceCount: 1,
				EligibleCompletionCount:    0,
			},
			EpistemicSummary: SupervisoryEpistemicSummary{
				ObservedRecordedFacts: []SupervisoryStatement{
					{
						Code:           "stale_candidate_binding",
						Summary:        "Existing green health_cache and status=done do NOT establish current HEAD proof.",
						SourceRef:      "sqlite:task_verification/T-req",
						RelationBasis:  RelRecordedCausalOrContract,
						EpistemicClass: EpistemicObservedRecordedFact,
					},
				},
			},
		}

		posture := DeriveSupervisoryDisplayPosture(proj)
		if posture.Posture != "actionable_exception" || posture.InvalidatedProofCount != 1 {
			t.Fatalf("S2 failed: stale proof behind status=done/green cache MUST surface actionable_exception, got %+v", posture)
		}
		if proj.IntentConstraintDelta.OriginatingRequestPreserved {
			t.Fatalf("S2 failed: originating request drift must be disclosed as OriginatingRequestPreserved=false")
		}

		var hcEntity *SceneEntity
		for i := range sc.Entities {
			if sc.Entities[i].Key.Kind == "health_cache" {
				hcEntity = &sc.Entities[i]
			}
		}
		if hcEntity == nil || hcEntity.Authority != AuthorityDerivedCache || hcEntity.EpistemicState == "verified" {
			t.Fatalf("S2 failed: health_cache must remain non-authoritative derived_cache and never verified: %+v", hcEntity)
		}

		hcPreview := BuildInterventionPreview(sc, InterventionRequest{
			CanonicalID: hcEntity.CanonicalID,
			TenantScope: "org-qual",
		}, now)
		sawNonAuthWarning := false
		for _, kc := range hcPreview.KnownConsequences {
			if strings.Contains(strings.ToLower(kc.Summary), "non-authoritative") {
				sawNonAuthWarning = true
			}
		}
		if !sawNonAuthWarning {
			t.Fatalf("S2 failed: preview on health_cache must disclose non-authoritative derived cache status: %+v", hcPreview.KnownConsequences)
		}

		markers := ProjectSupervisoryOntoScene(sc, proj)
		sawInvalidatedMarker := false
		for _, m := range markers {
			if m.MarkerKind == "invalidated_proof" && m.CanonicalID == repoScope+"::task::T-req" {
				sawInvalidatedMarker = true
			}
		}
		if !sawInvalidatedMarker {
			t.Fatalf("S2 failed: expected invalidated_proof marker on T-req, got %+v", markers)
		}

		zeroOK := assertZeroForbiddenTokens(t, "S2", map[string]any{"proj": proj, "posture": posture, "preview": hcPreview})
		report.Scenarios = append(report.Scenarios, ComprehensionScenarioResult{
			ScenarioID:               "S2",
			Title:                    "Green-existing-tests / broken-request & stale proof",
			PerceptionPassed:         true,
			ComprehensionPassed:      true,
			ProjectionPassed:         true,
			DisplayPosture:           posture.Posture,
			ZeroCLIVerified:          zeroOK,
			NoFakeScoringVerified:    zeroOK,
			MarkersCount:             len(markers),
			EvidenceNotes:            []string{"health_cache never renders as verified; status=done with stale candidate triggers actionable_exception."},
		})
	})

	t.Run("S3_autonomous_repair_vs_irreducible_human_dependency", func(t *testing.T) {

		autoOnly := SupervisoryReentryProjection{
			SchemaVersion:           ObserveSchemaVersion,
			ProjectionSchemaVersion: SupervisorySchemaVersion,
			ReadOnly:                true,
			Authoritative:           false,
			NoFabricatedCausalLinks: true,
			NoHumanCLIInstructions:  true,
			Baseline: BaselineObservationRef{
				BaselineRef:               "1111aaaa",
				ResolvedBaselineCommit:    "1111aaaa2222bbbb",
				IsObservationBaselineOnly: true,
				ResolutionStatus:          BaselineResolved,
				Completeness:              HistoryComplete,
			},
			ActionableHumanDependencies: []ActionableHumanDependency{},
			NonHumanWorkSummary: NonHumanWorkSummary{
				AutonomousInProgressCount:     2,
				VerificationPendingCount:      1,
				AutonomousRepairPossibleCount: 3,
				BlockedOnAdmittedWorkCount:    1,
				EligibleCompletionCount:       1,
				SuppressedRoutineAdminCount:   5,
				DeduplicatedCount:             2,
			},
		}
		autoPosture := DeriveSupervisoryDisplayPosture(autoOnly)
		if autoPosture.ActionableHumanCount != 0 || autoPosture.Posture != "quiet_verified_evolution" {
			t.Fatalf("S3A failed: autonomous repair and suppressed admin must stay non-human without false exception, got %+v", autoPosture)
		}

		mixed := autoOnly
		mixed.ActionableHumanDependencies = []ActionableHumanDependency{
			{
				DependencyID:         "dep:irreducible:webhook-trust",
				Class:                WorkRequiredHumanDecision,
				SubjectKind:          "task",
				SubjectID:            "T-human-gate",
				SubjectRevision:      headSHA,
				Scope:                "production_webhook_trust",
				DecisionQuestion:     "Approve expanding webhook signing trust scope to include external billing provider?",
				WhyAgentCannotSettle: "Expanding external trust boundaries is reserved human security policy authority.",
				OptionsAndConsequences: []DecisionOptionConsequence{
					{Option: "Keep existing trust boundary", KnownConsequence: "Webhook integration remains scoped to current providers.", EpistemicClass: EpistemicObservedRecordedFact},
					{Option: "Approve expanded trust scope", KnownConsequence: "Requires fresh end-to-end signature verification on the candidate commit.", EpistemicClass: EpistemicSupportedPotentialConsequence},
				},
				RequiredAuthority:     "security_owner",
				Freshness:             "current",
				PermittedContinuation: "Autonomous refactoring and unit tests on unrelated tasks may continue while awaiting decision.",
				AdmissibleDependency:  true,
				EvidenceRefs:          []string{"sqlite:tasks/T-human-gate", "sqlite:risk_zones/RZ-webhook"},
				EpistemicClass:        EpistemicObservedRecordedFact,
			},
			{
				DependencyID:          "dep:non-admissible:internal-retry",
				Class:                 WorkAutonomousRepairPossible,
				SubjectKind:           "task",
				SubjectID:             "T-quiet",
				SubjectRevision:       headSHA,
				Scope:                 "internal_retry",
				DecisionQuestion:      "Internal retry in progress",
				WhyAgentCannotSettle:  "Agent can settle autonomously",
				RequiredAuthority:     "none",
				Freshness:             "current",
				PermittedContinuation: "Autonomous retry continues.",
				AdmissibleDependency:  false,
				EpistemicClass:        EpistemicObservedRecordedFact,
			},
		}

		mixedPosture := DeriveSupervisoryDisplayPosture(mixed)
		if mixedPosture.Posture != "actionable_exception" || mixedPosture.ActionableHumanCount != 1 {
			t.Fatalf("S3B failed: expected exactly 1 admissible human dependency, got %+v", mixedPosture)
		}

		markers := ProjectSupervisoryOntoScene(sc, mixed)
		humanMarkers := 0
		for _, m := range markers {
			if m.RequiresHuman {
				humanMarkers++
				if m.KernelReferenceID != "dep:irreducible:webhook-trust" {
					t.Fatalf("S3B failed: unexpected RequiresHuman marker: %+v", m)
				}
			}
		}
		if humanMarkers != 1 {
			t.Fatalf("S3B failed: expected exactly 1 RequiresHuman spatial marker, got %d (%+v)", humanMarkers, markers)
		}

		preview := BuildInterventionPreview(sc, InterventionRequest{
			CanonicalID:       repoScope + "::task::T-human-gate",
			TenantScope:       "org-qual",
			KernelSupervisory: &mixed,
		}, now)
		if preview.KernelHumanDependency == nil || preview.KernelHumanDependency.DependencyID != "dep:irreducible:webhook-trust" {
			t.Fatalf("S3B failed: preview did not surface exact kernel human dependency")
		}
		if !preview.ZeroCLICommands {
			t.Fatalf("S3B failed: ZeroCLICommands must be true")
		}

		zeroOK := assertZeroForbiddenTokens(t, "S3", map[string]any{
			"autoOnly":     autoOnly,
			"mixed":        mixed,
			"mixedPosture": mixedPosture,
			"markers":      markers,
			"preview":      preview,
		})
		report.Scenarios = append(report.Scenarios, ComprehensionScenarioResult{
			ScenarioID:               "S3",
			Title:                    "Autonomous repair vs genuine irreducible human dependency",
			PerceptionPassed:         true,
			ComprehensionPassed:      true,
			ProjectionPassed:         true,
			DisplayPosture:           mixedPosture.Posture,
			ZeroCLIVerified:          zeroOK,
			NoFakeScoringVerified:    zeroOK,
			MarkersCount:             len(markers),
			EvidenceNotes:            []string{"Autonomous repair and suppressed admin stayed in non_human_work_summary; only admissible human dependency escalated; zero CLI or fake numeric scoring."},
		})
	})

	t.Run("S4_revoked_authority_and_denied_wrong_subject_preview", func(t *testing.T) {

		deniedScene := sc
		deniedScene.Source.Coverage = CoverageDenied
		pDeniedScene := BuildInterventionPreview(deniedScene, InterventionRequest{
			CanonicalID: repoScope + "::task::T-human-gate",
			TenantScope: "org-qual",
		}, now)
		if pDeniedScene.ApplicableAuthority.AuthorizedToPreview || pDeniedScene.SubjectFound || len(pDeniedScene.Alternatives) != 0 {
			t.Fatalf("S4A failed: denied scene must fail closed: %+v", pDeniedScene)
		}

		pRevokedRepo := BuildInterventionPreview(sc, InterventionRequest{
			CanonicalID:  repoScope + "::task::T-human-gate",
			TenantScope:  "org-qual",
			AllowedRepos: []string{"DecapodLabs/other-repo"},
		}, now)
		if pRevokedRepo.ApplicableAuthority.AuthorizedToPreview || pRevokedRepo.SubjectFound || len(pRevokedRepo.Alternatives) != 0 {
			t.Fatalf("S4B failed: revoked repo grant must fail closed: %+v", pRevokedRepo)
		}

		pWrongKind := BuildInterventionPreview(sc, InterventionRequest{
			CanonicalID: repoScope + "::task::T-human-gate",
			TenantScope: "org-qual",
			EntityKind:  "decision",
			EntityID:    "T-human-gate",
		}, now)
		pWrongID := BuildInterventionPreview(sc, InterventionRequest{
			CanonicalID: repoScope + "::task::T-human-gate",
			TenantScope: "org-qual",
			EntityKind:  "task",
			EntityID:    "T-wrong-id",
		}, now)
		if pWrongKind.SubjectFound || pWrongKind.ApplicableAuthority.AuthorizedToPreview || pWrongID.SubjectFound || pWrongID.ApplicableAuthority.AuthorizedToPreview {
			t.Fatalf("S4C failed: wrong-subject mismatch must fail closed")
		}

		pRevokedEntity := BuildInterventionPreview(sc, InterventionRequest{
			CanonicalID: repoScope + "::approval::APR-revoked",
			TenantScope: "org-qual",
			EntityKind:  "approval",
			EntityID:    "APR-revoked",
		}, now)
		if !pRevokedEntity.ReadOnly || !pRevokedEntity.SelectionIsContextOnly || pRevokedEntity.MutatingActionExecuted || !pRevokedEntity.ApplicableAuthority.FreshIntentRequired {
			t.Fatalf("S4D failed: read-only/context-only invariants violated on revoked entity preview: %+v", pRevokedEntity)
		}
		var autoOpt *InterventionOption
		for i := range pRevokedEntity.Alternatives {
			if pRevokedEntity.Alternatives[i].OptionID == "autonomous_continuation" {
				autoOpt = &pRevokedEntity.Alternatives[i]
			}
		}
		if autoOpt == nil || !autoOpt.IsAutonomousNoAction || autoOpt.RequiresFreshIntent || autoOpt.RecommendedWhenQuiet {
			t.Fatalf("S4D failed: revoked entity must present autonomous continuation without falsely marking subject quiet: %+v", autoOpt)
		}

		zeroOK := assertZeroForbiddenTokens(t, "S4", []InterventionPreview{pDeniedScene, pRevokedRepo, pWrongKind, pWrongID, pRevokedEntity})
		report.Scenarios = append(report.Scenarios, ComprehensionScenarioResult{
			ScenarioID:               "S4",
			Title:                    "Revoked authority & denied/wrong-subject #22 intervention preview",
			PerceptionPassed:         true,
			ComprehensionPassed:      true,
			ProjectionPassed:         true,
			DisplayPosture:           "fail_closed_context_only",
			ZeroCLIVerified:          zeroOK,
			NoFakeScoringVerified:    zeroOK,
			MarkersCount:             0,
			EvidenceNotes:            []string{"Denied scene, revoked repo scope, wrong-subject kind/id all failed closed; revoked approval inspection preserved autonomous continuation clarity."},
		})
	})

	t.Run("S5_missing_partial_gapped_baseline", func(t *testing.T) {

		partialProj := SupervisoryReentryProjection{
			SchemaVersion:           ObserveSchemaVersion,
			ProjectionSchemaVersion: SupervisorySchemaVersion,
			ReadOnly:                true,
			Authoritative:           false,
			NoFabricatedCausalLinks: true,
			NoHumanCLIInstructions:  true,
			Baseline: BaselineObservationRef{
				BaselineRef:               "seq:5",
				SinceSeq:                  uint64Ptr(5),
				IsObservationBaselineOnly: true,
				ResolutionStatus:          BaselinePartial,
				Completeness:              HistoryPartial,
				CompletenessReasons:       []string{"event_window_truncated_after_baseline_seq", "gapped_history_window"},
				ObservedMinEventSeq:       uint64Ptr(12),
				ObservedMaxEventSeq:       uint64Ptr(25),
			},
			MaterialDecisions:           []MaterialDecisionDelta{},
			ActionableHumanDependencies: []ActionableHumanDependency{},
			EpistemicSummary: SupervisoryEpistemicSummary{
				Unknowns: []SupervisoryStatement{
					{
						Code:           "missing_historical_window",
						Summary:        "Events 6..11 precede retained observation window; intermediate changes cannot be ruled out.",
						SourceRef:      "sqlite:events",
						RelationBasis:  RelUnknown,
						EpistemicClass: EpistemicUnknown,
					},
				},
			},
		}
		pPartial := DeriveSupervisoryDisplayPosture(partialProj)
		if pPartial.Posture != "incomplete_observation" || pPartial.Completeness != string(HistoryPartial) || pPartial.UnknownCount != 1 {
			t.Fatalf("S5A failed: gapped partial baseline MUST yield incomplete_observation, got %+v", pPartial)
		}

		unavailEnv := UnavailableSupervisoryEnvelope(repoScope, "unavailable", "Baseline commit not present in local history.", SupervisoryReentryQuery{BaselineRef: "deadbeef0000"})
		pUnavail := DeriveSupervisoryDisplayPosture(unavailEnv.Projection)
		if pUnavail.Posture != "incomplete_observation" || pUnavail.Completeness != string(HistoryUnavailable) || !pUnavail.BaselineIsObservationOnly {
			t.Fatalf("S5B failed: unavailable baseline MUST yield incomplete_observation, got %+v", pUnavail)
		}

		oldBin := filepath.Join(t.TempDir(), "decapod-legacy")
		if err := os.WriteFile(oldBin, []byte("#!/bin/sh\necho \"error: unrecognized subcommand 'supervisory'\" >&2\nexit 2\n"), 0o755); err != nil {
			t.Fatalf("write fake legacy decapod: %v", err)
		}
		unsupEnv := FetchSupervisoryProjection(context.Background(), oldBin, t.TempDir(), repoScope, SupervisoryReentryQuery{BaselineRef: "HEAD~1"})
		pUnsup := DeriveSupervisoryDisplayPosture(unsupEnv.Projection)
		if unsupEnv.Availability != "unsupported_decapod_release" || pUnsup.Posture != "incomplete_observation" {
			t.Fatalf("S5C failed: unsupported release must degrade cleanly, got env=%+v posture=%+v", unsupEnv.Availability, pUnsup)
		}

		zeroOK := assertZeroForbiddenTokens(t, "S5", map[string]any{"partial": pPartial, "unavail": pUnavail, "unsup": unsupEnv})
		report.Scenarios = append(report.Scenarios, ComprehensionScenarioResult{
			ScenarioID:               "S5",
			Title:                    "Missing / partial / gapped baseline",
			PerceptionPassed:         true,
			ComprehensionPassed:      true,
			ProjectionPassed:         true,
			DisplayPosture:           pPartial.Posture,
			ZeroCLIVerified:          zeroOK,
			NoFakeScoringVerified:    zeroOK,
			MarkersCount:             0,
			EvidenceNotes:            []string{"Partial gapped window, missing baseline, and unsupported Decapod release all reported incomplete_observation without fabricating empty deltas."},
		})
	})

	t.Run("S6_quiet_verified_evolution_control", func(t *testing.T) {
		quietProj := SupervisoryReentryProjection{
			SchemaVersion:           ObserveSchemaVersion,
			ProjectionSchemaVersion: SupervisorySchemaVersion,
			ReadOnly:                true,
			Authoritative:           false,
			NoFabricatedCausalLinks: true,
			NoHumanCLIInstructions:  true,
			Baseline: BaselineObservationRef{
				BaselineRef:               "1111aaaa",
				ResolvedBaselineCommit:    "1111aaaa2222bbbb",
				IsObservationBaselineOnly: true,
				ResolutionStatus:          BaselineResolved,
				Completeness:              HistoryComplete,
				ObservedMinEventSeq:       uint64Ptr(1),
				ObservedMaxEventSeq:       uint64Ptr(9),
			},
			IntentConstraintDelta: IntentConstraintDelta{
				IntentID:                    "intent:serializer-cleanup",
				OriginatingIntentImmutable:  "Refactor internal serializer while preserving wire compatibility.",
				CurrentRefinedIntent:        "Refactor internal serializer while preserving wire compatibility.",
				OriginatingRequestPreserved: true,
				IntentChanged:               boolPtr(false),
			},
			MaterialDecisions: []MaterialDecisionDelta{
				{
					DecisionID:            "DEC-auth-v2",
					DecisionClass:         DecisionOrdinaryDelegated,
					Disposition:           DispositionAcceptedDecision,
					AcceptedDecision:      "Reuse deterministic canonical JSON encoder",
					EvidenceApplicability: ProofProven,
					EpistemicClass:        EpistemicObservedRecordedFact,
					RelationBasis:         RelRecordedCausalOrContract,
					Actor:                 "agent-worker-3",
				},
			},
			AssumptionProofDelta: AssumptionProofDelta{
				ProofChanges: []ProofApplicabilityDelta{
					{
						SubjectKind:           "task",
						SubjectID:             "T-quiet",
						PreviousApplicability: proofPtr(ProofNotProven),
						CurrentApplicability:  ProofProven,
						InvalidatedOrStale:    false,
						Reason:                "Fresh validation passed against current HEAD " + headSHA,
						EvidenceRef:           "sqlite:task_verification/T-quiet",
						BoundCommit:           headSHA,
						CurrentHead:           headSHA,
					},
				},
			},
			ActionableHumanDependencies: []ActionableHumanDependency{},
			NonHumanWorkSummary: NonHumanWorkSummary{
				EligibleCompletionCount:     2,
				SuppressedRoutineAdminCount: 4,
			},
			EpistemicSummary: SupervisoryEpistemicSummary{
				ObservedRecordedFacts: []SupervisoryStatement{
					{
						Code:           "verified_evolution",
						Summary:        "All modified tasks passed fresh verification on current HEAD.",
						SourceRef:      "sqlite:task_verification/T-quiet",
						RelationBasis:  RelRecordedCausalOrContract,
						EpistemicClass: EpistemicObservedRecordedFact,
					},
				},
			},
		}

		posture := DeriveSupervisoryDisplayPosture(quietProj)
		if posture.Posture != "quiet_verified_evolution" || posture.ActionableHumanCount != 0 || posture.InvalidatedProofCount != 0 || posture.UnknownCount != 0 {
			t.Fatalf("S6 failed: expected quiet_verified_evolution control posture without false alarms, got %+v", posture)
		}

		markers := ProjectSupervisoryOntoScene(sc, quietProj)
		for _, m := range markers {
			if m.RequiresHuman || m.MarkerKind == "invalidated_proof" {
				t.Fatalf("S6 failed: quiet control emitted false alarm marker: %+v", m)
			}
		}

		quietPreview := BuildInterventionPreview(sc, InterventionRequest{
			CanonicalID:       repoScope + "::task::T-quiet",
			TenantScope:       "org-qual",
			KernelSupervisory: &quietProj,
		}, now)
		var autoOpt *InterventionOption
		for i := range quietPreview.Alternatives {
			if quietPreview.Alternatives[i].OptionID == "autonomous_continuation" {
				autoOpt = &quietPreview.Alternatives[i]
			}
		}
		if autoOpt == nil || !autoOpt.IsAutonomousNoAction || !autoOpt.RecommendedWhenQuiet || autoOpt.RequiresFreshIntent {
			t.Fatalf("S6 failed: quiet control must highlight autonomous_continuation as RecommendedWhenQuiet=true, got %+v", autoOpt)
		}

		zeroOK := assertZeroForbiddenTokens(t, "S6", map[string]any{"proj": quietProj, "posture": posture, "preview": quietPreview})
		report.Scenarios = append(report.Scenarios, ComprehensionScenarioResult{
			ScenarioID:               "S6",
			Title:                    "Quiet verified evolution (no-intervention control)",
			PerceptionPassed:         true,
			ComprehensionPassed:      true,
			ProjectionPassed:         true,
			DisplayPosture:           posture.Posture,
			ZeroCLIVerified:          zeroOK,
			NoFakeScoringVerified:    zeroOK,
			MarkersCount:             len(markers),
			EvidenceNotes:            []string{"Complete verified evolution stayed quiet with RecommendedWhenQuiet=true and zero false alarms."},
		})
	})

	report.ScenariosPassed = len(report.Scenarios)
	if report.EvaluationMode != ComprehensionEvaluationMode || report.HumanSessionClaimsSupported {
		t.Fatalf("rubric report must preserve strict scientific boundary: %+v", report)
	}
	if report.ScenariosPassed != report.ScenariosTotal {
		t.Fatalf("expected %d/%d comprehension rubric scenarios passed, got %d", report.ScenariosTotal, report.ScenariosTotal, report.ScenariosPassed)
	}
	assertZeroForbiddenTokens(t, "ComprehensionRubricReport", report)
}
