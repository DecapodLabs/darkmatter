package lenses

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"testing"
	"time"

	"github.com/DecapodLabs/darkmatter/internal/delivery"
	"github.com/DecapodLabs/darkmatter/internal/sdlc"
	"github.com/DecapodLabs/darkmatter/internal/snapshot"
)

func runGitForLensTest(t *testing.T, dir string, args ...string) string {
	t.Helper()
	cmd := exec.Command("git", append([]string{"-C", dir}, args...)...)
	cmd.Env = append(os.Environ(),
		"GIT_AUTHOR_NAME=Darkmatter Lens Test",
		"GIT_AUTHOR_EMAIL=test@example.invalid",
		"GIT_COMMITTER_NAME=Darkmatter Lens Test",
		"GIT_COMMITTER_EMAIL=test@example.invalid",
	)
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("git %v failed: %v\n%s", args, err, string(out))
	}
	return strings.TrimSpace(string(out))
}

func snapshotDirTreeDigest(t *testing.T, root string) string {
	t.Helper()
	var entries []string
	err := filepath.Walk(root, func(p string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(root, p)
		if info.IsDir() {
			entries = append(entries, "D:"+rel)
			return nil
		}
		data, rerr := os.ReadFile(p)
		if rerr != nil {
			return rerr
		}
		sum := sha256.Sum256(data)
		entries = append(entries, "F:"+rel+":"+hex.EncodeToString(sum[:]))
		return nil
	})
	if err != nil {
		t.Fatalf("walk %s: %v", root, err)
	}
	sort.Strings(entries)
	sum := sha256.Sum256([]byte(strings.Join(entries, "\n")))
	return hex.EncodeToString(sum[:])
}

func createWave3BTestRepo(t *testing.T) (repoDir string, headSHA string) {
	t.Helper()
	repoDir = t.TempDir()
	runGitForLensTest(t, repoDir, "init", "-b", "main")

	writeF := func(rel, content string) {
		full := filepath.Join(repoDir, rel)
		if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			t.Fatalf("mkdir %s: %v", rel, err)
		}
		if err := os.WriteFile(full, []byte(content), 0o644); err != nil {
			t.Fatalf("write %s: %v", rel, err)
		}
	}

	writeF("go.mod", "module example.invalid/w3b\n\ngo 1.24\n\nrequire (\n\texample.invalid/tls-edge v1.4.0\n\texample.invalid/helper v0.2.1 // indirect\n)\n")
	writeF(".github/workflows/release.yml", "name: release\non: [push]\njobs:\n  build:\n    runs-on: ubuntu-latest\n    steps:\n      - run: echo ok\n        env:\n          DEPLOY_SIGNING_KEY: ${{ secrets.DEPLOY_SIGNING_KEY }}\n")
	writeF(".env.example", "PAYMENT_WEBHOOK_SECRET=placeholder_never_emitted\nPUBLIC_APP_NAME=demo\n")
	writeF("infra/secrets.tf", "resource \"aws_secretsmanager_secret\" \"db_master_slot\" {\n  name = \"prod/db_master\"\n}\n")
	writeF("internal/crypto/pq.go", "package crypto\n\n// X25519MLKEM768 FIPS 203 hybrid KEM + ML-DSA-65 FIPS 204 + SLH-DSA-128f FIPS 205.\nconst alg1 = \"ML-KEM-768\"\nconst alg2 = \"ML-DSA-65\"\nconst alg3 = \"SLH-DSA-SHA2-128f\"\n")
	writeF("internal/crypto/legacy.go", "package crypto\n\nimport \"crypto/md5\"\nimport \"crypto/rsa\"\n\nvar _ = md5.New\nvar _ = rsa.GenerateKey\n")
	writeF("migrations/0001_accounts.sql", "CREATE TABLE accounts (id UUID PRIMARY KEY, email TEXT NOT NULL, phone_number TEXT);\nALTER TABLE accounts ENABLE ROW LEVEL SECURITY;\nCREATE POLICY acct_tenant ON accounts USING (true);\n")
	writeF("migrations/0002_drop_old.sql", "DROP TABLE legacy_audit_entries;\n")
	writeF("migrations/0003_sessions.sql", "CREATE TABLE user_sessions (id UUID PRIMARY KEY, ssn_last4 TEXT);\n")
	writeF("proto/checkout.proto", "syntax = \"proto3\";\nmessage CheckoutOrder { string email = 1; string address = 2; }\n")
	writeF("ml/rag_eval.json", `{"dataset":"eval-corpus-v1","embedder":"text-embed-3","vector_index":"arch-idx","eval_cohort":"cohort-prod"}`)

	runGitForLensTest(t, repoDir, "add", "-A")
	runGitForLensTest(t, repoDir, "commit", "-m", "feat: wave3b test fixture")
	headSHA = runGitForLensTest(t, repoDir, "rev-parse", "HEAD")
	return repoDir, headSHA
}

