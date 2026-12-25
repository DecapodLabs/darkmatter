# Validation

## Unattended Return-to-Work Briefing, Automation Proxy & Cold-vs-Warm Layer Qualification (#139, #127)

- **Return-to-Work Briefing qualification (`internal/scene/briefing_test.go`, `internal/server/scene_handlers_test.go`, `cmd/darkmatter/query_test.go`, `internal/tui/tui_test.go`, `web/darkmatter-ui.test.mjs`):** Qualifies return after host restart with duplicate Amnion notifications collapsed by canonical key, real unresolved obligations preserved, false-completion controls (agent-reported done, unqualified green check, fake qualification notification, and stale proof never admitted into `independently_qualified`), conversation-summary rejection, pre-aggregation out-of-scope and revoked principal zero-leakage, `ZeroSecretGate` enforcement on `GET /api/scene/v1/return-to-work-briefing`, read-only `--view briefing` CLI determinism with zero checkout mutation, TUI `7: Briefing` parity, and Classic UI collapsed-by-default briefing drawer with distinct exception-driven badges and zero `U+2014` em-dashes.
- **Automation control proxy & scoped prerequisite controls (`internal/amnionbridge/automation_test.go`, `web/darkmatter-ui.test.mjs`):** Verifies zero-dispatch/zero-write/zero-cost dry-run preview across duplicate events, changed payloads, revoked grants, wrong repo, concurrent service contention, prior failure with zero silent re-execution, deliberate pause/cancel inertness, UI closure vs host shutdown catch-up distinction, scoped-prerequisite rejection of wrong ID / duplicate reply / expired prerequisite / scope drift / revision drift / blanket authority claims, fail-closed `501 unsupported` / `503 unavailable` when upstream lacks endpoints, and normalization forcing `grants_authority: false` and `proves_verification: false`.
- **Runtime adapters, negative controls & empirical cold-vs-warm benchmark (`internal/workstation/runtime_adapters_test.go`, `internal/server/workstation_security_test.go`, `docs/runtime-adapters-qualification.md`):** Verifies bounded live capability probes with honest macOS Linux VM accounting and zero auto-cluster provisioning, fail-closed `403 isolation_boundary_denied` without silent downgrade, stale TTL rejection (`ErrLayerStale`), changed base revision rejection (`ErrLayerBaseRevisionMismatch`), corrupted SHA-256 digest rejection (`ErrLayerCorrupted`), non-inheritance of `.env`/custody/conversations, shared external target contention refusal (`ErrSharedExternalTargetConflict`), and post-cancellation/revocation zero-residual cleanup. Records actual `darwin/arm64` measurements (`cold_launch_ms=800.68`, `warm_launch_ms=57.92`, `cold_ttfa_ms=831.01`, `warm_ttfa_ms=87.01`, `disk_layer_bytes=33514`, `disk_mutable_delta_bytes=33554`, `cold_cpu_ms=48.86`, `warm_cpu_ms=5.82`, `peak_rss_kb=17024`).
- **Shared frontend conformance (`tools/export-shared-frontend.mjs`, `web/morphogenesis/shared_release_conformance.test.mjs`, `web/morphogenesis/local_http_adapter_transport.test.mjs`):** Confirms exact 17-file `SHARED_FRONTEND_ALLOWLIST` compliance across `preview_adapter.js` updates with zero forbidden APIs, URLs, `/api/` routes, em-dashes, or confidential identifiers.

## Visible-Control Lantern Audio Replay & Exact-Candidate Spatial Qualification (#3, #7)

- **Portable suite, hash-mismatch, reuse & public-report guardrails (`tests/engineering/spatial-qualification.test.mjs`):** Verifies portable spatial test enumeration fails closed on an empty directory or omitted required test module; verifies `verifyCandidateAssets` rejects tampered bytes against committed `HEAD`; verifies `verifyNotReusedResult` rejects reports from another revision, manifest digest, or file hash; and verifies `validatePublicSyntheticReport` rejects host filesystem paths, bearer/GitHub tokens, `synthetic_only !== true`, and invalid `run_class` values.
- **Live headless Chrome CDP replay (`tests/engineering/spatial-qualification.mjs`):** Exercises all 48 spatial test modules (`291/291` passing serially with `--test-concurrency=1`), verifies `24` candidate frontend assets by SHA-256 before serving, replays the complete Lantern Audio investigation through visible workspace controls in both `keyboard` (`1440x900`, seed `1`) and `touch` (`1024x768`, seed `2`) modes with recorded focus/pane/viewport snapshots, proves `decoy`, `stale`, and `changed-line` faults each fail the replay, proves missing-auth (`401`), stale-diff, and wrong-repo `WorkspaceStore` negative controls, and executes the live compiled Go candidate workstation journey (`--with-workstation`: `:` palette, real `@xterm/xterm` PTY, `Cmd+Shift+B` isolated browser, explicit PTY teardown to `0` active sessions, real process stop/restart continuity readback with secret stripping, stale-token `401`, and `-read-only` `403`, with `0` page errors).

