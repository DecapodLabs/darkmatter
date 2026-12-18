# Validation

## Proof Surfaces

Use the repository build, full Go suite and JavaScript checks declared in the Decapod project configuration. Run the shared browser regressions under `web/morphogenesis` when renderer behavior changes. Check actual desktop and mobile presentation separately. Synthetic data exercises the interface without proving hosted access.

## Flight example

After building the isolated example, run `examples/flight/smoke.py` with Playwright. The browser must preserve the active investigation across navigation, keep drafts separate when switching reports and retain confirmed steps exactly once when replacing a simulated producer. The test blocks remote requests and uses synthetic speech. Production microphone handling, native performance and live provider cancellation remain outside this proof.

## Regression Guardrails

TestHistoricalPinCannotFallThroughToCurrentHead warms the current cache, then tries missing objects, a noncommit tree, a hex tag and an invalid cursor. TestHistoricalComponentMembershipSurvivesDeletion separates neighboring modules from deleted groups. The All Workspaces renderer test checks both single and split panes and changed observation scope.

`TestDiffPaging` covers bounded comparisons. The dependency coverage tests in `internal/manifold/export_test.go` bind projections to a committed tree, exercise trimming and reject complete coverage without examined code. The mounted tests in `workspace_webgl_fallback.test.mjs` check both ordinary and temporary perspectives.

## Promotion Gates

`TestScaleBaselineAndEmpiricalBudgets` measures latency, allocations, retained heap and goroutines. Preserve all ceilings when investigating machine contention. Run full Decapod validation against the committed candidate and accepted main. Verify installation and runtime digests independently before promoting a binary.

## Evidence Artifacts

Keep the approved plan, claims and spec reviews in the current governance record. Record the source revision, target and validation result. Publish the release manifest and checksums with the archive. Retain diagnostic logs outside Git.

<!-- decapod:codebase-contract:start -->

## Codebase Contract Snapshot

- CI workflows (1): `.github/workflows/decapod-validate.yml`
- Integration test targets (0): none detected
<!-- decapod:codebase-contract:end -->

<!-- decapod:codebase-attestation:start -->

## Codebase Attestation

- Repository signal fingerprint: `3708e1bea994bedc903b66c6e8d7c1284986f7ba44cc4e7c6d3ce221445be4d4`
- Significant implementation surfaces: `.github/` (1 files), `README.md/` (1 files), `cmd/` (2 files), `desktop/` (1 files), `examples/` (5 files), `go.mod/` (1 files), `go.sum/` (1 files), `internal/` (262 files), `tests/` (2 files), `web/` (59 files)
- Refreshed from the current codebase by `decapod rpc --op specs.refresh`
<!-- decapod:codebase-attestation:end -->