func TestBuildSecurityLens_RealRepoZeroPlaintextPQCBOM6HopAndDataLineage(t *testing.T) {
	repoDir, headSHA := createWave3BTestRepo(t)
	beforeDigest := snapshotDirTreeDigest(t, repoDir)

	now := time.Date(2026, 12, 15, 22, 0, 0, 0, time.UTC)
	resp := BuildSecurityLens(context.Background(), SecurityLensInput{
		RepoID:   "demo-repo",
		RepoRoot: repoDir,
		Anchor: sdlc.Anchor{
			RepoID:    "demo-repo",
			CommitSHA: headSHA,
			HashAlg:   "sha1",
			Branch:    "main",
		},
		Now: func() time.Time { return now },
	})

	afterDigest := snapshotDirTreeDigest(t, repoDir)
	if beforeDigest != afterDigest {
		t.Fatalf("BuildSecurityLens mutated repository on disk (before=%s after=%s)", beforeDigest, afterDigest)
	}

	if resp.SchemaVersion != SecurityLensSchemaVersion || !resp.ReadOnly || resp.GrantsReadiness || !resp.ZeroSecretValues {
		t.Fatalf("unexpected security lens header: %+v", resp)
	}
	rawJSON, _ := json.Marshal(resp)
	if strings.Contains(string(rawJSON), "placeholder_never_emitted") {
		t.Fatalf("SECURITY VIOLATION: .env.example value leaked into security lens JSON")
	}

	if resp.SecretTopology.SchemaVersion != SecretTopologySchemaVersion || !resp.SecretTopology.ZeroSecretValues {
		t.Fatalf("unexpected secret topology header: %+v", resp.SecretTopology)
	}
	foundSlots := map[string]bool{}
	for _, b := range resp.SecretTopology.Bindings {
		if !b.ZeroPlaintextHeld {
			t.Fatalf("binding %s missing zero_plaintext_held=true", b.SlotName)
		}
		foundSlots[b.SlotName] = true
	}
	for _, want := range []string{"DEPLOY_SIGNING_KEY", "PAYMENT_WEBHOOK_SECRET", "aws_secretsmanager_secret.db_master_slot"} {
		if !foundSlots[want] {
			t.Fatalf("expected secret slot %q in bindings, got %+v", want, foundSlots)
		}
	}

	if resp.CBOMFrontier.SchemaVersion != CBOMFrontierSchemaVersion {
		t.Fatalf("expected CBOM schema %q, got %q", CBOMFrontierSchemaVersion, resp.CBOMFrontier.SchemaVersion)
	}
	if resp.CBOMFrontier.Summary.FIPS203MLKEMDetected < 1 || resp.CBOMFrontier.Summary.FIPS204MLDSADetected < 1 || resp.CBOMFrontier.Summary.FIPS205SLHDSADetected < 1 {
		t.Fatalf("expected FIPS 203/204/205 detections, got %+v", resp.CBOMFrontier.Summary)
	}
	if resp.CBOMFrontier.Summary.ClassicalHNDLRiskCount == nil || *resp.CBOMFrontier.Summary.ClassicalHNDLRiskCount < 1 {
		t.Fatalf("expected RSA classical_hndl_risk_count >= 1, got %+v", resp.CBOMFrontier.Summary)
	}
	if resp.CBOMFrontier.Summary.WeakDeprecatedCount == nil || *resp.CBOMFrontier.Summary.WeakDeprecatedCount < 1 {
		t.Fatalf("expected MD5 weak_deprecated_count >= 1, got %+v", resp.CBOMFrontier.Summary)
	}

	if resp.SupplyChain.TotalHopsCount != 6 || len(resp.SupplyChain.SixHopChain) != 6 {
		t.Fatalf("expected 6-hop chain, got %d", len(resp.SupplyChain.SixHopChain))
	}
	if len(resp.SupplyChain.UnobservedGapReasons) == 0 {
		t.Fatalf("expected explicit unobserved_gap_reasons for missing SBOM/SLSA/runtime hops")
	}
	if resp.SupplyChain.TotalPackagesObserved == nil || *resp.SupplyChain.TotalPackagesObserved < 2 {
		t.Fatalf("expected >= 2 go.mod packages parsed, got %+v", resp.SupplyChain.Packages)
	}

	if !resp.DataLineage.ZeroRowDataSampled {
		t.Fatalf("expected zero_row_data_sampled=true")
	}
	if resp.DataLineage.BreakingMigrations < 1 || resp.DataLineage.RLSMissingCount < 1 || resp.DataLineage.PIISchemaCount < 2 {
		t.Fatalf("unexpected data lineage counts: breaking=%d rls_missing=%d pii=%d",
			resp.DataLineage.BreakingMigrations, resp.DataLineage.RLSMissingCount, resp.DataLineage.PIISchemaCount)
	}
}

