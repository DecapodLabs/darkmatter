# Architecture

## Wave 1 CLI Query, Patch Identity, Diff Pagination, Lantern Replay & Release Parity (#112, #20, #2, #8, #9)

- **Read-only local CLI query (`cmd/darkmatter/main.go`, `cmd/darkmatter/query.go`, `cmd/darkmatter/query_test.go`):** Dispatches `darkmatter query` strictly read-only without launching a server or HTTP client, composing `manifold.BuildCodebaseMesh`, `sqliteadapter.New(repoRoot).ReadSnapshot` (read-only SQLite without creating `.decapod/`), `server.FixtureProvider`, and offline `cloudaccount.Manager.Status` (`DisableBackgroundSync: true`) so signed-in local queries make zero network requests and unauthenticated `--require-session` runs fail closed before inspecting repository files.
- **Strict patch identity & 200-row diff pagination (`internal/manifold/history_anchor.go`, `internal/manifold/workspace_inspect.go`, `web/morphogenesis/workspace_substrate.js`, `web/morphogenesis/workspace_planar.js`):** `resolveHistoryPin` wraps `ErrWorkspaceAmbiguousRevision` on multi-object prefix matches; `ReadWorkspaceDiffPageWithParent` resolves both commit and parent abbreviations unambiguously, tracks `Hunk`, `NextOffset`, `OldLine`, `NewLine`, `OldPath`, `NewPath`, and `rename from`/`rename to` headers across the 200-row boundary; `parseComparison` and `WorkspaceStore.fetchDiff` validate host, `repo_id`, account scope, full commit/tree/parent/root identity, continuation coordinates, and non-swapped sides before caching or rendering; and `renderDiffContent` surfaces repository-qualified identity, copyable citations, rename headers, changed-file focus pills, and explicit partial/unavailable states.
- **Deterministic Lantern Audio replay (`tests/engineering/estate.mjs`, `tests/engineering/replay-lantern.mjs`, `tests/engineering/lantern-audio-expected.json`):** Encodes explicit `evidence_classification` (`measured_playback`, `static_imports`, `deployment_references`) under `fixture: true` and provides a zero-network single-command replay verifier against the independently derived expected manifest.
- **Release archive Homebrew parity (`scripts/build-release.sh`, `internal/bundle/release_parity_test.go`):** Adds standalone `--verify-archive <tarball> [--manifest <path>]` checking `tar -tzf` for `darkmatter`, `Darkmatter.app/`, `Darkmatter.app/Contents/{Info.plist,MacOS/DarkmatterDesktop}`, `THIRD_PARTY_NOTICES.md`, `LICENSE`, manifest SHA-256 parity, pinned component fields, and absence of unqualified external browser/terminal binaries, backed by hermetic pure-Go tar/gzip and atomic keg upgrade/rollback tests.

## Source Read Diagnostics, Bounded Retry & Stale-Response Architecture (#135)

- **Server-side redacted diagnostics & semantic HTTP 422 (`internal/server/source_diagnostics.go`, `internal/server/workspace_handlers.go`, `internal/server/codebase_handlers.go`, `internal/server/sdlc_handlers.go`, `internal/server/server.go`, `internal/manifold/workspace_inspect.go`, `internal/manifold/git_browser.go`):** Attaches `X-Darkmatter-Correlation-Id` across `/api/codebase/v1/{source,diff,symbols,git/refs,git/commits,git/commit,git/tree,tracked-context,component-detail}` and `/api/sdlc/v1/observation`. `writeSourceReadError` and `workspaceInspectErrorDiagnostic` map `context.DeadlineExceeded` to `504` (`unavailable`, `retryable: true`), `manifold.ErrWorkspaceUnprocessable` (file/blob path passed to `/git/tree`) to `422` (`invalid_input`, `retryable: false`), `ErrWorkspaceNotFound` to `404` (`not_found`, `retryable: false`), and hosted remote-view `401`/`403` denials to `inaccessible` with `existence_redacted: true` and omitted repo/ref/resource fields. `internal/sdlc/connectors/registry.go` (`ClassifyUpstreamError`) keeps `404`, `422`, `400`, and `context.DeadlineExceeded` distinct from `AuthStatusUnconfigured`.
- **Single-source frontend adapter, scope tokens & planar stale preservation (`web/morphogenesis/local_http_adapter.js`, `web/morphogenesis/workspace_substrate.js`, `web/morphogenesis/workspace_planar.js`, `web/darkmatter-ui.js`):** `local_http_adapter.js` parses structured error payloads, `X-Darkmatter-Correlation-Id`, and `Retry-After` inside `getJSON` without duplicating provider clients. `WorkspaceStore` reuses `classifySourceReadError`, `executeBoundedSourceRead`, `captureSourceScopeToken`, and `isSourceScopeCurrent` across `fetchSource`, `fetchDiff`, `fetchGitTree`, `fetchGitCommit`, `fetchGitCommits`, `fetchGitRefs`, and `fetchRepoHead` so late responses after account, repo, or revision switches return `{ superseded: true }` and never overwrite active state or caches. `workspace_planar.js` (`loadFileIntoReader`, `markRenderedSourceStale`, `renderReaderError`) retains already-rendered source with `data-source-stale="true"` and `.source-stale-banner` on recoverable refresh failures while surfacing pinned context and actionable recovery controls on fresh errors.

## Repository Golden-Key Lifecycle Engine & Zero-Secret Enforcement

- **Control-plane lifecycle state machine (`internal/controlplane/golden_key.go`, `internal/controlplane/controlplane.go`):** Extends `Store` with mutex-serialized `goldenKeys` (`GoldenKeyStatus`) and `goldenKeyIdempotency` maps scoped by `(org_id, repository_key)`. `executeGoldenKeyMutation` validates `repository_key`, `idempotency_key`, explicit non-negative integer `expected_epoch`, allowlisted `sig_alg` (`ed25519`, `ecdsa_p256_sha256`, `ed25519+ml-dsa-65`, rank-ordered to refuse downgrades), and non-empty revocation reasons; commits state transitions, immutable `epoch_history[]` updates, hash-chained `AuditReceipt` appends (`appendReceiptLocked`), and idempotency records atomically so concurrent CAS races serialize deterministically. Ephemeral private key scalars used to derive public bytes are cleared immediately and never stored or emitted. `ExecuteMutation` enforces `RoleOrgAdmin`, `AAL2`, and air-gap fail-closed rejection (`403 unsupported_in_air_gap`) before dispatching remote mutations.
- **HTTP boundary & ZeroSecretGate (`internal/server/controlplane_handlers.go`, `internal/server/zero_secret_gate.go`):** `resolveControlPlaneCaller` accepts an optional validated `repository_key` query parameter (allowlist-checked under `RemoteViewReadOnly`) while keeping `GET` non-secret readback available to Org Admin, Contributor, and Observer roles. `ZeroSecretGate` (`forbiddenSecretJSONKeys`, `zeroSecretPatterns`) and `controlplane` (`forbiddenSecretFieldNames`, `plaintextSecretPatterns`) reject `private_key`, `kms_key_ref`, `kms_arn`, `signing_secret`, KMS ARN strings, and PEM private key blocks on both incoming requests (`400 PLAINTEXT_SECRET_FORBIDDEN`) and outgoing responses (`500 secret_guard_blocked`).
- **Embedded shared-frontend golden-key panel (`web/morphogenesis/workspace_shell.js`, `web/morphogenesis/workspace_substrate.js`, `web/morphogenesis/preview_adapter.js`, `web/morphogenesis/local_http_adapter.js`, `web/morphogenesis/workspace.css`):** Renders the golden-key panel directly inside `renderControlPlaneDrawer()` when `activeDom.domain_id === 'cloud_kms_pq'`, preserving the 17-file `SHARED_FRONTEND_ALLOWLIST`, `StrictCSP`, zero-`innerHTML`, zero-em-dash, and zero-new-navigation-tab invariants. `WorkspaceStore` adds `kms_key_ref`, `kms_arn`, and `signing_secret` to `FORBIDDEN_BROWSER_SECRET_KEYS`, and `preview_adapter.js` mirrors stateful golden-key transitions for offline/preview verification.

