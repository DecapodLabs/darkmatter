package formal

import (
	"bufio"
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os/exec"
	"path/filepath"
	"slices"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/DecapodLabs/darkmatter/internal/delivery"
	"github.com/DecapodLabs/darkmatter/internal/lenses"
	"github.com/DecapodLabs/darkmatter/internal/localgit"
	"github.com/DecapodLabs/darkmatter/internal/manifold"
	"github.com/DecapodLabs/darkmatter/internal/scorecards"
	"github.com/DecapodLabs/darkmatter/internal/sdlc"
	"github.com/DecapodLabs/darkmatter/internal/snapshot"
)

const (

	FormalProofSchemaVersion = "decapod.formal-proof.v1"

	CryptoAgilitySchemaVersion = "decapod.crypto-agility.v1"

	FederatedAttestationSchemaVersion = "decapod.federated-attestation.v1"

	StrategicOutcomesSchemaVersion = "darkmatter.strategic_outcomes.v1"

	AuthorityBoundary = "Darkmatter Formal Proof Strata, Federated PQ Attestation Graph, and Strategic Outcome Steering are strictly read-only evidence projections (grants_readiness=false, bypasses_decapod_validate=false, zero_employee_surveillance=true). SolverTimeout and SolverUnavailable are NEVER conflated with ProofObligationDischarged, and guarded-file digest mismatches automatically invalidate proofs."

	maxCommittedBlobBytes = 256 * 1024
	maxFormalManifestSize = 1024 * 1024
	gitReadTimeout        = 10 * time.Second
)

type ProofVerdict string

const (
	VerdictUnproven                  ProofVerdict = "Unproven"
	VerdictCounterexampleFound       ProofVerdict = "CounterexampleFound"
	VerdictProofObligationDischarged ProofVerdict = "ProofObligationDischarged"
	VerdictSolverTimeout             ProofVerdict = "SolverTimeout"
	VerdictSolverUnavailable         ProofVerdict = "SolverUnavailable"
)

func IsValidProofVerdict(v ProofVerdict) bool {
	switch v {
	case VerdictUnproven,
		VerdictCounterexampleFound,
		VerdictProofObligationDischarged,
		VerdictSolverTimeout,
		VerdictSolverUnavailable:
		return true
	default:
		return false
	}
}

type ProverKind string

const (
	ProverKani             ProverKind = "Kani"
	ProverTLAPlus          ProverKind = "TLA+"
	ProverVerus            ProverKind = "Verus"
	ProverLean             ProverKind = "Lean"
	ProverPropertySymbolic ProverKind = "PropertySymbolic"
)

func IsValidProverKind(p ProverKind) bool {
	switch p {
	case ProverKani, ProverTLAPlus, ProverVerus, ProverLean, ProverPropertySymbolic:
		return true
	default:
		return false
	}
}

type GuardedFileDigest struct {
	Path           string `json:"path"`
	RecordedSHA256 string `json:"recorded_sha256"`
	CurrentSHA256  string `json:"current_sha256,omitempty"`
	DigestMatched  bool   `json:"digest_matched"`
	Status         string `json:"status"`
}

type CounterexampleTrace struct {
	InvariantViolated string            `json:"invariant_violated"`
	Path              string            `json:"path"`
	Line              int               `json:"line,omitempty"`
	Steps             []string          `json:"steps"`
	StateAssignments  map[string]string `json:"state_assignments"`
}

type ProofObligation struct {
	ObligationID            string               `json:"obligation_id"`
	Title                   string               `json:"title"`
	Prover                  ProverKind           `json:"prover"`
	ComponentID             string               `json:"component_id"`
	CriticalRegionKind      string               `json:"critical_region_kind"`
	SpecPath                string               `json:"spec_path"`
	Line                    int                  `json:"line,omitempty"`
	RecordedVerdict         ProofVerdict         `json:"recorded_verdict"`
	EffectiveVerdict        ProofVerdict         `json:"effective_verdict"`
	InvalidatedByDigest     bool                 `json:"invalidated_by_digest_drift"`
	InvalidationReason      string               `json:"invalidation_reason,omitempty"`
	SolverVersion           string               `json:"solver_version,omitempty"`
	SolverDurationMs        *int64               `json:"solver_duration_ms"`
	ProofArtifactDigest     string               `json:"proof_artifact_digest_sha256,omitempty"`
	Anchor                  sdlc.Anchor          `json:"anchor"`
	GuardedFiles            []GuardedFileDigest  `json:"guarded_files"`
	Counterexample          *CounterexampleTrace `json:"counterexample,omitempty"`
	AmnionRemediationPrompt string               `json:"amnion_remediation_prompt,omitempty"`
}

type AssuranceRegion struct {
	ComponentID       string `json:"component_id"`
	AssuranceStratum  string `json:"assurance_stratum"`
	DischargedProofs  int    `json:"discharged_proofs"`
	OpenCounterex     int    `json:"open_counterexamples"`
	NonDischarged     int    `json:"non_discharged_obligations"`
	Summary           string `json:"summary"`
}

type FormalStrataSummary struct {
	TotalObligations          *int `json:"total_obligations"`
	DischargedCount           *int `json:"discharged_count"`
	CounterexampleCount       *int `json:"counterexample_count"`
	UnprovenCount             *int `json:"unproven_count"`
	SolverTimeoutCount        *int `json:"solver_timeout_count"`
	SolverUnavailableCount    *int `json:"solver_unavailable_count"`
	InvalidatedByDriftCount   int  `json:"invalidated_by_digest_drift_count"`
	FormallyProvedRegionCount int  `json:"formally_proved_region_count"`
	SamplingTestedRegionCount int  `json:"sampling_tested_region_count"`
}

type FormalStrataResponse struct {
	SchemaVersion                      string              `json:"schema_version"`
	GeneratedAt                        string              `json:"generated_at"`
	RepoID                             string              `json:"repo_id"`
	Anchor                             sdlc.Anchor         `json:"anchor"`
	ReadOnly                           bool                `json:"read_only"`
	RemoteViewReadOnly                 bool                `json:"remote_view_read_only"`
	GrantsReadiness                    bool                `json:"grants_readiness"`
	BypassesDecapodValidate            bool                `json:"bypasses_decapod_validate"`
	NullNeverZero                      bool                `json:"null_never_zero"`
	NeverConflateTimeoutOrUnavailable  bool                `json:"never_conflate_timeout_or_unavailable_with_proved"`
	AutoInvalidateOnDigestDivergence   bool                `json:"auto_invalidate_on_digest_divergence"`
	AuthorityBoundary                  string              `json:"authority_boundary"`
	ProverFilter                       string              `json:"prover_filter,omitempty"`
	VerdictFilter                      string              `json:"verdict_filter,omitempty"`
	Summary                            FormalStrataSummary `json:"summary"`
	Obligations                        []ProofObligation   `json:"obligations"`
	AssuranceRegions                   []AssuranceRegion   `json:"assurance_regions"`
	UnobservedDisclosures              []string            `json:"unobserved_disclosures"`
	StrataDigestSHA256                 string              `json:"strata_digest_sha256"`
}

type RecordedObligationManifest struct {
	SchemaVersion string            `json:"schema_version"`
	Obligations   []ProofObligation `json:"obligations"`
}

type StrataInput struct {
	RepoID               string
	RepoRoot             string
	Anchor               sdlc.Anchor
	ProverFilter         string
	VerdictFilter        string
	RecordedObligations  []ProofObligation
	ObservedFileDigests  map[string]string
	RemoteViewReadOnly   bool
	Fixture              bool
	Now                  func() time.Time
}

type FederatedPQSeal struct {
	SealID               string      `json:"seal_id"`
	AttestationSchema    string      `json:"attestation_schema"`
	SubjectKind          string      `json:"subject_kind"`
	SubjectID            string      `json:"subject_id"`
	OrgID                string      `json:"org_id"`
	KEMAlgorithm         string      `json:"kem_algorithm"`
	SignatureAlgorithm   string      `json:"signature_algorithm"`
	FIPSStandards        []string    `json:"fips_standards"`
	ArchivalCustody30Yr  string      `json:"archival_custody_30yr"`
	ArchivalHorizonYears int         `json:"archival_horizon_years"`
	QuantumSafe          bool        `json:"quantum_safe"`
	IsClassicalWeakLink  bool        `json:"is_classical_weak_link"`
	UpstreamAttester     string      `json:"upstream_attester"`
	SealDigestSHA256     string      `json:"seal_digest_sha256,omitempty"`
	Anchor               sdlc.Anchor `json:"anchor"`
	Disclosure           string      `json:"disclosure"`
}

