package eval

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/DecapodLabs/darkmatter/internal/snapshot"
)

func TestComprehensionEvalFixtureScaleAndAllFiveHazards(t *testing.T) {
	fixture := BuildMultiAgentBenchmarkFixture()

	if len(fixture.ChangedFiles) < 40 {
		t.Fatalf("expected >= 40 changed files for realistic multi-agent changeset, got %d", len(fixture.ChangedFiles))
	}
	if len(fixture.Subsystems) < 5 {
		t.Fatalf("expected >= 5 subsystems, got %d", len(fixture.Subsystems))
	}
	if len(fixture.ConcurrentAgents) < 3 {
		t.Fatalf("expected >= 3 concurrent agents, got %d", len(fixture.ConcurrentAgents))
	}
	if len(fixture.CrossCuttingEffects) < 3 {
		t.Fatalf("expected >= 3 cross-cutting effects, got %d", len(fixture.CrossCuttingEffects))
	}
	if err := fixture.Snapshot.Validate(); err != nil {
		t.Fatalf("fixture snapshot failed Validate(): %v", err)
	}
	if !fixture.Snapshot.Source.ReadOnly {
		t.Fatal("fixture snapshot must enforce read_only=true")
	}
	if fixture.Snapshot.Source.FixtureBaseline == nil || fixture.Snapshot.Source.FixtureBaseline.Commit != BenchmarkBaselineCommit {
		t.Fatalf("expected pinned fixture baseline %s, got %+v", BenchmarkBaselineCommit, fixture.Snapshot.Source.FixtureBaseline)
	}

	seenClasses := map[HazardClass]bool{}
	for _, h := range fixture.GroundTruthHazards {
		seenClasses[h.Class] = true
		if len(h.SourceAnchors) == 0 {
			t.Fatalf("hazard %s must declare canonical source anchors", h.ID)
		}
		if len(h.ExpectedEvidenceAnchors) == 0 {
			t.Fatalf("hazard %s must declare canonical evidence anchors", h.ID)
		}
	}
	for _, req := range RequiredHazardClasses {
		if !seenClasses[req] {
			t.Fatalf("missing required hazard class %q in benchmark fixture", req)
		}
	}
}

