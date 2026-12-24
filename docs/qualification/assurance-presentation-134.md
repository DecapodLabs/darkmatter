# Verification Evidence Projection Qualification (#134)

## Scope and Authority Boundary

This qualification report verifies how Darkmatter's existing proof and verification inspection surfaces map authoritative verification receipt fields onto displayed UI state:

- Classic Proofs Lens, Provenance Evidence Readback Drawer, Validation Constellation, and Work View (`web/darkmatter-ui.js`, `web/darkmatter-ui.css`)
- Spatial Workspace verification applicability and inspector channels (`web/morphogenesis/workspace_substrate.js`, `web/morphogenesis/workspace_shell.js`)
- Go snapshot proof normalization and constellation applicability (`internal/snapshot/snapshot.go`, `internal/snapshot/constellation.go`, `internal/snapshot/snapshot_test.go`)

Darkmatter remains strictly read-only (`read_only: true`, `grants_readiness: false`). Verification receipts are projected honestly without elevating unknown, stale, missing, bounded, conditional, not-executed, unsupported, or incomplete records to verified proof, and without fabricating coverage percentages.

## Provenance and Reproducible Commands

- **Accepted Base Commit:** `0de20386123bde53a37fd3ea423858e1e03645cc`
- **Qualification Schema:** `darkmatter.qualification.assurance_presentation_134.v1`
- **Projection Schema:** `darkmatter.verification_evidence_projection.v1`
- **Frozen Synthetic Fixture ID:** `darkmatter.assurance_presentation_134.frozen.v1`
- **Frozen Fixture SHA-256:** `9e5135dd881738797d68857ed9c1380c00864d7031f2cc72ee9bce2fb0eeb225`
- **Machine-Readable Receipt:** [`docs/qualification/assurance-presentation-134.json`](assurance-presentation-134.json)

Reproducible verification commands (run from repository root):

```sh
node --test web/assurance-projection-134.test.mjs
node --test web/darkmatter-ui.test.mjs
go test -p=1 -count=1 ./...
```

To regenerate `docs/qualification/assurance-presentation-134.json` deterministically from the frozen fixture:

```sh
DARKMATTER_EMIT_QUAL_RECEIPT=1 node --test web/assurance-projection-134.test.mjs
```

## Pre-Fix Projection Defects Identified and Remediated

Inspection of the existing proof projection surfaces prior to remediation uncovered six concrete fail-open or scope-dropping defects:

1. **False elevation in `renderEvidenceReadback` (`web/darkmatter-ui.js`):** Previously printed `Current verified (canonical readback)` whenever `record.applicability === 'current_verified' && record.canonical_bound === true`, even when `candidate_sha !== head_sha` (violating the `#10` exact-revision guarantee), `revoked === true`, `assurance_class === 'bounded_observed'`, or `recorded_status` was `conditional` or `incomplete`. It also omitted `coverage_scope`, `conditions`/`assumptions`, `limitations`/`uncertainty`, `producer`, `environment`, and `revoked` fields.
2. **Stale revision tone masking and missing state classification in `describeRecordedEvidence` / `evidenceRecordButton` (`web/darkmatter-ui.js`):** A passing receipt bound to a mismatched commit (`scope === 'different'`) received `tone: 'neutral'` instead of warning tone, and cards did not render an explicit canonical verification state chip, `coverage_scope`, `conditions`, or `limitations`.
3. **Unbound, bounded, and incomplete elevation in `isProofApplicableAndCurrent` (`web/darkmatter-ui.js`):** Pre-fix probing against `projectWorkInspection` showed `t_unbound` (empty `candidate_sha`), `t_bounded` (`assurance_class: 'bounded_observed'`), and `t_incomplete` (`recorded_status: 'incomplete'`) all elevated to `verified_outcome: 'verified_complete'` and `accepted_fact: true`.
4. **Constellation emerald badge elevation (`renderValidationConstellation` / `constellationApplicabilityTone` in `web/darkmatter-ui.js`):** Bindings marked `applicability: 'applicable'` rendered emerald even when `evidence.assurance_class === 'bounded_observed'`, `evidence.revoked === true`, `evidence.recorded_status` was `conditional` or `incomplete`, or `candidate_sha` mismatched active HEAD.
5. **Spatial Workspace bounded-exploration conflation and missing channel fallback (`web/morphogenesis/workspace_substrate.js`, `web/morphogenesis/workspace_shell.js`):** `evaluateVerificationApplicability` returned `verified: true` for `channel: 'bounded_exploration'`, collapsed `not_executed` and `incomplete` into generic `unknown`, dropped scope/condition metadata, and `workspace_shell.js` defaulted an absent `validation.status` to `'observed'` instead of `'unavailable'`.
6. **Go snapshot normalization gaps (`internal/snapshot/snapshot.go`, `internal/snapshot/constellation.go`):** `Proof.IsCurrentVerified()` and `NormalizeProofRecord` did not fail closed on `Revoked: true`, `bounded_observed`, `conditional`, or `not_executed` tokens, and `constellation.go` omitted `"not_executed"` from the skipped/not-executed status class.