type PQAttestationEdge struct {
	FromID       string `json:"from_id"`
	ToID         string `json:"to_id"`
	Relation     string `json:"relation"`
	TrustStatus  string `json:"trust_status"`
}

type PQGraphSummary struct {
	TotalSubjects            *int `json:"total_subjects"`
	FIPS203MLKEMCount        *int `json:"fips_203_mlkem_count"`
	FIPS204MLDSACount        *int `json:"fips_204_mldsa_count"`
	FIPS205SLHDSACount       *int `json:"fips_205_slhdsa_count"`
	Archival30YrSealedCount  *int `json:"archival_30yr_sealed_count"`
	ClassicalWeakLinkCount   *int `json:"classical_weak_link_count"`
	UnsealedUnobservedCount  *int `json:"unsealed_unobserved_count"`
}

type PQAttestationGraphResponse struct {
	SchemaVersion           string              `json:"schema_version"`
	UpstreamSealSchema      string              `json:"upstream_seal_schema"`
	GeneratedAt             string              `json:"generated_at"`
	RepoID                  string              `json:"repo_id"`
	Anchor                  sdlc.Anchor         `json:"anchor"`
	ReadOnly                bool                `json:"read_only"`
	RemoteViewReadOnly      bool                `json:"remote_view_read_only"`
	GrantsReadiness         bool                `json:"grants_readiness"`
	BypassesDecapodValidate bool                `json:"bypasses_decapod_validate"`
	NullNeverZero           bool                `json:"null_never_zero"`
	ArchivalHorizonYears    int                 `json:"archival_horizon_years"`
	AuthorityBoundary       string              `json:"authority_boundary"`
	Summary                 PQGraphSummary      `json:"summary"`
	Seals                   []FederatedPQSeal   `json:"seals"`
	Edges                   []PQAttestationEdge `json:"edges"`
	WeakLinks               []FederatedPQSeal   `json:"weak_links"`
	UnobservedDisclosures   []string            `json:"unobserved_disclosures"`
	GraphDigestSHA256       string              `json:"graph_digest_sha256"`
}

type PQGraphInput struct {
	RepoID             string
	RepoRoot           string
	Anchor             sdlc.Anchor
	SDLCObs            *sdlc.AggregatedObservation
	SecurityLens       *lenses.SecurityLensResponse
	FIPSFilter         string
	WeakOnly           bool
	RemoteViewReadOnly bool
	Fixture            bool
	Now                func() time.Time
}

type OutcomeMilestone struct {
	MilestoneID       string      `json:"milestone_id"`
	Title             string      `json:"title"`
	Status            string      `json:"status"`
	EvidenceSource    string      `json:"evidence_source"`
	EvidenceSummary   string      `json:"evidence_summary"`
	Anchor            sdlc.Anchor `json:"anchor"`
}

type AutonomousFleetWave struct {
	WaveID                string `json:"wave_id"`
	Label                 string `json:"label"`
	Scope                 string `json:"scope"`
	Status                string `json:"status"`
	ReposTargeted         int    `json:"repos_targeted"`
	VerifiedOutcomesCount *int   `json:"verified_outcomes_count"`
	TotalOutcomesCount    *int   `json:"total_outcomes_count"`
	ExactRatioLabel       string `json:"exact_ratio_label"`
	Disclosure            string `json:"disclosure"`
}

type StrategicInitiative struct {
	InitiativeID          string             `json:"initiative_id"`
	Title                 string             `json:"title"`
	Horizon               string             `json:"horizon"`
	InvariantName         string             `json:"architectural_invariant"`
	Status                string             `json:"status"`
	MilestonesVerified    *int               `json:"milestones_verified"`
	MilestonesTotal       *int               `json:"milestones_total"`
	ExactRatioLabel       string             `json:"exact_ratio_label"`
	EconomicRiskIndicator string             `json:"economic_risk_indicator"`
	Milestones            []OutcomeMilestone `json:"milestones"`
}

type StrategicOutcomesResponse struct {
	SchemaVersion            string                `json:"schema_version"`
	GeneratedAt              string                `json:"generated_at"`
	RepoID                   string                `json:"repo_id"`
	Anchor                   sdlc.Anchor           `json:"anchor"`
	ReadOnly                 bool                  `json:"read_only"`
	RemoteViewReadOnly       bool                  `json:"remote_view_read_only"`
	GrantsReadiness          bool                  `json:"grants_readiness"`
	BypassesDecapodValidate  bool                  `json:"bypasses_decapod_validate"`
	ZeroEmployeeSurveillance bool                  `json:"zero_employee_surveillance"`
	ZeroSourceCodeClutter    bool                  `json:"zero_source_code_clutter"`
	NullNeverZero            bool                  `json:"null_never_zero"`
	AuthorityBoundary        string                `json:"authority_boundary"`
	TotalVerifiedMilestones  *int                  `json:"total_verified_milestones"`
	TotalMilestones          *int                  `json:"total_milestones"`
	ExactOverallRatioLabel   string                `json:"exact_overall_ratio_label"`
	Initiatives              []StrategicInitiative `json:"initiatives"`
	AutonomousFleetWaves     []AutonomousFleetWave `json:"autonomous_fleet_waves"`
	UnobservedDisclosures    []string              `json:"unobserved_disclosures"`
	OutcomesDigestSHA256     string                `json:"outcomes_digest_sha256"`
}

type OutcomesInput struct {
	RepoID             string
	RepoRoot           string
	Anchor             sdlc.Anchor
	Snapshot           *snapshot.Snapshot
	SDLCObs            *sdlc.AggregatedObservation
	DeliveryPlane      *delivery.Plane
	FormalStrata       *FormalStrataResponse
	PQGraph            *PQAttestationGraphResponse
	Scorecard          *scorecards.RepoScorecard
	HorizonFilter      string
	InitiativeFilter   string
	RemoteViewReadOnly bool
	Fixture            bool
	Now                func() time.Time
}

func nowUTC(fn func() time.Time) string {
	if fn != nil {
		return fn().UTC().Format(time.RFC3339)
	}
	return time.Now().UTC().Format(time.RFC3339)
}

func intPtr(v int) *int {
	c := v
	return &c
}

func int64Ptr(v int64) *int64 {
	c := v
	return &c
}

func sha256Hex(parts ...string) string {
	h := sha256.New()
	for _, p := range parts {
		h.Write([]byte(p))
		h.Write([]byte{0})
	}
	return hex.EncodeToString(h.Sum(nil))
}

func nonEmpty(a, b string) string {
	if strings.TrimSpace(a) != "" {
		return strings.TrimSpace(a)
	}
	return strings.TrimSpace(b)
}

type committedGit struct {
	repoRoot string
	paths    localgit.Paths
	scopeErr error
}

func newCommittedGit(repoRoot string) *committedGit {
	if strings.TrimSpace(repoRoot) == "" {
		return &committedGit{scopeErr: errors.New("empty repo root")}
	}
	abs, err := filepath.Abs(repoRoot)
	if err != nil {
		abs = repoRoot
	}
	paths, scopeErr := localgit.Resolve(abs)
	return &committedGit{repoRoot: abs, paths: paths, scopeErr: scopeErr}
}

func (g *committedGit) cmd(ctx context.Context, args ...string) (*exec.Cmd, error) {
	if g == nil || g.scopeErr != nil {
		return nil, errors.New("git reader unavailable")
	}
	fullArgs := []string{"--no-pager", "-C", g.repoRoot, "-c", "core.fsmonitor=false", "--git-dir=" + g.paths.GitDir}
	if !g.paths.Bare {
		fullArgs = append(fullArgs, "--work-tree="+g.repoRoot)
	}
	c := exec.CommandContext(ctx, "git", append(fullArgs, args...)...)
	env := slices.DeleteFunc(c.Environ(), func(entry string) bool {
		k, _, _ := strings.Cut(entry, "=")
		return strings.HasPrefix(k, "GIT_")
	})
	c.Env = append(env,
		"GIT_TERMINAL_PROMPT=0",
		"GIT_OPTIONAL_LOCKS=0",
		"GIT_NO_LAZY_FETCH=1",
		"GIT_NO_REPLACE_OBJECTS=1",
		"GIT_ALLOW_PROTOCOL=",
		"GIT_COMMON_DIR="+g.paths.CommonDir,
		"LC_ALL=C",
	)
	return c, nil
}