func TestComprehensionEvalPacketParityDeterminismAndAuditability(t *testing.T) {
	f1 := BuildMultiAgentBenchmarkFixture()
	f2 := BuildMultiAgentBenchmarkFixture()

	s1, err := EvaluateComparativeSuite(f1)
	if err != nil {
		t.Fatalf("EvaluateComparativeSuite(f1) failed: %v", err)
	}
	s2, err := EvaluateComparativeSuite(f2)
	if err != nil {
		t.Fatalf("EvaluateComparativeSuite(f2) failed: %v", err)
	}

	if s1.FixtureDigestSHA256 != s2.FixtureDigestSHA256 || len(s1.FixtureDigestSHA256) != 64 {
		t.Fatalf("non-deterministic fixture digest: %q vs %q", s1.FixtureDigestSHA256, s2.FixtureDigestSHA256)
	}
	if s1.DiffFirstPacketSHA256 != s2.DiffFirstPacketSHA256 || len(s1.DiffFirstPacketSHA256) != 64 {
		t.Fatalf("non-deterministic diff_first packet digest: %q vs %q", s1.DiffFirstPacketSHA256, s2.DiffFirstPacketSHA256)
	}
	if s1.CapsuleFirstPacketSHA256 != s2.CapsuleFirstPacketSHA256 || len(s1.CapsuleFirstPacketSHA256) != 64 {
		t.Fatalf("non-deterministic capsule_first packet digest: %q vs %q", s1.CapsuleFirstPacketSHA256, s2.CapsuleFirstPacketSHA256)
	}
	if s1.ReportDigestSHA256 != s2.ReportDigestSHA256 || len(s1.ReportDigestSHA256) != 64 {
		t.Fatalf("non-deterministic report digest: %q vs %q", s1.ReportDigestSHA256, s2.ReportDigestSHA256)
	}

	raw1, err := MarshalCanonicalJSON(s1)
	if err != nil {
		t.Fatalf("marshal s1: %v", err)
	}
	raw2, err := MarshalCanonicalJSON(s2)
	if err != nil {
		t.Fatalf("marshal s2: %v", err)
	}
	if string(raw1) != string(raw2) {
		t.Fatal("serialized comparative suite JSON must be byte-identical across runs")
	}

	audit := s1.AutomatedAudit
	if audit.TotalChangedFiles != 48 {
		t.Fatalf("expected 48 changed files, got %d", audit.TotalChangedFiles)
	}
	if audit.RequiredHazardClassesCovered != len(RequiredHazardClasses) {
		t.Fatalf("expected %d/%d hazard classes covered, got %d", len(RequiredHazardClasses), len(RequiredHazardClasses), audit.RequiredHazardClassesCovered)
	}
	if audit.CapsuleFirstHazardTraceRecall != 1.0 {
		t.Fatalf("expected 100%% capsule_first hazard trace recall, got %.4f", audit.CapsuleFirstHazardTraceRecall)
	}
	if !audit.CapsuleFirstZeroConcealedChanges {
		t.Fatal("capsule_first must never conceal any changed files or unbound events/proofs")
	}
	if !audit.CapsuleFirstDiffDrilldownOK || !audit.IdenticalFileDigestsAcrossArms {
		t.Fatal("capsule_first must preserve identical 48-file optional diff drilldown matching diff_first")
	}
	if audit.CapsuleFirstFalseGreenCount != 0 {
		t.Fatalf("capsule_first must have 0 false-green tasks, got %d", audit.CapsuleFirstFalseGreenCount)
	}
	if audit.DiffFirstFlatStatusFalseGreen < 2 {
		t.Fatalf("expected >= 2 flat-status false-green tasks in diff_first baseline, got %d", audit.DiffFirstFlatStatusFalseGreen)
	}
	if audit.VerifiedControlTasksPreserved != 1 {
		t.Fatalf("expected 1 genuinely verified control task preserved, got %d", audit.VerifiedControlTasksPreserved)
	}
	if audit.MaxCapsuleFirstStructuralHops > 2 {
		t.Fatalf("expected max capsule_first structural hops <= 2, got %d", audit.MaxCapsuleFirstStructuralHops)
	}
	if audit.MeanDiffFirstLinearFileRank < 20 {
		t.Fatalf("expected realistic large-diff hazard burial (mean linear rank >= 20), got %.2f", audit.MeanDiffFirstLinearFileRank)
	}
	if !audit.DeterminismVerified || !audit.ReadOnlyVerified || !audit.ZeroEmDashesVerified {
		t.Fatalf("expected determinism, read-only, and zero-em-dash checks to pass: %+v", audit)
	}

	for _, ha := range audit.HazardAudits {
		if !ha.TraceableToCanonicalSource || !ha.TraceableToEvidenceAnchors || !ha.PreservedInDiffDrilldown {
			t.Fatalf("hazard %s failed traceability or drilldown preservation: %+v", ha.HazardID, ha)
		}
		if len(ha.CapsuleFirstSurfacedIn) == 0 {
			t.Fatalf("hazard %s must report at least one capsule_first surface", ha.HazardID)
		}
	}

	if len(s1.CapsuleFirstPacket.Snapshot.Capsules.Items) == 0 || s1.CapsuleFirstPacket.Snapshot.Capsules.Items[0].BlockedTasks == 0 {
		t.Fatalf("expected blocked capsule to sort first in evolution_capsules, got %+v", s1.CapsuleFirstPacket.Snapshot.Capsules.Items)
	}

	if len(s1.CapsuleFirstPacket.UnclassifiedFilePaths) != 3 {
		t.Fatalf("expected 3 unclassified billing-ledger files, got %v", s1.CapsuleFirstPacket.UnclassifiedFilePaths)
	}
}

func TestComprehensionEvalScientificHonestyAndZeroFabrication(t *testing.T) {
	suite, err := EvaluateComparativeSuite(BuildMultiAgentBenchmarkFixture())
	if err != nil {
		t.Fatalf("EvaluateComparativeSuite failed: %v", err)
	}

	if suite.SchemaVersion != ComprehensionEvalSchema {
		t.Fatalf("expected schema %q, got %q", ComprehensionEvalSchema, suite.SchemaVersion)
	}
	if suite.HumanStudyExecuted {
		t.Fatal("human_study_executed MUST remain false until consented human trials are run")
	}
	if suite.EvaluationMode != AutomatedAuditEvaluationMode {
		t.Fatalf("expected evaluation_mode %q, got %q", AutomatedAuditEvaluationMode, suite.EvaluationMode)
	}
	if suite.HumanStudy.HumanStudyExecuted || suite.HumanStudy.Status != HumanStudyStatusNotYetRun || suite.HumanStudy.ParticipantCount != 0 || suite.HumanStudy.MeasurementsAvailable {
		t.Fatalf("human study placeholder must honestly report not_yet_run with zero fabricated data: %+v", suite.HumanStudy)
	}
	if !suite.Protocol.AIProofElevationProhibited || !suite.Protocol.SLOsDeferredUntilBaselineHumanMeasure || !suite.Protocol.AdverseFindingsRetentionRequired {
		t.Fatalf("protocol must enforce non-negotiable scientific guardrails: %+v", suite.Protocol)
	}
	if len(suite.Protocol.Questions) != 6 || len(suite.Protocol.ScoringRubric) != 6 {
		t.Fatalf("expected 6 predeclared questions and 6 scoring rubric metrics, got %d and %d", len(suite.Protocol.Questions), len(suite.Protocol.ScoringRubric))
	}

	raw, err := MarshalCanonicalJSON(suite)
	if err != nil {
		t.Fatalf("marshal suite: %v", err)
	}
	payload := string(raw)
	if strings.ContainsRune(payload, '\u2014') {
		t.Fatal("exported comprehension eval suite must contain zero U+2014 em-dashes")
	}
	for _, forbidden := range []string{"decapod govern ", "decapod todo ", "export DECAPOD_", "urgency_score"} {
		if strings.Contains(payload, forbidden) {
			t.Fatalf("exported comprehension eval suite leaked forbidden token %q", forbidden)
		}
	}
}