## Canonical Brand Banner Pipeline & Unified Verification Evidence Projection (#134)

- **Deterministic brand banner compositing (`scripts/render-brand-banner.py`, `docs/images/brand/{logo-b,darkmatter-mark}.png`, `docs/images/darkmatter.png`):** Verifies exact SHA-256 digests of the canonical Decapod Labs wordmark (`59ffd1daee89d8270555c06643f3856a895a184ef1f11f14cc3adce95464e640`) and Darkmatter mark (`27f9e43880caf9e19b7cadd11bef0643f2b80272a964ca2cc43ef6ebfce779e5`) fail-closed before rendering the 1280x640 Obsidian `#090D16` / Electric Observatory Blue `#38BDF8` hero banner. Classic UI topbar (`web/darkmatter-ui.js`, `web/darkmatter-ui.css`) aligns `.dm-brand-mark` with the rotated Electric Blue diamond `.brand-glyph` used in `web/morphogenesis/workspace_shell.js` (`#btn-brand`).
- **Fail-closed verification evidence projection across UI and Go snapshot layers (`web/darkmatter-ui.js`, `web/morphogenesis/workspace_substrate.js`, `web/morphogenesis/workspace_shell.js`, `internal/snapshot/snapshot.go`, `internal/snapshot/constellation.go`):**
  - `projectVerificationEvidenceRecord` and `projectVerificationEvidenceBatch` (`VERIFICATION_EVIDENCE_PROJECTION_SCHEMA = 'darkmatter.verification_evidence_projection.v1'`) enforce deterministic fail-closed precedence (`failed` [including `revoked`] -> `stale` [commit/HEAD mismatch `#10`, historical/frozen, policy/lease/tree drift] -> `not_executed` -> `unsupported` -> `incomplete` [`coverage_percent: null`] -> `missing` [unbound/non-proof] -> `conditional` -> `bounded_observed` -> `known_good` [canonical-bound exact revision match only]).
  - `describeRecordedEvidence`, `evidenceRecordButton`, `renderEvidenceReadback`, `isProofApplicableAndCurrent`, `constellationApplicabilityTone`, `renderConstellationSVG`, `renderValidationConstellation`, and `renderProofBindingReadback` route through this single projection so cards, inspector drawers, constellation badges, and Work view outcomes stay consistent and preserve `coverage_scope`, `conditions`/`assumptions`, and `limitations`/`uncertainty`.
  - `evaluateVerificationApplicability` and `projectFormalPropertyRecords` in `web/morphogenesis/workspace_substrate.js` keep `bounded_exploration` / `bounded_observed`, `conditional`, `incomplete`, `not_executed`, `unsupported`, `missing`, `stale`, and `revoked` strictly separate from universal `verified: true`, while `workspace_shell.js` falls back absent validation channel status to `'unavailable'` instead of `'observed'`.
  - `internal/snapshot/snapshot.go` (`Proof.IsCurrentVerified`, `NormalizeProofRecord`) and `internal/snapshot/constellation.go` fail closed on `Revoked`, `bounded_observed`, `conditional`, and `not_executed` receipts without altering the 17-file `SHARED_FRONTEND_ALLOWLIST` or read-only authority boundaries.

## AI-Native Workstation Runtime, Composable Shell, Isolated Browser & Continuity (#115-#129, #112)

- **Repo-scoped PTY & zero-dependency WebSocket transport (`internal/terminal/session.go`, `internal/terminal/ws.go`, `internal/terminal/escape_filter.go`, `internal/terminal/terminal_test.go`):** Pure-Go supervisor using existing `github.com/creack/pty` and `syscall.SysProcAttr{Setsid: true, Setctty: true}` to run persistent shells scoped to canonical symlink-resolved repository worktrees, with bounded 256 KiB ring-buffer scrollback, non-blocking backpressure subscriber channels, PGID orphan reaping, `EscapeSanitizer` (blocking OSC 52, unsafe OSC 8, OSC 7/1337, and oversized malformed escapes), and zero-dependency RFC 6455 WebSocket framing.
- **Workstation continuity, workload lifecycle, bounded cache, runtime adapters & friction (`internal/workstation/journal.go`, `workload.go`, `cache.go`, `runtime_adapters.go`, `friction.go`, `workstation_test.go`):** Atomic `0600` temp+sync+rename continuity journal scoped by SHA-256 of `(local_user_id, account_id, canonical_repo_root)` with OS `kern.boottime` boot-ID reconciliation; declarative desired-vs-observed `WorkloadReconciler` with monotonic sequence guards, deadline cancellation, authority revocation halting, and explicit refusal to auto-retry ambiguous external effects; principal-scoped `BoundedCache` + `EphemeralEventBus` (documenting Valkey disqualification in `docs/state-cache-qualification.md`); fail-closed `InventoryRuntimeAdapters` + `EvaluateAdapterAdmission` (`docs/runtime-adapters-qualification.md`); and consent-gated secret-redacting `FrictionLog`.
- **Authenticated loopback workstation HTTP/WS boundary (`internal/server/workstation_handlers.go`, `internal/server/workstation_security_test.go`, `internal/server/server.go`, `cmd/darkmatter/main.go`):** Guards `/api/v1/workstation/*` and `/api/v1/terminal/sessions/*` with per-process cryptographic `X-Darkmatter-Workstation-Token`, single-use 30-second WebSocket tickets, `loopback.RequestRejection`, explicit cross-origin WebSocket denial, and fail-closed read-only/fixture/snapshot/remote-view disabling.
- **Native isolated browser host (`desktop/macos/DarkmatterApp.swift`, `desktop/macos/test-security.sh`, `desktop/macos/build-app.sh`, `scripts/build-release.sh`):** Adds `IsolatedBrowserPolicy` and `IsolatedBrowserManager` hosting external pages in separate `.nonPersistent()` `WKWebView` tabs with zero Darkmatter script bridges, `Ctrl+Shift+Esc` host focus escape, and Homebrew parity packaging (`Darkmatter.app`, `LICENSE`, `THIRD_PARTY_NOTICES.md`, `release-manifest.json`).
- **Composable frontend shell, modal commands, vendored xterm.js & 0 Hz idle WebGL2 (`web/morphogenesis/workstation_shell.js`, `workstation_commands.js`, `workstation_perf.js`, `terminal_surface.js`, `browser_surface.js`, `workspace_shell.js`, `workspace_mesh3d.js`, `workspace.css`, `web/vendor/xterm/*`, `web/embed.go`):** Adds modular zero-`innerHTML`, zero-`localStorage`, zero-em-dash workstation modules, vendored MIT `@xterm/xterm@6.0.0` + `@xterm/addon-fit@0.11.0`, visibility-aware idle-settling WebGL2 RAF scheduling (dropping idle RAF from 58.5 Hz to 0.0 Hz), and repeatable `internal/eval/workstation_baseline.go` + `scripts/workstation-baseline.mjs` + `scripts/workstation-e2e-qualify.mjs` qualification harnesses.