func (g *committedGit) readBlob(ctx context.Context, rev, relPath string, limit int) ([]byte, bool) {
	if g == nil || g.scopeErr != nil {
		return nil, false
	}
	if strings.TrimSpace(rev) == "" {
		rev = "HEAD"
	}
	cleanRel := strings.TrimPrefix(filepath.ToSlash(strings.TrimSpace(relPath)), "./")
	if cleanRel == "" || strings.Contains(cleanRel, "..") {
		return nil, false
	}
	tctx, cancel := context.WithTimeout(ctx, gitReadTimeout)
	defer cancel()
	c, err := g.cmd(tctx, "cat-file", "blob", rev+":"+cleanRel)
	if err != nil {
		return nil, false
	}
	out, err := c.Output()
	if err != nil {
		return nil, false
	}
	if limit > 0 && len(out) > limit {
		return nil, false
	}
	return out, true
}

func (g *committedGit) listFormalSpecPaths(ctx context.Context, rev string) []string {
	if g == nil || g.scopeErr != nil {
		return nil
	}
	if strings.TrimSpace(rev) == "" {
		rev = "HEAD"
	}
	tctx, cancel := context.WithTimeout(ctx, gitReadTimeout)
	defer cancel()
	c, err := g.cmd(tctx, "ls-tree", "-r", "-l", "-z", rev)
	if err != nil {
		return nil
	}
	out, err := c.Output()
	if err != nil {
		return nil
	}
	sc := bufio.NewScanner(bytes.NewReader(out))
	sc.Buffer(make([]byte, 0, 64*1024), 4*1024*1024)
	sc.Split(func(data []byte, atEOF bool) (int, []byte, error) {
		if i := bytes.IndexByte(data, 0); i >= 0 {
			return i + 1, data[:i], nil
		}
		if atEOF && len(data) != 0 {
			return 0, nil, errors.New("incomplete ls-tree record")
		}
		return 0, nil, nil
	})
	var hits []string
	for sc.Scan() {
		line := sc.Text()
		tab := strings.IndexByte(line, '\t')
		if tab == -1 {
			continue
		}
		meta := strings.Fields(line[:tab])
		if len(meta) < 4 || meta[1] != "blob" {
			continue
		}
		sz, err := strconv.ParseInt(meta[3], 10, 64)
		if err != nil || sz > maxCommittedBlobBytes {
			continue
		}
		p := line[tab+1:]
		low := strings.ToLower(p)
		if strings.HasSuffix(low, ".tla") || strings.HasSuffix(low, ".lean") ||
			strings.Contains(low, "kani") || strings.Contains(low, "verus") {
			hits = append(hits, p)
			if len(hits) >= 64 {
				break
			}
		}
	}
	sort.Strings(hits)
	return hits
}

func EvaluateObligationFreshness(
	ob ProofObligation,
	currentHeadSHA string,
	resolveFileSHA256 func(path string) (string, bool),
) ProofObligation {
	out := ob
	if !IsValidProverKind(out.Prover) {
		out.Prover = ProverPropertySymbolic
	}
	if !IsValidProofVerdict(out.RecordedVerdict) {
		out.RecordedVerdict = VerdictUnproven
	}
	out.EffectiveVerdict = out.RecordedVerdict
	out.InvalidatedByDigest = false
	out.InvalidationReason = ""

	curHead := strings.ToLower(strings.TrimSpace(currentHeadSHA))
	recHead := strings.ToLower(strings.TrimSpace(out.Anchor.CommitSHA))
	commitDrifted := curHead != "" && recHead != "" && curHead != recHead

	anyFileDiverged := false
	anyFileMissing := false
	updatedFiles := make([]GuardedFileDigest, 0, len(out.GuardedFiles))
	for _, gf := range out.GuardedFiles {
		u := gf
		rec := strings.ToLower(strings.TrimSpace(gf.RecordedSHA256))
		if resolveFileSHA256 != nil {
			if cur, ok := resolveFileSHA256(gf.Path); ok && strings.TrimSpace(cur) != "" {
				curNorm := strings.ToLower(strings.TrimSpace(cur))
				u.CurrentSHA256 = curNorm
				if rec != "" && curNorm == rec {
					u.DigestMatched = true
					u.Status = "matched"
				} else {
					u.DigestMatched = false
					u.Status = "diverged"
					anyFileDiverged = true
				}
			} else {
				u.DigestMatched = false
				u.Status = "missing"
				anyFileMissing = true
			}
		} else {
			if u.CurrentSHA256 != "" && rec != "" && strings.EqualFold(u.CurrentSHA256, rec) {
				u.DigestMatched = true
				u.Status = "matched"
			} else if u.CurrentSHA256 != "" {
				u.DigestMatched = false
				u.Status = "diverged"
				anyFileDiverged = true
			} else {
				u.DigestMatched = false
				u.Status = "unobserved"
			}
		}
		updatedFiles = append(updatedFiles, u)
	}
	out.GuardedFiles = updatedFiles

	if out.RecordedVerdict == VerdictProofObligationDischarged {
		switch {
		case anyFileDiverged:
			out.InvalidatedByDigest = true
			out.EffectiveVerdict = VerdictUnproven
			out.InvalidationReason = "guarded_file_digest_mismatch"
		case anyFileMissing:
			out.InvalidatedByDigest = true
			out.EffectiveVerdict = VerdictUnproven
			out.InvalidationReason = "guarded_file_missing"
		case commitDrifted:
			out.InvalidatedByDigest = true
			out.EffectiveVerdict = VerdictUnproven
			out.InvalidationReason = "commit_sha_drift"
		}
	}

	if out.RecordedVerdict == VerdictSolverTimeout || out.RecordedVerdict == VerdictSolverUnavailable {
		out.EffectiveVerdict = out.RecordedVerdict
	}

	if out.EffectiveVerdict == VerdictCounterexampleFound && out.AmnionRemediationPrompt == "" {
		out.AmnionRemediationPrompt = fmt.Sprintf(
			"Resolve %s counterexample for obligation %s (%s) in %s.",
			out.Prover, out.ObligationID, out.Title, nonEmpty(out.SpecPath, out.ComponentID),
		)
	}
	return out
}