## Wave 1 Verification Matrix (#112, #20, #2, #8, #9)

- **Homebrew packaging parity (#112):** `internal/bundle/release_parity_test.go` (`TestReleaseScriptHomebrewParityContract112`, `TestReleaseArchiveHomebrewParityAndRollback112`) verifies `scripts/build-release.sh`, `desktop/macos/build-app.sh`, pure-Go tar/gzip inspection, `release-manifest.json` (`darkmatter.release.v1`), atomic Homebrew keg upgrade/rollback, and negative controls (missing `Darkmatter.app`, missing `LICENSE`, stray unqualified browser binary, mismatched SHA-256).
- **Local CLI query (#20):** `cmd/darkmatter/query_test.go` (`TestCLIQueryFixtureAndDisposableEvidenceStatesParity20`, `TestCLIQuerySignedInZeroNetworkAndUnauthenticatedIsolation20`) verifies fixture and disposable checkouts across missing/incomplete/complete evidence, field parity with `FixtureProvider`/`BuildCodebaseMesh`/`sqliteadapter`, byte-identical determinism, zero checkout mutation, zero network requests after GitHub sign-in via transport trap, and fail-closed exit `5` with zero project leakage on unauthenticated sessions.
- **Lantern Audio reproducibility (#2):** `tests/engineering/estate.test.mjs` and `node tests/engineering/replay-lantern.mjs` verify seeds `1` and `2`, reordered inputs, unrelated commits, 48 kHz impulse intervals (`288,000 / 18,000 / 288,000` book; `18,000` interview at C), evidence classification (`measured_playback`, `static_imports`, `deployment_references`), checked-in `lantern-audio-expected.json` parity, and wrong-pause-rule rejection.
- **Patch identity & 200-row diff pagination (#8, #9):** `internal/manifold/workspace_inspect_test.go` (`TestDiffIdentityAbbreviationMergeAndRoot8`, `TestDiffPagination200BoundarySplitHunkRenameNoNewlineAndLongLines9`), `internal/server/workspace_handlers_test.go` (`TestCodebaseDiffAmbiguousAndPagedContinuationHTTP8And9`), and `web/morphogenesis/investigation.test.mjs` verify ambiguous abbreviation HTTP `409` rejection, identical commit+label swapped `repo_id` rejection, merge second-parent comparisons, root comparisons, access-revocation cache invalidation, rows 199/200/201 forward/backward coordinate parity with Git across split hunks/long lines/blank lines/missing final newline/renames, missing continuation & swapped side rejection, bounded 8-page cache, `AbortSignal` cancellation, and zero patch calls when source is disabled.

## Hallmark x Impeccable x Taste-Skill Craft Qualification

- **Automated CSS & WCAG AA regression suite (`web/darkmatter-ui.test.mjs`, `web/morphogenesis/workspace_webgl_fallback.test.mjs`, `web/morphogenesis/shared_release_conformance.test.mjs`):** Verifies `font-synthesis: none`, `text-wrap: balance`, `text-wrap: pretty`, universal `tabular-nums` + `"tnum" 1`, cosmic slate-blue obsidian (`#070b13` / `#0d1526` / `#131e34`) and archival paper (`#f8f6f0` / `#fcfbf7`) palettes, Electric Observatory Blue (`.brand-glyph`, `#38bdf8` / `#60a5fa` dark, `#0284c7` / `#0369a1` light), `1px` specular bevels, pure-CSS 0Hz scroll-shadows, Emil Kowalski `:active { transform: scale(0.97); }` and `cubic-bezier(0.23, 1, 0.32, 1)` motion curves, suppression of decorative `.dm-cockpit-panel-num` numbering, programmatic WCAG AA (`>= 4.5:1`) luminance contrast across dark and light ink/status pairs, CSS brace balance, zero `U+2014` em-dashes, and the exact 17-file `SHARED_FRONTEND_ALLOWLIST` (429/429 JS tests passing).
- **Live headless Chrome visual & computed-style audit:** Verified against a real local Darkmatter loopback server (`-repo` local checkout) across Spatial Workspace (`/morphogenesis/`, dark & light themes, Settings modal) and Classic UI (`/`) with `0` console errors, `0` page errors, `0` low-contrast controls (`22-28` visible controls audited per view), and confirmed computed `font-synthesis: none`, `font-variant-numeric: tabular-nums`, Electric Observatory Blue `.brand-glyph` border (`rgb(56, 189, 248)` dark / `rgb(2, 132, 199)` light), and specular `inset 0 1px 0` catchlights.

## Experiential Motion & Copy-Bar Qualification

- **Unit & DOM regression suite (`web/darkmatter-ui.test.mjs`):** Verifies damped spring convergence across all 5 `SPRING_PRESETS`, deterministic rAF queue termination to strictly 0Hz idle (`isRunning() === false`, zero pending callbacks), instant synchronous settle with zero rAF allocations under `prefers-reduced-motion: reduce`, gliding pill geometry across DOM re-renders, delegated affective surface hover/leave 0Hz settle, spring reveal class cleanup, bounded kinetic pulse termination, syntax tokenization across all 5 copy-bar kinds, primary clipboard copy, `execCommand('copy')` fallback + `<textarea>` cleanup, `Copied -> Copy` reset, transient `canCopy()` blocking, and Classic UI local-setup copy-bar rendering.
- **Shared-frontend conformance & live browser audit (`web/morphogenesis/shared_release_conformance.test.mjs`, headless Chrome):** Confirms the exact 17-file `SHARED_FRONTEND_ALLOWLIST`, zero `U+2014` em-dashes, CSS brace balance, and live headless-Chrome rendering on a local checkout across dark obsidian and light themes with zero console/page errors, verified gliding pill transitions across representations, and sub-pixel copy-button width stability.

## Proof Surfaces

Use the repository build, full Go suite and JavaScript checks declared in the Decapod project configuration. Run the shared browser regressions under `web/morphogenesis` when renderer behavior changes. Check actual desktop and mobile presentation separately. Synthetic data exercises the interface without proving hosted access.

## Fleet activity qualification

In `internal/snapshot/fleet_activity_test.go`, TestFleetActivityDay pages a frozen day of synthetic commit records through BuildLiveActivity. Keep execution, retry, revert, merge, coordination, passive and verification counts separate. Credit only a final revision with applicable proof. The fixture supplies the objective mapping, so the result cannot demonstrate automatic attribution in arbitrary repositories. TestObjectiveAcceptanceCost compares split and single changes with the same final proof, separating active minutes from queue intervals. Its review requirement is a fixture input. Neither test measures human performance or grants merge authority.

## Regression Guardrails

TestHistoricalPinCannotFallThroughToCurrentHead warms the current cache, then tries missing objects, a noncommit tree, a hex tag and an invalid cursor. TestHistoricalComponentMembershipSurvivesDeletion separates neighboring modules from deleted groups. The All Workspaces renderer test checks both single and split panes and changed observation scope.

`TestDiffPaging` covers bounded comparisons. The dependency coverage tests in `internal/manifold/export_test.go` bind projections to a committed tree, exercise trimming and reject complete coverage without examined code. The mounted tests in `workspace_webgl_fallback.test.mjs` check both ordinary and temporary perspectives.

`web/morphogenesis/workspace_outcome_review.test.mjs` exercises all 28 unordered evidence-state pairs, 3-row permutations, identical repeats, explicit authorized version order, cross-scope isolation, valid siblings, and distinct passed/failed/stale/missing controls (#15). `web/morphogenesis/workspace_knowledge.test.mjs` verifies lesson relevance vs support separation (#15) and full rule-change reassessment including proposal-only, affected vs unaffected rules, fresh check preservation, incomplete dependencies, restricted redaction, unrelated changes, and rollback (#16). `web/morphogenesis/investigation.test.mjs` and `TestActionWitnessVsRequestDedupeSeparation` in `internal/scene/scene_test.go` verify `action_witness` vs `request_dedupe` separation, strict hunk target resolution, order-independent repeated event IDs, and B -> C -> B return with delayed-reply cancellation (#14).

## Promotion Gates

`TestScaleBaselineAndEmpiricalBudgets` measures latency, allocations, retained heap and goroutines. Preserve all ceilings when investigating machine contention. Run full Decapod validation against the committed candidate and accepted main. Verify installation and runtime digests independently before promoting a binary.

## Evidence Artifacts

Keep the approved plan, claims and spec reviews in the current governance record. Record the source revision, target and validation result. Publish the release manifest and checksums with the archive. Retain diagnostic logs outside Git.

<!-- decapod:codebase-contract:start -->

## Codebase Contract Snapshot

- CI workflows (3): `.github/workflows/cascade-upgrade.yml`, `.github/workflows/decapod-validate.yml`, `.github/workflows/emit-release-cascade.yml`
- Integration test targets (0): none detected
<!-- decapod:codebase-contract:end -->

<!-- decapod:codebase-attestation:start -->

## Codebase Attestation

- Repository signal fingerprint: `cf84e4750d17c786477119b0afdc356f54ca512a4f291cacef6a7db95e646cee`
- Significant implementation surfaces: `.github/` (3 files), `README.md/` (1 files), `cmd/` (5 files), `desktop/` (1 files), `go.mod/` (1 files), `go.sum/` (1 files), `internal/` (304 files), `scripts/` (3 files), `tests/` (2 files), `web/` (92 files)
- Refreshed from the current codebase by `decapod rpc --op specs.refresh`
<!-- decapod:codebase-attestation:end -->