## Hallmark x Impeccable x Taste-Skill Visual Surface & Tactile Motion Architecture

- **Layered tinted surface & brand-accent token architecture (`web/morphogenesis/workspace.css`, `web/darkmatter-ui.css`, `web/morphogenesis/superstructure.css`, `web/standalone.css`):** Preserves the exact 17-file `SHARED_FRONTEND_ALLOWLIST`, `StrictCSP` (`style-src 'self'`), and embedded `#070709` void / `#e0442b` `#f05b37` Precision Vermilion datum tokens while layering dark cosmic slate-blue obsidian elevation (`--bg: #070b13`, `--surface-solid: #0d1526`, `--surface-elevated: rgba(19, 30, 52, 0.94)`) and warm archival light paper (`--bg: #f8f6f0`, `--surface-solid: #fcfbf7`). Harmonizes `.brand-glyph`, `.dm-brand-mark`, `.dl-glide-indicator`, `[data-dl-affective-active="true"]`, `.dm-mf-pulse-ring`, and `:focus-visible` optical rings onto Electric Observatory Blue (`--brand-blue: #38bdf8` / `#60a5fa` dark; `#0284c7` / `#0369a1` light) and resolves previously undefined CSS custom property aliases (`--border-subtle`, `--text-primary`, `--surface-1`, `--dm-muted`) across both dark and light themes.
- **Zero-JS 0Hz scroll-shadows & GPU-only Emil Kowalski overlay choreography:** Implements pure-CSS scroll-shadow fades (`background-attachment: local, local, scroll, scroll`) on `.dm-settings-body` and `.dm-drawer-body` plus soft mask fades on `.tree-scroll`, `1px` specular top-edge glass bevels (`--specular-top` / `--dm-specular-top`) across floating pills, popovers, drawers, custody cards, and modals, tactile `:active { transform: scale(0.97); }` press response on primary buttons and pills, and finite origin-aware `scale(0.96) -> scale(1)` + `opacity` entrance transitions (`cubic-bezier(0.23, 1, 0.32, 1)`, 160-185ms) that settle to strictly 0Hz idle and collapse cleanly under `prefers-reduced-motion: reduce` and `[data-reduced-motion="true"]`.

## Experiential Motion Core & Unified Machined Copy-Bar Architecture

- **Shared zero-dependency spring & copy-bar core (`web/morphogenesis/workspace_substrate.js`):** Houses `EXPERIENTIAL_MOTION_SCHEMA` (`darkmatter.experiential_motion.v1`), `SPRING_PRESETS` (`tactile`, `drawer`, `ambient`, `kinetic`, `snappy`), sub-stepped semi-implicit Euler `stepSpring`, `createSpringValue`, `createSpringGroup`, `createGlidingPillController`, `installAffectiveSurfaceDelegation`, `triggerSpringReveal`, `createKineticPulseController`, `tokenizeCopySnippet`, `copyTextWithFallback`, and `createMachinedCopyBar` inside the existing 17-file `SHARED_FRONTEND_ALLOWLIST` without adding external npm packages, CDN URLs, or new bundle files. Imported by `workspace_shell.js`, `workspace_planar.js`, `workspace_mesh3d.js`, `superstructure_controller.js`, `web/darkmatter-ui.js`, and `web/amnion-ui.js` (preloaded in `web/index.html` and `web/morphogenesis/index.html`).
- **0Hz idle & `prefers-reduced-motion` runtime discipline:** Every spring value, multi-channel spring group, gliding tab pill, delegated affective surface hover loop, drawer spring reveal, and bounded causal provenance pulse controller tracks its own `rafId`, cancels `requestAnimationFrame` immediately upon settling within epsilon (`isRunning() === false`), cleans up transient classes/variables on settle and unmount (`destroy()`), and snaps synchronously with zero rAF allocations when `prefers-reduced-motion: reduce` is active.
- **Multi-surface integration (`web/morphogenesis/workspace_shell.js`, `web/morphogenesis/workspace_planar.js`, `web/morphogenesis/workspace_mesh3d.js`, `web/morphogenesis/workspace.css`, `web/darkmatter-ui.js`, `web/darkmatter-ui.css`, `web/amnion-ui.js`):** Wires gliding spring pill indicators into `#repr-segment`, `.dm-settings-nav-list`, `.wave3b-tabbar`, `.dm-ch-session-tabs`, `.dm-lens-tabs`, `.dm-pro-mode-bar`, and `.dm-pro-tabs`; installs delegated affective specular rim tracking across cards, drawers, modals, and copy bars; triggers bounded kinetic causal provenance waves and commit-proof rings on selection in Matrix, Spacetime, Metrics, 3D Mesh HUD, and Classic Manifold SVG; and standardizes copy surfaces on `.dl-copybar` with CSS custom properties set solely through `CSSStyleDeclaration` (`StrictCSP`-compliant `style-src 'self'`).

## Cross-Harness Execution Inspection (#130) & Architectural Surface System