func fixtureObligations(repoID string, anchor sdlc.Anchor) []ProofObligation {
	dg1 := sha256Hex("fixture_guarded_file", "internal/server/zero_secret_gate.go", anchor.CommitSHA)
	dg2 := sha256Hex("fixture_guarded_file", "internal/delivery/policy.go", anchor.CommitSHA)
	dg3 := sha256Hex("fixture_guarded_file", "internal/crypto/pq_handshake.go", anchor.CommitSHA)
	dg4 := sha256Hex("fixture_guarded_file", "internal/warroom/warroom.go", anchor.CommitSHA)
	dg5 := sha256Hex("fixture_guarded_file", "internal/manifold/counterfactual.go", anchor.CommitSHA)
	return []ProofObligation{
		{
			ObligationID:        "ob_kani_zero_secret_gate",
			Title:               "Browser Zero-Secret Gate fails closed on all forbidden keys",
			Prover:              ProverKani,
			ComponentID:         "internal/server",
			CriticalRegionKind:  "access_control",
			SpecPath:            "proofs/kani/zero_secret_gate_proof.rs",
			Line:                42,
			RecordedVerdict:     VerdictProofObligationDischarged,
			SolverVersion:       "kani-0.59.0",
			SolverDurationMs:    int64Ptr(1420),
			ProofArtifactDigest: sha256Hex("proof", "ob_kani_zero_secret_gate", anchor.CommitSHA),
			Anchor:              anchor,
			GuardedFiles: []GuardedFileDigest{
				{Path: "internal/server/zero_secret_gate.go", RecordedSHA256: dg1, CurrentSHA256: dg1, DigestMatched: true, Status: "matched"},
			},
		},
		{
			ObligationID:        "ob_tlaplus_delivery_fencing",
			Title:               "Delivery execution fencing prevents double-apply under concurrent leases",
			Prover:              ProverTLAPlus,
			ComponentID:         "internal/delivery",
			CriticalRegionKind:  "state_machine",
			SpecPath:            "proofs/tla/DeliveryLeaseFencing.tla",
			Line:                118,
			RecordedVerdict:     VerdictCounterexampleFound,
			SolverVersion:       "tlc-2.18",
			SolverDurationMs:    int64Ptr(3890),
			ProofArtifactDigest: sha256Hex("proof", "ob_tlaplus_delivery_fencing", anchor.CommitSHA),
			Anchor:              anchor,
			GuardedFiles: []GuardedFileDigest{
				{Path: "internal/delivery/policy.go", RecordedSHA256: dg2, CurrentSHA256: dg2, DigestMatched: true, Status: "matched"},
			},
			Counterexample: &CounterexampleTrace{
				InvariantViolated: "SingleActiveExecutionPerEnvironment",
				Path:              "internal/delivery/policy.go",
				Line:              194,
				Steps: []string{
					"State 1: Lease L1 acquired on env=staging (gen=4)",
					"State 2: Clock skew expires L1 before adapter ACK returns",
					"State 3: Lease L2 acquired (gen=5) while L1 in-flight retry commits",
				},
				StateAssignments: map[string]string{
					"env":         "staging",
					"lease_gen_a": "4",
					"lease_gen_b": "5",
					"in_flight":   "2",
				},
			},
		},
		{
			ObligationID:        "ob_verus_pq_hybrid_kem",
			Title:               "Hybrid X25519+ML-KEM-768 combiner preserves IND-CCA2 confidentiality",
			Prover:              ProverVerus,
			ComponentID:         "internal/lenses",
			CriticalRegionKind:  "crypto_path",
			SpecPath:            "proofs/verus/hybrid_kem_combiner.rs",
			Line:                84,
			RecordedVerdict:     VerdictProofObligationDischarged,
			SolverVersion:       "verus-0.2026.10",
			SolverDurationMs:    int64Ptr(2640),
			ProofArtifactDigest: sha256Hex("proof", "ob_verus_pq_hybrid_kem", anchor.CommitSHA),
			Anchor:              anchor,
			GuardedFiles: []GuardedFileDigest{
				{Path: "internal/crypto/pq_handshake.go", RecordedSHA256: dg3, CurrentSHA256: dg3, DigestMatched: true, Status: "matched"},
			},
		},
		{
			ObligationID:        "ob_lean_warroom_monotonic_seq",
			Title:               "War-Room event sequence log is strictly monotonic under concurrent appends",
			Prover:              ProverLean,
			ComponentID:         "internal/warroom",
			CriticalRegionKind:  "concurrency_boundary",
			SpecPath:            "proofs/lean/WarRoomSeqMonotonic.lean",
			Line:                61,
			RecordedVerdict:     VerdictSolverTimeout,
			SolverVersion:       "lean-4.14.0",
			SolverDurationMs:    int64Ptr(30000),
			ProofArtifactDigest: sha256Hex("proof", "ob_lean_warroom_monotonic_seq", anchor.CommitSHA),
			Anchor:              anchor,
			GuardedFiles: []GuardedFileDigest{
				{Path: "internal/warroom/warroom.go", RecordedSHA256: dg4, CurrentSHA256: dg4, DigestMatched: true, Status: "matched"},
			},
		},
		{
			ObligationID:        "ob_propsym_counterfactual_zero_write",
			Title:               "Counterfactual perturbation engine preserves observed graph immutability",
			Prover:              ProverPropertySymbolic,
			ComponentID:         "internal/manifold",
			CriticalRegionKind:  "protocol_invariant",
			SpecPath:            "proofs/symbolic/counterfactual_immutability.spec",
			Line:                27,
			RecordedVerdict:     VerdictSolverUnavailable,
			SolverVersion:       "z3-unavailable",
			SolverDurationMs:    nil,
			Anchor:              anchor,
			GuardedFiles: []GuardedFileDigest{
				{Path: "internal/manifold/counterfactual.go", RecordedSHA256: dg5, CurrentSHA256: dg5, DigestMatched: true, Status: "matched"},
			},
		},
	}
}