func TestBuildInquisitionCockpit_CauseUnknownAbstentionFleetDisputesAndExactU64(t *testing.T) {
	now := time.Date(2026, 12, 15, 22, 15, 0, 0, time.UTC)
	headSHA := strings.Repeat("a", 40)
	anchor := sdlc.Anchor{RepoID: "demo-repo", CommitSHA: headSHA, HashAlg: "sha1", Branch: "main"}

	respEmpty := BuildInquisitionCockpit(context.Background(), InquisitionInput{
		RepoID: "demo-repo",
		Anchor: anchor,
		Now:    func() time.Time { return now },
	})
	if respEmpty.SchemaVersion != InquisitionCockpitSchemaVersion || respEmpty.GrantsReadiness {
		t.Fatalf("unexpected inquisition header: %+v", respEmpty)
	}
	if !respEmpty.IncidentBacktrace.CauseUnknown || respEmpty.IncidentBacktrace.AttributionVerdict != "CauseUnknown" {
		t.Fatalf("expected CauseUnknown when zero alerts observed, got %+v", respEmpty.IncidentBacktrace)
	}
	if !respEmpty.Worldlines.NullNeverZero || !respEmpty.Worldlines.ZeroEmployeeSurveillance {
		t.Fatalf("expected null_never_zero=true and zero_employee_surveillance=true")
	}
	if respEmpty.AIMLPareto.SilentModelRouting || respEmpty.AIMLPareto.AutoPromotionEnabled {
		t.Fatalf("AI/ML lens MUST never silently route or auto-promote models")
	}

	snap := &snapshot.Snapshot{
		Source: snapshot.Source{Freshness: "live"},
		Tasks: []snapshot.Task{
			{ID: "task-1", Title: "Fix gateway latency", Status: "open", AssignedTo: "antigravity-w3b", Component: "api/gateway"},
			{ID: "task-2", Title: "Audit gateway TLS", Status: "open", AssignedTo: "claude-code-1", Component: "api/gateway"},
		},
		Agents: []snapshot.Agent{
			{AgentID: "antigravity-w3b", Status: "active", CurrentTaskID: "task-1", CurrentTaskTitle: "Fix gateway latency", WorkspaceBranch: "agent/ag/1"},
			{AgentID: "claude-code-1", Status: "active", CurrentTaskID: "task-2", CurrentTaskTitle: "Audit gateway TLS", WorkspaceBranch: "agent/cc/2"},
		},
		Workspaces: []snapshot.Workspace{
			{ID: "ws-1", Owner: "antigravity-w3b", Branch: "agent/ag/1", Status: "active", TaskID: "task-1", LeaseGeneration: 3, TaskLeaseGeneration: 5, TaskLeaseAssignee: "claude-code-1"},
		},
		Proofs: []snapshot.Proof{
			{ID: "val_exact_01", Kind: "validate", Status: "verified", CandidateSHA: headSHA, Applicability: "current_verified"},
		},
	}
	obs := &sdlc.AggregatedObservation{
		TelemetrySignals: []sdlc.TelemetrySignal{
			{
				ID:          "alert-p99",
				Kind:        "slo_burn",
				Category:    "observability",
				Severity:    "high",
				ComponentID: "api/gateway",
				Title:       "Gateway p99 spike",
				Anchor:      anchor,
			},
		},
	}
	respContradicted := BuildInquisitionCockpit(context.Background(), InquisitionInput{
		RepoID:   "demo-repo",
		Anchor:   anchor,
		Snapshot: snap,
		SDLCObs:  obs,
		Now:      func() time.Time { return now },
	})
	if respContradicted.AgentFleet.ActiveAgentsCount != 2 || len(respContradicted.AgentFleet.ContentionArcs) < 1 || len(respContradicted.AgentFleet.FleetDisputes) < 1 {
		t.Fatalf("expected 2 active agents, contention arc, and lease_fence_mismatch dispute on api/gateway, got %+v", respContradicted.AgentFleet)
	}
	if !respContradicted.IncidentBacktrace.CauseUnknown || respContradicted.IncidentBacktrace.AttributionVerdict != "CauseUnknown" {
		t.Fatalf("contradicted/missing deploy evidence MUST abstain as CauseUnknown, got %+v", respContradicted.IncidentBacktrace)
	}
	if len(respContradicted.IncidentBacktrace.RetractedBranches) == 0 {
		t.Fatalf("expected retracted branch preserved for contradicted hypothesis")
	}

	respFix := BuildInquisitionCockpit(context.Background(), InquisitionInput{
		RepoID:  "demo-repo",
		Fixture: true,
		Now:     func() time.Time { return now },
	})
	if len(respFix.Worldlines.VerificationPoints) == 0 || respFix.Worldlines.VerificationPoints[0].VerifiedChecksU64 == nil {
		t.Fatalf("expected exact uint64 verification worldlines in fixture")
	}
	if len(respFix.AIMLPareto.ParetoPoints) < 2 || respFix.AIMLPareto.SilentModelRouting || respFix.AIMLPareto.AutoPromotionEnabled {
		t.Fatalf("unexpected fixture AI/ML pareto: %+v", respFix.AIMLPareto)
	}
}