- **Authorized read-only server projection (`internal/server/cross_harness_handlers.go`, `internal/server/server.go`, `internal/server/remote_view.go`, `internal/server/zero_secret_gate.go`):** `serveCrossHarnessSessions` serves `GET/HEAD /api/v1/sessions/cross-harness` behind `ZeroSecretGate.ServeGated` (`isZeroSecretGatedPath`) and `RemoteViewAuthorizer` (`isSingleRepoObservationRoute`), reconciling optional `CrossHarnessObservationSource`, read-only local SQLite `amnion_sessions` (`mode=ro`, omitting raw prompts), opt-in Pincher host observation JSON, and canonical Decapod `snapshot.Snapshot` proofs/tasks. `projectCrossHarnessSession` deduplicates duplicate `span_id` entries, resolves parent depths iteratively with O(N) cycle breaking (`cycle_broken: true`), surfaces lost/orphaned parents and late out-of-order arrivals, computes leaf-only usage summaries so unknown metrics remain `null` (`status: "unknown"`) rather than `0`, distinguishes `included_subscription`, `local_compute` (`cost_class: "local"`), `metered_api`, `list_equivalent_estimate`, and `unknown` cost bases, builds the four-column `CrossHarnessOutcomeProjection` (`requested_accepted_observed_work`, `actual_resource_consumption` with compact `attempts[]`, `aggregate`, and denominator-guarded `cost_per_outcome`, `independently_qualified_completion` with `unrun_checks`, `unresolved_predicates`, `unrelated_receipts`, and `late_corrections`, and `published_outcome`), and separates `source_gaps` from `verification.authority_evidence_gaps`. `internal/eval/scale_budget.go` (`RunCrossHarness25kSliceBudget`) enforces bounded p95 latency, payload size, and zero goroutine leaks over a synthetic 25,000-event active slice.
- **Work/Trajectory dual view & morphogenesis reconciliation (`web/darkmatter-ui.js`, `web/morphogenesis/workspace_substrate.js`, `web/morphogenesis/workspace_shell.js`, `web/morphogenesis/workspace_amnion.js`, `web/morphogenesis/local_http_adapter.js`, `web/standalone.js`):** Exports `CROSS_HARNESS_INSPECTION_SCHEMA`, `buildCrossHarnessCausalTree`, `projectCrossHarnessExecution`, `buildRedactedStableRef`, and `buildSynthetic25kCrossHarnessFixture`. Integrates directly inside `renderWorkLens` (`Board | List | Execution` -> `renderCrossHarnessWorkExecution`) with four distinct outcome/resource/proof columns (`data-ch-outcome-columns="true"`) and `computeVirtualWindow` bounding 25,000-event active slices to `<= 60` DOM rows, plus `renderCrossHarnessExecutionPanel` and read-only `executeAmnionDirective` (`cross_harness_inspection`) in the morphogenesis shell.
- **Obsidian-vermilion art convergence (`web/embed.go`, `web/assets/obsidian-fluted-plate.jpg`, `web/darkmatter-ui.css`, `web/morphogenesis/workspace.css`, `web/morphogenesis/superstructure.css`, `web/standalone.css`):** Embeds the optimized 53 KB `web/assets/obsidian-fluted-plate.jpg` asset served at `/assets/obsidian-fluted-plate.jpg` under `StrictCSP` (`img-src 'self' data:`) for ultra-low-opacity ambient framing on empty/fallback chrome only, and converges dark-theme tokens onto `#070709` obsidian surfaces, `1px` `rgba(255, 255, 255, 0.08)` borders, restrained `#e0442b` / `#f05b37` Precision Vermilion datum accents, and Geist/Geist Mono tabular telemetry typography without reducing estate-scale graph density or modifying `#88-#93` AA contrast invariants.
- **Deterministic release-bound CI validation (`.github/workflows/decapod-validate.yml`, `.decapod/config.toml`):** Pins GitHub Actions `Decapod Validate` to the exact `decapod-release` declared in `AGENTS.md`, fetching and verifying the SHA-256 checksum of `decapod-x86_64-unknown-linux-gnu.tar.xz` from `DecapodLabs/decapod` Releases and asserting `decapod system version` parity before `decapod validate --refresh-specs` and drift verification, with reconciled `reviewed_sources_digest` and unchanged `source_coverage` (`build`, `go-test`, `ui-test`).

## Work Progress & Intervention Inspection (#113) and Live Server Grant Enforcement (#80)

- **Work view inspection projection (`web/darkmatter-ui.js`, `web/darkmatter-ui.css`):** `projectWorkInspection` (`WORK_INSPECTION_SCHEMA = 'darkmatter.work_inspection.v1'`) projects existing typed `snapshot` (`source`, `tasks`, `workspaces`, `agents`, `proofs`, `events`, `summary`, `cockpit_overview`, `event_coverage`) and `activityEvents` into read-only, observation-only workstream diagnostics (`read_only: true`, `observation_only: true`, `grants_authority: false`, `delegation_enabled: false`). `renderWorkLens` renders `renderWorkInspectionStrip` above the existing Board/List views and attaches task-level outcome/intervention badges (`Publication Pending`, `Repeated Failure (Unchanged Inputs)`, `Waiting (...)`, `Resumed After Crash`, `Avoidable Repair: N`, `Required Authority: N`) while preserving search, verification filters, current selection, local-free access, and zero-`innerHTML` XSS safety.
- **Server/kernel grant & scope enforcement (`internal/server/server.go`, `internal/server/remote_view.go`, `internal/server/ownership_delegation_80_test.go`):** `/api/manifold/source-revision` and `/api/v1/manifold/source-revision` now route through the principal-scoped `activeProvider` rather than unscoped `opts.Provider`, and `isSingleRepoObservationRoute` covers single-repo search, graph, export, and history observation routes so omitting `?repo=` cannot escape an authenticated principal's authorized scope. `TestAuthorizedOwnershipContextAndSpatialDelegationQualification` exercises live multi-repo Git repositories, cross-repo constellation manifests, differing principals, expired tokens, live token and principal revocation, server-side rejection of POST delegation/mutation routes, and zero leakage across search, graph, export, and history endpoints.

## Authorized Knowledge Inspection (#96), Fleet Activity (#81) & Ask Amnion Shipped Briefing (#97)

- **Decision knowledge inspection (`web/morphogenesis/workspace_substrate.js`, `web/morphogenesis/workspace_shell.js`, `web/morphogenesis/workspace.css`)**: `projectDecisionKnowledgeInspection` (`darkmatter.knowledge_inspection.v1`), `projectKnowledgePatterns`, `isKnowledgeRecordAuthorized`, and `buildAuthorizedKnowledgeSearchHints` filter every record fail-closed against local or hosted scope before computing source revisions, dependencies, alternatives, conflicts, subsequent corrections, affected work, topology edges, search hints, and five support-gated pattern buckets. `renderKnowledgeInspectionSection` mounts collapsed-by-default `<details>` panels with bounded row windows (`KNOWLEDGE_INSPECTION_INTERACTION_LIMITS`), keyboard navigation, and reduced-motion CSS support.
- **Fleet activity projection (`web/morphogenesis/workspace_substrate.js`)**: `projectFleetActivityInspection` (`darkmatter.fleet_activity_inspection.v1`), `classifyFleetActivityCategory`, `drillDownFleetOutcome`, and `buildSyntheticHighVolumeFleetFixture` filter all events, commits, and outcomes fail-closed through `isFleetRecordAuthorized` before computing attributable category counts, non-blended observed vs estimated durations, telemetry quality (`observed | estimated | missing | cached`), harness/session/worktree/revision breakdowns, and deduplicated outcomes (`verified`, `unresolved`, `reverted`, `unknown`) alongside raw activity counters.
- **Amnion shipped briefing & focus-return (`web/morphogenesis/workspace_substrate.js`, `web/morphogenesis/workspace_amnion.js`, `web/morphogenesis/workspace_shell.js`)**: `projectAmnionShippedBriefing` (`darkmatter.amnion_shipped_inspection.v1`) groups authorized outcomes by `(outcome_id, exact revision_sha)`, enforces deployment-evidence-only `deployed` classification, links `#96` controlling decisions (`projectDecisionKnowledgeInspection`) and `#81` fleet activity summaries, wraps historical instructions as inert data (`wrapHistoricalInstructionAsData`), and separates `human_decisions` from `agent_recoverable_failures`. `executeAmnionDirective` and `createAmnionFocusReturnController` support Mesh and text inquiries plus context-preserving focus/return via text commands (`focus <id>`, `return`) and keyboard navigation (`ArrowUp`/`ArrowDown`/`Enter`/`Escape`) in `renderFleetActivityInspectionPanel` and `renderAmnionShippedBriefingPanel`.