func BuildFormalStrata(ctx context.Context, in StrataInput) FormalStrataResponse {
	repoID := nonEmpty(in.RepoID, "default")
	anchor := in.Anchor
	if anchor.RepoID == "" {
		anchor.RepoID = repoID
	}
	if in.Fixture && anchor.CommitSHA == "" {
		anchor.CommitSHA = "9cda9842b32463a9757f9eb05dfa9ed67929783c"
		anchor.HashAlg = "sha1"
		anchor.Branch = "main"
		anchor.Tag = "v5.2.0"
	}
	anchor.Normalize("")

	cg := newCommittedGit(in.RepoRoot)
	var rawObligations []ProofObligation
	disclosures := []string{
		"Formal verification proof strata preserve strict 5-way honesty (Unproven, CounterexampleFound, ProofObligationDischarged, SolverTimeout, SolverUnavailable).",
		"SolverTimeout and SolverUnavailable obligations are NEVER conflated with ProofObligationDischarged.",
		"Any guarded-file SHA-256 or commit-SHA divergence automatically invalidates discharged proofs to Unproven.",
	}

	if len(in.RecordedObligations) > 0 {
		rawObligations = append(rawObligations, in.RecordedObligations...)
	} else if in.Fixture && strings.TrimSpace(in.RepoRoot) == "" {
		rawObligations = fixtureObligations(repoID, anchor)
		disclosures = append(disclosures, "Illustrative offline fixture formal obligations; NOT live solver receipts.")
	} else {

		if raw, ok := cg.readBlob(ctx, anchor.CommitSHA, ".decapod/formal-proofs.json", maxFormalManifestSize); ok {
			var manifest RecordedObligationManifest
			if json.Unmarshal(raw, &manifest) == nil && len(manifest.Obligations) > 0 {
				rawObligations = append(rawObligations, manifest.Obligations...)
			}
		}

		if len(rawObligations) == 0 {
			specPaths := cg.listFormalSpecPaths(ctx, anchor.CommitSHA)
			for _, p := range specPaths {
				prover := ProverPropertySymbolic
				low := strings.ToLower(p)
				switch {
				case strings.HasSuffix(low, ".tla"):
					prover = ProverTLAPlus
				case strings.HasSuffix(low, ".lean"):
					prover = ProverLean
				case strings.Contains(low, "kani"):
					prover = ProverKani
				case strings.Contains(low, "verus"):
					prover = ProverVerus
				}
				var gfs []GuardedFileDigest
				if blob, ok := cg.readBlob(ctx, anchor.CommitSHA, p, maxCommittedBlobBytes); ok {
					sum := sha256.Sum256(blob)
					dg := hex.EncodeToString(sum[:])
					gfs = append(gfs, GuardedFileDigest{
						Path:           p,
						RecordedSHA256: dg,
						CurrentSHA256:  dg,
						DigestMatched:  true,
						Status:         "matched",
					})
				}
				rawObligations = append(rawObligations, ProofObligation{
					ObligationID:       "ob_discovered_" + sha256Hex(repoID, p)[:10],
					Title:              "Discovered formal spec without machine-checked receipt: " + filepath.Base(p),
					Prover:             prover,
					ComponentID:        manifold.ComponentIDForPath(p),
					CriticalRegionKind: "protocol_invariant",
					SpecPath:           p,
					RecordedVerdict:    VerdictSolverUnavailable,
					Anchor:             anchor,
					GuardedFiles:       gfs,
				})
			}
		}
		if len(rawObligations) == 0 {
			disclosures = append(disclosures, "No committed .decapod/formal-proofs.json or Kani/TLA+/Verus/Lean specs observed; formal strata counts remain explicitly unobserved (null).")
		}
	}

	resolveFileDigest := func(relPath string) (string, bool) {
		if in.ObservedFileDigests != nil {
			if dg, ok := in.ObservedFileDigests[relPath]; ok {
				return dg, true
			}
		}
		if in.Fixture && strings.TrimSpace(in.RepoRoot) == "" {
			return "", false
		}
		if blob, ok := cg.readBlob(ctx, anchor.CommitSHA, relPath, maxCommittedBlobBytes); ok {
			sum := sha256.Sum256(blob)
			return hex.EncodeToString(sum[:]), true
		}
		return "", false
	}

	proverFilter := strings.TrimSpace(in.ProverFilter)
	verdictFilter := strings.TrimSpace(in.VerdictFilter)

	evaluated := make([]ProofObligation, 0, len(rawObligations))
	regionStats := map[string]*AssuranceRegion{}
	var dischargedCnt, counterexCnt, unprovenCnt, timeoutCnt, unavailCnt, driftCnt int

	for _, rawOb := range rawObligations {
		var resolver func(string) (string, bool)
		if in.ObservedFileDigests != nil || strings.TrimSpace(in.RepoRoot) != "" {
			resolver = resolveFileDigest
		}
		ev := EvaluateObligationFreshness(rawOb, anchor.CommitSHA, resolver)
		if ev.Anchor.RepoID == "" {
			ev.Anchor.RepoID = repoID
		}
		ev.Anchor.Normalize(ev.SpecPath)
		if ev.ComponentID == "" {
			ev.ComponentID = manifold.ComponentIDForPath(ev.SpecPath)
		}

		if proverFilter != "" && !strings.EqualFold(string(ev.Prover), proverFilter) {
			continue
		}
		if verdictFilter != "" && !strings.EqualFold(string(ev.EffectiveVerdict), verdictFilter) {
			continue
		}

		evaluated = append(evaluated, ev)
		if ev.InvalidatedByDigest {
			driftCnt++
		}
		switch ev.EffectiveVerdict {
		case VerdictProofObligationDischarged:
			dischargedCnt++
		case VerdictCounterexampleFound:
			counterexCnt++
		case VerdictUnproven:
			unprovenCnt++
		case VerdictSolverTimeout:
			timeoutCnt++
		case VerdictSolverUnavailable:
			unavailCnt++
		}

		comp := nonEmpty(ev.ComponentID, "repo/root")
		reg, ok := regionStats[comp]
		if !ok {
			reg = &AssuranceRegion{ComponentID: comp}
			regionStats[comp] = reg
		}
		switch ev.EffectiveVerdict {
		case VerdictProofObligationDischarged:
			reg.DischargedProofs++
		case VerdictCounterexampleFound:
			reg.OpenCounterex++
		default:
			reg.NonDischarged++
		}
	}

	sort.Slice(evaluated, func(i, j int) bool { return evaluated[i].ObligationID < evaluated[j].ObligationID })

	regions := make([]AssuranceRegion, 0, len(regionStats))
	provedRegionCnt := 0
	samplingRegionCnt := 0
	for _, reg := range regionStats {
		switch {
		case reg.OpenCounterex > 0:
			reg.AssuranceStratum = "counterexample_open"
			reg.Summary = fmt.Sprintf("%d open formal counterexample(s); blocks formal assurance claim.", reg.OpenCounterex)
		case reg.DischargedProofs > 0 && reg.NonDischarged == 0:
			reg.AssuranceStratum = "formally_proved"
			reg.Summary = fmt.Sprintf("%d machine-checked formal obligation(s) discharged against exact guarded digests.", reg.DischargedProofs)
			provedRegionCnt++
		case reg.DischargedProofs > 0:
			reg.AssuranceStratum = "sampling_tested_only"
			reg.Summary = fmt.Sprintf("%d discharged, %d unproven/timed-out/unavailable obligations remain.", reg.DischargedProofs, reg.NonDischarged)
			samplingRegionCnt++
		default:
			reg.AssuranceStratum = "unproven"
			reg.Summary = fmt.Sprintf("0 discharged obligations (%d unproven/timeout/unavailable).", reg.NonDischarged)
			samplingRegionCnt++
		}
		regions = append(regions, *reg)
	}
	sort.Slice(regions, func(i, j int) bool { return regions[i].ComponentID < regions[j].ComponentID })

	summary := FormalStrataSummary{
		InvalidatedByDriftCount:   driftCnt,
		FormallyProvedRegionCount: provedRegionCnt,
		SamplingTestedRegionCount: samplingRegionCnt,
	}
	if len(evaluated) > 0 {
		summary.TotalObligations = intPtr(len(evaluated))
		summary.DischargedCount = intPtr(dischargedCnt)
		summary.CounterexampleCount = intPtr(counterexCnt)
		summary.UnprovenCount = intPtr(unprovenCnt)
		summary.SolverTimeoutCount = intPtr(timeoutCnt)
		summary.SolverUnavailableCount = intPtr(unavailCnt)
	}

	resp := FormalStrataResponse{
		SchemaVersion:                     FormalProofSchemaVersion,
		GeneratedAt:                       nowUTC(in.Now),
		RepoID:                            repoID,
		Anchor:                            anchor,
		ReadOnly:                          true,
		RemoteViewReadOnly:                in.RemoteViewReadOnly,
		GrantsReadiness:                   false,
		BypassesDecapodValidate:           false,
		NullNeverZero:                     true,
		NeverConflateTimeoutOrUnavailable: true,
		AutoInvalidateOnDigestDivergence:  true,
		AuthorityBoundary:                 AuthorityBoundary,
		ProverFilter:                      proverFilter,
		VerdictFilter:                     verdictFilter,
		Summary:                           summary,
		Obligations:                       evaluated,
		AssuranceRegions:                  regions,
		UnobservedDisclosures:             disclosures,
	}

	digestView := resp
	digestView.GeneratedAt = ""
	digestView.StrataDigestSHA256 = ""
	if raw, err := json.Marshal(digestView); err == nil {
		sum := sha256.Sum256(raw)
		resp.StrataDigestSHA256 = hex.EncodeToString(sum[:])
	}
	return resp
}