func TestBuildSteeringOverview_SafetyFlagsCompliance5StateAndMerkleProofVerification(t *testing.T) {
	now := time.Date(2026, 12, 15, 22, 30, 0, 0, time.UTC)
	plane := delivery.NewPlane(delivery.PlaneOptions{})

	resp := BuildSteeringOverview(context.Background(), SteeringInput{
		RepoID:             "demo-repo",
		Environment:        "prod",
		DeliveryPlane:      plane,
		AuthorizedRepos:    []string{"demo-repo"},
		AmnionEnabled:      true,
		RemoteViewReadOnly: false,
		Fixture:            true,
		Now:                func() time.Time { return now },
	})

	if resp.SchemaVersion != SteeringOverviewSchemaVersion || !resp.ReadOnly || !resp.SelectionIsContextOnly || resp.MutatingActionExecuted || resp.GrantsReadiness || resp.BypassesDecapodValidate {
		t.Fatalf("steering overview violated safety invariants: %+v", resp)
	}
	if resp.InterventionPreview.EffectiveMode != delivery.ModeObserveOnly || resp.InterventionPreview.MutationsAllowed {
		t.Fatalf("expected observe_only default policy, got %+v", resp.InterventionPreview)
	}
	hasContinueObserving := false
	for _, c := range resp.InterventionPreview.Candidates {
		if c.GrantsReadiness || c.BypassesDecapodValidate || !c.SelectionIsContextOnly || c.MutatingActionExecuted {
			t.Fatalf("intervention candidate %s violated safety flags: %+v", c.InterventionID, c)
		}
		if c.Kind == "continue_observing" {
			hasContinueObserving = true
		}
	}
	if !hasContinueObserving {
		t.Fatalf("expected explicit continue_observing baseline candidate")
	}

	if resp.AmnionLoop.SchemaVersion != FleetInitiativeSchemaVersion || !resp.AmnionLoop.ZeroTranscript || resp.AmnionLoop.MutatingActionExecuted {
		t.Fatalf("unexpected amnion loop payload: %+v", resp.AmnionLoop)
	}

	cr := resp.ComplianceRoom
	if cr.PackSchema != CompliancePackSchemaVersion || !cr.OfflineVerifiable || cr.GrantsReadiness {
		t.Fatalf("unexpected compliance room envelope: %+v", cr)
	}
	if len(cr.MerkleRootSHA256) != 64 || len(cr.Controls) == 0 {
		t.Fatalf("expected 64-hex SHA-256 Merkle root and controls, got root=%q controls=%d", cr.MerkleRootSHA256, len(cr.Controls))
	}
	for _, ctrl := range cr.Controls {
		if !IsValidComplianceVerdict(ctrl.Verdict) {
			t.Fatalf("invalid compliance verdict %q on control %s", ctrl.Verdict, ctrl.ControlID)
		}
		recomputedLeaf := ComputeComplianceLeafHash(cr.Anchor, ctrl)
		if recomputedLeaf != ctrl.MerkleLeafHash {
			t.Fatalf("control %s leaf hash mismatch: recomputed=%s stored=%s", ctrl.ControlID, recomputedLeaf, ctrl.MerkleLeafHash)
		}
		if !VerifyComplianceMerkleProof(ctrl.MerkleLeafHash, ctrl.MerkleProofPath, cr.MerkleRootSHA256) {
			t.Fatalf("control %s failed offline Merkle proof verification against root %s", ctrl.ControlID, cr.MerkleRootSHA256)
		}

		tampered := ctrl
		tampered.Verdict = VerdictSatisfied
		if ctrl.Verdict == VerdictSatisfied {
			tampered.Verdict = VerdictUnsatisfied
		}
		tamperedLeaf := ComputeComplianceLeafHash(cr.Anchor, tampered)
		if VerifyComplianceMerkleProof(tamperedLeaf, ctrl.MerkleProofPath, cr.MerkleRootSHA256) {
			t.Fatalf("SECURITY FAILURE: tampered control %s passed Merkle proof verification!", ctrl.ControlID)
		}
	}

	if !resp.ExecutivePerspective.ZeroSourceCodeClutter || !resp.ExecutivePerspective.ZeroEmployeeSurveillance || resp.ExecutivePerspective.GrantsReadiness {
		t.Fatalf("unexpected executive perspective flags: %+v", resp.ExecutivePerspective)
	}
}