## Offline Trajectory Decision Replay & Evidence-Change Review (#47)

- **Substrate state & evaluation (`web/morphogenesis/workspace_substrate.js`)**: `createSyntheticEvidenceChangeFixture`, `evaluateDecisionEvidenceReview`, and `createTrajectoryReplayController` implement a 100% offline, strictly read-only replay controller (`TRAJECTORY_REPLAY_SCHEMA = 'darkmatter.trajectory_replay.v1'`). Each step binds explicit revision/tree/fork identity, separates `recorded_observation` from `inferred_link`, blocks recorded action execution (`executeRecordedAction()` always returns `{ executed: false, blocked: true, read_only: true }`), scopes `"review suggested"` exclusively to explicit dependencies whose assumption was corrected on the active revision lineage, preserves uncertainty for `missing`, `disputed`, and `partial` evidence, strips identifiers and counts for restricted records, and forces `is_authorization: false` on signed observations.
- **Mounted replay UI & keyboard navigation (`web/morphogenesis/workspace_shell.js`, `web/morphogenesis/workspace.css`)**: `mountTrajectoryReplayPanel` renders a zero-`innerHTML`, keyboard-navigable (`ArrowLeft`/`ArrowRight`/`ArrowUp`/`ArrowDown`/`Home`/`End`/`Enter`/`Space`/`r`/`Escape`/`Backspace`) decision replay panel with affected-module chips, range scrubber, details gated behind selection, and exact prior-selection bookmark restoration, wired into `mountWorkspace` via `openTrajectoryReplay` and `getTrajectoryReplayState`.

## Local Discovery Diagnostics, bfcache Lifecycle, Adapter Transport & Concurrency Guards (#102-#107)

- **Discovery classification (`internal/snapshot/discovery.go`, `internal/sqliteadapter/scanner.go`, `internal/server/server.go`, `cmd/darkmatter/main.go`):** `ScanDirectoriesDetailed` classifies `ready`, `empty`, `missing_root`, `unreadable_root`, and `partial_error` strictly read-only, wrapping `*sqliteadapter.ScanError` around partial results so readable sibling projects are preserved. `MultiSQLiteProvider` exposes structured `DiscoveryReport` on local `/api/v1/repositories`, `/api/v1/horizon`, `/api/v1/health`, `/api/v1/snapshot`, `/api/v1/activity`, and `/api/codebase/v1/ecosystem`, while `internal/server/remote_view.go` strips host filesystem discovery details on remote views. Both `web/darkmatter-ui.js` and `web/morphogenesis/workspace_shell.js` render distinct status badges, scanned paths, issues, `Choose folder`, and `--repo` recovery.
- **bfcache lifecycle (`web/morphogenesis/renderer.js`):** `createDesktopSuperstructureLifecycle` / `bootDesktopSuperstructure` tears down renderers cleanly on `pagehide({ persisted: true })` and revalidates session and repository authorization on `pageshow({ persisted: true })` using a monotonic restore generation + `AbortController` to prevent duplicate mounts or stale private-view exposure.
- **Injected transport, refresh contract, and Amnion error boundary (`web/morphogenesis/local_http_adapter.js`, `web/amnion-ui.js`, `web/morphogenesis/workspace_substrate.js`, `web/morphogenesis/workspace_shell.js`):** Every request flows through `doFetch` (`fetchImpl`) including `createAmnionAdapter({ fetchImpl: doFetch })`. `/api/sdlc/v1/refresh` validates Content-Type and full `AggregatedObservation` fields before advancing freshness, retaining cached observations as stale on decode failure. Amnion calls emit redacted structured failure categories (`session_expired`, `provider_rejected`, `service_unavailable`, `unknown_dispatch_outcome` with `auto_retry_safe: false`) and callers revert optimistic edits rather than silently swallowing failures.
- **Monotonic investigation reopen guard (`web/morphogenesis/superstructure_controller.js`):** `investigationReopenGen`, `investigationReopenAbort`, and `repoSwitchEpoch` guard every async boundary and error handler during `reopenSavedInvestigation` and `switchRepository`, canceling superseded reopens on navigation away or revoked repository access.

## Release Bundle Pinning & Packaged Runtime Verification (#77)

- **`scripts/build-release.sh` & `scripts/check-runtime-freshness.sh`**: Pins exact published release versions and 40-char commit SHAs for `pincher` (`0.5.0` @ `f3ca0e3479a1492189364f5e26f2d8d30a8e23b0`, embedded Decapod `0.185.0`), `amnion` (`0.4.1` @ `31fe12adf4152125f826808122aa54b341bc3aa4`), and `decapod` (`0.196.1` @ `dc146e6e68cff77e53594638b972f7365a6f1b33`), embedding verified SHA-256 digests in `internal/bundle/payload/manifest.json` during release builds.

## Estate-Level Voice/Chat Dispatch & Spatial Context Architecture (#76)

- **Bridge estate dispatch (`internal/amnionbridge/routing.go`)**: `handleDispatch` treats unselected `repo` (`""` or legacy `"workspace"`) as valid estate scope (`SelectedRepo: false`, `ScopeGranularity: "estate"`), attaches the read-only `AuthorizedInventory` from `RepoResolver.ListRepoRoots()`, distinguishes `empty_inventory`, `disconnected`, `denied`, `clarification`, `blocked`, and `execution`, emits an honest `"submitted"` state prior to real Pincher acknowledgment, and forwards estate-scoped `OrchestrationEnvelope` payloads to Pincher `/v1/intents` without requiring a loaded `canonRoot`.
- **Frontend spatial context & immutable submission (`web/morphogenesis/workspace_shell.js`, `web/morphogenesis/workspace_amnion.js`)**: `currentRoutingRepoKey()` returns `""` when no repository is loaded; `buildSpatialPromptContext()` projects `estate | org | repo | component | line | multi` granularity alongside `visible_estate`, dynamic `focused_subject`, and explicit `pinned_context` (`pinCurrentSpatialContext` / `removePinnedSpatialContext`). `dispatchAmnionIntent` freezes an immutable `submittedContext` snapshot, awaits the live Amnion/Pincher bridge when mounted, and removes the `"Workspace Not Loaded"` hard failure from `executeAmnionDirective` and `submitDecapodTodoFromAmnion`.