### Post-Fix Verification

All six defects were fixed in place with zero regressions across `web/darkmatter-ui.test.mjs`, `web/morphogenesis/workspace_verification.test.mjs`, `web/morphogenesis/shared_release_conformance.test.mjs`, `web/assurance-projection-134.test.mjs`, and `go test -p=1 -count=1 ./...`.

## Expected vs Observed Qualification Matrix (11/11 Passing)

| Case ID | Expected State | Projection / Card / Drawer / Constellation / Substrate | Verified Current | Emerald Badge | Readback Claims Verified | Scope / Conditions / Limits Preserved | No Fabricated % | Result |
| --- | --- | --- | --- | --- | --- | --- | --- | --- |
| `case_known_good` | `known_good` | `known_good` across all 5 surfaces | `true` | `true` | `true` | N/A | N/A | PASS |
| `case_bounded_observed` | `bounded_observed` | `bounded_observed` across all 5 surfaces | `false` | `false` | `false` | Scope + limits preserved | N/A | PASS |
| `case_conditional` | `conditional` | `conditional` across all 5 surfaces | `false` | `false` | `false` | Conditions + limits preserved | N/A | PASS |
| `case_failed` | `failed` | `failed` across all 5 surfaces | `false` | `false` | `false` | N/A | N/A | PASS |
| `case_failed_revoked` | `failed` | `failed` across all 5 surfaces | `false` | `false` | `false` | N/A | N/A | PASS |
| `case_missing` | `missing` | `missing` across all 5 surfaces | `false` | `false` | `false` | N/A | N/A | PASS |
| `case_missing_unbound_pass` | `missing` | `missing` across all 5 surfaces | `false` | `false` | `false` | N/A | N/A | PASS |
| `case_stale` | `stale` | `stale` across all 5 surfaces | `false` | `false` | `false` | N/A | N/A | PASS |
| `case_not_executed` | `not_executed` | `not_executed` across all 5 surfaces | `false` | `false` | `false` | N/A | N/A | PASS |
| `case_unsupported` | `unsupported` | `unsupported` across all 5 surfaces | `false` | `false` | `false` | N/A | N/A | PASS |
| `case_incomplete` | `incomplete` | `incomplete` across all 5 surfaces | `false` | `false` | `false` | Scope + limits preserved | Verified (`null`, no `%`) | PASS |

In addition, live HEAD-advance testing in `web/assurance-projection-134.test.mjs` confirmed that moving the active checkout SHA while a `known_good` evidence readback drawer is open immediately removes `Current verified (canonical readback)` and transitions the open drawer to `Stale / inapplicable to selected revision` (`#10` exact-revision guarantee).

## Display-Path Projection Latency Budget

Measured inside `web/assurance-projection-134.test.mjs` across synthetic runs over the 11-case frozen corpus:

| Path | Runs | Records/Run | p50 (ms) | p95 (ms) | Max (ms) | p95 Budget (ms) | Status |
| --- | --- | --- | --- | --- | --- | --- | --- |
| `pure_projection_batch` | 200 | 11 | 0.0276 | 0.0504 | 0.7605 | 5.0 | PASS |
| `mounted_proofs_refresh_path` | 80 | 11 | 0.4049 | 3.3762 | 10.1783 | 25.0 | PASS |
| `mounted_proofs_display_path` | 40 | 11 | 0.9902 | 4.5355 | 11.5455 | 100.0 | PASS |