func BuildPQAttestationGraph(ctx context.Context, in PQGraphInput) PQAttestationGraphResponse {
	repoID := nonEmpty(in.RepoID, "default")
	anchor := in.Anchor
	if anchor.RepoID == "" {
		anchor.RepoID = repoID
	}
	if in.Fixture && anchor.CommitSHA == "" {
		anchor.CommitSHA = "9cda9842b32463a9757f9eb05dfa9ed67929783c"
		anchor.HashAlg = "sha1"
		anchor.Branch = "main"
		anchor.Tag = "v5.2.0"
	}
	anchor.Normalize("")

	sec := in.SecurityLens
	if sec == nil {
		built := lenses.BuildSecurityLens(ctx, lenses.SecurityLensInput{
			RepoID:             repoID,
			RepoRoot:           in.RepoRoot,
			Anchor:             anchor,
			SDLCObs:            in.SDLCObs,
			RemoteViewReadOnly: in.RemoteViewReadOnly,
			Fixture:            in.Fixture && strings.TrimSpace(in.RepoRoot) == "",
			Now:                in.Now,
		})
		sec = &built
	}

	seals := make([]FederatedPQSeal, 0, 16)
	edges := make([]PQAttestationEdge, 0, 16)
	disclosures := []string{
		"Federated PQ Attestation Graph evaluates FIPS 203 (ML-KEM), FIPS 204 (ML-DSA), and FIPS 205 (SLH-DSA) 30-year archival custody seals.",
		"External dependencies lacking a verified decapod.federated-attestation.v1 seal remain explicitly unsealed_unobserved.",
	}

	if in.Fixture && strings.TrimSpace(in.RepoRoot) == "" {
		seals = []FederatedPQSeal{
			{
				SealID:               "seal_root_" + repoID,
				AttestationSchema:    FederatedAttestationSchemaVersion,
				SubjectKind:          "repository",
				SubjectID:            repoID,
				OrgID:                "org-primary",
				KEMAlgorithm:         "X25519MLKEM768",
				SignatureAlgorithm:   "SLH-DSA-SHA2-128s+ML-DSA-65",
				FIPSStandards:        []string{"FIPS-203", "FIPS-204", "FIPS-205"},
				ArchivalCustody30Yr:  "sealed_slh_dsa",
				ArchivalHorizonYears: 30,
				QuantumSafe:          true,
				IsClassicalWeakLink:  false,
				UpstreamAttester:     "decapod-archival-notary",
				SealDigestSHA256:     sha256Hex("seal", repoID, anchor.CommitSHA),
				Anchor:               anchor,
				Disclosure:           "Illustrative fixture hybrid FIPS 203/204/205 archival custody seal.",
			},
			{
				SealID:               "seal_dep_crypto_vault",
				AttestationSchema:    FederatedAttestationSchemaVersion,
				SubjectKind:          "dependency",
				SubjectID:            "pkg:golang/github.com/partner/pq-kms-sdk@v2.4.0",
				OrgID:                "partner-kms-vendor",
				KEMAlgorithm:         "ML-KEM-1024",
				SignatureAlgorithm:   "ML-DSA-87",
				FIPSStandards:        []string{"FIPS-203", "FIPS-204"},
				ArchivalCustody30Yr:  "sealed_hybrid_mldsa",
				ArchivalHorizonYears: 30,
				QuantumSafe:          true,
				IsClassicalWeakLink:  false,
				UpstreamAttester:     "partner-kms-federation-root",
				SealDigestSHA256:     sha256Hex("seal", "pq-kms-sdk", anchor.CommitSHA),
				Anchor:               anchor,
				Disclosure:           "Hybrid ML-KEM-1024 + ML-DSA-87 verified upstream seal (SLH-DSA stateless cosign pending).",
			},
			{
				SealID:               "seal_dep_legacy_jwt",
				AttestationSchema:    FederatedAttestationSchemaVersion,
				SubjectKind:          "dependency",
				SubjectID:            "pkg:golang/github.com/legacy/rsa-token-verifier@v1.9.2",
				OrgID:                "legacy-vendor",
				KEMAlgorithm:         "RSA-2048",
				SignatureAlgorithm:   "RSA-2048-only",
				FIPSStandards:        []string{},
				ArchivalCustody30Yr:  "classical_only_at_risk",
				ArchivalHorizonYears: 30,
				QuantumSafe:          false,
				IsClassicalWeakLink:  true,
				UpstreamAttester:     "unattested_classical_vendor",
				SealDigestSHA256:     sha256Hex("seal", "rsa-token-verifier", anchor.CommitSHA),
				Anchor:               anchor,
				Disclosure:           "Classical-only RSA-2048 weak link exposed to Harvest-Now-Decrypt-Later (HNDL) over a 30-year archival horizon.",
			},
			{
				SealID:               "seal_vendor_billing_gw",
				AttestationSchema:    FederatedAttestationSchemaVersion,
				SubjectKind:          "vendor_service",
				SubjectID:            "vendor:payments-clearing-gw",
				OrgID:                "partner-clearing",
				KEMAlgorithm:         "unobserved",
				SignatureAlgorithm:   "unobserved",
				FIPSStandards:        []string{},
				ArchivalCustody30Yr:  "unsealed_unobserved",
				ArchivalHorizonYears: 30,
				QuantumSafe:          false,
				IsClassicalWeakLink:  false,
				UpstreamAttester:     "unobserved",
				Anchor:               anchor,
				Disclosure:           "External vendor has not published a verifiable decapod.federated-attestation.v1 seal.",
			},
		}
		edges = []PQAttestationEdge{
			{FromID: repoID, ToID: "pkg:golang/github.com/partner/pq-kms-sdk@v2.4.0", Relation: "depends_on", TrustStatus: "hybrid_verified"},
			{FromID: repoID, ToID: "pkg:golang/github.com/legacy/rsa-token-verifier@v1.9.2", Relation: "depends_on", TrustStatus: "classical_weak_link"},
			{FromID: repoID, ToID: "vendor:payments-clearing-gw", Relation: "depends_on", TrustStatus: "unsealed_unobserved"},
		}
		disclosures = append(disclosures, "Illustrative offline fixture federated PQ attestation graph; NOT live vendor attestation seals.")
	} else {

		fipsSet := map[string]bool{}
		hasMLKEM := sec.CBOMFrontier.Summary.FIPS203MLKEMDetected > 0
		hasMLDSA := sec.CBOMFrontier.Summary.FIPS204MLDSADetected > 0
		hasSLHDSA := sec.CBOMFrontier.Summary.FIPS205SLHDSADetected > 0
		if hasMLKEM {
			fipsSet["FIPS-203"] = true
		}
		if hasMLDSA {
			fipsSet["FIPS-204"] = true
		}
		if hasSLHDSA {
			fipsSet["FIPS-205"] = true
		}
		hasClassicalHNDL := sec.CBOMFrontier.Summary.ClassicalHNDLRiskCount != nil && *sec.CBOMFrontier.Summary.ClassicalHNDLRiskCount > 0
		hasWeak := sec.CBOMFrontier.Summary.WeakDeprecatedCount != nil && *sec.CBOMFrontier.Summary.WeakDeprecatedCount > 0

		custody := "unsealed_unobserved"
		kemAlg := "unobserved"
		sigAlg := "unobserved"
		qSafe := false
		weakLink := false
		switch {
		case hasSLHDSA:
			custody = "sealed_slh_dsa"
			sigAlg = "SLH-DSA"
			qSafe = true
		case hasMLDSA:
			custody = "sealed_hybrid_mldsa"
			sigAlg = "ML-DSA"
			qSafe = true
		case hasWeak || hasClassicalHNDL:
			custody = "classical_only_at_risk"
			sigAlg = "classical-only"
			weakLink = true
		}
		if hasMLKEM {
			kemAlg = "ML-KEM"
		} else if hasClassicalHNDL {
			kemAlg = "classical-only"
		}

		repoSeal := FederatedPQSeal{
			SealID:               "seal_repo_" + sha256Hex(repoID, anchor.CommitSHA)[:10],
			AttestationSchema:    FederatedAttestationSchemaVersion,
			SubjectKind:          "repository",
			SubjectID:            repoID,
			OrgID:                "workspace",
			KEMAlgorithm:         kemAlg,
			SignatureAlgorithm:   sigAlg,
			FIPSStandards:        sortedMapKeys(fipsSet),
			ArchivalCustody30Yr:  custody,
			ArchivalHorizonYears: 30,
			QuantumSafe:          qSafe,
			IsClassicalWeakLink:  weakLink,
			UpstreamAttester:     "local_cbom_scanner",
			SealDigestSHA256:     sha256Hex("repo_cbom_seal", repoID, anchor.CommitSHA),
			Anchor:               anchor,
			Disclosure:           "Derived from local read-only CBOM scan of committed repository tree.",
		}
		seals = append(seals, repoSeal)

		for i, pkg := range sec.SupplyChain.Packages {
			if i >= 24 {
				break
			}
			seals = append(seals, FederatedPQSeal{
				SealID:               "seal_pkg_" + sha256Hex(pkg.PURL)[:10],
				AttestationSchema:    FederatedAttestationSchemaVersion,
				SubjectKind:          "dependency",
				SubjectID:            pkg.PURL,
				OrgID:                pkg.Ecosystem,
				KEMAlgorithm:         "unobserved",
				SignatureAlgorithm:   "unobserved",
				FIPSStandards:        []string{},
				ArchivalCustody30Yr:  "unsealed_unobserved",
				ArchivalHorizonYears: 30,
				QuantumSafe:          false,
				IsClassicalWeakLink:  false,
				UpstreamAttester:     "unobserved",
				Anchor:               anchor,
				Disclosure:           "Committed dependency observed from " + pkg.ManifestPath + "; upstream federated PQ attestation is unobserved.",
			})
			edges = append(edges, PQAttestationEdge{
				FromID:      repoID,
				ToID:        pkg.PURL,
				Relation:    "depends_on",
				TrustStatus: "unsealed_unobserved",
			})
		}

		for _, entry := range sec.CBOMFrontier.Entries {
			if entry.MigrationTier == "classical_hndl_risk" || entry.MigrationTier == "weak_deprecated" {
				subID := fmt.Sprintf("%s:%s", entry.ComponentID, entry.Algorithm)
				seals = append(seals, FederatedPQSeal{
					SealID:               "seal_weak_" + sha256Hex(entry.ID, entry.Path)[:10],
					AttestationSchema:    FederatedAttestationSchemaVersion,
					SubjectKind:          "dependency",
					SubjectID:            subID,
					OrgID:                "workspace",
					KEMAlgorithm:         entry.Algorithm,
					SignatureAlgorithm:   entry.Algorithm,
					FIPSStandards:        []string{},
					ArchivalCustody30Yr:  "classical_only_at_risk",
					ArchivalHorizonYears: 30,
					QuantumSafe:          false,
					IsClassicalWeakLink:  true,
					UpstreamAttester:     "local_cbom_scanner",
					Anchor:               entry.Anchor,
					Disclosure:           fmt.Sprintf("Classical/weak primitive %s observed at %s; target upgrade: %s.", entry.Algorithm, entry.Path, nonEmpty(entry.TargetAlgorithm, "FIPS-203/204/205")),
				})
				edges = append(edges, PQAttestationEdge{
					FromID:      repoID,
					ToID:        subID,
					Relation:    "depends_on",
					TrustStatus: "classical_weak_link",
				})
			}
		}
	}

	fipsFilter := strings.ToUpper(strings.TrimSpace(in.FIPSFilter))
	filteredSeals := make([]FederatedPQSeal, 0, len(seals))
	weakLinks := make([]FederatedPQSeal, 0)
	var f203, f204, f205, archivalSealed, weakCnt, unsealedCnt int

	for _, s := range seals {
		if in.WeakOnly && !s.IsClassicalWeakLink {
			continue
		}
		if fipsFilter != "" && !slices.Contains(s.FIPSStandards, fipsFilter) {
			continue
		}
		filteredSeals = append(filteredSeals, s)
		if slices.Contains(s.FIPSStandards, "FIPS-203") {
			f203++
		}
		if slices.Contains(s.FIPSStandards, "FIPS-204") {
			f204++
		}
		if slices.Contains(s.FIPSStandards, "FIPS-205") {
			f205++
		}
		if s.ArchivalCustody30Yr == "sealed_slh_dsa" || s.ArchivalCustody30Yr == "sealed_hybrid_mldsa" {
			archivalSealed++
		}
		if s.IsClassicalWeakLink {
			weakCnt++
			weakLinks = append(weakLinks, s)
		}
		if s.ArchivalCustody30Yr == "unsealed_unobserved" {
			unsealedCnt++
		}
	}

	summary := PQGraphSummary{}
	if len(filteredSeals) > 0 {
		summary.TotalSubjects = intPtr(len(filteredSeals))
		summary.FIPS203MLKEMCount = intPtr(f203)
		summary.FIPS204MLDSACount = intPtr(f204)
		summary.FIPS205SLHDSACount = intPtr(f205)
		summary.Archival30YrSealedCount = intPtr(archivalSealed)
		summary.ClassicalWeakLinkCount = intPtr(weakCnt)
		summary.UnsealedUnobservedCount = intPtr(unsealedCnt)
	}

	resp := PQAttestationGraphResponse{
		SchemaVersion:           CryptoAgilitySchemaVersion,
		UpstreamSealSchema:      FederatedAttestationSchemaVersion,
		GeneratedAt:             nowUTC(in.Now),
		RepoID:                  repoID,
		Anchor:                  anchor,
		ReadOnly:                true,
		RemoteViewReadOnly:      in.RemoteViewReadOnly,
		GrantsReadiness:         false,
		BypassesDecapodValidate: false,
		NullNeverZero:           true,
		ArchivalHorizonYears:    30,
		AuthorityBoundary:       AuthorityBoundary,
		Summary:                 summary,
		Seals:                   filteredSeals,
		Edges:                   edges,
		WeakLinks:               weakLinks,
		UnobservedDisclosures:   disclosures,
	}

	digestView := resp
	digestView.GeneratedAt = ""
	digestView.GraphDigestSHA256 = ""
	if raw, err := json.Marshal(digestView); err == nil {
		sum := sha256.Sum256(raw)
		resp.GraphDigestSHA256 = hex.EncodeToString(sum[:])
	}
	return resp
}