## Mac updates

The Go launcher supplies a workspace-resume marker and canonical replayable flags to the desktop. HomebrewUpdate checks the active keg, recipe and tap on a background queue. DesktopRelease compares numeric versions. The native host delivers version and summary to web/morphogenesis/workspace_shell.js via darkmatter:release so late mounts and open guides can both show an update. The replacement app starts a separate loopback server and replies on a private pipe after page load and a matching health response. Only then may the old app exit.


## Direction
Serve a local-first view of code and engineering evidence.
Keep rendering separate from the authority to run actions.
Treat the selected repository and revision as part of each observation.

## Current Facts
cmd/darkmatter/main.go selects the input and listener.
internal/server hosts the browser surface.
web/embed.go defines the assets compiled into the executable.
internal/sqliteadapter reads local evidence.
internal/manifold derives relationships for the workspace.
internal/manifold/git_browser.go serves read-only Git ref, paged commit, strict commit lookup (rejecting ambiguous abbreviations), and tree inspection including tracked `.decapod/*` paths.
internal/manifold/tracked_context.go compares tracked `.decapod/` governance and specification blobs between a selected commit and its selected parent, resolving inspected and changed paths against that revision's Git tree while excluding untracked local databases.
internal/manifold/workspace_inspect.go supports multi-parent merge diffs (`ReadWorkspaceDiffPageWithParent`, `comparison: "selected_parent"`).

## Topology
```text
Browser workspace
   |
Loopback HTTP server
   |-- embedded HTML, scripts and styles
   |-- local repository reader
   |-- SQLite evidence adapter
   |-- snapshot and fixture inputs
   +-- explicitly configured integrations
```

## Execution Path
Parse the selected source before presenting its observations.
Bind a loopback endpoint for local access by default.
Serve the application shell and request data for the current view.
Resolve source and evidence against the active selection.
Display unavailable records separately from verified outcomes.

## Concurrency and Runtime Model
Browser navigation may supersede outstanding reads.
A result for an earlier repository must not replace the current view.
Treat local actions separately from concurrent read requests.

## Deployment Topology
The Go executable includes the browser assets.
Local use does not require a hosted workspace.
Packaging with additional runtimes requires independent provenance checks.

## Data and Contracts
Fixtures must remain distinguishable from a real checkout.
Read-only mode prevents dispatching local actions.
Remote credentials must remain outside exported snapshots.
The local database and operational journal remain outside release inputs.

## Delivery Plan
Check the client manifest against the reviewed inputs.
Verify source parsing, UI behavior and configured Go proofs.
Inspect the initial commit for ancestry and unexpected refs.

## Risks and Mitigations
Scope stale responses to the selected revision.
Retain third-party notices when distributing bundled components.
Reject sensitive annotations and private runtime state during export.

## Overview evidence
The overview builder in internal/manifold/engine.go receives the selected tree identity from the export or interactive path. It counts recorded dependency edges separately from references to specifications. Input limits in components.go and output truncation in the overview builder make coverage partial. Network layout is optional and cannot displace required evidence. Tests in export_test.go compare the selected tree and commit, bound serialized size, and check the difference between incomplete data and an empty result.

## Historical investigation

In the shared workspace, `contributionActivity` in `workspace_substrate.js` formats the same contribution for Mesh, Source and Custody. A missing or unsafe operand makes only its own component total unknown throughout the loaded window. Manifold reads revision statistics independently and scores line churn only for complete pairs.

The Spacetime timeline exposes each historical endpoint in the button tooltip and repeats it in the selected banner. The shared reader validates the endpoint against the epoch detail and mesh. A source-free edge set requires explicit completeness and matching tree evidence. Missing statistics stay unknown even when some epochs are visible.

History uses the same file-to-component classifier as the selected tree. A streaming first-parent scan reads zero-terminated names, counting a change once per component. A rename can affect two components. The newest twelve entries form the preview, independently of the total or whether any original file remains today.

## Evidence Resolution, Rule Reassessment, and Custody Separation (#14, #15, #16)