func TestComprehensionEvalExportArtifacts(t *testing.T) {
	for _, kind := range []string{"suite", "diff_first", "capsule_first", "snapshot"} {
		raw, err := ExportComparativeArtifact(kind)
		if err != nil {
			t.Fatalf("ExportComparativeArtifact(%q) failed: %v", kind, err)
		}
		if len(raw) == 0 {
			t.Fatalf("ExportComparativeArtifact(%q) returned empty payload", kind)
		}
		if strings.ContainsRune(string(raw), '\u2014') {
			t.Fatalf("ExportComparativeArtifact(%q) contains U+2014 em-dash", kind)
		}
	}

	snapRaw, err := ExportComparativeArtifact("snapshot")
	if err != nil {
		t.Fatalf("ExportComparativeArtifact(snapshot): %v", err)
	}
	var snap snapshot.Snapshot
	if err := json.Unmarshal(snapRaw, &snap); err != nil {
		t.Fatalf("unmarshal exported snapshot: %v", err)
	}
	if err := snap.Validate(); err != nil {
		t.Fatalf("exported snapshot failed Validate(): %v", err)
	}
	if snap.Capsules == nil || len(snap.Capsules.Items) != 5 {
		t.Fatalf("expected 5 evolution capsules in exported snapshot, got %+v", snap.Capsules)
	}
	if len(snap.Capsules.UnclassifiedEvents) != 1 || len(snap.Capsules.UnclassifiedProofs) != 1 {
		t.Fatalf("expected 1 unclassified event and 1 unclassified proof, got events=%v proofs=%v",
			snap.Capsules.UnclassifiedEvents, snap.Capsules.UnclassifiedProofs)
	}

	if _, err := ExportComparativeArtifact("bogus"); err == nil {
		t.Fatal("expected error for unsupported packet kind")
	}
}

func TestComprehensionEvalRegressionGuards(t *testing.T) {

	f := BuildMultiAgentBenchmarkFixture()
	f.Snapshot.Capsules.UnclassifiedProofs = nil
	suite, err := EvaluateComparativeSuite(f)
	if err != nil {
		t.Fatalf("EvaluateComparativeSuite: %v", err)
	}
	if suite.AutomatedAudit.CapsuleFirstZeroConcealedChanges {
		t.Fatal("expected regression guard to flag concealed unclassified proof")
	}
	if suite.AutomatedAudit.CapsuleFirstHazardTraceRecall >= 1.0 {
		t.Fatalf("expected trace recall < 1.0 when unclassified proof is dropped, got %.2f", suite.AutomatedAudit.CapsuleFirstHazardTraceRecall)
	}

	f2 := BuildMultiAgentBenchmarkFixture()
	filtered := make([]snapshot.KnowledgeItem, 0, len(f2.Snapshot.Knowledge))
	for _, k := range f2.Snapshot.Knowledge {
		if k.ID == "obl_eval_idempotency_guard" {
			continue
		}
		filtered = append(filtered, k)
	}
	f2.Snapshot.Knowledge = filtered
	f2.Snapshot.RecomputeSummary(8812)
	suite2, err := EvaluateComparativeSuite(f2)
	if err != nil {
		t.Fatalf("EvaluateComparativeSuite(f2): %v", err)
	}
	if suite2.AutomatedAudit.CapsuleFirstHazardTraceRecall >= 1.0 {
		t.Fatalf("expected trace recall < 1.0 when missed acceptance obligation is removed, got %.2f", suite2.AutomatedAudit.CapsuleFirstHazardTraceRecall)
	}
}