func BuildStrategicOutcomes(ctx context.Context, in OutcomesInput) StrategicOutcomesResponse {
	repoID := nonEmpty(in.RepoID, "default")
	anchor := in.Anchor
	if anchor.RepoID == "" {
		anchor.RepoID = repoID
	}
	if in.Fixture && anchor.CommitSHA == "" {
		anchor.CommitSHA = "9cda9842b32463a9757f9eb05dfa9ed67929783c"
		anchor.HashAlg = "sha1"
		anchor.Branch = "main"
		anchor.Tag = "v5.2.0"
	}
	anchor.Normalize("")

	strata := in.FormalStrata
	if strata == nil {
		s := BuildFormalStrata(ctx, StrataInput{
			RepoID:             repoID,
			RepoRoot:           in.RepoRoot,
			Anchor:             anchor,
			RemoteViewReadOnly: in.RemoteViewReadOnly,
			Fixture:            in.Fixture,
			Now:                in.Now,
		})
		strata = &s
	}

	pq := in.PQGraph
	if pq == nil {
		g := BuildPQAttestationGraph(ctx, PQGraphInput{
			RepoID:             repoID,
			RepoRoot:           in.RepoRoot,
			Anchor:             anchor,
			SDLCObs:            in.SDLCObs,
			RemoteViewReadOnly: in.RemoteViewReadOnly,
			Fixture:            in.Fixture,
			Now:                in.Now,
		})
		pq = &g
	}

	sc := in.Scorecard
	if sc == nil {
		ov := scorecards.BuildScorecardOverview(ctx, scorecards.OverviewInput{
			Repos: []scorecards.RepoInput{
				{
					RepoID:        repoID,
					Name:          repoID,
					OrgID:         "workspace",
					RepoRoot:      in.RepoRoot,
					Anchor:        anchor,
					Snapshot:      in.Snapshot,
					SDLCObs:       in.SDLCObs,
					DeliveryPlane: in.DeliveryPlane,
				},
			},
			RemoteViewReadOnly: in.RemoteViewReadOnly,
			Fixture:            in.Fixture && strings.TrimSpace(in.RepoRoot) == "",
			Now:                in.Now,
		})
		if len(ov.Repos) > 0 {
			c := ov.Repos[0]
			sc = &c
		}
	}

	formalVerified := 0
	formalTotal := 0
	formalStatus := "unobserved"
	formalMilestones := make([]OutcomeMilestone, 0, 3)
	if strata.Summary.TotalObligations != nil && *strata.Summary.TotalObligations > 0 {
		formalTotal = *strata.Summary.TotalObligations
		if strata.Summary.DischargedCount != nil {
			formalVerified = *strata.Summary.DischargedCount
		}
		if strata.Summary.CounterexampleCount != nil && *strata.Summary.CounterexampleCount > 0 {
			formalStatus = "attention_required"
		} else if formalVerified == formalTotal {
			formalStatus = "on_track_verified"
		} else {
			formalStatus = "partial_evidence"
		}
		for i, ob := range strata.Obligations {
			if i >= 4 {
				break
			}
			ms := "in_progress"
			switch ob.EffectiveVerdict {
			case VerdictProofObligationDischarged:
				ms = "verified"
			case VerdictCounterexampleFound:
				ms = "blocked"
			case VerdictSolverUnavailable:
				ms = "unobserved"
			}
			formalMilestones = append(formalMilestones, OutcomeMilestone{
				MilestoneID:     "ms_" + ob.ObligationID,
				Title:           fmt.Sprintf("[%s] %s", ob.Prover, ob.Title),
				Status:          ms,
				EvidenceSource:  "formal_proof",
				EvidenceSummary: fmt.Sprintf("Effective verdict=%s (invalidated_by_drift=%t)", ob.EffectiveVerdict, ob.InvalidatedByDigest),
				Anchor:          ob.Anchor,
			})
		}
	} else {
		formalMilestones = append(formalMilestones, OutcomeMilestone{
			MilestoneID:     "ms_formal_unobserved",
			Title:           "Formal verification proof suite onboarding",
			Status:          "unobserved",
			EvidenceSource:  "formal_proof",
			EvidenceSummary: "No committed machine-checked proof receipts observed yet.",
			Anchor:          anchor,
		})
	}

	pqVerified := 0
	pqTotal := 0
	pqStatus := "unobserved"
	pqMilestones := make([]OutcomeMilestone, 0, 3)
	if pq.Summary.TotalSubjects != nil && *pq.Summary.TotalSubjects > 0 {
		pqTotal = *pq.Summary.TotalSubjects
		if pq.Summary.Archival30YrSealedCount != nil {
			pqVerified = *pq.Summary.Archival30YrSealedCount
		}
		if pq.Summary.ClassicalWeakLinkCount != nil && *pq.Summary.ClassicalWeakLinkCount > 0 {
			pqStatus = "attention_required"
		} else if pqVerified == pqTotal {
			pqStatus = "on_track_verified"
		} else {
			pqStatus = "partial_evidence"
		}
		for i, seal := range pq.Seals {
			if i >= 4 {
				break
			}
			ms := "unobserved"
			switch seal.ArchivalCustody30Yr {
			case "sealed_slh_dsa", "sealed_hybrid_mldsa":
				ms = "verified"
			case "classical_only_at_risk":
				ms = "blocked"
			}
			pqMilestones = append(pqMilestones, OutcomeMilestone{
				MilestoneID:     "ms_" + seal.SealID,
				Title:           fmt.Sprintf("%s (%s)", seal.SubjectID, seal.ArchivalCustody30Yr),
				Status:          ms,
				EvidenceSource:  "pq_attestation",
				EvidenceSummary: fmt.Sprintf("KEM=%s, Sig=%s, FIPS=%s", seal.KEMAlgorithm, seal.SignatureAlgorithm, strings.Join(seal.FIPSStandards, ",")),
				Anchor:          seal.Anchor,
			})
		}
	}

	scVerified := 0
	scTotal := 0
	scStatus := "unobserved"
	scMilestones := make([]OutcomeMilestone, 0, 6)
	if sc != nil && len(sc.Dimensions) > 0 {
		scTotal = len(sc.Dimensions)
		for _, dim := range sc.Dimensions {
			ms := "in_progress"
			switch dim.Tier {
			case scorecards.TierPlatinum, scorecards.TierGold:
				ms = "verified"
				scVerified++
			case scorecards.TierFailing:
				ms = "blocked"
			case scorecards.TierUnobserved:
				ms = "unobserved"
			}
			scMilestones = append(scMilestones, OutcomeMilestone{
				MilestoneID:     "ms_sc_" + string(dim.DimensionID),
				Title:           dim.Label,
				Status:          ms,
				EvidenceSource:  "scorecard",
				EvidenceSummary: fmt.Sprintf("Tier=%s (%s)", dim.Tier, dim.RatioLabel),
				Anchor:          sc.Anchor,
			})
		}
		if sc.OverallTier == scorecards.TierFailing {
			scStatus = "attention_required"
		} else if sc.OverallTier == scorecards.TierPlatinum || sc.OverallTier == scorecards.TierGold {
			scStatus = "on_track_verified"
		} else if sc.OverallTier == scorecards.TierUnobserved {
			scStatus = "unobserved"
		} else {
			scStatus = "partial_evidence"
		}
	}

	initiatives := []StrategicInitiative{
		makeInitiative("init_formal_assurance", "Mathematical Assurance on Critical State Machines & Crypto Paths", "24m-36m", "INV-FORMAL-PROOF-DIGEST-BINDING", formalStatus, formalVerified, formalTotal, "Eliminates entire classes of concurrency & access-control outage risk on critical paths.", formalMilestones),
		makeInitiative("init_pq_archival_custody", "Post-Quantum Federated Trust & 30-Year Archival Custody (FIPS 203/204/205)", "24m-36m", "INV-PQ-ZERO-CLASSICAL-WEAK-LINKS", pqStatus, pqVerified, pqTotal, "Neutralizes Harvest-Now-Decrypt-Later regulatory and cryptographic exposure across dependencies.", pqMilestones),
		makeInitiative("init_governed_maturity", "Evidence-Backed Fleet Engineering Maturity & Compliance Custody", "12m-24m", "INV-PROOF-GATED-READINESS", scStatus, scVerified, scTotal, "Compresses compliance audit & M&A diligence overhead with exact commit-bound proof denominators.", scMilestones),
	}

	horizonFilter := strings.TrimSpace(in.HorizonFilter)
	initFilter := strings.TrimSpace(in.InitiativeFilter)
	filteredInitiatives := make([]StrategicInitiative, 0, len(initiatives))
	totalVer := 0
	totalAll := 0
	anyObserved := false
	for _, initItem := range initiatives {
		if horizonFilter != "" && !strings.EqualFold(initItem.Horizon, horizonFilter) {
			continue
		}
		if initFilter != "" && !strings.EqualFold(initItem.InitiativeID, initFilter) {
			continue
		}
		filteredInitiatives = append(filteredInitiatives, initItem)
		if initItem.MilestonesTotal != nil && *initItem.MilestonesTotal > 0 {
			anyObserved = true
			totalAll += *initItem.MilestonesTotal
			if initItem.MilestonesVerified != nil {
				totalVer += *initItem.MilestonesVerified
			}
		}
	}

	waves := []AutonomousFleetWave{
		{
			WaveID:                "wave_pq_cbom_migration",
			Label:                 "Autonomous PQ/CBOM Migration Wave",
			Scope:                 repoID,
			Status:                waveStatusFromCounts(pqVerified, pqTotal),
			ReposTargeted:         1,
			VerifiedOutcomesCount: nullableCount(pqVerified, pqTotal),
			TotalOutcomesCount:    nullableCount(pqTotal, pqTotal),
			ExactRatioLabel:       ratioLabel(pqVerified, pqTotal),
			Disclosure:            "Tracks verified FIPS 203/204/205 seals vs total observed subjects; zero employee surveillance.",
		},
		{
			WaveID:                "wave_formal_invariant_discharge",
			Label:                 "Formal Proof Discharge & Counterexample Closure Wave",
			Scope:                 repoID,
			Status:                waveStatusFromCounts(formalVerified, formalTotal),
			ReposTargeted:         1,
			VerifiedOutcomesCount: nullableCount(formalVerified, formalTotal),
			TotalOutcomesCount:    nullableCount(formalTotal, formalTotal),
			ExactRatioLabel:       ratioLabel(formalVerified, formalTotal),
			Disclosure:            "Only exact-digest ProofObligationDischarged receipts increment verified outcomes; timeouts and unavailable solvers remain uncounted.",
		},
	}

	var totVerPtr, totAllPtr *int
	overallRatio := "unobserved (0/0)"
	if anyObserved && totalAll > 0 {
		totVerPtr = intPtr(totalVer)
		totAllPtr = intPtr(totalAll)
		overallRatio = fmt.Sprintf("%d/%d", totalVer, totalAll)
	}

	disclosures := []string{
		"Strategic Outcome Steering reports exact integer milestone denominators anchored to observed proofs (grants_readiness=false, zero_employee_surveillance=true, null_never_zero=true).",
		"Unobserved proof domains render as unobserved (0/0) with nullable counts rather than synthetic completion percentages.",
	}
	if in.Fixture && strings.TrimSpace(in.RepoRoot) == "" {
		disclosures = append(disclosures, "Illustrative offline fixture strategic outcomes; NOT live enterprise portfolio state.")
	}

	resp := StrategicOutcomesResponse{
		SchemaVersion:            StrategicOutcomesSchemaVersion,
		GeneratedAt:              nowUTC(in.Now),
		RepoID:                   repoID,
		Anchor:                   anchor,
		ReadOnly:                 true,
		RemoteViewReadOnly:       in.RemoteViewReadOnly,
		GrantsReadiness:          false,
		BypassesDecapodValidate:  false,
		ZeroEmployeeSurveillance: true,
		ZeroSourceCodeClutter:    true,
		NullNeverZero:            true,
		AuthorityBoundary:        AuthorityBoundary,
		TotalVerifiedMilestones:  totVerPtr,
		TotalMilestones:          totAllPtr,
		ExactOverallRatioLabel:   overallRatio,
		Initiatives:              filteredInitiatives,
		AutonomousFleetWaves:     waves,
		UnobservedDisclosures:    disclosures,
	}

	digestView := resp
	digestView.GeneratedAt = ""
	digestView.OutcomesDigestSHA256 = ""
	if raw, err := json.Marshal(digestView); err == nil {
		sum := sha256.Sum256(raw)
		resp.OutcomesDigestSHA256 = hex.EncodeToString(sum[:])
	}
	return resp
}

func makeInitiative(id, title, horizon, inv, status string, verified, total int, econ string, ms []OutcomeMilestone) StrategicInitiative {
	return StrategicInitiative{
		InitiativeID:          id,
		Title:                 title,
		Horizon:               horizon,
		InvariantName:         inv,
		Status:                status,
		MilestonesVerified:    nullableCount(verified, total),
		MilestonesTotal:       nullableCount(total, total),
		ExactRatioLabel:       ratioLabel(verified, total),
		EconomicRiskIndicator: econ,
		Milestones:            ms,
	}
}

func nullableCount(val, total int) *int {
	if total <= 0 {
		return nil
	}
	return intPtr(val)
}

func ratioLabel(verified, total int) string {
	if total <= 0 {
		return "unobserved (0/0)"
	}
	return fmt.Sprintf("%d/%d", verified, total)
}

func waveStatusFromCounts(verified, total int) string {
	if total <= 0 {
		return "unobserved"
	}
	if verified == total {
		return "completed_verified"
	}
	return "active"
}

func sortedMapKeys(m map[string]bool) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		if strings.TrimSpace(k) != "" {
			out = append(out, k)
		}
	}
	sort.Strings(out)
	return out
}