`normalizeEvidenceReferences` and `projectEvidenceAddressableOutcome` in `web/morphogenesis/workspace_substrate.js` group duplicate references by identifier and merge them via a set-based, order-independent reducer (`mergeDuplicateEvidenceGroup`) that respects explicit `authorized_version` ordering when present, preserves `denied`/`inaccessible` restrictions without leaking private fields, and isolates repository, revision, and attempt scopes (#15). `projectInstitutionalLearningApplicability` separates `relevance_status` from `support_status` and `current_verified_support`.

`projectRuleChangeReassessment` in `web/morphogenesis/workspace_substrate.js` computes `governanceTruth.decisionImpact` by comparing historical decision dependencies against adopted rules while ignoring unadopted proposals, preserving original results when fresh checks are recorded, marking incomplete dependencies as `unknown`, and redacting restricted records (#16).

`internal/scene/adapter.go`, `normalizeGovernanceTruth` in `web/morphogenesis/workspace_substrate.js`, and `web/morphogenesis/workspace_shell.js` separate authorized `action_witness` entities from `request_dedupe` acknowledgements (#14). `WorkspaceStore.beginCustodyVisit` / `returnFromCustodyVisit` and `web/morphogenesis/workspace_planar.js` validate full `{repo, sha, parentSha, path, hunk}` identity via `resolveCustodyNavigationTarget`, abort prior visit requests on return, and restore the exact pane, hunk, selection, viewport, and focus.

## Darkmatter Pro Enrollment and Backend Activation Architecture (#52, #29)

`internal/amnionbridge/todos.go` (`DetectRepoBackend`) and `internal/controlplane/controlplane.go` (`IsHostedRepoBackend`) treat `[repo].backend = "darkmatter"` and `"cloud"` identically as the hosted Decapod backend with zero local SQLite fallback. `internal/localgit/metadata.go` (`ReadGitHubRemoteSlug`, `ParseGitHubRemoteSlug`) reads local `.git/config` read-only with zero network calls and strips credentials before returning an `owner/repo` slug.

`internal/server/cloud_connect.go` and `internal/server/server.go` block all `/api/v1/cloud/*` routes fail-closed in `AirGapMode`, preserve strict URL allowlisting via `sanitizePortalURL` (`decapodlabs.ai`, `*.decapodlabs.ai`, `checkout.stripe.com`, `billing.stripe.com`), enrich `GET /api/v1/cloud/status` with local `repo_backend` and `detected_repo`, and gate `POST /api/v1/cloud/init-backend` behind server-verified `decapod cloud status` and `decapod cloud projects` entitlement checks before invoking `decapod init --backend darkmatter`.

`web/morphogenesis/workspace_shell.js` and `web/morphogenesis/local_http_adapter.js` render the click-gated Settings -> Darkmatter Pro panel and dismissible local contextual discovery controls for both macOS WKWebView and browser mode, preserving seat selections across cancellation/errors and clearing pending state on account switch or sign-out.

## Observer Access Banner, Request Lifecycle, and Unavailable-Action Guidance Architecture (#58, #23)

`web/morphogenesis/workspace_shell.js` implements a generation-guarded shared-access state machine (`createSharedAccessControllerState`, `reconcileSharedAccessContext`, `evaluateObserverBanner`, `evaluateUnavailableActionGuidance`, `createSharedAccessCoordinator`) mounted alongside `#observer-access-banner` and `#popover-action-guidance`. Every repository, account, role, source, or organization transition increments `contextGeneration`, closes stale guidance popovers, resets obsolete request controls, and discards any late-arriving async replies from prior contexts.

A single `sharedAccessCoordinator` instance feeds the persistent Observer banner, the Workspace Access & Role section in Settings (`renderSettingsRoleCard` inside `renderSettingsModal`), and contextual unavailable-action popovers (`openActionGuidancePopover`). Concurrent Contributor request submissions are deduplicated in-flight and while `pending` or `provisioning`. Blocked write attempts record only the action identifier and never store or auto-replay write callbacks when Contributor access becomes active; revoking verified access back to `observer` immediately restores the persistent banner and read-only boundary. `web/morphogenesis/workspace.css` enforces responsive touch targets (`min-height: 44px` at `max-width: 640px`), keyboard focus rings, dark/light theme compatibility, and `@media (prefers-reduced-motion: reduce)`.

## Top-Right Bar, Theme Preference & Settings Modal Architecture

- `WorkspaceStore` (`web/morphogenesis/workspace_substrate.js`) tracks `themePreference` (`light | dark | system`) alongside resolved `theme` (`light | dark`) via `setThemePreference(pref, systemTheme)` and `applySystemTheme(systemTheme)`, with zero `localStorage` usage. `web/morphogenesis/workspace_shell.js` subscribes to `matchMedia('(prefers-color-scheme: light)')` with lifecycle abort cleanup so `System` mode tracks OS theme changes live and stays synced with the `T` shortcut.
- `buildWorkspaceSkeleton` mounts `#btn-view-guide` inside `.pill-top-right` immediately before `#btn-host-menu` (`.user-avatar-btn` with `#dm-user-avatar`), anchors `#popover-view-guide` at the top-right (`top: 62px; right: 16px`), and mounts `#settings-backdrop` / `#settings-modal` alongside `#shortcuts-backdrop`.
- `renderHostMenuPopover` renders the compact account popup (identity header, `buildAppearanceSegmentedControl('popup')`, one-click Settings launcher, shortcuts, and sign-out), while `renderSettingsModal` renders the 4-tab Settings workspace (`account`, `appearance`, `workspace`, `billing`) sharing `syncAccountSurfaces()` across Pro status, shared access role, and theme updates without triggering any unsolicited network calls on open.

<!-- decapod:codebase-contract:start -->

## Codebase Contract Snapshot

- Core modules (0): none detected
- Plugin/extension modules (0): none detected
- Build manifests (2): `go.mod`, `tests/engineering/package.json`
<!-- decapod:codebase-contract:end -->

<!-- decapod:codebase-attestation:start -->

## Codebase Attestation

- Repository signal fingerprint: `00c724abf4ea2309c05b0498560c2f1a0472dc5d8f50217047e7fe44b6c314d4`
- Significant implementation surfaces: `.github/` (1 files), `README.md/` (1 files), `cmd/` (5 files), `desktop/` (1 files), `go.mod/` (1 files), `go.sum/` (1 files), `internal/` (298 files), `scripts/` (1 files), `tests/` (2 files), `web/` (88 files)
- Refreshed from the current codebase by `decapod rpc --op specs.refresh`
<!-- decapod:codebase-attestation:end -->

## Active pane interaction

The shell delegates target cycling to the active mesh controller. It ranks projected centers of rendered stars or component geometry by distance from the center, without a depth occlusion test. Preview remains separate from committed selection. Activation rechecks scope and reuses the existing repository or record handler. WorkspaceDictation owns one native speech request and rejects callbacks from cancelled generations. The shell pairs voice playback with a single recorded Amnion exchange.


## Orgs Filter, Workspace Edit Controls, and Hands-Free Voice Architecture (`web/morphogenesis/workspace_shell.js`)

- **`uiState` additions:** `galaxyOrgFilter` (active org slug/id or `null`), `estateEditMode`, `customRepoOrder`, and `hiddenRepoKeys`.
- **`renderPaneLensBar` (`scaleMode === 'galaxy'`):** Builds `buildOrgsSpec()` with `onHover` -> `controller.focusGalaxyOrg` and toggleable `onSelect` (`keepOpen: true`) that updates `uiState.galaxyOrgFilter`, refreshes `galaxy_repos` and `galaxy_live` counts/lists to `scopedRepos`, and resets view when unclicked.
- **`renderEstatePopover`:** Wires optional host callbacks (`onAddRepositories`, `onReorderRepositories`, `onRemoveRepository`) on `mountWorkspace`, renders `resolveRepoTier(r)` badges (`data-access-tier`), and toggles inline reorder/remove controls in `Edit` mode.
- **Hands-free voice (`#btn-amnion-mic`, `#amnion-voice-whisper`):** Dispatches spoken transcripts straight to `executeAmnionDirective(store, clean)` and speaks concise output without toggling `uiState.amnionOpen`.

## Primary-Orchestrator Bridge Routing & Stashed Activity Architecture (`#62`)

- **Go Loopback Bridge (`internal/amnionbridge/routing.go`, `internal/amnionbridge/bridge.go`):**
  - `ParseRepoAgentRouting(repoRoot)` reads optional `[agent.routing]`, `[agent.routing.primary]`, `[agent.routing.secondary]`, and `[agent.routing.tertiary]` from `<repoRoot>/.decapod/config.toml` on top of sensible defaults (`antigravity/gemini-3-pro -> claude/claude-sonnet-4-6 -> codex/gpt-5.4`).
  - `GET/PUT /api/amnion/v1/routing` merges repo defaults with per-user local overrides in `~/.config/darkmatter/routing-overrides.json` (or `Options.RoutingOverridePath`).
  - `POST /api/amnion/v1/dispatch` constructs `darkmatter.orchestration_envelope.v1` with zero keyword-scraping heuristics, records an immediate `ack` item in `Bridge.stashed`, forwards asynchronously to Pincher `/v1/intents`, and transitions `401`/`403` provider failures into safe inline `question` (`auth_action: "login" | "api_key"`) prompts.
  - `GET /api/amnion/v1/stashed` returns newest-first stashed intent cards.
- **Workspace Shell UI (`web/morphogenesis/workspace_shell.js`, `web/morphogenesis/workspace.css`):**
  - Renders `#dm-amnion-route-btn` / `#dm-amnion-route-panel` (canonical 4-harness selector: `antigravity`, `claude`, `codex`, `pincher`), `#dm-amnion-minimize-btn`, `#dm-stashed-tray` / `#popover-stashed-tray` with `Status`, `Wrap up / Hand off`, and safe masked password input for `api_key` auth recovery, plus `Alt+Space` global hands-free voice hotkey.

## `loadingRepoKey` State & Settings Keybindings Placement

- **`web/morphogenesis/workspace_substrate.js`:** Adds `this.loadingRepoKey` (set on `loadRepo(key)` entry, cleared on completion/error, exposed in `getState()`).
- **`web/morphogenesis/workspace_shell.js`:** Removes `#btn-shortcuts` from `pill-top-right`, adds `[data-settings-action="keybindings"]` inside `renderHostMenuPopover()`, and updates the `snap.loading` veil handler to match `meta?.repoKey || snap.loadingRepoKey || snap.repoKey` across both constellation and estate catalogs.

## Threaded Agent Streams, Live Call & Spatial Context Architecture (`#64`)

- **`web/morphogenesis/workspace_shell.js`:**
  - Adds `uiState` fields `amnionCompact`, `voiceMode` (`latch` | `hold`), `liveCallActive`, `activeThreadIndex` (`0` = Thread 0, `1..9` = threaded agent streams), `activeThreadIntentId`, and `activeThreadTitle`.
  - Adds `buildSpatialPromptContext()` reading `uiState.galaxyOrgFilter`, `currentRoutingRepoKey()`, `store.activeRepo`, and `store.selectedRecord` so `dispatchAmnionIntent` passes `thread_index`, `parent_intent_id`, `spatial_context`, and (for Thread 0) `active_threads` to `store.adapter.dispatchAmnionIntent`.
  - Adds `selectBufferedDiscussion(slot)` / `cycleBufferedDiscussion()` / `syncActiveThreadBadge()` for tiling-WM-style stream switching (`⌘+1..9`, `⌘+Space`, `⌘+0`) without mutating 3D camera or pane state.
  - Hardens `SpeechRecognition` lifecycle (`rec.lang`, `rec.interimResults = true`, Safari interim capture on `onend`, `describeSpeechError`) and adds `speakReply()` preferring `store.adapter.synthesizeSpeechONNX` before falling back to `window.speechSynthesis`.
  - Moves View Layers shortcut to `Shift+V` and places `C`, `⌘C`, `V`, `⌘V`, `⌘1-⌘9`, and `⌘Space` at the top of `renderShortcutsModal()`.
- **`web/morphogenesis/workspace.css`:** Adds `.amnion-horizon.is-compact`, `.dm-thread-badge`, `.dm-live-call-pill`, `.dm-stashed-slot`, and viewport clamping for bottom popovers.

## Hover-Bridge Popover & Live Org Filter Architecture

- **`web/morphogenesis/workspace_shell.js`:**
  - Adds `wireHoverPopover(triggerEl, popoverEl, isOpenFn, openFn, closeFn)` for `#btn-estate`, `#btn-view-layers`, `#btn-camera-presets`, `#btn-stashed-tray`, and `#btn-host-menu` (respecting `pointerType !== 'touch'` and `adapter?.openSettingsOnAvatarClick`).
  - Adds `lensHoverCloseTimer`, `lensExplorerPinned`, and `lensOpeningFromHover` in `makeLensStatBtn` / `openLensExplorer` / `popoverLensExplorer` so all bottom lens-bar chips open on hover and pin/toggle on click.
  - Reads `uiState.galaxyOrgFilter` live inside `buildOrgsSpec()` and `buildReposSpec()` and wires `spec.clearAction` (`[data-lens-clear-filter="true"]`) to `clearOrgFilter()`.

## Durable Decapod DB Session Store & Latest-Model Routing Architecture (`#72`)

- **`internal/amnionbridge/session_store.go`:** Adds SQLite (`modernc.org/sqlite`) persistence (`amnion_sessions` table) targeting `<canonRoot>/.decapod/data/decapod.db` when `.decapod/` exists (or `~/.config/darkmatter/sessions.db` fallback), with `upsertAmnionSession`, `loadPersistedAmnionSessions`, and `inferTodoCardinality`.
- **`internal/amnionbridge/routing.go`:** Updates `DefaultAgentRoutingConfig` / `DefaultAvailableHarnesses` to `latest` + `exec.LookPath` CLI detection (`CLIBinary`, `Installed`, `ToSCompliant`), extends `StashedIntent` and `OrchestrationEnvelope` with `thread_index`, `parent_intent_id`, `todo_ids`, `todo_cardinality`, `spatial_context`, `active_threads`, `persistence_target`, and `decapod_configured`, hydrates `handleListStashed` from SQLite, and persists Pincher lifecycle updates back to `decapod.db`.
- **`web/morphogenesis/workspace_shell.js`:** Switches default model selections to `'latest'` (removing stale `o3` / 2025 strings) and reports honest `offline` / inspection-only posture whenever `store.adapter.dispatchAmnionIntent` is unavailable.

## Bundled Runtime Release Pin & Freshness Gate Architecture (`#77`)

- **`scripts/build-release.sh`:** Pins default bundled component coordinates to `PINCHER_VERSION=0.4.0` (`5849a33acef4c0bf02dc1f10c3292879abc6395e`, `PINCHER_EMBEDDED_DECAPOD_VERSION=0.185.0`), `AMNION_VERSION=0.4.0` (`bf675d07d78d34e8ad1c79ef4891d43dd785775d`, crate `amnion-ai`), and `DECAPOD_VERSION=0.196.1` (`dc146e6e68cff77e53594638b972f7365a6f1b33`), invokes `scripts/check-runtime-freshness.sh` before packaging (and via `--check-freshness`), and records full 40-character commit SHAs in `--build-siblings` mode.
- **`scripts/check-runtime-freshness.sh`:** Reads default pins from `scripts/build-release.sh` (or explicit CLI/environment overrides), validates semver release versions and 40-character lowercase hex commit SHAs for `pincher`, `amnion` (`amnion-ai`), and `decapod`, optionally enforces exact expected release versions (`--expected-*-version`), and fails closed (`status: "blocked"`, exit `2`) on any missing, stale, or unverified pin.
- **`internal/bundle/bundle_test.go`:** Aligns bundled manifest fixtures with `pincher` `0.4.0` (`5849a33acef4c0bf02dc1f10c3292879abc6395e`, `pincher.host.v1`, embedded Decapod `0.185.0`), `amnion` `0.4.0` (`bf675d07d78d34e8ad1c79ef4891d43dd785775d`), and `decapod` `0.196.1` (`dc146e6e68cff77e53594638b972f7365a6f1b33`) while preserving atomic extraction, tamper recovery, and fail-closed platform/checksum invariants.
